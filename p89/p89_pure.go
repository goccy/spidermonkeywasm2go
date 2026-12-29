//go:build !arm64 && !amd64

package p89

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p88"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, c, cz, x, cA, y, cB, av, cC, d, cD, N, ae, cE, aw, g int32
	var cF, ax, ay, cG, af, O, cH, az, aA, z, cI, aB, aC, aD, aE, aF int32
	var h, cJ, aG, aH, cK, ag, P, cL, aI, aJ, A, cM, aK, aL, aM, aN int32
	var aO, i, cN, aP, aQ, cO, ah, Q, cP, aR, aS, B, cQ, aT, aU, aV int32
	var aW, cR, cS, j, aX, k, cT, aY, aZ, cU, ai, R, cV, a0, a1, C int32
	var cW, a2, a3, a4, a5, a6, cX, cY, S, aj, cZ, a7, l, c0, a8, a9 int32
	var c1, ak, T, c2, ba, bb, D, c3, bc, bd, be, bf, bg, n, c4, bh int32
	var bi, c5, al, U, c6, bj, bk, E, c7, bl, bm, bn, bo, bp, o, c8 int32
	var bq, br, c9, am, V, da, bs, bt, F, db, bu, bv, bw, bx, dc, dd int32
	var de, df, dg, dh, p, by, q, di, bz, bA, dj, an, W, dk, bB, bC int32
	var G, dl, bD, bE, bF, bG, e, bH, r, dm, bI, bJ, dn, ao, X, do int32
	var bK, bL, H, dp, bM, bN, bO, bP, bQ, s, dq, bR, bS, dr, ap, Y int32
	var ds, bT, bU, I, dt, bV, bW, bX, bY, du, dv, dw, dx, f, bZ, t int32
	var dy, b0, b1, dz, aq, Z, dA, b2, b3, J, dB, b4, b5, b6, b7, b8 int32
	var u, dC, b9, ca, dD, ar, aa, dE, cb, cc, K, dF, cd, ce, cf, cg int32
	var dG, dH, dI, dJ, v, ch, w, dK, ci, cj, dL, as, ab, dM, ck, cl int32
	var L, dN, cm, cn, co, cp, dO, dP, dQ, dR, cq, dS, dT, dU, dV, dW int32
	var dX, dY, dZ int32
	var cr, cs, at, ac, ct, au, ad, cu, d0, cv, d1 int64
	var cw, cx float64
	_, _ = cE, cZ
	cy = m.G0
	c = cy - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	if cr&-4294967296 == -498216206336 {
		goto h
	}
i:
	m.G0 = c + 96
	m.StepsLeft = b
	return
h:
	*(*uint32)(unsafe.Add(a, uint32(c)+92)) = uint32(cr)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 12
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cz
	x = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cA
	y = c + 92
	m.StepsLeft = b - 1
	cB = Fn5493(m, l0, y, 8487341, c+72)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if cs&-4294967296 != -489626271744 {
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(cs)
	av = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	d = c + 40
	cD = m.G0
	N = cD - 16
	m.G0 = N
	m.StepsLeft = b - 1
	ae = Fn1103(m, l0, c+60)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	if ae == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	cE = Fn40(m, d, ae)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	Fn159(m, N+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + 16
	aw = 8479126
	m.StepsLeft = b - 1
	g = Fn1018(m, aw)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ax < 0 {
		goto l
	}
	ay = ax
m:
	if g == ay {
		goto n
	}
	aE = 1
o:
	if aE == 0 {
		goto e
	}
	aF = 8463970
	m.StepsLeft = b - 1
	h = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if aG < 0 {
		goto p
	}
	aH = aG
q:
	if h == aH {
		goto r
	}
	aN = 1
s:
	if aN == 0 {
		goto e
	}
	aO = 8493787
	m.StepsLeft = b - 1
	i = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if aP < 0 {
		goto t
	}
	aQ = aP
u:
	if i == aQ {
		goto v
	}
	aW = 1
w:
	if base.B2i32(aW == 0) == 0 {
		goto x
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cR
	m.StepsLeft = b - 1
	cS = Fn5493(m, l0, y, 8403408, c+32)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		goto f
	}
	j = c + 40
	aX = 8463970
	m.StepsLeft = b - 1
	k = Fn1018(m, aX)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if aY < 0 {
		goto y
	}
	aZ = aY
z:
	if k == aZ {
		goto A
	}
	a5 = 1
B:
	a6 = 0
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(base.B2i32(a5 == 0) == a6)|base.B2i32(at&-4294967296 != -489626271744) == a6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = at
f:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
a:
	cq = c + 40
	dS = int32(*(*int8)(unsafe.Add(a, uint32(cq)+11)))
	if dS < 0 {
		goto D
	}
E:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
d:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	goto i
j:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto k
x:
	p = c + 40
	by = 8480040
	m.StepsLeft = b - 1
	q = Fn1018(m, by)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(p)+11)))
	if bz < 0 {
		goto F
	}
	bA = bz
G:
	if q == bA {
		goto H
	}
	bG = 1
I:
	if bG == 0 {
		goto J
	}
	e = c + 40
	bH = 8428180
	m.StepsLeft = b - 1
	r = Fn1018(m, bH)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bI < 0 {
		goto K
	}
	bJ = bI
L:
	if r == bJ {
		goto M
	}
	bP = 1
N:
	if base.B2i32(bP == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	du = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = du
	m.StepsLeft = b - 1
	dv = Fn5493(m, l0, y, 8491921, c+32)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 18446743536838639615 < uint64(ac) {
		goto b
	}
	if uint64(ac) < 18446743528248705024 {
		goto Q
	}
	cw = base.F64_convert_i32_s(base.I32_wrap_i64(ac))
R:
	ct = base.I64_trunc_sat_f64_u(cw)
	if ct == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(ct))+16))
	if base.B2i32(au&-4294967296 != -498216206336)|base.B2i32(au&4294967295 == 0) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
b:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	goto a
l:
	ay = cF
	goto m
n:
	if g != -1 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if af < 0 {
		goto V
	}
	az = d
W:
	aA = -1
	if O == aA {
		goto X
	}
	z = O
Y:
	cI = base.B2i32(uint32(g) < uint32(z))
	if uint32(g) < uint32(z) {
		goto Z
	}
	aB = z
aa:
	m.StepsLeft = b - 1
	aC = Fn1011(m, az, aw, aB)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto ab
	}
	aD = cI - base.B2i32(uint32(z) < uint32(g))
ac:
	aE = aD
	goto o
S:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if af < 0 {
		goto ad
	}
	O = af
ae:
	if 0 <= uint32(O) {
		goto U
	}
	goto T
ad:
	O = cG
	goto ae
V:
	az = cH
	goto W
X:
	z = aA
	goto Y
Z:
	aB = g
	goto aa
ab:
	aD = aC
	goto ac
p:
	aH = cJ
	goto q
r:
	if h != -1 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag < 0 {
		goto ai
	}
	aI = d
aj:
	aJ = -1
	if P == aJ {
		goto ak
	}
	A = P
al:
	cM = base.B2i32(uint32(h) < uint32(A))
	if uint32(h) < uint32(A) {
		goto am
	}
	aK = A
an:
	m.StepsLeft = b - 1
	aL = Fn1011(m, aI, aF, aK)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto ao
	}
	aM = cM - base.B2i32(uint32(A) < uint32(h))
ap:
	aN = aM
	goto s
af:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ag < 0 {
		goto aq
	}
	P = ag
ar:
	if 0 <= uint32(P) {
		goto ah
	}
	goto ag
aq:
	P = cK
	goto ar
ai:
	aI = cL
	goto aj
ak:
	A = aJ
	goto al
am:
	aK = h
	goto an
ao:
	aM = aL
	goto ap
t:
	aQ = cN
	goto u
v:
	if i != -1 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah < 0 {
		goto av
	}
	aR = d
aw:
	aS = -1
	if Q == aS {
		goto ax
	}
	B = Q
ay:
	cQ = base.B2i32(uint32(i) < uint32(B))
	if uint32(i) < uint32(B) {
		goto az
	}
	aT = B
aA:
	m.StepsLeft = b - 1
	aU = Fn1011(m, aR, aO, aT)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto aB
	}
	aV = cQ - base.B2i32(uint32(B) < uint32(i))
aC:
	aW = aV
	goto w
as:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ah < 0 {
		goto aD
	}
	Q = ah
aE:
	if 0 <= uint32(Q) {
		goto au
	}
	goto at
aD:
	Q = cO
	goto aE
av:
	aR = cP
	goto aw
ax:
	B = aS
	goto ay
az:
	aT = i
	goto aA
aB:
	aV = aU
	goto aC
y:
	aZ = cT
	goto z
A:
	if k != -1 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai < 0 {
		goto aI
	}
	a0 = j
aJ:
	a1 = -1
	if R == a1 {
		goto aK
	}
	C = R
aL:
	cW = base.B2i32(uint32(k) < uint32(C))
	if uint32(k) < uint32(C) {
		goto aM
	}
	a2 = C
aN:
	m.StepsLeft = b - 1
	a3 = Fn1011(m, a0, aX, a2)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto aO
	}
	a4 = cW - base.B2i32(uint32(C) < uint32(k))
aP:
	a5 = a4
	goto B
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if ai < 0 {
		goto aQ
	}
	R = ai
aR:
	if 0 <= uint32(R) {
		goto aH
	}
	goto aG
aQ:
	R = cU
	goto aR
aI:
	a0 = cV
	goto aJ
aK:
	C = a1
	goto aL
aM:
	a2 = k
	goto aN
aO:
	a4 = a3
	goto aP
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(at)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cX
	cY = m.G0
	S = cY - 16
	m.G0 = S
	m.StepsLeft = b - 1
	aj = Fn1103(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aj
	if aj == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	cZ = Fn40(m, c, aj)
	a = m.M
	b = m.StepsLeft
aT:
	m.StepsLeft = b - 1
	Fn159(m, S+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + 16
	a7 = 8554022
	m.StepsLeft = b - 1
	l = Fn1018(m, a7)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if a8 < 0 {
		goto aU
	}
	a9 = a8
aV:
	if l == a9 {
		goto aW
	}
	bf = 1
aX:
	if bf == 0 {
		goto aY
	}
	bg = 8395519
	m.StepsLeft = b - 1
	n = Fn1018(m, bg)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if bh < 0 {
		goto aZ
	}
	bi = bh
a0:
	if n == bi {
		goto a1
	}
	bo = 1
a2:
	if bo == 0 {
		goto a3
	}
	bp = 8395518
	m.StepsLeft = b - 1
	o = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if bq < 0 {
		goto a4
	}
	br = bq
a5:
	if o == br {
		goto a6
	}
	bx = 1
a7:
	if base.B2i32(bx == 0) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -4503599627370496
c:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if dc < 0 {
		goto a8
	}
a9:
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	goto f
aS:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto aT
aU:
	a9 = c0
	goto aV
aW:
	if l != -1 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak < 0 {
		goto bd
	}
	ba = c
be:
	bb = -1
	if T == bb {
		goto bf
	}
	D = T
bg:
	c3 = base.B2i32(uint32(l) < uint32(D))
	if uint32(l) < uint32(D) {
		goto bh
	}
	bc = D
bi:
	m.StepsLeft = b - 1
	bd = Fn1011(m, ba, a7, bc)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto bj
	}
	be = c3 - base.B2i32(uint32(D) < uint32(l))
bk:
	bf = be
	goto aX
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if ak < 0 {
		goto bl
	}
	T = ak
bm:
	if 0 <= uint32(T) {
		goto bc
	}
	goto bb
bl:
	T = c1
	goto bm
bd:
	ba = c2
	goto be
bf:
	D = bb
	goto bg
bh:
	bc = l
	goto bi
bj:
	be = bd
	goto bk
aY:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto c
aZ:
	bi = c4
	goto a0
a1:
	if n != -1 {
		goto bn
	}
bo:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if al < 0 {
		goto bq
	}
	bj = c
br:
	bk = -1
	if U == bk {
		goto bs
	}
	E = U
bt:
	c7 = base.B2i32(uint32(n) < uint32(E))
	if uint32(n) < uint32(E) {
		goto bu
	}
	bl = E
bv:
	m.StepsLeft = b - 1
	bm = Fn1011(m, bj, bg, bl)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto bw
	}
	bn = c7 - base.B2i32(uint32(E) < uint32(n))
bx:
	bo = bn
	goto a2
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if al < 0 {
		goto by
	}
	U = al
bz:
	if 0 <= uint32(U) {
		goto bp
	}
	goto bo
by:
	U = c5
	goto bz
bq:
	bj = c6
	goto br
bs:
	E = bk
	goto bt
bu:
	bl = n
	goto bv
bw:
	bn = bm
	goto bx
a3:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9218868437227405312
	goto c
a4:
	br = c8
	goto a5
a6:
	if o != -1 {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if am < 0 {
		goto bD
	}
	bs = c
bE:
	bt = -1
	if V == bt {
		goto bF
	}
	F = V
bG:
	db = base.B2i32(uint32(o) < uint32(F))
	if uint32(o) < uint32(F) {
		goto bH
	}
	bu = F
bI:
	m.StepsLeft = b - 1
	bv = Fn1011(m, bs, bp, bu)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto bJ
	}
	bw = db - base.B2i32(uint32(F) < uint32(o))
bK:
	bx = bw
	goto a7
bA:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if am < 0 {
		goto bL
	}
	V = am
bM:
	if 0 <= uint32(V) {
		goto bC
	}
	goto bB
bL:
	V = c9
	goto bM
bD:
	bs = da
	goto bE
bF:
	F = bt
	goto bG
bH:
	bu = o
	goto bI
bJ:
	bw = bv
	goto bK
a8:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto a9
F:
	bA = di
	goto G
H:
	if q != -1 {
		goto bN
	}
bO:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if an < 0 {
		goto bQ
	}
	bB = p
bR:
	bC = -1
	if W == bC {
		goto bS
	}
	G = W
bT:
	dl = base.B2i32(uint32(q) < uint32(G))
	if uint32(q) < uint32(G) {
		goto bU
	}
	bD = G
bV:
	m.StepsLeft = b - 1
	bE = Fn1011(m, bB, by, bD)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto bW
	}
	bF = dl - base.B2i32(uint32(G) < uint32(q))
bX:
	bG = bF
	goto I
bN:
	dj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(p)+11)))
	if an < 0 {
		goto bY
	}
	W = an
bZ:
	if 0 <= uint32(W) {
		goto bP
	}
	goto bO
bY:
	W = dj
	goto bZ
bQ:
	bB = dk
	goto bR
bS:
	G = bC
	goto bT
bU:
	bD = q
	goto bV
bW:
	bF = bE
	goto bX
J:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -532575944704
	goto a
b0:
	f = c + 40
	bZ = 8479425
	m.StepsLeft = b - 1
	t = Fn1018(m, bZ)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if b0 < 0 {
		goto b1
	}
	b1 = b0
b2:
	if t == b1 {
		goto b3
	}
	b7 = 1
b4:
	if base.B2i32(b7 == 0) == 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dG
	m.StepsLeft = b - 1
	dH = Fn5493(m, l0, y, 8491921, c+32)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 18446743536838639615 < uint64(ad) {
		goto g
	}
	if uint64(ad) < 18446743528248705024 {
		goto b7
	}
	cx = base.F64_convert_i32_s(base.I32_wrap_i64(ad))
b8:
	cu = base.I64_trunc_sat_f64_u(cx)
	if cu == 0 {
		goto b9
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(cu))+16))
	cv = d0
ca:
	*(*int64)(unsafe.Add(a, uint32(l2))) = cv
g:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto a
K:
	bJ = dm
	goto L
M:
	if r != -1 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao < 0 {
		goto ce
	}
	bK = e
cf:
	bL = -1
	if X == bL {
		goto cg
	}
	H = X
ch:
	dp = base.B2i32(uint32(r) < uint32(H))
	if uint32(r) < uint32(H) {
		goto ci
	}
	bM = H
cj:
	m.StepsLeft = b - 1
	bN = Fn1011(m, bK, bH, bM)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto ck
	}
	bO = dp - base.B2i32(uint32(H) < uint32(r))
cl:
	bP = bO
	goto N
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if ao < 0 {
		goto cm
	}
	X = ao
cn:
	if 0 <= uint32(X) {
		goto cd
	}
	goto cc
cm:
	X = dn
	goto cn
ce:
	bK = do
	goto cf
cg:
	H = bL
	goto ch
ci:
	bM = r
	goto cj
ck:
	bO = bN
	goto cl
O:
	bQ = 8471142
	m.StepsLeft = b - 1
	s = Fn1018(m, bQ)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bR < 0 {
		goto co
	}
	bS = bR
cp:
	if s == bS {
		goto cq
	}
	bY = 1
cr:
	if base.B2i32(bY == 0) == 0 {
		goto b0
	}
	goto P
co:
	bS = dq
	goto cp
cq:
	if s != -1 {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap < 0 {
		goto cv
	}
	bT = e
cw:
	bU = -1
	if Y == bU {
		goto cx
	}
	I = Y
cy:
	dt = base.B2i32(uint32(s) < uint32(I))
	if uint32(s) < uint32(I) {
		goto cz
	}
	bV = I
cA:
	m.StepsLeft = b - 1
	bW = Fn1011(m, bT, bQ, bV)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto cB
	}
	bX = dt - base.B2i32(uint32(I) < uint32(s))
cC:
	bY = bX
	goto cr
cs:
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if ap < 0 {
		goto cD
	}
	Y = ap
cE:
	if 0 <= uint32(Y) {
		goto cu
	}
	goto ct
cD:
	Y = dr
	goto cE
cv:
	bT = ds
	goto cw
cx:
	I = bU
	goto cy
cz:
	bV = s
	goto cA
cB:
	bX = bW
	goto cC
Q:
	cw = base.F64_reinterpret_i64(ac)
	goto R
cF:
	v = c + 40
	ch = 8470015
	m.StepsLeft = b - 1
	w = Fn1018(m, ch)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if ci < 0 {
		goto cG
	}
	cj = ci
cH:
	if w == cj {
		goto cI
	}
	cp = 1
cJ:
	if base.B2i32(cp == 0) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dO
	m.StepsLeft = b - 1
	dP = Fn5493(m, l0, y, 8403408, c+32)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		goto cK
	}
cL:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	goto a
b1:
	b1 = dy
	goto b2
b3:
	if t != -1 {
		goto cM
	}
cN:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq < 0 {
		goto cP
	}
	b2 = f
cQ:
	b3 = -1
	if Z == b3 {
		goto cR
	}
	J = Z
cS:
	dB = base.B2i32(uint32(t) < uint32(J))
	if uint32(t) < uint32(J) {
		goto cT
	}
	b4 = J
cU:
	m.StepsLeft = b - 1
	b5 = Fn1011(m, b2, bZ, b4)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto cV
	}
	b6 = dB - base.B2i32(uint32(J) < uint32(t))
cW:
	b7 = b6
	goto b4
cM:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if aq < 0 {
		goto cX
	}
	Z = aq
cY:
	if 0 <= uint32(Z) {
		goto cO
	}
	goto cN
cX:
	Z = dz
	goto cY
cP:
	b2 = dA
	goto cQ
cR:
	J = b3
	goto cS
cT:
	b4 = t
	goto cU
cV:
	b6 = b5
	goto cW
b5:
	b8 = 8411591
	m.StepsLeft = b - 1
	u = Fn1018(m, b8)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if b9 < 0 {
		goto cZ
	}
	ca = b9
c0:
	if u == ca {
		goto c1
	}
	cg = 1
c2:
	if base.B2i32(cg == 0) == 0 {
		goto cF
	}
	goto b6
cZ:
	ca = dC
	goto c0
c1:
	if u != -1 {
		goto c3
	}
c4:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar < 0 {
		goto c6
	}
	cb = f
c7:
	cc = -1
	if aa == cc {
		goto c8
	}
	K = aa
c9:
	dF = base.B2i32(uint32(u) < uint32(K))
	if uint32(u) < uint32(K) {
		goto da
	}
	cd = K
db:
	m.StepsLeft = b - 1
	ce = Fn1011(m, cb, b8, cd)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto dc
	}
	cf = dF - base.B2i32(uint32(K) < uint32(u))
dd:
	cg = cf
	goto c2
c3:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if ar < 0 {
		goto de
	}
	aa = ar
df:
	if 0 <= uint32(aa) {
		goto c5
	}
	goto c4
de:
	aa = dD
	goto df
c6:
	cb = dE
	goto c7
c8:
	K = cc
	goto c9
da:
	cd = u
	goto db
dc:
	cf = ce
	goto dd
b7:
	cx = base.F64_reinterpret_i64(ad)
	goto b8
b9:
	cv = -523986010112
	goto ca
cG:
	cj = dK
	goto cH
cI:
	if w != -1 {
		goto dg
	}
dh:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
di:
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if as < 0 {
		goto dj
	}
	ck = v
dk:
	cl = -1
	if ab == cl {
		goto dl
	}
	L = ab
dm:
	dN = base.B2i32(uint32(w) < uint32(L))
	if uint32(w) < uint32(L) {
		goto dn
	}
	cm = L
do:
	m.StepsLeft = b - 1
	cn = Fn1011(m, ck, ch, cm)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto dp
	}
	co = dN - base.B2i32(uint32(L) < uint32(w))
dq:
	cp = co
	goto cJ
dg:
	dL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	as = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if as < 0 {
		goto dr
	}
	ab = as
ds:
	if 0 <= uint32(ab) {
		goto di
	}
	goto dh
dr:
	ab = dL
	goto ds
dj:
	ck = dM
	goto dk
dl:
	L = cl
	goto dm
dn:
	cm = w
	goto do
dp:
	co = cn
	goto dq
cK:
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d1
	goto cL
D:
	dT = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bf, g, i, c, I, J, al, am, bg, K, an, w, ao, f, ap int32
	var L, N, aq, ar, bh, O, as, x, P, Q, s, at, au, av, R, y int32
	var S, bi, d, r, T, bj, z, bk, n, aw, bl, ax, ay, U, V, bm int32
	var bn, bo, bp, bq, br, az, W, aA, bs, A, bt, o, aB, bu, aC, aD int32
	var X, Y, bv, bw, bx, by, bz, Z, aa, j, B, aE, ab, aF, ac, aG int32
	var aH, bA, aI, aJ, bB, aK, bC, aL, t, C, aM, u, bD, aN, D, bE int32
	var p, aO, bF, aP, aQ, ad, ae, bG, bH, bI, bJ, v, aR, aS, aT, aU int32
	var aV, bK, aW, bL, bM, aX, bN, bO, aY, af, ag, E, aZ, a0, ah, a1 int32
	var a2, ai, aj, a3, bP, k, F, bQ, l, q, h, a4, a5, a6, G, ak int32
	var bR, e int32
	var a7, a8, a9, bS, ba, bb, bc, bd, be int64
	H = 0
	bf = m.G0
	g = bf - 48
	m.G0 = g
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch c {
	case 0:
		r = H
		goto c
	case 1:
		w = H
		goto g
	default:
	}
	I = H
	J = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(J) >> 1)
	am = al + I
	bg = *(*int32)(unsafe.Add(a, uint32(i+am<<2)))
	if uint32(l1) < uint32(bg) {
		goto i
	}
	K = am
j:
	an = J - al
	if 1 < uint32(an) {
		I = K
		J = an
		goto h
	}
	w = K
g:
	ao = *(*int32)(unsafe.Add(a, uint32(i+w<<2)))
	if l1 != ao {
		goto k
	}
	f = w
l:
	ap = 0
	if c != 1 {
		goto m
	}
	x = ap
n:
	P = *(*int32)(unsafe.Add(a, uint32(i+x<<2)))
	Q = base.B2i32(P == l2)
	if Q == 0 {
		goto o
	}
	s = x
p:
	at = 1
	au = s & at
	av = f & at
	if f != s {
		goto q
	}
	if av == 0 {
		goto r
	}
	R = f
s:
	if au == 0 {
		ai = f
		aj = R
		a3 = Q
		goto d
	}
	q = f
	h = R
b:
	if uint32(h) <= uint32(q) {
		goto a
	}
	if uint32(c) < uint32(h) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if h == c {
		goto a
	}
	a4 = c - h
	a5 = a4 << 2
	if a5 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4 + q
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return
t:
	G = 0
	ak = 25338756
	bR = m.G0
	e = bR - 32
	m.G0 = e
	if uint32(G) <= uint32(c) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	bd = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bd
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bd
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = aj - 1
	if uint32(F) < uint32(c) {
		goto y
	}
	bQ = m.G0
	l = bQ - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	bb = 154618822656
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(l+8) | bb
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(l+12) | bb
	m.StepsLeft = b - 1
	Fn197(m, 8389145, l+16, 22688808)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bP = m.G0
	k = bP - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	ba = 154618822656
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(k+8) | ba
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(k+12) | ba
	m.StepsLeft = b - 1
	Fn197(m, 8389145, k+16, 22688792)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if a3 == 0 {
		goto x
	}
	q = ai
	h = aj | 1
	goto b
e:
	if uint32(c) <= uint32(f) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i+f<<2))) = l1
	a2 = f + 1
	if au != 0 {
		q = a2
		h = ah
		goto b
	}
	ai = a2
	aj = ah
	a3 = a1
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 17179869188
	T = c - r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	if r == c {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bs-c) <= 1 {
		goto B
	}
	Z = i
C:
	aa = 2
	j = r + aa
	B = T << (uint(aa) % 32)
	aE = 0
	ab = base.B2i32(B == aE)
	if ab == aE {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == ac {
		goto F
	}
	aG = 2
	aH = ac << (uint(aG) % 32)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = aH + bA
	*(*int32)(unsafe.Add(a, uint32(aI))) = l1
	aJ = 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB + aJ
	aK = 4
	if aH+aK != j<<(uint(aG)%32) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 1
	t = aK
	C = aJ
	aM = 4
H:
	m.StepsLeft = b - 1
	u = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto I
	}
	if t != 0 {
		goto J
	}
K:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = c + 2
	if uint32(bD-aN) < uint32(C) {
		goto L
	}
M:
	v = j + C
	if ab == 0 {
		goto N
	}
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aT == v {
		af = v
		goto f
	}
	aU = 2
	aV = aT << (uint(aU) % 32)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = aV + bK
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = bM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	if base.B2i32(aV+4 == v<<(uint(aU)%32))|base.B2i32(j != ac) != 0 {
		af = aX
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	af = aY
f:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	ag = v
	E = af
P:
	if base.B2i32(ag == E)|ab == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + T
	goto a
i:
	K = I
	goto j
k:
	f = w + base.B2i32(uint32(ao) < uint32(l1))
	goto l
m:
	L = ap
	N = c
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(uint32(N) >> 1)
	ar = aq + L
	bh = *(*int32)(unsafe.Add(a, uint32(i+ar<<2)))
	if uint32(l2) < uint32(bh) {
		goto T
	}
	O = ar
U:
	as = N - aq
	if 1 < uint32(as) {
		L = O
		N = as
		goto S
	}
	x = O
	goto n
T:
	O = L
	goto U
o:
	s = x + base.B2i32(uint32(P) < uint32(l2))
	goto p
r:
	if l2 == P {
		ah = f
		a1 = 1
		goto e
	}
	if uint32(f) <= uint32(c) {
		r = f
		goto c
	}
	y = 0
	S = 25338756
	bi = m.G0
	d = bi - 32
	m.G0 = d
	if uint32(y) <= uint32(c) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	a8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a8
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if av != 0 {
		R = s
		goto s
	}
	ah = s
	a1 = Q
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	a9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a9
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a9
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if base.B2i32(uint32(y) <= uint32(f))|base.B2i32(uint32(c) < uint32(f)) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	a7 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a7
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a7
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bj-c) <= 1 {
		goto X
	}
	az = i
	W = c
Y:
	aA = 2
	bS = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(az+W<<(uint(aA)%32)))) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + aA
	goto a
X:
	z = 4
	bk = m.G0
	n = bk - 16
	m.G0 = n
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = c + 2
	ay = aw << 1
	if uint32(ay) < uint32(ax) {
		goto Z
	}
	U = ay
aa:
	if uint32(U) <= 4 {
		goto ab
	}
	V = U
ac:
	m.StepsLeft = b - 1
	Fn471(m, n+z, aw, bl, V, z, z)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bm == 1 {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	m.G0 = n + 16
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = bq
	W = br
	goto Y
Z:
	U = ax
	goto aa
ab:
	V = z
	goto ac
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn191(m, bn, bo)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	A = 4
	bt = m.G0
	o = bt - 16
	m.G0 = o
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = c + 2
	aD = aB << 1
	if uint32(aD) < uint32(aC) {
		goto ae
	}
	X = aD
af:
	if uint32(X) <= 4 {
		goto ag
	}
	Y = X
ah:
	m.StepsLeft = b - 1
	Fn471(m, o+A, aB, bu, Y, A, A)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bv == 1 {
		goto ai
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
	m.G0 = o + 16
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = bz
	goto C
ae:
	X = aC
	goto af
ag:
	Y = A
	goto ah
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn191(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aF = 2
	base.MemoryCopy(m, Z+j<<(uint(aF)%32), Z+r<<(uint(aF)%32), B)
	goto E
F:
	t = 8
	C = aa
	aM = 0
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = l2
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = bC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	ag = j
	E = aL
	goto P
I:
	m.StepsLeft = b - 1
	Fn193(m, 4, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.MemoryCopy(m, u, aM+g+40, t)
	goto K
L:
	D = 4
	bE = m.G0
	p = bE - 16
	m.G0 = p
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = aN + C
	aQ = aO << 1
	if uint32(aQ) < uint32(aP) {
		goto aj
	}
	ad = aQ
ak:
	if uint32(ad) <= 4 {
		goto al
	}
	ae = ad
am:
	m.StepsLeft = b - 1
	Fn471(m, p+D, aO, bF, ae, D, D)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bG == 1 {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ
	m.G0 = p + 16
	goto M
aj:
	ad = aP
	goto ak
al:
	ae = D
	goto am
an:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn191(m, bH, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = 2
	base.MemoryCopy(m, aR+v<<(uint(aS)%32), aR+j<<(uint(aS)%32), B)
	goto O
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = 2
	base.MemoryCopy(m, aZ+E<<(uint(a0)%32), aZ+ag<<(uint(a0)%32), B)
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(i+F<<2))) = l2
	q = ai
	h = F
	goto b
u:
	a6 = 2
	base.MemoryCopy(m, i+q<<(uint(a6)%32), i+h<<(uint(a6)%32), a5)
	goto v
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	be = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | be
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | be
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if base.B2i32(uint32(G) <= uint32(h))|base.B2i32(uint32(c) < uint32(h)) != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	bc = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bc
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bc
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn506(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, ai, aZ, q, z, aj, r, s, t, ak, J, K, al, am, a0, an int32
	var A, L, ao, N, O, P, ap, aq, ar, as, at, k, u, v, Q, au int32
	var l, f, av, e, w, R, S, aw, ax, a1, T, ay, d, a2, b, U int32
	var az, V, aA, W, aB, aC, a3, B, a4, C, aD, aE, aF, aG, aH, aI int32
	var X, g, aJ, a5, Y, n, a6, aK, D, aL, Z, aM, a7, aa, h, x int32
	var a8, ab, aN, ac, aO, aP, a9, ad, i, ba, ae, y, aQ, af, aR, aS int32
	var bb, ag, ah, E, bc, F, o, G, p, aT, aU, aV, aW, aX, bd, j int32
	var H int32
	var aY int64
	I = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == I {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = aZ
	z = ai
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = 1
	r = z - aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	s = q + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ak = int32(uint32(t) >> 5)
	if ak != 4 {
		goto f
	}
	if t&16 == 0 {
		goto g
	}
	J = r
	K = s
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if J == 0 {
		goto i
	}
	al = 1
	am = J - al
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = K + al
	if a0 < 0 {
		J = am
		K = an
		goto h
	}
	A = am
	L = an
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	if A != 0 {
		q = L
		z = A
		goto e
	}
a:
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	m.StepsLeft = c
	return
k:
	if t != l1&255 {
		H = 1
		goto b
	}
	goto a
l:
	ao = t & 31
	if t&32 == 0 {
		k = r
		u = s
		v = ao
		goto d
	}
	N = r
	O = s
	P = ao
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if N == 0 {
		goto n
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aq = ap&127 | P<<7 + 32
	ar = 1
	as = N - ar
	at = O + ar
	if ap < 0 {
		N = as
		O = at
		P = aq
		goto m
	}
	k = as
	u = at
	v = aq
d:
	Q = 1
	au = v & 255
	if au != 0 {
		goto o
	}
	l = 256
p:
	if uint32(k) < uint32(l) {
		goto q
	}
	f = u + l
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	av = k - l
	if uint32(av) <= uint32(k) {
		goto s
	}
	e = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if uint32(l) < uint32(k) {
		goto u
	}
	w = k
v:
	switch w {
	case 0:
		H = Q
		goto b
	case 1:
		d = I
		goto w
	default:
	}
	R = w
	S = I
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aw = int32(uint32(R) >> 1)
	ax = aw + S
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ax))))
	if uint32(l1&255) < uint32(a1) {
		goto y
	}
	T = ax
z:
	ay = R - aw
	if 1 < uint32(ay) {
		R = ay
		S = T
		goto x
	}
	d = T
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+d))))
	if a2 != l1&255 {
		H = Q
		goto b
	}
	b = l - 1
	if 256 <= uint32(v) {
		goto A
	}
B:
	az = e - b
	if uint32(b) < uint32(e) {
		goto C
	}
	V = e
D:
	aA = 0
	if uint32(e) < uint32(az) {
		goto E
	}
	W = az
F:
	if d != 0 {
		goto G
	}
	B = aA
H:
	if uint32(d) < uint32(V) {
		goto I
	}
	C = W
J:
	aD = 1
	if uint32(e) < uint32(b) {
		goto K
	}
	aE = b + f
L:
	aF = base.B2i32(uint32(W) < uint32(C)) | base.B2i32(uint32(C) < uint32(B))
	if aF != 0 {
		goto M
	}
	aG = aE + B
N:
	if aF != 0 {
		goto O
	}
	aH = C - B
P:
	aW = aG
	aX = aH
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	if uint32(d) < uint32(w) {
		goto a
	}
	bd = m.G0
	j = bd - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	aY = 154618822656
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(j+8) | aY
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(j+12) | aY
	m.StepsLeft = c - 1
	Fn197(m, 8389145, j+16, 25338988)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto l
f:
	switch ak - 5 {
	case 0:
		goto a
	case 1, 2:
		goto R
	default:
		goto k
	}
g:
	A = r
	L = s
	goto j
i:
	H = q + z
	goto b
n:
	k = 0
	u = q + z
	v = P
	goto d
o:
	l = au
	goto p
q:
	f = Q
	goto r
s:
	e = av
	goto t
u:
	w = l
	goto v
y:
	T = S
	goto z
S:
	aI = e - b
	if uint32(b) < uint32(e) {
		goto T
	}
	X = e
U:
	g = d - 1
	if d != 0 {
		goto V
	}
	Y = 0
W:
	if uint32(e) < uint32(aI) {
		goto X
	}
	n = aI
Y:
	if uint32(d) < uint32(X) {
		goto Z
	}
	aK = n
aa:
	if uint32(e) < uint32(b) {
		goto ab
	}
	D = b + f
ac:
	aL = n - b
	if uint32(b) < uint32(n) {
		goto ad
	}
	Z = n
ae:
	if d != 0 {
		goto af
	}
	aa = Y
ag:
	if uint32(n) < uint32(aL) {
		goto ah
	}
	h = aL
ai:
	if uint32(n) < uint32(b) {
		goto aj
	}
	x = D + b
ak:
	if uint32(d) < uint32(Z) {
		goto al
	}
	ab = h
am:
	if U == 1 {
		F = x
		o = aa
		G = h
		p = ab
		goto c
	}
	aN = h - b
	if uint32(b) < uint32(h) {
		goto an
	}
	ac = h
ao:
	aO = aa << 8
	if d != 0 {
		goto ap
	}
	ad = aO
aq:
	if uint32(h) < uint32(aN) {
		goto ar
	}
	i = aN
as:
	if uint32(d) < uint32(ac) {
		goto at
	}
	ae = i
au:
	if uint32(h) < uint32(b) {
		goto av
	}
	y = x + b
aw:
	if U == 2 {
		goto ax
	}
	aQ = i - b
	if uint32(b) < uint32(i) {
		goto ay
	}
	af = i
az:
	aR = ad << 8
	if d != 0 {
		goto aA
	}
	ag = aR
aB:
	if uint32(i) < uint32(b) {
		goto aC
	}
	ah = y + b
aD:
	if uint32(i) < uint32(aQ) {
		goto aE
	}
	E = aQ
aF:
	if uint32(af) <= uint32(d) {
		F = ah
		o = ag
		G = E
		p = E
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	F = ah
	o = ag
	G = E
	p = bc | ae<<8
c:
	aT = base.B2i32(uint32(G) < uint32(p)) | base.B2i32(uint32(p) < uint32(o))
	if aT != 0 {
		goto aG
	}
	aU = F + o
aH:
	if aT != 0 {
		goto aI
	}
	aV = p - o
aJ:
	aW = aU
	aX = aV
	goto Q
A:
	U = int32(uint32(v)>>8) & 3
	if U != 0 {
		goto S
	}
	goto B
C:
	V = b
	goto D
E:
	W = aA
	goto F
G:
	aB = d - 1
	if uint32(V) <= uint32(aB) {
		goto aK
	}
	aC = f + aB
aL:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	B = a3
	goto H
aK:
	aC = 8637602
	goto aL
I:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	C = a4
	goto J
K:
	aE = aD
	goto L
M:
	aG = aD
	goto N
O:
	aH = 0
	goto P
T:
	X = b
	goto U
V:
	if uint32(X) <= uint32(g) {
		goto aM
	}
	aJ = f + g
aN:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	Y = a5 << 8
	goto W
aM:
	aJ = 8637602
	goto aN
X:
	n = 0
	goto Y
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	aK = a6
	goto aa
ab:
	D = 1
	goto ac
ad:
	Z = b
	goto ae
af:
	if uint32(Z) <= uint32(g) {
		goto aO
	}
	aM = D + g
aP:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aa = Y | a7
	goto ag
aO:
	aM = 8637602
	goto aP
ah:
	h = 0
	goto ai
aj:
	x = 1
	goto ak
al:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	ab = a8 | aK<<8
	goto am
an:
	ac = b
	goto ao
ap:
	if uint32(ac) <= uint32(g) {
		goto aQ
	}
	aP = x + g
aR:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ad = aO | a9
	goto aq
aQ:
	aP = 8637602
	goto aR
ar:
	i = 0
	goto as
at:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x+d))))
	ae = ba | ab<<8
	goto au
av:
	y = 1
	goto aw
ax:
	F = y
	o = ad
	G = i
	p = ae
	goto c
ay:
	af = b
	goto az
aA:
	if uint32(af) <= uint32(g) {
		goto aS
	}
	aS = y + g
aT:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ag = aR | bb
	goto aB
aS:
	aS = 8637602
	goto aT
aC:
	ah = 1
	goto aD
aE:
	E = 0
	goto aF
aG:
	aU = 1
	goto aH
aI:
	aV = 0
	goto aJ
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, f, al, I, am, an, ao, J, ap, K, c, o, p, g, L, aq int32
	var ar, as, at, au, v, av, N, w, d, x, O, aw, ax, ay, az, aA int32
	var y, aB, z, h, aC, aD, aE, aF, P, Q, aG, aH, aI, t, R, aJ int32
	var aK, aL, aM, S, T, U, aN, aO, aP, aQ, aR, aS, aT, q, aU, aV int32
	var aW, aX, r, s, V, aY, aZ, a0, a1, a2, A, a3, W, B, e, C int32
	var X, a4, a5, a6, a7, a8, D, a9, E, F, Y, ba, bb, bc, bd, be int32
	var Z, bf, bg, bh, aa, bi, bj, bk, bl, ab, bm, bn, bo, bp, bq, ac int32
	var br, bs, bt, bu, bv, bw, bx, ad, by, bz, bA, bB, ae, i, j, l int32
	var bC, u, k, n, af, bD, bE, bF, bG, bH, G, bI, ag, H, ah, ai int32
	var bJ, bK, bL, bM, bN, aj, bO int32
	_, _, _ = al, bl, bB
	ak = m.G0
	f = ak - 16
	m.G0 = f
	m.StepsLeft = b - 1
	al = Fn805(m, f, l3+28)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	am = 25946920
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if an != -1 {
		goto g
	}
h:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ao - 1
	ap = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32((ap-K)>>2) <= uint32(J) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(K+J<<2)))
	if c == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn806(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	if l6 == l7 {
		k = l1
		n = l2
		goto c
	}
	o = l1
	p = l2
	g = l6
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if L == aq {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	v = au
l:
	av = base.B2i32(v == -1)
	if v == -1 {
		goto m
	}
	N = o
n:
	w = av
	d = N
o:
	if p == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if O == aw {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	y = aA
r:
	aB = base.B2i32(y == -1)
	if y == -1 {
		goto s
	}
	z = p
t:
	if w == aB {
		u = z
		goto b
	}
	h = z
u:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, 0)
	a = m.M
	b = m.StepsLeft
	if aF == 37 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, aQ)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab == bm {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq
y:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+28))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	b = m.StepsLeft
	if bt == bx {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	i = d
	j = h
	l = g
a:
	if l == l7 {
		k = i
		n = j
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bC == 0 {
		o = i
		p = j
		g = l
		goto i
	}
	k = i
	n = j
c:
	if k == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if af == bD {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	G = bH
C:
	bI = base.B2i32(G == -1)
	if G == -1 {
		goto D
	}
	ag = k
E:
	H = bI
	ah = ag
F:
	if n == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ai == bJ {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bN
I:
	if H^base.B2i32(aj == -1) != 0 {
		goto e
	}
J:
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bO | 2
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return ah
g:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946920, f+8, 186)
	a = m.M
	b = m.StepsLeft
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	k = d
	n = u
	goto c
d:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = 1
	d = 0
	goto o
k:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	v = at
	goto l
m:
	N = 0
	goto n
p:
	x = 0
	if w == x {
		h = x
		goto u
	}
	u = x
	goto b
q:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	y = az
	goto r
s:
	z = 0
	goto t
v:
	P = g + 4
	if P == l7 {
		u = h
		goto b
	}
	Q = 0
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	m.StepsLeft = b - 1
	t = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, Q)
	a = m.M
	b = m.StepsLeft
	if t == 69 {
		goto f
	}
	if t&255 == 48 {
		goto f
	}
	S = Q
	T = 4
	U = t
K:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, d, h, l3, l4, l5, U, S)
	a = m.M
	b = m.StepsLeft
	i = aP
	j = h
	l = g + T + 4
	goto a
f:
	R = g + 8
	if R == l7 {
		u = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, 0)
	a = m.M
	b = m.StepsLeft
	S = t
	T = 8
	U = aM
	goto K
w:
	q = g + 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l7 != q {
		goto M
	}
N:
	r = d
	s = h
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if V == aY {
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	A = a2
R:
	a3 = base.B2i32(A == -1)
	if A == -1 {
		goto S
	}
	W = r
T:
	B = a3
	e = W
U:
	if s == 0 {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if X == a4 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	D = a8
X:
	a9 = base.B2i32(D == -1)
	if D == -1 {
		goto Y
	}
	E = s
Z:
	if B == a9 {
		i = e
		j = E
		l = q
		goto a
	}
	F = E
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y == ba {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = be
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, Z)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		i = e
		j = F
		l = q
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aa == bi {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 4
ae:
	r = e
	s = F
	goto O
M:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, aU)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		q = q + 4
		goto L
	}
	goto N
P:
	B = 1
	e = 0
	goto U
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	A = a1
	goto R
S:
	W = 0
	goto T
V:
	C = 0
	if B == C {
		F = C
		goto aa
	}
	i = e
	j = C
	l = q
	goto a
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	D = a7
	goto X
Y:
	E = 0
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	Z = bd
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+40))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	goto ae
x:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+36))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ac = bp
	goto y
z:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad != by {
		ae = 4
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad + ae
		i = d
		j = h
		l = g + ae
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+40))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	j = h
	l = g + 4
	goto a
A:
	H = 1
	ah = 0
	goto F
B:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	G = bG
	goto C
D:
	ag = 0
	goto E
G:
	if H != 0 {
		goto J
	}
	goto e
H:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+36))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aj = bM
	goto I
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, aP, d, B, aQ, aR, aS, aT, aU, aV, L, aW, o, aX, N, aY int32
	var O, aZ, P, a0, p, a1, k, Q, a2, R, e, a3, l, S, a4, T int32
	var f, C, q, r, a5, U, D, V, W, X, Y, Z, aa, ab, a6, a7 int32
	var a8, ac, h, i, ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an int32
	var ao, ap, aq, E, a9, ba, bb, ar, bc, t, bd, as, be, at, bf, au int32
	var av, u, aw, F, G, ax, ay, g, j, bg, n, bh, az, aA, aB, bi int32
	var aC, bj, v, w, x, H, I, bk, aD, aE, aF, y, z, bl, bm, aG int32
	var aH, aI, c, aJ, bn, A, bo, J, aK, K, bp, aL, aM, bq, aN int32
	_, _, _, _, _ = aX, a1, bd, bh, bo
	aO = l9
	aP = l10
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	d = l4
	B = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l8+B))))
	switch aQ {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
		c = d
	}
a:
	aJ = B + 1
	if aJ != 4 {
		d = c
		B = aJ
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l13)+4))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l13)+11)))
	bo = base.B2i32(A < 0)
	if A < 0 {
		goto k
	}
	J = A
l:
	if 1 < uint32(J) {
		goto m
	}
n:
	aM = l3&176 - 16
	if aM != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
j:
	e = d + l7
	if uint32(l5) <= uint32(e) {
		f = e
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	l = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if S < 0 {
		f = l
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+S<<2))))
	if a4&64 == 0 {
		f = l
		goto b
	}
	T = l + 1
	if uint32(T) < uint32(l5) {
		l = T
		goto q
	}
	f = l5
b:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l14 {
		goto r
	}
	E = f
s:
	if e == E {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l11)+4))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l11)+11)))
	bd = base.B2i32(t < 0)
	if t < 0 {
		goto u
	}
	as = t
v:
	if as != 0 {
		goto w
	}
	au = -1
x:
	av = 0
	u = au
	aw = E
	F = av
	G = av
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != G {
		v = u
		w = F
		x = G
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax + ay
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aP)
	g = 0
	j = F + ay
	bg = *(*int32)(unsafe.Add(a, uint32(l11)+4))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l11)+11)))
	bh = base.B2i32(n < g)
	if n < g {
		goto z
	}
	az = n
A:
	if uint32(az) <= uint32(j) {
		v = u
		w = j
		x = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l11)))
	if n < g {
		goto B
	}
	aB = l11
C:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+j))))
	if bi == 127 {
		v = -1
		w = j
		x = g
		goto c
	}
	if n < g {
		goto D
	}
	aC = l11
E:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(aC+j))))
	v = bj
	w = j
	x = g
c:
	H = 1
	I = aw - H
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + H
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bk)
	if e != I {
		u = v
		aw = I
		F = w
		G = x + H
		goto y
	}
F:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == aE {
		c = e
		goto a
	}
	aF = aE - 1
	if uint32(aF) <= uint32(C) {
		c = e
		goto a
	}
	y = aF
	z = C
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bl)
	aG = 1
	aH = z + aG
	aI = y - aG
	if uint32(aH) < uint32(aI) {
		y = aI
		z = aH
		goto G
	}
	c = e
	goto a
h:
	if l3&512 == 0 {
		c = d
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l12)+4))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l12)+11)))
	a1 = base.B2i32(p < 0)
	if p < 0 {
		goto H
	}
	k = p
I:
	if k == 0 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + Q
	c = d
	goto a
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l13)+4))
	o = int32(*(*int8)(unsafe.Add(a, uint32(l13)+11)))
	aX = base.B2i32(o < 0)
	if o < 0 {
		goto L
	}
	N = o
M:
	if N == 0 {
		c = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l13)))
	if o < 0 {
		goto N
	}
	O = l13
O:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aZ)
	c = d
	goto a
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l6, 32)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aV)
	c = d
	goto a
f:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	c = d
	goto a
L:
	N = aW
	goto M
N:
	O = aY
	goto O
H:
	k = a0
	goto I
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(l12)))
	if p < 0 {
		goto P
	}
	R = l12
Q:
	base.MemoryCopy(m, Q, R, k)
	goto K
P:
	R = a2
	goto Q
r:
	if uint32(f) <= uint32(e) {
		goto R
	}
	q = l14
	r = f - 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + D
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(a5)
	V = r - D
	W = q - D
	if uint32(r) <= uint32(e) {
		goto T
	}
	if q != 1 {
		q = W
		r = V
		goto S
	}
T:
	X = 1
	Y = V + X
	Z = 0
	if q == X {
		ac = Y
		h = Z
		i = Z
		goto U
	}
	aa = W
	ab = Y
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l6, 48)
	a = m.M
	b = m.StepsLeft
	ac = ab
	h = a8
	i = aa
U:
	if i <= 0 {
		goto d
	}
	ad = i & 3
	if ad != 0 {
		goto W
	}
	ai = i
X:
	if uint32(i) < 4 {
		goto d
	}
	aj = ai + 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + s
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(h)
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + s
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(h)
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am + s
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h)
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + s
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(h)
	ao = 4
	ap = aj - ao
	if ao < ap {
		aj = ap
		goto Y
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(aO)
	E = ac
	goto s
R:
	aa = l14
	ab = f
	goto V
W:
	ae = ad
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = af + ag
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(h)
	ah = ae - ag
	if ah != 0 {
		ae = ah
		goto Z
	}
	ai = i & -4
	goto X
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l6, 48)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar + 1
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bb)
	goto F
u:
	as = bc
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(l11)))
	if t < 0 {
		goto aa
	}
	at = l11
ab:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	au = bf
	goto x
aa:
	at = be
	goto ab
z:
	az = bg
	goto A
B:
	aB = aA
	goto C
D:
	aC = aA
	goto E
k:
	J = bn
	goto l
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = J - 1
	if K != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + K
	goto n
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(l13)))
	if A < 0 {
		goto ae
	}
	aL = l13
af:
	base.MemoryCopy(m, aK, aL+1, K)
	goto ad
ae:
	aL = bp
	goto af
o:
	if aM == 16 {
		goto ag
	}
	aN = l0
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	goto p
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = bq
	goto ah
}
func Fn800(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, h, d, g, e, o, i, j, u, p, q, f, v, w, k int32
	var r, l, n, s int32
	var x int64
	t = m.G0
	b = t - 144
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	g = h - d
	e = g >> 2
	if uint32(e) < uint32(l0) {
		goto b
	}
	if uint32(e) <= uint32(l0) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = d + l0<<2
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn624(m, 8518470, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = c - 1
	Fn155(m, 8453963)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	i = o - d
	if uint32(l0) <= uint32(i>>2) {
		goto e
	}
	if 1073741824 <= uint32(l0) {
		goto d
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(u)
	p = i >> 1
	if uint32(l0) < uint32(p) {
		goto f
	}
	q = l0
g:
	if 2147483644 <= uint32(i) {
		goto h
	}
	f = q
i:
	if uint32(f) <= 30 {
		goto j
	}
	if 1073741824 <= uint32(f) {
		goto c
	}
	m.StepsLeft = c - 1
	w = Fn909(m, f<<2)
	a = m.M
	c = m.StepsLeft
	k = w
k:
	r = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + f<<(uint(r)%32)
	l = k + g
	n = (l0 - e) << (uint(r) % 32)
	if n != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + l
	s = l - e<<2
	if g != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, _consts[2])) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.B2i32(d == 0)|base.B2i32(d == b+20) != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	goto a
e:
	j = (l0 - e) << 2
	if j != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = j + h
	goto a
p:
	base.MemoryFill(m, h, int32(0), j)
	goto q
f:
	q = p
	goto g
h:
	f = 1073741823
	goto i
j:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(v)
	k = b + 20
	goto k
l:
	base.MemoryFill(m, l, int32(0), n)
	goto m
n:
	base.MemoryCopy(m, s, d, g)
	goto o
}
func Fn1126(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aV, b, S, T, U, V, W, X, Y, e, h, Z, o, aa, p, ab int32
	var i, q, aW, aX, aY, ac, ad, r, s, t, ae, af, ag, ah, aZ, f int32
	var u, v, w, x, ai, j, y, a0, a1, a2, a3, a4, a5, aj, ak, a6 int32
	var z, d, a7, a8, a9, ba, al, am, A, bb, B, an, C, ao, ap, aq int32
	var ar, D, as, at, E, au, F, G, av, bc, aw, ax, bd, be, bf, ay int32
	var bg, az, bh, bi, aA, aB, bj, H, aC, aD, bk, aE, aF, I, bl, J int32
	var aG, K, aH, aI, aJ, aK, L, aL, aM, N, aN, O, P, aO, bm, aP int32
	var aQ, bn, bo, aR, bp, aS, bq, k, aT int32
	var aU, br, bs, bt, Q, R, bu, bv, l, n, bw, g, bx int64
	aV = m.G0
	b = aV - 32
	m.G0 = b
	S = -2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = -1640531527
	X = 5
	Y = (T ^ base.I32_rotl((U^base.I32_rotl(V*W, X))*W, X)) * -480352335
	if uint32(Y) <= 1 {
		goto h
	}
	e = Y & S
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	Z = base.I32_wrap_i64(aU) & 255
	o = int32(uint32(e) >> (uint(Z) % 32))
	aa = 2
	p = h + o<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ab = 32 - Z
	i = h + int32(1)<<(uint(ab)%32)<<(uint(aa)%32) + o*12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto k
	}
	if q&-2 != e {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW != V {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aX != U {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aY != T {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = bs
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	if base.I32_wrap_i64(g) == 0 {
		goto f
	}
	ak = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(g)>>32)))))
	if uint32(ak) < uint32(a6) {
		aT = ak
		goto l
	}
f:
	z = 0
	d = b + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a7) < 2 {
		k = z
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8 == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == 1 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aA = 32 - bi
	aB = int32(1) << (uint(aA) % 32)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj != 0 {
		goto o
	}
	H = 0
p:
	if uint32(az+bh) < uint32(int32(uint32(H*3)>>2)) {
		goto b
	}
	aC = 2
	if uint32(az) < uint32(int32(uint32(H)>>(uint(aC)%32))) {
		goto q
	}
	aD = aB
r:
	m.StepsLeft = c - 1
	bk = Fn1127(m, l0, aD)
	a = m.M
	c = m.StepsLeft
	switch bk - 1 {
	case 0:
		goto s
	case 1:
		k = z
		goto d
	default:
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bp
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = bx
	aS = 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bq + aS
	k = aS
d:
	aT = k
l:
	m.G0 = b + 32
	m.StepsLeft = c
	return aT
h:
	e = S
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	goto f
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = br
	goto e
a:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	ad = -1
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	r = q
	s = h
	t = 1
	ae = o
	af = p
	ag = ac
	Q = aU
	R = bt
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ah = b + 8
	if ag != 0 {
		f = s
		u = ah
		l = Q
		n = R
		v = 1
		goto g
	}
	if r == 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = r | 1
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = aZ
	u = b + 24
	l = bv
	n = R
	v = 0
g:
	w = (t + ae) & int32(int64(ad<<(uint(ab)%32))^int64(ad))
	x = f + w<<2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if f != 0 {
		goto v
	}
	ai = 0
w:
	j = f + ai<<2 + w*12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto x
	}
	aj = u
y:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	bw = *(*int64)(unsafe.Add(a, uint32(aj)))
	g = bw
	goto e
u:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	f = s
	u = ah
	l = Q
	n = bu
	v = 1
	goto g
v:
	ai = int32(1) << (uint(32-base.I32_wrap_i64(l)&255) % 32)
	goto w
c:
	r = y
	s = f
	t = t + 1
	ae = w
	af = x
	ag = v
	Q = l
	R = n
	goto t
x:
	if y&-2 != e {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 != a1 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != a3 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != a5 {
		goto c
	}
	aj = b + 24
	goto y
m:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = c - 1
	ba = Fn1127(m, l0, int32(1)<<(uint(32-a9)%32))
	a = m.M
	c = m.StepsLeft
	if ba == 2 {
		k = z
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	am = 32 - al
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = int32(uint32(bb) >> (uint(al) % 32))
	an = 2
	C = A + B<<(uint(an)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ao) < uint32(an) {
		goto z
	}
	aq = -1
	ar = B
	D = 1
	as = C
	at = ao
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at | E
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = (ar + D) & int32(int64(aq<<(uint(am)%32))^int64(aq))
	G = au + F<<2
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(E) < uint32(av) {
		ar = F
		D = D + E
		as = G
		at = av
		goto A
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aw = G
	ax = au + int32(1)<<(uint(32-bc)%32)<<2 + F*12
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	goto b
z:
	if A != 0 {
		goto C
	}
	ap = 0
D:
	aw = C
	ax = A + ap<<2 + B*12
	goto B
C:
	ap = int32(1) << (uint(am) % 32)
	goto D
n:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bf - ay
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg | ay
	goto b
o:
	H = aB
	goto p
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aF = 32 - aE
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = int32(uint32(bl) >> (uint(aE) % 32))
	aG = 2
	K = I + J<<(uint(aG)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aH) < uint32(aG) {
		goto E
	}
	aJ = -1
	aK = J
	L = 1
	aL = K
	aM = aH
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM | N
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = (aK + L) & int32(int64(aJ<<(uint(aF)%32))^int64(aJ))
	P = aN + O<<2
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(N) < uint32(aO) {
		aK = O
		L = L + N
		aL = P
		aM = aO
		goto F
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aP = P
	aQ = aN + int32(1)<<(uint(32-bm)%32)<<2 + O*12
G:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	goto b
q:
	aD = aC << (uint(aA) % 32)
	goto r
E:
	if I != 0 {
		goto H
	}
	aI = 0
I:
	aP = K
	aQ = I + aI<<2 + J*12
	goto G
H:
	aI = int32(1) << (uint(aF) % 32)
	goto I
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, v, ax, g, Q, ay, az, R, w, x, aA, aB, S, aC, l, T int32
	var i, y, aD, z, U, h, V, j, aE, W, aF, X, aG, Y, aH, aI int32
	var aJ, aK, A, B, Z, aL, aM, aN, aa, ab, ac, aO, ad, C, ae, k int32
	var c, n, d, D, aP, aQ, aR, aS, aT, af, ag, aU, aV, aW, aX, E int32
	var o, p, F, aY, aZ, G, ah, ai, q, a0, aj, ak, a1, al, am, e int32
	var H, r, I, a2, a3, a4, a5, s, an, ao, J, a6, ap, aq, ar, a7 int32
	var as, at, f, K, t, L, a8, a9, ba, u, au, av, N, bb, O, bc int32
	var bd, aw int64
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P&16 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn5955(m, l2, l0)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	g = v
	Q = ax
m:
	if Q&1024 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ay == 2 {
		goto b
	}
	m.StepsLeft = b - 1
	az = Fn5134(m, l1)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
b:
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	aw = bd * 6
	R = base.I32_wrap_i64(int64(uint64(aw) >> 32))
	if R == 0 {
		goto n
	}
o:
	if l0 != 0 {
		goto p
	}
q:
	goto a
l:
	g = l2
	Q = P
	goto m
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	i = l - T
	y = i + T
	aD = base.B2i32(uint32(y) < uint32(i))
	if uint32(y) < uint32(i) {
		goto s
	}
	z = y
t:
	if uint32(x) < uint32(w) {
		goto u
	}
	U = x
v:
	if R != 0 {
		goto w
	}
	h = U
x:
	V = 0
	if base.B2i32(uint32(z) <= uint32(z+h))&base.B2i32(aD == V) == V {
		goto y
	}
	X = l1 + 4
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = aG - l
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if aH == 1 {
		goto z
	}
	if uint32(h) <= uint32(Y) {
		A = l
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn1106(m, X, h)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto e
	}
	goto a
n:
	w = base.I32_wrap_i64(aw)
	x = w + 2
	aA = base.B2i32(uint32(x) < uint32(w))
	if aA == 0 {
		goto r
	}
	goto o
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aB + S
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aC - S
	goto q
s:
	z = 0
	goto t
u:
	U = 0
	goto v
w:
	h = 2
	goto x
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto A
	}
B:
	goto a
A:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+160))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = aE + W
	m.StepsLeft = b - 1
	Fn1069(m, j, 129, 0)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = aF - W
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = A + h
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&1024 == 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B&64 != 0 {
		goto D
	}
	G = aZ
E:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if a0 == 1 {
		goto F
	}
	ap = 1
	aq = ai + ah<<(uint(ap)%32)
	ar = aq + i<<(uint(ap)%32)
	a7 = 34
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(a7)
	as = ar + 2
	if q != 0 {
		goto G
	}
	N = as
H:
	bb = 34
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bb)
	O = int32(uint32(N-aq+2) >> 1)
f:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = O + bc
	m.StepsLeft = b
	return 1
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = aK
	goto c
z:
	if uint32(h) <= uint32(Y) {
		A = l
		goto c
	}
	m.StepsLeft = b - 1
	aI = Fn1105(m, X, h)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto e
	}
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	aa = 1
	ab = aM + aN<<(uint(aa)%32)
	ac = ab + i<<(uint(aa)%32)
	aO = 34
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(aO)
	ad = ac + 2
	if Z != 0 {
		goto I
	}
	F = ad
J:
	aY = 34
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aY)
	O = int32(uint32(F-ab+2) >> 1)
	goto f
I:
	if B&64 != 0 {
		goto K
	}
	C = aL
L:
	ae = C + Z<<1
	k = C
	c = ad
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = k + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(d) <= 255 {
		goto N
	}
	if d&63488 != 55296 {
		goto O
	}
	if base.B2i32(d&56320 != 55296)|base.B2i32(uint32(ae) <= uint32(n)) != 0 {
		goto g
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aS&64512 != 56320 {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(aT)
	af = 4
	o = c + af
	p = k + af
h:
	if ae != p {
		k = p
		c = o
		goto M
	}
	F = o
	goto J
K:
	C = g + 8
	goto L
d:
	o = E
	p = n
	goto h
i:
	E = c + 12
	goto d
N:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	if D == 0 {
		goto P
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(D)
	aP = 92
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aP)
	if D != 117 {
		E = c + 4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3145776
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aQ)
	aR = int32(uint32(d)>>4) | 48
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aR)
	goto i
P:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	o = c + 2
	p = n
	goto h
O:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	E = c + 2
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7667804
	ag = 15
	aU = int32(*(*int8)(unsafe.Add(a, uint32(d&ag)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aU)
	aV = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(d)>>12))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aV)
	aW = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(d&240)>>4))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aW)
	aX = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(d)>>8)&ag)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aX)
	goto i
D:
	G = g + 8
	goto E
F:
	aj = ah + ai
	ak = aj + i
	a1 = 34
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a1)
	al = ak + 1
	if q != 0 {
		goto Q
	}
	J = al
R:
	a6 = 34
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(a6)
	O = J - aj + 1
	goto f
Q:
	am = q
	e = al
	H = G
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[5]))))
	if I == 0 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(I)
	a2 = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a2)
	if I != 117 {
		s = e + 2
		goto j
	}
	a3 = 12336
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a4)
	a5 = int32(uint32(r)>>4) | 48
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a5)
	s = e + 6
j:
	an = 1
	ao = am - an
	if ao != 0 {
		am = ao
		e = s
		H = H + an
		goto S
	}
	J = s
	goto R
T:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	s = e + 1
	goto j
G:
	at = q
	f = as
	K = G
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[5]))))
	if L == 0 {
		goto V
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(L)
	a8 = 92
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a8)
	if L != 117 {
		u = f + 4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3145776
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(a9)
	ba = int32(uint32(t)>>4) | 48
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(ba)
	u = f + 12
k:
	au = 1
	av = at - au
	if av != 0 {
		at = av
		f = u
		K = K + au
		goto U
	}
	N = u
	goto H
V:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = f + 2
	goto k
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, o, z, af, ag, ah, ai, aj, f, A, ak, B, al, am, an int32
	var ao, ap, aq, d, s, ar, C, as, D, E, at, au, F, G, av, aw int32
	var h, e, ax, ay, az, H, aA, aB, aC, aD, g, aE, t, aF, I, u int32
	var J, aG, K, aH, L, N, aI, O, P, aJ, Q, aK, R, aL, S, T int32
	var aM, i, v, aN, aO, U, V, W int32
	var l, aP, j, p, q, w, aQ, aR, X, Y, k int64
	var x, Z, aa, aS, ab, aT, ac, r, ad, n, y float64
	ae = m.G0
	c = ae - 48
	m.G0 = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l&-4294967296 != -498216206336 {
		j = l
		goto d
	}
	o = base.I32_wrap_i64(l)
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 25361976 {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ah&48 != 0 {
		j = l
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 25437567 {
		j = l
		goto d
	}
	f = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ak&48 != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al != 25437567 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+672))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if an == ap {
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aq != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	s = d & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if ar != 0 {
		h = d
		goto b
	}
	C = s - -64
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(d)>>6)&16380-256)))))
	D = int32(uint32(d) >> 3)
	if int32(uint32(as)>>(uint(D)%32))&1 != 0 {
		h = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+32))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if at != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if au == 1 {
		h = d
		goto b
	}
	F = 1
	G = D&131071 + F
	av = 0
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(G)>>3)&32764-256)))))
	if int32(uint32(aw)>>(uint(G)%32))&F == av {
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
		goto q
	}
r:
	if e == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25361976 {
		t = e
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = aP
d:
	if 18446743528248705024 <= uint64(j) {
		goto t
	}
	H = 0
u:
	switch H {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	m.G0 = c + 48
	m.StepsLeft = b
	return U
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	I = 16
	x = *(*float64)(unsafe.Add(a, uint32(t+I)))
	if l1 != 0 {
		goto D
	}
	u = 8637704
E:
	p = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(p) <= 18446743536838639615 {
		goto F
	}
	J = 0
	m.StepsLeft = b - 1
	aG = Fn1672(m, l0, u, c+24)
	a = m.M
	b = m.StepsLeft
	if aG == J {
		v = J
		goto g
	}
G:
	if uint32(l1) < 2 {
		goto h
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(q) <= 18446743536838639615 {
		goto H
	}
	K = 0
	m.StepsLeft = b - 1
	aH = Fn1672(m, l0, l2+24, c+16)
	a = m.M
	b = m.StepsLeft
	if aH == K {
		v = K
		goto g
	}
h:
	if base.F64_ne(x, x) != 0 {
		goto I
	}
	w = base.I64_trunc_sat_f64_s(x)
	if 2 <= uint32(l1) {
		goto J
	}
	aR = base.I64_div_u_s(w+46387767571200000, int64(86400000))
	O = 3
	P = base.I32_wrap_i64(aR)<<2 | O
	aJ = base.I32_rem_u_s(P, int32(146097))
	Q = aJ | O
	aK = base.I32_div_u_s(Q*2939745, int32(11758980))
	R = 2141
	aL = base.I32_div_u_s((aK*R+1305)&65535, R)
	S = P
	T = Q
	ab = base.F64_convert_i32_u(aL + 1)
K:
	X = base.I64_extend_i32_u(T) * 2939745
	aM = base.I32_div_u_s(S, int32(146097))
	aT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ac = Fn1377(m, base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(X)>>32))+aM*100+base.B2i32(3598247879 < uint32(base.I32_wrap_i64(X)))-1468000), aT, ab)
	a = m.M
	b = m.StepsLeft
	Y = base.I64_rem_s(w, int64(86400000))
	if uint64(base.I64_reinterpret_f64(ac)&9223372036854775807) < 9218868437227405312 {
		goto L
	}
	r = math.Float64frombits(uint64(0x7ff8000000000000))
M:
	if base.F64_le(base.F64_abs(r), float64(8.64e+15)) == 0 {
		n = math.Float64frombits(uint64(0xffffffffffffffff))
		goto i
	}
	ad = float64(0)
	if base.F64_eq(r, ad) != 0 {
		n = ad
		goto i
	}
	n = base.F64_add(base.F64_trunc(r), float64(0))
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i+72))) = k
	*(*int64)(unsafe.Add(a, uint32(i - -64))) = k
	*(*int64)(unsafe.Add(a, uint32(i+56))) = k
	*(*int64)(unsafe.Add(a, uint32(i+48))) = k
	*(*int64)(unsafe.Add(a, uint32(i+40))) = k
	*(*int64)(unsafe.Add(a, uint32(i+32))) = k
	if base.F64_ne(n, n) != 0 {
		goto N
	}
	y = n
O:
	*(*float64)(unsafe.Add(a, uint32(i+16))) = y
	*(*float64)(unsafe.Add(a, uint32(l2))) = y
P:
	v = 1
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = v
	V = aN
	W = aO
	goto f
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	U = 0
	V = aE
	W = l0 + 12
	goto f
k:
	t = o
	goto e
m:
	e = f
	goto c
n:
	e = f
	goto c
o:
	e = f
	goto c
p:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
q:
	if f != e {
		f = e
		goto l
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8488424
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto j
x:
	g = 8477382
	goto a
y:
	g = 8534366
	goto a
z:
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto a
A:
	g = 8411591
	goto a
C:
	g = 8479425
	goto a
B:
	g = 8493787
	goto a
v:
	g = 8480040
	goto a
w:
	g = 8529440
	goto a
t:
	H = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto u
D:
	u = l2 + I
	goto E
F:
	if uint64(p) < 18446743528248705024 {
		goto Q
	}
	Z = base.F64_convert_i32_s(base.I32_wrap_i64(p))
R:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Z
	goto G
Q:
	Z = base.F64_reinterpret_i64(p)
	goto R
H:
	if uint64(q) < 18446743528248705024 {
		goto S
	}
	aa = base.F64_convert_i32_s(base.I32_wrap_i64(q))
T:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aa
	goto h
S:
	aa = base.F64_reinterpret_i64(q)
	goto T
I:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto P
J:
	aQ = base.I64_div_u_s(w+46387767571200000, int64(86400000))
	L = 3
	N = base.I32_wrap_i64(aQ)<<2 | L
	aI = base.I32_rem_u_s(N, int32(146097))
	aS = *(*float64)(unsafe.Add(a, uint32(c)+16))
	S = N
	T = aI | L
	ab = aS
	goto K
L:
	r = base.F64_add(base.F64_mul(ac, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(Y>>63)&86400000+base.I32_wrap_i64(Y)))
	goto M
N:
	y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto O
}
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ad, b, d, ae, af, ag, x, ah, ai, aj, e, ak, al, am, an, ao int32
	var y, ap, aq, g, z, A, h, ar, B, as, C, at, D, au, av, aw int32
	var E, ax, F, G, i, ay, az, aA, H, I, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, k, J, aL, l, aM, K, aN, aO, aP, L, aQ, N int32
	var aR, O, aS, n, f, aT, aU, o, aV, aW, aX, aY, p, aZ, a0, P int32
	var Q, a1, a2, a3, R, S, T, a4, a5, a6, a7, a8, j, a9, ba, q int32
	var bb, bc, bd, be, r, s, t, u, bf, bg, bh int32
	var v, U, V, W, X, Y, Z, bi, w, aa, ab, ac, bj int64
	_, _, _ = ai, al, bf
	ad = m.G0
	b = ad - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if d != 0 {
		goto i
	}
j:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = v & -4294967296
	if U == -498216206336 {
		goto k
	}
	if v&-17179869184 == -532575944704 {
		goto l
	}
	m.StepsLeft = c - 1
	aq = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	g = aq
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	z = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	if g == 0 {
		goto n
	}
	h = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(g) | -498216206336
	B = 0
	m.StepsLeft = c - 1
	as = Fn6869(m, l0, 4, b+40)
	a = m.M
	c = m.StepsLeft
	if as == B {
		q = B
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(18446743528248705023 < uint64(V))|base.B2i32(uint64(V&9223372036854775807) < 9218868437227405312) == 0 {
		goto o
	}
	C = b + 56
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+1820))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(E) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	F = b + 120
	G = b + 72
	i = b + 24
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if H != 0 {
		goto p
	}
q:
	m.StepsLeft = c - 1
	aB = Fn6978(m, l0, C, G, F, i)
	a = m.M
	c = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aB != 0 {
		goto g
	}
	j = 0
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	q = j
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = q
	s = bd
	t = be
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u != 0 {
		goto r
	}
s:
	m.G0 = b + 128
	m.StepsLeft = c
	return r
i:
	ae = 8506970
	af = 8554377
	ag = b + 60
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ah) <= uint32(x) {
		goto t
	}
u:
	ai = 4
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	e = aj + x*40
	ak = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ae))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(af))
	al = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(ag))
	am = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+32)), uint32(am))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+24)), uint32(ak))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	ao = an + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(ao))
	goto j
t:
	m.StepsLeft = c - 1
	Fn5250(m, d)
	a = m.M
	c = m.StepsLeft
	goto u
k:
	g = base.I32_wrap_i64(v)
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if U == -532575944704 {
		goto v
	}
	y = 8529440
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	r = 0
	s = l0 + 12
	t = ap
	goto h
v:
	y = 8480040
	goto w
n:
	r = 0
	s = z
	t = A
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -532575944704
	q = 1
	goto f
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if W&-4294967296 != -498216206336 {
		goto c
	}
	k = base.I32_wrap_i64(W)
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(l == 25515568)|base.B2i32(l == 25515592) != 0 {
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if aM&48 == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if L == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if aQ != 0 {
		goto d
	}
c:
	N = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 104, N, 1)
	a = m.M
	c = m.StepsLeft
	j = N
	goto b
y:
	m.StepsLeft = c - 1
	aG = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, C, G, F, i)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aG != 0 {
		goto g
	}
	j = 0
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto y
	}
	goto q
d:
	X = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	if X == 0 {
		goto z
	}
	Y = X | -498216206336
A:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	O = b + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	Z = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	f = b - -64
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aT-16))) = bi
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(aU-8))) = w
	if w&-4294967296 != -498216206336 {
		goto e
	}
	o = base.I32_wrap_i64(w)
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+6)))
	if aY&2 == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(i)))
	if aa&-4294967296 != -498216206336 {
		goto a
	}
	p = base.I32_wrap_i64(aa)
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	if base.B2i32(P != 25515568)&base.B2i32(P != 25515592) != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if ab&96 != 0 {
		goto a
	}
	Q = base.I32_wrap_i64(ab)
	if Q&128|base.B2i32(Q&7 == 6) != 0 {
		goto a
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(p+32))))
	if ac == 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac))+8)))
	if a1&14 == 0 {
		goto e
	}
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o+56)))
	R = *(*int32)(unsafe.Add(a, uint32(a3)+840))
	if R != 0 {
		goto B
	}
	S = o
C:
	*(*int64)(unsafe.Add(a, uint32(a2-8))) = base.I64_extend_i32_u(S) | -498216206336
e:
	m.StepsLeft = c - 1
	T = Fn5155(m, l0, f, 0, n)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto D
	}
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	j = T
	goto b
x:
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+132))
	m.StepsLeft = c - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, K, k)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		goto c
	}
	goto d
z:
	Y = -532575944704
	goto A
B:
	S = R
	goto C
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int64)(unsafe.Add(a, uint32(a4-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bj
	goto E
r:
	bf = 8
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	bh = bg - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(bh))
	goto s
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ct, d, C, cu, s, aB, t, i, cv, cw, cx, cy, aC, aD, cz, aE int32
	var aF, T, j, cA, cB, U, cC, cD, cE, aG, aH, cF, V, cG, cH, cI int32
	var aI, D, cJ, aJ, W, aK, X, aL, Y, aM, cK, aN, aO, aP, aQ, f int32
	var cL, l, cM, cN, cO, cP, cQ, cR, cS, aR, cT, cU, cV, cW, cX, Z int32
	var cY, cZ, E, u, k, c0, c1, c2, c3, aS, aT, c4, aU, aV, aa, F int32
	var aW, v, G, n, aX, aY, aZ, a0, a1, a2, e, c, o, a3, ab, a4 int32
	var a5, a6, a7, a8, ac, a9, ba, bb, ad, ae, bc, bd, be, bf, bg, bh int32
	var c5, p, w, c6, bi, H, bj, bk, bl, bm, bn, bo, I, bp, bq, br int32
	var bs, af, bt, bu, ag, bv, ah, ai, bw, c7, bx, by, J, K, aj, bz int32
	var x, c8, c9, g, da, y, bA, ak, bB, L, bC, bD, bE, bF, al, bG int32
	var bH, bI, db, bJ, bK, bL, bM, bN, am, an, ao, bO, dc, bP, bQ, bR int32
	var ap, aq, bS, dd, de, bT, bU, df, dg, N, dh, q, r, bV, di, bW int32
	var O, bX, dj, ar, bY, dk, bZ, b0, b1, dl, as, b2, dm, b3, b4, dn int32
	var do, dp, dq, dr, P, ds, at, b5, z, dt, du, h, dv, A, b6, au int32
	var b7, Q, b8, b9, ca, cb, av, cc, cd, ce, dw, cf, cg, ch, ci, cj int32
	var aw, ax, ay, ck, dx, cl, cm, cn, az, aA, co, dy, dz, cp, cq, dA int32
	var dB, R, dC, dD, S, dE, cr, dF, cs, dG, dH, B int32
	var dI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cv, cw, cx, cJ, cT, cY, c0, c1, c2, dh, dC, dH
	ct = m.G0
	d = ct - 16
	m.G0 = d
	C = 2
	if 1073741824 < uint32(l1) {
		B = C
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto p
	}
	if 536870911 < uint32(l1) {
		goto q
	}
	E = l1 << 3
	m.StepsLeft = b - 1
	u = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto r
	}
	F = 0
	m.StepsLeft = b - 1
	aW = Fn3834(m, k, F, E, F)
	a = m.M
	b = m.StepsLeft
	if aW == F {
		v = F
		goto d
	}
	m.StepsLeft = b - 1
	Fn1132(m, l0, E)
	a = m.M
	b = m.StepsLeft
	v = aW
d:
	G = v
j:
	if G == 0 {
		B = C
		goto c
	}
	n = G
e:
	aX = 32 - cu
	aY = int32(1) << (uint(aX) % 32)
	if s != 0 {
		goto s
	}
	aZ = 0
t:
	if l1 == 0 {
		goto k
	}
	a0 = l1 & 7
	a1 = l1 << 2
	if uint32(l1) < 8 {
		goto u
	}
	a2 = l1 & 2147483640
	e = n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	o = e + a1
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(e+a3))) = c
	*(*int32)(unsafe.Add(a, uint32(o+a3))) = c
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(e+ab))) = c
	*(*int32)(unsafe.Add(a, uint32(o+ab))) = c
	a4 = 12
	*(*int32)(unsafe.Add(a, uint32(e+a4))) = c
	*(*int32)(unsafe.Add(a, uint32(o+a4))) = c
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(e+a5))) = c
	*(*int32)(unsafe.Add(a, uint32(o+a5))) = c
	a6 = 20
	*(*int32)(unsafe.Add(a, uint32(e+a6))) = c
	*(*int32)(unsafe.Add(a, uint32(o+a6))) = c
	a7 = 24
	*(*int32)(unsafe.Add(a, uint32(e+a7))) = c
	*(*int32)(unsafe.Add(a, uint32(o+a7))) = c
	a8 = 28
	*(*int32)(unsafe.Add(a, uint32(e+a8))) = c
	*(*int32)(unsafe.Add(a, uint32(o+a8))) = c
	ac = e + 32
	a9 = a2 - ab
	if a9 != 0 {
		a2 = a9
		e = ac
		goto v
	}
	if a0 == 0 {
		goto k
	}
	ba = ac
	bb = ac + l1<<2
w:
	ad = bb
	ae = ba
	bc = a0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	be = 4
	bf = bc - 1
	if bf != 0 {
		ad = ad + be
		ae = ae + be
		bc = bf
		goto x
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	if uint32(l1) < 2 {
		goto y
	}
	bg = base.I32_clz(l1 - 1)
z:
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bg) | dI&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + aZ<<2
	if s != 0 {
		goto A
	}
B:
	B = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
p:
	if 536870911 < uint32(l1) {
		B = C
		goto c
	}
	aB = l1 << 3
	m.StepsLeft = b - 1
	t = Fn1061(m, aB)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		B = C
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = 48
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	cx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(aB)))
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(cy) < uint32(aC) {
		n = t
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+968))
	if cz != 0 {
		n = t
		goto e
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aF == -1 {
		goto C
	}
	T = aF
D:
	if uint32(aE) < uint32(T) {
		n = t
		goto e
	}
	j = aD + 832
	cA = 5
	cB = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cB+172)))
	cC = *(*int32)(unsafe.Add(a, uint32(U)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+968))
	if cD != 0 {
		goto g
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(aG)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(aE) | base.I64_extend_i32_u(T)<<32
	if cE == aH {
		goto E
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(cV)
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cW != 99 {
		goto g
	}
F:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(cA))
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	cY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Z)+1260)), base.Ui32(int32(2))))
	cZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+1276)), uint32(cZ))
	m.StepsLeft = b - 1
	Fn7353(m, Z)
	a = m.M
	b = m.StepsLeft
g:
	n = t
	goto e
C:
	T = aC
	goto D
E:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(cF)+68))
	if V != U {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)+112))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+968))
	if cH&-2 == 2 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V)+112))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(cI)+3668)) = uint8(aI)
	D = *(*int32)(unsafe.Add(a, uint32(V)+112))
	cJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+944))
	if aJ == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+940))
	aK = aJ << 2
	X = aK - 4
	aL = 28
	if X&aL != aL {
		goto G
	}
	aQ = W
H:
	if uint32(X) < 28 {
		goto m
	}
	f = aQ
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+2316)) = uint8(l)
	cM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(cM)+2316)) = uint8(l)
	cN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(cN)+2316)) = uint8(l)
	cO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(cO)+2316)) = uint8(l)
	cP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(cP)+2316)) = uint8(l)
	cQ = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(cQ)+2316)) = uint8(l)
	cR = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(cR)+2316)) = uint8(l)
	cS = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(cS)+2316)) = uint8(l)
	aR = f + 32
	if aR != W+aK {
		f = aR
		goto I
	}
m:
	cT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(int32(1))))
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cU == 99 {
		goto F
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Y = W
	aM = 0 - (int32(uint32(X)>>2)+1)&7
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(cK)+2316)) = uint8(aN)
	aO = Y + 4
	aP = aM + aN
	if aP != 0 {
		Y = aO
		aM = aP
		goto J
	}
	aQ = aO
	goto H
q:
	G = 0
	goto j
r:
	c0 = 48
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	c2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(E)))
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(c3) < uint32(aS) {
		v = u
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aT)+968))
	if c4 != 0 {
		v = u
		goto d
	}
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if aV == -1 {
		goto K
	}
	aa = aV
L:
	if uint32(aU) < uint32(aa) {
		v = u
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, aT+832, k, 5, aU, aa)
	a = m.M
	b = m.StepsLeft
	G = u
	goto j
K:
	aa = aS
	goto L
s:
	aZ = aY
	goto t
u:
	ba = n
	bb = a1 + n
	goto w
y:
	bg = 32
	goto z
A:
	bh = aY
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G0
	p = c5 - 16
	m.G0 = p
	w = d + 8
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c6)))
	if uint32(bi) < 2 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	bk = 32 - bj
	bl = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bm = bi & -2
	bn = int32(uint32(bm) >> (uint(bj) % 32))
	bo = 2
	I = bl + bn<<(uint(bo)%32)
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bp) < uint32(bo) {
		goto N
	}
	br = -1
	bs = bp
	af = 1
	bt = I
	bu = bn
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | ag
	bv = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ah = (af + bu) & int32(int64(br<<(uint(bk)%32))^int64(br))
	ai = bv + ah<<2
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(ag) < uint32(bw) {
		bs = bw
		af = af + ag
		bt = ai
		bu = ah
		goto O
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	bx = 2
	by = ai
	J = bv + int32(1)<<(uint(32-c7)%32)<<(uint(bx)%32) + ah<<(uint(bx)%32)
P:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bm
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	if aj != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
h:
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ds) < 2 {
		S = P
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if b5 == 0 {
		S = P
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b5&-1048576)))
	if z == 0 {
		S = P
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if dt != 1 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if at == du {
		goto R
	}
	h = z + 128
	dv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dv == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b6 = -2
	au = *(*int32)(unsafe.Add(a, uint32(p+12)))
	b7 = au * -480352335
	if uint32(b7) <= 1 {
		goto S
	}
	Q = b7 & b6
T:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b9 = int32(uint32(Q) >> (uint(b8) % 32))
	ca = b9 << 2
	cb = A + ca
	av = *(*int32)(unsafe.Add(a, uint32(cb)))
	if av == 0 {
		goto b
	}
	cc = 32 - b8
	if A != 0 {
		goto U
	}
	cd = 0
V:
	ce = A + cd<<2
	if Q == av&-2 {
		goto W
	}
X:
	cf = -1
	cg = int32(int64(cf<<(uint(cc)%32)) ^ int64(cf))
	ch = cg & (b9 + 1)
	ci = A + ch<<2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == 0 {
		goto b
	}
	aw = 2
	ax = cj
	ay = ch
	ck = ci
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == ax&-2 {
		goto Z
	}
aa:
	cl = (aw + ay) & cg
	cm = A + cl<<2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn != 0 {
		aw = aw + 1
		ax = cn
		ay = cl
		ck = cm
		goto Y
	}
b:
	dD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = dD
i:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	m.G0 = p + 16
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dE + cr
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dF + cr
	cs = bh - 1
	if cs != 0 {
		bh = cs
		goto M
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dG)+48)), base.Ui32(int32(8)<<(uint(aX)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto B
N:
	if bl != 0 {
		goto ab
	}
	bq = 0
ac:
	by = I
	J = I + bq<<2
	goto P
ab:
	bq = int32(1) << (uint(bk) % 32)
	goto ac
Q:
	bz = aj & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if c8 != 1 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if K == c9 {
		goto ad
	}
	g = x + 128
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if da == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bA = -2
	ak = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bB = ak * -480352335
	if uint32(bB) <= 1 {
		goto ae
	}
	L = bB & bA
af:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bD = int32(uint32(L) >> (uint(bC) % 32))
	bE = bD << 2
	bF = y + bE
	al = *(*int32)(unsafe.Add(a, uint32(bF)))
	if al == 0 {
		goto a
	}
	bG = 32 - bC
	if y != 0 {
		goto ag
	}
	bH = 0
ah:
	bI = y + bH<<2
	if L == al&-2 {
		goto ai
	}
aj:
	bJ = -1
	bK = int32(int64(bJ<<(uint(bG)%32)) ^ int64(bJ))
	bL = bK & (bD + 1)
	bM = y + bL<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		goto a
	}
	am = 2
	an = bN
	ao = bL
	bO = bM
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == an&-2 {
		goto al
	}
am:
	bP = (am + ao) & bK
	bQ = y + bP<<2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		am = am + 1
		an = bR
		ao = bP
		bO = bQ
		goto ak
	}
a:
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	q = *(*int32)(unsafe.Add(a, uint32(bz)))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	r = q + 128
	bV = p + 8
	di = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if di != 1 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+256))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bX != 0 {
		goto an
	}
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if b1 != 0 {
		goto ap
	}
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if dn != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(dq) < uint32(dr) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 20)
	a = m.M
	b = m.StepsLeft
f:
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto a
ae:
	L = bA
	goto af
ag:
	bH = int32(1) << (uint(bG) % 32)
	goto ah
n:
	if uint32(ap) < 2 {
		goto a
	}
	if ap&1 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
au:
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = 1
	bU = de - bT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bU
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg != 0 {
		goto av
	}
	N = 0
aw:
	if base.B2i32(uint32(N) < 5)|base.B2i32(uint32(int32(uint32(N)>>2)) < uint32(bU)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn1135(m, g, int32(uint32(N)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	db = *(*int32)(unsafe.Add(a, uint32(bE+bI)))
	if db == ak {
		ap = al
		aq = bF
		goto n
	}
	goto aj
al:
	dc = *(*int32)(unsafe.Add(a, uint32(bI+ao<<2)))
	if dc == ak {
		ap = an
		aq = bO
		goto n
	}
	goto am
at:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS
	dd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dd + bS
	goto au
av:
	N = bT << (uint(32-df) % 32)
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ar = dj
	bY = bX << 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(bW-dk) <= 1048575 {
		goto f
	}
	bZ = 4
	b0 = bY - bZ
	if b0 != 0 {
		ar = ar + bZ
		bY = b0
		goto ay
	}
	goto ao
ap:
	dl = *(*int32)(unsafe.Add(a, uint32(O)+80))
	as = dl
	b2 = b1 << 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bW-dm) <= 1048575 {
		goto f
	}
	b3 = 4
	b4 = b2 - b3
	if b4 != 0 {
		as = as + b3
		b2 = b4
		goto az
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	do = Fn1535(m, r, q+156)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto ax
	}
	goto as
R:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto b
S:
	Q = b6
	goto T
U:
	cd = int32(1) << (uint(cc) % 32)
	goto V
o:
	if uint32(az) < 2 {
		goto b
	}
	if az&1 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
aB:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cp = 1
	cq = dz - cp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cq
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dB != 0 {
		goto aC
	}
	R = 0
aD:
	if base.B2i32(uint32(R) < 5)|base.B2i32(uint32(int32(uint32(R)>>2)) < uint32(cq)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dC = Fn1135(m, h, int32(uint32(R)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
W:
	dw = *(*int32)(unsafe.Add(a, uint32(ca+ce)))
	if dw == au {
		az = av
		aA = cb
		goto o
	}
	goto X
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(ce+ay<<2)))
	if dx == au {
		az = ax
		aA = ck
		goto o
	}
	goto aa
aA:
	co = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = co
	dy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dy + co
	goto aB
aC:
	R = cp << (uint(32-dA) % 32)
	goto aD
}
func Fn2543(m *base.Module, l0 int32, l1 int32) {
	var y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, c, am, by, bz, bA, bB, z, l, bC, an, bD, ao, ap, d, bE int32
	var bF, bG, bH, A, aq, ar, bI, as, at, B, au, C, av, bJ, aw, ax int32
	var ay, az, bK, aA, D, E, bL, aB, bM, aC, aD, aE, F, aF, G, aG int32
	var bN, aH, aI, aJ, aK, bO, aL, H, I, J, n, aM, bP, aN, aO, o int32
	var bQ, aP, aQ, aR, aS, K, L, N, O, P, bR, Q, p, bS, R, S int32
	var bT, aT, aU, bU, bV, aV, bW, bX, aW, bY, bZ, b0, b1, T, b2, b3 int32
	var aX, b4, b5, f, b6, q, i, U, b7, r, j, b8, s, b9, aY, ca int32
	var cb, cc, t, cd, ce, V, cf, cg, aZ, W, ch, ci, cj, ck, cl, X int32
	var a0, cm, u, e, a1, cn, co, a2, a3, Y, a4, cp, a5, v, Z, a6 int32
	var aa, ab, a7, a8, a9, ac, ba, bb, ad, bc, ae, af, ag, cq, bd, be int32
	var ah, cr, bf, bg, cs, bh, ct, ai, cu, bi, g, w, cv, k, cw, bj int32
	var h, bk, cx, cy, bl, bm, cz, aj, bn, bo, cA, cB, x, cC, bp, bq int32
	var cD, ak, cE, cF, cG, cH, br, bs, cI, cJ, bt, cK, cL, bu, cM, cN int32
	var cO, cP, al, cQ, cR, bv, cS int32
	var bw, cT int64
	_, _, _, _, _, _, _, _, _, _ = bA, bH, bS, b2, b4, cc, cj, cG, cQ, cS
	bx = m.G0
	c = bx - 32
	m.G0 = c
	am = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l1, am, 8460644)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bB == 0 {
		goto i
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b5 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto j
	}
	q = 0
k:
	i = f + q<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	U = i + q<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if f == 0 {
		s = i
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(b7) {
		s = i
		goto f
	}
	r = f + 4
	j = q<<2 + f + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(j) {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b8) < 2 {
		r = r + 4
		j = j + 8
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	s = j
f:
	b9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if s != U {
		goto n
	}
o:
	k = c + 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if cw != 1 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = cT + 256
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bl = 32 - cy
	bm = int32(1) << (uint(bl) % 32)
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cz != 0 {
		goto p
	}
	aj = 0
q:
	if uint32(bk+cx) < uint32(int32(uint32(aj*3)>>2)) {
		goto c
	}
	bn = 2
	if uint32(bk) < uint32(int32(uint32(aj)>>(uint(bn)%32))) {
		goto r
	}
	bo = bm
s:
	m.StepsLeft = b - 1
	cA = Fn2503(m, h, bo, 0)
	a = m.M
	b = m.StepsLeft
	if cA != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2583(m, h)
	a = m.M
	b = m.StepsLeft
c:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+21)))
	if cB != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bp = cC << 2
	if 12 <= uint32(bp) {
		goto t
	}
	ak = 4
u:
	cE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cE == 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if int32(uint32(ak)>>(uint(32-cF)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn2503(m, x, ak, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	cH = m.G1
	br = 40
	*(*int32)(unsafe.Add(a, uint32(cH+br))) = ap
	bs = 8530256
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+br)))
	m.StepsLeft = b - 1
	bt = Fn927(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	if cK < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cL = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bu = cL
x:
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cO == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	cP = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	al = 25925896
	m.StepsLeft = b - 1
	cQ = Fn985(m, bs, cP, 1, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, al)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	cR = Fn1018(m, bt)
	a = m.M
	b = m.StepsLeft
	bv = 25925896
	m.StepsLeft = b - 1
	cS = Fn985(m, bt, cR, 1, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = cN
	*(*int32)(unsafe.Add(a, _consts[10])) = cM
	if base.B2i32(bu == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
B:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	if uint32(z) <= uint32(l) {
		goto a
	}
	bC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+20)), base.Ui32(l), base.Ui32(z)))
	if bC != l {
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if an == 3 {
		goto C
	}
	d = z
D:
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if bE == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = A + 832
	if l == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	if l0 == bL {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+1748))
	if bM != l0 {
		goto H
	}
	aC = aB + 1748
I:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD&1 != 0 {
		goto J
	}
	aE = aD & -2
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = -2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(F&aF)+4)) = G | F&aG
	*(*int32)(unsafe.Add(a, uint32(G&aF)+8)) = F | G&aG
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bN == 2 {
		goto L
	}
	aH = 3544
M:
	aI = aq + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = -2
	H = bO & aL
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I&aL)+8)) = I&1 | l0
b:
	if an != 3 {
		goto a
	}
	J = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = n & 128
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = n & 15
	if aN == J {
		L = J
		N = J
		goto d
	}
	aO = m.G1
	o = aO + 52
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ != aP&1073741823 {
		R = 63
		goto e
	}
	if n&3 != 1 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ - 1
	S = 0
O:
	if S == 0 {
		goto a
	}
	bT = m.G1
	aT = 40
	*(*int32)(unsafe.Add(a, uint32(bT+aT))) = S
	aU = 8530192
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aT)))
	m.StepsLeft = b - 1
	aV = Fn927(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	if bW < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aW = bX
Q:
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if b0 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	b1 = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	b2 = Fn985(m, aU, b1, 1, T)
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
R:
	m.StepsLeft = b - 1
	b3 = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = 25925896
	m.StepsLeft = b - 1
	b4 = Fn985(m, aV, b3, 1, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bZ
	*(*int32)(unsafe.Add(a, _consts[10])) = bY
	if base.B2i32(aW == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = bD + 5304
	m.StepsLeft = b - 1
	ap = Fn1044(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto v
	}
	d = ao
	goto D
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+1744))
	if bI == l0 {
		goto U
	}
V:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = -2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(B&au)+4)) = C | B&av
	*(*int32)(unsafe.Add(a, uint32(C&au)+8)) = B | C&av
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bJ == 2 {
		goto W
	}
	aw = 3544
X:
	ax = aq + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == 0 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = -2
	D = bK & aA
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E&aA)+8)) = E&1 | l0
	goto b
U:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as&1 != 0 {
		goto Z
	}
	at = as & -2
aa:
	*(*int32)(unsafe.Add(a, uint32(ar)+1744)) = at
	goto V
Z:
	at = 0
	goto aa
W:
	aw = 3540
	goto X
Y:
	az = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ax))) = l0
	goto b
G:
	aC = A + 4376
	goto I
J:
	aE = 0
	goto K
L:
	aH = 3540
	goto M
N:
	aK = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aI))) = l0
	goto b
e:
	S = R
	goto O
d:
	O = d + 4
ab:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P), base.Ui32(L)))
	if P != bR {
		goto ab
	}
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(aM == Q) == Q {
		goto ac
	}
ad:
	p = 0
	if base.B2i32(bP == p)&base.B2i32(p <= P) != 0 {
		R = p
		goto e
	}
	bS = base.AtomicNotify(m, O, int32(0), int32(1))
	R = p
	goto e
g:
	if aM != 0 {
		goto ae
	}
af:
	aR = aP << 1 & (n << 29) >> 31 & 2147483647
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	if K == aO+124 {
		L = aR
		N = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aS
	L = aR
	N = o
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = d + 16
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto ad
P:
	aW = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
j:
	q = int32(1) << (uint(32-b6) % 32)
	goto k
n:
	aY = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, l1, aY+4, 8500832)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cd != 3 {
		ai = t
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ce
	V = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cf == V {
		goto ah
	}
	aZ = V
	W = V
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto aj
	}
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck == cl {
		ai = t
		goto h
	}
	X = c + 4
	a0 = c + 28
	cm = m.G0
	u = cm - 16
	m.G0 = u
	e = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(X)))
	a1 = base.I32_wrap_i64(bw)
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int64)(unsafe.Add(a, uint32(a1))) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bw
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	Fn2547(m, e, u+8)
	a = m.M
	b = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a3 = 32 - a2
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = -2
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	a5 = cp * -480352335
	if uint32(a5) <= 1 {
		goto al
	}
	v = a5 & a4
am:
	Z = int32(uint32(v) >> (uint(a2) % 32))
	a6 = 2
	aa = Y + Z<<(uint(a6)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ab) < uint32(a6) {
		goto an
	}
	a8 = -1
	a9 = Z
	ac = 1
	ba = aa
	bb = ab
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb | ad
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = (a9 + ac) & int32(int64(a8<<(uint(a3)%32))^int64(a8))
	af = bc + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(ag) {
		a9 = ae
		ac = ac + ad
		ba = af
		bb = ag
		goto ao
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bd = af
	be = ag
	ah = bc + int32(1)<<(uint(32-cq)%32)<<2 + ae<<3
ap:
	if be == 1 {
		goto aq
	}
	bg = v
ar:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	cs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cs + bh
	*(*uint8)(unsafe.Add(a, uint32(X)+20)) = uint8(bh)
	m.G0 = u + 16
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = ct
h:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ai + 8
	w = cu + 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= uint32(g) {
		goto at
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(cv) < 2 {
		g = g + 8
		w = w + 4
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if bi != g {
		aY = g
		goto ag
	}
	goto o
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	aZ = cg
	W = l1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(W)+104)) = aZ
	goto ak
al:
	v = a4
	goto am
an:
	if Y != 0 {
		goto au
	}
	a7 = 0
av:
	bd = aa
	be = ab
	ah = Y + a7<<2 + Z<<3
	goto ap
au:
	a7 = int32(1) << (uint(a3) % 32)
	goto av
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr - bf
	bg = v | bf
	goto ar
p:
	aj = bm
	goto q
r:
	bo = bn << (uint(bl) % 32)
	goto s
t:
	bq = 1
	cD = base.I32_div_u_s(bp|2, int32(3))
	ak = bq << (uint(0-base.I32_clz(cD-bq)) % 32)
	goto u
w:
	bu = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn2555(m *base.Module, l0 int32, l1 int32) {
	var y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, c, am, by, bz, bA, bB, z, l, bC, an, bD, ao, ap, d, bE int32
	var bF, bG, bH, A, aq, ar, bI, as, at, B, au, C, av, bJ, aw, ax int32
	var ay, az, bK, aA, D, E, bL, aB, bM, aC, aD, aE, F, aF, G, aG int32
	var bN, aH, aI, aJ, aK, bO, aL, H, I, J, n, aM, bP, aN, aO, o int32
	var bQ, aP, aQ, aR, aS, K, L, N, O, P, bR, Q, p, bS, R, S int32
	var bT, aT, aU, bU, bV, aV, bW, bX, aW, bY, bZ, b0, b1, T, b2, b3 int32
	var aX, b4, b5, f, b6, q, i, U, b7, r, j, b8, s, b9, aY, ca int32
	var cb, cc, t, cd, ce, V, cf, cg, aZ, W, ch, ci, cj, ck, cl, X int32
	var a0, cm, u, e, a1, cn, co, a2, a3, Y, a4, cp, a5, v, Z, a6 int32
	var aa, ab, a7, a8, a9, ac, ba, bb, ad, bc, ae, af, ag, cq, bd, be int32
	var ah, cr, bf, bg, cs, bh, ct, ai, cu, bi, g, w, cv, k, cw, bj int32
	var h, bk, cx, cy, bl, bm, cz, aj, bn, bo, cA, cB, x, cC, bp, bq int32
	var cD, ak, cE, cF, cG, cH, br, bs, cI, cJ, bt, cK, cL, bu, cM, cN int32
	var cO, cP, al, cQ, cR, bv, cS int32
	var bw, cT int64
	_, _, _, _, _, _, _, _, _, _ = bA, bH, bS, b2, b4, cc, cj, cG, cQ, cS
	bx = m.G0
	c = bx - 32
	m.G0 = c
	am = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l1, am, 8460644)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bB == 0 {
		goto i
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b5 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto j
	}
	q = 0
k:
	i = f + q<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	U = i + q<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if f == 0 {
		s = i
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(b7) {
		s = i
		goto f
	}
	r = f + 4
	j = q<<2 + f + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(j) {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b8) < 2 {
		r = r + 4
		j = j + 8
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	s = j
f:
	b9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if s != U {
		goto n
	}
o:
	k = c + 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if cw != 1 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = cT + 256
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bl = 32 - cy
	bm = int32(1) << (uint(bl) % 32)
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cz != 0 {
		goto p
	}
	aj = 0
q:
	if uint32(bk+cx) < uint32(int32(uint32(aj*3)>>2)) {
		goto c
	}
	bn = 2
	if uint32(bk) < uint32(int32(uint32(aj)>>(uint(bn)%32))) {
		goto r
	}
	bo = bm
s:
	m.StepsLeft = b - 1
	cA = Fn2567(m, h, bo)
	a = m.M
	b = m.StepsLeft
	if cA != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2534(m, h)
	a = m.M
	b = m.StepsLeft
c:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+21)))
	if cB != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bp = cC << 2
	if 12 <= uint32(bp) {
		goto t
	}
	ak = 4
u:
	cE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cE == 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if int32(uint32(ak)>>(uint(32-cF)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn2567(m, x, ak)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	cH = m.G1
	br = 40
	*(*int32)(unsafe.Add(a, uint32(cH+br))) = ap
	bs = 8530256
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+br)))
	m.StepsLeft = b - 1
	bt = Fn927(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	if cK < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cL = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bu = cL
x:
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cO == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	cP = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	al = 25925896
	m.StepsLeft = b - 1
	cQ = Fn985(m, bs, cP, 1, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, al)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	cR = Fn1018(m, bt)
	a = m.M
	b = m.StepsLeft
	bv = 25925896
	m.StepsLeft = b - 1
	cS = Fn985(m, bt, cR, 1, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = cN
	*(*int32)(unsafe.Add(a, _consts[10])) = cM
	if base.B2i32(bu == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
B:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	if uint32(z) <= uint32(l) {
		goto a
	}
	bC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+20)), base.Ui32(l), base.Ui32(z)))
	if bC != l {
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if an == 3 {
		goto C
	}
	d = z
D:
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if bE == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = A + 832
	if l == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	if l0 == bL {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+1748))
	if bM != l0 {
		goto H
	}
	aC = aB + 1748
I:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD&1 != 0 {
		goto J
	}
	aE = aD & -2
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = -2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(F&aF)+4)) = G | F&aG
	*(*int32)(unsafe.Add(a, uint32(G&aF)+8)) = F | G&aG
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bN == 2 {
		goto L
	}
	aH = 3544
M:
	aI = aq + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = -2
	H = bO & aL
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I&aL)+8)) = I&1 | l0
b:
	if an != 3 {
		goto a
	}
	J = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = n & 128
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = n & 15
	if aN == J {
		L = J
		N = J
		goto d
	}
	aO = m.G1
	o = aO + 52
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ != aP&1073741823 {
		R = 63
		goto e
	}
	if n&3 != 1 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ - 1
	S = 0
O:
	if S == 0 {
		goto a
	}
	bT = m.G1
	aT = 40
	*(*int32)(unsafe.Add(a, uint32(bT+aT))) = S
	aU = 8530192
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aT)))
	m.StepsLeft = b - 1
	aV = Fn927(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	if bW < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aW = bX
Q:
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if b0 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	b1 = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	b2 = Fn985(m, aU, b1, 1, T)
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
R:
	m.StepsLeft = b - 1
	b3 = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = 25925896
	m.StepsLeft = b - 1
	b4 = Fn985(m, aV, b3, 1, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bZ
	*(*int32)(unsafe.Add(a, _consts[10])) = bY
	if base.B2i32(aW == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = bD + 5304
	m.StepsLeft = b - 1
	ap = Fn1044(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto v
	}
	d = ao
	goto D
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+1744))
	if bI == l0 {
		goto U
	}
V:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = -2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(B&au)+4)) = C | B&av
	*(*int32)(unsafe.Add(a, uint32(C&au)+8)) = B | C&av
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bJ == 2 {
		goto W
	}
	aw = 3544
X:
	ax = aq + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == 0 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = -2
	D = bK & aA
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E&aA)+8)) = E&1 | l0
	goto b
U:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as&1 != 0 {
		goto Z
	}
	at = as & -2
aa:
	*(*int32)(unsafe.Add(a, uint32(ar)+1744)) = at
	goto V
Z:
	at = 0
	goto aa
W:
	aw = 3540
	goto X
Y:
	az = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ax))) = l0
	goto b
G:
	aC = A + 4376
	goto I
J:
	aE = 0
	goto K
L:
	aH = 3540
	goto M
N:
	aK = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aI))) = l0
	goto b
e:
	S = R
	goto O
d:
	O = d + 4
ab:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P), base.Ui32(L)))
	if P != bR {
		goto ab
	}
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(aM == Q) == Q {
		goto ac
	}
ad:
	p = 0
	if base.B2i32(bP == p)&base.B2i32(p <= P) != 0 {
		R = p
		goto e
	}
	bS = base.AtomicNotify(m, O, int32(0), int32(1))
	R = p
	goto e
g:
	if aM != 0 {
		goto ae
	}
af:
	aR = aP << 1 & (n << 29) >> 31 & 2147483647
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	if K == aO+124 {
		L = aR
		N = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aS
	L = aR
	N = o
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = d + 16
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto ad
P:
	aW = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
j:
	q = int32(1) << (uint(32-b6) % 32)
	goto k
n:
	aY = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, l1, aY+4, 8500832)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cd != 3 {
		ai = t
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ce
	V = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cf == V {
		goto ah
	}
	aZ = V
	W = V
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto aj
	}
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck == cl {
		ai = t
		goto h
	}
	X = c + 4
	a0 = c + 28
	cm = m.G0
	u = cm - 16
	m.G0 = u
	e = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(X)))
	a1 = base.I32_wrap_i64(bw)
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int64)(unsafe.Add(a, uint32(a1))) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bw
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	Fn2560(m, e, u+8)
	a = m.M
	b = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a3 = 32 - a2
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = -2
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	a5 = cp * -480352335
	if uint32(a5) <= 1 {
		goto al
	}
	v = a5 & a4
am:
	Z = int32(uint32(v) >> (uint(a2) % 32))
	a6 = 2
	aa = Y + Z<<(uint(a6)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ab) < uint32(a6) {
		goto an
	}
	a8 = -1
	a9 = Z
	ac = 1
	ba = aa
	bb = ab
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb | ad
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = (a9 + ac) & int32(int64(a8<<(uint(a3)%32))^int64(a8))
	af = bc + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(ag) {
		a9 = ae
		ac = ac + ad
		ba = af
		bb = ag
		goto ao
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bd = af
	be = ag
	ah = bc + int32(1)<<(uint(32-cq)%32)<<2 + ae<<3
ap:
	if be == 1 {
		goto aq
	}
	bg = v
ar:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	cs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cs + bh
	*(*uint8)(unsafe.Add(a, uint32(X)+20)) = uint8(bh)
	m.G0 = u + 16
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = ct
h:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ai + 8
	w = cu + 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= uint32(g) {
		goto at
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(cv) < 2 {
		g = g + 8
		w = w + 4
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if bi != g {
		aY = g
		goto ag
	}
	goto o
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	aZ = cg
	W = l1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(W)+104)) = aZ
	goto ak
al:
	v = a4
	goto am
an:
	if Y != 0 {
		goto au
	}
	a7 = 0
av:
	bd = aa
	be = ab
	ah = Y + a7<<2 + Z<<3
	goto ap
au:
	a7 = int32(1) << (uint(a3) % 32)
	goto av
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr - bf
	bg = v | bf
	goto ar
p:
	aj = bm
	goto q
r:
	bo = bn << (uint(bl) % 32)
	goto s
t:
	bq = 1
	cD = base.I32_div_u_s(bp|2, int32(3))
	ak = bq << (uint(0-base.I32_clz(cD-bq)) % 32)
	goto u
w:
	bu = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn2569(m *base.Module, l0 int32, l1 int32) {
	var y uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, c, am, by, bz, bA, bB, z, l, bC, an, bD, ao, ap, d, bE int32
	var bF, bG, bH, A, aq, ar, bI, as, at, B, au, C, av, bJ, aw, ax int32
	var ay, az, bK, aA, D, E, bL, aB, bM, aC, aD, aE, F, aF, G, aG int32
	var bN, aH, aI, aJ, aK, bO, aL, H, I, J, n, aM, bP, aN, aO, o int32
	var bQ, aP, aQ, aR, aS, K, L, N, O, P, bR, Q, p, bS, R, S int32
	var bT, aT, aU, bU, bV, aV, bW, bX, aW, bY, bZ, b0, b1, T, b2, b3 int32
	var aX, b4, b5, f, b6, q, i, U, b7, r, j, b8, s, b9, aY, ca int32
	var cb, cc, t, cd, ce, V, cf, cg, aZ, W, ch, ci, cj, ck, cl, X int32
	var a0, cm, u, e, a1, cn, co, a2, a3, Y, a4, cp, a5, v, Z, a6 int32
	var aa, ab, a7, a8, a9, ac, ba, bb, ad, bc, ae, af, ag, cq, bd, be int32
	var ah, cr, bf, bg, cs, bh, ct, ai, cu, bi, g, w, cv, k, cw, bj int32
	var h, bk, cx, cy, bl, bm, cz, aj, bn, bo, cA, cB, x, cC, bp, bq int32
	var cD, ak, cE, cF, cG, cH, br, bs, cI, cJ, bt, cK, cL, bu, cM, cN int32
	var cO, cP, al, cQ, cR, bv, cS int32
	var bw, cT int64
	_, _, _, _, _, _, _, _, _, _ = bA, bH, bS, b2, b4, cc, cj, cG, cQ, cS
	bx = m.G0
	c = bx - 32
	m.G0 = c
	am = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l1, am, 8460644)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bB == 0 {
		goto i
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b5 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto j
	}
	q = 0
k:
	i = f + q<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	U = i + q<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if f == 0 {
		s = i
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(b7) {
		s = i
		goto f
	}
	r = f + 4
	j = q<<2 + f + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(j) {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b8) < 2 {
		r = r + 4
		j = j + 8
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	s = j
f:
	b9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if s != U {
		goto n
	}
o:
	k = c + 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if cw != 1 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = cT + 256
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bl = 32 - cy
	bm = int32(1) << (uint(bl) % 32)
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cz != 0 {
		goto p
	}
	aj = 0
q:
	if uint32(bk+cx) < uint32(int32(uint32(aj*3)>>2)) {
		goto c
	}
	bn = 2
	if uint32(bk) < uint32(int32(uint32(aj)>>(uint(bn)%32))) {
		goto r
	}
	bo = bm
s:
	m.StepsLeft = b - 1
	cA = Fn2497(m, h, bo, 0)
	a = m.M
	b = m.StepsLeft
	if cA != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2534(m, h)
	a = m.M
	b = m.StepsLeft
c:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+21)))
	if cB != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bp = cC << 2
	if 12 <= uint32(bp) {
		goto t
	}
	ak = 4
u:
	cE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cE == 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if int32(uint32(ak)>>(uint(32-cF)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn2497(m, x, ak, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	cH = m.G1
	br = 40
	*(*int32)(unsafe.Add(a, uint32(cH+br))) = ap
	bs = 8530256
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+br)))
	m.StepsLeft = b - 1
	bt = Fn927(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	if cK < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cL = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bu = cL
x:
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cO == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	cP = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	al = 25925896
	m.StepsLeft = b - 1
	cQ = Fn985(m, bs, cP, 1, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, al)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	cR = Fn1018(m, bt)
	a = m.M
	b = m.StepsLeft
	bv = 25925896
	m.StepsLeft = b - 1
	cS = Fn985(m, bt, cR, 1, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = cN
	*(*int32)(unsafe.Add(a, _consts[10])) = cM
	if base.B2i32(bu == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
B:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	if uint32(z) <= uint32(l) {
		goto a
	}
	bC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+20)), base.Ui32(l), base.Ui32(z)))
	if bC != l {
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if an == 3 {
		goto C
	}
	d = z
D:
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if bE == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = A + 832
	if l == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	if l0 == bL {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+1748))
	if bM != l0 {
		goto H
	}
	aC = aB + 1748
I:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD&1 != 0 {
		goto J
	}
	aE = aD & -2
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = -2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(F&aF)+4)) = G | F&aG
	*(*int32)(unsafe.Add(a, uint32(G&aF)+8)) = F | G&aG
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bN == 2 {
		goto L
	}
	aH = 3544
M:
	aI = aq + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = -2
	H = bO & aL
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I&aL)+8)) = I&1 | l0
b:
	if an != 3 {
		goto a
	}
	J = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = n & 128
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = n & 15
	if aN == J {
		L = J
		N = J
		goto d
	}
	aO = m.G1
	o = aO + 52
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ != aP&1073741823 {
		R = 63
		goto e
	}
	if n&3 != 1 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ - 1
	S = 0
O:
	if S == 0 {
		goto a
	}
	bT = m.G1
	aT = 40
	*(*int32)(unsafe.Add(a, uint32(bT+aT))) = S
	aU = 8530192
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aT)))
	m.StepsLeft = b - 1
	aV = Fn927(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	if bW < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aW = bX
Q:
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if b0 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	b1 = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	b2 = Fn985(m, aU, b1, 1, T)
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
R:
	m.StepsLeft = b - 1
	b3 = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = 25925896
	m.StepsLeft = b - 1
	b4 = Fn985(m, aV, b3, 1, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bZ
	*(*int32)(unsafe.Add(a, _consts[10])) = bY
	if base.B2i32(aW == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = bD + 5304
	m.StepsLeft = b - 1
	ap = Fn1044(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto v
	}
	d = ao
	goto D
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+1744))
	if bI == l0 {
		goto U
	}
V:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = -2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(B&au)+4)) = C | B&av
	*(*int32)(unsafe.Add(a, uint32(C&au)+8)) = B | C&av
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bJ == 2 {
		goto W
	}
	aw = 3544
X:
	ax = aq + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == 0 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = -2
	D = bK & aA
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E&aA)+8)) = E&1 | l0
	goto b
U:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as&1 != 0 {
		goto Z
	}
	at = as & -2
aa:
	*(*int32)(unsafe.Add(a, uint32(ar)+1744)) = at
	goto V
Z:
	at = 0
	goto aa
W:
	aw = 3540
	goto X
Y:
	az = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ax))) = l0
	goto b
G:
	aC = A + 4376
	goto I
J:
	aE = 0
	goto K
L:
	aH = 3540
	goto M
N:
	aK = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aI))) = l0
	goto b
e:
	S = R
	goto O
d:
	O = d + 4
ab:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P), base.Ui32(L)))
	if P != bR {
		goto ab
	}
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(aM == Q) == Q {
		goto ac
	}
ad:
	p = 0
	if base.B2i32(bP == p)&base.B2i32(p <= P) != 0 {
		R = p
		goto e
	}
	bS = base.AtomicNotify(m, O, int32(0), int32(1))
	R = p
	goto e
g:
	if aM != 0 {
		goto ae
	}
af:
	aR = aP << 1 & (n << 29) >> 31 & 2147483647
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	if K == aO+124 {
		L = aR
		N = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aS
	L = aR
	N = o
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = d + 16
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto ad
P:
	aW = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
j:
	q = int32(1) << (uint(32-b6) % 32)
	goto k
n:
	aY = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, l1, aY+4, 8500832)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cd != 3 {
		ai = t
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ce
	V = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cf == V {
		goto ah
	}
	aZ = V
	W = V
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto aj
	}
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck == cl {
		ai = t
		goto h
	}
	X = c + 4
	a0 = c + 28
	cm = m.G0
	u = cm - 16
	m.G0 = u
	e = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(X)))
	a1 = base.I32_wrap_i64(bw)
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int64)(unsafe.Add(a, uint32(a1))) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bw
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	Fn2560(m, e, u+8)
	a = m.M
	b = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a3 = 32 - a2
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = -2
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	a5 = cp * -480352335
	if uint32(a5) <= 1 {
		goto al
	}
	v = a5 & a4
am:
	Z = int32(uint32(v) >> (uint(a2) % 32))
	a6 = 2
	aa = Y + Z<<(uint(a6)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ab) < uint32(a6) {
		goto an
	}
	a8 = -1
	a9 = Z
	ac = 1
	ba = aa
	bb = ab
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb | ad
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = (a9 + ac) & int32(int64(a8<<(uint(a3)%32))^int64(a8))
	af = bc + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(ag) {
		a9 = ae
		ac = ac + ad
		ba = af
		bb = ag
		goto ao
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bd = af
	be = ag
	ah = bc + int32(1)<<(uint(32-cq)%32)<<2 + ae<<3
ap:
	if be == 1 {
		goto aq
	}
	bg = v
ar:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	cs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cs + bh
	*(*uint8)(unsafe.Add(a, uint32(X)+20)) = uint8(bh)
	m.G0 = u + 16
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = ct
h:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ai + 8
	w = cu + 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= uint32(g) {
		goto at
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(cv) < 2 {
		g = g + 8
		w = w + 4
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if bi != g {
		aY = g
		goto ag
	}
	goto o
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	aZ = cg
	W = l1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(W)+104)) = aZ
	goto ak
al:
	v = a4
	goto am
an:
	if Y != 0 {
		goto au
	}
	a7 = 0
av:
	bd = aa
	be = ab
	ah = Y + a7<<2 + Z<<3
	goto ap
au:
	a7 = int32(1) << (uint(a3) % 32)
	goto av
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr - bf
	bg = v | bf
	goto ar
p:
	aj = bm
	goto q
r:
	bo = bn << (uint(bl) % 32)
	goto s
t:
	bq = 1
	cD = base.I32_div_u_s(bp|2, int32(3))
	ak = bq << (uint(0-base.I32_clz(cD-bq)) % 32)
	goto u
w:
	bu = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, c, e, g, v, w, ag, x, y, ah, z, ai, aj, A, ak int32
	var i, al, am, j, o, p, q, an, ao, r, ap, aq, d, ar, as, at int32
	var B, au, k, C, D, E, av, aw, F, G, ax, H, ay, I, s, J int32
	var K, L, N, O, az, P, Q, t, aA, R, S, aB, u, aC, T, U int32
	var aD, aE, V, aF, aG, W, aH, X, l, n, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, Y, Z, aT, aa, ab, aU, ac, aV, aW, ad, aX int32
	var f int32
	var ae, aY, aZ int64
	h = 0
	af = m.G0
	c = af - 48
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn2650(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if e == h {
		f = h
		goto a
	}
	g = l0 + 948
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto i
	}
	y = c + 16
	m.StepsLeft = b - 1
	ah = Fn3324(m, g, y, 1)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		f = h
		goto a
	}
	z = y
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai != 3 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(al) <= 31 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = (0-o)&7 + o
	q = p + 32
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(an) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	if p != 0 {
		d = p
		goto e
	}
d:
	m.StepsLeft = b - 1
	ao = Fn2611(m, i, 32)
	a = m.M
	b = m.StepsLeft
	r = ao
m:
	if r != 0 {
		d = r
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(aq)
	f = h
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
i:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - w
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = (ag + w) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = x
	z = l0 + x<<5 + 624
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj + A
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ak - A) & 3
	f = e
	goto a
e:
	ar = 1003
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = as & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(at)
	ae = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ae
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(B) < uint32(base.I32_wrap_i64(ae)) {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	k = l0 + 624
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == 0 {
		goto q
	}
	X = 1
r:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	n = Fn2650(m, l0, l1, l2, X, c+16, l)
	a = m.M
	b = m.StepsLeft
	if n == l {
		goto b
	}
	if l4 == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aM != 1 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if aN == 1 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
f:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aO != 1 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aP == 1 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aR))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n + 12
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Y != 0 {
		goto t
	}
	ab = c + 47
	m.StepsLeft = b - 1
	aU = Fn3324(m, g, ab, 1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto b
	}
	ac = ab
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aV == 3 {
		goto p
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aW + ad
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aX - ad) & 3
	f = d
	goto a
l:
	m.StepsLeft = b - 1
	am = Fn2612(m, i, 32)
	a = m.M
	b = m.StepsLeft
	r = am
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	goto o
b:
	f = 0
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if C != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	av = Fn3324(m, g, c+47, 1)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	F = 1
	G = aw + F
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = G
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	H = (ax - F) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = H
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	I = ay
	s = G
	J = H
x:
	if I&255 != 16 {
		goto y
	}
	if s != 0 {
		goto z
	}
	O = c + 16
	m.StepsLeft = b - 1
	az = Fn3324(m, g, O, 1)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if az == 0 {
		u = P
		goto h
	}
	Q = O
	t = P
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aA == 16 {
		u = t
		goto h
	}
	R = 1
	S = t + R
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aB - R) & 3
	u = S
h:
	if u != 0 {
		goto B
	}
	U = 0
	m.StepsLeft = b - 1
	aD = Fn3324(m, g, c+47, U)
	a = m.M
	b = m.StepsLeft
	if aD == U {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aE + V
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aF - V) & 3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	W = aG
C:
	if W&255 == 109 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(c))) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
g:
	f = 0
	goto a
y:
	X = 0
	goto r
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k+(D+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(E)
	I = E
	s = C
	J = D
	goto x
z:
	K = 1
	L = s - K
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L
	N = (J + K) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	Q = k + N<<5
	t = L
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+(aC+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	W = T
	goto C
s:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aI != 1 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn2623(m, aJ, aK, aL, 0)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Y - Z
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = (aT + Z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aa
	ac = k + aa<<5
	goto u
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, c, e, g, v, w, ag, x, y, ah, z, ai, aj, A, ak int32
	var i, al, am, j, o, p, q, an, ao, r, ap, aq, d, ar, as, at int32
	var B, au, k, C, D, E, av, aw, F, G, ax, H, ay, I, s, J int32
	var K, L, N, O, az, P, Q, t, aA, R, S, aB, u, aC, T, U int32
	var aD, aE, V, aF, aG, W, aH, X, l, n, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, Y, Z, aT, aa, ab, aU, ac, aV, aW, ad, aX int32
	var f int32
	var ae, aY, aZ int64
	h = 0
	af = m.G0
	c = af - 48
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn2839(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if e == h {
		f = h
		goto a
	}
	g = l0 + 948
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto i
	}
	y = c + 16
	m.StepsLeft = b - 1
	ah = Fn3351(m, g, y, 1)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		f = h
		goto a
	}
	z = y
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai != 3 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(al) <= 31 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = (0-o)&7 + o
	q = p + 32
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(an) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	if p != 0 {
		d = p
		goto e
	}
d:
	m.StepsLeft = b - 1
	ao = Fn2611(m, i, 32)
	a = m.M
	b = m.StepsLeft
	r = ao
m:
	if r != 0 {
		d = r
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(aq)
	f = h
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
i:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - w
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = (ag + w) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = x
	z = l0 + x<<5 + 624
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj + A
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ak - A) & 3
	f = e
	goto a
e:
	ar = 1003
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = as & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(at)
	ae = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ae
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(B) < uint32(base.I32_wrap_i64(ae)) {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	k = l0 + 624
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == 0 {
		goto q
	}
	X = 1
r:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	n = Fn2839(m, l0, l1, l2, X, c+16, l)
	a = m.M
	b = m.StepsLeft
	if n == l {
		goto b
	}
	if l4 == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aM != 1 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if aN == 1 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
f:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aO != 1 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aP == 1 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aR))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n + 12
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Y != 0 {
		goto t
	}
	ab = c + 47
	m.StepsLeft = b - 1
	aU = Fn3351(m, g, ab, 1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto b
	}
	ac = ab
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aV == 3 {
		goto p
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aW + ad
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aX - ad) & 3
	f = d
	goto a
l:
	m.StepsLeft = b - 1
	am = Fn2612(m, i, 32)
	a = m.M
	b = m.StepsLeft
	r = am
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	goto o
b:
	f = 0
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if C != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	av = Fn3351(m, g, c+47, 1)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	F = 1
	G = aw + F
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = G
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	H = (ax - F) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = H
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	I = ay
	s = G
	J = H
x:
	if I&255 != 16 {
		goto y
	}
	if s != 0 {
		goto z
	}
	O = c + 16
	m.StepsLeft = b - 1
	az = Fn3351(m, g, O, 1)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if az == 0 {
		u = P
		goto h
	}
	Q = O
	t = P
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aA == 16 {
		u = t
		goto h
	}
	R = 1
	S = t + R
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aB - R) & 3
	u = S
h:
	if u != 0 {
		goto B
	}
	U = 0
	m.StepsLeft = b - 1
	aD = Fn3351(m, g, c+47, U)
	a = m.M
	b = m.StepsLeft
	if aD == U {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aE + V
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aF - V) & 3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	W = aG
C:
	if W&255 == 109 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(c))) = 8475303
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
g:
	f = 0
	goto a
y:
	X = 0
	goto r
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k+(D+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(E)
	I = E
	s = C
	J = D
	goto x
z:
	K = 1
	L = s - K
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L
	N = (J + K) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	Q = k + N<<5
	t = L
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+(aC+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	W = T
	goto C
s:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aI != 1 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn2623(m, aJ, aK, aL, 0)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Y - Z
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = (aT + Z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aa
	ac = k + aa<<5
	goto u
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aa, cm, b, ab, aQ, cn, co, ac, cp, cq, cr, aR, cs, aS, ct int32
	var aT, cu, cv, ad, cw, aU, cx, f, cy, cz, p, cA, e, cB, cC, cD int32
	var aV, cE, ae, l, aW, cF, cG, cH, af, aX, aY, ag, aZ, a0, a1, a2 int32
	var a3, cI, a4, cJ, h, u, a5, cK, cL, cM, cN, cO, a6, cP, cQ, a7 int32
	var cR, v, ah, a8, cS, cT, ai, cU, cV, cW, a9, cX, cY, cZ, aj, c0 int32
	var c1, q, ak, ba, c2, c3, c4, c5, c6, bb, c7, c8, c9, al, da, am int32
	var db, an, dc, dd, bc, w, de, df, dg, dh, di, dj, bd, be, dk, dl int32
	var r, dm, bf, dn, do, dp, dq, dr, ds, x, ao, bg, dt, du, dv, dw int32
	var dx, bh, dy, dz, bi, dA, g, dB, s, ap, y, bj, dC, dD, dE, dF int32
	var dG, bk, aq, dH, dI, dJ, ar, bl, dK, as, z, dL, dM, at, dN, au int32
	var dO, A, bm, dP, dQ, dR, dS, dT, bn, dU, dV, dW, dX, bo, dY, dZ int32
	var bp, d0, d1, av, d2, aw, d3, B, bq, d4, d5, d6, d7, d8, br, d9 int32
	var ea, eb, ec, bs, ed, ee, bt, ef, eg, ax, eh, ay, ei, ej, C, bu int32
	var ek, el, em, en, eo, bv, ep, eq, er, es, bw, et, eu, bx, ev, ew int32
	var az, ex, aA, ey, D, by, ez, eA, eB, eC, eD, bz, eE, eF, eG, eH int32
	var bA, eI, eJ, bB, eK, eL, aB, eM, aC, eN, eO, aD, bC, eP, eQ, eR int32
	var eS, eT, bD, eU, bE, eV, bF, eW, aE, bG, eX, t, eY, eZ, bH, E int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aF, F, e8, G, bI, bJ, e9, H int32
	var bK, bL, aG, I, bM, bN, fa, bO, fb, bP, fc, fd, J, fe, ff, fg int32
	var fh, K, fi, L, bQ, fj, fk, fl, fm, fn, bR, fo, fp, fq, fr, bS int32
	var fs, ft, bT, fu, fv, aH, fw, aI, fx, i, fy, fz, bU, N, fA, fB int32
	var fC, fD, fE, fF, O, bV, fG, P, bW, bX, fH, Q, bY, bZ, aJ, R int32
	var b0, b1, S, b2, aK, T, b3, b4, fI, U, b5, b6, aL, V, b7, b8 int32
	var W, fJ, b9, ca, fK, fL, X, cb, fM, fN, fO, fP, fQ, cc, fR, fS int32
	var fT, fU, cd, fV, fW, ce, fX, fY, aM, fZ, aN, f0, f1, f2, Y, cf int32
	var f3, f4, f5, f6, f7, cg, f8, f9, ga, gb, ch, gc, gd, ci, ge, gf int32
	var aO, gg, aP, d, gh, cj, Z, gi, gj, gk, gl, gm, j, gn, n, ck int32
	var cl, gp, gq, k int32
	_, _, _, _, _, _, _ = dU, d9, ep, eE, fo, fR, f8
	o = l3
	aa = 0
	cm = m.G0
	b = cm - 80
	m.G0 = b
	if l2 == aa {
		goto y
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aU)
	if o == 2 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = ah + 1
	if a8 < 0 {
		goto B
	}
	ai = l0 + 12
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah == cU {
		goto C
	}
	a9 = a8
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a9
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cY = 228
	*(*uint8)(unsafe.Add(a, uint32(cX+ah))) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aj = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aj
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(c0) < uint32(aj) {
		goto E
	}
F:
	m.StepsLeft = c - 1
	c1 = Fn3011(m, l0, 76, 536871308)
	a = m.M
	c = m.StepsLeft
	if c1 == 0 {
		goto G
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = ak + 1
	if ba < q {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak == c4 {
		goto I
	}
	bb = ba
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c8 = 52
	*(*uint8)(unsafe.Add(a, uint32(c7+ak))) = uint8(c8)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	al = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = al
	da = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(da) < uint32(al) {
		goto K
	}
L:
	am = 0
	db = m.G0
	an = db - 16
	m.G0 = an
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dc != 0 {
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if dd == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bc != 0 {
		goto M
	}
N:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	di = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(dj)
j:
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	dk = Fn2990(m, be, 155, b+4)
	a = m.M
	c = m.StepsLeft
	if dk == 0 {
		x = bd
		goto f
	}
	m.StepsLeft = c - 1
	dl = Fn2991(m, be, an+12)
	a = m.M
	c = m.StepsLeft
	if dl == 0 {
		x = bd
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	bf = 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dn != 0 {
		x = bf
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if do != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 424
	dp = *(*int32)(unsafe.Add(a, uint32(r)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(r)+424)) = b + 20
	dq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+80))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dr
	x = bf
f:
	m.G0 = an + 16
	if x == 0 {
		d = am
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = ao + 1
	if bg < 0 {
		goto P
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao == dv {
		goto Q
	}
	bh = bg
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bh
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = 231
	*(*uint8)(unsafe.Add(a, uint32(dy+ao))) = uint8(dz)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dA) < uint32(bi) {
		goto S
	}
T:
	g = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if dB == 1 {
		goto U
	}
	s = 117
V:
	ap = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = y + 3
	if bj < ap {
		goto W
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dE-y) <= 2 {
		goto X
	}
	bk = bj
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bk
	aq = s << 3
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[16]))))
	if dH&1 != 0 {
		goto Z
	}
aa:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = dJ + y
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(s)
	bl = int32(*(*int8)(unsafe.Add(a, uint32(aq)+uint32(_consts[17]))))
	if 0 <= bl {
		z = bl
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(dK+y)+1)))
	if 3 <= uint32(s-131) {
		goto ab
	}
	z = as + 3
g:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(aq)+uint32(_consts[18]))))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	at = dL + (dM - z)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = at
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dN) < uint32(at) {
		goto ac
	}
ad:
	au = 1
k:
	if au == 0 {
		d = g
		goto a
	}
	if l2 == 1 {
		goto ae
	}
	if o == 2 {
		goto l
	}
af:
	eO = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bC = aD + 2
	if bC < 0 {
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(eR-aD) <= 1 {
		goto ah
	}
	bD = bC
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bD
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = eU + aD
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(eO)
	eV = 102
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(eV)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eW) < uint32(bF) {
		goto aj
	}
ak:
	aE = 1
m:
	if aE == 0 {
		d = g
		goto a
	}
l:
	bG = 0
	eX = m.G0
	t = eX - 16
	m.G0 = t
	eY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eY != 0 {
		goto n
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if eZ == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bH != 0 {
		goto al
	}
am:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(e5)
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	e7 = Fn2990(m, e6, 153, b+8)
	a = m.M
	c = m.StepsLeft
	if e7 == 0 {
		K = bG
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != -1 {
		goto an
	}
	bO = aF
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	fb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bO)+184)) = fb
	bP = 1
	fc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fc != 0 {
		K = bP
		goto h
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if fd != 0 {
		goto ap
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 424
	fe = *(*int32)(unsafe.Add(a, uint32(J)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	*(*int32)(unsafe.Add(a, uint32(J)+424)) = b + 20
	ff = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+80))
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fg
	K = bP
h:
	m.G0 = t + 16
	if K == 0 {
		d = g
		goto a
	}
	fi = 226
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = L + 1
	if bQ < 0 {
		goto aq
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == fl {
		goto ar
	}
	bR = bQ
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bR
	fo = 25498768
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if fp&1 != 0 {
		goto at
	}
au:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fr+L))) = uint8(fi)
	bS = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= bS {
		bT = bS
		goto av
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(fs+L)+1)))
	bT = ft + 2
av:
	fu = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aH = fu + (fv - bT)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aH
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fw) < uint32(aH) {
		goto aw
	}
ax:
	aI = 1
o:
	if aI == 0 {
		d = g
		goto a
	}
	fx = m.G0
	i = fx - 16
	m.G0 = i
	fy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fy != 0 {
		goto p
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if fz == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU != 0 {
		goto ay
	}
az:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(fF)
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == -1 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	m.StepsLeft = c - 1
	fG = Fn2991(m, bV, i+8)
	a = m.M
	c = m.StepsLeft
	if fG == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bW = P - O
	bX = 0
	if base.B2i32(bW < P)^base.B2i32(bX < O) == bX {
		goto aB
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return k
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = ab + 2
	if aQ < 0 {
		goto aE
	}
	ac = 1
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cp-ab) <= uint32(ac) {
		goto aF
	}
	aR = aQ
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aR
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cs + aS
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = ct + ab
	*(*uint8)(unsafe.Add(a, uint32(aT)+1)) = uint8(o)
	cu = 100
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ad = cv - aS
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ad
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ad) <= uint32(cw) {
		k = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ad
	k = ac
	goto b
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(cn)+74)) = uint8(co)
	k = aa
	goto b
aF:
	m.StepsLeft = c - 1
	cq = Fn11124(m, l0+12, 2, 128)
	a = m.M
	c = m.StepsLeft
	if cq != 0 {
		cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aR = cr + 2
		goto aG
	}
	k = 0
	goto b
c:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if gn == 0 {
		k = j
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	if n == ck {
		k = j
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if cl != n+44 {
		goto aH
	}
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gq
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	k = j
	goto b
z:
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	f = b + 40
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cy&-3 == 0 {
		goto aJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a0 == 0 {
		h = ag
		goto r
	}
	a1 = ag
	a2 = a0
	a3 = aZ
aK:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = 1
	if uint32(a4) < uint32(cI-a4) {
		h = a1
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = base.I64_extend_i32_u(a3) | 4294967296
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	h = cJ
r:
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	a5 = u + 1
	if a5 < 0 {
		goto aL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if u == cM {
		goto aM
	}
	a6 = a5
aN:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a6
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cQ = 172
	*(*uint8)(unsafe.Add(a, uint32(cP+u))) = uint8(cQ)
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(cR) < uint32(a7) {
		goto aO
	}
aP:
	v = 1
i:
	if v == 0 {
		j = aa
		goto c
	}
	goto A
aJ:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = c - 1
	e = Fn1061(m, 76)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 416
	cD = *(*int32)(unsafe.Add(a, uint32(p)+416))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(p)+416)) = e
	if uint32(cz-1) < 2 {
		goto aR
	}
	aV = 6
aS:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aV)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+420))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = -1
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 44
aT:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	if l != 0 {
		goto aU
	}
	af = e
aV:
	if af == 0 {
		goto aW
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	a1 = aX
	a2 = af
	a3 = aY
	goto aK
aQ:
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(cB)+73)) = uint8(cC)
	goto aT
aR:
	aV = 7
	goto aS
aU:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if aW != l+44 {
		goto aX
	}
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = cH
	goto aV
aX:
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	goto aY
aW:
	v = 0
	goto i
aL:
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(cK)+74)) = uint8(cL)
	v = 0
	goto i
aM:
	m.StepsLeft = c - 1
	cN = Fn2959(m, h+12, 1)
	a = m.M
	c = m.StepsLeft
	if cN != 0 {
		cO = *(*int32)(unsafe.Add(a, uint32(h)+20))
		a6 = cO + 1
		goto aN
	}
	v = 0
	goto i
aO:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = a7
	goto aP
B:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(cS)+74)) = uint8(cT)
	j = 0
	goto c
C:
	m.StepsLeft = c - 1
	cV = Fn11124(m, ai, 1, 128)
	a = m.M
	c = m.StepsLeft
	if cV != 0 {
		cW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		a9 = cW + 1
		goto D
	}
	j = 0
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aj
	goto F
G:
	j = 0
	goto c
a:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if gh == 0 {
		j = d
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cj != 0 {
		goto aZ
	}
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	j = d
	goto c
H:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c2)+74)) = uint8(c3)
	d = q
	goto a
I:
	m.StepsLeft = c - 1
	c5 = Fn11124(m, ai, 1, 128)
	a = m.M
	c = m.StepsLeft
	if c5 == 0 {
		d = q
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = c6 + 1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = al
	goto L
M:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	de = *(*int32)(unsafe.Add(a, uint32(w)+140))
	df = *(*int32)(unsafe.Add(a, uint32(w)+144))
	*(*int32)(unsafe.Add(a, uint32(de+df<<2))) = bc
	dg = *(*int32)(unsafe.Add(a, uint32(w)+144))
	*(*int32)(unsafe.Add(a, uint32(w)+144)) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(dt)+74)) = uint8(du)
	d = am
	goto a
Q:
	m.StepsLeft = c - 1
	dw = Fn11124(m, ai, 1, 128)
	a = m.M
	c = m.StepsLeft
	if dw == 0 {
		d = am
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = dx + 1
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bi
	goto T
U:
	s = 118
	goto V
W:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(dC)+74)) = uint8(dD)
	au = 0
	goto k
X:
	m.StepsLeft = c - 1
	dF = Fn2959(m, l0+12, 3)
	a = m.M
	c = m.StepsLeft
	if dF != 0 {
		dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bk = dG + 3
		goto Y
	}
	au = 0
	goto k
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dI + 1
	goto aa
ab:
	if s == 227 {
		z = as
		goto g
	}
	z = as + 2
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = at
	goto ad
ae:
	if o != 2 {
		goto a1
	}
	m.StepsLeft = c - 1
	eN = Fn3050(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if eN != 0 {
		goto l
	}
	d = g
	goto a
a1:
	dO = 163
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = A + 1
	if bm < 0 {
		goto a2
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == dR {
		goto a3
	}
	bn = bm
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bn
	dU = 25498264
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if dV&1 != 0 {
		goto a5
	}
a6:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dX+A))) = uint8(dO)
	bo = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	if 0 <= bo {
		bp = bo
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(dY+A)+1)))
	bp = dZ + 2
a7:
	d0 = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	av = d0 + (d1 - bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = av
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(d2) < uint32(av) {
		goto a8
	}
a9:
	aw = 1
s:
	if aw == 0 {
		d = g
		goto a
	}
	d3 = 231
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bq = B + 1
	if bq < 0 {
		goto ba
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == d6 {
		goto bb
	}
	br = bq
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = br
	d9 = 25498808
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ea&1 != 0 {
		goto bd
	}
be:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ec+B))) = uint8(d3)
	bs = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= bs {
		bt = bs
		goto bf
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ed+B)+1)))
	bt = ee + 2
bf:
	ef = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ax = ef + (eg - bt)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ax
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eh) < uint32(ax) {
		goto bg
	}
bh:
	ay = 1
t:
	if ay == 0 {
		d = g
		goto a
	}
	m.StepsLeft = c - 1
	ei = Fn3050(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if ei == 0 {
		d = g
		goto a
	}
	ej = 231
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bu = C + 1
	if bu < 0 {
		goto bi
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == em {
		goto bj
	}
	bv = bu
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv
	ep = 25498808
	eq = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if eq&1 != 0 {
		goto bl
	}
bm:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(es+C))) = uint8(ej)
	bw = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= bw {
		bx = bw
		goto bn
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et+C)+1)))
	bx = eu + 2
bn:
	ev = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	az = ev + (ew - bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = az
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ex) < uint32(az) {
		goto bo
	}
bp:
	aA = 1
u:
	if aA == 0 {
		d = g
		goto a
	}
	ey = 164
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	by = D + 1
	if by < 0 {
		goto bq
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == eB {
		goto br
	}
	bz = by
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bz
	eE = 25498272
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if eF&1 != 0 {
		goto bt
	}
bu:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(eH+D))) = uint8(ey)
	bA = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	if 0 <= bA {
		bB = bA
		goto bv
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(eI+D)+1)))
	bB = eJ + 2
bv:
	eK = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aB = eK + (eL - bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aB
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eM) < uint32(aB) {
		goto bw
	}
bx:
	aC = 1
v:
	if aC != 0 {
		goto af
	}
	d = g
	goto a
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+74)) = uint8(dQ)
	aw = 0
	goto s
a3:
	m.StepsLeft = c - 1
	dS = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if dS != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bn = dT + 1
		goto a4
	}
	aw = 0
	goto s
a5:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dW + 1
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = av
	goto a9
ba:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d4)+74)) = uint8(d5)
	ay = 0
	goto t
bb:
	m.StepsLeft = c - 1
	d7 = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if d7 != 0 {
		d8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		br = d8 + 1
		goto bc
	}
	ay = 0
	goto t
bd:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = eb + 1
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ax
	goto bh
bi:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(ek)+74)) = uint8(el)
	aA = 0
	goto u
bj:
	m.StepsLeft = c - 1
	en = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if en != 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bv = eo + 1
		goto bk
	}
	aA = 0
	goto u
bl:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = er + 1
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = az
	goto bp
bq:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(ez)+74)) = uint8(eA)
	aC = 0
	goto v
br:
	m.StepsLeft = c - 1
	eC = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if eC != 0 {
		eD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bz = eD + 1
		goto bs
	}
	aC = 0
	goto v
bt:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = eG + 1
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aB
	goto bx
ag:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(eP)+74)) = uint8(eQ)
	aE = 0
	goto m
ah:
	m.StepsLeft = c - 1
	eS = Fn2959(m, l0+12, 2)
	a = m.M
	c = m.StepsLeft
	if eS != 0 {
		eT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bD = eT + 2
		goto ai
	}
	aE = 0
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bF
	goto ak
al:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+140))
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+144))
	*(*int32)(unsafe.Add(a, uint32(e0+e1<<2))) = bH
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+144))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = e2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto am
ap:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	m.StepsLeft = c - 1
	e8 = Fn2991(m, aF, t+12)
	a = m.M
	c = m.StepsLeft
	if e8 == 0 {
		K = bG
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = G - F
	bJ = 0
	if base.B2i32(bI < G)^base.B2i32(bJ < F) == bJ {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	fa = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = fa
	goto ao
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	H = F
	bK = bI
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = H + (e9 + 1)
	aG = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	if aG == 0 {
		goto bB
	}
	I = H + aG
	if base.B2i32(aG < 0) != base.B2i32(I < H) {
		goto by
	}
	bM = G - I
	bN = 0
	if base.B2i32(bM < G)^base.B2i32(bN < I) == bN {
		H = I
		bK = bM
		goto bC
	}
	goto bA
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(fj)+74)) = uint8(fk)
	aI = 0
	goto o
ar:
	m.StepsLeft = c - 1
	fm = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if fm != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bR = fn + 1
		goto as
	}
	aI = 0
	goto o
at:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fq + 1
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aH
	goto ax
bD:
	if W == 0 {
		d = g
		goto a
	}
	if o == 2 {
		goto bE
	}
bF:
	f2 = 226
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cf = Y + 1
	if cf < 0 {
		goto bG
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == f5 {
		goto bH
	}
	cg = cf
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cg
	f8 = 25498768
	f9 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if f9&1 != 0 {
		goto bJ
	}
bK:
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gb+Y))) = uint8(f2)
	ch = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= ch {
		ci = ch
		goto bL
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(gc+Y)+1)))
	ci = gd + 2
bL:
	ge = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aO = ge + (gf - ci)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aO
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gg) < uint32(aO) {
		goto bM
	}
bN:
	aP = 1
w:
	d = aP
	goto a
ay:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+140))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(fA+fB<<2))) = bU
	fC = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = fC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto az
e:
	m.G0 = i + 16
	goto bD
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == -1 {
		goto bO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = -1
	m.StepsLeft = c - 1
	aK = Fn2991(m, b2, i+12)
	a = m.M
	c = m.StepsLeft
	if aK == 0 {
		W = aK
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = T - S
	b4 = 0
	if base.B2i32(b3 < T)^base.B2i32(b4 < S) == b4 {
		goto bP
	}
bQ:
	goto d
aA:
	W = 0
	goto e
aB:
	fH = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	Q = O
	bY = bW
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = Q + (fH + 1)
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	if aJ == 0 {
		goto q
	}
	R = Q + aJ
	if base.B2i32(aJ < 0) != base.B2i32(R < Q) {
		goto d
	}
	b0 = P - R
	b1 = 0
	if base.B2i32(b0 < P)^base.B2i32(b1 < R) == b1 {
		Q = R
		bY = b0
		goto bR
	}
	goto d
bO:
	W = 1
	goto e
bP:
	fI = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	U = S
	b5 = b3
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = U + (fI + 1)
	aL = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	if aL == 0 {
		W = aK
		goto e
	}
	V = U + aL
	if base.B2i32(aL < 0) != base.B2i32(V < U) {
		goto d
	}
	b7 = T - V
	b8 = 0
	if base.B2i32(b7 < T)^base.B2i32(b8 < V) == b8 {
		U = V
		b5 = b7
		goto bS
	}
	goto bQ
bE:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if fJ == 0 {
		goto aD
	}
	b9 = b + 40
	ca = 0
	m.StepsLeft = c - 1
	fK = Fn3368(m, b9, ca)
	a = m.M
	c = m.StepsLeft
	if fK == ca {
		d = g
		goto a
	}
	fL = 226
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cb = X + 1
	if cb < 0 {
		goto bT
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == fO {
		goto bU
	}
	cc = cb
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cc
	fR = 25498768
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if fS&1 != 0 {
		goto bW
	}
bX:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fU+X))) = uint8(fL)
	cd = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= cd {
		ce = cd
		goto bY
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(fV+X)+1)))
	ce = fW + 2
bY:
	fX = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aM = fX + (fY - ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aM
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fZ) < uint32(aM) {
		goto bZ
	}
b0:
	aN = 1
x:
	if aN == 0 {
		d = g
		goto a
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if f0 == 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	f1 = Fn3370(m, b9)
	a = m.M
	c = m.StepsLeft
	if f1 == 0 {
		d = g
		goto a
	}
	goto bF
bT:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(fM)+74)) = uint8(fN)
	aN = 0
	goto x
bU:
	m.StepsLeft = c - 1
	fP = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if fP != 0 {
		fQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cc = fQ + 1
		goto bV
	}
	aN = 0
	goto x
bW:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fT + 1
	goto bX
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aM
	goto b0
bG:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(f3)+74)) = uint8(f4)
	aP = 0
	goto w
bH:
	m.StepsLeft = c - 1
	f6 = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if f6 != 0 {
		f7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cg = f7 + 1
		goto bI
	}
	aP = 0
	goto w
bJ:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ga + 1
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aO
	goto bN
aZ:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+140))
	gj = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	*(*int32)(unsafe.Add(a, uint32(gi+gj<<2))) = cj
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	*(*int32)(unsafe.Add(a, uint32(Z)+144)) = gk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto a0
aH:
	m.StepsLeft = c - 1
	Fn1062(m, cl)
	a = m.M
	c = m.StepsLeft
	goto aI
}
func Fn3375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, i, az, F, aA, aB, G, aC, n, o, H, t, aD, u, aE, I int32
	var aF, aG, aH, aI, aJ, aK, aL, p, v, j, J, K, c, g, L, d int32
	var N, O, P, Q, R, S, T, U, k, w, V, W, X, Y, Z, l int32
	var f, aa, ab, ac, ad, x, ae, y, af, z, ag, ah, ai, A, aj, ak int32
	var al, B, am, C, D, an, aM, ao, h, aN, aO, aP, aQ, ap, aq, ar int32
	var as, q, r, aR, aS, at, au, aT, av, aw, E int32
	var ax, e, ay, aU int64
	if 1073741825 <= uint32(l1) {
		goto h
	}
	G = 2
	ax = base.I64_extend_i32_u(l1) * 24
	if base.I32_wrap_i64(int64(uint64(ax)>>32)) != 0 {
		E = G
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = base.I32_wrap_i64(ax)
	m.StepsLeft = b - 1
	H = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto i
	}
	j = H
j:
	if l1 == 0 {
		goto f
	}
	J = l1 & 7
	K = j + l1<<2
	if uint32(l1) < 8 {
		goto k
	}
	c = K
	g = j
	L = l1 & 2147483640
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	*(*int32)(unsafe.Add(a, uint32(c+36))) = d
	N = 28
	*(*int64)(unsafe.Add(a, uint32(c+N))) = e
	O = 20
	*(*int64)(unsafe.Add(a, uint32(c+O))) = e
	P = 8
	*(*int32)(unsafe.Add(a, uint32(g+P))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = e
	*(*int64)(unsafe.Add(a, uint32(c+40))) = e
	*(*int32)(unsafe.Add(a, uint32(g+12))) = d
	*(*int32)(unsafe.Add(a, uint32(c+76))) = d
	*(*int64)(unsafe.Add(a, uint32(c+68))) = e
	*(*int64)(unsafe.Add(a, uint32(c+60))) = e
	*(*int32)(unsafe.Add(a, uint32(g+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+96))) = d
	*(*int64)(unsafe.Add(a, uint32(c+88))) = e
	*(*int64)(unsafe.Add(a, uint32(c+80))) = e
	*(*int32)(unsafe.Add(a, uint32(g+O))) = d
	*(*int32)(unsafe.Add(a, uint32(c+116))) = d
	*(*int64)(unsafe.Add(a, uint32(c+108))) = e
	*(*int64)(unsafe.Add(a, uint32(c+100))) = e
	*(*int32)(unsafe.Add(a, uint32(g+24))) = d
	*(*int32)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = e
	*(*int64)(unsafe.Add(a, uint32(c+120))) = e
	*(*int32)(unsafe.Add(a, uint32(g+N))) = d
	*(*int32)(unsafe.Add(a, uint32(c+156))) = d
	*(*int64)(unsafe.Add(a, uint32(c+148))) = e
	*(*int64)(unsafe.Add(a, uint32(c+140))) = e
	Q = g + 32
	R = c + 160
	S = L - P
	if S != 0 {
		c = R
		g = Q
		L = S
		goto l
	}
	if J == 0 {
		goto f
	}
	T = R
	U = Q
m:
	k = T
	w = U
	V = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(k))) = ay
	X = V - 1
	if X != 0 {
		k = k + 20
		w = w + 4
		V = X
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto o
	}
	Y = base.I32_clz(l1 - 1)
p:
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(Y) | aU&-256 + 256
	if n != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	E = 1
e:
	m.StepsLeft = b
	return E
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		aB = 1
		*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(aB)
		m.StepsLeft = b
		return 2
	}
	i = s & -2
	if i != 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return 2
s:
	az = *(*int32)(unsafe.Add(a, uint32(i)+160))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = az + F
	m.StepsLeft = b - 1
	Fn1069(m, i, 129, 0)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = aA - F
	goto t
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&1 == 0 {
		goto u
	}
	u = t & -2
	aE = *(*int32)(unsafe.Add(a, uint32(u)+112))
	I = 0
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+968))
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, aE+832)
	a = m.M
	b = m.StepsLeft
	switch I {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(aD)
	m.StepsLeft = b
	return 2
y:
	if v == 0 {
		E = G
		goto e
	}
	j = v
	goto j
g:
	goto y
a:
	v = 0
	goto g
b:
	if p != 0 {
		v = p
		goto g
	}
	if u == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, u)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	m.StepsLeft = b - 1
	aL = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	p = aL
	goto b
x:
	m.StepsLeft = b - 1
	aK = Fn1064(m, I, o)
	a = m.M
	b = m.StepsLeft
	p = aK
	goto b
w:
	m.StepsLeft = b - 1
	aJ = Fn1063(m, o, 1)
	a = m.M
	b = m.StepsLeft
	p = aJ
	goto b
k:
	T = K
	U = j
	goto m
o:
	Y = 32
	goto p
q:
	Z = int32(1) << (uint(32-aC) % 32)
	l = n
	f = n + Z<<2
	aa = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ab) < 2 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ad = 32 - ac
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = ab & -2
	y = int32(uint32(ae) >> (uint(ac) % 32))
	af = 2
	z = x + y<<(uint(af)%32)
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(ag) < uint32(af) {
		goto A
	}
	ai = -1
	A = 1
	aj = z
	ak = y
	al = ag
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = al | B
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = (A + ak) & int32(int64(ai<<(uint(ad)%32))^int64(ai))
	D = am + C<<2
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(B) < uint32(an) {
		A = A + B
		aj = D
		ak = C
		al = an
		goto B
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ao = D
	h = am + int32(1)<<(uint(32-aM)%32)<<2 + C*20
C:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aQ
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap == 5 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 5
d:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aT) < 2 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if av == 5 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aw = aa + 1
	if aw != Z {
		l = l + 4
		f = f + 20
		aa = aw
		goto z
	}
	goto r
A:
	if x != 0 {
		goto E
	}
	ah = 0
F:
	ao = z
	h = x + ah<<2 + y*20
	goto C
E:
	ah = int32(1) << (uint(ad) % 32)
	goto F
D:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 5
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aq == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = 5
	q = ar
	r = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	at = 5
	au = q + at
	if uint32(au) < uint32(ar+aq*as) {
		q = au
		r = r + at
		goto G
	}
	goto d
	goto d
}
func Fn3857(m *base.Module, l0 int32, l1 int32) {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, c, al, bz, bA, bB, bC, y, l, bD, am, bE, an, ao, d, bF int32
	var bG, bH, bI, z, ap, aq, bJ, ar, as, A, at, B, au, bK, av, aw int32
	var ax, ay, bL, az, C, D, bM, aA, bN, aB, aC, aD, E, aE, F, aF int32
	var bO, aG, aH, aI, aJ, bP, aK, G, H, I, n, aL, bQ, aM, aN, o int32
	var bR, aO, aP, aQ, aR, J, K, L, N, O, bS, P, p, bT, Q, R int32
	var bU, aS, aT, bV, bW, aU, bX, bY, aV, bZ, b0, b1, b2, S, b3, b4 int32
	var aW, b5, b6, f, b7, q, i, T, b8, j, r, b9, s, ca, aX, cb int32
	var cc, cd, aY, ce, cf, U, cg, ch, V, aZ, ci, cj, ck, a0, cl, cm int32
	var W, a1, cn, t, e, a2, co, cp, a3, a4, X, a5, cq, a6, u, Y int32
	var a7, Z, aa, a8, a9, ba, ab, bb, bc, ac, bd, ad, ae, af, cr, be int32
	var bf, ag, cs, bg, bh, ct, bi, cu, ah, cv, bj, g, v, cw, k, cx int32
	var bk, h, bl, cy, cz, bm, bn, cA, ai, bo, bp, cB, cC, w, cD, bq int32
	var br, cE, aj, cF, cG, cH, cI, bs, bt, cJ, cK, bu, cL, cM, bv, cN int32
	var cO, cP, cQ, ak, cR, cS, bw, cT int32
	var bx, cU int64
	_, _, _, _, _, _, _, _, _, _ = bB, bI, bT, b3, b5, cd, ck, cH, cR, cT
	by = m.G0
	c = by - 32
	m.G0 = c
	al = l0 + 12
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, l1, al, 8460644)
	a = m.M
	b = m.StepsLeft
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bC == 0 {
		goto i
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b6 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto j
	}
	q = 0
k:
	i = f + q<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	T = i + q<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	if f == 0 {
		s = i
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(b8) {
		s = i
		goto f
	}
	j = q<<2 + f + 8
	r = f + 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(j) {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b9) < 2 {
		j = j + 8
		r = r + 4
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	s = j
f:
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if s != T {
		goto n
	}
o:
	k = c + 4
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if cx != 1 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cU = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = cU + 256
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bm = 32 - cz
	bn = int32(1) << (uint(bm) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cA != 0 {
		goto p
	}
	ai = 0
q:
	if uint32(bl+cy) < uint32(int32(uint32(ai*3)>>2)) {
		goto c
	}
	bo = 2
	if uint32(bl) < uint32(int32(uint32(ai)>>(uint(bo)%32))) {
		goto r
	}
	bp = bn
s:
	m.StepsLeft = b - 1
	cB = Fn3862(m, h, bp)
	a = m.M
	b = m.StepsLeft
	if cB != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3866(m, h)
	a = m.M
	b = m.StepsLeft
c:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+21)))
	if cC != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bq = cD << 2
	if 12 <= uint32(bq) {
		goto t
	}
	aj = 4
u:
	cF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cF == 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if int32(uint32(aj)>>(uint(32-cG)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cH = Fn3862(m, w, aj)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	cI = m.G1
	bs = 40
	*(*int32)(unsafe.Add(a, uint32(cI+bs))) = ao
	bt = 8530256
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+bs)))
	m.StepsLeft = b - 1
	bu = Fn927(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, _consts[9]))
	if cL < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cM = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bv = cM
x:
	cN = *(*int32)(unsafe.Add(a, _consts[10]))
	cO = *(*int32)(unsafe.Add(a, _consts[11]))
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cP == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	cQ = Fn1018(m, bt)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	cR = Fn985(m, bt, cQ, 1, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ak)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	cS = Fn1018(m, bu)
	a = m.M
	b = m.StepsLeft
	bw = 25925896
	m.StepsLeft = b - 1
	cT = Fn985(m, bu, cS, 1, bw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = cO
	*(*int32)(unsafe.Add(a, _consts[10])) = cN
	if base.B2i32(bv == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
B:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	if uint32(y) <= uint32(l) {
		goto a
	}
	bD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+20)), base.Ui32(l), base.Ui32(y)))
	if bD != l {
		goto B
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if am == 3 {
		goto C
	}
	d = y
D:
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if bF == 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = z + 832
	if l == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	if l0 == bM {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)+1748))
	if bN != l0 {
		goto H
	}
	aB = aA + 1748
I:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC&1 != 0 {
		goto J
	}
	aD = aC & -2
K:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
H:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = -2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(E&aE)+4)) = F | E&aF
	*(*int32)(unsafe.Add(a, uint32(F&aE)+8)) = E | F&aF
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bO == 2 {
		goto L
	}
	aG = 3544
M:
	aH = ap + aG
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto N
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aK = -2
	G = bP & aK
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H&aK)+8)) = H&1 | l0
b:
	if am != 3 {
		goto a
	}
	I = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = n & 128
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = n & 15
	if aM == I {
		K = I
		L = I
		goto d
	}
	aN = m.G1
	o = aN + 52
	bR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bR != aO&1073741823 {
		Q = 63
		goto e
	}
	if n&3 != 1 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aP == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP - 1
	R = 0
O:
	if R == 0 {
		goto a
	}
	bU = m.G1
	aS = 40
	*(*int32)(unsafe.Add(a, uint32(bU+aS))) = R
	aT = 8530192
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+aS)))
	m.StepsLeft = b - 1
	aU = Fn927(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, _consts[9]))
	if bX < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aV = bY
Q:
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	b0 = *(*int32)(unsafe.Add(a, _consts[11]))
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if b1 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	b2 = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	b3 = Fn985(m, aT, b2, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, S)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	b4 = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	aW = 25925896
	m.StepsLeft = b - 1
	b5 = Fn985(m, aU, b4, 1, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = b0
	*(*int32)(unsafe.Add(a, _consts[10])) = bZ
	if base.B2i32(aV == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = bE + 5304
	m.StepsLeft = b - 1
	ao = Fn1044(m, an)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto v
	}
	d = an
	goto D
E:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+1744))
	if bJ == l0 {
		goto U
	}
V:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = -2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(A&at)+4)) = B | A&au
	*(*int32)(unsafe.Add(a, uint32(B&at)+8)) = A | B&au
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bK == 2 {
		goto W
	}
	av = 3544
X:
	aw = ap + av
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto Y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	az = -2
	C = bL & az
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D&az)+8)) = D&1 | l0
	goto b
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar&1 != 0 {
		goto Z
	}
	as = ar & -2
aa:
	*(*int32)(unsafe.Add(a, uint32(aq)+1744)) = as
	goto V
Z:
	as = 0
	goto aa
W:
	av = 3540
	goto X
Y:
	ay = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aw))) = l0
	goto b
G:
	aB = z + 4376
	goto I
J:
	aD = 0
	goto K
L:
	aG = 3540
	goto M
N:
	aJ = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aH))) = l0
	goto b
e:
	R = Q
	goto O
d:
	N = d + 4
ab:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(O), base.Ui32(K)))
	if O != bS {
		goto ab
	}
	P = 0
	if base.B2i32(aM == P)|base.B2i32(aL == P) == P {
		goto ac
	}
ad:
	p = 0
	if base.B2i32(bQ == p)&base.B2i32(p <= O) != 0 {
		Q = p
		goto e
	}
	bT = base.AtomicNotify(m, N, int32(0), int32(1))
	Q = p
	goto e
g:
	if aL != 0 {
		goto ae
	}
af:
	aQ = aO << 1 & (n << 29) >> 31 & 2147483647
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	if J == aN+124 {
		K = aQ
		L = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J-4))) = aR
	K = aQ
	L = o
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = d + 16
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = 0
	goto ad
P:
	aV = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
j:
	q = int32(1) << (uint(32-b7) % 32)
	goto k
n:
	aX = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, l1, aX+4, 8500832)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ce != 3 {
		ah = aY
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	U = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cg == U {
		goto ah
	}
	V = U
	aZ = U
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto aj
	}
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cl == cm {
		ah = a0
		goto h
	}
	W = c + 4
	a1 = c + 28
	cn = m.G0
	t = cn - 16
	m.G0 = t
	e = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bx = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bx
	a2 = base.I32_wrap_i64(bx)
	co = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	Fn2560(m, e, t+8)
	a = m.M
	b = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a4 = 32 - a3
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = -2
	cq = *(*int32)(unsafe.Add(a, uint32(a1)))
	a6 = cq * -480352335
	if uint32(a6) <= 1 {
		goto al
	}
	u = a6 & a5
am:
	Y = int32(uint32(u) >> (uint(a3) % 32))
	a7 = 2
	Z = X + Y<<(uint(a7)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) < uint32(a7) {
		goto an
	}
	a9 = -1
	ba = Y
	ab = 1
	bb = Z
	bc = aa
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc | ac
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = (ba + ab) & int32(int64(a9<<(uint(a4)%32))^int64(a9))
	ae = bd + ad<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ac) < uint32(af) {
		ba = ad
		ab = ab + ac
		bb = ae
		bc = af
		goto ao
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	be = ae
	bf = af
	ag = bd + int32(1)<<(uint(32-cr)%32)<<2 + ad<<3
ap:
	if bf == 1 {
		goto aq
	}
	bh = u
ar:
	*(*int32)(unsafe.Add(a, uint32(be))) = bh
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ct + bi
	*(*uint8)(unsafe.Add(a, uint32(W)+20)) = uint8(bi)
	m.G0 = t + 16
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = cu
h:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ah + 8
	v = cv + 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if uint32(bj) <= uint32(g) {
		goto at
	}
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cw) < 2 {
		g = g + 8
		v = v + 4
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if bj != g {
		aX = g
		goto ag
	}
	goto o
ah:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	V = l1
	aZ = ch
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(V)+104)) = aZ
	goto ak
al:
	u = a5
	goto am
an:
	if X != 0 {
		goto au
	}
	a8 = 0
av:
	be = Z
	bf = aa
	ag = X + a8<<2 + Y<<3
	goto ap
au:
	a8 = int32(1) << (uint(a4) % 32)
	goto av
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cs - bg
	bh = u | bg
	goto ar
p:
	ai = bn
	goto q
r:
	bp = bo << (uint(bm) % 32)
	goto s
t:
	br = 1
	cE = base.I32_div_u_s(bq|2, int32(3))
	aj = br << (uint(0-base.I32_clz(cE-br)) % 32)
	goto u
w:
	bv = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn4072(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, u, aF, ab, aG, aH, aI, aJ, aK, aL, aM, d, K, aN, ac, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, ad, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, ae, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, p int32
	var bi, L, bj, af, bk, ag, bl, bm, bn, bo, z, bp, N, bq, ah, br int32
	var l, ai, bs, bt, aj, bu, ak, O, bv, bw, bx, al, by, P, bz, bA int32
	var am, bB, bC, bD, bE, bF, bG, q, e, r, A, Q, B, an, R, bH int32
	var v, ao, ap, bI, f, aq, ar, as, S, C, n, bJ, bK, at, bL, w int32
	var D, bM, E, c, bN, g, F, T, bO, bP, o, U, bQ, x, bR, bS int32
	var au, i, bT, bU, s, V, G, bV, bW, av, aw, j, W, bX, y, bY int32
	var bZ, ax, k, b0, b1, t, X, H, b2, b3, ay, b4, Y, b5, b6, b7 int32
	var b8, Z, b9, ca, cb, cc, cd, ce, cf, az, cg, ch, ci, cj, ck, aa int32
	var cl, cm, cn, co, cp, aA, cq, cr, cs, ct, aB, cu, cv, aC, aD, cw int32
	var h, cx, I, J, cy int32
	var cz, cA, cB, cC, cD, cE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aU, aX, a2, a8, be, bq, bx, bC, bG, bH, cd, ch, cp, cs, cv
	aE = m.G0
	u = aE - 16
	m.G0 = u
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aF != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(ab&3 != 2)|ab&4 != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aJ == 0 {
		goto i
	}
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	aM = Fn3887(m, aL, 8629057, 7)
	a = m.M
	b = m.StepsLeft
	d = l1
	K = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aN != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(ac&3 != 2)|ac&4 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aR == 0 {
		aC = K
		goto k
	}
b:
	if K&1 == 0 {
		goto l
	}
m:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.StepsLeft = b - 1
	aX = Fn3887(m, aW, 8393972, 1)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ad = 3
	m.StepsLeft = b - 1
	a0 = Fn3887(m, aZ, 8573296, ad)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a2 = Fn658(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3&ad != 2 {
		goto n
	}
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 < a9 {
		goto p
	}
q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bf != 0 {
		goto r
	}
s:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bD == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	bG = Fn3887(m, bF, 8573309, 9)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = e + 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto t
	}
	B = Q
	an = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bH = base.B2i32(uint32(R) < uint32(r))
	if uint32(R) < uint32(r) {
		goto v
	}
	v = B
w:
	if uint32(R) < uint32(r) {
		goto x
	}
	ao = 0
y:
	ap = *(*int32)(unsafe.Add(a, uint32(B+ao)))
	if ap != 0 {
		B = ap
		an = v
		goto u
	}
	if A != v {
		goto z
	}
A:
	f = Q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(r) < uint32(aq) {
		goto B
	}
	if uint32(r) <= uint32(aq) {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as != 0 {
		f = as
		goto e
	}
	S = f
	C = f + 4
f:
	m.StepsLeft = b - 1
	n = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = r
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(bK)))
	if at != 0 {
		goto E
	}
	w = n
F:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = base.B2i32(D == w)
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(bM)
	if D == w {
		goto c
	}
	E = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bN != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == c {
		goto H
	}
	if F == 0 {
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if bW != 0 {
		goto g
	}
	av = F
I:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(D == g))
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(aw)
	if g != D {
		E = g
		goto G
	}
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b3 + ay
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b4 + ay
	Y = n
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if b6 == 1 {
		goto J
	}
K:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(cf)
	az = 1
	m.StepsLeft = b - 1
	cg = Fn3887(m, ce, u+15, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ch = Fn658(m, cg, b5)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ci != az {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	ck = Fn3887(m, cj, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	aa = 1
	m.StepsLeft = b - 1
	cl = Fn3887(m, ck, 8578998, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cm = Fn3887(m, cl, 8573190, aa)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	co = Fn658(m, cm, cn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cp = Fn3887(m, co, 8478658, aa)
	a = m.M
	b = m.StepsLeft
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cq != 0 {
		goto L
	}
	aB = aA
M:
	cu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.StepsLeft = b - 1
	cv = Fn3887(m, cu, 8393935, 1)
	a = m.M
	b = m.StepsLeft
	aC = 0
k:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if aD != 0 {
		d = aD
		K = aC
		goto j
	}
i:
	m.G0 = u + 16
	m.StepsLeft = b
	return
D:
	cw = m.G0
	h = cw + -64
	m.G0 = h
	cx = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(cx)
	cz = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cz
	cA = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(h))) = cE
	I = 24
	J = 32
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(I&15)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(h+J))) = uint8(cy)
	if uint32(I) < 16 {
		goto O
	}
	if 17 < uint32(J) {
		I = int32(uint32(I) >> 4)
		J = J - 1
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	aU = Fn3887(m, aT, 8628778, 4)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	a6 = Fn3887(m, a5, 8573192, 11)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7&3 == 1 {
		goto P
	}
	ae = 8561497
Q:
	m.StepsLeft = b - 1
	a8 = Fn3887(m, a6, ae, 1)
	a = m.M
	b = m.StepsLeft
	goto o
P:
	ae = 8545965
	goto Q
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = Fn3887(m, bb, 8573319, 12)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	be = Fn658(m, bc, bd)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	p = Fn3887(m, bh, 8539811, 18)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	L = 12
	bj = *(*int32)(unsafe.Add(a, uint32(bi-L)))
	af = p + bj
	bk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bk&-75 | ag
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl-L)))
	*(*int32)(unsafe.Add(a, uint32(p+bm)+12)) = ag
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn-L)))
	z = p + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+80)))
	if bp == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = 48
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+80)) = uint8(al)
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	P = Fn658(m, p, by)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz-12)))
	am = P + bA
	bB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bB&-75 | 2
	m.StepsLeft = b - 1
	bC = Fn3887(m, P, 8539784, al)
	a = m.M
	b = m.StepsLeft
	goto s
R:
	N = u + 8
	m.StepsLeft = b - 1
	bq = Fn805(m, N, z+28)
	a = m.M
	b = m.StepsLeft
	ah = 25946928
	br = m.G0
	l = br - 16
	m.G0 = l
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[40]))))
	if bs != -1 {
		goto T
	}
U:
	bt = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = bt - 1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(aj) < uint32((bu-ak)>>2) {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, O, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, N)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.StepsLeft = b - 1
	Fn605(m, ah, l+8, 186)
	a = m.M
	b = m.StepsLeft
	goto U
Y:
	m.G0 = l + 16
	goto X
V:
	O = *(*int32)(unsafe.Add(a, uint32(ak+aj<<2)))
	if O != 0 {
		goto Y
	}
	goto W
t:
	S = A
	C = A
	goto f
v:
	v = an
	goto w
x:
	ao = 4
	goto y
z:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if uint32(bI) <= uint32(r) {
		Y = v
		goto h
	}
	goto A
B:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar != 0 {
		f = ar
		goto e
	}
	S = f
	C = f
	goto f
C:
	Y = f
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	w = bL
	goto F
Z:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != E {
		goto aa
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto ab
	}
	y = g
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if bY == c {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = j
	k = bZ
af:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(b0)
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(b1)
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	if X != 0 {
		goto ag
	}
ah:
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b2 == k {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
aj:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	goto c
g:
	goto Z
H:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T == 0 {
		goto ak
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	if bO == 0 {
		av = T
		goto I
	}
ak:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == E {
		goto al
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	if U != 0 {
		goto am
	}
	x = g
an:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if bR == c {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	bS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	au = o
	i = bS
aq:
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(bT)
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bU)
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto ar
	}
as:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if bV == i {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
au:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	goto c
al:
	au = c
	i = g
	goto aq
am:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = bQ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	goto au
aa:
	ax = c
	k = g
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = bX
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = k
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	goto aj
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	b8 = Fn3887(m, b7, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	Z = 1
	m.StepsLeft = b - 1
	b9 = Fn3887(m, b8, 8578743, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn3887(m, b9, 8573190, Z)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	cc = Fn658(m, ca, cb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cd = Fn3887(m, cc, 8478658, Z)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	cr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	cs = Fn3887(m, cr, 8466458, 14)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = ct
	goto M
}
func Fn4290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, bF, ad, ae, af, bG, D, bH, bI, E, ag, ah, ai, bJ, bK, aj int32
	var p, a2, a3, bL, c, a4, F, G, bM, bN, H, ak, al, am, bO, bP int32
	var q, bQ, a5, bR, an, a6, a7, r, ao, I, J, bS, bT, K, ap, aq int32
	var ar, bU, bV, s, a8, a9, t, bW, ba, bb, as, bX, h, at, bY, bZ int32
	var bc, bd, b0, L, b1, b2, N, au, av, aw, b3, b4, ax, u, ay, b5 int32
	var be, bf, az, b6, i, b7, b8, b9, bg, ca, cb, cc, cd, ce, cf, cg int32
	var ch, bh, ci, d, bi, O, P, cj, ck, Q, aA, aB, aC, cl, cm, v int32
	var cn, bj, co, aD, bk, bl, w, aE, R, S, cp, cq, T, aF, aG, aH int32
	var cr, cs, x, bm, bn, y, ct, bo, aI, cu, j, aJ, cv, cw, cx, k int32
	var aK, cy, cz, l, aL, cA, f, cB, U, cC, cD, V, aM, aN, aO, cE int32
	var cF, aP, g, bp, cG, cH, cI, cJ, cK, cL, cM, bq, br, cN, cO, cP int32
	var cQ, cR, cS, cT, bs, bt, cU, e, bu, W, X, cV, cW, Y, aQ, aR int32
	var aS, cX, cY, z, cZ, bv, c0, aT, bw, bx, A, aU, Z, aa, c1, c2 int32
	var ab, aV, aW, aX, c3, c4, B, by, bz, C, c5, bA, aY, c6, n, aZ int32
	var c7, c8, bB, bC, a0, c9, o, a1, da, bD, db, ac, dc int32
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bE == 1 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ad != 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ay == 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	be = *(*int32)(unsafe.Add(a, uint32(b5+ay<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ay - 1
	if be == 0 {
		goto e
	}
	bf = be
F:
	m.StepsLeft = b - 1
	Fn4274(m, l0+104)
	a = m.M
	b = m.StepsLeft
	f = bf
G:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if uint32(cC) <= 31 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aN = (0-aM)&7 + aM
	aO = aN + 32
	cE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if base.B2i32(uint32(cE) < uint32(aO))|base.B2i32(uint32(aO) < uint32(aM)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aO
	if aN != 0 {
		g = aN
		goto I
	}
f:
	m.StepsLeft = b - 1
	cF = Fn2611(m, U, 32)
	a = m.M
	b = m.StepsLeft
	aP = cF
J:
	if aP == 0 {
		goto K
	}
	g = aP
I:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 25409676
	if 0 < l1 {
		goto L
	}
M:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+28))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	bq = cM * l1
N:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bq
	if 0 < l2 {
		goto O
	}
P:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	bs = cT * l2
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bt == cU {
		goto R
	}
	bA = bt
S:
	aY = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aY
	if aY != 0 {
		goto T
	}
g:
	bD = 0
	db = m.G0
	ac = db - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	m.StepsLeft = b - 1
	dc = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = dc
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bF)
	m.StepsLeft = b
	return 1
K:
	c9 = m.G0
	o = c9 - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8402548
	a1 = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, a1, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	da = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, da, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a1
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return a0
h:
	a0 = 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(bC-4))) = bB
	goto h
U:
	cz = m.G0
	l = cz - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8402548
	aL = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, aL, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	cA = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, cA, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aL
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cx = m.G0
	k = cx - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8402548
	aK = k + 32
	m.StepsLeft = b - 1
	Fn3720(m, aK, 8452071, k+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	cy = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, cy, 8631474, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aK
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 2 <= af {
		goto X
	}
	bc = ae
	bd = af
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(b1) <= 11 {
		goto Z
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = (0-au)&7 + au
	aw = av + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(b3) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	if av != 0 {
		u = av
		goto aa
	}
j:
	m.StepsLeft = b - 1
	b4 = Fn2611(m, L, 12)
	a = m.M
	b = m.StepsLeft
	ax = b4
ab:
	if ax == 0 {
		goto U
	}
	u = ax
aa:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(u))) = 25409348
	bf = u
	goto F
X:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	D = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(bH) <= 11 {
		goto ac
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = (0-ag)&7 + ag
	ai = ah + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(bJ) < uint32(ai))|base.B2i32(uint32(ai) < uint32(ag)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ai
	if ah != 0 {
		p = ah
		goto ad
	}
k:
	m.StepsLeft = b - 1
	bK = Fn2611(m, D, 12)
	a = m.M
	b = m.StepsLeft
	aj = bK
ae:
	if aj == 0 {
		goto V
	}
	p = aj
ad:
	a2 = af - 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(p))) = 25409348
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if a3 == bL {
		goto af
	}
	ba = a3
ag:
	bb = 1
	as = ba + bb
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = as
	if as != 0 {
		goto ah
	}
	goto g
ac:
	m.StepsLeft = b - 1
	bI = Fn2612(m, D, 12)
	a = m.M
	b = m.StepsLeft
	aj = bI
	goto ae
ah:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(bZ+as<<2-4))) = p
	bc = ae + a2<<1
	bd = bb
	goto Y
ai:
	bX = m.G0
	h = bX - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8487058
	at = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, at, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	bY = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, bY, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = at
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c = l0 + 120
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a4 != l0+136 {
		goto aj
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(bM) <= 63 {
		goto ak
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)+4))
	al = (0-ak)&7 + ak
	am = al - -64
	bO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(bO) < uint32(am))|base.B2i32(uint32(am) < uint32(ak)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = am
	if al != 0 {
		q = al
		goto m
	}
l:
	m.StepsLeft = b - 1
	bP = Fn2611(m, G, 64)
	a = m.M
	b = m.StepsLeft
	q = bP
m:
	if q == 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = bQ << 2
	if a5 != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	t = 1
a:
	if t == 0 {
		goto ai
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ba = bW
	goto ag
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = r << 2
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if uint32(bS) < uint32(I) {
		goto ao
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aq = (0-ap)&7 + ap
	ar = aq + I
	bU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if base.B2i32(uint32(bU) < uint32(ar))|base.B2i32(uint32(ar) < uint32(ap)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ar
	if aq != 0 {
		s = aq
		goto p
	}
o:
	m.StepsLeft = b - 1
	bV = Fn2611(m, J, I)
	a = m.M
	b = m.StepsLeft
	s = bV
p:
	if s == 0 {
		goto ap
	}
	if ao == 0 {
		goto q
	}
	if uint32(r) < uint32(ao) {
		goto aq
	}
	a8 = ao
ar:
	a9 = a8 << 2
	if a9 == 0 {
		goto q
	}
	base.MemoryCopy(m, s, a4, a9)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 1
	goto a
as:
	an = 1
	a6 = 3
	a7 = F << (uint(a6) % 32)
	r = F<<(uint(an)%32) | base.B2i32(uint32(a6) < uint32(an<<(uint(0-base.I32_clz(a7-an))%32)-a7))
	goto n
aj:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		r = 1
		goto n
	}
	if uint32(F) <= 268435455 {
		goto as
	}
	t = 0
	goto a
ak:
	m.StepsLeft = b - 1
	bN = Fn2612(m, G, 64)
	a = m.M
	b = m.StepsLeft
	q = bN
	goto m
al:
	t = 0
	goto a
am:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, q, bR, a5)
	goto an
ao:
	m.StepsLeft = b - 1
	bT = Fn2612(m, J, I)
	a = m.M
	b = m.StepsLeft
	s = bT
	goto p
ap:
	t = 0
	goto a
aq:
	a8 = r
	goto ar
Z:
	m.StepsLeft = b - 1
	b2 = Fn2612(m, L, 12)
	a = m.M
	b = m.StepsLeft
	ax = b2
	goto ab
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b6+az<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	m.StepsLeft = b - 1
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto at
	}
au:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+32))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		goto av
	}
	if l1 == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bh == ci {
		goto aw
	}
	bo = bh
ax:
	aI = bo + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	if aI != 0 {
		goto ay
	}
	goto g
at:
	bg = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ca&144 != 0 {
		a0 = bg
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+124))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	if ce == 1 {
		a0 = bg
		goto d
	}
	goto au
av:
	f = i
	goto G
ay:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = i
	bC = cw + aI<<2
	goto i
az:
	cu = m.G0
	j = cu - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8487058
	aJ = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, aJ, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	cv = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, cv, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aJ
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d = l0 + 8
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi != l0+24 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if uint32(cj) <= 63 {
		goto aB
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aB = (0-aA)&7 + aA
	aC = aB - -64
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if base.B2i32(uint32(cl) < uint32(aC))|base.B2i32(uint32(aC) < uint32(aA)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aC
	if aB != 0 {
		v = aB
		goto s
	}
r:
	m.StepsLeft = b - 1
	cm = Fn2611(m, P, 64)
	a = m.M
	b = m.StepsLeft
	v = cm
s:
	if v == 0 {
		goto aC
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = cn << 2
	if bj != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	y = 1
b:
	if y == 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = ct
	goto ax
t:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = w << 2
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if uint32(cp) < uint32(R) {
		goto aF
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aG = (0-aF)&7 + aF
	aH = aG + R
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if base.B2i32(uint32(cr) < uint32(aH))|base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aH
	if aG != 0 {
		x = aG
		goto v
	}
u:
	m.StepsLeft = b - 1
	cs = Fn2611(m, S, R)
	a = m.M
	b = m.StepsLeft
	x = cs
v:
	if x == 0 {
		goto aG
	}
	if aE == 0 {
		goto w
	}
	if uint32(w) < uint32(aE) {
		goto aH
	}
	bm = aE
aI:
	bn = bm << 2
	if bn == 0 {
		goto w
	}
	base.MemoryCopy(m, x, bi, bn)
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = 1
	goto b
aJ:
	aD = 1
	bk = 3
	bl = O << (uint(bk) % 32)
	w = O<<(uint(aD)%32) | base.B2i32(uint32(bk) < uint32(aD<<(uint(0-base.I32_clz(bl-aD))%32)-bl))
	goto t
aA:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		w = 1
		goto t
	}
	if uint32(O) <= 268435455 {
		goto aJ
	}
	y = 0
	goto b
aB:
	m.StepsLeft = b - 1
	ck = Fn2612(m, P, 64)
	a = m.M
	b = m.StepsLeft
	v = ck
	goto s
aC:
	y = 0
	goto b
aD:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, v, co, bj)
	goto aE
aF:
	m.StepsLeft = b - 1
	cq = Fn2612(m, S, R)
	a = m.M
	b = m.StepsLeft
	x = cq
	goto v
aG:
	y = 0
	goto b
aH:
	bm = w
	goto aI
H:
	m.StepsLeft = b - 1
	cD = Fn2612(m, U, 32)
	a = m.M
	b = m.StepsLeft
	aP = cD
	goto J
L:
	bp = 2147483647
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+28))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cJ = base.I32_div_u_s(bp, l1)
	if cJ < cI {
		bq = bp
		goto N
	}
	goto M
O:
	br = 2147483647
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cQ = base.I32_div_u_s(br, l2)
	if cQ < cP {
		bs = br
		goto Q
	}
	goto P
T:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = g
	bC = c8 + aY<<2
	goto i
aK:
	c6 = m.G0
	n = c6 - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8487058
	aZ = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, aZ, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	c7 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn973(m, c7, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aZ
	base.Wasm_trap_unreachable()
	for {
	}
R:
	e = l0 + 8
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bu != l0+24 {
		goto aL
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	cV = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if uint32(cV) <= 63 {
		goto aM
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = (0-aQ)&7 + aQ
	aS = aR - -64
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(cX) < uint32(aS))|base.B2i32(uint32(aS) < uint32(aQ)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aS
	if aR != 0 {
		z = aR
		goto y
	}
x:
	m.StepsLeft = b - 1
	cY = Fn2611(m, X, 64)
	a = m.M
	b = m.StepsLeft
	z = cY
y:
	if z == 0 {
		goto aN
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = cZ << 2
	if bv != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	C = 1
c:
	if C == 0 {
		goto aK
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = c5
	goto S
z:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = A << 2
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(c1) < uint32(Z) {
		goto aQ
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aW = (0-aV)&7 + aV
	aX = aW + Z
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(c3) < uint32(aX))|base.B2i32(uint32(aX) < uint32(aV)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aX
	if aW != 0 {
		B = aW
		goto B
	}
A:
	m.StepsLeft = b - 1
	c4 = Fn2611(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	B = c4
B:
	if B == 0 {
		goto aR
	}
	if aU == 0 {
		goto C
	}
	if uint32(A) < uint32(aU) {
		goto aS
	}
	by = aU
aT:
	bz = by << 2
	if bz == 0 {
		goto C
	}
	base.MemoryCopy(m, B, bu, bz)
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	C = 1
	goto c
aU:
	aT = 1
	bw = 3
	bx = W << (uint(bw) % 32)
	A = W<<(uint(aT)%32) | base.B2i32(uint32(bw) < uint32(aT<<(uint(0-base.I32_clz(bx-aT))%32)-bx))
	goto z
aL:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == 0 {
		A = 1
		goto z
	}
	if uint32(W) <= 268435455 {
		goto aU
	}
	C = 0
	goto c
aM:
	m.StepsLeft = b - 1
	cW = Fn2612(m, X, 64)
	a = m.M
	b = m.StepsLeft
	z = cW
	goto y
aN:
	C = 0
	goto c
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, z, c0, bv)
	goto aP
aQ:
	m.StepsLeft = b - 1
	c2 = Fn2612(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	B = c2
	goto B
aR:
	C = 0
	goto c
aS:
	by = A
	goto aT
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aZ, c, a0, S, a1, T, f, z, a2, U, a3, V, A, a4, a5 int32
	var W, X, a6, a7, Y, a8, Z, aa, a9, ba, g, bb, bc, o, bd, ab int32
	var be, bf, ac, l, p, j, d, ad, bg, q, ae, B, af, ag, C, ah int32
	var ai, D, k, E, bh, bi, F, r, aj, bj, s, ak, t, al, u, G int32
	var am, bk, bl, H, bm, bn, an, ao, ap, aq, I, ar, bo, bp, as, at int32
	var au, bq, v, w, br, bs, bt, bu, x, bv, bw, av, bx, by, h, J int32
	var bz, aw, bA, ax, K, bB, bC, ay, az, bD, bE, aA, bF, aB, aC, bG int32
	var bH, aD, aE, bI, bJ, bK, bL, aF, bM, bN, bO, bP, bQ, aG, bR, bS int32
	var bT, aH, L, bU, aI, bV, bW, aJ, bX, bY, bZ, b0, e, b1, aK, aL int32
	var b2, b3, aM, N, aN, b4, aO, b5, b6, b7, b8, i, aP, aQ, b9, ca int32
	var aR, O, aS, cb, aT, cc, cd, ce, aU, P, aV, cf, aW, cg, n, ch int32
	var ci int32
	var cj, ck, cl, Q, aX, cm, aY, R int64
	y = 0
	aZ = m.G0
	c = aZ - 160
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 120 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25436360
	S = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	T = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = T
	f = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if f == y {
		goto b
	}
	z = f & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a2 != 0 {
		goto b
	}
	U = z - -64
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(f)>>6)&16380-256)))))
	V = int32(uint32(f) >> 3)
	if int32(uint32(a3)>>(uint(V)%32))&1 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if a4 != 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a8 == 1 {
		goto b
	}
	Z = 1
	aa = V&131071 + Z
	a9 = 0
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(aa)>>3)&32764-256)))))
	if int32(uint32(ba)>>(uint(aa)%32))&Z == a9 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	o = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+792))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(o)+792)) = bd + ab
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = o
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 20
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 | ab
	l = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bf
	p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if 500001 <= uint32(p) {
		goto n
	}
	j = p + 2
	if 7 <= uint32(p) {
		goto o
	}
	an = l
	ao = y
p:
	ap = 3
	aq = an + ao<<(uint(ap)%32)
	I = aq
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = -523986010112
	ar = I + 8
	if uint32(ar) < uint32(aq+j<<(uint(ap)%32)) {
		I = ar
		goto q
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = -523986010112
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bp + j
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = as + at
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	bq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	v = au - at
	w = as
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cl
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	bt = Fn1079(m, bs, l1, c+144)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(w))) = Q
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(v != bu-8)|base.B2i32(Q&-4294967296 != -498216206336) != 0 {
		goto e
	}
	x = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = x
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if bw&48 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bx != 25437567 {
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(av)+9)))
	if by != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto c
	}
	J = h & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if bz != 0 {
		goto c
	}
	aw = J - -64
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(h)>>6)&16380-256)))))
	ax = int32(uint32(h) >> 3)
	if int32(uint32(bA)>>(uint(ax)%32))&1 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+32))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bB != 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bF == 1 {
		goto c
	}
	aB = 1
	aC = ax&131071 + aB
	bG = 0
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(aC)>>3)&32764-256)))))
	if int32(uint32(bH)>>(uint(aC)%32))&aB == bG {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(h) | -498216206336
e:
	aD = 8
	aE = v + aD
	if uint32(aE) < uint32(au+bq<<3) {
		v = aE
		w = w + aD
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bJ = m.T0[l2].(func(*base.Module, int32) int32)(m, bI-8)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = bL - 8
	aX = *(*int64)(unsafe.Add(a, uint32(aF)))
	if aX&-4294967296 == -498216206336 {
		goto u
	}
v:
	if l3 != 2819 {
		goto w
	}
	m.StepsLeft = b - 1
	bO = Fn5682(m, l1, aF, 0)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l != aR {
		goto x
	}
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	aS = 0
	if g != 0 {
		goto z
	}
	aT = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aT
	if O == 0 {
		n = aS
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)+792))
	*(*int32)(unsafe.Add(a, uint32(O)+792)) = cc - 1
	n = aS
f:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	m.G0 = c + 160
	m.StepsLeft = b
	return n
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	W = 7
	X = f & W
	if X == W {
		goto B
	}
	Y = X
C:
	m.StepsLeft = b - 1
	Fn3508(m, a5, f&-8, Y)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[43])))
	Y = a7
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l != aU {
		goto D
	}
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	aV = 0
	if g != 0 {
		goto F
	}
	aW = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aW
	if P == 0 {
		n = aV
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+792))
	*(*int32)(unsafe.Add(a, uint32(P)+792)) = cg - 1
	n = aV
	goto f
n:
	m.StepsLeft = b - 1
	Fn11038(m, l1, 118, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto i
o:
	d = c + 32
	ad = c + 56
	if j == 1 {
		goto H
	}
I:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = 1
	if j == ae {
		goto J
	}
	C = j + q
	if base.B2i32(uint32(C) < uint32(j))|base.B2i32(134217727 < uint32(C)) != 0 {
		D = 0
		goto j
	}
	ah = 1
	ai = 3
	D = int32(uint32(ah<<(uint(0-base.I32_clz(C<<(uint(ai)%32)-ah))%32)) >> (uint(ai) % 32))
j:
	k = D
k:
	if k == 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi != ad {
		goto L
	}
	F = k
M:
	m.StepsLeft = b - 1
	r = Fn163(m, d, F)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto N
	}
O:
	H = base.B2i32(r != 0)
l:
	if H == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = bn
	ao = bm
	goto p
L:
	m.StepsLeft = b - 1
	t = Fn163(m, d, k)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto P
	}
Q:
	H = base.B2i32(t != 0)
	goto l
H:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bg == ad {
		F = 16
		goto M
	}
	goto I
J:
	if q == 0 {
		D = ae
		goto j
	}
	if 134217727 < uint32(q) {
		k = 0
		goto k
	}
	B = 1
	af = q << (uint(B) % 32)
	ag = af << 3
	k = base.B2i32(7 < uint32(B<<(uint(0-base.I32_clz(ag-B))%32)-ag)) | af
	goto k
K:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&1 != 0 {
		goto R
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+74)) = uint8(bh)
S:
	H = 0
	goto l
R:
	m.StepsLeft = b - 1
	Fn6732(m, E&-2)
	a = m.M
	b = m.StepsLeft
	goto S
N:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = s + aj
	if !(uint32(ak) < uint32(aj+bj<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
		goto O
	}
	cj = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(s+r))) = cj
	s = s + 8
	goto T
P:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = 0
	G = al
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = u + al
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(am) < uint32(G+bk<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, G)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
		goto Q
	}
	ck = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(u+t))) = ck
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = u + 8
	G = bl
	goto U
s:
	bC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ay = 7
	az = h & ay
	if az == ay {
		goto V
	}
	aA = az
W:
	m.StepsLeft = b - 1
	Fn3508(m, bC, h&-8, aA)
	a = m.M
	b = m.StepsLeft
	goto c
V:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[43])))
	aA = bE
	goto W
w:
	b0 = m.G0
	e = b0 - 32
	m.G0 = e
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = b1 - 16
	aY = *(*int64)(unsafe.Add(a, uint32(aK)))
	if aY&-4294967296 == -498216206336 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	N = Fn6416(m, l1, 1, aK, 25355324)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	m.StepsLeft = b - 1
	Fn1071(m, l1, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = e + 32
	goto d
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = 16
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int64)(unsafe.Add(a, uint32(bR-aG)))
	*(*int64)(unsafe.Add(a, uint32(bQ-aG))) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l != aH {
		goto Z
	}
aa:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if g != 0 {
		goto ab
	}
	aI = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aI
	if L != 0 {
		goto ad
	}
	aJ = g
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bY = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	bZ = Fn1079(m, bX, l1, bY-16)
	a = m.M
	b = m.StepsLeft
	n = bZ
	goto f
t:
	m.StepsLeft = b - 1
	bK = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto g
	}
	goto d
af:
	m.StepsLeft = b - 1
	bP = Fn5044(m, l1, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto d
	}
	goto g
u:
	bM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aX))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	if bN&48 == 0 {
		goto af
	}
	goto v
Z:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = bU
	goto ac
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = bV - 1
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aJ = bW
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	aN = Fn5683(m, l1, aL, e+28)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto ah
	}
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aQ
	if aP == aQ {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto h
X:
	aL = base.I32_wrap_i64(aY)
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if base.B2i32(aM == 25515568)|base.B2i32(aM == 25515592) != 0 {
		goto ag
	}
	goto Y
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int64)(unsafe.Add(a, uint32(b4-8)))
	if 18446743528248705024 <= uint64(R) {
		goto aj
	}
	aO = 0
ak:
	switch aO {
	case 0, 2:
		i = 8463970
		goto a
	default:
	case 4:
		goto al
	case 6:
		goto am
	case 8:
		goto an
	case 10:
		goto ao
	case 12:
		goto ap
	case 13:
		goto aq
	case 14:
		goto ar
	case 15:
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	m.StepsLeft = b - 1
	Fn1071(m, l1, 46, e)
	a = m.M
	b = m.StepsLeft
	goto ai
an:
	i = 8477382
	goto a
ao:
	i = 8534366
	goto a
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R))))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	i = b8
	goto a
aq:
	i = 8411591
	goto a
as:
	i = 8479425
	goto a
ar:
	i = 8493787
	goto a
al:
	i = 8480040
	goto a
am:
	i = 8529440
	goto a
aj:
	aO = base.I32_wrap_i64(int64(uint64(R)>>32)) & 15
	goto ak
x:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = cb
	goto A
D:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = cf
	goto G
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, d, c, l, av, F, aw, ax, ay, az, G, aA, aB, aC, H, aD int32
	var W, aE, aF, aG, I, J, X, K, aH, aI, aJ, L, aK, aL, r, aM int32
	var aN, Y, aO, aP, aQ, n, o, aR, Z, aS, aa, g, ab, ac, ad, j int32
	var p, s, aT, aU, aV, ae, t, aW, u, N, q, h, v, aX, aY, O int32
	var P, aZ, a0, w, a1, x, a2, y, Q, k, z, a3, R, S, af, ag int32
	var T, ah, ai, A, a4, a5, a6, a7, a8, a9, ba, B, bb, f, U, V int32
	var e, bc, bd, be, aj, bf, bg, ak, al, bh, bi, bj, bk, bl, bm, am int32
	var bn, bo, an, ao, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, C, D, ap, bC, bD, aq int32
	var bE, bF, ar, E, as, i, at int64
	_, _, _, _ = aV, aZ, a0, a3
	au = m.G0
	d = au - 16
	m.G0 = d
	c = l1 & -4
	l = l1 & 3
	switch l {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	F = c + 48
g:
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(F)+4)))
	if bE<<32 != -498216206336 {
		goto q
	}
r:
	switch l {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	H = c + 48
h:
	bF = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bF
	aq = 1
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return aq
v:
	switch l {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	as = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = aQ
	o = d + 8
	i = as
a:
	at = i & -17179869184
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if aR&32 != 0 {
		goto y
	}
	if at != -532575944704 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	by = *(*int32)(unsafe.Add(a, uint32(bx+56)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+836))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	C = bA
j:
	if C != 0 {
		D = C
		goto b
	}
	ap = 0
z:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	aq = ap
	goto u
p:
	F = c - -64
	goto g
o:
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = av - 8
	goto g
q:
	switch l {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = az
k:
	aA = *(*int32)(unsafe.Add(a, uint32(G+32)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+41)))
	if aB&1 == 0 {
		goto v
	}
	goto r
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	G = ay & -4
	goto k
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(aw-16)))
	G = ax
	goto k
t:
	H = c - -64
	goto h
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = aC - 8
	goto h
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	I = d + 8
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X = J & 3
	if 2 <= uint32(X) {
		goto C
	}
	L = J & -4
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if aK&1 != 0 {
		goto D
	}
	r = L
E:
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if aM&1 != 0 {
		goto F
	}
	Y = r
G:
	aO = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	n = aO
	o = I
	i = E
	goto a
w:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	W = 8
	ar = *(*int64)(unsafe.Add(a, uint32(aD-W)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ar
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = aF
	o = d + W
	i = ar
	goto a
H:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if X == 3 {
		goto H
	}
	K = J & -4
	aH = 0
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if aI&1 == aH {
		n = K
		o = I
		i = E
		goto a
	}
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	n = aJ & -8
	o = I
	i = E
	goto a
D:
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	r = aL & -8
	goto E
F:
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	Y = aN & -8
	goto G
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(D) | -498216206336
	ap = 1
	goto z
i:
	if i&-4294967296 == -498216206336 {
		C = base.I32_wrap_i64(i)
		goto j
	}
	m.StepsLeft = b - 1
	bB = Fn6871(m, l0, o)
	a = m.M
	b = m.StepsLeft
	C = bB
	goto j
y:
	if at != -532575944704 {
		goto i
	}
	switch l - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	B = c + 12
e:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	f = bb
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	if e != 25511608 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	aj = *(*int32)(unsafe.Add(a, uint32(be)))
	if aj != 25511672 {
		goto L
	}
M:
	bg = *(*int32)(unsafe.Add(a, uint32(f+32)))
	D = bg
	goto b
J:
	B = c + 28
	goto e
K:
	Z = 0
	aS = m.G0
	aa = 32
	g = aS - aa
	m.G0 = g
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	ac = c + aa
	m.StepsLeft = b - 1
	ad = Fn7352(m, ab, g+8)
	a = m.M
	b = m.StepsLeft
	if ad == Z {
		A = ac
		goto f
	}
	j = ab
	p = ad
	s = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+24)))
	if uint32((aU-1)&255) < 2 {
		A = s
		goto f
	}
	aV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+276))))
	t = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if t != 0 {
		goto O
	}
P:
	aZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
d:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn7352(m, ah, g+8)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		j = ah
		p = ai
		s = T
		goto N
	}
	A = T
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	a5 = Fn7170(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	m.G0 = g + 32
	ba = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	B = ba + 836
	goto e
I:
	B = c + 12
	goto e
Q:
	m.StepsLeft = b - 1
	Fn10874(m, k, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, q, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
	w = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if w == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = j - a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	y = 0
	Q = w
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(uint32(Q-y)>>1) + y
	if uint32(w) <= uint32(k) {
		goto Q
	}
	z = *(*int32)(unsafe.Add(a, uint32(a2+k<<2)))
	if z != x {
		goto U
	}
	af = 12
	m.StepsLeft = b - 1
	Fn7090(m, g+af, h+104, k, h+84)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if uint32(af) < uint32(ag) {
		goto d
	}
	if int32(1)<<(uint(ag)%32)&4246 != 0 {
		A = s
		goto f
	}
	goto d
O:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = 0
	N = t
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(N-u)>>1) + u
	if uint32(t) <= uint32(q) {
		goto R
	}
	h = *(*int32)(unsafe.Add(a, uint32(aW+q<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = base.B2i32(uint32(j) < uint32(v))
	if aX == 0 {
		goto W
	}
X:
	if uint32(j) < uint32(v) {
		goto Y
	}
	O = N
Z:
	if uint32(j) < uint32(v) {
		goto aa
	}
	P = q + 1
ab:
	if O != P {
		u = P
		N = O
		goto V
	}
	goto P
W:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(j) < uint32(v+aY) {
		goto S
	}
	goto X
Y:
	O = q
	goto Z
aa:
	P = u
	goto ab
U:
	a3 = base.B2i32(uint32(x) < uint32(z))
	if uint32(x) < uint32(z) {
		goto ac
	}
	R = Q
ad:
	if uint32(x) < uint32(z) {
		goto ae
	}
	S = k + 1
af:
	if R != S {
		y = S
		Q = R
		goto T
	}
	goto d
ac:
	R = k
	goto ad
ae:
	S = y
	goto af
l:
	ak = base.B2i32(e == 25511584) | base.B2i32(e == 25511464) | base.B2i32(e == 25511488) | base.B2i32(e == 25511512) | base.B2i32(e == 25511536)
	al = base.B2i32(e == 25511608)
	if ak|(al|base.B2i32(e == 25511560)|(base.B2i32(e == 25511672)|base.B2i32(e == 25511648))) != 0 {
		goto ag
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bi&48 == 0 {
		goto ah
	}
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bk&2 != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	am = bm
ak:
	if am != 0 {
		goto m
	}
aj:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bn&2 == 0 {
		D = f
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f+56)))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+840))
	if an != 0 {
		goto al
	}
	ao = f
am:
	D = ao
	goto b
L:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+6)))
	if bf&2 == 0 {
		goto l
	}
	goto M
m:
	if base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|base.B2i32(e == 25511648)|(ak|al) != 0 {
		goto an
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bq&48 != 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if br != 25500332 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+24)))
	f = bs
	goto c
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(f+16)))
	am = bh
	goto ak
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == 25500332 {
		goto m
	}
	goto ai
al:
	ao = an
	goto am
an:
	bp = *(*int32)(unsafe.Add(a, uint32(f+16)))
	f = bp
	goto c
n:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bt&2 != 0 {
		f = 0
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	f = bv
	goto c
}
func Fn5202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aF, c, aG, aH, aI, o, p, aJ, Q, i, aK, R, aL, aM, j int32
	var aN, S, k, aO, T, l, x, y, e, U, V, W, z, A, aP, aQ int32
	var X, B, Y, Z, C, D, aR, aS, aa, ab, ac, ad, E, F, aT, aU int32
	var ae, af, ag, ah, G, H, aV, aW, ai, aj, ak, n, al, aX, I, aY int32
	var J, am, aZ, a0, K, a1, q, a2, a3, a4, d int32
	var an, ao, ap, a5, r, s, aq, ar, as, a6, at, L, au, av, aw, t int64
	var ax, N, ay, az, aA, O, h, u, aB, aC int64
	var f, aD, g, aE, v, w float64
	P = 0
	aF = m.G0
	c = aF - 16
	m.G0 = c
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = an & -4294967296
	if ao != -498216206336 {
		goto n
	}
	m.StepsLeft = b - 1
	aG = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto f
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
o:
	d = 0
	goto a
j:
	d = 1
	goto a
f:
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if a5<<32 != -498216206336 {
		goto k
	}
	m.StepsLeft = b - 1
	aH = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto k
	}
	d = 0
	goto a
n:
	if ao != -541165879296 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ap&-4294967296 != -541165879296 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(base.I32_wrap_i64(an) < base.I32_wrap_i64(ap)))
	goto j
k:
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aI)
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = r & -4294967296
	if s != -493921239040 {
		goto p
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if a6<<32 != -489626271744 {
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn5389(m, l0, l1, l2, c+6)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		d = 0
		goto a
	}
g:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a4 = a2 & base.B2i32(a3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a4)
	goto j
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto g
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(t) < 18446743536838639616 {
		h = t
		goto h
	}
	ax = t & -4294967296
	if ax == -493921239040 {
		h = t
		goto h
	}
	if ax == -498216206336 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	a0 = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto o
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ay = base.I64_reinterpret_f64(g)
	az = ay & 9223372036854775807
	aA = 9218868437227405312
	K = 0
	if base.B2i32(ay == int64(-9223372036854775807-1))|base.B2i32(az == aA)|base.B2i32(uint64(aA) < uint64(az))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == K)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == K)|base.F64_ne(g, base.F64_trunc(g))) == K {
		goto s
	}
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	aE = g
u:
	O = base.I64_reinterpret_f64(aE)
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
	h = O
h:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	aB = -4294967296
	aC = -493921239040
	if base.B2i32(u&aB == aC)|base.B2i32(h&aB == aC) == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a1 = Fn5389(m, l0, l1, l2, c+6)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto g
	}
	d = 0
	goto a
i:
	if base.B2i32(L == -493921239040)|I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aY = Fn1672(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto x
	}
	d = 0
	goto a
y:
	if s != -498216206336 {
		L = s
		I = P
		goto i
	}
	al = 0
	m.StepsLeft = b - 1
	aX = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if aX == al {
		d = al
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	L = at & -4294967296
	I = base.B2i32(uint64(at) < 18446743536838639616)
	goto i
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S&64 != 0 {
		goto z
	}
	k = aN
A:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T&64 != 0 {
		goto B
	}
	l = aO
C:
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(x) < uint32(y) {
		goto D
	}
	e = y
E:
	U = 1024
	V = S & U
	if T&U != 0 {
		goto F
	}
	if V != 0 {
		goto G
	}
	if e == 0 {
		goto b
	}
	ah = e
	G = k
	H = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ai = aV - aW
	if ai != 0 {
		n = ai
		goto e
	}
	aj = 2
	ak = ah - 1
	if ak != 0 {
		ah = ak
		G = G + aj
		H = H + aj
		goto H
	}
b:
	n = y - x
e:
	q = int32(uint32(n)>>31) | 256
	goto d
I:
	if 18446743536838639616 <= uint64(r) {
		goto y
	}
	goto c
J:
	if uint64(r) < 18446743536838639616 {
		goto c
	}
	L = as
	I = P
	goto i
K:
	m.StepsLeft = b - 1
	aM = Fn5389(m, l0, l1, l2, c+6)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto g
	}
	d = 0
	goto a
p:
	if s != -489626271744 {
		goto I
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	ar = aq & -4294967296
	if ar == -493921239040 {
		goto K
	}
	as = -489626271744
	if ar != as {
		goto J
	}
	o = base.I32_wrap_i64(r)
	p = base.I32_wrap_i64(aq)
	if o == p {
		goto L
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ&16 != 0 {
		i = o
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn5955(m, o, l0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		i = Q
		goto m
	}
	d = 0
	goto a
L:
	q = 256
	goto d
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aK&16 != 0 {
		j = p
		goto l
	}
	m.StepsLeft = b - 1
	R = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		j = R
		goto l
	}
	d = 0
	goto a
z:
	k = j + 8
	goto A
B:
	l = i + 8
	goto C
D:
	e = x
	goto E
F:
	if V != 0 {
		goto M
	}
	if e == 0 {
		goto b
	}
	Z = e
	C = k
	D = l
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aa = aR - aS
	if aa != 0 {
		n = aa
		goto e
	}
	ab = 1
	ac = Z - ab
	if ac != 0 {
		Z = ac
		C = C + 2
		D = D + ab
		goto N
	}
	goto b
M:
	if e == 0 {
		goto b
	}
	W = e
	z = k
	A = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = aP - aQ
	if X != 0 {
		n = X
		goto e
	}
	B = 1
	Y = W - B
	if Y != 0 {
		W = Y
		z = z + B
		A = A + B
		goto O
	}
	goto b
G:
	if e == 0 {
		goto b
	}
	ad = e
	E = k
	F = l
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = aT - aU
	if ae != 0 {
		n = ae
		goto e
	}
	af = 1
	ag = ad - af
	if ag != 0 {
		ad = ag
		E = E + af
		F = F + 2
		goto P
	}
	goto b
x:
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	au = base.I64_reinterpret_f64(f)
	av = au & 9223372036854775807
	aw = 9218868437227405312
	J = 0
	if base.B2i32(au == int64(-9223372036854775807-1))|base.B2i32(av == aw)|base.B2i32(uint64(aw) < uint64(av))|base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == J)|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == J)|base.F64_ne(f, base.F64_trunc(f))) == J {
		goto Q
	}
	if base.F64_ne(f, f) != 0 {
		goto R
	}
	aD = f
S:
	*(*float64)(unsafe.Add(a, uint32(l1))) = aD
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto c
R:
	aD = math.Float64frombits(uint64(0x7ff8000000000000))
	goto S
q:
	am = 0
	m.StepsLeft = b - 1
	aZ = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if aZ == am {
		d = am
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(N) < 18446743536838639616)|base.B2i32(N&-4294967296 == -493921239040) != 0 {
		h = N
		goto h
	}
	goto r
s:
	O = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto v
t:
	aE = math.Float64frombits(uint64(0x7ff8000000000000))
	goto u
w:
	if uint64(u) < 18446743528248705024 {
		goto T
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(u))
U:
	if uint64(h) < 18446743528248705024 {
		goto V
	}
	w = base.F64_convert_i32_s(base.I32_wrap_i64(h))
W:
	if base.F64_ne(v, v)|base.F64_ne(w, w) != 0 {
		goto X
	}
	q = base.F64_lt(v, w) | 256
	goto d
T:
	v = base.F64_reinterpret_i64(u)
	goto U
V:
	w = base.F64_reinterpret_i64(h)
	goto W
X:
	q = 0
	goto d
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aI, c, aJ, Q, aK, aL, p, q, aM, R, i, aN, S, aO, aP int32
	var j, aQ, T, k, aR, U, l, x, y, e, V, W, X, z, A, aS int32
	var aT, Y, B, Z, aa, C, D, aU, aV, ab, ac, ad, ae, E, F, aW int32
	var aX, af, ag, ah, ai, G, H, aY, aZ, aj, ak, al, n, am, a0, I int32
	var a1, J, an, a2, a3, K, a4, r, a5, ao, a6, a7, d int32
	var ap, aq, ar, as, a8, o, s, at, au, av, a9, aw, L, ax, ay, az int64
	var t, aA, N, aB, aC, aD, O, h, u, aE, aF int64
	var f, aG, g, aH, v, w float64
	P = 0
	aI = m.G0
	c = aI - 16
	m.G0 = c
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = ap & -4294967296
	if aq != -498216206336 {
		goto l
	}
	m.StepsLeft = b - 1
	aJ = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
g:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	if as&-4294967296 == -498216206336 {
		goto m
	}
	o = as
n:
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aL)
	s = o & -4294967296
	if s != -493921239040 {
		goto o
	}
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if a9<<32 != -489626271744 {
		goto c
	}
	m.StepsLeft = b - 1
	aO = Fn5389(m, l0, l2, l1, c+6)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto d
	}
	d = 0
	goto a
l:
	if aq != -541165879296 {
		goto g
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ar&-4294967296 != -541165879296 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(base.I32_wrap_i64(ap) <= base.I32_wrap_i64(ar)))
	d = 1
	goto a
m:
	Q = 0
	m.StepsLeft = b - 1
	aK = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if aK == Q {
		d = Q
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = a8
	goto n
p:
	d = 0
	goto a
d:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ao = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a7 = (a5 ^ ao) & base.B2i32(a6 != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a7)
	d = ao
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto d
c:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(t) < 18446743536838639616 {
		h = t
		goto h
	}
	aA = t & -4294967296
	if aA == -493921239040 {
		h = t
		goto h
	}
	if aA == -498216206336 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	a3 = Fn1672(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto p
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aB = base.I64_reinterpret_f64(g)
	aC = aB & 9223372036854775807
	aD = 9218868437227405312
	K = 0
	if base.B2i32(aB == int64(-9223372036854775807-1))|base.B2i32(aC == aD)|base.B2i32(uint64(aD) < uint64(aC))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == K)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == K)|base.F64_ne(g, base.F64_trunc(g))) == K {
		goto s
	}
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	aH = g
u:
	O = base.I64_reinterpret_f64(aH)
v:
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	h = O
h:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = -4294967296
	aF = -493921239040
	if base.B2i32(u&aE == aF)|base.B2i32(h&aE == aF) == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a4 = Fn5389(m, l0, l2, l1, c+6)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto d
	}
	d = 0
	goto a
i:
	if base.B2i32(L == -493921239040)|I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	a1 = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto x
	}
	d = 0
	goto a
y:
	if s != -498216206336 {
		L = s
		I = P
		goto i
	}
	am = 0
	m.StepsLeft = b - 1
	a0 = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if a0 == am {
		d = am
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = aw & -4294967296
	I = base.B2i32(uint64(aw) < 18446743536838639616)
	goto i
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T&64 != 0 {
		goto z
	}
	k = aQ
A:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&64 != 0 {
		goto B
	}
	l = aR
C:
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(x) < uint32(y) {
		goto D
	}
	e = y
E:
	V = 1024
	W = T & V
	if U&V != 0 {
		goto F
	}
	if W != 0 {
		goto G
	}
	if e == 0 {
		goto b
	}
	ai = e
	G = k
	H = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aj = aY - aZ
	if aj != 0 {
		n = aj
		goto f
	}
	ak = 2
	al = ai - 1
	if al != 0 {
		ai = al
		G = G + ak
		H = H + ak
		goto H
	}
b:
	n = y - x
f:
	r = int32(uint32(n)>>31) | 256
	goto e
I:
	if 18446743536838639616 <= uint64(o) {
		goto y
	}
	goto c
J:
	if uint64(o) < 18446743536838639616 {
		goto c
	}
	L = av
	I = P
	goto i
K:
	m.StepsLeft = b - 1
	aP = Fn5389(m, l0, l2, l1, c+6)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto d
	}
	d = 0
	goto a
o:
	if s != -489626271744 {
		goto I
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = at & -4294967296
	if au == -493921239040 {
		goto K
	}
	av = -489626271744
	if au != av {
		goto J
	}
	p = base.I32_wrap_i64(o)
	q = base.I32_wrap_i64(at)
	if p == q {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM&16 != 0 {
		i = p
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		i = R
		goto k
	}
	d = 0
	goto a
L:
	r = 256
	goto e
k:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN&16 != 0 {
		j = q
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		j = S
		goto j
	}
	d = 0
	goto a
z:
	k = j + 8
	goto A
B:
	l = i + 8
	goto C
D:
	e = x
	goto E
F:
	if W != 0 {
		goto M
	}
	if e == 0 {
		goto b
	}
	aa = e
	C = k
	D = l
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	ab = aU - aV
	if ab != 0 {
		n = ab
		goto f
	}
	ac = 1
	ad = aa - ac
	if ad != 0 {
		aa = ad
		C = C + 2
		D = D + ac
		goto N
	}
	goto b
M:
	if e == 0 {
		goto b
	}
	X = e
	z = k
	A = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Y = aS - aT
	if Y != 0 {
		n = Y
		goto f
	}
	B = 1
	Z = X - B
	if Z != 0 {
		X = Z
		z = z + B
		A = A + B
		goto O
	}
	goto b
G:
	if e == 0 {
		goto b
	}
	ae = e
	E = k
	F = l
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = aW - aX
	if af != 0 {
		n = af
		goto f
	}
	ag = 1
	ah = ae - ag
	if ah != 0 {
		ae = ah
		E = E + ag
		F = F + 2
		goto P
	}
	goto b
x:
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = base.I64_reinterpret_f64(f)
	ay = ax & 9223372036854775807
	az = 9218868437227405312
	J = 0
	if base.B2i32(ax == int64(-9223372036854775807-1))|base.B2i32(ay == az)|base.B2i32(uint64(az) < uint64(ay))|base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == J)|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == J)|base.F64_ne(f, base.F64_trunc(f))) == J {
		goto Q
	}
	if base.F64_ne(f, f) != 0 {
		goto R
	}
	aG = f
S:
	*(*float64)(unsafe.Add(a, uint32(l2))) = aG
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto c
R:
	aG = math.Float64frombits(uint64(0x7ff8000000000000))
	goto S
q:
	an = 0
	m.StepsLeft = b - 1
	a2 = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if a2 == an {
		d = an
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(N) < 18446743536838639616)|base.B2i32(N&-4294967296 == -493921239040) != 0 {
		h = N
		goto h
	}
	goto r
s:
	O = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto v
t:
	aH = math.Float64frombits(uint64(0x7ff8000000000000))
	goto u
w:
	if uint64(u) < 18446743528248705024 {
		goto T
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(u))
U:
	if uint64(h) < 18446743528248705024 {
		goto V
	}
	w = base.F64_convert_i32_s(base.I32_wrap_i64(h))
W:
	if base.F64_ne(v, v)|base.F64_ne(w, w) != 0 {
		goto X
	}
	r = base.F64_lt(v, w) | 256
	goto e
T:
	v = base.F64_reinterpret_i64(u)
	goto U
V:
	w = base.F64_reinterpret_i64(h)
	goto W
X:
	r = 0
	goto e
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aH, c, aI, Q, aJ, aK, p, q, aL, R, i, aM, S, aN, aO int32
	var j, aP, T, k, aQ, U, l, x, y, e, V, W, X, z, A, aR int32
	var aS, Y, B, Z, aa, C, D, aT, aU, ab, ac, ad, ae, E, F, aV int32
	var aW, af, ag, ah, ai, G, H, aX, aY, aj, ak, al, n, am, aZ, I int32
	var a0, J, an, a1, a2, K, a3, r, a4, a5, a6, d int32
	var ao, ap, aq, ar, a7, o, s, as, at, au, a8, av, L, aw, ax, ay int64
	var t, az, N, aA, aB, aC, O, h, u, aD, aE int64
	var f, aF, g, aG, v, w float64
	P = 0
	aH = m.G0
	c = aH - 16
	m.G0 = c
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	ap = ao & -4294967296
	if ap != -498216206336 {
		goto m
	}
	m.StepsLeft = b - 1
	aI = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
n:
	d = 0
	goto a
j:
	d = 1
	goto a
g:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ar&-4294967296 == -498216206336 {
		goto o
	}
	o = ar
p:
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aK)
	s = o & -4294967296
	if s != -493921239040 {
		goto q
	}
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if a8<<32 != -489626271744 {
		goto c
	}
	m.StepsLeft = b - 1
	aN = Fn5389(m, l0, l2, l1, c+6)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto d
	}
	d = 0
	goto a
m:
	if ap != -541165879296 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aq&-4294967296 != -541165879296 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(base.I32_wrap_i64(aq) < base.I32_wrap_i64(ao)))
	goto j
o:
	Q = 0
	m.StepsLeft = b - 1
	aJ = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if aJ == Q {
		d = Q
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = a7
	goto p
d:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a6 = a4 & base.B2i32(a5 != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a6)
	goto j
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto d
c:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(t) < 18446743536838639616 {
		h = t
		goto h
	}
	az = t & -4294967296
	if az == -493921239040 {
		h = t
		goto h
	}
	if az == -498216206336 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	a2 = Fn1672(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto n
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aA = base.I64_reinterpret_f64(g)
	aB = aA & 9223372036854775807
	aC = 9218868437227405312
	K = 0
	if base.B2i32(aA == int64(-9223372036854775807-1))|base.B2i32(aB == aC)|base.B2i32(uint64(aC) < uint64(aB))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == K)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == K)|base.F64_ne(g, base.F64_trunc(g))) == K {
		goto t
	}
	if base.F64_ne(g, g) != 0 {
		goto u
	}
	aG = g
v:
	O = base.I64_reinterpret_f64(aG)
w:
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	h = O
h:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = -4294967296
	aE = -493921239040
	if base.B2i32(u&aD == aE)|base.B2i32(h&aD == aE) == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	a3 = Fn5389(m, l0, l2, l1, c+6)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto d
	}
	d = 0
	goto a
i:
	if base.B2i32(L == -493921239040)|I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	a0 = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto y
	}
	d = 0
	goto a
z:
	if s != -498216206336 {
		L = s
		I = P
		goto i
	}
	am = 0
	m.StepsLeft = b - 1
	aZ = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if aZ == am {
		d = am
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = av & -4294967296
	I = base.B2i32(uint64(av) < 18446743536838639616)
	goto i
k:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T&64 != 0 {
		goto A
	}
	k = aP
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&64 != 0 {
		goto C
	}
	l = aQ
D:
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(x) < uint32(y) {
		goto E
	}
	e = y
F:
	V = 1024
	W = T & V
	if U&V != 0 {
		goto G
	}
	if W != 0 {
		goto H
	}
	if e == 0 {
		goto b
	}
	ai = e
	G = k
	H = l
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aj = aX - aY
	if aj != 0 {
		n = aj
		goto f
	}
	ak = 2
	al = ai - 1
	if al != 0 {
		ai = al
		G = G + ak
		H = H + ak
		goto I
	}
b:
	n = y - x
f:
	r = int32(uint32(n)>>31) | 256
	goto e
J:
	if 18446743536838639616 <= uint64(o) {
		goto z
	}
	goto c
K:
	if uint64(o) < 18446743536838639616 {
		goto c
	}
	L = au
	I = P
	goto i
L:
	m.StepsLeft = b - 1
	aO = Fn5389(m, l0, l2, l1, c+6)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto d
	}
	d = 0
	goto a
q:
	if s != -489626271744 {
		goto J
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	at = as & -4294967296
	if at == -493921239040 {
		goto L
	}
	au = -489626271744
	if at != au {
		goto K
	}
	p = base.I32_wrap_i64(o)
	q = base.I32_wrap_i64(as)
	if p == q {
		goto M
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aL&16 != 0 {
		i = p
		goto l
	}
	m.StepsLeft = b - 1
	R = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		i = R
		goto l
	}
	d = 0
	goto a
M:
	r = 256
	goto e
l:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM&16 != 0 {
		j = q
		goto k
	}
	m.StepsLeft = b - 1
	S = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		j = S
		goto k
	}
	d = 0
	goto a
A:
	k = j + 8
	goto B
C:
	l = i + 8
	goto D
E:
	e = x
	goto F
G:
	if W != 0 {
		goto N
	}
	if e == 0 {
		goto b
	}
	aa = e
	C = k
	D = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	ab = aT - aU
	if ab != 0 {
		n = ab
		goto f
	}
	ac = 1
	ad = aa - ac
	if ad != 0 {
		aa = ad
		C = C + 2
		D = D + ac
		goto O
	}
	goto b
N:
	if e == 0 {
		goto b
	}
	X = e
	z = k
	A = l
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Y = aR - aS
	if Y != 0 {
		n = Y
		goto f
	}
	B = 1
	Z = X - B
	if Z != 0 {
		X = Z
		z = z + B
		A = A + B
		goto P
	}
	goto b
H:
	if e == 0 {
		goto b
	}
	ae = e
	E = k
	F = l
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = aV - aW
	if af != 0 {
		n = af
		goto f
	}
	ag = 1
	ah = ae - ag
	if ah != 0 {
		ae = ah
		E = E + ag
		F = F + 2
		goto Q
	}
	goto b
y:
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aw = base.I64_reinterpret_f64(f)
	ax = aw & 9223372036854775807
	ay = 9218868437227405312
	J = 0
	if base.B2i32(aw == int64(-9223372036854775807-1))|base.B2i32(ax == ay)|base.B2i32(uint64(ay) < uint64(ax))|base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == J)|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == J)|base.F64_ne(f, base.F64_trunc(f))) == J {
		goto R
	}
	if base.F64_ne(f, f) != 0 {
		goto S
	}
	aF = f
T:
	*(*float64)(unsafe.Add(a, uint32(l2))) = aF
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto c
S:
	aF = math.Float64frombits(uint64(0x7ff8000000000000))
	goto T
r:
	an = 0
	m.StepsLeft = b - 1
	a1 = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if a1 == an {
		d = an
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(N) < 18446743536838639616)|base.B2i32(N&-4294967296 == -493921239040) != 0 {
		h = N
		goto h
	}
	goto s
t:
	O = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto w
u:
	aG = math.Float64frombits(uint64(0x7ff8000000000000))
	goto v
x:
	if uint64(u) < 18446743528248705024 {
		goto U
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(u))
V:
	if uint64(h) < 18446743528248705024 {
		goto W
	}
	w = base.F64_convert_i32_s(base.I32_wrap_i64(h))
X:
	if base.F64_ne(v, v)|base.F64_ne(w, w) != 0 {
		goto Y
	}
	r = base.F64_lt(v, w) | 256
	goto e
U:
	v = base.F64_reinterpret_i64(u)
	goto V
W:
	w = base.F64_reinterpret_i64(h)
	goto X
Y:
	r = 0
	goto e
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aG, c, aH, aI, aJ, o, p, aK, Q, i, aL, R, aM, aN, j int32
	var aO, S, k, aP, T, l, x, y, e, U, V, W, z, A, aQ, aR int32
	var X, B, Y, Z, C, D, aS, aT, aa, ab, ac, ad, E, F, aU, aV int32
	var ae, af, ag, ah, G, H, aW, aX, ai, aj, ak, n, al, aY, I, aZ int32
	var J, am, a0, a1, K, a2, q, a3, an, a4, a5, d int32
	var ao, ap, aq, a6, r, s, ar, as, at, a7, au, L, av, aw, ax, t int64
	var ay, N, az, aA, aB, O, h, u, aC, aD int64
	var f, aE, g, aF, v, w float64
	P = 0
	aG = m.G0
	c = aG - 16
	m.G0 = c
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	ap = ao & -4294967296
	if ap != -498216206336 {
		goto m
	}
	m.StepsLeft = b - 1
	aH = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
g:
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if a6<<32 != -498216206336 {
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto j
	}
	d = 0
	goto a
m:
	if ap != -541165879296 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aq&-4294967296 != -541165879296 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(base.I32_wrap_i64(aq) <= base.I32_wrap_i64(ao)))
	d = 1
	goto a
j:
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aJ)
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = r & -4294967296
	if s != -493921239040 {
		goto n
	}
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if a7<<32 != -489626271744 {
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn5389(m, l0, l1, l2, c+6)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto d
	}
	d = 0
	goto a
o:
	d = 0
	goto a
d:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	an = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a5 = (a3 ^ an) & base.B2i32(a4 != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a5)
	d = an
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto d
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(t) < 18446743536838639616 {
		h = t
		goto h
	}
	ay = t & -4294967296
	if ay == -493921239040 {
		h = t
		goto h
	}
	if ay == -498216206336 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	a1 = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto o
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	az = base.I64_reinterpret_f64(g)
	aA = az & 9223372036854775807
	aB = 9218868437227405312
	K = 0
	if base.B2i32(az == int64(-9223372036854775807-1))|base.B2i32(aA == aB)|base.B2i32(uint64(aB) < uint64(aA))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == K)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == K)|base.F64_ne(g, base.F64_trunc(g))) == K {
		goto r
	}
	if base.F64_ne(g, g) != 0 {
		goto s
	}
	aF = g
t:
	O = base.I64_reinterpret_f64(aF)
u:
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
	h = O
h:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	aC = -4294967296
	aD = -493921239040
	if base.B2i32(u&aC == aD)|base.B2i32(h&aC == aD) == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	a2 = Fn5389(m, l0, l1, l2, c+6)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto d
	}
	d = 0
	goto a
i:
	if base.B2i32(L == -493921239040)|I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aZ = Fn1672(m, l0, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto w
	}
	d = 0
	goto a
x:
	if s != -498216206336 {
		L = s
		I = P
		goto i
	}
	al = 0
	m.StepsLeft = b - 1
	aY = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if aY == al {
		d = al
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	L = au & -4294967296
	I = base.B2i32(uint64(au) < 18446743536838639616)
	goto i
k:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S&64 != 0 {
		goto y
	}
	k = aO
z:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T&64 != 0 {
		goto A
	}
	l = aP
B:
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(x) < uint32(y) {
		goto C
	}
	e = y
D:
	U = 1024
	V = S & U
	if T&U != 0 {
		goto E
	}
	if V != 0 {
		goto F
	}
	if e == 0 {
		goto b
	}
	ah = e
	G = k
	H = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ai = aW - aX
	if ai != 0 {
		n = ai
		goto f
	}
	aj = 2
	ak = ah - 1
	if ak != 0 {
		ah = ak
		G = G + aj
		H = H + aj
		goto G
	}
b:
	n = y - x
f:
	q = int32(uint32(n)>>31) | 256
	goto e
H:
	if 18446743536838639616 <= uint64(r) {
		goto x
	}
	goto c
I:
	if uint64(r) < 18446743536838639616 {
		goto c
	}
	L = at
	I = P
	goto i
J:
	m.StepsLeft = b - 1
	aN = Fn5389(m, l0, l1, l2, c+6)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto d
	}
	d = 0
	goto a
n:
	if s != -489626271744 {
		goto H
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = ar & -4294967296
	if as == -493921239040 {
		goto J
	}
	at = -489626271744
	if as != at {
		goto I
	}
	o = base.I32_wrap_i64(r)
	p = base.I32_wrap_i64(ar)
	if o == p {
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aK&16 != 0 {
		i = o
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn5955(m, o, l0)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		i = Q
		goto l
	}
	d = 0
	goto a
K:
	q = 256
	goto e
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aL&16 != 0 {
		j = p
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		j = R
		goto k
	}
	d = 0
	goto a
y:
	k = j + 8
	goto z
A:
	l = i + 8
	goto B
C:
	e = x
	goto D
E:
	if V != 0 {
		goto L
	}
	if e == 0 {
		goto b
	}
	Z = e
	C = k
	D = l
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aa = aS - aT
	if aa != 0 {
		n = aa
		goto f
	}
	ab = 1
	ac = Z - ab
	if ac != 0 {
		Z = ac
		C = C + 2
		D = D + ab
		goto M
	}
	goto b
L:
	if e == 0 {
		goto b
	}
	W = e
	z = k
	A = l
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = aQ - aR
	if X != 0 {
		n = X
		goto f
	}
	B = 1
	Y = W - B
	if Y != 0 {
		W = Y
		z = z + B
		A = A + B
		goto N
	}
	goto b
F:
	if e == 0 {
		goto b
	}
	ad = e
	E = k
	F = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = aU - aV
	if ae != 0 {
		n = ae
		goto f
	}
	af = 1
	ag = ad - af
	if ag != 0 {
		ad = ag
		E = E + af
		F = F + 2
		goto O
	}
	goto b
w:
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = base.I64_reinterpret_f64(f)
	aw = av & 9223372036854775807
	ax = 9218868437227405312
	J = 0
	if base.B2i32(av == int64(-9223372036854775807-1))|base.B2i32(aw == ax)|base.B2i32(uint64(ax) < uint64(aw))|base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == J)|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == J)|base.F64_ne(f, base.F64_trunc(f))) == J {
		goto P
	}
	if base.F64_ne(f, f) != 0 {
		goto Q
	}
	aE = f
R:
	*(*float64)(unsafe.Add(a, uint32(l1))) = aE
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto c
Q:
	aE = math.Float64frombits(uint64(0x7ff8000000000000))
	goto R
p:
	am = 0
	m.StepsLeft = b - 1
	a0 = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if a0 == am {
		d = am
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(N) < 18446743536838639616)|base.B2i32(N&-4294967296 == -493921239040) != 0 {
		h = N
		goto h
	}
	goto q
r:
	O = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto u
s:
	aF = math.Float64frombits(uint64(0x7ff8000000000000))
	goto t
v:
	if uint64(u) < 18446743528248705024 {
		goto S
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(u))
T:
	if uint64(h) < 18446743528248705024 {
		goto U
	}
	w = base.F64_convert_i32_s(base.I32_wrap_i64(h))
V:
	if base.F64_ne(v, v)|base.F64_ne(w, w) != 0 {
		goto W
	}
	q = base.F64_lt(v, w) | 256
	goto e
S:
	v = base.F64_reinterpret_i64(u)
	goto T
U:
	w = base.F64_reinterpret_i64(h)
	goto V
W:
	q = 0
	goto e
}
func Fn5242(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, l, x, c, y, Y, z, A, e, B, Z, C, aa, f, ab, D int32
	var ac, b, ad, n, E, ae, o, F, p, af, ag, ah, q, ai, aj, g int32
	var ak, al, G, am, an, ao, h, ap, H, r, aq, ar, s, I, t, as int32
	var at, au, u, av, aw, i, ax, ay, J, az, j, aA, aB, K, aC, L int32
	var N, O, aD, aE, v, P, aF, Q, w, R, aG, S, aH, T, U, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, V, aR, aS, aT, aU, aV, aW, aX int32
	var aY, W int32
	var aZ, X, a0, a1 int64
	k = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = l0
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = x
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = 8
	*(*int64)(unsafe.Add(a, uint32(k-z))) = 4294967296
	A = 12
	e = k - A
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 48
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	B = k - 16
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	Z = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = e
	C = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+60))
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = B
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	D = ab + 72
	ac = m.G0
	b = ac - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ad + x
	n = l + z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if ae == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
b:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if ap&32 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H&3 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if r == 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+68)))
	if aq != 1 {
		goto a
	}
	ar = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+68)) = uint8(ar)
a:
	s = *(*int32)(unsafe.Add(a, uint32(f)+60))
	I = s & 3
	if 2 <= uint32(I) {
		goto f
	}
	u = s & -4
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if av&1 != 0 {
		goto g
	}
	i = u
h:
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if ax&1 != 0 {
		goto i
	}
	J = i
j:
	az = *(*int32)(unsafe.Add(a, uint32(J+32)))
	j = az
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 16
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aB = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	K = *(*int32)(unsafe.Add(a, uint32(j+52)))
	if K != 0 {
		goto k
	}
	L = 0
l:
	N = L + aB
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aD = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	m.StepsLeft = d - 1
	Fn4321(m, c, l2, 8590562, b)
	a = m.M
	d = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	if v == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)+1))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aF) <= uint32(P) {
		goto d
	}
	Q = v + 8
	if Q != 0 {
		goto m
	}
	w = 4
n:
	if w != 0 {
		goto o
	}
	R = 4
p:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(P<<2+R))))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 24
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b + S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	X = aZ & 4294967288
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(X)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X | -489626271744
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	T = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	U = b + 76
	m.StepsLeft = d - 1
	Fn4330(m, 8466312, c, f, l2, 0, U, T, U)
	a = m.M
	d = m.StepsLeft
	if O == 197 {
		goto q
	}
	m.StepsLeft = d - 1
	aQ = Fn5181(m, c, n, b+60, D)
	a = m.M
	d = m.StepsLeft
	V = aQ
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	m.G0 = b + 80
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(aY)+60)) = aa
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = -523986010112
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = d
	return -506806140916
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+60))
	F = o & 3
	if 2 <= uint32(F) {
		goto t
	}
	q = o & -4
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if ai&1 != 0 {
		goto u
	}
	g = q
v:
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if ak&1 != 0 {
		goto w
	}
	G = g
x:
	am = *(*int32)(unsafe.Add(a, uint32(G+32)))
	h = am
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if F == 3 {
		goto y
	}
	p = o & -4
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if ag&1 == af {
		h = p
		goto b
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	h = ah & -8
	goto b
u:
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	g = aj & -8
	goto v
w:
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	G = al & -8
	goto x
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if I == 3 {
		goto z
	}
	t = s & -4
	as = 0
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if at&1 == as {
		j = t
		goto c
	}
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	j = au & -8
	goto c
g:
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	i = aw & -8
	goto h
i:
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	J = ay & -8
	goto j
k:
	aC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = aC + 33
	goto l
m:
	w = Q
	goto n
o:
	R = w
	goto p
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + 12
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 48
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	m.StepsLeft = d - 1
	aL = Fn7012(m, c, b+28, b+16, D)
	a = m.M
	d = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	V = aL
	goto r
s:
	W = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a1 = *(*int64)(unsafe.Add(a, uint32(W)+72))
	*(*int64)(unsafe.Add(a, uint32(W)+72)) = -523986010112
	m.StepsLeft = d
	return a1
}
func Fn5286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, c, bu, C, bv, bw, bx, D, ah, by, bz, d, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, f, bA, bB, E, as, F, at, bC, au, bD int32
	var bE, bF, av, aw, G, ax, bG, bH, bI, bJ, i, H, bK, e, bL, bM int32
	var ay, az, aA, w, x, aB, aC, aD, aE, aF, I, y, z, aG, J, aH int32
	var bN, bO, aI, bP, r, aJ, aK, aL, aM, aN, aO, K, aP, L, aQ, aR int32
	var A, aS, N, aT, O, P, aU, bQ, bR, bS, s, aV, aW, Q, aX, R int32
	var aY, j, k, bT, aZ, t, a0, bU, S, a1, T, bV, bW, u, a2, a3 int32
	var a4, U, bX, V, W, l, a5, X, Y, bY, a6, a7, a8, a9, B, bZ int32
	var b0, v, ba, bb, bc, Z, b1, aa, ab, n, bd, ac, ad, b2, be, bf int32
	var b3, g, b4, b5 int32
	var o, ae, h, af, b6, b7, b8, b9, ca, cb, cc, cd, ce, bg, cf, cg int64
	var bh, ch, ci, bi, bj, bk, cj, ck, cl, ag, bl, bm, bn, bo, bp, bq int64
	var br int64
	var cm, p, bs, q float64
	bt = m.G0
	c = bt - 80
	m.G0 = c
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(bu-8)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx != 0 {
		goto n
	}
	D = 8637704
o:
	o = *(*int64)(unsafe.Add(a, uint32(D)))
	if o&-2147483648 == -541165879296 {
		goto p
	}
	ae = o & -4294967296
	if ae == -523986010112 {
		d = C
		h = 0
		goto e
	}
	if ae == -541165879296 {
		q = base.F64_convert_i32_s(base.I32_wrap_i64(o))
		goto c
	}
	if uint64(o) < 18446743528248705024 {
		goto q
	}
	if ae != -489626271744 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	if ah&2048 == 0 {
		goto f
	}
	q = base.F64_convert_i32_u(int32(uint32(ah) >> 16))
c:
	if base.F64_lt(q, float64(0))|base.F64_ge(q, float64(9.007199254740992e+15)) == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	g = 0
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	m.G0 = c + 80
	m.StepsLeft = b
	return g
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619844
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613530
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = *(*int64)(unsafe.Add(a, uint32(d+40)))
	if base.B2i32(af&8 == 0) == 0 {
		goto w
	}
	if base.B2i32(af&64 == 0) == 0 {
		goto x
	}
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(d+48))))
	if uint64(b6) < uint64(h) {
		goto y
	}
	if af&7 == 4 {
		goto z
	}
	av = d + 24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	G = base.I32_wrap_i64(h)
	if uint32(aw) <= uint32(G) {
		goto g
	}
	ax = aw - G
	if ax == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	base.MemoryFill(m, bG+G, int32(0), ax)
g:
	*(*int64)(unsafe.Add(a, uint32(av))) = h
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	i = bJ + 104
	H = 0
	bK = m.G0
	e = bK - 16
	m.G0 = e
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bL == H {
		t = H
		goto h
	}
	if d != 0 {
		goto A
	}
	w = -2
B:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aB = base.I32_wrap_i64(bh) & 255
	aC = 32 - aB
	aD = int32(1) << (uint(aC) % 32)
	if x != 0 {
		goto C
	}
	aE = 0
D:
	aF = 2
	I = int32(uint32(w) >> (uint(aB) % 32))
	y = x + aE<<(uint(aF)%32) + I*28
	z = x + I<<(uint(aF)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG == 0 {
		j = y
		k = z
		goto b
	}
	if w == aG&-2 {
		goto E
	}
	r = x
	aJ = aC
	aK = aD
	bj = bh
F:
	if r != 0 {
		goto G
	}
	aL = 0
H:
	aM = 2
	aN = -1
	aO = int32(int64(aN<<(uint(aJ)%32)) ^ int64(aN))
	K = aO & (I + 1)
	aP = r + aL<<(uint(aM)%32) + K*28
	L = r + K<<(uint(aM)%32)
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if aQ == 0 {
		j = aP
		k = L
		goto b
	}
	aR = r
	A = aP
	aS = K
	N = 2
	aT = aQ
	O = L
	bk = bj
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aT&-2 {
		goto J
	}
	s = aR
	ag = bk
K:
	if s != 0 {
		goto L
	}
	aV = 0
M:
	aW = 2
	Q = (aS + N) & aO
	aX = s + aV<<(uint(aW)%32) + Q*28
	R = s + Q<<(uint(aW)%32)
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if aY != 0 {
		aR = s
		A = aX
		aS = Q
		N = N + 1
		aT = aY
		O = R
		bk = ag
		goto I
	}
	j = aX
	k = R
b:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 < uint32(bT) {
		goto N
	}
	aZ = 0
O:
	t = aZ
h:
	m.G0 = e + 16
	if t == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a0 == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = bU
	a1 = a0 << 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	u = *(*int32)(unsafe.Add(a, uint32(bW)))
	if base.B2i32(uint32(u) < 25493792)|base.B2i32(25494656 <= uint32(u)) == 0 {
		goto Q
	}
	V = 1
R:
	W = 16
	l = T + W
	bl = *(*int64)(unsafe.Add(a, uint32(l)))
	if bl&-4294967296 == -515396075520 {
		goto S
	}
	a5 = base.I32_wrap_i64(bl) + W
T:
	X = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(T - -64)))
	Y = base.I32_wrap_i64(bm)
	if uint32(X) < uint32(Y) {
		goto U
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if bY != 0 {
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if uint32(Y+V*a6) <= uint32(X) {
		a7 = a6
		goto j
	}
U:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bn
W:
	a8 = 4
	a9 = a1 - a8
	if a9 != 0 {
		S = S + a8
		a1 = a9
		goto P
	}
i:
	bo = *(*int64)(unsafe.Add(a, uint32(d+32)))
	if bo&-4294967296 != -498216206336 {
		goto d
	}
	B = base.I32_wrap_i64(bo)
	if B == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	if base.B2i32(uint32(v) < 25493792)|base.B2i32(25494656 <= uint32(v)) == 0 {
		goto X
	}
	aa = 1
Y:
	ab = 16
	n = B + ab
	bp = *(*int64)(unsafe.Add(a, uint32(n)))
	if bp&-4294967296 == -515396075520 {
		goto Z
	}
	bd = base.I32_wrap_i64(bp) + ab
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(B - -64)))
	ad = base.I32_wrap_i64(bq)
	if uint32(ac) < uint32(ad) {
		goto ab
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if b2 != 0 {
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if uint32(ad+aa*be) <= uint32(ac) {
		bf = be
		goto k
	}
ab:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = br
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b3-16))) = -523986010112
	g = 1
	goto a
n:
	D = bw
	goto o
p:
	d = C
	h = o & 2147483647
	goto e
r:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d = bz
	h = base.I64_trunc_sat_f64_u(q)
	goto e
q:
	p = base.F64_reinterpret_i64(o)
ad:
	if base.F64_eq(p, float64(0)) != 0 {
		q = float64(0)
		goto c
	}
	if base.F64_eq(p, p) != 0 {
		goto ae
	}
	bs = float64(0)
af:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		q = bs
		goto c
	}
	q = base.F64_add(base.F64_trunc(p), float64(0))
	goto c
f:
	m.StepsLeft = b - 1
	by = Fn1672(m, l0, D, c+40)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto s
	}
	cm = *(*float64)(unsafe.Add(a, uint32(c)+40))
	p = cm
	goto ad
ae:
	bs = p
	goto af
w:
	ai = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 602, ai, 1)
	a = m.M
	b = m.StepsLeft
	g = ai
	goto a
x:
	aj = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 604, aj, 1)
	a = m.M
	b = m.StepsLeft
	g = aj
	goto a
y:
	ak = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 625, ak, 1)
	a = m.M
	b = m.StepsLeft
	g = ak
	goto a
z:
	if base.B2i32(h&65535 == 0) == 0 {
		goto ag
	}
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(d+24))))
	if uint64(h) < uint64(b7) {
		goto ah
	}
	an = base.I32_wrap_i64(h)
	ao = -1
	ap = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap-52)))
	ar = aq & 255
	if an&int32(int64(ao<<(uint(ar)%32))^int64(ao)) != 0 {
		goto v
	}
	f = c + 40
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	E = *(*int32)(unsafe.Add(a, uint32(bB)))
	as = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == as)&base.B2i32(E != 25454056) == as {
		goto ai
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = at
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cc = *(*int64)(unsafe.Add(a, uint32(au)+72))
	*(*int64)(unsafe.Add(a, uint32(f))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(au)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cd
aj:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if bD == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ce = *(*int64)(unsafe.Add(a, uint32(bE+40)))
	if ce&7 != 4 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	bg = base.I64_extend_i32_u(int32(uint32(an) >> (uint(ar) % 32)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bg
	cf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cf
	m.StepsLeft = b - 1
	bF = Fn5287(m, c+8, c+76, l0)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto ak
	}
	goto d
ag:
	al = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 426, al, 1)
	a = m.M
	b = m.StepsLeft
	g = al
	goto a
ah:
	am = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 427, am, 1)
	a = m.M
	b = m.StepsLeft
	g = am
	goto a
al:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	b8 = *(*int64)(unsafe.Add(a, uint32(d+40)))
	if b8&7 != 4 {
		goto al
	}
	F = ap - 32
	b9 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cb
	goto aj
ak:
	g = 0
	goto a
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	bM = Fn1424(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		t = H
		goto h
	}
	ay = -2
	cg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	az = base.I32_wrap_i64(cg) * -1640531527
	if uint32(az) <= 1 {
		goto ao
	}
	aA = az & ay
ap:
	w = aA
	goto B
ao:
	aA = ay
	goto ap
C:
	aE = aD
	goto D
E:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if J == d {
		j = y
		k = z
		goto b
	}
	aH = 0
	if base.B2i32(d == aH)|base.B2i32(J == aH) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bN = Fn1424(m, J, e)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto l
	}
	ch = *(*int64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bO = Fn1423(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto an
	}
	ci = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if ch == ci {
		j = y
		k = z
		goto b
	}
l:
	bi = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aI = 32 - base.I32_wrap_i64(bi)&255
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = bP
	aJ = aI
	aK = int32(1) << (uint(aI) % 32)
	bj = bi
	goto F
G:
	aL = aK
	goto H
J:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P == d {
		j = A
		k = O
		goto b
	}
	aU = 0
	if base.B2i32(d == aU)|base.B2i32(P == aU) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bQ = Fn1424(m, P, e)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bR = Fn1423(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto am
	}
	ck = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if cj == ck {
		j = A
		k = O
		goto b
	}
m:
	cl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = bS
	ag = cl
	goto K
L:
	aV = int32(1) << (uint(32-base.I32_wrap_i64(ag)&255) % 32)
	goto M
N:
	aZ = j + 4
	goto O
j:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bm & 4294967295
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(a7)
	goto W
aq:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a2 = 25494368
	if uint32(u) < uint32(a2) {
		goto ar
	}
	a3 = a2
as:
	if uint32(u) < 25494080 {
		goto at
	}
	a4 = a3
au:
	U = base.I32_div_s(u-a4, int32(24))
	if base.B2i32(14 < uint32(U))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(U)%32))&1 == 0) != 0 {
		goto aq
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[45])))
	V = bX
	goto R
ar:
	a3 = 25494080
	goto as
at:
	a4 = 25493792
	goto au
S:
	a5 = W
	goto T
V:
	a7 = int32(uint32(X-Y) >> (uint(base.I32_ctz(V)) % 32))
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bq & 4294967295
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(bf)
	goto d
av:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ba = 25494368
	if uint32(v) < uint32(ba) {
		goto aw
	}
	bb = ba
ax:
	if uint32(v) < 25494080 {
		goto ay
	}
	bc = bb
az:
	Z = base.I32_div_s(v-bc, int32(24))
	if base.B2i32(14 < uint32(Z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(Z)%32))&1 == 0) != 0 {
		goto av
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[45])))
	aa = b1
	goto Y
aw:
	bb = 25494080
	goto ax
ay:
	bc = 25493792
	goto az
Z:
	bd = ab
	goto aa
ac:
	bf = int32(uint32(ac-ad) >> (uint(base.I32_ctz(aa)) % 32))
	goto k
}
func Fn6053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aW, j, e, aX, aY, aZ, r, K, L, N, s, a0, a1, k, a2 int32
	var a3, t, O, P, Q, u, c, a4, a5, f, R, a6, a7, v, a8, S int32
	var T, a9, ba, U, w, V, bb, bc, bd, l, W, X, Y, n, Z, aa int32
	var ab, ac, ad, ae, x, af, ag, ah, ai, be, o, y, aj, bf, z, ak int32
	var bg, al, am, an, bh, A, ao, bi, ap, aq, bj, B, ar, as, at, p int32
	var au, bk, C, av, bl, aw, ax, D, ay, bm, az, E, bn, aA, aB, F int32
	var bo, g, aC, bp, aD, G, bq, H, aE, q, aF, br, I, aG, bs, aH int32
	var aI, aJ, bt, J, aK, bu, aL, aM, bv, h, aN, bw, d int32
	var bx, aO, aP, by, aQ, aR, aS, aT, aU, aV int64
	i = 0
	aW = m.G0
	j = aW - 16
	m.G0 = j
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(l1+20))))
	if bx<<32 == -498216206336 {
		d = i
		goto a
	}
	e = l1 + 16
	aX = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if aX == 0 {
		goto j
	}
	aP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aP&-4294967296 != -523986010112 {
		goto k
	}
	k = 0
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	if k == 0 {
		d = i
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = 25494368
	if uint32(t) < uint32(O) {
		goto m
	}
	P = O
n:
	if uint32(t) < 25494080 {
		goto o
	}
	Q = P
p:
	u = base.I32_div_s(t-Q, int32(24))
	if base.B2i32(14 < uint32(u))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(u)%32))&1 == 0) != 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[46])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	f = a4 * a5
	by = int64(*(*uint32)(unsafe.Add(a, uint32(l1+20))))
	if by<<32 == -498216206336 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if aQ&-4294967296 != -523986010112 {
		goto s
	}
t:
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ag = bc
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+5))))
	if uint32(ah) <= 16 {
		ai = ah
		goto d
	}
	o = 27
b:
	y = o & 255
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if aj != 0 {
		goto v
	}
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if an == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	A = bh
	ao = an << 2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(k-bi) <= 1048575 {
		goto f
	}
	ap = 4
	aq = ao - ap
	if aq != 0 {
		A = A + ap
		ao = aq
		goto x
	}
e:
	aD = 0
	G = (f + 7) & -8
	m.StepsLeft = b - 1
	bq = Fn3699(m, c+5824, j+12, l0, G, G)
	a = m.M
	b = m.StepsLeft
	if bq == aD {
		d = aD
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = base.I64_extend_i32_u(H)
	aV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aE = base.I32_wrap_i64(aV)
	if aV&-4294967296 != -523986010112 {
		goto y
	}
	q = 0
z:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if aF != 0 {
		goto A
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if aJ == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	J = bt
	aK = aJ << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(q-bu) <= 1048575 {
		goto g
	}
	aL = 4
	aM = aK - aL
	if aM != 0 {
		J = J + aL
		aK = aM
		goto C
	}
c:
	d = G
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
D:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if base.B2i32(aO&-4294967296 == -523986010112)|base.B2i32(base.I32_wrap_i64(aO) != l1+48) != 0 {
		d = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	K = 25494368
	if uint32(r) < uint32(K) {
		goto F
	}
	L = K
G:
	if uint32(r) < 25494080 {
		goto H
	}
	N = L
I:
	s = base.I32_div_s(r-N, int32(24))
	if base.B2i32(14 < uint32(s))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(s)%32))&1 == 0) != 0 {
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[46])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 96 < uint32(a0*a1) {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l0 + 48
	d = i
	goto a
F:
	L = 25494080
	goto G
H:
	N = 25493792
	goto I
k:
	k = base.I32_wrap_i64(aP)
	goto l
m:
	P = 25494080
	goto n
o:
	Q = 25493792
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>6)&31)+uint32(_consts[50]))))
	v = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(a8)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T == v {
		w = v
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if a9 == 0 {
		w = v
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	if ba&128 != 0 {
		goto J
	}
	U = 1
K:
	w = U
h:
	o = w + a7
	goto b
J:
	U = 2
	goto K
d:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[50]))))
	o = be + 2
	goto b
L:
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	W = 25494368
	if uint32(l) < uint32(W) {
		goto M
	}
	X = W
N:
	if uint32(l) < 25494080 {
		goto O
	}
	Y = X
P:
	n = base.I32_div_s(l-Y, int32(24))
	Z = 0
	aa = base.B2i32(int32(base.Ui32(int32(28671))>>(uint(n)%32))&1 == Z)
	if base.B2i32(14 < uint32(n))|aa == Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.I32_wrap_i64(aQ) == l1+48 {
		goto L
	}
	goto t
R:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
M:
	X = 25494080
	goto N
O:
	Y = 25493792
	goto P
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+16)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[46])))
	if 96 < uint32(ab*ac) {
		ag = l
		goto u
	}
	if base.B2i32(14 < uint32(n))|aa != 0 {
		goto R
	}
	ad = 1
	ae = ab * ac
	if uint32(ae) <= uint32(ad) {
		goto S
	}
	x = ae
T:
	af = (0-x)&7 + x
	if 103 < uint32(af) {
		o = 27
		goto b
	}
	ai = int32(uint32(af)>>3) + 4
	goto d
S:
	x = ad
	goto T
f:
	if base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(y)%32))&1 == 0)|base.B2i32(28 <= uint32(y)) != 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[51])))
	if uint32(bj) < uint32(f+48) {
		goto e
	}
	B = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(B))) = l0 + 48
	if f != 0 {
		goto U
	}
V:
	aT = *(*int64)(unsafe.Add(a, uint32(B)))
	aU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	at = base.I32_wrap_i64(aU)
	if aU&-4294967296 != -523986010112 {
		goto W
	}
	p = 0
X:
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if au != 0 {
		goto Y
	}
Z:
	D = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if ay == D {
		d = D
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	az = ay << 2
	E = bm
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(p-bn) <= 1048575 {
		goto i
	}
	aA = 4
	aB = az - aA
	if aB != 0 {
		az = aB
		E = E + aA
		goto aa
	}
	d = D
	goto a
v:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	z = bf
	ak = aj << 2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(k-bg) <= 1048575 {
		goto f
	}
	al = 4
	am = ak - al
	if am != 0 {
		z = z + al
		ak = am
		goto ab
	}
	goto w
U:
	aR = *(*int64)(unsafe.Add(a, uint32(B)))
	if aR&-4294967296 != -523986010112 {
		goto ac
	}
	ar = 0
ad:
	aS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aS&-4294967296 != -523986010112 {
		goto ae
	}
	as = 0
af:
	base.MemoryCopy(m, ar, as, f)
	goto V
ac:
	ar = base.I32_wrap_i64(aR)
	goto ad
ae:
	as = base.I32_wrap_i64(aS)
	goto af
W:
	p = at
	goto X
i:
	if aT&-4294967296 != -523986010112 {
		goto ag
	}
	F = 0
ah:
	if 4 <= uint32(f) {
		goto ai
	}
	bo = m.G0
	g = bo - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	aC = g + 12
	m.StepsLeft = b - 1
	bp = Fn3688(m, c+6600, aC, aC, g+8)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto aj
	}
	m.G0 = g + 16
	d = 0
	goto a
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	C = bk
	av = au << 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(p-bl) <= 1048575 {
		goto i
	}
	aw = 4
	ax = av - aw
	if ax != 0 {
		C = C + aw
		av = ax
		goto ak
	}
	goto Z
ag:
	F = base.I32_wrap_i64(aT)
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	d = 0
	goto a
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8458847)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	q = aE
	goto z
g:
	if 4 <= uint32(f) {
		goto al
	}
	bv = m.G0
	h = bv - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	aN = h + 12
	m.StepsLeft = b - 1
	bw = Fn3688(m, c+6600, aN, aN, h+8)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto am
	}
	m.G0 = h + 16
	goto c
A:
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	I = br
	aG = aF << 2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(q-bs) <= 1048575 {
		goto g
	}
	aH = 4
	aI = aG - aH
	if aI != 0 {
		I = I + aH
		aG = aI
		goto an
	}
	goto B
al:
	*(*int32)(unsafe.Add(a, uint32(aE))) = H
	goto c
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8458847)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var K, bF, b, bG, bH, bI, f, ad, h, bJ, bK, ae, bL, bM, bN, bO int32
	var l, af, bP, bQ, ag, bR, bS, bT, bU, bV, bW, bX, bY, bZ, r, ah int32
	var ai, aj, L, b0, ak, b1, o, b2, al, am, A, b3, b4, B, N, an int32
	var s, O, ao, ap, aq, ar, P, as, p, at, C, t, D, b5, E, Q int32
	var au, av, aw, d, R, b6, b7, c, b8, b9, ax, S, ca, cb, cc, ay int32
	var cd, ce, T, cf, az, aA, aB, aC, cg, ch, U, ci, aD, aE, aF, aG int32
	var cj, ck, V, cl, aH, aI, aJ, W, cm, aK, aL, aM, aN, cn, co, F int32
	var cp, aO, aP, aQ, cq, aR, aS, aT, aU, cr, cs, X, ct, aV, aW, aX int32
	var G, cu, aY, aZ, a0, cv, a1, a2, a3, a4, cw, cx, u, cy, a5, a6 int32
	var a7, cz, a8, a9, ba, cA, bb, bc, bd, be, cB, cC, i, bf, cD, cE int32
	var cF, cG, bg, bh, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, H, Y int32
	var cR, v, w, Z, bi, bj, bk, bl, aa, bm, I, cS, cT, cU, ab, g int32
	var bn, q, cV, cW, bo, cX, cY, cZ, c0, n, bp, c1, c2, bq, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, x, br, bs, bt, ac, dc, bu, dd, bv int32
	var de, df, dg, bw, bx, dh, di, dj, dk, y, dl, dm, by int32
	var bz, bA, k, J, bB, dn, j, z, bC, bD, bE int64
	var do float64
	K = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if bI&16 == K {
		t = K
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ad != 0 {
		o = ad
		goto d
	}
	h = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-16))))
	if bK&8 != 0 {
		l = h
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bz&-4294967296 == -515396075520 {
		l = h
		goto b
	}
	ae = base.I32_wrap_i64(bz)
	if ae == 0 {
		l = h
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(bA&8 == 0) == 0 {
		goto p
	}
	if bA&16 == 0 {
		l = h
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bL != 0 {
		l = h
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bM != 0 {
		l = h
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bN != 0 {
		l = 1
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = base.B2i32(bO != 0)
b:
	af = l
q:
	if af != 0 {
		o = h
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP-16))))
	if bQ&8 == 0 {
		o = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT != 25489056 {
		o = h
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bU == 0 {
		o = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+8))))
	bX = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto r
	}
	ah = 25494368
	if uint32(r) < uint32(ah) {
		goto s
	}
	ai = ah
t:
	if uint32(r) < 25494080 {
		goto u
	}
	aj = ai
v:
	L = base.I32_div_s(r-aj, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[45])))
	ak = b0
x:
	b1 = base.I32_div_u_s(bW-bX, ak)
	o = b1
d:
	if base.B2i32(uint32(o-l4) < uint32(l3))|base.B2i32(uint32(o) < uint32(l4)) != 0 {
		t = K
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al-12)))
	if uint32(l3) < uint32(am) {
		goto y
	}
	A = am
z:
	if A == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+40)))
	B = 0
	N = al
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	k = *(*int64)(unsafe.Add(a, uint32(N)))
	J = k & -4294967296
	if 18446743536838639616 <= uint64(k) {
		goto C
	}
	if J == -541165879296 {
		goto D
	}
	an = 0
	if 18446743528248705023 < uint64(k) {
		p = an
		goto e
	}
	s = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(s) < 1023)|base.B2i32(1082 < uint32(s)) != 0 {
		p = an
		goto e
	}
	O = (s - 1023) & 65535
	ao = 52
	if 1076 <= uint32(s) {
		goto E
	}
	bB = int64(uint64(k) >> (uint(base.I64_extend_i32_u(ao-O)) % 64))
F:
	ap = base.I32_wrap_i64(bB)
	aq = 1
	ar = aq << (uint(O) % 32)
	if uint32(s) < 1031 {
		goto G
	}
	P = ap
H:
	if k < 0 {
		goto I
	}
	as = P
J:
	p = as
e:
	*(*uint8)(unsafe.Add(a, uint32(B+(b4+l4)))) = uint8(p)
	at = B + 1
	if A != at {
		B = at
		N = N + 8
		goto B
	}
	C = A
k:
	if l3 == C {
		by = 1
		goto K
	}
	t = C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	D = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	if uint32(l3) <= uint32(t) {
		goto L
	}
	E = b + 16
	Q = l0 + 48
	au = 1
	av = b + 52
	aw = b + 32
	d = t
	R = t<<(uint(au)%32) | au
M:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	if 0 <= d {
		goto N
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto O
	}
	if uint32(d) <= 99999999 {
		goto P
	}
	X = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto Q
	}
	u = 1
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cy)
	a5 = d - X*100000000
	a6 = 1000000
	a7 = base.I32_div_u_s(a5, a6)
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cz)
	a8 = a5 - a7*a6
	a9 = 10000
	ba = base.I32_div_u_s(a8, a9)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cA)
	bb = a8 - ba*a9
	bc = 65535
	bd = 100
	be = base.I32_div_u_s(bb&bc, bd)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(be<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32((bb-be*bd)&bc<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cC)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bf = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bf == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
S:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if bg != 0 {
		goto T
	}
U:
	m.StepsLeft = e - 1
	cH = Fn6978(m, l0, l2, aw, av, E)
	a = m.M
	e = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	if cH != 0 {
		goto l
	}
	y = 0
g:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	by = y
K:
	m.G0 = b + 80
	m.StepsLeft = e
	return by
p:
	af = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ak = 1
	goto x
s:
	ai = 25494080
	goto t
u:
	aj = 25493792
	goto v
y:
	A = l3
	goto z
A:
	C = 0
	goto k
C:
	if base.B2i32(J == -532575944704)|base.B2i32(J == -523986010112) != 0 {
		p = 0
		goto e
	}
	if J != -515396075520 {
		C = B
		goto k
	}
	p = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto e
D:
	p = base.I32_wrap_i64(k)
	goto e
E:
	bB = k << (uint(base.I64_extend_i32_u(O-ao)) % 64)
	goto F
G:
	P = int32(int64(ap&(ar-aq)) + int64(ar))
	goto H
I:
	as = 0 - P
	goto J
L:
	y = 1
	goto g
m:
	y = 0
	goto g
R:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto S
O:
	if uint32(d) <= 9999 {
		goto V
	}
	T = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto W
	}
	U = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ci)
	aD = d - T*10000
	aE = 65535
	aF = 100
	aG = base.I32_div_u_s(aD&aE, aF)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(U)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32((aD-aG*aF)&aE<<(uint(U)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ck)
	i = b + 76
	goto a
V:
	if uint32(d) <= 99 {
		goto X
	}
	ax = d & 65535
	S = base.I32_div_u_s(ax, int32(100))
	if uint32(d) <= 999 {
		goto Y
	}
	ay = 1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(ay)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32((d-S*100)&65535<<(uint(ay)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ce)
	i = b + 74
	goto a
X:
	if !(uint32(d) <= 9) {
		b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b9)
		i = b + 72
		goto a
	}
	b8 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b8)
	i = b + 71
	goto a
Y:
	ca = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ca)
	cb = base.I32_rem_u_s(ax, int32(100))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb<<1)+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cc)
	i = b + 73
	goto a
W:
	cf = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cf)
	az = base.I32_rem_u_s(d, int32(10000))
	aA = 100
	aB = base.I32_div_u_s(az, aA)
	aC = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<(uint(aC)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32((az-aB*aA)&65535<<(uint(aC)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ch)
	i = b + 75
	goto a
P:
	V = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		F = 1
		cp = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cp)
		aO = d - V*1000000
		aP = 10000
		aQ = base.I32_div_u_s(aO, aP)
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cq)
		aR = aO - aQ*aP
		aS = 65535
		aT = 100
		aU = base.I32_div_u_s(aR&aS, aT)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cr)
		cs = int32(*(*uint16)(unsafe.Add(a, uint32((aR-aU*aT)&aS<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cs)
		i = b + 78
		goto a
	}
	cl = V + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
	aH = base.I32_rem_u_s(d, int32(1000000))
	aI = 10000
	aJ = base.I32_div_u_s(aH, aI)
	W = 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(W)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cm)
	aK = aH - aJ*aI
	aL = 65535
	aM = 100
	aN = base.I32_div_u_s(aK&aL, aM)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<(uint(W)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32((aK-aN*aM)&aL<<(uint(W)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(co)
	i = b + 77
	goto a
Q:
	ct = X | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ct)
	aV = base.I32_rem_u_s(d, int32(100000000))
	aW = 1000000
	aX = base.I32_div_u_s(aV, aW)
	G = 1
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cu)
	aY = aV - aX*aW
	aZ = 10000
	a0 = base.I32_div_u_s(aY, aZ)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cv)
	a1 = aY - a0*aZ
	a2 = 65535
	a3 = 100
	a4 = base.I32_div_u_s(a1&a2, a3)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32((a1-a4*a3)&a2<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cx)
	i = b + 79
	goto a
l:
	H = b + 24
	Y = 0
	cR = m.G0
	v = cR - 16
	m.G0 = v
	j = *(*int64)(unsafe.Add(a, uint32(E)))
	z = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto Z
	}
	if z == -541165879296 {
		goto aa
	}
	if 18446743528248705023 < uint64(j) {
		I = Y
		goto h
	}
	w = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(w) < 1023)|base.B2i32(1082 < uint32(w)) != 0 {
		I = Y
		goto h
	}
	Z = (w - 1023) & 65535
	bi = 52
	if 1076 <= uint32(w) {
		goto ab
	}
	bC = int64(uint64(j) >> (uint(base.I64_extend_i32_u(bi-Z)) % 64))
ac:
	bj = base.I32_wrap_i64(bC)
	bk = 1
	bl = bk << (uint(Z) % 32)
	if uint32(w) < 1031 {
		goto ad
	}
	aa = bj
ae:
	if j < 0 {
		goto af
	}
	bm = aa
ag:
	I = bm
h:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
i:
	ab = 1
n:
	m.G0 = v + 16
	if ab == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bn != 0 {
		goto ah
	}
	q = 0
	cV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV-16))))
	if cW&8 != 0 {
		n = q
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bD&-4294967296 == -515396075520 {
		n = q
		goto c
	}
	bo = base.I32_wrap_i64(bD)
	if bo == 0 {
		n = q
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(bo+40)))
	if base.B2i32(bE&8 == 0) == 0 {
		goto ai
	}
	if bE&16 == 0 {
		n = q
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cX != 0 {
		n = q
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cY != 0 {
		n = q
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if cZ != 0 {
		n = 1
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	n = base.B2i32(c0 != 0)
c:
	bp = n
aj:
	if bp != 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1-16))))
	if c2&8 == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 != 25489056 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c6 == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+8))))
	c9 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	x = *(*int32)(unsafe.Add(a, uint32(db)))
	if base.B2i32(uint32(x) < 25493792)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto ak
	}
	br = 25494368
	if uint32(x) < uint32(br) {
		goto al
	}
	bs = br
am:
	if uint32(x) < 25494080 {
		goto an
	}
	bt = bs
ao:
	ac = base.I32_div_s(x-bt, int32(24))
	if base.B2i32(14 < uint32(ac))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ac)%32))&1 == 0) != 0 {
		goto ap
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[45])))
	bu = dc
aq:
	dd = base.I32_div_u_s(c8-c9, bu)
	bv = dd
ar:
	if uint32(bv) <= uint32(l4+d) {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(de+40)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(df+l4+d))) = uint8(dg)
f:
	bw = 1
	bx = d + bw
	if l3 != bx {
		d = bx
		R = R + 2
		goto M
	}
	y = bw
	goto g
as:
	m.StepsLeft = e - 1
	cM = m.T0[bh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aw, av, E)
	a = m.M
	e = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cM != 0 {
		goto l
	}
	y = 0
	goto g
T:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if bh != 0 {
		goto as
	}
	goto U
at:
	if z == -489626271744 {
		goto au
	}
	m.StepsLeft = e - 1
	cT = Fn1672(m, l0, E, v+8)
	a = m.M
	e = m.StepsLeft
	if cT != 0 {
		goto o
	}
	ab = 0
	goto n
Z:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		I = Y
		goto h
	}
	if z != -515396075520 {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(base.B2i32(base.I32_wrap_i64(j) != 0))
	goto i
aa:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(j)
	goto i
ab:
	bC = j << (uint(base.I64_extend_i32_u(Z-bi)) % 64)
	goto ac
ad:
	aa = int32(int64(bj&(bl-bk)) + int64(bl))
	goto ae
af:
	bm = 0 - aa
	goto ag
o:
	do = *(*float64)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = e - 1
	cU = Fn5863(m, do)
	a = m.M
	e = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cU)
	goto i
au:
	m.StepsLeft = e - 1
	cS = Fn1806(m, l0, base.I32_wrap_i64(j), v+8)
	a = m.M
	e = m.StepsLeft
	if cS != 0 {
		goto o
	}
	ab = 0
	goto n
ah:
	bv = bn
	goto ar
ai:
	bp = 1
	goto aj
ap:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bu = 1
	goto aq
al:
	bs = 25494080
	goto am
an:
	bt = 25493792
	goto ao
}
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var K, bF, b, bG, bH, bI, f, ad, h, bJ, bK, ae, bL, bM, bN, bO int32
	var l, af, bP, bQ, ag, bR, bS, bT, bU, bV, bW, bX, bY, bZ, r, ah int32
	var ai, aj, L, b0, ak, b1, o, b2, al, am, A, b3, b4, B, N, an int32
	var s, O, ao, ap, aq, ar, P, as, p, at, C, t, D, b5, E, Q int32
	var au, av, aw, d, R, b6, b7, c, b8, b9, ax, S, ca, cb, cc, ay int32
	var cd, ce, T, cf, az, aA, aB, aC, cg, ch, U, ci, aD, aE, aF, aG int32
	var cj, ck, V, cl, aH, aI, aJ, W, cm, aK, aL, aM, aN, cn, co, F int32
	var cp, aO, aP, aQ, cq, aR, aS, aT, aU, cr, cs, X, ct, aV, aW, aX int32
	var G, cu, aY, aZ, a0, cv, a1, a2, a3, a4, cw, cx, u, cy, a5, a6 int32
	var a7, cz, a8, a9, ba, cA, bb, bc, bd, be, cB, cC, i, bf, cD, cE int32
	var cF, cG, bg, bh, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, H, Y int32
	var cR, v, w, Z, bi, bj, bk, bl, aa, bm, I, cS, cT, cU, ab, g int32
	var bn, q, cV, cW, bo, cX, cY, cZ, c0, n, bp, c1, c2, bq, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, x, br, bs, bt, ac, dc, bu, dd, bv int32
	var de, df, dg, bw, bx, dh, di, dj, dk, y, dl, dm, by int32
	var bz, bA, k, J, bB, dn, j, z, bC, bD, bE int64
	var do float64
	K = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if bI&16 == K {
		t = K
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ad != 0 {
		o = ad
		goto d
	}
	h = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-16))))
	if bK&8 != 0 {
		l = h
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bz&-4294967296 == -515396075520 {
		l = h
		goto b
	}
	ae = base.I32_wrap_i64(bz)
	if ae == 0 {
		l = h
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(bA&8 == 0) == 0 {
		goto p
	}
	if bA&16 == 0 {
		l = h
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bL != 0 {
		l = h
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bM != 0 {
		l = h
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bN != 0 {
		l = 1
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = base.B2i32(bO != 0)
b:
	af = l
q:
	if af != 0 {
		o = h
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP-16))))
	if bQ&8 == 0 {
		o = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT != 25489056 {
		o = h
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bU == 0 {
		o = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+8))))
	bX = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto r
	}
	ah = 25494368
	if uint32(r) < uint32(ah) {
		goto s
	}
	ai = ah
t:
	if uint32(r) < 25494080 {
		goto u
	}
	aj = ai
v:
	L = base.I32_div_s(r-aj, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[45])))
	ak = b0
x:
	b1 = base.I32_div_u_s(bW-bX, ak)
	o = b1
d:
	if base.B2i32(uint32(o-l4) < uint32(l3))|base.B2i32(uint32(o) < uint32(l4)) != 0 {
		t = K
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al-12)))
	if uint32(l3) < uint32(am) {
		goto y
	}
	A = am
z:
	if A == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+40)))
	B = 0
	N = al
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	k = *(*int64)(unsafe.Add(a, uint32(N)))
	J = k & -4294967296
	if 18446743536838639616 <= uint64(k) {
		goto C
	}
	if J == -541165879296 {
		goto D
	}
	an = 0
	if 18446743528248705023 < uint64(k) {
		p = an
		goto e
	}
	s = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(s) < 1023)|base.B2i32(1082 < uint32(s)) != 0 {
		p = an
		goto e
	}
	O = (s - 1023) & 65535
	ao = 52
	if 1076 <= uint32(s) {
		goto E
	}
	bB = int64(uint64(k) >> (uint(base.I64_extend_i32_u(ao-O)) % 64))
F:
	ap = base.I32_wrap_i64(bB)
	aq = 1
	ar = aq << (uint(O) % 32)
	if uint32(s) < 1031 {
		goto G
	}
	P = ap
H:
	if k < 0 {
		goto I
	}
	as = P
J:
	p = as
e:
	*(*uint8)(unsafe.Add(a, uint32(B+(b4+l4)))) = uint8(p)
	at = B + 1
	if A != at {
		B = at
		N = N + 8
		goto B
	}
	C = A
k:
	if l3 == C {
		by = 1
		goto K
	}
	t = C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	D = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	if uint32(l3) <= uint32(t) {
		goto L
	}
	E = b + 16
	Q = l0 + 48
	au = 1
	av = b + 52
	aw = b + 32
	d = t
	R = t<<(uint(au)%32) | au
M:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	if 0 <= d {
		goto N
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto O
	}
	if uint32(d) <= 99999999 {
		goto P
	}
	X = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto Q
	}
	u = 1
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cy)
	a5 = d - X*100000000
	a6 = 1000000
	a7 = base.I32_div_u_s(a5, a6)
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cz)
	a8 = a5 - a7*a6
	a9 = 10000
	ba = base.I32_div_u_s(a8, a9)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cA)
	bb = a8 - ba*a9
	bc = 65535
	bd = 100
	be = base.I32_div_u_s(bb&bc, bd)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(be<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32((bb-be*bd)&bc<<(uint(u)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cC)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bf = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bf == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
S:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if bg != 0 {
		goto T
	}
U:
	m.StepsLeft = e - 1
	cH = Fn6978(m, l0, l2, aw, av, E)
	a = m.M
	e = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	if cH != 0 {
		goto l
	}
	y = 0
g:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	by = y
K:
	m.G0 = b + 80
	m.StepsLeft = e
	return by
p:
	af = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ak = 1
	goto x
s:
	ai = 25494080
	goto t
u:
	aj = 25493792
	goto v
y:
	A = l3
	goto z
A:
	C = 0
	goto k
C:
	if base.B2i32(J == -532575944704)|base.B2i32(J == -523986010112) != 0 {
		p = 0
		goto e
	}
	if J != -515396075520 {
		C = B
		goto k
	}
	p = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto e
D:
	p = base.I32_wrap_i64(k)
	goto e
E:
	bB = k << (uint(base.I64_extend_i32_u(O-ao)) % 64)
	goto F
G:
	P = int32(int64(ap&(ar-aq)) + int64(ar))
	goto H
I:
	as = 0 - P
	goto J
L:
	y = 1
	goto g
m:
	y = 0
	goto g
R:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto S
O:
	if uint32(d) <= 9999 {
		goto V
	}
	T = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto W
	}
	U = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ci)
	aD = d - T*10000
	aE = 65535
	aF = 100
	aG = base.I32_div_u_s(aD&aE, aF)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(U)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32((aD-aG*aF)&aE<<(uint(U)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ck)
	i = b + 76
	goto a
V:
	if uint32(d) <= 99 {
		goto X
	}
	ax = d & 65535
	S = base.I32_div_u_s(ax, int32(100))
	if uint32(d) <= 999 {
		goto Y
	}
	ay = 1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(ay)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32((d-S*100)&65535<<(uint(ay)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ce)
	i = b + 74
	goto a
X:
	if !(uint32(d) <= 9) {
		b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b9)
		i = b + 72
		goto a
	}
	b8 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b8)
	i = b + 71
	goto a
Y:
	ca = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ca)
	cb = base.I32_rem_u_s(ax, int32(100))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb<<1)+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cc)
	i = b + 73
	goto a
W:
	cf = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cf)
	az = base.I32_rem_u_s(d, int32(10000))
	aA = 100
	aB = base.I32_div_u_s(az, aA)
	aC = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<(uint(aC)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32((az-aB*aA)&65535<<(uint(aC)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ch)
	i = b + 75
	goto a
P:
	V = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		F = 1
		cp = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cp)
		aO = d - V*1000000
		aP = 10000
		aQ = base.I32_div_u_s(aO, aP)
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cq)
		aR = aO - aQ*aP
		aS = 65535
		aT = 100
		aU = base.I32_div_u_s(aR&aS, aT)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cr)
		cs = int32(*(*uint16)(unsafe.Add(a, uint32((aR-aU*aT)&aS<<(uint(F)%32))+uint32(_consts[53]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cs)
		i = b + 78
		goto a
	}
	cl = V + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
	aH = base.I32_rem_u_s(d, int32(1000000))
	aI = 10000
	aJ = base.I32_div_u_s(aH, aI)
	W = 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(W)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cm)
	aK = aH - aJ*aI
	aL = 65535
	aM = 100
	aN = base.I32_div_u_s(aK&aL, aM)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<(uint(W)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32((aK-aN*aM)&aL<<(uint(W)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(co)
	i = b + 77
	goto a
Q:
	ct = X | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ct)
	aV = base.I32_rem_u_s(d, int32(100000000))
	aW = 1000000
	aX = base.I32_div_u_s(aV, aW)
	G = 1
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cu)
	aY = aV - aX*aW
	aZ = 10000
	a0 = base.I32_div_u_s(aY, aZ)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cv)
	a1 = aY - a0*aZ
	a2 = 65535
	a3 = 100
	a4 = base.I32_div_u_s(a1&a2, a3)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32((a1-a4*a3)&a2<<(uint(G)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cx)
	i = b + 79
	goto a
l:
	H = b + 24
	Y = 0
	cR = m.G0
	v = cR - 16
	m.G0 = v
	j = *(*int64)(unsafe.Add(a, uint32(E)))
	z = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto Z
	}
	if z == -541165879296 {
		goto aa
	}
	if 18446743528248705023 < uint64(j) {
		I = Y
		goto h
	}
	w = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(w) < 1023)|base.B2i32(1082 < uint32(w)) != 0 {
		I = Y
		goto h
	}
	Z = (w - 1023) & 65535
	bi = 52
	if 1076 <= uint32(w) {
		goto ab
	}
	bC = int64(uint64(j) >> (uint(base.I64_extend_i32_u(bi-Z)) % 64))
ac:
	bj = base.I32_wrap_i64(bC)
	bk = 1
	bl = bk << (uint(Z) % 32)
	if uint32(w) < 1031 {
		goto ad
	}
	aa = bj
ae:
	if j < 0 {
		goto af
	}
	bm = aa
ag:
	I = bm
h:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
i:
	ab = 1
n:
	m.G0 = v + 16
	if ab == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bn != 0 {
		goto ah
	}
	q = 0
	cV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV-16))))
	if cW&8 != 0 {
		n = q
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bD&-4294967296 == -515396075520 {
		n = q
		goto c
	}
	bo = base.I32_wrap_i64(bD)
	if bo == 0 {
		n = q
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(bo+40)))
	if base.B2i32(bE&8 == 0) == 0 {
		goto ai
	}
	if bE&16 == 0 {
		n = q
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cX != 0 {
		n = q
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cY != 0 {
		n = q
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if cZ != 0 {
		n = 1
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	n = base.B2i32(c0 != 0)
c:
	bp = n
aj:
	if bp != 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1-16))))
	if c2&8 == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 != 25489056 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c6 == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+8))))
	c9 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	x = *(*int32)(unsafe.Add(a, uint32(db)))
	if base.B2i32(uint32(x) < 25493792)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto ak
	}
	br = 25494368
	if uint32(x) < uint32(br) {
		goto al
	}
	bs = br
am:
	if uint32(x) < 25494080 {
		goto an
	}
	bt = bs
ao:
	ac = base.I32_div_s(x-bt, int32(24))
	if base.B2i32(14 < uint32(ac))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ac)%32))&1 == 0) != 0 {
		goto ap
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[45])))
	bu = dc
aq:
	dd = base.I32_div_u_s(c8-c9, bu)
	bv = dd
ar:
	if uint32(bv) <= uint32(l4+d) {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(de+40)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(df+l4+d))) = uint8(dg)
f:
	bw = 1
	bx = d + bw
	if l3 != bx {
		d = bx
		R = R + 2
		goto M
	}
	y = bw
	goto g
as:
	m.StepsLeft = e - 1
	cM = m.T0[bh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aw, av, E)
	a = m.M
	e = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cM != 0 {
		goto l
	}
	y = 0
	goto g
T:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if bh != 0 {
		goto as
	}
	goto U
at:
	if z == -489626271744 {
		goto au
	}
	m.StepsLeft = e - 1
	cT = Fn1672(m, l0, E, v+8)
	a = m.M
	e = m.StepsLeft
	if cT != 0 {
		goto o
	}
	ab = 0
	goto n
Z:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		I = Y
		goto h
	}
	if z != -515396075520 {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(base.B2i32(base.I32_wrap_i64(j) != 0))
	goto i
aa:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(j)
	goto i
ab:
	bC = j << (uint(base.I64_extend_i32_u(Z-bi)) % 64)
	goto ac
ad:
	aa = int32(int64(bj&(bl-bk)) + int64(bl))
	goto ae
af:
	bm = 0 - aa
	goto ag
o:
	do = *(*float64)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = e - 1
	cU = Fn5864(m, do)
	a = m.M
	e = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cU)
	goto i
au:
	m.StepsLeft = e - 1
	cS = Fn1806(m, l0, base.I32_wrap_i64(j), v+8)
	a = m.M
	e = m.StepsLeft
	if cS != 0 {
		goto o
	}
	ab = 0
	goto n
ah:
	bv = bn
	goto ar
ai:
	bp = 1
	goto aj
ap:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bu = 1
	goto aq
al:
	bs = 25494080
	goto am
an:
	bt = 25493792
	goto ao
}
func Fn6365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, b, C, o, p, D, E, F, G, q, r, k, H, I, J, K int32
	var s, t, L, N, O, P, Q, R, S, T, U, V, j, l, n, W int32
	var u, e, X, Y, v, g, Z, aa, ab, ac, ad, ae, af, ag, w, f int32
	var ah, ai, aj, ak, al, am, an, ao, x, ap, y, c, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, z int32
	var h, aJ, aK int32
	var aL, A, B, aM, aN, aO int64
	i = m.G0
	b = i + -64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = i + -48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+996))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + -32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	q = i + -4
	r = i + -24
	k = i + -40
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	s = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if s != 0 {
		goto f
	}
g:
	m.StepsLeft = d - 1
	L = Fn6978(m, l0, l1, r, q, k)
	a = m.M
	d = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if L != 0 {
		goto d
	}
	h = 0
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	m.G0 = b - -64
	m.StepsLeft = d
	return h
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	B = A & -4294967296
	if B != -489626271744 {
		goto h
	}
	n = base.I32_wrap_i64(A)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W&16 != 0 {
		e = n
		goto e
	}
	m.StepsLeft = d - 1
	u = Fn5955(m, n, l0)
	a = m.M
	d = m.StepsLeft
	if u != 0 {
		e = u
		goto e
	}
	h = 0
	goto b
i:
	m.StepsLeft = d - 1
	R = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, r, q, k)
	a = m.M
	d = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if R != 0 {
		goto d
	}
	h = 0
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto i
	}
	goto g
a:
	z = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 614, z, 1)
	a = m.M
	d = m.StepsLeft
	h = z
	goto b
c:
	h = 1
	goto b
h:
	if B == -523986010112 {
		goto j
	}
	j = 0
	m.StepsLeft = d - 1
	l = Fn6416(m, l0, j, k, 25355324)
	a = m.M
	d = m.StepsLeft
	if l == j {
		h = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = d - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, l)
	a = m.M
	d = m.StepsLeft
	h = j
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch X - 5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto a
	case 14:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&64 != 0 {
		goto m
	}
	c = ap
n:
	if y&1024 == 0 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = *(*int64)(unsafe.Add(a, uint32(c+8)))
	aO = *(*int64)(unsafe.Add(a, uint32(c+11)))
	if aM^7378411511815828595|(aN^8390876190170509935)|(aO^7809639177693261869) != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto c
l:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w&64 != 0 {
		goto q
	}
	f = ag
r:
	if w&1024 == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if an^1769108595|(ao^29795) != 0 {
		goto a
	}
t:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	h = x
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&64 != 0 {
		goto u
	}
	g = Y
v:
	if v&1024 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if ae^1936682860|(af^101) != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
u:
	g = e + 8
	goto v
w:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if Z != 108 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if aa != 111 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ab != 111 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if ac != 115 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if ad == 101 {
		goto x
	}
	goto a
q:
	f = e + 8
	goto r
s:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ah != 115 {
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if ai != 116 {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aj != 114 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if ak != 105 {
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if al != 99 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if am == 116 {
		goto t
	}
	goto a
m:
	c = e + 8
	goto n
o:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aq != 115 {
		goto a
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if ar != 116 {
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if as != 111 {
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if at != 112 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if au != 45 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if av != 98 {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if aw != 101 {
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if ax != 102 {
		goto a
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if ay != 111 {
		goto a
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if az != 114 {
		goto a
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aA != 101 {
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if aB != 45 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if aC != 112 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if aD != 97 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if aE != 114 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if aF != 116 {
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	if aG != 105 {
		goto a
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if aH != 97 {
		goto a
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	if aI == 108 {
		goto p
	}
	goto a
	goto a
}
func Fn6388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aQ, r, U, V, aR, s, Q, f, c, W, g, X, Y, Z, t int32
	var u, aa, ab, ac, ad, v, ae, af, p, w, h, d, ag, i, ah, ai int32
	var aj, x, y, ak, al, am, an, z, ao, ap, A, aS, B, aq, ar, C int32
	var j, as, at, D, au, av, aT, E, N, k, e, aw, l, ax, ay, az int32
	var F, G, aA, aB, aC, aD, H, aE, aF, aU, aV, aG, O, aH, P, aI int32
	var aJ, aK, n, aL, o, aM, R, aW, aX, I, aN, aY, S, aZ, a0, J int32
	var aO, a1, T, a2, a3, K, aP, a4, L, a5, a6, a7, a8 int32
	switch (l1 - l0) >> 2 {
	case 0, 1:
		goto a
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	default:
	}
	E = l0 + 4
	N = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if 4286578688 < uint32(e) {
		aw = e
		goto f
	}
	if e < 0 {
		goto ab
	}
	aw = e | -2147483648
f:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 4286578688 < uint32(k) {
		ax = k
		goto g
	}
	if k < 0 {
		ax = k ^ -1
		goto g
	}
	ax = k | -2147483648
g:
	if uint32(ax) <= uint32(aw) {
		goto ac
	}
	if 4286578688 < uint32(l) {
		aC = l
		goto h
	}
	if l < 0 {
		aC = l ^ -1
		goto h
	}
	aC = l | -2147483648
h:
	if 4286578688 < uint32(e) {
		aD = e
		goto i
	}
	if e < 0 {
		aD = e ^ -1
		goto i
	}
	aD = e | -2147483648
i:
	if uint32(aC) < uint32(aD) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	H = *(*int32)(unsafe.Add(a, uint32(N)))
	if 4286578688 < uint32(H) {
		aE = H
		goto j
	}
	if H < 0 {
		goto ae
	}
	aE = H | -2147483648
j:
	if 4286578688 < uint32(k) {
		aF = k
		goto k
	}
	if k < 0 {
		aF = k ^ -1
		goto k
	}
	aF = k | -2147483648
k:
	if uint32(aF) <= uint32(aE) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = H
af:
	*(*int32)(unsafe.Add(a, uint32(N))) = k
c:
	aU = l0 + 12
	if aU == l1 {
		goto a
	}
	aG = N
	aH = aU
	aI = 8
	aK = 0
	aV = aG
	O = aH
	P = aI
	aJ = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	if 4286578688 < uint32(n) {
		aL = n
		goto l
	}
	if n < 0 {
		goto ah
	}
	aL = n | -2147483648
l:
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 4286578688 < uint32(o) {
		aM = o
		goto m
	}
	if o < 0 {
		goto ai
	}
	aM = o | -2147483648
m:
	if uint32(aM) <= uint32(aL) {
		a6 = aJ
		goto n
	}
	if 4286578689 <= uint32(n) {
		goto aj
	}
	if n < 0 {
		goto ak
	}
	T = P
	a2 = o
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = l0 + T
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = a2
	if T == 0 {
		L = l0
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	if 4286578688 < uint32(K) {
		aP = K
		goto o
	}
	if K < 0 {
		goto am
	}
	aP = K | -2147483648
o:
	a4 = T - 4
	if uint32(n|-2147483648) < uint32(aP) {
		T = a4
		a2 = K
		goto al
	}
	L = l0 + a4 + 4
b:
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	a5 = aJ + 1
	if a5 != 8 {
		a6 = a5
		goto n
	}
	m.StepsLeft = b
	return base.B2i32(O+4 == l1)
a:
	m.StepsLeft = b
	return 1
aa:
	aT = 4
	m.StepsLeft = b - 1
	Fn6387(m, l0, l0+aT, l0+8, l0+12, l1-aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
Z:
	p = l0 + 4
	w = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4286578688 < uint32(d) {
		ag = d
		goto p
	}
	if d < 0 {
		goto an
	}
	ag = d | -2147483648
p:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4286578688 < uint32(h) {
		ah = h
		goto q
	}
	if h < 0 {
		ah = h ^ -1
		goto q
	}
	ah = h | -2147483648
q:
	if uint32(ah) <= uint32(ag) {
		goto ao
	}
	if 4286578688 < uint32(i) {
		am = i
		goto r
	}
	if i < 0 {
		am = i ^ -1
		goto r
	}
	am = i | -2147483648
r:
	if 4286578688 < uint32(d) {
		an = d
		goto s
	}
	if d < 0 {
		an = d ^ -1
		goto s
	}
	an = d | -2147483648
s:
	if uint32(am) < uint32(an) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4286578688 < uint32(z) {
		ao = z
		goto t
	}
	if z < 0 {
		goto aq
	}
	ao = z | -2147483648
t:
	if 4286578688 < uint32(h) {
		ap = h
		goto u
	}
	if h < 0 {
		ap = h ^ -1
		goto u
	}
	ap = h | -2147483648
u:
	if uint32(ap) <= uint32(ao) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z
ar:
	*(*int32)(unsafe.Add(a, uint32(w))) = h
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = l1 - 4
	B = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 4286578688 < uint32(B) {
		aq = B
		goto v
	}
	if B < 0 {
		goto as
	}
	aq = B | -2147483648
v:
	if 4286578688 < uint32(A) {
		ar = A
		goto w
	}
	if A < 0 {
		goto at
	}
	ar = A | -2147483648
w:
	if uint32(ar) <= uint32(aq) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B
	*(*int32)(unsafe.Add(a, uint32(aS))) = A
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4286578688 < uint32(j) {
		as = j
		goto x
	}
	if j < 0 {
		goto au
	}
	as = j | -2147483648
x:
	if 4286578688 < uint32(C) {
		at = C
		goto y
	}
	if C < 0 {
		goto av
	}
	at = C | -2147483648
y:
	if uint32(at) <= uint32(as) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4286578688 < uint32(j) {
		au = j
		goto z
	}
	if j < 0 {
		au = j ^ -1
		goto z
	}
	au = j | -2147483648
z:
	if 4286578688 < uint32(D) {
		av = D
		goto A
	}
	if D < 0 {
		goto aw
	}
	av = D | -2147483648
A:
	if uint32(av) <= uint32(au) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return 1
Y:
	aR = 4
	s = l0 + aR
	Q = l1 - aR
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if 4286578688 < uint32(c) {
		W = c
		goto B
	}
	if c < 0 {
		goto ax
	}
	W = c | -2147483648
B:
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 4286578688 < uint32(f) {
		X = f
		goto C
	}
	if f < 0 {
		X = f ^ -1
		goto C
	}
	X = f | -2147483648
C:
	if uint32(X) <= uint32(W) {
		goto ay
	}
	if 4286578688 < uint32(g) {
		ac = g
		goto D
	}
	if g < 0 {
		ac = g ^ -1
		goto D
	}
	ac = g | -2147483648
D:
	if 4286578688 < uint32(c) {
		ad = c
		goto E
	}
	if c < 0 {
		ad = c ^ -1
		goto E
	}
	ad = c | -2147483648
E:
	if uint32(ac) < uint32(ad) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 4286578688 < uint32(v) {
		ae = v
		goto F
	}
	if v < 0 {
		goto aA
	}
	ae = v | -2147483648
F:
	if 4286578688 < uint32(f) {
		af = f
		goto G
	}
	if f < 0 {
		af = f ^ -1
		goto G
	}
	af = f | -2147483648
G:
	if uint32(af) <= uint32(ae) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v
aB:
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
e:
	m.StepsLeft = b
	return 1
X:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = l1 - 4
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 4286578688 < uint32(r) {
		U = r
		goto H
	}
	if r < 0 {
		goto aC
	}
	U = r | -2147483648
H:
	if 4286578688 < uint32(q) {
		V = q
		goto I
	}
	if q < 0 {
		goto aD
	}
	V = q | -2147483648
I:
	if uint32(V) <= uint32(U) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(aQ))) = q
	m.StepsLeft = b
	return 1
aC:
	U = r ^ -1
	goto H
aD:
	V = q ^ -1
	goto I
ax:
	W = c ^ -1
	goto B
ay:
	if 4286578688 < uint32(g) {
		Y = g
		goto J
	}
	if g < 0 {
		Y = g ^ -1
		goto J
	}
	Y = g | -2147483648
J:
	if 4286578688 < uint32(c) {
		Z = c
		goto K
	}
	if c < 0 {
		Z = c ^ -1
		goto K
	}
	Z = c | -2147483648
K:
	if uint32(Z) <= uint32(Y) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 4286578688 < uint32(u) {
		aa = u
		goto L
	}
	if u < 0 {
		goto aE
	}
	aa = u | -2147483648
L:
	if 4286578688 < uint32(t) {
		ab = t
		goto M
	}
	if t < 0 {
		ab = t ^ -1
		goto M
	}
	ab = t | -2147483648
M:
	if uint32(ab) <= uint32(aa) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	goto e
aE:
	aa = u ^ -1
	goto L
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto aB
aA:
	ae = v ^ -1
	goto F
an:
	ag = d ^ -1
	goto p
ao:
	if 4286578688 < uint32(i) {
		ai = i
		goto N
	}
	if i < 0 {
		ai = i ^ -1
		goto N
	}
	ai = i | -2147483648
N:
	if 4286578688 < uint32(d) {
		aj = d
		goto O
	}
	if d < 0 {
		aj = d ^ -1
		goto O
	}
	aj = d | -2147483648
O:
	if uint32(aj) <= uint32(ai) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4286578688 < uint32(y) {
		ak = y
		goto P
	}
	if y < 0 {
		goto aF
	}
	ak = y | -2147483648
P:
	if 4286578688 < uint32(x) {
		al = x
		goto Q
	}
	if x < 0 {
		al = x ^ -1
		goto Q
	}
	al = x | -2147483648
Q:
	if uint32(al) <= uint32(ak) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	goto d
aF:
	ak = y ^ -1
	goto P
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto ar
aq:
	ao = z ^ -1
	goto t
as:
	aq = B ^ -1
	goto v
at:
	ar = A ^ -1
	goto w
au:
	as = j ^ -1
	goto x
av:
	at = C ^ -1
	goto y
aw:
	av = D ^ -1
	goto A
ab:
	aw = e ^ -1
	goto f
ac:
	if 4286578688 < uint32(l) {
		ay = l
		goto R
	}
	if l < 0 {
		ay = l ^ -1
		goto R
	}
	ay = l | -2147483648
R:
	if 4286578688 < uint32(e) {
		az = e
		goto S
	}
	if e < 0 {
		az = e ^ -1
		goto S
	}
	az = e | -2147483648
S:
	if uint32(az) <= uint32(ay) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	if 4286578688 < uint32(G) {
		aA = G
		goto T
	}
	if G < 0 {
		goto aG
	}
	aA = G | -2147483648
T:
	if 4286578688 < uint32(F) {
		aB = F
		goto U
	}
	if F < 0 {
		aB = F ^ -1
		goto U
	}
	aB = F | -2147483648
U:
	if uint32(aB) <= uint32(aA) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto c
aG:
	aA = G ^ -1
	goto T
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto af
ae:
	aE = H ^ -1
	goto j
ah:
	aL = n ^ -1
	goto l
ai:
	aM = o ^ -1
	goto m
n:
	a7 = 4
	a8 = O + a7
	if a8 != l1 {
		aG = O
		aH = a8
		aI = P + a7
		aK = a6
		aV = aG
		O = aH
		P = aI
		aJ = aK
		goto ag
	}
	goto a
aj:
	R = P
	aW = o
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = l0 + R
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = aW
	if R == 0 {
		L = l0
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	if 4286578688 < uint32(I) {
		aN = I
		goto V
	}
	if I < 0 {
		goto aI
	}
	aN = I | -2147483648
V:
	aY = R - 4
	if uint32(n) < uint32(aN) {
		R = aY
		aW = I
		goto aH
	}
	L = l0 + aY + 4
	goto b
aI:
	aN = I ^ -1
	goto V
ak:
	S = P
	aZ = o
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = l0 + S
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = aZ
	if S == 0 {
		L = l0
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(a0-4)))
	if 4286578688 < uint32(J) {
		aO = J
		goto W
	}
	if J < 0 {
		goto aK
	}
	aO = J | -2147483648
W:
	a1 = S - 4
	if uint32(n^-1) < uint32(aO) {
		S = a1
		aZ = J
		goto aJ
	}
	L = l0 + a1 + 4
	goto b
aK:
	aO = J ^ -1
	goto W
am:
	aP = K ^ -1
	goto o
}
func Fn6496(m *base.Module, l0 int32) {
	var aj uint32
	j := m.StepsLeft
	a := m.M
	var k, J, h, b, ak, q, K, r, al, am, an, s, ao, ap, l, aq int32
	var ar, L, as, at, d, t, au, av, N, aw, O, u, v, ax, w, P int32
	var ay, az, x, aA, Q, aB, aC, aD, aE, R, aF, aG, i, aH, y, S int32
	var z, aI, aJ, aK, A, aL, aM, n, aN, aO, T, aP, aQ, e, U, B int32
	var aR, V, C, W, aS, aT, X, f, Y, aU, aV, aW, Z, aX, aa, o int32
	var aY, aZ, a0, c, ab, ac, D, a1, E, ad, F, a2, a3, a4, G, a5 int32
	var a6, p, a7, a8, ae, a9, ba, g, af, H, bb, ag, I, ah, bc, bd int32
	var ai int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto f
	}
	J = 3
	h = k & J
	if h != J {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aF == 16 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
f:
	m.StepsLeft = j
	return
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac == 0 {
		goto g
	}
	D = k & -4
	switch h {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)+24))
	g = ba
c:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af&3 == 2 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if H == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb == 0 {
		goto b
	}
	ag = H + 8
	if ag != 0 {
		goto p
	}
	I = 4
q:
	if I != 0 {
		goto r
	}
	ah = 4
s:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc&-8)+12))
	ai = bd
t:
	if ai != ac {
		goto f
	}
	goto g
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = aG
k:
	aj++
	if aj&1023 == 0 {
		base.SpinRelax()
	}
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	switch h {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = aQ
d:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&3 == 2 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if aR == 0 {
		goto b
	}
	V = B + 8
	if V != 0 {
		goto x
	}
	C = 4
y:
	if C != 0 {
		goto z
	}
	W = 4
A:
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS&-8)+12))
	X = aT
B:
	if X == i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 25511608 {
		o = f
		goto j
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aW&2 == 0 {
		o = f
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+32)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if base.B2i32(aX == 8)|base.B2i32(i != Z) != 0 {
		o = f
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	o = aa
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aY&254 == 12 {
		goto C
	}
D:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	i = ab
	goto k
l:
	b = k & -4
	switch h {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = at
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if t == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+52))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	N = *(*int32)(unsafe.Add(a, uint32(av)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aw) <= uint32(N) {
		goto b
	}
	O = t + 8
	if O != 0 {
		goto G
	}
	u = 4
H:
	if u != 0 {
		goto I
	}
	v = 4
J:
	ax = *(*int32)(unsafe.Add(a, uint32(v+N<<2)))
	w = ax & -8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if P == 0 {
		goto K
	}
	if P&254 != 10 {
		goto a
	}
	Q = w
L:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aB == 0 {
		goto a
	}
M:
	switch h {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aD != 0 {
		goto a
	}
	goto i
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = q & 3
	if 2 <= uint32(K) {
		goto P
	}
	s = q & -4
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if ao&1 != 0 {
		goto Q
	}
	l = s
R:
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if aq&1 != 0 {
		goto S
	}
	L = l
T:
	as = *(*int32)(unsafe.Add(a, uint32(L+32)))
	d = as
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = ak
	goto e
P:
	if K == 3 {
		goto h
	}
	r = q & -4
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if am&1 == al {
		d = r
		goto e
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	d = an & -8
	goto e
Q:
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	l = ap & -8
	goto R
S:
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	L = ar & -8
	goto T
G:
	u = O
	goto H
I:
	v = u
	goto J
K:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ay != 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	x = az & -8
	if x == 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if 254 <= uint32((aA-7)&255) {
		Q = x
		goto L
	}
	goto a
N:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE&4 == 0 {
		goto i
	}
	goto a
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aC&4 == 0 {
		goto i
	}
	goto a
v:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	S = y & 3
	if 2 <= uint32(S) {
		goto U
	}
	A = y & -4
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if aL&1 != 0 {
		goto V
	}
	n = A
W:
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if aN&1 != 0 {
		goto X
	}
	T = n
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(T+32)))
	e = aP
	goto d
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = aH
	goto d
U:
	if S == 3 {
		goto h
	}
	z = y & -4
	aI = 0
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if aJ&1 == aI {
		e = z
		goto d
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	e = aK & -8
	goto d
V:
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	n = aM & -8
	goto W
X:
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	T = aO & -8
	goto Y
w:
	X = U & -4
	goto B
x:
	C = V
	goto y
z:
	W = C
	goto A
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	if base.B2i32(c == 25511560)|base.B2i32(c == 25511672)|(base.B2i32(c == 25511648)|base.B2i32(c == 25511608))|(base.B2i32(c == 25511536)|base.B2i32(c == 25511512)|(base.B2i32(c == 25511488)|base.B2i32(c == 25511584)))|base.B2i32(c == 25511464) != 0 {
		goto k
	}
	goto D
n:
	E = *(*int32)(unsafe.Add(a, uint32(D)+60))
	ad = E & 3
	if 2 <= uint32(ad) {
		goto Z
	}
	G = E & -4
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if a5&1 != 0 {
		goto aa
	}
	p = G
ab:
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if a7&1 != 0 {
		goto ac
	}
	ae = p
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae+32)))
	g = a9
	goto c
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g = a1
	goto c
Z:
	if ad == 3 {
		goto h
	}
	F = E & -4
	a2 = 0
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if a3&1 == a2 {
		g = F
		goto c
	}
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	g = a4 & -8
	goto c
aa:
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	p = a6 & -8
	goto ab
ac:
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	ae = a8 & -8
	goto ad
o:
	ai = af & -4
	goto t
p:
	I = ag
	goto q
r:
	ah = I
	goto s
}
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bi, b, E, aj, bj, ak, bk, F, g, bl, f, bm, bn, bo, h int32
	var bp, al, bq, G, am, an, ao, br, ap, x, H, y, z, aq, I, bs int32
	var bt, J, bu, ar, as, at, au, av, K, aw, L, ax, ay, N, az, A int32
	var O, P, bv, bw, Q, bx, aA, aB, R, aC, S, aD, i, j, by, aE int32
	var B, aF, bz, aG, bA, aH, aI, aJ, bB, aK, bC, aL, T, bD, bE, aM int32
	var bF, aN, U, aO, bG, aP, aQ, aR, bH, bI, bJ, d, p, aS, aT, bK int32
	var C, V, aU, W, bL, k, X, aV, aW, bM, Y, bN, aX, bO, Z, bP int32
	var aY, aZ, bQ, q, bR, bS, l, bT, aa, r, bU, bV, bW, a0, a1, a2 int32
	var bX, bY, bZ, a3, a4, b0, b1, b2, b3, b4, b5, ab, b6, b7, a5, b8 int32
	var e, s, a6, a7, b9, ca, t, ac, a8, ad, cb, n, ae, a9, ba, cc int32
	var af, cd, bb, ce, ag, cf, bc, bd, cg, u, ch, ci, cj, ck, cl, cm int32
	var be, cn, co, cp, cq, bf, bg, cr, cs, v, ct, cu, cv, cw, ah, cx int32
	var cy, ai, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, D, cI, bh, cJ, o int64
	w = 0
	bi = m.G0
	b = bi - 144
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aj = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = b + 100
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = 16
	cD = *(*int64)(unsafe.Add(a, uint32(bk+F)))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(cD)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	g = *(*int32)(unsafe.Add(a, uint32(E+F)))
	bl = m.G0
	f = bl - F
	m.G0 = f
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bo)+656))
	if h == w {
		B = w
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if bp == 0 {
		B = w
		goto d
	}
	al = f + 8
	m.StepsLeft = c - 1
	bq = Fn1424(m, g, al)
	a = m.M
	c = m.StepsLeft
	if bq == 0 {
		B = w
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+136))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+128)))
	if G != 0 {
		goto p
	}
	an = 0
q:
	ao = -2
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = br * -1640531527
	if uint32(ap) <= 1 {
		goto r
	}
	x = ap & ao
s:
	H = int32(uint32(x) >> (uint(am) % 32))
	y = G + an<<2 + H*24
	z = G + H<<2
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq == 0 {
		i = z
		j = y
		goto b
	}
	if aq&-2 != x {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I == g {
		i = z
		j = y
		goto b
	}
	if I == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	bs = Fn1424(m, I, f)
	a = m.M
	c = m.StepsLeft
	if bs == 0 {
		goto e
	}
	cE = *(*int64)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	bt = Fn1423(m, g, al)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		goto t
	}
	cF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if cE == cF {
		i = z
		j = y
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(h)+136))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+128)))
	ar = 32 - bu
	if J != 0 {
		goto u
	}
	as = 0
v:
	at = 2
	au = -1
	av = int32(int64(au<<(uint(ar)%32)) ^ int64(au))
	K = av & (H + 1)
	aw = J + as<<(uint(at)%32) + K*24
	L = J + K<<(uint(at)%32)
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if ax == 0 {
		i = L
		j = aw
		goto b
	}
	ay = K
	N = L
	az = ax
	A = aw
	O = 2
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az&-2 != x {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P == g {
		i = N
		j = A
		goto b
	}
	if P == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	bv = Fn1424(m, P, f)
	a = m.M
	c = m.StepsLeft
	if bv == 0 {
		goto f
	}
	cG = *(*int64)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	bw = Fn1423(m, g, f+8)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		goto x
	}
	cH = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if cG == cH {
		i = N
		j = A
		goto b
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+136))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+128)))
	if Q != 0 {
		goto y
	}
	aA = 0
z:
	aB = 2
	R = (ay + O) & av
	aC = Q + aA<<(uint(aB)%32) + R*24
	S = Q + R<<(uint(aB)%32)
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if aD != 0 {
		ay = R
		N = S
		az = aD
		A = aC
		O = O + 1
		goto w
	}
	i = S
	j = aC
b:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(by) {
		goto A
	}
	aE = 0
B:
	B = aE
d:
	m.G0 = f + 16
	if B != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if aG == 25511608 {
		goto C
	}
	if aG != 25511584 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if bC&96 != 0 {
		goto D
	}
E:
	bI = *(*int32)(unsafe.Add(a, uint32(E+32)))
	if bI != 0 {
		goto a
	}
F:
	bJ = m.G0
	d = bJ - 32
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = p & 7
	if aS == 0 {
		goto G
	}
	aT = 1
	if p&aT != 0 {
		D = base.I64_extend_i32_u(int32(uint32(p)>>(uint(aT)%32))) | -541165879296
		goto g
	}
	if aS != 4 {
		D = -523986010112
		goto g
	}
	D = base.I64_extend_i32_u(p&-8) | -485331304448
g:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 52
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bK
	m.StepsLeft = c - 1
	C = Fn6046(m, l1, d+8)
	a = m.M
	c = m.StepsLeft
	V = 0
	if C == V {
		q = V
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if aU&16 == 0 {
		goto H
	}
	k = C
	X = aU
I:
	aV = k + 8
	aW = X & 64
	if X&1024 != 0 {
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aW != 0 {
		goto K
	}
	Z = bO
L:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + bP<<1
	aY = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, aY, l1, d+20)
	a = m.M
	c = m.StepsLeft
	aZ = aY
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	q = bQ
j:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	m.G0 = d + 32
	if q == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	m.StepsLeft = c - 1
	Fn11038(m, l1, 516, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	ai = 0
k:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	m.G0 = b + 144
	m.StepsLeft = c
	return ai
O:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590025
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	aa = 0
	r = b + 96
	m.StepsLeft = c - 1
	bU = Fn6502(m, l1, b+108, r, l3, aa, b+72, b+84)
	a = m.M
	c = m.StepsLeft
	if bU == aa {
		ah = aa
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch bV {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8585836
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	an = int32(1) << (uint(32-am) % 32)
	goto q
r:
	x = ao
	goto s
u:
	as = int32(1) << (uint(ar) % 32)
	goto v
y:
	aA = int32(1) << (uint(32-bx) % 32)
	goto z
A:
	aE = j + 8
	goto B
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if bA&2 == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if int32(1)<<(uint(aI)%32)&13056 != 0 {
		goto R
	}
	aJ = 0
S:
	if aJ != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bB == 0 {
		goto F
	}
	goto a
R:
	aJ = base.B2i32(uint32(aI) <= 13)
	goto S
D:
	aL = *(*int32)(unsafe.Add(a, uint32(aK+32)))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	if T == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bF) <= uint32(aM) {
		goto l
	}
	aN = T + 8
	if aN != 0 {
		goto T
	}
	U = 4
U:
	if U != 0 {
		goto V
	}
	aO = 4
W:
	bG = *(*int32)(unsafe.Add(a, uint32(aM<<2+aO)))
	aP = bG & -8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if int32(1)<<(uint(aQ)%32)&12800 != 0 {
		goto X
	}
	aR = 0
Y:
	if aR != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if bH != 0 {
		goto a
	}
	goto E
T:
	U = aN
	goto U
V:
	aO = U
	goto W
X:
	aR = base.B2i32(uint32(aQ) <= 13)
	goto Y
G:
	D = base.I64_extend_i32_u(p) | -489626271744
	goto g
H:
	m.StepsLeft = c - 1
	W = Fn5955(m, C, l1)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		q = V
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	k = W
	X = bL
	goto I
J:
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aW != 0 {
		goto Z
	}
	Y = bM
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y + bN
	aX = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, aX, l1, d+20)
	a = m.M
	c = m.StepsLeft
	aZ = aX
	goto M
Z:
	Y = aV
	goto aa
K:
	Z = aV
	goto L
N:
	ai = 0
	goto k
h:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	ai = ah
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	ah = 1
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = base.I64_extend_i32_u(a0) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 32
	a1 = b + 120
	a2 = b + 40
	bX = *(*int32)(unsafe.Add(a, uint32(a0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	a3 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if a3 != 0 {
		goto ab
	}
ac:
	m.StepsLeft = c - 1
	b0 = Fn6978(m, l1, r, a1, l3, a2)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	if b0 != 0 {
		goto m
	}
	v = 0
c:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	ah = v
	goto h
m:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cJ == -506806140928 {
		goto ad
	}
	be = b + 56
	cn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	bf = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if bf == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if bg == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	cr = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, r, l3, l4, be, l6)
	a = m.M
	c = m.StepsLeft
	v = cr
	goto c
ae:
	m.StepsLeft = c - 1
	b3 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, r, a1, l3, a2)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b3 != 0 {
		goto m
	}
	v = 0
	goto c
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if a4 != 0 {
		goto ae
	}
	goto ac
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab&7 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1 + 24
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	a5 = 0
	b8 = m.G0
	e = b8 - 32
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(b+120)))
	a6 = s & 7
	if a6 == a5 {
		goto af
	}
	a7 = 1
	if s&a7 != 0 {
		o = base.I64_extend_i32_u(int32(uint32(s)>>(uint(a7)%32))) | -541165879296
		goto i
	}
	if a6 != 4 {
		o = -523986010112
		goto i
	}
	o = base.I64_extend_i32_u(s&-8) | -485331304448
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 52
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b9
	if o&-4294967296 == -489626271744 {
		t = base.I32_wrap_i64(o)
		goto ag
	}
	m.StepsLeft = c - 1
	ca = Fn5996(m, l1, e+8)
	a = m.M
	c = m.StepsLeft
	t = ca
ag:
	ac = 0
	if t == ac {
		u = ac
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a8&16 == 0 {
		goto ah
	}
	n = t
	ae = a8
ai:
	a9 = n + 8
	ba = ae & 64
	if ae&1024 != 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ba != 0 {
		goto ak
	}
	ag = ce
al:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ag
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag + cf<<1
	bc = e + 28
	m.StepsLeft = c - 1
	Fn6418(m, bc, l1, e+20)
	a = m.M
	c = m.StepsLeft
	bd = bc
am:
	cg = *(*int32)(unsafe.Add(a, uint32(bd)))
	u = cg
o:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	m.G0 = e + 32
	if u != 0 {
		goto an
	}
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	v = a5
	goto c
af:
	o = base.I64_extend_i32_u(s) | -489626271744
	goto i
ah:
	m.StepsLeft = c - 1
	ad = Fn5955(m, t, l1)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		u = ac
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ad
	ae = cb
	goto ai
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ba != 0 {
		goto ap
	}
	af = cc
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	cd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af + cd
	bb = e + 28
	m.StepsLeft = c - 1
	Fn6424(m, bb, l1, e+20)
	a = m.M
	c = m.StepsLeft
	bd = bb
	goto am
ap:
	af = a9
	goto aq
ak:
	ag = a9
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	m.StepsLeft = c - 1
	Fn11038(m, l1, 100, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto ao
n:
	m.StepsLeft = c - 1
	cs = Fn7013(m, l1, r, l3, l4, be, l6)
	a = m.M
	c = m.StepsLeft
	v = cs
	goto c
}
func Fn6880(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, as, at, au, av, o, u, p, aw, ax, v, ay, az, w, aA int32
	var q, x, y, z, A, B, aB, aC, C, aD, D, aE, f, g, E, aF int32
	var aG, F, G, aH, aI, h, i, aJ, H, aK, aL, aM, I, J, K, L int32
	var r, aN, aO, s, e, N, j, t, k, O, P, aP, aQ, aR, Q, R int32
	var S, T, U, aS, l, V, W, aT, aU, aV, X, Y, Z, aa, ab, ac int32
	var ad, n, ae, af, aW, aX, aY, ag, ah, ai, aj, aZ, a0, ak, al int32
	var a1, am, an, a2, ao, ap, a3, aq, ar, a4 int64
	_ = av
	d = m.G0
	b = d + -64
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	m.StepsLeft = c - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-24, 8508890)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != u {
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(o))
		p = o
	} else {
		p = u
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aw&16 == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		v = ax - 16
		a1 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		if a1 == 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
			ay = *(*int32)(unsafe.Add(a, uint32(l1)))
			az = *(*int32)(unsafe.Add(a, uint32(ay)+48))
			m.StepsLeft = c - 1
			m.T0[az].(func(*base.Module, int32, int32, int32, int32))(m, d+-24, l1, d+-36, 8461912)
			a = m.M
			c = m.StepsLeft
			w = *(*int32)(unsafe.Add(a, uint32(b)+28))
			aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if w == aA-16 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + 16
			}
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if base.B2i32(q == 25516576)|base.B2i32(q == 25516600) != 0 {
		} else {
			x = q - 16
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			if y&1 != 0 {
			} else {
				z = 18
				A = 16376
				B = int32(uint32(y)>>(uint(z)%32)) & A
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = x - B
				aB = *(*int32)(unsafe.Add(a, uint32(l1)))
				aC = *(*int32)(unsafe.Add(a, uint32(aB)+48))
				m.StepsLeft = c - 1
				m.T0[aC].(func(*base.Module, int32, int32, int32, int32))(m, d+-24, l1, d+-36, 8461938)
				a = m.M
				c = m.StepsLeft
				C = *(*int32)(unsafe.Add(a, uint32(b)+28))
				aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				D = aD - 16
				aE = *(*int32)(unsafe.Add(a, uint32(D)))
				if C == D-int32(uint32(aE)>>(uint(z)%32))&A {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + C + 16
				}
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+4))
		E = 48
		if g&E == E {
			aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			aG = *(*int32)(unsafe.Add(a, uint32(aF-12)))
			s = g
			e = aG
		} else {
			F = 1023
			G = int32(uint32(g)>>11) & F
			if G != F {
				s = g
				e = G
			} else {
				aH = *(*int32)(unsafe.Add(a, uint32(f)))
				aI = *(*int32)(unsafe.Add(a, uint32(aH)))
				h = int32(*(*uint8)(unsafe.Add(a, uint32(aI+5))))
				i = *(*int32)(unsafe.Add(a, uint32(f)+16))
				if i == 0 {
					r = h
				} else {
					aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
					H = aJ&15 - 1
					aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
					if aK&8 != 0 {
						aL = int32(*(*uint16)(unsafe.Add(a, uint32(i+H<<1)+36)))
						I = aL
					} else {
						aM = *(*int32)(unsafe.Add(a, uint32(i+H<<2)+44))
						I = aM
					}
					J = int32(uint32(I) >> 8)
					if J == 16777215 {
						r = h
					} else {
						K = J + 1
						if uint32(h) < uint32(K) {
							L = K
						} else {
							L = h
						}
						r = L
					}
				}
				aN = *(*int32)(unsafe.Add(a, uint32(l0)))
				aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
				s = aO
				e = r
			}
		}
		N = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(b))) = 25515776
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
		j = int32(uint32(s)>>6) & 31
		if uint32(j) < uint32(e) {
			t = j
		} else {
			t = e
		}
		if t != 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
			k = l0 + 16
			O = N
			P = t
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				am = *(*int64)(unsafe.Add(a, uint32(k)))
				if 18446743571198377984 <= uint64(am) {
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8432482
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
					aP = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aP)
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -49
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -40
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -4
					m.StepsLeft = c - 1
					Fn3522(m, d+-24, d+-48, d+-36)
					a = m.M
					c = m.StepsLeft
					aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
					if aQ == 0 {
					} else {
						an = *(*int64)(unsafe.Add(a, uint32(b)+40))
						a2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
						if an == a2 {
						} else {
							*(*int64)(unsafe.Add(a, uint32(k))) = an
						}
					}
					aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					Q = aR
				} else {
					Q = O
				}
				R = 1
				S = Q + R
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
				T = P - R
				if T != 0 {
					k = k + 8
					O = S
					P = T
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
		} else {
		}
		U = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = U
		if uint32(j) < uint32(e) {
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
			aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
			*(*int32)(unsafe.Add(a, uint32(b))) = 25515776
			l = aS
			V = U
			W = e - j
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				ao = *(*int64)(unsafe.Add(a, uint32(l)))
				if 18446743571198377984 <= uint64(ao) {
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8432499
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
					aT = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aT)
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -49
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -40
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -4
					m.StepsLeft = c - 1
					Fn3522(m, d+-24, d+-48, d+-36)
					a = m.M
					c = m.StepsLeft
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
					if aU == 0 {
					} else {
						ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
						a3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
						if ap == a3 {
						} else {
							*(*int64)(unsafe.Add(a, uint32(l))) = ap
						}
					}
					aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					X = aV
				} else {
					X = V
				}
				Y = 1
				Z = X + Y
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
				aa = W - Y
				if aa != 0 {
					l = l + 8
					V = Z
					W = aa
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
		} else {
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		ac = *(*int32)(unsafe.Add(a, uint32(ab-12)))
		if ac == 0 {
		} else {
			ad = 0
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
			n = ab
			ae = ad
			af = ac
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				aq = *(*int64)(unsafe.Add(a, uint32(n)))
				if 18446743571198377984 <= uint64(aq) {
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8433509
					*(*int64)(unsafe.Add(a, uint32(b))) = aq
					aW = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aW)
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -40
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -4
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -48
					m.StepsLeft = c - 1
					Fn3522(m, d+-24, b, d+-36)
					a = m.M
					c = m.StepsLeft
					aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
					if aX == 0 {
					} else {
						ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
						a4 = *(*int64)(unsafe.Add(a, uint32(b)))
						if ar == a4 {
						} else {
							*(*int64)(unsafe.Add(a, uint32(n))) = ar
						}
					}
					aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					ag = aY
				} else {
					ag = ae
				}
				ah = 1
				ai = ag + ah
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
				aj = af - ah
				if aj != 0 {
					n = n + 8
					ae = ai
					af = aj
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
		}
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if ak == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(ak)+36))
		if al == 0 {
		} else {
			m.StepsLeft = c - 1
			m.T0[al].(func(*base.Module, int32, int32))(m, l1, l0)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aW, d, ac, f, c, ad, ae, af, ag, e, t, i, ah, u, ai int32
	var v, aj, w, x, aX, aY, ak, al, y, z, am, A, an, ao, aZ, B int32
	var g, C, D, E, ap, F, G, a0, a1, a2, a3, aq, o, H, p, a4 int32
	var ar, l, I, n, a5, a6, as, at, J, K, au, L, av, aw, ax, N int32
	var ay, az, aA, O, aB, P, Q, aC, a7, a8, a9, aD, aE, ba, bb, aF int32
	var aG, R, aH, aI, bc, aJ, aK, S, T, aL, U, aM, aN, aO, V, aP int32
	var aQ, aR, W, aS, X, Y, aT, bd, h, j, k, be, aU int32
	var aV, bf, bg, bh, Z, aa, bi, bj, q, r, bk, s, bl, bm int64
	ab = 0
	aW = m.G0
	d = aW - 16
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == ab {
		goto i
	}
	c = ac
j:
	ad = -2
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = (ae ^ base.I32_rotl(af*-1640531527, int32(5))) * -480352335
	if uint32(ag) <= 1 {
		goto k
	}
	e = ag & ad
l:
	t = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == t {
		goto m
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	ah = base.I32_wrap_i64(aV) & 255
	u = int32(uint32(e) >> (uint(ah) % 32))
	ai = 2
	v = i + u<<(uint(ai)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	aj = 32 - ah
	w = i + int32(1)<<(uint(aj)%32)<<(uint(ai)%32) + u*12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x == 0 {
		goto n
	}
	if x&-2 != e {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if aX != af {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aY != ae {
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	o = i
	s = bg
f:
	H = base.I32_wrap_i64(int64(uint64(s) >> 32))
	p = base.I32_wrap_i64(s)
	if p == 0 {
		l = t
		I = o
		n = H
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(a4) < 2 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
	if ar == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	aU = 1
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return aU
b:
	m.StepsLeft = b - 1
	Fn1062(m, l2)
	a = m.M
	b = m.StepsLeft
	aU = 0
	goto p
i:
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(f))) = 27
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto b
k:
	e = ad
	goto l
d:
	if e == 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 == 1 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aF = 32 - bb
	aG = int32(1) << (uint(aF) % 32)
	if I != 0 {
		goto s
	}
	R = 0
t:
	if uint32(aE+ba) < uint32(int32(uint32(R*3)>>2)) {
		h = l
		j = n
		k = e
		goto a
	}
	aH = 2
	if uint32(aE) < uint32(int32(uint32(R)>>(uint(aH)%32))) {
		goto u
	}
	aI = aG
v:
	m.StepsLeft = b - 1
	bc = Fn6899(m, c, aI)
	a = m.M
	b = m.StepsLeft
	if bc == 2 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aK = 32 - aJ
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(uint32(e) >> (uint(aJ) % 32))
	aL = 2
	U = S + T<<(uint(aL)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(aM) < uint32(aL) {
		goto w
	}
	aO = -1
	V = 1
	aP = T
	aQ = U
	aR = aM
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR | W
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = (V + aP) & int32(int64(aO<<(uint(aK)%32))^int64(aO))
	Y = aS + X<<2
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(W) < uint32(aT) {
		V = V + W
		aP = X
		aQ = Y
		aR = aT
		goto x
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = aS + int32(1)<<(uint(32-bd)%32)<<2 + X*12
	j = Y
	k = e
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(h))) = bl
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be + 1
	goto g
m:
	l = t
	I = 0
	n = ab
	goto d
n:
	bf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	o = i
	s = bf
	goto f
c:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	al = -1
	bh = *(*int64)(unsafe.Add(a, uint32(d)))
	y = i
	z = 1
	am = u
	A = x
	an = v
	ao = ak
	Z = aV
	aa = bh
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 0 {
		B = d
		g = y
		q = Z
		r = aa
		C = 1
		goto h
	}
	if A == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = A | 1
	bj = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = d + 8
	g = aZ
	q = bj
	r = aa
	C = 0
h:
	D = (z + am) & int32(int64(al<<(uint(aj)%32))^int64(al))
	E = g + D<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	if g != 0 {
		goto A
	}
	ap = 0
B:
	F = g + ap<<2 + D*12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	if G != 0 {
		goto C
	}
	aq = B
D:
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	bk = *(*int64)(unsafe.Add(a, uint32(aq)))
	o = g
	s = bk
	goto f
z:
	bi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	B = d
	g = y
	q = Z
	r = bi
	C = 1
	goto h
A:
	ap = int32(1) << (uint(32-base.I32_wrap_i64(q)&255) % 32)
	goto B
e:
	y = g
	z = z + 1
	am = D
	A = G
	an = E
	ao = C
	Z = q
	aa = r
	goto y
C:
	if G&-2 != e {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 != a1 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != a3 {
		goto e
	}
	aq = d + 8
	goto D
o:
	l = p
	I = o
	n = H
	goto d
q:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	a6 = Fn6899(m, c, int32(1)<<(uint(32-a5)%32))
	a = m.M
	b = m.StepsLeft
	if a6 == 2 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = 32 - as
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = int32(uint32(e) >> (uint(as) % 32))
	au = 2
	L = J + K<<(uint(au)%32)
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(av) < uint32(au) {
		goto E
	}
	ax = -1
	N = 1
	ay = K
	az = L
	aA = av
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA | O
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = (N + ay) & int32(int64(ax<<(uint(at)%32))^int64(ax))
	Q = aB + P<<2
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(O) < uint32(aC) {
		N = N + O
		ay = P
		az = Q
		aA = aC
		goto F
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = aB + int32(1)<<(uint(32-a7)%32)<<2 + P*12
	j = Q
	k = e
	goto a
E:
	if J != 0 {
		goto G
	}
	aw = 0
H:
	h = J + aw<<2 + K*12
	j = L
	k = e
	goto a
G:
	aw = int32(1) << (uint(at) % 32)
	goto H
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9 - aD
	h = l
	j = n
	k = e | aD
	goto a
s:
	R = aG
	goto t
u:
	aI = aH << (uint(aF) % 32)
	goto v
w:
	if S != 0 {
		goto I
	}
	aN = 0
J:
	h = S + aN<<2 + T*12
	j = U
	k = e
	goto a
I:
	aN = int32(1) << (uint(aK) % 32)
	goto J
}
func Fn7020(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, A, c, l, an int64
	var n, j, B, C, b, f, D, g, E, F, G, H, I, J, K, i int32
	var q, L, N, O, P, k, e, Q, R, S, T, r, U, s, V, t int32
	var W, X, Y, u, Z, aa, ab, v, ac, w, x, ad, ao, ae, h, ap int32
	var aq, ar, af, y, ag, ah, ai, o, p, as, aj, ak, at, au, al, am int32
	if 1073741824 < uint32(l1) {
		goto a
	}
	z = base.I64_extend_i32_u(l1) * 36
	if base.I32_wrap_i64(int64(uint64(z)>>32)) != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = d - 1
	j = Fn1061(m, base.I32_wrap_i64(z))
	a = m.M
	d = m.StepsLeft
	if j == 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	B = l1 & 7
	C = j + l1<<2
	if uint32(l1) < 8 {
		goto e
	}
	b = C
	f = j
	D = l1 & 2147483640
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	E = 32
	*(*int64)(unsafe.Add(a, uint32(b+E))) = c
	F = 8
	*(*int32)(unsafe.Add(a, uint32(f+F))) = g
	*(*int64)(unsafe.Add(a, uint32(b+88))) = c
	*(*int64)(unsafe.Add(a, uint32(b+80))) = c
	*(*int64)(unsafe.Add(a, uint32(b+72))) = c
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int32)(unsafe.Add(a, uint32(f+12))) = g
	*(*int64)(unsafe.Add(a, uint32(b+120))) = c
	*(*int64)(unsafe.Add(a, uint32(b+112))) = c
	*(*int64)(unsafe.Add(a, uint32(b+104))) = c
	*(*int64)(unsafe.Add(a, uint32(b+96))) = c
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g
	*(*int64)(unsafe.Add(a, uint32(b+152))) = c
	*(*int64)(unsafe.Add(a, uint32(b+144))) = c
	*(*int64)(unsafe.Add(a, uint32(b+136))) = c
	*(*int64)(unsafe.Add(a, uint32(b+128))) = c
	*(*int32)(unsafe.Add(a, uint32(f+20))) = g
	*(*int64)(unsafe.Add(a, uint32(b+184))) = c
	*(*int64)(unsafe.Add(a, uint32(b+176))) = c
	*(*int64)(unsafe.Add(a, uint32(b+168))) = c
	*(*int64)(unsafe.Add(a, uint32(b+160))) = c
	*(*int32)(unsafe.Add(a, uint32(f+24))) = g
	*(*int64)(unsafe.Add(a, uint32(b+216))) = c
	*(*int64)(unsafe.Add(a, uint32(b+208))) = c
	*(*int64)(unsafe.Add(a, uint32(b+200))) = c
	*(*int64)(unsafe.Add(a, uint32(b+192))) = c
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g
	*(*int64)(unsafe.Add(a, uint32(b+248))) = c
	*(*int64)(unsafe.Add(a, uint32(b+240))) = c
	*(*int64)(unsafe.Add(a, uint32(b+232))) = c
	*(*int64)(unsafe.Add(a, uint32(b+224))) = c
	G = f + E
	H = b + 256
	I = D - F
	if I != 0 {
		b = H
		f = G
		D = I
		goto f
	}
	if B == 0 {
		goto d
	}
	J = H
	K = G
g:
	i = J
	q = K
	L = B
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = l
	N = L - 1
	if N != 0 {
		i = i + 32
		q = q + 4
		L = N
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto i
	}
	O = base.I32_clz(l1 - 1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(O) | A&-256 + 256
	if n != 0 {
		goto k
	}
l:
	m.StepsLeft = d - 1
	Fn1062(m, n)
	a = m.M
	d = m.StepsLeft
a:
	m.StepsLeft = d
	return
e:
	J = C
	K = j
	goto g
i:
	O = 32
	goto j
k:
	P = int32(1) << (uint(32-base.I32_wrap_i64(A)&255) % 32)
	k = n
	e = n + P<<2
	Q = 0
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(R) < 2 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = 32 - S
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = R & -2
	s = int32(uint32(U) >> (uint(S) % 32))
	V = 2
	t = r + s<<(uint(V)%32)
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(W) < uint32(V) {
		goto n
	}
	Y = -1
	u = 1
	Z = t
	aa = s
	ab = W
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab | v
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = (u + aa) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	x = ac + w<<2
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(v) < uint32(ad) {
		u = u + v
		Z = x
		aa = w
		ab = ad
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = x
	h = ac + int32(1)<<(uint(32-ao)%32)<<2 + w<<5
p:
	*(*int32)(unsafe.Add(a, uint32(ae))) = U
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ar
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = e + 16
	if af == y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
c:
	at = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(au) < 2 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al == y {
		goto b
	}
	m.StepsLeft = d - 1
	Fn1062(m, al)
	a = m.M
	d = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	am = Q + 1
	if am != P {
		k = k + 4
		e = e + 32
		Q = am
		goto m
	}
	goto l
n:
	if r != 0 {
		goto r
	}
	X = 0
s:
	ae = t
	h = r + X<<2 + s<<5
	goto p
r:
	X = int32(1) << (uint(T) % 32)
	goto s
q:
	ag = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = ag
	p = ai
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	an = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = an
	aj = 12
	ak = p + aj
	if uint32(ak) < uint32(ai+ah*12) {
		o = o + aj
		p = ak
		goto t
	}
	goto c
	goto c
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bV, c, aa, aB, ab, bW, l, ac, aC, aD, bX, ad, bY, aE, C, bZ int32
	var n, aF, D, ae, af, aG, b0, aH, aI, E, aJ, aK, F, b1, aL, b2 int32
	var b3, G, aM, aN, b4, aO, b5, ag, b6, aP, H, b7, o, b8, s, I int32
	var aQ, j, p, t, aR, ah, aS, aT, aU, aV, ai, aW, aX, J, u, aY int32
	var K, aZ, a0, L, b9, a1, ca, cb, N, a2, a3, cc, a4, a5, O, a6 int32
	var cd, ce, aj, cf, a7, ak, a8, v, cg, d, a9, ba, bb, bc, ch, al int32
	var ci, cj, ck, bd, cl, w, cm, e, be, bf, bg, bh, cn, am, co, cp int32
	var cq, bi, cr, cs, x, q, ct, cu, y, P, cv, bj, bk, cw, an, bl int32
	var cx, bm, cy, cz, cA, cB, cC, cD, bn, bo, bp, bq, cE, h, i, cF int32
	var Q, ao, R, br, cG, cH, bs, bt, bu, S, cI, bv, bw, k, cJ, z int32
	var A, g, ap, T, bx, cK, cL, cM, by, bz, aq, ar, bA, bB, U, bC int32
	var as, bD, at, V, cN, W, B, bE, bF, bG, cO, cP, bH, au, cQ, cR int32
	var bI, av, cS, aw, bJ, ax, cT, ay, bK, cU, cV, cW, cX, cY, cZ, f int32
	var c0, bL, c1, c2, bM, r, az, bN, X, Y, c3, c4, bO, c5, aA, c6 int32
	var c7, c8, c9 int32
	var bP, bQ, Z, da, bR, bS, bT, db, bU int64
	bV = m.G0
	c = bV - 128
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aB&16 == 0 {
		goto j
	}
	l = aa
	ac = aB
k:
	aC = l + 8
	aD = ac & 64
	if ac&1024 != 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aD != 0 {
		goto m
	}
	ag = b5
n:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ag
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ag + b6<<1
	aP = c + 32
	H = c + 72
	b7 = m.G0
	o = b7 - 16
	m.G0 = o
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	I = b8 - s
	if 2 <= uint32(I) {
		goto o
	}
	K = 0
p:
	aZ = K + 1
	m.StepsLeft = b - 1
	a0 = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto q
	}
	N = a0
	a2 = I
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = int32(uint32(a2) >> 1)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	if s != 0 {
		goto s
	}
	a3 = 2
t:
	m.StepsLeft = b - 1
	Fn324(m, a3, o+12, N, o+8)
	a = m.M
	b = m.StepsLeft
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(N+K))) = uint8(cc)
	a4 = N
u:
	*(*int32)(unsafe.Add(a, uint32(aP))) = a4
	m.G0 = o + 16
	a5 = aP
v:
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	if O != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = c + 128
	m.StepsLeft = b
	return
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+20)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[8])))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(ce)+36)))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Z
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+119)) = aj
	cf = base.B2i32(bP != bQ|-489626271744)
	if bP != bQ|-489626271744 {
		goto A
	}
	a7 = 653
B:
	if a6 != 0 {
		goto C
	}
	ak = a7
D:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ak
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a6|cf == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	w = 0
	cm = m.G0
	e = cm - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = c
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = w
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = l0 + 184
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = be + 7456
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 12
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bf != 0 {
		goto F
	}
G:
	am = 1
e:
	co = *(*int32)(unsafe.Add(a, uint32(l0+am<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+124))
	m.StepsLeft = b - 1
	cq = Fn6541(m, e+12, ak, 3, c+72, cp)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if bi != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn3107(m, e+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 128
L:
	cs = m.G0
	x = cs - 16
	m.G0 = x
	q = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if q == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	y = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q + y
	m.StepsLeft = b - 1
	P = Fn313(m, q, y)
	a = m.M
	b = m.StepsLeft
	if P != y {
		goto N
	}
	bk = 0
O:
	m.StepsLeft = b - 1
	cw = Fn5985(m, l0, x+8, bk)
	a = m.M
	b = m.StepsLeft
	an = cw
P:
	m.G0 = x + 16
	bl = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = an
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cx
	if an == 0 {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(bm+48)))
	if bR&-4294967296 == -523986010112 {
		h = 8601320
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bR))+36))
	bS = *(*int64)(unsafe.Add(a, uint32(cy+24)))
	if bS&-4294967296 == -523986010112 {
		goto R
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bS))+60))
	if bq == bp {
		h = bp
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = cE
b:
	m.StepsLeft = b - 1
	i = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + h
	cF = m.G0
	Q = cF - 16
	m.G0 = Q
	ao = i & 2147483632
	if ao != 0 {
		goto S
	}
T:
	bt = i & 15
	if bt == 0 {
		k = i
		goto c
	}
	bu = bt
	S = ao
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(h+S))))
	if cI < 0 {
		goto V
	}
	bv = 1
	bw = bu - bv
	if bw != 0 {
		bu = bw
		S = S + bv
		goto U
	}
	k = i
c:
	m.G0 = Q + 16
	if k != i {
		goto W
	}
	bF = 0
X:
	m.StepsLeft = b - 1
	bG = Fn5985(m, l0, c+32, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cO
	if bG == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cP
	bH = 8637760
	au = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	cR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	bI = Fn6532(m, l0, 7, bH, c+56, au, cQ, cR, au, c+68, 25494920, bH)
	a = m.M
	b = m.StepsLeft
	if bI == au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	bT = base.I64_extend_i32_u(bI) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bT
	av = l0 + 1104
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if av == cS {
		goto aa
	}
	bU = bT
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = bU
	ax = l0 + 1128
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ax == cT {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
af:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	f = c + 72
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	if c0&4 == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bL == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	c2 = c1 & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(c2)
f:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bM
	r = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bM
	if r != 0 {
		goto ah
	}
ai:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if c6&1 != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto y
j:
	m.StepsLeft = b - 1
	ab = Fn5955(m, aa, l0)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ab
	ac = bW
	goto k
l:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aD != 0 {
		goto al
	}
	ad = bX
am:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	bY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad + bY
	aE = c + 32
	C = c + 72
	bZ = m.G0
	n = bZ - 16
	m.G0 = n
	aF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aF - D
	if ae != 0 {
		goto an
	}
	E = 0
ao:
	aJ = E + 1
	m.StepsLeft = b - 1
	aK = Fn1061(m, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto ap
	}
	G = aK
	aM = ae
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	if D != 0 {
		goto ar
	}
	aN = 1
as:
	m.StepsLeft = b - 1
	Fn317(m, aN, n+12, G, n+8)
	a = m.M
	b = m.StepsLeft
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+E))) = uint8(b4)
	aO = G
at:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aO
	m.G0 = n + 16
	a5 = aE
	goto v
al:
	ad = aC
	goto am
an:
	af = D
	aG = ae
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aH = aG + int32(uint32(b0)>>7)
	aI = af + 1
	if uint32(aI) < uint32(aF) {
		af = aI
		aG = aH
		goto au
	}
	E = aH
	goto ao
ap:
	F = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	aL = Fn5610(m, b1, F, aJ, F, l0)
	a = m.M
	b = m.StepsLeft
	if aL == F {
		aO = F
		goto at
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	G = aL
	aM = b2 - b3
	goto aq
ar:
	aN = D
	goto as
m:
	ag = aC
	goto n
o:
	aQ = s + I&-2
	j = s
	p = int32(uint32(I) >> 1)
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(t) < 128 {
		J = j
		u = p
		goto d
	}
	if t&63488 != 55296 {
		goto aw
	}
	aR = 56320
	if t&aR != aR {
		goto ax
	}
ay:
	J = j
	u = p + 2
d:
	aY = J + 2
	if uint32(aY) < uint32(aQ) {
		j = aY
		p = u
		goto av
	}
	K = u
	goto p
az:
	J = j
	u = p + 2
	goto d
g:
	ai = int32(uint32(aU) >> 11)
	aW = aT
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aW + 1
	if ai != 0 {
		ai = int32(uint32(ai) >> 5)
		aW = aX
		goto aA
	}
	J = aV
	u = aX
	goto d
aw:
	aT = p
	aU = t
	aV = j
	goto g
aB:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if aS&64512 != 56320 {
		goto az
	}
	aT = p - 1
	aU = t<<10 + aS - 56613888
	aV = ah
	goto g
ax:
	ah = j + 2
	if ah != aQ {
		goto aB
	}
	goto ay
q:
	L = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	a1 = Fn5610(m, b9, L, aZ, L, l0)
	a = m.M
	b = m.StepsLeft
	if a1 == L {
		a4 = L
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	N = a1
	a2 = ca - cb
	goto r
s:
	a3 = s
	goto t
A:
	a7 = 651
	goto B
C:
	ak = 652
	goto D
E:
	da = *(*int64)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	v = 0
	cg = m.G0
	d = cg - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = c + 16
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l0 + 184
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = a9 + 7456
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 12
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ba != 0 {
		goto aC
	}
aD:
	al = 1
h:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+al<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+124))
	m.StepsLeft = b - 1
	ck = Fn6541(m, d+12, 653, 3, c+72, cj)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto aE
	}
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if bd != 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	Fn3107(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 128
	goto L
aC:
	bb = 2
	bc = *(*int32)(unsafe.Add(a, uint32(a9)+568))
	if bc == 0 {
		al = bb
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ba)+296))
	if ch != bc {
		al = bb
		goto h
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+120))
	m.StepsLeft = b - 1
	Fn3111(m, d+12, bd, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
	goto aH
F:
	bg = 2
	bh = *(*int32)(unsafe.Add(a, uint32(be)+568))
	if bh == 0 {
		am = bg
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bf)+296))
	if cn != bh {
		am = bg
		goto e
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+120))
	m.StepsLeft = b - 1
	Fn3111(m, e+12, bi, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = 0
	goto K
aI:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[54])))
	an = cu
	goto P
N:
	if uint32(y) < uint32(P) {
		goto aI
	}
	m.StepsLeft = b - 1
	cv = Fn331(m, q+P, y-P)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto aJ
	}
	bj = 2
aK:
	bk = bj
	goto O
aJ:
	bj = 1
	goto aK
Q:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ag
R:
	cz = *(*int32)(unsafe.Add(a, uint32(bm - -64)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+16)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+288))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if bn != 0 {
		goto aL
	}
	bo = 8592562
aM:
	h = bo
	goto b
aL:
	bo = bn
	goto aM
S:
	R = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = h + R
	m.StepsLeft = b - 1
	cG = Fn311(m, br)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto aO
	}
	bs = R + 16
	if ao != bs {
		R = bs
		goto aN
	}
	goto T
aO:
	m.StepsLeft = b - 1
	Fn312(m, Q+8, br)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	k = cH + R
	goto c
V:
	k = S
	goto c
W:
	if uint32(i) < uint32(k) {
		goto z
	}
	cJ = m.G0
	z = cJ - 16
	m.G0 = z
	A = h + k
	g = i - k
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = g & -16
	if ap != 0 {
		goto aQ
	}
aR:
	bz = g & 15
	if bz != 0 {
		goto aS
	}
	B = 1
a:
	m.G0 = z + 16
	if B != 0 {
		goto aT
	}
	bE = 2
aU:
	bF = bE
	goto X
aV:
	m.StepsLeft = b - 1
	Fn237(m, V, g, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	Fn226(m, W, g, g, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = 0
	if bD&254 != 194 {
		B = at
		goto a
	}
	V = as + 1
	if V == g {
		B = at
		goto a
	}
	if uint32(g) <= uint32(V) {
		goto aV
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(A+V))))
	if -64 <= cN {
		B = at
		goto a
	}
	W = as + 2
	if uint32(W) <= uint32(g) {
		goto aX
	}
	goto aW
aQ:
	T = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = A + T
	m.StepsLeft = b - 1
	cK = Fn311(m, bx)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto aZ
	}
	by = T + 16
	if ap != by {
		T = by
		goto aY
	}
	goto aR
aZ:
	m.StepsLeft = b - 1
	Fn312(m, z+8, bx)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	as = cL + T
	bD = cM
	goto i
aS:
	aq = A + g&2147483632
	ar = ap
	bA = bz
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if bB < 0 {
		as = ar
		bD = bB
		goto i
	}
	U = 1
	bC = bA - U
	if bC != 0 {
		aq = aq + U
		ar = ar + U
		bA = bC
		goto a0
	}
	B = U
	goto a
aX:
	A = A + W
	g = g - W
	goto aP
aT:
	bE = 1
	goto aU
Y:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto af
Z:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ae
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aw + 3936
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+3940)) = av
	db = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bU = db
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ay + 3816
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bK
	*(*int32)(unsafe.Add(a, uint32(bK))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+3820)) = ax
	goto ad
ah:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bN != 0 {
		goto a1
	}
	aA = az
a2:
	if r+12 != aA {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto ai
a1:
	X = az
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	if Y != 0 {
		goto a6
	}
a7:
	bO = X + 4
	if uint32(bO) < uint32(az+bN<<2) {
		X = bO
		goto a5
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = c5
	goto a2
a6:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	if c3&1 != 0 {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto a9
a3:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto a4
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	c9 = c8 & 254
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(c9)
	goto ak
}
func Fn7068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, i, d, ab, bm, p, l, x, ac, ad, y, z, ae, A, B, q int32
	var bn, af, ag, ah, bo, ai, C, D, E, g, aj, bp, bq, br, ak, bs int32
	var e, al, bt, am, an, ao, ap, aq, ar, as, at, bu, au, bv, av, F int32
	var aw, ax, G, r, bw, ay, az, bx, by, s, aA, aB, H, h, aC, bz int32
	var bA, bB, aD, bC, f, aE, bD, aF, aG, aH, aI, aJ, aK, aL, aM, bE int32
	var aN, t, bF, aO, bG, I, bH, aP, bI, aQ, bJ, n, aR, J, aS, aT int32
	var K, bK, aU, bL, bM, bN, aV, aW, bO, bP, aX, aY, bQ, c, aZ, L int32
	var a0, a1, j, u, a2, N, a3, O, a4, a5, P, bR, a6, a7, Q, R int32
	var a8, S, a9, ba, bb, bS, k, T, U, V, W, bc, bd, X, bT, bU int32
	var be, bf, bV, bW, bX, bg, bh, bi, bj, bY, Y int32
	var bk, bZ, b0, b1, Z, aa, b2, b3, v, w, b4, o int64
	_ = bH
	bl = m.G0
	i = bl - 16
	m.G0 = i
	d = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == bm {
		goto o
	}
	aO = ab
p:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bG+aO<<2))) = I
	if I != 0 {
		goto q
	}
r:
	aP = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bI + aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if bJ == 0 {
		Y = aP
		goto f
	}
	n = l0 + 32
	aR = aQ
	J = 16
	aS = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aR + J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bK == K {
		goto t
	}
	aV = aT
	aW = K
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(bO+aW<<2))) = aV
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bP + aX
	aY = i + 8
	bQ = m.G0
	c = bQ - 32
	m.G0 = c
	aZ = -2
	L = i + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	a1 = a0 * -480352335
	if uint32(a1) <= uint32(aX) {
		goto v
	}
	j = a1 & aZ
w:
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u == 0 {
		goto x
	}
	bk = *(*int64)(unsafe.Add(a, uint32(n)))
	a2 = base.I32_wrap_i64(bk) & 255
	N = int32(uint32(j) >> (uint(a2) % 32))
	a3 = 2
	O = u + N<<(uint(a3)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	a4 = 32 - a2
	a5 = u + int32(1)<<(uint(a4)%32)<<(uint(a3)%32) + N<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto y
	}
	if P&-2 != j {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bR != a0 {
		goto g
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = b0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	bf = base.I32_wrap_i64(o)
	if bf == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>32)))))
	if uint32(bV) < 2 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bW
	bg = 1
z:
	m.G0 = c + 32
	if bg == 0 {
		goto b
	}
	bh = 1
	bi = aS + bh
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(bi) < uint32(bY) {
		aR = bj
		J = J + 312
		aS = bi
		goto s
	}
	Y = bh
f:
	m.G0 = i + 16
	m.StepsLeft = b
	return Y
b:
	Y = 0
	goto f
o:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 4 {
		goto A
	}
	av = 0
	m.StepsLeft = b - 1
	F = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if F == av {
		t = av
		goto c
	}
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax != 0 {
		goto B
	}
	s = aw
	aA = 0
C:
	aB = s + aA<<2
	if uint32(s) < uint32(aB) {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
F:
	t = 1
c:
	if t == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = bF
	goto p
A:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto G
	}
	if 268435455 < uint32(l) {
		t = 0
		goto c
	}
	x = 1
	ac = 3
	ad = l << (uint(ac) % 32)
	y = l
	z = l<<(uint(x)%32) | base.B2i32(uint32(ac) < uint32(x<<(uint(0-base.I32_clz(ad-x))%32)-ad))
H:
	ae = 0
	m.StepsLeft = b - 1
	A = Fn1061(m, z<<2)
	a = m.M
	b = m.StepsLeft
	if A == ae {
		t = ae
		goto c
	}
	if y == 0 {
		goto I
	}
	B = A
	q = p
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	af = 4
	ag = q + af
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = ah + bo<<2
	if uint32(ag) < uint32(ai) {
		B = B + af
		q = ag
		goto J
	}
	C = ah
	D = ai
K:
	if uint32(C) < uint32(D) {
		goto L
	}
M:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	goto F
G:
	y = 0
	z = 1
	goto H
I:
	C = p
	D = p + y<<2
	goto K
L:
	E = C
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		goto i
	}
	aj = 1
	bp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(aj)))
	if bp != aj {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bq == 1 {
		goto O
	}
P:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ak != 0 {
		goto Q
	}
R:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bs != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
i:
	au = E + 4
	if uint32(au) < uint32(D) {
		E = au
		goto N
	}
	goto M
O:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(br)
	m.StepsLeft = b - 1
	Fn3820(m, g)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto R
S:
	e = g
	al = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+31))))
	switch bt - 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
d:
	at = al + 1
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(at) < uint32(bu) {
		e = e + 312
		al = at
		goto U
	}
	goto T
j:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto d
W:
	ao = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if ao != 4 {
		goto X
	}
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if ap != e+76 {
		goto Z
	}
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if aq != e+56 {
		goto ab
	}
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if ar == 16 {
		goto d
	}
	as = ar
	goto j
V:
	am = *(*int32)(unsafe.Add(a, uint32(e+176)))
	if am != e+192 {
		goto ad
	}
ae:
	an = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if an != e+48 {
		as = an
		goto j
	}
	goto d
ad:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto ae
X:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto ac
B:
	G = F
	r = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ay = 4
	az = r + ay
	if uint32(az) < uint32(ax<<2+4) {
		G = G + ay
		r = az
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bx
	aA = by
	goto C
D:
	H = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	if h == 0 {
		goto k
	}
	aC = 1
	bz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(aC)))
	if bz != aC {
		goto k
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bA == 1 {
		goto ah
	}
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aD != 0 {
		goto aj
	}
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bC != 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
k:
	aN = H + 4
	if uint32(aN) < uint32(aB) {
		H = aN
		goto ag
	}
	goto E
ah:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(bB)
	m.StepsLeft = b - 1
	Fn3820(m, h)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto ak
al:
	f = h
	aE = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f+31))))
	switch bD - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
e:
	aM = aE + 1
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aM) < uint32(bE) {
		f = f + 312
		aE = aM
		goto an
	}
	goto am
l:
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto e
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if aH != 4 {
		goto aq
	}
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if aI != f+76 {
		goto as
	}
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if aJ != f+56 {
		goto au
	}
av:
	aK = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if aK == 16 {
		goto e
	}
	aL = aK
	goto l
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(f+176)))
	if aF != f+192 {
		goto aw
	}
ax:
	aG = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if aG != f+48 {
		aL = aG
		goto l
	}
	goto e
aw:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto ax
aq:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto av
q:
	bH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(int32(1))))
	goto r
t:
	aU = 3
	m.StepsLeft = b - 1
	bL = Fn11080(m, l0+20, 1, 4, 2, aU, aU, 268435455)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = bN
	aW = bM
	goto u
v:
	j = aZ
	goto w
a:
	m.StepsLeft = b - 1
	bX = Fn7078(m, n, c+8, L, aY)
	a = m.M
	b = m.StepsLeft
	bg = bX
	goto z
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
y:
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = bZ
	goto h
g:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(a6)
	a7 = -1
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = u
	R = P
	a8 = N
	S = 1
	a9 = O
	ba = a6
	Z = bk
	aa = b1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = c + 8
	if ba != 0 {
		k = Q
		T = bb
		v = Z
		w = aa
		U = 1
		goto m
	}
	if R == 1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = R | 1
	b3 = *(*int64)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	k = bS
	T = c + 24
	v = b3
	w = aa
	U = 0
m:
	V = (a8 + S) & int32(int64(a7<<(uint(a4)%32))^int64(a7))
	W = k + V<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	if k != 0 {
		goto aA
	}
	bc = 0
aB:
	bd = k + bc<<2 + V<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bd
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto aC
	}
	be = T
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	b4 = *(*int64)(unsafe.Add(a, uint32(be)))
	o = b4
	goto h
az:
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	k = Q
	T = bb
	v = Z
	w = b2
	U = 1
	goto m
aA:
	bc = int32(1) << (uint(32-base.I32_wrap_i64(v)&255) % 32)
	goto aB
n:
	Q = k
	R = X
	a8 = V
	S = S + 1
	a9 = W
	ba = U
	Z = v
	aa = w
	goto ay
aC:
	if X&-2 != j {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bd)))
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if bT != bU {
		goto n
	}
	be = c + 24
	goto aD
}
func Fn7140(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aO, A, aP, aQ, S, T, U, V, W, k, aR, X, Y, Z, aS int32
	var B, aT, aU, aV, aW, aa, d, aX, g, ab, aY, o, aZ, C, ac, ad int32
	var ae, a0, af, a1, a2, p, D, ag, ah, ai, a3, aj, a4, a5, q, E int32
	var ak, al, am, a6, an, a7, F, i, a8, f, b, G, a9, h, ao, ba int32
	var r, bb, H, ap, aq, ar, bc, as, bd, be, s, I, at, au, av, bf int32
	var aw, bg, bh, t, J, ax, ay, az, bi, aA, bj, K, L, l, v, aB int32
	var bk, bl, aC, bm, aD, w, N, aE, bn, bo, bp, O, bq, aF, P, aG int32
	var br, x, bs, bt, y, bu int32
	var aH, Q, aI, aJ, aK, e, j, z, aL, R, n, aM, aN int64
	u = 1
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aO != u {
		k = u
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aP) < 2 {
		k = u
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aQ == 4 {
		k = u
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3880)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(T) < uint32(U) {
		goto f
	}
	V = U
g:
	W = V << 1
	if W == 0 {
		P = S
		goto b
	}
	k = W
a:
	aH = base.I64_extend_i32_u(k) * 2288
	if base.B2i32(int64(uint64(aH)>>32) == 0) == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = 0
	m.StepsLeft = c - 1
	Y = Fn1061(m, base.I32_wrap_i64(aH))
	a = m.M
	c = m.StepsLeft
	if Y == X {
		P = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3964)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+3956)) = Y
	Z = k
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+3960))
	B = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+3960)) = B
	if B == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+3956))
	aa = 2288
	d = aW + B*aa
	*(*int32)(unsafe.Add(a, uint32(d-2268))) = l0 + 3888
	*(*int32)(unsafe.Add(a, uint32(d-2272))) = aV
	*(*int32)(unsafe.Add(a, uint32(d-2276))) = aT
	*(*int32)(unsafe.Add(a, uint32(d-2280))) = aR
	*(*int32)(unsafe.Add(a, uint32(d-2284))) = aU
	*(*int32)(unsafe.Add(a, uint32(d-aa))) = 25519632
	aX = *(*int32)(unsafe.Add(a, _consts[56]))
	g = d - 2264
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-2224))) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d-2216))) = aX
	ab = 65536
	aY = m.G0
	o = aY - 16
	m.G0 = o
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aZ != 0 {
		goto c
	}
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a2 != 0 {
		goto l
	}
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a5 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ab
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	m.G0 = o + 16
	aI = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d-2068))) = aI
	*(*int32)(unsafe.Add(a, uint32(d-2212))) = d - 2200
	*(*int64)(unsafe.Add(a, uint32(d-2208))) = aI
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d-1860))) = i
	*(*int32)(unsafe.Add(a, uint32(d-2072))) = d - 2060
	*(*int32)(unsafe.Add(a, uint32(d-1848))) = i
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(d-1868))) = aJ
	*(*int32)(unsafe.Add(a, uint32(d-1836))) = i
	aK = 28
	*(*int64)(unsafe.Add(a, uint32(d-1856))) = aK
	*(*int64)(unsafe.Add(a, uint32(d-1816))) = 17179869184
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d-1832))) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(d-1844))) = aK
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d-1808))) = e
	*(*int64)(unsafe.Add(a, uint32(d-1824))) = aJ
	*(*int64)(unsafe.Add(a, uint32(d-1796))) = e
	f = 4
	*(*int32)(unsafe.Add(a, uint32(d-1800))) = f
	j = 27
	*(*int64)(unsafe.Add(a, uint32(d-1784))) = j
	*(*int32)(unsafe.Add(a, uint32(d-1768))) = i
	*(*int64)(unsafe.Add(a, uint32(d-1776))) = e
	*(*int64)(unsafe.Add(a, uint32(d-1756))) = e
	*(*int32)(unsafe.Add(a, uint32(d-1760))) = f
	b = d - 1744
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	z = 4
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = f
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d-1064))) = G
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(d-1072))) = aL
	*(*int32)(unsafe.Add(a, uint32(d-1052))) = G
	*(*int64)(unsafe.Add(a, uint32(d-1060))) = aL
	a9 = *(*int32)(unsafe.Add(a, _consts[57]))
	h = d - 1048
	R = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(d-1008))) = G
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(d-1000))) = a9
	ao = 4096
	ba = m.G0
	r = ba - 16
	m.G0 = r
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bb != 0 {
		goto d
	}
p:
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if be != 0 {
		goto q
	}
r:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bh != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ao
	K = 0
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	m.G0 = r + 16
	L = d - 968
	n = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = n
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d-976))) = l
	*(*int64)(unsafe.Add(a, uint32(d-984))) = n
	*(*int64)(unsafe.Add(a, uint32(d-992))) = 27
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d-936))) = l
	*(*int32)(unsafe.Add(a, uint32(d-924))) = l
	*(*int64)(unsafe.Add(a, uint32(d-944))) = 16
	*(*int32)(unsafe.Add(a, uint32(d-912))) = l
	*(*int64)(unsafe.Add(a, uint32(d-932))) = 8
	*(*int32)(unsafe.Add(a, uint32(d-900))) = l
	aM = 4
	*(*int64)(unsafe.Add(a, uint32(d-920))) = aM
	aN = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d-892))) = aN
	*(*int64)(unsafe.Add(a, uint32(d-908))) = aM
	*(*int32)(unsafe.Add(a, uint32(d-896))) = d - 884
	*(*int64)(unsafe.Add(a, uint32(d-400))) = aN
	*(*int32)(unsafe.Add(a, uint32(d-404))) = d - 392
	*(*uint8)(unsafe.Add(a, uint32(d-40))) = uint8(l)
	v = d - 36
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(v))) = n
	aB = Z - 1
	if aB != 0 {
		Z = aB
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+3976))
	if uint32(k) <= uint32(bk) {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+3972))
	aC = 3
	m.StepsLeft = c - 1
	bm = Fn11080(m, l0+3968, k-bl, 4, 2, aC, aC, 268435455)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto e
	}
	m.StepsLeft = c
	return 0
u:
	bt = m.G0
	y = bt - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	m.StepsLeft = c - 1
	bu = Fn10873(m, 8584077, y)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aG = 0
	br = m.G0
	x = br - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	m.StepsLeft = c - 1
	bs = Fn10873(m, 8584077, x)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = c
	return P
f:
	V = T
	goto g
h:
	m.StepsLeft = c
	return 0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ae != 0 {
		goto v
	}
	af = ad
w:
	if af == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	m.StepsLeft = c - 1
	Fn2133(m, C)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a1 != 0 {
		goto c
	}
	goto k
v:
	m.StepsLeft = c - 1
	Fn2133(m, ae)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	af = a0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto y
l:
	p = g + 8
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ai != 0 {
		goto A
	}
	aj = ah
B:
	if aj == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = c - 1
	Fn2133(m, D)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a4 != 0 {
		goto z
	}
	goto m
A:
	m.StepsLeft = c - 1
	Fn2133(m, ai)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = a3
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto D
n:
	q = g + 16
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if am != 0 {
		goto F
	}
	an = al
G:
	if an == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	m.StepsLeft = c - 1
	Fn2133(m, E)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a7 != 0 {
		goto E
	}
	goto o
F:
	m.StepsLeft = c - 1
	Fn2133(m, am)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	an = a6
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto I
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if ar != 0 {
		goto J
	}
	as = aq
K:
	if as == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	m.StepsLeft = c - 1
	Fn2133(m, H)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bd != 0 {
		goto d
	}
	goto p
J:
	m.StepsLeft = c - 1
	Fn2133(m, ar)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	as = bc
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto M
q:
	s = h + 8
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if av != 0 {
		goto O
	}
	aw = au
P:
	if aw == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	m.StepsLeft = c - 1
	Fn2133(m, I)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bg != 0 {
		goto N
	}
	goto r
O:
	m.StepsLeft = c - 1
	Fn2133(m, av)
	a = m.M
	c = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = bf
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto R
s:
	t = h + 16
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if az != 0 {
		goto T
	}
	aA = ay
U:
	if aA == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	m.StepsLeft = c - 1
	Fn2133(m, J)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bj != 0 {
		goto S
	}
	goto t
T:
	m.StepsLeft = c - 1
	Fn2133(m, az)
	a = m.M
	c = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = bi
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto W
e:
	aD = 0
	w = aD
	N = aD
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+3960))
	if uint32(aE) <= uint32(w) {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+3968))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+3972))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+3956))
	*(*int32)(unsafe.Add(a, uint32(bn+bo<<2))) = bp + N
	O = 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+3972))
	*(*int32)(unsafe.Add(a, uint32(l0)+3972)) = bq + O
	aF = w + O
	if k != aF {
		w = aF
		N = N + 2288
		goto X
	}
	P = O
	goto b
}
func Fn7402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, g, l, h, o, c, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, s, t, u, p, a7, J, ah, a8, ai, a9 int32
	var ba, e, v, aj, bb, bc, bd, ak, be, bf, bg, al, bh, w, K, am int32
	var bi, an, q, bj, n, i, r, d, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, bk, x, bl, y, z, A, L int32
	var bm, j, B, aF, bn, bo, bp, aG, bq, aH, N, br, f, aI, C, bs int32
	var aJ, bt, bu, bv, bw, bx, by, aK, aL, bz, bA, D, aM, bB, bC, bD int32
	var aN, bE, E, aO, O, aP, aQ, bF, aR, aS, F, aT, bG, bH, bI, aU int32
	var bJ, G, aV, bK, bL, bM, aW, bN, aX, aY, bO, bP, bQ, aZ, a0, P int32
	var bR, k, bS, H, bT, a1, bU, I, bV int32
	var a2, bW, Q, a3, a4, a5 int64
	a6 = m.G0
	g = a6 - 32
	m.G0 = g
	l = 8400648
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == c {
		e = l
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	S = c + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	T = R & 255
	if 0 <= R {
		goto k
	}
	if o == S {
		e = l
		goto a
	}
	U = T & 127
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	W = c + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	X = V & 255
	if 0 <= V {
		goto l
	}
	if o == W {
		e = l
		goto a
	}
	Y = X<<7&16256 | U
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	aa = c + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	ab = Z & 255
	if 0 <= Z {
		goto m
	}
	if o == aa {
		e = l
		goto a
	}
	ac = ab<<14&2080768 | Y
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	ae = c + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	af = ad & 255
	if 0 <= ad {
		goto n
	}
	if o == ae {
		e = l
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c + 5
	if 15 < uint32(ag) {
		e = l
		goto a
	}
	p = af<<21&266338304 | ag<<28 | ac
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if uint32(ah) <= uint32(p) {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ai = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+p<<(uint(ai)%32))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+15)))
	if ba == ai {
		w = p
		K = ah
		am = J
		goto q
	}
	e = 8507591
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aj != 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = bb + bc - bd
s:
	m.StepsLeft = b - 1
	be = Fn7050(m, v, ak, e)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+24))
	w = bf
	K = bh
	am = al
q:
	if uint32(w) < uint32(K) {
		goto u
	}
	bk = m.G0
	x = bk - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.StepsLeft = b - 1
	bl = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bl
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a1 = 0
	bU = m.G0
	I = bU - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	m.StepsLeft = b - 1
	bV = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bS = m.G0
	H = bS - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(H))) = O
	m.StepsLeft = b - 1
	bT = Fn10873(m, 8584077, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bT
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = g + 32
	m.StepsLeft = b
	return k
d:
	p = int32(int64(t<<(uint(s)%32)) | int64(u))
	goto o
k:
	s = 0
	t = T
	u = 0
	goto d
l:
	s = 7
	t = X
	u = U
	goto d
m:
	s = 14
	t = ab
	u = Y
	goto d
n:
	s = 21
	t = af
	u = ac
	goto d
p:
	e = 8517077
	goto a
r:
	ak = aj
	goto s
t:
	k = 0
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 510
	a2 = base.I64_extend_i32_u(q)<<9 | 201
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	aH = 0
	N = g + 24
	br = m.G0
	f = br - 32
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aI != 0 {
		goto x
	}
i:
	aO = 0
	m.StepsLeft = b - 1
	Fn10874(m, aO, aO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aF != 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = bn + bo - bp
z:
	m.StepsLeft = b - 1
	bq = Fn7050(m, B, aG, j)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto h
	}
	k = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	bm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(L) < uint32(bm) {
		goto h
	}
	j = 8517127
	goto c
e:
	L = int32(int64(A<<(uint(z)%32)) | int64(y))
	goto j
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bi = *(*int32)(unsafe.Add(a, uint32(am)+20))
	an = 2
	q = *(*int32)(unsafe.Add(a, uint32(bi+w<<(uint(an)%32))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	if bj != an {
		goto A
	}
	n = 8400866
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == d {
		j = n
		goto c
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ap = d + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	aq = ao & 255
	ar = 0
	if ar <= ao {
		goto B
	}
	if r == ap {
		j = n
		goto c
	}
	as = aq & 127
	at = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	au = d + 2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	av = at & 255
	if 0 <= at {
		goto C
	}
	if r == au {
		j = n
		goto c
	}
	aw = av<<7&16256 | as
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	ay = d + 3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ay
	az = ax & 255
	if 0 <= ax {
		goto D
	}
	if r == ay {
		j = n
		goto c
	}
	aA = az<<14&2080768 | aw
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aC = d + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aC
	aD = aB & 255
	if 0 <= aB {
		goto E
	}
	if r == aC {
		j = n
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 5
	if 15 < uint32(aE) {
		j = n
		goto c
	}
	L = aD<<21&266338304 | aE<<28 | aA
	goto j
B:
	y = ar
	z = 0
	A = aq
	goto e
C:
	y = as
	z = 7
	A = av
	goto e
D:
	y = aw
	z = 14
	A = az
	goto e
E:
	y = aA
	z = 21
	A = aD
	goto e
y:
	aG = aF
	goto z
F:
	if E == 0 {
		k = aH
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(aP) <= uint32(O) {
		goto w
	}
	aQ = 0
	bF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a4 = *(*int64)(unsafe.Add(a, uint32(bF+O<<4)))
	aR = int32(uint32(base.I32_wrap_i64(a4))>>1) & 255
	aS = aR - 121
	if base.B2i32(l3 == aQ)|base.B2i32(4294967293 < uint32(aS)) == aQ {
		goto G
	}
	if l3|base.B2i32(uint32(aS) < 4294967294) == 0 {
		goto H
	}
	aX = l0 + 16
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY == bO {
		goto I
	}
	aZ = aY
J:
	a0 = 1
	P = aZ + a0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	if P == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(aR-119) < 2 {
		goto K
	}
	a5 = a4
L:
	*(*int64)(unsafe.Add(a, uint32(bR+P<<3-8))) = a5
	k = a0
	goto b
f:
	m.G0 = f + 32
	goto F
g:
	Q = *(*int64)(unsafe.Add(a, uint32(N)))
	if Q&510 == 256 {
		E = 1
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(g+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aM == 0 {
		goto M
	}
	aN = aM
N:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = a3
	m.StepsLeft = b - 1
	bE = Fn7388(m, D, bA, aN, f+8, f)
	a = m.M
	b = m.StepsLeft
	E = bE
	goto f
x:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	aJ = bs + aI<<4
	bt = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	if C == bt {
		goto O
	}
	if C == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = *(*int64)(unsafe.Add(a, uint32(by+C<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(N))) = bW
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aK == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK - 1
	goto g
P:
	if C != 0 {
		goto Q
	}
	aL = 8485692
R:
	m.StepsLeft = b - 1
	bz = Fn7124(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto g
	}
	E = 0
	goto f
O:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aJ-4))))
	if bu != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 256
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bw+1) <= uint32(bv) {
		goto g
	}
	m.StepsLeft = b - 1
	bx = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto g
	}
	E = 0
	goto f
Q:
	aL = 8484990
	goto R
M:
	bB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = bB + bC - bD
	goto N
G:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aT != 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = bG + bH - bI
T:
	m.StepsLeft = b - 1
	bJ = Fn7050(m, F, aU, 8508049)
	a = m.M
	b = m.StepsLeft
	k = bJ
	goto b
S:
	aU = aT
	goto T
H:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aV != 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = bK + bL - bM
V:
	m.StepsLeft = b - 1
	bN = Fn7050(m, G, aW, 8508101)
	a = m.M
	b = m.StepsLeft
	k = bN
	goto b
U:
	aW = aV
	goto V
I:
	m.StepsLeft = b - 1
	bP = Fn11044(m, aX, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		k = aH
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = bQ
	goto J
K:
	a5 = 254
	goto L
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aG, b, aH, L, i, N, O, P, aI, aJ, aK, aL, Q, aM, R int32
	var aN, aO, S, T, k, aP, w, aQ, j, aR, U, V, q, aS, x, W int32
	var aT, n, r, aU, y, aV, aW, aX, aY, aZ, a0, a1, a2, a3, X, a4 int32
	var Y, a5, z, A, B, C, Z, a6, a7, aa, ab, ac, ad, a8, D, a9 int32
	var ba, ae, s, o, af, p, t, bb, E, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, d, ag, l, ah, bm, bn, ai, F, G, H, aj, bo, bp int32
	var bq, br, bs, ak, bt, e, bu, al, bv, am, an, bw, f, bx, by, I int32
	var ao, ap, bz, aq, bA, bB, bC, g, ar, as, bD, at, bE, bF, bG, h int32
	var au, av, bH, aw, bI, bJ, ax, bK, bL, bM, bN, bO, ay, u, bP, bQ int32
	var az, bR, bS, aA int32
	var bT, aB, aC, J, aD, aE, aF, bU, bV, bW, K, bX int64
	v = 0
	aG = m.G0
	b = aG - 112
	m.G0 = b
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT != -506806140923 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	N = b + 44
	O = l2 + 16
	P = *(*int32)(unsafe.Add(a, uint32(O+l1<<3)))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P != aI {
		goto l
	}
m:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aM = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	m.StepsLeft = c - 1
	R = Fn6851(m, l0, 25529680, N, b+48)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	if R == Q {
		u = v
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 52
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 | 1
	S = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if l1 != 0 {
		goto n
	}
	T = 8637704
o:
	k = b + 60
	m.StepsLeft = c - 1
	aP = Fn7583(m, l0, T, k)
	a = m.M
	c = m.StepsLeft
	if aP != 0 {
		goto p
	}
	D = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25380808
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S != ae {
		goto r
	}
s:
	if D == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(D) | -498216206336
	o = 0
	af = s + 16
	aC = *(*int64)(unsafe.Add(a, uint32(af)))
	if uint64(aC) < 18446743571198377984 {
		goto b
	}
	p = base.I32_wrap_i64(aC)
	t = p & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if bb != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if bc == 0 {
		goto b
	}
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(bd)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if be == 1 {
		goto t
	}
u:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[43])))
	m.StepsLeft = c - 1
	Fn3508(m, bj, p, bl)
	a = m.M
	c = m.StepsLeft
b:
	J = *(*int64)(unsafe.Add(a, uint32(b+48)))
	*(*int64)(unsafe.Add(a, uint32(af))) = J
	if uint64(J) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ag != s {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(o) < uint32(l) {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ai = bn + l
	if uint32(ai) < uint32(o) {
		goto f
	}
	F = 1
	G = ai
w:
	if uint32(o) < uint32(l) {
		goto x
	}
	H = l
y:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = H
	if uint32(F) < uint32(G) {
		goto z
	}
	aj = F
A:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aj - H
B:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aD = -541165879296
	if uint32(l1) < 2 {
		K = aD
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aF = aE & -4294967296
	if aF == -523986010112 {
		K = aD
		goto g
	}
	if aF != -498216206336 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	am = base.I32_wrap_i64(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	if am == 0 {
		ay = an
		goto h
	}
	bw = m.G0
	f = bw - 32
	m.G0 = f
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 2
	bU = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	I = b + 56
	m.StepsLeft = c - 1
	ao = Fn7685(m, l0, I, by+1032, f+8, 540, f+28)
	a = m.M
	c = m.StepsLeft
	if ao != 0 {
		goto D
	}
E:
	m.G0 = f + 32
	if ao == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[8])))
	bC = m.G0
	g = bC - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25529440
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 3
	bV = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bV
	m.StepsLeft = c - 1
	ar = Fn7685(m, l0, I, bB+1888, g+8, 540, g+28)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		goto F
	}
G:
	m.G0 = g + 32
	if ar == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[8])))
	bG = m.G0
	h = bG - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25529476
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 3
	bW = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bW
	m.StepsLeft = c - 1
	au = Fn7685(m, l0, I, bF+1740, h+8, 540, h+28)
	a = m.M
	c = m.StepsLeft
	if au != 0 {
		goto H
	}
I:
	m.G0 = h + 32
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	ax = 0
	if au == ax {
		u = ax
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = base.I64_extend_i32_u(bK|bL<<2) | -541165879296
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(bM+24))) = K
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bX | -498216206336
	u = 1
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	az = u
J:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	aA = az
K:
	m.G0 = b + 112
	m.StepsLeft = c
	return aA
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8430164
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	aA = v
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	m.StepsLeft = c - 1
	aJ = Fn6852(m, l0, b+56, 53, N)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aJ == 0 {
		az = v
		goto J
	}
	goto m
n:
	T = O
	goto o
p:
	w = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = c - 1
	j = Fn1181(m, l0, aQ, w, w)
	a = m.M
	c = m.StepsLeft
	if j == w {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = aR - 16
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(q) < uint32(V) {
		goto L
	}
	Y = U
M:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = q
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a5 == 0 {
		goto j
	}
	z = 0
	A = z
	B = z
	C = z
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z-16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a7+A)))
	*(*int64)(unsafe.Add(a, uint32(Z+B))) = base.I64_extend_i32_u(aa) | -489626271744
	ab = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if ab != 0 {
		goto O
	}
P:
	ad = C + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ad) < uint32(a8) {
		A = A + 4
		B = B + 8
		C = ad
		goto N
	}
j:
	D = j
	goto q
L:
	aS = m.G1
	x = q << 3
	W = V - q
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int64)(unsafe.Add(a, uint32(aT+x)))
	if uint64(aB) < 18446743571198377984 {
		goto c
	}
	n = base.I32_wrap_i64(aB)
	r = n & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if aU != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aV == 0 {
		goto c
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aW)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aX == 1 {
		goto R
	}
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[43])))
	m.StepsLeft = c - 1
	Fn3508(m, a1, n, a3)
	a = m.M
	c = m.StepsLeft
c:
	X = W - 1
	if X != 0 {
		x = x + 8
		W = X
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = a4 - 16
	goto M
R:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(aS+172)))
	if aZ != a0 {
		goto c
	}
	goto S
O:
	ac = 1
	m.StepsLeft = c - 1
	Fn1174(m, ab, j, ac, C+int32(uint32(a6)>>21), ac)
	a = m.M
	c = m.StepsLeft
	goto P
r:
	m.StepsLeft = c - 1
	Fn1062(m, ae)
	a = m.M
	c = m.StepsLeft
	goto s
e:
	u = 0
	goto d
t:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh+172)))
	if bg != bi {
		goto b
	}
	goto u
T:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto B
f:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bo != 1 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if bp != 0 {
		goto a
	}
	if ag != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = s
	br = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(br) < uint32(bs) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
v:
	ah = 1
	if uint32(ah) < uint32(l) {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+196))
	F = ah
	G = bm + l
	goto w
x:
	H = o
	goto y
z:
	aj = G
	goto A
U:
	m.StepsLeft = c - 1
	bq = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bq == 0 {
		goto T
	}
	goto V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	goto e
i:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	goto e
C:
	ak = 0
	bt = m.G0
	e = bt - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	m.StepsLeft = c - 1
	bu = Fn6542(m, l0, l2+24, e+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8430164
	*(*int32)(unsafe.Add(a, uint32(e))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, e)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	if al != 0 {
		goto W
	}
X:
	m.G0 = e + 16
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = bv
	goto h
W:
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
	goto X
D:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(ap) <= 1 {
		goto Y
	}
	aq = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aq
	goto E
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[59])))
	aq = bz
	goto Z
F:
	as = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(as) <= 2 {
		goto aa
	}
	at = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	goto G
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[60])))
	at = bD
	goto ab
H:
	av = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(av) <= 2 {
		goto ac
	}
	aw = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aw
	goto I
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[61])))
	aw = bH
	goto ad
}
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, bg, b, aa, ab, ac, G, bh, u, v, ad, e, d, bi, ae, w int32
	var af, bj, bk, H, ag, bl, g, bm, ah, ai, aj, ak, al, bn, bo, am int32
	var an, ao, ap, I, bp, J, aq, K, ar, L, as, N, at, bq, br, O int32
	var bs, o, au, P, bt, x, Q, av, aw, ax, bu, bv, ay, bw, bx, by int32
	var bz, bA, bB, bC, bD, az, bE, bF, bG, bH, bI, bJ, bK, bL, aA, bM int32
	var bN, aB, bO, aC, bP, bQ, R, f, bR, bS, n, bT, bU, bV, bW, aD int32
	var y, aE, bX, bY, bZ, t, i, k, b0, aF, b1, b2, h, b3, b4, aG int32
	var aH, aI, aJ, aK, b5, b6, aL, aM, aN, aO, S, b7, T, aP, U, aQ int32
	var V, aR, W, b8, aS, b9, ca, cb, z, cc, p, aT, X, cd, A, Y int32
	var aU, aV, aW, ce, cf, aX, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, aY, cx, aZ, cy, cz, a0, a1, a2, cA int32
	var cB, a3, cC, cD, cE, cF, a4, B, cG, cH, cI, a5, l, cJ, cK, a6 int32
	var cL, cM, cN, Z, cO, C, a7, a8, cP, cQ, cR, cS, cT, cU, a9, cV int32
	var cW, j int32
	var ba, D, bb, bc, E, bd, F, be, bf int64
	var q, r float64
	s = l1
	bg = m.G0
	b = bg - 176
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+139)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l6
	if 15 < uint32(s) {
		goto k
	}
	aa = int32(1) << (uint(s) % 32)
	if aa&65258 != 0 {
		goto r
	}
	if aa&276 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l5
	if l6 != 1 {
		u = l5
		goto f
	}
	ab = 2
	ac = (s - ab) & 255 << (uint(ab) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[62])))
	if uint32(l5) <= uint32(G) {
		u = l5
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	if uint32(bh) < uint32(l5) {
		u = l5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	u = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 139
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 108
	v = 0
	ad = 12
	if ad <= l4 {
		goto s
	}
	e = l4
t:
	m.StepsLeft = c - 1
	d = Fn7812(m, l0, s, l2, b+40, e, u, l6)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		j = v
		goto c
	}
	bi = m.G0
	ae = 16
	w = bi - ae
	m.G0 = w
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af+9))))
	m.StepsLeft = c - 1
	Fn347(m, w+3, bj, bk, d)
	a = m.M
	c = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+15)))
	m.G0 = w + ae
	if H == l4 {
		goto u
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+139)))
	if aB == 8 {
		goto v
	}
	if l4 < H {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 != cA {
		goto l
	}
	switch a2 - 1 {
	case 0, 2:
		goto x
	case 1, 3:
		goto y
	default:
	case 5:
		goto z
	case 7:
		goto A
	}
B:
	B = 12
g:
	if B == 13 {
		Z = d
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cG == 1 {
		goto m
	}
	j = d
c:
	m.G0 = b + 176
	m.StepsLeft = c
	return j
n:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	cP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.StepsLeft = c - 1
	cT = Fn7812(m, cP, base.I32_extend8_s(a7), cQ, b+24, a8, cR, cS)
	a = m.M
	c = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a9 = 1
	cV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cU))), base.Ui32(a9)))
	if cV == a9 {
		goto C
	}
D:
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
	j = cT
	goto c
h:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+139)))
	C = Z
	a7 = cO
	a8 = l4 + 12
	goto n
r:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	m.StepsLeft = c - 1
	cN = Fn7812(m, l0, s, l2, b+48, l4, l5, l6)
	a = m.M
	c = m.StepsLeft
	j = cN
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = ad
	goto t
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag <= bl {
		goto E
	}
	g = b + 144
	bm = int32(*(*int8)(unsafe.Add(a, uint32(b)+139)))
	switch bm {
	case 0, 1, 7, 13, 15:
		goto F
	case 2, 4:
		goto G
	case 3, 5, 6:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10, 11:
		goto K
	case 12:
		goto i
	case 14:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
E:
	j = d
	goto c
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bq < ag {
		goto M
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bG = int32(*(*int8)(unsafe.Add(a, uint32(b)+139)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.StepsLeft = c - 1
	bK = Fn7812(m, at, bG, bH, b+16, e, bI, bJ)
	a = m.M
	c = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = 1
	bM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bL))), base.Ui32(aA)))
	if bM == aA {
		goto N
	}
O:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	j = bK
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = 128849018909
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(g))) = 128849018910
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(g))) = 128849018909
	goto a
L:
	as = 13
	if as < e {
		goto P
	}
	N = e
Q:
	if N <= 6 {
		goto R
	}
	if uint32(N) <= 11 {
		goto d
	}
	goto i
K:
	ar = 13
	if ar < e {
		goto S
	}
	L = e
T:
	if L&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 29
	if L <= 11 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 30
	goto a
J:
	aq = 13
	if aq < e {
		goto V
	}
	K = e
W:
	if K == 1 {
		goto X
	}
	if K <= 6 {
		goto Y
	}
	goto d
I:
	I = 13
	bp = base.B2i32(I < e)
	if I < e {
		goto Z
	}
	J = e
aa:
	if J&-2 == 2 {
		goto i
	}
	if bp|J&1 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 124554051613
	goto a
H:
	ao = 13
	if ao < e {
		goto ab
	}
	ap = e
ac:
	if ap <= 12 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 25769803781
	goto a
F:
	ah = 31
	ai = 13
	if ai < e {
		goto ad
	}
	aj = e
ae:
	ak = aj - 2
	if uint32(ak) <= 9 {
		goto af
	}
	am = ah
	an = ah
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	goto a
ad:
	aj = e - ai
	goto ae
af:
	al = ak << 2
	bn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[64])))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[65])))
	am = bo
	an = bn
	goto ag
ab:
	ap = e - ao
	goto ac
Z:
	J = e - I
	goto aa
V:
	K = e - aq
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(g))) = 133143986206
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(g))) = 133143986207
	goto a
S:
	L = e - ar
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 29
	goto a
P:
	N = e - as
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(g))) = 133143986207
	goto a
M:
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	q = base.F64_convert_i32_s(br)
	O = 0
	bs = m.G0
	o = bs - 16
	m.G0 = o
	if base.B2i32(base.F64_ge(q, float64(-2.147483648e+09)) == O)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807))|(base.B2i32(base.F64_le(q, float64(2.147483647e+09)) == O)|base.F64_ne(q, base.F64_trunc(q))) == O {
		goto ah
	}
	bx = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bx&1 != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	by = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 6
	*(*int64)(unsafe.Add(a, _consts[67])) = 94489280506
	bz = 101
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(bz)
	*(*int32)(unsafe.Add(a, _consts[69])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[70])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[71])) = 9
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
o:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	m.StepsLeft = c - 1
	Fn10886(m, q, o+4)
	a = m.M
	c = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(bA+bB))) = uint8(bC)
ai:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, at, 746, b, 1)
	a = m.M
	c = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = 1
	bE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bD))), base.Ui32(az)))
	if bE == az {
		goto aj
	}
ak:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	j = v
	goto c
ah:
	au = b + 175
	P = base.I32_trunc_sat_f64_s(q)
	if 0 <= P {
		goto al
	}
	bt = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bt)
	x = 0 - P
	Q = b + 145
am:
	av = au - Q
	if av <= 9 {
		goto an
	}
ao:
	m.StepsLeft = c - 1
	bv = Fn622(m, Q, x)
	a = m.M
	c = m.StepsLeft
	ay = bv
ap:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bw)
	goto ai
al:
	x = P
	Q = g
	goto am
an:
	aw = 1
	ax = int32(uint32((32-base.I32_clz(x|aw))*1233) >> 12)
	bu = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[73])))
	if av < ax-base.B2i32(uint32(x) < uint32(bu))+aw {
		ay = au
		goto ap
	}
	goto ao
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn349(m, bF)
	a = m.M
	c = m.StepsLeft
	goto ak
N:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn349(m, bN)
	a = m.M
	c = m.StepsLeft
	goto O
m:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cI = m.G0
	a5 = 48
	l = cI - a5
	m.G0 = l
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = F
	m.StepsLeft = c - 1
	cJ = Fn1788(m, l+16, base.F64_convert_i32_u(l4), 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l))) = 8488334
	m.StepsLeft = c - 1
	Fn1069(m, cH, 746, l)
	a = m.M
	c = m.StepsLeft
	m.G0 = l + a5
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = 1
	cL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cK))), base.Ui32(a6)))
	if cL == a6 {
		goto aq
	}
ar:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	j = v
	goto c
v:
	if H <= l4 {
		goto as
	}
	if l4 == 6 {
		goto at
	}
	aC = 0
au:
	C = d
	a7 = 8
	a8 = l4 + aC - 1
	goto n
as:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO == 1 {
		goto m
	}
	j = d
	goto c
at:
	aC = 13
	goto au
w:
	if l4 < 3 {
		Z = d
		goto h
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	R = 1
	f = l4 - R
	bR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.StepsLeft = c - 1
	n = Fn7812(m, bP, aB, bQ, b+32, f, bR, bS)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bT))), base.Ui32(R)))
	if bU == R {
		goto av
	}
aw:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		j = v
		goto c
	}
	bW = m.G0
	aD = 16
	y = bW - aD
	m.G0 = y
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aE+9))))
	m.StepsLeft = c - 1
	Fn347(m, y+3, bX, bY, n)
	a = m.M
	c = m.StepsLeft
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+15)))
	m.G0 = y + aD
	if bZ != l4 {
		goto ax
	}
	t = m.G0
	i = t + -64
	m.G0 = i
	k = b + 80
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if aF <= b2 {
		goto ay
	}
	h = t + -32
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	switch b4 {
	case 0, 1, 7, 13, 15:
		goto az
	case 2, 4:
		goto aA
	case 3, 5, 6:
		goto aB
	case 8:
		goto aC
	case 9:
		goto aD
	case 10, 11:
		goto aE
	case 12:
		goto j
	case 14:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn349(m, bV)
	a = m.M
	c = m.StepsLeft
	goto aw
ax:
	Z = n
	goto h
p:
	m.G0 = i - -64
	j = a0
	goto c
ay:
	a0 = n
	goto p
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if b9 < aF {
		goto aG
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bd
	co = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bd
	m.StepsLeft = c - 1
	cw = Fn7812(m, aS, cr, cp, t+-48, f, ct, cv)
	a = m.M
	c = m.StepsLeft
	aY = cw
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = 1
	cy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cx))), base.Ui32(aZ)))
	if cy == aZ {
		goto aI
	}
aJ:
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	a0 = aY
	goto p
j:
	*(*int64)(unsafe.Add(a, uint32(h))) = 128849018909
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(h))) = 128849018910
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(h))) = 128849018909
	goto b
aF:
	aR = 13
	if aR < f {
		goto aK
	}
	W = f
aL:
	if W <= 6 {
		goto aM
	}
	if uint32(W) <= 11 {
		goto e
	}
	goto j
aE:
	aQ = 13
	if aQ < f {
		goto aN
	}
	V = f
aO:
	if V&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 29
	if V <= 11 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 30
	goto b
aD:
	aP = 13
	if aP < f {
		goto aQ
	}
	U = f
aR:
	if U == 1 {
		goto aS
	}
	if U <= 6 {
		goto aT
	}
	goto e
aC:
	S = 13
	b7 = base.B2i32(S < f)
	if S < f {
		goto aU
	}
	T = f
aV:
	if T&-2 == 2 {
		goto j
	}
	if b7|T&1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 124554051613
	goto b
aB:
	aN = 13
	if aN < f {
		goto aW
	}
	aO = f
aX:
	if aO <= 12 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 25769803781
	goto b
az:
	aG = 31
	aH = 13
	if aH < f {
		goto aY
	}
	aI = f
aZ:
	aJ = aI - 2
	if uint32(aJ) <= 9 {
		goto a0
	}
	aL = aG
	aM = aG
a1:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	goto b
aY:
	aI = f - aH
	goto aZ
a0:
	aK = aJ << 2
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65])))
	aL = b6
	aM = b5
	goto a1
aW:
	aO = f - aN
	goto aX
aU:
	T = f - S
	goto aV
aQ:
	U = f - aP
	goto aR
aS:
	*(*int64)(unsafe.Add(a, uint32(h))) = 133143986206
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(h))) = 133143986207
	goto b
aN:
	V = f - aQ
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 29
	goto b
aK:
	W = f - aR
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(h))) = 133143986207
	goto b
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = E
	z = 0
	r = base.F64_convert_i32_s(cb)
	cc = m.G0
	p = cc - 16
	m.G0 = p
	if base.B2i32(base.F64_ge(r, float64(-2.147483648e+09)) == z)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(r)&9223372036854775807))|(base.B2i32(base.F64_le(r, float64(2.147483647e+09)) == z)|base.F64_ne(r, base.F64_trunc(r))) == z {
		goto a2
	}
	ch = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ch&1 != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	ci = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if ci == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 6
	*(*int64)(unsafe.Add(a, _consts[67])) = 94489280506
	cj = 101
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(cj)
	*(*int32)(unsafe.Add(a, _consts[69])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[70])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[71])) = 9
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
q:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	m.StepsLeft = c - 1
	Fn10886(m, r, p+4)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ck+cl))) = uint8(cm)
a3:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, aS, 746, i, 1)
	a = m.M
	c = m.StepsLeft
	aY = z
	goto aH
a2:
	aT = t + -1
	X = base.I32_trunc_sat_f64_s(r)
	if 0 <= X {
		goto a4
	}
	cd = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cd)
	A = 0 - X
	Y = t + -31
a5:
	aU = aT - Y
	if aU <= 9 {
		goto a6
	}
a7:
	m.StepsLeft = c - 1
	cf = Fn622(m, Y, A)
	a = m.M
	c = m.StepsLeft
	aX = cf
a8:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cg)
	goto a3
a4:
	A = X
	Y = h
	goto a5
a6:
	aV = 1
	aW = int32(uint32((32-base.I32_clz(A|aV))*1233) >> 12)
	ce = *(*int32)(unsafe.Add(a, uint32(aW<<2)+uint32(_consts[73])))
	if aU < aW-base.B2i32(uint32(A) < uint32(ce))+aV {
		aX = aT
		goto a8
	}
	goto a7
aI:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = c - 1
	Fn349(m, cz)
	a = m.M
	c = m.StepsLeft
	goto aJ
x:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cE<<3&8|int32(uint32(cF)>>5) != 0 {
		goto a9
	}
	a4 = 12
ba:
	B = a4
	goto g
l:
	m.StepsLeft = c - 1
	Fn197(m, 21525133, 75, 21525252)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a1+9))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cC != cD {
		goto l
	}
	goto B
z:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 6 < uint32(cB) {
		goto bb
	}
	a3 = 12
bc:
	B = a3
	goto g
y:
	B = 13
	goto g
bb:
	a3 = 13
	goto bc
a9:
	a4 = 13
	goto ba
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn349(m, cM)
	a = m.M
	c = m.StepsLeft
	goto ar
C:
	cW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	m.StepsLeft = c - 1
	Fn349(m, cW)
	a = m.M
	c = m.StepsLeft
	goto D
}
func Fn8175(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, b, E, ay, r, F, az, G, aA, aB, i, H, aC, s, I, aD int32
	var t, u, J, f, K, aE, d, aF, L, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, N, a4, h, a5, a6, a7, O, P, a8, e, a9, Q, ba, R, S int32
	var bb, bc, bd, v, be, bf, w, bg, x, bh, T, g, bi, bj int32
	var U, j, V, W, X, Y int64
	var y, z, A, B, C, D, bk, bl, bm, bn, bo, bp, k, l, n, o float64
	var p, q, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am float64
	var an, ao, ap, aq, ar, as, at, au, av, aw float64
	ax = m.G0
	b = ax - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ay != 0 {
		goto f
	}
	r = 8637704
g:
	U = *(*int64)(unsafe.Add(a, uint32(r)))
	if U&-4294967296 != -498216206336 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E-8)))
	j = *(*int64)(unsafe.Add(a, uint32(aB+16)))
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	H = base.I32_wrap_i64(U)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	s = 0
	if H == s {
		g = s
		goto a
	}
	I = b + 76
	m.StepsLeft = c - 1
	aD = Fn8058(m, l0, I)
	a = m.M
	c = m.StepsLeft
	if aD == 0 {
		g = s
		goto a
	}
	t = base.I32_wrap_i64(j)
	u = 1023
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(t & u)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(int32(uint32(t)>>10) & u)
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(int32(uint32(t)>>20) & u)
	J = 63
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(int64(uint64(j)>>30)) & J)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_convert_i32_u(base.I32_wrap_i64(int64(uint64(j)>>36)) & J)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(int64(uint64(j)>>42)) & 31)
	f = 0
	K = 16
	aE = m.G0
	d = aE - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = I
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = d + K
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 39
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 40
	m.StepsLeft = c - 1
	aI = Fn8165(m, d, aH+788, 8452592, b+K)
	a = m.M
	c = m.StepsLeft
	if aI == f {
		h = f
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	aM = Fn8165(m, d, aL+1100, 8522480, b+48)
	a = m.M
	c = m.StepsLeft
	if aM == 0 {
		h = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	aQ = Fn8165(m, d, aP+1112, 8522593, b+40)
	a = m.M
	c = m.StepsLeft
	if aQ == 0 {
		h = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	aU = Fn8165(m, d, aT+1160, 8502130, b+24)
	a = m.M
	c = m.StepsLeft
	if aU == 0 {
		h = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	aY = Fn8165(m, d, aX+1224, 8522538, b+56)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		h = f
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	a2 = Fn8165(m, d, a1+1616, 8522771, b+32)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		h = f
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	if a3 != 0 {
		h = 1
		goto b
	}
	N = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	Fn1069(m, a4, 758, N)
	a = m.M
	c = m.StepsLeft
	h = N
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	m.G0 = d + 48
	if h == 0 {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a7) < 2 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(O)+8))
	W = V & -4294967296
	if W == -523986010112 {
		goto c
	}
	if W != -498216206336 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	R = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	if R == 0 {
		T = S
		goto d
	}
	m.StepsLeft = c - 1
	bb = Fn8036(m, l0, b+88, b+12)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	v = 0
	if bb == v {
		g = v
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+48))
	z = *(*float64)(unsafe.Add(a, uint32(b)+40))
	A = *(*float64)(unsafe.Add(a, uint32(b)+32))
	B = *(*float64)(unsafe.Add(a, uint32(b)+24))
	C = *(*float64)(unsafe.Add(a, uint32(b)+16))
	D = *(*float64)(unsafe.Add(a, uint32(b)+56))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if be == 0 {
		k = y
		l = z
		n = A
		o = B
		p = C
		q = D
		goto e
	}
	m.StepsLeft = c - 1
	bf = Fn8025(m, l0, C, B, A, z, y, D)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		g = v
		goto a
	}
	aq = y
	ar = z
	as = A
	at = B
	au = C
	av = D
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bg = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	x = Fn6851(m, l0, 25540560, 8637760, b+80)
	a = m.M
	c = m.StepsLeft
	if x == w {
		g = w
		goto a
	}
	X = base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(av)) | base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(aq))<<10 | base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(ar))<<20 | base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(as))<<30 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(at))<<36 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(au))<<42
	aw = base.F64_reinterpret_i64(X)
	if base.F64_ne(aw, aw) != 0 {
		goto k
	}
	Y = X
l:
	*(*int64)(unsafe.Add(a, uint32(x+16))) = Y
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bh-16))) = base.I64_extend_i32_u(x) | -498216206336
	g = 1
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	m.G0 = b + 96
	m.StepsLeft = c
	return g
f:
	r = E
	goto g
h:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	m.StepsLeft = c - 1
	az = Fn6542(m, l0, r, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516009
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if G != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	g = F
	goto a
m:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	g = 0
	goto a
e:
	if base.F64_gt(q, float64(999)) != 0 {
		goto o
	}
	Z = q
p:
	if base.F64_lt(q, float64(0)) != 0 {
		goto q
	}
	aa = Z
r:
	ab = float64(999)
	if base.F64_gt(k, ab) != 0 {
		goto s
	}
	ac = k
t:
	if base.F64_lt(k, float64(0)) != 0 {
		goto u
	}
	ad = ac
v:
	ae = float64(999)
	if base.F64_gt(l, ae) != 0 {
		goto w
	}
	af = l
x:
	if base.F64_lt(l, float64(0)) != 0 {
		goto y
	}
	ag = af
z:
	ah = float64(59)
	if base.F64_gt(n, ah) != 0 {
		goto A
	}
	ai = n
B:
	if base.F64_lt(n, float64(0)) != 0 {
		goto C
	}
	aj = ai
D:
	ak = float64(59)
	if base.F64_gt(o, ak) != 0 {
		goto E
	}
	al = o
F:
	if base.F64_lt(o, float64(0)) != 0 {
		goto G
	}
	am = al
H:
	an = float64(23)
	if base.F64_gt(p, an) != 0 {
		goto I
	}
	ao = p
J:
	if base.F64_lt(p, float64(0)) != 0 {
		goto K
	}
	ap = ao
L:
	aq = ad
	ar = ag
	as = aj
	at = am
	au = ap
	av = aa
	goto j
c:
	bk = *(*float64)(unsafe.Add(a, uint32(b)+48))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+40))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+32))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+56))
	k = bk
	l = bl
	n = bm
	o = bn
	p = bo
	q = bp
	goto e
i:
	P = 0
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	m.StepsLeft = c - 1
	a9 = Fn6542(m, l0, O+8, e+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(e))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, e)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	if Q != 0 {
		goto M
	}
N:
	m.G0 = e + 16
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = ba
	goto d
M:
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	goto N
o:
	Z = float64(999)
	goto p
q:
	aa = float64(0)
	goto r
s:
	ac = ab
	goto t
u:
	ad = float64(0)
	goto v
w:
	af = ae
	goto x
y:
	ag = float64(0)
	goto z
A:
	ai = ah
	goto B
C:
	aj = float64(0)
	goto D
E:
	al = ak
	goto F
G:
	am = float64(0)
	goto H
I:
	ao = an
	goto J
K:
	ap = float64(0)
	goto L
k:
	Y = 9221120237041090560
	goto l
}
func Fn8254(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, G, ce, aY, aZ, cf, a0, as, at, a1, cg, ch, ci, cj int32
	var ck, cl, a2, H, cm, au, I, a3, a4, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, j, J, K, L, N, av, aw, ax int32
	var ay, az, aA, aB, O, t, v, Z, h, cC, a5, cD, a6, a7, cE, p int32
	var aa, aC, aD, a8, a9, ba, bb, bc, bd, aE, cF, aF, cG, w, aG, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, q, cH, cI, cJ, cK, cL, o int32
	var cM, P, bo, cN, Q, aH, x, cO, cP, y, aI, bp, cQ, bq, br, bs int32
	var bt, bu, bv, bw, ab, cR, cS, ac, z, cT, bx, cU, aJ, by, bz, bA int32
	var g, bB, cV, i, ad, A, B, aK, cW, aL, cX, R, cY, aM, bC, cZ int32
	var c0, c1, bD, bE, bF, bG, aN, bH, bI, c2, c3, bJ, bK, c4, c5, c6 int32
	var c7, c8, bL, c9, S, T, ae, af, ag, ah, ai, aj, da, db, bM, aO int32
	var e, bN, r, C, U, aP, ak, dc, V, bO, aQ, dd, s, W, bP, al int32
	var bQ, bR, bS, X, aR, am, bT, bU, aS, bV, D, bW, E, de, aT, an int32
	var ao, bX, ap, aU, bY, bZ, b0, b1, u, F, b2, df, b3, b4, Y, dg int32
	var dh, di, dj, b5, aq, aV, ar, b6, b7, k, b8, aW, dk, dl int32
	var b9, dm, ca, cb, cc, l, cd, n, dn, aX int64
	d = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = 29780
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ce)
	aY = G + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aZ) < uint32(aY) {
		at = d
		goto q
	}
	if uint32(aZ) <= uint32(G) {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(cf+G<<1))))
	if a0 == 84 {
		as = f + -56
		goto r
	}
	if a0 != 116 {
		as = f + -54
		goto r
	}
	as = f + -55
r:
	if as-(f+-56) == 2 {
		at = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	at = 1
q:
	m.StepsLeft = c - 1
	Fn8318(m, f+-56, l1)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 == 0 {
		goto H
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a1
c:
	m.G0 = b - -64
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b8
	goto c
J:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bK
	goto c
K:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a4
	goto c
H:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(a2) < uint32(H+1) {
		j = H
		J = d
		K = d
		L = d
		N = d
		av = d
		aw = d
		ax = d
		ay = d
		az = d
		aA = d
		aB = d
		O = 0
		goto s
	}
	if uint32(a2) <= uint32(H) {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(cm+H<<1))))
	switch au - 43 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
	if au == 90 {
		I = f + -56
		goto h
	}
	if au != 122 {
		goto t
	}
	I = f + -55
h:
	a3 = f + -56
	if I-a3 == 4 {
		j = H
		J = d
		K = d
		L = d
		N = d
		av = d
		aw = d
		ax = d
		ay = d
		az = d
		aA = d
		aB = d
		O = 0
		goto s
	}
	m.StepsLeft = c - 1
	Fn8319(m, a3, l1, 0)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4 != 0 {
		goto K
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = cA
	J = cv
	K = cw
	L = cx
	N = cy
	av = cp
	aw = cq
	ax = cr
	ay = cs
	az = ct
	aA = cu
	aB = cz
	O = cB
s:
	if at == 0 {
		goto N
	}
O:
	ac = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(z) < uint32(ac) {
		S = j
		T = z
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		aj = ac
		goto j
	}
	if uint32(z) <= uint32(j) {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = cT + j<<1
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if cU != 91 {
		S = j
		T = z
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		aj = ac
		goto j
	}
	aJ = bx + 2
	by = z
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = by - 1
	if bz != j {
		goto Q
	}
R:
	g = f + -56
	bB = 0
	cV = m.G0
	i = cV - 16
	m.G0 = i
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = ad + 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(A) <= uint32(B) {
		goto S
	}
T:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(g))) = b9
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3345779523584
k:
	m.G0 = i + 16
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bK != 0 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = bL
	T = c9
	ae = c8
	af = c7
	ag = c6
	ah = c5
	ai = c4
	aj = bL + 1
j:
	if uint32(T) < uint32(aj) {
		aX = 0
		goto u
	}
	if uint32(T) <= uint32(S) {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da+S<<1))))
	if db != 91 {
		aX = 0
		goto u
	}
	bM = f + -56
	aO = 0
	l = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bN+1) <= uint32(e) {
		goto U
	}
	cd = l
V:
	k = 0
	n = cd
a:
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(bM))) = n
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b8 != 0 {
		goto I
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aX = dn
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cl
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aW
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ae
	goto c
M:
	I = f + -53
	goto h
L:
	I = f + -54
	goto h
t:
	I = f + -52
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	t = f + -56
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = v + 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(Z) {
		goto l
	}
	if uint32(h) <= uint32(v) {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = cC + v<<1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if cD != 45 {
		goto l
	}
	a6 = h - v
	if uint32(a6) <= uint32(h) {
		goto W
	}
	a7 = 0
X:
	if a7 == 1 {
		goto m
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+2)))
	if cE != 45 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	p = v + 4
	aa = Z
Y:
	aC = 767
	if uint32(h) < uint32(p) {
		q = aC
		goto b
	}
	if uint32(h) <= uint32(aa) {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = aD + aa<<1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if 9 < uint32((a9-48)&65535) {
		q = aC
		goto b
	}
	ba = h - aa
	if uint32(ba) <= uint32(h) {
		goto Z
	}
	bb = 0
aa:
	if bb == 1 {
		goto e
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(a8+2))))
	if 9 < uint32((bc-48)&65535) {
		q = aC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	bd = 15
	aE = a9&bd*10 + bc&bd
	cF = base.B2i32(uint32(aE-1) < 12)
	if cF == 0 {
		q = 773
		goto b
	}
	aF = p + 1
	if uint32(h) < uint32(aF) {
		w = p
		goto v
	}
	if uint32(h) <= uint32(p) {
		goto e
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aD+p<<1))))
	if cG != 45 {
		w = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	w = aF
v:
	aG = 768
	be = w + 2
	if uint32(h) < uint32(be) {
		q = aG
		goto b
	}
	if uint32(h) <= uint32(w) {
		goto e
	}
	bf = aD + w<<1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if 9 < uint32((bg-48)&65535) {
		q = aG
		goto b
	}
	bh = h - w
	if uint32(bh) <= uint32(h) {
		goto ab
	}
	bi = 0
ac:
	if bi == 1 {
		goto e
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bf+2))))
	if 9 < uint32((bj-48)&65535) {
		q = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	bk = 15
	bl = bg&bk*10 + bj&bk
	if 31 <= uint32(bl-1) {
		q = 774
		goto b
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bl
	if uint32(aE-1) < 12 {
		goto ad
	}
	bn = bm
ae:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(t))) = 2147483647
af:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cH != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cI != j {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[74]))))
	if cL < cJ {
		goto n
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 797
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	goto af
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = Z
	aa = v
	goto Y
W:
	a7 = a6
	goto X
e:
	goto m
Z:
	bb = ba
	goto aa
ab:
	bi = bh
	goto ac
ad:
	bn = aE
	goto ae
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	o = f + -56
	cM = m.G0
	P = cM - 16
	m.G0 = P
	m.StepsLeft = c - 1
	Fn8320(m, P+8, l1)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bo != 0 {
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = Q + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(x) < uint32(aH) {
		y = Q
		goto w
	}
	if uint32(x) <= uint32(Q) {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO+Q<<1))))
	if cP != 45 {
		y = Q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH
	y = aH
w:
	aI = 767
	bp = y + 2
	if uint32(x) < uint32(bp) {
		ab = aI
		goto o
	}
	if uint32(x) <= uint32(y) {
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = cQ + y<<1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if 9 < uint32((br-48)&65535) {
		ab = aI
		goto o
	}
	bs = x - y
	if uint32(bs) <= uint32(x) {
		goto ai
	}
	bt = 0
aj:
	if bt == 1 {
		goto x
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bq+2))))
	if 9 < uint32((bu-48)&65535) {
		ab = aI
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp
	bv = 15
	bw = br&bv*10 + bu&bv
	if uint32(bw-1) < 12 {
		goto ak
	}
	ab = 773
o:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ab
y:
	m.G0 = P + 16
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cR != 0 {
		goto z
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cS != j {
		goto z
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 798
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bo
	goto y
ak:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	goto y
ai:
	bt = bs
	goto aj
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto O
Q:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if bA == 61 {
		S = j
		T = z
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		aj = ac
		goto j
	}
	if bA != 93 {
		aJ = aJ + 2
		by = bz
		goto P
	}
	goto R
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	aL = ad + 2
	if uint32(B) < uint32(aL) {
		R = A
		goto A
	}
	if uint32(B) <= uint32(A) {
		goto i
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aK+A<<1))))
	if cX != 33 {
		R = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL
	R = aL
A:
	if uint32(B) < uint32(R+1) {
		goto B
	}
	if uint32(B) <= uint32(R) {
		goto i
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(aK+R<<1))))
	switch cY - 43 {
	case 0:
		aM = i
		goto C
	default:
	case 2:
		goto am
	}
	aM = i + 2
C:
	if aM-i == 2 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn8251(m, i, l1)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bC != 0 {
		bJ = bC
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bE = cZ
	bF = c0
	ca = 0
	bG = c1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = aN + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bH) <= uint32(bI) {
		goto ao
	}
ap:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(g))) = cb
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3350074490880
	goto k
S:
	if uint32(B) <= uint32(ad) {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aK+ad<<1))))
	if cW == 91 {
		goto al
	}
	goto T
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(g))) = cc
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bJ
	goto k
B:
	m.StepsLeft = c - 1
	Fn8252(m, i, l1)
	a = m.M
	c = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bD != 0 {
		bJ = bD
		goto D
	}
	dm = *(*int64)(unsafe.Add(a, uint32(i)))
	bE = bB
	bF = bB
	ca = dm
	bG = 0
	goto an
am:
	aM = i + 1
	goto C
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	goto k
ao:
	if uint32(bI) <= uint32(aN) {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2+aN<<1))))
	if c3 == 93 {
		goto aq
	}
	goto ap
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
U:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = bN
	U = aO
	aP = aO
	ak = aO
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(C) < uint32(e) {
		goto as
	}
	goto d
at:
	cd = base.I64_extend_i32_u(b7) | base.I64_extend_i32_u(b6)<<32
	goto V
E:
	goto at
p:
	if uint32(u+2) <= uint32(e) {
		C = F
		U = aq
		aP = aV
		ak = ar
		goto ar
	}
	b6 = aq
	b7 = ar
	goto E
au:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(r+C<<1))))
	if dc != 91 {
		b6 = U
		b7 = ak
		goto E
	}
	if uint32(e) <= uint32(C) {
		goto av
	}
	V = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	bO = 0
	aQ = C + 2
	if uint32(e) < uint32(aQ) {
		s = V
		W = bO
		goto F
	}
	if uint32(e) <= uint32(V) {
		goto d
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(r+V<<1))))
	if dd != 33 {
		s = V
		W = bO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	s = aQ
	W = 1
F:
	bP = 790
	al = s + 1
	if uint32(e) < uint32(al) {
		k = bP
		n = l
		goto a
	}
	if uint32(e) <= uint32(s) {
		goto d
	}
	bQ = s << 1
	bR = r + bQ
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if base.B2i32(bS != 95)&base.B2i32(25 < uint32((bS-97)&65535)) != 0 {
		k = bP
		n = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	if uint32(e) < uint32(s+2) {
		D = al
		goto G
	}
	X = al
	aR = bQ + (r + 2)
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(X) {
		goto d
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	bT = 65535
	bU = 0
	if base.B2i32(base.B2i32(uint32((am-97)&bT) < 26)|base.B2i32(uint32((am-48)&bT) < 10)|base.B2i32(am == 95) == bU)&base.B2i32(am != 45) == bU {
		goto ax
	}
	D = X
G:
	bW = 794
	E = D + 1
	if uint32(e) < uint32(E) {
		k = bW
		n = l
		goto a
	}
	if uint32(e) <= uint32(D) {
		goto d
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(r+D<<1))))
	if de != 61 {
		k = bW
		n = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	aT = 791
	if uint32(e) <= uint32(E) {
		k = aT
		n = l
		goto a
	}
	an = D - s
	ao = E
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = e - ao
	ap = 0
	aU = r + ao<<1
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	bZ = 65535
	if base.B2i32(10 <= uint32((bY-48)&bZ))&base.B2i32(25 < uint32((bY&-33-65)&bZ)) != 0 {
		goto aA
	}
	b0 = ap + 1
	if bX != b0 {
		ap = b0
		aU = aU + 2
		goto az
	}
	b1 = bX
	u = e
aB:
	if b1 == 0 {
		k = aT
		n = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	F = u + 1
	if uint32(e) < uint32(F) {
		goto aC
	}
	if uint32(e) <= uint32(u) {
		goto d
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(r+u<<1))))
	if b2 != 45 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	if uint32(F) < uint32(e) {
		ao = F
		goto ay
	}
	k = aT
	n = l
	goto a
av:
	k = 792
	n = l
	goto a
ax:
	aS = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	bV = 2
	if uint32(X+bV) <= uint32(e) {
		X = aS
		aR = aR + bV
		goto aw
	}
	D = aS
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	df = base.B2i32(an == -1)
	b3 = e - s
	if base.B2i32(df == 0)&base.B2i32(uint32(b3) < uint32(an)) != 0 {
		goto au
	}
	if an == -1 {
		goto aF
	}
	b4 = an
aG:
	if b4 != 4 {
		goto f
	}
	if r != 0 {
		goto aH
	}
	Y = 2
aI:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if dg != 117 {
		goto f
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if dh != 45 {
		goto f
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if di != 99 {
		goto f
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if dj != 97 {
		goto f
	}
	if U == 0 {
		goto aJ
	}
	b5 = 0
	if (W|aP)&1 == b5 {
		aq = U
		aV = b5
		ar = ak
		goto p
	}
aK:
	k = 795
	n = l
	goto a
aA:
	b1 = ap
	u = ao + ap
	goto aB
aC:
	k = 793
	n = l
	goto a
aD:
	if b2 == 93 {
		goto aE
	}
	k = 793
	n = l
	goto a
f:
	if W == 0 {
		aq = U
		aV = aP
		ar = ak
		goto p
	}
	goto aK
aF:
	b4 = b3
	goto aG
aH:
	Y = bR
	goto aI
aJ:
	aq = u - E
	aV = W
	ar = E
	goto p
}
func Fn8566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a3, c, a4, ah, ai, a5, D, a6, a7, aj, ak, Q, al, R, am int32
	var an, a8, ao, a9, ap, E, ba, aq, F, bb, ar, G, bc, as, bd, H int32
	var S, T, I, be, f, e, U, d, at, s, J, V, h, bf, au, av int32
	var bg, i, W, v, aw, bh, ax, bi, bj, X, bk, bl, bm, bn, bo, ay int32
	var az, bp, bq, br, bs, aA, bt, bu, w, u, Y, j, bv, Z, x, aB int32
	var bw, aC, bx, by, aa, bz, bA, bB, bC, bD, aD, aE, bE, bF, bG, bH int32
	var aF, bI, bJ, p, K, ab, k, bK, aG, aH, bL, l, ac, y, aI, bM int32
	var aJ, bN, bO, ad, bP, bQ, bR, bS, bT, aK, aL, bU, bV, bW, bX, aM int32
	var bY, bZ, b0, aN, b1, aO, aP, b2, aQ, q, aR, g, b3, n, b4, ae int32
	var aS, aT, aU, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var r, ci, L, cj, ck, z, cl, cm, cn, co, cp, cq, cr, cs, ct, o int32
	var aV, N, cu, af, aW, cv, A, aX, O, cw, aY, ag, aZ, P, a0, a1 int32
	var cx, cy, t, cz, a2, B int32
	var cA int64
	_, _, _, _, _, _, _, _, _ = bk, bn, bz, bC, bP, bS, cc, cg, ch
	C = 0
	a3 = m.G0
	c = a3 - 144
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < a4 {
		B = C
		goto f
	}
	if 5 <= uint32(l2) {
		goto q
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ah
	if l1 == ah {
		goto r
	}
	R = l1
	am = C
	an = 1
s:
	m.StepsLeft = b - 1
	a8 = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 85
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(ao)
	if an != 0 {
		goto t
	}
	ap = am
u:
	if 0 < ap {
		goto v
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(E) <= 127 {
		goto w
	}
x:
	aq = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(aq)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(F) <= 127 {
		goto z
	}
A:
	ar = 0
B:
	*(*uint8)(unsafe.Add(a, uint32(c)+137)) = uint8(ar)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(G) <= 127 {
		goto C
	}
D:
	as = 0
E:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(c)+138)) = uint8(as)
	H = c + 136
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((S-97)&255) < 26 {
		goto G
	}
	T = S
H:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(T)
	if T&255 != 0 {
		H = H + 1
		goto F
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = I
	be = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f = c + 132
	m.StepsLeft = b - 1
	e = Fn8848(m, I, 8453086, be, I, f)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(l2 != 4)&base.B2i32(l2&6 != 2) == I {
		goto I
	}
	q = l2
J:
	aR = 25796259
	g = c + 132
	b3 = m.G0
	n = b3 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aR
	if g == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < b4 {
		goto e
	}
	if e == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(ae&-268435456 != 536870912)&base.B2i32(ae&-536870912 != 1073741824) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
e:
	m.G0 = n + 16
	m.StepsLeft = b - 1
	ch = Fn8850(m, e, c+136, e, g)
	a = m.M
	b = m.StepsLeft
	r = 0
	ci = m.G0
	L = ci - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = r
	if g == r {
		o = r
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cj {
		o = r
		goto a
	}
	if e == 0 {
		goto M
	}
	if q < 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ck <= q {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	switch int32(uint32(z) >> 28) {
	case 0, 6:
		goto N
	case 1, 7, 14:
		goto O
	case 2, 4, 5:
		goto P
	case 3:
		goto Q
	case 8, 9:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	o = r
a:
	m.G0 = L + 16
	aV = o
S:
	N = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 0 < N {
		goto h
	}
	switch N + 128 {
	case 0:
		goto T
	case 1:
		goto k
	default:
	}
h:
	if 0 < N {
		goto U
	}
	A = aV
V:
	if e == 0 {
		t = A
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aX != 0 {
		goto W
	}
X:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = 0
	if base.B2i32(ag == aZ)|base.B2i32(ag == 25542640) == aZ {
		goto Y
	}
Z:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = 0
	if base.B2i32(P == 25542640)|base.B2i32(P == a0)|base.B2i32(P == e+20) == a0 {
		goto aa
	}
ab:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a1
	cx = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(cx != 19700503) != 0 {
		t = A
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if cy != 19641227 {
		t = A
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	t = A
g:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cz == 0 {
		B = t
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a2 == 25542640 {
		B = t
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	B = t
f:
	m.G0 = c + 144
	m.StepsLeft = b
	return B
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	B = C
	goto f
r:
	ai = *(*int32)(unsafe.Add(a, _consts[75]))
	if ai == 0 {
		goto ac
	}
	D = ai
ad:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	switch a6 {
	case 0:
		Q = 8637602
		goto i
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	m.StepsLeft = b - 1
	a5 = Fn8475(m, c+76)
	a = m.M
	b = m.StepsLeft
	D = a5
	goto ad
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)+132))
	R = Q
	am = al
	an = base.B2i32(al <= 0)
	goto s
ae:
	Q = D + 19
	goto i
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if aj != 0 {
		goto ag
	}
	ak = 8637602
ah:
	Q = ak
	goto i
ag:
	ak = aj
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	cA = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cA
	m.StepsLeft = b - 1
	Fn8640(m, c+8, c+136, 0, c+132)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ap = a9
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	t = 0
	goto g
w:
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(ba)>>(uint(E)%32))&1 != 0 {
		aq = E
		goto y
	}
	goto x
z:
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(bb)>>(uint(F)%32))&1 != 0 {
		ar = F
		goto B
	}
	goto A
C:
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(bc)>>(uint(G)%32))&1 != 0 {
		as = G
		goto E
	}
	goto D
G:
	T = S - 32
	goto H
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 29
	d = c + 20
	at = l2 << 2
	s = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[77])))
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[78])))
	V = m.G0
	h = V + -64
	m.G0 = h
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if U < bf {
		goto b
	}
	au = 0
	if s|base.B2i32(J == au) != 0 {
		goto ai
	}
	av = au
aj:
	if av == 0 {
		goto ak
	}
	if J < 0 {
		goto al
	}
	i = J
am:
	if i <= 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aw = W + v
	if aw == s {
		goto an
	}
	if base.B2i32(uint32(s) < uint32(W))|base.B2i32(uint32(aw) <= uint32(s)) != 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i < bj-v {
		goto l
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V + -47
	m.StepsLeft = b - 1
	bk = Fn8440(m, V+-56, s, i, f)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	bn = Fn8440(m, d, bl, bm, f)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bo == X {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h - -64
	w = 8579116
	u = 1
	Y = m.G0
	j = Y + -64
	m.G0 = j
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bv {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aB = Z + x
	if aB == w {
		goto ao
	}
	if base.B2i32(uint32(w) < uint32(Z))|base.B2i32(uint32(aB) <= uint32(w)) != 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u < by-x {
		goto m
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y + -47
	m.StepsLeft = b - 1
	bz = Fn8440(m, Y+-56, w, u, f)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	bC = Fn8440(m, d, bA, bB, f)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bD == aa {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aD == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = j - -64
	p = c + 136
	m.StepsLeft = b - 1
	K = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	ab = m.G0
	k = ab + -64
	m.G0 = k
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bK {
		goto c
	}
	aG = 0
	if p|base.B2i32(K == aG) != 0 {
		goto ap
	}
	aH = aG
aq:
	if aH == 0 {
		goto ar
	}
	if K < 0 {
		goto as
	}
	l = K
at:
	if l <= 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aI = ac + y
	if aI == p {
		goto au
	}
	if base.B2i32(uint32(p) < uint32(ac))|base.B2i32(uint32(aI) <= uint32(p)) != 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l < bO-y {
		goto n
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab + -47
	m.StepsLeft = b - 1
	bP = Fn8440(m, ab+-56, p, l, f)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+60))
	m.StepsLeft = b - 1
	bS = Fn8440(m, d, bQ, bR, f)
	a = m.M
	b = m.StepsLeft
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bT == ad {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aK == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = k - -64
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aN = Fn8849(m, e, b0, l3, f)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b1 == 2 {
		goto av
	}
	aP = l2
aw:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if b2 == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aQ == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
o:
	if aN != 0 {
		aV = aN
		goto S
	}
	q = aP
	goto J
ai:
	av = base.B2i32(-1 <= J)
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
al:
	m.StepsLeft = b - 1
	bg = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	i = bg
	goto am
an:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(bh-v <= i) {
		ax = i + v
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = ax
		bi = 0
		*(*uint8)(unsafe.Add(a, uint32(ax+W))) = uint8(bi)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto b
l:
	az = 0
	m.StepsLeft = b - 1
	bp = Fn8438(m, d, i+v+1, az, f)
	a = m.M
	b = m.StepsLeft
	if bp == az {
		goto b
	}
	if i != 0 {
		goto ax
	}
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aA = bs + i
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aA
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+aA))) = uint8(bu)
	goto b
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, bq+br, s, i)
	goto ay
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(bw-x <= u) {
		aC = u + x
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = aC
		bx = 0
		*(*uint8)(unsafe.Add(a, uint32(aC+Z))) = uint8(bx)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto d
m:
	aE = 0
	m.StepsLeft = b - 1
	bE = Fn8438(m, d, x+2, aE, f)
	a = m.M
	b = m.StepsLeft
	if bE == aE {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, bF+bG, w, u)
	bH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aF = bH + u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aF
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bI+aF))) = uint8(bJ)
	goto d
ap:
	aH = base.B2i32(-1 <= K)
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
as:
	m.StepsLeft = b - 1
	bL = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	l = bL
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(bM-y <= l) {
		aJ = l + y
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = aJ
		bN = 0
		*(*uint8)(unsafe.Add(a, uint32(aJ+ac))) = uint8(bN)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	goto c
n:
	aL = 0
	m.StepsLeft = b - 1
	bU = Fn8438(m, d, l+y+1, aL, f)
	a = m.M
	b = m.StepsLeft
	if bU == aL {
		goto c
	}
	if l != 0 {
		goto az
	}
aA:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aM = bX + l
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aM
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bY+aM))) = uint8(bZ)
	goto c
az:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, bV+bW, p, l)
	goto aA
av:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -128
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aO
	aP = aO
	goto aw
K:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto e
L:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = n + 8
	m.StepsLeft = b - 1
	aU = Fn8891(m, aS+20, ae, n+4, aT)
	a = m.M
	b = m.StepsLeft
	if aU == -1 {
		goto aB
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cg = Fn8846(m, aS, aU, cd, -1, ce, cf, 0, e, g)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aR
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if b5 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b6 = Fn8856(m, e, aT, n+12, g)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < b7 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cc = Fn8846(m, b6, b8, b9, -1, ca, cb, 0, e, g)
	a = m.M
	b = m.StepsLeft
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	o = r
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	o = r
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
	o = r
	goto a
Q:
	m.StepsLeft = b - 1
	ct = Fn8843(m, e, z, q, l3, g)
	a = m.M
	b = m.StepsLeft
	o = ct
	goto a
R:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	cr = Fn8894(m, cq+20, z, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn8843(m, e, cr, q, l3, g)
	a = m.M
	b = m.StepsLeft
	o = cs
	goto a
P:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	co = Fn8892(m, cn+20, z, q, L+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cp = Fn8843(m, e, co, q, l3, g)
	a = m.M
	b = m.StepsLeft
	o = cp
	goto a
N:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	cm = Fn8876(m, cl+20, z, l3)
	a = m.M
	b = m.StepsLeft
	o = cm
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	goto h
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cu == -127 {
		goto h
	}
	goto k
U:
	af = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = af + 2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+af))))
	if cv != 0 {
		af = aW
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = (aW - 2) >> 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -127
	A = l0
	goto V
W:
	O = aX
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)+64))
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = cw - 1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aY != 0 {
		O = aY
		goto aD
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn8948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bc, c, bd, N, be, t, bf, k, bg, bh, au, av, bi, O, bj int32
	var bk, P, bl, u, bm, g, bn, bo, aw, ax, bp, Q, bq, br, l, bs int32
	var bt, q, B, ay, C, az, D, aA, E, aB, bu, n, aC, aD, bv, aE int32
	var R, bw, v, bx, h, by, bz, aF, aG, bA, S, bB, bC, T, bD, w int32
	var bE, i, bF, bG, aH, aI, bH, U, bI, bJ, V, bK, bL, W, bM, bN int32
	var X, bO, bP, Y, bQ, bR, Z, bS, bT, aa, bU, bV, ab, bW, bX, ac int32
	var bY, aJ, bZ, ad, b0, b1, ae, b2, b3, af, b4, b5, ag, b6, b7, ah int32
	var b8, aK, x, b9, y, ca, d, cb, cc, aL, aM, cd, ai, ce, cf, z int32
	var aN, j, cg, e, ch, ci, aO, aP, aj, F, cj, ck, aQ, cl, cm, o int32
	var cn, aR, co, aS, ak, r, A, aT, cp, f, cq, cr, aU, aV, al, G int32
	var cs, ct, aW, cu, cv, p, cw, aX, cx, aY, am, s, cy, aZ, cz, cA int32
	var cB, cC, cD, cE, cF, an, cG, a0, cH, cI, a1 int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ int64
	var a2, H, a3, ao, a4, I, a5, ap, a6, J, a7, aq, a8, K, a9, ar float64
	var ba, L, bb, as float64
	at = 0
	bc = m.G0
	c = bc - 16
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd <= at {
		goto u
	}
	a1 = at
v:
	m.G0 = c + 16
	m.StepsLeft = b
	return a1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	switch l0 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 12:
		goto I
	case 13:
		goto J
	case 14:
		goto K
	case 15:
		goto L
	case 16:
		goto M
	case 17:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
a:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cI
	goto v
K:
	m.StepsLeft = b - 1
	an = Fn1061(m, 240)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, an, l2)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	m.StepsLeft = b - 1
	ah = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, ah, l2)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	m.StepsLeft = b - 1
	ag = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, ag, l2)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	m.StepsLeft = b - 1
	af = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, af, l2)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	m.StepsLeft = b - 1
	ae = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, ae, l2)
	a = m.M
	b = m.StepsLeft
	goto a
F:
	m.StepsLeft = b - 1
	ad = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, ad, l2)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	m.StepsLeft = b - 1
	ac = Fn1061(m, 240)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, ac, l2)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	m.StepsLeft = b - 1
	ab = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, ab, l2)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	m.StepsLeft = b - 1
	aa = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, aa, l2)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	m.StepsLeft = b - 1
	Z = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, Z, l2)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	m.StepsLeft = b - 1
	Y = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, Y, l2)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	m.StepsLeft = b - 1
	X = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, X, l2)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	m.StepsLeft = b - 1
	W = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, W, l2)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	m.StepsLeft = b - 1
	V = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, V, l2)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	m.StepsLeft = b - 1
	T = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, T, l2)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	m.StepsLeft = b - 1
	R = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, R, l2)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	m.StepsLeft = b - 1
	P = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, P, l2)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	m.StepsLeft = b - 1
	N = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn8962(m, c+12, N, l2)
	a = m.M
	b = m.StepsLeft
	goto a
aw:
	be = m.G0
	t = be - 16
	m.G0 = t
	m.StepsLeft = b - 1
	bf = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn8957(m, N, bf, l1, l2)
	a = m.M
	b = m.StepsLeft
	bg = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+248)) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(k)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(k)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(k))) = 25873188
	m.StepsLeft = b - 1
	Fn913(m, t)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	cK = base.I64_div_s(cJ, int64(1000))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bh {
		goto e
	}
	a2 = float64(1.838821689216e+17)
	cL = *(*int64)(unsafe.Add(a, uint32(t)))
	H = base.F64_convert_i64_s(cK + cL*1000)
	if base.F64_gt(H, a2) != 0 {
		goto ay
	}
	a3 = float64(-1.84303902528e+17)
	if base.F64_lt(H, a3) != 0 {
		goto az
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(H)&9223372036854775807) {
		goto aA
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+140)))
	O = bi
	ao = H
n:
	*(*float64)(unsafe.Add(a, uint32(k)+128)) = ao
	bj = O&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(k)+140)) = uint8(bj)
	base.MemoryFill(m, k+4, int32(0), int32(120))
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+124)) = uint8(bk)
e:
	m.G0 = t + 16
	goto ax
aA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
ay:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+140)))
	if au&16 != 0 {
		O = au
		ao = a2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
az:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+140)))
	if av&16 != 0 {
		O = av
		ao = a3
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
au:
	bl = m.G0
	u = bl - 16
	m.G0 = u
	m.StepsLeft = b - 1
	bm = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn8957(m, P, bm, l1, l2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+248)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(g))) = 25873188
	m.StepsLeft = b - 1
	Fn913(m, u)
	a = m.M
	b = m.StepsLeft
	cM = *(*int64)(unsafe.Add(a, uint32(u)+8))
	cN = base.I64_div_s(cM, int64(1000))
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bo {
		goto f
	}
	a4 = float64(1.838821689216e+17)
	cO = *(*int64)(unsafe.Add(a, uint32(u)))
	I = base.F64_convert_i64_s(cN + cO*1000)
	if base.F64_gt(I, a4) != 0 {
		goto aB
	}
	a5 = float64(-1.84303902528e+17)
	if base.F64_lt(I, a5) != 0 {
		goto aC
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(I)&9223372036854775807) {
		goto aD
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+140)))
	Q = bp
	ap = I
o:
	*(*float64)(unsafe.Add(a, uint32(g)+128)) = ap
	bq = Q&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(g)+140)) = uint8(bq)
	base.MemoryFill(m, g+4, int32(0), int32(120))
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+124)) = uint8(br)
f:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = 25879316
	l = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < bs {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[79]))
	if bt == 0 {
		goto aE
	}
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	if aE <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE
k:
	*(*int32)(unsafe.Add(a, _consts[81])) = 5440
	*(*int32)(unsafe.Add(a, _consts[82])) = 1363
	goto av
aD:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
aB:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+140)))
	if aw&16 != 0 {
		Q = aw
		ap = a4
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
aC:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+140)))
	if ax&16 != 0 {
		Q = ax
		ap = a5
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
aE:
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	m.StepsLeft = b - 1
	q = Fn926(m, 8572600)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		n = l
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((B-65)&255) < 26 {
		goto aF
	}
	ay = B
aG:
	if base.B2i32(B == 0)|base.B2i32(ay != 116) != 0 {
		n = l
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((C-65)&255) < 26 {
		goto aH
	}
	az = C
aI:
	if base.B2i32(C == 0)|base.B2i32(az != 114) != 0 {
		n = l
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if uint32((D-65)&255) < 26 {
		goto aJ
	}
	aA = D
aK:
	if base.B2i32(D == 0)|base.B2i32(aA != 117) != 0 {
		n = l
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if uint32((E-65)&255) < 26 {
		goto aL
	}
	aB = E
aM:
	if base.B2i32(E == 0)|base.B2i32(aB != 101) != 0 {
		n = l
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bu != 0 {
		n = l
		goto b
	}
	n = 1
b:
	m.StepsLeft = b - 1
	aC = Fn9481(m, 8505271, n, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[83])) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD <= 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, _consts[80])) = aD
	goto k
aF:
	ay = B | 32
	goto aG
aH:
	az = C | 32
	goto aI
aJ:
	aA = D | 32
	goto aK
aL:
	aB = E | 32
	goto aM
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, _consts[84])) = bv
	goto aO
as:
	bw = m.G0
	v = bw - 16
	m.G0 = v
	m.StepsLeft = b - 1
	bx = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn8957(m, R, bx, l1, l2)
	a = m.M
	b = m.StepsLeft
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+248)) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(h)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(h)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(h))) = 25873188
	m.StepsLeft = b - 1
	Fn913(m, v)
	a = m.M
	b = m.StepsLeft
	cP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	cQ = base.I64_div_s(cP, int64(1000))
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bz {
		goto g
	}
	a6 = float64(1.838821689216e+17)
	cR = *(*int64)(unsafe.Add(a, uint32(v)))
	J = base.F64_convert_i64_s(cQ + cR*1000)
	if base.F64_gt(J, a6) != 0 {
		goto aP
	}
	a7 = float64(-1.84303902528e+17)
	if base.F64_lt(J, a7) != 0 {
		goto aQ
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(J)&9223372036854775807) {
		goto aR
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	S = bA
	aq = J
p:
	*(*float64)(unsafe.Add(a, uint32(h)+128)) = aq
	bB = S&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(bB)
	base.MemoryFill(m, h+4, int32(0), int32(120))
	bC = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(bC)
g:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 25863652
	goto at
aR:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
aP:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	if aF&16 != 0 {
		S = aF
		aq = a6
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
aQ:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	if aG&16 != 0 {
		S = aG
		aq = a7
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
aq:
	bD = m.G0
	w = bD - 16
	m.G0 = w
	m.StepsLeft = b - 1
	bE = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn8957(m, T, bE, l1, l2)
	a = m.M
	b = m.StepsLeft
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+248)) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(i)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(i)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(i))) = 25873188
	m.StepsLeft = b - 1
	Fn913(m, w)
	a = m.M
	b = m.StepsLeft
	cS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	cT = base.I64_div_s(cS, int64(1000))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bG {
		goto h
	}
	a8 = float64(1.838821689216e+17)
	cU = *(*int64)(unsafe.Add(a, uint32(w)))
	K = base.F64_convert_i64_s(cT + cU*1000)
	if base.F64_gt(K, a8) != 0 {
		goto aS
	}
	a9 = float64(-1.84303902528e+17)
	if base.F64_lt(K, a9) != 0 {
		goto aT
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto aU
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+140)))
	U = bH
	ar = K
q:
	*(*float64)(unsafe.Add(a, uint32(i)+128)) = ar
	bI = U&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(i)+140)) = uint8(bI)
	base.MemoryFill(m, i+4, int32(0), int32(120))
	bJ = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+124)) = uint8(bJ)
h:
	m.G0 = w + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 25905996
	goto ar
aU:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
aS:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+140)))
	if aH&16 != 0 {
		U = aH
		ar = a8
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
aT:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+140)))
	if aI&16 != 0 {
		U = aI
		ar = a9
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
ao:
	m.StepsLeft = b - 1
	bK = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bL = Fn8957(m, V, bK, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bL))) = 25892092
	goto ap
am:
	m.StepsLeft = b - 1
	bM = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bN = Fn8957(m, W, bM, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN))) = 25876544
	goto an
ak:
	m.StepsLeft = b - 1
	bO = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bP = Fn8957(m, X, bO, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bP))) = 25876296
	goto al
ai:
	m.StepsLeft = b - 1
	bQ = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bR = Fn8957(m, Y, bQ, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bR))) = 25878556
	goto aj
ag:
	m.StepsLeft = b - 1
	bS = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bT = Fn8957(m, Z, bS, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bT))) = 25875664
	goto ah
ae:
	m.StepsLeft = b - 1
	bU = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bV = Fn8957(m, aa, bU, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV))) = 25876792
	goto af
ac:
	m.StepsLeft = b - 1
	bW = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bX = Fn8957(m, ab, bW, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bX))) = 25874032
	goto ad
aa:
	m.StepsLeft = b - 1
	bY = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn8957(m, ac, bY, l1, l2)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+232)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 25864104
	goto ab
Y:
	m.StepsLeft = b - 1
	b0 = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b1 = Fn8957(m, ad, b0, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b1))) = 25875000
	goto Z
W:
	m.StepsLeft = b - 1
	b2 = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn8957(m, ae, b2, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b3))) = 25866312
	goto X
U:
	m.StepsLeft = b - 1
	b4 = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b5 = Fn8957(m, af, b4, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5))) = 25871992
	goto V
S:
	m.StepsLeft = b - 1
	b6 = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b7 = Fn8957(m, ag, b6, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b7))) = 25872240
	goto T
Q:
	b8 = m.G0
	aK = 16
	x = b8 - aK
	m.G0 = x
	b9 = m.G0
	y = b9 - aK
	m.G0 = y
	m.StepsLeft = b - 1
	ca = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn8957(m, ah, ca, l1, l2)
	a = m.M
	b = m.StepsLeft
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+248)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(d))) = 25873188
	m.StepsLeft = b - 1
	Fn913(m, y)
	a = m.M
	b = m.StepsLeft
	cV = *(*int64)(unsafe.Add(a, uint32(y)+8))
	cW = base.I64_div_s(cV, int64(1000))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cc {
		goto i
	}
	ba = float64(1.838821689216e+17)
	cX = *(*int64)(unsafe.Add(a, uint32(y)))
	L = base.F64_convert_i64_s(cW + cX*1000)
	if base.F64_gt(L, ba) != 0 {
		goto aV
	}
	bb = float64(-1.84303902528e+17)
	if base.F64_lt(L, bb) != 0 {
		goto aW
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(L)&9223372036854775807) {
		goto aX
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	ai = cd
	as = L
r:
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = as
	ce = ai&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ce)
	base.MemoryFill(m, d+4, int32(0), int32(120))
	cf = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(cf)
i:
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879024
	z = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = z
	aN = 8402388
	j = x + 12
	cg = m.G0
	e = cg - 48
	m.G0 = e
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch ch {
	case 0:
		aj = 8637602
		goto l
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto i
aV:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if aL&16 != 0 {
		ai = aL
		as = ba
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto i
aW:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if aM&16 != 0 {
		ai = aM
		as = bb
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto i
j:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+143)))
	if cC != 4 {
		goto a0
	}
a1:
	m.G0 = x + 16
	goto R
a2:
	A = 0
	aT = 8492283
	cp = m.G0
	f = cp - 48
	m.G0 = f
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cq {
	case 0:
		al = 8637602
		goto m
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = 0
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if F < cj {
		r = F
		goto c
	}
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ck != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	r = F
c:
	m.G0 = e + 48
	goto a2
aY:
	aj = l1 + 19
	goto l
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if aO != 0 {
		goto a6
	}
	aP = 8637602
a7:
	aj = aP
	goto l
a6:
	aP = aO
	goto a7
a5:
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25543348
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aN
	m.StepsLeft = b - 1
	cl = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cl
	cY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cY
	m.StepsLeft = b - 1
	Fn8629(m, aj, e+8, e+16, j)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < cm {
		r = F
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if cn != 0 {
		ak = 15
		goto s
	}
	if o < 0 {
		r = o
		goto c
	}
	if o < z {
		goto a8
	}
	if o == z {
		goto a9
	}
	aS = 15
ba:
	ak = aS
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	r = o
	goto c
a8:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(o+z))) = uint8(aR)
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if co == -124 {
		ak = aR
		goto s
	}
	r = o
	goto c
a9:
	aS = -124
	goto ba
bb:
	if r != A-s {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 0 < cy {
		goto j
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+141)))
	if aZ&120 == 16 {
		goto j
	}
	cz = aZ&65415 | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+141)) = uint16(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	cB = cA & 253
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(cB)
	goto j
m:
	G = 0
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if G < cs {
		s = G
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ct != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	s = G
d:
	m.G0 = f + 48
	goto bb
a3:
	al = l1 + 19
	goto m
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if aU != 0 {
		goto bd
	}
	aV = 8637602
be:
	al = aV
	goto m
bd:
	aV = aU
	goto be
bc:
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25543348
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aT
	m.StepsLeft = b - 1
	cu = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cu
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cZ
	m.StepsLeft = b - 1
	Fn8629(m, al, f+8, f+16, j)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < cv {
		s = G
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if cw != 0 {
		am = 15
		goto t
	}
	if p < 0 {
		s = p
		goto d
	}
	if p < A {
		goto bf
	}
	if p == A {
		goto bg
	}
	aY = 15
bh:
	am = aY
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	s = p
	goto d
bf:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(p+A))) = uint8(aX)
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if cx == -124 {
		am = aX
		goto t
	}
	s = p
	goto d
bg:
	aY = -124
	goto bh
a0:
	cD = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+143)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	cF = cE & 253
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(cF)
	goto a1
O:
	m.StepsLeft = b - 1
	cG = Fn10589(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn8957(m, an, cG, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0))) = 25867020
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+232)) = uint8(cH)
	goto P
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var pK, k, pL, pM, pN, pO, c2, pP, c3, pQ, c, p, pR, c4, c5, c6 int32
	var y, c7, c8, c9, da, z, db, dc, dd, de, A, df, dg, dh, di, B int32
	var dj, dk, dl, dm, C, dn, do, dp, dq, D, dr, ds, dt, du, E, dv int32
	var dw, dx, dy, F, dz, dA, dB, dC, G, dD, dE, dF, dG, H, dH, dI int32
	var dJ, dK, I, dL, dM, dN, dO, J, dP, dQ, dR, dS, K, dT, dU, dV int32
	var dW, L, dX, dY, dZ, d0, N, d1, d2, d3, d4, O, d5, d6, d7, d8 int32
	var P, d9, ea, eb, ec, Q, ed, ee, ef, eg, R, eh, ei, ej, ek, S int32
	var el, em, en, eo, T, ep, eq, er, es, U, et, V, pS, eu, ev, ew int32
	var W, ex, ey, ez, pT, pU, pV, X, eA, o, pW, Y, pX, pY, pZ, p0 int32
	var p1, p2, eB, p3, eC, p4, d, q, p5, eD, eE, eF, Z, eG, eH, eI int32
	var eJ, aa, eK, eL, eM, eN, ab, eO, eP, eQ, eR, ac, eS, eT, eU, eV int32
	var ad, eW, eX, eY, eZ, ae, e0, e1, e2, e3, af, e4, e5, e6, e7, ag int32
	var e8, e9, fa, fb, ah, fc, fd, fe, ff, ai, fg, fh, fi, fj, aj, fk int32
	var fl, fm, fn, ak, fo, fp, fq, fr, al, fs, ft, fu, fv, am, fw, fx int32
	var fy, fz, an, fA, fB, fC, fD, ao, fE, fF, fG, fH, ap, fI, fJ, fK int32
	var fL, aq, fM, fN, fO, fP, ar, fQ, fR, fS, fT, as, fU, fV, fW, fX int32
	var at, fY, fZ, f0, f1, au, f2, av, p6, f3, f4, f5, aw, f6, f7, f8 int32
	var p7, p8, p9, ax, qa, qb, qc, qd, qe, qf, qg, qh, f9, qi, ga, qj int32
	var e, r, qk, gb, gc, gd, ay, ge, gf, gg, gh, az, gi, gj, gk, gl int32
	var aA, gm, gn, gp, gq, aB, gr, gs, gt, gu, aC, gv, gw, gx, gy, aD int32
	var gz, gA, gB, gC, aE, gD, gE, gF, gG, aF, gH, gI, gJ, gK, aG, gL int32
	var gM, gN, gO, aH, gP, gQ, gR, gS, aI, gT, gU, gV, gW, aJ, gX, gY int32
	var gZ, g0, aK, g1, g2, g3, g4, aL, g5, g6, g7, g8, aM, g9, ha, hb int32
	var hc, aN, hd, he, hf, hg, aO, hh, hi, hj, hk, aP, hl, hm, hn, ho int32
	var aQ, hp, hq, hr, hs, aR, ht, hu, hv, hw, aS, hx, hy, hz, hA, aT int32
	var hB, aU, ql, hC, hD, hE, aV, hF, hG, hH, qm, qn, qo, aW, qp, qq int32
	var qr, qs, qt, qu, qv, qw, qx, hI, qy, hJ, qz, f, s, qA, hK, hL int32
	var hM, aX, hN, hO, hP, hQ, aY, hR, hS, hT, hU, aZ, hV, hW, hX, hY int32
	var a0, hZ, h0, h1, h2, a1, h3, h4, h5, h6, a2, h7, h8, h9, ia, a3 int32
	var ib, ic, id, ie, a4, ig, ih, ii, ij, a5, ik, il, im, in, a6, io int32
	var ip, iq, ir, a7, is, it, iu, iv, a8, iw, ix, iy, iz, a9, iA, iB int32
	var iC, iD, ba, iE, iF, iG, iH, bb, iI, iJ, iK, iL, bc, iM, iN, iO int32
	var iP, bd, iQ, iR, iS, iT, be, iU, iV, iW, iX, bf, iY, iZ, i0, i1 int32
	var bg, i2, i3, i4, i5, bh, i6, i7, i8, i9, bi, ja, bj, qB, jb, jc int32
	var jd, bk, je, jf, jg, qC, qD, qE, bl, qF, qG, qH, jh, qI, g, t int32
	var qJ, ji, jj, jk, bm, jl, jm, jn, jo, bn, jp, jq, jr, js, bo, jt int32
	var ju, jv, jw, bp, jx, jy, jz, jA, bq, jB, jC, jD, jE, br, jF, jG int32
	var jH, jI, bs, jJ, jK, jL, jM, bt, jN, jO, jP, jQ, bu, jR, jS, jT int32
	var jU, bv, jV, jW, jX, jY, bw, jZ, j0, j1, j2, bx, j3, j4, j5, j6 int32
	var by, j7, j8, j9, ka, bz, kb, kc, kd, ke, bA, kf, kg, kh, ki, bB int32
	var kj, kk, kl, km, bC, kn, ko, kp, kq, bD, kr, ks, kt, ku, bE, kv int32
	var kw, kx, ky, bF, kz, kA, kB, kC, bG, kD, kE, kF, kG, bH, kH, bI int32
	var qK, kI, kJ, kK, bJ, kL, kM, kN, qL, qM, qN, qO, bK, bL, qP, kO int32
	var qQ, qR, qS, bM, kP, qT, kQ, kR, bN, kS, qU, qV, qW, kT, kU, qX int32
	var bO, kV, qY, kW, qZ, l, n, q0, q1, kX, q2, kY, q3, h, u, q4 int32
	var kZ, k0, k1, bP, k2, k3, k4, k5, bQ, k6, k7, k8, k9, bR, la, lb int32
	var lc, ld, bS, le, lf, lg, lh, bT, li, lj, lk, ll, bU, lm, ln, lo int32
	var lp, bV, lq, lr, ls, lt, bW, lu, lv, lw, lx, bX, ly, lz, lA, lB int32
	var bY, lC, lD, lE, lF, bZ, lG, lH, lI, lJ, b0, lK, lL, lM, lN, b1 int32
	var lO, lP, lQ, lR, b2, lS, lT, lU, lV, b3, lW, lX, lY, lZ, b4, l4 int32
	var l5, l6, l7, b5, l8, l9, ma, mb, b6, mc, md, me, mf, b7, mg, mh int32
	var mi, mj, b8, mk, ml, mm, mn, b9, mo, mp, mq, mr, ca, ms, cb, q5 int32
	var mt, mu, mv, cc, mw, mx, my, q6, q7, q8, cd, q9, ra, rb, mz, mA int32
	var mB, mC, mD, rc, mE, rd, i, v, re, mF, mG, mH, ce, mI, mJ, mK int32
	var mL, cf, mM, mN, mO, mP, cg, mQ, mR, mS, mT, ch, mU, mV, mW, mX int32
	var ci, mY, mZ, m0, m1, cj, m2, m3, m4, m5, ck, m6, m7, m8, m9, cl int32
	var na, nb, nc, nd, cm, ne, nf, ng, nh, cn, ni, nj, nk, nl, co, nm int32
	var nn, no, np, cp, nq, nr, ns, nt, cq, nu, nv, nw, nx, cr, ny, nz int32
	var nA, nB, cs, nC, nD, nE, nF, ct, nG, nH, nI, nJ, cu, nK, nL, nM int32
	var nN, cv, nO, nP, nQ, nR, cw, nS, nT, nU, nV, cx, nW, nX, nY, nZ int32
	var cy, n0, n1, n2, n3, cz, n4, cA, rf, n5, n6, n7, cB, n8, n9, oa int32
	var rg, rh, ri, rj, ob, cC, rk, w, rl, rm, rn, ro, rp, rq, oc, rr int32
	var od, rs, j, x, rt, oe, of, og, cD, oh, oi, oj, ok, cE, ol, om int32
	var on, oo, cF, op, oq, or, os, cG, ot, ou, ov, ow, cH, ox, oy, oz int32
	var oA, cI, oB, oC, oD, oE, cJ, oF, oG, oH, oI, cK, oJ, oK, oL, oM int32
	var cL, oN, oO, oP, oQ, cM, oR, oS, oT, oU, cN, oV, oW, oX, oY, cO int32
	var oZ, o0, o1, o2, cP, o3, o4, o5, o6, cQ, o7, o8, o9, pa, cR, pb int32
	var pc, pd, pe, cS, pf, pg, ph, pi, cT, pj, pk, pl, pm, cU, pn, po int32
	var pp, pq, cV, pr, ps, pt, pu, cW, pv, pw, px, py, cX, pz, pA, pB int32
	var pC, cY, pD, cZ, ru, pE, pF, pG, c0, pH, pI, pJ, rv, rw, rx, c1 int32
	var ry, rz, rA int32
	pK = m.G0
	k = pK - 16
	m.G0 = k
	pL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < pL {
		goto c
	}
	if 24 <= uint32(l1) {
		goto f
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if pM&8 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if c2 == 127 {
		goto i
	}
	X = c2
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+121)) = uint8(X)
	eA = 1
	o = X + eA
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(o)
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Y = pW & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Y)
	switch l1 - eA {
	case 0, 18:
		goto k
	case 1:
		goto d
	case 2, 3:
		goto l
	default:
	case 7:
		goto m
	case 16:
		goto n
	}
o:
	rl = *(*int32)(unsafe.Add(a, uint32(l0)))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	m.StepsLeft = b - 1
	rn = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ro&8 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2))) = rn
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if oc == 127 {
		goto r
	}
	c1 = oc
s:
	ry = c1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ry)
	*(*uint8)(unsafe.Add(a, uint32(l0+100+l1))) = uint8(c1)
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	rA = rz & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(rA)
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	pN = *(*int32)(unsafe.Add(a, uint32(l0)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+128))
	m.StepsLeft = b - 1
	m.T0[pO].(func(*base.Module, int32, int32))(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	pP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(pP)
	c3 = 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(pQ)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	pR = base.B2i32(base.I32_extend8_s(p) <= c)
	c4 = 127
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	c6 = base.I32_extend8_s(c5)
	if base.I32_extend8_s(p) <= c {
		goto u
	}
	y = p
v:
	c7 = base.B2i32(c < c6) & base.B2i32(c6 < base.I32_extend8_s(y))
	if c7 != 0 {
		goto w
	}
	c8 = 0 - (pR | base.B2i32(p == c4))
x:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	da = base.I32_extend8_s(c9)
	if c7 != 0 {
		goto y
	}
	z = y
z:
	db = base.B2i32(c < da) & base.B2i32(da < base.I32_extend8_s(z))
	if db != 0 {
		goto A
	}
	dc = c8
B:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	de = base.I32_extend8_s(dd)
	if db != 0 {
		goto C
	}
	A = z
D:
	df = base.B2i32(c < de) & base.B2i32(de < base.I32_extend8_s(A))
	if df != 0 {
		goto E
	}
	dg = dc
F:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	di = base.I32_extend8_s(dh)
	if df != 0 {
		goto G
	}
	B = A
H:
	dj = base.B2i32(c < di) & base.B2i32(di < base.I32_extend8_s(B))
	if dj != 0 {
		goto I
	}
	dk = dg
J:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	dm = base.I32_extend8_s(dl)
	if dj != 0 {
		goto K
	}
	C = B
L:
	dn = base.B2i32(c < dm) & base.B2i32(dm < base.I32_extend8_s(C))
	if dn != 0 {
		goto M
	}
	do = dk
N:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	dq = base.I32_extend8_s(dp)
	if dn != 0 {
		goto O
	}
	D = C
P:
	dr = base.B2i32(c < dq) & base.B2i32(dq < base.I32_extend8_s(D))
	if dr != 0 {
		goto Q
	}
	ds = do
R:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	du = base.I32_extend8_s(dt)
	if dr != 0 {
		goto S
	}
	E = D
T:
	dv = base.B2i32(c < du) & base.B2i32(du < base.I32_extend8_s(E))
	if dv != 0 {
		goto U
	}
	dw = ds
V:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	dy = base.I32_extend8_s(dx)
	if dv != 0 {
		goto W
	}
	F = E
X:
	dz = base.B2i32(c < dy) & base.B2i32(dy < base.I32_extend8_s(F))
	if dz != 0 {
		goto Y
	}
	dA = dw
Z:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	dC = base.I32_extend8_s(dB)
	if dz != 0 {
		goto aa
	}
	G = F
ab:
	dD = base.B2i32(c < dC) & base.B2i32(dC < base.I32_extend8_s(G))
	if dD != 0 {
		goto ac
	}
	dE = dA
ad:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	dG = base.I32_extend8_s(dF)
	if dD != 0 {
		goto ae
	}
	H = G
af:
	dH = base.B2i32(c < dG) & base.B2i32(dG < base.I32_extend8_s(H))
	if dH != 0 {
		goto ag
	}
	dI = dE
ah:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	dK = base.I32_extend8_s(dJ)
	if dH != 0 {
		goto ai
	}
	I = H
aj:
	dL = base.B2i32(c < dK) & base.B2i32(dK < base.I32_extend8_s(I))
	if dL != 0 {
		goto ak
	}
	dM = dI
al:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	dO = base.I32_extend8_s(dN)
	if dL != 0 {
		goto am
	}
	J = I
an:
	dP = base.B2i32(c < dO) & base.B2i32(dO < base.I32_extend8_s(J))
	if dP != 0 {
		goto ao
	}
	dQ = dM
ap:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	dS = base.I32_extend8_s(dR)
	if dP != 0 {
		goto aq
	}
	K = J
ar:
	dT = base.B2i32(c < dS) & base.B2i32(dS < base.I32_extend8_s(K))
	if dT != 0 {
		goto as
	}
	dU = dQ
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	dW = base.I32_extend8_s(dV)
	if dT != 0 {
		goto au
	}
	L = K
av:
	dX = base.B2i32(c < dW) & base.B2i32(dW < base.I32_extend8_s(L))
	if dX != 0 {
		goto aw
	}
	dY = dU
ax:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	d0 = base.I32_extend8_s(dZ)
	if dX != 0 {
		goto ay
	}
	N = L
az:
	d1 = base.B2i32(c < d0) & base.B2i32(d0 < base.I32_extend8_s(N))
	if d1 != 0 {
		goto aA
	}
	d2 = dY
aB:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	d4 = base.I32_extend8_s(d3)
	if d1 != 0 {
		goto aC
	}
	O = N
aD:
	d5 = base.B2i32(c < d4) & base.B2i32(d4 < base.I32_extend8_s(O))
	if d5 != 0 {
		goto aE
	}
	d6 = d2
aF:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	d8 = base.I32_extend8_s(d7)
	if d5 != 0 {
		goto aG
	}
	P = O
aH:
	d9 = base.B2i32(c < d8) & base.B2i32(d8 < base.I32_extend8_s(P))
	if d9 != 0 {
		goto aI
	}
	ea = d6
aJ:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	ec = base.I32_extend8_s(eb)
	if d9 != 0 {
		goto aK
	}
	Q = P
aL:
	ed = base.B2i32(c < ec) & base.B2i32(ec < base.I32_extend8_s(Q))
	if ed != 0 {
		goto aM
	}
	ee = ea
aN:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	eg = base.I32_extend8_s(ef)
	if ed != 0 {
		goto aO
	}
	R = Q
aP:
	eh = base.B2i32(c < eg) & base.B2i32(eg < base.I32_extend8_s(R))
	if eh != 0 {
		goto aQ
	}
	ei = ee
aR:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	ek = base.I32_extend8_s(ej)
	if eh != 0 {
		goto aS
	}
	S = R
aT:
	el = base.B2i32(c < ek) & base.B2i32(ek < base.I32_extend8_s(S))
	if el != 0 {
		goto aU
	}
	em = ei
aV:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	eo = base.I32_extend8_s(en)
	if el != 0 {
		goto aW
	}
	T = S
aX:
	ep = base.B2i32(c < eo) & base.B2i32(eo < base.I32_extend8_s(T))
	if ep != 0 {
		goto aY
	}
	eq = em
aZ:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	es = base.I32_extend8_s(er)
	if ep != 0 {
		goto a0
	}
	U = T
a1:
	et = base.B2i32(c < es) & base.B2i32(es < base.I32_extend8_s(U))
	if et != 0 {
		goto a2
	}
	V = eq
a3:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	eu = base.I32_extend8_s(pS)
	if et != 0 {
		goto a4
	}
	ev = U
a5:
	if eu < base.I32_extend8_s(ev) {
		goto a6
	}
	ew = V
a7:
	if c < eu {
		goto a8
	}
	W = V
a9:
	if 0 <= W {
		goto ba
	}
bb:
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	pU = pT + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(pU)
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	X = pV
	goto j
u:
	y = c4
	goto v
w:
	c8 = 1
	goto x
y:
	z = c5
	goto z
A:
	dc = 2
	goto B
C:
	A = c9
	goto D
E:
	dg = 3
	goto F
G:
	B = dd
	goto H
I:
	dk = 4
	goto J
K:
	C = dh
	goto L
M:
	do = 5
	goto N
O:
	D = dl
	goto P
Q:
	ds = 6
	goto R
S:
	E = dp
	goto T
U:
	dw = 7
	goto V
W:
	F = dt
	goto X
Y:
	dA = 8
	goto Z
aa:
	G = dx
	goto ab
ac:
	dE = 9
	goto ad
ae:
	H = dB
	goto af
ag:
	dI = 10
	goto ah
ai:
	I = dF
	goto aj
ak:
	dM = 11
	goto al
am:
	J = dJ
	goto an
ao:
	dQ = 12
	goto ap
aq:
	K = dN
	goto ar
as:
	dU = 13
	goto at
au:
	L = dR
	goto av
aw:
	dY = 14
	goto ax
ay:
	N = dV
	goto az
aA:
	d2 = 15
	goto aB
aC:
	O = dZ
	goto aD
aE:
	d6 = 16
	goto aF
aG:
	P = d3
	goto aH
aI:
	ea = 17
	goto aJ
aK:
	Q = d7
	goto aL
aM:
	ee = 18
	goto aN
aO:
	R = eb
	goto aP
aQ:
	ei = 19
	goto aR
aS:
	S = ef
	goto aT
aU:
	em = 20
	goto aV
aW:
	T = ej
	goto aX
aY:
	eq = 21
	goto aZ
a0:
	U = en
	goto a1
a2:
	V = 22
	goto a3
a4:
	ev = er
	goto a5
a6:
	ew = 23
	goto a7
a8:
	W = ew
	goto a9
ba:
	ex = 1
	ey = c + ex
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint32(W+(l0+100)))) = uint8(ey)
	ez = c3 - ex
	if ez != 0 {
		c3 = ez
		goto t
	}
	goto bb
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(w)
	goto o
l:
	rb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	mz = int32(uint32(rb)>>3) & 15
	if l2 != 0 {
		goto bc
	}
	mD = mz
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = mD
	if o&255 == 127 {
		goto be
	}
	ob = Y
	cC = o
bf:
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(cC)
	rk = cC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(rk)
	w = ob
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	if o&255 == 127 {
		goto bg
	}
	bK = Y
	bL = o
bh:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(bL)
	qP = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qP)
	kO = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kO < qQ {
		l = bK
		n = kO
		goto a
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+124))
	m.StepsLeft = b - 1
	m.T0[qS].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	kP = 0
	qT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kP < qT {
		l = bM
		n = kP
		goto a
	}
	if bM&20 == 4 {
		goto bi
	}
	kQ = -12
bj:
	kR = kQ & bM
	bN = kR | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bN)
	kS = 0
	qU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kS < qU {
		l = bN
		n = kS
		goto a
	}
	if kR&2 == 0 {
		goto bk
	}
	kW = bN
bl:
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = kW
	n = qZ
a:
	if l&8 != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if kX == 127 {
		goto bo
	}
	cd = kX
bp:
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(cd)
	q9 = cd + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q9)
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	w = ra & -12
	goto b
d:
	qs = *(*int32)(unsafe.Add(a, uint32(l0)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	m.StepsLeft = b - 1
	qu = m.T0[qt].(func(*base.Module, int32, int32) int32)(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if qv&8 != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = qu
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if hI == 127 {
		goto bs
	}
	bl = hI
bt:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(bl)
	qF = bl + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	w = qG & -12
	goto b
n:
	qc = *(*int32)(unsafe.Add(a, uint32(l0)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	m.StepsLeft = b - 1
	qe = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if qf&8 != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = qe
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if f9 == 127 {
		goto bw
	}
	aW = f9
bx:
	*(*uint8)(unsafe.Add(a, uint32(l0)+103)) = uint8(aW)
	qp = aW + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qp)
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	qr = qq & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(qr)
	goto d
k:
	pX = *(*int32)(unsafe.Add(a, uint32(l0)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+72))
	m.StepsLeft = b - 1
	pZ = m.T0[pY].(func(*base.Module, int32, int32) int32)(m, l0, 6)
	a = m.M
	b = m.StepsLeft
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if p0&8 != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = pZ
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if eB == 127 {
		goto bA
	}
	ax = eB
bB:
	*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(ax)
	qa = ax + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qa)
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	w = qb & -12
	goto b
by:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+128))
	m.StepsLeft = b - 1
	m.T0[p2].(func(*base.Module, int32, int32))(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	p3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(p3)
	eC = 24
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	d = base.I32_extend8_s(p4)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	p5 = base.B2i32(base.I32_extend8_s(q) <= d)
	eD = 127
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	eF = base.I32_extend8_s(eE)
	if base.I32_extend8_s(q) <= d {
		goto bD
	}
	Z = q
bE:
	eG = base.B2i32(d < eF) & base.B2i32(eF < base.I32_extend8_s(Z))
	if eG != 0 {
		goto bF
	}
	eH = 0 - (p5 | base.B2i32(q == eD))
bG:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	eJ = base.I32_extend8_s(eI)
	if eG != 0 {
		goto bH
	}
	aa = Z
bI:
	eK = base.B2i32(d < eJ) & base.B2i32(eJ < base.I32_extend8_s(aa))
	if eK != 0 {
		goto bJ
	}
	eL = eH
bK:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	eN = base.I32_extend8_s(eM)
	if eK != 0 {
		goto bL
	}
	ab = aa
bM:
	eO = base.B2i32(d < eN) & base.B2i32(eN < base.I32_extend8_s(ab))
	if eO != 0 {
		goto bN
	}
	eP = eL
bO:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	eR = base.I32_extend8_s(eQ)
	if eO != 0 {
		goto bP
	}
	ac = ab
bQ:
	eS = base.B2i32(d < eR) & base.B2i32(eR < base.I32_extend8_s(ac))
	if eS != 0 {
		goto bR
	}
	eT = eP
bS:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	eV = base.I32_extend8_s(eU)
	if eS != 0 {
		goto bT
	}
	ad = ac
bU:
	eW = base.B2i32(d < eV) & base.B2i32(eV < base.I32_extend8_s(ad))
	if eW != 0 {
		goto bV
	}
	eX = eT
bW:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	eZ = base.I32_extend8_s(eY)
	if eW != 0 {
		goto bX
	}
	ae = ad
bY:
	e0 = base.B2i32(d < eZ) & base.B2i32(eZ < base.I32_extend8_s(ae))
	if e0 != 0 {
		goto bZ
	}
	e1 = eX
b0:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	e3 = base.I32_extend8_s(e2)
	if e0 != 0 {
		goto b1
	}
	af = ae
b2:
	e4 = base.B2i32(d < e3) & base.B2i32(e3 < base.I32_extend8_s(af))
	if e4 != 0 {
		goto b3
	}
	e5 = e1
b4:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	e7 = base.I32_extend8_s(e6)
	if e4 != 0 {
		goto b5
	}
	ag = af
b6:
	e8 = base.B2i32(d < e7) & base.B2i32(e7 < base.I32_extend8_s(ag))
	if e8 != 0 {
		goto b7
	}
	e9 = e5
b8:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	fb = base.I32_extend8_s(fa)
	if e8 != 0 {
		goto b9
	}
	ah = ag
ca:
	fc = base.B2i32(d < fb) & base.B2i32(fb < base.I32_extend8_s(ah))
	if fc != 0 {
		goto cb
	}
	fd = e9
cc:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	ff = base.I32_extend8_s(fe)
	if fc != 0 {
		goto cd
	}
	ai = ah
ce:
	fg = base.B2i32(d < ff) & base.B2i32(ff < base.I32_extend8_s(ai))
	if fg != 0 {
		goto cf
	}
	fh = fd
cg:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	fj = base.I32_extend8_s(fi)
	if fg != 0 {
		goto ch
	}
	aj = ai
ci:
	fk = base.B2i32(d < fj) & base.B2i32(fj < base.I32_extend8_s(aj))
	if fk != 0 {
		goto cj
	}
	fl = fh
ck:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	fn = base.I32_extend8_s(fm)
	if fk != 0 {
		goto cl
	}
	ak = aj
cm:
	fo = base.B2i32(d < fn) & base.B2i32(fn < base.I32_extend8_s(ak))
	if fo != 0 {
		goto cn
	}
	fp = fl
co:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	fr = base.I32_extend8_s(fq)
	if fo != 0 {
		goto cp
	}
	al = ak
cq:
	fs = base.B2i32(d < fr) & base.B2i32(fr < base.I32_extend8_s(al))
	if fs != 0 {
		goto cr
	}
	ft = fp
cs:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	fv = base.I32_extend8_s(fu)
	if fs != 0 {
		goto ct
	}
	am = al
cu:
	fw = base.B2i32(d < fv) & base.B2i32(fv < base.I32_extend8_s(am))
	if fw != 0 {
		goto cv
	}
	fx = ft
cw:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	fz = base.I32_extend8_s(fy)
	if fw != 0 {
		goto cx
	}
	an = am
cy:
	fA = base.B2i32(d < fz) & base.B2i32(fz < base.I32_extend8_s(an))
	if fA != 0 {
		goto cz
	}
	fB = fx
cA:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	fD = base.I32_extend8_s(fC)
	if fA != 0 {
		goto cB
	}
	ao = an
cC:
	fE = base.B2i32(d < fD) & base.B2i32(fD < base.I32_extend8_s(ao))
	if fE != 0 {
		goto cD
	}
	fF = fB
cE:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	fH = base.I32_extend8_s(fG)
	if fE != 0 {
		goto cF
	}
	ap = ao
cG:
	fI = base.B2i32(d < fH) & base.B2i32(fH < base.I32_extend8_s(ap))
	if fI != 0 {
		goto cH
	}
	fJ = fF
cI:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	fL = base.I32_extend8_s(fK)
	if fI != 0 {
		goto cJ
	}
	aq = ap
cK:
	fM = base.B2i32(d < fL) & base.B2i32(fL < base.I32_extend8_s(aq))
	if fM != 0 {
		goto cL
	}
	fN = fJ
cM:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	fP = base.I32_extend8_s(fO)
	if fM != 0 {
		goto cN
	}
	ar = aq
cO:
	fQ = base.B2i32(d < fP) & base.B2i32(fP < base.I32_extend8_s(ar))
	if fQ != 0 {
		goto cP
	}
	fR = fN
cQ:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	fT = base.I32_extend8_s(fS)
	if fQ != 0 {
		goto cR
	}
	as = ar
cS:
	fU = base.B2i32(d < fT) & base.B2i32(fT < base.I32_extend8_s(as))
	if fU != 0 {
		goto cT
	}
	fV = fR
cU:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	fX = base.I32_extend8_s(fW)
	if fU != 0 {
		goto cV
	}
	at = as
cW:
	fY = base.B2i32(d < fX) & base.B2i32(fX < base.I32_extend8_s(at))
	if fY != 0 {
		goto cX
	}
	fZ = fV
cY:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	f1 = base.I32_extend8_s(f0)
	if fY != 0 {
		goto cZ
	}
	au = at
c0:
	f2 = base.B2i32(d < f1) & base.B2i32(f1 < base.I32_extend8_s(au))
	if f2 != 0 {
		goto c1
	}
	av = fZ
c2:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	f3 = base.I32_extend8_s(p6)
	if f2 != 0 {
		goto c3
	}
	f4 = au
c4:
	if f3 < base.I32_extend8_s(f4) {
		goto c5
	}
	f5 = av
c6:
	if d < f3 {
		goto c7
	}
	aw = av
c8:
	if 0 <= aw {
		goto c9
	}
da:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	p8 = p7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(p8)
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ax = p9
	goto bB
bD:
	Z = eD
	goto bE
bF:
	eH = 1
	goto bG
bH:
	aa = eE
	goto bI
bJ:
	eL = 2
	goto bK
bL:
	ab = eI
	goto bM
bN:
	eP = 3
	goto bO
bP:
	ac = eM
	goto bQ
bR:
	eT = 4
	goto bS
bT:
	ad = eQ
	goto bU
bV:
	eX = 5
	goto bW
bX:
	ae = eU
	goto bY
bZ:
	e1 = 6
	goto b0
b1:
	af = eY
	goto b2
b3:
	e5 = 7
	goto b4
b5:
	ag = e2
	goto b6
b7:
	e9 = 8
	goto b8
b9:
	ah = e6
	goto ca
cb:
	fd = 9
	goto cc
cd:
	ai = fa
	goto ce
cf:
	fh = 10
	goto cg
ch:
	aj = fe
	goto ci
cj:
	fl = 11
	goto ck
cl:
	ak = fi
	goto cm
cn:
	fp = 12
	goto co
cp:
	al = fm
	goto cq
cr:
	ft = 13
	goto cs
ct:
	am = fq
	goto cu
cv:
	fx = 14
	goto cw
cx:
	an = fu
	goto cy
cz:
	fB = 15
	goto cA
cB:
	ao = fy
	goto cC
cD:
	fF = 16
	goto cE
cF:
	ap = fC
	goto cG
cH:
	fJ = 17
	goto cI
cJ:
	aq = fG
	goto cK
cL:
	fN = 18
	goto cM
cN:
	ar = fK
	goto cO
cP:
	fR = 19
	goto cQ
cR:
	as = fO
	goto cS
cT:
	fV = 20
	goto cU
cV:
	at = fS
	goto cW
cX:
	fZ = 21
	goto cY
cZ:
	au = fW
	goto c0
c1:
	av = 22
	goto c2
c3:
	f4 = f0
	goto c4
c5:
	f5 = 23
	goto c6
c7:
	aw = f5
	goto c8
c9:
	f6 = 1
	f7 = d + f6
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(aw+(l0+100)))) = uint8(f7)
	f8 = eC - f6
	if f8 != 0 {
		eC = f8
		goto bC
	}
	goto da
bu:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	qg = *(*int32)(unsafe.Add(a, uint32(l0)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+128))
	m.StepsLeft = b - 1
	m.T0[qh].(func(*base.Module, int32, int32))(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	qi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qi)
	ga = 24
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	e = base.I32_extend8_s(qj)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	qk = base.B2i32(base.I32_extend8_s(r) <= e)
	gb = 127
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	gd = base.I32_extend8_s(gc)
	if base.I32_extend8_s(r) <= e {
		goto dc
	}
	ay = r
dd:
	ge = base.B2i32(e < gd) & base.B2i32(gd < base.I32_extend8_s(ay))
	if ge != 0 {
		goto de
	}
	gf = 0 - (qk | base.B2i32(r == gb))
df:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	gh = base.I32_extend8_s(gg)
	if ge != 0 {
		goto dg
	}
	az = ay
dh:
	gi = base.B2i32(e < gh) & base.B2i32(gh < base.I32_extend8_s(az))
	if gi != 0 {
		goto di
	}
	gj = gf
dj:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	gl = base.I32_extend8_s(gk)
	if gi != 0 {
		goto dk
	}
	aA = az
dl:
	gm = base.B2i32(e < gl) & base.B2i32(gl < base.I32_extend8_s(aA))
	if gm != 0 {
		goto dm
	}
	gn = gj
dn:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	gq = base.I32_extend8_s(gp)
	if gm != 0 {
		goto do
	}
	aB = aA
dp:
	gr = base.B2i32(e < gq) & base.B2i32(gq < base.I32_extend8_s(aB))
	if gr != 0 {
		goto dq
	}
	gs = gn
dr:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	gu = base.I32_extend8_s(gt)
	if gr != 0 {
		goto ds
	}
	aC = aB
dt:
	gv = base.B2i32(e < gu) & base.B2i32(gu < base.I32_extend8_s(aC))
	if gv != 0 {
		goto du
	}
	gw = gs
dv:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	gy = base.I32_extend8_s(gx)
	if gv != 0 {
		goto dw
	}
	aD = aC
dx:
	gz = base.B2i32(e < gy) & base.B2i32(gy < base.I32_extend8_s(aD))
	if gz != 0 {
		goto dy
	}
	gA = gw
dz:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	gC = base.I32_extend8_s(gB)
	if gz != 0 {
		goto dA
	}
	aE = aD
dB:
	gD = base.B2i32(e < gC) & base.B2i32(gC < base.I32_extend8_s(aE))
	if gD != 0 {
		goto dC
	}
	gE = gA
dD:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	gG = base.I32_extend8_s(gF)
	if gD != 0 {
		goto dE
	}
	aF = aE
dF:
	gH = base.B2i32(e < gG) & base.B2i32(gG < base.I32_extend8_s(aF))
	if gH != 0 {
		goto dG
	}
	gI = gE
dH:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	gK = base.I32_extend8_s(gJ)
	if gH != 0 {
		goto dI
	}
	aG = aF
dJ:
	gL = base.B2i32(e < gK) & base.B2i32(gK < base.I32_extend8_s(aG))
	if gL != 0 {
		goto dK
	}
	gM = gI
dL:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	gO = base.I32_extend8_s(gN)
	if gL != 0 {
		goto dM
	}
	aH = aG
dN:
	gP = base.B2i32(e < gO) & base.B2i32(gO < base.I32_extend8_s(aH))
	if gP != 0 {
		goto dO
	}
	gQ = gM
dP:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	gS = base.I32_extend8_s(gR)
	if gP != 0 {
		goto dQ
	}
	aI = aH
dR:
	gT = base.B2i32(e < gS) & base.B2i32(gS < base.I32_extend8_s(aI))
	if gT != 0 {
		goto dS
	}
	gU = gQ
dT:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	gW = base.I32_extend8_s(gV)
	if gT != 0 {
		goto dU
	}
	aJ = aI
dV:
	gX = base.B2i32(e < gW) & base.B2i32(gW < base.I32_extend8_s(aJ))
	if gX != 0 {
		goto dW
	}
	gY = gU
dX:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	g0 = base.I32_extend8_s(gZ)
	if gX != 0 {
		goto dY
	}
	aK = aJ
dZ:
	g1 = base.B2i32(e < g0) & base.B2i32(g0 < base.I32_extend8_s(aK))
	if g1 != 0 {
		goto d0
	}
	g2 = gY
d1:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	g4 = base.I32_extend8_s(g3)
	if g1 != 0 {
		goto d2
	}
	aL = aK
d3:
	g5 = base.B2i32(e < g4) & base.B2i32(g4 < base.I32_extend8_s(aL))
	if g5 != 0 {
		goto d4
	}
	g6 = g2
d5:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	g8 = base.I32_extend8_s(g7)
	if g5 != 0 {
		goto d6
	}
	aM = aL
d7:
	g9 = base.B2i32(e < g8) & base.B2i32(g8 < base.I32_extend8_s(aM))
	if g9 != 0 {
		goto d8
	}
	ha = g6
d9:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	hc = base.I32_extend8_s(hb)
	if g9 != 0 {
		goto ea
	}
	aN = aM
eb:
	hd = base.B2i32(e < hc) & base.B2i32(hc < base.I32_extend8_s(aN))
	if hd != 0 {
		goto ec
	}
	he = ha
ed:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	hg = base.I32_extend8_s(hf)
	if hd != 0 {
		goto ee
	}
	aO = aN
ef:
	hh = base.B2i32(e < hg) & base.B2i32(hg < base.I32_extend8_s(aO))
	if hh != 0 {
		goto eg
	}
	hi = he
eh:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	hk = base.I32_extend8_s(hj)
	if hh != 0 {
		goto ei
	}
	aP = aO
ej:
	hl = base.B2i32(e < hk) & base.B2i32(hk < base.I32_extend8_s(aP))
	if hl != 0 {
		goto ek
	}
	hm = hi
el:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	ho = base.I32_extend8_s(hn)
	if hl != 0 {
		goto em
	}
	aQ = aP
en:
	hp = base.B2i32(e < ho) & base.B2i32(ho < base.I32_extend8_s(aQ))
	if hp != 0 {
		goto eo
	}
	hq = hm
ep:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	hs = base.I32_extend8_s(hr)
	if hp != 0 {
		goto eq
	}
	aR = aQ
er:
	ht = base.B2i32(e < hs) & base.B2i32(hs < base.I32_extend8_s(aR))
	if ht != 0 {
		goto es
	}
	hu = hq
et:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	hw = base.I32_extend8_s(hv)
	if ht != 0 {
		goto eu
	}
	aS = aR
ev:
	hx = base.B2i32(e < hw) & base.B2i32(hw < base.I32_extend8_s(aS))
	if hx != 0 {
		goto ew
	}
	hy = hu
ex:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	hA = base.I32_extend8_s(hz)
	if hx != 0 {
		goto ey
	}
	aT = aS
ez:
	hB = base.B2i32(e < hA) & base.B2i32(hA < base.I32_extend8_s(aT))
	if hB != 0 {
		goto eA
	}
	aU = hy
eB:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	hC = base.I32_extend8_s(ql)
	if hB != 0 {
		goto eC
	}
	hD = aT
eD:
	if hC < base.I32_extend8_s(hD) {
		goto eE
	}
	hE = aU
eF:
	if e < hC {
		goto eG
	}
	aV = aU
eH:
	if 0 <= aV {
		goto eI
	}
eJ:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	qn = qm + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qn)
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aW = qo
	goto bx
dc:
	ay = gb
	goto dd
de:
	gf = 1
	goto df
dg:
	az = gc
	goto dh
di:
	gj = 2
	goto dj
dk:
	aA = gg
	goto dl
dm:
	gn = 3
	goto dn
do:
	aB = gk
	goto dp
dq:
	gs = 4
	goto dr
ds:
	aC = gp
	goto dt
du:
	gw = 5
	goto dv
dw:
	aD = gt
	goto dx
dy:
	gA = 6
	goto dz
dA:
	aE = gx
	goto dB
dC:
	gE = 7
	goto dD
dE:
	aF = gB
	goto dF
dG:
	gI = 8
	goto dH
dI:
	aG = gF
	goto dJ
dK:
	gM = 9
	goto dL
dM:
	aH = gJ
	goto dN
dO:
	gQ = 10
	goto dP
dQ:
	aI = gN
	goto dR
dS:
	gU = 11
	goto dT
dU:
	aJ = gR
	goto dV
dW:
	gY = 12
	goto dX
dY:
	aK = gV
	goto dZ
d0:
	g2 = 13
	goto d1
d2:
	aL = gZ
	goto d3
d4:
	g6 = 14
	goto d5
d6:
	aM = g3
	goto d7
d8:
	ha = 15
	goto d9
ea:
	aN = g7
	goto eb
ec:
	he = 16
	goto ed
ee:
	aO = hb
	goto ef
eg:
	hi = 17
	goto eh
ei:
	aP = hf
	goto ej
ek:
	hm = 18
	goto el
em:
	aQ = hj
	goto en
eo:
	hq = 19
	goto ep
eq:
	aR = hn
	goto er
es:
	hu = 20
	goto et
eu:
	aS = hr
	goto ev
ew:
	hy = 21
	goto ex
ey:
	aT = hv
	goto ez
eA:
	aU = 22
	goto eB
eC:
	hD = hz
	goto eD
eE:
	hE = 23
	goto eF
eG:
	aV = hE
	goto eH
eI:
	hF = 1
	hG = e + hF
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hG)
	*(*uint8)(unsafe.Add(a, uint32(aV+(l0+100)))) = uint8(hG)
	hH = ga - hF
	if hH != 0 {
		ga = hH
		goto db
	}
	goto eJ
bq:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	qw = *(*int32)(unsafe.Add(a, uint32(l0)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+128))
	m.StepsLeft = b - 1
	m.T0[qx].(func(*base.Module, int32, int32))(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	qy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qy)
	hJ = 24
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	f = base.I32_extend8_s(qz)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	qA = base.B2i32(base.I32_extend8_s(s) <= f)
	hK = 127
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	hM = base.I32_extend8_s(hL)
	if base.I32_extend8_s(s) <= f {
		goto eL
	}
	aX = s
eM:
	hN = base.B2i32(f < hM) & base.B2i32(hM < base.I32_extend8_s(aX))
	if hN != 0 {
		goto eN
	}
	hO = 0 - (qA | base.B2i32(s == hK))
eO:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	hQ = base.I32_extend8_s(hP)
	if hN != 0 {
		goto eP
	}
	aY = aX
eQ:
	hR = base.B2i32(f < hQ) & base.B2i32(hQ < base.I32_extend8_s(aY))
	if hR != 0 {
		goto eR
	}
	hS = hO
eS:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	hU = base.I32_extend8_s(hT)
	if hR != 0 {
		goto eT
	}
	aZ = aY
eU:
	hV = base.B2i32(f < hU) & base.B2i32(hU < base.I32_extend8_s(aZ))
	if hV != 0 {
		goto eV
	}
	hW = hS
eW:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	hY = base.I32_extend8_s(hX)
	if hV != 0 {
		goto eX
	}
	a0 = aZ
eY:
	hZ = base.B2i32(f < hY) & base.B2i32(hY < base.I32_extend8_s(a0))
	if hZ != 0 {
		goto eZ
	}
	h0 = hW
e0:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	h2 = base.I32_extend8_s(h1)
	if hZ != 0 {
		goto e1
	}
	a1 = a0
e2:
	h3 = base.B2i32(f < h2) & base.B2i32(h2 < base.I32_extend8_s(a1))
	if h3 != 0 {
		goto e3
	}
	h4 = h0
e4:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	h6 = base.I32_extend8_s(h5)
	if h3 != 0 {
		goto e5
	}
	a2 = a1
e6:
	h7 = base.B2i32(f < h6) & base.B2i32(h6 < base.I32_extend8_s(a2))
	if h7 != 0 {
		goto e7
	}
	h8 = h4
e8:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	ia = base.I32_extend8_s(h9)
	if h7 != 0 {
		goto e9
	}
	a3 = a2
fa:
	ib = base.B2i32(f < ia) & base.B2i32(ia < base.I32_extend8_s(a3))
	if ib != 0 {
		goto fb
	}
	ic = h8
fc:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	ie = base.I32_extend8_s(id)
	if ib != 0 {
		goto fd
	}
	a4 = a3
fe:
	ig = base.B2i32(f < ie) & base.B2i32(ie < base.I32_extend8_s(a4))
	if ig != 0 {
		goto ff
	}
	ih = ic
fg:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	ij = base.I32_extend8_s(ii)
	if ig != 0 {
		goto fh
	}
	a5 = a4
fi:
	ik = base.B2i32(f < ij) & base.B2i32(ij < base.I32_extend8_s(a5))
	if ik != 0 {
		goto fj
	}
	il = ih
fk:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	in = base.I32_extend8_s(im)
	if ik != 0 {
		goto fl
	}
	a6 = a5
fm:
	io = base.B2i32(f < in) & base.B2i32(in < base.I32_extend8_s(a6))
	if io != 0 {
		goto fn
	}
	ip = il
fo:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	ir = base.I32_extend8_s(iq)
	if io != 0 {
		goto fp
	}
	a7 = a6
fq:
	is = base.B2i32(f < ir) & base.B2i32(ir < base.I32_extend8_s(a7))
	if is != 0 {
		goto fr
	}
	it = ip
fs:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	iv = base.I32_extend8_s(iu)
	if is != 0 {
		goto ft
	}
	a8 = a7
fu:
	iw = base.B2i32(f < iv) & base.B2i32(iv < base.I32_extend8_s(a8))
	if iw != 0 {
		goto fv
	}
	ix = it
fw:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	iz = base.I32_extend8_s(iy)
	if iw != 0 {
		goto fx
	}
	a9 = a8
fy:
	iA = base.B2i32(f < iz) & base.B2i32(iz < base.I32_extend8_s(a9))
	if iA != 0 {
		goto fz
	}
	iB = ix
fA:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	iD = base.I32_extend8_s(iC)
	if iA != 0 {
		goto fB
	}
	ba = a9
fC:
	iE = base.B2i32(f < iD) & base.B2i32(iD < base.I32_extend8_s(ba))
	if iE != 0 {
		goto fD
	}
	iF = iB
fE:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	iH = base.I32_extend8_s(iG)
	if iE != 0 {
		goto fF
	}
	bb = ba
fG:
	iI = base.B2i32(f < iH) & base.B2i32(iH < base.I32_extend8_s(bb))
	if iI != 0 {
		goto fH
	}
	iJ = iF
fI:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	iL = base.I32_extend8_s(iK)
	if iI != 0 {
		goto fJ
	}
	bc = bb
fK:
	iM = base.B2i32(f < iL) & base.B2i32(iL < base.I32_extend8_s(bc))
	if iM != 0 {
		goto fL
	}
	iN = iJ
fM:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	iP = base.I32_extend8_s(iO)
	if iM != 0 {
		goto fN
	}
	bd = bc
fO:
	iQ = base.B2i32(f < iP) & base.B2i32(iP < base.I32_extend8_s(bd))
	if iQ != 0 {
		goto fP
	}
	iR = iN
fQ:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	iT = base.I32_extend8_s(iS)
	if iQ != 0 {
		goto fR
	}
	be = bd
fS:
	iU = base.B2i32(f < iT) & base.B2i32(iT < base.I32_extend8_s(be))
	if iU != 0 {
		goto fT
	}
	iV = iR
fU:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	iX = base.I32_extend8_s(iW)
	if iU != 0 {
		goto fV
	}
	bf = be
fW:
	iY = base.B2i32(f < iX) & base.B2i32(iX < base.I32_extend8_s(bf))
	if iY != 0 {
		goto fX
	}
	iZ = iV
fY:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	i1 = base.I32_extend8_s(i0)
	if iY != 0 {
		goto fZ
	}
	bg = bf
f0:
	i2 = base.B2i32(f < i1) & base.B2i32(i1 < base.I32_extend8_s(bg))
	if i2 != 0 {
		goto f1
	}
	i3 = iZ
f2:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	i5 = base.I32_extend8_s(i4)
	if i2 != 0 {
		goto f3
	}
	bh = bg
f4:
	i6 = base.B2i32(f < i5) & base.B2i32(i5 < base.I32_extend8_s(bh))
	if i6 != 0 {
		goto f5
	}
	i7 = i3
f6:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	i9 = base.I32_extend8_s(i8)
	if i6 != 0 {
		goto f7
	}
	bi = bh
f8:
	ja = base.B2i32(f < i9) & base.B2i32(i9 < base.I32_extend8_s(bi))
	if ja != 0 {
		goto f9
	}
	bj = i7
ga:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	jb = base.I32_extend8_s(qB)
	if ja != 0 {
		goto gb
	}
	jc = bi
gc:
	if jb < base.I32_extend8_s(jc) {
		goto gd
	}
	jd = bj
ge:
	if f < jb {
		goto gf
	}
	bk = bj
gg:
	if 0 <= bk {
		goto gh
	}
gi:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	qD = qC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qD)
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bl = qE
	goto bt
eL:
	aX = hK
	goto eM
eN:
	hO = 1
	goto eO
eP:
	aY = hL
	goto eQ
eR:
	hS = 2
	goto eS
eT:
	aZ = hP
	goto eU
eV:
	hW = 3
	goto eW
eX:
	a0 = hT
	goto eY
eZ:
	h0 = 4
	goto e0
e1:
	a1 = hX
	goto e2
e3:
	h4 = 5
	goto e4
e5:
	a2 = h1
	goto e6
e7:
	h8 = 6
	goto e8
e9:
	a3 = h5
	goto fa
fb:
	ic = 7
	goto fc
fd:
	a4 = h9
	goto fe
ff:
	ih = 8
	goto fg
fh:
	a5 = id
	goto fi
fj:
	il = 9
	goto fk
fl:
	a6 = ii
	goto fm
fn:
	ip = 10
	goto fo
fp:
	a7 = im
	goto fq
fr:
	it = 11
	goto fs
ft:
	a8 = iq
	goto fu
fv:
	ix = 12
	goto fw
fx:
	a9 = iu
	goto fy
fz:
	iB = 13
	goto fA
fB:
	ba = iy
	goto fC
fD:
	iF = 14
	goto fE
fF:
	bb = iC
	goto fG
fH:
	iJ = 15
	goto fI
fJ:
	bc = iG
	goto fK
fL:
	iN = 16
	goto fM
fN:
	bd = iK
	goto fO
fP:
	iR = 17
	goto fQ
fR:
	be = iO
	goto fS
fT:
	iV = 18
	goto fU
fV:
	bf = iS
	goto fW
fX:
	iZ = 19
	goto fY
fZ:
	bg = iW
	goto f0
f1:
	i3 = 20
	goto f2
f3:
	bh = i0
	goto f4
f5:
	i7 = 21
	goto f6
f7:
	bi = i4
	goto f8
f9:
	bj = 22
	goto ga
gb:
	jc = i8
	goto gc
gd:
	jd = 23
	goto ge
gf:
	bk = jd
	goto gg
gh:
	je = 1
	jf = f + je
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(jf)
	*(*uint8)(unsafe.Add(a, uint32(bk+(l0+100)))) = uint8(jf)
	jg = hJ - je
	if jg != 0 {
		hJ = jg
		goto eK
	}
	goto gi
bg:
	qH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qH)
	jh = 24
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	g = base.I32_extend8_s(qI)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	qJ = base.B2i32(base.I32_extend8_s(t) <= g)
	ji = 127
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	jk = base.I32_extend8_s(jj)
	if base.I32_extend8_s(t) <= g {
		goto gk
	}
	bm = t
gl:
	jl = base.B2i32(g < jk) & base.B2i32(jk < base.I32_extend8_s(bm))
	if jl != 0 {
		goto gm
	}
	jm = 0 - (qJ | base.B2i32(t == ji))
gn:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	jo = base.I32_extend8_s(jn)
	if jl != 0 {
		goto gp
	}
	bn = bm
gq:
	jp = base.B2i32(g < jo) & base.B2i32(jo < base.I32_extend8_s(bn))
	if jp != 0 {
		goto gr
	}
	jq = jm
gs:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	js = base.I32_extend8_s(jr)
	if jp != 0 {
		goto gt
	}
	bo = bn
gu:
	jt = base.B2i32(g < js) & base.B2i32(js < base.I32_extend8_s(bo))
	if jt != 0 {
		goto gv
	}
	ju = jq
gw:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	jw = base.I32_extend8_s(jv)
	if jt != 0 {
		goto gx
	}
	bp = bo
gy:
	jx = base.B2i32(g < jw) & base.B2i32(jw < base.I32_extend8_s(bp))
	if jx != 0 {
		goto gz
	}
	jy = ju
gA:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	jA = base.I32_extend8_s(jz)
	if jx != 0 {
		goto gB
	}
	bq = bp
gC:
	jB = base.B2i32(g < jA) & base.B2i32(jA < base.I32_extend8_s(bq))
	if jB != 0 {
		goto gD
	}
	jC = jy
gE:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	jE = base.I32_extend8_s(jD)
	if jB != 0 {
		goto gF
	}
	br = bq
gG:
	jF = base.B2i32(g < jE) & base.B2i32(jE < base.I32_extend8_s(br))
	if jF != 0 {
		goto gH
	}
	jG = jC
gI:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	jI = base.I32_extend8_s(jH)
	if jF != 0 {
		goto gJ
	}
	bs = br
gK:
	jJ = base.B2i32(g < jI) & base.B2i32(jI < base.I32_extend8_s(bs))
	if jJ != 0 {
		goto gL
	}
	jK = jG
gM:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	jM = base.I32_extend8_s(jL)
	if jJ != 0 {
		goto gN
	}
	bt = bs
gO:
	jN = base.B2i32(g < jM) & base.B2i32(jM < base.I32_extend8_s(bt))
	if jN != 0 {
		goto gP
	}
	jO = jK
gQ:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	jQ = base.I32_extend8_s(jP)
	if jN != 0 {
		goto gR
	}
	bu = bt
gS:
	jR = base.B2i32(g < jQ) & base.B2i32(jQ < base.I32_extend8_s(bu))
	if jR != 0 {
		goto gT
	}
	jS = jO
gU:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	jU = base.I32_extend8_s(jT)
	if jR != 0 {
		goto gV
	}
	bv = bu
gW:
	jV = base.B2i32(g < jU) & base.B2i32(jU < base.I32_extend8_s(bv))
	if jV != 0 {
		goto gX
	}
	jW = jS
gY:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	jY = base.I32_extend8_s(jX)
	if jV != 0 {
		goto gZ
	}
	bw = bv
g0:
	jZ = base.B2i32(g < jY) & base.B2i32(jY < base.I32_extend8_s(bw))
	if jZ != 0 {
		goto g1
	}
	j0 = jW
g2:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	j2 = base.I32_extend8_s(j1)
	if jZ != 0 {
		goto g3
	}
	bx = bw
g4:
	j3 = base.B2i32(g < j2) & base.B2i32(j2 < base.I32_extend8_s(bx))
	if j3 != 0 {
		goto g5
	}
	j4 = j0
g6:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	j6 = base.I32_extend8_s(j5)
	if j3 != 0 {
		goto g7
	}
	by = bx
g8:
	j7 = base.B2i32(g < j6) & base.B2i32(j6 < base.I32_extend8_s(by))
	if j7 != 0 {
		goto g9
	}
	j8 = j4
ha:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	ka = base.I32_extend8_s(j9)
	if j7 != 0 {
		goto hb
	}
	bz = by
hc:
	kb = base.B2i32(g < ka) & base.B2i32(ka < base.I32_extend8_s(bz))
	if kb != 0 {
		goto hd
	}
	kc = j8
he:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	ke = base.I32_extend8_s(kd)
	if kb != 0 {
		goto hf
	}
	bA = bz
hg:
	kf = base.B2i32(g < ke) & base.B2i32(ke < base.I32_extend8_s(bA))
	if kf != 0 {
		goto hh
	}
	kg = kc
hi:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	ki = base.I32_extend8_s(kh)
	if kf != 0 {
		goto hj
	}
	bB = bA
hk:
	kj = base.B2i32(g < ki) & base.B2i32(ki < base.I32_extend8_s(bB))
	if kj != 0 {
		goto hl
	}
	kk = kg
hm:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	km = base.I32_extend8_s(kl)
	if kj != 0 {
		goto hn
	}
	bC = bB
ho:
	kn = base.B2i32(g < km) & base.B2i32(km < base.I32_extend8_s(bC))
	if kn != 0 {
		goto hp
	}
	ko = kk
hq:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	kq = base.I32_extend8_s(kp)
	if kn != 0 {
		goto hr
	}
	bD = bC
hs:
	kr = base.B2i32(g < kq) & base.B2i32(kq < base.I32_extend8_s(bD))
	if kr != 0 {
		goto ht
	}
	ks = ko
hu:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	ku = base.I32_extend8_s(kt)
	if kr != 0 {
		goto hv
	}
	bE = bD
hw:
	kv = base.B2i32(g < ku) & base.B2i32(ku < base.I32_extend8_s(bE))
	if kv != 0 {
		goto hx
	}
	kw = ks
hy:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	ky = base.I32_extend8_s(kx)
	if kv != 0 {
		goto hz
	}
	bF = bE
hA:
	kz = base.B2i32(g < ky) & base.B2i32(ky < base.I32_extend8_s(bF))
	if kz != 0 {
		goto hB
	}
	kA = kw
hC:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	kC = base.I32_extend8_s(kB)
	if kz != 0 {
		goto hD
	}
	bG = bF
hE:
	kD = base.B2i32(g < kC) & base.B2i32(kC < base.I32_extend8_s(bG))
	if kD != 0 {
		goto hF
	}
	kE = kA
hG:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	kG = base.I32_extend8_s(kF)
	if kD != 0 {
		goto hH
	}
	bH = bG
hI:
	kH = base.B2i32(g < kG) & base.B2i32(kG < base.I32_extend8_s(bH))
	if kH != 0 {
		goto hJ
	}
	bI = kE
hK:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	kI = base.I32_extend8_s(qK)
	if kH != 0 {
		goto hL
	}
	kJ = bH
hM:
	if kI < base.I32_extend8_s(kJ) {
		goto hN
	}
	kK = bI
hO:
	if g < kI {
		goto hP
	}
	bJ = bI
hQ:
	if 0 <= bJ {
		goto hR
	}
hS:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	qM = qL + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(qM)
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bK = qO & -12
	bL = qN
	goto bh
gk:
	bm = ji
	goto gl
gm:
	jm = 1
	goto gn
gp:
	bn = jj
	goto gq
gr:
	jq = 2
	goto gs
gt:
	bo = jn
	goto gu
gv:
	ju = 3
	goto gw
gx:
	bp = jr
	goto gy
gz:
	jy = 4
	goto gA
gB:
	bq = jv
	goto gC
gD:
	jC = 5
	goto gE
gF:
	br = jz
	goto gG
gH:
	jG = 6
	goto gI
gJ:
	bs = jD
	goto gK
gL:
	jK = 7
	goto gM
gN:
	bt = jH
	goto gO
gP:
	jO = 8
	goto gQ
gR:
	bu = jL
	goto gS
gT:
	jS = 9
	goto gU
gV:
	bv = jP
	goto gW
gX:
	jW = 10
	goto gY
gZ:
	bw = jT
	goto g0
g1:
	j0 = 11
	goto g2
g3:
	bx = jX
	goto g4
g5:
	j4 = 12
	goto g6
g7:
	by = j1
	goto g8
g9:
	j8 = 13
	goto ha
hb:
	bz = j5
	goto hc
hd:
	kc = 14
	goto he
hf:
	bA = j9
	goto hg
hh:
	kg = 15
	goto hi
hj:
	bB = kd
	goto hk
hl:
	kk = 16
	goto hm
hn:
	bC = kh
	goto ho
hp:
	ko = 17
	goto hq
hr:
	bD = kl
	goto hs
ht:
	ks = 18
	goto hu
hv:
	bE = kp
	goto hw
hx:
	kw = 19
	goto hy
hz:
	bF = kt
	goto hA
hB:
	kA = 20
	goto hC
hD:
	bG = kx
	goto hE
hF:
	kE = 21
	goto hG
hH:
	bH = kB
	goto hI
hJ:
	bI = 22
	goto hK
hL:
	kJ = kF
	goto hM
hN:
	kK = 23
	goto hO
hP:
	bJ = kK
	goto hQ
hR:
	kL = 1
	kM = g + kL
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(kM)
	*(*uint8)(unsafe.Add(a, uint32(bJ+(l0+100)))) = uint8(kM)
	kN = jh - kL
	if kN != 0 {
		jh = kN
		goto gj
	}
	goto hS
bi:
	kQ = -10
	goto bj
bk:
	qV = *(*int32)(unsafe.Add(a, uint32(l0)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+128))
	m.StepsLeft = b - 1
	m.T0[qW].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	kU = 0
	qX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kU < qX {
		l = kT
		n = kU
		goto a
	}
	bO = kT | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bO)
	kV = 0
	qY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kV < qY {
		l = bO
		n = kV
		goto a
	}
	kW = bO
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+128))
	m.StepsLeft = b - 1
	m.T0[q1].(func(*base.Module, int32, int32))(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	q2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q2)
	kY = 24
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	h = base.I32_extend8_s(q3)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	q4 = base.B2i32(base.I32_extend8_s(u) <= h)
	kZ = 127
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	k1 = base.I32_extend8_s(k0)
	if base.I32_extend8_s(u) <= h {
		goto hU
	}
	bP = u
hV:
	k2 = base.B2i32(h < k1) & base.B2i32(k1 < base.I32_extend8_s(bP))
	if k2 != 0 {
		goto hW
	}
	k3 = 0 - (q4 | base.B2i32(u == kZ))
hX:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	k5 = base.I32_extend8_s(k4)
	if k2 != 0 {
		goto hY
	}
	bQ = bP
hZ:
	k6 = base.B2i32(h < k5) & base.B2i32(k5 < base.I32_extend8_s(bQ))
	if k6 != 0 {
		goto h0
	}
	k7 = k3
h1:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	k9 = base.I32_extend8_s(k8)
	if k6 != 0 {
		goto h2
	}
	bR = bQ
h3:
	la = base.B2i32(h < k9) & base.B2i32(k9 < base.I32_extend8_s(bR))
	if la != 0 {
		goto h4
	}
	lb = k7
h5:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	ld = base.I32_extend8_s(lc)
	if la != 0 {
		goto h6
	}
	bS = bR
h7:
	le = base.B2i32(h < ld) & base.B2i32(ld < base.I32_extend8_s(bS))
	if le != 0 {
		goto h8
	}
	lf = lb
h9:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	lh = base.I32_extend8_s(lg)
	if le != 0 {
		goto ia
	}
	bT = bS
ib:
	li = base.B2i32(h < lh) & base.B2i32(lh < base.I32_extend8_s(bT))
	if li != 0 {
		goto ic
	}
	lj = lf
id:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	ll = base.I32_extend8_s(lk)
	if li != 0 {
		goto ie
	}
	bU = bT
ig:
	lm = base.B2i32(h < ll) & base.B2i32(ll < base.I32_extend8_s(bU))
	if lm != 0 {
		goto ih
	}
	ln = lj
ii:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	lp = base.I32_extend8_s(lo)
	if lm != 0 {
		goto ij
	}
	bV = bU
ik:
	lq = base.B2i32(h < lp) & base.B2i32(lp < base.I32_extend8_s(bV))
	if lq != 0 {
		goto il
	}
	lr = ln
im:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	lt = base.I32_extend8_s(ls)
	if lq != 0 {
		goto in
	}
	bW = bV
io:
	lu = base.B2i32(h < lt) & base.B2i32(lt < base.I32_extend8_s(bW))
	if lu != 0 {
		goto ip
	}
	lv = lr
iq:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	lx = base.I32_extend8_s(lw)
	if lu != 0 {
		goto ir
	}
	bX = bW
is:
	ly = base.B2i32(h < lx) & base.B2i32(lx < base.I32_extend8_s(bX))
	if ly != 0 {
		goto it
	}
	lz = lv
iu:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	lB = base.I32_extend8_s(lA)
	if ly != 0 {
		goto iv
	}
	bY = bX
iw:
	lC = base.B2i32(h < lB) & base.B2i32(lB < base.I32_extend8_s(bY))
	if lC != 0 {
		goto ix
	}
	lD = lz
iy:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	lF = base.I32_extend8_s(lE)
	if lC != 0 {
		goto iz
	}
	bZ = bY
iA:
	lG = base.B2i32(h < lF) & base.B2i32(lF < base.I32_extend8_s(bZ))
	if lG != 0 {
		goto iB
	}
	lH = lD
iC:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	lJ = base.I32_extend8_s(lI)
	if lG != 0 {
		goto iD
	}
	b0 = bZ
iE:
	lK = base.B2i32(h < lJ) & base.B2i32(lJ < base.I32_extend8_s(b0))
	if lK != 0 {
		goto iF
	}
	lL = lH
iG:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	lN = base.I32_extend8_s(lM)
	if lK != 0 {
		goto iH
	}
	b1 = b0
iI:
	lO = base.B2i32(h < lN) & base.B2i32(lN < base.I32_extend8_s(b1))
	if lO != 0 {
		goto iJ
	}
	lP = lL
iK:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	lR = base.I32_extend8_s(lQ)
	if lO != 0 {
		goto iL
	}
	b2 = b1
iM:
	lS = base.B2i32(h < lR) & base.B2i32(lR < base.I32_extend8_s(b2))
	if lS != 0 {
		goto iN
	}
	lT = lP
iO:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	lV = base.I32_extend8_s(lU)
	if lS != 0 {
		goto iP
	}
	b3 = b2
iQ:
	lW = base.B2i32(h < lV) & base.B2i32(lV < base.I32_extend8_s(b3))
	if lW != 0 {
		goto iR
	}
	lX = lT
iS:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	lZ = base.I32_extend8_s(lY)
	if lW != 0 {
		goto iT
	}
	b4 = b3
iU:
	l4 = base.B2i32(h < lZ) & base.B2i32(lZ < base.I32_extend8_s(b4))
	if l4 != 0 {
		goto iV
	}
	l5 = lX
iW:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	l7 = base.I32_extend8_s(l6)
	if l4 != 0 {
		goto iX
	}
	b5 = b4
iY:
	l8 = base.B2i32(h < l7) & base.B2i32(l7 < base.I32_extend8_s(b5))
	if l8 != 0 {
		goto iZ
	}
	l9 = l5
i0:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	mb = base.I32_extend8_s(ma)
	if l8 != 0 {
		goto i1
	}
	b6 = b5
i2:
	mc = base.B2i32(h < mb) & base.B2i32(mb < base.I32_extend8_s(b6))
	if mc != 0 {
		goto i3
	}
	md = l9
i4:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	mf = base.I32_extend8_s(me)
	if mc != 0 {
		goto i5
	}
	b7 = b6
i6:
	mg = base.B2i32(h < mf) & base.B2i32(mf < base.I32_extend8_s(b7))
	if mg != 0 {
		goto i7
	}
	mh = md
i8:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	mj = base.I32_extend8_s(mi)
	if mg != 0 {
		goto i9
	}
	b8 = b7
ja:
	mk = base.B2i32(h < mj) & base.B2i32(mj < base.I32_extend8_s(b8))
	if mk != 0 {
		goto jb
	}
	ml = mh
jc:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	mn = base.I32_extend8_s(mm)
	if mk != 0 {
		goto jd
	}
	b9 = b8
je:
	mo = base.B2i32(h < mn) & base.B2i32(mn < base.I32_extend8_s(b9))
	if mo != 0 {
		goto jf
	}
	mp = ml
jg:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	mr = base.I32_extend8_s(mq)
	if mo != 0 {
		goto jh
	}
	ca = b9
ji:
	ms = base.B2i32(h < mr) & base.B2i32(mr < base.I32_extend8_s(ca))
	if ms != 0 {
		goto jj
	}
	cb = mp
jk:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	mt = base.I32_extend8_s(q5)
	if ms != 0 {
		goto jl
	}
	mu = ca
jm:
	if mt < base.I32_extend8_s(mu) {
		goto jn
	}
	mv = cb
jo:
	if h < mt {
		goto jp
	}
	cc = cb
jq:
	if 0 <= cc {
		goto jr
	}
js:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	q7 = q6 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q7)
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	cd = q8
	goto bp
hU:
	bP = kZ
	goto hV
hW:
	k3 = 1
	goto hX
hY:
	bQ = k0
	goto hZ
h0:
	k7 = 2
	goto h1
h2:
	bR = k4
	goto h3
h4:
	lb = 3
	goto h5
h6:
	bS = k8
	goto h7
h8:
	lf = 4
	goto h9
ia:
	bT = lc
	goto ib
ic:
	lj = 5
	goto id
ie:
	bU = lg
	goto ig
ih:
	ln = 6
	goto ii
ij:
	bV = lk
	goto ik
il:
	lr = 7
	goto im
in:
	bW = lo
	goto io
ip:
	lv = 8
	goto iq
ir:
	bX = ls
	goto is
it:
	lz = 9
	goto iu
iv:
	bY = lw
	goto iw
ix:
	lD = 10
	goto iy
iz:
	bZ = lA
	goto iA
iB:
	lH = 11
	goto iC
iD:
	b0 = lE
	goto iE
iF:
	lL = 12
	goto iG
iH:
	b1 = lI
	goto iI
iJ:
	lP = 13
	goto iK
iL:
	b2 = lM
	goto iM
iN:
	lT = 14
	goto iO
iP:
	b3 = lQ
	goto iQ
iR:
	lX = 15
	goto iS
iT:
	b4 = lU
	goto iU
iV:
	l5 = 16
	goto iW
iX:
	b5 = lY
	goto iY
iZ:
	l9 = 17
	goto i0
i1:
	b6 = l6
	goto i2
i3:
	md = 18
	goto i4
i5:
	b7 = ma
	goto i6
i7:
	mh = 19
	goto i8
i9:
	b8 = me
	goto ja
jb:
	ml = 20
	goto jc
jd:
	b9 = mi
	goto je
jf:
	mp = 21
	goto jg
jh:
	ca = mm
	goto ji
jj:
	cb = 22
	goto jk
jl:
	mu = mq
	goto jm
jn:
	mv = 23
	goto jo
jp:
	cc = mv
	goto jq
jr:
	mw = 1
	mx = h + mw
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(mx)
	*(*uint8)(unsafe.Add(a, uint32(cc+(l0+100)))) = uint8(mx)
	my = kY - mw
	if my != 0 {
		kY = my
		goto hT
	}
	goto js
bc:
	mA = 7
	mB = base.I32_rem_u_s(mz+6, mA)
	if mB != 0 {
		goto jt
	}
	mC = mA
ju:
	mD = mC
	goto bd
jt:
	mC = mB
	goto ju
be:
	rc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(rc)
	mE = 24
jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	i = base.I32_extend8_s(rd)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	re = base.B2i32(base.I32_extend8_s(v) <= i)
	mF = 127
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	mH = base.I32_extend8_s(mG)
	if base.I32_extend8_s(v) <= i {
		goto jw
	}
	ce = v
jx:
	mI = base.B2i32(i < mH) & base.B2i32(mH < base.I32_extend8_s(ce))
	if mI != 0 {
		goto jy
	}
	mJ = 0 - (re | base.B2i32(v == mF))
jz:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	mL = base.I32_extend8_s(mK)
	if mI != 0 {
		goto jA
	}
	cf = ce
jB:
	mM = base.B2i32(i < mL) & base.B2i32(mL < base.I32_extend8_s(cf))
	if mM != 0 {
		goto jC
	}
	mN = mJ
jD:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	mP = base.I32_extend8_s(mO)
	if mM != 0 {
		goto jE
	}
	cg = cf
jF:
	mQ = base.B2i32(i < mP) & base.B2i32(mP < base.I32_extend8_s(cg))
	if mQ != 0 {
		goto jG
	}
	mR = mN
jH:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	mT = base.I32_extend8_s(mS)
	if mQ != 0 {
		goto jI
	}
	ch = cg
jJ:
	mU = base.B2i32(i < mT) & base.B2i32(mT < base.I32_extend8_s(ch))
	if mU != 0 {
		goto jK
	}
	mV = mR
jL:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	mX = base.I32_extend8_s(mW)
	if mU != 0 {
		goto jM
	}
	ci = ch
jN:
	mY = base.B2i32(i < mX) & base.B2i32(mX < base.I32_extend8_s(ci))
	if mY != 0 {
		goto jO
	}
	mZ = mV
jP:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	m1 = base.I32_extend8_s(m0)
	if mY != 0 {
		goto jQ
	}
	cj = ci
jR:
	m2 = base.B2i32(i < m1) & base.B2i32(m1 < base.I32_extend8_s(cj))
	if m2 != 0 {
		goto jS
	}
	m3 = mZ
jT:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	m5 = base.I32_extend8_s(m4)
	if m2 != 0 {
		goto jU
	}
	ck = cj
jV:
	m6 = base.B2i32(i < m5) & base.B2i32(m5 < base.I32_extend8_s(ck))
	if m6 != 0 {
		goto jW
	}
	m7 = m3
jX:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	m9 = base.I32_extend8_s(m8)
	if m6 != 0 {
		goto jY
	}
	cl = ck
jZ:
	na = base.B2i32(i < m9) & base.B2i32(m9 < base.I32_extend8_s(cl))
	if na != 0 {
		goto j0
	}
	nb = m7
j1:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	nd = base.I32_extend8_s(nc)
	if na != 0 {
		goto j2
	}
	cm = cl
j3:
	ne = base.B2i32(i < nd) & base.B2i32(nd < base.I32_extend8_s(cm))
	if ne != 0 {
		goto j4
	}
	nf = nb
j5:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	nh = base.I32_extend8_s(ng)
	if ne != 0 {
		goto j6
	}
	cn = cm
j7:
	ni = base.B2i32(i < nh) & base.B2i32(nh < base.I32_extend8_s(cn))
	if ni != 0 {
		goto j8
	}
	nj = nf
j9:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	nl = base.I32_extend8_s(nk)
	if ni != 0 {
		goto ka
	}
	co = cn
kb:
	nm = base.B2i32(i < nl) & base.B2i32(nl < base.I32_extend8_s(co))
	if nm != 0 {
		goto kc
	}
	nn = nj
kd:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	np = base.I32_extend8_s(no)
	if nm != 0 {
		goto ke
	}
	cp = co
kf:
	nq = base.B2i32(i < np) & base.B2i32(np < base.I32_extend8_s(cp))
	if nq != 0 {
		goto kg
	}
	nr = nn
kh:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	nt = base.I32_extend8_s(ns)
	if nq != 0 {
		goto ki
	}
	cq = cp
kj:
	nu = base.B2i32(i < nt) & base.B2i32(nt < base.I32_extend8_s(cq))
	if nu != 0 {
		goto kk
	}
	nv = nr
kl:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	nx = base.I32_extend8_s(nw)
	if nu != 0 {
		goto km
	}
	cr = cq
kn:
	ny = base.B2i32(i < nx) & base.B2i32(nx < base.I32_extend8_s(cr))
	if ny != 0 {
		goto ko
	}
	nz = nv
kp:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	nB = base.I32_extend8_s(nA)
	if ny != 0 {
		goto kq
	}
	cs = cr
kr:
	nC = base.B2i32(i < nB) & base.B2i32(nB < base.I32_extend8_s(cs))
	if nC != 0 {
		goto ks
	}
	nD = nz
kt:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	nF = base.I32_extend8_s(nE)
	if nC != 0 {
		goto ku
	}
	ct = cs
kv:
	nG = base.B2i32(i < nF) & base.B2i32(nF < base.I32_extend8_s(ct))
	if nG != 0 {
		goto kw
	}
	nH = nD
kx:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	nJ = base.I32_extend8_s(nI)
	if nG != 0 {
		goto ky
	}
	cu = ct
kz:
	nK = base.B2i32(i < nJ) & base.B2i32(nJ < base.I32_extend8_s(cu))
	if nK != 0 {
		goto kA
	}
	nL = nH
kB:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	nN = base.I32_extend8_s(nM)
	if nK != 0 {
		goto kC
	}
	cv = cu
kD:
	nO = base.B2i32(i < nN) & base.B2i32(nN < base.I32_extend8_s(cv))
	if nO != 0 {
		goto kE
	}
	nP = nL
kF:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	nR = base.I32_extend8_s(nQ)
	if nO != 0 {
		goto kG
	}
	cw = cv
kH:
	nS = base.B2i32(i < nR) & base.B2i32(nR < base.I32_extend8_s(cw))
	if nS != 0 {
		goto kI
	}
	nT = nP
kJ:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	nV = base.I32_extend8_s(nU)
	if nS != 0 {
		goto kK
	}
	cx = cw
kL:
	nW = base.B2i32(i < nV) & base.B2i32(nV < base.I32_extend8_s(cx))
	if nW != 0 {
		goto kM
	}
	nX = nT
kN:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	nZ = base.I32_extend8_s(nY)
	if nW != 0 {
		goto kO
	}
	cy = cx
kP:
	n0 = base.B2i32(i < nZ) & base.B2i32(nZ < base.I32_extend8_s(cy))
	if n0 != 0 {
		goto kQ
	}
	n1 = nX
kR:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	n3 = base.I32_extend8_s(n2)
	if n0 != 0 {
		goto kS
	}
	cz = cy
kT:
	n4 = base.B2i32(i < n3) & base.B2i32(n3 < base.I32_extend8_s(cz))
	if n4 != 0 {
		goto kU
	}
	cA = n1
kV:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	n5 = base.I32_extend8_s(rf)
	if n4 != 0 {
		goto kW
	}
	n6 = cz
kX:
	if n5 < base.I32_extend8_s(n6) {
		goto kY
	}
	n7 = cA
kZ:
	if i < n5 {
		goto k0
	}
	cB = cA
k1:
	if 0 <= cB {
		goto k2
	}
k3:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	rh = rg + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(rh)
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ob = rj & -12
	cC = ri
	goto bf
jw:
	ce = mF
	goto jx
jy:
	mJ = 1
	goto jz
jA:
	cf = mG
	goto jB
jC:
	mN = 2
	goto jD
jE:
	cg = mK
	goto jF
jG:
	mR = 3
	goto jH
jI:
	ch = mO
	goto jJ
jK:
	mV = 4
	goto jL
jM:
	ci = mS
	goto jN
jO:
	mZ = 5
	goto jP
jQ:
	cj = mW
	goto jR
jS:
	m3 = 6
	goto jT
jU:
	ck = m0
	goto jV
jW:
	m7 = 7
	goto jX
jY:
	cl = m4
	goto jZ
j0:
	nb = 8
	goto j1
j2:
	cm = m8
	goto j3
j4:
	nf = 9
	goto j5
j6:
	cn = nc
	goto j7
j8:
	nj = 10
	goto j9
ka:
	co = ng
	goto kb
kc:
	nn = 11
	goto kd
ke:
	cp = nk
	goto kf
kg:
	nr = 12
	goto kh
ki:
	cq = no
	goto kj
kk:
	nv = 13
	goto kl
km:
	cr = ns
	goto kn
ko:
	nz = 14
	goto kp
kq:
	cs = nw
	goto kr
ks:
	nD = 15
	goto kt
ku:
	ct = nA
	goto kv
kw:
	nH = 16
	goto kx
ky:
	cu = nE
	goto kz
kA:
	nL = 17
	goto kB
kC:
	cv = nI
	goto kD
kE:
	nP = 18
	goto kF
kG:
	cw = nM
	goto kH
kI:
	nT = 19
	goto kJ
kK:
	cx = nQ
	goto kL
kM:
	nX = 20
	goto kN
kO:
	cy = nU
	goto kP
kQ:
	n1 = 21
	goto kR
kS:
	cz = nY
	goto kT
kU:
	cA = 22
	goto kV
kW:
	n6 = n2
	goto kX
kY:
	n7 = 23
	goto kZ
k0:
	cB = n7
	goto k1
k2:
	n8 = 1
	n9 = i + n8
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(n9)
	*(*uint8)(unsafe.Add(a, uint32(cB+(l0+100)))) = uint8(n9)
	oa = mE - n8
	if oa != 0 {
		mE = oa
		goto jv
	}
	goto k3
p:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(l0)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+128))
	m.StepsLeft = b - 1
	m.T0[rq].(func(*base.Module, int32, int32))(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	rr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(rr)
	od = 24
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	j = base.I32_extend8_s(rs)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	rt = base.B2i32(base.I32_extend8_s(x) <= j)
	oe = 127
	of = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	og = base.I32_extend8_s(of)
	if base.I32_extend8_s(x) <= j {
		goto k5
	}
	cD = x
k6:
	oh = base.B2i32(j < og) & base.B2i32(og < base.I32_extend8_s(cD))
	if oh != 0 {
		goto k7
	}
	oi = 0 - (rt | base.B2i32(x == oe))
k8:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	ok = base.I32_extend8_s(oj)
	if oh != 0 {
		goto k9
	}
	cE = cD
la:
	ol = base.B2i32(j < ok) & base.B2i32(ok < base.I32_extend8_s(cE))
	if ol != 0 {
		goto lb
	}
	om = oi
lc:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	oo = base.I32_extend8_s(on)
	if ol != 0 {
		goto ld
	}
	cF = cE
le:
	op = base.B2i32(j < oo) & base.B2i32(oo < base.I32_extend8_s(cF))
	if op != 0 {
		goto lf
	}
	oq = om
lg:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	os = base.I32_extend8_s(or)
	if op != 0 {
		goto lh
	}
	cG = cF
li:
	ot = base.B2i32(j < os) & base.B2i32(os < base.I32_extend8_s(cG))
	if ot != 0 {
		goto lj
	}
	ou = oq
lk:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	ow = base.I32_extend8_s(ov)
	if ot != 0 {
		goto ll
	}
	cH = cG
lm:
	ox = base.B2i32(j < ow) & base.B2i32(ow < base.I32_extend8_s(cH))
	if ox != 0 {
		goto ln
	}
	oy = ou
lo:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	oA = base.I32_extend8_s(oz)
	if ox != 0 {
		goto lp
	}
	cI = cH
lq:
	oB = base.B2i32(j < oA) & base.B2i32(oA < base.I32_extend8_s(cI))
	if oB != 0 {
		goto lr
	}
	oC = oy
ls:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	oE = base.I32_extend8_s(oD)
	if oB != 0 {
		goto lt
	}
	cJ = cI
lu:
	oF = base.B2i32(j < oE) & base.B2i32(oE < base.I32_extend8_s(cJ))
	if oF != 0 {
		goto lv
	}
	oG = oC
lw:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	oI = base.I32_extend8_s(oH)
	if oF != 0 {
		goto lx
	}
	cK = cJ
ly:
	oJ = base.B2i32(j < oI) & base.B2i32(oI < base.I32_extend8_s(cK))
	if oJ != 0 {
		goto lz
	}
	oK = oG
lA:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	oM = base.I32_extend8_s(oL)
	if oJ != 0 {
		goto lB
	}
	cL = cK
lC:
	oN = base.B2i32(j < oM) & base.B2i32(oM < base.I32_extend8_s(cL))
	if oN != 0 {
		goto lD
	}
	oO = oK
lE:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	oQ = base.I32_extend8_s(oP)
	if oN != 0 {
		goto lF
	}
	cM = cL
lG:
	oR = base.B2i32(j < oQ) & base.B2i32(oQ < base.I32_extend8_s(cM))
	if oR != 0 {
		goto lH
	}
	oS = oO
lI:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	oU = base.I32_extend8_s(oT)
	if oR != 0 {
		goto lJ
	}
	cN = cM
lK:
	oV = base.B2i32(j < oU) & base.B2i32(oU < base.I32_extend8_s(cN))
	if oV != 0 {
		goto lL
	}
	oW = oS
lM:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	oY = base.I32_extend8_s(oX)
	if oV != 0 {
		goto lN
	}
	cO = cN
lO:
	oZ = base.B2i32(j < oY) & base.B2i32(oY < base.I32_extend8_s(cO))
	if oZ != 0 {
		goto lP
	}
	o0 = oW
lQ:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	o2 = base.I32_extend8_s(o1)
	if oZ != 0 {
		goto lR
	}
	cP = cO
lS:
	o3 = base.B2i32(j < o2) & base.B2i32(o2 < base.I32_extend8_s(cP))
	if o3 != 0 {
		goto lT
	}
	o4 = o0
lU:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	o6 = base.I32_extend8_s(o5)
	if o3 != 0 {
		goto lV
	}
	cQ = cP
lW:
	o7 = base.B2i32(j < o6) & base.B2i32(o6 < base.I32_extend8_s(cQ))
	if o7 != 0 {
		goto lX
	}
	o8 = o4
lY:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	pa = base.I32_extend8_s(o9)
	if o7 != 0 {
		goto lZ
	}
	cR = cQ
l0:
	pb = base.B2i32(j < pa) & base.B2i32(pa < base.I32_extend8_s(cR))
	if pb != 0 {
		goto l1
	}
	pc = o8
l2:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	pe = base.I32_extend8_s(pd)
	if pb != 0 {
		goto l3
	}
	cS = cR
l4:
	pf = base.B2i32(j < pe) & base.B2i32(pe < base.I32_extend8_s(cS))
	if pf != 0 {
		goto l5
	}
	pg = pc
l6:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	pi = base.I32_extend8_s(ph)
	if pf != 0 {
		goto l7
	}
	cT = cS
l8:
	pj = base.B2i32(j < pi) & base.B2i32(pi < base.I32_extend8_s(cT))
	if pj != 0 {
		goto l9
	}
	pk = pg
ma:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	pm = base.I32_extend8_s(pl)
	if pj != 0 {
		goto mb
	}
	cU = cT
mc:
	pn = base.B2i32(j < pm) & base.B2i32(pm < base.I32_extend8_s(cU))
	if pn != 0 {
		goto md
	}
	po = pk
me:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	pq = base.I32_extend8_s(pp)
	if pn != 0 {
		goto mf
	}
	cV = cU
mg:
	pr = base.B2i32(j < pq) & base.B2i32(pq < base.I32_extend8_s(cV))
	if pr != 0 {
		goto mh
	}
	ps = po
mi:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	pu = base.I32_extend8_s(pt)
	if pr != 0 {
		goto mj
	}
	cW = cV
mk:
	pv = base.B2i32(j < pu) & base.B2i32(pu < base.I32_extend8_s(cW))
	if pv != 0 {
		goto ml
	}
	pw = ps
mm:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	py = base.I32_extend8_s(px)
	if pv != 0 {
		goto mn
	}
	cX = cW
mo:
	pz = base.B2i32(j < py) & base.B2i32(py < base.I32_extend8_s(cX))
	if pz != 0 {
		goto mp
	}
	pA = pw
mq:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	pC = base.I32_extend8_s(pB)
	if pz != 0 {
		goto mr
	}
	cY = cX
ms:
	pD = base.B2i32(j < pC) & base.B2i32(pC < base.I32_extend8_s(cY))
	if pD != 0 {
		goto mt
	}
	cZ = pA
mu:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	pE = base.I32_extend8_s(ru)
	if pD != 0 {
		goto mv
	}
	pF = cY
mw:
	if pE < base.I32_extend8_s(pF) {
		goto mx
	}
	pG = cZ
my:
	if j < pE {
		goto mz
	}
	c0 = cZ
mA:
	if 0 <= c0 {
		goto mB
	}
e:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	rw = rv + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(rw)
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c1 = rx
	goto s
k5:
	cD = oe
	goto k6
k7:
	oi = 1
	goto k8
k9:
	cE = of
	goto la
lb:
	om = 2
	goto lc
ld:
	cF = oj
	goto le
lf:
	oq = 3
	goto lg
lh:
	cG = on
	goto li
lj:
	ou = 4
	goto lk
ll:
	cH = or
	goto lm
ln:
	oy = 5
	goto lo
lp:
	cI = ov
	goto lq
lr:
	oC = 6
	goto ls
lt:
	cJ = oz
	goto lu
lv:
	oG = 7
	goto lw
lx:
	cK = oD
	goto ly
lz:
	oK = 8
	goto lA
lB:
	cL = oH
	goto lC
lD:
	oO = 9
	goto lE
lF:
	cM = oL
	goto lG
lH:
	oS = 10
	goto lI
lJ:
	cN = oP
	goto lK
lL:
	oW = 11
	goto lM
lN:
	cO = oT
	goto lO
lP:
	o0 = 12
	goto lQ
lR:
	cP = oX
	goto lS
lT:
	o4 = 13
	goto lU
lV:
	cQ = o1
	goto lW
lX:
	o8 = 14
	goto lY
lZ:
	cR = o5
	goto l0
l1:
	pc = 15
	goto l2
l3:
	cS = o9
	goto l4
l5:
	pg = 16
	goto l6
l7:
	cT = pd
	goto l8
l9:
	pk = 17
	goto ma
mb:
	cU = ph
	goto mc
md:
	po = 18
	goto me
mf:
	cV = pl
	goto mg
mh:
	ps = 19
	goto mi
mj:
	cW = pp
	goto mk
ml:
	pw = 20
	goto mm
mn:
	cX = pt
	goto mo
mp:
	pA = 21
	goto mq
mr:
	cY = px
	goto ms
mt:
	cZ = 22
	goto mu
mv:
	pF = pB
	goto mw
mx:
	pG = 23
	goto my
mz:
	c0 = pG
	goto mA
mB:
	pH = 1
	pI = j + pH
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(pI)
	*(*uint8)(unsafe.Add(a, uint32(c0+(l0+100)))) = uint8(pI)
	pJ = od - pH
	if pJ != 0 {
		od = pJ
		goto k4
	}
	goto e
	goto e
}
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ak, B, C, l, D, al, E, am, an, n, F, G, ao, ap, aq int32
	var H, c, I, ar, o, h, d, J, g, as, at, K, L, au, av, aw int32
	var p, i, q, ax, ay, N, az, aA, aB, aC, aD, O, aE, aF, aG, P int32
	var aH, e, aI, Q, aJ, r, j, R, aK, aL, f, aM, s, S, aN, t int32
	var T, u, U, V, aO, v, aP, aQ, aR, aS, aT, W, aU, aV, w, X int32
	var aW, x, Y, y, Z, aa, aX, ab, aY, aZ, ac, a0, a1, a2, a3, a4 int32
	var a5, ad, ae, af, z, ag, a6, ah, a7, a8, A, ai int32
	var aj int64
	k = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak == k {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B <= 0 {
		goto d
	}
	C = B
	l = k
	D = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(al+l)))
	if E != 0 {
		goto j
	}
	n = C
k:
	F = D + 1
	if F < n {
		C = n
		l = l + 4
		D = F
		goto i
	}
d:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao <= G {
		goto l
	}
m:
	m.StepsLeft = b
	return
j:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = an
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 4771
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aq {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if H != 0 {
		j = H
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = aJ
o:
	if r == 0 {
		goto b
	}
	j = r
e:
	R = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	m.StepsLeft = b - 1
	f = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, l0, R, l2)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R < aM {
		goto c
	}
	if f != 0 {
		goto p
	}
	w = -1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(X)+28))
	x = w*12 + 8
	Y = w
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = Y + 1
	if aW <= y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = x + 12
	aX = *(*int32)(unsafe.Add(a, uint32(Z+x+4)))
	if aX < 0 {
		x = aa
		Y = y
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa+Z)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	m.StepsLeft = b - 1
	ac = m.T0[aZ].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	m.StepsLeft = b - 1
	Fn8933(m, l1, ac, l2)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1 <= 0 {
		w = y
		goto q
	}
c:
	if f == 0 {
		goto b
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a4 <= 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a5 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad <= 0 {
		goto a
	}
	ae = 0
	af = ad
	z = ae
	ag = ae
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(a6+z)))
	if ah != 0 {
		goto v
	}
	A = af
w:
	ai = ag + 1
	if ai < A {
		af = A
		z = z + 4
		ag = ai
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ap
	goto m
n:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4776
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	ar = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 127
	m.StepsLeft = b - 1
	o = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		j = c
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 0 < g {
		goto z
	}
	e = c
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI <= 0 {
		r = e
		goto o
	}
	if e == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		goto B
	}
C:
	if e == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto b
x:
	h = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = h + o
	aj = 2147483649
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	*(*int64)(unsafe.Add(a, uint32(d+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = aj
	if !(uint32(h) <= 1487) {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(c)+36)) = 63
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4771
		*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+36))) = 2147483649
	h = h + 48
	goto D
z:
	if g&1 != 0 {
		goto E
	}
	p = g
F:
	if g != 1 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e = aH
	goto A
E:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = g - 1
	L = *(*int32)(unsafe.Add(a, uint32(at+K<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, L, au, l2)
	a = m.M
	b = m.StepsLeft
	p = K
	goto F
G:
	i = p<<2 - 4
	q = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = *(*int32)(unsafe.Add(a, uint32(ay+i)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32, int32))(m, N, az, l2)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = *(*int32)(unsafe.Add(a, uint32(aD+i-4)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32, int32, int32))(m, O, aE, l2)
	a = m.M
	b = m.StepsLeft
	P = 2
	if P < q {
		i = i - 8
		q = q - P
		goto I
	}
	goto H
B:
	m.StepsLeft = b - 1
	Fn8591(m, Q)
	a = m.M
	b = m.StepsLeft
	goto C
p:
	s = -1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)+28))
	t = s*12 + 8
	T = s
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = T + 1
	if aN <= u {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	V = t + 12
	aO = *(*int32)(unsafe.Add(a, uint32(U+t+4)))
	if aO < 0 {
		t = V
		T = u
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(V+U)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, f, v)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto L
	}
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aV <= 0 {
		s = u
		goto J
	}
	goto s
L:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	m.StepsLeft = b - 1
	W = m.T0[aT].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aU {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
h:
	m.StepsLeft = b - 1
	Fn8933(m, l1, W, l2)
	a = m.M
	b = m.StepsLeft
	goto M
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = a8
	goto w
}
func Fn9643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, d, bv, bw, ar, as, L, N, e, bx, by, n, q, at, au, bz int32
	var O, bA, av, aw, ax, bB, P, bC, ay, az, aA, aB, aC, Q, aD, aE int32
	var R, aF, S, T, U, F, aG, V, W, aH, aI, aJ, aK, bD, X, bE int32
	var aL, aM, aN, aO, aP, bF, Y, bG, G, bH, p, u, Z, c, v, r int32
	var aa, f, bI, ab, w, aQ, bJ, aR, bK, bL, ac, bM, bN, bO, bP, bQ int32
	var aS, aT, bR, bS, bT, bU, aU, bV, bW, aV, bX, o, H, ad, g, bY int32
	var aW, aX, bZ, h, ae, x, aY, b0, aZ, b1, b2, af, b3, b4, b5, b6 int32
	var b7, a0, a1, b8, b9, ca, cb, a2, cc, cd, y, s, ag, i, ce, ah int32
	var z, a3, cf, a4, cg, ch, ai, ci, cj, ck, cl, cm, a5, a6, cn, co int32
	var cp, cq, a7, cr, cs, aj, j, ct, a8, a9, cu, k, ak, A, ba, cv int32
	var bb, cw, cx, al, cy, cz, cA, cB, cC, bc, bd, cD, cE, cF, cG, be int32
	var cH, cI, B, t, am, l, cJ, an, C, bf, cK, bg, cL, cM, ao, cN int32
	var cO, cP, cQ, cR, bh, bi, cS, cT, cU, cV, bj, cW, cX, cY, bk, cZ int32
	var D, bl, c0, I, ap, bm, c1, c2, c3, c4, E, bn, c5, bo, bp, J int32
	var c6, bq, aq, br, K, bs, bt, c7, c8 int32
	_, _, _, _, _, _, _, _, _, _ = bM, bP, b3, b6, ci, cl, cy, cB, cN, cQ
	bu = m.G0
	d = bu - 80
	m.G0 = d
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bv {
	case 0:
		L = 8637602
		goto f
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 0
	m.StepsLeft = b - 1
	e = Fn8848(m, N, 8422077, L, N, l3)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N < bx {
		goto z
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if n == -1 {
		G = 8637602
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if ay != 0 {
		goto B
	}
	az = 8637602
C:
	m.StepsLeft = b - 1
	aA = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	if aA < 8 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aB != 0 {
		goto D
	}
	aC = 8637602
E:
	Q = aA
	aD = aC
F:
	aE = Q + aD - 7
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(R == 0)|base.B2i32(R != aF) != 0 {
		V = R
		W = aF
		goto l
	}
	S = aE + 1
	T = 8469983
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if F == 0 {
		V = F
		W = U
		goto l
	}
	aG = 1
	if F == U {
		S = S + aG
		T = T + aG
		goto G
	}
	V = F
	W = U
l:
	if V-W != 0 {
		goto m
	}
	if q != 0 {
		goto H
	}
	aJ = -1
	if n < 0 {
		X = aJ
		goto n
	}
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if aK < 0 {
		X = aJ
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[88])))
	X = bD + aK
n:
	bE = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[89])))
	aL = bE
I:
	p = aL
	u = Q - 7
J:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 33
	c = d + 24
	v = 8579042
	r = 6
	aa = m.G0
	f = aa + -64
	m.G0 = f
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z < bI {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = ab + w
	if aQ == v {
		goto K
	}
	if base.B2i32(uint32(v) < uint32(ab))|base.B2i32(uint32(aQ) <= uint32(v)) != 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r < bL-w {
		goto o
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa + -47
	m.StepsLeft = b - 1
	bM = Fn8440(m, aa+-56, v, r, l3)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	bP = Fn8440(m, c, bN, bO, l3)
	a = m.M
	b = m.StepsLeft
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bQ == ac {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f - -64
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if aV == -1 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[90])))
	o = bX
M:
	m.StepsLeft = b - 1
	H = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	ad = m.G0
	g = ad + -64
	m.G0 = g
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bY {
		goto a
	}
	aW = 0
	if o|base.B2i32(H == aW) != 0 {
		goto N
	}
	aX = aW
O:
	if aX == 0 {
		goto P
	}
	if H < 0 {
		goto Q
	}
	h = H
R:
	if h <= 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aY = ae + x
	if aY == o {
		goto S
	}
	if base.B2i32(uint32(o) < uint32(ae))|base.B2i32(uint32(aY) <= uint32(o)) != 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h < b2-x {
		goto p
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad + -47
	m.StepsLeft = b - 1
	b3 = Fn8440(m, ad+-56, o, h, l3)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	b6 = Fn8440(m, c, b4, b5, l3)
	a = m.M
	b = m.StepsLeft
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if b7 == af {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g - -64
	y = 8579116
	s = 1
	ag = m.G0
	i = ag + -64
	m.G0 = i
	ce = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ce {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a3 = ah + z
	if a3 == y {
		goto T
	}
	if base.B2i32(uint32(y) < uint32(ah))|base.B2i32(uint32(a3) <= uint32(y)) != 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s < ch-z {
		goto q
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag + -47
	m.StepsLeft = b - 1
	ci = Fn8440(m, ag+-56, y, s, l3)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	cl = Fn8440(m, c, cj, ck, l3)
	a = m.M
	b = m.StepsLeft
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if cm == ai {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a5 == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = i - -64
	aj = m.G0
	j = aj + -64
	m.G0 = j
	ct = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ct {
		goto b
	}
	a8 = 0
	if p|base.B2i32(u == a8) != 0 {
		goto U
	}
	a9 = a8
V:
	if a9 == 0 {
		goto W
	}
	if u < 0 {
		goto X
	}
	k = u
Y:
	if k <= 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ba = ak + A
	if ba == p {
		goto Z
	}
	if base.B2i32(uint32(p) < uint32(ak))|base.B2i32(uint32(ba) <= uint32(p)) != 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k < cx-A {
		goto r
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj + -47
	m.StepsLeft = b - 1
	cy = Fn8440(m, aj+-56, p, k, l3)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	cB = Fn8440(m, c, cz, cA, l3)
	a = m.M
	b = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cC == al {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bc == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = j - -64
	B = 8463372
	t = 7
	am = m.G0
	l = am + -64
	m.G0 = l
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cJ {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bf = an + C
	if bf == B {
		goto aa
	}
	if base.B2i32(uint32(B) < uint32(an))|base.B2i32(uint32(bf) <= uint32(B)) != 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t < cM-C {
		goto s
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am + -47
	m.StepsLeft = b - 1
	cN = Fn8440(m, am+-56, B, t, l3)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+60))
	m.StepsLeft = b - 1
	cQ = Fn8440(m, c, cO, cP, l3)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cR == ao {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bh == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = l - -64
	cY = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cY
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	D = Fn8849(m, e, cZ, d+16, d+20)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bl <= bk {
		goto ab
	}
	c4 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
ac:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if c5 == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bo == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
h:
	if e == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bp != 0 {
		goto ad
	}
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = 0
	if base.B2i32(aq == br)|base.B2i32(aq == 25542640) == br {
		goto af
	}
ag:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = 0
	if base.B2i32(K == 25542640)|base.B2i32(K == bs)|base.B2i32(K == e+20) == bs {
		goto ah
	}
ai:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = bt
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bt
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(c7 != 19700503) != 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if c8 != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = d + 80
	m.StepsLeft = b
	return
x:
	L = l1 + 19
	goto f
y:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ar != 0 {
		goto aj
	}
	as = 8637602
ak:
	L = as
	goto f
aj:
	as = ar
	goto ak
z:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto h
g:
	m.StepsLeft = b - 1
	bH = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	p = G
	u = bH
	goto J
al:
	aO = -1
	if n < 0 {
		Y = aO
		goto t
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if aP < 0 {
		Y = aO
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[88])))
	Y = bF + aP
t:
	bG = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[89])))
	G = bG
	goto g
k:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aM != 0 {
		goto am
	}
	aN = 8637602
an:
	G = aN
	goto g
m:
	if q == 0 {
		goto al
	}
	goto k
A:
	at = -1
	if n < 0 {
		O = at
		goto u
	}
	au = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if au < 0 {
		O = at
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[88])))
	O = bz + au
u:
	bA = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[89])))
	m.StepsLeft = b - 1
	av = Fn1018(m, bA)
	a = m.M
	b = m.StepsLeft
	if av <= 7 {
		goto m
	}
	aw = -1
	if n < 0 {
		P = aw
		goto v
	}
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if ax < 0 {
		P = aw
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[88])))
	P = bB + ax
v:
	bC = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[89])))
	Q = av
	aD = bC
	goto F
B:
	az = ay
	goto C
D:
	aC = aB
	goto E
H:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aH != 0 {
		goto ao
	}
	aI = 8637602
ap:
	aL = aI
	goto I
ao:
	aI = aH
	goto ap
am:
	aN = aM
	goto an
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(bJ-w <= r) {
		aR = r + w
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aR
		bK = 0
		*(*uint8)(unsafe.Add(a, uint32(aR+ab))) = uint8(bK)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto c
o:
	aT = 0
	m.StepsLeft = b - 1
	bR = Fn8438(m, c, w+7, aT, l3)
	a = m.M
	b = m.StepsLeft
	if bR == aT {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bS+bT, v, r)
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = bU + r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(bV+aU))) = uint8(bW)
	goto c
L:
	o = 8637602
	goto M
N:
	aX = base.B2i32(-1 <= H)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
Q:
	m.StepsLeft = b - 1
	bZ = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	h = bZ
	goto R
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(b0-x <= h) {
		aZ = h + x
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
		b1 = 0
		*(*uint8)(unsafe.Add(a, uint32(aZ+ae))) = uint8(b1)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto a
p:
	a1 = 0
	m.StepsLeft = b - 1
	b8 = Fn8438(m, c, h+x+1, a1, l3)
	a = m.M
	b = m.StepsLeft
	if b8 == a1 {
		goto a
	}
	if h != 0 {
		goto aq
	}
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = cb + h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(cc+a2))) = uint8(cd)
	goto a
aq:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, b9+ca, o, h)
	goto ar
T:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cf-z <= s) {
		a4 = s + z
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
		cg = 0
		*(*uint8)(unsafe.Add(a, uint32(a4+ah))) = uint8(cg)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto d
q:
	a6 = 0
	m.StepsLeft = b - 1
	cn = Fn8438(m, c, z+2, a6, l3)
	a = m.M
	b = m.StepsLeft
	if cn == a6 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, co+cp, y, s)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = cq + s
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a7
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(cr+a7))) = uint8(cs)
	goto d
U:
	a9 = base.B2i32(-1 <= u)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
X:
	m.StepsLeft = b - 1
	cu = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	k = cu
	goto Y
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cv-A <= k) {
		bb = k + A
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = bb
		cw = 0
		*(*uint8)(unsafe.Add(a, uint32(bb+ak))) = uint8(cw)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
r:
	bd = 0
	m.StepsLeft = b - 1
	cD = Fn8438(m, c, k+A+1, bd, l3)
	a = m.M
	b = m.StepsLeft
	if cD == bd {
		goto b
	}
	if k != 0 {
		goto as
	}
at:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	be = cG + k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = be
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+be))) = uint8(cI)
	goto b
as:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, cE+cF, p, k)
	goto at
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cK-C <= t) {
		bg = t + C
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = bg
		cL = 0
		*(*uint8)(unsafe.Add(a, uint32(bg+an))) = uint8(cL)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto e
s:
	bi = 0
	m.StepsLeft = b - 1
	cS = Fn8438(m, c, C+8, bi, l3)
	a = m.M
	b = m.StepsLeft
	if cS == bi {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, cT+cU, B, t)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bj = cV + t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bj
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(cW+bj))) = uint8(cX)
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	goto ac
w:
	if E <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	bn = 65512
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if D == 0 {
		goto aw
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if -1 <= I {
		goto ax
	}
ay:
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
aw:
	c0 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c0)
	goto j
ax:
	if I == -1 {
		goto az
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+I<<1))))
	if c2 == 0 {
		E = I
		goto w
	}
	goto ay
az:
	ap = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = ap + 2
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ap))))
	if c1 != 0 {
		ap = bm
		goto aA
	}
	E = (bm - 2) >> 1
	goto w
au:
	bn = E<<5 | 8
	goto av
ad:
	J = bp
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+64))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = c6 - 1
	bq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bq != 0 {
		J = bq
		goto aB
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto ai
}
func Fn9841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, aw, ax, ay, d, az, aA, q, D, E, F, aB, r, aC, G, aD int32
	var aE, H, aF, s, aG, aH, aI, aJ, I, J, aK, t, K, L, N, O int32
	var aL, P, Q, aM, k, R, aN, S, T, U, V, W, u, aO, X, Y int32
	var Z, aP, v, aQ, aa, w, f, g, aR, ab, ac, aS, ad, aT, ae, x int32
	var aU, l, h, af, ag, i, aV, ah, aW, n, ai, aX, aY, aj, aZ, ak int32
	var y, al, am, an, ao, a0, a1, c, z, a2, ap, a3, a4, a5, o, A int32
	var a6, a7, B, a8, a9, aq, ba, ar, bb, bc, bd, be, bf, bg, bh, e int32
	var bi, bj, bk int32
	var as, at, bl float64
	var bm, bn, C, p, j, au int64
	_ = aY
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < av {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aw&1 != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ax {
	case 0, 9:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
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
b:
	m.StepsLeft = b
	return
a:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bi != 0 {
		goto t
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0 - e
	goto b
e:
	e = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto e
s:
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn9521(m, l1, bf, bg, 1, l2)
	a = m.M
	b = m.StepsLeft
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	e = bh
	goto a
r:
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn9521(m, l1, bc, bd, 0, l2)
	a = m.M
	b = m.StepsLeft
	be = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	e = be
	goto a
q:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = m.G0
	c = a1 - 160
	m.G0 = c
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = j
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(z)
	if 9223372036854775809 <= uint64(p) {
		goto u
	}
	if p == 0 {
		goto f
	}
	au = p
v:
	ap = c + 96
	m.StepsLeft = b - 1
	Fn9518(m, ap, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, ap)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a3 == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a4 + ao
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a5 + ao
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 34
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.StepsLeft = b - 1
	A = Fn9519(m, c+96, c+8, l2)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < a6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9520(m, l1, A, l2)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a7 {
		goto c
	}
	B = 0
	m.StepsLeft = b - 1
	Fn9521(m, l1, B, a0, B, l2)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < a8 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9522(m, l1, A, l2)
	a = m.M
	b = m.StepsLeft
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a9 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if aq == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
g:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if ba != 1 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ar == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = c + 160
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	e = bb
	goto a
p:
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	Y = -1
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	if Z == Y {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto x
	}
	aa = 0
y:
	w = v
	f = aa - Z + 1
z:
	if X == Y {
		goto A
	}
	g = 0 - X
B:
	if w == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < g {
		goto D
	}
	ab = f
E:
	if g < f {
		goto F
	}
	ac = f
G:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS != 0 {
		goto H
	}
	ad = ac
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = 0
	m.StepsLeft = b - 1
	Fn9521(m, l1, ad, aT, ae, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == ae {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = x
	h = f + base.B2i32(f == g)&base.B2i32(x+aU != w+aR)
i:
	af = 0
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if ag != 0 {
		goto K
	}
	i = 2147483647
L:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto M
	}
	ah = 0
N:
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	n = ah - aW + 1
	if i < n {
		goto O
	}
	ai = n
P:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aX == 1 {
		y = ai
		goto j
	}
	aY = base.B2i32(g < h)
	if g < h {
		goto Q
	}
	aj = n
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		y = aj
		goto j
	}
	if g < h {
		goto S
	}
	ak = i
T:
	y = ak
j:
	al = af - y
	am = 0
	if am < al {
		goto U
	}
	an = am
V:
	e = an
	goto a
o:
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	if N == -1 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O != 0 {
		goto X
	}
	P = 0
Y:
	Q = P - N + 1
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn9521(m, l1, Q, aM, 0, l2)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R != 0 {
		goto aa
	}
	V = 1
	if k <= V {
		goto ab
	}
	W = k
ac:
	u = W - 1
	if k <= 0 {
		e = u
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < aO {
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	e = u
	goto a
n:
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	if I == -1 {
		goto ad
	}
	J = 0 - I
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = 0
	m.StepsLeft = b - 1
	Fn9521(m, l1, J, aK, t, l2)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if t < K {
		goto af
	}
	L = t
ag:
	e = L
	goto a
m:
	ay = m.G0
	d = ay - 80
	m.G0 = d
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if az != 0 {
		goto ah
	}
ai:
	m.G0 = d + 80
	goto e
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(as, float64(0)) != 0 {
		goto aj
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	aD = 48
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aE == 1 {
		goto ak
	}
al:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = C
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = C
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn9531(m, l1, d+32, aG, aH)
	a = m.M
	b = m.StepsLeft
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+57)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ + aA
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 18
	q = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = q
	bm = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
	at = base.F64_abs(as)
	D = 0
	E = d + 28
	F = d + 24
	m.StepsLeft = b - 1
	aB = Fn10887(m, at, D, D, d+16, E, F)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = q
	bn = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bn
	r = 0
	m.StepsLeft = b - 1
	Fn10875(m, at, r, r, d+8, E, F)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*uint8)(unsafe.Add(a, uint32(q+aC))) = uint8(r)
	goto k
ak:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if H != 25542640 {
		goto am
	}
an:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(aF)
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
ad:
	J = -2147483648
	goto ae
af:
	L = K
	goto ag
W:
	Q = -2147483648
	goto Z
X:
	P = O + aL - 1
	goto Y
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = k - (R + aN)
	T = 0
	if T < S {
		goto ao
	}
	U = T
ap:
	e = U
	goto a
ao:
	U = S
	goto ap
ab:
	W = V
	goto ac
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aP
	f = -2147483648
	goto z
x:
	aa = v + aQ - 1
	goto y
A:
	g = -2147483648
	goto B
C:
	l = 0
	h = f
	goto i
D:
	ab = g
	goto E
F:
	ac = g
	goto G
H:
	ad = ab
	goto I
J:
	l = 0
	h = f
	goto i
K:
	i = af - ag
	goto L
M:
	ah = l + aV - 1
	goto N
O:
	ai = i
	goto P
Q:
	aj = i
	goto R
S:
	ak = n
	goto T
U:
	an = al
	goto V
u:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(a2)
	au = 0 - p
	goto v
t:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32) float64)(m, l1, 3)
	a = m.M
	b = m.StepsLeft
	if base.F64_eq(bl, float64(0)) != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bz, d, bA, bB, bC, bD, f, U, ao, bE, ap, o, aq, bF, y int32
	var bG, ar, V, as, W, z, at, bH, au, av, aw, g, ax, ay, az, bI int32
	var bJ, aA, A, p, B, aB, aC, aD, X, Y, C, bK, aE, D, bL, aF int32
	var r, aG, E, bM, bN, aH, aI, bO, bP, bQ, aJ, bR, aK, bS, aL, bT int32
	var aM, bU, bV, Z, c, bW, k, aN, h, bX, aO, s, F, aa, l, aP int32
	var ab, G, aQ, aR, aS, aT, ac, bY, bZ, b0, aU, aV, aW, ad, aX, e int32
	var aY, aZ, a0, a1, ae, a2, a3, a4, a5, af, a6, a7, a8, a9, ba, ag int32
	var t, bb, H, b1, b2, bc, ah, bd, u, n, I, be, b3, bf, bg, v int32
	var bh, bi, bj, q, ai, aj, ak, J, bk, b4, bl, b5, b6, b7, K, bm int32
	var bn, bo, i, w, bp, b8, L, b9, ca, bq, cb, cc, cd, j, al, N int32
	var ce, br, am, O, bs, P, cf, bt, bu, bv, Q, cg, ch, bw, bx, ci int32
	var x, R, an, by, cj, ck, cl int32
	var S int64
	_, _, _, _, _ = bI, bM, bO, bX, cf
	T = 0
	bz = m.G0
	d = bz - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = T
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = S
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	m.StepsLeft = b - 1
	bB = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(bC)
	*(*uint16)(unsafe.Add(a, uint32(l0)+120)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 42949672960
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = S
	bD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if T < bD {
		goto b
	}
	f = l2 + l3<<6
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(U) <= 31 {
		goto t
	}
	ao = l0 + 4
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = base.I32_extend16_s(U)
	if ap < 0 {
		goto u
	}
	o = ap >> 5
v:
	if o == 0 {
		goto m
	}
	aq = f + 6
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if U&2 != 0 {
		goto w
	}
	y = bF
x:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bG != 37 {
		goto m
	}
	ar = 0
	if ar < o {
		goto y
	}
	V = ar
z:
	if V == 0 {
		goto n
	}
	as = 1
	W = o >> 31 & o
	z = W << (uint(as) % 32)
	at = V << (uint(as) % 32)
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(z+y))))
	if bH != 58 {
		goto B
	}
	aw = 1
	g = z >> (uint(aw) % 32)
	if aw < g {
		goto C
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
D:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if aM&1 != 0 {
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = base.I32_extend16_s(aM)
	if Z&2 != 0 {
		goto F
	}
	c = bV
G:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z < 0 {
		goto H
	}
	k = Z >> 5
I:
	aN = k & (k>>31 ^ -1)
	if aN < k {
		goto J
	}
	h = k
K:
	bX = 25896594
	aO = 2
	if base.B2i32(c == 0)|base.B2i32(h < -1) != 0 {
		goto a
	}
	if h&aO < 0 {
		goto L
	}
	e = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	if base.B2i32(e&-2048 == 55296)|1 == 0 {
		goto M
	}
	v = 4
	if h < 0 {
		goto N
	}
	if h < aO {
		goto a
	}
	bn = h << 1
	if bn == 2 {
		goto a
	}
	bo = c + bn
	i = c
	w = c + v
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = i + 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if b8 != e {
		goto g
	}
	L = 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(i+L))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[91]))))
	if b9 != ca {
		goto g
	}
	bq = L + 2
	if v != bq {
		L = bq
		goto P
	}
	if base.B2i32(e&64512 != 56320)|base.B2i32(c == i) == 0 {
		goto Q
	}
R:
	if w == bo {
		j = i
		goto c
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if cc&-1024 != 55296 {
		j = i
		goto c
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if cd&64512 != 56320 {
		j = i
		goto c
	}
g:
	if bp != bo-v+2 {
		i = bp
		w = w + 2
		goto O
	}
a:
	j = 0
c:
	N = j
o:
	ce = base.B2i32(N == 0) | base.B2i32(c != N)
	*(*uint8)(unsafe.Add(a, uint32(l0)+121)) = uint8(ce)
	br = 8
	if k <= br {
		goto S
	}
	am = k
T:
	O = 8
	bs = am - O
	P = k - bs
	cf = base.B2i32(P < O)
	if P < O {
		goto h
	}
	bt = c + bs<<1
	if bt != 25896608 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25896608
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(bx)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if x < bx {
		goto W
	}
	R = x >> 5
X:
	an = R - 8
	by = 0
	if an|base.B2i32(x&1 == by) == by {
		goto Y
	}
	if uint32(R) < 8 {
		goto b
	}
	if R <= 1031 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	cl = x | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cl)
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
q:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 31 < uint32(bT) {
		goto D
	}
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25896576
	bN = 264
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bN)
	aH = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 9
	aI = 0
	m.StepsLeft = b - 1
	bO = Fn8750(m, ao, d+16, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bP&4 == aI {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = bQ - 4
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bR - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aL = bS - 4
	if aL == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25896576
	goto q
u:
	o = bE
	goto v
w:
	y = aq
	goto x
C:
	ax = 0
	ay = o - W
	if g < ay {
		goto aa
	}
	az = ay
ab:
	m.StepsLeft = b - 1
	bI = Fn8759(m, ao, ax, ax, y, W, az)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	A = base.I32_extend16_s(aA)
	if A < 0 {
		goto ac
	}
	p = A >> 5
ad:
	if g < p {
		goto ae
	}
	B = g
af:
	if p <= g {
		r = B
		goto f
	}
	aB = g + 1
	if uint32(aB) < uint32(p) {
		goto ag
	}
	aC = aB
ah:
	aD = 2
	X = g
	Y = g<<1 + aD
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = X + 1
	if uint32(p) <= uint32(C) {
		goto aj
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aA&aD != 0 {
		goto ak
	}
	aE = bK
al:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aE+Y))))
	if uint32(D) <= 255 {
		goto am
	}
	aF = 65535
	if base.B2i32(uint32((D-8234)&aF) < 65508)|base.B2i32(uint32((D-8208)&aF) < 24) != 0 {
		goto an
	}
ao:
	if C != B {
		X = C
		Y = Y + 2
		goto ai
	}
	r = B
f:
	if r == 2147483647 {
		goto ap
	}
	E = 0
	m.StepsLeft = b - 1
	bM = Fn8759(m, f, E, r, E, E, E)
	a = m.M
	b = m.StepsLeft
	goto q
y:
	V = o
	goto z
B:
	au = 2
	av = at - au
	if av != 0 {
		z = z + au
		at = av
		goto A
	}
	goto n
aa:
	az = g
	goto ab
ac:
	p = bJ
	goto ad
ae:
	B = p
	goto af
ag:
	aC = p
	goto ah
an:
	r = X + 1
	goto f
aj:
	r = aC
	goto f
ak:
	aE = aq
	goto al
am:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[92]))))
	if bL&4 != 0 {
		goto ao
	}
	r = C
	goto f
ap:
	if A&1 != 0 {
		goto aq
	}
	aG = A & 30
ar:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aG)
	goto p
aq:
	aG = 2
	goto ar
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25896608
	goto b
E:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+121)) = uint8(bU)
	goto h
F:
	c = l0 + 10
	goto G
H:
	k = bW
	goto I
J:
	h = aN
	goto K
j:
	N = al
	goto o
L:
	s = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	if s == 0 {
		al = c
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	if aa|base.B2i32(s&63488 == 55296) == 0 {
		goto as
	}
	if F&65535 == 0 {
		goto a
	}
	l = c
	aP = F
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = l + 2
	if aP&65535 != s {
		goto k
	}
	if aa != 0 {
		goto au
	}
	ac = ab
av:
	if base.B2i32(s&64512 != 56320)|base.B2i32(c == l) == 0 {
		goto aw
	}
ax:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if bZ&64512 != 55296 {
		j = l
		goto c
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if b0&64512 != 56320 {
		j = l
		goto c
	}
k:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if aU != 0 {
		l = ab
		aP = aU
		goto at
	}
	goto a
ay:
	aV = c
	aW = F
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW&65535 == 0 {
		goto a
	}
	ad = aV + 2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if aX != s {
		aV = ad
		aW = aX
		goto az
	}
	j = ad
	goto c
as:
	if F&65535 != s {
		goto ay
	}
	al = c
	goto j
au:
	G = 2
	aQ = aa
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l+G))))
	if aR == 0 {
		goto a
	}
	if aR != aQ&65535 {
		goto k
	}
	aS = G + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[93]))))
	if aT != 0 {
		G = aS
		aQ = aT
		goto aA
	}
	ac = l + aS
	goto av
aw:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l-2))))
	if bY&64512 == 55296 {
		goto k
	}
	goto ax
M:
	if h < 0 {
		goto aB
	}
	if h == 0 {
		goto a
	}
	I = c
	be = h << 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if e == b3 {
		al = I
		goto j
	}
	bf = 2
	bg = be - bf
	if bg != 0 {
		I = I + bf
		be = bg
		goto aC
	}
	goto a
aB:
	if e&63488 != 55296 {
		goto aD
	}
	a3 = 0
	if c == a3 {
		n = a3
		goto d
	}
	a4 = 0
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if a5 == a4 {
		n = a4
		goto d
	}
	af = c + 2
	if a5 == e {
		goto aE
	}
	a8 = 0
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if a9 == a8 {
		n = a8
		goto d
	}
	ba = a9
	ag = e & 56320
aF:
	t = c
	bb = ba
	H = af
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb != e {
		goto r
	}
	if ag == 55296 {
		goto aH
	}
	if ag != 56320 {
		n = H
		goto d
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if b1&64512 == 55296 {
		goto r
	}
	n = H
d:
	N = n
	goto o
e:
	n = u
	goto d
aD:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aY == e {
		u = c
		goto e
	}
	aZ = c
	a0 = aY
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 0
	if a0 == a1 {
		n = a1
		goto d
	}
	ae = aZ + 2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if a2 != e {
		aZ = ae
		a0 = a2
		goto aI
	}
	u = ae
	goto e
aE:
	a6 = 55296
	if e&56320 != a6 {
		u = c
		goto e
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if a7&64512 == 56320 {
		ba = a7
		ag = a6
		goto aF
	}
	u = c
	goto e
aJ:
	n = 0
	goto d
s:
	bd = 2
	if ah != 0 {
		t = t + bd
		bb = ah
		H = H + bd
		goto aG
	}
	goto aJ
aH:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(t+4))))
	if bc&64512 == 56320 {
		ah = bc
		goto s
	}
	u = t + 2
	goto e
r:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(t+4))))
	ah = b2
	goto s
N:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bh == 0 {
		goto a
	}
	bi = c + v
	bj = bh
	q = c
	ai = c + 2
	aj = bi
	ak = bi - 2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj&65535 != e {
		goto l
	}
	J = 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(q+J))))
	if bk == 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[91]))))
	if bk != b4 {
		goto l
	}
	bl = J + 2
	if v != bl {
		J = bl
		goto aL
	}
	if base.B2i32(c == q)|base.B2i32(e&64512 != 56320) == 0 {
		goto aM
	}
aN:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if b6&64512 != 55296 {
		j = q
		goto c
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if b7&64512 != 56320 {
		j = q
		goto c
	}
l:
	K = 2
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bm != 0 {
		bj = bm
		q = q + K
		ai = ai + K
		aj = aj + K
		ak = ak + K
		goto aK
	}
	goto a
aM:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if b5&64512 == 55296 {
		goto l
	}
	goto aN
Q:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(i-2))))
	if cb&64512 == 55296 {
		goto g
	}
	goto R
S:
	am = br
	goto T
U:
	bu = c + am<<1
	if P < O {
		goto aO
	}
	bv = 8
aP:
	Q = -16
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(bu+Q))))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+uint32(_consts[94]))))
	if cg != ch {
		goto h
	}
	bw = Q + 2
	if uint32(bu+bw) < uint32(bt+bv<<1) {
		Q = bw
		goto aQ
	}
	goto V
aO:
	bv = P
	goto aP
W:
	R = ci
	goto X
Y:
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cj)
	goto b
Z:
	ck = x&31 | an<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ck)
	goto b
}
func Fn10254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aD, c, aE, d, aF, O, aG, aH, P, Q, w, R, aI, p, aJ int32
	var S, x, q, aK, aL, k, y, T, z, U, aM, V, aN, l, W, aO int32
	var aP, A, n, B, X, aQ, Y, aR, r, s, t, C, Z, aS, u, aT int32
	var aa, ab, ac, v, aU, ad, aV, aW, ae, aX, af, aY, ag, aZ, h, a0 int32
	var a1, i, D, ah, E, a2, a3, j, F, f, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, a4, a5, as, a6, at, a7, au int32
	var G, g, av, H, I, aw, J, e, ax, ay, K, az, aA, L int64
	var aB, aC, N float64
	_, _, _, _ = aK, aO, aU, a0
	o = 0
	aD = m.G0
	c = aD - 176
	m.G0 = c
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25837860
	m.StepsLeft = b - 1
	d = Fn8750(m, c+112, l1, o)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aF != 0 {
		goto i
	}
	h = o
	aC = l3
j:
	m.StepsLeft = b - 1
	a0 = Fn10237(m, l0, d, l2, aC, l4, 0, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if a1 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if a4&4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = a5 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = a7 - 4
	if au == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 176
	m.StepsLeft = b
	return 1
i:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	O = int32(*(*int16)(unsafe.Add(a, uint32(c)+116)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(aH)
	if O < 0 {
		goto m
	}
	P = O >> 5
n:
	if P <= 0 {
		u = o
		goto c
	}
	Q = d + 6
	w = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = R
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn10214(m, aI, d, c+100, float64(1), l6, l7, c)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if p == R {
		u = w
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aJ + p
	if p == 2147483647 {
		goto p
	}
	q = 0
	m.StepsLeft = b - 1
	aK = Fn8759(m, d, q, p, q, q, q)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+116)))
	k = aL
q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = base.I32_extend16_s(k)
	z = T >> 5
	if T < 0 {
		goto r
	}
	U = z
s:
	if U <= 0 {
		r = k
		s = y
		t = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&2 != 0 {
		goto t
	}
	V = aM
u:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if aN != 32 {
		r = k
		s = y
		t = z
		goto d
	}
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	W = 1
	m.StepsLeft = b - 1
	aO = Fn8759(m, d, l, W, l, l, l)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aP + W
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+116)))
	B = n >> 5
	if n < l {
		goto w
	}
	X = B
x:
	if X <= 0 {
		r = n
		s = A
		t = B
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n&2 != 0 {
		goto y
	}
	Y = aQ
z:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aR == 32 {
		goto v
	}
	r = n
	s = A
	t = B
d:
	C = w + 1
	if base.I32_extend16_s(r) < 0 {
		goto A
	}
	Z = t
B:
	if Z <= 0 {
		u = C
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aS != 0 {
		w = C
		goto o
	}
	u = C
c:
	m.StepsLeft = b - 1
	aT = Fn8750(m, d, l1, 0)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa == 2147483647 {
		goto C
	}
	v = 0
	m.StepsLeft = b - 1
	aU = Fn8759(m, aT, v, aa, v, v, v)
	a = m.M
	b = m.StepsLeft
D:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aV&4 == ad {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = aW - 4
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aX - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ag = aY - 4
	if ag == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aZ != 0 {
		goto E
	}
	aB = l3
F:
	h = u
	aC = aB
	goto j
m:
	P = aG
	goto n
p:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+116)))
	if S&1 != 0 {
		goto G
	}
	x = S & 30
H:
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(x)
	k = x
	goto q
G:
	x = 2
	goto H
r:
	U = y
	goto s
t:
	V = Q
	goto u
w:
	X = A
	goto x
y:
	Y = Q
	goto z
A:
	Z = s
	goto B
C:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+116)))
	if ab&1 != 0 {
		goto I
	}
	ac = ab & 30
J:
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(ac)
	goto D
I:
	ac = 2
	goto J
E:
	aB = float64(1)
	goto F
k:
	i = l8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 1
	D = 0
	ah = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ah != 6 {
		goto L
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E == 0 {
		f = D
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn899(m, E, 25838104, 25879644, 0)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		i = E + 8
		goto K
	}
	f = D
	e = g
a:
	if h <= 0 {
		L = e
		goto h
	}
	ai = h & 7
	if ai == 0 {
		goto M
	}
	aj = ai
	ak = h
	ax = e
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	am = ak - al
	ay = ax * 10
	an = aj - al
	if an != 0 {
		aj = an
		ak = am
		ax = ay
		goto N
	}
	ao = am
	K = ay
O:
	if uint32(h) < 8 {
		L = K
		goto h
	}
	ap = ao + 8
	az = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = az * 100000000
	aq = 8
	ar = ap - aq
	if aq < ar {
		ap = ar
		az = aA
		goto P
	}
	L = aA
h:
	m.StepsLeft = b - 1
	Fn9332(m, l8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l8)+24)) = 1
	*(*float64)(unsafe.Add(a, uint32(l8)+8)) = base.F64_div(base.F64_convert_i32_s(f), base.F64_convert_i64_u(L))
	goto l
f:
	aw = g
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aw * 10
	if uint64(J) <= uint64(I) {
		aw = J
		goto Q
	}
	f = F
	e = J
	goto a
g:
	if j <= 0 {
		f = j
		e = g
		goto a
	}
	F = j
	I = base.I64_extend_i32_u(j)
	goto f
R:
	N = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if base.F64_gt(N, float64(2.147483647e+09)) != 0 {
		goto S
	}
	if base.F64_lt(N, float64(-2.147483648e+09)) != 0 {
		goto T
	}
	j = base.I32_trunc_sat_f64_s(N)
	goto g
U:
	av = 2147483647
	H = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if av < H {
		goto V
	}
	if H < -2147483648 {
		goto W
	}
	j = base.I32_wrap_i64(H)
	goto g
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = a3
	goto g
L:
	switch ah - 1 {
	case 0:
		goto R
	case 1:
		goto X
	default:
		f = D
		e = g
		goto a
	case 4:
		goto U
	}
V:
	F = 2147483647
	I = av
	goto f
W:
	f = -2147483648
	e = g
	goto a
S:
	F = 2147483647
	I = 2147483647
	goto f
T:
	f = -2147483648
	e = g
	goto a
M:
	ao = h
	K = e
	goto O
}
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, bg, g, I, bh, J, bi, K, X, L, N, Y, bj, Z, aa int32
	var ab, ac, ad, ae, af, h, i, ag, bk, ah, bl, ai, bm, aj, bn, n int32
	var bo, bp, bq, br, ak, al, am, bs, bt, bu, an, bv, ao, bw, ap, bx int32
	var by, d, O, aq, bz, P, l, bA, bB, ar, bC, as, bD, at, bE, au int32
	var av, bF, o, p, bG, aw, ax, ay, q, r, s, bH, az, t, bI, aA int32
	var aB, u, f, c, aC, bJ, j, bK, Q, aD, aE, aF, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, k, bY, R, aG, aH, aI, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aJ, aK, v, cb, aL int32
	var S, aM, w, aN, aO, cc, cd, aP, ce, T, x, cf, y, z, cg, aQ int32
	var aR, aS, aT, A, B, C, ch, aU, D, ci, aV, aW, aX, aY, aZ, E int32
	var U, a0, cj, V, a1, F, ck, a2, W, a3, G, a4, a5, cl, cm, cn int32
	var co, a6, cp, a7, cq, a8, cr, cs, a9, ct, cu, ba, bb, bc, cv, cw int32
	var cx, bd, cy, be, cz, bf int32
	_, _, _, _, _ = bS, bW, b6, ca, cv
	H = m.G0
	e = H + -64
	m.G0 = e
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if l2 != 0 {
		goto o
	}
c:
	by = m.G0
	d = by - 144
	m.G0 = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = O
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aq&1 == O {
		goto p
	}
q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bA&4 == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ar = bB - 4
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bC - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	at = bD - 4
	if at == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
d:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
j:
	m.G0 = d + 144
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cw&4 == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = cx - 4
	cy = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cy - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bf = cz - 4
	if bf == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = e - -64
	m.StepsLeft = b
	return l3
o:
	m.StepsLeft = b - 1
	g = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	I = 0
	m.StepsLeft = b - 1
	bh = Fn8754(m, e, g, g, I, I, I)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bh != 0 {
		goto r
	}
	if J&4 == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = bu - 4
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bv - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = bw - 4
	if ap == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
f:
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto c
r:
	if 0 < g {
		goto s
	}
	am = J
t:
	bs = am&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bs)
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	bt = al | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bt)
	goto c
s:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J&2 != 0 {
		goto v
	}
	K = bi
w:
	X = g & 7
	if X == 0 {
		goto x
	}
	L = l2
	N = K
	Y = X
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bj)
	Z = N + 2
	aa = 1
	ab = L + aa
	ac = Y - aa
	if ac != 0 {
		L = ab
		N = Z
		Y = ac
		goto y
	}
	ad = ab
	ae = Z
	af = g & -8
z:
	if 8 <= uint32(g) {
		goto A
	}
B:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(g) {
		goto u
	}
	am = al
	goto t
v:
	K = H + -58
	goto w
x:
	ad = l2
	ae = K
	af = g
	goto z
A:
	h = ad
	i = ae
	ag = af + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bk)
	ah = 2
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+ah))) = uint16(bl)
	ai = 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h+ah))))
	*(*uint16)(unsafe.Add(a, uint32(i+ai))) = uint16(bm)
	aj = 6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+aj))) = uint16(bn)
	n = 8
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h+ai))))
	*(*uint16)(unsafe.Add(a, uint32(i+n))) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+aj))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(br)
	ak = ag - n
	if n < ak {
		h = h + n
		i = i + 16
		ag = ak
		goto C
	}
	goto B
D:
	au = 0
	if au < l {
		goto E
	}
	av = au
F:
	if l <= 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P&2 != 0 {
		goto G
	}
	o = bF
H:
	if l&1 != 0 {
		goto I
	}
	ax = d
	ay = o
J:
	if l == 1 {
		goto k
	}
	q = ax
	r = ay
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(s) <= 127 {
		goto L
	}
M:
	az = 0
N:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(az)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if uint32(t) <= 127 {
		goto O
	}
P:
	aA = 0
Q:
	aB = q + 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aA)
	if d+l-1 != aB {
		q = q + 2
		r = r + 4
		goto K
	}
k:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+av))) = uint8(u)
	f = d + 140
	m.StepsLeft = b - 1
	c = Fn8848(m, u, u, 25910087, 2, f)
	a = m.M
	b = m.StepsLeft
	aC = 25910210
	bJ = m.G0
	j = bJ - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	if f == u {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bK {
		goto a
	}
	if c == 0 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(Q&-268435456 != 536870912)&base.B2i32(Q&-536870912 != 1073741824) == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
a:
	m.G0 = j + 16
	bX = m.G0
	k = bX - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	if f == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bY {
		goto b
	}
	if c == 0 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(R&-268435456 != 536870912)&base.B2i32(R&-536870912 != 1073741824) == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
b:
	m.G0 = k + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if 0 < aJ {
		goto V
	}
	aP = 0
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if T < aP {
		goto W
	}
	x = T >> 5
X:
	if x&-2 != 2 {
		E = aP
		U = aJ
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T&2 != 0 {
		goto Y
	}
	y = cf
Z:
	if x&1 != 0 {
		goto aa
	}
	aR = d
	aS = y
ab:
	aT = d + x
	A = aR
	B = aS
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(C) <= 127 {
		goto ad
	}
ae:
	aU = 0
af:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aU)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	if uint32(D) <= 127 {
		goto ag
	}
ah:
	aV = 0
ai:
	aW = A + 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aV)
	if aT-1 != aW {
		A = A + 2
		B = B + 4
		goto ac
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aX)
	m.StepsLeft = b - 1
	aY = Fn8857(m, c, d, d+136, d+140)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aZ != 2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	E = aY
	U = aX
l:
	a0 = 0
	if base.B2i32(a0 < U)|E == a0 {
		goto ak
	}
	V = E
al:
	if c == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 != 0 {
		goto am
	}
an:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = 0
	if base.B2i32(W == a3)|base.B2i32(W == 25542640) == a3 {
		goto ao
	}
ap:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = 0
	if base.B2i32(G == 25542640)|base.B2i32(G == a4)|base.B2i32(G == c+20) == a4 {
		goto aq
	}
ar:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5
	cl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(cl != 19700503) != 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cm != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
g:
	if V != 0 {
		goto as
	}
at:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if cn&4 == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a6 = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cp - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a8 = cq - 4
	if a8 == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
h:
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(cr)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	goto j
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = base.I32_extend16_s(aq)
	if P < 0 {
		goto au
	}
	l = P >> 5
av:
	if l < 129 {
		goto D
	}
	goto q
au:
	l = bz
	goto av
E:
	av = l
	goto F
G:
	o = l1 + 6
	goto H
I:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(p) <= 127 {
		goto aw
	}
ax:
	aw = 0
ay:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aw)
	ax = d | 1
	ay = o + 2
	goto J
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(bG)>>(uint(p)%32))&1 != 0 {
		aw = p
		goto ay
	}
	goto ax
L:
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(bH)>>(uint(s)%32))&1 != 0 {
		az = s
		goto N
	}
	goto M
O:
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(bI)>>(uint(t)%32))&1 != 0 {
		aA = t
		goto Q
	}
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto a
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = j + 8
	m.StepsLeft = b - 1
	aF = Fn8891(m, aD+20, Q, j+4, aE)
	a = m.M
	b = m.StepsLeft
	if aF == -1 {
		goto az
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bW = Fn8846(m, aD, aF, bT, -1, bU, bV, 0, c, f)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bL == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bM = Fn8856(m, c, aE, j+12, f)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bN {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bS = Fn8846(m, bM, bO, bP, -1, bQ, bR, 0, c, f)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
U:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = k + 8
	m.StepsLeft = b - 1
	aI = Fn8891(m, aG+20, R, k+4, aH)
	a = m.M
	b = m.StepsLeft
	if aI == -1 {
		goto aA
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	ca = Fn8846(m, aG, aI, b7, -1, b8, b9, 0, c, f)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bZ == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	b0 = Fn8856(m, c, aH, k+12, f)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < b1 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	b6 = Fn8846(m, b0, b2, b3, -1, b4, b5, 0, c, f)
	a = m.M
	b = m.StepsLeft
	goto b
as:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+136))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if a9&1 != 0 {
		goto aB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ba = base.I32_extend16_s(a9)
	if ba < 0 {
		goto aC
	}
	bb = ba >> 5
aD:
	bc = bb
aE:
	m.StepsLeft = b - 1
	cv = Fn8759(m, l3, 0, bc, V, 0, cs)
	a = m.M
	b = m.StepsLeft
	goto j
V:
	if c == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 0 {
		goto aF
	}
aG:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = 0
	if base.B2i32(S == aM)|base.B2i32(S == 25542640) == aM {
		goto aH
	}
aI:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = 0
	if base.B2i32(w == 25542640)|base.B2i32(w == aN)|base.B2i32(w == c+20) == aN {
		goto aJ
	}
aK:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	cc = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(cc != 19700503) != 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cd != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
i:
	goto at
aF:
	v = aK
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = cb - 1
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aL != 0 {
		v = aL
		goto aL
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto aK
W:
	x = ce
	goto X
Y:
	y = H + -58
	goto Z
aa:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(z) <= 127 {
		goto aM
	}
aN:
	aQ = 0
aO:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aQ)
	aR = d | 1
	aS = y + 2
	goto ab
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(cg)>>(uint(z)%32))&1 != 0 {
		aQ = z
		goto aO
	}
	goto aN
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(ch)>>(uint(C)%32))&1 != 0 {
		aU = C
		goto af
	}
	goto ae
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(ci)>>(uint(D)%32))&1 != 0 {
		aV = D
		goto ai
	}
	goto ah
aj:
	E = aY
	U = aZ
	goto l
ak:
	m.StepsLeft = b - 1
	cj = Fn8857(m, c, 25910223, d+136, d+140)
	a = m.M
	b = m.StepsLeft
	V = cj
	goto al
am:
	F = a1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)+64))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = ck - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if a2 != 0 {
		F = a2
		goto aP
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto ar
aB:
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ct)
	bc = 0
	goto aE
aC:
	bb = cu
	goto aD
}
func Fn10756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, az, aA, b, g, aB, B, aC, aD, h, aE, C, aF, aG, aH, D int32
	var i, E, j, k, F, aI, aJ, l, aK, G, aL, H, I, aM, aN, J int32
	var n, K, L, aO, aP, N, o, O, aQ, aR, p, aS, P, aT, Q, aU int32
	var aV, R, q, S, T, U, aW, aX, V, d, W, aY, aZ, r, a0, X int32
	var a1, Y, a2, a3, Z, s, aa, e, t, ab, ac, a4, ad, a5, a6, ae int32
	var af, ag, u, ah, ai, aj, a7, v, a8, a9, ba, bb, c int32
	var w, ak, bc, al, am, bd, x, an, ao, ap, be, y, aq, bf, ar, as int64
	var bg, z, at, au, av, bh int64
	var f, aw, ax, ay float64
	A = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 < az {
		c = A
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aA < l1 {
		c = A
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch g {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(g != 3)|base.B2i32(T != 1)|base.B2i32(U != 29) != 0 {
		d = U
		goto b
	}
	if l1&3 != 0 {
		goto k
	}
	aW = base.I32_rem_s(l1, int32(100))
	if aW != 0 {
		goto l
	}
	aX = base.I32_rem_s(l1, int32(400))
	if aX != 0 {
		goto m
	}
	V = 29
n:
	d = V
b:
	z = base.I64_extend_i32_s(l1) - 1
	at = z * 365
	if 0 < l1 {
		goto o
	}
	r = 0 - l1
	a0 = base.I32_div_u_s(r, int32(400))
	X = -1
	a1 = base.I32_div_u_s(r, int32(100))
	au = base.I64_extend_i32_s(1721422-int32(uint32(r)>>2)) + base.I64_extend_i32_s(a0^X) + at
	av = base.I64_extend_i32_s(a1 ^ X)
p:
	Y = 3
	if l1&Y != 0 {
		s = 0
		goto c
	}
	a2 = base.I32_rem_s(l1, int32(100))
	if a2 != 0 {
		s = 12
		goto c
	}
	a3 = base.I32_rem_s(l1, int32(400))
	if a3 != 0 {
		goto q
	}
	Z = 12
r:
	s = Z
c:
	aa = 1
	bh = int64(*(*int16)(unsafe.Add(a, uint32(s<<(uint(aa)%32)+T<<(uint(aa)%32))+uint32(_consts[95]))))
	e = base.B2i32(g == Y)
	f = base.F64_convert_i64_s(bh + (base.I64_extend_i32_s(d) + au - av) - 2440586)
d:
	t = base.I32_trunc_sat_f64_s(f)
	ab = t + 5
	if e != 0 {
		goto s
	}
	ac = 7
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = 7
	a5 = base.I32_div_u_s(ab, ad)
	a6 = base.I32_div_u_s(-6-t, ad)
	if -5 <= t {
		goto u
	}
	ae = a6 ^ -1
v:
	af = ae*-7 + ab
	if af != 0 {
		goto w
	}
	ag = 7
x:
	u = a4 - ag
	ah = 0
	if e != 0 {
		goto y
	}
	ai = base.B2i32(u < ah)
z:
	if ai != 0 {
		goto A
	}
	aj = 0
B:
	aw = base.F64_add(f, base.F64_convert_i32_s(aj+u))
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = base.F64_add(base.F64_mul(aw, float64(8.64e+07)), base.F64_convert_i32_s(a7))
	*(*float64)(unsafe.Add(a, uint32(l4))) = ax
	v = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if a9 == 2 {
		c = v
		goto a
	}
	ay = base.F64_sub(ax, base.F64_convert_i32_s(l2))
	*(*float64)(unsafe.Add(a, uint32(l4))) = ay
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if bb != 0 {
		c = v
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_sub(ay, base.F64_convert_i32_s(l3))
	c = v
a:
	return c
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < k {
		goto D
	}
	y = base.I64_extend_i32_s(l1) - 1
	aq = y * 365
	L = l1 & 3
	if L != 0 {
		o = 0
		goto e
	}
	aO = base.I32_rem_s(l1, int32(100))
	if aO != 0 {
		o = 12
		goto e
	}
	aP = base.I32_rem_s(l1, int32(400))
	if aP != 0 {
		goto E
	}
	N = 12
F:
	o = N
e:
	bf = int64(*(*int8)(unsafe.Add(a, uint32(o+j)+uint32(_consts[96]))))
	if 0 < l1 {
		goto G
	}
	p = 0 - l1
	aS = base.I32_div_u_s(p, int32(400))
	P = -1
	aT = base.I32_div_u_s(p, int32(100))
	ar = base.I64_extend_i32_s(1721422-int32(uint32(p)>>2)) + base.I64_extend_i32_s(aS^P) + aq
	as = base.I64_extend_i32_s(aT ^ P)
H:
	Q = 7
	if L != 0 {
		q = 0
		goto f
	}
	aU = base.I32_rem_s(l1, int32(100))
	if aU != 0 {
		q = 12
		goto f
	}
	aV = base.I32_rem_s(l1, int32(400))
	if aV != 0 {
		goto I
	}
	R = 12
J:
	q = R
f:
	S = 1
	bg = int64(*(*int16)(unsafe.Add(a, uint32(q<<(uint(S)%32)+j<<(uint(S)%32))+uint32(_consts[95]))))
	e = 1
	f = base.F64_add(base.F64_convert_i32_s(k*Q+Q), base.F64_convert_i64_s(bg+(ar+bf-as)-2440586))
	goto d
i:
	w = base.I64_extend_i32_s(l1) - 1
	ak = w * 365
	bc = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < l1 {
		goto K
	}
	h = 0 - l1
	aE = base.I32_div_u_s(h, int32(400))
	C = -1
	aF = base.I32_div_u_s(h, int32(100))
	al = base.I64_extend_i32_s(1721422-int32(uint32(h)>>2)) + base.I64_extend_i32_s(aE^C) + ak
	am = base.I64_extend_i32_s(aF ^ C)
L:
	if l1&3 != 0 {
		i = 0
		goto g
	}
	aG = base.I32_rem_s(l1, int32(100))
	if aG != 0 {
		i = 12
		goto g
	}
	aH = base.I32_rem_s(l1, int32(400))
	if aH != 0 {
		goto M
	}
	D = 12
N:
	i = D
g:
	E = 1
	bd = int64(*(*int16)(unsafe.Add(a, uint32(i<<(uint(E)%32)+aB<<(uint(E)%32))+uint32(_consts[95]))))
	aw = base.F64_convert_i64_s(bd + (al + bc - am) - 2440586)
	goto C
K:
	B = base.I32_wrap_i64(w)
	aC = base.I32_div_u_s(B, int32(400))
	aD = base.I32_div_u_s(B, int32(100))
	al = base.I64_extend_i32_u(aC) + (ak + int64(uint64(w)>>2)&1073741823) + 1721423
	am = base.I64_extend_i32_u(aD)
	goto L
M:
	D = 0
	goto N
D:
	x = base.I64_extend_i32_s(l1) - 1
	an = x * 365
	if 0 < l1 {
		goto O
	}
	l = 0 - l1
	aK = base.I32_div_u_s(l, int32(400))
	G = -1
	aL = base.I32_div_u_s(l, int32(100))
	ao = base.I64_extend_i32_s(1721422-int32(uint32(l)>>2)) + base.I64_extend_i32_s(aK^G) + an
	ap = base.I64_extend_i32_s(aL ^ G)
P:
	H = 0
	I = 7
	if l1&3 != 0 {
		n = H
		goto h
	}
	aM = base.I32_rem_s(l1, int32(100))
	if aM != 0 {
		n = 12
		goto h
	}
	aN = base.I32_rem_s(l1, int32(400))
	if aN != 0 {
		goto Q
	}
	J = 12
R:
	n = J
h:
	K = 1
	be = int64(*(*int16)(unsafe.Add(a, uint32(n<<(uint(K)%32)+j<<(uint(K)%32))+uint32(_consts[95]))))
	e = H
	f = base.F64_add(base.F64_convert_i32_u(k*I-I), base.F64_convert_i64_s(be+(ao-ap)-2440585))
	goto d
O:
	F = base.I32_wrap_i64(x)
	aI = base.I32_div_u_s(F, int32(400))
	aJ = base.I32_div_u_s(F, int32(100))
	ao = base.I64_extend_i32_u(aI) + (an + int64(uint64(x)>>2)&1073741823) + 1721423
	ap = base.I64_extend_i32_u(aJ)
	goto P
Q:
	J = 0
	goto R
E:
	N = 0
	goto F
G:
	O = base.I32_wrap_i64(y)
	aQ = base.I32_div_u_s(O, int32(400))
	aR = base.I32_div_u_s(O, int32(100))
	ar = base.I64_extend_i32_u(aQ) + (aq + int64(uint64(y)>>2)&1073741823) + 1721423
	as = base.I64_extend_i32_u(aR)
	goto H
I:
	R = 0
	goto J
k:
	d = 28
	goto b
l:
	d = 29
	goto b
m:
	V = 28
	goto n
o:
	W = base.I32_wrap_i64(z)
	aY = base.I32_div_u_s(W, int32(400))
	aZ = base.I32_div_u_s(W, int32(100))
	au = base.I64_extend_i32_u(aY) + (at + int64(uint64(z)>>2)&1073741823) + 1721423
	av = base.I64_extend_i32_u(aZ)
	goto p
q:
	Z = 0
	goto r
s:
	ac = -7
	goto t
u:
	ae = a5
	goto v
w:
	ag = af
	goto x
y:
	ai = base.B2i32(ah < u)
	goto z
A:
	aj = ac
	goto B
}
func Fn10808(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, dK, c, b1, dL, p, ak, f, q, L, al, g, dM, b2, b3, dN int32
	var h, am, y, b4, dO, b5, dP, dQ, an, dR, dS, dT, dU, dV, b6, b7 int32
	var dW, dX, dY, dZ, b8, d0, d1, d, r, N, ao, i, d2, b9, ca, d3 int32
	var j, ap, z, cb, d4, cc, d5, d6, aq, d7, d8, d9, ea, eb, cd, ce int32
	var ec, ed, ee, ef, cf, eg, eh, e, s, O, ar, k, ei, cg, ch, ej int32
	var l, as, A, ci, ek, cj, el, em, at, en, eo, ep, eq, er, ck, cl int32
	var es, et, eu, ev, cm, ew, ex, ey, cn, ez, au, av, co, aw, ax, cp int32
	var ay, P, az, cq, aA, cr, cs, aB, aC, aD, Q, ct, aE, aF, cu, cv int32
	var aG, cw, cx, aH, aI, aJ, R, cy, aK, aL, cz, cA, aM, cB, cC, aN int32
	var aO, aP, S, cD, aQ, aR, cE, cF, cG, T, aS, aT, eA, aU, aV, u int32
	var aW, aX, B, cH, eB, eC, aY, cI, aZ, a0, a1, U, cJ, a2, a3, cK int32
	var C, v, a4, n, eD, a5, D, cL, eE, cM, eF, eG, a6, eH, eI, eJ int32
	var eK, eL, cN, cO, eM, eN, eO, eP, cP, eQ, eR, eS, V, cQ, eT, cR int32
	var W, cS, E, F, cT, w, a7, cU, a8, cV, cW, a9, ba, bb, X, cX int32
	var bc, bd, cY, cZ, be, c0, c1, bf, bg, bh, Y, c2, bi, bj, c3, c4 int32
	var bk, c5, c6, bl, bm, bn, Z, c7, bo, bp, aa, c8, eU, bq, br, ab int32
	var eV, bs, bt, G, c9, da, bu, db, bv, bw, bx, ac, dc, by, bz, eW int32
	var dd, H, x, bA, o, eX, bB, I, de, eY, df, eZ, e0, bC, e1, e2 int32
	var e3, e4, e5, dg, dh, e6, e7, e8, e9, di, fa, fb, bD, dj, dk, dl int32
	var dm, fc, dn, ad, bE, bF, fd, ae, bG, do, dp, bH, dq, dr, bI, bJ int32
	var bK, af, ds, bL, bM, dt, fe, du, dv, bN, dw, dx, bO, bP, bQ, ag int32
	var dy, bR, bS, dz, ff, dA, dB, bT, dC, dD, bU, bV, bW, ah, dE, bX int32
	var bY, dF, fg, J, fh, bZ, b0, dG, fi, K, t, fj, dH, fk, dI, fl int32
	var dJ, ai int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dR, dU, d7, ea, en, eq, eA, eH, eK, eU, eV, e1, e4, fh
	aj = 0
	dK = m.G0
	c = dK - 192
	m.G0 = c
	b1 = -1
	dL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aj < dL {
		ai = b1
		goto h
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	ak = 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 21
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 77
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = c + 133
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(p)
	f = c + 12
	q = base.I32_wrap_i64(l1)
	L = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	al = m.G0
	g = al + -64
	m.G0 = g
	dM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < dM {
		goto a
	}
	b2 = 0
	if q|base.B2i32(L == b2) != 0 {
		goto I
	}
	b3 = b2
J:
	if b3 == 0 {
		goto K
	}
	if L < 0 {
		goto L
	}
	h = L
M:
	if h <= 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+52))
	b4 = am + y
	if b4 == q {
		goto N
	}
	if base.B2i32(uint32(q) < uint32(am))|base.B2i32(uint32(b4) <= uint32(q)) != 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h < dQ-y {
		goto k
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al + -47
	m.StepsLeft = b - 1
	dR = Fn8440(m, al+-56, q, h, l4)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	dU = Fn8440(m, f, dS, dT, l4)
	a = m.M
	b = m.StepsLeft
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if dV == an {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b6 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g - -64
	d = c + 68
	r = base.I32_wrap_i64(l2)
	N = base.I32_wrap_i64(int64(uint64(l2) >> 32))
	ao = m.G0
	i = ao + -64
	m.G0 = i
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < d2 {
		goto b
	}
	b9 = 0
	if r|base.B2i32(N == b9) != 0 {
		goto O
	}
	ca = b9
P:
	if ca == 0 {
		goto Q
	}
	if N < 0 {
		goto R
	}
	j = N
S:
	if j <= 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cb = ap + z
	if cb == r {
		goto T
	}
	if base.B2i32(uint32(r) < uint32(ap))|base.B2i32(uint32(cb) <= uint32(r)) != 0 {
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j < d6-z {
		goto l
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ao + -47
	m.StepsLeft = b - 1
	d7 = Fn8440(m, ao+-56, r, j, l4)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	ea = Fn8440(m, d, d8, d9, l4)
	a = m.M
	b = m.StepsLeft
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eb == aq {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = i - -64
	e = c + 124
	s = base.I32_wrap_i64(l3)
	O = base.I32_wrap_i64(int64(uint64(l3) >> 32))
	ar = m.G0
	k = ar + -64
	m.G0 = k
	ei = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ei {
		goto c
	}
	cg = 0
	if s|base.B2i32(O == cg) != 0 {
		goto U
	}
	ch = cg
V:
	if ch == 0 {
		goto W
	}
	if O < 0 {
		goto X
	}
	l = O
Y:
	if l <= 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ci = as + A
	if ci == s {
		goto Z
	}
	if base.B2i32(uint32(s) < uint32(as))|base.B2i32(uint32(ci) <= uint32(s)) != 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l < em-A {
		goto m
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ar + -47
	m.StepsLeft = b - 1
	en = Fn8440(m, ar+-56, s, l, l4)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+60))
	m.StepsLeft = b - 1
	eq = Fn8440(m, e, eo, ep, l4)
	a = m.M
	b = m.StepsLeft
	er = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if er == at {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ck == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = k - -64
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = -1
	ey = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ey {
		t = b1
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cn <= 0 {
		K = 1
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c)+124))
	av = *(*int32)(unsafe.Add(a, uint32(c)+68))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	ax = cn
	cp = aj
	ay = aj
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(uint32(aw+ax) >> 1)
	az = *(*int32)(unsafe.Add(a, uint32(ez+P<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if base.B2i32(aA == 0)|base.B2i32(aA != cr) != 0 {
		aE = aA
		aF = cr
		goto n
	}
	cs = 1
	aB = cq + cs
	aC = co + cs
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if Q == 0 {
		aE = Q
		aF = aD
		goto n
	}
	ct = 1
	if Q == aD {
		aB = aB + ct
		aC = aC + ct
		goto ab
	}
	aE = Q
	aF = aD
n:
	cu = aE - aF
	if cu == 0 {
		goto ac
	}
	T = cu
	aS = cp
	aT = ay
ad:
	eA = base.B2i32(T < 0)
	if T < 0 {
		goto ae
	}
	aU = aw
af:
	if T < 0 {
		goto ag
	}
	aV = P
ah:
	if aU < aV {
		aw = aU
		ax = aV
		cp = aS
		ay = aT
		goto aa
	}
	if aS == 0 {
		K = 1
		goto g
	}
	if aT != 0 {
		G = au
		goto o
	}
	u = av
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aX = aW
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX <= 0 {
		goto q
	}
	B = aX - 1
	cH = B + u
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if eB != 45 {
		aX = B
		goto ai
	}
	if B == 0 {
		goto q
	}
	if aW < B+1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = B
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(eC)
r:
	eS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eS {
		goto aj
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cQ <= 0 {
		u = V
		goto p
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cR = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = cR
	F = cQ
	cT = cR
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(uint32(E+F) >> 1)
	a7 = *(*int32)(unsafe.Add(a, uint32(eT+w<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if base.B2i32(a8 == 0)|base.B2i32(a8 != cV) != 0 {
		bc = a8
		bd = cV
		goto t
	}
	cW = 1
	a9 = cU + cW
	ba = cS + cW
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if X == 0 {
		bc = X
		bd = bb
		goto t
	}
	cX = 1
	if X == bb {
		a9 = a9 + cX
		ba = ba + cX
		goto ak
	}
	bc = X
	bd = bb
t:
	cY = bc - bd
	if cY != 0 {
		ab = cY
		goto u
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(be == 0)|base.B2i32(be != c0) != 0 {
		bi = be
		bj = c0
		goto v
	}
	c1 = 1
	bf = cZ + c1
	bg = V + c1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if Y == 0 {
		bi = Y
		bj = bh
		goto v
	}
	c2 = 1
	if Y == bh {
		bf = bf + c2
		bg = bg + c2
		goto al
	}
	bi = Y
	bj = bh
v:
	c3 = bi - bj
	if c3 != 0 {
		ab = c3
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a7)+116))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(bk == 0)|base.B2i32(bk != c5) != 0 {
		bo = bk
		bp = c5
		goto w
	}
	c6 = 1
	bl = c4 + c6
	bm = W + c6
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if Z == 0 {
		bo = Z
		bp = bn
		goto w
	}
	c7 = 1
	if Z == bn {
		bl = bl + c7
		bm = bm + c7
		goto am
	}
	bo = Z
	bp = bn
w:
	aa = bo - bp
	if aa == 0 {
		t = w
		goto f
	}
	c8 = 1
	eU = base.B2i32(aa < 0)
	if aa < 0 {
		goto an
	}
	bq = E
ao:
	if aa < 0 {
		goto ap
	}
	br = w
aq:
	if bq < br {
		E = bq
		F = br
		cT = c8
		goto s
	}
	G = W
o:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+189)) = uint8(c9)
	da = 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	db = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if base.B2i32(bu == c9)|base.B2i32(bu != db) != 0 {
		by = bu
		bz = db
		goto x
	}
	bv = G + 1
	bw = 8578619
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if ac == 0 {
		by = ac
		bz = bx
		goto x
	}
	dc = 1
	if ac == bx {
		bv = bv + dc
		bw = bw + dc
		goto ar
	}
	by = ac
	bz = bx
x:
	if by-bz == 0 {
		K = da
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if 0 < eW {
		goto as
	}
at:
	H = 8578618
	x = 3
	bA = m.G0
	o = bA + -64
	m.G0 = o
	eX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eX {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+52))
	de = bB + I
	if de == H {
		goto au
	}
	if base.B2i32(uint32(H) < uint32(bB))|base.B2i32(uint32(de) <= uint32(H)) != 0 {
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x < e0-I {
		goto y
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = bC
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bA + -47
	m.StepsLeft = b - 1
	e1 = Fn8440(m, bA+-56, H, x, l4)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+60))
	m.StepsLeft = b - 1
	e4 = Fn8440(m, e, e2, e3, l4)
	a = m.M
	b = m.StepsLeft
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if e5 == bC {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dg == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = o - -64
	bD = c + 8
	dj = c + 191
	dk = c + 190
	dl = c + 189
	dm = 0
	fc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dm < fc {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(ad)
	if dn <= ad {
		goto i
	}
	bE = dn
	bF = dm
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = int32(uint32(bE+bF) >> 1)
	bG = *(*int32)(unsafe.Add(a, uint32(fd+ae<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if base.B2i32(bH == 0)|base.B2i32(bH != dq) != 0 {
		bL = bH
		bM = dq
		goto z
	}
	dr = 1
	bI = do + dr
	bJ = dp + dr
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if af == 0 {
		bL = af
		bM = bK
		goto z
	}
	ds = 1
	if af == bK {
		bI = bI + ds
		bJ = bJ + ds
		goto aw
	}
	bL = af
	bM = bK
z:
	dt = bL - bM
	if dt != 0 {
		J = dt
		goto j
	}
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(fe)
	du = *(*int32)(unsafe.Add(a, uint32(bG)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)+60))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if base.B2i32(bN == 0)|base.B2i32(bN != dw) != 0 {
		bR = bN
		bS = dw
		goto A
	}
	dx = 1
	bO = du + dx
	bP = dv + dx
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if ag == 0 {
		bR = ag
		bS = bQ
		goto A
	}
	dy = 1
	if ag == bQ {
		bO = bO + dy
		bP = bP + dy
		goto ax
	}
	bR = ag
	bS = bQ
A:
	dz = bR - bS
	if dz != 0 {
		J = dz
		goto j
	}
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ff)
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	dB = *(*int32)(unsafe.Add(a, uint32(bD)+116))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if base.B2i32(bT == 0)|base.B2i32(bT != dC) != 0 {
		bX = bT
		bY = dC
		goto B
	}
	dD = 1
	bU = dA + dD
	bV = dB + dD
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ah == 0 {
		bX = ah
		bY = bW
		goto B
	}
	dE = 1
	if ah == bW {
		bU = bU + dE
		bV = bV + dE
		goto ay
	}
	bX = ah
	bY = bW
B:
	dF = bX - bY
	if dF != 0 {
		J = dF
		goto j
	}
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(fg)
	dG = ae
az:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+189)))
	if fi != 0 {
		t = dG
		goto f
	}
	K = da
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
aj:
	t = -1
f:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if fj == 0 {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if dH == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
C:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if fk == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if dI == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
D:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if fl == 0 {
		ai = t
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dJ == 25542640 {
		ai = t
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	ai = t
h:
	m.G0 = c + 192
	m.StepsLeft = b
	return ai
I:
	b3 = base.B2i32(-1 <= L)
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
L:
	m.StepsLeft = b - 1
	dN = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	h = dN
	goto M
N:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(dO-y <= h) {
		b5 = h + y
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = b5
		dP = 0
		*(*uint8)(unsafe.Add(a, uint32(b5+am))) = uint8(dP)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto a
k:
	b7 = 0
	m.StepsLeft = b - 1
	dW = Fn8438(m, f, h+y+1, b7, l4)
	a = m.M
	b = m.StepsLeft
	if dW == b7 {
		goto a
	}
	if h != 0 {
		goto aA
	}
aB:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	b8 = dZ + h
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = b8
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d0+b8))) = uint8(d1)
	goto a
aA:
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, dX+dY, q, h)
	goto aB
O:
	ca = base.B2i32(-1 <= N)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
R:
	m.StepsLeft = b - 1
	d3 = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	j = d3
	goto S
T:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(d4-z <= j) {
		cc = j + z
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = cc
		d5 = 0
		*(*uint8)(unsafe.Add(a, uint32(cc+ap))) = uint8(d5)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto b
l:
	ce = 0
	m.StepsLeft = b - 1
	ec = Fn8438(m, d, j+z+1, ce, l4)
	a = m.M
	b = m.StepsLeft
	if ec == ce {
		goto b
	}
	if j != 0 {
		goto aC
	}
aD:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cf = ef + j
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cf
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(eg+cf))) = uint8(eh)
	goto b
aC:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, ed+ee, r, j)
	goto aD
U:
	ch = base.B2i32(-1 <= O)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
X:
	m.StepsLeft = b - 1
	ej = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	l = ej
	goto Y
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(ek-A <= l) {
		cj = l + A
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = cj
		el = 0
		*(*uint8)(unsafe.Add(a, uint32(cj+as))) = uint8(el)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto c
m:
	cl = 0
	m.StepsLeft = b - 1
	es = Fn8438(m, e, l+A+1, cl, l4)
	a = m.M
	b = m.StepsLeft
	if es == cl {
		goto c
	}
	if l != 0 {
		goto aE
	}
aF:
	ev = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cm = ev + l
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cm
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(ew+cm))) = uint8(ex)
	goto c
aE:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, et+eu, s, l)
	goto aF
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(az)+60))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(aG == 0)|base.B2i32(aG != cw) != 0 {
		aK = aG
		aL = cw
		goto E
	}
	cx = 1
	aH = cv + cx
	aI = av + cx
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if R == 0 {
		aK = R
		aL = aJ
		goto E
	}
	cy = 1
	if R == aJ {
		aH = aH + cy
		aI = aI + cy
		goto aG
	}
	aK = R
	aL = aJ
E:
	cz = aK - aL
	if cz == 0 {
		goto aH
	}
	cF = cz
	cG = ay
aI:
	T = cF
	aS = 1
	aT = cG
	goto ad
aH:
	cA = *(*int32)(unsafe.Add(a, uint32(az)+116))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(aM == 0)|base.B2i32(aM != cB) != 0 {
		aQ = aM
		aR = cB
		goto F
	}
	cC = 1
	aN = cA + cC
	aO = au + cC
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if S == 0 {
		aQ = S
		aR = aP
		goto F
	}
	cD = 1
	if S == aP {
		aN = aN + cD
		aO = aO + cD
		goto aJ
	}
	aQ = S
	aR = aP
F:
	cE = aQ - aR
	if cE == 0 {
		t = P
		goto f
	}
	cF = cE
	cG = 1
	goto aI
ae:
	aU = P + 1
	goto af
ag:
	aV = ax
	goto ah
aK:
	G = W
	goto o
q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if base.B2i32(aY == 0)|base.B2i32(aY != cI) != 0 {
		a2 = aY
		a3 = cI
		goto G
	}
	aZ = u + 1
	a0 = 8421926
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if U == 0 {
		a2 = U
		a3 = a1
		goto G
	}
	cJ = 1
	if U == a1 {
		aZ = aZ + cJ
		a0 = a0 + cJ
		goto aL
	}
	a2 = U
	a3 = a1
G:
	if a2-a3 == 0 {
		goto aM
	}
	if 0 < aW {
		goto aN
	}
aO:
	C = 8421925
	v = 7
	a4 = m.G0
	n = a4 + -64
	m.G0 = n
	eD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eD {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cL = a5 + D
	if cL == C {
		goto aP
	}
	if base.B2i32(uint32(C) < uint32(a5))|base.B2i32(uint32(cL) <= uint32(C)) != 0 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v < eG-D {
		goto H
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a4 + -47
	m.StepsLeft = b - 1
	eH = Fn8440(m, a4+-56, C, v, l4)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+60))
	m.StepsLeft = b - 1
	eK = Fn8440(m, d, eI, eJ, l4)
	a = m.M
	b = m.StepsLeft
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if eL == a6 {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cN == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = n - -64
	goto r
aM:
	K = 2
	goto g
aN:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cK
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cK)
	goto aO
aP:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(eE-D <= v) {
		cM = v + D
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = cM
		eF = 0
		*(*uint8)(unsafe.Add(a, uint32(cM+a5))) = uint8(eF)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto e
H:
	cO = 0
	m.StepsLeft = b - 1
	eM = Fn8438(m, d, D+8, cO, l4)
	a = m.M
	b = m.StepsLeft
	if eM == cO {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, eN+eO, C, v)
	eP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cP = eP + v
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cP
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ+cP))) = uint8(eR)
	goto e
aQ:
	if cT == 0 {
		u = V
		goto p
	}
	goto aK
u:
	eV = base.B2i32(ab < 0)
	if ab < 0 {
		goto aR
	}
	bs = E
aS:
	if ab < 0 {
		goto aT
	}
	bt = w
aU:
	if bs < bt {
		E = bs
		F = bt
		goto s
	}
	goto aQ
an:
	bq = w + c8
	goto ao
ap:
	br = F
	goto aq
aR:
	bs = w + 1
	goto aS
aT:
	bt = F
	goto aU
as:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = dd
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dd)
	goto at
au:
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(eY-I <= x) {
		df = x + I
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = df
		eZ = 0
		*(*uint8)(unsafe.Add(a, uint32(df+bB))) = uint8(eZ)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto d
y:
	dh = 0
	m.StepsLeft = b - 1
	e6 = Fn8438(m, e, I+4, dh, l4)
	a = m.M
	b = m.StepsLeft
	if e6 == dh {
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, e7+e8, H, x)
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	di = e9 + x
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = di
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(fa+di))) = uint8(fb)
	goto d
i:
	dG = -1
	goto az
j:
	fh = base.B2i32(J < 0)
	if J < 0 {
		goto aV
	}
	bZ = bF
aW:
	if J < 0 {
		goto aX
	}
	b0 = ae
aY:
	if bZ < b0 {
		bE = b0
		bF = bZ
		goto av
	}
	goto i
aV:
	bZ = ae + 1
	goto aW
aX:
	b0 = bE
	goto aY
}
