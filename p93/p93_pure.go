//go:build !arm64 && !amd64

package p93

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p92"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, N, ag, a0, a1, a2, a3, ah, ai, aj int64
	var a4, e, ak, al, am, an, o, a5, A, a6, a7, O, P, a8, a9, ao int32
	var u, ba, g, bb, bc, bd, be, bf, bg, v, ap, aq, bh, bi, bj, k int32
	var c, bk, bl, f, bm, ar, bn, B, bo, bp, w, bq, as, br, bs, bt int32
	var bu, bv, bw, bx, by, at, p, bz, bA, bB, bC, au, av, bD, bE, bF int32
	var aw, bG, bH, bI, q, ax, ay, bJ, az, C, bK, bL, aA, bM, D, d int32
	var Q, E, n, aB, x, bN, y, bO, F, aC, aD, R, S, T, bP, bQ int32
	var aE, aF, aG, z, U, aH, V, bR, bS, bT, G, bU, r, aI, aJ, bV int32
	var aK, H, bW, bX, aL, bY, I, bZ, b0, b1, b2, J, aM, aN, aO, b3 int32
	var b4, aP, aQ, W, b5, b6, aR, X, b7, s, K, b8, b9, L, t, ca int32
	var cb, cc, h, cd, Y, ce, cf, i, cg, Z, ch, ci, aS, aa, aT, ab int32
	var ac, cj, aU, ck, cl, j, cm, ad, cn, co, aV, cp, aW, l, ae, aX int32
	var aY, aZ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, ba, bq, bs, bt, bw, bA, bL, bR, bX, b1, cc, cl
	af = 0
	a4 = m.G0
	e = a4 - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	ak = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	al = l0
	am = ak
	N = af
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(al) {
		goto c
	}
	an = 16
	o = e + an
	a5 = m.G0
	A = a5 - an
	m.G0 = A
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(a7) <= uint32(a6) {
		P = 0
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn33(m, o, A+8)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		P = O
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(A)+8))
	a0 = int64(uint64(ag) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(a0)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = base.I32_wrap_i64(ag) & 7
	P = O
d:
	m.G0 = A + 16
	if P == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a8 == 1 {
		goto l
	}
	g = e + 16
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch bb {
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
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = bg
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	ap = v
q:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aq) < uint32(ap) {
		goto r
	}
s:
	ah = N
t:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = bi
	am = bh
	N = ah
	goto k
u:
	bj = m.G0
	k = bj - 16
	m.G0 = k
	c = base.I32_wrap_i64(N)
	if c == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk == 0 {
		goto b
	}
	bl = 1
	base.AtomicStore32_8(m, c, int32(88), bl)
	f = c - -64
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+92))))
	if bm == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+116))
	w = bp
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == bo {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w+12)))
	by = 1
	base.AtomicStore32_8(m, bx, int32(16), by)
	at = 8
	p = *(*int32)(unsafe.Add(a, uint32(w+at)))
	bz = 0
	bA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p)+1260)), base.Ui32(at)))
	bB = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+1276)), uint32(bB))
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	m.StepsLeft = b - 1
	au = Fn1044(m, bC)
	a = m.M
	b = m.StepsLeft
	if au == bz {
		goto z
	}
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG+40))) = au
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto u
l:
	a9 = m.G0
	ao = 16
	u = a9 - ao
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	m.StepsLeft = b - 1
	ba = Fn33(m, o, u+8)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + ao
	ah = a1
	goto t
p:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	v = bf + 4
	goto a
o:
	m.StepsLeft = b - 1
	a3 = Fn28(m, g)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	v = be + base.I32_wrap_i64(a3)
	goto a
n:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	v = bd + 8
	goto a
m:
	m.StepsLeft = b - 1
	a2 = Fn28(m, g)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = bc
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	goto s
b:
	m.G0 = k + 16
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	l = e + 4
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aX == aW {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ai = base.I64_extend_i32_u(aX) | base.I64_extend_i32_u(ae)<<32
B:
	aj = ai
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ != 0 {
		goto D
	}
E:
	m.G0 = e + 32
	m.StepsLeft = b
	return aj
F:
	bI = m.G0
	q = bI - 16
	m.G0 = q
	ax = c - -64
	m.StepsLeft = b - 1
	Fn627(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	az = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bJ
	m.StepsLeft = b - 1
	Fn628(m, ax)
	a = m.M
	b = m.StepsLeft
	C = ay
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == az {
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	bL = Fn1043(m, bK)
	a = m.M
	b = m.StepsLeft
	C = C + 4
	goto G
e:
	goto F
w:
	bn = m.G0
	B = bn - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	m.StepsLeft = b - 1
	Fn624(m, 8627643, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bq = Fn1046(m, f)
	a = m.M
	b = m.StepsLeft
	as = 0
	br = 25945264
	bs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(int32(1))))
	bt = base.AtomicNotify(m, as, br, int32(2147483647))
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+92))))
	if bv == as {
		goto e
	}
	bw = base.AtomicWait32(m, int32(0), int32(25945264), bu, int64(50000000))
	goto v
I:
	w = w + 16
	goto x
J:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH+40))) = aw
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, uint32(p)+1268))
	if base.B2i32(av == 2)|base.B2i32(uint32(av-4) < 4294967293) == 0 {
		goto L
	}
M:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	m.StepsLeft = b - 1
	aw = Fn1046(m, bF)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7353(m, p)
	a = m.M
	b = m.StepsLeft
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(p)+1268)) = 2
	bD = *(*int32)(unsafe.Add(a, uint32(p)+1264))
	m.StepsLeft = b - 1
	bE = Fn1033(m, bD)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto K
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	m.StepsLeft = b - 1
	aA = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto O
	}
	d = k + 4
	Q = c + 104
	if d != Q {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	bR = Fn1046(m, f)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = bT
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == bS {
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	cl = Fn1043(m, ck)
	a = m.M
	b = m.StepsLeft
	G = G + 4
	goto R
H:
	m.StepsLeft = b - 1
	Fn93(m, q+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 16
	goto N
O:
	bM = m.G0
	D = bM - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	m.StepsLeft = b - 1
	Fn624(m, 8627643, D)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	E = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = 2
	x = (E - n) >> (uint(aB) % 32)
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) <= uint32((bN-y)>>(uint(aB)%32)) {
		goto T
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 0 {
		goto U
	}
V:
	if 1073741824 <= uint32(x) {
		goto W
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bP - bQ
	aF = aE >> 1
	if uint32(x) < uint32(aF) {
		goto X
	}
	aG = x
Y:
	if 2147483644 <= uint32(aE) {
		goto Z
	}
	z = aG
aa:
	if 1073741824 <= uint32(z) {
		goto ab
	}
	if 1073741824 <= uint32(z) {
		goto ac
	}
	m.StepsLeft = b - 1
	U = Fn10869(m, z<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U + z<<2
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = E - n
	if V != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH + V
f:
	goto Q
T:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = bO - y
	if uint32(F>>2) < uint32(x) {
		goto af
	}
	S = E - n
	if S != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + S
	goto f
af:
	if F != 0 {
		goto ai
	}
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = n + F
	R = E - aD
	if R != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R + aC
	goto f
ai:
	base.MemoryCopy(m, y, n, F)
	goto aj
ak:
	base.MemoryCopy(m, aC, aD, R)
	goto al
ag:
	base.MemoryCopy(m, y, n, S)
	goto ah
U:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto V
W:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aG = aF
	goto Y
Z:
	z = 1073741823
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.MemoryCopy(m, aH, n, V)
	goto ae
am:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6729(m, cp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	m.StepsLeft = b - 1
	Fn93(m, f+88)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn179(m, f+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn179(m, f - -64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn93(m, f+52)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn93(m, f+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn625(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	goto am
S:
	bU = m.G0
	r = bU - 16
	m.G0 = r
	aI = c - -64
	m.StepsLeft = b - 1
	Fn627(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bV
	m.StepsLeft = b - 1
	Fn628(m, aI)
	a = m.M
	b = m.StepsLeft
	H = aJ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == aK {
		goto aq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	bX = Fn1043(m, bW)
	a = m.M
	b = m.StepsLeft
	H = H + 4
	goto ap
ar:
	m.StepsLeft = b - 1
	aL = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto as
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bZ
	b0 = 0
	base.AtomicStore32_8(m, c, int32(88), b0)
	m.StepsLeft = b - 1
	b1 = Fn1046(m, f)
	a = m.M
	b = m.StepsLeft
	b2 = m.G0
	J = b2 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k + 4
	aM = J + 12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		goto at
	}
au:
	m.G0 = J + 16
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+1300)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aP)+1296)) = aQ
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if W != 0 {
		goto av
	}
aw:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aR
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if X == aR {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	s = b7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == X+4 {
		goto ay
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if h != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if i != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aS != 0 {
		goto aD
	}
	ab = s
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ab != cj {
		ab = ac
		goto aE
	}
	aU = ac
aF:
	s = aU
	goto ax
aq:
	m.StepsLeft = b - 1
	Fn93(m, r+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 16
	goto ar
as:
	bY = m.G0
	I = bY - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	m.StepsLeft = b - 1
	Fn624(m, 8627643, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aO
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	goto aw
ay:
	K = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if K != 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto g
aG:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = m.G0
	L = b9 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = K
	t = b8
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		m.G0 = L + 16
		goto aH
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn190(m, L+12, ca)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	cc = Fn128(m, t+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	t = cb
	goto aI
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cd != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == h {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Y
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = h
h:
	goto aA
aB:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cg != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == i {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ch))) = Z
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = i
i:
	goto aC
aD:
	aa = aS
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aT != 0 {
		aa = aT
		goto aJ
	}
	aU = aa
	goto aF
an:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cm != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad == j {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ad
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = j
j:
	goto ao
A:
	if ae == 0 {
		ai = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	aj = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto E
}
func Fn204(m *base.Module, l0 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l := m.M
	var aW, u, j, aX, z, ai, aj, ak, k, aY, A, al, am, an, ao int32
	var B, aZ, C, ap, h, a, aq, d, q, r, e, n, ar, D, as, E float64
	var v, F, a0, a1, a2, G, H, at, I, au, J, K, av, a3, aw, w float64
	var ax, ay, x, L, p, N, a4, O, az, i, b, aA, f, s, t, g float64
	var o, aB, P, aC, Q, y, R, a5, a6, a7, S, T, aD, U, aE, V float64
	var W, aF, aG, X, aH, Y, Z float64
	var aI, aa, a8, a9, aJ, ab, aK, aL, ac, aM, aN, ad, aO, aP, ae, ba int64
	var bb, aQ, af, aR, aS, ag, aT, aU, ah, aV int64
	aW = m.G0
	u = aW - 16
	m.G0 = u
	B = base.F64_add(l0, float64(-11.458922815770109))
	m.StepsLeft = c - 1
	aZ = Fn578(m, B, float64(29.530588861))
	l = m.M
	c = m.StepsLeft
	C = base.F64_div(l0, float64(365.2425))
	if base.F64_gt(C, float64(0)) != 0 {
		ap = base.F64_add(C, float64(1))
	} else {
		ap = C
	}
	j = base.I32_trunc_sat_f64_s(ap)
	aX = base.I32_rem_s(j, int32(25))
	aI = base.I64_extend_i32_s(j)
	aa = aI + 2147483999
	a8 = base.I64_div_u_s(aa, int64(100))
	a9 = base.I64_div_u_s(aa, int64(400))
	z = j - 1820
	if 100 <= uint32(j-2051) {
		h = base.F64_convert_i32_s(j - 2000)
		if uint32(j-2006) < 45 {
			n = base.F64_div(base.F64_add(base.F64_add(base.F64_mul(h, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(h, float64(0.005589)), h)), float64(86400))
		} else {
			if uint32(j-1987) < 19 {
				n = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(h, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(h, float64(-0.060374)), h)), base.F64_mul(base.F64_mul(base.F64_mul(h, float64(0.0017275)), h), h)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(h, float64(0.000651814)), h), h), h)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(h, float64(2.373599e-05)), h), h), h), h)), float64(86400))
			} else {
				if aX != 0 {
					ai = 3
				} else {
					ai = 15
				}
				if ai&j != 0 {
					aJ = 181
				} else {
					aJ = 182
				}
				a = base.F64_div(base.F64_add(base.F64_convert_i64_s(aI*365-a8+int64(uint64(aa)>>2)+a9+aJ-520765234), float64(-693596)), float64(36525))
				if uint32(j-1900) < 87 {
					n = base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.000297)), float64(-2e-05)), base.F64_mul(a, base.F64_mul(a, float64(0.025184)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.181133))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.55304)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.861938))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.677066)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.212591)))))))))
				} else {
					if uint32(j-1800) < 100 {
						n = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.003844)), float64(-9e-06)), base.F64_mul(a, base.F64_mul(a, float64(0.083563)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.865736))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(4.867575)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(15.845535))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(31.332267)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(38.291999))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(28.316289)))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(11.636204))))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(2.043794))))))))))))
					} else {
						aj = j - 1700
						if uint32(aj) < 100 {
							q = base.F64_convert_i32_s(aj)
							n = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(q, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(q, float64(0.003336121)), q)), base.F64_mul(base.F64_mul(base.F64_mul(q, float64(-2.66484e-05)), q), q)), float64(86400))
						} else {
							ak = j - 1600
							if uint32(ak) < 100 {
								r = base.F64_convert_i32_s(ak)
								n = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(r, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(r, float64(-0.01532)), r)), base.F64_mul(base.F64_mul(base.F64_mul(r, float64(0.000140272128)), r), r)), float64(86400))
							} else {
								if uint32(j-500) < 1100 {
									e = base.F64_div(base.F64_convert_i32_s(j-1000), float64(100))
									n = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(e, float64(-556.01)), float64(1574.2)), base.F64_mul(e, base.F64_mul(e, float64(71.23472)))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(0.319781))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(-0.8503463)))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(-0.005050998))))))), base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, float64(0.0083572073)))))))), float64(86400))
								} else {
									if 999 <= uint32(j+499) {
										aq = base.F64_div(base.F64_convert_i32_s(z), float64(100))
										n = base.F64_div(base.F64_add(base.F64_mul(aq, base.F64_mul(aq, float64(32))), float64(-20)), float64(86400))
									} else {
										d = base.F64_div(base.F64_convert_i32_s(j), float64(100))
										n = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(d, float64(-1014.41)), float64(10583.6)), base.F64_mul(d, base.F64_mul(d, float64(33.78311)))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(-5.952053))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(-0.1798452)))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.022174192))))))), base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, base.F64_mul(d, float64(0.0090316521)))))))), float64(86400))
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		n = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-j), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(z*z), float64(10000)), float64(32)), float64(-20))), float64(86400))
	}
	ar = base.F64_div(base.F64_add(base.F64_add(l0, n), float64(-730120.5)), float64(36525))
	D = base.F64_div(B, float64(29.530588861))
	if base.F64_eq(aZ, float64(0)) != 0 {
		as = D
	} else {
		as = base.F64_add(D, float64(-1))
	}
	if base.F64_ge(B, float64(0)) != 0 {
		E = D
	} else {
		E = as
	}
	v = base.F64_add(E, base.F64_copysign(float64(0.49999999999999994), E))
	ab = base.I64_reinterpret_f64(v)
	aK = int64(uint64(ab) >> 52)
	aL = aK & 2047
	if 1074 < uint64(aL) {
		F = v
	} else {
		if uint64(aL) < 1023 {
			ac = 9223372036854775807
		} else {
			ac = int64(base.Ui64(int64(-1)) >> (uint(aK+13) % 64))
		}
		if ac&ab == 0 {
			F = v
		} else {
			*(*float64)(unsafe.Add(l, uint32(u)+8)) = base.F64_add(v, float64(1.329227995784916e+36))
			F = base.F64_reinterpret_i64((ac ^ -1) & ab)
		}
	}
	m.StepsLeft = c - 1
	a0 = Fn206(m, ar)
	l = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	a1 = Fn207(m, ar)
	l = m.M
	c = m.StepsLeft
	aM = -2147483648
	aN = base.I64_trunc_sat_f64_s(F)
	if aN <= aM {
		ad = aM
	} else {
		ad = aN
	}
	if 2147483647 <= ad {
		aO = 2147483647
	} else {
		aO = ad
	}
	m.StepsLeft = c - 1
	a2 = Fn208(m, base.I32_wrap_i64(aO))
	l = m.M
	c = m.StepsLeft
	G = base.F64_div(base.F64_sub(l0, a2), float64(29.530588861))
	H = base.F64_copysign(base.F64_sub(G, base.F64_trunc(G)), G)
	if base.F64_lt(H, float64(0)) != 0 {
		at = base.F64_add(H, float64(1))
	} else {
		at = H
	}
	I = float64(360)
	au = base.F64_mul(at, I)
	m.StepsLeft = c - 1
	J = Fn578(m, base.F64_sub(a0, a1), I)
	l = m.M
	c = m.StepsLeft
	if base.F64_lt(J, float64(0)) != 0 {
		K = base.F64_add(J, I)
	} else {
		K = J
	}
	if base.F64_gt(base.F64_abs(base.F64_sub(K, au)), float64(180)) != 0 {
		av = au
	} else {
		av = K
	}
	m.StepsLeft = c - 1
	a3 = Fn578(m, av, float64(360))
	l = m.M
	c = m.StepsLeft
	aw = base.F64_add(l0, base.F64_mul(a3, float64(-0.08202941350277777)))
	w = base.F64_add(aw, float64(2))
	if base.F64_lt(l0, w) != 0 {
		ax = l0
	} else {
		ax = w
	}
	if base.F64_ne(w, w) != 0 {
		ay = l0
	} else {
		ay = ax
	}
	x = base.F64_add(aw, float64(-2))
	L = ay
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		p = base.F64_add(x, base.F64_mul(base.F64_sub(L, x), float64(0.5)))
		N = base.F64_add(p, float64(-11.458922815770109))
		m.StepsLeft = c - 1
		a4 = Fn578(m, N, float64(29.530588861))
		l = m.M
		c = m.StepsLeft
		O = base.F64_div(p, float64(365.2425))
		if base.F64_gt(O, float64(0)) != 0 {
			az = base.F64_add(O, float64(1))
		} else {
			az = O
		}
		k = base.I32_trunc_sat_f64_s(az)
		aY = base.I32_rem_s(k, int32(25))
		aP = base.I64_extend_i32_s(k)
		ae = aP + 2147483999
		ba = base.I64_div_u_s(ae, int64(100))
		bb = base.I64_div_u_s(ae, int64(400))
		A = k - 1820
		if 100 <= uint32(k-2051) {
			i = base.F64_convert_i32_s(k - 2000)
			if uint32(k-2006) < 45 {
				o = base.F64_div(base.F64_add(base.F64_add(base.F64_mul(i, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(i, float64(0.005589)), i)), float64(86400))
			} else {
				if uint32(k-1987) < 19 {
					o = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(i, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(i, float64(-0.060374)), i)), base.F64_mul(base.F64_mul(base.F64_mul(i, float64(0.0017275)), i), i)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(i, float64(0.000651814)), i), i), i)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(i, float64(2.373599e-05)), i), i), i), i)), float64(86400))
				} else {
					if aY != 0 {
						al = 3
					} else {
						al = 15
					}
					if al&k != 0 {
						aQ = 181
					} else {
						aQ = 182
					}
					b = base.F64_div(base.F64_add(base.F64_convert_i64_s(aP*365-ba+int64(uint64(ae)>>2)+bb+aQ-520765234), float64(-693596)), float64(36525))
					if uint32(k-1900) < 87 {
						o = base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.000297)), float64(-2e-05)), base.F64_mul(b, base.F64_mul(b, float64(0.025184)))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(-0.181133))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(0.55304)))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(-0.861938))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(0.677066)))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(0.212591)))))))))
					} else {
						if uint32(k-1800) < 100 {
							o = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.003844)), float64(-9e-06)), base.F64_mul(b, base.F64_mul(b, float64(0.083563)))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(0.865736))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(4.867575)))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(15.845535))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(31.332267)))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(38.291999))))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(28.316289)))))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(11.636204))))))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(2.043794))))))))))))
						} else {
							am = k - 1700
							if uint32(am) < 100 {
								s = base.F64_convert_i32_s(am)
								o = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(s, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(s, float64(0.003336121)), s)), base.F64_mul(base.F64_mul(base.F64_mul(s, float64(-2.66484e-05)), s), s)), float64(86400))
							} else {
								an = k - 1600
								if uint32(an) < 100 {
									t = base.F64_convert_i32_s(an)
									o = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(t, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(t, float64(-0.01532)), t)), base.F64_mul(base.F64_mul(base.F64_mul(t, float64(0.000140272128)), t), t)), float64(86400))
								} else {
									if uint32(k-500) < 1100 {
										g = base.F64_div(base.F64_convert_i32_s(k-1000), float64(100))
										o = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(g, float64(-556.01)), float64(1574.2)), base.F64_mul(g, base.F64_mul(g, float64(71.23472)))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(0.319781))))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(-0.8503463)))))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(-0.005050998))))))), base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, base.F64_mul(g, float64(0.0083572073)))))))), float64(86400))
									} else {
										if 999 <= uint32(k+499) {
											aA = base.F64_div(base.F64_convert_i32_s(A), float64(100))
											o = base.F64_div(base.F64_add(base.F64_mul(aA, base.F64_mul(aA, float64(32))), float64(-20)), float64(86400))
										} else {
											f = base.F64_div(base.F64_convert_i32_s(k), float64(100))
											o = base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(f, float64(-1014.41)), float64(10583.6)), base.F64_mul(f, base.F64_mul(f, float64(33.78311)))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(-5.952053))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(-0.1798452)))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(0.022174192))))))), base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, base.F64_mul(f, float64(0.0090316521)))))))), float64(86400))
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			o = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-k), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(A*A), float64(10000)), float64(32)), float64(-20))), float64(86400))
		}
		aB = base.F64_div(base.F64_add(base.F64_add(o, p), float64(-730120.5)), float64(36525))
		P = base.F64_div(N, float64(29.530588861))
		if base.F64_eq(a4, float64(0)) != 0 {
			aC = P
		} else {
			aC = base.F64_add(P, float64(-1))
		}
		if base.F64_ge(N, float64(0)) != 0 {
			Q = P
		} else {
			Q = aC
		}
		y = base.F64_add(Q, base.F64_copysign(float64(0.49999999999999994), Q))
		af = base.I64_reinterpret_f64(y)
		aR = int64(uint64(af) >> 52)
		aS = aR & 2047
		if 1074 < uint64(aS) {
			R = y
		} else {
			if uint64(aS) < 1023 {
				ag = 9223372036854775807
			} else {
				ag = int64(base.Ui64(int64(-1)) >> (uint(aR+13) % 64))
			}
			if ag&af == 0 {
				R = y
			} else {
				*(*float64)(unsafe.Add(l, uint32(u)+8)) = base.F64_add(y, float64(1.329227995784916e+36))
				R = base.F64_reinterpret_i64((ag ^ -1) & af)
			}
		}
		m.StepsLeft = c - 1
		a5 = Fn206(m, aB)
		l = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		a6 = Fn207(m, aB)
		l = m.M
		c = m.StepsLeft
		aT = -2147483648
		aU = base.I64_trunc_sat_f64_s(R)
		if aU <= aT {
			ah = aT
		} else {
			ah = aU
		}
		if 2147483647 <= ah {
			aV = 2147483647
		} else {
			aV = ah
		}
		m.StepsLeft = c - 1
		a7 = Fn208(m, base.I32_wrap_i64(aV))
		l = m.M
		c = m.StepsLeft
		S = base.F64_div(base.F64_sub(p, a7), float64(29.530588861))
		T = base.F64_copysign(base.F64_sub(S, base.F64_trunc(S)), S)
		if base.F64_lt(T, float64(0)) != 0 {
			aD = base.F64_add(T, float64(1))
		} else {
			aD = T
		}
		U = float64(360)
		aE = base.F64_mul(aD, U)
		m.StepsLeft = c - 1
		V = Fn578(m, base.F64_sub(a5, a6), U)
		l = m.M
		c = m.StepsLeft
		if base.F64_lt(V, float64(0)) != 0 {
			W = base.F64_add(V, U)
		} else {
			W = V
		}
		if base.F64_gt(base.F64_abs(base.F64_sub(W, aE)), float64(180)) != 0 {
			aF = aE
		} else {
			aF = W
		}
		aG = float64(360)
		m.StepsLeft = c - 1
		X = Fn578(m, aF, aG)
		l = m.M
		c = m.StepsLeft
		if base.F64_lt(X, float64(0)) != 0 {
			aH = base.F64_add(X, aG)
		} else {
			aH = X
		}
		ao = base.F64_lt(aH, float64(180))
		if ao != 0 {
			Y = p
		} else {
			Y = L
		}
		if ao != 0 {
			Z = x
		} else {
			Z = p
		}
		if base.F64_lt(base.F64_sub(Y, Z), float64(1e-05)) == 0 {
			x = Z
			L = Y
			continue
		}
		break
		break
	}
	m.G0 = u + 16
	m.StepsLeft = c
	return p
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ax, Y, n, Z, h, o, ay, p, aa, q, i, y, az, d, ab int32
	var ac, l, z, ad, ae, af, r, ag, e, b, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, ah, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, f, g, aQ, aR int32
	var ai, aj, ak, S, T, U, al, V, v, am, W, X, w, an, x, ao int32
	var aS, ap, aT, aq, j, k, ar, as, s, t, at, aU, aV int32
	var au, av, aw, aW, aX int64
	u = 0
	ax = m.G0
	Y = 16
	n = ax - Y
	m.G0 = n
	Z = n + 8
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = m.G0
	p = ay - Y
	m.G0 = p
	if uint32(o) < 2 {
		j = u
		k = u
		goto c
	}
	aa = o - base.B2i32(o != 0)
	q = u
	i = u
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) < uint32(i) {
		goto f
	}
	ab = aa - q
	ac = h - i
	if uint32(ab) < uint32(ac) {
		goto g
	}
	l = ac
h:
	z = l & 2147483632
	ad = q + l2
	ae = i + l0
	af = int32(uint32(l) >> 4)
	if af != 0 {
		goto i
	}
	aj = 0
j:
	ak = l & 15
	if ak != 0 {
		goto k
	}
l:
	j = q + l
	k = l + i
c:
	if uint32(h) <= uint32(k) {
		goto m
	}
	if uint32(o) <= uint32(j) {
		goto n
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(k+l0))))
	if ar < 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(j+l2))) = uint8(ar)
	as = 1
	s = j + as
	t = k + as
b:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	at = 16
	m.G0 = p + at
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU
	m.G0 = n + at
	m.StepsLeft = c
	return
p:
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 21522428)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = 21522444
	az = m.G0
	d = az - 32
	m.G0 = d
	if uint32(i) <= uint32(h) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	av = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | av
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | av
	m.StepsLeft = c - 1
	Fn197(m, 8389200, d+16, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aw = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | aw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | aw
	m.StepsLeft = c - 1
	Fn197(m, 8389257, d+16, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.B2i32(uint32(i) <= uint32(h))|base.B2i32(uint32(h) < uint32(h)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	au = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | au
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | au
	m.StepsLeft = c - 1
	Fn197(m, 8389105, d+16, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = ab
	goto h
d:
	w = q + X
	if uint32(w) <= 4294967293 {
		goto s
	}
	goto p
i:
	r = 0
	ag = af
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = r + ad
	b = r + ae
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if base.B2i32(0 <= base.I32_extend8_s(aA|(aB|(aC|(aD|(aE|(aF|(aG|(aH|(aI|(aJ|(aK|(aL|(aM|(aN|(aO|aP)))))))))))))))) == 0 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aX
	ai = ag - 1
	if ai != 0 {
		r = r + 16
		ag = ai
		goto t
	}
	aj = z
	goto j
u:
	ah = p + 8
	A = 0
	B = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if B < A {
		f = B
		g = A
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(B)
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if C < 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(C)
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if D < 0 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(D)
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if E < 0 {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(E)
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if F < 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(F)
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	if G < 0 {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(G)
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	if H < 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(H)
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	if I < 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(I)
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	if J < 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(J)
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	if K < 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(K)
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+10)))
	if L < 0 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(L)
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if N < 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(N)
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+12)))
	if O < 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(O)
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+13)))
	if P < 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(P)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+14)))
	if Q < 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(Q)
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	if R < 0 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(R)
	f = 0
	g = A
a:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(f)
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	W = aR
	X = aQ + r
	goto d
v:
	f = C
	g = 1
	goto a
w:
	f = D
	g = 2
	goto a
x:
	f = E
	g = 3
	goto a
y:
	f = F
	g = 4
	goto a
z:
	f = G
	g = 5
	goto a
A:
	f = H
	g = 6
	goto a
B:
	f = I
	g = 7
	goto a
C:
	f = J
	g = 8
	goto a
D:
	f = K
	g = 9
	goto a
E:
	f = L
	g = 10
	goto a
F:
	f = N
	g = 11
	goto a
G:
	f = O
	g = 12
	goto a
H:
	f = P
	g = 13
	goto a
I:
	f = Q
	g = 14
	goto a
J:
	f = R
	g = 15
	goto a
k:
	S = z + ae
	T = z + ad
	U = aj
	al = 0 - ak
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if V < 0 {
		W = V
		X = U
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(V)
	v = 1
	am = al + v
	if am != 0 {
		S = S + v
		T = T + v
		U = U + v
		al = am
		goto K
	}
	goto l
s:
	an = X + i
	x = w + 2
	if uint32(o) < uint32(x) {
		s = w
		t = an
		goto b
	}
	ao = w + l2
	aS = W&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ao)+1)) = uint8(aS)
	ap = 192
	aT = int32(uint32(W&ap)>>6) | ap
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aT)
	aq = an + 1
	if uint32(aa) <= uint32(x) {
		j = x
		k = aq
		goto c
	}
	q = x
	i = aq
	goto e
m:
	s = j
	t = k
	goto b
n:
	s = j
	t = k
	goto b
o:
	s = j
	t = k
	goto b
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, q, a3, r, a4, s, ak, t, a5, B, al, C, am, D, an int32
	var ao, ap, E, u, aq, ar, as, F, at, a6, a7, G, a8, i, a9, ba int32
	var H, au, bb, bc, I, J, bd, be, av, bf, bg, aw, bh, d, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, v, ax, br, ay, bs, bt, bu, K, bv int32
	var j, bw, bx, L, az, by, bz, N, O, bA, bB, aA, bC, bD, aB, bE int32
	var e, bF, bG, bH, bI, bJ, bK, bL, bM, aC, P, bN, aD, w, aE, Q int32
	var bO, n, aF, aG, aH, R, bP, bQ, S, bR, aI, aJ, bS, bT, T, bU int32
	var k, bV, bW, U, aK, bX, bY, V, W, bZ, b0, aL, b1, b2, aM, b3 int32
	var f, b4, b5, b6, b7, b8, b9, ca, aN, cb, x, aO, cc, aP, cd, ce int32
	var cf, X, cg, l, ch, ci, Y, aQ, cj, ck, Z, aa, cl, cm, aR, cn int32
	var co, aS, cp, g, cq, cr, cs, ct, cu, cv, cw, aT, ab, cx, aU, y int32
	var aV, ac, cy, o, aW, aX, aY, ad, cz, cA, ae, cB, af, cC, p, z int32
	var h, aZ, cD, a0, a1, cE, A, ag, ah, ai, aj, cF, cG, cH, cI int32
	_, _, _, _, _, _, _, _, _ = bc, bs, bz, bR, bY, cd, ck, cB, cF
	a2 = m.G0
	c = a2 - 224
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q&2048 != 0 {
		goto m
	}
	r = c + 216 | 1
n:
	if q&1024 != 0 {
		goto o
	}
	s = r
p:
	ak = 260
	t = q & ak
	if t != ak {
		goto q
	}
	B = s
r:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if al != 0 {
		goto s
	}
	E = B
t:
	u = q & 16384
	if t != 256 {
		goto u
	}
	if u != 0 {
		goto v
	}
	ar = 101
w:
	F = ar
h:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 176
	at = 0
	a6 = base.AtomicLoad32_8u(m, int32(25946740), at)
	if a6&1 != 0 {
		goto a
	}
	a7 = 25946740
	G = 0
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	a9 = base.AtomicLoad32_8u(m, a7, G)
	if a9 == G {
		goto x
	}
	av = G
y:
	m.G0 = i + 32
	if av == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bf
	bg = 25946740
	aw = 0
	bh = m.G0
	d = bh - 48
	m.G0 = d
	bi = 1
	base.AtomicStore32_8(m, bg, aw, bi)
	m.StepsLeft = b - 1
	bj = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bj == aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return cI
m:
	a3 = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+217)) = uint8(a3)
	r = c + 216 | 2
	goto n
o:
	a4 = 35
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a4)
	s = r + 1
	goto p
q:
	a5 = 10798
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a5)
	B = s + 2
	goto r
s:
	C = B
	am = al
	D = 8557792
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(am)
	an = 1
	ao = C + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap != 0 {
		C = ao
		am = ap
		D = D + an
		goto B
	}
	E = ao
	goto t
i:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aZ = h + p
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = cD&176 - 16
	if a0 != 0 {
		goto C
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch a1 - 43 {
	case 0, 2:
		goto D
	default:
	}
	if base.B2i32(a1 != 48)|base.B2i32(p < 2) != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cE|32 != 120 {
		goto c
	}
	A = h + 2
d:
	if c+176 == h {
		goto E
	}
	m.StepsLeft = b - 1
	ag = Fn1061(m, p<<1)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto i
	}
	ah = ag
	ai = ag
F:
	aj = c + 100
	m.StepsLeft = b - 1
	cF = Fn805(m, aj, l2+28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn743(m, h, A, aZ, ai, c+108, c+104, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, aj)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	cI = Fn734(m, l1, ai, cG, cH, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto G
	}
H:
	if z != 0 {
		goto I
	}
J:
	m.G0 = c + 224
	goto A
j:
	if af == -1 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	p = af
	z = cC
	goto b
K:
	if u != 0 {
		goto L
	}
	aI = 97
M:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 176
	aJ = 0
	bS = base.AtomicLoad32_8u(m, int32(25946740), aJ)
	if bS&1 != 0 {
		goto e
	}
	bT = 25946740
	T = 0
	bU = m.G0
	k = bU - 32
	m.G0 = k
	bV = base.AtomicLoad32_8u(m, bT, T)
	if bV == T {
		goto N
	}
	aL = T
O:
	m.G0 = k + 32
	if aL == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	b1 = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = b1
	b2 = 25946740
	aM = 0
	b3 = m.G0
	f = b3 - 48
	m.G0 = f
	b4 = 1
	base.AtomicStore32_8(m, b2, aM, b4)
	m.StepsLeft = b - 1
	b5 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b5 == aM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if t == 260 {
		goto K
	}
	if u != 0 {
		goto R
	}
	as = 103
S:
	F = as
	goto h
u:
	if t != 4 {
		goto Q
	}
	if u != 0 {
		goto T
	}
	aq = 102
U:
	F = aq
	goto h
T:
	aq = 70
	goto U
v:
	ar = 69
	goto w
R:
	as = 71
	goto S
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = l4
	*(*int64)(unsafe.Add(a, uint32(c+88))) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	bq = m.G0
	v = bq - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c - -64
	m.StepsLeft = b - 1
	ax = Fn953(m, bp)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	ay = Fn996(m, c+176, 30, c+216, br)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto V
	}
W:
	m.G0 = v + 16
	if ay <= 29 {
		p = ay
		z = at
		goto b
	}
	bt = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if bt&1 != 0 {
		goto f
	}
	bu = 25946740
	K = 0
	bv = m.G0
	j = bv - 32
	m.G0 = j
	bw = base.AtomicLoad32_8u(m, bu, K)
	if bw == K {
		goto X
	}
	aA = K
Y:
	m.G0 = j + 32
	if aA == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bC = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bC
	bD = 25946740
	aB = 0
	bE = m.G0
	e = bE - 48
	m.G0 = e
	bF = 1
	base.AtomicStore32_8(m, bD, aB, bF)
	m.StepsLeft = b - 1
	bG = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bG == aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, i+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	ba = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto ab
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if H&2 != 0 {
		goto ac
	}
	J = H
ad:
	if J != 1 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	be = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto aa
	}
	av = base.B2i32(J != 1)
	goto y
ac:
	au = H
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = au | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bb)
	m.StepsLeft = b - 1
	bc = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if I&2 != 0 {
		au = I
		goto ag
	}
	J = I
	goto ad
ae:
	bd = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bd)
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bl)
	m.StepsLeft = b - 1
	bm = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	if bk&4 != 0 {
		goto aj
	}
ak:
	m.G0 = d + 48
	goto a
aj:
	m.StepsLeft = b - 1
	bn = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto ah
	}
	goto ak
V:
	m.StepsLeft = b - 1
	bs = Fn953(m, ax)
	a = m.M
	b = m.StepsLeft
	goto W
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = l4
	*(*int64)(unsafe.Add(a, uint32(c+56))) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bL
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = c + 216
	P = 0
	bN = m.G0
	aD = 16
	w = bN - aD
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c + 32
	m.StepsLeft = b - 1
	aE = Fn953(m, bM)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bO = m.G0
	n = bO - aD
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	aF = -1
	m.StepsLeft = b - 1
	aG = Fn996(m, P, P, aC, Q)
	a = m.M
	b = m.StepsLeft
	if aG < P {
		S = aF
		goto k
	}
	aH = aG + 1
	m.StepsLeft = b - 1
	R = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+172))) = R
	if R == 0 {
		S = aF
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	bQ = Fn996(m, R, aH, aC, bP)
	a = m.M
	b = m.StepsLeft
	S = bQ
k:
	m.G0 = n + 16
	if aE != 0 {
		goto al
	}
am:
	m.G0 = w + 16
	af = S
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, j+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	bx = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto ao
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if L&2 != 0 {
		goto ap
	}
	O = L
aq:
	if O != 1 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bB = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto an
	}
	aA = base.B2i32(O != 1)
	goto Y
ap:
	az = L
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = az | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if N&2 != 0 {
		az = N
		goto at
	}
	O = N
	goto aq
ar:
	bA = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bA)
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bI = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bI)
	m.StepsLeft = b - 1
	bJ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto av
	}
	if bH&4 != 0 {
		goto aw
	}
ax:
	m.G0 = e + 48
	goto f
aw:
	m.StepsLeft = b - 1
	bK = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto au
	}
	goto ax
al:
	m.StepsLeft = b - 1
	bR = Fn953(m, aE)
	a = m.M
	b = m.StepsLeft
	goto am
L:
	aI = 65
	goto M
e:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l5
	ca = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = 16
	cb = m.G0
	x = cb - aN
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c + aN
	m.StepsLeft = b - 1
	aO = Fn953(m, ca)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	aP = Fn996(m, c+176, 30, c+216, cc)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto ay
	}
az:
	m.G0 = x + 16
	if aP <= 29 {
		p = aP
		z = aJ
		goto b
	}
	ce = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if ce&1 != 0 {
		goto g
	}
	cf = 25946740
	X = 0
	cg = m.G0
	l = cg - 32
	m.G0 = l
	ch = base.AtomicLoad32_8u(m, cf, X)
	if ch == X {
		goto aA
	}
	aR = X
aB:
	m.G0 = l + 32
	if aR == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cn = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cn
	co = 25946740
	aS = 0
	cp = m.G0
	g = cp - 48
	m.G0 = g
	cq = 1
	base.AtomicStore32_8(m, co, aS, cq)
	m.StepsLeft = b - 1
	cr = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cr == aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, k+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	bW = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto aE
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if U&2 != 0 {
		goto aF
	}
	W = U
aG:
	if W != 1 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	b0 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto aD
	}
	aL = base.B2i32(W != 1)
	goto O
aF:
	aK = U
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = aK | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bX)
	m.StepsLeft = b - 1
	bY = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if V&2 != 0 {
		aK = V
		goto aJ
	}
	W = V
	goto aG
aH:
	bZ = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bZ)
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	b7 = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(b7)
	m.StepsLeft = b - 1
	b8 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto aL
	}
	if b6&4 != 0 {
		goto aM
	}
aN:
	m.G0 = f + 48
	goto e
aM:
	m.StepsLeft = b - 1
	b9 = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto aK
	}
	goto aN
ay:
	m.StepsLeft = b - 1
	cd = Fn953(m, aO)
	a = m.M
	b = m.StepsLeft
	goto az
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l5
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = c + 216
	ab = 0
	cx = m.G0
	aU = 16
	y = cx - aU
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	m.StepsLeft = b - 1
	aV = Fn953(m, cw)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cy = m.G0
	o = cy - aU
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	aW = -1
	m.StepsLeft = b - 1
	aX = Fn996(m, ab, ab, aT, ac)
	a = m.M
	b = m.StepsLeft
	if aX < ab {
		ae = aW
		goto l
	}
	aY = aX + 1
	m.StepsLeft = b - 1
	ad = Fn1061(m, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+172))) = ad
	if ad == 0 {
		ae = aW
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	cA = Fn996(m, ad, aY, aT, cz)
	a = m.M
	b = m.StepsLeft
	ae = cA
l:
	m.G0 = o + 16
	if aV != 0 {
		goto aO
	}
aP:
	m.G0 = y + 16
	af = ae
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, l+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	ci = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto aR
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if Y&2 != 0 {
		goto aS
	}
	aa = Y
aT:
	if aa != 1 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	cm = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto aQ
	}
	aR = base.B2i32(aa != 1)
	goto aB
aS:
	aQ = Y
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = aQ | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(cj)
	m.StepsLeft = b - 1
	ck = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if Z&2 != 0 {
		aQ = Z
		goto aW
	}
	aa = Z
	goto aT
aU:
	cl = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(cl)
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ct = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(ct)
	m.StepsLeft = b - 1
	cu = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		goto aY
	}
	if cs&4 != 0 {
		goto aZ
	}
a0:
	m.G0 = g + 48
	goto g
aZ:
	m.StepsLeft = b - 1
	cv = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto aX
	}
	goto a0
aO:
	m.StepsLeft = b - 1
	cB = Fn953(m, aV)
	a = m.M
	b = m.StepsLeft
	goto aP
c:
	A = h
	goto d
C:
	if a0 != 16 {
		goto c
	}
	A = aZ
	goto d
D:
	A = h + 1
	goto d
E:
	ah = 0
	ai = c + 112
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, q, a3, r, a4, s, ak, t, a5, B, al, C, am, D, an int32
	var ao, ap, E, u, aq, ar, as, F, at, a6, a7, G, a8, i, a9, ba int32
	var H, au, bb, bc, I, J, bd, be, av, bf, bg, aw, bh, d, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, v, ax, br, ay, bs, bt, bu, K, bv int32
	var j, bw, bx, L, az, by, bz, N, O, bA, bB, aA, bC, bD, aB, bE int32
	var e, bF, bG, bH, bI, bJ, bK, bL, bM, aC, P, bN, aD, w, aE, Q int32
	var bO, n, aF, aG, aH, R, bP, bQ, S, bR, aI, aJ, bS, bT, T, bU int32
	var k, bV, bW, U, aK, bX, bY, V, W, bZ, b0, aL, b1, b2, aM, b3 int32
	var f, b4, b5, b6, b7, b8, b9, ca, aN, cb, x, aO, cc, aP, cd, ce int32
	var cf, X, cg, l, ch, ci, Y, aQ, cj, ck, Z, aa, cl, cm, aR, cn int32
	var co, aS, cp, g, cq, cr, cs, ct, cu, cv, cw, aT, ab, cx, aU, y int32
	var aV, ac, cy, o, aW, aX, aY, ad, cz, cA, ae, cB, af, cC, p, z int32
	var h, aZ, cD, a0, a1, cE, A, ag, ah, ai, aj, cF, cG, cH, cI int32
	_, _, _, _, _, _, _, _, _ = bc, bs, bz, bR, bY, cd, ck, cB, cF
	a2 = m.G0
	c = a2 - 400
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q&2048 != 0 {
		goto m
	}
	r = c + 392 | 1
n:
	if q&1024 != 0 {
		goto o
	}
	s = r
p:
	ak = 260
	t = q & ak
	if t != ak {
		goto q
	}
	B = s
r:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if al != 0 {
		goto s
	}
	E = B
t:
	u = q & 16384
	if t != 256 {
		goto u
	}
	if u != 0 {
		goto v
	}
	ar = 101
w:
	F = ar
h:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = c + 352
	at = 0
	a6 = base.AtomicLoad32_8u(m, int32(25946740), at)
	if a6&1 != 0 {
		goto a
	}
	a7 = 25946740
	G = 0
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	a9 = base.AtomicLoad32_8u(m, a7, G)
	if a9 == G {
		goto x
	}
	av = G
y:
	m.G0 = i + 32
	if av == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bf
	bg = 25946740
	aw = 0
	bh = m.G0
	d = bh - 48
	m.G0 = d
	bi = 1
	base.AtomicStore32_8(m, bg, aw, bi)
	m.StepsLeft = b - 1
	bj = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bj == aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return cI
m:
	a3 = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+393)) = uint8(a3)
	r = c + 392 | 2
	goto n
o:
	a4 = 35
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a4)
	s = r + 1
	goto p
q:
	a5 = 10798
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a5)
	B = s + 2
	goto r
s:
	C = B
	am = al
	D = 8557792
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(am)
	an = 1
	ao = C + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap != 0 {
		C = ao
		am = ap
		D = D + an
		goto B
	}
	E = ao
	goto t
i:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+348))
	aZ = h + p
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = cD&176 - 16
	if a0 != 0 {
		goto C
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch a1 - 43 {
	case 0, 2:
		goto D
	default:
	}
	if base.B2i32(a1 != 48)|base.B2i32(p < 2) != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cE|32 != 120 {
		goto c
	}
	A = h + 2
d:
	if c+352 == h {
		goto E
	}
	m.StepsLeft = b - 1
	ag = Fn1061(m, p<<3)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto i
	}
	ah = ag
	ai = ag
F:
	aj = c + 100
	m.StepsLeft = b - 1
	cF = Fn805(m, aj, l2+28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn755(m, h, A, aZ, ai, c+108, c+104, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, aj)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	cI = Fn749(m, l1, ai, cG, cH, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto G
	}
H:
	if z != 0 {
		goto I
	}
J:
	m.G0 = c + 400
	goto A
j:
	if af == -1 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+348))
	p = af
	z = cC
	goto b
K:
	if u != 0 {
		goto L
	}
	aI = 97
M:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = c + 352
	aJ = 0
	bS = base.AtomicLoad32_8u(m, int32(25946740), aJ)
	if bS&1 != 0 {
		goto e
	}
	bT = 25946740
	T = 0
	bU = m.G0
	k = bU - 32
	m.G0 = k
	bV = base.AtomicLoad32_8u(m, bT, T)
	if bV == T {
		goto N
	}
	aL = T
O:
	m.G0 = k + 32
	if aL == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	b1 = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = b1
	b2 = 25946740
	aM = 0
	b3 = m.G0
	f = b3 - 48
	m.G0 = f
	b4 = 1
	base.AtomicStore32_8(m, b2, aM, b4)
	m.StepsLeft = b - 1
	b5 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b5 == aM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if t == 260 {
		goto K
	}
	if u != 0 {
		goto R
	}
	as = 103
S:
	F = as
	goto h
u:
	if t != 4 {
		goto Q
	}
	if u != 0 {
		goto T
	}
	aq = 102
U:
	F = aq
	goto h
T:
	aq = 70
	goto U
v:
	ar = 69
	goto w
R:
	as = 71
	goto S
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = l4
	*(*int64)(unsafe.Add(a, uint32(c+88))) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	bq = m.G0
	v = bq - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c - -64
	m.StepsLeft = b - 1
	ax = Fn953(m, bp)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	ay = Fn996(m, c+352, 30, c+392, br)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto V
	}
W:
	m.G0 = v + 16
	if ay <= 29 {
		p = ay
		z = at
		goto b
	}
	bt = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if bt&1 != 0 {
		goto f
	}
	bu = 25946740
	K = 0
	bv = m.G0
	j = bv - 32
	m.G0 = j
	bw = base.AtomicLoad32_8u(m, bu, K)
	if bw == K {
		goto X
	}
	aA = K
Y:
	m.G0 = j + 32
	if aA == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bC = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bC
	bD = 25946740
	aB = 0
	bE = m.G0
	e = bE - 48
	m.G0 = e
	bF = 1
	base.AtomicStore32_8(m, bD, aB, bF)
	m.StepsLeft = b - 1
	bG = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bG == aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, i+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	ba = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto ab
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if H&2 != 0 {
		goto ac
	}
	J = H
ad:
	if J != 1 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	be = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto aa
	}
	av = base.B2i32(J != 1)
	goto y
ac:
	au = H
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = au | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bb)
	m.StepsLeft = b - 1
	bc = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if I&2 != 0 {
		au = I
		goto ag
	}
	J = I
	goto ad
ae:
	bd = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bd)
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bl)
	m.StepsLeft = b - 1
	bm = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	if bk&4 != 0 {
		goto aj
	}
ak:
	m.G0 = d + 48
	goto a
aj:
	m.StepsLeft = b - 1
	bn = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto ah
	}
	goto ak
V:
	m.StepsLeft = b - 1
	bs = Fn953(m, ax)
	a = m.M
	b = m.StepsLeft
	goto W
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = l4
	*(*int64)(unsafe.Add(a, uint32(c+56))) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bL
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = c + 392
	P = 0
	bN = m.G0
	aD = 16
	w = bN - aD
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c + 32
	m.StepsLeft = b - 1
	aE = Fn953(m, bM)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bO = m.G0
	n = bO - aD
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	aF = -1
	m.StepsLeft = b - 1
	aG = Fn996(m, P, P, aC, Q)
	a = m.M
	b = m.StepsLeft
	if aG < P {
		S = aF
		goto k
	}
	aH = aG + 1
	m.StepsLeft = b - 1
	R = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+348))) = R
	if R == 0 {
		S = aF
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	bQ = Fn996(m, R, aH, aC, bP)
	a = m.M
	b = m.StepsLeft
	S = bQ
k:
	m.G0 = n + 16
	if aE != 0 {
		goto al
	}
am:
	m.G0 = w + 16
	af = S
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, j+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	bx = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto ao
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if L&2 != 0 {
		goto ap
	}
	O = L
aq:
	if O != 1 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bB = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto an
	}
	aA = base.B2i32(O != 1)
	goto Y
ap:
	az = L
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = az | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if N&2 != 0 {
		az = N
		goto at
	}
	O = N
	goto aq
ar:
	bA = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bA)
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bI = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bI)
	m.StepsLeft = b - 1
	bJ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto av
	}
	if bH&4 != 0 {
		goto aw
	}
ax:
	m.G0 = e + 48
	goto f
aw:
	m.StepsLeft = b - 1
	bK = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto au
	}
	goto ax
al:
	m.StepsLeft = b - 1
	bR = Fn953(m, aE)
	a = m.M
	b = m.StepsLeft
	goto am
L:
	aI = 65
	goto M
e:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l5
	ca = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = 16
	cb = m.G0
	x = cb - aN
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c + aN
	m.StepsLeft = b - 1
	aO = Fn953(m, ca)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	aP = Fn996(m, c+352, 30, c+392, cc)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto ay
	}
az:
	m.G0 = x + 16
	if aP <= 29 {
		p = aP
		z = aJ
		goto b
	}
	ce = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if ce&1 != 0 {
		goto g
	}
	cf = 25946740
	X = 0
	cg = m.G0
	l = cg - 32
	m.G0 = l
	ch = base.AtomicLoad32_8u(m, cf, X)
	if ch == X {
		goto aA
	}
	aR = X
aB:
	m.G0 = l + 32
	if aR == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cn = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cn
	co = 25946740
	aS = 0
	cp = m.G0
	g = cp - 48
	m.G0 = g
	cq = 1
	base.AtomicStore32_8(m, co, aS, cq)
	m.StepsLeft = b - 1
	cr = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cr == aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, k+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	bW = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto aE
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if U&2 != 0 {
		goto aF
	}
	W = U
aG:
	if W != 1 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	b0 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto aD
	}
	aL = base.B2i32(W != 1)
	goto O
aF:
	aK = U
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = aK | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bX)
	m.StepsLeft = b - 1
	bY = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if V&2 != 0 {
		aK = V
		goto aJ
	}
	W = V
	goto aG
aH:
	bZ = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bZ)
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	b7 = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(b7)
	m.StepsLeft = b - 1
	b8 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto aL
	}
	if b6&4 != 0 {
		goto aM
	}
aN:
	m.G0 = f + 48
	goto e
aM:
	m.StepsLeft = b - 1
	b9 = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto aK
	}
	goto aN
ay:
	m.StepsLeft = b - 1
	cd = Fn953(m, aO)
	a = m.M
	b = m.StepsLeft
	goto az
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l5
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = c + 392
	ab = 0
	cx = m.G0
	aU = 16
	y = cx - aU
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	m.StepsLeft = b - 1
	aV = Fn953(m, cw)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cy = m.G0
	o = cy - aU
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	aW = -1
	m.StepsLeft = b - 1
	aX = Fn996(m, ab, ab, aT, ac)
	a = m.M
	b = m.StepsLeft
	if aX < ab {
		ae = aW
		goto l
	}
	aY = aX + 1
	m.StepsLeft = b - 1
	ad = Fn1061(m, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+348))) = ad
	if ad == 0 {
		ae = aW
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	cA = Fn996(m, ad, aY, aT, cz)
	a = m.M
	b = m.StepsLeft
	ae = cA
l:
	m.G0 = o + 16
	if aV != 0 {
		goto aO
	}
aP:
	m.G0 = y + 16
	af = ae
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, l+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	ci = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto aR
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if Y&2 != 0 {
		goto aS
	}
	aa = Y
aT:
	if aa != 1 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	cm = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto aQ
	}
	aR = base.B2i32(aa != 1)
	goto aB
aS:
	aQ = Y
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = aQ | 4
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(cj)
	m.StepsLeft = b - 1
	ck = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if Z&2 != 0 {
		aQ = Z
		goto aW
	}
	aa = Z
	goto aT
aU:
	cl = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(cl)
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ct = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(ct)
	m.StepsLeft = b - 1
	cu = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		goto aY
	}
	if cs&4 != 0 {
		goto aZ
	}
a0:
	m.G0 = g + 48
	goto g
aZ:
	m.StepsLeft = b - 1
	cv = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto aX
	}
	goto a0
aO:
	m.StepsLeft = b - 1
	cB = Fn953(m, aV)
	a = m.M
	b = m.StepsLeft
	goto aP
c:
	A = h
	goto d
C:
	if a0 != 16 {
		goto c
	}
	A = aZ
	goto d
D:
	A = h + 1
	goto d
E:
	ah = 0
	ai = c + 112
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var al, b, d, B, C, am, an, j, k, ao, ap, D, p, E, aq, ar int32
	var as, e, at, au, F, G, av, q, H, aw, g, l, ax, r, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, J, aI, aJ, aK, K, aL, aM int32
	var s, t, aN, aO, aP, aQ, aR, h, u, n, v, L, N, aS, aT, O int32
	var aU, f, w, aV, P, aW, x, Q, aX, aY, aZ, R, a0, S, T, U int32
	var i, a1, a2, a3, V, W, a4, a5, a6, a7, X, y, Y, a8, a9, ba int32
	var bb, Z, aa, bc, bd, be, bf, o, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, ab, bv, ac, ad, ae, bw, bx, by, bz int32
	var bA, bB, af, ag, ah, ai, bC, bD, z int32
	var bE, aj, ak, bF, A int64
	_ = aW
	al = m.G0
	b = al - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if am == 25358736 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = V
	W = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	if uint64(l2) < 2147483648 {
		goto n
	}
	ak = base.I64_reinterpret_f64(base.F64_convert_i64_u(l2))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	X = b + 32
	y = b + 76
	Y = b + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if Z == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	bc = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, y, Y, X, b - -64)
	a = m.M
	c = m.StepsLeft
	if bc != 0 {
		goto g
	}
	o = 0
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	z = o
h:
	m.G0 = b + 80
	m.StepsLeft = c
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	if uint64(l2) < 2147483648 {
		goto p
	}
	A = base.I64_reinterpret_f64(base.F64_convert_i64_u(l2))
q:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo-16))))
	if bp&2 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9
	ac = 0
s:
	ad = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	if ac != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	bz = Fn1070(m, b+68, l0, l1, b+32)
	a = m.M
	c = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = bz
	ag = bA
	ah = bB
u:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	ai = af
v:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	z = ai
	goto h
m:
	if 4294967295 < uint64(l2) {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = an - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k&2 != 0 {
		goto a
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	if uint64(bE) <= uint64(l2) {
		goto w
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ao&4 != 0 {
		goto a
	}
	if k&256 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+96))
	E = D + 92
	if p == E {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if k&32|base.B2i32(aq != E) != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar != d {
		goto j
	}
	goto a
c:
	if i < 0 {
		goto x
	}
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a2-4))) = i
	z = 1
	goto h
w:
	i = base.I32_wrap_i64(l2)
	goto c
j:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = base.I32_wrap_i64(l2)
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(e) < uint32(at) {
		goto z
	}
A:
	if uint32(as) <= uint32(e) {
		i = e
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if aQ&2 != 0 {
		i = e
		goto c
	}
	aR = m.G0
	h = aR - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(u == 25516576)|base.B2i32(u == 25516600) != 0 {
		goto d
	}
	n = u - 16
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v&1 != 0 {
		goto d
	}
	if uint32(v) < 2097152 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	N = int32(uint32(v) >> 21)
	aS = base.I32_div_u_s(L+N+2, int32(3))
	if uint32(aS) <= uint32(L) {
		f = N
		w = n
		goto k
	}
	m.StepsLeft = c - 1
	Fn6982(m, d)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = aT - 16
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	f = int32(uint32(aU) >> 21)
	w = O
k:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	m.StepsLeft = c - 1
	aW = Fn6990(m, l0, e+f, P, h+12)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = f + aV + 2
	if x == Q {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = aZ - 16
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 3
	m.StepsLeft = c - 1
	T = Fn3686(m, aX, aY, d, R-int32(uint32(a0)>>18)&16376, Q<<(uint(S)%32), x<<(uint(S)%32))
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto C
	}
	U = T + f<<3
	*(*int32)(unsafe.Add(a, uint32(U+8))) = x - f - 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U + 16
d:
	m.G0 = h + 16
	i = e
	goto c
i:
	if k&32 != 0 {
		goto a
	}
	goto j
z:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = au - 16
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(e) < uint32(G) {
		goto D
	}
	J = F
E:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if aJ&2 == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = aK - 16
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 2097152 <= uint32(aL) {
		goto F
	}
	s = K
G:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == aN {
		goto l
	}
	m.StepsLeft = c - 1
	Fn6983(m, d, l0, t)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aO-8))) = t
l:
	goto A
D:
	av = m.G1
	q = e << 3
	H = G - e
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int64)(unsafe.Add(a, uint32(aw+q)))
	if uint64(aj) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(aj)
	l = g & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if ay == 0 {
		goto b
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if aA == 1 {
		goto I
	}
J:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, aE, g, aG)
	a = m.M
	c = m.StepsLeft
b:
	I = H - 1
	if I != 0 {
		q = q + 8
		H = I
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = aH - 16
	goto E
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if aC != aD {
		goto b
	}
	goto J
F:
	m.StepsLeft = c - 1
	Fn6982(m, d)
	a = m.M
	c = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = aM - 16
	goto G
B:
	f = 0
	w = n
	goto k
C:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6687(m, l0)
	a = m.M
	c = m.StepsLeft
	goto d
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn6676(m, a1+24248, l0)
	a = m.M
	c = m.StepsLeft
	goto y
n:
	ak = l2 | -541165879296
	goto o
g:
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be == 0 {
		o = 1
		goto e
	}
	m.StepsLeft = c - 1
	bf = Fn1070(m, b - -64, l0, l1, y)
	a = m.M
	c = m.StepsLeft
	o = bf
	goto e
f:
	m.StepsLeft = c - 1
	bd = Fn7013(m, l0, l1, y, Y, X, b - -64)
	a = m.M
	c = m.StepsLeft
	if bd != 0 {
		goto g
	}
	o = 0
	goto e
p:
	A = l2 | -541165879296
	goto q
r:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	br = 117
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	m.StepsLeft = c - 1
	bs = Fn1148(m, l0, l1, b+40, b+68)
	a = m.M
	c = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	ab = 0
	if bs == ab {
		ai = ab
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = base.B2i32(bv == 0)
	goto s
t:
	af = 1
	ag = ae
	ah = ad
	goto u
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, c, h, bv, bw, bx, am, by, bz, bA, s, bB, bC, bD, bE, bF int32
	var bG, an, ao, bH, bI, N, t, bJ, O, u, bK, P, ap, aq, bL, ar int32
	var as, bM, bN, bO, i, at, bP, au, av, j, aw, bQ, bR, ax, bS, bT int32
	var ay, az, aA, aB, aC, n, bU, bV, C, D, bW, o, aD, Q, bX, E int32
	var R, aE, aF, aG, bY, bZ, aH, b0, b1, b2, b3, b4, b5, b6, v, b7 int32
	var e, w, b8, S, aI, aJ, b9, aK, aL, ca, T, cb, x, aM, U, aN int32
	var aO, cc, cd, aP, ce, cf, cg, ch, k, ci, V, aQ, aR, cj, aS, ck int32
	var W, aT, aU, cl, cm, aV, aW, cn, F, X, aX, co, Y, cp, l, aY int32
	var y, G, cq, aZ, a0, cr, z, cs, Z, A, ct, aa, a1, a2, cu, a3 int32
	var a4, cv, cw, cx, d, a5, cy, a6, H, p, cz, a7, a8, cA, a9, ba int32
	var cB, bb, bc, bd, ab, be, g, I, cC, ac, ad, bf, bg, bh, ae, af int32
	var J, bi, bj, bk, B, K, bl, ag, cD, cE, bm, ah, cF, cG, cH int32
	var cI, ai, cJ, q, aj, bn, r, L, bo, bp, cK, bq, ak, br, cL, bs int64
	var f, al, bt float64
	_, _, _, _ = bz, bC, bP, cF
	bu = m.G0
	c = bu - 80
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	if h != 0 {
		goto s
	}
t:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == -506806140923 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bG
	if l1 != 0 {
		goto v
	}
	an = 8637704
w:
	ai = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	ao = c + 32
	if ai&-4294967296 == -498216206336 {
		goto x
	}
	q = ai
y:
	if 18446743536838639616 <= uint64(q) {
		goto z
	}
	if 18446743532543672320 <= uint64(q) {
		goto A
	}
	f = base.F64_reinterpret_i64(q)
	al = float64(0)
	if base.F64_eq(f, al) != 0 {
		goto B
	}
	bt = base.F64_add(base.F64_trunc(f), al)
C:
	if base.B2i32(uint64(q&9223372036854775807) <= 9218868437227405311)&base.F64_eq(f, bt) == 0 {
		goto D
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto E
	}
	bo = base.I64_reinterpret_f64(f)
	aY = base.I32_wrap_i64(int64(uint64(bo)>>52))&2047 - 1023
	y = int32(uint32(aY) >> 5)
	G = y + 1
	if 32769 <= uint32(G) {
		goto F
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1313)))
	if 0 < uint32(cs) {
		goto G
	}
	m.StepsLeft = b - 1
	cx = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = cx
d:
	if d != 0 {
		goto H
	}
I:
	be = 0
J:
	g = be
e:
	if g == 0 {
		bk = 0
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(I) <= uint32(y) {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(I) < 3 {
		goto K
	}
	ac = cC
L:
	if ac != 0 {
		goto M
	}
	ad = 4
N:
	bf = ad + y<<2
	bp = bo&4503599627370495 | 4503599627370496
	bg = aY & 31
	cK = int64(uint64(bp) >> (uint(base.I64_extend_i32_u(52-bg)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bf))) = uint32(cK)
	bq = bp << (uint(base.I64_extend_i32_u(bg+12)) % 64)
	if base.B2i32(bq == 0) == 0 {
		goto O
	}
	J = y
P:
	if J <= 0 {
		B = g
		goto a
	}
	if uint32(J-1) < uint32(I) {
		goto Q
	}
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bv = 8415078
	bw = 8453647
	bx = c + 44
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(by) <= uint32(am) {
		goto R
	}
S:
	bz = 4
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+4))))
	s = bA + am*40
	bB = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(bv))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+4)), uint32(bw))
	bC = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(bx))
	bD = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+32)), uint32(bD))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+24)), uint32(bB))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	bF = bE + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(bF))
	goto t
R:
	m.StepsLeft = b - 1
	Fn5250(m, h)
	a = m.M
	b = m.StepsLeft
	goto S
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ah != 0 {
		goto T
	}
U:
	m.G0 = c + 80
	m.StepsLeft = b
	return bm
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8415078
	m.StepsLeft = b - 1
	Fn11038(m, l0, 14, c, 1)
	a = m.M
	b = m.StepsLeft
	bm = 0
	goto m
v:
	an = l2 + 16
	goto w
f:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	bm = ag
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bl) | -493921239040
	ag = 1
	goto f
o:
	ag = 0
	goto f
x:
	m.StepsLeft = b - 1
	bH = Fn6869(m, l0, 4, ao)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto o
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	q = cJ
	goto y
g:
	if K != 0 {
		bl = K
		goto n
	}
	goto o
z:
	m.StepsLeft = b - 1
	bI = Fn5385(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	K = bI
	goto g
A:
	aj = base.I64_extend32_s(q)
	bn = aj >> 63
	r = aj ^ bn - bn
	N = 0
	if r == 0 {
		goto V
	}
	bP = base.B2i32(uint64(r) < 4294967296)
	if uint64(r) < 4294967296 {
		goto W
	}
	au = 2
X:
	av = 0
	m.StepsLeft = b - 1
	j = Fn5350(m, l0, au, av, N)
	a = m.M
	b = m.StepsLeft
	if j == av {
		aC = N
		goto Y
	}
	aw = j + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(bR) < 3 {
		goto Z
	}
	ax = bQ
aa:
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(r)
	if uint64(r) < 4294967296 {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(bT) < 3 {
		goto ac
	}
	ay = bS
ad:
	az = ay
	aA = base.I32_wrap_i64(int64(uint64(r) >> 32))
	aB = j
ae:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aA
	aC = aB
Y:
	n = aC
p:
	if base.B2i32(n == 0)|base.B2i32(0 <= aj) != 0 {
		K = n
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	bV = bU | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(bV))
	bl = n
	goto n
V:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if uint32(N) < uint32(bJ) {
		goto af
	}
	m.StepsLeft = b - 1
	bO = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = bO
h:
	if i == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	at = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(at))
	az = i
	aA = at
	aB = i
	goto ae
af:
	O = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = P + 24
	if !(uint32(ap) <= uint32(bK)) {
		m.StepsLeft = b - 1
		bN = Fn3395(m, l0, 1, 42, 16, O)
		a = m.M
		b = m.StepsLeft
		i = bN
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = O | aq
	bL = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	ar = bL + aq
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = ar
	as = P + 8
	if ar != 200 {
		i = as
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bM
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = O
	i = as
	goto h
ag:
	n = 0
	goto p
W:
	au = 1
	goto X
Z:
	ax = aw
	goto aa
ab:
	n = j
	goto p
ac:
	ay = aw
	goto ad
B:
	bt = al
	goto C
D:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = L
	C = 0
	D = c + 48
	bW = m.G0
	o = bW - 16
	m.G0 = o
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == C)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == C)|base.F64_ne(f, base.F64_trunc(f))) == C {
		goto ah
	}
	b1 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if b1&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	b2 = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 6
	*(*int64)(unsafe.Add(a, _consts[9])) = 94489280506
	b3 = 101
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(b3)
	*(*int32)(unsafe.Add(a, _consts[11])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[12])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[13])) = 9
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
q:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	m.StepsLeft = b - 1
	Fn10886(m, f, o+4)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+b5))) = uint8(b6)
ai:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	m.StepsLeft = b - 1
	Fn11038(m, l0, 694, c+16, 1)
	a = m.M
	b = m.StepsLeft
	ag = C
	goto f
ah:
	aD = c + 79
	Q = base.I32_trunc_sat_f64_s(f)
	if 0 <= Q {
		goto aj
	}
	bX = 45
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bX)
	E = 0 - Q
	R = c + 49
ak:
	aE = aD - R
	if aE <= 9 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	bZ = Fn622(m, R, E)
	a = m.M
	b = m.StepsLeft
	aH = bZ
an:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(b0)
	goto ai
aj:
	E = Q
	R = D
	goto ak
al:
	aF = 1
	aG = int32(uint32((32-base.I32_clz(E|aF))*1233) >> 12)
	bY = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[15])))
	if aE < aG-base.B2i32(uint32(E) < uint32(bY))+aF {
		aH = aD
		goto an
	}
	goto am
a:
	K = B
	goto g
k:
	B = bk
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	bj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(bj))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bj
	bk = l
	goto k
E:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if b7 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cp = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	l = cp
i:
	if l != 0 {
		goto ao
	}
	B = 0
	goto a
ap:
	e = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = S + 24
	if uint32(aI) <= uint32(b8) {
		goto aq
	}
	T = 1
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aM = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if aM == 99 {
		goto ar
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ce != 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cf+832, aM)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cb+cg))))
	if ch != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = V + 8
	aR = V + 24
	if uint32(aR) <= uint32(ci) {
		goto as
	}
	m.StepsLeft = b - 1
	ck = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if ck != 99 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = W + 8
	aU = W + 24
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cl) < uint32(aU) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	*(*int32)(unsafe.Add(a, uint32(W))) = T | e
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = cm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	if aV != 200 {
		F = aT
		goto c
	}
	aW = aT
at:
	X = k
	aX = aW
au:
	co = *(*int32)(unsafe.Add(a, uint32(X)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(X)+156)) = e
	Y = aX
r:
	l = Y
	goto i
aq:
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = e | aJ
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	aK = b9 + aJ
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = aK
	aL = S + 8
	if aK != 200 {
		l = aL
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = ca
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = e
	l = aL
	goto i
c:
	Y = F
	goto r
ar:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = U + 8
	aO = U + 24
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(cc) < uint32(aO) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	*(*int32)(unsafe.Add(a, uint32(U))) = T | e
	cd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = cd + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	if aP != 200 {
		F = aN
		goto c
	}
	X = x
	aX = aN
	goto au
av:
	Y = 0
	goto r
b:
	m.StepsLeft = b - 1
	cn = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	F = cn
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	*(*int32)(unsafe.Add(a, uint32(V))) = T | e
	cj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = cj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aS
	if aS == 200 {
		aW = aQ
		goto at
	}
	F = aQ
	goto c
F:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cq + aZ
	a0 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, a0)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cr - aZ
	g = a0
	goto e
G:
	Z = z + 1424
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = aa + 24
	if !(uint32(a1) <= uint32(ct)) {
		m.StepsLeft = b - 1
		cw = Fn3395(m, l0, 1, 42, 16, Z)
		a = m.M
		b = m.StepsLeft
		d = cw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | a2
	cu = *(*int32)(unsafe.Add(a, uint32(z)+1440))
	a3 = cu + a2
	*(*int32)(unsafe.Add(a, uint32(z)+1440)) = a3
	a4 = aa + 8
	if a3 != 200 {
		d = a4
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1432)) = cv
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = Z
	d = a4
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if base.F64_lt(f, float64(0)) != 0 {
		goto aw
	}
	a5 = 0
ax:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a5))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if uint32(G) < 3 {
		be = d
		goto J
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	H = (G<<2 + 7) & 524280
	if base.B2i32(a6 == 0)|base.B2i32(1024 < uint32(H)) != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = a7 + H
	if uint32(cz) < uint32(a8) {
		goto ay
	}
	bb = a7
	bc = a8
az:
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	g = d
	goto e
aw:
	a5 = 8
	goto ax
j:
	m.StepsLeft = b - 1
	bd = Fn3406(m, cy+996, H, base.B2i32(a6 != 0))
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(ab))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	goto I
ay:
	m.StepsLeft = b - 1
	cA = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if cA != 99 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = a9 + H
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(cB) < uint32(ba) {
		goto j
	}
	bb = a9
	bc = ba
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	g = d
	goto e
K:
	ac = g + 8
	goto L
M:
	ad = ac
	goto N
O:
	bh = y
	ae = bf - 4
	ak = bq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = bh - 1
	if uint32(I) <= uint32(af) {
		goto l
	}
	br = 32
	cL = int64(uint64(ak) >> (uint(br) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(cL)
	bs = ak << (uint(br) % 64)
	if base.B2i32(bs == 0) == 0 {
		bh = af
		ae = ae - 4
		ak = bs
		goto aB
	}
	J = af
	goto P
Q:
	bi = J << 2
	if bi == 0 {
		B = g
		goto a
	}
	base.MemoryFill(m, ad, int32(0), bi)
	B = g
	goto a
T:
	cF = 8
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	cH = cG - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ah)+8)), uint32(cH))
	goto U
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, i, aw, ax, ay, az, L, w, x, y, N, aA, aB, aC, z, s int32
	var A, aD, O, n, B, P, Q, R, S, C, T, U, aE, t, V, W int32
	var X, D, E, aF, aG, aH, aI, aJ, F, aK, aL, aM, aN, Y, e, c int32
	var Z, j, aO, aP, aa, aQ, aR, aS, aT, d, ab, u, aU, aV, ac, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, o, ad, ae, af, G, a5, ag, a6 int32
	var p, ah, a7, a8, ai, aj, ak, a9, ba, al, bb, am, k int32
	var f, H, q, v, bc, r, an, l, I, J, K, ao, ap, aq, ar int64
	var bd, g, as, h, at, au float64
	av = m.G0
	i = av - 16
	m.G0 = i
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25358440 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto k
	}
	y = 8637704
l:
	f = *(*int64)(unsafe.Add(a, uint32(y)))
	if f&-2147483648 == -541165879296 {
		goto m
	}
	H = f & -4294967296
	if H == -523986010112 {
		z = w
		s = x
		q = 0
		goto f
	}
	if H == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto d
	}
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	if H != -489626271744 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if N&2048 == 0 {
		goto h
	}
	h = base.F64_convert_i32_u(int32(uint32(N) >> 16))
d:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	k = 0
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return k
j:
	L = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, L, 1)
	a = m.M
	b = m.StepsLeft
	k = L
	goto c
f:
	if uint32(s) <= 1 {
		goto q
	}
	A = z + 8
r:
	v = *(*int64)(unsafe.Add(a, uint32(A)))
	if v&-4294967296 == -541165879296 {
		goto s
	}
	if 18446743528248705024 <= uint64(v) {
		goto t
	}
	r = v
u:
	O = 0
	n = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1106 < uint32(n)) == O {
		goto v
	}
	U = O
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = U
	V = aE
x:
	W = 0
	if uint32(V) < 3 {
		e = W
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int64)(unsafe.Add(a, uint32(X)+16))
	I = l & -4294967296
	if I != -541165879296 {
		goto y
	}
	e = base.B2i32(base.I32_wrap_i64(l) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Z != 0 {
		p = Z
		goto e
	}
	j = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 != 0 {
		d = j
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if ao&-4294967296 == -515396075520 {
		d = j
		goto a
	}
	aa = base.I32_wrap_i64(ao)
	if aa == 0 {
		d = j
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(ap&8 == 0) == 0 {
		goto z
	}
	if ap&16 == 0 {
		d = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aQ != 0 {
		d = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aR != 0 {
		d = j
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aS != 0 {
		d = 1
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	d = base.B2i32(aT != 0)
a:
	ab = d
A:
	if ab != 0 {
		goto B
	}
	u = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU-16))))
	if aV&8 == u {
		p = u
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 25489056 {
		p = u
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aZ == 0 {
		p = u
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)+8))))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	o = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		goto C
	}
	ad = 25494368
	if uint32(o) < uint32(ad) {
		goto D
	}
	ae = ad
E:
	if uint32(o) < 25494080 {
		goto F
	}
	af = ae
G:
	G = base.I32_div_s(o-af, int32(24))
	if base.B2i32(14 < uint32(G))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(G)%32))&1 == 0) != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[17])))
	ag = a5
I:
	a6 = base.I32_div_u_s(a1-a2, ag)
	p = a6
e:
	aq = q + 2
	if base.B2i32(uint64(q) <= uint64(aq))&base.B2i32(uint64(aq) <= uint64(base.I64_extend_i32_u(p))) == 0 {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+40)))
	ai = 8
	if e != 0 {
		goto K
	}
	aj = t<<(uint(ai)%32) | int32(uint32(t&65280)>>(uint(ai)%32))
L:
	*(*uint16)(unsafe.Add(a, uint32(a8+base.I32_wrap_i64(q)))) = uint16(aj)
	k = 1
	goto c
k:
	y = w
	goto l
m:
	z = w
	s = x
	q = f & 2147483647
	goto f
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = aB
	s = aC
	q = base.I64_trunc_sat_f64_u(h)
	goto f
n:
	g = base.F64_reinterpret_i64(f)
M:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto d
	}
	if base.F64_eq(g, g) != 0 {
		goto N
	}
	as = float64(0)
O:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = as
		goto d
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto d
h:
	m.StepsLeft = b - 1
	aA = Fn1672(m, l0, y, i+8)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto p
	}
	bd = *(*float64)(unsafe.Add(a, uint32(i)+8))
	g = bd
	goto M
N:
	as = g
	goto O
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		goto g
	}
	ar = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	if ar&-4294967296 == -515396075520 {
		goto g
	}
	al = base.I32_wrap_i64(ar)
	if al == 0 {
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(al+40))))
	if bb&8 != 0 {
		am = 602
		goto P
	}
g:
	am = 605
P:
	m.StepsLeft = b - 1
	Fn1069(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto c
Q:
	k = 0
	goto c
q:
	A = 8637704
	goto r
s:
	t = base.I32_wrap_i64(v)
	V = s
	goto x
t:
	m.StepsLeft = b - 1
	aD = Fn1672(m, l0, A, i+8)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto Q
	}
	bc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	r = bc
	goto u
v:
	B = (n - 1023) & 65535
	P = 52
	if 1076 <= uint32(n) {
		goto R
	}
	an = int64(uint64(r) >> (uint(base.I64_extend_i32_u(P-B)) % 64))
S:
	Q = base.I32_wrap_i64(an)
	R = 1
	S = R << (uint(B) % 32)
	if uint32(n) < 1055 {
		goto T
	}
	C = Q
U:
	if r < 0 {
		goto V
	}
	T = C
W:
	U = T
	goto w
R:
	an = r << (uint(base.I64_extend_i32_u(B-P)) % 64)
	goto S
T:
	C = int32(int64(Q&(S-R)) + int64(S))
	goto U
V:
	T = 0 - C
	goto W
X:
	if l&-17179869184 == -532575944704 {
		e = W
		goto b
	}
	if uint64(l) <= 18446743528248705023 {
		goto Y
	}
	if I == -485331304448 {
		e = 1
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(X+16)))
	K = J & -4294967296
	if K != -493921239040 {
		goto Z
	}
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J))+4))
	Y = base.B2i32(aN != 0)
ab:
	e = Y
	goto b
y:
	if I != -515396075520 {
		goto X
	}
	e = base.B2i32(base.I32_wrap_i64(l) != 0)
	goto b
Y:
	at = base.F64_reinterpret_i64(l)
	au = float64(0)
	e = base.F64_gt(at, au) | base.F64_lt(at, au)
	goto b
ac:
	D = base.I32_wrap_i64(J)
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if aF&48 != 0 {
		F = E
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 25437567 {
		F = E
		goto i
	}
	m.StepsLeft = b - 1
	aI = Fn5119(m, D)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = aJ
i:
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	Y = base.B2i32(aM&64 == 0)
	goto ab
Z:
	if K == -489626271744 {
		goto aa
	}
	if K == -498216206336 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = 1
	goto A
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ag = 1
	goto I
D:
	ae = 25494080
	goto E
F:
	af = 25493792
	goto G
J:
	ah = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, ah, 1)
	a = m.M
	b = m.StepsLeft
	k = ah
	goto c
K:
	aj = t
	goto L
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, i, aw, ax, ay, az, L, w, x, y, N, aA, aB, aC, z, s int32
	var A, aD, O, n, B, P, Q, R, S, C, T, U, aE, t, V, W int32
	var X, D, E, aF, aG, aH, aI, aJ, F, aK, aL, aM, aN, Y, e, c int32
	var Z, j, aO, aP, aa, aQ, aR, aS, aT, d, ab, u, aU, aV, ac, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, o, ad, ae, af, G, a5, ag, a6 int32
	var p, ah, a7, a8, ai, aj, ak, a9, ba, al, bb, am, k int32
	var f, H, q, v, bc, r, an, l, I, J, K, ao, ap, aq, ar int64
	var bd, g, as, h, at, au float64
	av = m.G0
	i = av - 16
	m.G0 = i
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25358440 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto k
	}
	y = 8637704
l:
	f = *(*int64)(unsafe.Add(a, uint32(y)))
	if f&-2147483648 == -541165879296 {
		goto m
	}
	H = f & -4294967296
	if H == -523986010112 {
		z = w
		s = x
		q = 0
		goto f
	}
	if H == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto d
	}
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	if H != -489626271744 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if N&2048 == 0 {
		goto h
	}
	h = base.F64_convert_i32_u(int32(uint32(N) >> 16))
d:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	k = 0
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return k
j:
	L = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, L, 1)
	a = m.M
	b = m.StepsLeft
	k = L
	goto c
f:
	if uint32(s) <= 1 {
		goto q
	}
	A = z + 8
r:
	v = *(*int64)(unsafe.Add(a, uint32(A)))
	if v&-4294967296 == -541165879296 {
		goto s
	}
	if 18446743528248705024 <= uint64(v) {
		goto t
	}
	r = v
u:
	O = 0
	n = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1106 < uint32(n)) == O {
		goto v
	}
	U = O
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = U
	V = aE
x:
	W = 0
	if uint32(V) < 3 {
		e = W
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int64)(unsafe.Add(a, uint32(X)+16))
	I = l & -4294967296
	if I != -541165879296 {
		goto y
	}
	e = base.B2i32(base.I32_wrap_i64(l) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Z != 0 {
		p = Z
		goto e
	}
	j = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 != 0 {
		d = j
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if ao&-4294967296 == -515396075520 {
		d = j
		goto a
	}
	aa = base.I32_wrap_i64(ao)
	if aa == 0 {
		d = j
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(ap&8 == 0) == 0 {
		goto z
	}
	if ap&16 == 0 {
		d = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aQ != 0 {
		d = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aR != 0 {
		d = j
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aS != 0 {
		d = 1
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	d = base.B2i32(aT != 0)
a:
	ab = d
A:
	if ab != 0 {
		goto B
	}
	u = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU-16))))
	if aV&8 == u {
		p = u
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 25489056 {
		p = u
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aZ == 0 {
		p = u
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)+8))))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	o = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		goto C
	}
	ad = 25494368
	if uint32(o) < uint32(ad) {
		goto D
	}
	ae = ad
E:
	if uint32(o) < 25494080 {
		goto F
	}
	af = ae
G:
	G = base.I32_div_s(o-af, int32(24))
	if base.B2i32(14 < uint32(G))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(G)%32))&1 == 0) != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[17])))
	ag = a5
I:
	a6 = base.I32_div_u_s(a1-a2, ag)
	p = a6
e:
	aq = q + 4
	if base.B2i32(uint64(q) <= uint64(aq))&base.B2i32(uint64(aq) <= uint64(base.I64_extend_i32_u(p))) == 0 {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+40)))
	ai = 16711935
	if e != 0 {
		goto K
	}
	aj = base.I32_rotr(t, int32(24))&ai | base.I32_rotr(t&ai, int32(8))
L:
	*(*int32)(unsafe.Add(a, uint32(a8+base.I32_wrap_i64(q)))) = aj
	k = 1
	goto c
k:
	y = w
	goto l
m:
	z = w
	s = x
	q = f & 2147483647
	goto f
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = aB
	s = aC
	q = base.I64_trunc_sat_f64_u(h)
	goto f
n:
	g = base.F64_reinterpret_i64(f)
M:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto d
	}
	if base.F64_eq(g, g) != 0 {
		goto N
	}
	as = float64(0)
O:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = as
		goto d
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto d
h:
	m.StepsLeft = b - 1
	aA = Fn1672(m, l0, y, i+8)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto p
	}
	bd = *(*float64)(unsafe.Add(a, uint32(i)+8))
	g = bd
	goto M
N:
	as = g
	goto O
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		goto g
	}
	ar = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	if ar&-4294967296 == -515396075520 {
		goto g
	}
	al = base.I32_wrap_i64(ar)
	if al == 0 {
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(al+40))))
	if bb&8 != 0 {
		am = 602
		goto P
	}
g:
	am = 605
P:
	m.StepsLeft = b - 1
	Fn1069(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto c
Q:
	k = 0
	goto c
q:
	A = 8637704
	goto r
s:
	t = base.I32_wrap_i64(v)
	V = s
	goto x
t:
	m.StepsLeft = b - 1
	aD = Fn1672(m, l0, A, i+8)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto Q
	}
	bc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	r = bc
	goto u
v:
	B = (n - 1023) & 65535
	P = 52
	if 1076 <= uint32(n) {
		goto R
	}
	an = int64(uint64(r) >> (uint(base.I64_extend_i32_u(P-B)) % 64))
S:
	Q = base.I32_wrap_i64(an)
	R = 1
	S = R << (uint(B) % 32)
	if uint32(n) < 1055 {
		goto T
	}
	C = Q
U:
	if r < 0 {
		goto V
	}
	T = C
W:
	U = T
	goto w
R:
	an = r << (uint(base.I64_extend_i32_u(B-P)) % 64)
	goto S
T:
	C = int32(int64(Q&(S-R)) + int64(S))
	goto U
V:
	T = 0 - C
	goto W
X:
	if l&-17179869184 == -532575944704 {
		e = W
		goto b
	}
	if uint64(l) <= 18446743528248705023 {
		goto Y
	}
	if I == -485331304448 {
		e = 1
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(X+16)))
	K = J & -4294967296
	if K != -493921239040 {
		goto Z
	}
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J))+4))
	Y = base.B2i32(aN != 0)
ab:
	e = Y
	goto b
y:
	if I != -515396075520 {
		goto X
	}
	e = base.B2i32(base.I32_wrap_i64(l) != 0)
	goto b
Y:
	at = base.F64_reinterpret_i64(l)
	au = float64(0)
	e = base.F64_gt(at, au) | base.F64_lt(at, au)
	goto b
ac:
	D = base.I32_wrap_i64(J)
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if aF&48 != 0 {
		F = E
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 25437567 {
		F = E
		goto i
	}
	m.StepsLeft = b - 1
	aI = Fn5119(m, D)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = aJ
i:
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	Y = base.B2i32(aM&64 == 0)
	goto ab
Z:
	if K == -489626271744 {
		goto aa
	}
	if K == -498216206336 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = 1
	goto A
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ag = 1
	goto I
D:
	ae = 25494080
	goto E
F:
	af = 25493792
	goto G
J:
	ah = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, ah, 1)
	a = m.M
	b = m.StepsLeft
	k = ah
	goto c
K:
	aj = t
	goto L
}
func Fn1324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, b, f, aB, aC, aD, G, aE, aF, aG, j, aH, aI, aJ, aK, aL int32
	var H, I, aM, aN, g, n, v, aO, aP, aQ, aR, aS, aT, aU, aV, o int32
	var J, w, K, aW, L, N, aX, aY, aZ, e, k, p, x, O, P, y int32
	var a0, l, Q, R, z, a1, q, S, a2, T, a3, A, U, a4, V, W int32
	var X, B, a5, Y, a6, Z, aa, ab, ac, i, a7, a8, a9, ad, ae, af int32
	var ag, ba, ah, bb, ai, aj, bc, ak, al, bd, be, am, an, ao, bf, d int32
	var bg, ap, bh, bi, r, bj, aq, bk, bl, C, bm, bn, ar, bo, as, at int32
	var bp, bq, au, br, bs, bt, bu, bv, bw, D, bx, h, av, aw, ax, by int32
	var bz, bA, bB, s, t, u, E, bC, bD, bE int32
	var F, ay, bF, bG, az, bH, bI, bJ, bK int64
	_, _, _ = aF, aI, bC
	aA = m.G0
	b = aA - 128
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f != 0 {
		goto k
	}
l:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = F & -4294967296
	if ay == -498216206336 {
		goto m
	}
	if F&-17179869184 == -532575944704 {
		goto n
	}
	m.StepsLeft = c - 1
	aN = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	g = aN
o:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if g == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ != 25358736 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aR-4)))
	if aS != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[6])))
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+448)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bF | -489626271744
	s = v
	t = 1
	u = n
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = s
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E != 0 {
		goto q
	}
r:
	m.G0 = b + 128
	m.StepsLeft = c
	return t
k:
	aB = 8506399
	aC = 8494337
	aD = b + 124
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aE) <= uint32(G) {
		goto s
	}
t:
	aF = 4
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = aG + G*40
	aH = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(aB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(aC))
	aI = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aD))
	aJ = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(aJ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(aH))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aL = aK + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(aL))
	goto l
s:
	m.StepsLeft = c - 1
	Fn5250(m, f)
	a = m.M
	c = m.StepsLeft
	goto t
m:
	g = base.I32_wrap_i64(F)
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if ay == -532575944704 {
		goto u
	}
	H = 8529440
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	s = aM
	t = 0
	u = I
	goto b
u:
	H = 8480040
	goto v
p:
	s = v
	t = 0
	u = n
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(aV)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 112
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	if o == 0 {
		goto e
	}
	w = J
	K = o << 2
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if aW != g {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(aY)+448)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bG | -489626271744
	D = 1
f:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if bx != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = *(*int32)(unsafe.Add(a, uint32(h)+1168))
	if 2 <= uint32(av) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+1168)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(h)+1164))
	ax = h + 1176
	if aw == ax {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, aw)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+1172)) = 8
	*(*int32)(unsafe.Add(a, uint32(h)+1164)) = ax
c:
	by = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s = bB
	t = D
	u = bA
	goto b
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if aZ == o {
		goto z
	}
	ad = g
	ae = o
	af = J
A:
	ag = 2
	*(*int32)(unsafe.Add(a, uint32(af+ae<<(uint(ag)%32)))) = ad
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = ba + 1
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(ah)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	az = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	if l1 != 0 {
		goto B
	}
	ai = 8637704
C:
	bH = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	if uint32(l1) <= 1 {
		goto D
	}
	aj = l2 + 24
E:
	bI = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + ak
	al = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ | -498216206336
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	am = be + 72
	an = 16
	ao = 24
	bf = m.G0
	d = bf - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + ak
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+56)))
	r = *(*int32)(unsafe.Add(a, uint32(bi)+844))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	m.StepsLeft = c - 1
	Fn6985(m, d+ao, r, l0, bj)
	a = m.M
	c = m.StepsLeft
	aq = d + an
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bk != 0 {
		goto F
	}
	at = 0
	m.StepsLeft = c - 1
	bp = Fn6640(m, l0, ap+72, am, aq)
	a = m.M
	c = m.StepsLeft
	if bp == at {
		au = at
		goto G
	}
H:
	m.StepsLeft = c - 1
	bq = Fn5157(m, l0, aq, b+an, b+ao, l2, 0)
	a = m.M
	c = m.StepsLeft
	au = bq
G:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	m.G0 = d + 32
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358400
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	D = au
	goto f
x:
	L = 4
	N = K - L
	if N != 0 {
		w = w + L
		K = N
		goto w
	}
	goto e
z:
	e = l0 + 1160
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k == l0+1176 {
		l = 16
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == 0 {
		goto I
	}
	if 268435455 < uint32(p) {
		goto J
	}
	x = 1
	O = 3
	P = p << (uint(O) % 32)
	l = p<<(uint(x)%32) | base.B2i32(uint32(O) < uint32(x<<(uint(0-base.I32_clz(P-x))%32)-P))
g:
	if l0+1176 == k {
		goto K
	}
	W = l << 2
	m.StepsLeft = c - 1
	X = Fn1064(m, k, W)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		aa = X
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B&1 == 0 {
		goto L
	}
	Y = B & -2
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	m.StepsLeft = c - 1
	Z = Fn5610(m, a6, 2, W, k, Y)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		aa = Z
		goto h
	}
	i = 0
a:
	if i == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	ad = a8
	ae = a7
	af = a9
	goto A
J:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&1 != 0 {
		goto N
	}
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+74)) = uint8(a0)
	i = 0
	goto a
I:
	l = 1
	goto g
N:
	m.StepsLeft = c - 1
	Fn6732(m, y&-2)
	a = m.M
	c = m.StepsLeft
	i = 0
	goto a
i:
	i = ac
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	ac = 1
	goto i
K:
	Q = l << 2
	m.StepsLeft = c - 1
	R = Fn1061(m, Q)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto O
	}
	A = R
	U = k
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = a4 << 2
	if V != 0 {
		goto Q
	}
R:
	ab = A
	goto j
O:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z&1 == 0 {
		goto S
	}
	q = 0
	S = z & -2
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+112))
	m.StepsLeft = c - 1
	T = Fn5610(m, a2, q, Q, q, S)
	a = m.M
	c = m.StepsLeft
	if T == q {
		ac = q
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = T
	U = a3
	goto P
S:
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+73)) = uint8(a1)
	i = 0
	goto a
Q:
	base.MemoryCopy(m, A, U, V)
	goto R
h:
	ab = aa
	goto j
L:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(a5)
	i = 0
	goto a
M:
	D = 0
	goto f
B:
	ai = l2 + 16
	goto C
D:
	aj = 8637704
	goto E
F:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	C = int32(uint32(bl) >> 8)
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ar = int32(uint32(bn)>>6) & 31
	if uint32(C) < uint32(ar) {
		goto T
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	as = bo + (C-ar)<<3
U:
	bK = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bK
	goto H
T:
	as = r + C<<3 + 16
	goto U
y:
	*(*int32)(unsafe.Add(a, uint32(h)+1168)) = av - 1
	goto c
q:
	bC = 8
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	bE = bD - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+8)), uint32(bE))
	goto r
}
func Fn1383(m *base.Module, l0 int32) {
	var z uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, g, bj, bk, h, c, p, i, f, ac, bl, bm, ad, ae, bn, bo int32
	var af, ag, bp, bq, br, q, bs, ah, bt, bu, ai, aj, bv, bw, ak, k int32
	var bx, al, d, am, by, an, A, r, ao, bz, ap, aq, s, bA, ar, as int32
	var at, au, B, C, D, E, F, bB, G, t, bC, H, I, u, bD, bE int32
	var j, bF, e, av, aw, bG, bH, J, v, ax, bI, ay, az, w, bJ, aA int32
	var aB, aC, aD, K, L, N, O, P, bK, Q, x, bL, R, S, aE, aF int32
	var T, aG, aH, aI, aJ, aK, U, bM, y, aL, bN, aM, aN, bO, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, bP, V, bQ, bR, bS, bT, bU, aW, bV, bW int32
	var aX, bX, bY, aY, bZ, b0, b1, b2, W, b3, b4, aZ, b5, a0, b6, b7 int32
	var a1, b8, b9, a2, ca, cb, cc, cd, X, ce, cf, a3, cg int32
	var a4, ch, ci, l, n, a5, a6, Y, a7, a8, cj, ck, a9, ba, Z, bb int64
	var bc, o, bd, be, aa, cl, bf, bg, cm, bh int64
	var ab float64
	_, _, _, _, _, _ = bC, bL, b3, b5, ce, cg
	bi = m.G0
	g = bi - 16
	m.G0 = g
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	c = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	i = *(*int32)(unsafe.Add(a, uint32(h)+788))
	if i == 0 {
		goto m
	}
	af = p + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if ag == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	br = Fn1015(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto o
	}
	ai = af
p:
	aj = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
a:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+788))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		goto q
	}
r:
	k = bv
s:
	if k != 0 {
		goto t
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[18]))))
	if al != -2147483648 {
		u = al
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	am = Fn1044(m, d)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto u
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if by != 0 {
		goto v
	}
w:
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	A = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[18])), uint32(an))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = r & 128
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = r & 15
	if ap == A {
		C = A
		D = A
		goto b
	}
	aq = m.G1
	s = aq + 52
	bA = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bA != ar&1073741823 {
		H = 63
		goto c
	}
	if r&3 != 1 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if as == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as - 1
	I = 0
x:
	if I != 0 {
		goto y
	}
	u = an
f:
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l0+36))))
	if ci<<32 != -523986010112 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = base.I64_extend_i32_u(u) | -541165879296
	ab = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	if base.F64_ne(ab, ab) != 0 {
		goto B
	}
	n = base.I64_trunc_sat_f64_s(ab)
	if k != 0 {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	av = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto D
	}
	aw = e + 24
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if bG != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 658
	ck = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ck
	a9 = 1000
	ba = base.I64_div_s(n, a9)
	Z = (n-ba*a9)>>63 + ba
	if Z < -8640000000000 {
		goto G
	}
	bb = Z
H:
	if 8640000000000 < Z {
		goto I
	}
	bc = bb
J:
	m.StepsLeft = b - 1
	bH = Fn6465(m, aw, e+112, bc, g)
	a = m.M
	b = m.StepsLeft
	J = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = v & 128
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = v & 15
	if ay == J {
		L = J
		N = J
		goto d
	}
	az = m.G1
	w = az + 52
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bJ != aA&1073741823 {
		R = 63
		goto e
	}
	if v&3 != 1 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aB == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB - 1
	S = 0
K:
	if S != 0 {
		goto L
	}
	aE = bH
M:
	o = base.I64_extend_i32_s(aE) + n
	*(*float64)(unsafe.Add(a, uint32(l0+32))) = base.F64_convert_i64_s(o)
	bd = 86400000
	be = base.I64_div_s(o, bd)
	aF = 7
	T = base.I32_rem_s(base.I32_wrap_i64((o-be*bd)>>63+be)+4, aF)
	if T < 0 {
		goto N
	}
	aG = T
O:
	aa = -541165879296
	*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = base.I64_extend_i32_u(aG) | aa
	cl = base.I64_div_u_s(o+46387767571200000, int64(86400000))
	aH = 3
	aI = base.I32_wrap_i64(cl)<<2 | aH
	aJ = 146097
	aK = base.I32_div_u_s(aI, aJ)
	bf = base.I64_extend_i32_u(aI-aK*aJ|aH) * 2939745
	U = base.I32_wrap_i64(bf)
	bM = base.B2i32(3598247879 < uint32(U))
	y = aK*100 + base.I32_wrap_i64(int64(uint64(bf)>>32)) + bM
	aL = y - 1468000
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = base.I64_extend_i32_u(aL) | aa
	bN = base.I32_div_u_s(U, int32(11758980))
	aM = 2141
	aN = bN*aM + 132377
	bO = base.I32_div_u_s(aN&65535, aM)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = base.I64_extend_i32_u(bO+1) | aa
	aO = int32(uint32(aN) >> 16)
	if 3598247879 < uint32(U) {
		goto P
	}
	aP = aO
Q:
	bg = -541165879296
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = base.I64_extend_i32_u(aP) | bg
	aQ = y - 1469969
	aR = base.I32_div_s(aQ, int32(4))
	aS = y - 1469601
	aT = 400
	aU = base.I32_div_s(aS, aT)
	aV = y - 1469901
	bP = base.I32_div_s(aV, int32(-100))
	V = 31
	bQ = base.I32_rem_s(aV, int32(100))
	cm = base.I64_div_u_s(base.I64_extend_i32_s(aR+(aU+aL*365+bP)+(aS-aU*aT)>>(uint(V)%32)+int32(uint32(bQ)>>(uint(V)%32))+(aQ-aR<<2)>>(uint(V)%32)-719050)*-86400000+o, int64(1000))
	bh = cm&4294967295 | bg
R:
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = bh
S:
	m.G0 = g + 16
	m.StepsLeft = b
	return
i:
	a0 = 8530192
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+40)))
	m.StepsLeft = b - 1
	a1 = Fn927(m, b7)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b8 < 0 {
		goto T
	}
	m.StepsLeft = b - 1
	b9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a2 = b9
U:
	ca = *(*int32)(unsafe.Add(a, _consts[21]))
	cb = *(*int32)(unsafe.Add(a, _consts[22]))
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if cc == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	cd = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	ce = Fn985(m, a0, cd, 1, X)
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
V:
	m.StepsLeft = b - 1
	cf = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	cg = Fn985(m, a1, cf, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = cb
	*(*int32)(unsafe.Add(a, _consts[21])) = ca
	if base.B2i32(a2 == 0) == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aW = 8530256
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+40)))
	m.StepsLeft = b - 1
	aX = Fn927(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, _consts[20]))
	if bX < 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aY = bY
Z:
	bZ = *(*int32)(unsafe.Add(a, _consts[21]))
	b0 = *(*int32)(unsafe.Add(a, _consts[22]))
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if b1 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	b2 = Fn1018(m, aW)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	b3 = Fn985(m, aW, b2, 1, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, W)
	a = m.M
	b = m.StepsLeft
aa:
	m.StepsLeft = b - 1
	b4 = Fn1018(m, aX)
	a = m.M
	b = m.StepsLeft
	aZ = 25925896
	m.StepsLeft = b - 1
	b5 = Fn985(m, aX, b4, 1, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = b0
	*(*int32)(unsafe.Add(a, _consts[21])) = bZ
	if base.B2i32(aY == 0) == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU+40))) = S
	goto i
D:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT+40))) = av
	goto j
y:
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(bS+40))) = I
	goto i
u:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+40))) = am
	goto j
l:
	k = 0
	goto s
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	f = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 86400
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+132)) = a4
	ch = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(f)+140)) = ch
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = a4
	m.StepsLeft = b - 1
	Fn6460(m, f)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bm - ac
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		goto ae
	}
af:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+788))
	*(*int32)(unsafe.Add(a, uint32(h)+788)) = f
	if ae == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bn = Fn6462(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(h)+788))
	if bo != 0 {
		goto a
	}
ag:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(h)+788)) = 0
	goto ag
ae:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto af
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 3
	q = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = c
	if q == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = bs - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
k:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bt + 1
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = bu
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto r
t:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = bx
	goto f
v:
	m.StepsLeft = b - 1
	Fn6461(m, d+24)
	a = m.M
	b = m.StepsLeft
	goto w
c:
	I = H
	goto x
b:
	E = d + 4
ah:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	bB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(F), base.Ui32(C)))
	if F != bB {
		goto ah
	}
	G = 0
	if base.B2i32(ap == G)|base.B2i32(ao == G) == G {
		goto ai
	}
aj:
	t = 0
	if base.B2i32(bz == t)&base.B2i32(t <= F) != 0 {
		H = t
		goto c
	}
	bC = base.AtomicNotify(m, E, int32(0), int32(1))
	H = t
	goto c
g:
	if ao != 0 {
		goto ak
	}
al:
	at = ar << 1 & (r << 29) >> 31 & 2147483647
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	if B == aq+124 {
		C = at
		D = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B-4))) = au
	C = at
	D = s
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = d + 16
	goto al
ai:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = 0
	goto aj
z:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u == bD {
		goto S
	}
	goto A
B:
	l = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = l
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = l
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = l
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = l
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = l
	bh = l
	goto R
C:
	bE = m.G0
	j = bE - 32
	m.G0 = j
	a5 = 1000
	a6 = base.I64_div_s(n, a5)
	Y = (n-a6*a5)>>63 + a6
	if Y < -8640000000000 {
		goto am
	}
	a7 = Y
an:
	if 8640000000000 < Y {
		goto ao
	}
	a8 = a7
ap:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 658
	cj = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cj
	m.StepsLeft = b - 1
	bF = Fn6465(m, k, k+88, a8, j+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 32
	aE = bF
	goto M
am:
	a7 = -8639999913600
	goto an
ao:
	a8 = 8640000000000
	goto ap
E:
	m.StepsLeft = b - 1
	Fn6461(m, aw)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	bb = -8639999913600
	goto H
I:
	bc = 8640000000000
	goto J
e:
	S = R
	goto K
d:
	O = e + 4
aq:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P), base.Ui32(L)))
	if P != bK {
		goto aq
	}
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(ax == Q) == Q {
		goto ar
	}
as:
	x = 0
	if base.B2i32(bI == x)&base.B2i32(x <= P) != 0 {
		R = x
		goto e
	}
	bL = base.AtomicNotify(m, O, int32(0), int32(1))
	R = x
	goto e
h:
	if ax != 0 {
		goto at
	}
au:
	aC = aA << 1 & (v << 29) >> 31 & 2147483647
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	if K == az+124 {
		L = aC
		N = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aD
	L = aC
	N = w
	goto d
at:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = e + 16
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto as
N:
	aG = T + aF
	goto O
P:
	aP = aO - 12
	goto Q
Y:
	aY = 0
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ac
T:
	a2 = 0
	goto U
W:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, b, i, aa, ab, ac, y, ad, ae, af, p, ag, ah, ai, aj, ak int32
	var s, z, al, am, an, ao, ap, f, A, aq, B, ar, as, at, au, av int32
	var aw, d, u, ax, C, ay, D, E, az, aA, F, G, aB, aC, j, e int32
	var H, aD, aE, aF, I, J, aG, aH, aI, aJ, g, K, aK, v, k, aL int32
	var aM, L, l, aN, aO, aP, aQ, N, aR, aS, aT, O, aU, aV, aW, P int32
	var Q, R, S, aX, w, T, aY, aZ, a0, a1, q, a2, U, a3, V, a4 int32
	var a5, a6, t, h, a7, W, X, Y, n, x, a8, a9, ba int32
	var r, bb, o, bc int64
	_, _, _ = ae, ah, a8
	Z = m.G0
	b = Z - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto j
	}
k:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r&-4294967296 != -498216206336 {
		o = r
		goto f
	}
	s = base.I32_wrap_i64(r)
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 25361976 {
		goto l
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if an&48 != 0 {
		o = r
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 25437567 {
		o = r
		goto f
	}
	f = s
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if aq&48 != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ar != 25437567 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+672))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if at == av {
		goto p
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aw != 0 {
		j = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		j = d
		goto b
	}
	u = d & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax != 0 {
		j = d
		goto b
	}
	C = u - -64
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(d)>>6)&16380-256)))))
	D = int32(uint32(d) >> 3)
	if int32(uint32(ay)>>(uint(D)%32))&1 != 0 {
		j = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+32))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if az != 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aA == 1 {
		j = d
		goto b
	}
	F = 1
	G = D&131071 + F
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(G)>>3)&32764-256)))))
	if int32(uint32(aC)>>(uint(G)%32))&F == aB {
		j = d
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	j = d
b:
	e = j
e:
	if e != 0 {
		goto r
	}
s:
	if e == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 25361976 {
		K = e
		goto g
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = bb
f:
	I = 0
	if 18446743528248705024 <= uint64(o) {
		goto u
	}
	J = I
v:
	switch J {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = 8506970
	ab = 8519969
	ac = b + 140
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ad) <= uint32(y) {
		goto E
	}
F:
	ae = 4
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+4))))
	p = af + y*40
	ag = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(aa))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+4)), uint32(ab))
	ah = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(ac))
	ai = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+32)), uint32(ai))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+24)), uint32(ag))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	ak = aj + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(ak))
	goto k
E:
	m.StepsLeft = c - 1
	Fn5250(m, i)
	a = m.M
	c = m.StepsLeft
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x != 0 {
		goto H
	}
I:
	m.G0 = b + 144
	m.StepsLeft = c
	return n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25954168
	aK = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 343597383698
	v = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	k = 0
	bc = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	aL = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 | 1
	m.StepsLeft = c - 1
	aM = Fn1798(m, K+16, b+24)
	a = m.M
	c = m.StepsLeft
	if aM == k {
		h = k
		goto d
	}
	L = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN == 1 {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aU-l) <= 1 {
		goto K
	}
	P = l
L:
	Q = P + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if uint32(Q) < uint32(l) {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R != 0 {
		goto M
	}
	S = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l<<1+S))) = 2687017
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = aX
O:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if T == w {
		goto P
	}
	if 1073741823 <= uint32(w-T) {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a4 == 1 {
		goto R
	}
	m.StepsLeft = c - 1
	a6 = Fn5138(m, b+24, V, 0)
	a = m.M
	c = m.StepsLeft
	t = a6
h:
	if t == 0 {
		h = k
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(t) | -489626271744
	h = 1
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	switch a7 - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		n = h
		goto c
	}
l:
	K = s
	goto g
n:
	e = f
	goto e
o:
	e = f
	goto e
p:
	e = f
	goto e
q:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	e = d
	goto e
r:
	if e != f {
		f = e
		goto m
	}
	goto s
t:
	H = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, H, 1)
	a = m.M
	c = m.StepsLeft
	n = H
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8519969
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503635
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 2)
	a = m.M
	c = m.StepsLeft
	n = I
	goto c
y:
	g = 8477382
	goto a
z:
	g = 8534366
	goto a
A:
	aG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto a
B:
	g = 8411591
	goto a
D:
	g = 8479425
	goto a
C:
	g = 8493787
	goto a
w:
	g = 8480040
	goto a
x:
	g = 8529440
	goto a
u:
	J = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto v
J:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aO) < uint32(l+2) {
		goto U
	}
	N = l
V:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aS = 10537
	*(*uint16)(unsafe.Add(a, uint32(N+aR))) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = aT + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	w = O
	goto O
U:
	m.StepsLeft = c - 1
	aP = Fn1105(m, L, 2)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		h = k
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = aQ
	goto V
K:
	m.StepsLeft = c - 1
	aV = Fn1106(m, L, 2)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		h = k
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = aW
	goto L
M:
	S = R
	goto N
P:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+448))
	t = a1
	goto h
Q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+160))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = a2 + U
	m.StepsLeft = c - 1
	Fn11038(m, q, 129, 0, U)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = a3 - 1
	h = k
	goto d
R:
	m.StepsLeft = c - 1
	a5 = Fn5137(m, b+24, V, 0)
	a = m.M
	c = m.StepsLeft
	t = a5
	goto h
i:
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	n = h
	goto c
T:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X == v {
		n = h
		goto c
	}
	Y = X
	goto i
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W != v {
		Y = W
		goto i
	}
	n = h
	goto c
H:
	a8 = 8
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	ba = a9 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+8)), uint32(ba))
	goto I
}
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, d, l, aS, aT, aU, W, aV, aW, aX, u, aY, aZ, a0, a1, a2 int32
	var x, X, a3, a4, a5, a6, a7, i, Y, a8, Z, a9, ba, bb, bc, bd int32
	var be, g, I, bf, aa, bg, ab, ac, bh, bi, ad, ae, bj, bk, n, h int32
	var af, bl, bm, bn, ag, ah, bo, bp, bq, br, j, ai, aj, ak, al, bs int32
	var J, y, bt, e, z, K, c, o, am, bu, bv, bw, L, bx, by, bz int32
	var an, bA, ao, bB, N, ap, O, bC, bD, aq, bE, ar, A, bF, bG, as int32
	var bH, bI, v, at, bJ, bK, B, bL, f, k, bM, au, bN, av, bO, aw int32
	var ax, p, C, ay, r, az, aA, bP, aB, bQ, bR, bS, P, Q, aC, aD int32
	var R, aE, aF, bT, aG, aH, aI, D, bU, aJ, aK, aL, aM, aN, aO, bV int32
	var bW, aP, bX, aQ, bY, bZ, S, w, T, b0, b1, U, V, b2, b3, b4 int32
	var q, b5, s, b6, E, F int64
	var G, H, t float64
	_, _, _ = aW, aZ, b2
	aR = m.G0
	d = aR - 32
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	if l != 0 {
		goto q
	}
r:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(q) {
		goto s
	}
	E = q
t:
	if l1 != 0 {
		goto u
	}
	aj = 8637704
v:
	if uint32(l1) <= 1 {
		goto w
	}
	ak = l2 + 24
x:
	m.StepsLeft = b - 1
	al = Fn7691(m, l0, aj, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs
	J = 0
	if al == J {
		T = J
		goto m
	}
	if uint64(E) < 18446743528248705024 {
		goto y
	}
	G = base.F64_convert_i32_s(base.I32_wrap_i64(E))
z:
	y = 0
	bt = m.G0
	e = bt - 80
	m.G0 = e
	m.StepsLeft = b - 1
	z = Fn7693(m, l0, d+24)
	a = m.M
	b = m.StepsLeft
	if z == y {
		w = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.F64_ne(G, G) != 0 {
		goto A
	}
	H = G
B:
	c = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = e + 16
	am = 0
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if bu <= am {
		goto C
	}
d:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 0 < bE {
		goto e
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == ar {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bF != 1178881536 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if bG != 1430672896 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32, int32, int32))(m, o, as, e+12)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*int16)(unsafe.Add(a, uint32(e)+20)))
	at = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at < bJ {
		f = 0
		k = at
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if v < 0 {
		goto D
	}
	B = v >> 5
E:
	if v&17 != 0 {
		f = B
		k = 0
		goto h
	}
	if v&2 != 0 {
		f = B
		k = e + 22
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = B
	k = bL
h:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	if v&4 == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	au = bM - 4
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bN - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aw = bO - 4
	if aw == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
i:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ax <= 0 {
		goto F
	}
	if ax != 7 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	w = y
g:
	m.G0 = e + 80
	if w == 0 {
		T = J
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(w) | -489626271744
	T = 1
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	U = T
n:
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if V != 0 {
		goto G
	}
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return U
q:
	aS = 8506806
	aT = 8494337
	aU = d + 28
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aV) <= uint32(W) {
		goto I
	}
J:
	aW = 4
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+4))))
	u = aX + W*40
	aY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(aS))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+4)), uint32(aT))
	aZ = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(aU))
	a0 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+32)), uint32(a0))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+24)), uint32(aY))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	a2 = a1 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(a2))
	goto r
I:
	m.StepsLeft = b - 1
	Fn5250(m, l)
	a = m.M
	b = m.StepsLeft
	goto J
s:
	if q&-4294967296 != -498216206336 {
		s = q
		goto j
	}
	x = base.I32_wrap_i64(q)
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 == 25377272 {
		goto K
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if a5&48 != 0 {
		s = q
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if a7 != 25437567 {
		s = q
		goto j
	}
	i = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if a8&48 != 0 {
		goto M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if a9 != 25437567 {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+672))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bb == bd {
		goto O
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if be != 0 {
		n = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if g == 0 {
		n = g
		goto c
	}
	I = g & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if bf != 0 {
		n = g
		goto c
	}
	aa = I - -64
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(g)>>6)&16380-256)))))
	ab = int32(uint32(g) >> 3)
	if int32(uint32(bg)>>(uint(ab)%32))&1 != 0 {
		n = g
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if bh != 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bi == 1 {
		n = g
		goto c
	}
	ad = 1
	ae = ab&131071 + ad
	bj = 0
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(ae)>>3)&32764-256)))))
	if int32(uint32(bk)>>(uint(ae)%32))&ad == bj {
		n = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	n = g
c:
	h = n
f:
	if h != 0 {
		goto Q
	}
R:
	if h == 0 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn == 25377272 {
		ai = h
		goto o
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = b5
j:
	ag = 0
	if 18446743528248705024 <= uint64(s) {
		goto T
	}
	ah = ag
U:
	switch ah {
	case 0, 2:
		j = 8463970
		goto a
	default:
	case 4:
		goto V
	case 6:
		goto W
	case 8:
		goto X
	case 10:
		goto Y
	case 12:
		goto Z
	case 13:
		goto aa
	case 14:
		goto ab
	case 15:
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b6 = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	E = b6
	goto t
K:
	ai = x
	goto o
M:
	h = i
	goto f
N:
	h = i
	goto f
O:
	h = i
	goto f
P:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	h = g
	goto f
Q:
	if h != i {
		i = h
		goto L
	}
	goto R
S:
	af = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, af, 1)
	a = m.M
	b = m.StepsLeft
	U = af
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8494337
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464366
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 2)
	a = m.M
	b = m.StepsLeft
	U = ag
	goto n
X:
	j = 8477382
	goto a
Y:
	j = 8534366
	goto a
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto a
aa:
	j = 8411591
	goto a
ac:
	j = 8479425
	goto a
ab:
	j = 8493787
	goto a
V:
	j = 8480040
	goto a
W:
	j = 8529440
	goto a
T:
	ah = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto U
u:
	aj = l2 + 16
	goto v
w:
	ak = 8637704
	goto x
y:
	G = base.F64_reinterpret_i64(E)
	goto z
A:
	H = math.Float64frombits(uint64(0x7ff0000000000001))
	goto B
C:
	if K == 0 {
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if bv != 1313231360 {
		goto ae
	}
	if c == 0 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw != 1178881536 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = 0
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(L)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = base.I32_div_s(bx, int32(2))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bz != 0 {
		goto ah
	}
	an = 20
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = an
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	if bA == 1 {
		goto aj
	}
ak:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(N)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = N
	if base.I64_reinterpret_f64(H) < F {
		goto al
	}
	t = H
	O = am
am:
	if base.F64_ne(t, t) != 0 {
		goto an
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
		goto ao
	}
	if base.F64_eq(t, float64(0)) != 0 {
		goto k
	}
	aq = c + 312
	m.StepsLeft = b - 1
	Fn9530(m, aq, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, aq)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	Fn9548(m, K+8, c+24, o)
	a = m.M
	b = m.StepsLeft
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	goto d
ah:
	an = by
	goto ai
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if ao != 25542640 {
		goto ap
	}
aq:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(bB)
	goto ak
ap:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto aq
al:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(ap)
	t = base.F64_neg(H)
	O = ap
	goto am
an:
	bC = O | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(bC)
	goto k
ao:
	bD = O | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(bD)
	goto k
F:
	p = 0
	if k != 0 {
		goto ar
	}
	C = 2
as:
	if uint32(f) <= 15 {
		goto at
	}
	m.StepsLeft = b - 1
	bV = Fn330(m, C, f)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto l
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bW + aP
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bX - aP
	aQ = p
au:
	S = aQ
p:
	w = S
	goto g
e:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = y
	goto g
D:
	B = bK
	goto E
ar:
	C = k
	goto as
l:
	m.StepsLeft = b - 1
	bZ = Fn5975(m, l0, k, f, p)
	a = m.M
	b = m.StepsLeft
	S = bZ
	goto p
b:
	m.StepsLeft = b - 1
	bY = Fn5976(m, l0, k, f, p)
	a = m.M
	b = m.StepsLeft
	S = bY
	goto p
at:
	if f == 0 {
		goto l
	}
	ay = f & 3
	if 4 <= uint32(f) {
		goto av
	}
	aC = p
	aD = p
aw:
	R = C + aD<<1
	aE = aC
	aF = ay
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aG = bT | aE
	aH = aF - 1
	if aH != 0 {
		R = R + 2
		aE = aG
		aF = aH
		goto ax
	}
	aI = aG
ay:
	if uint32(aI&65535) <= 255 {
		goto l
	}
	if 2 < uint32(f) {
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[29])))
	if f == 1 {
		goto az
	}
	if 127 < uint32(D) {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[30]))))
	if aK == 255 {
		goto b
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if 127 < uint32(aL) {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[30]))))
	if aM == 255 {
		goto b
	}
	aN = aJ + aK<<8 + aM<<2
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		aQ = aO
		goto au
	}
	goto b
av:
	r = C
	az = p
	aA = p
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	aB = 4
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(r+aB))))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	P = bP | (bQ | (bR | (bS | az)))
	Q = aA + aB
	if f&12 != Q {
		r = r + 8
		az = P
		aA = Q
		goto aB
	}
	if ay == 0 {
		aI = P
		goto ay
	}
	aC = P
	aD = Q
	goto aw
az:
	if 255 < uint32(D) {
		goto b
	}
	aN = aJ + D<<2 + 16384
	goto aA
G:
	b2 = 8
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	b4 = b3 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+8)), uint32(b4))
	goto H
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, aL, b, aM, u, aN, e, C, aO, aP, aQ, aR, aS, W, o, X int32
	var aT, aU, Y, Z, aa, aV, ab, aW, aX, aY, ac, ad, ae, v, aZ, a0 int32
	var a1, af, ag, ah, D, w, f, ai, E, aj, a2, a3, a4, a5, F, a6 int32
	var d, a7, ak, a8, G, al, H, a9, i, j, ba, g, x, bb, am, an int32
	var I, bc, ao, ap, bd, aq, ar, J, be, as, at, K, y, au, L, av int32
	var N, bf, k, bg, bh, O, aw, P, bi, l, n, bj, h, z, bk, ax int32
	var ay, Q, bl, az, aA, bm, aB, aC, R, bn, aD, aE, S, A, aF, aG int32
	var aH, p, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, aI, by, bz, bA int32
	var T, bB, bC, U, bD, bE, bF, bG, bH, bI, aJ, bJ, q, bK, bL int32
	var r, s, bM, B, V, aK int64
	_ = bC
	t = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	aM = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = b + 72
	aN = m.G0
	e = aN - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	if C == t {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+56)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if C != aR {
		goto h
	}
	m.StepsLeft = c - 1
	aS = Fn5435(m, l0, u)
	a = m.M
	c = m.StepsLeft
	v = aS
m:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	if v == 0 {
		q = t
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(a1-12)))
	if af == 0 {
		q = v
		goto b
	}
	ag = b - -64
	ah = 48
	D = l0 + ah
	w = l0 + 52
	f = b + 36
	ai = b + ah
	E = t
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = E << 3
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	r = *(*int64)(unsafe.Add(a, uint32(aj+a3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	s = r & -4294967296
	if s <= -489626271745 {
		goto o
	}
	if s == -485331304448 {
		goto p
	}
	if s != -489626271744 {
		goto d
	}
	O = base.I32_wrap_i64(r)
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw&8 == 0 {
		goto q
	}
	l = O
	n = aw
r:
	if n&512 == 0 {
		p = l
		goto c
	}
	if n&2048 != 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n&64 != 0 {
		goto t
	}
	h = bj
u:
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n&1024 != 0 {
		goto v
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aB = (bm + 208) & 255
	if uint32(z) < 2 {
		A = aB
		goto e
	}
	aC = aB
	R = h + 2
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aD = aC*10 + (bn+208)&255
	aE = R + 2
	if uint32(aE) < uint32(h+z<<1) {
		aC = aD
		R = aE
		goto w
	}
	S = aD
x:
	if S < 0 {
		p = l
		goto c
	}
	A = S
e:
	aF = 1
	p = A<<(uint(aF)%32) | aF
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
i:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aK = *(*int64)(unsafe.Add(a, uint32(bu+aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u | 4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	bx = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	aI = b + 68
	m.StepsLeft = c - 1
	by = Fn7000(m, l0, ag, f, b+88, aI)
	a = m.M
	c = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	T = 0
	if by == T {
		U = T
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB == 0 {
		U = 1
		goto j
	}
	m.StepsLeft = c - 1
	bC = Fn1070(m, aI, l0, ag, f)
	a = m.M
	c = m.StepsLeft
	U = 0
j:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if U == 0 {
		q = T
		goto b
	}
	aJ = E + 1
	if aJ != af {
		E = aJ
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q = bJ
b:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	m.G0 = b + 112
	m.StepsLeft = c
	return q
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if W == 45 {
		goto z
	}
	o = W
A:
	if base.B2i32(28 <= uint32(o))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(o)%32))&1 == 0) != 0 {
		goto y
	}
	X = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[32])))
	m.StepsLeft = c - 1
	Y = Fn5881(m, l0, 25377512, aT, C, aU, X)
	a = m.M
	c = m.StepsLeft
	Z = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	if Y != 0 {
		goto B
	}
	ac = X
	ad = aa
	ae = Z
C:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	v = ac
	goto m
z:
	o = 2
	goto A
B:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = 0
	m.StepsLeft = c - 1
	aW = Fn1633(m, l0, o, base.B2i32(aV != ab), e+12, ab)
	a = m.M
	c = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = aW
	ad = aY
	ae = aX
	goto C
f:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	q = 0
	goto b
d:
	m.StepsLeft = c - 1
	bo = Fn6727(m, l0, ai, f)
	a = m.M
	c = m.StepsLeft
	if bo != 0 {
		goto i
	}
	goto f
p:
	p = base.I32_wrap_i64(r) | 4
	goto c
D:
	aG = base.I32_wrap_i64(r)
	if aG < 0 {
		goto d
	}
	aH = 1
	p = aG<<(uint(aH)%32) | aH
	goto c
o:
	if s == -541165879296 {
		goto D
	}
	if s != -498216206336 {
		goto d
	}
	F = 0
	a6 = m.G0
	d = a6 - 16
	m.G0 = d
	bM = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	ak = d + 8
	m.StepsLeft = c - 1
	a8 = Fn6869(m, l0, 3, ak)
	a = m.M
	c = m.StepsLeft
	if a8 == F {
		k = F
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = B & -4294967296
	if V != -541165879296 {
		goto E
	}
	av = base.I32_wrap_i64(B)
	if av < 0 {
		goto k
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = av<<(uint(N)%32) | N
	k = N
a:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	m.G0 = d + 16
	if k != 0 {
		goto i
	}
	goto f
k:
	m.StepsLeft = c - 1
	bf = Fn6727(m, l0, ak, f)
	a = m.M
	c = m.StepsLeft
	k = bf
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_wrap_i64(B) | 4
	k = 1
	goto a
E:
	if V == -485331304448 {
		goto F
	}
	if V != -489626271744 {
		goto k
	}
	G = base.I32_wrap_i64(B)
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al&8 == 0 {
		goto G
	}
	i = al
	j = G
H:
	if i&512 == 0 {
		L = j
		goto l
	}
	if i&2048 != 0 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i&64 != 0 {
		goto J
	}
	g = ba
K:
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i&1024 != 0 {
		goto L
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aq = (bd + 208) & 255
	if uint32(x) < 2 {
		y = aq
		goto g
	}
	ar = aq
	J = g + 2
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	as = ar*10 + (be+208)&255
	at = J + 2
	if uint32(at) < uint32(g+x<<1) {
		ar = as
		J = at
		goto M
	}
	K = as
N:
	if K < 0 {
		L = j
		goto l
	}
	y = K
g:
	au = 1
	L = y<<(uint(au)%32) | au
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	k = 1
	goto a
G:
	m.StepsLeft = c - 1
	H = Fn6706(m, l0, G)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		k = F
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	i = a9
	j = H
	goto H
I:
	y = int32(uint32(i) >> 16)
	goto g
J:
	g = j + 8
	goto K
L:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	am = (bb - 48) & 255
	if uint32(x) < 2 {
		y = am
		goto g
	}
	an = am
	I = g + 1
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ao = an*10 + (bc-48)&255
	ap = I + 1
	if uint32(ap) < uint32(g+x) {
		an = ao
		I = ap
		goto O
	}
	K = ao
	goto N
q:
	m.StepsLeft = c - 1
	P = Fn6706(m, l0, O)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	l = P
	n = bi
	goto r
s:
	A = int32(uint32(n) >> 16)
	goto e
t:
	h = l + 8
	goto u
v:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ax = (bk - 48) & 255
	if uint32(z) < 2 {
		A = ax
		goto e
	}
	ay = ax
	Q = h + 1
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = ay*10 + (bl-48)&255
	aA = Q + 1
	if uint32(aA) < uint32(h+z) {
		ay = az
		Q = aA
		goto P
	}
	S = az
	goto x
}
func Fn2202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, c, af, f, ag, ah, ai, aj, ak, al, am, D, an, ao, ap, r int32
	var aq, ar, as, at, au, av, aw, ax, g, E, h, s, i, F, ay, t int32
	var G, u, H, I, v, J, d, j, K, L, k, az, aA, N, aB, aC int32
	var O, P, aD, aE, Q, w, aF, l, R, n, x, o, S, aG, y, T int32
	var z, U, V, A, W, e, p, X, Y, q, aH, aI, Z, aJ, aK, aa int32
	var ab, aL, aM, ac, B int32
	var aN, aO, aP, aQ, aR, aS, ad, ae int64
	C = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af == 24931 {
		goto g
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah == 25195 {
		goto b
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ai == 25451 {
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aj == 26731 {
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ak == 27499 {
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if al != 28267 {
		goto h
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am != 3 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	if an^25977|(ao^115) == 0 {
		m.StepsLeft = b
		return 8500503
	}
a:
	m.StepsLeft = b
	return 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ag - 8 {
	case 0:
	default:
		goto a
	case 11:
		goto i
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(f)))
	if aQ != 7161683750956069737 {
		goto a
	}
	m.StepsLeft = b
	return 8481493
i:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	aO = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aP = *(*int64)(unsafe.Add(a, uint32(f+11)))
	if base.B2i32(aN^7163380306121618533|(aO^7002364546223268141)|(aP^7882825887411172453) == 0) == 0 {
		goto a
	}
	m.StepsLeft = b
	return 8537609
h:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ap == 29547 {
		goto j
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if at == 29549 {
		goto k
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aw != 26482 {
		goto l
	}
m:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_wrap_i64(ad)
	if g != 0 {
		goto n
	}
	aB = 25926336
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	O = aC
	P = aB
o:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O+g))))
	if aD != 0 {
		w = 0
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P-538896)))
	Q = aE
p:
	w = Q
c:
	m.StepsLeft = b
	return w
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aq - 7 {
	case 0:
		goto q
	case 1:
	default:
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(r)))
	if aR != 8751164131487409524 {
		goto a
	}
	m.StepsLeft = b
	return 8576630
q:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r+3)))
	if ar^1835627120|(as^2037539181) != 0 {
		goto a
	}
	m.StepsLeft = b
	return 8578260
k:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au != 8 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(av)))
	if aS != 7809639168886205801 {
		goto a
	}
	m.StepsLeft = b
	return 8478183
r:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aF != 31348 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_wrap_i64(ae)
	if l != 0 {
		goto s
	}
	aJ = 25926928
	aK = *(*int32)(unsafe.Add(a, _consts[34]))
	aa = aK
	ab = aJ
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa+l))))
	if aL != 0 {
		B = 0
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab-538896)))
	ac = aM
u:
	B = ac
d:
	m.StepsLeft = b
	return B
l:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ax != 25715 {
		goto r
	}
	goto m
n:
	E = base.I32_wrap_i64(int64(uint64(ad) >> 32))
	h = C
	s = 147
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(s) >> 1)
	F = i<<2 + h
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	t = E
	G = g
	u = ay
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != I {
		goto x
	}
	v = 1
	J = G - v
	if J != 0 {
		t = t + v
		G = J
		u = u + v
		goto w
	}
	d = h
	j = i
e:
	if j != 0 {
		h = d
		s = j
		goto v
	}
	if d == 588 {
		w = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	L = 0
	k = L
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K+k))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k+E))))
	if az != aA {
		Q = L
		goto p
	}
	N = k + 1
	if g != N {
		k = N
		goto y
	}
	O = K
	P = d + 25926336
	goto o
x:
	if uint32(I) <= uint32(H) {
		d = h
		j = i
		goto e
	}
	d = F + 4
	j = s + (i ^ -1)
	goto e
s:
	R = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	n = C
	x = 50
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(x) >> 1)
	S = o<<2 + n
	aG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	y = R
	T = l
	z = aG
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if U != V {
		goto B
	}
	A = 1
	W = T - A
	if W != 0 {
		y = y + A
		T = W
		z = z + A
		goto A
	}
	e = n
	p = o
f:
	if p != 0 {
		n = e
		x = p
		goto z
	}
	if e == 200 {
		B = 0
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	Y = 0
	q = Y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(X+q))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q+R))))
	if aH != aI {
		ac = Y
		goto u
	}
	Z = q + 1
	if l != Z {
		q = Z
		goto C
	}
	aa = X
	ab = e + 25926928
	goto t
B:
	if uint32(V) <= uint32(U) {
		e = n
		p = o
		goto f
	}
	e = S + 4
	p = x + (o ^ -1)
	goto f
}
func Fn2298(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aT, b, aU, E, aV, aW, aX, X, v, aY, Y, F, aZ, a0, a1, a2 int32
	var a3, a4, a5, Z, k, a6, aa, a7, a8, a9, ba, ab, bb, bc, ac, bd int32
	var G, w, l, ad, n, x, be, H, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, e, ae, i, af, bp, bq, ag, I, J, K, ah, br, bs, bt int32
	var bu, bv, bw, bx, by, o, L, h, p, ai, q, y, bz, N, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, f, aj, j, ak, bK, bL, al, O int32
	var P, Q, am, bM, bN, bO, bP, bQ, an, r, z, bR, R, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, g, ao, A, b2, b3, ap, S, aq, ar int32
	var as, b4, b5, b6, b7, b8, at, b9, ca, cb, cc, cd, ce, cf, cg, au int32
	var av, ch, ci, aw, ax, ay, az, s, cj, d, ck, t, cl, cm, cn, aA int32
	var co, cp, B, aB, cq, cr, cs, ct, aC, aD, T, cu, aE, cv, u, cw int32
	var cx, cy, cz, cA, cB, U, cC, cD, C, cE, cF, cG, cH int32
	var cI, D, cJ, cK, aF, cL, aG, aH, V, cM, aI, W, aJ, aK, aL, aM int64
	var aN, cN, cO, aO, aP, cP, aQ, aR, aS, cQ int64
	aT = m.G0
	b = aT - 96
	m.G0 = b
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int64)(unsafe.Add(a, uint32(aU-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(cI)
	E = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aX != 0 {
		goto q
	}
	X = 8637704
r:
	D = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	v = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	F = b + 84
	if D&-4294967296 != -498216206336 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 76
	m.StepsLeft = c - 1
	aZ = Fn1120(m, l0, b+32, b+52)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if aZ == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 != 5 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) < 2 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(a5)+12)))
	if cK<<32 == -523986010112 {
		goto m
	}
	Z = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 567, Z, 1)
	a = m.M
	c = m.StepsLeft
	C = Z
i:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	m.G0 = b + 96
	m.StepsLeft = c
	return C
q:
	X = aW
	goto r
h:
	C = 0
	goto i
n:
	U = 0
	m.StepsLeft = c - 1
	cC = Fn2299(m, l0, F, U)
	a = m.M
	c = m.StepsLeft
	if cC == U {
		C = U
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	*(*int64)(unsafe.Add(a, uint32(cD-16))) = cQ | -498216206336
	C = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	av = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ci) <= 1 {
		goto u
	}
	aw = ch + 8
v:
	cN = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	ax = 32
	ay = b + ax
	az = b + 16
	s = 0
	cj = m.G0
	d = cj - ax
	m.G0 = d
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	t = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ck
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(ay)+4)))
	if cO<<32 == -523986010112 {
		goto w
	}
	m.StepsLeft = c - 1
	aA = Fn6726(m, l0, ay)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	if aA == 0 {
		u = s
		goto g
	}
x:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(co)
	aO = *(*int64)(unsafe.Add(a, uint32(az)))
	aP = aO & -4294967296
	if aP != -523986010112 {
		goto y
	}
	aC = 0
z:
	m.StepsLeft = c - 1
	aD = Fn2281(m, l0, d+28, aC)
	a = m.M
	c = m.StepsLeft
	if aD == 0 {
		u = s
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	m.StepsLeft = c - 1
	Fn1121(m, T, 3, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5546(m, T, cu)
	a = m.M
	c = m.StepsLeft
	aE = T + 32
	aQ = -541165879296
	aR = *(*int64)(unsafe.Add(a, uint32(aE)))
	if aR&-4294967296 != aQ {
		goto A
	}
	aS = aR & 4294967040
B:
	*(*int64)(unsafe.Add(a, uint32(aE))) = cP | aS | -541165879296
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aD) | -502511173632
	m.StepsLeft = c - 1
	Fn1121(m, cv, 3, d)
	a = m.M
	c = m.StepsLeft
	u = 1
g:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	m.G0 = d + 32
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if u == 0 {
		goto h
	}
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 18
	au = Y
	aN = D
	goto o
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	au = a3
	aN = cJ
	goto o
m:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	aa = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == 25457472 {
		goto C
	}
	m.StepsLeft = c - 1
	by = Fn5067(m, l0, b+16)
	a = m.M
	c = m.StepsLeft
	o = by
p:
	if o != 0 {
		goto D
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	goto h
C:
	aF = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if aF&-4294967296 != -523986010112 {
		goto E
	}
	ab = 24
	cL = *(*int64)(unsafe.Add(a, uint32(k+ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(cL)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+1856))
	ac = 32
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+ac))))
	m.StepsLeft = c - 1
	G = Fn5545(m, bc, l0, b+ac, bd)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto F
	}
G:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	o = G
	goto p
E:
	o = base.I32_wrap_i64(aF)
	goto p
F:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = -502511173632
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(G) | aG
	l = 3
	ad = w + 40
	aH = *(*int64)(unsafe.Add(a, uint32(ad)))
	if uint64(aH) < uint64(aG) {
		goto c
	}
	n = base.I32_wrap_i64(aH)
	x = n & -1048576
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if be != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if bf == 0 {
		goto c
	}
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bg)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if bh == 1 {
		goto H
	}
I:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bm, n, bo)
	a = m.M
	c = m.StepsLeft
c:
	V = *(*int64)(unsafe.Add(a, uint32(b+88)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = V
	if uint64(V) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V)&-1048576)))
	if e == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ae != w {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(l) < uint32(i) {
		goto J
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ag = bq + i
	if uint32(ag) < uint32(l) {
		goto j
	}
	I = 4
	J = ag
K:
	if uint32(l) < uint32(i) {
		goto L
	}
	K = i
M:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = K
	if uint32(I) < uint32(J) {
		goto N
	}
	ah = I
O:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ah - K
P:
	goto G
H:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk+172)))
	if bj != bl {
		goto c
	}
	goto I
Q:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto P
j:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if br != 1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if bs != 0 {
		goto a
	}
	if ae != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = w
	bu = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bu) < uint32(bv) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto a
J:
	af = 4
	if uint32(af) < uint32(i) {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+196))
	I = af
	J = bp + i
	goto K
L:
	K = l
	goto M
N:
	ah = J
	goto O
R:
	m.StepsLeft = c - 1
	bt = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		goto Q
	}
	goto S
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	p = 3
	ai = h + 40
	aI = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(aI) < 18446743571198377984 {
		goto d
	}
	q = base.I32_wrap_i64(aI)
	y = q & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if bz != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if bA == 0 {
		goto d
	}
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bB)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if bC == 1 {
		goto T
	}
U:
	bH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bH, q, bJ)
	a = m.M
	c = m.StepsLeft
d:
	W = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = W
	if uint64(W) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W)&-1048576)))
	if f == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aj != h {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(p) < uint32(j) {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+196))
	al = bL + j
	if uint32(al) < uint32(p) {
		goto k
	}
	O = 4
	P = al
W:
	if uint32(p) < uint32(j) {
		goto X
	}
	Q = j
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = Q
	if uint32(O) < uint32(P) {
		goto Z
	}
	am = O
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = am - Q
ab:
	an = h + 24
	aJ = *(*int64)(unsafe.Add(a, uint32(an)))
	if uint64(aJ) < 18446743571198377984 {
		goto e
	}
	r = base.I32_wrap_i64(aJ)
	z = r & -1048576
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if bR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if bS == 0 {
		goto e
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(bT)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bU == 1 {
		goto ac
	}
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bZ, r, b1)
	a = m.M
	c = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(an))) = base.I64_extend_i32_u(L) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(L&-1048576)))
	if g == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if ao != h {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 2 <= uint32(A) {
		goto ae
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ap = b3 + A
	if ap == 0 {
		goto l
	}
	S = ap
af:
	aq = base.B2i32(A != 0)
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aq
	ar = 2
	if uint32(S) <= uint32(ar) {
		goto ag
	}
	as = S
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = as - aq
ai:
	at = h + 32
	aK = -541165879296
	aL = *(*int64)(unsafe.Add(a, uint32(at)))
	if aL&-4294967296 != aK {
		goto aj
	}
	aM = aL & 4294967040
ak:
	*(*int64)(unsafe.Add(a, uint32(at))) = cM | aM | -541165879296
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	goto n
T:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+68))
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF+172)))
	if bE != bG {
		goto d
	}
	goto U
al:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ab
k:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bM != 1 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bN != 0 {
		goto b
	}
	if aj != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = h
	bP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bP) < uint32(bQ) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto b
V:
	ak = 4
	if uint32(ak) < uint32(j) {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+196))
	O = ak
	P = bK + j
	goto W
X:
	Q = p
	goto Y
Z:
	am = P
	goto aa
am:
	m.StepsLeft = c - 1
	bO = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		goto al
	}
	goto an
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX+172)))
	if bW != bY {
		goto e
	}
	goto ad
ao:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto ai
l:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if b4 != 1 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if b5 != 0 {
		goto f
	}
	if ao != 0 {
		goto ap
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = h
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(b7) < uint32(b8) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto f
ae:
	if A != 2 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	S = b2 + 2
	goto af
ag:
	as = ar
	goto ah
ap:
	m.StepsLeft = c - 1
	b6 = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if b6 == 0 {
		goto ao
	}
	goto aq
aj:
	aM = aK
	goto ak
u:
	aw = 8637704
	goto v
w:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[6])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cn
	goto x
ar:
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	u = s
	goto g
y:
	if aP == -489626271744 {
		goto as
	}
	m.StepsLeft = c - 1
	cp = Fn5996(m, l0, az)
	a = m.M
	c = m.StepsLeft
	B = cp
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	if B == 0 {
		goto ar
	}
	m.StepsLeft = c - 1
	cq = Fn5556(m, l0, B, d+19)
	a = m.M
	c = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cq == 0 {
		u = s
		goto g
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	aC = ct
	goto z
as:
	B = base.I32_wrap_i64(aO)
	goto at
A:
	aS = aQ
	goto B
}
func Fn2431(m *base.Module, l0 int32, l1 int32) {
	var F uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, a5, c, a6, a7, f, a8, s, G, ae, a9, t, u, ba, af, ag int32
	var H, o, bb, ah, i, ai, bc, bd, aj, ak, be, I, al, am, bf, bg int32
	var v, bh, an, ao, bi, J, bj, bk, bl, ap, K, g, j, bm, bn, bo int32
	var bp, bq, br, bs, aq, bt, w, bu, bv, bw, e, ar, bx, by, bz, bA int32
	var bB, bC, bD, L, x, bE, bF, N, p, as, bG, bH, bI, at, bJ, au int32
	var h, bK, k, y, bL, d, av, q, bM, aw, l, ax, bN, bO, ay, az int32
	var bP, O, aA, aB, bQ, bR, z, bS, aC, aD, bT, P, bU, bV, bW, Q int32
	var A, aE, bX, aF, aG, B, bY, aH, aI, aJ, aK, R, S, T, aL, U int32
	var bZ, V, C, b0, W, X, b1, aM, aN, b2, b3, aO, b4, b5, aP, b6 int32
	var b7, b8, b9, Y, ca, cb, aQ, cc, r, cd, aR, n, aS, ce, cf, aT int32
	var aU, cg, Z, aV, aW, ch, ci, D, cj, aX, aY, ck, aa, cl, cm, cn int32
	var co, aZ, a0, cp, cq, a1, cr, cs, a2, ct, cu, cv, cw, ab, cx, cy int32
	var a3, cz int32
	var cA, cB, cC, cD, cE, a4, cF, ac, cG, E, cH, cI int64
	_, _, _, _, _, _, _, _ = bl, bW, b0, ca, cc, cn, cx, cz
	ad = 0
	a5 = m.G0
	c = a5 - 96
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ad)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a6 != 0 {
		goto q
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto s
	}
	s = 0
t:
	G = f + s<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ae = G + s<<4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	if f == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(a9) {
		goto k
	}
	t = s<<2 + f + 16
	u = f + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(t) {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ba) < 2 {
		t = t + 16
		u = u + 4
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
k:
	cA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cB
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(af)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(af)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ag)
	H = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	o = c + 8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if bb != ag {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cC = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = cC + 256
	i = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	aj = 32 - bd
	ak = int32(1) << (uint(aj) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if be != 0 {
		goto w
	}
	I = 0
x:
	if uint32(ai+bc) < uint32(int32(uint32(I*3)>>2)) {
		goto c
	}
	al = 2
	if uint32(ai) < uint32(int32(uint32(I)>>(uint(al)%32))) {
		goto y
	}
	am = ak
z:
	m.StepsLeft = b - 1
	bf = Fn2367(m, i, am)
	a = m.M
	b = m.StepsLeft
	if bf != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2442(m, i)
	a = m.M
	b = m.StepsLeft
c:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if bg != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+20))
	an = bh << 2
	if 12 <= uint32(an) {
		goto A
	}
	J = 4
B:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bj == 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if int32(uint32(J)>>(uint(32-bk)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bl = Fn2367(m, v, J)
	a = m.M
	b = m.StepsLeft
d:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ap == K {
		goto l
	}
	g = ap
	j = ad
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int64)(unsafe.Add(a, uint32(g)))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bm)
	if uint64(cD) <= 18446743571198377983 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8397245
	cE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cE
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 79
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 92
	m.StepsLeft = b - 1
	Fn3522(m, c+8, c+80, c - -64)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bp == 0 {
		goto m
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if a4 == cF {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = a4
m:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+79)))
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(br)
	if bq != 1 {
		goto E
	}
F:
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	if ac&-4294967296 != -485331304448 {
		E = ac
		goto n
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if bs&1 != 0 {
		E = ac
		goto n
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aq)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bt)+2321)) = uint8(aq)
	cG = *(*int64)(unsafe.Add(a, uint32(g)))
	E = cG
n:
	if E&-4294967296 != -498216206336 {
		h = j
		goto a
	}
	w = base.I32_wrap_i64(E)
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if bv&48 != 0 {
		h = j
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bw&1 != 0 {
		h = j
		goto a
	}
	e = w
G:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bx&48 != 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 25437567 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+672))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bB == bD {
		goto J
	}
	L = 0
	x = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if x == L {
		p = L
		goto b
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if bE&1 != 0 {
		goto K
	}
	N = x
L:
	if N != 0 {
		e = N
		goto G
	}
	p = L
b:
	if p == w {
		goto M
	}
N:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2320)) = uint8(at)
	h = j
a:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = g + 16
	y = bK + 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(k) {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bL) < 2 {
		k = k + 16
		y = y + 4
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if k != K {
		g = k
		j = h
		goto C
	}
	if h == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	av = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto Q
	}
	q = c + 32
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	if bM != 1 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cH = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = cH + 256
	l = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	ay = 32 - bO
	az = int32(1) << (uint(ay) % 32)
	bP = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bP != 0 {
		goto R
	}
	O = 0
S:
	if uint32(ax+bN) < uint32(int32(uint32(O*3)>>2)) {
		goto e
	}
	aA = 2
	if uint32(ax) < uint32(int32(uint32(O)>>(uint(aA)%32))) {
		goto T
	}
	aB = az
U:
	m.StepsLeft = b - 1
	bQ = Fn2367(m, l, aB)
	a = m.M
	b = m.StepsLeft
	if bQ != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2442(m, l)
	a = m.M
	b = m.StepsLeft
e:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+21)))
	if bR != 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aC = bS << 2
	if 12 <= uint32(aC) {
		goto V
	}
	P = 4
W:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bU == 0 {
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if int32(uint32(P)>>(uint(32-bV)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bW = Fn2367(m, z, P)
	a = m.M
	b = m.StepsLeft
f:
	Q = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	aE = A & 128
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	aF = A & 15
	if aF == Q {
		S = Q
		T = Q
		goto g
	}
	aG = m.G1
	B = aG + 52
	bY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if bY != aH&1073741823 {
		W = 63
		goto h
	}
	if A&3 != 1 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if aI == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = aI - 1
	X = 0
X:
	if X == 0 {
		goto p
	}
	b1 = m.G1
	aM = 40
	*(*int32)(unsafe.Add(a, uint32(b1+aM))) = X
	aN = 8530192
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+aM)))
	m.StepsLeft = b - 1
	aO = Fn927(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b4 < 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b5 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aP = b5
Z:
	b6 = *(*int32)(unsafe.Add(a, _consts[21]))
	b7 = *(*int32)(unsafe.Add(a, _consts[22]))
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if b8 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	b9 = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	ca = Fn985(m, aN, b9, 1, Y)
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
aa:
	m.StepsLeft = b - 1
	cb = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = 25925896
	m.StepsLeft = b - 1
	cc = Fn985(m, aO, cb, 1, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = b7
	*(*int32)(unsafe.Add(a, _consts[21])) = b6
	if base.B2i32(aP == 0) == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a7)
	goto r
s:
	s = int32(1) << (uint(32-a8) % 32)
	goto t
w:
	I = ak
	goto x
y:
	am = al << (uint(aj) % 32)
	goto z
A:
	ao = 1
	bi = base.I32_div_u_s(an|2, int32(3))
	J = ao << (uint(0-base.I32_clz(bi-ao)) % 32)
	goto B
Q:
	co = m.G1
	aZ = 40
	*(*int32)(unsafe.Add(a, uint32(co+aZ))) = av
	a0 = 8530256
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aZ)))
	m.StepsLeft = b - 1
	a1 = Fn927(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, _consts[20]))
	if cr < 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	cs = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a2 = cs
ae:
	ct = *(*int32)(unsafe.Add(a, _consts[21]))
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if cv == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cw = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	cx = Fn985(m, a0, cw, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ab)
	a = m.M
	b = m.StepsLeft
af:
	m.StepsLeft = b - 1
	cy = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	cz = Fn985(m, a1, cy, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = cu
	*(*int32)(unsafe.Add(a, _consts[21])) = ct
	if base.B2i32(a2 == 0) == 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = c + 96
	m.StepsLeft = b
	return
l:
	r = c + 32
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if cd != 1 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cI = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = cI + 256
	n = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	aT = 32 - cf
	aU = int32(1) << (uint(aT) % 32)
	cg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cg != 0 {
		goto ai
	}
	Z = 0
aj:
	if uint32(aS+ce) < uint32(int32(uint32(Z*3)>>2)) {
		goto i
	}
	aV = 2
	if uint32(aS) < uint32(int32(uint32(Z)>>(uint(aV)%32))) {
		goto ak
	}
	aW = aU
al:
	m.StepsLeft = b - 1
	ch = Fn2367(m, n, aW)
	a = m.M
	b = m.StepsLeft
	if ch != 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2442(m, n)
	a = m.M
	b = m.StepsLeft
i:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	if ci != 1 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aX = cj << 2
	if 12 <= uint32(aX) {
		goto am
	}
	aa = 4
an:
	cl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cl == 0 {
		goto j
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if int32(uint32(aa)>>(uint(32-cm)%32)) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	cn = Fn2367(m, D, aa)
	a = m.M
	b = m.StepsLeft
j:
	goto p
E:
	m.StepsLeft = b - 1
	Fn2366(m, H, c+32)
	a = m.M
	b = m.StepsLeft
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(au)
	h = au
	goto a
D:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bn)
	goto F
H:
	p = e
	goto b
I:
	p = e
	goto b
J:
	p = e
	goto b
K:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	N = bF & -8
	goto L
M:
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(as)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+148))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		h = j
		goto a
	}
	goto N
R:
	O = az
	goto S
T:
	aB = aA << (uint(ay) % 32)
	goto U
V:
	aD = 1
	bT = base.I32_div_u_s(aC|2, int32(3))
	P = aD << (uint(0-base.I32_clz(bT-aD)) % 32)
	goto W
h:
	X = W
	goto X
g:
	aL = d + 5332
ao:
	F++
	if F&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	bZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aL))), base.Ui32(U), base.Ui32(S)))
	if U != bZ {
		goto ao
	}
	V = 0
	if base.B2i32(aF == V)|base.B2i32(aE == V) == V {
		goto ap
	}
aq:
	C = 0
	if base.B2i32(bX == C)&base.B2i32(C <= U) != 0 {
		W = C
		goto h
	}
	b0 = base.AtomicNotify(m, aL, int32(0), int32(1))
	W = C
	goto h
o:
	if aE != 0 {
		goto ar
	}
as:
	aJ = aH << 1 & (A << 29) >> 31 & 2147483647
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	if R == aG+124 {
		S = aJ
		T = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(R-4))) = aK
	S = aJ
	T = B
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = d + 5344
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = 0
	goto aq
Y:
	aP = 0
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ac
ai:
	Z = aU
	goto aj
ak:
	aW = aV << (uint(aT) % 32)
	goto al
am:
	aY = 1
	ck = base.I32_div_u_s(aX|2, int32(3))
	aa = aY << (uint(0-base.I32_clz(ck-aY)) % 32)
	goto an
ad:
	a2 = 0
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ah
}
func Fn2560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, q, c, g, u, l, v, w, x, y, z, A, B, C, D int32
	var E, d, h, F, n, G, H, I, J, K, L, N, O, P, Q, R int32
	var r, s, e, i, S, o, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var f, j, ad, p, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t&1 != 0 {
		goto f
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if e == r {
		goto b
	}
	i = e & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if T == 0 {
		goto b
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(U)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if V == 1 {
		goto g
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aa, e, ac)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto a
	}
	j = f & -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if ae == 0 {
		goto a
	}
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(af)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ag == 1 {
		goto i
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, al, f, an)
	a = m.M
	b = m.StepsLeft
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao - 1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if c == 0 {
		goto c
	}
	g = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+32))
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if v == 0 {
		goto c
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(w)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if x == 1 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, C, c, E)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto d
	}
	h = d & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if G == 0 {
		goto d
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(H)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if I == 1 {
		goto l
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, O, d, Q)
	a = m.M
	b = m.StepsLeft
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R + 1
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+68))
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if z != B {
		goto c
	}
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if K != N {
		goto d
	}
	goto m
g:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if X != Z {
		goto b
	}
	goto h
i:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if ai != ak {
		goto a
	}
	goto e
	goto e
}
func Fn2775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aD, d, i, x, aE, aF, q, T, y, aG, aH, z, A, U, aI int32
	var B, V, aJ, aK, aL, aM, aN, e, aO, j, k, r, aP, C, aQ, D int32
	var E, W, X, Y, Z, aR, aS, aa, aT, F, G, ab, H, s, t, h int32
	var u, aU, aV, ac, ad, aW, aX, ae, af, aY, ag, aZ, I, a0, a1, a2 int32
	var ah, J, ai, aj, ak, a3, a4, al, a5, a6, a7, am, a8, an, ao, a9 int32
	var l, n, K, ba, bb, bc, L, N, o, ap, bd, f, be, bf, O, P int32
	var aq, ar, p, as, bg, v, at, Q, au, av, bh, bi, bj, R, aw, bk int32
	var bl, ax, ay, az, aA, aB, g, c, S, bm int32
	var aC int64
	w = 0
	aD = m.G0
	d = aD - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if x == w {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+104))
	*(*int32)(unsafe.Add(a, uint32(x)+104)) = aF + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(q)+92))
	y = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if y == 0 {
		z = q
		A = T
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)+104))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if uint32(aH) <= uint32(aG) {
		U = q
		goto l
	}
	z = q
	A = T
f:
	if uint32(A) < uint32(d) {
		goto m
	}
	U = z
l:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+72)) = uint8(aI)
	c = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if S != 0 {
		goto n
	}
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if V != 0 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	aK = aJ & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+764)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aL != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if aN&4 != 0 {
		goto d
	}
	e = l0 + 940
	aO = m.G0
	j = aO - 16
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+100))
	r = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(r) <= uint32(k) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aP != 35 {
		goto b
	}
	C = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = C
	if uint32(C) < uint32(r) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = k
b:
	m.G0 = j + 16
d:
	ab = 0
	H = l0 + 936
	s = ab
	t = base.B2i32(V == ab)
	h = w
	u = w
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aV != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aW = Fn3341(m, H, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto s
	}
	I = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if a0&1 == I {
		c = I
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	a2 = a1 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(a2)
	c = I
	goto a
k:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+92))
	z = i
	A = aE
	goto f
t:
	D = k + 2
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = D
	if uint32(r) <= uint32(D) {
		goto b
	}
	E = D
	W = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch X - 10 {
	case 0, 3:
		goto b
	default:
	}
	if 0 <= base.I32_extend8_s(X) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3287(m, j+8, l0+1028)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if Z == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aR&-2 == 8232 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aa = aS + Z
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aa
	aT = *(*int32)(unsafe.Add(a, uint32(e)+96))
	F = aa
	G = aT
w:
	if uint32(F) < uint32(G) {
		E = F
		W = G
		goto u
	}
	goto b
p:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aQ == 33 {
		goto t
	}
	goto q
v:
	Y = E + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = Y
	F = Y
	G = W
	goto w
g:
	aj = ah & 255
	if base.B2i32(aj == 0)|base.B2i32(aj == 14) != 0 {
		goto x
	}
	if h != 0 {
		goto y
	}
	l = u
z:
	m.StepsLeft = b - 1
	n = Fn2776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto A
	}
	L = 1
	if s&L != 0 {
		O = L
		P = h
		goto h
	}
	if h != 0 {
		goto B
	}
	O = 0
	P = base.B2i32(n == 4)
h:
	aq = 0
	if (t^-1|base.B2i32(n != 3))&1 != 0 {
		g = aq
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	if ar == 0 {
		g = aq
		goto c
	}
	p = 1
	if ar != 536871402 {
		g = p
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+924))
	as = base.I32_wrap_i64(aC)
	if as+12 != base.I32_wrap_i64(int64(uint64(aC)>>32)) {
		g = p
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	at = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if at&4 == 0 {
		goto i
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v)+88)))
	if at&4194304|Q&24 == 0 {
		goto i
	}
	if Q&8 != 0 {
		goto C
	}
	au = 8408434
D:
	if Q&16 != 0 {
		goto E
	}
	av = au
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	m.StepsLeft = b - 1
	Fn2623(m, l0, as, 287, d)
	a = m.M
	b = m.StepsLeft
j:
	c = 0
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+624+(ac+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ad)
	ah = ad
	J = 0
	ai = ac
	goto g
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ae = 1
	af = aX + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = af
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = (aY - ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ag
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	ah = aZ
	J = base.B2i32(af == 0)
	ai = ag
	goto g
c:
	s = O
	t = g
	h = P
	u = l
	goto e
i:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(v)+33)))
	bi = bh | 128
	*(*uint16)(unsafe.Add(a, uint32(v)+33)) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aw&256 != 0 {
		g = p
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(R)+33)))
	if bk&64 != 0 {
		g = p
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	ax = 3
	ay = int32(uint32(bl)>>(uint(ax)%32)) & ax
	if ay != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw | 256
	g = p
	goto c
x:
	ak = 1
	if J == 0 {
		c = ak
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn3341(m, H, d+14, 1)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a4 + al
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (a5 - al) & 3
	c = ak
	goto a
y:
	if J != 0 {
		goto H
	}
	ao = ai
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+628+(ao<<5+32)&96)))
	l = a9
	goto z
H:
	m.StepsLeft = b - 1
	a6 = Fn3341(m, H, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a7 + am
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (a8 - am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = an
	goto I
A:
	K = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if ba&1 == K {
		c = K
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bc = bb | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(bc)
	c = K
	goto a
B:
	N = 1
	o = 0
	switch n - 10 {
	case 0, 2:
		s = o
		t = o
		h = N
		u = l
		goto e
	default:
	}
	if uint32(n-5) < 4 {
		s = o
		t = o
		h = N
		u = l
		goto e
	}
	ap = 0
	bd = m.G0
	f = bd - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ap)
	m.StepsLeft = b - 1
	be = Fn2743(m, l0, f+4, 285, f+12)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if 3 <= uint32(bf) {
		goto J
	}
	m.G0 = f + 16
	if be == 0 {
		c = o
		goto a
	}
	O = L
	P = N
	goto h
J:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
C:
	au = 8421925
	goto D
E:
	av = 8493252
	goto F
G:
	switch ay - 2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	az = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 208, az, 1)
	a = m.M
	b = m.StepsLeft
	c = az
	goto a
L:
	aB = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 210, aB, 1)
	a = m.M
	b = m.StepsLeft
	c = aB
	goto a
K:
	aA = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 209, aA, 1)
	a = m.M
	b = m.StepsLeft
	c = aA
	goto a
n:
	bm = *(*int32)(unsafe.Add(a, uint32(S)+104))
	*(*int32)(unsafe.Add(a, uint32(S)+104)) = bm - 1
	goto o
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, k, r, aI, aJ, q, H, s, aK, aL, t, u, I, aM, l int32
	var n, aN, J, K, L, aO, N, O, P, aP, aQ, Q, d, R, S, aR int32
	var T, U, V, aS, aT, W, e, aU, f, aV, aW, X, v, aX, g, Y int32
	var aY, aZ, a0, w, Z, x, y, aa, a1, ab, o, a2, h, a3, a4, ac int32
	var z, a5, i, ad, a6, a7, a8, A, ae, B, C, af, a9, ag, p, ah int32
	var ai, ba, aj, ak, bb, al, bc, bd, am, be, bf, an, bg, bh, D, bi int32
	var bj, ao, ap, bk, aq, ar, bl, as, bm, bn, at, bo, au, av, bp, aw int32
	var ax, E, bq, ay, br, bs, F, az, bt, aA, aB, bu, bv, aC, j, G int32
	var bw int32
	var bx, aD, aE, aF, aG int64
	aH = m.G0
	c = aH - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if r == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+104))
	*(*int32)(unsafe.Add(a, uint32(r)+104)) = aJ + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(q)+92))
	s = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if s == 0 {
		t = H
		u = q
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if uint32(aL) <= uint32(aK) {
		I = q
		goto m
	}
	t = H
	u = q
h:
	if uint32(t) < uint32(c) {
		goto n
	}
	I = u
m:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+72)) = uint8(aM)
	j = 0
a:
	G = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if G != 0 {
		goto o
	}
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
n:
	l = l0 + 624
	n = l0 + 936
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bx = *(*int64)(unsafe.Add(a, uint32(l0+aN<<5+628)))
	J = 268435453
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if K != 0 {
		goto r
	}
	P = 0
	m.StepsLeft = b - 1
	aP = Fn3341(m, n, c+12, P)
	a = m.M
	b = m.StepsLeft
	if aP == P {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	Q = aQ
s:
	d = Q & 255
	switch d - 3 {
	case 0:
		goto e
	default:
	case 6:
		goto t
	case 9:
		goto u
	}
	a2 = m.G0
	h = a2 - 32
	m.G0 = h
	switch d - 11 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	ac = 28
	z = 255
	if base.B2i32(uint32((d-ac)&z) < uint32(ac))|base.B2i32(uint32((d-73)&z) < 6)|(base.B2i32(d == 17)|base.B2i32(uint32((d-56)&z) < 16)) != 0 {
		goto f
	}
	switch d - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((d-25)&255) < 3 {
		goto f
	}
	m.StepsLeft = b - 1
	a5 = Fn3366(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a5
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, h+16)
	a = m.M
	b = m.StepsLeft
	p = 0
c:
	m.G0 = h + 32
	if p == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ah != 0 {
		goto x
	}
	ak = c + 13
	m.StepsLeft = b - 1
	bb = Fn3341(m, n, ak, 1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto b
	}
	al = ak
y:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bc != 110 {
		goto z
	}
	if l1 == 1 {
		goto A
	}
B:
	D = 0
	m.StepsLeft = b - 1
	bi = Fn2781(m, l0, D, l2, 1, D)
	a = m.M
	b = m.StepsLeft
	if bi == D {
		goto b
	}
e:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bj == 3 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ao != 0 {
		goto C
	}
	ar = c + 14
	m.StepsLeft = b - 1
	bl = Fn3341(m, n, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto D
	}
	as = ar
E:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bm == 3 {
		goto F
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	au = 1
	av = bo + au
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = av
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bp - au) & 3
	F = av
G:
	if F != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bu = Fn3341(m, n, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto I
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aC = bv
J:
	if aC&255 == 12 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 180, 182, base.I32_wrap_i64(bx), 1028)
	a = m.M
	b = m.StepsLeft
I:
	j = 0
	goto a
l:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+92))
	t = aI
	u = k
	goto h
b:
	j = 0
	goto a
D:
	j = 0
	goto a
u:
	E = l0 + 756
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + ay
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - ay) & 3
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bs
	goto G
L:
	ax = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, ax, 1)
	a = m.M
	b = m.StepsLeft
	j = ax
	goto a
r:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K - L
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N = (aO + L) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+N<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(O)
	Q = O
	goto s
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if R != 0 {
		goto M
	}
	V = 0
	m.StepsLeft = b - 1
	aS = Fn3341(m, n, c+11, V)
	a = m.M
	b = m.StepsLeft
	if aS == V {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	W = aT
N:
	e = W & 255
	aU = m.G0
	f = aU - 32
	m.G0 = f
	switch e - 11 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	X = 28
	v = 255
	if base.B2i32(uint32((e-X)&v) < uint32(X))|base.B2i32(uint32((e-73)&v) < 6)|(base.B2i32(e == 17)|base.B2i32(uint32((e-56)&v) < 16)) != 0 {
		goto g
	}
	switch e - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto g
	default:
	}
	if uint32((e-25)&255) < 3 {
		goto g
	}
	m.StepsLeft = b - 1
	aX = Fn3366(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, f+16)
	a = m.M
	b = m.StepsLeft
	o = 0
d:
	m.G0 = f + 32
	if o != 0 {
		goto e
	}
	goto b
M:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = R - S
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = (aR + S) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l+T<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	W = U
	goto N
P:
	m.StepsLeft = b - 1
	aW = Fn2816(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = aW
	goto d
O:
	m.StepsLeft = b - 1
	aV = Fn2815(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = aV
	goto d
g:
	m.StepsLeft = b - 1
	g = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		o = g
		goto d
	}
	if g == 536870925 {
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = a0 << 5
	aD = *(*int64)(unsafe.Add(a, uint32(l0+w+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = g
	if g == 536870934 {
		goto R
	}
S:
	if g == 536871040 {
		goto T
	}
	Z = 15
U:
	x = w
	y = Z
j:
	aE = *(*int64)(unsafe.Add(a, uint32(l0+x+628)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
	aa = 0
	m.StepsLeft = b - 1
	a1 = Fn2806(m, l0, g, l1, f+8, aa)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto V
	}
	ab = aa
W:
	o = ab
	goto d
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+168))
	*(*int32)(unsafe.Add(a, uint32(Y)+168)) = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = aZ << 5
	y = 16
	goto j
R:
	if base.I32_wrap_i64(int64(uint64(aD)>>32)) == base.I32_wrap_i64(aD)+5 {
		x = w
		y = 19
		goto j
	}
	goto S
T:
	Z = 18
	goto U
V:
	ab = y
	goto W
w:
	m.StepsLeft = b - 1
	a4 = Fn2816(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = a4
	goto c
v:
	m.StepsLeft = b - 1
	a3 = Fn2815(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = a3
	goto c
f:
	m.StepsLeft = b - 1
	i = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		p = i
		goto c
	}
	if i == 536870925 {
		goto X
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = a8 << 5
	aF = *(*int64)(unsafe.Add(a, uint32(l0+A+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = i
	if i == 536870934 {
		goto Y
	}
Z:
	if i == 536871040 {
		goto aa
	}
	ae = 15
ab:
	B = A
	C = ae
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l0+B+628)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aG
	af = 0
	m.StepsLeft = b - 1
	a9 = Fn2806(m, l0, i, l1, h+8, af)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto ac
	}
	ag = af
ad:
	p = ag
	goto c
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+168))
	*(*int32)(unsafe.Add(a, uint32(ad)+168)) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = a7 << 5
	C = 16
	goto k
Y:
	if base.I32_wrap_i64(int64(uint64(aF)>>32)) == base.I32_wrap_i64(aF)+5 {
		B = A
		C = 19
		goto k
	}
	goto Z
aa:
	ae = 18
	goto ab
ac:
	ag = C
	goto ad
x:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ah - ai
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aj = (ba + ai) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aj
	al = l + aj<<5
	goto y
z:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bd + am
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (be - am) & 3
	goto e
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(an)+88)))
	bh = bg | 8
	*(*uint16)(unsafe.Add(a, uint32(an)+88)) = uint16(bh)
	goto B
i:
	aw = J - 1
	if aw != 0 {
		J = aw
		goto q
	}
	goto L
C:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao - ap
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = (bk + ap) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	as = l + aq<<5
	goto E
F:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bn != 9 {
		goto i
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, at, 1)
	a = m.M
	b = m.StepsLeft
	j = at
	goto a
K:
	j = 30
	goto a
H:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = F - az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = (bt + az) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l+aA<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aB)
	aC = aB
	goto J
o:
	bw = *(*int32)(unsafe.Add(a, uint32(G)+104))
	*(*int32)(unsafe.Add(a, uint32(G)+104)) = bw - 1
	goto p
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, c, n, y, a8, a9, u, S, z, ba, bb, A, B, T, bc, o int32
	var p, bd, U, V, W, be, X, Y, Z, bf, bg, aa, e, ab, ac, bh int32
	var ad, ae, af, bi, bj, ag, f, bk, g, bl, bm, ah, C, bn, h, ai int32
	var bo, bp, bq, D, aj, E, F, ak, br, al, q, bs, i, bt, bu, am int32
	var G, bv, j, an, bw, bx, by, H, ao, I, J, ap, bz, aq, r, ar int32
	var as, bA, at, au, bB, av, bC, bD, aw, bE, bF, ax, bG, bH, K, bI int32
	var bJ, ay, az, bK, aA, aB, bL, aC, bM, bN, aD, bO, aE, aF, bP, aG int32
	var aH, L, bQ, aI, bR, bS, N, aJ, bT, aK, aL, bU, bV, aM, aN, s int32
	var k, d, bW, bX, aO, t, aP, bY, aQ, bZ, b0, O, aR, aS, aT, aU int32
	var aV, b1, b2, aW, aX, v, aY, aZ, a0, b3, b4, b5, P, a1, w, x int32
	var b6, b7, a2, b8, Q, l, R, b9 int32
	var ca, a3, a4, a5, a6 int64
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if y == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+104))
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = a9 + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(u)+92))
	z = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if z == 0 {
		A = S
		B = u
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if uint32(bb) <= uint32(ba) {
		T = u
		goto o
	}
	A = S
	B = u
h:
	if uint32(A) < uint32(c) {
		goto p
	}
	T = B
o:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+72)) = uint8(bc)
	l = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if R != 0 {
		goto q
	}
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return l
p:
	o = l0 + 624
	p = l0 + 936
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ca = *(*int64)(unsafe.Add(a, uint32(l0+bd<<5+628)))
	U = 268435453
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if V != 0 {
		goto t
	}
	Z = 0
	m.StepsLeft = b - 1
	bf = Fn3359(m, p, c+12, Z)
	a = m.M
	b = m.StepsLeft
	if bf == Z {
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aa = bg
u:
	e = aa & 255
	switch e - 3 {
	case 0:
		goto e
	default:
	case 6:
		goto v
	case 9:
		goto w
	}
	bs = m.G0
	i = bs - 32
	m.G0 = i
	switch e - 11 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	am = 28
	G = 255
	if base.B2i32(uint32((e-am)&G) < uint32(am))|base.B2i32(uint32((e-73)&G) < 6)|(base.B2i32(e == 17)|base.B2i32(uint32((e-56)&G) < 16)) != 0 {
		goto f
	}
	switch e - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((e-25)&255) < 3 {
		goto f
	}
	m.StepsLeft = b - 1
	bv = Fn3366(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bv
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, i+16)
	a = m.M
	b = m.StepsLeft
	r = 0
c:
	m.G0 = i + 32
	if r == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ar != 0 {
		goto z
	}
	au = c + 13
	m.StepsLeft = b - 1
	bB = Fn3359(m, p, au, 1)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto b
	}
	av = au
A:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bC != 110 {
		goto B
	}
	if l1 == 1 {
		goto C
	}
D:
	K = 0
	m.StepsLeft = b - 1
	bI = Fn2907(m, l0, K, l2, 1, K)
	a = m.M
	b = m.StepsLeft
	if bI == K {
		goto b
	}
e:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bJ == 3 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ay != 0 {
		goto E
	}
	aB = c + 14
	m.StepsLeft = b - 1
	bL = Fn3359(m, p, aB, 1)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto F
	}
	aC = aB
G:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bM == 3 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aE = 1
	aF = bO + aE
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bP - aE) & 3
	N = aF
I:
	if N != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bU = Fn3359(m, p, c+15, 2)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto K
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aM = bV
L:
	if aM&255 == 12 {
		goto M
	}
	aN = base.I32_wrap_i64(ca)
	s = m.G0
	k = s + -64
	m.G0 = k
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aO = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	m.StepsLeft = b - 1
	t = Fn3273(m, l0+88, aN)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(aP) <= uint32(t) {
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aQ = bY + t
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	O = aN - b0
	if t != 0 {
		goto P
	}
	aU = 1073741823
	if uint32(O-aU) < 3221225472 {
		v = aU
		goto j
	}
	aV = 1073741823
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	aW = b2 + O
	if uint32(aV) <= uint32(aW) {
		goto Q
	}
	aX = aW
R:
	v = aX
j:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	aY = s + -11
	aZ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, aY, aZ, s+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aQ
	a0 = s + -22
	m.StepsLeft = b - 1
	Fn2728(m, a0, aZ, s+-48)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	m.StepsLeft = b - 1
	b5 = Fn1116(m, d, b4, b3, aQ, v, 182, k)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto S
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 != 0 {
		goto T
	}
	Q = P
U:
	if Q != aO {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = k - -64
K:
	l = 0
	goto a
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	A = a8
	B = n
	goto h
b:
	l = 0
	goto a
F:
	l = 0
	goto a
w:
	L = l0 + 756
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ + aI
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bR - aI) & 3
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bS
	goto I
X:
	aH = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, aH, 1)
	a = m.M
	b = m.StepsLeft
	l = aH
	goto a
t:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = V - W
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	X = (be + W) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+X<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Y)
	aa = Y
	goto u
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ab != 0 {
		goto Y
	}
	af = 0
	m.StepsLeft = b - 1
	bi = Fn3359(m, p, c+11, af)
	a = m.M
	b = m.StepsLeft
	if bi == af {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ag = bj
Z:
	f = ag & 255
	bk = m.G0
	g = bk - 32
	m.G0 = g
	switch f - 11 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	ah = 28
	C = 255
	if base.B2i32(uint32((f-ah)&C) < uint32(ah))|base.B2i32(uint32((f-73)&C) < 6)|(base.B2i32(f == 17)|base.B2i32(uint32((f-56)&C) < 16)) != 0 {
		goto g
	}
	switch f - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto g
	default:
	}
	if uint32((f-25)&255) < 3 {
		goto g
	}
	m.StepsLeft = b - 1
	bn = Fn3366(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bn
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, g+16)
	a = m.M
	b = m.StepsLeft
	q = 0
d:
	m.G0 = g + 32
	if q != 0 {
		goto e
	}
	goto b
Y:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ab - ac
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = (bh + ac) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+ad<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ae)
	ag = ae
	goto Z
ab:
	m.StepsLeft = b - 1
	bm = Fn2939(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = bm
	goto d
aa:
	m.StepsLeft = b - 1
	bl = Fn2938(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = bl
	goto d
g:
	m.StepsLeft = b - 1
	h = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		q = h
		goto d
	}
	if h == 536870925 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = bq << 5
	a3 = *(*int64)(unsafe.Add(a, uint32(l0+D+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = h
	if h == 536870934 {
		goto ad
	}
ae:
	if h == 536871040 {
		goto af
	}
	aj = 15
ag:
	E = D
	F = aj
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(l0+E+628)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a4
	ak = 0
	m.StepsLeft = b - 1
	br = Fn2867(m, l0, h, l1, g+8, ak)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto ah
	}
	al = ak
ai:
	q = al
	goto d
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(ai)+168))
	*(*int32)(unsafe.Add(a, uint32(ai)+168)) = bo + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = bp << 5
	F = 16
	goto l
ad:
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) == base.I32_wrap_i64(a3)+5 {
		E = D
		F = 19
		goto l
	}
	goto ae
af:
	aj = 18
	goto ag
ah:
	al = F
	goto ai
y:
	m.StepsLeft = b - 1
	bu = Fn2939(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = bu
	goto c
x:
	m.StepsLeft = b - 1
	bt = Fn2938(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = bt
	goto c
f:
	m.StepsLeft = b - 1
	j = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		r = j
		goto c
	}
	if j == 536870925 {
		goto aj
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	H = by << 5
	a5 = *(*int64)(unsafe.Add(a, uint32(l0+H+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = j
	if j == 536870934 {
		goto ak
	}
al:
	if j == 536871040 {
		goto am
	}
	ao = 15
an:
	I = H
	J = ao
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(l0+I+628)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a6
	ap = 0
	m.StepsLeft = b - 1
	bz = Fn2867(m, l0, j, l1, i+8, ap)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto ao
	}
	aq = ap
ap:
	r = aq
	goto c
aj:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(an)+168))
	*(*int32)(unsafe.Add(a, uint32(an)+168)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	I = bx << 5
	J = 16
	goto m
ak:
	if base.I32_wrap_i64(int64(uint64(a5)>>32)) == base.I32_wrap_i64(a5)+5 {
		I = H
		J = 19
		goto m
	}
	goto al
am:
	ao = 18
	goto an
ao:
	aq = J
	goto ap
z:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ar - as
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	at = (bA + as) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = at
	av = o + at<<5
	goto A
B:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bD + aw
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bE - aw) & 3
	goto e
C:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+88)))
	bH = bG | 8
	*(*uint16)(unsafe.Add(a, uint32(ax)+88)) = uint16(bH)
	goto D
i:
	aG = U - 1
	if aG != 0 {
		U = aG
		goto s
	}
	goto X
E:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay - az
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = (bK + az) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aA
	aC = o + aA<<5
	goto G
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bN != 9 {
		goto i
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, aD, 1)
	a = m.M
	b = m.StepsLeft
	l = aD
	goto a
M:
	l = 30
	goto a
J:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = N - aJ
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aK = (bT + aJ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o+aK<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aL)
	aM = aL
	goto L
O:
	m.StepsLeft = b - 1
	Fn10874(m, t, aP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW)+73)) = uint8(bX)
	goto k
P:
	aR = 1073741823
	aS = O + 1
	if uint32(aR) <= uint32(aS) {
		goto aq
	}
	aT = aS
ar:
	v = aT
	goto j
aq:
	aT = aR
	goto ar
Q:
	aX = aV
	goto R
S:
	m.StepsLeft = b - 1
	Fn2729(m, l0, d, 180)
	a = m.M
	b = m.StepsLeft
	goto k
T:
	w = P
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if x != 0 {
		goto at
	}
au:
	a2 = w + 4
	if uint32(a2) < uint32(P+a1<<2) {
		w = a2
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = b8
	goto U
at:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if b6&1 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	goto aw
V:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto W
q:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+104))
	*(*int32)(unsafe.Add(a, uint32(R)+104)) = b9 - 1
	goto r
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, H, I, f, t, j, J, K, u, v, d, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, k, ac, w int32
	var ad, l, ae, af, ag, x, ah, ai, aj, ak, y, al, am, an, ao, ap int32
	var aq, z, g, ar, as, at, A, n, au, av, B, o, C, aw, D, ax int32
	var E, F, p, q, ay, G, az, aA, aB, aC, r, aD, c, s, aE int32
	h = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if i == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+104))
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = I + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+92))
	j = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if j == 0 {
		u = t
		v = f
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+104))
	K = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if uint32(K) <= uint32(J) {
		r = f
		goto f
	}
	if uint32(t) < uint32(h) {
		goto g
	}
	r = f
f:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+72)) = uint8(aD)
	c = 0
a:
	s = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if s != 0 {
		goto k
	}
l:
	m.G0 = h
	m.StepsLeft = b
	return c
g:
	d = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch L - 1000 {
	case 0, 164:
		goto n
	case 1:
		goto o
	case 2, 62, 71:
		goto p
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 63, 64, 65, 66, 67, 68, 70, 73, 93, 94, 95, 96, 97, 98, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163:
		goto q
	case 25:
		goto r
	case 26:
		goto s
	case 47:
		goto t
	case 48:
		goto u
	case 49:
		goto v
	case 50:
		goto w
	case 51:
		goto x
	case 52, 61:
		goto y
	case 53:
		goto z
	case 54:
		goto A
	case 55, 56, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 113, 114:
		goto B
	case 57:
		goto d
	case 58, 59, 60, 78:
		goto C
	case 69:
		goto D
	case 72:
		goto E
	case 74, 75, 76:
		goto F
	case 77:
		goto G
	case 99:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604618
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(h) <= uint32(u) {
		r = v
		goto f
	}
	goto g
j:
	H = *(*int32)(unsafe.Add(a, uint32(e)+92))
	u = H
	v = e
	goto e
c:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aC = Fn3120(m, l0, aB, l2)
	a = m.M
	b = m.StepsLeft
	c = aC
	goto a
b:
	c = 1
	goto a
h:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aA)
	goto b
C:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602240
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602118
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F == 0 {
		goto h
	}
	p = F
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q = Fn3120(m, l0, p, l2)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		c = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ay != 0 {
		c = q
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if G != 0 {
		p = G
		goto I
	}
	goto h
G:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	switch au - 1047 {
	case 0, 7:
		goto J
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if B == 0 {
		goto K
	}
	o = B
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	C = Fn3120(m, l0, o, l2)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aw != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if D != 0 {
		o = D
		goto L
	}
K:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ax)
	E = 1
M:
	c = E
	goto a
d:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	c = A
	goto a
A:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ar == 1095 {
		goto N
	}
	if g == 0 {
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if at != 1057 {
		goto c
	}
	goto d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aq = Fn3120(m, l0, ap, l2)
	a = m.M
	b = m.StepsLeft
	c = aq
	goto a
w:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	ao = Fn3120(m, l0, an, l2)
	a = m.M
	b = m.StepsLeft
	c = ao
	goto a
D:
	l = 0
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	af = Fn3120(m, l0, ae, l2)
	a = m.M
	b = m.StepsLeft
	if af == l {
		c = l
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ag != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		goto O
	}
P:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		goto Q
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(am)
	goto b
R:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ad)
	goto b
v:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	k = Fn3120(m, l0, ab, l2)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		c = k
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ac != 0 {
		c = k
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		d = w
		goto m
	}
	goto R
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aa = Fn3120(m, l0, Z, l2)
	a = m.M
	b = m.StepsLeft
	c = aa
	goto a
y:
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	Y = Fn3120(m, l0, X, l2)
	a = m.M
	b = m.StepsLeft
	c = Y
	goto a
z:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	W = Fn3120(m, l0, V, l2)
	a = m.M
	b = m.StepsLeft
	c = W
	goto a
B:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	goto b
F:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(T)
	goto b
p:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(S)
	goto b
E:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(R)
	goto b
o:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Q)
	goto b
u:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(P)
	goto b
t:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	goto b
H:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(N)
	goto b
O:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn3120(m, l0, ai, l2)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		c = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ak != 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	al = Fn3120(m, l0, y, l2)
	a = m.M
	b = m.StepsLeft
	c = al
	goto a
N:
	if g == 0 {
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if as == 1057 {
		goto d
	}
	goto c
J:
	m.StepsLeft = b - 1
	av = Fn3120(m, l0, n, l2)
	a = m.M
	b = m.StepsLeft
	c = av
	goto a
S:
	E = C
	goto M
i:
	goto S
k:
	aE = *(*int32)(unsafe.Add(a, uint32(s)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = aE - 1
	goto l
}
func Fn3151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, i, at, E, au, av, F, aw, l, n, G, q, ax, r, ay, H int32
	var az, aA, aB, aC, aD, aE, aF, o, s, j, I, J, f, g, K, d int32
	var h, L, N, O, P, Q, R, t, u, S, T, U, V, W, X, c int32
	var k, Y, Z, aa, ab, v, ac, w, ad, x, ae, af, ag, y, ah, ai int32
	var aj, z, ak, A, B, al, aG, am, e, aH, aI, aJ, aK, an, C, ao int32
	var aL, ap, aM, aN, aO, aP, aQ, aR, aq, ar, D int32
	var as, aS, aT int64
	if 1073741825 <= uint32(l1) {
		goto h
	}
	F = 2
	as = base.I64_extend_i32_u(l1) * 88
	if base.I32_wrap_i64(int64(uint64(as)>>32)) != 0 {
		D = F
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = base.I32_wrap_i64(as)
	m.StepsLeft = b - 1
	G = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto i
	}
	j = G
j:
	if l1 == 0 {
		goto e
	}
	I = l1 & 7
	J = j + l1<<2
	if uint32(l1) < 8 {
		goto k
	}
	f = J
	g = j
	K = l1 & 2147483640
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	h = 84
	base.MemoryFill(m, f, d, h)
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	base.MemoryFill(m, f+h, d, h)
	L = 8
	*(*int32)(unsafe.Add(a, uint32(g+L))) = d
	base.MemoryFill(m, f+168, d, h)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = d
	base.MemoryFill(m, f+252, d, h)
	*(*int32)(unsafe.Add(a, uint32(g+16))) = d
	base.MemoryFill(m, f+336, d, h)
	*(*int32)(unsafe.Add(a, uint32(g+20))) = d
	base.MemoryFill(m, f+420, d, h)
	*(*int32)(unsafe.Add(a, uint32(g+24))) = d
	base.MemoryFill(m, f+504, d, h)
	*(*int32)(unsafe.Add(a, uint32(g+28))) = d
	base.MemoryFill(m, f+588, d, h)
	N = g + 32
	O = f + 672
	P = K - L
	if P != 0 {
		f = O
		g = N
		K = P
		goto l
	}
	if I == 0 {
		goto e
	}
	Q = O
	R = N
m:
	t = Q
	u = R
	S = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	U = 84
	base.MemoryFill(m, t, T, U)
	V = S - 1
	if V != 0 {
		t = t + U
		u = u + 4
		S = V
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto o
	}
	W = base.I32_clz(l1 - 1)
p:
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(W) | aS&-256 + 256
	if l != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	D = 1
d:
	m.StepsLeft = b
	return D
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 == 0 {
		av = 1
		*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(av)
		m.StepsLeft = b
		return 2
	}
	i = p & -2
	if i != 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return 2
s:
	at = *(*int32)(unsafe.Add(a, uint32(i)+160))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = at + E
	m.StepsLeft = b - 1
	Fn1069(m, i, 129, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = au - E
	goto t
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 == 0 {
		goto u
	}
	r = q & -2
	ay = *(*int32)(unsafe.Add(a, uint32(r)+112))
	H = 0
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az+172)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, ay+832)
	a = m.M
	b = m.StepsLeft
	switch H {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(ax)
	m.StepsLeft = b
	return 2
y:
	if s == 0 {
		D = F
		goto d
	}
	j = s
	goto j
f:
	goto y
a:
	s = 0
	goto f
b:
	if o != 0 {
		s = o
		goto f
	}
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	m.StepsLeft = b - 1
	aF = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	o = aF
	goto b
x:
	m.StepsLeft = b - 1
	aE = Fn1064(m, H, n)
	a = m.M
	b = m.StepsLeft
	o = aE
	goto b
w:
	m.StepsLeft = b - 1
	aD = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	o = aD
	goto b
k:
	Q = J
	R = j
	goto m
o:
	W = 32
	goto p
q:
	X = int32(1) << (uint(32-aw) % 32)
	c = l + X<<2
	k = l
	Y = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(Z) < 2 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ab = 32 - aa
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = Z & -2
	w = int32(uint32(ac) >> (uint(aa) % 32))
	ad = 2
	x = v + w<<(uint(ad)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ae) < uint32(ad) {
		goto A
	}
	ag = -1
	y = 1
	ah = x
	ai = w
	aj = ae
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj | z
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = (y + ai) & int32(int64(ag<<(uint(ab)%32))^int64(ag))
	B = ak + A<<2
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(z) < uint32(al) {
		y = y + z
		ah = B
		ai = A
		aj = al
		goto B
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	am = B
	e = ak + int32(1)<<(uint(32-aG)%32)<<2 + A*84
C:
	*(*int32)(unsafe.Add(a, uint32(am))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = c + 20
	if an == C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 25769803776
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aO
	aT = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aT
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if aP != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aR) < 2 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == aq {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	ar = Y + 1
	if ar != X {
		c = c + 84
		k = k + 4
		Y = ar
		goto z
	}
	goto r
A:
	if v != 0 {
		goto G
	}
	af = 0
H:
	am = x
	e = v + af<<2 + w*84
	goto C
G:
	af = int32(1) << (uint(ab) % 32)
	goto H
D:
	ao = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = aL << 3
	if ap == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, ao, aM, ap)
	goto g
E:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aQ)
	goto F
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, c, X, Y, Z, d, g, aa, s, ab, t, ac, ad, u, aU int32
	var ae, af, v, w, ag, x, ah, ai, aV, y, e, z, A, B, aj, ak int32
	var C, aW, aX, al, l, D, E, aY, am, an, n, ao, o, aZ, a0, ap int32
	var aq, F, G, ar, H, as, at, au, av, I, aw, ax, J, ay, K, L int32
	var az, a1, a2, a3, aA, aB, a4, a5, aC, aD, N, aE, aF, a6, aG, aH int32
	var O, P, aI, Q, aJ, aK, aL, aM, R, aN, aO, S, aP, T, U, aQ int32
	var a7, f, h, i, a8, aR, a9, j int32
	var aS, ba, bb, bc, V, W, bd, be, p, q, bf, r, bg, bh int64
	k = 0
	aT = m.G0
	c = aT - 16
	m.G0 = c
	X = -2
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Y * -1640531527
	if uint32(Z) <= 1 {
		goto i
	}
	d = Z & X
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	aa = base.I32_wrap_i64(aS) & 255
	s = int32(uint32(d) >> (uint(aa) % 32))
	ab = 2
	t = g + s<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	ac = 32 - aa
	ad = g + int32(1)<<(uint(ac)%32)<<(uint(ab)%32) + s*12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto l
	}
	if u&-2 != d {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if Y != aU {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = g
	r = bb
d:
	D = base.I32_wrap_i64(int64(uint64(r) >> 32))
	E = base.I32_wrap_i64(r)
	if E == 0 {
		am = l
		an = D
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aY) < 2 {
		n = E
		ao = l
		o = D
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = bg
	j = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
i:
	d = X
	goto j
f:
	if d == 0 {
		j = k
		goto b
	}
	if n == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a2 == 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aC = 32 - a5
	aD = int32(1) << (uint(aC) % 32)
	if ao != 0 {
		goto o
	}
	N = 0
p:
	if uint32(aB+a4) < uint32(int32(uint32(N*3)>>2)) {
		f = n
		h = o
		i = d
		goto a
	}
	aE = 2
	if uint32(aB) < uint32(int32(uint32(N)>>(uint(aE)%32))) {
		goto q
	}
	aF = aD
r:
	m.StepsLeft = b - 1
	a6 = Fn1127(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	if a6 == 2 {
		j = k
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aH = 32 - aG
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(uint32(d) >> (uint(aG) % 32))
	aI = 2
	Q = O + P<<(uint(aI)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aJ) < uint32(aI) {
		goto s
	}
	aL = -1
	aM = P
	R = 1
	aN = Q
	aO = aJ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO | S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(int64(aL<<(uint(aH)%32))^int64(aL)) & (aM + R)
	U = aP + T<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(S) < uint32(aQ) {
		aM = T
		R = R + S
		aN = U
		aO = aQ
		goto t
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = aP + int32(1)<<(uint(32-a7)%32)<<2 + T*12
	h = U
	i = d
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bh
	aR = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9 + aR
	j = aR
	goto b
e:
	n = 0
	ao = am
	o = an
	goto f
k:
	am = 0
	an = k
	goto e
l:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = g
	r = ba
	goto d
c:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	af = -1
	bc = *(*int64)(unsafe.Add(a, uint32(c)))
	v = 1
	w = g
	ag = s
	x = u
	ah = t
	ai = ae
	V = aS
	W = bc
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		y = c
		e = w
		p = V
		q = W
		z = 1
		goto g
	}
	if x == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = x | 1
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = c + 8
	e = aV
	p = be
	q = W
	z = 0
g:
	A = (v + ag) & int32(int64(af<<(uint(ac)%32))^int64(af))
	B = e + A<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	if e != 0 {
		goto w
	}
	aj = 0
x:
	ak = e + aj<<2 + A*12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		goto y
	}
	al = y
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	bf = *(*int64)(unsafe.Add(a, uint32(al)))
	l = e
	r = bf
	goto d
v:
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = c
	e = w
	p = V
	q = bd
	z = 1
	goto g
w:
	aj = int32(1) << (uint(32-base.I32_wrap_i64(p)&255) % 32)
	goto x
h:
	v = v + 1
	w = e
	ag = A
	x = C
	ah = B
	ai = z
	V = p
	W = q
	goto u
y:
	if C&-2 != d {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aW != aX {
		goto h
	}
	al = c + 8
	goto z
m:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	a0 = Fn1127(m, l0, int32(1)<<(uint(32-aZ)%32))
	a = m.M
	b = m.StepsLeft
	if a0 == 2 {
		j = k
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aq = 32 - ap
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(uint32(d) >> (uint(ap) % 32))
	ar = 2
	H = F + G<<(uint(ar)%32)
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(as) < uint32(ar) {
		goto A
	}
	au = -1
	av = G
	I = 1
	aw = H
	ax = as
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax | J
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(int64(au<<(uint(aq)%32))^int64(au)) & (av + I)
	L = ay + K<<2
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(az) {
		av = K
		I = I + J
		aw = L
		ax = az
		goto B
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = ay + int32(1)<<(uint(32-a1)%32)<<2 + K*12
	h = L
	i = d
	goto a
A:
	if F != 0 {
		goto C
	}
	at = 0
D:
	f = F + at<<2 + G*12
	h = H
	i = d
	goto a
C:
	at = int32(1) << (uint(aq) % 32)
	goto D
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3 - aA
	f = n
	h = o
	i = d | aA
	goto a
o:
	N = aD
	goto p
q:
	aF = aE << (uint(aC) % 32)
	goto r
s:
	if O != 0 {
		goto E
	}
	aK = 0
F:
	f = O + aK<<2 + P*12
	h = Q
	i = d
	goto a
E:
	aK = int32(1) << (uint(aH) % 32)
	goto F
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var cB uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, s, cC, f, j, c, cD, cE, aK, r, E, aL, aM, cF, cG, t int32
	var aN, F, k, G, cH, cI, d, aO, aP, cJ, aQ, cK, aR, H, I, aS int32
	var J, aT, aU, cL, aV, aW, cM, aX, u, aY, aZ, a0, a1, v, K, a2 int32
	var L, N, a3, a4, O, a5, a6, a7, P, a8, Q, R, S, cN, a9, ba int32
	var T, bb, cO, bc, bd, cP, cQ, cR, be, bf, g, bg, bh, cS, bi, cT int32
	var bj, U, V, bk, W, bl, bm, cU, bn, bo, cV, bp, w, bq, br, bs int32
	var bt, x, X, bu, Y, Z, bv, bw, aa, bx, by, bz, ab, bA, ac, ad int32
	var ae, cW, bB, bC, af, bD, cX, bE, bF, cY, cZ, c0, bG, ag, y, bH int32
	var c1, bI, bJ, z, c2, bK, bL, bM, bN, ah, ai, aj, bO, ak, c3, al int32
	var A, c4, am, an, bP, bQ, c5, bR, bS, c6, bT, ao, ap, h, c7, bU int32
	var c8, bV, c9, da, db, dc, dd, aq, bW, de, df, dg, ar, dh, di, dj int32
	var dk, bX, as, at, bY, dl, dm, dn, e, do, l, bZ, dp, b0, au, dq int32
	var dr, av, ds, dt, du, b1, b2, dv, aw, dw, dx, dy, b3, B, dz, b4 int32
	var ax, b5, ay, b6, az, b7, dA, b8, b9, ca, cb, n, dB, p, dC, dD int32
	var dE, dF, dG, dH, dI, cc, dJ, dK, dL, dM, dN, aA, dO, dP, cd, dQ int32
	var ce, aB, dR, dS, aC, dT, dU, dV, cf, cg, dW, aD, dX, dY, dZ, ch int32
	var C, d0, ci, aE, cj, aF, ck, aG, cl, d1, cm, cn, co, cp, o, d2 int32
	var q, d3, d4, d5, d6, d7, d8, d9, cq, ea, eb, ec, ed, ee, aH, ef int32
	var eg, eh, cr, cs, ei, ej, ct, ek, el, cu, em, en, eo, ep, aI, eq int32
	var er, cv, es, et, cw, cx, eu, ev, cy, ew, ex, cz, ey, ez, eA, eB int32
	var aJ, eC, eD, cA, eE, eF, eG, eH, eI, i int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c4, dh, dl, dm, dn, dz, dJ, dO, d0, ea, ef, eq, es, eC, eE
	D = l2
	s = 0
	cC = m.G0
	f = cC - 16
	m.G0 = f
	j = (l1 + 1048575) & -1048576
	if uint32(j) < uint32(l1) {
		i = s
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn3408(m, l0, 24, D, l3)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		i = s
		goto a
	}
	if j != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609434
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
f:
	eF = *(*int32)(unsafe.Add(a, _consts[41]))
	eG = base.I32_rem_u_s(k, eF)
	if eG != 0 {
		goto p
	}
	eH = *(*int32)(unsafe.Add(a, _consts[42]))
	eI = base.I32_rem_u_s(j, eH)
	if eI != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto a
q:
	et = m.G1
	cw = 40
	*(*int32)(unsafe.Add(a, uint32(et+cw))) = an
	cx = 8530192
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu+cw)))
	m.StepsLeft = b - 1
	cy = Fn927(m, ev)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, _consts[20]))
	if ew < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ex = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cz = ex
s:
	ey = *(*int32)(unsafe.Add(a, _consts[21]))
	ez = *(*int32)(unsafe.Add(a, _consts[22]))
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if eA == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	eB = Fn1018(m, cx)
	a = m.M
	b = m.StepsLeft
	aJ = 25925896
	m.StepsLeft = b - 1
	eC = Fn985(m, cx, eB, 1, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aJ)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	eD = Fn1018(m, cy)
	a = m.M
	b = m.StepsLeft
	cA = 25925896
	m.StepsLeft = b - 1
	eE = Fn985(m, cy, eD, 1, cA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = ez
	*(*int32)(unsafe.Add(a, _consts[21])) = ey
	if base.B2i32(cz == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eh = m.G1
	cr = 40
	*(*int32)(unsafe.Add(a, uint32(eh+cr))) = bf
	cs = 8530256
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei+cr)))
	m.StepsLeft = b - 1
	ct = Fn927(m, ej)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, _consts[20]))
	if ek < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	el = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cu = el
y:
	em = *(*int32)(unsafe.Add(a, _consts[21]))
	en = *(*int32)(unsafe.Add(a, _consts[22]))
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eo == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ep = Fn1018(m, cs)
	a = m.M
	b = m.StepsLeft
	aI = 25925896
	m.StepsLeft = b - 1
	eq = Fn985(m, cs, ep, 1, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aI)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	er = Fn1018(m, ct)
	a = m.M
	b = m.StepsLeft
	cv = 25925896
	m.StepsLeft = b - 1
	es = Fn985(m, ct, er, 1, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = en
	*(*int32)(unsafe.Add(a, _consts[21])) = em
	if base.B2i32(cu == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610131
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cD = *(*int32)(unsafe.Add(a, _consts[42]))
	cE = base.I32_rem_u_s(j, cD)
	if cE != 0 {
		goto D
	}
	aK = 1048576
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(r) <= uint32(aK) {
		goto E
	}
	E = r
F:
	aL = 1048576
	if uint32(aL) <= uint32(r) {
		goto G
	}
	aM = r
H:
	cF = base.I32_rem_u_s(E, aM)
	if cF != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	m.StepsLeft = b - 1
	cG = Fn1066(m, f+12, E, j)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		i = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = 1048576
	if base.B2i32(j != aN)|base.B2i32(uint32(aN) < uint32(r)) == 0 {
		goto I
	}
	if j != 0 {
		goto J
	}
K:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	if F == 0 {
		i = s
		goto a
	}
	k = F
L:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cI == G {
		goto M
	}
	m.StepsLeft = b - 1
	bf = Fn1044(m, d+6328)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = f + 8
	bh = 0
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	U = 32 - bj
	V = int32(1) << (uint(U) % 32)
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	if bk != 0 {
		goto N
	}
	W = bh
O:
	if uint32(int32(uint32(W*3)>>2)) <= uint32(bi+cT) {
		goto P
	}
	bp = bj
	w = bk
	bq = U
	br = V
Q:
	bs = -2
	bt = cS * -480352335
	if uint32(bt) <= 1 {
		goto R
	}
	x = bt & bs
S:
	X = int32(uint32(x) >> (uint(bp) % 32))
	bu = 2
	Y = w + X<<(uint(bu)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) < uint32(bu) {
		goto T
	}
	bw = -1
	aa = 1
	bx = X
	by = Y
	bz = Z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz | ab
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	ac = (aa + bx) & int32(int64(bw<<(uint(bq)%32))^int64(bw))
	ad = bA + ac<<2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ab) < uint32(ae) {
		aa = aa + ab
		bx = ac
		by = ad
		bz = ae
		goto U
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	bB = ad
	bC = ae
	af = bA + int32(1)<<(uint(32-cW)%32)<<2 + ac<<3
V:
	bD = 1
	if bC == bD {
		goto W
	}
	bF = x
X:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bF
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = c0 + 1
	bG = bD
Y:
	ag = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	bH = y & 128
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	bI = y & 15
	if bI == ag {
		ai = ag
		aj = ag
		goto b
	}
	bJ = m.G1
	z = bJ + 52
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if c2 != bK&1073741823 {
		am = 63
		goto c
	}
	if y&3 != 1 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if bL == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = bL - 1
	an = 0
Z:
	if an != 0 {
		goto q
	}
	if bG == 0 {
		goto f
	}
aa:
	if D != 0 {
		goto ab
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(base.B2i32(c5 != 0))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if bR != 0 {
		goto ac
	}
	bS = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = c
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dl = 48
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)+48))))
	dn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bY)+48)), base.Ui32(j)))
	if l3 != 0 {
		i = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	do = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if do != 0 {
		i = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+60))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if b0 == -1 {
		goto ae
	}
	au = b0
af:
	if uint32(au) <= uint32(bZ) {
		goto ag
	}
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+72))))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+84))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+92))
	if ce == -1 {
		goto ah
	}
	aB = ce
ai:
	if uint32(cd) < uint32(aB) {
		i = k
		goto a
	}
	dR = 29
	dS = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(dS+172)))
	dT = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+968))
	if dU != 0 {
		goto d
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2349)) = uint16(cf)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2348)) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(e)+2351)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(e)+2340)) = base.I64_extend_i32_u(cd) | base.I64_extend_i32_u(aB)<<32
	if dV == cg {
		goto aj
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(ec)
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+3196))))
	if ed != 99 {
		goto d
	}
ak:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+3196)), uint32(dR))
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(ee)+68))
	ef = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aH)+1260)), base.Ui32(int32(2))))
	eg = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aH)+1276)), uint32(eg))
	m.StepsLeft = b - 1
	Fn7353(m, aH)
	a = m.M
	b = m.StepsLeft
d:
	i = k
	goto a
E:
	E = aK
	goto F
G:
	aM = aL
	goto H
I:
	base.MemoryFill(m, t, int32(0), int32(16384))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	k = t
	goto L
J:
	base.MemoryFill(m, t, int32(0), j)
	goto K
M:
	aO = f + 8
	aP = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	H = 32 - aR
	I = int32(1) << (uint(H) % 32)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if aS != 0 {
		goto al
	}
	J = aP
am:
	if uint32(int32(uint32(J*3)>>2)) <= uint32(aQ+cK) {
		goto an
	}
	aX = aR
	u = aS
	aY = H
	aZ = I
ao:
	a0 = -2
	a1 = cJ * -480352335
	if uint32(a1) <= 1 {
		goto ap
	}
	v = a1 & a0
aq:
	K = int32(uint32(v) >> (uint(aX) % 32))
	a2 = 2
	L = u + K<<(uint(a2)%32)
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(a2) {
		goto ar
	}
	a4 = -1
	O = 1
	a5 = K
	a6 = L
	a7 = N
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 | P
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	Q = (O + a5) & int32(int64(a4<<(uint(aY)%32))^int64(a4))
	R = a8 + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(S) {
		O = O + P
		a5 = Q
		a6 = R
		a7 = S
		goto as
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	a9 = R
	ba = S
	T = a8 + int32(1)<<(uint(32-cN)%32)<<2 + Q<<3
at:
	bb = 1
	if ba == bb {
		goto au
	}
	bd = v
av:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bd
	cP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = cR + 1
	be = bb
aw:
	if be != 0 {
		goto aa
	}
	goto f
al:
	J = I
	goto am
an:
	aT = 2
	if uint32(aQ) < uint32(int32(uint32(J)>>(uint(aT)%32))) {
		goto ax
	}
	aU = I
ay:
	m.StepsLeft = b - 1
	cL = Fn2608(m, d+6352, aU)
	a = m.M
	b = m.StepsLeft
	if cL == 2 {
		be = aP
		goto aw
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	aW = 32 - aV
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	aX = aV
	u = cM
	aY = aW
	aZ = int32(1) << (uint(aW) % 32)
	goto ao
ax:
	aU = aT << (uint(H) % 32)
	goto ay
ap:
	v = a0
	goto aq
ar:
	if u != 0 {
		goto az
	}
	a3 = 0
aA:
	a9 = L
	ba = N
	T = u + a3<<2 + K<<3
	goto at
az:
	a3 = aZ
	goto aA
au:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = cO - bc
	bd = v | bc
	goto av
N:
	W = V
	goto O
P:
	bl = 2
	if uint32(bi) < uint32(int32(uint32(W)>>(uint(bl)%32))) {
		goto aB
	}
	bm = V
aC:
	m.StepsLeft = b - 1
	cU = Fn2608(m, g+6352, bm)
	a = m.M
	b = m.StepsLeft
	if cU == 2 {
		bG = bh
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	bo = 32 - bn
	cV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	bp = bn
	w = cV
	bq = bo
	br = int32(1) << (uint(bo) % 32)
	goto Q
aB:
	bm = bl << (uint(U) % 32)
	goto aC
R:
	x = bs
	goto S
T:
	if w != 0 {
		goto aD
	}
	bv = 0
aE:
	bB = Y
	bC = Z
	af = w + bv<<2 + X<<3
	goto V
aD:
	bv = br
	goto aE
W:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = cX - bE
	bF = x | bE
	goto X
c:
	an = am
	goto Z
b:
	bO = d + 6332
aF:
	cB++
	if cB&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	c3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bO))), base.Ui32(ak), base.Ui32(ai)))
	if ak != c3 {
		goto aF
	}
	al = 0
	if base.B2i32(bI == al)|base.B2i32(bH == al) == al {
		goto aG
	}
aH:
	A = 0
	if base.B2i32(c1 == A)&base.B2i32(A <= ak) != 0 {
		am = A
		goto c
	}
	c4 = base.AtomicNotify(m, bO, int32(0), int32(1))
	am = A
	goto c
g:
	if bH != 0 {
		goto aI
	}
aJ:
	bM = bK << 1 & (y << 29) >> 31 & 2147483647
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ah
	if ah == bJ+124 {
		ai = bM
		aj = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = bN
	ai = bM
	aj = z
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = d + 6344
	goto aJ
aG:
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = 0
	goto aH
ac:
	dk = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bX = -2
	as = dk & bX
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(at&bX)+4)) = at&1 | c
	goto ad
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	bU = c7 + j
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = bU
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	if uint32(c8<<3) < uint32(bU) {
		goto aK
	}
aL:
	if l3 == 0 {
		i = k
		goto a
	}
	dj = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+16)), uint32(dj))
	i = k
	goto a
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bT = -2
	ao = c6 & bT
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap&bT)+4)) = ap&1 | c
	goto h
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if bP != 0 {
		goto aM
	}
	bQ = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = c
	goto h
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+968))
	if da == 3 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	if db != 99 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	aq = dd - 1
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	if uint32(bW) <= uint32(aq) {
		goto aN
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	df = *(*int32)(unsafe.Add(a, uint32(de+aq<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))) = df - -1048576
	dg = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = *(*int32)(unsafe.Add(a, uint32(dg)+68))
	dh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ar)+1260)), base.Ui32(int32(1))))
	di = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ar)+1276)), uint32(di))
	m.StepsLeft = b - 1
	Fn7353(m, ar)
	a = m.M
	b = m.StepsLeft
i:
	goto aL
aN:
	m.StepsLeft = b - 1
	Fn10874(m, aq, bW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	au = dp
	goto af
ag:
	dq = 5
	dr = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dr+172)))
	ds = *(*int32)(unsafe.Add(a, uint32(av)+112))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+968))
	if dt != 0 {
		goto e
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2349)) = uint16(b1)
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2348)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(e)+2351)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(e)+2340)) = base.I64_extend_i32_u(bZ) | base.I64_extend_i32_u(au)<<32
	if du == b2 {
		goto aO
	}
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(dL)
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+3196))))
	if dM != 99 {
		goto e
	}
aP:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+3196)), uint32(dq))
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(dN)+68))
	dO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aA)+1260)), base.Ui32(int32(2))))
	dP = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aA)+1276)), uint32(dP))
	m.StepsLeft = b - 1
	Fn7353(m, aA)
	a = m.M
	b = m.StepsLeft
e:
	i = k
	goto a
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(dv)+68))
	if aw != av {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(av)+112))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+968))
	if dx&-2 == 2 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(dy)+3668)) = uint8(b3)
	B = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	dz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+944))
	if b4 == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)+940))
	b5 = b4 << 2
	ay = b5 - 4
	b6 = 28
	if ay&b6 != b6 {
		goto aQ
	}
	cb = ax
aR:
	if uint32(ay) < 28 {
		goto k
	}
	n = cb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(dB)+2316)) = uint8(p)
	dC = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*uint8)(unsafe.Add(a, uint32(dC)+2316)) = uint8(p)
	dD = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*uint8)(unsafe.Add(a, uint32(dD)+2316)) = uint8(p)
	dE = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*uint8)(unsafe.Add(a, uint32(dE)+2316)) = uint8(p)
	dF = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*uint8)(unsafe.Add(a, uint32(dF)+2316)) = uint8(p)
	dG = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*uint8)(unsafe.Add(a, uint32(dG)+2316)) = uint8(p)
	dH = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*uint8)(unsafe.Add(a, uint32(dH)+2316)) = uint8(p)
	dI = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*uint8)(unsafe.Add(a, uint32(dI)+2316)) = uint8(p)
	cc = n + 32
	if cc != ax+b5 {
		n = cc
		goto aS
	}
k:
	dJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(int32(1))))
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+3196))))
	if dK == 99 {
		goto aP
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	az = ax
	b7 = 0 - (int32(uint32(ay)>>2)+1)&7
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(dA)+2316)) = uint8(b8)
	b9 = az + 4
	ca = b7 + b8
	if ca != 0 {
		az = b9
		b7 = ca
		goto aT
	}
	cb = b9
	goto aR
ah:
	aB = dQ
	goto ai
aj:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(dW)+68))
	if aD != aC {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+968))
	if dY&-2 == 2 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ)+3668)) = uint8(ch)
	C = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	d0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+944))
	if ci == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)+940))
	cj = ci << 2
	aF = cj - 4
	ck = 28
	if aF&ck != ck {
		goto aU
	}
	cp = aE
aV:
	if uint32(aF) < 28 {
		goto m
	}
	o = cp
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(d2)+2316)) = uint8(q)
	d3 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*uint8)(unsafe.Add(a, uint32(d3)+2316)) = uint8(q)
	d4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*uint8)(unsafe.Add(a, uint32(d4)+2316)) = uint8(q)
	d5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*uint8)(unsafe.Add(a, uint32(d5)+2316)) = uint8(q)
	d6 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*uint8)(unsafe.Add(a, uint32(d6)+2316)) = uint8(q)
	d7 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*uint8)(unsafe.Add(a, uint32(d7)+2316)) = uint8(q)
	d8 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*uint8)(unsafe.Add(a, uint32(d8)+2316)) = uint8(q)
	d9 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*uint8)(unsafe.Add(a, uint32(d9)+2316)) = uint8(q)
	cq = o + 32
	if cq != aE+cj {
		o = cq
		goto aW
	}
m:
	ea = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(int32(1))))
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+3196))))
	if eb == 99 {
		goto ak
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aG = aE
	cl = 0 - (int32(uint32(aF)>>2)+1)&7
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(d1)+2316)) = uint8(cm)
	cn = aG + 4
	co = cl + cm
	if co != 0 {
		aG = cn
		cl = co
		goto aX
	}
	cp = cn
	goto aV
x:
	cu = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
r:
	cz = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn3435(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, b, w, g, l, x, y, n, z, j, o, A, p, d, e int32
	var q, k, f, r, B, C, D, s, E, i, t, F, G, H int32
	var I, u int64
	_ = G
	h = 0
	v = m.G0
	b = v - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(h)
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25397120
	m.StepsLeft = c - 1
	g = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	if g == h {
		l = b + 304
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
		if x == 0 {
			y = 1
			*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(y)
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(b)+312))
		if n == 0 {
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
			if z&1 == 0 {
			} else {
				m.StepsLeft = c - 1
				Fn6684(m, n)
				a = m.M
				c = m.StepsLeft
			}
		}
	} else {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(g)+63)) = uint8(j)
		*(*int64)(unsafe.Add(a, uint32(b)+324)) = 34359738432
		o = 8573332
		if base.B2i32(uint32(g - -64) <= uint32(o))|base.B2i32(uint32(o) < uint32(g)) == j {
			I = *(*int64)(unsafe.Add(a, _consts[64]))
			u = I
		} else {
			u = 4207325689103676738
		}
		A = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(A)
		*(*int64)(unsafe.Add(a, uint32(g))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = 8569079
		p = 7
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = p
		d = b + 304
		e = 8451540
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+288)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = 8510565
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = 14
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+272)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8466751
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = 10
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+256)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8470041
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = 20
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+240)
		a = m.M
		c = m.StepsLeft
		q = 8637602
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+224)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8572363
		k = 8
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = k
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+208)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8572391
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = k
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+192)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8572378
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+176)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = 8451327
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+160)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+144)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8451337
		f = 6
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+128)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8451344
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+112)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8451396
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+96)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8451403
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+80)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8451395
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b - -64)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8451402
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+48)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8451330
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+32)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8451454
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+16)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8451461
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b)
		a = m.M
		c = m.StepsLeft
		r = 1
		B = *(*int32)(unsafe.Add(a, uint32(b)+304))
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		m.StepsLeft = c - 1
		m.T0[C].(func(*base.Module, int32, int32, int32))(m, d, 8637599, r)
		a = m.M
		c = m.StepsLeft
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
		if D == r {
			s = *(*int32)(unsafe.Add(a, uint32(b)+312))
			if s == 0 {
			} else {
				E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
				if E&1 == 0 {
				} else {
					m.StepsLeft = c - 1
					Fn6684(m, s)
					a = m.M
					c = m.StepsLeft
				}
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+324)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(b)+320))
			t = 0
			*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
			if i == t {
			} else {
				m.StepsLeft = c - 1
				F = Fn1018(m, i)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				G = Fn985(m, i, 1, F, l0)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn1062(m, i)
				a = m.M
				c = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25455760
	H = *(*int32)(unsafe.Add(a, uint32(b)+320))
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 336
	m.StepsLeft = c
	return
}
func Fn3674(m *base.Module, l0 int32, l1 int32) {
	var j uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, k, q, aW, cy, aX, aY, r, cz, aZ, a0, a1, a2, J, K int32
	var L, N, O, cA, P, s, cB, Q, R, cC, S, a3, cD, cE, cF, cG int32
	var a4, cH, a5, c, T, a6, U, a7, V, a8, cI, t, e, a9, W, u int32
	var ba, cJ, bb, bc, v, cK, bd, be, bf, bg, X, Y, Z, bh, aa, cL int32
	var ab, w, cM, ac, ad, bi, bj, l, bk, bl, ae, bm, af, bn, bo, cN int32
	var bp, x, f, bq, i, cO, cP, o, br, ag, bs, y, bt, ah, bu, ai int32
	var bv, bw, bx, cQ, by, bz, bA, bB, bC, aj, ak, al, bD, cR, bE, bF int32
	var bG, am, an, bH, cS, cT, bI, bJ, cU, cV, z, cW, ao, A, bK, cX int32
	var bL, bM, B, cY, bN, bO, bP, bQ, ap, aq, ar, bR, as, cZ, at, C int32
	var c0, au, av, c1, bS, bT, c2, c3, bU, c4, c5, aw, bV, d, bW, bX int32
	var ax, bY, ay, az, c6, g, bZ, b0, b1, c7, b2, aA, aB, aC, D, b3 int32
	var c8, b4, b5, E, c9, b6, b7, b8, b9, aD, aE, aF, ca, aG, da, aH int32
	var F, db, aI, aJ, dc, cb, p, dd, de, cc, df, dg, cd, h, ce, cf int32
	var aK, G, cg, dh, ch, ci, H, di, cj, ck, cl, cm, aL, aM, aN, cn int32
	var aO, dj, aP, I, dk, aQ, aR, dl, aS, dm, co, dn, do, cp, dp, dq int32
	var cq, dr, ds, cr, dt, du, cs, dv, dw, dx, dy, aT, dz, dA, ct, dB int32
	var cu, dC, dD, cv, dE, dF, cw, dG, dH, dI, dJ, aU, dK, dL, cx, dM int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cB, cM, cW, c0, c2, c3, db, dk, dz, dB, dK, dM
	n = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = q & 128
	cy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = q & 15
	if aX == n {
		K = n
		L = n
		goto b
	}
	aY = m.G1
	r = aY + 52
	cz = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cz != aZ&1073741823 {
		Q = 63
		goto c
	}
	if q&3 != 1 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a0 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a0 - 1
	R = 0
y:
	if R == 0 {
		goto z
	}
	dp = m.G1
	*(*int32)(unsafe.Add(a, uint32(dp+40))) = R
d:
	cq = 8530192
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr+40)))
	m.StepsLeft = b - 1
	cr = Fn927(m, ds)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, _consts[20]))
	if dt < 0 {
		goto A
	}
	m.StepsLeft = b - 1
	du = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cs = du
B:
	dv = *(*int32)(unsafe.Add(a, _consts[21]))
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if dx == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	dy = Fn1018(m, cq)
	a = m.M
	b = m.StepsLeft
	aT = 25925896
	m.StepsLeft = b - 1
	dz = Fn985(m, cq, dy, 1, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aT)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	dA = Fn1018(m, cr)
	a = m.M
	b = m.StepsLeft
	ct = 25925896
	m.StepsLeft = b - 1
	dB = Fn985(m, cr, dA, 1, ct)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ct)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = dw
	*(*int32)(unsafe.Add(a, _consts[21])) = dv
	if base.B2i32(cs == 0) == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = 8530256
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC+40)))
	m.StepsLeft = b - 1
	cv = Fn927(m, dD)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, _consts[20]))
	if dE < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	dF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cw = dF
G:
	dG = *(*int32)(unsafe.Add(a, _consts[21]))
	dH = *(*int32)(unsafe.Add(a, _consts[22]))
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dI == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	dJ = Fn1018(m, cu)
	a = m.M
	b = m.StepsLeft
	aU = 25925896
	m.StepsLeft = b - 1
	dK = Fn985(m, cu, dJ, 1, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aU)
	a = m.M
	b = m.StepsLeft
H:
	m.StepsLeft = b - 1
	dL = Fn1018(m, cv)
	a = m.M
	b = m.StepsLeft
	cx = 25925896
	m.StepsLeft = b - 1
	dM = Fn985(m, cv, dL, 1, cx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = dH
	*(*int32)(unsafe.Add(a, _consts[21])) = dG
	if base.B2i32(cw == 0) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq+40))) = cp
	goto e
c:
	R = Q
	goto y
b:
	N = k + 4
L:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	cA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(O), base.Ui32(K)))
	if O != cA {
		goto L
	}
	P = 0
	if base.B2i32(aX == P)|base.B2i32(aW == P) == P {
		goto M
	}
N:
	s = 0
	if base.B2i32(cy == s)&base.B2i32(s <= O) != 0 {
		Q = s
		goto c
	}
	cB = base.AtomicNotify(m, N, int32(0), int32(1))
	Q = s
	goto c
o:
	if aW != 0 {
		goto O
	}
P:
	a1 = aZ << 1 & (q << 29) >> 31 & 2147483647
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(a2))) = J
	if J == aY+124 {
		K = a1
		L = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J-4))) = a2
	K = a1
	L = r
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = k + 16
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = 0
	goto N
z:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cC != 0 {
		goto Q
	}
R:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a5
	if aV == a5 {
		goto f
	}
	c = aV
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = -2
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(T&a6))) = U | T&a7
	V = U & a6
	a8 = U & a7
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T | a8
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cI = m.G0
	t = cI - 16
	m.G0 = t
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	a9 = Fn1044(m, e+6328)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto T
	}
	aS = a9
p:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm+40))) = aS
	goto e
Q:
	S = 0
	a3 = n
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+S)))
	cF = *(*int32)(unsafe.Add(a, _consts[65]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+324))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, cE)
	a = m.M
	b = m.StepsLeft
	a4 = a3 + 1
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) < uint32(cH) {
		S = S + 4
		a3 = a4
		goto U
	}
	goto R
f:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cp = Fn1044(m, do)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto K
	}
	m.StepsLeft = b
	return
V:
	if a8 != 0 {
		goto f
	}
	if V != 0 {
		c = V
		goto S
	}
	goto f
q:
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(dn+40))) = co
	goto d
r:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if bV != 0 {
		goto W
	}
X:
	if aw != 0 {
		goto Y
	}
Z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ce = Fn1044(m, h+6328)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		aS = ce
		goto p
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+294)) = uint8(cf)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+288)), uint32(cf))
	aK = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	cg = G & 128
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	ch = G & 15
	if ch == aK {
		aM = aK
		aN = aK
		goto g
	}
	ci = m.G1
	H = ci + 52
	di = *(*int32)(unsafe.Add(a, uint32(H)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	if di != cj&1073741823 {
		aQ = 63
		goto h
	}
	if G&3 != 1 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	if ck == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = ck - 1
	aR = 0
aa:
	if aR != 0 {
		goto ab
	}
	m.G0 = t + 16
	goto V
ac:
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c5+40))) = bq
	goto e
ad:
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c4+40))) = ad
	goto d
T:
	W = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	ba = u & 128
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	bb = u & 15
	if bb == W {
		Y = W
		Z = W
		goto i
	}
	bc = m.G1
	v = bc + 52
	cK = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if cK != bd&1073741823 {
		ac = 63
		goto j
	}
	if u&3 != 1 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if be == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = be - 1
	ad = 0
ae:
	if ad != 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if bi == 0 {
		goto af
	}
	bj = 0
	l = bi
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk&1 != 0 {
		goto ah
	}
	bl = bk & -2
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bl
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = -2
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(ae&bm))) = af | ae&bn
	*(*int32)(unsafe.Add(a, uint32(af&bm)+4)) = ae | af&bn
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	bo = l + 12
	cN = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = l + 8
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bq = Fn1044(m, f+6328)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto ac
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if cP == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	br = -2
	ag = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bs = ag * -480352335
	if uint32(bs) <= 1 {
		goto aj
	}
	y = bs & br
ak:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))))
	ah = int32(uint32(y) >> (uint(bt) % 32))
	bu = o + ah<<2
	ai = *(*int32)(unsafe.Add(a, uint32(bu)))
	if ai == 0 {
		goto a
	}
	bv = 32 - bt
	if o != 0 {
		goto al
	}
	bw = 0
am:
	bx = o + bw<<2
	if y == ai&-2 {
		goto an
	}
ao:
	by = -1
	bz = int32(int64(by<<(uint(bv)%32)) ^ int64(by))
	bA = bz & (ah + 1)
	bB = o + bA<<2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 0 {
		goto a
	}
	aj = 2
	ak = bC
	al = bA
	bD = bB
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == ak&-2 {
		goto aq
	}
ar:
	bE = (aj + al) & bz
	bF = o + bE<<2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG != 0 {
		aj = aj + 1
		ak = bG
		al = bE
		bD = bF
		goto ap
	}
a:
	ao = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	bK = A & 128
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	bL = A & 15
	if bL == ao {
		aq = ao
		ar = ao
		goto k
	}
	bM = m.G1
	B = bM + 52
	cY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	if cY != bN&1073741823 {
		au = 63
		goto l
	}
	if A&3 != 1 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if bO == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = bO - 1
	av = 0
as:
	if av != 0 {
		co = av
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if c1 == 0 {
		goto at
	}
au:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if bU != 0 {
		bj = x
		l = bU
		goto ag
	}
	aw = x
	goto r
j:
	ad = ac
	goto ae
i:
	bh = e + 6332
av:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	cL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bh))), base.Ui32(aa), base.Ui32(Y)))
	if aa != cL {
		goto av
	}
	ab = 0
	if base.B2i32(bb == ab)|base.B2i32(ba == ab) == ab {
		goto aw
	}
ax:
	w = 0
	if base.B2i32(cJ == w)&base.B2i32(w <= aa) != 0 {
		ac = w
		goto j
	}
	cM = base.AtomicNotify(m, bh, int32(0), int32(1))
	ac = w
	goto j
t:
	if ba != 0 {
		goto ay
	}
az:
	bf = bd << 1 & (u << 29) >> 31 & 2147483647
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	if X == bc+124 {
		Y = bf
		Z = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(X-4))) = bg
	Y = bf
	Z = v
	goto i
ay:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = e + 6344
	goto az
aw:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = 0
	goto ax
af:
	aw = 0
	goto r
ah:
	bl = 0
	goto ai
aj:
	y = br
	goto ak
al:
	bw = int32(1) << (uint(bv) % 32)
	goto am
v:
	if uint32(am) < 2 {
		goto a
	}
	if am&1 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
aB:
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	bI = 1
	bJ = cT - bI
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45]))) = bJ
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if cV != 0 {
		goto aC
	}
	z = 0
aD:
	if base.B2i32(uint32(z) < 5)|base.B2i32(uint32(int32(uint32(z)>>2)) < uint32(bJ)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cW = Fn2608(m, i+6352, int32(uint32(z)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(bx+ah<<3)))
	if cQ == ag {
		am = ai
		an = bu
		goto v
	}
	goto ao
aq:
	cR = *(*int32)(unsafe.Add(a, uint32(bx+al<<3)))
	if cR == ag {
		am = ak
		an = bD
		goto v
	}
	goto ar
aA:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bH
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = cS + bH
	goto aB
aC:
	z = bI << (uint(32-cU) % 32)
	goto aD
l:
	av = au
	goto as
k:
	bR = f + 6332
aE:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	cZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bR))), base.Ui32(as), base.Ui32(aq)))
	if as != cZ {
		goto aE
	}
	at = 0
	if base.B2i32(bL == at)|base.B2i32(bK == at) == at {
		goto aF
	}
aG:
	C = 0
	if base.B2i32(cX == C)&base.B2i32(C <= as) != 0 {
		au = C
		goto l
	}
	c0 = base.AtomicNotify(m, bR, int32(0), int32(1))
	au = C
	goto l
u:
	if bK != 0 {
		goto aH
	}
aI:
	bP = bN << 1 & (A << 29) >> 31 & 2147483647
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ap
	if ap == bM+124 {
		aq = bP
		ar = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ap-4))) = bQ
	aq = bP
	ar = B
	goto k
aH:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = f + 6344
	goto aI
aF:
	*(*int32)(unsafe.Add(a, uint32(ar)+80)) = 0
	goto aG
at:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bS)+56)), base.Ui32(bT)))
	c3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bS)+48)), base.Ui32(bT)))
	goto au
W:
	d = bV
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bW&1 != 0 {
		goto aK
	}
	bX = bW & -2
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bX
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bY = -2
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(ax&bY)+12)) = ay | ax&az
	*(*int32)(unsafe.Add(a, uint32(ay&bY)+16)) = ax | ay&az
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	c6 = Fn3423(m, c, d, az, 0)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		goto aM
	}
aN:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if cb != 0 {
		d = cb
		goto aJ
	}
	goto X
aK:
	bX = 0
	goto aL
aM:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bZ = Fn1044(m, g+6328)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		aS = bZ
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if b0 == 0 {
		goto aO
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	b2 = -2
	aA = c7 & b2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB&b2)+16)) = aB&1 | d
aP:
	aC = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	b3 = D & 128
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	b4 = D & 15
	if b4 == aC {
		aE = aC
		aF = aC
		goto m
	}
	b5 = m.G1
	E = b5 + 52
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	if c9 != b6&1073741823 {
		aI = 63
		goto n
	}
	if D&3 != 1 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if b7 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = b7 - 1
	aJ = 0
aQ:
	if aJ != 0 {
		co = aJ
		goto q
	}
	dc = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+288)), uint32(dc))
	goto aN
aO:
	b1 = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d
	goto aP
n:
	aJ = aI
	goto aQ
m:
	ca = g + 6332
aR:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	da = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ca))), base.Ui32(aG), base.Ui32(aE)))
	if aG != da {
		goto aR
	}
	aH = 0
	if base.B2i32(b4 == aH)|base.B2i32(b3 == aH) == aH {
		goto aS
	}
aT:
	F = 0
	if base.B2i32(c8 == F)&base.B2i32(F <= aG) != 0 {
		aI = F
		goto n
	}
	db = base.AtomicNotify(m, ca, int32(0), int32(1))
	aI = F
	goto n
w:
	if b3 != 0 {
		goto aU
	}
aV:
	b8 = b6 << 1 & (D << 29) >> 31 & 2147483647
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aD
	if aD == b5+124 {
		aE = b8
		aF = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aD-4))) = b9
	aE = b8
	aF = E
	goto m
aU:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = g + 6344
	goto aV
aS:
	*(*int32)(unsafe.Add(a, uint32(aF)+80)) = 0
	goto aT
ab:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl+40))) = aR
	goto d
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	p = aw
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, _consts[41]))
	de = base.I32_rem_u_s(p, dd)
	if de != 0 {
		goto aW
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if cc == 0 {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, _consts[42]))
	dg = base.I32_rem_u_s(cc, df)
	if dg != 0 {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		p = cd
		goto aX
	}
	goto Z
h:
	aR = aQ
	goto aa
g:
	cn = h + 6332
aY:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	dj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cn))), base.Ui32(aO), base.Ui32(aM)))
	if aO != dj {
		goto aY
	}
	aP = 0
	if base.B2i32(ch == aP)|base.B2i32(cg == aP) == aP {
		goto aZ
	}
a0:
	I = 0
	if base.B2i32(dh == I)&base.B2i32(I <= aO) != 0 {
		aQ = I
		goto h
	}
	dk = base.AtomicNotify(m, cn, int32(0), int32(1))
	aQ = I
	goto h
s:
	if cg != 0 {
		goto a1
	}
a2:
	cl = cj << 1 & (G << 29) >> 31 & 2147483647
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL
	if aL == ci+124 {
		aM = cl
		aN = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aL-4))) = cm
	aM = cl
	aN = H
	goto g
a1:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = h + 6344
	goto a2
aZ:
	*(*int32)(unsafe.Add(a, uint32(aN)+80)) = 0
	goto a0
A:
	cs = 0
	goto B
D:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	cw = 0
	goto G
I:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, c, X, Y, Z, d, g, aa, s, ab, t, ac, ad, u, aU int32
	var ae, af, v, w, ag, x, ah, ai, aV, y, e, z, A, B, aj, ak int32
	var C, aW, aX, al, l, D, E, aY, aZ, am, an, n, ao, o, a0, a1 int32
	var ap, aq, F, G, ar, H, as, at, au, av, I, aw, ax, J, ay, K int32
	var L, az, a2, a3, a4, aA, aB, a5, a6, aC, aD, N, aE, aF, a7, aG int32
	var aH, O, P, aI, Q, aJ, aK, aL, aM, R, aN, aO, S, aP, T, U int32
	var aQ, a8, f, h, i, a9, ba, aR, bb, j int32
	var aS, bc, bd, be, V, W, bf, bg, p, q, bh, r int64
	k = 0
	aT = m.G0
	c = aT - 16
	m.G0 = c
	X = -2
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Y * -480352335
	if uint32(Z) <= 1 {
		goto i
	}
	d = Z & X
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	aa = base.I32_wrap_i64(aS) & 255
	s = int32(uint32(d) >> (uint(aa) % 32))
	ab = 2
	t = g + s<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	ac = 32 - aa
	ad = g + int32(1)<<(uint(ac)%32)<<(uint(ab)%32) + s<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto l
	}
	if u&-2 != d {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aU != Y {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = g
	r = bd
d:
	D = base.I32_wrap_i64(int64(uint64(r) >> 32))
	E = base.I32_wrap_i64(r)
	if E == 0 {
		am = l
		an = D
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aY) < 2 {
		n = E
		ao = l
		o = D
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aZ
	j = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
i:
	d = X
	goto j
f:
	if d == 0 {
		j = k
		goto b
	}
	if n == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a3 == 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aC = 32 - a6
	aD = int32(1) << (uint(aC) % 32)
	if ao != 0 {
		goto o
	}
	N = 0
p:
	if uint32(aB+a5) < uint32(int32(uint32(N*3)>>2)) {
		f = n
		h = o
		i = d
		goto a
	}
	aE = 2
	if uint32(aB) < uint32(int32(uint32(N)>>(uint(aE)%32))) {
		goto q
	}
	aF = aD
r:
	m.StepsLeft = b - 1
	a7 = Fn2608(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	if a7 == 2 {
		j = k
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aH = 32 - aG
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(uint32(d) >> (uint(aG) % 32))
	aI = 2
	Q = O + P<<(uint(aI)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aJ) < uint32(aI) {
		goto s
	}
	aL = -1
	aM = P
	R = 1
	aN = Q
	aO = aJ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO | S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(int64(aL<<(uint(aH)%32))^int64(aL)) & (aM + R)
	U = aP + T<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(S) < uint32(aQ) {
		aM = T
		R = R + S
		aN = U
		aO = aQ
		goto t
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = aP + int32(1)<<(uint(32-a8)%32)<<2 + T<<3
	h = U
	i = d
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	aR = 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb + aR
	j = aR
	goto b
e:
	n = 0
	ao = am
	o = an
	goto f
k:
	am = 0
	an = k
	goto e
l:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = g
	r = bc
	goto d
c:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	af = -1
	be = *(*int64)(unsafe.Add(a, uint32(c)))
	v = 1
	w = g
	ag = s
	x = u
	ah = t
	ai = ae
	V = aS
	W = be
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		y = c
		e = w
		p = V
		q = W
		z = 1
		goto g
	}
	if x == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = x | 1
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = c + 8
	e = aV
	p = bg
	q = W
	z = 0
g:
	A = (v + ag) & int32(int64(af<<(uint(ac)%32))^int64(af))
	B = e + A<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	if e != 0 {
		goto w
	}
	aj = 0
x:
	ak = e + aj<<2 + A<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		goto y
	}
	al = y
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	bh = *(*int64)(unsafe.Add(a, uint32(al)))
	l = e
	r = bh
	goto d
v:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = c
	e = w
	p = V
	q = bf
	z = 1
	goto g
w:
	aj = int32(1) << (uint(32-base.I32_wrap_i64(p)&255) % 32)
	goto x
h:
	v = v + 1
	w = e
	ag = A
	x = C
	ah = B
	ai = z
	V = p
	W = q
	goto u
y:
	if C&-2 != d {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aW != aX {
		goto h
	}
	al = c + 8
	goto z
m:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	a1 = Fn2608(m, l0, int32(1)<<(uint(32-a0)%32))
	a = m.M
	b = m.StepsLeft
	if a1 == 2 {
		j = k
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aq = 32 - ap
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(uint32(d) >> (uint(ap) % 32))
	ar = 2
	H = F + G<<(uint(ar)%32)
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(as) < uint32(ar) {
		goto A
	}
	au = -1
	av = G
	I = 1
	aw = H
	ax = as
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax | J
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(int64(au<<(uint(aq)%32))^int64(au)) & (av + I)
	L = ay + K<<2
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(az) {
		av = K
		I = I + J
		aw = L
		ax = az
		goto B
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = ay + int32(1)<<(uint(32-a2)%32)<<2 + K<<3
	h = L
	i = d
	goto a
A:
	if F != 0 {
		goto C
	}
	at = 0
D:
	f = F + at<<2 + G<<3
	h = H
	i = d
	goto a
C:
	at = int32(1) << (uint(aq) % 32)
	goto D
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4 - aA
	f = n
	h = o
	i = d | aA
	goto a
o:
	N = aD
	goto p
q:
	aF = aE << (uint(aC) % 32)
	goto r
s:
	if O != 0 {
		goto E
	}
	aK = 0
F:
	f = O + aK<<2 + P<<3
	h = Q
	i = d
	goto a
E:
	aK = int32(1) << (uint(aH) % 32)
	goto F
}
func Fn3727(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, b, w, g, l, x, y, n, z, j, o, A, d, e, p int32
	var q, k, f, r, B, C, D, s, E, i, t, F, G, H, I int32
	var J, u int64
	_ = H
	h = 0
	v = m.G0
	b = v - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+340)) = uint8(h)
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 25397120
	m.StepsLeft = c - 1
	g = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	if g == h {
		l = b + 336
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
		if x == 0 {
			y = 1
			*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(y)
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(b)+344))
		if n == 0 {
		} else {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+348)))
			if z&1 == 0 {
			} else {
				m.StepsLeft = c - 1
				Fn6684(m, n)
				a = m.M
				c = m.StepsLeft
			}
		}
	} else {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(g)+63)) = uint8(j)
		*(*int64)(unsafe.Add(a, uint32(b)+356)) = 34359738432
		o = 8573354
		if base.B2i32(uint32(g - -64) <= uint32(o))|base.B2i32(uint32(o) < uint32(g)) == j {
			J = *(*int64)(unsafe.Add(a, _consts[66]))
			u = J
		} else {
			u = 4198277834460520781
		}
		A = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(A)
		*(*int64)(unsafe.Add(a, uint32(g))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8569079
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = 7
		d = b + 336
		e = 8451540
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+320)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8510565
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 14
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+304)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = 8466751
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = 10
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+288)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = 8470041
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = 20
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+272)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8445025
		p = 6
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = p
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+256)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8550090
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = 4
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+240)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8572371
		q = 8
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+224)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8572398
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = q
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+208)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8451327
		k = 3
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = k
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+192)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8451451
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+176)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = 8451348
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+160)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8424709
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+144)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8482294
		f = 8451473
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+128)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8484013
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+112)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8478653
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+96)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8560759
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+80)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8466887
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b - -64)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8484210
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+48)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8466935
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+32)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8425106
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b+16)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = 8415124
		m.StepsLeft = c - 1
		Fn5445(m, d, f, b)
		a = m.M
		c = m.StepsLeft
		r = 1
		B = *(*int32)(unsafe.Add(a, uint32(b)+336))
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		m.StepsLeft = c - 1
		m.T0[C].(func(*base.Module, int32, int32, int32))(m, d, 8637599, r)
		a = m.M
		c = m.StepsLeft
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+340)))
		if D == r {
			s = *(*int32)(unsafe.Add(a, uint32(b)+344))
			if s == 0 {
			} else {
				E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+348)))
				if E&1 == 0 {
				} else {
					m.StepsLeft = c - 1
					Fn6684(m, s)
					a = m.M
					c = m.StepsLeft
				}
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+356)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(b)+352))
			t = 0
			*(*int32)(unsafe.Add(a, uint32(b)+352)) = t
			if i == t {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				m.StepsLeft = c - 1
				G = Fn1018(m, i)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				H = Fn985(m, i, 1, G, F)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn1062(m, i)
				a = m.M
				c = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 25455760
	I = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 368
	m.StepsLeft = c
	return
}
func Fn3843(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, T, c, U, ba, bb, V, W, bc, C, X, Y, bd, D, E, Z int32
	var aa, f, ab, be, x, ac, ad, bf, ae, bg, af, bh, ag, y, ah, bi int32
	var ai, aj, ak, al, am, n, an, o, ao, ap, F, G, aq, H, ar, as int32
	var at, I, au, av, J, aw, ax, K, L, ay, az, aA, aB, d, e, bj int32
	var g, aC, bk, h, p, bl, bm, aD, bn, bo, bp, aE, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, q, aF, bz, aG, aH, z, aI, bA, i, r, bB int32
	var bC, aJ, bD, bE, bF, aK, bG, bH, bI, bJ, bK, bL, bM, bN, bO, s int32
	var aL, bP, aM, aN, t, j, bQ, N, aO, bR, O, bS, bT, bU, aP, bV int32
	var bW, aQ, A, aR, bX, aS, aT, k, u, bY, bZ, aU, b0, b1, b2, aV int32
	var b3, b4, b5, b6, b7, b8, b9, ca, v, aW, cb, aX, aY, l, w, cc int32
	var cd, aZ, ce, cf, cg, a0, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, P, Q, a1, a2, a3, cs, B, ct, a4, a5, cu, R, cv, cw, cx int32
	var cy, a6, a7, a8, cz, cA, cB, S int64
	_ = cx
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if a9 != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = cy + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = 32 - bb
	W = int32(1) << (uint(V) % 32)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != 0 {
		goto g
	}
	C = 0
h:
	if uint32(U+ba) < uint32(int32(uint32(C*3)>>2)) {
		goto a
	}
	X = 2
	if uint32(U) < uint32(int32(uint32(C)>>(uint(X)%32))) {
		goto i
	}
	Y = W
j:
	m.StepsLeft = b - 1
	bd = Fn3844(m, c, Y)
	a = m.M
	b = m.StepsLeft
	if bd != 2 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	a6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6 + 256
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == D {
		goto a
	}
	Z = 32 - base.I32_wrap_i64(a6)&255
	aa = int32(1) << (uint(Z) % 32)
	if 2 <= uint32(Z) {
		goto k
	}
	y = E
	ah = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bi & -2
	ai = ah - 1
	if ai != 0 {
		y = y + 4
		ah = ai
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	ak = base.I32_wrap_i64(a7) & 255
	al = 32 - ak
	am = al
	n = aj
	an = ak
	o = D
	ao = int32(1) << (uint(al) % 32)
	a8 = a7
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 2
	F = n + o<<(uint(ap)%32)
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = 0
	if base.B2i32(uint32(ap) <= uint32(G))&base.B2i32(G&1 == aq) == aq {
		goto o
	}
	H = int32(uint32(G) >> (uint(an) % 32))
	ar = n + H<<2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as&1 != 0 {
		goto p
	}
	K = H
	L = ar
	ay = as
q:
	if K == o {
		goto b
	}
	az = 2
	aA = n + ao<<(uint(az)%32)
	aB = 3
	d = aA + o<<(uint(aB)%32)
	e = aA + K<<(uint(aB)%32)
	if uint32(az) <= uint32(ay) {
		goto r
	}
	cA = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = cA
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	if v != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto b
	}
	w = l & -1048576
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if cc == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l-8)))
	aZ = cd & -4
v:
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ce)+8))))
	if cf == 0 {
		goto b
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cg)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if ch == 1 {
		goto w
	}
x:
	cm = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cm, l, co)
	a = m.M
	b = m.StepsLeft
b:
	cp = *(*int32)(unsafe.Add(a, uint32(F)))
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cq
	*(*int32)(unsafe.Add(a, uint32(L))) = cp | 1
	cB = *(*int64)(unsafe.Add(a, uint32(c)))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = cr
	Q = o
	S = cB
y:
	if P == 0 {
		goto a
	}
	a1 = base.I32_wrap_i64(S) & 255
	a2 = 32 - a1
	a3 = int32(1) << (uint(a2) % 32)
	if uint32(Q) < uint32(a3) {
		am = a2
		n = P
		an = a1
		o = Q
		ao = a3
		a8 = S
		goto n
	}
a:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if cs != 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a4 = ct << 2
	if 12 <= uint32(a4) {
		goto z
	}
	R = 4
A:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cv == 0 {
		goto f
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if int32(uint32(R)>>(uint(32-cw)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	cx = Fn3844(m, B, R)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b
	return
g:
	C = W
	goto h
i:
	Y = X << (uint(V) % 32)
	goto j
k:
	f = E
	ab = aa & -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	x = -2
	*(*int32)(unsafe.Add(a, uint32(f))) = be & x
	ac = 4
	ad = f + ac
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf & x
	ae = f + 8
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg & x
	af = f + 12
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bh & x
	ag = ab - ac
	if ag != 0 {
		f = f + 16
		ab = ag
		goto B
	}
	goto m
o:
	P = n
	Q = o + 1
	S = a8
	goto y
p:
	at = -1
	I = 1
	au = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	J = (I + au) & int32(int64(at<<(uint(am)%32))^int64(at))
	aw = n + J<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax&av != 0 {
		I = I + av
		au = J
		goto C
	}
	K = J
	L = aw
	ay = ax
	goto q
r:
	bj = m.G0
	g = bj - 16
	m.G0 = g
	cz = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cz
	aC = 0
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == aC {
		goto c
	}
	p = h & -1048576
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aD = bm & -4
E:
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)+8))))
	if bo == 0 {
		goto c
	}
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bp)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if bq == 1 {
		goto F
	}
G:
	bv = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bv, h, bx)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by
	if q != 0 {
		goto H
	}
I:
	z = g + 8
	aI = 0
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == aI {
		goto d
	}
	r = i & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aJ = bC & -4
K:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+8))))
	if bE == 0 {
		goto d
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bF)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	if bG == 1 {
		goto L
	}
M:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bL, i, bN)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	bO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bO
	if s != 0 {
		goto N
	}
O:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if t != 0 {
		goto P
	}
Q:
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k == 0 {
		goto e
	}
	u = k & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if bY == 0 {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k-8)))
	aU = bZ & -4
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)+8))))
	if b1 == 0 {
		goto e
	}
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(b2)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+32))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if b3 == 1 {
		goto T
	}
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, b8, k, ca)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = g + 16
	goto b
D:
	aD = p + 32
	goto E
F:
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+68))
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt+172)))
	if bs != bu {
		goto c
	}
	goto G
H:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aF != 0 {
		goto V
	}
W:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aG != 16 {
		goto X
	}
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if aH != 16 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto I
V:
	m.StepsLeft = b - 1
	bz = Fn3870(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto aa
J:
	aJ = r + 32
	goto K
L:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+172)))
	if bI != bK {
		goto d
	}
	goto M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aL != 0 {
		goto ab
	}
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aM != 16 {
		goto ad
	}
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if aN != 16 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto O
ab:
	m.StepsLeft = b - 1
	bP = Fn3870(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto ag
P:
	j = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if j != 0 {
		goto ah
	}
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aS != 16 {
		goto aj
	}
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if aT != 16 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto Q
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bQ != 0 {
		goto an
	}
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto ai
an:
	N = 32
	aO = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = bR + N
	bS = *(*int32)(unsafe.Add(a, uint32(O-24)))
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(O-16)))
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	aP = aO + 1
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aP) < uint32(bV) {
		N = N + 40
		aO = aP
		goto ar
	}
	goto ao
ap:
	A = aQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b - 1
	bX = Fn3870(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		A = aR
		goto as
	}
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto am
R:
	aU = u + 32
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+68))
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+172)))
	if b5 != b7 {
		goto e
	}
	goto U
s:
	aW = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aW != 0 {
		goto at
	}
au:
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aX != 16 {
		goto av
	}
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if aY != 16 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto t
at:
	m.StepsLeft = b - 1
	cb = Fn3870(m, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto ay
u:
	aZ = w + 32
	goto v
w:
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+68))
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck+172)))
	if cj != cl {
		goto b
	}
	goto x
z:
	a5 = 1
	cu = base.I32_div_u_s(a4|2, int32(3))
	R = a5 << (uint(0-base.I32_clz(cu-a5)) % 32)
	goto A
}
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, l, B, n, i, o, C, D, c, e, E, d, F, G, H, I int32
	var J, K, L, N, O, P, p, r, Q, R, S, T, ao, j, h, U int32
	var V, q, W, X, s, Y, t, Z, u, aa, ab, ac, ad, ae, v, af int32
	var w, ag, x, y, ah, ap, ai, z, aq, ar, g, k, as, at, aj, au int32
	var av, aw, ak, ax, ay, az, aA, aB, aC, aD, al, A int32
	var am, f, aE int64
	an = m.G0
	l = an - 16
	m.G0 = l
	B = 2
	if 268435455 < uint32(l1) {
		A = B
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn1061(m, l1<<4)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		A = B
		goto b
	}
	if n != 0 {
		goto e
	}
	o = 0
f:
	if l1 == 0 {
		goto c
	}
	C = l1 & 7
	D = i + l1<<2
	if uint32(l1) < 8 {
		goto g
	}
	c = D
	e = i
	E = l1 & 268435448
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(e+4))) = d
	F = 20
	*(*int32)(unsafe.Add(a, uint32(c+F))) = d
	G = 12
	*(*int64)(unsafe.Add(a, uint32(c+G))) = f
	H = 8
	*(*int32)(unsafe.Add(a, uint32(e+H))) = d
	I = 32
	*(*int32)(unsafe.Add(a, uint32(c+I))) = d
	J = 24
	*(*int64)(unsafe.Add(a, uint32(c+J))) = f
	*(*int32)(unsafe.Add(a, uint32(e+G))) = d
	*(*int32)(unsafe.Add(a, uint32(c+44))) = d
	*(*int64)(unsafe.Add(a, uint32(c+36))) = f
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*int32)(unsafe.Add(a, uint32(e+F))) = d
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	*(*int64)(unsafe.Add(a, uint32(c+60))) = f
	*(*int32)(unsafe.Add(a, uint32(e+J))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	*(*int32)(unsafe.Add(a, uint32(c+92))) = d
	*(*int64)(unsafe.Add(a, uint32(c+84))) = f
	K = e + I
	L = c + 96
	N = E - H
	if N != 0 {
		c = L
		e = K
		E = N
		goto h
	}
	if C == 0 {
		goto c
	}
	O = L
	P = K
i:
	p = O
	r = P
	Q = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	S = Q - 1
	if S != 0 {
		p = p + 12
		r = r + 4
		Q = S
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto k
	}
	T = base.I32_clz(l1 - 1)
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(T) | am&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0
	if o != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	A = 1
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return A
e:
	o = int32(1) << (uint(32-base.I32_wrap_i64(am)&255) % 32)
	goto f
g:
	O = D
	P = i
	goto i
k:
	T = 32
	goto l
m:
	ao = m.G1
	j = n
	h = n + o<<2
	U = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(V) < 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l+12)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	X = 32 - W
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = V & -2
	t = int32(uint32(Y) >> (uint(W) % 32))
	Z = 2
	u = s + t<<(uint(Z)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aa) < uint32(Z) {
		goto p
	}
	ac = -1
	ad = u
	ae = t
	v = 1
	af = aa
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = af | w
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = (ae + v) & int32(int64(ac<<(uint(X)%32))^int64(ac))
	y = ag + x<<2
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(w) < uint32(ah) {
		ad = y
		ae = x
		v = v + w
		af = ah
		goto q
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ai = y
	z = ag + int32(1)<<(uint(32-ap)%32)<<2 + x*12
r:
	*(*int32)(unsafe.Add(a, uint32(ai))) = Y
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	aE = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = aE
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) < 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 0 {
		goto a
	}
	k = g & -1048576
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if as == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(g-8)))
	aj = at & -4
t:
	au = *(*int32)(unsafe.Add(a, uint32(aj)))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if av == 0 {
		goto a
	}
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aw)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if ax == 1 {
		goto u
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aB, g, aD)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	al = U + 1
	if al != o {
		j = j + 4
		h = h + 12
		U = al
		goto o
	}
	goto n
p:
	if s != 0 {
		goto v
	}
	ab = 0
w:
	ai = u
	z = s + ab<<2 + t*12
	goto r
v:
	ab = int32(1) << (uint(X) % 32)
	goto w
s:
	aj = k + 32
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if az != aA {
		goto a
	}
	goto d
	goto d
}
func Fn3970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, N, O, c, P, Q, R, i, S, T, U, V, j, W, k int32
	var X, l, n, o, Y, p, Z, aa, d, ab, ac, ad, q, ae, af, ag int32
	var ah, r, ai, s, aj, t, u, v, ak, w, al, am, e, an, ao, ap int32
	var x, aq, ar, as, at, y, au, z, av, A, B, C, aw, D, ax, ay int32
	var f, az, aA, aB, E, aC, aD, aE, aF, F, aG, G, aH, H, I, J int32
	var K, aI, g, aJ int32
	m.StepsLeft = b - 1
	Fn3969(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if L != 0 {
		goto g
	}
h:
	K = 0
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	m.StepsLeft = b - 1
	aJ = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aJ
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(P) <= uint32(O) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c != 4 {
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = V
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j != 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	W = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	k = W << 2
	if k != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = R
	n = 4
	if c == n {
		goto n
	}
	o = c
o:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if Y == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ab) <= uint32(aa) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if d != 4 {
		goto p
	}
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ah
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r != 4 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = ai << 2
	if s != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ad
	u = 4
	if d == u {
		goto u
	}
	v = d
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ak == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(an) <= uint32(am) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 4 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = at
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y != 4 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = au << 2
	if z != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ap
	B = 4
	if e == B {
		goto B
	}
	C = e
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = C
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(az) <= uint32(ay) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 4 {
		goto D
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != 4 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = aG << 2
	if G != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 4 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	I = 4
	if f == I {
		goto I
	}
	J = f
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
b:
	m.StepsLeft = b
	return
a:
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	base.MemoryCopy(m, int32(4), X, k)
	goto m
n:
	o = n
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 4
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	goto d
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, int32(4), aj, s)
	goto t
u:
	v = u
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto e
z:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, int32(4), av, z)
	goto A
B:
	C = B
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto f
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, int32(4), aH, G)
	goto H
I:
	J = I
	goto J
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, G, ak, al, H, I, am, an, i, ao, J, ap, K, aq, ar int32
	var as, at, k, au, av, L, aw, ax, N, O, ay, p, q, az, r, P int32
	var aA, aB, g, s, aC, l, aD, Q, aE, R, t, aF, aG, aH, aI, aJ int32
	var aK, S, aL, d, u, T, U, aM, v, aN, V, w, x, W, aO, aP int32
	var y, aQ, z, A, X, Y, e, B, Z, aR, aS, aa, ab, C, D, ac int32
	var aT, aU, E, ad, h, aV, aW, n, aX, aY, aZ, ae, j, F, o, af int32
	var ag, ah, ai, aj int64
	if base.B2i32(l1 == 0)|base.B2i32(100 < l2) != 0 {
		goto b
	}
	c = l1
	f = l2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G - 1
	if G <= 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	m.StepsLeft = b - 1
	H = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	m.StepsLeft = b - 1
	i = m.T0[an].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+40))
	m.StepsLeft = b - 1
	k = m.T0[at].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	m.StepsLeft = b - 1
	g = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	m.StepsLeft = b - 1
	n = m.T0[aW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto j
	}
	ae = g
k:
	j = ae & base.B2i32(n != 0)
c:
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
f:
	if 99 < f {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if I != 0 {
		c = I
		f = f + 1
		goto e
	}
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if af == 0 {
		goto b
	}
	if o <= 100 {
		c = af
		f = o
		goto e
	}
	goto l
g:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+64))
	switch ao {
	case 0, 1, 2, 5, 6, 8, 9:
		goto m
	case 3, 7:
		j = 0
		goto c
	case 4:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = 1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+40))
	K = f + J
	m.StepsLeft = b - 1
	aq = Fn3982(m, l0, ap, K)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		j = J
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+60))
	F = ar + 40
	o = K
	goto d
m:
	F = i + 40
	o = f + 1
	goto d
h:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	m.StepsLeft = b - 1
	L = m.T0[av].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+40))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	p = ay
	q = O<<3 - 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	r = Fn3982(m, l0, az, f+1)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		j = r
		goto c
	}
	P = 8
	if q != 0 {
		p = p + P
		q = q - P
		goto q
	}
	j = r
	goto c
o:
	aw = *(*int32)(unsafe.Add(a, uint32(L)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	F = ax + 8
	o = f + 1
	goto d
p:
	m.StepsLeft = b
	return 1
i:
	s = 0
	aC = m.G0
	l = aC - 16
	m.G0 = l
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	if aD != 0 {
		h = s
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aE == 0 {
		h = s
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aF == 1 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aJ == 0 {
		h = s
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aL&1 == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn4015(m, g, aQ, S, l)
	a = m.M
	b = m.StepsLeft
	if 0 < z {
		goto t
	}
u:
	h = base.B2i32(z != 0)
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return h
r:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4040(m, t, aG, aH, aI)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
s:
	ag = base.I64_extend_i32_u(S) & 65535
	ah = ag<<32 | ag
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u < T {
		goto v
	}
	v = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = T<<(uint(v)%32) | v
	m.StepsLeft = b - 1
	w = Fn11164(m, aN, V, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < x {
		goto w
	}
	y = x
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	*(*int64)(unsafe.Add(a, uint32(w+y<<3))) = ah
	h = v
	goto a
v:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + U
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aM+u<<3))) = ah
	h = U
	goto a
w:
	W = x << 3
	if W != 0 {
		goto y
	}
z:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = aP
	goto x
y:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, w, aO, W)
	goto z
t:
	A = l
	X = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B < Z {
		goto B
	}
	aj = base.I64_extend_i32_u(Y)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = 1
	ab = Z<<(uint(aa)%32) | aa
	m.StepsLeft = b - 1
	C = Fn11164(m, aS, ab, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < D {
		goto C
	}
	E = D
D:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + 1
	*(*int64)(unsafe.Add(a, uint32(C+E<<3))) = aj<<32 | aj
E:
	ad = X - 1
	if ad != 0 {
		A = A + 4
		X = ad
		goto A
	}
	goto u
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B + 1
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = base.I64_extend_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(aR+B<<3))) = ai<<32 | ai
	goto E
C:
	ac = D << 3
	if ac != 0 {
		goto F
	}
G:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = aU
	goto D
F:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, C, aT, ac)
	goto G
j:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ae = aZ
	goto k
}
func Fn4273(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cj, c, bb, bc, bd, ac, d, ck, p, A, l, be, ad, B, bf int32
	var C, D, cl, bg, bh, cm, cn, co, cp, bi, cq, bj, cr, bk, bl, cs int32
	var bm, bn, ct, cu, bo, cv, ae, cw, cx, cy, cz, bp, bq, af, br, bs int32
	var bt, h, bu, bv, cA, cB, cC, bw, cD, cE, cF, cG, cH, ag, ah, bx int32
	var by, E, bz, bA, cI, cJ, bB, bC, ai, bD, cK, bE, cL, cM, n, F int32
	var e, aj, bF, cN, cO, bG, bH, ak, al, bI, cP, cQ, am, G, cR, cS int32
	var H, an, ao, ap, cT, cU, aq, bJ, cV, q, cW, bK, cX, cY, bL, ar int32
	var bM, cZ, c0, I, c1, c2, J, as, at, au, c3, c4, av, aw, c5, bN int32
	var ax, bO, bP, bQ, bR, K, ay, az, c6, t, L, c7, c8, N, aA, aB int32
	var aC, c9, da, aD, aE, bS, bT, db, bU, bV, dc, dd, de, bW, bX, df int32
	var O, dg, dh, P, aF, aG, aH, di, dj, aI, u, aJ, dk, dl, dm, Q int32
	var dn, do, R, aK, aL, aM, dp, dq, aN, v, bY, dr, ds, dt, bZ, aO int32
	var b0, du, b1, dv, f, b2, S, T, dw, dx, U, aP, aQ, aR, dy, dz int32
	var w, dA, b3, dB, aS, b4, b5, x, aT, V, W, dC, dD, X, aU, aV int32
	var aW, dE, dF, y, b6, b7, z, dG, b8, aX, b9, dH, Y, dI, dJ, i int32
	var aY, dK, dL, ca, dM, o, Z, g, aZ, cb, dN, dO, cc, cd, a0, a1 int32
	var ce, dP, dQ, a2, aa, dR, dS, ab, a3, a4, a5, dT, dU, a6, cf, dV int32
	var r, dW, cg, dX, dY, ch, a7, ci, dZ, d0, j, a8, d1, d2, k, a9 int32
	var d3 int32
	var ba int64
	_, _ = cw, cL
	s = 0
	cj = m.G0
	c = cj - 160
	m.G0 = c
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	bc = bb & -112
	if 65536 <= uint32(l1) {
		goto w
	}
	ca = 0
	if base.B2i32(bc == ca)|base.B2i32(l1&63488|1024 != 56320) == ca {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4278(m, l0, l1)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 160
	m.StepsLeft = b
	return
y:
	d2 = m.G0
	k = d2 - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8402548
	a9 = k + 32
	m.StepsLeft = b - 1
	Fn3720(m, a9, 8452071, k+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	d3 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	Fn973(m, d3, 8631474, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d0 = m.G0
	j = d0 - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8398187
	a8 = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, a8, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	d1 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	Fn973(m, d1, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a8
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bd = 0
	if base.B2i32(bc == bd)|base.B2i32(bb&1 == bd) != 0 {
		goto f
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ba
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
	d = c + 8
	ck = m.G0
	p = ck - 16
	m.G0 = p
	if ac < l1 {
		goto A
	}
	A = ac
B:
	if 1114111 <= A {
		goto C
	}
	l = A
D:
	be = 0
	if be < l1 {
		goto E
	}
	ad = be
F:
	if 1114111 <= ad {
		goto G
	}
	B = ad
H:
	if uint32(A) < uint32(B) {
		goto I
	}
	if l != B {
		goto b
	}
	m.StepsLeft = b - 1
	cw = Fn8669(m, d, l)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = p + 16
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cx|cy != 0 {
		goto g
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cz&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8711(m, d)
	a = m.M
	b = m.StepsLeft
g:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bq = 2
	af = base.I32_div_s(bp, bq)
	if bp < bq {
		ai = s
		goto h
	}
	br = 3
	bs = af & br
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(br) <= uint32(af-1) {
		goto J
	}
	bx = s
	by = s
K:
	E = bt + by<<3
	bz = bs
	bA = bx
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	bB = cI + bA - cJ
	bC = bz - 1
	if bC != 0 {
		E = E + 8
		bz = bC
		bA = bB
		goto L
	}
	ai = bB
h:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bD != 0 {
		goto M
	}
	bE = 0
N:
	m.StepsLeft = b - 1
	cL = Fn8674(m, d)
	a = m.M
	b = m.StepsLeft
	if bE+ai < 2 {
		goto f
	}
	cM = m.G0
	n = cM - 16
	m.G0 = n
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	m.StepsLeft = b - 1
	e = Fn3993(m, F, n+8, n+12)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj < bF {
		goto O
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bG = 1
	bH = bF<<(uint(bG)%32) | bG
	m.StepsLeft = b - 1
	ak = Fn4037(m, cO, bH)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < al {
		goto P
	}
	am = al
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am + 1
	*(*int64)(unsafe.Add(a, uint32(ak+am<<3))) = base.I64_extend_i32_u(l1) * 4294967297
R:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(cR) <= 15 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = (0-an)&7 + an
	ap = ao + 16
	cT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(cT) < uint32(ap))|base.B2i32(uint32(ap) < uint32(an)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	if ao != 0 {
		bJ = ao
		goto T
	}
i:
	m.StepsLeft = b - 1
	cU = Fn2611(m, G, 16)
	a = m.M
	b = m.StepsLeft
	aq = cU
U:
	if aq == 0 {
		goto V
	}
	bJ = aq
T:
	m.StepsLeft = b - 1
	cV = Fn4155(m, bJ, F, e, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4274(m, l0)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cW == bK {
		goto W
	}
	bL = bK
X:
	ar = bL + 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	if ar != 0 {
		goto Y
	}
	bM = 0
	m.StepsLeft = b - 1
	Fn10874(m, bM, bM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(c1) <= 3 {
		goto Z
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(J)+4))
	at = (0-as)&7 + as
	au = at + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(c3) < uint32(au))|base.B2i32(uint32(au) < uint32(as)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = au
	if at != 0 {
		aw = at
		goto aa
	}
j:
	m.StepsLeft = b - 1
	c4 = Fn2611(m, I, 4)
	a = m.M
	b = m.StepsLeft
	av = c4
ab:
	if av == 0 {
		goto z
	}
	aw = av
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	c5 = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(c5)
	bN = l1&1023 | -9216
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax < bO {
		goto ac
	}
	K = c + 8
	ay = 1
	az = bO<<(uint(ay)%32) | ay
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = az << (uint(ay) % 32)
	if 0 <= t|az {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	A = l1
	goto B
C:
	l = 1114111
	goto D
E:
	ad = l1
	goto F
G:
	B = 1114111
	goto H
I:
	bf = 1
	C = B + bf
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D&bf == 0 {
		goto c
	}
	if D != 1 {
		goto ae
	}
	bh = -2
af:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cm|cn != 0 {
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if co&1 != 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cp + D<<2
	if l == bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bi-4))) = l
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l1 <= 1114110 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn8667(m, d, bj+1)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo + 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cv+bo<<2))) = 1114112
a:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ae == 0 {
		goto b
	}
	if ae != 25542640 {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	m.StepsLeft = b - 1
	Fn8668(m, d, p+4, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(cl+D<<2-8)))
	if l < bg {
		goto c
	}
	bh = bg
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(bi-8))) = C
	if C != 1114112 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cq - 1
	goto a
ah:
	m.StepsLeft = b - 1
	cr = Fn8667(m, d, bj+2)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk + bl
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = 2
	*(*int32)(unsafe.Add(a, uint32(cs+bk<<(uint(bm)%32)))) = C
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bn + bl
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ct+bn<<(uint(bm)%32)))) = 1114112
	goto a
ai:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto aj
J:
	h = bt
	bu = s
	bv = s
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cB = *(*int32)(unsafe.Add(a, uint32(h+20)))
	cC = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bw = 4
	cD = *(*int32)(unsafe.Add(a, uint32(h+bw)))
	cE = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	cH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ag = cA + (cB + (cC + (cD + bu))) - (cE + (cF + (cG + cH)))
	ah = bv + bw
	if af&1073741820 != ah {
		h = h + 32
		bu = ag
		bv = ah
		goto ak
	}
	if bs == 0 {
		ai = ag
		goto h
	}
	bx = ag
	by = ah
	goto K
M:
	cK = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = cK
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj + 1
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(cN+aj<<3))) = base.I64_extend_i32_u(l1) * 4294967297
	goto R
P:
	bI = al << 3
	if bI != 0 {
		goto al
	}
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = cQ
	goto Q
al:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, ak, cP, bI)
	goto am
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
	cS = Fn2612(m, G, 16)
	a = m.M
	b = m.StepsLeft
	aq = cS
	goto U
Y:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(cZ+ar<<2-4))) = cV
	m.G0 = n + 16
	goto e
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	cX = Fn4275(m, q)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto an
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = cY
	goto X
Z:
	m.StepsLeft = b - 1
	c2 = Fn2612(m, I, 4)
	a = m.M
	b = m.StepsLeft
	av = c2
	goto ab
k:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(dg) <= 11 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aG = (0-aF)&7 + aF
	aH = aG + 12
	di = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(di) < uint32(aH))|base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aH
	if aG != 0 {
		u = aG
		goto ap
	}
l:
	m.StepsLeft = b - 1
	dj = Fn2611(m, O, 12)
	a = m.M
	b = m.StepsLeft
	aI = dj
aq:
	if aI == 0 {
		goto y
	}
	u = aI
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(u))) = 25409348
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		goto ar
	}
as:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b1 == dv {
		goto at
	}
	b8 = b1
au:
	aX = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aX
	if aX != 0 {
		goto av
	}
	b9 = 0
	dH = m.G0
	Y = dH - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	m.StepsLeft = b - 1
	dI = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dI
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bP = 1
	bQ = ax + bP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint16)(unsafe.Add(a, uint32(bR+ax<<(uint(bP)%32)))) = uint16(bN)
	bW = bR
	bX = bQ
	goto k
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bU + bV
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint16)(unsafe.Add(a, uint32(dc+bU<<(uint(bV)%32)))) = uint16(bN)
	dd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = de
	bX = dd
	goto k
ax:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	L = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(c7) < uint32(t) {
		goto ay
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aB = (0-aA)&7 + aA
	aC = aB + t
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(c9) < uint32(aC))|base.B2i32(uint32(aC) < uint32(aA)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aC
	if aB != 0 {
		aE = aB
		goto az
	}
m:
	m.StepsLeft = b - 1
	da = Fn2611(m, L, t)
	a = m.M
	b = m.StepsLeft
	aD = da
aA:
	if aD == 0 {
		goto ax
	}
	aE = aD
az:
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bS <= 0 {
		goto n
	}
	bT = bS << 1
	if bT == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	base.MemoryCopy(m, aE, db, bT)
n:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	goto aw
ay:
	m.StepsLeft = b - 1
	c8 = Fn2612(m, L, t)
	a = m.M
	b = m.StepsLeft
	aD = c8
	goto aA
ao:
	m.StepsLeft = b - 1
	dh = Fn2612(m, O, 12)
	a = m.M
	b = m.StepsLeft
	aI = dh
	goto aq
aB:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if uint32(dn) <= 11 {
		goto aC
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aL = (0-aK)&7 + aK
	aM = aL + 12
	dp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.B2i32(uint32(dp) < uint32(aM))|base.B2i32(uint32(aM) < uint32(aK)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aM
	if aL != 0 {
		v = aL
		goto aD
	}
o:
	m.StepsLeft = b - 1
	dq = Fn2611(m, Q, 12)
	a = m.M
	b = m.StepsLeft
	aN = dq
aE:
	if aN == 0 {
		goto aB
	}
	v = aN
aD:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(v))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bY == dr {
		goto aF
	}
	bZ = bY
aG:
	aO = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aO
	if aO != 0 {
		goto aH
	}
	b0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b0, b0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	do = Fn2612(m, Q, 12)
	a = m.M
	b = m.StepsLeft
	aN = do
	goto aE
aH:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(du+aO<<2-4))) = v
	goto as
aI:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	ds = Fn4275(m, l0+16)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto aI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bZ = dt
	goto aG
av:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(dL+aX<<2-4))) = u
	goto e
aJ:
	dJ = m.G0
	i = dJ - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8487058
	aY = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, aY, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	dK = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	Fn973(m, dK, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aY
	base.Wasm_trap_unreachable()
	for {
	}
at:
	f = l0 + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b2 != l0+32 {
		goto aK
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if uint32(dw) <= 63 {
		goto aL
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aQ = (0-aP)&7 + aP
	aR = aQ - -64
	dy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if base.B2i32(uint32(dy) < uint32(aR))|base.B2i32(uint32(aR) < uint32(aP)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aR
	if aQ != 0 {
		w = aQ
		goto q
	}
p:
	m.StepsLeft = b - 1
	dz = Fn2611(m, T, 64)
	a = m.M
	b = m.StepsLeft
	w = dz
q:
	if w == 0 {
		goto aM
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = dA << 2
	if b3 != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	z = 1
d:
	if z == 0 {
		goto aJ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b8 = dG
	goto au
r:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = x << 2
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if uint32(dC) < uint32(V) {
		goto aP
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aV = (0-aU)&7 + aU
	aW = aV + V
	dE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if base.B2i32(uint32(dE) < uint32(aW))|base.B2i32(uint32(aW) < uint32(aU)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aW
	if aV != 0 {
		y = aV
		goto t
	}
s:
	m.StepsLeft = b - 1
	dF = Fn2611(m, W, V)
	a = m.M
	b = m.StepsLeft
	y = dF
t:
	if y == 0 {
		goto aQ
	}
	if aT == 0 {
		goto u
	}
	if uint32(x) < uint32(aT) {
		goto aR
	}
	b6 = aT
aS:
	b7 = b6 << 2
	if b7 == 0 {
		goto u
	}
	base.MemoryCopy(m, y, b2, b7)
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	z = 1
	goto d
aT:
	aS = 1
	b4 = 3
	b5 = S << (uint(b4) % 32)
	x = S<<(uint(aS)%32) | base.B2i32(uint32(b4) < uint32(aS<<(uint(0-base.I32_clz(b5-aS))%32)-b5))
	goto r
aK:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S == 0 {
		x = 1
		goto r
	}
	if uint32(S) <= 268435455 {
		goto aT
	}
	z = 0
	goto d
aL:
	m.StepsLeft = b - 1
	dx = Fn2612(m, T, 64)
	a = m.M
	b = m.StepsLeft
	w = dx
	goto q
aM:
	z = 0
	goto d
aN:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, w, dB, b3)
	goto aO
aP:
	m.StepsLeft = b - 1
	dD = Fn2612(m, W, V)
	a = m.M
	b = m.StepsLeft
	y = dD
	goto t
aQ:
	z = 0
	goto d
aR:
	b6 = x
	goto aS
x:
	dM = m.G0
	o = dM - 16
	m.G0 = o
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	m.StepsLeft = b - 1
	g = Fn3993(m, Z, o+8, o+12)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aZ < cb {
		goto aU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = 1
	cd = cb<<(uint(cc)%32) | cc
	m.StepsLeft = b - 1
	a0 = Fn4037(m, dO, cd)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < a1 {
		goto aV
	}
	a2 = a1
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2 + 1
	*(*int64)(unsafe.Add(a, uint32(a0+a2<<3))) = base.I64_extend_i32_u(l1) * 4294967297
aX:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(dR) <= 15 {
		goto aY
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a4 = (0-a3)&7 + a3
	a5 = a4 + 16
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(dT) < uint32(a5))|base.B2i32(uint32(a5) < uint32(a3)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a5
	if a4 != 0 {
		cf = a4
		goto aZ
	}
v:
	m.StepsLeft = b - 1
	dU = Fn2611(m, aa, 16)
	a = m.M
	b = m.StepsLeft
	a6 = dU
a0:
	if a6 == 0 {
		goto a1
	}
	cf = a6
aZ:
	m.StepsLeft = b - 1
	dV = Fn4155(m, cf, Z, g, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4274(m, l0)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dW == cg {
		goto a2
	}
	ch = cg
a3:
	a7 = ch + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	if a7 != 0 {
		goto a4
	}
	ci = 0
	m.StepsLeft = b - 1
	Fn10874(m, ci, ci)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ + 1
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(dN+aZ<<3))) = base.I64_extend_i32_u(l1) * 4294967297
	goto aX
aV:
	ce = a1 << 3
	if ce != 0 {
		goto a6
	}
a7:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = dQ
	goto aW
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, a0, dP, ce)
	goto a7
a1:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	dS = Fn2612(m, aa, 16)
	a = m.M
	b = m.StepsLeft
	a6 = dS
	goto a0
a4:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(dZ+a7<<2-4))) = dV
	m.G0 = o + 16
	goto a5
a8:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	dX = Fn4275(m, r)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto a8
	}
	dY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ch = dY
	goto a3
}
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ao, b, Q, ap, d, R, S, T, U, aq, V, ar, e, W, X, as int32
	var Y, Z, at, aa, au, ab, ac, av, aw, ad, ae, h, s, ax, i, t int32
	var y, ay, C, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, u int32
	var aK, aL, j, v, aM, k, aN, af, aO, aP, aQ, ag, ah, aR, aS, ai int32
	var aT, f, g, z, A, aU, aj, aV, aW, aX, ak, aY, l, aZ, n, w int32
	var B, a0, E, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, bb, x int32
	var bc, bd, be, bf, bg, bh, bi, G, H, I, bj, bk, J, K, L, al int32
	var N, am, bl, o, O, p, bm, bn, q, an, bo, r, P int64
	ao = m.G0
	b = ao - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Q) <= 1 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(T)))
	if N&-4294967296 != -498216206336 {
		goto m
	}
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	W = base.I32_wrap_i64(N)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if W == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(as) <= 1 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if am&-4294967296 != -498216206336 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 56
	ab = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ab == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 52
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25436552
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(aw)
	ad = 1
	ae = b + 32
	m.StepsLeft = c - 1
	h = Fn5055(m, l0, 25436900, b+48, ad, ae)
	a = m.M
	c = m.StepsLeft
	if h != 0 {
		goto r
	}
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = bi
	H = base.B2i32(h != 0)
	I = bh
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = H
	K = bj
	L = bk
i:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	al = J
t:
	m.G0 = b + 80
	m.StepsLeft = c
	return al
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ap = m.G0
	d = ap - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	R = d + 96
	m.StepsLeft = c - 1
	Fn1068(m, R, d+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	S = d + 48
	m.StepsLeft = c - 1
	Fn1068(m, S, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 144
	al = 0
	goto t
m:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	m.StepsLeft = c - 1
	aq = Fn6542(m, l0, T, b+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8537657
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if V != 0 {
		goto u
	}
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	J = U
	K = l0 + 12
	L = ar
	goto i
u:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto v
n:
	J = 0
	K = e
	L = X
	goto i
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	m.StepsLeft = c - 1
	at = Fn6542(m, l0, Y+8, b+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8537666
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aa != 0 {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 56
	G = au
	H = Z
	I = e
	goto h
w:
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto x
q:
	G = ac
	H = 0
	I = e
	goto h
r:
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl | -498216206336
	s = h + 24
	ax = m.G0
	i = ax - 16
	m.G0 = i
	o = *(*int64)(unsafe.Add(a, uint32(s)))
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	t = base.I32_wrap_i64(o)
	y = t & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(y)+32))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if az == 0 {
		goto c
	}
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(aA)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aB == 1 {
		goto y
	}
z:
	aG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, aG, t, aI)
	a = m.M
	c = m.StepsLeft
c:
	O = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(s))) = O
	if uint64(O) < 18446743571198377984 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if D == 0 {
		goto j
	}
	if 18446743571198377984 <= uint64(o) {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	m.StepsLeft = c - 1
	Fn1422(m, D, D, i+8, 19)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(k == 25515568)|base.B2i32(k == 25515592) != 0 {
		f = j
		g = k
		z = ad
		A = v
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aN&48 == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ai == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	f = j
	g = k
	z = base.B2i32(aT != 0)
	A = v
f:
	p = base.I64_extend_i32_u(z)
	if base.B2i32(g != 25515568)&base.B2i32(g != 25515592) == 0 {
		goto E
	}
	if g == 25455664 {
		goto F
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if aU&48 == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ak == 0 {
		q = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if aY == 0 {
		q = p
		goto d
	}
g:
	q = p | 2
d:
	an = q | -541165879296
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	l = h + 32
	bo = *(*int64)(unsafe.Add(a, uint32(h+16)+16))
	if 18446743571198377984 <= uint64(bo) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = an
I:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(be-16))) = base.I64_extend_i32_u(h) | -498216206336
	goto s
y:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aD != aF {
		goto c
	}
	goto z
j:
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if aK != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if s == aL {
		goto J
	}
	m.StepsLeft = c - 1
	Fn1413(m, u, i+12)
	a = m.M
	c = m.StepsLeft
	goto a
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if aJ != 0 {
		goto a
	}
	goto B
J:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	goto a
C:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+132))
	m.StepsLeft = c - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, af, j)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = ag
	g = aS
	z = aQ
	A = ah
	goto f
D:
	f = j
	g = k
	z = 0
	A = v
	goto f
E:
	bm = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if base.B2i32(bm&256 == 0) == 0 {
		goto g
	}
	q = p
	goto d
F:
	bn = *(*int64)(unsafe.Add(a, uint32(f+24)))
	if base.B2i32(bn&1 == 0) == 0 {
		goto g
	}
	q = p
	goto d
G:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	m.StepsLeft = c - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, aj, f)
	a = m.M
	c = m.StepsLeft
	if aX != 0 {
		goto g
	}
	q = p
	goto d
H:
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	r = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(r) < 18446743571198377984 {
		goto e
	}
	w = base.I32_wrap_i64(r)
	B = w & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a0 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(B)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a1 == 0 {
		goto e
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if a3 == 1 {
		goto K
	}
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, a8, w, ba)
	a = m.M
	c = m.StepsLeft
e:
	P = *(*int64)(unsafe.Add(a, uint32(b+32)))
	*(*int64)(unsafe.Add(a, uint32(l))) = P
	if uint64(P) < 18446743571198377984 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if F == 0 {
		goto k
	}
	if 18446743571198377984 <= uint64(r) {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	m.StepsLeft = c - 1
	Fn1422(m, F, F, n+8, 19)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = n + 16
	goto I
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto e
	}
	goto L
k:
	if uint64(r) < 18446743571198377984 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if bc != 1 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if l == bd {
		goto O
	}
	m.StepsLeft = c - 1
	Fn1413(m, x, n+12)
	a = m.M
	c = m.StepsLeft
	goto b
M:
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if bb != 0 {
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	goto b
}
func Fn5170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aK, b, W, X, Y, aL, Z, aM, aN, d, aO, t, aP, aa, ab int32
	var ac, aQ, aR, aS, x, aT, aU, aV, aW, aX, ad, u, ae, y, aY, aZ int32
	var a0, a1, z, A, v, a2, a3, B, a4, w, af, o, ag, a5, a6, C int32
	var a7, a8, a9, ba, D, bb, bc, ah, ai, bd, be, bf, aj, ak, al, bg int32
	var bh, bi, E, F, bj, f, bk, bl, bm, am, bn, l, bo, G, an, bp int32
	var H, bq, I, ao, br, J, ap, K, bs, bt, bu, bv, p, bw, bx, by int32
	var bz, aq, bA, e, bB, bC, ar, n, as, bD, bE, bF, bG, bH, i, at int32
	var bI, au, bJ, bK, bL, bM, bN, bO, g, L, bP, av, bQ, aw, ax, bR int32
	var bS, ay, az, bT, bU, k, h, aA, bV, bW, bX, N, O, P, aB, bY int32
	var bZ, q, b0, b1, b2, b3, aC, aD, aE, b4, r, s, Q, R, b5, b6 int32
	var b7, b8, S, b9, aF, ca, T, cb, cc, cd, ce, aG, cf, cg, ch, ci int32
	var cj, ck, U, cl, V, aH, aI, aJ, cm, cn, co, cp int64
	j = 0
	aK = m.G0
	b = aK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	W = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2 + W
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(base.B2i32(cj == -506806140923))
	X = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	ck = *(*int64)(unsafe.Add(a, uint32(Y+48)))
	Z = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	aN = m.G0
	d = aN - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	aO = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = c - 1
	t = Fn6851(m, l0, 25380976, 8637760, d+W)
	a = m.M
	c = m.StepsLeft
	if t == j {
		goto n
	}
	aa = t + 16
	*(*int64)(unsafe.Add(a, uint32(aa))) = -541165879296
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if ab&512 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	y = aa
q:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(j|aY) | -541165879288
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = a0
	A = aZ
	v = a1
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	m.G0 = d + 32
	if v != 0 {
		goto r
	}
	aG = j
s:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	m.G0 = b + 128
	m.StepsLeft = c
	return aG
n:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	z = aP
	A = l0 + 12
	v = j
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	x = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aT
	m.StepsLeft = c - 1
	aU = Fn1962(m, l0, d+24)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	ad = 0
	if aU != 0 {
		goto t
	}
	u = ad
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	if u == 0 {
		z = ae
		A = x
		v = ad
		goto g
	}
	y = u + 16
	goto q
o:
	if ab&1024 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+832)))
	if aQ&1 != 0 {
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+961)))
	if aR != 0 {
		goto e
	}
	goto p
t:
	u = aV
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	U = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 56
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	af = b + 48
	o = b + 80
	ag = 16
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	cl = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(a5-ag))) = cl
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	V = *(*int64)(unsafe.Add(a, uint32(l2+B)))
	*(*int64)(unsafe.Add(a, uint32(a6-B))) = V
	if V&-4294967296 != -498216206336 {
		goto f
	}
	C = base.I32_wrap_i64(V)
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+6)))
	if ba&2 == 0 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(af)))
	if aH&-4294967296 != -498216206336 {
		goto b
	}
	D = base.I32_wrap_i64(aH)
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = *(*int32)(unsafe.Add(a, uint32(bc)))
	if base.B2i32(ah != 25515568)&base.B2i32(ah != 25515592) != 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(D+16)))
	if aI&96 != 0 {
		goto b
	}
	ai = base.I32_wrap_i64(aI)
	if ai&128|base.B2i32(ai&7 == 6) != 0 {
		goto b
	}
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(D+32))))
	if aJ == 0 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ))+8)))
	if bd&14 == 0 {
		goto f
	}
b:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	bf = *(*int32)(unsafe.Add(a, uint32(C+56)))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+840))
	if aj != 0 {
		goto v
	}
	ak = C
w:
	*(*int64)(unsafe.Add(a, uint32(be-8))) = base.I64_extend_i32_u(ak) | -498216206336
f:
	m.StepsLeft = c - 1
	al = Fn5155(m, l0, o, 0, w)
	a = m.M
	c = m.StepsLeft
	if al != 0 {
		goto x
	}
y:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	E = b + 36
	if al == 0 {
		goto z
	}
	aq = 0
	bA = m.G0
	e = bA - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	co = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bC
	ar = e + 8
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if bD&48 != 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF != 25437567 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 25380976 {
		goto A
	}
	i = n
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bI&48 != 0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bJ != 25437567 {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+672))
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bL == bN {
		goto E
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(au)+9)))
	if bO != 0 {
		k = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if g == 0 {
		k = g
		goto a
	}
	L = g & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if bP != 0 {
		k = g
		goto a
	}
	av = L - -64
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(g)>>6)&16380-256)))))
	aw = int32(uint32(g) >> 3)
	if int32(uint32(bQ)>>(uint(aw)%32))&1 != 0 {
		k = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)+32))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if bR != 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if bS == 1 {
		k = g
		goto a
	}
	ay = 1
	az = aw&131071 + ay
	bT = 0
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(az)>>3)&32764-256)))))
	if int32(uint32(bU)>>(uint(az)%32))&ay == bT {
		k = g
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
	k = g
a:
	h = k
c:
	if h != 0 {
		goto G
	}
	aA = i
H:
	if h != 0 {
		goto I
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, N, 1)
	a = m.M
	c = m.StepsLeft
	r = N
	s = aA
	Q = 0
	R = j
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if R == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if s != 0 {
		goto J
	}
	aF = 0
K:
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = aF
	if S == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)+792))
	*(*int32)(unsafe.Add(a, uint32(S)+792)) = ca - 1
j:
	m.G0 = e + 32
	if Q == 0 {
		T = w
		goto k
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cp | -498216206336
	T = 1
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	aG = T
	goto s
v:
	ak = aj
	goto w
x:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	cm = *(*int64)(unsafe.Add(a, uint32(bg-16)))
	*(*int64)(unsafe.Add(a, uint32(b+ag))) = cm
	goto y
z:
	F = 0
	bj = m.G0
	f = bj - 32
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bm < 2 {
		p = F
		goto d
	}
	am = f + 24
	m.StepsLeft = c - 1
	bn = Fn6741(m, l0, am)
	a = m.M
	c = m.StepsLeft
	if bn == 0 {
		p = F
		goto d
	}
	l = l0 + 1128
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == bo {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bp
	H = l0 + 1104
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if H == bq {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == br {
		goto P
	}
Q:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = K
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bs != 0 {
		goto R
	}
S:
	m.StepsLeft = c - 1
	bu = Fn1948(m, l0, 8637760, am, E, f+12, 1)
	a = m.M
	c = m.StepsLeft
	if bu == 0 {
		p = K
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+68)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	*(*int64)(unsafe.Add(a, uint32(bv-16))) = cn | -498216206336
	p = 1
d:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	m.G0 = f + 32
	T = p
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = G + 3816
	an = *(*int32)(unsafe.Add(a, uint32(G)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = l
	*(*int32)(unsafe.Add(a, uint32(G)+3820)) = l
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = I + 3936
	ao = *(*int32)(unsafe.Add(a, uint32(I)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+3940)) = H
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = J + 3816
	ap = *(*int32)(unsafe.Add(a, uint32(J)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+3820)) = l
	goto Q
R:
	m.StepsLeft = c - 1
	bt = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		p = K
		goto d
	}
	goto S
l:
	m.StepsLeft = c - 1
	b4 = Fn1963(m, l0, e+28, ar)
	a = m.M
	c = m.StepsLeft
	r = aC
	s = aD
	Q = b4
	R = aE
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	P = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	q = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+792))
	*(*int32)(unsafe.Add(a, uint32(q)+792)) = b0 + P
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = q
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	b3 = Fn1079(m, b2, l0, ar)
	a = m.M
	c = m.StepsLeft
	if b3 != 0 {
		aC = l0
		aD = aB
		aE = P
		goto l
	}
	r = l0
	s = aB
	Q = 0
	R = P
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	aC = aq
	aD = n
	aE = j
	goto l
A:
	O = n
	goto m
C:
	h = i
	goto c
D:
	h = i
	goto c
E:
	h = i
	goto c
F:
	m.StepsLeft = c - 1
	Fn3537(m, g)
	a = m.M
	c = m.StepsLeft
	h = g
	goto c
G:
	if h != i {
		i = h
		goto B
	}
	aA = h
	goto H
I:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 25380976 {
		O = h
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = b9
	goto K
}
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, p, ai, aj, q, z, ak, f, r, A, B, C, D int32
	var s, E, F, G, al, g, t, H, I, J, K, u, L, v, w, h int32
	var N, O, P, Q, R, S, n, T, x, U, V, W, y, i, o, X int64
	var Y, Z, am, j, an, aa, k, ao, l, ab, ac int64
	var d, ad, e, ae float64
	af = m.G0
	c = af - 16
	m.G0 = c
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(N) < 18446743536838639616 {
		goto a
	}
	O = N & -4294967296
	if O == -493921239040 {
		goto a
	}
	if O == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	ah = Fn1672(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = base.I64_reinterpret_f64(d)
	R = Q & 9223372036854775807
	S = 9218868437227405312
	p = 0
	if base.B2i32(Q == int64(-9223372036854775807-1))|base.B2i32(R == S)|base.B2i32(uint64(S) < uint64(R))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == p)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == p)|base.F64_ne(d, base.F64_trunc(d))) == p {
		goto h
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	ad = d
j:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ad
a:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(n) < 18446743536838639616 {
		i = n
		goto d
	}
	T = n & -4294967296
	if T == -493921239040 {
		i = n
		goto d
	}
	if T == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	aj = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	U = base.I64_reinterpret_f64(e)
	V = U & 9223372036854775807
	W = 9218868437227405312
	q = 0
	if base.B2i32(U == int64(-9223372036854775807-1))|base.B2i32(V == W)|base.B2i32(uint64(W) < uint64(V))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == q)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == q)|base.F64_ne(e, base.F64_trunc(e))) == q {
		goto m
	}
	if base.F64_ne(e, e) != 0 {
		goto n
	}
	ae = e
o:
	y = base.I64_reinterpret_f64(ae)
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	i = y
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	X = -4294967296
	Y = o & X
	Z = -493921239040
	if base.B2i32(Y != Z)&base.B2i32(i&X != Z) == 0 {
		goto q
	}
	if Y == -541165879296 {
		goto r
	}
	if 18446743528248705024 <= uint64(o) {
		goto s
	}
	j = o
t:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	f = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(f) < 1023)|base.B2i32(1106 < uint32(f)) != 0 {
		goto u
	}
	r = (f - 1023) & 65535
	A = 52
	if 1076 <= uint32(f) {
		goto v
	}
	aa = int64(uint64(j) >> (uint(base.I64_extend_i32_u(A-r)) % 64))
w:
	B = base.I32_wrap_i64(aa)
	C = 1
	D = C << (uint(r) % 32)
	if uint32(f) < 1055 {
		goto x
	}
	s = B
y:
	if j < 0 {
		goto z
	}
	E = s
A:
	F = E
B:
	k = an
	G = F
C:
	if k&-4294967296 == -541165879296 {
		v = base.I32_wrap_i64(k)
		goto e
	}
	if 18446743528248705024 <= uint64(k) {
		goto D
	}
	l = k
E:
	g = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if base.B2i32(uint32(g) < 1023)|base.B2i32(1106 < uint32(g)) != 0 {
		v = 0
		goto e
	}
	t = (g - 1023) & 65535
	H = 52
	if 1076 <= uint32(g) {
		goto F
	}
	ab = int64(uint64(l) >> (uint(base.I64_extend_i32_u(H-t)) % 64))
G:
	I = base.I32_wrap_i64(ab)
	J = 1
	K = J << (uint(t) % 32)
	if uint32(g) < 1055 {
		goto H
	}
	u = I
I:
	if l < 0 {
		goto J
	}
	L = u
K:
	v = L
e:
	w = int32(uint32(G) >> (uint(v) % 32))
	if w < 0 {
		goto L
	}
	ac = base.I64_extend_i32_u(w) | -541165879296
M:
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
	h = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	h = 0
	goto c
f:
	m.StepsLeft = b - 1
	ag = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto N
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(P) < 18446743536838639616)|base.B2i32(P&-4294967296 == -493921239040) != 0 {
		goto a
	}
	goto g
N:
	h = 0
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto a
i:
	ad = math.Float64frombits(uint64(0x7ff8000000000000))
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto O
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(x) < 18446743536838639616)|base.B2i32(x&-4294967296 == -493921239040) != 0 {
		i = x
		goto d
	}
	goto l
O:
	h = 0
	goto c
m:
	y = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto p
n:
	ae = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
q:
	z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 693, z, 1)
	a = m.M
	b = m.StepsLeft
	h = z
	goto c
r:
	k = i
	G = base.I32_wrap_i64(o)
	goto C
s:
	m.StepsLeft = b - 1
	ak = Fn1672(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = am
	goto t
u:
	F = 0
	goto B
v:
	aa = j << (uint(base.I64_extend_i32_u(r-A)) % 64)
	goto w
x:
	s = int32(int64(B&(D-C)) + int64(D))
	goto y
z:
	E = 0 - s
	goto A
D:
	m.StepsLeft = b - 1
	al = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = ao
	goto E
F:
	ab = l << (uint(base.I64_extend_i32_u(t-H)) % 64)
	goto G
H:
	u = int32(int64(I&(K-J)) + int64(K))
	goto I
J:
	L = 0 - u
	goto K
L:
	ac = base.I64_reinterpret_f64(base.F64_convert_i32_u(w))
	goto M
}
func Fn5499(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, au, av, aw, v, d, g, ax, w, ay, az, aA, aB, aC, x int32
	var aD, y, z, A, aE, aF, B, aG, C, D, h, i, aH, e, aI, E int32
	var j, F, G, H, k, aJ, aK, I, aL, aM, J, aN, aO, aP, aQ, K int32
	var l, aR, aS, aT, L, aU, f, N, aV, aW, O, P, aX, n, o, aY int32
	var aZ, Q, R, a0, S, T, U, a1, a2, V, a3, a4, W, X, a5, p int32
	var q, a6, a7, Y, Z, a8, aa, ab, ac, a9, ad, ba, bb, ae, af, bc int32
	var r, s, bd, be, ag, ah, bf, ai, aj, ak, bg, al, bh, bi, am, an int32
	var bj, t, u, bk, bl, ao, ap, bm, aq, ar, as, bn, bo, bp, bq int32
	_ = aR
	at = m.G0
	c = at - 16
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4092))
	if aw == 4 {
		goto a
	}
	v = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d == v {
		f = v
		goto e
	}
	g = d & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if ay != 0 {
		goto f
	}
	x = g - -64
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(d)>>6)&16380-256)))))
	y = int32(uint32(d) >> 3)
	if int32(uint32(aD)>>(uint(y)%32))&1 != 0 {
		goto a
	}
	z = 1
	A = y&131071 + z
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(A)>>3)&32764-256)))))
	if int32(uint32(aF)>>(uint(A)%32))&z == aE {
		goto a
	}
	B = 7
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[7])))
	if uint32(B) <= uint32(C) {
		goto g
	}
	D = C
h:
	h = d | D
	i = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i)
	aI = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	if E != 0 {
		goto i
	}
	H = i
j:
	k = h & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aJ == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h&-8-8)))
	I = aK & -4
l:
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aM != 1 {
		goto m
	}
	K = H
n:
	if K == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		goto d
	}
	aR = 8
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	aT = aS - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(aT))
d:
	m.G0 = e + 16
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = aU
e:
	switch base.I32_rotl(l1-2, int32(31)) {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	case 7:
		goto r
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+832))
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = bq & (l1 ^ -1)
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aA, d, aC)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	D = B
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(E)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	if j != 0 {
		goto t
	}
u:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(G)
	H = G
	goto j
t:
	F = 0
	m.StepsLeft = b - 1
	Fn1154(m, j, 8495374, F, e+8, 31, F)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	L = 0
	m.StepsLeft = b - 1
	Fn10874(m, L, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = k + 32
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(J)+3444))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(J)+3440))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.StepsLeft = b - 1
	Fn3524(m, aP, h)
	a = m.M
	b = m.StepsLeft
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	K = aQ
	goto n
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+832))
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = bp | l1
	goto s
w:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+840)))
	if bo != 1 {
		goto b
	}
	goto c
r:
	al = 25395848
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3067
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+824))
	if an == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(am)+820))
	t = an<<3 - 8
	u = bj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ao = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto z
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = bm
	ar = ao
B:
	as = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if as != 0 {
		goto C
	}
D:
	if ar != 0 {
		goto c
	}
	goto b
q:
	ad = 25395832
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3066
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+824))
	if af == 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ae)+820))
	r = af<<3 - 8
	s = bc
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto G
	}
H:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = bf
	aj = ag
I:
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if ak != 0 {
		goto J
	}
K:
	if aj == 0 {
		goto b
	}
	goto c
p:
	V = 25395816
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3065
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+824))
	if X == 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+820))
	p = X<<3 - 8
	q = a5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Y = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto N
	}
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = a8
	ab = Y
P:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ac != 0 {
		goto Q
	}
R:
	if ab == 0 {
		goto b
	}
	goto c
o:
	if f == 0 {
		goto w
	}
	N = 25395800
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3064
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+824))
	if P == 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)+820))
	n = P<<3 - 8
	o = aX
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Q = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto U
	}
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = a0
	T = Q
W:
	U = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U != 0 {
		goto X
	}
Y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+840)))
	if (T|a2)&1 == 0 {
		goto b
	}
	goto c
S:
	S = N
	T = 0
	goto W
U:
	R = 8
	if n != 0 {
		n = n - R
		o = o + R
		goto T
	}
	goto V
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	goto Y
L:
	aa = V
	ab = 0
	goto P
N:
	Z = 8
	if p != 0 {
		p = p - Z
		q = q + Z
		goto M
	}
	goto O
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, a9)
	a = m.M
	b = m.StepsLeft
	goto R
E:
	ai = ad
	aj = 0
	goto I
G:
	ah = 8
	if r != 0 {
		r = r - ah
		s = s + ah
		goto F
	}
	goto H
J:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	goto K
x:
	aq = al
	ar = 0
	goto B
z:
	ap = 8
	if t != 0 {
		t = t - ap
		u = u + ap
		goto y
	}
	goto A
C:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, bn)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn5770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, b, aB, aC, N, e, w, aD, d, aE, O, aF, x, P, y, aG int32
	var h, i, aH, f, p, aI, Q, R, z, aJ, S, T, aK, U, V, A int32
	var aL, W, X, B, q, Y, C, Z, D, aM, j, aN, aO, E, aa, F int32
	var aP, k, l, aQ, g, r, aR, ab, ac, G, aS, ad, ae, aT, af, ag int32
	var H, aU, ah, ai, I, s, aj, ak, al, aV, n, J, aW, aX, am, an int32
	var ao, ap, aq, ar, as, at, aY, au, aZ, a0, a1, a2, av, aw, a3, a4 int32
	var a5, ax, a6, K, a7, a8, a9, ba, t, bb, bc, bd, be int32
	var bf, bg, u, o, bh, v, L, ay, az int64
	aA = m.G0
	b = aA - 96
	m.G0 = b
	if 3 < uint32(l1) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	be = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	m.G0 = b + 96
	m.StepsLeft = c
	return t
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	t = K
	goto b
h:
	K = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622490
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	if bf<<32 != -541165879296 {
		goto o
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	N = l2 + 24
	e = b + 76
	u = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	o = u & -4294967296
	if o <= -489626271745 {
		goto p
	}
	if o == -485331304448 {
		goto q
	}
	if o != -489626271744 {
		goto e
	}
	E = base.I32_wrap_i64(u)
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if aa&8 == 0 {
		goto r
	}
	k = aa
	l = E
s:
	if k&512 == 0 {
		n = l
		goto c
	}
	if k&2048 != 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k&64 != 0 {
		goto u
	}
	g = aQ
v:
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k&1024 != 0 {
		goto w
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	af = (aT + 208) & 255
	if uint32(r) < 2 {
		s = af
		goto f
	}
	ag = af
	H = g + 2
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ah = ag*10 + (aU+208)&255
	ai = H + 2
	if uint32(ai) < uint32(g+r<<1) {
		ag = ah
		H = ai
		goto x
	}
	I = ah
y:
	if I < 0 {
		n = l
		goto c
	}
	s = I
f:
	aj = 1
	n = s<<(uint(aj)%32) | aj
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
i:
	J = b + 88
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	az = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	am = base.I32_wrap_i64(az)
	an = 1
	ao = am<<(uint(an)%32) | int32(uint32(am&2)>>(uint(an)%32))
	ap = 30
	if 0 <= ao<<(uint(ap)%32)>>(uint(ap)%32) {
		goto z
	}
	aq = 76
A:
	if az&4 == 0 {
		goto B
	}
	ar = 48
C:
	as = 1
	if ao&as != 0 {
		goto D
	}
	at = as
E:
	aY = aq | ar | at
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = -1
	au = b + 24
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	av = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if av != 0 {
		goto F
	}
G:
	m.StepsLeft = c - 1
	a3 = Fn7000(m, l0, J, e, au, b+92)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto j
	}
	goto h
q:
	n = base.I32_wrap_i64(u) | 4
	goto c
e:
	m.StepsLeft = c - 1
	aV = Fn6727(m, l0, N, e)
	a = m.M
	c = m.StepsLeft
	if aV != 0 {
		goto i
	}
	t = 0
	goto b
H:
	ak = base.I32_wrap_i64(u)
	if ak < 0 {
		goto e
	}
	al = 1
	n = ak<<(uint(al)%32) | al
	goto c
p:
	if o == -541165879296 {
		goto H
	}
	if o != -498216206336 {
		goto e
	}
	w = 0
	aD = m.G0
	d = aD - 16
	m.G0 = d
	bh = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	O = d + 8
	m.StepsLeft = c - 1
	aF = Fn6869(m, l0, 3, O)
	a = m.M
	c = m.StepsLeft
	if aF == w {
		j = w
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	L = v & -4294967296
	if L != -541165879296 {
		goto I
	}
	Z = base.I32_wrap_i64(v)
	if Z < 0 {
		goto k
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z<<(uint(D)%32) | D
	j = D
a:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	m.G0 = d + 16
	if j != 0 {
		goto i
	}
	t = 0
	goto b
k:
	m.StepsLeft = c - 1
	aM = Fn6727(m, l0, O, e)
	a = m.M
	c = m.StepsLeft
	j = aM
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_wrap_i64(v) | 4
	j = 1
	goto a
I:
	if L == -485331304448 {
		goto J
	}
	if L != -489626271744 {
		goto k
	}
	x = base.I32_wrap_i64(v)
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P&8 == 0 {
		goto K
	}
	h = P
	i = x
L:
	if h&512 == 0 {
		C = i
		goto l
	}
	if h&2048 != 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&64 != 0 {
		goto N
	}
	f = aH
O:
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h&1024 != 0 {
		goto P
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	U = (aK + 208) & 255
	if uint32(p) < 2 {
		q = U
		goto g
	}
	V = U
	A = f + 2
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	W = V*10 + (aL+208)&255
	X = A + 2
	if uint32(X) < uint32(f+p<<1) {
		V = W
		A = X
		goto Q
	}
	B = W
R:
	if B < 0 {
		C = i
		goto l
	}
	q = B
g:
	Y = 1
	C = q<<(uint(Y)%32) | Y
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	j = 1
	goto a
K:
	m.StepsLeft = c - 1
	y = Fn6706(m, l0, x)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		j = w
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	h = aG
	i = y
	goto L
M:
	q = int32(uint32(h) >> 16)
	goto g
N:
	f = i + 8
	goto O
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = (aI - 48) & 255
	if uint32(p) < 2 {
		q = Q
		goto g
	}
	R = Q
	z = f + 1
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	S = R*10 + (aJ-48)&255
	T = z + 1
	if uint32(T) < uint32(f+p) {
		R = S
		z = T
		goto S
	}
	B = S
	goto R
r:
	m.StepsLeft = c - 1
	F = Fn6706(m, l0, E)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(F)))
		k = aP
		l = F
		goto s
	}
	t = 0
	goto b
t:
	s = int32(uint32(k) >> 16)
	goto f
u:
	g = l + 8
	goto v
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ab = (aR - 48) & 255
	if uint32(r) < 2 {
		s = ab
		goto f
	}
	ac = ab
	G = g + 1
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ad = ac*10 + (aS-48)&255
	ae = G + 1
	if uint32(ae) < uint32(g+r) {
		ac = ad
		G = ae
		goto T
	}
	I = ad
	goto y
z:
	aq = 68
	goto A
B:
	ar = 16
	goto C
D:
	at = 3
	goto E
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a5 != 0 {
		goto U
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	K = 1
	goto d
V:
	m.StepsLeft = c - 1
	a4 = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, J, e, au, b+92)
	a = m.M
	c = m.StepsLeft
	if a4 == 0 {
		goto h
	}
	goto j
F:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		goto V
	}
	goto G
U:
	ax = 0
	m.StepsLeft = c - 1
	a6 = Fn1070(m, b+92, l0, J, e)
	a = m.M
	c = m.StepsLeft
	if a6 == ax {
		K = ax
		goto d
	}
	goto m
	goto m
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aC, c, aD, D, r, aE, X, E, l, s, t, n, Y, Z, aa int32
	var o, aF, ab, F, f, d, ac, aG, u, ad, G, ae, af, H, ag, ah int32
	var I, i, J, aH, aI, K, v, ai, aJ, w, aj, x, ak, y, L, al int32
	var aK, aL, N, aM, aN, am, an, O, ao, P, Q, ap, aq, aO, ar, aP int32
	var as, z, at, aQ, R, au, S, aR, A, p, aS, T, av, aw, aT, aU int32
	var aV, ax, ay, aW, U, aX, aY, V, aZ, a0, az, B int32
	var j, k, a1, a2, a3, e, g int64
	var aA, q, a4, a5, W, aB, a6, h float64
	C = 0
	aC = m.G0
	c = aC - 128
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	r = *(*int32)(unsafe.Add(a, uint32(D-12)))
	if r == C {
		o = C
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(aE+40)))
	E = D
	l = X
	s = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int64)(unsafe.Add(a, uint32(E)))
	k = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto o
	}
	if k == -541165879296 {
		goto p
	}
	if 18446743528248705024 <= uint64(j) {
		t = l
		goto e
	}
	n = l
	q = base.F64_reinterpret_i64(j)
b:
	*(*float64)(unsafe.Add(a, uint32(n))) = q
	Y = 8
	Z = 1
	aa = s + Z
	if r != aa {
		E = E + Y
		l = l + Y
		s = aa
		goto n
	}
	B = Z
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return B
d:
	if o == r {
		B = 1
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 | 1
	ab = 56
	F = c + ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	f = r - o
	if 9 <= uint32(f) {
		goto q
	}
	am = F
	an = 0
r:
	O = 3
	ao = D + o<<(uint(O)%32)
	P = an<<(uint(O)%32) + am
	Q = ao
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = a3
	ap = 8
	aq = Q + ap
	if uint32(aq) < uint32(ao+f<<(uint(O)%32)) {
		P = P + ap
		Q = aq
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = aO + f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	if ar == 0 {
		goto t
	}
	as = 0
	z = as
	at = as
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = *(*int64)(unsafe.Add(a, uint32(aQ+z)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	g = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto v
	}
	if g == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(e))
		goto a
	}
	if uint64(e) < 18446743528248705024 {
		h = base.F64_reinterpret_i64(e)
		goto a
	}
	if g == -532575944704 {
		h = float64(0)
		goto a
	}
	if g != -515396075520 {
		goto f
	}
w:
	if base.I32_wrap_i64(e) != 0 {
		goto x
	}
	aB = float64(0)
y:
	h = aB
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+40)))
	*(*float64)(unsafe.Add(a, uint32(aV+o<<3+z))) = h
	ax = 1
	ay = at + ax
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ay) < uint32(aW) {
		z = z + 8
		at = ay
		goto u
	}
	U = ax
g:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	V = U
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if az == F {
		B = V
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	B = V
	goto c
e:
	if k == -532575944704 {
		n = t
		q = float64(0)
		goto b
	}
	if base.I32_wrap_i64(j) != 0 {
		goto A
	}
	aA = float64(0)
B:
	if k == -515396075520 {
		n = t
		q = aA
		goto b
	}
	n = t
	q = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
o:
	if base.B2i32(base.B2i32(k == -532575944704)|base.B2i32(k == -515396075520) == 0)&base.B2i32(k != -523986010112) != 0 {
		o = s
		goto d
	}
	t = X + s<<3
	goto e
p:
	n = l
	q = base.F64_convert_i32_s(base.I32_wrap_i64(j))
	goto b
A:
	aA = float64(1)
	goto B
q:
	d = c + 32
	ac = c + 56
	if f == 1 {
		goto C
	}
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 1
	if f == ad {
		goto E
	}
	H = f + u
	if base.B2i32(uint32(H) < uint32(f))|base.B2i32(134217727 < uint32(H)) != 0 {
		I = 0
		goto h
	}
	ag = 1
	ah = 3
	I = int32(uint32(ag<<(uint(0-base.I32_clz(H<<(uint(ah)%32)-ag))%32)) >> (uint(ah) % 32))
h:
	i = I
i:
	if i == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != ac {
		goto G
	}
	K = i
H:
	m.StepsLeft = b - 1
	v = Fn163(m, d, K)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto I
	}
J:
	N = base.B2i32(v != 0)
j:
	if N == 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	am = aM
	an = aN
	goto r
G:
	m.StepsLeft = b - 1
	x = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto L
	}
M:
	N = base.B2i32(x != 0)
	goto j
C:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == ac {
		K = 16
		goto H
	}
	goto D
E:
	if u == 0 {
		I = ad
		goto h
	}
	if 134217727 < uint32(u) {
		i = 0
		goto i
	}
	G = 1
	ae = u << (uint(G) % 32)
	af = ae << 3
	i = base.B2i32(7 < uint32(G<<(uint(0-base.I32_clz(af-G))%32)-af)) | ae
	goto i
F:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&1 != 0 {
		goto N
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+74)) = uint8(aH)
O:
	N = 0
	goto j
N:
	m.StepsLeft = b - 1
	Fn6732(m, J&-2)
	a = m.M
	b = m.StepsLeft
	goto O
I:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = w + ai
	if !(uint32(aj) < uint32(ai+aJ<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
		goto J
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(w+v))) = a1
	w = w + 8
	goto P
L:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	L = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = y + ak
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(al) < uint32(L+aK<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, L)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
		goto M
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(y+x))) = a2
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = y + 8
	L = aL
	goto Q
K:
	V = 0
	goto z
t:
	U = 1
	goto g
R:
	U = 0
	goto g
k:
	goto R
l:
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+120))
	h = a6
	goto a
S:
	m.StepsLeft = b - 1
	aT = Fn1672(m, l0, c+8, c+120)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto k
	}
	goto l
f:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
v:
	if g == -532575944704 {
		h = float64(0)
		goto a
	}
	if g == -523986010112 {
		goto f
	}
	if g == -515396075520 {
		goto w
	}
	if g != -489626271744 {
		goto S
	}
	R = base.I32_wrap_i64(e)
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if au&16 == 0 {
		goto T
	}
	A = R
	p = au
U:
	if p&2048 != 0 {
		W = base.F64_convert_i32_u(int32(uint32(p) >> 16))
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if p&64 != 0 {
		goto V
	}
	T = aS
W:
	av = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if p&1024 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	a5 = Fn1803(m, T, av)
	a = m.M
	b = m.StepsLeft
	W = a5
m:
	*(*float64)(unsafe.Add(a, uint32(c+120))) = W
	aw = 1
Y:
	if aw != 0 {
		goto l
	}
	goto k
T:
	m.StepsLeft = b - 1
	S = Fn5955(m, R, l0)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(S)))
		A = S
		p = aR
		goto U
	}
	aw = 0
	goto Y
V:
	T = A + 8
	goto W
X:
	m.StepsLeft = b - 1
	a4 = Fn1801(m, T, av)
	a = m.M
	b = m.StepsLeft
	W = a4
	goto m
x:
	aB = float64(1)
	goto y
}
func Fn5878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, d, B, C, h, D, E, F, k, G, H, l, I, J int32
	var K, n, L, N, O, P, Q, R, S, T, U, V, W, X, o, Y int32
	var Z, aa, ab, ac, p, ad, ae, af, q, ag, ah, r, ai, aj, s, ak int32
	var al, am, an, ao, ap, aq, ar, as, e, at, au, av, aw, ax, ay, az int32
	var aA, aB, t, aC, aD, aE, u, aF, aG, aH, aI, g, v, w, f, i int32
	var aJ, aK, x, aL, aM, aN, y, aO, aP, aQ, aR, aS, aT, aU, aV, j int32
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch int32(uint32(B)>>4)&3 - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = c - 1
	aE = Fn5882(m, l0, aC, aD, l3, l2)
	a = m.M
	c = m.StepsLeft
	g = aE
a:
	v = 0
	if g == v {
		j = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
		goto b
	}
	i = f & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f-8)))
	x = aK & -4
i:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	if aM == 0 {
		goto b
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aN)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aO == 1 {
		goto j
	}
d:
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, aT, f, aV)
	a = m.M
	c = m.StepsLeft
b:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(g))
	j = 1
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	aI = Fn5883(m, l0, aF, aG, l3, aH, l2)
	a = m.M
	c = m.StepsLeft
	g = aI
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ae != l3 {
		goto k
	}
l:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m.StepsLeft = c - 1
	e = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto m
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	g = e
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = c - 1
	aa = Fn5881(m, l0, Y, Z, l3, l4, l2)
	a = m.M
	c = m.StepsLeft
	g = aa
	goto a
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	j = 0
	goto c
o:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != l3 {
		goto q
	}
	n = h
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = c - 1
	T = Fn5880(m, l0, n, l4, b+12, S&15, l2, 0)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	g = T
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	k = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = c - 1
	l = Fn5879(m, l0, G, H, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if l == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = K
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	j = 0
	goto c
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	q = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	s = Fn5879(m, l0, ai, aj, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if s == 0 {
		goto s
	}
	goto l
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(au))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as&15 | l4<<6 | 48
	goto n
h:
	x = i + 32
	goto i
j:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	if aQ != aS {
		goto b
	}
	goto d
	goto d
}
func Fn5903(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, n, c, aH, q, aI, r, s, t, u, j, aJ, aK, v, k, R int32
	var S, T, w, U, x, y, z, V, o, W, X, A, B, Y, C, D int32
	var aL, aM, aN, aO, aP, Z, aa, ab, ac, ad, E, ae, F, G, af, ag int32
	var ah, H, I, aQ, aR, aS, aT, aU, ai, aj, ak, J, al, e, f, i int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, am, a4, a5, an, ao, a6, a7 int32
	var p, a8, a9, h, K, ba, bb, d, l, bc, bd, ap, be, bf, bg, bh int32
	var bi, bj, bk, aq, bl, ar, as, at, bm, bn, au, bo, av, aw, L, N int32
	var bp, g, bq, ax, O, ay, az, aA, P, br, bs, aB, bt, bu, aC, bv int32
	var bw, bx, by, aD, Q, bz, bA, bB, aE, aF, bC int32
	_, _ = a8, bz
	aG = m.G0
	n = aG - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+2124))
	if aH == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	j = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if j == 1 {
		v = 32
		goto g
	}
	if uint32(j) < 2 {
		v = 0
		goto g
	}
	m.StepsLeft = b - 1
	aJ = Fn1423(m, j, n+8)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	v = base.I32_rotl(aK, int32(5))
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+2120))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	S = 32 - R
	if k != 0 {
		goto k
	}
	T = 0
l:
	w = k + T<<2
	U = -2
	x = int32(uint32(aI)>>6) & 31
	y = -1640531527
	z = 5
	V = (x ^ base.I32_rotl((base.I32_rotl((base.I32_rotl((v^u)*y, z)^t)*y, z)^r)*y, z)) * -480352335
	if uint32(V) <= 1 {
		goto m
	}
	o = V & U
n:
	W = int32(uint32(o) >> (uint(R) % 32))
	X = W << 2
	A = w + X
	B = X + k
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y == 0 {
		e = A
		f = B
		goto e
	}
	if Y&-2 != o {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if u != aL {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if t != aM {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if j != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if r != aO {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if x == int32(uint32(aP)>>6)&31 {
		e = A
		f = B
		goto e
	}
b:
	Z = -1
	aa = int32(int64(Z<<(uint(S)%32)) ^ int64(Z))
	ab = aa & (W + 1)
	ac = ab << 2
	ad = w + ac
	E = ac + k
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if ae == 0 {
		e = ad
		f = E
		goto e
	}
	F = 2
	G = ad
	af = ae
	ag = E
	ah = ab
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af&-2 != o {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if u != aQ {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if t != aR {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if j != aS {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if r != aT {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if x == int32(uint32(aU)>>6)&31 {
		e = G
		f = ag
		goto e
	}
c:
	ai = (F + ah) & aa
	aj = ai << 2
	ak = w + aj
	J = aj + k
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		F = F + 1
		G = ak
		af = al
		ag = J
		ah = ai
		goto o
	}
	e = ak
	f = J
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+2136))
	if i == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aV) < 2 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(aX)
	if aW == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, i, e, 8487296)
	a = m.M
	b = m.StepsLeft
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(a2)
	if a1 != 0 {
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a3&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+2124))
	an = 1
	ao = a5 - an
	*(*int32)(unsafe.Add(a, uint32(c)+2124)) = ao
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+2120))
	if a7 != 0 {
		goto s
	}
	p = 0
t:
	if base.B2i32(uint32(p) < 5)|base.B2i32(uint32(int32(uint32(p)>>2)) < uint32(ao)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	a8 = Fn3768(m, c+2112, int32(uint32(p)>>1))
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8592368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF != bC {
		goto u
	}
v:
	m.G0 = n + 16
	m.StepsLeft = b
	return
h:
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	if bf != 0 {
		goto w
	}
	aq = l - -64
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>6)&16380-256)))))
	ar = int32(uint32(d) >> 3)
	if int32(uint32(bl)>>(uint(ar)%32))&1 != 0 {
		goto a
	}
	as = 1
	at = ar&131071 + as
	bm = 0
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq+int32(uint32(at)>>3)&32764-256)))))
	if int32(uint32(bn)>>(uint(at)%32))&as == bm {
		goto a
	}
	au = 7
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[7])))
	if uint32(au) <= uint32(av) {
		goto x
	}
	aw = av
y:
	L = d | aw
	N = 0
	bp = m.G0
	g = bp - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(N)
	bq = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bq+172)))
	if ax != 0 {
		goto z
	}
	aA = N
A:
	P = L & -1048576
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L&-8-8)))
	aB = bs & -4
C:
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu != 1 {
		goto D
	}
	aD = aA
E:
	if aD == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q == 0 {
		goto i
	}
	bz = 8
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	bB = bA - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+8)), uint32(bB))
i:
	m.G0 = g + 16
	goto a
F:
	bd = *(*int32)(unsafe.Add(a, uint32(d-8)))
	ap = bd & -4
	goto h
f:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bb) <= 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto a
	}
	l = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc != 0 {
		goto F
	}
	ap = l + 32
	goto h
j:
	a9 = m.G0
	h = a9 - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8524949
	K = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, K, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	ba = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	Fn973(m, ba, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	base.Wasm_trap_unreachable()
	for {
	}
k:
	T = int32(1) << (uint(S) % 32)
	goto l
m:
	o = U
	goto n
p:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(aY)
	goto f
q:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+2128))
	*(*int32)(unsafe.Add(a, uint32(c)+2128)) = a4 + am
	goto r
s:
	p = an << (uint(32-a6) % 32)
	goto t
w:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(bg)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bi, d, bk)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	aw = au
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	if O != 0 {
		goto G
	}
H:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(az)
	aA = az
	goto A
G:
	ay = 0
	m.StepsLeft = b - 1
	Fn1154(m, O, 8495374, ay, g+8, 31, ay)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	aE = 0
	m.StepsLeft = b - 1
	Fn10874(m, aE, aE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aB = P + 32
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aC)+3444))
	if bv == 0 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+3440))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	Fn3524(m, bx, L)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	aD = by
	goto E
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	goto v
}
func Fn6376(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, b, ay, d, r, az, aA, aB, z, A, B, C, s, t, u, aC int32
	var D, E, i, aD, aE, F, aF, aG, aH, aI, g, G, l, aJ, aK, H int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, k, I, J, K, v, aU, L int32
	var aV, j, N, O, P, Q, aW, aX, R, aY, S, T, U, n, aZ, a0 int32
	var V, W, w, a1, e, X, o, h, a2, a3, a4, Y, a5, Z, aa, ab int32
	var ac, a6, ad, a7, a8, a9, x, ae, af, ag, ba, ah, ai, y, bb, bc int32
	var bd, aj, be, ak, al, am, bf, bg, bh, bi, bj, bk, bl, bm, an, f int32
	var bn, ao, bo, bp, bq, br, bs, ap, bt, bu, bv, bw, aq, ar, as, p int32
	var bx, by, q, bz, bA int32
	var bB, bC, at, au, av, aw, bD int64
	ax = m.G0
	b = ax - 96
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	r = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	z = *(*int32)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(uint32(z) < 25494080)|base.B2i32(25494368 <= uint32(z)) == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != 0 {
		goto h
	}
	s = 8637704
i:
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(s)+4)))
	if bB<<32 != -489626271744 {
		goto j
	}
	if C == 0 {
		goto k
	}
	bC = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(bC)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 72
	D = 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	E = *(*int32)(unsafe.Add(a, uint32(d+D)))
	if E != 0 {
		j = E
		goto c
	}
	i = 0
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD-16))))
	if aE&8 != 0 {
		g = i
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if at&-4294967296 == -515396075520 {
		g = i
		goto a
	}
	F = base.I32_wrap_i64(at)
	if F == 0 {
		g = i
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(F+40)))
	if base.B2i32(au&8 == 0) == 0 {
		goto l
	}
	if au&16 == 0 {
		g = i
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if aF != 0 {
		g = i
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if aG != 0 {
		g = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if aH != 0 {
		g = 1
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	g = base.B2i32(aI != 0)
a:
	G = g
m:
	if G != 0 {
		goto n
	}
	l = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ-16))))
	if aK&8 == l {
		j = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 25489056 {
		j = l
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if aO == 0 {
		j = l
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H+16)))
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)+8))))
	aR = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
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
	v = base.I32_div_s(k-K, int32(24))
	if base.B2i32(14 < uint32(v))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(v)%32))&1 == 0) != 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[17])))
	L = aU
u:
	aV = base.I32_div_u_s(aQ-aR, L)
	j = aV
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O&1 == 0 {
		goto v
	}
	P = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 611, P, 1)
	a = m.M
	c = m.StepsLeft
	p = P
d:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	q = p
e:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	m.G0 = b + 96
	m.StepsLeft = c
	return q
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 603, A, 1)
	a = m.M
	c = m.StepsLeft
	q = A
	goto e
h:
	s = B
	goto i
j:
	t = 0
	m.StepsLeft = c - 1
	u = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	c = m.StepsLeft
	if u == t {
		q = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	q = t
	goto e
v:
	T = 0
	U = int32(uint32(O) >> 1)
	if uint32(U) < uint32(j) {
		goto w
	}
	n = j
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.StepsLeft = c - 1
	a0 = Fn6369(m, l0, N, n, aZ)
	a = m.M
	c = m.StepsLeft
	if a0 == 0 {
		p = T
		goto d
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	w = b + 40
	a1 = m.G0
	e = a1 - 16
	m.G0 = e
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if X == W {
		goto y
	}
	o = X
z:
	switch o - 2 {
	case 0:
		h = V
		goto b
	default:
	case 3:
		goto A
	case 7:
		goto B
	case 11:
		goto C
	case 15:
		goto D
	case 19:
		goto E
	case 23:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	if av&-4294967296 == -515396075520 {
		goto f
	}
	R = base.I32_wrap_i64(av)
	if R == 0 {
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(R+40))))
	if aY&8 != 0 {
		S = 602
		goto G
	}
f:
	S = 605
G:
	m.StepsLeft = c - 1
	Fn11038(m, l0, S, 0, 1)
	a = m.M
	c = m.StepsLeft
	p = 0
	goto d
l:
	G = 1
	goto m
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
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
	n = U
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if x != 0 {
		goto I
	}
	aq = ag
	ar = T
	as = r
J:
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	p = ar
	goto d
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(a4+h<<2)+876))
	if Y != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	Z = Fn5434(m, l0, o)
	a = m.M
	c = m.StepsLeft
	aa = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	if Z == 0 {
		goto L
	}
	ac = e + 12
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = 0
	m.StepsLeft = c - 1
	a7 = Fn1633(m, l0, o, base.B2i32(a6 != ad), ac, ad)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = a7
	ae = a9
	af = a8
N:
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	m.G0 = e + 16
	goto H
A:
	h = 1
	goto b
F:
	h = 6
	goto b
E:
	h = 5
	goto b
D:
	h = 4
	goto b
C:
	h = 3
	goto b
B:
	h = 2
	goto b
y:
	o = 2
	goto z
L:
	x = 0
	ae = ab
	af = aa
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	ac = e + 12
	goto M
I:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w
	ah = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	ai = 0
	y = n << 1
	if y < ai {
		goto O
	}
	aw = base.I64_extend_i32_u(y) | -541165879296
P:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+1508))
	aj = 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	al = b + 68
	am = b + 32
	m.StepsLeft = c - 1
	bf = Fn6838(m, l0, al, am, b+aj, 1)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bf != 0 {
		goto Q
	}
	ap = ai
R:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = bw
	ar = ap
	as = bv
	goto J
O:
	aw = base.I64_reinterpret_f64(base.F64_convert_i32_u(y))
	goto P
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(n) | -541165879296
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+2056))
	bm = m.G0
	an = 16
	f = bm - an
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 48
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bn
	m.StepsLeft = c - 1
	ao = Fn6838(m, l0, al, f+12, am, 1)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	m.G0 = f + an
	if ao != 0 {
		goto S
	}
T:
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	ap = ao
	goto R
S:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	*(*int64)(unsafe.Add(a, uint32(bq-16))) = bD | -498216206336
	goto T
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, w, d, x, y, z, e, f, A, B, C, D, g, E, F int64
	var h, i, G, H, j, k, I, J, l, n, K, L, o, p, N, O int64
	var q, r, P, Q, s, t, R, S, u, v, T, U int64
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18442240474082181120 < uint64(b) {
		w = b
		goto d
	}
	if b < 0 {
		goto B
	}
	w = b | int64(-9223372036854775807-1)
d:
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 18442240474082181120 < uint64(c) {
		x = c
		goto e
	}
	if c < 0 {
		x = c ^ -1
		goto e
	}
	x = c | int64(-9223372036854775807-1)
e:
	if uint64(x) <= uint64(w) {
		goto C
	}
	if 18442240474082181120 < uint64(d) {
		C = d
		goto f
	}
	if d < 0 {
		C = d ^ -1
		goto f
	}
	C = d | int64(-9223372036854775807-1)
f:
	if 18442240474082181120 < uint64(b) {
		D = b
		goto g
	}
	if b < 0 {
		D = b ^ -1
		goto g
	}
	D = b | int64(-9223372036854775807-1)
g:
	if uint64(C) < uint64(D) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 18442240474082181120 < uint64(g) {
		E = g
		goto h
	}
	if g < 0 {
		goto E
	}
	E = g | int64(-9223372036854775807-1)
h:
	if 18442240474082181120 < uint64(c) {
		F = c
		goto i
	}
	if c < 0 {
		F = c ^ -1
		goto i
	}
	F = c | int64(-9223372036854775807-1)
i:
	if uint64(F) <= uint64(E) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
F:
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
a:
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 18442240474082181120 < uint64(i) {
		G = i
		goto j
	}
	if i < 0 {
		goto G
	}
	G = i | int64(-9223372036854775807-1)
j:
	if 18442240474082181120 < uint64(h) {
		H = h
		goto k
	}
	if h < 0 {
		goto H
	}
	H = h | int64(-9223372036854775807-1)
k:
	if uint64(H) <= uint64(G) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = i
	*(*int64)(unsafe.Add(a, uint32(l3))) = h
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 18442240474082181120 < uint64(k) {
		I = k
		goto l
	}
	if k < 0 {
		goto I
	}
	I = k | int64(-9223372036854775807-1)
l:
	if 18442240474082181120 < uint64(j) {
		J = j
		goto m
	}
	if j < 0 {
		goto J
	}
	J = j | int64(-9223372036854775807-1)
m:
	if uint64(J) <= uint64(I) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18442240474082181120 < uint64(n) {
		K = n
		goto n
	}
	if n < 0 {
		goto K
	}
	K = n | int64(-9223372036854775807-1)
n:
	if 18442240474082181120 < uint64(l) {
		L = l
		goto o
	}
	if l < 0 {
		goto L
	}
	L = l | int64(-9223372036854775807-1)
o:
	if uint64(L) <= uint64(K) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
c:
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	if 18442240474082181120 < uint64(p) {
		N = p
		goto p
	}
	if p < 0 {
		goto M
	}
	N = p | int64(-9223372036854775807-1)
p:
	if 18442240474082181120 < uint64(o) {
		O = o
		goto q
	}
	if o < 0 {
		goto N
	}
	O = o | int64(-9223372036854775807-1)
q:
	if uint64(O) <= uint64(N) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	*(*int64)(unsafe.Add(a, uint32(l4))) = o
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 18442240474082181120 < uint64(r) {
		P = r
		goto r
	}
	if r < 0 {
		goto O
	}
	P = r | int64(-9223372036854775807-1)
r:
	if 18442240474082181120 < uint64(q) {
		Q = q
		goto s
	}
	if q < 0 {
		goto P
	}
	Q = q | int64(-9223372036854775807-1)
s:
	if uint64(Q) <= uint64(P) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = q
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 18442240474082181120 < uint64(t) {
		R = t
		goto t
	}
	if t < 0 {
		goto Q
	}
	R = t | int64(-9223372036854775807-1)
t:
	if 18442240474082181120 < uint64(s) {
		S = s
		goto u
	}
	if s < 0 {
		goto R
	}
	S = s | int64(-9223372036854775807-1)
u:
	if uint64(S) <= uint64(R) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18442240474082181120 < uint64(v) {
		T = v
		goto v
	}
	if v < 0 {
		goto S
	}
	T = v | int64(-9223372036854775807-1)
v:
	if 18442240474082181120 < uint64(u) {
		U = u
		goto w
	}
	if u < 0 {
		goto T
	}
	U = u | int64(-9223372036854775807-1)
w:
	if uint64(U) <= uint64(T) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
b:
	return
B:
	w = b ^ -1
	goto d
C:
	if 18442240474082181120 < uint64(d) {
		y = d
		goto x
	}
	if d < 0 {
		y = d ^ -1
		goto x
	}
	y = d | int64(-9223372036854775807-1)
x:
	if 18442240474082181120 < uint64(b) {
		z = b
		goto y
	}
	if b < 0 {
		z = b ^ -1
		goto y
	}
	z = b | int64(-9223372036854775807-1)
y:
	if uint64(z) <= uint64(y) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = b
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18442240474082181120 < uint64(f) {
		A = f
		goto z
	}
	if f < 0 {
		goto U
	}
	A = f | int64(-9223372036854775807-1)
z:
	if 18442240474082181120 < uint64(e) {
		B = e
		goto A
	}
	if e < 0 {
		B = e ^ -1
		goto A
	}
	B = e | int64(-9223372036854775807-1)
A:
	if uint64(B) <= uint64(A) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	goto a
U:
	A = f ^ -1
	goto z
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto F
E:
	E = g ^ -1
	goto h
G:
	G = i ^ -1
	goto j
H:
	H = h ^ -1
	goto k
I:
	I = k ^ -1
	goto l
J:
	J = j ^ -1
	goto m
K:
	K = n ^ -1
	goto n
L:
	L = l ^ -1
	goto o
M:
	N = p ^ -1
	goto p
N:
	O = o ^ -1
	goto q
O:
	P = r ^ -1
	goto r
P:
	Q = q ^ -1
	goto s
Q:
	R = t ^ -1
	goto t
R:
	S = s ^ -1
	goto u
S:
	T = v ^ -1
	goto v
T:
	U = u ^ -1
	goto w
}
func Fn6534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, F, n, aB, b, q, aC, aD, i, G, aE, H, aF, aG, aH, aI int32
	var aJ, aK, d, u, aL, I, aM, J, K, aN, aO, L, N, aP, aQ, o int32
	var h, O, aR, P, aS, Q, R, aT, aU, aV, aW, r, aX, aY, aZ, j int32
	var S, a0, T, a1, a2, a3, a4, a5, a6, e, v, a7, U, a8, V, W int32
	var a9, ba, X, Y, bb, bc, p, k, bd, be, bf, w, bg, Z, x, bh int32
	var aa, bi, bj, y, ab, bk, bl, bm, bn, ac, ad, bo, ae, af, ag, bp int32
	var ah, ai, bq, f, br, aj, bs, bt, s, bu, ak, bv, bw, z, bx, by int32
	var al, bz, am, an, bA, bB, A, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, B, bT, bU, bV, bW, C, bX, bY int32
	var ao, bZ, g, b0, ap, aq, b1, b2, ar, D, as, b3, at, b4, b5, b6 int32
	var b7, l, au, av, aw int32
	var ax, b8, t, b9, ay, ca, cb, az, E int64
	aA = m.G0
	F = 16
	n = aA - F
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2 + F
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(base.B2i32(ax == -506806140923))
	if ax&-4294967296 == -498216206336 {
		goto k
	}
	ao = n + 4
	bZ = m.G0
	g = bZ - 32
	m.G0 = g
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = b0 - 16
	az = *(*int64)(unsafe.Add(a, uint32(ap)))
	if az&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	D = Fn6416(m, l0, 1, ap, 25355324)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, g+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = g + 32
	aw = 0
n:
	m.G0 = n + 16
	m.StepsLeft = c
	return aw
k:
	aB = m.G0
	b = aB - 128
	m.G0 = b
	q = n + 4
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	i = aD
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aE&48 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aF != 25437567 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+672))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aH == aJ {
		goto r
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aK != 0 {
		o = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if d == 0 {
		o = d
		goto b
	}
	u = d & -1048576
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if aL != 0 {
		o = d
		goto b
	}
	I = u - -64
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(d)>>6)&16380-256)))))
	J = int32(uint32(d) >> 3)
	if int32(uint32(aM)>>(uint(J)%32))&1 != 0 {
		o = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if aN != 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aO == 1 {
		o = d
		goto b
	}
	L = 1
	N = J&131071 + L
	aP = 0
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aQ)>>(uint(N)%32))&L == aP {
		o = d
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	o = d
b:
	h = o
d:
	if h != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if h == 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(25511696 <= uint32(R))&base.B2i32(uint32(R) < 25512032) == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+296))
	r = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if r == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 25488168 {
		w = r
		goto h
	}
	j = r
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if a0&48 != 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if a1 != 25437567 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+672))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a3 == a5 {
		goto A
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if a6 != 0 {
		p = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		p = e
		goto c
	}
	v = e & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a7 != 0 {
		p = e
		goto c
	}
	U = v - -64
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(e)>>6)&16380-256)))))
	V = int32(uint32(e) >> 3)
	if int32(uint32(a8)>>(uint(V)%32))&1 != 0 {
		p = e
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if a9 != 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if ba == 1 {
		p = e
		goto c
	}
	X = 1
	Y = V&131071 + X
	bb = 0
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(bc)>>(uint(Y)%32))&X == bb {
		p = e
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	p = e
c:
	k = p
e:
	if k != 0 {
		goto C
	}
D:
	if k == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 25488168 {
		w = r
		goto h
	}
g:
	w = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	Z = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	aa = b + 100
	m.StepsLeft = c - 1
	bi = Fn5629(m, l0, aW, b+112, aa)
	a = m.M
	c = m.StepsLeft
	if bi == x {
		B = x
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = bj
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if ab != 0 {
		y = ab
		goto E
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))))
	if bk == 1 {
		goto F
	}
G:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+100)))
	*(*int64)(unsafe.Add(a, uint32(bS-16))) = cb | -489626271744
	B = 1
i:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	C = B
j:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	m.G0 = b + 128
	aw = C
	goto n
p:
	h = i
	goto d
q:
	h = i
	goto d
r:
	h = i
	goto d
s:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	h = d
	goto d
t:
	if i != h {
		i = h
		goto o
	}
	goto u
v:
	P = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, P, 1)
	a = m.M
	c = m.StepsLeft
	C = P
	goto j
w:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(aT-16))) = b8 | -489626271744
	C = 1
	goto j
y:
	k = j
	goto e
z:
	k = j
	goto e
A:
	k = j
	goto e
B:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	k = e
	goto e
C:
	if j != k {
		j = k
		goto x
	}
	goto D
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[6])))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	t = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362008
	ac = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + ac
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + ae
	af = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	ag = bm + 504
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = 8
	ai = 32
	bq = m.G0
	f = bq - ai
	m.G0 = f
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + ah
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+ac)))
	s = *(*int32)(unsafe.Add(a, uint32(bt)+844))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = c - 1
	Fn6985(m, f+ae, s, l0, bu)
	a = m.M
	c = m.StepsLeft
	ak = f + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bv != 0 {
		goto H
	}
	an = 0
	m.StepsLeft = c - 1
	bA = Fn6640(m, l0, aj+72, ag, ak)
	a = m.M
	c = m.StepsLeft
	if bA == an {
		A = an
		goto I
	}
J:
	m.StepsLeft = c - 1
	bB = Fn5157(m, l0, ak, bp-ah, b+40, b+ai, 0)
	a = m.M
	c = m.StepsLeft
	A = bB
I:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	m.G0 = f + 32
	if A != 0 {
		goto K
	}
L:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	B = A
	goto i
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(ay)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	m.StepsLeft = c - 1
	bL = Fn5956(m, l0, b+20, aa)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	goto G
H:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	z = int32(uint32(bw) >> 8)
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	al = int32(uint32(by)>>6) & 31
	if uint32(z) < uint32(al) {
		goto N
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	am = bz + (z-al)<<3
O:
	b9 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b9
	goto J
N:
	am = s + z<<3 + 16
	goto O
K:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if ay&-4294967296 == -489626271744 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(bF)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(bE-16))) = ca | -489626271744
	goto L
P:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	m.StepsLeft = c - 1
	as = Fn5683(m, l0, aq, g+28)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		goto Q
	}
R:
	au = *(*int32)(unsafe.Add(a, uint32(g)+28))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = av
	if au == av {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
	goto f
l:
	aq = base.I32_wrap_i64(az)
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	if base.B2i32(ar == 25515568)|base.B2i32(ar == 25515592) != 0 {
		goto P
	}
	goto m
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	E = *(*int64)(unsafe.Add(a, uint32(b3-8)))
	if 18446743528248705024 <= uint64(E) {
		goto S
	}
	at = 0
T:
	switch at {
	case 0, 2:
		l = 8463970
		goto a
	default:
	case 4:
		goto U
	case 6:
		goto V
	case 8:
		goto W
	case 10:
		goto X
	case 12:
		goto Y
	case 13:
		goto Z
	case 14:
		goto aa
	case 15:
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, g)
	a = m.M
	c = m.StepsLeft
	goto R
W:
	l = 8477382
	goto a
X:
	l = 8534366
	goto a
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	l = b7
	goto a
Z:
	l = 8411591
	goto a
ab:
	l = 8479425
	goto a
aa:
	l = 8493787
	goto a
U:
	l = 8480040
	goto a
V:
	l = 8529440
	goto a
S:
	at = base.I32_wrap_i64(int64(uint64(E)>>32)) & 15
	goto T
}
func Fn6612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, aL, i, C, b5, b6, b7, b8, b9, aM, l, aN, ca, cb, cc, O int32
	var cd, aO, ce, cf, cg, ch, ci, cj, ck, cl, r, D, aP, s, E, cm int32
	var P, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, c, aQ, n, aR, cx int32
	var cy, aS, Q, R, S, aT, cz, cA, cB, cC, cD, t, aU, u, F, cE int32
	var T, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, d, aV, o, aW, cP int32
	var cQ, aX, U, V, W, aY, cR, cS, cT, cU, cV, v, aZ, w, G, cW int32
	var X, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, e, a0, p, a1, c7 int32
	var c8, a2, Y, Z, aa, a3, c9, da, db, dc, dd, x, a4, y, H, de int32
	var ab, df, dg, dh, di, dj, dk, dl, dm, dn, do, f, a5, q, a6, dp int32
	var dq, a7, ac, ad, ae, a8, dr, ds, dt, du, dv, dw, dx, dy, j, dz int32
	var dA, dB, dC, a9, ba, dD, dE, I, bb, dF, g, J, dG, bc, dH, dI int32
	var dJ, dK, dL, bd, dM, be, bf, bg, dN, dO, bh, dP, bi, bj, af, ag int32
	var dQ, h, dR, bk, ah, bl, bm, bn, ai, dS, dT, bo, dU, dV, bp, dW int32
	var dX, dY, dZ, bq, aj, d0, d1, d2, br, z, d3, ak, d4, A, bs, bt int32
	var bu, al, bv, am, bw, K, an, ao, ap, aq, d5, bx, by, ar, bz, as int32
	var bA, bB, at, au, av, bC, d6, aw, bD, ax, bE, ay, az, aA, bF, bG int32
	var k, aB, d7, bH, d8, bI, aC, d9, ea, bJ, bK, eb, ec, bL, ed, bM int32
	var bN, ee, ef, bO, eg, eh, ei, aD, ej, L, bP, ek, el, bQ, em, bR int32
	var bS, bT, en, eo, aE, aF, B, N, ep, aG, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, bU, bV int32
	var bW, eB, bX, bY, aH, bZ, aI, b0, aJ, b1, aK, b2, b3 int64
	_ = d0
	b4 = m.G0
	aL = 16
	i = b4 - aL
	m.G0 = i
	bW = *(*int64)(unsafe.Add(a, uint32(l0+aL)))
	if bW&-4294967296 != -498216206336 {
		goto n
	}
	C = base.I32_wrap_i64(bW)
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 25377344 {
		goto n
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(C+60))))
	if eB<<32 == -523986010112 {
		goto y
	}
z:
	aM = C + 16
	bX = *(*int64)(unsafe.Add(a, uint32(aM)))
	if uint64(bX) < 18446743571198377984 {
		goto f
	}
	l = base.I32_wrap_i64(bX)
	aN = l & -1048576
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ca != 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)+8))))
	if cc == 0 {
		goto f
	}
	O = l & -1048576
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cd)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)+32))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if ce == 1 {
		goto A
	}
B:
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cj, l, cl)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(aM))) = -523986010112
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -532575944704
	r = 0
	D = i + 8
	aP = l0 + 16
	bY = *(*int64)(unsafe.Add(a, uint32(aP)))
	if uint64(bY) < 18446743571198377984 {
		goto g
	}
	s = base.I32_wrap_i64(bY)
	E = s & -1048576
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	if cm != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if cn == 0 {
		goto g
	}
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(co)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto g
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if cp == 1 {
		goto C
	}
D:
	cu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cu, s, cw)
	a = m.M
	b = m.StepsLeft
g:
	aH = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = aH
	if uint64(aH) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aH)&-1048576)))
	if c == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aQ != l0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(r) < uint32(n) {
		goto E
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aS = cy + n
	if uint32(aS) < uint32(r) {
		goto o
	}
	Q = 1
	R = aS
F:
	if uint32(r) < uint32(n) {
		goto G
	}
	S = n
H:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = S
	if uint32(Q) < uint32(R) {
		goto I
	}
	aT = Q
J:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aT - S
K:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -532575944704
	t = 1
	aU = l0 + 24
	bZ = *(*int64)(unsafe.Add(a, uint32(aU)))
	if uint64(bZ) < 18446743571198377984 {
		goto h
	}
	u = base.I32_wrap_i64(bZ)
	F = u & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if cE != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if cF == 0 {
		goto h
	}
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(cG)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto h
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if cH == 1 {
		goto L
	}
M:
	cM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cM, u, cO)
	a = m.M
	b = m.StepsLeft
h:
	aI = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = aI
	if uint64(aI) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aI)&-1048576)))
	if d == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aV != l0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(t) < uint32(o) {
		goto N
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aX = cQ + o
	if uint32(aX) < uint32(t) {
		goto p
	}
	U = 2
	V = aX
O:
	if uint32(t) < uint32(o) {
		goto P
	}
	W = o
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = W
	if uint32(U) < uint32(V) {
		goto R
	}
	aY = U
S:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aY - W
T:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -532575944704
	v = 2
	aZ = l0 + 32
	b0 = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if uint64(b0) < 18446743571198377984 {
		goto i
	}
	w = base.I32_wrap_i64(b0)
	G = w & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if cW != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if cX == 0 {
		goto i
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cY)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto i
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if cZ == 1 {
		goto U
	}
V:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, c4, w, c6)
	a = m.M
	b = m.StepsLeft
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aJ
	if uint64(aJ) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ)&-1048576)))
	if e == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if a0 != l0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(v) < uint32(p) {
		goto W
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a2 = c8 + p
	if uint32(a2) < uint32(v) {
		goto q
	}
	Y = 3
	Z = a2
X:
	if uint32(v) < uint32(p) {
		goto Y
	}
	aa = p
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aa
	if uint32(Y) < uint32(Z) {
		goto aa
	}
	a3 = Y
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = a3 - aa
ac:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -532575944704
	x = 3
	a4 = l0 + 40
	b1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	if uint64(b1) < 18446743571198377984 {
		goto j
	}
	y = base.I32_wrap_i64(b1)
	H = y & -1048576
	de = *(*int32)(unsafe.Add(a, uint32(H)))
	if de != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+32))
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)+8))))
	if df == 0 {
		goto j
	}
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(dg)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if dh == 1 {
		goto ad
	}
ae:
	dm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	do = *(*int32)(unsafe.Add(a, uint32(dn<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, dm, y, do)
	a = m.M
	b = m.StepsLeft
j:
	aK = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = aK
	if uint64(aK) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aK)&-1048576)))
	if f == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if a5 != l0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(x) < uint32(q) {
		goto af
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a7 = dq + q
	if uint32(a7) < uint32(x) {
		goto r
	}
	ac = 4
	ad = a7
ag:
	if uint32(x) < uint32(q) {
		goto ah
	}
	ae = q
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ae
	if uint32(ac) < uint32(ad) {
		goto aj
	}
	a8 = ac
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a8 - ae
al:
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = -532575944704
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+832)))
	if dx&1 != 0 {
		goto am
	}
an:
	m.G0 = i + 16
	m.StepsLeft = b
	return
y:
	b8 = *(*int32)(unsafe.Add(a, uint32(C+48)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if b9&254 != 6 {
		goto n
	}
	goto z
A:
	cf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+68))
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch+172)))
	if cg != ci {
		goto f
	}
	goto B
C:
	cq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+68))
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs+172)))
	if cr != ct {
		goto g
	}
	goto D
ao:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto K
o:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if cz != 1 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if cA != 0 {
		goto a
	}
	if aQ != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l0
	cC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(cC) < uint32(cD) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	aR = 1
	if uint32(aR) < uint32(n) {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Q = aR
	R = cx + n
	goto F
G:
	S = r
	goto H
I:
	aT = R
	goto J
ap:
	m.StepsLeft = b - 1
	cB = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto ao
	}
	goto aq
L:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+68))
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK+172)))
	if cJ != cL {
		goto h
	}
	goto M
ar:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto T
p:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if cR != 1 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if cS != 0 {
		goto b
	}
	if aV != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l0
	cU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(cU) < uint32(cV) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	aW = 2
	if uint32(aW) < uint32(o) {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+196))
	U = aW
	V = cP + o
	goto O
P:
	W = t
	goto Q
R:
	aY = V
	goto S
as:
	m.StepsLeft = b - 1
	cT = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		goto ar
	}
	goto at
U:
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+68))
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	if c1 != c3 {
		goto i
	}
	goto V
au:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ac
q:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if c9 != 1 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if da != 0 {
		goto c
	}
	if a0 != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l0
	dc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(dc) < uint32(dd) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
W:
	a1 = 3
	if uint32(a1) < uint32(p) {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Y = a1
	Z = c7 + p
	goto X
Y:
	aa = v
	goto Z
aa:
	a3 = Z
	goto ab
av:
	m.StepsLeft = b - 1
	db = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto au
	}
	goto aw
ad:
	di = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+68))
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk+172)))
	if dj != dl {
		goto j
	}
	goto ae
ax:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto al
r:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dr != 1 {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if ds != 0 {
		goto d
	}
	if a5 != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = l0
	du = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(du) < uint32(dv) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
af:
	a6 = 4
	if uint32(a6) < uint32(q) {
		goto r
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ac = a6
	ad = dp + q
	goto ag
ah:
	ae = x
	goto ai
aj:
	a8 = ad
	goto ak
ay:
	m.StepsLeft = b - 1
	dt = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto ax
	}
	goto az
am:
	dy = m.G0
	j = dy - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+824))
	if ba != 0 {
		goto aA
	}
aB:
	m.G0 = j + 16
	goto an
aA:
	dD = *(*int32)(unsafe.Add(a, uint32(a9)+820))
	dE = m.G1
	I = dD
	bb = ba << 3
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	g = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if g == 0 {
		goto e
	}
	J = g & -1048576
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if dG != 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if dH != 0 {
		goto aD
	}
	bd = J - -64
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd+int32(uint32(g)>>6)&16380-256)))))
	be = int32(uint32(g) >> 3)
	if int32(uint32(dM)>>(uint(be)%32))&1 != 0 {
		goto e
	}
	bf = 1
	bg = be&131071 + bf
	dN = 0
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd+int32(uint32(bg)>>3)&32764-256)))))
	if int32(uint32(dO)>>(uint(bg)%32))&bf == dN {
		goto e
	}
	bh = 7
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(dP<<2)+uint32(_consts[7])))
	if uint32(bh) <= uint32(bi) {
		goto aE
	}
	bj = bi
aF:
	af = g | bj
	ag = 0
	dQ = m.G0
	h = dQ - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ag)
	dR = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dR+172)))
	if bk != 0 {
		goto aG
	}
	bn = ag
aH:
	ai = af & -1048576
	dS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dS == 0 {
		goto aI
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af&-8-8)))
	bo = dT & -4
aJ:
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if dV != 1 {
		goto aK
	}
	bq = bn
aL:
	if bq == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj == 0 {
		goto t
	}
	d0 = 8
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	d2 = d1 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aj)+8)), uint32(d2))
t:
	m.G0 = h + 16
e:
	z = j + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = d3 + 232
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if d4 == 0 {
		goto aM
	}
	A = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+40)))
	bt = 32 - bs
	if A != 0 {
		goto aN
	}
	bu = 0
aO:
	al = A + bu<<2
	bv = -2
	am = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bw = am * -480352335
	if uint32(bw) <= 1 {
		goto aP
	}
	K = bw & bv
aQ:
	an = int32(uint32(K) >> (uint(bs) % 32))
	ao = al + an<<3
	ap = A + an<<2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		ay = ao
		az = ap
		goto u
	}
	if K == aq&-2 {
		goto aR
	}
aS:
	bx = -1
	by = int32(int64(bx<<(uint(bt)%32)) ^ int64(bx))
	ar = by & (an + 1)
	bz = al + ar<<3
	as = A + ar<<2
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if bA == 0 {
		ay = bz
		az = as
		goto u
	}
	bB = ar
	at = 2
	au = bz
	av = bA
	bC = as
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == av&-2 {
		goto aU
	}
aV:
	aw = (bB + at) & by
	bD = al + aw<<3
	ax = A + aw<<2
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bE != 0 {
		bB = aw
		at = at + 1
		au = bD
		av = bE
		bC = ax
		goto aT
	}
	ay = bD
	az = ax
u:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
s:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bO == 0 {
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if uint32(eh) < 2 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	L = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	bP = L & -1048576
	ek = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	if el != 4 {
		goto v
	}
	bQ = bP - -64
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ+int32(uint32(L)>>6)&16380-256)))))
	bR = int32(uint32(L) >> 3)
	if int32(uint32(em)>>(uint(bR)%32))&1 != 0 {
		goto v
	}
	bS = 1
	bT = bR&131071 + bS
	en = 0
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ+int32(uint32(bT)>>3)&32764-256)))))
	if int32(uint32(eo)>>(uint(bT)%32))&bS == en {
		goto k
	}
v:
	aE = aD + 40
	b2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	if b2&-4294967296 == -523986010112 {
		goto k
	}
	aF = base.I32_wrap_i64(b2)
	if aF == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2455(m, L)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int64)(unsafe.Add(a, uint32(aE)))
	if uint64(b3) < 18446743571198377984 {
		goto l
	}
	B = base.I32_wrap_i64(b3)
	N = B & -1048576
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if ep != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(N)+32))
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if eq == 0 {
		goto l
	}
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(er)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto l
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if es == 1 {
		goto aW
	}
w:
	ew = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ew, B, ey)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(aE))) = -523986010112
	ez = *(*int32)(unsafe.Add(a, uint32(aF)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+16))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32, int32, int32))(m, aF, ei+840, aD)
	a = m.M
	b = m.StepsLeft
k:
	bU = 8
	bV = bb - bU
	if bV != 0 {
		I = I + bU
		bb = bV
		goto aC
	}
	goto aB
aD:
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(dI)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, dJ, g, dL)
	a = m.M
	b = m.StepsLeft
	goto e
aE:
	bj = bh
	goto aF
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	if ah != 0 {
		goto aX
	}
aY:
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bm)
	bn = bm
	goto aH
aX:
	bl = 0
	m.StepsLeft = b - 1
	Fn1154(m, ah, 8495374, bl, h+8, 31, bl)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	br = 0
	m.StepsLeft = b - 1
	Fn10874(m, br, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bo = ai + 32
	goto aJ
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bp)+3444))
	if dW == 0 {
		goto aZ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bp)+3440))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.StepsLeft = b - 1
	Fn3524(m, dY, af)
	a = m.M
	b = m.StepsLeft
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bq = dZ
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto s
aN:
	bu = int32(1) << (uint(bt) % 32)
	goto aO
aP:
	K = bv
	goto aQ
x:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if uint32(bF) < 2 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = k & -1048576
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if d7 != 0 {
		goto m
	}
	bH = aB - -64
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bH+int32(uint32(k)>>6)&16380-256)))))
	bI = int32(uint32(k) >> 3)
	if int32(uint32(d8)>>(uint(bI)%32))&1 != 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if d9 != 0 {
		goto a0
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if ed == 1 {
		goto m
	}
	bM = 1
	bN = bI&131071 + bM
	ee = 0
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bH+int32(uint32(bN)>>3)&32764-256)))))
	if int32(uint32(ef)>>(uint(bN)%32))&bM == ee {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3593(m, k)
	a = m.M
	b = m.StepsLeft
m:
	goto s
aR:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if d5 == am {
		aA = ao
		bF = aq
		bG = ap
		goto x
	}
	goto aS
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if d6 == am {
		aA = au
		bF = av
		bG = bC
		goto x
	}
	goto aV
a0:
	ea = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bJ = 7
	bK = k & bJ
	if bK == bJ {
		goto a1
	}
	bL = bK
a2:
	m.StepsLeft = b - 1
	Fn3508(m, ea, k&-8, bL)
	a = m.M
	b = m.StepsLeft
	goto s
a1:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb<<2)+uint32(_consts[7])))
	bL = ec
	goto a2
aW:
	et = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+68))
	ev = *(*int32)(unsafe.Add(a, uint32(dE+172)))
	if eu != ev {
		goto l
	}
	goto w
	goto w
}
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, b, n, X, h, Y, bh, bi, Z, aa, bj, w, ab, i, x, bk int32
	var d, ac, ad, ae, o, af, ag, y, bl, bm, ah, ai, z, A, B, aj int32
	var ak, bn, C, j, D, al, p, am, an, E, bo, bp, ao, ap, aq, bq int32
	var br, bs, ar, bt, as, bu, bv, at, bw, F, au, av, aw, bx, by, ax int32
	var ay, az, bz, aA, aB, q, aC, aD, aE, aF, G, aG, aH, H, aI, I int32
	var J, aJ, bA, aK, K, aL, L, bB, bC, aM, aN, bD, bE, aO, aP, bF int32
	var N, aQ, aR, aS, bG, bH, aT, aU, aV, bI, aW, aX, r, aY, aZ, a0 int32
	var a1, O, a2, a3, P, a4, Q, R, a5, bJ, a6, S, a7, k, bK, bL int32
	var bM, bN, s, t, T, bO, f, a8, bP, bQ, bR, bS, a9, ba, bT, bb int32
	var l, bU, bc, bV, g, bd, bW, bX, bY, be, bZ, b0, e int32
	var bf, b1, b2, b3, U, V, b4, b5, u, v, b6, W int64
	bg = m.G0
	b = bg - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = l0 + 24
	X = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = h & 7
	if Y != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = 192
	if bi&Z == Z {
		goto l
	}
	aa = 20
m:
	bj = *(*int32)(unsafe.Add(a, uint32(h+aa)))
	w = bj
c:
	ab = w * -1640531527
	if uint32(ab) <= 1 {
		goto n
	}
	i = ab & -2
o:
	x = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if x == 0 {
		goto p
	}
	bk = m.G0
	d = bk - 16
	bf = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ac = base.I32_wrap_i64(bf) & 255
	ad = int32(uint32(i) >> (uint(ac) % 32))
	ae = 2
	o = x + ad<<(uint(ae)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	af = 32 - ac
	ag = o + int32(1)<<(uint(af)%32)<<(uint(ae)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		goto q
	}
	if y&-2 != i {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bl != h {
		goto d
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	W = b2
e:
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 0 {
		goto s
	}
t:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bt&48 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bu != 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if at == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bw == 0 {
		goto g
	}
f:
	F = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(au) < 2 {
		e = F
		goto a
	}
	av = l0 + 40
	if ap == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if bB == 1 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	aO = 32 - bE
	aP = int32(1) << (uint(aO) % 32)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bF != 0 {
		goto w
	}
	N = 0
x:
	if uint32(aN+bD) < uint32(int32(uint32(N*3)>>2)) {
		k = L
		goto b
	}
	aQ = 2
	if uint32(aN) < uint32(int32(uint32(N)>>(uint(aQ)%32))) {
		goto y
	}
	aR = aP
z:
	aS = 1
	m.StepsLeft = c - 1
	bG = Fn1442(m, av, aR, aS)
	a = m.M
	c = m.StepsLeft
	switch bG - aS {
	case 0:
		goto A
	case 1:
		e = F
		goto a
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = bH
b:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bN + 1
g:
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2|t&16 == 0 {
		e = s
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T&7 == 4 {
		goto B
	}
	if t&64 != 0 {
		e = s
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a8 == bP {
		goto C
	}
	a9 = a8
	ba = T
D:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = 2
	*(*int32)(unsafe.Add(a, uint32(bT+a9<<(uint(bb)%32)))) = ba
	l = 1
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bU + l
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bc == bb {
		e = l
		goto a
	}
	if uint32(l3) <= 3221225471 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	e = l
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
k:
	if Y != 4 {
		w = h * -1640531527
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h^4)+8))
	w = bh
	goto c
l:
	aa = 28
	goto m
n:
	i = -2
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	goto r
q:
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	W = b1
	goto e
d:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bm)
	ah = -1
	b3 = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = o
	z = y
	A = x
	B = 1
	aj = ad
	ak = 0
	U = bf
	V = b3
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak != 0 {
		C = d
		j = A
		u = U
		v = V
		D = 1
		goto i
	}
	if z == 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = z | 1
	b5 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+32))
	C = d + 8
	j = bn
	u = b5
	v = V
	D = 0
i:
	al = (B + aj) & int32(int64(ah<<(uint(af)%32))^int64(ah))
	p = j + al<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	if j != 0 {
		goto I
	}
	am = 0
J:
	an = p + am<<2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E != 0 {
		goto K
	}
	ao = C
L:
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	b6 = *(*int64)(unsafe.Add(a, uint32(ao)))
	W = b6
	goto e
H:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = d
	j = A
	u = U
	v = b4
	D = 1
	goto i
I:
	am = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto J
j:
	ai = p
	z = E
	A = j
	B = B + 1
	aj = al
	ak = D
	U = u
	V = v
	goto G
K:
	if E&-2 != i {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	if bo != bp {
		goto j
	}
	ao = d + 8
	goto L
s:
	aq = 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(aq) < uint32(br) {
		e = aq
		goto a
	}
	goto t
u:
	aw = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	m.StepsLeft = c - 1
	by = Fn1442(m, av, aw<<(uint(32-bx)%32), aw)
	a = m.M
	c = m.StepsLeft
	if by == 2 {
		e = F
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	ay = 32 - ax
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = int32(uint32(bz) >> (uint(ax) % 32))
	aB = 2
	q = az + aA<<(uint(aB)%32)
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aC) < uint32(aB) {
		goto M
	}
	aE = -1
	aF = q
	G = 1
	aG = aA
	aH = aC
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH | H
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = (G + aG) & int32(int64(aE<<(uint(ay)%32))^int64(aE))
	J = aI + I<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(H) < uint32(aJ) {
		aF = J
		G = G + H
		aG = I
		aH = aJ
		goto N
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	aK = 2
	K = J
	aL = aI + int32(1)<<(uint(32-bA)%32)<<(uint(aK)%32) + I<<(uint(aK)%32)
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	k = K
	goto b
M:
	if az != 0 {
		goto P
	}
	aD = 0
Q:
	K = q
	aL = q + aD<<2
	goto O
P:
	aD = int32(1) << (uint(ay) % 32)
	goto Q
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bC - aM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au | aM
	k = L
	goto b
w:
	N = aP
	goto x
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	aU = 32 - aT
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = int32(uint32(bI) >> (uint(aT) % 32))
	aX = 2
	r = aV + aW<<(uint(aX)%32)
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aY) < uint32(aX) {
		goto R
	}
	a0 = -1
	a1 = r
	O = 1
	a2 = aW
	a3 = aY
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 | P
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = (O + a2) & int32(int64(a0<<(uint(aU)%32))^int64(a0))
	R = a4 + Q<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(a5) {
		a1 = R
		O = O + P
		a2 = Q
		a3 = a5
		goto S
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	a6 = 2
	S = R
	a7 = a4 + int32(1)<<(uint(32-bJ)%32)<<(uint(a6)%32) + Q<<(uint(a6)%32)
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	k = S
	goto b
y:
	aR = aQ << (uint(aO) % 32)
	goto z
R:
	if aV != 0 {
		goto U
	}
	aZ = 0
V:
	S = r
	a7 = r + aZ<<2
	goto T
U:
	aZ = int32(1) << (uint(aU) % 32)
	goto V
B:
	if t&32 == 0 {
		e = s
		goto a
	}
	if t&4 != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T&-8)+4))
	if bO != -3 {
		goto h
	}
	e = s
	goto a
C:
	m.StepsLeft = c - 1
	bQ = Fn1084(m, f, 1)
	a = m.M
	c = m.StepsLeft
	if bQ != 0 {
		bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
		a9 = bS
		ba = bR
		goto D
	}
	e = 0
	goto a
W:
	if bc != 1 {
		e = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bd == bW {
		goto X
	}
	be = bd
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+be<<2))) = l3
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b0 + 1
	e = l
	goto a
E:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if bV&1 == 0 {
		goto W
	}
	goto F
X:
	m.StepsLeft = c - 1
	bX = Fn11120(m, g, 16)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
		be = bY
		goto Y
	}
	e = 0
	goto a
}
func Fn7120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var bX uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, bY, d, bZ, b0, q, L, g, N, r, b1, bj, O, b2, ax, P int32
	var s, t, u, b3, b4, ay, az, Q, R, b5, aA, S, v, aB, aC, b6 int32
	var b7, aD, aE, bk, b8, b9, bl, ca, aF, T, h, w, cb, cc, cd, bm int32
	var U, ce, aG, V, x, f, W, cf, cg, aH, aI, ch, ci, X, aJ, e int32
	var cj, Y, ck, aK, Z, c, aa, cl, aL, aM, y, i, z, cm, A, bn int32
	var bo, ab, bp, ac, aN, bq, br, aO, cn, bs, bt, bu, bv, ad, aP, aQ int32
	var co, bw, bx, by, bz, cp, ae, cq, cr, j, k, bA, bB, bC, bD, cs int32
	var ct, cu, cv, cw, cx, aR, bE, aS, l, bF, af, B, cy, bG, ag, cz int32
	var aT, ah, C, D, E, cA, cB, aU, aV, ai, aj, cC, aW, ak, F, aX int32
	var aY, cD, cE, aZ, a0, bH, cF, cG, bI, cH, a1, al, bJ, cI, cJ, cK int32
	var n, bK, am, G, cL, bL, an, cM, a2, ao, H, I, J, cN, cO, a3 int32
	var a4, ap, aq, cP, a5, ar, K, a6, a7, cQ, cR, a8, a9, bM, cS, cT int32
	var bN, cU, ba, bO, cV, bb, o, cW, bc, as, cX, bd, at, p, bP, be int32
	var cY, cZ, bf, bg, c0, c1, bQ, bh, c2, bR, bS, bT, bU, c3, c4, c5 int32
	var bV, c6, au, c7, c8, av, c9, da, aw, db int32
	var bW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = b1, b8, ca, cd, ch, ci, cl, cy, cF, cH, cL, cS, cU
	bi = 0
	bY = m.G0
	d = bY - 32
	m.G0 = d
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bZ
	if l2 == bi {
		goto l
	}
	q = l2
m:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bW
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(L)
	g = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	N = d + 8
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[71]))))
	if r != 0 {
		goto n
	}
	bl = 0
o:
	aF = bl
p:
	if aF == 0 {
		al = q
		goto c
	}
	T = q
	h = g
	w = aF
q:
	bX++
	if bX&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+24)))
	if uint32((cc-1)&255) < 2 {
		al = T
		goto c
	}
	cd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+280)), base.Ui32(int32(1))))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+276))))
	U = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if U != 0 {
		goto r
	}
s:
	ch = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+280)), base.Ui32(int32(1))))
b:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	l = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bF
	af = d + 8
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[71]))))
	if B != 0 {
		goto t
	}
	bI = 0
u:
	a1 = bI
v:
	if a1 != 0 {
		T = aS
		h = l
		w = a1
		goto q
	}
	al = aS
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bJ
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	if cI == 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if cJ != cK&-2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bK
	am = d + 12
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[71]))))
	if G != 0 {
		goto w
	}
	bN = 0
x:
	ba = bN
y:
	if ba == 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bO == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(cV)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bb
	if bb != ba {
		goto B
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	if o == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb+292)))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+100))
	if as != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8592768
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = b0 & -2
	goto m
F:
	da = m.G0
	aw = da - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	m.StepsLeft = b - 1
	db = Fn10873(m, 8584077, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = db
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607344
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602016
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602827
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c8 = m.G0
	av = c8 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	m.StepsLeft = b - 1
	c9 = Fn10873(m, 8584077, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = c9
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c6 = m.G0
	au = c6 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	m.StepsLeft = b - 1
	c7 = Fn10873(m, 8584077, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = c7
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(int32(1))))
	aF = 0
	goto p
I:
	m.StepsLeft = b - 1
	Fn10874(m, v, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn10874(m, s, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(int32(1))))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+52))))
	O = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if O != 0 {
		goto K
	}
L:
	if N != 0 {
		goto M
	}
	goto f
N:
	if N != 0 {
		goto O
	}
P:
	b8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(int32(1))))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = b9
	goto o
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	ax = O
	P = L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(ax-P)>>1) + P
	if uint32(O) <= uint32(s) {
		goto J
	}
	t = *(*int32)(unsafe.Add(a, uint32(b2+s<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b3 = base.B2i32(uint32(g) < uint32(u))
	if b3 == 0 {
		goto R
	}
S:
	if uint32(g) < uint32(u) {
		goto T
	}
	ay = ax
U:
	if uint32(g) < uint32(u) {
		goto V
	}
	az = s + 1
W:
	if ay != az {
		ax = ay
		P = az
		goto Q
	}
	goto L
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(g) < uint32(u+b4) {
		goto N
	}
	goto S
T:
	ay = s
	goto U
V:
	az = P
	goto W
M:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	goto f
O:
	Q = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if Q != 0 {
		goto X
	}
Y:
	bk = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	goto P
X:
	R = g - u
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+72))
	aA = Q
	S = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(uint32(aA-S)>>1) + S
	if uint32(Q) <= uint32(v) {
		goto I
	}
	aB = b5 + v*28
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	b6 = base.B2i32(uint32(R) < uint32(aC))
	if b6 == 0 {
		goto ab
	}
ac:
	if uint32(R) < uint32(aC) {
		goto ad
	}
	aD = aA
ae:
	if uint32(R) < uint32(aC) {
		goto af
	}
	aE = v + 1
ag:
	if aD != aE {
		aA = aD
		S = aE
		goto aa
	}
	goto Y
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(R) < uint32(b7) {
		bk = aB
		goto Z
	}
	goto ac
ad:
	aD = v
	goto ae
af:
	aE = S
	goto ag
ah:
	ci = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+280)), base.Ui32(int32(1))))
	X = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if X == 0 {
		goto b
	}
	aJ = f + 84
	e = f + 104
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = h - cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+128))
	aK = X
	Z = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(uint32(aK-Z)>>1) + Z
	if uint32(X) <= uint32(c) {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(ck+c<<2)))
	if aa != Y {
		goto aj
	}
	y = d + 12
	i = 0
	z = -1
	cm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if cm == i {
		j = z
		k = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bn = -2
	bo = c * -1640531527
	if uint32(bo) <= 1 {
		goto ak
	}
	ab = bo & bn
al:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	ac = int32(uint32(ab) >> (uint(bp) % 32))
	aN = *(*int32)(unsafe.Add(a, uint32(A+ac<<2)))
	if aN == 0 {
		j = z
		k = i
		goto a
	}
	bq = 32 - bp
	if A != 0 {
		goto am
	}
	br = 0
an:
	aO = A + br<<2
	if ab == aN&-2 {
		goto ao
	}
ap:
	bs = -1
	bt = int32(int64(bs<<(uint(bq)%32)) ^ int64(bs))
	bu = bt & (ac + 1)
	bv = *(*int32)(unsafe.Add(a, uint32(A+bu<<2)))
	if bv == 0 {
		j = z
		k = i
		goto a
	}
	ad = bu
	aP = bv
	aQ = 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aP&-2 {
		goto ar
	}
as:
	bw = (ad + aQ) & bt
	bx = *(*int32)(unsafe.Add(a, uint32(A+bw<<2)))
	if bx != 0 {
		ad = bw
		aP = bx
		aQ = aQ + 1
		goto aq
	}
	j = z
	k = i
a:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(bA) <= uint32(c) {
		aR = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(bB) <= uint32(c) {
		aR = bB
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(bC) <= uint32(c) {
		aR = bC
		goto d
	}
	bD = c << 2
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bD+cs)))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(bD+cu)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+c))))
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(cx)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if 12 < uint32(bE) {
		goto b
	}
	if int32(1)<<(uint(bE)%32)&4246 != 0 {
		al = T
		goto c
	}
	goto b
r:
	ce = *(*int32)(unsafe.Add(a, uint32(bm)))
	aG = U
	V = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(aG-V)>>1) + V
	if uint32(U) <= uint32(x) {
		goto H
	}
	f = *(*int32)(unsafe.Add(a, uint32(ce+x<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cf = base.B2i32(uint32(h) < uint32(W))
	if cf == 0 {
		goto au
	}
av:
	if uint32(h) < uint32(W) {
		goto aw
	}
	aH = aG
ax:
	if uint32(h) < uint32(W) {
		goto ay
	}
	aI = x + 1
az:
	if aH != aI {
		aG = aH
		V = aI
		goto at
	}
	goto s
au:
	cg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(h) < uint32(W+cg) {
		goto ah
	}
	goto av
aw:
	aH = x
	goto ax
ay:
	aI = V
	goto az
aj:
	cl = base.B2i32(uint32(Y) < uint32(aa))
	if uint32(Y) < uint32(aa) {
		goto aA
	}
	aL = aK
aB:
	if uint32(Y) < uint32(aa) {
		goto aC
	}
	aM = c + 1
aD:
	if aL != aM {
		aK = aL
		Z = aM
		goto ai
	}
	goto b
aA:
	aL = c
	goto aB
aC:
	aM = Z
	goto aD
d:
	m.StepsLeft = b - 1
	Fn10874(m, c, aR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ab = bn
	goto al
am:
	br = int32(1) << (uint(bq) % 32)
	goto an
g:
	if uint32(bz) < 2 {
		j = z
		k = i
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+12)))
	if cp == 1 {
		goto aG
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aO+by<<3)+4))
	if ae == -1 {
		goto aF
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if uint32(cq) <= uint32(ae) {
		goto aE
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = ae
	k = cr + ae*28
	goto a
ao:
	cn = *(*int32)(unsafe.Add(a, uint32(aO+ac<<3)))
	if cn == c {
		by = ac
		bz = aN
		goto g
	}
	goto ap
ar:
	co = *(*int32)(unsafe.Add(a, uint32(aO+ad<<3)))
	if co == c {
		by = ad
		bz = aP
		goto g
	}
	goto as
h:
	cH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+56)), base.Ui32(int32(1))))
	a1 = 0
	goto v
aH:
	m.StepsLeft = b - 1
	Fn10874(m, F, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn10874(m, C, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+56)), base.Ui32(int32(1))))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+52))))
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if ag != 0 {
		goto aJ
	}
aK:
	if af != 0 {
		goto aL
	}
	goto h
aM:
	if af != 0 {
		goto aN
	}
aO:
	cF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+56)), base.Ui32(int32(1))))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = cG
	goto u
aJ:
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	aT = ag
	ah = bF
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(aT-ah)>>1) + ah
	if uint32(ag) <= uint32(C) {
		goto aI
	}
	D = *(*int32)(unsafe.Add(a, uint32(cz+C<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cA = base.B2i32(uint32(l) < uint32(E))
	if cA == 0 {
		goto aQ
	}
aR:
	if uint32(l) < uint32(E) {
		goto aS
	}
	aU = aT
aT:
	if uint32(l) < uint32(E) {
		goto aU
	}
	aV = C + 1
aV:
	if aU != aV {
		aT = aU
		ah = aV
		goto aP
	}
	goto aK
aQ:
	cB = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if uint32(l) < uint32(E+cB) {
		goto aM
	}
	goto aR
aS:
	aU = C
	goto aT
aU:
	aV = ah
	goto aV
aL:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto h
aN:
	ai = *(*int32)(unsafe.Add(a, uint32(D)+76))
	if ai != 0 {
		goto aW
	}
aX:
	bH = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(af))) = bH
	goto aO
aW:
	aj = l - E
	cC = *(*int32)(unsafe.Add(a, uint32(D)+72))
	aW = ai
	ak = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(uint32(aW-ak)>>1) + ak
	if uint32(ai) <= uint32(F) {
		goto aH
	}
	aX = cC + F*28
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	cD = base.B2i32(uint32(aj) < uint32(aY))
	if cD == 0 {
		goto a0
	}
a1:
	if uint32(aj) < uint32(aY) {
		goto a2
	}
	aZ = aW
a3:
	if uint32(aj) < uint32(aY) {
		goto a4
	}
	a0 = F + 1
a5:
	if aZ != a0 {
		aW = aZ
		ak = a0
		goto aZ
	}
	goto aX
a0:
	cE = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(aj) < uint32(cE) {
		bH = aX
		goto aY
	}
	goto a1
a2:
	aZ = F
	goto a3
a4:
	a0 = ak
	goto a5
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return l0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ
	m.StepsLeft = b - 1
	Fn7121(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	cU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+56)), base.Ui32(int32(1))))
	ba = 0
	goto y
a6:
	m.StepsLeft = b - 1
	Fn10874(m, K, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	Fn10874(m, H, an)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(G)+56)), base.Ui32(int32(1))))
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+52))))
	an = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if an != 0 {
		goto a8
	}
a9:
	if am != 0 {
		goto ba
	}
	goto j
bb:
	if am != 0 {
		goto bc
	}
bd:
	cS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+56)), base.Ui32(int32(1))))
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	bN = cT
	goto x
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bL)))
	a2 = an
	ao = bK
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(uint32(a2-ao)>>1) + ao
	if uint32(an) <= uint32(H) {
		goto a7
	}
	I = *(*int32)(unsafe.Add(a, uint32(cM+H<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cN = base.B2i32(uint32(n) < uint32(J))
	if cN == 0 {
		goto bf
	}
bg:
	if uint32(n) < uint32(J) {
		goto bh
	}
	a3 = a2
bi:
	if uint32(n) < uint32(J) {
		goto bj
	}
	a4 = H + 1
bk:
	if a3 != a4 {
		a2 = a3
		ao = a4
		goto be
	}
	goto a9
bf:
	cO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(n) < uint32(J+cO) {
		goto bb
	}
	goto bg
bh:
	a3 = H
	goto bi
bj:
	a4 = ao
	goto bk
ba:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto j
bc:
	ap = *(*int32)(unsafe.Add(a, uint32(I)+76))
	if ap != 0 {
		goto bl
	}
bm:
	bM = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(am))) = bM
	goto bd
bl:
	aq = n - J
	cP = *(*int32)(unsafe.Add(a, uint32(I)+72))
	a5 = ap
	ar = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(uint32(a5-ar)>>1) + ar
	if uint32(ap) <= uint32(K) {
		goto a6
	}
	a6 = cP + K*28
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cQ = base.B2i32(uint32(aq) < uint32(a7))
	if cQ == 0 {
		goto bp
	}
bq:
	if uint32(aq) < uint32(a7) {
		goto br
	}
	a8 = a5
bs:
	if uint32(aq) < uint32(a7) {
		goto bt
	}
	a9 = K + 1
bu:
	if a8 != a9 {
		a5 = a8
		ar = a9
		goto bo
	}
	goto bm
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if uint32(aq) < uint32(cR) {
		bM = a6
		goto bn
	}
	goto bq
br:
	a8 = K
	goto bs
bt:
	a9 = ar
	goto bu
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bQ
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if bh == 0 {
		goto bv
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bR != 0 {
		goto bw
	}
	bS = 4
bx:
	bT = c2
	bU = bS
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bT
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+160)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+161)))
	if c4 != 0 {
		goto bz
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bV = c5
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bV
	goto i
C:
	cW = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	bQ = cW
	goto k
bB:
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	bQ = c1 + p
	goto k
D:
	cX = *(*int32)(unsafe.Add(a, uint32(bc)+96))
	bd = as
	at = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(uint32(bd-at)>>1) + at
	if uint32(as) <= uint32(p) {
		goto F
	}
	bP = cX + p<<3
	be = *(*int32)(unsafe.Add(a, uint32(bP)))
	cY = base.B2i32(uint32(o) < uint32(be))
	if cY == 0 {
		goto bD
	}
bE:
	if uint32(o) < uint32(be) {
		goto bF
	}
	bf = bd
bG:
	if uint32(o) < uint32(be) {
		goto bH
	}
	bg = p + 1
bI:
	if bf != bg {
		bd = bf
		at = bg
		goto bC
	}
	goto E
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	if uint32(o) < uint32(cZ) {
		goto bB
	}
	goto bE
bF:
	bf = p
	goto bG
bH:
	bg = at
	goto bI
bv:
	bT = 0
	bU = 4
	goto by
bw:
	bS = bR
	goto bx
bz:
	bV = n
	goto bA
}
func Fn7198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ar, b, B, C, D, as, l, at, au, av, aw, ax, ay, az, s int32
	var aA, aB, e, E, F, t, aC, aD, aE, h, G, aF, H, aG, aH, aI int32
	var aJ, aK, aL, f, u, aM, I, aN, J, K, aO, aP, L, N, aQ, aR int32
	var i, g, aS, aT, aU, v, aV, O, p, aW, P, w, Q, R, aX, d int32
	var aY, S, T, aZ, U, a0, V, a1, a2, a3, a4, W, X, a5, Y, Z int32
	var a6, aa, a7, a8, a9, ab, ba, n, bb, bc, bd, be, k, bf, bg, ac int32
	var bh, bi, ad, bj, bk, ae, x, bl, o, bm, bn, bo, bp, bq, br, bs int32
	var y, bt, bu, bv, z, bw, bx, af, ag, ah, ai, aj, ak, A, by, bz int32
	var al, am, bA, bB, an, bC, bD, q int32
	var bE, ao, ap, aq, r, bF int64
	j = 0
	ar = m.G0
	b = ar - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	B = 16
	C = l2 + B
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.B2i32(bE == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(D)
	as = m.G0
	l = as - B
	m.G0 = l
	at = *(*int32)(unsafe.Add(a, _consts[72]))
	if at == j {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[73]))
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[74]))
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	if aw == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[76]))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if ay < 3 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if az == 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	m.StepsLeft = c - 1
	s = Fn5133(m, 8526932, j)
	a = m.M
	c = m.StepsLeft
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	aA = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, aA, 3, 8452465, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = l + 16
	if D == 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(C)))
	if ao&-4294967296 != -498216206336 {
		goto l
	}
	t = base.I32_wrap_i64(ao)
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 25520392 {
		goto m
	}
	h = t
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aF&48 != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aG != 25437567 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+672))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aI == aK {
		goto q
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aL != 0 {
		i = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if f == 0 {
		i = f
		goto c
	}
	u = f & -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if aM != 0 {
		i = f
		goto c
	}
	I = u - -64
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(f)>>6)&16380-256)))))
	J = int32(uint32(f) >> 3)
	if int32(uint32(aN)>>(uint(J)%32))&1 != 0 {
		i = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if aO != 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aP == 1 {
		i = f
		goto c
	}
	L = 1
	N = J&131071 + L
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aR)>>(uint(N)%32))&L == aQ {
		i = f
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	i = f
c:
	g = i
d:
	if g != 0 {
		goto s
	}
t:
	if g != 0 {
		goto u
	}
v:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 12
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	m.StepsLeft = c - 1
	Fn11038(m, l0, 384, v, 3)
	a = m.M
	c = m.StepsLeft
	an = v
w:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	q = an
e:
	m.G0 = b + 160
	m.StepsLeft = c
	return q
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25518308
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	q = j
	goto e
k:
	aB = m.G0
	e = aB - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	E = e + 96
	m.StepsLeft = c - 1
	Fn1068(m, E, e+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	F = e + 48
	m.StepsLeft = c - 1
	Fn1068(m, F, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(e))) = 8520795
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, e)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + 144
	q = j
	goto e
l:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 384, 0, 3)
	a = m.M
	c = m.StepsLeft
	q = j
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if l1 == 1 {
		goto x
	}
	P = l2 + 24
y:
	ap = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 136
	aq = ap & -4294967296
	if aq != -523986010112 {
		goto z
	}
A:
	w = b + 148
	Q = 72
	R = 0
	aX = m.G0
	d = aX - 32
	m.G0 = d
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	T = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aZ&1 == R {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U+a0<<3)))
	a1 = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if V == a1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	m.StepsLeft = c - 1
	a2 = Fn6852(m, l0, d+28, Q, d+16)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a2 == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W != 0 {
		n = W
		goto f
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(a5+56)))
	Z = 576
	a6 = *(*int32)(unsafe.Add(a, uint32(Y+Z)))
	if a6 != 0 {
		goto C
	}
	aa = X + 72
	m.StepsLeft = c - 1
	a7 = Fn6632(m, l0, aa, Q, 1)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+56)))
	ab = a9
E:
	ba = *(*int32)(unsafe.Add(a, uint32(ab+Z)+4))
	n = ba
f:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	if n == 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25517232
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	r = 4
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 24
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+16)))
	ac = b + 40
	m.StepsLeft = c - 1
	bh = Fn7179(m, l0, bg, b+132, ac)
	a = m.M
	c = m.StepsLeft
	if bh != 0 {
		goto G
	}
	z = k
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25517232
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af != 24 {
		goto I
	}
J:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 4 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 4 {
		goto M
	}
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai != 4 {
		goto O
	}
P:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj != 4 {
		goto Q
	}
R:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 4 {
		A = z
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
	A = z
i:
	by = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	am = A
S:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	an = am
	goto w
m:
	O = t
	goto g
o:
	g = h
	goto d
p:
	g = h
	goto d
q:
	g = h
	goto d
r:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	g = f
	goto d
s:
	if g != h {
		h = g
		goto n
	}
	goto t
u:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 25520392 {
		O = g
		goto g
	}
	goto v
x:
	P = 8637704
	goto y
T:
	al = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 388, al, 3)
	a = m.M
	c = m.StepsLeft
	am = al
	goto S
z:
	if aq != -498216206336 {
		goto T
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+132)) = uint32(ap)
	goto A
B:
	n = 0
	goto f
C:
	ab = Y
	goto E
D:
	n = 0
	goto f
F:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ad)))
	m.StepsLeft = c - 1
	ae = Fn7342(m, bk, l0, ac, b+120, b+24)
	a = m.M
	c = m.StepsLeft
	if ae != 0 {
		goto U
	}
V:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	z = ae
	goto H
U:
	x = 0
	bl = m.G0
	o = bl - 16
	m.G0 = o
	bm = *(*int32)(unsafe.Add(a, _consts[72]))
	if bm == x {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[73]))
	if bn == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[74]))
	if bo == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[75]))
	if bp == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, _consts[76]))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	if br < 3 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bs == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	m.StepsLeft = c - 1
	y = Fn5133(m, 8531578, x)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	bt = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, bt, 3, 8452465, o)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = o + 16
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bF | -498216206336
	goto V
I:
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto J
K:
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
	goto L
M:
	m.StepsLeft = c - 1
	Fn1062(m, ah)
	a = m.M
	c = m.StepsLeft
	goto N
O:
	m.StepsLeft = c - 1
	Fn1062(m, ai)
	a = m.M
	c = m.StepsLeft
	goto P
Q:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto R
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bs, x, af, u, i, bt, bu, bv, bw, ag, ah, bx, ai, aj, D int32
	var j, by, bz, E, bA, bB, bC, ak, al, bD, F, bE, bF, bG, am, y int32
	var bH, an, G, ao, H, ap, I, aq, bI, ar, as, at, au, d, bJ, l int32
	var bK, bL, bM, bN, bO, bP, bQ, av, bR, bS, bT, bU, bV, J, bW, bX int32
	var r, v, e, bY, bZ, b0, b1, aw, ax, b2, ay, az, K, k, b3, b4 int32
	var L, b5, b6, b7, aA, aB, b8, N, b9, ca, cb, aC, z, cc, aD, O int32
	var aE, P, aF, Q, aG, cd, aH, aI, aJ, aK, f, ce, n, cf, cg, ch int32
	var ci, cj, ck, cl, aL, cm, cn, co, cp, cq, R, cr, cs, A, ct, aM int32
	var aN, cu, cv, cw, cx, cy, cz, S, B, o, cA, cB, cC, cD, aO, aP int32
	var cE, aQ, aR, T, c, aS, aT, g, h, aU, p, U, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, V, W, a3, a4, a5, a6, a7, C, w, a8, a9, ba int32
	var bb, X, bc, Y, bd, Z, be, bf, bg, aa, bh, bi, bj, ab, bk, ac int32
	var ad, bl, cF, bm, ae, cG, cH, bn, bo, bp, cI, cJ, cK, cL, cM, s int32
	var bq, br, q, cN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bu, bv, bH, bR, bW, bY, bZ, b0, cc, cm, cr, cA, cB, cC, cL
	_ = cM
	t = 2
	if 1073741824 < uint32(l1) {
		s = t
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto m
	}
	br = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(br)>>32)) != 0 {
		s = t
		goto b
	}
	r = base.I32_wrap_i64(br)
	m.StepsLeft = b - 1
	v = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto n
	}
	A = 0
	ct = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ct+172)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	if aM != cu {
		S = A
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+968))
	if cw != 0 {
		S = A
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aN+832)
	a = m.M
	b = m.StepsLeft
	switch A {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return s
a:
	if l1 == 0 {
		goto h
	}
	aS = l1 & 7
	aT = c + l1<<2
	if uint32(l1) < 8 {
		goto r
	}
	g = aT
	h = c
	aU = l1 & 2147483640
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(h+4))) = p
	U = 8
	*(*int64)(unsafe.Add(a, uint32(g+U))) = q
	*(*int32)(unsafe.Add(a, uint32(h+U))) = p
	aV = 16
	*(*int64)(unsafe.Add(a, uint32(g+aV))) = q
	*(*int32)(unsafe.Add(a, uint32(h+12))) = p
	aW = 24
	*(*int64)(unsafe.Add(a, uint32(g+aW))) = q
	*(*int32)(unsafe.Add(a, uint32(h+aV))) = p
	aX = 32
	*(*int64)(unsafe.Add(a, uint32(g+aX))) = q
	*(*int32)(unsafe.Add(a, uint32(h+20))) = p
	*(*int64)(unsafe.Add(a, uint32(g+40))) = q
	*(*int32)(unsafe.Add(a, uint32(h+aW))) = p
	*(*int64)(unsafe.Add(a, uint32(g+48))) = q
	*(*int32)(unsafe.Add(a, uint32(h+28))) = p
	*(*int64)(unsafe.Add(a, uint32(g+56))) = q
	aY = h + aX
	aZ = g - -64
	a0 = aU - U
	if a0 != 0 {
		g = aZ
		h = aY
		aU = a0
		goto s
	}
	if aS == 0 {
		goto h
	}
	a1 = aZ
	a2 = aY
t:
	V = a1
	W = a2
	a3 = aS
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	a4 = a3 - 1
	if a4 != 0 {
		V = V + 8
		W = W + 4
		a3 = a4
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if uint32(l1) < 2 {
		goto v
	}
	a5 = base.I32_clz(l1 - 1)
w:
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a5) | cN&-256 + 256
	if x != 0 {
		goto x
	}
y:
	s = 1
	goto b
m:
	bq = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(bq)>>32)) != 0 {
		s = t
		goto b
	}
	af = base.I32_wrap_i64(bq)
	m.StepsLeft = b - 1
	u = Fn1061(m, af)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		s = t
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = 48
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(af)))
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(bw) < uint32(ag) {
		c = u
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+968))
	if bx != 0 {
		c = u
		goto a
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aj == -1 {
		goto z
	}
	D = aj
A:
	if uint32(ai) < uint32(D) {
		c = u
		goto a
	}
	j = ah + 832
	by = 5
	bz = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bz+172)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+968))
	if bB != 0 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(ak)
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(ai) | base.I64_extend_i32_u(D)<<32
	if bC == al {
		goto B
	}
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(bT)
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bU != 99 {
		goto d
	}
C:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(by))
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	bW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J)+1260)), base.Ui32(int32(2))))
	bX = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+1276)), uint32(bX))
	m.StepsLeft = b - 1
	Fn7353(m, J)
	a = m.M
	b = m.StepsLeft
d:
	c = u
	goto a
z:
	D = ag
	goto A
B:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(bD)+68))
	if F != E {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+968))
	if bF&-2 == 2 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)+112))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+3668)) = uint8(am)
	y = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+944))
	if an == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+940))
	ao = an << 2
	H = ao - 4
	ap = 28
	if H&ap != ap {
		goto D
	}
	au = G
E:
	if uint32(H) < 28 {
		goto j
	}
	d = au
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2316)) = uint8(l)
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2316)) = uint8(l)
	bL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(bL)+2316)) = uint8(l)
	bM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bM)+2316)) = uint8(l)
	bN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bN)+2316)) = uint8(l)
	bO = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bO)+2316)) = uint8(l)
	bP = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(l)
	bQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(l)
	av = d + 32
	if av != G+ao {
		d = av
		goto F
	}
j:
	bR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(int32(1))))
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bS == 99 {
		goto C
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = G
	aq = 0 - (int32(uint32(H)>>2)+1)&7
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+2316)) = uint8(ar)
	as = I + 4
	at = aq + ar
	if at != 0 {
		I = as
		aq = at
		goto G
	}
	au = as
	goto E
n:
	bY = 48
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	b0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(r)))
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(b1) < uint32(aw) {
		c = v
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if b2 != 0 {
		c = v
		goto a
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	az = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if az == -1 {
		goto H
	}
	K = az
I:
	if uint32(ay) < uint32(K) {
		c = v
		goto a
	}
	k = ax + 832
	b3 = 5
	b4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b4+172)))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+968))
	if b6 != 0 {
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(aA)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(ay) | base.I64_extend_i32_u(K)<<32
	if b7 == aB {
		goto J
	}
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(co)
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cp != 99 {
		goto e
	}
K:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(b3))
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(cq)+68))
	cr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(R)+1260)), base.Ui32(int32(2))))
	cs = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R)+1276)), uint32(cs))
	m.StepsLeft = b - 1
	Fn7353(m, R)
	a = m.M
	b = m.StepsLeft
e:
	c = v
	goto a
H:
	K = aw
	goto I
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(b8)+68))
	if N != L {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+968))
	if ca&-2 == 2 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)+112))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+3668)) = uint8(aC)
	z = *(*int32)(unsafe.Add(a, uint32(N)+112))
	cc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+944))
	if aD == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(z)+940))
	aE = aD << 2
	P = aE - 4
	aF = 28
	if P&aF != aF {
		goto L
	}
	aK = O
M:
	if uint32(P) < 28 {
		goto l
	}
	f = aK
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(ce)+2316)) = uint8(n)
	cf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(cf)+2316)) = uint8(n)
	cg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(cg)+2316)) = uint8(n)
	ch = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(ch)+2316)) = uint8(n)
	ci = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(ci)+2316)) = uint8(n)
	cj = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(cj)+2316)) = uint8(n)
	ck = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(ck)+2316)) = uint8(n)
	cl = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(n)
	aL = f + 32
	if aL != O+aE {
		f = aL
		goto N
	}
l:
	cm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(int32(1))))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cn == 99 {
		goto K
	}
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Q = O
	aG = 0 - (int32(uint32(P)>>2)+1)&7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+2316)) = uint8(aH)
	aI = Q + 4
	aJ = aG + aH
	if aJ != 0 {
		Q = aI
		aG = aJ
		goto O
	}
	aK = aI
	goto M
f:
	if B == 0 {
		s = t
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = 48
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	cC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(r)))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if uint32(cD) < uint32(aO) {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+968))
	if cE != 0 {
		goto g
	}
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if aR == -1 {
		goto P
	}
	T = aR
Q:
	if uint32(aQ) < uint32(T) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3485(m, aP+832, o, 5, aQ, T)
	a = m.M
	b = m.StepsLeft
g:
	c = B
	goto a
c:
	B = S
	goto f
o:
	m.StepsLeft = b - 1
	cz = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	S = cz
	goto c
q:
	m.StepsLeft = b - 1
	cy = Fn1064(m, A, r)
	a = m.M
	b = m.StepsLeft
	B = cy
	goto f
p:
	m.StepsLeft = b - 1
	cx = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	B = cx
	goto f
P:
	T = aO
	goto Q
r:
	a1 = aT
	a2 = c
	goto t
v:
	a5 = 32
	goto w
x:
	a6 = 32 - bs
	a7 = int32(1) << (uint(a6) % 32)
	C = x
	w = x + a7<<2
	a8 = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 2 <= uint32(a9) {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	bn = a8 + 1
	if a7 != bn {
		C = C + 4
		w = w + 8
		a8 = bn
		goto R
	}
	bo = int32(12) << (uint(a6) % 32)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+160)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	if cK == 5 {
		goto U
	}
V:
	cM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bp)+48)), base.Ui32(bo)))
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto y
S:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bb = 32 - ba
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = a9 & -2
	Y = int32(uint32(bc) >> (uint(ba) % 32))
	bd = 2
	Z = X + Y<<(uint(bd)%32)
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(be) < uint32(bd) {
		goto W
	}
	bg = -1
	aa = 1
	bh = Z
	bi = Y
	bj = be
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj | ab
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = (aa + bi) & int32(int64(bg<<(uint(bb)%32))^int64(bg))
	ad = bk + ac<<2
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ab) < uint32(bl) {
		aa = aa + ab
		bh = ad
		bi = ac
		bj = bl
		goto X
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bm = ad
	ae = bk + int32(1)<<(uint(32-cF)%32)<<2 + ac<<3
Y:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bc
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cH
	goto T
W:
	if X != 0 {
		goto Z
	}
	bf = 0
aa:
	bm = Z
	ae = X + bf<<2 + Y<<3
	goto Y
Z:
	bf = int32(1) << (uint(bb) % 32)
	goto aa
U:
	cL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bp)+56)), base.Ui32(bo)))
	goto V
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, p, q, s, e, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, u, ar, bw, bx, by, as, bz, v, w, x, y int32
	var z, at, bA, bB, bC, au, bD, r, t, f, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, A, aM, bE, bF, bG int32
	var aN, bH, B, C, D, E, bI, bJ, F, aO, bK, bL, bM, aP, bN, d int32
	var aQ, h, i, c, O, aR, P, aS, Q, aT, R, aU, S, aV, T, aW int32
	var U, aX, V, aY, W, aZ, j, g, a0, G, a1, bO, bP, bQ, a2, bR int32
	var X, a3, a4, bS, a5, H, a6, bT, bU, bV, a7, bW, a8, a9, I, ba int32
	var bX, bY, bZ, bb, b0, Y, b1, o, bc, J, b2, bd, b3, b4, b5, b6 int32
	var b7, b8, be, bf, b9, ca, K, bg, cb, cc, cd, bh, ce, L, bi, k int32
	var cf, N, cg int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, l, n, bt, ch, Z, ci int64
	var aa, bu int64
	bv = m.G0
	p = bv - 32
	m.G0 = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s == e {
		goto d
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ac = e + 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ac
	ad = ab & 255
	if 0 <= ab {
		goto m
	}
	if ac == s {
		goto d
	}
	ae = ad & 127
	af = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ag = e + 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	ah = af & 255
	if 0 <= af {
		goto n
	}
	if ag == s {
		goto d
	}
	ai = ah<<7&16256 | ae
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	ak = e + 3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	al = aj & 255
	if 0 <= aj {
		goto o
	}
	if ak == s {
		goto d
	}
	am = al<<14&2080768 | ai
	an = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ao = e + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ao
	ap = an & 255
	if 0 <= an {
		goto p
	}
	if ao == s {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e + 5
	if 15 < uint32(aq) {
		goto d
	}
	y = ap<<21&266338304 | aq<<28 | am
q:
	if 128 <= uint32(y) {
		goto r
	}
	if uint32(y) < 64 {
		E = 0
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t == f {
		goto e
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aw = f + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aw
	ax = av & 255
	ay = 0
	if ay <= av {
		goto s
	}
	if t == aw {
		goto e
	}
	az = ax & 127
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aB = f + 2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aB
	aC = aA & 255
	if 0 <= aA {
		goto t
	}
	if t == aB {
		goto e
	}
	aD = aC<<7&16256 | az
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	aF = f + 3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aF
	aG = aE & 255
	if 0 <= aE {
		goto u
	}
	if t == aF {
		goto e
	}
	aH = aG<<14&2080768 | aD
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aJ = f + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aJ
	aK = aI & 255
	if 0 <= aI {
		goto v
	}
	if t == aJ {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f + 5
	if 15 < uint32(aL) {
		goto e
	}
	E = aK<<21&266338304 | aL<<28 | aH
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = E
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+68))
	if uint32(bJ) <= uint32(E) {
		goto w
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = l2 + 8
	h = 0
	bj = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == c {
		goto x
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aR = c + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	if 0 <= O {
		j = O
		l = bj
		n = bj
		goto b
	}
	if i == aR {
		g = h
		goto a
	}
	bk = base.I64_extend_i32_u(O) & 127
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aS = c + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	if 0 <= P {
		goto y
	}
	if aS == i {
		g = h
		goto a
	}
	bl = base.I64_extend_i32_u(P)&127<<7 | bk
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	aT = c + 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	if 0 <= Q {
		goto z
	}
	if aT == i {
		g = h
		goto a
	}
	bm = base.I64_extend_i32_u(Q)&127<<14 | bl
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aU = c + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	if 0 <= R {
		goto A
	}
	if aU == i {
		g = h
		goto a
	}
	bn = base.I64_extend_i32_u(R)&127<<21 | bm
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	aV = c + 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	if 0 <= S {
		goto B
	}
	if aV == i {
		g = h
		goto a
	}
	bo = base.I64_extend_i32_u(S)&127<<28 | bn
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	aW = c + 6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	if 0 <= T {
		goto C
	}
	if aW == i {
		g = h
		goto a
	}
	bp = base.I64_extend_i32_u(T)&127<<35 | bo
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aX = c + 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	if 0 <= U {
		goto D
	}
	if aX == i {
		g = h
		goto a
	}
	bq = base.I64_extend_i32_u(U)&127<<42 | bp
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aY = c + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	if 0 <= V {
		goto E
	}
	if aY == i {
		g = h
		goto a
	}
	br = base.I64_extend_i32_u(V)&127<<49 | bq
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	aZ = c + 9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	if 0 <= W {
		goto F
	}
	if aZ == i {
		g = h
		goto a
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 10
	if 1 < uint64(bs) {
		g = h
		goto a
	}
	bt = bs<<63 | base.I64_extend_i32_u(W)&127<<56 | br
G:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = bt
	g = 1
a:
	a0 = g
H:
	if a0 == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	if uint32(a4) <= uint32(X) {
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(a3)+64))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(bS+X*48))))
	if a5 != 0 {
		goto k
	}
	ch = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if uint64(ch) < 4294967296 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a6 != 0 {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	a7 = bT + bU - bV
L:
	m.StepsLeft = b - 1
	bW = Fn7050(m, H, a7, 8507258)
	a = m.M
	b = m.StepsLeft
	k = bW
c:
	m.G0 = p + 32
	m.StepsLeft = b
	return k
J:
	cf = m.G0
	N = cf - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(N))) = X
	m.StepsLeft = b - 1
	cg = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cg
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = int32(int64(w<<(uint(v)%32)) | int64(x))
	goto q
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ar != 0 {
		goto M
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	as = bw + bx - by
N:
	m.StepsLeft = b - 1
	bz = Fn7050(m, u, as, 8412973)
	a = m.M
	b = m.StepsLeft
	k = bz
	goto c
m:
	v = 0
	w = ad
	x = 0
	goto f
n:
	v = 7
	w = ah
	x = ae
	goto f
o:
	v = 14
	w = al
	x = ai
	goto f
p:
	v = 21
	w = ap
	x = am
	goto f
M:
	as = ar
	goto N
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if at != 0 {
		goto O
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	au = bA + bB - bC
P:
	m.StepsLeft = b - 1
	bD = Fn7050(m, z, au, 8443826)
	a = m.M
	b = m.StepsLeft
	k = bD
	goto c
O:
	au = at
	goto P
g:
	E = int32(int64(C<<(uint(B)%32)) | int64(D))
	goto j
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aM != 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = bE + bF - bG
R:
	m.StepsLeft = b - 1
	bH = Fn7050(m, A, aN, 8400039)
	a = m.M
	b = m.StepsLeft
	k = bH
	goto c
s:
	B = 0
	C = ax
	D = ay
	goto g
t:
	B = 7
	C = aC
	D = az
	goto g
u:
	B = 14
	C = aG
	D = aD
	goto g
v:
	B = 21
	C = aK
	D = aH
	goto g
Q:
	aN = aM
	goto R
w:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aO != 0 {
		goto S
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	aP = bK + bL - bM
T:
	m.StepsLeft = b - 1
	bN = Fn7050(m, F, aP, 8516712)
	a = m.M
	b = m.StepsLeft
	k = bN
	goto c
S:
	aP = aO
	goto T
x:
	a0 = 0
	goto H
b:
	bt = base.I64_extend_i32_s(j)<<(uint(n)%64) | l
	goto G
y:
	j = P
	l = bk
	n = 7
	goto b
z:
	j = Q
	l = bl
	n = 14
	goto b
A:
	j = R
	l = bm
	n = 21
	goto b
B:
	j = S
	l = bn
	n = 28
	goto b
C:
	j = T
	l = bo
	n = 35
	goto b
D:
	j = U
	l = bp
	n = 42
	goto b
E:
	j = V
	l = bq
	n = 49
	goto b
F:
	j = W
	l = br
	n = 56
	goto b
I:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a1 != 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	a2 = bO + bP - bQ
V:
	m.StepsLeft = b - 1
	bR = Fn7050(m, G, a2, 8423641)
	a = m.M
	b = m.StepsLeft
	k = bR
	goto c
U:
	a2 = a1
	goto V
k:
	a8 = y & 63
	if uint32(a8) <= 31 {
		goto W
	}
X:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ba != 0 {
		goto Y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	bb = bX + bY - bZ
Z:
	m.StepsLeft = b - 1
	b0 = Fn7050(m, I, bb, 8412942)
	a = m.M
	b = m.StepsLeft
	k = b0
	goto c
K:
	a7 = a6
	goto L
aa:
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 510
	if a5 == 1 {
		goto ab
	}
	Z = 254
ac:
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Z
	Y = p + 24
	b1 = m.G0
	o = b1 - 32
	m.G0 = o
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bc != 0 {
		goto ad
	}
l:
	bi = 0
	m.StepsLeft = b - 1
	Fn10874(m, bi, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a9 = int32(1) << (uint(a8) % 32)
	if uint32(a9) <= uint32(l1) {
		goto aa
	}
	goto X
Y:
	bb = ba
	goto Z
ab:
	Z = 252
	goto ac
ae:
	if L == 0 {
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = a9
	k = 1
	goto c
h:
	m.G0 = o + 32
	goto ae
i:
	aa = *(*int64)(unsafe.Add(a, uint32(Y)))
	if aa&510 == 256 {
		L = 1
		goto h
	}
	bu = *(*int64)(unsafe.Add(a, uint32(p+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bg == 0 {
		goto af
	}
	bh = bg
ag:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(o))) = bu
	m.StepsLeft = b - 1
	ce = Fn7388(m, K, ca, bh, o+8, o)
	a = m.M
	b = m.StepsLeft
	L = ce
	goto h
ad:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bd = b2 + bc<<4
	b3 = *(*int32)(unsafe.Add(a, uint32(bd-8)))
	if J == b3 {
		goto ah
	}
	if J == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(b8+J<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = ci
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if be == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = be - 1
	goto i
ai:
	if J != 0 {
		goto aj
	}
	bf = 8485692
ak:
	m.StepsLeft = b - 1
	b9 = Fn7124(m, l0, bf)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto i
	}
	L = 0
	goto h
ah:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bd-4))))
	if b4 != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = 256
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b6+1) <= uint32(b5) {
		goto i
	}
	m.StepsLeft = b - 1
	b7 = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto i
	}
	L = 0
	goto h
aj:
	bf = 8484990
	goto ak
af:
	cb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = cb + cc - cd
	goto ag
}
func Fn8247(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, bb, aq, ar, bc, bd, be, bf, bg, X, as, at, bh, Y, G int32
	var au, av, bi, bj, bk, bl, bm, bn, aw, bo, bp, bq, br, bs, bt, bu int32
	var bv, Z, aa, ab, ac, ad, bw, q, z, r, ax, bx, H, ay, e, az int32
	var by, f, I, s, t, ae, bz, af, bA, A, bB, ag, aA, bC, bD, bE int32
	var aB, aC, aD, aE, ah, aF, aG, bF, bG, aH, aI, bH, bI, bJ, bK, bL int32
	var aJ, bM, n, o, J, K, L, N, O, P, bN, bO, aK, ai, d, aL int32
	var k, u, B, aj, Q, bP, C, aM, ak, bQ, l, D, aN, R, aO, aP int32
	var v, S, aQ, aR, al, w, aS, x, bR, am, T, U, aT, E, aU, aV int32
	var aW, aX, p, y, aY, bS, aZ, a0, F, bT, bU, bV, bW, a1, V, an int32
	var W, a2, a3, g, a4, bX, bY, ao, ap, bZ, b0, a5 int32
	var a6, b1, a7, a8, a9, h, ba, i int64
	j = m.G0
	b = j + -64
	m.G0 = b
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bb == 0 {
		goto s
	}
	aq = j + -56
	m.StepsLeft = c - 1
	Fn8313(m, aq, l1)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		goto t
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ar
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 806
	goto b
u:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
	goto b
v:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aw
	goto b
w:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = av
	goto b
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bf)
	bg = 21536
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bg)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = X + 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(as) <= uint32(at) {
		goto x
	}
y:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 796
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	au = j + -56
	m.StepsLeft = c - 1
	Fn8314(m, au, l1)
	a = m.M
	c = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av != 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn8315(m, au, l1, 1)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		goto v
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(r) < uint32(z) {
		n = q
		o = r
		J = z
		K = Z
		L = aa
		N = ab
		O = ac
		P = ad
		goto g
	}
	if uint32(r) <= uint32(q) {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ax+q))))
	if bx != 91 {
		n = q
		o = r
		J = z
		K = Z
		L = aa
		N = ab
		O = ac
		P = ad
		goto g
	}
	H = z
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H != r {
		goto B
	}
C:
	e = j + -56
	az = 0
	by = m.G0
	f = by - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = I + 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) <= uint32(t) {
		goto D
	}
E:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(e))) = a6
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3345779523584
h:
	m.G0 = f + 16
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aI != 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = aJ
	o = bM
	J = aJ + 1
	K = bL
	L = bK
	N = bJ
	O = bI
	P = bH
g:
	if uint32(o) < uint32(J) {
		ao = n
		ap = o
		goto k
	}
	if uint32(o) <= uint32(n) {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+n))))
	if bO != 91 {
		ao = n
		ap = o
		goto k
	}
	aK = j + -56
	ai = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aL+1) <= uint32(d) {
		goto F
	}
	ba = h
G:
	g = 0
	i = ba
a:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(aK))) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a4 != 0 {
		goto H
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = bY
	ap = bX
k:
	if ao != ap {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = be
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a5
	goto b
x:
	if uint32(at) <= uint32(X) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bh+X))))
	if Y == 32 {
		G = aq
		goto i
	}
	if Y == 84 {
		G = j + -55
		goto i
	}
	if Y != 116 {
		G = j + -53
		goto i
	}
	G = j + -54
i:
	if G-(j+-56) != 3 {
		goto z
	}
	goto y
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H+ax))))
	if ay == 61 {
		n = q
		o = r
		J = z
		K = Z
		L = aa
		N = ab
		O = ac
		P = ad
		goto g
	}
	if ay != 93 {
		H = H + 1
		goto A
	}
	goto C
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	af = I + 2
	if uint32(t) < uint32(af) {
		A = s
		goto l
	}
	if uint32(t) <= uint32(s) {
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(s+ae))))
	if bA != 33 {
		A = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	A = af
l:
	if uint32(t) < uint32(A+1) {
		goto m
	}
	if uint32(t) <= uint32(A) {
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A+ae))))
	switch bB - 43 {
	case 0:
		ag = f
		goto n
	default:
	case 2:
		goto K
	}
	ag = f + 2
n:
	if ag-f == 2 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn8249(m, f, l1)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aA != 0 {
		aH = aA
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = bC
	aD = bD
	a7 = 0
	aE = bE
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = ah + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aF) <= uint32(aG) {
		goto M
	}
N:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(e))) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3350074490880
	goto h
D:
	if uint32(t) <= uint32(I) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ae+I))))
	if bz == 91 {
		goto J
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(e))) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aH
	goto h
m:
	m.StepsLeft = c - 1
	Fn8250(m, f, l1)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB != 0 {
		aH = aB
		goto o
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(f)))
	aC = az
	aD = az
	a7 = b1
	aE = 0
	goto L
K:
	ag = f + 1
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	goto h
M:
	if uint32(aG) <= uint32(ah) {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+ah))))
	if bG == 93 {
		goto O
	}
	goto N
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = aL
	B = ai
	aj = ai
	Q = ai
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(u) < uint32(d) {
		goto Q
	}
	goto c
R:
	ba = base.I64_extend_i32_u(a3) | base.I64_extend_i32_u(a2)<<32
	goto G
p:
	goto R
j:
	if uint32(p+2) <= uint32(d) {
		u = y
		B = V
		aj = an
		Q = W
		goto P
	}
	a2 = V
	a3 = W
	goto p
S:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(u+k))))
	if bP != 91 {
		a2 = B
		a3 = Q
		goto p
	}
	if uint32(d) <= uint32(u) {
		goto T
	}
	C = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	aM = 0
	ak = u + 2
	if uint32(d) < uint32(ak) {
		l = C
		D = aM
		goto q
	}
	if uint32(d) <= uint32(C) {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C+k))))
	if bQ != 33 {
		l = C
		D = aM
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	l = ak
	D = 1
q:
	aN = 790
	R = l + 1
	if uint32(d) < uint32(R) {
		g = aN
		i = h
		goto a
	}
	if uint32(d) <= uint32(l) {
		goto c
	}
	aO = l + k
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(aP != 95)&base.B2i32(25 < uint32((aP-97)&255)) != 0 {
		g = aN
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	if uint32(d) < uint32(l+2) {
		w = R
		goto r
	}
	v = R
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) <= uint32(v) {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v+k))))
	aQ = 255
	aR = 0
	if base.B2i32(base.B2i32(uint32((S-97)&aQ) < 26)|base.B2i32(uint32((S-48)&aQ) < 10)|base.B2i32(S == 95) == aR)&base.B2i32(S != 45) == aR {
		goto V
	}
	w = v
r:
	aS = 794
	x = w + 1
	if uint32(d) < uint32(x) {
		g = aS
		i = h
		goto a
	}
	if uint32(d) <= uint32(w) {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(w+k))))
	if bR != 61 {
		g = aS
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	am = 791
	if uint32(d) <= uint32(x) {
		g = am
		i = h
		goto a
	}
	T = w - l
	U = x
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = d - U
	E = 0
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E+(U+k)))))
	aV = 255
	if base.B2i32(10 <= uint32((aU-48)&aV))&base.B2i32(25 < uint32((aU&-33-65)&aV)) != 0 {
		goto Y
	}
	aW = E + 1
	if aT != aW {
		E = aW
		goto X
	}
	aX = aT
	p = d
Z:
	if aX == 0 {
		g = am
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	y = p + 1
	if uint32(d) < uint32(y) {
		goto aa
	}
	if uint32(d) <= uint32(p) {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+k))))
	if aY != 45 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	if uint32(y) < uint32(d) {
		U = y
		goto W
	}
	g = am
	i = h
	goto a
T:
	g = 792
	i = h
	goto a
V:
	al = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	if uint32(v+2) <= uint32(d) {
		v = al
		goto U
	}
	w = al
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	bS = base.B2i32(T == -1)
	aZ = d - l
	if base.B2i32(bS == 0)&base.B2i32(uint32(aZ) < uint32(T)) != 0 {
		goto S
	}
	if T == -1 {
		goto ad
	}
	a0 = T
ae:
	if a0 != 4 {
		goto d
	}
	if k != 0 {
		goto af
	}
	F = 1
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bT != 117 {
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bU != 45 {
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if bV != 99 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	if bW != 97 {
		goto d
	}
	if B == 0 {
		goto ah
	}
	a1 = 0
	if (D|aj)&1 == a1 {
		V = B
		an = a1
		W = Q
		goto j
	}
ai:
	g = 795
	i = h
	goto a
Y:
	aX = E
	p = U + E
	goto Z
aa:
	g = 793
	i = h
	goto a
ab:
	if aY == 93 {
		goto ac
	}
	g = 793
	i = h
	goto a
d:
	if D == 0 {
		V = B
		an = aj
		W = Q
		goto j
	}
	goto ai
ad:
	a0 = aZ
	goto ae
af:
	F = aO
	goto ag
ah:
	V = p - x
	an = D
	W = x
	goto j
H:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a4
	goto b
I:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 783
	goto b
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ah, b, ai, q, E, F, aj, r, ak, al, G, H, l, d, am int32
	var I, an, ao, J, ap, K, L, aq, g, ar, N, z, n, as, at, s int32
	var O, au, t, av, aw, P, Q, A, B, e, ax, R, ay, az, aA, S int32
	var T, aB, j, aC, U, o, V, k, aD, aE, u, W, aF, v, aG, aH int32
	var X, Y, C, D, w, aI, Z, p, aa, aJ, f, aK, x, aL, aM, aN int32
	var aO, aP, ab, ac, aQ, h, aR, ad, ae, af, i int32
	var aS, aT, aU, ag int64
	y = 0
	ah = m.G0
	b = ah - 112
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	if y < ai {
		i = y
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if l2|base.B2i32(l3 == q) != 0 {
		goto k
	}
	E = q
l:
	if E == 0 {
		goto m
	}
	if l0 != 0 {
		l = l0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	if F == 0 {
		goto n
	}
	r = F
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	switch ak {
	case 0:
		l = 8637602
		goto b
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 112
	m.StepsLeft = c
	return i
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae
	i = af
	goto a
k:
	E = base.B2i32(q <= l3)
	goto l
m:
	ae = 1
	af = y
	goto i
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	m.StepsLeft = c - 1
	am = Fn1018(m, l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	I = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 49
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	m.StepsLeft = c - 1
	Fn8631(m, b+24, d, b+96, d, d, d, b+36)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d < an {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	aq = Fn8434(m, 8496161, l1, 25542832, 0, L, L, l2, l3, b+32)
	a = m.M
	c = m.StepsLeft
	g = aq
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ar == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l3|base.B2i32(z != 15) == 0 {
		goto t
	}
	if z != -127 {
		ae = z
		af = g
		goto i
	}
	k = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k < aD {
		i = k
		goto a
	}
	if l0 == 0 {
		goto u
	}
	D = l0
v:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	m.StepsLeft = c - 1
	aI = Fn1018(m, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	aU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	Z = 40
	p = b + Z
	aa = b + 96
	aJ = m.G0
	f = aJ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(p))) = b + 49
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aK <= w {
		goto w
	}
x:
	m.G0 = f + 32
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if 0 < aL {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aM == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	aQ = Fn8434(m, 8496161, l1, 25542852, 0, ac, ac, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	h = aQ
d:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aR == 0 {
		i = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 25542640 {
		i = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ad)
	a = m.M
	c = m.StepsLeft
	i = h
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m.StepsLeft = c - 1
	aj = Fn8475(m, b+40)
	a = m.M
	c = m.StepsLeft
	r = aj
	goto o
p:
	l = r + 19
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(r)+28))
	G = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if G != 0 {
		goto A
	}
	H = 8637602
B:
	l = H
	goto b
A:
	H = G
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	g = d
	goto c
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < J {
		g = d
		goto c
	}
	if l3 == 0 {
		goto C
	}
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ap)
	if J != -124 {
		g = d
		goto c
	}
	K = d
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	g = 0
	goto c
C:
	K = -124
	goto D
t:
	n = 0
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < as {
		o = n
		goto e
	}
	if l0 == 0 {
		goto E
	}
	B = l0
F:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	m.StepsLeft = c - 1
	ax = Fn1018(m, B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	R = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 49
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + R
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	aT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	m.StepsLeft = c - 1
	Fn8631(m, b+8, e, b+96, e, e, e, b+36)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e < ay {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto H
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	aB = Fn8434(m, 8496161, l1, 25542852, S, T, T, l2, S, l4)
	a = m.M
	c = m.StepsLeft
	j = aB
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aC == 0 {
		o = j
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == 25542640 {
		o = j
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
	o = j
e:
	if g < o {
		goto I
	}
	V = g
J:
	i = V
	goto a
E:
	at = m.G0
	s = at - 16
	m.G0 = s
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	if O == 0 {
		goto K
	}
	t = O
L:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	switch av {
	case 0:
		A = 8637602
		goto g
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	B = A
	goto F
K:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	m.StepsLeft = c - 1
	au = Fn8475(m, s+12)
	a = m.M
	c = m.StepsLeft
	t = au
	goto L
g:
	m.G0 = s + 16
	goto O
M:
	A = t + 19
	goto g
N:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+28))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if P != 0 {
		goto P
	}
	Q = 8637602
Q:
	A = Q
	goto g
P:
	Q = P
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = n
	goto f
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aA {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -124
	j = n
	goto f
I:
	V = o
	goto J
u:
	aE = m.G0
	u = aE - 16
	m.G0 = u
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	if W == 0 {
		goto R
	}
	v = W
S:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	switch aG {
	case 0:
		C = 8637602
		goto h
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	D = C
	goto v
R:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	m.StepsLeft = c - 1
	aF = Fn8475(m, u+12)
	a = m.M
	c = m.StepsLeft
	v = aF
	goto S
h:
	m.G0 = u + 16
	goto V
T:
	C = v + 19
	goto h
U:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+28))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if X != 0 {
		goto W
	}
	Y = 8637602
X:
	C = Y
	goto h
W:
	Y = X
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25543276
	ag = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ag
	x = 0
	m.StepsLeft = c - 1
	Fn8631(m, f+8, x, f+16, x, x, x, aa)
	a = m.M
	c = m.StepsLeft
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = k
	goto d
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aN {
		h = k
		goto d
	}
	if l3 == 0 {
		goto Y
	}
	aO = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aP != -124 {
		h = k
		goto d
	}
	ab = k
Z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	h = 0
	goto d
Y:
	ab = -124
	goto Z
}
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, j, g, aF, O, y, c, aG, aH, n, P, p, aI, Q, z, R int32
	var q, S, T, aJ, aK, U, V, A, r, B, C, W, X, D, Y, Z int32
	var aa, ab, ac, ad, aL, ae, aM, i, aN, af, s, ag, aO, aP, k, aQ int32
	var aR, ah, ai, E, t, aS, o, F, aj, G, ak, h, aT, al, H, am int32
	var u, I, an, aU, J, l, ao, ap, K, L, aV, aq, ar, as, at, au int32
	var av, aw, ax, d, e, aW, ay, aX, az, aY, aA, aZ, v, a0, a1, a2 int32
	var a3, aB, N, f, aC, a4, aD, aE, w int32
	var a5, a6 int64
	x = 0
	j = m.G0
	g = j + -64
	m.G0 = g
	aF = *(*int32)(unsafe.Add(a, uint32(l8)))
	if x < aF {
		w = x
		goto b
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = O
	if l4 == O {
		goto h
	}
	U = 25542818
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if V == 0 {
		goto i
	}
	A = l2 + 1
	r = U
	B = 8
	C = V
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(B == W)|(base.B2i32(C != X)|base.B2i32(X == W)) != 0 {
		aa = r
		ab = C
		goto k
	}
	D = 1
	Y = r + D
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Z != 0 {
		A = A + D
		r = Y
		B = B - D
		C = Z
		goto j
	}
	aa = Y
	ab = 0
k:
	ac = aa
	ad = ab
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = ad - aL
	if ae != 0 {
		goto d
	}
	aM = m.G0
	i = aM - 128
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, i, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a5 = Fn1007(m, i, 10, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 128
	if base.I32_wrap_i64(a5) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 2
m:
	m.StepsLeft = b - 1
	J = Fn1018(m, l5)
	a = m.M
	b = m.StepsLeft
	if J < l7 {
		goto n
	}
	l = l7
o:
	if l <= 0 {
		goto e
	}
	ao = l & 7
	if ao == 0 {
		goto p
	}
	ap = ao
	K = l6
	L = l5
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aV)
	aq = K + 2
	ar = 1
	as = L + ar
	at = ap - ar
	if at != 0 {
		ap = at
		K = aq
		L = as
		goto q
	}
	au = l & -8
	av = aq
	aw = as
r:
	if uint32(l) < 8 {
		goto e
	}
	ax = au + 8
	d = av
	e = aw
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	ay = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+ay))) = uint16(aX)
	az = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint16)(unsafe.Add(a, uint32(d+az))) = uint16(aY)
	aA = 6
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+aA))) = uint16(aZ)
	v = 8
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+az))))
	*(*uint16)(unsafe.Add(a, uint32(d+v))) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aA))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(a3)
	aB = ax - v
	if v < aB {
		ax = aB
		d = d + 16
		e = e + v
		goto s
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l8))) = -127
	N = 0
	f = J
f:
	if base.B2i32(f < 0)|N != 0 {
		w = f
		goto b
	}
	if uint32(f) < uint32(l7) {
		goto t
	}
	if l7 == f {
		goto u
	}
	aD = 15
v:
	aE = aD
w:
	*(*int32)(unsafe.Add(a, uint32(l8))) = aE
	w = f
b:
	m.G0 = g - -64
	m.StepsLeft = b
	return w
g:
	am = 0
	if am < al {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if u < l7 {
		goto x
	}
	I = l7
y:
	if base.B2i32(H == 0)|base.B2i32(I <= 0) != 0 {
		N = am
		f = u
		goto f
	}
	an = I << 1
	if an != 0 {
		goto z
	}
A:
	aU = *(*int32)(unsafe.Add(a, uint32(l8)))
	N = base.B2i32(0 < aU)
	f = u
	goto f
a:
	aT = *(*int32)(unsafe.Add(a, uint32(l8)))
	al = aT
	H = h
	goto g
h:
	y = 0
	m.StepsLeft = b - 1
	c = Fn8848(m, y, l0, l1, y, l8)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aG <= y {
		goto B
	}
	n = x
C:
	if c == 0 {
		h = n
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		goto D
	}
E:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = 0
	if base.B2i32(z == R)|base.B2i32(z == 25542640) == R {
		goto F
	}
G:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = 0
	if base.B2i32(q == 25542640)|base.B2i32(q == S)|base.B2i32(q == c+20) == S {
		goto H
	}
I:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(aJ != 19700503) != 0 {
		h = n
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aK != 19641227 {
		h = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	h = n
	goto a
B:
	m.StepsLeft = b - 1
	aH = Fn8857(m, c, l2, j+-12, l8)
	a = m.M
	b = m.StepsLeft
	n = aH
	goto C
D:
	p = P
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aI - 1
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if Q != 0 {
		p = Q
		goto J
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto I
d:
	m.StepsLeft = b - 1
	aN = Fn8533(m, l0, l1, l2, l3, l4, j+-12, l8)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ae|base.B2i32(af <= 0) != 0 {
		al = af
		H = aN
		goto g
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l8))) = s
	ag = 8637602
	m.StepsLeft = b - 1
	aO = Fn8485(m, j+-48, ag, s, s, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = l4
	m.StepsLeft = b - 1
	aP = Fn1018(m, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aP
	a6 = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a6
	m.StepsLeft = b - 1
	k = Fn8479(m, aO, j+-56, 1)
	a = m.M
	b = m.StepsLeft
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch aQ {
	case 0:
		E = ag
		goto c
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = U
	ad = 0
	goto l
c:
	m.StepsLeft = b - 1
	t = Fn8533(m, l0, l1, l2, l3, E, j+-12, l8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 25543456
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aS != 2 {
		h = t
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if o == 0 {
		h = t
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = 0
	if base.B2i32(F == aj)|base.B2i32(F == 25542640) == aj {
		goto M
	}
N:
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = 0
	if base.B2i32(G == ak)|base.B2i32(G == 25542640) == ak {
		goto O
	}
P:
	if o == 25542640 {
		h = t
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	h = t
	goto a
K:
	E = k + 19
	goto c
L:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if ah != 0 {
		goto Q
	}
	ai = 8637602
R:
	E = ai
	goto c
Q:
	ai = ah
	goto R
M:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto P
x:
	I = u
	goto y
z:
	base.MemoryCopy(m, l6, H, an)
	goto A
n:
	l = J
	goto o
p:
	au = l
	av = l6
	aw = l5
	goto r
t:
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(l6+f<<1))) = uint16(aC)
	a4 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if a4 == -124 {
		aE = aC
		goto w
	}
	w = f
	goto b
u:
	aD = -124
	goto v
}
func Fn8551(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, ae, q, r, af, s, d, t, ag, u, v, w, e, ah, x, y int32
	var ai, z, f, A, aj, B, C, D, g, ak, E, F, al, G, h, am int32
	var H, I, an, J, i, K, ao, L, N, O, j, ap, P, Q, aq, R int32
	var k, S, ar, T, U, V, l, as, W, X, at, Y, n, au, Z, aa int32
	var av, ab, o, aw, ac, ax, ad, p, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 122 {
		b = 1
		goto b
	}
	if c == 101 {
		goto c
	}
	if 97 <= base.I32_extend8_s(c) {
		goto d
	}
	switch c - 65 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	case 7:
		goto g
	case 11:
		goto h
	case 13:
		goto i
	case 19:
		goto j
	}
a:
	b = 1
b:
	return b
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ae&223 != 76 {
		goto a
	}
	q = 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r&223 == 76 {
		goto k
	}
	s = r
l:
	d = s & 255
	if base.B2i32(d == 0)|base.B2i32(d == 45) != 0 {
		b = q
		goto b
	}
	if d != 95 {
		goto a
	}
	b = q
	goto b
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	s = af
	goto l
d:
	switch c - 97 {
	case 0:
		goto m
	default:
		goto a
	case 7:
	case 11:
		goto n
	case 13:
		goto o
	case 19:
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if am&223 != 89 {
		goto a
	}
	H = 6
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if I&223 == 69 {
		goto q
	}
	J = I
r:
	i = J & 255
	if base.B2i32(i == 0)|base.B2i32(i == 45) != 0 {
		b = H
		goto b
	}
	if i != 95 {
		goto a
	}
	b = H
	goto b
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ak&223 != 76 {
		goto a
	}
	E = 5
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if F&223 == 68 {
		goto s
	}
	G = F
t:
	h = G & 255
	if base.B2i32(h == 0)|base.B2i32(h == 45) != 0 {
		b = E
		goto b
	}
	if h != 95 {
		goto a
	}
	b = E
	goto b
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A&223 != 73 {
		goto u
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	B = aj
	C = l0 + 3
v:
	if B&223 != 84 {
		goto a
	}
	D = 3
	g = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(g == 0)|base.B2i32(g == 45) != 0 {
		b = D
		goto b
	}
	if g != 95 {
		goto a
	}
	b = D
	goto b
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ah&223 != 90 {
		goto a
	}
	x = 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if y&223 == 69 {
		goto w
	}
	z = y
x:
	f = z & 255
	if base.B2i32(f == 0)|base.B2i32(f == 45) != 0 {
		b = x
		goto b
	}
	if f != 95 {
		goto a
	}
	b = x
	goto b
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if t&223 != 85 {
		goto y
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	u = ag
	v = l0 + 3
z:
	if u&223 != 82 {
		goto a
	}
	w = 2
	e = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(e == 0)|base.B2i32(e == 45) != 0 {
		b = w
		goto b
	}
	if e != 95 {
		goto a
	}
	b = w
	goto b
y:
	u = t
	v = l0 + 2
	goto z
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	z = ai
	goto x
u:
	B = A
	C = l0 + 2
	goto v
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	G = al
	goto t
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	J = an
	goto r
g:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aw&223 != 89 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ac&223 == 69 {
		goto A
	}
	ad = ac
B:
	p = ad & 255
	if base.B2i32(p == 0)|base.B2i32(p == 45)|base.B2i32(p == 95) != 0 {
		b = 6
		goto b
	}
	goto a
i:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if au&223 != 76 {
		goto a
	}
	Z = 5
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aa&223 == 68 {
		goto C
	}
	ab = aa
D:
	o = ab & 255
	if base.B2i32(o == 0)|base.B2i32(o == 45) != 0 {
		b = Z
		goto b
	}
	if o != 95 {
		goto a
	}
	b = Z
	goto b
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if as&223 != 76 {
		goto a
	}
	W = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if X&223 == 76 {
		goto E
	}
	Y = X
F:
	n = Y & 255
	if base.B2i32(n == 0)|base.B2i32(n == 45) != 0 {
		b = W
		goto b
	}
	if n != 95 {
		goto a
	}
	b = W
	goto b
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if S&223 != 73 {
		goto G
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	T = ar
	U = l0 + 3
H:
	if T&223 != 84 {
		goto a
	}
	V = 3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(l == 0)|base.B2i32(l == 45) != 0 {
		b = V
		goto b
	}
	if l != 95 {
		goto a
	}
	b = V
	goto b
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap&223 != 90 {
		goto a
	}
	P = 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if Q&223 == 69 {
		goto I
	}
	R = Q
J:
	k = R & 255
	if base.B2i32(k == 0)|base.B2i32(k == 45) != 0 {
		b = P
		goto b
	}
	if k != 95 {
		goto a
	}
	b = P
	goto b
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if K&223 != 85 {
		goto K
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	L = ao
	N = l0 + 3
L:
	if L&223 != 82 {
		goto a
	}
	O = 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(j == 0)|base.B2i32(j == 45) != 0 {
		b = O
		goto b
	}
	if j != 95 {
		goto a
	}
	b = O
	goto b
K:
	L = K
	N = l0 + 2
	goto L
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	R = aq
	goto J
G:
	T = S
	U = l0 + 2
	goto H
E:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	Y = at
	goto F
C:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	ab = av
	goto D
A:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	ad = ax
	goto B
}
func Fn8668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var i, V, W, X, Y, Z, aa, ab, ac, s, c, b, f, d, e, h int32
	var t, j, ad, u, v, w, ae, af, x, y, z, A, k, B, C, D int32
	var ag, E, F, G, l, ah, H, I, J, ai, aj, K, L, N, ak, O int32
	var al, n, o, am, an, ao, ap, P, Q, aq, ar, as, p, at, au, av int32
	var R, aw, S, T, ax, ay, az, q, U, aA, aB, aC, aD, r int32
	var aE, aF int64
	i = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(l1 == i)|(V|W) != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if X&1 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = g - 1
	Z = Fn8692(m, l0, Y+l2)
	a = m.M
	g = m.StepsLeft
	if Z == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = 1
	c = ac
	b = i
	f = aa
	d = s
	e = s
	h = i
a:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	switch h {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
		goto a
	}
b:
	m.StepsLeft = g
	return
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aD+b<<2))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 1
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aE
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto b
	}
	if r != 25542640 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto b
c:
	goto k
i:
	if f < c {
		goto n
	}
	if c < f {
		goto o
	}
	if c == 1114112 {
		goto c
	}
	q = 1
	U = 2
	aA = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(U)%32))))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+d<<(uint(U)%32))))
	c = aC
	f = aA
	d = d + q
	e = e + q
	h = q
	goto a
h:
	if c < f {
		goto p
	}
	if f < c {
		goto q
	}
	if c == 1114112 {
		goto c
	}
	p = 2
	at = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(p)%32))))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au+d<<(uint(p)%32))))
	R = 1
	c = av
	f = at
	d = d + R
	e = e + R
	h = p
	goto a
j:
	if f <= c {
		goto r
	}
	if f == 1114112 {
		goto c
	}
	O = f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = 2
	*(*int32)(unsafe.Add(a, uint32(al+b<<(uint(n)%32)))) = O
	o = 1
	am = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(n)%32))))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an+d<<(uint(n)%32))))
	c = ao
	b = b + o
	f = am
	d = d + o
	e = e + o
	h = 0
	goto a
g:
	if c < f {
		goto t
	}
	if f < c {
		goto u
	}
	if c == 1114112 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(G+b<<2-4)))
	if l < c {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	if l < H {
		goto v
	}
	I = l
w:
	K = b - 1
	L = I
x:
	N = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	c = L
	b = K
	f = ak
	d = d + N
	e = e + N
	h = 3
	goto a
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(t+b<<2-4)))
	if j < c {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ad+d<<2)))
	if j < u {
		goto y
	}
	v = j
z:
	x = b - 1
	y = v
A:
	z = 1
	c = y
	b = x
	d = d + z
	h = z
	goto a
e:
	w = 2
	*(*int32)(unsafe.Add(a, uint32(t+b<<(uint(w)%32)))) = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae+d<<(uint(w)%32))))
	x = b + 1
	y = af
	goto A
y:
	v = u
	goto z
u:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(A+b<<2-4)))
	if k < f {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	if k < B {
		goto B
	}
	C = k
C:
	E = b - 1
	F = C
D:
	b = E
	f = F
	e = e + 1
	h = 2
	goto a
f:
	D = 2
	*(*int32)(unsafe.Add(a, uint32(A+b<<(uint(D)%32)))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(D)%32))))
	E = b + 1
	F = ag
	goto D
B:
	C = B
	goto C
d:
	J = 2
	*(*int32)(unsafe.Add(a, uint32(G+b<<(uint(J)%32)))) = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+d<<(uint(J)%32))))
	K = b + 1
	L = aj
	goto x
v:
	I = H
	goto w
r:
	if c != 1114112 {
		O = c
		goto s
	}
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = 2
	*(*int32)(unsafe.Add(a, uint32(ap+b<<(uint(P)%32)))) = c
	Q = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+d<<(uint(P)%32))))
	c = ar
	b = b + Q
	d = d + Q
	h = 0
	goto a
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	f = as
	e = e + 1
	h = 3
	goto a
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = 2
	*(*int32)(unsafe.Add(a, uint32(aw+b<<(uint(S)%32)))) = f
	T = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(S)%32))))
	b = b + T
	f = ax
	e = e + T
	h = 0
	goto a
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay+d<<2)))
	c = az
	d = d + 1
	h = 3
	goto a
l:
	m.StepsLeft = g - 1
	Fn1062(m, r)
	a = m.M
	g = m.StepsLeft
	goto m
}
func Fn9381(m *base.Module) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, W, c, e, X, b, Y, o, Z, f, aa, ab, ac, w, x, ad int32
	var p, ae, af, ag, g, q, y, r, z, ah, ai, h, aj, ak, al, A int32
	var B, am, s, an, ao, C, j, ap, D, aq, ar, as, E, F, G, t int32
	var at, au, av, H, I, J, K, aw, ax, ay, az, aA, aB, k, aC int32
	var L, N, O, aD, aE, aF, P, Q, R, aG, aH, aI int64
	var S, l, T, u, U, n, V, v, aJ float64
	_, _, _ = aa, aj, aC
	i = 0
	W = m.G0
	c = W - 320
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = i
	m.StepsLeft = d - 1
	e = Fn8485(m, c, 8396335, i, i, i)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	X = Fn10589(m, e)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	b = Fn8957(m, c+40, X, e, c+300)
	a = m.M
	d = m.StepsLeft
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 25873188
	o = c + 304
	Z = m.G0
	f = Z - 16
	m.G0 = f
	if o != 0 {
		goto h
	}
i:
	m.G0 = f + 16
	aD = *(*int64)(unsafe.Add(a, uint32(c)+312))
	aE = base.I64_div_s(aD, int64(1000))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < ac {
		goto a
	}
	S = float64(1.838821689216e+17)
	aF = *(*int64)(unsafe.Add(a, uint32(c)+304))
	l = base.F64_convert_i64_s(aE + aF*1000)
	if base.F64_gt(l, S) != 0 {
		goto j
	}
	T = float64(-1.84303902528e+17)
	if base.F64_lt(l, T) != 0 {
		goto k
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	p = ad
	u = l
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	ae = p&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ae)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(af)
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag != 2 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = 0
	if base.B2i32(q == y)|base.B2i32(q == 25542640) == y {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = 0
	if base.B2i32(r == z)|base.B2i32(r == 25542640) == z {
		goto o
	}
p:
	if g == 25542640 {
		goto c
	}
	m.StepsLeft = d - 1
	Fn1062(m, g)
	a = m.M
	d = m.StepsLeft
c:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if ah <= 0 {
		goto q
	}
r:
	m.StepsLeft = d - 1
	aC = Fn8959(m, b)
	a = m.M
	d = m.StepsLeft
	m.G0 = c + 320
	m.StepsLeft = d
	return
h:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = d - 1
	aa = Fn918(m, 0, 1000, f+8)
	a = m.M
	d = m.StepsLeft
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(o))) = O
	ab = base.I32_div_u_s(base.I32_wrap_i64(L-O*N), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(ab)
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	goto a
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if w&16 != 0 {
		p = w
		u = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	goto a
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if x&16 != 0 {
		p = x
		u = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	goto a
m:
	m.StepsLeft = d - 1
	Fn1062(m, q)
	a = m.M
	d = m.StepsLeft
	goto n
o:
	m.StepsLeft = d - 1
	Fn1062(m, r)
	a = m.M
	d = m.StepsLeft
	goto p
q:
	ai = m.G0
	h = ai - 16
	m.G0 = h
	if c != 0 {
		goto s
	}
t:
	m.G0 = h + 16
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aH = base.I64_div_s(aG, int64(1000))
	al = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < al {
		goto b
	}
	U = float64(1.838821689216e+17)
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i64_s(aH + aI*1000)
	if base.F64_gt(n, U) != 0 {
		goto u
	}
	V = float64(-1.84303902528e+17)
	if base.F64_lt(n, V) != 0 {
		goto v
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	s = am
	v = n
f:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	an = s&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(an)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ao)
b:
	C = c + 300
	m.StepsLeft = d - 1
	Fn8980(m, b, 1, -80, C)
	a = m.M
	d = m.StepsLeft
	j = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if j < ap {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if D&1 == 0 {
		goto x
	}
	t = D
y:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, _consts[78])) = aJ
	if t&1 == 0 {
		goto z
	}
	K = t
A:
	if K&2 == 0 {
		goto B
	}
C:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = aB
d:
	*(*int32)(unsafe.Add(a, _consts[79])) = k
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = d - 1
	aj = Fn918(m, 0, 1000, h+8)
	a = m.M
	d = m.StepsLeft
	P = *(*int64)(unsafe.Add(a, uint32(h)+8))
	Q = 1000000000
	R = base.I64_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	ak = base.I32_div_u_s(base.I32_wrap_i64(P-R*Q), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(ak)
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	goto b
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if A&16 != 0 {
		s = A
		v = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	goto b
v:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if B&16 != 0 {
		s = B
		v = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	goto b
g:
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	k = j
	goto d
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+124))
	m.StepsLeft = d - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, b, C)
	a = m.M
	d = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < as {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if E&20 == 4 {
		goto D
	}
	F = -12
E:
	G = F&E | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(G)
	t = G
	goto y
D:
	F = -10
	goto E
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+124))
	m.StepsLeft = d - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, b, c+300)
	a = m.M
	d = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < av {
		k = j
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if H&20 == 4 {
		goto F
	}
	I = -12
G:
	J = I&H | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(J)
	K = J
	goto A
F:
	I = -10
	goto G
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	m.StepsLeft = d - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, b, c+300)
	a = m.M
	d = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < ay {
		k = j
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aA = az | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aA)
	goto C
}
func Fn9424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, at, F, G, au, f, H, av, aw, d, q, r, I, s int32
	var t, h, J, u, ax, ay, i, az, K, L, N, O, P, aA, Q, aB int32
	var R, aC, aD, v, aE, e, aF, S, aG, g, T, j, aH, U, V, aI int32
	var w, x, W, X, Y int32
	var Z, k, aa, l, ab, n, y, aJ, ac, aK, ad int64
	var z, aL, aM, ae, af, ag, A, ah, ai, B, aN, aO, aj, ak, al, C float64
	var am, an, D, aP, aQ, ao, ap, aq, E, ar, as float64
	_ = aD
	o = 0
	p = m.G0
	c = p + -64
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at <= o {
		goto g
	}
	Y = o
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return Y
g:
	*(*int32)(unsafe.Add(a, _consts[80])) = 5385
	*(*int32)(unsafe.Add(a, _consts[81])) = 1363
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < F {
		w = o
		x = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 5111
	m.StepsLeft = b - 1
	f = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
k:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = L
	V = L
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = V
	x = aI
a:
	W = 0
	if x <= W {
		goto m
	}
	X = W
n:
	Y = X
	goto h
b:
	m.StepsLeft = b - 1
	O = Fn8593(m, N, l0)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O|base.B2i32(0 < P) != 0 {
		w = O
		x = P
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Z
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aA)
	k = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	z = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l0), float64(29.530588853))), float64(8.64e+07)), float64(-4.25215872e+13))
	*(*float64)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	Fn9162(m, c)
	a = m.M
	b = m.StepsLeft
	aL = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aM = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ae = base.F64_sub(aL, aM)
	af = float64(6.283185307179586)
	ag = float64(180)
	A = base.F64_div(base.F64_mul(base.F64_sub(ae, base.F64_mul(base.F64_floor(base.F64_div(ae, af)), af)), ag), float64(3.141592653589793))
	if base.F64_gt(A, ag) != 0 {
		goto o
	}
	ah = A
p:
	if base.F64_ge(ah, float64(0)) != 0 {
		goto q
	}
	R = p + -24
	an = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = ab
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ab
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aC)
	n = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	D = base.F64_add(an, float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn9162(m, c)
	a = m.M
	b = m.StepsLeft
	aP = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ao = base.F64_sub(aP, aQ)
	ap = float64(6.283185307179586)
	aq = float64(180)
	E = base.F64_div(base.F64_mul(base.F64_sub(ao, base.F64_mul(base.F64_floor(base.F64_div(ao, ap)), ap)), aq), float64(3.141592653589793))
	if base.F64_gt(E, aq) != 0 {
		goto s
	}
	ar = E
t:
	if base.F64_lt(ar, float64(0)) != 0 {
		an = D
		goto r
	}
	as = D
u:
	aD = 25956788
	y = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_trunc(as), float64(4.25215872e+13)))
	if 0 <= y {
		goto v
	}
	ac = -1
	aK = base.I64_div_u_s(y^ac, int64(86400000))
	ad = aK ^ ac
w:
	v = base.I32_wrap_i64(ad) + 1
	aE = m.G0
	e = aE - 32
	m.G0 = e
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aF {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	if S != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 5111
	*(*int32)(unsafe.Add(a, _consts[81])) = 1363
	m.StepsLeft = b - 1
	g = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
z:
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
c:
	m.G0 = e + 32
	V = v
	goto l
i:
	au = *(*int32)(unsafe.Add(a, uint32(G)+4))
	N = au
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	H = 0
	av = 3
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw <= H {
		goto A
	}
B:
	i = 0
d:
	*(*int32)(unsafe.Add(a, _consts[82])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az <= 0 {
		N = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K != 0 {
		goto C
	}
D:
	if f != 25542640 {
		goto E
	}
F:
	goto k
A:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	r = q * 12
	if r == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		goto I
	}
	t = s
J:
	h = t
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	J = h + 12
	if uint32(J) < uint32(r+t) {
		h = J
		goto K
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(q), float32(0.5)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < ay {
		goto e
	}
	i = d
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	i = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto B
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
H:
	I = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	t = I
	goto J
C:
	m.StepsLeft = b - 1
	Fn8591(m, K)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto F
o:
	ah = base.F64_add(A, float64(-360))
	goto p
q:
	Q = p + -24
	ai = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = aa
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aa
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aB)
	l = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	B = base.F64_add(ai, float64(-8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn9162(m, c)
	a = m.M
	b = m.StepsLeft
	aN = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aO = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aj = base.F64_sub(aN, aO)
	ak = float64(6.283185307179586)
	al = float64(180)
	C = base.F64_div(base.F64_mul(base.F64_sub(aj, base.F64_mul(base.F64_floor(base.F64_div(aj, ak)), ak)), al), float64(3.141592653589793))
	if base.F64_gt(C, al) != 0 {
		goto M
	}
	am = C
N:
	if base.F64_ge(am, float64(0)) != 0 {
		ai = B
		goto L
	}
	as = B
	goto u
M:
	am = base.F64_add(C, float64(-360))
	goto N
s:
	ar = base.F64_add(E, float64(-360))
	goto t
v:
	aJ = base.I64_div_u_s(y, int64(86400000))
	ad = aJ
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	m.StepsLeft = b - 1
	Fn8594(m, e+28, U, e+16, e+12, 0, l1)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	aG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = aG
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25866080
	T = 0
	m.StepsLeft = b - 1
	j = Fn8588(m, 5112, 4746, T, 3, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH <= T {
		U = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25866080
	if j != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto z
O:
	m.StepsLeft = b - 1
	Fn8591(m, j)
	a = m.M
	b = m.StepsLeft
	goto P
m:
	X = w
	goto n
}
func Fn9512(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, u, n, G, g, d, e, H, I, J, K, L, N, O, P, Q int32
	var h, R, S, T, U, V, v, W, o, X, Y, i, Z, w, x, y int32
	var z, aa, ab, ac, p, ad, ae, af, as, c, ag, q, ah, ai, A, B int32
	var at, au, C, aj, f, ak, al, D, r, am, j, s, t, an, ao, ap int32
	var aq, k, l, av int32
	var E, ar int64
	F = 0
	u = 24
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = F
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 2
	g = base.I32_div_s(n+u, G)
	d = *(*int32)(unsafe.Add(b, uint32(g<<(uint(G)%32))+uint32(_consts[85])))
	m.StepsLeft = a - 1
	e = Fn1018(m, d)
	b = m.M
	a = m.StepsLeft
	if e <= 0 {
		goto a
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if H < 99 {
		goto a
	}
	if H != 99 {
		goto b
	}
	if e == 1 {
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(d)+1)))
	if I < 117 {
		goto a
	}
	if I != 117 {
		goto b
	}
	if e == 2 {
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if J < 114 {
		goto a
	}
	if J != 114 {
		goto b
	}
	if e == 3 {
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(d)+3)))
	if K < 114 {
		goto a
	}
	if K != 114 {
		goto b
	}
	if e == 4 {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(d)+4)))
	if L < 101 {
		goto a
	}
	if L != 101 {
		goto b
	}
	if e == 5 {
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(b, uint32(d)+5)))
	if N < 110 {
		goto a
	}
	if N != 110 {
		goto b
	}
	if e == 6 {
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(d)+6)))
	if O < 99 {
		goto a
	}
	if O != 99 {
		goto b
	}
	if e == 7 {
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(d)+7)))
	if P < 121 {
		goto a
	}
	if P != 121 {
		goto b
	}
	if e == 8 {
		h = g
		goto j
	}
b:
	if n < g {
		F = n
		u = g
		goto h
	}
k:
	h = -1
j:
	*(*uint8)(unsafe.Add(b, uint32(l0)+10)) = uint8(h)
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	R = base.I32_wrap_i64(E)
	S = h << 24 >> 22
	T = *(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[86])))
	U = *(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[87])))
	if U <= T {
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	v = U
	W = T
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = W
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = o + v
	Y = 2
	i = base.I32_div_s(X, Y)
	Z = *(*int32)(unsafe.Add(b, uint32(i<<(uint(Y)%32))+uint32(_consts[88])))
	m.StepsLeft = a - 1
	w = Fn1018(m, Z)
	b = m.M
	a = m.StepsLeft
	if w <= 0 {
		goto n
	}
	x = V
	y = R
	z = Z
	aa = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == 0 {
		goto g
	}
	ab = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	ac = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	if ab < ac {
		goto p
	}
	if ac < ab {
		goto g
	}
	p = 1
	ad = aa - p
	if ad != 0 {
		x = x - p
		y = y + p
		z = z + p
		aa = ad
		goto o
	}
	ae = w
q:
	if V <= ae {
		goto r
	}
p:
	af = i + 1
	if af < v {
		o = af
		goto m
	}
e:
	m.StepsLeft = a - 1
	c = Fn1061(m, 64)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	C = -1
	aj = h << 24 >> 22
	f = *(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[86])))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[87])))
	if ak <= f {
		k = f
		l = C
		goto d
	}
	al = f
	D = ak
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = al
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 2
	j = base.I32_div_s(r+D, am)
	s = *(*int32)(unsafe.Add(b, uint32(j<<(uint(am)%32))+uint32(_consts[88])))
	m.StepsLeft = a - 1
	t = Fn1018(m, s)
	b = m.M
	a = m.StepsLeft
	if t <= 0 {
		goto c
	}
	an = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	if an < 88 {
		goto c
	}
	if an != 88 {
		goto f
	}
	if t == 1 {
		goto c
	}
	ao = int32(*(*int8)(unsafe.Add(b, uint32(s)+1)))
	if ao < 88 {
		goto c
	}
	if ao != 88 {
		goto f
	}
	if t == 2 {
		goto c
	}
	ap = int32(*(*int8)(unsafe.Add(b, uint32(s)+2)))
	if ap < 88 {
		goto c
	}
	if base.B2i32(ap != 88)|base.B2i32(t != 3) != 0 {
		goto f
	}
	k = f
	l = j
d:
	av = l - k
	*(*uint16)(unsafe.Add(b, uint32(l0)+8)) = uint16(av)
	m.StepsLeft = a
	return
a:
	Q = g + 1
	if Q < u {
		n = Q
		goto i
	}
	goto k
g:
	if o < i {
		v = i
		W = o
		goto l
	}
	goto e
r:
	if uint32(X+3) < 2 {
		goto e
	}
	as = *(*int32)(unsafe.Add(b, uint32(h<<24>>22)+uint32(_consts[86])))
	k = as
	l = i
	goto d
n:
	ae = 0
	goto q
w:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto t
s:
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = ar
	ag = 0
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = ag
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(ag)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 8
	*(*int64)(unsafe.Add(b, uint32(c))) = ar
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 20
	if 4294967296 <= uint64(E) {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	au = 65535
	*(*uint16)(unsafe.Add(b, uint32(l0)+8)) = uint16(au)
	m.StepsLeft = a
	return
x:
	q = base.I32_wrap_i64(int64(uint64(E) >> 32))
	ah = q + 1
	if ah == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	A = Fn1061(m, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = A
	if A == 0 {
		goto w
	}
	B = A
A:
	if q != 0 {
		goto B
	}
C:
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(B+q))) = uint8(at)
	goto y
z:
	ai = 25542640
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = ai
	B = ai
	goto A
B:
	base.MemoryCopy(m, B, R, q)
	goto C
D:
	k = f
	l = C
	goto d
E:
	if r < j {
		al = r
		D = j
		goto u
	}
	goto D
f:
	goto E
c:
	aq = j + 1
	if aq < D {
		r = aq
		goto v
	}
	k = f
	l = C
	goto d
}
func Fn9525(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, Z, aa, ab, ac, ad, ae, af, u, v, ag, c, e, ah, ai int32
	var aj, ak, g, w, al, x, k, am, an, ao, y, z, A, ap, aq, ar int32
	var B, p, as, at, au, C, D, E, av, aw, ax, ay, az, h, aA, aB int32
	var aC, F, aD, aE, G, aF, aG, H, aH, l, aI, I, J, q, K, L int32
	var N, O, aJ, i, aK, aL, r, aM, P, n, aN, s, aO, Q, R, aP int32
	var aQ, S, aR, T, aS, U int32
	var V, o, f float64
	var W, aT, X, j, t, aU, aV int64
	_, _, _, _, _, _, _, _, _, _, _ = ak, al, ap, ar, av, ax, aB, aD, aF, aH, aM
	Y = m.G0
	d = Y - 112
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		f = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto h
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = W
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = W
	*(*uint16)(unsafe.Add(a, uint32(d)+104)) = uint16(u)
	v = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = v
	ag = m.G0
	c = ag - 16
	m.G0 = c
	e = d + 8
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ai&1 != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto k
	}
	x = 1
	k = g - x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == x {
		goto l
	}
	if 15 < uint32(k) {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	y = base.I32_wrap_i64(int64(uint64(aT)>>(uint(base.I64_extend_i32_u(k<<2))%64))) & 15
m:
	z = base.I32_extend8_s(y) + 48
	if 65535 < uint32(z) {
		goto n
	}
	A = z
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	m.StepsLeft = b - 1
	ap = Fn8749(m, e, c+4, 0, 1)
	a = m.M
	b = m.StepsLeft
n:
	if 2 <= g {
		goto p
	}
q:
	aw = 69
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aw)
	m.StepsLeft = b - 1
	ax = Fn8749(m, e, c+4, 0, 1)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = ay + (az + k)
	if h == -2147483648 {
		goto r
	}
	if h < 0 {
		goto s
	}
	aE = 43
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aE)
	G = c + 4
	m.StepsLeft = b - 1
	aF = Fn8749(m, e, G, 0, 1)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		l = h
		goto d
	}
	aG = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aG)
	H = 0
	m.StepsLeft = b - 1
	aH = Fn8749(m, e, G, H, 1)
	a = m.M
	b = m.StepsLeft
	l = H
d:
	if l == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if I < 0 {
		goto t
	}
	J = I >> 5
u:
	q = l
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + 4
	L = 10
	N = base.I32_div_s(q, L)
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = q - N*L
	O = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aJ + 48
	if uint32(i) <= 65535 {
		goto w
	}
	if 1114111 < uint32(i) {
		r = 0
		goto e
	}
	aK = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aK)
	aL = int32(uint32(i)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aL)
	r = 2
e:
	m.StepsLeft = b - 1
	aM = Fn8759(m, e, J, O, c+12, O, r)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < P {
		q = P
		goto v
	}
b:
	m.G0 = c + 16
	n = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	if n&17 != 0 {
		s = 0
		goto f
	}
	if n&2 != 0 {
		s = d + 14
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = aN
f:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n < 0 {
		goto x
	}
	Q = n >> 5
y:
	R = 4
	m.StepsLeft = b - 1
	o = Fn10900(m, d+72, s, Q, d+R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25837860
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aP&R == 0 {
		f = o
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = aQ - 4
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aR - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		f = o
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = aS - 4
	if U == 25542640 {
		f = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	f = o
a:
	m.G0 = d + 112
	m.StepsLeft = b
	return f
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if af&1 != 0 {
		goto z
	}
	V = math.Float64frombits(uint64(0x7ff0000000000000))
A:
	f = V
	goto a
z:
	V = math.Float64frombits(uint64(0xfff0000000000000))
	goto A
i:
	aj = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aj)
	m.StepsLeft = b - 1
	ak = Fn8749(m, e, c+4, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	w = 25882436
	m.StepsLeft = b - 1
	al = Fn8749(m, e, w, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto b
c:
	A = 48
	goto o
l:
	if g <= 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+k))))
	y = ao
	goto m
p:
	aq = 46
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aq)
	m.StepsLeft = b - 1
	ar = Fn8749(m, e, c+4, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = g - 2
	X = base.I64_extend_i32_u(B)
	p = B
	j = X
	t = X << 2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as == 1 {
		goto C
	}
	if 15 < uint64(j) {
		goto g
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	C = base.I32_wrap_i64(int64(uint64(aV)>>(uint(t)%64))) & 15
D:
	D = base.I32_extend8_s(C) + 48
	if 65535 < uint32(D) {
		goto E
	}
	E = D
F:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	m.StepsLeft = b - 1
	av = Fn8749(m, e, c+4, 0, 1)
	a = m.M
	b = m.StepsLeft
E:
	if 0 < j {
		p = p - 1
		j = j - 1
		t = t - 4
		goto B
	}
	goto q
g:
	E = 48
	goto F
C:
	aU = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	if aU <= j {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+p))))
	C = au
	goto D
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aA&17 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn8749(m, e, 25882446, 0, 11)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	aC = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aC)
	F = 0
	m.StepsLeft = b - 1
	aD = Fn8749(m, e, c+4, F, 1)
	a = m.M
	b = m.StepsLeft
	l = F - h
	goto d
t:
	J = aI
	goto u
w:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(i)
	r = 1
	goto e
x:
	Q = aO
	goto y
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, b, y, z, A, B, ad, r, C, ae, af, ag, D, E, F, ah int32
	var o, s, G, ai, aj, f, H, e, ak, d, al, h, i, j, k, am int32
	var t, I, J, p, an, ao, K, q, ap, L, aq, N, ar, as, at, g int32
	var l, n, O, P, u, Q, au, R, S, T, v, U, V, av, w, W int32
	var aw, x, X, ax, Y, ay, Z, aa, ab int32
	var az int64
	ac = m.G0
	b = ac - 160
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto h
	}
	ab = y
i:
	m.G0 = b + 160
	m.StepsLeft = c
	return ab
h:
	z = -1
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if A < 0 {
		r = z
		goto b
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if B < 0 {
		r = z
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[86])))
	r = ad + B
b:
	C = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[88])))
	m.StepsLeft = c - 1
	ae = Fn1018(m, C)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < af {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	if ag != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	m.StepsLeft = c - 1
	Fn9562(m, l2)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[90])) = E
	if E <= 0 {
		goto c
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = 25883410
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 45
	G = b + 96
	m.StepsLeft = c - 1
	Fn9570(m, G, b+8, l2)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	aj = m.G0
	f = aj - 48
	m.G0 = f
	H = 4
	e = l1 + H
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	d = G | H
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(j)
	k = l1 + 20
	if k != h {
		goto m
	}
	t = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	I = i << 2
	if I != 0 {
		goto n
	}
o:
	J = 0
	if base.B2i32(j == J)|base.B2i32(h == 25542640) == J {
		goto p
	}
q:
	p = t
r:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ao)
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = d + 16
	if K != q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = ap << 2
	if L != 0 {
		goto t
	}
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aq == 0 {
		g = p
		l = i
		n = j
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 25542640 {
		g = p
		l = i
		n = j
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = ar
	l = at
	n = as
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	O = f + 16
	if O != g {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	P = l << 2
	if P != 0 {
		goto w
	}
x:
	if n == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
e:
	m.G0 = f + 48
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Q = 0
	if base.B2i32(u == Q)|base.B2i32(u == 25542640) == Q {
		goto y
	}
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = au
	az = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = az
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R < S {
		goto A
	}
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ax == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
f:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ay == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa != 25542640 {
		goto C
	}
D:
	ab = l1
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = 25883410
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ah = *(*int32)(unsafe.Add(a, _consts[91]))
	o = ah
	goto d
k:
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	if D <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	goto l
m:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	p = h
	goto r
n:
	base.MemoryCopy(m, t, k, I)
	goto o
p:
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	g = p
	l = i
	n = j
	goto a
t:
	base.MemoryCopy(m, k, q, L)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	goto e
w:
	base.MemoryCopy(m, q, O, P)
	goto x
y:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	T = 0
	v = T
	U = S
	V = T
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = *(*int32)(unsafe.Add(a, uint32(av+v)))
	W = 0
	if base.B2i32(w == W)|base.B2i32(w == 25542640) == W {
		goto F
	}
	x = U
G:
	X = V + 1
	if X < x {
		v = v + 4
		U = x
		V = X
		goto E
	}
	goto B
F:
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	x = aw
	goto G
C:
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto D
}
func Fn9642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, c, Q, d, R, e, S, T, U, f, V, g, W, h, X int32
	var Y, Z, i, aa, j, ab, k, ac, ad, ae, l, af, n, ag, o, ah int32
	var ai, aj, p, ak, q, al, r, am, an, ao, s, ap, t, aq, u, ar int32
	var as, at, v, au, w, av, x, aw, ax, ay, y, az, z, aA, A, aB int32
	var aC, aD, B, aE, C, aF, D, aG, aH, aI, E, aJ, F, aK, G, aL int32
	var aM, aN, H, aO, I, aP, J, aQ, aR, aS, K, aT, L, aU, N, aV int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25885092
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if O&4 == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		c = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(c)))
		d = Q - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			e = R - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if T&4 == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		f = U - 4
		V = *(*int32)(unsafe.Add(a, uint32(f)))
		g = V - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			W = *(*int32)(unsafe.Add(a, uint32(l1)+80))
			h = W - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+132)))
	if Y&4 == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+144))
		i = Z - 4
		aa = *(*int32)(unsafe.Add(a, uint32(i)))
		j = aa - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			ab = *(*int32)(unsafe.Add(a, uint32(l1)+144))
			k = ab - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+132)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l1)+140)) = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	if ad&4 == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+208))
		l = ae - 4
		af = *(*int32)(unsafe.Add(a, uint32(l)))
		n = af - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			ag = *(*int32)(unsafe.Add(a, uint32(l1)+208))
			o = ag - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+196)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(l1)+204)) = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+260)))
	if ai&4 == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(l1)+272))
		p = aj - 4
		ak = *(*int32)(unsafe.Add(a, uint32(p)))
		q = ak - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			al = *(*int32)(unsafe.Add(a, uint32(l1)+272))
			r = al - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+260)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(l1)+268)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+324)))
	if an&4 == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(l1)+336))
		s = ao - 4
		ap = *(*int32)(unsafe.Add(a, uint32(s)))
		t = ap - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			aq = *(*int32)(unsafe.Add(a, uint32(l1)+336))
			u = aq - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+324)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(l1)+332)) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+388)))
	if as&4 == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(l1)+400))
		v = at - 4
		au = *(*int32)(unsafe.Add(a, uint32(v)))
		w = au - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			av = *(*int32)(unsafe.Add(a, uint32(l1)+400))
			x = av - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+388)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(l1)+396)) = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+452)))
	if ax&4 == 0 {
	} else {
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+464))
		y = ay - 4
		az = *(*int32)(unsafe.Add(a, uint32(y)))
		z = az - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			aA = *(*int32)(unsafe.Add(a, uint32(l1)+464))
			A = aA - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+452)) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(l1)+460)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+516)))
	if aC&4 == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(l1)+528))
		B = aD - 4
		aE = *(*int32)(unsafe.Add(a, uint32(B)))
		C = aE - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			aF = *(*int32)(unsafe.Add(a, uint32(l1)+528))
			D = aF - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+516)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(l1)+524)) = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+580)))
	if aH&4 == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(l1)+592))
		E = aI - 4
		aJ = *(*int32)(unsafe.Add(a, uint32(E)))
		F = aJ - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			aK = *(*int32)(unsafe.Add(a, uint32(l1)+592))
			G = aK - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+580)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(l1)+588)) = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+644)))
	if aM&4 == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(l1)+656))
		H = aN - 4
		aO = *(*int32)(unsafe.Add(a, uint32(H)))
		I = aO - 1
		*(*int32)(unsafe.Add(a, uint32(H))) = I
		if I != 0 {
		} else {
			aP = *(*int32)(unsafe.Add(a, uint32(l1)+656))
			J = aP - 4
			if J == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, J)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+644)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+708)))
	if aR&4 == 0 {
	} else {
		aS = *(*int32)(unsafe.Add(a, uint32(l1)+720))
		K = aS - 4
		aT = *(*int32)(unsafe.Add(a, uint32(K)))
		L = aT - 1
		*(*int32)(unsafe.Add(a, uint32(K))) = L
		if L != 0 {
		} else {
			aU = *(*int32)(unsafe.Add(a, uint32(l1)+720))
			N = aU - 4
			if N == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+708)) = uint16(aV)
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = 0
	m.StepsLeft = b
	return l0
}
func Fn10082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, b, Y, Z, aa, ab, v, ac, w, ad, x, ae, f, af, d, ag int32
	var y, ah, k, ai, p, z, A, aj, q, B, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, C, av, D, E, F, h, G, H, I, aw, ax int32
	var ay, az, aA, aB, aC, J, l, g, K, L, i, aD, n, r, aE, N int32
	var aF, O, aG, aH, aI, aJ, P, aK, o, s, aL, aM, Q, aN, aO, aP int32
	var R, aQ, aR, aS, e, aT, aU, S, T, aV, U, aW, V, W int32
	var j, t, aX, u int64
	var aY float64
	_, _ = aS, aT
	X = m.G0
	b = X - 432
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Z == 0 {
		goto k
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(f)
	af = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	d = b + 296
	if d != l1 {
		goto l
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn9548(m, au+752, b+8, l4)
	a = m.M
	c = m.StepsLeft
	if l3 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < C {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = E
	if D < E {
		goto n
	}
	F = D >> 5
o:
	m.StepsLeft = c - 1
	h = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857492
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	m.StepsLeft = c - 1
	H = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	if H == G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
e:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(I)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	m.StepsLeft = c - 1
	aw = Fn9495(m, b+8, b+400, I)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	l = l3
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+388))
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if base.B2i32(g == K)|base.B2i32(K < L) != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i == 0 {
		goto r
	}
	if i&3 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
t:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = c - 1
	m.T0[aH].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 25837912
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aP != 0 {
		goto u
	}
	R = b + 16
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aR = *(*int32)(unsafe.Add(a, uint32(b+400)+4))
	m.StepsLeft = c - 1
	aS = Fn8749(m, aR, aN<<1+R, 0, aQ)
	a = m.M
	c = m.StepsLeft
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = 25887292
	m.StepsLeft = c - 1
	aT = Fn9506(m, b+360)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 25882208
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+344)))
	if aU == 1 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879664
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aV == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if U == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
h:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aW != 1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V != 25542640 {
		goto y
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if W == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b + 432
	m.StepsLeft = c
	return l2
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aa&4 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = ab - 4
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ac - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	x = ad - 4
	if x == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
c:
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto b
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ag == 1 {
		goto A
	}
B:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ai == 1 {
		goto C
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aX
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aq)
	aY = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aY
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = at
	goto m
A:
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if y != 25542640 {
		goto D
	}
E:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(ah)
	goto B
D:
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
	goto E
C:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto F
	}
	q = k
	B = f
G:
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, B, ak, q)
	goto i
F:
	z = 1
	m.StepsLeft = c - 1
	A = Fn1063(m, z, p)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = aj
	B = A
	goto G
n:
	F = av
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 7
	goto e
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+412))
	az = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.StepsLeft = c - 1
	m.T0[aB].(func(*base.Module, int32, int32, int32, int32))(m, b+376, ax, ay, az)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aC = Fn9495(m, b+8, b+400, 0)
	a = m.M
	c = m.StepsLeft
	if aC != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	J = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if J == 0 {
		goto a
	}
	l = J
	goto q
d:
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if s != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	if o != 0 {
		goto J
	}
	Q = -1
K:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	goto a
r:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = c - 1
	m.T0[aJ].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	P = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if P < aK {
		goto a
	}
	o = P
	goto d
j:
	if g == 0 {
		goto a
	}
	goto t
g:
	if L <= 0 {
		o = g
		goto d
	}
	goto j
L:
	n = aD + 12
	r = 2
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r+1 < i {
		goto N
	}
	N = 0
O:
	aF = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if aF < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	goto j
s:
	if i < 3 {
		o = g
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	goto L
N:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	N = aE
	goto O
P:
	O = r + 4
	if i <= O {
		goto g
	}
	n = n + 16
	r = O
	goto M
H:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = c - 1
	m.T0[aM].(func(*base.Module, int32))(m, s)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	Q = 0
	goto K
u:
	R = aO
	goto v
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)+336))
	if S != 25542640 {
		goto Q
	}
R:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+344)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = T
	goto x
Q:
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
	goto R
y:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto z
}
func Fn10352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, l, b, ab, n, ac, ad, ae, z, A, g, B, af, c, ag, C int32
	var D, e, o, E, F, ah, G, H, ai, p, q, aj, I, ak, al, J int32
	var K, am, an, ao, L, N, ap, aq, ar, r, O, P, f, as, Q, R int32
	var at, s, S, au, T, i, t, u, av, v, U, V, w, aw, j, W int32
	var x, ax, y, ay, X, Y, az, Z, aa, aA int32
	var h, aB, aC int64
	_ = av
	k = 0
	l = m.G0
	b = l + -64
	m.G0 = b
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(ab) <= 31 {
		goto g
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ac)
	if l3&512 != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	z = ae
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25899412
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25899388
	g = l + -32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	B = l + -52
	af = m.G0
	c = af - 48
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < A {
		goto j
	}
	D = C >> 5
k:
	if D == 0 {
		goto a
	}
	e = 0
	o = k
	E = k
	F = k
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	switch o {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = d - 1
	Fn9733(m, c+32, c, l1, l5)
	a = m.M
	d = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < am {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = *(*int32)(unsafe.Add(a, uint32(c)+44))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.StepsLeft = d - 1
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32))(m, B, L, N, l5)
	a = m.M
	d = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ar <= 0 {
		e = ao
		o = an
		E = N
		F = L
		goto l
	}
a:
	m.G0 = c + 48
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(P)
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == r {
		goto p
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = g
	S = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25898160
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4
	t = l0 + 42
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	av = base.B2i32(i < u)
	if i < u {
		goto c
	}
	if T < 0 {
		goto r
	}
	v = T >> 5
s:
	if v < 4 {
		goto c
	}
	U = 1
	V = v + U
	m.StepsLeft = d - 1
	w = Fn1061(m, V<<(uint(U)%32))
	a = m.M
	d = m.StepsLeft
	if w == 0 {
		j = t
		goto d
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	j = w
d:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	x = base.I32_extend16_s(W)
	if W&17 != 0 {
		y = 0
		goto e
	}
	if x&2 != 0 {
		y = f + 6
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = ax
e:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x < 0 {
		goto t
	}
	X = x >> 5
u:
	Y = X << 1
	if Y != 0 {
		goto v
	}
w:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if Z < 0 {
		goto x
	}
	aa = Z >> 5
y:
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(j+aa<<1))) = uint16(aA)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25899412
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25899388
	if S|base.B2i32(s == 25542640) != 0 {
		goto f
	}
	m.StepsLeft = d - 1
	Fn1062(m, s)
	a = m.M
	d = m.StepsLeft
f:
	m.G0 = b - -64
	m.StepsLeft = d
	return
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25898160
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 42
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	goto f
h:
	z = 0
	goto i
j:
	D = ag
	goto k
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if G < 0 {
		goto A
	}
	H = G >> 5
B:
	if 0 < H {
		goto b
	}
	goto a
A:
	H = ah
	goto B
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if J < 0 {
		goto C
	}
	K = J >> 5
D:
	if K <= e {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if p < 0 {
		goto E
	}
	q = p >> 5
F:
	if base.B2i32(uint32(q) <= uint32(e))|base.B2i32(e != q-1) != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p&2 != 0 {
		goto G
	}
	I = aj
H:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+I))))
	if ak != 39 {
		goto b
	}
	goto a
E:
	q = ai
	goto F
G:
	I = l1 + 6
	goto H
C:
	K = al
	goto D
p:
	Q = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = O << 2
	if R != 0 {
		goto I
	}
J:
	s = r
	S = base.B2i32(P == 0)
	goto q
I:
	base.MemoryCopy(m, Q, g, R)
	goto J
c:
	if i < u {
		goto z
	}
	j = t
	goto d
r:
	v = au
	goto s
t:
	X = ay
	goto u
v:
	base.MemoryCopy(m, j, y, Y)
	goto w
x:
	aa = az
	goto y
}
func Fn10786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var D, ai, g, E, s, aj, ak, al, F, t, am, an, ao, b, G, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, H, f, n, aI, I, aJ, J, aK, K, aL, aM, L, aN, N int32
	var aO, O, aP, aQ, P, aR, Q, aS, R, aT, j, S, aU, o, h, u int32
	var v, k, T, aV, w, U, aW, aX, x, y, V, W, aY, X, p, aZ int32
	var a0, Y, a1, Z, a2, aa, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, c, d, q, bD, r, i int32
	var z, ab, ac, ad, bE, A, ae, bF, B, af, ag, bG, ah, C, l int32
	D = 0
	ai = m.G0
	g = ai - 80
	m.G0 = g
	E = -1
	if l0 == D {
		l = E
		goto b
	}
	m.StepsLeft = e - 1
	s = Fn899(m, l0, 25868596, 25904588, 0)
	a = m.M
	e = m.StepsLeft
	if s != 0 {
		goto n
	}
	F = 0
	m.StepsLeft = e - 1
	t = Fn899(m, l0, 25868596, 25902868, F)
	a = m.M
	e = m.StepsLeft
	if t == F {
		l = E
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+132))
	m.StepsLeft = e - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	e = m.StepsLeft
	b = ao
o:
	G = 0
	switch l1 {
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
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	case 18:
		goto H
	case 19:
		goto I
	case 20:
		goto J
	case 21:
		goto K
	case 22, 23, 24:
		goto L
	case 25, 26, 27:
		goto M
	case 28:
		goto N
	case 29:
		goto O
	case 30:
		goto P
	case 31:
		goto Q
	default:
		c = G
		d = D
	}
a:
	if c <= l2 {
		l = G
		goto b
	}
	q = d + l2<<6
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if r < 0 {
		goto R
	}
	i = r >> 5
S:
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < z {
		goto c
	}
	ab = 1
	if l4 != 0 {
		goto T
	}
	ac = ab
U:
	ad = 0
	if base.B2i32(ac == ad)|(r&1|base.B2i32(l4 < ad)) != 0 {
		C = ab
		goto k
	}
	if base.B2i32(l4 < i)|base.B2i32(i <= 0) != 0 {
		B = z
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if r&2 != 0 {
		goto V
	}
	A = bE
W:
	if A == l3 {
		B = z
		goto l
	}
	ae = i << 1
	if ae != 0 {
		goto X
	}
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	B = bF
l:
	af = 0
	if base.B2i32(i < af)|base.B2i32(af < B) != 0 {
		goto c
	}
	if uint32(i) < uint32(l4) {
		goto Z
	}
	if l4 == i {
		goto aa
	}
	ah = 15
ab:
	C = ah
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	l = i
b:
	m.G0 = g + 80
	m.StepsLeft = e
	return l
n:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+136))
	m.StepsLeft = e - 1
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	e = m.StepsLeft
	b = al
	goto o
M:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c = bC
	d = bB
	goto a
L:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	c = bA
	d = bz
	goto a
O:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	by = *(*int32)(unsafe.Add(a, uint32(b)+272))
	c = by
	d = bx
	goto a
I:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c = bw
	d = bv
	goto a
H:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c = bu
	d = bt
	goto a
N:
	br = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c = bs
	d = br
	goto a
G:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	c = bq
	d = bp
	goto a
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	c = bo
	d = bn
	goto a
E:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c = bm
	d = bl
	goto a
K:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = bk
	d = bj
	goto a
D:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = bi
	d = bh
	goto a
C:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = bg
	d = bf
	goto a
B:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = be
	d = bd
	goto a
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = bc
	d = bb
	goto a
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = ba
	d = a9
	goto a
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = a8
	d = a7
	goto a
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = a6
	d = a5
	goto a
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = a4
	d = a3
	goto a
v:
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25837860
	if l3|l4 != 0 {
		goto ac
	}
ad:
	m.StepsLeft = e - 1
	j = Fn8750(m, g+16, b+352, 1)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	S = g + 12
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if o < 0 {
		goto ae
	}
	h = o >> 5
af:
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < u {
		goto d
	}
	v = 1
	if o&v|base.B2i32(l4 < 0) != 0 {
		p = v
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	if k != 0 {
		goto ag
	}
	T = l4
ah:
	if T != 0 {
		p = v
		goto e
	}
	if base.B2i32(l4 < h)|base.B2i32(h <= 0) != 0 {
		x = k
		y = u
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if o&2 != 0 {
		goto ai
	}
	w = aV
aj:
	if w == k {
		x = k
		y = u
		goto m
	}
	U = h << 1
	if U != 0 {
		goto ak
	}
al:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	x = aX
	y = aW
m:
	V = 0
	if base.B2i32(h < V)|base.B2i32(V < y) != 0 {
		goto d
	}
	if uint32(h) < uint32(l4) {
		goto am
	}
	if l4 == h {
		goto an
	}
	X = 15
ao:
	p = X
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aZ&4 == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Y = a0 - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aa = a2 - 4
	if aa == 25542640 {
		goto f
	}
	m.StepsLeft = e - 1
	Fn1062(m, aa)
	a = m.M
	e = m.StepsLeft
f:
	l = h
	goto b
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = aG
	d = aF
	goto a
P:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	c = aE
	d = aD
	goto a
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = aC
	d = aB
	goto a
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = aA
	d = az
	goto a
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = ay
	d = ax
	goto a
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = aw
	d = av
	goto a
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = au
	d = at
	goto a
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = as
	d = ar
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = aq
	d = ap
	goto a
ac:
	H = 16
	f = g + H
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if n&H == 0 {
		goto ap
	}
g:
	goto ad
ap:
	if l3 == 0 {
		goto aq
	}
	if l4 < 0 {
		goto ar
	}
	if n&4 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = aQ - 4
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = aS - 4
	if R == 25542640 {
		goto h
	}
	m.StepsLeft = e - 1
	Fn1062(m, R)
	a = m.M
	e = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l3
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	goto g
aq:
	if n&4 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = aI - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	K = aK - 4
	if K == 25542640 {
		goto i
	}
	m.StepsLeft = e - 1
	Fn1062(m, K)
	a = m.M
	e = m.StepsLeft
i:
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aL)
	goto g
ar:
	if n&4 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = aM - 4
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aN - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = aO - 4
	if O == 25542640 {
		goto j
	}
	m.StepsLeft = e - 1
	Fn1062(m, O)
	a = m.M
	e = m.StepsLeft
j:
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aP)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto g
ae:
	h = aU
	goto af
ag:
	T = 0
	goto ah
ai:
	w = j + 6
	goto aj
ak:
	base.MemoryCopy(m, k, w, U)
	goto al
am:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(x+h<<1))) = uint16(W)
	aY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aY == -124 {
		p = W
		goto e
	}
	goto d
an:
	X = -124
	goto ao
R:
	i = bD
	goto S
T:
	ac = l3
	goto U
V:
	A = q + 6
	goto W
X:
	base.MemoryCopy(m, l3, A, ae)
	goto Y
Z:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+i<<1))) = uint16(ag)
	bG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bG == -124 {
		C = ag
		goto k
	}
	goto c
aa:
	ah = -124
	goto ab
}
func Fn10981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, ai, I, J, x, aj, K, o, ak, al, y, L, am, N, an int32
	var O, P, Q, l, h, n, ao, z, A, ap, aq, B, ar, R, e, as int32
	var d, f, C, S, T, U, V, g, p, at, q, W, X, Y, au, av int32
	var aw, r, ax, i, s, Z, aa, ab, ay, az, D, aA, t, aB, aC, aD int32
	var ac, u, aE, E, aF, aG, ad, aH, aI, ae, aJ, aK, aL, aM, F, G int32
	var H, aN, aO int32
	var aP, af, v, j, w, k, ag, aQ, aR, aS int64
	ah = m.G0
	b = ah - 448
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(ai-I)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = l4
	x = *(*int32)(unsafe.Add(a, uint32(J+16)))
	aP = *(*int64)(unsafe.Add(a, uint32(J+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = b + 408 | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	o = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = x & 255
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = x >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = int32(uint32(x)>>(uint(I)%32)) & 15
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al != 0 {
		goto l
	}
	y = 8637704
m:
	af = *(*int64)(unsafe.Add(a, uint32(y)))
	if af&-4294967296 != -498216206336 {
		goto n
	}
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = O
	P = base.I32_wrap_i64(af)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = Q
	if P == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25536196
	l = 0
	h = b + 280
	base.MemoryFill(m, h, l, int32(112))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 264 | 4
	v = -1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	n = b + 440
	m.StepsLeft = c - 1
	ao = Fn7794(m, l0, n, b+424, l3, h)
	a = m.M
	c = m.StepsLeft
	if ao != 0 {
		goto p
	}
	ae = l
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	F = ae
	G = aM
	H = aL
i:
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	aN = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	m.G0 = b + 448
	m.StepsLeft = c
	return F
l:
	y = ak
	goto m
n:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = L
	m.StepsLeft = c - 1
	am = Fn6542(m, l0, y, b+264)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8503574
	*(*int32)(unsafe.Add(a, uint32(b))) = 8478208
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if N != 0 {
		goto r
	}
s:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	F = L
	G = an
	H = l0 + 12
	goto i
r:
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	goto s
o:
	F = 0
	G = Q
	H = O
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25536196
	z = b + 152
	A = 0
	base.MemoryFill(m, z, A, int32(112))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 136 | 4
	w = -1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
	m.StepsLeft = c - 1
	aq = Fn7820(m, l0, n, b+404, l2, A, A, z)
	a = m.M
	c = m.StepsLeft
	if aq != 0 {
		goto t
	}
	ad = l
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	ae = ad
	goto q
t:
	B = b + 24
	m.StepsLeft = c - 1
	Fn7822(m, B, n, h, z)
	a = m.M
	c = m.StepsLeft
	base.MemoryCopy(m, h, B, int32(108))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B | 4
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	R = 0
	e = b + 40
	as = m.G0
	d = as - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	C = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if C == R {
		goto v
	}
	if f&384 == 0 {
		g = 8519562
		goto a
	}
	if f&1 == 0 {
		g = 8399302
		goto a
	}
	S = C & 255
	if uint32(S-5) < 11 {
		goto j
	}
	switch S - 1 {
	case 0, 2:
		goto j
	case 1, 3:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	ad = E
	goto u
x:
	if r == 0 {
		E = l
		goto g
	}
	ax = m.G0
	i = ax - 16
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(s+271820) < 547580 {
		goto b
	}
	if s < 0 {
		goto y
	}
	if s != 275760 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa == 9 {
		goto z
	}
	ab = base.B2i32(aa < 10)
A:
	if ab != 0 {
		goto b
	}
c:
	ac = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, ac)
	a = m.M
	c = m.StepsLeft
	u = ac
k:
	m.G0 = i + 16
	if u == 0 {
		E = l
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aE-16))) = base.I64_extend_i32_u(u) | -498216206336
	E = 1
	goto g
d:
	m.G0 = d + 16
	goto x
h:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = c - 1
	at = Fn7796(m, l0, C, h, R, d+4)
	a = m.M
	c = m.StepsLeft
	if at == p {
		r = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(q+271820) < 547580 {
		goto e
	}
	if q < 0 {
		goto B
	}
	if q != 275760 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 9 {
		goto C
	}
	Y = base.B2i32(X < 10)
D:
	if Y != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	c = m.StepsLeft
	r = p
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = c - 1
	Fn1069(m, l0, 745, d)
	a = m.M
	c = m.StepsLeft
	r = 0
	goto d
v:
	if f&8192 == 0 {
		g = 8464644
		goto a
	}
	if f&1 == 0 {
		g = 8399302
		goto a
	}
	if f&384 != 0 {
		goto h
	}
	g = 8488334
	goto a
j:
	T = 2
	U = f & T
	if int32(uint32(U)>>1) != int32(uint32(f&4)>>(uint(T)%32)) {
		goto E
	}
	if f&8196 != 0 {
		goto h
	}
	g = 8464920
	goto a
w:
	if f&8192 != 0 {
		goto h
	}
	g = 8464644
	goto a
E:
	if U != 0 {
		goto F
	}
	V = 8536996
G:
	g = V
	goto a
F:
	V = 8464920
	goto G
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	aR = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = aR
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aQ
	r = 1
	goto d
C:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 14 <= av {
		goto f
	}
	goto e
H:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au <= 18 {
		goto f
	}
	goto e
B:
	if q != -271821 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 4 {
		goto H
	}
	Y = base.B2i32(3 < W)
	goto D
b:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	aA = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = c - 1
	t = Fn6851(m, l0, 25536320, 8637760, i)
	a = m.M
	c = m.StepsLeft
	if t == D {
		u = D
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = base.I64_extend_i32_u(aB|(aC<<8|aD<<12)) | -541165879296
	aS = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, uint32(t+24))) = aS
	u = t
	goto k
z:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 14 <= az {
		goto c
	}
	goto b
I:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ay <= 18 {
		goto c
	}
	goto b
y:
	if s != -271821 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z == 4 {
		goto I
	}
	ab = base.B2i32(3 < Z)
	goto A
}
