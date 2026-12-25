//go:build !arm64 && !amd64

package p99

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p98"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, ac, aJ, bl, bm, bn, bo, aK, bp, bq, br, aL, aM int64
	var y, i, aN, aO, aP, z, bs, O, bt, bu, ad, ae, bv, bw, aQ, E int32
	var bx, f, by, bz, bA, bB, bC, bD, F, aR, aS, bE, bF, j, bG, d int32
	var g, bH, aT, bI, aU, P, aV, bJ, Q, aW, bK, bL, af, G, bM, bN int32
	var A, bO, bP, bQ, bR, bS, bT, bU, k, B, l, bV, bW, aX, bX, aY int32
	var bY, ag, aZ, bZ, b0, a0, c, a1, b1, n, b2, ah, b3, H, b4, R int32
	var b5, o, p, b6, ai, aj, b7, b8, b9, S, a2, ca, cb, ak, I, cc int32
	var cd, C, ce, cf, cg, ch, ci, cj, ck, cl, cm, a3, cn, T, co, cp int32
	var a4, al, cq, U, V, cr, cs, ct, W, cu, cv, am, cw, an, cx, cy int32
	var cz, ao, D, ap, cA, cB, cC, a5, a6, a7, a8, a9, aq, cD, ar, cE int32
	var J, cF, X, cG, q, r, cH, as, at, cI, cJ, cK, au, cL, K, cM int32
	var Y, cN, s, t, cO, av, aw, cP, cQ, cR, cS, ax, cT, L, cU, Z int32
	var cV, u, v, cW, ay, az, cX, cY, cZ, aA, c0, c1, aB, c2, N, c3 int32
	var aa, c4, w, x, c5, aC, aD, c6, c7, c8, c9, da, db, dc, aE, aF int32
	var aG, dd, ba, de, df, dg, bb, h, e, dh, di, dj, dk, dl, bc, bd int32
	var dm, be, bf, dn, ab, do, bg, dp, bh, dq, dr, aH, bi, bj, bk, ds int32
	var dt int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn, bx, bM, bN, bO, bP, bQ, b4, cc, cd, ce, cf, cg, cF, cM, cU
	_, _ = c3, do
	aI = 0
	y = m.G0
	i = y + -64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l0
	aN = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = aN
	aO = l0
	aP = aN
	ac = aI
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aP) <= uint32(aO) {
		goto b
	}
	z = y + -16
	bs = m.G0
	O = bs - 16
	m.G0 = O
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(bu) <= uint32(bt) {
		ae = 0
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn33(m, z, O+8)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		ae = ad
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(O)+8))
	bl = int64(uint64(aJ) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(z)+8)) = uint32(bl)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = base.I32_wrap_i64(aJ) & 7
	ae = ad
c:
	m.G0 = O + 16
	if ae == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if bv == 1 {
		goto m
	}
	f = y + -16
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch by {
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
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = bD
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	aR = F
r:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aS) < uint32(aR) {
		goto s
	}
t:
	aK = ac
u:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aO = bF
	aP = bE
	ac = aK
	goto l
v:
	j = y + -28
	bG = m.G0
	d = bG - 96
	m.G0 = d
	g = base.I32_wrap_i64(ac)
	if g != 0 {
		goto w
	}
x:
	aT = 8393617
	m.StepsLeft = b - 1
	bI = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, j, aT, bI)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 96
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	h = y + -40
	e = y + -52
	dh = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if bb <= dh {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn618(m, e, dj, dk)
	a = m.M
	b = m.StepsLeft
z:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bc < 0 {
		goto A
	}
	bd = bc
B:
	if bd != 0 {
		goto C
	}
D:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if dq < 0 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bi == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aL = base.I64_extend_i32_u(bi) | base.I64_extend_i32_u(aH)<<32
H:
	aM = aL
I:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk != 0 {
		goto J
	}
K:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if ds < 0 {
		goto L
	}
M:
	m.G0 = i - -64
	m.StepsLeft = b
	return aM
b:
	goto v
m:
	bw = m.G0
	aQ = 16
	E = bw - aQ
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	m.StepsLeft = b - 1
	bx = Fn33(m, z, E+8)
	a = m.M
	b = m.StepsLeft
	bm = *(*int64)(unsafe.Add(a, uint32(E)+8))
	m.G0 = E + aQ
	aK = bm
	goto u
q:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	F = bC + 4
	goto a
p:
	m.StepsLeft = b - 1
	bo = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	F = bB + base.I32_wrap_i64(bo)
	goto a
o:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	F = bA + 8
	goto a
n:
	m.StepsLeft = b - 1
	bn = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = bz
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	goto t
N:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if aU == 0 {
		goto O
	}
	k = d + 72
	*(*int32)(unsafe.Add(a, uint32(k))) = 8637808
	B = d + 84
	l = aU + 16
	bV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bW
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if aX == 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4
e:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 56
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag + aZ
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = d + 76
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = 0
	a0 = d + aZ
	c = d + 60
	a1 = 8539854
	m.StepsLeft = b - 1
	b1 = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, c, a1, b1)
	a = m.M
	b = m.StepsLeft
	n = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(b2) <= uint32(n) {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(a3) <= uint32(n) {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = *(*int32)(unsafe.Add(a, uint32(cp+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a4
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al + 12
	cq = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cq
	U = d + 40
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	cr = *(*int32)(unsafe.Add(a, uint32(V)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(a4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	W = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(W)+792))
	*(*int32)(unsafe.Add(a, uint32(W)+792)) = cu + 1
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = W
	cv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+84)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am + 52
	cw = *(*int32)(unsafe.Add(a, uint32(am)+52))
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cw
	an = *(*int32)(unsafe.Add(a, uint32(a0)))
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == 25380976 {
		goto T
	}
	ao = an
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	D = Fn5120(m, ao)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto V
	}
W:
	ap = 0
	if D == ap {
		aq = ap
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC != 25380976 {
		aq = ap
		goto f
	}
	a5 = D
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	a7 = 1
	a8 = 2
	if a6&a8 != 0 {
		goto Y
	}
	a9 = a8
Z:
	aq = (0 - a6&a7) & a9
f:
	if aq == 2 {
		goto aa
	}
ab:
	if n != 0 {
		goto ac
	}
ad:
	au = 8573391
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	cM = base.B2i32(K < 0)
	if K < 0 {
		goto ae
	}
	Y = 10
af:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K < 0 {
		goto ag
	}
	s = K
ah:
	m.StepsLeft = b - 1
	t = Fn1018(m, au)
	a = m.M
	b = m.StepsLeft
	if uint32(Y-s) < uint32(t) {
		goto ai
	}
	if t != 0 {
		goto aj
	}
g:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn90(m, cS, d+32, c)
	a = m.M
	b = m.StepsLeft
	ax = 8573487
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	cU = base.B2i32(L < 0)
	if L < 0 {
		goto ak
	}
	Z = 10
al:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L < 0 {
		goto am
	}
	u = L
an:
	m.StepsLeft = b - 1
	v = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	if uint32(Z-u) < uint32(v) {
		goto ao
	}
	if v != 0 {
		goto ap
	}
h:
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bq | -498216206336
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 52
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	*(*int32)(unsafe.Add(a, uint32(aA)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn90(m, c1, d+16, c)
	a = m.M
	b = m.StepsLeft
	aB = 8393935
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	c3 = base.B2i32(N < 0)
	if N < 0 {
		goto aq
	}
	aa = 10
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N < 0 {
		goto as
	}
	w = N
at:
	m.StepsLeft = b - 1
	x = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	if uint32(aa-w) < uint32(x) {
		goto au
	}
	if x != 0 {
		goto av
	}
i:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = aG
	if aG != 0 {
		goto aw
	}
	ba = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(aE)+84)) = ba
	if aF != 0 {
		goto ay
	}
az:
	df = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	n = n + 1
	goto Q
w:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if bH != 0 {
		goto N
	}
	goto x
O:
	P = d + 72
	aV = 8539699
	m.StepsLeft = b - 1
	bJ = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, P, aV, bJ)
	a = m.M
	b = m.StepsLeft
	Q = d + 24
	aW = 8637602
	m.StepsLeft = b - 1
	bK = Fn1018(m, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, Q, aW, bK)
	a = m.M
	b = m.StepsLeft
	bL = m.G0
	af = bL - 16
	m.G0 = af
	m.StepsLeft = b - 1
	G = Fn40(m, j, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bM = Fn612(m, G, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bN = Fn612(m, G, 8582551)
	a = m.M
	b = m.StepsLeft
	A = af + 4
	m.StepsLeft = b - 1
	Fn85(m, A, 8415160, P, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, G, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bO = Fn610(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, A, 8455847, Q, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, G, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bP = Fn610(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bQ = Fn612(m, G, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + 16
	bR = int32(*(*int8)(unsafe.Add(a, uint32(Q)+11)))
	if bR < 0 {
		goto aA
	}
aB:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(P)+11)))
	if bT < 0 {
		goto aC
	}
aD:
	goto d
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	goto aD
P:
	*(*int32)(unsafe.Add(a, uint32(B))) = 4
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = bX << 2
	if aY == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, int32(4), bY, aY)
	goto e
R:
	ah = 8539784
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	b4 = base.B2i32(H < 0)
	if H < 0 {
		goto aE
	}
	R = 10
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H < 0 {
		goto aG
	}
	o = H
aH:
	m.StepsLeft = b - 1
	p = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	if uint32(R-o) < uint32(p) {
		goto aI
	}
	if p != 0 {
		goto aJ
	}
j:
	S = d + 24
	a2 = 8637602
	m.StepsLeft = b - 1
	ca = Fn1018(m, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, S, a2, ca)
	a = m.M
	b = m.StepsLeft
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	I = Fn40(m, j, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cc = Fn612(m, I, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cd = Fn612(m, I, 8582551)
	a = m.M
	b = m.StepsLeft
	C = ak + 4
	m.StepsLeft = b - 1
	Fn85(m, C, 8415160, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, I, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ce = Fn610(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, C, 8455847, S, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, I, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cf = Fn610(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn612(m, I, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + 16
	ch = int32(*(*int8)(unsafe.Add(a, uint32(S)+11)))
	if ch < 0 {
		goto aK
	}
aL:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if cj < 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8637808
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	m.StepsLeft = b - 1
	Fn120(m, d+84)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	R = b3&2147483647 - 1
	goto aF
aG:
	o = b5
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn613(m, c, R, p+o-R, o, o, p, ah)
	a = m.M
	b = m.StepsLeft
	goto j
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if H < 0 {
		goto aO
	}
	ai = c
aP:
	if p != 0 {
		goto aQ
	}
aR:
	aj = p + o
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if b7 < 0 {
		goto aS
	}
	b8 = aj & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(b8)
aT:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+ai))) = uint8(b9)
	goto j
aO:
	ai = b6
	goto aP
aQ:
	base.MemoryCopy(m, ai+o, ah, p)
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	goto aT
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto aN
S:
	cn = m.G0
	T = cn - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	m.StepsLeft = b - 1
	co = Fn10873(m, 8584077, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = co
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a5 = an
	goto X
V:
	if D != ao {
		ao = D
		goto U
	}
	goto W
Y:
	a9 = a7
	goto Z
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(a0)))
	bp = *(*int64)(unsafe.Add(a, uint32(cD+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bp
	goto ab
ac:
	ar = 8582551
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	cF = base.B2i32(J < 0)
	if J < 0 {
		goto aU
	}
	X = 10
aV:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J < 0 {
		goto aW
	}
	q = J
aX:
	m.StepsLeft = b - 1
	r = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	if uint32(X-q) < uint32(r) {
		goto aY
	}
	if r != 0 {
		goto aZ
	}
k:
	goto ad
aU:
	X = cE&2147483647 - 1
	goto aV
aW:
	q = cG
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn613(m, c, X, r+q-X, q, q, r, ar)
	a = m.M
	b = m.StepsLeft
	goto k
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if J < 0 {
		goto a0
	}
	as = c
a1:
	if r != 0 {
		goto a2
	}
a3:
	at = r + q
	cI = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if cI < 0 {
		goto a4
	}
	cJ = at & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(cJ)
a5:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(at+as))) = uint8(cK)
	goto k
a0:
	as = cH
	goto a1
a2:
	base.MemoryCopy(m, as+q, ar, r)
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	goto a5
ae:
	Y = cL&2147483647 - 1
	goto af
ag:
	s = cN
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn613(m, c, Y, t+s-Y, s, s, t, au)
	a = m.M
	b = m.StepsLeft
	goto g
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if K < 0 {
		goto a6
	}
	av = c
a7:
	if t != 0 {
		goto a8
	}
a9:
	aw = t + s
	cP = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if cP < 0 {
		goto ba
	}
	cQ = aw & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(cQ)
bb:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+av))) = uint8(cR)
	goto g
a6:
	av = cO
	goto a7
a8:
	base.MemoryCopy(m, av+s, au, t)
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	goto bb
ak:
	Z = cT&2147483647 - 1
	goto al
am:
	u = cV
	goto an
ao:
	m.StepsLeft = b - 1
	Fn613(m, c, Z, v+u-Z, u, u, v, ax)
	a = m.M
	b = m.StepsLeft
	goto h
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if L < 0 {
		goto bc
	}
	ay = c
bd:
	if v != 0 {
		goto be
	}
bf:
	az = v + u
	cX = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if cX < 0 {
		goto bg
	}
	cY = az & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(cY)
bh:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(az+ay))) = uint8(cZ)
	goto h
bc:
	ay = cW
	goto bd
be:
	base.MemoryCopy(m, ay+u, ax, v)
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	goto bh
aq:
	aa = c2&2147483647 - 1
	goto ar
as:
	w = c4
	goto at
au:
	m.StepsLeft = b - 1
	Fn613(m, c, aa, x+w-aa, w, w, x, aB)
	a = m.M
	b = m.StepsLeft
	goto i
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < 0 {
		goto bi
	}
	aC = c
bj:
	if x != 0 {
		goto bk
	}
bl:
	aD = x + w
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if c6 < 0 {
		goto bm
	}
	c7 = aD & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(c7)
bn:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+aC))) = uint8(c8)
	goto i
bi:
	aC = c5
	goto bj
bk:
	base.MemoryCopy(m, aC+w, aB, x)
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	goto bn
aw:
	dd = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ba = dd
	goto ax
ay:
	de = *(*int32)(unsafe.Add(a, uint32(aF)+792))
	*(*int32)(unsafe.Add(a, uint32(aF)+792)) = de - 1
	goto az
y:
	di = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di
	br = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = br
	goto z
A:
	bd = dl
	goto B
C:
	m.StepsLeft = b - 1
	Fn34(m, h, 1, 2)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if be < 0 {
		goto bo
	}
	bf = be
bp:
	m.StepsLeft = b - 1
	Fn35(m, h, base.I64_extend_i32_u(bf))
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	do = base.B2i32(ab < 0)
	if ab < 0 {
		goto bq
	}
	bg = e
br:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab < 0 {
		goto bs
	}
	bh = ab
bt:
	m.StepsLeft = b - 1
	Fn46(m, h, bg, bh)
	a = m.M
	b = m.StepsLeft
	goto D
bo:
	bf = dm
	goto bp
bq:
	bg = dn
	goto br
bs:
	bh = dp
	goto bt
E:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	if aH == 0 {
		aL = 0
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	aM = 0
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto K
L:
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	goto M
}
func Fn209(m *base.Module, l0 float64) float64 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	i := m.M
	var t, b, j, u int32
	var f, c, a, g, k, l, n, o, p, q, r, s, d, e float64
	t = m.G0
	b = t - 32
	m.G0 = b
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243196 <= uint32(j) {
		if uint32(j) <= 2146435071 {
			m.StepsLeft = h - 1
			Fn516(m, b+8, l0)
			i = m.M
			h = m.StepsLeft
			f = *(*float64)(unsafe.Add(i, uint32(b)+24))
			c = *(*float64)(unsafe.Add(i, uint32(b)+8))
			a = base.F64_mul(c, c)
			g = base.F64_mul(a, a)
			u = *(*int32)(unsafe.Add(i, uint32(b)+16))
			switch u&3 - 1 {
			case 0:
				p = float64(1)
				q = base.F64_mul(a, float64(0.5))
				r = base.F64_sub(p, q)
				e = base.F64_add(r, base.F64_add(base.F64_sub(base.F64_sub(p, r), q), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
			case 1:
				s = base.F64_mul(c, a)
				e = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(s, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(a, g), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
			case 2:
				k = float64(1)
				l = base.F64_mul(a, float64(0.5))
				n = base.F64_sub(k, l)
				e = base.F64_neg(base.F64_add(n, base.F64_add(base.F64_sub(base.F64_sub(k, n), l), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
			default:
				o = base.F64_mul(c, a)
				e = base.F64_sub(c, base.F64_add(base.F64_mul(o, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(o, base.F64_add(base.F64_mul(base.F64_mul(a, g), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
			}
		} else {
			e = base.F64_sub(l0, l0)
		}
	} else {
		if 1045430272 <= uint32(j) {
			d = base.F64_mul(l0, l0)
			e = base.F64_add(l0, base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))))
		} else {
			if 1048576 <= uint32(j) {
				*(*float64)(unsafe.Add(i, uint32(b)+8)) = base.F64_add(l0, float64(1.329227995784916e+36))
				e = l0
			} else {
				*(*float64)(unsafe.Add(i, uint32(b)+8)) = base.F64_mul(l0, float64(7.52316384526264e-37))
				e = l0
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = h
	return e
}
func Fn210(m *base.Module, l0 float64) float64 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	i := m.M
	var x, e, j, y int32
	var f, c, a, g, k, b, l, n, o, p, q, r, s, t, u, v float64
	var w, d float64
	x = m.G0
	e = x - 32
	m.G0 = e
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243196 <= uint32(j) {
		goto c
	}
	if base.I32_trunc_sat_f64_s(l0) == 0 {
		goto d
	}
b:
	k = float64(1)
	b = base.F64_mul(l0, l0)
	l = base.F64_mul(b, float64(0.5))
	n = base.F64_sub(k, l)
	o = base.F64_mul(b, b)
	d = base.F64_add(n, base.F64_add(base.F64_sub(base.F64_sub(k, n), l), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(o, o), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, math.Float64frombits(uint64(0x8000000000000000))))))
a:
	m.G0 = e + 32
	m.StepsLeft = h
	return d
e:
	u = float64(1)
	v = base.F64_mul(a, float64(0.5))
	w = base.F64_sub(u, v)
	d = base.F64_neg(base.F64_add(w, base.F64_add(base.F64_sub(base.F64_sub(u, w), v), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
	goto a
f:
	t = base.F64_mul(c, a)
	d = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(t, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(t, base.F64_add(base.F64_mul(base.F64_mul(a, g), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
	goto a
g:
	q = float64(1)
	r = base.F64_mul(a, float64(0.5))
	s = base.F64_sub(q, r)
	d = base.F64_add(s, base.F64_add(base.F64_sub(base.F64_sub(q, s), r), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
	goto a
h:
	p = base.F64_mul(c, a)
	d = base.F64_sub(c, base.F64_add(base.F64_mul(p, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(p, base.F64_add(base.F64_mul(base.F64_mul(a, g), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
	goto a
i:
	d = base.F64_sub(l0, l0)
	goto a
c:
	if 2146435071 < uint32(j) {
		goto i
	}
	m.StepsLeft = h - 1
	Fn516(m, e+8, l0)
	i = m.M
	h = m.StepsLeft
	f = *(*float64)(unsafe.Add(i, uint32(e)+24))
	c = *(*float64)(unsafe.Add(i, uint32(e)+8))
	a = base.F64_mul(c, c)
	g = base.F64_mul(a, a)
	y = *(*int32)(unsafe.Add(i, uint32(e)+16))
	switch y&3 - 1 {
	case 0:
		goto f
	case 1:
		goto e
	case 2:
		goto h
	default:
		goto g
	}
d:
	if uint32(j) < 1044816030 {
		d = float64(1)
		goto a
	}
	goto b
	goto b
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, P, i, v, w, Q, q, c, x, y, r, g, z, C, k, R int32
	var D, A, S, E, T, e, l, d, F, G, H, U, V, I, W, X int32
	var Y, Z, J, n, K, B, L, N, f, h, O, aa, j, ab, s, o int32
	var ac, ad, ae, p, t int32
	u = 0
	P = m.G0
	i = P - 16
	m.G0 = i
	v = 1
	w = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	m.StepsLeft = a - 1
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l2, 34)
	b = m.M
	a = m.StepsLeft
	if Q != 0 {
		t = v
		goto d
	}
	if l1 == 0 {
		goto l
	}
	q = l1
	c = u
	x = u
	y = l0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = r + y
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(uint32((z-127)&255) < 161)|base.B2i32(z == 34)|base.B2i32(z == 92) != 0 {
		goto o
	}
	C = r + 1
	if q != C {
		r = C
		goto n
	}
	f = c
	h = q + x
p:
	if uint32(h) < uint32(f) {
		p = f
		goto a
	}
	O = 0
	if f == O {
		j = O
		goto g
	}
	if uint32(l1) <= uint32(f) {
		goto q
	}
	aa = int32(*(*int8)(unsafe.Add(b, uint32(f+l0))))
	if aa <= -65 {
		p = f
		goto a
	}
	j = f
g:
	if h == 0 {
		goto r
	}
	if uint32(l1) <= uint32(h) {
		goto s
	}
	ab = int32(*(*int8)(unsafe.Add(b, uint32(l0+h))))
	if ab <= -65 {
		goto t
	}
	s = h
	o = j
e:
	ac = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	m.StepsLeft = a - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0+o, s-o)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		t = v
		goto d
	}
	m.StepsLeft = a - 1
	ae = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l2, 34)
	b = m.M
	a = m.StepsLeft
	t = ae
d:
	m.G0 = i + 16
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	Fn303(m, l0, l1, p, h, 21521936)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	s = 0
	o = u
	goto e
o:
	k = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if 0 <= k {
		goto u
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	D = R & 63
	A = k & 31
	if uint32(k) <= 4294967263 {
		goto v
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	E = S&63 | D<<6
	if uint32(k) < 4294967280 {
		goto w
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(g)+3)))
	e = A<<18&1835008 | (T&63 | E<<6)
	l = g + 4
f:
	d = r + x
	m.StepsLeft = a - 1
	Fn300(m, i, e, 65537)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i)+13)))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i)+12)))
	H = F - G
	if H&255 == 1 {
		n = c
		goto c
	}
	if uint32(d) < uint32(c) {
		goto b
	}
	if c == 0 {
		goto h
	}
	if uint32(l1) <= uint32(c) {
		goto x
	}
	U = int32(*(*int8)(unsafe.Add(b, uint32(l0+c))))
	if U <= -65 {
		goto b
	}
h:
	if d == 0 {
		goto i
	}
	if uint32(l1) <= uint32(d) {
		goto y
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(l0+d))))
	if V <= -65 {
		goto b
	}
i:
	I = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	m.StepsLeft = a - 1
	W = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0+c, d-c)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto z
	}
j:
	t = v
	goto d
u:
	e = k & 255
	l = g + 1
	goto f
v:
	e = A<<6 | D
	l = g + 2
	goto f
w:
	e = E | A<<12
	l = g + 3
	goto f
c:
	if uint32(e) < 128 {
		B = 1
		goto k
	}
	if uint32(e) < 2048 {
		B = 2
		goto k
	}
	if uint32(e) < 65536 {
		goto A
	}
	K = 4
B:
	B = K
k:
	L = B + d
	N = q + y - l
	if N != 0 {
		q = N
		c = n
		x = L
		y = l
		goto m
	}
	f = n
	h = L
	goto p
z:
	if 129 <= uint32(F) {
		goto C
	}
	m.StepsLeft = a - 1
	Z = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l2, G+i, H)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		goto j
	}
D:
	if uint32(e) < 128 {
		goto E
	}
	if uint32(e) < 2048 {
		goto F
	}
	if uint32(e) < 65536 {
		goto G
	}
	J = 4
H:
	n = J + d
	goto c
b:
	m.StepsLeft = a - 1
	Fn303(m, l0, l1, c, d, 21521920)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if l1 != c {
		goto b
	}
	goto h
y:
	if l1 == d {
		goto i
	}
	goto b
C:
	X = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Y = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l2, X)
	b = m.M
	a = m.StepsLeft
	if Y != 0 {
		goto j
	}
	goto D
E:
	n = d + 1
	goto c
F:
	n = d + 2
	goto c
G:
	J = 3
	goto H
A:
	K = 3
	goto B
q:
	if f != l1 {
		p = f
		goto a
	}
	j = l1
	goto g
r:
	s = 0
	o = j
	goto e
s:
	if l1 == h {
		s = l1
		o = j
		goto e
	}
	p = j
	goto a
t:
	p = j
	goto a
}
func Fn353(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, o, c, p, d, q, r, e, s, i, f, t, u, g, v int32
	var j, k, l, w int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 1
	o = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(h)))
	if o == h {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p - 12 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	if c == -1 {
		goto b
	}
	l = 1
	w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4)), base.Ui32(l)))
	if w != l {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
b:
	goto e
c:
	m.StepsLeft = b - 1
	Fn278(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t != 0 {
		goto h
	}
i:
	if f == 25338986 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25338986
	g = f - 8
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto a
	}
	k = g
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto j
	}
k:
	if d == 25338986 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25338986
	e = d - 8
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i == 0 {
		k = e
		goto c
	}
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto k
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, L, N, O, P, Q, R, g, y, S, T, U, V, z, W, A int32
	var s, q, B, X, Y, Z, aa, ab, t, u, C, D, ac, ad, ae, af int32
	var ag, n, E, ah, ai, aj, ak, d, v, F, o, al, am, an, ao, ap int32
	var aq, r, ar, as, at, au, G, av, H, e, w, f, c, I, aw, ax int32
	var ay, az, aA, x, J, aB, aC, aD, aE, aF, p, K, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, i, j, aV, k int32
	_, _ = ak, aJ
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		g = 1
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if L != N {
		g = 0
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	if Q != -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = 1
c:
	if l1 == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S != T {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	m.StepsLeft = b - 1
	z = m.T0[V].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(z == -1)
	if g == W {
		goto m
	}
	if z == -1 {
		goto n
	}
	A = l1
o:
	s = A
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	X = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if B == X {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	t = ab
q:
	u = 0
	C = 4
	D = base.I32_extend8_s(t)
	if D < u {
		i = C
		j = u
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+t&255<<2))))
	if ad&64 == 0 {
		i = C
		j = u
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l3, D, 0)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if E == ah {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E + 1
s:
	d = s
	v = l4
	F = ag
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		r = 1
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != am {
		r = 0
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+36))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	if ap != -1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	r = 1
d:
	if d == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar != as {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+36))
	m.StepsLeft = b - 1
	G = m.T0[au].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	av = base.B2i32(G == -1)
	if G == -1 {
		goto x
	}
	H = d
y:
	e = H
	w = av
g:
	f = F - 48
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(w == r)|base.B2i32(v < 2) == 0 {
		goto z
	}
	if c == 0 {
		h = 1
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK != aL {
		h = 0
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if aO != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = 1
e:
	if e == 0 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ != aR {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if h^base.B2i32(aU == -1) != 0 {
		k = f
		goto b
	}
h:
	i = 2
	j = f
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV | i
	k = j
b:
	m.StepsLeft = b
	return k
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = base.B2i32(R == 0)
	goto c
m:
	i = 6
	j = 0
	goto a
k:
	y = 0
	if g != y {
		i = 6
		j = y
		goto a
	}
	s = 0
	goto f
l:
	if g != 0 {
		s = l1
		goto f
	}
	i = 6
	j = 0
	goto a
n:
	A = 0
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	t = aa
	goto q
r:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	goto s
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = base.B2i32(aq == 0)
	goto d
v:
	e = 0
	w = 1
	goto g
w:
	e = d
	w = 0
	goto g
x:
	H = 0
	goto y
i:
	d = e
	v = v - 1
	F = f*10 + aF
	goto t
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I == aw {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	x = aA
E:
	J = base.I32_extend8_s(x)
	if J < 0 {
		k = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+x&255<<2))))
	if aC&64 == 0 {
		k = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l3, J, 0)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if K == aG {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K + 1
	goto i
D:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = az
	goto E
F:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	goto i
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = base.B2i32(aP == 0)
	goto e
B:
	if h != 0 {
		goto h
	}
	k = f
	goto b
C:
	if h == 0 {
		goto h
	}
	k = f
	goto b
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, z, V, W, X, Y, Z, A, aa, k, r, B, ab, ac, ad int32
	var ae, af, s, ag, C, D, l, E, ah, ai, aj, ak, al, t, am, an int32
	var ao, ap, aq, ar, g, F, as, at, au, av, d, u, G, H, h, I int32
	var aw, ax, ay, az, aA, J, aB, v, K, aC, aD, aE, aF, aG, w, aH int32
	var L, N, e, i, c, O, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ int32
	var aR, aS, j, P, aT, aU, aV, aW, Q, R, aX, aY, aZ, a0, a1, S int32
	var a2, n, T, a3, a4, a5, a6, a7, U, o, p, a8, q int32
	_, _ = av, aW
	y = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		k = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if z == V {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z
h:
	if A != -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = y
c:
	if l1 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == ab {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	s = af
l:
	ag = base.B2i32(s == -1)
	if k == ag {
		goto m
	}
	if s == -1 {
		goto n
	}
	C = l1
o:
	D = C
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if E == ah {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	t = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l3, 64, t)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l3, t, 0)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if F == as {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F + 4
u:
	d = D
	u = l4
	G = ar
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		v = H
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if I == aw {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aA
x:
	if J != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	v = 1
d:
	if d != 0 {
		goto z
	}
	N = H
	e = 0
A:
	i = G - 48
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(N == v)|base.B2i32(u < 2) == 0 {
		goto B
	}
	Q = 1
	if c == 0 {
		n = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == aX {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a1
D:
	if S != -1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	n = Q
e:
	if e == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T == a3 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a7
H:
	if n^base.B2i32(U == -1) != 0 {
		q = i
		goto a
	}
I:
	o = i
	p = 2
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | a8
	q = o
a:
	m.StepsLeft = b
	return q
g:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	A = Y
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = base.B2i32(aa == 0)
	goto c
m:
	o = 0
	p = 6
	goto b
j:
	r = 0
	if k == r {
		D = r
		goto p
	}
	o = r
	p = 6
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = ae
	goto l
n:
	C = 0
	goto o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	t = ak
	goto r
s:
	o = 0
	p = 4
	goto b
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+40))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	goto u
w:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	J = az
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = base.B2i32(aB == 0)
	goto d
z:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K == aC {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	w = aG
K:
	aH = base.B2i32(w == -1)
	if w == -1 {
		goto L
	}
	L = d
M:
	N = aH
	e = L
	goto A
J:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	w = aF
	goto K
L:
	L = 0
	goto M
f:
	d = e
	u = u - 1
	G = i*10 + aS
	goto v
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O == aI {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	x = aM
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l3, 64, x)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		q = i
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l3, x, 0)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if P == aT {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P + 4
	goto f
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = aL
	goto O
P:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+36))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	S = a0
	goto D
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = base.B2i32(a2 == 0)
	goto e
F:
	if n != 0 {
		goto I
	}
	q = i
	goto a
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+36))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	U = a6
	goto H
}
func Fn951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, q, R, r, S, T, U, s, V, h, g, c, t, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, d, l, u, i, as, aD, j, aE, e, v, at, w, x int32
	var y, n, au, z, A, B, av, C, D, E, o, aw, F, G, H, aF int32
	var ax, k, I, ay, J, K, L, p, az, N, O, aA, f, aB, aG, aH int32
	var aI, aC, P int32
	var aJ int64
	_ = aH
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q != 0 {
		h = l1
		g = Q
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn926(m, 8556778)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	r = Fn926(m, l0*12+25352688)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto l
	}
m:
	T = 67
	U = 8574364
	m.StepsLeft = b - 1
	s = Fn926(m, 8560576)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		c = U
		t = T
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if V == 0 {
		c = U
		t = T
		goto d
	}
	h = s
	g = V
b:
	if g == 47 {
		l = h
		u = g
		i = 0
		goto n
	}
	c = h
	t = g
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(W == 0)|base.B2i32(W == 47) != 0 {
		d = 1
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if base.B2i32(X == 0)|base.B2i32(X == 47) != 0 {
		d = 2
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if base.B2i32(Y == 0)|base.B2i32(Y == 47) != 0 {
		d = 3
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if base.B2i32(Z == 0)|base.B2i32(Z == 47) != 0 {
		d = 4
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if base.B2i32(aa == 0)|base.B2i32(aa == 47) != 0 {
		d = 5
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if base.B2i32(ab == 0)|base.B2i32(ab == 47) != 0 {
		d = 6
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if base.B2i32(ac == 0)|base.B2i32(ac == 47) != 0 {
		d = 7
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(ad == 0)|base.B2i32(ad == 47) != 0 {
		d = 8
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if base.B2i32(ae == 0)|base.B2i32(ae == 47) != 0 {
		d = 9
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if base.B2i32(af == 0)|base.B2i32(af == 47) != 0 {
		d = 10
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if base.B2i32(ag == 0)|base.B2i32(ag == 47) != 0 {
		d = 11
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if base.B2i32(ah == 0)|base.B2i32(ah == 47) != 0 {
		d = 12
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if base.B2i32(ai == 0)|base.B2i32(ai == 47) != 0 {
		d = 13
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if base.B2i32(aj == 0)|base.B2i32(aj == 47) != 0 {
		d = 14
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if base.B2i32(ak == 0)|base.B2i32(ak == 47) != 0 {
		d = 15
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if base.B2i32(al == 0)|base.B2i32(al == 47) != 0 {
		d = 16
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if base.B2i32(am == 0)|base.B2i32(am == 47) != 0 {
		d = 17
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(an == 0)|base.B2i32(an == 47) != 0 {
		d = 18
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if base.B2i32(ao == 0)|base.B2i32(ao == 47) != 0 {
		d = 19
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if base.B2i32(ap == 0)|base.B2i32(ap == 47) != 0 {
		d = 20
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if base.B2i32(aq == 0)|base.B2i32(aq == 47) != 0 {
		d = 21
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if base.B2i32(ar == 0)|base.B2i32(ar == 47) != 0 {
		d = 22
		goto a
	}
	d = 23
a:
	l = c
	u = t
	i = d
n:
	as = 8574364
	if u == 46 {
		j = as
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	if aD != 0 {
		j = as
		goto e
	}
	if u != 67 {
		e = l
		goto o
	}
	j = l
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aE == 0 {
		H = j
		goto f
	}
	e = j
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	at = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if base.B2i32(v == 0)|base.B2i32(v != at) != 0 {
		z = v
		A = at
		goto g
	}
	w = e + 1
	x = 8574365
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if n == 0 {
		z = n
		A = y
		goto g
	}
	au = 1
	if n == y {
		w = w + au
		x = x + au
		goto p
	}
	z = n
	A = y
g:
	if z-A == 0 {
		H = e
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if base.B2i32(B == 0)|base.B2i32(B != av) != 0 {
		F = B
		G = av
		goto h
	}
	C = e + 1
	D = 8541597
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if o == 0 {
		F = o
		G = E
		goto h
	}
	aw = 1
	if o == E {
		C = C + aw
		D = D + aw
		goto q
	}
	F = o
	G = E
h:
	if F-G != 0 {
		goto r
	}
	H = e
f:
	if l0 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return 0
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 0 {
		h = q
		g = R
		goto b
	}
	goto k
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S != 0 {
		h = r
		g = S
		goto b
	}
	goto m
c:
	m.StepsLeft = b
	return P
r:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	if ax != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	f = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto w
	}
x:
	if l0|f != 0 {
		goto y
	}
	aC = 25352596
z:
	P = aC
	goto c
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if aF == 46 {
		P = 25352596
		goto c
	}
	goto t
u:
	k = ax
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if base.B2i32(I == 0)|base.B2i32(I != ay) != 0 {
		N = I
		O = ay
		goto i
	}
	J = e + 1
	K = k + 9
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if p == 0 {
		N = p
		O = L
		goto i
	}
	az = 1
	if p == L {
		J = J + az
		K = K + az
		goto B
	}
	N = p
	O = L
i:
	if N-O == 0 {
		P = k
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aA != 0 {
		k = aA
		goto A
	}
	goto v
w:
	aJ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(f))) = aJ
	aB = f + 8
	if i != 0 {
		goto C
	}
D:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+i))) = uint8(aG)
	aH = 25950052
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aI
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	goto x
C:
	base.MemoryCopy(m, aB, e, i)
	goto D
y:
	aC = f
	goto z
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, aX, e, l, x, ai, aY, h, aZ, a0, aj, a1, a2, y, ak, N int32
	var al, O, n, P, z, am, an, ao, ap, g, o, i, Q, p, A, aq int32
	var a3, j, a4, a5, ar, a6, a7, B, as, at, au, R, q, S, T, C int32
	var av, aw, ax, ay, az, r, s, t, aA, aB, D, aC, E, aD, aE, c int32
	var aF, F, a8, u, U, aG, aH, V, W, G, aI, a9, aJ, H, k, ba int32
	var f, X, aK, Y, Z, I, aL, aM, bb, aa, bc, bd, ab, be, ac, aN int32
	var aO, ad, v, aP, J, aQ, aR, d, aS, K, bf, aT, w, ae, aU, af int32
	var ag, L, aV, bg, aW int32
	_ = be
	ah = 0
	aX = m.G0
	e = aX - 496
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e))) = l0
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(l == ah)&base.B2i32(x == 1) != 0 {
		goto c
	}
	ai = l4 + l2<<2
	aY = *(*int32)(unsafe.Add(b, uint32(ai)))
	h = l0 - aY
	m.StepsLeft = a - 1
	aZ = Fn1004(m, h, l0, 4775)
	b = m.M
	a = m.StepsLeft
	if aZ <= 0 {
		goto c
	}
	if l3|base.B2i32(l2 < 2) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = h
	y = base.I32_ctz(x - 1)
	if y != 0 {
		goto l
	}
	ak = base.I32_ctz(l)
	if ak == 0 {
		goto m
	}
	N = ak + 32
n:
	O = N
	n = N - 32
	P = l
	z = ah
d:
	am = l2 + O
	an = int32(uint32(z) >> (uint(n) % 32))
	ao = 0
	ap = int32(int64(z<<(uint(32-n)%32)) | int64(int32(uint32(P)>>(uint(n)%32))))
	if base.B2i32(an == ao)&base.B2i32(ap == 1) == ao {
		goto o
	}
	aA = am
	aB = h
	D = 2
p:
	aC = e + D<<2
	*(*int32)(unsafe.Add(b, uint32(aC))) = e + 240
	E = 16
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = *(*int32)(unsafe.Add(b, uint32(e)))
	aE = 256
	if uint32(aE) <= uint32(E) {
		goto r
	}
	c = E
s:
	aF = 0
	F = base.B2i32(c == aF)
	if F == aF {
		goto t
	}
u:
	u = e
	U = aD
	aG = D & -2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = u + 4
	V = *(*int32)(unsafe.Add(b, uint32(aH)))
	if F == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(u))) = U + c
	W = u + 8
	G = *(*int32)(unsafe.Add(b, uint32(W)))
	if F == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(aH))) = c + V
	aI = aG - 2
	if aI != 0 {
		u = W
		U = G
		aG = aI
		goto v
	}
	if D&1 != 0 {
		goto A
	}
B:
	aJ = E - c
	if aJ != 0 {
		E = aJ
		goto q
	}
	H = aA
	k = aB
e:
	ba = m.G0
	f = ba - 496
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f))) = k
	if H <= 1 {
		goto f
	}
	X = H
	aK = k
	Y = f | 4
	Z = 1
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = aK - 16
	aL = 2
	aM = X - aL
	bb = *(*int32)(unsafe.Add(b, uint32(l4+aM<<(uint(aL)%32))))
	aa = I - bb
	m.StepsLeft = a - 1
	bc = Fn1004(m, k, aa, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= bc {
		goto D
	}
E:
	m.StepsLeft = a - 1
	ab = Fn1004(m, aa, I, 4775)
	b = m.M
	a = m.StepsLeft
	be = base.B2i32(0 <= ab)
	if 0 <= ab {
		goto F
	}
	ac = I
G:
	*(*int32)(unsafe.Add(b, uint32(Y))) = ac
	aN = 1
	aO = Z + aN
	if 0 <= ab {
		goto H
	}
	ad = aM
I:
	if 1 < ad {
		X = ad
		aK = ac
		Y = Y + 4
		Z = aO
		goto C
	}
	v = aO
J:
	if uint32(v) < 2 {
		goto f
	}
	aP = f + v<<2
	*(*int32)(unsafe.Add(b, uint32(aP))) = f + 240
	J = 16
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(f)))
	aR = 256
	if uint32(aR) <= uint32(J) {
		goto L
	}
	d = J
M:
	aS = 0
	K = base.B2i32(d == aS)
	if K == aS {
		goto N
	}
O:
	aT = v & -2
	w = f
	ae = aQ
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = w + 4
	af = *(*int32)(unsafe.Add(b, uint32(aU)))
	if K == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(b, uint32(w))) = d + ae
	ag = w + 8
	L = *(*int32)(unsafe.Add(b, uint32(ag)))
	if K == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(b, uint32(aU))) = d + af
	aV = aT - 2
	if aV != 0 {
		aT = aV
		w = ag
		ae = L
		goto P
	}
	if v&1 != 0 {
		goto U
	}
V:
	aW = J - d
	if aW != 0 {
		J = aW
		goto K
	}
f:
	m.G0 = f + 496
W:
	m.G0 = e + 496
	m.StepsLeft = a
	return
m:
	al = 0
	O = al
	n = al
	P = x
	z = l
	goto d
a:
	H = l2
	k = l0
	goto e
c:
	if l3 != 0 {
		goto W
	}
	goto a
j:
	a0 = *(*int32)(unsafe.Add(b, uint32(ai-8)))
	aj = l0 - 16
	m.StepsLeft = a - 1
	a1 = Fn1004(m, aj, h, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= a1 {
		goto a
	}
	m.StepsLeft = a - 1
	a2 = Fn1004(m, aj-a0, h, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= a2 {
		goto a
	}
	goto k
l:
	if 31 < uint32(y) {
		N = 32
		goto n
	}
	O = y
	n = y
	P = x
	z = l
	goto d
o:
	g = am
	o = an
	i = h
	Q = e | 8
	p = 2
	A = ap
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = l4 + g<<2
	a3 = *(*int32)(unsafe.Add(b, uint32(aq)))
	j = i - a3
	m.StepsLeft = a - 1
	a4 = Fn1004(m, j, l0, 4775)
	b = m.M
	a = m.StepsLeft
	if a4 <= 0 {
		goto Y
	}
	if g < 2 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(aq-8)))
	ar = i - 16
	m.StepsLeft = a - 1
	a6 = Fn1004(m, ar, j, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= a6 {
		goto Z
	}
	m.StepsLeft = a - 1
	a7 = Fn1004(m, ar-a5, j, 4775)
	b = m.M
	a = m.StepsLeft
	if a7 < 0 {
		goto g
	}
	r = g
	s = i
	t = p
b:
	if uint32(t) < 2 {
		H = r
		k = s
		goto e
	}
	aA = r
	aB = s
	D = t
	goto p
Y:
	r = g
	s = i
	t = p
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(Q))) = j
	B = base.I32_ctz(A - 1)
	if B == 0 {
		goto aa
	}
	au = 32
	if uint32(au) <= uint32(B) {
		R = au
		goto h
	}
	q = B
	S = A
	T = B
	C = o
i:
	av = 1
	aw = p + av
	ax = g + T
	ay = int32(int64(C<<(uint(32-q)%32)) | int64(int32(uint32(S)>>(uint(q)%32))))
	az = int32(uint32(C) >> (uint(q) % 32))
	if base.B2i32(ay != av)|az != 0 {
		g = ax
		o = az
		i = j
		Q = Q + 4
		p = aw
		A = ay
		goto X
	}
	r = ax
	s = j
	t = aw
	goto b
Z:
	r = g
	s = i
	t = p
	goto b
h:
	q = R - 32
	S = o
	T = R
	C = 0
	goto i
aa:
	as = base.I32_ctz(o)
	if as == 0 {
		at = 0
		q = at
		S = A
		T = at
		C = o
		goto i
	}
	R = as + 32
	goto h
r:
	c = aE
	goto s
t:
	a8 = *(*int32)(unsafe.Add(b, uint32(aC)))
	base.MemoryCopy(m, a8, aD, c)
	goto u
w:
	base.MemoryCopy(m, U, V, c)
	goto x
y:
	base.MemoryCopy(m, V, G, c)
	goto z
A:
	if F == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(b, uint32(W))) = G + c
	goto B
ab:
	a9 = *(*int32)(unsafe.Add(b, uint32(u+12)))
	base.MemoryCopy(m, G, a9, c)
	goto ac
D:
	m.StepsLeft = a - 1
	bd = Fn1004(m, k, I, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= bd {
		v = Z
		goto J
	}
	goto E
F:
	ac = aa
	goto G
H:
	ad = X - aN
	goto I
L:
	d = aR
	goto M
N:
	bf = *(*int32)(unsafe.Add(b, uint32(aP)))
	base.MemoryCopy(m, bf, aQ, d)
	goto O
Q:
	base.MemoryCopy(m, ae, af, d)
	goto R
S:
	base.MemoryCopy(m, af, L, d)
	goto T
U:
	if K == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(b, uint32(ag))) = d + L
	goto V
ad:
	bg = *(*int32)(unsafe.Add(b, uint32(w+12)))
	base.MemoryCopy(m, L, bg, d)
	goto ae
}
func Fn1050(m *base.Module, l0 int32, l1 int32) {
	var c uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, X, aG, aH, o, d, aI, aJ, aK, aL, p, aM, aN, aO, aP, j int32
	var aQ, y, aR, f, aS, Y, aT, aU, q, aV, aW, aX, z, aY, Z, aZ int32
	var aa, ab, A, a0, a1, ac, a2, ad, B, a3, a4, a5, a6, r, C, a7 int32
	var ae, af, s, a8, a9, k, ag, D, ah, E, ba, F, bb, bc, g, bd int32
	var ai, be, bf, t, bg, bh, bi, G, bj, aj, bk, ak, al, H, bl, bm int32
	var am, bn, an, I, bo, bp, ao, bq, br, l, ap, J, aq, K, bs, L int32
	var bt, bu, ar, e, N, bv, as, at, h, bw, bx, by, i, au, bz, bA int32
	var O, bB, bC, bD, P, bE, av, Q, bF, bG, bH, bI, R, bJ, bK, aw int32
	var bL, bM, u, bN, ax, bO, v, bP, bQ, S, T, n, bR, bS, U, V int32
	var bT, w, bU, W, bV, bW, ay, bX, az, aA, bY, bZ, b0, b1, aB, b2 int32
	var b3, b4, aC, b5, aD, b6, b7, b8, b9, ca, x, cb, cc, cd, aE, ce int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aY, a2, a9, bb, bg, bj, bn, br, bt, bx, bB, bE, bH, bL, bQ
	_, _, _, _, _, _, _, _ = bU, bV, bZ, b4, b5, b9, cc, ce
	aF = l0
	X = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.G1 = aH
	o = m.G1
	d = o + 52
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+20)), uint32(aF))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aK
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(X)
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if p != 0 {
		goto u
	}
	aP = m.G1
	j = aP + 52
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+38)))
	if aQ&1 == 0 {
		goto h
	}
	y = X
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G0
	f = aR - 16
	m.G0 = f
	m.StepsLeft = b - 1
	aS = Fn1048(m)
	a = m.M
	b = m.StepsLeft
	if aS != 10 {
		goto c
	}
	Y = -100
w:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	if aT == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	aV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f)+12)), base.Ui32(q), base.Ui32(q)))
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	if aW == q {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	aY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f)+12)), base.Ui32(z), base.Ui32(z)))
	Z = Y + 2
	if Z != 0 {
		Y = Z
		goto w
	}
a:
	m.StepsLeft = b - 1
	aZ = Fn1048(m)
	a = m.M
	b = m.StepsLeft
	if aZ != 10 {
		goto c
	}
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = 2147483647
	if aa&ab != ab {
		goto i
	}
y:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[6])), base.Ui32(A), base.Ui32(A+1)))
	if A != a0 {
		goto y
	}
	a1 = 25949408
	ac = -1
	a2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[5])), base.Ui32(aa), base.Ui32(ac)))
	m.StepsLeft = b - 1
	ad = Fn1038(m, a1, ac)
	a = m.M
	b = m.StepsLeft
z:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[6])), base.Ui32(B), base.Ui32(B-1)))
	if B != a3 {
		goto z
	}
	if ad == 0 {
		goto i
	}
	if ad != 27 {
		goto c
	}
i:
	m.StepsLeft = b - 1
	a4 = Fn1048(m)
	a = m.M
	b = m.StepsLeft
	if a4 == 10 {
		goto x
	}
c:
	m.G0 = f + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+38)))
	a6 = a5 & 254
	*(*uint8)(unsafe.Add(a, uint32(j)+38)) = uint8(a6)
	r = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	ae = a7 + r
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	if base.B2i32(af == s)|base.B2i32(C == s)|base.B2i32(C == 461) == s {
		goto j
	}
B:
	ao = r + 4
	if ao != 512 {
		r = ao
		goto A
	}
C:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = 25949408
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = 1
	J = l & 2147483647
	if J != ap {
		goto D
	}
	aq = 0
E:
	if J != 2147483647 {
		goto F
	}
	K = 0
G:
	bs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[5])), base.Ui32(l), base.Ui32(K)))
	if bs != l {
		goto C
	}
	L = 0
	if base.B2i32(bq == L)&base.B2i32(L <= l)|K == L {
		goto H
	}
I:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+38)))
	if bu&1 == 0 {
		goto h
	}
	if uint32(y) < 3 {
		y = y + 1
		goto v
	}
h:
	ar = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d)+28)), base.Ui32(int32(2)), base.Ui32(int32(1))))
	e = o + 148
	m.StepsLeft = b - 1
	Fn1029(m, e)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	if N != bv {
		goto J
	}
	bL = 25952364
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bM + 1
k:
	u = o + 80
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d != bN {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	if aC != 0 {
		goto L
	}
M:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 25948576
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	b6 = 0
	b7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(aD), base.Ui32(b6)))
	if aD != b7 {
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b8 != 0 {
		goto N
	}
l:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= ca {
		goto m
	}
O:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(x), base.Ui32(x+2147483647)))
	if x != cb {
		goto O
	}
	if x == -2147483647 {
		goto m
	}
	cc = base.AtomicNotify(m, e, int32(0), int32(1))
m:
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	m.StepsLeft = b - 1
	Fn929(m, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	goto t
j:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = 25949408
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = 1
	D = k & 2147483647
	if D != ag {
		goto P
	}
	ah = 0
Q:
	if D != 2147483647 {
		goto R
	}
	E = 0
S:
	ba = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[5])), base.Ui32(k), base.Ui32(E)))
	if ba != k {
		goto j
	}
	F = 0
	if base.B2i32(a8 == F)&base.B2i32(F <= k)|E == F {
		goto T
	}
U:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	bc = m.G0
	g = bc - 16
	m.G0 = g
	m.StepsLeft = b - 1
	bd = Fn1048(m)
	a = m.M
	b = m.StepsLeft
	if bd != 10 {
		goto d
	}
	ai = -100
V:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	if be == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	if bf != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g)+12)), base.Ui32(t), base.Ui32(t)))
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	if bh == t {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	if bi != 0 {
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	bj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g)+12)), base.Ui32(G), base.Ui32(G)))
	aj = ai + 2
	if aj != 0 {
		ai = aj
		goto V
	}
b:
	m.StepsLeft = b - 1
	bk = Fn1048(m)
	a = m.M
	b = m.StepsLeft
	if bk != 10 {
		goto d
	}
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = 2147483647
	if ak&al != al {
		goto n
	}
X:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[6])), base.Ui32(H), base.Ui32(H+1)))
	if H != bl {
		goto X
	}
	bm = 25949408
	am = -1
	bn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[5])), base.Ui32(ak), base.Ui32(am)))
	m.StepsLeft = b - 1
	an = Fn1038(m, bm, am)
	a = m.M
	b = m.StepsLeft
Y:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[6])), base.Ui32(I), base.Ui32(I-1)))
	if I != bo {
		goto Y
	}
	if an == 0 {
		goto n
	}
	if an != 27 {
		goto d
	}
n:
	m.StepsLeft = b - 1
	bp = Fn1048(m)
	a = m.M
	b = m.StepsLeft
	if bp == 10 {
		goto W
	}
d:
	m.G0 = g + 16
	goto B
P:
	ah = k - ag
	goto Q
R:
	E = ah
	goto S
T:
	bb = base.AtomicNotify(m, int32(25949408), int32(0), D)
	goto U
D:
	aq = l - ap
	goto E
F:
	K = aq
	goto G
H:
	bt = base.AtomicNotify(m, int32(25949408), int32(0), J)
	goto I
J:
	as = 0
	at = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(as), base.Ui32(N)))
	if at == as {
		goto k
	}
	h = at
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 25948576
	bx = 25952368
	by = m.G0
	i = by - 16
	m.G0 = i
	au = -100
aa:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	if bz != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	if bA != h {
		goto o
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	bB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i)+12)), base.Ui32(O), base.Ui32(O)))
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	if bC != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	if bD != h {
		goto o
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	bE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i)+12)), base.Ui32(P), base.Ui32(P)))
	av = au + 2
	if av != 0 {
		au = av
		goto aa
	}
e:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	bF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(Q), base.Ui32(Q+1)))
	if Q != bF {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	if h == bG {
		goto p
	}
q:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	bJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(R), base.Ui32(R-1)))
	if R != bJ {
		goto q
	}
o:
	m.G0 = i + 16
	bK = 0
	aw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(bK), base.Ui32(N)))
	if aw != 0 {
		h = aw
		goto Z
	}
	goto k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = base.AtomicWait32(m, bw, int32(0), h, int64(-1))
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	if bI == h {
		goto p
	}
	goto q
r:
	cd = 25948576
	aE = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[8])), uint32(aE))
	ce = base.AtomicNotify(m, cd, aE, int32(1))
	m.StepsLeft = b
	return
K:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax <= bO {
		goto s
	}
ab:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	bP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(v), base.Ui32(v+2147483647)))
	if v != bP {
		goto ab
	}
	if v == -2147483647 {
		goto s
	}
	bQ = base.AtomicNotify(m, e, int32(0), int32(1))
s:
	S = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if S == 0 {
		goto f
	}
	T = o + 124
	if S == T {
		goto f
	}
	n = S
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = n
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bS
	U = n - 12
ad:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(V), base.Ui32(int32(1073741824))))
	if V != bT {
		goto ad
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = w
	if base.B2i32(bR == w)&base.B2i32(w <= V) == w {
		goto ae
	}
af:
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	if W == 0 {
		goto f
	}
	if W != T {
		n = W
		goto ac
	}
f:
	bV = 25948864
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = bW - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ay
	if ay == 0 {
		goto ag
	}
ah:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	if ar != 3 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bY == 0 {
		goto g
	}
	bZ = 25952372
	b0 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, _consts[12])) = b1
	goto r
ae:
	bU = base.AtomicNotify(m, U, int32(0), int32(1))
	goto af
ag:
	bX = 255
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(bX)
	goto ah
g:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	b2 = 0
	b3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(aB), base.Ui32(b2)))
	if aB != b3 {
		goto g
	}
	b4 = base.AtomicNotify(m, u, int32(0), int32(1))
	goto r
L:
	*(*int32)(unsafe.Add(a, _consts[9])) = aC - 1
	goto l
N:
	b9 = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
	goto l
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, aB, aC, f, aD, W, aE, X, Y, w, x, Z, q, aF, n, r int32
	var aG, y, aH, aI, aJ, aK, aL, aM, aN, aO, aP, c, s, g, aa, z int32
	var j, ab, aQ, aR, ac, A, B, C, ad, aS, aT, aU, aV, aW, D, ae int32
	var E, af, ag, aX, ah, F, G, ai, t, aY, o, u, aZ, H, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, d, v, h, aj, I, k, ak, a9, ba int32
	var al, J, K, L, am, bb, bc, bd, be, bf, N, an, ao, ap, bg, aq int32
	var O, p, P, e, bh, i, ar, Q, l, as, bi, bj, at, R, S, T int32
	var au, bk, bl, bm, bn, bo, av, aw int32
	var ax, U, ay, V, az int64
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA&-1048576)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC != 0 {
		goto n
	}
	ao = l3 << 3
	if ao != 0 {
		goto o
	}
p:
	if l3 == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bg != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = 0 - l1
	p = l3
	P = aq + l1<<3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int64)(unsafe.Add(a, uint32(P)))
	if uint64(az) < 18446743571198377984 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(az)&-1048576)))
	if e == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aq-16)))
	i = int32(uint32(bh)>>21) - O
	ar = *(*int32)(unsafe.Add(a, uint32(e)+188))
	Q = l0 | 1
	if ar != Q {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(i) < uint32(l) {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+196))
	at = bj + l
	if uint32(at) < uint32(i) {
		goto d
	}
	R = i + p
	S = at
s:
	if uint32(i) < uint32(l) {
		goto t
	}
	T = l
u:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = T
	if uint32(R) < uint32(S) {
		goto v
	}
	au = R
w:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = au - T
x:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	aD = *(*int32)(unsafe.Add(a, uint32(f-16)))
	W = int32(uint32(aD) >> 21)
	if uint32(l1) < uint32(l2) {
		goto y
	}
	if l3 == 0 {
		goto a
	}
	E = 3
	af = l3 << (uint(E) % 32)
	ag = 8
	aX = m.G1
	ah = af + l1<<(uint(E)%32) + f - ag
	F = ah
	G = af + l2<<(uint(E)%32) + f - ag
	ai = l3
	t = ah
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(t)))
	if uint64(ay) < 18446743571198377984 {
		goto b
	}
	o = base.I32_wrap_i64(ay)
	u = o & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aZ != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+32))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if a0 == 0 {
		goto b
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(a1)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if a2 == 1 {
		goto A
	}
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, a6, o, a8)
	a = m.M
	b = m.StepsLeft
b:
	V = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(t))) = V
	if uint64(V) < 18446743571198377984 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V)&-1048576)))
	if d == 0 {
		goto e
	}
	v = 1
	h = (F-aY)>>3 + W
	aj = *(*int32)(unsafe.Add(a, uint32(d)+188))
	I = l0 | v
	if aj != I {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(h) < uint32(k) {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+196))
	al = ba + k
	if uint32(al) < uint32(h) {
		goto f
	}
	J = h + v
	K = al
D:
	if uint32(h) < uint32(k) {
		goto E
	}
	L = k
F:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = L
	if uint32(J) < uint32(K) {
		goto G
	}
	am = J
H:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = am - L
e:
	N = 8
	an = ai - 1
	if an != 0 {
		F = F - N
		G = G - N
		ai = an
		t = t - N
		goto z
	}
	goto a
y:
	if l3 == 0 {
		goto a
	}
	aE = m.G1
	X = 3
	Y = f + l1<<(uint(X)%32)
	w = Y
	x = f + l2<<(uint(X)%32)
	Z = l3
	q = Y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(ax) < 18446743571198377984 {
		goto c
	}
	n = base.I32_wrap_i64(ax)
	r = n & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aH == 0 {
		goto c
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aJ == 1 {
		goto J
	}
K:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, aN, n, aP)
	a = m.M
	b = m.StepsLeft
c:
	U = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(q))) = U
	if uint64(U) < 18446743571198377984 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(U)&-1048576)))
	if c == 0 {
		goto g
	}
	s = 1
	g = (w-aF)>>3 + W
	aa = *(*int32)(unsafe.Add(a, uint32(c)+188))
	z = l0 | s
	if aa != z {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(g) < uint32(j) {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ac = aR + j
	if uint32(ac) < uint32(g) {
		goto h
	}
	A = g + s
	B = ac
M:
	if uint32(g) < uint32(j) {
		goto N
	}
	C = j
O:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = C
	if uint32(A) < uint32(B) {
		goto P
	}
	ad = A
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ad - C
g:
	D = 8
	ae = Z - 1
	if ae != 0 {
		w = w + D
		x = x + D
		Z = ae
		q = q + D
		goto I
	}
	goto a
J:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aL != aM {
		goto c
	}
	goto K
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aS != 1 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if aT != 0 {
		goto i
	}
	if aa != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = z
	aV = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aV) < uint32(aW) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
i:
	goto g
L:
	ab = g + s
	if uint32(ab) < uint32(j) {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	A = ab
	B = aQ + j
	goto M
N:
	C = g
	goto O
P:
	ad = B
	goto Q
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	aU = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto T
	}
	goto S
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(aX+172)))
	if a4 != a5 {
		goto b
	}
	goto B
f:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bb != 1 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if bc != 0 {
		goto j
	}
	if aj != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = I
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(be) < uint32(bf) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
j:
	goto e
C:
	ak = h + v
	if uint32(ak) < uint32(k) {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = ak
	K = a9 + k
	goto D
E:
	L = h
	goto F
G:
	am = K
	goto H
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	bd = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto W
	}
	goto V
o:
	ap = 3
	base.MemoryCopy(m, f+l1<<(uint(ap)%32), f+l2<<(uint(ap)%32), ao)
	goto p
l:
	av = 1
	aw = p - av
	if aw != 0 {
		O = O - av
		p = aw
		P = P + 8
		goto q
	}
	goto a
d:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bk != 1 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q&-1048576)))
	if bl != 0 {
		goto k
	}
	if ar != 0 {
		goto X
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = Q
	bn = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bn) < uint32(bo) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
k:
	goto x
r:
	as = i + p
	if uint32(as) < uint32(l) {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+196))
	R = as
	S = bi + l
	goto s
t:
	T = i
	goto u
v:
	au = S
	goto w
Y:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	bm = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto Y
	}
	goto m
	goto m
}
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var i uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, bH, d, B, l, ao, bI, ap, aq, n, bJ, ar, as, at, au int32
	var C, D, E, F, G, bK, H, o, bL, I, J, av, bM, aw, bN, bO int32
	var bP, p, bQ, ax, bR, bS, q, bT, ay, bU, bV, az, bW, aA, aB, K int32
	var bX, r, bY, aC, bZ, aD, b0, e, b1, b2, aE, L, N, b3, aF, b4 int32
	var aG, aH, b5, O, b6, s, b7, aI, b8, f, P, t, aJ, b9, aK, aL int32
	var u, ca, aM, aN, aO, aP, Q, R, S, T, U, cb, V, v, cc, W int32
	var X, cd, ce, aQ, cf, cg, ch, aR, ci, aS, cj, ck, cl, cm, aT, aU int32
	var cn, g, Y, w, aV, co, aW, aX, x, cp, aY, aZ, a0, a1, Z, aa int32
	var ab, ac, ad, cq, ae, y, cr, af, ag, cs, ct, a2, cu, h, a3, a4 int32
	var cv, a5, cw, cx, a6, cy, cz, a7, cA, cB, cC, cD, ah, cE, cF, a8 int32
	var cG, a9, cH, ba, cI, cJ, bb, cK, cL, bc, cM, cN, cO, cP, ai, cQ int32
	var cR, bd, cS int32
	var be, bf, bg, cT, bh, cU, cV, bi, aj, bj, z, bk, bl, bm, cW, cX int64
	var cY, bn, ak, bo, bp, bq, cZ, br, c0, c1, bs, A, bt, bu, bv, al int64
	var bw, bx, c2, by, bz, j, am, bA, bB, bC, bD, bE, bF, c3, c4, c5 int64
	var bG, an float64
	_, _, _, _, _, _, _ = bL, cc, cr, cE, cG, cQ, cS
	k = m.G0
	c = k + -64
	m.G0 = c
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bH == 3 {
		goto t
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bO == 0 {
		goto b
	}
	bP = m.G0
	p = bP - 16
	m.G0 = p
	bQ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	ax = Fn918(m, bQ, 1, p+8)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	be = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bf = 1000000000
	bg = base.I64_div_u_s(be, bf)
	*(*int64)(unsafe.Add(a, uint32(c))) = bg
	cT = be - bg*bf
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(cT)
v:
	m.G0 = p + 16
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	cU = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	cV = *(*int64)(unsafe.Add(a, uint32(c)))
	bi = cU + cV*1000000000
	aj = bh + bi
	if uint64(aj) <= uint64(bi) {
		goto w
	}
	bj = 0
x:
	if bh < 0 {
		goto y
	}
	z = aj
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G0
	q = bS - 16
	m.G0 = q
	bT = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	ay = Fn918(m, bT, 1, q+8)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	bk = *(*int64)(unsafe.Add(a, uint32(q)+8))
	bl = 1000000000
	bm = base.I64_div_u_s(bk, bl)
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	cW = bk - bm*bl
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(cW)
A:
	m.G0 = q + 16
	cX = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	cY = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	bn = cX + cY*1000000000 + 4000000000000
	if uint64(z) < uint64(bn) {
		goto B
	}
	ak = bn
C:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[16])))
	if az != 0 {
		goto D
	}
	aA = 0
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = k + -16
	bX = m.G0
	r = bX - 16
	m.G0 = r
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	aC = Fn918(m, bY, 1, r+8)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	bo = *(*int64)(unsafe.Add(a, uint32(r)+8))
	bp = 1000000000
	bq = base.I64_div_u_s(bo, bp)
	*(*int64)(unsafe.Add(a, uint32(K))) = bq
	cZ = bo - bq*bp
	*(*uint32)(unsafe.Add(a, uint32(K)+8)) = uint32(cZ)
G:
	m.G0 = r + 16
	br = 9223372036854775807
	c0 = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bs = c0 + c1*1000000000
	A = ak - bs
	if uint64(br) <= uint64(A) {
		goto H
	}
	bt = A
I:
	if 0 < A {
		goto J
	}
	bu = A
K:
	if uint64(bs) < uint64(ak) {
		goto L
	}
	bv = bu
M:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = m.G0
	e = b0 - 32
	m.G0 = e
	al = *(*int64)(unsafe.Add(a, uint32(k+-24)))
	if al == 9223372036854775807 {
		goto N
	}
	bw = 0
	if bw < al {
		goto O
	}
	bx = bw
P:
	bG = base.F64_div(base.F64_convert_i64_u(bx), float64(1e+09))
	an = float64(1000)
	c2 = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(bG, an), an), an)), int64(1000000000))
	m.StepsLeft = b - 1
	b2 = Fn914(m, 25349928, e+16)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 1000000000 <= aE {
		goto R
	}
	L = aE + base.I32_wrap_i64(c2)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	by = base.I64_trunc_sat_f64_s(bG)
	bz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	j = bz + by
	N = base.B2i32(by < 0) ^ base.B2i32(j < bz)
	if 1000000000 <= L {
		goto S
	}
	if N != 0 {
		goto j
	}
	bC = j
T:
	*(*int64)(unsafe.Add(a, uint32(e))) = bC
	m.StepsLeft = b - 1
	aF = Fn1039(m, aB, aD, e)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto k
	}
	if aF != 73 {
		goto U
	}
k:
	m.G0 = e + 32
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	if aG != 0 {
		goto V
	}
W:
	aH = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch b5 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	case 3:
		h = aH
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616028
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = 8530192
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+40)))
	m.StepsLeft = b - 1
	bb = Fn927(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, _consts[18]))
	if cK < 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	cL = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bc = cL
ab:
	cM = *(*int32)(unsafe.Add(a, _consts[19]))
	cN = *(*int32)(unsafe.Add(a, _consts[20]))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cO == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	cP = Fn1018(m, ba)
	a = m.M
	b = m.StepsLeft
	ai = 25925896
	m.StepsLeft = b - 1
	cQ = Fn985(m, ba, cP, 1, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ai)
	a = m.M
	b = m.StepsLeft
ac:
	m.StepsLeft = b - 1
	cR = Fn1018(m, bb)
	a = m.M
	b = m.StepsLeft
	bd = 25925896
	m.StepsLeft = b - 1
	cS = Fn985(m, bb, cR, 1, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = cN
	*(*int32)(unsafe.Add(a, _consts[19])) = cM
	if base.B2i32(bc == 0) == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(cH+40))) = a9
	goto l
n:
	a5 = 8530256
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw+40)))
	m.StepsLeft = b - 1
	a6 = Fn927(m, cx)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	if cy < 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cz = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a7 = cz
ag:
	cA = *(*int32)(unsafe.Add(a, _consts[19]))
	cB = *(*int32)(unsafe.Add(a, _consts[20]))
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if cC == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cD = Fn1018(m, a5)
	a = m.M
	b = m.StepsLeft
	ah = 25925896
	m.StepsLeft = b - 1
	cE = Fn985(m, a5, cD, 1, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ah)
	a = m.M
	b = m.StepsLeft
ah:
	m.StepsLeft = b - 1
	cF = Fn1018(m, a6)
	a = m.M
	b = m.StepsLeft
	a8 = 25925896
	m.StepsLeft = b - 1
	cG = Fn985(m, a6, cF, 1, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = cB
	*(*int32)(unsafe.Add(a, _consts[19])) = cA
	if base.B2i32(a7 == 0) == 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cv+40))) = a4
	goto n
ak:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = c - -64
	m.StepsLeft = b
	return a3
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	a3 = h
	goto p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[16])))
	if aR != 0 {
		goto al
	}
	aS = 0
am:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	cl = Fn1039(m, cj, ck, 0)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto ak
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[17])))
	if aT != 0 {
		goto an
	}
ao:
	aU = 2
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch cn - 1 {
	case 0:
		goto b
	case 1:
		goto ap
	default:
		goto Z
	case 3:
		h = aU
		goto a
	}
aq:
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(cg+40))) = J
	goto l
t:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = l & 128
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = l & 15
	if ap == B {
		D = B
		E = B
		goto d
	}
	aq = m.G1
	n = aq + 52
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bJ != ar&1073741823 {
		I = 63
		goto e
	}
	if l&3 != 1 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if as == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as - 1
	J = 0
ar:
	if J != 0 {
		goto aq
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 637, av, 1)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aw = Fn1044(m, bM)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		a3 = av
		goto p
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN+40))) = aw
	goto n
e:
	J = I
	goto ar
d:
	F = d + 4
as:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	bK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(G), base.Ui32(D)))
	if G != bK {
		goto as
	}
	H = 0
	if base.B2i32(ap == H)|base.B2i32(ao == H) == H {
		goto at
	}
au:
	o = 0
	if base.B2i32(bI == o)&base.B2i32(o <= G) != 0 {
		I = o
		goto e
	}
	bL = base.AtomicNotify(m, F, int32(0), int32(1))
	I = o
	goto e
q:
	if ao != 0 {
		goto av
	}
aw:
	at = ar << 1 & (l << 29) >> 31 & 2147483647
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	if C == aq+124 {
		D = at
		E = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C-4))) = au
	D = at
	E = n
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = d + 16
	goto aw
at:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = 0
	goto au
u:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+40))) = ax
	goto v
w:
	bj = aj
	goto x
y:
	z = bj
	goto c
ax:
	h = aH
	goto a
z:
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU+40))) = ay
	goto A
B:
	ak = z
	goto C
D:
	m.StepsLeft = b - 1
	bW = m.T0[az].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aA = bW
	goto E
F:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ+40))) = aC
	goto G
H:
	bt = br
	goto I
J:
	bu = int64(-9223372036854775807 - 1)
	goto K
L:
	bv = bt
	goto M
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	b1 = Fn1040(m, aB, aD)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bx = al
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L - 1000000000
	am = j + 1
	b3 = base.B2i32(am < j)
	if N|b3 != 0 {
		goto j
	}
	if am < j {
		goto ay
	}
	bA = am
az:
	if N != 0 {
		goto aA
	}
	bB = bA
aB:
	bC = bB
	goto T
ay:
	bA = 0
	goto az
aA:
	bB = 1
	goto aB
V:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = t & 128
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = t & 15
	if aK == P {
		R = P
		S = P
		goto f
	}
	aL = m.G1
	u = aL + 52
	ca = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ca != aM&1073741823 {
		W = 63
		goto g
	}
	if t&3 != 1 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aN == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN - 1
	X = 0
aC:
	if X != 0 {
		a9 = X
		goto m
	}
	m.StepsLeft = b - 1
	cd = Fn5615(m, l1)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aQ = Fn1044(m, ce)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		a4 = aQ
		goto o
	}
	if cd == 0 {
		goto aD
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cf != 4 {
		goto c
	}
	goto ax
X:
	O = k + -16
	b6 = m.G0
	s = b6 - 16
	m.G0 = s
	b7 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	aI = Fn918(m, b7, 1, s+8)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bE = 1000000000
	bF = base.I64_div_u_s(bD, bE)
	*(*int64)(unsafe.Add(a, uint32(O))) = bF
	c3 = bD - bF*bE
	*(*uint32)(unsafe.Add(a, uint32(O)+8)) = uint32(c3)
aF:
	m.G0 = s + 16
	c4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(c4+c5*1000000000) < uint64(z) {
		goto c
	}
	h = 3
	goto a
aE:
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b8+40))) = aI
	goto aF
g:
	X = W
	goto aC
f:
	T = f + 4
aG:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	cb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(U), base.Ui32(R)))
	if U != cb {
		goto aG
	}
	V = 0
	if base.B2i32(aK == V)|base.B2i32(aJ == V) == V {
		goto aH
	}
aI:
	v = 0
	if base.B2i32(b9 == v)&base.B2i32(v <= U) != 0 {
		W = v
		goto g
	}
	cc = base.AtomicNotify(m, T, int32(0), int32(1))
	W = v
	goto g
r:
	if aJ != 0 {
		goto aJ
	}
aK:
	aO = aM << 1 & (t << 29) >> 31 & 2147483647
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q
	if Q == aL+124 {
		R = aO
		S = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q-4))) = aP
	R = aO
	S = u
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = f + 16
	goto aK
aH:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 0
	goto aI
aD:
	h = 0
	goto a
aL:
	h = aU
	goto a
al:
	m.StepsLeft = b - 1
	ci = m.T0[aR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aS = ci
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, aS)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = w & 128
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = w & 15
	if aW == Y {
		aa = Y
		ab = Y
		goto h
	}
	aX = m.G1
	x = aX + 52
	cp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cp != aY&1073741823 {
		af = 63
		goto i
	}
	if w&3 != 1 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aZ == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aZ - 1
	ag = 0
aM:
	if ag != 0 {
		a9 = ag
		goto m
	}
	m.StepsLeft = b - 1
	cs = Fn5615(m, l1)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	a2 = Fn1044(m, ct)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		a4 = a2
		goto o
	}
	if cs == 0 {
		goto aN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cu != 4 {
		goto b
	}
	goto aL
i:
	ag = af
	goto aM
h:
	ac = g + 4
aO:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(ad), base.Ui32(aa)))
	if ad != cq {
		goto aO
	}
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(aV == ae) == ae {
		goto aP
	}
aQ:
	y = 0
	if base.B2i32(co == y)&base.B2i32(y <= ad) != 0 {
		af = y
		goto i
	}
	cr = base.AtomicNotify(m, ac, int32(0), int32(1))
	af = y
	goto i
s:
	if aV != 0 {
		goto aR
	}
aS:
	a0 = aY << 1 & (w << 29) >> 31 & 2147483647
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	if Z == aX+124 {
		aa = a0
		ab = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = a1
	aa = a0
	ab = x
	goto h
aR:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = g + 16
	goto aS
aP:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = 0
	goto aQ
aN:
	h = 0
	goto a
af:
	a7 = 0
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aj
aa:
	bc = 0
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ae
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, p, ag, t, u, E, ah, ai, v, F, G, w, x, aj, ak, al int32
	var am, an, y, ao, ap, aq, ar, H, d, c, I, i, as, at, J, au int32
	var av, aw, ax, e, K, q, ay, az, L, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, l, N, O, P, z, aJ, Q, aK, n, R, S, aL, j, aM int32
	var aN, T, U, r, V, aO, aP, W, aQ, X, s int32
	var f, A, o, k, B, C, D, Y, Z, aa, ab int64
	var aR, g, ac, h, ad, ae float64
	af = m.G0
	p = af - 16
	m.G0 = p
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto k
	}
	u = 8637704
l:
	f = *(*int64)(unsafe.Add(a, uint32(u)))
	if f&-2147483648 == -541165879296 {
		goto m
	}
	A = f & -4294967296
	if A == -523986010112 {
		v = t
		o = 0
		goto e
	}
	if A == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto c
	}
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	if A != -489626271744 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if E&2048 == 0 {
		goto i
	}
	h = base.F64_convert_i32_u(int32(uint32(E) >> 16))
c:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	s = 0
f:
	m.G0 = p + 16
	m.StepsLeft = b
	return s
e:
	F = 0
	if uint32(v) < 2 {
		d = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(G)+8))
	B = k & -4294967296
	if B != -541165879296 {
		goto q
	}
	d = base.B2i32(base.I32_wrap_i64(k) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if I != 0 {
		n = I
		goto d
	}
	i = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as-16))))
	if at&8 != 0 {
		e = i
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if Y&-4294967296 == -515396075520 {
		e = i
		goto a
	}
	J = base.I32_wrap_i64(Y)
	if J == 0 {
		e = i
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(J+40)))
	if base.B2i32(Z&8 == 0) == 0 {
		goto r
	}
	if Z&16 == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if au != 0 {
		e = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if av != 0 {
		e = i
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aw != 0 {
		e = 1
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	e = base.B2i32(ax != 0)
a:
	K = e
s:
	if K != 0 {
		goto t
	}
	q = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay-16))))
	if az&8 == q {
		n = q
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 25489056 {
		n = q
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aD == 0 {
		n = q
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	aG = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto u
	}
	N = 25494368
	if uint32(l) < uint32(N) {
		goto v
	}
	O = N
w:
	if uint32(l) < 25494080 {
		goto x
	}
	P = O
y:
	z = base.I32_div_s(l-P, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[23])))
	Q = aJ
A:
	aK = base.I32_div_u_s(aF-aG, Q)
	n = aK
d:
	aa = o + 2
	if base.B2i32(uint64(o) <= uint64(aa))&base.B2i32(uint64(aa) <= uint64(base.I64_extend_i32_u(n))) == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(S+40)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(o)))))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM-16))))
	if aN&8 != 0 {
		goto C
	}
	if d != 0 {
		r = j
		goto g
	}
	U = 8
	r = j<<(uint(U)%32) | int32(uint32(j&65280)>>(uint(U)%32))
g:
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(r)
	s = 1
	goto f
k:
	u = ag
	goto l
m:
	v = t
	o = f & 2147483647
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = ai
	o = base.I64_trunc_sat_f64_u(h)
	goto e
n:
	g = base.F64_reinterpret_i64(f)
D:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto c
	}
	if base.F64_eq(g, g) != 0 {
		goto E
	}
	ac = float64(0)
F:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = ac
		goto c
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto c
i:
	m.StepsLeft = b - 1
	ah = Fn1672(m, l0, u, p+8)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto p
	}
	aR = *(*float64)(unsafe.Add(a, uint32(p)+8))
	g = aR
	goto D
E:
	ac = g
	goto F
G:
	if k&-17179869184 == -532575944704 {
		d = F
		goto b
	}
	if uint64(k) <= 18446743528248705023 {
		goto H
	}
	if B == -485331304448 {
		d = 1
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(G+8)))
	D = C & -4294967296
	if D != -493921239040 {
		goto I
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))+4))
	H = base.B2i32(ar != 0)
K:
	d = H
	goto b
q:
	if B != -515396075520 {
		goto G
	}
	d = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto b
H:
	ad = base.F64_reinterpret_i64(k)
	ae = float64(0)
	d = base.F64_gt(ad, ae) | base.F64_lt(ad, ae)
	goto b
L:
	w = base.I32_wrap_i64(C)
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aj&48 != 0 {
		y = x
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 25437567 {
		y = x
		goto j
	}
	m.StepsLeft = b - 1
	am = Fn5119(m, w)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	y = an
j:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	H = base.B2i32(aq&64 == 0)
	goto K
I:
	if D == -489626271744 {
		goto J
	}
	if D == -498216206336 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 != 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if ab&-4294967296 == -515396075520 {
		goto h
	}
	W = base.I32_wrap_i64(ab)
	if W == 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(W+40))))
	if aQ&8 != 0 {
		X = 602
		goto M
	}
h:
	X = 605
M:
	m.StepsLeft = b - 1
	Fn1069(m, l0, X, 0)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto f
r:
	K = 1
	goto s
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Q = 1
	goto A
v:
	O = 25494080
	goto w
x:
	P = 25493792
	goto y
B:
	R = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, R, 1)
	a = m.M
	b = m.StepsLeft
	s = R
	goto f
C:
	if d != 0 {
		r = j
		goto g
	}
	T = 8
	r = j<<(uint(T)%32) | int32(uint32(j&65280)>>(uint(T)%32))
	goto g
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, p, ag, t, u, E, ah, ai, v, F, G, w, x, aj, ak, al int32
	var am, an, y, ao, ap, aq, ar, H, d, c, I, i, as, at, J, au int32
	var av, aw, ax, e, K, q, ay, az, L, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, l, N, O, P, z, aJ, Q, aK, n, R, S, aL, j, aM int32
	var aN, T, U, r, V, aO, aP, W, aQ, X, s int32
	var f, A, o, k, B, C, D, Y, Z, aa, ab int64
	var aR, g, ac, h, ad, ae float64
	af = m.G0
	p = af - 16
	m.G0 = p
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto k
	}
	u = 8637704
l:
	f = *(*int64)(unsafe.Add(a, uint32(u)))
	if f&-2147483648 == -541165879296 {
		goto m
	}
	A = f & -4294967296
	if A == -523986010112 {
		v = t
		o = 0
		goto e
	}
	if A == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto c
	}
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	if A != -489626271744 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if E&2048 == 0 {
		goto i
	}
	h = base.F64_convert_i32_u(int32(uint32(E) >> 16))
c:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	s = 0
f:
	m.G0 = p + 16
	m.StepsLeft = b
	return s
e:
	F = 0
	if uint32(v) < 2 {
		d = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(G)+8))
	B = k & -4294967296
	if B != -541165879296 {
		goto q
	}
	d = base.B2i32(base.I32_wrap_i64(k) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if I != 0 {
		n = I
		goto d
	}
	i = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as-16))))
	if at&8 != 0 {
		e = i
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if Y&-4294967296 == -515396075520 {
		e = i
		goto a
	}
	J = base.I32_wrap_i64(Y)
	if J == 0 {
		e = i
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(J+40)))
	if base.B2i32(Z&8 == 0) == 0 {
		goto r
	}
	if Z&16 == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if au != 0 {
		e = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if av != 0 {
		e = i
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aw != 0 {
		e = 1
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	e = base.B2i32(ax != 0)
a:
	K = e
s:
	if K != 0 {
		goto t
	}
	q = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay-16))))
	if az&8 == q {
		n = q
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 25489056 {
		n = q
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aD == 0 {
		n = q
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	aG = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto u
	}
	N = 25494368
	if uint32(l) < uint32(N) {
		goto v
	}
	O = N
w:
	if uint32(l) < 25494080 {
		goto x
	}
	P = O
y:
	z = base.I32_div_s(l-P, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[23])))
	Q = aJ
A:
	aK = base.I32_div_u_s(aF-aG, Q)
	n = aK
d:
	aa = o + 4
	if base.B2i32(uint64(o) <= uint64(aa))&base.B2i32(uint64(aa) <= uint64(base.I64_extend_i32_u(n))) == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(S+40)))
	j = *(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(o))))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM-16))))
	if aN&8 != 0 {
		goto C
	}
	if d != 0 {
		r = j
		goto g
	}
	U = 16711935
	r = base.I32_rotr(j, int32(24))&U | base.I32_rotr(j&U, int32(8))
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	s = 1
	goto f
k:
	u = ag
	goto l
m:
	v = t
	o = f & 2147483647
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = ai
	o = base.I64_trunc_sat_f64_u(h)
	goto e
n:
	g = base.F64_reinterpret_i64(f)
D:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto c
	}
	if base.F64_eq(g, g) != 0 {
		goto E
	}
	ac = float64(0)
F:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = ac
		goto c
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto c
i:
	m.StepsLeft = b - 1
	ah = Fn1672(m, l0, u, p+8)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto p
	}
	aR = *(*float64)(unsafe.Add(a, uint32(p)+8))
	g = aR
	goto D
E:
	ac = g
	goto F
G:
	if k&-17179869184 == -532575944704 {
		d = F
		goto b
	}
	if uint64(k) <= 18446743528248705023 {
		goto H
	}
	if B == -485331304448 {
		d = 1
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(G+8)))
	D = C & -4294967296
	if D != -493921239040 {
		goto I
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))+4))
	H = base.B2i32(ar != 0)
K:
	d = H
	goto b
q:
	if B != -515396075520 {
		goto G
	}
	d = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto b
H:
	ad = base.F64_reinterpret_i64(k)
	ae = float64(0)
	d = base.F64_gt(ad, ae) | base.F64_lt(ad, ae)
	goto b
L:
	w = base.I32_wrap_i64(C)
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aj&48 != 0 {
		y = x
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 25437567 {
		y = x
		goto j
	}
	m.StepsLeft = b - 1
	am = Fn5119(m, w)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	y = an
j:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	H = base.B2i32(aq&64 == 0)
	goto K
I:
	if D == -489626271744 {
		goto J
	}
	if D == -498216206336 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 != 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if ab&-4294967296 == -515396075520 {
		goto h
	}
	W = base.I32_wrap_i64(ab)
	if W == 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(W+40))))
	if aQ&8 != 0 {
		X = 602
		goto M
	}
h:
	X = 605
M:
	m.StepsLeft = b - 1
	Fn1069(m, l0, X, 0)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto f
r:
	K = 1
	goto s
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Q = 1
	goto A
v:
	O = 25494080
	goto w
x:
	P = 25493792
	goto y
B:
	R = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, R, 1)
	a = m.M
	b = m.StepsLeft
	s = R
	goto f
C:
	if d != 0 {
		r = j
		goto g
	}
	T = 16711935
	r = base.I32_rotr(j, int32(24))&T | base.I32_rotr(j&T, int32(8))
	goto g
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, at, A, au, av, aw, h, i, B, o, p, ax, C, ay, az int32
	var aA, aB, aC, aD, aE, j, D, aF, aG, q, g, E, F, d, G, c int32
	var e, H, r, I, J, K, L, N, s, O, P, Q, t, u, R, S int32
	var T, U, V, W, k, v, X, Y, Z, aa, ab, ac, ad, ae, l, af int32
	var ag, ah, ai, w, aj, ak, x, al, am, an, y, ao, aH, ap, aq, aI int32
	var ar, as, z int32
	var aJ int64
	if 1073741825 <= uint32(l1) {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 0 {
		goto h
	}
	if 536870911 < uint32(l1) {
		goto i
	}
	m.StepsLeft = b - 1
	aG = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	q = aG
j:
	if q != 0 {
		g = q
		goto d
	}
	m.StepsLeft = b
	return 2
a:
	m.StepsLeft = b
	return z
g:
	if l2 == 0 {
		z = 2
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 == 0 {
		av = 1
		*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(av)
		m.StepsLeft = b
		return 2
	}
	f = n & -2
	if f != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return 2
k:
	at = *(*int32)(unsafe.Add(a, uint32(f)+160))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = at + A
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = au - A
	goto l
d:
	if l1 == 0 {
		goto e
	}
	E = l1 & 7
	F = l1 << 2
	if uint32(l1) < 8 {
		goto m
	}
	d = g
	G = l1 & 2147483640
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	e = F + d
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	H = 4
	*(*int32)(unsafe.Add(a, uint32(d+H))) = c
	*(*int32)(unsafe.Add(a, uint32(e+H))) = c
	r = 8
	*(*int32)(unsafe.Add(a, uint32(d+r))) = c
	*(*int32)(unsafe.Add(a, uint32(e+r))) = c
	I = 12
	*(*int32)(unsafe.Add(a, uint32(d+I))) = c
	*(*int32)(unsafe.Add(a, uint32(e+I))) = c
	J = 16
	*(*int32)(unsafe.Add(a, uint32(d+J))) = c
	*(*int32)(unsafe.Add(a, uint32(e+J))) = c
	K = 20
	*(*int32)(unsafe.Add(a, uint32(d+K))) = c
	*(*int32)(unsafe.Add(a, uint32(e+K))) = c
	L = 24
	*(*int32)(unsafe.Add(a, uint32(d+L))) = c
	*(*int32)(unsafe.Add(a, uint32(e+L))) = c
	N = 28
	*(*int32)(unsafe.Add(a, uint32(d+N))) = c
	*(*int32)(unsafe.Add(a, uint32(e+N))) = c
	s = d + 32
	O = G - r
	if O != 0 {
		d = s
		G = O
		goto n
	}
	if E == 0 {
		goto e
	}
	P = s
	Q = s + l1<<2
o:
	t = Q
	u = P
	R = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	T = 4
	U = R - 1
	if U != 0 {
		t = t + T
		u = u + T
		R = U
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if uint32(l1) < 2 {
		goto q
	}
	V = base.I32_clz(l1 - 1)
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(V) | aJ&-256 + 256
	if h != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	z = 1
	goto a
h:
	if 536870911 < uint32(l1) {
		z = 2
		goto a
	}
	i = l1 << 3
	m.StepsLeft = b - 1
	B = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		g = B
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		aF = 1
		*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(aF)
		m.StepsLeft = b
		return 2
	}
	p = o & -2
	ax = *(*int32)(unsafe.Add(a, uint32(p)+112))
	C = 0
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, ax+832)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
x:
	q = D
	goto j
f:
	goto x
b:
	D = 0
	goto f
c:
	if j != 0 {
		D = j
		goto f
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	m.StepsLeft = b - 1
	aE = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	j = aE
	goto c
w:
	m.StepsLeft = b - 1
	aD = Fn1064(m, C, i)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto c
v:
	m.StepsLeft = b - 1
	aC = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	j = aC
	goto c
i:
	m.StepsLeft = b
	return 2
m:
	P = g
	Q = F + g
	goto o
q:
	V = 32
	goto r
s:
	W = int32(1) << (uint(32-aw) % 32)
	k = h
	v = h + W<<2
	X = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Y) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	ar = 4
	as = X + 1
	if W != as {
		k = k + ar
		v = v + ar
		X = as
		goto y
	}
	goto t
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aa = 32 - Z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = Y & -2
	ad = int32(uint32(ac) >> (uint(Z) % 32))
	ae = 2
	l = ab + ad<<(uint(ae)%32)
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(af) < uint32(ae) {
		goto B
	}
	ah = -1
	ai = l
	w = 1
	aj = ad
	ak = af
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak | x
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = (w + aj) & int32(int64(ah<<(uint(aa)%32))^int64(ah))
	an = am << 2
	y = al + an
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(x) < uint32(ao) {
		ai = y
		w = w + x
		aj = am
		ak = ao
		goto C
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ap = y
	aq = al + int32(1)<<(uint(32-aH)%32)<<2 + an
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aI
	goto A
B:
	if ab != 0 {
		goto E
	}
	ag = 0
F:
	ap = l
	aq = l + ag<<2
	goto D
E:
	ag = int32(1) << (uint(aa) % 32)
	goto F
}
func Fn1584(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var o, w, aE, x, y, aF, aG, p, aH, aI, f, aJ, z, q, g, A int32
	var d, B, C, D, r, E, F, G, aK, aL, H, I, s, J, K, L int32
	var N, O, aM, P, h, e, Q, R, aN, t, u, i, S, T, aO, aP int32
	var U, V, W, X, Y, v, aQ int32
	var Z, aa, j, ab, ac, ad, ae, af, ag, c, k, ah, l, ai, aj, ak int64
	var al, n, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD int64
	o = 0
	Z = int64(uint64(l0+498216206336) >> 32)
	if uint64(Z) <= 3 {
		goto e
	}
	L = -1640531527
	m.StepsLeft = b
	return (base.I32_wrap_i64(int64(uint64(l0)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(l0)*L, int32(5))) * L
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b
	return (int32(uint32(aQ)>>3)&1 ^ base.I32_rotl(v, int32(5))) * -1640531527
b:
	if uint32(d) <= uint32(e) {
		v = h
		goto a
	}
	Q = 1
	R = e + Q
	if e&Q != 0 {
		goto f
	}
	t = e
	u = h
g:
	if R == d {
		v = u
		goto a
	}
	i = t + g
	S = u
	T = t - d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	U = 5
	V = -1640531527
	W = (aO ^ base.I32_rotl((aP^base.I32_rotl(S, U))*V, U)) * V
	X = 2
	Y = T + X
	if Y != 0 {
		i = i + X
		S = W
		T = Y
		goto h
	}
	v = W
	goto a
c:
	h = P
	e = (d-1)&-4 + 4
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(N+g)))
	P = (aM ^ base.I32_rotl(O, int32(5))) * -1640531527
	goto c
i:
	if D&C == 0 {
		P = s
		goto c
	}
	N = J
	O = s
	goto d
e:
	switch base.I32_wrap_i64(Z) - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	aa = l2 ^ 7237128888997146477
	j = 13
	ab = aa + (l1 ^ 8317987319222330741)
	ac = base.I64_rotl(aa, j) ^ ab
	ad = l0 & 4294967295
	ae = ad ^ l2 ^ 8387220255154660723
	af = ae + (l1 ^ 7816392313619706465)
	ag = ac + af
	c = 32
	k = 16
	ah = af ^ base.I64_rotl(ae, k)
	l = 21
	ai = ah + base.I64_rotl(ab, c)
	aj = base.I64_rotl(ah, l) ^ ai
	ak = base.I64_rotl(ag, c) ^ 255 + aj
	al = ak ^ base.I64_rotl(aj, k)
	n = 17
	am = ag ^ base.I64_rotl(ac, n)
	an = am + (ai ^ ad)
	ao = al + base.I64_rotl(an, c)
	ap = base.I64_rotl(al, l) ^ ao
	aq = base.I64_rotl(am, j) ^ an
	ar = ak + aq
	as = ap + base.I64_rotl(ar, c)
	at = ar ^ base.I64_rotl(aq, n)
	au = at + ao
	av = base.I64_rotl(at, j) ^ au
	aw = as + av
	ax = aw ^ base.I64_rotl(av, n)
	ay = base.I64_rotl(ap, k) ^ as
	az = ay + base.I64_rotl(au, c)
	aA = base.I64_rotl(ax, j) ^ (ax + az)
	aB = base.I64_rotl(ay, l) ^ az
	aC = aB + base.I64_rotl(aw, c)
	aD = aC + aA
	m.StepsLeft = b
	return base.I32_wrap_i64(base.I64_rotl(aA, n) ^ int64(uint64(aD)>>(uint(c)%64)) ^ base.I64_rotl(base.I64_rotl(aB, k)^aC, l) ^ aD)
j:
	p = base.I32_wrap_i64(l0)
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if aH&1 != 0 {
		goto m
	}
	f = p
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(z) < 3 {
		goto o
	}
	q = aJ
p:
	if q != 0 {
		goto q
	}
	g = 4
r:
	A = 0
	d = z << 2
	if d == A {
		h = o
		e = A
		goto b
	}
	B = int32(uint32(d-1) >> 2)
	if B == 0 {
		goto s
	}
	C = 1
	D = B + C
	r = 0
	E = o
	F = D & 2147483646
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = r + g
	aK = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 5
	I = -1640531527
	s = (aK ^ base.I32_rotl((aL^base.I32_rotl(E, H))*I, H)) * I
	J = r + 8
	K = F - 2
	if K != 0 {
		r = J
		E = s
		F = K
		goto t
	}
	goto i
l:
	aG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+8))
	m.StepsLeft = b
	return aG
k:
	w = base.I32_wrap_i64(l0)
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	x = 192
	if aE&x == x {
		goto u
	}
	y = 20
v:
	aF = *(*int32)(unsafe.Add(a, uint32(w+y)))
	m.StepsLeft = b
	return aF
u:
	y = 28
	goto v
m:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	f = aI & -8
	goto n
o:
	q = f + 8
	goto p
q:
	g = q
	goto r
s:
	N = 0
	O = o
	goto d
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	t = R
	u = (aN ^ base.I32_rotl(h, int32(5))) * -1640531527
	goto g
}
func Fn1735(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, C, n, D, h, E, F, G, o, p, H, i, I, q, j int32
	var J, K, L, N, r, O, P, d, s, Q, R, e, S, T, U, V int32
	var W, k, X, Y, t, Z, u, v, w, f, g, aa, l, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am int32
	var x, an, ao, y, z, A int64
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(C+16)))
	if x&-4294967296 == -523986010112 {
		goto c
	}
	n = base.I32_wrap_i64(x)
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 16
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(h+60))))
	if an<<32 != -523986010112 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+48)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if 2 < F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 12
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
g:
	i = 0
	I = m.G0
	q = 16
	j = I - q
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	m.StepsLeft = c - 1
	Fn6549(m, l0, 8527449, 1, i)
	a = m.M
	c = m.StepsLeft
	m.G0 = j + q
	r = i
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(d+48)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Q&1 != 0 {
		goto e
	}
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(d+60))))
	if ao<<32 == -523986010112 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+412))
	m.StepsLeft = c - 1
	Fn6986(m, b+8, e, U)
	a = m.M
	c = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = int32(uint32(W) >> 8)
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	t = int32(uint32(Y)>>6) & 31
	if uint32(k) < uint32(t) {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = Z + (k-t)<<3
l:
	y = *(*int64)(unsafe.Add(a, uint32(u)))
	if y&-4294967296 != -498216206336 {
		goto a
	}
	v = base.I32_wrap_i64(y)
	if v == 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(v+48)))
	if z&-4294967296 != -541165879296 {
		goto a
	}
	if z&4294967295 != 2147483647 {
		goto e
	}
a:
	w = d + 16
	A = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(A) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(A)
	g = f & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if ad == 1 {
		goto m
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, ai, f, ak)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(w))) = -523986010112
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 48
	m.StepsLeft = c
	return r
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	m.StepsLeft = c - 1
	K = Fn5159(m, l0, b+44, b+32, b+16)
	a = m.M
	c = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	r = K
	goto h
d:
	o = 24
	p = *(*int32)(unsafe.Add(a, uint32(h+o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	if p != 0 {
		goto n
	}
	goto g
i:
	R = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if R < 3 {
		goto a
	}
	goto j
k:
	u = e + k<<3 + 16
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto b
	}
	goto f
	goto f
}
func Fn1761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, C, V, r, D, aB, aC, aD, aE, aF, W, aG, E, aH, X int32
	var j, aI, g, k, e, h, d, n, aJ, o, aK, p, aL, s, aM, t int32
	var Y, u, F, Z, aa, v, G, aN, H, w, I, J, f, aO, K, aP int32
	var aQ, L, ab, ac, ad, ae, af, aR, aS, ag, ah, aT, ai, N, aj, ak int32
	var al, am, an, aU, aV, ao, ap, l, aq, aW, aX, q, ar, x, O, aY int32
	var as, at, aZ, au, a0, P, y, Q, R, S, T, a1, av, aw, a2, ax int32
	var a3, ay, U, az, i, a4, z, a5, a6, A, a7, a8, B, a9 int32
	_ = aN
	aA = m.G0
	c = aA - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(V)+16))
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch aB {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	W = 0
	aG = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	E = Fn1755(m, l0, D, aG, 1)
	a = m.M
	b = m.StepsLeft
	if E == -1 {
		i = W
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn1756(m, l0, E, r)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		i = W
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if X == 0 {
		goto i
	}
	j = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = g + 88
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+532))
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(h) < uint32(d) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = m.G0
	B = a8 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a6 = m.G0
	A = a6 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(A))) = O
	m.StepsLeft = b - 1
	a7 = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = a7
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G0
	z = a4 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	m.StepsLeft = b - 1
	a5 = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = a5
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
h:
	aD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	m.StepsLeft = b - 1
	aF = Fn1754(m, l0, aE, D, r, 2)
	a = m.M
	b = m.StepsLeft
	i = aF
	goto a
g:
	m.StepsLeft = b - 1
	aC = Fn1754(m, l0, C, D, r, 0)
	a = m.M
	b = m.StepsLeft
	i = aC
	goto a
i:
	i = 1
	goto a
n:
	i = U
	goto a
d:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+616))
	K = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if aI == 0 {
		goto o
	}
	if uint32(K) <= uint32(f) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+92)))
	ai = *(*int32)(unsafe.Add(a, uint32(aT+f<<2)))
	m.StepsLeft = b - 1
	N = Fn3281(m, g+24, f, e, ai, e-ai, g+1040)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto p
	}
	am = 1073741823
	if uint32(N-am) < 3221225472 {
		l = am
		goto b
	}
	an = 1073741823
	aU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	ao = aV + N
	if uint32(an) <= uint32(ao) {
		goto q
	}
	ap = ao
r:
	l = ap
b:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aW == 1081 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	y = P
	Q = P
	R = 1
	S = 0
e:
	if y&-268435456 == 268435456 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f + aO
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(R)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = b - 1
	U = Fn1757(m, l0+96, c, c, c+4)
	a = m.M
	b = m.StepsLeft
	if U == ay {
		i = U
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if az != 0 {
		j = az
		goto j
	}
	goto n
v:
	m.StepsLeft = b - 1
	Fn10874(m, v, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, s, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, p, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, o, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(n+h<<2)))
	if uint32(aJ) <= uint32(e) {
		goto z
	}
	t = 0
A:
	Y = d - 2
	if uint32(Y) <= uint32(t) {
		goto B
	}
	u = t
	F = Y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = int32(uint32(F-u)>>(uint(Z)%32)) + u
	v = aa + Z
	if uint32(d) <= uint32(v) {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+v<<2)))
	aN = base.B2i32(uint32(e) < uint32(G))
	if uint32(e) < uint32(G) {
		goto D
	}
	H = F
E:
	if uint32(e) < uint32(G) {
		goto F
	}
	w = v
G:
	if uint32(w) < uint32(H) {
		u = w
		F = H
		goto C
	}
	I = w
H:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = I
	J = I
f:
	f = J
	goto d
z:
	o = h + 1
	if uint32(d) <= uint32(o) {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(e) < uint32(aK) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = o
	p = h + 2
	if uint32(d) <= uint32(p) {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(e) < uint32(aL) {
		J = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = p
	s = h + 3
	if uint32(d) <= uint32(s) {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+s<<2)))
	if uint32(e) < uint32(aM) {
		J = p
		goto f
	}
	t = s
	goto A
I:
	f = h
	goto d
B:
	I = t
	goto H
D:
	H = aa
	goto E
F:
	w = u
	goto G
o:
	if uint32(K) <= uint32(f) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+f<<2)))
	L = e - aQ
	if f != 0 {
		goto J
	}
	ae = 1073741823
	if uint32(L-ae) < 3221225472 {
		l = ae
		goto b
	}
	af = 1073741823
	aR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+52))
	ag = aS + L
	if uint32(af) <= uint32(ag) {
		goto K
	}
	ah = ag
L:
	l = ah
	goto b
J:
	ab = 1073741823
	ac = L + 1
	if uint32(ab) <= uint32(ac) {
		goto M
	}
	ad = ac
N:
	l = ad
	goto b
M:
	ad = ab
	goto N
K:
	ah = af
	goto L
p:
	aj = 1073741823
	ak = N + 1
	if uint32(aj) <= uint32(ak) {
		goto O
	}
	al = ak
P:
	l = al
	goto b
O:
	al = aj
	goto P
q:
	ap = an
	goto r
s:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	q = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ar = 0
	x = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if q&-268435456 != 268435456 {
		y = x
		Q = q
		R = ar
		S = x
		goto e
	}
	O = q & 268435455
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+276))
	if uint32(at) <= uint32(O) {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(as)+272))
	au = *(*int32)(unsafe.Add(a, uint32(aZ+O<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a0 | 6
	y = x
	Q = q
	R = ar
	S = x
	goto e
t:
	T = y & 268435455
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+276))
	if uint32(aw) <= uint32(T) {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(a2+T<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = a3 | 6
	goto u
}
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, d, s, t, u, v, C, D, W, b, X, Y, Z, aa, ab, ac int32
	var ad, ae, E, af, F, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, e, w, as, G, x, H, at, k, y, I, J, K, L, z, N int32
	var l, au, A, av, aw, g int32
	var O, n, P, Q, R, S, B, ax, f, h, p, T, ay, o, U int64
	var i, j, q, r float64
	V = m.G0
	d = V - 32
	m.G0 = d
	s = l2 + 16
	switch l1 {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if O&-4294967296 != -541165879296 {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	case 0, 10:
		goto e
	default:
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(s)))
	if S&-4294967296 == -489626271744 {
		goto j
	}
	W = m.G0
	b = W - 16
	m.G0 = b
	B = *(*int64)(unsafe.Add(a, uint32(s)))
	if B&-4294967296 == -498216206336 {
		goto k
	}
	f = B
l:
	h = f & -4294967296
	if h != -541165879296 {
		goto m
	}
	m.StepsLeft = c - 1
	ab = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	c = m.StepsLeft
	e = ab
a:
	m.G0 = b + 16
	w = e
n:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 24
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	G = 0
	if w == G {
		A = G
		goto f
	}
	x = 0
	if uint32(l1) < 2 {
		l = x
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	T = p & -4294967296
	if T == -523986010112 {
		l = x
		goto c
	}
	if T == -541165879296 {
		goto o
	}
	if 18446743528248705024 <= uint64(p) {
		goto p
	}
	o = p
q:
	k = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if base.B2i32(uint32(k) < 1023)|base.B2i32(1106 < uint32(k)) != 0 {
		l = x
		goto c
	}
	y = (k - 1023) & 65535
	I = 52
	if 1076 <= uint32(k) {
		goto r
	}
	U = int64(uint64(o) >> (uint(base.I64_extend_i32_u(I-y)) % 64))
s:
	J = base.I32_wrap_i64(U)
	K = 1
	L = K << (uint(y) % 32)
	if uint32(k) < 1055 {
		goto t
	}
	z = J
u:
	if o < 0 {
		goto v
	}
	N = z
w:
	l = N
c:
	m.StepsLeft = c - 1
	au = Fn1777(m, l0, d+20, l, l2)
	a = m.M
	c = m.StepsLeft
	A = au
f:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	g = A
b:
	m.G0 = d + 32
	m.StepsLeft = c
	return g
e:
	n = *(*int64)(unsafe.Add(a, uint32(s)))
	P = n & -4294967296
	if P == -541165879296 {
		goto x
	}
	if 18446743528248705023 < uint64(n) {
		goto g
	}
	i = base.F64_reinterpret_i64(n)
	t = 0
	if base.B2i32(base.F64_ge(i, float64(1e-06)) == t)|base.B2i32(base.F64_lt(i, float64(1e+21)) == t) == t {
		goto y
	}
	v = 0
	if base.B2i32(base.F64_gt(i, float64(-1e+21)) == v)|base.B2i32(base.F64_le(i, float64(-1e-06)) == v) == v {
		goto z
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	g = 1
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	g = 1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(l2))) = n
	g = 1
	goto b
g:
	if P != -489626271744 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	if D&2048 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(int32(uint32(D)>>16)) | -541165879296
	g = 1
	goto b
y:
	j = base.F64_floor(i)
	u = 0
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == u)|base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == u)|base.F64_ne(j, base.F64_trunc(j)) == u {
		goto A
	}
	Q = base.I64_reinterpret_f64(j)
B:
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q
	g = 1
	goto b
A:
	Q = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto B
z:
	q = base.F64_floor(base.F64_neg(i))
	r = base.F64_neg(q)
	C = 0
	if base.B2i32(base.F64_le(q, float64(2.147483648e+09)) == C)|base.B2i32(base.I64_reinterpret_f64(q) == 0)|(base.B2i32(base.F64_ge(q, float64(-2.147483647e+09)) == C)|base.F64_ne(r, base.F64_trunc(r))) != 0 {
		goto C
	}
	R = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(r)) | -541165879296
D:
	*(*int64)(unsafe.Add(a, uint32(l2))) = R
	g = 1
	goto b
C:
	R = base.I64_reinterpret_f64(r)
	goto D
j:
	w = base.I32_wrap_i64(S)
	goto n
E:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+1300))
	e = ar
	goto a
F:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	e = 0
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	m.StepsLeft = c - 1
	Y = Fn6869(m, l0, 3, b+8)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto F
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	f = ax
	goto l
G:
	if uint64(f) <= 18446743528248705023 {
		goto H
	}
	if h <= -493921239041 {
		goto I
	}
	if h != -493921239040 {
		goto J
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 32
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	m.StepsLeft = c - 1
	ah = Fn5390(m, l0, b+8, 10)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	e = ah
	goto a
m:
	if h != -489626271744 {
		goto G
	}
	e = base.I32_wrap_i64(f)
	goto a
H:
	m.StepsLeft = c - 1
	ac = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	c = m.StepsLeft
	e = ac
	goto a
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+2112))
	e = am
	goto a
I:
	if h == -532575944704 {
		goto E
	}
	if h != -515396075520 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	if base.I32_wrap_i64(f) != 0 {
		goto K
	}
	E = 544
L:
	af = *(*int32)(unsafe.Add(a, uint32(ae+E)))
	e = af
	goto a
K:
	E = 1876
	goto L
J:
	if h != -485331304448 {
		goto h
	}
	F = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, F)
	a = m.M
	c = m.StepsLeft
	e = F
	goto a
M:
	A = 0
	goto f
o:
	l = base.I32_wrap_i64(p)
	goto c
p:
	H = 24
	m.StepsLeft = c - 1
	at = Fn1672(m, l0, l2+H, d+H)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		goto M
	}
	ay = *(*int64)(unsafe.Add(a, uint32(d)+24))
	o = ay
	goto q
r:
	U = o << (uint(base.I64_extend_i32_u(y-I)) % 64)
	goto s
t:
	z = int32(int64(J&(L-K)) + int64(L))
	goto u
v:
	N = 0 - z
	goto w
}
func Fn1917(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, g, c, ed, x, H, aQ, h, i, I, ee, ag, aR, ah, aS, ef int32
	var aT, aU, eg, eh, ai, ei, ej, y, ek, aV, aj, z, aW, p, aX, aY int32
	var aZ, ak, a0, a1, a2, el, em, a3, a4, al, a5, a6, a7, a8, a9, en int32
	var ba, J, q, bb, bc, eo, am, an, K, bd, be, ep, eq, bf, bg, bh int32
	var bi, bj, ao, er, A, ap, es, aq, et, bk, L, bl, eu, ev, bm, ar int32
	var bn, ew, bo, bp, ex, ey, as, ez, eA, B, eB, bq, at, C, br, r int32
	var bs, bt, bu, au, bv, bw, bx, eC, eD, by, bz, av, bA, bB, bC, bD int32
	var bE, eE, bF, N, s, bG, bH, eF, aw, ax, O, bI, bJ, eG, eH, bK int32
	var bL, bM, bN, bO, ay, eI, D, bP, az, bQ, eJ, bR, bS, eK, eL, aA int32
	var eM, eN, E, eO, bT, aB, F, bU, t, bV, bW, bX, aC, bY, bZ, b0 int32
	var eP, eQ, b1, b2, aD, b3, b4, b5, b6, b7, eR, b8, P, u, b9, ca int32
	var eS, aE, aF, Q, cb, cc, eT, eU, cd, ce, cf, cg, ch, aG, eV, G int32
	var ci, aH, eW, cj, eX, ck, R, cl, e, cm, cn, co, cp, aI, cq, eY int32
	var aJ, aK, eZ, v, aL, e0, cr, aM, cs, ct, cu, w, e1, e2, e3, e4 int32
	var cv, e5, e6, f, cw, e7, e8, e9, fa, fb, aN, cx, fc, fd, fe, aO int32
	var ff, fg, fh, cy, S, cz int32
	var k, cA, cB, cC, cD, T, cE, cF, cG, cH, cI, cJ, l, U, cK, V int64
	var cL, cM, cN, cO, W, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, X, fi, j, c7, fj, c8, d, fk, c9 int64
	var da, db, dc, Y, dd, de, df, dg, dh, di, n, Z, dj, aa, dk, dl int64
	var dm, dn, ab, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, ac, dK, dL, dM, dN, dO, dP int64
	var o, ad, dQ, ae, dR, dS, dT, dU, af, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, fl, fm int64
	_, _ = e6, ff
	aP = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ed+88)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aQ == aP {
		goto u
	}
	h = H
	i = H
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if ee == 0 {
		v = i
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(h)))
	ag = I + 80
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	cA = *(*int64)(unsafe.Add(a, uint32(aR)))
	cB = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	ah = 0
	cC = int64(uint64(k+498216206336) >> 32)
	if uint64(cC) <= 3 {
		goto w
	}
	a7 = -1640531527
	A = (base.I32_wrap_i64(int64(uint64(k)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(k)*a7, int32(5))) * a7
b:
	ap = I + 16
	es = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = I + 56
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	bk = *(*int32)(unsafe.Add(a, uint32(es+int32(uint32(A*-1640531527)>>(uint(et)%32))<<2)))
	if bk == 0 {
		v = i
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	L = bk
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int64)(unsafe.Add(a, uint32(L)))
	if X != fi {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8397408
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = X
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + -4
	m.StepsLeft = b - 1
	Fn3522(m, g+-40, g+-16, g+-52)
	a = m.M
	b = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(h)))
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	fj = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if c7 == fj {
		goto z
	}
	c8 = c7
A:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ev != 0 {
		goto B
	}
	d = X
C:
	if j == d {
		goto i
	}
	fk = *(*int64)(unsafe.Add(a, uint32(L)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	c9 = *(*int64)(unsafe.Add(a, uint32(bm)))
	da = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	ar = 0
	db = int64(uint64(j+498216206336) >> 32)
	if uint64(db) <= 3 {
		goto D
	}
	bC = -1640531527
	D = (base.I32_wrap_i64(int64(uint64(j)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(j)*bC, int32(5))) * bC
c:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	dG = *(*int64)(unsafe.Add(a, uint32(bP)))
	dH = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	az = 0
	dI = int64(uint64(d+498216206336) >> 32)
	if uint64(dI) <= 3 {
		goto E
	}
	b5 = -1640531527
	G = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*b5, int32(5))) * b5
d:
	ci = -1640531527
	aH = 0
	eW = *(*int32)(unsafe.Add(a, uint32(ap)))
	cj = D * ci
	eX = *(*int32)(unsafe.Add(a, uint32(aq)))
	ck = *(*int32)(unsafe.Add(a, uint32(eW+int32(uint32(cj)>>(uint(eX)%32))<<2)))
	if ck == aH {
		e = aH
		goto j
	}
	fl = *(*int64)(unsafe.Add(a, uint32(h)))
	R = ck
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(R)))
	if fl == fm {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cl != 0 {
		R = cl
		goto F
	}
	e = aH
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(e))) = d
	cm = *(*int32)(unsafe.Add(a, uint32(aq)))
	cn = int32(uint32(cj) >> (uint(cm) % 32))
	co = int32(uint32(G*ci) >> (uint(cm) % 32))
	if cn == co {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ap)))
	aI = cp + cn<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e != cq {
		aI = cq + 16
		goto H
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY
	aJ = cp + co<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(e) < uint32(aK) {
		aJ = aK + 16
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
i:
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	eZ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if eZ == 0 {
		v = i
		goto a
	}
	if h != i {
		goto J
	}
K:
	v = i + 8
a:
	aL = h + 8
	e0 = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aL != e0+cr<<3 {
		h = aL
		i = v
		goto v
	}
	aM = cr
	cs = aL
	ct = v
L:
	cu = (cs - ct) >> 3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aM - cu
	if cu != aM {
		goto M
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = fh + 88
	S = *(*int32)(unsafe.Add(a, uint32(cy)))
	if S != 0 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(cy))) = 0
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
u:
	aM = aP
	cs = H + aQ<<3
	ct = H
	goto L
f:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	A = (int32(uint32(er)>>3)&1 ^ base.I32_rotl(ao, int32(5))) * -1640531527
	goto b
k:
	if uint32(p) <= uint32(q) {
		ao = J
		goto f
	}
	bb = 1
	bc = q + bb
	if q&bb != 0 {
		goto P
	}
	am = q
	an = J
Q:
	if bc == p {
		ao = an
		goto f
	}
	K = am + z
	bd = an
	be = am - p
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bf = 5
	bg = -1640531527
	bh = (ep ^ base.I32_rotl((eq^base.I32_rotl(bd, bf))*bg, bf)) * bg
	bi = 2
	bj = be + bi
	if bj != 0 {
		K = K + bi
		bd = bh
		be = bj
		goto R
	}
	ao = bh
	goto f
l:
	J = ba
	q = (p-1)&-4 + 4
	goto k
m:
	en = *(*int32)(unsafe.Add(a, uint32(a8+z)))
	ba = (en ^ base.I32_rotl(a9, int32(5))) * -1640531527
	goto l
S:
	if aZ&aY == 0 {
		ba = al
		goto l
	}
	a8 = a5
	a9 = al
	goto m
w:
	switch base.I32_wrap_i64(cC) - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
	cD = cB ^ 7237128888997146477
	T = 13
	cE = cD + (cA ^ 8317987319222330741)
	cF = base.I64_rotl(cD, T) ^ cE
	cG = k & 4294967295
	cH = cG ^ cB ^ 8387220255154660723
	cI = cH + (cA ^ 7816392313619706465)
	cJ = cF + cI
	l = 32
	U = 16
	cK = cI ^ base.I64_rotl(cH, U)
	V = 21
	cL = cK + base.I64_rotl(cE, l)
	cM = base.I64_rotl(cK, V) ^ cL
	cN = base.I64_rotl(cJ, l) ^ 255 + cM
	cO = cN ^ base.I64_rotl(cM, U)
	W = 17
	cP = cJ ^ base.I64_rotl(cF, W)
	cQ = cP + (cL ^ cG)
	cR = cO + base.I64_rotl(cQ, l)
	cS = base.I64_rotl(cO, V) ^ cR
	cT = base.I64_rotl(cP, T) ^ cQ
	cU = cN + cT
	cV = cS + base.I64_rotl(cU, l)
	cW = cU ^ base.I64_rotl(cT, W)
	cX = cW + cR
	cY = base.I64_rotl(cW, T) ^ cX
	cZ = cV + cY
	c0 = cZ ^ base.I64_rotl(cY, W)
	c1 = base.I64_rotl(cS, U) ^ cV
	c2 = c1 + base.I64_rotl(cX, l)
	c3 = base.I64_rotl(c0, T) ^ (c0 + c2)
	c4 = base.I64_rotl(c1, V) ^ c2
	c5 = c4 + base.I64_rotl(cZ, l)
	c6 = c5 + c3
	A = base.I32_wrap_i64(base.I64_rotl(c3, W) ^ int64(uint64(c6)>>(uint(l)%64)) ^ base.I64_rotl(base.I64_rotl(c4, U)^c5, V) ^ c6)
	goto b
T:
	ai = base.I32_wrap_i64(k)
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if ei&1 != 0 {
		goto W
	}
	y = ai
X:
	ek = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(aV) < 3 {
		goto Y
	}
	aj = ek
Z:
	if aj != 0 {
		goto aa
	}
	z = 4
ab:
	aW = 0
	p = aV << 2
	if p == aW {
		J = ah
		q = aW
		goto k
	}
	aX = int32(uint32(p-1) >> 2)
	if aX == 0 {
		goto ac
	}
	aY = 1
	aZ = aX + aY
	ak = 0
	a0 = ah
	a1 = aZ & 2147483646
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = ak + z
	el = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	em = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = 5
	a4 = -1640531527
	al = (el ^ base.I32_rotl((em^base.I32_rotl(a0, a3))*a4, a3)) * a4
	a5 = ak + 8
	a6 = a1 - 2
	if a6 != 0 {
		ak = a5
		a0 = al
		a1 = a6
		goto ad
	}
	goto S
V:
	eh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))+8))
	A = eh
	goto b
U:
	aS = base.I32_wrap_i64(k)
	ef = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 192
	if ef&aT == aT {
		goto ae
	}
	aU = 20
af:
	eg = *(*int32)(unsafe.Add(a, uint32(aS+aU)))
	A = eg
	goto b
ae:
	aU = 28
	goto af
W:
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	y = ej & -8
	goto X
Y:
	aj = y + 8
	goto Z
aa:
	z = aj
	goto ab
ac:
	a8 = 0
	a9 = ah
	goto m
P:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(q+z))))
	am = bc
	an = (eo ^ base.I32_rotl(J, int32(5))) * -1640531527
	goto Q
y:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bl != 0 {
		L = bl
		goto x
	}
	v = i
	goto a
z:
	c8 = X
	goto A
B:
	d = c8
	goto C
g:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	D = (int32(uint32(eI)>>3)&1 ^ base.I32_rotl(ay, int32(5))) * -1640531527
	goto c
n:
	if uint32(r) <= uint32(s) {
		ay = N
		goto g
	}
	bG = 1
	bH = s + bG
	if s&bG != 0 {
		goto ag
	}
	aw = s
	ax = N
ah:
	if bH == r {
		ay = ax
		goto g
	}
	O = aw + C
	bI = ax
	bJ = aw - r
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bK = 5
	bL = -1640531527
	bM = (eG ^ base.I32_rotl((eH^base.I32_rotl(bI, bK))*bL, bK)) * bL
	bN = 2
	bO = bJ + bN
	if bO != 0 {
		O = O + bN
		bI = bM
		bJ = bO
		goto ai
	}
	ay = bM
	goto g
o:
	N = bF
	s = (r-1)&-4 + 4
	goto n
p:
	eE = *(*int32)(unsafe.Add(a, uint32(bD+C)))
	bF = (eE ^ base.I32_rotl(bE, int32(5))) * -1640531527
	goto o
aj:
	if bu&bt == 0 {
		bF = av
		goto o
	}
	bD = bA
	bE = av
	goto p
D:
	switch base.I32_wrap_i64(db) - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
	}
	dc = da ^ 7237128888997146477
	Y = 13
	dd = dc + (c9 ^ 8317987319222330741)
	de = base.I64_rotl(dc, Y) ^ dd
	df = j & 4294967295
	dg = df ^ da ^ 8387220255154660723
	dh = dg + (c9 ^ 7816392313619706465)
	di = de + dh
	n = 32
	Z = 16
	dj = dh ^ base.I64_rotl(dg, Z)
	aa = 21
	dk = dj + base.I64_rotl(dd, n)
	dl = base.I64_rotl(dj, aa) ^ dk
	dm = base.I64_rotl(di, n) ^ 255 + dl
	dn = dm ^ base.I64_rotl(dl, Z)
	ab = 17
	do = di ^ base.I64_rotl(de, ab)
	dp = do + (dk ^ df)
	dq = dn + base.I64_rotl(dp, n)
	dr = base.I64_rotl(dn, aa) ^ dq
	ds = base.I64_rotl(do, Y) ^ dp
	dt = dm + ds
	du = dr + base.I64_rotl(dt, n)
	dv = dt ^ base.I64_rotl(ds, ab)
	dw = dv + dq
	dx = base.I64_rotl(dv, Y) ^ dw
	dy = du + dx
	dz = dy ^ base.I64_rotl(dx, ab)
	dA = base.I64_rotl(dr, Z) ^ du
	dB = dA + base.I64_rotl(dw, n)
	dC = base.I64_rotl(dz, Y) ^ (dz + dB)
	dD = base.I64_rotl(dA, aa) ^ dB
	dE = dD + base.I64_rotl(dy, n)
	dF = dE + dC
	D = base.I32_wrap_i64(base.I64_rotl(dC, ab) ^ int64(uint64(dF)>>(uint(n)%64)) ^ base.I64_rotl(base.I64_rotl(dD, Z)^dE, aa) ^ dF)
	goto c
ak:
	as = base.I32_wrap_i64(j)
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if ez&1 != 0 {
		goto an
	}
	B = as
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(bq) < 3 {
		goto ap
	}
	at = eB
aq:
	if at != 0 {
		goto ar
	}
	C = 4
as:
	br = 0
	r = bq << 2
	if r == br {
		N = ar
		s = br
		goto n
	}
	bs = int32(uint32(r-1) >> 2)
	if bs == 0 {
		goto at
	}
	bt = 1
	bu = bs + bt
	au = 0
	bv = ar
	bw = bu & 2147483646
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = au + C
	eC = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = 5
	bz = -1640531527
	av = (eC ^ base.I32_rotl((eD^base.I32_rotl(bv, by))*bz, by)) * bz
	bA = au + 8
	bB = bw - 2
	if bB != 0 {
		au = bA
		bv = av
		bw = bB
		goto au
	}
	goto aj
am:
	ey = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))+8))
	D = ey
	goto c
al:
	bn = base.I32_wrap_i64(j)
	ew = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = 192
	if ew&bo == bo {
		goto av
	}
	bp = 20
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(bn+bp)))
	D = ex
	goto c
av:
	bp = 28
	goto aw
an:
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	B = eA & -8
	goto ao
ap:
	at = B + 8
	goto aq
ar:
	C = at
	goto as
at:
	bD = 0
	bE = ar
	goto p
ag:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(s+C))))
	aw = bH
	ax = (eF ^ base.I32_rotl(N, int32(5))) * -1640531527
	goto ah
h:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	G = (int32(uint32(eV)>>3)&1 ^ base.I32_rotl(aG, int32(5))) * -1640531527
	goto d
q:
	if uint32(t) <= uint32(u) {
		aG = P
		goto h
	}
	b9 = 1
	ca = u + b9
	if u&b9 != 0 {
		goto ax
	}
	aE = u
	aF = P
ay:
	if ca == t {
		aG = aF
		goto h
	}
	Q = aE + F
	cb = aF
	cc = aE - t
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cd = 5
	ce = -1640531527
	cf = (eT ^ base.I32_rotl((eU^base.I32_rotl(cb, cd))*ce, cd)) * ce
	cg = 2
	ch = cc + cg
	if ch != 0 {
		Q = Q + cg
		cb = cf
		cc = ch
		goto az
	}
	aG = cf
	goto h
r:
	P = b8
	u = (t-1)&-4 + 4
	goto q
s:
	eR = *(*int32)(unsafe.Add(a, uint32(b6+F)))
	b8 = (eR ^ base.I32_rotl(b7, int32(5))) * -1640531527
	goto r
aA:
	if bX&bW == 0 {
		b8 = aD
		goto r
	}
	b6 = b3
	b7 = aD
	goto s
E:
	switch base.I32_wrap_i64(dI) - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	dJ = dH ^ 7237128888997146477
	ac = 13
	dK = dJ + (dG ^ 8317987319222330741)
	dL = base.I64_rotl(dJ, ac) ^ dK
	dM = d & 4294967295
	dN = dM ^ dH ^ 8387220255154660723
	dO = dN + (dG ^ 7816392313619706465)
	dP = dL + dO
	o = 32
	ad = 16
	dQ = dO ^ base.I64_rotl(dN, ad)
	ae = 21
	dR = dQ + base.I64_rotl(dK, o)
	dS = base.I64_rotl(dQ, ae) ^ dR
	dT = base.I64_rotl(dP, o) ^ 255 + dS
	dU = dT ^ base.I64_rotl(dS, ad)
	af = 17
	dV = dP ^ base.I64_rotl(dL, af)
	dW = dV + (dR ^ dM)
	dX = dU + base.I64_rotl(dW, o)
	dY = base.I64_rotl(dU, ae) ^ dX
	dZ = base.I64_rotl(dV, ac) ^ dW
	d0 = dT + dZ
	d1 = dY + base.I64_rotl(d0, o)
	d2 = d0 ^ base.I64_rotl(dZ, af)
	d3 = d2 + dX
	d4 = base.I64_rotl(d2, ac) ^ d3
	d5 = d1 + d4
	d6 = d5 ^ base.I64_rotl(d4, af)
	d7 = base.I64_rotl(dY, ad) ^ d1
	d8 = d7 + base.I64_rotl(d3, o)
	d9 = base.I64_rotl(d6, ac) ^ (d6 + d8)
	ea = base.I64_rotl(d7, ae) ^ d8
	eb = ea + base.I64_rotl(d5, o)
	ec = eb + d9
	G = base.I32_wrap_i64(base.I64_rotl(d9, af) ^ int64(uint64(ec)>>(uint(o)%64)) ^ base.I64_rotl(base.I64_rotl(ea, ad)^eb, ae) ^ ec)
	goto d
aB:
	aA = base.I32_wrap_i64(d)
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	if eM&1 != 0 {
		goto aE
	}
	E = aA
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(bT) < 3 {
		goto aG
	}
	aB = eO
aH:
	if aB != 0 {
		goto aI
	}
	F = 4
aJ:
	bU = 0
	t = bT << 2
	if t == bU {
		P = az
		u = bU
		goto q
	}
	bV = int32(uint32(t-1) >> 2)
	if bV == 0 {
		goto aK
	}
	bW = 1
	bX = bV + bW
	aC = 0
	bY = az
	bZ = bX & 2147483646
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = aC + F
	eP = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = 5
	b2 = -1640531527
	aD = (eP ^ base.I32_rotl((eQ^base.I32_rotl(bY, b1))*b2, b1)) * b2
	b3 = aC + 8
	b4 = bZ - 2
	if b4 != 0 {
		aC = b3
		bY = aD
		bZ = b4
		goto aL
	}
	goto aA
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	G = eL
	goto d
aC:
	bQ = base.I32_wrap_i64(d)
	eJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = 192
	if eJ&bR == bR {
		goto aM
	}
	bS = 20
aN:
	eK = *(*int32)(unsafe.Add(a, uint32(bQ+bS)))
	G = eK
	goto d
aM:
	bS = 28
	goto aN
aE:
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	E = eN & -8
	goto aF
aG:
	aB = E + 8
	goto aH
aI:
	F = aB
	goto aJ
aK:
	b6 = 0
	b7 = az
	goto s
ax:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(u+F))))
	aE = ca
	aF = (eS ^ base.I32_rotl(P, int32(5))) * -1640531527
	goto ay
G:
	e = R
	goto j
J:
	*(*int64)(unsafe.Add(a, uint32(i))) = d
	goto K
M:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25375560
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
	if e2 != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	e3 = Fn11090(m, w+7108, g+-40, 25375560)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto e
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
	if e4 == 0 {
		goto aO
	}
aP:
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+144))
	e7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+968))
	if e8 == 3 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if e9 != 99 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = fb - 1
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cx) <= uint32(aN) {
		goto aQ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+aN<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 18
	*(*int32)(unsafe.Add(a, uint32(f))) = fd - -1048576
	fe = *(*int32)(unsafe.Add(a, uint32(cw)))
	aO = *(*int32)(unsafe.Add(a, uint32(fe)+68))
	ff = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aO)+1260)), base.Ui32(int32(1))))
	fg = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aO)+1276)), uint32(fg))
	m.StepsLeft = b - 1
	Fn7353(m, aO)
	a = m.M
	b = m.StepsLeft
t:
	goto e
aO:
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))) = uint8(cv)
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	e6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e5)+2284)), base.Ui32(cv)))
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10874(m, aN, cx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if cz != S+16 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto O
aR:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto aS
}
func Fn1921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, f, c, ed, x, H, aQ, g, h, I, ee, af, aR, ag, aS, ef int32
	var aT, aU, eg, eh, ah, ei, ej, y, ek, aV, ai, z, aW, p, aX, aY int32
	var aZ, aj, a0, a1, a2, el, em, a3, a4, ak, a5, a6, a7, a8, a9, en int32
	var ba, J, q, bb, bc, eo, al, am, K, bd, be, ep, eq, bf, bg, bh int32
	var bi, bj, an, er, A, ao, es, ap, et, bk, aq, bl, eu, ev, bm, ar int32
	var bn, ew, bo, bp, ex, ey, as, ez, eA, B, eB, bq, at, C, br, r int32
	var bs, bt, bu, au, bv, bw, bx, eC, eD, by, bz, av, bA, bB, bC, bD int32
	var bE, eE, bF, L, s, bG, bH, eF, aw, ax, N, bI, bJ, eG, eH, bK int32
	var bL, bM, bN, bO, ay, eI, D, bP, az, bQ, eJ, bR, bS, eK, eL, aA int32
	var eM, eN, E, eO, bT, aB, F, bU, t, bV, bW, bX, aC, bY, bZ, b0 int32
	var eP, eQ, b1, b2, aD, b3, b4, b5, b6, b7, eR, b8, O, u, b9, ca int32
	var eS, aE, aF, P, cb, cc, eT, eU, cd, ce, cf, cg, ch, aG, eV, G int32
	var ci, aH, eW, cj, eX, ck, Q, cl, i, cm, cn, co, cp, aI, cq, eY int32
	var aJ, aK, eZ, v, aL, e0, cr, aM, cs, ct, cu, w, e1, e2, e3, e4 int32
	var cv, e5, e6, e, cw, e7, e8, e9, fa, fb, aN, cx, fc, fd, fe, aO int32
	var ff, fg, fh, cy, R, cz int32
	var k, cA, cB, cC, cD, S, cE, cF, cG, cH, cI, cJ, l, T, cK, U int64
	var cL, cM, cN, cO, V, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, W, fi, j, c7, fj, c8, d, c9, da int64
	var db, dc, X, dd, de, df, dg, dh, di, n, Y, dj, Z, dk, dl, dm int64
	var dn, aa, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, ab, dK, dL, dM, dN, dO, dP, o int64
	var ac, dQ, ad, dR, dS, dT, dU, ae, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, fk, fl int64
	_, _ = e6, ff
	aP = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ed+88)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aQ == aP {
		goto u
	}
	g = H
	h = H
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if ee == 0 {
		v = h
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(g)))
	af = I + 80
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	cA = *(*int64)(unsafe.Add(a, uint32(aR)))
	cB = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	ag = 0
	cC = int64(uint64(k+498216206336) >> 32)
	if uint64(cC) <= 3 {
		goto w
	}
	a7 = -1640531527
	A = (base.I32_wrap_i64(int64(uint64(k)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(k)*a7, int32(5))) * a7
b:
	ao = I + 16
	es = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = I + 56
	et = *(*int32)(unsafe.Add(a, uint32(ap)))
	bk = *(*int32)(unsafe.Add(a, uint32(es+int32(uint32(A*-1640531527)>>(uint(et)%32))<<2)))
	if bk == 0 {
		v = h
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(g)))
	aq = bk
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int64)(unsafe.Add(a, uint32(aq)))
	if W != fi {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8397408
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = W
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + -4
	m.StepsLeft = b - 1
	Fn3522(m, f+-40, f+-16, f+-52)
	a = m.M
	b = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(g)))
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	fj = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if c7 == fj {
		goto z
	}
	c8 = c7
A:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ev != 0 {
		goto B
	}
	d = W
C:
	if j == d {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	c9 = *(*int64)(unsafe.Add(a, uint32(bm)))
	da = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	ar = 0
	db = int64(uint64(j+498216206336) >> 32)
	if uint64(db) <= 3 {
		goto D
	}
	bC = -1640531527
	D = (base.I32_wrap_i64(int64(uint64(j)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(j)*bC, int32(5))) * bC
c:
	bP = *(*int32)(unsafe.Add(a, uint32(af)))
	dG = *(*int64)(unsafe.Add(a, uint32(bP)))
	dH = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	az = 0
	dI = int64(uint64(d+498216206336) >> 32)
	if uint64(dI) <= 3 {
		goto E
	}
	b5 = -1640531527
	G = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*b5, int32(5))) * b5
d:
	ci = -1640531527
	aH = 0
	eW = *(*int32)(unsafe.Add(a, uint32(ao)))
	cj = D * ci
	eX = *(*int32)(unsafe.Add(a, uint32(ap)))
	ck = *(*int32)(unsafe.Add(a, uint32(eW+int32(uint32(cj)>>(uint(eX)%32))<<2)))
	if ck == aH {
		i = aH
		goto j
	}
	fk = *(*int64)(unsafe.Add(a, uint32(g)))
	Q = ck
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int64)(unsafe.Add(a, uint32(Q)))
	if fk == fl {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cl != 0 {
		Q = cl
		goto F
	}
	i = aH
j:
	*(*int64)(unsafe.Add(a, uint32(i))) = d
	cm = *(*int32)(unsafe.Add(a, uint32(ap)))
	cn = int32(uint32(cj) >> (uint(cm) % 32))
	co = int32(uint32(G*ci) >> (uint(cm) % 32))
	if cn == co {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	aI = cp + cn<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i != cq {
		aI = cq + 8
		goto H
	}
	eY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY
	aJ = cp + co<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(i) < uint32(aK) {
		aJ = aK + 8
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = d
	eZ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if eZ == 0 {
		v = h
		goto a
	}
	if g != h {
		goto J
	}
K:
	v = h + 8
a:
	aL = g + 8
	e0 = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aL != e0+cr<<3 {
		g = aL
		h = v
		goto v
	}
	aM = cr
	cs = aL
	ct = v
L:
	cu = (cs - ct) >> 3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aM - cu
	if cu != aM {
		goto M
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = fh + 88
	R = *(*int32)(unsafe.Add(a, uint32(cy)))
	if R != 0 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(cy))) = 0
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
u:
	aM = aP
	cs = H + aQ<<3
	ct = H
	goto L
f:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	A = (int32(uint32(er)>>3)&1 ^ base.I32_rotl(an, int32(5))) * -1640531527
	goto b
k:
	if uint32(p) <= uint32(q) {
		an = J
		goto f
	}
	bb = 1
	bc = q + bb
	if q&bb != 0 {
		goto P
	}
	al = q
	am = J
Q:
	if bc == p {
		an = am
		goto f
	}
	K = al + z
	bd = am
	be = al - p
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bf = 5
	bg = -1640531527
	bh = (ep ^ base.I32_rotl((eq^base.I32_rotl(bd, bf))*bg, bf)) * bg
	bi = 2
	bj = be + bi
	if bj != 0 {
		K = K + bi
		bd = bh
		be = bj
		goto R
	}
	an = bh
	goto f
l:
	J = ba
	q = (p-1)&-4 + 4
	goto k
m:
	en = *(*int32)(unsafe.Add(a, uint32(a8+z)))
	ba = (en ^ base.I32_rotl(a9, int32(5))) * -1640531527
	goto l
S:
	if aZ&aY == 0 {
		ba = ak
		goto l
	}
	a8 = a5
	a9 = ak
	goto m
w:
	switch base.I32_wrap_i64(cC) - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
	cD = cB ^ 7237128888997146477
	S = 13
	cE = cD + (cA ^ 8317987319222330741)
	cF = base.I64_rotl(cD, S) ^ cE
	cG = k & 4294967295
	cH = cG ^ cB ^ 8387220255154660723
	cI = cH + (cA ^ 7816392313619706465)
	cJ = cF + cI
	l = 32
	T = 16
	cK = cI ^ base.I64_rotl(cH, T)
	U = 21
	cL = cK + base.I64_rotl(cE, l)
	cM = base.I64_rotl(cK, U) ^ cL
	cN = base.I64_rotl(cJ, l) ^ 255 + cM
	cO = cN ^ base.I64_rotl(cM, T)
	V = 17
	cP = cJ ^ base.I64_rotl(cF, V)
	cQ = cP + (cL ^ cG)
	cR = cO + base.I64_rotl(cQ, l)
	cS = base.I64_rotl(cO, U) ^ cR
	cT = base.I64_rotl(cP, S) ^ cQ
	cU = cN + cT
	cV = cS + base.I64_rotl(cU, l)
	cW = cU ^ base.I64_rotl(cT, V)
	cX = cW + cR
	cY = base.I64_rotl(cW, S) ^ cX
	cZ = cV + cY
	c0 = cZ ^ base.I64_rotl(cY, V)
	c1 = base.I64_rotl(cS, T) ^ cV
	c2 = c1 + base.I64_rotl(cX, l)
	c3 = base.I64_rotl(c0, S) ^ (c0 + c2)
	c4 = base.I64_rotl(c1, U) ^ c2
	c5 = c4 + base.I64_rotl(cZ, l)
	c6 = c5 + c3
	A = base.I32_wrap_i64(base.I64_rotl(c3, V) ^ int64(uint64(c6)>>(uint(l)%64)) ^ base.I64_rotl(base.I64_rotl(c4, T)^c5, U) ^ c6)
	goto b
T:
	ah = base.I32_wrap_i64(k)
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if ei&1 != 0 {
		goto W
	}
	y = ah
X:
	ek = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(aV) < 3 {
		goto Y
	}
	ai = ek
Z:
	if ai != 0 {
		goto aa
	}
	z = 4
ab:
	aW = 0
	p = aV << 2
	if p == aW {
		J = ag
		q = aW
		goto k
	}
	aX = int32(uint32(p-1) >> 2)
	if aX == 0 {
		goto ac
	}
	aY = 1
	aZ = aX + aY
	aj = 0
	a0 = ag
	a1 = aZ & 2147483646
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = aj + z
	el = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	em = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = 5
	a4 = -1640531527
	ak = (el ^ base.I32_rotl((em^base.I32_rotl(a0, a3))*a4, a3)) * a4
	a5 = aj + 8
	a6 = a1 - 2
	if a6 != 0 {
		aj = a5
		a0 = ak
		a1 = a6
		goto ad
	}
	goto S
V:
	eh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))+8))
	A = eh
	goto b
U:
	aS = base.I32_wrap_i64(k)
	ef = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 192
	if ef&aT == aT {
		goto ae
	}
	aU = 20
af:
	eg = *(*int32)(unsafe.Add(a, uint32(aS+aU)))
	A = eg
	goto b
ae:
	aU = 28
	goto af
W:
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	y = ej & -8
	goto X
Y:
	ai = y + 8
	goto Z
aa:
	z = ai
	goto ab
ac:
	a8 = 0
	a9 = ag
	goto m
P:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(q+z))))
	al = bc
	am = (eo ^ base.I32_rotl(J, int32(5))) * -1640531527
	goto Q
y:
	bl = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bl != 0 {
		aq = bl
		goto x
	}
	v = h
	goto a
z:
	c8 = W
	goto A
B:
	d = c8
	goto C
g:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	D = (int32(uint32(eI)>>3)&1 ^ base.I32_rotl(ay, int32(5))) * -1640531527
	goto c
n:
	if uint32(r) <= uint32(s) {
		ay = L
		goto g
	}
	bG = 1
	bH = s + bG
	if s&bG != 0 {
		goto ag
	}
	aw = s
	ax = L
ah:
	if bH == r {
		ay = ax
		goto g
	}
	N = aw + C
	bI = ax
	bJ = aw - r
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bK = 5
	bL = -1640531527
	bM = (eG ^ base.I32_rotl((eH^base.I32_rotl(bI, bK))*bL, bK)) * bL
	bN = 2
	bO = bJ + bN
	if bO != 0 {
		N = N + bN
		bI = bM
		bJ = bO
		goto ai
	}
	ay = bM
	goto g
o:
	L = bF
	s = (r-1)&-4 + 4
	goto n
p:
	eE = *(*int32)(unsafe.Add(a, uint32(bD+C)))
	bF = (eE ^ base.I32_rotl(bE, int32(5))) * -1640531527
	goto o
aj:
	if bu&bt == 0 {
		bF = av
		goto o
	}
	bD = bA
	bE = av
	goto p
D:
	switch base.I32_wrap_i64(db) - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
	}
	dc = da ^ 7237128888997146477
	X = 13
	dd = dc + (c9 ^ 8317987319222330741)
	de = base.I64_rotl(dc, X) ^ dd
	df = j & 4294967295
	dg = df ^ da ^ 8387220255154660723
	dh = dg + (c9 ^ 7816392313619706465)
	di = de + dh
	n = 32
	Y = 16
	dj = dh ^ base.I64_rotl(dg, Y)
	Z = 21
	dk = dj + base.I64_rotl(dd, n)
	dl = base.I64_rotl(dj, Z) ^ dk
	dm = base.I64_rotl(di, n) ^ 255 + dl
	dn = dm ^ base.I64_rotl(dl, Y)
	aa = 17
	do = di ^ base.I64_rotl(de, aa)
	dp = do + (dk ^ df)
	dq = dn + base.I64_rotl(dp, n)
	dr = base.I64_rotl(dn, Z) ^ dq
	ds = base.I64_rotl(do, X) ^ dp
	dt = dm + ds
	du = dr + base.I64_rotl(dt, n)
	dv = dt ^ base.I64_rotl(ds, aa)
	dw = dv + dq
	dx = base.I64_rotl(dv, X) ^ dw
	dy = du + dx
	dz = dy ^ base.I64_rotl(dx, aa)
	dA = base.I64_rotl(dr, Y) ^ du
	dB = dA + base.I64_rotl(dw, n)
	dC = base.I64_rotl(dz, X) ^ (dz + dB)
	dD = base.I64_rotl(dA, Z) ^ dB
	dE = dD + base.I64_rotl(dy, n)
	dF = dE + dC
	D = base.I32_wrap_i64(base.I64_rotl(dC, aa) ^ int64(uint64(dF)>>(uint(n)%64)) ^ base.I64_rotl(base.I64_rotl(dD, Y)^dE, Z) ^ dF)
	goto c
ak:
	as = base.I32_wrap_i64(j)
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if ez&1 != 0 {
		goto an
	}
	B = as
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(bq) < 3 {
		goto ap
	}
	at = eB
aq:
	if at != 0 {
		goto ar
	}
	C = 4
as:
	br = 0
	r = bq << 2
	if r == br {
		L = ar
		s = br
		goto n
	}
	bs = int32(uint32(r-1) >> 2)
	if bs == 0 {
		goto at
	}
	bt = 1
	bu = bs + bt
	au = 0
	bv = ar
	bw = bu & 2147483646
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = au + C
	eC = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = 5
	bz = -1640531527
	av = (eC ^ base.I32_rotl((eD^base.I32_rotl(bv, by))*bz, by)) * bz
	bA = au + 8
	bB = bw - 2
	if bB != 0 {
		au = bA
		bv = av
		bw = bB
		goto au
	}
	goto aj
am:
	ey = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))+8))
	D = ey
	goto c
al:
	bn = base.I32_wrap_i64(j)
	ew = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = 192
	if ew&bo == bo {
		goto av
	}
	bp = 20
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(bn+bp)))
	D = ex
	goto c
av:
	bp = 28
	goto aw
an:
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	B = eA & -8
	goto ao
ap:
	at = B + 8
	goto aq
ar:
	C = at
	goto as
at:
	bD = 0
	bE = ar
	goto p
ag:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(s+C))))
	aw = bH
	ax = (eF ^ base.I32_rotl(L, int32(5))) * -1640531527
	goto ah
h:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	G = (int32(uint32(eV)>>3)&1 ^ base.I32_rotl(aG, int32(5))) * -1640531527
	goto d
q:
	if uint32(t) <= uint32(u) {
		aG = O
		goto h
	}
	b9 = 1
	ca = u + b9
	if u&b9 != 0 {
		goto ax
	}
	aE = u
	aF = O
ay:
	if ca == t {
		aG = aF
		goto h
	}
	P = aE + F
	cb = aF
	cc = aE - t
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cd = 5
	ce = -1640531527
	cf = (eT ^ base.I32_rotl((eU^base.I32_rotl(cb, cd))*ce, cd)) * ce
	cg = 2
	ch = cc + cg
	if ch != 0 {
		P = P + cg
		cb = cf
		cc = ch
		goto az
	}
	aG = cf
	goto h
r:
	O = b8
	u = (t-1)&-4 + 4
	goto q
s:
	eR = *(*int32)(unsafe.Add(a, uint32(b6+F)))
	b8 = (eR ^ base.I32_rotl(b7, int32(5))) * -1640531527
	goto r
aA:
	if bX&bW == 0 {
		b8 = aD
		goto r
	}
	b6 = b3
	b7 = aD
	goto s
E:
	switch base.I32_wrap_i64(dI) - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	dJ = dH ^ 7237128888997146477
	ab = 13
	dK = dJ + (dG ^ 8317987319222330741)
	dL = base.I64_rotl(dJ, ab) ^ dK
	dM = d & 4294967295
	dN = dM ^ dH ^ 8387220255154660723
	dO = dN + (dG ^ 7816392313619706465)
	dP = dL + dO
	o = 32
	ac = 16
	dQ = dO ^ base.I64_rotl(dN, ac)
	ad = 21
	dR = dQ + base.I64_rotl(dK, o)
	dS = base.I64_rotl(dQ, ad) ^ dR
	dT = base.I64_rotl(dP, o) ^ 255 + dS
	dU = dT ^ base.I64_rotl(dS, ac)
	ae = 17
	dV = dP ^ base.I64_rotl(dL, ae)
	dW = dV + (dR ^ dM)
	dX = dU + base.I64_rotl(dW, o)
	dY = base.I64_rotl(dU, ad) ^ dX
	dZ = base.I64_rotl(dV, ab) ^ dW
	d0 = dT + dZ
	d1 = dY + base.I64_rotl(d0, o)
	d2 = d0 ^ base.I64_rotl(dZ, ae)
	d3 = d2 + dX
	d4 = base.I64_rotl(d2, ab) ^ d3
	d5 = d1 + d4
	d6 = d5 ^ base.I64_rotl(d4, ae)
	d7 = base.I64_rotl(dY, ac) ^ d1
	d8 = d7 + base.I64_rotl(d3, o)
	d9 = base.I64_rotl(d6, ab) ^ (d6 + d8)
	ea = base.I64_rotl(d7, ad) ^ d8
	eb = ea + base.I64_rotl(d5, o)
	ec = eb + d9
	G = base.I32_wrap_i64(base.I64_rotl(d9, ae) ^ int64(uint64(ec)>>(uint(o)%64)) ^ base.I64_rotl(base.I64_rotl(ea, ac)^eb, ad) ^ ec)
	goto d
aB:
	aA = base.I32_wrap_i64(d)
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	if eM&1 != 0 {
		goto aE
	}
	E = aA
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(bT) < 3 {
		goto aG
	}
	aB = eO
aH:
	if aB != 0 {
		goto aI
	}
	F = 4
aJ:
	bU = 0
	t = bT << 2
	if t == bU {
		O = az
		u = bU
		goto q
	}
	bV = int32(uint32(t-1) >> 2)
	if bV == 0 {
		goto aK
	}
	bW = 1
	bX = bV + bW
	aC = 0
	bY = az
	bZ = bX & 2147483646
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = aC + F
	eP = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = 5
	b2 = -1640531527
	aD = (eP ^ base.I32_rotl((eQ^base.I32_rotl(bY, b1))*b2, b1)) * b2
	b3 = aC + 8
	b4 = bZ - 2
	if b4 != 0 {
		aC = b3
		bY = aD
		bZ = b4
		goto aL
	}
	goto aA
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	G = eL
	goto d
aC:
	bQ = base.I32_wrap_i64(d)
	eJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = 192
	if eJ&bR == bR {
		goto aM
	}
	bS = 20
aN:
	eK = *(*int32)(unsafe.Add(a, uint32(bQ+bS)))
	G = eK
	goto d
aM:
	bS = 28
	goto aN
aE:
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	E = eN & -8
	goto aF
aG:
	aB = E + 8
	goto aH
aI:
	F = aB
	goto aJ
aK:
	b6 = 0
	b7 = az
	goto s
ax:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(u+F))))
	aE = ca
	aF = (eS ^ base.I32_rotl(O, int32(5))) * -1640531527
	goto ay
G:
	i = Q
	goto j
J:
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	goto K
M:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25375608
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
	if e2 != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	e3 = Fn11090(m, w+7108, f+-40, 25375608)
	a = m.M
	b = m.StepsLeft
	if e3 != 1 {
		goto e
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
	if e4 == 0 {
		goto aO
	}
aP:
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+144))
	e7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+968))
	if e8 == 3 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if e9 != 99 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = fb - 1
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(cx) <= uint32(aN) {
		goto aQ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+aN<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 18
	*(*int32)(unsafe.Add(a, uint32(e))) = fd - -1048576
	fe = *(*int32)(unsafe.Add(a, uint32(cw)))
	aO = *(*int32)(unsafe.Add(a, uint32(fe)+68))
	ff = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aO)+1260)), base.Ui32(int32(1))))
	fg = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aO)+1276)), uint32(fg))
	m.StepsLeft = b - 1
	Fn7353(m, aO)
	a = m.M
	b = m.StepsLeft
t:
	goto e
aO:
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))) = uint8(cv)
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	e6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e5)+2284)), base.Ui32(cv)))
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10874(m, aN, cx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cz = *(*int32)(unsafe.Add(a, uint32(R)))
	if cz != R+16 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto O
aR:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto aS
}
func Fn1989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bv, c, bw, G, bx, by, bz, ar, bA, e, bB, as, bC, bD, bE int32
	var at, bF, bG, bH, bI, H, au, n, av, B, bJ, bK, aw, bL, bM, f int32
	var bN, ax, bO, bP, bQ, ay, bR, bS, bT, bU, I, az, o, aA, k, bV int32
	var bW, l, w, C, g, aB, p, aC, bX, bY, aD, J, K, L, aE, bZ int32
	var b0, b1, b2, b3, x, h, aF, q, aG, b4, b5, aH, N, O, P, aI int32
	var b6, b7, b8, b9, ca, y, i, aJ, r, aK, cb, cc, aL, Q, R, S int32
	var aM, cd, ce, cf, cg, ch, z, j, aN, s, aO, ci, cj, aP, T, U int32
	var V, aQ, ck, cl, cm, cn, co, cp, aR, D, aS, aT, aU, cq, aV, W int32
	var cr, d, cs, X, t, aW, Y, ct, cu, cv, aX, aY, aZ, a0, Z, a1 int32
	var a2, cw, cx, E, aa, cy, cz, cA, a3, cB, ab, cC, cD, a4, cE, cF int32
	var cG, a5, cH, u, cI, ac, a6, cJ, ad, cK, ae, a7, cL, af, a8, a9 int32
	var cM, cN, ag, cO, ba, bb, A, cP, cQ, ah, cR, cS, cT, cU, ai, cV int32
	var cW, bc, bd, cX, cY, cZ, be, bf, bg, c0, c1, c2, F, c3, c4, aj int32
	var c5, c6 int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, c7, ak, al, c8, am, an, ao int64
	var c9, ap, da, db, dc, dd, bq, br, de, df, aq, bs, bt, bu, dg int64
	_, _ = bx, bL
	v = 0
	bv = m.G0
	c = bv - 176
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 72 | 4
	bh = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25378200
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	G = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bw
	bx = 8637760
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[24])))
	ar = bz + 448
	bA = m.G0
	e = bA - 32
	m.G0 = e
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bB
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	if as == v {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bH = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bI = Fn5881(m, l0, 25515592, bG, as, bH, 0)
	a = m.M
	b = m.StepsLeft
	H = bI
t:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	if H != 0 {
		goto l
	}
	B = 0
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = B
	if B == 0 {
		aj = v
		goto n
	}
	aw = 0
	bL = 8637760
	bM = m.G0
	f = bM - 32
	m.G0 = f
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bN
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	if ax == aw {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bU = Fn5881(m, l0, 25515592, bS, ax, bT, 0)
	a = m.M
	b = m.StepsLeft
	I = bU
v:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	if I != 0 {
		goto o
	}
	k = 0
p:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = k
	if k == 0 {
		aj = v
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7 | -498216206336
	w = 4
	C = c + 8
	ak = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l+48))) = ak
	if uint64(ak) < 18446743571198377984 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)&-1048576)))
	if g == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aB != l {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(w) < uint32(p) {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aD = bY + p
	if uint32(aD) < uint32(w) {
		goto f
	}
	J = 5
	K = aD
x:
	if uint32(w) < uint32(p) {
		goto y
	}
	L = p
z:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = L
	if uint32(J) < uint32(K) {
		goto A
	}
	aE = J
B:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aE - L
C:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(k) | -498216206336
	x = 5
	al = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l+56))) = al
	if uint64(al) < 18446743571198377984 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&-1048576)))
	if h == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if aF != l {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(x) < uint32(q) {
		goto D
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aH = b5 + q
	if uint32(aH) < uint32(x) {
		goto g
	}
	N = 6
	O = aH
E:
	if uint32(x) < uint32(q) {
		goto F
	}
	P = q
G:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = P
	if uint32(N) < uint32(O) {
		goto H
	}
	aI = N
I:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aI - P
J:
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c8 | -498216206336
	y = 4
	am = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(k+48))) = am
	if uint64(am) < 18446743571198377984 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am)&-1048576)))
	if i == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if aJ != k {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(y) < uint32(r) {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aL = cc + r
	if uint32(aL) < uint32(y) {
		goto h
	}
	Q = 5
	R = aL
L:
	if uint32(y) < uint32(r) {
		goto M
	}
	S = r
N:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = S
	if uint32(Q) < uint32(R) {
		goto O
	}
	aM = Q
P:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = aM - S
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l) | -498216206336
	z = 5
	an = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(k+56))) = an
	if uint64(an) < 18446743571198377984 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(an)&-1048576)))
	if j == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if aN != k {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(z) < uint32(s) {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aP = cj + s
	if uint32(aP) < uint32(z) {
		goto i
	}
	T = 6
	U = aP
S:
	if uint32(z) < uint32(s) {
		goto T
	}
	V = s
U:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = V
	if uint32(T) < uint32(U) {
		goto V
	}
	aQ = T
W:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = aQ - V
X:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = 28
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + aR
	ao = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	aS = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	aT = 56
	aU = c + aT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+88)))
	ap = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = c9 | ap
	da = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = da | ap
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l0 + 52
	db = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = db | ap
	aV = 128
	W = c + 96
	cr = m.G0
	d = cr - aV
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + aR
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 | 1
	X = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + aT
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cs
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 500001 <= uint32(t) {
		goto Y
	}
	Y = t + 2
	if 7 <= uint32(t) {
		goto Z
	}
	aX = X
	aY = D
aa:
	aZ = 3
	a0 = aX + aY<<(uint(aZ)%32)
	Z = a0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Z))) = -523986010112
	a1 = Z + 8
	if uint32(a1) < uint32(a0+Y<<(uint(aZ)%32)) {
		Z = a1
		goto ab
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	cw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cw + Y
	cx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cx + 16
	if t != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	cB = Fn5157(m, l0, c+aV, l2, d+8, W, 0)
	a = m.M
	b = m.StepsLeft
	ab = cB
q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8637672
	cC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if X != a4 {
		goto ae
	}
af:
	m.G0 = d + 128
	cE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if ab != 0 {
		F = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cG < 2 {
		goto ag
	}
	a5 = 0
	m.StepsLeft = b - 1
	cH = Fn6741(m, l0, W)
	a = m.M
	b = m.StepsLeft
	if cH == a5 {
		goto ah
	}
	u = l0 + 1128
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if u == cI {
		goto ai
	}
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(c+104))) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ad = l0 + 1104
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ad == cK {
		goto ak
	}
al:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if u == cL {
		goto am
	}
an:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = a9
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cM == a9 {
		goto ao
	}
	m.StepsLeft = b - 1
	cN = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = cN
r:
	if ag == 0 {
		F = a5
		goto j
	}
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	bq = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dd | bq
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 140
	br = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = G
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 168
	de = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cO
	bb = c + 112
	A = c + 120
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	df = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(cP-16))) = df
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(cQ-8))) = aq
	if aq&-4294967296 != bq {
		goto k
	}
	ah = base.I32_wrap_i64(aq)
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+6)))
	if cU&2 == 0 {
		goto k
	}
	bs = *(*int64)(unsafe.Add(a, uint32(bb)))
	if bs&-4294967296 != -498216206336 {
		goto e
	}
	ai = base.I32_wrap_i64(bs)
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if base.B2i32(bc != 25515568)&base.B2i32(bc != 25515592) != 0 {
		goto e
	}
	bt = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	if bt&96 != 0 {
		goto e
	}
	bd = base.I32_wrap_i64(bt)
	if bd&128|base.B2i32(bd&7 == 6) != 0 {
		goto e
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(ai+32))))
	if bu == 0 {
		goto e
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bu))+8)))
	if cX&14 == 0 {
		goto k
	}
e:
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	be = *(*int32)(unsafe.Add(a, uint32(cZ)+840))
	if be != 0 {
		goto ap
	}
	bf = ah
aq:
	*(*int64)(unsafe.Add(a, uint32(cY-8))) = base.I64_extend_i32_u(bf) | -498216206336
k:
	m.StepsLeft = b - 1
	bg = Fn5155(m, l0, A, 0, ba)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto ar
	}
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	F = bg
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	aj = F
n:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	m.G0 = c + 176
	m.StepsLeft = b
	return aj
l:
	au = 0
	m.StepsLeft = b - 1
	n = Fn3237(m, l0, 1, 0, e+20)
	a = m.M
	b = m.StepsLeft
	if n == au {
		B = au
		goto m
	}
	bi = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = bi | -541165879296
	if base.B2i32(bi&96 == 0) == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(1014))
	m.StepsLeft = b - 1
	Fn1206(m, n, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(n+32))) = 0
au:
	av = *(*int32)(unsafe.Add(a, uint32(ar)))
	if av != 0 {
		goto av
	}
aw:
	B = n
	goto m
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+56)))
	at = *(*int32)(unsafe.Add(a, uint32(bE+908)))
	if at == 0 {
		m.StepsLeft = b - 1
		bF = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		H = bF
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	goto l
at:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(n+32))) = bj
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if bk == bj {
		goto ax
	}
	bl = bk | -498216206336
ay:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bl
	m.StepsLeft = b - 1
	Fn1206(m, n, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto au
ax:
	bl = -532575944704
	goto ay
av:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(av) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, n, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto aw
o:
	az = 0
	m.StepsLeft = b - 1
	o = Fn3237(m, l0, 1, 0, f+20)
	a = m.M
	b = m.StepsLeft
	if o == az {
		k = az
		goto p
	}
	bm = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = bm | -541165879296
	if base.B2i32(bm&96 == 0) == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(1013))
	m.StepsLeft = b - 1
	Fn1206(m, o, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(o+32))) = 0
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aA != 0 {
		goto aB
	}
aC:
	k = o
	goto p
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(bQ+908)))
	if ay == 0 {
		m.StepsLeft = b - 1
		bR = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		I = bR
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ay
	goto o
az:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(o+32))) = bn
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if bo == bn {
		goto aD
	}
	bp = bo | -498216206336
aE:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bp
	m.StepsLeft = b - 1
	Fn1206(m, o, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto aA
aD:
	bp = -532575944704
	goto aE
aB:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aA) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, o, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto aC
aF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto C
f:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bZ != 1 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if b0 != 0 {
		goto a
	}
	if aB != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = l
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(b2) < uint32(b3) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	aC = 5
	if uint32(aC) < uint32(p) {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+196))
	J = aC
	K = bX + p
	goto x
y:
	L = w
	goto z
A:
	aE = K
	goto B
aG:
	m.StepsLeft = b - 1
	b1 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto aF
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto J
g:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if b6 != 1 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if b7 != 0 {
		goto b
	}
	if aF != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = l
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(b9) < uint32(ca) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto b
D:
	aG = 6
	if uint32(aG) < uint32(q) {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	N = aG
	O = b4 + q
	goto E
F:
	P = x
	goto G
H:
	aI = O
	goto I
aJ:
	m.StepsLeft = b - 1
	b8 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto aI
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto Q
h:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if cd != 1 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if ce != 0 {
		goto c
	}
	if aJ != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = k
	cg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(cg) < uint32(ch) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto c
K:
	aK = 5
	if uint32(aK) < uint32(r) {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+196))
	Q = aK
	R = cb + r
	goto L
M:
	S = y
	goto N
O:
	aM = R
	goto P
aM:
	m.StepsLeft = b - 1
	cf = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto aL
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto X
i:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if ck != 1 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cl != 0 {
		goto d
	}
	if aN != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = k
	cn = *(*int32)(unsafe.Add(a, uint32(j)+172))
	co = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(cn) < uint32(co) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto d
R:
	aO = 6
	if uint32(aO) < uint32(s) {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)+196))
	T = aO
	U = ci + s
	goto S
T:
	V = z
	goto U
V:
	aQ = U
	goto W
aP:
	m.StepsLeft = b - 1
	cm = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto aO
	}
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aW = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 118, aW)
	a = m.M
	b = m.StepsLeft
	ab = aW
	goto q
Z:
	m.StepsLeft = b - 1
	ct = Fn162(m, d+40, Y)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(d)+48))
		cv = *(*int32)(unsafe.Add(a, uint32(d)+44))
		aX = cv
		aY = cu
		goto aa
	}
	ab = 0
	goto q
ac:
	E = a2
	aa = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cy) <= uint32(aa) {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int64)(unsafe.Add(a, uint32(cA+E)))
	*(*int64)(unsafe.Add(a, uint32(cz+E))) = dc
	a3 = aa + 1
	if t != a3 {
		E = E + 8
		aa = a3
		goto aS
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	F = 0
	goto j
ah:
	ag = 0
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ac + 3816
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+3820)) = u
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ae + 3936
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a7
	*(*int32)(unsafe.Add(a, uint32(a7))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3940)) = ad
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = af + 3816
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = u
	*(*int32)(unsafe.Add(a, uint32(af)+3820)) = u
	goto an
ao:
	ag = 1
	goto r
ap:
	bf = be
	goto aq
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = *(*int64)(unsafe.Add(a, uint32(c0-16)))
	*(*int64)(unsafe.Add(a, uint32(W))) = dg
	goto as
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a0, r, P, l, f, a1, a2, a3, a4, Q, R, a5, S, T, z int32
	var g, a6, a7, A, a8, a9, ba, U, V, bb, B, bc, bd, be, W, s int32
	var bf, X, C, Y, D, Z, E, aa, bg, ab, ac, ad, ae, e, bh, i int32
	var bi, bj, bk, bl, bm, bn, bo, af, bp, bq, br, bs, bt, F, bu, bv int32
	var t, n, h, bw, bx, by, bz, ag, ah, bA, ai, aj, G, u, ak, o int32
	var v, j, al, am, d, an, c, k, ao, H, ap, aq, ar, as, at, I int32
	var au, av, aw, J, K, ax, ay, az, aA, aB, aC, aD, w, x, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, y, aM, aN, aO, aP, L, aQ, aR, N, aS int32
	var aT, aU, O, aV, bB, aW, aX, bC, aY, aZ, bD, bE, p int32
	var bF int64
	_, _, _, _, _, _, _, _, _, _ = a1, a2, a3, bf, bp, bu, bw, bx, by, bE
	q = 2
	if 1073741824 < uint32(l1) {
		p = q
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto i
	}
	if 536870911 < uint32(l1) {
		goto j
	}
	t = l1 << 3
	m.StepsLeft = b - 1
	n = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto k
	}
	u = 0
	m.StepsLeft = b - 1
	ak = Fn3834(m, h, u, t, u)
	a = m.M
	b = m.StepsLeft
	if ak == u {
		o = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn1132(m, l0, t)
	a = m.M
	b = m.StepsLeft
	o = ak
b:
	v = o
e:
	if v == 0 {
		p = q
		goto a
	}
	j = v
c:
	if l1 == 0 {
		goto f
	}
	al = l1 & 7
	am = l1 << 2
	if uint32(l1) < 8 {
		goto l
	}
	d = j
	an = l1 & 2147483640
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = am + d
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(d+ao))) = c
	*(*int32)(unsafe.Add(a, uint32(k+ao))) = c
	H = 8
	*(*int32)(unsafe.Add(a, uint32(d+H))) = c
	*(*int32)(unsafe.Add(a, uint32(k+H))) = c
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = c
	*(*int32)(unsafe.Add(a, uint32(k+ap))) = c
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(d+aq))) = c
	*(*int32)(unsafe.Add(a, uint32(k+aq))) = c
	ar = 20
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = c
	*(*int32)(unsafe.Add(a, uint32(k+ar))) = c
	as = 24
	*(*int32)(unsafe.Add(a, uint32(d+as))) = c
	*(*int32)(unsafe.Add(a, uint32(k+as))) = c
	at = 28
	*(*int32)(unsafe.Add(a, uint32(d+at))) = c
	*(*int32)(unsafe.Add(a, uint32(k+at))) = c
	I = d + 32
	au = an - H
	if au != 0 {
		d = I
		an = au
		goto m
	}
	if al == 0 {
		goto f
	}
	av = I
	aw = I + l1<<2
n:
	J = aw
	K = av
	ax = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	az = 4
	aA = ax - 1
	if aA != 0 {
		J = J + az
		K = K + az
		ax = aA
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto p
	}
	aB = base.I32_clz(l1 - 1)
q:
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aB) | bF&-256 + 256
	if r != 0 {
		goto r
	}
s:
	p = 1
a:
	m.StepsLeft = b
	return p
i:
	if 536870911 < uint32(l1) {
		p = q
		goto a
	}
	P = l1 << 3
	m.StepsLeft = b - 1
	l = Fn1061(m, P)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		p = q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = 48
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	a3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(P)))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(a4) < uint32(Q) {
		j = l
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+968))
	if a5 != 0 {
		j = l
		goto c
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	T = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if T == -1 {
		goto t
	}
	z = T
u:
	if uint32(S) < uint32(z) {
		j = l
		goto c
	}
	g = R + 832
	a6 = 5
	a7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(a7+172)))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+968))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(U)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(S) | base.I64_extend_i32_u(z)<<32
	if ba == V {
		goto v
	}
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(br)
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bs != 99 {
		goto d
	}
w:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(a6))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F)+1260)), base.Ui32(int32(2))))
	bv = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+1276)), uint32(bv))
	m.StepsLeft = b - 1
	Fn7353(m, F)
	a = m.M
	b = m.StepsLeft
d:
	j = l
	goto c
t:
	z = Q
	goto u
v:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	if B != A {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+968))
	if bd&-2 == 2 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+112))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+3668)) = uint8(W)
	s = *(*int32)(unsafe.Add(a, uint32(B)+112))
	bf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(s)+944))
	if X == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+940))
	Y = X << 2
	D = Y - 4
	Z = 28
	if D&Z != Z {
		goto x
	}
	ae = C
y:
	if uint32(D) < 28 {
		goto h
	}
	e = ae
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(i)
	bi = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(i)
	bj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(i)
	bk = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+2316)) = uint8(i)
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2316)) = uint8(i)
	bm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(i)
	bn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2316)) = uint8(i)
	bo = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(bo)+2316)) = uint8(i)
	af = e + 32
	if af != C+Y {
		e = af
		goto z
	}
h:
	bp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(int32(1))))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bq == 99 {
		goto w
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = C
	aa = 0 - (int32(uint32(D)>>2)+1)&7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(ab)
	ac = E + 4
	ad = aa + ab
	if ad != 0 {
		E = ac
		aa = ad
		goto A
	}
	ae = ac
	goto y
j:
	v = 0
	goto e
k:
	bw = 48
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	by = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(t)))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(bz) < uint32(ag) {
		o = n
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(ah)+968))
	if bA != 0 {
		o = n
		goto b
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aj == -1 {
		goto B
	}
	G = aj
C:
	if uint32(ai) < uint32(G) {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, ah+832, h, 5, ai, G)
	a = m.M
	b = m.StepsLeft
	v = n
	goto e
B:
	G = ag
	goto C
l:
	av = j
	aw = am + j
	goto n
p:
	aB = 32
	goto q
r:
	aC = 32 - a0
	aD = int32(1) << (uint(aC) % 32)
	w = r
	x = r + aD<<2
	aE = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 2 <= uint32(aF) {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aY = 4
	aZ = aE + 1
	if aD != aZ {
		w = w + aY
		x = x + aY
		aE = aZ
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bD)+48)), base.Ui32(int32(8)<<(uint(aC)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto s
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aH = 32 - aG
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = aF & -2
	aK = int32(uint32(aJ) >> (uint(aG) % 32))
	aL = 2
	y = aI + aK<<(uint(aL)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aM) < uint32(aL) {
		goto G
	}
	aO = -1
	aP = y
	L = 1
	aQ = aK
	aR = aM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR | N
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = (L + aQ) & int32(int64(aO<<(uint(aH)%32))^int64(aO))
	aU = aT << 2
	O = aS + aU
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(N) < uint32(aV) {
		aP = O
		L = L + N
		aQ = aT
		aR = aV
		goto H
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aW = O
	aX = aS + int32(1)<<(uint(32-bB)%32)<<2 + aU
I:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aJ
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC
	goto F
G:
	if aI != 0 {
		goto J
	}
	aN = 0
K:
	aW = y
	aX = y + aN<<2
	goto I
J:
	aN = int32(1) << (uint(aH) % 32)
	goto K
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, f, i, at, au, H, av, e, j, aw, d, p, ax, ay, az, l int32
	var aA, aB, I, aC, aD, J, q, K, aE, aF, L, aG, aH, N, aI, r int32
	var aJ, aK, aL, aM, s, t, u, v, aN, O, aO, P, aP, aQ, Q, n int32
	var w, R, aR, g, aS, aT, aU, S, aV, x, T, U, y, V, z, W int32
	var A, X, aW, Y, aX, Z, aY, aZ, B, C, o, aa, ab, ac, h, a0 int32
	var a1, a2, a3, a4, a5, a6, D, ad, ae, af, ag, ah, ai, k, a7, a8 int32
	var aj, a9, ak, ba, bb, bc, bd, be, bf, al, bg, E, bh, bi, c, bj int32
	var bk, am int32
	var F, an, ao, ap, aq, ar, G int64
	as = m.G0
	f = as - 16
	m.G0 = f
	if l1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	H = *(*int32)(unsafe.Add(a, uint32(au)))
	if H != 25515568 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	e = 1
	F = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if base.B2i32(F&96 == 0)|base.B2i32(F&7 == 3) != 0 {
		c = e
		goto a
	}
	j = f + 12
	if base.B2i32(F&64 == 0) == 0 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(i+32)))
	P = base.I32_wrap_i64(ap)
	aP = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if aP != 0 {
		n = P
		w = i
		ar = ap
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn6760(m, l0, j)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto d
	}
	c = 0
a:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	am = c
o:
	m.G0 = f + 16
	m.StepsLeft = b
	return am
l:
	if H != 25515592 {
		am = 1
		goto o
	}
	goto m
c:
	if n == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if R != 0 {
		goto q
	}
	g = 0
r:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aS != 194 {
		c = e
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+42)))
	if aT&128 != 0 {
		c = e
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aU&96 == 0 {
		goto b
	}
	S = base.I32_wrap_i64(ar)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+43)))
	if aV&1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if x == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T == 0 {
		goto e
	}
	U = x + 8
	if U != 0 {
		goto s
	}
	y = 4
t:
	if y != 0 {
		goto u
	}
	V = 4
v:
	z = V
	W = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	X = 7
	if A&X != X {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	if aW != 40 {
		goto f
	}
	Y = A & -8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aX == 1 {
		goto x
	}
f:
	Z = W - 1
	if Z != 0 {
		z = z + 4
		W = Z
		goto w
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603849
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int64)(unsafe.Add(a, uint32(Q+32)))
	n = base.I32_wrap_i64(aq)
	w = Q
	ar = aq
	goto c
n:
	aw = m.G0
	d = aw - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+792))
	*(*int32)(unsafe.Add(a, uint32(l)+792)) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aB
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if aC&8 != 0 {
		goto y
	}
z:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	s = aD
	t = l0 + 24
	u = 0
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto A
	}
	O = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = O
	if v != 0 {
		goto C
	}
D:
	m.G0 = d + 48
	if u != 0 {
		goto d
	}
	c = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
F:
	J = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	q = base.I32_wrap_i64(an)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	if q == 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5688(m, d+32, aE, q)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aF == 0 {
		goto E
	}
	ao = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(L)+376))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+372))
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	m.StepsLeft = b - 1
	N = Fn3242(m, aG, l0, aH+8, d, j)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+41)))
	if aJ&236 != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = aK | 16384
h:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = aM
	t = aL
	u = N
	goto g
y:
	an = *(*int64)(unsafe.Add(a, uint32(I+48)))
	if an&-4294967296 == -489626271744 {
		goto F
	}
	goto z
G:
	s = K
	t = J
	u = 0
	goto g
A:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = aN
	goto B
C:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+792))
	*(*int32)(unsafe.Add(a, uint32(v)+792)) = aO - 1
	goto D
p:
	c = 0
	goto a
q:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g = aR + 33
	goto r
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+2))
	B = int32(uint32(aZ) >> 8)
	C = *(*int32)(unsafe.Add(a, uint32(w+24)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if o == 0 {
		k = C
		goto i
	}
	aa = o & 7
	if 8 <= uint32(o) {
		goto H
	}
	ae = C
I:
	af = ae
	ag = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(af+16)))
	ai = ag - 1
	if ai != 0 {
		af = ah
		ag = ai
		goto J
	}
	k = ah
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aj = int32(uint32(a8)>>6) & 31
	if uint32(B) < uint32(aj) {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = a9 + (B-aj)<<3
L:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if ba != 189 {
		c = e
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+7)))
	if bb != 0 {
		c = e
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc != 77 {
		c = e
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if bd != 162 {
		c = e
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(ak)))
	if G&-4294967296 != -498216206336 {
		c = e
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G))))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	al = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al)+6)))
	if bg&4 != 0 {
		c = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if E != 0 {
		goto M
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = G
	c = e
	goto a
x:
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aY == 0 {
		goto b
	}
	c = e
	goto a
s:
	y = U
	goto t
u:
	V = y
	goto v
H:
	ab = C
	ac = o & 65528
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 16
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+h)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+h)))
	D = *(*int32)(unsafe.Add(a, uint32(a6+h)))
	ad = ac - 8
	if ad != 0 {
		ab = D
		ac = ad
		goto N
	}
	if aa == 0 {
		k = D
		goto i
	}
	ae = D
	goto I
K:
	ak = k + B<<3 + 16
	goto L
M:
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if bh != 0 {
		c = e
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bi != 0 {
		c = e
		goto a
	}
	goto j
	goto j
}
func Fn2486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, af, a8, ag, d, ah, ai, aj, i, l, r, a9, ba, bb, ak, s int32
	var bc, t, H, n, g, u, bd, be, I, J, bf, bg, v, bh, w, bi int32
	var x, K, j, y, bj, L, N, al, am, O, an, ao, z, bk, bl, bm int32
	var bn, bo, bp, bq, P, ap, Q, br, bs, bt, R, bu, bv, A, bw, bx int32
	var aq, by, bz, o, bA, bB, bC, bD, bE, ar, bF, bG, as, at, au, av int32
	var aw, B, C, h, bH, c, D, bI, ax, bJ, bK, bL, bM, bN, ay, bO int32
	var az, aA, aB, bP, bQ, aC, bR, aD, aE, S, T, bS, e, bT, aF, U int32
	var aG, aH, aI, V, bU, bV, aJ, bW, bX, aK, bY, bZ, b0, b1, aL, W int32
	var b2, b3, b4, aM, X, b5, p, aN, E, Y, aO, aP, Z, b6, aQ, aR int32
	var aS, aT, aa, F, ab, b7, aU, aV, aW, aX, b8, aY, b9, aZ, G, ac int32
	var ca, a0, a1, ad, a2, a3, ae, a4, q, cb, a5, cc, cd, f, a6, a7 int32
	_, _, _, _, _ = bb, bf, bg, bj, b2
	k = l0 & -4
	switch l0&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = bq
c:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	ar = bE
m:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	as = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+824))
	if at != 0 {
		goto n
	}
	a7 = 1
o:
	m.StepsLeft = b
	return a7 & 1
k:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+24))
	o = bz
	goto c
j:
	P = *(*int32)(unsafe.Add(a, uint32(k)+60))
	ap = P & 3
	if 2 <= uint32(ap) {
		goto p
	}
	R = P & -4
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if bu&1 != 0 {
		goto q
	}
	A = R
r:
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bw&1 != 0 {
		goto s
	}
	aq = A
t:
	by = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	o = by
	goto c
l:
	af = 0
	a8 = m.G0
	ag = 32
	d = a8 - ag
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ai = k + ag
	m.StepsLeft = b - 1
	aj = Fn7352(m, ah, d+8)
	a = m.M
	b = m.StepsLeft
	if aj == af {
		z = ai
		goto f
	}
	i = ah
	l = aj
	r = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+24)))
	if uint32((ba-1)&255) < 2 {
		z = r
		goto f
	}
	bb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+280)), base.Ui32(int32(1))))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+276))))
	s = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if s != 0 {
		goto v
	}
w:
	bf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+280)), base.Ui32(int32(1))))
d:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	ao = Fn7352(m, an, d+8)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		i = an
		l = ao
		r = O
		goto u
	}
	z = O
f:
	bk = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	bl = Fn7170(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	m.G0 = d + 32
	ar = bp
	goto m
x:
	m.StepsLeft = b - 1
	Fn10874(m, j, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, n, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+280)), base.Ui32(int32(1))))
	v = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if v == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = i - bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+128))
	x = 0
	K = v
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(uint32(K-x)>>1) + x
	if uint32(v) <= uint32(j) {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(bi+j<<2)))
	if y != w {
		goto B
	}
	al = 12
	m.StepsLeft = b - 1
	Fn7090(m, d+al, g+104, j, g+84)
	a = m.M
	b = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if uint32(al) < uint32(am) {
		goto d
	}
	if int32(1)<<(uint(am)%32)&4246 != 0 {
		z = r
		goto f
	}
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = 0
	H = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(uint32(H-t)>>1) + t
	if uint32(s) <= uint32(n) {
		goto y
	}
	g = *(*int32)(unsafe.Add(a, uint32(bc+n<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = base.B2i32(uint32(i) < uint32(u))
	if bd == 0 {
		goto D
	}
E:
	if uint32(i) < uint32(u) {
		goto F
	}
	I = H
G:
	if uint32(i) < uint32(u) {
		goto H
	}
	J = n + 1
I:
	if I != J {
		t = J
		H = I
		goto C
	}
	goto w
D:
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(i) < uint32(u+be) {
		goto z
	}
	goto E
F:
	I = n
	goto G
H:
	J = t
	goto I
B:
	bj = base.B2i32(uint32(w) < uint32(y))
	if uint32(w) < uint32(y) {
		goto J
	}
	L = K
K:
	if uint32(w) < uint32(y) {
		goto L
	}
	N = j + 1
M:
	if L != N {
		x = N
		K = L
		goto A
	}
	goto d
J:
	L = j
	goto K
L:
	N = x
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if ap == 3 {
		goto N
	}
	Q = P & -4
	br = 0
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if bs&1 == br {
		o = Q
		goto c
	}
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	o = bt & -8
	goto c
q:
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	A = bv & -8
	goto r
s:
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	aq = bx & -8
	goto t
n:
	au = *(*int32)(unsafe.Add(a, uint32(as)+820))
	av = -2
	aw = l0 * -480352335
	if uint32(aw) <= 1 {
		goto O
	}
	B = aw & av
P:
	C = au
	h = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	c = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if c == 0 {
		goto b
	}
	D = c & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if bJ != 0 {
		goto R
	}
	ay = D - -64
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(c)>>6)&16380-256)))))
	az = int32(uint32(c) >> 3)
	if int32(uint32(bO)>>(uint(az)%32))&1 != 0 {
		goto b
	}
	aA = 1
	aB = az&131071 + aA
	bP = 0
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(aB)>>3)&32764-256)))))
	if int32(uint32(bQ)>>(uint(aB)%32))&aA == bP {
		goto b
	}
	aC = 7
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[14])))
	if uint32(aC) <= uint32(aD) {
		goto S
	}
	aE = aD
T:
	S = c | aE
	T = 0
	bS = m.G0
	e = bS - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T)
	bT = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bT+172)))
	if aF != 0 {
		goto U
	}
	aI = T
V:
	V = S & -1048576
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if bU == 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S&-8-8)))
	aJ = bV & -4
X:
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX != 1 {
		goto Y
	}
	aL = aI
Z:
	if aL == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == 0 {
		goto g
	}
	b2 = 8
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	b4 = b3 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W)+8)), uint32(b4))
g:
	m.G0 = e + 16
b:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if b5 == 0 {
		f = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(X)+216))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+208)))
	E = int32(uint32(B) >> (uint(aN) % 32))
	Y = *(*int32)(unsafe.Add(a, uint32(p+E<<2)))
	if Y == 0 {
		f = h
		goto a
	}
	aO = 32 - aN
	if p != 0 {
		goto aa
	}
	aP = 0
ab:
	Z = p + aP<<2
	if B == Y&-2 {
		goto ac
	}
ad:
	aQ = -1
	aR = int32(int64(aQ<<(uint(aO)%32)) ^ int64(aQ))
	aS = aR & (E + 1)
	aT = *(*int32)(unsafe.Add(a, uint32(p+aS<<2)))
	if aT == 0 {
		f = h
		goto a
	}
	aa = 2
	F = aS
	ab = aT
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == ab&-2 {
		goto af
	}
ag:
	aU = (aa + F) & aR
	aV = *(*int32)(unsafe.Add(a, uint32(p+aU<<2)))
	if aV != 0 {
		aa = aa + 1
		F = aU
		ab = aV
		goto ae
	}
	f = h
a:
	a6 = C + 8
	if a6 != au+at<<3 {
		C = a6
		h = f
		goto Q
	}
	a7 = base.B2i32(f == 0)
	goto o
O:
	B = av
	goto P
R:
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(bK)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bL, c, bN)
	a = m.M
	b = m.StepsLeft
	goto b
S:
	aE = aC
	goto T
U:
	U = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	if U != 0 {
		goto ah
	}
ai:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aH)
	aI = aH
	goto V
ah:
	aG = 0
	m.StepsLeft = b - 1
	Fn1154(m, U, 8495374, aG, e+8, 31, aG)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	aM = 0
	m.StepsLeft = b - 1
	Fn10874(m, aM, aM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aJ = V + 32
	goto X
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aK)+3444))
	if bY == 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)+3440))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.StepsLeft = b - 1
	Fn3524(m, b0, S)
	a = m.M
	b = m.StepsLeft
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aL = b1
	goto Z
aa:
	aP = int32(1) << (uint(aO) % 32)
	goto ab
h:
	if uint32(aX) < 2 {
		f = h
		goto a
	}
	if h != 0 {
		goto ak
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Z+aW<<3)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == b9 {
		goto al
	}
	a5 = aY
am:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cc+a5<<2))) = b8
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cd + 1
	f = 0
	goto a
ac:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z+E<<3)))
	if b6 == l0 {
		aW = E
		aX = Y
		goto h
	}
	goto ad
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(Z+F<<3)))
	if b7 == l0 {
		aW = F
		aX = ab
		goto h
	}
	goto ag
ak:
	f = 1
	goto a
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ != 4 {
		goto an
	}
	m.StepsLeft = b - 1
	ac = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto ao
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = ca << 2
	if a0 != 0 {
		goto ap
	}
aq:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	q = a1
e:
	if q == 0 {
		f = 1
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = cb
	goto am
i:
	m.StepsLeft = b - 1
	a4 = Fn1064(m, aZ, ae<<2)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	q = 1
	goto e
as:
	ad = 1
	a2 = 3
	a3 = G << (uint(a2) % 32)
	ae = G<<(uint(ad)%32) | base.B2i32(uint32(a2) < uint32(ad<<(uint(0-base.I32_clz(a3-ad))%32)-a3))
	goto i
an:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == 0 {
		ae = 1
		goto i
	}
	if uint32(G) <= 268435455 {
		goto as
	}
	q = 0
	goto e
ao:
	q = 0
	goto e
ap:
	base.MemoryCopy(m, ac, int32(4), a0)
	goto aq
ar:
	q = 0
	goto e
}
func Fn2559(m *base.Module, l0 int32, l1 int32) {
	var H uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, n, c, a5, a6, f, a7, u, I, af, a8, v, w, a9, ag, ah int32
	var J, o, ba, ai, g, aj, bb, bc, ak, al, bd, K, am, an, be, bf int32
	var x, bg, ao, ap, bh, L, bi, bj, bk, aq, N, y, p, bl, bm, bn int32
	var bo, bp, bq, ar, br, h, z, bs, bt, bu, e, as, bv, bw, bx, by int32
	var bz, bA, bB, O, A, bC, bD, P, q, at, bE, bF, bG, au, bH, av int32
	var bI, r, i, bJ, j, B, bK, d, aw, s, bL, ax, k, ay, bM, bN int32
	var az, aA, bO, Q, aB, aC, bP, bQ, C, bR, aD, aE, bS, R, bT, bU int32
	var bV, S, D, aF, bW, aG, aH, E, bX, aI, aJ, aK, aL, T, U, V int32
	var aM, W, bY, X, F, bZ, Y, Z, b0, aN, aO, b1, b2, aP, b3, b4 int32
	var aQ, b5, b6, b7, b8, aa, b9, ca, aR, cb, t, cc, aS, l, aT, cd int32
	var ce, aU, aV, cf, ab, aW, aX, cg, ch, G, ci, aY, aZ, cj, ac, ck int32
	var cl, cm, cn, a0, a1, co, cp, a2, cq, cr, a3, cs, ct, cu, cv, ad int32
	var cw, cx, a4, cy int32
	var cz, cA, cB, cC, cD int64
	_, _, _, _, _, _, _, _ = bk, bV, bZ, b9, cb, cm, cw, cy
	ae = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ae)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a5 != 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto q
	}
	u = 0
r:
	I = f + u<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	af = I + u<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	if f == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(a8) {
		goto k
	}
	v = u<<2 + f + 8
	w = f + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) <= uint32(v) {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a9) < 2 {
		v = v + 8
		w = w + 4
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
k:
	cz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cA
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ag)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ah)
	J = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	o = n + -56
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if ba != ah {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cB + 256
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	ak = 32 - bc
	al = int32(1) << (uint(ak) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd != 0 {
		goto u
	}
	K = 0
v:
	if uint32(aj+bb) < uint32(int32(uint32(K*3)>>2)) {
		goto c
	}
	am = 2
	if uint32(aj) < uint32(int32(uint32(K)>>(uint(am)%32))) {
		goto w
	}
	an = al
x:
	m.StepsLeft = b - 1
	be = Fn2567(m, g, an)
	a = m.M
	b = m.StepsLeft
	if be != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2534(m, g)
	a = m.M
	b = m.StepsLeft
c:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if bf != 1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ao = bg << 2
	if 12 <= uint32(ao) {
		goto y
	}
	L = 4
z:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bi == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if int32(uint32(L)>>(uint(32-bj)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bk = Fn2567(m, x, L)
	a = m.M
	b = m.StepsLeft
d:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aq == N {
		goto l
	}
	y = aq
	p = ae
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bm)
	if bl == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l1, y, 8397245)
	a = m.M
	b = m.StepsLeft
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ar)
	if bq == ar {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = br
D:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if bt&48 != 0 {
		r = h
		i = p
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bu&1 != 0 {
		r = h
		i = p
		goto a
	}
	e = z
E:
	H++
	if H&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if bv&48 != 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if bx != 25437567 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+672))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bz == bB {
		goto H
	}
	O = 0
	A = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if A == O {
		q = O
		goto b
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bC&1 != 0 {
		goto I
	}
	P = A
J:
	if P != 0 {
		e = P
		goto E
	}
	q = O
b:
	if q == z {
		goto K
	}
L:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bH)+2320)) = uint8(au)
	r = h
	i = p
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j = r + 8
	B = bJ + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N) <= uint32(j) {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bK) < 2 {
		j = j + 8
		B = B + 4
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if j != N {
		y = j
		p = i
		goto A
	}
	if i == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	aw = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto O
	}
	s = n + -32
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if bL != 1 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cC = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = cC + 256
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	az = 32 - bN
	aA = int32(1) << (uint(az) % 32)
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bO != 0 {
		goto P
	}
	Q = 0
Q:
	if uint32(ay+bM) < uint32(int32(uint32(Q*3)>>2)) {
		goto e
	}
	aB = 2
	if uint32(ay) < uint32(int32(uint32(Q)>>(uint(aB)%32))) {
		goto R
	}
	aC = aA
S:
	m.StepsLeft = b - 1
	bP = Fn2567(m, k, aC)
	a = m.M
	b = m.StepsLeft
	if bP != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2534(m, k)
	a = m.M
	b = m.StepsLeft
e:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+21)))
	if bQ != 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aD = bR << 2
	if 12 <= uint32(aD) {
		goto T
	}
	R = 4
U:
	bT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bT == 0 {
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if int32(uint32(R)>>(uint(32-bU)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bV = Fn2567(m, C, R)
	a = m.M
	b = m.StepsLeft
f:
	S = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	aF = D & 128
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	aG = D & 15
	if aG == S {
		U = S
		V = S
		goto g
	}
	aH = m.G1
	E = aH + 52
	bX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if bX != aI&1073741823 {
		Y = 63
		goto h
	}
	if D&3 != 1 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if aJ == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = aJ - 1
	Z = 0
V:
	if Z == 0 {
		goto n
	}
	b0 = m.G1
	aN = 40
	*(*int32)(unsafe.Add(a, uint32(b0+aN))) = Z
	aO = 8530192
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+aN)))
	m.StepsLeft = b - 1
	aP = Fn927(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if b3 < 0 {
		goto W
	}
	m.StepsLeft = b - 1
	b4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aQ = b4
X:
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	b6 = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if b7 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b8 = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	aa = 25925896
	m.StepsLeft = b - 1
	b9 = Fn985(m, aO, b8, 1, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aa)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	ca = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	aR = 25925896
	m.StepsLeft = b - 1
	cb = Fn985(m, aP, ca, 1, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = b6
	*(*int32)(unsafe.Add(a, _consts[19])) = b5
	if base.B2i32(aQ == 0) == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a6)
	goto p
q:
	u = int32(1) << (uint(32-a7) % 32)
	goto r
u:
	K = al
	goto v
w:
	an = am << (uint(ak) % 32)
	goto x
y:
	ap = 1
	bh = base.I32_div_u_s(ao|2, int32(3))
	L = ap << (uint(0-base.I32_clz(bh-ap)) % 32)
	goto z
O:
	cn = m.G1
	a0 = 40
	*(*int32)(unsafe.Add(a, uint32(cn+a0))) = aw
	a1 = 8530256
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+a0)))
	m.StepsLeft = b - 1
	a2 = Fn927(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, _consts[18]))
	if cq < 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cr = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a3 = cr
ac:
	cs = *(*int32)(unsafe.Add(a, _consts[19]))
	ct = *(*int32)(unsafe.Add(a, _consts[20]))
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if cu == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	cv = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	cw = Fn985(m, a1, cv, 1, ad)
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
ad:
	m.StepsLeft = b - 1
	cx = Fn1018(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = 25925896
	m.StepsLeft = b - 1
	cy = Fn985(m, a2, cx, 1, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = ct
	*(*int32)(unsafe.Add(a, _consts[19])) = cs
	if base.B2i32(a3 == 0) == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	t = n + -32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if cc != 1 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = cD + 256
	l = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	aU = 32 - ce
	aV = int32(1) << (uint(aU) % 32)
	cf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cf != 0 {
		goto ag
	}
	ab = 0
ah:
	if uint32(aT+cd) < uint32(int32(uint32(ab*3)>>2)) {
		goto i
	}
	aW = 2
	if uint32(aT) < uint32(int32(uint32(ab)>>(uint(aW)%32))) {
		goto ai
	}
	aX = aV
aj:
	m.StepsLeft = b - 1
	cg = Fn2567(m, l, aX)
	a = m.M
	b = m.StepsLeft
	if cg != 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2534(m, l)
	a = m.M
	b = m.StepsLeft
i:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	if ch != 1 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aY = ci << 2
	if 12 <= uint32(aY) {
		goto ak
	}
	ac = 4
al:
	ck = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if ck == 0 {
		goto j
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if int32(uint32(ac)>>(uint(32-cl)%32)) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	cm = Fn2567(m, G, ac)
	a = m.M
	b = m.StepsLeft
j:
	goto n
C:
	m.StepsLeft = b - 1
	Fn2560(m, J, n+-32)
	a = m.M
	b = m.StepsLeft
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(av)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = bI
	i = av
	goto a
B:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bn)
	h = y
	goto D
F:
	q = e
	goto b
G:
	q = e
	goto b
H:
	q = e
	goto b
I:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	P = bD & -8
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+148))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		r = h
		i = p
		goto a
	}
	goto L
P:
	Q = aA
	goto Q
R:
	aC = aB << (uint(az) % 32)
	goto S
T:
	aE = 1
	bS = base.I32_div_u_s(aD|2, int32(3))
	R = aE << (uint(0-base.I32_clz(bS-aE)) % 32)
	goto U
h:
	Z = Y
	goto V
g:
	aM = d + 5332
am:
	H++
	if H&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(W), base.Ui32(U)))
	if W != bY {
		goto am
	}
	X = 0
	if base.B2i32(aG == X)|base.B2i32(aF == X) == X {
		goto an
	}
ao:
	F = 0
	if base.B2i32(bW == F)&base.B2i32(F <= W) != 0 {
		Y = F
		goto h
	}
	bZ = base.AtomicNotify(m, aM, int32(0), int32(1))
	Y = F
	goto h
m:
	if aF != 0 {
		goto ap
	}
aq:
	aK = aI << 1 & (D << 29) >> 31 & 2147483647
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	if T == aH+124 {
		U = aK
		V = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T-4))) = aL
	U = aK
	V = E
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = d + 5344
	goto aq
an:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = 0
	goto ao
W:
	aQ = 0
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aa
ag:
	ab = aV
	goto ah
ai:
	aX = aW << (uint(aU) % 32)
	goto aj
ak:
	aZ = 1
	cj = base.I32_div_u_s(aY|2, int32(3))
	ac = aZ << (uint(0-base.I32_clz(cj-aZ)) % 32)
	goto al
ab:
	a3 = 0
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto af
}
func Fn2570(m *base.Module, l0 int32, l1 int32) {
	var H uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, n, c, a5, a6, f, a7, u, I, af, a8, v, w, a9, ag, ah int32
	var J, o, ba, ai, g, aj, bb, bc, ak, al, bd, K, am, an, be, bf int32
	var x, bg, ao, ap, bh, L, bi, bj, bk, aq, N, y, p, bl, bm, bn int32
	var bo, bp, bq, ar, br, h, z, bs, bt, bu, e, as, bv, bw, bx, by int32
	var bz, bA, bB, O, A, bC, bD, P, q, at, bE, bF, bG, au, bH, av int32
	var bI, r, i, bJ, j, B, bK, d, aw, s, bL, ax, k, ay, bM, bN int32
	var az, aA, bO, Q, aB, aC, bP, bQ, C, bR, aD, aE, bS, R, bT, bU int32
	var bV, S, D, aF, bW, aG, aH, E, bX, aI, aJ, aK, aL, T, U, V int32
	var aM, W, bY, X, F, bZ, Y, Z, b0, aN, aO, b1, b2, aP, b3, b4 int32
	var aQ, b5, b6, b7, b8, aa, b9, ca, aR, cb, t, cc, aS, l, aT, cd int32
	var ce, aU, aV, cf, ab, aW, aX, cg, ch, G, ci, aY, aZ, cj, ac, ck int32
	var cl, cm, cn, a0, a1, co, cp, a2, cq, cr, a3, cs, ct, cu, cv, ad int32
	var cw, cx, a4, cy int32
	var cz, cA, cB, cC, cD int64
	_, _, _, _, _, _, _, _ = bk, bV, bZ, b9, cb, cm, cw, cy
	ae = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ae)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a5 != 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto q
	}
	u = 0
r:
	I = f + u<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	af = I + u<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	if f == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(a8) {
		goto k
	}
	v = u<<2 + f + 8
	w = f + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) <= uint32(v) {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a9) < 2 {
		v = v + 8
		w = w + 4
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
k:
	cz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cA
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ag)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ah)
	J = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	o = n + -56
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if ba != ah {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cB + 256
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	ak = 32 - bc
	al = int32(1) << (uint(ak) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd != 0 {
		goto u
	}
	K = 0
v:
	if uint32(aj+bb) < uint32(int32(uint32(K*3)>>2)) {
		goto c
	}
	am = 2
	if uint32(aj) < uint32(int32(uint32(K)>>(uint(am)%32))) {
		goto w
	}
	an = al
x:
	m.StepsLeft = b - 1
	be = Fn2497(m, g, an, 0)
	a = m.M
	b = m.StepsLeft
	if be != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2534(m, g)
	a = m.M
	b = m.StepsLeft
c:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if bf != 1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ao = bg << 2
	if 12 <= uint32(ao) {
		goto y
	}
	L = 4
z:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bi == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if int32(uint32(L)>>(uint(32-bj)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bk = Fn2497(m, x, L, 0)
	a = m.M
	b = m.StepsLeft
d:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aq == N {
		goto l
	}
	y = aq
	p = ae
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bm)
	if bl == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l1, y, 8397245)
	a = m.M
	b = m.StepsLeft
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ar)
	if bq == ar {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = br
D:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if bt&48 != 0 {
		r = h
		i = p
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bu&1 != 0 {
		r = h
		i = p
		goto a
	}
	e = z
E:
	H++
	if H&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if bv&48 != 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if bx != 25437567 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+672))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bz == bB {
		goto H
	}
	O = 0
	A = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if A == O {
		q = O
		goto b
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bC&1 != 0 {
		goto I
	}
	P = A
J:
	if P != 0 {
		e = P
		goto E
	}
	q = O
b:
	if q == z {
		goto K
	}
L:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bH)+2320)) = uint8(au)
	r = h
	i = p
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j = r + 8
	B = bJ + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N) <= uint32(j) {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bK) < 2 {
		j = j + 8
		B = B + 4
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if j != N {
		y = j
		p = i
		goto A
	}
	if i == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	aw = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto O
	}
	s = n + -32
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if bL != 1 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cC = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = cC + 256
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	az = 32 - bN
	aA = int32(1) << (uint(az) % 32)
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bO != 0 {
		goto P
	}
	Q = 0
Q:
	if uint32(ay+bM) < uint32(int32(uint32(Q*3)>>2)) {
		goto e
	}
	aB = 2
	if uint32(ay) < uint32(int32(uint32(Q)>>(uint(aB)%32))) {
		goto R
	}
	aC = aA
S:
	m.StepsLeft = b - 1
	bP = Fn2497(m, k, aC, 0)
	a = m.M
	b = m.StepsLeft
	if bP != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2534(m, k)
	a = m.M
	b = m.StepsLeft
e:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+21)))
	if bQ != 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aD = bR << 2
	if 12 <= uint32(aD) {
		goto T
	}
	R = 4
U:
	bT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bT == 0 {
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if int32(uint32(R)>>(uint(32-bU)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bV = Fn2497(m, C, R, 0)
	a = m.M
	b = m.StepsLeft
f:
	S = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	aF = D & 128
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	aG = D & 15
	if aG == S {
		U = S
		V = S
		goto g
	}
	aH = m.G1
	E = aH + 52
	bX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if bX != aI&1073741823 {
		Y = 63
		goto h
	}
	if D&3 != 1 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if aJ == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = aJ - 1
	Z = 0
V:
	if Z == 0 {
		goto n
	}
	b0 = m.G1
	aN = 40
	*(*int32)(unsafe.Add(a, uint32(b0+aN))) = Z
	aO = 8530192
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+aN)))
	m.StepsLeft = b - 1
	aP = Fn927(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if b3 < 0 {
		goto W
	}
	m.StepsLeft = b - 1
	b4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aQ = b4
X:
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	b6 = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if b7 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b8 = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	aa = 25925896
	m.StepsLeft = b - 1
	b9 = Fn985(m, aO, b8, 1, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aa)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	ca = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	aR = 25925896
	m.StepsLeft = b - 1
	cb = Fn985(m, aP, ca, 1, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = b6
	*(*int32)(unsafe.Add(a, _consts[19])) = b5
	if base.B2i32(aQ == 0) == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a6)
	goto p
q:
	u = int32(1) << (uint(32-a7) % 32)
	goto r
u:
	K = al
	goto v
w:
	an = am << (uint(ak) % 32)
	goto x
y:
	ap = 1
	bh = base.I32_div_u_s(ao|2, int32(3))
	L = ap << (uint(0-base.I32_clz(bh-ap)) % 32)
	goto z
O:
	cn = m.G1
	a0 = 40
	*(*int32)(unsafe.Add(a, uint32(cn+a0))) = aw
	a1 = 8530256
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+a0)))
	m.StepsLeft = b - 1
	a2 = Fn927(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, _consts[18]))
	if cq < 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cr = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a3 = cr
ac:
	cs = *(*int32)(unsafe.Add(a, _consts[19]))
	ct = *(*int32)(unsafe.Add(a, _consts[20]))
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if cu == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	cv = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	cw = Fn985(m, a1, cv, 1, ad)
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
ad:
	m.StepsLeft = b - 1
	cx = Fn1018(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = 25925896
	m.StepsLeft = b - 1
	cy = Fn985(m, a2, cx, 1, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = ct
	*(*int32)(unsafe.Add(a, _consts[19])) = cs
	if base.B2i32(a3 == 0) == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	t = n + -32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if cc != 1 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = cD + 256
	l = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	aU = 32 - ce
	aV = int32(1) << (uint(aU) % 32)
	cf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cf != 0 {
		goto ag
	}
	ab = 0
ah:
	if uint32(aT+cd) < uint32(int32(uint32(ab*3)>>2)) {
		goto i
	}
	aW = 2
	if uint32(aT) < uint32(int32(uint32(ab)>>(uint(aW)%32))) {
		goto ai
	}
	aX = aV
aj:
	m.StepsLeft = b - 1
	cg = Fn2497(m, l, aX, 0)
	a = m.M
	b = m.StepsLeft
	if cg != 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2534(m, l)
	a = m.M
	b = m.StepsLeft
i:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	if ch != 1 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aY = ci << 2
	if 12 <= uint32(aY) {
		goto ak
	}
	ac = 4
al:
	ck = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if ck == 0 {
		goto j
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if int32(uint32(ac)>>(uint(32-cl)%32)) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	cm = Fn2497(m, G, ac, 0)
	a = m.M
	b = m.StepsLeft
j:
	goto n
C:
	m.StepsLeft = b - 1
	Fn2560(m, J, n+-32)
	a = m.M
	b = m.StepsLeft
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(av)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = bI
	i = av
	goto a
B:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bn)
	h = y
	goto D
F:
	q = e
	goto b
G:
	q = e
	goto b
H:
	q = e
	goto b
I:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	P = bD & -8
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+148))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		r = h
		i = p
		goto a
	}
	goto L
P:
	Q = aA
	goto Q
R:
	aC = aB << (uint(az) % 32)
	goto S
T:
	aE = 1
	bS = base.I32_div_u_s(aD|2, int32(3))
	R = aE << (uint(0-base.I32_clz(bS-aE)) % 32)
	goto U
h:
	Z = Y
	goto V
g:
	aM = d + 5332
am:
	H++
	if H&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(W), base.Ui32(U)))
	if W != bY {
		goto am
	}
	X = 0
	if base.B2i32(aG == X)|base.B2i32(aF == X) == X {
		goto an
	}
ao:
	F = 0
	if base.B2i32(bW == F)&base.B2i32(F <= W) != 0 {
		Y = F
		goto h
	}
	bZ = base.AtomicNotify(m, aM, int32(0), int32(1))
	Y = F
	goto h
m:
	if aF != 0 {
		goto ap
	}
aq:
	aK = aI << 1 & (D << 29) >> 31 & 2147483647
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	if T == aH+124 {
		U = aK
		V = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T-4))) = aL
	U = aK
	V = E
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = d + 5344
	goto aq
an:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = 0
	goto ao
W:
	aQ = 0
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aa
ag:
	ab = aV
	goto ah
ai:
	aX = aW << (uint(aU) % 32)
	goto aj
ak:
	aZ = 1
	cj = base.I32_div_u_s(aY|2, int32(3))
	ac = aZ << (uint(0-base.I32_clz(cj-aZ)) % 32)
	goto al
ab:
	a3 = 0
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto af
}
func Fn2585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aV, p, n, o, c, aW, aX, aY, aZ, R, S, a0, T, U, w int32
	var g, a1, a2, x, a3, a4, a5, V, W, a6, y, a7, a8, a9, X, q int32
	var ba, Y, z, Z, A, aa, B, ab, bb, ac, ad, ae, af, d, bc, h int32
	var bd, be, bf, bg, bh, bi, bj, ag, bk, bl, bm, bn, bo, C, bp, bq int32
	var r, br, ah, ai, bs, bt, bu, bv, bw, bx, D, s, i, by, bz, bA int32
	var bB, aj, ak, bC, al, am, E, j, an, ao, e, f, ap, k, F, aq int32
	var ar, as, at, au, av, aw, ax, G, H, ay, az, aA, aB, aC, t, I int32
	var aD, aE, aF, aG, J, aH, K, aI, L, aJ, aK, aL, aM, N, aN, aO int32
	var O, aP, P, Q, aQ, bD, aR, aS, aT, bE, bF, u int32
	var aU, l, bG, bH int64
	_, _, _, _, _, _, _, _, _, _ = aW, aX, aY, ba, bk, bp, by, bz, bA, bF
	v = 2
	if 1073741824 < uint32(l1) {
		u = v
		goto b
	}
	aU = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(aU)>>32)) != 0 {
		u = v
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = base.I32_wrap_i64(aU)
	m.StepsLeft = b - 1
	o = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto j
	}
	r = 0
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br+172)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if ah != bs {
		D = r
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+968))
	if bu != 0 {
		D = r
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ai+832)
	a = m.M
	b = m.StepsLeft
	switch r {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return u
a:
	if l1 == 0 {
		goto g
	}
	an = l1 & 7
	ao = j + l1<<2
	if uint32(l1) < 8 {
		goto n
	}
	e = j
	f = ao
	ap = l1 & 2147483640
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(e+4))) = k
	F = 8
	*(*int64)(unsafe.Add(a, uint32(f+F))) = l
	*(*int32)(unsafe.Add(a, uint32(e+F))) = k
	aq = 16
	*(*int64)(unsafe.Add(a, uint32(f+aq))) = l
	*(*int32)(unsafe.Add(a, uint32(e+12))) = k
	ar = 24
	*(*int64)(unsafe.Add(a, uint32(f+ar))) = l
	*(*int32)(unsafe.Add(a, uint32(e+aq))) = k
	as = 32
	*(*int64)(unsafe.Add(a, uint32(f+as))) = l
	*(*int32)(unsafe.Add(a, uint32(e+20))) = k
	*(*int64)(unsafe.Add(a, uint32(f+40))) = l
	*(*int32)(unsafe.Add(a, uint32(e+ar))) = k
	*(*int64)(unsafe.Add(a, uint32(f+48))) = l
	*(*int32)(unsafe.Add(a, uint32(e+28))) = k
	*(*int64)(unsafe.Add(a, uint32(f+56))) = l
	at = e + as
	au = f - -64
	av = ap - F
	if av != 0 {
		e = at
		f = au
		ap = av
		goto o
	}
	if an == 0 {
		goto g
	}
	aw = at
	ax = au
p:
	G = aw
	H = ax
	ay = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	az = ay - 1
	if az != 0 {
		G = G + 4
		H = H + 8
		ay = az
		goto q
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto r
	}
	aA = base.I32_clz(l1 - 1)
s:
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aA) | bG&-256 + 256
	if p != 0 {
		goto t
	}
u:
	u = 1
	goto b
j:
	aW = 48
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	aY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c)+48)), base.Ui32(n)))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(aZ) < uint32(R) {
		j = o
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+968))
	if a0 != 0 {
		j = o
		goto a
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+48))))
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if U == -1 {
		goto v
	}
	w = U
w:
	if uint32(T) < uint32(w) {
		j = o
		goto a
	}
	g = S + 832
	a1 = 5
	a2 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if a4 != 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(V)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(T) | base.I64_extend_i32_u(w)<<32
	if a5 == W {
		goto x
	}
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2316)) = uint8(bm)
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bn != 99 {
		goto d
	}
y:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(a1))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C)+1260)), base.Ui32(int32(2))))
	bq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+1276)), uint32(bq))
	m.StepsLeft = b - 1
	Fn7353(m, C)
	a = m.M
	b = m.StepsLeft
d:
	j = o
	goto a
v:
	w = R
	goto w
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	if y != x {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if a8&-2 == 2 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+112))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+3668)) = uint8(X)
	q = *(*int32)(unsafe.Add(a, uint32(y)+112))
	ba = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+944))
	if Y == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+940))
	Z = Y << 2
	A = Z - 4
	aa = 28
	if A&aa != aa {
		goto z
	}
	af = z
A:
	if uint32(A) < 28 {
		goto i
	}
	d = af
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2316)) = uint8(h)
	bd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bd)+2316)) = uint8(h)
	be = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(be)+2316)) = uint8(h)
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(h)
	bg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(h)
	bh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(h)
	bi = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(h)
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(h)
	ag = d + 32
	if ag != z+Z {
		d = ag
		goto B
	}
i:
	bk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(int32(1))))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bl == 99 {
		goto y
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
z:
	B = z
	ab = 0 - (int32(uint32(A)>>2)+1)&7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+2316)) = uint8(ac)
	ad = B + 4
	ae = ab + ac
	if ae != 0 {
		B = ad
		ab = ae
		goto C
	}
	af = ad
	goto A
e:
	if s == 0 {
		u = v
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = 48
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(n)))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(bB) < uint32(aj) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+968))
	if bC != 0 {
		goto f
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	am = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if am == -1 {
		goto D
	}
	E = am
E:
	if uint32(al) < uint32(E) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3485(m, ak+832, i, 5, al, E)
	a = m.M
	b = m.StepsLeft
f:
	j = s
	goto a
c:
	s = D
	goto e
k:
	m.StepsLeft = b - 1
	bx = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	D = bx
	goto c
m:
	m.StepsLeft = b - 1
	bw = Fn1064(m, r, n)
	a = m.M
	b = m.StepsLeft
	s = bw
	goto e
l:
	m.StepsLeft = b - 1
	bv = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	s = bv
	goto e
D:
	E = aj
	goto E
n:
	aw = j
	ax = ao
	goto p
r:
	aA = 32
	goto s
t:
	aB = 32 - aV
	aC = int32(1) << (uint(aB) % 32)
	t = p
	I = p + aC<<2
	aD = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 2 <= uint32(aE) {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	aT = aD + 1
	if aC != aT {
		t = t + 4
		I = I + 8
		aD = aT
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bE)+48)), base.Ui32(int32(12)<<(uint(aB)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto u
G:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aG = 32 - aF
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = aE & -2
	K = int32(uint32(aH) >> (uint(aF) % 32))
	aI = 2
	L = J + K<<(uint(aI)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aJ) < uint32(aI) {
		goto I
	}
	aL = -1
	aM = L
	N = 1
	aN = K
	aO = aJ
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO | O
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = (N + aN) & int32(int64(aL<<(uint(aG)%32))^int64(aL))
	Q = aP + P<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(O) < uint32(aQ) {
		aM = Q
		N = N + O
		aN = P
		aO = aQ
		goto J
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aR = Q
	aS = aP + int32(1)<<(uint(32-bD)%32)<<2 + P<<3
K:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aH
	bH = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = bH
	goto H
I:
	if J != 0 {
		goto L
	}
	aK = 0
M:
	aR = L
	aS = J + aK<<2 + K<<3
	goto K
L:
	aK = int32(1) << (uint(aG) % 32)
	goto M
}
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, aA, d, aB, aC, aD, aE, N, O, P, aF, Q, aG, aH, R int32
	var aI, s, g, t, aJ, S, aK, u, v, w, aL, aM, k, T, aN, U int32
	var aO, V, aP, c, W, X, x, aQ, y, aR, z, l, Y, Z, aS, n int32
	var A, B, h, o, aa, ab, aT, ac, C, p, aU, i, q, r, ad, D int32
	var aV, f, ae, af, E, aW, ag, aX, F, ah, aY, ai, G, aZ, aj, ak int32
	var al, am, H, a0, an, a1, ao, ap, aq, e, a2, ar, a3, as, a4, I int32
	var at, a5, a6, a7, a8, au, a9, J, ba, av, aw, bb, ax, ay, bc, bd int32
	var az, be, j int32
	K = l1
	L = 0
	aA = m.G0
	d = aA - 16
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+20)))
	N = 1
	if base.B2i32(N<<(uint(l2)%32)&88080384 == L)|base.B2i32(26 < uint32(l2)) != 0 {
		goto j
	}
	O = L
k:
	if base.B2i32(aE != N)|O == 0 {
		goto l
	}
	if K == 15 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aP | 8192
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(K)
	c = l0 + 944
	W = l0 + 624
	X = l0 + 936
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	y = W + aQ<<5
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	l = 1
	Y = x + (aR-z)<<(uint(l)%32) + 2
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aS == 22 {
		goto o
	}
	n = x + Z<<(uint(l)%32) + (z^-1)<<(uint(l)%32)
p:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = A
	if uint32(Y) < uint32(n) {
		goto q
	}
	at = A
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.StepsLeft = b - 1
	a8 = Fn3179(m, a5, a6, a7, at)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = au
	if a8 == au {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if a9 != 22 {
		goto s
	}
	J = 0
	m.StepsLeft = b - 1
	ba = Fn2906(m, l0, J, l3, 1, J)
	a = m.M
	b = m.StepsLeft
	if ba == J {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if av != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bc = Fn3359(m, X, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	az = bd
u:
	if az&255 != 14 {
		goto v
	}
	m.StepsLeft = b - 1
	be = Fn3361(m, X, 96, d+14)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto n
	}
b:
	j = 0
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
j:
	O = (l2 - 21) & -7
	goto k
l:
	P = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 279, P, 1)
	a = m.M
	b = m.StepsLeft
	j = P
	goto c
m:
	switch l2 - 18 {
	case 0:
		goto w
	case 1:
		k = l4
		goto d
	default:
	}
	k = 0
d:
	T = 13
	m.StepsLeft = b - 1
	aN = Fn2946(m, l0, l3, d+T, k)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto x
	}
	U = 0
y:
	j = U
	goto c
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG | 4096
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aI | 2048
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(t&4 == 0)|t&256 != 0 {
		u = s
		v = g
		goto e
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	if aJ&64 != 0 {
		u = s
		v = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t | 65536
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	u = S
	v = aK
e:
	w = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+33)))
	if aL&2 == w {
		k = w
		goto d
	}
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+164)) = uint8(aM)
	k = w
	goto d
x:
	U = T
	goto y
s:
	j = 1
	goto c
o:
	n = x + (Z-z)<<(uint(l)%32) - 4
	goto p
q:
	B = A
	h = Y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = h + 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if aa != 13 {
		C = aa
		p = o
		goto f
	}
	ab = 10
	if uint32(n) <= uint32(o) {
		C = ab
		p = o
		goto f
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aT == 10 {
		goto A
	}
	ac = o
B:
	C = ab
	p = ac
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	if aU == B {
		goto C
	}
	ar = B
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(a3+ar<<(uint(as)%32)))) = uint16(C)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	I = a4 + as
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = I
	if uint32(p) < uint32(n) {
		B = I
		h = p
		goto z
	}
	at = I
	goto r
A:
	ac = h + 4
	goto B
C:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == l0+960 {
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto F
	}
	if 536870911 < uint32(q) {
		goto G
	}
	r = 1
	ad = q << 2
	f = q<<(uint(r)%32) | base.B2i32(uint32(r) < uint32(r<<(uint(0-base.I32_clz(ad-r))%32)-ad))
g:
	if l0+960 == i {
		goto H
	}
	ak = 1
	al = f << (uint(ak) % 32)
	m.StepsLeft = b - 1
	am = Fn1064(m, i, al)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		ap = am
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&1 == 0 {
		goto I
	}
	an = H & -2
	a1 = *(*int32)(unsafe.Add(a, uint32(an)+112))
	m.StepsLeft = b - 1
	ao = Fn5610(m, a1, 2, al, i, an)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		ap = ao
		goto h
	}
	e = 0
a:
	if e == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	ar = a2
	goto D
G:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&1 != 0 {
		goto J
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+74)) = uint8(aV)
	e = 0
	goto a
E:
	f = 64
	goto g
F:
	f = 1
	goto g
J:
	m.StepsLeft = b - 1
	Fn6732(m, D&-2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
i:
	e = aq
	goto a
H:
	ae = f << 1
	m.StepsLeft = b - 1
	af = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto K
	}
	ai = i
	G = af
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = aZ << 1
	if aj != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	e = 1
	goto a
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&1 == 0 {
		goto O
	}
	ag = E & -2
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	F = 0
	m.StepsLeft = b - 1
	ah = Fn5610(m, aX, F, ae, F, ag)
	a = m.M
	b = m.StepsLeft
	if ah == F {
		aq = 0
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = aY
	G = ah
	goto L
O:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+73)) = uint8(aW)
	e = 0
	goto a
M:
	base.MemoryCopy(m, G, ai, aj)
	goto N
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	aq = ak
	goto i
I:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+73)) = uint8(a0)
	e = 0
	goto a
t:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = av - aw
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ax = (bb + aw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ay)
	az = ay
	goto u
v:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 288, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto c
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, G, H, c, al, j, am, r, I, J, an, ao, ap, K, aq, L int32
	var ar, s, as, t, N, at, au, av, O, aw, ax, ay, u, az, aA, l int32
	var aB, aC, P, aD, e, aE, Q, i, R, aF, aG, aH, aI, aJ, S, aK int32
	var aL, aM, aN, v, T, U, aO, V, aP, aQ, W, aR, aS, w, aT, x int32
	var f, y, n, X, o, Y, aU, aV, aW, aX, Z, aY, aZ, aa, a0, a1 int32
	var a2, g, a3, a4, z, ab, a5, a6, a7, ac, a8, a9, ba, A, bb, h int32
	var B, ad, bc, bd, be, ae, bf, bg, bh, C, bi, d, af, k, p, bj int32
	var bk, bl, ag, bm, bn, ah, bo, D, bp, bq, br, bs, ai, bt, bu, bv int32
	var E, aj, bw, q, F, bx, by, bz, bA int32
	_ = aO
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = 1
	if uint32(G) < uint32(ak-G) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+184))
	j = 0
	m.StepsLeft = b - 1
	am = Fn3000(m, c, base.F64_convert_i32_u(j))
	a = m.M
	b = m.StepsLeft
	if am == j {
		l = j
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = r + 1
	if I < 0 {
		goto g
	}
	J = c + 12
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == an {
		goto k
	}
	K = I
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+r))) = uint8(L)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+184))
	s = ar + L
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = s
	as = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(as) < uint32(s) {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = t + 1
	if N < 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == at {
		goto o
	}
	O = N
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(aw+t))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+184))
	u = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = u
	az = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(az) < uint32(u) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	aA = Fn2990(m, c, 153, H+28)
	a = m.M
	b = m.StepsLeft
	l = aA
b:
	P = l
s:
	if P == 0 {
		q = 0
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+184)) = al
t:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if n == -1 {
		goto h
	}
	X = n + 5
	if X < n {
		goto u
	}
	if y != X {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2&-3 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if a4&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = z + 1
	if ab < 0 {
		F = g
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z == a5 {
		goto w
	}
	ac = ab
x:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+z))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(g)+184))
	A = ba + 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = A
	bb = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(bb) < uint32(A) {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ad = B + 1
	if ad < 0 {
		F = h
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if B == bc {
		goto A
	}
	ae = ad
B:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bg = 164
	*(*uint8)(unsafe.Add(a, uint32(bf+B))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(h)+184))
	C = bh - 1
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = C
	bi = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(C) <= uint32(bi) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = C
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = d + 12
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = k + 1
	if l1 == 0 {
		goto C
	}
	if p < 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == bq {
		goto D
	}
	ai = p
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = 175
	*(*uint8)(unsafe.Add(a, uint32(bt+k))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+184))
	E = bv + 2
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = E
	aj = 1
	bw = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(E) <= uint32(bw) {
		q = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = E
	q = aj
c:
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
i:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+74)) = uint8(bA)
	goto a
e:
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+74)) = uint8(by)
	goto a
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = 153
	Q = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = i + 5
	if R < 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(aH-i) <= 4 {
		goto G
	}
	S = R
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aK&1 != 0 {
		goto I
	}
J:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(aM+i))) = uint8(aE)
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	if v != -1 {
		goto K
	}
	U = 0
L:
	*(*int32)(unsafe.Add(a, uint32(i+aN)+1)) = U
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	aO = 25498184
	V = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	if 0 <= V {
		W = V
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+i)+1)))
	W = aQ + 2
M:
	aR = int32(*(*int8)(unsafe.Add(a, _consts[40])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+184))
	w = aR + (aS - W)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = w
	aT = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(aT) < uint32(w) {
		goto N
	}
O:
	x = 1
j:
	if x != 0 {
		goto t
	}
	goto a
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+74)) = uint8(aC)
	P = 0
	goto s
k:
	m.StepsLeft = b - 1
	ao = Fn2959(m, J, 1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		l = j
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = ap + 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = s
	goto n
o:
	m.StepsLeft = b - 1
	au = Fn2959(m, J, 1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		l = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = av + 1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = u
	goto r
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+74)) = uint8(aG)
	x = 0
	goto j
G:
	m.StepsLeft = b - 1
	aI = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
		S = aJ + 5
		goto H
	}
	x = 0
	goto j
I:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = aL + 1
	goto J
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
K:
	T = v - i
	if base.B2i32(T < v) != base.B2i32(0 < i) {
		goto P
	}
	U = T
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = w
	goto O
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = y
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = o + 5
	if Y < 0 {
		F = f
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+300))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(aV-o) <= 4 {
		goto Q
	}
	Z = Y
R:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Z
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = 151
	*(*uint8)(unsafe.Add(a, uint32(aY+o))) = uint8(aZ)
	aa = *(*int32)(unsafe.Add(a, uint32(f)+184))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(a0) < uint32(aa) {
		goto S
	}
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a1+o)+1)) = aU
	goto v
Q:
	m.StepsLeft = b - 1
	aW = Fn11124(m, f+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = aX + 5
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = aa
	goto T
w:
	m.StepsLeft = b - 1
	a6 = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = a7 + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = A
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ae = be + 1
	goto B
C:
	if p < 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == bj {
		goto U
	}
	ag = p
V:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = 174
	*(*uint8)(unsafe.Add(a, uint32(bm+k))) = uint8(bn)
	ah = 1
	bo = *(*int32)(unsafe.Add(a, uint32(d)+184))
	D = bo + ah
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = D
	bp = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(D) <= uint32(bp) {
		q = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = D
	m.StepsLeft = b
	return 1
U:
	m.StepsLeft = b - 1
	bk = Fn11124(m, af, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = bl + 1
	goto V
D:
	m.StepsLeft = b - 1
	br = Fn11124(m, af, 1, 128)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = bs + 1
	goto E
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aY, l, aZ, a0, V, a1, a2, W, X, u, a3, v, Y, w, Z int32
	var aa, ab, ac, x, ad, ae, y, af, z, A, ag, a4, B, ah, ai, a5 int32
	var a6, aj, a7, a8, ak, a9, ba, al, am, bb, C, an, ao, bc, ap, aq int32
	var D, bd, E, ar, F, as, at, au, av, G, aw, ax, H, ay, I, J int32
	var az, be, K, aA, n, bf, g, bg, e, aB, bh, aC, o, aD, bi, L int32
	var aE, bj, aF, aG, aH, bk, N, aI, bl, aJ, aK, bm, bn, bo, bp, bq int32
	var aL, h, aM, j, p, br, O, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, c, aN, q, bC, bD, aO, P, aP, aQ, aR, bE, bF, bG, bH, bI int32
	var i, aS, k, r, bJ, Q, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var d, aT, bU, bV, bW, R, aU, aV, bX, bY, bZ, b0, b1, b2, s int32
	var S, f, T, U, b3, aW, aX int64
	t = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aZ) < 2 {
		s = t
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a5 == 1 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	al = 32 - ba
	am = int32(1) << (uint(al) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bb != 0 {
		goto m
	}
	C = 0
n:
	if uint32(ak+a9) < uint32(int32(uint32(C*3)>>2)) {
		n = ai
		goto g
	}
	an = 2
	if uint32(ak) < uint32(int32(uint32(C)>>(uint(an)%32))) {
		goto o
	}
	ao = am
p:
	m.StepsLeft = b - 1
	bc = Fn3458(m, l0, ao, 1)
	a = m.M
	b = m.StepsLeft
	if bc == 2 {
		s = t
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aq = 32 - ap
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(uint32(bd) >> (uint(ap) % 32))
	ar = 2
	F = D + E<<(uint(ar)%32)
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(as) < uint32(ar) {
		goto q
	}
	au = -1
	av = F
	G = 1
	aw = E
	ax = as
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ax | H
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = (G + aw) & int32(int64(au<<(uint(aq)%32))^int64(au))
	J = ay + I<<2
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(H) < uint32(az) {
		av = J
		G = G + H
		aw = I
		ax = az
		goto r
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	K = J
	aA = ay + int32(1)<<(uint(32-be)%32)<<2 + I*24
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	n = K
g:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	if uint64(S) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)&-1048576)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	aB = l + 12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bh != 1 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aD != 0 {
		goto t
	}
u:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aH != 0 {
		goto v
	}
w:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bm != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(bp) < uint32(bq) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 19)
	a = m.M
	b = m.StepsLeft
a:
	f = base.I64_extend_i32_u(g + 9)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f
	aL = 1
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	U = base.I64_extend_i32_u(l3 | aL)
	if T != U {
		goto z
	}
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2 + 1
	s = aL
f:
	m.G0 = l + 16
	m.StepsLeft = b
	return s
k:
	V = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	a2 = Fn3458(m, l0, V<<(uint(32-a1)%32), V)
	a = m.M
	b = m.StepsLeft
	if a2 == 2 {
		s = t
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	X = 32 - W
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(a3) >> (uint(W) % 32))
	Y = 2
	w = u + v<<(uint(Y)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(Z) < uint32(Y) {
		goto B
	}
	ab = -1
	ac = w
	x = 1
	ad = v
	ae = Z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae | y
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = (x + ad) & int32(int64(ab<<(uint(X)%32))^int64(ab))
	A = af + z<<2
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(y) < uint32(ag) {
		ac = A
		x = x + y
		ad = z
		ae = ag
		goto C
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	B = A
	ah = af + int32(1)<<(uint(32-a4)%32)<<2 + z*24
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	n = B
	goto g
B:
	if u != 0 {
		goto E
	}
	aa = 0
F:
	B = w
	ah = u + aa<<2 + v*24
	goto D
E:
	aa = int32(1) << (uint(X) % 32)
	goto F
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6 - aj
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7 | aj
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = a8
	goto g
m:
	C = am
	goto n
o:
	ao = an << (uint(al) % 32)
	goto p
q:
	if D != 0 {
		goto G
	}
	at = 0
H:
	K = F
	aA = D + at<<2 + E*24
	goto s
G:
	at = int32(1) << (uint(aq) % 32)
	goto H
I:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bi = *(*int32)(unsafe.Add(a, uint32(o)+8))
	L = bi
	aE = aD << 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aC-bj) <= 1048575 {
		goto a
	}
	aF = 4
	aG = aE - aF
	if aG != 0 {
		L = L + aF
		aE = aG
		goto J
	}
	goto u
v:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+80))
	N = bk
	aI = aH << 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(aC-bl) <= 1048575 {
		goto a
	}
	aJ = 4
	aK = aI - aJ
	if aK != 0 {
		N = N + aJ
		aI = aK
		goto K
	}
	goto w
x:
	m.StepsLeft = b - 1
	bn = Fn1535(m, e, e+28)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto I
	}
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b3
	h = base.I32_wrap_i64(T)
	if h&1 == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(h&-2)+8)) = f
M:
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if i&1 == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(i&-2))) = f
O:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	goto A
L:
	aM = h + 24
	aW = *(*int64)(unsafe.Add(a, uint32(aM)))
	if uint64(aW) < 18446743571198377984 {
		goto d
	}
	j = base.I32_wrap_i64(aW)
	p = j & -1048576
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if br != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+32))
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if bs == 0 {
		goto d
	}
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bt)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if bu == 1 {
		goto P
	}
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bz, j, bB)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(aM))) = f
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if c == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aN != h {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(q) {
		goto R
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aO = bD + q
	if aO == 0 {
		goto h
	}
	P = aO
S:
	aP = base.B2i32(q != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aP
	aQ = 2
	if uint32(P) <= uint32(aQ) {
		goto T
	}
	aR = P
U:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aR - aP
V:
	goto M
P:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx+172)))
	if bw != by {
		goto d
	}
	goto Q
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto V
h:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bE != 1 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bF != 0 {
		goto b
	}
	if aN != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	bH = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bH) < uint32(bI) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	if q != 2 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	P = bC + 2
	goto S
T:
	aR = aQ
	goto U
X:
	m.StepsLeft = b - 1
	bG = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto W
	}
	goto Y
N:
	aS = i + 16
	aX = *(*int64)(unsafe.Add(a, uint32(aS)))
	if uint64(aX) < 18446743571198377984 {
		goto e
	}
	k = base.I32_wrap_i64(aX)
	r = k & -1048576
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if bJ != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if bK == 0 {
		goto e
	}
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bL)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bM == 1 {
		goto Z
	}
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bR, k, bT)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(aS))) = f
	if uint64(f) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if d == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aT != i {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch bU {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
ab:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bX != 1 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bY != 0 {
		goto c
	}
	if aT != 0 {
		goto ae
	}
i:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = i
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(b0) < uint32(b1) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
c:
	goto O
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+172)))
	if bO != bQ {
		goto e
	}
	goto aa
af:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	aU = 1
	if uint32(R) <= uint32(aU) {
		goto ag
	}
	aV = R
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aV
	goto c
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+196))
	R = bW
	goto j
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+196))
	R = bV + 1
	goto j
ag:
	aV = aU
	goto ah
ae:
	m.StepsLeft = b - 1
	bZ = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto af
	}
	goto i
	goto i
}
func Fn3510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, ad, ae, r, e, s, f, t, g, u, v, af, w, x, y int32
	var c, z, ag, A, ah, B, ai, C, aj, D, ak, E, al, F, am, G int32
	var an, H, ao, ap, I, aq, ar, J, as, at, au, av, aw, K, ax, L int32
	var h, N, i, O, P, j, k, ay, az, Q, R, aA, S, T, U, d int32
	var l, aB, aC, V, n, aD, o, aE, aF, W, aG, p, aH, aI, X, Y int32
	var aJ, q, aK, aL, Z, aM, aa, aN int32
	var aO int64
	_, _, _, _ = ae, ao, ax, aN
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+3260))
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if ad == 0 {
		goto d
	}
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3248)))
	if ap == 0 {
		goto f
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3248)) = uint8(I)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2836)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2836)) = uint8(I)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = ar + J
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+3244)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+68))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32, int32, int32))(m, at, l1, l2, au)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+3244)) = aO | 4294967296
	*(*uint8)(unsafe.Add(a, uint32(l0)+2836)) = uint8(aq)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	K = aw - J
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = K
	if K != 0 {
		goto a
	}
	ax = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if L == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = L << 2
	i = N - 4
	O = 12
	if i&O != O {
		goto g
	}
	U = h
h:
	if uint32(i) < 12 {
		goto b
	}
	d = U
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2316)))
	if aB == 0 {
		goto j
	}
	V = 1
k:
	n = 1
	aD = V & n
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(aD)
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2316)))
	if aE == 0 {
		goto l
	}
	W = n
m:
	aG = W & 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2316)) = uint8(aG)
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2316)))
	if aH == 0 {
		goto n
	}
	X = n
o:
	Y = 1
	aJ = X & Y
	*(*uint8)(unsafe.Add(a, uint32(p)+2316)) = uint8(aJ)
	q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2316)))
	if aK == 0 {
		goto p
	}
	Z = Y
q:
	aM = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2316)) = uint8(aM)
	aa = d + 16
	if aa != h+N {
		d = aa
		goto i
	}
b:
	aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	s = r << 2
	f = s - 4
	t = 28
	if f&t != t {
		goto r
	}
	y = e
s:
	if uint32(f) < 28 {
		goto c
	}
	c = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(z)+2317)) = uint8(ag)
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(A)+2317)) = uint8(ah)
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(B)+2317)) = uint8(ai)
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2317)) = uint8(aj)
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(D)+2317)) = uint8(ak)
	E = *(*int32)(unsafe.Add(a, uint32(c+20)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2317)) = uint8(al)
	F = *(*int32)(unsafe.Add(a, uint32(c+24)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(F)+2317)) = uint8(am)
	G = *(*int32)(unsafe.Add(a, uint32(c+28)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(G)+2317)) = uint8(an)
	H = c + 32
	if H != e+s {
		c = H
		goto t
	}
c:
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	goto e
r:
	g = e
	u = 0 - (int32(uint32(f)>>2)+1)&7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2316)))
	*(*uint8)(unsafe.Add(a, uint32(v)+2317)) = uint8(af)
	w = g + 4
	x = u + 1
	if x != 0 {
		g = w
		u = x
		goto u
	}
	y = w
	goto s
g:
	P = 0 - (int32(uint32(i)>>2)+1)&3
	j = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2316)))
	if ay == 0 {
		goto w
	}
	Q = 1
x:
	R = 1
	aA = Q & R
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(aA)
	S = j + 4
	T = P + R
	if T != 0 {
		P = T
		j = S
		goto v
	}
	U = S
	goto h
w:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2317)))
	Q = az
	goto x
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2317)))
	V = aC
	goto k
l:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2317)))
	W = aF
	goto m
n:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2317)))
	X = aI
	goto o
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2317)))
	Z = aL
	goto q
}
func Fn3548(m *base.Module, l0 int32, l1 int32) {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, e, f, j, c, s, W, t, k, X, Y, Z, aa, u, v, g int32
	var w, x, ab, y, l, ac, ad, ae, af, h, ag, ah, z, A, ai, aj int32
	var B, C, D, n, ak, al, am, an, E, F, o, ao, G, ap, aq, ar int32
	var H, I, J, as, i, p, at, au, av, aw, ax, ay, az, K, L, aA int32
	var N, aB, d, aC, O, P, Q, q, aD, aE, aF, aG, R, S, r, aH int32
	var T, aI, aJ, aK int32
	_, _, _, _, _, _, _, _ = Y, ad, al, ap, aw, az, aE, aI
	V = m.G0
	e = V - 16
	m.G0 = e
	f = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+j)))
	if c == 2 {
		goto a
	}
	switch c & 7 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	}
a:
	K = j + 4
	if K != 36 {
		j = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L&32 != 0 {
		goto j
	}
	if L&8 != 0 {
		goto k
	}
	N = 76
l:
	aB = *(*int32)(unsafe.Add(a, uint32(f+N)+4))
	d = aB & -8
m:
	if d == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	O = int32(uint32(d) >> 3)
	P = int32(1) << (uint(O) % 32)
	Q = d&-1048576 | 64
	q = Q + int32(uint32(d)>>6)&16380 - 256
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if P&aD != 0 {
		goto b
	}
	if aC == 2 {
		goto n
	}
	R = 1
	S = O&131071 + R
	r = Q + int32(uint32(S)>>3)&32764 - 256
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	T = R << (uint(S) % 32)
	if aH&T != 0 {
		goto b
	}
	aI = 0
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	aK = int32(int64(aJ) | int64(T))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aK))
	f = d
	goto c
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return
i:
	h = c & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag != ah {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if z != 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ai != 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if int32(1)<<(uint(aj)%32)&140 == 0 {
		goto a
	}
d:
	B = int32(uint32(c) >> 3)
	C = int32(1) << (uint(B) % 32)
	D = h - -64
	n = D + int32(uint32(c)>>6)&16380 - 256
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if C&ak != 0 {
		goto a
	}
	if z == 2 {
		goto p
	}
	E = 1
	F = B&131071 + E
	o = D + int32(uint32(F)>>3)&32764 - 256
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	G = E << (uint(F) % 32)
	if ao&G != 0 {
		goto a
	}
	ap = 0
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	ar = int32(int64(aq) | int64(G))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(ar))
q:
	H = 4
	I = *(*int32)(unsafe.Add(a, uint32(h)+32))
	J = 0
	if c == H {
		i = J
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if as != 0 {
		i = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = I
	i = l0
e:
	p = *(*int32)(unsafe.Add(a, uint32(c^H)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if at != 1 {
		goto r
	}
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+8, 8470205)
	a = m.M
	b = m.StepsLeft
f:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = 0
	goto a
h:
	s = c & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if W != 0 {
		goto a
	}
	t = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	k = s + int32(uint32(c)>>6)&16380 - 192
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if t&X != 0 {
		goto a
	}
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	aa = int32(int64(Z) | int64(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(aa))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&16 == 0 {
		m.StepsLeft = b - 1
		Fn3533(m, l0, c)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	if u&32 == 0 {
		goto a
	}
	v = c
s:
	U++
	if U&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w&16 == 0 {
		goto a
	}
	x = g & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab != 0 {
		goto a
	}
	y = int32(1) << (uint(int32(uint32(g)>>3)) % 32)
	l = x + int32(uint32(g)>>6)&16380 - 192
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if y&ac != 0 {
		goto a
	}
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	af = int32(int64(ae) | int64(y))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(af))
	if w&32 != 0 {
		v = g
		goto s
	}
	goto a
p:
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	an = int32(int64(am) | int64(C))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(an))
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, 8479317)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	goto o
j:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d = aA
	goto m
k:
	N = 52
	goto l
n:
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aG = int32(int64(aF) | int64(P))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(aG))
	f = d
	goto c
}
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, l, D, n, E, F, aj, G, H, e, f, o, g, p, I int32
	var c, J, ak, al, K, L, N, am, an, q, O, P, d, r, s, ao int32
	var Q, ap, aq, ar, t, u, as, R, at, au, av, S, aw, v, ax, T int32
	var ay, az, aA, U, aB, w, aC, V, aD, aE, aF, x, W, h, X, Y int32
	var aG, y, i, j, k, Z, aa, ab, ac, aH, ad, z, aI, aJ, A, ae int32
	var af, ag, ah, ai int32
	_, _, _, _, _, _, _, _ = aq, ar, au, av, az, aA, aE, aF
	B = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[44]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[45]))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == n&65535 {
		goto f
	}
	G = n
	H = D
g:
	e = l0
	f = G
	o = H
	g = 64
	p = B
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = o & 65535
	c = l0 + I
	J = c&-1048576 | 64
	ak = 0
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(c)>>6)&16380-256)))))
	K = int32(uint32(c) >> 3)
	if int32(uint32(al)>>(uint(K)%32))&1 == ak {
		goto i
	}
j:
	q = I & 4095
	if q != g&65535 {
		goto k
	}
	P = e
l:
	i = P
	j = q + 112
	k = p + 1
m:
	Z = o + l
	aa = 65535
	ab = Z & aa
	if base.B2i32(4095 < uint32(ab))|base.B2i32(ab != f&aa) == 0 {
		goto n
	}
	ad = f
	z = Z
o:
	if z&65535 != 4096 {
		e = i
		f = ad
		o = z
		g = j
		p = k
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI & -2
	if j&65535 != 4096 {
		A = i
		ae = j
		af = k
		goto a
	}
	ah = i
	ai = k
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	m.StepsLeft = b
	return ai
a:
	ag = 3984
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ae)
	ah = l0 | ag
	ai = af
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ & -2
	A = l0
	ae = 64
	af = B
	goto a
f:
	E = int32(uint32(n) >> 16)
	F = l + E
	if F&65535 == 4096 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	G = aj
	H = F
	goto g
r:
	d = c & -1048576
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto u
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if S != 0 {
		goto w
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if U != 0 {
		goto y
	}
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)+100))
	W = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if W != 0 {
		goto A
	}
	y = x
B:
	if y != 4 {
		goto C
	}
D:
	base.MemoryFill(m, c, int32(75), int32(112))
	i = e
	j = g
	k = p
	goto m
i:
	L = 1
	N = K&131071 + L
	am = 0
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(an)>>(uint(N)%32))&L == am {
		goto r
	}
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g)
	O = q - 112
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(O)
	P = O&65535 + l0
	goto l
s:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap == 5 {
		goto E
	}
F:
	ar = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q)+48)), base.Ui32(s)))
b:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto t
E:
	aq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q)+56)), base.Ui32(s)))
	goto F
u:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if at == 5 {
		goto G
	}
H:
	av = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+48)), base.Ui32(u)))
c:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto v
G:
	au = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+56)), base.Ui32(u)))
	goto H
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	v = aw << 2
	if v == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ay == 5 {
		goto I
	}
J:
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T)+48)), base.Ui32(v)))
d:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto x
I:
	az = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T)+56)), base.Ui32(v)))
	goto J
y:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	w = aB << 2
	if w == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD == 5 {
		goto K
	}
L:
	aF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(V)+48)), base.Ui32(w)))
e:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto z
K:
	aE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(V)+56)), base.Ui32(w)))
	goto L
A:
	h = x
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if X != 0 {
		goto N
	}
O:
	Y = h + 4
	if uint32(Y) < uint32(x+W<<2) {
		h = Y
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	y = aG
	goto B
N:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto O
C:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto D
n:
	ac = int32(uint32(f) >> 16)
	aH = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	ad = aH
	z = l + ac
	goto o
}
func Fn3827(m *base.Module, l0 int32, l1 int32) {
	var q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aU, c, e, h, T, aV, U, V, i, aW, W, X, Y, Z, r int32
	var s, t, u, v, aX, w, j, aY, x, y, aZ, z, aa, a0, a1, a2 int32
	var a3, ab, a4, ac, a5, a6, ad, ae, af, a7, ag, ah, a8, a9, ba, bb int32
	var ai, A, bc, k, bd, aj, be, bf, ak, al, d, B, bg, bh, am, bi int32
	var C, bj, D, E, bk, bl, bm, an, ao, ap, aq, ar, as, l, bn, bo int32
	var at, bp, F, bq, f, G, n, au, br, av, aw, o, bs, ax, ay, az int32
	var aA, H, I, J, K, L, bt, N, p, bu, O, P, bv, aB, Q, aC int32
	var bw, bx, by, bz, aD, bA, aE, bB, aF, bC, aG, bD, bE, aH, bF, bG int32
	var aI, bH, bI, bJ, bK, R, bL, bM, aJ, bN, aK, bO, aL, aM, bP, bQ int32
	var aN, bR, bS, aO, bT, bU, bV, bW, S, bX, bY, aP, bZ int32
	var b0, aQ, aR, aS, aT, b1, b2, b3, b4 int64
	_, _, _, _, _, _ = aY, bu, bL, bN, bX, bZ
	g = 0
	aU = m.G0
	c = aU - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	T = h & 128
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = h & 15
	if U == g {
		s = g
		t = g
		goto c
	}
	V = m.G1
	i = V + 52
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW != W&1073741823 {
		x = 63
		goto d
	}
	if h&3 != 1 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if X == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X - 1
	y = 0
m:
	if y == 0 {
		goto n
	}
	aK = y
o:
	bO = m.G1
	aL = 40
	*(*int32)(unsafe.Add(a, uint32(bO+aL))) = aK
	aM = 8530192
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+aL)))
	m.StepsLeft = b - 1
	aN = Fn927(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	if bR < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bS = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aO = bS
q:
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	bU = *(*int32)(unsafe.Add(a, _consts[20]))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bV == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bW = Fn1018(m, aM)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	bX = Fn985(m, aM, bW, 1, S)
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
r:
	m.StepsLeft = b - 1
	bY = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = 25925896
	m.StepsLeft = b - 1
	bZ = Fn985(m, aN, bY, 1, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = bU
	*(*int32)(unsafe.Add(a, _consts[19])) = bT
	if base.B2i32(aO == 0) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = 8530256
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+40)))
	m.StepsLeft = b - 1
	aH = Fn927(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
	if bF < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bG = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aI = bG
v:
	bH = *(*int32)(unsafe.Add(a, _consts[19]))
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bJ == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bK = Fn1018(m, aG)
	a = m.M
	b = m.StepsLeft
	R = 25925896
	m.StepsLeft = b - 1
	bL = Fn985(m, aG, bK, 1, R)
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
w:
	m.StepsLeft = b - 1
	bM = Fn1018(m, aH)
	a = m.M
	b = m.StepsLeft
	aJ = 25925896
	m.StepsLeft = b - 1
	bN = Fn985(m, aH, bM, 1, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = bI
	*(*int32)(unsafe.Add(a, _consts[19])) = bH
	if base.B2i32(aI == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = x
	goto m
c:
	u = e + 4
z:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aX = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v), base.Ui32(s)))
	if v != aX {
		goto z
	}
	w = 0
	if base.B2i32(U == w)|base.B2i32(T == w) == w {
		goto A
	}
B:
	j = 0
	if base.B2i32(aV == j)&base.B2i32(j <= v) != 0 {
		x = j
		goto d
	}
	aY = base.AtomicNotify(m, u, int32(0), int32(1))
	x = j
	goto d
g:
	if T != 0 {
		goto C
	}
D:
	Y = W << 1 & (h << 29) >> 31 & 2147483647
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	if r == V+124 {
		s = Y
		t = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r-4))) = Z
	s = Y
	t = i
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = e + 16
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 0
	goto B
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aZ != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	ac = c + 20
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	ad = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, a5, l0+120)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ae = 1
	if uint32(ad) <= uint32(ae) {
		goto H
	}
	af = ad
I:
	aQ = b0 - base.I64_extend_i32_u(af)
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aQ
	if 0 < aQ {
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	if a7&1 != 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ag == 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ah == 0 {
		goto j
	}
	a8 = 0
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if a9 == a8 {
		goto j
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(ba)
j:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if bb != 0 {
		goto a
	}
	if ag == 0 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 1000
i:
	ak = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	m.StepsLeft = b - 1
	al = Fn1044(m, ak)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto L
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(bq+40))) = al
	goto h
E:
	z = 0
	aa = g
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+z)))
	a2 = *(*int32)(unsafe.Add(a, _consts[46]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+324))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	ab = aa + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(a4) {
		z = z + 4
		aa = ab
		goto M
	}
	goto F
N:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = Fn1044(m, bB)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto O
	}
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC+40))) = aF
	goto h
a:
	goto N
H:
	af = ae
	goto I
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = 0
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	au = n & 128
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = n & 15
	if av == G {
		I = G
		J = G
		goto e
	}
	aw = m.G1
	o = aw + 52
	bs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs != ax&1073741823 {
		O = 63
		goto f
	}
	if n&3 != 1 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ay == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ay - 1
	P = 0
P:
	if P != 0 {
		aK = P
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != aE {
		goto S
	}
T:
	if B != 0 {
		goto G
	}
	goto a
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ai = 8
	A = c + ai
	bc = m.G0
	k = bc - 16
	m.G0 = k
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	aj = Fn918(m, bd, 1, k+ai)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	aR = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aS = 1000000000
	aT = base.I64_div_u_s(aR, aS)
	*(*int64)(unsafe.Add(a, uint32(A))) = aT
	b1 = aR - aT*aS
	*(*uint32)(unsafe.Add(a, uint32(A)+8)) = uint32(b1)
W:
	m.G0 = k + 16
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bf != 0 {
		goto U
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(b2) <= uint64(b3+b4*1000000000) {
		goto a
	}
	goto K
V:
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(be+40))) = aj
	goto W
L:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bi != 0 {
		goto X
	}
	C = am - 4
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj == 0 {
		goto b
	}
	D = C
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto l
	}
	E = D
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm != 0 {
		goto ab
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = ao - 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if aq != 0 {
		goto ac
	}
	ar = ap
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	if aq == 0 {
		E = ap
		goto aa
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(as)+192))
	if l != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
X:
	C = 0
	goto Y
ab:
	if an != 0 {
		goto b
	}
	goto l
ac:
	ar = 0
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	at = *(*int32)(unsafe.Add(a, uint32(l)+1816))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bp != 0 {
		goto ah
	}
	F = at - 4
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	D = F
	goto Z
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bo = *(*int32)(unsafe.Add(a, uint32(as)+196))
	if bn == bo {
		goto ag
	}
	goto af
ah:
	F = 0
	goto ai
f:
	P = O
	goto P
e:
	K = f + 4
aj:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	bt = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(L), base.Ui32(I)))
	if L != bt {
		goto aj
	}
	N = 0
	if base.B2i32(av == N)|base.B2i32(au == N) == N {
		goto ak
	}
al:
	p = 0
	if base.B2i32(br == p)&base.B2i32(p <= L) != 0 {
		O = p
		goto f
	}
	bu = base.AtomicNotify(m, K, int32(0), int32(1))
	O = p
	goto f
k:
	if au != 0 {
		goto am
	}
an:
	az = ax << 1 & (n << 29) >> 31 & 2147483647
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aA))) = H
	if H == aw+124 {
		I = az
		J = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H-4))) = aA
	I = az
	J = o
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = f + 16
	goto an
ak:
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = 0
	goto al
Q:
	aB = 0
	Q = aB
	aC = aB
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+Q)))
	by = *(*int32)(unsafe.Add(a, _consts[46]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+324))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, bx)
	a = m.M
	b = m.StepsLeft
	aD = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aD) < uint32(bA) {
		Q = Q + 4
		aC = aD
		goto ao
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto T
O:
	m.G0 = c + 32
	m.StepsLeft = b
	return
u:
	aI = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
p:
	aO = 0
	goto q
s:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn3972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Y, g, Z, w, e, aa, ab, h, ac, ad, ae, x, l, af, y int32
	var ag, ah, z, A, ai, B, aj, C, ak, D, E, F, G, H, I, J int32
	var K, n, o, d, p, q, r, s, t, L, al, f, am, an, ao, ap int32
	var aq, ar, as, i, c, u, j, N, O, at, P, au, av, aw, Q, R int32
	var S, T, U, V, W, X, ax, k, ay int32
	var az, aA int64
	v = 0
	Y = base.I32_div_s(l1-l0, int32(20))
	switch Y {
	case 0, 1:
		goto b
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	J = l0 + 40
	m.StepsLeft = b - 1
	Fn3971(m, l0, l0+20, J)
	a = m.M
	b = m.StepsLeft
	K = l0 + 60
	if K == l1 {
		goto b
	}
	o = J
	p = K
	r = v
	t = v
	n = o
	d = p
	q = r
	s = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(ao) <= uint32(am) {
		U = s
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = base.B2i32(f == 4)
	if aq == 0 {
		goto j
	}
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = l0 + i
	az = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(c+60))) = az
	u = c + 52
	aA = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c+72))) = aA
	j = c + 48
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 4
	*(*int32)(unsafe.Add(a, uint32(c+68))) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c+56))) = O
	*(*int32)(unsafe.Add(a, uint32(u))) = O
n:
	if i == -40 {
		Q = l0
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if at == 0 {
		goto a
	}
	P = i - 20
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(au) < uint32(aw) {
		i = P
		goto l
	}
	Q = l0 + P + 60
o:
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R != 4 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ap
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ar
	if f == 4 {
		goto r
	}
	S = f
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	T = s + 1
	if T != 8 {
		U = T
		goto c
	}
	m.StepsLeft = b
	return base.B2i32(d+20 == l1)
a:
	X = 0
	ax = m.G0
	k = ax - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	m.StepsLeft = b - 1
	ay = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ay
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 1
h:
	I = 20
	m.StepsLeft = b - 1
	Fn3970(m, l0, l0+I, l0+40, l0+60, l1-I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
g:
	H = 20
	m.StepsLeft = b - 1
	Fn3969(m, l0, l0+H, l0+40, l1-H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
f:
	G = 20
	m.StepsLeft = b - 1
	Fn3971(m, l0, l0+G, l1-G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
e:
	g = l1 - 8
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto a
	}
	e = l1 - 12
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ac) <= uint32(ab) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 4 {
		goto t
	}
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = l1 - 20
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	y = l1 - 16
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	z = 4
	A = l1 - z
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	C = aj << 2
	if C != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	E = 4
	if h == E {
		goto y
	}
	F = h
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	m.StepsLeft = b
	return 1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	goto d
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, int32(4), ak, C)
	goto x
y:
	F = E
	goto z
c:
	V = 20
	W = d + V
	if W != l1 {
		o = d
		p = W
		r = q + V
		t = U
		n = o
		d = p
		q = r
		s = t
		goto i
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c+68))) = 4
	goto n
p:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	S = 4
	goto s
}
func Fn4015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, ar, c, as, at, L, y, j, N, au, O, P, Q, R, e, z int32
	var S, f, T, n, U, A, B, C, V, W, X, Y, o, Z, aa, g int32
	var h, ab, D, ac, p, ad, k, E, ae, af, l, i, ag, q, r, ah int32
	var F, ai, aj, ak, G, al, s, d, t, am, u, an, v, ao, H, ap int32
	var w, aq, I, av, J int32
	var K int64
	_, _ = au, av
	x = 0
	ar = m.G0
	c = ar - 160
	m.G0 = c
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+32)))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	L = at & -112
	if L|base.B2i32(127 < uint32(l2)) == x {
		goto f
	}
	K = 0
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = K
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+28)) = uint8(j)
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 4294967321
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 25808120
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 25808064
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = K
	*(*int64)(unsafe.Add(b, uint32(c)+48)) = K
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = 4785074604081152
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 60
	N = c + 8
	m.StepsLeft = a - 1
	au = Fn8669(m, N, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4016(m, N, base.B2i32(L != j))
	b = m.M
	a = m.StepsLeft
	O = *(*int32)(unsafe.Add(b, uint32(c)+24))
	P = 2
	Q = base.I32_div_s(O, P)
	if O < P {
		I = j
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if as&1 != 0 {
		goto g
	}
	e = j
	z = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = R + z<<3
	f = *(*int32)(unsafe.Add(b, uint32(S)))
	T = 4
	n = *(*int32)(unsafe.Add(b, uint32(S+T)))
	U = n - 1
	if T < e-f+U {
		goto b
	}
	if n <= f {
		p = e
		goto c
	}
	A = (n - f) & 3
	if A == 0 {
		goto i
	}
	B = l3 + e<<2
	C = f
	V = A
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(B))) = C
	W = 1
	X = C + W
	Y = V - W
	if Y != 0 {
		B = B + 4
		C = X
		V = Y
		goto j
	}
	o = e + A
	Z = X
k:
	if 4294967292 < uint32(f-n) {
		p = o
		goto c
	}
	aa = o
	g = Z
	h = l3 + o<<2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = g
	ab = g + 3
	*(*int32)(unsafe.Add(b, uint32(h+12))) = ab
	*(*int32)(unsafe.Add(b, uint32(h+8))) = g + 2
	D = 4
	*(*int32)(unsafe.Add(b, uint32(h+D))) = g + 1
	ac = aa + D
	if ab != U {
		aa = ac
		g = g + D
		h = h + 16
		goto l
	}
	p = ac
c:
	ad = z + 1
	if ad != Q {
		e = p
		z = ad
		goto h
	}
	I = p
a:
	m.StepsLeft = a - 1
	av = Fn8674(m, c+8)
	b = m.M
	a = m.StepsLeft
	J = I
d:
	m.G0 = c + 160
	m.StepsLeft = a
	return J
b:
	*(*int32)(unsafe.Add(b, _consts[0])) = 8595280
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = j
	E = x
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = R + E<<3
	af = 4
	l = *(*int32)(unsafe.Add(b, uint32(ae+af)))
	i = *(*int32)(unsafe.Add(b, uint32(ae)))
	if af < l+(k-i)-1 {
		goto b
	}
	if l <= i {
		w = k
		goto e
	}
	ag = (l - i) & 3
	if ag == 0 {
		goto n
	}
	q = k
	r = i
	ah = ag
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r <= 255 {
		goto p
	}
	F = q
q:
	ai = 1
	aj = r + ai
	ak = ah - ai
	if ak != 0 {
		q = F
		r = aj
		ah = ak
		goto o
	}
	G = F
	al = aj
r:
	if 4294967292 < uint32(i-l) {
		w = G
		goto e
	}
	s = G
	d = al
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d <= 255 {
		goto t
	}
	t = s
u:
	am = d + 1
	if am <= 255 {
		goto v
	}
	u = t
w:
	an = d + 2
	if an <= 255 {
		goto x
	}
	v = u
y:
	ao = d + 3
	if ao <= 255 {
		goto z
	}
	H = v
A:
	ap = d + 4
	if l != ap {
		s = H
		d = ap
		goto s
	}
	w = H
e:
	aq = E + 1
	if aq != Q {
		k = w
		E = aq
		goto m
	}
	I = w
	goto a
B:
	*(*int32)(unsafe.Add(b, uint32(l3))) = l2
	J = 1
	goto d
f:
	y = l2 & 95
	if 25 < uint32(y-65) {
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = y
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = y | 32
	J = 2
	goto d
i:
	o = e
	Z = f
	goto k
n:
	G = k
	al = i
	goto r
p:
	*(*int32)(unsafe.Add(b, uint32(l3+q<<2))) = r
	F = q + 1
	goto q
t:
	*(*int32)(unsafe.Add(b, uint32(l3+s<<2))) = d
	t = s + 1
	goto u
v:
	*(*int32)(unsafe.Add(b, uint32(l3+t<<2))) = am
	u = t + 1
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(l3+u<<2))) = an
	v = u + 1
	goto y
z:
	*(*int32)(unsafe.Add(b, uint32(l3+v<<2))) = ao
	H = v + 1
	goto A
}
func Fn4111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, c, ag, K, L, ah, f, N, w, n, O, ai, P, o, q int32
	var aj, Q, ak, R, h, al, r, am, an, s, x, y, z, ao, ap, A int32
	var e, B, aq, ar, as, S, T, U, V, l, at, i, p, au, t, av int32
	var W, X, C, D, Y, j, Z, aw, k, u, aa, ax, E, ay, az, ab int32
	var v, ac, aA, F, aB, aC, aD, ad, G, H, aE, g, I, aF int32
	var ae, af, aG float32
	J = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == J {
		h = J
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = 1
	L = base.I32_popcnt(c)
	if uint32(L) <= uint32(K) {
		f = (c - K) & d
		goto c
	}
	if uint32(d) < uint32(c) {
		f = d
		goto c
	}
	ah = base.I32_rem_u_s(d, c)
	f = ah
c:
	N = *(*int32)(unsafe.Add(a, uint32(ag+f<<2)))
	if N == 0 {
		h = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	if w == 0 {
		h = f
		goto a
	}
	if uint32(L) < 2 {
		goto l
	}
	o = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d != q {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ak != d {
		goto d
	}
	G = o
	H = 0
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.StepsLeft = b
	return
o:
	aE = m.G0
	g = aE - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8398187
	I = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, I, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	aF = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn973(m, aF, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(am) <= 15 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = (0-x)&7 + x
	z = y + 16
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(ao) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = z
	if y != 0 {
		e = y
		goto q
	}
f:
	m.StepsLeft = b - 1
	ap = Fn2611(m, r, 16)
	a = m.M
	b = m.StepsLeft
	A = ap
r:
	if A == 0 {
		goto o
	}
	e = A
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = base.F32_convert_i32_u(as + 1)
	af = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	if base.F32_gt(ae, base.F32_mul(af, base.F32_convert_i32_u(c))) != 0 {
		goto s
	}
	S = c
t:
	if S != 0 {
		k = c
		u = h
		goto b
	}
	T = 1
	U = base.B2i32(c&(c-T) != 0) | base.B2i32(uint32(c) < 3) | c<<(uint(T)%32)
	V = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ae, af)))
	if uint32(V) < uint32(U) {
		goto u
	}
	l = V
v:
	if l == 1 {
		i = 2
		goto g
	}
	if l&(l-1) == 0 {
		i = l
		goto g
	}
	m.StepsLeft = b - 1
	at = Fn606(m, l)
	a = m.M
	b = m.StepsLeft
	i = at
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) <= uint32(p) {
		goto w
	}
	Y = i
x:
	m.StepsLeft = b - 1
	Fn4086(m, l1, Y)
	a = m.M
	b = m.StepsLeft
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = j - 1
	if j&Z == 0 {
		goto y
	}
	if uint32(d) < uint32(j) {
		goto z
	}
	aw = base.I32_rem_u_s(d, j)
	k = j
	u = aw
b:
	aa = u << 2
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(aa+ax)))
	if E == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	*(*int32)(unsafe.Add(a, uint32(E))) = e
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aD + ad
	G = e
	H = ad
	goto e
l:
	n = w
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if d != O {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ai != d {
		goto j
	}
	G = n
	H = 0
	goto e
D:
	h = f
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P != 0 {
		n = P
		goto B
	}
	goto D
C:
	if (c-1)&O != f {
		h = f
		goto a
	}
	goto j
E:
	h = f
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != 0 {
		o = R
		goto m
	}
	goto E
n:
	if uint32(c) <= uint32(q) {
		goto F
	}
	Q = q
G:
	if Q != f {
		h = f
		goto a
	}
	goto d
F:
	aj = base.I32_rem_u_s(q, c)
	Q = aj
	goto G
p:
	m.StepsLeft = b - 1
	an = Fn2612(m, r, 16)
	a = m.M
	b = m.StepsLeft
	A = an
	goto r
s:
	S = B
	goto t
u:
	l = U
	goto v
w:
	if uint32(p) <= uint32(i) {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aG = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	t = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(au), aG)))
	if base.B2i32(uint32(p) < 3)|base.B2i32(1 < uint32(base.I32_popcnt(p))) != 0 {
		goto H
	}
	W = 1
	if uint32(t) < 2 {
		goto I
	}
	X = W << (uint(32-base.I32_clz(t-W)) % 32)
J:
	C = X
K:
	if uint32(C) < uint32(i) {
		goto L
	}
	D = C
M:
	if uint32(p) <= uint32(D) {
		goto h
	}
	Y = D
	goto x
H:
	m.StepsLeft = b - 1
	av = Fn606(m, t)
	a = m.M
	b = m.StepsLeft
	C = av
	goto K
I:
	X = t
	goto J
L:
	D = i
	goto M
y:
	k = j
	u = Z & d
	goto b
z:
	k = j
	u = d
	goto b
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(az+aa))) = l1 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = k - 1
	if k&ac == 0 {
		goto N
	}
	if uint32(v) < uint32(k) {
		F = v
		goto k
	}
	aA = base.I32_rem_u_s(v, k)
	F = aA
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aB+F<<2))) = e
	goto i
N:
	F = v & ac
	goto k
}
func Fn4248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, l, d, g, J, K, n, L, o, p, q, r, N, O int32
	var P, h, s, Q, i, t, e, j, R, S, u, T, v, w, x, y int32
	var U, V, W, X, Y, z, f, k, Z, aa, A, ab, B, C, D, E int32
	var ac, ad, ae, af, ag, F, G, ah, ai int32
	H = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(H)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 92 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < s {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if af != 0 {
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h - F
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(d < g) {
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(P)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + 1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(c) < uint32(J)) {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		O = int32(*(*uint8)(unsafe.Add(a, uint32(N+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if K != 0 {
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(n)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	p = -1
	if 65535 < uint32(o) {
		goto e
	}
	q = p
f:
	if o == 2097152 {
		goto g
	}
	r = q
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + d
	goto a
e:
	q = -2
	goto f
g:
	r = p
	goto h
b:
	m.StepsLeft = b - 1
	Fn4228(m, c+14, l0, i, 0, l1)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(G)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if (G|ah)&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn4231(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	goto a
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(Q+h))))
	if i != 45 {
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if X&144 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 45
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f < k {
		goto l
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
	goto a
i:
	if i != 98 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(e < j) {
		W = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(W)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(c) < uint32(R)) {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		V = int32(*(*uint8)(unsafe.Add(a, uint32(U+e))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if S != 0 {
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(u)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	w = -1
	if 65535 < uint32(v) {
		goto m
	}
	x = w
n:
	if v == 2097152 {
		goto o
	}
	y = x
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + e
	goto a
m:
	x = -2
	goto n
o:
	y = w
	goto p
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if Y&1 == 0 {
		goto b
	}
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(c) < uint32(Z)) {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+f))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aa != 0 {
		goto a
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(A)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	C = -1
	if 65535 < uint32(B) {
		goto q
	}
	D = C
r:
	if B == 2097152 {
		goto s
	}
	E = D
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + f
	goto a
q:
	D = -2
	goto r
s:
	E = C
	goto t
}
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, l, d, g, K, L, n, N, o, p, q, r, O, P int32
	var Q, h, s, R, i, t, e, j, S, T, u, U, v, w, x, y int32
	var V, W, X, Y, Z, z, f, k, aa, ab, A, ac, B, C, D, E int32
	var ad, ae, af, ag, ah, F, G, H, ai, aj int32
	I = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(I)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 92 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < s {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ag != 0 {
		goto a
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h - F
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(d < g) {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(Q)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + 1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(c) < uint32(K)) {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		P = int32(*(*uint8)(unsafe.Add(a, uint32(O+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if L != 0 {
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(n)
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	p = -1
	if 65535 < uint32(o) {
		goto e
	}
	q = p
f:
	if o == 2097152 {
		goto g
	}
	r = q
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + d
	goto a
e:
	q = -2
	goto f
g:
	r = p
	goto h
b:
	G = 0
	m.StepsLeft = b - 1
	Fn4276(m, c+8, l0, i, G, l1, G, l2, l3)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(H)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if (H|ai)&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn4283(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = aj
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(R+h))))
	if i != 45 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if Y&144 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 45
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f < k {
		goto l
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
	goto a
i:
	if i != 98 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(e < j) {
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(X)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(c) < uint32(S)) {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		W = int32(*(*uint8)(unsafe.Add(a, uint32(V+e))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if T != 0 {
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(u)
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	w = -1
	if 65535 < uint32(v) {
		goto m
	}
	x = w
n:
	if v == 2097152 {
		goto o
	}
	y = x
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + e
	goto a
m:
	x = -2
	goto n
o:
	y = w
	goto p
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if Z&1 == 0 {
		goto b
	}
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(c) < uint32(aa)) {
		ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+f))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ab != 0 {
		goto a
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(A)
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	C = -1
	if 65535 < uint32(B) {
		goto q
	}
	D = C
r:
	if B == 2097152 {
		goto s
	}
	E = D
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + f
	goto a
q:
	D = -2
	goto r
s:
	E = C
	goto t
}
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, C, b, D, E, g, k, h, F, G, H, i, I, J, e, K int32
	var L, l, N, f, O, P, n, Q, o, R, p, S, T, U, V, q int32
	var j, W, X, d, r, s, t, u, v, Y, Z, aa, ab, ac, ad, ae int32
	var w, x, y, af, ag, ah, ai int32
	var z, A int64
	B = l4
	C = m.G0
	b = C - 352
	m.G0 = b
	m.StepsLeft = c - 1
	Fn4323(m, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if D&3 == 2 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if E&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	k = g & 3
	if 2 <= uint32(k) {
		goto d
	}
	i = g & -4
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if I&1 != 0 {
		goto e
	}
	e = i
f:
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if K&1 != 0 {
		goto g
	}
	l = e
h:
	N = *(*int32)(unsafe.Add(a, uint32(l+32)))
	f = N
b:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 16
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	n = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if n != 0 {
		goto i
	}
	o = 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	U = *(*int32)(unsafe.Add(a, uint32(l7)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	q = 8
	j = b + q
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = j | 4
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	z = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = z
	X = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(X)
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	r = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l6 + q
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o + P
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -64512
	u = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
	v = S & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+315)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+314)) = uint8(base.B2i32(p|v == d))
	m.StepsLeft = c - 1
	Y = Fn4729(m, j)
	a = m.M
	c = m.StepsLeft
	if Y != t {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+350)) = uint16(ab)
	m.StepsLeft = c - 1
	ac = Fn4344(m, l1, j, aa, Z, R, l3, 1, b+350)
	a = m.M
	c = m.StepsLeft
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	w = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if u != w {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s != x {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != y {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
a:
	m.G0 = b + 352
	m.StepsLeft = c
	return
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 3 {
		goto r
	}
	h = g & -4
	F = 0
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if G&1 == F {
		f = h
		goto b
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	f = H & -8
	goto b
e:
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	e = J & -8
	goto f
g:
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	l = L & -8
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = Q + 33
	goto j
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	ae = ad + 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+18)) = uint8(ae)
	goto k
l:
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	goto m
n:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto o
p:
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
	goto q
}
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, p, Y, Z, aa, ab, ac, ad, ae, h, af, q int32
	var ag, r, s, c, ah, t, u, v, i, w, ai, aj, ak, x, al, am int32
	var an, y, ao, ap, j, aq, ar, as, z, at, au, av, aw, ax, A, g int32
	var B, ay, az, aA, C, aB, aC, aD, e, D, E, aE, aF, aG, F, aH int32
	var aI, aJ, G, aK, aL, k, aM, aN, aO, H, aP, aQ, aR, aS, aT, f int32
	var I, J, aU, aV, aW, K, aX, aY, aZ, L, a0, a1, l, a2, a3, a4 int32
	var N, a5, a6, a7, a8, a9, d, O, P, ba, bb, bc, Q, bd, be, bf int32
	var R, bg, bh, n, bi, bj, bk, S, bl, bm, bn, bo, bp, o, bq int32
	if l1 == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if T == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	p = X
c:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if aa&48 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+296))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad<<3)+uint32(_consts[49]))))
	if ae&16 != 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = int32(uint32(r) >> 8)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch r & 255 {
	case 0, 3, 4, 5, 6:
		goto f
	default:
	case 2:
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = ah
	u = s&255 - 1
h:
	v = u + t
	if v < 256 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = U
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(h)+64))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = af + q
	ag = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ag + q
	goto e
g:
	t = 0
	u = s & 255
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w == ai {
		goto j
	}
	x = w
k:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = 107
	*(*uint8)(unsafe.Add(a, uint32(x+al))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = an + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	j = y
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aq == j {
		goto m
	}
	z = j
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(z+at))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av + 1
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ax + A
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g + A
	m.StepsLeft = b - 1
	Fn4706(m, c, g)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == ay {
		goto p
	}
	C = B
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(C+aB))) = uint8(v)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = e + 16
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E == aE {
		goto s
	}
	F = E
t:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(F+aH))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	k = G
u:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aM == k {
		goto v
	}
	H = k
w:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(H+aP))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aT + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, g)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		goto y
	}
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if P == ba {
		goto A
	}
	Q = P
B:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = 31
	*(*uint8)(unsafe.Add(a, uint32(Q+bd))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = bf + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	n = R
C:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bi == n {
		goto D
	}
	S = n
E:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(S+bl))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn + 1
F:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+68))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bp + o
	m.StepsLeft = b - 1
	Fn4706(m, d, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, d, 25457472, o)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq)+308)) = 8434966
	m.StepsLeft = b
	return o
G:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = ap
	goto l
j:
	m.StepsLeft = b - 1
	aj = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = ak
	goto k
H:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aw)
	goto o
m:
	m.StepsLeft = b - 1
	ar = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = as
	goto n
I:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aD)
	goto r
p:
	m.StepsLeft = b - 1
	az = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = aA
	goto q
J:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = aL
	goto u
s:
	m.StepsLeft = b - 1
	aF = Fn11088(m, D, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = aG
	goto t
K:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aS)
	goto x
v:
	m.StepsLeft = b - 1
	aN = Fn11088(m, D, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = aO
	goto w
y:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = f + 16
	J = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if J == aU {
		goto L
	}
	K = J
M:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = 48
	*(*uint8)(unsafe.Add(a, uint32(K+aX))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	l = L
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if a2 == l {
		goto O
	}
	N = l
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(N+a5))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7 + 1
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = a9 + 1
	m.StepsLeft = b - 1
	Fn4706(m, f, g)
	a = m.M
	b = m.StepsLeft
	goto z
R:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = a1
	goto N
L:
	m.StepsLeft = b - 1
	aV = Fn11088(m, I, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	K = aW
	goto M
S:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(a8)
	goto Q
O:
	m.StepsLeft = b - 1
	a3 = Fn11088(m, I, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = a4
	goto P
T:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = bh
	goto C
A:
	m.StepsLeft = b - 1
	bb = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = bc
	goto B
U:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bo)
	goto F
D:
	m.StepsLeft = b - 1
	bj = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = bk
	goto E
}
func Fn4877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aE, aF, aG, R, i, aH, aI, S, aJ, T, g, y, U, V, W int32
	var aK, aL, k, X, s, p, Y, aM, q, Z, aa, t, ab, u, z, ac int32
	var ad, A, aN, ae, af, ag, ah, B, v, C, aO, ai, aj, ak, al, am int32
	var aP, aQ, an, ao, aR, aS, aT, aU, aV, aW, D, aX, ap, f, l, E int32
	var aY, aZ, a0, w, a1, aq, a2, d, n, a3, e, ar, a4, a5, as, a6 int32
	var a7, at, a8, a9, ba, bb, F, bc, bd, G, au, av, be, x, H, aw int32
	var bf, bg, bh, I, bi, bj, j, bk, bl, bm, ax, bn, h, bo, bp, c int32
	var J, bq, K, ay, L, br, N, az, aA, O, P, bs, aB, bt, r int32
	var o, aC, aD, bu int64
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if aE&32 != 0 {
		goto h
	}
i:
	R = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	S = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(S != 25515568)&base.B2i32(S != 25515592) != 0 {
		r = R
		goto d
	}
	aJ = m.G0
	T = 16
	g = aJ - T
	m.G0 = g
	o = *(*int64)(unsafe.Add(a, uint32(i+T)))
	y = base.I32_wrap_i64(o)
	U = y & 96
	V = 0
	if base.B2i32(U == V)&base.B2i32(y&7 != 6) == V {
		goto j
	}
	if o&256 == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[24])))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+1480))
	m.StepsLeft = b - 1
	Fn6986(m, g+4, i, aW)
	a = m.M
	b = m.StepsLeft
	D = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aX == D {
		f = D
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap&24 != 0 {
		f = D
		goto a
	}
	f = base.B2i32(ap&1 == 0)
a:
	m.G0 = g + 16
	if f == 0 {
		r = R
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	E = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+792))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = a1 + aq
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = w
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = a2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	n = 0
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + ar
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	m.StepsLeft = b - 1
	a5 = Fn6852(m, d, l2, aq, e+ar)
	a = m.M
	b = m.StepsLeft
	if a5 == n {
		h = n
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if a6&64 != 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(as+32)))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if a8 != 0 {
		F = at
		goto m
	}
	m.StepsLeft = b - 1
	a9 = Fn6760(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		h = n
		goto c
	}
n:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	F = bb
m:
	if F == 0 {
		h = n
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+30)))
	if uint32(G) <= 16 {
		goto o
	}
	x = 25
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+56)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if H == bh {
		goto f
	}
	I = x & 255
	if base.B2i32(28 <= uint32(I))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(I)%32))&1 == 0) != 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[50])))
	m.StepsLeft = b - 1
	bj = Fn5881(m, d, 25377512, aw, H, bi, 0)
	a = m.M
	b = m.StepsLeft
	h = bj
c:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	m.G0 = e + 16
	if h == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	O = 2
s:
	P = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = E
	if E != 0 {
		goto t
	}
	aB = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = aB
	if P == 0 {
		r = O
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)+792))
	*(*int32)(unsafe.Add(a, uint32(P)+792)) = bt - 1
	r = O
d:
	m.StepsLeft = b
	return r
h:
	aF = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+42)))
	if aG&8 != 0 {
		r = 1
		goto d
	}
	goto i
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = o & 256
	if U != 0 {
		goto y
	}
	W = 0
z:
	if W == 0 {
		goto A
	}
	f = base.B2i32(aC != 0)
	goto a
y:
	W = y & 16
	goto z
A:
	if base.B2i32(aC == 0) == 0 {
		goto B
	}
	if base.B2i32(o&32 == 0) == 0 {
		goto C
	}
	if o&64 == 0 {
		goto D
	}
	if o&8 == 0 {
		goto x
	}
	k = g + 4
	X = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(i+48)))
	if aD&-4294967296 == -489626271744 {
		goto E
	}
	s = 0
F:
	p = X
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if Y != 0 {
		p = Y
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+396))
	if aM == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+392))
	Z = -2
	aa = s * -480352335
	if uint32(aa) <= 1 {
		goto H
	}
	t = aa & Z
I:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+384)))
	u = int32(uint32(t) >> (uint(ab) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(q+u<<2)))
	if z == 0 {
		goto e
	}
	ac = 32 - ab
	if q != 0 {
		goto J
	}
	ad = 0
K:
	A = q + ad<<2
	if t == z&-2 {
		goto L
	}
M:
	ae = -1
	af = int32(int64(ae<<(uint(ac)%32)) ^ int64(ae))
	ag = af & (u + 1)
	ah = *(*int32)(unsafe.Add(a, uint32(q+ag<<2)))
	if ah == 0 {
		goto e
	}
	B = 2
	v = ag
	C = ah
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == C&-2 {
		goto O
	}
P:
	ai = (B + v) & af
	aj = *(*int32)(unsafe.Add(a, uint32(q+ai<<2)))
	if aj != 0 {
		B = B + 1
		v = ai
		C = aj
		goto N
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
Q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aQ == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(X)+376))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if uint32(aR) <= uint32(an) {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+an*36)+1)))
	f = int32(uint32(aT) >> 7)
	goto a
B:
	f = 1
	goto a
C:
	aK = *(*int32)(unsafe.Add(a, uint32(i+32)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+41)))
	f = int32(uint32(aL) >> 7)
	goto a
D:
	f = 0
	goto a
E:
	s = base.I32_wrap_i64(aD)
	goto F
H:
	t = Z
	goto I
J:
	ad = int32(1) << (uint(ac) % 32)
	goto K
g:
	if uint32(al) < 2 {
		goto e
	}
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+9)) = uint16(am)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(am)
	bu = *(*int64)(unsafe.Add(a, uint32(A+ak*12)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = bu
	goto Q
L:
	aN = *(*int32)(unsafe.Add(a, uint32(A+u*12)))
	if aN == s {
		ak = u
		al = z
		goto g
	}
	goto M
O:
	aO = *(*int32)(unsafe.Add(a, uint32(A+v*12)))
	if aO == s {
		ak = v
		al = C
		goto g
	}
	goto P
k:
	f = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	a7 = Fn6762(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto n
	}
	h = n
	goto c
o:
	au = 4
	if uint32(G) <= uint32(au) {
		goto R
	}
	av = G
S:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[51]))))
	x = be
	goto p
R:
	av = au
	goto S
f:
	switch x&255 - 2 {
	case 0:
		j = 0
		goto b
	default:
	case 3:
		goto T
	case 7:
		goto U
	case 11:
		goto V
	case 15:
		goto W
	case 19:
		goto X
	case 23:
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+56)))
	ax = *(*int32)(unsafe.Add(a, uint32(bm+j<<2)+876))
	if ax != 0 {
		h = ax
		goto c
	}
	m.StepsLeft = b - 1
	bn = Fn5434(m, d, x&255)
	a = m.M
	b = m.StepsLeft
	h = bn
	goto c
T:
	j = 1
	goto b
Y:
	j = 6
	goto b
X:
	j = 5
	goto b
W:
	j = 4
	goto b
V:
	j = 3
	goto b
U:
	j = 2
	goto b
r:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 0
	J = c + 1104
	bq = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if J == bq {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	L = c + 1128
	br = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if L == br {
		goto ab
	}
ac:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = aA
	O = aA
	goto s
Z:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	K = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = K + 3936
	ay = *(*int32)(unsafe.Add(a, uint32(K)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+3940)) = J
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = N + 3816
	az = *(*int32)(unsafe.Add(a, uint32(N)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+3820)) = L
	goto ac
t:
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aB = bs
	goto u
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var j, k, C, D, E, l, F, G, H, n, I, J, f, K, L, N int32
	var o, O, P, Q, R, S, T, p, q, U, V, W, r, X, s, Y int32
	var t, Z, aa, g, ab, ac, ad, u, ae, af, ag, ah, ai, aj, c, v int32
	var d, ak, al, w, am, an, ao, x, ap, aq, h, ar, as, at, y, au int32
	var av, aw, ax, ay, az, aA, aB, aC, z, aD, aE, aF, A, aG, aH, i int32
	var aI, aJ, aK, B, aL, aM, aN, aO, aP, aQ int32
	e = l2 & -4294967296
	if e != -515396075520 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn11177(m, l0, l1, 0, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
b:
	if l2&-17179869184 == -532575944704 {
		goto c
	}
	c = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == -489626271744 {
		goto d
	}
	if d == v {
		goto e
	}
	z = d
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = 10
	*(*uint8)(unsafe.Add(a, uint32(z+aD))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	i = A
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aI == i {
		goto h
	}
	B = i
i:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aL))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + 1
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aP + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aQ = Fn11177(m, l0, l1, 0, 109)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aQ
a:
	if e != -541165879296 {
		goto b
	}
	j = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == C {
		goto k
	}
	l = k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 11
	*(*uint8)(unsafe.Add(a, uint32(l+F))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	f = n
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == f {
		goto n
	}
	o = f
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(o+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 1
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
q:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = J
	goto m
k:
	m.StepsLeft = b - 1
	D = Fn11088(m, j, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = E
	goto l
r:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R)
	goto p
n:
	m.StepsLeft = b - 1
	L = Fn11088(m, j, 1, 64)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = N
	goto o
c:
	p = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == U {
		goto s
	}
	r = q
t:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(r+X))) = uint8(s)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = Y + s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	g = t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab == g {
		goto v
	}
	u = g
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(u+ae))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + 1
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aj = Fn11179(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aj
y:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = aa
	goto u
s:
	m.StepsLeft = b - 1
	V = Fn11088(m, p, 1, 64)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = W
	goto t
z:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	goto x
v:
	m.StepsLeft = b - 1
	ac = Fn11088(m, p, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = ad
	goto w
d:
	if d == v {
		goto A
	}
	w = d
B:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = 7
	*(*uint8)(unsafe.Add(a, uint32(w+am))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	h = x
C:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ar == h {
		goto D
	}
	y = h
E:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(y+au))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + 1
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	az = Fn11177(m, l0, l1, 0, 67)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aA = Fn11177(m, l0, az, 0, 109)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aA
G:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = aq
	goto C
A:
	m.StepsLeft = b - 1
	ak = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = al
	goto B
H:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	goto F
D:
	m.StepsLeft = b - 1
	as = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = at
	goto E
I:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = aH
	goto g
e:
	m.StepsLeft = b - 1
	aB = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = aC
	goto f
J:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aO)
	goto j
h:
	m.StepsLeft = b - 1
	aJ = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = aK
	goto i
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aq, y, d, V, W, z, b, A, X, B, Y, C, n, Z, D int32
	var o, aa, E, p, ab, q, f, ac, ad, k, F, ae, G, af, H, r int32
	var ag, I, s, ah, J, t, ai, K, g, aj, ak, u, v, al, ar, e int32
	var L, as, am, an, N, O, w, P, l, at, Q, h, au, R, i, av int32
	var S, j, aw, T, U, ao, ap int32
	_, _, _, _ = at, au, av, aw
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	y = Fn1061(m, 28)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 8589934593
	d = y
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	V = l2 & 1048575
	W = 1048576
	z = l2 & 2147483647
	if uint32(z) < uint32(W) {
		goto h
	}
	b = V | W
i:
	A = d + 20
	if l1 != 0 {
		goto j
	}
	if b&7 != 0 {
		goto k
	}
	af = b & 65528
	if af != 0 {
		goto l
	}
	H = 16
m:
	if af != 0 {
		goto n
	}
	r = int32(uint32(b) >> 16)
o:
	ag = r & 255
	if ag != 0 {
		goto p
	}
	I = H | 8
q:
	if ag != 0 {
		goto r
	}
	s = int32(uint32(r) >> 8)
s:
	ah = s & 15
	if ah != 0 {
		goto t
	}
	J = I | 4
u:
	if ah != 0 {
		goto v
	}
	t = int32(uint32(s) >> 4)
w:
	ai = t & 3
	if ai != 0 {
		goto x
	}
	K = J | 2
y:
	if ai != 0 {
		goto z
	}
	g = int32(uint32(t) >> 2)
A:
	if g&1 != 0 {
		goto B
	}
	if g != 0 {
		goto C
	}
	aj = 32
D:
	if g != 0 {
		goto E
	}
	ak = b
F:
	u = aj
	v = ak
a:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	w = u + 32
	P = al
G:
	if 1048576 <= uint32(z) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w - 1074
	l = *(*int32)(unsafe.Add(a, uint32(A+P<<2-4)))
	at = base.B2i32(uint32(l) < 65536)
	if uint32(l) < 65536 {
		goto I
	}
	Q = 0
J:
	if uint32(l) < 65536 {
		goto K
	}
	h = l
L:
	au = base.B2i32(uint32(h) < 16777216)
	if uint32(h) < 16777216 {
		goto M
	}
	R = Q
N:
	if uint32(h) < 16777216 {
		goto O
	}
	i = h
P:
	av = base.B2i32(uint32(i) < 268435456)
	if uint32(i) < 268435456 {
		goto Q
	}
	S = R
R:
	if uint32(i) < 268435456 {
		goto S
	}
	j = i
T:
	aw = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto U
	}
	T = S
V:
	if uint32(j) < 1073741824 {
		goto W
	}
	U = j
X:
	if uint32(U) < 1073741824 {
		goto Y
	}
	ao = T + 1
Z:
	if U < 0 {
		goto aa
	}
	ap = ao
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P<<5 - ap
	m.StepsLeft = c
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	if N != 0 {
		goto ac
	}
	O = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	w = an
	P = O
	goto G
c:
	*(*int32)(unsafe.Add(a, uint32(A))) = am
	an = 0
	N = b
	goto b
f:
	ar = m.G0
	e = ar - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8533250
	L = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, L, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	as = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = c - 1
	Fn973(m, as, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	d = x
	goto g
h:
	b = V
	goto i
j:
	if l1&7 != 0 {
		goto ae
	}
	Y = l1 & 65528
	if Y != 0 {
		goto af
	}
	C = 16
ag:
	if Y != 0 {
		goto ah
	}
	n = int32(uint32(l1) >> 16)
ai:
	Z = n & 255
	if Z != 0 {
		goto aj
	}
	D = C | 8
ak:
	if Z != 0 {
		goto al
	}
	o = int32(uint32(n) >> 8)
am:
	aa = o & 15
	if aa != 0 {
		goto an
	}
	E = D | 4
ao:
	if aa != 0 {
		goto ap
	}
	p = int32(uint32(o) >> 4)
aq:
	ab = p & 3
	if ab != 0 {
		goto ar
	}
	q = E | 2
as:
	if ab != 0 {
		goto at
	}
	f = int32(uint32(p) >> 2)
au:
	if f&1 == 0 {
		goto av
	}
	if q == 0 {
		am = f
		goto c
	}
	k = q
	F = f
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = int32(int64(b<<(uint(32-k)%32)) | int64(F))
	an = k
	N = int32(uint32(b) >> (uint(k) % 32))
	goto b
ae:
	if l1&1 != 0 {
		goto aw
	}
	X = 2
	if l1&X != 0 {
		goto ax
	}
	B = X
ay:
	k = B
	F = int32(uint32(l1) >> (uint(B) % 32))
	goto d
aw:
	am = l1
	goto c
ax:
	B = 1
	goto ay
af:
	C = 0
	goto ag
ah:
	n = l1
	goto ai
aj:
	D = C
	goto ak
al:
	o = n
	goto am
an:
	E = D
	goto ao
ap:
	p = o
	goto aq
ar:
	q = E
	goto as
at:
	f = p
	goto au
av:
	if f != 0 {
		goto az
	}
	ac = 32
aA:
	if f != 0 {
		goto aB
	}
	ad = l1
aC:
	k = ac
	F = ad
	goto d
az:
	ac = q + 1
	goto aA
aB:
	ad = int32(uint32(f) >> 1)
	goto aC
k:
	if b&1 != 0 {
		u = 0
		v = b
		goto a
	}
	ae = 2
	if b&ae != 0 {
		goto aD
	}
	G = ae
aE:
	u = G
	v = int32(uint32(b) >> (uint(G) % 32))
	goto a
aD:
	G = 1
	goto aE
l:
	H = 0
	goto m
n:
	r = b
	goto o
p:
	I = H
	goto q
r:
	s = r
	goto s
t:
	J = I
	goto u
v:
	t = s
	goto w
x:
	K = J
	goto y
z:
	g = t
	goto A
B:
	u = K
	v = g
	goto a
C:
	aj = K + 1
	goto D
E:
	ak = int32(uint32(g) >> 1)
	goto F
ac:
	O = 2
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = int32(uint32(z)>>20) + w - 1075
	*(*int32)(unsafe.Add(a, uint32(l4))) = 53 - w
	m.StepsLeft = c
	return d
I:
	Q = 16
	goto J
K:
	h = l << 16
	goto L
M:
	R = Q | 8
	goto N
O:
	i = h << 8
	goto P
Q:
	S = R | 4
	goto R
S:
	j = i << 4
	goto T
U:
	T = S | 2
	goto V
W:
	U = j << 2
	goto X
Y:
	ao = 32
	goto Z
aa:
	ap = T
	goto ab
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ap, d, aq, ar, j, as, I, at, c, k, au, av, z, l, J int32
	var A, K, L, n, f, aw, N, O, P, Q, R, o, p, ax, ay, az int32
	var S, T, U, B, V, W, C, q, r, s, aA, X, Y, Z, D, aa int32
	var ab, t, u, aB, aC, aD, ac, aE, E, F, G, ad, g, ae, af, aF int32
	var aG, aH, ag, aI, aJ, ah, H, e, ai, aj, h, v, ak, al, i, aK int32
	var w, aL, aM, x, aN int32
	var am, an, ao, aO, aP, aQ, aR, aS, aT, aU int64
	_, _ = az, aD
	y = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if aq != 0 {
		i = y
		goto a
	}
	m.StepsLeft = b - 1
	Fn5426(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.G0
	j = ar - 16
	m.G0 = j
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	I = Fn918(m, as, 1, j+8)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	an = 1000000000
	ao = base.I64_div_u_s(am, an)
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	aO = am - ao*an
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(aO)
h:
	m.G0 = j + 16
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	c = l0 + 204
	k = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if uint32(av+k) <= uint32(au) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 16 {
		goto i
	}
	J = 0
	m.StepsLeft = b - 1
	A = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if A == J {
		g = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == 0 {
		goto e
	}
	L = 16
	n = A
	f = L
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	N = 8
	aR = *(*int64)(unsafe.Add(a, uint32(f+N)))
	*(*int64)(unsafe.Add(a, uint32(n+N))) = aR
	O = 16
	P = f + O
	if uint32(P) < uint32(K<<4+L) {
		n = n + O
		f = P
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	o = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if p != 0 {
		goto l
	}
m:
	S = o + 16
	if uint32(S) < uint32(R+Q<<4) {
		o = S
		goto k
	}
e:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	g = T
b:
	if g != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	i = af
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
n:
	aM = m.G0
	x = aM - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	m.StepsLeft = b - 1
	aN = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aN
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aK = m.G0
	w = aK - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	m.StepsLeft = b - 1
	aL = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aL
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at+40))) = I
	goto h
d:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	ah = aI + aJ<<4
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aP*1000000000 + base.I64_extend_i32_u(l2)*1000000 + aQ
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH
	H = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = H + 1
	if H == ag {
		i = k
		goto a
	}
	e = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = e - ai
	h = int32(uint32(aj) >> (uint(ai) % 32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if uint32(v) <= uint32(h) {
		goto o
	}
	if uint32(v) <= uint32(e) {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = 4
	aT = *(*int64)(unsafe.Add(a, uint32(ak+h<<(uint(al)%32))+8))
	aU = *(*int64)(unsafe.Add(a, uint32(ak+e<<(uint(al)%32))+8))
	if uint64(aT) < uint64(aU) {
		i = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn5427(m, c, e, h)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(aj) {
		e = h
		goto p
	}
	i = k
	goto a
f:
	g = ad
	goto b
c:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	ad = 1
	goto f
q:
	B = 1
	V = 0
	W = l << 5
	C = l<<(uint(B)%32) | base.B2i32(15 < uint32(B<<(uint(V-base.I32_clz(W-B))%32)-W))
	m.StepsLeft = b - 1
	q = Fn1061(m, C<<4)
	a = m.M
	b = m.StepsLeft
	if q == V {
		ad = y
		goto f
	}
	r = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = z + r
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	X = r + q
	*(*int32)(unsafe.Add(a, uint32(X))) = aA
	Y = 8
	aS = *(*int64)(unsafe.Add(a, uint32(s+Y)))
	*(*int64)(unsafe.Add(a, uint32(X+Y))) = aS
	Z = 16
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = D + aa<<4
	if uint32(s+Z) < uint32(ab) {
		r = r + Z
		goto r
	}
	if aa == 0 {
		goto s
	}
	t = D
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if u != 0 {
		goto u
	}
v:
	ac = t + 16
	if uint32(ac) < uint32(ab) {
		t = ac
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aE
	F = q
	G = C
	goto c
w:
	m.StepsLeft = b - 1
	U = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		E = z
		F = U
		G = 1
		goto c
	}
	g = 0
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 0 {
		goto w
	}
	if uint32(l) < 67108864 {
		goto q
	}
	g = 0
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto m
s:
	E = D
	F = q
	G = C
	goto c
u:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a0, r, P, l, f, a1, a2, a3, a4, Q, R, a5, S, T, y int32
	var g, a6, a7, z, a8, a9, ba, U, V, bb, A, bc, bd, be, W, s int32
	var bf, X, B, Y, C, Z, D, aa, bg, ab, ac, ad, ae, e, bh, i int32
	var bi, bj, bk, bl, bm, bn, bo, af, bp, bq, br, bs, bt, E, bu, bv int32
	var t, n, h, bw, bx, by, bz, ag, ah, bA, ai, aj, F, u, ak, o int32
	var v, j, al, am, d, an, c, k, ao, G, ap, aq, ar, as, at, H int32
	var au, av, aw, I, J, ax, ay, az, aA, aB, aC, aD, w, K, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, x, aM, aN, aO, aP, L, aQ, aR, N, aS int32
	var aT, aU, O, aV, bB, aW, aX, bC, aY, aZ, bD, bE, p int32
	var bF int64
	_, _, _, _, _, _, _, _, _, _ = a1, a2, a3, bf, bp, bu, bw, bx, by, bE
	q = 2
	if 1073741824 < uint32(l1) {
		p = q
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto i
	}
	if 536870911 < uint32(l1) {
		goto j
	}
	t = l1 << 3
	m.StepsLeft = b - 1
	n = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto k
	}
	u = 0
	m.StepsLeft = b - 1
	ak = Fn3834(m, h, u, t, u)
	a = m.M
	b = m.StepsLeft
	if ak == u {
		o = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn1132(m, l0, t)
	a = m.M
	b = m.StepsLeft
	o = ak
b:
	v = o
e:
	if v == 0 {
		p = q
		goto a
	}
	j = v
c:
	if l1 == 0 {
		goto f
	}
	al = l1 & 7
	am = l1 << 2
	if uint32(l1) < 8 {
		goto l
	}
	d = j
	an = l1 & 2147483640
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = am + d
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(d+ao))) = c
	*(*int32)(unsafe.Add(a, uint32(k+ao))) = c
	G = 8
	*(*int32)(unsafe.Add(a, uint32(d+G))) = c
	*(*int32)(unsafe.Add(a, uint32(k+G))) = c
	ap = 12
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = c
	*(*int32)(unsafe.Add(a, uint32(k+ap))) = c
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(d+aq))) = c
	*(*int32)(unsafe.Add(a, uint32(k+aq))) = c
	ar = 20
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = c
	*(*int32)(unsafe.Add(a, uint32(k+ar))) = c
	as = 24
	*(*int32)(unsafe.Add(a, uint32(d+as))) = c
	*(*int32)(unsafe.Add(a, uint32(k+as))) = c
	at = 28
	*(*int32)(unsafe.Add(a, uint32(d+at))) = c
	*(*int32)(unsafe.Add(a, uint32(k+at))) = c
	H = d + 32
	au = an - G
	if au != 0 {
		d = H
		an = au
		goto m
	}
	if al == 0 {
		goto f
	}
	av = H
	aw = H + l1<<2
n:
	I = aw
	J = av
	ax = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	az = 4
	aA = ax - 1
	if aA != 0 {
		I = I + az
		J = J + az
		ax = aA
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto p
	}
	aB = base.I32_clz(l1 - 1)
q:
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aB) | bF&-256 + 256
	if r != 0 {
		goto r
	}
s:
	p = 1
a:
	m.StepsLeft = b
	return p
i:
	if 536870911 < uint32(l1) {
		p = q
		goto a
	}
	P = l1 << 3
	m.StepsLeft = b - 1
	l = Fn1061(m, P)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		p = q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = 48
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	a3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(P)))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(a4) < uint32(Q) {
		j = l
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+968))
	if a5 != 0 {
		j = l
		goto c
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	T = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if T == -1 {
		goto t
	}
	y = T
u:
	if uint32(S) < uint32(y) {
		j = l
		goto c
	}
	g = R + 832
	a6 = 5
	a7 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a7+172)))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+968))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(U)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(S) | base.I64_extend_i32_u(y)<<32
	if ba == V {
		goto v
	}
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(br)
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bs != 99 {
		goto d
	}
w:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(a6))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(E)+1260)), base.Ui32(int32(2))))
	bv = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+1276)), uint32(bv))
	m.StepsLeft = b - 1
	Fn7353(m, E)
	a = m.M
	b = m.StepsLeft
d:
	j = l
	goto c
t:
	y = Q
	goto u
v:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	if A != z {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+968))
	if bd&-2 == 2 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)+112))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+3668)) = uint8(W)
	s = *(*int32)(unsafe.Add(a, uint32(A)+112))
	bf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(s)+944))
	if X == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+940))
	Y = X << 2
	C = Y - 4
	Z = 28
	if C&Z != Z {
		goto x
	}
	ae = B
y:
	if uint32(C) < 28 {
		goto h
	}
	e = ae
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(i)
	bi = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(i)
	bj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(i)
	bk = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+2316)) = uint8(i)
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2316)) = uint8(i)
	bm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(i)
	bn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2316)) = uint8(i)
	bo = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(bo)+2316)) = uint8(i)
	af = e + 32
	if af != B+Y {
		e = af
		goto z
	}
h:
	bp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(int32(1))))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bq == 99 {
		goto w
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
x:
	D = B
	aa = 0 - (int32(uint32(C)>>2)+1)&7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(ab)
	ac = D + 4
	ad = aa + ab
	if ad != 0 {
		D = ac
		aa = ad
		goto A
	}
	ae = ac
	goto y
j:
	v = 0
	goto e
k:
	bw = 48
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	by = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(t)))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(bz) < uint32(ag) {
		o = n
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(ah)+968))
	if bA != 0 {
		o = n
		goto b
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aj == -1 {
		goto B
	}
	F = aj
C:
	if uint32(ai) < uint32(F) {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, ah+832, h, 5, ai, F)
	a = m.M
	b = m.StepsLeft
	v = n
	goto e
B:
	F = ag
	goto C
l:
	av = j
	aw = am + j
	goto n
p:
	aB = 32
	goto q
r:
	aC = 32 - a0
	aD = int32(1) << (uint(aC) % 32)
	w = r
	K = r + aD<<2
	aE = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 2 <= uint32(aF) {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aY = 4
	aZ = aE + 1
	if aD != aZ {
		w = w + aY
		K = K + aY
		aE = aZ
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bD)+48)), base.Ui32(int32(8)<<(uint(aC)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto s
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aH = 32 - aG
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = aF & -2
	aK = int32(uint32(aJ) >> (uint(aG) % 32))
	aL = 2
	x = aI + aK<<(uint(aL)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aM) < uint32(aL) {
		goto G
	}
	aO = -1
	aP = x
	L = 1
	aQ = aK
	aR = aM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR | N
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = (L + aQ) & int32(int64(aO<<(uint(aH)%32))^int64(aO))
	aU = aT << 2
	O = aS + aU
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(N) < uint32(aV) {
		aP = O
		L = L + N
		aQ = aT
		aR = aV
		goto H
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aW = O
	aX = aS + int32(1)<<(uint(32-bB)%32)<<2 + aU
I:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aJ
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC
	goto F
G:
	if aI != 0 {
		goto J
	}
	aN = 0
K:
	aW = x
	aX = x + aN<<2
	goto I
J:
	aN = int32(1) << (uint(aH) % 32)
	goto K
}
func Fn5621(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, o, R, S, T, k, p, q, U, V, r, s, t, u, g int32
	var v, w, W, x, y, X, Y, l, z, d int32
	var f, A, Z, aa, B, h, C, n, e, D, ab, ac, E float64
	var F, G, H, i, I, J, K, L, N, j, O, P int64
	Q = m.G0
	c = Q - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+708))
	if R != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if q == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+824))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+820))
	u = t + s<<3
	g = t
	h = float64(0)
	v = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+160)))
	if W == 0 {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(w)+168))
	if base.F64_gt(h, C) != 0 {
		goto h
	}
	n = C
i:
	y = g + 8
	if uint32(y) < uint32(u) {
		g = y
		h = n
		v = 1
		goto c
	}
	e = n
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X == 0 {
		goto d
	}
k:
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = e
	l = 0
	if base.B2i32(base.F64_gt(e, float64(0)) == l)|base.B2i32(base.F64_lt(e, float64(1)) == l) == l {
		goto l
	}
m:
	if base.F64_eq(e, float64(1)) != 0 {
		goto n
	}
	z = -1
	if base.F64_eq(e, float64(0)) != 0 {
		d = z
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	O = N ^ N<<23
	P = j ^ (int64(uint64(j)>>26) ^ int64(uint64(O)>>17)) ^ O
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = P
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	ac = Fn5608(m, base.F64_mul(base.F64_convert_i64_u((P+j)&9007199254740991), float64(1.1102230246251565e-16)))
	a = m.M
	b = m.StepsLeft
	E = base.F64_floor(base.F64_mul(ab, ac))
	if base.F64_lt(E, float64(4.294967295e+09)) == 0 {
		d = z
		goto a
	}
	d = base.I32_trunc_sat_f64_u(E)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	f = *(*float64)(unsafe.Add(a, uint32(o)+712))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if S == 0 {
		goto e
	}
o:
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = f
	k = 0
	if base.B2i32(base.F64_gt(f, float64(0)) == k)|base.B2i32(base.F64_lt(f, float64(1)) == k) == k {
		goto p
	}
q:
	if base.F64_eq(f, float64(1)) != 0 {
		goto r
	}
	p = -1
	if base.F64_eq(f, float64(0)) != 0 {
		d = p
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	I = H ^ H<<23
	J = i ^ (int64(uint64(i)>>26) ^ int64(uint64(I)>>17)) ^ I
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = J
	Z = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aa = Fn5608(m, base.F64_mul(base.F64_convert_i64_u((J+i)&9007199254740991), float64(1.1102230246251565e-16)))
	a = m.M
	b = m.StepsLeft
	B = base.F64_floor(base.F64_mul(Z, aa))
	if base.F64_lt(B, float64(4.294967295e+09)) == 0 {
		d = p
		goto a
	}
	d = base.I32_trunc_sat_f64_u(B)
	goto a
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn943(m, c)
	a = m.M
	b = m.StepsLeft
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn943(m, c)
	a = m.M
	b = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	if F|G == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = F
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(T)
	goto o
p:
	m.StepsLeft = b - 1
	A = Fn5608(m, base.F64_sub(float64(1), f))
	a = m.M
	b = m.StepsLeft
	if base.F64_eq(A, float64(0)) == 0 {
		*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_div(float64(1), A)
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = -1
	goto a
r:
	d = 0
	goto a
g:
	x = g + 8
	if uint32(x) < uint32(u) {
		g = x
		goto c
	}
	if v != 0 {
		e = h
		goto j
	}
	goto b
h:
	n = h
	goto i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn943(m, c)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn943(m, c)
	a = m.M
	b = m.StepsLeft
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	if K|L == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = K
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Y)
	goto k
l:
	m.StepsLeft = b - 1
	D = Fn5608(m, base.F64_sub(float64(1), e))
	a = m.M
	b = m.StepsLeft
	if base.F64_eq(D, float64(0)) == 0 {
		*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_div(float64(1), D)
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = -1
	goto a
n:
	d = 0
	goto a
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, e, X, aU, aV, Y, aW, f, c, r, aX, D, aY, aZ, a0, a1 int32
	var a2, a3, Z, aa, E, ab, s, ac, a4, t, a5, j, F, ad, ae, a6 int32
	var g, af, l, n, ag, ah, ai, a7, a8, aj, G, a9, ba, bb, ak, al int32
	var am, an, bc, ao, bd, be, bf, y, bg, bh, bi, ap, aq, H, bj, I int32
	var bk, bl, d, ar, bm, J, u, bn, as, bo, bp, bq, br, bs, bt, K int32
	var bu, bv, bw, at, bx, by, bz, bA, bB, bC, bD, au, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, av, bN, L, aw, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, v, b1, q, h, z, b2, N, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, O, P, cd, w, ce, cf, A, cg, ch int32
	var ci, cj, Q, R, S, ax, ck, ay, az, cl, cm, aA, aB, aC, aD, cn int32
	var B, co, k, T, aE, aF, cp, i, aG, o, p, aH, aI, aJ, cq, cr int32
	var aK, U, cs, ct, cu, aL, aM, aN, aO, cv, aP, cw, cx, cy, C, cz int32
	var cA, cB, aQ, aR, aS, cC, cD, x, V, W int32
	aT = m.G0
	e = aT - 32
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+812))
	if Y != 0 {
		goto u
	}
	f = m.G0
	c = f + -64
	m.G0 = c
	r = X + 72
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(aX+56)))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+812))
	if aY == 0 {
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
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+56)))
	aA = *(*int32)(unsafe.Add(a, uint32(cm)+812))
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
	cn = 25515496
	B = e + 4
	co = m.G0
	k = co - 16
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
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
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+656))
	if aZ != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a0 = Fn6632(m, l0, r, 82, 1)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+56)))
	Z = a3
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
	a4 = 25515144
	t = f + -32
	a5 = m.G0
	j = a5 - 16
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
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
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -44
	Q = 0
	R = a1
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
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	if H == 0 {
		A = s
		goto g
	}
	I = f + -48
	bk = 25515168
	bl = m.G0
	d = bl - 48
	m.G0 = d
	ar = 1
	bm = *(*int32)(unsafe.Add(a, _consts[52]))
	if bm == 0 {
		L = ar
		goto l
	}
	J = d + 44
	u = bk
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bn
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	m.StepsLeft = b - 1
	bo = Fn1091(m, l0, d+12, J)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto Y
	}
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
aa:
	L = 0
l:
	m.G0 = d + 48
	if L == 0 {
		A = s
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	if aw != 0 {
		goto ab
	}
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+56)))
	v = b0 + 812
	b1 = m.G0
	q = b1 - 16
	m.G0 = q
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		goto d
	}
	z = h & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b2 != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)+32))
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if b3 == 0 {
		goto d
	}
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(b4)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if b5 == 1 {
		goto ad
	}
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, ca, h, cc)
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
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = A
	R = cj
	S = ci
	goto f
b:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	if ah == ag {
		G = ag
		goto n
	}
	ai = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if a7 == ai {
		G = ai
		goto n
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if a8&128 != 0 {
		goto ah
	}
	aj = 1
ai:
	G = aj
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(f+-36)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, a4, a9, ba, l, bb)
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
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if 16 < uint32(ae) {
		af = 25
		goto k
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[51]))))
	g = a6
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
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc != 0 {
		y = an
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	if ao == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if bd == 0 {
		goto o
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if be&16 == 0 {
		y = an
		goto h
	}
o:
	if F == 0 {
		goto al
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	y = bf & 1
h:
	m.StepsLeft = b - 1
	bg = Fn1633(m, l0, (n+G)&255, y, j+12, F)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = bi
	aq = bh
	H = bg
	goto ak
al:
	y = 0
	goto h
am:
	L = ar
	goto l
p:
	av = u + 20
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if bN != 0 {
		u = av
		goto X
	}
	goto am
an:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(au) | -498216206336
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(u+14))))
	m.StepsLeft = b - 1
	bI = Fn6838(m, l0, I, J, d+24, bH&64511)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bI != 0 {
		goto p
	}
	goto aa
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+45)))
	if bv == 0 {
		goto ao
	}
ap:
	if bt&-33554432 != -1610612736 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+184))
	if K != bB {
		goto q
	}
r:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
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
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+1832))
	if K == bx {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(at)+1900))
	if K == by {
		goto r
	}
	goto ap
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[57])))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bR | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(aw) | -489626271744
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bS
	m.StepsLeft = b - 1
	bT = Fn6838(m, l0, I, f+-4, f+-24, 2)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bT == 0 {
		A = s
		goto g
	}
	goto ac
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+68))
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+172)))
	if b7 != b9 {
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
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if ce != 1 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+156))
	if v == cf {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1413(m, w+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	cd = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cd != 0 {
		goto c
	}
	goto ag
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = 0
	goto c
x:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	x = 0
	V = ck
	W = l0 + 12
	goto e
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	x = aS
	V = cD
	W = cC
	goto e
a:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[58]))
	if aI == aH {
		U = aH
		goto s
	}
	aJ = 0
	cq = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	if cq == aJ {
		U = aJ
		goto s
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if cr&128 != 0 {
		goto as
	}
	aK = 1
at:
	U = aK
s:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	cu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, cn, cs, ct, o, cu)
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
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if 16 < uint32(aF) {
		aG = 25
		goto j
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[51]))))
	i = cp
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
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if cv != 0 {
		C = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, _consts[58]))
	if aP == 0 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if cw == 0 {
		goto t
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if cx&16 == 0 {
		C = aO
		goto i
	}
t:
	if T == 0 {
		goto aw
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = cy & 1
i:
	m.StepsLeft = b - 1
	cz = Fn1633(m, l0, (p+U)&255, C, k+12, T)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = cB
	aR = cA
	aS = cz
	goto av
aw:
	C = 0
	goto i
I:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(x) | -498216206336
	goto J
}
func Fn6012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, d, V, l, a7, a8, W, h, am, a9, an, ba, bb, bc, bd, be int32
	var bf, e, X, bg, ao, bh, ap, aq, bi, bj, ar, as, bk, bl, i, f int32
	var bm, bn, Y, j, bo, k, Z, bp, bq, w, br, bs, at, bt, bu, c int32
	var x, y, au, bv, n, av, z, bw, aa, ab, aw, o, ax, A, bx, by int32
	var B, bz, bA, bB, ay, bC, ac, C, bD, bE, p, az, bF, aA, bG, bH int32
	var bI, D, E, F, aB, bJ, q, aC, G, bK, ad, ae, aD, r, aE, H int32
	var bL, bM, I, bN, bO, bP, aF, bQ, af, J, bR, bS, s, aG, bT, aH int32
	var aI, aJ, aK, bU, bV, bW, K, L, aL, bX, t, aM, N, bY, ag, ah int32
	var aN, u, aO, O, bZ, b0, P, b1, b2, b3, aP, b4, ai, Q, b5, b6 int32
	var v, aQ, b7, aR, b8, aS, b9, aT, ca, g, cb, cc, aj, R, aU, aV int32
	var cd, aW, ce, cf, aX, aY, ak, S, aZ, a0, cg, a1, ch, T, ci, cj int32
	var ck, U, al, cl, a2, cm, cn, co int32
	var a3, a4, a5, cp int64
	a6 = m.G0
	d = a6 - 32
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if W == 25454080 {
		goto o
	}
	if W == 25454032 {
		goto p
	}
	if W == 25454056 {
		goto q
	}
	h = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if a9&48 != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ba != 25437567 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+672))
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bc == be {
		goto u
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if bf != 0 {
		i = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		i = e
		goto a
	}
	X = e & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if bg != 0 {
		i = e
		goto a
	}
	ao = X - -64
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(e)>>6)&16380-256)))))
	ap = int32(uint32(e) >> 3)
	if int32(uint32(bh)>>(uint(ap)%32))&1 != 0 {
		i = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(X)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)+8))))
	if bi != 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bj == 1 {
		i = e
		goto a
	}
	ar = 1
	as = ap&131071 + ar
	bk = 0
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(as)>>3)&32764-256)))))
	if int32(uint32(bl)>>(uint(as)%32))&ar == bk {
		i = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	i = e
a:
	f = i
b:
	if f != 0 {
		goto w
	}
x:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Y = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(Y == 25454080)|base.B2i32(Y == 25454032) != 0 {
		j = f
		goto c
	}
	if Y != 25454056 {
		goto y
	}
	j = f
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V + 12
	bo = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	w = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = br + 1
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = w
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = bs
	at = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if at&128 != 0 {
		goto z
	}
	a3 = -281341832724480
A:
	if at&16 != 0 {
		goto B
	}
	a4 = a3
C:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bt == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bu == 0 {
		goto j
	}
	c = l0 + 4
	x = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 8 - x
	au = d + 28
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = Z
	if Z != 0 {
		goto F
	}
	a2 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = a2
	if al != 0 {
		goto H
	}
I:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	m.G0 = d + 32
	m.StepsLeft = b
	return U
J:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, ck)
	a = m.M
	b = m.StepsLeft
	U = 0
	goto d
K:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, cj)
	a = m.M
	b = m.StepsLeft
	U = 0
	goto d
L:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, ci)
	a = m.M
	b = m.StepsLeft
	U = 0
	goto d
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j = l
	goto c
p:
	j = l
	goto c
q:
	j = l
	goto c
s:
	f = h
	goto b
t:
	f = h
	goto b
u:
	f = h
	goto b
v:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto b
w:
	if f != h {
		h = f
		goto r
	}
	goto x
z:
	a3 = -281316062920704
	goto A
B:
	a4 = -281324652855296
	goto C
M:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int64)(unsafe.Add(a, uint32(bG+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5 & 4294967295
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bH == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bI == 0 {
		goto j
	}
	D = base.I32_wrap_i64(a5)
	E = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 8 - E
	aB = d + 28
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bJ != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if p == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if az != 0 {
		goto P
	}
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aA = bF + x
	if uint32(aA) < 8 {
		x = aA
		goto D
	}
	goto M
R:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto e
S:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if n == 0 {
		goto T
	}
	av = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	aa = bw + z*12
	ab = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	aw = aa - 8
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(ab) < uint32(o) {
		goto S
	}
	if o == ab {
		goto k
	}
	ax = ab - o
	if uint32(ax) < uint32(y) {
		goto U
	}
	A = y
V:
	*(*int32)(unsafe.Add(a, uint32(aw))) = A + o
	bx = *(*int32)(unsafe.Add(a, uint32(aa-12)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = by + A
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	p = bx + o
	goto e
k:
	m.StepsLeft = b - 1
	B = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz == z {
		goto X
	}
	ay = z
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = bC + ay*12
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	if uint32(n) < uint32(y) {
		goto Z
	}
	C = y
aa:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE + C
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	p = B
	goto e
U:
	A = ax
	goto V
W:
	p = 0
	goto e
X:
	m.StepsLeft = b - 1
	bA = Fn2399(m, av)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = bB
	goto Y
Z:
	C = n
	goto aa
P:
	base.MemoryCopy(m, p, d+16+x, az)
	goto Q
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = 16
	aK = aI + aJ
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aI+40))))
	if bU&aJ != 0 {
		goto ac
	}
	aS = aK
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 0
	ca = m.G0
	g = ca - 16
	m.G0 = g
	if D == aT {
		goto ae
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cb != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if s == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aG != 0 {
		goto ag
	}
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = bT + E
	if uint32(aH) < 8 {
		E = aH
		goto N
	}
	goto ab
ai:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto f
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
O:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == 0 {
		goto ak
	}
	aC = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	ad = bK + G*12
	ae = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	aD = ad - 8
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(ae) < uint32(r) {
		goto aj
	}
	if r == ae {
		goto l
	}
	aE = ae - r
	if uint32(aE) < uint32(F) {
		goto al
	}
	H = F
am:
	*(*int32)(unsafe.Add(a, uint32(aD))) = H + r
	bL = *(*int32)(unsafe.Add(a, uint32(ad-12)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM + H
	*(*int32)(unsafe.Add(a, uint32(aB))) = H
	s = bL + r
	goto f
l:
	m.StepsLeft = b - 1
	I = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bN == G {
		goto ao
	}
	aF = G
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = bQ + aF*12
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = q
	if uint32(q) < uint32(F) {
		goto aq
	}
	J = F
ar:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR + 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bS + J
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	s = I
	goto f
al:
	H = aE
	goto am
an:
	s = 0
	goto f
ao:
	m.StepsLeft = b - 1
	bO = Fn2399(m, aC)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto ai
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = bP
	goto ap
aq:
	J = q
	goto ar
ag:
	base.MemoryCopy(m, s, d+16+E, aG)
	goto ah
ac:
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(aK)+32)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cp
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bV == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bW == 0 {
		goto j
	}
	K = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 8 - K
	aL = d + 28
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bX != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = b8 + 16
	goto ad
g:
	if v == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aQ != 0 {
		goto av
	}
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = b7 + K
	if uint32(aR) < 8 {
		K = aR
		goto as
	}
	goto au
ax:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto g
ay:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
at:
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t == 0 {
		goto az
	}
	aM = l0 + 8
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aM)))
	ag = bY + N*12
	ah = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	aN = ag - 8
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ah) < uint32(u) {
		goto ay
	}
	if u == ah {
		goto m
	}
	aO = ah - u
	if uint32(aO) < uint32(L) {
		goto aA
	}
	O = L
aB:
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + u
	bZ = *(*int32)(unsafe.Add(a, uint32(ag-12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b0 + O
	*(*int32)(unsafe.Add(a, uint32(aL))) = O
	v = bZ + u
	goto g
m:
	m.StepsLeft = b - 1
	P = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto aC
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b1 == N {
		goto aD
	}
	aP = N
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = b4 + aP*12
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = t
	if uint32(t) < uint32(L) {
		goto aF
	}
	Q = L
aG:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b6 + Q
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
	v = P
	goto g
aA:
	O = aO
	goto aB
aC:
	v = 0
	goto g
aD:
	m.StepsLeft = b - 1
	b2 = Fn2399(m, aM)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto ax
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = b3
	goto aE
aF:
	Q = t
	goto aG
av:
	base.MemoryCopy(m, v, d+16+K, aQ)
	goto aw
aH:
	U = T
	goto d
h:
	m.G0 = g + 16
	goto aH
ae:
	T = 1
	goto h
n:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, ch)
	a = m.M
	b = m.StepsLeft
	T = 0
	goto h
aI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cc == 0 {
		goto aK
	}
	aj = l0 + 4
	R = aT
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aU = Fn2400(m, aj, D-R, g)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV != 0 {
		goto aM
	}
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = cd + R
	if uint32(aW) < uint32(D) {
		R = aW
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ce == 0 {
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cf == 0 {
		goto aI
	}
	aX = 1
	aY = 0
	ak = (aY - D) & 7
	if ak == aY {
		T = aX
		goto h
	}
	S = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aZ = Fn2400(m, aj, ak-S, g+12)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto aP
	}
	goto n
aM:
	base.MemoryCopy(m, aU, b9+R, aV)
	goto aN
aP:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a0 != 0 {
		goto aQ
	}
aR:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = cg + S
	if uint32(a1) < uint32(ak) {
		S = a1
		goto aO
	}
	T = aX
	goto h
aQ:
	base.MemoryCopy(m, aZ, g+S, a0)
	goto aR
F:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a2 = cl
	goto G
H:
	cm = *(*int32)(unsafe.Add(a, uint32(al)+792))
	*(*int32)(unsafe.Add(a, uint32(al)+792)) = cm - 1
	goto I
}
func Fn6387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, w, d, x, y, z, e, f, A, B, C, D, g, E, F int32
	var h, i, G, H, j, k, I, J, l, n, K, L, o, p, N, O int32
	var q, r, P, Q, s, t, R, S, u, v, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4286578688 < uint32(b) {
		w = b
		goto d
	}
	if b < 0 {
		goto B
	}
	w = b | -2147483648
d:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 4286578688 < uint32(c) {
		x = c
		goto e
	}
	if c < 0 {
		x = c ^ -1
		goto e
	}
	x = c | -2147483648
e:
	if uint32(x) <= uint32(w) {
		goto C
	}
	if 4286578688 < uint32(d) {
		C = d
		goto f
	}
	if d < 0 {
		C = d ^ -1
		goto f
	}
	C = d | -2147483648
f:
	if 4286578688 < uint32(b) {
		D = b
		goto g
	}
	if b < 0 {
		D = b ^ -1
		goto g
	}
	D = b | -2147483648
g:
	if uint32(C) < uint32(D) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 4286578688 < uint32(g) {
		E = g
		goto h
	}
	if g < 0 {
		goto E
	}
	E = g | -2147483648
h:
	if 4286578688 < uint32(c) {
		F = c
		goto i
	}
	if c < 0 {
		F = c ^ -1
		goto i
	}
	F = c | -2147483648
i:
	if uint32(F) <= uint32(E) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
a:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 4286578688 < uint32(i) {
		G = i
		goto j
	}
	if i < 0 {
		goto G
	}
	G = i | -2147483648
j:
	if 4286578688 < uint32(h) {
		H = h
		goto k
	}
	if h < 0 {
		H = h ^ -1
		goto k
	}
	H = h | -2147483648
k:
	if uint32(H) <= uint32(G) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 4286578688 < uint32(k) {
		I = k
		goto l
	}
	if k < 0 {
		goto H
	}
	I = k | -2147483648
l:
	if 4286578688 < uint32(j) {
		J = j
		goto m
	}
	if j < 0 {
		J = j ^ -1
		goto m
	}
	J = j | -2147483648
m:
	if uint32(J) <= uint32(I) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4286578688 < uint32(n) {
		K = n
		goto n
	}
	if n < 0 {
		goto I
	}
	K = n | -2147483648
n:
	if 4286578688 < uint32(l) {
		L = l
		goto o
	}
	if l < 0 {
		L = l ^ -1
		goto o
	}
	L = l | -2147483648
o:
	if uint32(L) <= uint32(K) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 4286578688 < uint32(p) {
		N = p
		goto p
	}
	if p < 0 {
		goto J
	}
	N = p | -2147483648
p:
	if 4286578688 < uint32(o) {
		O = o
		goto q
	}
	if o < 0 {
		O = o ^ -1
		goto q
	}
	O = o | -2147483648
q:
	if uint32(O) <= uint32(N) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 4286578688 < uint32(r) {
		P = r
		goto r
	}
	if r < 0 {
		goto K
	}
	P = r | -2147483648
r:
	if 4286578688 < uint32(q) {
		Q = q
		goto s
	}
	if q < 0 {
		Q = q ^ -1
		goto s
	}
	Q = q | -2147483648
s:
	if uint32(Q) <= uint32(P) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 4286578688 < uint32(t) {
		R = t
		goto t
	}
	if t < 0 {
		goto L
	}
	R = t | -2147483648
t:
	if 4286578688 < uint32(s) {
		S = s
		goto u
	}
	if s < 0 {
		S = s ^ -1
		goto u
	}
	S = s | -2147483648
u:
	if uint32(S) <= uint32(R) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4286578688 < uint32(v) {
		T = v
		goto v
	}
	if v < 0 {
		goto M
	}
	T = v | -2147483648
v:
	if 4286578688 < uint32(u) {
		U = u
		goto w
	}
	if u < 0 {
		U = u ^ -1
		goto w
	}
	U = u | -2147483648
w:
	if uint32(U) <= uint32(T) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
b:
	return
B:
	w = b ^ -1
	goto d
C:
	if 4286578688 < uint32(d) {
		y = d
		goto x
	}
	if d < 0 {
		y = d ^ -1
		goto x
	}
	y = d | -2147483648
x:
	if 4286578688 < uint32(b) {
		z = b
		goto y
	}
	if b < 0 {
		z = b ^ -1
		goto y
	}
	z = b | -2147483648
y:
	if uint32(z) <= uint32(y) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4286578688 < uint32(f) {
		A = f
		goto z
	}
	if f < 0 {
		goto N
	}
	A = f | -2147483648
z:
	if 4286578688 < uint32(e) {
		B = e
		goto A
	}
	if e < 0 {
		B = e ^ -1
		goto A
	}
	B = e | -2147483648
A:
	if uint32(B) <= uint32(A) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
N:
	A = f ^ -1
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto F
E:
	E = g ^ -1
	goto h
G:
	G = i ^ -1
	goto j
H:
	I = k ^ -1
	goto l
I:
	K = n ^ -1
	goto n
J:
	N = p ^ -1
	goto p
K:
	P = r ^ -1
	goto r
L:
	R = t ^ -1
	goto t
M:
	T = v ^ -1
	goto v
}
func Fn6426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, B, t, k, f, g, l, n, e, c, av, C, d, D, E, j int32
	var F, G, H, o, I, aw, ax, ay, J, K, u, L, N, v, O, P int32
	var Q, w, x, az, R, S, T, U, y, V, W, X, Y, aA, h, Z int32
	var aa, aB, p, aC, aD, z, ab, ac, aE, ad, ae, af, q, i, r, ag int32
	var ah, ai, aj, aF, ak, al, aG, aH, am, an, ao, ap, aq, ar, as, at int32
	var au, A int32
	s = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == t {
		goto g
	}
	k = B - t
	f = 0
	g = s
	l = s
	n = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = f + t
	c = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= c {
		goto i
	}
	C = 255
	if uint32((base.I32_clz((c^-1)&C)-29)&C) <= 252 {
		goto a
	}
	d = base.I32_clz(c<<24 ^ -1)
	D = f + d
	if uint32(k) < uint32(D) {
		goto j
	}
	G = -32
	H = e + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(c == G)&base.B2i32(o&G != -96)|base.B2i32(c == -19)&base.B2i32(-97 < o)|(base.B2i32(c == -16)&base.B2i32(o < -112)|base.B2i32(c == -12)&base.B2i32(-113 < o)) != 0 {
		goto a
	}
	I = c & 255
	if uint32(c) <= 4294967231 {
		goto b
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if -64 <= aw {
		goto a
	}
	if d == 2 {
		goto b
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if -65 < ax {
		goto a
	}
	if d == 3 {
		goto b
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	if -65 < ay {
		goto a
	}
	if d == 1 {
		ag = I
		ah = l
		ai = n
		goto k
	}
b:
	J = -1
	K = int32(int64(J<<(uint(7-d)%32))^int64(J)) & I
	u = d - 1
	L = u & 3
	if L != 0 {
		goto l
	}
	U = e
	y = K
	V = u
	W = l
	X = n
m:
	Y = 2
	aA = *(*int32)(unsafe.Add(a, uint32(d<<(uint(Y)%32))+uint32(_consts[61])))
	if 3 <= uint32(d-Y) {
		goto n
	}
	q = y
	i = W
	r = X
o:
	if base.B2i32(r&67108832 == 864)|base.B2i32(uint32(q) < uint32(aA)) != 0 {
		goto d
	}
	if 65536 <= uint32(i) {
		goto p
	}
	ag = q
	ah = i
	ai = r
k:
	aj = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1+g<<(uint(aj)%32)))))
	if aF == ag&65535 {
		am = aj
		an = ah
		ao = ai
		goto e
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 1
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return A
c:
	goto s
f:
	at = 1
	au = ap + at
	if uint32(au) < uint32(k) {
		f = au
		g = as
		l = aq
		n = ar
		goto h
	}
	A = at
	goto c
i:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1+g<<1))))
	if av == c&65535 {
		ap = f
		aq = l
		ar = n
		as = g + 1
		goto f
	}
	m.StepsLeft = b
	return 0
j:
	if uint32(k) < uint32(f+2) {
		goto r
	}
	E = -32
	j = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	F = -112
	if base.B2i32(c == E)&base.B2i32(j&E != -96)|base.B2i32(c == -19)&base.B2i32(-97 < j)|(base.B2i32(c == -16)&base.B2i32(j < F)|base.B2i32(c == -12)&base.B2i32(F <= j))|(base.B2i32(d == 3)|base.B2i32(-64 <= j)) != 0 {
		goto a
	}
	if uint32(k) < uint32(f+3) {
		goto q
	}
	goto a
e:
	ap = D - 1
	aq = an
	ar = ao
	as = am + g
	goto f
p:
	if 1114111 < uint32(i) {
		goto d
	}
	ak = 0
	al = g << 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1+al))))
	if aG != (int32(uint32(i)>>10)-10304)&65535 {
		A = ak
		goto c
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(al+(l1+2)))))
	if aH != (q|56320)&57343 {
		A = ak
		goto c
	}
	am = 2
	an = i
	ao = r
	goto e
l:
	N = e
	v = K
	O = u
	P = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = v << 6
	w = 1
	x = N + w
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	R = Q | az&63
	S = O - w
	T = P - w
	if T != 0 {
		N = x
		v = R
		O = S
		P = T
		goto t
	}
	U = x
	y = R
	V = S
	W = Q
	X = v
	goto m
n:
	h = U + 4
	Z = y
	aa = V
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	p = 63
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	z = 6
	ab = aB&p | (aC&p|(Z<<12|aD&p<<(uint(z)%32)))<<(uint(z)%32)
	ac = ab << (uint(z) % 32)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ad = ac | aE&p
	ae = 4
	af = aa - ae
	if af != 0 {
		h = h + ae
		Z = ad
		aa = af
		goto u
	}
	q = ad
	i = ac
	r = ab
	goto o
}
func Fn6493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, t, d, F, ad, ae, af, G, ag, e, ah, i, l, n, o int32
	var H, I, ai, aj, J, K, ak, al, p, q, am, L, an, ao, ap, N int32
	var O, P, Q, u, v, g, w, aq, ar, R, as, S, at, au, T, av int32
	var x, k, r, aw, y, ax, ay, az, aA, aB, aC, aD, aE, aF, c, U int32
	var j, aG, aH, V, z, A, W, aI, aJ, aK, aL, aM, aN, X, aO, aP int32
	var f, Y, aQ, aR, aS, aT, aU, B, Z, aV, aW, aX, C, aY, aZ, aa int32
	var a0, a1, a2, a3, a4, h, D, a5 int32
	var a6, a7, ab, E int64
	_, _ = aP, aY
	s = 0
	ac = m.G0
	t = 32
	d = ac - t
	m.G0 = d
	F = 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + F
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(ae+t)))
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(a6)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 20
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 16
	a7 = *(*int64)(unsafe.Add(a, uint32(af+G)))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(a7)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	m.StepsLeft = b - 1
	e = Fn6491(m, l0, d+28, d+G, s, s)
	a = m.M
	b = m.StepsLeft
	if e == s {
		goto d
	}
	ah = m.G1
	i = 5
	l = t
	n = 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = 48
	if H&I == I {
		goto i
	}
	J = 1023
	K = int32(uint32(H)>>11) & J
	if K != J {
		v = K
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(al+5))))
	q = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if q == 0 {
		u = p
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = am&15 - 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if an&8 != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q+L<<2)+44))
	N = ap
k:
	O = int32(uint32(N) >> 8)
	if O == 16777215 {
		u = p
		goto f
	}
	P = O + 1
	if uint32(p) < uint32(P) {
		goto l
	}
	Q = p
m:
	u = Q
f:
	v = u
e:
	g = i - 1
	if uint32(v) <= uint32(g) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	R = int32(uint32(ar)>>6) & 31
	if uint32(g) < uint32(R) {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	S = as - R<<3 + l
o:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	T = int32(uint32(au)>>6) & 31
	if uint32(g) < uint32(T) {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = av - T<<3 + l
q:
	ab = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(ab) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(ab)
	r = k & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if aw != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if ax == 0 {
		goto b
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ay)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if az == 1 {
		goto r
	}
s:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, aD, k, aF)
	a = m.M
	b = m.StepsLeft
b:
	E = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(x))) = E
	if uint64(E) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if c == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if U != e {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(g) < uint32(j) {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+196))
	V = aH + j
	if uint32(V) < uint32(g) {
		goto c
	}
	z = V
u:
	if uint32(g) < uint32(j) {
		goto v
	}
	A = j
w:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = A
	if uint32(i) < uint32(z) {
		goto x
	}
	W = i
y:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = W - A
a:
	aa = 1
	i = i + aa
	l = l + 8
	n = n + aa
	goto h
z:
	a4 = m.G0
	h = a4 - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8579281
	D = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, D, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	a5 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn973(m, a5, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	m.G0 = d + 32
	m.StepsLeft = b
	return e
i:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-12)))
	v = aj
	goto e
j:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(q+L<<1)+36)))
	N = ao
	goto k
l:
	Q = P
	goto m
n:
	S = w + n<<3 + 16
	goto o
p:
	x = e + 16 + n<<3
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if aB != aC {
		goto b
	}
	goto s
c:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aI != 1 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aJ != 0 {
		goto a
	}
	if U != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aL) < uint32(aM) {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aN == 0 {
		goto C
	}
D:
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+968))
	if aR == 3 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if aS != 99 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = aU - 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(Z) <= uint32(B) {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+B<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(f))) = aW - -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	aY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C)+1260)), base.Ui32(int32(1))))
	aZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+1276)), uint32(aZ))
	m.StepsLeft = b - 1
	Fn7353(m, C)
	a = m.M
	b = m.StepsLeft
g:
	goto a
t:
	if uint32(i) < uint32(j) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+196))
	z = aG + j
	goto u
v:
	A = g
	goto w
x:
	W = z
	goto y
A:
	m.StepsLeft = b - 1
	aK = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto z
	}
	goto B
C:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(X)
	aO = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aO)+2284)), base.Ui32(X)))
	goto D
E:
	m.StepsLeft = b - 1
	Fn10874(m, B, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, Y, Z, aa, ab, A, B, g, ac, ad, h, ae, af, C int32
	var D, n, ag, ah, E, ai, o, aj, ak, al, F, p, G, am, an, e int32
	var d, ao, q, ap, H, r, I, aq, s, ar, as, at, au, av, aw, i int32
	var ax, J, t, ay, az, K, aA, L, u, N, aB, O, P, Q, aC, aD int32
	var v, R, w, aE, aF, aG, x, aH, aI, j, aJ, aK, S, aL, aM, f int32
	var y, aN, aO, T, z, U, aP, V, aQ, W, b int32
	var X, aR int64
	c = 0
	k = l0 & 3
	switch k - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		b = c
		goto a
	default:
	}
	l = l0 & -4
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+40)))
	if Z&4 == 0 {
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-16)))
	e = ab
	d = l
d:
	X = *(*int64)(unsafe.Add(a, uint32(e+40)))
	if base.B2i32(X&-4294967296 == -523986010112)|base.B2i32(X&4294967295 == 0) != 0 {
		b = c
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if aR&6656 != 512 {
		b = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+32)))
	q = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if q == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap == 0 {
		goto b
	}
	H = q + 8
	if H != 0 {
		goto h
	}
	r = 4
i:
	if r != 0 {
		goto j
	}
	I = 4
k:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	s = aq & -8
	if s == 0 {
		b = c
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if uint32((ar-7)&255) < 254 {
		b = c
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if as == 0 {
		b = c
		goto a
	}
	switch k {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i = aw
e:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if ax&96 != 0 {
		goto n
	}
o:
	switch k {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = aM
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if y == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	T = y + 8
	if T != 0 {
		goto r
	}
	z = 4
s:
	if z != 0 {
		goto t
	}
	U = 4
u:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aP & -8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if uint32((aQ-5)&255) < 2 {
		goto v
	}
	W = 0
w:
	b = base.B2i32(aO == W)
a:
	return b
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = n + 8
	if F != 0 {
		goto y
	}
	p = 4
z:
	if p != 0 {
		goto A
	}
	G = 4
B:
	am = *(*int32)(unsafe.Add(a, uint32(E<<2+G)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am&-8)+4)))
	if an == 14 {
		b = c
		goto a
	}
	e = g
	d = A
	goto d
g:
	o = l0 & -4
	aj = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+40)))
	if ak&4 == 0 {
		b = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+32))
	e = al
	d = o
	goto d
f:
	A = l0 & -4
	B = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if B&2 != 0 {
		b = c
		goto a
	}
	g = B & -4
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if ac&1 != 0 {
		goto C
	}
	h = g
D:
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if ae&1 != 0 {
		goto E
	}
	C = h
F:
	D = *(*int32)(unsafe.Add(a, uint32(C+32)))
	n = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if n != 0 {
		goto G
	}
H:
	goto b
C:
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	h = ad & -8
	goto D
E:
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	C = af & -8
	goto F
G:
	ag = *(*int32)(unsafe.Add(a, uint32(D)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(E) < uint32(ai) {
		goto x
	}
	goto H
y:
	p = F
	goto z
A:
	G = p
	goto B
h:
	r = H
	goto i
j:
	I = r
	goto k
m:
	av = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = av & -4
	goto e
l:
	at = *(*int32)(unsafe.Add(a, uint32(d)+44))
	au = *(*int32)(unsafe.Add(a, uint32(at-16)))
	i = au
	goto e
n:
	J = *(*int32)(unsafe.Add(a, uint32(i+32)))
	t = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)+52))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	K = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aA) <= uint32(K) {
		goto b
	}
	L = t + 8
	if L != 0 {
		goto I
	}
	u = 4
J:
	if u != 0 {
		goto K
	}
	N = 4
L:
	aB = *(*int32)(unsafe.Add(a, uint32(K<<2+N)))
	O = aB & -8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if int32(1)<<(uint(P)%32)&12800 != 0 {
		goto M
	}
	Q = 0
N:
	if Q != 0 {
		b = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aC != 0 {
		b = c
		goto a
	}
	goto o
I:
	u = L
	goto J
K:
	N = u
	goto L
M:
	Q = base.B2i32(uint32(P) <= 13)
	goto N
q:
	v = *(*int32)(unsafe.Add(a, uint32(d)+60))
	R = v & 3
	if 2 <= uint32(R) {
		goto O
	}
	x = v & -4
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if aH&1 != 0 {
		goto P
	}
	j = x
Q:
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if aJ&1 != 0 {
		goto R
	}
	S = j
S:
	aL = *(*int32)(unsafe.Add(a, uint32(S+32)))
	f = aL
	goto c
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aD
	goto c
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if R == 3 {
		goto T
	}
	w = v & -4
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if aF&1 == aE {
		f = w
		goto c
	}
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	f = aG & -8
	goto c
P:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	j = aI & -8
	goto Q
R:
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	S = aK & -8
	goto S
r:
	z = T
	goto s
t:
	U = z
	goto u
v:
	W = V
	goto w
}
func Fn6888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, g, a8, am, i, an, ao, ap, aq, H, I, J, K, ar, a9, as int32
	var at, L, au, av, aw, N, O, ax, ba, P, ay, az, j, d, aA, bb int32
	var aB, h, f, e, Q, R, S, aC, T, bc, U, V, k, bd, c, W int32
	var l, be, aD, q, n, X, aE, Y, Z, aa, r, s, aF, aG, ab, aH int32
	var aI, t, u, aJ, aK, v, bf, bg, aL, aM, aN, bh, aO, bi, aP, w int32
	var o, ac, aQ, ad, ae, af, x, y, aR, aS, ag, aT, aU, z, A, aV int32
	var aW, B, bj, bk, aX, aY, aZ, bl, a0, a1, a2, p, ah, ai, C, bm int32
	var aj, a3, a4, bn, ak, bo, a5, bp, al, a6, bq, D, br, bs, E, bt int32
	var bu, F, bv, bw, G, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	_ = bc
	a7 = m.G0
	g = a7 - 16
	m.G0 = g
	a8 = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	am = *(*int32)(unsafe.Add(a, uint32(a8)+1316))
	i = *(*int32)(unsafe.Add(a, uint32(am)+24))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	ao = 32 - an
	if i != 0 {
		goto f
	}
	ap = 0
g:
	aq = 2
	H = i + ap<<(uint(aq)%32)
	I = l0 * -480352335
	J = int32(uint32(I) >> (uint(an) % 32))
	K = H + J<<3
	ar = *(*int32)(unsafe.Add(a, uint32(i+J<<(uint(aq)%32))))
	if ar == 0 {
		j = K
		goto a
	}
	if I == ar&-2 {
		goto h
	}
i:
	as = -1
	at = int32(int64(as<<(uint(ao)%32)) ^ int64(as))
	L = at & (J + 1)
	au = H + L<<3
	av = *(*int32)(unsafe.Add(a, uint32(i+L<<2)))
	if av == 0 {
		j = au
		goto a
	}
	aw = L
	N = au
	O = 2
	ax = av
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == ax&-2 {
		goto k
	}
l:
	P = (aw + O) & at
	ay = H + P<<3
	az = *(*int32)(unsafe.Add(a, uint32(i+P<<2)))
	if az != 0 {
		aw = P
		N = ay
		O = O + 1
		ax = az
		goto j
	}
	j = ay
a:
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aA != 0 {
		goto m
	}
	aB = 0
n:
	h = l1 - aB
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		goto o
	}
	k = f
p:
	if k != f+e<<4 {
		goto q
	}
r:
	c = d + 12
	W = k - f
	l = W >> 4
	if e == l {
		goto s
	}
	if e == 0 {
		goto t
	}
	aO = f + e<<4 - 16
	bC = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bD
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bi == e {
		goto u
	}
	aX = f
	aY = e
v:
	aZ = aY<<4 + aX
	bI = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = bJ
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = 1
	a1 = bl + a0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a1
	a2 = e - a0
	if uint32(l) < uint32(a2) {
		goto w
	}
	ak = a1
x:
	if uint32(ak) <= uint32(l) {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = bo + W
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = h
z:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bp + W
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return al
f:
	ap = int32(1) << (uint(ao) % 32)
	goto g
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == l0 {
		j = K
		goto a
	}
	goto i
k:
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if ba == l0 {
		j = N
		goto a
	}
	goto l
m:
	bb = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = bb + 33
	goto n
o:
	Q = f
	R = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(uint32(R) >> 1)
	aC = Q + S<<4
	T = *(*int32)(unsafe.Add(a, uint32(aC)))
	bc = base.B2i32(uint32(T) < uint32(h))
	if uint32(T) < uint32(h) {
		goto B
	}
	U = Q
C:
	if uint32(T) < uint32(h) {
		goto D
	}
	V = S
E:
	if V != 0 {
		Q = U
		R = V
		goto A
	}
	k = U
	goto p
B:
	U = aC + 16
	goto C
D:
	V = R + (S ^ -1)
	goto E
F:
	bw = m.G0
	G = bw - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	m.StepsLeft = b - 1
	bx = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bx
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bu = m.G0
	F = bu - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F))) = p - 1
	m.StepsLeft = b - 1
	bv = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bv
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bs = m.G0
	E = bs - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	m.StepsLeft = b - 1
	bt = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bt
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a6 = 0
	bq = m.G0
	D = bq - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	m.StepsLeft = b - 1
	br = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = br
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if bd == h {
		al = k
		goto d
	}
	goto r
e:
	al = 0
	goto d
s:
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if be == e {
		goto H
	}
	aL = f
	aM = e
I:
	aN = aM<<4 + aL
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh + 1
	goto z
H:
	aD = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 16 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == 0 {
		goto K
	}
	if 67108863 < uint32(n) {
		goto L
	}
	X = 1
	aE = n << 5
	Y = n
	Z = n<<(uint(X)%32) | base.B2i32(15 < uint32(X<<(uint(0-base.I32_clz(aE-X))%32)-aE))
M:
	m.StepsLeft = b - 1
	aa = Fn1061(m, Z<<4)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto N
	}
	if Y != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
Q:
	v = 1
b:
	if v == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = bf
	aM = bg
	goto I
J:
	m.StepsLeft = b - 1
	ab = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	goto Q
K:
	Y = 0
	Z = aD
	goto M
L:
	v = 0
	goto b
N:
	v = 0
	goto b
O:
	r = q
	s = aa
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bz
	aF = 16
	aG = r + aF
	if uint32(aG) < uint32(q+Y<<4) {
		r = aG
		s = s + aF
		goto U
	}
	goto P
R:
	v = 0
	goto b
S:
	aI = 16
	t = aI
	u = ab
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bB
	aJ = 16
	aK = t + aJ
	if uint32(aK) < uint32(aH<<4+aI) {
		t = aK
		u = u + aJ
		goto V
	}
	goto T
u:
	aP = 1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 16 {
		goto W
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto X
	}
	if 67108863 < uint32(o) {
		goto Y
	}
	ac = 1
	aQ = o << 5
	ad = o
	ae = o<<(uint(ac)%32) | base.B2i32(15 < uint32(ac<<(uint(0-base.I32_clz(aQ-ac))%32)-aQ))
Z:
	m.StepsLeft = b - 1
	af = Fn1061(m, ae<<4)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto aa
	}
	if ad != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = af
ad:
	B = 1
c:
	if B == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = bj
	aY = bk
	goto v
W:
	m.StepsLeft = b - 1
	ag = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aT != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	goto ad
X:
	ad = 0
	ae = aP
	goto Z
Y:
	B = 0
	goto c
aa:
	B = 0
	goto c
ab:
	x = w
	y = af
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bF
	aR = 16
	aS = x + aR
	if uint32(aS) < uint32(w+ad<<4) {
		x = aS
		y = y + aR
		goto ah
	}
	goto ac
ae:
	B = 0
	goto c
af:
	aU = 16
	z = aU
	A = ag
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(A))) = bH
	aV = 16
	aW = z + aV
	if uint32(aW) < uint32(aT<<4+aU) {
		z = aW
		A = A + aV
		goto ai
	}
	goto ag
w:
	p = a2
	ah = e<<4 - 16
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = p - 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(C) <= uint32(ai) {
		goto G
	}
	if uint32(C) <= uint32(p) {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = bm + ah
	a3 = 16
	a4 = aj - a3
	bK = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bL
	if uint32(l) < uint32(ai) {
		p = ai
		ah = ah - a3
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = bn
	goto x
}
func Fn6899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, j, h, x, y, c, e, z, d, A, B, C, D, E, F, G int32
	var H, I, J, k, l, K, L, N, O, P, i, g, Q, R, S, T int32
	var n, U, o, V, p, W, X, Y, q, Z, aa, ab, r, ac, s, t int32
	var ad, aj, ae, u, ak, al, af, ag, ah, v int32
	var ai, f, am int64
	w = 2
	if 268435455 < uint32(l1) {
		v = w
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	h = Fn1061(m, l1<<4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		v = w
		goto b
	}
	if l1 == 0 {
		goto c
	}
	x = l1 & 7
	y = h + l1<<2
	if uint32(l1) < 8 {
		goto d
	}
	c = y
	e = h
	z = l1 & 268435448
e:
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
	A = 20
	*(*int32)(unsafe.Add(a, uint32(c+A))) = d
	B = 12
	*(*int64)(unsafe.Add(a, uint32(c+B))) = f
	C = 8
	*(*int32)(unsafe.Add(a, uint32(e+C))) = d
	D = 32
	*(*int32)(unsafe.Add(a, uint32(c+D))) = d
	E = 24
	*(*int64)(unsafe.Add(a, uint32(c+E))) = f
	*(*int32)(unsafe.Add(a, uint32(e+B))) = d
	*(*int32)(unsafe.Add(a, uint32(c+44))) = d
	*(*int64)(unsafe.Add(a, uint32(c+36))) = f
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*int32)(unsafe.Add(a, uint32(e+A))) = d
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	*(*int64)(unsafe.Add(a, uint32(c+60))) = f
	*(*int32)(unsafe.Add(a, uint32(e+E))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	*(*int32)(unsafe.Add(a, uint32(c+92))) = d
	*(*int64)(unsafe.Add(a, uint32(c+84))) = f
	F = e + D
	G = c + 96
	H = z - C
	if H != 0 {
		c = G
		e = F
		z = H
		goto e
	}
	if x == 0 {
		goto c
	}
	I = G
	J = F
f:
	k = I
	l = J
	K = x
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	N = K - 1
	if N != 0 {
		k = k + 12
		l = l + 4
		K = N
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto h
	}
	O = base.I32_clz(l1 - 1)
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(O) | ai&-256 + 256
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	v = 1
b:
	m.StepsLeft = b
	return v
d:
	I = y
	J = h
	goto f
h:
	O = 32
	goto i
j:
	P = int32(1) << (uint(32-base.I32_wrap_i64(ai)&255) % 32)
	i = j
	g = j + P<<2
	Q = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) < 2 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = 32 - S
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = R & -2
	o = int32(uint32(U) >> (uint(S) % 32))
	V = 2
	p = n + o<<(uint(V)%32)
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(W) < uint32(V) {
		goto m
	}
	Y = -1
	q = 1
	Z = p
	aa = o
	ab = W
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab | r
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = (q + aa) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	t = ac + s<<2
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(r) < uint32(ad) {
		q = q + r
		Z = t
		aa = s
		ab = ad
		goto n
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = t
	u = ac + int32(1)<<(uint(32-aj)%32)<<2 + s*12
o:
	*(*int32)(unsafe.Add(a, uint32(ae))) = U
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(u))) = am
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(al) < 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	if af == ag {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ah = Q + 1
	if P != ah {
		i = i + 4
		g = g + 12
		Q = ah
		goto l
	}
	goto k
m:
	if n != 0 {
		goto p
	}
	X = 0
q:
	ae = p
	u = n + X<<2 + o*12
	goto o
p:
	X = int32(1) << (uint(T) % 32)
	goto q
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	switch N {
	case 0, 2:
		goto g
	case 1:
		goto h
	default:
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch O - 3 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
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
		goto j
	}
	i = u & t
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	j = int32(uint32(i) >> (uint(v) % 32))
	n = *(*int32)(unsafe.Add(a, uint32(g+j<<2)))
	if n == 0 {
		goto c
	}
	w = 32 - v
	if g != 0 {
		goto l
	}
	x = 0
m:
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
n:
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
		goto n
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch U {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586425
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586425
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
j:
	i = t
	goto k
l:
	x = int32(1) << (uint(w) % 32)
	goto m
e:
	if uint32(H) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 23928
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63]))) = l2
	I = *(*int32)(unsafe.Add(a, uint32(o+G*12)+8))
	if I != 0 {
		e = I
		goto a
	}
	goto c
b:
	J = c - l3<<16
	if 65536 <= uint32(J) {
		goto z
	}
	r = J
A:
	m.StepsLeft = b - 1
	d = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	aj = Fn6456(m, ai, l3, d, r)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto C
	}
	if l1 != 0 {
		goto D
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
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c = int32(uint32(ag) >> 1)
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602982
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = ae
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = int32(uint32(ad) >> 1)
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = ab
	goto b
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c = aa
	goto b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Y
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = V
	goto b
z:
	r = 65536
	goto A
B:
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
C:
	if l1 != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
E:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto F
D:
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
func Fn6907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, d, b7, b8, b9, al, am, an, ca, cb, cc, ao, o, cd, ap, e int32
	var aq, c, ce, cf, ar, N, cg, ch, ci, as, cj, ck, O, cl, at, au int32
	var av, aw, cm, cn, P, co, ax, ay, az, aA, cp, cq, Q, cr, aB, aC int32
	var aD, R, cs, aE, aF, aG, aH, ct, cu, t, cv, aI, aJ, aK, cw, aL int32
	var aM, aN, aO, cx, cy, S, cz, aP, aQ, aR, u, cA, aS, aT, aU, cB int32
	var aV, aW, aX, aY, cC, cD, p, cE, aZ, a0, a1, cF, a2, a3, a4, cG int32
	var a5, a6, a7, a8, cH, cI, f, cJ, T, v, w, x, y, cK, U, cL int32
	var cM, a9, V, cN, cO, ba, bb, bc, bd, cP, h, cQ, cR, cS, cT, be int32
	var cU, cV, k, z, A, q, W, bf, bg, bh, X, bi, bj, bk, cW, cX int32
	var bl, bm, Y, bn, bo, bp, bq, cY, br, l, B, bs, bt, cZ, Z, aa int32
	var C, bu, bv, c0, c1, bw, bx, by, bz, bA, ab, c2, bB, D, E, c3 int32
	var c4, ac, bC, bD, c5, i, c6, c7, c8, c9, bE, da, db, F, G, H int32
	var r, ad, bF, bG, bH, ae, bI, bJ, bK, dc, dd, bL, bM, af, bN, bO int32
	var bP, bQ, de, bR, n, I, bS, bT, df, ag, ah, J, bU, bV, dg, dh int32
	var bW, bX, bY, bZ, b0, ai, b1, aj, di, g, K, s, dj, dk, b2, dl int32
	var dm, dn, b3, do, L, dp, b4, dq, b5, ak, j int32
	_, _, _, _ = cV, c2, db, dp
	b6 = m.G0
	d = b6 - 32
	m.G0 = d
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b9
	al = 1073741823
	am = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if uint32(al) <= uint32(am) {
		goto h
	}
	an = am
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = an
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cb == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = al
	goto i
j:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cc
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+44)))
	if cd == ao {
		goto k
	}
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn1061(m, D+1)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto l
	}
	if D != 0 {
		goto m
	}
n:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	bC = 16
	bD = d + bC
	c5 = m.G0
	i = c5 - bC
	m.G0 = i
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	c7 = Fn1018(m, c6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5930(m, i+12, bD, c7+1)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if c8 == ac {
		goto o
	}
p:
	m.StepsLeft = b - 1
	bE = Fn5928(m, l0+60)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bE))) = da
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = b - 1
	db = Fn5928(m, i+12)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(bE)))
	if F != 0 {
		goto q
	}
r:
	m.G0 = i + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if b1 != 0 {
		goto s
	}
t:
	if base.B2i32(F != 0) == 0 {
		j = ac
		goto b
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aj == 0 {
		goto d
	}
	di = m.G0
	g = di - 16
	m.G0 = g
	m.StepsLeft = b - 1
	K = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn1061(m, K+1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto u
	}
	if K != 0 {
		goto v
	}
w:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+K))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	m.StepsLeft = b - 1
	dl = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5930(m, g+12, g+8, dl+1)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dm == b2 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	b3 = Fn5928(m, l0+68)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b3))) = do
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	m.StepsLeft = b - 1
	dp = Fn5928(m, g+12)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	dq = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = base.B2i32(dq != L)
	if b4 == L {
		ak = b5
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	ak = b5
e:
	m.G0 = g + 16
	if ak != 0 {
		goto d
	}
	j = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	c = d + 16
	if uint32(e) <= 999999 {
		goto z
	}
	if uint32(e) <= 99999999 {
		goto A
	}
	S = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto B
	}
	p = 1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(p)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cE)
	aZ = e - S*100000000
	a0 = 1000000
	a1 = base.I32_div_u_s(aZ, a0)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(p)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cF)
	a2 = aZ - a1*a0
	a3 = 10000
	a4 = base.I32_div_u_s(a2, a3)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<(uint(p)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cG)
	a5 = a2 - a4*a3
	a6 = 65535
	a7 = 100
	a8 = base.I32_div_u_s(a5&a6, a7)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(p)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cH)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32((a5-a8*a7)&a6<<(uint(p)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cI)
	f = d + 26
a:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cJ)
	if o != 0 {
		goto C
	}
	T = 8572989
D:
	m.StepsLeft = b - 1
	v = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	w = f - c
	m.StepsLeft = b - 1
	x = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn1061(m, v+w+x+10)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto E
	}
	if v != 0 {
		goto F
	}
G:
	U = v + y
	cL = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(cL)
	cM = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(U))) = cM
	a9 = U + 6
	if w != 0 {
		goto H
	}
I:
	V = a9 + w
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(V)+2)) = uint8(cN)
	cO = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(cO)
	ba = V + 3
	if x != 0 {
		goto J
	}
K:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+x))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	bc = 12
	bd = d + bc
	cP = m.G0
	h = cP - 16
	m.G0 = h
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b - 1
	cR = Fn1018(m, cQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5930(m, h+bc, bd, cR+1)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cS == bb {
		goto L
	}
M:
	m.StepsLeft = b - 1
	be = Fn5928(m, l0+60)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(be))) = cU
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	cV = Fn5928(m, h+12)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	if k != 0 {
		goto N
	}
O:
	m.G0 = h + 16
	c2 = base.B2i32(k != 0)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if bB != 0 {
		goto P
	}
	if k != 0 {
		goto c
	}
	j = 0
	goto b
z:
	if uint32(e) <= 9999 {
		goto Q
	}
	O = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto R
	}
	P = 1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(P)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(co)
	ax = e - O*10000
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(ax&ay, az)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(P)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cp)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32((ax-aA*az)&ay<<(uint(P)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cq)
	f = d + 22
	goto a
Q:
	if uint32(e) <= 99 {
		goto S
	}
	ar = e & 65535
	N = base.I32_div_u_s(ar, int32(100))
	if uint32(e) <= 999 {
		goto T
	}
	as = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(as)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32((e-N*100)&65535<<(uint(as)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ck)
	f = d + 20
	goto a
S:
	if !(uint32(e) <= 9) {
		cf = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[64]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cf)
		f = d + 18
		goto a
	}
	ce = e | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ce)
	f = d + 17
	goto a
T:
	cg = N | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	ch = base.I32_rem_u_s(ar, int32(100))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<1)+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ci)
	f = d + 19
	goto a
R:
	cl = O | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
	at = base.I32_rem_u_s(e, int32(10000))
	au = 100
	av = base.I32_div_u_s(at, au)
	aw = 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(aw)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32((at-av*au)&65535<<(uint(aw)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cn)
	f = d + 21
	goto a
A:
	Q = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		t = 1
		cv = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(t)%32))+uint32(_consts[64]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cv)
		aI = e - Q*1000000
		aJ = 10000
		aK = base.I32_div_u_s(aI, aJ)
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(t)%32))+uint32(_consts[64]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cw)
		aL = aI - aK*aJ
		aM = 65535
		aN = 100
		aO = base.I32_div_u_s(aL&aM, aN)
		cx = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(t)%32))+uint32(_consts[64]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cx)
		cy = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(t)%32))+uint32(_consts[64]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cy)
		f = d + 24
		goto a
	}
	cr = Q + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cr)
	aB = base.I32_rem_u_s(e, int32(1000000))
	aC = 10000
	aD = base.I32_div_u_s(aB, aC)
	R = 1
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(R)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cs)
	aE = aB - aD*aC
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(R)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ct)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(R)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cu)
	f = d + 23
	goto a
B:
	cz = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cz)
	aP = base.I32_rem_u_s(e, int32(100000000))
	aQ = 1000000
	aR = base.I32_div_u_s(aP, aQ)
	u = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(u)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cA)
	aS = aP - aR*aQ
	aT = 10000
	aU = base.I32_div_u_s(aS, aT)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(u)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cB)
	aV = aS - aU*aT
	aW = 65535
	aX = 100
	aY = base.I32_div_u_s(aV&aW, aX)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(u)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cC)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32((aV-aY*aX)&aW<<(uint(u)%32))+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cD)
	f = d + 25
	goto a
C:
	T = o
	goto D
E:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(cK)
	j = aq
	goto b
F:
	base.MemoryCopy(m, y, T, v)
	goto G
H:
	base.MemoryCopy(m, a9, d+16, w)
	goto I
J:
	base.MemoryCopy(m, ba, ap, x)
	goto K
L:
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(cT)
	goto M
N:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = 0
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = q & -4
	if W != 0 {
		goto U
	}
	l = A
	B = A
V:
	if uint32(q) <= uint32(l) {
		ab = B
		goto f
	}
	bs = 1
	bt = l + bs
	if (q-l)&bs != 0 {
		goto W
	}
	Z = l
	aa = B
X:
	if bt == q {
		ab = aa
		goto f
	}
	C = Z + z
	bu = aa
	bv = q - Z
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bw = 5
	bx = -1640531527
	by = (c0 ^ base.I32_rotl((c1^base.I32_rotl(bu, bw))*bx, bw)) * bx
	bz = 2
	bA = bv - bz
	if bA != 0 {
		C = C + bz
		bu = by
		bv = bA
		goto Y
	}
	ab = by
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ab
	goto O
U:
	bf = int32(uint32(W-1) >> 2)
	if bf == 0 {
		goto Z
	}
	bg = 1
	bh = bf + bg
	X = 0
	bi = A
	bj = bh & 2147483646
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = X + z
	cW = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 5
	bm = -1640531527
	Y = (cW ^ base.I32_rotl((cX^base.I32_rotl(bi, bl))*bm, bl)) * bm
	bn = X + 8
	bo = bj - 2
	if bo != 0 {
		X = bn
		bi = Y
		bj = bo
		goto aa
	}
	if bh&bg == 0 {
		br = Y
		goto ab
	}
	bp = bn
	bq = Y
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(bp+z)))
	br = (cY ^ base.I32_rotl(bq, int32(5))) * -1640531527
ab:
	l = (W-1)&-4 + 4
	B = br
	goto V
Z:
	bp = 0
	bq = A
	goto ac
W:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+z))))
	Z = bt
	aa = (cZ ^ base.I32_rotl(B, int32(5))) * -1640531527
	goto X
P:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto c
	}
	j = 0
	goto b
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+73)) = uint8(c4)
	j = 0
	goto b
m:
	base.MemoryCopy(m, E, o, D)
	goto n
o:
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(c9)
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 0
	r = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = r & -4
	if ad != 0 {
		goto ad
	}
	n = H
	I = H
ae:
	if uint32(r) <= uint32(n) {
		ai = I
		goto g
	}
	bS = 1
	bT = n + bS
	if (r-n)&bS != 0 {
		goto af
	}
	ag = n
	ah = I
ag:
	if bT == r {
		ai = ah
		goto g
	}
	J = ag + G
	bU = ah
	bV = r - ag
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bW = 5
	bX = -1640531527
	bY = (dg ^ base.I32_rotl((dh^base.I32_rotl(bU, bW))*bX, bW)) * bX
	bZ = 2
	b0 = bV - bZ
	if b0 != 0 {
		J = J + bZ
		bU = bY
		bV = b0
		goto ah
	}
	ai = bY
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ai
	goto r
ad:
	bF = int32(uint32(ad-1) >> 2)
	if bF == 0 {
		goto ai
	}
	bG = 1
	bH = bF + bG
	ae = 0
	bI = H
	bJ = bH & 2147483646
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = ae + G
	dc = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = 5
	bM = -1640531527
	af = (dc ^ base.I32_rotl((dd^base.I32_rotl(bI, bL))*bM, bL)) * bM
	bN = ae + 8
	bO = bJ - 2
	if bO != 0 {
		ae = bN
		bI = af
		bJ = bO
		goto aj
	}
	if bH&bG == 0 {
		bR = af
		goto ak
	}
	bP = bN
	bQ = af
al:
	de = *(*int32)(unsafe.Add(a, uint32(bP+G)))
	bR = (de ^ base.I32_rotl(bQ, int32(5))) * -1640531527
ak:
	n = (ad-1)&-4 + 4
	I = bR
	goto ae
ai:
	bP = 0
	bQ = H
	goto al
af:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(n+G))))
	ag = bT
	ah = (df ^ base.I32_rotl(I, int32(5))) * -1640531527
	goto ag
s:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto t
d:
	j = 1
	goto b
u:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(dj)+73)) = uint8(dk)
	ak = 0
	goto e
v:
	base.MemoryCopy(m, s, aj, K)
	goto w
x:
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(dn)
	goto y
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, X, o, Y, p, Z, q, r, aa, s, ab, f, ac, g, ad int32
	var t, u, v, w, h, ae, af, ag, x, i, y, z, ah, A, j, e int32
	var d, ai, k, aj, ak, B, al, C, l, am, D, E, an, ao, n, F int32
	var ap, aq, G, ar, H, as, at, I, J, K, L, au, av, N, aw, ax int32
	var ay, O, P, az, Q, aA, R, aB, aC, S, T, U, aD, aE, V, aF int32
	var aG, aH int64
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = X + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = base.B2i32(uint32(Y) <= uint32(o))
	if p == 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q != 0 {
		goto h
	}
i:
	f = 1
b:
	if p == 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1304)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(t)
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
	*(*uint8)(unsafe.Add(a, uint32(g)+1304)) = uint8(ad)
	V = u
n:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aF - 1
	m.G0 = b + 32
	m.StepsLeft = c
	return V
c:
	w = 12
	h = l0 + w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+48)))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(y-w)))
	if ah == i {
		goto o
	}
	A = y
	j = i
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(a, uint32(A+j<<3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	d = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(e+60))))
	if aG<<32 == -523986010112 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if k != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585197
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(Z) < uint32(b) {
		goto c
	}
	goto g
h:
	r = 2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(aa)+568))
	if s == 0 {
		f = r
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if ab != s {
		f = r
		goto b
	}
	goto i
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+92+f<<2)))
	if uint32(ac) < uint32(b) {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	V = S
	goto n
o:
	S = 1
	T = h
	U = z
	goto d
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = R
	T = aB
	U = aC
	goto d
e:
	goto t
a:
	O = 1
	P = j + O
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q-12)))
	if P != aA {
		A = Q
		j = P
		goto p
	}
	R = O
	goto e
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai == 7 {
		goto a
	}
	goto r
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(k+60))))
	if aH<<32 == -523986010112 {
		goto w
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != 0 {
		goto y
	}
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if an&4 == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao - 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n+48)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if ap&4 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aq != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != ar {
		goto A
	}
	H = 3
	m.StepsLeft = c - 1
	as = Fn11080(m, l2, 1, 4, 2, H, H, 268435455)
	a = m.M
	c = m.StepsLeft
	if as == 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = I
	K = at
	L = I + 16
C:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(au+K<<2))) = J
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = av + N
	aw = *(*int32)(unsafe.Add(a, uint32(L)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	if ax&N != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ay = Fn6973(m, l0, b+16, l2)
	a = m.M
	c = m.StepsLeft
	if ay != 0 {
		goto a
	}
B:
	R = 0
	goto e
w:
	aj = *(*int32)(unsafe.Add(a, uint32(k+48)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 7 {
		goto a
	}
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = B << 2
	l = al
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am == e {
		goto a
	}
	D = 4
	E = C - D
	if E != 0 {
		C = E
		l = l + D
		goto D
	}
	goto z
A:
	J = n
	K = G
	L = n + 16
	goto C
}
func Fn7066(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ao, g, l, w, n, x, o, p, ap, h, c, y, e, aq, z int32
	var A, ar, B, C, D, as, E, F, at, G, H, I, J, au, q, K int32
	var L, N, O, i, P, Q, R, av, r, s, t, S, u, j, d, T int32
	var f, aw, U, V, ax, W, X, Y, ay, Z, aa, az, ab, ac, ad, ae int32
	var aA, af, ag, ah, k, ai, aj, ak, al, am int32
	var an int64
	v = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 28 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		n = 1
		goto e
	}
	if 38347922 < uint32(g) {
		goto f
	}
	l = 1
	w = g * 56
	n = g<<(uint(l)%32) | base.B2i32(27 < uint32(l<<(uint(0-base.I32_clz(w-l))%32)-w))
e:
	x = 0
	an = base.I64_extend_i32_u(n) * 28
	if base.I32_wrap_i64(int64(uint64(an)>>32)) != 0 {
		s = x
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, base.I32_wrap_i64(an))
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		s = x
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ap == 0 {
		r = p
		goto b
	}
	h = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = h + o
	y = 4
	e = h + p
	aq = *(*int32)(unsafe.Add(a, uint32(e+y)))
	*(*int32)(unsafe.Add(a, uint32(c+y))) = aq
	z = 8
	A = e + z
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ar
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
i:
	C = 16
	D = e + C
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c+C))) = as
	E = 20
	F = e + E
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c+E))) = at
	G = e + 12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = I
k:
	J = 24
	au = *(*int32)(unsafe.Add(a, uint32(e+J)))
	*(*int32)(unsafe.Add(a, uint32(c+J))) = au
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = 28
	N = q + K*L
	O = h + L
	if uint32(p+O) < uint32(N) {
		h = O
		goto g
	}
	if K == 0 {
		r = q
		goto b
	}
	i = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if P != 1 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 1 {
		goto o
	}
p:
	R = i + 28
	if uint32(R) < uint32(N) {
		i = R
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = av
b:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	s = 1
a:
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b - 1
	t = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto q
	}
	am = 0
r:
	m.StepsLeft = b
	return am
f:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 1
	goto k
m:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = j + t
	T = 4
	f = j + u
	aw = *(*int32)(unsafe.Add(a, uint32(f+T)))
	*(*int32)(unsafe.Add(a, uint32(d+T))) = aw
	U = 8
	V = f + U
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(d+U))) = ax
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W == 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
u:
	X = 16
	Y = f + X
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(d+X))) = ay
	Z = 20
	aa = f + Z
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = az
	ab = f + 12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = ad
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ad
w:
	ae = 24
	aA = *(*int32)(unsafe.Add(a, uint32(f+ae)))
	*(*int32)(unsafe.Add(a, uint32(d+ae))) = aA
	af = j + 28
	if uint32(u+af) < uint32(u+S*28) {
		j = af
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = ah
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ai != 1 {
		goto y
	}
z:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj != 1 {
		goto A
	}
B:
	ak = k + 28
	if uint32(ak) < uint32(ah+ag*28) {
		k = ak
		goto x
	}
c:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	am = al
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
	goto w
y:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, b, s, t, u, aa, f, v, w, k, ab, h, ac, ad, ae, af int32
	var x, y, p, z, A, ag, d, ah, B, C, ai, D, aj, E, ak, al int32
	var am, an, F, G, ao, H, I, ap, J, aq, ar, as, K, at, l, au int32
	var av, aw, L, ax, i, ay, g, N, e, O, az, aA, aB, q, P, Q int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, R, aK, aL, aM, aN, S, T, U int32
	var j, aO, aP, n int32
	var aQ, V, o, W, r, X, Y, aR, aS, aT, aU, aV int64
	Z = m.G0
	b = Z - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	s = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.B2i32(aQ == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(t)
	if t == 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(s)))
	if V&-4294967296 != -498216206336 {
		goto j
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(V)
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(h)
	m.StepsLeft = c - 1
	ac = Fn7211(m, l0, b+192, h, b+144)
	a = m.M
	c = m.StepsLeft
	if ac == h {
		j = h
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if ad != 0 {
		goto k
	}
	o = 65536
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if ae != 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if uint64(X) <= uint64(o) {
		Y = X
		goto e
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8498906
	*(*int32)(unsafe.Add(a, uint32(b))) = 8396328
	m.StepsLeft = c - 1
	Fn11038(m, l0, 378, b, 3)
	a = m.M
	c = m.StepsLeft
	j = h
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	n = j
c:
	m.G0 = b + 208
	m.StepsLeft = c
	return n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25518392
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b - -64, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	goto c
i:
	u = 0
	aa = m.G0
	f = aa - 144
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	v = f + 96
	m.StepsLeft = c - 1
	Fn1068(m, v, f+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	w = f + 48
	m.StepsLeft = c - 1
	Fn1068(m, w, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(f))) = 8396316
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, f)
	a = m.M
	c = m.StepsLeft
	m.G0 = f + 144
	n = u
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8396298
	m.StepsLeft = c - 1
	Fn11038(m, l0, 387, b+48, 3)
	a = m.M
	c = m.StepsLeft
	n = 0
	goto c
k:
	o = 137438953471
	goto l
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if uint64(base.I64_extend_i32_u(int32(base.Ui32(int32(2147483647))>>(uint(af)%32)))) < uint64(Y) {
		goto o
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	m.StepsLeft = c - 1
	x = Fn5303(m, l0, b+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	if x == 0 {
		goto p
	}
	p = b + 196
	z = 73
	A = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ai&1 == A {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+aj<<3)))
	ak = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if E == ak {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	m.StepsLeft = c - 1
	al = Fn6852(m, l0, d+28, z, d+16)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if al == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F != 0 {
		l = F
		goto d
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+72))
	H = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	I = 584
	ap = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if ap != 0 {
		goto r
	}
	J = G + 72
	m.StepsLeft = c - 1
	aq = Fn6632(m, l0, J, z, 1)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	K = as
t:
	at = *(*int32)(unsafe.Add(a, uint32(K+I)+4))
	l = at
d:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if l == 0 {
		goto u
	}
	L = 0
	ax = m.G0
	i = ax - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	ay = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = c - 1
	g = Fn6850(m, l0, 25520320, b+80, i+12)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		goto v
	}
w:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if aI != 0 {
		goto x
	}
y:
	m.G0 = i + 32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	R = base.B2i32(g != 0)
B:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	S = R
	T = aM
	U = aN
C:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	j = S
	goto a
D:
	if uint64(o) < uint64(r) {
		goto n
	}
	if uint64(W) <= uint64(o) {
		Y = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8498893
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8396328
	m.StepsLeft = c - 1
	Fn11038(m, l0, 378, b+32, 3)
	a = m.M
	c = m.StepsLeft
	j = h
	goto a
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if uint64(r) <= uint64(W) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8396328
	m.StepsLeft = c - 1
	Fn11038(m, l0, 380, b+16, 3)
	a = m.M
	c = m.StepsLeft
	j = h
	goto a
o:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 373, 0, 3)
	a = m.M
	c = m.StepsLeft
	j = h
	goto a
p:
	S = 0
	T = k
	U = y
	goto C
q:
	l = 0
	goto d
r:
	K = H
	goto t
s:
	l = 0
	goto d
u:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	R = 0
	goto B
E:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = base.I64_extend_i32_u(N) | -498216206336
	e = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if O != g {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+192))
	switch az {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
F:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aC != 1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aD != 0 {
		goto b
	}
	if O != 0 {
		goto I
	}
J:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aF) < uint32(aG) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(g+32))) = base.I64_extend_i32_u(L) | -515396075520
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	P = 1
	if uint32(q) <= uint32(P) {
		goto K
	}
	Q = q
L:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = Q
	goto b
G:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+196))
	q = aB
	goto g
H:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+196))
	q = aA + 1
	goto g
K:
	Q = P
	goto L
I:
	m.StepsLeft = c - 1
	aE = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		goto E
	}
	goto J
x:
	m.StepsLeft = c - 1
	Fn5496(m, i+28)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -498216206336
	goto A
}
func Fn7313(m *base.Module, l0 int32, l1 int32) {
	var e uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cs, d, c, a4, ct, O, l, a5, cu, a6, a7, n, cv, a8, a9, ba int32
	var bb, P, Q, R, S, T, cw, U, o, cx, V, W, i, bc, cy, cz int32
	var bd, be, bf, bg, cA, X, j, cB, bh, cC, cD, cE, cF, k, bi, cG int32
	var cH, cI, cJ, p, cK, q, bj, cL, bk, r, bl, cM, bm, s, bn, cN int32
	var bo, bp, Y, t, bq, cO, br, bs, u, cP, bt, bu, bv, bw, Z, aa int32
	var ab, ac, ad, cQ, ae, v, cR, af, ag, cS, f, bx, by, cT, ah, w int32
	var bz, cU, bA, bB, x, cV, bC, bD, bE, bF, ai, aj, ak, al, am, cW int32
	var an, y, cX, ao, ap, g, bG, bH, cY, aq, z, bI, cZ, bJ, bK, A int32
	var c0, bL, bM, bN, bO, ar, as, at, au, av, c1, aw, B, c2, ax, ay int32
	var bP, bQ, c3, az, C, bR, c4, bS, bT, D, c5, bU, bV, bW, bX, aA int32
	var aB, aC, aD, aE, c6, aF, E, c7, aG, aH, h, bY, c8, c9, bZ, da int32
	var db, dc, b0, aI, dd, de, df, b1, dg, aJ, F, b2, dh, b3, b4, G int32
	var di, b5, b6, b7, b8, aK, aL, aM, aN, aO, dj, aP, H, dk, aQ, aR int32
	var b9, ca, dl, aS, I, cb, dm, cc, cd, J, dn, ce, cf, cg, ch, aT int32
	var aU, aV, aW, aX, do, aY, K, dp, aZ, a0, dq, ci, dr, L, ds, N int32
	var dt, cj, du, dv, ck, dw, dx, cl, dy, dz, dA, dB, a1, dC, dD, cm int32
	var dE, a2, dF, cn, dG, dH, co, dI, dJ, cp, dK, dL, dM, dN, a3, dO int32
	var dP, cq, dQ int32
	var cr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cx, cy, cF, cJ, cR, cX, c2, c7, dc, df, dk, dp, dC, dE, dO, dQ
	cs = m.G0
	d = cs - 48
	m.G0 = d
	c = l0 + 40
	m.StepsLeft = b - 1
	a4 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto H
	}
	L = a4
d:
	ds = m.G1
	*(*int32)(unsafe.Add(a, uint32(ds+40))) = L
I:
	cn = 8530256
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG+40)))
	m.StepsLeft = b - 1
	co = Fn927(m, dH)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, _consts[18]))
	if dI < 0 {
		goto J
	}
	m.StepsLeft = b - 1
	dJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cp = dJ
K:
	dK = *(*int32)(unsafe.Add(a, _consts[19]))
	dL = *(*int32)(unsafe.Add(a, _consts[20]))
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if dM == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	dN = Fn1018(m, cn)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	dO = Fn985(m, cn, dN, 1, a3)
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
L:
	m.StepsLeft = b - 1
	dP = Fn1018(m, co)
	a = m.M
	b = m.StepsLeft
	cq = 25925896
	m.StepsLeft = b - 1
	dQ = Fn985(m, co, dP, 1, cq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = dL
	*(*int32)(unsafe.Add(a, _consts[19])) = dK
	if base.B2i32(cp == 0) == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(dF+40))) = a2
	goto I
f:
	cj = 8530192
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du+40)))
	m.StepsLeft = b - 1
	ck = Fn927(m, dv)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, _consts[18]))
	if dw < 0 {
		goto O
	}
	m.StepsLeft = b - 1
	dx = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cl = dx
P:
	dy = *(*int32)(unsafe.Add(a, _consts[19]))
	dz = *(*int32)(unsafe.Add(a, _consts[20]))
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if dA == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	dB = Fn1018(m, cj)
	a = m.M
	b = m.StepsLeft
	a1 = 25925896
	m.StepsLeft = b - 1
	dC = Fn985(m, cj, dB, 1, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a1)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	dD = Fn1018(m, ck)
	a = m.M
	b = m.StepsLeft
	cm = 25925896
	m.StepsLeft = b - 1
	dE = Fn985(m, ck, dD, 1, cm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[20])) = dz
	*(*int32)(unsafe.Add(a, _consts[19])) = dy
	if base.B2i32(cl == 0) == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dt = m.G1
	*(*int32)(unsafe.Add(a, uint32(dt+40))) = N
	goto f
w:
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(dr+40))) = ci
	goto f
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
T:
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq+40))) = W
	goto f
H:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = l & 128
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = l & 15
	if a6 == O {
		Q = O
		R = O
		goto g
	}
	a7 = m.G1
	n = a7 + 52
	cv = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cv != a8&1073741823 {
		V = 63
		goto h
	}
	if l&3 != 1 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a9 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a9 - 1
	W = 0
U:
	if W != 0 {
		goto T
	}
	switch ct {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
		goto c
	}
h:
	W = V
	goto U
g:
	S = l0 + 44
Z:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	cw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(T), base.Ui32(Q)))
	if T != cw {
		goto Z
	}
	U = 0
	if base.B2i32(a6 == U)|base.B2i32(a5 == U) == U {
		goto aa
	}
ab:
	o = 0
	if base.B2i32(cu == o)&base.B2i32(o <= T) != 0 {
		V = o
		goto h
	}
	cx = base.AtomicNotify(m, S, int32(0), int32(1))
	V = o
	goto h
x:
	if a5 != 0 {
		goto ac
	}
ad:
	ba = a8 << 1 & (l << 29) >> 31 & 2147483647
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = P
	if P == a7+124 {
		Q = ba
		R = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(P-4))) = bb
	Q = ba
	R = n
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = l0 + 56
	goto ad
aa:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = 0
	goto ab
Y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598501
	base.Wasm_trap_unreachable()
	for {
	}
X:
	h = l0 + 244
	m.StepsLeft = b - 1
	bY = Fn1044(m, h)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		L = bY
		goto d
	}
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(c8)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = c9
	if l1 == 0 {
		goto ae
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+8))
	m.StepsLeft = b - 1
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = l1
	if b0 == 0 {
		goto y
	}
	aI = b0
af:
	dd = *(*int32)(unsafe.Add(a, uint32(aI)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
y:
	b1 = 1
	m.StepsLeft = b - 1
	dg = Fn11036(m, l0+280, b1, b1)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto a
	}
	aJ = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	b2 = F & 128
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b3 = F & 15
	if b3 == aJ {
		aL = aJ
		aM = aJ
		goto i
	}
	b4 = m.G1
	G = b4 + 52
	di = *(*int32)(unsafe.Add(a, uint32(G)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if di != b5&1073741823 {
		aQ = 63
		goto j
	}
	if F&3 != 1 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b6 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b6 - 1
	aR = 0
ag:
	if aR != 0 {
		N = aR
		goto b
	}
	m.StepsLeft = b - 1
	b9 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		a2 = b9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	ca = 1
	m.StepsLeft = b - 1
	dl = Fn11036(m, l0+68, ca, ca)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		goto a
	}
	aS = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = I & 128
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = I & 15
	if cc == aS {
		aU = aS
		aV = aS
		goto k
	}
	cd = m.G1
	J = cd + 52
	dn = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dn != ce&1073741823 {
		aZ = 63
		goto l
	}
	if I&3 != 1 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cf == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cf - 1
	a0 = 0
ah:
	if a0 == 0 {
		goto c
	}
	ci = a0
	goto w
W:
	cS = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+356)), uint32(cS))
	f = l0 + 164
	m.StepsLeft = b - 1
	bx = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		L = bx
		goto d
	}
	by = 1
	m.StepsLeft = b - 1
	cT = Fn11036(m, l0+192, by, by)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		goto a
	}
	ah = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = w & 128
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = w & 15
	if bA == ah {
		aj = ah
		ak = ah
		goto m
	}
	bB = m.G1
	x = bB + 52
	cV = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cV != bC&1073741823 {
		ao = 63
		goto n
	}
	if w&3 != 1 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bD == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bD - 1
	ap = 0
ai:
	if ap != 0 {
		N = ap
		goto b
	}
	g = l0 + 244
	m.StepsLeft = b - 1
	bG = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		L = bG
		goto d
	}
	bH = 1
	m.StepsLeft = b - 1
	cY = Fn11036(m, l0+280, bH, bH)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		goto a
	}
	aq = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = z & 128
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = z & 15
	if bJ == aq {
		as = aq
		at = aq
		goto o
	}
	bK = m.G1
	A = bK + 52
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c0 != bL&1073741823 {
		ax = 63
		goto p
	}
	if z&3 != 1 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bM - 1
	ay = 0
aj:
	if ay != 0 {
		N = ay
		goto b
	}
	m.StepsLeft = b - 1
	bP = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		a2 = bP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	bQ = 1
	m.StepsLeft = b - 1
	c3 = Fn11036(m, l0+68, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		goto a
	}
	az = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = C & 128
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = C & 15
	if bS == az {
		aB = az
		aC = az
		goto q
	}
	bT = m.G1
	D = bT + 52
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c5 != bU&1073741823 {
		aG = 63
		goto r
	}
	if C&3 != 1 {
		goto D
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bV == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bV - 1
	aH = 0
ak:
	if aH == 0 {
		goto c
	}
	ci = aH
	goto w
V:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i == 0 {
		goto al
	}
	bc = 1
	cy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(bc)))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bd != 0 {
		goto am
	}
	be = bc
an:
	bf = cz
	bg = be
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cr = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(X)
	m.StepsLeft = b - 1
	Fn7106(m, d+44, cA, d+4, l0+340, l0+344)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	if j == X {
		goto s
	}
	bh = 1
	cC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j)+4)), base.Ui32(bh)))
	if cC == bh {
		goto ap
	}
aq:
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k == 0 {
		goto s
	}
	bi = 1
	cG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+4)), base.Ui32(bi)))
	if cG != bi {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
s:
	p = d + 4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+36)))
	if cK != 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto E
	}
	bj = 1
	cL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(bj)))
	if cL != bj {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bk != 1 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
E:
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if r == 0 {
		goto F
	}
	bl = 1
	cM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(bl)))
	if cM != bl {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bm != 1 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
F:
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if s == 0 {
		goto t
	}
	bn = 1
	cN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(bn)))
	if cN != bn {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bo != 1 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	bp = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		a2 = bp
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	Y = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = t & 128
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = t & 15
	if br == Y {
		aa = Y
		ab = Y
		goto u
	}
	bs = m.G1
	u = bs + 52
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cP != bt&1073741823 {
		af = 63
		goto v
	}
	if t&3 != 1 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bu == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu - 1
	ag = 0
ax:
	if ag != 0 {
		N = ag
		goto b
	}
	m.StepsLeft = b - 1
	Fn5423(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c
al:
	bf = 0
	bg = 1
	goto ao
am:
	be = bd
	goto an
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aw
v:
	ag = af
	goto ax
u:
	ac = l0 + 44
ay:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(ad), base.Ui32(aa)))
	if ad != cQ {
		goto ay
	}
	ae = 0
	if base.B2i32(br == ae)|base.B2i32(bq == ae) == ae {
		goto az
	}
aA:
	v = 0
	if base.B2i32(cO == v)&base.B2i32(v <= ad) != 0 {
		af = v
		goto v
	}
	cR = base.AtomicNotify(m, ac, int32(0), int32(1))
	af = v
	goto v
G:
	if bq != 0 {
		goto aB
	}
aC:
	bv = bt << 1 & (t << 29) >> 31 & 2147483647
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bw))) = Z
	if Z == bs+124 {
		aa = bv
		ab = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = bw
	aa = bv
	ab = u
	goto u
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = l0 + 56
	goto aC
az:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = 0
	goto aA
n:
	ap = ao
	goto ai
m:
	al = l0 + 168
aD:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	cW = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(al))), base.Ui32(am), base.Ui32(aj)))
	if am != cW {
		goto aD
	}
	an = 0
	if base.B2i32(bA == an)|base.B2i32(bz == an) == an {
		goto aE
	}
aF:
	y = 0
	if base.B2i32(cU == y)&base.B2i32(y <= am) != 0 {
		ao = y
		goto n
	}
	cX = base.AtomicNotify(m, al, int32(0), int32(1))
	ao = y
	goto n
B:
	if bz != 0 {
		goto aG
	}
aH:
	bE = bC << 1 & (w << 29) >> 31 & 2147483647
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ai
	if ai == bB+124 {
		aj = bE
		ak = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ai-4))) = bF
	aj = bE
	ak = x
	goto m
aG:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = l0 + 180
	goto aH
aE:
	*(*int32)(unsafe.Add(a, uint32(ak)+80)) = 0
	goto aF
p:
	ay = ax
	goto aj
o:
	au = l0 + 248
aI:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	c1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(au))), base.Ui32(av), base.Ui32(as)))
	if av != c1 {
		goto aI
	}
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(bI == aw) == aw {
		goto aJ
	}
aK:
	B = 0
	if base.B2i32(cZ == B)&base.B2i32(B <= av) != 0 {
		ax = B
		goto p
	}
	c2 = base.AtomicNotify(m, au, int32(0), int32(1))
	ax = B
	goto p
C:
	if bI != 0 {
		goto aL
	}
aM:
	bN = bL << 1 & (z << 29) >> 31 & 2147483647
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ar
	if ar == bK+124 {
		as = bN
		at = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ar-4))) = bO
	as = bN
	at = A
	goto o
aL:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = l0 + 260
	goto aM
aJ:
	*(*int32)(unsafe.Add(a, uint32(at)+80)) = 0
	goto aK
r:
	aH = aG
	goto ak
q:
	aD = l0 + 44
aN:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	c6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aD))), base.Ui32(aE), base.Ui32(aB)))
	if aE != c6 {
		goto aN
	}
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(bR == aF) == aF {
		goto aO
	}
aP:
	E = 0
	if base.B2i32(c4 == E)&base.B2i32(E <= aE) != 0 {
		aG = E
		goto r
	}
	c7 = base.AtomicNotify(m, aD, int32(0), int32(1))
	aG = E
	goto r
D:
	if bR != 0 {
		goto aQ
	}
aR:
	bW = bU << 1 & (C << 29) >> 31 & 2147483647
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aA
	if aA == bT+124 {
		aB = bW
		aC = D
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aA-4))) = bX
	aB = bW
	aC = D
	goto q
aQ:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = l0 + 56
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(aC)+80)) = 0
	goto aP
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	if bZ != 0 {
		aI = bZ
		goto af
	}
	goto y
j:
	aR = aQ
	goto ag
i:
	aN = l0 + 248
aS:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	dj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aN))), base.Ui32(aO), base.Ui32(aL)))
	if aO != dj {
		goto aS
	}
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(b2 == aP) == aP {
		goto aT
	}
aU:
	H = 0
	if base.B2i32(dh == H)&base.B2i32(H <= aO) != 0 {
		aQ = H
		goto j
	}
	dk = base.AtomicNotify(m, aN, int32(0), int32(1))
	aQ = H
	goto j
z:
	if b2 != 0 {
		goto aV
	}
aW:
	b7 = b5 << 1 & (F << 29) >> 31 & 2147483647
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aK
	if aK == b4+124 {
		aL = b7
		aM = G
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aK-4))) = b8
	aL = b7
	aM = G
	goto i
aV:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = l0 + 260
	goto aW
aT:
	*(*int32)(unsafe.Add(a, uint32(aM)+80)) = 0
	goto aU
l:
	a0 = aZ
	goto ah
k:
	aW = l0 + 44
aX:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	do = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aW))), base.Ui32(aX), base.Ui32(aU)))
	if aX != do {
		goto aX
	}
	aY = 0
	if base.B2i32(cc == aY)|base.B2i32(cb == aY) == aY {
		goto aY
	}
aZ:
	K = 0
	if base.B2i32(dm == K)&base.B2i32(K <= aX) != 0 {
		aZ = K
		goto l
	}
	dp = base.AtomicNotify(m, aW, int32(0), int32(1))
	aZ = K
	goto l
A:
	if cb != 0 {
		goto a0
	}
a1:
	cg = ce << 1 & (I << 29) >> 31 & 2147483647
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aT
	if aT == cd+124 {
		aU = cg
		aV = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aT-4))) = ch
	aU = cg
	aV = J
	goto k
a0:
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = l0 + 56
	goto a1
aY:
	*(*int32)(unsafe.Add(a, uint32(aV)+80)) = 0
	goto aZ
O:
	cl = 0
	goto P
R:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto S
J:
	cp = 0
	goto K
M:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aO, O, P, aP, d, Q, R, S, aQ, aR, aS, aT, e, T, U int64
	var V, f, W, X, Y, Z, aa, ab, ac, ad, ae, aU int64
	var af, z, aV, aW, ag, ah, aX, g, ai, aj, ak, al, am, an, aY, A int32
	var h, ao, ap, aZ, i, aq, ar, as, at, au, av, a0, B, j, aw, s int32
	var t, a1, a2, C, ax, a3, k, ay, az, aA, aB, aC, aD, a4, D, l int32
	var aE, E, F, aF, a5, a6, aG, aH, a7, a8, a9, c, n, ba, bb, o int32
	var bc, u, v, G, H, aI, bd, be, aJ, bf, bg, bh, w, x, I, J int32
	var aK, bi, bj, aL, bk, bl, aM, K, aN, y, L int32
	var p, q, r float64
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	af = base.I32_wrap_i64(N)
	if af&1 != 0 {
		goto n
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if aO<<32 != -532575944704 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 390, 0, 3)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	m.StepsLeft = b
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	m.StepsLeft = b
	return 1
n:
	switch int32(uint32(af)>>1)&255 - 100 {
	case 0:
		goto y
	default:
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10, 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	}
	aN = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 402, aN, 3)
	a = m.M
	b = m.StepsLeft
	y = aN
l:
	m.StepsLeft = b
	return y
y:
	c = base.I32_wrap_i64(int64(uint64(N) >> 9))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = ad & -4294967296
	if ae != -498216206336 {
		goto J
	}
	n = base.I32_wrap_i64(ad)
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = *(*int32)(unsafe.Add(a, uint32(bb)))
	if base.B2i32(base.B2i32(o == 25520512)|base.B2i32(o == 25520464) == 0)&base.B2i32(o != 25520488) != 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	u = *(*int32)(unsafe.Add(a, uint32(bc)))
	if u == c {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v != 0 {
		goto K
	}
L:
	H = u
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == H {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aI != 0 {
		H = aI
		goto M
	}
m:
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if aU&7 != 6 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	w = *(*int32)(unsafe.Add(a, uint32(bh)))
	if w == c {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x != 0 {
		goto N
	}
o:
	J = w
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == J {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aK != 0 {
		J = aK
		goto O
	}
d:
	aM = 0
	m.StepsLeft = b - 1
	Fn1071(m, l0, 401, aM)
	a = m.M
	b = m.StepsLeft
	K = aM
p:
	m.StepsLeft = b
	return K
z:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = ab & -4294967296
	if ac != -498216206336 {
		goto P
	}
	aH = base.I32_wrap_i64(ab)
	a7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != 25520464 {
		goto q
	}
	L = aH
	goto k
A:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	aa = Z & -4294967296
	if aa != -498216206336 {
		goto Q
	}
	aF = base.I32_wrap_i64(Z)
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	aG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(aG != 25520488)&base.B2i32(aG != 25520512) != 0 {
		goto r
	}
	L = aF
	goto k
B:
	ax = 0
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = base.I64_rotl(f&-4294967296+541165879296, int64(31))
	if 6 < uint64(W) {
		goto s
	}
	switch base.I32_wrap_i64(W) - 1 {
	case 0:
		l = ax
		goto e
	case 1, 2, 3:
		goto s
	case 4:
		goto R
	case 5:
		goto S
	default:
	}
	ay = base.I32_wrap_i64(f)
	if 0 <= ay-1073741824 {
		goto h
	}
	az = 1
	l = ay<<(uint(az)%32) | az
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	aE = 1
T:
	m.G0 = k + 16
	if aE == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E == 0 {
		goto U
	}
	F = 1
	switch E&(E<<(uint(F)%32)^-1)&3 - F {
	case 0:
		y = F
		goto l
	default:
	case 2:
		goto V
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 398, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	ap = 0
	aZ = m.G0
	i = aZ - 16
	m.G0 = i
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	T = base.I64_rotl(e&-4294967296+541165879296, int64(31))
	if 6 < uint64(T) {
		goto t
	}
	switch base.I32_wrap_i64(T) - 1 {
	case 0:
		j = ap
		goto f
	case 1, 2, 3:
		goto t
	case 4:
		goto W
	case 5:
		goto X
	default:
	}
	aq = base.I32_wrap_i64(e)
	if 0 <= aq-1073741824 {
		goto i
	}
	ar = 1
	j = aq<<(uint(ar)%32) | ar
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	aw = 1
Y:
	m.G0 = i + 16
	if aw == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto Z
	}
	t = 1
	switch s&(s<<(uint(t)%32)^-1)&3 - t {
	case 0:
		y = t
		goto l
	case 1:
		goto aa
	case 2:
		goto ab
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(C == 25520512)|base.B2i32(C == 25520464)|base.B2i32(C == 25520488) != 0 {
		y = t
		goto l
	}
aa:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 397, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
F:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if aT<<32 != -532575944704 {
		goto ac
	}
	goto b
G:
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if aS<<32 != -532575944704 {
		goto ad
	}
	goto b
I:
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if aR<<32 != -532575944704 {
		goto ae
	}
	goto b
H:
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if aQ<<32 != -532575944704 {
		goto af
	}
	goto b
D:
	ah = 0
	aX = m.G0
	g = aX - 16
	m.G0 = g
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	Q = base.I64_rotl(d&-4294967296+541165879296, int64(31))
	if 6 < uint64(Q) {
		goto u
	}
	switch base.I32_wrap_i64(Q) - 1 {
	case 0:
		h = ah
		goto g
	case 1, 2, 3:
		goto u
	case 4:
		goto ag
	case 5:
		goto ah
	default:
	}
	ai = base.I32_wrap_i64(d)
	if 0 <= ai-1073741824 {
		goto j
	}
	aj = 1
	h = ai<<(uint(aj)%32) | aj
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	ao = 1
ai:
	m.G0 = g + 16
	m.StepsLeft = b
	return ao
E:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	P = O & -4294967296
	if P != -498216206336 {
		goto aj
	}
	z = base.I32_wrap_i64(O)
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)))
	if base.B2i32(ag != 25515568)&base.B2i32(ag != 25515592) != 0 {
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(z+16)))
	if aP&7 == 6 {
		L = z
		goto k
	}
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 391, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
aj:
	if P != -532575944704 {
		goto v
	}
	goto b
j:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	A = Fn6850(m, l0, 25517152, 8637760, g)
	a = m.M
	b = m.StepsLeft
	if A == an {
		ao = ah
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1206(m, A, 0, l2)
	a = m.M
	b = m.StepsLeft
	h = A
	goto g
u:
	if 18446743528248705023 < uint64(d) {
		goto j
	}
	p = base.F64_reinterpret_i64(d)
	ak = 0
	R = d & 9223372036854775807
	S = 9218868437227405312
	if base.B2i32(base.F64_ge(p, float64(-2.147483648e+09)) == ak)|(base.B2i32(d == int64(-9223372036854775807-1))|base.B2i32(R == S)|base.B2i32(uint64(S) < uint64(R)))|(base.B2i32(base.F64_le(p, float64(2.147483647e+09)) == ak)|base.F64_ne(p, base.F64_trunc(p))) != 0 {
		goto j
	}
	al = base.I32_trunc_sat_f64_s(p)
	if 0 <= al-1073741824 {
		goto j
	}
	am = 1
	h = al<<(uint(am)%32) | am
	goto g
ag:
	h = base.I32_wrap_i64(d)
	goto g
ah:
	h = base.I32_wrap_i64(d) | 2
	goto g
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 395, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
ae:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 392, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 394, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
ac:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 396, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	a0 = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b - 1
	B = Fn6850(m, l0, 25517152, 8637760, i)
	a = m.M
	b = m.StepsLeft
	if B == av {
		aw = ap
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1206(m, B, 0, l2)
	a = m.M
	b = m.StepsLeft
	j = B
	goto f
t:
	if 18446743528248705023 < uint64(e) {
		goto i
	}
	q = base.F64_reinterpret_i64(e)
	as = 0
	U = e & 9223372036854775807
	V = 9218868437227405312
	if base.B2i32(base.F64_ge(q, float64(-2.147483648e+09)) == as)|(base.B2i32(e == int64(-9223372036854775807-1))|base.B2i32(U == V)|base.B2i32(uint64(V) < uint64(U)))|(base.B2i32(base.F64_le(q, float64(2.147483647e+09)) == as)|base.F64_ne(q, base.F64_trunc(q))) != 0 {
		goto i
	}
	at = base.I32_trunc_sat_f64_s(q)
	if 0 <= at-1073741824 {
		goto i
	}
	au = 1
	j = at<<(uint(au)%32) | au
	goto f
W:
	j = base.I32_wrap_i64(e)
	goto f
X:
	j = base.I32_wrap_i64(e) | 2
	goto f
Z:
	m.StepsLeft = b
	return 1
ab:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aD
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	m.StepsLeft = b - 1
	D = Fn6850(m, l0, 25517152, 8637760, k)
	a = m.M
	b = m.StepsLeft
	if D == aD {
		aE = ax
		goto T
	}
	m.StepsLeft = b - 1
	Fn1206(m, D, 0, l2)
	a = m.M
	b = m.StepsLeft
	l = D
	goto e
s:
	if 18446743528248705023 < uint64(f) {
		goto h
	}
	r = base.F64_reinterpret_i64(f)
	aA = 0
	X = f & 9223372036854775807
	Y = 9218868437227405312
	if base.B2i32(base.F64_ge(r, float64(-2.147483648e+09)) == aA)|(base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(X == Y)|base.B2i32(uint64(Y) < uint64(X)))|(base.B2i32(base.F64_le(r, float64(2.147483647e+09)) == aA)|base.F64_ne(r, base.F64_trunc(r))) != 0 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_s(r)
	if 0 <= aB-1073741824 {
		goto h
	}
	aC = 1
	l = aB<<(uint(aC)%32) | aC
	goto e
R:
	l = base.I32_wrap_i64(f)
	goto e
S:
	l = base.I32_wrap_i64(f) | 2
	goto e
U:
	m.StepsLeft = b
	return 1
V:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 399, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	if aa != -532575944704 {
		goto r
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 400, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	if ac != -532575944704 {
		goto q
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	K = 1
	goto p
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if ae != -532575944704 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	K = 1
	goto p
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if bd != u {
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if be != c {
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bf) <= uint32(aJ) {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v+aJ<<2)+12))
	if bg != G {
		goto m
	}
	goto c
K:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto ak
	}
	goto L
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if bi != w {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if bj != c {
		goto w
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bk) <= uint32(aL) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x+aL<<2)+12))
	if bl == I {
		goto c
	}
	goto d
N:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto al
	}
	goto o
	goto o
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, W, b, q, r, s, t, X, u, Y, v, w, x, y, z, A int32
	var B, C, h, l, Z, n, D, E, F, G, o, aa, i, H, ab, e int32
	var ac, I, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, J, an, K float64
	var ao, L, N, O, P, Q, R, j, ap, aq, ar, as, at, au float64
	var S, T, f, p, U, V, g int64
	k = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(q-8)))
	s = *(*int32)(unsafe.Add(a, uint32(r+24)))
	ac = *(*float64)(unsafe.Add(a, uint32(r+16)))
	t = b + 32
	base.MemoryFill(m, t, k, int32(80))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if X != 0 {
		goto c
	}
	u = 8637704
d:
	m.StepsLeft = c - 1
	Y = Fn7833(m, l0, u, t)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		e = k
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if l1 == 0 {
		goto e
	}
	d = float64(0)
	ag = *(*float64)(unsafe.Add(a, uint32(b)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_sub(d, ag)
	ah = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(d, ah)
	ai = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_sub(d, ai)
	aj = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_sub(d, aj)
	ak = *(*float64)(unsafe.Add(a, uint32(b)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_sub(d, ak)
	al = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_sub(d, al)
	am = *(*float64)(unsafe.Add(a, uint32(b)+56))
	J = base.F64_sub(d, am)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = J
	an = *(*float64)(unsafe.Add(a, uint32(b)+48))
	K = base.F64_sub(d, an)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = K
	ao = *(*float64)(unsafe.Add(a, uint32(b)+40))
	L = base.F64_sub(d, ao)
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = L
	N = base.F64_sub(d, I)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = N
	O = N
	P = J
	Q = K
	R = L
f:
	j = float64(0)
	v = base.F64_ne(Q, j)
	w = base.F64_ne(O, j)
	x = base.F64_ne(R, j)
	y = 0
	if base.B2i32(v|(w|x) == y)&base.F64_eq(P, j) == y {
		goto g
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+64))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+72))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+80))
	as = *(*float64)(unsafe.Add(a, uint32(b)+88))
	at = *(*float64)(unsafe.Add(a, uint32(b)+96))
	au = *(*float64)(unsafe.Add(a, uint32(b)+104))
	m.StepsLeft = c - 1
	Fn7823(m, b+16, ap, aq, ar, as, at, au)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = C + s
	if base.B2i32(C < 0) != base.B2i32(h < s) {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	T = base.I64_trunc_sat_f64_s(ac)
	f = T + S
	l = base.B2i32(S < 0) ^ base.B2i32(f < T)
	if 1000000000 <= h {
		goto i
	}
	if l != 0 {
		goto b
	}
	n = h
	g = f
j:
	D = 0
	if g == 8640000000000 {
		goto k
	}
	E = base.B2i32(g < 8640000000001)
l:
	if E != 0 {
		goto m
	}
	F = D
n:
	if F == 0 {
		goto o
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25536296, 8637760, b+112)
	a = m.M
	c = m.StepsLeft
	if i == o {
		e = o
		goto a
	}
	H = 16
	*(*float64)(unsafe.Add(a, uint32(i+H))) = base.F64_convert_i64_s(g)
	*(*int64)(unsafe.Add(a, uint32(i+24))) = base.I64_extend_i32_u(n) | -541165879296
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(ab-H))) = base.I64_extend_i32_u(i) | -498216206336
	e = 1
a:
	m.G0 = b + 128
	m.StepsLeft = c
	return e
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = q
	goto d
e:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+56))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+48))
	af = *(*float64)(unsafe.Add(a, uint32(b)+40))
	O = I
	P = ad
	Q = ae
	R = af
	goto f
g:
	if v != 0 {
		goto p
	}
	z = 8431063
q:
	if x != 0 {
		goto r
	}
	A = z
s:
	if w != 0 {
		goto t
	}
	B = A
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	m.StepsLeft = c - 1
	Fn11038(m, l0, 732, b, 1)
	a = m.M
	c = m.StepsLeft
	e = k
	goto a
p:
	z = 8442439
	goto q
r:
	A = 8443357
	goto s
t:
	B = 8436308
	goto u
i:
	p = f + 1
	Z = base.B2i32(p < f)
	if l|Z != 0 {
		goto b
	}
	if p < f {
		goto v
	}
	U = p
w:
	if l != 0 {
		goto x
	}
	V = U
y:
	n = h - 1000000000
	g = V
	goto j
v:
	U = 0
	goto w
x:
	V = 1
	goto y
k:
	E = base.B2i32(n == D)
	goto l
m:
	F = base.B2i32(-8640000000000 <= g)
	goto n
o:
	G = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, G, 1)
	a = m.M
	c = m.StepsLeft
	e = G
	goto a
}
func Fn8026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, aV, b, O, P, Q, R, s, S, g, h, i, t, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, u, v, w, x, y, z, ad, ae, af int32
	var ag, ah, ai, aj, ak, aW, al, A, am, j, an, aX, ao, B, ap, k int32
	var aq, aY, ar, C, as, l, at, aZ, au, D, av, n, aw, a0, ax, E int32
	var ay, o, az, a1, aA, F, aB, p, aC, aD int32
	var aE, G, d, aF, c, a2, a3, a4, aG, a5, H, q, I, r, a6, aH int64
	var aI, aJ, aK, a7, aL, aM, aN, aO, J, K, aP, aQ, aR, aS, aT, aU int64
	var a8, a9, L, f, ba, N int64
	e = 0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	switch l3 {
	case 0, 1, 2, 3, 4:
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
	default:
		ad = e
		ae = e
		af = e
		ag = e
		ah = e
		ai = e
		aj = e
	}
p:
	ak = l3 - 5
	if uint32(ak) < 7 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = u
	ae = v
	af = w
	ag = x
	ah = y
	ai = z
	aj = S
	goto p
d:
	u = Z
	v = aa
	w = ab
	x = ac
	y = R
	z = s
	goto b
e:
	Z = Y
	aa = W
	ab = X
	ac = Q
	goto d
f:
	W = U
	X = V
	Y = P
	goto e
g:
	U = T
	V = O
	goto f
o:
	u = e
	v = b + 4
	w = e
	x = e
	y = e
	z = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585968
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	u = e
	v = b + 8
	w = e
	x = e
	y = e
	z = s
	goto b
m:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	Z = e
	aa = b + 12
	ab = e
	ac = t
	goto d
l:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	W = b + 16
	X = e
	Y = i
	goto e
k:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	U = b + 20
	V = h
	goto f
j:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	T = b + 24
	goto g
i:
	T = b + 28
	goto g
q:
	aE = 60
	G = 1000
	d = base.I64_extend_i32_s(aj) + (base.I64_extend_i32_s(ai)+(base.I64_extend_i32_s(ah)+(base.I64_extend_i32_s(ag)+(base.I64_extend_i32_s(ad)+base.I64_extend_i32_s(af)*aE)*aE)*G)*G)*G
	aF = *(*int64)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[69])))
	c = aF * base.I64_extend_i32_u(l2)
	switch l4 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ba = base.I64_div_s(f*c, aF)
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(ba)
	if l3 == 5 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 1000
	am = base.I32_div_s(al, A)
	j = al - am*A
	if j < 0 {
		goto B
	}
	an = j
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = am + aX + j>>31
	B = 1000
	ap = base.I32_div_s(ao, B)
	k = ao - ap*B
	if k < 0 {
		goto D
	}
	aq = k
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = ap + aY + k>>31
	C = 1000
	as = base.I32_div_s(ar, C)
	l = ar - as*C
	if l < 0 {
		goto F
	}
	at = l
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = as + aZ + l>>31
	D = 60
	av = base.I32_div_s(au, D)
	n = au - av*D
	if n < 0 {
		goto H
	}
	aw = n
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aw
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = av + a0 + n>>31
	E = 60
	ay = base.I32_div_s(ax, E)
	o = ax - ay*E
	if o < 0 {
		goto J
	}
	az = o
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = ay + a1 + o>>31
	F = 24
	aB = base.I32_div_s(aA, F)
	p = aA - aB*F
	if p < 0 {
		goto L
	}
	aC = p
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = p>>31 + aB
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_s(aD)
	m.G0 = b + 32
	return
c:
	f = L
	goto a
r:
	a8 = base.I64_rem_s(d, c)
	a9 = base.I64_div_s(d, c)
	L = base.I64_extend_i32_u(base.B2i32(0 < a8)) + a9
	goto c
z:
	if d <= 0 {
		goto O
	}
	J = 1
P:
	K = base.I64_div_s(d, c)
	aP = d - K*c
	aQ = aP >> 63
	aR = (aP ^ aQ - aQ) << 1
	if uint64(c) < uint64(aR) {
		goto Q
	}
	aS = 0
R:
	if c == aR {
		goto S
	}
	aT = 0
T:
	if base.I32_wrap_i64(K)&1 != 0 {
		goto U
	}
	aU = 0
V:
	f = aS + K + aU
	goto a
y:
	a7 = base.I64_div_s(d, c)
	if d <= 0 {
		goto W
	}
	aL = 1
X:
	aM = base.I64_rem_s(d, c)
	aN = aM >> 63
	if uint64(c) < uint64((aM^aN-aN)<<1) {
		goto Y
	}
	aO = 0
Z:
	f = a7 + aO
	goto a
x:
	a6 = base.I64_div_s(d, c)
	if d <= 0 {
		goto aa
	}
	aH = 1
ab:
	aI = base.I64_rem_s(d, c)
	aJ = aI >> 63
	if uint64(c) <= uint64((aI^aJ-aJ)<<1) {
		goto ac
	}
	aK = 0
ad:
	f = a6 + aK
	goto a
w:
	I = base.I64_div_s(d, c)
	r = base.I64_rem_s(d, c)
	if r < 0 {
		goto ae
	}
	if r == 0 {
		L = I
		goto c
	}
	f = I + base.I64_extend_i32_u(base.B2i32(uint64(c) < uint64(r<<1)))
	goto a
v:
	H = base.I64_div_s(d, c)
	q = base.I64_rem_s(d, c)
	if 0 < q {
		goto af
	}
	if 0 <= q {
		L = H
		goto c
	}
	f = H - base.I64_extend_i32_u(base.B2i32(uint64(c) < uint64(0-q<<1)))
	goto a
u:
	a5 = base.I64_div_s(d, c)
	f = a5
	goto a
t:
	a4 = base.I64_div_s(d, c)
	aG = base.I64_rem_s(d, c)
	f = a4 + aG>>63 + base.I64_extend_i32_u(base.B2i32(0 < aG))
	goto a
s:
	a2 = base.I64_div_s(d, c)
	a3 = base.I64_rem_s(d, c)
	f = a2 + a3>>63
	goto a
af:
	f = H + base.I64_extend_i32_u(base.B2i32(uint64(c) <= uint64(q<<1)))
	goto a
ae:
	f = I - base.I64_extend_i32_u(base.B2i32(uint64(c) <= uint64(0-r<<1)))
	goto a
aa:
	aH = -1
	goto ab
ac:
	aK = aH
	goto ad
W:
	aL = -1
	goto X
Y:
	aO = aL
	goto Z
O:
	J = -1
	goto P
Q:
	aS = J
	goto R
S:
	aT = J
	goto T
U:
	aU = aT
	goto V
A:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = aW
	goto N
B:
	an = j + A
	goto C
D:
	aq = k + B
	goto E
F:
	at = l + C
	goto G
H:
	aw = n + D
	goto I
J:
	az = o + E
	goto K
L:
	aC = p + F
	goto M
}
func Fn8276(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var B, b, H, g, j, p, C, u, ac, q, I, D, ad, h, r, J int32
	var v, K, L, k, w, N, O, E, l, P, n, ae, F, x, y, Q int32
	var s, R, S, T, U, i, o, V, af, W, X, t, ag, ah, ai, aj int32
	var Y, z, G, A, Z, aa, d int32
	var e, ab, f int64
	B = 0
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(H+1) <= uint32(b) {
		goto h
	}
	ab = e
i:
	d = 0
	f = ab
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = H
	p = B
	C = B
	u = B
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
	ab = base.I64_extend_i32_u(aa) | base.I64_extend_i32_u(Z)<<32
	goto i
e:
	goto l
d:
	if uint32(i+2) <= uint32(b) {
		j = o
		p = z
		C = G
		u = A
		goto j
	}
	Z = z
	aa = A
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	if ac != 91 {
		Z = p
		aa = u
		goto e
	}
	if uint32(b) <= uint32(j) {
		goto n
	}
	q = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	I = 0
	D = j + 2
	if uint32(b) < uint32(D) {
		h = q
		r = I
		goto f
	}
	if uint32(b) <= uint32(q) {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+g))))
	if ad != 33 {
		h = q
		r = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	h = D
	r = 1
f:
	J = 790
	v = h + 1
	if uint32(b) < uint32(v) {
		d = J
		f = e
		goto a
	}
	if uint32(b) <= uint32(h) {
		goto b
	}
	K = h + g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(L != 95)&base.B2i32(25 < uint32((L-97)&255)) != 0 {
		d = J
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	if uint32(b) < uint32(h+2) {
		l = v
		goto g
	}
	k = v
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(b) <= uint32(k) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k+g))))
	N = 255
	O = 0
	if base.B2i32(base.B2i32(uint32((w-97)&N) < 26)|base.B2i32(uint32((w-48)&N) < 10)|base.B2i32(w == 95) == O)&base.B2i32(w != 45) == O {
		goto p
	}
	l = k
g:
	P = 794
	n = l + 1
	if uint32(b) < uint32(n) {
		d = P
		f = e
		goto a
	}
	if uint32(b) <= uint32(l) {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	if ae != 61 {
		d = P
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	F = 791
	if uint32(b) <= uint32(n) {
		d = F
		f = e
		goto a
	}
	x = l - h
	y = n
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = b - y
	s = 0
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s+(y+g)))))
	S = 255
	if base.B2i32(10 <= uint32((R-48)&S))&base.B2i32(25 < uint32((R&-33-65)&S)) != 0 {
		goto s
	}
	T = s + 1
	if Q != T {
		s = T
		goto r
	}
	U = Q
	i = b
t:
	if U == 0 {
		d = F
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	o = i + 1
	if uint32(b) < uint32(o) {
		goto u
	}
	if uint32(b) <= uint32(i) {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+g))))
	if V != 45 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	if uint32(o) < uint32(b) {
		y = o
		goto q
	}
	d = F
	f = e
	goto a
n:
	d = 792
	f = e
	goto a
p:
	E = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	if uint32(k+2) <= uint32(b) {
		k = E
		goto o
	}
	l = E
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	af = base.B2i32(x == -1)
	W = b - h
	if base.B2i32(af == 0)&base.B2i32(uint32(W) < uint32(x)) != 0 {
		goto m
	}
	if x == -1 {
		goto x
	}
	X = x
y:
	if X != 4 {
		goto c
	}
	if g != 0 {
		goto z
	}
	t = 1
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag != 117 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ah != 45 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if ai != 99 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if aj != 97 {
		goto c
	}
	if p == 0 {
		goto B
	}
	Y = 0
	if (r|C)&1 == Y {
		z = p
		G = Y
		A = u
		goto d
	}
C:
	d = 795
	f = e
	goto a
s:
	U = s
	i = y + s
	goto t
u:
	d = 793
	f = e
	goto a
v:
	if V == 93 {
		goto w
	}
	d = 793
	f = e
	goto a
c:
	if r == 0 {
		z = p
		G = C
		A = u
		goto d
	}
	goto C
x:
	X = W
	goto y
z:
	t = K
	goto A
B:
	z = i - n
	G = r
	A = n
	goto d
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ad, ae, cb, g, af, ag, t, ah, ai, k, u, aj, ak, al, v, h int64
	var am, i, an, ao, ap, aq, ar, as, at, au, cc, av, aw, ax, ay, az int64
	var aA, aB int64
	var cd, b, ce, w, aC, cf, aD, x, aE, cg, ch, ci, aF, cj, ck, f int32
	var aG, y, aH, o, z, cl, A, aI, B, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, C, cm, cn, aR, aS, co, aT, aU, cp, cq, aV, cr, cs, aW, c int32
	var j, aX, aY, aZ, a0, a1, ct, cu, cv, a2, D, a3, a4, cw, cx, cy int32
	var a5, E, a6, cz, cA, cB, cC, a7, F, a8, a9, ba, bb, cD, cE, cF int32
	var bc, G, bd, be, cG, cH, cI, H, bf, cJ, cK, cL, cM, bg, I, bh int32
	var bi, bj, bk, cN, cO, cP, bl, J, bm, bn, cQ, cR, cS, l, bo, cT int32
	var cU, cV, K, bp, cW, cX, cY, cZ, bq, L, p, N, br, bs, bt, c0 int32
	var c1, c2, bu, c3, bv, bw, c4, c5, c6, c7, bx, O, P, q, Q, R int32
	var S, by, T, bz, bA, bB, c8, c9, da, bC, bD, db, bE, bF, dc, bG int32
	var dd, bH, bI, de, df, dg, dh, bJ, e, U, bK, V, bL, W, bM, bN int32
	var di, dj, bO, X, dk, bP, bQ, dl, dm, dn, bR, Y, do, bS, bT, dp int32
	var bU, dq, bV, Z, bW, dr, ds, dt, du, bX, aa, bY, bZ, b0, dv, dw int32
	var b1, ab, b2, b3, dx, dy, dz, dA, ac, b4, dB, dC, dD, dE, n, dF int32
	var b5, b6, dG, b7, dH, dI, dJ, r, dK, dL, s, dM, b8, b9, ca int32
	ad = 0
	cd = m.G0
	b = cd - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25954168
	ce = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 163208757249
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 | 1
	w = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC == 0 {
		g = ad
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(aC+32)))
	if ae&-4294967296 == -541165879296 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	aD = Fn8282(m, l0, l2)
	a = m.M
	d = m.StepsLeft
	if aD == 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	cg = base.I32_div_s(cf, int32(1000000))
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	m.StepsLeft = d - 1
	m.T0[ci].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aE, base.F64_convert_i64_s(base.I64_extend_i32_s(cg)+cb*1000), x, b+16, b+4, b+172)
	a = m.M
	d = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if x < aF {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = base.I64_extend_i32_s(cj+ck) * 1000000
e:
	f = b + 16
	af = 1000000000
	ag = base.I64_div_s(g, af)
	t = g - ag*af
	aG = base.I32_wrap_i64(t)
	if t < 0 {
		goto l
	}
	y = aG
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = aH + y
	if base.B2i32(y < 0) == base.B2i32(o < aH) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	switch dM - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
b:
	m.G0 = b + 176
	m.StepsLeft = d
	return s
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs + aW
	c = b + 52
	j = b + 28
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = base.I32_div_s(aX, int32(10))
	aZ = aY + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ct == aW {
		goto q
	}
	cu = aZ & 255
	*(*uint16)(unsafe.Add(a, uint32(a1+a0<<1))) = uint16(cu)
r:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = 1
	D = cv + a2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	a3 = aX - aY*10 + 48
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cw == a2 {
		goto s
	}
	cx = a3 & 255
	*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))) = uint16(cx)
t:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = 1
	E = cy + a5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cz == a5 {
		goto u
	}
	cB = 58
	*(*uint16)(unsafe.Add(a, uint32(a6+E<<1))) = uint16(cB)
v:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = 1
	F = cC + a7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = base.I32_div_s(a8, int32(10))
	ba = a9 + 48
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cD == a7 {
		goto w
	}
	cE = ba & 255
	*(*uint16)(unsafe.Add(a, uint32(bb+F<<1))) = uint16(cE)
x:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = 1
	G = cF + bc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	bd = a8 - a9*10 + 48
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cG == bc {
		goto y
	}
	cH = bd & 255
	*(*uint16)(unsafe.Add(a, uint32(be+G<<1))) = uint16(cH)
z:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = cI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	if l3&255 == 254 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cJ == 1 {
		goto A
	}
	cL = 58
	*(*uint16)(unsafe.Add(a, uint32(bf+H<<1))) = uint16(cL)
B:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = 1
	I = cM + bg
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = base.I32_div_s(bh, int32(10))
	bj = bi + 48
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cN == bg {
		goto C
	}
	cO = bj & 255
	*(*uint16)(unsafe.Add(a, uint32(bk+I<<1))) = uint16(cO)
D:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = 1
	J = cP + bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	bm = bh - bi*10 + 48
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cQ == bl {
		goto E
	}
	cR = bm & 255
	*(*uint16)(unsafe.Add(a, uint32(bn+J<<1))) = uint16(cR)
F:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = cS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	bo = l3 & 255
	if bo == 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = cT + (cU*1000 + cV*1000000)
	if bo == 255 {
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c4 == 1 {
		goto H
	}
	c6 = 46
	*(*uint16)(unsafe.Add(a, uint32(bw+l<<1))) = uint16(c6)
I:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	P = K
	Q = 100000000
	S = bx
	T = 0
	O = P
	q = Q
	R = S
	by = T
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bz = base.I32_div_s(O, q)
	bA = bz + 48
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c8 == 1 {
		goto K
	}
	c9 = bA & 255
	*(*uint16)(unsafe.Add(a, uint32(bB+R<<1))) = uint16(c9)
L:
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bC = 1
	bD = da + bC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bD
	db = base.I32_div_s(q, int32(10))
	bE = by + bC
	bF = 255
	if uint32(bE&bF) < uint32(l3&bF) {
		P = O - q*bz
		Q = db
		S = bD
		T = bE
		O = P
		q = Q
		R = S
		by = T
		goto J
	}
c:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dd == bG {
		goto M
	}
	e = b + 52
	if g <= 0 {
		goto N
	}
	aw = 1
O:
	ax = 60000000000
	ay = base.I64_div_s(g, ax)
	az = (g - ay*ax) << 1
	aA = az >> 63
	if 59999999999 < uint64(az^aA-aA) {
		goto P
	}
	aB = 0
Q:
	U = base.I32_wrap_i64(aB + ay)
	bK = U >> 31
	V = U ^ bK - bK
	bL = base.I32_div_u_s(V, int32(60))
	if 0 <= U {
		goto R
	}
	W = 45
S:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	di = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if di == 1 {
		goto T
	}
	*(*uint16)(unsafe.Add(a, uint32(bN+bM<<1))) = uint16(W)
U:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = 1
	X = dj + bO
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	dk = base.I32_div_u_s(V, int32(600))
	bP = dk + 48
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dl == bO {
		goto V
	}
	dm = bP & 255
	*(*uint16)(unsafe.Add(a, uint32(bQ+X<<1))) = uint16(dm)
W:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bR = 1
	Y = dn + bR
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	do = base.I32_rem_u_s(bL, int32(10))
	bS = do | 48
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dp == bR {
		goto X
	}
	*(*uint16)(unsafe.Add(a, uint32(bT+Y<<1))) = uint16(bS)
Y:
	bU = V - bL*60
	dq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = 1
	Z = dq + bV
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Z
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dr == bV {
		goto Z
	}
	dt = 58
	*(*uint16)(unsafe.Add(a, uint32(bW+Z<<1))) = uint16(dt)
aa:
	du = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = 1
	aa = du + bX
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	bY = base.I32_div_u_s(bU&255, int32(10))
	bZ = bY | 48
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dv == bX {
		goto ab
	}
	*(*uint16)(unsafe.Add(a, uint32(b0+aa<<1))) = uint16(bZ)
ac:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = 1
	ab = dw + b1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	b2 = bU - bY*10 | 48
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dx == b1 {
		goto ad
	}
	dy = b2 & 255
	*(*uint16)(unsafe.Add(a, uint32(b3+ab<<1))) = uint16(dy)
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dz + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = dA
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if b4 == ac {
		goto ag
	}
	if 1073741823 <= uint32(ac-b4) {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dH == 1 {
		goto ai
	}
	m.StepsLeft = d - 1
	dJ = Fn5138(m, b+52, b7, 0)
	a = m.M
	d = m.StepsLeft
	r = dJ
d:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	s = r
	goto a
aj:
	cr = 84
	*(*uint16)(unsafe.Add(a, uint32(aU+aT<<1))) = uint16(cr)
	goto f
k:
	if aF == 7 {
		goto ak
	}
	aV = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 532, aV, 1)
	a = m.M
	d = m.StepsLeft
	s = aV
	goto a
i:
	g = base.I64_extend32_s(ae) * 60000000000
	goto e
j:
	s = 0
	goto a
al:
	m.StepsLeft = d - 1
	Fn8295(m, b+52, f)
	a = m.M
	d = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cp != 1 {
		goto aj
	}
	cq = 84
	*(*uint8)(unsafe.Add(a, uint32(aT+aU))) = uint8(cq)
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = aG + 1000000000
	goto m
n:
	ah = t>>63 + ag
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	k = ai + ah
	z = base.B2i32(ah < 0) ^ base.B2i32(k < ai)
	if 1000000000 <= o {
		goto am
	}
	if z != 0 {
		goto g
	}
	al = k
	A = o
an:
	aI = 1000000
	B = base.I32_div_s(A, aI)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	aJ = A - B*aI
	aK = 1000
	aL = base.I32_div_s(aJ, aK)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aJ - aL*aK
	v = 1000
	h = base.I64_extend_i32_s(B) + al*v
	am = base.I64_div_s(h, v)
	i = 63
	an = 60
	ao = base.I64_rem_s((h-am*v)>>(uint(i)%64)+am, an)
	aM = 60
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_wrap_i64(ao>>(uint(i)%64))&aM + base.I32_wrap_i64(ao)
	ap = 60000
	aq = base.I64_div_s(h, ap)
	ar = base.I64_rem_s((h-aq*ap)>>(uint(i)%64)+aq, an)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_wrap_i64(ar>>(uint(i)%64))&aM + base.I32_wrap_i64(ar)
	as = 3600000
	at = base.I64_div_s(h, as)
	au = base.I64_rem_s((h-at*as)>>(uint(i)%64)+at, int64(24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(au>>(uint(i)%64))&24 + base.I32_wrap_i64(au)
	cc = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	aN = 3
	aO = base.I32_wrap_i64(cc)<<2 | aN
	aP = 146097
	aQ = base.I32_div_u_s(aO, aP)
	av = base.I64_extend_i32_u(aO-aQ*aP|aN) * 2939745
	C = base.I32_wrap_i64(av)
	cm = base.B2i32(3598247879 < uint32(C))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ*100 + base.I32_wrap_i64(int64(uint64(av)>>32)) + cm - 1468000
	cn = base.I32_div_u_s(C, int32(11758980))
	aR = cn*2141 + 132377
	if 3598247879 < uint32(C) {
		goto ao
	}
	aS = 1
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(aR)>>16) + aS
	co = base.I32_div_u_s(aR&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = co + 1
	goto al
am:
	u = k + 1
	cl = base.B2i32(u < k)
	if z|cl != 0 {
		goto g
	}
	if u < k {
		goto aq
	}
	aj = u
ar:
	if z != 0 {
		goto as
	}
	ak = aj
at:
	al = ak
	A = o - 1000000000
	goto an
aq:
	aj = 0
	goto ar
as:
	ak = 1
	goto at
ao:
	aS = -11
	goto ap
ak:
	m.StepsLeft = d - 1
	Fn6684(m, l0)
	a = m.M
	d = m.StepsLeft
	s = 0
	goto a
q:
	*(*uint8)(unsafe.Add(a, uint32(a0+a1))) = uint8(aZ)
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(D+a4))) = uint8(a3)
	goto t
u:
	cA = 58
	*(*uint8)(unsafe.Add(a, uint32(E+a6))) = uint8(cA)
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(F+bb))) = uint8(ba)
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(G+be))) = uint8(bd)
	goto z
A:
	cK = 58
	*(*uint8)(unsafe.Add(a, uint32(H+bf))) = uint8(cK)
	goto B
C:
	*(*uint8)(unsafe.Add(a, uint32(I+bk))) = uint8(bj)
	goto D
E:
	*(*uint8)(unsafe.Add(a, uint32(J+bn))) = uint8(bm)
	goto F
G:
	if K == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cW == 1 {
		goto au
	}
	cY = 46
	*(*uint16)(unsafe.Add(a, uint32(bp+l<<1))) = uint16(cY)
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	L = K
	p = 100000000
	N = bq
aw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	br = base.I32_div_s(L, p)
	bs = br + 48
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c0 == 1 {
		goto ax
	}
	c1 = bs & 255
	*(*uint16)(unsafe.Add(a, uint32(bt+N<<1))) = uint16(c1)
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	c3 = base.I32_div_s(p, int32(10))
	bv = L - p*br
	if bv != 0 {
		L = bv
		p = c3
		N = bu
		goto aw
	}
	goto c
au:
	cX = 46
	*(*uint8)(unsafe.Add(a, uint32(bp+l))) = uint8(cX)
	goto av
ax:
	*(*uint8)(unsafe.Add(a, uint32(N+bt))) = uint8(bs)
	goto ay
H:
	c5 = 46
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(c5)
	goto I
K:
	*(*uint8)(unsafe.Add(a, uint32(R+bB))) = uint8(bA)
	goto L
M:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	de = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if de == 1 {
		goto az
	}
	dg = 90
	*(*uint16)(unsafe.Add(a, uint32(bI+bH<<1))) = uint16(dg)
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = dh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	ac = bJ
	goto af
az:
	df = 90
	*(*uint8)(unsafe.Add(a, uint32(bH+bI))) = uint8(df)
	goto aA
N:
	aw = 4294967295
	goto O
P:
	aB = aw
	goto Q
R:
	W = 43
	goto S
T:
	*(*uint8)(unsafe.Add(a, uint32(bM+bN))) = uint8(W)
	goto U
V:
	*(*uint8)(unsafe.Add(a, uint32(X+bQ))) = uint8(bP)
	goto W
X:
	*(*uint8)(unsafe.Add(a, uint32(Y+bT))) = uint8(bS)
	goto Y
Z:
	ds = 58
	*(*uint8)(unsafe.Add(a, uint32(bW+Z))) = uint8(ds)
	goto aa
ab:
	*(*uint8)(unsafe.Add(a, uint32(aa+b0))) = uint8(bZ)
	goto ac
ad:
	*(*uint8)(unsafe.Add(a, uint32(b3+ab))) = uint8(b2)
	goto ae
ag:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+112))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[24])))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+448))
	r = dE
	goto d
ah:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = *(*int32)(unsafe.Add(a, uint32(n)+160))
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = dF + b5
	b6 = 0
	m.StepsLeft = d - 1
	Fn11038(m, n, 129, b6, b5)
	a = m.M
	d = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(n)+160))
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = dG - 1
	r = b6
	goto d
ai:
	m.StepsLeft = d - 1
	dI = Fn5137(m, b+52, b7, 0)
	a = m.M
	d = m.StepsLeft
	r = dI
	goto d
h:
	m.StepsLeft = d - 1
	Fn1062(m, ca)
	a = m.M
	d = m.StepsLeft
	goto b
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b9 == w {
		goto b
	}
	ca = b9
	goto h
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b8 != w {
		ca = b8
		goto h
	}
	goto b
	goto b
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, d, c, ct, Z, be, cu, ag, bf, ah, cv, Q, ai, bg, aj, bh int32
	var cw, bi, bj, R, ak, i, D, al, n, cx, bk, bl, cy, o, am, S int32
	var bm, cz, bn, cA, cB, an, cC, cD, cE, cF, cG, bo, bp, cH, cI, cJ int32
	var cK, bq, cL, cM, br, bs, ao, bt, C, cN, aa, T, cO, p, q, bu int32
	var bv, e, cP, y, bw, bx, cQ, E, ap, ab, F, aq, ar, as, cR, cS int32
	var by, bz, at, au, av, cT, cU, bA, bB, aw, ax, bC, cV, cW, cX, cY int32
	var cZ, j, c0, U, G, ay, r, c1, bD, bE, c2, s, az, V, bF, c3 int32
	var bG, c4, c5, aA, c6, c7, c8, c9, da, bH, bI, db, dc, dd, de, bJ int32
	var df, dg, f, dh, z, bK, bL, di, H, aB, ac, I, aC, aD, aE, dj int32
	var dk, bM, bN, aF, aG, aH, dl, dm, bO, bP, aI, aJ, bQ, dn, do, dp int32
	var dq, dr, k, J, aK, t, ds, bR, bS, dt, u, aL, W, bT, du, bU int32
	var dv, dw, aM, dx, dy, dz, dA, dB, bV, bW, dC, dD, dE, dF, bX, dG int32
	var dH, bY, bZ, dI, b0, g, dJ, A, b1, b2, dK, K, aN, ad, L, aO int32
	var aP, aQ, dL, dM, b3, b4, aR, aS, aT, dN, dO, b5, b6, aU, aV, b7 int32
	var dP, dQ, dR, dS, dT, b8, h, dU, B, b9, ca, dV, N, aW, ae, O int32
	var aX, aY, aZ, dW, dX, cb, cc, a0, a1, a2, dY, dZ, cd, ce, a3, a4 int32
	var cf, d0, d1, d2, d3, l, af, P, a5, v, d4, cg, ch, d5, w, a6 int32
	var X, ci, d6, cj, d7, d8, a7, d9, ea, eb, ec, ed, ck, cl, ee, ef int32
	var eg, eh, cm, ei, ej, ek, a8, cn, el, x, co, em, a9, cp, ba, en int32
	var Y, bb, cq, bc, cr, eo, ep, eq, er, cs int32
	var es int64
	_, _, _, _, _, _, _, _, _ = cC, cF, c6, c9, dx, dA, d9, ec, eq
	bd = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	if l3|(l1|l2) == bd {
		goto W
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	if l1 == bi {
		goto X
	}
	m.StepsLeft = b - 1
	R = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if 357913941 < uint32(R) {
		goto e
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -51
	i = d + -60
	D = d + -4
	al = m.G0
	n = al + -64
	m.G0 = n
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if ak < cx {
		goto a
	}
	bk = 0
	if l1|base.B2i32(R == bk) != 0 {
		goto Y
	}
	bl = bk
Z:
	if bl == 0 {
		goto aa
	}
	if R < 0 {
		goto ab
	}
	o = R
ac:
	if o <= 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+52))
	bm = am + S
	if bm == l1 {
		goto ad
	}
	if base.B2i32(uint32(l1) < uint32(am))|base.B2i32(uint32(bm) <= uint32(l1)) != 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if o < cB-S {
		goto n
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = al + -47
	m.StepsLeft = b - 1
	cC = Fn8440(m, al+-56, l1, o, D)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+60))
	m.StepsLeft = b - 1
	cF = Fn8440(m, i, cD, cE, D)
	a = m.M
	b = m.StepsLeft
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cG == an {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bo == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = n - -64
ae:
	br = 0
	if l2 != 0 {
		goto af
	}
	ao = br
ag:
	if l3 == 0 {
		goto ah
	}
	bt = l3 - 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = bt + 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cN == 95 {
		bt = C
		goto ai
	}
	m.StepsLeft = b - 1
	aa = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	if 357913941 < uint32(aa) {
		goto f
	}
	if uint32(aa) < 2 {
		p = C
		q = aa
		goto g
	}
	T = aa
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(C+T-1))))
	if cO != 95 {
		p = C
		q = T
		goto g
	}
	if 2 < T {
		T = T - 1
		goto aj
	}
	p = C
	q = 1
g:
	if l4 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bu = Fn1018(m, l4)
	a = m.M
	b = m.StepsLeft
	if 357913941 < uint32(bu) {
		goto f
	}
	bv = bu
al:
	if q|ao == 0 {
		goto o
	}
	e = d + -60
	cP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	y = cP + 2
	bw = 0
	bx = d + -4
	cQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if bw < cQ {
		aw = bw
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y <= E {
		aw = 1
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ab = ap + 1
	F = y + E
	if base.B2i32(F <= y)|base.B2i32(F <= 0) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aq = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto p
	}
	if ap < 0 {
		goto q
	}
	if ab < E {
		goto am
	}
	ar = E
an:
	if ar < F {
		goto ao
	}
	as = F
ap:
	if as == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, aq, cR, as)
q:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cS == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if by == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
r:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ax = bz
s:
	if ax == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bC + 1
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = 95
	*(*uint8)(unsafe.Add(a, uint32(bC+cV))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cX+cY))) = uint8(cZ)
o:
	if ao != 0 {
		goto aq
	}
ar:
	if q != 0 {
		goto as
	}
at:
	if bv != 0 {
		goto au
	}
av:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < ek {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = 0
	el = m.G0
	x = el - 32
	m.G0 = x
	if a8 == cn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a8
	m.StepsLeft = b - 1
	ep = Fn1018(m, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ep
	es = *(*int64)(unsafe.Add(a, uint32(x)+20))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = es
	m.StepsLeft = b - 1
	eq = Fn8479(m, l0, x+8, cn)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = x + 32
f:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if er == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cs == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return l0
W:
	ct = m.G0
	Z = ct - 32
	m.G0 = Z
	be = *(*int32)(unsafe.Add(a, _consts[70]))
	if be == 0 {
		goto ax
	}
	ag = be
ay:
	if l0 == ag {
		goto az
	}
	bf = 4
	ah = l0 + bf
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cv != 2 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bg = 0
	if base.B2i32(ai == bg)|base.B2i32(ai == 25542640) == bg {
		goto aA
	}
aB:
	aj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bh = 0
	if base.B2i32(aj == bh)|base.B2i32(aj == 25542640) == bh {
		goto aC
	}
aD:
	if Q == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
i:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cw)
	m.StepsLeft = b - 1
	Fn8478(m, ah, ag+bf)
	a = m.M
	b = m.StepsLeft
az:
	m.G0 = Z + 32
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 0
	m.StepsLeft = b - 1
	cu = Fn8475(m, Z+28)
	a = m.M
	b = m.StepsLeft
	ag = cu
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto aD
X:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -51
	goto ae
Y:
	bl = base.B2i32(-1 <= R)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	goto a
ab:
	m.StepsLeft = b - 1
	cy = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	o = cy
	goto ac
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(cz-S <= o) {
		bn = o + S
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = bn
		cA = 0
		*(*uint8)(unsafe.Add(a, uint32(bn+am))) = uint8(cA)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 5
	goto a
n:
	bp = 0
	m.StepsLeft = b - 1
	cH = Fn8438(m, i, o+S+1, bp, D)
	a = m.M
	b = m.StepsLeft
	if cH == bp {
		goto a
	}
	if o != 0 {
		goto aE
	}
aF:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+52))
	bq = cK + o
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = bq
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(cL+bq))) = uint8(cM)
	goto a
aE:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, cI+cJ, l1, o)
	goto aF
af:
	m.StepsLeft = b - 1
	bs = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	if 357913941 < uint32(bs) {
		goto f
	}
	ao = bs
	goto ag
ah:
	p = br
	q = 0
	goto g
ak:
	bv = 0
	goto al
h:
	ax = aw
	goto s
p:
	if y <= 0 {
		goto u
	}
	m.StepsLeft = b - 1
	at = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto u
	}
	if ap < 0 {
		goto v
	}
	if ab < E {
		goto aG
	}
	au = E
aH:
	if au < y {
		goto aI
	}
	av = y
aJ:
	if av == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, at, cT, av)
v:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cU == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
w:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	ax = bB
	goto s
am:
	ar = ab
	goto an
ao:
	as = ar
	goto ap
u:
	*(*int32)(unsafe.Add(a, uint32(bx))) = 7
	aw = 0
	goto h
aG:
	au = ab
	goto aH
aI:
	av = au
	goto aJ
aq:
	j = d + -60
	if l2 != 0 {
		goto aK
	}
	U = 0
aL:
	G = d + -4
	ay = m.G0
	r = ay + -64
	m.G0 = r
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < c1 {
		goto b
	}
	bD = 0
	if l2|base.B2i32(U == bD) != 0 {
		goto aM
	}
	bE = bD
aN:
	if bE == 0 {
		goto aO
	}
	if U < 0 {
		goto aP
	}
	s = U
aQ:
	if s <= 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+52))
	bF = az + V
	if bF == l2 {
		goto aR
	}
	if base.B2i32(uint32(l2) < uint32(az))|base.B2i32(uint32(bF) <= uint32(l2)) != 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if s < c5-V {
		goto x
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ay + -47
	m.StepsLeft = b - 1
	c6 = Fn8440(m, ay+-56, l2, s, G)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	m.StepsLeft = b - 1
	c9 = Fn8440(m, j, c7, c8, G)
	a = m.M
	b = m.StepsLeft
	da = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if da == aA {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bH == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = r - -64
	goto ar
aK:
	m.StepsLeft = b - 1
	c0 = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	U = c0
	goto aL
aM:
	bE = base.B2i32(-1 <= U)
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto b
aP:
	m.StepsLeft = b - 1
	c2 = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	s = c2
	goto aQ
aR:
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(c3-V <= s) {
		bG = s + V
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = bG
		c4 = 0
		*(*uint8)(unsafe.Add(a, uint32(bG+az))) = uint8(c4)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 5
	goto b
x:
	bI = 0
	m.StepsLeft = b - 1
	db = Fn8438(m, j, s+V+1, bI, G)
	a = m.M
	b = m.StepsLeft
	if db == bI {
		goto b
	}
	if s != 0 {
		goto aS
	}
aT:
	de = *(*int32)(unsafe.Add(a, uint32(j)+52))
	bJ = de + s
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = bJ
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(df+bJ))) = uint8(dg)
	goto b
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, dc+dd, l2, s)
	goto aT
as:
	f = d + -60
	dh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = dh + 2
	bK = 0
	bL = d + -4
	di = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bK < di {
		aI = bK
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z <= H {
		aI = 1
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ac = aB + 1
	I = z + H
	if base.B2i32(I <= z)|base.B2i32(I <= 0) != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aC = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto y
	}
	if aB < 0 {
		goto z
	}
	if ac < H {
		goto aU
	}
	aD = H
aV:
	if aD < I {
		goto aW
	}
	aE = I
aX:
	if aE == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, aC, dj, aE)
z:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dk == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
A:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	aJ = bN
B:
	if aJ != 0 {
		goto aY
	}
aZ:
	k = d + -60
	J = d + -4
	aK = m.G0
	t = aK + -64
	m.G0 = t
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	if 0 < ds {
		goto c
	}
	bR = 0
	if p|base.B2i32(q == bR) != 0 {
		goto a0
	}
	bS = bR
a1:
	if bS == 0 {
		goto a2
	}
	if q < 0 {
		goto a3
	}
	u = q
a4:
	if u <= 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bT = aL + W
	if bT == p {
		goto a5
	}
	if base.B2i32(uint32(p) < uint32(aL))|base.B2i32(uint32(bT) <= uint32(p)) != 0 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if u < dw-W {
		goto C
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aK + -47
	m.StepsLeft = b - 1
	dx = Fn8440(m, aK+-56, p, u, J)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+60))
	m.StepsLeft = b - 1
	dA = Fn8440(m, k, dy, dz, J)
	a = m.M
	b = m.StepsLeft
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if dB == aM {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bV == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = t - -64
	goto at
j:
	aJ = aI
	goto B
y:
	if z <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aF = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto D
	}
	if aB < 0 {
		goto E
	}
	if ac < H {
		goto a6
	}
	aG = H
a7:
	if aG < z {
		goto a8
	}
	aH = z
a9:
	if aH == 0 {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, aF, dl, aH)
E:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dm == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if bO == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
F:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	aJ = bP
	goto B
aU:
	aD = ac
	goto aV
aW:
	aE = aD
	goto aX
D:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 7
	aI = 0
	goto j
a6:
	aG = ac
	goto a7
a8:
	aH = aG
	goto a9
aY:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bQ + 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = 95
	*(*uint8)(unsafe.Add(a, uint32(bQ+dn))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(dp+dq))) = uint8(dr)
	goto aZ
a0:
	bS = base.B2i32(-1 <= q)
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto c
a3:
	m.StepsLeft = b - 1
	dt = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	u = dt
	goto a4
a5:
	du = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(du-W <= u) {
		bU = u + W
		*(*int32)(unsafe.Add(a, uint32(k)+52)) = bU
		dv = 0
		*(*uint8)(unsafe.Add(a, uint32(bU+aL))) = uint8(dv)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 5
	goto c
C:
	bW = 0
	m.StepsLeft = b - 1
	dC = Fn8438(m, k, u+W+1, bW, J)
	a = m.M
	b = m.StepsLeft
	if dC == bW {
		goto c
	}
	if u != 0 {
		goto ba
	}
bb:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bX = dF + u
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bX
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(dG+bX))) = uint8(dH)
	goto c
ba:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+52))
	base.MemoryCopy(m, dD+dE, p, u)
	goto bb
au:
	bY = 61
	m.StepsLeft = b - 1
	bZ = Fn1014(m, l4, bY)
	a = m.M
	b = m.StepsLeft
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if dI == bY {
		goto bc
	}
	b0 = 0
bd:
	if b0 != 0 {
		goto be
	}
	g = d + -60
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = dJ + 2
	b1 = 0
	b2 = d + -4
	dK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b1 < dK {
		aU = b1
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A <= K {
		aU = 1
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ad = aN + 1
	L = A + K
	if base.B2i32(L <= A)|base.B2i32(L <= 0) != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aO = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto G
	}
	if aN < 0 {
		goto H
	}
	if ad < K {
		goto bf
	}
	aP = K
bg:
	if aP < L {
		goto bh
	}
	aQ = L
bi:
	if aQ == 0 {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, aO, dL, aQ)
H:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dM == 0 {
		goto I
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
I:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	aV = b4
J:
	if aV != 0 {
		goto bj
	}
bk:
	if q != 0 {
		goto K
	}
	b8 = 95
bl:
	h = d + -60
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = dU + 2
	b9 = 0
	ca = d + -4
	dV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if b9 < dV {
		a3 = b9
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if B <= N {
		a3 = 1
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ae = aW + 1
	O = B + N
	if base.B2i32(O <= B)|base.B2i32(O <= 0) != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aX = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto L
	}
	if aW < 0 {
		goto M
	}
	if ae < N {
		goto bm
	}
	aY = N
bn:
	if aY < O {
		goto bo
	}
	aZ = O
bp:
	if aZ == 0 {
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, aX, dW, aZ)
M:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dX == 0 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
N:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	a4 = cc
O:
	if a4 == 0 {
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cf + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(cf+d0))) = uint8(b8)
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d1+d2))) = uint8(d3)
K:
	l = d + -60
	m.StepsLeft = b - 1
	af = Fn1018(m, l4)
	a = m.M
	b = m.StepsLeft
	P = d + -4
	a5 = m.G0
	v = a5 + -64
	m.G0 = v
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 0 < d4 {
		goto d
	}
	cg = 0
	if l4|base.B2i32(af == cg) != 0 {
		goto bq
	}
	ch = cg
br:
	if ch == 0 {
		goto bs
	}
	if af < 0 {
		goto bt
	}
	w = af
bu:
	if w <= 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+52))
	ci = a6 + X
	if ci == l4 {
		goto bv
	}
	if base.B2i32(uint32(l4) < uint32(a6))|base.B2i32(uint32(ci) <= uint32(l4)) != 0 {
		goto P
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w < d8-X {
		goto P
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a5 + -47
	m.StepsLeft = b - 1
	d9 = Fn8440(m, a5+-56, l4, w, P)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	ec = Fn8440(m, l, ea, eb, P)
	a = m.M
	b = m.StepsLeft
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ed == a7 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ck == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = v - -64
	goto av
bc:
	b0 = bZ
	goto bd
be:
	b8 = 64
	goto bl
k:
	aV = aU
	goto J
G:
	if A <= 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aR = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto Q
	}
	if aN < 0 {
		goto R
	}
	if ad < K {
		goto bw
	}
	aS = K
bx:
	if aS < A {
		goto by
	}
	aT = A
bz:
	if aT == 0 {
		goto R
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, aR, dN, aT)
R:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dO == 0 {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b5 == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
S:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	aV = b6
	goto J
bf:
	aP = ad
	goto bg
bh:
	aQ = aP
	goto bi
Q:
	*(*int32)(unsafe.Add(a, uint32(b2))) = 7
	aU = 0
	goto k
bw:
	aS = ad
	goto bx
by:
	aT = aS
	goto bz
bj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b7 + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = 95
	*(*uint8)(unsafe.Add(a, uint32(b7+dP))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(dR+dS))) = uint8(dT)
	goto bk
l:
	a4 = a3
	goto O
L:
	if B <= 0 {
		goto T
	}
	m.StepsLeft = b - 1
	a0 = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto T
	}
	if aW < 0 {
		goto U
	}
	if ae < N {
		goto bA
	}
	a1 = N
bB:
	if a1 < B {
		goto bC
	}
	a2 = B
bD:
	if a2 == 0 {
		goto U
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, a0, dY, a2)
U:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dZ == 0 {
		goto V
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
V:
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	a4 = ce
	goto O
bm:
	aY = ae
	goto bn
bo:
	aZ = aY
	goto bp
T:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 7
	a3 = 0
	goto l
bA:
	a1 = ae
	goto bB
bC:
	a2 = a1
	goto bD
bq:
	ch = base.B2i32(-1 <= af)
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	goto d
bt:
	m.StepsLeft = b - 1
	d5 = Fn1018(m, l4)
	a = m.M
	b = m.StepsLeft
	w = d5
	goto bu
bv:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(d6-X <= w) {
		cj = w + X
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = cj
		d7 = 0
		*(*uint8)(unsafe.Add(a, uint32(cj+a6))) = uint8(d7)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 5
	goto d
P:
	cl = 0
	m.StepsLeft = b - 1
	ee = Fn8438(m, l, w+X+1, cl, P)
	a = m.M
	b = m.StepsLeft
	if ee == cl {
		goto d
	}
	if w != 0 {
		goto bE
	}
bF:
	eh = *(*int32)(unsafe.Add(a, uint32(l)+52))
	cm = eh + w
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = cm
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(ei+cm))) = uint8(ej)
	goto d
bE:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	eg = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, ef+eg, l4, w)
	goto bF
aw:
	co = *(*int32)(unsafe.Add(a, _consts[70]))
	if co == 0 {
		goto bG
	}
	a9 = co
bH:
	if l0 == a9 {
		goto t
	}
	cp = 4
	ba = l0 + cp
	en = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if en != 2 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cq = 0
	if base.B2i32(bb == cq)|base.B2i32(bb == 25542640) == cq {
		goto bI
	}
bJ:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cr = 0
	if base.B2i32(bc == cr)|base.B2i32(bc == 25542640) == cr {
		goto bK
	}
bL:
	if Y == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
m:
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(eo)
	m.StepsLeft = b - 1
	Fn8478(m, ba, a9+cp)
	a = m.M
	b = m.StepsLeft
	goto t
bG:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	m.StepsLeft = b - 1
	em = Fn8475(m, x+28)
	a = m.M
	b = m.StepsLeft
	a9 = em
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto bL
}
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, c, ab, A, B, ac, l, ad, ae, C, D, w, E, n, F int32
	var G, af, H, ag, I, o, ah, J, p, ai, K, q, aj, L, k, ak int32
	var e, d, N, al, g, am, x, O, P, Q, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, h, f, az, R, S, aA, T, aB, y, r int32
	var aC, i, U, s, aD, V, z, W, t, X, Y, aE, aF, j, aG, Z int32
	var u int32
	var aH int64
	v = 0
	aa = m.G0
	c = aa - 96
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v < ab {
		u = v
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	if l1 == A {
		goto h
	}
	n = l1
	F = v
	G = 1
i:
	m.StepsLeft = b - 1
	af = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 29
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	if G != 0 {
		goto j
	}
	I = F
k:
	if 0 < I {
		goto l
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(o) <= 127 {
		goto m
	}
n:
	J = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(J)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(p) <= 127 {
		goto p
	}
q:
	K = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(K)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(q) <= 127 {
		goto s
	}
t:
	L = 0
u:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = c + 76
	m.StepsLeft = b - 1
	d = Fn8848(m, k, 8453086, ak, k, e)
	a = m.M
	b = m.StepsLeft
	N = 25796272
	al = m.G0
	g = al - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	if e == k {
		h = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < am {
		h = d
		goto a
	}
	if d == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(x&-268435456 != 536870912)&base.B2i32(x&-536870912 != 1073741824) == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	h = d
a:
	m.G0 = g + 16
	m.StepsLeft = b - 1
	f = Fn8850(m, h, c+88, h, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	az = Fn8849(m, f, l2, l3, e)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if R <= 0 {
		y = R
		r = az
		goto f
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = S
	m.StepsLeft = b - 1
	aA = Fn8849(m, f, 8461218, l3, e)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if T <= S {
		y = T
		r = aA
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn8566(m, l0, n, 1, l3, l4)
	a = m.M
	b = m.StepsLeft
	i = aB
d:
	if f == 0 {
		j = i
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != 0 {
		goto x
	}
y:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = 0
	if base.B2i32(z == W)|base.B2i32(z == 25542640) == W {
		goto z
	}
A:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 0
	if base.B2i32(t == 25542640)|base.B2i32(t == X)|base.B2i32(t == f+20) == X {
		goto B
	}
C:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	aE = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(aE != 19700503) != 0 {
		j = i
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if aF != 19641227 {
		j = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	j = i
b:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aG == 0 {
		u = j
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == 25542640 {
		u = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	u = j
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return u
h:
	B = *(*int32)(unsafe.Add(a, _consts[70]))
	if B == 0 {
		goto D
	}
	l = B
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	switch ad {
	case 0:
		w = 8637602
		goto e
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	ac = Fn8475(m, c+20)
	a = m.M
	b = m.StepsLeft
	l = ac
	goto E
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+76))
	n = w
	F = E
	G = base.B2i32(E <= 0)
	goto i
F:
	w = l + 19
	goto e
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+28))
	C = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if C != 0 {
		goto H
	}
	D = 8637602
I:
	w = D
	goto e
H:
	D = C
	goto I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n
	aH = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aH
	m.StepsLeft = b - 1
	Fn8640(m, c+8, c+80, 0, c+76)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)+76))
	I = ag
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = 0
	goto b
m:
	ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(ah)>>(uint(o)%32))&1 != 0 {
		J = o
		goto o
	}
	goto n
p:
	ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(ai)>>(uint(p)%32))&1 != 0 {
		K = p
		goto r
	}
	goto q
s:
	aj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(aj)>>(uint(q)%32))&1 != 0 {
		L = q
		goto u
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	h = d
	goto a
w:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = g + 8
	m.StepsLeft = b - 1
	Q = Fn8891(m, O+20, x, g+4, P)
	a = m.M
	b = m.StepsLeft
	if Q == -1 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	ay = Fn8846(m, O, Q, av, -1, aw, ax, 0, d, e)
	a = m.M
	b = m.StepsLeft
	h = ay
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	h = d
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if an == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ao = Fn8856(m, d, P, g+12, e)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ap {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	at = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	au = Fn8846(m, ao, aq, ar, -1, as, at, 0, d, e)
	a = m.M
	b = m.StepsLeft
	h = au
	goto a
f:
	switch y + 128 {
	case 0:
		goto K
	case 1:
	default:
		i = r
		goto d
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	i = r
	goto d
K:
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aC == -127 {
		i = r
		goto d
	}
	goto L
x:
	s = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+64))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = aD - 1
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if V != 0 {
		s = V
		goto M
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, N, d, O, b, P, Q, R, S, h, T, U, z, l, V, n int32
	var W, e, o, p, A, B, q, r, s, X, Y, Z, C, aa, D, ab int32
	var E, ac, F, t, G, ad, i, u, ae, v, w, H, f, I, j, af int32
	var J, K, L, k int32
	var x, y int64
	g = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25808856
	O = m.G0
	b = O - 112
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Q|R != 0 {
		goto g
	}
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25837860
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = y
	m.StepsLeft = c - 1
	Fn8730(m, l0, b+28, h, b+48, 1, b+8, h, l2)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < T {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	l = base.I32_extend16_s(z)
	if z&17 != 0 {
		n = 0
		goto d
	}
	if l&2 != 0 {
		n = b + 54
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l < 0 {
		goto i
	}
	e = l >> 5
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o != 0 {
		goto k
	}
l:
	p = e << 1
	A = p + 2
	if A == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	q = Fn1061(m, A)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	if q == 0 {
		goto b
	}
	r = q
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	s = 0
	if base.B2i32(p == s)|base.B2i32(e <= s) == s {
		goto o
	}
p:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(r+e<<1))) = uint16(X)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25837860
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if Y&4 == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = Z - 4
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aa - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = ab - 4
	if E == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 112
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		goto e
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	t = base.I32_extend16_s(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F&17 != 0 {
		i = g
		goto f
	}
	if t&2 != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = ad
f:
	u = i + G<<1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto r
	}
	v = t >> 5
s:
	w = v - G
	if w <= 0 {
		k = u
		goto c
	}
	H = 1
	f = u
	I = w + H
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(j) <= 255 {
		goto u
	}
	J = 65535
	if base.B2i32(uint32((j-8234)&J) < 65508)|base.B2i32(uint32((j-8208)&J) < 24) != 0 {
		k = f
		goto c
	}
v:
	K = 1
	L = I - K
	if K < L {
		f = f + 2
		I = L
		goto t
	}
	k = u + w<<(uint(H)%32)
c:
	if (k-i)>>1 == v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 30
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65538
	goto b
i:
	e = W
	goto j
k:
	if o != 25542640 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto l
w:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto x
m:
	B = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	r = B
	goto n
o:
	base.MemoryCopy(m, r, n, p)
	goto p
q:
	i = l1 + 6
	goto f
r:
	v = ae
	goto s
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))))
	if af&4 != 0 {
		goto v
	}
	k = f
	goto c
}
func Fn8863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, af, e, ag, I, ah, k, c, ai, J, aj, K, L, ak, al, i int32
	var t, N, am, an, d, j, O, u, ao, P, ap, aq, ar, as, v, at int32
	var f, g, l, au, Q, R, S, T, n, o, U, p, av, V, q, aw int32
	var W, w, X, x, Y, y, z, A, r, Z, B, C, ax, s, aa, ay int32
	var D, ab, az, aA, E, ac, ad, ae, aB, F, aC, aD, aE, aF, G, aG int32
	var h int32
	H = 0
	af = m.G0
	e = af - 16
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < ag {
		h = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ah != 0 {
		goto c
	}
	k = 1
	c = I
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ai != 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8409886
	J = c + 20
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = e + 8
	L = e + 12
	m.StepsLeft = b - 1
	ak = Fn8891(m, J, aj, K, L)
	a = m.M
	b = m.StepsLeft
	if ak != -1 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8412177
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	i = Fn8891(m, J, al, K, L)
	a = m.M
	b = m.StepsLeft
	if i == -1 {
		s = c
		goto d
	}
	if i&-268435456 == 1610612736 {
		goto g
	}
	if 268435455 < uint32(i) {
		s = c
		goto d
	}
	if i != 0 {
		goto h
	}
	v = 25856192
i:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	f = at
	g = v + 4
b:
	if 155 < uint32(f-1) {
		s = c
		goto d
	}
	if f&1 != 0 {
		goto j
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(l) <= 127 {
		goto k
	}
l:
	Q = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Q)
	R = g + 2
	S = f
	T = l1 + k
n:
	if f != 0 {
		goto o
	}
p:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(x == 0)|base.B2i32(x != Y) != 0 {
		B = x
		C = Y
		goto e
	}
	y = l1 + 1
	z = 8409832
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if r == 0 {
		B = r
		C = A
		goto e
	}
	Z = 1
	if r == A {
		y = y + Z
		z = z + Z
		goto q
	}
	B = r
	C = A
e:
	if B-C == 0 {
		h = k
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = ax
d:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	D = Fn8862(m, l1, ay, e+12)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa < ab {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	m.StepsLeft = b - 1
	aA = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	E = aA + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 0
	if E == ac {
		F = ac
		goto t
	}
	ad = E - 1
	ae = ad + l1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aB != 95 {
		E = ad
		goto s
	}
	F = ae
t:
	if F != 0 {
		goto u
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aE == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn1023(m, 8475972, l1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto c
	}
	G = D
v:
	aG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aG == 0 {
		c = G
		goto f
	}
	h = k
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
c:
	h = 1
	goto a
g:
	t = i & 268435455
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if t < N {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = an + (t-N)<<1
x:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j&64512 != 56320 {
		goto y
	}
	if uint32(j) <= 57326 {
		goto z
	}
	if uint32(j) <= 57342 {
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	f = aq | ar<<16
	g = d + 6
	goto b
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = am + t<<1
	goto x
y:
	if j != 0 {
		goto B
	}
	P = d
C:
	f = (P - d) >> 1
	g = d
	goto b
B:
	O = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = O + 2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		O = u
		goto D
	}
	P = u
	goto C
z:
	f = j & 1023
	g = d + 2
	goto b
A:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	f = ap | j<<16 + 537985024
	g = d + 4
	goto b
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = as + i<<2
	goto i
j:
	R = g
	S = f + 1
	T = l1
	goto n
k:
	au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(au)>>(uint(l)%32))&1 != 0 {
		Q = l
		goto m
	}
	goto l
o:
	n = T
	o = R
	U = S + 2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(p) <= 127 {
		goto F
	}
G:
	V = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if uint32(q) <= 127 {
		goto I
	}
J:
	W = 0
K:
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(W)
	w = 2
	X = U - w
	if w < X {
		n = n + w
		o = o + 4
		U = X
		goto E
	}
	goto p
F:
	av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(av)>>(uint(p)%32))&1 != 0 {
		V = p
		goto H
	}
	goto G
I:
	aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[71])))
	if int32(uint32(aw)>>(uint(q)%32))&1 != 0 {
		W = q
		goto K
	}
	goto J
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	h = 0
	goto a
u:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = aD
	goto v
}
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, U, V, o, W, r, e, p, X, Y, s, t, u, v int32
	var Z, G, aa, ab, i, j, ac, w, x, f, ad, k, y, H, z, I int32
	var ae, J, af, ag, d, ah, K, A, B, ai, L, aj, ak, al, C, am int32
	var an, ao, ap, D, aq, l, ar, as, at, N, O, au, E, av, aw, h int32
	var P, Q, R, ax, ay, az int64
	var S, q, T, F float64
	_ = ar
	n = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	m.StepsLeft = b - 1
	U = Fn9121(m, l2)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < V {
		goto c
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25861476
	m.StepsLeft = b - 1
	Fn8478(m, g+-40, l1+4)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < W {
		f = n
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	m.StepsLeft = b - 1
	Fn9128(m, U, g+-56, g+-8, g+-4)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p <= r {
		goto h
	}
	if e == 0 {
		w = p
		x = n
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = Y - 1
	t = 0
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if s != 0 {
		i = p
		j = t
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != 0 {
		goto j
	}
	v = e
k:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if u != 0 {
		goto l
	}
	G = 4
m:
	aa = *(*int32)(unsafe.Add(a, uint32(Z+G)))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = ab
	j = t
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac == 0 {
		w = i
		x = j
		goto e
	}
	if i <= 0 {
		f = j
		goto d
	}
	w = i
	x = j
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	f = x
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25861476
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ad != 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = 0
	if base.B2i32(y == H)|base.B2i32(y == 25542640) == H {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = 0
	if base.B2i32(z == I)|base.B2i32(z == 25542640) == I {
		goto p
	}
q:
	if k == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ae {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	d = m.T0[ag].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = ah - 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	if K == 0 {
		goto r
	}
s:
	if d != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	if l0 != 0 {
		goto u
	}
v:
	h = 0
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return h
t:
	if l0 != 0 {
		goto w
	}
x:
	D = g + -56
	aq = m.G0
	l = aq - 16
	m.G0 = l
	if D != 0 {
		goto y
	}
z:
	m.G0 = l + 16
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ay = base.I64_div_s(ax, int64(1000))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < at {
		h = d
		goto a
	}
	S = float64(1.838821689216e+17)
	az = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = base.F64_convert_i64_s(ay + az*1000)
	if base.F64_gt(q, S) != 0 {
		goto A
	}
	T = float64(-1.84303902528e+17)
	if base.F64_lt(q, T) != 0 {
		goto B
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		goto C
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	E = au
	F = q
g:
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = F
	av = E&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(av)
	base.MemoryFill(m, d+4, int32(0), int32(120))
	aw = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(aw)
	h = d
	goto a
h:
	if e == 0 {
		i = p
		j = n
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = X
	t = e
	goto i
j:
	v = u
	goto k
l:
	G = 12
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != 0 {
		goto D
	}
	B = f
E:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if A != 0 {
		goto F
	}
	L = 4
G:
	aj = *(*int32)(unsafe.Add(a, uint32(ai+L)))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	goto s
D:
	B = A
	goto E
F:
	L = 12
	goto G
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if C != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = l0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	ap = ao & 253
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ap)
	goto x
H:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	goto I
y:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	m.StepsLeft = b - 1
	ar = Fn918(m, 0, 1000, l+8)
	a = m.M
	b = m.StepsLeft
	P = *(*int64)(unsafe.Add(a, uint32(l)+8))
	Q = 1000000000
	R = base.I64_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(D))) = R
	as = base.I32_div_u_s(base.I32_wrap_i64(P-R*Q), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(as)
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = d
	goto a
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if N&16 != 0 {
		E = N
		F = S
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = d
	goto a
B:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if O&16 != 0 {
		E = O
		F = T
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = d
	goto a
}
func Fn9333(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, g, Y, A, f, i, p, B, C, Z, aa, D, e, E, F, G int32
	var H, I, q, r, J, K, L, j, ab, ac, ad, N, ae, af, ag, d int32
	var c, n, ah, O, ai, o, aj, s, P, Q, ak, t, R, al, am, an int32
	var ao, ap, aq, ar, as, at, au, S, k, T, u, l, U, V, W, v int32
	var w, av int32
	var X, x, h, aw, y, ax int64
	var ay, az, aA float64
	_ = ad
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9332(m, l0)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	switch z {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 5:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 6:
		goto k
	default:
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		goto n
	}
	u = 8637602
o:
	m.StepsLeft = b - 1
	l = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	U = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if l == U {
		goto b
	}
	V = l + 1
	if V == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v == 0 {
		goto b
	}
	w = v
q:
	if l != 0 {
		goto r
	}
s:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l+w))) = uint8(av)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
c:
	m.StepsLeft = b
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	goto a
f:
	az = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = az
	goto a
h:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	goto a
g:
	ay = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto a
i:
	m.StepsLeft = b - 1
	j = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = base.I64_extend_i32_u(g) * 96
	if base.I32_wrap_i64(int64(uint64(X)>>32)) != 0 {
		goto v
	}
	A = base.I32_wrap_i64(X) | 8
w:
	m.StepsLeft = b - 1
	f = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	i = f + 8
	if g == 0 {
		goto d
	}
	p = 96
	B = g * p
	C = B - p
	Z = base.I32_div_u_s(C, p)
	if Z&1 == 0 {
		goto y
	}
	D = i
z:
	if 96 <= uint32(C) {
		goto A
	}
B:
	if g <= 0 {
		goto d
	}
	q = i
	r = Y
	J = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn9333(m, q, r)
	a = m.M
	b = m.StepsLeft
	K = 96
	L = J - 1
	if L != 0 {
		q = q + K
		r = r + K
		J = L
		goto C
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	goto a
v:
	A = -1
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 2
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = 25872580
	D = f + 104
	goto z
A:
	e = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 25872580
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	F = 25837860
	*(*int32)(unsafe.Add(a, uint32(e+28))) = F
	G = 2
	*(*int32)(unsafe.Add(a, uint32(e+24))) = G
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = h
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(e+32))) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = h
	*(*int32)(unsafe.Add(a, uint32(e+124))) = F
	*(*int32)(unsafe.Add(a, uint32(e+96))) = E
	*(*int64)(unsafe.Add(a, uint32(e+40))) = h
	*(*int32)(unsafe.Add(a, uint32(e+120))) = G
	*(*int64)(unsafe.Add(a, uint32(e+104))) = h
	*(*uint16)(unsafe.Add(a, uint32(e+128))) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(e+112))) = h
	*(*int64)(unsafe.Add(a, uint32(e+136))) = h
	I = e + 192
	if I != i+B {
		e = I
		goto D
	}
	goto B
t:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ad = Fn8750(m, j, ac, 0)
	a = m.M
	b = m.StepsLeft
	goto u
l:
	m.StepsLeft = b - 1
	c = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	goto m
E:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
	if c != d {
		goto G
	}
H:
	goto F
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ah == 1 {
		goto I
	}
J:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aj == 1 {
		goto K
	}
	ax = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ar)
	aA = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aA
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	goto H
I:
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O != 25542640 {
		goto L
	}
M:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ai)
	goto J
L:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto M
K:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto N
	}
	t = o
	R = n
O:
	if t == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+48))
	base.MemoryCopy(m, R, al, t)
	goto e
N:
	P = 1
	m.StepsLeft = b - 1
	Q = Fn1063(m, P, s)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = ak
	R = Q
	goto O
n:
	u = T
	goto o
p:
	W = 25542640
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	w = W
	goto q
r:
	base.MemoryCopy(m, w, u, l)
	goto s
}
func Fn9519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, T, k, l, U, C, V int64
	var W, c, e, f, X, g, h, Y, Z, D, aa, n, o, E, F, p int32
	var G, H, I, ab, q, J, r, ac, ad, ae, af, s, K, t, ag, d int32
	var u, v, ah, i, j, ai, aj, ak, w, L, al, am, an, N, x, y int32
	var ao, O, z, A, ap, P, Q, aq, R, ar, S int32
	B = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto g
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	G = c + 9
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e < 21)|base.B2i32(p < H) == p {
		goto h
	}
	if 0 < H {
		goto a
	}
	if e <= 0 {
		d = e
		u = G
		goto i
	}
b:
	q = 0
	J = e
	r = -1
	k = B
	l = B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 1 {
		goto k
	}
	if 15 < uint64(k) {
		s = 0
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	s = base.I32_wrap_i64(int64(uint64(U)>>(uint(l)%64))) & 15
c:
	*(*uint8)(unsafe.Add(a, uint32(ac+J+r))) = uint8(s)
	K = 1
	C = k + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C < base.I64_extend_i32_s(t) {
		q = q + K
		J = t
		r = r - K
		k = C
		l = l + 4
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t
	u = ag
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d < 35 {
		w = 34
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, d+12)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		w = d
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	if j == 25542640 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
e:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	w = d
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = w
	L = 1000000000
	if base.B2i32(uint32(d-L) < 3294967297)|base.B2i32(L-d < v)|base.B2i32(v < -999999998-d) == 0 {
		goto l
	}
	R = 16
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return l1
g:
	m.StepsLeft = b - 1
	f = Fn1018(m, 8578998)
	a = m.M
	b = m.StepsLeft
	if f <= 34 {
		goto o
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, f+12)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	T = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = T
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	D = 0
	if base.B2i32(Z == D)|base.B2i32(h == 25542640) == D {
		goto q
	}
r:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	n = g
	o = f
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = o
	m.StepsLeft = b - 1
	Fn9895(m, n, 8578998, l1+60)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if E&1 != 0 {
		goto s
	}
	if E == 0 {
		goto t
	}
	F = 16
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
t:
	goto a
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = X
	o = 34
	goto f
p:
	n = h
	o = f
	goto f
q:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	F = 65808
	goto u
h:
	m.StepsLeft = b - 1
	I = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto b
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	goto b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+q))))
	s = af
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah&1 != 0 {
		goto v
	}
	N = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(N)
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y <= 49 {
		goto x
	}
	O = y
y:
	z = O + x + 8
	A = u
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ap)
	P = 1
	Q = A + P
	if uint32(Q) < uint32(d+u) {
		z = z - P
		A = Q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if aq == 0 {
		goto n
	}
	R = 5
	goto m
v:
	N = -128
	goto w
x:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[74]))))
	O = ao
	goto y
}
func Fn9738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aj, c, ak, al, am, an, F, G, ao, ap, aq, H, e, I, J int32
	var ar, as, g, K, at, au, x, h, av, aw, ax, L, N, ay, az, i int32
	var O, aA, aB, y, j, aC, aD, aE, P, Q, aF, aG, k, R, aH, aI int32
	var z, l, aJ, aK, aL, S, T, aM, aN, n, U, aO, aP, A, o, aQ int32
	var aR, aS, V, W, aT, aU, p, X, aV, aW, B, q, aX, aY, aZ, Y int32
	var Z, a0, a1, r, aa, a2, a3, C, s, a4, a5, a6, ab, ac, a7, a8 int32
	var t, ad, a9, ba, D, u, bb, bc, bd, ae, af, be, bf, v, ag, bg int32
	var bh, E, w, bi, bj, bk, ah, ai, d int32
	f = 0
	aj = m.G0
	c = aj - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+28))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32))(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F|G == f {
		goto c
	}
	H = 0
	if base.B2i32(F == H)|base.B2i32(G == H) != 0 {
		d = f
		goto a
	}
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = 0
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	g = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, I, e, J)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	x = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, K, e, J)
	a = m.M
	b = m.StepsLeft
	if g != x {
		goto e
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = 1
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	i = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, L, e, N)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.StepsLeft = b - 1
	y = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, O, e, N)
	a = m.M
	b = m.StepsLeft
	if i != y {
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = 2
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	m.StepsLeft = b - 1
	k = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, P, e, Q)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m.StepsLeft = b - 1
	z = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, R, e, Q)
	a = m.M
	b = m.StepsLeft
	if k != z {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = 3
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	m.StepsLeft = b - 1
	n = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, S, e, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m.StepsLeft = b - 1
	A = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, U, e, T)
	a = m.M
	b = m.StepsLeft
	if n != A {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = 4
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	m.StepsLeft = b - 1
	p = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, V, e, W)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	m.StepsLeft = b - 1
	B = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, X, e, W)
	a = m.M
	b = m.StepsLeft
	if p != B {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = 5
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	r = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, Y, e, Z)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	m.StepsLeft = b - 1
	C = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, aa, e, Z)
	a = m.M
	b = m.StepsLeft
	if r != C {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = 6
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	m.StepsLeft = b - 1
	t = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, ab, e, ac)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	m.StepsLeft = b - 1
	D = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, ad, e, ac)
	a = m.M
	b = m.StepsLeft
	if t != D {
		goto q
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = 7
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	m.StepsLeft = b - 1
	v = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ae, e, af)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	m.StepsLeft = b - 1
	E = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ag, e, af)
	a = m.M
	b = m.StepsLeft
	if v != E {
		goto s
	}
b:
	ah = 1
	ai = e + ah
	if ai != 4 {
		e = ai
		goto d
	}
	d = ah
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = aq
	goto a
e:
	h = 0
	if base.B2i32(g == h)|base.B2i32(x == h) != 0 {
		d = h
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+32))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, x)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		d = h
		goto a
	}
	goto f
g:
	j = 0
	if base.B2i32(i == j)|base.B2i32(y == j) != 0 {
		d = j
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		d = j
		goto a
	}
	goto h
i:
	l = 0
	if base.B2i32(k == l)|base.B2i32(z == l) != 0 {
		d = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		d = l
		goto a
	}
	goto j
k:
	o = 0
	if base.B2i32(n == o)|base.B2i32(A == o) != 0 {
		d = o
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, n, A)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		d = o
		goto a
	}
	goto l
m:
	q = 0
	if base.B2i32(p == q)|base.B2i32(B == q) != 0 {
		d = q
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, p, B)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		d = q
		goto a
	}
	goto n
o:
	s = 0
	if base.B2i32(r == s)|base.B2i32(C == s) != 0 {
		d = s
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		d = s
		goto a
	}
	goto p
q:
	u = 0
	if base.B2i32(t == u)|base.B2i32(D == u) != 0 {
		d = u
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, t, D)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		d = u
		goto a
	}
	goto r
s:
	w = 0
	if base.B2i32(v == w)|base.B2i32(E == w) != 0 {
		d = w
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, v, E)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		d = w
		goto a
	}
	goto b
	goto b
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, cq, h, aB, aC, cr, cs, ct, cu, cv, cw, cx, cy, D, aD, cz int32
	var aE, T, U, cA, aF, aG, cB, w, E, cC, aH, aI, V, W, cD, aJ int32
	var aK, X, aL, cE, Y, p, cF, cG, x, Z, aa, aM, cH, cI, cJ, aN int32
	var y, cK, ab, F, cL, cM, cN, j, e, c, i, G, q, ac, aO, ad int32
	var ae, aP, cO, af, aQ, aR, aS, aT, aU, aV, f, g, aW, cP, aX, cQ int32
	var aY, cR, aZ, cS, a0, cT, a1, cU, a2, cV, a3, cW, H, a4, cX, cY int32
	var cZ, c0, a5, I, J, a6, a7, a8, ag, a9, c1, ah, ba, c2, c3, r int32
	var bb, bc, c4, bd, be, c5, bf, bg, c6, bh, bi, c7, bj, K, bk, bl int32
	var bm, bn, bo, bp, ai, bq, c8, br, aj, bs, bt, bu, bv, z, ak, bw int32
	var A, B, al, bx, by, bz, s, bA, bB, bC, am, bD, an, ao, c9, bE int32
	var bF, bG, bH, bI, bJ, L, k, l, bK, da, bL, db, bM, dc, bN, dd int32
	var bO, de, bP, df, bQ, dg, N, dh, bR, bS, di, ap, dj, bT, aq, dk int32
	var O, bU, bV, bW, dl, bX, dm, dn, ar, bY, as, at, bZ, au, do, av int32
	var b0, b1, dp, dq, dr, b2, b3, ds, b4, t, n, b5, dt, C, b6, b7 int32
	var P, du, dv, dw, aw, b8, d, dx, u, dy, b9, ca, cb, o, Q, R int32
	var dz, cc, cd, ce, cf, dA, cg, ch, ci, cj, dB, dC, S, ax, ck, cl int32
	var cm, ay, dD, cn, co, cp, dE, dF, v, dG, az, dH int32
	aA = 0
	cq = m.G0
	h = cq - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aB&48 != 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aB)
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN
	j = l1 + 9
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h + 8
	i = h + 12
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = e - G
	if q <= 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cZ + q
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c0 | 2048
	a5 = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	if G < 0 {
		goto c
	}
	J = a5
p:
	if q == 1 {
		z = j
		ak = J
		bw = 0
		goto q
	}
	a6 = e + (G ^ -1)
	a7 = 3
	a8 = a6 & a7
	if uint32(a7) <= uint32(q-2) {
		goto r
	}
	bn = j
	bo = J
s:
	bp = a8
	ai = bn
	bq = bo
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if c8 != 0 {
		goto u
	}
	aj = bq
v:
	bs = 1
	bt = bp - bs
	if bt != 0 {
		bp = bt
		ai = ai + bs
		bq = aj
		goto t
	}
	bu = aj
w:
	bv = q - 1
	z = j + bv
	ak = bu
	bw = bv
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = q - bw
	al = B - 1
	if al == 0 {
		goto x
	}
	bS = al << 2
	di = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[75])))
	ap = int32(uint32(di*int32(uint32(A)>>(uint(al)%32))) >> 17)
	dj = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[76])))
	if A != ap*dj {
		goto y
	}
	bT = ak
z:
	aq = int32(uint32(ap*6554) >> 16)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aq*-10)+uint32(_consts[77]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + dk
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	bU = 1 - B
	if O-bU <= 0 {
		goto b
	}
	bV = 1
	bW = 2
	dl = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(bW)%32))+uint32(_consts[76])))
	bX = B << (uint(bW) % 32)
	dm = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	dn = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	ar = z + bV
	bY = aq
	as = l0 + 9
	at = O - bV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	au = int32(uint32(int32(uint32(bZ)>>(uint(B)%32))*dn) >> 17)
	do = bY + (bZ-au*dm)*dl
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(do)
	if at <= 0 {
		goto b
	}
	av = 1
	b0 = as + av
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(au)
	b1 = at - av
	if 0 < B+b1 {
		ar = ar + av
		bY = au
		as = b0
		at = b1
		goto A
	}
b:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq == 0 {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dr | 32
d:
	m.StepsLeft = b - 1
	Fn9897(m, l0, l2, c, i)
	a = m.M
	b = m.StepsLeft
	b2 = 0
	b3 = h + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ds&112 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if b4&1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b4|base.B2i32(t != 1) == 0 {
		goto B
	}
	if t < 2 {
		goto a
	}
	n = l0 + 9
	b5 = t - 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = b2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
	if int32(uint32(int32(uint32(b6)>>1)*26215)>>17)*-10 != 0-b6 {
		goto D
	}
	b7 = C + 1
	if b5 != b7 {
		C = b7
		goto C
	}
	P = b5
E:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if du != 0 {
		goto F
	}
	d = P
G:
	if t <= 49 {
		goto H
	}
	u = t
I:
	if d != 0 {
		goto J
	}
f:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dE + d
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF - d
	*(*int32)(unsafe.Add(a, uint32(b3))) = d
a:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != 0 {
		goto K
	}
L:
	m.G0 = h + 16
	m.StepsLeft = b
	return
m:
	aC = h + 12
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cr&16 != 0 {
		goto M
	}
N:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ct <= cu {
		goto O
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cB)
	w = l0 + 9
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 49 {
		goto P
	}
	aH = E
Q:
	aI = 9
	V = w
	W = l1 + aI
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cD)
	aJ = 1
	aK = V + aJ
	if uint32(aK) < uint32(l0+aH+aI) {
		V = aK
		W = W + aJ
		goto R
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 49 < X {
		Y = X
		goto S
	}
	aL = X
T:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[74]))))
	Y = cE
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y <= p {
		goto e
	}
	if p <= 0 {
		goto U
	}
	if uint32(p) <= 49 {
		goto V
	}
	x = p
W:
	Z = 1
	aa = x + w - Z
	aM = p - x + Z
	if aM != Z {
		goto X
	}
Y:
	if uint32(aa) < uint32(w) {
		F = x
		goto g
	}
	aN = l0 + 8
	y = x
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aN+y))))
	if cK|base.B2i32(y == 1) != 0 {
		F = y
		goto g
	}
	ab = y - 1
	if uint32(w) <= uint32(aN+ab) {
		y = ab
		goto Z
	}
	F = ab
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cM = cL&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cM)
	goto a
M:
	cs = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cs | 1073741952
	goto N
O:
	if l0 == l1 {
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cx
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(cy)
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < 2 {
		goto e
	}
	aD = 10
	if uint32(D) <= 49 {
		goto aa
	}
	aE = D
ab:
	T = l1 + aD
	U = l0 + aD
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cA)
	aF = 1
	aG = T + aF
	if uint32(aG) < uint32(aE+l1+9) {
		T = aG
		U = U + aF
		goto ac
	}
	goto e
aa:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[74]))))
	aE = cz
	goto ab
ad:
	aL = 0
	goto T
P:
	if E == 0 {
		goto ad
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[74]))))
	aH = cC
	goto Q
U:
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cF)
	F = 1
	goto g
V:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[74]))))
	x = cG
	goto W
X:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cI = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[76])))
	cJ = base.I32_rem_u_s(cH, cI)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cJ)
	goto Y
n:
	ac = l0 + 9
	if j != ac {
		goto ae
	}
af:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if cX == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cY | 2080
	goto d
ae:
	if e <= 0 {
		goto i
	}
	aO = e & 7
	if aO == 0 {
		goto ag
	}
	ad = j
	ae = ac
	aP = aO
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cO)
	af = 1
	aQ = ad + af
	aR = ae + af
	aS = aP - af
	if aS != 0 {
		ad = aQ
		ae = aR
		aP = aS
		goto ah
	}
	aT = aQ
	aU = aR
	aV = e & -8
ai:
	if uint32(e) < 8 {
		goto i
	}
	f = aT
	g = aU
	aW = aV + 8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cP)
	aX = 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+aX))))
	*(*uint8)(unsafe.Add(a, uint32(g+aX))) = uint8(cQ)
	aY = 2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aY))))
	*(*uint8)(unsafe.Add(a, uint32(g+aY))) = uint8(cR)
	aZ = 3
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(g+aZ))) = uint8(cS)
	a0 = 4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	*(*uint8)(unsafe.Add(a, uint32(g+a0))) = uint8(cT)
	a1 = 5
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	*(*uint8)(unsafe.Add(a, uint32(g+a1))) = uint8(cU)
	a2 = 6
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f+a2))))
	*(*uint8)(unsafe.Add(a, uint32(g+a2))) = uint8(cV)
	a3 = 7
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f+a3))))
	*(*uint8)(unsafe.Add(a, uint32(g+a3))) = uint8(cW)
	H = 8
	a4 = aW - H
	if H < a4 {
		f = f + H
		g = g + H
		aW = a4
		goto aj
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto af
ag:
	aT = j
	aU = ac
	aV = e
	goto ai
r:
	r = j
	bb = J
	bc = a6 & -4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if c4 != 0 {
		goto al
	}
	be = bb
am:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if c5 != 0 {
		goto an
	}
	bg = be
ao:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if c6 != 0 {
		goto ap
	}
	bi = bg
aq:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if c7 != 0 {
		goto ar
	}
	K = bi
as:
	bk = 4
	bl = r + bk
	bm = bc - bk
	if bm != 0 {
		r = bl
		bb = K
		bc = bm
		goto ak
	}
	if a8 == 0 {
		bu = K
		goto w
	}
	bn = bl
	bo = K
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(c3)
	goto d
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c2 | 32
	goto j
at:
	if I == 1 {
		goto c
	}
	if 0 < e {
		goto au
	}
av:
	if I == 0 {
		goto j
	}
	goto c
o:
	if G < 0 {
		goto at
	}
	J = I
	goto p
au:
	ag = j
	a9 = e + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c1 != 0 {
		goto ax
	}
	ah = 1
	ba = a9 - ah
	if ah < ba {
		ag = ag + ah
		a9 = ba
		goto aw
	}
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto c
al:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	be = bd
	goto am
an:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	bg = bf
	goto ao
ap:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = bh
	goto aq
ar:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	K = bj
	goto as
u:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	aj = br
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dp)
	goto b
x:
	if 5 <= uint32(A) {
		goto ay
	}
	if A == 0 {
		goto az
	}
	bz = 3
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
az:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	bA = l0 + 9
	bB = s & 7
	if bB == 0 {
		goto aB
	}
	bC = z
	am = bA
	bD = bB
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = bC + an
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(c9)
	bE = am + an
	bF = bD - an
	if bF != 0 {
		bC = ao
		am = bE
		bD = bF
		goto aC
	}
	bG = ao
	bH = bE
	bI = s & -8
aD:
	if uint32(s) < 8 {
		goto b
	}
	bJ = bI + 8
	L = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = bH + L
	l = bG + L
	bK = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l+bK))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(da)
	bL = 2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l+bL))))
	*(*uint8)(unsafe.Add(a, uint32(k+bK))) = uint8(db)
	bM = 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l+bM))))
	*(*uint8)(unsafe.Add(a, uint32(k+bL))) = uint8(dc)
	bN = 4
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l+bN))))
	*(*uint8)(unsafe.Add(a, uint32(k+bM))) = uint8(dd)
	bO = 5
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l+bO))))
	*(*uint8)(unsafe.Add(a, uint32(k+bN))) = uint8(de)
	bP = 6
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l+bP))))
	*(*uint8)(unsafe.Add(a, uint32(k+bO))) = uint8(df)
	bQ = 7
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(k+bP))) = uint8(dg)
	N = 8
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l+N))))
	*(*uint8)(unsafe.Add(a, uint32(k+bQ))) = uint8(dh)
	bR = bJ - N
	if N < bR {
		bJ = bR
		L = L + N
		goto aE
	}
	goto b
ay:
	bx = 5
	if A != bx {
		goto aF
	}
	by = ak + bx
aG:
	bz = by
	goto aA
aF:
	by = 7
	goto aG
aB:
	bG = z
	bH = bA
	bI = s
	goto aD
y:
	bT = 1
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
D:
	if C == 0 {
		goto a
	}
	P = C
	goto E
F:
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = dv - (dt + dw) + 1
	if aw <= 0 {
		goto a
	}
	if P < aw {
		goto aH
	}
	b8 = aw
aI:
	d = b8
	goto G
aH:
	b8 = P
	goto aI
H:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))))
	u = dx
	goto I
J:
	if d == u {
		goto aJ
	}
	if 49 < d {
		goto aK
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	ca = 1
	cb = b9 - ca
	o = d - cb
	if o != ca {
		goto aL
	}
	Q = b9
aM:
	if Q < u {
		goto aN
	}
aO:
	goto f
aJ:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dy)
	goto f
aL:
	cd = o << 2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[75])))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[74]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n+cf))))
	cg = int32(uint32(ce*int32(uint32(dA)>>(uint(o)%32))) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cg)
	ch = o + (u - d) - 1
	if ch <= 0 {
		goto k
	}
	ci = 1
	cj = ci - o
	dB = *(*int32)(unsafe.Add(a, uint32(cj<<2)+uint32(_consts[76])))
	dC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[76])))
	S = n
	ax = d ^ -1 + u
	ck = cg
	cl = ch
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S+(cf+ci)))))
	ay = int32(uint32(int32(uint32(cm)>>(uint(o)%32))*ce) >> 17)
	dD = ck + (cm-ay*dC)*dB
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dD)
	if ax <= 0 {
		goto k
	}
	cn = 1
	co = S + cn
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(ay)
	cp = cl - o - cj
	if 0 < cp {
		S = co
		ax = ax - cn
		ck = ay
		cl = cp
		goto aP
	}
k:
	goto f
aK:
	Q = d
	goto aM
aN:
	R = n
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(dz)
	cc = R + 1
	if uint32(cc+Q) < uint32(u+n) {
		R = cc
		goto aQ
	}
	goto aO
K:
	if v&221 == 0 {
		az = v
		goto l
	}
	if v&1073741824 != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	dG = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(dG)
	az = v
l:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dH | az
	goto L
aR:
	az = v & -1073741825
	goto l
}
func Fn9906(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, l, H, I, J, r, K, s, L, e, N, t, O int32
	var u, P, v, f, w, Q, n, x, y, o, R, S, z, T, A, U int32
	var g, B, C, p, V, W, D int32
	var h, q, i, j int64
	var c, d float64
	k = 0
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E <= k {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if l0 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 1314014720 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G != 1178881536 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+348)) = 0
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+304)) = l
	*(*int32)(unsafe.Add(a, uint32(l3)+156)) = l
	*(*uint8)(unsafe.Add(a, uint32(l3)+328)) = uint8(l)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	I = base.I32_div_s(H, int32(2))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if J != 0 {
		goto i
	}
	r = 20
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = r
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+368)))
	if K == 1 {
		goto k
	}
l:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+412)) = h
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(l3)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+336)) = h
	*(*uint8)(unsafe.Add(a, uint32(l3)+329)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l3)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(l3)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(l3)+392)) = uint8(e)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+432)))
	if N == 1 {
		goto m
	}
	v = k
n:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+420)) = f
	*(*int32)(unsafe.Add(a, uint32(l3)+408)) = f
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+400)) = q
	*(*uint8)(unsafe.Add(a, uint32(l3)+393)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l3)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(l3)+424)) = q
	if v&1 != 0 {
		goto o
	}
p:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+356)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+344)) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(l3)+360)) = i
	x = l3 + 320
	*(*int64)(unsafe.Add(a, uint32(x))) = i
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(n)
	if base.I64_reinterpret_f64(l1) < i {
		goto q
	}
	c = l1
	o = f
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto a
	}
	z = l3 + 312
	m.StepsLeft = b - 1
	Fn9530(m, z, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, z)
	a = m.M
	b = m.StepsLeft
a:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+432)))
	if T == 1 {
		goto u
	}
v:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+420)) = g
	*(*int32)(unsafe.Add(a, uint32(l3)+408)) = g
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+424)) = j
	B = l3 + 384
	*(*int64)(unsafe.Add(a, uint32(B))) = j
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(g)
	if base.I64_reinterpret_f64(l2) < j {
		goto w
	}
	d = l2
	p = g
x:
	if base.F64_ne(d, d) != 0 {
		goto y
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto z
	}
	if base.F64_eq(d, float64(0)) != 0 {
		goto b
	}
	D = l3 + 376
	m.StepsLeft = b - 1
	Fn9530(m, D, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, D)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn9911(m, l0+8, l3+24, base.F64_eq(l1, l2), l4)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	m.StepsLeft = b
	return
i:
	r = I
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+360))
	if s != 25542640 {
		goto A
	}
B:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+368)) = uint8(L)
	goto l
A:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto B
m:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+424))
	if t != 25542640 {
		goto C
	}
	u = k
D:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+432)) = uint8(P)
	v = u
	goto n
C:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+368)))
	u = O
	goto D
o:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+360))
	if w != 25542640 {
		goto E
	}
F:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+368)) = uint8(Q)
	goto p
E:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto F
q:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+328)) = uint8(y)
	c = base.F64_neg(l1)
	o = y
	goto r
s:
	R = o | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+328)) = uint8(R)
	goto a
t:
	S = o | 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+328)) = uint8(S)
	goto a
u:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+424))
	if A != 25542640 {
		goto G
	}
H:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+432)) = uint8(U)
	goto v
G:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto H
w:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+392)) = uint8(C)
	d = base.F64_neg(l2)
	p = C
	goto x
y:
	V = p | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+392)) = uint8(V)
	goto b
z:
	W = p | 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+392)) = uint8(W)
	goto b
}
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, c, ad, ae, af, ag, e, ah, ai, aj, G, ak, al, am, H int32
	var s, t, an, I, ao, ap, aq, J, u, ar, as, K, at, au, L, N int32
	var O, P, Q, R, av, aw, ax, ay, az, S, T, U, V, W, aA, aB int32
	var aC, aD, aE, v, X, Y, h, w, Z, aa, ab, x, aF, ac, aG, aH int32
	var aI, f, y, aJ, aK, z, aL, aM, A, aN, aO, B, aP, aQ, d int32
	var o int64
	var j, p, aR, k, C, l, D, n, E, q, aS, i, r float64
	_, _ = az, aE
	F = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l5)))
	if F < ad {
		d = F
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		d = 1
		goto a
	}
	e = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l2, e, g+-4, g+-12, l5)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if e < aj {
		d = e
		goto a
	}
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l1, l2, G, g+-8, g+-16, l5)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	if G < am {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l4 != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H != ao {
		d = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ap != aq {
		d = e
		goto a
	}
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	J = 25908952
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	j = l2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	m.StepsLeft = b - 1
	K = m.T0[as].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, j, u, g+-40)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	m.StepsLeft = b - 1
	L = m.T0[au].(func(*base.Module, int32, float64, int32, int32) int32)(m, l1, j, u, c)
	a = m.M
	b = m.StepsLeft
	p = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if l4 == u {
		goto i
	}
	N = 0
	if base.B2i32(K == N)|base.B2i32(base.F64_le(p, l3) == N) != 0 {
		l = p
		goto c
	}
	k = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 0 {
		l = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if R == 0 {
		l = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if R+av != P+aw {
		l = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, k, 0, g+-40)
	a = m.M
	b = m.StepsLeft
	C = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if base.F64_le(C, l3) != 0 {
		k = C
		goto j
	}
	l = C
c:
	S = 0
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(L == S)|base.B2i32(base.F64_le(D, l3) == S) != 0 {
		i = l
		r = D
		goto f
	}
	n = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if U == 0 {
		q = n
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if W == 0 {
		q = n
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(V)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if W+aA != U+aB {
		q = n
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, float64, int32, int32) int32)(m, l1, n, 0, c)
	a = m.M
	b = m.StepsLeft
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(E, l3) != 0 {
		n = E
		goto k
	}
	q = E
e:
	aS = *(*float64)(unsafe.Add(a, uint32(c)+32))
	i = aS
	r = q
f:
	v = 0
	X = base.B2i32(L != v) & base.F64_ge(l3, r)
	Y = base.B2i32(K != v) & base.F64_le(i, l3)
	if X|Y == v {
		goto l
	}
	h = 0
	if base.B2i32(Y&X == h)|base.F64_ne(i, r) != 0 {
		f = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if l4 != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if Z != aG {
		f = h
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+72))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if aH == aI {
		j = i
		goto d
	}
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25908952
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25908952
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if A != 0 {
		goto r
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if B == 0 {
		d = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	d = f
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	an = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t != 0 {
		goto t
	}
	I = s
u:
	if base.B2i32(H+s != t+an)|I != 0 {
		d = e
		goto a
	}
	if s|base.B2i32(t == 0) != 0 {
		goto h
	}
	d = e
	goto a
t:
	I = 0
	goto u
i:
	aR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	i = p
	r = aR
	goto f
l:
	f = 1
	goto b
m:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if Z+aa != x+aF {
		f = h
		goto b
	}
	if aa != 0 {
		goto v
	}
	if x == 0 {
		j = i
		goto d
	}
	f = h
	goto b
v:
	if x != 0 {
		j = i
		goto d
	}
	f = h
	goto b
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn10071(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, ay, b, k, az, aA, K, aB, L, aC, N, aD, aE, aF, O, aG int32
	var f, aH, aI, P, aJ, Q, R, w, aK, S, T, U, x, l, V, y int32
	var z, W, X, A, B, C, aL, aM, aN, aO, aP, Y, Z, aQ, n, aR int32
	var e, aS, aa, D, aT, aU, ab, aV, q, h, ac, aW, ad, aX, r, aY int32
	var g, s, ae, aZ, a0, a1, a2, o, af, E, ag, ah, a3, a4, ai, aj int32
	var t, F, ak, al, G, am, u, a5, an, ao, p, v, ap, a6, aq, a7 int32
	var a8, a9, ba, ar, bb, bc, bd, d, be, bf, as, at, bg, au, bh, av int32
	var aw int32
	var H, i, bi int64
	var ax, I, j float64
	_, _, _, _ = aJ, aR, bd, be
	J = 0
	ay = m.G0
	b = ay - 384
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == J {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(aE != -1)|base.F64_ne(l1, l1) != 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	if aF&1 == 0 {
		goto c
	}
	H = base.I64_reinterpret_f64(l1)
	ax = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), ax) != 0 {
		I = ax
		goto f
	}
	if H < 0 {
		I = base.F64_ceil(l1)
		goto f
	}
	I = base.F64_floor(l1)
f:
	if base.B2i32(9218868437227405312 < uint64(H&9223372036854775807))|(base.F64_le(l1, float64(-2.147483648e+09))|base.F64_gt(l1, float64(2.147483647e+09))|base.F64_ne(I, l1)) != 0 {
		goto c
	}
	O = base.I32_trunc_sat_f64_s(l1)
	aG = m.G0
	f = aG - 48
	m.G0 = f
	if base.I32_wrap_i64(int64(uint64(H)>>63)) != 0 {
		goto o
	}
	Q = O
p:
	R = f + 42
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[79]))))
	if aK <= 0 {
		n = R
		goto g
	}
	S = 1
	T = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))))
	if T <= S {
		goto q
	}
	U = T
r:
	x = Q
	l = R
	V = w
	y = 0
	z = 0
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(x == 0)&base.B2i32(uint32(U&255) <= uint32(z&255)) != 0 {
		n = l
		goto g
	}
	if y&255 != 3 {
		A = l
		B = y + 1
		goto h
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[81]))))
	if W == 0 {
		A = l
		B = 4
		goto h
	}
	X = l - 2
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(W)
	A = X
	B = 1
h:
	m.StepsLeft = c - 1
	Fn1000(m, f+8, x)
	a = m.M
	c = m.StepsLeft
	C = A - 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+uint32(_consts[82]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	aO = aM + aN
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = base.I32_extend8_s(z + 1)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[79]))))
	if Y < aQ {
		x = aP
		l = C
		V = Z
		y = B
		z = Y
		goto s
	}
	n = C
g:
	m.StepsLeft = c - 1
	aR = Fn8749(m, l2, n, 0, 13-(n-(f+16))>>1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	m.G0 = f + 48
i:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
n:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if az&4 == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	K = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	N = aC - 4
	if N == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
d:
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto i
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8637602
	aS = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(aS)
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(e)
	if base.I64_reinterpret_f64(l1) < i {
		goto t
	}
	j = l1
	D = J
u:
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto w
	}
	if base.F64_eq(j, float64(0)) != 0 {
		q = k
		goto e
	}
	ab = b + 296
	m.StepsLeft = c - 1
	Fn9530(m, ab, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, ab)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = aV
e:
	h = b + 8
	ac = b + 380
	m.StepsLeft = c - 1
	Fn9548(m, q+752, h, ac)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if 0 < aW {
		goto a
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	r = 0
	aY = m.G0
	g = aY - 32
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s == -1 {
		p = r
		goto b
	}
	if 14 <= uint32(s) {
		goto x
	}
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bi
	m.StepsLeft = c - 1
	aZ = Fn9495(m, h, g, 0)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto y
	}
	if s != 1 {
		p = r
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if a2 != 0 {
		p = r
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	af = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if af <= 0 {
		u = o
		goto j
	}
	E = af + o
	ag = o + 1
	if ag < E {
		goto z
	}
	ah = ag
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a4 != 0 {
		goto B
	}
	ai = b + 96
C:
	aj = 0
	t = o
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+ai))))
	switch F - 32 {
	case 0, 6:
		G = 1
		goto k
	default:
	}
	ak = base.B2i32(F == 34)
	if F == 34 {
		G = ak
		goto k
	}
	al = 1
	if (aj^al)&al == 0 {
		u = t
		goto j
	}
	G = ak
k:
	am = t + 1
	if am < E {
		aj = G
		t = am
		goto D
	}
	u = ah
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u - o
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	an = u - a5
	ao = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = an
	p = ao
b:
	m.G0 = g + 32
	if ad < 0 {
		goto F
	}
	v = ad >> 5
G:
	ap = 0
	if base.B2i32(v == ap)|base.B2i32(p == ap) != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if a6 == -1 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + aq
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = a7 + v
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837912
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ba != 0 {
		goto H
	}
	ar = b + 16
I:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	bd = Fn8749(m, bc, a8<<1+ar, 0, bb)
	a = m.M
	c = m.StepsLeft
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 25887292
	m.StepsLeft = c - 1
	be = Fn9506(m, b+360)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25882208
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if bf == 1 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879664
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if bg == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if au == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
l:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bh != 1 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av != 25542640 {
		goto L
	}
M:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aw == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, aw)
	a = m.M
	c = m.StepsLeft
m:
	goto i
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+uint32(_consts[83]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aI)
	P = 0
	m.StepsLeft = c - 1
	aJ = Fn8749(m, l2, f+16, P, 1)
	a = m.M
	c = m.StepsLeft
	Q = P - O
	goto p
q:
	U = S
	goto r
t:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aa)
	j = base.F64_neg(l1)
	D = aa
	goto u
v:
	aT = D | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aT)
	q = k
	goto e
w:
	aU = D | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aU)
	q = k
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	p = r
	goto b
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = a1
	ao = 1
	goto E
z:
	ah = E
	goto A
B:
	ai = a3
	goto C
F:
	v = aX
	goto G
H:
	ar = a9
	goto I
J:
	as = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if as != 25542640 {
		goto N
	}
O:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = at
	goto K
N:
	m.StepsLeft = c - 1
	Fn1062(m, as)
	a = m.M
	c = m.StepsLeft
	goto O
L:
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
	goto M
}
func Fn10073(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, ax, b, ay, k, az, aA, K, aB, L, aC, N, aD, aE, aF, O int32
	var aG, e, aH, aI, P, aJ, Q, R, w, aK, S, T, U, x, l, V int32
	var y, z, W, X, A, B, C, aL, aM, aN, aO, aP, Y, Z, aQ, n int32
	var aR, f, aS, aa, D, aT, aU, ab, aV, q, h, aW, ac, aX, r, aY int32
	var g, s, ad, aZ, a0, a1, a2, o, ae, E, af, ag, a3, a4, ah, ai int32
	var t, F, aj, ak, G, al, u, a5, am, an, p, v, ao, a6, ap, a7 int32
	var a8, a9, ba, aq, bb, bc, bd, d, be, bf, ar, as, bg, at, bh, au int32
	var av int32
	var H, i, bi int64
	var aw, I, j float64
	_, _, _, _ = aJ, aR, bd, be
	J = 0
	ax = m.G0
	b = ax - 384
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if J < ay {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(aE != -1)|base.F64_ne(l1, l1) != 0 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	if aF&1 == 0 {
		goto d
	}
	H = base.I64_reinterpret_f64(l1)
	aw = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), aw) != 0 {
		I = aw
		goto g
	}
	if H < 0 {
		I = base.F64_ceil(l1)
		goto g
	}
	I = base.F64_floor(l1)
g:
	if base.B2i32(9218868437227405312 < uint64(H&9223372036854775807))|(base.F64_le(l1, float64(-2.147483648e+09))|base.F64_gt(l1, float64(2.147483647e+09))|base.F64_ne(I, l1)) != 0 {
		goto d
	}
	O = base.I32_trunc_sat_f64_s(l1)
	aG = m.G0
	e = aG - 48
	m.G0 = e
	if base.I32_wrap_i64(int64(uint64(H)>>63)) != 0 {
		goto o
	}
	Q = O
p:
	R = e + 42
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[79]))))
	if aK <= 0 {
		n = R
		goto h
	}
	S = 1
	T = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))))
	if T <= S {
		goto q
	}
	U = T
r:
	x = Q
	l = R
	V = w
	y = 0
	z = 0
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(x == 0)&base.B2i32(uint32(U&255) <= uint32(z&255)) != 0 {
		n = l
		goto h
	}
	if y&255 != 3 {
		A = l
		B = y + 1
		goto i
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[81]))))
	if W == 0 {
		A = l
		B = 4
		goto i
	}
	X = l - 2
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(W)
	A = X
	B = 1
i:
	m.StepsLeft = c - 1
	Fn1000(m, e+8, x)
	a = m.M
	c = m.StepsLeft
	C = A - 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+uint32(_consts[82]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	aO = aM + aN
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = base.I32_extend8_s(z + 1)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[79]))))
	if Y < aQ {
		x = aP
		l = C
		V = Z
		y = B
		z = Y
		goto s
	}
	n = C
h:
	m.StepsLeft = c - 1
	aR = Fn8749(m, l2, n, 0, 13-(n-(e+16))>>1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	m.G0 = e + 48
c:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if az&4 == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	K = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	N = aC - 4
	if N == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
e:
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto c
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+360)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 8637602
	aS = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+378)) = uint8(aS)
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(f)
	if base.I64_reinterpret_f64(l1) < i {
		goto t
	}
	j = l1
	D = J
u:
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto w
	}
	if base.F64_eq(j, float64(0)) != 0 {
		q = k
		goto f
	}
	ab = b + 304
	m.StepsLeft = c - 1
	Fn9530(m, ab, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, ab)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = aV
f:
	h = b + 16
	m.StepsLeft = c - 1
	Fn9548(m, q+752, h, l4)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aW {
		goto a
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	r = 0
	aY = m.G0
	g = aY - 32
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s == -1 {
		p = r
		goto b
	}
	if 14 <= uint32(s) {
		goto x
	}
	ad = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bi
	m.StepsLeft = c - 1
	aZ = Fn9495(m, h, g, 0)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto y
	}
	if s != 1 {
		p = r
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if a2 != 0 {
		p = r
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if ae <= 0 {
		u = o
		goto j
	}
	E = ae + o
	af = o + 1
	if af < E {
		goto z
	}
	ag = af
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a4 != 0 {
		goto B
	}
	ah = b + 104
C:
	ai = 0
	t = o
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+ah))))
	switch F - 32 {
	case 0, 6:
		G = 1
		goto k
	default:
	}
	aj = base.B2i32(F == 34)
	if F == 34 {
		G = aj
		goto k
	}
	ak = 1
	if (ai^ak)&ak == 0 {
		u = t
		goto j
	}
	G = aj
k:
	al = t + 1
	if al < E {
		ai = G
		t = al
		goto D
	}
	u = ag
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u - o
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	am = u - a5
	an = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = am
	p = an
b:
	m.G0 = g + 32
	if ac < 0 {
		goto F
	}
	v = ac >> 5
G:
	ao = 0
	if base.B2i32(v == ao)|base.B2i32(p == ao) != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if a6 == -1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + ap
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = a7 + v
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25837912
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ba != 0 {
		goto H
	}
	aq = b + 24
I:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bc = *(*int32)(unsafe.Add(a, uint32(b+8)+4))
	m.StepsLeft = c - 1
	bd = Fn8749(m, bc, a8<<1+aq, 0, bb)
	a = m.M
	c = m.StepsLeft
	d = b + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = 25887292
	m.StepsLeft = c - 1
	be = Fn9506(m, b+368)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25882208
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if bf == 1 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879664
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if bg == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if at == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, at)
	a = m.M
	c = m.StepsLeft
l:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bh != 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if au != 25542640 {
		goto L
	}
M:
	av = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if av == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
m:
	goto c
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+uint32(_consts[83]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aI)
	P = 0
	m.StepsLeft = c - 1
	aJ = Fn8749(m, l2, e+16, P, 1)
	a = m.M
	c = m.StepsLeft
	Q = P - O
	goto p
q:
	U = S
	goto r
t:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aa)
	j = base.F64_neg(l1)
	D = aa
	goto u
v:
	aT = D | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aT)
	q = k
	goto f
w:
	aU = D | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aU)
	q = k
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	p = r
	goto b
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = a1
	an = 1
	goto E
z:
	ag = E
	goto A
B:
	ah = a3
	goto C
F:
	v = aX
	goto G
H:
	aq = a9
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if ar != 25542640 {
		goto N
	}
O:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = as
	goto K
N:
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	goto O
L:
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
	goto M
}
func Fn10183(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, c, e, H, as, at, q, I, r, au, f, s, J, t, K int32
	var av, aw, g, u, L, v, N, ax, ay, O, az, h, w, P, x, Q int32
	var aA, R, S, aB, i, y, T, z, U, aC, aD, aE, V, W, aF, aG int32
	var aH, aI, j, X, A, Y, aJ, Z, aK, k, B, aa, C, ab, aL, ac int32
	var ad, aM, l, D, ae, E, af, aN, aO, aP, ag, ah, aQ, ai, aR, aS int32
	var aT, n, F, aj, G, ak, aU, aV, aW, aX, aY, p, aZ, al, am, an int32
	var a0, a1, a2, a3, a4, a5, ao, a6, ap, a7, aq, a8, a9, ba, bb, bc int32
	var bd, be int32
	var bf, bg, o, bh, bi int64
	_, _ = as, at
	ar = m.G0
	d = ar - 144
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn1061(m, 268)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
	} else {
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
		H = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
		*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
		m.StepsLeft = b - 1
		as = Fn8480(m, c+4, e, e)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
		m.StepsLeft = b - 1
		at = Fn8480(m, c+40, e, e)
		a = m.M
		b = m.StepsLeft
		if c != l0 {
			q = c + 44
			I = 8
			r = c + I
			au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
			if au != 2 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if f == 0 {
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(f)+8))
					J = 0
					if base.B2i32(s == J)|base.B2i32(s == 25542640) == J {
						m.StepsLeft = b - 1
						Fn1062(m, s)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					t = *(*int32)(unsafe.Add(a, uint32(f)+4))
					K = 0
					if base.B2i32(t == K)|base.B2i32(t == 25542640) == K {
						m.StepsLeft = b - 1
						Fn1062(m, t)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if f == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, f)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			av = 0
			*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(av)
			m.StepsLeft = b - 1
			Fn8478(m, r, l0+I)
			a = m.M
			b = m.StepsLeft
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
			if aw != 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c)+68))
				if g == 0 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(g)+8))
					L = 0
					if base.B2i32(u == L)|base.B2i32(u == 25542640) == L {
						m.StepsLeft = b - 1
						Fn1062(m, u)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					v = *(*int32)(unsafe.Add(a, uint32(g)+4))
					N = 0
					if base.B2i32(v == N)|base.B2i32(v == 25542640) == N {
						m.StepsLeft = b - 1
						Fn1062(m, v)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if g == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			ax = 0
			*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ax)
			m.StepsLeft = b - 1
			Fn8478(m, q, l0+44)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = 25895540
		ay = base.B2i32(l0 == c)
		if ay == 0 {
			if c != l0 {
				O = 8
				az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
				if az != 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(c)+32))
					if h == 0 {
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(h)+8))
						P = 0
						if base.B2i32(w == P)|base.B2i32(w == 25542640) == P {
							m.StepsLeft = b - 1
							Fn1062(m, w)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						x = *(*int32)(unsafe.Add(a, uint32(h)+4))
						Q = 0
						if base.B2i32(x == Q)|base.B2i32(x == 25542640) == Q {
							m.StepsLeft = b - 1
							Fn1062(m, x)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if h == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, h)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				aA = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aA)
				m.StepsLeft = b - 1
				Fn8478(m, c+O, l0+O)
				a = m.M
				b = m.StepsLeft
				R = 44
				S = c + R
				aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
				if aB != 2 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(c)+68))
					if i == 0 {
					} else {
						y = *(*int32)(unsafe.Add(a, uint32(i)+8))
						T = 0
						if base.B2i32(y == T)|base.B2i32(y == 25542640) == T {
							m.StepsLeft = b - 1
							Fn1062(m, y)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						z = *(*int32)(unsafe.Add(a, uint32(i)+4))
						U = 0
						if base.B2i32(z == U)|base.B2i32(z == 25542640) == U {
							m.StepsLeft = b - 1
							Fn1062(m, z)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if i == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, i)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				aC = 0
				*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aC)
				m.StepsLeft = b - 1
				Fn8478(m, S, l0+R)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
			*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(aD)
			bf = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			*(*int64)(unsafe.Add(a, uint32(c)+80)) = bf
			bg = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			*(*int64)(unsafe.Add(a, uint32(c)+88)) = bg
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
			*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aE)
			V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
			*(*uint16)(unsafe.Add(a, uint32(c)+98)) = uint16(V)
			if V == 0 {
			} else {
				W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
				*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(W)
				if W == 0 {
				} else {
					aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
					*(*uint16)(unsafe.Add(a, uint32(c)+102)) = uint16(aF)
				}
			}
			aG = 0
			*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
			*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(aH)
			aI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			*(*int32)(unsafe.Add(a, uint32(c)+108)) = aI
		} else {
		}
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+112)) = o
		*(*int32)(unsafe.Add(a, uint32(c))) = 25896136
		*(*int64)(unsafe.Add(a, uint32(c)+120)) = o
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25543456
		X = 132
		A = c + X
		Y = l0 + X
		m.StepsLeft = b - 1
		Fn8478(m, A, Y)
		a = m.M
		b = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(c)+172)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+164)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+264)) = j
		*(*uint8)(unsafe.Add(a, uint32(c)+262)) = uint8(j)
		*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(j)
		aJ = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(aJ)
		*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25837860
		*(*int64)(unsafe.Add(a, uint32(c)+188)) = o
		*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+180)) = 7
		if l0 == c {
		} else {
			if c != l0 {
				Z = 8
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
				if aK != 2 {
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(c)+32))
					if k == 0 {
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(k)+8))
						aa = 0
						if base.B2i32(B == aa)|base.B2i32(B == 25542640) == aa {
							m.StepsLeft = b - 1
							Fn1062(m, B)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						C = *(*int32)(unsafe.Add(a, uint32(k)+4))
						ab = 0
						if base.B2i32(C == ab)|base.B2i32(C == 25542640) == ab {
							m.StepsLeft = b - 1
							Fn1062(m, C)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if k == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, k)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				aL = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aL)
				m.StepsLeft = b - 1
				Fn8478(m, c+Z, l0+Z)
				a = m.M
				b = m.StepsLeft
				ac = 44
				ad = c + ac
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
				if aM != 2 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(c)+68))
					if l == 0 {
					} else {
						D = *(*int32)(unsafe.Add(a, uint32(l)+8))
						ae = 0
						if base.B2i32(D == ae)|base.B2i32(D == 25542640) == ae {
							m.StepsLeft = b - 1
							Fn1062(m, D)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						E = *(*int32)(unsafe.Add(a, uint32(l)+4))
						af = 0
						if base.B2i32(E == af)|base.B2i32(E == 25542640) == af {
							m.StepsLeft = b - 1
							Fn1062(m, E)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if l == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, l)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				aN = 0
				*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aN)
				m.StepsLeft = b - 1
				Fn8478(m, ad, l0+ac)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
			*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(aO)
			bh = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			*(*int64)(unsafe.Add(a, uint32(c)+80)) = bh
			bi = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			*(*int64)(unsafe.Add(a, uint32(c)+88)) = bi
			aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
			*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aP)
			ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
			*(*uint16)(unsafe.Add(a, uint32(c)+98)) = uint16(ag)
			if ag == 0 {
			} else {
				ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
				*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(ah)
				if ah == 0 {
				} else {
					aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
					*(*uint16)(unsafe.Add(a, uint32(c)+102)) = uint16(aQ)
				}
			}
			ai = 0
			*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(ai)
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
			*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(aR)
			aS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			*(*int32)(unsafe.Add(a, uint32(c)+108)) = aS
			*(*int32)(unsafe.Add(a, uint32(d)+140)) = ai
			m.StepsLeft = b - 1
			Fn10180(m, c)
			a = m.M
			b = m.StepsLeft
			aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
			if aT != 2 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(c)+156))
				if n == 0 {
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(n)+8))
					aj = 0
					if base.B2i32(F == aj)|base.B2i32(F == 25542640) == aj {
						m.StepsLeft = b - 1
						Fn1062(m, F)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					G = *(*int32)(unsafe.Add(a, uint32(n)+4))
					ak = 0
					if base.B2i32(G == ak)|base.B2i32(G == 25542640) == ak {
						m.StepsLeft = b - 1
						Fn1062(m, G)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if n == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, n)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			aU = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(aU)
			m.StepsLeft = b - 1
			Fn8478(m, A, Y)
			a = m.M
			b = m.StepsLeft
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
			*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(aV)
			aW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
			aX = *(*int32)(unsafe.Add(a, uint32(c)))
			aY = *(*int32)(unsafe.Add(a, uint32(aX)+200))
			m.StepsLeft = b - 1
			m.T0[aY].(func(*base.Module, int32, int32))(m, c, aW)
			a = m.M
			b = m.StepsLeft
			p = *(*int32)(unsafe.Add(a, uint32(l0)+192))
			if p != 0 {
				aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
				*(*int32)(unsafe.Add(a, uint32(p)+4)) = aZ + 1
			} else {
			}
			al = d + 140
			m.StepsLeft = b - 1
			Fn10175(m, c, l0+196, p, d+68, al)
			a = m.M
			b = m.StepsLeft
			am = 4
			an = d + am
			a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a1 = *(*int32)(unsafe.Add(a, uint32(a0)+192))
			m.StepsLeft = b - 1
			m.T0[a1].(func(*base.Module, int32, int32))(m, an, l0)
			a = m.M
			b = m.StepsLeft
			a2 = *(*int32)(unsafe.Add(a, uint32(c)))
			a3 = *(*int32)(unsafe.Add(a, uint32(a2)+188))
			m.StepsLeft = b - 1
			m.T0[a3].(func(*base.Module, int32, int32, int32))(m, c, an, al)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
			a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if a4&am == 0 {
			} else {
				a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
				ao = a5 - 4
				a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
				ap = a6 - 1
				*(*int32)(unsafe.Add(a, uint32(ao))) = ap
				if ap != 0 {
				} else {
					a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
					aq = a7 - 4
					if aq == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, aq)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a9 = *(*int32)(unsafe.Add(a, uint32(a8)+136))
			m.StepsLeft = b - 1
			ba = m.T0[a9].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			b = m.StepsLeft
			bb = *(*int32)(unsafe.Add(a, uint32(c)))
			bc = *(*int32)(unsafe.Add(a, uint32(bb)+140))
			m.StepsLeft = b - 1
			m.T0[bc].(func(*base.Module, int32, int32))(m, c, ba)
			a = m.M
			b = m.StepsLeft
			bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
			*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(bd)
			be = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+261)))
			*(*uint16)(unsafe.Add(a, uint32(c)+261)) = uint16(be)
		}
	}
	m.G0 = d + 144
	m.StepsLeft = b
	return c
}
func Fn10498(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aC, c, aD, aE, o, p, aF, J, q, r, K, s, L, aG, aH int32
	var aI, N, O, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, d, P, aS int32
	var Q, aT, t, u, aU, v, R, aV, S, aW, T, U, w, x, y, V int32
	var W, X, z, Y, A, aX, j, aY, aZ, Z, a0, aa, a1, ab, ac, a2 int32
	var a3, ad, a4, ae, a5, af, a6, k, a7, a8, ag, a9, ah, ba, ai, bb int32
	var bc, bd, B, g, be, aj, ak, bf, C, D, l, al, bg, E, am, an int32
	var ao, ap, F, bh, aq, ar, as, at, G, au, n, av, h, bi, bj, bk int32
	var bl, bm, bn, aw, bo, bp, ax, ay, az, bq, br, i, H, aA, I, aB int32
	_, _, _ = aD, aR, bq
	e = 0
	aC = m.G0
	c = aC - 80
	m.G0 = c
	m.StepsLeft = b - 1
	aD = Fn8750(m, l0+92, l1, e)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+336)) = uint16(e)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if o < e {
		goto p
	}
	p = o >> 5
q:
	if 0 < p {
		goto r
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if O == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 25879572 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch aM {
	case 0:
		f = 8637602
		goto c
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = aE
	goto q
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if o&2 != 0 {
		goto w
	}
	J = aF
x:
	q = J
	r = e
	K = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	L = base.B2i32(s == 39)
	if s == 24180 {
		goto z
	}
A:
	if r&255 != L {
		goto d
	}
	switch s - 109 {
	case 0:
		goto B
	default:
	case 6:
		goto C
	}
d:
	N = K - 1
	if N != 0 {
		q = q + 2
		r = r ^ L
		K = N
		goto y
	}
	goto s
w:
	J = l0 + 98
	goto x
z:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(aG)
	goto A
C:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(aI)
	goto d
B:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+336)) = uint8(aH)
	goto d
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	l = l0 + 284
	al = 8637602
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	switch bg {
	case 0:
		G = al
		goto f
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = l0 + 307
	D = l0 + 289
	goto e
G:
	C = l0 + 298
	D = l0 + 289
	goto e
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aN != 106 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aO != 97 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aP != 0 {
		goto a
	}
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	m.StepsLeft = b - 1
	aR = Fn8749(m, c+16, 25903392, 0, 10)
	a = m.M
	b = m.StepsLeft
	d = l0 + 156
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+160)))
	if P&1 != 0 {
		goto H
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if Q&1 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	t = base.I32_extend16_s(P)
	if t < 0 {
		goto I
	}
	u = t >> 5
J:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = base.I32_extend16_s(Q)
	if v < 0 {
		goto K
	}
	R = v >> 5
L:
	if u != R {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if t&2 != 0 {
		goto M
	}
	S = aV
N:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v&2 != 0 {
		goto O
	}
	T = aW
P:
	U = u << 1
	w = 0
	if U == w {
		A = w
		goto k
	}
	x = S
	y = T
	V = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if W == X {
		goto R
	}
	A = W - X
k:
	if A != 0 {
		goto b
	}
S:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+338)))
	j = c + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aY&4 == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = aZ - 4
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ab = a1 - 4
	if ab == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
g:
	if aX != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if ac != 0 {
		goto T
	}
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a2&4 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = a3 - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = a5 - 4
	if af == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
h:
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto a
t:
	f = l0 + 289
	goto c
u:
	f = l0 + 289
	goto c
l:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if bb&1 == 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+338)))
	if bc == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if bd == 0 {
		goto V
	}
W:
	ak = 8637602
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch bf {
	case 0:
		C = ak
		D = ak
		goto e
	case 1:
		goto G
	case 2:
		goto F
	default:
		goto v
	}
b:
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a7&4 == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = a8 - 4
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ai = ba - 4
	if ai == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
i:
	goto l
H:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aS&1 != 0 {
		goto S
	}
	goto b
I:
	u = aT
	goto J
K:
	R = aU
	goto L
M:
	S = l0 + 162
	goto N
O:
	T = c + 22
	goto P
R:
	z = 1
	Y = V - z
	if Y != 0 {
		x = x + z
		y = y + z
		V = Y
		goto Q
	}
	A = w
	goto k
T:
	m.StepsLeft = b - 1
	Fn10461(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	goto U
V:
	B = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(152)))
	m.StepsLeft = b - 1
	g = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto m
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	aj = 0
	if base.B2i32(be&3 == aj)|base.B2i32(B == aj) != 0 {
		goto m
	}
	base.MemoryFill(m, g, int32(0), B)
m:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	goto a
n:
	m.StepsLeft = b - 1
	n = Fn8485(m, c+16, D, C, au, 8464560)
	a = m.M
	b = m.StepsLeft
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	m.StepsLeft = b - 1
	h = Fn10465(m, n, c+12)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bi <= av {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25543456
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if br != 2 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if i == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = 0
	if base.B2i32(H == aA)|base.B2i32(H == 25542640) == aA {
		goto Z
	}
aa:
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = 0
	if base.B2i32(I == aB)|base.B2i32(I == 25542640) == aB {
		goto ab
	}
ac:
	if i == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
j:
	goto a
f:
	au = G
	goto n
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if as != 0 {
		goto ad
	}
	at = 8637602
ae:
	G = at
	goto f
E:
	E = *(*int32)(unsafe.Add(a, uint32(l)+28))
	am = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if am == 0 {
		G = al
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if an != 0 {
		goto af
	}
	ao = 8637602
	ap = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ap != 0 {
		goto ag
	}
	F = ao
ah:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bh == 64 {
		goto ai
	}
	aq = F
aj:
	ar = aq
ak:
	au = ar + am
	goto n
af:
	ar = an
	goto ak
ag:
	F = ap
	goto ah
ai:
	aq = ao
	goto aj
ad:
	at = l + as + 19
	goto ae
X:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	m.StepsLeft = b - 1
	Fn10469(m, h, bj+4)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bk != 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bl != 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
o:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aw&1 != 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = base.I32_extend16_s(aw)
	if ax < 0 {
		goto am
	}
	ay = ax >> 5
an:
	az = ay
ao:
	m.StepsLeft = b - 1
	bq = Fn8759(m, d, 0, az, 25903392, 0, -1)
	a = m.M
	b = m.StepsLeft
	goto Y
al:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bo)
	az = 0
	goto ao
am:
	ay = bp
	goto an
Z:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto ac
}
