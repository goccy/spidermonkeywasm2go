//go:build !arm64 && !amd64

package p98

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p97"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn57(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bb, e, ao, ap, aq, q, w, bc, J, bd, be, U, V, bf, bg int32
	var ar, x, bh, bi, as, y, bj, o, r, at, au, W, bk, bl, s, bm int32
	var bn, bo, av, bp, bq, br, aw, z, bs, i, bt, bu, bv, bw, bx, by int32
	var A, ax, ay, B, bz, bA, d, bB, X, bC, K, bD, c, j, L, az int32
	var bE, C, bF, aA, bG, N, O, bH, bI, bJ, P, bK, bL, f, Y, Q int32
	var bM, aB, bN, aC, bO, bP, bQ, bR, Z, bS, bT, bU, bV, aD, aE, aF int32
	var aa, bW, bX, aG, bY, ab, bZ, aH, aI, b0, b1, aJ, g, b2, aK, ac int32
	var aL, ad, b3, b4, ae, b5, af, aM, ag, b6, ah, aN, aO, b7, b8, aP int32
	var aQ, t, u, l, b9, D, ca, n, cb, R, cc, E, ai, aR, aS, aT int32
	var aU, aj, cd, ce, cf, cg, ch, ci, cj, ck, aV, cl, cm, ak, al, am int32
	var cn, aW, co, cp, cq, aX, k, h, cr, cs, ct, cu, cv, aY, aZ, cw int32
	var a0, a1, cx, S, cy, a2, cz, a3, cA, cB, an, a4, a5, a6, cC, cD int32
	var cE, cF int32
	var T, p, v, a7, cG, cH, cI, cJ, cK, cL, cM, cN, F, G, a8, H int64
	var cO, a9, ba int64
	_, _, _, _, _, _, _, _, _ = bh, bj, bk, bs, b3, b4, ca, cy, cM
	I = 0
	T = 0
	bb = m.G0
	e = bb - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = T
	ao = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	ap = l0
	aq = ao
	q = I
	p = T
	v = T
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aq) <= uint32(ap) {
		goto c
	}
	w = e + 48
	bc = m.G0
	J = bc - 16
	m.G0 = J
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(be) <= uint32(bd) {
		V = 0
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn33(m, w, J+8)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		V = U
		goto d
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	cG = int64(uint64(a7) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(w)+8)) = uint32(cG)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = base.I32_wrap_i64(a7) & 7
	V = U
d:
	m.G0 = J + 16
	if V == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+56))
	switch bf - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
	i = e + 48
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch bt {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 5:
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = by
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	ax = A
r:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ay) < uint32(ax) {
		goto s
	}
t:
	B = q
	F = p
	G = v
a:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ap = bA
	aq = bz
	q = B
	p = F
	v = G
	goto i
u:
	d = e + 36
	bB = *(*int32)(unsafe.Add(a, uint32(e)+64))
	X = e - -64
	bC = int32(*(*int8)(unsafe.Add(a, uint32(e)+75)))
	if bC < 0 {
		goto v
	}
	K = X
w:
	bD = m.G0
	c = bD - 128
	m.G0 = c
	j = base.I32_wrap_i64(v)
	if j != 0 {
		goto x
	}
y:
	az = 8393586
	m.StepsLeft = b - 1
	bE = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, d, az, bE)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = c + 128
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	k = e + 24
	h = e + 12
	cr = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if aX <= cr {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn618(m, h, ct, cu)
	a = m.M
	b = m.StepsLeft
B:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if aY < 0 {
		goto C
	}
	aZ = aY
D:
	if aZ != 0 {
		goto E
	}
F:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if cA < 0 {
		goto G
	}
H:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a4 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	a9 = base.I64_extend_i32_u(a4) | base.I64_extend_i32_u(an)<<32
J:
	ba = a9
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a6 != 0 {
		goto L
	}
M:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if cC < 0 {
		goto N
	}
O:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(X)+11)))
	if cE < 0 {
		goto P
	}
Q:
	m.G0 = e + 80
	m.StepsLeft = b
	return ba
c:
	goto u
m:
	br = m.G0
	aw = 16
	z = br - aw
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	m.StepsLeft = b - 1
	bs = Fn33(m, e+48, z+8)
	a = m.M
	b = m.StepsLeft
	cL = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + aw
	B = base.I32_wrap_i64(cL)
	F = p
	G = v
	goto a
l:
	o = e + 36
	r = e + 48
	m.StepsLeft = b - 1
	cJ = Fn28(m, r)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	W = base.I32_wrap_i64(cJ)
	if uint32(at) < uint32(au+W) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn609(m, o, au, W)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bl + W
S:
	s = e - -64
	bm = int32(*(*int8)(unsafe.Add(a, uint32(s)+11)))
	if bm < 0 {
		goto T
	}
U:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bo
	cK = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cK
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(av)
	bp = int32(*(*int8)(unsafe.Add(a, uint32(o)+11)))
	if bp < 0 {
		goto V
	}
W:
	B = q
	F = p
	G = v
	goto a
k:
	bi = m.G0
	as = 16
	y = bi - as
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b - 1
	bj = Fn33(m, e+48, y+8)
	a = m.M
	b = m.StepsLeft
	cI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + as
	B = q
	F = cI
	G = v
	goto a
j:
	bg = m.G0
	ar = 16
	x = bg - ar
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	m.StepsLeft = b - 1
	bh = Fn33(m, e+48, x+8)
	a = m.M
	b = m.StepsLeft
	cH = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + ar
	B = q
	F = p
	G = cH
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	m.StepsLeft = b - 1
	bk = Fn40(m, o, 8637602)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto U
V:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto W
q:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	A = bx + 4
	goto b
p:
	m.StepsLeft = b - 1
	cN = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	A = bw + base.I32_wrap_i64(cN)
	goto b
o:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	A = bv + 8
	goto b
n:
	m.StepsLeft = b - 1
	cM = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = bu
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	goto t
v:
	K = bB
	goto w
X:
	if p == 0 {
		C = I
		goto e
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))+16))
	if a8&-4294967296 != -498216206336 {
		C = I
		goto e
	}
	C = base.I32_wrap_i64(a8)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = L + 12
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bF
	if C == 0 {
		goto Y
	}
	N = c + 108
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	bH = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	P = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(P)+792))
	*(*int32)(unsafe.Add(a, uint32(P)+792)) = bK + 1
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = P
	bL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+84)) = bL
	f = c + 44
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(f)+15)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(f)+23)) = 16777217
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	aB = bM | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(aB)
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+37)) = H
	*(*uint16)(unsafe.Add(a, uint32(f)+60)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4294967297
	if bN != 0 {
		goto Z
	}
	aC = Q
aa:
	bO = aB&249 | aC
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+118)))
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bQ == 1 {
		goto ab
	}
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	if Z != 0 {
		goto ad
	}
ae:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+117)))
	if bU&1 != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = 8572999
	if K != 0 {
		goto ah
	}
	aD = 8637602
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aE)
	if K != 0 {
		goto aj
	}
	aF = aE
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa + 52
	bW = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = c + 24
	m.StepsLeft = b - 1
	bY = Fn6451(m, bX, f, c+32, aG)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn90(m, ci, aG, d)
	a = m.M
	b = m.StepsLeft
am:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	aV = c + 32
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if cl == 1 {
		goto an
	}
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	am = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = am
	if am != 0 {
		goto ap
	}
	aW = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(ak)+84)) = aW
	if al != 0 {
		goto ar
	}
f:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	goto z
x:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto X
	}
	goto y
Y:
	aA = 8393705
	m.StepsLeft = b - 1
	bG = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, d, aA, bG)
	a = m.M
	b = m.StepsLeft
	goto f
Z:
	aC = 2
	goto aa
ab:
	bR = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bR)
	goto ac
ad:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+48)))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+66)))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(bT)
	goto ae
af:
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(bV)
	goto ag
ah:
	aD = K
	goto ai
aj:
	aF = q
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 52
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = c + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)+1100))
	if 2 <= b0 {
		goto as
	}
	aJ = 0
at:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1100)) = 0
	ae = g + 1104
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+1104))
	if ae == b5 {
		goto av
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	ag = g + 1128
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+1128))
	if ag == b6 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn90(m, b7, aI, d)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if aP < aO {
		goto az
	}
	aQ = aP
aA:
	t = aQ - 1
	u = 8500429
	m.StepsLeft = b - 1
	l = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	ca = base.B2i32(D < 0)
	if D < 0 {
		goto aB
	}
	n = D
aC:
	if uint32(t) <= uint32(n) {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	b1 = Fn6741(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	aJ = b1
	goto at
g:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	goto am
au:
	b2 = m.G0
	aK = 16
	ac = b2 - aK
	m.G0 = ac
	m.StepsLeft = b - 1
	aL = Fn40(m, d, 8627935)
	a = m.M
	b = m.StepsLeft
	ad = ac + 4
	m.StepsLeft = b - 1
	Fn84(m, ad, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, ad, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn610(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b4 = Fn612(m, aL, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aK
	goto g
av:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	af = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1104)) = af + 3936
	aM = *(*int32)(unsafe.Add(a, uint32(af)+3940))
	*(*int32)(unsafe.Add(a, uint32(g)+1108)) = aM
	*(*int32)(unsafe.Add(a, uint32(aM))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+3940)) = ae
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1128)) = ah + 3816
	aN = *(*int32)(unsafe.Add(a, uint32(ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(g)+1132)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+3820)) = ag
	goto ay
az:
	aQ = b8
	goto aA
h:
	goto g
aB:
	n = b9
	goto aC
aD:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < 0 {
		goto aE
	}
	R = 10
aF:
	if uint32(R-n) < uint32(l) {
		goto aG
	}
	if l != 0 {
		goto aH
	}
aI:
	goto h
aE:
	R = cb&2147483647 - 1
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn613(m, d, R, l+n-R, n, t, l, u)
	a = m.M
	b = m.StepsLeft
	goto h
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if D < 0 {
		goto aJ
	}
	E = d
aK:
	if t != n {
		goto aL
	}
	aU = u
aM:
	if l != 0 {
		goto aN
	}
aO:
	aj = l + n
	cd = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if cd < 0 {
		goto aP
	}
	ce = aj & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ce)
aQ:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+E))) = uint8(cf)
	goto aI
aJ:
	E = cc
	goto aK
aL:
	ai = t + E
	aR = n - t
	if aR != 0 {
		goto aR
	}
aS:
	if uint32(u) < uint32(E+n) {
		goto aT
	}
	aS = 0
aU:
	if uint32(ai) <= uint32(u) {
		goto aV
	}
	aT = 0
aW:
	aU = u + aT
	goto aM
aR:
	base.MemoryCopy(m, l+ai, ai, aR)
	goto aS
aT:
	aS = l
	goto aU
aV:
	aT = aS
	goto aW
aN:
	base.MemoryCopy(m, t+E, aU, l)
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	goto aQ
an:
	cm = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	cn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aW = cn
	goto aq
ar:
	co = *(*int32)(unsafe.Add(a, uint32(al)+792))
	*(*int32)(unsafe.Add(a, uint32(al)+792)) = co - 1
	goto f
A:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cs
	cO = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cO
	goto B
C:
	aZ = cv
	goto D
E:
	m.StepsLeft = b - 1
	Fn34(m, k, 1, 2)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a0 < 0 {
		goto aX
	}
	a1 = a0
aY:
	m.StepsLeft = b - 1
	Fn35(m, k, base.I64_extend_i32_u(a1))
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	cy = base.B2i32(S < 0)
	if S < 0 {
		goto aZ
	}
	a2 = h
a0:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S < 0 {
		goto a1
	}
	a3 = S
a2:
	m.StepsLeft = b - 1
	Fn46(m, k, a2, a3)
	a = m.M
	b = m.StepsLeft
	goto F
aX:
	a1 = cw
	goto aY
aZ:
	a2 = cx
	goto a0
a1:
	a3 = cz
	goto a2
G:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	if an == 0 {
		a9 = 0
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	ba = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto M
N:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn239(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aJ, c, aK, e, aL, aM, T, aN, U, y, V, W, f, l, X int32
	var z, Y, Z, aa, ab, A, ac, n, B, h, o, ad, C, D, g, ae int32
	var p, E, af, ag, ah, ai, F, aj, q, aO, d, G, ak, r, s, aP int32
	var al, t, am, an, H, I, i, aQ, aR, J, ao, ap, aq, K, L, N int32
	var aS, aT, aU, aV, aW, O, ar, as, at, aX, au, av, aY, u, v, w int32
	var P, aw, aZ, j int32
	var a0, a1, a2, ax, Q, ay, a3, a4, a5, a6, az, aA, a7, aB, aC, aD int64
	var R, aE, S, a8, aF, aG, x, aH, aI int64
	k = 0
	aJ = m.G0
	c = aJ - 48
	m.G0 = c
	aK = m.G1
	e = aK + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aL == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn192(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
	Q = a2
	ay = ax
g:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q + 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	a3 = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 452757253477
	T = c + 32
	m.StepsLeft = b - 1
	Fn240(m, c, T)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 7499621
	m.StepsLeft = b - 1
	Fn240(m, c, T)
	a = m.M
	b = m.StepsLeft
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if aN != 0 {
		goto h
	}
i:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	if U != 0 {
		goto j
	}
k:
	W = 1
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		u = k
		v = k
		w = W
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	X = l + 8
	a6 = *(*int64)(unsafe.Add(a, uint32(l)))
	az = -9187201950435737472
	aA = a6 & az
	if aA == az {
		goto l
	}
	ab = X
	A = l
	aD = aA
m:
	R = aD ^ -9187201950435737472
	aE = *(*int64)(unsafe.Add(a, uint32(A-base.I32_wrap_i64(base.I64_ctz(R))&120-8)))
	if aE&255 == 128 {
		u = 0
		v = k
		w = W
		goto a
	}
	if 536870911 < uint32(f) {
		goto b
	}
	ac = 4
	if uint32(f) <= uint32(ac) {
		goto n
	}
	n = f
o:
	B = n << 3
	if B < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = aE
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	ad = f - o
	if ad == 0 {
		u = n
		v = o
		w = h
		goto a
	}
	C = ab
	D = A
	g = o
	ae = h
	p = ad
	S = (R - 1) & R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto r
	}
	ai = C
	F = D
	x = S
s:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int64)(unsafe.Add(a, uint32(F-base.I32_wrap_i64(base.I64_ctz(x))&120-8)))
	if aH&255 == 128 {
		au = g
		av = aj
		goto t
	}
	if aj == g {
		goto u
	}
	O = ae
v:
	*(*int64)(unsafe.Add(a, uint32(O+g<<3))) = aH
	ar = 1
	as = g + ar
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = p - ar
	if at != 0 {
		C = ai
		D = F
		g = as
		ae = O
		p = at
		S = (x - 1) & x
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = f
	av = aX
t:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	u = av
	v = au
	w = aY
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P == 0 {
		goto c
	}
	aw = P << 3
	if P+aw == -17 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, aZ-aw-8)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	j = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	m.G0 = c + 48
	m.StepsLeft = b
	return j
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = a1
	ay = a0
	goto g
h:
	m.StepsLeft = b - 1
	Fn241(m)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	y = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
	m.StepsLeft = b - 1
	Fn240(m, c, c+32)
	a = m.M
	b = m.StepsLeft
	V = y + 11
	if U*11 != V {
		y = V
		goto x
	}
	goto k
w:
	m.StepsLeft = b - 1
	Fn193(m, 4, 12)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn193(m, 1, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = X
	Y = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = z + 8
	aa = Y + -64
	a7 = *(*int64)(unsafe.Add(a, uint32(z)))
	aB = -9187201950435737472
	aC = a7 & aB
	if aC == aB {
		z = Z
		Y = aa
		goto y
	}
	ab = Z
	A = aa
	aD = aC
	goto m
n:
	n = ac
	goto o
r:
	E = C
	af = D
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = E + 8
	ah = af + -64
	a8 = *(*int64)(unsafe.Add(a, uint32(E)))
	aF = -9187201950435737472
	aG = a8 & aF
	if aG == aF {
		E = ag
		af = ah
		goto z
	}
	ai = ag
	F = ah
	x = aG ^ -9187201950435737472
	goto s
u:
	q = c + 32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	G = g + p
	if uint32(G) < uint32(p) {
		goto A
	}
	r = 4
	s = d + r
	aP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = 0
	t = 1
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = am << (uint(t) % 32)
	if uint32(an) < uint32(G) {
		goto B
	}
	H = an
C:
	if uint32(H) <= 4 {
		goto D
	}
	I = H
E:
	aI = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(I)
	if base.I32_wrap_i64(int64(uint64(aI)>>32)) != 0 {
		K = al
		L = t
		N = r
		goto d
	}
	i = base.I32_wrap_i64(aI)
	if i < 0 {
		K = al
		L = t
		N = r
		goto d
	}
	if am != 0 {
		goto F
	}
	if i == 0 {
		ap = t
		goto e
	}
	m.StepsLeft = b - 1
	aR = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	J = aR
G:
	if J != 0 {
		ap = J
		goto e
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ao
	aq = ao
H:
	K = i
	L = aq
	N = 8
d:
	*(*int32)(unsafe.Add(a, uint32(s+N))) = K
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aS == 1 {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aV
	m.G0 = d + 16
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = aW
	goto v
A:
	ak = 0
	m.StepsLeft = b - 1
	Fn191(m, ak, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	H = G
	goto C
D:
	I = r
	goto E
e:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ap
	aq = 0
	goto H
F:
	m.StepsLeft = b - 1
	aQ = Fn1064(m, aP, i)
	a = m.M
	b = m.StepsLeft
	J = aQ
	goto G
I:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn191(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, a4, H, an, a5, u, a6, a7, o, a8, ao, ap, a9, v, ba int32
	var g, I, aq, f, h, bb, ar, l, bc, J, as, K, L, w, N, O int32
	var x, P, Q, R, S, T, at, au, bd, y, U, av, be, aw, ax, ay int32
	var r, bf, V, az, aA, bg, aB, bh, s, W, k, p, t, z, A, aC int32
	var X, q, aD, aE, aF, aG, aH, aI, aJ, B, aK, C, bi, bj, Y, aL int32
	var aM, aN, bk, Z, bl, c, aO, aP, bm, bn, D, bo, i, j, bp, aQ int32
	var n, bq, aa, aR, ab, ac, E, ad, ae, F, af, ag, ah, ai, aj, aS int32
	var aT, br, G, ak, aU, bs, aV, aW, aX, al, bt, d int32
	var bu, bv, aY, aZ, a0, bw, bx, a1, a2, a3 int64
	_, _, _, _ = a8, ba, bf, bo
	m.StepsLeft = b - 1
	e = Fn421(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if am != a4 {
		goto l
	}
m:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bo = base.B2i32(10 < uint32(D))
	if 10 < uint32(D) {
		goto n
	}
	i = D
o:
	if uint32(i) < uint32(e) {
		goto p
	}
	j = i - e
	if uint32(j) < 2 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(D) {
		goto q
	}
	aQ = l0 + 116
r:
	n = e<<3 + aQ
	if uint32(j) < 21 {
		goto s
	}
	bq = m.G0
	aa = bq - 4096
	m.G0 = aa
	aR = 1000000
	if uint32(aR) <= uint32(j) {
		goto t
	}
	ab = j
u:
	ac = j - int32(uint32(j)>>1)
	if uint32(ac) < uint32(ab) {
		goto v
	}
	E = ac
w:
	if 513 <= uint32(E) {
		goto x
	}
	m.StepsLeft = b - 1
	Fn451(m, n, j, aa, 512, base.B2i32(uint32(j) < 65))
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = aa + 4096
	m.StepsLeft = b
	return
p:
	al = 21663956
	bt = m.G0
	d = bt - 32
	m.G0 = d
	if uint32(e) <= uint32(i) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	a2 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a2
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, al)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = n
	ah = n + 8
	aj = 0
	F = af
	ag = ah
	ai = aj
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aT = int32(uint32(aS) >> 24)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	if uint32(aT) < uint32(br) {
		goto B
	}
C:
	aW = 8
	aX = ag + aW
	if aX != n+j<<3 {
		af = ag
		ah = aX
		aj = ai + aW
		F = af
		ag = ah
		ai = aj
		goto A
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
l:
	H = am
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+int32(uint32(u)>>5)&6))))
	o = *(*int32)(unsafe.Add(a, uint32(a5+(u&63+a7)<<2)))
	if o&1073741568 == 55552 {
		goto E
	}
	a8 = base.B2i32(o&1073741312 == 55296)
	if o&1073741312 == 55296 {
		goto F
	}
	ao = 0
G:
	ap = u | ao
	if o&1073741312 == 55296 {
		aO = ap
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ba = base.B2i32(10 < uint32(v))
	if 10 < uint32(v) {
		goto H
	}
	g = v
I:
	if uint32(e) <= uint32(g) {
		goto J
	}
	Z = 21663940
	bl = m.G0
	c = bl - 32
	m.G0 = c
	if uint32(e) <= uint32(g) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aZ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aZ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aZ
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto m
f:
	m.StepsLeft = b - 1
	Fn419(m, l0, aO, o)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aP != bm {
		H = aP
		goto D
	}
	goto L
E:
	aO = u | -16777216
	goto f
F:
	ao = o << 24
	goto G
H:
	g = a9
	goto I
J:
	I = l0 + 120
	aq = l0 + 196
	f = l0 + 116
	h = g - e
	if uint32(h) < 2 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(v) {
		goto M
	}
	ar = f
N:
	l = e<<3 + ar
	if 21 <= uint32(h) {
		goto O
	}
	P = l
	R = l + 8
	T = 0
	x = P
	Q = R
	S = T
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)+8))
	au = int32(uint32(at) >> 24)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if uint32(au) < uint32(bd) {
		goto Q
	}
R:
	ax = 8
	ay = Q + ax
	if ay != l+h<<3 {
		P = Q
		R = ay
		T = S + ax
		x = P
		Q = R
		S = T
		goto P
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	bf = base.B2i32(10 < uint32(r))
	if 10 < uint32(r) {
		goto S
	}
	V = aq
T:
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 10 < uint32(r) {
		goto U
	}
	aA = 10
V:
	if az != aA {
		goto W
	}
	bh = m.G0
	s = bh - 16
	m.G0 = s
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if 10 < uint32(k) {
		goto X
	}
	p = k
Y:
	if p == -1 {
		goto h
	}
	if p != 0 {
		goto Z
	}
	t = 0
aa:
	if t == -1 {
		goto h
	}
	z = t + 1
	if uint32(z) < uint32(p) {
		goto ab
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = 10
	if uint32(k) <= uint32(aC) {
		goto ac
	}
	X = k
ad:
	if 10 <= uint32(t) {
		goto ae
	}
	if 11 <= uint32(k) {
		goto af
	}
c:
	m.G0 = s + 16
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = I
	aL = bi
	aM = bj
ag:
	aN = aM + aL<<3
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aN))) = ap
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bk + 1
	goto e
M:
	ar = bb
	goto N
O:
	bc = m.G0
	J = bc - 4096
	m.G0 = J
	as = 1000000
	if uint32(as) <= uint32(h) {
		goto ah
	}
	K = h
ai:
	L = h - int32(uint32(h)>>1)
	if uint32(L) < uint32(K) {
		goto aj
	}
	w = L
ak:
	if 513 <= uint32(w) {
		goto al
	}
	m.StepsLeft = b - 1
	Fn450(m, l, h, J, 512, base.B2i32(uint32(h) < 65))
	a = m.M
	b = m.StepsLeft
am:
	m.G0 = J + 4096
	goto g
an:
	m.StepsLeft = b - 1
	Fn193(m, 4, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	K = as
	goto ai
aj:
	w = K
	goto ak
al:
	if 536870911 < uint32(L) {
		goto i
	}
	N = w << 3
	if 2147483645 <= uint32(N) {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn1061(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn450(m, l, h, O, w, base.B2i32(uint32(h) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto am
Q:
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(x)+12)))
	y = S
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = l + y
	bv = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U+8))) = bv
	if y == 0 {
		aw = l
		goto ap
	}
	av = y - 8
	be = int32(*(*uint8)(unsafe.Add(a, uint32(U-5))))
	if uint32(au) < uint32(be) {
		y = av
		goto ao
	}
	aw = l + av + 8
ap:
	*(*int64)(unsafe.Add(a, uint32(aw))) = base.I64_extend_i32_u(at) | bu<<32
	goto R
S:
	V = I
	goto T
U:
	aA = r
	goto V
W:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(r) {
		goto aq
	}
	aB = f
ar:
	Y = V
	aL = az
	aM = aB
	goto ag
aq:
	aB = bg
	goto ar
a:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	goto c
j:
	aK = k << 3
	if aK == 0 {
		C = B
		goto a
	}
	base.MemoryCopy(m, B, f, aK)
	C = B
	goto a
af:
	aI = W << 3
	if aI != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = W
	aJ = X << 3
	if base.B2i32(536870911 < uint32(k))|base.B2i32(2147483645 <= uint32(aJ)) == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, s+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	p = W
	goto Y
Z:
	t = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(p)) % 32))
	goto aa
ac:
	X = aC
	goto ad
ae:
	if k == z {
		goto c
	}
	if 536870910 < uint32(t) {
		goto d
	}
	q = z << 3
	if 2147483644 < uint32(q) {
		goto d
	}
	if uint32(k) < 11 {
		goto av
	}
	if 536870911 < uint32(k) {
		goto d
	}
	if uint32(X<<3) < 2147483645 {
		goto aw
	}
d:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn193(m, 4, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	aH = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		B = aH
		goto j
	}
	goto b
aw:
	if q == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	aG = Fn1064(m, A, q)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto b
	}
	C = aG
	goto a
av:
	if q == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	aD = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto b
	}
	B = aD
	goto j
ay:
	aE = 0
	m.StepsLeft = b - 1
	aF = Fn10868(m, 4, aE)
	a = m.M
	b = m.StepsLeft
	if aF == aE {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	C = aF
	goto a
as:
	base.MemoryCopy(m, f, A, aI)
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	a0 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | a0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | a0
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if base.B2i32(uint32(e) <= uint32(g))|base.B2i32(uint32(g) < uint32(g)) != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aY = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aY
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aY
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = bn
	goto o
q:
	aQ = bp
	goto r
aA:
	m.StepsLeft = b - 1
	Fn193(m, 4, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = aR
	goto u
v:
	E = ab
	goto w
x:
	if 536870911 < uint32(ac) {
		goto k
	}
	ad = E << 3
	if 2147483645 <= uint32(ad) {
		goto k
	}
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn451(m, n, j, ae, E, base.B2i32(uint32(j) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto y
B:
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	G = ai
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = n + G
	bx = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(ak+8))) = bx
	if G == 0 {
		aV = n
		goto aC
	}
	aU = G - 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ak-5))))
	if uint32(aT) < uint32(bs) {
		G = aU
		goto aB
	}
	aV = n + aU + 8
aC:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(aS) | bw<<32
	goto C
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	a3 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a3
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a3
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, al)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.B2i32(uint32(e) <= uint32(i))|base.B2i32(uint32(i) < uint32(i)) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	a1 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a1
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, al)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, c, O, P, aY, Q, R, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, h, q, ba, S, u, v, w, T, U, x, V, W, X, Y int32
	var Z, aa, ab, y, ac, z, A, ad, bb, bc, r, ae, d, bd, e, be int32
	var af, bf, ag, bg, ah, ai, B, aj, bh, bi, C, bj, bk, s, bl, bm int32
	var bn, bo, g, D, ak, E, al, F, G, am, H, an, ao, ap, aq, ar int32
	var as, I, at, i, J, au, bp, bq, br, bs, K, L, av, f, bt, aw int32
	var bu, bv, bw, t, bx, by, bz, bA, bB, bC, bD, ax, ay, j, az, bE int32
	var bF, bG, aA, aB, bH, bI, bJ, bK, bL, bM, aC, aD, k, aE, bN, bO int32
	var bP, aF, bQ, bR, bS, bT, aG, aH, l, aI, bU, bV, bW, aJ, bX, bY int32
	var N, bZ, b0, b1, b2, aK, aL, n, aM, b3, b4, b5, aN, aO, b6, b7 int32
	var b8, b9, ca, cb, aP, aQ, o, aR, cc, cd, ce, aS, cf, cg, ch, ci int32
	var aT, aU, p, aV, cj, ck, cl, aW, cm int32
	aX = m.G0
	c = aX - 224
	m.G0 = c
	m.StepsLeft = b - 1
	Fn271(m, c+112, l1, l2)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if P == -2147483648 {
		goto E
	}
	base.MemoryCopy(m, c+5, c+117, int32(107))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if (Q^-1|base.B2i32(uint32(R) < 2))&1 == 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aZ != 2 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if a1 == 1 {
		goto F
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+77)))
	if a3 != 128 {
		goto a
	}
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if a5 == 1 {
		goto H
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if a7 != 128 {
		goto a
	}
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	switch a8 - 2 {
	case 0:
		goto f
	case 1:
		goto J
	default:
	}
K:
	h = 0
	q = c + 60
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	switch ba - 2 {
	case 0:
		r = h
		goto b
	case 1:
		goto L
	default:
		z = h
		A = q
	}
g:
	ad = A + z<<4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bb == 115 {
		goto M
	}
N:
	r = 0
b:
	if r == 0 {
		goto a
	}
f:
	ae = 112
	d = c + ae
	base.MemoryCopy(m, d, c, ae)
	bd = m.G0
	e = bd - 16
	m.G0 = e
	be = *(*int32)(unsafe.Add(a, uint32(d)+100))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if af == 1 {
		goto O
	}
	ah = 128
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if ai == ah {
		C = ah
		goto h
	}
	B = c + 201
	aj = ai
P:
	bh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+11)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(B)+1))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi
	C = aj
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+3)) = be
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(C)
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+11)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+11))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = bk
	s = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(s)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bl)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+107)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+109)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bo)
	g = c + 172
	D = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch ak - 2 {
	case 0:
		goto i
	case 1:
		goto Q
	default:
		i = D
		J = g
	}
j:
	au = J + i<<4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bp != 115 {
		goto R
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if bq == 100 {
		goto S
	}
i:
	f = 0
k:
	if f == 0 {
		t = s
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bt != 0 {
		t = s
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aw == 128 {
		t = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+2))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bv)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	t = aw
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(t)
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+19)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(e)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+22)) = by
	if af == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if bz == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+92))
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	switch bB - 1 {
	case 0:
		goto T
	default:
	case 2:
		goto U
	}
d:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if bH == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bI == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
m:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bK != 1 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bL == 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD != 0 {
		goto V
	}
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ != 0 {
		goto X
	}
Y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if bR == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if bS == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aH != 0 {
		goto Z
	}
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bX != 0 {
		goto ab
	}
ac:
	m.G0 = e + 16
p:
	m.G0 = c + 224
	m.StepsLeft = b
	return
E:
	aY = 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	goto p
a:
	bY = 640
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bY)
	N = 0
	if base.B2i32(Q == N)|base.B2i32(R == N) == N {
		goto ad
	}
ae:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	switch b0 - 1 {
	case 0:
		goto af
	default:
	case 2:
		goto ag
	}
e:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if b6 == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b7 == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
q:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if b9 != 1 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ca == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
r:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ != 0 {
		goto ah
	}
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf != 0 {
		goto aj
	}
ak:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if cg == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ch == 0 {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aU != 0 {
		goto al
	}
am:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cm != 0 {
		goto an
	}
ao:
	goto p
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a2 == 0 {
		goto G
	}
	goto a
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a6 != 0 {
		goto a
	}
	goto I
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch a9 {
	case 0:
		goto f
	case 1:
		goto K
	default:
		goto a
	}
L:
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch S {
	case 0:
		r = h
		goto b
	case 1:
		z = h
		A = u
		goto g
	default:
	}
	v = h
	w = S
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 115
	U = int32(uint32(w) >> 1)
	x = U + v
	V = u + x<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W != T {
		Z = T
		aa = W
		goto t
	}
	X = 100
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if Y != X {
		Z = X
		aa = Y
		goto t
	}
	y = x
aq:
	ac = w - U
	if 1 < uint32(ac) {
		v = y
		w = ac
		goto ap
	}
	z = y
	A = u
	goto g
t:
	if uint32(Z) < uint32(aa) {
		goto ar
	}
	ab = x
as:
	y = ab
	goto aq
ar:
	ab = v
	goto as
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bc == 100 {
		r = 1
		goto b
	}
	goto N
O:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if bf != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(d)+92))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		B = ag
		aj = bg
		goto P
	}
	C = 128
	goto h
S:
	switch ak - 2 {
	case 0:
		goto at
	case 1:
		goto au
	default:
		K = g
		L = 1
	}
u:
	if uint32(i) < uint32(L) {
		goto av
	}
	m.StepsLeft = b - 1
	Fn194(m, 22689104)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch al {
	case 0:
		goto i
	case 1:
		i = D
		J = E
		goto j
	default:
	}
	F = al
	G = D
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(uint32(F) >> 1)
	H = am + G
	an = E + H<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ao != 115 {
		aq = 115
		ar = ao
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if ap != 100 {
		aq = 100
		ar = ap
		goto v
	}
	I = H
ax:
	at = F - am
	if 1 < uint32(at) {
		F = at
		G = I
		goto aw
	}
	i = I
	J = E
	goto j
v:
	if uint32(aq&255) < uint32(ar) {
		goto ay
	}
	as = H
az:
	I = as
	goto ax
ay:
	as = G
	goto az
R:
	f = 0
	goto k
at:
	K = 4
	L = 0
	goto u
au:
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = bs
	L = br
	goto u
av:
	av = 4
	f = K + i<<(uint(av)%32) + av
	goto k
w:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto d
U:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ax == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+68))
	j = ay + 8
	az = ax
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if bE == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bF == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
x:
	aA = az - 1
	if aA != 0 {
		j = j + 16
		az = aA
		goto aA
	}
	aB = ay
	goto w
T:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bC == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aB = bD
	goto w
V:
	k = aC + 8
	aE = aD
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k-4))))
	if bN == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bO == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
y:
	aF = aE - 1
	if aF != 0 {
		k = k + 16
		aE = aF
		goto aB
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	l = aG
	aI = aH
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bU == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bV == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
z:
	aJ = aI - 1
	if aJ != 0 {
		l = l + 16
		aI = aJ
		goto aC
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto ae
A:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto e
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aK == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	n = aL + 8
	aM = aK
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if b3 == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b4 == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
B:
	aN = aM - 1
	if aN != 0 {
		n = n + 16
		aM = aN
		goto aD
	}
	aO = aL
	goto A
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b1 == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aO = b2
	goto A
ah:
	o = aP + 8
	aR = aQ
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if cc == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cd == 0 {
		goto C
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
C:
	aS = aR - 1
	if aS != 0 {
		o = o + 16
		aR = aS
		goto aE
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	p = aT
	aV = aU
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cj == 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ck == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p+4)))
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
D:
	aW = aV - 1
	if aW != 0 {
		p = p + 16
		aV = aW
		goto aF
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto ao
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, D, aR, Y, o, aS, p, aT, aU, Z, aV, d, aW, aX, aY int32
	var aZ, aa, ab, E, a0, a1, a2, a3, a4, ac, a5, a6, a7, a8, a9, ba int32
	var bb, bc, s, bd, be, F, bf, bg, bh, bi, G, bj, ad, bk, g, bl int32
	var bm, t, ae, bn, bo, af, u, ag, H, I, bp, i, bq, br, v, bs int32
	var bt, bu, J, bv, bw, ah, bx, ai, K, by, aj, L, ak, N, al, am int32
	var bz, O, bA, bB, P, bC, bD, bE, bF, bG, an, bH, ao, q, bI, bJ int32
	var bK, bL, bM, ap, aq, ar, as, bN, bO, r, bP, bQ, at, bR, e, bS int32
	var bT, bU, bV, au, av, Q, bW, bX, bY, bZ, b0, aw, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, w, b9, ca, R, cb, cc, cd, ce, S, cf, ax, cg int32
	var h, ch, ci, x, cj, y, ck, cl, cm, cn, co, f, cp, ay, cq, cr int32
	var cs, az, ct, cu, cv, cw, cx, T, aA, j, aB, n, cy, cz, z, cA int32
	var cB, aC, U, V, aD, aE, W, cC, cD, X, cE, A, cF int32
	var aF, B, aG, cG, k, aH, aI, aJ, aK, C, aL, cH, l, aM, aN, aO int64
	var aP, cI int64
	_ = cn
	aQ = m.G0
	c = aQ - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch r & 7 {
	case 0:
		x = r
		goto d
	default:
	case 4:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bQ
	at = 1
	if r&at != 0 {
		goto p
	}
	aK = -523986010112
q:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aK
	bR = m.G0
	e = bR - 16
	m.G0 = e
	C = *(*int64)(unsafe.Add(a, uint32(c+40)))
	aL = C & -4294967296
	if aL != -489626271744 {
		goto r
	}
	S = base.I32_wrap_i64(C)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cf&8 != 0 {
		h = S
		goto a
	}
	ax = S
s:
	m.StepsLeft = b - 1
	cg = Fn6706(m, l0, ax)
	a = m.M
	b = m.StepsLeft
	h = cg
a:
	m.G0 = e + 16
	ch = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	x = h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 24
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cj
	if x == 0 {
		goto t
	}
	y = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	cn = 8637760
	co = m.G0
	f = co - 32
	m.G0 = f
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cp
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	if ay == y {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	cx = Fn5881(m, l0, 25515568, cu, ay, cw, cv)
	a = m.M
	b = m.StepsLeft
	T = cx
v:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	if T != 0 {
		goto e
	}
	n = 0
f:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	m.G0 = f + 32
	if n == 0 {
		W = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cA&15 == 5 {
		goto w
	}
	aD = n + 16
	aE = z
x:
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = base.I64_extend_i32_u(aE)
h:
	W = n
g:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	X = W
i:
	m.G0 = c + 48
	m.StepsLeft = b
	return X
y:
	cE = m.G0
	A = cE - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	m.StepsLeft = b - 1
	cF = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = cF
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	aR = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	Y = Fn6707(m, l0, D, aR, c+32)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	o = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch p & 7 {
	case 0:
		t = p
		goto j
	default:
	case 4:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aU
	Z = 1
	if p&Z != 0 {
		goto B
	}
	aF = -523986010112
C:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aF
	aV = m.G0
	d = aV - 16
	m.G0 = d
	B = *(*int64)(unsafe.Add(a, uint32(c+40)))
	aG = B & -4294967296
	if aG != -489626271744 {
		goto D
	}
	G = base.I32_wrap_i64(B)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bj&8 != 0 {
		g = G
		goto b
	}
	ad = G
E:
	m.StepsLeft = b - 1
	bk = Fn6706(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	g = bk
b:
	m.G0 = d + 16
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	t = g
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	if t != 0 {
		goto F
	}
	aq = o
	ar = ae
	as = 0
G:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	X = as
	goto i
z:
	X = 0
	goto i
A:
	m.StepsLeft = b - 1
	aT = Fn6772(m, l0, p&-8, 0)
	a = m.M
	b = m.StepsLeft
	t = aT
	goto j
B:
	aF = base.I64_extend_i32_u(int32(uint32(p)>>(uint(Z)%32))) | -541165879296
	goto C
D:
	if aG == -498216206336 {
		goto H
	}
	k = B
I:
	aa = 0
	if 18446743528248705024 <= uint64(k) {
		goto J
	}
	ab = aa
K:
	switch ab {
	case 0:
		goto L
	default:
	case 2:
		goto M
	case 4:
		goto N
	case 6:
		goto O
	case 8:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 15:
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	g = 0
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	m.StepsLeft = b - 1
	aX = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto T
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	k = cG
	goto I
Q:
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc
	m.StepsLeft = b - 1
	s = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto U
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bd&8 != 0 {
		F = s
		goto k
	}
	m.StepsLeft = b - 1
	be = Fn6706(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = be
k:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	g = F
	goto b
S:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	g = aa
	goto b
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+2112))
	g = bb
	goto b
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+1300))
	g = a8
	goto b
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10])))
	if base.I32_wrap_i64(k) != 0 {
		goto V
	}
	ac = 544
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+ac)))
	g = a5
	goto b
L:
	m.StepsLeft = b - 1
	a2 = Fn1794(m, l0, base.F64_reinterpret_i64(k))
	a = m.M
	b = m.StepsLeft
	g = a2
	goto b
M:
	m.StepsLeft = b - 1
	a1 = Fn1780(m, l0, base.I32_wrap_i64(k))
	a = m.M
	b = m.StepsLeft
	g = a1
	goto b
R:
	E = base.I32_wrap_i64(k)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a0&8 == 0 {
		ad = E
		goto E
	}
	g = E
	goto b
J:
	ab = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto K
V:
	ac = 1876
	goto W
U:
	F = 0
	goto k
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = bo + 72
	u = c + 28
	ag = 16
	H = c + ag
	I = c + 40
	bp = m.G0
	i = bp - ag
	m.G0 = i
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	v = *(*int32)(unsafe.Add(a, uint32(br)+844))
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn6985(m, i, v, l0, bs)
	a = m.M
	b = m.StepsLeft
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bt != 0 {
		goto X
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(bB)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5688(m, i, P, bC)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bD == 0 {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)+376))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+372))
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	an = Fn3241(m, bE, l0, bF+8, bG, H)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto Z
	}
	ao = 0
aa:
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(bA)
	q = ao
c:
	m.G0 = i + 16
	bI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto ab
	}
	ap = 0
ac:
	aq = bL
	ar = bM
	as = ap
	goto G
Y:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	J = int32(uint32(bu) >> 8)
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ah = int32(uint32(bw)>>6) & 31
	if uint32(J) < uint32(ah) {
		goto ad
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ai = bx + (J-ah)<<3
ae:
	aH = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aH
	K = base.I32_wrap_i64(aH)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K+17))))
	if by&24 == 0 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 0 {
		N = ak
		al = 0
		goto l
	}
	q = 1
	goto c
ad:
	ai = v + J<<3 + 16
	goto ae
l:
	am = 1
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if al != bz {
		q = am
		goto c
	}
	if N != 0 {
		goto ag
	}
	aJ = -523986010112
ah:
	*(*int64)(unsafe.Add(a, uint32(i))) = aJ
	m.StepsLeft = b - 1
	Fn1121(m, K, 3, i)
	a = m.M
	b = m.StepsLeft
	q = am
	goto c
af:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int64)(unsafe.Add(a, uint32(K+40)))
	if aI&-4294967296 != -523986010112 {
		goto ai
	}
	L = 0
aj:
	if aj != L {
		N = aj
		al = L
		goto l
	}
	q = 1
	goto c
ai:
	L = base.I32_wrap_i64(aI)
	goto aj
ag:
	aJ = base.I64_extend_i32_u(N) | -489626271744
	goto ah
Z:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an) | -498216206336
	m.StepsLeft = b - 1
	bH = Fn6639(m, l0, af, u, I)
	a = m.M
	b = m.StepsLeft
	ao = bH
	goto aa
ab:
	ap = bI
	goto ac
o:
	m.StepsLeft = b - 1
	bP = Fn6772(m, l0, r&-8, 0)
	a = m.M
	b = m.StepsLeft
	x = bP
	goto d
p:
	aK = base.I64_extend_i32_u(int32(uint32(r)>>(uint(at)%32))) | -541165879296
	goto q
r:
	if aL == -498216206336 {
		goto ak
	}
	l = C
al:
	au = 0
	if 18446743528248705024 <= uint64(l) {
		goto am
	}
	av = au
an:
	switch av {
	case 0:
		goto ao
	default:
	case 2:
		goto ap
	case 4:
		goto aq
	case 6:
		goto ar
	case 8:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 15:
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	h = 0
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bS
	m.StepsLeft = b - 1
	bT = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto aw
	}
	cH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	l = cH
	goto al
at:
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b8
	m.StepsLeft = b - 1
	w = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto ax
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b9&8 != 0 {
		R = w
		goto m
	}
	m.StepsLeft = b - 1
	ca = Fn6706(m, l0, w)
	a = m.M
	b = m.StepsLeft
	R = ca
m:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	h = R
	goto a
av:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	b = m.StepsLeft
	h = au
	goto a
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[10])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+2112))
	h = b7
	goto a
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[10])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+1300))
	h = b4
	goto a
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[10])))
	if base.I32_wrap_i64(l) != 0 {
		goto ay
	}
	aw = 544
az:
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+aw)))
	h = b1
	goto a
ao:
	m.StepsLeft = b - 1
	bY = Fn1794(m, l0, base.F64_reinterpret_i64(l))
	a = m.M
	b = m.StepsLeft
	h = bY
	goto a
ap:
	m.StepsLeft = b - 1
	bX = Fn1780(m, l0, base.I32_wrap_i64(l))
	a = m.M
	b = m.StepsLeft
	h = bX
	goto a
au:
	Q = base.I32_wrap_i64(l)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bW&8 == 0 {
		ax = Q
		goto s
	}
	h = Q
	goto a
am:
	av = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto an
ay:
	aw = 1876
	goto az
ax:
	R = 0
	goto m
t:
	W = 0
	goto g
e:
	aA = 0
	m.StepsLeft = b - 1
	j = Fn3237(m, l0, y, 1, f+20)
	a = m.M
	b = m.StepsLeft
	if j == aA {
		n = aA
		goto f
	}
	aM = base.I64_extend_i32_u(int32(uint32(cm)>>2)&256&65535 | cl<<16)
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aM | -541165879296
	if base.B2i32(aM&96 == 0) == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ck)
	m.StepsLeft = b - 1
	Fn1206(m, j, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(j+32))) = 0
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aB != 0 {
		goto aC
	}
aD:
	n = j
	goto f
u:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+56)))
	az = *(*int32)(unsafe.Add(a, uint32(cs+904)))
	if az == 0 {
		m.StepsLeft = b - 1
		ct = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		T = ct
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = az
	goto e
aA:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(j+32))) = aN
	aO = int64(*(*uint32)(unsafe.Add(a, _consts[7])))
	if aO == aN {
		goto aE
	}
	aP = aO | -498216206336
aF:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aP
	m.StepsLeft = b - 1
	Fn1206(m, j, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto aB
aE:
	aP = -532575944704
	goto aF
aC:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aB) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, j, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto aD
w:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+776))
	if aC == 0 {
		goto h
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if 2 <= uint32(U) {
		goto y
	}
	V = n + 16
	cI = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(V))) = cI&4294967167 | -541165879168
	aD = V
	aE = aC + U<<2 + 488
	goto x
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dk, e, r, av, aw, bz, bA, ax, dl, Y, ay, dm, s, F, A, G int32
	var bB, az, dn, bC, bD, B, H, I, do, bE, dp, dq, aA, t, bF, bG int32
	var i, aB, dr, ds, f, j, bH, J, K, bI, bJ, bK, aC, bL, aD, n int32
	var bM, Z, bN, u, aE, aF, bO, dt, L, bP, bQ, aG, aH, aa, aI, bR int32
	var bS, bT, bU, v, bV, bW, aJ, bX, du, N, bY, bZ, aK, o, ab, ac int32
	var b0, b1, b2, b3, b4, dv, O, b5, b6, aL, aM, b7, aN, b8, aO, aP int32
	var w, b9, dw, P, ca, cb, aQ, aR, cc, aS, cd, ad, Q, dx, c, ce int32
	var ae, aT, dy, cf, cg, aU, dz, dA, ch, aV, C, ci, cj, dB, aW, ck int32
	var cl, dC, aX, aY, cm, aZ, a0, dD, D, cn, co, k, a1, dE, dF, g int32
	var l, cp, R, S, a2, a3, dG, a4, cq, cr, p, cs, af, ct, x, a5 int32
	var a6, cu, dH, T, cv, cw, a7, a8, ag, a9, cx, cy, cz, cA, y, cB int32
	var cC, ba, cD, dI, U, cE, cF, bb, q, ah, ai, cG, cH, cI, cJ, cK int32
	var dJ, V, cL, cM, bc, bd, cN, be, cO, bf, bg, z, cP, dK, W, cQ int32
	var cR, bh, bi, cS, bj, cT, aj, X, dL, d, ak, bk, dM, cU, cV, cW int32
	var dN, dO, cX, bl, E, cY, cZ, dP, bm, c0, c1, dQ, bn, bo, c2, bp int32
	var bq, dR, br, bs int32
	var c3, al, c4, am, an, c5, bt, ao, ap, dS, dT, c6, c7, c8, c9, aq float64
	var da, ar, as, db, bu, at, au, dU, dV, dc, dd, de, h, df float64
	var bv, bw, bx, by, dg, dh, di, dj int64
	dk = m.G0
	e = dk - 16
	m.G0 = e
	if l2 == 0 {
		goto H
	}
	if uint32(l2-37) <= 4294967260 {
		goto I
	}
	r = l2
	av = base.B2i32(l2 == 16)
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bz&16 == 0 {
		goto K
	}
	Y = aw
	ay = bz
L:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ay&64 != 0 {
		goto M
	}
	s = dm
N:
	F = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay&1024 != 0 {
		goto O
	}
	B = s + F<<1
	if F == 0 {
		t = s
		goto e
	}
	H = s
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(I) <= 127 {
		goto Q
	}
	if I == 160 {
		goto k
	}
	bE = 6
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(bE)%32)))+uint32(_consts[11]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(I&63|dp<<(uint(bE)%32))+uint32(_consts[12]))))
	if dq != 1 {
		t = H
		goto e
	}
k:
	aA = H + 2
	if uint32(aA) < uint32(B) {
		H = aA
		goto P
	}
	t = aA
e:
	if t == B {
		goto R
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	bG = base.B2i32(bF == 45)
	switch bF - 43 {
	case 0, 2:
		goto S
	default:
		i = t
		aB = bG
	}
l:
	if av&base.B2i32(2 < B-i) == 0 {
		f = i
		j = r
		goto f
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if dr != 48 {
		f = i
		j = r
		goto f
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if ds|32 != 120 {
		f = i
		j = r
		goto f
	}
	f = i + 4
	j = 16
f:
	bH = e + 12
	c3 = float64(0)
	if uint32(B) <= uint32(f) {
		goto T
	}
	J = f
	al = c3
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bI = K - 48
	bJ = 65535
	bK = bI & bJ
	if base.B2i32(uint32(bK) < 10)|base.B2i32(uint32((K&-33-65)&bJ) < 26) == 0 {
		goto V
	}
	if uint32(bK) <= 9 {
		aC = bI
		goto m
	}
	if uint32((K-65)&65535) <= 25 {
		goto W
	}
	aC = K - 87
m:
	bL = aC & 255
	if j <= bL {
		n = J
		am = al
		goto n
	}
	c4 = base.F64_add(base.F64_mul(al, base.F64_convert_i32_u(j)), base.F64_convert_i32_u(bL))
	aD = J + 2
	if uint32(aD) < uint32(B) {
		J = aD
		al = c4
		goto U
	}
	n = aD
	am = c4
n:
	*(*int32)(unsafe.Add(a, uint32(bH))) = n
	*(*float64)(unsafe.Add(a, uint32(e))) = am
	if base.F64_lt(am, float64(9.007199254740992e+15)) != 0 {
		ad = 1
		goto a
	}
	if j == 10 {
		ad = 0
		goto a
	}
	bM = 1
	if j&(j-bM) != 0 {
		ad = bM
		goto a
	}
	Z = j >> 1
	bN = 0
	u = f
	aE = bN
	aF = bN
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		goto Y
	}
	if u == n {
		goto Z
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bO != 95 {
		goto aa
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	L = dt
	bP = u + 4
ab:
	bQ = L - 48
	if uint32(bQ&65535) <= 9 {
		aG = bQ
		goto o
	}
	if uint32((L-65)&65535) <= 25 {
		goto ac
	}
	aG = L - 87
o:
	aH = bP
	aa = aG & 255
	aI = Z
ad:
	bR = aI >> 1
	if aI&aa == 0 {
		u = aH
		aE = aa
		aF = bR
		goto X
	}
	bS = aH
	bT = aa
	bU = bR
ae:
	v = bS
	bV = bT
	bW = 53
	aJ = bU
	an = float64(1)
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 0 {
		goto ag
	}
	if v == n {
		ap = an
		goto b
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bX != 95 {
		goto ah
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	N = du
	bY = v + 4
ai:
	bZ = N - 48
	if uint32(bZ&65535) <= 9 {
		aK = bZ
		goto p
	}
	if uint32((N-65)&65535) <= 25 {
		goto aj
	}
	aK = N - 87
p:
	o = bY
	ab = aK & 255
	ac = Z
ak:
	b0 = ac >> 1
	b1 = ac & ab
	if b1 != 0 {
		goto al
	}
	c5 = float64(0)
am:
	bt = base.F64_add(base.F64_add(an, an), c5)
	b2 = 1
	b3 = bW - b2
	if uint32(b2) < uint32(b3) {
		v = o
		bV = ab
		bW = b3
		aJ = b0
		an = bt
		goto af
	}
	if 1 < uint32(ac) {
		goto an
	}
	if o == n {
		ap = bt
		goto b
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b4 != 95 {
		goto ao
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	O = dv
	b5 = o + 4
ap:
	b6 = O - 48
	if uint32(b6&65535) <= 9 {
		aL = b6
		goto q
	}
	if uint32((O-65)&65535) <= 25 {
		goto aq
	}
	aL = O - 87
q:
	aM = aL & 255
	b7 = b5
	aN = Z
ar:
	b8 = aM
	aO = 0
	aP = aN
	w = b7
	ao = float64(2)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(aP) {
		goto at
	}
	if w == n {
		goto au
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if b9 != 95 {
		goto av
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	P = dw
	ca = w + 4
aw:
	cb = P - 48
	if uint32(cb&65535) <= 9 {
		aQ = cb
		goto r
	}
	if uint32((P-65)&65535) <= 25 {
		goto ax
	}
	aQ = P - 87
r:
	aR = aQ & 255
	cc = ca
	aS = Z
ay:
	b8 = aR
	aO = aO | base.B2i32(aR&aS != 0)
	aP = aS
	w = cc
	ao = base.F64_add(ao, ao)
	goto as
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return bs
s:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = 0
	goto g
t:
	bs = 1
	goto g
H:
	r = 10
	av = 1
	goto J
I:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 9221120237041090560
	goto t
K:
	bA = 0
	m.StepsLeft = b - 1
	ax = Fn5955(m, aw, l0)
	a = m.M
	b = m.StepsLeft
	if ax == bA {
		bs = bA
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	Y = ax
	ay = dl
	goto L
M:
	s = Y + 8
	goto N
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = dj
	goto t
v:
	br = 0
	dg = base.I64_reinterpret_f64(h)
	dh = dg & 9223372036854775807
	di = 9218868437227405312
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == br)|(base.B2i32(dg == int64(-9223372036854775807-1))|base.B2i32(dh == di)|base.B2i32(uint64(di) < uint64(dh)))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == br)|base.F64_ne(h, base.F64_trunc(h))) == br {
		goto az
	}
	if base.F64_ne(h, h) != 0 {
		goto aA
	}
	df = h
aB:
	dj = base.I64_reinterpret_f64(df)
	goto u
h:
	if av&base.B2i32(1 < A-k) == 0 {
		g = k
		l = r
		goto i
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dE != 48 {
		g = k
		l = r
		goto i
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dF|32 != 120 {
		g = k
		l = r
		goto i
	}
	g = k + 2
	l = 16
i:
	cp = e + 12
	c9 = float64(0)
	if uint32(A) <= uint32(g) {
		goto aC
	}
	R = g
	aq = c9
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a2 = S - 48
	a3 = 255
	dG = base.B2i32(uint32(a2&a3) < 10)
	if dG|base.B2i32(uint32((S&-33-65)&a3) < 26) == 0 {
		goto aE
	}
	if uint32(a2&a3) < 10 {
		a4 = a2
		goto w
	}
	if uint32((S-65)&255) <= 25 {
		goto aF
	}
	a4 = S - 87
w:
	cq = a4 & 255
	if l <= cq {
		p = R
		ar = aq
		goto x
	}
	da = base.F64_add(base.F64_mul(aq, base.F64_convert_i32_u(l)), base.F64_convert_i32_u(cq))
	cr = R + 1
	if cr != A {
		R = cr
		aq = da
		goto aD
	}
	p = A
	ar = da
x:
	*(*int32)(unsafe.Add(a, uint32(cp))) = p
	*(*float64)(unsafe.Add(a, uint32(e))) = ar
	if base.F64_lt(ar, float64(9.007199254740992e+15)) != 0 {
		aj = 1
		goto c
	}
	if l == 10 {
		aj = 0
		goto c
	}
	cs = 1
	if l&(l-cs) != 0 {
		aj = cs
		goto c
	}
	af = l >> 1
	ct = 0
	x = g
	a5 = ct
	a6 = ct
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 0 {
		goto aH
	}
	if x == p {
		goto aI
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cu != 95 {
		goto aJ
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	T = dH
	cv = x + 2
aK:
	cw = T - 48
	if uint32(cw&255) < 10 {
		a7 = cw
		goto y
	}
	if uint32((T-65)&255) <= 25 {
		goto aL
	}
	a7 = T - 87
y:
	a8 = cv
	ag = a7 & 255
	a9 = af
aM:
	cx = a9 >> 1
	if a9&ag == 0 {
		x = a8
		a5 = ag
		a6 = cx
		goto aG
	}
	cy = a8
	cz = ag
	cA = cx
aN:
	y = cy
	cB = cz
	cC = 53
	ba = cA
	as = float64(1)
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != 0 {
		goto aP
	}
	if y == p {
		au = as
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cD != 95 {
		goto aQ
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	U = dI
	cE = y + 2
aR:
	cF = U - 48
	if uint32(cF&255) < 10 {
		bb = cF
		goto z
	}
	if uint32((U-65)&255) <= 25 {
		goto aS
	}
	bb = U - 87
z:
	q = cE
	ah = bb & 255
	ai = af
aT:
	cG = ai >> 1
	cH = ai & ah
	if cH != 0 {
		goto aU
	}
	db = float64(0)
aV:
	bu = base.F64_add(base.F64_add(as, as), db)
	cI = 1
	cJ = cC - cI
	if uint32(cI) < uint32(cJ) {
		y = q
		cB = ah
		cC = cJ
		ba = cG
		as = bu
		goto aO
	}
	if 1 < uint32(ai) {
		goto aW
	}
	if q == p {
		au = bu
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if cK != 95 {
		goto aX
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	V = dJ
	cL = q + 2
aY:
	cM = V - 48
	if uint32(cM&255) < 10 {
		bc = cM
		goto A
	}
	if uint32((V-65)&255) <= 25 {
		goto aZ
	}
	bc = V - 87
A:
	bd = bc & 255
	cN = cL
	be = af
a0:
	cO = bd
	bf = 0
	bg = be
	z = cN
	at = float64(2)
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(bg) {
		goto a2
	}
	if z == p {
		goto a3
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cP != 95 {
		goto a4
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	W = dK
	cQ = z + 2
a5:
	cR = W - 48
	if uint32(cR&255) < 10 {
		bh = cR
		goto B
	}
	if uint32((W-65)&255) <= 25 {
		goto a6
	}
	bh = W - 87
B:
	bi = bh & 255
	cS = cQ
	bj = af
a7:
	cO = bi
	bf = bf | base.B2i32(bi&bj != 0)
	bg = bj
	z = cS
	at = base.F64_add(at, at)
	goto a1
a8:
	k = D + 1
	a1 = co
	goto h
C:
	k = A
	a1 = 0
	goto h
j:
	if D == A {
		goto C
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	co = base.B2i32(cn == 45)
	switch cn - 43 {
	case 0, 2:
		goto a8
	default:
		k = D
		a1 = co
		goto h
	}
O:
	A = s + F
	if F == 0 {
		D = s
		goto j
	}
	G = s
	bB = F
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if 0 <= az {
		goto ba
	}
	if az != -96 {
		D = G
		goto j
	}
bb:
	bC = 1
	bD = bB - bC
	if bD != 0 {
		G = G + bC
		bB = bD
		goto a9
	}
	goto C
ba:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[13]))))
	if dn != 0 {
		goto bb
	}
	D = G
	goto j
Q:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[13]))))
	if do != 0 {
		goto k
	}
	t = H
	goto e
R:
	i = B
	aB = 0
	goto l
S:
	i = t + 2
	aB = bG
	goto l
bc:
	if ad == 0 {
		goto bd
	}
be:
	c6 = *(*float64)(unsafe.Add(a, uint32(e)))
	if aB != 0 {
		goto bf
	}
	c7 = c6
bg:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == dD {
		goto bh
	}
	c8 = c7
bi:
	h = c8
	goto v
a:
	goto bc
b:
	*(*float64)(unsafe.Add(a, uint32(e))) = ap
	ad = 1
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	ap = c3
	goto b
V:
	n = J
	am = al
	goto n
W:
	aC = K - 55
	goto m
Y:
	aH = u
	aa = aE
	aI = aF
	goto ad
Z:
	bS = n
	bT = aE
	bU = 0
	goto ae
aa:
	L = bO
	bP = u + 2
	goto ab
ac:
	aG = L - 55
	goto o
ag:
	o = v
	ab = bV
	ac = aJ
	goto ak
ah:
	N = bX
	bY = v + 2
	goto ai
aj:
	aK = N - 55
	goto p
al:
	c5 = float64(1)
	goto am
an:
	aM = ab
	b7 = o
	aN = b0
	goto ar
ao:
	O = b4
	b5 = o + 2
	goto ap
aq:
	aL = O - 55
	goto q
au:
	cd = 0
	ap = base.F64_mul(ao, base.F64_add(bt, base.F64_convert_i32_u((base.B2i32(b1 != cd)|aO)&base.B2i32(aM&aN != cd))))
	goto b
at:
	aR = b8
	cc = w
	aS = aP >> 1
	goto ay
av:
	P = b9
	ca = w + 2
	goto aw
ax:
	aQ = P - 55
	goto r
bd:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dx = m.G0
	c = dx - 96
	m.G0 = c
	ce = 1
	ae = (Q - f) >> (uint(ce) % 32)
	if f == Q {
		goto D
	}
	aT = f
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if dy != 95 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 137438953472
	cg = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cg
	aU = 0
	if 33 <= uint32(ae) {
		goto bl
	}
	ch = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch + ae
	if uint32(f) < uint32(Q) {
		goto bn
	}
	cl = aU
bo:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bv
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bv
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	m.StepsLeft = b - 1
	dS = Fn10893(m, c+56, dC, cl, c+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = dS
	aY = 1
bp:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cm == cg {
		a0 = aY
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
	a0 = aY
E:
	m.G0 = c + 96
	if a0 == 0 {
		goto s
	}
	goto be
bq:
	m.StepsLeft = b - 1
	Fn10874(m, C, cj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bw
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bw
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aZ
	m.StepsLeft = b - 1
	dT = Fn10900(m, c+8, f, ae, c+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = dT
	a0 = ce
	goto E
bk:
	cf = aT + 2
	if Q != cf {
		aT = cf
		goto bj
	}
	goto D
bl:
	m.StepsLeft = b - 1
	dz = Fn1773(m, c+8, ae)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		aY = aU
		goto bp
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = dA
	goto bm
bn:
	aV = f
	C = aU
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if ci != 95 {
		goto bs
	}
	aW = C
bt:
	ck = aV + 2
	if uint32(ck) < uint32(Q) {
		aV = ck
		C = aW
		goto br
	}
	cl = aW
	goto bo
bs:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cj) <= uint32(C) {
		goto bq
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dB+C))) = uint8(ci)
	aW = C + 1
	goto bt
bf:
	c7 = base.F64_neg(c6)
	goto bg
bh:
	c8 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bi
bu:
	if aj == 0 {
		goto bv
	}
bw:
	dc = *(*float64)(unsafe.Add(a, uint32(e)))
	if a1 != 0 {
		goto bx
	}
	dd = dc
by:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == dR {
		goto bz
	}
	de = dd
bA:
	h = de
	goto v
c:
	goto bu
d:
	*(*float64)(unsafe.Add(a, uint32(e))) = au
	aj = 1
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(cp))) = g
	au = c9
	goto d
aE:
	p = R
	ar = aq
	goto x
aF:
	a4 = S - 55
	goto w
aH:
	a8 = x
	ag = a5
	a9 = a6
	goto aM
aI:
	cy = p
	cz = a5
	cA = 0
	goto aN
aJ:
	T = cu
	cv = x + 1
	goto aK
aL:
	a7 = T - 55
	goto y
aP:
	q = y
	ah = cB
	ai = ba
	goto aT
aQ:
	U = cD
	cE = y + 1
	goto aR
aS:
	bb = U - 55
	goto z
aU:
	db = float64(1)
	goto aV
aW:
	bd = ah
	cN = q
	be = cG
	goto a0
aX:
	V = cK
	cL = q + 1
	goto aY
aZ:
	bc = V - 55
	goto A
a3:
	cT = 0
	au = base.F64_mul(at, base.F64_add(bu, base.F64_convert_i32_u((base.B2i32(cH != cT)|bf)&base.B2i32(bd&be != cT))))
	goto d
a2:
	bi = cO
	cS = z
	bj = bg >> 1
	goto a7
a4:
	W = cP
	cQ = z + 1
	goto a5
a6:
	bh = W - 55
	goto B
bv:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = m.G0
	d = dL - 96
	m.G0 = d
	ak = X - g
	if g == X {
		goto F
	}
	bk = g
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dM != 95 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 137438953472
	cV = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cV
	cW = 0
	if 33 <= uint32(ak) {
		goto bD
	}
	cX = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX + ak
	if uint32(g) < uint32(X) {
		goto bF
	}
	c1 = cW
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bx
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bn
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = bx
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bn
	m.StepsLeft = b - 1
	dU = Fn10893(m, d+56, dQ, c1, d+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = dU
	bo = 1
bH:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c2 == cV {
		bq = bo
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	bq = bo
G:
	m.G0 = d + 96
	if bq == 0 {
		goto s
	}
	goto bw
bI:
	m.StepsLeft = b - 1
	Fn10874(m, E, cZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = by
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bp
	m.StepsLeft = b - 1
	dV = Fn10893(m, d+8, g, ak, d+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = dV
	bq = 1
	goto G
bC:
	cU = bk + 1
	if X != cU {
		bk = cU
		goto bB
	}
	goto F
bD:
	m.StepsLeft = b - 1
	dN = Fn1773(m, d+8, ak)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
		cX = dO
		goto bE
	}
	bo = 0
	goto bH
bF:
	bl = g
	E = cW
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cY != 95 {
		goto bK
	}
	bm = E
bL:
	c0 = bl + 1
	if c0 != X {
		bl = c0
		E = bm
		goto bJ
	}
	c1 = bm
	goto bG
bK:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cZ) <= uint32(E) {
		goto bI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dP+E))) = uint8(cY)
	bm = E + 1
	goto bL
bx:
	dd = base.F64_neg(dc)
	goto by
bz:
	de = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bA
az:
	dj = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
	goto u
aA:
	df = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aB
}
func Fn1953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, c, L, aE, aF, N, u, O, q, aG, aH, P, aI, o, Q int32
	var aJ, aK, aL, aM, aN, aO, g, z, aP, R, aQ, S, A, aR, aS, T int32
	var U, aT, aU, V, aV, W, X, aW, aX, Y, aY, l, aZ, a0, a1, Z int32
	var B, a2, a3, r, a4, a5, aa, a6, a7, j, ab, a8, ac, a9, ba, bb int32
	var bc, bd, be, d, C, bf, ad, bg, ae, af, bh, bi, ag, ah, bj, bk int32
	var n, k, D, ai, bl, p, aj, bm, bn, bo, bp, bq, br, h, E, bs int32
	var ak, bt, al, F, bu, bv, am, an, bw, bx, ao, by, ap, aq, bz, bA int32
	var ar, bB, s, bC, bD, bE, bF, bG, bH, bI, t, bJ, G, as, bK, bL int32
	var at, v, e, bM, bN, au, bO, bP, av, bQ, f, bR, aw, bS, bT, w int32
	var bU, ax, bV, bW, H, bX, bY, ay, bZ, az, aA, b0, b1, aB, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, x, I, cb, aC, cc, cd, y, ce, cf int32
	var cg, ch int32
	var ci, aD, J, cj int64
	K = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	L = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + -32
	N = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	u = i + -24
	O = i + -4
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if aH&48 == K {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	m.StepsLeft = b - 1
	cd = Fn1950(m, l0, O, u, 2, l3)
	a = m.M
	b = m.StepsLeft
	y = cd
e:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	m.G0 = c - -64
	m.StepsLeft = b
	return y
j:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if aI&48 != 0 {
		l = q
		goto f
	}
	o = q
	Q = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK != 25437567 {
		l = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+672))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aM == aO {
		l = o
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if g == 0 {
		goto a
	}
	z = g & -1048576
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP != 0 {
		goto a
	}
	R = z - -64
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(g)>>6)&16380-256)))))
	S = int32(uint32(g) >> 3)
	if int32(uint32(aQ)>>(uint(S)%32))&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aR != 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aV == 1 {
		goto a
	}
	W = 1
	X = S&131071 + W
	aW = 0
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(aX)>>(uint(X)%32))&W == aW {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
a:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aY&48 == 0 {
		o = g
		Q = Y
		goto k
	}
	l = g
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if a0&48 != 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1 == 25436536 {
		Z = 0
		m.StepsLeft = b - 1
		Fn11038(m, l0, 123, Z, 1)
		a = m.M
		b = m.StepsLeft
		y = Z
		goto e
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	r = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+792))
	*(*int32)(unsafe.Add(a, uint32(r)+792)) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a5
	aa = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	a7 = Fn1079(m, a6, l0, u)
	a = m.M
	b = m.StepsLeft
	if a7 == aa {
		x = aa
		goto h
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if aD&-4294967296 != -498216206336 {
		goto i
	}
	j = base.I32_wrap_i64(aD)
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if a8&48 != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if a9 != 25437567 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+672))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bb == bd {
		goto q
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if be != 0 {
		n = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if d == 0 {
		n = d
		goto b
	}
	C = d & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if bf != 0 {
		n = d
		goto b
	}
	ad = C - -64
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>6)&16380-256)))))
	ae = int32(uint32(d) >> 3)
	if int32(uint32(bg)>>(uint(ae)%32))&1 != 0 {
		n = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if bh != 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bi == 1 {
		n = d
		goto b
	}
	ag = 1
	ah = ae&131071 + ag
	bj = 0
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(ah)>>3)&32764-256)))))
	if int32(uint32(bk)>>(uint(ah)%32))&ag == bj {
		n = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
b:
	k = n
d:
	if k != 0 {
		goto s
	}
t:
	if k != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if bl&48 != 0 {
		s = D
		goto g
	}
	p = D
	aj = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn != 25437567 {
		s = p
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+672))
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if bp == br {
		s = p
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if h == 0 {
		goto c
	}
	E = h & -1048576
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if bs != 0 {
		goto c
	}
	ak = E - -64
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(h)>>6)&16380-256)))))
	al = int32(uint32(h) >> 3)
	if int32(uint32(bt)>>(uint(al)%32))&1 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if bu != 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if by == 1 {
		goto c
	}
	ap = 1
	aq = al&131071 + ap
	bz = 0
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(aq)>>3)&32764-256)))))
	if int32(uint32(bA)>>(uint(aq)%32))&ap == bz {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
c:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bB&48 == 0 {
		p = h
		aj = ar
		goto u
	}
	s = h
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(s) | -498216206336
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -60
	bI = m.G0
	t = bI - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i + -40
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25511640
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = *(*int32)(unsafe.Add(a, uint32(bJ)+584))
	if G == 0 {
		goto w
	}
	as = 8
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32, int32, int32))(m, G, i+-52, t+as)
	a = m.M
	b = m.StepsLeft
	at = 16
	m.G0 = t + at
	v = m.G0
	e = v + -64
	m.G0 = e
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v + -36
	J = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25362028
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	au = 56
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l0 + au
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bM
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v + -8
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = -541165878619
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[10])))
	av = bP + 692
	bQ = m.G0
	f = bQ - 32
	m.G0 = f
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + as
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bR
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bS = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+au)))
	w = *(*int32)(unsafe.Add(a, uint32(bT)+844))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn6985(m, f+24, w, l0, bU)
	a = m.M
	b = m.StepsLeft
	ax = f + at
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bV != 0 {
		goto x
	}
	aA = 0
	m.StepsLeft = b - 1
	b0 = Fn6640(m, l0, aw+72, av, ax)
	a = m.M
	b = m.StepsLeft
	if b0 == aA {
		aB = aA
		goto y
	}
z:
	m.StepsLeft = b - 1
	b1 = Fn5157(m, l0, ax, 25355312, v+-56, u, 0)
	a = m.M
	b = m.StepsLeft
	aB = b1
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	m.G0 = f + 32
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	m.G0 = e - -64
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if aB == 0 {
		x = 0
		goto h
	}
i:
	m.StepsLeft = b - 1
	ca = Fn1950(m, l0, O, u, 2, l3)
	a = m.M
	b = m.StepsLeft
	x = ca
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = B
	if B != 0 {
		goto A
	}
	aC = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aC
	if I == 0 {
		y = x
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(I)+792))
	*(*int32)(unsafe.Add(a, uint32(I)+792)) = cc - 1
	y = x
	goto e
l:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = 7
	U = g & T
	if U == T {
		goto C
	}
	V = U
D:
	m.StepsLeft = b - 1
	Fn3508(m, aS, g&-8, V)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[14])))
	V = aU
	goto D
o:
	k = j
	goto d
p:
	k = j
	goto d
q:
	k = j
	goto d
r:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	k = d
	goto d
s:
	if k != j {
		j = k
		goto n
	}
	goto t
v:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	am = 7
	an = h & am
	if an == am {
		goto E
	}
	ao = an
F:
	m.StepsLeft = b - 1
	Fn3508(m, bv, h&-8, ao)
	a = m.M
	b = m.StepsLeft
	goto c
E:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[14])))
	ao = bx
	goto F
w:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8595008
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	H = int32(uint32(bW) >> 8)
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ay = int32(uint32(bY)>>6) & 31
	if uint32(H) < uint32(ay) {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	az = bZ + (H-ay)<<3
H:
	cj = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cj
	goto z
G:
	az = w + H<<3 + 16
	goto H
A:
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = cb
	goto B
}
func Fn2654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, l, H, Y, t, Z, aO, aP, u, aa, I, J, ab, aQ, aR int32
	var aS, ac, aT, aU, aV, aW, aX, K, h, ad, c, i, d, n, aY, o int32
	var aZ, p, a0, v, a1, w, ae, x, L, af, ag, y, N, a2, O, z int32
	var P, Q, ah, ai, j, k, e, q, a3, r, a4, s, a5, A, a6, B int32
	var aj, C, R, ak, al, D, S, a7, T, E, U, V, am, a8, F, an int32
	var ao, ap, a9, W, aq, ar, ba, bb, as, at, bc, au, bd, av, aw, ax int32
	var be, ay, az, bf, bg, G, bh, aA, aB, bi, X, bj, bk, aC, bl, aD int32
	var bm, aE, aF, aG, bn, aH, aI, bo, aJ, bp, bq, aK, br, aL, bs, aM int32
	var f int32
	_, _ = a2, a7
	aN = m.G0
	g = aN - 16
	m.G0 = g
	l = l0 + 624
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = l + H<<5
	t = l0 + 948
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Z != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn3324(m, t, g+13, l1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		f = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = aX
	h = aW
	ad = aV + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (K - 1) & 3
	c = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(d) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aC<<5)+624)))
	if bl != 70 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if aD == 0 {
		goto p
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if bm != 3 {
		goto b
	}
q:
	aE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 333, aE, 1)
	a = m.M
	b = m.StepsLeft
	f = aE
	goto a
d:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bi == 2 {
		goto r
	}
	X = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bj + X
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bk - X) & 3
	f = X
	goto a
s:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, t, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	f = aA
	goto a
t:
	bg = m.G0
	G = bg - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto u
	}
	az = g + 15
	m.StepsLeft = b - 1
	bf = Fn3324(m, t, az, l1)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		aB = az
		goto d
	}
	f = 0
	goto a
f:
	an = F & 255
	if int32(1)<<(uint(an)%32)&16391 != 0 {
		goto v
	}
	ao = 0
w:
	if ao != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aq = W & 6
	if W&16384 != 0 {
		goto x
	}
	ar = 0
y:
	if ar != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ba<<5)+624)))
	if bb != 58 {
		goto g
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 147, as, 1)
	a = m.M
	b = m.StepsLeft
	f = as
	goto a
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	u = aO - aP
	aa = u + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(I) <= uint32(aa) {
		goto s
	}
	if uint32(I) <= uint32(u) {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+u<<2)))
	if uint32(J) < uint32(aQ) {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab+aa<<2)))
	if !(uint32(aR) <= uint32(J)) {
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+(H+1)&3<<5))))
		F = aS
		goto f
	}
z:
	ac = (H + 1) & 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l+ac<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aT)
	K = ac
	h = J
	ad = Z
	goto n
h:
	ai = l + K<<5
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(k) < uint32(e) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn10874(m, y, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, v, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aY) <= uint32(h) {
		goto F
	}
	w = 0
G:
	ae = d - 2
	if uint32(ae) <= uint32(w) {
		goto H
	}
	x = w
	L = ae
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = int32(uint32(L-x)>>(uint(af)%32)) + x
	y = ag + af
	if uint32(d) <= uint32(y) {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	a2 = base.B2i32(uint32(h) < uint32(N))
	if uint32(h) < uint32(N) {
		goto J
	}
	O = L
K:
	if uint32(h) < uint32(N) {
		goto L
	}
	z = y
M:
	if uint32(z) < uint32(O) {
		x = z
		L = O
		goto I
	}
	P = z
N:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = P
	Q = P
i:
	ah = Q
	goto h
F:
	o = i + 1
	if uint32(d) <= uint32(o) {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(h) < uint32(aZ) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(d) <= uint32(p) {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(h) < uint32(a0) {
		Q = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	v = i + 3
	if uint32(d) <= uint32(v) {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+v<<2)))
	if uint32(h) < uint32(a1) {
		Q = p
		goto i
	}
	w = v
	goto G
O:
	ah = i
	goto h
H:
	P = w
	goto N
J:
	O = ag
	goto K
L:
	z = x
	goto M
j:
	if ah != am {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	F = a8
	goto f
P:
	m.StepsLeft = b - 1
	Fn10874(m, D, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn10874(m, A, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	if uint32(a3) <= uint32(j) {
		goto T
	}
	B = 0
U:
	aj = e - 2
	if uint32(aj) <= uint32(B) {
		goto V
	}
	C = B
	R = aj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = int32(uint32(R-C)>>(uint(ak)%32)) + C
	D = al + ak
	if uint32(e) <= uint32(D) {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(q+D<<2)))
	a7 = base.B2i32(uint32(j) < uint32(S))
	if uint32(j) < uint32(S) {
		goto X
	}
	T = R
Y:
	if uint32(j) < uint32(S) {
		goto Z
	}
	E = D
aa:
	if uint32(E) < uint32(T) {
		C = E
		R = T
		goto W
	}
	U = E
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
k:
	am = V
	goto j
T:
	r = k + 1
	if uint32(e) <= uint32(r) {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q+r<<2)))
	if uint32(j) < uint32(a4) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	s = k + 2
	if uint32(e) <= uint32(s) {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if uint32(j) < uint32(a5) {
		V = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = s
	A = k + 3
	if uint32(e) <= uint32(A) {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+A<<2)))
	if uint32(j) < uint32(a6) {
		V = s
		goto k
	}
	B = A
	goto U
ac:
	am = k
	goto j
V:
	U = B
	goto ab
X:
	T = al
	goto Y
Z:
	E = C
	goto aa
v:
	ao = base.B2i32(uint32(an) <= 14)
	goto w
g:
	at = 32772
	if W&at == at {
		goto ad
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+au<<5)+624)))
	if bd != 71 {
		aC = au
		goto c
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 311, av, 1)
	a = m.M
	b = m.StepsLeft
	f = av
	goto a
x:
	ar = aq
	goto y
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aC = bc
	goto c
u:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (be + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aB = l + ay<<5
	goto d
r:
	f = 1
	goto a
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aF != 0 {
		goto ae
	}
	aI = g + 14
	m.StepsLeft = b - 1
	bo = Fn3324(m, t, aI, l1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto l
	}
	aJ = aI
af:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bp == F&255 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bq + aK
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - aK) & 3
l:
	aL = F & 255
	if uint32(aL) <= 125 {
		goto ag
	}
	aM = 8573029
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, g, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
p:
	if aq == 0 {
		goto q
	}
	goto b
ae:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - aG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = (bn + aG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aJ = l + aH<<5
	goto af
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[15])))
	aM = bs
	goto ah
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, j, k, L, af, N, ag, aR, aS, t, ah, O, P, ai, aT, aU int32
	var aV, aj, aW, aX, aY, aZ, a0, Q, f, ak, c, g, d, l, a1, n int32
	var a2, o, a3, u, a4, v, al, w, R, am, an, x, S, a5, T, y int32
	var U, V, ao, ap, h, i, e, p, a6, q, a7, r, a8, z, a9, A int32
	var aq, B, W, ar, as, C, X, ba, Y, D, Z, aa, at, bb, au, E int32
	var av, aw, ax, bc, ay, az, bd, aA, be, bf, aB, bg, aC, aD, aE, F int32
	var G, bh, bi, H, ab, aF, aG, bj, bk, bl, ac, bm, s, aH, aI, bn int32
	var aJ, aK, bo, aL, aM, aN, ad, aO, bp, bq, ae, br, I, bs, aP, bt int32
	var J, bu, K int32
	_, _ = a5, ba
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	k = l0 + 624
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = k + L<<5
	N = l0 + 948
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn3324(m, N, j+14, 1)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = a0
	f = aZ
	ak = aY + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Q - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
o:
	bt = m.G0
	J = bt - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	m.StepsLeft = b - 1
	bu = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = 0
	goto a
p:
	aP = 0
	m.StepsLeft = b - 1
	Fn11114(m, N, 134, aP, 1)
	a = m.M
	b = m.StepsLeft
	K = aP
	goto a
q:
	br = m.G0
	I = br - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto s
	}
	az = j + 15
	m.StepsLeft = b - 1
	bd = Fn3324(m, N, az, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto e
	}
	aA = az
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if be == E&255 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bf + aB
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bg - aB) & 3
e:
	aC = l0 + 624
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = aD << 5
	F = aC + aE
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((G-17)&255) <= 1 {
		goto u
	}
	aJ = 255
	aK = (G&aJ - 25) & aJ
	if uint32(aK) <= 81 {
		goto v
	}
	aL = 0
w:
	aM = aE
	aN = G
	ad = aL
x:
	aO = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aM+628)))
	m.StepsLeft = b - 1
	bq = Fn2679(m, l0, ad, bp, l1, aN&255)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto y
	}
	ae = aO
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto d
	}
	K = aO
	goto a
f:
	if uint32((E-56)&255) < 16 {
		goto c
	}
	av = E & 255
	if uint32(av-73) < 6 {
		goto c
	}
	if av != 17 {
		goto r
	}
	goto c
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	t = aR - aS
	ah = t + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(O) <= uint32(ah) {
		goto p
	}
	if uint32(O) <= uint32(t) {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(ai+t<<2)))
	if uint32(P) < uint32(aT) {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai+ah<<2)))
	if !(uint32(aU) <= uint32(P)) {
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(k+(L+1)&3<<5))))
		E = aV
		goto f
	}
A:
	aj = (L + 1) & 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+aj<<5))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aW)
	Q = aj
	f = P
	ak = ag
	goto m
g:
	ap = k + Q<<5
	h = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, x, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, u, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if uint32(a1) <= uint32(f) {
		goto G
	}
	v = 0
H:
	al = d - 2
	if uint32(al) <= uint32(v) {
		goto I
	}
	w = v
	R = al
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = int32(uint32(R-w)>>(uint(am)%32)) + w
	x = an + am
	if uint32(d) <= uint32(x) {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+x<<2)))
	a5 = base.B2i32(uint32(f) < uint32(S))
	if uint32(f) < uint32(S) {
		goto K
	}
	T = R
L:
	if uint32(f) < uint32(S) {
		goto M
	}
	y = x
N:
	if uint32(y) < uint32(T) {
		w = y
		R = T
		goto J
	}
	U = y
O:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
h:
	ao = V
	goto g
G:
	n = g + 1
	if uint32(d) <= uint32(n) {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	if uint32(f) < uint32(a2) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	o = g + 2
	if uint32(d) <= uint32(o) {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	if uint32(f) < uint32(a3) {
		V = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	u = g + 3
	if uint32(d) <= uint32(u) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+u<<2)))
	if uint32(f) < uint32(a4) {
		V = o
		goto h
	}
	v = u
	goto H
P:
	ao = g
	goto g
I:
	U = v
	goto O
K:
	T = an
	goto L
M:
	y = w
	goto N
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ao != at {
		goto Q
	}
	au = bb
R:
	E = au
	goto f
S:
	m.StepsLeft = b - 1
	Fn10874(m, C, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, z, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	if uint32(a6) <= uint32(h) {
		goto W
	}
	A = 0
X:
	aq = e - 2
	if uint32(aq) <= uint32(A) {
		goto Y
	}
	B = A
	W = aq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = int32(uint32(W-B)>>(uint(ar)%32)) + B
	C = as + ar
	if uint32(e) <= uint32(C) {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	ba = base.B2i32(uint32(h) < uint32(X))
	if uint32(h) < uint32(X) {
		goto aa
	}
	Y = W
ab:
	if uint32(h) < uint32(X) {
		goto ac
	}
	D = C
ad:
	if uint32(D) < uint32(Y) {
		B = D
		W = Y
		goto Z
	}
	Z = D
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = Z
	aa = Z
j:
	at = aa
	goto i
W:
	q = i + 1
	if uint32(e) <= uint32(q) {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(h) < uint32(a7) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	r = i + 2
	if uint32(e) <= uint32(r) {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	if uint32(h) < uint32(a8) {
		aa = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	z = i + 3
	if uint32(e) <= uint32(z) {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+z<<2)))
	if uint32(h) < uint32(a9) {
		aa = r
		goto j
	}
	A = z
	goto X
af:
	at = i
	goto i
Y:
	Z = A
	goto ae
aa:
	Y = as
	goto ab
ac:
	D = B
	goto ad
Q:
	au = 1
	goto R
s:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (bc + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aA = k + ay<<5
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if H&-268435456 == 268435456 {
		goto ag
	}
	ac = H & -268238848
	if ac != 537001984 {
		goto ah
	}
	s = 2
b:
	if s != bi-bh {
		goto ai
	}
	aH = G
aj:
	aI = aD << 5
	bn = *(*int32)(unsafe.Add(a, uint32(aC+aI)+16))
	aM = aI
	aN = aH
	ad = bn
	goto x
ag:
	ab = H & 268435455
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+276))
	if uint32(aG) <= uint32(ab) {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	s = bl
	goto b
ak:
	s = 3
	goto b
ah:
	if ac == 536936448 {
		s = 1
		goto b
	}
	if ac != 536870912 {
		goto ak
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H&65535*12)+uint32(_consts[16])))
	s = bm
	goto b
ai:
	aH = 126
	goto aj
v:
	bo = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[17])))
	aL = bo
	goto w
y:
	ae = ad
	goto z
}
func Fn2784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, l, H, Y, t, Z, aO, aP, u, aa, I, J, ab, aQ, aR int32
	var aS, ac, aT, aU, aV, aW, aX, K, h, ad, c, i, d, n, aY, o int32
	var aZ, p, a0, v, a1, w, ae, x, L, af, ag, y, N, a2, O, z int32
	var P, Q, ah, ai, j, k, e, q, a3, r, a4, s, a5, A, a6, B int32
	var aj, C, R, ak, al, D, S, a7, T, E, U, V, am, a8, F, an int32
	var ao, ap, a9, W, aq, ar, ba, bb, as, at, bc, au, bd, av, aw, ax int32
	var be, ay, az, bf, bg, G, bh, aA, aB, bi, X, bj, bk, aC, bl, aD int32
	var bm, aE, aF, aG, bn, aH, aI, bo, aJ, bp, bq, aK, br, aL, bs, aM int32
	var f int32
	_, _ = a2, a7
	aN = m.G0
	g = aN - 16
	m.G0 = g
	l = l0 + 624
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = l + H<<5
	t = l0 + 936
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Z != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn3341(m, t, g+13, 1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		f = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = aX
	h = aW
	ad = aV + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (K - 1) & 3
	c = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(d) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aC<<5)+624)))
	if bl != 70 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if aD == 0 {
		goto p
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if bm != 3 {
		goto b
	}
q:
	aE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 333, aE, 1)
	a = m.M
	b = m.StepsLeft
	f = aE
	goto a
d:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bi == 2 {
		goto r
	}
	X = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bj + X
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bk - X) & 3
	f = X
	goto a
s:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, t, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	f = aA
	goto a
t:
	bg = m.G0
	G = bg - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto u
	}
	az = g + 15
	m.StepsLeft = b - 1
	bf = Fn3341(m, t, az, 1)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		aB = az
		goto d
	}
	f = 0
	goto a
f:
	an = F & 255
	if int32(1)<<(uint(an)%32)&16391 != 0 {
		goto v
	}
	ao = 0
w:
	if ao != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aq = W & 6
	if W&16384 != 0 {
		goto x
	}
	ar = 0
y:
	if ar != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ba<<5)+624)))
	if bb != 58 {
		goto g
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 147, as, 1)
	a = m.M
	b = m.StepsLeft
	f = as
	goto a
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	u = aO - aP
	aa = u + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(I) <= uint32(aa) {
		goto s
	}
	if uint32(I) <= uint32(u) {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+u<<2)))
	if uint32(J) < uint32(aQ) {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab+aa<<2)))
	if !(uint32(aR) <= uint32(J)) {
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+(H+1)&3<<5))))
		F = aS
		goto f
	}
z:
	ac = (H + 1) & 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l+ac<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aT)
	K = ac
	h = J
	ad = Z
	goto n
h:
	ai = l + K<<5
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(k) < uint32(e) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn10874(m, y, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, v, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aY) <= uint32(h) {
		goto F
	}
	w = 0
G:
	ae = d - 2
	if uint32(ae) <= uint32(w) {
		goto H
	}
	x = w
	L = ae
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = int32(uint32(L-x)>>(uint(af)%32)) + x
	y = ag + af
	if uint32(d) <= uint32(y) {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	a2 = base.B2i32(uint32(h) < uint32(N))
	if uint32(h) < uint32(N) {
		goto J
	}
	O = L
K:
	if uint32(h) < uint32(N) {
		goto L
	}
	z = y
M:
	if uint32(z) < uint32(O) {
		x = z
		L = O
		goto I
	}
	P = z
N:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = P
	Q = P
i:
	ah = Q
	goto h
F:
	o = i + 1
	if uint32(d) <= uint32(o) {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(h) < uint32(aZ) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(d) <= uint32(p) {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(h) < uint32(a0) {
		Q = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	v = i + 3
	if uint32(d) <= uint32(v) {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+v<<2)))
	if uint32(h) < uint32(a1) {
		Q = p
		goto i
	}
	w = v
	goto G
O:
	ah = i
	goto h
H:
	P = w
	goto N
J:
	O = ag
	goto K
L:
	z = x
	goto M
j:
	if ah != am {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	F = a8
	goto f
P:
	m.StepsLeft = b - 1
	Fn10874(m, D, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn10874(m, A, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	if uint32(a3) <= uint32(j) {
		goto T
	}
	B = 0
U:
	aj = e - 2
	if uint32(aj) <= uint32(B) {
		goto V
	}
	C = B
	R = aj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = int32(uint32(R-C)>>(uint(ak)%32)) + C
	D = al + ak
	if uint32(e) <= uint32(D) {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(q+D<<2)))
	a7 = base.B2i32(uint32(j) < uint32(S))
	if uint32(j) < uint32(S) {
		goto X
	}
	T = R
Y:
	if uint32(j) < uint32(S) {
		goto Z
	}
	E = D
aa:
	if uint32(E) < uint32(T) {
		C = E
		R = T
		goto W
	}
	U = E
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
k:
	am = V
	goto j
T:
	r = k + 1
	if uint32(e) <= uint32(r) {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q+r<<2)))
	if uint32(j) < uint32(a4) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	s = k + 2
	if uint32(e) <= uint32(s) {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if uint32(j) < uint32(a5) {
		V = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = s
	A = k + 3
	if uint32(e) <= uint32(A) {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+A<<2)))
	if uint32(j) < uint32(a6) {
		V = s
		goto k
	}
	B = A
	goto U
ac:
	am = k
	goto j
V:
	U = B
	goto ab
X:
	T = al
	goto Y
Z:
	E = C
	goto aa
v:
	ao = base.B2i32(uint32(an) <= 14)
	goto w
g:
	at = 32772
	if W&at == at {
		goto ad
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+au<<5)+624)))
	if bd != 71 {
		aC = au
		goto c
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 311, av, 1)
	a = m.M
	b = m.StepsLeft
	f = av
	goto a
x:
	ar = aq
	goto y
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aC = bc
	goto c
u:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (be + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aB = l + ay<<5
	goto d
r:
	f = 1
	goto a
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aF != 0 {
		goto ae
	}
	aI = g + 14
	m.StepsLeft = b - 1
	bo = Fn3341(m, t, aI, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto l
	}
	aJ = aI
af:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bp == F&255 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bq + aK
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - aK) & 3
l:
	aL = F & 255
	if uint32(aL) <= 125 {
		goto ag
	}
	aM = 8573029
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, g, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
p:
	if aq == 0 {
		goto q
	}
	goto b
ae:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - aG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = (bn + aG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aJ = l + aH<<5
	goto af
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[15])))
	aM = bs
	goto ah
}
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, j, k, L, af, N, ag, aR, aS, t, ah, O, P, ai, aT, aU int32
	var aV, aj, aW, aX, aY, aZ, a0, Q, f, ak, c, g, d, l, a1, n int32
	var a2, o, a3, u, a4, v, al, w, R, am, an, x, S, a5, T, y int32
	var U, V, ao, ap, h, i, e, p, a6, q, a7, r, a8, z, a9, A int32
	var aq, B, W, ar, as, C, X, ba, Y, D, Z, aa, at, bb, au, E int32
	var av, aw, ax, bc, ay, az, bd, aA, be, bf, aB, bg, aC, aD, aE, F int32
	var G, bh, bi, H, ab, aF, aG, bj, bk, bl, ac, bm, s, aH, aI, bn int32
	var aJ, aK, bo, aL, aM, aN, ad, aO, bp, bq, ae, br, I, bs, aP, bt int32
	var J, bu, K int32
	_, _ = a5, ba
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	k = l0 + 624
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = k + L<<5
	N = l0 + 936
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn3341(m, N, j+14, 1)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = a0
	f = aZ
	ak = aY + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Q - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
o:
	bt = m.G0
	J = bt - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	m.StepsLeft = b - 1
	bu = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = 0
	goto a
p:
	aP = 0
	m.StepsLeft = b - 1
	Fn11114(m, N, 134, aP, 1)
	a = m.M
	b = m.StepsLeft
	K = aP
	goto a
q:
	br = m.G0
	I = br - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto s
	}
	az = j + 15
	m.StepsLeft = b - 1
	bd = Fn3341(m, N, az, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto e
	}
	aA = az
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if be == E&255 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bf + aB
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bg - aB) & 3
e:
	aC = l0 + 624
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = aD << 5
	F = aC + aE
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((G-17)&255) <= 1 {
		goto u
	}
	aJ = 255
	aK = (G&aJ - 25) & aJ
	if uint32(aK) <= 81 {
		goto v
	}
	aL = 0
w:
	aM = aE
	aN = G
	ad = aL
x:
	aO = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aM+628)))
	m.StepsLeft = b - 1
	bq = Fn2679(m, l0, ad, bp, l1, aN&255)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto y
	}
	ae = aO
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto d
	}
	K = aO
	goto a
f:
	if uint32((E-56)&255) < 16 {
		goto c
	}
	av = E & 255
	if uint32(av-73) < 6 {
		goto c
	}
	if av != 17 {
		goto r
	}
	goto c
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	t = aR - aS
	ah = t + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(O) <= uint32(ah) {
		goto p
	}
	if uint32(O) <= uint32(t) {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(ai+t<<2)))
	if uint32(P) < uint32(aT) {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai+ah<<2)))
	if !(uint32(aU) <= uint32(P)) {
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(k+(L+1)&3<<5))))
		E = aV
		goto f
	}
A:
	aj = (L + 1) & 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+aj<<5))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aW)
	Q = aj
	f = P
	ak = ag
	goto m
g:
	ap = k + Q<<5
	h = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, x, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, u, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if uint32(a1) <= uint32(f) {
		goto G
	}
	v = 0
H:
	al = d - 2
	if uint32(al) <= uint32(v) {
		goto I
	}
	w = v
	R = al
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = int32(uint32(R-w)>>(uint(am)%32)) + w
	x = an + am
	if uint32(d) <= uint32(x) {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+x<<2)))
	a5 = base.B2i32(uint32(f) < uint32(S))
	if uint32(f) < uint32(S) {
		goto K
	}
	T = R
L:
	if uint32(f) < uint32(S) {
		goto M
	}
	y = x
N:
	if uint32(y) < uint32(T) {
		w = y
		R = T
		goto J
	}
	U = y
O:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
h:
	ao = V
	goto g
G:
	n = g + 1
	if uint32(d) <= uint32(n) {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	if uint32(f) < uint32(a2) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	o = g + 2
	if uint32(d) <= uint32(o) {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	if uint32(f) < uint32(a3) {
		V = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	u = g + 3
	if uint32(d) <= uint32(u) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+u<<2)))
	if uint32(f) < uint32(a4) {
		V = o
		goto h
	}
	v = u
	goto H
P:
	ao = g
	goto g
I:
	U = v
	goto O
K:
	T = an
	goto L
M:
	y = w
	goto N
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ao != at {
		goto Q
	}
	au = bb
R:
	E = au
	goto f
S:
	m.StepsLeft = b - 1
	Fn10874(m, C, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, z, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	if uint32(a6) <= uint32(h) {
		goto W
	}
	A = 0
X:
	aq = e - 2
	if uint32(aq) <= uint32(A) {
		goto Y
	}
	B = A
	W = aq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = int32(uint32(W-B)>>(uint(ar)%32)) + B
	C = as + ar
	if uint32(e) <= uint32(C) {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	ba = base.B2i32(uint32(h) < uint32(X))
	if uint32(h) < uint32(X) {
		goto aa
	}
	Y = W
ab:
	if uint32(h) < uint32(X) {
		goto ac
	}
	D = C
ad:
	if uint32(D) < uint32(Y) {
		B = D
		W = Y
		goto Z
	}
	Z = D
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = Z
	aa = Z
j:
	at = aa
	goto i
W:
	q = i + 1
	if uint32(e) <= uint32(q) {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(h) < uint32(a7) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	r = i + 2
	if uint32(e) <= uint32(r) {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	if uint32(h) < uint32(a8) {
		aa = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	z = i + 3
	if uint32(e) <= uint32(z) {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+z<<2)))
	if uint32(h) < uint32(a9) {
		aa = r
		goto j
	}
	A = z
	goto X
af:
	at = i
	goto i
Y:
	Z = A
	goto ae
aa:
	Y = as
	goto ab
ac:
	D = B
	goto ad
Q:
	au = 1
	goto R
s:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (bc + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aA = k + ay<<5
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if H&-268435456 == 268435456 {
		goto ag
	}
	ac = H & -268238848
	if ac != 537001984 {
		goto ah
	}
	s = 2
b:
	if s != bi-bh {
		goto ai
	}
	aH = G
aj:
	aI = aD << 5
	bn = *(*int32)(unsafe.Add(a, uint32(aC+aI)+16))
	aM = aI
	aN = aH
	ad = bn
	goto x
ag:
	ab = H & 268435455
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+276))
	if uint32(aG) <= uint32(ab) {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	s = bl
	goto b
ak:
	s = 3
	goto b
ah:
	if ac == 536936448 {
		s = 1
		goto b
	}
	if ac != 536870912 {
		goto ak
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H&65535*12)+uint32(_consts[16])))
	s = bm
	goto b
ai:
	aH = 126
	goto aj
v:
	bo = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[17])))
	aL = bo
	goto w
y:
	ae = ad
	goto z
}
func Fn2843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, l, H, Y, t, Z, aO, aP, u, aa, I, J, ab, aQ, aR int32
	var aS, ac, aT, aU, aV, aW, aX, K, h, ad, c, i, d, n, aY, o int32
	var aZ, p, a0, v, a1, w, ae, x, L, af, ag, y, N, a2, O, z int32
	var P, Q, ah, ai, j, k, e, q, a3, r, a4, s, a5, A, a6, B int32
	var aj, C, R, ak, al, D, S, a7, T, E, U, V, am, a8, F, an int32
	var ao, ap, a9, W, aq, ar, ba, bb, as, at, bc, au, bd, av, aw, ax int32
	var be, ay, az, bf, bg, G, bh, aA, aB, bi, X, bj, bk, aC, bl, aD int32
	var bm, aE, aF, aG, bn, aH, aI, bo, aJ, bp, bq, aK, br, aL, bs, aM int32
	var f int32
	_, _ = a2, a7
	aN = m.G0
	g = aN - 16
	m.G0 = g
	l = l0 + 624
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = l + H<<5
	t = l0 + 948
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Z != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn3351(m, t, g+13, l1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		f = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = aX
	h = aW
	ad = aV + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (K - 1) & 3
	c = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(d) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aC<<5)+624)))
	if bl != 70 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if aD == 0 {
		goto p
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if bm != 3 {
		goto b
	}
q:
	aE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 333, aE, 1)
	a = m.M
	b = m.StepsLeft
	f = aE
	goto a
d:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bi == 2 {
		goto r
	}
	X = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bj + X
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bk - X) & 3
	f = X
	goto a
s:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, t, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	f = aA
	goto a
t:
	bg = m.G0
	G = bg - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto u
	}
	az = g + 15
	m.StepsLeft = b - 1
	bf = Fn3351(m, t, az, l1)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		aB = az
		goto d
	}
	f = 0
	goto a
f:
	an = F & 255
	if int32(1)<<(uint(an)%32)&16391 != 0 {
		goto v
	}
	ao = 0
w:
	if ao != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aq = W & 6
	if W&16384 != 0 {
		goto x
	}
	ar = 0
y:
	if ar != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ba<<5)+624)))
	if bb != 58 {
		goto g
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 147, as, 1)
	a = m.M
	b = m.StepsLeft
	f = as
	goto a
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	u = aO - aP
	aa = u + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(I) <= uint32(aa) {
		goto s
	}
	if uint32(I) <= uint32(u) {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+u<<2)))
	if uint32(J) < uint32(aQ) {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab+aa<<2)))
	if !(uint32(aR) <= uint32(J)) {
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+(H+1)&3<<5))))
		F = aS
		goto f
	}
z:
	ac = (H + 1) & 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l+ac<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aT)
	K = ac
	h = J
	ad = Z
	goto n
h:
	ai = l + K<<5
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(k) < uint32(e) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn10874(m, y, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, v, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aY) <= uint32(h) {
		goto F
	}
	w = 0
G:
	ae = d - 2
	if uint32(ae) <= uint32(w) {
		goto H
	}
	x = w
	L = ae
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = int32(uint32(L-x)>>(uint(af)%32)) + x
	y = ag + af
	if uint32(d) <= uint32(y) {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	a2 = base.B2i32(uint32(h) < uint32(N))
	if uint32(h) < uint32(N) {
		goto J
	}
	O = L
K:
	if uint32(h) < uint32(N) {
		goto L
	}
	z = y
M:
	if uint32(z) < uint32(O) {
		x = z
		L = O
		goto I
	}
	P = z
N:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = P
	Q = P
i:
	ah = Q
	goto h
F:
	o = i + 1
	if uint32(d) <= uint32(o) {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(h) < uint32(aZ) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(d) <= uint32(p) {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(h) < uint32(a0) {
		Q = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	v = i + 3
	if uint32(d) <= uint32(v) {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+v<<2)))
	if uint32(h) < uint32(a1) {
		Q = p
		goto i
	}
	w = v
	goto G
O:
	ah = i
	goto h
H:
	P = w
	goto N
J:
	O = ag
	goto K
L:
	z = x
	goto M
j:
	if ah != am {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	F = a8
	goto f
P:
	m.StepsLeft = b - 1
	Fn10874(m, D, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn10874(m, A, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	if uint32(a3) <= uint32(j) {
		goto T
	}
	B = 0
U:
	aj = e - 2
	if uint32(aj) <= uint32(B) {
		goto V
	}
	C = B
	R = aj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = int32(uint32(R-C)>>(uint(ak)%32)) + C
	D = al + ak
	if uint32(e) <= uint32(D) {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(q+D<<2)))
	a7 = base.B2i32(uint32(j) < uint32(S))
	if uint32(j) < uint32(S) {
		goto X
	}
	T = R
Y:
	if uint32(j) < uint32(S) {
		goto Z
	}
	E = D
aa:
	if uint32(E) < uint32(T) {
		C = E
		R = T
		goto W
	}
	U = E
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
k:
	am = V
	goto j
T:
	r = k + 1
	if uint32(e) <= uint32(r) {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q+r<<2)))
	if uint32(j) < uint32(a4) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	s = k + 2
	if uint32(e) <= uint32(s) {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if uint32(j) < uint32(a5) {
		V = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = s
	A = k + 3
	if uint32(e) <= uint32(A) {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+A<<2)))
	if uint32(j) < uint32(a6) {
		V = s
		goto k
	}
	B = A
	goto U
ac:
	am = k
	goto j
V:
	U = B
	goto ab
X:
	T = al
	goto Y
Z:
	E = C
	goto aa
v:
	ao = base.B2i32(uint32(an) <= 14)
	goto w
g:
	at = 32772
	if W&at == at {
		goto ad
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+au<<5)+624)))
	if bd != 71 {
		aC = au
		goto c
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 311, av, 1)
	a = m.M
	b = m.StepsLeft
	f = av
	goto a
x:
	ar = aq
	goto y
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aC = bc
	goto c
u:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (be + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aB = l + ay<<5
	goto d
r:
	f = 1
	goto a
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aF != 0 {
		goto ae
	}
	aI = g + 14
	m.StepsLeft = b - 1
	bo = Fn3351(m, t, aI, l1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto l
	}
	aJ = aI
af:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bp == F&255 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bq + aK
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - aK) & 3
l:
	aL = F & 255
	if uint32(aL) <= 125 {
		goto ag
	}
	aM = 8573029
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, g, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
p:
	if aq == 0 {
		goto q
	}
	goto b
ae:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - aG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = (bn + aG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aJ = l + aH<<5
	goto af
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[15])))
	aM = bs
	goto ah
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, j, k, L, af, N, ag, aR, aS, t, ah, O, P, ai, aT, aU int32
	var aV, aj, aW, aX, aY, aZ, a0, Q, f, ak, c, g, d, l, a1, n int32
	var a2, o, a3, u, a4, v, al, w, R, am, an, x, S, a5, T, y int32
	var U, V, ao, ap, h, i, e, p, a6, q, a7, r, a8, z, a9, A int32
	var aq, B, W, ar, as, C, X, ba, Y, D, Z, aa, at, bb, au, E int32
	var av, aw, ax, bc, ay, az, bd, aA, be, bf, aB, bg, aC, aD, aE, F int32
	var G, bh, bi, H, ab, aF, aG, bj, bk, bl, ac, bm, s, aH, aI, bn int32
	var aJ, aK, bo, aL, aM, aN, ad, aO, bp, bq, ae, br, I, bs, aP, bt int32
	var J, bu, K int32
	_, _ = a5, ba
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	k = l0 + 624
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = k + L<<5
	N = l0 + 948
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn3351(m, N, j+14, 1)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = a0
	f = aZ
	ak = aY + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Q - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
o:
	bt = m.G0
	J = bt - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	m.StepsLeft = b - 1
	bu = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = 0
	goto a
p:
	aP = 0
	m.StepsLeft = b - 1
	Fn11114(m, N, 134, aP, 1)
	a = m.M
	b = m.StepsLeft
	K = aP
	goto a
q:
	br = m.G0
	I = br - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto s
	}
	az = j + 15
	m.StepsLeft = b - 1
	bd = Fn3351(m, N, az, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto e
	}
	aA = az
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if be == E&255 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bf + aB
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bg - aB) & 3
e:
	aC = l0 + 624
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = aD << 5
	F = aC + aE
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((G-17)&255) <= 1 {
		goto u
	}
	aJ = 255
	aK = (G&aJ - 25) & aJ
	if uint32(aK) <= 81 {
		goto v
	}
	aL = 0
w:
	aM = aE
	aN = G
	ad = aL
x:
	aO = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aM+628)))
	m.StepsLeft = b - 1
	bq = Fn2679(m, l0, ad, bp, l1, aN&255)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto y
	}
	ae = aO
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto d
	}
	K = aO
	goto a
f:
	if uint32((E-56)&255) < 16 {
		goto c
	}
	av = E & 255
	if uint32(av-73) < 6 {
		goto c
	}
	if av != 17 {
		goto r
	}
	goto c
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	t = aR - aS
	ah = t + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(O) <= uint32(ah) {
		goto p
	}
	if uint32(O) <= uint32(t) {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(ai+t<<2)))
	if uint32(P) < uint32(aT) {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai+ah<<2)))
	if !(uint32(aU) <= uint32(P)) {
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(k+(L+1)&3<<5))))
		E = aV
		goto f
	}
A:
	aj = (L + 1) & 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+aj<<5))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aW)
	Q = aj
	f = P
	ak = ag
	goto m
g:
	ap = k + Q<<5
	h = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, x, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, u, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if uint32(a1) <= uint32(f) {
		goto G
	}
	v = 0
H:
	al = d - 2
	if uint32(al) <= uint32(v) {
		goto I
	}
	w = v
	R = al
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = int32(uint32(R-w)>>(uint(am)%32)) + w
	x = an + am
	if uint32(d) <= uint32(x) {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+x<<2)))
	a5 = base.B2i32(uint32(f) < uint32(S))
	if uint32(f) < uint32(S) {
		goto K
	}
	T = R
L:
	if uint32(f) < uint32(S) {
		goto M
	}
	y = x
N:
	if uint32(y) < uint32(T) {
		w = y
		R = T
		goto J
	}
	U = y
O:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
h:
	ao = V
	goto g
G:
	n = g + 1
	if uint32(d) <= uint32(n) {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	if uint32(f) < uint32(a2) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	o = g + 2
	if uint32(d) <= uint32(o) {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	if uint32(f) < uint32(a3) {
		V = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	u = g + 3
	if uint32(d) <= uint32(u) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+u<<2)))
	if uint32(f) < uint32(a4) {
		V = o
		goto h
	}
	v = u
	goto H
P:
	ao = g
	goto g
I:
	U = v
	goto O
K:
	T = an
	goto L
M:
	y = w
	goto N
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ao != at {
		goto Q
	}
	au = bb
R:
	E = au
	goto f
S:
	m.StepsLeft = b - 1
	Fn10874(m, C, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, z, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	if uint32(a6) <= uint32(h) {
		goto W
	}
	A = 0
X:
	aq = e - 2
	if uint32(aq) <= uint32(A) {
		goto Y
	}
	B = A
	W = aq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = int32(uint32(W-B)>>(uint(ar)%32)) + B
	C = as + ar
	if uint32(e) <= uint32(C) {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	ba = base.B2i32(uint32(h) < uint32(X))
	if uint32(h) < uint32(X) {
		goto aa
	}
	Y = W
ab:
	if uint32(h) < uint32(X) {
		goto ac
	}
	D = C
ad:
	if uint32(D) < uint32(Y) {
		B = D
		W = Y
		goto Z
	}
	Z = D
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = Z
	aa = Z
j:
	at = aa
	goto i
W:
	q = i + 1
	if uint32(e) <= uint32(q) {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(h) < uint32(a7) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	r = i + 2
	if uint32(e) <= uint32(r) {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	if uint32(h) < uint32(a8) {
		aa = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	z = i + 3
	if uint32(e) <= uint32(z) {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+z<<2)))
	if uint32(h) < uint32(a9) {
		aa = r
		goto j
	}
	A = z
	goto X
af:
	at = i
	goto i
Y:
	Z = A
	goto ae
aa:
	Y = as
	goto ab
ac:
	D = B
	goto ad
Q:
	au = 1
	goto R
s:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (bc + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aA = k + ay<<5
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if H&-268435456 == 268435456 {
		goto ag
	}
	ac = H & -268238848
	if ac != 537001984 {
		goto ah
	}
	s = 2
b:
	if s != bi-bh {
		goto ai
	}
	aH = G
aj:
	aI = aD << 5
	bn = *(*int32)(unsafe.Add(a, uint32(aC+aI)+16))
	aM = aI
	aN = aH
	ad = bn
	goto x
ag:
	ab = H & 268435455
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+276))
	if uint32(aG) <= uint32(ab) {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	s = bl
	goto b
ak:
	s = 3
	goto b
ah:
	if ac == 536936448 {
		s = 1
		goto b
	}
	if ac != 536870912 {
		goto ak
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H&65535*12)+uint32(_consts[16])))
	s = bm
	goto b
ai:
	aH = 126
	goto aj
v:
	bo = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[17])))
	aL = bo
	goto w
y:
	ae = ad
	goto z
}
func Fn2910(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, l, H, Y, t, Z, aO, aP, u, aa, I, J, ab, aQ, aR int32
	var aS, ac, aT, aU, aV, aW, aX, K, h, ad, c, i, d, n, aY, o int32
	var aZ, p, a0, v, a1, w, ae, x, L, af, ag, y, N, a2, O, z int32
	var P, Q, ah, ai, j, k, e, q, a3, r, a4, s, a5, A, a6, B int32
	var aj, C, R, ak, al, D, S, a7, T, E, U, V, am, a8, F, an int32
	var ao, ap, a9, W, aq, ar, ba, bb, as, at, bc, au, bd, av, aw, ax int32
	var be, ay, az, bf, bg, G, bh, aA, aB, bi, X, bj, bk, aC, bl, aD int32
	var bm, aE, aF, aG, bn, aH, aI, bo, aJ, bp, bq, aK, br, aL, bs, aM int32
	var f int32
	_, _ = a2, a7
	aN = m.G0
	g = aN - 16
	m.G0 = g
	l = l0 + 624
	H = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = l + H<<5
	t = l0 + 936
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Z != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn3359(m, t, g+13, 1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		f = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = aX
	h = aW
	ad = aV + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (K - 1) & 3
	c = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(d) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aC<<5)+624)))
	if bl != 70 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if aD == 0 {
		goto p
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if bm != 3 {
		goto b
	}
q:
	aE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 333, aE, 1)
	a = m.M
	b = m.StepsLeft
	f = aE
	goto a
d:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bi == 2 {
		goto r
	}
	X = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bj + X
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bk - X) & 3
	f = X
	goto a
s:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, t, 134, aA, 1)
	a = m.M
	b = m.StepsLeft
	f = aA
	goto a
t:
	bg = m.G0
	G = bg - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto u
	}
	az = g + 15
	m.StepsLeft = b - 1
	bf = Fn3359(m, t, az, 1)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		aB = az
		goto d
	}
	f = 0
	goto a
f:
	an = F & 255
	if int32(1)<<(uint(an)%32)&16391 != 0 {
		goto v
	}
	ao = 0
w:
	if ao != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aq = W & 6
	if W&16384 != 0 {
		goto x
	}
	ar = 0
y:
	if ar != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ba<<5)+624)))
	if bb != 58 {
		goto g
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 147, as, 1)
	a = m.M
	b = m.StepsLeft
	f = as
	goto a
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	u = aO - aP
	aa = u + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(I) <= uint32(aa) {
		goto s
	}
	if uint32(I) <= uint32(u) {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+u<<2)))
	if uint32(J) < uint32(aQ) {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab+aa<<2)))
	if !(uint32(aR) <= uint32(J)) {
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+(H+1)&3<<5))))
		F = aS
		goto f
	}
z:
	ac = (H + 1) & 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l+ac<<5))))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aT)
	K = ac
	h = J
	ad = Z
	goto n
h:
	ai = l + K<<5
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(k) < uint32(e) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn10874(m, y, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, v, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	if uint32(aY) <= uint32(h) {
		goto F
	}
	w = 0
G:
	ae = d - 2
	if uint32(ae) <= uint32(w) {
		goto H
	}
	x = w
	L = ae
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = int32(uint32(L-x)>>(uint(af)%32)) + x
	y = ag + af
	if uint32(d) <= uint32(y) {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	a2 = base.B2i32(uint32(h) < uint32(N))
	if uint32(h) < uint32(N) {
		goto J
	}
	O = L
K:
	if uint32(h) < uint32(N) {
		goto L
	}
	z = y
M:
	if uint32(z) < uint32(O) {
		x = z
		L = O
		goto I
	}
	P = z
N:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = P
	Q = P
i:
	ah = Q
	goto h
F:
	o = i + 1
	if uint32(d) <= uint32(o) {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(h) < uint32(aZ) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	p = i + 2
	if uint32(d) <= uint32(p) {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(h) < uint32(a0) {
		Q = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = p
	v = i + 3
	if uint32(d) <= uint32(v) {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+v<<2)))
	if uint32(h) < uint32(a1) {
		Q = p
		goto i
	}
	w = v
	goto G
O:
	ah = i
	goto h
H:
	P = w
	goto N
J:
	O = ag
	goto K
L:
	z = x
	goto M
j:
	if ah != am {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	F = a8
	goto f
P:
	m.StepsLeft = b - 1
	Fn10874(m, D, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn10874(m, A, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	if uint32(a3) <= uint32(j) {
		goto T
	}
	B = 0
U:
	aj = e - 2
	if uint32(aj) <= uint32(B) {
		goto V
	}
	C = B
	R = aj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = int32(uint32(R-C)>>(uint(ak)%32)) + C
	D = al + ak
	if uint32(e) <= uint32(D) {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(q+D<<2)))
	a7 = base.B2i32(uint32(j) < uint32(S))
	if uint32(j) < uint32(S) {
		goto X
	}
	T = R
Y:
	if uint32(j) < uint32(S) {
		goto Z
	}
	E = D
aa:
	if uint32(E) < uint32(T) {
		C = E
		R = T
		goto W
	}
	U = E
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
k:
	am = V
	goto j
T:
	r = k + 1
	if uint32(e) <= uint32(r) {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q+r<<2)))
	if uint32(j) < uint32(a4) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	s = k + 2
	if uint32(e) <= uint32(s) {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if uint32(j) < uint32(a5) {
		V = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = s
	A = k + 3
	if uint32(e) <= uint32(A) {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+A<<2)))
	if uint32(j) < uint32(a6) {
		V = s
		goto k
	}
	B = A
	goto U
ac:
	am = k
	goto j
V:
	U = B
	goto ab
X:
	T = al
	goto Y
Z:
	E = C
	goto aa
v:
	ao = base.B2i32(uint32(an) <= 14)
	goto w
g:
	at = 32772
	if W&at == at {
		goto ad
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+au<<5)+624)))
	if bd != 71 {
		aC = au
		goto c
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 311, av, 1)
	a = m.M
	b = m.StepsLeft
	f = av
	goto a
x:
	ar = aq
	goto y
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aC = bc
	goto c
u:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (be + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aB = l + ay<<5
	goto d
r:
	f = 1
	goto a
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aF != 0 {
		goto ae
	}
	aI = g + 14
	m.StepsLeft = b - 1
	bo = Fn3359(m, t, aI, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto l
	}
	aJ = aI
af:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bp == F&255 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bq + aK
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - aK) & 3
l:
	aL = F & 255
	if uint32(aL) <= 125 {
		goto ag
	}
	aM = 8573029
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, g, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
p:
	if aq == 0 {
		goto q
	}
	goto b
ae:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - aG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = (bn + aG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aJ = l + aH<<5
	goto af
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[15])))
	aM = bs
	goto ah
}
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, j, k, L, af, N, ag, aR, aS, t, ah, O, P, ai, aT, aU int32
	var aV, aj, aW, aX, aY, aZ, a0, Q, f, ak, c, g, d, l, a1, n int32
	var a2, o, a3, u, a4, v, al, w, R, am, an, x, S, a5, T, y int32
	var U, V, ao, ap, h, i, e, p, a6, q, a7, r, a8, z, a9, A int32
	var aq, B, W, ar, as, C, X, ba, Y, D, Z, aa, at, bb, au, E int32
	var av, aw, ax, bc, ay, az, bd, aA, be, bf, aB, bg, aC, aD, aE, F int32
	var G, bh, bi, H, ab, aF, aG, bj, bk, bl, ac, bm, s, aH, aI, bn int32
	var aJ, aK, bo, aL, aM, aN, ad, aO, bp, bq, ae, br, I, bs, aP, bt int32
	var J, bu, K int32
	_, _ = a5, ba
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	k = l0 + 624
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = k + L<<5
	N = l0 + 936
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn3359(m, N, j+14, 1)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = a0
	f = aZ
	ak = aY + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (Q - 1) & 3
	c = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(c)+532))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(g) < uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
o:
	bt = m.G0
	J = bt - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	m.StepsLeft = b - 1
	bu = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = 0
	goto a
p:
	aP = 0
	m.StepsLeft = b - 1
	Fn11114(m, N, 134, aP, 1)
	a = m.M
	b = m.StepsLeft
	K = aP
	goto a
q:
	br = m.G0
	I = br - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aw != 0 {
		goto s
	}
	az = j + 15
	m.StepsLeft = b - 1
	bd = Fn3359(m, N, az, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto e
	}
	aA = az
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if be == E&255 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bf + aB
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bg - aB) & 3
e:
	aC = l0 + 624
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = aD << 5
	F = aC + aE
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((G-17)&255) <= 1 {
		goto u
	}
	aJ = 255
	aK = (G&aJ - 25) & aJ
	if uint32(aK) <= 81 {
		goto v
	}
	aL = 0
w:
	aM = aE
	aN = G
	ad = aL
x:
	aO = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aM+628)))
	m.StepsLeft = b - 1
	bq = Fn2679(m, l0, ad, bp, l1, aN&255)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto y
	}
	ae = aO
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto d
	}
	K = aO
	goto a
f:
	if uint32((E-56)&255) < 16 {
		goto c
	}
	av = E & 255
	if uint32(av-73) < 6 {
		goto c
	}
	if av != 17 {
		goto r
	}
	goto c
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	t = aR - aS
	ah = t + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(O) <= uint32(ah) {
		goto p
	}
	if uint32(O) <= uint32(t) {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(ai+t<<2)))
	if uint32(P) < uint32(aT) {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai+ah<<2)))
	if !(uint32(aU) <= uint32(P)) {
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(k+(L+1)&3<<5))))
		E = aV
		goto f
	}
A:
	aj = (L + 1) & 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+aj<<5))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aW)
	Q = aj
	f = P
	ak = ag
	goto m
g:
	ap = k + Q<<5
	h = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+532))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < uint32(e) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, x, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn10874(m, u, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn10874(m, n, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if uint32(a1) <= uint32(f) {
		goto G
	}
	v = 0
H:
	al = d - 2
	if uint32(al) <= uint32(v) {
		goto I
	}
	w = v
	R = al
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = int32(uint32(R-w)>>(uint(am)%32)) + w
	x = an + am
	if uint32(d) <= uint32(x) {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+x<<2)))
	a5 = base.B2i32(uint32(f) < uint32(S))
	if uint32(f) < uint32(S) {
		goto K
	}
	T = R
L:
	if uint32(f) < uint32(S) {
		goto M
	}
	y = x
N:
	if uint32(y) < uint32(T) {
		w = y
		R = T
		goto J
	}
	U = y
O:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = U
	V = U
h:
	ao = V
	goto g
G:
	n = g + 1
	if uint32(d) <= uint32(n) {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	if uint32(f) < uint32(a2) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = n
	o = g + 2
	if uint32(d) <= uint32(o) {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+o<<2)))
	if uint32(f) < uint32(a3) {
		V = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = o
	u = g + 3
	if uint32(d) <= uint32(u) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+u<<2)))
	if uint32(f) < uint32(a4) {
		V = o
		goto h
	}
	v = u
	goto H
P:
	ao = g
	goto g
I:
	U = v
	goto O
K:
	T = an
	goto L
M:
	y = w
	goto N
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ao != at {
		goto Q
	}
	au = bb
R:
	E = au
	goto f
S:
	m.StepsLeft = b - 1
	Fn10874(m, C, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn10874(m, z, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, r, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, q, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	if uint32(a6) <= uint32(h) {
		goto W
	}
	A = 0
X:
	aq = e - 2
	if uint32(aq) <= uint32(A) {
		goto Y
	}
	B = A
	W = aq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = int32(uint32(W-B)>>(uint(ar)%32)) + B
	C = as + ar
	if uint32(e) <= uint32(C) {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	ba = base.B2i32(uint32(h) < uint32(X))
	if uint32(h) < uint32(X) {
		goto aa
	}
	Y = W
ab:
	if uint32(h) < uint32(X) {
		goto ac
	}
	D = C
ad:
	if uint32(D) < uint32(Y) {
		B = D
		W = Y
		goto Z
	}
	Z = D
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = Z
	aa = Z
j:
	at = aa
	goto i
W:
	q = i + 1
	if uint32(e) <= uint32(q) {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(h) < uint32(a7) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = q
	r = i + 2
	if uint32(e) <= uint32(r) {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+r<<2)))
	if uint32(h) < uint32(a8) {
		aa = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = r
	z = i + 3
	if uint32(e) <= uint32(z) {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+z<<2)))
	if uint32(h) < uint32(a9) {
		aa = r
		goto j
	}
	A = z
	goto X
af:
	at = i
	goto i
Y:
	Z = A
	goto ae
aa:
	Y = as
	goto ab
ac:
	D = B
	goto ad
Q:
	au = 1
	goto R
s:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw - ax
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (bc + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	aA = k + ay<<5
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if H&-268435456 == 268435456 {
		goto ag
	}
	ac = H & -268238848
	if ac != 537001984 {
		goto ah
	}
	s = 2
b:
	if s != bi-bh {
		goto ai
	}
	aH = G
aj:
	aI = aD << 5
	bn = *(*int32)(unsafe.Add(a, uint32(aC+aI)+16))
	aM = aI
	aN = aH
	ad = bn
	goto x
ag:
	ab = H & 268435455
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+276))
	if uint32(aG) <= uint32(ab) {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	s = bl
	goto b
ak:
	s = 3
	goto b
ah:
	if ac == 536936448 {
		s = 1
		goto b
	}
	if ac != 536870912 {
		goto ak
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H&65535*12)+uint32(_consts[16])))
	s = bm
	goto b
ai:
	aH = 126
	goto aj
v:
	bo = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[17])))
	aL = bo
	goto w
y:
	ae = ad
	goto z
}
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bd, be, b, bf, aj, bg, L, ak, bh, bi, al, bj, bk, bl, am, bm int32
	var bn, bo, N, bp, O, an, bq, br, bs, bt, bu, ao, f, bv, bw, P int32
	var bx, j, by, d, Q, ap, bz, bA, bB, aq, bC, bD, bE, R, bF, e int32
	var S, ar, bG, bH, bI, as, bJ, bK, bL, T, bM, at, bN, bO, bP, bQ int32
	var U, au, bR, bS, n, V, bT, W, bU, bV, bW, av, bX, X, bY, bZ int32
	var aw, o, b0, b1, b2, b3, b4, b5, ax, ay, b6, b7, k, b8, az, b9 int32
	var ca, cb, cc, cd, ce, p, cf, q, aA, cg, ch, ci, cj, ck, aB, cl int32
	var cm, cn, co, aC, cp, cq, aD, cr, cs, Y, ct, Z, aE, cu, l, cv int32
	var cw, aF, r, cx, cy, cz, cA, cB, cC, cD, cE, aa, s, cF, t, aG int32
	var aH, cG, u, aI, aJ, ab, v, aK, aL, cH, aM, cI, aN, cJ, cK, w int32
	var cL, cM, cN, cO, x, cP, y, aO, cQ, cR, cS, cT, cU, aP, cV, cW int32
	var cX, cY, aQ, cZ, c0, aR, c1, c2, ac, c3, ad, c4, h, c5, c6, aS int32
	var z, c7, c8, c9, da, db, dc, A, aT, dd, B, aU, aV, de, C, aW int32
	var aX, ae, D, aY, aZ, E, a0, af, F, a1, a2, df, G, a3, a4, ag int32
	var H, a5, a6, I, a7, J, a8, dg, dh, di, dj, dk, a9, dl, dm, dn int32
	var do, ba, dp, dq, bb, dr, ds, ah, dt, ai, i, du, bc, K, dv, dw int32
	var dx, dy, dz, g int32
	_, _, _ = cl, cV, dl
	bd = l2
	be = m.G0
	b = be - 48
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = L + 1
	if ak < 0 {
		goto q
	}
	al = l0 + 12
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == bj {
		goto r
	}
	am = ak
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = 2
	*(*uint8)(unsafe.Add(a, uint32(bm+L))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	N = bo + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = N
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bp) < uint32(N) {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = O + 1
	if an < 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O == bs {
		goto w
	}
	ao = an
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	f = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bv+O))) = uint8(f)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	P = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = P
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bx) < uint32(P) {
		goto y
	}
z:
	j = b + 40
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if by == 1 {
		goto A
	}
B:
	U = 1
h:
	n = U
e:
	if n == 0 {
		g = f
		goto a
	}
	V = 0
	m.StepsLeft = c - 1
	bT = Fn3021(m, l0, aj, V, V)
	a = m.M
	c = m.StepsLeft
	if bT == V {
		g = f
		goto a
	}
	W = 0
	m.StepsLeft = c - 1
	bU = Fn3021(m, l0, bg, W, W)
	a = m.M
	c = m.StepsLeft
	if bU == W {
		g = f
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = c - 1
	bW = Fn3378(m, j, bV)
	a = m.M
	c = m.StepsLeft
	if bW == 0 {
		g = f
		goto a
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bX = m.G0
	X = bX - 16
	m.G0 = X
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bY != 0 {
		goto i
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bZ == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aw != 0 {
		goto C
	}
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(b5)
i:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	b6 = Fn2990(m, ay, 154, b+4)
	a = m.M
	c = m.StepsLeft
	if b6 == 0 {
		p = ax
		goto f
	}
	m.StepsLeft = c - 1
	b7 = Fn2991(m, ay, X+12)
	a = m.M
	c = m.StepsLeft
	if b7 == 0 {
		p = ax
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	az = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b9 != 0 {
		p = az
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ca != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 424
	cb = *(*int32)(unsafe.Add(a, uint32(k)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(k)+424)) = b + 20
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+80))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	p = az
f:
	m.G0 = X + 16
	if p == 0 {
		i = f
		goto b
	}
	cf = 167
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = q + 1
	if aA < 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == ci {
		goto G
	}
	aB = aA
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	cl = 25498296
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if cm&1 != 0 {
		goto I
	}
J:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(co+q))) = uint8(cf)
	aC = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	if 0 <= aC {
		aD = aC
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp+q)+1)))
	aD = cq + 2
K:
	cr = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Y = cr + (cs - aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = Y
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ct) < uint32(Y) {
		goto L
	}
M:
	Z = 1
j:
	if Z == 0 {
		i = f
		goto b
	}
	aE = 0
	cu = m.G0
	l = cu - 16
	m.G0 = l
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cv != 0 {
		goto k
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cw == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 0 {
		goto N
	}
O:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(cC)
k:
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	cE = Fn2990(m, cD, 153, b+8)
	a = m.M
	c = m.StepsLeft
	if cE == 0 {
		x = aE
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != -1 {
		goto P
	}
	aM = aa
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aM)+184)) = cI
	aN = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cJ != 0 {
		x = aN
		goto g
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cK != 0 {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 424
	cL = *(*int32)(unsafe.Add(a, uint32(w)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	*(*int32)(unsafe.Add(a, uint32(w)+424)) = b + 20
	cM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+80))
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	x = aN
g:
	m.G0 = l + 16
	if x == 0 {
		i = f
		goto b
	}
	cP = 226
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = y + 1
	if aO < 0 {
		goto S
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == cS {
		goto T
	}
	aP = aO
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP
	cV = 25498768
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cW&1 != 0 {
		goto V
	}
W:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cY+y))) = uint8(cP)
	aQ = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= aQ {
		aR = aQ
		goto X
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+y)+1)))
	aR = c0 + 2
X:
	c1 = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ac = c1 + (c2 - aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ac
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(c3) < uint32(ac) {
		goto Y
	}
Z:
	ad = 1
l:
	if ad == 0 {
		i = f
		goto b
	}
	c4 = m.G0
	h = c4 - 16
	m.G0 = h
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c5 != 0 {
		goto m
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if c6 == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aS != 0 {
		goto aa
	}
ab:
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(dc)
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == -1 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	m.StepsLeft = c - 1
	dd = Fn2991(m, aT, h+8)
	a = m.M
	c = m.StepsLeft
	if dd == 0 {
		goto ac
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = B - A
	aV = 0
	if base.B2i32(aU < B)^base.B2i32(aV < A) == aV {
		goto ad
	}
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return g
q:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+74)) = uint8(bi)
	g = 0
	goto a
r:
	m.StepsLeft = c - 1
	bk = Fn11124(m, al, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bk != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		am = bl + 1
		goto s
	}
	g = 0
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = N
	goto u
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+74)) = uint8(br)
	g = 0
	goto a
w:
	m.StepsLeft = c - 1
	bt = Fn11124(m, al, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bt != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ao = bu + 1
		goto x
	}
	g = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = P
	goto z
o:
	bR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+74)) = uint8(bS)
	n = 0
	goto e
A:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = Q + 1
	if ap < 0 {
		au = d
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q == bz {
		goto ae
	}
	aq = ap
af:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = 2
	*(*uint8)(unsafe.Add(a, uint32(bC+Q))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+184))
	R = bE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = R
	bF = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bF) < uint32(R) {
		goto ag
	}
ah:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = S + 1
	if ar < 0 {
		au = e
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if S == bG {
		goto ai
	}
	as = ar
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(bJ+S))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(e)+184))
	T = bL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = T
	bM = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(bM) < uint32(T) {
		goto ak
	}
al:
	at = 0
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	bO = Fn11126(m, bN, 3, 232)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		U = at
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	bQ = Fn11126(m, bP, 3, 232)
	a = m.M
	c = m.StepsLeft
	if bQ == 0 {
		U = at
		goto h
	}
	goto B
ae:
	m.StepsLeft = c - 1
	bA = Fn11124(m, d+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bA == 0 {
		n = 0
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = bB + 1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = R
	goto ah
ai:
	m.StepsLeft = c - 1
	bH = Fn11124(m, e+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		n = 0
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	as = bI + 1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = T
	goto al
b:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if du == 0 {
		g = i
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bc != 0 {
		goto am
	}
an:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	g = i
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+140))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+144))
	*(*int32)(unsafe.Add(a, uint32(b0+b1<<2))) = aw
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+144))
	*(*int32)(unsafe.Add(a, uint32(o)+144)) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+74)) = uint8(ch)
	Z = 0
	goto j
G:
	m.StepsLeft = c - 1
	cj = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if cj != 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aB = ck + 1
		goto H
	}
	Z = 0
	goto j
I:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cn + 1
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = Y
	goto M
N:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+140))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+144))
	*(*int32)(unsafe.Add(a, uint32(cx+cy<<2))) = aF
	cz = *(*int32)(unsafe.Add(a, uint32(r)+144))
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = cz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto O
R:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1
	m.StepsLeft = c - 1
	cF = Fn2991(m, aa, l+12)
	a = m.M
	c = m.StepsLeft
	if cF == 0 {
		x = aE
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = t - s
	aH = 0
	if base.B2i32(aG < t)^base.B2i32(aH < s) == aH {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = cH
	goto Q
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	u = s
	aI = aG
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = u + (cG + 1)
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	if ab == 0 {
		goto ar
	}
	v = u + ab
	if base.B2i32(ab < 0) != base.B2i32(v < u) {
		goto ao
	}
	aK = t - v
	aL = 0
	if base.B2i32(aK < t)^base.B2i32(aL < v) == aL {
		u = v
		aI = aK
		goto as
	}
	goto aq
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ)+74)) = uint8(cR)
	ad = 0
	goto l
T:
	m.StepsLeft = c - 1
	cT = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if cT != 0 {
		cU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aP = cU + 1
		goto U
	}
	ad = 0
	goto l
V:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cX + 1
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ac
	goto Z
at:
	if I == 0 {
		i = f
		goto b
	}
	a7 = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = J + 1
	if a8 < a7 {
		goto au
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == di {
		goto av
	}
	a9 = a8
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a9
	dl = 25496960
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dm&1 != 0 {
		goto ax
	}
ay:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(do+J))) = uint8(a7)
	ba = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	if 0 <= ba {
		bb = ba
		goto az
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(dp+J)+1)))
	bb = dq + 2
az:
	dr = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ah = dr + (ds - bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ah
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dt) < uint32(ah) {
		goto aA
	}
aB:
	ai = 1
p:
	i = ai
	goto b
aa:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+140))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+144))
	*(*int32)(unsafe.Add(a, uint32(c7+c8<<2))) = aS
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+144))
	*(*int32)(unsafe.Add(a, uint32(z)+144)) = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ab
d:
	m.G0 = h + 16
	goto at
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == -1 {
		goto aC
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = -1
	m.StepsLeft = c - 1
	af = Fn2991(m, a0, h+12)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		I = af
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = F - E
	a2 = 0
	if base.B2i32(a1 < F)^base.B2i32(a2 < E) == a2 {
		goto aD
	}
aE:
	goto c
ac:
	I = 0
	goto d
ad:
	de = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	C = A
	aW = aU
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = C + (de + 1)
	ae = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	if ae == 0 {
		goto n
	}
	D = C + ae
	if base.B2i32(ae < 0) != base.B2i32(D < C) {
		goto c
	}
	aY = B - D
	aZ = 0
	if base.B2i32(aY < B)^base.B2i32(aZ < D) == aZ {
		C = D
		aW = aY
		goto aF
	}
	goto c
aC:
	I = 1
	goto d
aD:
	df = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	G = E
	a3 = a1
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = G + (df + 1)
	ag = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	if ag == 0 {
		I = af
		goto d
	}
	H = G + ag
	if base.B2i32(ag < 0) != base.B2i32(H < G) {
		goto c
	}
	a5 = F - H
	a6 = 0
	if base.B2i32(a5 < F)^base.B2i32(a6 < H) == a6 {
		G = H
		a3 = a5
		goto aG
	}
	goto aE
au:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(dg)+74)) = uint8(dh)
	ai = 0
	goto p
av:
	m.StepsLeft = c - 1
	dj = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if dj != 0 {
		dk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		a9 = dk + 1
		goto aw
	}
	ai = 0
	goto p
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dn + 1
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ah
	goto aB
am:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+144))
	*(*int32)(unsafe.Add(a, uint32(dv+dw<<2))) = bc
	dx = *(*int32)(unsafe.Add(a, uint32(K)+144))
	*(*int32)(unsafe.Add(a, uint32(K)+144)) = dx + 1
	goto an
}
func Fn3047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, aP, R, j, S, h, s, n, aQ, aR, t, T, U, v, V int32
	var x, y, W, X, Y, Z, aS, aa, ab, ac, ad, z, A, B, ae, aT int32
	var af, ag, ah, w, ai, aU, aj, ak, al, am, an, C, ao, aV, ap, aW int32
	var aq, aX, aY, D, aZ, a0, a1, E, ar, a2, u, a3, a4, e, a5, a6 int32
	var as, a7, o, a8, a9, ba, F, at, bb, bc, bd, be, bf, au, bg, bh int32
	var av, aw, bi, k, bj, G, ax, bk, bl, bm, bn, bo, ay, bp, bq, az int32
	var br, H, bs, aA, bt, bu, bv, f, bw, bx, aB, by, p, bz, bA, bB int32
	var I, aC, bC, bD, bE, bF, bG, aD, bH, bI, aE, aF, bJ, l, J, bK int32
	var K, bL, L, N, bM, bN, O, g, bO, P, aG, bP, bQ, bR, bS, bT int32
	var aH, bU, bV, aI, aJ, bW, q, aK, bX, bY, bZ, r, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, aL, b9, Q, ca, cb, cc, d int32
	var cd, ce, cf, cg, ch, ci, cj, ck, aM, cl, cm, aN, cn, aO, co, cp int64
	var cq int64
	i = m.G0
	c = i + -64
	m.G0 = c
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch aP - 1014 {
	case 0, 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 9, 13, 14:
		d = 1
		goto a
	case 16:
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604262
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
h:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if 5 <= uint32(cb) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	cc = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(cc)
	d = 1
	goto a
g:
	d = 0
	goto a
p:
	Q = 0
	m.StepsLeft = b - 1
	ca = Fn3021(m, l0, E, Q, Q)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto h
	}
	d = Q
	goto a
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aO
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	b3 = Fn3021(m, l0, b2, r, r)
	a = m.M
	b = m.StepsLeft
	if b3 == r {
		d = r
		goto a
	}
	m.StepsLeft = b - 1
	b4 = Fn3189(m, i+-52)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		d = r
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if 5 <= uint32(b5) {
		goto f
	}
	b6 = 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(b6)
	co = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l3))) = co
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b7
	cp = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = cp
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = b8
	aL = i + -40
	cq = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = cq
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = b9
	d = 1
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aA = base.B2i32(bs != 1109)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aA == 0 {
		goto q
	}
	J = 0
	m.StepsLeft = b - 1
	bK = Fn3021(m, l0, H, J, J)
	a = m.M
	b = m.StepsLeft
	if bK == J {
		goto g
	}
r:
	K = 0
	m.StepsLeft = b - 1
	bL = Fn3021(m, l0, bt, K, K)
	a = m.M
	b = m.StepsLeft
	if bL == K {
		goto g
	}
	L = i + -52
	N = 1
	bM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(N) < uint32(bM-7) {
		q = N
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bN != 0 {
		q = N
		goto e
	}
	O = 0
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	bO = Fn3016(m, g)
	a = m.M
	b = m.StepsLeft
	if bO == O {
		q = O
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = P + 1
	if aG < 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if P == bR {
		goto t
	}
	aH = aG
u:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aH
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bV = 89
	*(*uint8)(unsafe.Add(a, uint32(bU+P))) = uint8(bV)
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+184))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(aJ) <= uint32(bW) {
		q = aI
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = aJ
	q = aI
e:
	aK = q
v:
	if aK == 0 {
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if 5 <= uint32(bX) {
		goto f
	}
	bY = 3
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(bY)
	cn = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cn
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bZ
	d = 1
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a2 = base.B2i32(ar != 1109)
	if ar != 1109 {
		goto p
	}
	u = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a4 = m.G0
	e = a4 - 48
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	a6 = Fn2986(m, l0, a5)
	a = m.M
	b = m.StepsLeft
	if a6 == u {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, e+16, as, 536871021)
	a = m.M
	b = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if a7 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3088(m, e+8, as, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	ck = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aM = ck
y:
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 536871021
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	m.StepsLeft = b - 1
	a8 = Fn3141(m, e+16)
	a = m.M
	b = m.StepsLeft
	if a8 == o {
		k = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+32)))
	if ba != 3 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = F + 1
	if at < 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F == bd {
		goto B
	}
	au = at
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bh = 183
	*(*uint8)(unsafe.Add(a, uint32(bg+F))) = uint8(bh)
	av = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aw) <= uint32(bi) {
		k = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aw
	k = av
b:
	m.G0 = e + 48
	if k == 0 {
		d = u
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn3016(m, l0)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		d = u
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = G + 1
	if ax < 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == bm {
		goto E
	}
	ay = ax
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = 89
	*(*uint8)(unsafe.Add(a, uint32(bp+G))) = uint8(bq)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(az) <= uint32(br) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = az
	goto h
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(R)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	if l2 == 1 {
		goto G
	}
	S = 8
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	h = i + -16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	n = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if aQ != 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah == 0 {
		goto c
	}
	w = n + 8
	ai = ah << 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU == j {
		an = w
		C = 0
		goto i
	}
	aj = 16
	ak = ai - aj
	if ak != 0 {
		w = w + aj
		ai = ak
		goto J
	}
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	aq = 0
	if base.B2i32(aW == aq)|base.B2i32(j == 536871015) == aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aY != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn3088(m, i+-32, s, l0, j)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	D = Fn3142(m, i+-52)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		d = D
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if 5 <= uint32(aZ) {
		goto f
	}
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(a0)
	cg = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ci
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = a1
	d = D
	goto a
G:
	S = 6
	goto H
i:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+9)) = uint16(ao)
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(ao)
	if C != 0 {
		goto N
	}
	ap = an
O:
	cd = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = cd
	goto j
k:
	if uint32(al) < 2 {
		goto c
	}
	an = 0
	C = am
	goto i
I:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aR == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	T = -2
	U = j * -1640531527
	if uint32(U) <= 1 {
		goto P
	}
	v = U & T
Q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = int32(uint32(v) >> (uint(V) % 32))
	y = *(*int32)(unsafe.Add(a, uint32(t+x<<2)))
	if y == 0 {
		goto c
	}
	W = 32 - V
	if t != 0 {
		goto R
	}
	X = 0
S:
	Y = t + X<<2
	if v == y&-2 {
		goto T
	}
U:
	aa = -1
	ab = int32(int64(aa<<(uint(W)%32)) ^ int64(aa))
	ac = ab & (x + 1)
	ad = *(*int32)(unsafe.Add(a, uint32(t+ac<<2)))
	if ad == 0 {
		goto c
	}
	z = 2
	A = ac
	B = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == B&-2 {
		goto W
	}
X:
	af = (z + A) & ab
	ag = *(*int32)(unsafe.Add(a, uint32(t+af<<2)))
	if ag != 0 {
		z = z + 1
		A = af
		B = ag
		goto V
	}
	goto c
P:
	v = T
	goto Q
R:
	X = int32(1) << (uint(W) % 32)
	goto S
T:
	Z = Y + x<<4
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if j == aS {
		al = y
		am = Z
		goto k
	}
	goto U
W:
	ae = Y + A<<4
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if j == aT {
		al = B
		am = ae
		goto k
	}
	goto X
N:
	ap = C
	goto O
K:
	aX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aX
	ce = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ce
	goto j
L:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cf
	goto M
w:
	k = 0
	goto b
x:
	cj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aM = cj
	goto y
z:
	k = 1
	goto b
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+74)) = uint8(bc)
	k = o
	goto b
B:
	m.StepsLeft = b - 1
	be = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		k = o
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = bf + 1
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+74)) = uint8(bl)
	d = u
	goto a
E:
	m.StepsLeft = b - 1
	bn = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		d = u
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = bo + 1
	goto F
q:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bv = m.G0
	f = bv - 48
	m.G0 = f
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.StepsLeft = b - 1
	bx = Fn2986(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, f+16, aB, 536871021)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if by != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn3088(m, f+8, aB, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	cm = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aN = cm
aa:
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 536871021
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0
	m.StepsLeft = b - 1
	bz = Fn3141(m, f+16)
	a = m.M
	b = m.StepsLeft
	if bz == p {
		l = p
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+32)))
	if bB != 3 {
		goto ab
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = I + 1
	if aC < 0 {
		goto ac
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == bE {
		goto ad
	}
	aD = aC
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = 183
	*(*uint8)(unsafe.Add(a, uint32(bH+I))) = uint8(bI)
	aE = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aF) <= uint32(bJ) {
		l = aE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aF
	l = aE
d:
	m.G0 = f + 48
	if l != 0 {
		goto r
	}
	goto g
Y:
	l = 0
	goto d
Z:
	cl = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aN = cl
	goto aa
ab:
	l = 1
	goto d
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+74)) = uint8(bD)
	l = p
	goto d
ad:
	m.StepsLeft = b - 1
	bF = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		l = p
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = bG + 1
	goto ae
s:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+74)) = uint8(bQ)
	aK = 0
	goto v
t:
	m.StepsLeft = b - 1
	bS = Fn2959(m, g+12, 1)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		q = O
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aH = bT + 1
	goto u
}
func Fn3056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, j, Y, Z, aa, C, ab, ac, ad, k, ae, l, D, af, ag int32
	var ah, E, ai, aj, ak, n, al, o, F, am, an, ao, G, ap, H, aq int32
	var ar, as, p, at, q, I, f, au, av, aw, J, ax, ay, K, az, d int32
	var aA, e, r, g, L, aB, aC, aD, aE, aF, N, s, aG, aH, aI, t int32
	var O, aJ, u, h, aK, aL, v, aM, w, x, P, aN, aO, aP, Q, aQ int32
	var aR, R, aS, y, S, aT, aU, aV, T, aW, aX, aY, z, aZ, a0, A int32
	var U, a1, a2, a3, V, a4, a5, W, X, a6, c, a7, a8 int32
	switch l1 - 2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto a
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = i + 1
	if B < 0 {
		goto b
	}
	j = l0 + 12
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == Y {
		goto f
	}
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = 228
	*(*uint8)(unsafe.Add(a, uint32(ab+i))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	k = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ae) < uint32(k) {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = l + 2
	if D < 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(af-l) <= 1 {
		goto j
	}
	E = D
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = 269
	*(*uint16)(unsafe.Add(a, uint32(ai+l))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	n = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = n
	al = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(al) < uint32(n) {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = o + 1
	if F < 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == am {
		goto n
	}
	G = F
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ap + H
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 77
	*(*uint8)(unsafe.Add(a, uint32(aq+o))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = as - H
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	at = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(p) <= uint32(at) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = q + 1
	if I < 0 {
		goto b
	}
	f = l0 + 12
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == au {
		goto p
	}
	J = I
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 231
	*(*uint8)(unsafe.Add(a, uint32(ax+q))) = uint8(ay)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(az) < uint32(K) {
		goto r
	}
s:
	d = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if aA == 1 {
		goto t
	}
	e = 119
u:
	r = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = g + 3
	if L < r {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aD-g) <= 2 {
		goto w
	}
	N = L
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	s = e << 3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))))
	if aG&1 != 0 {
		goto y
	}
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = aI + g
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e)
	O = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[25]))))
	if 0 <= O {
		h = O
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+g)+1)))
	if 3 <= uint32(e-131) {
		goto A
	}
	h = u + 3
c:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[26]))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	v = aK + (aL - h)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aM) < uint32(v) {
		goto B
	}
C:
	w = 1
e:
	if w == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = x + 2
	if P < 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aN-x) <= 1 {
		goto D
	}
	Q = P
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = 870
	*(*uint16)(unsafe.Add(a, uint32(aQ+x))) = uint16(aR)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aS) < uint32(R) {
		goto F
	}
G:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = y + 1
	if S < 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == aT {
		goto H
	}
	T = S
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = 228
	*(*uint8)(unsafe.Add(a, uint32(aW+y))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	z = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = z
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aZ) < uint32(z) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	a0 = Fn3011(m, l0, 76, 536871223)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = A + 1
	if U < 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == a1 {
		goto L
	}
	V = U
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = 231
	*(*uint8)(unsafe.Add(a, uint32(a4+A))) = uint8(a5)
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(X) <= uint32(a6) {
		c = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = X
	c = W
a:
	m.StepsLeft = b
	return c
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+74)) = uint8(a8)
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Z = Fn11124(m, j, 1, 128)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = aa + 1
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = k
	goto i
j:
	m.StepsLeft = b - 1
	ag = Fn11124(m, j, 2, 128)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		E = ah + 2
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = n
	goto m
n:
	m.StepsLeft = b - 1
	an = Fn11124(m, j, 1, 128)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		G = ao + 1
		goto o
	}
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	av = Fn11124(m, f, 1, 128)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		J = aw + 1
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = K
	goto s
t:
	e = 120
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+74)) = uint8(aC)
	w = 0
	goto e
w:
	m.StepsLeft = b - 1
	aE = Fn2959(m, l0+12, 3)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		N = aF + 3
		goto x
	}
	w = 0
	goto e
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aH + 1
	goto z
A:
	if e == 227 {
		h = u
		goto c
	}
	h = u + 2
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = v
	goto C
D:
	m.StepsLeft = b - 1
	aO = Fn11124(m, f, 2, 128)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = aP + 2
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = R
	goto G
H:
	m.StepsLeft = b - 1
	aU = Fn11124(m, f, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		c = d
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = aV + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = z
	goto K
L:
	m.StepsLeft = b - 1
	a2 = Fn11124(m, f, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		c = d
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = a3 + 1
	goto M
}
func Fn3073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, bJ, bK, e, bL, bM, t, bN, aw, bO, j, ax, bP, bQ, P int32
	var u, ay, bR, az, v, Q, aA, bS, aB, bT, bU, aC, bV, R, bW, bX int32
	var aD, bY, aE, S, bZ, f, aF, T, b0, U, w, aG, aH, aI, aJ, b1 int32
	var b2, aK, b3, b4, b5, b6, aL, b7, b8, b9, x, ca, k, aM, cb, cc int32
	var V, y, aN, cd, aO, z, W, aP, ce, aQ, cf, cg, aR, ch, X, ci int32
	var cj, Y, aS, aT, aU, ck, l, aV, cl, cm, Z, A, aW, cn, aX, B int32
	var aa, aY, co, aZ, cp, cq, a0, cr, ab, cs, a1, r, a2, ct, a3, cu int32
	var g, a4, ac, cv, ad, C, a5, a6, a7, a8, cw, cx, a9, cy, cz, cA int32
	var cB, ba, cC, cD, cE, D, cF, n, bb, cG, cH, ae, E, bc, cI, bd int32
	var F, af, be, cJ, bf, cK, cL, bg, cM, bh, cN, cO, bi, cP, cQ, G int32
	var bj, bk, bl, bm, cR, ag, cS, H, bn, bo, cT, cU, cV, bp, cW, cX int32
	var cY, ah, cZ, c0, bq, c1, br, ai, bs, bt, c2, c3, c4, bu, c5, bv int32
	var c6, c7, aj, c8, c9, I, da, db, J, ak, dc, bw, dd, de, df, al int32
	var am, d, dg, bx, s, an, by, dh, di, dj, bz, dk, dl, dm, ao, dn int32
	var ap, bA, do, dp, dq, bB, dr, ds, dt, aq, du, dv, bC, K, bD, dw int32
	var dx, dy, bE, dz, dA, dB, ar, dC, dD, bF, bG, as, dE, dF, o, i int32
	var at, bH, dG, dH, dI, dJ, dK, bI, dL, dM, dN, au, av, dO, h int32
	var p, q float64
	var L, N int64
	O = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bL&2 != 0 {
		goto p
	}
	ak = 0
	m.StepsLeft = b - 1
	dc = Fn3021(m, c, e, ak, ak)
	a = m.M
	b = m.StepsLeft
	if dc == ak {
		h = O
		goto a
	}
b:
	bw = 1
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dd != 1047 {
		h = bw
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de)+6)))
	if df&4 == 0 {
		h = bw
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(am)+6)))
	bx = 1
	s = (dg + bx) & 3
	if s|0 == al {
		goto q
	}
	if base.B2i32(s != 1)|1 == 0 {
		goto r
	}
	if 16777215 < uint32(s) {
		goto s
	}
	dv = int32(uint32(s) >> 16)
	bC = bx
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = K + 4
	if bD < 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(dw-K) <= 3 {
		goto u
	}
	bE = bD
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = 230
	*(*uint8)(unsafe.Add(a, uint32(dz+K))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(d)+184))
	ar = dB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ar
	dC = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(dC) < uint32(ar) {
		goto w
	}
x:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = dD + K
	*(*uint16)(unsafe.Add(a, uint32(bF)+1)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(bF+3))) = uint8(dv)
	bG = bC - 1
	if bG != 0 {
		bC = bG
		goto t
	}
k:
	o = 1
c:
	if o == 0 {
		h = al
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	at = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bH = at + 1
	if bH < 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if at == dI {
		goto z
	}
	bI = bH
A:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bI
	dL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dM = 113
	*(*uint8)(unsafe.Add(a, uint32(dL+at))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(i)+184))
	au = 1
	av = dN - au
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = av
	dO = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(av) <= uint32(dO) {
		h = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = av
	h = au
a:
	m.StepsLeft = b
	return h
p:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	switch bN - 1031 {
	case 0, 1, 5:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = cQ
l:
	bj = 1
	if G == bj {
		goto E
	}
	bk = 2
F:
	if G != 0 {
		goto G
	}
	bl = 0
H:
	bm = 0
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cR == 1047 {
		goto I
	}
	m.StepsLeft = b - 1
	c9 = Fn3026(m, c, e, 2, 0)
	a = m.M
	b = m.StepsLeft
	I = c9
e:
	J = I
f:
	if J != 0 {
		goto b
	}
	h = 0
	goto a
C:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aS != 1034 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a1 != 0 {
		G = a1
		goto l
	}
	r = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+400))
	a3 = ct + 240
	q = *(*float64)(unsafe.Add(a, uint32(Y)+16))
	cu = m.G0
	g = cu - 48
	m.G0 = g
	if base.B2i32(base.F64_ge(q, float64(-2.147483648e+09)) == r)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807))|(base.B2i32(base.F64_le(q, float64(2.147483647e+09)) == r)|base.F64_ne(q, base.F64_trunc(q))) == r {
		goto K
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	cz = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cz&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cA = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[27])) = 6
	*(*int64)(unsafe.Add(a, _consts[28])) = 94489280506
	cB = 101
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(cB)
	*(*int32)(unsafe.Add(a, _consts[30])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[31])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[32])) = 9
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = g
	m.StepsLeft = b - 1
	Fn10886(m, q, g+36)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+cC))) = uint8(cD)
	m.StepsLeft = b - 1
	cE = Fn3173(m, a3, a2, g, ba)
	a = m.M
	b = m.StepsLeft
	D = cE
L:
	m.G0 = g + 48
	if D == 0 {
		h = r
		goto a
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cF == 1047 {
		goto M
	}
	m.StepsLeft = b - 1
	cO = Fn3026(m, c, e, 1, D)
	a = m.M
	b = m.StepsLeft
	bi = cO
N:
	if bi != 0 {
		goto b
	}
	h = r
	goto a
D:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+400))
	aE = bY + 240
	p = *(*float64)(unsafe.Add(a, uint32(t)+16))
	S = 0
	bZ = m.G0
	f = bZ - 48
	m.G0 = f
	if base.B2i32(base.F64_ge(p, float64(-2.147483648e+09)) == S)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807))|(base.B2i32(base.F64_le(p, float64(2.147483647e+09)) == S)|base.F64_ne(p, base.F64_trunc(p))) == S {
		goto O
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	b4 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if b4&1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	b5 = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, _consts[27])) = 6
	*(*int64)(unsafe.Add(a, _consts[28])) = 94489280506
	b6 = 101
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(b6)
	*(*int32)(unsafe.Add(a, _consts[30])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[31])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[32])) = 9
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
n:
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = f
	m.StepsLeft = b - 1
	Fn10886(m, p, f+36)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+b7))) = uint8(b8)
	m.StepsLeft = b - 1
	b9 = Fn3173(m, aE, aD, f, aL)
	a = m.M
	b = m.StepsLeft
	x = b9
P:
	m.G0 = f + 48
	if x == 0 {
		h = O
		goto a
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ca == 1047 {
		goto Q
	}
	m.StepsLeft = b - 1
	cj = Fn3026(m, c, e, 1, x)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto b
	}
	h = O
	goto a
B:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bO == 1047 {
		goto R
	}
	m.StepsLeft = b - 1
	bX = Fn3026(m, c, e, 1, aw)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
R:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	if ax&2048 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aw
	bP = ax | 2048
	*(*uint16)(unsafe.Add(a, uint32(j)+68)) = uint16(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+89)))
	if bQ&1 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+64))
	u = *(*int32)(unsafe.Add(a, uint32(j)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if uint32(P) < uint32(ay) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, ay)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = 0
	m.StepsLeft = b - 1
	bW = Fn3021(m, c, e, R, R)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto b
	}
	h = R
	goto a
T:
	m.StepsLeft = b - 1
	Fn10874(m, Q, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+64))
	az = bR + P*20
	v = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if v != 0 {
		goto U
	}
V:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(bV)
	goto g
U:
	if v&-268435456 == 268435456 {
		goto W
	}
	aC = v
X:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aC
	goto V
W:
	Q = v & 268435455
	aA = *(*int32)(unsafe.Add(a, uint32(u)+276))
	if uint32(aA) <= uint32(Q) {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+272))
	aB = *(*int32)(unsafe.Add(a, uint32(bS+Q<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bT | 6
	bU = *(*int32)(unsafe.Add(a, uint32(j)+60))
	aC = bU
	goto X
O:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	T = base.I32_trunc_sat_f64_s(p)
	if T < aF {
		goto Y
	}
	U = f
	w = T
Z:
	aG = f + 12
	aH = aG - U
	if aH <= 9 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	b2 = Fn622(m, U, w)
	a = m.M
	b = m.StepsLeft
	aK = b2
ac:
	m.StepsLeft = b - 1
	b3 = Fn3173(m, aE, aD, f, aK-f)
	a = m.M
	b = m.StepsLeft
	x = b3
	goto P
Y:
	b0 = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b0)
	U = f | 1
	w = 0 - T
	goto Z
aa:
	aI = 1
	aJ = int32(uint32((32-base.I32_clz(w|aI))*1233) >> 12)
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[34])))
	if aH < aJ-base.B2i32(uint32(w) < uint32(b1))+aI {
		aK = aG
		goto ac
	}
	goto ab
Q:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(k)+68)))
	if aM&2048 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = x
	cb = aM | 2048
	*(*uint16)(unsafe.Add(a, uint32(k)+68)) = uint16(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+89)))
	if cc&1 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+64))
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if uint32(V) < uint32(aN) {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn10874(m, V, aN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = 0
	m.StepsLeft = b - 1
	ci = Fn3021(m, c, e, X, X)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto b
	}
	h = X
	goto a
ae:
	m.StepsLeft = b - 1
	Fn10874(m, W, aP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+64))
	aO = cd + V*20
	z = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if z != 0 {
		goto af
	}
ag:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(k)+68)))
	*(*uint16)(unsafe.Add(a, uint32(aO)+16)) = uint16(ch)
	goto h
af:
	if z&-268435456 == 268435456 {
		goto ah
	}
	aR = z
ai:
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aR
	goto ag
ah:
	W = z & 268435455
	aP = *(*int32)(unsafe.Add(a, uint32(y)+276))
	if uint32(aP) <= uint32(W) {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+272))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce+W<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cf | 6
	cg = *(*int32)(unsafe.Add(a, uint32(k)+60))
	aR = cg
	goto ai
aj:
	m.StepsLeft = b - 1
	cP = Fn3026(m, c, e, 1, aU)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
J:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT|base.B2i32(aS != 1036) != 0 {
		G = aT
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ck != 1047 {
		goto aj
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	if aV&2048 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = aU
	cl = aV | 2048
	*(*uint16)(unsafe.Add(a, uint32(l)+68)) = uint16(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+89)))
	if cm&1 == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+64))
	A = *(*int32)(unsafe.Add(a, uint32(l)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if uint32(Z) < uint32(aW) {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10874(m, Z, aW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ab = 0
	m.StepsLeft = b - 1
	cs = Fn3021(m, c, e, ab, ab)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto b
	}
	h = ab
	goto a
al:
	m.StepsLeft = b - 1
	Fn10874(m, aa, aY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(A)+64))
	aX = cn + Z*20
	B = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if B != 0 {
		goto am
	}
an:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	*(*uint16)(unsafe.Add(a, uint32(aX)+16)) = uint16(cr)
	goto i
am:
	if B&-268435456 == 268435456 {
		goto ao
	}
	a0 = B
ap:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = a0
	goto an
ao:
	aa = B & 268435455
	aY = *(*int32)(unsafe.Add(a, uint32(A)+276))
	if uint32(aY) <= uint32(aa) {
		goto al
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)+272))
	aZ = *(*int32)(unsafe.Add(a, uint32(co+aa<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cp | 6
	cq = *(*int32)(unsafe.Add(a, uint32(l)+60))
	a0 = cq
	goto ap
K:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = base.I32_trunc_sat_f64_s(q)
	if ac < a4 {
		goto aq
	}
	ad = g
	C = ac
ar:
	a5 = g + 12
	a6 = a5 - ad
	if a6 <= 9 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	cx = Fn622(m, ad, C)
	a = m.M
	b = m.StepsLeft
	a9 = cx
au:
	m.StepsLeft = b - 1
	cy = Fn3173(m, a3, a2, g, a9-g)
	a = m.M
	b = m.StepsLeft
	D = cy
	goto L
aq:
	cv = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cv)
	ad = g | 1
	C = 0 - ac
	goto ar
as:
	a7 = 1
	a8 = int32(uint32((32-base.I32_clz(C|a7))*1233) >> 12)
	cw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[34])))
	if a6 < a8-base.B2i32(uint32(C) < uint32(cw))+a7 {
		a9 = a5
		goto au
	}
	goto at
M:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(n)+68)))
	if bb&2048 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = D
	cG = bb | 2048
	*(*uint16)(unsafe.Add(a, uint32(n)+68)) = uint16(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+89)))
	if cH&1 == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+64))
	E = *(*int32)(unsafe.Add(a, uint32(n)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if uint32(ae) < uint32(bc) {
		goto av
	}
	m.StepsLeft = b - 1
	Fn10874(m, ae, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bh = 0
	m.StepsLeft = b - 1
	cN = Fn3021(m, c, e, bh, bh)
	a = m.M
	b = m.StepsLeft
	bi = cN
	goto N
aw:
	m.StepsLeft = b - 1
	Fn10874(m, af, be)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cI = *(*int32)(unsafe.Add(a, uint32(E)+64))
	bd = cI + ae*20
	F = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if F != 0 {
		goto ax
	}
ay:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(n)+68)))
	*(*uint16)(unsafe.Add(a, uint32(bd)+16)) = uint16(cM)
	goto j
ax:
	if F&-268435456 == 268435456 {
		goto az
	}
	bg = F
aA:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bg
	goto ay
az:
	af = F & 268435455
	be = *(*int32)(unsafe.Add(a, uint32(E)+276))
	if uint32(be) <= uint32(af) {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+272))
	bf = *(*int32)(unsafe.Add(a, uint32(cJ+af<<2)))
	cK = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cK | 6
	cL = *(*int32)(unsafe.Add(a, uint32(n)+60))
	bg = cL
	goto aA
E:
	bk = bj
	goto F
G:
	bl = bk
	goto H
o:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(da)+74)) = uint8(db)
	J = 0
	goto f
I:
	ag = 0
	m.StepsLeft = b - 1
	cS = Fn3021(m, c, e, ag, ag)
	a = m.M
	b = m.StepsLeft
	if cS == ag {
		I = bm
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = H + 4
	if bn < 0 {
		goto o
	}
	bo = c + 12
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(cT-H) <= 3 {
		goto aB
	}
	bp = bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cX = 230
	*(*uint8)(unsafe.Add(a, uint32(cW+H))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ah = cY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ah
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(cZ) < uint32(ah) {
		goto aD
	}
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = c0 + H
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(bq)+1)) = uint16(c1)
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+3))) = uint8(br)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = ai + 2
	if bs < br {
		goto o
	}
	bt = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(c2-ai) <= uint32(bt) {
		goto aF
	}
	bu = bs
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = c5 + ai
	*(*uint8)(unsafe.Add(a, uint32(bv)+1)) = uint8(bl)
	c6 = 112
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aj = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aj
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(aj) <= uint32(c8) {
		I = bt
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aj
	J = 1
	goto f
aB:
	m.StepsLeft = b - 1
	cU = Fn2959(m, bo, 4)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		I = bm
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bp = cV + 4
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ah
	goto aE
aF:
	m.StepsLeft = b - 1
	c3 = Fn2959(m, bo, 2)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		c4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		bu = c4 + 2
		goto aG
	}
	J = 0
	goto f
d:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE)+74)) = uint8(dF)
	o = 0
	goto c
s:
	as = 0
	m.StepsLeft = b - 1
	Fn2962(m, d, as, 293, as)
	a = m.M
	b = m.StepsLeft
	o = as
	goto c
q:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = an + 1
	if by < 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an == dh {
		goto aH
	}
	bz = by
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dl = 228
	*(*uint8)(unsafe.Add(a, uint32(dk+an))) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(d)+184))
	ao = dm + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ao
	dn = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(ao) <= uint32(dn) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ao
	o = 1
	goto c
aH:
	m.StepsLeft = b - 1
	di = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		dj = *(*int32)(unsafe.Add(a, uint32(d)+20))
		bz = dj + 1
		goto aI
	}
	o = 0
	goto c
r:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = ap + 1
	if bA < 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ap == do {
		goto aJ
	}
	bB = bA
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bB
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ds = 229
	*(*uint8)(unsafe.Add(a, uint32(dr+ap))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(d)+184))
	aq = dt + 2
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = aq
	du = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(aq) <= uint32(du) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = aq
	o = 1
	goto c
aJ:
	m.StepsLeft = b - 1
	dp = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		dq = *(*int32)(unsafe.Add(a, uint32(d)+20))
		bB = dq + 1
		goto aK
	}
	o = 0
	goto c
u:
	m.StepsLeft = b - 1
	dx = Fn2959(m, d+12, 4)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
		bE = dy + 4
		goto v
	}
	o = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ar
	goto x
y:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(dG)+74)) = uint8(dH)
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	dJ = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		h = al
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bI = dK + 1
	goto A
}
func Fn3160(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, l, h, av, y, D, n, P, aw, o, p, ax, Q, ay, q int32
	var r, s, i, t, E, f, j, u, R, F, S, z, c, T, az, v int32
	var U, V, A, W, G, H, X, Y, Z, aa, aA, ab, ac, ad, I, ae int32
	var J, af, K, ag, aB, ah, L, ai, aj, ak, al, B, aC, am, an, e int32
	var d, N, ao, ap, aD, aE, aq, O, aF, ar, aG, as, aH, aI, at, au int32
	var aJ, aK, C, aL, w, x, aM int32
	var aN, aO int64
	_ = aL
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+392)))
	if l != 0 {
		goto f
	}
	Q = k + 8
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	q = 0
	r = g
	s = Q
	i = g
	t = Q + ay<<4
b:
	E = q
	f = g
	j = r
	u = s
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto g
	}
	if j == i {
		goto e
	}
	R = 0
	F = j
h:
	if F != 0 {
		goto i
	}
	S = R
j:
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	if T != 0 {
		goto k
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto l
	}
m:
	e = aj
	d = 0
a:
	if l != 0 {
		goto n
	}
	N = 0
o:
	if l != 0 {
		goto p
	}
	ao = u
q:
	if N != 0 {
		goto r
	}
	ap = ao
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	if 1 < uint32((aD-15)&255) {
		goto d
	}
	if T == 0 {
		goto t
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aG&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
v:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = 1
	au = aI - at
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != 0 {
		goto w
	}
	C = 0
x:
	if base.B2i32(uint32(C) < 5)|base.B2i32(uint32(int32(uint32(C)>>2)) < uint32(au)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aL = Fn2954(m, c, int32(uint32(C)>>1))
	a = m.M
	b = m.StepsLeft
d:
	if l == 0 {
		goto y
	}
	w = E + 4
	x = j + 16
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(x) {
		E = w
		f = d
		j = x
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aM) <= 1 {
		w = w + 4
		x = x + 16
		goto z
	}
	E = w
	f = d
	j = x
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if h != 0 {
		goto A
	}
	y = 0
B:
	D = h + y<<2
	n = D + y<<4
	if h == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(aw) {
		q = h
		r = D
		s = g
		i = n
		t = 0
		goto b
	}
	o = y<<2 + h + 16
	p = h + 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(o) {
		q = p
		r = o
		s = g
		i = n
		t = 0
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ax) <= 1 {
		o = o + 16
		p = p + 4
		goto D
	}
	q = p
	r = o
	s = g
	i = n
	t = 0
	goto b
A:
	y = int32(1) << (uint(32-av) % 32)
	goto B
C:
	P = 0
	q = P
	r = D
	s = g
	i = n
	t = P
	goto b
y:
	f = d
	u = u + 16
	goto c
e:
	m.StepsLeft = b
	return
g:
	if u == t {
		goto e
	}
	R = u
	F = 0
	goto h
i:
	S = F
	goto j
k:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az == 0 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = -2
	V = z * -1640531527
	if uint32(V) <= 1 {
		goto F
	}
	A = V & U
G:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = int32(uint32(A) >> (uint(W) % 32))
	H = v + G<<2
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if X == 0 {
		e = H
		d = f
		goto a
	}
	Y = 32 - W
	if v != 0 {
		goto H
	}
	Z = 0
I:
	aa = v + Z<<2
	if A == X&-2 {
		goto J
	}
K:
	ab = -1
	ac = int32(int64(ab<<(uint(Y)%32)) ^ int64(ab))
	ad = ac & (G + 1)
	I = v + ad<<2
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae == 0 {
		e = I
		d = f
		goto a
	}
	J = 2
	af = I
	K = ad
	ag = ae
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == ag&-2 {
		goto M
	}
N:
	ah = (J + K) & ac
	L = v + ah<<2
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if ai != 0 {
		J = J + 1
		af = L
		K = ah
		ag = ai
		goto L
	}
	e = L
	d = f
	goto a
E:
	e = 0
	d = f
	goto a
F:
	A = U
	goto G
H:
	Z = int32(1) << (uint(Y) % 32)
	goto I
J:
	aA = *(*int32)(unsafe.Add(a, uint32(aa+G<<4)))
	if z == aA {
		e = H
		d = f
		goto a
	}
	goto K
M:
	aB = *(*int32)(unsafe.Add(a, uint32(aa+K<<4)))
	if z == aB {
		e = af
		d = f
		goto a
	}
	goto N
l:
	al = ak << 4
	B = c + 8
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if z == aC {
		e = aj
		d = B
		goto a
	}
	am = 16
	an = al - am
	if an != 0 {
		al = an
		B = B + am
		goto O
	}
	goto m
n:
	N = j
	goto o
p:
	ao = 0
	goto q
r:
	ap = N
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = aE - 1
	O = c + aq<<4 + 8
	if O != d {
		goto P
	}
	ar = aq
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	goto d
P:
	aN = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aF - 1
	goto Q
u:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH + as
	goto v
w:
	C = at << (uint(32-aJ) % 32)
	goto x
}
func Fn3169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, d, b, e, c, q, r, s, f, t, u, v, w, x, y, z int32
	var A, g, B, C, D, E, h, i, F, j, G, H, I, J, K, L int32
	var N, k, O, P, Q, R, S, T, U, V, l, W, n, X, Y, Z int32
	var aa, ab, ac, ad, o, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF int64
	p = m.G0
	d = p - 192
	m.G0 = d
	b = 4
	e = *(*int32)(unsafe.Add(a, uint32(l2+b)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	if uint32(q) <= uint32(c) {
		if uint32(c) <= uint32(e) {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
			ai = *(*int64)(unsafe.Add(a, uint32(l1)))
			aj = *(*int64)(unsafe.Add(a, uint32(l2)))
			*(*int64)(unsafe.Add(a, uint32(l1))) = aj
			*(*int64)(unsafe.Add(a, uint32(l2))) = ai
			*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
			f = 4
			t = *(*int32)(unsafe.Add(a, uint32(l1+f)))
			u = *(*int32)(unsafe.Add(a, uint32(l0+f)))
			if uint32(u) <= uint32(t) {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
				ak = *(*int64)(unsafe.Add(a, uint32(l0)))
				al = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = al
				*(*int64)(unsafe.Add(a, uint32(l1))) = ak
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
			}
		}
	} else {
		if uint32(e) < uint32(c) {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
			am = *(*int64)(unsafe.Add(a, uint32(l0)))
			an = *(*int64)(unsafe.Add(a, uint32(l2)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = an
			*(*int64)(unsafe.Add(a, uint32(l2))) = am
			*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
			ao = *(*int64)(unsafe.Add(a, uint32(l0)))
			ap = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = ap
			*(*int64)(unsafe.Add(a, uint32(l1))) = ao
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
			g = 4
			B = *(*int32)(unsafe.Add(a, uint32(l2+g)))
			C = *(*int32)(unsafe.Add(a, uint32(l1+g)))
			if uint32(C) <= uint32(B) {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
				aq = *(*int64)(unsafe.Add(a, uint32(l1)))
				ar = *(*int64)(unsafe.Add(a, uint32(l2)))
				*(*int64)(unsafe.Add(a, uint32(l1))) = ar
				*(*int64)(unsafe.Add(a, uint32(l2))) = aq
				*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
			}
		}
	}
	h = 4
	i = l3 + h
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l2 + h
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(G) <= uint32(F) {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = I
		as = *(*int64)(unsafe.Add(a, uint32(l2)))
		at = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = at
		*(*int64)(unsafe.Add(a, uint32(l3))) = as
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H
		J = *(*int32)(unsafe.Add(a, uint32(j)))
		K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if uint32(K) <= uint32(J) {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
			au = *(*int64)(unsafe.Add(a, uint32(l1)))
			av = *(*int64)(unsafe.Add(a, uint32(l2)))
			*(*int64)(unsafe.Add(a, uint32(l1))) = av
			*(*int64)(unsafe.Add(a, uint32(l2))) = au
			*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
			k = 4
			O = *(*int32)(unsafe.Add(a, uint32(l1+k)))
			P = *(*int32)(unsafe.Add(a, uint32(l0+k)))
			if uint32(P) <= uint32(O) {
			} else {
				Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
				aw = *(*int64)(unsafe.Add(a, uint32(l0)))
				ax = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = ax
				*(*int64)(unsafe.Add(a, uint32(l1))) = aw
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
			}
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(T) <= uint32(S) {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		V = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V
		ay = *(*int64)(unsafe.Add(a, uint32(l3)))
		az = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = az
		*(*int64)(unsafe.Add(a, uint32(l4))) = ay
		*(*int32)(unsafe.Add(a, uint32(l4)+8)) = U
		l = 4
		W = *(*int32)(unsafe.Add(a, uint32(l3+l)))
		n = l2 + l
		X = *(*int32)(unsafe.Add(a, uint32(n)))
		if uint32(X) <= uint32(W) {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Z
			aA = *(*int64)(unsafe.Add(a, uint32(l2)))
			aB = *(*int64)(unsafe.Add(a, uint32(l3)))
			*(*int64)(unsafe.Add(a, uint32(l2))) = aB
			*(*int64)(unsafe.Add(a, uint32(l3))) = aA
			*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y
			aa = *(*int32)(unsafe.Add(a, uint32(n)))
			ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if uint32(ab) <= uint32(aa) {
			} else {
				ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
				aC = *(*int64)(unsafe.Add(a, uint32(l1)))
				aD = *(*int64)(unsafe.Add(a, uint32(l2)))
				*(*int64)(unsafe.Add(a, uint32(l1))) = aD
				*(*int64)(unsafe.Add(a, uint32(l2))) = aC
				*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ac
				o = 4
				ae = *(*int32)(unsafe.Add(a, uint32(l1+o)))
				af = *(*int32)(unsafe.Add(a, uint32(l0+o)))
				if uint32(af) <= uint32(ae) {
				} else {
					ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
					aE = *(*int64)(unsafe.Add(a, uint32(l0)))
					aF = *(*int64)(unsafe.Add(a, uint32(l1)))
					*(*int64)(unsafe.Add(a, uint32(l0))) = aF
					*(*int64)(unsafe.Add(a, uint32(l1))) = aE
					*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
				}
			}
		}
	}
	m.G0 = d + 192
	return
}
func Fn3434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, ad, w, h, x, y, ae, af, z, A, i, B, C, D, f int32
	var E, F, ag, G, ah, ai, j, aj, c, H, I, J, r, s, ak, K int32
	var L, t, N, O, P, al, Q, u, v, am, an, k, ao, R, l, S int32
	var T, ap, aq, U, V, n, W, X, Y, g, Z, aa, ar, ab, as, ac int32
	var at, o, au, av, p, aw, ax, q, ay int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = (d + 16383) & -16384
	if uint32(e+16384) <= uint32(l0+16) {
		goto a
	}
	ac = 0
b:
	m.StepsLeft = b
	return ac
c:
	ax = m.G0
	q = ax - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	m.StepsLeft = b - 1
	ay = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = ay
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G0
	p = av - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	m.StepsLeft = b - 1
	aw = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = m.G0
	o = at - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	m.StepsLeft = b - 1
	au = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = au
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if d == e {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ad == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if uint32(e-d) <= 31 {
		goto q
	}
	j = e - 16
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	c = j
	H = d
r:
	I = 16
	J = c - H + I
	if uint32(J) <= 1044479 {
		goto s
	}
	t = I
t:
	N = l1 + t<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = -2
	u = al & Q
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v&Q)+4)) = v&1 | c
v:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = int32(int64(am) | int64(int32(1)<<(uint(t)%32)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = an
w:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ao == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 16384
	ac = k
	goto b
n:
	k = d
	goto w
o:
	w = d + 4095
	h = w & -4096
	if h == 0 {
		goto m
	}
	x = l0 & -4096
	if x == h {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = base.I32_rem_u_s(h, y)
	if ae != 0 {
		goto k
	}
	af = base.I32_rem_u_s(x-h, y)
	if af != 0 {
		goto j
	}
	z = l0 & -1048576
	A = 12
	i = int32(uint32(w-z) >> (uint(A) % 32))
	B = int32(uint32(l0)>>(uint(A)%32)) & 255
	if i != B {
		goto z
	}
A:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ah)
	goto p
z:
	C = 256
	if uint32(i) <= uint32(C) {
		goto B
	}
	D = i
C:
	f = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(uint32(f) >> 5)
	if f == D {
		goto i
	}
	F = z + 160 + E<<2
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ag & base.I32_rotl(int32(-2), f)
	G = f + 1
	if B != G {
		f = G
		goto D
	}
	goto A
B:
	D = C
	goto C
q:
	ai = *(*int32)(unsafe.Add(a, 8))
	c = 0
	H = ai
	goto r
s:
	r = 26 - base.I32_clz(J|1)
	s = 16
	ak = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto E
	}
	K = s
F:
	L = K + 1
	if ak == 0 {
		goto h
	}
	t = L
	goto t
E:
	K = r
	goto F
u:
	P = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	goto v
x:
	R = k + 4095
	l = R & -4096
	if l == 0 {
		goto g
	}
	S = l0 & -4096
	if S == l {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = base.I32_rem_u_s(l, T)
	if ap != 0 {
		goto e
	}
	aq = base.I32_rem_u_s(S-l, T)
	if aq != 0 {
		goto d
	}
	U = l0 & -1048576
	V = 12
	n = int32(uint32(R-U) >> (uint(V) % 32))
	W = int32(uint32(l0)>>(uint(V)%32)) & 255
	if n != W {
		goto G
	}
H:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(as)
	goto y
G:
	X = 256
	if uint32(n) <= uint32(X) {
		goto I
	}
	Y = n
J:
	g = n
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(uint32(g) >> 5)
	if g == Y {
		goto c
	}
	aa = U + 160 + Z<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar & base.I32_rotl(int32(-2), g)
	ab = g + 1
	if W != ab {
		g = ab
		goto K
	}
	goto H
I:
	Y = X
	goto J
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var cv uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, r, d, cw, cx, aO, cy, e, C, aP, cz, s, aQ, S, T, U int32
	var cA, cB, aR, cC, w, aS, aT, aU, V, aV, aW, D, W, X, aX, cD int32
	var aY, aZ, Y, a0, a1, a2, Z, aa, a3, cE, ab, a4, a5, x, c, cF int32
	var cG, h, ac, E, a6, cH, a7, a8, F, cI, a9, ba, bb, bc, ad, ae int32
	var af, ag, ah, cJ, ai, G, cK, aj, ak, cL, H, bd, be, al, cM, cN int32
	var cO, cP, cQ, bf, bg, am, bh, an, bi, bj, I, cR, bk, cS, bl, bm int32
	var bn, cT, cU, cV, ao, cW, bo, bp, cX, bq, ap, aq, cY, br, ar, as int32
	var cZ, bs, bt, c0, bu, bv, c1, c2, at, i, au, bw, g, c3, bx, n int32
	var av, by, aw, bz, ax, bA, ay, bB, az, bC, aA, bD, aB, bE, bF, c4 int32
	var j, k, l, bG, bH, J, c5, bI, c6, bJ, bK, c7, c8, c9, bL, da int32
	var db, dc, dd, de, bM, bN, df, dg, bO, dh, di, bP, dj, dk, dl, dm int32
	var aC, dn, do, bQ, dp, dq, bR, dr, bS, bT, bU, bV, bW, y, ds, bX int32
	var bY, o, z, dt, du, bZ, A, K, b0, b1, b2, b3, b4, dv, b5, aD int32
	var aE, b6, dw, dx, b7, aF, v, aG, p, aH, dy, b8, L, b9, ca, dz int32
	var dA, cb, cc, N, cd, ce, cf, B, cg, ch, dB, ci, dC, aI, aJ, cj int32
	var t, O, ck, cl, cm, cn, P, dD, aK, co, dE, cp, dF, f, dG, cq int32
	var dH, cr, dI, dJ, dK, dL, dM, aL, cs, dN, dO, dP, aM, dQ, dR, ct int32
	var dS, dT, dU, Q, dV, cu, dW, dX, dY, u, dZ, q, aN, d0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cK, cN, cP, cT, cU, cV, c0, c2, c9, da, db, dc, dd, dn, dp, dq
	_, _, _, _, _, _, _, _ = dr, dE, dF, dQ, dT, dW, dX, dY
	R = l1 & -1048576
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&1048575 != 0 {
		goto o
	}
p:
	if r != 0 {
		goto q
	}
	aO = R + 32
r:
	cy = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = cy + 996
	C = 0
	aP = base.B2i32(r != C)
	cz = m.G0
	s = cz - 16
	m.G0 = s
	if d&1048575 == C {
		goto s
	}
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d&-1048576|int32(uint32(d)>>17)&4)+192))))
	if int32(uint32(cZ)>>(uint(int32(uint32(d)>>14))%32))&1 != 0 {
		goto t
	}
	at = d & -1048576
	i = at | 84
	au = int32(uint32(d) >> 12)
	bw = au & 255
	g = int32(uint32(bw) >> 5)
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+g<<2)))))
	bx = c3 & (int32(-1) << (uint(au) % 32))
	if bx != 0 {
		goto u
	}
	n = 256
	av = g + 1
	if av == 8 {
		l = n
		goto a
	}
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+av<<2)))))
	if by != 0 {
		j = av
		k = by
		goto b
	}
	aw = g + 2
	if aw == 8 {
		l = n
		goto a
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+aw<<2)))))
	if bz != 0 {
		j = aw
		k = bz
		goto b
	}
	ax = g + 3
	if ax == 8 {
		l = n
		goto a
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+ax<<2)))))
	if bA != 0 {
		j = ax
		k = bA
		goto b
	}
	ay = g + 4
	if ay == 8 {
		l = n
		goto a
	}
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+ay<<2)))))
	if bB != 0 {
		j = ay
		k = bB
		goto b
	}
	az = g + 5
	if az == 8 {
		l = n
		goto a
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+az<<2)))))
	if bC != 0 {
		j = az
		k = bC
		goto b
	}
	aA = g + 6
	if aA == 8 {
		l = n
		goto a
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+aA<<2)))))
	if bD != 0 {
		j = aA
		k = bD
		goto b
	}
	aB = g + 7
	if aB == 8 {
		l = n
		goto a
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+aB<<2)))))
	if bE != 0 {
		j = aB
		k = bE
		goto b
	}
	if g == 0 {
		l = n
		goto a
	}
	bF = g | 8
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+bF<<2)))))
	j = bF
	k = c4
b:
	l = base.I32_ctz(k) | j<<5
a:
	bG = au & 31
	bH = (l-bw)<<12 + 4096
	if r != C {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = 48
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+48))))
	dc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bL)+48)), base.Ui32(bH)))
	dd = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(d)>>15)&28)+116)), base.Ui32(base.I32_rotl(int32(-2), bG))))
c:
	m.G0 = s + 16
	m.StepsLeft = b
	return 0
w:
	dq = base.B2i32(uint32(l2) < 4081)
	if uint32(l2) < 4081 {
		goto x
	}
	bR = 4095
y:
	dr = base.B2i32(1044480 < uint32(l2))
	if 1044480 < uint32(l2) {
		goto z
	}
	bS = bR
A:
	bT = 16
	if uint32(l2) <= uint32(bT) {
		goto B
	}
	bU = l2
C:
	if uint32(l2) < 4081 {
		goto D
	}
	bV = 2093056
E:
	if 1044480 < uint32(l2) {
		goto F
	}
	bW = bV
G:
	y = (bS + bU) & bW
	if r != 0 {
		goto H
	}
	bX = R + 32
I:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	o = bY + 996
	z = base.B2i32(r != 0)
	if 1044481 <= uint32(y) {
		goto J
	}
	if uint32(y) <= 4080 {
		goto K
	}
	bZ = y + 4095
	A = bZ & 2093056
	K = 28 - base.I32_clz(A-1)
	b0 = 16
	if uint32(K) < 32 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn10874(m, int32(uint32(K)>>5), 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d&-1048576)+8)))
	if cw != 2 {
		goto w
	}
	goto p
q:
	cx = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	aO = cx & -4
	goto r
M:
	de = m.G1
	bM = 40
	*(*int32)(unsafe.Add(a, uint32(de+bM))) = ak
	bN = 8530192
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df+bM)))
	m.StepsLeft = b - 1
	bO = Fn927(m, dg)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, _consts[36]))
	if dh < 0 {
		goto N
	}
	m.StepsLeft = b - 1
	di = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bP = di
O:
	dj = *(*int32)(unsafe.Add(a, _consts[37]))
	dk = *(*int32)(unsafe.Add(a, _consts[38]))
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if dl == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dm = Fn1018(m, bN)
	a = m.M
	b = m.StepsLeft
	aC = 25925896
	m.StepsLeft = b - 1
	dn = Fn985(m, bN, dm, 1, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aC)
	a = m.M
	b = m.StepsLeft
P:
	m.StepsLeft = b - 1
	do = Fn1018(m, bO)
	a = m.M
	b = m.StepsLeft
	bQ = 25925896
	m.StepsLeft = b - 1
	dp = Fn985(m, bO, do, 1, bQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = dk
	*(*int32)(unsafe.Add(a, _consts[37])) = dj
	if base.B2i32(bP == 0) == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(aQ)
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = S + 6328
	U = s + 8
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+48))))
	if cA != 0 {
		goto S
	}
T:
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[41]))))
	aT = 32 - aS
	if w != 0 {
		goto U
	}
	aU = 0
V:
	V = w + aU<<2
	aV = -2
	aW = d * -480352335
	if uint32(aW) <= 1 {
		goto W
	}
	D = aW & aV
X:
	W = int32(uint32(D) >> (uint(aS) % 32))
	X = V + W<<3
	aX = *(*int32)(unsafe.Add(a, uint32(w+W<<2)))
	if aX == 0 {
		x = X
		goto e
	}
	if D == aX&-2 {
		goto Y
	}
Z:
	aY = -1
	aZ = int32(int64(aY<<(uint(aT)%32)) ^ int64(aY))
	Y = aZ & (W + 1)
	a0 = V + Y<<3
	a1 = *(*int32)(unsafe.Add(a, uint32(w+Y<<2)))
	if a1 == 0 {
		x = a0
		goto e
	}
	a2 = Y
	Z = 2
	aa = a0
	a3 = a1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == a3&-2 {
		goto ab
	}
ac:
	ab = (a2 + Z) & aZ
	a4 = V + ab<<3
	a5 = *(*int32)(unsafe.Add(a, uint32(w+ab<<2)))
	if a5 != 0 {
		a2 = ab
		Z = Z + 1
		aa = a4
		a3 = a5
		goto aa
	}
	x = a4
e:
	c = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if cG != 0 {
		goto ad
	}
ae:
	cL = 0
	H = int32(1) << (uint(int32(uint32(c)>>4)) % 32)
	bd = c & -16384
	be = int32(uint32(c)>>9) & 31
	al = bd | be<<2
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if H&cM == cL {
		goto af
	}
f:
	goto c
ag:
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(cF+40))) = aR
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if cB != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	m.StepsLeft = b - 1
	aR = Fn1044(m, T)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto ag
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(cC)
	goto T
U:
	aU = int32(1) << (uint(aT) % 32)
	goto V
W:
	D = aV
	goto X
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if cD == d {
		x = X
		goto e
	}
	goto Z
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cE == d {
		x = aa
		goto e
	}
	goto ac
ad:
	h = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ac = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = E & 128
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = E & 15
	if a7 == ac {
		ae = ac
		af = ac
		goto g
	}
	a8 = m.G1
	F = a8 + 52
	cI = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cI != a9&1073741823 {
		aj = 63
		goto h
	}
	if E&3 != 1 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ba == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ba - 1
	ak = 0
ai:
	if ak != 0 {
		goto M
	}
	goto ae
h:
	ak = aj
	goto ai
g:
	ag = h + 4
aj:
	cv++
	if cv&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	cJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ag))), base.Ui32(ah), base.Ui32(ae)))
	if ah != cJ {
		goto aj
	}
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(a6 == ai) == ai {
		goto ak
	}
al:
	G = 0
	if base.B2i32(cH == G)&base.B2i32(G <= ah) != 0 {
		aj = G
		goto h
	}
	cK = base.AtomicNotify(m, ag, int32(0), int32(1))
	aj = G
	goto h
i:
	if a6 != 0 {
		goto am
	}
an:
	bb = a9 << 1 & (E << 29) >> 31 & 2147483647
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad
	if ad == a8+124 {
		ae = bb
		af = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad-4))) = bc
	ae = bb
	af = F
	goto g
am:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = h + 16
	goto an
ak:
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = 0
	goto al
af:
	if aP == 0 {
		goto ao
	}
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if cO&H != 0 {
		goto j
	}
	cP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(al))), base.Ui32(H)))
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if cQ == c {
		goto ap
	}
aq:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = -2
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(am&bh))) = an | am&bi
	*(*int32)(unsafe.Add(a, uint32(an&bh)+4)) = am | an&bi
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != C {
		goto ar
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = 48
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)+48))))
	cV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bn)+48)), base.Ui32(bj)))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ao)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+293)))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(base.B2i32(cW != ao))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if bo == ao {
		goto as
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = -2
	ap = cX & bq
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq&bq)+4)) = aq&1 | c
	goto f
ao:
	cN = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(bd+be<<2)+384)), base.Ui32(int32(int64(H)^int64(int32(-1))))))
	goto j
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&1 != 0 {
		goto at
	}
	bg = bf & -2
au:
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = bg
	goto aq
at:
	bg = 0
	goto au
av:
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	br = -2
	ar = cY & br
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as&br)+4)) = as&1 | c
	goto f
ar:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	bk = cR + bj
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42]))) = bk
	cS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	if uint32(cS<<3) < uint32(bk) {
		goto aw
	}
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if bl != 0 {
		goto av
	}
	bm = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = c
	goto f
aw:
	m.StepsLeft = b - 1
	Fn3683(m, I+4992)
	a = m.M
	b = m.StepsLeft
	goto ax
as:
	bp = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = c
	goto f
t:
	bs = int32(uint32(d) >> 4)
	bt = d & -16384
	if aP == 0 {
		goto ay
	}
	bu = int32(1) << (uint(bs) % 32)
	bv = bt + int32(uint32(d)>>7)&124
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)))))
	if bu&c1 != 0 {
		goto c
	}
	c2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bv))), base.Ui32(bu)))
	goto c
ay:
	c0 = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(bt+int32(uint32(d)>>7)&124)+384)), base.Ui32(base.I32_rotl(int32(-2), bs))))
	goto c
u:
	j = g
	k = bx
	goto b
v:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	bI = c5 + bH
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42]))) = bI
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[43])))
	if uint32(c6<<3) < uint32(bI) {
		goto az
	}
aA:
	bJ = int32(1) << (uint(bG) % 32)
	bK = int32(uint32(d)>>15)&28 + (at | 20)
	c7 = 0
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	if bJ&c8 == c7 {
		goto aB
	}
aC:
	goto c
az:
	m.StepsLeft = b - 1
	Fn3683(m, J+4992)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	c9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bK))), base.Ui32(bJ)))
	goto aC
N:
	bP = 0
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto R
x:
	bR = 15
	goto y
z:
	bS = 1048575
	goto A
B:
	bU = bT
	goto C
D:
	bV = 8176
	goto E
F:
	bW = -1048576
	goto G
d:
	if u != 0 {
		goto aD
	}
	dZ = m.G0
	q = dZ - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8470397
	aN = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, aN, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	d0 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn973(m, d0, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = aN
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ds = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	bX = ds & -4
	goto I
J:
	m.StepsLeft = b - 1
	dt = Fn3407(m, o, y, z, 1)
	a = m.M
	b = m.StepsLeft
	u = dt
	goto d
K:
	m.StepsLeft = b - 1
	du = Fn3408(m, o, y, z, 1)
	a = m.M
	b = m.StepsLeft
	u = du
	goto d
k:
	O = t & -1048576
	ck = O | int32(uint32(t)>>15)&28
	cl = 1
	cm = 12
	cn = int32(uint32(t) >> (uint(cm) % 32))
	P = cl << (uint(cn) % 32)
	dD = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	*(*int32)(unsafe.Add(a, uint32(ck)+52)) = int32(int64(P) | int64(dD))
	aK = cn&255 + int32(uint32(bZ)>>(uint(cm)%32)) - cl
	co = int32(uint32(aK) >> 5)
	if uint32(aK) < 256 {
		goto aE
	}
	dU = m.G0
	Q = dU - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(Q))) = co
	m.StepsLeft = b - 1
	dV = Fn10873(m, 8584077, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = dV
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if aJ != 0 {
		t = aJ
		goto k
	}
	m.StepsLeft = b - 1
	cj = Fn3410(m, o, A, K, z)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		t = cj
		goto k
	}
	u = 0
	goto d
aF:
	m.StepsLeft = b - 1
	Fn10874(m, cg, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn10874(m, v, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b1 = -1
	b2 = b1 << (uint(K) % 32)
	if r != 0 {
		goto aL
	}
	b3 = 96
aM:
	b4 = o + b3
	dv = *(*int32)(unsafe.Add(a, uint32(b4)+68))
	b5 = b2 & dv
	if b5 != 0 {
		goto aN
	}
	aD = -1
aO:
	if uint32(b0) < uint32(aD) {
		goto aP
	}
	aE = aD
aQ:
	if z|base.B2i32(aE != -1) == 0 {
		goto aR
	}
	v = aE
	aG = b4
aS:
	if v == -1 {
		goto aT
	}
	if 17 <= uint32(v) {
		goto aK
	}
	p = *(*int32)(unsafe.Add(a, uint32(aG+v<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if dy == 1 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A + aH
	m.StepsLeft = b - 1
	Fn3415(m, aG, p, v)
	a = m.M
	b = m.StepsLeft
	aI = aH
m:
	aJ = aI
	goto l
aL:
	b3 = 24
	goto aM
aN:
	aD = base.I32_ctz(b5)
	goto aO
aP:
	aE = b1
	goto aQ
aR:
	b6 = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+299)))
	if dw != 1 {
		aI = b6
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)+92))
	b7 = dx & b2
	if b7 != 0 {
		goto aW
	}
	aF = -1
aX:
	if uint32(b0) < uint32(aF) {
		aI = b6
		goto m
	}
	v = aF
	aG = bY + 1020
	goto aS
aW:
	aF = base.I32_ctz(b7)
	goto aX
aT:
	aJ = 0
	goto l
aU:
	b8 = aH + 4095
	L = b8 & -4096
	if L == 0 {
		goto aJ
	}
	b9 = p & -4096
	if b9 == L {
		goto aI
	}
	ca = *(*int32)(unsafe.Add(a, _consts[35]))
	dz = base.I32_rem_u_s(L, ca)
	if dz != 0 {
		goto aH
	}
	dA = base.I32_rem_u_s(b9-L, ca)
	if dA != 0 {
		goto aG
	}
	cb = p & -1048576
	cc = 12
	N = int32(uint32(b8-cb) >> (uint(cc) % 32))
	cd = int32(uint32(p)>>(uint(cc)%32)) & 255
	if N != cd {
		goto aY
	}
aZ:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(dC)
	goto aV
aY:
	ce = 256
	if uint32(N) <= uint32(ce) {
		goto a0
	}
	cf = N
a1:
	B = N
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(uint32(B) >> 5)
	if B == cf {
		goto aF
	}
	ch = cb + 160 + cg<<2
	dB = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dB & base.I32_rotl(int32(-2), B)
	ci = B + 1
	if cd != ci {
		B = ci
		goto a2
	}
	goto aZ
a0:
	cf = ce
	goto a1
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dW = 48
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cu)+48))))
	dY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cu)+48)), base.Ui32(A)))
	u = t
	goto d
aE:
	dE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O+co<<2)+84)), base.Ui32(int32(1)<<(uint(aK)%32))))
	if z == 0 {
		goto a3
	}
	cp = int32(uint32(t)>>17) & 7
	dF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O+cp<<2)+116)), base.Ui32(P)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	cq = dG + A
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))) = cq
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	if uint32(dH<<3) < uint32(cq) {
		goto a4
	}
a5:
	ct = O + cp<<2
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)+20))))
	if dS&P == 0 {
		goto a6
	}
a7:
	u = t
	goto d
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	dI = *(*int32)(unsafe.Add(a, uint32(cr)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+968))
	if dJ == 3 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	if dK != 99 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	aL = dM - 1
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	if uint32(cs) <= uint32(aL) {
		goto a8
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+aL<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = dO - -1048576
	dP = *(*int32)(unsafe.Add(a, uint32(cr)))
	aM = *(*int32)(unsafe.Add(a, uint32(dP)+68))
	dQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aM)+1260)), base.Ui32(int32(1))))
	dR = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aM)+1276)), uint32(dR))
	m.StepsLeft = b - 1
	Fn7353(m, aM)
	a = m.M
	b = m.StepsLeft
n:
	goto a5
a8:
	m.StepsLeft = b - 1
	Fn10874(m, aL, cs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	dT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ct+20))), base.Ui32(P)))
	goto a7
aD:
	if l2 != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.StepsLeft = b
	return 1
a9:
	base.MemoryCopy(m, u, d, l2)
	goto ba
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, t, S, o, f, aZ, a0, a1, a2, T, U, a3, V, W, y int32
	var g, a4, a5, z, a6, a7, a8, X, Y, a9, A, ba, bb, bc, Z, u int32
	var bd, aa, B, ab, C, ac, D, ad, be, ae, af, ag, ah, c, bf, h int32
	var bg, bh, bi, bj, bk, bl, bm, ai, bn, bo, bp, bq, br, E, bs, bt int32
	var v, p, i, bu, bv, bw, bx, aj, ak, by, al, am, F, an, ao, q int32
	var w, j, ap, aq, d, e, ar, k, G, as, at, au, av, aw, ax, ay int32
	var az, H, I, aA, aB, aC, aD, aE, x, n, aF, aG, aH, aI, J, aJ int32
	var K, aK, L, aL, aM, aN, aO, N, aP, aQ, O, aR, P, Q, aS, bz int32
	var aT, R, bA, aU, bB, aV, bC, bD, r int32
	var aW, aX, l, bE int64
	_, _, _, _, _, _, _, _, _, _ = aZ, a0, a1, bd, bn, bs, bu, bv, bw, bD
	s = 2
	if 1073741824 < uint32(l1) {
		r = s
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto i
	}
	aX = base.I64_extend_i32_u(l1) * 12
	if base.B2i32(int64(uint64(aX)>>32) == 0) == 0 {
		goto j
	}
	v = base.I32_wrap_i64(aX)
	m.StepsLeft = b - 1
	p = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto k
	}
	an = 0
	m.StepsLeft = b - 1
	ao = Fn3833(m, l0, v)
	a = m.M
	b = m.StepsLeft
	if ao == an {
		q = an
		goto b
	}
	m.StepsLeft = b - 1
	Fn1132(m, l0, v)
	a = m.M
	b = m.StepsLeft
	q = ao
b:
	w = q
e:
	if w == 0 {
		r = s
		goto a
	}
	j = w
c:
	if l1 == 0 {
		goto f
	}
	ap = l1 & 7
	aq = j + l1<<2
	if uint32(l1) < 8 {
		goto l
	}
	d = j
	e = aq
	ar = l1 & 2147483640
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	G = 8
	*(*int64)(unsafe.Add(a, uint32(e+G))) = l
	*(*int32)(unsafe.Add(a, uint32(d+G))) = k
	as = 16
	*(*int64)(unsafe.Add(a, uint32(e+as))) = l
	*(*int32)(unsafe.Add(a, uint32(d+12))) = k
	at = 24
	*(*int64)(unsafe.Add(a, uint32(e+at))) = l
	*(*int32)(unsafe.Add(a, uint32(d+as))) = k
	au = 32
	*(*int64)(unsafe.Add(a, uint32(e+au))) = l
	*(*int32)(unsafe.Add(a, uint32(d+20))) = k
	*(*int64)(unsafe.Add(a, uint32(e+40))) = l
	*(*int32)(unsafe.Add(a, uint32(d+at))) = k
	*(*int64)(unsafe.Add(a, uint32(e+48))) = l
	*(*int32)(unsafe.Add(a, uint32(d+28))) = k
	*(*int64)(unsafe.Add(a, uint32(e+56))) = l
	av = d + au
	aw = e - -64
	ax = ar - G
	if ax != 0 {
		d = av
		e = aw
		ar = ax
		goto m
	}
	if ap == 0 {
		goto f
	}
	ay = av
	az = aw
n:
	H = ay
	I = az
	aA = ap
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	aB = aA - 1
	if aB != 0 {
		H = H + 4
		I = I + 8
		aA = aB
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto p
	}
	aC = base.I32_clz(l1 - 1)
q:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aC) | bE&-256 + 256
	if t != 0 {
		goto r
	}
s:
	r = 1
a:
	m.StepsLeft = b
	return r
i:
	aW = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(aW)>>32)) != 0 {
		r = s
		goto a
	}
	S = base.I32_wrap_i64(aW)
	m.StepsLeft = b - 1
	o = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		r = s
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = 48
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	a1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(S)))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	T = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(a2) < uint32(T) {
		j = o
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+968))
	if a3 != 0 {
		j = o
		goto c
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	W = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if W == -1 {
		goto t
	}
	y = W
u:
	if uint32(V) < uint32(y) {
		j = o
		goto c
	}
	g = U + 832
	a4 = 5
	a5 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a5+172)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+968))
	if a7 != 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(X)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(V) | base.I64_extend_i32_u(y)<<32
	if a8 == Y {
		goto v
	}
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(bp)
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bq != 99 {
		goto d
	}
w:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(a4))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(br)+68))
	bs = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(E)+1260)), base.Ui32(int32(2))))
	bt = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+1276)), uint32(bt))
	m.StepsLeft = b - 1
	Fn7353(m, E)
	a = m.M
	b = m.StepsLeft
d:
	j = o
	goto c
t:
	y = T
	goto u
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	if A != z {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+968))
	if bb&-2 == 2 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+112))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+3668)) = uint8(Z)
	u = *(*int32)(unsafe.Add(a, uint32(A)+112))
	bd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(u)+4020)), base.Ui32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+944))
	if aa == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+940))
	ab = aa << 2
	C = ab - 4
	ac = 28
	if C&ac != ac {
		goto x
	}
	ah = B
y:
	if uint32(C) < 28 {
		goto h
	}
	c = ah
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(h)
	bg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(h)
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(h)
	bi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(h)
	bj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(h)
	bk = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+2316)) = uint8(h)
	bl = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2316)) = uint8(h)
	bm = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(h)
	ai = c + 32
	if ai != B+ab {
		c = ai
		goto z
	}
h:
	bn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u)+4020)), base.Ui32(int32(1))))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bo == 99 {
		goto w
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
x:
	D = B
	ad = 0 - (int32(uint32(C)>>2)+1)&7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+2316)) = uint8(ae)
	af = D + 4
	ag = ad + ae
	if ag != 0 {
		D = af
		ad = ag
		goto A
	}
	ah = af
	goto y
j:
	w = 0
	goto e
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = 48
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(v)))
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(bx) < uint32(aj) {
		q = p
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	by = *(*int32)(unsafe.Add(a, uint32(ak)+968))
	if by != 0 {
		q = p
		goto b
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	am = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if am == -1 {
		goto B
	}
	F = am
C:
	if uint32(al) < uint32(F) {
		q = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, ak+832, i, 5, al, F)
	a = m.M
	b = m.StepsLeft
	w = p
	goto e
B:
	F = aj
	goto C
l:
	ay = j
	az = aq
	goto n
p:
	aC = 32
	goto q
r:
	aD = 32 - aY
	aE = int32(1) << (uint(aD) % 32)
	x = t
	n = t + aE<<2
	aF = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 2 <= uint32(aG) {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aV = aF + 1
	if aE != aV {
		x = x + 4
		n = n + 8
		aF = aV
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bC)+48)), base.Ui32(int32(12)<<(uint(aD)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto s
E:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aI = 32 - aH
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = aG & -2
	K = int32(uint32(aJ) >> (uint(aH) % 32))
	aK = 2
	L = J + K<<(uint(aK)%32)
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aL) < uint32(aK) {
		goto G
	}
	aN = -1
	aO = K
	N = 1
	aP = L
	aQ = aL
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ | O
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = (aO + N) & int32(int64(aN<<(uint(aI)%32))^int64(aN))
	Q = aR + P<<2
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(O) < uint32(aS) {
		aO = P
		N = N + O
		aP = Q
		aQ = aS
		goto H
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aT = Q
	R = aR + int32(1)<<(uint(32-bz)%32)<<2 + P<<3
I:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aJ
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bB
	goto F
G:
	if J != 0 {
		goto J
	}
	aM = 0
K:
	aT = L
	R = J + aM<<2 + K<<3
	goto I
J:
	aM = int32(1) << (uint(aI) % 32)
	goto K
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, t, K, u, v, h, L, N, O, d, P, Q, R, S, T int32
	var U, V, w, W, x, f, i, X, j, y, z, A, k, l, B, n int32
	var Y, o, Z, C, aa, ab, ac, ad, D, E, ae, af, ag, ah, ai, p int32
	var q, F, G, aj, ak, al, am, an, ao, ap, aq, ar, as, at, r, au int32
	var av, s, g, H, aw, ax, ay, az, e int32
	var aA, aB, aC, aD, aE, aF, aG, I int64
	_, _ = L, O
	J = m.G0
	c = J - 128
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(4294967293 < uint32(t))|t&1 != 0 {
		e = 0
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if K == 1 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, d, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l5
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aG
	R = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l2
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if W == 1 {
		goto f
	}
	f = w
g:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if i != 0 {
		goto h
	}
	j = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	I = -2
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	if l7 != 0 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	A = l4 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	k = A
	l = f & -25
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	if 0 < j {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, E, l1, c+32)
	a = m.M
	b = m.StepsLeft
	if ag == 1 {
		e = 1
		goto a
	}
	if l7 != 0 {
		goto n
	}
	r = 0
	if l6 == r {
		e = r
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, d, c+20)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 0
	if g <= s {
		goto o
	}
	H = g
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+204))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, d, s, g, g, l5, s+H)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+188))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, d, l4+16)
	a = m.M
	b = m.StepsLeft
	e = r
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.StepsLeft = b - 1
	L = Fn3887(m, h, 8628325, 36)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4071(m, v, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn3887(m, h, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, v, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	x = w & -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	f = x
	goto g
h:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = X
	goto i
j:
	y = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	k = y
	l = f&-25 | l7<<3
	goto b
k:
	z = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	k = z
	l = f & -25
	goto b
l:
	B = j
	n = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch Z {
	case 0:
		C = 192
		goto c
	case 1:
		goto r
	default:
	}
s:
	D = B - 1
	if D != 0 {
		B = D
		n = n + 4
		goto q
	}
	goto m
c:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+C)))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32, int32))(m, d, aa, ab, k)
	a = m.M
	b = m.StepsLeft
	goto s
r:
	C = 196
	goto c
n:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	if !(0 < l5) {
		as = *(*int32)(unsafe.Add(a, uint32(d)))
		at = *(*int32)(unsafe.Add(a, uint32(as)+188))
		m.StepsLeft = b - 1
		m.T0[at].(func(*base.Module, int32, int32))(m, d, l4+16)
		a = m.M
		b = m.StepsLeft
		e = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = -2
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = 1
	if p <= q {
		goto t
	}
	G = p
u:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+204))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, d, q, c, F, l5, q+G)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+188))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, d, l4+16)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+28))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+188))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, d, ap)
	a = m.M
	b = m.StepsLeft
	e = p
	goto a
t:
	G = l5 - F
	goto u
o:
	H = l5 - 1
	goto p
}
func Fn4040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, ck, c, aE, w, cl, cm, x, L, N, O, cn, co, P, j, cp int32
	var Q, R, cq, aF, cr, cs, ct, cu, h, cv, cw, S, aG, cx, aH, T int32
	var aI, cy, aJ, aK, U, V, aL, cz, cA, W, aM, cB, y, aN, aO, cC int32
	var aP, k, o, z, A, cD, aQ, aR, X, B, aS, aT, aU, cE, e, C int32
	var aV, cF, aW, Y, p, aX, g, Z, q, r, s, f, t, i, aa, aY int32
	var aZ, a0, l, ab, ac, a1, ad, cG, a2, a3, a4, ae, a5, a6, n, cH int32
	var a7, a8, a9, cI, ba, bb, cJ, bc, bd, cK, be, bf, bg, cL, bh, bi int32
	var af, ag, bj, bk, bl, bm, bn, bo, bp, bq, u, br, bs, bt, bu, ah int32
	var bv, bw, bx, D, E, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var F, G, bJ, bK, bL, bM, ai, bN, aj, bO, bP, cM, H, bQ, ak, bR int32
	var bS, cN, bT, al, d, I, am, bU, cO, cP, bV, J, v, an, ao, bW int32
	var cQ, bX, ap, bY, cR, bZ, b0, aq, ar, b1, cS, cT, as, b2, b3, b4 int32
	var K, at, b5, cU, b6, b7, au, av, b8, cV, cW, aw, cX, b9, ax, cY int32
	var ca, ay, cb, cZ, cc, cd, az, aA, ce, c0, c1, aB, cf, c2 int32
	var c3, c4, c5, c6, cg, aC, ch, c7, c8, c9, da, db, ci, dc, dd, de int64
	var df, dg, dh, cj, di, dj int64
	aD = 0
	ck = m.G0
	c = ck - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE == aD {
		goto i
	}
	h = aE
j:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cv&1 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	if y <= aN {
		goto l
	}
	m.StepsLeft = b - 1
	aO = Fn11164(m, l2, y, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cC <= 0 {
		goto d
	}
	aP = 0
	k = aP
	o = aP
	z = aO
	A = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = cD + k
	if o < A {
		goto n
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	X = A<<(uint(aR)%32) | aR
	m.StepsLeft = b - 1
	B = Fn11164(m, l2, X, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(k+B))) = c6
	aS = B
	aT = X
q:
	aU = o + 1
	cE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aU < cE {
		k = k + 8
		o = aU
		z = aS
		A = aT
		goto m
	}
d:
	e = c + 20
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C < 2 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = cF
	Y = aV + 8
	p = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int64)(unsafe.Add(a, uint32(Y)))
	if uint32(aW+1) < uint32(base.I32_wrap_i64(cg)) {
		goto s
	}
	if p == C {
		goto b
	}
	g = p
	Z = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int64)(unsafe.Add(a, uint32(q+Z<<3)))
	r = base.I32_wrap_i64(int64(uint64(aC) >> 32))
	s = base.I32_wrap_i64(aC)
	f = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f << 3
	i = f
	aa = q - 8 + t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 0
	if i <= aY {
		l = aY
		goto w
	}
	ch = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint32(r+1) < uint32(base.I32_wrap_i64(ch)) {
		goto x
	}
	aZ = 1
	a0 = i - aZ
	if uint32(s) <= uint32(base.I32_wrap_i64(int64(uint64(ch)>>32))+aZ) {
		i = a0
		aa = aa - 8
		goto v
	}
	l = a0 + 1
w:
	if f == l {
		goto y
	}
	bi = l << 3
	af = q + bi
	ag = l + 1
	if f == ag {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t+q-4)))
	if uint32(r) < uint32(bn) {
		goto A
	}
	bo = r
B:
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(s) < uint32(bp) {
		goto C
	}
	bq = bp
D:
	if g <= f {
		goto a
	}
	u = g - f
	if f <= l {
		goto E
	}
	bF = 0
	if f+1 != g {
		goto F
	}
	bN = bF
G:
	aj = 3
	bO = bN << (uint(aj) % 32)
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int64)(unsafe.Add(a, uint32(bP+f<<(uint(aj)%32)+bO)))
	*(*int64)(unsafe.Add(a, uint32(bO+(bP+ag<<(uint(aj)%32))))) = dh
a:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(cM+bi))) = base.I64_extend_i32_u(bq) | base.I64_extend_i32_u(bo)<<32
	H = g - f + l + 1
e:
	bQ = Z + 1
	if bQ < C {
		g = H
		Z = bQ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
b:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bS
	if ak <= bR {
		goto H
	}
	bT = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT
	al = c + 20
	d = c + 8
	I = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am <= I {
		J = I
		v = I
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(al)))
	cO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if cO != 0 {
		J = I
		v = 0
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = 1
	J = cP + bV
	v = bV
f:
	if v < am {
		goto J
	}
	K = J
K:
	if uint32(K) <= 1114110 {
		goto L
	}
g:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cX <= 0 {
		goto c
	}
	b9 = 0
	ax = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ca = cY + ax
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ay < cb {
		goto N
	}
	dj = *(*int64)(unsafe.Add(a, uint32(ca)))
	cc = 1
	cd = cb<<(uint(cc)%32) | cc
	m.StepsLeft = b - 1
	az = Fn11164(m, l2, cd, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < aA {
		goto O
	}
	aB = aA
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(l3))) = az
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aB + 1
	*(*int64)(unsafe.Add(a, uint32(az+aB<<3))) = dj
Q:
	cf = b9 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cf < c2 {
		b9 = cf
		ax = ax + 8
		goto M
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(cl) <= 11 {
		goto S
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = (0-L)&7 + L
	O = N + 12
	cn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(cn) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	if N != 0 {
		j = N
		goto T
	}
h:
	m.StepsLeft = b - 1
	co = Fn2611(m, w, 12)
	a = m.M
	b = m.StepsLeft
	P = co
U:
	if P == 0 {
		goto V
	}
	j = P
T:
	cp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R < Q {
		goto W
	}
	aF = 0
X:
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cr == 0 {
		goto R
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn4079(m, cs, j, 0, ct)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = cu
	goto j
V:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	cm = Fn2612(m, w, 12)
	a = m.M
	b = m.StepsLeft
	P = cm
	goto U
W:
	m.StepsLeft = b - 1
	cq = Fn4037(m, cp, Q)
	a = m.M
	b = m.StepsLeft
	aF = cq
	goto X
k:
	cw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cw <= 0 {
		goto c
	}
	S = 0
	aG = aD
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = cx + S
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if T < aI {
		goto Z
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(aH)))
	aJ = 1
	aK = aI<<(uint(aJ)%32) | aJ
	m.StepsLeft = b - 1
	U = Fn11164(m, l2, aK, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < V {
		goto aa
	}
	W = V
ab:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = W + 1
	*(*int64)(unsafe.Add(a, uint32(U+W<<3))) = c4
ac:
	aM = aG + 1
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aM < cB {
		S = S + 8
		aG = aM
		goto Y
	}
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + 1
	cy = *(*int32)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(cy+T<<3))) = c3
	goto ac
aa:
	aL = V << 3
	if aL != 0 {
		goto ad
	}
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	W = cA
	goto ab
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, U, cz, aL)
	goto ae
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o + 1
	c5 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(k+z))) = c5
	aS = z
	aT = A
	goto q
o:
	base.MemoryCopy(m, B, z, k)
	goto p
s:
	aX = p + 1
	if C != aX {
		aW = base.I32_wrap_i64(int64(uint64(cg) >> 32))
		Y = Y + 8
		p = aX
		goto r
	}
	goto b
x:
	f = i - 1
	goto u
y:
	if f < g {
		goto af
	}
	bh = q
ag:
	*(*int64)(unsafe.Add(a, uint32(bh+f<<3))) = aC
	H = g + 1
	goto e
af:
	ab = g - f
	ac = ab & 3
	if ac != 0 {
		goto ah
	}
	ae = ab
ai:
	if uint32(f-g) <= 4294967292 {
		goto aj
	}
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = cL
	goto ag
ah:
	a1 = ac
	ad = g << 3
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cG + ad
	a3 = 8
	c7 = *(*int64)(unsafe.Add(a, uint32(a2-a3)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = c7
	a4 = a1 - 1
	if a4 != 0 {
		a1 = a4
		ad = ad - a3
		goto al
	}
	ae = ab - ac
	goto ai
aj:
	a5 = 3
	a6 = ae + 4
	n = ae<<(uint(a5)%32) + f<<(uint(a5)%32) - 32
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = cH + n
	a8 = 32
	a9 = 24
	c8 = *(*int64)(unsafe.Add(a, uint32(a7+a9)))
	*(*int64)(unsafe.Add(a, uint32(a7+a8))) = c8
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = cI + n
	bb = 16
	c9 = *(*int64)(unsafe.Add(a, uint32(ba+bb)))
	*(*int64)(unsafe.Add(a, uint32(ba+a9))) = c9
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = cJ + n
	bd = 8
	da = *(*int64)(unsafe.Add(a, uint32(bc+bd)))
	*(*int64)(unsafe.Add(a, uint32(bc+bb))) = da
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	be = cK + n
	db = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be+bd))) = db
	bf = 4
	bg = a6 - bf
	if bf < bg {
		a6 = bg
		n = n - a8
		goto am
	}
	goto ak
z:
	ci = *(*int64)(unsafe.Add(a, uint32(af)))
	bj = base.I32_wrap_i64(int64(uint64(ci) >> 32))
	if uint32(bj) < uint32(r) {
		goto an
	}
	bk = bj
ao:
	bl = base.I32_wrap_i64(ci)
	if uint32(s) < uint32(bl) {
		goto ap
	}
	bm = bl
aq:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(bk)<<32 | base.I64_extend_i32_u(bm)
	H = g
	goto e
an:
	bk = r
	goto ao
ap:
	bm = s
	goto aq
A:
	bo = bn
	goto B
C:
	bq = s
	goto D
E:
	if u&1 != 0 {
		goto ar
	}
	ah = u
as:
	if g == f+1 {
		goto a
	}
	bv = ah << 3
	bw = 0
	if bw < i {
		goto at
	}
	bx = bw
au:
	D = bv + bx<<3
	E = bv + t - 8
	by = ah + 2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = *(*int64)(unsafe.Add(a, uint32(E+bz)))
	*(*int64)(unsafe.Add(a, uint32(bz+D))) = dd
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = 8
	de = *(*int64)(unsafe.Add(a, uint32(E+bA-bB)))
	*(*int64)(unsafe.Add(a, uint32(bA+D-bB))) = de
	bC = 16
	bD = 2
	bE = by - bD
	if bD < bE {
		D = D - bC
		E = E - bC
		by = bE
		goto av
	}
	goto a
ar:
	br = u - 1
	bs = 3
	bt = br << (uint(bs) % 32)
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int64)(unsafe.Add(a, uint32(bu+t+bt)))
	*(*int64)(unsafe.Add(a, uint32(bt+(bu+ag<<(uint(bs)%32))))) = dc
	ah = br
	goto as
at:
	bx = i
	goto au
F:
	bG = 0
	if bG < i {
		goto aw
	}
	bH = bG
ax:
	bI = bF
	F = bH<<3 + 16
	G = t
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = 8
	df = *(*int64)(unsafe.Add(a, uint32(bJ+G)))
	*(*int64)(unsafe.Add(a, uint32(bJ+F-bK))) = df
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	dg = *(*int64)(unsafe.Add(a, uint32(bL+G+bK)))
	*(*int64)(unsafe.Add(a, uint32(bL+F))) = dg
	bM = 16
	ai = bI + 2
	if u&-2 != ai {
		bI = ai
		F = F + bM
		G = G + bM
		goto ay
	}
	if u&1 == 0 {
		goto a
	}
	bN = ai
	goto G
aw:
	bH = i
	goto ax
H:
	m.StepsLeft = b - 1
	cN = Fn11164(m, l2, bS, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bT = cN
	goto I
J:
	an = J
	ao = v << 3
	bW = am - v
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	cj = *(*int64)(unsafe.Add(a, uint32(cQ+ao)))
	bX = base.I32_wrap_i64(cj) - 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap < bY {
		goto aA
	}
	bZ = 1
	b0 = bY<<(uint(bZ)%32) | bZ
	m.StepsLeft = b - 1
	aq = Fn4037(m, l2, b0)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ar {
		goto aB
	}
	as = ar
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as + 1
	*(*int64)(unsafe.Add(a, uint32(aq+as<<3))) = base.I64_extend_i32_u(an) | base.I64_extend_i32_u(bX)<<32
aD:
	b2 = 1
	b3 = base.I32_wrap_i64(int64(uint64(cj)>>32)) + b2
	b4 = bW - b2
	if b4 != 0 {
		an = b3
		ao = ao + 8
		bW = b4
		goto az
	}
	K = b3
	goto K
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap + 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(cR+ap<<3))) = base.I64_extend_i32_u(an) | base.I64_extend_i32_u(bX)<<32
	goto aD
aB:
	b1 = ar << 3
	if b1 != 0 {
		goto aE
	}
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = cT
	goto aC
aE:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aq, cS, b1)
	goto aF
L:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at < b5 {
		goto aG
	}
	b6 = 1
	b7 = b5<<(uint(b6)%32) | b6
	m.StepsLeft = b - 1
	au = Fn4037(m, l2, b7)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < av {
		goto aH
	}
	aw = av
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw + 1
	*(*int64)(unsafe.Add(a, uint32(au+aw<<3))) = base.I64_extend_i32_u(K) | 4785070309113856
	goto g
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at + 1
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(cU+at<<3))) = base.I64_extend_i32_u(K) | 4785070309113856
	goto g
aH:
	b8 = av << 3
	if b8 != 0 {
		goto aJ
	}
aK:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = cW
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, au, cV, b8)
	goto aK
N:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ay + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	di = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(cZ+ay<<3))) = di
	goto Q
O:
	ce = aA << 3
	if ce != 0 {
		goto aL
	}
aM:
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aB = c1
	goto P
aL:
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, az, c0, ce)
	goto aM
}
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, h, B, C, x, l, D, E, n, q, r, s, F, G, t int32
	var i, H, u, v, I, y, J, K, L, N, g, z, f, w, o, e int32
	var p, k, j, c int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay int64
	d = 0
	A = m.G0
	h = A - 16
	m.G0 = h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if B&1 != 0 {
		c = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if C == 0 {
		goto g
	}
h:
	c = 1
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto i
	}
	g = x
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch z - 3 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto e
	default:
		c = d
		goto b
	case 7:
		goto m
	case 8:
		goto n
	}
c:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(j)
	goto h
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	if au != 201863462912 {
		c = d
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if av != 274877907002 {
		c = d
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if aw != 403726925915 {
		c = d
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if ax != 412316860512 {
		c = d
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if ay != 4785070309113979 {
		c = d
		goto b
	}
	j = 343
	goto c
a:
	if z != 5 {
		c = d
		goto b
	}
	goto e
o:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if ak != 133143986190 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if al != 682899800097 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if am != 24734716657825 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if an != 35180077127297 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if ao != 35351875821579 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if ap != 35381940592682 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(e)+56))
	if aq != 35588099022896 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(e)+64))
	if ar != 52772263174240 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(e)+72))
	if as != 280366875160577 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if at != 4785070309179136 {
		goto a
	}
	j = 339
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int64)(unsafe.Add(a, uint32(p)))
	if ag != 244813135920 {
		c = d
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ah != 386547056705 {
		c = d
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ai != 408021893215 {
		c = d
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(p)+24))
	if aj != 523986010209 {
		c = d
		goto b
	}
	j = 375
	goto c
p:
	ad = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if ad != 51539607563 {
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae != 35351875813390 {
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(o)+24))
	if af != 4785070309122090 {
		goto d
	}
	j = 302
	goto c
q:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(D) <= 11 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	r = (0-q)&7 + q
	s = r + 12
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(F) < uint32(s))|base.B2i32(uint32(s) < uint32(q)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	if r != 0 {
		i = r
		goto s
	}
f:
	m.StepsLeft = b - 1
	G = Fn2611(m, l, 12)
	a = m.M
	b = m.StepsLeft
	t = G
t:
	if t == 0 {
		goto u
	}
	i = t
s:
	H = *(*int32)(unsafe.Add(a, uint32(h+12)))
	u = *(*int32)(unsafe.Add(a, uint32(h+8)))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v < u {
		goto v
	}
	y = 0
w:
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if J == 0 {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn4079(m, K, i, 0, L)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = N
	goto j
u:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	E = Fn2612(m, l, 12)
	a = m.M
	b = m.StepsLeft
	t = E
	goto t
v:
	m.StepsLeft = b - 1
	I = Fn4037(m, H, u)
	a = m.M
	b = m.StepsLeft
	y = I
	goto w
n:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	if ac == 34359738368 {
		goto o
	}
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int64)(unsafe.Add(a, uint32(o)))
	if ab == 38654705664 {
		goto p
	}
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int64)(unsafe.Add(a, uint32(w)))
	if Y != 42949672970 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if Z != 55834574861 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if aa != 35360465756200 {
		goto a
	}
	j = 366
	goto c
m:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	if O != 55834574857 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if P != 137438953504 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if Q != 687194767520 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if R != 24739011630720 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if S != 35227321769984 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(f)+40))
	if T != 35360465756200 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if U != 35386235559983 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(f)+56))
	if V != 35592393990239 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)+64))
	if W != 52776558145536 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(f)+72))
	if X != 280371170180863 {
		goto a
	}
	j = 371
	goto c
}
func Fn4264(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, h, i, d, b, V, x, W, X, G, H, I, J, Y, Z, K int32
	var y, j, L, k, N, l, n, o, c, g, aa, ab, z, ac, ad, O int32
	var A, p, P, q, Q, r, s, B, e, t, ae, af, C, ag, ah, R int32
	var D, u, S, v, T, E, F, ai, w, aj, ak, f int32
	U = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = h - 48
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d < b {
		goto f
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	f = i
a:
	return f
g:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	return g
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	x = base.B2i32(uint32(V) <= uint32(U))
	if x == 0 {
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	K = 0
	y = 1
	j = d + y
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(L+d<<(uint(y)%32)))))
	if base.B2i32((Y|base.B2i32(Z&144 != K))&y == K)|base.B2i32(b <= j)|base.B2i32(k&64512 != 55296) != 0 {
		l = k
		n = j
		goto c
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L+j<<1))))
	if N&64512 != 56320 {
		l = k
		n = j
		goto c
	}
	l = k<<10 + N - 56613888
	n = d + 2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	o = l
	c = n
i:
	if o&-8 != 48 {
		w = i
		goto b
	}
	g = i<<3 + o - 48
	if b <= c {
		goto g
	}
	if x == 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	O = 0
	A = 1
	p = c + A
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(P+c<<(uint(A)%32)))))
	if base.B2i32((ac|base.B2i32(ad&144 != O))&A == O)|base.B2i32(b <= p)|base.B2i32(q&64512 != 55296) != 0 {
		r = q
		s = p
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P+p<<1))))
	if Q&64512 != 56320 {
		r = q
		s = p
		goto d
	}
	r = q<<10 + Q - 56613888
	s = c + 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	B = r
	e = s
k:
	if base.B2i32(B&-8 != 48)|base.B2i32(31 < uint32(g)) != 0 {
		w = g
		goto b
	}
	t = g<<3 + B - 48
	if e < b {
		goto l
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	w = t
b:
	f = w
	goto a
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if W != 0 {
		goto m
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(G)
	H = -1
	if 65535 < uint32(h) {
		goto n
	}
	I = H
o:
	if h == 2097152 {
		goto p
	}
	J = I
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J + d
	f = i
	goto a
m:
	o = h
	c = d
	goto i
n:
	I = -2
	goto o
p:
	J = H
	goto q
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aa == 0 {
		ab = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ab)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		z = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - z
		f = g
		goto a
	}
	B = o
	e = c
	goto k
l:
	if x == 0 {
		goto r
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	R = 0
	D = 1
	u = e + D
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(S+e<<(uint(D)%32)))))
	if base.B2i32((ag|base.B2i32(ah&144 != R))&D == R)|base.B2i32(b <= u)|base.B2i32(v&64512 != 55296) != 0 {
		E = u
		F = v
		goto e
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S+u<<1))))
	if T&64512 != 56320 {
		E = u
		F = v
		goto e
	}
	E = e + 2
	F = v<<10 + T - 56613888
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E
	f = t
	goto a
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ae != 0 {
		w = t
		goto b
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e - C
	f = t
	goto a
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ak, e, al, am, g, n, an, Q, R, S, T, ao, ap, s, t int32
	var aq, U, ar, as, at, V, W, X, Y, x, y, au, av, h, z, A int32
	var aw, ax, i, ay, az, Z, aA, B, o, u, aB, C, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, c, aa, j, aL, aM, ab, D, E, ac, aN, aO int32
	var aP, aQ, aR, aS, ad, aT, aU, d, ae, aV, aW, aX, aY, aZ, F, af int32
	var a0, a1, a2, G, a3, a4, ag, a5, a6, f, H, a7, a8, I, a9, ah int32
	var ai, ba, p, bb, k, q, v, bc, J, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, K, bn, r, bo, bp, bq, w, br int32
	var L, N, aj, l, O int64
	_, _ = aU, a3
	P = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(al) < uint32(am) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616381
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	I = a8 - 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if uint32(I) < uint32(ai) {
		goto l
	}
	bq = m.G0
	w = bq - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	m.StepsLeft = b - 1
	br = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = br
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a6 = m.G0
	f = a6 - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	H = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, H, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	a7 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn973(m, a7, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = H
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620069
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612643
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if L&-4294967296 != -498216206336 {
		goto q
	}
	g = base.I32_wrap_i64(L)
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an&200 != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = 48
	if Q&R == R {
		goto o
	}
	S = 1023
	T = int32(uint32(Q)>>11) & S
	if T == S {
		goto r
	}
	y = T
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y != au {
		goto k
	}
	if y == 0 {
		goto f
	}
	av = m.G1
	h = 1
	z = P
	A = P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ax) <= uint32(aw) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	i = h - 1
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Z = int32(uint32(az)>>6) & 31
	if uint32(i) < uint32(Z) {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = aA - Z<<3 + A
v:
	aj = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(aj) < 18446743571198377984 {
		goto c
	}
	o = base.I32_wrap_i64(aj)
	u = o & -1048576
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if aC == 0 {
		goto c
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(aD)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aE == 1 {
		goto w
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, o, aK)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(B))) = N
	if uint64(N) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if c == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aa != g {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(i) < uint32(j) {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ab = aM + j
	if uint32(ab) < uint32(i) {
		goto e
	}
	D = ab
z:
	if uint32(i) < uint32(j) {
		goto A
	}
	E = j
B:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = E
	if uint32(h) < uint32(D) {
		goto C
	}
	ac = h
D:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ac - E
a:
	ag = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(a5) {
		h = h + ag
		z = z + ag
		A = A + 8
		goto t
	}
	goto f
r:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ap+5))))
	t = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if t == 0 {
		x = s
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = aq&15 - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar&8 != 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(t+U<<2)+44))
	V = at
F:
	W = int32(uint32(V) >> 8)
	if W == 16777215 {
		x = s
		goto g
	}
	X = W + 1
	if uint32(s) < uint32(X) {
		goto G
	}
	Y = s
H:
	x = Y
g:
	y = x
	goto s
E:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(t+U<<1)+36)))
	V = as
	goto F
G:
	Y = X
	goto H
u:
	B = g + 16 + z<<3
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if aG != aH {
		goto c
	}
	goto x
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aN != 1 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aO != 0 {
		goto a
	}
	if aa != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aQ) < uint32(aR) {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aS == 0 {
		goto K
	}
L:
	d = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+968))
	if aW == 3 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if aX != 99 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = aZ - 1
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(af) <= uint32(F) {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 - -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	G = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	a3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(G)+1260)), base.Ui32(int32(1))))
	a4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+1276)), uint32(a4))
	m.StepsLeft = b - 1
	Fn7353(m, G)
	a = m.M
	b = m.StepsLeft
h:
	goto a
y:
	if uint32(h) < uint32(j) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	D = aL + j
	goto z
A:
	E = i
	goto B
C:
	ac = D
	goto D
I:
	m.StepsLeft = b - 1
	aP = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto m
	}
	goto J
K:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(ad)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aT)+2284)), base.Ui32(ad)))
	goto L
M:
	m.StepsLeft = b - 1
	Fn10874(m, F, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = ba + I<<3
	bb = m.G0
	k = bb - 16
	m.G0 = k
	l = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(l) < 18446743571198377984 {
		goto d
	}
	q = base.I32_wrap_i64(l)
	v = q & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if bc != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if bd == 0 {
		goto d
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(be)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bf == 1 {
		goto N
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bk, q, bm)
	a = m.M
	b = m.StepsLeft
d:
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = O
	if uint64(O) < 18446743571198377984 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if K == 0 {
		goto i
	}
	if 18446743571198377984 <= uint64(l) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	m.StepsLeft = b - 1
	Fn1422(m, K, K, k+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 16
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
N:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi+172)))
	if bh != bj {
		goto d
	}
	goto O
i:
	if uint64(l) < 18446743571198377984 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if bo != 1 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if p == bp {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1413(m, r, k+12)
	a = m.M
	b = m.StepsLeft
	goto b
P:
	bn = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)&-1048576)))
	if bn != 0 {
		goto b
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	goto b
}
func Fn4482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, h, am, an, L, x, ao, N, O, d, P, e, ap, aq, Q, ar int32
	var as, q, at, r, au, av, aw, ax, y, ay, R, az, f, aA, S, T int32
	var aB, z, U, aC, l, s, aD, A, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, V, aN, W, X, aO, aP, Y, B, t, c, aQ, g, C, Z, D int32
	var i, aa, aR, aS, ab, E, F, G, ac, aT, aU, aV, aW, aX, ad, aY int32
	var aZ, a0, ae, a1, a2, a3, af, u, a4, H, a5, ag, ah, a6, n, a7 int32
	var j, o, v, a8, I, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, J int32
	var bj, p, bk, bl, bm, w, bn int32
	var ai, aj, ak, k, K int64
	_ = aY
	al = m.G0
	h = al - 16
	m.G0 = h
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(am) < uint32(an) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G0
	w = bm - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	m.StepsLeft = b - 1
	bn = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = bn
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616631
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	m.StepsLeft = b - 1
	Fn4698(m, h, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn4943(m, l2, h, 0)
	a = m.M
	b = m.StepsLeft
	if ai&-4294967296 != -541165879296 {
		goto n
	}
	x = base.I32_wrap_i64(ai)
	ao = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if x != int32(uint32(ao)>>7) {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = x - N
	if uint32(O) <= uint32(x) {
		goto o
	}
	d = 0
p:
	P = L + N<<3 + 24
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	if e != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	a3 = Fn1191(m, l1, d, P, 0)
	a = m.M
	b = m.StepsLeft
	af = a3
r:
	u = af
s:
	if u != 0 {
		goto t
	}
u:
	m.G0 = h + 16
	m.StepsLeft = b
	return base.B2i32(u != 0)
o:
	d = O
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap-8)))
	if aq != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if ar&64 == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	q = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = *(*int32)(unsafe.Add(a, uint32(q)+72))
	r = *(*int32)(unsafe.Add(a, uint32(at+56)))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if au != e {
		goto v
	}
	y = q + 1140
h:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ay != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, e)
	a = m.M
	b = m.StepsLeft
d:
	R = 0
	m.StepsLeft = b - 1
	az = Fn6989(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	if az == R {
		af = R
		goto r
	}
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = aA - 16
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(d) < uint32(T) {
		goto w
	}
	W = S
x:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	X = d << 3
	if X != 0 {
		goto y
	}
z:
	if d == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if aP != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = Y
	t = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(ak) < 18446743571198377984 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)&-1048576)))
	if c == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y-16)))
	g = int32(uint32(aQ)>>21) + t
	C = d - t
	Z = *(*int32)(unsafe.Add(a, uint32(c)+188))
	D = f | 1
	if Z != D {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(g) < uint32(i) {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ab = aS + i
	if uint32(ab) < uint32(g) {
		goto f
	}
	E = g + C
	F = ab
C:
	if uint32(g) < uint32(i) {
		goto D
	}
	G = i
E:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = G
	if uint32(E) < uint32(F) {
		goto F
	}
	ac = E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ac - G
e:
	aY = 25415376
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ae = a0 - 16
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[53]))
	u = a2
	goto s
H:
	y = q + 1148
	goto h
v:
	av = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if av != 0 {
		goto I
	}
J:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if e != ax {
		goto d
	}
	y = q + 1156
	goto h
I:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if e == aw {
		goto H
	}
	goto J
w:
	aB = m.G1
	z = d << 3
	U = T - d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int64)(unsafe.Add(a, uint32(aC+z)))
	if uint64(aj) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(aj)
	s = l & -1048576
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if aD != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aE == 0 {
		goto b
	}
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aF)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aG == 1 {
		goto L
	}
M:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, aK, l, aM)
	a = m.M
	b = m.StepsLeft
b:
	V = U - 1
	if V != 0 {
		z = z + 8
		U = V
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = aN - 16
	goto x
L:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	if aI != aJ {
		goto b
	}
	goto M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aO, P, X)
	goto z
i:
	ad = t + 1
	if d != ad {
		B = B + 8
		t = ad
		goto A
	}
	goto e
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aT != 1 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if aU != 0 {
		goto g
	}
	if Z != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = D
	aW = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aW) < uint32(aX) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
g:
	goto e
B:
	aa = g + C
	if uint32(aa) < uint32(i) {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+196))
	E = aa
	F = aR + i
	goto C
D:
	G = g
	goto E
F:
	ac = F
	goto G
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	aV = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto P
	}
	goto O
t:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(u) | -498216206336
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	H = a4 - 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if uint32(ah) <= uint32(H) {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = a6 + H<<3
	a7 = m.G0
	j = a7 - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(k) < 18446743571198377984 {
		goto c
	}
	o = base.I32_wrap_i64(k)
	v = o & -1048576
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a8 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if a9 == 0 {
		goto c
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(ba)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bb == 1 {
		goto Q
	}
R:
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bg, o, bi)
	a = m.M
	b = m.StepsLeft
c:
	K = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(n))) = K
	if uint64(K) < 18446743571198377984 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if J == 0 {
		goto j
	}
	if 18446743571198377984 <= uint64(k) {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	m.StepsLeft = b - 1
	Fn1422(m, J, J, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	goto u
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be+172)))
	if bd != bf {
		goto c
	}
	goto R
j:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bk != 1 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if n == bl {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1413(m, p, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	bj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bj != 0 {
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	goto a
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, d, c, aK, l int32
	var aL, n, E, o, aM, p, F, g, aN, e, G, H, I, J, K, h int32
	var L, N, q, r, aO, i, j, O, aP, P, s, Q, R, aQ, S, aR int32
	var T, f, U, aS, V, W, aT, aU, aV, X, aW, aX, aY, Y, aZ, a0 int32
	var t, a1, a2, a3, Z, a4, a5, a6, a7, a8, aa, u, ab, ac, a9, v int32
	var ad, ba, bb, bc, ae, bd, be, bf, af, bg, bh, w, bi, bj, bk, ag int32
	var bl, bm, bn, bo, bp, ah, x, ai, bq, br, bs, aj, bt, bu, bv, ak int32
	var y, bw, bx, al, by, am, an, bz, bA, bB, ao, bC, bD, bE, ap, bF int32
	var bG, z, bH, bI, bJ, aq, bK, bL, bM, bN, bO, bP, bQ, bR, ar, bS int32
	var bT, bU, A, B, bV, bW, bX, as, bY, at, au, bZ, b0, b1, av, b2 int32
	var b3, b4, aw, b5, b6, C, b7, b8, b9, ax, ca, cb, cc, cd, ce, ay int32
	var k, cf int32
	var cg, ch int64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if az != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	if aH&128 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+84))
	m.StepsLeft = b - 1
	d = Fn7024(m, aJ+2448, D, l2)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto h
	}
	g = 0
	if aI&1 == g {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8612110
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, l5, bP, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	if l1 != l2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4758(m, l0, l2, l4, l5, l6, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620486
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = l0 + 16
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	y = int32(uint32(l4) >> 8)
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	al = int32(uint32(bx)>>6) & 31
	if uint32(y) < uint32(al) {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = by + (y-al)<<3
m:
	ch = *(*int64)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if an == bz {
		goto n
	}
	ao = an
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bD = 71
	*(*uint8)(unsafe.Add(a, uint32(ao+bC))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	z = ap
p:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bH == z {
		goto q
	}
	aq = z
r:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+bK))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bM + 1
s:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bO + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, cg, 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, ch, 15)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+6)))
	if aD&2 == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+840))
	if aF == 0 {
		goto c
	}
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+1100))
	if aK < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 0
	l = c + 1104
	aL = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if l == aL {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	o = c + 1128
	aM = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if o == aM {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	n = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = n + 3936
	E = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = p + 3816
	F = *(*int32)(unsafe.Add(a, uint32(p)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+3820)) = o
	goto w
d:
	if U == 0 {
		goto a
	}
	if l1 == l2 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, l5, aS, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	V = l0 + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == aT {
		goto y
	}
	X = W
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = 101
	*(*uint8)(unsafe.Add(a, uint32(X+aW))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	t = Y
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a1 == t {
		goto B
	}
	Z = t
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a6 + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a8 + aa
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u + aa
	m.StepsLeft = b - 1
	Fn4706(m, l0, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 5)
	a = m.M
	b = m.StepsLeft
	ab = u
E:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = l0 + 16
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad == ba {
		goto F
	}
	ae = ad
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = 28
	*(*uint8)(unsafe.Add(a, uint32(ae+bd))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = bf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af
	w = af
H:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bi == w {
		goto I
	}
	ag = w
J:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+bl))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bn + 1
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bp + ah
	m.StepsLeft = b - 1
	Fn4706(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(d), ah)
	a = m.M
	b = m.StepsLeft
	x = 0
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(ac), x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(uint32(l4)>>12)), x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(2)<<(uint(int32(uint32(l4)>>7)&30)%32)), x)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == bq {
		goto L
	}
	aj = ai
M:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(aj+bt))) = uint8(base.B2i32(a9 == 0))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + 1
N:
	m.StepsLeft = b
	return
i:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aN == -1 {
		f = g
		goto b
	}
	e = int32(uint32(l4) >> 12)
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(G) {
		goto O
	}
	h = e + 1
	L = h << 2
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	r = Fn1064(m, N, L)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aO
	j = r
Q:
	if i == h {
		goto e
	}
	O = (h - i) << 2
	if O == 0 {
		goto e
	}
	base.MemoryFill(m, j+i<<2, int32(0), O)
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(j+e<<2)))
	P = aP
	s = int32(uint32(l4)>>7) & 30
	Q = j
R:
	R = e << 2
	*(*int32)(unsafe.Add(a, uint32(Q+R))) = P & int32(int64(int32(3)<<(uint(s)%32))^int64(int32(-1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aQ + R
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(aR) | int64(T<<(uint(s)%32)))
	U = T
	goto d
b:
	U = f
	goto d
S:
	f = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
O:
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	K = int32(uint32(l4)>>7) & 30
	switch int32(uint32(J)>>(uint(K)%32))&3 - H {
	case 0:
		f = H
		goto b
	case 1:
		goto S
	case 2:
		goto T
	default:
		P = J
		s = K
		Q = I
		goto R
	}
P:
	m.StepsLeft = b - 1
	q = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		i = G
		j = q
		goto Q
	}
	f = g
	goto b
x:
	m.StepsLeft = b - 1
	Fn11169(m, l0, l5, l1, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	ab = l5
	goto E
U:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = a0
	goto A
y:
	m.StepsLeft = b - 1
	aU = Fn1773(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = aV
	goto z
V:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a7)
	goto D
B:
	m.StepsLeft = b - 1
	a2 = Fn1773(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = a3
	goto C
W:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = bh
	goto H
F:
	m.StepsLeft = b - 1
	bb = Fn1773(m, v, 1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = bc
	goto G
X:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bo)
	goto K
I:
	m.StepsLeft = b - 1
	bj = Fn1773(m, v, 1)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = bk
	goto J
Y:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bv)
	goto N
L:
	m.StepsLeft = b - 1
	br = Fn1773(m, v, 1)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = bs
	goto M
l:
	am = l2 + y<<3 + 16
	goto m
Z:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = bG
	goto p
n:
	m.StepsLeft = b - 1
	bA = Fn11088(m, ak, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto Z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = bB
	goto o
aa:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bN)
	goto s
q:
	m.StepsLeft = b - 1
	bI = Fn11088(m, ak, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = bJ
	goto r
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ar = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if ar == l2 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if bT&64 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bU = Fn11177(m, l0, l5, 0, 103)
	a = m.M
	b = m.StepsLeft
	A = ar
	B = bU
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, B, bV, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	as = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	m.StepsLeft = b - 1
	bY = Fn11177(m, l0, B, 0, 103)
	a = m.M
	b = m.StepsLeft
	if as != l2 {
		A = as
		B = bY
		goto ab
	}
f:
	at = l0 + 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == bZ {
		goto ac
	}
	av = au
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = 101
	*(*uint8)(unsafe.Add(a, uint32(av+b2))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	C = aw
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b7 == C {
		goto af
	}
	ax = C
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+ca))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cc + 1
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ce + ay
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k + ay
	m.StepsLeft = b - 1
	Fn4706(m, l0, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 5)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, k, cf, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4758(m, l0, l2, l4, k, l6, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
ai:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = b6
	goto ae
ac:
	m.StepsLeft = b - 1
	b0 = Fn1773(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = b1
	goto ad
aj:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cd)
	goto ah
af:
	m.StepsLeft = b - 1
	b8 = Fn1773(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = b9
	goto ag
}
func Fn5128(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var v, V, i, o, l, W, z, A, p, w, X, B, C, Y, D, q int32
	var x, Z, E, F, G, g, c, aa, ab, ac, ad, ae, H, s, I, d int32
	var b, J, af, ag, ah, K, ai, aj, ak, L, N, O, al, P, t, Q int32
	var h, am, R, an int32
	var r, u, f, j, y, S, n, k, ao, T, U int64
	_, _ = af, aj
	v = 0
	V = m.G0
	i = V - 16
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = int64(uint64(r) >> 32)
	o = base.I32_wrap_i64(u)
	l = base.I32_wrap_i64(r)
	if u != 2 {
		goto e
	}
	if uint64(r) < 8589934592 {
		goto c
	}
	p = 2
f:
	w = v
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
	if 26 <= uint32((X-97)&255) {
		goto c
	}
	B = w + 1
	if B != p {
		w = B
		goto g
	}
	if p != 0 {
		goto h
	}
i:
	C = p + base.B2i32(u != 2)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o - C
	G = C
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + G
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = int64(uint64(f) >> 32)
	g = base.I32_wrap_i64(j)
	c = base.I32_wrap_i64(f)
	if f&-4294967296 != 17179869184 {
		goto k
	}
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 25 < uint32((ab-65)&255) {
		d = c
		b = g
		n = f
		k = j
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 25 < uint32((ac-97)&255) {
		d = c
		b = g
		n = f
		k = j
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 25 < uint32((ad-97)&255) {
		d = c
		b = g
		n = f
		k = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 25 < uint32((ae-97)&255) {
		d = c
		b = g
		n = f
		k = j
		goto b
	}
	H = 4
	if uint32(H) <= uint32(g) {
		goto m
	}
	s = g
n:
	if s != 0 {
		goto o
	}
p:
	I = s + base.B2i32(j != 4)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g - I
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + I
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = int64(uint64(y) >> 32)
	d = base.I32_wrap_i64(y)
	b = base.I32_wrap_i64(S)
	n = y
	k = S
b:
	if k != 2 {
		goto q
	}
r:
	af = base.B2i32(uint32(b) < 2)
	if uint32(b) < 2 {
		h = b
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 25 < uint32((ag-65)&255) {
		h = b
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 26 <= uint32((ah-65)&255) {
		h = b
		goto a
	}
	if uint32(b) < 2 {
		goto s
	}
	K = 2
t:
	t = K
	Q = 2
u:
	if t != 0 {
		goto v
	}
w:
	h = b - t - base.B2i32(Q != b)
a:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(am)
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(R)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(R)
	m.StepsLeft = e
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.StepsLeft = e
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.StepsLeft = e
	return
x:
	if u != 3 {
		goto y
	}
z:
	D = 3
	if uint32(D) <= uint32(o) {
		goto A
	}
	q = o
B:
	x = v
C:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	if uint32((Z-97)&255) < 26 {
		goto D
	}
	goto c
e:
	if uint64(r) < 12884901888 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if W != 45 {
		goto x
	}
	z = 2
	if uint32(z) <= uint32(o) {
		goto E
	}
	A = o
F:
	p = A
	goto f
E:
	A = z
	goto F
h:
	base.MemoryCopy(m, i, l, p)
	goto i
y:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if Y != 45 {
		goto d
	}
	goto z
A:
	q = D
	goto B
G:
	if q != 0 {
		goto H
	}
I:
	F = q + base.B2i32(17179869183 < uint64(r))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o - F
	G = F
	goto j
D:
	E = x + 1
	if E != q {
		x = E
		goto C
	}
	goto G
H:
	base.MemoryCopy(m, i, l, q)
	goto I
k:
	if uint64(f) < 21474836480 {
		d = c
		b = g
		n = f
		k = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa != 45 {
		d = c
		b = g
		n = f
		k = j
		goto b
	}
	goto l
m:
	s = H
	goto n
o:
	base.MemoryCopy(m, i|3, c, s)
	goto p
J:
	if k != 3 {
		goto K
	}
L:
	aj = base.B2i32(uint32(b) < 3)
	if uint32(b) < 3 {
		h = b
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	L = 48
	N = 255
	O = 9
	if base.B2i32(uint32(O) < uint32((ak-L)&N))|base.B2i32(uint32(O) < uint32((J-L)&N)) != 0 {
		h = b
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((al-48)&255) {
		h = b
		goto a
	}
	if uint32(b) < 3 {
		goto M
	}
	P = 3
N:
	t = P
	Q = 3
	goto u
q:
	if uint64(n) < 12884901888 {
		h = b
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if J != 45 {
		goto J
	}
	goto r
s:
	K = b
	goto t
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ai != 45 {
		h = b
		goto a
	}
	goto L
M:
	P = b
	goto N
v:
	base.MemoryCopy(m, i|7, d, t)
	goto w
}
func Fn5172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, G, an, g, ao, h, r, H, p, s, ap, u, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, d, I, t, aA, aB, J, v, K, L int32
	var N, aC, aD, aE, aF, aG, aH, O, aI, aJ, i, P, aK, aL, aM, aN int32
	var aO, w, Q, aP, aQ, aR, x, aS, aT, j, aU, aV, aW, k, y, aX int32
	var R, S, aY, z, aZ, a0, a1, a2, e, a3, T, a4, a5, a6, U, a7 int32
	var a8, a9, ba, A, V, l, W, n, bb, bc, q, f, X, o, Y, bd int32
	var be, Z, B, C, D, aa, bf, bg, bh, bi, bj, ab, bk, E, bl, bm int32
	var bn, bo, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, F, bp, al int64
	_, _, _ = aJ, aS, aZ
	am = m.G0
	c = am - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = m.G0
	g = an - 16
	m.G0 = g
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	af = *(*int64)(unsafe.Add(a, uint32(G+24)))
	if af&-4294967296 == -523986010112 {
		goto j
	}
	j = base.I32_wrap_i64(af)
a:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	m.G0 = g + 16
	R = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	if j == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aY
	if l4 != 0 {
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	al = bp
m:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	m.StepsLeft = b - 1
	ab = Fn1391(m, l0, l2, c+24, l5)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(ab) | -498216206336
	m.StepsLeft = b - 1
	bk = Fn1173(m, l0, c+44, c+8)
	a = m.M
	b = m.StepsLeft
	E = bk
f:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ac = bo
	ad = E
	ae = bn
o:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	m.G0 = c + 48
	m.StepsLeft = b
	return ad
p:
	aW = m.G0
	k = aW - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8579281
	y = k + 32
	m.StepsLeft = b - 1
	Fn3720(m, y, 8452071, k+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	aX = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn973(m, aX, 8631474, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = y
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	h = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = r + 24
	ag = *(*int64)(unsafe.Add(a, uint32(H)))
	if uint64(ag) < 18446743571198377984 {
		goto c
	}
	p = base.I32_wrap_i64(ag)
	s = p & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aq == 0 {
		goto c
	}
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(ar)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if as == 1 {
		goto r
	}
s:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, ax, p, az)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(h) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if d == 0 {
		j = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if I != r {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(t) {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = aB + t
	if J == 0 {
		goto d
	}
	v = J
u:
	K = base.B2i32(t != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = K
	L = 2
	if uint32(v) <= uint32(L) {
		goto v
	}
	N = v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = N - K
	j = h
	goto a
q:
	j = 0
	goto a
r:
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+68))
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if au != aw {
		goto c
	}
	goto s
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aC != 1 {
		j = h
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if aD != 0 {
		j = h
		goto a
	}
	if I != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aF) < uint32(aG) {
		j = h
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if aH == 0 {
		goto z
	}
A:
	i = *(*int32)(unsafe.Add(a, uint32(d)+256))
	P = *(*int32)(unsafe.Add(a, uint32(i)+144))
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+968))
	if aL == 3 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if aM != 99 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = aO - 1
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(Q) <= uint32(w) {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+w<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ - -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	x = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	aS = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(x)+1260)), base.Ui32(int32(1))))
	aT = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+1276)), uint32(aT))
	m.StepsLeft = b - 1
	Fn7353(m, x)
	a = m.M
	b = m.StepsLeft
g:
	j = h
	goto a
t:
	if t != 2 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+196))
	v = aA + 2
	goto u
v:
	N = L
	goto w
x:
	m.StepsLeft = b - 1
	aE = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto p
	}
	goto y
z:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(O)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+252))
	aJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aI)+2284)), base.Ui32(O)))
	goto A
B:
	m.StepsLeft = b - 1
	Fn10874(m, w, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = S
	ad = 0
	ae = R
	goto o
l:
	z = 0
	aZ = 8637760
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	a2 = m.G0
	e = a2 - 32
	m.G0 = e
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a3
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	if T == z {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ba = Fn5881(m, l0, 25515592, a8, T, a9, 0)
	a = m.M
	b = m.StepsLeft
	A = ba
D:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	if A != 0 {
		goto h
	}
	n = 0
i:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	m.G0 = e + 32
	if n == 0 {
		E = z
		goto f
	}
	q = 4
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(n+48))) = F
	if uint64(F) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if f == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if X != n {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(q) < uint32(o) {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+196))
	Z = be + o
	if uint32(Z) < uint32(q) {
		goto e
	}
	B = 5
	C = Z
F:
	if uint32(q) < uint32(o) {
		goto G
	}
	D = o
H:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = D
	if uint32(B) < uint32(C) {
		goto I
	}
	aa = B
J:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aa - D
K:
	al = base.I64_extend_i32_u(n) | -498216206336
	goto m
h:
	V = 0
	m.StepsLeft = b - 1
	l = Fn3237(m, l0, 1, 0, e+20)
	a = m.M
	b = m.StepsLeft
	if l == V {
		n = V
		goto i
	}
	ah = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = ah | -541165879296
	if base.B2i32(ah&96 == 0) == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(659))
	m.StepsLeft = b - 1
	Fn1206(m, l, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l+32))) = 0
M:
	W = *(*int32)(unsafe.Add(a, uint32(a1+448)))
	if W != 0 {
		goto N
	}
O:
	n = l
	goto i
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+56)))
	U = *(*int32)(unsafe.Add(a, uint32(a6+908)))
	if U == 0 {
		m.StepsLeft = b - 1
		a7 = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		A = a7
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	goto h
L:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l+32))) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[7])))
	if aj == ai {
		goto P
	}
	ak = aj | -498216206336
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	m.StepsLeft = b - 1
	Fn1206(m, l, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto M
P:
	ak = -532575944704
	goto Q
N:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(W) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, l, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto O
R:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto K
e:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bf != 1 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if bg != 0 {
		goto b
	}
	if X != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bi) < uint32(bj) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	Y = 5
	if uint32(Y) < uint32(o) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+196))
	B = Y
	C = bd + o
	goto F
G:
	D = q
	goto H
I:
	aa = C
	goto J
S:
	m.StepsLeft = b - 1
	bh = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto R
	}
	goto T
n:
	E = 0
	goto f
}
func Fn5356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, i, N, O, bB, bC, ao, ap, aq, q, bD, P, r, bE, Q, ar int32
	var as, bF, at, au, bG, bH, bI, g, av, bJ, aw, s, ax, R, D, ay int32
	var bK, S, az, bL, T, aA, j, bM, bN, l, bO, U, aB, bP, t, bQ int32
	var aC, aD, bR, u, bS, V, v, bT, W, aE, aF, bU, aG, aH, bV, bW int32
	var bX, c, aI, bY, aJ, E, n, bZ, aK, aL, b0, aM, aN, b1, aO, aP int32
	var aQ, X, aR, e, aS, b2, b3, aT, b4, b5, aU, w, b6, aV, aW, b7 int32
	var x, b8, Y, y, b9, Z, aX, aY, ca, aZ, a0, cb, cc, cd, d, a1 int32
	var ce, a2, F, o, cf, a3, a4, cg, a5, a6, ch, a7, a8, a9, aa, ba int32
	var h, ab, k, ac, f, bb, ci, ad, z, cj, ae, A, ck, af, ag, G int32
	var H, I, bc, bd, ah, ai, aj, ak, be, bf, al, B, bg, bh, bi, bj int32
	var bk, am, bl, J, K, bm, an, bn, bo, bp, bq, br, bs, cl, p int32
	var bt, cm, bu, bv, cn, bw, C, co, cp, cq, bx, cr, cs, by, bz, ct int64
	var cu, bA int64
	_ = bP
	L = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == L {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(l) <= 2 {
		goto n
	}
	w = 0
	if 32769 <= uint32(l) {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1313)))
	if uint32(w) < uint32(b8) {
		goto p
	}
	m.StepsLeft = b - 1
	cd = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = cd
c:
	if d != 0 {
		goto q
	}
r:
	ba = 0
s:
	h = ba
d:
	if h == 0 {
		p = w
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(k) < uint32(f) {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bb) < uint32(k) {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bb) < 3 {
		goto v
	}
	ad = ci
w:
	if ad != 0 {
		goto x
	}
	z = 4
y:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(k) < 3 {
		goto z
	}
	ae = cj
A:
	if ae != 0 {
		goto B
	}
	A = 4
C:
	if f == 0 {
		B = w
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(f) < 3 {
		goto D
	}
	af = ck
E:
	if af != 0 {
		goto F
	}
	ag = 4
G:
	if f != 1 {
		goto H
	}
	be = w
	bf = L
I:
	al = bf << 2
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(al+A))))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(al+ag))))
	bA = ct - (cu + base.I64_extend_i32_u(be))
	*(*uint32)(unsafe.Add(a, uint32(z+al))) = uint32(bA)
	B = 0 - base.I32_wrap_i64(int64(uint64(bA)>>32))
j:
	if uint32(k) <= uint32(f) {
		goto k
	}
	bg = 1
	bh = f + bg
	if (k-f)&bg != 0 {
		goto J
	}
	bk = B
	am = f
K:
	if bh == k {
		goto k
	}
	bl = am << 2
	J = A + bl
	K = bl + z
	bm = k - am
	an = bk
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bn - an
	bo = 4
	bp = *(*int32)(unsafe.Add(a, uint32(J+bo)))
	bq = base.B2i32(uint32(bn) < uint32(an))
	*(*int32)(unsafe.Add(a, uint32(K+bo))) = bp - bq
	br = 8
	bs = bm - 2
	if bs != 0 {
		J = J + br
		K = K + br
		bm = bs
		an = base.B2i32(uint32(bp) < uint32(bq))
		goto L
	}
k:
	m.StepsLeft = b - 1
	cl = Fn5355(m, l0, h)
	a = m.M
	b = m.StepsLeft
	p = cl
a:
	m.StepsLeft = b
	return p
u:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8618838
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l3 == int32(uint32(bB&8)>>3) {
		p = i
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bC == 0 {
		p = i
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == ao {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	aw = 0
	m.StepsLeft = b - 1
	s = Fn5350(m, l0, aq, int32(uint32(bJ&8)>>3), aw)
	a = m.M
	b = m.StepsLeft
	if s == aw {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ax == D {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if j == 0 {
		p = ao
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	bN = bM ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(bN))
	m.StepsLeft = b
	return j
M:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1313)))
	if bD != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bI = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	g = bI
e:
	if g == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	av = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(av))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = av
	j = g
	goto b
P:
	P = q + 1424
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = Q + 24
	if !(uint32(ar) <= uint32(bE)) {
		m.StepsLeft = b - 1
		bH = Fn3395(m, l0, 1, 42, 16, P)
		a = m.M
		b = m.StepsLeft
		g = bH
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	as = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | as
	bF = *(*int32)(unsafe.Add(a, uint32(q)+1440))
	at = bF + as
	*(*int32)(unsafe.Add(a, uint32(q)+1440)) = at
	au = Q + 8
	if at != 200 {
		g = au
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+1432)) = bG
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = P
	g = au
	goto e
Q:
	j = 0
	goto b
N:
	j = 0
	goto b
O:
	if D == 0 {
		goto l
	}
	ay = D << 2
	if ay == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ax) < 3 {
		goto R
	}
	S = bK
S:
	if S != 0 {
		goto T
	}
	az = 4
U:
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(D) < 3 {
		goto V
	}
	T = bL
W:
	if T != 0 {
		goto X
	}
	aA = 4
Y:
	base.MemoryCopy(m, az, aA, ay)
l:
	j = s
	goto b
R:
	S = s + 8
	goto S
T:
	az = S
	goto U
V:
	T = R + 8
	goto W
X:
	aA = T
	goto Y
n:
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if l == 2 {
		goto Z
	}
	bu = bt
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(O) < 3 {
		goto ab
	}
	U = bO
ac:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	aB = 1
	if O != aB {
		goto ad
	}
	bw = bv
ae:
	C = bu - bw
	bP = base.B2i32(uint64(C) < 4294967296)
	if uint64(C) < 4294967296 {
		goto af
	}
	t = 2
ag:
	if 32769 <= uint32(t) {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1313)))
	if 0 < uint32(bS) {
		goto ai
	}
	m.StepsLeft = b - 1
	bX = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = bX
f:
	if c != 0 {
		goto aj
	}
ak:
	aR = 0
al:
	e = aR
g:
	if e == 0 {
		p = 0
		goto a
	}
	aS = e + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(b3) < 3 {
		goto am
	}
	aT = b2
an:
	*(*uint32)(unsafe.Add(a, uint32(aT))) = uint32(C)
	if uint64(C) < 4294967296 {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(b5) < 3 {
		goto ap
	}
	aU = b4
aq:
	co = int64(uint64(C) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(aU)+4)) = uint32(co)
	m.StepsLeft = b
	return e
Z:
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	bu = cm<<32 | bt
	goto aa
ab:
	U = N + 8
	goto ac
ad:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(U)+4)))
	bw = cn<<32 | bv
	goto ae
af:
	t = aB
	goto ag
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bQ + aC
	aD = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aD)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bR - aC
	e = aD
	goto g
ai:
	V = u + 1424
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = W + 24
	if !(uint32(aE) <= uint32(bT)) {
		m.StepsLeft = b - 1
		bW = Fn3395(m, l0, 1, 42, 16, V)
		a = m.M
		b = m.StepsLeft
		c = bW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aF
	bU = *(*int32)(unsafe.Add(a, uint32(u)+1440))
	aG = bU + aF
	*(*int32)(unsafe.Add(a, uint32(u)+1440)) = aG
	aH = W + 8
	if aG != 200 {
		c = aH
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(v)+156))
	*(*int32)(unsafe.Add(a, uint32(u)+1432)) = bV
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = V
	c = aH
	goto f
aj:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l3 != 0 {
		goto ar
	}
	aI = 0
as:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(aI))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	if uint32(t) < 3 {
		aR = c
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	E = (t<<2 + 7) & 524280
	if base.B2i32(aJ == 0)|base.B2i32(1024 < uint32(E)) != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = aK + E
	if uint32(bZ) < uint32(aL) {
		goto at
	}
	aO = aK
	aP = aL
au:
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	e = c
	goto g
ar:
	aI = 8
	goto as
h:
	m.StepsLeft = b - 1
	aQ = Fn3406(m, bY+996, E, base.B2i32(aJ != 0))
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(X))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	goto ak
at:
	m.StepsLeft = b - 1
	b0 = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if b0 != 99 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = aM + E
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(b1) < uint32(aN) {
		goto h
	}
	aO = aM
	aP = aN
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	e = c
	goto g
am:
	aT = aS
	goto an
ao:
	m.StepsLeft = b
	return e
ap:
	aU = aS
	goto aq
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b6 + aV
	aW = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aW)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b7 - aV
	h = aW
	goto d
p:
	Y = x + 1424
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = Z + 24
	if !(uint32(aX) <= uint32(b9)) {
		m.StepsLeft = b - 1
		cc = Fn3395(m, l0, 1, 42, 16, Y)
		a = m.M
		b = m.StepsLeft
		d = cc
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aY
	ca = *(*int32)(unsafe.Add(a, uint32(x)+1440))
	aZ = ca + aY
	*(*int32)(unsafe.Add(a, uint32(x)+1440)) = aZ
	a0 = Z + 8
	if aZ != 200 {
		d = a0
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(x)+1432)) = cb
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = Y
	d = a0
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l3 != 0 {
		goto aw
	}
	a1 = 0
ax:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a1))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if uint32(l) < 3 {
		ba = d
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	F = (l<<2 + 7) & 524280
	if base.B2i32(a2 == 0)|base.B2i32(1024 < uint32(F)) != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = a3 + F
	if uint32(cf) < uint32(a4) {
		goto ay
	}
	a7 = a3
	a8 = a4
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	h = d
	goto d
aw:
	a1 = 8
	goto ax
i:
	m.StepsLeft = b - 1
	a9 = Fn3406(m, ce+996, F, base.B2i32(a2 != 0))
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aa))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	goto r
ay:
	m.StepsLeft = b - 1
	cg = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if cg != 99 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = a5 + F
	ch = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(ch) < uint32(a6) {
		goto i
	}
	a7 = a5
	a8 = a6
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	h = d
	goto d
v:
	ad = h + 8
	goto w
x:
	z = ad
	goto y
z:
	ae = ab + 8
	goto A
B:
	A = ae
	goto C
D:
	af = ac + 8
	goto E
F:
	ag = af
	goto G
H:
	G = z
	H = ag
	I = A
	bc = w
	bd = L
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bx = cp - (cq + base.I64_extend_i32_u(bc))
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(bx)
	ah = 4
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(I+ah))))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(H+ah))))
	by = 32
	bz = cr - (cs + (0-int64(uint64(bx)>>(uint(by)%64)))&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(G+ah))) = uint32(bz)
	ai = 0 - base.I32_wrap_i64(int64(uint64(bz)>>(uint(by)%64)))
	aj = 8
	ak = bd + 2
	if f&-2 != ak {
		G = G + aj
		H = H + aj
		I = I + aj
		bc = ai
		bd = ak
		goto aB
	}
	if f&1 == 0 {
		B = ai
		goto j
	}
	be = ai
	bf = ak
	goto I
J:
	bi = f << 2
	bj = *(*int32)(unsafe.Add(a, uint32(bi+A)))
	*(*int32)(unsafe.Add(a, uint32(z+bi))) = bj - B
	bk = base.B2i32(uint32(bj) < uint32(B))
	am = bh
	goto K
}
func Fn5810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, e, X, aU, aV, Y, aW, aX, aY, f, c, r, aZ, D, a0, a1 int32
	var a2, a3, a4, a5, Z, aa, E, ab, s, ac, a6, t, a7, j, F, ad int32
	var ae, a8, g, af, l, n, ag, ah, ai, a9, ba, aj, G, bb, bc, bd int32
	var ak, al, am, an, be, ao, bf, bg, bh, y, bi, bj, bk, ap, aq, H int32
	var bl, I, bm, bn, d, ar, bo, J, u, bp, as, bq, br, bs, bt, bu int32
	var bv, K, bw, bx, by, at, bz, bA, bB, bC, bD, bE, bF, au, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, av, bP, L, aw, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, v, b3, q, h, z, b4, N, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, O, P, cf, w, cg, ch, A int32
	var ci, cj, ck, cl, Q, R, S, ax, cm, ay, az, cn, co, aA, aB, aC int32
	var aD, cp, B, cq, k, T, aE, aF, cr, i, aG, o, p, aH, aI, aJ int32
	var cs, ct, aK, U, cu, cv, cw, aL, aM, aN, aO, cx, aP, cy, cz, cA int32
	var C, cB, cC, cD, aQ, aR, aS, cE, cF, x, V, W int32
	aT = m.G0
	e = aT - 32
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+816))
	if Y != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10])))
	f = m.G0
	c = f + -64
	m.G0 = c
	r = X + 72
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(aZ+56)))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+816))
	if a0 == 0 {
		goto v
	}
	ax = 1
w:
	m.G0 = c - -64
	if ax == 0 {
		goto x
	}
	ay = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = az
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+56)))
	aA = *(*int32)(unsafe.Add(a, uint32(co)+816))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	if aA == 0 {
		goto y
	}
	aB = e + 28
z:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	aD = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	cp = 25515424
	B = e + 4
	cq = m.G0
	k = cq - 16
	m.G0 = k
	T = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aE == aD {
		goto A
	}
	i = aE
B:
	switch i {
	case 0, 9, 10, 11:
		goto C
	case 1:
		goto D
	case 2, 3, 4:
		o = 0
		p = i
		goto a
	case 5, 6, 7:
		goto E
	default:
	case 13, 14, 15:
		goto F
	case 17, 18, 19:
		goto G
	case 21, 22, 23:
		goto H
	case 25, 26, 27:
		aG = i
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	m.G0 = e + 32
	if x != 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return base.B2i32(x != 0)
y:
	x = 0
	V = az
	W = ay
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aW
	aB = e + 28
	goto z
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+656))
	if a1 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a2 = Fn6632(m, l0, r, 82, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+56)))
	Z = a5
M:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+660))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	E = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	if aa == 0 {
		goto N
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	a6 = 25515232
	t = f + -32
	a7 = m.G0
	j = a7 - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ad == ac {
		goto O
	}
	g = ad
P:
	switch g {
	case 0, 9, 10, 11:
		goto Q
	case 1:
		goto R
	case 2, 3, 4:
		l = 0
		n = g
		goto b
	case 5, 6, 7:
		goto S
	default:
	case 13, 14, 15:
		goto T
	case 17, 18, 19:
		goto U
	case 21, 22, 23:
		goto V
	case 25, 26, 27:
		af = g
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	ax = Q
	goto w
K:
	Z = D
	goto M
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -44
	Q = 0
	R = a3
	S = l0 + 12
	goto f
N:
	Q = 0
	R = ab
	S = E
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	if H == 0 {
		A = s
		goto g
	}
	I = f + -48
	bm = 25515264
	bn = m.G0
	d = bn - 48
	m.G0 = d
	ar = 1
	bo = *(*int32)(unsafe.Add(a, _consts[55]))
	if bo == 0 {
		L = ar
		goto l
	}
	J = d + 44
	u = bm
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bp
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	m.StepsLeft = b - 1
	bq = Fn1091(m, l0, d+12, J)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto Y
	}
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
aa:
	L = 0
l:
	m.G0 = d + 48
	if L == 0 {
		A = s
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aY+948)))
	if aw != 0 {
		goto ab
	}
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+56)))
	v = b2 + 816
	b3 = m.G0
	q = b3 - 16
	m.G0 = q
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		goto d
	}
	z = h & -1048576
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b4 != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)+32))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if b5 == 0 {
		goto d
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(b6)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if b7 == 1 {
		goto ad
	}
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cc, h, ce)
	a = m.M
	b = m.StepsLeft
d:
	O = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if O == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(O&-1048576)))
	if P == 0 {
		goto m
	}
	if h != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	m.StepsLeft = b - 1
	Fn1422(m, P, P+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = q + 16
	A = 1
g:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = A
	R = cl
	S = ck
	goto f
b:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[56]))
	if ah == ag {
		G = ag
		goto n
	}
	ai = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if a9 == ai {
		G = ai
		goto n
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ba&128 != 0 {
		goto ah
	}
	aj = 1
ai:
	G = aj
n:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(f+-36)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, a6, bb, bc, l, bd)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	if ak != 0 {
		goto aj
	}
	ap = am
	aq = al
	H = s
ak:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	m.G0 = j + 16
	goto W
S:
	l = 2
	n = g
	goto b
k:
	l = 16
	n = af
	goto b
O:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if 16 < uint32(ae) {
		af = 25
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[59]))))
	g = a8
	goto P
V:
	l = 12
	n = g
	goto b
U:
	l = 8
	n = g
	goto b
R:
	l = 7
	n = g
	goto b
T:
	l = 6
	n = g
	goto b
Q:
	l = 4
	n = g
	goto b
ah:
	aj = 2
	goto ai
aj:
	an = 1
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if be != 0 {
		y = an
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[56]))
	if ao == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if bf == 0 {
		goto o
	}
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if bg&16 == 0 {
		y = an
		goto h
	}
o:
	if F == 0 {
		goto al
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	y = bh & 1
h:
	m.StepsLeft = b - 1
	bi = Fn1633(m, l0, (n+G)&255, y, j+12, F)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = bk
	aq = bj
	H = bi
	goto ak
al:
	y = 0
	goto h
am:
	L = ar
	goto l
p:
	av = u + 20
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if bP != 0 {
		u = av
		goto X
	}
	goto am
an:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bI
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(au) | -498216206336
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(u+14))))
	m.StepsLeft = b - 1
	bK = Fn6838(m, l0, I, J, d+24, bJ&64511)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bK != 0 {
		goto p
	}
	goto aa
Y:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+45)))
	if bx == 0 {
		goto ao
	}
ap:
	if bv&-33554432 != -1610612736 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+184))
	if K != bD {
		goto q
	}
r:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	goto p
q:
	m.StepsLeft = b - 1
	au = Fn1092(m, l0, u, J)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto an
	}
	goto Z
ao:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[10])))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+1832))
	if K == bz {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+1900))
	if K == bA {
		goto r
	}
	goto ap
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bT | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(aw) | -489626271744
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU
	m.StepsLeft = b - 1
	bV = Fn6838(m, l0, I, f+-4, f+-24, 2)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bV == 0 {
		A = s
		goto g
	}
	goto ac
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+68))
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca+172)))
	if b9 != cb {
		goto d
	}
	goto ae
m:
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = v
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if cg != 1 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)+156))
	if v == ch {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1413(m, w+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	cf = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cf != 0 {
		goto c
	}
	goto ag
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = 0
	goto c
x:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	x = 0
	V = cm
	W = l0 + 12
	goto e
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	x = aS
	V = cF
	W = cE
	goto e
a:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[61]))
	if aI == aH {
		U = aH
		goto s
	}
	aJ = 0
	cs = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	if cs == aJ {
		U = aJ
		goto s
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ct&128 != 0 {
		goto as
	}
	aK = 1
at:
	U = aK
s:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cv = *(*int32)(unsafe.Add(a, uint32(aB)))
	cw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, cp, cu, cv, o, cw)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aN
	if aL != 0 {
		goto au
	}
	aQ = aN
	aR = aM
	aS = aC
av:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	m.G0 = k + 16
	goto ar
E:
	o = 2
	p = i
	goto a
j:
	o = 16
	p = aG
	goto a
A:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if 16 < uint32(aF) {
		aG = 25
		goto j
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[59]))))
	i = cr
	goto B
H:
	o = 12
	p = i
	goto a
G:
	o = 8
	p = i
	goto a
D:
	o = 7
	p = i
	goto a
F:
	o = 6
	p = i
	goto a
C:
	o = 4
	p = i
	goto a
as:
	aK = 2
	goto at
au:
	aO = 1
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if cx != 0 {
		C = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, _consts[61]))
	if aP == 0 {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if cy == 0 {
		goto t
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if cz&16 == 0 {
		C = aO
		goto i
	}
t:
	if T == 0 {
		goto aw
	}
	cA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = cA & 1
i:
	m.StepsLeft = b - 1
	cB = Fn1633(m, l0, (p+U)&255, C, k+12, T)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = cD
	aR = cC
	aS = cB
	goto av
aw:
	C = 0
	goto i
I:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(x) | -498216206336
	goto J
}
func Fn5929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, x, h, g, y, z, A, B, p, k, e, c, f, C, D int32
	var E, F, G, H, I, l, J, K, q, r, L, N, O, P, Q, R int32
	var i, as, S, n, T, U, V, W, X, Y, o, Z, aa, ab, ac, s int32
	var ad, ae, t, af, u, v, ag, at, ah, ai, aj, ak, au, av, aw, al int32
	var j, am, ax, an, ay, az, ao, aA, ap, w int32
	var aq int64
	ar = m.G0
	d = ar - 16
	m.G0 = d
	x = 2
	if 536870911 < uint32(l1) {
		w = x
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		w = x
		goto b
	}
	y = int32(1) << (uint(32-base.I32_wrap_i64(aq)&255) % 32)
	if h != 0 {
		goto d
	}
	z = 0
e:
	if l1 == 0 {
		goto c
	}
	A = l1 & 7
	B = l1 << 2
	p = g + B
	if uint32(l1) < 8 {
		goto f
	}
	k = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = g + k
	c = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	f = p + k
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	C = 4
	*(*int32)(unsafe.Add(a, uint32(e+C))) = c
	*(*int32)(unsafe.Add(a, uint32(f+C))) = c
	D = 8
	*(*int32)(unsafe.Add(a, uint32(e+D))) = c
	*(*int32)(unsafe.Add(a, uint32(f+D))) = c
	E = 12
	*(*int32)(unsafe.Add(a, uint32(e+E))) = c
	*(*int32)(unsafe.Add(a, uint32(f+E))) = c
	F = 16
	*(*int32)(unsafe.Add(a, uint32(e+F))) = c
	*(*int32)(unsafe.Add(a, uint32(f+F))) = c
	G = 20
	*(*int32)(unsafe.Add(a, uint32(e+G))) = c
	*(*int32)(unsafe.Add(a, uint32(f+G))) = c
	H = 24
	*(*int32)(unsafe.Add(a, uint32(e+H))) = c
	*(*int32)(unsafe.Add(a, uint32(f+H))) = c
	I = 28
	*(*int32)(unsafe.Add(a, uint32(e+I))) = c
	*(*int32)(unsafe.Add(a, uint32(f+I))) = c
	l = k + 32
	if B&2147483616 != l {
		k = l
		goto g
	}
	if A == 0 {
		goto c
	}
	J = p + l
	K = g + l
h:
	q = K
	r = J
	L = A
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	P = L - 1
	if P != 0 {
		q = q + O
		r = r + O
		L = P
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto j
	}
	Q = base.I32_clz(l1 - 1)
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(Q) | aq&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + z<<2
	if h != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	w = 1
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
d:
	z = y
	goto e
f:
	J = p
	K = g
	goto h
j:
	Q = 32
	goto k
l:
	R = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = d + 8
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(S) < 2 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = 32 - T
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = S & -2
	X = int32(uint32(W) >> (uint(T) % 32))
	Y = 2
	o = V + X<<(uint(Y)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(Z) < uint32(Y) {
		goto o
	}
	ab = -1
	ac = o
	s = 1
	ad = X
	ae = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae | t
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	u = (s + ad) & int32(int64(ab<<(uint(U)%32))^int64(ab))
	v = af + u<<2
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ag) {
		ac = v
		s = s + t
		ad = u
		ae = ag
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ah = 2
	ai = v
	aj = af + int32(1)<<(uint(32-at)%32)<<(uint(ah)%32) + u<<(uint(ah)%32)
q:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = W
	au = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(aw) < 2 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if j == am {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ax != 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if an != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
a:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + ao
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA + ao
	ap = R - 1
	if ap != 0 {
		R = ap
		goto n
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if V != 0 {
		goto u
	}
	aa = 0
v:
	ai = o
	aj = o + aa<<2
	goto q
u:
	aa = int32(1) << (uint(U) % 32)
	goto v
s:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn6450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var al, b, am, an, ao, ap, aq, l, p, ar, as, at, au, av, C, aw int32
	var D, n, E, j, o, ax, q, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, d, F, k, aI, aJ, G, r, H, s, I, J, aK, aL, aM, aN int32
	var aO, aP, K, aQ, aR, e, L, aS, aT, aU, aV, aW, t, N, aX, aY int32
	var aZ, u, a0, a1, a2, v, O, a3, h, w, P, Q, R, S, a4, T int32
	var U, V, W, a5, X, Y, x, a6, a7, Z, aa, a8, a9, ab, ba, ac int32
	var ad, bb, bc, bd, be, bf, bg, bh, ae, bi, y, bj, bk, bl, bm, af int32
	var bn, bo, bp, f, z, bq int32
	var A, ag, i, ah, br, g, ai, aj, ak, B int64
	_, _ = aR, a0
	al = m.G0
	b = al - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	m.StepsLeft = c - 1
	ap = Fn6893(m, l0, b+44, 25355324)
	a = m.M
	c = m.StepsLeft
	if ap != 0 {
		goto i
	}
	af = 0
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	m.G0 = b + 48
	m.StepsLeft = c
	return af
k:
	bp = m.G0
	f = bp - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	z = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, z, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	bq = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = c - 1
	Fn973(m, bq, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	A = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	l = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p == 0 {
		i = A
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if C != 0 {
		goto l
	}
	D = 0
m:
	if D != av {
		i = A
		goto e
	}
	ag = base.I64_extend_i32_u(p) | -502511173632
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	i = ag
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = n + 40
	ah = *(*int64)(unsafe.Add(a, uint32(E)))
	if uint64(ah) < 18446743571198377984 {
		g = i
		goto c
	}
	j = base.I32_wrap_i64(ah)
	o = j & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax != 0 {
		g = i
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if ay == 0 {
		g = i
		goto c
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		g = i
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if aA == 1 {
		goto n
	}
o:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, aF, j, aH)
	a = m.M
	c = m.StepsLeft
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = br
c:
	*(*int64)(unsafe.Add(a, uint32(E))) = g
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if F != n {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 4 <= uint32(k) {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	G = aJ + k
	if uint32(G) < 3 {
		goto d
	}
	r = G
q:
	H = 3
	if uint32(H) <= uint32(k) {
		goto r
	}
	s = k
s:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = s
	I = 4
	if uint32(r) <= uint32(I) {
		goto t
	}
	J = r
u:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = J - s
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	aj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	v = b + 8
	if ai&-4294967296 != aj {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if O == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ak = *(*int64)(unsafe.Add(a, uint32(a3+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	if ak&-4294967296 == -523986010112 {
		goto f
	}
w:
	B = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(B) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(B)
	w = h & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = 3
	R = base.I32_wrap_i64(int64(uint64(B)>>32)) & Q
	if R == Q {
		goto x
	}
	if P != 0 {
		goto a
	}
	V = R
y:
	W = w - -64
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(h)>>6)&16380-256)))))
	X = int32(uint32(h) >> 3)
	if int32(uint32(a5)>>(uint(X)%32))&1 != 0 {
		goto a
	}
	Y = h | V
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a6 != 0 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ba == 1 {
		goto a
	}
	ac = 1
	ad = X&131071 + ac
	bb = 0
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(ad)>>3)&32764-256)))))
	if int32(uint32(bc)>>(uint(ad)%32))&ac == bb {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, Y)
	a = m.M
	c = m.StepsLeft
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	bf = Fn1079(m, be, l0, v)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		y = 0
		goto g
	}
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn6891(m, bg, bh, v)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if bi != 0 {
		y = ae
		goto g
	}
	m.StepsLeft = c - 1
	Fn2504(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = ae
g:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	af = y
	goto j
l:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aw
	goto m
n:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if aC != aE {
		g = i
		goto c
	}
	goto o
d:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aK != 1 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aL != 0 {
		goto b
	}
	if F != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aN) < uint32(aO) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if aP == 0 {
		goto C
	}
D:
	e = *(*int32)(unsafe.Add(a, uint32(d)+256))
	L = *(*int32)(unsafe.Add(a, uint32(e)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if aT == 3 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if aU != 99 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = aW - 1
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(N) <= uint32(t) {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+t<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(e))) = aY - -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	u = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	a0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u)+1260)), base.Ui32(int32(1))))
	a1 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+1276)), uint32(a1))
	m.StepsLeft = c - 1
	Fn7353(m, u)
	a = m.M
	c = m.StepsLeft
h:
	goto b
p:
	if k != 4 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+196))
	r = aI + 4
	goto q
r:
	s = H
	goto s
t:
	J = I
	goto u
A:
	m.StepsLeft = c - 1
	aM = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aM == 0 {
		goto k
	}
	goto B
C:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(K)
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+252))
	aR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aQ)+2284)), base.Ui32(K)))
	goto D
E:
	m.StepsLeft = c - 1
	Fn10874(m, t, N)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	goto w
x:
	if P != 0 {
		goto a
	}
	S = 7
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[64])))
	if uint32(S) <= uint32(T) {
		goto F
	}
	U = T
G:
	V = U
	goto y
F:
	U = S
	goto G
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Z = 7
	aa = Y & Z
	if aa == Z {
		goto H
	}
	ab = aa
I:
	m.StepsLeft = c - 1
	Fn3508(m, a7, h&-8, ab)
	a = m.M
	c = m.StepsLeft
	goto a
H:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[14])))
	ab = a9
	goto I
}
func Fn6471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ai, d, E, F, G, aj, H, l, ak, c, al, am, I, g, J int32
	var s, K, f, an, ao, ap, L, aq, N, O, p, P, h, Q, e, ar int32
	var t, R, as, u, at, au, S, av, T, aw, U, q, i, j, v, V int32
	var k, w, r, ax, W, ay, X, az, aA, x, y, Y, z, A, aB, Z int32
	var aa, aC, ab, aD, aE, ac, ad, B, ae, af, aF, C, ag, n, aG, aH int32
	var aI, ah, aJ, aK, D int32
	o = 0
	ai = m.G0
	d = ai - 80
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if E == o {
		goto h
	}
	C = E
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aG) < uint32(ag+n) {
		goto j
	}
	ah = ag
k:
	if n != 0 {
		goto l
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aK + n
	D = 1
c:
	m.G0 = d + 80
	m.StepsLeft = b
	return D
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	F = 16
	G = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.StepsLeft = b - 1
	aj = Fn6464(m, l0)
	a = m.M
	b = m.StepsLeft
	H = 4
	l = d + H
	ak = m.G0
	c = ak - 80
	m.G0 = c
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	am = *(*int32)(unsafe.Add(a, uint32(aj)))
	I = 0
	m.StepsLeft = b - 1
	g = Fn8750(m, c+F, am+H, I)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	K = s >> 5
	if s < I {
		goto n
	}
	f = K
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(an) < uint32(f) {
		goto p
	}
	N = J
	O = K
	p = s
q:
	P = 0
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h != 0 {
		goto r
	}
	Q = f
s:
	if p&1|base.B2i32(f < P)|Q == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	u = 5
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if at&4 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = au - 4
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	T = av - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = aw - 4
	if U == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 80
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&1 == 0 {
		goto v
	}
	B = q
	ae = o
w:
	if B != G {
		goto x
	}
y:
	af = 0
	if ae == af {
		D = af
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	C = aF
	goto i
n:
	f = J
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	ap = Fn11068(m, l, f-ao, 64)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		u = 3
		goto d
	}
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = aq
	O = L >> 5
	p = L
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	u = 0
	goto d
r:
	Q = P
	goto s
t:
	if p < 0 {
		goto z
	}
	e = O
A:
	if base.B2i32(e <= 0)|base.B2i32(f < e) != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if p&2 != 0 {
		goto B
	}
	t = ar
C:
	if t == h {
		goto e
	}
	R = e << 1
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, h, t, R)
f:
	if uint32(e) < uint32(f) {
		goto D
	}
	if e == f {
		goto b
	}
	goto u
e:
	if e < 0 {
		goto b
	}
	goto f
z:
	e = N
	goto A
B:
	t = g + 6
	goto C
D:
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(h+e<<1))) = uint16(as)
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	j = Fn1061(m, i+1)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto E
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = j
	if ab != 0 {
		goto G
	}
	ac = j
	ad = q
H:
	B = ad
	ae = base.B2i32(ac != 0)
	goto w
E:
	if i == 0 {
		goto g
	}
	if q != 0 {
		goto I
	}
	v = 2
J:
	V = i & 3
	if 4 <= uint32(i) {
		goto K
	}
	y = o
L:
	Y = V
	z = j + y
	A = v + y<<1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aB)
	Z = 1
	aa = Y - Z
	if aa != 0 {
		Y = aa
		z = z + Z
		A = A + 2
		goto M
	}
g:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(aC)
	goto F
I:
	v = q
	goto J
K:
	k = v
	w = o
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = j + w
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ax)
	W = 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k+W))))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(ay)
	X = 4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k+X))))
	*(*uint8)(unsafe.Add(a, uint32(r+W))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(aA)
	x = w + X
	if i&-4 != x {
		k = k + 8
		w = x
		goto N
	}
	if V == 0 {
		goto g
	}
	y = x
	goto L
G:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = aD
	ad = aE
	goto H
x:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto y
j:
	m.StepsLeft = b - 1
	aH = Fn11088(m, l1, n, 64)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		D = 0
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = aI
	goto k
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aJ+ah, C, n)
	goto m
}
func Fn6490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, l, au, av, z, f, aw, ax, n, O, ay, az, P, Q, aA int32
	var aB, o, p, aC, R, aD, aE, aF, S, T, U, V, A, B, W, X int32
	var aG, aH, aI, aJ, d, aK, q, C, r, aL, g, h, aM, s, i, aN int32
	var Y, D, Z, aO, aP, aQ, aa, j, t, aR, aS, ab, ac, E, ad, ae int32
	var af, F, ag, G, aT, ah, aU, aV, ai, H, u, aW, aX, v, w, aj int32
	var aY, e, I, k, aZ, ak, a0, a1, al, am, J, K, x, an, ao, a2 int32
	var L, a3, a4, ap, aq, a5, a6, a7, N, ar, as, a8, a9, y, ba, bb int32
	at = m.G0
	c = at - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l+32)))
	z = 48
	f = *(*int32)(unsafe.Add(a, uint32(av+z)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+124))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+136)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if O&z == z {
		goto g
	}
	P = 1023
	Q = int32(uint32(O)>>11) & P
	if Q != P {
		B = Q
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aB+5))))
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if p == 0 {
		A = o
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = aC&15 - 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD&8 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p+R<<2)+44))
	S = aF
i:
	T = int32(uint32(S) >> 8)
	if T == 16777215 {
		A = o
		goto d
	}
	U = T + 1
	if uint32(o) < uint32(U) {
		goto j
	}
	V = o
k:
	A = V
d:
	B = A
c:
	if ax != 0 {
		goto l
	}
	W = -5
m:
	X = B + W
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(X) <= uint32(aG) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aI = Fn1084(m, l2, X-aH)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	y = 0
a:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	m.G0 = c + 16
	m.StepsLeft = b
	return y
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay-12)))
	B = az
	goto c
h:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(p+R<<1)+36)))
	S = aE
	goto i
j:
	V = U
	goto k
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+136)))
	if aJ == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+120))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	if d != 0 {
		goto n
	}
	q = 0
o:
	C = d + q<<2
	r = C + q*12
	if d == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(aL) {
		s = d
		i = C
		goto b
	}
	g = d + 4
	h = q<<2 + d + 12
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(h) {
		s = g
		i = h
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aM) < 2 {
		g = g + 4
		h = h + 12
		goto q
	}
	s = g
	i = h
b:
	if i == r {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = s
	D = i
	Z = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(aO+Z<<2))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aa
	j = D + 12
	t = Y + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(j) {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aR) < 2 {
		j = j + 12
		t = t + 4
		goto s
	}
t:
	if j != r {
		Y = t
		D = j
		Z = aa
		goto r
	}
f:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	E = ac & 15
	if E == 0 {
		y = 1
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	af = 48
	if ac&af == af {
		goto u
	}
	e = E
	I = ad
	k = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&1 != 0 {
		goto w
	}
	J = I
	K = e
x:
	if e != 1 {
		goto y
	}
	as = J
z:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a8&16 != 0 {
		goto A
	}
	y = 1
	goto a
l:
	W = aw - 5
	goto m
n:
	q = int32(1) << (uint(32-aK) % 32)
	goto o
p:
	s = 0
	i = C
	goto b
u:
	F = E
	ag = ad
	G = ae
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = 2
	aU = *(*int32)(unsafe.Add(a, uint32(G+F<<(uint(ah)%32))))
	*(*int32)(unsafe.Add(a, uint32(aT+ag<<(uint(ah)%32)))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ai
	H = F
	u = G
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) <= 1 {
		goto D
	}
	v = u
	w = H - 1
E:
	aj = 2
	aY = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aj)%32)+v)))
	if aY == aj {
		H = w
		u = v
		goto C
	}
	F = w
	ag = ai
	G = v
	goto B
D:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aW&16 == 0 {
		y = 1
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+36))
	v = aX
	w = 8
	goto E
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(k+e<<(uint(ak)%32))))
	*(*int32)(unsafe.Add(a, uint32(aZ+I<<(uint(ak)%32)))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = 1
	am = a1 + al
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am
	J = am
	K = e - al
	goto x
y:
	x = k + K<<2 - 4
	an = J
	ao = K
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(a2+an<<(uint(L)%32)))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = 1
	aq = a4 + ap
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aq
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(a5+aq<<(uint(L)%32)))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = a7 + ap
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = N
	ar = ao - L
	if ar != 0 {
		x = x - 8
		an = N
		ao = ar
		goto F
	}
	as = N
	goto z
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	e = 8
	I = as
	k = a9
	goto v
}
func Fn6514(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, bv, b, bw, bx, by, ab, bz, aH, ac, ad, bA, aI, B, aJ, C int32
	var aK, bB, bC, bD, ae, bE, bF, aL, h, D, bG, v, aM, aN, E, aO int32
	var af, ag, aP, aQ, aR, aS, bH, aT, aU, aV, aW, ah, ai, aj, aX, bI int32
	var aY, aZ, a0, ak, bJ, bK, bL, i, al, bM, F, p, bN, bO, bP, bQ int32
	var bR, w, G, bS, a1, H, bT, I, am, x, k, J, bU, bV, an, ao int32
	var bW, bX, K, bY, L, bZ, N, ap, q, O, b0, aq, ar, b1, l, b2 int32
	var b3, b4, b5, b6, b7, b8, as, b9, ca, a2, j, P, cb, y, a3, a4 int32
	var Q, a5, at, au, a6, a7, a8, a9, cc, ba, bb, bc, bd, av, aw, ax int32
	var be, cd, bf, bg, bh, ay, ce, cf, cg, e, bi, r, d, bj, bk, ch int32
	var bl, f, bm, bn, bo, s, z, R, ci, cj, ck, bp, S, cl, T, az int32
	var A, n, U, cm, cn, aA, aB, co, cp, V, cq, W, cr, X, aC, t int32
	var Y, cs, aD, aE, bq, br, aF, bs, bt, Z, ct, cu, cv, cw, cx, cy int32
	var cz, aG, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bu, cL, cM int32
	var cN int32
	var o, u, aa int64
	_, _, _, _, _, _, _, _, _ = bS, bW, bX, b0, ck, co, cp, cs, cK
	g = 0
	bv = m.G0
	b = bv - 400
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 132
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	bx = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25432296
	by = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	ab = b + 192
	bz = m.G0
	aH = bz - 16
	m.G0 = aH
	*(*int64)(unsafe.Add(a, uint32(ab))) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = o
	m.G0 = aH + 16
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = u
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = b + 288
	bA = m.G0
	aI = bA - 16
	m.G0 = aI
	*(*int64)(unsafe.Add(a, uint32(ad))) = u
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = u
	m.G0 = aI + 16
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = aa
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = B
	m.StepsLeft = c - 1
	Fn4940(m, b+128, B)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6591(m, b+8)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aJ == B {
		goto h
	}
	C = b + 52
	aK = aJ
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch aK - 1 {
	case 0:
		goto e
	case 1:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25432296
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if 3 <= uint32(cL) {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	m.G0 = b + 400
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c - 1
	cK = Fn6593(m, b+8)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bu != 0 {
		aK = bu
		goto m
	}
	goto h
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch b2 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = 0
	bM = m.G0
	F = bM - 32
	m.G0 = F
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+292))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+12)))
	if bO != 1 {
		l = al
		goto d
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+48)))
	if bP&1 != 0 {
		l = al
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+320))
	if uint32(bQ) < uint32(bR) {
		l = al
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(C)+44))
	G = 1
	bS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(G)))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+276))))
	H = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if H != 0 {
		goto s
	}
t:
	bW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
	l = G
d:
	m.G0 = F + 32
	if l == 0 {
		goto a
	}
	goto e
n:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bB != 1 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == 1 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aL = bE - bF
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(bD)+48))
	if D == h {
		i = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bG == 0 {
		i = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aM = -2
	aN = ae * -480352335
	if uint32(aN) <= 1 {
		goto u
	}
	E = aN & aM
v:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	af = int32(uint32(E) >> (uint(aO) % 32))
	ag = *(*int32)(unsafe.Add(a, uint32(v+af<<2)))
	if ag == 0 {
		i = h
		goto b
	}
	aP = 32 - aO
	if v != 0 {
		goto w
	}
	aQ = 0
x:
	aR = v + aQ<<2
	if E == ag&-2 {
		goto y
	}
z:
	aT = -1
	aU = int32(int64(aT<<(uint(aP)%32)) ^ int64(aT))
	aV = aU & (af + 1)
	aW = *(*int32)(unsafe.Add(a, uint32(v+aV<<2)))
	if aW == 0 {
		i = h
		goto b
	}
	ah = 2
	ai = aW
	aj = aV
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == ai&-2 {
		goto B
	}
C:
	aY = (ah + aj) & aU
	aZ = *(*int32)(unsafe.Add(a, uint32(v+aY<<2)))
	if aZ != 0 {
		ah = ah + 1
		ai = aZ
		aj = aY
		goto A
	}
	i = h
b:
	if i != 0 {
		goto e
	}
	goto a
u:
	E = aM
	goto v
w:
	aQ = int32(1) << (uint(aP) % 32)
	goto x
j:
	if uint32(a0) < 2 {
		i = h
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if uint32(bJ) <= uint32(aL) {
		i = h
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aL<<2)))
	i = bL
	goto b
y:
	aS = aR + af*20
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bH == ae {
		a0 = ag
		ak = aS
		goto j
	}
	goto z
B:
	aX = aR + aj*20
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bI == ae {
		a0 = ai
		ak = aX
		goto j
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn10874(m, q, K)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = c - 1
	Fn10874(m, x, H)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
	K = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if K == 0 {
		l = G
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	L = w - bY
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+128))
	N = 0
	ap = K
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = int32(uint32(ap-N)>>1) + N
	if uint32(K) <= uint32(q) {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(bZ+q<<2)))
	if O != L {
		goto H
	}
	m.StepsLeft = c - 1
	Fn7090(m, F+12, k+104, q, k+84)
	a = m.M
	c = m.StepsLeft
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	l = base.B2i32(b1 != 7)
	goto d
s:
	bT = *(*int32)(unsafe.Add(a, uint32(a1)))
	I = 0
	am = H
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(uint32(am-I)>>1) + I
	if uint32(H) <= uint32(x) {
		goto E
	}
	k = *(*int32)(unsafe.Add(a, uint32(bT+x<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bU = base.B2i32(uint32(w) < uint32(J))
	if bU == 0 {
		goto J
	}
K:
	if uint32(w) < uint32(J) {
		goto L
	}
	an = am
M:
	if uint32(w) < uint32(J) {
		goto N
	}
	ao = x + 1
O:
	if an != ao {
		I = ao
		am = an
		goto I
	}
	goto t
J:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(w) < uint32(J+bV) {
		goto F
	}
	goto K
L:
	an = x
	goto M
N:
	ao = I
	goto O
H:
	b0 = base.B2i32(uint32(L) < uint32(O))
	if uint32(L) < uint32(O) {
		goto P
	}
	aq = ap
Q:
	if uint32(L) < uint32(O) {
		goto R
	}
	ar = q + 1
S:
	if aq != ar {
		N = ar
		ap = aq
		goto G
	}
	l = G
	goto d
P:
	aq = q
	goto Q
R:
	ar = N
	goto S
f:
	if r == l1 {
		goto h
	}
	d = r & -4
	bj = r & 3
	switch bj - 2 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	aG = d + 12
k:
	cA = *(*int32)(unsafe.Add(a, uint32(aG)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cD != cE {
		goto a
	}
	switch bj - 1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -33
	goto a
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+344))
	a2 = b9 - ca
	j = 0
	P = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	if P == j {
		e = j
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cb == 0 {
		e = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(P)+16))
	a3 = -2
	a4 = as * -480352335
	if uint32(a4) <= 1 {
		goto Z
	}
	Q = a4 & a3
aa:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	at = int32(uint32(Q) >> (uint(a5) % 32))
	au = *(*int32)(unsafe.Add(a, uint32(y+at<<2)))
	if au == 0 {
		e = j
		goto c
	}
	a6 = 32 - a5
	if y != 0 {
		goto ab
	}
	a7 = 0
ac:
	a8 = y + a7<<2
	if Q == au&-2 {
		goto ad
	}
ae:
	ba = -1
	bb = int32(int64(ba<<(uint(a6)%32)) ^ int64(ba))
	bc = bb & (at + 1)
	bd = *(*int32)(unsafe.Add(a, uint32(y+bc<<2)))
	if bd == 0 {
		e = j
		goto c
	}
	av = 2
	aw = bd
	ax = bc
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q == aw&-2 {
		goto ag
	}
ah:
	bf = (av + ax) & bb
	bg = *(*int32)(unsafe.Add(a, uint32(y+bf<<2)))
	if bg != 0 {
		av = av + 1
		aw = bg
		ax = bf
		goto af
	}
	e = j
c:
	if e != 0 {
		goto ai
	}
	bi = 0
aj:
	r = bi
	goto f
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = b7
	goto f
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b3 != 1 {
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
		r = b6 - 32 | 3
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b4 != 1 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = b5 - 48 | 1
	goto f
Z:
	Q = a3
	goto aa
ab:
	a7 = int32(1) << (uint(a6) % 32)
	goto ac
l:
	if uint32(bh) < 2 {
		e = j
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if uint32(ce) <= uint32(a2) {
		e = j
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+a2<<2)))
	e = cg
	goto c
ad:
	a9 = a8 + at*20
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cc == as {
		bh = au
		ay = a9
		goto l
	}
	goto ae
ag:
	be = a8 + ax*20
	cd = *(*int32)(unsafe.Add(a, uint32(be)))
	if cd == as {
		bh = aw
		ay = be
		goto l
	}
	goto ah
ai:
	bi = e | 2
	goto aj
T:
	aG = d + 28
	goto k
U:
	bk = 0
	ch = m.G0
	bl = 32
	f = ch - bl
	m.G0 = f
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
	bn = d + bl
	m.StepsLeft = c - 1
	bo = Fn7352(m, bm, f+8)
	a = m.M
	c = m.StepsLeft
	if bo == bk {
		Z = bn
		goto i
	}
	s = bm
	z = bo
	R = bn
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+24)))
	if uint32((cj-1)&255) < 2 {
		Z = R
		goto i
	}
	ck = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+280)), base.Ui32(int32(1))))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+276))))
	S = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if S != 0 {
		goto al
	}
am:
	co = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+280)), base.Ui32(int32(1))))
g:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = c - 1
	bt = Fn7352(m, bs, f+8)
	a = m.M
	c = m.StepsLeft
	if bt != 0 {
		s = bs
		z = bt
		R = aF
		goto ak
	}
	Z = aF
i:
	ct = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = c - 1
	cu = Fn7170(m, ct)
	a = m.M
	c = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	m.G0 = f + 32
	cz = *(*int32)(unsafe.Add(a, uint32(cy+56)))
	aG = cz + 836
	goto k
an:
	m.StepsLeft = c - 1
	Fn10874(m, t, V)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = c - 1
	Fn10874(m, A, S)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+280)), base.Ui32(int32(1))))
	V = *(*int32)(unsafe.Add(a, uint32(n)+132))
	if V == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = s - cq
	cr = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = 0
	aC = V
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = int32(uint32(aC-X)>>1) + X
	if uint32(V) <= uint32(t) {
		goto an
	}
	Y = *(*int32)(unsafe.Add(a, uint32(cr+t<<2)))
	if Y != W {
		goto ar
	}
	bq = 12
	m.StepsLeft = c - 1
	Fn7090(m, f+bq, n+104, t, n+84)
	a = m.M
	c = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if uint32(bq) < uint32(br) {
		goto g
	}
	if int32(1)<<(uint(br)%32)&4246 != 0 {
		Z = R
		goto i
	}
	goto g
al:
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	T = 0
	az = S
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = int32(uint32(az-T)>>1) + T
	if uint32(S) <= uint32(A) {
		goto ao
	}
	n = *(*int32)(unsafe.Add(a, uint32(cl+A<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cm = base.B2i32(uint32(s) < uint32(U))
	if cm == 0 {
		goto at
	}
au:
	if uint32(s) < uint32(U) {
		goto av
	}
	aA = az
aw:
	if uint32(s) < uint32(U) {
		goto ax
	}
	aB = A + 1
ay:
	if aA != aB {
		T = aB
		az = aA
		goto as
	}
	goto am
at:
	cn = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(s) < uint32(U+cn) {
		goto ap
	}
	goto au
av:
	aA = A
	goto aw
ax:
	aB = T
	goto ay
ar:
	cs = base.B2i32(uint32(W) < uint32(Y))
	if uint32(W) < uint32(Y) {
		goto az
	}
	aD = aC
aA:
	if uint32(W) < uint32(Y) {
		goto aB
	}
	aE = t + 1
aC:
	if aD != aE {
		X = aE
		aC = aD
		goto aq
	}
	goto g
az:
	aD = t
	goto aA
aB:
	aE = X
	goto aC
W:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cJ)
	goto a
X:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	cI = cH & 251
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(cI)
	goto a
V:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cG & -33
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6889(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, f, aJ, K, d, L, aK, N, l, O, P, Q, R, x, y, z int32
	var A, B, S, aL, T, U, C, V, D, W, X, E, F, Y, Z, aM int32
	var G, aa, H, ab, e, g, c, ac, aN, aO, ad, ae, af, r, s, ag int32
	var ah, ai, aP, aQ, aj, ak, al, t, u, am, an, aR, aS, h, aT, n int32
	var ao, aU, ap, aq, i, o, aV, aW, ar, aX, aY, aZ, as, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, at, p, au, a9, av, aw, j, q, ba, bb int32
	var ax, bc, bd, be, ay, bf, bg, bh, bi, bj, bk, bl, bm, bn, az, aA int32
	var bo, bp, v, bq, br, k, bs, I, aB, bt, J, bu, bv, bw, aC, bx int32
	var by, aD, w, aE, bz, aF, aG int32
	var aH, bA, bB, bC, bD int64
	_ = bq
	aI = m.G0
	f = aI - 32
	m.G0 = f
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if aJ&4 == 0 {
		goto d
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	aH = 16
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = aH
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aH
	d = f + 4
	L = l0 & -1048576
	aK = *(*int32)(unsafe.Add(a, uint32(L)+32))
	N = *(*int32)(unsafe.Add(a, uint32(aK)+1316))
	l = *(*int32)(unsafe.Add(a, uint32(N)+24))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	P = 32 - O
	if l != 0 {
		goto g
	}
	Q = K
h:
	R = 2
	x = l + Q<<(uint(R)%32)
	y = l0 * -480352335
	z = int32(uint32(y) >> (uint(O) % 32))
	A = x + z<<3
	B = l + z<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S == 0 {
		e = A
		g = B
		goto b
	}
	if y == S&-2 {
		goto i
	}
j:
	T = -1
	U = int32(int64(T<<(uint(P)%32)) ^ int64(T))
	C = U & (z + 1)
	V = x + C<<3
	D = l + C<<2
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if W == 0 {
		e = V
		g = D
		goto b
	}
	X = C
	E = 2
	F = V
	Y = D
	Z = W
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == Z&-2 {
		goto l
	}
m:
	G = (X + E) & U
	aa = x + G<<3
	H = l + G<<2
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab != 0 {
		X = G
		E = E + 1
		F = aa
		Y = H
		Z = ab
		goto k
	}
	e = aa
	g = H
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != 16 {
		goto n
	}
o:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad == 16 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 16
e:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai != 16 {
		goto q
	}
r:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj == 16 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 16
f:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(L)+32))
	h = *(*int32)(unsafe.Add(a, uint32(aS)+1316))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aT&1 != 0 {
		goto t
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	if p != 0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto a
	}
	q = j & -1048576
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if ba == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j-8)))
	ax = bb & -4
x:
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if bd == 0 {
		goto a
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(be)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+32))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bf == 1 {
		goto y
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bk, j, bm)
	a = m.M
	b = m.StepsLeft
a:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+28))
	az = 1
	aA = bn - az
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aA
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bp != 0 {
		goto A
	}
	v = 0
B:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aA)) == 0 {
		goto C
	}
D:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = br & -1025
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if k != 0 {
		goto E
	}
F:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aF != 16 {
		goto G
	}
H:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aG == 16 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = f + 32
	m.StepsLeft = b
	return
g:
	Q = int32(1) << (uint(P) % 32)
	goto h
i:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL == l0 {
		e = A
		g = B
		goto b
	}
	goto j
l:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == l0 {
		e = F
		g = Y
		goto b
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	r = af
	s = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bB
	ag = 16
	ah = r + ag
	if uint32(ah) < uint32(af+ae<<4) {
		r = ah
		s = s + ag
		goto I
	}
	goto e
q:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = al
	u = 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bD
	am = 16
	an = t + am
	if uint32(an) < uint32(al+ak<<4) {
		t = an
		u = u + am
		goto J
	}
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	if n != 0 {
		goto K
	}
L:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto c
	}
	o = i & -1048576
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if aV == 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i-8)))
	ar = aW & -4
N:
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)+8))))
	if aY == 0 {
		goto c
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+32))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if a0 == 1 {
		goto O
	}
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, a5, i, a7)
	a = m.M
	b = m.StepsLeft
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a8 + 1
	goto a
K:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ao != 0 {
		goto Q
	}
R:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ap != 16 {
		goto S
	}
T:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq != 16 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto L
Q:
	m.StepsLeft = b - 1
	aU = Fn3870(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto V
M:
	ar = o + 32
	goto N
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if a2 != a4 {
		goto c
	}
	goto P
u:
	au = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if au != 0 {
		goto W
	}
X:
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if av != 16 {
		goto Y
	}
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if aw != 16 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto v
W:
	m.StepsLeft = b - 1
	a9 = Fn3870(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto ab
w:
	ax = q + 32
	goto x
y:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi+172)))
	if bh != bj {
		goto a
	}
	goto z
A:
	v = az << (uint(32-bo) % 32)
	goto B
C:
	m.StepsLeft = b - 1
	bq = Fn3844(m, h+16, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto D
E:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bs != 0 {
		goto ac
	}
ad:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if aD != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto F
ac:
	I = 32
	aB = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = bt + I
	bu = *(*int32)(unsafe.Add(a, uint32(J-24)))
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(J-16)))
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	aC = aB + 1
	bx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(aC) < uint32(bx) {
		I = I + 40
		aB = aC
		goto ag
	}
	goto ad
ae:
	w = aD
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b - 1
	bz = Fn3870(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		w = aE
		goto ah
	}
	goto af
G:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn7376(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var k, ar, b, w, d, as, x, y, at, z, l, au, A, B, i, C int32
	var av, D, E, n, F, G, e, aw, H, ax, I, o, J, K, L, N int32
	var O, P, j, Q, R, f, ay, S, az, T, p, aA, q, U, V, W int32
	var X, g, aB, Y, Z, aC, aa, r, aD, s, ab, ac, t, ad, aE, ae int32
	var af, u, ag, h, aF, ah, aG, ai, v, aj, ak, al, am int32
	var an, ao, ap, aq int64
	k = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l0 - ar
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == k {
		l = d
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != d-as {
		l = d
		goto c
	}
	x = b + 16
	if uint32(d) < uint32(x) {
		goto a
	}
	y = base.I32_div_s(d-x, int32(312))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(at) <= uint32(y) {
		goto b
	}
	z = 1
	l = y<<(uint(z)%32) | z
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	A = 5
	B = -1640531527
	i = (au ^ base.I32_rotl((l^w<<(uint(A)%32))*B, A)) * B
	switch w - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		ac = i
	}
l:
	m.StepsLeft = c
	return ac
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ad != 0 {
		goto m
	}
	am = t
n:
	m.StepsLeft = c
	return (am ^ base.I32_rotl(i, int32(5))) * -1640531527
k:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = base.I32_wrap_i64(int64(uint64(ap) >> 9))
	if g == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != g-aB {
		r = g
		goto e
	}
	Y = b + 16
	if uint32(g) < uint32(Y) {
		goto a
	}
	Z = base.I32_div_s(g-Y, int32(312))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aC) <= uint32(Z) {
		goto b
	}
	aa = 1
	r = Z<<(uint(aa)%32) | aa
e:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = -1640531527
	ab = 5
	ac = ((aD^base.I32_rotl(base.I32_wrap_i64(base.I64_extend_i32_u(r<<9)|ap&511)*s, ab))*s ^ base.I32_rotl(i, ab)) * s
	goto l
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = b + 16
	j = O
	Q = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = 0
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	f = base.I32_wrap_i64(int64(uint64(ao) >> 9))
	if f == R {
		p = R
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if f-ay != b {
		p = f
		goto f
	}
	if uint32(f) < uint32(P) {
		goto a
	}
	S = base.I32_div_s(f-P, int32(312))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(az) <= uint32(S) {
		goto b
	}
	T = 1
	p = S<<(uint(T)%32) | T
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	q = -1640531527
	U = 5
	V = ((aA^base.I32_rotl(base.I32_wrap_i64(base.I64_extend_i32_u(p<<9)|ao&511)*q, U))*q ^ base.I32_rotl(Q, U)) * q
	W = j + 16
	if W != O+N<<4 {
		j = W
		Q = V
		goto q
	}
	X = V
r:
	m.StepsLeft = c
	return (X ^ base.I32_rotl(i, int32(5))) * -1640531527
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C == 0 {
		t = k
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = b + 16
	E = C << 3
	n = av
	F = k
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = 0
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	e = base.I32_wrap_i64(int64(uint64(an) >> 9))
	if e == G {
		o = G
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if e-aw != b {
		o = e
		goto g
	}
	if uint32(e) < uint32(D) {
		goto a
	}
	H = base.I32_div_s(e-D, int32(312))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ax) <= uint32(H) {
		goto b
	}
	I = 1
	o = H<<(uint(I)%32) | I
g:
	J = (base.I32_wrap_i64(base.I64_extend_i32_u(o<<9)|an&511) ^ base.I32_rotl(F, int32(5))) * -1640531527
	K = 8
	L = E - K
	if L != 0 {
		E = L
		n = n + K
		F = J
		goto s
	}
	t = J
	goto d
p:
	X = 0
	goto r
o:
	r = 0
	goto e
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = b + 16
	af = ad << 3
	u = aE
	ag = t
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(u)))
	h = base.I32_wrap_i64(int64(uint64(aq) >> 9))
	if h == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if b != h-aF {
		v = h
		goto h
	}
	if uint32(h) < uint32(ae) {
		goto a
	}
	ah = base.I32_div_s(h-ae, int32(312))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aG) <= uint32(ah) {
		goto b
	}
	ai = 1
	v = ah<<(uint(ai)%32) | ai
h:
	aj = (base.I32_wrap_i64(base.I64_extend_i32_u(v<<9)|aq&511) ^ base.I32_rotl(ag, int32(5))) * -1640531527
	ak = 8
	al = af - ak
	if al != 0 {
		af = al
		u = u + ak
		ag = aj
		goto t
	}
	am = aj
	goto n
u:
	v = 0
	goto h
}
func Fn7385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, e, y, U, z, c, j, k, V, W, g, o, p, A, l, q int32
	var B, C, r, X, D, E, F, G, s, t, n, Y, H, I, J, K int32
	var Z, L, N, aa, O, u, ab, P, v, Q, ac, w, ad, d, R, ae int32
	var S, x, af, h int32
	var f, i int64
	T = m.G0
	e = T - 48
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = 1
	y = base.I32_wrap_i64(int64(uint64(f) >> (uint(i) % 64)))
	U = base.B2i32(f&i == 0)
	if U|base.B2i32(f&510 == 200) == 0 {
		goto f
	}
	switch y&255 - 100 {
	case 0:
		goto g
	default:
		d = 0
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	if f&i == 0 {
		goto t
	}
	R = 8628478
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	ae = m.G0
	S = 16
	x = ae - S
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	m.StepsLeft = b - 1
	af = Fn5133(m, 8590488, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + S
	h = af
d:
	m.G0 = e + 48
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8620192
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = 0
	switch y&255 - 100 {
	case 0:
		goto v
	default:
		c = z
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	case 16:
		goto H
	}
b:
	m.StepsLeft = b - 1
	j = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn1061(m, j+1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		h = z
		goto d
	}
	if j != 0 {
		goto I
	}
J:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k+j))) = uint8(V)
	h = k
	goto d
D:
	c = 8497876
	goto b
v:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599016
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c = 8497539
	goto b
y:
	c = 8497629
	goto b
z:
	c = 8497946
	goto b
A:
	c = 8497683
	goto b
E:
	c = 8497780
	goto b
F:
	c = 8497744
	goto b
H:
	c = 8497711
	goto b
G:
	c = 8497816
	goto b
B:
	c = 8497485
	goto b
w:
	c = 8497715
	goto b
C:
	c = 8497748
	goto b
I:
	base.MemoryCopy(m, k, c, j)
	goto J
o:
	d = 8533527
	goto a
g:
	if l1 != 0 {
		goto K
	}
	if f&i == 0 {
		goto L
	}
	P = 8628478
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	v = 16
	Q = e + v
	ac = m.G0
	w = ac - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	m.StepsLeft = b - 1
	ad = Fn5133(m, 8608188, Q)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + v
	h = ad
	goto d
i:
	d = 8397893
	goto a
j:
	d = 8425099
	goto a
k:
	d = 8578400
	goto a
l:
	d = 8465479
	goto a
p:
	d = 8509385
	goto a
q:
	d = 8469788
	goto a
s:
	d = 8469337
	goto a
r:
	d = 8533516
	goto a
m:
	d = 8396718
	goto a
h:
	d = 8469339
	goto a
n:
	d = 8469809
	goto a
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if W == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = base.I32_wrap_i64(int64(uint64(f) >> 9))
	p = o * -480352335
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	l = int32(uint32(p) >> (uint(A) % 32))
	q = *(*int32)(unsafe.Add(a, uint32(g+l<<2)))
	if q == 0 {
		goto c
	}
	B = 32 - A
	if g != 0 {
		goto N
	}
	C = 0
O:
	r = g + C<<2
	if p == q&-2 {
		goto P
	}
Q:
	D = -1
	E = int32(int64(D<<(uint(B)%32)) ^ int64(D))
	F = E & (l + 1)
	G = *(*int32)(unsafe.Add(a, uint32(g+F<<2)))
	if G == 0 {
		goto c
	}
	s = 2
	t = G
	n = F
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == t&-2 {
		goto S
	}
T:
	H = (s + n) & E
	I = *(*int32)(unsafe.Add(a, uint32(g+H<<2)))
	if I != 0 {
		s = s + 1
		t = I
		n = H
		goto R
	}
	goto c
N:
	C = int32(1) << (uint(B) % 32)
	goto O
e:
	if uint32(J) <= 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r+K<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Z
	if f&i == 0 {
		goto U
	}
	L = 8628478
V:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	N = e + 32
	aa = m.G0
	O = 16
	u = aa - O
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	m.StepsLeft = b - 1
	ab = Fn5133(m, 8606516, N)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + O
	h = ab
	goto d
P:
	X = *(*int32)(unsafe.Add(a, uint32(r+l<<3)))
	if X == o {
		J = q
		K = l
		goto e
	}
	goto Q
S:
	Y = *(*int32)(unsafe.Add(a, uint32(r+n<<3)))
	if Y == o {
		J = t
		K = n
		goto e
	}
	goto T
U:
	L = 8637602
	goto V
L:
	P = 8637602
	goto M
t:
	R = 8637602
	goto u
}
func Fn7433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, n, v, w, l, i, W, o, j, X, p, x, y, Y, z, A int32
	var Z, aa, ab, e, B, ac, C, D, f, E, ad, ae, F, af, ag, G int32
	var H, I, J, K, g, L, ah, ai, N, O, aj, c, P, ak, al, am int32
	var d, Q, an, ao, ap, R int32
	var q, aq, ar, as, r, S, h, T, U, at, k, au int64
	var s float32
	var t, V float64
	_ = ac
	u = m.G0
	n = u + -64
	m.G0 = n
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	v = base.I32_wrap_i64(int64(uint64(q) >> 1))
	if uint64(q&510) < 238 {
		goto g
	}
	w = v
h:
	switch w&255 - 111 {
	case 0:
		goto i
	default:
	case 8:
		goto j
	case 9:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
a:
	R = 1
q:
	m.G0 = n - -64
	m.StepsLeft = b
	return R
i:
	switch v&255 - 100 {
	case 0:
		goto r
	default:
	case 5, 16:
		goto p
	case 6, 7, 8, 9, 10, 13:
		goto d
	case 11, 14:
		goto s
	case 12, 15:
		goto e
	}
t:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(t, t) != 0 {
		goto u
	}
	V = t
v:
	*(*float64)(unsafe.Add(a, uint32(l3))) = V
	goto a
m:
	s = *(*float32)(unsafe.Add(a, uint32(l1)))
	if base.F32_eq(s, s) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
n:
	l = 0
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = r >> 63
	h = r ^ S - S
	if h == 0 {
		goto x
	}
	ac = base.B2i32(uint64(h) < 4294967296)
	if uint64(h) < 4294967296 {
		goto y
	}
	C = 2
z:
	D = 0
	m.StepsLeft = b - 1
	f = Fn5350(m, l0, C, D, l)
	a = m.M
	b = m.StepsLeft
	if f == D {
		K = l
		goto A
	}
	E = f + 8
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(ae) < 3 {
		goto B
	}
	F = ad
C:
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(h)
	if uint64(h) < 4294967296 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(ag) < 3 {
		goto E
	}
	G = af
F:
	H = G
	I = base.I32_wrap_i64(int64(uint64(h) >> 32))
	J = f
G:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	K = J
A:
	g = K
f:
	L = 0
	if base.B2i32(g == L)|base.B2i32(0 <= r) == L {
		goto H
	}
	if g == 0 {
		R = l
		goto q
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(g) | -493921239040
	goto a
o:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = as | -541165879296
	goto a
j:
	ar = int64(*(*int16)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ar&4294967295 | -541165879296
	goto a
k:
	aq = int64(*(*int8)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aq&4294967295 | -541165879296
	goto a
g:
	w = 111
	goto h
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1313)))
	if uint32(l) < uint32(W) {
		goto J
	}
	m.StepsLeft = b - 1
	ab = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = ab
c:
	if e == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	B = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(B))
	H = e
	I = B
	J = e
	goto G
J:
	o = i + 1424
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	x = p + 24
	if !(uint32(x) <= uint32(X)) {
		m.StepsLeft = b - 1
		aa = Fn3395(m, l0, 1, 42, 16, o)
		a = m.M
		b = m.StepsLeft
		e = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	y = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = o | y
	Y = *(*int32)(unsafe.Add(a, uint32(i)+1440))
	z = Y + y
	*(*int32)(unsafe.Add(a, uint32(i)+1440)) = z
	A = p + 8
	if z != 200 {
		e = A
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1432)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = o
	e = A
	goto c
K:
	g = 0
	goto f
y:
	C = 1
	goto z
B:
	F = E
	goto C
D:
	g = f
	goto f
E:
	G = E
	goto F
H:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = ah | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ai))
	goto I
w:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_promote_f32(s)
	goto a
u:
	V = math.Float64frombits(uint64(0x7ff8000000000000))
	goto v
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto L
	}
	Q = 1
	switch d&(d<<(uint(Q)%32)^-1)&3 - Q {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 25517152 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(d) | -498216206336
	goto a
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aj
	c = *(*int32)(unsafe.Add(a, uint32(u+-40)))
	if c == 0 {
		k = -532575944704
		goto b
	}
	P = 1
	switch c&(c<<(uint(P)%32)^-1)&3 - P {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 25517152 {
		goto T
	}
	k = base.I64_extend_i32_u(c) | -498216206336
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
	goto a
e:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	if T == 0 {
		goto U
	}
	U = T | -498216206336
V:
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	goto a
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>9)))+15)))
	O = 2
	if uint32(N-O) < uint32(O) {
		goto d
	}
	switch N {
	case 0:
	case 1:
		goto e
	default:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
U:
	U = -532575944704
	goto V
Q:
	k = base.I64_extend_i32_u(c&-2147483648|int32(uint32(c)>>1)) | -541165879296
	goto b
R:
	k = base.I64_extend_i32_u(c&-4) | -489626271744
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
T:
	at = *(*int64)(unsafe.Add(a, uint32(c+16)))
	k = at
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -532575944704
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(d&-2147483648|int32(uint32(d)>>1)) | -541165879296
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(d&-4) | -489626271744
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
P:
	au = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = au
	goto a
}
func Fn7454(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c, K, L, d, e, f, N, g, O, P, h, i, Q, j, k int32
	var R, l, n, o, S, p, q, r, T, s, t, U, u, v, V, w int32
	var x, W, y, z, A, X, B, C, Y, D, E, Z, F, aa, G, ab int32
	var ac, H, ad int32
	var I, J int64
	b = base.I32_wrap_i64(l1)
	c = 3
	K = b & c
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	L = int32(uint32(b)>>2) & c
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(L)
	d = 4
	e = int32(uint32(b)>>(uint(d)%32)) & 7
	if e == d {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	} else {
		f = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(f)
		N = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(f)
	}
	g = int32(uint32(b)>>7) & 3
	if g == 2 {
		O = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(O)
	} else {
		P = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(P)
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(base.B2i32(g != 0))
	}
	h = int32(uint32(b)>>9) & 7
	if h == 4 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	} else {
		i = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(i)
		Q = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(Q)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
		*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(i)
	}
	j = int32(uint32(b)>>12) & 7
	if j == 4 {
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	} else {
		k = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+29)) = uint16(k)
		R = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(R)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(k)
	}
	l = 3
	n = int32(uint32(b)>>15) & l
	if n == l {
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	} else {
		o = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(o)
		S = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
		*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(o)
	}
	p = 3
	q = int32(uint32(b)>>17) & p
	if q == p {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
		r = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+45)) = uint16(r)
		T = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(T)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
		*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(r)
	}
	s = int32(uint32(b)>>19) & 3
	if s == 2 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	} else {
		t = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+53)) = uint16(t)
		U = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(U)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
		*(*uint8)(unsafe.Add(a, uint32(l0)+55)) = uint8(t)
	}
	u = int32(uint32(b)>>21) & 7
	if u == 5 {
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	} else {
		v = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+61)) = uint16(v)
		V = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(V)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u
		*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(v)
	}
	w = int32(uint32(b)>>24) & 3
	if w == 2 {
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	} else {
		x = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+69)) = uint16(x)
		W = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(W)
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
		*(*uint8)(unsafe.Add(a, uint32(l0)+71)) = uint8(x)
	}
	y = 3
	z = int32(uint32(b)>>26) & y
	if z == y {
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
	} else {
		A = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+77)) = uint16(A)
		X = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(X)
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z
		*(*uint8)(unsafe.Add(a, uint32(l0)+79)) = uint8(A)
	}
	B = int32(uint32(b)>>28) & 3
	if B == 2 {
		*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	} else {
		C = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+85)) = uint16(C)
		Y = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(Y)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B
		*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(C)
	}
	D = int32(uint32(b) >> 30)
	if D == 2 {
		*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	} else {
		E = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+93)) = uint16(E)
		Z = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(Z)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = D
		*(*uint8)(unsafe.Add(a, uint32(l0)+95)) = uint8(E)
	}
	I = int64(uint64(l1)>>32) & 3
	if I == 2 {
		*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	} else {
		F = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(F)
		aa = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(aa)
		*(*uint32)(unsafe.Add(a, uint32(l0)+96)) = uint32(I)
		*(*uint8)(unsafe.Add(a, uint32(l0)+103)) = uint8(F)
	}
	G = base.I32_wrap_i64(int64(uint64(l1)>>34)) & 3
	if G != 0 {
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(ab)
		*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(G)
	} else {
		ac = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(ac)
	}
	J = int64(uint64(l1)>>36) & 7
	if J == 6 {
		*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 0
		return
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+113)) = uint16(H)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(ad)
	*(*uint32)(unsafe.Add(a, uint32(l0)+108)) = uint32(J)
	*(*uint8)(unsafe.Add(a, uint32(l0)+115)) = uint8(H)
	return
}
func Fn7605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bw, c, bx, by, bz, aq, ar, bA, as, at, bB, bC, bD, au, av int32
	var bE, aw, i, e, ax, ay, N, az, aA, aB, aC, aD, bF, aE, aF, bG int32
	var aG, bH, O, P, d, bI, bJ, bK, aH, bL, n, o, Q, aI, R, bM int32
	var p, S, q, T, bN, r, aJ, bO, aK, bP, U, s, aL, t, u, aM int32
	var aN, V, bQ, v, aO, bR, aP, bS, W, X, bT, w, x, aQ, aR, aS int32
	var bU, aT, Y, Z, j, bV, aU, aa, aV, bW, aW, aX, f, k, aY, aZ int32
	var ab, a0, a1, a2, a3, a4, bX, a5, a6, bY, a7, bZ, ac, ad, b0, b1 int32
	var b2, a8, b3, y, z, ae, a9, af, b4, A, ag, B, ah, b5, C, ba int32
	var b6, bb, b7, ai, D, bc, E, F, bd, be, aj, b8, G, bf, b9, bg int32
	var ca, ak, al, cb, H, I, bh, bi, bj, cc, bk, am, an, l, cd, bl int32
	var ao, ce, bm, bn, bo, cf, bp, cg, g, ch, ci, bq, ap, cj, ck, br int32
	var cl, J, cm, bs, cn, K, co int32
	var cp, L, bt, bu, bv, cq, cr, cs, ct, cu, cv, cw, cx int64
	_ = bE
	h = 0
	bw = m.G0
	c = bw - 208
	m.G0 = c
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int64)(unsafe.Add(a, uint32(bx-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+204)) = uint32(cp)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = by
	m.StepsLeft = b - 1
	bz = Fn10933(m, l0, c+204, 4, 25528072, 25528064)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		ap = h
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ar = 24
	L = *(*int64)(unsafe.Add(a, uint32(aq+ar)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + ar | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	as = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | as
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	at = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	bt = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bD
	bu = -489626271744
	if bt&-4294967296 == -523986010112 {
		goto q
	}
	bv = bt&4294967295 | bu
r:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bv
	au = 11
	av = base.I32_wrap_i64(L)
	bE = base.B2i32(L&-4294967296 == -523986010112)
	if L&-4294967296 == -523986010112 {
		goto s
	}
	aw = av & 3
t:
	switch aw - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		i = 8470871
		e = au
	}
k:
	if uint32(e) <= 2 {
		goto x
	}
	if uint32(e) < 1073741823 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bF + aE
	aF = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aF)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bG - aE
	P = aF
y:
	if P == 0 {
		g = h
		goto c
	}
	d = c + 40
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[10])))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+1888))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aH == bL {
		goto z
	}
	aU = aH
A:
	aa = aU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	if aa == 0 {
		goto B
	}
	aV = 4
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aW = bW + aa<<(uint(aV)%32)
	*(*int32)(unsafe.Add(a, uint32(aW-8))) = bK
	*(*int64)(unsafe.Add(a, uint32(aW-16))) = base.I64_extend_i32_u(P) | -489626271744
	if L&-4294967296 == -523986010112 {
		goto C
	}
	aX = int32(uint32(av)>>2) & 3
D:
	switch aX - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		f = aV
		k = 8492390
	}
l:
	if uint32(f) <= 2 {
		goto H
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bX + a5
	a6 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, a6)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bY - a5
	ad = a6
I:
	if ad == 0 {
		g = h
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+1740))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a8 == b3 {
		goto J
	}
	bl = a8
K:
	ao = bl + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao
	if ao == 0 {
		goto L
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = ce + ao<<4
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(bm-bn))) = b2
	*(*int64)(unsafe.Add(a, uint32(bm-16))) = base.I64_extend_i32_u(ad) | -489626271744
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	cf = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	bp = Fn5438(m, l0, d, c+bn)
	a = m.M
	b = m.StepsLeft
	if bp == bo {
		g = h
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cg-16))) = base.I64_extend_i32_u(bp) | -498216206336
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bq == at {
		ap = g
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	ap = g
j:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	m.G0 = c + 208
	m.StepsLeft = b
	return ap
L:
	bs = 0
	cn = m.G0
	K = cn - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	m.StepsLeft = b - 1
	co = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = co
	base.Wasm_trap_unreachable()
	for {
	}
B:
	br = 0
	cl = m.G0
	J = cl - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	m.StepsLeft = b - 1
	cm = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = cm
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bv = bu
	goto r
u:
	i = 8470859
	e = au
	goto k
w:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8599407
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = 8422196
	e = 4
	goto k
s:
	aw = 0
	goto t
f:
	P = O
	goto y
a:
	m.StepsLeft = b - 1
	bH = Fn5977(m, l0, i, e, 0)
	a = m.M
	b = m.StepsLeft
	O = bH
	goto f
M:
	aG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[65])))
	if aG != 0 {
		O = aG
		goto f
	}
	goto a
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[66])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 1 {
		goto N
	}
	if base.I32_extend8_s(N) < 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[67]))))
	if az == 255 {
		goto a
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if aA < 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[67]))))
	if aB == 255 {
		goto a
	}
	aC = ay + az<<8 + aB<<2
O:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto a
	}
	O = aD
	goto f
N:
	aC = ay + N<<2 + 16384
	goto O
z:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == c+64 {
		goto P
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto Q
	}
	if uint32(o) <= 67108863 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&1 != 0 {
		goto S
	}
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+74)) = uint8(bM)
	j = 0
d:
	if j == 0 {
		g = h
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aU = bV
	goto A
g:
	S = p << 4
	m.StepsLeft = b - 1
	q = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	if c+64 == n {
		goto T
	}
	if q == 0 {
		goto U
	}
	W = n
	X = q
V:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bT == 0 {
		goto W
	}
	w = X
	x = W
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ct
	aQ = 16
	aR = x + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aR) < uint32(aS+bU<<4) {
		w = w + aQ
		x = aR
		goto X
	}
	aT = aS
Y:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	Y = X
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	Z = 1
n:
	j = Z
	goto d
P:
	p = 16
	goto g
Q:
	p = 1
	goto g
R:
	Q = 1
	aI = o << 5
	p = o<<(uint(Q)%32) | base.B2i32(15 < uint32(Q<<(uint(0-base.I32_clz(aI-Q))%32)-aI))
	goto g
S:
	m.StepsLeft = b - 1
	Fn6732(m, R&-2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto d
T:
	if q == 0 {
		goto Z
	}
	U = n
	s = q
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL == 0 {
		Y = s
		goto m
	}
	t = s
	u = U
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cr
	aM = 16
	aN = u + aM
	if uint32(aN) < uint32(U+aL<<4) {
		t = t + aM
		u = aN
		goto ab
	}
	Y = s
	goto m
Z:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&1 == 0 {
		goto ac
	}
	r = 0
	aJ = T & -2
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	m.StepsLeft = b - 1
	aK = Fn5610(m, bO, r, S, r, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == r {
		Z = r
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = bP
	s = aK
	goto aa
ac:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+73)) = uint8(bN)
	j = 0
	goto d
U:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&1 == 0 {
		goto ad
	}
	v = 0
	aO = V & -2
	bR = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	m.StepsLeft = b - 1
	aP = Fn5610(m, bR, v, S, v, aO)
	a = m.M
	b = m.StepsLeft
	if aP == v {
		Z = v
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = bS
	X = aP
	goto V
ad:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+73)) = uint8(bQ)
	j = 0
	goto d
W:
	aT = W
	goto Y
E:
	f = 5
	k = 8408969
	goto l
G:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8601068
	base.Wasm_trap_unreachable()
	for {
	}
F:
	f = 6
	k = 8401855
	goto l
C:
	aX = 0
	goto D
h:
	ad = ac
	goto I
b:
	m.StepsLeft = b - 1
	bZ = Fn5977(m, l0, k, f, 0)
	a = m.M
	b = m.StepsLeft
	ac = bZ
	goto h
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[65])))
	if a7 != 0 {
		ac = a7
		goto h
	}
	goto b
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f == 1 {
		goto af
	}
	if base.I32_extend8_s(ab) < 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[67]))))
	if a0 == 255 {
		goto b
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if a1 < 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[67]))))
	if a2 == 255 {
		goto b
	}
	a3 = aZ + a0<<8 + a2<<2
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 == 0 {
		goto b
	}
	ac = a4
	goto h
af:
	a3 = aZ + ab<<2 + 16384
	goto ag
J:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == c+64 {
		goto ah
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto ai
	}
	if uint32(z) <= 67108863 {
		goto aj
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&1 != 0 {
		goto ak
	}
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+74)) = uint8(b4)
	l = 0
e:
	if l == 0 {
		g = h
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bl = cd
	goto K
i:
	ag = A << 4
	m.StepsLeft = b - 1
	B = Fn1061(m, ag)
	a = m.M
	b = m.StepsLeft
	if c+64 == y {
		goto al
	}
	if B == 0 {
		goto am
	}
	ak = y
	al = B
an:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb == 0 {
		goto ao
	}
	H = al
	I = ak
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(H))) = cx
	bh = 16
	bi = I + bh
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bi) < uint32(bj+cc<<4) {
		H = H + bh
		I = bi
		goto ap
	}
	bk = bj
aq:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	am = al
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	an = 1
p:
	l = an
	goto e
ah:
	A = 16
	goto i
ai:
	A = 1
	goto i
aj:
	ae = 1
	a9 = z << 5
	A = z<<(uint(ae)%32) | base.B2i32(15 < uint32(ae<<(uint(0-base.I32_clz(a9-ae))%32)-a9))
	goto i
ak:
	m.StepsLeft = b - 1
	Fn6732(m, af&-2)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto e
al:
	if B == 0 {
		goto ar
	}
	ai = y
	D = B
as:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc == 0 {
		am = D
		goto o
	}
	E = D
	F = ai
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cv
	bd = 16
	be = F + bd
	if uint32(be) < uint32(ai+bc<<4) {
		E = E + bd
		F = be
		goto at
	}
	am = D
	goto o
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&1 == 0 {
		goto au
	}
	C = 0
	ba = ah & -2
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	m.StepsLeft = b - 1
	bb = Fn5610(m, b6, C, ag, C, ba)
	a = m.M
	b = m.StepsLeft
	if bb == C {
		an = C
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = b7
	D = bb
	goto as
au:
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+73)) = uint8(b5)
	l = 0
	goto e
am:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&1 == 0 {
		goto av
	}
	G = 0
	bf = aj & -2
	b9 = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	m.StepsLeft = b - 1
	bg = Fn5610(m, b9, G, ag, G, bf)
	a = m.M
	b = m.StepsLeft
	if bg == G {
		an = G
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = ca
	al = bg
	goto an
av:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+73)) = uint8(b8)
	l = 0
	goto e
ao:
	bk = ak
	goto aq
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, d, aY, K, aZ, ai, a0, aj, ak, al, a1, a2, a3, am, a4, an int32
	var ao, ap, a5, a6, h, o, L, a7, c, a8, e, a9, ba, bb, bc, bd int32
	var p, q, g, N, f, be, bf, bg, bh, x, aq, ar, r, E, bi, as int32
	var bj, at, bk, bl, au, bm, av, O, P, Q, aw, ax, ay, az, bn, R int32
	var bo, aA, bp, bq, aB, S, T, U, aC, aD, aE, aF, F, y, aG, i int32
	var aH, br, s, j, G, bs, V, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, W, X, bD, z, bE, bF, aI, A, bG, t, k, H, bH, Y, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, Z, aa, bS, B, bT, bU, bV int32
	var u, l, I, bW, ab, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, ac int32
	var ad, b7, C, b8, b9, aJ, ca, cb, aK, aL, aM, cc, aN, aO, aP, aQ int32
	var aR, v, cd, w, n, J, ce, ae, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, af, ag, cp, D, cq, cr, cs, ct, cu, cv, cw, ah, aS, cx int32
	var cy, aT int32
	var cz, cA, aU, cB, cC, cD, cE, aV, aW int64
	aX = m.G0
	d = aX - 32
	m.G0 = d
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	if (cz|34359738368)&-4294967296 != -489626271744 {
		goto n
	}
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if cA<<32 != -523986010112 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aU&-4294967296 != -489626271744 {
		goto j
	}
	K = base.I32_wrap_i64(aU)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aZ&16 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ai = Fn5955(m, K, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if ai != 0 {
		goto j
	}
	aS = 0
u:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	aT = aS
v:
	m.G0 = d + 32
	m.StepsLeft = b
	return aT
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	h = *(*int32)(unsafe.Add(a, uint32(a6+56)))
	o = h + 936
	L = d + 12
	a7 = m.G0
	c = a7 - 48
	m.G0 = c
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, e+2, a9)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(h+944))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e+10))))
	cB = *(*int64)(unsafe.Add(a, uint32(o)))
	cC = *(*int64)(unsafe.Add(a, uint32(e)+2))
	if base.B2i32(base.I64_extend_i32_u(ba^bb)&65535|(cB^cC) == 0) == 0 {
		goto w
	}
x:
	m.G0 = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(o)+44))
	N = 0
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(g == N)|base.B2i32(f == N) == N {
		goto y
	}
	if g|f == 0 {
		goto k
	}
l:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	i = h + 980
	aH = c + 20
	br = m.G0
	s = br - 16
	m.G0 = s
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == aG {
		goto e
	}
	G = j & -1048576
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if bs != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(G)+32))
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if bt == 0 {
		goto e
	}
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bu)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if bv == 1 {
		goto z
	}
A:
	bA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bA, j, bC)
	a = m.M
	b = m.StepsLeft
e:
	W = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if X == 0 {
		goto o
	}
	if j != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, X, X+32, s+8, 28)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = s + 16
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI
	A = h + 984
	bG = m.G0
	t = bG - 16
	m.G0 = t
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	if k == aI {
		goto f
	}
	H = k & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if bI == 0 {
		goto f
	}
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bJ)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if bK == 1 {
		goto D
	}
E:
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bP, k, bR)
	a = m.M
	b = m.StepsLeft
f:
	Z = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if Z == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if aa == 0 {
		goto p
	}
	if k != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = A
	m.StepsLeft = b - 1
	Fn1422(m, aa, aa+128, t+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
	bV = m.G0
	u = bV - 16
	m.G0 = u
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto g
	}
	I = l & -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if bW != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I)+32))
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)+8))))
	if bX == 0 {
		goto g
	}
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bY)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if bZ == 1 {
		goto H
	}
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, b4, l, b6)
	a = m.M
	b = m.StepsLeft
g:
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if ad == 0 {
		goto q
	}
	if l != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, ad, ad+32, u+8, 28)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = u + 16
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if aJ != 0 {
		ah = aJ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	if aV == 0 {
		goto L
	}
	aW = aV | -489626271744
M:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cb = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	aK = Fn6851(m, l0, 25532888, 8637760, c+20)
	a = m.M
	b = m.StepsLeft
	aL = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aM
	if aK != 0 {
		goto N
	}
	aP = aM
	aQ = aL
O:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
P:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	ah = 0
r:
	m.G0 = c + 48
	aS = ah
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	a0 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	aj = Fn6851(m, l0, 25532888, 8637760, d+4)
	a = m.M
	b = m.StepsLeft
	ak = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	if aj != 0 {
		goto Q
	}
	an = al
	ao = ak
	ap = 0
R:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	aT = ap
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	goto j
Q:
	m.StepsLeft = b - 1
	a1 = Fn7686(m, l0, d+28, l1, l2)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a1 != 0 {
		goto S
	}
	am = 0
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = a4
	ao = a2
	ap = am
	goto R
S:
	am = a3
	goto T
w:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(bc)
	cD = *(*int64)(unsafe.Add(a, uint32(e)+2))
	*(*int64)(unsafe.Add(a, uint32(o))) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(o)+10)) = cE
	bd = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(bd)
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	q = e + 12
	m.StepsLeft = b - 1
	Fn2303(m, h+972, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn1585(m, h+976, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn2303(m, h+980, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn1585(m, h+984, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn2303(m, h+988, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn1585(m, h+992, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn1585(m, h+996, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	m.StepsLeft = b - 1
	Fn1585(m, o - -64, q)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	if g == f {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if be != bf {
		goto l
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bg&8 != 0 {
		goto U
	}
V:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = 1024
	ar = x & aq
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E&aq == 0 {
		goto W
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto X
	}
	R = bn
Y:
	if ar != 0 {
		goto Z
	}
	if r == 0 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x&64 != 0 {
		goto ab
	}
	aB = bq
ac:
	S = aB
	T = r - 1
	U = R
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aE = base.B2i32(aC == aD)
	if aC != aD {
		F = aE
		goto m
	}
	aF = 1
	if T != 0 {
		S = S + 2
		T = T - aF
		U = U + aF
		goto ad
	}
	F = aE
m:
	y = F
i:
	if y == 0 {
		goto l
	}
	goto k
U:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bh&8 != 0 {
		goto l
	}
	goto V
W:
	if ar == 0 {
		goto ae
	}
	if r == 0 {
		goto af
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x&64 != 0 {
		goto ag
	}
	au = bl
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto ai
	}
	av = bm
aj:
	O = av
	P = r - 1
	Q = au
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ay = base.B2i32(aw == ax)
	if aw != ax {
		F = ay
		goto m
	}
	az = 1
	if P != 0 {
		O = O + 2
		P = P - az
		Q = Q + az
		goto ak
	}
	F = ay
	goto m
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto al
	}
	as = bi
am:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x&64 != 0 {
		goto an
	}
	at = bj
ao:
	m.StepsLeft = b - 1
	bk = Fn1011(m, as, at, r<<1)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(bk == 0)
	goto i
al:
	as = g + 8
	goto am
an:
	at = f + 8
	goto ao
af:
	y = 1
	goto i
ag:
	au = f + 8
	goto ah
ai:
	av = g + 8
	goto aj
X:
	R = g + 8
	goto Y
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x&64 != 0 {
		goto ap
	}
	aA = bo
aq:
	m.StepsLeft = b - 1
	bp = Fn1011(m, R, aA, r)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(bp == 0)
	goto i
ap:
	aA = f + 8
	goto aq
aa:
	y = 1
	goto i
ab:
	aB = f + 8
	goto ac
z:
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+68))
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by+172)))
	if bx != bz {
		goto e
	}
	goto A
o:
	if j == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bE != 1 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if i == bF {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1413(m, z+32, s+12)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	bD = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bD != 0 {
		goto a
	}
	goto C
ar:
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = 0
	goto a
D:
	bL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN+172)))
	if bM != bO {
		goto f
	}
	goto E
p:
	if k == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if B == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if bT != 1 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if A == bU {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1413(m, B+128, t+12)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	bS = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if bS != 0 {
		goto b
	}
	goto G
as:
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = 0
	goto b
H:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+68))
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+172)))
	if b1 != b3 {
		goto g
	}
	goto I
q:
	if l == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if b8 != 1 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if i == b9 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1413(m, C+32, u+12)
	a = m.M
	b = m.StepsLeft
	goto c
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if b7 != 0 {
		goto c
	}
	goto K
at:
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = 0
	goto c
L:
	aW = -523986010112
	goto M
au:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aR == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	v = h + 984
	cd = m.G0
	w = cd - 16
	m.G0 = w
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	if n == 0 {
		goto h
	}
	J = n & -1048576
	ce = *(*int32)(unsafe.Add(a, uint32(J)))
	if ce != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+32))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cf == 0 {
		goto h
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(cg)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto h
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if ch == 1 {
		goto av
	}
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cm, n, co)
	a = m.M
	b = m.StepsLeft
h:
	af = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if ag == 0 {
		goto s
	}
	if n != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	m.StepsLeft = b - 1
	Fn1422(m, ag, ag+128, w+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = w + 16
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = cu
	goto r
N:
	m.StepsLeft = b - 1
	cc = Fn7686(m, l0, c+44, c+8, 8637704)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cc != 0 {
		goto au
	}
	aP = aO
	aQ = aN
	goto O
av:
	ci = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+68))
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck+172)))
	if cj != cl {
		goto h
	}
	goto aw
s:
	if n == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if cq != 1 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)+156))
	if v == cr {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1413(m, D+128, w+12)
	a = m.M
	b = m.StepsLeft
	goto d
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if cp != 0 {
		goto d
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = 0
	goto d
}
func Fn7775(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, bl, b, bm, h, bn, bo, bp, L, bq, e, br, bs, bt, bu, bv int32
	var bw, bx, by, al, bz, am, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, l, N, bM, O, bN, an, ao, bO, bP, bQ, ap, bR, P, bS int32
	var n, Q, bT, bU, bV, bW, bX, aq, x, ar, bY, bZ, as, at, au, b0 int32
	var av, b1, b2, b3, aw, ax, ay, R, b4, b5, az, aA, aB, b6, b7, d int32
	var aC, b8, S, y, b9, aD, ca, cb, cc, cd, ce, cf, T, cg, ch, ci int32
	var aE, cj, ck, cl, cm, cn, co, cp, aF, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, aG, cz, U, cA, cB, aH, aI, cC, cD, cE, cF, z, cG, t int32
	var j, E, cH, V, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, W, X int32
	var cS, A, cT, cU, cV, cW, aJ, cX, cY, aK, aL, aM, aN, cZ, F, c0 int32
	var o, Y, aO, aP, c1, k, aQ, p, q, aR, aS, aT, c2, c3, aU, Z int32
	var c4, c5, c6, aV, aW, aX, aY, c7, aZ, c8, c9, da, G, db, dc, dd int32
	var a0, a1, i, de, df, a2, a3, B, a4, a5, C, H, dg, aa, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, f, a6, u, a7, dr, ds, a8, ab int32
	var ac, ad, a9, dt, du, dv, dw, dx, dy, v, ba, D, I, dz, ae, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, g, bb, w, bc, dK, dL, bd int32
	var af, ag, ah, be, dM, dN, dO, dP, dQ, dR, dS, dT, J, dU, dV, dW int32
	var dX int32
	var dY, bf, ai, dZ, r, s, d0, bg, aj, bh, bi, bj, d1, bk, ak int64
	K = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int64)(unsafe.Add(a, uint32(bm-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(dY)
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bp != 0 {
		goto z
	}
	L = 8637704
A:
	bf = *(*int64)(unsafe.Add(a, uint32(L)))
	if bf&-4294967296 == -489626271744 {
		goto B
	}
	bq = m.G0
	e = bq - 16
	m.G0 = e
	ai = *(*int64)(unsafe.Add(a, uint32(L)))
	if ai&-4294967296 == -498216206336 {
		goto C
	}
	r = ai
D:
	s = r & -4294967296
	if s != -541165879296 {
		goto E
	}
	m.StepsLeft = c - 1
	bv = Fn1778(m, l0, base.I32_wrap_i64(r), 0)
	a = m.M
	c = m.StepsLeft
	l = bv
a:
	m.G0 = e + 16
	N = l
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	if N == 0 {
		J = K
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+72))
	an = *(*int32)(unsafe.Add(a, uint32(bN+56)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+824))
	if ao != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	bP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	bR = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
	P = b - -64
	bS = m.G0
	n = bS - 16
	m.G0 = n
	Q = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if Q == ap {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+56)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if Q != bW {
		goto m
	}
	m.StepsLeft = c - 1
	bX = Fn5435(m, l0, P)
	a = m.M
	c = m.StepsLeft
	R = bX
H:
	m.G0 = n + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if R != 0 {
		goto I
	}
	aH = az
	aI = h
J:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	J = K
i:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	m.G0 = b + 80
	m.StepsLeft = c
	return J
z:
	L = bo
	goto A
B:
	N = base.I32_wrap_i64(bf)
	goto F
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[10])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+1300))
	l = bL
	goto a
L:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	l = 0
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	m.StepsLeft = c - 1
	bs = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if bs == 0 {
		goto L
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	r = dZ
	goto D
M:
	if uint64(r) <= 18446743528248705023 {
		goto N
	}
	if s <= -493921239041 {
		goto O
	}
	if s != -493921239040 {
		goto P
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bA
	m.StepsLeft = c - 1
	bB = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	l = bB
	goto a
E:
	if s != -489626271744 {
		goto M
	}
	l = base.I32_wrap_i64(r)
	goto a
N:
	m.StepsLeft = c - 1
	bw = Fn1790(m, l0, base.F64_reinterpret_i64(r), 10)
	a = m.M
	c = m.StepsLeft
	l = bw
	goto a
n:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[10])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+2112))
	l = bG
	goto a
O:
	if s == -532575944704 {
		goto K
	}
	if s != -515396075520 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
	if base.I32_wrap_i64(r) != 0 {
		goto Q
	}
	al = 544
R:
	bz = *(*int32)(unsafe.Add(a, uint32(by+al)))
	l = bz
	goto a
Q:
	al = 1876
	goto R
P:
	if s != -485331304448 {
		goto n
	}
	am = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, am)
	a = m.M
	c = m.StepsLeft
	l = am
	goto a
S:
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0 | -498216206336
	B = 0
	a4 = b - -64
	a5 = i + 16
	bg = *(*int64)(unsafe.Add(a, uint32(a5)))
	if uint64(bg) < 18446743571198377984 {
		goto f
	}
	C = base.I32_wrap_i64(bg)
	H = C & -1048576
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if dg != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(H)+32))
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if dh == 0 {
		goto f
	}
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(di)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto f
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if dj == 1 {
		goto T
	}
U:
	do = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, do, C, dq)
	a = m.M
	c = m.StepsLeft
f:
	aj = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = aj
	if uint64(aj) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj)&-1048576)))
	if f == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if a6 != i {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(B) < uint32(u) {
		goto V
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a8 = ds + u
	if uint32(a8) < uint32(B) {
		goto j
	}
	ab = 1
	ac = a8
W:
	if uint32(B) < uint32(u) {
		goto X
	}
	ad = u
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ad
	if uint32(ab) < uint32(ac) {
		goto Z
	}
	a9 = ab
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a9 - ad
ab:
	bh = -541165879296
	dy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int64)(unsafe.Add(a, uint32(dy+24)))
	if bi&-4294967296 == -523986010112 {
		goto ac
	}
	bj = base.I64_extend8_s(bi)&4294967295 | bh
ad:
	*(*int64)(unsafe.Add(a, uint32(i+48))) = bj
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1 | -489626271744
	v = 1
	ba = i + 24
	bk = *(*int64)(unsafe.Add(a, uint32(ba)))
	if uint64(bk) < 18446743571198377984 {
		goto g
	}
	D = base.I32_wrap_i64(bk)
	I = D & -1048576
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if dz != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+32))
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if dA == 0 {
		goto g
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(dB)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto g
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if dC == 1 {
		goto ae
	}
af:
	dH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, dH, D, dJ)
	a = m.M
	c = m.StepsLeft
g:
	ak = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = ak
	if uint64(ak) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)&-1048576)))
	if g == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bb != i {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(v) < uint32(w) {
		goto ag
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bd = dL + w
	if uint32(bd) < uint32(v) {
		goto k
	}
	af = 2
	ag = bd
ah:
	if uint32(v) < uint32(w) {
		goto ai
	}
	ah = w
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ah
	if uint32(af) < uint32(ag) {
		goto ak
	}
	be = af
al:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = be - ah
am:
	*(*int64)(unsafe.Add(a, uint32(i+40))) = -541165879296
	dR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(dT-16))) = base.I64_extend_i32_u(i) | -498216206336
	J = v
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2
	J = K
	goto i
p:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aN = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cZ = 25532864
	F = b - -64
	c0 = m.G0
	o = c0 - 16
	m.G0 = o
	Y = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aO == aN {
		goto an
	}
	k = aO
ao:
	switch k {
	case 0, 9, 10, 11:
		goto ap
	case 1:
		goto aq
	case 2, 3, 4:
		p = 0
		q = k
		goto b
	case 5, 6, 7:
		goto ar
	default:
	case 13, 14, 15:
		goto as
	case 17, 18, 19:
		goto at
	case 21, 22, 23:
		goto au
	case 25, 26, 27:
		aQ = k
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	aL = b + 36
	goto p
av:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aq == 45 {
		goto aw
	}
	x = aq
ax:
	if base.B2i32(28 <= uint32(x))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(x)%32))&1 == 0) != 0 {
		goto av
	}
	ar = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[70])))
	m.StepsLeft = c - 1
	as = Fn5881(m, l0, 25377512, bY, Q, bZ, ar)
	a = m.M
	c = m.StepsLeft
	at = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = as
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	if as != 0 {
		goto ay
	}
	aw = ar
	ax = au
	ay = at
az:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	R = aw
	goto H
aw:
	x = 2
	goto ax
ay:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	av = 0
	m.StepsLeft = c - 1
	b1 = Fn1633(m, l0, x, base.B2i32(b0 != av), n+12, av)
	a = m.M
	c = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = b1
	ax = b3
	ay = b2
	goto az
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(O)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(cD+56)))
	z = cF + 824
	cG = m.G0
	t = cG - 16
	m.G0 = t
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	if j == 0 {
		goto h
	}
	E = j & -1048576
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if cH != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if cI == 0 {
		goto h
	}
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(cJ)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto h
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if cK == 1 {
		goto aB
	}
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, cP, j, cR)
	a = m.M
	c = m.StepsLeft
h:
	W = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if W == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if X == 0 {
		goto r
	}
	if j != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	m.StepsLeft = c - 1
	Fn1422(m, X, X+128, t+8, 20)
	a = m.M
	c = m.StepsLeft
e:
	m.G0 = t + 16
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	cX = *(*int32)(unsafe.Add(a, uint32(O)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+56)))
	aK = *(*int32)(unsafe.Add(a, uint32(cY)+824))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 28
	if aK == 0 {
		a2 = aJ
		a3 = h
		goto o
	}
	aL = b + 36
	goto p
I:
	aA = 48
	aB = b + aA
	b6 = 25532352
	b7 = m.G0
	d = b7 - aA
	m.G0 = d
	aC = 1
	b8 = *(*int32)(unsafe.Add(a, _consts[71]))
	if b8 == 0 {
		U = aC
		goto s
	}
	S = d + 44
	y = b6
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b9
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aD
	m.StepsLeft = c - 1
	ca = Fn1091(m, l0, d+12, S)
	a = m.M
	c = m.StepsLeft
	if ca != 0 {
		goto aG
	}
aH:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
aI:
	U = 0
s:
	m.G0 = d + 48
	if U != 0 {
		goto aA
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aH = cA
	aI = cB
	goto J
aJ:
	U = aC
	goto s
t:
	aG = y + 20
	cz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cz != 0 {
		y = aG
		goto aF
	}
	goto aJ
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cs
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aF) | -498216206336
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(y+14))))
	m.StepsLeft = c - 1
	cu = Fn6838(m, l0, aB, S, d+24, ct&64511)
	a = m.M
	c = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cu != 0 {
		goto t
	}
	goto aI
aG:
	cb = *(*int32)(unsafe.Add(a, uint32(aB)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+45)))
	if ch == 0 {
		goto aL
	}
aM:
	if cf&-33554432 != -1610612736 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+184))
	if T != cn {
		goto u
	}
v:
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	goto t
u:
	m.StepsLeft = c - 1
	aF = Fn1092(m, l0, y, S)
	a = m.M
	c = m.StepsLeft
	if aF != 0 {
		goto aK
	}
	goto aH
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[10])))
	cj = *(*int32)(unsafe.Add(a, uint32(aE)+1832))
	if T == cj {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aE)+1900))
	if T == ck {
		goto v
	}
	goto aM
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+68))
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN+172)))
	if cM != cO {
		goto h
	}
	goto aC
r:
	if j == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if cT != 1 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if z == cU {
		goto aN
	}
	m.StepsLeft = c - 1
	Fn1413(m, A+128, t+12)
	a = m.M
	c = m.StepsLeft
	goto e
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if cS != 0 {
		goto e
	}
	goto aE
aN:
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 0
	goto e
aO:
	if i != 0 {
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = df
	a3 = de
	goto o
b:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[72]))
	if aS == aR {
		Z = aR
		goto w
	}
	aT = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if c2 == aT {
		Z = aT
		goto w
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if c3&128 != 0 {
		goto aP
	}
	aU = 1
aQ:
	Z = aU
w:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = c - 1
	aV = Fn5881(m, l0, cZ, c4, c5, p, c6)
	a = m.M
	c = m.StepsLeft
	aW = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aX
	if aV != 0 {
		goto aR
	}
	a0 = aX
	a1 = aW
	i = aM
aS:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	m.G0 = o + 16
	goto aO
ar:
	p = 2
	q = k
	goto b
q:
	p = 16
	q = aQ
	goto b
an:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if 16 < uint32(aP) {
		aQ = 25
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[59]))))
	k = c1
	goto ao
au:
	p = 12
	q = k
	goto b
at:
	p = 8
	q = k
	goto b
aq:
	p = 7
	q = k
	goto b
as:
	p = 6
	q = k
	goto b
ap:
	p = 4
	q = k
	goto b
aP:
	aU = 2
	goto aQ
aR:
	aY = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c7 != 0 {
		G = aY
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[72]))
	if aZ == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	if c8 == 0 {
		goto x
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if c9&16 == 0 {
		G = aY
		goto l
	}
x:
	if Y == 0 {
		goto aT
	}
	da = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	G = da & 1
l:
	m.StepsLeft = c - 1
	db = Fn1633(m, l0, (q+Z)&255, G, o+12, Y)
	a = m.M
	c = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a0 = dd
	a1 = dc
	i = db
	goto aS
aT:
	G = 0
	goto l
T:
	dk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+68))
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm+172)))
	if dl != dn {
		goto f
	}
	goto U
aU:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ab
j:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dt != 1 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if du != 0 {
		goto c
	}
	if a6 != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = i
	dw = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dw) < uint32(dx) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto c
V:
	a7 = 1
	if uint32(a7) < uint32(u) {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ab = a7
	ac = dr + u
	goto W
X:
	ad = B
	goto Y
Z:
	a9 = ac
	goto aa
aV:
	m.StepsLeft = c - 1
	dv = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if dv == 0 {
		goto aU
	}
	goto aW
ac:
	bj = bh
	goto ad
ae:
	dD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+68))
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF+172)))
	if dE != dG {
		goto g
	}
	goto af
aX:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto am
k:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dM != 1 {
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dN != 0 {
		goto d
	}
	if bb != 0 {
		goto aY
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = i
	dP = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dP) < uint32(dQ) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ag:
	bc = 2
	if uint32(bc) < uint32(w) {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+196))
	af = bc
	ag = dK + w
	goto ah
ai:
	ah = v
	goto aj
ak:
	be = ag
	goto al
aY:
	m.StepsLeft = c - 1
	dO = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if dO == 0 {
		goto aX
	}
	goto y
	goto y
}
func Fn7794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, v, w, B, aa, C, ab, D, ac, d, ad, ae, af, h int32
	var E, i, F, o, G, p, q, ag, j, H, x, ah, r, y, I, J int32
	var K, ai, aj, L, ak, al, am, an, ao, ap, aq, ar, as, at, N, e int32
	var l, f, O, au, av, aw, ax, P, z, Q, ay, R, S, T, az, U int32
	var aA, V, aB, A, aC, aD, aE, aF, aG, W, aH, aI, n, aJ, X, aK int32
	var aL, s int32
	var t, g, u int64
	var k float64
	Y = m.G0
	c = Y - 48
	m.G0 = c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	t = -1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l4)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(l4)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+96)) = int64(-9223372036854775807 - 1)
	switch Z {
	case 0:
		goto g
	case 1:
		d = 2
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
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
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
a:
	ad = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[75])))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))))
	m.StepsLeft = b - 1
	h = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = 10
	goto a
u:
	d = 17
	goto a
t:
	d = 16
	goto a
s:
	d = 3
	goto a
r:
	d = 15
	goto a
q:
	d = 14
	goto a
p:
	d = 12
	goto a
o:
	d = 7
	goto a
n:
	d = 11
	goto a
m:
	d = 1
	goto a
l:
	d = 6
	goto a
k:
	d = 5
	goto a
j:
	d = 9
	goto a
i:
	d = 8
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 256
	w = 1
	B = v << (uint(w) % 32)
	aa = base.B2i32(13 < v)
	if 13 < v {
		goto w
	}
	C = B
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = C | aa
	if l3&1 == 0 {
		goto y
	}
	D = 8448
z:
	if 1 < uint32(l3) {
		s = w
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	*(*float64)(unsafe.Add(a, uint32(l4)+16)) = base.F64_convert_i32_s(ac)
	s = w
	goto b
w:
	C = B - 26
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 257
	*(*float64)(unsafe.Add(a, uint32(l4)+40)) = base.F64_convert_i32_s(ab)
	D = 8449
	goto z
A:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = o >> 31
	if 300001 <= uint32(o^G-G) {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+8, o, ar, as, i)
	a = m.M
	b = m.StepsLeft
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if at == 0 {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto D
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	f = c + 8
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax | 256
	if 3 < uint32(aw) {
		goto E
	}
	P = 0
F:
	z = (av-48)&255 + P + (au-48)&255*10
	Q = z << 1
	ay = base.B2i32(13 < uint32(z))
	if 13 < uint32(z) {
		goto G
	}
	R = Q
H:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = R | ay
	if l3&1 == 0 {
		goto I
	}
J:
	if uint32(l3) <= 1 {
		goto K
	}
L:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = 1
	aH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aG))), base.Ui32(W)))
	if aH == W {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	n = 1
c:
	if i == 0 {
		s = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	X = 1
	aK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aJ))), base.Ui32(X)))
	if aK == X {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	s = n
	goto b
Q:
	F = 4
	m.StepsLeft = b - 1
	Fn193(m, F, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	m.StepsLeft = b - 1
	i = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if i == E {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	goto A
B:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	p = 0
	q = c + 8
	k = base.F64_convert_i32_s(o)
	ag = m.G0
	j = ag - 16
	m.G0 = j
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == p)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == p)|base.F64_ne(k, base.F64_trunc(k))) == p {
		goto R
	}
	al = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if al&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	am = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[27])) = 6
	*(*int64)(unsafe.Add(a, _consts[28])) = 94489280506
	an = 101
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(an)
	*(*int32)(unsafe.Add(a, _consts[30])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[31])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[32])) = 9
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	m.StepsLeft = b - 1
	Fn10886(m, k, j+4)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+ap))) = uint8(aq)
S:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	n = p
	goto c
R:
	H = c + 39
	x = base.I32_trunc_sat_f64_s(k)
	if 0 <= x {
		goto T
	}
	ah = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ah)
	r = 0 - x
	y = c + 9
U:
	I = H - y
	if I <= 9 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	aj = Fn622(m, y, r)
	a = m.M
	b = m.StepsLeft
	L = aj
X:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ak)
	goto S
T:
	r = x
	y = q
	goto U
V:
	J = 1
	K = int32(uint32((32-base.I32_clz(r|J))*1233) >> 12)
	ai = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[34])))
	if I < K-base.B2i32(uint32(r) < uint32(ai))+J {
		L = H
		goto X
	}
	goto W
C:
	N = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, N, 1)
	a = m.M
	b = m.StepsLeft
	n = N
	goto c
D:
	n = 0
	goto c
E:
	P = 13
	goto F
G:
	R = Q - 26
	goto H
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if T != az {
		goto e
	}
	U = 9
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S+U))))
	V = int32(1) << (uint(T) % 32)
	if V&63669 != 0 {
		A = U
		goto f
	}
	if V&1610 != 0 {
		goto Y
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aA != aB {
		goto e
	}
	A = 13
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e+A))))
	*(*float64)(unsafe.Add(a, uint32(l4)+40)) = base.F64_convert_i32_u(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD | 1
	goto J
e:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	A = 13
	goto f
K:
	m.StepsLeft = b - 1
	aE = Fn11149(m, e, 24)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l4)+16)) = base.F64_convert_i32_s(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF | 8192
	goto L
M:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn349(m, aI)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn349(m, aL)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, i, B, C, D, E, F, G, H, c, aF, aG, aH, I, f, d int32
	var j, J, K, L, g, k, aI, q, r, s, h, l, n, N, aJ, O int32
	var P, Q, R, S, o, T, U, t, V, p, W, u, aK, aL, X, Y int32
	var Z, aM, aa, ab, ac, ad, ae, af, aN, v, ag, aO, e, aP, ah, ai int32
	var aj, ak, w, al, x, y, aQ, am, an, ao, ap, aq, aR, ar, as, at int32
	var au, aS, aT, z, av, aU, A, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE int64
	_, _ = aI, aJ
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != i {
		if i < b {
			B = -1
		} else {
			B = 1
		}
		c = B
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if C != D {
			if C < D {
				E = -1
			} else {
				E = 1
			}
			c = E
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			if F == G {
				c = 0
			} else {
				if F < G {
					H = -1
				} else {
					H = 1
				}
				c = H
			}
		}
	}
	if l3&-2 != 2 {
		aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		I = 0
		t = I
		V = aF
		p = aG
		W = aH
		u = I
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if d != j {
			if j < d {
				J = 1
			} else {
				J = -1
			}
			g = J
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			if f == K {
				g = 0
			} else {
				if f < K {
					L = 1
				} else {
					L = -1
				}
				g = L
			}
		}
		k = 0
		aI = base.B2i32(k < g*c)
		if k < g*c {
			q = c
		} else {
			q = k
		}
		r = q + b
		if k < g*c {
			s = c * -12
		} else {
			s = 0
		}
		h = s + d
		if 13 <= h {
			l = r + 1
			n = h - 12
		} else {
			if 0 < h {
				l = r
				n = h
			} else {
				l = r - 1
				n = h + 12
			}
		}
		N = b - i + q
		aJ = base.B2i32(l3 == 3)
		if l3 == 3 {
			O = N * 12
		} else {
			O = 0
		}
		if l < b {
			P = 1
		} else {
			P = -1
		}
		if l != b {
			o = P
		} else {
			if n < d {
				Q = 1
			} else {
				Q = -1
			}
			if d != n {
				o = Q
			} else {
				R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				if f == R {
					o = 0
				} else {
					if f < R {
						S = 1
					} else {
						S = -1
					}
					o = S
				}
			}
		}
		if 0 < o*c {
			T = c
		} else {
			T = 0
		}
		if l3 == 3 {
			U = 0
		} else {
			U = N
		}
		t = d - j + s + O + T
		V = d
		p = f
		W = j
		u = U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aL = base.I32_rem_s(b, int32(100))
	if aL != 0 {
		X = 3
	} else {
		X = 15
	}
	if X&b != 0 {
		Y = 25534656
	} else {
		Y = 25534708
	}
	Z = 4
	aM = *(*int32)(unsafe.Add(a, uint32(V<<2+Y-Z)))
	aa = b - 1969
	ab = base.I32_div_s(aa, Z)
	ac = b - 1601
	ad = 400
	ae = base.I32_div_s(ac, ad)
	af = b - 1901
	aN = base.I32_div_s(af, int32(-100))
	v = 31
	ag = 100
	aO = base.I32_rem_s(af, ag)
	az = base.I64_extend_i32_s(t+W) - 1
	aA = 12
	aB = base.I64_div_s(az, aA)
	aC = az - aB*aA
	aD = aC >> 63
	e = base.I32_wrap_i64(aB + base.I64_extend_i32_u(u+i) + aD)
	aP = base.I32_rem_s(e, ag)
	if aP != 0 {
		ah = 3
	} else {
		ah = 15
	}
	ai = ah & e
	if ai != 0 {
		aj = 25534656
	} else {
		aj = 25534708
	}
	ak = 12
	w = 1
	al = base.I32_wrap_i64(aC) + base.I32_wrap_i64(aD)&ak + w
	if al <= w {
		x = w
	} else {
		x = al
	}
	if 12 <= x {
		y = ak
	} else {
		y = x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aj+y<<2-4)))
	if ai != 0 {
		am = 25534624
	} else {
		am = 25534637
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+y))))
	if p < an {
		ao = p
	} else {
		ao = an
	}
	if p <= 0 {
		ap = 1
	} else {
		ap = ao
	}
	aq = e - 1601
	aR = base.I32_div_s(aq, int32(-400))
	ar = e - 1901
	as = 100
	at = base.I32_div_s(ar, as)
	au = e - 1969
	aS = base.I32_div_s(au, int32(-4))
	aT = base.I32_rem_s(aq, int32(400))
	z = 31
	av = 4
	aU = base.I32_rem_s(au, av)
	A = aK + (aM + (ab + (ae + aN) + (ac-ae*ad)>>(uint(v)%32) + int32(uint32(aO)>>(uint(v)%32)) + (aa-ab<<2)>>(uint(v)%32))) - (aQ + ap) + aR + at + aS + (b-e)*365 + int32(uint32(aT)>>(uint(z)%32)) + (ar-at*as)>>(uint(z)%32) + int32(uint32(aU)>>(uint(z)%32))
	if l3 == av {
		aw = 7
		ax = base.I32_div_s(A, aw)
		ay = A - ax*aw
		aE = base.I64_extend_i32_s(ax)
	} else {
		ay = A
		aE = 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_extend_i32_s(ay)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_s(t)
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_s(u)
	return
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, s, c int32
	var t, k, u, l, v, w, x, y, z, A, B, C, D, h, aw, ax int32
	var e, ay, az, E, F, G, aA, H, I, J, K, aB, L, N, n, O int32
	var aC, P, Q, R, S, T, o, aD, aE, U, V, aF, d, W, X, Y int32
	var aG, Z, aa int32
	var ab, p, ac, ad, ae, q, g, r, aH, af, aI, ag, ah, i, j, aJ int64
	var ai, aK, aL, aM, aN int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = 60
	p = 1000
	ac = base.I64_extend_i32_s(ak-al) + (base.I64_extend_i32_s(am-an)+(base.I64_extend_i32_s(ao-ap)+(base.I64_extend_i32_s(aq-ar)+(base.I64_extend_i32_s(as-at)+base.I64_extend_i32_s(au-av)*ab)*ab)*p)*p)*p
	ad = 1000000000
	ae = base.I64_div_s(ac, ad)
	q = ac - ae*ad
	s = base.I32_wrap_i64(q)
	if q < 0 {
		c = s + 1000000000
	} else {
		c = s
	}
	t = 0
	g = q>>63 + ae
	r = 0
	if g == r {
		k = base.B2i32(t < c) - base.B2i32(c < t)
	} else {
		k = base.B2i32(r < g) - base.B2i32(g < r)
	}
	u = 0
	l = base.B2i32(u < k) - base.B2i32(k < u)
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v != w {
		if v < w {
			x = -1
		} else {
			x = 1
		}
		h = x
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if y != z {
			if y < z {
				A = -1
			} else {
				A = 1
			}
			h = A
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			if B == C {
				h = 0
			} else {
				if B < C {
					D = -1
				} else {
					D = 1
				}
				h = D
			}
		}
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	if h != l {
		d = c
		i = g
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
		e = *(*int32)(unsafe.Add(a, uint32(b)+32))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
		az = base.I32_rem_s(e, int32(100))
		if az != 0 {
			E = 3
		} else {
			E = 15
		}
		if E&e != 0 {
			F = 25534656
		} else {
			F = 25534708
		}
		G = 4
		aA = *(*int32)(unsafe.Add(a, uint32(ay<<2+F-G)))
		H = e - 1601
		I = 400
		J = base.I32_div_s(H, I)
		K = e - 1901
		aB = base.I32_div_s(K, int32(-100))
		L = e - 1969
		N = base.I32_div_s(L, G)
		n = 31
		O = 100
		aC = base.I32_rem_s(K, O)
		P = 2
		af = 86400000
		aI = base.I64_div_u_s(base.I64_extend_i32_s(ax+(l+e*365+aA+J+aB+N)+(H-J*I)>>(uint(n)%32)+int32(uint32(aC)>>(uint(n)%32))+(L-N<<(uint(P)%32))>>(uint(n)%32)-719051)*af+46387767571200000, af)
		Q = 3
		R = base.I32_wrap_i64(aI)<<(uint(P)%32) | Q
		S = 146097
		T = base.I32_div_u_s(R, S)
		ag = base.I64_extend_i32_u(R-T*S|Q) * 2939745
		o = base.I32_wrap_i64(ag)
		aD = base.B2i32(3598247879 < uint32(o))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = T*O + base.I32_wrap_i64(int64(uint64(ag)>>32)) + aD - 1468000
		aE = base.I32_div_u_s(o, int32(11758980))
		U = aE*2141 + 132377
		if 3598247879 < uint32(o) {
			V = -11
		} else {
			V = 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(U)>>16) + V
		aF = base.I32_div_u_s(U&65535, int32(2141))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF + 1
		ah = g + base.I64_extend_i32_s(l*-86400)
		if uint32(c) < 1000000000 {
			d = c
			i = ah
		} else {
			d = c - 1000000000
			i = ah + 1
		}
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	W = 5
	if W <= l4 {
		X = W
	} else {
		X = l4
	}
	m.StepsLeft = f - 1
	Y = Fn7815(m, l0, l3, l1, b+32, X, b)
	a = m.M
	f = m.StepsLeft
	if Y != 0 {
		if 6 <= l4 {
			aJ = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
			aG = base.B2i32(999999999 < uint32(d))
			if 999999999 < uint32(d) {
				Z = d - 1000000000
			} else {
				Z = d
			}
			aa = Z
			ai = i + base.I64_extend_i32_u(aG) + aJ*86400
		} else {
			aa = d
			ai = i
		}
		aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l5)+24)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l5)+16)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l5))) = aN
		*(*int32)(unsafe.Add(a, uint32(l5)+40)) = aa
		*(*int64)(unsafe.Add(a, uint32(l5)+32)) = ai
	} else {
	}
	m.G0 = b + 48
	m.StepsLeft = f
	return Y
}
func Fn8055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, t, d, u, v, w, x, k, y, n, b, z, A, o, e, B int32
	var C, D, E, F, G, H, I, J, K, L, p, f, N, O, P, Q int32
	var R, S, T, U, V, q, W, r, h, X, Y, Z, aa, ab, ac, ad int32
	var ae, s, g, af, ag, ah, ai, aj, ak, al, am, l, j, an, ao int32
	var ap, aq int64
	i = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	m.StepsLeft = c - 1
	x = Fn8046(m, l0, l1, w+344, d+28)
	a = m.M
	c = m.StepsLeft
	if x == i {
		j = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y&16 == 0 {
		goto d
	}
	b = k
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch z - 5 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 5:
		goto i
	}
a:
	m.StepsLeft = c - 1
	l = Fn5450(m, l0, b, 34)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 8472515
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, d, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	j = i
b:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = d + 32
	m.StepsLeft = c
	return j
c:
	j = 1
	goto b
d:
	m.StepsLeft = c - 1
	n = Fn5955(m, k, l0)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		j = i
		goto b
	}
	b = n
	goto e
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&64 != 0 {
		goto j
	}
	g = ae
k:
	if s&1024 == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if al^1701471602|(am^29795) != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto c
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&64 != 0 {
		goto n
	}
	h = W
o:
	if r&1024 == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if ac^1702125932|(ad^114) != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&64 != 0 {
		goto r
	}
	f = L
s:
	if p&1024 == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f+3)))
	if U^1819435365|(V^1919248748) != 0 {
		goto a
	}
u:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	j = q
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&64 != 0 {
		goto v
	}
	e = A
w:
	if o&1024 == 0 {
		goto x
	}
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(e+8))))
	if ap^7091327050118426467|(aq^25964) != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
v:
	e = b + 8
	goto w
x:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if B != 99 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if C != 111 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if D != 109 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if E != 112 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if F != 97 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if G != 116 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if H != 105 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if I != 98 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if J != 108 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	if K == 101 {
		goto y
	}
	goto a
r:
	f = b + 8
	goto s
t:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if N != 101 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if O != 97 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if P != 114 {
		goto a
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if Q != 108 {
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if R != 105 {
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if S != 101 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if T == 114 {
		goto u
	}
	goto a
n:
	h = b + 8
	goto o
p:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if X != 108 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if Y != 97 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if Z != 116 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if aa != 101 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if ab == 114 {
		goto q
	}
	goto a
j:
	g = b + 8
	goto k
l:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if af != 114 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if ag != 101 {
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ah != 106 {
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if ai != 101 {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if aj != 99 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if ak == 116 {
		goto m
	}
	goto a
	goto a
}
func Fn8059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, R, b, S, s, T, U, V, k, W, X, Y, t, Z, aa, u int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, l, ak, al, am, v, an, ao int32
	var w, x, ap, aq, ar, h, y, as, at, z, au, av, d, aw, i, A int32
	var B, ax, ay, az, aA, o, aB, C, D, j, E, p, aC, g, F, aD int32
	var G, H, I, aE, n, q, J, K, L, aF, aG, N, O, P, r, aH int32
	var Q, aI, f int32
	e = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 68
	s = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	m.StepsLeft = c - 1
	V = Fn8046(m, l0, l2, U+992, b+76)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	f = e
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	m.StepsLeft = c - 1
	ae = Fn8042(m, l0, l2, b+60)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	m.StepsLeft = c - 1
	af = Fn8050(m, l0, l2, b+56)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	m.StepsLeft = c - 1
	aj = Fn8046(m, l0, l2, ai+1688, b+76)
	a = m.M
	c = m.StepsLeft
	if aj != 0 {
		goto k
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	f = e
	goto a
c:
	m.StepsLeft = c - 1
	ab = Fn8047(m, l0, u, 1, b - -64)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ab == 0 {
		f = e
		goto a
	}
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y&16 != 0 {
		u = k
		goto c
	}
	m.StepsLeft = c - 1
	t = Fn5955(m, k, l0)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		u = t
		goto c
	}
	goto j
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(h) < 2 {
		goto e
	}
	if 4 <= uint32(l3) {
		goto n
	}
	y = l3 << 2
	as = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	if as <= h {
		goto o
	}
p:
	z = h - 2
	if 10 <= uint32(z) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8422349
	au = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+32, 1)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
f:
	x = 0
	m.StepsLeft = c - 1
	ap = Fn8047(m, l0, w, x, b+52)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ap == x {
		f = e
		goto a
	}
	goto d
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am&16 != 0 {
		w = l
		goto f
	}
	m.StepsLeft = c - 1
	v = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		w = v
		goto f
	}
	goto l
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	goto d
g:
	if 6 <= d {
		goto s
	}
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l1 == 0 {
		goto u
	}
	Q = r
v:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l7))) = d
	f = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8591744
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l4 < h {
		goto w
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aw = m.G0
	i = aw - 16
	m.G0 = i
	A = 1
	if d == 0 {
		o = A
		goto h
	}
	if 4 <= uint32(l3) {
		goto x
	}
	B = l3 << 2
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	if ax <= d {
		goto y
	}
z:
	if 12 <= uint32(d) {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, i)
	a = m.M
	c = m.StepsLeft
	o = 0
h:
	m.G0 = i + 16
	if o == 0 {
		f = e
		goto a
	}
	if l4 < d {
		goto B
	}
	if h == 1 {
		goto C
	}
	if h <= d {
		D = h
		goto g
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 722, 0, 1)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
o:
	at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	if h <= at {
		goto e
	}
	goto p
w:
	if !(12 <= uint32(h)) {
		av = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[83])))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8422349
		*(*int32)(unsafe.Add(a, uint32(b))) = av
		m.StepsLeft = c - 1
		Fn11038(m, l0, 723, b, 1)
		a = m.M
		c = m.StepsLeft
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8591744
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	if d <= ay {
		o = A
		goto h
	}
	goto z
B:
	if !(12 <= uint32(d)) {
		aB = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[83])))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8422299
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
		m.StepsLeft = c - 1
		Fn11038(m, l0, 723, b+16, 1)
		a = m.M
		c = m.StepsLeft
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if d < l6 {
		goto D
	}
	C = l6
E:
	D = C
	goto g
D:
	C = d
	goto E
s:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(d) < 9 {
		goto F
	}
	E = 1000
G:
	if d == 6 {
		goto H
	}
	p = E
I:
	aC = m.G0
	g = aC - 32
	m.G0 = g
	F = 1
	if uint64(base.I64_extend_i32_u(j)) <= uint64(base.I64_extend_i32_u(p)-base.I64_extend_i32_u(F)) {
		goto J
	}
K:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	H = g + 27
	I = g + 16
	if j < G {
		goto L
	}
	n = j
	q = I
M:
	J = H - q
	if J <= 9 {
		goto N
	}
O:
	m.StepsLeft = c - 1
	aG = Fn622(m, q, n)
	a = m.M
	c = m.StepsLeft
	N = aG
P:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(g))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, g)
	a = m.M
	c = m.StepsLeft
	P = O
Q:
	m.G0 = g + 32
	if P == 0 {
		f = e
		goto a
	}
	goto t
F:
	E = 60
	goto G
H:
	p = 24
	goto I
J:
	aD = base.I32_rem_u_s(p, j)
	if aD == 0 {
		P = F
		goto Q
	}
	goto K
L:
	aE = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aE)
	n = 0 - j
	q = I | 1
	goto M
N:
	K = 1
	L = int32(uint32((32-base.I32_clz(n|K))*1233) >> 12)
	aF = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[34])))
	if J < L-base.B2i32(uint32(n) < uint32(aF))+K {
		N = H
		goto P
	}
	goto O
u:
	if !(9 <= uint32(r)) {
		aH = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[84])))
		Q = aH
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, as, b, o, at, p, q, au, r, av, j, aw, g, s, t, u int32
	var v, e, w, h, x, y, i, z, A, B, C, D, E, F, ax, G int32
	var f, H, I, J, K, L, N, O, P, k, Q, R, S, T, U, V int64
	var W, l, X, Y, Z, aa, ab, ac, ad, ae int64
	var ay, az, aA, aB, aC, aD, c, aE, af, aF, ag, aG, ah, aH, ai, aI float64
	var aj, aJ, ak, aK, aL, aM, aN, al, am, an, ao, ap, aq, ar float64
	n = 0
	as = m.G0
	b = as - 112
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(o-8)))
	p = 16
	f = *(*int64)(unsafe.Add(a, uint32(at+p)))
	q = b + p
	base.MemoryFill(m, q, n, int32(80))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if au != 0 {
		r = o
	} else {
		r = 8637704
	}
	m.StepsLeft = d - 1
	av = Fn7833(m, l0, r, q)
	a = m.M
	d = m.StepsLeft
	if av != 0 {
		if l1 == 0 {
			ay = *(*float64)(unsafe.Add(a, uint32(b)+88))
			az = *(*float64)(unsafe.Add(a, uint32(b)+80))
			aA = *(*float64)(unsafe.Add(a, uint32(b)+72))
			aB = *(*float64)(unsafe.Add(a, uint32(b)+64))
			aC = *(*float64)(unsafe.Add(a, uint32(b)+56))
			aD = *(*float64)(unsafe.Add(a, uint32(b)+48))
			al = ay
			am = az
			an = aA
			ao = aB
			ap = aC
			aq = aD
		} else {
			c = float64(0)
			aE = *(*float64)(unsafe.Add(a, uint32(b)+88))
			af = base.F64_sub(c, aE)
			*(*float64)(unsafe.Add(a, uint32(b)+88)) = af
			aF = *(*float64)(unsafe.Add(a, uint32(b)+80))
			ag = base.F64_sub(c, aF)
			*(*float64)(unsafe.Add(a, uint32(b)+80)) = ag
			aG = *(*float64)(unsafe.Add(a, uint32(b)+72))
			ah = base.F64_sub(c, aG)
			*(*float64)(unsafe.Add(a, uint32(b)+72)) = ah
			aH = *(*float64)(unsafe.Add(a, uint32(b)+64))
			ai = base.F64_sub(c, aH)
			*(*float64)(unsafe.Add(a, uint32(b)+64)) = ai
			aI = *(*float64)(unsafe.Add(a, uint32(b)+56))
			aj = base.F64_sub(c, aI)
			*(*float64)(unsafe.Add(a, uint32(b)+56)) = aj
			aJ = *(*float64)(unsafe.Add(a, uint32(b)+48))
			ak = base.F64_sub(c, aJ)
			*(*float64)(unsafe.Add(a, uint32(b)+48)) = ak
			aK = *(*float64)(unsafe.Add(a, uint32(b)+40))
			*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_sub(c, aK)
			aL = *(*float64)(unsafe.Add(a, uint32(b)+32))
			*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_sub(c, aL)
			aM = *(*float64)(unsafe.Add(a, uint32(b)+24))
			*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_sub(c, aM)
			aN = *(*float64)(unsafe.Add(a, uint32(b)+16))
			*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_sub(c, aN)
			al = af
			am = ag
			an = ah
			ao = ai
			ap = aj
			aq = ak
		}
		m.StepsLeft = d - 1
		Fn7823(m, b, aq, ap, ao, an, am, al)
		a = m.M
		d = m.StepsLeft
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		H = *(*int64)(unsafe.Add(a, uint32(b)))
		aw = 45
		*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(aw)
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		m.StepsLeft = d - 1
		g = Fn6851(m, l0, 25540560, 8637760, b+96)
		a = m.M
		d = m.StepsLeft
		if g != 0 {
			s = base.I32_wrap_i64(f)
			t = base.B2i32(0 < j) & base.B2i32(H < 0)
			if t != 0 {
				u = j - 1000000000
			} else {
				u = j
			}
			v = s&1023 + u
			e = 1000
			w = base.I32_div_s(v, e)
			h = v - w*e
			x = w + int32(uint32(s)>>10)&1023 + h>>31
			y = base.I32_div_s(x, e)
			i = x - y*e
			if i < 0 {
				z = i + e
			} else {
				z = i
			}
			if h < 0 {
				A = h + 1000
			} else {
				A = h
			}
			I = 20
			B = base.I32_wrap_i64(base.I64_extend_i32_u(i>>31) + (base.I64_extend_i32_u(y) + int64(uint64(f)>>(uint(I)%64))&1023))
			C = 1000
			D = base.I32_div_s(base.I32_extend16_s(B), C)
			E = B - D*C
			J = base.I64_extend16_s(base.I64_extend_i32_u(E)) << (uint(I) % 64)
			F = base.I32_extend16_s(E)
			if F < 0 {
				K = J + 1048576000
			} else {
				K = J
			}
			L = 30
			N = base.I64_extend_i32_s(F>>15) + (base.I64_extend16_s(base.I64_extend_i32_u(D)) + (base.I64_extend_i32_u(t) + (H + int64(uint64(f)>>(uint(L)%64))&63)))
			O = 60
			P = base.I64_div_s(N, O)
			k = N - P*O
			Q = k << (uint(L) % 64)
			if k < 0 {
				R = Q + 64424509440
			} else {
				R = Q
			}
			S = 36
			T = 63
			U = P + int64(uint64(f)>>(uint(S)%64))&T + k>>(uint(T)%64)
			V = 60
			W = base.I64_div_s(U, V)
			l = U - W*V
			X = l << (uint(S) % 64)
			if l < 0 {
				Y = X + 4123168604160
			} else {
				Y = X
			}
			Z = 42
			aa = base.I64_rem_s(W+int64(uint64(f)>>(uint(Z)%64))&31+l>>63, int64(24))
			ab = aa << (uint(Z) % 64)
			if aa < 0 {
				ac = ab + 105553116266496
			} else {
				ac = ab
			}
			ad = base.I64_extend_i32_s(z)<<10 | base.I64_extend_i32_s(A) | K | R | Y | ac
			ar = base.F64_reinterpret_i64(ad)
			if base.F64_ne(ar, ar) != 0 {
				ae = 9221120237041090560
			} else {
				ae = ad
			}
			*(*int64)(unsafe.Add(a, uint32(g+16))) = ae
			ax = *(*int32)(unsafe.Add(a, uint32(l2)))
			*(*int64)(unsafe.Add(a, uint32(ax-16))) = base.I64_extend_i32_u(g) | -498216206336
		} else {
		}
		G = base.B2i32(g != 0)
	} else {
		G = n
	}
	m.G0 = b + 112
	m.StepsLeft = d
	return G
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, d, b, H, I, Z, aa, ab, ac, ad, J, j, K, L, ae, k int32
	var i, N, O, P, Q, R, S, T, U, V, l, W, af, n, g, X int32
	var h, Y, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var f, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, au, av int32
	c = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	H = d + -56
	m.StepsLeft = e - 1
	Fn8313(m, H, l1)
	a = m.M
	e = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I == c {
		goto g
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = I
b:
	m.G0 = b - -64
	m.StepsLeft = e
	return
h:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = Y
	goto b
k:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ac)
	ad = 21536
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ad)
	J = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = j + J
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(L) < uint32(K) {
		goto d
	}
	if uint32(L) <= uint32(j) {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(ae+j))))
	if k == 32 {
		i = H
		goto c
	}
	if k == 84 {
		i = d + -55
		goto c
	}
	if k != 116 {
		i = d + -53
		goto c
	}
	i = d + -54
c:
	N = d + -56
	if i-N == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = e - 1
	Fn8314(m, N, l1)
	a = m.M
	e = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(V) < uint32(l+1) {
		goto l
	}
	if uint32(V) <= uint32(l) {
		goto h
	}
	W = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(af+l))))
	switch n - 43 {
	case 0:
		goto m
	case 1:
		goto e
	case 2:
		goto n
	default:
	}
	if n == 90 {
		g = d + -56
		goto a
	}
	if n != 122 {
		goto e
	}
	g = d + -55
a:
	if g-(d+-56) != 4 {
		goto o
	}
	X = W
p:
	h = 0
	o = h
	p = h
	q = h
	r = X
	s = h
	t = P
	u = Q
	v = R
	w = S
	x = T
	y = U
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
	G = h
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = F
	goto b
d:
	f = 0
	o = f
	p = f
	q = f
	r = J
	s = f
	t = f
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
	G = f
	goto f
o:
	m.StepsLeft = e - 1
	Fn8315(m, d+-56, l1, l2)
	a = m.M
	e = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y != 0 {
		goto j
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	o = ar
	p = as
	q = aq
	r = W
	s = ap
	t = P
	u = Q
	v = R
	w = S
	x = T
	y = U
	z = ai
	A = aj
	B = ak
	C = al
	D = am
	E = an
	F = ao
	G = at
	goto f
l:
	X = 0
	goto p
n:
	g = d + -53
	goto a
m:
	g = d + -54
	goto a
e:
	g = d + -52
	goto a
}
func Fn8279(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var B, b, J, g, j, o, C, t, ag, p, K, D, ah, h, q, L int32
	var u, N, O, P, r, E, v, Q, R, F, S, k, T, l, ai, G int32
	var w, x, U, y, H, V, W, X, Y, i, n, Z, aj, aa, ab, s int32
	var ak, al, am, an, ac, z, I, A, ad, ae, d int32
	var e, af, f int64
	B = 0
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(J+1) <= uint32(b) {
		goto h
	}
	af = e
i:
	d = 0
	f = af
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = J
	o = B
	C = B
	t = B
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(j) < uint32(b) {
		goto k
	}
	goto b
l:
	af = base.I64_extend_i32_u(ae) | base.I64_extend_i32_u(ad)<<32
	goto i
e:
	goto l
d:
	if uint32(i+2) <= uint32(b) {
		j = n
		o = z
		C = I
		t = A
		goto j
	}
	ad = z
	ae = A
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(g+j<<1))))
	if ag != 91 {
		ad = o
		ae = t
		goto e
	}
	if uint32(b) <= uint32(j) {
		goto n
	}
	p = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	K = 0
	D = j + 2
	if uint32(b) < uint32(D) {
		h = p
		q = K
		goto f
	}
	if uint32(b) <= uint32(p) {
		goto b
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(g+p<<1))))
	if ah != 33 {
		h = p
		q = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	h = D
	q = 1
f:
	L = 790
	u = h + 1
	if uint32(b) < uint32(u) {
		d = L
		f = e
		goto a
	}
	if uint32(b) <= uint32(h) {
		goto b
	}
	N = h << 1
	O = g + N
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if base.B2i32(P != 95)&base.B2i32(25 < uint32((P-97)&65535)) != 0 {
		d = L
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	if uint32(b) < uint32(h+2) {
		k = u
		goto g
	}
	r = u
	E = N + (g + 2)
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(b) <= uint32(r) {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	Q = 65535
	R = 0
	if base.B2i32(base.B2i32(uint32((v-97)&Q) < 26)|base.B2i32(uint32((v-48)&Q) < 10)|base.B2i32(v == 95) == R)&base.B2i32(v != 45) == R {
		goto p
	}
	k = r
g:
	T = 794
	l = k + 1
	if uint32(b) < uint32(l) {
		d = T
		f = e
		goto a
	}
	if uint32(b) <= uint32(k) {
		goto b
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g+k<<1))))
	if ai != 61 {
		d = T
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	G = 791
	if uint32(b) <= uint32(l) {
		d = G
		f = e
		goto a
	}
	w = k - h
	x = l
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = b - x
	y = 0
	H = g + x<<1
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	W = 65535
	if base.B2i32(10 <= uint32((V-48)&W))&base.B2i32(25 < uint32((V&-33-65)&W)) != 0 {
		goto s
	}
	X = y + 1
	if U != X {
		y = X
		H = H + 2
		goto r
	}
	Y = U
	i = b
t:
	if Y == 0 {
		d = G
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	n = i + 1
	if uint32(b) < uint32(n) {
		goto u
	}
	if uint32(b) <= uint32(i) {
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g+i<<1))))
	if Z != 45 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	if uint32(n) < uint32(b) {
		x = n
		goto q
	}
	d = G
	f = e
	goto a
n:
	d = 792
	f = e
	goto a
p:
	F = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	S = 2
	if uint32(r+S) <= uint32(b) {
		r = F
		E = E + S
		goto o
	}
	k = F
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	aj = base.B2i32(w == -1)
	aa = b - h
	if base.B2i32(aj == 0)&base.B2i32(uint32(aa) < uint32(w)) != 0 {
		goto m
	}
	if w == -1 {
		goto x
	}
	ab = w
y:
	if ab != 4 {
		goto c
	}
	if g != 0 {
		goto z
	}
	s = 2
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if ak != 117 {
		goto c
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if al != 45 {
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if am != 99 {
		goto c
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if an != 97 {
		goto c
	}
	if o == 0 {
		goto B
	}
	ac = 0
	if (q|C)&1 == ac {
		z = o
		I = ac
		A = t
		goto d
	}
C:
	d = 795
	f = e
	goto a
s:
	Y = y
	i = x + y
	goto t
u:
	d = 793
	f = e
	goto a
v:
	if Z == 93 {
		goto w
	}
	d = 793
	f = e
	goto a
c:
	if q == 0 {
		z = o
		I = C
		A = t
		goto d
	}
	goto C
x:
	ab = aa
	goto y
z:
	s = O
	goto A
B:
	z = i - l
	I = q
	A = l
	goto d
}
func Fn8304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var at, b, j, w, x, y, l, e, g, au, z, A, n, B, av, k int32
	var aw, C, D, ax, E, ay, az, aA, aB, aC, F, c, G, f, H, I int32
	var J, K, aD, aE, aF, L, o, aG, N, O, aH, aI, aJ, P, p, aK int32
	var aL, Q, R, aM, aN, S, q, aO, aP, T, U, aQ, aR, V, r, aS int32
	var aT, W, X, aU, aV, Y, s, aW, Z, aa, aX, aY, ab, ac, aZ, ad int32
	var ae, a0, a1, a2, t, u, af, a3, a4, v, ag, ah, ai, a5, a6, a7 int32
	var aj, ak, a8, a9, al, am, ba, bb, bc, bd, h, be, an, ao, bf, ap int32
	var bg, bh, bi, i, bj, aq, ar, as int32
	var bk, bl int64
	at = m.G0
	b = at - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 55834574849
	j = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 | w
	x = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(y+16)))
	l = base.I32_wrap_i64(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l & 255
	e = l >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = int32(uint32(l)>>(uint(x)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if l2&-3 != w {
		goto d
	}
e:
	m.StepsLeft = d - 1
	Fn8295(m, b+24, b+12)
	a = m.M
	d = m.StepsLeft
f:
	aj = 0
	ak = 24
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(a8+ak)))
	m.StepsLeft = d - 1
	a9 = Fn8299(m, b+ak, bl, l2)
	a = m.M
	d = m.StepsLeft
	if a9 == aj {
		i = aj
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if al == am {
		goto g
	}
	if 1073741823 <= uint32(al-am) {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 1 {
		goto i
	}
	m.StepsLeft = d - 1
	bi = Fn5138(m, b+24, ap, 0)
	a = m.M
	d = m.StepsLeft
	i = bi
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	switch bj - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	m.G0 = b + 144
	m.StepsLeft = d
	return i
l:
	if uint32(e) <= 9999 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9
	if e < 0 {
		goto n
	}
	F = 43
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(F)
	c = b + 24
	G = e >> 31
	f = e ^ G - G
	H = base.I32_div_u_s(f, int32(100000))
	I = H + 48
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aD == 1 {
		goto p
	}
	aE = I & 255
	*(*uint16)(unsafe.Add(a, uint32(K+J<<1))) = uint16(aE)
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = 1
	o = aF + L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	aG = base.I32_div_u_s(f-H*100000, int32(10000))
	N = aG | 48
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aH == L {
		goto r
	}
	aI = N & 255
	*(*uint16)(unsafe.Add(a, uint32(O+o<<1))) = uint16(aI)
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = 1
	p = aJ + P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	aK = base.I32_rem_u_s(f, int32(10000))
	aL = base.I32_div_u_s(aK, int32(1000))
	Q = aL + 48
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aM == P {
		goto t
	}
	*(*uint16)(unsafe.Add(a, uint32(R+p<<1))) = uint16(Q)
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = 1
	q = aN + S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	aO = base.I32_rem_u_s(f, int32(1000))
	aP = base.I32_div_u_s(aO, int32(100))
	T = aP | 48
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aQ == S {
		goto v
	}
	*(*uint16)(unsafe.Add(a, uint32(U+q<<1))) = uint16(T)
w:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = 1
	r = aR + V
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	aS = base.I32_rem_u_s(f, int32(100))
	aT = base.I32_div_u_s(aS, int32(10))
	W = aT | 48
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aU == V {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(X+r<<1))) = uint16(W)
y:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = 1
	s = aV + Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	aW = base.I32_rem_u_s(f, int32(10))
	Z = aW | 48
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aX == Y {
		goto z
	}
	*(*uint16)(unsafe.Add(a, uint32(aa+s<<1))) = uint16(Z)
A:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 1 {
		goto B
	}
	ad = ac
	ae = ab
C:
	a0 = 45
	*(*uint8)(unsafe.Add(a, uint32(ad+ae))) = uint8(a0)
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if 9 < uint32(g) {
		goto E
	}
	u = 48
F:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a3 == 1 {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(af+t<<1))) = uint16(u)
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if uint32(g) < 10 {
		goto I
	}
	ag = g + 246
J:
	ah = ag + 48
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a5 == 1 {
		goto K
	}
	a6 = ah & 255
	*(*uint16)(unsafe.Add(a, uint32(ai+v<<1))) = uint16(a6)
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7 + 1
	goto f
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y+24))))
	if au == 0 {
		goto l
	}
	goto e
B:
	a1 = 45
	*(*uint16)(unsafe.Add(a, uint32(ac+ab<<1))) = uint16(a1)
	goto D
m:
	z = 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = 65535
	n = e & A
	B = 10
	av = base.I32_rem_u_s(n, B)
	k = 48
	aw = av | k
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(aw)
	C = 1000
	D = base.I32_div_u_s(n, C)
	ax = D + k
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ax)
	E = 100
	ay = base.I32_rem_u_s(n, E)
	az = base.I32_div_u_s(ay, B)
	aA = az | k
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(aA)
	aB = base.I32_div_u_s((e-D*C)&A, E)
	aC = aB | k
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aC)
	ad = j
	ae = z
	goto C
n:
	F = 45
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(I)
	goto q
r:
	*(*uint8)(unsafe.Add(a, uint32(o+O))) = uint8(N)
	goto s
t:
	*(*uint8)(unsafe.Add(a, uint32(p+R))) = uint8(Q)
	goto u
v:
	*(*uint8)(unsafe.Add(a, uint32(q+U))) = uint8(T)
	goto w
x:
	*(*uint8)(unsafe.Add(a, uint32(r+X))) = uint8(W)
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(s+aa))) = uint8(Z)
	goto A
E:
	u = 49
	goto F
G:
	*(*uint8)(unsafe.Add(a, uint32(t+af))) = uint8(u)
	goto H
I:
	ag = g
	goto J
K:
	*(*uint8)(unsafe.Add(a, uint32(v+ai))) = uint8(ah)
	goto L
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+448))
	i = bd
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(h)+160))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = be + an
	ao = 0
	m.StepsLeft = d - 1
	Fn11038(m, h, 129, ao, an)
	a = m.M
	d = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(h)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = bf - 1
	i = ao
	goto a
i:
	m.StepsLeft = d - 1
	bh = Fn5137(m, b+24, ap, 0)
	a = m.M
	d = m.StepsLeft
	i = bh
	goto a
c:
	m.StepsLeft = d - 1
	Fn1062(m, as)
	a = m.M
	d = m.StepsLeft
	goto b
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ar == j {
		goto b
	}
	as = ar
	goto c
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq != j {
		as = aq
		goto c
	}
	goto b
	goto b
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var D, E, F, G, H, I, J, K, s, b, g, c, d, e, f, t int32
	var L, N, u, O, P, i, j, Q, R, S, k, T, v, U, V, W int32
	var w, l, X, Y, n, o, Z, aa, ab, ac, ad, ae, x, y, af, p int32
	var ag, ah, ai, z, aj, ak, A, B, al, am, q, C, an, ao, ap, aq int32
	var r int32
	var ar, as int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D|E != 0 {
	} else {
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		if F&1 != 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			m.StepsLeft = h - 1
			H = Fn8692(m, l0, G+l2)
			a = m.M
			h = m.StepsLeft
			if H == 0 {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(l1)))
				J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				s = 1
				b = K
				g = l3
				c = s
				d = s
				e = 0
				f = I
			a:
				for {
					h--
					if h < 0 {
						h = base.StepsOut(m, h)
					}
					switch g & 255 {
					case 0:
						if b < f {
							t = 1
							L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							N = *(*int32)(unsafe.Add(a, uint32(L+c<<2)))
							b = N
							g = t
							c = c + t
							continue
						}
						if f < b {
							u = 2
							O = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(u)%32))))
							g = u
							d = d + 1
							f = O
							continue
						}
						if b == 1114112 {
							break a
						}
						P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
						i = 2
						*(*int32)(unsafe.Add(a, uint32(P+e<<(uint(i)%32)))) = b
						j = 1
						Q = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(i)%32))))
						R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						S = *(*int32)(unsafe.Add(a, uint32(R+c<<(uint(i)%32))))
						b = S
						g = 3
						c = c + j
						d = d + j
						e = e + j
						f = Q
						continue
						break a
					case 1:
						if b < f {
							ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							ad = *(*int32)(unsafe.Add(a, uint32(ac+c<<2)))
							b = ad
							g = 0
							c = c + 1
							continue
						}
						if f < b {
							ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
							x = 2
							*(*int32)(unsafe.Add(a, uint32(ae+e<<(uint(x)%32)))) = f
							y = 1
							af = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(x)%32))))
							g = 3
							d = d + y
							e = e + y
							f = af
							continue
						}
						if b == 1114112 {
							break a
						}
						p = 2
						ag = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(p)%32))))
						ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ai = *(*int32)(unsafe.Add(a, uint32(ah+c<<(uint(p)%32))))
						z = 1
						b = ai
						g = p
						c = c + z
						d = d + z
						f = ag
						continue
						break a
					case 2:
						if f < b {
							aj = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
							g = 0
							d = d + 1
							f = aj
							continue
						}
						if b < f {
							ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
							A = 2
							*(*int32)(unsafe.Add(a, uint32(ak+e<<(uint(A)%32)))) = b
							B = 1
							al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							am = *(*int32)(unsafe.Add(a, uint32(al+c<<(uint(A)%32))))
							b = am
							g = 3
							c = c + B
							e = e + B
							continue
						}
						if b == 1114112 {
							break a
						}
						q = 1
						C = 2
						an = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(C)%32))))
						ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ap = *(*int32)(unsafe.Add(a, uint32(ao+c<<(uint(C)%32))))
						b = ap
						g = q
						c = c + q
						d = d + q
						f = an
						continue
						break a
					case 3:
						if b < f {
							k = 2
							T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
							*(*int32)(unsafe.Add(a, uint32(T+e<<(uint(k)%32)))) = b
							v = 1
							U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							V = *(*int32)(unsafe.Add(a, uint32(U+c<<(uint(k)%32))))
							b = V
							g = k
							c = c + v
							e = e + v
							continue
						}
						if f < b {
							W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
							w = 2
							*(*int32)(unsafe.Add(a, uint32(W+e<<(uint(w)%32)))) = f
							l = 1
							X = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(w)%32))))
							g = l
							d = d + l
							e = e + l
							f = X
							continue
						}
						if b == 1114112 {
							break a
						}
						Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
						n = 2
						*(*int32)(unsafe.Add(a, uint32(Y+e<<(uint(n)%32)))) = b
						o = 1
						Z = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(n)%32))))
						aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ab = *(*int32)(unsafe.Add(a, uint32(aa+c<<(uint(n)%32))))
						b = ab
						g = 0
						c = c + o
						d = d + o
						e = e + o
						f = Z
						continue
						break a
					default:
						continue
					}
					break
				}
				aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				*(*int32)(unsafe.Add(a, uint32(aq+e<<2))) = 1114112
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
				ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				as = *(*int64)(unsafe.Add(a, uint32(l0)+28))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
				*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ar
				r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
				if r == 0 {
				} else {
					if r != 25542640 {
						m.StepsLeft = h - 1
						Fn1062(m, r)
						a = m.M
						h = m.StepsLeft
					} else {
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
				}
			}
		}
	}
	m.StepsLeft = h
	return
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, aC, f, aD, k, d, e, z, s, A, l, S, B, C, n, T int32
	var U, V, W, D, E, F, t, G, X, o, u, aE, Y, p, Z, aF int32
	var aa, v, g, c, H, q, ab, ac, ad, h, ae, af, aG, aH, I, r int32
	var w, ag, aI, ah, ai, aj, i, J, ak, al, aJ, am, an, aK, aL, K int32
	var L, N, ao, ap, aq, ar, aM, as, at, au, O, x, av, aw, aN, ax int32
	var ay, az, P, aA, Q, j, aO, aB, R int32
	y = 0
	aC = m.G0
	f = aC - 160
	m.G0 = f
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = y
	d = f + 80
	e = f
	z = y
	s = y
	A = l0 + aD + l1<<16 + l2&65535
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 12 <= uint32(z) {
		goto i
	}
	if 191 < uint32(l) {
		goto j
	}
	B = int32(uint32(l&240) >> 4)
k:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	C = k + B
	n = l & 15
	if 11 < uint32(n) {
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(C)
	U = 4
	D = C + n
	E = e + U
	F = n
	t = s + 2
	G = d + U
c:
	X = A + 1
	if uint32(t&65535) < 32 {
		k = D
		d = G
		e = E
		z = F
		s = t
		A = X
		goto h
	}
	if uint32(l4) < uint32(l3) {
		R = 1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	u = l0 + 18
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	p = l3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = p << 1 & 62
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(Z+(f+80)))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z+f))))
	if aa == 0 {
		j = o
		goto a
	}
	v = aa
	g = X + aF
	c = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == o {
		goto o
	}
	ah = 1
	ai = g + ah
	aj = v - ah
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(i) < uint32(Y) {
		goto p
	}
	J = i
	ak = aj
	al = ai
q:
	if J == 59 {
		j = c
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != aJ {
		goto b
	}
	P = ak
	aA = al
	Q = c + 1
r:
	if P&65535 != 0 {
		v = P
		g = aA
		c = Q
		goto n
	}
	j = Q
a:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = p
	R = 0
d:
	m.G0 = f + 160
	m.StepsLeft = b
	return R
j:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	V = l&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(V)
	W = 2
	D = k + V
	E = e + W
	F = 0
	t = s + 1
	G = d + W
	goto c
i:
	S = 4
	B = z<<(uint(S)%32)&48 | int32(uint32(l&240)>>(uint(S)%32)) + 12
	goto k
l:
	T = 2
	D = C
	E = e + T
	F = n
	t = s + 1
	G = d + T
	goto c
s:
	R = aB
	goto d
b:
	aB = 1
	if l4 != p {
		p = p + aB
		goto m
	}
	goto s
e:
	P = ay
	aA = az
	Q = ax
	goto r
f:
	O = l0 + aE + as&65535
	x = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av == 0 {
		ax = x
		ay = at
		az = au
		goto e
	}
	aw = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if av == aN {
		O = O + aw
		x = x + aw
		goto t
	}
	goto b
g:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != aM {
		goto b
	}
	ax = c + 1
	ay = aq
	az = ar
	goto e
p:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u+i<<1))))
	if am == 65534 {
		goto u
	}
	K = am
	L = aj
	N = ai
v:
	ao = 65535
	if K&ao != ao {
		as = K
		at = L
		au = N
		goto f
	}
	if i == 59 {
		j = c
		goto a
	}
	ap = i
	aq = L
	ar = N
	goto g
o:
	H = v
	q = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = q + ab
	ad = H - ab
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(Y) <= uint32(h) {
		J = h
		ak = ad
		al = ac
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(u+h<<1))))
	if ae == 65534 {
		goto x
	}
	I = ae
	r = ad
	w = ac
y:
	ag = 65535
	if I&ag != ag {
		as = I
		at = r
		au = w
		goto f
	}
	if h != 59 {
		ap = h
		aq = r
		ar = w
		goto g
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if aI != 65535 {
		goto z
	}
	if r&65535 != 0 {
		H = r
		q = w
		goto w
	}
	j = o
	goto a
x:
	af = 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(u+h<<9+aG<<1))))
	I = aH
	r = H - af
	w = q + af
	goto y
z:
	j = o
	goto a
u:
	an = 2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(u+i<<9+aK<<1))))
	K = aL
	L = v - an
	N = g + an
	goto v
}
func Fn8931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, o, h, p, H, e, I, q, r, ai, aj, s, l, t, ak, c int32
	var al, u, J, f, K, v, w, am, an, x, y, d, z, A, i, L int32
	var ao, N, O, B, P, ap, Q, R, aq, S, T, ar, U, V, W, C int32
	var D, X, as, Y, E, g, Z, at, n, au, aa, av, aw, ab, ax, ay int32
	var ac, j, ad, F, ae, af, az, G, aA, k, aB, aC, aD, ag, aE int32
	_ = aD
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ah {
		goto a
	}
	o = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h < 0 {
		l = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= p {
		c = h
		goto i
	}
	if 1073741823 < p {
		l = o
		goto b
	}
	H = p << 1
	if h < H {
		goto k
	}
	e = h
l:
	if 536870911 < uint32(e) {
		l = o
		goto b
	}
	I = e << 2
	q = 25542640
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == q {
		goto m
	}
	if e == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aj = Fn1064(m, r, I)
	a = m.M
	b = m.StepsLeft
	s = aj
o:
	if s != 0 {
		t = s
		goto c
	}
	l = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
a:
	m.StepsLeft = b
	return
i:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al <= 0 {
		goto p
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ay <= 0 {
		goto a
	}
	ac = 0
	j = ac
	ad = ac
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(F+j)))
	if ae == 0 {
		G = F
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		G = F
		goto j
	}
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = az
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	k = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(j+G))) = k
	ag = ad + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag < aE {
		j = j + 4
		ad = ag
		goto q
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = ak
	goto i
k:
	e = H
	goto l
m:
	if e == 0 {
		t = q
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	s = ai
	goto o
n:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	t = q
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
p:
	if c < 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < c {
		goto t
	}
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= d {
		goto v
	}
	C = (c - d) & 3
	if C != 0 {
		goto w
	}
	E = d
x:
	if 4294967292 < uint32(d-c) {
		goto f
	}
	g = E << 2
	Z = c - E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(at+g))) = n
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(au+g+aa))) = n
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(av+g+8))) = n
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(aw+g+12))) = n
	ab = Z - aa
	if ab != 0 {
		g = g + 16
		Z = ab
		goto y
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
t:
	if 1073741824 <= u {
		goto e
	}
	J = u << 1
	if c < J {
		goto z
	}
	f = c
A:
	if 536870912 <= uint32(f) {
		goto e
	}
	K = f << 2
	v = 25542640
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == v {
		goto B
	}
	if f == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	an = Fn1064(m, w, K)
	a = m.M
	b = m.StepsLeft
	x = an
D:
	if x != 0 {
		y = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto d
z:
	f = J
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	goto u
B:
	if f == 0 {
		y = v
		goto g
	}
	m.StepsLeft = b - 1
	am = Fn1061(m, K)
	a = m.M
	b = m.StepsLeft
	x = am
	goto D
C:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	y = v
	goto g
v:
	if uint32(d) <= uint32(c) {
		goto f
	}
	z = d
	A = d << 2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = z - 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L < z {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(ao+i<<2)))
	O = L - 1
	if uint32(i) < uint32(O) {
		goto F
	}
	V = O
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	if N == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
h:
	if c < i {
		z = i
		A = A - 4
		goto E
	}
	goto f
F:
	B = A
	P = i
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = ap + B
	R = 4
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q-R))) = aq
	S = 1
	T = P + S
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = ar - S
	if T < U {
		B = B + R
		P = T
		goto H
	}
	V = U
	goto G
w:
	D = d << 2
	X = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(as+D))) = 0
	Y = X - 1
	if Y != 0 {
		D = D + 4
		X = Y
		goto I
	}
	E = d + C
	goto x
r:
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	aC = *(*int32)(unsafe.Add(a, uint32(aA+j)))
	m.StepsLeft = b - 1
	aD = Fn8750(m, k, aC, 0)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn8971(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var bl, D, bm, b, d, bn, E, F, G, e, H, I, J, K, f, L int32
	var N, O, P, g, Q, R, S, T, h, U, V, W, X, i, Y, Z int32
	var aa, ab, j, ac, ad, ae, af, k, ag, ah, ai, aj, l, ak, al, am int32
	var an, n, ao, ap, aq, ar, o, as, at, au, av, p, aw, ax, ay, az int32
	var q, aA, aB, aC, aD, r, aE, aF, aG, aH, s, aI, aJ, aK, aL, t int32
	var aM, aN, aO, aP, u, aQ, aR, aS, aT, v, aU, aV, aW, aX, w, aY int32
	var aZ, a0, a1, x, a2, a3, a4, a5, y, a6, a7, a8, a9, z, ba, bb int32
	var bc, bd, A, be, B, bo, bf, bg, bh, C, bi, bj, bk, bp, bq int32
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bl)
	D = 24
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b = base.I32_extend8_s(bm)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	bn = base.B2i32(base.I32_extend8_s(d) <= b)
	E = 127
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	G = base.I32_extend8_s(F)
	if base.I32_extend8_s(d) <= b {
		goto c
	}
	e = d
d:
	H = base.B2i32(b < G) & base.B2i32(G < base.I32_extend8_s(e))
	if H != 0 {
		goto e
	}
	I = 0 - (bn | base.B2i32(d == E))
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	K = base.I32_extend8_s(J)
	if H != 0 {
		goto g
	}
	f = e
h:
	L = base.B2i32(b < K) & base.B2i32(K < base.I32_extend8_s(f))
	if L != 0 {
		goto i
	}
	N = I
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	P = base.I32_extend8_s(O)
	if L != 0 {
		goto k
	}
	g = f
l:
	Q = base.B2i32(b < P) & base.B2i32(P < base.I32_extend8_s(g))
	if Q != 0 {
		goto m
	}
	R = N
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	T = base.I32_extend8_s(S)
	if Q != 0 {
		goto o
	}
	h = g
p:
	U = base.B2i32(b < T) & base.B2i32(T < base.I32_extend8_s(h))
	if U != 0 {
		goto q
	}
	V = R
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	X = base.I32_extend8_s(W)
	if U != 0 {
		goto s
	}
	i = h
t:
	Y = base.B2i32(b < X) & base.B2i32(X < base.I32_extend8_s(i))
	if Y != 0 {
		goto u
	}
	Z = V
v:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	ab = base.I32_extend8_s(aa)
	if Y != 0 {
		goto w
	}
	j = i
x:
	ac = base.B2i32(b < ab) & base.B2i32(ab < base.I32_extend8_s(j))
	if ac != 0 {
		goto y
	}
	ad = Z
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	af = base.I32_extend8_s(ae)
	if ac != 0 {
		goto A
	}
	k = j
B:
	ag = base.B2i32(b < af) & base.B2i32(af < base.I32_extend8_s(k))
	if ag != 0 {
		goto C
	}
	ah = ad
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	aj = base.I32_extend8_s(ai)
	if ag != 0 {
		goto E
	}
	l = k
F:
	ak = base.B2i32(b < aj) & base.B2i32(aj < base.I32_extend8_s(l))
	if ak != 0 {
		goto G
	}
	al = ah
H:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	an = base.I32_extend8_s(am)
	if ak != 0 {
		goto I
	}
	n = l
J:
	ao = base.B2i32(b < an) & base.B2i32(an < base.I32_extend8_s(n))
	if ao != 0 {
		goto K
	}
	ap = al
L:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	ar = base.I32_extend8_s(aq)
	if ao != 0 {
		goto M
	}
	o = n
N:
	as = base.B2i32(b < ar) & base.B2i32(ar < base.I32_extend8_s(o))
	if as != 0 {
		goto O
	}
	at = ap
P:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	av = base.I32_extend8_s(au)
	if as != 0 {
		goto Q
	}
	p = o
R:
	aw = base.B2i32(b < av) & base.B2i32(av < base.I32_extend8_s(p))
	if aw != 0 {
		goto S
	}
	ax = at
T:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	az = base.I32_extend8_s(ay)
	if aw != 0 {
		goto U
	}
	q = p
V:
	aA = base.B2i32(b < az) & base.B2i32(az < base.I32_extend8_s(q))
	if aA != 0 {
		goto W
	}
	aB = ax
X:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	aD = base.I32_extend8_s(aC)
	if aA != 0 {
		goto Y
	}
	r = q
Z:
	aE = base.B2i32(b < aD) & base.B2i32(aD < base.I32_extend8_s(r))
	if aE != 0 {
		goto aa
	}
	aF = aB
ab:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	aH = base.I32_extend8_s(aG)
	if aE != 0 {
		goto ac
	}
	s = r
ad:
	aI = base.B2i32(b < aH) & base.B2i32(aH < base.I32_extend8_s(s))
	if aI != 0 {
		goto ae
	}
	aJ = aF
af:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	aL = base.I32_extend8_s(aK)
	if aI != 0 {
		goto ag
	}
	t = s
ah:
	aM = base.B2i32(b < aL) & base.B2i32(aL < base.I32_extend8_s(t))
	if aM != 0 {
		goto ai
	}
	aN = aJ
aj:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	aP = base.I32_extend8_s(aO)
	if aM != 0 {
		goto ak
	}
	u = t
al:
	aQ = base.B2i32(b < aP) & base.B2i32(aP < base.I32_extend8_s(u))
	if aQ != 0 {
		goto am
	}
	aR = aN
an:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	aT = base.I32_extend8_s(aS)
	if aQ != 0 {
		goto ao
	}
	v = u
ap:
	aU = base.B2i32(b < aT) & base.B2i32(aT < base.I32_extend8_s(v))
	if aU != 0 {
		goto aq
	}
	aV = aR
ar:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	aX = base.I32_extend8_s(aW)
	if aU != 0 {
		goto as
	}
	w = v
at:
	aY = base.B2i32(b < aX) & base.B2i32(aX < base.I32_extend8_s(w))
	if aY != 0 {
		goto au
	}
	aZ = aV
av:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	a1 = base.I32_extend8_s(a0)
	if aY != 0 {
		goto aw
	}
	x = w
ax:
	a2 = base.B2i32(b < a1) & base.B2i32(a1 < base.I32_extend8_s(x))
	if a2 != 0 {
		goto ay
	}
	a3 = aZ
az:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	a5 = base.I32_extend8_s(a4)
	if a2 != 0 {
		goto aA
	}
	y = x
aB:
	a6 = base.B2i32(b < a5) & base.B2i32(a5 < base.I32_extend8_s(y))
	if a6 != 0 {
		goto aC
	}
	a7 = a3
aD:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	a9 = base.I32_extend8_s(a8)
	if a6 != 0 {
		goto aE
	}
	z = y
aF:
	ba = base.B2i32(b < a9) & base.B2i32(a9 < base.I32_extend8_s(z))
	if ba != 0 {
		goto aG
	}
	bb = a7
aH:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	bd = base.I32_extend8_s(bc)
	if ba != 0 {
		goto aI
	}
	A = z
aJ:
	be = base.B2i32(b < bd) & base.B2i32(bd < base.I32_extend8_s(A))
	if be != 0 {
		goto aK
	}
	B = bb
aL:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bf = base.I32_extend8_s(bo)
	if be != 0 {
		goto aM
	}
	bg = A
aN:
	if bf < base.I32_extend8_s(bg) {
		goto aO
	}
	bh = B
aP:
	if b < bf {
		goto aQ
	}
	C = B
aR:
	if 0 <= C {
		goto aS
	}
a:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bq = bp + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bq)
	m.StepsLeft = c
	return
c:
	e = E
	goto d
e:
	I = 1
	goto f
g:
	f = F
	goto h
i:
	N = 2
	goto j
k:
	g = J
	goto l
m:
	R = 3
	goto n
o:
	h = O
	goto p
q:
	V = 4
	goto r
s:
	i = S
	goto t
u:
	Z = 5
	goto v
w:
	j = W
	goto x
y:
	ad = 6
	goto z
A:
	k = aa
	goto B
C:
	ah = 7
	goto D
E:
	l = ae
	goto F
G:
	al = 8
	goto H
I:
	n = ai
	goto J
K:
	ap = 9
	goto L
M:
	o = am
	goto N
O:
	at = 10
	goto P
Q:
	p = aq
	goto R
S:
	ax = 11
	goto T
U:
	q = au
	goto V
W:
	aB = 12
	goto X
Y:
	r = ay
	goto Z
aa:
	aF = 13
	goto ab
ac:
	s = aC
	goto ad
ae:
	aJ = 14
	goto af
ag:
	t = aG
	goto ah
ai:
	aN = 15
	goto aj
ak:
	u = aK
	goto al
am:
	aR = 16
	goto an
ao:
	v = aO
	goto ap
aq:
	aV = 17
	goto ar
as:
	w = aS
	goto at
au:
	aZ = 18
	goto av
aw:
	x = aW
	goto ax
ay:
	a3 = 19
	goto az
aA:
	y = a0
	goto aB
aC:
	a7 = 20
	goto aD
aE:
	z = a4
	goto aF
aG:
	bb = 21
	goto aH
aI:
	A = a8
	goto aJ
aK:
	B = 22
	goto aL
aM:
	bg = bc
	goto aN
aO:
	bh = 23
	goto aP
aQ:
	C = bh
	goto aR
aS:
	bi = 1
	bj = b + bi
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(C+(l0+100)))) = uint8(bj)
	bk = D - bi
	if bk != 0 {
		D = bk
		goto b
	}
	goto a
	goto a
}
func Fn9310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, v, b, c, w, E, i, x, F, l, n, G, g, o, y, p int32
	var z, H, I, A, J, j, B, K, q, r, L, h, s, C, t, D int32
	var N, e, f, k int32
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1932)) = uint8(u)
	v = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0)+1928)) = v
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1864)) = uint16(b)
	c = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1800)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1736)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1672)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1608)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1544)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1480)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1416)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1352)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1288)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1224)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1032)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+968)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+904)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+840)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+776)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+712)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+648)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+584)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+520)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+456)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25871480
	m.StepsLeft = d - 1
	Fn8478(m, l0+1932, l1+4)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+1968)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+1964)) = v
	w = l0 + 1964
	E = m.G0
	i = E - 32
	m.G0 = i
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
		m.StepsLeft = d - 1
		F = Fn8475(m, i+28)
		a = m.M
		d = m.StepsLeft
		l = F
	} else {
		l = x
	}
	if w == l {
	} else {
		n = l0 + 1968
		G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		if G != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(w)+28))
			if g == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(g)+8))
				y = 0
				if base.B2i32(o == y)|base.B2i32(o == 25542640) == y {
					m.StepsLeft = d - 1
					Fn1062(m, o)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				p = *(*int32)(unsafe.Add(a, uint32(g)+4))
				z = 0
				if base.B2i32(p == z)|base.B2i32(p == 25542640) == z {
					m.StepsLeft = d - 1
					Fn1062(m, p)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				if g == 25542640 {
				} else {
					m.StepsLeft = d - 1
					Fn1062(m, g)
					a = m.M
					d = m.StepsLeft
				}
			}
		}
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(H)
		m.StepsLeft = d - 1
		Fn8478(m, n, l+4)
		a = m.M
		d = m.StepsLeft
	}
	m.G0 = i + 32
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2004)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+2000)) = 25543456
	A = l0 + 2000
	J = m.G0
	j = J - 32
	m.G0 = j
	B = *(*int32)(unsafe.Add(a, _consts[85]))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
		m.StepsLeft = d - 1
		K = Fn8475(m, j+28)
		a = m.M
		d = m.StepsLeft
		q = K
	} else {
		q = B
	}
	if A == q {
	} else {
		r = l0 + 2004
		L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		if L != 2 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(A)+28))
			if h == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(h)+8))
				C = 0
				if base.B2i32(s == C)|base.B2i32(s == 25542640) == C {
					m.StepsLeft = d - 1
					Fn1062(m, s)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				t = *(*int32)(unsafe.Add(a, uint32(h)+4))
				D = 0
				if base.B2i32(t == D)|base.B2i32(t == 25542640) == D {
					m.StepsLeft = d - 1
					Fn1062(m, t)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				if h == 25542640 {
				} else {
					m.StepsLeft = d - 1
					Fn1062(m, h)
					a = m.M
					d = m.StepsLeft
				}
			}
		}
		N = 0
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(N)
		m.StepsLeft = d - 1
		Fn8478(m, r, q+4)
		a = m.M
		d = m.StepsLeft
	}
	m.G0 = j + 32
	*(*int64)(unsafe.Add(a, uint32(l0)+2426)) = 0
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2364)) = uint16(e)
	f = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2300)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2236)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2172)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2108)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2044)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = f
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+2434)) = uint8(k)
	m.StepsLeft = d - 1
	Fn9307(m, l0, l0+1928, l2, k, k)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d
	return l0
}
func Fn9570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ac, b, ad, z, A, B, ae, C, D, af, k, ag, ah, l, E int32
	var ai, aj, F, G, ak, n, H, I, o, al, am, an, ao, ap, aq, ar int32
	var as, e, J, at, au, av, K, p, aw, ax, ay, L, az, f, g, aA int32
	var aB, N, O, aC, P, Q, q, h, d, i, aD, aE, aF, R, aG, r int32
	var aH, aI, s, S, aJ, aK, T, U, aL, t, V, W, u, aM, aN, aO int32
	var aP, aQ, v, w, x, aR, aS, aT, aU, aV, aW, aX, aY, aZ, X, Y int32
	var y, a0, Z, aa, a1, a2 int32
	var ab, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	_, _, _, _ = ak, am, aL, aN
	j = 0
	ab = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < ad {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A < z {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
i:
	B = A
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	Fn9573(m, b+16, l1, l2)
	a = m.M
	c = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ae {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 7 {
		goto l
	}
	e = C
m:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+85)) = uint8(J)
	if B == J {
		goto n
	}
	if e != 2 {
		goto b
	}
	K = 1
	p = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch aw - 128 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		f = K
		g = p
	}
c:
	m.StepsLeft = c - 1
	Fn9573(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto a
	}
	N = f
	O = g
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = aC
	Q = N
	q = O
s:
	if P != 6 {
		goto t
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if aV != 0 {
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a2 != 0 {
		goto a
	}
	goto j
l:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	D = 0
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < af {
		goto d
	}
	k = base.I32_wrap_i64(a3) - 51200
	if 0 <= k {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
y:
	m.StepsLeft = c - 1
	Fn9573(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = as
	goto m
d:
	goto y
z:
	ah = *(*int32)(unsafe.Add(a, _consts[86]))
	l = *(*int32)(unsafe.Add(a, uint32(ah+k<<2)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(E)
	if l != 0 {
		goto A
	}
	F = D
B:
	G = l1 + 28
	m.StepsLeft = c - 1
	ak = Fn8440(m, G, l, F, l2)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < H {
		goto C
	}
D:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < an {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	goto d
w:
	ag = *(*int32)(unsafe.Add(a, _consts[87]))
	if k < ag {
		goto z
	}
	goto x
A:
	m.StepsLeft = c - 1
	aj = Fn1018(m, l)
	a = m.M
	c = m.StepsLeft
	F = aj
	goto B
C:
	I = 0
	if I < n {
		goto E
	}
	o = I
F:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	am = Fn8440(m, G, o+al, H-o, l2)
	a = m.M
	c = m.StepsLeft
	goto D
E:
	o = n
	goto F
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa < a1 {
		B = aa
		goto k
	}
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto e
G:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bb
	Z = 1
	goto h
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aX {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(ba) - 512
	m.StepsLeft = c - 1
	aY = Fn9564(m, l0, b+16, l2)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aZ {
		goto a
	}
	X = 0
	if aY|base.B2i32(q == X) == X {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y < 2 {
		goto e
	}
	if q != 0 {
		goto J
	}
	y = 1
K:
	if Y == 2 {
		Z = y
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
u:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aW {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if a9 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
n:
	if e != 3 {
		goto L
	}
	at = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(at)
	m.StepsLeft = c - 1
	Fn9573(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < av {
		goto a
	}
	N = -1
	O = 0
	goto r
L:
	P = e
	Q = 1
	q = 0
	goto s
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if az != 0 {
		goto b
	}
	f = K
	g = 1
	goto c
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if ay != 0 {
		goto M
	}
	L = 1
N:
	f = L
	g = p
	goto c
o:
	ax = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(ax)
	f = -1
	g = p
	goto c
M:
	L = -1
	goto N
t:
	h = 0
	d = Q
	i = 30
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch aD - 1 {
	case 0:
		goto P
	default:
		goto b
	case 3:
		goto Q
	case 4:
		goto H
	case 6:
		goto R
	}
S:
	goto a
f:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS <= aR {
		goto b
	}
	m.StepsLeft = c - 1
	Fn9573(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU <= 0 {
		h = v
		d = w
		i = x
		goto O
	}
	goto S
R:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R < aG {
		goto g
	}
	r = base.I32_wrap_i64(a7) - 51200
	if 0 <= r {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
V:
	v = h
	w = d
	x = i
	goto f
P:
	if 1 < uint32(h) {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = 2
	w = d
	x = aF + -64
	goto f
Q:
	if h != 0 {
		goto b
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	v = 1
	w = aE * d
	x = i
	goto f
g:
	goto V
W:
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	s = *(*int32)(unsafe.Add(a, uint32(aI+r<<2)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = S
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(S)
	if s != 0 {
		goto X
	}
	T = R
Y:
	U = l1 + 28
	m.StepsLeft = c - 1
	aL = Fn8440(m, U, s, T, l2)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < V {
		goto Z
	}
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ
	goto g
T:
	aH = *(*int32)(unsafe.Add(a, _consts[87]))
	if r < aH {
		goto W
	}
	goto U
X:
	m.StepsLeft = c - 1
	aK = Fn1018(m, s)
	a = m.M
	c = m.StepsLeft
	T = aK
	goto Y
Z:
	W = 0
	if W < t {
		goto ab
	}
	u = W
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	aN = Fn8440(m, U, u+aM, V-u, l2)
	a = m.M
	c = m.StepsLeft
	goto aa
ab:
	u = t
	goto ac
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
J:
	y = 2
	goto K
}
func Fn9733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, k, D, l, j, E, n, c, p, q, g, r, s, t, b, u int32
	var e, f, h, v, w, x, y, z, A, B, C, i int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < 0 {
		goto o
	}
	j = l >> 5
p:
	if k < j {
		goto q
	}
	h = k
	v = o
r:
	switch v {
	case 0:
		goto s
	case 1, 2:
		goto t
	case 3:
		goto u
	case 4:
		x = h
		goto f
	case 5:
		y = h
		goto g
	case 6:
		z = h
		goto h
	case 7:
		A = h
		goto i
	case 8:
		B = h
		goto j
	case 9:
		goto v
	default:
	}
w:
	m.StepsLeft = d - 1
	Fn10871(m, 8630079)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = d
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -15
	i = C
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -10
	i = B
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -9
	i = A
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -8
	i = z
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -7
	i = y
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -6
	i = x
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	m.StepsLeft = d
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	if uint32(b) < 65536 {
		goto x
	}
	w = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + c
	m.StepsLeft = d
	return
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
o:
	j = D
	goto p
q:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l&2 != 0 {
		goto z
	}
	n = E
A:
	c = k
	p = o
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(j) <= uint32(c) {
		b = 65535
		goto b
	}
	q = n + c<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if g&63488 != 55296 {
		b = g
		goto b
	}
	if g&1024 == 0 {
		goto C
	}
	if c <= 0 {
		b = g
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if t&64512 != 55296 {
		b = g
		goto b
	}
	b = g + t<<10 - 56613888
b:
	switch p {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	default:
		goto w
	}
z:
	n = l2 + 6
	goto A
N:
	h = e
	v = f
	goto r
C:
	r = c + 1
	if r == j {
		b = g
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(n+r<<1))))
	if s&64512 != 56320 {
		b = g
		goto b
	}
	b = g<<10 + s - 56613888
	goto b
a:
	if e < j {
		c = e
		p = f
		goto B
	}
	goto N
n:
	e = c + 1
	f = 9
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	goto d
P:
	u = 1
	e = c + u
	f = u
	goto a
M:
	if b == 164 {
		goto n
	}
	C = c
	goto k
L:
	if b == 164 {
		goto n
	}
	B = c
	goto j
K:
	if b == 164 {
		goto Q
	}
	A = c
	goto i
J:
	if b == 164 {
		goto R
	}
	z = c
	goto h
I:
	if b == 164 {
		goto S
	}
	y = c
	goto g
H:
	if b == 164 {
		goto T
	}
	x = c
	goto f
G:
	if b != 39 {
		e = c
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 8589934631
	goto e
F:
	if b == 39 {
		goto U
	}
	goto m
E:
	if b == 39 {
		goto V
	}
	goto m
D:
	if b <= 125 {
		goto W
	}
	if b == 164 {
		goto X
	}
	if b == 126 {
		goto Y
	}
	if b == 8240 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -5
		goto d
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto l
X:
	e = c + 1
	f = 4
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -4
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -3
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	goto d
W:
	switch b - 37 {
	case 0:
		goto aa
	default:
		goto Z
	case 2:
		goto P
	case 6:
		goto ab
	case 8:
		goto O
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 39
	goto e
U:
	e = c + 1
	f = 3
	goto a
T:
	e = c + 1
	f = 5
	goto a
S:
	e = c + 1
	f = 6
	goto a
R:
	e = c + 1
	f = 7
	goto a
Q:
	e = c + 1
	f = 8
	goto a
v:
	C = h
	goto k
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.StepsLeft = d
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = d
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.StepsLeft = d
	return
x:
	w = 1
	goto y
}
func Fn9809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, J, K, d, L, N, e, O, P, f, Q, R, g, S, T, h int32
	var U, V, i, W, X, j, Y, Z, k, aa, ab, l, ac, ad, n, ae int32
	var af, o, ag, ah, p, ai, aj, q, ak, al, r, am, an, s, ao, ap int32
	var t, aq, ar, u, as, at, v, au, av, w, aw, ax, x, ay, az, y int32
	var aA, aB, z, aC, aD, A, aE, aF, B, aG, aH, C, aI, aJ, D, aK int32
	var aL, E, aM, aN, F, aO, aP, G, aQ, aR, H, aS, aT, I, aU, aV int32
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 25886584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25888008
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		K = *(*int32)(unsafe.Add(a, uint32(J)+4))
		m.StepsLeft = b - 1
		m.T0[K].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if d != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)))
		N = *(*int32)(unsafe.Add(a, uint32(L)+4))
		m.StepsLeft = b - 1
		m.T0[N].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		P = *(*int32)(unsafe.Add(a, uint32(O)+4))
		m.StepsLeft = b - 1
		m.T0[P].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if f != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(f)))
		R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
		m.StepsLeft = b - 1
		m.T0[R].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 25886584
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(g)))
		T = *(*int32)(unsafe.Add(a, uint32(S)+4))
		m.StepsLeft = b - 1
		m.T0[T].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if h != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(h)))
		V = *(*int32)(unsafe.Add(a, uint32(U)+4))
		m.StepsLeft = b - 1
		m.T0[V].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(i)))
		X = *(*int32)(unsafe.Add(a, uint32(W)+4))
		m.StepsLeft = b - 1
		m.T0[X].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(j)))
		Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
		m.StepsLeft = b - 1
		m.T0[Z].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 25886584
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if k != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(k)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		m.StepsLeft = b - 1
		m.T0[ab].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l)))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
		m.StepsLeft = b - 1
		m.T0[ad].(func(*base.Module, int32))(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(n)))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
		m.StepsLeft = b - 1
		m.T0[af].(func(*base.Module, int32))(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(o)))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
		m.StepsLeft = b - 1
		m.T0[ah].(func(*base.Module, int32))(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 25886584
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(p)))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
		m.StepsLeft = b - 1
		m.T0[aj].(func(*base.Module, int32))(m, p)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(q)))
		al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
		m.StepsLeft = b - 1
		m.T0[al].(func(*base.Module, int32))(m, q)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(r)))
		an = *(*int32)(unsafe.Add(a, uint32(am)+4))
		m.StepsLeft = b - 1
		m.T0[an].(func(*base.Module, int32))(m, r)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if s != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(s)))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		m.StepsLeft = b - 1
		m.T0[ap].(func(*base.Module, int32))(m, s)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 25886584
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(t)))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
		m.StepsLeft = b - 1
		m.T0[ar].(func(*base.Module, int32))(m, t)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if u != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(u)))
		at = *(*int32)(unsafe.Add(a, uint32(as)+4))
		m.StepsLeft = b - 1
		m.T0[at].(func(*base.Module, int32))(m, u)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(v)))
		av = *(*int32)(unsafe.Add(a, uint32(au)+4))
		m.StepsLeft = b - 1
		m.T0[av].(func(*base.Module, int32))(m, v)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if w != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(w)))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
		m.StepsLeft = b - 1
		m.T0[ax].(func(*base.Module, int32))(m, w)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 25886584
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(x)))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
		m.StepsLeft = b - 1
		m.T0[az].(func(*base.Module, int32))(m, x)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if y != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(y)))
		aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
		m.StepsLeft = b - 1
		m.T0[aB].(func(*base.Module, int32))(m, y)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(z)))
		aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
		m.StepsLeft = b - 1
		m.T0[aD].(func(*base.Module, int32))(m, z)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(A)))
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
		m.StepsLeft = b - 1
		m.T0[aF].(func(*base.Module, int32))(m, A)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 25886584
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(B)))
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
		m.StepsLeft = b - 1
		m.T0[aH].(func(*base.Module, int32))(m, B)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(C)))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
		m.StepsLeft = b - 1
		m.T0[aJ].(func(*base.Module, int32))(m, C)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(D)))
		aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
		m.StepsLeft = b - 1
		m.T0[aL].(func(*base.Module, int32))(m, D)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(E)))
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
		m.StepsLeft = b - 1
		m.T0[aN].(func(*base.Module, int32))(m, E)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25886584
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(F)))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		m.StepsLeft = b - 1
		m.T0[aP].(func(*base.Module, int32))(m, F)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(G)))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
		m.StepsLeft = b - 1
		m.T0[aR].(func(*base.Module, int32))(m, G)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(H)))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
		m.StepsLeft = b - 1
		m.T0[aT].(func(*base.Module, int32))(m, H)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(I)))
		aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
		m.StepsLeft = b - 1
		m.T0[aV].(func(*base.Module, int32))(m, I)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9810(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, J, K, d, L, N, e, O, P, f, Q, R, g, S, T, h int32
	var U, V, i, W, X, j, Y, Z, k, aa, ab, l, ac, ad, n, ae int32
	var af, o, ag, ah, p, ai, aj, q, ak, al, r, am, an, s, ao, ap int32
	var t, aq, ar, u, as, at, v, au, av, w, aw, ax, x, ay, az, y int32
	var aA, aB, z, aC, aD, A, aE, aF, B, aG, aH, C, aI, aJ, D, aK int32
	var aL, E, aM, aN, F, aO, aP, G, aQ, aR, H, aS, aT, I, aU, aV int32
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 25886584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25888008
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		K = *(*int32)(unsafe.Add(a, uint32(J)+4))
		m.StepsLeft = b - 1
		m.T0[K].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if d != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)))
		N = *(*int32)(unsafe.Add(a, uint32(L)+4))
		m.StepsLeft = b - 1
		m.T0[N].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		P = *(*int32)(unsafe.Add(a, uint32(O)+4))
		m.StepsLeft = b - 1
		m.T0[P].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if f != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(f)))
		R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
		m.StepsLeft = b - 1
		m.T0[R].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 25886584
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(g)))
		T = *(*int32)(unsafe.Add(a, uint32(S)+4))
		m.StepsLeft = b - 1
		m.T0[T].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if h != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(h)))
		V = *(*int32)(unsafe.Add(a, uint32(U)+4))
		m.StepsLeft = b - 1
		m.T0[V].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(i)))
		X = *(*int32)(unsafe.Add(a, uint32(W)+4))
		m.StepsLeft = b - 1
		m.T0[X].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(j)))
		Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
		m.StepsLeft = b - 1
		m.T0[Z].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 25886584
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if k != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(k)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		m.StepsLeft = b - 1
		m.T0[ab].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l)))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
		m.StepsLeft = b - 1
		m.T0[ad].(func(*base.Module, int32))(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(n)))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
		m.StepsLeft = b - 1
		m.T0[af].(func(*base.Module, int32))(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(o)))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
		m.StepsLeft = b - 1
		m.T0[ah].(func(*base.Module, int32))(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 25886584
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(p)))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
		m.StepsLeft = b - 1
		m.T0[aj].(func(*base.Module, int32))(m, p)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(q)))
		al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
		m.StepsLeft = b - 1
		m.T0[al].(func(*base.Module, int32))(m, q)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(r)))
		an = *(*int32)(unsafe.Add(a, uint32(am)+4))
		m.StepsLeft = b - 1
		m.T0[an].(func(*base.Module, int32))(m, r)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if s != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(s)))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		m.StepsLeft = b - 1
		m.T0[ap].(func(*base.Module, int32))(m, s)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 25886584
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(t)))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
		m.StepsLeft = b - 1
		m.T0[ar].(func(*base.Module, int32))(m, t)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if u != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(u)))
		at = *(*int32)(unsafe.Add(a, uint32(as)+4))
		m.StepsLeft = b - 1
		m.T0[at].(func(*base.Module, int32))(m, u)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(v)))
		av = *(*int32)(unsafe.Add(a, uint32(au)+4))
		m.StepsLeft = b - 1
		m.T0[av].(func(*base.Module, int32))(m, v)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if w != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(w)))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
		m.StepsLeft = b - 1
		m.T0[ax].(func(*base.Module, int32))(m, w)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 25886584
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(x)))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
		m.StepsLeft = b - 1
		m.T0[az].(func(*base.Module, int32))(m, x)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if y != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(y)))
		aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
		m.StepsLeft = b - 1
		m.T0[aB].(func(*base.Module, int32))(m, y)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(z)))
		aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
		m.StepsLeft = b - 1
		m.T0[aD].(func(*base.Module, int32))(m, z)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(A)))
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
		m.StepsLeft = b - 1
		m.T0[aF].(func(*base.Module, int32))(m, A)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 25886584
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(B)))
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
		m.StepsLeft = b - 1
		m.T0[aH].(func(*base.Module, int32))(m, B)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(C)))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
		m.StepsLeft = b - 1
		m.T0[aJ].(func(*base.Module, int32))(m, C)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(D)))
		aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
		m.StepsLeft = b - 1
		m.T0[aL].(func(*base.Module, int32))(m, D)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(E)))
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
		m.StepsLeft = b - 1
		m.T0[aN].(func(*base.Module, int32))(m, E)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25886584
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(F)))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		m.StepsLeft = b - 1
		m.T0[aP].(func(*base.Module, int32))(m, F)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(G)))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
		m.StepsLeft = b - 1
		m.T0[aR].(func(*base.Module, int32))(m, G)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(H)))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
		m.StepsLeft = b - 1
		m.T0[aT].(func(*base.Module, int32))(m, H)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(I)))
		aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
		m.StepsLeft = b - 1
		m.T0[aV].(func(*base.Module, int32))(m, I)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, ab, b, ac, ad, ae, D, p, d, E, e, F, q, af, ag, j int32
	var ah, r, ai, aj, f, g, G, s, H, ak, I, al, am, J, t, K int32
	var u, v, w, k, L, x, y, l, N, z, an, A, ao, O, ap, P int32
	var aq, ar, h, as, at, n, B, Q, au, av, aw, i, R, ax, S, T int32
	var ay, az, aA, U, aB, V, aC, W, aD, aE, X, aF, Y, aG, Z, aH int32
	var o, aa int32
	_ = ay
	C = 0
	ab = m.G0
	b = ab - 176
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	m.StepsLeft = c - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, b+148, l2, l4)
	a = m.M
	c = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < ae {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if D <= 0 {
		goto d
	}
	p = D
	d = C
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if E != 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	r = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	if 0 <= r {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = j
	g = aj + r&2147483647
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if G != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	am = *(*int32)(unsafe.Add(a, uint32(al+d<<2)))
	J = am
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if base.B2i32(t == 0)|base.B2i32(t != K) != 0 {
		x = t
		y = K
		goto e
	}
	u = g + 1
	v = 8517318
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if k == 0 {
		x = k
		y = w
		goto e
	}
	L = 1
	if k == w {
		u = u + L
		v = v + L
		goto o
	}
	x = k
	y = w
e:
	if x-y != 0 {
		o = p
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	z = base.I32_extend16_s(N)
	if N&17 != 0 {
		A = 0
		goto g
	}
	if z&2 != 0 {
		A = l + 10
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	A = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if z < 0 {
		goto p
	}
	O = z >> 5
q:
	if O != 0 {
		goto r
	}
s:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	m.StepsLeft = c - 1
	h = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+172, l4)
	a = m.M
	c = m.StepsLeft
	as = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if h == P {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if -1 <= n {
		goto u
	}
v:
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25837860
	S = b + 80
	m.StepsLeft = c - 1
	Fn8545(m, S, b+16, 0, 2147483647, l4)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != T {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25837860
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if az&4 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aB - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = aC - 4
	if W == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aD&4 == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = aE - 4
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aF - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = aG - 4
	if Z == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	o = aH
f:
	aa = d + 1
	if aa < o {
		p = o
		d = aa
		goto j
	}
d:
	m.G0 = b + 176
	m.StepsLeft = c
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(E+d<<1))))
	if !(q < F) {
		ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		g = ag + q - F
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	g = af + q
	goto a
l:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = j
	g = ai + r
	goto a
m:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(G+d<<1))))
	H = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if H <= s {
		goto y
	}
	I = s
z:
	J = I | 1610612736
	goto n
y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = ak + (s - H)
	goto z
p:
	O = ao
	goto q
r:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if ap != 0 {
		o = p
		goto f
	}
	goto s
t:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(at)
	goto h
i:
	if i <= 1023 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	R = 65512
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + 1
	goto h
u:
	if n == -1 {
		goto C
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(h+n<<1))))
	if av == 0 {
		i = n
		goto i
	}
	goto v
C:
	B = 0
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = B + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(B+h))))
	if au != 0 {
		B = Q
		goto D
	}
	i = (Q - 2) >> 1
	goto i
A:
	R = i<<5 | 8
	goto B
w:
	m.StepsLeft = c - 1
	ay = Fn8750(m, T+4, b+84, 0)
	a = m.M
	c = m.StepsLeft
	goto x
}
func Fn10035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, y, c, ak, al, z, A, am, e, r, an, s, ao, t, B, u int32
	var v, C, ap, D, E, F, G, H, I, J, f, g, K, aq, L, ar int32
	var N, as, O, at, o, au, av, aw, ax, P, Q, R, ay, az, aA, S int32
	var aB, T, aC, U, aD, aE, V, aF, W, j, aG, aH, aI, X, aJ, Y int32
	var Z, aa, aK, h, p, aL, aM, d, ab, ac, w, ad, x, ae, af, aN int32
	var aO, aP, n, aQ, aR, aS, aT, ag, aU, k, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, l, a4, a5, ah, a6, ai, a7, aj, i int32
	_ = aR
	q = 0
	y = m.G0
	c = y + -64
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < ak {
		i = q
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	if al != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	m.StepsLeft = b - 1
	Fn10031(m, l1)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[90])) = A
	if 0 < A {
		i = q
		goto a
	}
j:
	if l0 == 0 {
		goto k
	}
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l0 != 0 {
		goto l
	}
d:
	aE = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	V = Fn8593(m, aE, c)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		j = V
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	W = Fn8593(m, aF, c)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		j = W
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a4&4 == 0 {
		i = l
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = a5 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		i = l
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = a7 - 4
	if aj == 25542640 {
		i = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	i = l
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
i:
	z = *(*int32)(unsafe.Add(a, _consts[90]))
	if z <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	i = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = 0
	goto a
l:
	m.StepsLeft = b - 1
	e = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	r = 0
	m.StepsLeft = b - 1
	an = Fn8754(m, c, e, e, r, r, r)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if an != 0 {
		goto m
	}
	if s&4 == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aB - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = aC - 4
	if U == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
f:
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
m:
	if 0 < e {
		goto n
	}
	R = s
o:
	ay = R&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ay)
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	az = Q | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(az)
	goto d
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto q
	}
	t = ao
r:
	B = e & 7
	if B == 0 {
		goto s
	}
	u = l0
	v = t
	C = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ap)
	D = v + 2
	E = 1
	F = u + E
	G = C - E
	if G != 0 {
		u = F
		v = D
		C = G
		goto t
	}
	H = F
	I = D
	J = e & -8
u:
	if 8 <= uint32(e) {
		goto v
	}
w:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto p
	}
	R = Q
	goto o
q:
	t = y + -58
	goto r
s:
	H = l0
	I = t
	J = e
	goto u
v:
	f = H
	g = I
	K = J + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	L = 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+L))) = uint16(ar)
	N = 4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	*(*uint16)(unsafe.Add(a, uint32(g+N))) = uint16(as)
	O = 6
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+O))) = uint16(at)
	o = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+N))))
	*(*uint16)(unsafe.Add(a, uint32(g+o))) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(ax)
	P = K - o
	if o < P {
		f = f + o
		g = g + 16
		K = P
		goto x
	}
	goto w
g:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if aG != 6 {
		l = j
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 1 {
		l = j
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < X {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[89]))
	if aJ == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	if Z <= 0 {
		aa = X
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
b:
	k = 0
z:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, l1)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	a1 = Fn8593(m, a0, aZ)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	l = a1
	goto e
h:
	if 0 < aa {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if aK != 6 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 116)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 32
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25837860
	*(*int64)(unsafe.Add(a, uint32(h)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25894244
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = h + 68
	if p == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aM {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	ab = 25857440
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(ac-536870912) < 3758096385 {
		goto B
	}
	w = ac
C:
	m.StepsLeft = b - 1
	ad = Fn1061(m, w<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = 0
	ae = -1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = ae + 1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aN <= af {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+x)))
	m.StepsLeft = b - 1
	n = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
H:
	m.StepsLeft = b - 1
	Fn8933(m, d, n, l1)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS <= 0 {
		x = x + 4
		ae = af
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = aT
I:
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
c:
	k = h
	goto z
y:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	m.StepsLeft = b - 1
	Fn10031(m, l1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[90])) = Y
	aa = Y
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = d
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto c
B:
	w = 8
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	ag = ab
	goto I
G:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	m.StepsLeft = b - 1
	aR = Fn8750(m, n, aP, 0)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn10253(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, b, U, V, W, l, e, X, n, j, o, p, Y, Z, q, aa int32
	var ab, r, ac, s, t, u, v, f, w, ad, ae, x, af, y, z, A int32
	var ag, ah, ai, aj, ak, al, B, am, C, an, D, ao, ap, k, E, aq int32
	var g, F, G, ar, as, at, H, au, I, av, J int32
	var d, K, h, L, aw, ax float64
	var N, O, i, P, Q, R, S int64
	_, _, _ = aa, aj, ar
	T = m.G0
	b = T - 176
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < U {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		W = *(*int32)(unsafe.Add(a, uint32(V)+36))
		m.StepsLeft = c - 1
		d = m.T0[W].(func(*base.Module, int32, float64) float64)(m, l0, l1)
		a = m.M
		c = m.StepsLeft
		if uint64(base.I64_reinterpret_f64(d)&9223372036854775807) <= 9218868437227405312 {
			K = float64(-1.8014398509481984e+16)
			if base.F64_lt(d, K) != 0 {
				h = K
			} else {
				if base.F64_gt(d, float64(1.8014398509481984e+16)) == 0 {
					h = d
				} else {
					h = float64(1.8014398509481984e+16)
				}
			}
			l = base.F64_lt(h, float64(0))
			if l != 0 {
				L = base.F64_neg(h)
			} else {
				L = h
			}
			N = base.I64_trunc_sat_f64_s(base.F64_floor(L))
			if l != 0 {
				O = 0 - N
			} else {
				O = N
			}
			i = O
		} else {
			i = 0
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if e == 0 {
			f = l3
		} else {
			X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
			if X == 0 {
				f = l3
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				j = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
				o = j >> 5
				if j < 0 {
					p = n
				} else {
					p = o
				}
				aw = *(*float64)(unsafe.Add(a, uint32(l0)+16))
				P = i * 10
				if base.F64_gt(aw, base.F64_convert_i64_s(P)) != 0 {
					Q = P
					for {
						c--
						if c < 0 {
							c = base.StepsOut(m, c)
						}
						Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						Z = 32
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
						q = 0
						m.StepsLeft = c - 1
						aa = Fn8759(m, l2, l3+Y, q, b, q, 1)
						a = m.M
						c = m.StepsLeft
						ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						m.StepsLeft = c - 1
						Fn10211(m, e, 0, l2, ab+l3, l4, l5)
						a = m.M
						c = m.StepsLeft
						ax = *(*float64)(unsafe.Add(a, uint32(l0)+16))
						R = Q * 10
						if base.F64_gt(ax, base.F64_convert_i64_s(R)) != 0 {
							Q = R
							continue
						}
						break
						break
					}
					r = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
					ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
					s = r
					t = r >> 5
					u = ac
				} else {
					s = j
					t = o
					u = n
				}
				if s < 0 {
					v = u
				} else {
					v = t
				}
				f = l3 - p + v
			}
		}
		w = 0
		if base.B2i32(e == w)|base.F64_ne(d, base.F64_convert_i64_s(i)) == w {
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			m.StepsLeft = c - 1
			Fn10211(m, e, i, l2, ad+f, l4, l5)
			a = m.M
			c = m.StepsLeft
		} else {
			if e != 0 {
				if 64 <= l4 {
					*(*int32)(unsafe.Add(a, uint32(l5))) = 27
				} else {
					ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					m.StepsLeft = c - 1
					x = Fn10213(m, e, d)
					a = m.M
					c = m.StepsLeft
					if x == 0 {
					} else {
						m.StepsLeft = c - 1
						Fn10224(m, x, d, l2, ae+f, l4+1, l5)
						a = m.M
						c = m.StepsLeft
					}
				}
			} else {
				af = 2
				*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(af)
				y = 25837860
				*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
				z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
				*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
				A = 1
				*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(A)
				S = 0
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
				*(*float64)(unsafe.Add(a, uint32(b)+8)) = d
				ag = *(*int32)(unsafe.Add(a, uint32(l5)))
				if ag <= 0 {
					*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
					*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967295
					*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25872676
					ah = *(*int32)(unsafe.Add(a, uint32(z)))
					ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
					m.StepsLeft = c - 1
					aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, b, b+96, b+160, l5)
					a = m.M
					c = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
				m.StepsLeft = c - 1
				Fn9332(m, b)
				a = m.M
				c = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
				ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if ak&4 == 0 {
				} else {
					al = *(*int32)(unsafe.Add(a, uint32(b)+44))
					B = al - 4
					am = *(*int32)(unsafe.Add(a, uint32(B)))
					C = am - 1
					*(*int32)(unsafe.Add(a, uint32(B))) = C
					if C != 0 {
					} else {
						an = *(*int32)(unsafe.Add(a, uint32(b)+44))
						D = an - 4
						if D == 25542640 {
						} else {
							m.StepsLeft = c - 1
							Fn1062(m, D)
							a = m.M
							c = m.StepsLeft
						}
					}
				}
				ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
				k = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
				if k&2 != 0 {
					E = b + 102
				} else {
					E = ap
				}
				aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
				if k < 0 {
					g = aq
				} else {
					g = k >> 5
				}
				F = 0
				if F < g {
					G = g
				} else {
					G = F
				}
				m.StepsLeft = c - 1
				ar = Fn8759(m, l2, ao+f, 0, E, g>>31&g, G)
				a = m.M
				c = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
				as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
				if as&4 == 0 {
				} else {
					at = *(*int32)(unsafe.Add(a, uint32(b)+112))
					H = at - 4
					au = *(*int32)(unsafe.Add(a, uint32(H)))
					I = au - 1
					*(*int32)(unsafe.Add(a, uint32(H))) = I
					if I != 0 {
					} else {
						av = *(*int32)(unsafe.Add(a, uint32(b)+112))
						J = av - 4
						if J == 25542640 {
						} else {
							m.StepsLeft = c - 1
							Fn1062(m, J)
							a = m.M
							c = m.StepsLeft
						}
					}
				}
			}
		}
	}
	m.G0 = b + 176
	m.StepsLeft = c
	return
}
func Fn10463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, i, R, j, k, S, w, l, x, y, n, o, z, A, p int32
	var T, U, B, V, C, D, W, X, Y, Z, d, aa, ab, ac, ad, q int32
	var ae, e, af, E, ag, ah, c, ai, F, r, s, aj, G, ak, H, al int32
	var am, I, an, ao, t, ap, aq, ar, as, J, at, au, av, aw, ax, ay int32
	var u, f, az, K, aA, L, aB, N, O, v, aC, aD, P, g int32
	_ = ae
	h = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < Q {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(l0)+336)) = uint16(i)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if j < i {
		goto f
	}
	k = j >> 5
g:
	if k <= 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if j&2 != 0 {
		goto h
	}
	w = S
i:
	l = w
	x = k
	y = h
	n = h
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	z = base.B2i32(o == 39)
	if o == 24180 {
		goto k
	}
	p = y
l:
	if n&255 != z {
		goto c
	}
	switch o - 109 {
	case 0:
		goto m
	default:
	case 6:
		goto n
	}
c:
	B = x - 1
	if B != 0 {
		l = l + 2
		x = B
		y = p
		n = z ^ n
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	C = 0
	if base.B2i32(V&1 == C)|base.B2i32(p == C) != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	X = *(*int32)(unsafe.Add(a, uint32(W-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y != 25879572 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch Z {
	case 0:
		d = 8637602
		goto d
	case 1:
		goto o
	case 2:
		goto p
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
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn11024(m, l1, l2, 25895896)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af <= 0 {
		goto q
	}
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = H
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < al {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b
	return
f:
	k = R
	goto g
h:
	w = l0 + 98
	goto i
k:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(A)
	p = A
	goto l
n:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(U)
	goto c
m:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+336)) = uint8(T)
	goto c
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa != 106 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ab != 97 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ac != 0 {
		goto b
	}
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(ad)
	q = 0
	m.StepsLeft = b - 1
	ae = Fn8759(m, l0+156, q, q, 25903392, q, -1)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	d = l0 + 289
	goto d
p:
	d = l0 + 289
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		goto a
	}
	I = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+104))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, c, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn899(m, c, 25896052, 25895488, I)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto t
	}
u:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	b = m.StepsLeft
	J = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+120))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, c, J)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < av {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if aw&1 != 0 {
		goto v
	}
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if ay == 0 {
		goto x
	}
y:
	L = 0
	m.StepsLeft = b - 1
	Fn10464(m, l0, l1, l0+156, L, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10464(m, l0, l1, l0+220, 1, l2)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L < aB {
		goto a
	}
z:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if N == 0 {
		goto a
	}
	O = 0
	m.StepsLeft = b - 1
	v = Fn899(m, N, 25896052, 25895488, O)
	a = m.M
	b = m.StepsLeft
	if v == O {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+156))
	m.StepsLeft = b - 1
	P = m.T0[aD].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	m.StepsLeft = b - 1
	c = m.T0[ah].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if F == 0 {
		goto B
	}
C:
	if c != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto r
B:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 0 {
		goto D
	}
	s = e
E:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if r != 0 {
		goto F
	}
	G = 4
G:
	ak = *(*int32)(unsafe.Add(a, uint32(aj+G)))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	s = r
	goto E
F:
	G = 12
	goto G
t:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+264))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, t, 0)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if ax&1 != 0 {
		goto z
	}
	goto w
x:
	u = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(152)))
	m.StepsLeft = b - 1
	f = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	K = 0
	if base.B2i32(az&3 == K)|base.B2i32(u == K) != 0 {
		goto e
	}
	base.MemoryFill(m, f, int32(0), u)
e:
	if f == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aA {
		goto a
	}
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
A:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	m.StepsLeft = b - 1
	Fn9850(m, g, l0+284, P, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = g
	m.StepsLeft = b
	return
}
func Fn10487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bK, hb, c, r, s, X, h, bL, w, hc, j, x, hd, Y, he, bM int32
	var bN, Z, hf, aa, y, hg, bO, bP, hh, bQ, hi, ab, z, bR, hj, bS int32
	var hk, hl, n, hm, ac, ad, bT, t, A, g, bU, ae, B, hn, k, C int32
	var ho, af, hp, bV, bW, ag, hq, ah, D, hr, bX, bY, hs, bZ, ht, ai int32
	var E, b0, hu, b1, hv, hw, o, b2, b3, b4, u, aj, ak, b5, i, hx int32
	var al, hy, b6, F, b7, hz, am, hA, G, hB, hC, H, an, b8, I, ao int32
	var p, hD, ap, q, hE, b9, ca, cb, hF, cc, cd, hG, J, hH, hI, hJ int32
	var ce, hK, cf, hL, cg, K, aq, hM, L, hN, l, N, hO, ar, hP, ch int32
	var ci, as, hQ, at, O, hR, cj, ck, hS, cl, hT, au, P, cm, hU, cn int32
	var hV, hW, v, Q, R, S, hX, hY, co, hZ, cp, h0, cq, cr, cs, T int32
	var ct, av, h1, h2, h3, h4, cu, h5, cv, h6, d, U, h7, cw, cx, cy int32
	var aw, cz, cA, cB, cC, ax, cD, cE, cF, cG, ay, cH, cI, cJ, cK, az int32
	var cL, cM, cN, cO, aA, cP, cQ, cR, cS, aB, cT, cU, cV, cW, aC, cX int32
	var cY, cZ, c0, aD, c1, c2, c3, c4, aE, c5, c6, c7, c8, aF, c9, da int32
	var db, dc, aG, dd, de, df, dg, aH, dh, di, dj, dk, aI, dl, dm, dn int32
	var do, aJ, dp, dq, dr, ds, aK, dt, du, dv, dw, aL, dx, dy, dz, dA int32
	var aM, dB, dC, dD, dE, aN, dF, dG, dH, dI, aO, dJ, dK, dL, dM, aP int32
	var dN, dO, dP, dQ, aQ, dR, dS, dT, dU, aR, dV, aS, h8, dW, dX, dY int32
	var aT, dZ, d0, d1, h9, ia, ib, aU, ic, id, ie, ig, d2, ih, d3, ii int32
	var e, V, ij, d4, d5, d6, aV, d7, d8, d9, ea, aW, eb, ec, ed, ee int32
	var aX, ef, eg, eh, ei, aY, ej, ek, el, em, aZ, en, eo, ep, eq, a0 int32
	var er, es, et, eu, a1, ev, ew, ex, ey, a2, ez, eA, eB, eC, a3, eD int32
	var eE, eF, eG, a4, eH, eI, eJ, eK, a5, eL, eM, eN, eO, a6, eP, eQ int32
	var eR, eS, a7, eT, eU, eV, eW, a8, eX, eY, eZ, e0, a9, e1, e2, e3 int32
	var e4, ba, e5, e6, e7, e8, bb, e9, fa, fb, fc, bc, fd, fe, ff, fg int32
	var bd, fh, fi, fj, fk, be, fl, fm, fn, fo, bf, fp, fq, fr, fs, bg int32
	var ft, bh, ik, fu, fv, fw, bi, fx, fy, fz, il, im, in, bj, io, ip int32
	var bk, fA, iq, fB, ir, f, W, is, fC, fD, fE, bl, fF, fG, fH, fI int32
	var bm, fJ, fK, fL, fM, bn, fN, fO, fP, fQ, bo, fR, fS, fT, fU, bp int32
	var fV, fW, fX, fY, bq, fZ, f0, f1, f2, br, f3, f4, f5, f6, bs, f7 int32
	var f8, f9, ga, bt, gb, gc, gd, ge, bu, gf, gg, gh, gi, bv, gj, gk int32
	var gl, gm, bw, gn, gp, gq, gr, bx, gs, gt, gu, gv, by, gw, gx, gy int32
	var gz, bz, gA, gB, gC, gD, bA, gE, gF, gG, gH, bB, gI, gJ, gK, gL int32
	var bC, gM, gN, gO, gP, bD, gQ, gR, gS, gT, bE, gU, gV, gW, gX, bF int32
	var gY, gZ, g0, g1, bG, g2, bH, it, g3, g4, g5, bI, g6, g7, g8, iu int32
	var iv, iw, ix, g9, bJ, iy, iz, ha int32
	_, _, _, _, _, _, _ = hh, hm, hs, hF, hG, hH, hS
	bK = 0
	hb = m.G0
	c = hb - 144
	m.G0 = c
	r = base.B2i32(l2 == 7)
	if l4 <= r {
		goto h
	}
	if l5 == 0 {
		goto v
	}
	t = 0
	A = r
	g = l3 + r<<6
	bU = -1
	ae = bK
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	hn = m.G0
	k = hn - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C&17 != 0 {
		af = B
		goto i
	}
	if C&2 != 0 {
		af = l0 + 6
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = ho
i:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C < 0 {
		goto x
	}
	bV = C >> 5
y:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ag = base.I32_extend16_s(bW)
	if bW&17 != 0 {
		ah = B
		goto j
	}
	if ag&2 != 0 {
		goto z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = hq
j:
	D = 0
	hr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ag < D {
		goto A
	}
	bX = ag >> 5
B:
	bY = 0
	m.StepsLeft = b - 1
	hs = Fn8901(m, af+l1<<1, bV-l1, ah, bX, bY, k+12, k+8)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ai < bY {
		goto C
	}
	E = ai >> 5
D:
	if bZ != E {
		goto E
	}
F:
	hw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = hw
a:
	m.G0 = k + 16
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = b2
	b3 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(b3)
	b4 = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b4
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	u = c + 4
	aj = 1
	ak = c + 136
	m.StepsLeft = b - 1
	Fn8545(m, u, l5, aj, aj, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	b5 = c + 140
	i = c + 72
	hx = m.G0
	al = hx - 16
	m.G0 = al
	hy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b2 < hy {
		goto b
	}
	if base.B2i32(b5 == 0)&1|0 != 0 {
		goto c
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	F = base.I32_extend16_s(b6)
	b7 = b6 & 17
	if b7 != 0 {
		am = 0
		goto k
	}
	if F&2 != 0 {
		am = c + 14
		goto k
	}
	hz = *(*int32)(unsafe.Add(a, uint32(u)+20))
	am = hz
k:
	hA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if F < 0 {
		goto G
	}
	G = F >> 5
H:
	if G != 0 {
		goto I
	}
J:
	if b7 != 0 {
		H = 0
		goto l
	}
	if F&2 != 0 {
		H = c + 14
		goto l
	}
	hC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	H = hC
l:
	if G < 2 {
		goto b
	}
	an = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = 1
	I = an + b8
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(H+an<<(uint(b8)%32)))))
	if uint32(ao) <= 255 {
		goto L
	}
	cc = H + I<<1
	cd = ao - 256
	m.StepsLeft = b - 1
	hG = Fn8749(m, i, cc, 0, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cc
	J = cd + I
m:
	if J < G {
		an = J
		goto K
	}
b:
	m.G0 = al + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	hH = base.B2i32(t < o)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hI&4 == 0 {
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = hJ - 4
	hK = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = hK - 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if cf != 0 {
		goto d
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = hL - 4
	if cg == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
d:
	if t < o {
		goto M
	}
	K = t
N:
	if t < o {
		goto O
	}
	aq = bU
P:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 0 < hM {
		Q = K
		R = aq
		S = ae
		goto n
	}
	L = 0
	hN = m.G0
	l = hN - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if N&17 != 0 {
		ar = L
		goto o
	}
	if N&2 != 0 {
		ar = l0 + 6
		goto o
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = hO
o:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N < 0 {
		goto Q
	}
	ch = N >> 5
R:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	as = base.I32_extend16_s(ci)
	if ci&17 != 0 {
		at = L
		goto p
	}
	if as&2 != 0 {
		goto S
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = hQ
p:
	O = 0
	hR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if as < O {
		goto T
	}
	cj = as >> 5
U:
	ck = 0
	m.StepsLeft = b - 1
	hS = Fn8901(m, ar+l1<<1, ch-l1, at, cj, ck, l+12, l+8)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if au < ck {
		goto V
	}
	P = au >> 5
W:
	if cl != P {
		goto X
	}
Y:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = hW
e:
	m.G0 = l + 16
	if v <= K {
		Q = K
		R = aq
		S = ae
		goto n
	}
	Q = v
	R = A
	S = 1
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if hX&4 == 0 {
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	co = hY - 4
	hZ = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = hZ - 1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cp != 0 {
		goto f
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cq = h0 - 4
	if cq == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
f:
	cr = A + 1
	if l4 != cr {
		t = Q
		A = cr
		g = g - -64
		bU = R
		ae = S
		goto w
	}
	cs = Q
	T = R
	ct = S
Z:
	if T < 0 {
		goto h
	}
	if 23 < uint32(l2) {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(T != 13)|base.B2i32(l2 != 2) != 0 {
		goto r
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(av-4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	if h2 != 25874964 {
		goto r
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if h3&8 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = 6
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	if cu == 127 {
		goto ac
	}
	aU = cu
ad:
	*(*uint8)(unsafe.Add(a, uint32(l6)+102)) = uint8(aU)
	ic = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(ic)
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	bk = id & -12
ae:
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(bk)
	if l5 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+92)) = ct
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	if fA == 127 {
		goto af
	}
	g9 = bk
	bJ = fA
ag:
	*(*uint8)(unsafe.Add(a, uint32(l6)+122)) = uint8(bJ)
	iy = g9 & 244
	*(*uint8)(unsafe.Add(a, uint32(l6)+140)) = uint8(iy)
	iz = bJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(iz)
q:
	ha = l1 + cs
ah:
	m.G0 = c + 144
	m.StepsLeft = b
	return ha
h:
	ha = 0 - l1
	goto ah
v:
	s = 0
	X = r
	h = l3 + r<<6
	bL = -1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
	hc = m.G0
	j = hc - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if x&17 != 0 {
		Y = w
		goto s
	}
	if x&2 != 0 {
		Y = l0 + 6
		goto s
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = hd
s:
	he = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x < 0 {
		goto aj
	}
	bM = x >> 5
ak:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	Z = base.I32_extend16_s(bN)
	if bN&17 != 0 {
		aa = w
		goto t
	}
	if Z&2 != 0 {
		goto al
	}
	hf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = hf
t:
	y = 0
	hg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z < y {
		goto am
	}
	bO = Z >> 5
an:
	bP = 0
	m.StepsLeft = b - 1
	hh = Fn8901(m, Y+l1<<1, bM-l1, aa, bO, bP, j+12, j+8)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ab < bP {
		goto ao
	}
	z = ab >> 5
ap:
	if bQ != z {
		goto aq
	}
ar:
	hl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = hl
g:
	m.G0 = j + 16
	hm = base.B2i32(s < n)
	if s < n {
		goto as
	}
	ac = s
at:
	if s < n {
		goto au
	}
	ad = bL
av:
	bT = X + 1
	if l4 != bT {
		s = ac
		X = bT
		h = h - -64
		bL = ad
		goto ai
	}
	cs = ac
	T = ad
	ct = bK
	goto Z
aj:
	bM = he
	goto ak
al:
	aa = h + 6
	goto t
am:
	bO = hg
	goto an
ao:
	z = hi
	goto ap
aq:
	if z == 0 {
		n = y
		goto g
	}
	bR = z - 1
	if bQ != bR {
		n = y
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab&2 != 0 {
		goto aw
	}
	bS = hj
ax:
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1+bS))))
	if hk != 46 {
		n = y
		goto g
	}
	goto ar
aw:
	bS = h + 6
	goto ax
as:
	ac = n
	goto at
au:
	ad = X
	goto av
x:
	bV = hp
	goto y
z:
	ah = g + 6
	goto j
A:
	bX = hr
	goto B
C:
	E = ht
	goto D
E:
	if E == 0 {
		o = D
		goto a
	}
	b0 = E - 1
	if bZ != b0 {
		o = D
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ai&2 != 0 {
		goto ay
	}
	b1 = hu
az:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<1+b1))))
	if hv != 46 {
		o = D
		goto a
	}
	goto F
ay:
	b1 = g + 6
	goto az
c:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	goto b
G:
	G = hA
	goto H
I:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if uint32(aj) < uint32(hB) {
		goto c
	}
	goto J
L:
	p = *(*int32)(unsafe.Add(a, uint32(b5+ao<<2)))
	if base.B2i32(p == 0)|base.B2i32(p == i) != 0 {
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if ap < 0 {
		goto aA
	}
	q = ap >> 5
aB:
	if q == 0 {
		J = I
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ap&2 != 0 {
		goto aC
	}
	b9 = hE
aD:
	ca = 0
	if ca < q {
		goto aE
	}
	cb = ca
aF:
	m.StepsLeft = b - 1
	hF = Fn8749(m, i, b9, q>>31&q, cb)
	a = m.M
	b = m.StepsLeft
	J = I
	goto m
aA:
	q = hD
	goto aB
aC:
	b9 = p + 6
	goto aD
aE:
	cb = q
	goto aF
M:
	K = o
	goto N
O:
	aq = A
	goto P
Q:
	ch = hP
	goto R
S:
	at = c + 78
	goto p
T:
	cj = hR
	goto U
V:
	P = hT
	goto W
X:
	if P == 0 {
		v = O
		goto e
	}
	cm = P - 1
	if cl != cm {
		v = O
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if au&2 != 0 {
		goto aG
	}
	cn = hU
aH:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1+cn))))
	if hV != 46 {
		v = O
		goto e
	}
	goto Y
aG:
	cn = c + 78
	goto aH
r:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	if ie&8 != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l6+l2<<2)+4)) = T + base.B2i32(l2 == 1)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	if d2 == 127 {
		goto aK
	}
	bj = d2
aL:
	io = bj + 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(io)
	*(*uint8)(unsafe.Add(a, uint32(l2+l6)+100)) = uint8(bj)
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	bk = ip & -12
	goto ae
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(av)+128))
	m.StepsLeft = b - 1
	m.T0[h4].(func(*base.Module, int32, int32))(m, l6, c+4)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(h5)
	cv = 24
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	d = base.I32_extend8_s(h6)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+100)))
	h7 = base.B2i32(base.I32_extend8_s(U) <= d)
	cw = 127
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+101)))
	cy = base.I32_extend8_s(cx)
	if base.I32_extend8_s(U) <= d {
		goto aN
	}
	aw = U
aO:
	cz = base.B2i32(d < cy) & base.B2i32(cy < base.I32_extend8_s(aw))
	if cz != 0 {
		goto aP
	}
	cA = 0 - (h7 | base.B2i32(U == cw))
aQ:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+102)))
	cC = base.I32_extend8_s(cB)
	if cz != 0 {
		goto aR
	}
	ax = aw
aS:
	cD = base.B2i32(d < cC) & base.B2i32(cC < base.I32_extend8_s(ax))
	if cD != 0 {
		goto aT
	}
	cE = cA
aU:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+103)))
	cG = base.I32_extend8_s(cF)
	if cD != 0 {
		goto aV
	}
	ay = ax
aW:
	cH = base.B2i32(d < cG) & base.B2i32(cG < base.I32_extend8_s(ay))
	if cH != 0 {
		goto aX
	}
	cI = cE
aY:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+104)))
	cK = base.I32_extend8_s(cJ)
	if cH != 0 {
		goto aZ
	}
	az = ay
a0:
	cL = base.B2i32(d < cK) & base.B2i32(cK < base.I32_extend8_s(az))
	if cL != 0 {
		goto a1
	}
	cM = cI
a2:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+105)))
	cO = base.I32_extend8_s(cN)
	if cL != 0 {
		goto a3
	}
	aA = az
a4:
	cP = base.B2i32(d < cO) & base.B2i32(cO < base.I32_extend8_s(aA))
	if cP != 0 {
		goto a5
	}
	cQ = cM
a6:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+106)))
	cS = base.I32_extend8_s(cR)
	if cP != 0 {
		goto a7
	}
	aB = aA
a8:
	cT = base.B2i32(d < cS) & base.B2i32(cS < base.I32_extend8_s(aB))
	if cT != 0 {
		goto a9
	}
	cU = cQ
ba:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+107)))
	cW = base.I32_extend8_s(cV)
	if cT != 0 {
		goto bb
	}
	aC = aB
bc:
	cX = base.B2i32(d < cW) & base.B2i32(cW < base.I32_extend8_s(aC))
	if cX != 0 {
		goto bd
	}
	cY = cU
be:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+108)))
	c0 = base.I32_extend8_s(cZ)
	if cX != 0 {
		goto bf
	}
	aD = aC
bg:
	c1 = base.B2i32(d < c0) & base.B2i32(c0 < base.I32_extend8_s(aD))
	if c1 != 0 {
		goto bh
	}
	c2 = cY
bi:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+109)))
	c4 = base.I32_extend8_s(c3)
	if c1 != 0 {
		goto bj
	}
	aE = aD
bk:
	c5 = base.B2i32(d < c4) & base.B2i32(c4 < base.I32_extend8_s(aE))
	if c5 != 0 {
		goto bl
	}
	c6 = c2
bm:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+110)))
	c8 = base.I32_extend8_s(c7)
	if c5 != 0 {
		goto bn
	}
	aF = aE
bo:
	c9 = base.B2i32(d < c8) & base.B2i32(c8 < base.I32_extend8_s(aF))
	if c9 != 0 {
		goto bp
	}
	da = c6
bq:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+111)))
	dc = base.I32_extend8_s(db)
	if c9 != 0 {
		goto br
	}
	aG = aF
bs:
	dd = base.B2i32(d < dc) & base.B2i32(dc < base.I32_extend8_s(aG))
	if dd != 0 {
		goto bt
	}
	de = da
bu:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+112)))
	dg = base.I32_extend8_s(df)
	if dd != 0 {
		goto bv
	}
	aH = aG
bw:
	dh = base.B2i32(d < dg) & base.B2i32(dg < base.I32_extend8_s(aH))
	if dh != 0 {
		goto bx
	}
	di = de
by:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+113)))
	dk = base.I32_extend8_s(dj)
	if dh != 0 {
		goto bz
	}
	aI = aH
bA:
	dl = base.B2i32(d < dk) & base.B2i32(dk < base.I32_extend8_s(aI))
	if dl != 0 {
		goto bB
	}
	dm = di
bC:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+114)))
	do = base.I32_extend8_s(dn)
	if dl != 0 {
		goto bD
	}
	aJ = aI
bE:
	dp = base.B2i32(d < do) & base.B2i32(do < base.I32_extend8_s(aJ))
	if dp != 0 {
		goto bF
	}
	dq = dm
bG:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+115)))
	ds = base.I32_extend8_s(dr)
	if dp != 0 {
		goto bH
	}
	aK = aJ
bI:
	dt = base.B2i32(d < ds) & base.B2i32(ds < base.I32_extend8_s(aK))
	if dt != 0 {
		goto bJ
	}
	du = dq
bK:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+116)))
	dw = base.I32_extend8_s(dv)
	if dt != 0 {
		goto bL
	}
	aL = aK
bM:
	dx = base.B2i32(d < dw) & base.B2i32(dw < base.I32_extend8_s(aL))
	if dx != 0 {
		goto bN
	}
	dy = du
bO:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+117)))
	dA = base.I32_extend8_s(dz)
	if dx != 0 {
		goto bP
	}
	aM = aL
bQ:
	dB = base.B2i32(d < dA) & base.B2i32(dA < base.I32_extend8_s(aM))
	if dB != 0 {
		goto bR
	}
	dC = dy
bS:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+118)))
	dE = base.I32_extend8_s(dD)
	if dB != 0 {
		goto bT
	}
	aN = aM
bU:
	dF = base.B2i32(d < dE) & base.B2i32(dE < base.I32_extend8_s(aN))
	if dF != 0 {
		goto bV
	}
	dG = dC
bW:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+119)))
	dI = base.I32_extend8_s(dH)
	if dF != 0 {
		goto bX
	}
	aO = aN
bY:
	dJ = base.B2i32(d < dI) & base.B2i32(dI < base.I32_extend8_s(aO))
	if dJ != 0 {
		goto bZ
	}
	dK = dG
b0:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+120)))
	dM = base.I32_extend8_s(dL)
	if dJ != 0 {
		goto b1
	}
	aP = aO
b2:
	dN = base.B2i32(d < dM) & base.B2i32(dM < base.I32_extend8_s(aP))
	if dN != 0 {
		goto b3
	}
	dO = dK
b4:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+121)))
	dQ = base.I32_extend8_s(dP)
	if dN != 0 {
		goto b5
	}
	aQ = aP
b6:
	dR = base.B2i32(d < dQ) & base.B2i32(dQ < base.I32_extend8_s(aQ))
	if dR != 0 {
		goto b7
	}
	dS = dO
b8:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+122)))
	dU = base.I32_extend8_s(dT)
	if dR != 0 {
		goto b9
	}
	aR = aQ
ca:
	dV = base.B2i32(d < dU) & base.B2i32(dU < base.I32_extend8_s(aR))
	if dV != 0 {
		goto cb
	}
	aS = dS
cc:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+123)))
	dW = base.I32_extend8_s(h8)
	if dV != 0 {
		goto cd
	}
	dX = aR
ce:
	if dW < base.I32_extend8_s(dX) {
		goto cf
	}
	dY = aS
cg:
	if d < dW {
		goto ch
	}
	aT = aS
ci:
	if 0 <= aT {
		goto cj
	}
ck:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	ia = h9 + 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(ia)
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	aU = ib
	goto ad
aN:
	aw = cw
	goto aO
aP:
	cA = 1
	goto aQ
aR:
	ax = cx
	goto aS
aT:
	cE = 2
	goto aU
aV:
	ay = cB
	goto aW
aX:
	cI = 3
	goto aY
aZ:
	az = cF
	goto a0
a1:
	cM = 4
	goto a2
a3:
	aA = cJ
	goto a4
a5:
	cQ = 5
	goto a6
a7:
	aB = cN
	goto a8
a9:
	cU = 6
	goto ba
bb:
	aC = cR
	goto bc
bd:
	cY = 7
	goto be
bf:
	aD = cV
	goto bg
bh:
	c2 = 8
	goto bi
bj:
	aE = cZ
	goto bk
bl:
	c6 = 9
	goto bm
bn:
	aF = c3
	goto bo
bp:
	da = 10
	goto bq
br:
	aG = c7
	goto bs
bt:
	de = 11
	goto bu
bv:
	aH = db
	goto bw
bx:
	di = 12
	goto by
bz:
	aI = df
	goto bA
bB:
	dm = 13
	goto bC
bD:
	aJ = dj
	goto bE
bF:
	dq = 14
	goto bG
bH:
	aK = dn
	goto bI
bJ:
	du = 15
	goto bK
bL:
	aL = dr
	goto bM
bN:
	dy = 16
	goto bO
bP:
	aM = dv
	goto bQ
bR:
	dC = 17
	goto bS
bT:
	aN = dz
	goto bU
bV:
	dG = 18
	goto bW
bX:
	aO = dD
	goto bY
bZ:
	dK = 19
	goto b0
b1:
	aP = dH
	goto b2
b3:
	dO = 20
	goto b4
b5:
	aQ = dL
	goto b6
b7:
	dS = 21
	goto b8
b9:
	aR = dP
	goto ca
cb:
	aS = 22
	goto cc
cd:
	dX = dT
	goto ce
cf:
	dY = 23
	goto cg
ch:
	aT = dY
	goto ci
cj:
	dZ = 1
	d0 = d + dZ
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(d0)
	*(*uint8)(unsafe.Add(a, uint32(aT+(l6+100)))) = uint8(d0)
	d1 = cv - dZ
	if d1 != 0 {
		cv = d1
		goto aM
	}
	goto ck
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(av)+128))
	m.StepsLeft = b - 1
	m.T0[ig].(func(*base.Module, int32, int32))(m, l6, c+4)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(ih)
	d3 = 24
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	e = base.I32_extend8_s(ii)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+100)))
	ij = base.B2i32(base.I32_extend8_s(V) <= e)
	d4 = 127
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+101)))
	d6 = base.I32_extend8_s(d5)
	if base.I32_extend8_s(V) <= e {
		goto cm
	}
	aV = V
cn:
	d7 = base.B2i32(e < d6) & base.B2i32(d6 < base.I32_extend8_s(aV))
	if d7 != 0 {
		goto co
	}
	d8 = 0 - (ij | base.B2i32(V == d4))
cp:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+102)))
	ea = base.I32_extend8_s(d9)
	if d7 != 0 {
		goto cq
	}
	aW = aV
cr:
	eb = base.B2i32(e < ea) & base.B2i32(ea < base.I32_extend8_s(aW))
	if eb != 0 {
		goto cs
	}
	ec = d8
ct:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+103)))
	ee = base.I32_extend8_s(ed)
	if eb != 0 {
		goto cu
	}
	aX = aW
cv:
	ef = base.B2i32(e < ee) & base.B2i32(ee < base.I32_extend8_s(aX))
	if ef != 0 {
		goto cw
	}
	eg = ec
cx:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+104)))
	ei = base.I32_extend8_s(eh)
	if ef != 0 {
		goto cy
	}
	aY = aX
cz:
	ej = base.B2i32(e < ei) & base.B2i32(ei < base.I32_extend8_s(aY))
	if ej != 0 {
		goto cA
	}
	ek = eg
cB:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+105)))
	em = base.I32_extend8_s(el)
	if ej != 0 {
		goto cC
	}
	aZ = aY
cD:
	en = base.B2i32(e < em) & base.B2i32(em < base.I32_extend8_s(aZ))
	if en != 0 {
		goto cE
	}
	eo = ek
cF:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+106)))
	eq = base.I32_extend8_s(ep)
	if en != 0 {
		goto cG
	}
	a0 = aZ
cH:
	er = base.B2i32(e < eq) & base.B2i32(eq < base.I32_extend8_s(a0))
	if er != 0 {
		goto cI
	}
	es = eo
cJ:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+107)))
	eu = base.I32_extend8_s(et)
	if er != 0 {
		goto cK
	}
	a1 = a0
cL:
	ev = base.B2i32(e < eu) & base.B2i32(eu < base.I32_extend8_s(a1))
	if ev != 0 {
		goto cM
	}
	ew = es
cN:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+108)))
	ey = base.I32_extend8_s(ex)
	if ev != 0 {
		goto cO
	}
	a2 = a1
cP:
	ez = base.B2i32(e < ey) & base.B2i32(ey < base.I32_extend8_s(a2))
	if ez != 0 {
		goto cQ
	}
	eA = ew
cR:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+109)))
	eC = base.I32_extend8_s(eB)
	if ez != 0 {
		goto cS
	}
	a3 = a2
cT:
	eD = base.B2i32(e < eC) & base.B2i32(eC < base.I32_extend8_s(a3))
	if eD != 0 {
		goto cU
	}
	eE = eA
cV:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+110)))
	eG = base.I32_extend8_s(eF)
	if eD != 0 {
		goto cW
	}
	a4 = a3
cX:
	eH = base.B2i32(e < eG) & base.B2i32(eG < base.I32_extend8_s(a4))
	if eH != 0 {
		goto cY
	}
	eI = eE
cZ:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+111)))
	eK = base.I32_extend8_s(eJ)
	if eH != 0 {
		goto c0
	}
	a5 = a4
c1:
	eL = base.B2i32(e < eK) & base.B2i32(eK < base.I32_extend8_s(a5))
	if eL != 0 {
		goto c2
	}
	eM = eI
c3:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+112)))
	eO = base.I32_extend8_s(eN)
	if eL != 0 {
		goto c4
	}
	a6 = a5
c5:
	eP = base.B2i32(e < eO) & base.B2i32(eO < base.I32_extend8_s(a6))
	if eP != 0 {
		goto c6
	}
	eQ = eM
c7:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+113)))
	eS = base.I32_extend8_s(eR)
	if eP != 0 {
		goto c8
	}
	a7 = a6
c9:
	eT = base.B2i32(e < eS) & base.B2i32(eS < base.I32_extend8_s(a7))
	if eT != 0 {
		goto da
	}
	eU = eQ
db:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+114)))
	eW = base.I32_extend8_s(eV)
	if eT != 0 {
		goto dc
	}
	a8 = a7
dd:
	eX = base.B2i32(e < eW) & base.B2i32(eW < base.I32_extend8_s(a8))
	if eX != 0 {
		goto de
	}
	eY = eU
df:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+115)))
	e0 = base.I32_extend8_s(eZ)
	if eX != 0 {
		goto dg
	}
	a9 = a8
dh:
	e1 = base.B2i32(e < e0) & base.B2i32(e0 < base.I32_extend8_s(a9))
	if e1 != 0 {
		goto di
	}
	e2 = eY
dj:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+116)))
	e4 = base.I32_extend8_s(e3)
	if e1 != 0 {
		goto dk
	}
	ba = a9
dl:
	e5 = base.B2i32(e < e4) & base.B2i32(e4 < base.I32_extend8_s(ba))
	if e5 != 0 {
		goto dm
	}
	e6 = e2
dn:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+117)))
	e8 = base.I32_extend8_s(e7)
	if e5 != 0 {
		goto do
	}
	bb = ba
dp:
	e9 = base.B2i32(e < e8) & base.B2i32(e8 < base.I32_extend8_s(bb))
	if e9 != 0 {
		goto dq
	}
	fa = e6
dr:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+118)))
	fc = base.I32_extend8_s(fb)
	if e9 != 0 {
		goto ds
	}
	bc = bb
dt:
	fd = base.B2i32(e < fc) & base.B2i32(fc < base.I32_extend8_s(bc))
	if fd != 0 {
		goto du
	}
	fe = fa
dv:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+119)))
	fg = base.I32_extend8_s(ff)
	if fd != 0 {
		goto dw
	}
	bd = bc
dx:
	fh = base.B2i32(e < fg) & base.B2i32(fg < base.I32_extend8_s(bd))
	if fh != 0 {
		goto dy
	}
	fi = fe
dz:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+120)))
	fk = base.I32_extend8_s(fj)
	if fh != 0 {
		goto dA
	}
	be = bd
dB:
	fl = base.B2i32(e < fk) & base.B2i32(fk < base.I32_extend8_s(be))
	if fl != 0 {
		goto dC
	}
	fm = fi
dD:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+121)))
	fo = base.I32_extend8_s(fn)
	if fl != 0 {
		goto dE
	}
	bf = be
dF:
	fp = base.B2i32(e < fo) & base.B2i32(fo < base.I32_extend8_s(bf))
	if fp != 0 {
		goto dG
	}
	fq = fm
dH:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+122)))
	fs = base.I32_extend8_s(fr)
	if fp != 0 {
		goto dI
	}
	bg = bf
dJ:
	ft = base.B2i32(e < fs) & base.B2i32(fs < base.I32_extend8_s(bg))
	if ft != 0 {
		goto dK
	}
	bh = fq
dL:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+123)))
	fu = base.I32_extend8_s(ik)
	if ft != 0 {
		goto dM
	}
	fv = bg
dN:
	if fu < base.I32_extend8_s(fv) {
		goto dO
	}
	fw = bh
dP:
	if e < fu {
		goto dQ
	}
	bi = bh
dR:
	if 0 <= bi {
		goto dS
	}
dT:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	im = il + 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(im)
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	bj = in
	goto aL
cm:
	aV = d4
	goto cn
co:
	d8 = 1
	goto cp
cq:
	aW = d5
	goto cr
cs:
	ec = 2
	goto ct
cu:
	aX = d9
	goto cv
cw:
	eg = 3
	goto cx
cy:
	aY = ed
	goto cz
cA:
	ek = 4
	goto cB
cC:
	aZ = eh
	goto cD
cE:
	eo = 5
	goto cF
cG:
	a0 = el
	goto cH
cI:
	es = 6
	goto cJ
cK:
	a1 = ep
	goto cL
cM:
	ew = 7
	goto cN
cO:
	a2 = et
	goto cP
cQ:
	eA = 8
	goto cR
cS:
	a3 = ex
	goto cT
cU:
	eE = 9
	goto cV
cW:
	a4 = eB
	goto cX
cY:
	eI = 10
	goto cZ
c0:
	a5 = eF
	goto c1
c2:
	eM = 11
	goto c3
c4:
	a6 = eJ
	goto c5
c6:
	eQ = 12
	goto c7
c8:
	a7 = eN
	goto c9
da:
	eU = 13
	goto db
dc:
	a8 = eR
	goto dd
de:
	eY = 14
	goto df
dg:
	a9 = eV
	goto dh
di:
	e2 = 15
	goto dj
dk:
	ba = eZ
	goto dl
dm:
	e6 = 16
	goto dn
do:
	bb = e3
	goto dp
dq:
	fa = 17
	goto dr
ds:
	bc = e7
	goto dt
du:
	fe = 18
	goto dv
dw:
	bd = fb
	goto dx
dy:
	fi = 19
	goto dz
dA:
	be = ff
	goto dB
dC:
	fm = 20
	goto dD
dE:
	bf = fj
	goto dF
dG:
	fq = 21
	goto dH
dI:
	bg = fn
	goto dJ
dK:
	bh = 22
	goto dL
dM:
	fv = fr
	goto dN
dO:
	fw = 23
	goto dP
dQ:
	bi = fw
	goto dR
dS:
	fx = 1
	fy = e + fx
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(fy)
	*(*uint8)(unsafe.Add(a, uint32(bi+(l6+100)))) = uint8(fy)
	fz = d3 - fx
	if fz != 0 {
		d3 = fz
		goto cl
	}
	goto dT
af:
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(iq)
	fB = 24
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	f = base.I32_extend8_s(ir)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+100)))
	is = base.B2i32(base.I32_extend8_s(W) <= f)
	fC = 127
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+101)))
	fE = base.I32_extend8_s(fD)
	if base.I32_extend8_s(W) <= f {
		goto dV
	}
	bl = W
dW:
	fF = base.B2i32(f < fE) & base.B2i32(fE < base.I32_extend8_s(bl))
	if fF != 0 {
		goto dX
	}
	fG = 0 - (is | base.B2i32(W == fC))
dY:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+102)))
	fI = base.I32_extend8_s(fH)
	if fF != 0 {
		goto dZ
	}
	bm = bl
d0:
	fJ = base.B2i32(f < fI) & base.B2i32(fI < base.I32_extend8_s(bm))
	if fJ != 0 {
		goto d1
	}
	fK = fG
d2:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+103)))
	fM = base.I32_extend8_s(fL)
	if fJ != 0 {
		goto d3
	}
	bn = bm
d4:
	fN = base.B2i32(f < fM) & base.B2i32(fM < base.I32_extend8_s(bn))
	if fN != 0 {
		goto d5
	}
	fO = fK
d6:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+104)))
	fQ = base.I32_extend8_s(fP)
	if fN != 0 {
		goto d7
	}
	bo = bn
d8:
	fR = base.B2i32(f < fQ) & base.B2i32(fQ < base.I32_extend8_s(bo))
	if fR != 0 {
		goto d9
	}
	fS = fO
ea:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+105)))
	fU = base.I32_extend8_s(fT)
	if fR != 0 {
		goto eb
	}
	bp = bo
ec:
	fV = base.B2i32(f < fU) & base.B2i32(fU < base.I32_extend8_s(bp))
	if fV != 0 {
		goto ed
	}
	fW = fS
ee:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+106)))
	fY = base.I32_extend8_s(fX)
	if fV != 0 {
		goto ef
	}
	bq = bp
eg:
	fZ = base.B2i32(f < fY) & base.B2i32(fY < base.I32_extend8_s(bq))
	if fZ != 0 {
		goto eh
	}
	f0 = fW
ei:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+107)))
	f2 = base.I32_extend8_s(f1)
	if fZ != 0 {
		goto ej
	}
	br = bq
ek:
	f3 = base.B2i32(f < f2) & base.B2i32(f2 < base.I32_extend8_s(br))
	if f3 != 0 {
		goto el
	}
	f4 = f0
em:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+108)))
	f6 = base.I32_extend8_s(f5)
	if f3 != 0 {
		goto en
	}
	bs = br
eo:
	f7 = base.B2i32(f < f6) & base.B2i32(f6 < base.I32_extend8_s(bs))
	if f7 != 0 {
		goto ep
	}
	f8 = f4
eq:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+109)))
	ga = base.I32_extend8_s(f9)
	if f7 != 0 {
		goto er
	}
	bt = bs
es:
	gb = base.B2i32(f < ga) & base.B2i32(ga < base.I32_extend8_s(bt))
	if gb != 0 {
		goto et
	}
	gc = f8
eu:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+110)))
	ge = base.I32_extend8_s(gd)
	if gb != 0 {
		goto ev
	}
	bu = bt
ew:
	gf = base.B2i32(f < ge) & base.B2i32(ge < base.I32_extend8_s(bu))
	if gf != 0 {
		goto ex
	}
	gg = gc
ey:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+111)))
	gi = base.I32_extend8_s(gh)
	if gf != 0 {
		goto ez
	}
	bv = bu
eA:
	gj = base.B2i32(f < gi) & base.B2i32(gi < base.I32_extend8_s(bv))
	if gj != 0 {
		goto eB
	}
	gk = gg
eC:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+112)))
	gm = base.I32_extend8_s(gl)
	if gj != 0 {
		goto eD
	}
	bw = bv
eE:
	gn = base.B2i32(f < gm) & base.B2i32(gm < base.I32_extend8_s(bw))
	if gn != 0 {
		goto eF
	}
	gp = gk
eG:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+113)))
	gr = base.I32_extend8_s(gq)
	if gn != 0 {
		goto eH
	}
	bx = bw
eI:
	gs = base.B2i32(f < gr) & base.B2i32(gr < base.I32_extend8_s(bx))
	if gs != 0 {
		goto eJ
	}
	gt = gp
eK:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+114)))
	gv = base.I32_extend8_s(gu)
	if gs != 0 {
		goto eL
	}
	by = bx
eM:
	gw = base.B2i32(f < gv) & base.B2i32(gv < base.I32_extend8_s(by))
	if gw != 0 {
		goto eN
	}
	gx = gt
eO:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+115)))
	gz = base.I32_extend8_s(gy)
	if gw != 0 {
		goto eP
	}
	bz = by
eQ:
	gA = base.B2i32(f < gz) & base.B2i32(gz < base.I32_extend8_s(bz))
	if gA != 0 {
		goto eR
	}
	gB = gx
eS:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+116)))
	gD = base.I32_extend8_s(gC)
	if gA != 0 {
		goto eT
	}
	bA = bz
eU:
	gE = base.B2i32(f < gD) & base.B2i32(gD < base.I32_extend8_s(bA))
	if gE != 0 {
		goto eV
	}
	gF = gB
eW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+117)))
	gH = base.I32_extend8_s(gG)
	if gE != 0 {
		goto eX
	}
	bB = bA
eY:
	gI = base.B2i32(f < gH) & base.B2i32(gH < base.I32_extend8_s(bB))
	if gI != 0 {
		goto eZ
	}
	gJ = gF
e0:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+118)))
	gL = base.I32_extend8_s(gK)
	if gI != 0 {
		goto e1
	}
	bC = bB
e2:
	gM = base.B2i32(f < gL) & base.B2i32(gL < base.I32_extend8_s(bC))
	if gM != 0 {
		goto e3
	}
	gN = gJ
e4:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+119)))
	gP = base.I32_extend8_s(gO)
	if gM != 0 {
		goto e5
	}
	bD = bC
e6:
	gQ = base.B2i32(f < gP) & base.B2i32(gP < base.I32_extend8_s(bD))
	if gQ != 0 {
		goto e7
	}
	gR = gN
e8:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+120)))
	gT = base.I32_extend8_s(gS)
	if gQ != 0 {
		goto e9
	}
	bE = bD
fa:
	gU = base.B2i32(f < gT) & base.B2i32(gT < base.I32_extend8_s(bE))
	if gU != 0 {
		goto fb
	}
	gV = gR
fc:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+121)))
	gX = base.I32_extend8_s(gW)
	if gU != 0 {
		goto fd
	}
	bF = bE
fe:
	gY = base.B2i32(f < gX) & base.B2i32(gX < base.I32_extend8_s(bF))
	if gY != 0 {
		goto ff
	}
	gZ = gV
fg:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+122)))
	g1 = base.I32_extend8_s(g0)
	if gY != 0 {
		goto fh
	}
	bG = bF
fi:
	g2 = base.B2i32(f < g1) & base.B2i32(g1 < base.I32_extend8_s(bG))
	if g2 != 0 {
		goto fj
	}
	bH = gZ
fk:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+123)))
	g3 = base.I32_extend8_s(it)
	if g2 != 0 {
		goto fl
	}
	g4 = bG
fm:
	if g3 < base.I32_extend8_s(g4) {
		goto fn
	}
	g5 = bH
fo:
	if f < g3 {
		goto fp
	}
	bI = bH
fq:
	if 0 <= bI {
		goto fr
	}
u:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	iv = iu + 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(iv)
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+124)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+140)))
	g9 = ix
	bJ = iw
	goto ag
dV:
	bl = fC
	goto dW
dX:
	fG = 1
	goto dY
dZ:
	bm = fD
	goto d0
d1:
	fK = 2
	goto d2
d3:
	bn = fH
	goto d4
d5:
	fO = 3
	goto d6
d7:
	bo = fL
	goto d8
d9:
	fS = 4
	goto ea
eb:
	bp = fP
	goto ec
ed:
	fW = 5
	goto ee
ef:
	bq = fT
	goto eg
eh:
	f0 = 6
	goto ei
ej:
	br = fX
	goto ek
el:
	f4 = 7
	goto em
en:
	bs = f1
	goto eo
ep:
	f8 = 8
	goto eq
er:
	bt = f5
	goto es
et:
	gc = 9
	goto eu
ev:
	bu = f9
	goto ew
ex:
	gg = 10
	goto ey
ez:
	bv = gd
	goto eA
eB:
	gk = 11
	goto eC
eD:
	bw = gh
	goto eE
eF:
	gp = 12
	goto eG
eH:
	bx = gl
	goto eI
eJ:
	gt = 13
	goto eK
eL:
	by = gq
	goto eM
eN:
	gx = 14
	goto eO
eP:
	bz = gu
	goto eQ
eR:
	gB = 15
	goto eS
eT:
	bA = gy
	goto eU
eV:
	gF = 16
	goto eW
eX:
	bB = gC
	goto eY
eZ:
	gJ = 17
	goto e0
e1:
	bC = gG
	goto e2
e3:
	gN = 18
	goto e4
e5:
	bD = gK
	goto e6
e7:
	gR = 19
	goto e8
e9:
	bE = gO
	goto fa
fb:
	gV = 20
	goto fc
fd:
	bF = gS
	goto fe
ff:
	gZ = 21
	goto fg
fh:
	bG = gW
	goto fi
fj:
	bH = 22
	goto fk
fl:
	g4 = g0
	goto fm
fn:
	g5 = 23
	goto fo
fp:
	bI = g5
	goto fq
fr:
	g6 = 1
	g7 = f + g6
	*(*uint8)(unsafe.Add(a, uint32(l6)+124)) = uint8(g7)
	*(*uint8)(unsafe.Add(a, uint32(bI+(l6+100)))) = uint8(g7)
	g8 = fB - g6
	if g8 != 0 {
		fB = g8
		goto dU
	}
	goto u
	goto u
}
func Fn10528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aw, d, f, ax, t, ay, u, P, v, Q, R, S, az, aA, l int32
	var T, U, V, W, X, w, Y, g, aB, x, aC, y, Z, z, aa, ab int32
	var ac, aD, aE, n, ad, ae, af, ag, ah, A, ai, o, i, j, aj, ak int32
	var al, B, C, am, aF, an, h, aG, k, ao, ap, aH, aI, c, D, E int32
	var aq, F, G, p, ar, H, aJ, aK, q, as, I, r, aL, e, at, J int32
	var aM, aN, K, au, s, L, aO, aP, N, aQ, aR, av int32
	O = 0
	aw = m.G0
	d = aw - 32
	m.G0 = d
	if base.B2i32(l1 == O)|base.B2i32(l2 < O) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if f == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ax == 0 {
		goto c
	}
	t = -1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+28))
	u = t * 12
	P = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = P + 1
	if ay <= v {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = 12
	S = u + R
	az = *(*int32)(unsafe.Add(a, uint32(Q+u+R)))
	if az < 0 {
		u = S
		P = v
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aA - 1
	l = S + Q
	T = l + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if W == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = 0
	if base.B2i32(X == w)|base.B2i32(U == w) == w {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483648
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = Y
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Y
	t = v
	goto i
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if g == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aB == 0 {
		goto d
	}
	x = -1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	y = x * 12
	Z = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = Z + 1
	if aC <= z {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = 12
	ac = y + ab
	aD = *(*int32)(unsafe.Add(a, uint32(aa+y+ab)))
	if aD < 0 {
		y = ac
		Z = z
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aE - 1
	n = ac + aa
	ad = n + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if af == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ag == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
f:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = 0
	if base.B2i32(ah == A)|base.B2i32(ae == A) == A {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483648
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = ai
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ai
	x = z
	goto m
k:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	goto l
d:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	if l2 == o {
		e = o
		goto a
	}
	i = 0
	j = o
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if i != 0 {
		goto r
	}
	B = 0
s:
	C = aj + B<<4 + 16
	am = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	an = 1
	h = am + an
	switch aF - an {
	case 0:
		e = j
		goto a
	default:
		C = C + 16
		am = h
		goto t
	case 4:
		goto u
	}
o:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	goto p
a:
	if l2 <= e {
		goto b
	}
	at = l2 - e
	if at&1 != 0 {
		goto v
	}
	K = e
w:
	if at == 1 {
		goto b
	}
	au = l2 - K
	s = l1 + K<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 0 {
		goto y
	}
z:
	N = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if N != 0 {
		goto A
	}
B:
	av = au - 2
	if av != 0 {
		au = av
		s = s + 8
		goto x
	}
	goto b
C:
	e = r
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(aj+i<<4)+12))
	if i < ak {
		goto D
	}
	al = i
E:
	B = al
	goto s
D:
	al = ak
	goto E
u:
	if h-1 <= -2 {
		e = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+j<<2)))
	k = d + 16
	m.StepsLeft = b - 1
	Fn10525(m, l0, h, aG, k)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ao == 0 {
		goto F
	}
	as = ao
G:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	I = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	m.StepsLeft = b - 1
	Fn8594(m, d+28, as, d+12, d+8, 0, d+16)
	a = m.M
	b = m.StepsLeft
	r = j + I
	if l2 <= r {
		e = r
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aL <= 0 {
		i = h
		j = r
		goto q
	}
	goto C
F:
	ap = 0
	aH = 4
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI <= ap {
		goto H
	}
I:
	q = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = q
	as = q
	goto G
H:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	E = D * 12
	if E == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	F = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F == 0 {
		goto L
	}
	G = F
M:
	p = G
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	ar = p + 12
	if uint32(ar) < uint32(E+G) {
		p = ar
		goto N
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(D), float32(0.5)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if H < aK {
		goto h
	}
	q = c
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	q = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	goto h
K:
	aq = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	G = aq
	goto M
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	if J != 0 {
		goto O
	}
P:
	K = e + 1
	goto w
O:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	goto P
y:
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn10529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ay, d, e, az, p, aA, q, L, r, N, O, P, aB, aC, j int32
	var Q, R, S, T, U, s, V, f, aD, t, aE, u, W, v, X, Y int32
	var Z, aF, aG, k, aa, ab, ac, ad, ae, w, af, ag, ah, x, h, ai int32
	var aj, ak, y, z, al, aH, am, g, an, A, aI, aJ, ao, B, i, ap int32
	var aq, aK, aL, c, C, D, ar, E, F, l, as, G, aM, aN, n, at int32
	var H, I, au, aO, av, J, aw, ax, aP, o, aQ int32
	K = 0
	ay = m.G0
	d = ay - 32
	m.G0 = d
	if base.B2i32(l1 == K)|base.B2i32(l2 < K) != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if e == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if az == 0 {
		goto b
	}
	p = -1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = p * 12
	L = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = L + 1
	if aA <= r {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = 12
	P = q + O
	aB = *(*int32)(unsafe.Add(a, uint32(N+q+O)))
	if aB < 0 {
		q = P
		L = r
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC - 1
	j = P + N
	Q = j + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if T == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
d:
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = 0
	if base.B2i32(U == s)|base.B2i32(R == s) == s {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	V = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = V
	*(*int32)(unsafe.Add(a, uint32(j+8))) = V
	p = r
	goto i
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if f == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aD == 0 {
		goto c
	}
	t = -1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	u = t * 12
	W = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = W + 1
	if aE <= v {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = 12
	Z = u + Y
	aF = *(*int32)(unsafe.Add(a, uint32(X+u+Y)))
	if aF < 0 {
		u = Z
		W = v
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aG - 1
	k = Z + X
	aa = k + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ac == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ad == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
e:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = 0
	if base.B2i32(ae == w)|base.B2i32(ab == w) == w {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483648
	af = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = af
	*(*int32)(unsafe.Add(a, uint32(k+8))) = af
	t = v
	goto m
k:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	goto l
c:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	if l2 == ag {
		goto a
	}
	ah = 0
	x = ah
	h = ah
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if h != 0 {
		goto r
	}
	y = 0
s:
	z = ai + y<<4 + 16
	al = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	am = 1
	g = al + am
	switch aH - am {
	case 0:
		goto a
	default:
		z = z + 16
		al = g
		goto t
	case 4:
		goto u
	}
o:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	goto p
v:
	if au <= I {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+207)) = J
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if aw&1 != 0 {
		goto w
	}
	ax = aw & 30
x:
	*(*uint16)(unsafe.Add(a, uint32(l0)+124)) = uint16(ax)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	m.StepsLeft = b - 1
	Fn8591(m, aP)
	a = m.M
	b = m.StepsLeft
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = o
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn8591(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = o
	goto a
r:
	aj = *(*int32)(unsafe.Add(a, uint32(ai+h<<4)+12))
	if h < aj {
		goto y
	}
	ak = h
z:
	y = ak
	goto s
y:
	ak = aj
	goto z
u:
	if g-1 <= -2 {
		goto a
	}
	an = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1+x<<2)))
	if A == an {
		B = an
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	m.StepsLeft = b - 1
	ao = m.T0[aJ].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		B = ao
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 7
	B = 0
f:
	i = d + 16
	m.StepsLeft = b - 1
	Fn10525(m, l0, g, B, i)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ap == 0 {
		goto A
	}
	at = ap
B:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	I = 0
	m.StepsLeft = b - 1
	Fn8594(m, d+28, at, d+12, d+8, I, d+16)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = base.B2i32(au <= I)
	av = x + H
	if aO&base.B2i32(av < l2) != 0 {
		x = av
		h = g
		goto q
	}
	goto v
A:
	aq = 0
	aK = 4
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL <= aq {
		goto C
	}
D:
	n = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = n
	at = n
	goto B
C:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	C = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	D = C * 12
	if D == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	E = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto G
	}
	F = E
H:
	l = F
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 0
	as = l + 12
	if uint32(as) < uint32(D+F) {
		l = as
		goto I
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(C), float32(0.5)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if G < aN {
		goto h
	}
	n = c
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	n = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	goto h
F:
	ar = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	F = ar
	goto H
w:
	ax = 2
	goto x
}
func Fn10699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, X, c, Y, r, Z, s, t, n, o, p, aa, ab, ac, ad, i int32
	var ae, af, u, j, h, ag, v, w, ah, x, ai, aj, d, ak, y, al int32
	var am, an, z, f, A, B, ao, ap, aq, C, ar, D, as, E, F, at int32
	var au, G, av, H, aw, I, ax, ay, J, az, aA, e, aB, q, aC, aD int32
	var K, g, L, N, aE, aF, aG, O, aH, P, aI, Q, R, aJ, aK, S int32
	var aL, T, aM, U, aN, aO, V, W, l int32
	_, _, _, _ = ai, al, az, aC
	k = 0
	X = m.G0
	c = X + -64
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < Y {
		l = k
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if Z == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s <= 0 {
		l = 1
		goto c
	}
	t = s
n:
	n = k
	o = k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if aa != 0 {
		goto p
	}
	i = p
q:
	if i == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae&af == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto r
	}
	h = u
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ag {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w != 0 {
		goto t
	}
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = 0
	m.StepsLeft = b - 1
	az = Fn8749(m, c, ay, J, -1)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA <= J {
		goto u
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&4 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = aK - 4
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aL - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = aM - 4
	if U == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aN {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= aO {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
a:
	V = 1
	W = n + V
	if t != W {
		n = W
		o = o + 4
		goto o
	}
	l = V
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return l
l:
	l = 1
	goto c
m:
	t = 1
	goto n
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ab <= n {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+o)))
	i = ad
	goto q
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
r:
	m.StepsLeft = b - 1
	j = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 25907572
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	h = j
	goto s
t:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	x = 0
	m.StepsLeft = b - 1
	ai = Fn8749(m, c, w, x, -1)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj <= x {
		goto w
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if at&4 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = au - 4
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = aw - 4
	if I == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	m.StepsLeft = b - 1
	Fn8933(m, F, d, l3)
	a = m.M
	b = m.StepsLeft
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
w:
	m.StepsLeft = b - 1
	d = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto x
	}
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	y = 0
	m.StepsLeft = b - 1
	al = Fn8750(m, d+4, c, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y < an {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if z != 0 {
		F = z
		goto h
	}
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto y
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 6433
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25857440
	m.StepsLeft = b - 1
	B = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	if B == A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao <= 0 {
		F = f
		goto h
	}
	m.StepsLeft = b - 1
	Fn8930(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ap&4 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = aq - 4
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = as - 4
	if E == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto A
j:
	m.StepsLeft = b - 1
	Fn8933(m, R, e, l3)
	a = m.M
	b = m.StepsLeft
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
u:
	m.StepsLeft = b - 1
	e = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto B
	}
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	q = 0
	m.StepsLeft = b - 1
	aC = Fn8750(m, e+4, c, q)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(q)
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q < aD {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K != 0 {
		R = K
		goto j
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto C
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 6433
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25857440
	m.StepsLeft = b - 1
	N = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	if N == L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
E:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aE <= 0 {
		R = g
		goto j
	}
	m.StepsLeft = b - 1
	Fn8930(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aF&4 == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = aG - 4
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aH - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = aI - 4
	if Q == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto k
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto E
}
func Fn10799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bK, c, y, bL, bM, i, j, bN, k, ag, d, ah, bO, z, bP, ai int32
	var aj, ak, e, bQ, bR, al, A, B, bS, am, bT, bU, l, an, ao, C int32
	var ap, aq, bV, bW, ar, bX, t, as, bY, at, bZ, au, av, b0, D, b1 int32
	var aw, ax, ay, f, b2, b3, az, E, F, b4, aA, b5, b6, n, aB, aC int32
	var G, aD, aE, b7, b8, aF, b9, u, aG, ca, aH, cb, aI, aJ, cc, H int32
	var cd, aK, aL, aM, g, ce, cf, aN, I, J, cg, aO, ch, ci, o, aP int32
	var aQ, K, aR, aS, cj, ck, aT, cl, v, aU, cm, aV, cn, aW, aX, co int32
	var L, cp, aY, aZ, a0, h, cq, cr, a1, N, O, cs, a2, ct, cu, p int32
	var a3, a4, P, a5, a6, cv, cw, a7, cx, w, a8, cy, a9, cz, ba, cA int32
	var bb, Q, cB, cC, bc, bd, cD, be, R, cE, cF, bf, r, bg, bh, bi int32
	var bj, S, cG, T, bk, cH, U, bl, s, cI, bm, bn, bo, bp, bq, V int32
	var cJ, W, br, cK, X, bs, cL, bt, q, Y, bu, bv, bw, bx, by, Z int32
	var cM, aa, bz, cN, ab, bA, cO, bB, ac, bC, bD, bE, bF, bG, ad, cP int32
	var ae, bH, cQ, af, bI, cR, bJ, x int32
	_, _, _, _ = bQ, b2, ce, cq
	bK = m.G0
	c = bK - 224
	m.G0 = c
	y = 2
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bL != y {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	x = y
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return x
y:
	i = c + 160
	m.StepsLeft = b - 1
	Fn10798(m, i, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	j = c + 96
	m.StepsLeft = b - 1
	Fn10798(m, j, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bN {
		q = y
		goto b
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(k)
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c - -64
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	d = c + 48
	ah = 1
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k < bO {
		goto z
	}
A:
	au = 1
	av = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if av < b0 {
		goto B
	}
C:
	aI = -1
	aJ = 0
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aJ < cc {
		goto D
	}
E:
	aW = 1
	aX = 0
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aX < co {
		goto F
	}
G:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ba <= 0 {
		r = 1
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bb = ba
	Q = cA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC != 0 {
		goto I
	}
	bc = bb - 1
	if bc != 0 {
		bb = bc
		Q = Q + 4
		goto H
	}
	r = 1
c:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg <= 0 {
		s = r
		goto h
	}
	bh = 0
	bi = bh
	bj = bg
	S = bh
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(cG+S)))
	bk = 0
	if base.B2i32(T == bk)|base.B2i32(T == 25542640) == bk {
		goto K
	}
	U = bj
L:
	bl = bi + 1
	if bl < U {
		bi = bl
		bj = U
		S = S + 4
		goto J
	}
	s = r
h:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cI == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bm == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
i:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < bn {
		goto M
	}
N:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if cL == 0 {
		q = s
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bt == 25542640 {
		q = s
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	q = s
b:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bu = 0
	if base.B2i32(Y == bu)|base.B2i32(Y == 25542640) == bu {
		goto O
	}
P:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if 0 < bv {
		goto Q
	}
R:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if cO == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bB == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+212))
	bC = 0
	if base.B2i32(ac == bC)|base.B2i32(ac == 25542640) == bC {
		goto S
	}
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if 0 < bD {
		goto U
	}
V:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if cR == 0 {
		x = q
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if bJ == 25542640 {
		x = q
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	x = q
	goto a
w:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bM != 2 {
		goto y
	}
	goto x
z:
	z = k
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(bP+z<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = base.B2i32(e <= 0)
	if e <= 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = e
	A = bR
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if ak != bS {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bT + ah*aj
d:
	at = z + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if at < bZ {
		z = at
		goto W
	}
	goto A
k:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU == e {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	t = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto ab
	}
ac:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bY+as<<2))) = t
	goto d
Y:
	am = al - 1
	if am != 0 {
		al = am
		A = A + 4
		goto X
	}
	goto k
Z:
	if e == 8 {
		goto ad
	}
	l = e << 1
ae:
	if l <= 0 {
		goto d
	}
	an = l << 2
	if an == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	ao = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto d
	}
	C = ao
ag:
	if e <= 0 {
		goto l
	}
	if uint32(e) < uint32(l) {
		goto ah
	}
	ap = l
ai:
	aq = ap << 2
	if aq == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, C, bV, aq)
l:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bW == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
m:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	goto aa
ad:
	l = 32
	goto ae
af:
	C = 25542640
	goto ag
ah:
	ap = e
	goto ai
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ah * aj
	goto ac
B:
	D = av
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b1+D<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = base.B2i32(f <= 0)
	if f <= 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = f
	E = b3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if ay != b4 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b5 + au*ax
e:
	aH = D + 1
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aH < cb {
		D = aH
		goto aj
	}
	goto C
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b6 == f {
		goto am
	}
an:
	m.StepsLeft = b - 1
	u = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto ao
	}
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ca+aG<<2))) = u
	goto e
al:
	aA = az - 1
	if aA != 0 {
		az = aA
		E = E + 4
		goto ak
	}
	goto n
am:
	if f == 8 {
		goto aq
	}
	n = f << 1
ar:
	if n <= 0 {
		goto e
	}
	aB = n << 2
	if aB == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	aC = Fn1061(m, aB)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto e
	}
	G = aC
at:
	if f <= 0 {
		goto o
	}
	if uint32(f) < uint32(n) {
		goto au
	}
	aD = n
av:
	aE = aD << 2
	if aE == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, G, b7, aE)
o:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if b8 == 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aF == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
p:
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	goto an
aq:
	n = 32
	goto ar
as:
	G = 25542640
	goto at
au:
	aD = f
	goto av
ao:
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = au * ax
	goto ap
D:
	H = aJ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(cd+H<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = base.B2i32(g <= 0)
	if g <= 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = g
	I = cf
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if aM != cg {
		goto ay
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ch + aI*aL
f:
	aV = H + 1
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV < cn {
		H = aV
		goto aw
	}
	goto E
q:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ci == g {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	v = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto aB
	}
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cm+aU<<2))) = v
	goto f
ay:
	aO = aN - 1
	if aO != 0 {
		aN = aO
		I = I + 4
		goto ax
	}
	goto q
az:
	if g == 8 {
		goto aD
	}
	o = g << 1
aE:
	if o <= 0 {
		goto f
	}
	aP = o << 2
	if aP == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	aQ = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto f
	}
	K = aQ
aG:
	if g <= 0 {
		goto r
	}
	if uint32(g) < uint32(o) {
		goto aH
	}
	aR = o
aI:
	aS = aR << 2
	if aS == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, K, cj, aS)
r:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ck == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aT == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
s:
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	goto aA
aD:
	o = 32
	goto aE
aF:
	K = 25542640
	goto aG
aH:
	aR = g
	goto aI
aB:
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aI * aL
	goto aC
F:
	L = aX
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(cp+L<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = base.B2i32(h <= 0)
	if h <= 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = h
	N = cr
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if a0 != cs {
		goto aL
	}
	ct = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ct + aW*aZ
g:
	a9 = L + 1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a9 < cz {
		L = a9
		goto aJ
	}
	goto G
t:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu == h {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	w = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto aO
	}
aP:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cy+a8<<2))) = w
	goto g
aL:
	a2 = a1 - 1
	if a2 != 0 {
		a1 = a2
		N = N + 4
		goto aK
	}
	goto t
aM:
	if h == 8 {
		goto aQ
	}
	p = h << 1
aR:
	if p <= 0 {
		goto g
	}
	a3 = p << 2
	if a3 == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	a4 = Fn1061(m, a3)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto g
	}
	P = a4
aT:
	if h <= 0 {
		goto u
	}
	if uint32(h) < uint32(p) {
		goto aU
	}
	a5 = p
aV:
	a6 = a5 << 2
	if a6 == 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, P, cv, a6)
u:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cw == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
v:
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	goto aN
aQ:
	p = 32
	goto aR
aS:
	P = 25542640
	goto aT
aU:
	a5 = h
	goto aV
aO:
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aW * aZ
	goto aP
I:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd <= 0 {
		goto aW
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = bd
	R = cD
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if cF != 0 {
		goto aY
	}
	bf = be - 1
	if bf != 0 {
		be = bf
		R = R + 4
		goto aX
	}
	r = 0
	goto c
aW:
	s = 0
	goto h
aY:
	r = 2
	goto c
K:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cH
	goto L
M:
	bo = 0
	bp = bo
	bq = bn
	V = bo
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W = *(*int32)(unsafe.Add(a, uint32(cJ+V)))
	br = 0
	if base.B2i32(W == br)|base.B2i32(W == 25542640) == br {
		goto a0
	}
	X = bq
a1:
	bs = bp + 1
	if bs < X {
		bp = bs
		bq = X
		V = V + 4
		goto aZ
	}
	goto N
a0:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = cK
	goto a1
O:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	bw = 0
	bx = bw
	by = bv
	Z = bw
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aa = *(*int32)(unsafe.Add(a, uint32(cM+Z)))
	bz = 0
	if base.B2i32(aa == bz)|base.B2i32(aa == 25542640) == bz {
		goto a3
	}
	ab = by
a4:
	bA = bx + 1
	if bA < ab {
		bx = bA
		by = ab
		Z = Z + 4
		goto a2
	}
	goto R
a3:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ab = cN
	goto a4
S:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	bE = 0
	bF = bE
	bG = bD
	ad = bE
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ae = *(*int32)(unsafe.Add(a, uint32(cP+ad)))
	bH = 0
	if base.B2i32(ae == bH)|base.B2i32(ae == 25542640) == bH {
		goto a6
	}
	af = bG
a7:
	bI = bF + 1
	if bI < af {
		bF = bI
		bG = af
		ad = ad + 4
		goto a5
	}
	goto V
a6:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	af = cQ
	goto a7
}
func Fn10821(m *base.Module, l0 int32, l1 int32) float64 {
	d := m.StepsLeft
	a := m.M
	var b, P, l, n, av, h, aw, o, p, ax, Q, q, R, S, ay, T int32
	var r, U, V, az, W, s, X, j, aA, t, u, aB, Y, v, Z, w int32
	var aC, x, y, aD, aa, z, ab, ac, e, f, g, ad, c, i, A, B int32
	var aE, ae, C, aF, af, D, ag, aG, E, F, aH, ah, G, ai, aj, ak int32
	var al, am, an, aI, aJ, aK, aL, ao, H, ap int32
	var I, k float64
	var aq, ar, J, as, K, L, at, au, N, O, aM int64
	b = 0
	I = float64(0)
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < P {
		k = I
		goto b
	}
	l = b
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	n = l + 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0+l))))
	if av != 0 {
		l = n
		goto i
	}
	switch (n-2)>>1 - 10 {
	case 0, 6:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	m.StepsLeft = d
	return float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	m.StepsLeft = d
	return float64(0)
b:
	m.StepsLeft = d
	return k
j:
	h = -1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	o = aw - 48
	if 10 <= uint32(o&65535) {
		goto k
	}
	p = o
l:
	if p < 0 {
		e = 0
		f = h
		g = b
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	Q = ax - 48
	if 10 <= uint32(Q&65535) {
		goto m
	}
	q = Q
n:
	if q < 0 {
		e = o
		f = h
		g = b
		goto a
	}
	R = 10
	S = q + p*R
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	T = ay - 48
	if uint32(R) <= uint32(T&65535) {
		goto o
	}
	r = T
p:
	if r < 0 {
		e = S
		f = h
		g = b
		goto a
	}
	U = 10
	V = r + S*U
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	W = az - 48
	if uint32(U) <= uint32(W&65535) {
		goto q
	}
	s = W
r:
	if s < 0 {
		e = V
		f = h
		g = b
		goto a
	}
	X = 10
	j = s + V*X
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	t = aA - 48
	if uint32(X) <= uint32(t&65535) {
		goto s
	}
	u = t
t:
	if u < 0 {
		ab = 0
		goto d
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	Y = aB - 48
	if 10 <= uint32(Y&65535) {
		goto u
	}
	v = Y
v:
	if v < 0 {
		ab = t
		goto d
	}
	Z = 10
	w = v + u*Z - 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	x = aC - 48
	if uint32(Z) <= uint32(x&65535) {
		goto w
	}
	y = x
x:
	if y < 0 {
		e = j
		f = w
		g = b
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	aa = aD - 48
	if 10 <= uint32(aa&65535) {
		goto y
	}
	z = aa
z:
	if z < 0 {
		e = j
		f = w
		g = x
		goto a
	}
	c = j
	i = P
	A = w
	B = z + y*10
e:
	if n != 34 {
		goto A
	}
	if 0 < i {
		k = I
		goto b
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ae = aE - 48
	if 10 <= uint32(ae&65535) {
		goto B
	}
	C = ae
C:
	if C < 0 {
		goto c
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	af = aF - 48
	if 10 <= uint32(af&65535) {
		goto D
	}
	D = af
E:
	if D < 0 {
		goto c
	}
	ag = 10
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	E = aG - 48
	if uint32(ag) <= uint32(E&65535) {
		goto F
	}
	F = E
G:
	if F < 0 {
		ai = 0
		goto f
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	ah = aH - 48
	if 10 <= uint32(ah&65535) {
		goto H
	}
	G = ah
I:
	if G < 0 {
		ai = E
		goto f
	}
	ak = G + F*10
	al = i
J:
	am = al
	aq = base.I64_extend_i32_u((D + C*ag) * 3600000)
	ar = base.I64_extend_i32_u(ak * 60000)
K:
	if 0 < am {
		k = I
		goto b
	}
	J = base.I64_extend_i32_u(c) - 1
	as = J * 365
	if c == 0 {
		goto L
	}
	an = base.I32_wrap_i64(J)
	aI = base.I32_div_u_s(an, int32(400))
	K = base.I64_extend_i32_u(aI) + (as + int64(uint64(J)>>2)&1073741823) + 1721423
	aJ = base.I32_div_u_s(an, int32(100))
	L = base.I64_extend_i32_u(aJ)
	if c&3 != 0 {
		N = K
		O = L
		H = 0
		goto g
	}
	aK = base.I32_rem_u_s(c, int32(100))
	if aK == 0 {
		at = K
		au = L
		goto h
	}
	N = K
	O = L
	H = 12
g:
	ap = 1
	aM = int64(*(*int16)(unsafe.Add(a, uint32(H<<(uint(ap)%32)+A<<(uint(ap)%32))+uint32(_consts[94]))))
	k = base.F64_convert_i64_s(ar + aq + (aM+(base.I64_extend_i32_u(B)+N-O))*86400000 - 210866630400000)
	goto b
a:
	ad = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	c = e
	i = ad
	A = f
	B = g
	goto e
k:
	p = h
	goto l
m:
	q = -1
	goto n
o:
	r = -1
	goto p
q:
	s = -1
	goto r
d:
	ac = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	c = j
	i = ac
	A = ab - 1
	B = b
	goto e
s:
	u = -1
	goto t
u:
	v = -1
	goto v
w:
	y = -1
	goto x
y:
	z = -1
	goto z
A:
	am = i
	aq = 0
	ar = 0
	goto K
B:
	C = -1
	goto C
D:
	D = -1
	goto E
f:
	aj = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	ak = ai
	al = aj
	goto J
F:
	F = -1
	goto G
H:
	G = -1
	goto I
h:
	aL = base.I32_rem_u_s(c, int32(400))
	if aL != 0 {
		goto M
	}
	ao = 12
N:
	N = at
	O = au
	H = ao
	goto g
L:
	at = as + 1721421
	au = -1
	goto h
M:
	ao = 0
	goto N
}
func Fn10842(m *base.Module, l0 float64) float64 {
	n := m.M
	var o int64
	var i, f, d, H, p, j, b, q int32
	var r, s, I, J, K, t, u, v, g, h, w, a, k, x, c, y float64
	var z, A, e, B, C, l, D, E, F, G float64
	_ = H
	o = base.I64_reinterpret_f64(l0)
	i = base.I32_wrap_i64(int64(uint64(o) >> 32))
	f = i & -2147483648
	d = i & 2147483647
	if 1078159482 <= uint32(d) {
		goto e
	}
	if 1071001155 <= uint32(d) {
		goto f
	}
	if 1016070143 < uint32(d) {
		goto g
	}
	K = *(*float64)(unsafe.Add(n, _consts[95]))
	t = base.F64_add(l0, K)
	return base.F64_sub(l0, base.F64_sub(t, t))
c:
	return G
d:
	x = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, x)
	y = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	z = base.F64_sub(float64(3), base.F64_mul(x, y))
	A = base.F64_mul(c, base.F64_div(base.F64_sub(y, z), base.F64_sub(float64(6), base.F64_mul(a, z))))
	if b == 0 {
		goto h
	}
	e = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(A, k)), k), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	q = b << 20
	C = base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1072693248) << 32)
	if uint32(b-57) <= 4294967237 {
		goto k
	}
	if uint32(b) <= 19 {
		goto l
	}
	E = base.F64_add(e, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-q)<<32))
	F = float64(1)
m:
	G = base.F64_mul(base.F64_add(base.F64_sub(a, E), F), C)
	goto c
a:
	w = base.F64_sub(h, g)
	a = w
	k = base.F64_sub(base.F64_sub(h, w), g)
	b = j
	goto d
b:
	if f != 0 {
		goto n
	}
	u = float64(0.5)
o:
	p = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), u))
	v = base.F64_convert_i32_s(p)
	g = base.F64_mul(v, float64(1.9082149292705877e-10))
	j = p
	h = base.F64_add(l0, base.F64_mul(v, float64(-0.6931471803691238)))
	goto a
e:
	if uint32(d) < 1082535490 {
		goto p
	}
	if 2146435072 <= uint32(d) {
		goto q
	}
	if base.F64_gt(l0, float64(709.782712893384)) != 0 {
		H = 25936976
		I = *(*float64)(unsafe.Add(n, _consts[95]))
		J = *(*float64)(unsafe.Add(n, _consts[95]))
		return base.F64_mul(I, J)
	}
p:
	if base.F64_lt(base.F64_add(l0, float64(1e-300)), float64(0)) == 0 {
		goto b
	}
	if f != 0 {
		G = float64(-1)
		goto c
	}
	goto b
q:
	if f != 0 {
		goto r
	}
	r = l0
s:
	if base.I32_wrap_i64(o)|i&1048575 != 0 {
		goto t
	}
	s = r
u:
	return s
r:
	r = float64(-1)
	goto s
t:
	s = base.F64_add(l0, l0)
	goto u
f:
	if 1072734897 < uint32(d) {
		goto b
	}
	if f != 0 {
		g = float64(-1.9082149292705877e-10)
		j = -1
		h = base.F64_add(l0, float64(0.6931471803691238))
		goto a
	}
	g = float64(1.9082149292705877e-10)
	j = 1
	h = base.F64_add(l0, float64(-0.6931471803691238))
	goto a
g:
	a = l0
	k = float64(0)
	b = 0
	goto d
n:
	u = float64(-0.5)
	goto o
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, A), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto v
	}
	B = base.F64_sub(a, e)
	return base.F64_add(base.F64_add(B, B), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, e), float64(0.5)), float64(-0.5))
v:
	return base.F64_mul(base.F64_sub(e, base.F64_add(a, float64(0.5))), float64(-2))
k:
	l = base.F64_add(base.F64_sub(a, e), float64(1))
	if b == 1024 {
		goto w
	}
	D = base.F64_mul(l, C)
x:
	return base.F64_add(D, float64(-1))
w:
	D = base.F64_mul(base.F64_add(l, l), float64(8.98846567431158e+307))
	goto x
l:
	E = e
	F = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(b)%32))) << 32)
	goto m
}
func Fn10878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, ao, l, ap, aq, r, R, S, ar, s, cb, as, T, U, e int32
	var at, t, au, cc, av, cd, u, ce, cf, aw, cg, ch, ax, ay, az, aA int32
	var aB, aC, aD, ci, V, aE, aF, aG, aH, aI, aJ, aK, n, aL, aM, aN int32
	var aO, aP, aQ, aR, v, aS, aT, aU, cj, aV, aW, aX, aY, aZ, a0, a1 int32
	var W, a2, w, X, a3, ck, a4, a5, a6, x, y, cl, a7, a8, cm, a9 int32
	var Y, cn, ba, co, bb, Z, aa, bc, z, bd, A, be, ab, ac, B, cp int32
	var bf, bg, cq, j, bh, bi, bj, bk, bl, bm, bn, C, bo, bp, bq, cr int32
	var br, bs, bt, bu, bv, bw, bx, ad, by, D, ae, bz, cs, bA, bB, bC int32
	var E, F, ct, bD, bE, cu, bF, G, H, bG, o, p, cv, af, bH, bI int32
	var f, ag, ah, bJ, cw, I, cx, ai, bK, k, q, J, d, aj, bL, K int32
	var bM, cy, bN, ak, al, g, bO, L, bP, cz, bQ, cA, N, cB, cC, bR int32
	var cD, cE, bS, bT, bU, bV, cF, cG, bW, bX, cH, bY, bZ, b0, O, b1 int32
	var b2, b3, cI, cJ, am, b4, b5, cK, P, cL, b6, an, Q, cM, b7, b8 int32
	var cN, h int32
	var cO, b9, cP, ca int64
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	ao = i + c
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	aq = l + ap
	if ao < aq {
		h = 0
		goto a
	}
	if l < i {
		goto i
	}
	V = c
	aE = aq
	aF = ap
	aG = ao
j:
	aH = 0
	if aE < aG {
		goto k
	}
	bb = V
	Z = aF
	aa = aH
l:
	bc = 2
	z = *(*int32)(unsafe.Add(a, uint32(l1+Z<<(uint(bc)%32))))
	bd = l0 + bb<<(uint(bc)%32)
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	if Z == 1 {
		goto m
	}
	j = base.I32_div_u_s(A, z+1)
	if j <= 2 {
		goto n
	}
	bj = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if bl <= 0 {
		goto o
	}
	bm = 2
	bn = 0
	C = 4
	bo = bn
	bp = bn
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = C + (l0 + (bj<<(uint(bm)%32) - bk<<(uint(bm)%32)))
	cr = *(*int32)(unsafe.Add(a, uint32(bq)))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l1+C))))
	ca = base.I64_extend_i32_u(bo) + cP*base.I64_extend_i32_u(j)
	br = 268435455
	bs = cr - base.I32_wrap_i64(ca)&br
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs & br
	bt = base.I32_wrap_i64(int64(uint64(ca)>>28)) + int32(uint32(bs)>>31)
	bu = bp + 1
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if bu < bv {
		C = C + 4
		bo = bt
		bp = bu
		goto p
	}
	bw = bt
	bx = bv
q:
	ad = bx + (bj - bk)
	by = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if ad < by {
		goto r
	}
	E = by
s:
	if 0 < E {
		goto t
	}
	if E != 0 {
		goto b
	}
u:
	cu = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cu)
b:
	bF = j + aa
	if uint32(A) < uint32((j+1)*z) {
		h = bF
		goto a
	}
	G = bF
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	o = H + bG
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	cv = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	af = p + cv
	if o < af {
		goto d
	}
	if af < o {
		h = G
		goto a
	}
	bH = 2
	if p < H {
		goto w
	}
	bI = H
x:
	f = o
	ag = l1 + bG<<2
	ah = l0 + (o<<(uint(bH)%32) - p<<(uint(bH)%32))
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= bI {
		goto d
	}
	bJ = 0
	if f <= H {
		I = bJ
		goto e
	}
	if o < f {
		I = 0
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	I = cw
e:
	if base.B2i32(f <= p)|base.B2i32(af < f) == 0 {
		goto z
	}
	ai = bJ
A:
	if uint32(I) < uint32(ai) {
		goto d
	}
	bK = 4
	if uint32(I) <= uint32(ai) {
		f = f - 1
		ag = ag - bK
		ah = ah - bK
		goto y
	}
	h = G
a:
	m.StepsLeft = b
	return h & 65535
B:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = i - l
	if 128 < r+c {
		goto B
	}
	if 0 < c {
		goto C
	}
	ax = c
	ay = i
D:
	az = r << 2
	if az != 0 {
		goto E
	}
F:
	aA = ay - r
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aA)
	aB = ax + r
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aB)
	aC = base.I32_extend16_s(aB)
	aD = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	V = aC
	aE = aD + ci
	aF = aD
	aG = aC + base.I32_extend16_s(aA)
	goto j
C:
	R = c & 3
	if R != 0 {
		goto G
	}
	T = c
H:
	if 4 <= uint32(c) {
		goto I
	}
J:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	ax = ch
	ay = cg
	goto D
G:
	S = 2
	ar = R
	s = l0 + c<<(uint(S)%32)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s+(i<<(uint(S)%32)-l<<(uint(S)%32))))) = cb
	as = ar - 1
	if as != 0 {
		ar = as
		s = s - 4
		goto K
	}
	T = c - R
	goto H
I:
	U = 2
	e = T<<(uint(U)%32) + l0 - 12
	at = T + 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + (i<<(uint(U)%32) - l<<(uint(U)%32))
	au = 12
	cc = *(*int32)(unsafe.Add(a, uint32(e+au)))
	*(*int32)(unsafe.Add(a, uint32(t+au))) = cc
	av = 8
	cd = *(*int32)(unsafe.Add(a, uint32(e+av)))
	*(*int32)(unsafe.Add(a, uint32(t+av))) = cd
	u = 4
	ce = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(t+u))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	aw = at - u
	if u < aw {
		e = e - 16
		at = aw
		goto L
	}
	goto J
E:
	base.MemoryFill(m, l0+4, int32(0), az)
	goto F
k:
	aI = V
	aJ = aH
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0+aI<<(uint(aK)%32))))
	if n <= aK {
		goto N
	}
	aN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if aP <= 0 {
		goto O
	}
	aQ = 2
	aR = 0
	v = 4
	aS = aR
	aT = aR
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = v + (l0 + (aN<<(uint(aQ)%32) - aO<<(uint(aQ)%32)))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1+v))))
	b9 = base.I64_extend_i32_u(aS) + cO*base.I64_extend_i32_u(n)
	aV = 268435455
	aW = cj - base.I32_wrap_i64(b9)&aV
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW & aV
	aX = base.I32_wrap_i64(int64(uint64(b9)>>28)) + int32(uint32(aW)>>31)
	aY = aT + 1
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if aY < aZ {
		v = v + 4
		aS = aX
		aT = aY
		goto P
	}
	a0 = aX
	a1 = aZ
Q:
	W = a1 + (aN - aO)
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if W < a2 {
		goto R
	}
	x = a2
S:
	if 0 < x {
		goto T
	}
	if x != 0 {
		goto c
	}
U:
	cm = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cm)
c:
	a9 = n + aJ
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	cn = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	co = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if ba+co < Y+cn {
		aI = Y
		aJ = a9
		goto M
	}
	bb = Y
	Z = ba
	aa = a9
	goto l
N:
	if n <= 0 {
		goto c
	}
	aL = n
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn10882(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aM = aL - 1
	if aM != 0 {
		aL = aM
		goto V
	}
	goto c
O:
	a0 = 0
	a1 = aP
	goto Q
R:
	w = W<<2 + l0 + 4
	X = a0
	a3 = W
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = ck - X
	*(*int32)(unsafe.Add(a, uint32(w))) = a4 & 268435455
	a5 = a3 + 1
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if a5 < a6 {
		w = w + 4
		X = int32(uint32(a4) >> 31)
		a3 = a5
		goto W
	}
	x = a6
	goto S
T:
	y = x
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+y&65535<<2)))
	if cl != 0 {
		goto c
	}
	a7 = 1
	a8 = y - a7
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a8)
	if a7 < base.I32_extend16_s(y) {
		y = a8
		goto X
	}
	goto U
m:
	be = base.I32_div_u_s(A, z)
	*(*int32)(unsafe.Add(a, uint32(bd))) = A - be*z
	ab = be + aa
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < ac {
		goto Y
	}
	if ac != 0 {
		h = ab
		goto a
	}
Z:
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cq)
	h = ab
	goto a
Y:
	B = ac
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+B&65535<<2)))
	if cp != 0 {
		h = ab
		goto a
	}
	bf = 1
	bg = B - bf
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bg)
	if bf < base.I32_extend16_s(B) {
		B = bg
		goto aa
	}
	goto Z
n:
	if j <= 0 {
		goto b
	}
	bh = j
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn10882(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bi = bh - 1
	if bi != 0 {
		bh = bi
		goto ab
	}
	goto b
o:
	bw = 0
	bx = bl
	goto q
r:
	D = ad<<2 + l0 + 4
	ae = bw
	bz = ad
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	bA = cs - ae
	*(*int32)(unsafe.Add(a, uint32(D))) = bA & 268435455
	bB = bz + 1
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if bB < bC {
		D = D + 4
		ae = int32(uint32(bA) >> 31)
		bz = bB
		goto ac
	}
	E = bC
	goto s
t:
	F = E
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+F&65535<<2)))
	if ct != 0 {
		goto b
	}
	bD = 1
	bE = F - bD
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bE)
	if bD < base.I32_extend16_s(F) {
		F = bE
		goto ad
	}
	goto u
d:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if q < k {
		goto ae
	}
	bW = k
	bX = q
af:
	cH = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if cH <= 0 {
		goto f
	}
	bY = 2
	bZ = l0 + (base.I32_extend16_s(bX)<<(uint(bY)%32) - base.I32_extend16_s(bW)<<(uint(bY)%32))
	b0 = 0
	O = 4
	b1 = b0
	b2 = b0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = O + bZ
	cI = *(*int32)(unsafe.Add(a, uint32(b3)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	am = cI - (b2 + cJ)
	*(*int32)(unsafe.Add(a, uint32(b3))) = am & 268435455
	b4 = O + 4
	b5 = b1 + 1
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if b5 < cK {
		O = b4
		b1 = b5
		b2 = int32(uint32(am) >> 31)
		goto ag
	}
	if 0 <= am {
		goto f
	}
	P = b4 + bZ
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6 & 268435455
	if b6 < 0 {
		P = P + 4
		goto ah
	}
f:
	an = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < an {
		goto ai
	}
	if an != 0 {
		goto g
	}
h:
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cN)
g:
	G = G + 1
	goto v
w:
	bI = p
	goto x
z:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = cx
	goto A
aj:
	*(*int32)(unsafe.Add(a, _consts[9])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	J = k - q
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 128 < J+d {
		goto aj
	}
	if 0 < d {
		goto ak
	}
	bS = d
	bT = k
al:
	bU = J << 2
	if bU != 0 {
		goto am
	}
an:
	bV = bT - J
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bV)
	cF = bS + J
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cF)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	bW = bV
	bX = cG
	goto af
ak:
	if d&3 == 0 {
		goto ao
	}
	aj = 2
	bL = d & 3
	K = l0 + d<<(uint(aj)%32)
	bM = bL
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K+(k<<(uint(aj)%32)-q<<(uint(aj)%32))))) = cy
	bN = bM - 1
	if bN != 0 {
		K = K - 4
		bM = bN
		goto ap
	}
	ak = d - bL
aq:
	if 4 <= uint32(d) {
		goto ar
	}
as:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	bS = cE
	bT = cD
	goto al
ao:
	ak = d
	goto aq
ar:
	al = 2
	g = ak<<(uint(al)%32) + l0 - 12
	bO = ak + 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = g + (k<<(uint(al)%32) - q<<(uint(al)%32))
	bP = 12
	cz = *(*int32)(unsafe.Add(a, uint32(g+bP)))
	*(*int32)(unsafe.Add(a, uint32(L+bP))) = cz
	bQ = 8
	cA = *(*int32)(unsafe.Add(a, uint32(g+bQ)))
	*(*int32)(unsafe.Add(a, uint32(L+bQ))) = cA
	N = 4
	cB = *(*int32)(unsafe.Add(a, uint32(g+N)))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	bR = bO - N
	if N < bR {
		g = g - 16
		bO = bR
		goto at
	}
	goto as
am:
	base.MemoryFill(m, l0+4, int32(0), bU)
	goto an
ai:
	Q = an
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+Q&65535<<2)))
	if cM != 0 {
		goto g
	}
	b7 = 1
	b8 = Q - b7
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b8)
	if b7 < base.I32_extend16_s(Q) {
		Q = b8
		goto au
	}
	goto h
	goto h
}
