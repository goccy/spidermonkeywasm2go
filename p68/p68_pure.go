//go:build !arm64 && !amd64

package p68

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p67"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn247(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, t, z, A, d, n, ae, af, I, ag, p, bG, ah, ai, aj int32
	var ak, q, al, J, K, B, am, h, r, an, u, ao, L, N, ap, aq int32
	var ar, as, O, at, P, au, av, Q, aw, R, S, ax, ay, bH, C, az int32
	var aA, aB, aC, aD, aE, bI, aF, aG, aH, c, T, aI, U, V, aJ, aK int32
	var aL, aM, aN, i, W, bJ, aO, f, X, v, aP, Y, Z, aQ, aR, bK int32
	var w, aS, bL, aT, aU, g, aV, aW, bM, aX, aY, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, aZ, a0, bV, j, a1, bW, a2, D, a3, bX, o, s, a4 int32
	var a5, bY, bZ, a6, b0, b1, b2, a7, b3, b4, x, k, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, y, aa, a8, a9, e, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, E, ba, bb, bc, bd, be, cr, bf, F int32
	var bg, bh, cs, bi, ct, bj, cu int32
	var cv, cw, bk, bl, cx, cy, cz, ab, cA, bm, bn, G, cB, cC, bo, cD int64
	var bp, bq, cE, cF, br, bs, bt, bu, bv, bw, bx, cG, cH, cI, cJ, cK int64
	var by, cL, bz, bA, cM, cN, cO, bB, ac, bC, bD, H, bE, ad, cP, cQ int64
	l = 0
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	bk = Fn233(m, cv, cw, l1)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF == l {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = int64(uint64(bk) >> 25)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	y = x & base.I32_wrap_i64(bk)
	aa = l
	a8 = l
	a9 = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(y+k)))
	bC = ac ^ bB&127*72340172838076673
	bD = (bC ^ -1) & (bC - 72340172838076673) & -9187201950435737472
	if base.B2i32(bD == 0) == 0 {
		goto j
	}
k:
	ad = ac & -9187201950435737472
	if a8 == 0 {
		goto l
	}
	E = aa
m:
	if ad&(ac<<1) != 0 {
		goto n
	}
	ba = E
	bb = 1
o:
	bc = a9 + 8
	y = (bc + y) & x
	aa = ba
	a8 = bb
	a9 = bc
	goto i
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = t + 1
	if z != 0 {
		goto p
	}
q:
	bV = m.G0
	j = bV - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 21522636
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 21522664
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	bW = m.G0
	a2 = 16
	D = bW - a2
	m.G0 = D
	a3 = j + 20
	cO = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a3
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = cO
	bX = m.G0
	o = bX - a2
	m.G0 = o
	s = D + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5&a1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+9)))
	m.StepsLeft = b - 1
	Fn535(m, o, 25335264, b2, b3, b4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto h
p:
	A = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = d + 1
	ae = int32(uint32(n) >> 3)
	af = ae * 7
	if uint32(d) < 8 {
		goto s
	}
	I = af
t:
	if uint32(int32(uint32(I)>>1)) < uint32(z) {
		goto u
	}
	if n != 0 {
		goto v
	}
	a0 = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0 - t
	goto b
c:
	goto q
s:
	I = d
	goto t
u:
	ag = I + 1
	if uint32(z) < uint32(ag) {
		goto x
	}
	p = z
y:
	if 15 <= uint32(p) {
		goto z
	}
	ai = 4
	aj = 8
	if uint32(p) < uint32(ai) {
		goto A
	}
	ak = p&aj + aj
B:
	q = ak
C:
	bl = base.I64_extend_i32_u(q) * 11
	if base.I32_wrap_i64(int64(uint64(bl)>>32)) != 0 {
		goto c
	}
	al = base.I32_wrap_i64(bl)
	if 4294967288 < uint32(al) {
		goto c
	}
	J = (al + 7) & -8
	K = q + 8
	B = J + K
	if base.B2i32(uint32(B) < uint32(J))|base.B2i32(2147483640 < uint32(B)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto D
	}
	h = J + am
	if K != 0 {
		goto E
	}
F:
	r = q - 1
	if uint32(q) < 9 {
		goto G
	}
	an = int32(uint32(q)>>3) * 7
H:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto I
	}
	cx = *(*int64)(unsafe.Add(a, uint32(u)))
	cy = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(A)))
	ao = t
	L = u
	N = l
	ab = (cx ^ -1) & -9187201950435737472
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto K
	}
	at = L
	P = N
	G = ab
L:
	au = int32(uint32(base.I32_wrap_i64(base.I64_ctz(G)))>>3) + P
	m.StepsLeft = b - 1
	cB = Fn233(m, cz, cy, u+au*-11-11)
	a = m.M
	b = m.StepsLeft
	av = base.I32_wrap_i64(cB)
	Q = r & av
	cC = *(*int64)(unsafe.Add(a, uint32(h+Q)))
	bo = cC & -9187201950435737472
	if bo == 0 {
		goto M
	}
	ax = Q
	bq = bo
N:
	ay = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bq)))>>3) + ax) & r
	bH = int32(*(*int8)(unsafe.Add(a, uint32(h+ay))))
	if 0 <= bH {
		goto O
	}
	C = ay
P:
	az = int32(uint32(av) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(C+h))) = uint8(az)
	aA = 8
	*(*uint8)(unsafe.Add(a, uint32(h+(C-aA)&r+aA))) = uint8(az)
	aB = -1
	aC = 11
	aD = h + (C^aB)*aC
	aE = u + (au^aB)*aC
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+7))
	*(*int32)(unsafe.Add(a, uint32(aD)+7)) = bI
	cF = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = cF
	aF = ao - 1
	if aF != 0 {
		ao = aF
		L = at
		N = P
		ab = (G - 1) & G
		goto J
	}
	aG = t
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an - aG
	if d == 0 {
		goto b
	}
	aH = (d*11 + 18) & -8
	if d+aH == -9 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u-aH)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	p = ag
	goto y
z:
	if 536870911 < uint32(p) {
		goto c
	}
	bG = base.I32_div_u_s(p<<3, int32(7))
	ah = 1
	q = int32(base.Ui32(int32(-1))>>(uint(base.I32_clz(bG-ah))%32)) + ah
	goto C
A:
	ak = ai
	goto B
D:
	m.StepsLeft = b - 1
	Fn193(m, 8, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.MemoryFill(m, h, int32(255), K)
	goto F
G:
	an = r
	goto H
I:
	aG = 0
	goto Q
K:
	ap = L
	aq = N
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 8
	as = aq + ar
	O = ap + ar
	cA = *(*int64)(unsafe.Add(a, uint32(O)))
	bm = -9187201950435737472
	bn = cA & bm
	if bn == bm {
		ap = O
		aq = as
		goto R
	}
	at = O
	P = as
	G = bn ^ -9187201950435737472
	goto L
M:
	aw = Q
	R = 8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (aw + R) & r
	cD = *(*int64)(unsafe.Add(a, uint32(h+S)))
	bp = cD & -9187201950435737472
	if bp == 0 {
		aw = S
		R = R + 8
		goto S
	}
	ax = S
	bq = bp
	goto N
O:
	cE = *(*int64)(unsafe.Add(a, uint32(h)))
	C = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cE&-9187201950435737472))) >> 3)
	goto P
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = ae + base.B2i32(n&7 != 0)
	if T != 1 {
		goto T
	}
	aM = l
U:
	aN = c + aM
	bx = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = int64(uint64(bx^-1)>>7)&72340172838076673 + (bx | 9187201950435737471)
V:
	if 8 <= uint32(n) {
		goto W
	}
	if n == 0 {
		goto d
	}
	base.MemoryCopy(m, c+8, c, n)
d:
	cH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(A)))
	i = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = c + i
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bJ != 128 {
		goto e
	}
	aO = 11
	f = c + (i^-1)*aO
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cJ = Fn233(m, cI, cH, c+i*-11-aO)
	a = m.M
	b = m.StepsLeft
	X = base.I32_wrap_i64(cJ)
	v = d & X
	cK = *(*int64)(unsafe.Add(a, uint32(c+v)))
	by = cK & -9187201950435737472
	if by == 0 {
		goto Z
	}
	aQ = v
	bA = by
aa:
	aR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bA)))>>3) + aQ) & d
	bK = int32(*(*int8)(unsafe.Add(a, uint32(c+aR))))
	if 0 <= bK {
		goto ab
	}
	w = aR
ac:
	if 8 <= uint32((w-v^(i-v))&d) {
		goto ad
	}
	aX = int32(uint32(X) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aX)
	aY = 8
	*(*uint8)(unsafe.Add(a, uint32(c+d&(i-aY)+aY))) = uint8(aX)
e:
	if i != d {
		i = i + 1
		goto X
	}
	if uint32(d) < 8 {
		goto ae
	}
	aZ = af
af:
	a0 = aZ
	goto w
T:
	aI = T & 1073741822
	U = l
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = c + U
	br = *(*int64)(unsafe.Add(a, uint32(V)))
	bs = -1
	bt = 7
	bu = 72340172838076673
	bv = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(V))) = int64(uint64(br^bs)>>(uint(bt)%64))&bu + (br | bv)
	aJ = V + 8
	bw = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = int64(uint64(bw^bs)>>(uint(bt)%64))&bu + (bw | bv)
	aK = U + 16
	aL = aI - 2
	if aL != 0 {
		aI = aL
		U = aK
		goto ag
	}
	if T&1 == 0 {
		goto V
	}
	aM = aK
	goto U
W:
	cG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n+c))) = cG
	goto d
Z:
	aP = v
	Y = 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = (aP + Y) & d
	cL = *(*int64)(unsafe.Add(a, uint32(c+Z)))
	bz = cL & -9187201950435737472
	if bz == 0 {
		aP = Z
		Y = Y + 8
		goto ah
	}
	aQ = Z
	bA = bz
	goto aa
ab:
	cM = *(*int64)(unsafe.Add(a, uint32(c)))
	w = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cM&-9187201950435737472))) >> 3)
	goto ac
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bP
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bS)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(bR)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(bT)
	goto Y
ad:
	aS = w + c
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = int32(uint32(X) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	aU = 8
	*(*uint8)(unsafe.Add(a, uint32(c+(w-aU)&d+aU))) = uint8(aT)
	g = c + (w^-1)*11
	if bL != 255 {
		goto ai
	}
	aV = 255
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aV)
	aW = 8
	*(*uint8)(unsafe.Add(a, uint32(c+d&(i-aW)+aW))) = uint8(aV)
	bM = *(*int32)(unsafe.Add(a, uint32(f)+7))
	*(*int32)(unsafe.Add(a, uint32(g)+7)) = bM
	cN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cN
	goto e
ae:
	aZ = d
	goto af
r:
	bY = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = int32(uint32(a5) >> 1)
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, o, 25335236, bZ, b0, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return
n:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(k+E))))
	if 0 <= bd {
		goto aj
	}
	bf = bd
	F = E
ak:
	bg = base.I32_wrap_i64(bB) & 127
	*(*uint8)(unsafe.Add(a, uint32(k+F))) = uint8(bg)
	bh = 8
	*(*uint8)(unsafe.Add(a, uint32(k+(F-bh)&x+bh))) = uint8(bg)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs - bf&bi
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct + bi
	bj = k + F*-11 - 11
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+7))
	*(*int32)(unsafe.Add(a, uint32(bj)+7)) = cu
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = cQ
	goto f
j:
	H = bD
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k + (int32(uint32(base.I32_wrap_i64(base.I64_ctz(H)))>>3)+y)&x*-11
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e-11))))
	if b5 != cg {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e-10))))
	if b6 != ch {
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e-9))))
	if b7 != ci {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e-8))))
	if b8 != cj {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e-7))))
	if b9 != ck {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e-6))))
	if ca != cl {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e-5))))
	if cb != cm {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if cc != cn {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	if cd != co {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	if ce != cp {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if cf == cq {
		goto f
	}
a:
	bE = (H - 1) & H
	if base.B2i32(bE == 0) == 0 {
		H = bE
		goto al
	}
	goto k
l:
	if ad == 0 {
		ba = aa
		bb = 0
		goto o
	}
	E = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ad)))>>3) + y) & x
	goto m
aj:
	cP = *(*int64)(unsafe.Add(a, uint32(k)))
	be = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cP&-9187201950435737472))) >> 3)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+be))))
	bf = cr
	F = be
	goto ak
}
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, b4, b, B, C, b5, b6, b7, b8, b9, ak, D, E, ca, al, F int32
	var G, H, I, am, an, ao, J, ap, K, L, cb, d, cc, cd, ce, cf int32
	var cg, aq, ar, i, as, ch, e, at, N, O, P, au, av, Q, aw, ci int32
	var ax, ay, j, az, aA, aB, aC, aD, cj, ck, R, aE, k, aF, aG, aH int32
	var aI, aJ, aK, S, aL, l, T, aM, cl, aN, aO, n, aP, aQ, aR, aS int32
	var aT, cm, cn, o, aU, aV, p, aW, aX, aY, aZ, a0, a1, a2, U, V int32
	var W, co, a3, cp, cq, a4, cr, a5, cs, ct, a6, a7, X, a8, Y, Z int32
	var a9, ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj, cu, cv, bk, aa int32
	var bl, r, bm, bn, bo, bp, s, bq, t, br, bs, bt, cw, cx, bu, cy int32
	var cz, ab, cA, cB, cC, bv, u, v, f, ac, bw, w, bx, cD, cE, cF int32
	var ad, by, bz, cG, cH, bA, bB, bC, ae, af, bD, bE, bF, bG, bH, bI int32
	var x, bJ, bK, bL, bM, bN, cI, cJ, bO, ag, bP, y, bQ, bR, bS, bT int32
	var z, bU, bV, bW, bX, bY, cK, cL, bZ, cM, cN, b0, g, b1, h, ah int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, b2, ai, A, b3, cY, cZ int32
	var c0, c1 int32
	var c2, c3, c4, c5 int64
	aj = 0
	b4 = m.G0
	b = b4 - 48
	m.G0 = b
	B = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(B)
	if C == B {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+19))
	*(*int32)(unsafe.Add(a, uint32(b)+25)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+22))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if b7 == 128 {
		goto b
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+7)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
	ak = 16
	D = b8 | b9<<(uint(ak)%32)
	E = int32(uint32((D+4144959)&(14342874-D))>>2)&2105376 | D
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(E)
	ca = int32(uint32(E) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(ca)
	al = 3
	F = 4 - int32(uint32(base.I32_clz(E))>>(uint(al)%32))
	if uint32(8-int32(uint32(base.I32_wrap_i64(base.I64_clz(c2)))>>(uint(al)%32))) < uint32(F) {
		goto b
	}
	G = 0
	if F == G {
		K = G
		goto i
	}
	H = b + 36
	I = b + 24
	am = F
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an == ao {
		goto n
	}
	K = an - ao
i:
	if K != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(C)
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L != 2 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if cc != 128 {
		f = d
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if cd == 128 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+39)) = ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(cf)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cg)
	aq = b + 8
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	i = b + 36
	as = 0
	ch = m.G0
	e = ch - 16
	at = 1
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	switch N {
	case 0:
		V = N
		W = at
		goto j
	case 1:
		l = as
		goto p
	default:
	}
	O = as
	P = N
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = int32(uint32(P) >> 1)
	av = au + O
	Q = ar + av*7
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aw)
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+3))
	*(*int32)(unsafe.Add(a, uint32(e)+11)) = ci
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(ax)
	ay = aw | ax<<16
	j = 8
	az = 65535
	aA = (ay<<(uint(j)%32) | int32(uint32(ay&65280)>>(uint(j)%32))) & az
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aC = (aB<<(uint(j)%32) | int32(uint32(aB)>>(uint(j)%32))) & az
	if aA != aC {
		goto r
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b+38))))
	R = cj - ck
s:
	if R != 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+11))
	k = 16711935
	aF = 8
	aG = 24
	aH = base.I32_rotr(aE&k, aF) | base.I32_rotr(aE, aG)&k
	aI = *(*int32)(unsafe.Add(a, uint32(i)+3))
	aJ = base.I32_rotr(aI&k, aF) | base.I32_rotr(aI, aG)&k
	aK = base.B2i32(uint32(aJ) < uint32(aH)) - base.B2i32(uint32(aH) < uint32(aJ))
u:
	if 0 < aK {
		goto v
	}
	S = av
w:
	aL = P - au
	if 1 < uint32(aL) {
		O = S
		P = aL
		goto q
	}
	l = S
p:
	T = ar + l*7
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aM)
	cl = *(*int32)(unsafe.Add(a, uint32(T)+3))
	*(*int32)(unsafe.Add(a, uint32(e)+3)) = cl
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aN)
	aO = aM | aN<<16
	n = 8
	aP = 65535
	aQ = (aO<<(uint(n)%32) | int32(uint32(aO&65280)>>(uint(n)%32))) & aP
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aS = (aR<<(uint(n)%32) | int32(uint32(aR)>>(uint(n)%32))) & aP
	if aQ != aS {
		goto x
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b+38))))
	o = cm - cn
y:
	if o != 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+3))
	p = 16711935
	aW = 8
	aX = 24
	aY = base.I32_rotr(aV&p, aW) | base.I32_rotr(aV, aX)&p
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+3))
	a0 = base.I32_rotr(aZ&p, aW) | base.I32_rotr(aZ, aX)&p
	a1 = base.B2i32(uint32(a0) < uint32(aY)) - base.B2i32(uint32(aY) < uint32(a0))
	a2 = 0
	U = base.B2i32(a2 < a1) - base.B2i32(a1 < a2)
A:
	if U == 0 {
		goto B
	}
	V = l + base.B2i32(U == -1)
	W = at
j:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co&1 != 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(cp) <= uint32(a3) {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = cq + a3*3
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cr)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+7)) = uint8(a5)
	if a5 != 128 {
		f = d
		goto d
	}
e:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(cs)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ct)
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a7 = 0
	X = 128
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	switch a8 {
	case 0:
		u = X
		v = aj
		goto f
	case 1:
		r = a7
		goto C
	default:
	}
	Y = a7
	Z = a8
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = int32(uint32(Z) >> 1)
	ba = a9 + Y
	bb = a6 + ba*3
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bb+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bd)
	be = bc | bd<<16
	q = 8
	bf = 65535
	bg = (be<<(uint(q)%32) | int32(uint32(be&65280)>>(uint(q)%32))) & bf
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bi = (bh<<(uint(q)%32) | int32(uint32(bh)>>(uint(q)%32))) & bf
	if bg != bi {
		goto E
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b+46))))
	bk = cu - cv
F:
	if 0 < bk {
		goto G
	}
	aa = ba
H:
	bl = Z - a9
	if 1 < uint32(bl) {
		Y = aa
		Z = bl
		goto D
	}
	r = aa
C:
	bm = a6 + r*3
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bm+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bo)
	bp = bn | bo<<16
	s = 8
	bq = 65535
	t = (bp<<(uint(s)%32) | int32(uint32(bp&65280)>>(uint(s)%32))) & bq
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bs = (br<<(uint(s)%32) | int32(uint32(br)>>(uint(s)%32))) & bq
	if t != bs {
		goto I
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b+46))))
	bu = cw - cx
J:
	if bu != 0 {
		u = X
		v = t
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if uint32(cy) <= uint32(r) {
		u = X
		v = t
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = cz + r*7
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cA == 128 {
		goto K
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ab+6))))
	bv = cB | cC<<16
	u = bv
	v = int32(uint32(bv) >> 8)
f:
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(v)
	*(*uint8)(unsafe.Add(a, uint32(l2)+7)) = uint8(u)
	f = d
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if L != 1 {
		goto L
	}
M:
	w = 128
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if bx != w {
		goto N
	}
	bz = aj
O:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(cH)
	bA = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(f)+52))
	switch bC {
	case 0:
		g = w
		goto c
	case 1:
		y = bB
		goto P
	default:
	}
	ae = bB
	af = bC
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = int32(uint32(af) >> 1)
	bE = bD + ae
	bF = bA + bE*3
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bF+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bH)
	bI = bG | bH<<16
	x = 8
	bJ = 65535
	bK = (bI<<(uint(x)%32) | int32(uint32(bI&65280)>>(uint(x)%32))) & bJ
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bM = (bL<<(uint(x)%32) | int32(uint32(bL)>>(uint(x)%32))) & bJ
	if bK != bM {
		goto R
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+46))))
	bO = cI - cJ
S:
	if 0 < bO {
		goto T
	}
	ag = bE
U:
	bP = af - bD
	if 1 < uint32(bP) {
		ae = ag
		af = bP
		goto Q
	}
	y = ag
P:
	bQ = bA + y*3
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bS)
	bT = bR | bS<<16
	z = 8
	bU = 65535
	bV = (bT<<(uint(z)%32) | int32(uint32(bT&65280)>>(uint(z)%32))) & bU
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bX = (bW<<(uint(z)%32) | int32(uint32(bW)>>(uint(z)%32))) & bU
	if bV != bX {
		goto V
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b+46))))
	bZ = cK - cL
W:
	if bZ != 0 {
		g = w
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if uint32(cM) <= uint32(y) {
		g = w
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)+60))
	b0 = *(*int32)(unsafe.Add(a, uint32(cN+y*7)))
	if b0&255 != 128 {
		g = b0
		goto c
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = 1
	ap = am - J
	if ap != 0 {
		H = H + J
		I = I + J
		am = ap
		goto m
	}
	K = G
	goto i
o:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = cb
	goto d
r:
	if uint32(aA) < uint32(aC) {
		goto X
	}
	aD = 1
Y:
	R = aD
	goto s
X:
	aD = -1
	goto Y
t:
	aK = R
	goto u
v:
	S = O
	goto w
x:
	if uint32(aQ) < uint32(aS) {
		goto Z
	}
	aT = 1
aa:
	o = aT
	goto y
Z:
	aT = -1
	goto aa
z:
	aU = 0
	U = base.B2i32(aU < o) - base.B2i32(o < aU)
	goto A
B:
	V = l
	W = 0
	goto j
K:
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if uint32(bg) < uint32(bi) {
		goto ab
	}
	bj = 1
ac:
	bk = bj
	goto F
ab:
	bj = -1
	goto ac
G:
	aa = Y
	goto H
I:
	if uint32(t) < uint32(bs) {
		goto ad
	}
	bt = 1
ae:
	bu = bt
	goto J
ad:
	bt = -1
	goto ae
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(L)
	b3 = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b3)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(cY)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+25)) = uint16(cZ)
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c5
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c1
	m.G0 = b + 48
	m.StepsLeft = c
	return
k:
	ai = b2
	A = b + 21
	goto g
L:
	bw = 128
	if ac&255 == bw {
		b2 = bw
		goto k
	}
	goto M
l:
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(ah)
	cO = int32(uint32(ah) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(h)
	if ac&255 != 128 {
		goto af
	}
	if h&255 == 128 {
		goto h
	}
	ai = h
	A = b + 21
	goto g
N:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(cD)
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(bx)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(cE)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cF)
	m.StepsLeft = c - 1
	ad = Fn474(m, f+24, b+36)
	a = m.M
	c = m.StepsLeft
	by = int32(uint32(ad) >> 8)
	if ad&255 != 128 {
		h = ad
		ah = by
		goto l
	}
	bz = by
	goto O
c:
	if g&255 == 128 {
		goto ag
	}
	b1 = int32(uint32(g) >> 8)
ah:
	h = g
	ah = b1
	goto l
R:
	if uint32(bK) < uint32(bM) {
		goto ai
	}
	bN = 1
aj:
	bO = bN
	goto S
ai:
	bN = -1
	goto aj
T:
	ag = ae
	goto U
V:
	if uint32(bV) < uint32(bX) {
		goto ak
	}
	bY = 1
al:
	bZ = bY
	goto W
ak:
	bY = -1
	goto al
ag:
	b1 = bz
	goto ah
h:
	cX = 128
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(cX)
	b2 = h
	goto k
a:
	ai = ac
	A = l2 + 4
	goto g
af:
	if h&255 == 128 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cP != cQ {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if cR != cS {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if cT != cU {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if cV != cW {
		goto a
	}
	goto h
	goto h
}
func Fn277(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aQ, b, d, aR, w, x, aS, aT, y, z, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, A, a8, a9, ba, B, C, D, bb int32
	var bc, E, F, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, G, bo int32
	var bp, g, bq, br, H, I, J, p, q, K, L, N, O, P, Q, h int32
	var R, S, T, U, V, bs, bt, W, r, X, bu, bv, bw, i, bx, by int32
	var Y, Z, aa, s, t, ab, ac, ad, ae, af, ag, j, ah, ai, aj, ak int32
	var al, bz, bA, am, u, an, bB, bC, ao, ap, bD, bE, aq, ar, bF, bG int32
	var bH, bI, bJ, bK, bL, as, bM, bN, bO, at, bP, bQ, bR, k, au, av int32
	var aw, ax, l, ay, az, aA, aB, aC, bS, bT, bU, bV, e, bW, bX, bY int32
	var bZ, b0, b1, b2, aD, v, aE, b3, b4, b5, n, aF, aG, aH, aI, o int32
	var aJ, aK, aL, aM, aN, b6, b7, b8, b9, f, ca, cb, cc, cd, ce, cf int32
	var cg, aO, aP int32
	var ch, ci, cj, ck, cl, cm, cn, co int64
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	d = l0 + 32
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	switch aR - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	x = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(x)
	if w != x {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	z = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(z)
	if y != z {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn475(m, b, aW, d)
	a = m.M
	c = m.StepsLeft
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aX != 128 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if a4 == 128 {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if a5 != 128 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a7)
	A = l0 + 39
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	B = Fn474(m, ba+24, b)
	a = m.M
	c = m.StepsLeft
	if B&255 == 128 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+35)) = B
g:
	aP = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aP)
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(l0)+42)) = co
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
f:
	aO = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aO)
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(l0)+42)) = cn
	goto a
c:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+35)) = cg
	goto f
r:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cb == 128 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cc != f&255 {
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if cd != int32(uint32(f)>>8)&255 {
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ce != int32(uint32(f)>>16)&255 {
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cf == int32(uint32(f)>>24) {
		goto f
	}
	goto c
d:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ca != 128 {
		goto c
	}
	goto f
h:
	aF = H + n*3
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aF+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aH)
	aI = aG | aH<<16
	o = 8
	aJ = 65535
	aK = (aI<<(uint(o)%32) | int32(uint32(aI&65280)>>(uint(o)%32))) & aJ
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	aM = (aL<<(uint(o)%32) | int32(uint32(aL)>>(uint(o)%32))) & aJ
	if aK != aM {
		goto s
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if b6-b7 != 0 {
		goto d
	}
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if uint32(b8) <= uint32(n) {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b9+n*7)))
	if f&255 != 128 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+42)) = cm
	b5 = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b5)
	goto a
u:
	v = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(v)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(v)
	if aE == v {
		goto a
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+29)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(b3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aE)
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	b4 = 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(l0)+50)) = cl
	goto i
b:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b1)
	b2 = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(b2)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+35)) = aD
	if aD&255 != 128 {
		goto i
	}
	goto a
j:
	au = Y + k*3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aw)
	ax = av | aw<<16
	l = 8
	ay = 65535
	az = (ax<<(uint(l)%32) | int32(uint32(ax&65280)>>(uint(l)%32))) & ay
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	aB = (aA<<(uint(l)%32) | int32(uint32(aA)>>(uint(l)%32))) & ay
	if az != aB {
		goto v
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if bS-bT != 0 {
		goto b
	}
w:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if uint32(bU) <= uint32(k) {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+60))
	e = *(*int32)(unsafe.Add(a, uint32(bV+k*7)))
	if e&255 == 128 {
		goto x
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if bW == 128 {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if bX != e&255 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bY != int32(uint32(e)>>8)&255 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	if bZ != int32(uint32(e)>>16)&255 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if b0 == int32(uint32(e)>>24) {
		goto u
	}
	goto b
q:
	bP = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(bP)
	bQ = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bR)
	goto a
m:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	ap = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(ap)
	if ao != ap {
		goto y
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	ar = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ar)
	if aq != ar {
		goto z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bH != 117 {
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if bI != 110 {
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if bJ != 100 {
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if bK != 128 {
		goto e
	}
	bL = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bL)
	goto a
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	D = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(D)
	if C != D {
		goto A
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	F = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(F)
	if E != F {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn475(m, b, bf, d)
	a = m.M
	c = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg != 128 {
		goto C
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if bn != 128 {
		goto D
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bu != 117 {
		goto k
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if bv != 110 {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if bw == 100 {
		goto E
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(by)
	Y = *(*int32)(unsafe.Add(a, uint32(i)+48))
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(i)+52))
	switch aa {
	case 0:
		goto b
	case 1:
		k = Z
		goto j
	default:
	}
	s = Z
	t = aa
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = int32(uint32(t) >> 1)
	ac = ab + s
	ad = Y + ac*3
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(af)
	ag = ae | af<<16
	j = 8
	ah = 65535
	ai = (ag<<(uint(j)%32) | int32(uint32(ag&65280)>>(uint(j)%32))) & ah
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ak = (aj<<(uint(j)%32) | int32(uint32(aj)>>(uint(j)%32))) & ah
	if ai != ak {
		goto G
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	am = bz - bA
H:
	if 0 < am {
		goto I
	}
	u = ac
J:
	an = t - ab
	if 1 < uint32(an) {
		s = u
		t = an
		goto F
	}
	k = u
	goto j
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+51))
	*(*int32)(unsafe.Add(a, uint32(l0)+1)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+54))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+43))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+46))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV
	goto a
p:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+35)) = a0
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+7)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+39)) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(a2)
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a3 = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(l0)+42)) = ch
	goto a
A:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+51))
	*(*int32)(unsafe.Add(a, uint32(l0)+1)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+54))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	goto a
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(E)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+43))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+46))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
	goto a
C:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+35)) = bj
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+7)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+39)) = uint16(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bl)
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bm = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(l0)+42)) = ci
	goto a
D:
	G = l0 + 39
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(bp)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(br)
	H = *(*int32)(unsafe.Add(a, uint32(g)+48))
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)+52))
	switch J {
	case 0:
		goto d
	case 1:
		n = I
		goto h
	default:
	}
	p = J
	q = I
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = int32(uint32(p) >> 1)
	L = K + q
	N = H + L*3
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(P)
	Q = O | P<<16
	h = 8
	R = 65535
	S = (Q<<(uint(h)%32) | int32(uint32(Q&65280)>>(uint(h)%32))) & R
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	U = (T<<(uint(h)%32) | int32(uint32(T)>>(uint(h)%32))) & R
	if S != U {
		goto L
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	W = bs - bt
M:
	if 0 < W {
		goto N
	}
	r = L
O:
	X = p - K
	if 1 < uint32(X) {
		p = X
		q = r
		goto K
	}
	n = r
	goto h
L:
	if uint32(S) < uint32(U) {
		goto P
	}
	V = 1
Q:
	W = V
	goto M
P:
	V = -1
	goto Q
N:
	r = q
	goto O
E:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if bB == 128 {
		goto a
	}
	bC = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(bC)
	goto a
G:
	if uint32(ai) < uint32(ak) {
		goto R
	}
	al = 1
S:
	am = al
	goto H
R:
	al = -1
	goto S
I:
	u = s
	goto J
y:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ao)
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+51))
	*(*int32)(unsafe.Add(a, uint32(l0)+1)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+54))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	goto a
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aq)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+43))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+46))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	goto a
e:
	as = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(as)
	bM = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if bO == as {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+42)) = cj
	at = 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(at)
	ck = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(l0)+50)) = ck
	goto a
v:
	if uint32(az) < uint32(aB) {
		goto T
	}
	aC = 1
U:
	if aC != 0 {
		goto b
	}
	goto w
T:
	aC = -1
	goto U
x:
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(aK) < uint32(aM) {
		goto V
	}
	aN = 1
W:
	if aN != 0 {
		goto d
	}
	goto t
V:
	aN = -1
	goto W
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var q, G, bK, c, bL, bM, bN, bO, bP, bQ, bR, bS, au, bT, bU, s int32
	var t, av, bV, aw, ax, l, ay, u, bW, h, v, az, H, j, A, B int32
	var C, aA, bX, bY, I, bZ, J, aB, aC, b0, D, aD, K, aE, b1, L int32
	var b2, N, b3, O, w, E, b4, aF, x, b5, y, z, aG, b6, aH, aI int32
	var P, aJ, aK, Q, aL, R, b7, S, T, aM, aN, U, aO, V, aP, b8 int32
	var aQ, aR, aS, aT, aU, p, o, aV, W, aW, X, b9, Y, Z, aX, aY int32
	var ca, aa, cb, aZ, a0, cc, a1, a2, cd, a3, a4, ce, a5, a6, cf, a7 int32
	var a8, cg, a9, i, ba, bb, bc, ab, ac, bd, be, ch, ad, bf, bg, r int32
	var ci, cj, bh, e, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, bi, f, ae, af, ag, bj, bk, bl, ah, bm, ai, bn int32
	var cA, bo, aj, ak, al, cB, bp, bq, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, br, g, am, an, ao, bs, bt, bu, ap int32
	var bv, aq, bw, cR, k, bx, ar, by, bz, bA, as, bB, cS, F, cT, bC int32
	var bD, bE, bF, bG, cU, cV, cW int32
	var cX, cY, at, cZ, c0, bH, n, d, bI, bJ, c1, c2, c3, c4, c5, c6 int64
	q = l4
	G = l5
	bK = m.G0
	c = bK - 32
	m.G0 = c
	if uint32(l3-134217729) <= 4026531838 {
		goto v
	}
	if l1 == 0 {
		k = l3
		goto f
	}
	switch l2 - 2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	case 4:
		goto z
	}
g:
	au = l6 + 4
	bT = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bT == 0 {
		goto A
	}
	s = au
B:
	if l2 == 0 {
		goto a
	}
	t = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = l1 + t
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bV != 45 {
		goto D
	}
	ax = t + 1
	l = l1 + ax
	ay = l2 - ax
	if ay == 0 {
		goto E
	}
	u = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u+av+1))))
	if bW == 45 {
		h = u
		goto p
	}
	if u+(t-l2+2) != 0 {
		u = u + 1
		goto F
	}
	h = ay
p:
	v = c + 8
	if h == 0 {
		goto k
	}
	az = h - 7
	if uint32(az) <= uint32(h) {
		goto G
	}
	H = 0
H:
	j = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	B = base.I32_extend8_s(A)
	if 0 <= B {
		goto J
	}
	n = 1103806595072
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))))
	switch bZ - 2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		d = n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = d | base.I64_extend_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 == 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	switch z {
	case 0:
		goto a
	case 1:
		goto O
	default:
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aH = b6
P:
	switch aH&255 - 43 {
	case 0:
		goto Q
	default:
		p = y
		o = z
	case 2:
		goto R
	}
S:
	if 8 <= uint32(o) {
		goto T
	}
	if o == 0 {
		goto U
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = ca - 48
	if 9 < uint32(aa) {
		goto a
	}
	if o == 1 {
		i = aa
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aZ = cb - 48
	if 9 < uint32(aZ) {
		goto a
	}
	a0 = aZ + aa*10
	if o == 2 {
		i = a0
		goto e
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	a1 = cc - 48
	if 9 < uint32(a1) {
		goto a
	}
	a2 = a1 + a0*10
	if o == 3 {
		i = a2
		goto e
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	a3 = cd - 48
	if 9 < uint32(a3) {
		goto a
	}
	a4 = a3 + a2*10
	if o == 4 {
		i = a4
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	a5 = ce - 48
	if 9 < uint32(a5) {
		goto a
	}
	a6 = a5 + a4*10
	if o == 5 {
		i = a6
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	a7 = cf - 48
	if 9 < uint32(a7) {
		goto a
	}
	a8 = a7 + a6*10
	if o == 6 {
		i = a8
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	a9 = cg - 48
	if 9 < uint32(a9) {
		goto a
	}
	i = a9 + a8*10
e:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	switch bc {
	case 0:
		goto a
	case 1:
		bg = bb
		goto V
	default:
	}
	ab = bb
	ac = bc
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(uint32(ac) >> 1)
	be = bd + ab
	ch = *(*int32)(unsafe.Add(a, uint32(ba+be*22)))
	if i < ch {
		goto X
	}
	ad = be
Y:
	bf = ac - bd
	if 1 < uint32(bf) {
		ab = ad
		ac = bf
		goto W
	}
	bg = ad
V:
	r = ba + bg*22
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if ci != i {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(r)+7))
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(r)+14))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c2
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cj)
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | c3<<32 | c4<<40
	bh = 0
	e = c + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck == bh {
		f = bh
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cl == 0 {
		f = 1
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cm == 0 {
		f = 2
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if cn == 0 {
		f = 3
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if co == 0 {
		f = 4
		goto c
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cp == 0 {
		f = 5
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if cq == 0 {
		f = 6
		goto c
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if cr == 0 {
		f = 7
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cs == 0 {
		f = 8
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ct == 0 {
		f = 9
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if cu == 0 {
		f = 10
		goto c
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if cv == 0 {
		f = 11
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cw == 0 {
		f = 12
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if cx == 0 {
		f = 13
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if cy == 0 {
		f = 14
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if cz != 0 {
		goto Z
	}
	bi = 15
aa:
	f = bi
c:
	if f != l2 {
		goto a
	}
	ae = 0
	if l2 == ae {
		ai = ae
		goto q
	}
	af = e
	ag = l1
	bj = l2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bk == bl {
		goto ac
	}
	ai = bk - bl
q:
	if ai != 0 {
		goto a
	}
	k = l3 + i - 1
f:
	bx = 8
	ar = int32(uint32(q) >> (uint(bx) % 32))
	by = 16
	bz = int32(uint32(q) >> (uint(by) % 32))
	bA = int32(uint32(q) >> 24)
	as = bz&255 | bA<<(uint(bx)%32)
	switch int32(uint32(base.I32_clz(q&65535|as<<(uint(by)%32))) >> 3) {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
l:
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	cW = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cW)
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 21523944
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 576460756464173056
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bL)
	goto h
r:
	k = 1 - l3
	goto f
af:
	k = l3 + 1911
	goto f
ag:
	k = l3 + 1867
	goto f
ah:
	k = l3 + 1925
	goto f
z:
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	c0 = int64(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	bH = cZ | c0<<32
	if bH == 122494403567988 {
		goto af
	}
	if bH != 115884448900456 {
		goto g
	}
	k = l3 + 1988
	goto f
y:
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	at = cX | cY<<32
	if at == 452756858221 {
		goto ag
	}
	if at == 418615617651 {
		goto ah
	}
	if at != 418615223666 {
		goto g
	}
	k = l3 + 2018
	goto f
x:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bQ != 98 {
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bR != 99 {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if bS == 101 {
		goto r
	}
	goto g
w:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bM - 97 {
	case 0:
		goto ai
	case 1:
	case 2:
		goto aj
	default:
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bP != 99 {
		goto g
	}
	goto r
aj:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bO != 101 {
		goto g
	}
	k = l3
	goto f
ai:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bN != 100 {
		goto g
	}
	k = l3
	goto f
A:
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	s = bU
	goto B
a:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bn == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = c + 8 | 1
	aj = bn * 22
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aj + cA
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak-16))))
	if al == 128 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak-22)))
	bp = ak - 15
	c5 = *(*int64)(unsafe.Add(a, uint32(bp)+7))
	*(*int64)(unsafe.Add(a, uint32(bo)+7)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = c6
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(al)
	bq = 0
	if al == bq {
		g = bq
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if cC == 0 {
		g = 1
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if cD == 0 {
		g = 2
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if cE == 0 {
		g = 3
		goto d
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cF == 0 {
		g = 4
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if cG == 0 {
		g = 5
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if cH == 0 {
		g = 6
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if cI == 0 {
		g = 7
		goto d
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cJ == 0 {
		g = 8
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if cK == 0 {
		g = 9
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cL == 0 {
		g = 10
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if cM == 0 {
		g = 11
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cN == 0 {
		g = 12
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if cO == 0 {
		g = 13
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if cP == 0 {
		g = 14
		goto d
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if cQ != 0 {
		goto al
	}
	br = 15
am:
	g = br
d:
	if g == l2 {
		goto an
	}
ao:
	bw = aj - 22
	if bw != 0 {
		aj = bw
		goto ak
	}
s:
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cR)
	goto h
D:
	aw = t + 1
	if l2 != aw {
		t = aw
		goto C
	}
	goto a
E:
	h = 0
	goto p
k:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto N
G:
	H = az
	goto H
i:
	if uint32(x) < uint32(h) {
		j = x
		goto I
	}
	goto k
m:
	if uint32(h) <= uint32(w) {
		x = w
		goto i
	}
	E = w
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(l+E))))
	if b4 < 0 {
		x = E
		goto i
	}
	aF = E + 1
	if h != aF {
		E = aF
		goto ap
	}
	goto k
aq:
	x = j + 1
	goto i
J:
	if ((l+3)&-4-l-j)&3 != 0 {
		goto aq
	}
	if uint32(H) <= uint32(j) {
		w = j
		goto m
	}
	C = j
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = l + C
	bX = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if (bX|bY)&-2139062144 != 0 {
		w = C
		goto m
	}
	I = C + 8
	if uint32(I) < uint32(H) {
		C = I
		goto ar
	}
	w = I
	goto m
n:
	x = O + 1
	goto i
j:
	N = j + 2
	if uint32(h) <= uint32(N) {
		d = 0
		goto b
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(l+N))))
	if b3 <= -65 {
		O = N
		goto n
	}
	d = 2203318222848
	goto b
as:
	K = int32(*(*int8)(unsafe.Add(a, uint32(l+aC))))
	switch A - 240 {
	case 0:
		goto at
	default:
	case 4:
		goto au
	}
	if 2 < uint32((B+15)&255) {
		d = n
		goto b
	}
	if K < -64 {
		goto o
	}
	d = n
	goto b
av:
	D = int32(*(*int8)(unsafe.Add(a, uint32(l+aB))))
	aD = A - 224
	if aD != 0 {
		goto aw
	}
	if D&-32 == -96 {
		goto j
	}
	d = n
	goto b
ax:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(l+J))))
	if -65 < b0 {
		d = n
		goto b
	}
	O = J
	goto n
M:
	aC = j + 1
	if uint32(aC) < uint32(h) {
		goto as
	}
	d = 0
	goto b
L:
	aB = j + 1
	if uint32(aB) < uint32(h) {
		goto av
	}
	d = 0
	goto b
K:
	J = j + 1
	if uint32(J) < uint32(h) {
		goto ax
	}
	d = 0
	goto b
ay:
	if 12 <= uint32((B+31)&255) {
		goto az
	}
	if D < -64 {
		goto j
	}
	d = n
	goto b
aA:
	if -97 < D {
		d = n
		goto b
	}
	goto j
aw:
	if aD == 13 {
		goto aA
	}
	goto ay
az:
	if B&-2 != -18 {
		d = n
		goto b
	}
	if D < -64 {
		goto j
	}
	d = n
	goto b
o:
	aE = j + 2
	if uint32(h) <= uint32(aE) {
		goto aB
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(l+aE))))
	if -65 < b1 {
		goto aC
	}
	L = j + 3
	if uint32(h) <= uint32(L) {
		d = 0
		goto b
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(l+L))))
	if b2 < -64 {
		O = L
		goto n
	}
	d = 3302829850624
	goto b
au:
	if -113 < K {
		d = n
		goto b
	}
	goto o
at:
	if uint32((K+112)&255) < 48 {
		goto o
	}
	d = n
	goto b
aB:
	d = 0
	goto b
aC:
	d = 2203318222848
	goto b
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch aG - 43 {
	case 0, 2:
		goto a
	default:
		aH = aG
		goto P
	}
Q:
	aU = 1
	p = y + aU
	o = z - aU
	goto S
R:
	aI = 1
	P = z - aI
	aJ = y + aI
	if 9 <= uint32(z) {
		goto aD
	}
	U = 0
	if P == U {
		i = U
		goto e
	}
	aO = U
	V = aJ
	aP = P
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aQ = b8 - 48
	if 9 < uint32(aQ) {
		goto a
	}
	aR = 1
	aS = aO*10 - aQ
	aT = aP - aR
	if aT != 0 {
		aO = aS
		V = V + aR
		aP = aT
		goto aE
	}
	i = aS
	goto e
aD:
	aK = 0
	Q = aJ
	aL = P
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = base.I64_extend_i32_s(aK) * 10
	R = base.I32_wrap_i64(bI)
	if base.I32_wrap_i64(int64(uint64(bI)>>32)) != R>>31 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = b7 - 48
	if 9 < uint32(S) {
		goto a
	}
	T = R - S
	if base.B2i32(T < R)^base.B2i32(0 < S) != 0 {
		goto a
	}
	aM = 1
	aN = aL - aM
	if aN != 0 {
		aK = T
		Q = Q + aM
		aL = aN
		goto aF
	}
	i = T
	goto e
T:
	aV = 0
	W = p
	aW = o
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = base.I64_extend_i32_s(aV) * 10
	X = base.I32_wrap_i64(bJ)
	if base.I32_wrap_i64(int64(uint64(bJ)>>32)) != X>>31 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = b9 - 48
	if 9 < uint32(Y) {
		goto a
	}
	Z = Y + X
	if base.B2i32(Y < 0)^base.B2i32(Z < X) != 0 {
		goto a
	}
	aX = 1
	aY = aW - aX
	if aY != 0 {
		aV = Z
		W = W + aX
		aW = aY
		goto aG
	}
	i = Z
	goto e
U:
	i = 0
	goto e
X:
	ad = ab
	goto Y
Z:
	bi = 16
	goto aa
ac:
	ah = 1
	bm = bj - ah
	if bm != 0 {
		af = af + ah
		ag = ag + ah
		bj = bm
		goto ab
	}
	ai = ae
	goto q
aH:
	k = l3 + cB - 1
	goto f
al:
	br = 16
	goto am
an:
	am = 0
	if l2 == am {
		aq = am
		goto t
	}
	an = c + 8
	ao = l1
	bs = l2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bt == bu {
		goto aJ
	}
	aq = bt - bu
t:
	if aq == 0 {
		goto aH
	}
	goto ao
aJ:
	ap = 1
	bv = bs - ap
	if bv != 0 {
		an = an + ap
		ao = ao + ap
		bs = bv
		goto aI
	}
	aq = am
	goto t
aK:
	F = bB - 16
	if F&255 == 2 {
		goto aL
	}
	bE = int32(uint32(F&8)>>3) ^ F | 30
aM:
	bF = 255
	bG = bE & bF
	if uint32(bG) <= uint32((G-1)&bF) {
		goto aN
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	cV = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cV)
	goto h
u:
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	cS = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cS)
	goto h
ae:
	if q&255 != 77 {
		goto l
	}
	bB = bz + ar*10
	if 243 < uint32((bB-29)&255) {
		goto aK
	}
	goto u
ad:
	if q&255 != 77 {
		goto l
	}
	if bA == 76 {
		goto u
	}
	goto l
aL:
	cT = base.I32_rem_s(k, int32(25))
	if cT != 0 {
		goto aO
	}
	bC = 15
aP:
	if bC&k != 0 {
		goto aQ
	}
	bD = 29
aR:
	bE = bD
	goto aM
aO:
	bC = 3
	goto aP
aQ:
	bD = 28
	goto aR
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 21523948
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G & 255
	goto h
}
func Fn861(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, u, ah, e, ai, aj, v, G, ak, al, w, x, am, an, H int32
	var ao, ap, y, aq, f, ar, as, z, I, at, au, A, B, av, aw, J int32
	var K, L, N, O, g, ax, ay, P, C, Q, az, R, aA, c, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, h, S, aK, aL, aM, aN, aO, i, T int32
	var aP, aQ, aR, aS, aT, j, U, aU, aV, aW, aX, aY, k, V, aZ, a0 int32
	var a1, a2, D, W, a3, a4, a5, l, X, a6, a7, a8, a9, ba, E, Y int32
	var bb, bc, bd, n, Z, be, bf, bg, bh, bi, o, aa, bj, bk, bl, bm int32
	var bn, p, ab, bo, bp, bq, br, bs, q, ac, bt, bu, bv, bw, bx, r int32
	var ad, by, bz, bA, bB, bC, s, ae, bD, bE, bF, bG, bH, t, F, bI int32
	var bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, bS int32
	var bT int64
	_, _, _ = al, au, ax
	af = base.AtomicLoad32_8u(m, int32(25947004), int32(0))
	if af&1 != 0 {
		goto a
	}
	ag = 25947004
	u = 0
	ah = m.G0
	e = ah - 32
	m.G0 = e
	ai = base.AtomicLoad32_8u(m, ag, u)
	if ai == u {
		goto d
	}
	H = u
e:
	m.G0 = e + 32
	if H == 0 {
		goto a
	}
	ao = base.AtomicLoad32_8u(m, int32(25947320), int32(0))
	if ao&1 != 0 {
		goto b
	}
	ap = 25947320
	y = 0
	aq = m.G0
	f = aq - 32
	m.G0 = f
	ar = base.AtomicLoad32_8u(m, ap, y)
	if ar == y {
		goto f
	}
	J = y
g:
	m.G0 = f + 32
	if J == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	if K == 0 {
		goto h
	}
	N = K
i:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	if O == 32 {
		goto j
	}
	P = N
	C = O
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = C + 1
	Q = P + C<<2
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 189
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	az = 25947320
	R = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	aB = 1
	base.AtomicStore32_8(m, az, R, aB)
	m.StepsLeft = b - 1
	aC = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aC == R {
		goto m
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
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b
	return bS
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	aj = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto o
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if v&2 != 0 {
		goto p
	}
	x = v
q:
	if x != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	an = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto n
	}
	H = base.B2i32(x != 1)
	goto e
p:
	G = v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = G | 4
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(ak)
	m.StepsLeft = b - 1
	al = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if w&2 != 0 {
		G = w
		goto t
	}
	x = w
	goto q
r:
	am = 2
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(am)
	goto s
b:
	aH = int32(*(*int8)(unsafe.Add(a, _consts[7])))
	if aH < 0 {
		goto u
	}
	aJ = 6
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(aJ)
	h = 25947152
v:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(S)
	aK = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	aM = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	if aM < S {
		goto w
	}
	aO = 6
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(aO)
	i = 25947164
x:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(T)
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	aR = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if aR < T {
		goto y
	}
	aT = 7
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(aT)
	j = 25947176
z:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(U)
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(j)+3)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	aW = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if aW < U {
		goto A
	}
	aY = 9
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(aY)
	k = 25947188
B:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(V)
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aZ)
	bT = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bT
	a0 = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	if a0 < V {
		goto C
	}
	a2 = 8
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(a2)
	D = 25947200
D:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(D))) = 8746382398334527572
	a3 = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if a3 < W {
		goto E
	}
	a5 = 6
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(a5)
	l = 25947212
F:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(X)
	a6 = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	a8 = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	if a8 < X {
		goto G
	}
	ba = 8
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(ba)
	E = 25947224
H:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(E))) = 8746382394089824595
	bb = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if bb < Y {
		goto I
	}
	bd = 3
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(bd)
	n = 25947236
J:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(Z)
	be = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(be)
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bf)
	bg = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	if bg < Z {
		goto K
	}
	bi = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bi)
	o = 25947248
L:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(aa)
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bk)
	bl = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	if bl < aa {
		goto M
	}
	bn = 3
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(bn)
	p = 25947260
N:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(ab)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bp)
	bq = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	if bq < ab {
		goto O
	}
	bs = 3
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(bs)
	q = 25947272
P:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(ac)
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bt)
	bu = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bu)
	bv = int32(*(*int8)(unsafe.Add(a, _consts[36])))
	if bv < ac {
		goto Q
	}
	bx = 3
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bx)
	r = 25947284
R:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(ad)
	by = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(by)
	bz = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bz)
	bA = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	if bA < ad {
		goto S
	}
	bC = 3
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(bC)
	s = 25947296
T:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(ae)
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bE)
	bF = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	if bF < ae {
		goto U
	}
	bH = 3
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(bH)
	t = 25947308
V:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(F)
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(bI)
	bJ = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bJ)
	*(*int32)(unsafe.Add(a, _consts[3])) = 25947152
	bK = 25947004
	bL = m.G0
	d = bL - 48
	m.G0 = d
	bM = 1
	base.AtomicStore32_8(m, bK, F, bM)
	m.StepsLeft = b - 1
	bN = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bN == F {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	as = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto Y
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if z&2 != 0 {
		goto Z
	}
	B = z
aa:
	if B != 1 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	aw = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto X
	}
	J = base.B2i32(B != 1)
	goto g
Z:
	I = z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = I | 4
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(at)
	m.StepsLeft = b - 1
	au = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if A&2 != 0 {
		I = A
		goto ad
	}
	B = A
	goto aa
ab:
	av = 2
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(av)
	goto ac
h:
	L = 25948596
	*(*int32)(unsafe.Add(a, _consts[5])) = L
	N = L
	goto i
j:
	m.StepsLeft = b - 1
	g = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto l
	}
	ax = 25948588
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, _consts[5])) = g
	P = g
	C = 0
	goto k
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(aE)
	m.StepsLeft = b - 1
	aF = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto af
	}
	if aD&4 != 0 {
		goto ag
	}
ah:
	m.G0 = c + 48
	goto b
ag:
	m.StepsLeft = b - 1
	aG = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto ae
	}
	goto ah
u:
	*(*int32)(unsafe.Add(a, _consts[46])) = 6
	aI = *(*int32)(unsafe.Add(a, _consts[47]))
	h = aI
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[48])) = 6
	aN = *(*int32)(unsafe.Add(a, _consts[49]))
	i = aN
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[50])) = 7
	aS = *(*int32)(unsafe.Add(a, _consts[51]))
	j = aS
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[52])) = 9
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	k = aX
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[54])) = 8
	a1 = *(*int32)(unsafe.Add(a, _consts[55]))
	D = a1
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[56])) = 6
	a4 = *(*int32)(unsafe.Add(a, _consts[57]))
	l = a4
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
	E = a9
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[60])) = 3
	bc = *(*int32)(unsafe.Add(a, _consts[61]))
	n = bc
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[62])) = 3
	bh = *(*int32)(unsafe.Add(a, _consts[63]))
	o = bh
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[64])) = 3
	bm = *(*int32)(unsafe.Add(a, _consts[65]))
	p = bm
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[66])) = 3
	br = *(*int32)(unsafe.Add(a, _consts[67]))
	q = br
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[68])) = 3
	bw = *(*int32)(unsafe.Add(a, _consts[69]))
	r = bw
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[70])) = 3
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
	s = bB
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[72])) = 3
	bG = *(*int32)(unsafe.Add(a, _consts[73]))
	t = bG
	goto V
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bP = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(bP)
	m.StepsLeft = b - 1
	bQ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		goto aj
	}
	if bO&4 != 0 {
		goto ak
	}
c:
	m.G0 = d + 48
	goto a
ak:
	m.StepsLeft = b - 1
	bR = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto ai
	}
	goto c
	goto c
}
func Fn1354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dp, d, dq, F, a9, ba, s, w, dr, G, ds, dt, du, ae, t int32
	var bb, dv, dw, af, H, ag, I, bc, dx, dy, bd, dz, be, dA, ah, bf int32
	var bg, bh, dB, bi, bj, J, ai, dC, K, l, bk, dD, L, dE, dF, bl int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, x, bm, dP, bn, bo, N, aj int32
	var bp, dQ, j, dR, dS, bq, dT, br, ak, bs, dU, dV, bt, al, dW, dX int32
	var dY, y, dZ, d0, am, bu, bv, bw, an, bx, d1, d2, n, c, ao, d3 int32
	var by, bz, bA, bB, g, bC, bD, bE, bF, f, e, O, d4, d5, ap, bG int32
	var d6, d7, bH, d8, aq, bI, bJ, h, d9, u, ea, eb, ec, bK, ed, ee int32
	var bL, i, ef, z, bM, ar, bN, P, bO, bP, bQ, bR, as, bS, bT, bU int32
	var eg, bV, bW, bX, bY, bZ, at, au, av, b0, eh, b1, b2, b3, aw, ax int32
	var b4, ei, ej, b5, b6, ek, el, Q, em, b7, en, eo, ep, eq, er, b8 int32
	var es, b9, ay, ca, az, et, R, aA, cb, cc, aB, cd, ce, aC, eu, cf int32
	var ev, aD, cg, ew, ch, aE, ex, ci, cj, aF, ey, ck, ez, cl, cm, aG int32
	var eA, cn, eB, eC, co, cp, cq, cr, cs, A, aH, S, ct, eD, cu, cv int32
	var T, eE, cw, cx, cy, cz, aI, aJ, aK, aL, aM, eF, aN, U, eG, aO int32
	var aP, k, aQ, V, cA, eH, cB, cC, W, eI, cD, cE, cF, cG, aR, aS int32
	var aT, aU, aV, eJ, aW, X, eK, aX, aY, eL, cH, aZ, cI, eM, eN, eO int32
	var eP, cJ, eQ, cK, cL, cM, cN, eR, eS, eT, cO, a0, cP, a1, cQ, eU int32
	var eV, eW, Y, eX, eY, cR, cS, cT, a2, eZ, cU, e0, cV, e1, e2, e3 int32
	var cW, cX, cY, a3, e4, e5, cZ, c0, e6, c1, c2, e7, e8, c3, e9, fa int32
	var c4, fb, fc, fd, fe, a4, ff, fg, c5, fh, c6, fi, c7, c8, fj, fk int32
	var c9, fl, fm, da, fn, fo, fp, fq, a5, fr, fs, db, ft, fu, fv, B int32
	var fw, fx int32
	var dc, fy, o, dd, p, fz, q, Z, v, de float64
	var df, dg, r, a6, aa, C, a7, dh, a8, di, dj, dk, D, dl, ab, fA int64
	var ac, dm, dn, do int64
	_, _, _, _, _, _, _, _ = em, er, eG, eK, ff, fh, fr, ft
	E = 0
	dc = float64(0)
	dp = m.G0
	d = dp - 48
	m.G0 = d
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dq
	if l1 != 0 {
		goto F
	}
	a9 = 8637704
G:
	df = *(*int64)(unsafe.Add(a, uint32(a9)))
	ba = d + 44
	if df&-4294967296 != -498216206336 {
		goto k
	}
	s = base.I32_wrap_i64(df)
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	dr = *(*int32)(unsafe.Add(a, uint32(w)))
	G = *(*int32)(unsafe.Add(a, uint32(dr)))
	if base.B2i32(25493792 <= uint32(G))&base.B2i32(uint32(G) < 25494656) != 0 {
		I = s
		bc = w
		goto t
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ds&48 != 0 {
		af = s
		H = G
		ag = w
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du != 25437567 {
		af = s
		H = G
		ag = w
		goto u
	}
	ae = s
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t = Fn5120(m, ae)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto I
	}
J:
	if t == 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(bb)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	af = t
	H = dw
	ag = bb
u:
	if uint32(H) < 25493792 {
		goto k
	}
	if uint32(H) < 25494656 {
		I = af
		bc = ag
		goto t
	}
k:
	bj = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bj)
	a = m.M
	b = m.StepsLeft
	J = bj
l:
	if J == 0 {
		B = E
		goto c
	}
	if uint32(l1) <= 1 {
		goto L
	}
	ai = l2 + 24
M:
	dC = m.G0
	K = dC - 16
	m.G0 = K
	l = *(*int32)(unsafe.Add(a, uint32(ba)))
	bk = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if bk != 0 {
		x = bk
		goto e
	}
	m.StepsLeft = b - 1
	dD = Fn5319(m, l)
	a = m.M
	b = m.StepsLeft
	if dD != 0 {
		goto N
	}
	L = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE-16))))
	if dF&8 == L {
		x = L
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != 25489056 {
		x = L
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if dJ == 0 {
		x = L
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dK)+8))))
	dM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	m.StepsLeft = b - 1
	dN = Fn5317(m, l)
	a = m.M
	b = m.StepsLeft
	dO = base.I32_div_u_s(dL-dM, dN)
	x = dO
e:
	r = *(*int64)(unsafe.Add(a, uint32(ai)))
	if r&-2147483648 == -541165879296 {
		goto O
	}
	a6 = r & -4294967296
	if a6 == -523986010112 {
		aa = 0
		goto m
	}
	if a6 == -541165879296 {
		p = base.F64_convert_i32_s(base.I32_wrap_i64(r))
		goto f
	}
	if uint64(r) < 18446743528248705024 {
		goto P
	}
	if a6 != -489626271744 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	if bm&2048 == 0 {
		goto v
	}
	p = base.F64_convert_i32_u(int32(uint32(bm) >> 16))
f:
	if base.F64_lt(p, float64(0))|base.F64_ge(p, float64(9.007199254740992e+15)) == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
R:
	N = 0
n:
	m.G0 = K + 16
	if N == 0 {
		B = E
		goto c
	}
	if uint32(l1) <= 2 {
		goto S
	}
	aj = l2 + 32
T:
	C = *(*int64)(unsafe.Add(a, uint32(aj)))
	a7 = C & -4294967296
	if a7 != -523986010112 {
		goto U
	}
	a8 = -1
V:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR-16))))
	if dS&8 == 0 {
		goto W
	}
	bq = 16
	di = *(*int64)(unsafe.Add(a, uint32(j+bq)))
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d + bq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dT
	br = 0
	if di&-4294967296 != -515396075520 {
		goto X
	}
	ak = br
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	bs = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if bs != 0 {
		y = br
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU-16))))
	if dV&8 != 0 {
		goto d
	}
	dj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if dj&-4294967296 == -515396075520 {
		goto d
	}
	bt = base.I32_wrap_i64(dj)
	if bt == 0 {
		goto d
	}
	al = 1
	dk = *(*int64)(unsafe.Add(a, uint32(bt+40)))
	if dk&8 != 0 {
		y = al
		goto g
	}
	if dk&16 == 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dW != 0 {
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if dX != 0 {
		y = al
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	if dY != 0 {
		y = al
		goto g
	}
d:
	y = 0
g:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	am = *(*int32)(unsafe.Add(a, uint32(d0)))
	bu = 25494368
	if uint32(am) < uint32(bu) {
		goto Z
	}
	bv = bu
aa:
	if uint32(am) < 25494080 {
		goto ab
	}
	bw = bv
ac:
	an = base.I32_div_s(am-bw, int32(24))
	if base.B2i32(14 < uint32(an))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(an)%32))&1 == 0) != 0 {
		goto ad
	}
	if y != 0 {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[74])))
	n = m.G0
	c = n + -64
	m.G0 = c
	ao = d + 8
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n + -28
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25358360
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d3
	bz = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bz
	bA = n + -44
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	m.StepsLeft = b - 1
	bB = Fn1044(m, bz)
	a = m.M
	b = m.StepsLeft
	if bB == by {
		goto af
	}
	c0 = bB
ag:
	e6 = m.G1
	c1 = 40
	*(*int32)(unsafe.Add(a, uint32(e6+c1))) = c0
	c2 = 8530256
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+c1)))
	m.StepsLeft = b - 1
	c3 = Fn927(m, e8)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, _consts[75]))
	if e9 < 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	fa = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	c4 = fa
ai:
	fb = *(*int32)(unsafe.Add(a, _consts[76]))
	fc = *(*int32)(unsafe.Add(a, _consts[77]))
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if fd == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	fe = Fn1018(m, c2)
	a = m.M
	b = m.StepsLeft
	a4 = 25925896
	m.StepsLeft = b - 1
	ff = Fn985(m, c2, fe, 1, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a4)
	a = m.M
	b = m.StepsLeft
aj:
	m.StepsLeft = b - 1
	fg = Fn1018(m, c3)
	a = m.M
	b = m.StepsLeft
	c5 = 25925896
	m.StepsLeft = b - 1
	fh = Fn985(m, c3, fg, 1, c5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, c5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = fc
	*(*int32)(unsafe.Add(a, _consts[76])) = fb
	if base.B2i32(c4 == 0) == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	m.G0 = d + 48
	m.StepsLeft = b
	return B
F:
	a9 = l2 + 16
	goto G
K:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bi)
	a = m.M
	b = m.StepsLeft
	J = bi
	goto l
t:
	dx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx-16))))
	if dy&8 != 0 {
		goto h
	}
	dg = *(*int64)(unsafe.Add(a, uint32(I+16)))
	if dg&-4294967296 == -515396075520 {
		goto h
	}
	bd = base.I32_wrap_i64(dg)
	if bd == 0 {
		goto h
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bd+40))))
	if dz&8 == 0 {
		goto h
	}
	be = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, be)
	a = m.M
	b = m.StepsLeft
	J = be
	goto l
I:
	if ae != t {
		ae = t
		goto H
	}
	goto J
h:
	dA = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = *(*int32)(unsafe.Add(a, uint32(dA)))
	bf = 25494368
	if uint32(ah) < uint32(bf) {
		goto am
	}
	bg = bf
an:
	if uint32(ah) < 25494080 {
		goto ao
	}
	bh = bg
ap:
	dB = base.I32_div_s(ah-bh, int32(24))
	switch dB - 4 {
	case 0, 5:
		goto aq
	default:
		goto k
	}
am:
	bg = 25494080
	goto an
ao:
	bh = 25493792
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(ba))) = I
	J = 1
	goto l
L:
	ai = 8637704
	goto M
N:
	bo = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, bo)
	a = m.M
	b = m.StepsLeft
	N = bo
	goto n
m:
	if uint64(base.I64_extend_i32_u(x)) <= uint64(aa) {
		goto ar
	}
	*(*uint32)(unsafe.Add(a, uint32(d+32))) = uint32(aa)
	N = 1
	goto n
O:
	aa = r & 2147483647
	goto m
Q:
	aa = base.I64_trunc_sat_f64_u(p)
	goto m
P:
	o = base.F64_reinterpret_i64(r)
as:
	if base.F64_eq(o, float64(0)) != 0 {
		p = float64(0)
		goto f
	}
	if base.F64_eq(o, o) != 0 {
		goto at
	}
	dd = float64(0)
au:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		p = dd
		goto f
	}
	p = base.F64_add(base.F64_trunc(o), float64(0))
	goto f
v:
	m.StepsLeft = b - 1
	dP = Fn1672(m, l0, ai, K+8)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		goto R
	}
	fy = *(*float64)(unsafe.Add(a, uint32(K)+8))
	o = fy
	goto as
at:
	dd = o
	goto au
ar:
	bn = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bn)
	a = m.M
	b = m.StepsLeft
	N = bn
	goto n
S:
	aj = 8637704
	goto T
U:
	if a7 == -541165879296 {
		goto av
	}
	if uint64(C) < 18446743528248705024 {
		goto aw
	}
	if a7 != -489626271744 {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))))
	if bp&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bp) >> 16))
i:
	if base.F64_lt(v, float64(9.223372036854776e+18)) != 0 {
		goto ax
	}
	dh = -1
ay:
	a8 = dh
	goto V
o:
	if base.F64_lt(Z, float64(0)) == 0 {
		v = Z
		goto i
	}
	v = float64(0)
	goto i
av:
	Z = base.F64_convert_i32_s(base.I32_wrap_i64(C))
	goto o
aw:
	q = base.F64_reinterpret_i64(C)
az:
	if base.F64_eq(q, float64(0)) != 0 {
		v = dc
		goto i
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		goto aA
	}
	Z = base.F64_add(base.F64_trunc(q), float64(0))
	goto o
w:
	m.StepsLeft = b - 1
	dQ = Fn1672(m, l0, aj, d+16)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		B = E
		goto c
	}
	fz = *(*float64)(unsafe.Add(a, uint32(d)+16))
	q = fz
	goto az
aA:
	if base.F64_eq(q, q) != 0 {
		Z = q
		goto o
	}
	v = dc
	goto i
ax:
	dh = base.I64_trunc_sat_f64_s(v)
	goto ay
W:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	B = 1
	goto c
X:
	ak = base.I32_wrap_i64(di)
	goto Y
Z:
	bv = 25494080
	goto aa
ab:
	bw = 25493792
	goto ac
aB:
	if a3 != 0 {
		goto aC
	}
aD:
	fu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	B = a3
	goto c
x:
	fi = m.G1
	c7 = 40
	*(*int32)(unsafe.Add(a, uint32(fi+c7))) = c6
	c8 = 8530192
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj+c7)))
	m.StepsLeft = b - 1
	c9 = Fn927(m, fk)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, _consts[75]))
	if fl < 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	fm = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	da = fm
aF:
	fn = *(*int32)(unsafe.Add(a, _consts[76]))
	fo = *(*int32)(unsafe.Add(a, _consts[77]))
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if fp == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	fq = Fn1018(m, c8)
	a = m.M
	b = m.StepsLeft
	a5 = 25925896
	m.StepsLeft = b - 1
	fr = Fn985(m, c8, fq, 1, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a5)
	a = m.M
	b = m.StepsLeft
aG:
	m.StepsLeft = b - 1
	fs = Fn1018(m, c9)
	a = m.M
	b = m.StepsLeft
	db = 25925896
	m.StepsLeft = b - 1
	ft = Fn985(m, c9, fs, 1, db)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, db)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = fo
	*(*int32)(unsafe.Add(a, _consts[76])) = fn
	if base.B2i32(da == 0) == 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8613480
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
af:
	g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[81]))))
	m.StepsLeft = b - 1
	bC = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		c0 = bC
		goto ag
	}
	bD = 1
	if a8 == 0 {
		A = bD
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	bF = bx + 12
	if bE == bF {
		A = bD
		goto j
	}
	f = n + -20
	e = bE
	D = a8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d1*d2+bs != d4 {
		ab = D
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d5 == 0 {
		goto aM
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bH != 0 {
		goto aN
	}
aO:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aq != 0 {
		goto aP
	}
aQ:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == d9 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn5424(m, h)
	a = m.M
	b = m.StepsLeft
aS:
	co = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if co != 0 {
		goto aT
	}
aU:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cp != 0 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
z:
	dl = *(*int64)(unsafe.Add(a, uint32(ao)))
	if dl == 9223372036854775807 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = dl + 1
	ab = D - base.I64_extend_i32_u(base.B2i32(0 < D))
y:
	cq = 1
	if O == bF {
		A = cq
		goto j
	}
	if ab != 0 {
		e = O
		D = ab
		goto aL
	}
	A = cq
j:
	aH = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = S & 128
	eD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cu = S & 15
	if cu == aH {
		aJ = aH
		aK = aH
		goto p
	}
	cv = m.G1
	T = cv + 52
	eE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eE != cw&1073741823 {
		aO = 63
		goto q
	}
	if S&3 != 1 {
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cx == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cx - 1
	aP = 0
aX:
	if aP != 0 {
		c6 = aP
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	cA = V & 128
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cB = V & 15
	if cB == aQ {
		aS = aQ
		aT = aQ
		goto r
	}
	cC = m.G1
	W = cC + 52
	eI = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eI != cD&1073741823 {
		aX = 63
		goto s
	}
	if V&3 != 1 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cE == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cE - 1
	aY = 0
aY:
	if aY != 0 {
		c6 = aY
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eL != 0 {
		goto aZ
	}
a0:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != cL {
		goto a1
	}
a2:
	if A != 0 {
		goto a3
	}
	a3 = cK
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25358360
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cZ != 4 {
		goto a5
	}
a6:
	m.G0 = c - -64
	goto aB
a7:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cr != 0 {
		goto a8
	}
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cs != 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto j
aM:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+1268))
	if 2 < uint32(bG-1) {
		ab = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+1268)) = 4
	if 1 < uint32(bG) {
		goto z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)+1264))
	m.StepsLeft = b - 1
	d7 = Fn11036(m, d6, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(bH))) = O
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d8
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto aO
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bI != 0 {
		goto bc
	}
bd:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ
	goto aQ
bc:
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = 0
	goto bd
aR:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if ea == 0 {
		goto aK
	}
	eb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+108))
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = ec - bK
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if ee == bK {
		goto be
	}
bf:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if b7 != 0 {
		goto bg
	}
bh:
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	es = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b8 == es {
		goto bi
	}
	cn = b8
bj:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(eB+cn<<2))) = eb
	eC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eC + 1
	goto aS
be:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(bL)
	i = u + 120
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ef == bL {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = -2
	ar = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	bN = ar * -480352335
	if uint32(bN) <= 1 {
		goto bk
	}
	P = bN & bM
bl:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bP = int32(uint32(P) >> (uint(bO) % 32))
	bQ = bP << 2
	bR = z + bQ
	as = *(*int32)(unsafe.Add(a, uint32(bR)))
	if as == 0 {
		goto a
	}
	bS = 32 - bO
	if z != 0 {
		goto bm
	}
	bT = 0
bn:
	bU = z + bT<<2
	if P == as&-2 {
		goto bo
	}
bp:
	bV = -1
	bW = int32(int64(bV<<(uint(bS)%32)) ^ int64(bV))
	bX = bW & (bP + 1)
	bY = z + bX<<2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == 0 {
		goto a
	}
	at = 2
	au = bZ
	av = bX
	b0 = bY
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == au&-2 {
		goto br
	}
bs:
	b1 = (at + av) & bW
	b2 = z + b1<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 != 0 {
		at = at + 1
		au = b3
		av = b1
		b0 = b2
		goto bq
	}
a:
	goto bf
bk:
	P = bM
	goto bl
bm:
	bT = int32(1) << (uint(bS) % 32)
	goto bn
C:
	if uint32(aw) < 2 {
		goto a
	}
	if aw&1 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
bu:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = 1
	b6 = ej - b5
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b6
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	el = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if el != 0 {
		goto bv
	}
	Q = 0
bw:
	if base.B2i32(uint32(Q) < 5)|base.B2i32(uint32(int32(uint32(Q)>>2)) < uint32(b6)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	em = Fn1135(m, i, int32(uint32(Q)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
bo:
	eg = *(*int32)(unsafe.Add(a, uint32(bQ+bU)))
	if eg == ar {
		aw = as
		ax = bR
		goto C
	}
	goto bp
br:
	eh = *(*int32)(unsafe.Add(a, uint32(bU+av<<2)))
	if eh == ar {
		aw = au
		ax = b0
		goto C
	}
	goto bs
bt:
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4
	ei = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ei + b4
	goto bu
bv:
	Q = b5 << (uint(32-ek) % 32)
	goto bw
bg:
	en = *(*int32)(unsafe.Add(a, uint32(u)+104))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32, int32))(m, en, eo)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	b9 = 4
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ay == b9 {
		goto bx
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R != 0 {
		goto by
	}
	aB = 1
bz:
	cd = aB << 2
	m.StepsLeft = b - 1
	ce = Fn1064(m, ay, cd)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto bA
	}
	cm = ce
bB:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cm
	aG = 1
D:
	if aG == 0 {
		goto a7
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cn = eA
	goto bj
b:
	aG = 0
	goto D
bA:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF&1 == 0 {
		goto bC
	}
	ck = aF & -2
	ez = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	m.StepsLeft = b - 1
	cl = Fn5610(m, ez, 2, cd, ay, ck)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		cm = cl
		goto bB
	}
	goto b
E:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = ex << 2
	if ci != 0 {
		goto bD
	}
bE:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	aG = cj
	goto D
bF:
	cf = az & -2
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+112))
	aD = 0
	m.StepsLeft = b - 1
	cg = Fn5610(m, ev, aD, 4, aD, cf)
	a = m.M
	b = m.StepsLeft
	if cg == aD {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = ew
	aE = cg
	goto E
bx:
	m.StepsLeft = b - 1
	ca = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		ch = b9
		aE = ca
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az&1 != 0 {
		goto bF
	}
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+73)) = uint8(et)
	goto b
bG:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC&1 != 0 {
		goto bH
	}
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+74)) = uint8(eu)
	goto b
by:
	if 268435455 < uint32(R) {
		goto bG
	}
	aA = 1
	cb = 3
	cc = R << (uint(cb) % 32)
	aB = R<<(uint(aA)%32) | base.B2i32(uint32(cb) < uint32(aA<<(uint(0-base.I32_clz(cc-aA))%32)-cc))
	goto bz
bH:
	m.StepsLeft = b - 1
	Fn6732(m, aC&-2)
	a = m.M
	b = m.StepsLeft
	goto b
bD:
	base.MemoryCopy(m, aE, ch, ci)
	goto bE
bC:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+73)) = uint8(ey)
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(co)+36)) = 0
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = 0
	goto aW
a8:
	*(*int32)(unsafe.Add(a, uint32(cr)+36)) = 0
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = 0
	goto bb
q:
	aP = aO
	goto aX
p:
	aL = g + 4
bI:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	eF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aL))), base.Ui32(aM), base.Ui32(aJ)))
	if aM != eF {
		goto bI
	}
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(ct == aN) == aN {
		goto bJ
	}
bK:
	U = 0
	if base.B2i32(eD == U)&base.B2i32(U <= aM) != 0 {
		aO = U
		goto q
	}
	eG = base.AtomicNotify(m, aL, int32(0), int32(1))
	aO = U
	goto q
A:
	if ct != 0 {
		goto bL
	}
bM:
	cy = cw << 1 & (S << 29) >> 31 & 2147483647
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aI
	if aI == cv+124 {
		aJ = cy
		aK = T
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aI-4))) = cz
	aJ = cy
	aK = T
	goto p
bL:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = g + 16
	goto bM
bJ:
	*(*int32)(unsafe.Add(a, uint32(aK)+80)) = 0
	goto bK
s:
	aY = aX
	goto aY
r:
	aU = k + 4
bN:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	eJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aU))), base.Ui32(aV), base.Ui32(aS)))
	if aV != eJ {
		goto bN
	}
	aW = 0
	if base.B2i32(cB == aW)|base.B2i32(cA == aW) == aW {
		goto bO
	}
bP:
	X = 0
	if base.B2i32(eH == X)&base.B2i32(X <= aV) != 0 {
		aX = X
		goto s
	}
	eK = base.AtomicNotify(m, aU, int32(0), int32(1))
	aX = X
	goto s
B:
	if cA != 0 {
		goto bQ
	}
bR:
	cF = cD << 1 & (V << 29) >> 31 & 2147483647
	cG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aR
	if aR == cC+124 {
		aS = cF
		aT = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aR-4))) = cG
	aS = cF
	aT = W
	goto r
bQ:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = k + 16
	goto bR
bO:
	*(*int32)(unsafe.Add(a, uint32(aT)+80)) = 0
	goto bP
aZ:
	cH = 0
	aZ = cH
	cI = cH
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+aZ)))
	eO = *(*int32)(unsafe.Add(a, _consts[82]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+324))
	m.StepsLeft = b - 1
	m.T0[eP].(func(*base.Module, int32))(m, eN)
	a = m.M
	b = m.StepsLeft
	cJ = cI + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cJ) < uint32(eQ) {
		aZ = aZ + 4
		cI = cJ
		goto bS
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	cM = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cN
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[83])))
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(eS)+1384)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + -56
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fA | -489626271744
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if eT == 0 {
		goto bT
	}
	cO = 0
	a0 = cO
	cP = cO
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(cQ+a0)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	Y = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(Y)+792))
	*(*int32)(unsafe.Add(a, uint32(Y)+792)) = eX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Y
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eY
	cR = 4
	cS = a0 + cR
	m.StepsLeft = b - 1
	cT = Fn1963(m, l0, cQ+cS-cR, n+-48)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a1
	if a1 != 0 {
		goto bV
	}
	cU = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cU
	if a2 != 0 {
		goto bX
	}
bY:
	if cT != 0 {
		goto bZ
	}
b0:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = e2
	cX = e3
	cY = cT
b1:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	a3 = cY
	goto a4
bT:
	cW = cM
	cX = cN
	cY = 1
	goto b1
bV:
	eZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cU = eZ
	goto bW
bX:
	e0 = *(*int32)(unsafe.Add(a, uint32(a2)+792))
	*(*int32)(unsafe.Add(a, uint32(a2)+792)) = e0 - 1
	goto bY
bZ:
	cV = cP + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(cV) < uint32(e1) {
		a0 = cS
		cP = cV
		goto bU
	}
	goto b0
a5:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto a6
ah:
	c4 = 0
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto al
aE:
	da = 0
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aI
aC:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
	de = base.F64_convert_i64_s(ac)
	dm = base.I64_reinterpret_f64(de)
	if base.F64_ne(de, base.F64_convert_i32_s(base.I32_wrap_i64(ac))) != 0 {
		goto b2
	}
	dn = ac&4294967295 | -541165879296
b3:
	if uint64(ac-2147483648) < 18446744069414584320 {
		goto b4
	}
	do = dn
b5:
	*(*int64)(unsafe.Add(a, uint32(l2))) = do
	goto aD
b2:
	dn = dm
	goto b3
b4:
	do = dm
	goto b5
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a8, b, a9, ba, C, bb, W, bc, bd, x, be, y, X, bf, bg, bh int32
	var bi, Y, bj, bk, bl, Z, aa, bm, bn, ab, bo, bp, D, ac, bq, E int32
	var br, ad, bs, bt, bu, ae, bv, r, af, bw, bx, ag, by, d, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, ai, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, g, bU, bV, F, bW, bX, s, bY, bZ, aj, t int32
	var b0, b1, G, b2, b3, b4, b5, H, b6, b7, ak, al, b8, b9, ca, am int32
	var an, ao, cb, cc, cd, ce, cf, cg, ch, ci, cj, z, ap, ck, I, cl int32
	var aq, cm, cn, co, ar, cp, as, u, at, cq, cr, au, cs, e, ct, cu int32
	var cv, cw, cx, cy, cz, cA, av, cB, aw, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, h, cO, cP, J, cQ, cR, v, ax, K, cS, ay int32
	var az, cT, L, aA, w, cU, cV, N, cW, cX, cY, cZ, O, c0, c1, aB int32
	var aC, c2, c3, c4, aD, aE, aF, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var aG, de, aH, df, dg, dh, P, di, f, dj, dk, dl, dm, dn, do, dp int32
	var dq, aI, dr, aJ, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var i, dE, dF, dG, dH, dI, dJ, dK, dL, dM, A, dN, dO, aK int32
	var dP, Q, aL, aM, aN, R, dQ, k, o, aO, aP, dR, S, aQ, aR, aS int64
	var dS, aT, T, dT, l, p, aU, dU, aV, aW, aX, aY, dV, dW, U, aZ int64
	var a0, a1, dX, a2, B, a3, a4, a5, V, dY, n, q int64
	var a6, dZ, j, a7 float64
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+88)))
	if a9 == 0 {
		goto x
	}
	aK = 1
y:
	m.G0 = b + 144
	m.StepsLeft = c
	return aK
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	if (dP|4294967296)&-4294967296 == -493921239040 {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	if base.B2i32(I == 25515568)|base.B2i32(I == 25515592) != 0 {
		goto o
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if cl&48 == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ar == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if cp == 0 {
		goto g
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto C
	}
	ax = as
D:
	K = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ay = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS
	aU = base.I64_extend_i32_u(ax) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+16)))
	az = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	aV = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU | aV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	if aW == 0 {
		goto E
	}
	aX = aW | aV
F:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	aY = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	aA = b + 24
	w = b - -64
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	dW = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(cU-16))) = dW
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(cV-8))) = U
	if U&-4294967296 != -498216206336 {
		goto k
	}
	N = base.I32_wrap_i64(U)
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+6)))
	if cZ&2 == 0 {
		goto k
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(aA)))
	if aZ&-4294967296 != -498216206336 {
		goto d
	}
	O = base.I32_wrap_i64(aZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aB = *(*int32)(unsafe.Add(a, uint32(c1)))
	if base.B2i32(aB != 25515568)&base.B2i32(aB != 25515592) != 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(O+16)))
	if a0&96 != 0 {
		goto d
	}
	aC = base.I32_wrap_i64(a0)
	if aC&128|base.B2i32(aC&7 == 6) != 0 {
		goto d
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(O+32))))
	if a1 == 0 {
		goto d
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(a1))+8)))
	if c2&14 == 0 {
		goto k
	}
d:
	c3 = *(*int32)(unsafe.Add(a, uint32(w)))
	c4 = *(*int32)(unsafe.Add(a, uint32(N+56)))
	aD = *(*int32)(unsafe.Add(a, uint32(c4)+840))
	if aD != 0 {
		goto G
	}
	aE = N
H:
	*(*int64)(unsafe.Add(a, uint32(c3-8))) = base.I64_extend_i32_u(aE) | -498216206336
k:
	m.StepsLeft = c - 1
	aF = Fn5155(m, l0, w, 0, L)
	a = m.M
	c = m.StepsLeft
	if aF != 0 {
		goto I
	}
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+16))
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if aF == 0 {
		A = L
		goto l
	}
g:
	aG = 1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if a2&-4294967296 != -498216206336 {
		A = aG
		goto l
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 12
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	aH = b + 72
	m.StepsLeft = c - 1
	df = Fn1120(m, l0, aH, b+32)
	a = m.M
	c = m.StepsLeft
	if df == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch dg - 2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2, 14:
		goto M
	default:
	}
i:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	A = aG
l:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	aK = A
	goto y
m:
	A = 0
	goto l
e:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	goto m
z:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	C = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = Q & -4294967296
	if aL == -498216206336 {
		goto N
	}
	if Q&-17179869184 == -532575944704 {
		goto O
	}
	m.StepsLeft = c - 1
	bd = Fn6871(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	x = bd
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	if x == 0 {
		goto e
	}
	y = b + 136
	X = b + 24
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+1824))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	Y = b + 72
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if Z != 0 {
		goto Q
	}
R:
	m.StepsLeft = c - 1
	bm = Fn6978(m, l0, X, l3, Y, y)
	a = m.M
	c = m.StepsLeft
	ab = bm
S:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if ab == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if aM&-4294967296 != -498216206336 {
		goto j
	}
	D = base.I32_wrap_i64(aM)
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto p
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if br&48 == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ae == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if bv == 0 {
		goto j
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = r & 7
	if af == 0 {
		s = r
		goto q
	}
	if r&1 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	ag = 4
	if af != ag {
		goto V
	}
	aN = base.I64_extend_i32_u(r^ag) | -485331304448
W:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	by = m.G0
	d = by - 16
	m.G0 = d
	R = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if R&-4294967296 == -498216206336 {
		goto X
	}
	k = R
Y:
	o = k & -4294967296
	if o != -541165879296 {
		goto Z
	}
	m.StepsLeft = c - 1
	bD = Fn1778(m, l0, base.I32_wrap_i64(k), 0)
	a = m.M
	c = m.StepsLeft
	g = bD
a:
	m.G0 = d + 16
	if g == 0 {
		goto aa
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bU&16 != 0 {
		F = g
		goto r
	}
	m.StepsLeft = c - 1
	bV = Fn5955(m, g, l0)
	a = m.M
	c = m.StepsLeft
	F = bV
r:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	s = F
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bY
	aO = base.I64_extend_i32_u(s) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	aP = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	t = b - -64
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	dR = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b0-16))) = dR
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b1-8))) = S
	if S&-4294967296 != -498216206336 {
		goto n
	}
	G = base.I32_wrap_i64(S)
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+6)))
	if b5&2 == 0 {
		goto n
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(y)))
	if aQ&-4294967296 != -498216206336 {
		goto f
	}
	H = base.I32_wrap_i64(aQ)
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ak = *(*int32)(unsafe.Add(a, uint32(b7)))
	if base.B2i32(ak != 25515568)&base.B2i32(ak != 25515592) != 0 {
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(H+16)))
	if aR&96 != 0 {
		goto f
	}
	al = base.I32_wrap_i64(aR)
	if al&128|base.B2i32(al&7 == 6) != 0 {
		goto f
	}
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(H+32))))
	if aS == 0 {
		goto f
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aS))+8)))
	if b8&14 == 0 {
		goto n
	}
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ca = *(*int32)(unsafe.Add(a, uint32(G+56)))
	am = *(*int32)(unsafe.Add(a, uint32(ca)+840))
	if am != 0 {
		goto ab
	}
	an = G
ac:
	*(*int64)(unsafe.Add(a, uint32(b9-8))) = base.I64_extend_i32_u(an) | -498216206336
n:
	m.StepsLeft = c - 1
	ao = Fn5155(m, l0, t, 0, aj)
	a = m.M
	c = m.StepsLeft
	if ao != 0 {
		goto ad
	}
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if ao == 0 {
		goto e
	}
j:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	goto A
N:
	x = base.I32_wrap_i64(Q)
	goto P
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if aL == -532575944704 {
		goto af
	}
	W = 8529440
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	goto e
af:
	W = 8480040
	goto ag
ah:
	m.StepsLeft = c - 1
	bn = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, X, l3, Y, y)
	a = m.M
	c = m.StepsLeft
	ab = bn
	goto S
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa != 0 {
		goto ah
	}
	goto R
T:
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+132))
	m.StepsLeft = c - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ad, D)
	a = m.M
	c = m.StepsLeft
	if bu != 0 {
		goto p
	}
	goto j
U:
	m.StepsLeft = c - 1
	bw = Fn1778(m, l0, int32(uint32(r)>>1), 0)
	a = m.M
	c = m.StepsLeft
	s = bw
	goto q
V:
	aN = -523986010112
	goto W
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[83])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+1300))
	g = bT
	goto a
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	g = 0
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bz
	m.StepsLeft = c - 1
	bA = Fn6869(m, l0, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if bA == 0 {
		goto aj
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	k = dQ
	goto Y
ak:
	if uint64(k) <= 18446743528248705023 {
		goto al
	}
	if o <= -493921239041 {
		goto am
	}
	if o != -493921239040 {
		goto an
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	m.StepsLeft = c - 1
	bJ = Fn5390(m, l0, d+8, 10)
	a = m.M
	c = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	g = bJ
	goto a
Z:
	if o != -489626271744 {
		goto ak
	}
	g = base.I32_wrap_i64(k)
	goto a
al:
	m.StepsLeft = c - 1
	bE = Fn1790(m, l0, base.F64_reinterpret_i64(k), 10)
	a = m.M
	c = m.StepsLeft
	g = bE
	goto a
s:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+2112))
	g = bO
	goto a
am:
	if o == -532575944704 {
		goto ai
	}
	if o != -515396075520 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[83])))
	if base.I32_wrap_i64(k) != 0 {
		goto ao
	}
	ah = 544
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(bG+ah)))
	g = bH
	goto a
ao:
	ah = 1876
	goto ap
an:
	if o != -485331304448 {
		goto s
	}
	ai = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, ai)
	a = m.M
	c = m.StepsLeft
	g = ai
	goto a
aa:
	F = 0
	goto r
ab:
	an = am
	goto ac
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	dS = *(*int64)(unsafe.Add(a, uint32(cb-16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dS
	goto ae
B:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aq)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+132))
	m.StepsLeft = c - 1
	co = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aq, z)
	a = m.M
	c = m.StepsLeft
	if co != 0 {
		goto o
	}
	goto g
C:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = u & 7
	if at == 0 {
		v = u
		goto t
	}
	if u&1 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 52
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	au = 4
	if at != au {
		goto ar
	}
	aT = base.I64_extend_i32_u(u^au) | -485331304448
as:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	cs = m.G0
	e = cs - 16
	m.G0 = e
	T = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if T&-4294967296 == -498216206336 {
		goto at
	}
	l = T
au:
	p = l & -4294967296
	if p != -541165879296 {
		goto av
	}
	m.StepsLeft = c - 1
	cx = Fn1778(m, l0, base.I32_wrap_i64(l), 0)
	a = m.M
	c = m.StepsLeft
	h = cx
b:
	m.G0 = e + 16
	if h == 0 {
		goto aw
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cO&16 != 0 {
		J = h
		goto u
	}
	m.StepsLeft = c - 1
	cP = Fn5955(m, h, l0)
	a = m.M
	c = m.StepsLeft
	J = cP
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	v = J
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	if v == 0 {
		goto m
	}
	ax = v
	goto D
aq:
	m.StepsLeft = c - 1
	cq = Fn1778(m, l0, int32(uint32(u)>>1), 0)
	a = m.M
	c = m.StepsLeft
	v = cq
	goto t
ar:
	aT = -523986010112
	goto as
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[83])))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+1300))
	h = cN
	goto b
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	h = 0
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ct
	m.StepsLeft = c - 1
	cu = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if cu == 0 {
		goto ay
	}
	dT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	l = dT
	goto au
az:
	if uint64(l) <= 18446743528248705023 {
		goto aA
	}
	if p <= -493921239041 {
		goto aB
	}
	if p != -493921239040 {
		goto aC
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cC
	m.StepsLeft = c - 1
	cD = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	h = cD
	goto b
av:
	if p != -489626271744 {
		goto az
	}
	h = base.I32_wrap_i64(l)
	goto b
aA:
	m.StepsLeft = c - 1
	cy = Fn1790(m, l0, base.F64_reinterpret_i64(l), 10)
	a = m.M
	c = m.StepsLeft
	h = cy
	goto b
v:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[83])))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+2112))
	h = cI
	goto b
aB:
	if p == -532575944704 {
		goto ax
	}
	if p != -515396075520 {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[83])))
	if base.I32_wrap_i64(l) != 0 {
		goto aD
	}
	av = 544
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(cA+av)))
	h = cB
	goto b
aD:
	av = 1876
	goto aE
aC:
	if p != -485331304448 {
		goto v
	}
	aw = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, aw)
	a = m.M
	c = m.StepsLeft
	h = aw
	goto b
aw:
	J = 0
	goto u
E:
	aX = -532575944704
	goto F
G:
	aE = aD
	goto H
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	dX = *(*int64)(unsafe.Add(a, uint32(c5-16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dX
	goto J
h:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	goto m
M:
	m.StepsLeft = c - 1
	dE = Fn6883(m, l0, aH, l3)
	a = m.M
	c = m.StepsLeft
	if dE == 0 {
		goto h
	}
	goto i
L:
	di = m.G0
	f = di - 16
	m.G0 = f
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	if V&-4294967296 == -498216206336 {
		goto aF
	}
	n = V
aG:
	q = n & -4294967296
	if q != -541165879296 {
		goto aH
	}
	m.StepsLeft = c - 1
	dn = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	c = m.StepsLeft
	i = dn
c:
	m.G0 = f + 16
	if i == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(i) | -489626271744
	goto i
K:
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(B) <= 18446743536838639615 {
		goto aI
	}
	m.StepsLeft = c - 1
	dh = Fn1672(m, l0, l3, b+128)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = dZ
aJ:
	P = 0
	a3 = base.I64_reinterpret_f64(j)
	a4 = a3 & 9223372036854775807
	a5 = 9218868437227405312
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == P)|(base.B2i32(a3 == int64(-9223372036854775807-1))|base.B2i32(a4 == a5)|base.B2i32(uint64(a5) < uint64(a4)))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == P)|base.F64_ne(j, base.F64_trunc(j))) == P {
		goto aK
	}
	if base.F64_ne(j, j) != 0 {
		goto aL
	}
	a7 = j
aM:
	*(*float64)(unsafe.Add(a, uint32(l3))) = a7
	goto i
aI:
	if uint64(B) < 18446743528248705024 {
		goto aN
	}
	a6 = base.F64_convert_i32_s(base.I32_wrap_i64(B))
aO:
	j = a6
	goto aJ
aN:
	a6 = base.F64_reinterpret_i64(B)
	goto aO
aK:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto i
aL:
	a7 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aM
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[83])))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+1300))
	i = dD
	goto c
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	i = 0
	goto c
aF:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dj
	m.StepsLeft = c - 1
	dk = Fn6869(m, l0, 3, f+8)
	a = m.M
	c = m.StepsLeft
	if dk == 0 {
		goto aQ
	}
	dY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	n = dY
	goto aG
aR:
	if uint64(n) <= 18446743528248705023 {
		goto aS
	}
	if q <= -493921239041 {
		goto aT
	}
	if q != -493921239040 {
		goto aU
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ds
	m.StepsLeft = c - 1
	dt = Fn5390(m, l0, f+8, 10)
	a = m.M
	c = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	i = dt
	goto c
aH:
	if q != -489626271744 {
		goto aR
	}
	i = base.I32_wrap_i64(n)
	goto c
aS:
	m.StepsLeft = c - 1
	do = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	c = m.StepsLeft
	i = do
	goto c
w:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[83])))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+2112))
	i = dy
	goto c
aT:
	if q == -532575944704 {
		goto aP
	}
	if q != -515396075520 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[83])))
	if base.I32_wrap_i64(n) != 0 {
		goto aV
	}
	aI = 544
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(dq+aI)))
	i = dr
	goto c
aV:
	aI = 1876
	goto aW
aU:
	if q != -485331304448 {
		goto w
	}
	aJ = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, aJ)
	a = m.M
	c = m.StepsLeft
	i = aJ
	goto c
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, c, S, cz, n, cA, cB, o, cC, cD, cE, cF, T, r, A, cG int32
	var a6, cH, cI, cJ, cK, am, cL, cM, l, a7, B, an, a8, C, U, cN int32
	var ao, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, d, a9, s, ba, cY int32
	var cZ, bb, ap, aq, ar, bc, c0, c1, c2, c3, c4, D, bd, E, V, c5 int32
	var as, c6, c7, c8, c9, da, db, dc, dd, de, df, e, be, t, bf, dg int32
	var dh, bg, at, au, av, bh, di, dj, dk, dl, dm, F, bi, G, W, dn int32
	var aw, do, dp, dq, dr, ds, dt, du, dv, dw, dx, f, bj, u, bk, dy int32
	var dz, bl, ax, ay, az, bm, dA, dB, dC, dD, dE, aA, dF, bn, dG, X int32
	var H, bo, I, Y, dH, aB, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var g, bp, v, bq, dS, dT, br, aC, aD, aE, bs, dU, dV, dW, dX, dY int32
	var dZ, bt, Z, J, bu, K, aa, d0, aF, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, h, bv, w, bw, eb, ec, bx, aG, aH, aI, by, ed, ee int32
	var ef, eg, eh, ei, ej, bz, bA, ek, el, bB, em, en, bC, eo, ep, eq int32
	var L, er, es, ab, aJ, ac, aK, et, bD, eu, bE, ev, ew, bF, bG, ex int32
	var bH, bI, bJ, bK, ey, bL, bM, bN, aL, ez, bO, eA, p, eB, k, eC int32
	var ad, x, eD, eE, eF, bP, bQ, eG, eH, eI, bR, bS, bT, ae, eJ, eK int32
	var eL, eM, aM, eN, bU, eO, bV, eP, af, N, bW, O, ag, eQ, aN, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, i, bX, y, bY, e1, e2, bZ int32
	var aO, aP, aQ, b0, e3, e4, e5, e6, e7, e8, b1, ah, P, b2, Q, ai int32
	var e9, aR, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, j, b3, z, b4 int32
	var fk, fl, b5, aS, aT, aU, b6, fm, fn, fo, fp, fq, fr, fs, b7, b8 int32
	var ft, fu, b9, fv, fw, ca, cb, R, fx, cc, fy, fz, fA, fB, fC, fD int32
	var fE, fF, cd, aV, aW, fG, fH, aX, aj, fI, fJ, fK, fL, ce, fM, fN int32
	var ak int32
	var q, cf, al, fO, cg, ch, ci, fP, fQ, aY, fR, cj, aZ, ck, a0, cl int64
	var a1, cm, a2, fS, cn, co, a3, fT, cp, fU, fV, fW, cq, cr, fX, fY int64
	var fZ, f0, f1, f2, f3, cs, a4, f4, ct, cu, a5, f5, cv, cw, cx int64
	_ = cC
	cy = m.G0
	c = cy - 144
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(S+17))))
	if cz&1 != 0 {
		goto E
	}
	bV = 24
	f3 = *(*int64)(unsafe.Add(a, uint32(S+bV)))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eP
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 1
	bW = af + bV
	cs = *(*int64)(unsafe.Add(a, uint32(bW)))
	if uint64(cs) < 18446743571198377984 {
		goto i
	}
	O = base.I32_wrap_i64(cs)
	ag = O & -1048576
	eQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eQ != 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if eR == 0 {
		goto i
	}
	eS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(eS)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		goto i
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if eT == 1 {
		goto F
	}
G:
	eY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, eY, O, e0)
	a = m.M
	b = m.StepsLeft
i:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = a4
	if uint64(a4) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a4)&-1048576)))
	if i == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if bX != af {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(N) < uint32(y) {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bZ = e2 + y
	if uint32(bZ) < uint32(N) {
		goto p
	}
	aO = 2
	aP = bZ
I:
	if uint32(N) < uint32(y) {
		goto J
	}
	aQ = y
K:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aQ
	if uint32(aO) < uint32(aP) {
		goto L
	}
	b0 = aO
M:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = b0 - aQ
N:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = e8 + 16
	f4 = *(*int64)(unsafe.Add(a, uint32(b1)))
	if l3 == 1 {
		goto O
	}
	ct = -541165879295
P:
	*(*int64)(unsafe.Add(a, uint32(b1))) = f4&4294967294 | ct
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	P = 2
	b2 = ah + 32
	cu = *(*int64)(unsafe.Add(a, uint32(b2)))
	if uint64(cu) < 18446743571198377984 {
		goto j
	}
	Q = base.I32_wrap_i64(cu)
	ai = Q & -1048576
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e9 != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	if fa == 0 {
		goto j
	}
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(Q)>>6)&16380-192)))))
	if int32(uint32(fb)>>(uint(int32(uint32(Q)>>3))%32))&1 != 0 {
		goto j
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if fc == 1 {
		goto Q
	}
R:
	fh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(Q&-4096)+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, fh, Q, fj)
	a = m.M
	b = m.StepsLeft
j:
	a5 = *(*int64)(unsafe.Add(a, uint32(c+128)))
	*(*int64)(unsafe.Add(a, uint32(b2))) = a5
	if uint64(a5) < 18446743571198377984 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a5)&-1048576)))
	if j == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if b3 != ah {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(P) < uint32(z) {
		goto S
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+196))
	b5 = fl + z
	if uint32(b5) < uint32(P) {
		goto q
	}
	aS = 3
	aT = b5
T:
	if uint32(P) < uint32(z) {
		goto U
	}
	aU = z
V:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aU
	if uint32(aS) < uint32(aT) {
		goto W
	}
	b6 = aS
X:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = b6 - aU
Y:
	m.StepsLeft = b - 1
	Fn1958(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int64)(unsafe.Add(a, uint32(fr+16)))
	if f5&7 != 1 {
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	if fs == 0 {
		goto y
	}
	b7 = 0
	m.StepsLeft = b - 1
	b8 = Fn6750(m, l0, b7, b7)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto Z
	}
	b9 = 0
aa:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	m.StepsLeft = b - 1
	m.T0[fw].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b9&1, l1, 0, fv)
	a = m.M
	b = m.StepsLeft
y:
	ca = 1
	cw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if cw&-4294967296 != -523986010112 {
		goto ab
	}
	ce = ca
ac:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	ak = ce
r:
	m.G0 = c + 144
	m.StepsLeft = b
	return ak
ad:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8616338
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8617336
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	o = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = base.B2i32(n == o)
	if n == o {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+792))
	*(*int32)(unsafe.Add(a, uint32(o)+792)) = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = o
	cE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = o
	r = cF
	A = l0
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 100
	q = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25380848
	a6 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 8 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = T
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if cJ != T {
		goto ag
	}
	cf = *(*int64)(unsafe.Add(a, uint32(r+56)))
	al = *(*int64)(unsafe.Add(a, uint32(r+16)))
	cK = base.B2i32(al&10223616 == 0)
	if al&10223616 == 0 {
		goto aj
	}
	am = 0
ak:
	if base.B2i32(al&512 == 0) == 0 {
		goto al
	}
	cg = -532575944704
am:
	if am != 0 {
		goto an
	}
	ch = -532575944704
ao:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ch
	ci = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ci
	fP = *(*int64)(unsafe.Add(a, uint32(r+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(r+48)))
	aY = -532575944704
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cg
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fQ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(uint64(al)>>16)&255 | ci
	if cK == 0 {
		goto ap
	}
aq:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = l + 16
	fR = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = fR&4278254847 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	B = 1
	an = c + 128
	a8 = l + 24
	cj = *(*int64)(unsafe.Add(a, uint32(a8)))
	if uint64(cj) < 18446743571198377984 {
		goto k
	}
	C = base.I32_wrap_i64(cj)
	U = C & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if cN != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(U)+32))
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cO == 0 {
		goto k
	}
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(cP)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto k
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if cQ == 1 {
		goto ar
	}
as:
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, cV, C, cX)
	a = m.M
	b = m.StepsLeft
k:
	aZ = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = aZ
	if uint64(aZ) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aZ)&-1048576)))
	if d == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if a9 != l {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(B) < uint32(s) {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bb = cZ + s
	if uint32(bb) < uint32(B) {
		goto s
	}
	ap = 2
	aq = bb
au:
	if uint32(B) < uint32(s) {
		goto av
	}
	ar = s
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ar
	if uint32(ap) < uint32(aq) {
		goto ax
	}
	bc = ap
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bc - ar
az:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	D = 4
	bd = l + 48
	ck = *(*int64)(unsafe.Add(a, uint32(bd)))
	if uint64(ck) < 18446743571198377984 {
		goto l
	}
	E = base.I32_wrap_i64(ck)
	V = E & -1048576
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if c5 != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(V)+32))
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	if c6 == 0 {
		goto l
	}
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(c7)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto l
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if c8 == 1 {
		goto aA
	}
aB:
	dd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	df = *(*int32)(unsafe.Add(a, uint32(de<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, dd, E, df)
	a = m.M
	b = m.StepsLeft
l:
	a0 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = a0
	if uint64(a0) < 18446743571198377984 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a0)&-1048576)))
	if e == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if be != l {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(D) < uint32(t) {
		goto aC
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bg = dh + t
	if uint32(bg) < uint32(D) {
		goto t
	}
	at = 5
	au = bg
aD:
	if uint32(D) < uint32(t) {
		goto aE
	}
	av = t
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = av
	if uint32(at) < uint32(au) {
		goto aG
	}
	bh = at
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bh - av
aI:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	F = 5
	bi = l + 56
	cl = *(*int64)(unsafe.Add(a, uint32(bi)))
	if uint64(cl) < 18446743571198377984 {
		goto m
	}
	G = base.I32_wrap_i64(cl)
	W = G & -1048576
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	if dn != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(W)+32))
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+8))))
	if do == 0 {
		goto m
	}
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(dp)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		goto m
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if dq == 1 {
		goto aJ
	}
aK:
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, dv, G, dx)
	a = m.M
	b = m.StepsLeft
m:
	a1 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = a1
	if uint64(a1) < 18446743571198377984 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a1)&-1048576)))
	if f == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bj != l {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(F) < uint32(u) {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bl = dz + u
	if uint32(bl) < uint32(F) {
		goto u
	}
	ax = 6
	ay = bl
aM:
	if uint32(F) < uint32(u) {
		goto aN
	}
	az = u
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = az
	if uint32(ax) < uint32(ay) {
		goto aP
	}
	bm = ax
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bm - az
aR:
	if n == o {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = n
	if n != 0 {
		goto aS
	}
	bn = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = bn
	if aA == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)+792))
	*(*int32)(unsafe.Add(a, uint32(aA)+792)) = dG - 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 1
	bo = X + 24
	cm = *(*int64)(unsafe.Add(a, uint32(bo)))
	if uint64(cm) < 18446743571198377984 {
		goto n
	}
	I = base.I32_wrap_i64(cm)
	Y = I & -1048576
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dH != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if dI == 0 {
		goto n
	}
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(dJ)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto n
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if dK == 1 {
		goto aU
	}
aV:
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, dP, I, dR)
	a = m.M
	b = m.StepsLeft
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = a2
	if uint64(a2) < 18446743571198377984 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a2)&-1048576)))
	if g == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bp != X {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(H) < uint32(v) {
		goto aW
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+196))
	br = dT + v
	if uint32(br) < uint32(H) {
		goto v
	}
	aC = 2
	aD = br
aX:
	if uint32(H) < uint32(v) {
		goto aY
	}
	aE = v
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aE
	if uint32(aC) < uint32(aD) {
		goto a0
	}
	bs = aC
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bs - aE
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = dZ + 16
	fS = *(*int64)(unsafe.Add(a, uint32(bt)))
	if l3 == 1 {
		goto a3
	}
	cn = -541165879295
a4:
	*(*int64)(unsafe.Add(a, uint32(bt))) = fS&4294967294 | cn
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	J = 2
	bu = Z + 32
	co = *(*int64)(unsafe.Add(a, uint32(bu)))
	if uint64(co) < 18446743571198377984 {
		goto o
	}
	K = base.I32_wrap_i64(co)
	aa = K & -1048576
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d0 != 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	if d1 == 0 {
		goto o
	}
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(d2)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto o
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if d3 == 1 {
		goto a5
	}
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, d8, K, ea)
	a = m.M
	b = m.StepsLeft
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(c+128)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = a3
	if uint64(a3) < 18446743571198377984 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)&-1048576)))
	if h == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bv != Z {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(J) < uint32(w) {
		goto a7
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bx = ec + w
	if uint32(bx) < uint32(J) {
		goto w
	}
	aG = 3
	aH = bx
a8:
	if uint32(J) < uint32(w) {
		goto a9
	}
	aI = w
ba:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aI
	if uint32(aG) < uint32(aH) {
		goto bb
	}
	by = aG
bc:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = by - aI
bd:
	m.StepsLeft = b - 1
	Fn1958(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	fT = *(*int64)(unsafe.Add(a, uint32(ei+16)))
	if fT&7 != 1 {
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	if ej == 0 {
		goto A
	}
	bz = 0
	m.StepsLeft = b - 1
	bA = Fn6750(m, l0, bz, bz)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto be
	}
	bB = 0
bf:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	m.StepsLeft = b - 1
	m.T0[en].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, bB&1, l1, 0, em)
	a = m.M
	b = m.StepsLeft
A:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if n == o {
		goto bg
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	L = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = er + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = L
	es = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = es
	ab = bC
	aJ = L
	ac = l0
bh:
	fU = *(*int64)(unsafe.Add(a, uint32(c)+56))
	fV = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if base.I32_wrap_i64(fU|fV) != 0 {
		goto h
	}
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	if fW<<32 != -532575944704 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aK != 0 {
		goto bi
	}
bj:
	if l3 == 1 {
		goto bk
	}
	bF = 40
bl:
	cr = *(*int64)(unsafe.Add(a, uint32(c+8+bF)))
	if cr&-4294967296 == -498216206336 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	eA = Fn1959(m, l0, c+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	ae = eA
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25380848
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	if n == o {
		ak = ae
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ab
	if ab != 0 {
		goto bp
	}
	bU = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(ac)+84)) = bU
	if aM == 0 {
		ak = ae
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aM)+792))
	*(*int32)(unsafe.Add(a, uint32(aM)+792)) = eO - 1
	ak = ae
	goto r
ah:
	T = n
	r = S
	A = 0
	goto ai
aj:
	am = base.I32_wrap_i64(cf)
	goto ak
al:
	cL = *(*int32)(unsafe.Add(a, uint32(T)+72))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+56)))
	fO = int64(*(*uint32)(unsafe.Add(a, uint32(cM)+12)))
	cg = fO | -498216206336
	goto am
an:
	ch = base.I64_extend_i32_u(am) | -498216206336
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cf
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+68))
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT+172)))
	if cS != cU {
		goto k
	}
	goto as
br:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto az
s:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if c0 != 1 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if c1 != 0 {
		goto c
	}
	if a9 != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(c3) < uint32(c4) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto c
at:
	ba = 2
	if uint32(ba) < uint32(s) {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ap = ba
	aq = cY + s
	goto au
av:
	ar = B
	goto aw
ax:
	bc = aq
	goto ay
bs:
	m.StepsLeft = b - 1
	c2 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if c2 == 0 {
		goto br
	}
	goto bt
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+68))
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db+172)))
	if da != dc {
		goto l
	}
	goto aB
bu:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aI
t:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if di != 1 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if dj != 0 {
		goto d
	}
	if be != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l
	dl = *(*int32)(unsafe.Add(a, uint32(e)+172))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(dl) < uint32(dm) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aC:
	bf = 5
	if uint32(bf) < uint32(t) {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+196))
	at = bf
	au = dg + t
	goto aD
aE:
	av = D
	goto aF
aG:
	bh = au
	goto aH
bv:
	m.StepsLeft = b - 1
	dk = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto bu
	}
	goto bw
aJ:
	dr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+68))
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt+172)))
	if ds != du {
		goto m
	}
	goto aK
bx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aR
u:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dA != 1 {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if dB != 0 {
		goto e
	}
	if bj != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = l
	dD = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dD) < uint32(dE) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aL:
	bk = 6
	if uint32(bk) < uint32(u) {
		goto u
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ax = bk
	ay = dy + u
	goto aM
aN:
	az = F
	goto aO
aP:
	bm = ay
	goto aQ
by:
	m.StepsLeft = b - 1
	dC = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto bx
	}
	goto bz
aS:
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = dF
	goto aT
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+68))
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN+172)))
	if dM != dO {
		goto n
	}
	goto aV
bA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto a2
v:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dU != 1 {
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(X&-1048576)))
	if dV != 0 {
		goto f
	}
	if bp != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = X
	dX = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dX) < uint32(dY) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto f
aW:
	bq = 2
	if uint32(bq) < uint32(v) {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aC = bq
	aD = dS + v
	goto aX
aY:
	aE = H
	goto aZ
a0:
	bs = aD
	goto a1
bB:
	m.StepsLeft = b - 1
	dW = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dW == 0 {
		goto bA
	}
	goto bC
a3:
	cn = -541165879293
	goto a4
a5:
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+68))
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+172)))
	if d5 != d7 {
		goto o
	}
	goto a6
bD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto bd
w:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ed != 1 {
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if ee != 0 {
		goto g
	}
	if bv != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = Z
	eg = *(*int32)(unsafe.Add(a, uint32(h)+172))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(eg) < uint32(eh) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto g
a7:
	bw = 3
	if uint32(bw) < uint32(w) {
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aG = bw
	aH = eb + w
	goto a8
a9:
	aI = J
	goto ba
bb:
	by = aH
	goto bc
bE:
	m.StepsLeft = b - 1
	ef = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto bD
	}
	goto bF
be:
	ek = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	cp = *(*int64)(unsafe.Add(a, uint32(ek+24)))
	if cp&-4294967296 == -523986010112 {
		goto af
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cp))+104)))
	bB = el
	goto bf
bg:
	ab = n
	aJ = bC
	ac = A
	goto bh
h:
	p = c + 8
	eB = m.G0
	k = eB - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	eC = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+40)) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 0
	ad = k + 32
	m.StepsLeft = b - 1
	x = Fn6851(m, l0, 25377664, 8637760, ad)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto bG
	}
bH:
	m.G0 = k + 48
	bP = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = x
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bQ
	if x == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	eG = Fn1961(m, l0, c+136, l2, l3)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bR = eI
	bS = eG
	bT = eH
bJ:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bR
	ae = bS
	goto bo
bi:
	et = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bD)))
	if eu != 25380976 {
		goto h
	}
	cq = *(*int64)(unsafe.Add(a, uint32(aK+40)))
	if cq&-4294967296 != -498216206336 {
		goto B
	}
	bE = base.I32_wrap_i64(cq)
	if bE == 0 {
		goto B
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if ev != 0 {
		goto h
	}
B:
	ew = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if ew != aJ {
		goto h
	}
	goto bj
bk:
	bF = 32
	goto bl
bm:
	bG = base.I32_wrap_i64(cr)
	ex = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(ex)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI == 25455664 {
		goto bK
	}
	bN = bH
	aL = bI
bL:
	if aL != 25515568 {
		goto bM
	}
bN:
	ez = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = ez
bO:
	if bO != aJ {
		goto h
	}
	goto bn
bK:
	bJ = bG
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	ey = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ey)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM == 25455664 {
		bJ = bK
		goto bP
	}
	bN = bL
	aL = bM
	goto bL
bM:
	if aL != 25515592 {
		bO = 0
		goto bO
	}
	goto bN
bG:
	eD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fX = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fY
	eE = *(*int32)(unsafe.Add(a, uint32(p)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+56))
	fZ = *(*int64)(unsafe.Add(a, uint32(p)+72))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(p)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = f0
	m.StepsLeft = b - 1
	Fn2035(m, x, eD, ad, k+24, eE, eF, k+16, k+8)
	a = m.M
	b = m.StepsLeft
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+24)))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = f1 | -541165879296
	m.StepsLeft = b - 1
	Fn1121(m, x, 9, ad)
	a = m.M
	b = m.StepsLeft
	f2 = *(*int64)(unsafe.Add(a, uint32(p)+64))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = f2
	m.StepsLeft = b - 1
	Fn1121(m, x, 10, ad)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	bR = bQ
	bS = 0
	bT = bP
	goto bJ
bp:
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bU = eN
	goto bq
F:
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+68))
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW+172)))
	if eV != eX {
		goto i
	}
	goto G
bQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto N
p:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if e3 != 1 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if e4 != 0 {
		goto a
	}
	if bX != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = af
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(e6) < uint32(e7) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	bY = 2
	if uint32(bY) < uint32(y) {
		goto p
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aO = bY
	aP = e1 + y
	goto I
J:
	aQ = N
	goto K
L:
	b0 = aP
	goto M
bR:
	m.StepsLeft = b - 1
	e5 = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		goto bQ
	}
	goto bS
O:
	ct = -541165879293
	goto P
Q:
	fd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+68))
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff+172)))
	if fe != fg {
		goto j
	}
	goto R
bT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto Y
q:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if fm != 1 {
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if fn != 0 {
		goto b
	}
	if b3 != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = ah
	fp = *(*int32)(unsafe.Add(a, uint32(j)+172))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(fp) < uint32(fq) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto b
S:
	b4 = 3
	if uint32(b4) < uint32(z) {
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aS = b4
	aT = fk + z
	goto T
U:
	aU = P
	goto V
W:
	b6 = aT
	goto X
bU:
	m.StepsLeft = b - 1
	fo = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if fo == 0 {
		goto bT
	}
	goto bV
Z:
	ft = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	cv = *(*int64)(unsafe.Add(a, uint32(ft+24)))
	if cv&-4294967296 == -523986010112 {
		goto ae
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cv))+104)))
	b9 = fu
	goto aa
ab:
	cb = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cb
	R = base.I32_wrap_i64(cw)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = R
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 128
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	fy = *(*int32)(unsafe.Add(a, uint32(cc)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz == 25377664 {
		goto C
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+4)))
	if fA&48 != 0 {
		goto D
	}
	fB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if fC == 25437567 {
		goto C
	}
	fD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if fD != 25436536 {
		goto D
	}
C:
	m.StepsLeft = b - 1
	fE = Fn1961(m, l0, c+136, l2, l3)
	a = m.M
	b = m.StepsLeft
	aj = fE
x:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(c)+128))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	ce = aj
	goto ac
D:
	fF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(fF-12)))
	if cd == 0 {
		aj = ca
		goto x
	}
	aV = 0
	aW = cd - 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	cx = *(*int64)(unsafe.Add(a, uint32(fH+aV)))
	if cx&-4294967296 != -498216206336 {
		goto ad
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+124)) = uint32(cx)
	m.StepsLeft = b - 1
	aX = Fn1961(m, l0, c+124, l2, l3)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		aj = aX
		goto x
	}
	if aW != 0 {
		aV = aV + 8
		aW = aW - 1
		goto bW
	}
	aj = aX
	goto x
}
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, aS, aT, bf, L, aU, N, co, bg, cp, bh, e, O, P, Q int32
	var R, f, g, bi, bj, cq, cr, aV, cs, ct, bk, cu, cv, bl, cw, cx int32
	var S, bm, bn, bo, bp, t, T, U, bq, V, br, W, X, cy, cz, bs int32
	var bt, u, v, cA, cB, aW, bu, aX, aY, c, aZ, Y, Z, a0, aa, a1 int32
	var ab, cC, bv, cD, bw, h, ac, ad, ae, af, i, j, bx, by, cE, cF int32
	var a2, cG, cH, bz, cI, cJ, bA, cK, cL, ag, bB, bC, bD, bE, w, ah int32
	var ai, bF, aj, bG, ak, al, cM, cN, bH, bI, x, y, cO, cP, a3, bJ int32
	var a4, s, am, an, ao, a5, ap, cQ, bK, cR, bL, k, aq, ar, as, at int32
	var l, n, bM, bN, cS, cT, a6, cU, cV, bO, cW, cX, bP, cY, cZ, au int32
	var bQ, bR, bS, bT, z, av, aw, bU, ax, bV, ay, az, c0, c1, bW, bX int32
	var A, B, c2, c3, aA, bY, C, a7, bZ, D, E, a8, aB, d, o, aC int32
	var aD, a9, b0, aE, ba, aF, c4, b1, c5, b2, p, aG, aH, aI, aJ, q int32
	var r, b3, b4, c6, c7, bb, c8, c9, b5, da, db, b6, dc, dd, aK, b7 int32
	var b8, b9, ca, F, aL, aM, cb, aN, cc, aO, aP, de, df, cd, ce, G int32
	var H, dg, dh, I, cf, bc, cg, ch, ci, cj, ck, aQ, cl, cm, aR, cn int32
	var di, dj, bd, dk, be, dl, dm, dn, do int64
	switch l3 {
	case 0, 1:
		goto a
	case 2:
		goto w
	default:
	}
	if l3 <= 128 {
		goto x
	}
	C = int32(uint32(l3) >> 1)
	a7 = l3 - C
	bZ = C << 3
	D = l0 + bZ
	if l3 <= l5 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn2200(m, l0, D, l2, C, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2200(m, D, l1, l2, a7, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2224(m, l0, D, l1, l2, C, a7, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
w:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = l1 - 8
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	bf = 4
	L = *(*int32)(unsafe.Add(a, uint32(l1-bf)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	if uint32(J) < uint32(aT) {
		goto k
	}
	co = base.B2i32(L == -1)
	bg = J - aT
	if base.B2i32(co == 0)&base.B2i32(uint32(bg) < uint32(L)) != 0 {
		goto k
	}
	if uint32(J) < uint32(aU) {
		goto l
	}
	cp = base.B2i32(N == -1)
	bh = J - aU
	if base.B2i32(cp == 0)&base.B2i32(uint32(bh) < uint32(N)) != 0 {
		goto l
	}
	if K != 0 {
		goto z
	}
	e = 1
A:
	if K != 0 {
		goto B
	}
	O = 1
C:
	if N == -1 {
		goto D
	}
	P = N
E:
	if L == -1 {
		goto F
	}
	Q = L
G:
	if P < Q {
		goto H
	}
	R = Q
I:
	if uint32(R) < 4 {
		goto J
	}
	f = O
	g = e
	bi = e
	bj = R
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cq != cr {
		goto L
	}
	aV = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g+aV))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f+aV))))
	if cs != ct {
		t = aV
		goto b
	}
	bk = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g+bk))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f+bk))))
	if cu != cv {
		goto M
	}
	bl = 3
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g+bl))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f+bl))))
	if cw != cx {
		goto N
	}
	S = 4
	bm = f + S
	bn = g + S
	bo = bi + S
	bp = bj - S
	if 3 < uint32(bp) {
		f = bm
		g = bn
		bi = bo
		bj = bp
		goto K
	}
	T = bm
	U = bn
	bq = bo
O:
	V = R + e
	if V == U {
		u = T
		v = V
		goto f
	}
	br = V - bq
	W = T
	X = U
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cy != cz {
		goto Q
	}
	bs = 1
	bt = X + bs
	if bt != V {
		W = W + bs
		X = bt
		goto P
	}
	u = T + br
	v = U + br
f:
	if u == O+P {
		goto R
	}
	if Q+e == v {
		goto S
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aW = base.B2i32(cA < cB)
m:
	if aW == 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	dj = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
	*(*int64)(unsafe.Add(a, uint32(aS))) = di
	m.StepsLeft = b
	return
b:
	u = f + t
	v = g + t
	goto f
l:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = K + aT
	goto A
B:
	O = K + aU
	goto C
D:
	P = bh
	goto E
F:
	Q = bg
	goto G
H:
	R = P
	goto I
J:
	T = O
	U = e
	bq = e
	goto O
L:
	t = 0
	goto b
M:
	t = 2
	goto b
N:
	t = 3
	goto b
Q:
	u = W
	v = X
	goto f
R:
	aW = 0
	goto m
S:
	aW = 1
	goto m
x:
	if l0 == l1 {
		goto a
	}
	bu = l0 + 8
	if bu == l1 {
		goto a
	}
	aY = bu
	aZ = l0
	aX = aY
	c = aZ
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(Y) < uint32(a0) {
		goto n
	}
	cC = base.B2i32(aa == -1)
	bv = Y - a0
	if base.B2i32(cC == 0)&base.B2i32(uint32(bv) < uint32(aa)) != 0 {
		goto n
	}
	if uint32(Y) < uint32(a1) {
		goto o
	}
	cD = base.B2i32(ab == -1)
	bw = Y - a1
	if base.B2i32(cD == 0)&base.B2i32(uint32(bw) < uint32(ab)) != 0 {
		goto o
	}
	if Z != 0 {
		goto U
	}
	h = 1
V:
	if Z != 0 {
		goto W
	}
	ac = 1
X:
	if ab == -1 {
		goto Y
	}
	ad = ab
Z:
	if aa == -1 {
		goto aa
	}
	ae = aa
ab:
	if ad < ae {
		goto ac
	}
	af = ae
ad:
	if uint32(af) < 4 {
		goto ae
	}
	i = ac
	j = h
	bx = h
	by = af
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cE != cF {
		goto ag
	}
	a2 = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(j+a2))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i+a2))))
	if cG != cH {
		w = a2
		goto c
	}
	bz = 2
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j+bz))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+bz))))
	if cI != cJ {
		goto ah
	}
	bA = 3
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j+bA))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i+bA))))
	if cK != cL {
		goto ai
	}
	ag = 4
	bB = i + ag
	bC = j + ag
	bD = bx + ag
	bE = by - ag
	if 3 < uint32(bE) {
		i = bB
		j = bC
		bx = bD
		by = bE
		goto af
	}
	ah = bB
	ai = bC
	bF = bD
aj:
	aj = af + h
	if aj == ai {
		x = ah
		y = aj
		goto g
	}
	bG = aj - bF
	ak = ah
	al = ai
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cM != cN {
		goto al
	}
	bH = 1
	bI = al + bH
	if bI != aj {
		ak = ak + bH
		al = bI
		goto ak
	}
	x = ah + bG
	y = ai + bG
g:
	if x == ac+ad {
		goto am
	}
	if ae+h == y {
		goto an
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	a3 = base.B2i32(cO < cP)
p:
	if a3 != 0 {
		goto ao
	}
ap:
	bY = aX + 8
	if bY != l1 {
		aY = bY
		aZ = aX
		aX = aY
		c = aZ
		goto T
	}
	goto a
c:
	x = i + w
	y = j + w
	goto g
o:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
U:
	h = Z + a0
	goto V
W:
	ac = Z + a1
	goto X
Y:
	ad = bw
	goto Z
aa:
	ae = bv
	goto ab
ac:
	af = ad
	goto ad
ae:
	ah = ac
	ai = h
	bF = h
	goto aj
ag:
	w = 0
	goto c
ah:
	w = 2
	goto c
ai:
	w = 3
	goto c
al:
	x = ak
	y = al
	goto g
am:
	a3 = 0
	goto p
an:
	a3 = 1
	goto p
ao:
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dk
	if c == l0 {
		aA = l0
		goto h
	}
	be = int64(uint64(bd) >> 32)
	bJ = base.I32_wrap_i64(be)
	a4 = base.I32_wrap_i64(bd)
	s = c
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(am) < uint32(a4) {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(s-4)))
	ao = s - 8
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cQ = base.B2i32(be == 4294967295)
	bK = am - a4
	if base.B2i32(cQ == 0)&base.B2i32(uint32(bK) < uint32(bJ)) != 0 {
		goto q
	}
	if uint32(am) < uint32(a5) {
		goto r
	}
	cR = base.B2i32(an == -1)
	bL = am - a5
	if base.B2i32(cR == 0)&base.B2i32(uint32(bL) < uint32(an)) != 0 {
		goto r
	}
	if ap != 0 {
		goto ar
	}
	k = 1
as:
	if ap != 0 {
		goto at
	}
	aq = 1
au:
	if an == -1 {
		goto av
	}
	ar = an
aw:
	if be == 4294967295 {
		goto ax
	}
	as = bJ
ay:
	if ar < as {
		goto az
	}
	at = as
aA:
	if uint32(at) < 4 {
		goto aB
	}
	l = k
	n = aq
	bM = k
	bN = at
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cS != cT {
		goto aD
	}
	a6 = 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l+a6))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(n+a6))))
	if cU != cV {
		z = a6
		goto d
	}
	bO = 2
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l+bO))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(n+bO))))
	if cW != cX {
		goto aE
	}
	bP = 3
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l+bP))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+bP))))
	if cY != cZ {
		goto aF
	}
	au = 4
	bQ = n + au
	bR = l + au
	bS = bM + au
	bT = bN - au
	if 3 < uint32(bT) {
		l = bR
		n = bQ
		bM = bS
		bN = bT
		goto aC
	}
	av = bR
	aw = bQ
	bU = bS
aG:
	ax = at + k
	if ax == av {
		A = aw
		B = ax
		goto i
	}
	bV = ax - bU
	ay = av
	az = aw
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if c0 != c1 {
		goto aI
	}
	bW = 1
	bX = ay + bW
	if bX != ax {
		ay = bX
		az = az + bW
		goto aH
	}
	A = aw + bV
	B = av + bV
i:
	if A == aq+ar {
		goto aJ
	}
	if B == k+as {
		goto s
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if c2 < c3 {
		goto s
	}
	aA = s
h:
	*(*int64)(unsafe.Add(a, uint32(aA))) = bd
	goto ap
aK:
	aA = l0
	goto h
d:
	A = n + z
	B = l + z
	goto i
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	k = ap + a4
	goto as
at:
	aq = ap + a5
	goto au
av:
	ar = bL
	goto aw
ax:
	as = bK
	goto ay
az:
	at = ar
	goto aA
aB:
	av = k
	aw = aq
	bU = k
	goto aG
aD:
	z = 0
	goto d
aE:
	z = 2
	goto d
aF:
	z = 3
	goto d
aI:
	A = az
	B = ay
	goto i
aJ:
	aA = s
	goto h
s:
	dl = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dl
	if ao != l0 {
		s = ao
		goto aq
	}
	goto aK
aL:
	if a8 == cg {
		goto a
	}
	cm = o + bc
	aR = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int64)(unsafe.Add(a, uint32(cm+aR)))
	*(*int64)(unsafe.Add(a, uint32(ci+aR))) = do
	cn = aR + 8
	if cm+cn != a8 {
		aR = cn
		goto aM
	}
	goto a
y:
	m.StepsLeft = b - 1
	Fn2223(m, l0, D, l2, C, l4)
	a = m.M
	b = m.StepsLeft
	E = l4 + bZ
	m.StepsLeft = b - 1
	Fn2223(m, D, l1, l2, a7, E)
	a = m.M
	b = m.StepsLeft
	a8 = l4 + l3<<3
	aB = l0
	d = l4
	o = E
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 != o {
		goto aO
	}
	if E == d {
		goto a
	}
	aQ = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int64)(unsafe.Add(a, uint32(aQ+d)))
	*(*int64)(unsafe.Add(a, uint32(aB+aQ))) = dn
	cl = aQ + 8
	if d+cl != E {
		aQ = cl
		goto aP
	}
	goto a
aO:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = 4
	aE = *(*int32)(unsafe.Add(a, uint32(o+b0)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+b0)))
	if uint32(aC) < uint32(a9) {
		goto t
	}
	c4 = base.B2i32(aE == -1)
	b1 = aC - a9
	if base.B2i32(c4 == 0)&base.B2i32(uint32(b1) < uint32(aE)) != 0 {
		goto t
	}
	if uint32(aC) < uint32(ba) {
		goto u
	}
	c5 = base.B2i32(aF == -1)
	b2 = aC - ba
	if base.B2i32(c5 == 0)&base.B2i32(uint32(b2) < uint32(aF)) != 0 {
		goto u
	}
	if aD != 0 {
		goto aQ
	}
	p = 1
aR:
	if aD != 0 {
		goto aS
	}
	aG = 1
aT:
	if aF == -1 {
		goto aU
	}
	aH = aF
aV:
	if aE == -1 {
		goto aW
	}
	aI = aE
aX:
	if aH < aI {
		goto aY
	}
	aJ = aI
aZ:
	if uint32(aJ) < 4 {
		goto a0
	}
	q = aG
	r = p
	b3 = p
	b4 = aJ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if c6 != c7 {
		goto a2
	}
	bb = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+bb))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+bb))))
	if c8 != c9 {
		F = bb
		goto e
	}
	b5 = 2
	da = int32(*(*uint8)(unsafe.Add(a, uint32(r+b5))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(q+b5))))
	if da != db {
		goto a3
	}
	b6 = 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(r+b6))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(q+b6))))
	if dc != dd {
		goto a4
	}
	aK = 4
	b7 = q + aK
	b8 = r + aK
	b9 = b3 + aK
	ca = b4 - aK
	if 3 < uint32(ca) {
		q = b7
		r = b8
		b3 = b9
		b4 = ca
		goto a1
	}
	aL = b7
	aM = b8
	cb = b9
a5:
	aN = aJ + p
	if aN == aM {
		G = aL
		H = aN
		goto j
	}
	cc = aN - cb
	aO = aL
	aP = aM
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if de != df {
		goto a7
	}
	cd = 1
	ce = aP + cd
	if ce != aN {
		aO = aO + cd
		aP = ce
		goto a6
	}
	G = aL + cc
	H = aM + cc
j:
	if G == aG+aH {
		goto a8
	}
	if aI+p == H {
		goto a9
	}
	dg = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	I = base.B2i32(dg < dh)
v:
	if I != 0 {
		goto ba
	}
	cf = d
bb:
	dm = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = dm
	if I != 0 {
		goto bc
	}
	bc = 0
bd:
	cg = o + bc
	ch = 8
	ci = aB + ch
	if I != 0 {
		goto be
	}
	cj = ch
bf:
	ck = d + cj
	if E != ck {
		aB = ci
		d = ck
		o = cg
		goto aN
	}
	goto aL
e:
	G = q + F
	H = r + F
	goto j
u:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	p = aD + a9
	goto aR
aS:
	aG = aD + ba
	goto aT
aU:
	aH = b2
	goto aV
aW:
	aI = b1
	goto aX
aY:
	aJ = aH
	goto aZ
a0:
	aL = aG
	aM = p
	cb = p
	goto a5
a2:
	F = 0
	goto e
a3:
	F = 2
	goto e
a4:
	F = 3
	goto e
a7:
	G = aO
	H = aP
	goto j
a8:
	I = 0
	goto v
a9:
	I = 1
	goto v
ba:
	cf = o
	goto bb
bc:
	bc = 8
	goto bd
be:
	cj = 0
	goto bf
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, aT, aU, bd, K, aV, L, co, be, cp, bf, e, N, O, P int32
	var Q, f, g, bg, bh, cq, cr, aW, cs, ct, bi, cu, cv, bj, cw, cx int32
	var R, bk, bl, bm, bn, v, S, T, bo, U, bp, V, W, cy, cz, bq int32
	var br, w, x, cA, cB, aX, bs, aY, aZ, s, a0, c, a1, bt, X, Y int32
	var a2, bu, Z, a3, aa, cC, bv, cD, bw, h, ab, ac, ad, ae, i, j int32
	var bx, by, cE, cF, a4, cG, cH, bz, cI, cJ, bA, cK, cL, af, bB, bC int32
	var bD, bE, y, ag, ah, bF, ai, bG, aj, ak, cM, cN, bH, bI, z, A int32
	var cO, cP, a5, t, al, a6, am, an, a7, ao, ap, cQ, bJ, cR, bK, k int32
	var aq, ar, as, at, l, n, bL, bM, cS, cT, a8, cU, cV, bN, cW, cX int32
	var bO, cY, cZ, au, bP, bQ, bR, bS, B, av, aw, bT, ax, bU, ay, az int32
	var c0, c1, bV, bW, C, D, c2, c3, aA, bX, aB, bY, u, bZ, d, aC int32
	var o, aD, aE, a9, b0, aF, ba, aG, c4, b1, c5, b2, p, aH, aI, aJ int32
	var aK, q, r, b3, b4, c6, c7, bb, c8, c9, b5, da, db, b6, dc, dd int32
	var aL, b7, b8, b9, ca, E, aM, aN, cb, aO, cc, aP, aQ, de, df, cd int32
	var ce, F, G, dg, dh, H, cf, bc, cg, ch, ci, cj, ck, cl, aR, cm int32
	var aS, cn int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	switch l3 {
	case 0:
		goto a
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	if 8 < l3 {
		goto y
	}
	if l0 == l1 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dm
	bs = l0 + 8
	if bs == l1 {
		goto a
	}
	aZ = l0
	a0 = bs
	a1 = l4
	aY = aZ
	s = a0
	c = a1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = c + 8
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	bu = aY + 12
	Z = *(*int32)(unsafe.Add(a, uint32(bu)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(X) < uint32(a2) {
		goto k
	}
	cC = base.B2i32(Z == -1)
	bv = X - a2
	if base.B2i32(cC == 0)&base.B2i32(uint32(bv) < uint32(Z)) != 0 {
		goto k
	}
	if uint32(X) < uint32(a3) {
		goto l
	}
	cD = base.B2i32(aa == -1)
	bw = X - a3
	if base.B2i32(cD == 0)&base.B2i32(uint32(bw) < uint32(aa)) != 0 {
		goto l
	}
	if Y != 0 {
		goto A
	}
	h = 1
B:
	if Y != 0 {
		goto C
	}
	ab = 1
D:
	if aa == -1 {
		goto E
	}
	ac = aa
F:
	if Z == -1 {
		goto G
	}
	ad = Z
H:
	if ac < ad {
		goto I
	}
	ae = ad
J:
	if uint32(ae) < 4 {
		goto K
	}
	i = ab
	j = h
	bx = h
	by = ae
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cE != cF {
		goto M
	}
	a4 = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i+a4))))
	if cG != cH {
		y = a4
		goto b
	}
	bz = 2
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j+bz))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+bz))))
	if cI != cJ {
		goto N
	}
	bA = 3
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j+bA))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i+bA))))
	if cK != cL {
		goto O
	}
	af = 4
	bB = i + af
	bC = j + af
	bD = bx + af
	bE = by - af
	if 3 < uint32(bE) {
		i = bB
		j = bC
		bx = bD
		by = bE
		goto L
	}
	ag = bB
	ah = bC
	bF = bD
P:
	ai = ae + h
	if ai == ah {
		z = ag
		A = ai
		goto f
	}
	bG = ai - bF
	aj = ag
	ak = ah
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cM != cN {
		goto R
	}
	bH = 1
	bI = ak + bH
	if bI != ai {
		aj = aj + bH
		ak = bI
		goto Q
	}
	z = ag + bG
	A = ah + bG
f:
	if z == ab+ac {
		goto S
	}
	if ad+h == A {
		goto T
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	a5 = base.B2i32(cO < cP)
m:
	if a5 != 0 {
		goto U
	}
	dq = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(bt))) = dq
V:
	bX = s + 8
	if bX != l1 {
		aZ = s
		a0 = bX
		a1 = bt
		aY = aZ
		s = a0
		c = a1
		goto z
	}
a:
	m.StepsLeft = b
	return
y:
	aB = int32(uint32(l3) >> 1)
	bY = aB << 3
	u = l0 + bY
	m.StepsLeft = b - 1
	Fn2200(m, l0, u, l2, aB, l4, aB)
	a = m.M
	b = m.StepsLeft
	bZ = l3 - aB
	m.StepsLeft = b - 1
	Fn2200(m, u, l1, l2, bZ, l4+bY, bZ)
	a = m.M
	b = m.StepsLeft
	d = l0
	aC = l4
	o = u
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == l1 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = 4
	aF = *(*int32)(unsafe.Add(a, uint32(o+b0)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+b0)))
	if uint32(aD) < uint32(a9) {
		goto n
	}
	c4 = base.B2i32(aF == -1)
	b1 = aD - a9
	if base.B2i32(c4 == 0)&base.B2i32(uint32(b1) < uint32(aF)) != 0 {
		goto n
	}
	if uint32(aD) < uint32(ba) {
		goto o
	}
	c5 = base.B2i32(aG == -1)
	b2 = aD - ba
	if base.B2i32(c5 == 0)&base.B2i32(uint32(b2) < uint32(aG)) != 0 {
		goto o
	}
	if aE != 0 {
		goto Y
	}
	p = 1
Z:
	if aE != 0 {
		goto aa
	}
	aH = 1
ab:
	if aG == -1 {
		goto ac
	}
	aI = aG
ad:
	if aF == -1 {
		goto ae
	}
	aJ = aF
af:
	if aI < aJ {
		goto ag
	}
	aK = aJ
ah:
	if uint32(aK) < 4 {
		goto ai
	}
	q = aH
	r = p
	b3 = p
	b4 = aK
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if c6 != c7 {
		goto ak
	}
	bb = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+bb))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+bb))))
	if c8 != c9 {
		E = bb
		goto c
	}
	b5 = 2
	da = int32(*(*uint8)(unsafe.Add(a, uint32(r+b5))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(q+b5))))
	if da != db {
		goto al
	}
	b6 = 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(r+b6))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(q+b6))))
	if dc != dd {
		goto am
	}
	aL = 4
	b7 = q + aL
	b8 = r + aL
	b9 = b3 + aL
	ca = b4 - aL
	if 3 < uint32(ca) {
		q = b7
		r = b8
		b3 = b9
		b4 = ca
		goto aj
	}
	aM = b7
	aN = b8
	cb = b9
an:
	aO = aK + p
	if aO == aN {
		F = aM
		G = aO
		goto g
	}
	cc = aO - cb
	aP = aM
	aQ = aN
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if de != df {
		goto ap
	}
	cd = 1
	ce = aQ + cd
	if ce != aO {
		aP = aP + cd
		aQ = ce
		goto ao
	}
	F = aM + cc
	G = aN + cc
g:
	if F == aH+aI {
		goto aq
	}
	if aJ+p == G {
		goto ar
	}
	dg = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	H = base.B2i32(dg < dh)
p:
	if H != 0 {
		goto as
	}
	cf = d
at:
	ds = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = ds
	if H != 0 {
		goto au
	}
	bc = 0
av:
	cg = o + bc
	ch = 8
	ci = aC + ch
	if H != 0 {
		goto aw
	}
	cj = ch
ax:
	ck = d + cj
	if ck != u {
		d = ck
		aC = ci
		o = cg
		goto W
	}
	if l1 == cg {
		goto a
	}
	cl = o + bc
	aR = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int64)(unsafe.Add(a, uint32(aR+cl)))
	*(*int64)(unsafe.Add(a, uint32(aR+ci))) = dt
	cm = aR + 8
	if cl+cm != l1 {
		aR = cm
		goto ay
	}
	goto a
w:
	dr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dr
	goto a
x:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = l1 - 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	bd = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1-bd)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+bd)))
	if uint32(I) < uint32(aU) {
		goto q
	}
	co = base.B2i32(K == -1)
	be = I - aU
	if base.B2i32(co == 0)&base.B2i32(uint32(be) < uint32(K)) != 0 {
		goto q
	}
	if uint32(I) < uint32(aV) {
		goto r
	}
	cp = base.B2i32(L == -1)
	bf = I - aV
	if base.B2i32(cp == 0)&base.B2i32(uint32(bf) < uint32(L)) != 0 {
		goto r
	}
	if J != 0 {
		goto az
	}
	e = 1
aA:
	if J != 0 {
		goto aB
	}
	N = 1
aC:
	if L == -1 {
		goto aD
	}
	O = L
aE:
	if K == -1 {
		goto aF
	}
	P = K
aG:
	if O < P {
		goto aH
	}
	Q = P
aI:
	if uint32(Q) < 4 {
		goto aJ
	}
	f = N
	g = e
	bg = e
	bh = Q
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cq != cr {
		goto aL
	}
	aW = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g+aW))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f+aW))))
	if cs != ct {
		v = aW
		goto d
	}
	bi = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g+bi))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f+bi))))
	if cu != cv {
		goto aM
	}
	bj = 3
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g+bj))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f+bj))))
	if cw != cx {
		goto aN
	}
	R = 4
	bk = f + R
	bl = g + R
	bm = bg + R
	bn = bh - R
	if 3 < uint32(bn) {
		f = bk
		g = bl
		bg = bm
		bh = bn
		goto aK
	}
	S = bk
	T = bl
	bo = bm
aO:
	U = Q + e
	if U == T {
		w = S
		x = U
		goto h
	}
	bp = U - bo
	V = S
	W = T
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cy != cz {
		goto aQ
	}
	bq = 1
	br = W + bq
	if br != U {
		V = V + bq
		W = br
		goto aP
	}
	w = S + bp
	x = T + bp
h:
	if w == N+O {
		goto aR
	}
	if P+e == x {
		goto aS
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aX = base.B2i32(cA < cB)
s:
	if aX != 0 {
		goto aT
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dl
	m.StepsLeft = b
	return
d:
	w = f + v
	x = g + v
	goto h
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
az:
	e = J + aU
	goto aA
aB:
	N = J + aV
	goto aC
aD:
	O = bf
	goto aE
aF:
	P = be
	goto aG
aH:
	Q = O
	goto aI
aJ:
	S = N
	T = e
	bo = e
	goto aO
aL:
	v = 0
	goto d
aM:
	v = 2
	goto d
aN:
	v = 3
	goto d
aQ:
	w = V
	x = W
	goto h
aR:
	aX = 0
	goto s
aS:
	aX = 1
	goto s
aT:
	di = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dj
	m.StepsLeft = b
	return
b:
	z = i + y
	A = j + y
	goto f
l:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
A:
	h = Y + a2
	goto B
C:
	ab = Y + a3
	goto D
E:
	ac = bw
	goto F
G:
	ad = bv
	goto H
I:
	ae = ac
	goto J
K:
	ag = ab
	ah = h
	bF = h
	goto P
M:
	y = 0
	goto b
N:
	y = 2
	goto b
O:
	y = 3
	goto b
R:
	z = aj
	A = ak
	goto f
S:
	a5 = 0
	goto m
T:
	a5 = 1
	goto m
U:
	dn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dn
	if c == l4 {
		aA = l4
		goto i
	}
	t = c
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(al) < uint32(a6) {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(t-4)))
	an = t - 8
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)))
	cQ = base.B2i32(ap == -1)
	bJ = al - a6
	if base.B2i32(cQ == 0)&base.B2i32(uint32(bJ) < uint32(ap)) != 0 {
		goto t
	}
	if uint32(al) < uint32(a7) {
		goto u
	}
	cR = base.B2i32(am == -1)
	bK = al - a7
	if base.B2i32(cR == 0)&base.B2i32(uint32(bK) < uint32(am)) != 0 {
		goto u
	}
	if ao != 0 {
		goto aV
	}
	k = 1
aW:
	if ao != 0 {
		goto aX
	}
	aq = 1
aY:
	if am == -1 {
		goto aZ
	}
	ar = am
a0:
	if ap == -1 {
		goto a1
	}
	as = ap
a2:
	if ar < as {
		goto a3
	}
	at = as
a4:
	if uint32(at) < 4 {
		goto a5
	}
	l = aq
	n = k
	bL = k
	bM = at
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cS != cT {
		goto a7
	}
	a8 = 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(n+a8))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l+a8))))
	if cU != cV {
		B = a8
		goto e
	}
	bN = 2
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n+bN))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l+bN))))
	if cW != cX {
		goto a8
	}
	bO = 3
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(n+bO))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+bO))))
	if cY != cZ {
		goto a9
	}
	au = 4
	bP = l + au
	bQ = n + au
	bR = bL + au
	bS = bM - au
	if 3 < uint32(bS) {
		l = bP
		n = bQ
		bL = bR
		bM = bS
		goto a6
	}
	av = bP
	aw = bQ
	bT = bR
ba:
	ax = at + k
	if ax == aw {
		C = av
		D = ax
		goto j
	}
	bU = ax - bT
	ay = av
	az = aw
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if c0 != c1 {
		goto bc
	}
	bV = 1
	bW = az + bV
	if bW != ax {
		ay = ay + bV
		az = bW
		goto bb
	}
	C = av + bU
	D = aw + bU
j:
	if C == aq+ar {
		goto bd
	}
	if D == k+as {
		goto v
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if c2 < c3 {
		goto v
	}
	aA = t
i:
	dp = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = dp
	goto V
be:
	aA = l4
	goto i
e:
	C = l + B
	D = n + B
	goto j
u:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	k = ao + a6
	goto aW
aX:
	aq = ao + a7
	goto aY
aZ:
	ar = bK
	goto a0
a1:
	as = bJ
	goto a2
a3:
	at = ar
	goto a4
a5:
	av = aq
	aw = k
	bT = k
	goto ba
a7:
	B = 0
	goto e
a8:
	B = 2
	goto e
a9:
	B = 3
	goto e
bc:
	C = ay
	D = az
	goto j
bd:
	aA = t
	goto i
v:
	do = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(t))) = do
	if an != l4 {
		t = an
		goto aU
	}
	goto be
X:
	if d == u {
		goto a
	}
	aS = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int64)(unsafe.Add(a, uint32(d+aS)))
	*(*int64)(unsafe.Add(a, uint32(aS+aC))) = du
	cn = aS + 8
	if d+cn != u {
		aS = cn
		goto bf
	}
	goto a
c:
	F = q + E
	G = r + E
	goto g
o:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	p = aE + a9
	goto Z
aa:
	aH = aE + ba
	goto ab
ac:
	aI = b2
	goto ad
ae:
	aJ = b1
	goto af
ag:
	aK = aI
	goto ah
ai:
	aM = aH
	aN = p
	cb = p
	goto an
ak:
	E = 0
	goto c
al:
	E = 2
	goto c
am:
	E = 3
	goto c
ap:
	F = aP
	G = aQ
	goto g
aq:
	H = 0
	goto p
ar:
	H = 1
	goto p
as:
	cf = o
	goto at
au:
	bc = 8
	goto av
aw:
	cj = 0
	goto ax
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, j, y, k, e, aj, f, L, aT, aU, l, p, n, ak, bZ int32
	var z, b0, b1, b2, aV, aW, b3, b4, aX, aY, aZ, a0, al, a1, am, q int32
	var N, an, ao, ap, a2, aq, b5, O, b6, b7, b8, a3, a4, b9, ca, ar int32
	var as, a5, a6, a7, at, au, a8, a9, av, r, P, aw, Q, ba, R, bb int32
	var ax, S, cb, cc, cd, ce, bc, bd, cf, cg, T, U, A, V, s, be int32
	var bf, bg, ch, bh, ci, bi, bj, cj, bk, bl, t, W, ay, X, bm, bn int32
	var bo, ck, bp, cl, bq, br, cm, bs, bt, B, d, h, C, D, u, bu int32
	var bv, az, aA, bw, bx, aB, by, Y, bz, E, aC, bA, bB, aD, Z, aE int32
	var bC, bD, v, bE, aF, w, aG, bF, bG, aH, i, bH, bI, bJ, bK, bL int32
	var bM, aI, bN, aa, ab, F, x, o, bO, ac, aJ, aK, ad, G, cn, H int32
	var co, cp, cq, bP, bQ, bR, cr, cs, bS, aL, ae, aM, af, ag, I, aN int32
	var bT, bU, ah, aO, aP, aQ, aR, ai, J, ct, K, cu, cv, cw, bV, bW int32
	var bX, cx, cy, bY, aS int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	if l5 == 0 {
		goto b
	}
	g = l0
	c = l1
	j = l2
	y = l4
	k = l5
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(y <= l7)|base.B2i32(k <= l7) != 0 {
		goto q
	}
	if y == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(e) < uint32(aj))|base.B2i32(uint32(e-aj) < 2) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f != 0 {
		goto r
	}
	L = 1
s:
	aT = L + 1
	aU = 0
	l = aU
	p = aU - y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = g + l
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(uint32(ak) <= uint32(e))&base.B2i32(2 <= uint32(e-ak)) == 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f != 0 {
		goto u
	}
	z = 1
v:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bZ != b0 {
		goto w
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if b1 == b2 {
		goto x
	}
	aV = z + 1
	aW = aT
y:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if b3 < b4 {
		goto z
	}
x:
	aX = p + 1
	if aX != 0 {
		l = l + 8
		p = aX
		goto t
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if y <= k {
		goto A
	}
	if c == j {
		goto b
	}
	ae = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int64)(unsafe.Add(a, uint32(c+ae)))
	*(*int64)(unsafe.Add(a, uint32(l6+ae))) = cK
	aM = ae + 8
	if c+aM != j {
		ae = aM
		goto B
	}
	af = c
	ag = l6 + aM
	I = j - 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == af {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = ag - 8
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(uint32(ah) < uint32(aP))|base.B2i32(uint32(ah-aP) <= 1) != 0 {
		goto a
	}
	aQ = af - 8
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(uint32(ah) < uint32(aR))|base.B2i32(uint32(ah-aR) <= 1) != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ai != 0 {
		goto E
	}
	J = 1
F:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai != 0 {
		goto G
	}
	K = 1
H:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ct == cu {
		goto I
	}
	bW = K
	bX = J
J:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	if cy <= cx {
		goto h
	}
	cM = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cM
	bY = aQ
	aS = ag
K:
	if aS != l6 {
		af = bY
		ag = aS
		I = I - 8
		goto C
	}
	goto b
r:
	L = f + aj
	goto s
z:
	aY = 0 - p
	if aY < k {
		goto L
	}
	if p == -1 {
		goto M
	}
	a6 = base.I32_div_s(aY, int32(2))
	a7 = g + a6<<3 + l
	if c == j {
		goto N
	}
	at = (j - c) >> 3
	au = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(uint32(e) < uint32(au))|base.B2i32(uint32(e-au) < 2) != 0 {
		goto O
	}
	av = au + f
	if f != 0 {
		goto P
	}
	r = 1
Q:
	P = r + 1
	if f != 0 {
		goto R
	}
	A = at
	V = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(A) >> 1)
	be = s<<3 + V
	bf = *(*int32)(unsafe.Add(a, uint32(c+be)))
	if base.B2i32(uint32(e) < uint32(bf))|base.B2i32(uint32(e-bf) < 2) != 0 {
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, 1)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bg != ch {
		bi = r
		bj = bg
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, 2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bh != ci {
		bi = P
		bj = bh
		goto i
	}
	if s != 0 {
		A = s
		goto f
	}
	t = V
d:
	d = a7
	h = t
	C = int32(uint32(t) >> 3)
	D = a6
S:
	u = c + h
	if c == d {
		i = u
		goto c
	}
	if h == 0 {
		i = d
		goto c
	}
	bu = d + 8
	if c == bu {
		goto T
	}
	if h == 8 {
		goto U
	}
	aB = c - d
	by = 3
	Y = aB >> (uint(by) % 32)
	bz = h >> (uint(by) % 32)
	if bz == Y {
		goto V
	}
	aD = Y
	aE = bz
	bB = aD
	Z = aE
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = base.I32_rem_s(bB, Z)
	if bC != 0 {
		aD = Z
		aE = bC
		bB = aD
		Z = aE
		goto W
	}
	bD = d + Z<<3
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = bD - 8
	cF = *(*int64)(unsafe.Add(a, uint32(v)))
	aF = v
	aG = v + aB
	bE = aF
	w = aG
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cG
	bF = 3
	bG = (u - w) >> (uint(bF) % 32)
	if Y < bG {
		goto Z
	}
	aH = d + (Y-bG)<<(uint(bF)%32)
aa:
	if aH != v {
		aF = w
		aG = aH
		bE = aF
		w = aG
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = cF
	if v != d {
		bD = v
		goto X
	}
	i = d + h
c:
	bH = k - C
	bI = 0 - (D + p)
	bJ = C + D
	if bJ < k-bJ-p {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn2226(m, i, u, j, l3, bI, bH, l6, l7)
	a = m.M
	b = m.StepsLeft
	bK = d
	bL = i
	bM = D
	aI = C
	bN = n
ac:
	if aI != 0 {
		g = bN
		c = bK
		j = bL
		y = bM
		k = aI
		goto p
	}
	goto b
u:
	z = ak + f
	goto v
w:
	aV = z
	aW = L
	goto y
j:
	goto a
e:
	d = B
	h = a0
	C = aZ
	D = (B - g - l) >> 3
	goto S
ad:
	W = a1
	ay = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(uint32(W) >> 1)
	bm = ay + X<<3
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if base.B2i32(uint32(e) < uint32(bn))|base.B2i32(uint32(e-bn) < 2) != 0 {
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, 1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bo == ck {
		goto ae
	}
	bq = bo
	br = q
af:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if base.I32_extend8_s(bq) <= cm {
		goto l
	}
	if X != 0 {
		W = X
		goto k
	}
	B = ay
	goto e
L:
	aZ = base.I32_div_s(k, int32(2))
	a0 = aZ << 3
	if n == c {
		B = n
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	if base.B2i32(uint32(e) < uint32(al))|base.B2i32(uint32(e-al) < 2) != 0 {
		goto a
	}
	a1 = (c - g - l) >> 3
	am = al + f
	if f != 0 {
		goto ag
	}
	q = 1
ah:
	N = q + 1
	if f == 0 {
		goto ad
	}
	an = a1
	ao = n
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(uint32(an) >> 1)
	a2 = ao + ap<<3
	aq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(uint32(e) < uint32(aq))|base.B2i32(uint32(e-aq) < 2) != 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	O = aq + f
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b5 != b6 {
		goto aj
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if b7 == b8 {
		goto m
	}
	a3 = O + 1
	a4 = N
ak:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(am+(a4-q)))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if ca <= b9 {
		goto m
	}
	ar = ao
	as = ap
al:
	if as != 0 {
		an = as
		ao = ar
		goto ai
	}
	B = ar
	goto e
ag:
	q = am
	goto ah
m:
	ar = a2 + 8
	as = an + (ap ^ -1)
	goto al
aj:
	a3 = O
	a4 = q
	goto ak
M:
	a5 = g + l
	cz = *(*int64)(unsafe.Add(a, uint32(a5)))
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = cA
	*(*int64)(unsafe.Add(a, uint32(c))) = cz
	m.StepsLeft = b
	return
g:
	goto a
N:
	t = 0
	goto d
O:
	a8 = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(c+at<<(uint(a8)%32)&-8)))
	if base.B2i32(uint32(e) < uint32(a9))|base.B2i32(uint32(e-a9) < uint32(a8)) != 0 {
		goto g
	}
	goto a
P:
	r = av
	goto Q
R:
	aw = at
	Q = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	R = int32(uint32(aw) >> (uint(ba) % 32))
	bb = R<<3 + Q
	ax = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if base.B2i32(uint32(e) < uint32(ax))|base.B2i32(uint32(e-ax) <= uint32(ba)) != 0 {
		goto g
	}
	S = ax + f
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cb != cc {
		goto an
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cd == ce {
		T = Q
		U = R
		goto n
	}
	bc = S + 1
	bd = P
ao:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(av+(bd-r)))))
	if cg <= cf {
		T = Q
		U = R
		goto n
	}
	T = bb + 8
	U = aw + (R ^ -1)
n:
	if U != 0 {
		aw = U
		Q = T
		goto am
	}
	t = T
	goto d
an:
	bc = S
	bd = r
	goto ao
ap:
	t = bk
	goto d
i:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	if cj <= base.I32_extend8_s(bj) {
		goto aq
	}
	bk = be + 8
	bl = A + (s ^ -1)
	if bl != 0 {
		A = bl
		V = bk
		goto f
	}
	goto ap
aq:
	if s != 0 {
		A = s
		goto f
	}
	t = V
	goto d
ar:
	B = bs
	goto e
l:
	bs = bm + 8
	bt = W + (X ^ -1)
	if bt != 0 {
		W = bt
		ay = bs
		goto k
	}
	goto ar
ae:
	bp = int32(*(*uint8)(unsafe.Add(a, 2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bp == cl {
		goto l
	}
	bq = bp
	br = N
	goto af
T:
	cB = *(*int64)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto as
	}
at:
	bv = d + h
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB
	i = bv
	goto c
as:
	base.MemoryCopy(m, d, bu, h)
	goto at
U:
	az = u - 8
	aA = az - d
	bw = u - aA
	cC = *(*int64)(unsafe.Add(a, uint32(az)))
	bx = 0
	if base.B2i32(aA == bx)|base.B2i32(az == d) == bx {
		goto au
	}
av:
	*(*int64)(unsafe.Add(a, uint32(d))) = cC
	i = bw
	goto c
au:
	base.MemoryCopy(m, bw, d, aA)
	goto av
V:
	E = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = E + d
	cD = *(*int64)(unsafe.Add(a, uint32(aC)))
	bA = c + E
	cE = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = cE
	*(*int64)(unsafe.Add(a, uint32(bA))) = cD
	if c == aC+8 {
		goto ax
	}
	if E != h-8 {
		E = E + 8
		goto aw
	}
	i = c
	goto c
ax:
	i = c
	goto c
Z:
	aH = w + aB
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2226(m, n, d, i, l3, D, C, l6, l7)
	a = m.M
	b = m.StepsLeft
	bK = u
	bL = j
	bM = bI
	aI = bH
	bN = i
	goto ac
A:
	if g == c {
		goto b
	}
	aa = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int64)(unsafe.Add(a, uint32(g+aa)))
	*(*int64)(unsafe.Add(a, uint32(l6+aa))) = cH
	ab = aa + 8
	if g+ab != c {
		aa = ab
		goto ay
	}
	F = g
	x = c
	o = l6
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == j {
		goto aA
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(uint32(ac) < uint32(aJ))|base.B2i32(uint32(ac-aJ) <= 1) == 0 {
		goto aB
	}
	goto a
aA:
	bO = l6 - o + ab
	if bO == 0 {
		goto b
	}
	base.MemoryCopy(m, F, o, bO)
	m.StepsLeft = b
	return
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(uint32(ac) < uint32(aK))|base.B2i32(uint32(ac-aK) <= 1) != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ad != 0 {
		goto aC
	}
	G = 1
aD:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad != 0 {
		goto aE
	}
	H = 1
aF:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cn == co {
		goto aG
	}
	bQ = H
	bR = G
aH:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	if cs <= cr {
		goto o
	}
	cI = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cI
	bS = x + 8
	aL = o
aI:
	if aL != l6+ab {
		F = F + 8
		x = bS
		o = aL
		goto az
	}
	goto b
o:
	cJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	bS = x
	aL = o + 8
	goto aI
aC:
	G = ad + aJ
	goto aD
aE:
	H = ad + aK
	goto aF
aG:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cp == cq {
		goto o
	}
	bP = 1
	bQ = H + bP
	bR = G + bP
	goto aH
D:
	aN = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = aN - 8
	bU = ag + bT
	cL = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(I+aN))) = cL
	if bU != l6 {
		aN = bT
		goto aJ
	}
	goto b
h:
	cN = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cN
	bY = af
	aS = aO
	goto K
E:
	J = ai + aP
	goto F
G:
	K = ai + aR
	goto H
I:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if cv == cw {
		goto h
	}
	bV = 1
	bW = K + bV
	bX = J + bV
	goto J
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, j, y, k, e, aj, f, L, aT, aU, l, p, n, ak, bZ int32
	var z, b0, b1, b2, aV, aW, b3, b4, aX, aY, aZ, a0, al, a1, am, q int32
	var N, an, ao, ap, a2, aq, b5, O, b6, b7, b8, a3, a4, b9, ca, ar int32
	var as, a5, a6, a7, at, au, a8, a9, av, r, P, aw, Q, ba, R, bb int32
	var ax, S, cb, cc, cd, ce, bc, bd, cf, cg, T, U, A, V, s, be int32
	var bf, bg, ch, bh, ci, bi, bj, cj, bk, bl, t, W, ay, X, bm, bn int32
	var bo, ck, bp, cl, bq, br, cm, bs, bt, B, d, h, C, D, u, bu int32
	var bv, az, aA, bw, bx, aB, by, Y, bz, E, aC, bA, bB, aD, Z, aE int32
	var bC, bD, v, bE, aF, w, aG, bF, bG, aH, i, bH, bI, bJ, bK, bL int32
	var bM, aI, bN, aa, ab, F, x, o, bO, ac, aJ, aK, ad, G, cn, H int32
	var co, cp, cq, bP, bQ, bR, cr, cs, bS, aL, ae, aM, af, ag, I, aN int32
	var bT, bU, ah, aO, aP, aQ, aR, ai, J, ct, K, cu, cv, cw, bV, bW int32
	var bX, cx, cy, bY, aS int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	if l5 == 0 {
		goto b
	}
	g = l0
	c = l1
	j = l2
	y = l4
	k = l5
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(y <= l7)|base.B2i32(k <= l7) != 0 {
		goto q
	}
	if y == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(e) < uint32(aj))|base.B2i32(uint32(e-aj) < 2) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f != 0 {
		goto r
	}
	L = 1
s:
	aT = L + 1
	aU = 0
	l = aU
	p = aU - y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = g + l
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(uint32(ak) <= uint32(e))&base.B2i32(2 <= uint32(e-ak)) == 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f != 0 {
		goto u
	}
	z = 1
v:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bZ != b0 {
		goto w
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if b1 == b2 {
		goto x
	}
	aV = z + 1
	aW = aT
y:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if b3 < b4 {
		goto z
	}
x:
	aX = p + 1
	if aX != 0 {
		l = l + 8
		p = aX
		goto t
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if y <= k {
		goto A
	}
	if c == j {
		goto b
	}
	ae = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int64)(unsafe.Add(a, uint32(c+ae)))
	*(*int64)(unsafe.Add(a, uint32(l6+ae))) = cK
	aM = ae + 8
	if c+aM != j {
		ae = aM
		goto B
	}
	af = c
	ag = l6 + aM
	I = j - 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == af {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = ag - 8
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(uint32(ah) < uint32(aP))|base.B2i32(uint32(ah-aP) <= 1) != 0 {
		goto a
	}
	aQ = af - 8
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(uint32(ah) < uint32(aR))|base.B2i32(uint32(ah-aR) <= 1) != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ai != 0 {
		goto E
	}
	J = 1
F:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai != 0 {
		goto G
	}
	K = 1
H:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ct == cu {
		goto I
	}
	bW = K
	bX = J
J:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	if cy <= cx {
		goto h
	}
	cM = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cM
	bY = aQ
	aS = ag
K:
	if aS != l6 {
		af = bY
		ag = aS
		I = I - 8
		goto C
	}
	goto b
r:
	L = f + aj
	goto s
z:
	aY = 0 - p
	if aY < k {
		goto L
	}
	if p == -1 {
		goto M
	}
	a6 = base.I32_div_s(aY, int32(2))
	a7 = g + a6<<3 + l
	if c == j {
		goto N
	}
	at = (j - c) >> 3
	au = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(uint32(e) < uint32(au))|base.B2i32(uint32(e-au) < 2) != 0 {
		goto O
	}
	av = au + f
	if f != 0 {
		goto P
	}
	r = 1
Q:
	P = r + 1
	if f != 0 {
		goto R
	}
	A = at
	V = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(uint32(A) >> 1)
	be = s<<3 + V
	bf = *(*int32)(unsafe.Add(a, uint32(c+be)))
	if base.B2i32(uint32(e) < uint32(bf))|base.B2i32(uint32(e-bf) < 2) != 0 {
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, 1)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bg != ch {
		bi = r
		bj = bg
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, 2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bh != ci {
		bi = P
		bj = bh
		goto i
	}
	if s != 0 {
		A = s
		goto f
	}
	t = V
d:
	d = a7
	h = t
	C = int32(uint32(t) >> 3)
	D = a6
S:
	u = c + h
	if c == d {
		i = u
		goto c
	}
	if h == 0 {
		i = d
		goto c
	}
	bu = d + 8
	if c == bu {
		goto T
	}
	if h == 8 {
		goto U
	}
	aB = c - d
	by = 3
	Y = aB >> (uint(by) % 32)
	bz = h >> (uint(by) % 32)
	if bz == Y {
		goto V
	}
	aD = Y
	aE = bz
	bB = aD
	Z = aE
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = base.I32_rem_s(bB, Z)
	if bC != 0 {
		aD = Z
		aE = bC
		bB = aD
		Z = aE
		goto W
	}
	bD = d + Z<<3
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = bD - 8
	cF = *(*int64)(unsafe.Add(a, uint32(v)))
	aF = v
	aG = v + aB
	bE = aF
	w = aG
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cG
	bF = 3
	bG = (u - w) >> (uint(bF) % 32)
	if Y < bG {
		goto Z
	}
	aH = d + (Y-bG)<<(uint(bF)%32)
aa:
	if aH != v {
		aF = w
		aG = aH
		bE = aF
		w = aG
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = cF
	if v != d {
		bD = v
		goto X
	}
	i = d + h
c:
	bH = k - C
	bI = 0 - (D + p)
	bJ = C + D
	if bJ < k-bJ-p {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn2228(m, i, u, j, l3, bI, bH, l6, l7)
	a = m.M
	b = m.StepsLeft
	bK = d
	bL = i
	bM = D
	aI = C
	bN = n
ac:
	if aI != 0 {
		g = bN
		c = bK
		j = bL
		y = bM
		k = aI
		goto p
	}
	goto b
u:
	z = ak + f
	goto v
w:
	aV = z
	aW = L
	goto y
j:
	goto a
e:
	d = B
	h = a0
	C = aZ
	D = (B - g - l) >> 3
	goto S
ad:
	W = a1
	ay = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(uint32(W) >> 1)
	bm = ay + X<<3
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if base.B2i32(uint32(e) < uint32(bn))|base.B2i32(uint32(e-bn) < 2) != 0 {
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, 1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bo == ck {
		goto ae
	}
	bq = bo
	br = q
af:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if base.I32_extend8_s(bq) <= cm {
		goto l
	}
	if X != 0 {
		W = X
		goto k
	}
	B = ay
	goto e
L:
	aZ = base.I32_div_s(k, int32(2))
	a0 = aZ << 3
	if n == c {
		B = n
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	if base.B2i32(uint32(e) < uint32(al))|base.B2i32(uint32(e-al) < 2) != 0 {
		goto a
	}
	a1 = (c - g - l) >> 3
	am = al + f
	if f != 0 {
		goto ag
	}
	q = 1
ah:
	N = q + 1
	if f == 0 {
		goto ad
	}
	an = a1
	ao = n
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(uint32(an) >> 1)
	a2 = ao + ap<<3
	aq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(uint32(e) < uint32(aq))|base.B2i32(uint32(e-aq) < 2) != 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	O = aq + f
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b5 != b6 {
		goto aj
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if b7 == b8 {
		goto m
	}
	a3 = O + 1
	a4 = N
ak:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(am+(a4-q)))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if ca <= b9 {
		goto m
	}
	ar = ao
	as = ap
al:
	if as != 0 {
		an = as
		ao = ar
		goto ai
	}
	B = ar
	goto e
ag:
	q = am
	goto ah
m:
	ar = a2 + 8
	as = an + (ap ^ -1)
	goto al
aj:
	a3 = O
	a4 = q
	goto ak
M:
	a5 = g + l
	cz = *(*int64)(unsafe.Add(a, uint32(a5)))
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = cA
	*(*int64)(unsafe.Add(a, uint32(c))) = cz
	m.StepsLeft = b
	return
g:
	goto a
N:
	t = 0
	goto d
O:
	a8 = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(c+at<<(uint(a8)%32)&-8)))
	if base.B2i32(uint32(e) < uint32(a9))|base.B2i32(uint32(e-a9) < uint32(a8)) != 0 {
		goto g
	}
	goto a
P:
	r = av
	goto Q
R:
	aw = at
	Q = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	R = int32(uint32(aw) >> (uint(ba) % 32))
	bb = R<<3 + Q
	ax = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if base.B2i32(uint32(e) < uint32(ax))|base.B2i32(uint32(e-ax) <= uint32(ba)) != 0 {
		goto g
	}
	S = ax + f
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cb != cc {
		goto an
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cd == ce {
		T = Q
		U = R
		goto n
	}
	bc = S + 1
	bd = P
ao:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(av+(bd-r)))))
	if cg <= cf {
		T = Q
		U = R
		goto n
	}
	T = bb + 8
	U = aw + (R ^ -1)
n:
	if U != 0 {
		aw = U
		Q = T
		goto am
	}
	t = T
	goto d
an:
	bc = S
	bd = r
	goto ao
ap:
	t = bk
	goto d
i:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	if cj <= base.I32_extend8_s(bj) {
		goto aq
	}
	bk = be + 8
	bl = A + (s ^ -1)
	if bl != 0 {
		A = bl
		V = bk
		goto f
	}
	goto ap
aq:
	if s != 0 {
		A = s
		goto f
	}
	t = V
	goto d
ar:
	B = bs
	goto e
l:
	bs = bm + 8
	bt = W + (X ^ -1)
	if bt != 0 {
		W = bt
		ay = bs
		goto k
	}
	goto ar
ae:
	bp = int32(*(*uint8)(unsafe.Add(a, 2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bp == cl {
		goto l
	}
	bq = bp
	br = N
	goto af
T:
	cB = *(*int64)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto as
	}
at:
	bv = d + h
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB
	i = bv
	goto c
as:
	base.MemoryCopy(m, d, bu, h)
	goto at
U:
	az = u - 8
	aA = az - d
	bw = u - aA
	cC = *(*int64)(unsafe.Add(a, uint32(az)))
	bx = 0
	if base.B2i32(aA == bx)|base.B2i32(az == d) == bx {
		goto au
	}
av:
	*(*int64)(unsafe.Add(a, uint32(d))) = cC
	i = bw
	goto c
au:
	base.MemoryCopy(m, bw, d, aA)
	goto av
V:
	E = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = E + d
	cD = *(*int64)(unsafe.Add(a, uint32(aC)))
	bA = c + E
	cE = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = cE
	*(*int64)(unsafe.Add(a, uint32(bA))) = cD
	if c == aC+8 {
		goto ax
	}
	if E != h-8 {
		E = E + 8
		goto aw
	}
	i = c
	goto c
ax:
	i = c
	goto c
Z:
	aH = w + aB
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2228(m, n, d, i, l3, D, C, l6, l7)
	a = m.M
	b = m.StepsLeft
	bK = u
	bL = j
	bM = bI
	aI = bH
	bN = i
	goto ac
A:
	if g == c {
		goto b
	}
	aa = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int64)(unsafe.Add(a, uint32(g+aa)))
	*(*int64)(unsafe.Add(a, uint32(l6+aa))) = cH
	ab = aa + 8
	if g+ab != c {
		aa = ab
		goto ay
	}
	F = g
	x = c
	o = l6
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == j {
		goto aA
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(uint32(ac) < uint32(aJ))|base.B2i32(uint32(ac-aJ) <= 1) == 0 {
		goto aB
	}
	goto a
aA:
	bO = l6 - o + ab
	if bO == 0 {
		goto b
	}
	base.MemoryCopy(m, F, o, bO)
	m.StepsLeft = b
	return
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(uint32(ac) < uint32(aK))|base.B2i32(uint32(ac-aK) <= 1) != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ad != 0 {
		goto aC
	}
	G = 1
aD:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad != 0 {
		goto aE
	}
	H = 1
aF:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cn == co {
		goto aG
	}
	bQ = H
	bR = G
aH:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	if cs <= cr {
		goto o
	}
	cI = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cI
	bS = x + 8
	aL = o
aI:
	if aL != l6+ab {
		F = F + 8
		x = bS
		o = aL
		goto az
	}
	goto b
o:
	cJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	bS = x
	aL = o + 8
	goto aI
aC:
	G = ad + aJ
	goto aD
aE:
	H = ad + aK
	goto aF
aG:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cp == cq {
		goto o
	}
	bP = 1
	bQ = H + bP
	bR = G + bP
	goto aH
D:
	aN = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = aN - 8
	bU = ag + bT
	cL = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(I+aN))) = cL
	if bU != l6 {
		aN = bT
		goto aJ
	}
	goto b
h:
	cN = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cN
	bY = af
	aS = aO
	goto K
E:
	J = ai + aP
	goto F
G:
	K = ai + aR
	goto H
I:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if cv == cw {
		goto h
	}
	bV = 1
	bW = K + bV
	bX = J + bV
	goto J
}
func Fn2434(m *base.Module, l0 int32, l1 int32) int32 {
	var b1 uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b2, b, b3, b4, aD, O, b5, b6, i, b7, A, v, P, b8, B int32
	var w, b9, C, ca, aE, o, aF, cb, d, cc, Q, aG, cd, ce, R, aH int32
	var cf, aI, aJ, S, T, U, cg, ch, aK, ci, cj, ck, cl, aL, cm, cn int32
	var aM, D, aN, aO, co, cp, x, p, E, V, cq, W, cr, aP, aQ, aR int32
	var aS, aT, aU, cs, ct, aV, aW, cu, cv, e, aX, aY, g, aZ, cw, cx int32
	var cy, cz, cA, cB, cC, F, cD, cE, X, q, cF, cG, j, Y, Z, cH int32
	var aa, cI, a0, a1, a2, a3, a4, a5, cJ, cK, a6, a7, cL, cM, r, a8 int32
	var ab, ac, cN, cO, ad, a9, cP, cQ, f, ba, bb, ae, bc, bd, be, af int32
	var cR, bf, bg, bh, G, ag, bi, ah, ai, bj, bk, aj, bl, bm, bn, ak int32
	var bo, al, am, an, cS, bp, bq, ao, cT, br, bs, cU, cV, h, s, k int32
	var H, bt, bu, l, bv, ap, aq, cW, ar, cX, bw, cY, bx, by, bz, bA int32
	var bB, cZ, c0, bC, bD, c1, c2, y, c3, c4, as, at, c5, bE, au, bF int32
	var I, c6, bG, bH, bI, bJ, bK, c7, c8, c9, da, db, av, dc, dd, de int32
	var df, dg, dh, di, dj, dk, aw, dl, dm, dn, bL, bM, t, J, do, bN int32
	var z, dp, bO, u, bP, dq, dr, bQ, bR, ds, ax, bS, bT, dt, du, K int32
	var dv, bU, bV, dw, ay, dx, dy, dz, dA, L, dB int32
	var bW, n, bX, az, dC, aA, dD, bY, bZ, dE, dF, aB, aC, b0, dG, dH int64
	_, _, _, _ = ck, cp, dk, dz
	N = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if b3 == N {
		goto q
	}
	aD = 1
r:
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = b6
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto s
	}
	A = 0
t:
	v = i + A<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	P = v + A<<4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	if i == 0 {
		C = v
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(b8) {
		C = v
		goto k
	}
	B = i + 4
	w = A<<2 + i + 16
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(P) <= uint32(w) {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b9) < 2 {
		B = B + 4
		w = w + 16
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	C = w
k:
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 32
	if C != P {
		goto w
	}
	bN = N
x:
	z = b + 8
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+20)))
	if dp != 1 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dH = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = dH + 256
	u = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	bQ = 32 - dr
	bR = int32(1) << (uint(bQ) % 32)
	ds = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ds != 0 {
		goto y
	}
	ax = 0
z:
	if uint32(bP+dq) < uint32(int32(uint32(ax*3)>>2)) {
		goto h
	}
	bS = 2
	if uint32(bP) < uint32(int32(uint32(ax)>>(uint(bS)%32))) {
		goto A
	}
	bT = bR
B:
	m.StepsLeft = c - 1
	dt = Fn2367(m, u, bT)
	a = m.M
	c = m.StepsLeft
	if dt != 2 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn2442(m, u)
	a = m.M
	c = m.StepsLeft
h:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(z)+21)))
	if du != 1 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bU = dv << 2
	if 12 <= uint32(bU) {
		goto C
	}
	ay = 4
D:
	dx = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dx == 0 {
		goto i
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if int32(uint32(ay)>>(uint(32-dy)%32)) != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	dz = Fn2367(m, K, ay)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = b5
	m.G0 = b + 96
	m.StepsLeft = c
	return bN & 1
q:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	aD = base.B2i32(b4 == 6)
	goto r
s:
	A = int32(1) << (uint(32-b7) % 32)
	goto t
E:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dA = m.G0
	L = dA - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(L))) = T
	m.StepsLeft = c - 1
	dB = Fn10873(m, 8584077, L)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = dB
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aE = l1 + 12
	o = C
	aF = N
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(cb) {
		goto G
	}
	bW = *(*int64)(unsafe.Add(a, uint32(o)))
	d = base.I32_wrap_i64(bW)
	if bW&-4294967296 != -485331304448 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cc == -1 {
		goto a
	}
	Q = d & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if int32(1)<<(uint(cd)%32)&28 == 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	R = *(*int32)(unsafe.Add(a, uint32(ce)+3752))
	if R == 0 {
		goto a
	}
	aH = int32(uint32(d) >> 3)
	cf = *(*int32)(unsafe.Add(a, uint32(d&-4096)+16))
	aI = 5
	aJ = aH&511 + cf<<(uint(aI)%32)
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(S<<(uint(aI)%32)) <= uint32(aJ+1) {
		goto a
	}
	T = int32(uint32(aJ) >> 5)
	if uint32(S) <= uint32(T) {
		goto F
	}
	U = int32(1) << (uint(aH) % 32)
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+T<<2)))
	if U&ch == 0 {
		goto a
	}
	aK = Q + int32(uint32(d)>>6)&16380 - 192
	ci = 0
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if cj&U == ci {
		goto I
	}
	aL = aG
J:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if cn == 1 {
		goto K
	}
	aM = cm
L:
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	if D == 0 {
		goto a
	}
	aN = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	aO = D&-1048576 | int32(uint32(D)>>6)&16380 - 192
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	if aN&co != 0 {
		goto a
	}
	cp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aO))), base.Ui32(aN)))
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	n = *(*int64)(unsafe.Add(a, uint32(o)))
	p = base.I32_wrap_i64(n)
	if 18446743571198377983 < uint64(n) {
		goto M
	}
	E = 0
N:
	V = E & -1048576
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if cq != 0 {
		goto O
	}
	W = 2
	cr = *(*int32)(unsafe.Add(a, uint32(V)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if x == W {
		goto P
	}
	aQ = base.B2i32(aP == 3)
Q:
	if aQ != 1 {
		e = W
		goto d
	}
	aR = int32(uint32(E) >> 3)
	aS = int32(1) << (uint(aR) % 32)
	aT = V - -64
	aU = aT + int32(uint32(E)>>6)&16380 - 256
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	if aS&cs != 0 {
		e = W
		goto d
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	if ct&aS != 0 {
		goto R
	}
	aV = 1
	aW = aR&131071 + aV
	cu = 0
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(aW)>>3)&32764-256)))))
	e = base.B2i32(cv&(aV<<(uint(aW)%32)) != cu)
d:
	bX = n & -4294967296
	if bX != -485331304448 {
		goto S
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cF != -1 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	j = cG
U:
	Y = 0
	if j == Y {
		goto V
	}
	Z = j & -1048576
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cH != 0 {
		goto W
	}
	aa = 2
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if x == aa {
		goto X
	}
	a1 = base.B2i32(a0 == 3)
Y:
	if a1 != 1 {
		r = aa
		goto e
	}
	a2 = int32(uint32(j) >> 3)
	a3 = int32(1) << (uint(a2) % 32)
	a4 = Z - -64
	a5 = a4 + int32(uint32(j)>>6)&16380 - 256
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if a3&cJ != 0 {
		r = aa
		goto e
	}
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if cK&a3 != 0 {
		goto Z
	}
	a6 = 1
	a7 = a2&131071 + a6
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4+int32(uint32(a7)>>3)&32764-256)))))
	r = base.B2i32(cM&(a6<<(uint(a7)%32)) != cL)
e:
	a8 = O & 255
	if uint32(a8) < uint32(r) {
		goto aa
	}
	ab = r
ab:
	if base.B2i32(uint32(ab) <= uint32(e))|base.B2i32(ab != x) != 0 {
		h = j
		s = e
		k = Y
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	ac = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cN == ac {
		goto ac
	}
	ad = ac
	a9 = ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8397195
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 92
	m.StepsLeft = c - 1
	Fn3522(m, b - -64, b+80, b+52)
	a = m.M
	c = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cQ == 0 {
		aA = n
		goto l
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if az == dC {
		aA = n
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = az
l:
	if ad != 0 {
		goto ae
	}
af:
	dD = *(*int64)(unsafe.Add(a, uint32(o)))
	if aA != dD {
		goto ag
	}
ah:
	h = j
	s = x
	k = 1
c:
	H = s & 255
	bt = 0
	aC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bu = base.I32_wrap_i64(aC)
	if 18446743571198377983 < uint64(aC) {
		goto ai
	}
	l = bt
aj:
	if base.B2i32(H == bt)|base.B2i32(l == 0) != 0 {
		as = k
		goto m
	}
	bv = O & 255
	if uint32(H) < uint32(bv) {
		goto ak
	}
	ap = bv
al:
	aq = l & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cW != 0 {
		goto am
	}
	ar = 2
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cY == ar {
		goto an
	}
	bx = base.B2i32(bw == 3)
ao:
	if bx != 1 {
		y = ar
		goto f
	}
	by = int32(uint32(l) >> 3)
	bz = int32(1) << (uint(by) % 32)
	bA = aq - -64
	bB = bA + int32(uint32(l)>>6)&16380 - 256
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	if bz&cZ != 0 {
		y = ar
		goto f
	}
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	if c0&bz != 0 {
		goto ap
	}
	bC = 1
	bD = by&131071 + bC
	c1 = 0
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA+int32(uint32(bD)>>3)&32764-256)))))
	y = base.B2i32(c2&(bC<<(uint(bD)%32)) != c1)
f:
	if base.B2i32(x != ap)|base.B2i32(uint32(ap) <= uint32(y)) != 0 {
		as = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 8500832
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 32
	m.StepsLeft = c - 1
	Fn3522(m, b - -64, b+80, b+52)
	a = m.M
	c = m.StepsLeft
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if c4 == 0 {
		goto n
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if b0 == dG {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b0
n:
	as = 1
m:
	at = O & 255
	if base.B2i32(aD == 0)|base.B2i32(uint32(at) <= uint32(H)) != 0 {
		goto j
	}
	if l != 0 {
		goto aq
	}
	au = 0
ar:
	if h == 0 {
		goto b
	}
	bF = h & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(bF)))
	if I != 0 {
		goto as
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if int32(1)<<(uint(c9)%32)&12 == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	da = Fn3802(m, at, h, d)
	a = m.M
	c = m.StepsLeft
	if da != 0 {
		goto b
	}
	av = 0
o:
	if av != 0 {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dd = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dc)+uint32(_consts[85]))), uint32(dd))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if de != 6 {
		goto j
	}
	df = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(dg) {
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+52))
	m.StepsLeft = c - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dh
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+8)) = uint8(aw)
	dl = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+25)) = uint16(dl)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25400680
j:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = as | aF
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = dm + 16
	J = dn + 4
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bM) <= uint32(t) {
		goto au
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(do) < 2 {
		t = t + 16
		J = J + 4
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if bM != t {
		o = t
		aF = bL
		goto H
	}
	bN = bL
	goto x
I:
	ck = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aK))), base.Ui32(U)))
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	aL = cl
	goto J
K:
	aM = d
	goto L
M:
	E = p
	goto N
O:
	e = 2
	goto d
P:
	aQ = base.B2i32(int32(1)<<(uint(aP)%32)&140 != 0)
	goto Q
R:
	e = 0
	goto d
S:
	aX = 0
	if bX != -498216206336 {
		goto av
	}
	aY = 0
	if p == aY {
		q = aX
		goto g
	}
	g = p
aw:
	b1++
	if b1&8191 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if cw&48 != 0 {
		q = g
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy != 25437567 {
		q = g
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+672))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cA == cC {
		q = g
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if F != 0 {
		goto ax
	}
ay:
	q = 0
g:
	if q != p {
		j = q
		goto U
	}
	h = 0
	s = e
	k = aY
	goto c
av:
	h = aX
	s = e
	k = 0
	goto c
ax:
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if cD&1 != 0 {
		goto az
	}
	X = F
aA:
	if X != 0 {
		g = X
		goto aw
	}
	goto ay
az:
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	X = cE & -8
	goto aA
T:
	h = 0
	s = e
	k = 0
	goto c
V:
	h = 0
	s = e
	k = Y
	goto c
W:
	r = 2
	goto e
X:
	a1 = base.B2i32(int32(1)<<(uint(a0)%32)&140 != 0)
	goto Y
Z:
	r = 0
	goto e
aa:
	ab = a8
	goto ab
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	ad = l1
	a9 = cO
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ad)+104)) = a9
	goto af
ag:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = 32
	bb = b + ba
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ae))) = bZ
	dE = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = bZ
	dF = *(*int64)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = c - 1
	Fn2366(m, f, b)
	a = m.M
	c = m.StepsLeft
	aB = *(*int64)(unsafe.Add(a, uint32(bb)))
	bc = base.I32_wrap_i64(aB)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	be = ba - bd
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aB&-4294967296 == -485331304448 {
		goto aB
	}
	bf = -1640531527
	bg = (base.I32_wrap_i64(int64(uint64(aB)>>32)) ^ base.I32_rotl(bc*bf, int32(5))) * bf
aC:
	bh = bg * -1640531527
	if uint32(bh) <= 1 {
		goto aD
	}
	G = bh & -2
aE:
	ag = int32(uint32(G) >> (uint(bd) % 32))
	bi = 2
	ah = af + ag<<(uint(bi)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) < uint32(bi) {
		goto aF
	}
	bk = -1
	aj = 1
	bl = ai
	bm = ah
	bn = ag
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl | ak
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = (aj + bn) & int32(int64(bk<<(uint(be)%32))^int64(bk))
	am = bo + al<<2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(ak) < uint32(an) {
		aj = aj + ak
		bl = an
		bm = am
		bn = al
		goto aG
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	bp = an
	bq = am
	ao = bo + int32(1)<<(uint(32-cS)%32)<<2 + al<<4
aH:
	if bp == 1 {
		goto aI
	}
	bs = G
aJ:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(ao))) = dF
	cU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cU + 1
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cV)
	goto ah
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bg = cR
	goto aC
aD:
	G = -2
	goto aE
aF:
	if af != 0 {
		goto aK
	}
	bj = 0
aL:
	bp = ai
	bq = ah
	ao = af + bj<<2 + ag<<4
	goto aH
aK:
	bj = int32(1) << (uint(be) % 32)
	goto aL
aI:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cT - br
	bs = G | br
	goto aJ
ai:
	l = bu
	goto aj
ak:
	ap = H
	goto al
am:
	y = 2
	goto f
an:
	bx = base.B2i32(int32(1)<<(uint(bw)%32)&140 != 0)
	goto ao
ap:
	y = 0
	goto f
aq:
	c5 = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if c5 != 0 {
		goto aM
	}
	bE = bu
aN:
	au = bE
	goto ar
aM:
	bE = 0
	goto aN
b:
	if au == 0 {
		goto p
	}
	m.StepsLeft = c - 1
	db = Fn3802(m, at, d, au)
	a = m.M
	c = m.StepsLeft
	if db != 0 {
		goto p
	}
	av = 0
	goto o
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+240))
	if d == c6 {
		goto b
	}
	bG = d & -4096
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if bH == 25952916 {
		goto aO
	}
	bJ = bH
aP:
	bK = bJ + int32(uint32(d)>>6)&60
	c7 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = int32(int64(c7) | int64(int32(1)<<(uint(int32(uint32(d)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(I)+240)) = d
	goto b
aO:
	m.StepsLeft = c - 1
	bI = Fn3387(m, I+232, bG)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		goto b
	}
	bJ = bI
	goto aP
p:
	av = 1
	goto o
y:
	ax = bR
	goto z
A:
	bT = bS << (uint(bQ) % 32)
	goto B
C:
	bV = 1
	dw = base.I32_div_u_s(bU|2, int32(3))
	ay = bV << (uint(0-base.I32_clz(dw-bV)) % 32)
	goto D
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, e, u, Y, bU, bV, A, aL, Z, bW, bX, aa, ab, aM, bY, B int32
	var bZ, C, b0, b1, D, ac, ad, ae, b2, b3, af, b4, b5, c, b6, b7 int32
	var b8, v, w, aN, aO, aP, b9, aQ, aR, aS, ca, cb, aT, h, cc, E int32
	var cd, ce, F, ag, ah, ai, cf, cg, aj, ch, ci, n, cj, ck, cl, cm int32
	var cn, co, cp, aU, aV, cq, aW, aX, aY, cr, cs, aZ, o, ct, r, cu int32
	var cv, a0, ak, cw, al, G, a1, cx, a2, cy, H, cz, cA, I, am, an int32
	var ao, cB, cC, ap, cD, cE, i, J, cF, cG, cH, cI, cJ, a3, p, a4 int32
	var K, cK, cL, L, aq, ar, as, cM, cN, at, cO, cP, j, cQ, cR, cS int32
	var cT, cU, cV, cW, s, cX, cY, a5, au, cZ, av, N, a6, c0, a7, c1 int32
	var O, c2, c3, P, aw, ax, ay, c4, c5, az, c6, c7, k, Q, c8, c9 int32
	var da, db, dc, a8, d, a9, ba, dd, bb, bc, de, bd, df, dg, be, dh int32
	var di, R, q, dj, dk, bf, bg, dl, dm, dn, do, dp, S, dq, dr, T int32
	var aA, aB, aC, ds, dt, aD, du, dv, l, dw, dx, dy, dz, bh, dA, dB int32
	var bi, bj, dC, U, dD, x, dE, dF, dG, dH, bk, bl, dI, bm, bn, dJ int32
	var bo, dK, dL, bp, dM, bq, br, dN, bs, bt, aE, dO, bu, dP, dQ, aF int32
	var bv, dR, bw, bx, dS, dT, by, bz, y, t, f, dU, dV, bA, z, bB int32
	var dW, bC, dX, dY, aG, bD, bE, bF, bG, bH, dZ, d0, bI, bJ, V, bK int32
	var bL, bM, d1, d2, d3, aH, bN, W, X, d4, d5, bO, d6, aI, d7, g int32
	var aJ, d8 int32
	var aK, bP, bQ, d9, ea, eb, bR, ec, bS, ed, ee, ef int64
	bT = m.G0
	e = bT - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if Y == 0 {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	*(*int32)(unsafe.Add(a, uint32(Y)+104)) = bV + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if Z == 0 {
		aa = aL
		ab = A
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+108))
	if uint32(bX) <= uint32(bW) {
		aM = A
		goto C
	}
	aa = aL
	ab = A
i:
	if uint32(aa) < uint32(e) {
		goto D
	}
	aM = ab
C:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+72)) = uint8(bY)
	g = 0
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if aJ != 0 {
		goto E
	}
F:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
D:
	B = l0 + 628
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(B+bZ<<5))))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(b0) <= 31 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = (0-ac)&7 + ac
	ae = ad + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(b2) < uint32(ae))|base.B2i32(uint32(ae) < uint32(ac)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae
	if ad != 0 {
		c = ad
		goto k
	}
j:
	m.StepsLeft = b - 1
	b3 = Fn2611(m, C, 32)
	a = m.M
	b = m.StepsLeft
	af = b3
H:
	if af != 0 {
		c = af
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b4)+73)) = uint8(b5)
	g = 0
	goto a
B:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = bU
	ab = u
	goto i
k:
	b6 = 1023
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b6)
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b8 = b7 & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aK<<32 | aK + 4294967296
	v = l0 + 624
	w = l0 + 948
	aN = 268435453
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aO != 0 {
		goto J
	}
	aS = 0
	m.StepsLeft = b - 1
	ca = Fn3351(m, w, e+12, aS)
	a = m.M
	b = m.StepsLeft
	if ca == aS {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aT = cb
K:
	h = aT & 255
	switch h - 3 {
	case 0:
		goto L
	default:
	case 6:
		goto M
	case 9:
		goto N
	}
	cW = m.G0
	s = cW - 32
	m.G0 = s
	switch h - 11 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	a5 = 28
	au = 255
	if base.B2i32(uint32((h-a5)&au) < uint32(a5))|base.B2i32(uint32((h-73)&au) < 6)|(base.B2i32(h == 17)|base.B2i32(uint32((h-56)&au) < 16)) != 0 {
		goto f
	}
	switch h - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((h-25)&255) < 3 {
		goto f
	}
	m.StepsLeft = b - 1
	cZ = Fn3366(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cZ
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, s+16)
	a = m.M
	b = m.StepsLeft
	d = 0
c:
	m.G0 = s + 32
	if d == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a9 != 0 {
		goto Q
	}
	bc = e + 13
	m.StepsLeft = b - 1
	de = Fn3351(m, w, bc, 1)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto b
	}
	bd = bc
R:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if df == 110 {
		goto S
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dz + bh
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dA - bh) & 3
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bi = dB - 1023
	if 22 < uint32(bi) {
		goto T
	}
	bj = int32(1) << (uint(bi) % 32)
	if bj&7907328 != 0 {
		goto U
	}
	if bj&17 == 0 {
		goto V
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dC&2 == 0 {
		x = d
		goto l
	}
	U = d
g:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dD | 2
	x = U
l:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(dF))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x + 12
	dG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dG + 1
m:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if dH == 3 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bk != 0 {
		goto W
	}
	bn = e + 14
	m.StepsLeft = b - 1
	dJ = Fn3351(m, w, bn, 1)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto X
	}
	bo = bn
Y:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dK == 3 {
		goto Z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bq = 1
	br = dM + bq
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = br
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dN - bq) & 3
	aF = br
aa:
	if aF != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	dS = Fn3351(m, w, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto ac
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	by = dT
ad:
	if by&255 == 12 {
		goto ae
	}
	bz = base.I32_wrap_i64(aK)
	y = m.G0
	t = y + -64
	m.G0 = t
	m.StepsLeft = b - 1
	f = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	bA = f + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	m.StepsLeft = b - 1
	z = Fn3273(m, l0+88, bz)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bB) <= uint32(z) {
		goto ag
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bC = dW + z
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+z<<2)))
	aG = bz - dY
	if z != 0 {
		goto ah
	}
	bG = 1073741823
	if uint32(aG-bG) < 3221225472 {
		V = bG
		goto o
	}
	bH = 1073741823
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+52))
	bI = d0 + aG
	if uint32(bH) <= uint32(bI) {
		goto ai
	}
	bJ = bI
aj:
	V = bJ
o:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = V
	bK = y + -11
	bL = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, bK, bL, y+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bC
	bM = y + -22
	m.StepsLeft = b - 1
	Fn2728(m, bM, bL, y+-48)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	m.StepsLeft = b - 1
	d3 = Fn1116(m, f, d2, d1, bC, V, 182, t)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		goto ak
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bN != 0 {
		goto al
	}
	aI = aH
am:
	if aI != bA {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = t - -64
ac:
	g = 0
	goto a
G:
	m.StepsLeft = b - 1
	b1 = Fn2612(m, C, 32)
	a = m.M
	b = m.StepsLeft
	af = b1
	goto H
b:
	g = 0
	goto a
X:
	g = 0
	goto a
N:
	aE = l0 + 756
	dO = *(*int32)(unsafe.Add(a, uint32(aE)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO + bu
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dP - bu) & 3
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = dQ
	goto aa
ap:
	bt = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 141, bt, 1)
	a = m.M
	b = m.StepsLeft
	g = bt
	goto a
J:
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO - aP
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aQ = (b9 + aP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v+aQ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aR)
	aT = aR
	goto K
M:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(B+cp<<5))))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if aU != 0 {
		goto aq
	}
	aY = 0
	m.StepsLeft = b - 1
	cr = Fn3351(m, w, e+11, aY)
	a = m.M
	b = m.StepsLeft
	if cr == aY {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	aZ = cs
ar:
	o = aZ & 255
	ct = m.G0
	r = ct - 32
	m.G0 = r
	switch o - 11 {
	case 0:
		goto as
	default:
	case 2:
		goto at
	}
	a0 = 28
	ak = 255
	if base.B2i32(uint32((o-a0)&ak) < uint32(a0))|base.B2i32(uint32((o-73)&ak) < 6)|(base.B2i32(o == 17)|base.B2i32(uint32((o-56)&ak) < 16)) != 0 {
		goto h
	}
	switch o - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto h
	default:
	}
	if uint32((o-25)&255) < 3 {
		goto h
	}
	m.StepsLeft = b - 1
	cw = Fn3366(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cw
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, r+16)
	a = m.M
	b = m.StepsLeft
	p = 0
d:
	m.G0 = r + 32
	if p == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cK = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if uint32(cK) <= 19 {
		goto au
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ar = (0-aq)&7 + aq
	as = ar + 20
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if base.B2i32(uint32(cM) < uint32(as))|base.B2i32(uint32(as) < uint32(aq)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = as
	if ar != 0 {
		j = ar
		goto r
	}
q:
	m.StepsLeft = b - 1
	cN = Fn2611(m, K, 20)
	a = m.M
	b = m.StepsLeft
	at = cN
av:
	if at != 0 {
		j = at
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+73)) = uint8(cP)
	g = 0
	goto a
L:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bQ = *(*int64)(unsafe.Add(a, uint32(B+cc<<5)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cd = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(cd) <= 15 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ah = (0-ag)&7 + ag
	ai = ah + 16
	cf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cf) < uint32(ai))|base.B2i32(uint32(ai) < uint32(ag)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	if ah != 0 {
		n = ah
		goto t
	}
s:
	m.StepsLeft = b - 1
	cg = Fn2611(m, E, 16)
	a = m.M
	b = m.StepsLeft
	aj = cg
ax:
	if aj != 0 {
		n = aj
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+73)) = uint8(ci)
	goto b
t:
	cj = 1024
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = bQ
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	cl = ck & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(cl)
	d9 = int64(uint64(bQ) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(d9)
	cm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cm))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 12
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cn + 1
	co = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co | 2
	goto m
aw:
	m.StepsLeft = b - 1
	ce = Fn2612(m, E, 16)
	a = m.M
	b = m.StepsLeft
	aj = ce
	goto ax
aq:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aU - aV
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aW = (cq + aV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v+aW<<5))))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aX)
	aZ = aX
	goto ar
at:
	m.StepsLeft = b - 1
	cv = Fn2884(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = cv
	goto d
as:
	m.StepsLeft = b - 1
	cu = Fn2883(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = cu
	goto d
h:
	al = 0
	m.StepsLeft = b - 1
	G = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if G == al {
		p = al
		goto d
	}
	a1 = l0 + 628
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eb = *(*int64)(unsafe.Add(a, uint32(a1+cx<<5)))
	if G == 536870925 {
		goto ay
	}
az:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(cz) <= 23 {
		goto aA
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = (0-am)&7 + am
	ao = an + 24
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(cB) < uint32(ao))|base.B2i32(uint32(ao) < uint32(am)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ao
	if an != 0 {
		i = an
		goto v
	}
u:
	m.StepsLeft = b - 1
	cC = Fn2611(m, H, 24)
	a = m.M
	b = m.StepsLeft
	ap = cC
aB:
	if ap != 0 {
		i = ap
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(cD)+73)) = uint8(cE)
	p = al
	goto d
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+168))
	*(*int32)(unsafe.Add(a, uint32(a2)+168)) = cy + 1
	goto az
v:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	cF = 1030
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = eb
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cH = cG & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bR = *(*int64)(unsafe.Add(a, uint32(a1+cI<<5)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bR
	m.StepsLeft = b - 1
	cJ = Fn2867(m, l0, G, l1, r+8, J)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto aC
	}
	a3 = J
aD:
	p = a3
	goto d
aA:
	m.StepsLeft = b - 1
	cA = Fn2612(m, H, 24)
	a = m.M
	b = m.StepsLeft
	ap = cA
	goto aB
aC:
	a3 = i
	goto aD
r:
	cQ = 1097
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	cS = cR & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = base.I64_extend_i32_u(a4)<<32 | ea
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	cT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cT))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j + 12
	cU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cU + 1
	cV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV | 2
	goto m
au:
	m.StepsLeft = b - 1
	cL = Fn2612(m, K, 20)
	a = m.M
	b = m.StepsLeft
	at = cL
	goto av
P:
	m.StepsLeft = b - 1
	cY = Fn2884(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	d = cY
	goto c
O:
	m.StepsLeft = b - 1
	cX = Fn2883(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	d = cX
	goto c
f:
	av = 0
	m.StepsLeft = b - 1
	N = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if N == av {
		d = av
		goto c
	}
	a6 = l0 + 628
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ec = *(*int64)(unsafe.Add(a, uint32(a6+c0<<5)))
	if N == 536870925 {
		goto aE
	}
aF:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(c2) <= 23 {
		goto aG
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ax = (0-aw)&7 + aw
	ay = ax + 24
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(c4) < uint32(ay))|base.B2i32(uint32(ay) < uint32(aw)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ay
	if ax != 0 {
		k = ax
		goto x
	}
w:
	m.StepsLeft = b - 1
	c5 = Fn2611(m, O, 24)
	a = m.M
	b = m.StepsLeft
	az = c5
aH:
	if az != 0 {
		k = az
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c6)+73)) = uint8(c7)
	d = av
	goto c
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)+168))
	*(*int32)(unsafe.Add(a, uint32(a7)+168)) = c1 + 1
	goto aF
x:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	c8 = 1030
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c8)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = ec
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	da = c9 & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bS = *(*int64)(unsafe.Add(a, uint32(a6+db<<5)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bS
	m.StepsLeft = b - 1
	dc = Fn2867(m, l0, N, l1, s+8, Q)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto aI
	}
	a8 = Q
aJ:
	d = a8
	goto c
aG:
	m.StepsLeft = b - 1
	c3 = Fn2612(m, O, 24)
	a = m.M
	b = m.StepsLeft
	az = c3
	goto aH
aI:
	a8 = k
	goto aJ
Q:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a9 - ba
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = (dd + ba) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bb
	bd = v + bb<<5
	goto R
S:
	if l1 == 1 {
		goto aK
	}
aL:
	R = 0
	m.StepsLeft = b - 1
	q = Fn2839(m, l0, R, l2, 1, R, R)
	a = m.M
	b = m.StepsLeft
	if q == R {
		goto b
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dj != 1030 {
		goto e
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dk&1 != 0 {
		goto e
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bf != 1099 {
		goto aM
	}
	dn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dn != 0 {
		goto e
	}
y:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	dp = do | 2
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(dp)
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dq = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if uint32(dq) <= 23 {
		goto aN
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aB = (0-aA)&7 + aA
	aC = aB + 24
	ds = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if base.B2i32(uint32(ds) < uint32(aC))|base.B2i32(uint32(aC) < uint32(aA)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aC
	if aB != 0 {
		l = aB
		goto A
	}
z:
	m.StepsLeft = b - 1
	dt = Fn2611(m, S, 24)
	a = m.M
	b = m.StepsLeft
	aD = dt
aO:
	if aD != 0 {
		l = aD
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(du)+73)) = uint8(dv)
	g = 0
	goto a
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(be)+88)))
	di = dh | 8
	*(*uint16)(unsafe.Add(a, uint32(be)+88)) = uint16(di)
	goto aL
aM:
	if bf != 1047 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+69)))
	if dl&24 != 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bg)+60))
	if dm == 0 {
		goto y
	}
	goto e
A:
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(q)+8)))
	dw = 1148
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	dy = dx & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(dy)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ed | ee<<32
	U = l
	goto g
aN:
	m.StepsLeft = b - 1
	dr = Fn2612(m, S, 24)
	a = m.M
	b = m.StepsLeft
	aD = dr
	goto aO
T:
	U = d
	goto g
U:
	x = d
	goto l
V:
	U = d
	goto g
n:
	bs = aN - 1
	if bs != 0 {
		aN = bs
		goto I
	}
	goto ap
W:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bk - bl
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bm = (dI + bl) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bm
	bo = v + bm<<5
	goto Y
Z:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if dL != 9 {
		goto n
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, bp, 1)
	a = m.M
	b = m.StepsLeft
	g = bp
	goto a
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(B+d7<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ef)
	g = c
	goto a
ab:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - bv
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bw = (dR + bv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(v+bw<<5))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bx)
	by = bx
	goto ad
ag:
	m.StepsLeft = b - 1
	Fn10874(m, z, bB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(dU)+73)) = uint8(dV)
	goto p
ah:
	bD = 1073741823
	bE = aG + 1
	if uint32(bD) <= uint32(bE) {
		goto aP
	}
	bF = bE
aQ:
	V = bF
	goto o
aP:
	bF = bD
	goto aQ
ai:
	bJ = bH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2729(m, l0, f, 180)
	a = m.M
	b = m.StepsLeft
	goto p
al:
	W = aH
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	if X != 0 {
		goto aS
	}
aT:
	bO = W + 4
	if uint32(bO) < uint32(aH+bN<<2) {
		W = bO
		goto aR
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = d6
	goto am
aS:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+28)))
	if d4&1 != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	d5 = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	goto aV
an:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto ao
E:
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+104))
	*(*int32)(unsafe.Add(a, uint32(aJ)+104)) = d8 - 1
	goto F
}
func Fn3141(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, F, bl, u, G, bm, aw, H, bn, ax, I, J, ay, K, az, bo int32
	var aA, bp, aB, bq, br, bs, bt, L, bu, e, d, aC, aD, s, c, bv int32
	var bw, N, w, aE, bx, by, bz, bA, bB, aF, bC, bD, bE, bF, aG, bG int32
	var bH, aH, bI, bJ, O, bK, P, Q, aI, bL, bM, bN, bO, bP, aJ, bQ int32
	var aK, bR, bS, R, bT, S, T, aL, bU, bV, bW, bX, bY, aM, bZ, aN int32
	var b0, b1, U, b2, V, b3, W, X, Y, x, b4, p, Z, aO, b5, b6 int32
	var b7, b8, b9, aP, ca, cb, aQ, cc, aa, cd, ce, cf, cg, l, aR, ab int32
	var aS, ch, ci, cj, ck, cl, aT, cm, cn, co, ac, cp, cq, q, ad, aU int32
	var cr, cs, ct, cu, cv, aV, cw, cx, cy, ae, cz, cA, cB, cC, n, y int32
	var aW, cD, cE, cF, cG, cH, cI, aX, cJ, cK, cL, af, cM, cN, o, z int32
	var aY, cO, cP, aZ, cQ, cR, cS, a0, cT, cU, cV, ag, cW, cX, a1, a2 int32
	var cY, cZ, ah, c0, c1, c2, i, A, a3, c3, c4, a4, c5, c6, c7, c8 int32
	var a5, ai, aj, c9, da, db, a6, dc, dd, ak, de, df, al, dg, dh, am int32
	var di, dj, dk, dl, B, dm, dn, C, do, a7, a8, an, dp, g, h, t int32
	var dq, dr, f, a9, v, D, ds, dt, du, dv, dw, ba, dx, dy, bb, dz int32
	var j, dA, E, bc, dB, dC, dD, dE, dF, bd, dG, dH, dI, dJ, be, dK int32
	var dL, bf, dM, dN, ao, dO, ap, dP, dQ, dR, dS, dT, bg, dU, dV, dW int32
	var aq, dX, r, ar, bh, dY, dZ, d0, d1, d2, bi, d3, d4, d5, as, d6 int32
	var k int32
	var at, bj, au, bk float64
	_, _ = bC, dG
	av = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bl != 1 {
		e = av
		goto f
	}
	switch F {
	case 0:
		goto n
	case 1:
		goto o
	default:
		e = av
	}
f:
	d = l0 + 20
	switch F {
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
	case 6, 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	default:
		g = d
		h = e
	}
b:
	t = 1
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dq != t {
		k = t
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch dr {
	case 0, 1:
		goto y
	case 2, 3, 4, 5, 6, 8:
		goto z
	case 7:
		goto A
	case 9:
		goto B
	default:
		k = t
	}
c:
	m.StepsLeft = b
	return k
a:
	k = 0
	goto c
g:
	an = 0
	m.StepsLeft = b - 1
	dp = Fn3011(m, a8, 187, a7)
	a = m.M
	b = m.StepsLeft
	if dp == an {
		k = an
		goto c
	}
	g = d
	h = an
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8592982
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dn = m.G0
	C = dn - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(C))) = K
	m.StepsLeft = b - 1
	do = Fn10873(m, 8584077, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = do
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dl = m.G0
	B = dl - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(B))) = J
	m.StepsLeft = b - 1
	dm = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = dm
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a3 = A + 6
	if a3 < 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(c6-A) <= 5 {
		goto F
	}
	a5 = a3
G:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a5
	if F == 6 {
		goto H
	}
	ai = -61
I:
	aj = ai & 255 << 3
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[86]))))
	if c9&1 != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*uint8)(unsafe.Add(a, uint32(db+A))) = uint8(ai)
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[87]))))
	if a6 < 0 {
		goto h
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[88]))))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+184))
	ak = dc + (dd - a6)
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = ak
	de = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(ak) <= uint32(de) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = ak
h:
	df = *(*int32)(unsafe.Add(a, uint32(i)+16))
	al = df + A
	*(*uint16)(unsafe.Add(a, uint32(al)+3)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(al)+1)) = uint16(c5)
	dg = int32(uint32(a4) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(al+5))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if 2 < uint32((dh-3)&255) {
		g = d
		h = e
		goto b
	}
	am = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dk = Fn3020(m, di, dj, d, am)
	a = m.M
	b = m.StepsLeft
	if dk == am {
		k = am
		goto c
	}
	g = d
	h = e
	goto b
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aY = z + 4
	if aY < 0 {
		goto L
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(cQ-z) <= 3 {
		goto M
	}
	a0 = aY
N:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a0
	cT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cU = 191
	*(*uint8)(unsafe.Add(a, uint32(cT+z))) = uint8(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(o)+184))
	ag = cV + 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = ag
	cW = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(cW) < uint32(ag) {
		goto O
	}
P:
	cX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a1 = cX + z
	*(*uint16)(unsafe.Add(a, uint32(a1)+1)) = uint16(aZ)
	a2 = 3
	cY = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a1+a2))) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if 2 < uint32((cZ-a2)&255) {
		g = d
		h = e
		goto b
	}
	ah = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c2 = Fn3020(m, c0, c1, d, ah)
	a = m.M
	b = m.StepsLeft
	if c2 == ah {
		k = ah
		goto c
	}
	g = d
	h = e
	goto b
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aW = y + 3
	if aW < 0 {
		goto Q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(cG-y) <= 2 {
		goto R
	}
	aX = aW
S:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aX
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cK = 189
	*(*uint8)(unsafe.Add(a, uint32(cJ+y))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(n)+184))
	af = cL + 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = af
	cM = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(cM) < uint32(af) {
		goto T
	}
U:
	cN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*uint16)(unsafe.Add(a, uint32(cN+y)+1)) = uint16(cF)
	g = d
	h = e
	goto b
w:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cC = Fn3011(m, cA, 196, cB)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto a
	}
	g = d
	h = e
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aU = ad + 1
	if aU < 0 {
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ad == ct {
		goto W
	}
	aV = aU
X:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aV
	cw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cx = 199
	*(*uint8)(unsafe.Add(a, uint32(cw+ad))) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(q)+184))
	ae = cy + 1
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = ae
	cz = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(ae) <= uint32(cz) {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = ae
	g = d
	h = e
	goto b
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aR == 536871440 {
		goto Y
	}
	m.StepsLeft = b - 1
	cq = Fn3011(m, l, 198, aR)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto a
	}
	g = d
	h = e
	goto b
d:
	x = 0
	m.StepsLeft = b - 1
	b4 = Fn3011(m, X, 186, W)
	a = m.M
	b = m.StepsLeft
	if b4 == x {
		k = x
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aO = Z + 1
	if aO < 0 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if Z == b7 {
		goto aa
	}
	aP = aO
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aP
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = 228
	*(*uint8)(unsafe.Add(a, uint32(ca+Z))) = uint8(cb)
	aQ = 1
	cc = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aa = cc + aQ
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = aa
	cd = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(cd) < uint32(aa) {
		goto ac
	}
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cg = Fn3011(m, ce, 197, cf)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		k = x
		goto c
	}
	g = Y
	h = aQ
	goto b
e:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	e = int32(uint32(bu&32) >> 5)
	goto f
o:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	L = bt
	goto e
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+33)))
	if bm&16 != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+420))
	if aw == 0 {
		L = G
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+308))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+316))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+320))
	I = aw
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if uint32(ax) <= uint32(J) {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bn+J<<2)))
	if -1879048192 <= ay {
		goto af
	}
	aA = H + 396
ag:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bp == 9 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aB != 0 {
		I = aB
		goto ae
	}
	L = G
	goto e
i:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = bq
	X = br
	Y = l0 + 20
	goto d
af:
	K = ay & 268435455
	az = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if uint32(az) <= uint32(K) {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aA = bo + K*20 + 16
	goto ag
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if bw&32 == 0 {
		goto ah
	}
	if e == 0 {
		a7 = s
		a8 = c
		goto g
	}
	W = s
	X = c
	Y = d
	goto d
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		W = aC
		X = aD
		Y = d
		goto d
	}
	a7 = aC
	a8 = aD
	goto g
ah:
	if s != 536871126 {
		goto ai
	}
	au = math.Float64frombits(uint64(0x7ff0000000000000))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = T + 9
	if aL < 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bW-T) <= 8 {
		goto ak
	}
	aM = aL
al:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = bZ + T
	b0 = 10
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(b0)
	if base.F64_ne(au, au) != 0 {
		goto am
	}
	bk = au
an:
	*(*float64)(unsafe.Add(a, uint32(aN)+1)) = bk
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	U = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = U
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(b2) < uint32(U) {
		goto ao
	}
ap:
	V = 1
j:
	if V == 0 {
		goto a
	}
	g = d
	h = e
	goto b
aq:
	m.StepsLeft = b - 1
	b3 = Fn3011(m, c, 188, s)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto a
	}
	g = d
	h = e
	goto b
ai:
	if s != 536871217 {
		goto ar
	}
	at = math.Float64frombits(uint64(0x7ff8000000000000))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = Q + 9
	if aI < 0 {
		goto as
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bN-Q) <= 8 {
		goto at
	}
	aJ = aI
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = bQ + Q
	bR = 10
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bR)
	if base.F64_ne(at, at) != 0 {
		goto av
	}
	bj = at
aw:
	*(*float64)(unsafe.Add(a, uint32(aK)+1)) = bj
	bS = *(*int32)(unsafe.Add(a, uint32(c)+184))
	R = bS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = R
	bT = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bT) < uint32(R) {
		goto ax
	}
ay:
	S = 1
k:
	if S == 0 {
		goto a
	}
	g = d
	h = e
	goto b
ar:
	if s != 536871440 {
		goto aq
	}
	N = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = w + 1
	if aE < N {
		goto az
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w == bz {
		goto aA
	}
	aF = aE
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	bC = 25496960
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bD&1 != 0 {
		goto aC
	}
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bF+w))) = uint8(N)
	aG = int32(*(*int8)(unsafe.Add(a, _consts[87])))
	if 0 <= aG {
		aH = aG
		goto aE
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG+w)+1)))
	aH = bH + 2
aE:
	bI = int32(*(*int8)(unsafe.Add(a, _consts[88])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	O = bI + (bJ - aH)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = O
	bK = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bK) < uint32(O) {
		goto aF
	}
aG:
	P = 1
l:
	if P == 0 {
		k = N
		goto c
	}
	g = d
	h = e
	goto b
az:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+74)) = uint8(by)
	P = 0
	goto l
aA:
	m.StepsLeft = b - 1
	bA = Fn2959(m, c+12, 1)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
		aF = bB + 1
		goto aB
	}
	P = 0
	goto l
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = bE + 1
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = O
	goto aG
as:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+74)) = uint8(bM)
	S = 0
	goto k
at:
	m.StepsLeft = b - 1
	bO = Fn2959(m, c+12, 9)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
		aJ = bP + 9
		goto au
	}
	S = 0
	goto k
av:
	bj = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = R
	goto ay
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+74)) = uint8(bV)
	V = 0
	goto j
ak:
	m.StepsLeft = b - 1
	bX = Fn2959(m, c+12, 9)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
		aM = bY + 9
		goto al
	}
	V = 0
	goto j
am:
	bk = math.Float64frombits(uint64(0x7ff8000000000000))
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = U
	goto ap
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5)+74)) = uint8(b6)
	m.StepsLeft = b
	return 0
aa:
	m.StepsLeft = b - 1
	b8 = Fn11124(m, p+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		k = x
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aP = b9 + 1
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = aa
	goto ad
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aS = ab + 1
	if aS < 0 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ab == cj {
		goto aI
	}
	aT = aS
aJ:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aT
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(cm+ab))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(l)+184))
	ac = co + 1
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = ac
	cp = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(ac) <= uint32(cp) {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = ac
	g = d
	h = e
	goto b
aH:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+74)) = uint8(ci)
	goto a
aI:
	m.StepsLeft = b - 1
	ck = Fn11124(m, l+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aT = cl + 1
	goto aJ
V:
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+74)) = uint8(cs)
	goto a
W:
	m.StepsLeft = b - 1
	cu = Fn11124(m, q+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aV = cv + 1
	goto X
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(cD)+74)) = uint8(cE)
	goto a
R:
	m.StepsLeft = b - 1
	cH = Fn11124(m, n+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aX = cI + 3
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = af
	goto U
L:
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+74)) = uint8(cP)
	goto a
M:
	m.StepsLeft = b - 1
	cR = Fn11124(m, o+12, 4, 128)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a0 = cS + 4
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = ag
	goto P
E:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+74)) = uint8(c4)
	goto a
F:
	m.StepsLeft = b - 1
	c7 = Fn11124(m, i+12, 6, 128)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a5 = c8 + 6
	goto G
H:
	ai = -62
	goto I
J:
	da = *(*int32)(unsafe.Add(a, uint32(i)+300))
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = da + 1
	goto K
B:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8592982
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8611324
	base.Wasm_trap_unreachable()
	for {
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bh = ar + 1
	if bh < 0 {
		goto aK
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ar == d0 {
		goto aL
	}
	bi = bh
aM:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bi
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d3+ar))) = uint8(d4)
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+184))
	as = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = as
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if uint32(as) <= uint32(d6) {
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = as
	m.StepsLeft = b
	return 1
y:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = f + 12
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = v + 1
	if h != 0 {
		goto aN
	}
	if D < 0 {
		goto aO
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if v == dR {
		goto aP
	}
	bg = D
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bg
	dU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(dU+v))) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(f)+184))
	aq = dW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aq
	dX = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(aq) <= uint32(dX) {
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = aq
	m.StepsLeft = b
	return 1
aN:
	if D < 0 {
		goto aR
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if v == du {
		goto aS
	}
	ba = D
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ba
	dx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dy = 231
	*(*uint8)(unsafe.Add(a, uint32(dx+v))) = uint8(dy)
	bb = *(*int32)(unsafe.Add(a, uint32(f)+184))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(dz) < uint32(bb) {
		goto aU
	}
aV:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = 128
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bc = E + 1
	if bc < 0 {
		goto aW
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if E == dD {
		goto aX
	}
	bd = bc
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bd
	dG = 25497984
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if dH&1 != 0 {
		goto aZ
	}
a0:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*uint8)(unsafe.Add(a, uint32(dJ+E))) = uint8(dA)
	be = int32(*(*int8)(unsafe.Add(a, _consts[90])))
	if 0 <= be {
		bf = be
		goto a1
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(dK+E)+1)))
	bf = dL + 2
a1:
	dM = int32(*(*int8)(unsafe.Add(a, _consts[91])))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+184))
	ao = dM + (dN - bf)
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = ao
	dO = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(dO) < uint32(ao) {
		goto a2
	}
a3:
	ap = 1
m:
	if ap == 0 {
		goto a
	}
	k = t
	goto c
aR:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds)+74)) = uint8(dt)
	goto a
aS:
	m.StepsLeft = b - 1
	dv = Fn11124(m, a9, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = dw + 1
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = bb
	goto aV
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB)+74)) = uint8(dC)
	ap = 0
	goto m
aX:
	m.StepsLeft = b - 1
	dE = Fn2959(m, j+12, 1)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(j)+20))
		bd = dF + 1
		goto aY
	}
	ap = 0
	goto m
aZ:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = dI + 1
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = ao
	goto a3
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+74)) = uint8(dQ)
	goto a
aP:
	m.StepsLeft = b - 1
	dS = Fn11124(m, a9, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = dT + 1
	goto aQ
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(dY)+74)) = uint8(dZ)
	goto a
aL:
	m.StepsLeft = b - 1
	d1 = Fn11124(m, r+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d1 == 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bi = d2 + 1
	goto aM
}
func Fn3190(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, r, t, aU, d, v, Y, aV, aW, aX, aY, aZ, Z, a0, aa, a1 int32
	var ab, a2, a3, a4, w, a5, x, e, y, ac, a6, a7, a8, a9, ba, ad int32
	var bb, ae, bc, af, bd, be, z, bf, f, A, ag, bg, bh, bi, bj, bk int32
	var ah, bl, ai, bm, aj, bn, bo, bp, B, bq, g, br, C, ak, bs, bt int32
	var bu, bv, bw, al, bx, by, bz, D, bA, bB, bC, E, l, am, bD, an int32
	var u, ao, bE, bF, bG, ap, bH, bI, bJ, F, bK, bL, aq, ar, bM, bN int32
	var G, p, H, as, bO, bP, bQ, bR, bS, at, bT, bU, au, bV, bW, I int32
	var h, J, av, bX, bY, bZ, b0, b1, aw, b2, ax, b3, ay, b4, b5, b6 int32
	var K, b7, L, i, N, az, b8, b9, ca, cb, cc, aA, cd, aB, ce, aC int32
	var cf, cg, O, ch, j, P, aD, ci, cj, ck, cl, cm, aE, cn, aF, co int32
	var aG, cp, cq, cr, Q, cs, n, R, aH, ct, cu, cv, cw, cx, aI, cy int32
	var cz, cA, S, cB, cC, o, T, aJ, cD, cE, cF, cG, cH, aK, cI, cJ int32
	var cK, U, cL, k, V, aL, cM, cN, cO, cP, cQ, aM, cR, aN, cS, cT int32
	var cU, W, cV, cW, cX, s, cY, cZ, aO, c0, q, X, aP, c1, c2, c3 int32
	var c4, c5, aQ, c6, c7, aR, aS, c8, c int32
	var c9 int64
	aT = m.G0
	r = aT - 32
	m.G0 = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aU != 0 {
		goto j
	}
	if t == 1 {
		goto k
	}
	I = t
l:
	switch I - 3 {
	case 0, 2:
		goto m
	default:
	case 4, 6:
		L = 6
		goto e
	case 5:
		goto n
	case 7:
		goto o
	}
	if I&-3 != 4 {
		L = 5
		goto e
	}
m:
	L = 6
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+20))
	az = N + 3
	if az < 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(ca-N) <= 2 {
		goto q
	}
	aA = az
r:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aA
	cd = *(*int32)(unsafe.Add(a, uint32(i)+300))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = cd + aB
	ce = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aC = ce + N
	*(*uint8)(unsafe.Add(a, uint32(aC)+2)) = uint8(L)
	cf = 343
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(i)+184))
	O = cg + aB
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = O
	ch = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(O) <= uint32(ch) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = O
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aH = R + 1
	if aH < 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if R == cv {
		goto t
	}
	aI = aH
u:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aI
	cy = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cz = 226
	*(*uint8)(unsafe.Add(a, uint32(cy+R))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(n)+184))
	S = cA - 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = S
	cB = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(cB) < uint32(S) {
		goto v
	}
w:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cC != 9 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aJ = T + 1
	if aJ < 0 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if T == cF {
		goto y
	}
	aK = aJ
z:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aK
	cI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cJ = 229
	*(*uint8)(unsafe.Add(a, uint32(cI+T))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(o)+184))
	U = cK + 2
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = U
	cL = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(U) <= uint32(cL) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = U
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aL = V + 1
	if aL < 0 {
		goto A
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if V == cO {
		goto B
	}
	aM = aL
C:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aM
	cR = *(*int32)(unsafe.Add(a, uint32(k)+300))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = cR + aN
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = 77
	*(*uint8)(unsafe.Add(a, uint32(cS+V))) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(k)+184))
	W = cU - aN
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = W
	cV = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(W) <= uint32(cV) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = W
g:
	aO = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c0 != aO {
		c = aO
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aP = X + 1
	if aP < 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if X == c3 {
		goto E
	}
	aQ = aP
F:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c7 = 231
	*(*uint8)(unsafe.Add(a, uint32(c6+X))) = uint8(c7)
	aR = 1
	aS = *(*int32)(unsafe.Add(a, uint32(q)+184))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(aS) <= uint32(c8) {
		c = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = aS
	c = aR
a:
	m.G0 = r + 32
	m.StepsLeft = b
	return c
G:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cW == 0 {
		goto G
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cX
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cY
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = c9
	m.StepsLeft = b - 1
	cZ = Fn3141(m, r+4)
	a = m.M
	b = m.StepsLeft
	if cZ == s {
		c = s
		goto a
	}
	goto g
j:
	switch t - 3 {
	case 0, 2:
		goto H
	default:
	case 4, 6:
		x = 6
		goto h
	case 5:
		goto I
	case 7:
		goto J
	}
	if t&-3 != 4 {
		x = 5
		goto h
	}
H:
	x = 6
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = y + 3
	if ac < 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(a8-y) <= 2 {
		goto L
	}
	ad = ac
M:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(e)+300))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = bb + ae
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = bc + y
	*(*uint8)(unsafe.Add(a, uint32(af)+2)) = uint8(x)
	bd = 343
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(e)+184))
	z = be + ae
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = z
	bf = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(z) <= uint32(bf) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = z
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch br - 1 {
	case 0:
		goto N
	default:
	case 8:
		goto O
	}
	m.StepsLeft = b - 1
	bC = Fn2994(m, g, 3)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto d
	}
	c = 0
	goto a
J:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = A + 3
	if ag < 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bi-A) <= 2 {
		goto Q
	}
	ah = ag
R:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ah
	bl = *(*int32)(unsafe.Add(a, uint32(f)+300))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = bl + ai
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = bm + A
	bn = 3
	*(*uint8)(unsafe.Add(a, uint32(aj)+2)) = uint8(bn)
	bo = 599
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(f)+184))
	B = bp + ai
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(B) <= uint32(bq) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = B
	goto c
I:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = v + 3
	if Y < 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aX-v) <= 2 {
		goto T
	}
	Z = Y
U:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+300))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = a0 + aa
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = a1 + v
	a2 = 3
	*(*uint8)(unsafe.Add(a, uint32(ab)+2)) = uint8(a2)
	a3 = 87
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	w = a4 + aa
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = w
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(w) <= uint32(a5) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = w
	goto c
S:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+74)) = uint8(aW)
	c = 0
	goto a
T:
	m.StepsLeft = b - 1
	aY = Fn11124(m, d+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
		Z = aZ + 3
		goto U
	}
	c = 0
	goto a
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+74)) = uint8(a7)
	c = 0
	goto a
L:
	m.StepsLeft = b - 1
	a9 = Fn11124(m, e+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ad = ba + 3
		goto M
	}
	c = 0
	goto a
P:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+74)) = uint8(bh)
	c = 0
	goto a
Q:
	m.StepsLeft = b - 1
	bj = Fn11124(m, f+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
		ah = bk + 3
		goto R
	}
	c = 0
	goto a
N:
	m.StepsLeft = b - 1
	bB = Fn2994(m, g, 2)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto d
	}
	c = 0
	goto a
O:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = C + 1
	if ak < 0 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C == bu {
		goto W
	}
	al = ak
X:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al
	bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = 226
	*(*uint8)(unsafe.Add(a, uint32(bx+C))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(g)+184))
	D = bz - 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = D
	bA = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(D) <= uint32(bA) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = D
	goto d
V:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+74)) = uint8(bt)
	c = 0
	goto a
W:
	m.StepsLeft = b - 1
	bv = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(g)+20))
		al = bw + 1
		goto X
	}
	c = 0
	goto a
k:
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 1
	bD = 0
	an = am
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ao = u + 4
	if ao < 0 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bE-u) <= 3 {
		goto aa
	}
	ap = ao
ab:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ap
	bH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bI = 230
	*(*uint8)(unsafe.Add(a, uint32(bH+u))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+184))
	F = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = F
	bK = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(bK) < uint32(F) {
		goto ac
	}
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = bL + u
	*(*uint16)(unsafe.Add(a, uint32(aq)+1)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(aq+3))) = uint8(bD)
	ar = an - 1
	if ar != 0 {
		an = ar
		goto Y
	}
	G = 1
i:
	if G == 0 {
		c = E
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+20))
	as = H + 1
	if as < 0 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if H == bQ {
		goto af
	}
	at = as
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = at
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bU = 231
	*(*uint8)(unsafe.Add(a, uint32(bT+H))) = uint8(bU)
	au = *(*int32)(unsafe.Add(a, uint32(p)+184))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(bV) < uint32(au) {
		goto ah
	}
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = bW
	goto l
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+74)) = uint8(bN)
	G = 0
	goto i
aa:
	m.StepsLeft = b - 1
	bF = Fn2959(m, l+12, 4)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(l)+20))
		ap = bG + 4
		goto ab
	}
	G = 0
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = F
	goto ad
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+74)) = uint8(bP)
	c = E
	goto a
af:
	m.StepsLeft = b - 1
	bR = Fn11124(m, p+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		c = E
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = bS + 1
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = au
	goto ai
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aD = P + 3
	if aD < 0 {
		goto aj
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(ck-P) <= 2 {
		goto ak
	}
	aE = aD
al:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aE
	cn = *(*int32)(unsafe.Add(a, uint32(j)+300))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = cn + aF
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aG = co + P
	cp = 3
	*(*uint8)(unsafe.Add(a, uint32(aG)+2)) = uint8(cp)
	cq = 599
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(j)+184))
	Q = cr + aF
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = Q
	cs = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(Q) <= uint32(cs) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = Q
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	av = J + 3
	if av < 0 {
		goto am
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(bZ-J) <= 2 {
		goto an
	}
	aw = av
ao:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aw
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+300))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = b2 + ax
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = b3 + J
	b4 = 3
	*(*uint8)(unsafe.Add(a, uint32(ay)+2)) = uint8(b4)
	b5 = 87
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	K = b6 + ax
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = K
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(K) <= uint32(b7) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = K
	goto b
am:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+74)) = uint8(bY)
	c = 0
	goto a
an:
	m.StepsLeft = b - 1
	b0 = Fn11124(m, h+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
		aw = b1 + 3
		goto ao
	}
	c = 0
	goto a
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+74)) = uint8(b9)
	c = 0
	goto a
q:
	m.StepsLeft = b - 1
	cb = Fn11124(m, i+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
		aA = cc + 3
		goto r
	}
	c = 0
	goto a
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+74)) = uint8(cj)
	c = 0
	goto a
ak:
	m.StepsLeft = b - 1
	cl = Fn11124(m, j+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(j)+20))
		aE = cm + 3
		goto al
	}
	c = 0
	goto a
s:
	ct = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct)+74)) = uint8(cu)
	c = 0
	goto a
t:
	m.StepsLeft = b - 1
	cw = Fn11124(m, n+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		cx = *(*int32)(unsafe.Add(a, uint32(n)+20))
		aI = cx + 1
		goto u
	}
	c = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = S
	goto w
x:
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(cD)+74)) = uint8(cE)
	c = 0
	goto a
y:
	m.StepsLeft = b - 1
	cG = Fn11124(m, o+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(o)+20))
		aK = cH + 1
		goto z
	}
	c = 0
	goto a
A:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+74)) = uint8(cN)
	c = 0
	goto a
B:
	m.StepsLeft = b - 1
	cP = Fn11124(m, k+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
		aM = cQ + 1
		goto C
	}
	c = 0
	goto a
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+74)) = uint8(c2)
	c = 0
	goto a
E:
	m.StepsLeft = b - 1
	c4 = Fn11124(m, q+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		c5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
		aQ = c5 + 1
		goto F
	}
	c = 0
	goto a
}
func Fn3760(m *base.Module, l0 int32) {
	var z uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cD, h, o, U, aT, aU, E, F, aV, cE, cF, aW, aX, p, aY, q int32
	var G, V, cG, cH, cI, aZ, d, a0, cJ, cK, cL, cM, cN, a1, cO, a2 int32
	var a3, cP, cQ, W, a4, H, cR, a5, a6, X, a7, a8, a9, Y, e, ba int32
	var cS, cT, cU, cV, cW, bb, cX, bc, bd, cY, cZ, be, c0, bf, bg, bh int32
	var bi, c1, bj, c2, r, Z, bk, s, aa, bl, c3, bm, l, c4, ab, A int32
	var B, bn, bo, bp, c5, bq, t, ac, br, I, c6, ad, bs, c7, c8, bt int32
	var c9, ae, da, bu, bv, bw, db, bx, u, af, by, J, dc, ag, bz, dd int32
	var de, bA, df, ah, bB, bC, dg, f, bD, dh, bE, C, di, dj, ai, dk int32
	var aj, bF, bG, dl, ak, dm, dn, c, al, bH, K, do, bI, bJ, dp, v int32
	var dq, i, D, dr, bK, ds, dt, am, an, du, dv, dw, dx, bL, dy, dz int32
	var ao, ap, dA, dB, dC, dD, dE, w, dF, bM, dG, dH, aq, ar, dI, dJ int32
	var dK, dL, n, dM, bN, bO, dN, dO, dP, x, dQ, y, dR, bP, dS, dT int32
	var bQ, bR, dU, dV, dW, bS, dX, dY, bT, dZ, d0, d1, d2, L, d3, bU int32
	var d4, d5, bV, d6, d7, d8, bW, d9, ea, j, as, N, bX, eb, bY, bZ int32
	var O, ec, b0, b1, b2, b3, at, au, av, aw, ax, ed, ay, P, ee, az int32
	var aA, b4, b5, ef, aB, b6, Q, eg, g, b7, eh, ei, ej, ek, el, b8 int32
	var em, aC, en, b9, ca, eo, cb, ep, aD, eq, er, aE, cc, aF, es, cd int32
	var ce, et, eu, cf, ev, ew, cg, ex, ey, ez, eA, aG, eB, eC, ch, eD int32
	var k, aH, R, ci, eE, cj, ck, S, eF, cl, cm, cn, co, aI, aJ, aK int32
	var aL, aM, eG, aN, T, eH, aO, aP, eI, cp, aQ, cq, eJ, eK, eL, eM int32
	var cr, eN, cs, eO, ct, eP, eQ, cu, eR, eS, cv, eT, eU, eV, eW, aR int32
	var eX, eY, cw, eZ, cx, e0, cy, cz, e1, e2, cA, e3, e4, cB, e5, e6 int32
	var e7, e8, aS, e9, fa, cC, fb int32
	var fc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cK, cL, cM, cN, cO, cP, cT, cU, cV, cW, cX, cY, c6, dc, dw, dx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dC, dD, dK, dL, dP, dW, d1, d8, d9, ea, ee, eg, ei, ej, ek, el
	_, _, _, _, _, _, _, _, _, _ = em, en, eo, eB, eD, eH, eX, eZ, e9, fb
	cD = m.G0
	h = cD - 32
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+592))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+596))
	aU = aT << 4
	E = U + aU
	if aT == 0 {
		p = U
		goto m
	}
	F = U
	aV = aU
w:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F+8)))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE)))))
	if cF == 1 {
		p = F
		goto m
	}
	aW = 16
	aX = aV - aW
	if aX != 0 {
		F = F + aW
		aV = aX
		goto w
	}
	H = E
c:
	cR = *(*int32)(unsafe.Add(a, uint32(o)+592))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+596))
	a6 = 4
	X = cR + a5<<(uint(a6)%32)
	a7 = X - H
	a8 = 0
	a9 = a8 - a7
	if a9 < a8 {
		goto x
	}
	bf = a5
y:
	*(*int32)(unsafe.Add(a, uint32(o)+596)) = bf - a7>>(uint(a6)%32)
	bg = 25954296
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bg
	bh = h + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bh
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 4294967296
	m.StepsLeft = b - 1
	bi = Fn1044(m, bg)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto z
	}
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO+40))) = bi
A:
	ct = 8530256
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+40)))
	m.StepsLeft = b - 1
	cu = Fn927(m, eQ)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, _consts[75]))
	if eR < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	eS = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cv = eS
C:
	eT = *(*int32)(unsafe.Add(a, _consts[76]))
	eU = *(*int32)(unsafe.Add(a, _consts[77]))
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if eV == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	eW = Fn1018(m, ct)
	a = m.M
	b = m.StepsLeft
	aR = 25925896
	m.StepsLeft = b - 1
	eX = Fn985(m, ct, eW, 1, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aR)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	eY = Fn1018(m, cu)
	a = m.M
	b = m.StepsLeft
	cw = 25925896
	m.StepsLeft = b - 1
	eZ = Fn985(m, cu, eY, 1, cw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = eU
	*(*int32)(unsafe.Add(a, _consts[76])) = eT
	if base.B2i32(cv == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if p == E {
		H = p
		goto c
	}
	aY = p + 16
	if aY == E {
		H = p
		goto c
	}
	q = p
	G = aY
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = G + 8
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cG)))))
	if cH != 1 {
		goto H
	}
	W = q
I:
	a4 = G + 16
	if a4 != E {
		q = W
		G = a4
		goto G
	}
	H = W
	goto c
H:
	fc = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fc
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cI
	if d == aZ {
		goto d
	}
	a0 = 1
	cJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(a0)))
	if cJ != a0 {
		goto d
	}
	m.StepsLeft = b - 1
	cK = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cL = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cM = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cN = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if a1 != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	a2 = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto L
	}
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ+40))) = a2
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = q + 16
	goto I
M:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
J:
	if uint32(a1) <= 2 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto K
N:
	m.StepsLeft = b - 1
	cO = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto O
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(a3) {
		goto P
	}
	m.StepsLeft = b - 1
	cP = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
Q:
	goto M
P:
	if uint32(a3) < 11 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Y = a9 + X
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if e == 0 {
		goto e
	}
	ba = 1
	cS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(ba)))
	if cS != ba {
		goto e
	}
	m.StepsLeft = b - 1
	cT = Fn5928(m, e+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cU = Fn5928(m, e+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn5928(m, e+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cW = Fn5928(m, e+60)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bb != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	bc = Fn932(m, e+20)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto U
	}
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cZ+40))) = bc
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
V:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+596))
	bf = c0
	goto y
e:
	be = Y + 16
	if uint32(be) < uint32(X) {
		Y = be
		goto R
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
S:
	if uint32(bb) <= 2 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto T
X:
	m.StepsLeft = b - 1
	cX = Fn5928(m, e+48)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 8 <= uint32(bd) {
		goto Z
	}
	m.StepsLeft = b - 1
	cY = Fn5928(m, e+8)
	a = m.M
	b = m.StepsLeft
aa:
	goto W
Z:
	if uint32(bd) < 11 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e0 = m.G1
	cy = 40
	*(*int32)(unsafe.Add(a, uint32(e0+cy))) = cx
	cz = 8530192
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+cy)))
	m.StepsLeft = b - 1
	cA = Fn927(m, e2)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, _consts[75]))
	if e3 < 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	e4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cB = e4
ac:
	e5 = *(*int32)(unsafe.Add(a, _consts[76]))
	e6 = *(*int32)(unsafe.Add(a, _consts[77]))
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if e7 == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	e8 = Fn1018(m, cz)
	a = m.M
	b = m.StepsLeft
	aS = 25925896
	m.StepsLeft = b - 1
	e9 = Fn985(m, cz, e8, 1, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aS)
	a = m.M
	b = m.StepsLeft
ad:
	m.StepsLeft = b - 1
	fa = Fn1018(m, cA)
	a = m.M
	b = m.StepsLeft
	cC = 25925896
	m.StepsLeft = b - 1
	fb = Fn985(m, cA, fa, 1, cC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = e6
	*(*int32)(unsafe.Add(a, _consts[76])) = e5
	if base.B2i32(cB == 0) == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = 0
	c2 = m.G0
	r = c2 - 16
	m.G0 = r
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+292))
	if bk != 0 {
		goto ag
	}
ah:
	m.G0 = r + 16
	k = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aH = 0
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	ci = R & 128
	eE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = R & 15
	if cj == aH {
		aJ = aH
		aK = aH
		goto g
	}
	ck = m.G1
	S = ck + 52
	eF = *(*int32)(unsafe.Add(a, uint32(S)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eF != cl&1073741823 {
		aO = 63
		goto h
	}
	if R&3 != 1 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cm == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cm - 1
	aP = 0
ai:
	if aP != 0 {
		cx = aP
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if eI != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bh != cs {
		goto al
	}
am:
	m.G0 = h + 32
	m.StepsLeft = b
	return
an:
	es = m.G1
	cd = 40
	*(*int32)(unsafe.Add(a, uint32(es+cd))) = b9
	ce = 8529987
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et+cd)))
	m.StepsLeft = b - 1
	cf = Fn927(m, eu)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, _consts[75]))
	if ev < 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	ew = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cg = ew
ap:
	ex = *(*int32)(unsafe.Add(a, _consts[76]))
	ey = *(*int32)(unsafe.Add(a, _consts[77]))
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if ez == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	eA = Fn1018(m, ce)
	a = m.M
	b = m.StepsLeft
	aG = 25925896
	m.StepsLeft = b - 1
	eB = Fn985(m, ce, eA, 1, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aG)
	a = m.M
	b = m.StepsLeft
aq:
	m.StepsLeft = b - 1
	eC = Fn1018(m, cf)
	a = m.M
	b = m.StepsLeft
	ch = 25925896
	m.StepsLeft = b - 1
	eD = Fn985(m, cf, eC, 1, ch)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = ey
	*(*int32)(unsafe.Add(a, _consts[76])) = ex
	if base.B2i32(cg == 0) == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	s = Z + 288
	aa = bj
	bl = bk
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = c3 + aa<<2
	l = *(*int32)(unsafe.Add(a, uint32(bm)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c4 == c1 {
		goto au
	}
	aE = bl
	cc = aa
av:
	aF = cc + 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	if uint32(aF) < uint32(aE) {
		aa = aF
		bl = aE
		goto at
	}
	goto ah
au:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	ab = r + 12
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if A != B-1 {
		goto aw
	}
	bu = A
ax:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu - 1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bv == 0 {
		goto ay
	}
	bw = bv - 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bw
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = db + bw<<2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	if u != 0 {
		goto az
	}
aA:
	dg = m.G0
	f = dg - 16
	m.G0 = f
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bD != 0 {
		goto aB
	}
aC:
	m.G0 = f + 16
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b6 != 0 {
		goto aD
	}
	aD = aB
aE:
	if l+20 != aD {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+292))
	er = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = eq
	cc = er
	goto av
ay:
	bC = 0
	m.StepsLeft = b - 1
	Fn10874(m, bC, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn10874(m, A, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bB = 0
	m.StepsLeft = b - 1
	Fn10874(m, bB, bB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if B == 0 {
		goto aI
	}
	if uint32(B) <= uint32(A) {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = 2
	bp = bn + B<<(uint(bo)%32) - 4
	c5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = bn + A<<(uint(bo)%32)
	t = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5
	if t != 0 {
		goto aJ
	}
aK:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	bu = da
	goto ax
aJ:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if br != 0 {
		goto aL
	}
	ae = ac
aM:
	if t+20 != ae {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	I = ac
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c6 = Fn5928(m, I+4)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if ad == 0 {
		goto p
	}
	bs = 1
	c7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ad))), base.Ui32(bs)))
	if c7 != bs {
		goto p
	}
	m.StepsLeft = b - 1
	c8 = Fn1119(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
p:
	bt = I + 8
	if uint32(bt) < uint32(ac+br<<3) {
		I = bt
		goto aP
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ae = c9
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto aO
az:
	af = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if by != 0 {
		goto aQ
	}
	ah = af
aR:
	if u+20 != ah {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto aA
aQ:
	J = af
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dc = Fn5928(m, J+4)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag == 0 {
		goto q
	}
	bz = 1
	dd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ag))), base.Ui32(bz)))
	if dd != bz {
		goto q
	}
	m.StepsLeft = b - 1
	de = Fn1119(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
q:
	bA = J + 8
	if uint32(bA) < uint32(af+by<<3) {
		J = bA
		goto aU
	}
	df = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = df
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef+40))) = bG
	goto A
aB:
	dh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bE = bD << 3
	C = dh
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(di)))))
	if dj == 1 {
		goto a
	}
	ai = C + 4
	dk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dk == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aj
	bF = aj + 20
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bF
	m.StepsLeft = b - 1
	bG = Fn1044(m, bF)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto aV
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(base.B2i32(dl == ak))
	dm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
	dn = m.G0
	c = dn - 32
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = f + 4
	K = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if do == ak {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	n = K + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	switch dM {
	case 0, 2:
		goto b
	case 1:
		goto aY
	default:
	}
	x = c + 20
	dQ = m.G0
	y = dQ - 16
	m.G0 = y
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch dR - 3 {
	case 0:
		goto aZ
	case 1, 3:
		goto b
	case 2:
		goto a0
	default:
	}
	d2 = m.G0
	L = d2 - 16
	m.G0 = L
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch d3 - 7 {
	case 0:
		goto a1
	case 1, 2:
		goto r
	case 3:
		goto a2
	default:
		goto f
	}
a3:
	goto aC
a:
	b4 = 8
	b5 = bE - b4
	if b5 != 0 {
		bE = b5
		C = C + b4
		goto aW
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	ea = Fn5928(m, f)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto a
	}
	as = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = N & 128
	eb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bY = N & 15
	if bY == as {
		au = as
		av = as
		goto i
	}
	bZ = m.G1
	O = bZ + 52
	ec = *(*int32)(unsafe.Add(a, uint32(O)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ec != b0&1073741823 {
		az = 63
		goto j
	}
	if N&3 != 1 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if b1 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b1 - 1
	aA = 0
a5:
	if aA != 0 {
		cx = aA
		goto n
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8603102
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8608587
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	d9 = Fn5928(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto a4
aX:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + 12
	bJ = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bJ
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if dp == bI {
		goto b
	}
	v = c + 20
	dq = m.G0
	i = dq - 16
	m.G0 = i
	D = K + 8
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	switch dr - 1 {
	case 0:
		goto a6
	case 1, 3:
		goto b
	case 2:
		goto a7
	default:
	}
	dE = m.G0
	w = dE - 16
	m.G0 = w
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	switch dF - 5 {
	case 0, 2:
		goto a8
	case 1:
		goto a9
	case 3, 4:
		goto r
	case 5:
		goto ba
	default:
		goto f
	}
k:
	m.G0 = i + 16
	bW = bJ
	goto t
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bL)))
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(dz)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap
	dA = *(*int32)(unsafe.Add(a, uint32(D)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = dy
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = dB
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	m.StepsLeft = b - 1
	dC = Fn5928(m, i+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dD = Fn5928(m, i+8)
	a = m.M
	b = m.StepsLeft
	goto k
a6:
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	am = *(*int32)(unsafe.Add(a, uint32(dt)))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = an
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = ds
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = dv
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	m.StepsLeft = b - 1
	dw = Fn5928(m, i+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn5928(m, i+8)
	a = m.M
	b = m.StepsLeft
	goto k
a8:
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bM)))
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(dH)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = ar
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = dG
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = int32(uint32(dJ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	m.StepsLeft = b - 1
	dK = Fn5928(m, w+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn5928(m, w+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + 16
	goto k
ba:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8608439
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8608587
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bW = c + 12
	goto t
aY:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	bO = c + 28
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	m.StepsLeft = b - 1
	Fn10921(m, n, bO, dO, 2, bN, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dP = Fn5928(m, bO)
	a = m.M
	b = m.StepsLeft
	goto u
l:
	m.G0 = y + 16
	goto u
a0:
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = y + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	m.StepsLeft = b - 1
	Fn10921(m, dY, bT, int32(uint32(d0)>>1), 6, 4, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn5928(m, bT)
	a = m.M
	b = m.StepsLeft
	goto l
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	bR = y + 8
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	m.StepsLeft = b - 1
	Fn10921(m, dT, bR, dV, 2, bQ, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dW = Fn5928(m, bR)
	a = m.M
	b = m.StepsLeft
	goto l
a2:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8608439
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = L + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(n)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	m.StepsLeft = b - 1
	Fn10921(m, d5, bV, int32(uint32(d7)>>1), 6, 4, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d8 = Fn5928(m, bV)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + 16
	goto l
j:
	aA = az
	goto a5
i:
	aw = j + 4
bb:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ed = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aw))), base.Ui32(ax), base.Ui32(au)))
	if ax != ed {
		goto bb
	}
	ay = 0
	if base.B2i32(bY == ay)|base.B2i32(bX == ay) == ay {
		goto bc
	}
bd:
	P = 0
	if base.B2i32(eb == P)&base.B2i32(P <= ax) != 0 {
		az = P
		goto j
	}
	ee = base.AtomicNotify(m, aw, int32(0), int32(1))
	az = P
	goto j
s:
	if bX != 0 {
		goto be
	}
bf:
	b2 = b0 << 1 & (N << 29) >> 31 & 2147483647
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b3))) = at
	if at == bZ+124 {
		au = b2
		av = O
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(at-4))) = b3
	au = b2
	av = O
	goto i
be:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = j + 16
	goto bf
bc:
	*(*int32)(unsafe.Add(a, uint32(av)+80)) = 0
	goto bd
aD:
	Q = aB
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eg = Fn5928(m, Q+4)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g == 0 {
		goto v
	}
	b7 = 1
	eh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(b7)))
	if eh != b7 {
		goto v
	}
	m.StepsLeft = b - 1
	ei = Fn5928(m, g+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ej = Fn5928(m, g+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ek = Fn5928(m, g+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	el = Fn5928(m, g+60)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if b8 != 0 {
		goto bh
	}
bi:
	aC = *(*int32)(unsafe.Add(a, uint32(g+20)))
	en = base.B2i32(128 < aC)
	if 128 < aC {
		goto bj
	}
	b9 = 0
bk:
	if 128 < aC {
		goto an
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if 8 <= uint32(ca) {
		goto bl
	}
	m.StepsLeft = b - 1
	eo = Fn5928(m, g+8)
	a = m.M
	b = m.StepsLeft
bm:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
v:
	cb = Q + 8
	if uint32(cb) < uint32(aB+b6<<3) {
		Q = cb
		goto bg
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aD = ep
	goto aE
bh:
	if uint32(b8) <= 2 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 0
	goto bi
bn:
	m.StepsLeft = b - 1
	em = Fn5928(m, g+48)
	a = m.M
	b = m.StepsLeft
	goto bo
bj:
	b9 = 28
	goto bk
bl:
	if uint32(ca) < 11 {
		goto bm
	}
	goto f
aF:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aG
ao:
	cg = 0
	goto ap
ar:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto as
h:
	aP = aO
	goto ai
g:
	aL = k + 4
bp:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	eG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aL))), base.Ui32(aM), base.Ui32(aJ)))
	if aM != eG {
		goto bp
	}
	aN = 0
	if base.B2i32(cj == aN)|base.B2i32(ci == aN) == aN {
		goto bq
	}
br:
	T = 0
	if base.B2i32(eE == T)&base.B2i32(T <= aM) != 0 {
		aO = T
		goto h
	}
	eH = base.AtomicNotify(m, aL, int32(0), int32(1))
	aO = T
	goto h
o:
	if ci != 0 {
		goto bs
	}
bt:
	cn = cl << 1 & (R << 29) >> 31 & 2147483647
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(co))) = aI
	if aI == ck+124 {
		aJ = cn
		aK = S
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aI-4))) = co
	aJ = cn
	aK = S
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = k + 16
	goto bt
bq:
	*(*int32)(unsafe.Add(a, uint32(aK)+80)) = 0
	goto br
aj:
	cp = 0
	aQ = cp
	cq = cp
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+aQ)))
	eL = *(*int32)(unsafe.Add(a, _consts[82]))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+324))
	m.StepsLeft = b - 1
	m.T0[eM].(func(*base.Module, int32))(m, eK)
	a = m.M
	b = m.StepsLeft
	cr = cq + 1
	eN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(cr) < uint32(eN) {
		aQ = aQ + 4
		cq = cr
		goto bu
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto am
B:
	cv = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
ab:
	cB = 0
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto af
}
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cx, c, cy, cz, x, cA, cB, cC, cD, aO, cE, cF, aP, cG, ab, aQ int32
	var cH, cI, aR, aS, aT, cJ, d, aU, aV, cK, cL, cM, aW, N, l, cN int32
	var aX, e, cO, cP, cQ, cR, cS, cT, aY, aZ, ac, a0, cU, f, cV, a1 int32
	var cW, cX, a2, a3, a4, a5, a6, a7, ad, cY, cZ, c0, c1, a8, y, a9 int32
	var c2, c3, z, A, ba, bb, c4, bc, O, bd, c5, ae, be, c6, bf, bg int32
	var bh, c7, af, bi, c8, bj, bk, c9, da, db, dc, dd, ag, de, df, bl int32
	var dg, dh, P, i, di, ah, ai, k, Q, bm, q, B, dj, bn, bo, dk int32
	var bp, bq, dl, br, bs, R, r, S, dm, dn, C, bt, bu, bv, G, aj int32
	var bw, bx, by, bz, bA, bB, do, ak, bC, dp, dq, T, dr, bD, ds, bE int32
	var dt, du, dv, al, dw, s, bF, dx, bG, am, bH, dy, bI, an, bJ, U int32
	var h, H, g, bK, D, bL, dz, dA, bM, ao, ap, aq, bN, dB, dC, dD int32
	var dE, dF, dG, bO, bP, v, bQ, V, bR, dH, bS, dI, bT, dJ, dK, bU int32
	var ar, W, bV, bW, dL, j, bX, dM, bY, X, bZ, dN, as, b0, dO, b1 int32
	var b2, b3, dP, at, b4, dQ, b5, b6, dR, dS, dT, dU, dV, b7, b8, b9 int32
	var ca, au, av, dW, cb, cc, dX, aw, ax, cd, ce, ay, n, cf, cg, ch int32
	var az, aA, ci, cj, aB, o, ck, cl, cm, dY, dZ, d0, d1, aC, d2, d3 int32
	var cn, aD, co, d4, p, d5, cp, cq, I, d6, aE, w, aF, d7, d8, cr int32
	var cs, d9, ea, eb, ec, ed, ee, aG, ef, eg, Y, eh, ei, ej, aH, ek int32
	var ct, cu, el, J, em, E, K, Z, en, aI, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, aJ, ey, L, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var aa, eI int32
	var cv, cw, aK, eJ, eK, aL, eL, eM, eN, eO, aM, eP, t, u, F, aN int64
	_, _, _, _, _ = dp, dq, dt, du, dv
	cx = m.G0
	c = cx - 96
	m.G0 = c
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(cy) < uint32(cz) {
		goto w
	}
l:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cK = *(*int32)(unsafe.Add(a, uint32(aV)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 84
	if cM == 25511584 {
		goto x
	}
	aW = 0
y:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aW
	N = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3
	l = c - -64
	cN = m.G0
	aX = 32
	e = cN - aX
	m.G0 = e
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+56)))
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+aX)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	aY = cT & 134217728
	if int32(uint32(aY)>>27) != 0 {
		goto z
	}
	aZ = 1012
A:
	ac = cQ + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a0 != 0 {
		ag = a0
		goto n
	}
	cU = m.G0
	f = cU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1 + 12
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cV
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+56)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 20
	if aY != 0 {
		goto B
	}
	a3 = 25454104
C:
	a4 = 4
	m.StepsLeft = b - 1
	a5 = Fn5881(m, l1, a3, a1, a2, a4, a4)
	a = m.M
	b = m.StepsLeft
	a6 = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	if a5 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	m.StepsLeft = b - 1
	ad = Fn1633(m, l1, 9, 1, f+16, 0)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto E
	}
F:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+796))
	if cZ != 0 {
		goto G
	}
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = c1
	y = ad
	a9 = c0
I:
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	m.G0 = f + 32
	if y == 0 {
		Y = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	z = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if z == 0 {
		ag = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	A = z + 128
	ba = 20
	bb = e + ba
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if c4 != 1 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	O = *(*int32)(unsafe.Add(a, uint32(z)+256))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bd != 0 {
		goto K
	}
L:
	bh = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if bh != 0 {
		goto M
	}
N:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if c9 != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if uint32(dc) < uint32(dd) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, z, ba)
	a = m.M
	b = m.StepsLeft
f:
	ag = y
n:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	bl = 20
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + bl
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1 + bl
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = df
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = de
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	P = 0
	m.StepsLeft = b - 1
	i = Fn1633(m, l1, 9, P, e+28, P)
	a = m.M
	b = m.StepsLeft
	if i == P {
		aC = P
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ah = i & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	k = int32(uint32(dh) >> 16)
	if uint32(k) < uint32(d) {
		goto Q
	}
	Q = k
R:
	if uint32(Q) <= 1 {
		goto S
	}
	bm = Q
T:
	q = (bm<<3 + 23) & -8
	if base.B2i32(ai == 0)|base.B2i32(1024 < uint32(q)) != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	bo = bn + q
	if uint32(dj) < uint32(bo) {
		goto U
	}
	br = bo
	bs = bn
V:
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	h = bs
W:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+24))) = base.I64_extend_i32_u(h)
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eK | -498216206336
	H = 3
	aL = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(i+40))) = aL
	if uint64(aL) < 18446743571198377984 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL)&-1048576)))
	if g == 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bK != i {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(H) < uint32(D) {
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bM = dA + D
	if uint32(bM) < uint32(H) {
		goto h
	}
	ao = 4
	ap = bM
Y:
	if uint32(H) < uint32(D) {
		goto Z
	}
	aq = D
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aq
	if uint32(ao) < uint32(ap) {
		goto ab
	}
	bN = ao
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bN - aq
ad:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(d<<5) | -541165879296
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dG != 0 {
		goto ae
	}
	if d == 0 {
		goto p
	}
	W = 0
	bV = d
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = W + (h + 16)
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(dL+W)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = aM
	if uint64(aM) < 18446743571198377984 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aM)&-1048576)))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bW
	bX = e + 8
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if dM != 1 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+256))
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bZ != 0 {
		goto ag
	}
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if b3 != 0 {
		goto ai
	}
aj:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dR != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(dU) < uint32(dV) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 19)
	a = m.M
	b = m.StepsLeft
b:
	b7 = bV - 1
	if b7 != 0 {
		W = W + 8
		bV = b7
		goto af
	}
q:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dX == 0 {
		goto p
	}
am:
	if uint32(k) <= uint32(d) {
		goto d
	}
	aw = (k - d) & 7
	if aw != 0 {
		goto an
	}
	ay = d
ao:
	if 4294967288 < uint32(d-k) {
		goto d
	}
	n = h + ay<<3
	cf = k - ay
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = -523986010112
	*(*int64)(unsafe.Add(a, uint32(n+72))) = t
	cg = n - -64
	*(*int64)(unsafe.Add(a, uint32(cg))) = t
	*(*int64)(unsafe.Add(a, uint32(n+56))) = t
	*(*int64)(unsafe.Add(a, uint32(n+48))) = t
	*(*int64)(unsafe.Add(a, uint32(n+40))) = t
	*(*int64)(unsafe.Add(a, uint32(n+32))) = t
	*(*int64)(unsafe.Add(a, uint32(n+24))) = t
	*(*int64)(unsafe.Add(a, uint32(n+16))) = t
	ch = cf - 8
	if ch != 0 {
		n = cg
		cf = ch
		goto ap
	}
d:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.StepsLeft = b - 1
	Fn5253(m, dZ, d1, i, h)
	a = m.M
	b = m.StepsLeft
	aC = i
o:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+796))
	if d3 != 0 {
		goto aq
	}
ar:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	Y = aC
J:
	m.G0 = e + 32
	eh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	if Y != 0 {
		goto as
	}
at:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	m.G0 = c + 96
	m.StepsLeft = b
	return base.B2i32(Y != 0)
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	d = aT
	aU = cJ
	goto m
av:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8589580
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if cv&-4294967296 != -498216206336 {
		goto ax
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(cv)
	x = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(cC) <= uint32(cB) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cw = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if cw&-4294967296 != -498216206336 {
		goto aw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = c + 40
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(cw)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 4 <= uint32(cE) {
		goto av
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c | 4
	aK = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(c))) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	aP = c + 16
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cG == 0 {
		d = 0
		aU = aO
		goto m
	}
	ab = aP
	aQ = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(cI) <= uint32(cH) {
		goto l
	}
	aR = c - -64
	m.StepsLeft = b - 1
	Fn4698(m, aR, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eJ = Fn4943(m, l2, aR, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(ab))) = eJ
	aS = aQ + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(aT) {
		ab = ab + 8
		aQ = aS
		goto ay
	}
	goto au
x:
	aW = aV
	goto y
z:
	aZ = 1008
	goto A
B:
	a3 = 25454128
	goto C
D:
	a8 = a7
	y = 0
	a9 = a6
	goto I
E:
	*(*int64)(unsafe.Add(a, uint32(ad+24))) = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn5496(m, f+4)
	a = m.M
	b = m.StepsLeft
	goto H
az:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ae = c5
	be = bd << 2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(bc-c6) <= 1048575 {
		goto f
	}
	bf = 4
	bg = be - bf
	if bg != 0 {
		ae = ae + bf
		be = bg
		goto aA
	}
	goto L
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+80))
	af = c7
	bi = bh << 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(bc-c8) <= 1048575 {
		goto f
	}
	bj = 4
	bk = bi - bj
	if bk != 0 {
		af = af + bj
		bi = bk
		goto aB
	}
	goto N
O:
	m.StepsLeft = b - 1
	da = Fn1535(m, A, z+156)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto az
	}
	goto P
g:
	R = 0
	r = di + 996
	S = base.B2i32(ai != R)
	if 1044481 <= uint32(q) {
		goto aC
	}
	if uint32(q) <= 4080 {
		goto aD
	}
	C = (q + 4095) & 2093056
	bt = 28 - base.I32_clz(C-1)
	m.StepsLeft = b - 1
	bu = Fn3409(m, r, C, bt, 16, S)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto aE
	}
	G = bu
aF:
	aj = G & -1048576
	bw = int32(uint32(G)>>15) & 28
	bx = aj | bw
	by = 1
	bz = 12
	bA = int32(uint32(G) >> (uint(bz) % 32))
	bB = by << (uint(bA) % 32)
	do = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	*(*int32)(unsafe.Add(a, uint32(bx)+52)) = int32(int64(bB) | int64(do))
	ak = bA&255 + int32(uint32(C)>>(uint(bz)%32)) - by
	bC = int32(uint32(ak) >> 5)
	if uint32(ak) < 256 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn10874(m, bC, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Q = d
	goto R
S:
	bm = 1
	goto T
U:
	m.StepsLeft = b - 1
	dk = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if dk != 99 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = bp + q
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(dl) < uint32(bq) {
		goto g
	}
	br = bq
	bs = bp
	goto V
i:
	if U != 0 {
		h = U
		goto W
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i+24))) = 0
	aC = R
	goto o
aC:
	m.StepsLeft = b - 1
	dm = Fn3407(m, r, q, S, 0)
	a = m.M
	b = m.StepsLeft
	U = dm
	goto i
aD:
	m.StepsLeft = b - 1
	dn = Fn3408(m, r, q, S, 0)
	a = m.M
	b = m.StepsLeft
	U = dn
	goto i
r:
	U = bJ
	goto i
aE:
	m.StepsLeft = b - 1
	bv = Fn3410(m, r, C, bt, S)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		bJ = R
		goto r
	}
	G = bv
	goto aF
j:
	bJ = G
	goto r
aG:
	dp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aj+bC<<2)+84)), base.Ui32(int32(1)<<(uint(ak)%32))))
	if ai != R {
		goto aH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dt = 48
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)+48))))
	dv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bE)+48)), base.Ui32(C)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+136))
	if dw != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+60))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bG == -1 {
		goto aI
	}
	am = bG
aJ:
	if uint32(am) <= uint32(bF) {
		goto aK
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+72))))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+84))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+92))
	if bI == -1 {
		goto aL
	}
	an = bI
aM:
	if uint32(bH) < uint32(an) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3485(m, al, s, 29, bH, an)
	a = m.M
	b = m.StepsLeft
k:
	goto j
aH:
	dq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aj+bw)+116)), base.Ui32(bB)))
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	bD = dr + C
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93]))) = bD
	ds = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	if uint32(bD) <= uint32(ds<<3) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3683(m, T+4992)
	a = m.M
	b = m.StepsLeft
	goto j
aI:
	am = dx
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3485(m, al, s, 5, bF, am)
	a = m.M
	b = m.StepsLeft
	goto j
aL:
	an = dy
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto ad
h:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dB != 1 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dC != 0 {
		goto a
	}
	if bK != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = i
	dE = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dE) < uint32(dF) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	bL = 4
	if uint32(bL) < uint32(D) {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ao = bL
	ap = dz + D
	goto Y
Z:
	aq = H
	goto aa
ab:
	bN = ap
	goto ac
aO:
	m.StepsLeft = b - 1
	dD = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto aN
	}
	goto aP
p:
	if uint32(k) <= uint32(d) {
		goto d
	}
	az = (k - d) & 7
	if az != 0 {
		goto aQ
	}
	aB = d
aR:
	if 4294967288 < uint32(d-k) {
		goto d
	}
	o = h + aB<<3
	ck = k - aB
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(o+72))) = u
	cl = o - -64
	*(*int64)(unsafe.Add(a, uint32(cl))) = u
	*(*int64)(unsafe.Add(a, uint32(o+56))) = u
	*(*int64)(unsafe.Add(a, uint32(o+48))) = u
	*(*int64)(unsafe.Add(a, uint32(o+40))) = u
	*(*int64)(unsafe.Add(a, uint32(o+32))) = u
	*(*int64)(unsafe.Add(a, uint32(o+24))) = u
	*(*int64)(unsafe.Add(a, uint32(o+16))) = u
	cm = ck - 8
	if cm != 0 {
		o = cl
		ck = cm
		goto aS
	}
	goto d
s:
	ca = bO
	au = b8 + 8
	av = b9 << 3
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = *(*int64)(unsafe.Add(a, uint32(dW+av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = eP
	cb = 8
	cc = ca - 1
	if cc != 0 {
		ca = cc
		au = au + cb
		av = av + cb
		goto aT
	}
	goto q
ae:
	if d == 0 {
		goto am
	}
	bO = d & 3
	if uint32(d) < 4 {
		goto aU
	}
	bP = 0
	v = bP
	bQ = bP
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = v + h
	bR = 16
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eL = *(*int64)(unsafe.Add(a, uint32(dH+v)))
	*(*int64)(unsafe.Add(a, uint32(V+bR))) = eL
	bS = 24
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = *(*int64)(unsafe.Add(a, uint32(dI+v+8)))
	*(*int64)(unsafe.Add(a, uint32(V+bS))) = eM
	bT = 32
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eN = *(*int64)(unsafe.Add(a, uint32(dJ+v+bR)))
	*(*int64)(unsafe.Add(a, uint32(V+bT))) = eN
	dK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eO = *(*int64)(unsafe.Add(a, uint32(dK+v+bS)))
	*(*int64)(unsafe.Add(a, uint32(V+40))) = eO
	bU = v + bT
	ar = bQ + 4
	if d&-4 != ar {
		v = bU
		bQ = ar
		goto aV
	}
	if bO == 0 {
		goto q
	}
	b8 = bU + h + 8
	b9 = ar
	goto s
aU:
	b8 = h + 8
	b9 = 0
	goto s
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(X)+8))
	as = dN
	b0 = bZ << 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bY-dO) <= 1048575 {
		goto b
	}
	b1 = 4
	b2 = b0 - b1
	if b2 != 0 {
		as = as + b1
		b0 = b2
		goto aX
	}
	goto ah
ai:
	dP = *(*int32)(unsafe.Add(a, uint32(X)+80))
	at = dP
	b4 = b3 << 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(bY-dQ) <= 1048575 {
		goto b
	}
	b5 = 4
	b6 = b4 - b5
	if b6 != 0 {
		at = at + b5
		b4 = b6
		goto aY
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	dS = Fn1535(m, j, j+28)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto aW
	}
	goto al
an:
	ax = d<<3 + h + 16
	cd = aw
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ax))) = -523986010112
	ce = cd - 1
	if ce != 0 {
		ax = ax + 8
		cd = ce
		goto aZ
	}
	ay = d + aw
	goto ao
aQ:
	aA = d<<3 + h + 16
	ci = az
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aA))) = -523986010112
	cj = ci - 1
	if cj != 0 {
		aA = aA + 8
		ci = cj
		goto a0
	}
	aB = d + az
	goto aR
aq:
	cn = 16
	aD = e + cn
	co = 0
	d4 = m.G0
	p = d4 - cn
	m.G0 = p
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	cp = *(*int32)(unsafe.Add(a, uint32(d5)+88))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+248))
	*(*int32)(unsafe.Add(a, uint32(cp)+248)) = co
	if cq == co {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(aD)))
	d6 = *(*int32)(unsafe.Add(a, uint32(I)+1100))
	if 1 < d6 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)+160))
	*(*int32)(unsafe.Add(a, uint32(I)+160)) = aE + 1
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+84))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1304)))
	if d7 != 0 {
		aG = aE
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+1100))
	if d8 == 4 {
		aG = aE
		goto u
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+1304)) = uint8(cr)
	cs = 12
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w + cs
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cq
	d9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	Fn5501(m, ea, w, p+cs)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+1304)) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(I)+160))
	aG = ee - cr
u:
	*(*int32)(unsafe.Add(a, uint32(I)+160)) = aG
t:
	m.G0 = p + 16
	goto ar
a1:
	eH = m.G0
	aa = eH - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH
	m.StepsLeft = b - 1
	eI = Fn10873(m, 8584077, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = eI
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(Y) | -498216206336
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	aH = ej - 1
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(ek)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if uint32(cu) <= uint32(aH) {
		goto a1
	}
	el = *(*int32)(unsafe.Add(a, uint32(ct)))
	J = el + aH<<3
	em = m.G0
	E = em - 16
	m.G0 = E
	F = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(F) < 18446743571198377984 {
		goto e
	}
	K = base.I32_wrap_i64(F)
	Z = K & -1048576
	en = *(*int32)(unsafe.Add(a, uint32(Z)))
	if en != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)+8))))
	if eo == 0 {
		goto e
	}
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(ep)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto e
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if eq == 1 {
		goto a2
	}
a3:
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, ev, K, ex)
	a = m.M
	b = m.StepsLeft
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aN
	if uint64(aN) < 18446743571198377984 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aN)&-1048576)))
	if aJ == 0 {
		goto v
	}
	if 18446743571198377984 <= uint64(F) {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = J
	m.StepsLeft = b - 1
	Fn1422(m, aJ, aJ, E+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = E + 16
	goto at
a2:
	er = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+68))
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et+172)))
	if es != eu {
		goto e
	}
	goto a3
v:
	if uint64(F) < 18446743571198377984 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = J
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(L)+273)))
	if ez != 1 {
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if J == eA {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1413(m, L, E+12)
	a = m.M
	b = m.StepsLeft
	goto c
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F)&-1048576)))
	if ey != 0 {
		goto c
	}
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = 0
	goto c
}
func Fn5371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, eR, c, ay, i, Y, az, bG, eS, eT, aA, bH, eU, aB, bI, aC int32
	var aD, bJ, bK, bL, bM, bN, B, eV, d, C, eW, aE, bO, bP, eX, bQ int32
	var bR, eY, aF, eZ, D, bS, aG, bT, bU, e0, e1, bV, e2, e3, e4, e5 int32
	var j, e6, aH, bW, bX, e7, bY, e8, aI, bZ, b0, e9, fa, b1, b2, fb int32
	var Z, aJ, b3, fc, aK, fd, k, b4, fe, aL, aM, ff, b5, b6, E, fg int32
	var b7, l, b8, fh, b9, ca, cb, F, fi, aN, G, fj, aO, cc, cd, fk int32
	var ce, cf, fl, fm, fn, n, cg, fo, ch, H, ci, aP, aa, cj, fp, aQ int32
	var ck, fq, aR, cl, r, fr, fs, ft, e, cm, cn, co, cp, fu, fv, fw int32
	var cq, cr, I, cs, aS, aT, fx, fy, fz, ct, cu, aU, ab, aV, fA, fB int32
	var fC, cv, cw, aW, ac, aX, fD, fE, fF, cx, cy, cz, aY, o, aZ, fG int32
	var s, a0, t, ad, fH, a1, u, fI, f, fJ, ae, v, cA, a2, a3, cB int32
	var fK, cC, fL, a4, cD, cE, J, af, cF, a5, fM, cG, fN, fO, fP, cH int32
	var fQ, fR, cI, ag, K, fS, a6, cJ, fT, cK, fU, a7, cL, cM, L, ah int32
	var cN, a8, fV, cO, fW, fX, fY, cP, fZ, cQ, f0, cR, cS, cT, cU, cV int32
	var cW, f1, a9, cX, f2, f3, cY, cZ, f4, c0, c1, f5, f6, c2, c3, c4 int32
	var c5, c6, ba, c7, g, N, ai, c8, c9, da, db, dc, h, O, dd, de int32
	var bb, bc, df, x, dg, dh, di, dj, dk, dl, dm, P, bd, dn, do, be int32
	var dp, dq, Q, bf, dr, ds, dt, du, aj, bg, dv, ak, f7, dw, y, bh int32
	var dx, z, dy, dz, dA, A, dB, bi, p, bj, dC, bk, al, dD, dE, am int32
	var f8, bl, dF, bm, dG, dH, f9, an, ao, dI, dJ, bn, R, dK, ap, aq int32
	var dL, dM, dN, bo, dO, dP, dQ, dR, S, ar, dS, dT, dU, dV, bp, dW int32
	var dX, dY, dZ, T, as, d0, d1, d2, d3, bq, d4, d5, d6, d7, ga, d8 int32
	var d9, ea, eb, br, bs, bt, at, bu, gb, bv, U, gc, gd, bw, ec, V int32
	var ge, bx, W, gf, by, ed, ee, gg, ef, eg, gh, gi, gj, q, eh, ei int32
	var au, gk, av, gl, gm, aw, gn, bz, ej, ek, el, em, gp, gq, w, gr int32
	var gs, X int32
	var ax, gt, gu, gv, gw, gx, bA, en, eo, ep, eq, bB, er, es, gy, et int64
	var gz, eu, ev, bC, ew, gA, ex, ey, ez, eA, gB, gC, eB, eC, gD, gE int64
	var eD, eE, bD, eF, eG, gF, gG, eH, eI, eJ, eK, gH, gI, eL, gJ, gK int64
	var eM, eN, bE, eO, gL, gM, eP, eQ int64
	_, _ = eT, f8
	bF = 0
	eR = m.G0
	c = eR - 384
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if i == bF {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if az == 0 {
		X = Y
		goto b
	}
	if az != i {
		goto v
	}
	bG = i<<2 - 4
	eS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eT = base.B2i32(uint32(i) < 3)
	if uint32(i) < 3 {
		goto w
	}
	aA = eS
x:
	if aA != 0 {
		goto y
	}
	bH = 4
z:
	eU = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(i) < 3 {
		goto A
	}
	aB = eU
B:
	if aB != 0 {
		goto C
	}
	bI = 4
D:
	aC = bG + bH
	aD = bI + bG
	bJ = i + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = bJ - 1
	if bK == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	bN = 4
	if bL == bM {
		aC = aC - bN
		aD = aD - bN
		bJ = bK
		goto E
	}
	if uint32(bL) < uint32(bM) {
		goto g
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1313)))
	if eV != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	fd = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	k = fd
h:
	if k == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	b4 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(b4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b4
	X = k
b:
	m.G0 = c + 384
	m.StepsLeft = b
	return X
i:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 696, 0, 1)
	a = m.M
	b = m.StepsLeft
	X = bF
	goto b
g:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 36
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fe
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	b5 = 8
	b6 = ff & b5
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	b7 = int32(uint32(b6^fg&b5) >> 3)
	l = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if l == 1 {
		goto I
	}
	e = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cm = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cm
	ax = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ax
	cn = c + 244
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = cn
	*(*int64)(unsafe.Add(a, uint32(c)+236)) = ax
	co = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = ax
	cp = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ax
	if l != 0 {
		goto J
	}
	I = aL
	cs = 0
K:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = cs
	aS = e - l + 1
	if uint32(I) < uint32(aS) {
		goto L
	}
	cu = aS
M:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = cu
	aU = l + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if uint32(ab) < uint32(aU) {
		goto N
	}
	cw = aU
O:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cw
	aW = e + 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(ac) < uint32(aW) {
		goto P
	}
	cy = aW
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cy
	cz = l - 1
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if uint32(o) <= uint32(cz) {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	s = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if uint32(s) < 3 {
		goto S
	}
	a0 = fG
T:
	if a0 != 0 {
		goto U
	}
	t = 4
V:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+308))
	fH = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(o) < 3 {
		goto W
	}
	a1 = fH
X:
	if a1 != 0 {
		goto Y
	}
	u = 4
Z:
	fI = *(*int32)(unsafe.Add(a, uint32(u+cz<<2)))
	f = base.I32_clz(fI)
	if f != 0 {
		goto aa
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if f0 != o {
		goto ab
	}
	cR = o << 2
	if cR != 0 {
		goto ac
	}
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(cT) < uint32(e) {
		goto i
	}
	if e != s {
		goto ae
	}
	if e != 0 {
		goto af
	}
	a9 = cT
ag:
	if uint32(a9) <= uint32(e) {
		goto ah
	}
	cX = 0
ai:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(f2+e<<2))) = cX
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f3
	cY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cY != 0 {
		goto aj
	}
	cZ = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cZ
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f4
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if c0 != 0 {
		goto al
	}
	c1 = 4
am:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c1
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f6
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if c2 != 0 {
		goto an
	}
	c3 = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if c4 != 0 {
		goto ap
	}
	c5 = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c5
	gt = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = gw
	c6 = c + 24
	ba = c + 16
	c7 = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1 < uint32(g) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8608995
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if az-i < 0 {
		goto F
	}
	goto g
w:
	aA = Y + 8
	goto x
y:
	bH = aA
	goto z
A:
	aB = ay + 8
	goto B
C:
	bI = aB
	goto D
G:
	d = B + 1424
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	bO = aE + 24
	if uint32(bO) <= uint32(eW) {
		goto as
	}
	aF = 1
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bS = Fn3680(m, D)
	a = m.M
	b = m.StepsLeft
	if bS == 99 {
		goto at
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if e2 != 0 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, e3+832, bS)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, _consts[95]))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+e4))))
	if e5 != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = aH + 8
	bX = aH + 24
	if uint32(bX) <= uint32(e6) {
		goto au
	}
	m.StepsLeft = b - 1
	e8 = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if e8 != 99 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = aI + 8
	b0 = aI + 24
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(e9) < uint32(b0) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF | d
	fa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = fa + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b1
	if b1 != 200 {
		Z = bZ
		goto d
	}
	b2 = bZ
av:
	aJ = j
	b3 = b2
aw:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(aJ)+156)) = d
	aK = b3
n:
	k = aK
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d | bP
	eX = *(*int32)(unsafe.Add(a, uint32(B)+1440))
	bQ = eX + bP
	*(*int32)(unsafe.Add(a, uint32(B)+1440)) = bQ
	bR = aE + 8
	if bQ != 200 {
		k = bR
		goto h
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C)+156))
	*(*int32)(unsafe.Add(a, uint32(B)+1432)) = eY
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = d
	k = bR
	goto h
d:
	aK = Z
	goto n
at:
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	bT = aG + 8
	bU = aG + 24
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(e0) < uint32(bU) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF | d
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bV
	if bV != 200 {
		Z = bT
		goto d
	}
	aJ = D
	b3 = bT
	goto aw
ax:
	aK = 0
	goto n
c:
	m.StepsLeft = b - 1
	fb = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	Z = fb
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	*(*int32)(unsafe.Add(a, uint32(aH))) = aF | d
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bY = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bY
	if bY == 200 {
		b2 = bW
		goto av
	}
	Z = bW
	goto d
H:
	X = 0
	goto b
a:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	X = w
	goto b
o:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	gq = Fn5355(m, l0, gp)
	a = m.M
	b = m.StepsLeft
	w = gq
	goto a
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if b8 == 1 {
		goto ay
	}
	m.StepsLeft = b - 1
	ft = Fn5359(m, l0, l1, b8, c+44, c+308, b7)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		goto o
	}
	w = 0
	goto a
ay:
	if b6 == 0 {
		w = E
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if fh == 0 {
		w = E
		goto a
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if cb == b9 {
		goto az
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ca)))
	ch = 0
	m.StepsLeft = b - 1
	H = Fn5350(m, l0, cb, int32(uint32(fo&8)>>3), ch)
	a = m.M
	b = m.StepsLeft
	if H == ch {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if ci == aa {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if r == 0 {
		w = b9
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(r)))
	fs = fr ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(fs))
	w = r
	goto a
az:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1313)))
	if fi != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	fn = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	n = fn
j:
	if n == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	cg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(cg))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cg
	r = n
	goto e
aC:
	aN = F + 1424
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	cc = aO + 24
	if !(uint32(cc) <= uint32(fj)) {
		m.StepsLeft = b - 1
		fm = Fn3395(m, l0, 1, 42, 16, aN)
		a = m.M
		b = m.StepsLeft
		n = fm
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN | cd
	fk = *(*int32)(unsafe.Add(a, uint32(F)+1440))
	ce = fk + cd
	*(*int32)(unsafe.Add(a, uint32(F)+1440)) = ce
	cf = aO + 8
	if ce != 200 {
		n = cf
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1432)) = fl
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = aN
	n = cf
	goto j
aD:
	r = 0
	goto e
aA:
	r = 0
	goto e
aB:
	if aa == 0 {
		goto p
	}
	cj = aa << 2
	if cj == 0 {
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ci) < 3 {
		goto aE
	}
	aQ = fp
aF:
	if aQ != 0 {
		goto aG
	}
	ck = 4
aH:
	fq = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aa) < 3 {
		goto aI
	}
	aR = fq
aJ:
	if aR != 0 {
		goto aK
	}
	cl = 4
aL:
	base.MemoryCopy(m, ck, cl, cj)
p:
	r = H
	goto e
aE:
	aQ = H + 8
	goto aF
aG:
	ck = aQ
	goto aH
aI:
	aR = aP + 8
	goto aJ
aK:
	cl = aR
	goto aL
k:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cp != ej {
		goto aM
	}
aN:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if co != ek {
		goto aO
	}
aP:
	el = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if cn != el {
		goto aQ
	}
aR:
	em = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cm != em {
		goto aS
	}
aT:
	if bz != 0 {
		goto o
	}
	w = 0
	goto a
ah:
	gm = m.G0
	aw = gm - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aw))) = e
	m.StepsLeft = b - 1
	gn = Fn10873(m, 8584077, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = gn
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gk = m.G0
	av = gk - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(av))) = e
	m.StepsLeft = b - 1
	gl = Fn10873(m, 8584077, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = gl
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8615356
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = 0
	goto k
J:
	if 17 <= uint32(l) {
		goto aW
	}
	cq = aL
	cr = 0
aX:
	I = cq
	cs = cr + l
	goto K
aW:
	m.StepsLeft = b - 1
	fu = Fn11123(m, c+308, l, 32)
	a = m.M
	b = m.StepsLeft
	if fu == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+236))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+312))
	cq = fv
	cr = fw
	goto aX
L:
	aT = aS - I
	fx = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if uint32(fx-I) < uint32(aT) {
		goto aY
	}
	ct = I
aZ:
	cu = ct + aT
	goto M
aY:
	m.StepsLeft = b - 1
	fy = Fn11123(m, c+232, aT, 32)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+236))
	ct = fz
	goto aZ
N:
	aV = aU - ab
	fA = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if uint32(fA-ab) < uint32(aV) {
		goto a0
	}
	cv = ab
a1:
	cw = cv + aV
	goto O
a0:
	m.StepsLeft = b - 1
	fB = Fn11123(m, c+156, aV, 32)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+160))
	cv = fC
	goto a1
P:
	aX = aW - ac
	fD = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(fD-ac) < uint32(aX) {
		goto a2
	}
	cx = ac
a3:
	cy = cx + aX
	goto Q
a2:
	m.StepsLeft = b - 1
	fE = Fn11123(m, c+80, aX, 32)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cx = fF
	goto a3
S:
	a0 = aZ + 8
	goto T
U:
	t = a0
	goto V
W:
	a1 = aY + 8
	goto X
Y:
	u = a1
	goto Z
aa:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if uint32(fJ) < uint32(o) {
		goto i
	}
	if ad != 0 {
		goto a4
	}
	ae = 4
a5:
	v = 32 - f
	cA = 1
	a2 = o - cA
	if a2&cA != 0 {
		goto a6
	}
	a4 = a2
a7:
	if o != 2 {
		goto a8
	}
a9:
	fQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ << (uint(f) % 32)
	if s == 0 {
		goto aV
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(fR) < uint32(s) {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cI != 0 {
		goto ba
	}
	ag = 4
bb:
	K = s - 1
	fS = *(*int32)(unsafe.Add(a, uint32(t+K<<2)))
	if K == 0 {
		goto q
	}
	if K&1 != 0 {
		goto bc
	}
	a7 = K
bd:
	if s == 2 {
		goto q
	}
	cL = a7 << 2
	cM = a7
	L = cL + t - 8
	ah = cL + ag - 4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 4
	a8 = 8
	fV = *(*int32)(unsafe.Add(a, uint32(L+a8)))
	cO = L + cN
	fW = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ah+cN))) = int32(int64(fV<<(uint(f)%32)) | int64(int32(uint32(fW)>>(uint(v)%32))))
	fX = *(*int32)(unsafe.Add(a, uint32(cO)))
	fY = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = int32(int64(fX<<(uint(f)%32)) | int64(int32(uint32(fY)>>(uint(v)%32))))
	cP = cM - 2
	if cP != 0 {
		cM = cP
		L = L - a8
		ah = ah - a8
		goto be
	}
q:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = fZ << (uint(f) % 32)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(cQ) <= uint32(e) {
		goto aU
	}
	cX = int32(uint32(fS) >> (uint(v) % 32))
	goto ai
a4:
	ae = ad
	goto a5
a6:
	a3 = 2
	cB = a2 << (uint(a3) % 32)
	fK = *(*int32)(unsafe.Add(a, uint32(cB+u)))
	cC = o - a3
	fL = *(*int32)(unsafe.Add(a, uint32(u+cC<<(uint(a3)%32))))
	*(*int32)(unsafe.Add(a, uint32(ae+cB))) = int32(int64(fK<<(uint(f)%32)) | int64(int32(uint32(fL)>>(uint(v)%32))))
	a4 = cC
	goto a7
a8:
	cD = a4 << 2
	cE = a4
	J = cD + u - 8
	af = cD + ae - 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 4
	a5 = 8
	fM = *(*int32)(unsafe.Add(a, uint32(J+a5)))
	cG = J + cF
	fN = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(af+cF))) = int32(int64(fM<<(uint(f)%32)) | int64(int32(uint32(fN)>>(uint(v)%32))))
	fO = *(*int32)(unsafe.Add(a, uint32(cG)))
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(af))) = int32(int64(fO<<(uint(f)%32)) | int64(int32(uint32(fP)>>(uint(v)%32))))
	cH = cE - 2
	if cH != 0 {
		cE = cH
		J = J - a5
		af = af - a5
		goto bf
	}
	goto a9
ba:
	ag = cI
	goto bb
bc:
	a6 = 2
	cJ = K << (uint(a6) % 32)
	fT = *(*int32)(unsafe.Add(a, uint32(cJ+t)))
	cK = s - a6
	fU = *(*int32)(unsafe.Add(a, uint32(t+cK<<(uint(a6)%32))))
	*(*int32)(unsafe.Add(a, uint32(ag+cJ))) = int32(int64(fT<<(uint(f)%32)) | int64(int32(uint32(fU)>>(uint(v)%32))))
	a7 = cK
	goto bd
ac:
	if ad != 0 {
		goto bg
	}
	cS = 4
bh:
	base.MemoryCopy(m, cS, u, cR)
	goto ad
bg:
	cS = ad
	goto bh
af:
	cU = e << 2
	if cU != 0 {
		goto bi
	}
bj:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a9 = f1
	goto ag
bi:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cV != 0 {
		goto bk
	}
	cW = 4
bl:
	base.MemoryCopy(m, cW, t, cU)
	goto bj
bk:
	cW = cV
	goto bl
aj:
	cZ = cY
	goto ak
al:
	c1 = c0
	goto am
an:
	c3 = c2
	goto ao
ap:
	c5 = c4
	goto aq
bm:
	d9 = c + 232
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if eb != 0 {
		goto bn
	}
	br = 4
bo:
	bs = ea<<2 + 4
	bt = ea + 1
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 1 {
		goto bq
	}
	at = bt - 1
	bu = bs - 4
	gb = *(*int32)(unsafe.Add(a, uint32(bs+br-8)))
	if gb == 0 {
		bs = bu
		bt = at
		goto bp
	}
	bv = 0
	m.StepsLeft = b - 1
	U = Fn5350(m, l0, at, b7, bv)
	a = m.M
	b = m.StepsLeft
	if U == bv {
		ei = bv
		goto r
	}
	gc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if gc != at {
		goto br
	}
	if bu != 0 {
		goto bs
	}
bt:
	au = U
s:
	if au == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	bz = 1
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8609287
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8593768
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8593693
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	N = *(*int32)(unsafe.Add(a, uint32(c6)))
	if uint32(N) <= uint32(g) {
		goto bA
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c7)))
	if ai != N-g {
		goto bB
	}
	c8 = 0
bC:
	if c8 != 0 {
		goto bz
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9 != g+1 {
		goto by
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	dc = g - 1
	h = *(*int32)(unsafe.Add(a, uint32(db+dc<<2)))
	O = base.I32_clz(h)
	if O != 0 {
		goto bD
	}
	dd = da
bE:
	de = -1
	bb = int32(int64(dd) | int64((h^de)<<(uint(O)%32)))
	bc = h << (uint(O) % 32)
	df = 16
	x = int32(uint32(bc) >> (uint(df) % 32))
	dg = base.I32_div_u_s(bb, x)
	dh = 65535
	di = bc & dh
	dj = de << (uint(O) % 32)
	dk = int32(uint32(dj) >> (uint(df) % 32))
	dl = 2
	dm = g - dl
	gx = int64(*(*uint32)(unsafe.Add(a, uint32(db+dm<<(uint(dl)%32)))))
	P = dg
	bd = bb - x*dg
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(P) <= 65535)&base.B2i32(uint32(P*di) <= uint32(bd<<16|dk)) == 0 {
		goto bG
	}
	be = P
bH:
	dp = bb<<16 | dk - be*bc
	dq = base.I32_div_u_s(dp, x)
	Q = dq
	bf = dp - dq*x
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(Q) <= 65535)&base.B2i32(uint32(Q*di) <= uint32(bf<<16|dj&dh)) == 0 {
		goto bJ
	}
	dt = Q
bK:
	du = N + (g ^ -1)
	if uint32(N) < uint32(du) {
		goto bx
	}
	bA = *(*int64)(unsafe.Add(a, uint32(c)))
	aj = base.I32_wrap_i64(int64(uint64(bA) >> 32))
	if uint64(bA) < 4294967296 {
		goto bL
	}
	bg = aj
bM:
	dv = g << 2
	en = *(*int64)(unsafe.Add(a, uint32(ba)))
	ak = base.I32_wrap_i64(int64(uint64(en) >> 32))
	f7 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	y = base.I32_wrap_i64(en)
	bh = 1
	dx = y & bh
	z = base.I32_wrap_i64(bA)
	dy = -2
	dz = y & dy
	dA = y - bh
	A = du
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N-A) <= uint32(g) {
		goto l
	}
	dB = A << 2
	if dw != 0 {
		goto bO
	}
	bi = 4
bP:
	if bi != 0 {
		goto bQ
	}
	p = 4
bR:
	bj = p + dv
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dC == h {
		R = -1
		goto t
	}
	eo = base.I64_extend_i32_u(dC)
	ep = eo * base.I64_extend_i32_u(dt+be<<16)
	bk = *(*int32)(unsafe.Add(a, uint32(p+dc<<2)))
	al = bk + base.I32_wrap_i64(ep)
	dD = base.I32_wrap_i64(int64(uint64(ep)>>32) + eo + base.I64_extend_i32_u(base.B2i32(uint32(al) < uint32(bk))))
	dE = dD + 1
	am = bk - dE*h
	f8 = base.B2i32(uint32(al) < uint32(am))
	if uint32(al) < uint32(am) {
		goto bS
	}
	bl = dE
bT:
	if uint32(al) < uint32(am) {
		goto bU
	}
	dF = 0
bV:
	bm = dF + am
	if uint32(h) <= uint32(bm) {
		goto bW
	}
	dG = bm
	dH = bl
bX:
	f9 = *(*int32)(unsafe.Add(a, uint32(p+dm<<2)))
	an = dG
	ao = dH
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = base.I64_extend_i32_u(ao) * gx
	dI = base.I32_wrap_i64(int64(uint64(eq) >> 32))
	if base.B2i32(uint32(dI) <= uint32(an))&(base.B2i32(an != dI)|base.B2i32(uint32(base.I32_wrap_i64(eq)) <= uint32(f9))) != 0 {
		R = ao
		goto t
	}
	dJ = ao - 1
	bn = an + h
	if uint32(bn+(0-h)) <= uint32(bn) {
		an = bn
		ao = dJ
		goto bY
	}
	R = dJ
t:
	if uint32(z) < uint32(y) {
		goto l
	}
	if y != 0 {
		goto bZ
	}
	dQ = 0
b0:
	if uint32(z) <= uint32(g) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aj+dv))) = dQ
	if uint32(c9) < uint32(z) {
		goto l
	}
	ez = 0
	dR = 0
	if z != 1 {
		goto b1
	}
	dW = dR
	eG = ez
b2:
	dX = dW << 2
	dY = p + dX
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(dY))))
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(aj+dX))))
	eH = gF - (gG + eG&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(dY))) = uint32(eH)
	eI = eH
b3:
	if 4294967296 <= uint64(eI) {
		goto b4
	}
	d8 = R
b5:
	if ai != 0 {
		goto b6
	}
b7:
	if A != 0 {
		A = A - 1
		goto bN
	}
	goto bm
bB:
	c8 = ai
	goto bC
bD:
	dd = int32(base.Ui32(int32(-1)) >> (uint(da-O) % 32))
	goto bE
bG:
	dn = P - 1
	do = bd + x
	if uint32(do) < 65536 {
		P = dn
		bd = do
		goto bF
	}
	be = dn
	goto bH
bJ:
	dr = Q - 1
	ds = bf + x
	if uint32(ds) < 65536 {
		Q = dr
		bf = ds
		goto bI
	}
	dt = dr
	goto bK
bL:
	bg = 4
	goto bM
bO:
	bi = dw + dB
	goto bP
bQ:
	p = bi
	goto bR
bS:
	bl = dD
	goto bT
bU:
	dF = h
	goto bV
bW:
	dG = bm - h
	dH = bl + 1
	goto bX
bZ:
	bB = base.I64_extend_i32_u(R)
	er = 0
	dK = 0
	if dA != 0 {
		goto b8
	}
	dO = dK
	ew = er
b9:
	dP = dO << 2
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(ak+dP))))
	ex = gA*bB + ew
	*(*uint32)(unsafe.Add(a, uint32(bg+dP))) = uint32(ex)
	ey = int64(uint64(ex) >> 32)
ca:
	dQ = base.I32_wrap_i64(ey)
	goto b0
b8:
	ap = bg
	aq = ak
	dL = dK
	es = er
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	et = gy*bB + es
	*(*uint32)(unsafe.Add(a, uint32(ap))) = uint32(et)
	dM = 4
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(aq+dM))))
	eu = 32
	ev = gz*bB + int64(uint64(et)>>(uint(eu)%64))
	*(*uint32)(unsafe.Add(a, uint32(ap+dM))) = uint32(ev)
	bC = int64(uint64(ev) >> (uint(eu) % 64))
	dN = 8
	bo = dL + 2
	if dz != bo {
		ap = ap + dN
		aq = aq + dN
		dL = bo
		es = bC
		goto cb
	}
	if dx == 0 {
		ey = bC
		goto ca
	}
	dO = bo
	ew = bC
	goto b9
b1:
	S = p
	ar = aj
	dS = dR
	eA = ez
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(S))))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	eB = 4294967295
	eC = gB - (gC + eA&eB)
	*(*uint32)(unsafe.Add(a, uint32(S))) = uint32(eC)
	dT = 4
	dU = S + dT
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(dU))))
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(ar+dT))))
	eD = 0
	eE = 32
	bD = gD - (gE + (eD-int64(uint64(eC)>>(uint(eE)%64)))&eB)
	*(*uint32)(unsafe.Add(a, uint32(dU))) = uint32(bD)
	eF = eD - int64(uint64(bD)>>(uint(eE)%64))
	dV = 8
	bp = dS + 2
	if z&dy != bp {
		S = S + dV
		ar = ar + dV
		dS = bp
		eA = eF
		goto cc
	}
	if z&bh == 0 {
		eI = bD
		goto b3
	}
	dW = bp
	eG = eF
	goto b2
b4:
	if y != 0 {
		goto cd
	}
	d7 = 0
ce:
	ga = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d7 + ga
	d8 = R - 1
	goto b5
cd:
	eJ = 0
	dZ = 0
	if dA != 0 {
		goto cf
	}
	d4 = dZ
	eO = eJ
cg:
	d5 = d4 << 2
	d6 = p + d5
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(ak+d5))))
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(d6))))
	eP = gL + (eO + gM)
	*(*uint32)(unsafe.Add(a, uint32(d6))) = uint32(eP)
	eQ = int64(uint64(eP) >> 32)
ch:
	d7 = base.I32_wrap_i64(eQ)
	goto ce
cf:
	T = p
	as = ak
	d0 = dZ
	eK = eJ
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	eL = gH + (eK + gI)
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(eL)
	d1 = 4
	d2 = T + d1
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(as+d1))))
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(d2))))
	eM = 32
	eN = gJ + (gK + int64(uint64(eL)>>(uint(eM)%64)))
	*(*uint32)(unsafe.Add(a, uint32(d2))) = uint32(eN)
	bE = int64(uint64(eN) >> (uint(eM) % 64))
	d3 = 8
	bq = d0 + 2
	if dz != bq {
		T = T + d3
		as = as + d3
		d0 = bq
		eK = bE
		goto ci
	}
	if dx == 0 {
		eQ = bE
		goto ch
	}
	d4 = bq
	eO = bE
	goto cg
b6:
	if uint32(ai) <= uint32(A) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f7+dB))) = d8
	goto b7
bn:
	br = eb
	goto bo
br:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = ei
	goto s
bq:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1313)))
	if ge != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	gj = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	q = gj
m:
	if q == 0 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	eh = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(eh))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eh
	ei = q
	goto r
bs:
	gd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(at) < 3 {
		goto cl
	}
	bw = gd
cm:
	if bw != 0 {
		goto cn
	}
	ec = 4
co:
	base.MemoryCopy(m, ec, br, bu)
	goto bt
cl:
	bw = U + 8
	goto cm
cn:
	ec = bw
	goto co
cj:
	bx = V + 1424
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	ed = by + 24
	if !(uint32(ed) <= uint32(gf)) {
		m.StepsLeft = b - 1
		gi = Fn3395(m, l0, 1, 42, 16, bx)
		a = m.M
		b = m.StepsLeft
		q = gi
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bx | ee
	gg = *(*int32)(unsafe.Add(a, uint32(V)+1440))
	ef = gg + ee
	*(*int32)(unsafe.Add(a, uint32(V)+1440)) = ef
	eg = by + 8
	if ef != 200 {
		q = eg
		goto m
	}
	gh = *(*int32)(unsafe.Add(a, uint32(W)+156))
	*(*int32)(unsafe.Add(a, uint32(V)+1432)) = gh
	*(*int32)(unsafe.Add(a, uint32(W)+156)) = bx
	q = eg
	goto m
ck:
	au = 0
	goto s
bu:
	bz = 0
	goto k
aM:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var A, B, Z, bk, aa, k, c, ab, ac, C, ad, ae, af, ag, l, ah int32
	var ai, D, E, aj, bl, d, ak, al, F, am, an, ao, ap, n, aq, ar int32
	var G, H, as, bm, at, o, e, au, av, I, aw, ax, ay, az, p, aA int32
	var aB, J, K, aC, bn, f, aD, aE, L, aF, aG, aH, aI, q, aJ, aK int32
	var N, O, aL, bo, aM, r, g, aN, aO, P, aP, aQ, aR, aS, s, aT int32
	var Q, R, aU, bp, h, aV, aW, S, aX, aY, aZ, a0, t, a1, T, U int32
	var a2, a3, u, i, a4, a5, V, a6, a7, a8, a9, v, ba, W, X, bb int32
	var w, j, x, bc, bd, be, Y, bf, bg, bh, bi, y, bj int32
	var z int64
	switch l1 {
	case 0:
		goto j
	case 1, 8:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
	case 11:
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[79])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
q:
	W = l0
	X = l2
	bb = l3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int64)(unsafe.Add(b, uint32(X)))
	w = base.I32_wrap_i64(int64(uint64(z)>>48)) & 32768
	j = base.I32_wrap_i64(int64(uint64(z) >> 32))
	x = j & 2147483647
	if 2146435072 <= uint32(x) {
		goto s
	}
	if 1089470464 <= uint32(x) {
		goto t
	}
	bd = base.I32_wrap_i64(z)
	if 1058013184 <= uint32(x) {
		goto u
	}
	if uint32(x) < 1046478848 {
		y = w
		goto b
	}
	Y = j&1048575 | 1048576
	bf = int32(uint32(x) >> 20)
	bg = 1018 - bf
	bh = int32(uint32(Y) >> (uint(1019-bf) % 32))
	bi = -1
	y = int32(uint32(Y)>>(uint(bg)%32))&(bh|base.B2i32(Y&int32(int64(bi<<(uint(bg)%32))^int64(bi))|bd != 0))&1 + (w | bh)
b:
	*(*uint16)(unsafe.Add(b, uint32(W))) = uint16(y)
	bj = bb - 1
	if bj != 0 {
		W = W + 2
		X = X + 8
		bb = bj
		goto r
	}
	goto a
p:
	T = l0
	U = l2
	a2 = l3
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(U)))
	u = int32(uint32(a3)>>16) & 32768
	i = a3 & 2147483647
	if 2139095040 <= uint32(i) {
		goto w
	}
	if 1199570944 <= uint32(i) {
		goto x
	}
	if 947912704 <= uint32(i) {
		goto y
	}
	if uint32(i) < 855638016 {
		v = u
		goto c
	}
	V = i&8388607 | 8388608
	a6 = int32(uint32(i) >> 23)
	a7 = 125 - a6
	a8 = int32(uint32(V) >> (uint(126-a6) % 32))
	a9 = -1
	v = int32(uint32(V)>>(uint(a7)%32))&(a8|base.B2i32(V&int32(int64(a9<<(uint(a7)%32))^int64(a9)) != 0))&1 + (a8 | u)
c:
	*(*uint16)(unsafe.Add(b, uint32(T))) = uint16(v)
	ba = a2 - 1
	if ba != 0 {
		T = T + 2
		U = U + 4
		a2 = ba
		goto v
	}
	goto a
o:
	Q = l0
	R = l2
	aU = l3
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = *(*int32)(unsafe.Add(b, uint32(R)))
	h = base.I32_reinterpret_f32(base.F32_convert_i32_u(bp))
	if 2139095040 <= uint32(h) {
		goto A
	}
	if 1199570943 < uint32(h) {
		t = 31744
		goto d
	}
	if 947912704 <= uint32(h) {
		goto B
	}
	if uint32(h) < 855638016 {
		t = 0
		goto d
	}
	S = h&8388607 | 8388608
	aX = int32(uint32(h) >> 23)
	aY = 125 - aX
	aZ = int32(uint32(S) >> (uint(126-aX) % 32))
	a0 = -1
	t = int32(uint32(S)>>(uint(aY)%32))&(aZ|base.B2i32(S&int32(int64(a0<<(uint(aY)%32))^int64(a0)) != 0))&1 + aZ
d:
	*(*uint16)(unsafe.Add(b, uint32(Q))) = uint16(t)
	a1 = aU - 1
	if a1 != 0 {
		Q = Q + 2
		R = R + 4
		aU = a1
		goto z
	}
	goto a
n:
	N = l0
	O = l2
	aL = l3
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = *(*int32)(unsafe.Add(b, uint32(O)))
	aM = base.I32_reinterpret_f32(base.F32_convert_i32_s(bo))
	r = int32(uint32(aM)>>16) & 32768
	g = aM & 2147483647
	if 2139095040 <= uint32(g) {
		goto D
	}
	if 1199570944 <= uint32(g) {
		goto E
	}
	if 947912704 <= uint32(g) {
		goto F
	}
	if uint32(g) < 855638016 {
		s = r
		goto e
	}
	P = g&8388607 | 8388608
	aP = int32(uint32(g) >> 23)
	aQ = 125 - aP
	aR = int32(uint32(P) >> (uint(126-aP) % 32))
	aS = -1
	s = int32(uint32(P)>>(uint(aQ)%32))&(aR|base.B2i32(P&int32(int64(aS<<(uint(aQ)%32))^int64(aS)) != 0))&1 + (aR | r)
e:
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(s)
	aT = aL - 1
	if aT != 0 {
		N = N + 2
		O = O + 4
		aL = aT
		goto C
	}
	goto a
m:
	J = l0
	K = l2
	aC = l3
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	f = base.I32_reinterpret_f32(base.F32_convert_i32_u(bn))
	if 2139095040 <= uint32(f) {
		goto H
	}
	if 1199570943 < uint32(f) {
		q = 31744
		goto f
	}
	if 947912704 <= uint32(f) {
		goto I
	}
	if uint32(f) < 855638016 {
		q = 0
		goto f
	}
	L = f&8388607 | 8388608
	aF = int32(uint32(f) >> 23)
	aG = 125 - aF
	aH = int32(uint32(L) >> (uint(126-aF) % 32))
	aI = -1
	q = int32(uint32(L)>>(uint(aG)%32))&(aH|base.B2i32(L&int32(int64(aI<<(uint(aG)%32))^int64(aI)) != 0))&1 + aH
f:
	aJ = 2
	*(*uint16)(unsafe.Add(b, uint32(J))) = uint16(q)
	aK = aC - 1
	if aK != 0 {
		J = J + aJ
		K = K + aJ
		aC = aK
		goto G
	}
	goto a
l:
	G = l0
	H = l2
	as = l3
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*int16)(unsafe.Add(b, uint32(H))))
	at = base.I32_reinterpret_f32(base.F32_convert_i32_s(bm))
	o = int32(uint32(at)>>16) & 32768
	e = at & 2147483647
	if 2139095040 <= uint32(e) {
		goto K
	}
	if 1199570944 <= uint32(e) {
		goto L
	}
	if 947912704 <= uint32(e) {
		goto M
	}
	if uint32(e) < 855638016 {
		p = o
		goto g
	}
	I = e&8388607 | 8388608
	aw = int32(uint32(e) >> 23)
	ax = 125 - aw
	ay = int32(uint32(I) >> (uint(126-aw) % 32))
	az = -1
	p = int32(uint32(I)>>(uint(ax)%32))&(ay|base.B2i32(I&int32(int64(az<<(uint(ax)%32))^int64(az)) != 0))&1 + (ay | o)
g:
	aA = 2
	*(*uint16)(unsafe.Add(b, uint32(G))) = uint16(p)
	aB = as - 1
	if aB != 0 {
		G = G + aA
		H = H + aA
		as = aB
		goto J
	}
	goto a
k:
	D = l0
	E = l2
	aj = l3
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	d = base.I32_reinterpret_f32(base.F32_convert_i32_u(bl))
	if 2139095040 <= uint32(d) {
		goto O
	}
	if 1199570943 < uint32(d) {
		n = 31744
		goto h
	}
	if 947912704 <= uint32(d) {
		goto P
	}
	if uint32(d) < 855638016 {
		n = 0
		goto h
	}
	F = d&8388607 | 8388608
	am = int32(uint32(d) >> 23)
	an = 125 - am
	ao = int32(uint32(F) >> (uint(126-am) % 32))
	ap = -1
	n = int32(uint32(F)>>(uint(an)%32))&(ao|base.B2i32(F&int32(int64(ap<<(uint(an)%32))^int64(ap)) != 0))&1 + ao
h:
	aq = 1
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(n)
	ar = aj - aq
	if ar != 0 {
		D = D + 2
		E = E + aq
		aj = ar
		goto N
	}
	goto a
j:
	A = l0
	B = l2
	Z = l3 - l1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	aa = base.I32_reinterpret_f32(base.F32_convert_i32_s(bk))
	k = int32(uint32(aa)>>16) & 32768
	c = aa & 2147483647
	if 2139095040 <= uint32(c) {
		goto R
	}
	if 1199570944 <= uint32(c) {
		goto S
	}
	if 947912704 <= uint32(c) {
		goto T
	}
	if uint32(c) < 855638016 {
		l = k
		goto i
	}
	C = c&8388607 | 8388608
	ad = int32(uint32(c) >> 23)
	ae = 125 - ad
	af = int32(uint32(C) >> (uint(126-ad) % 32))
	ag = -1
	l = int32(uint32(C)>>(uint(ae)%32))&(af|base.B2i32(C&int32(int64(ag<<(uint(ae)%32))^int64(ag)) != 0))&1 + (af | k)
i:
	ah = 1
	*(*uint16)(unsafe.Add(b, uint32(A))) = uint16(l)
	ai = Z - ah
	if ai != 0 {
		A = A + 2
		B = B + ah
		Z = ai
		goto Q
	}
	goto a
R:
	if c != 2139095040 {
		goto U
	}
	ab = 0
V:
	l = k | ab | 31744
	goto i
U:
	ab = int32(uint32(c)>>13)&511 | 512
	goto V
S:
	l = k | 31744
	goto i
T:
	ac = int32(uint32(c) >> 13)
	l = (ac|base.B2i32(c&4095 != 0))&int32(uint32(c)>>12)&1 + (ac - 114688 | k)
	goto i
O:
	if d == 2139095040 {
		goto W
	}
	ak = int32(uint32(d)>>13)&511 | 32256
X:
	n = ak
	goto h
W:
	ak = 31744
	goto X
P:
	al = int32(uint32(d) >> 13)
	n = al + (al|base.B2i32(d&4095 != 0))&int32(uint32(d)>>12)&1 - 114688
	goto h
K:
	if e != 2139095040 {
		goto Y
	}
	au = 0
Z:
	p = o | au | 31744
	goto g
Y:
	au = int32(uint32(e)>>13)&511 | 512
	goto Z
L:
	p = o | 31744
	goto g
M:
	av = int32(uint32(e) >> 13)
	p = (av|base.B2i32(e&4095 != 0))&int32(uint32(e)>>12)&1 + (av - 114688 | o)
	goto g
H:
	if f == 2139095040 {
		goto aa
	}
	aD = int32(uint32(f)>>13)&511 | 32256
ab:
	q = aD
	goto f
aa:
	aD = 31744
	goto ab
I:
	aE = int32(uint32(f) >> 13)
	q = aE + (aE|base.B2i32(f&4095 != 0))&int32(uint32(f)>>12)&1 - 114688
	goto f
D:
	if g != 2139095040 {
		goto ac
	}
	aN = 0
ad:
	s = r | aN | 31744
	goto e
ac:
	aN = int32(uint32(g)>>13)&511 | 512
	goto ad
E:
	s = r | 31744
	goto e
F:
	aO = int32(uint32(g) >> 13)
	s = (aO|base.B2i32(g&4095 != 0))&int32(uint32(g)>>12)&1 + (aO - 114688 | r)
	goto e
A:
	if h == 2139095040 {
		goto ae
	}
	aV = int32(uint32(h)>>13)&511 | 32256
af:
	t = aV
	goto d
ae:
	aV = 31744
	goto af
B:
	aW = int32(uint32(h) >> 13)
	t = aW + (aW|base.B2i32(h&4095 != 0))&int32(uint32(h)>>12)&1 - 114688
	goto d
w:
	if i != 2139095040 {
		goto ag
	}
	a4 = 0
ah:
	v = u | a4 | 31744
	goto c
ag:
	a4 = int32(uint32(i)>>13)&511 | 512
	goto ah
x:
	v = u | 31744
	goto c
y:
	a5 = int32(uint32(i) >> 13)
	v = (a5|base.B2i32(i&4095 != 0))&int32(uint32(i)>>12)&1 + (a5 - 114688 | u)
	goto c
s:
	if z&4503599627370495 == 0 {
		goto ai
	}
	bc = int32(uint32(j)>>10)&511 | 512
aj:
	y = w | bc | 31744
	goto b
ai:
	bc = 0
	goto aj
t:
	y = w | 31744
	goto b
u:
	be = int32(uint32(j) >> 10)
	y = (be|base.B2i32(j&511|bd != 0))&int32(uint32(j)>>9)&1 + (be&2097151 - 1032192 | w)
	goto b
}
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, cY, e, ao, cZ, c0, J, ap, c1, c2, bh, aq, X, Y, bi, ar int32
	var bj, as, c3, c4, bk, at, bl, c5, K, c6, au, av, bm, Z, aw, bn int32
	var c7, aa, L, ax, c8, bo, ab, c9, da, c, z, ay, N, bp, db, O int32
	var bq, br, ac, bs, ad, az, bt, bu, aA, dc, bv, bw, bx, by, aB, ae int32
	var aC, dd, bz, bA, bB, bC, bD, de, df, bE, dg, dh, di, aD, dj, dk int32
	var dl, dm, aE, bF, bG, dn, do, d, aF, af, ag, bH, dp, dq, bI, aG int32
	var dr, ds, i, dt, bJ, du, dv, dw, bK, dx, dy, dz, dA, dB, aH, bL int32
	var x, bM, bN, o, dC, dD, bO, dE, y, ah, bP, aI, bQ, bR, bS, bT int32
	var bU, p, bV, aJ, bW, dF, dG, bX, aK, dH, dI, aL, dJ, dK, bY, bZ int32
	var b0, b1, b2, dL, aM, dM, w, aN, dN, dO, dP, dQ, dR, b3, P, b4 int32
	var dS, dT, b5, b6, b7, dU, b8, dV, dW, dX, b9, ca, cb, ai, dY, dZ int32
	var cc, cd, d0, d1, aO, d2, Q, d3, A, q, aj, d4, aP, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, aQ, aR, ef, R, eg, eh, ei, ej, ek int32
	var S, el, B, r, ak, em, aS, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, aT, aU, ex, T, ey, ez, eA, eB, eC, ce, j, eD, eE, eF, eG int32
	var eH, eI, cf, cg, ch, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, ci, e1, e2, e3, aV, aW, e4, e5, cj int32
	var e6, ck, e7, cl, e8, cm, e9, f, fa, fb, fc, fd, fe, ff, cn, s int32
	var C, fg, fh, co, fi, cp, k, cq, D, cr, fj, fk, cs, aX, aY, aZ int32
	var ct, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, a0, fy int32
	var U, fz, E, t, al, fA, a1, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, a2, a3, fL, V, fM, fN, a4, fO, fP, cu, fQ, fR, am, fS, fT int32
	var fU, a5, fV, fW, cv, cw, fX, cx, a6, cy, cz, cA, cB, fY, g, fZ int32
	var f0, f1, f2, f3, f4, cC, u, F, f5, f6, cD, f7, cE, l, cF, G int32
	var cG, f8, f9, cH, a7, a8, a9, cI, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, cJ, cK, cL, gl, gm, gn, cM, gp, h, gq, gr, gs, gt int32
	var gu, gv, cN, v, H, gw, gx, cO, gy, cP, n, cQ, I, cR, gz, gA int32
	var cS, ba, bb, bc, cT, gB, gC, gD, gE, gF, gG, gH, gI, gJ, an int32
	var gK, W, cU, cV, cW, cX, gL, bd, gM, gN, be, gO, bf int64
	_, _, _ = c6, c7, dr
	bg = 0
	cY = m.G0
	e = cY - 32
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1304)))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+1304)) = uint8(c0)
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ap != 0 {
		goto C
	}
	bm = 165
	Z = 78
	aw = 82
	bn = bg
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = base.B2i32(0 < base.I32_extend8_s(Z))
	if 0 < base.I32_extend8_s(Z) {
		goto E
	}
	aa = bm
F:
	if 0 < base.I32_extend8_s(Z) {
		goto G
	}
	L = aw + 1
H:
	if aa == L {
		goto p
	}
	ax = int32(uint32(aa-L)>>1) + L
	c8 = *(*int32)(unsafe.Add(a, uint32(ax*20)+uint32(_consts[96])))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if bo != 0 {
		bm = aa
		Z = bo
		aw = ax
		bn = L
		goto D
	}
	cw = ax
I:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 48
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cx = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + cx
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fX
	m.StepsLeft = b - 1
	a6 = Fn1092(m, l0, cw*cx+25462272, e+28)
	a = m.M
	b = m.StepsLeft
	cy = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a6
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cz
	if a6 == 0 {
		goto J
	}
	cA = 16
	cB = a6 + cA
	gM = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(cB))) = gM&4294967279 | -541165879280
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gN | -498216206336
	fY = m.G0
	g = fY - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l0 + 12
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+56)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+844))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = f2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 48
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f4
	m.StepsLeft = b - 1
	cC = Fn5893(m, l0, g+28, g+cA, 5, g+4)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f5 = *(*int32)(unsafe.Add(a, uint32(F)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	cD = int32(uint32(f6)>>6) & 31
	if uint32(u) < uint32(cD) {
		goto K
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = f7 + (u-cD)<<3
L:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = be
	if uint64(be) < 18446743571198377984 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(be)&-1048576)))
	if l == 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if cF != F {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(u) < uint32(G) {
		goto M
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cH = f9 + G
	if uint32(cH) < uint32(u) {
		goto k
	}
	a7 = u + 1
	a8 = cH
N:
	if uint32(u) < uint32(G) {
		goto O
	}
	a9 = G
P:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = a9
	if uint32(a7) < uint32(a8) {
		goto Q
	}
	cI = a7
R:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cI - a9
a:
	gf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	m.G0 = g + 32
	gj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cJ = gk
	cK = gj
	cL = cC
S:
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ
	gl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	an = cL
l:
	*(*uint8)(unsafe.Add(a, uint32(ao)+1304)) = uint8(cZ)
	m.G0 = e + 32
	m.StepsLeft = b
	return an
T:
	gp = m.G0
	h = gp - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l0 + 12
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(l1)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+56)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+844))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 20
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 48
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gv
	m.StepsLeft = b - 1
	cN = Fn5893(m, l0, h+28, h+16, 5, h+4)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	cO = int32(uint32(gx)>>6) & 31
	if uint32(v) < uint32(cO) {
		goto U
	}
	gy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cP = gy + (v-cO)<<3
V:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = bf
	if uint64(bf) < 18446743571198377984 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bf)&-1048576)))
	if n == 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if cQ != H {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(v) < uint32(I) {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(n)+196))
	cS = gA + I
	if uint32(cS) < uint32(v) {
		goto m
	}
	ba = v + 1
	bb = cS
X:
	if uint32(v) < uint32(I) {
		goto Y
	}
	bc = I
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = bc
	if uint32(ba) < uint32(bb) {
		goto aa
	}
	cT = ba
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = cT - bc
b:
	gG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	m.G0 = h + 32
	an = cN
	goto l
q:
	gO = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gO
	an = 1
	goto l
ac:
	gn = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cM = gn + (a5-cv)<<3
	goto q
p:
	ab = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	da = m.G0
	c = da - 48
	m.G0 = c
	z = c + 8
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = c9
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if bp != 0 {
		N = bp
		goto ad
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)+396))
	if db == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+392))
	bq = -2
	br = ay * -480352335
	if uint32(br) <= 1 {
		goto ae
	}
	ac = br & bq
af:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N)+384)))
	ad = int32(uint32(ac) >> (uint(bs) % 32))
	az = *(*int32)(unsafe.Add(a, uint32(O+ad<<2)))
	if az == 0 {
		goto j
	}
	bt = 32 - bs
	if O != 0 {
		goto ag
	}
	bu = 0
ah:
	aA = O + bu<<2
	if ac == az&-2 {
		goto ai
	}
aj:
	bv = -1
	bw = int32(int64(bv<<(uint(bt)%32)) ^ int64(bv))
	bx = bw & (ad + 1)
	by = *(*int32)(unsafe.Add(a, uint32(O+bx<<2)))
	if by == 0 {
		goto j
	}
	aB = 2
	ae = bx
	aC = by
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == aC&-2 {
		goto al
	}
am:
	bz = (aB + ae) & bw
	bA = *(*int32)(unsafe.Add(a, uint32(O+bz<<2)))
	if bA != 0 {
		aB = aB + 1
		ae = bz
		aC = bA
		goto ak
	}
j:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
an:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if df != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+56)))
	aE = *(*int32)(unsafe.Add(a, uint32(dm)+848))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	if aE != 0 {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+376))
	dn = *(*int32)(unsafe.Add(a, uint32(bF)+372))
	do = m.G0
	d = do - 80
	m.G0 = d
	W = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25396552
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = W
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aF
	af = d + 44
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(af))) = aF
	ag = d + 56
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ag))) = bH
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	bI = Fn5689(m, l0, dq+72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bI
	if bI != 0 {
		goto aq
	}
	aL = ab
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25396552
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bY != 0 {
		goto as
	}
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bZ != 0 {
		goto au
	}
av:
	m.G0 = d + 80
	b0 = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	if aL != 0 {
		goto aw
	}
	cc = b1
	cd = b0
ax:
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+56)))
	Q = d2 + 848
	d3 = m.G0
	A = d3 - 16
	m.G0 = A
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == aO {
		goto g
	}
	aj = q & -1048576
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if d4 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	d5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)+8))))
	if d5 == 0 {
		goto g
	}
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(d6)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto g
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	if d7 == 1 {
		goto ay
	}
az:
	ec = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, ec, q, ee)
	a = m.M
	b = m.StepsLeft
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ
	if aQ == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ&-1048576)))
	if aR == 0 {
		goto r
	}
	if q != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Q
	m.StepsLeft = b - 1
	Fn1422(m, aR, aR+128, A+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = A + 16
	a4 = aO
s:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	cu = a4
aC:
	m.G0 = c + 48
	if cu == 0 {
		an = ab
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+56)))
	am = *(*int32)(unsafe.Add(a, uint32(fR)+844))
	fS = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6985(m, e+20, am, l0, fS)
	a = m.M
	b = m.StepsLeft
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if fT == 0 {
		goto T
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a5 = int32(uint32(fU) >> 8)
	fV = *(*int32)(unsafe.Add(a, uint32(am)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	cv = int32(uint32(fW)>>6) & 31
	if uint32(cv) <= uint32(a5) {
		goto ac
	}
	cM = am + a5<<3 + 16
	goto q
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c2&64 != 0 {
		goto aD
	}
	bh = c1
aE:
	aq = 165
	X = bg
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(uint32(aq-X)>>1) + X
	bi = *(*int32)(unsafe.Add(a, uint32(Y*20)+uint32(_consts[96])))
	ar = bi
	bj = ap
	as = bh
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bk = c3 - c4
	if bk != 0 {
		K = bk
		goto aH
	}
	at = 1
	bl = bj - at
	if bl != 0 {
		ar = ar + at
		bj = bl
		as = as + at
		goto aG
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(ap+bi))))
	K = 0 - c5
aH:
	if K == 0 {
		cw = Y
		goto I
	}
	c6 = base.B2i32(K < 0)
	if K < 0 {
		goto aI
	}
	au = aq
aJ:
	if K < 0 {
		goto aK
	}
	av = Y + 1
aL:
	if au != av {
		aq = au
		X = av
		goto aF
	}
	goto p
aD:
	bh = J + 8
	goto aE
aI:
	au = Y
	goto aJ
aK:
	av = X
	goto aL
E:
	aa = aw
	goto F
G:
	L = bn
	goto H
ae:
	ac = bq
	goto af
ag:
	bu = int32(1) << (uint(bt) % 32)
	goto ah
t:
	if uint32(bC) < 2 {
		goto j
	}
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+9)) = uint16(bD)
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(z)+11)) = uint8(bD)
	gK = *(*int64)(unsafe.Add(a, uint32(aA+bB*12)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = gK
	goto an
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(aA+ad*12)))
	if dc == ay {
		bB = ad
		bC = az
		goto t
	}
	goto aj
al:
	dd = *(*int32)(unsafe.Add(a, uint32(aA+ae*12)))
	if dd == ay {
		bB = ae
		bC = aC
		goto t
	}
	goto am
aM:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8603900
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(bE)+376))
	dh = *(*int32)(unsafe.Add(a, uint32(bE)+372))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aD = Fn3241(m, dg, l0, dh+8, di, l2)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto aN
	}
aO:
	cu = base.B2i32(aD != 0)
	goto aC
aN:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(aD) | -498216206336
	goto aO
aP:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	fy = *(*int32)(unsafe.Add(a, uint32(fx+56)))
	U = fy + 848
	fz = m.G0
	E = fz - 16
	m.G0 = E
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	if t == a0 {
		goto h
	}
	al = t & -1048576
	fA = *(*int32)(unsafe.Add(a, uint32(al)))
	if fA != 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(al)+32))
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	if fB == 0 {
		goto h
	}
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(fC)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto h
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	if fD == 1 {
		goto aQ
	}
aR:
	fI = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, fI, t, fK)
	a = m.M
	b = m.StepsLeft
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a2
	if a2 == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2&-1048576)))
	if a3 == 0 {
		goto u
	}
	if t != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = U
	m.StepsLeft = b - 1
	Fn1422(m, a3, a3+128, E+8, 20)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = E + 16
	a4 = a0
	goto s
ap:
	ci = aE
aU:
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6985(m, c+24, ci, l0, e1)
	a = m.M
	b = m.StepsLeft
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if e2 == 0 {
		goto aM
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = int32(uint32(e3) >> 8)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	cj = int32(uint32(e5)>>6) & 31
	if uint32(aV) < uint32(cj) {
		goto aV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ck = e6 + (aV-cj)<<3
aW:
	gL = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gL
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cl = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + cl
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cm = 16
	e9 = m.G0
	f = e9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 12
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e8+72)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+56)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+844))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = fd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 48
	fe = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + cl
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ff
	m.StepsLeft = b - 1
	cn = Fn5893(m, l0, f+28, f+cm, 5, f+4)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(C)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	co = int32(uint32(fh)>>6) & 31
	if uint32(s) < uint32(co) {
		goto aX
	}
	fi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cp = fi + (s-co)<<3
aY:
	bd = *(*int64)(unsafe.Add(a, uint32(c+cm)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = bd
	if uint64(bd) < 18446743571198377984 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bd)&-1048576)))
	if k == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if cq != C {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(s) < uint32(D) {
		goto aZ
	}
	fk = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cs = fk + D
	if uint32(cs) < uint32(s) {
		goto n
	}
	aX = s + 1
	aY = cs
a0:
	if uint32(s) < uint32(D) {
		goto a1
	}
	aZ = D
a2:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aZ
	if uint32(aX) < uint32(aY) {
		goto a3
	}
	ct = aX
a4:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = ct - aZ
c:
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	m.G0 = f + 32
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	a4 = cn
	goto s
aq:
	aG = 0
	dr = 8637760
	ds = m.G0
	i = ds - 32
	m.G0 = i
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dt
	bJ = *(*int32)(unsafe.Add(a, _consts[97]))
	if bJ == aG {
		goto a5
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	dB = Fn5881(m, l0, 25515568, dy, bJ, dA, dz)
	a = m.M
	b = m.StepsLeft
	aH = dB
a6:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aH
	if aH != 0 {
		goto v
	}
	o = 0
w:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	m.G0 = i + 32
	bO = 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + bO
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + bO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dE
	if o == 0 {
		aK = ab
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = y
	if y == 1 {
		goto a7
	}
	m.StepsLeft = b - 1
	ah = Fn1061(m, y<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ah
	if ah == 0 {
		goto a8
	}
	if y <= 0 {
		goto o
	}
	bP = y & 7
	if bP == 0 {
		goto a9
	}
	aI = ah
	bQ = bP
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = o
	bR = aI + 4
	bS = bQ - 1
	if bS != 0 {
		aI = bR
		bQ = bS
		goto ba
	}
	bT = y & -8
	bU = bR
bb:
	if uint32(y) < 8 {
		goto o
	}
	p = bU
	bV = bT + 8
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p+28))) = o
	*(*int32)(unsafe.Add(a, uint32(p+24))) = o
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int32)(unsafe.Add(a, uint32(p+16))) = o
	*(*int32)(unsafe.Add(a, uint32(p+12))) = o
	aJ = 8
	*(*int32)(unsafe.Add(a, uint32(p+aJ))) = o
	*(*int32)(unsafe.Add(a, uint32(p+4))) = o
	bW = bV - aJ
	if aJ < bW {
		p = p + 32
		bV = bW
		goto bc
	}
o:
	m.StepsLeft = b - 1
	dF = Fn3239(m, l0, dn, bG, d+36)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dF != 0 {
		goto bd
	}
	bX = 0
be:
	aK = bX
x:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	aL = aK
	goto ar
v:
	bL = 0
	m.StepsLeft = b - 1
	x = Fn3237(m, l0, aG, 1, i+20)
	a = m.M
	b = m.StepsLeft
	if x == bL {
		o = bL
		goto w
	}
	bM = 0
	cU = base.I64_extend_i32_u(bM)
	*(*int64)(unsafe.Add(a, uint32(x+16))) = cU | -541165879296
	if base.B2i32(cU&96 == 0) == bM {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(1508))
	m.StepsLeft = b - 1
	Fn1206(m, x, 1, i+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(x+32))) = 0
bg:
	bN = *(*int32)(unsafe.Add(a, _consts[99]))
	if bN != 0 {
		goto bh
	}
bi:
	o = x
	goto w
a5:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+72))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+56)))
	bK = *(*int32)(unsafe.Add(a, uint32(dw+904)))
	if bK == 0 {
		m.StepsLeft = b - 1
		dx = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		aH = dx
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bK
	goto v
bf:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(x+32))) = cV
	cW = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	if cW == cV {
		goto bj
	}
	cX = cW | -498216206336
bk:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cX
	m.StepsLeft = b - 1
	Fn1206(m, x, 1, i+24)
	a = m.M
	b = m.StepsLeft
	goto bg
bj:
	cX = -532575944704
	goto bk
bh:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(bN) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, x, 3, i+24)
	a = m.M
	b = m.StepsLeft
	goto bi
a8:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = ab
	goto x
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o
	goto o
a9:
	bT = y
	bU = ah
	goto bb
bd:
	bX = dG
	goto be
as:
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 0
	goto av
bl:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	ek = *(*int32)(unsafe.Add(a, uint32(ej+56)))
	S = ek + 848
	el = m.G0
	B = el - 16
	m.G0 = B
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if r == 0 {
		goto i
	}
	ak = r & -1048576
	em = *(*int32)(unsafe.Add(a, uint32(ak)))
	if em != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)+8))))
	if en == 0 {
		goto i
	}
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(eo)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto i
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	if ep == 1 {
		goto bm
	}
bn:
	eu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, eu, r, ew)
	a = m.M
	b = m.StepsLeft
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)))
	if aU == 0 {
		goto y
	}
	if r != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	m.StepsLeft = b - 1
	Fn1422(m, aU, aU+128, B+8, 20)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = B + 16
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1256)))
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1256)) = uint8(eB)
	eC = m.G0
	ce = 32
	j = eC - ce
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l0 + 12
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+56)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+836))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = eH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 20
	*(*int32)(unsafe.Add(a, uint32(j))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = -523986010112
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = eI
	cf = c + ce
	cg = j + 28
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if eL == 25511608 {
		goto bq
	}
br:
	eR = *(*int32)(unsafe.Add(a, uint32(cf)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+40)))
	if eS&32 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619561
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b2
	dL = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	aM = c + 8
	dM = m.G0
	w = dM - 16
	m.G0 = w
	aN = *(*int32)(unsafe.Add(a, _consts[97]))
	if aN == b2 {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+56)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	if aN != dQ {
		goto A
	}
	m.StepsLeft = b - 1
	dR = Fn5435(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	ai = dR
bs:
	m.G0 = w + 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai
	if ai != 0 {
		goto bl
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = dY
	cd = dZ
	goto ax
bt:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if b3 == 45 {
		goto bu
	}
	P = b3
bv:
	if base.B2i32(28 <= uint32(P))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(P)%32))&1 == 0) != 0 {
		goto bt
	}
	b4 = 0
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dT = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[100])))
	m.StepsLeft = b - 1
	b5 = Fn5881(m, l0, 25377512, dS, aN, dT, b4)
	a = m.M
	b = m.StepsLeft
	b6 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b5
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b7
	if b5 != 0 {
		goto bw
	}
	b9 = b4
	ca = b7
	cb = b6
bx:
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	ai = b9
	goto bs
bu:
	P = 2
	goto bv
bw:
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	b8 = 0
	m.StepsLeft = b - 1
	dV = Fn1633(m, l0, P, base.B2i32(dU != b8), w+12, b8)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = dV
	ca = dX
	cb = dW
	goto bx
ay:
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+68))
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea+172)))
	if d9 != eb {
		goto g
	}
	goto az
r:
	if q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if R == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Q
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(R)+273)))
	if eg != 1 {
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(R)+156))
	if Q == eh {
		goto by
	}
	m.StepsLeft = b - 1
	Fn1413(m, R+128, A+12)
	a = m.M
	b = m.StepsLeft
	goto d
aA:
	ef = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if ef != 0 {
		goto d
	}
	goto aB
by:
	*(*int32)(unsafe.Add(a, uint32(R)+156)) = 0
	goto d
bm:
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+68))
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es+172)))
	if er != et {
		goto i
	}
	goto bn
y:
	if r == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if ey != 1 {
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(T)+156))
	if S == ez {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1413(m, T+128, B+12)
	a = m.M
	b = m.StepsLeft
	goto f
bo:
	ex = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if ex != 0 {
		goto f
	}
	goto bp
bz:
	*(*int32)(unsafe.Add(a, uint32(T)+156)) = 0
	goto f
z:
	m.StepsLeft = b - 1
	eT = Fn5159(m, l0, cf, cg, j+8)
	a = m.M
	b = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	eV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	m.G0 = j + 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+1256)) = uint8(eA)
	eY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if eT == 0 {
		goto aP
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ci = e0
	goto aU
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(ch+16)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+6)))
	if eQ&2 != 0 {
		goto z
	}
	goto br
aV:
	ck = aW + aV<<3 + 16
	goto aW
bA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cp = C + s<<3 + 16
	goto aY
n:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if fl != 1 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if fm != 0 {
		goto c
	}
	if cq != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = C
	fo = *(*int32)(unsafe.Add(a, uint32(k)+172))
	fp = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(fo) < uint32(fp) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto c
aZ:
	cr = s + 1
	if uint32(cr) < uint32(D) {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(k)+196))
	aX = cr
	aY = fj + D
	goto a0
a1:
	aZ = s
	goto a2
a3:
	ct = aY
	goto a4
bB:
	m.StepsLeft = b - 1
	fn = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		goto bA
	}
	goto bC
aQ:
	fE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+68))
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG+172)))
	if fF != fH {
		goto h
	}
	goto aR
u:
	if t == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if V == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+273)))
	if fM != 1 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(V)+156))
	if U == fN {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1413(m, V+128, E+12)
	a = m.M
	b = m.StepsLeft
	goto e
aS:
	fL = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if fL != 0 {
		goto e
	}
	goto aT
bD:
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = 0
	goto e
J:
	cJ = cz
	cK = cy
	cL = 0
	goto S
bE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cE = F + u<<3 + 16
	goto L
k:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if ga != 1 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if gb != 0 {
		goto a
	}
	if cF != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = F
	gd = *(*int32)(unsafe.Add(a, uint32(l)+172))
	ge = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(gd) < uint32(ge) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	cG = u + 1
	if uint32(cG) < uint32(G) {
		goto k
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	a7 = cG
	a8 = f8 + G
	goto N
O:
	a9 = u
	goto P
Q:
	cI = a8
	goto R
bF:
	m.StepsLeft = b - 1
	gc = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto bE
	}
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cP = H + v<<3 + 16
	goto V
m:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if gB != 1 {
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if gC != 0 {
		goto b
	}
	if cQ != 0 {
		goto bI
	}
B:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = H
	gE = *(*int32)(unsafe.Add(a, uint32(n)+172))
	gF = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(gE) < uint32(gF) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	cR = v + 1
	if uint32(cR) < uint32(I) {
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(n)+196))
	ba = cR
	bb = gz + I
	goto X
Y:
	bc = v
	goto Z
aa:
	cT = bb
	goto ab
bI:
	m.StepsLeft = b - 1
	gD = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if gD == 0 {
		goto bH
	}
	goto B
	goto B
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, t, e, u, v, w, x, h, ag, ah, ai, aj, ak, n int32
	var y, al, o, z, A, B, am, an, ao, p, C, D, E, i, F, d int32
	var f, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, j, k, l, Y, ap, Z, aq, ar, as, q, aa, at, g, r int32
	var au, av, aw, ab, ac, ad, s int32
	ae = m.G0
	c = ae - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l2)+308))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == e {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 1
	v = l1 & 255
	if v == u {
		goto h
	}
	w = e
	x = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(h)
	m.StepsLeft = b - 1
	ag = Fn7057(m, l0, h, h, l2, c+36)
	a = m.M
	b = m.StepsLeft
	if ag == h {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if ah == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am + (an - ao)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if C == D {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == i {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + 1
	if F != v {
		w = i
		x = F
		goto i
	}
	d = i
	f = E
k:
	if f == d+1 {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	H = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	I = G & 255
	J = 0
	if J <= G {
		goto l
	}
	if f == H {
		goto a
	}
	K = I & 127
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	N = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = L & 255
	if 0 <= L {
		goto m
	}
	if f == N {
		goto a
	}
	P = O<<7&16256 | K
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	R = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	S = Q & 255
	if 0 <= Q {
		goto n
	}
	if f == R {
		goto a
	}
	T = S<<14&2080768 | P
	U = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	V = d + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	W = U & 255
	if 0 <= U {
		goto o
	}
	if f == V {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 6
	if 15 < uint32(X) {
		goto a
	}
	Y = W<<21&266338304 | X<<28 | T
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ap != 0 {
		goto q
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = aq + ar - as
	aa = Y + q
	if uint32(aa) < uint32(q) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	s = Z
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 0
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+308)) = af
	s = 1
	goto f
h:
	d = e
	f = t
	goto k
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8471872
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj + ak - ai
	n = 16
	y = c + n
	al = m.G0
	o = al - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	m.StepsLeft = b - 1
	z = Fn5133(m, 8452102, y)
	a = m.M
	b = m.StepsLeft
	m.G0 = o + n
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if B == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	at = m.G0
	g = at - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	m.StepsLeft = b - 1
	r = Fn5133(m, 8471781, c)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto r
	}
s:
	m.G0 = g + 16
	goto b
c:
	Y = int32(int64(k<<(uint(j)%32)) | int64(l))
	goto p
l:
	j = 0
	k = I
	l = J
	goto c
m:
	j = 7
	k = O
	l = K
	goto c
n:
	j = 14
	k = S
	l = P
	goto c
o:
	j = 21
	k = W
	l = T
	goto c
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = av + aw - au
	m.StepsLeft = b - 1
	ab = Fn5132(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	if ad == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aS, j, aT, aU, aV, g, aW, d, c, aX, aY, T, A, U, V int32
	var W, X, B, Y, Z, aa, C, ab, ac, ad, D, ae, af, E, q, r int32
	var s, t, h, f, u, ag, aZ, ah, F, ai, a0, aj, v, a1, a2, l int32
	var k, a3, ak, al, a4, am, n, o, an, G, ao, ap, w, x, aq, ar int32
	var as, at, H, au, av, aw, I, y, ax, ay, az, aA, aB, aC, p, a5 int32
	var aD, a6, J, a7, a8, aE, K, L, N, aF, aG, aH, O, aI, P, aJ int32
	var aK, a9, ba, bb, bc, Q, aL, aM, bd, be, aN, bf, e, bg, bh, R int32
	var bi, aO, S, aP, aQ, aR, i int32
	var bj, bk, bl, bm int64
	z = 0
	aS = m.G0
	j = aS - 16
	m.G0 = j
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+308))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aV = Fn7056(m, l0, z, l3, l4, 8477788)
	a = m.M
	b = m.StepsLeft
	if aV == z {
		i = z
		goto b
	}
	g = l3 + 304
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if aW != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(l3)+308)) = aT
p:
	i = 1
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return i
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8471841
	*(*int32)(unsafe.Add(a, uint32(j))) = bh + e - bg
	R = 0
	bi = m.G0
	aO = 16
	S = bi - aO
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	m.StepsLeft = b - 1
	aP = Fn5133(m, 8452102, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + aO
	if aP == 0 {
		i = R
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if aR == 0 {
		i = R
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	i = R
	goto b
e:
	e = c
	goto a
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(d-h) < uint32(f) {
		e = h
		goto a
	}
	if 15 < uint32(f) {
		goto t
	}
	if f == 0 {
		v = h
		goto g
	}
	u = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = u + h
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if aZ < 0 {
		goto v
	}
	ah = u + 1
	if f != ah {
		u = ah
		goto u
	}
	v = h
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = a1 + v - a2
	k = l + f
	if uint32(k) < uint32(l) {
		goto s
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if a3 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ak) < uint32(k) {
		e = v
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+308))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+312))
	if al == a4 {
		goto w
	}
	aD = al
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+304))
	J = a6 + aD<<4
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(l) | base.I64_extend_i32_u(k)<<32
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+308))
	*(*int32)(unsafe.Add(a, uint32(l3)+308)) = a7 + 1
	if l1 == 0 {
		goto y
	}
	if l2 != k-l {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = 0
	if l2 == K {
		P = K
		goto i
	}
	L = aE
	N = l1
	aF = l2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aG == aH {
		goto A
	}
	P = aG - aH
i:
	if P != 0 {
		goto h
	}
	aJ = l2
	aK = aE
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ + aK
	goto p
c:
	h = r
	f = int32(int64(s<<(uint(q)%32)) | int64(t))
	goto f
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == c {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(d-c) < uint32(aX-aY) {
		goto e
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	A = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	U = T & 255
	V = 0
	if V <= T {
		goto C
	}
	if A == d {
		goto D
	}
	W = U & 127
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	B = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	Y = X & 255
	if 0 <= X {
		goto E
	}
	if B == d {
		goto F
	}
	Z = Y<<7&16256 | W
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	C = c + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	ab = aa & 255
	if 0 <= aa {
		goto G
	}
	if C == d {
		goto H
	}
	ac = ab<<14&2080768 | Z
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	D = c + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	ae = ad & 255
	if 0 <= ad {
		goto I
	}
	if D == d {
		goto J
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = c + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	if 15 < uint32(af) {
		e = E
		goto a
	}
	h = E
	f = ae<<21&266338304 | af<<28 | ac
	goto f
C:
	q = 0
	r = A
	s = U
	t = V
	goto c
D:
	e = d
	goto a
E:
	q = 7
	r = B
	s = Y
	t = W
	goto c
F:
	e = d
	goto a
G:
	q = 14
	r = C
	s = ab
	t = Z
	goto c
H:
	e = d
	goto a
I:
	q = 21
	r = D
	s = ae
	t = ac
	goto c
J:
	e = d
	goto a
j:
	m.StepsLeft = b - 1
	a0 = Fn314(m, ai, F)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != a0 {
		e = aj
		goto a
	}
	v = aj
	goto g
t:
	F = f
	ai = h
	goto j
v:
	F = f - u
	ai = ag
	goto j
w:
	am = 0
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 16 {
		goto K
	}
	an = 0
	m.StepsLeft = b - 1
	G = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if G == an {
		p = an
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ao != 0 {
		goto L
	}
M:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	p = as
d:
	if p == 0 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+308))
	aD = a5
	goto x
k:
	p = aC
	goto d
l:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aC = 1
	goto k
O:
	H = 1
	au = 0
	av = o << 5
	aw = o<<(uint(H)%32) | base.B2i32(15 < uint32(H<<(uint(au-base.I32_clz(av-H))%32)-av))
	m.StepsLeft = b - 1
	I = Fn1061(m, aw<<4)
	a = m.M
	b = m.StepsLeft
	if I == au {
		aC = am
		goto k
	}
	y = am
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = y + I
	ay = y + n
	bl = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = bm
	az = y + 16
	if uint32(n+az) < uint32(n+o<<4) {
		y = az
		goto P
	}
	aA = I
	aB = aw
	goto l
Q:
	m.StepsLeft = b - 1
	at = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		aA = at
		aB = 1
		goto l
	}
	p = 0
	goto d
K:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o == 0 {
		goto Q
	}
	if uint32(o) < 67108864 {
		goto O
	}
	p = 0
	goto d
L:
	ap = 16
	w = ap
	x = G
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bk
	aq = 16
	ar = w + aq
	if uint32(ar) < uint32(ao<<4+ap) {
		w = ar
		x = x + aq
		goto R
	}
	goto M
N:
	i = 0
	goto b
h:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if a9 == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba + (bb - bc)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
	if aL == aM {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
m:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if bd != 0 {
		goto S
	}
T:
	aN = 0
	m.StepsLeft = b - 1
	bf = Fn7056(m, l0, aN, l3, l4, 8477788)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto n
	}
	i = aN
	goto b
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = k - l
	aK = a8
	goto B
A:
	O = 1
	aI = aF - O
	if aI != 0 {
		L = L + O
		N = N + O
		aF = aI
		goto z
	}
	P = K
	goto i
S:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(be)
	goto T
}
func Fn7138(m *base.Module, l0 int32) {
	var k uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dl, c, dm, dn, a5, a6, a7, J, a8, do, a9, dp, d, q, r, ba int32
	var K, ae, bb, dq, dr, bc, s, bd, L, af, be, ds, ag, bf, dt, du int32
	var N, O, t, ah, P, u, v, bg, Q, ai, bh, dv, dw, bi, w, bj int32
	var R, aj, bk, dx, ak, bl, dy, dz, dA, al, l, am, x, bm, bn, y int32
	var an, ao, S, dB, dC, T, U, dD, dE, bo, bp, bq, dF, br, bs, dG int32
	var bt, dH, dI, dJ, bu, bv, dK, bw, i, ap, V, bx, dL, by, bz, W int32
	var dM, bA, bB, bC, bD, aq, ar, as, at, au, dN, av, X, dO, aw, ax int32
	var dP, bE, ay, bF, dQ, dR, dS, dT, bG, dU, bH, bI, dV, bJ, bK, bL int32
	var dW, bM, bN, j, az, Y, bO, dX, bP, bQ, Z, dY, bR, bS, bT, bU int32
	var aA, aB, aC, aD, aE, dZ, aF, aa, d0, aG, aH, d1, bV, aI, bW, d2 int32
	var d3, d4, d5, bX, d6, bY, bZ, aJ, b0, ab, d7, d8, d9, b1, ea, aK int32
	var b2, eb, ec, z, aL, ed, aM, aN, ee, b3, b4, ef, b5, b6, b7, b8 int32
	var b9, aO, ca, aP, g, cb, cc, cd, ce, eg, aQ, cf, cg, ch, eh, aR int32
	var aS, ci, ac, f, cj, ck, cl, cm, cn, co, ei, aT, cp, cq, cr, ej int32
	var aU, cs, ct, ek, e, el, A, em, B, cu, cv, cw, en, cx, eo, ep int32
	var eq, er, C, D, cy, cz, cA, es, cB, et, eu, ev, ew, E, F, cC int32
	var cD, cE, ex, cF, ey, ez, eA, n, cG, o, cH, p, cI, G, aV, cJ int32
	var cK, cL, cM, cN, cO, eB, h, aW, cP, aX, cQ, eC, aY, aZ, cR, ad int32
	var cS, cT, cU, cV, eD, a0, H, a1, cW, cX, cY, cZ, c0, c1, eE, c2 int32
	var c3, c4, c5, c6, a2, c7, eF, eG, I, c8, eH, eI, eJ, eK, c9, eL int32
	var da, db, eM, eN, dc, eO, eP, dd, eQ, eR, eS, eT, a3, eU, eV, de int32
	var eW, df, eX, dg, dh, eY, eZ, di, e0, e1, dj, e2, e3, e4, e5, a4 int32
	var e6, e7, dk, e8 int32
	_, _, _, _, _, _, _, _, _ = dO, d0, d9, ef, eK, eU, eW, e6, e8
	dl = m.G0
	c = dl - 32
	m.G0 = c
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3880)))
	if dm != 1 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+3884))
	if dn == 0 {
		goto a
	}
	a5 = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	a6 = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	m.StepsLeft = b - 1
	a7 = Fn1044(m, a5)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		c9 = a7
		goto j
	}
	J = l0 + 3888
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < 5 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eX = m.G1
	dg = 40
	*(*int32)(unsafe.Add(a, uint32(eX+dg))) = df
	dh = 8530192
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+dg)))
	m.StepsLeft = b - 1
	di = Fn927(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, _consts[75]))
	if e0 < 0 {
		goto z
	}
	m.StepsLeft = b - 1
	e1 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dj = e1
A:
	e2 = *(*int32)(unsafe.Add(a, _consts[76]))
	e3 = *(*int32)(unsafe.Add(a, _consts[77]))
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if e4 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	e5 = Fn1018(m, dh)
	a = m.M
	b = m.StepsLeft
	a4 = 25925896
	m.StepsLeft = b - 1
	e6 = Fn985(m, dh, e5, 1, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a4)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	e7 = Fn1018(m, di)
	a = m.M
	b = m.StepsLeft
	dk = 25925896
	m.StepsLeft = b - 1
	e8 = Fn985(m, di, e7, 1, dk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = e3
	*(*int32)(unsafe.Add(a, _consts[76])) = e2
	if base.B2i32(dj == 0) == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eL = m.G1
	da = 40
	*(*int32)(unsafe.Add(a, uint32(eL+da))) = c9
	db = 8530256
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM+da)))
	m.StepsLeft = b - 1
	dc = Fn927(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, _consts[75]))
	if eO < 0 {
		goto E
	}
	m.StepsLeft = b - 1
	eP = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dd = eP
F:
	eQ = *(*int32)(unsafe.Add(a, _consts[76]))
	eR = *(*int32)(unsafe.Add(a, _consts[77]))
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if eS == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	eT = Fn1018(m, db)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	eU = Fn985(m, db, eT, 1, a3)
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
G:
	m.StepsLeft = b - 1
	eV = Fn1018(m, dc)
	a = m.M
	b = m.StepsLeft
	de = 25925896
	m.StepsLeft = b - 1
	eW = Fn985(m, dc, eV, 1, de)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = eR
	*(*int32)(unsafe.Add(a, _consts[76])) = eQ
	if base.B2i32(dd == 0) == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bI == 0 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dV != 0 {
		goto b
	}
	bJ = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	bK = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bK
	m.StepsLeft = b - 1
	bL = Fn1044(m, bJ)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		c9 = bL
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+3904))
	*(*int32)(unsafe.Add(a, uint32(l0)+3904)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dW
	if bN != 0 {
		goto L
	}
M:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = Y & 128
	dX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bP = Y & 15
	if bP == az {
		aB = az
		aC = az
		goto c
	}
	bQ = m.G1
	Z = bQ + 52
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dY != bR&1073741823 {
		aG = 63
		goto d
	}
	if Y&3 != 1 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bS == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bS - 1
	aH = 0
N:
	if aH != 0 {
		df = aH
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d1 != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bY == bK {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+3968))
	if bZ != 4 {
		goto Q
	}
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+3956))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+3960))
	if b0 != 0 {
		goto S
	}
	aK = aJ
T:
	if aK != 2288 {
		goto U
	}
V:
	b2 = l0 + 3908
	eb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if eb == 0 {
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ec == 0 {
		goto e
	}
	z = l0 + 3920
W:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	ed = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(aL), base.Ui32(aL|-2147483648)))
	if aL != ed {
		goto W
	}
	aM = l0 + 3916
X:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	ee = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(aN), base.Ui32(aN+1)))
	if aN != ee {
		goto X
	}
	b3 = 2147483647
	b4 = 0
	ef = base.AtomicNotify(m, aM, b4, b3)
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b5&b3 == b4 {
		goto e
	}
	b6 = b5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, z, 0, b6)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b7&2147483647 != 0 {
		b6 = b7
		goto Y
	}
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+3904))
	*(*int32)(unsafe.Add(a, uint32(l0)+3904)) = 0
	if b8 != 0 {
		goto Z
	}
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+3888))
	if b9 != 4 {
		goto ab
	}
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+3460))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+3464))
	if ca != 0 {
		goto ad
	}
	aR = aO
ae:
	if l0+3472 != aR {
		goto af
	}
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+2968))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2972))
	if ci != 0 {
		goto ah
	}
	aU = aS
ai:
	if l0+2980 != aU {
		goto aj
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+2956))
	if cs != 4 {
		goto al
	}
am:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+2944))
	if ct != 8 {
		goto an
	}
ao:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2920)))
	if ek != 0 {
		goto J
	}
	e = l0 + 984
	el = m.G0
	A = el - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if em != 0 {
		goto m
	}
ap:
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if er != 0 {
		goto aq
	}
ar:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ew != 0 {
		goto as
	}
at:
	m.G0 = A + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	*(*int32)(unsafe.Add(a, uint32(l0)+1000)) = 0
	if n != 0 {
		goto au
	}
av:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
	if o != 0 {
		goto aw
	}
ax:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if p != 0 {
		goto ay
	}
az:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+980))
	*(*int32)(unsafe.Add(a, uint32(l0)+980)) = 0
	if G != 0 {
		goto aA
	}
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	*(*int32)(unsafe.Add(a, uint32(l0)+976)) = 0
	if cO != 0 {
		goto aC
	}
aD:
	h = l0 + 108
	aW = *(*int32)(unsafe.Add(a, uint32(h)+500))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+504))
	if cP != 0 {
		goto aE
	}
	aY = aW
aF:
	if l0+620 != aY {
		goto aG
	}
aH:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cR != 0 {
		goto aI
	}
	a0 = aZ
aJ:
	if l0+128 != a0 {
		goto aK
	}
aL:
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	if H != 0 {
		goto aM
	}
aN:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if c1 != 0 {
		goto aO
	}
aP:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if c2 != 8 {
		goto aQ
	}
aR:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c3 != 8 {
		goto aS
	}
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c4 != 8 {
		goto aU
	}
aV:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c5 != 1 {
		goto aW
	}
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c6 != 8 {
		goto aY
	}
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 == 0 {
		goto n
	}
	c7 = 1
	eF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a2))), base.Ui32(c7)))
	if eF != c7 {
		goto n
	}
	m.StepsLeft = b - 1
	eG = Fn7094(m, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto o
	}
	c8 = 1
	eH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+4)), base.Ui32(c8)))
	if eH != c8 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	bm = 2
	bn = (l + x<<(uint(bm)%32) - al) >> (uint(bm) % 32)
	y = x - bn
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if am|base.B2i32(bn == x) != 0 {
		goto p
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao != an {
		goto a0
	}
	if l == 4 {
		S = an
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	S = l
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB
	if y == 1 {
		goto p
	}
	T = S + y<<2 - 4
	U = S
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	*(*int32)(unsafe.Add(a, uint32(T))) = dD
	bo = 4
	bp = U + bo
	bq = T - bo
	if uint32(bp) < uint32(bq) {
		T = bq
		U = bp
		goto a2
	}
p:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+3892))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+3892)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+3900))
	*(*int32)(unsafe.Add(a, uint32(l0)+3900)) = br
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+3884))
	bt = dG - (dF + (r + v - (P + y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+3884)) = bt - bs
	if bt != bs {
		goto r
	}
a3:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = V & 128
	dL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = V & 15
	if by == ap {
		ar = ap
		as = ap
		goto g
	}
	bz = m.G1
	W = bz + 52
	dM = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dM != bA&1073741823 {
		aw = 63
		goto h
	}
	if V&3 != 1 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bB == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bB - 1
	ax = 0
a4:
	if ax != 0 {
		df = ax
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dP != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bH == a6 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	al = w
	l = u
	am = P
	x = v
	goto f
y:
	do = *(*int32)(unsafe.Add(a, _consts[82]))
	a9 = 2
	dp = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(a9)%32))+uint32(_consts[101])))
	d = do + dp
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = r << (uint(a9) % 32)
	K = q + ba
	if r == 0 {
		s = q
		goto u
	}
	ae = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = q + ae
	dq = *(*int32)(unsafe.Add(a, uint32(bb)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+20)))
	if dr == J {
		s = bb
		goto u
	}
	bc = ae + 4
	if ba != bc {
		ae = bc
		goto a7
	}
	N = K
	O = q
	t = r
i:
	ah = 2
	P = t - (O+t<<(uint(ah)%32)-N)>>(uint(ah)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = v << (uint(ah) % 32)
	Q = u + bg
	if v == 0 {
		w = u
		goto v
	}
	ai = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = u + ai
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+20)))
	if dw == J {
		w = bh
		goto v
	}
	bi = ai + 4
	if bg != bi {
		ai = bi
		goto a8
	}
	al = Q
	l = u
	am = P
	x = v
	goto f
u:
	if s == K {
		N = s
		O = q
		t = r
		goto i
	}
	bd = s + 4
	if K == bd {
		N = s
		O = q
		t = r
		goto i
	}
	L = s
	af = bd
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	ds = *(*int32)(unsafe.Add(a, uint32(be+20)))
	if J != ds {
		goto ba
	}
	ag = L
bb:
	bf = af + 4
	if bf != K {
		L = ag
		af = bf
		goto a9
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = ag
	O = dt
	t = du
	goto i
ba:
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	ag = L + 4
	goto bb
v:
	if w == Q {
		goto t
	}
	bj = w + 4
	if bj == Q {
		goto t
	}
	R = w
	aj = bj
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	dx = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	if J != dx {
		goto bd
	}
	ak = R
be:
	bl = aj + 4
	if bl != Q {
		R = ak
		aj = bl
		goto bc
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = ak
	l = dz
	am = dy
	x = dA
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	ak = R + 4
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	goto a1
a0:
	if l != 4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	S = an
	goto q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	dI = Fn1039(m, l0+3908, dH, 0)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto K
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+3892))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+3892)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+3900))
	*(*int32)(unsafe.Add(a, uint32(l0)+3900)) = bu
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+3884))
	bw = dK - dJ
	*(*int32)(unsafe.Add(a, uint32(l0)+3884)) = bw - bv
	if bw != bv {
		goto r
	}
	goto a3
h:
	ax = aw
	goto a4
g:
	at = i + 4
bg:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(at))), base.Ui32(au), base.Ui32(ar)))
	if au != dN {
		goto bg
	}
	av = 0
	if base.B2i32(by == av)|base.B2i32(bx == av) == av {
		goto bh
	}
bi:
	X = 0
	if base.B2i32(dL == X)&base.B2i32(X <= au) != 0 {
		aw = X
		goto h
	}
	dO = base.AtomicNotify(m, at, int32(0), int32(1))
	aw = X
	goto h
s:
	if bx != 0 {
		goto bj
	}
bk:
	bC = bA << 1 & (V << 29) >> 31 & 2147483647
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq
	if aq == bz+124 {
		ar = bC
		as = W
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aq-4))) = bD
	ar = bC
	as = W
	goto g
bj:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = i + 16
	goto bk
bh:
	*(*int32)(unsafe.Add(a, uint32(as)+80)) = 0
	goto bi
a5:
	bE = 0
	ay = bE
	bF = bE
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+ay)))
	dS = *(*int32)(unsafe.Add(a, _consts[82]))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+324))
	m.StepsLeft = b - 1
	m.T0[dT].(func(*base.Module, int32))(m, dR)
	a = m.M
	b = m.StepsLeft
	bG = bF + 1
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bG) < uint32(dU) {
		ay = ay + 4
		bF = bG
		goto bl
	}
	goto a6
L:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto M
d:
	aH = aG
	goto N
c:
	aD = j + 4
bm:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	dZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aD))), base.Ui32(aE), base.Ui32(aB)))
	if aE != dZ {
		goto bm
	}
	aF = 0
	if base.B2i32(bP == aF)|base.B2i32(bO == aF) == aF {
		goto bn
	}
bo:
	aa = 0
	if base.B2i32(dX == aa)&base.B2i32(aa <= aE) != 0 {
		aG = aa
		goto d
	}
	d0 = base.AtomicNotify(m, aD, int32(0), int32(1))
	aG = aa
	goto d
l:
	if bO != 0 {
		goto bp
	}
bq:
	bT = bR << 1 & (Y << 29) >> 31 & 2147483647
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aA
	if aA == bQ+124 {
		aB = bT
		aC = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aA-4))) = bU
	aB = bT
	aC = Z
	goto c
bp:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = j + 16
	goto bq
bn:
	*(*int32)(unsafe.Add(a, uint32(aC)+80)) = 0
	goto bo
O:
	bV = 0
	aI = bV
	bW = bV
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+aI)))
	d4 = *(*int32)(unsafe.Add(a, _consts[82]))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+324))
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32))(m, d3)
	a = m.M
	b = m.StepsLeft
	bX = bW + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bX) < uint32(d6) {
		aI = aI + 4
		bW = bX
		goto br
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	ab = aJ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	m.StepsLeft = b - 1
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	b1 = ab + 2288
	if uint32(b1) < uint32(aJ+b0*2288) {
		ab = b1
		goto bs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+3956))
	aK = ea
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto V
Z:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	aP = aO
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = aP + 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 25412780
	cb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cb != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cc != 12 {
		goto bw
	}
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ce
	if cd == ce {
		goto by
	}
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aQ)
	cf = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aQ
	if cf == aQ {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
w:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cg != 12 {
		goto bz
	}
bA:
	ch = aP + 44
	if uint32(ch) < uint32(aO+ca*44) {
		aP = ch
		goto bt
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+3460))
	aR = eh
	goto ae
bu:
	m.StepsLeft = b - 1
	Fn964(m, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 12
	goto bx
by:
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(eg)
	goto w
bz:
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
	goto bA
af:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	ac = aS
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = ac + 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 25412812
	cj = ac + 56
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	if ck != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25412780
	cl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cl != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cm != 12 {
		goto bG
	}
bH:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = co
	if cn == co {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aT)
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aT
	if cp == aT {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
x:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cq != 12 {
		goto bJ
	}
bK:
	cr = ac + 60
	if uint32(cr) < uint32(aS+ci*60) {
		ac = cr
		goto bB
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+2968))
	aU = ej
	goto ai
bC:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn964(m, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 12
	goto bH
bI:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ei)
	goto x
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	goto bK
aj:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto ao
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cw != 0 {
		goto bL
	}
	cx = cv
bM:
	if cx == 0 {
		goto bN
	}
bO:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = eo + (B - ep)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, B)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eq != 0 {
		goto m
	}
	goto ap
bL:
	m.StepsLeft = b - 1
	Fn2133(m, cw)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = en
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto bO
aq:
	C = l0 + 992
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cA != 0 {
		goto bQ
	}
	cB = cz
bR:
	if cB == 0 {
		goto bS
	}
bT:
	et = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = et + (D - eu)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, D)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ev != 0 {
		goto bP
	}
	goto ar
bQ:
	m.StepsLeft = b - 1
	Fn2133(m, cA)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(C)))
	cB = es
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto bT
as:
	E = l0 + 1000
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cC
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cE != 0 {
		goto bV
	}
	cF = cD
bW:
	if cF == 0 {
		goto bX
	}
bY:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ey + (F - ez)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, F)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eA != 0 {
		goto bU
	}
	goto at
bV:
	m.StepsLeft = b - 1
	Fn2133(m, cE)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	cF = ex
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto bY
au:
	if n != 0 {
		goto bZ
	}
b0:
	goto av
bZ:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 16
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if cG != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn2133(m, cG)
	a = m.M
	b = m.StepsLeft
	goto b2
aw:
	if o != 0 {
		goto b3
	}
b4:
	goto ax
b3:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 16
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if cH != 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2133(m, cH)
	a = m.M
	b = m.StepsLeft
	goto b6
ay:
	if p != 0 {
		goto b7
	}
b8:
	goto az
b7:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 16
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if cI != 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2133(m, cI)
	a = m.M
	b = m.StepsLeft
	goto ca
aA:
	aV = 4532
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = aV + G
	cK = *(*int32)(unsafe.Add(a, uint32(cJ-16)))
	if cJ-4 != cK {
		goto cc
	}
cd:
	cL = aV - 44
	if cL != 0 {
		aV = cL
		goto cb
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cM != 8 {
		goto ce
	}
cf:
	cN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cN != 8 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto aB
cc:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto ch
aC:
	m.StepsLeft = b - 1
	eB = Fn7092(m, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	aX = aW
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4367(m, aX+4)
	a = m.M
	b = m.StepsLeft
	cQ = aX + 44
	if uint32(cQ) < uint32(aW+cP*44) {
		aX = cQ
		goto ci
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+500))
	aY = eC
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	ad = aZ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = ad + 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = 25412812
	cT = ad + 56
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	if cU != 0 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	Fn4367(m, cS)
	a = m.M
	b = m.StepsLeft
	cV = ad + 60
	if uint32(cV) < uint32(aZ+cR*60) {
		ad = cV
		goto cj
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = eD
	goto aJ
ck:
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto cl
aK:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	a1 = 4532
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = a1 + H
	cX = *(*int32)(unsafe.Add(a, uint32(cW-16)))
	if cW-4 != cX {
		goto cn
	}
co:
	cY = a1 - 44
	if cY != 0 {
		a1 = cY
		goto cm
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cZ != 8 {
		goto cp
	}
cq:
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c0 != 8 {
		goto cr
	}
cs:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto aN
cn:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
	goto cs
aO:
	m.StepsLeft = b - 1
	eE = Fn7092(m, c1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto aZ
E:
	dd = 0
	goto F
H:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto I
z:
	dj = 0
	goto A
C:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn7196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, d, ab, ac, A, ad, B, ae, C, af, bj, bk, bl, ag, ah, ai int32
	var h, r, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, aj, by int32
	var c, bz, bA, bB, ak, al, D, bC, E, am, an, bD, bE, bF, bG, ao int32
	var ap, F, bH, s, aq, bI, G, ar, as, bJ, bK, bL, bM, at, au, H int32
	var bN, I, av, bO, J, aw, ax, bP, bQ, bR, bS, ay, az, aA, bT, aB int32
	var aC, bU, K, aD, L, bV, bW, bX, bY, bZ, b0, aE, aF, b1, aG, N int32
	var aH, b2, aI, e, aJ, b3, b4, b5, aK, i, aL, b6, b7, b8, b9, aM int32
	var ca, cb, cc, cd, aN, O, aO, aP, ce, cf, t, cg, aQ, P, aR, ch int32
	var ci, cj, ck, aS, cl, Q, cm, aT, f, cn, co, R, aU, cp, cq, cr int32
	var cs, ct, cu, aV, cv, cw, cx, cy, cz, aW, S, cA, T, U, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, aX, cK, cL, cM, j, aY, cN, cO, cP int32
	var cQ, aZ, cR, cS, cT, cU, a0, V, k, a1, cV, cW, cX, cY, a2, cZ int32
	var c0, c1, c2, a3, W, a4, a5, u, a6, c3, a7, v, l, a8, c4, c5 int32
	var c6, c7, a9, c8, c9, da, db, ba, X, bb, bc, bd, Y, g, dc, w int32
	var Z, x, dd, n, o, de, y, p, be, aa, bf, df, dg, q, z, dh int32
	var bg, di, dj int32
	var bh, dk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bo, br, bu, bx, bB, bG, bM, bS, bZ, ck, cn, cu, cD, cG, cJ
	bi = m.G0
	d = bi - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ac == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ad = ac << 2
	B = ad - 4
	ae = 12
	if B&ae != ae {
		goto k
	}
	ai = A
l:
	if uint32(B) < 12 {
		goto h
	}
	h = ai
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 8413418
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, r)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, l0, h+4, r)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, h+8, r)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, l0, h+12, r)
	a = m.M
	b = m.StepsLeft
	aj = h + 16
	if aj != ad+A {
		h = aj
		goto m
	}
h:
	bh = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if bh&-4294967296 == -523986010112 {
		goto c
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(by)
	c = base.I32_wrap_i64(bh)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+92, 8427800)
	a = m.M
	b = m.StepsLeft
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(c)+96))
	D = *(*int32)(unsafe.Add(a, uint32(al)+288))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bC != 0 {
		goto n
	}
	s = D
	aq = al
o:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if bI != 0 {
		goto p
	}
	I = s
	av = aq
q:
	bO = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if bO != 0 {
		goto r
	}
	aB = av
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aC != 0 {
		goto t
	}
	aG = aB
u:
	N = *(*int32)(unsafe.Add(a, uint32(aG)+288))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+144))
	if aH != 0 {
		goto v
	}
	t = N
w:
	cg = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if cg != 0 {
		goto x
	}
	aT = t
y:
	f = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if f != 0 {
		goto z
	}
A:
	co = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if co != 0 {
		goto B
	}
C:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cw == 0 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+292))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+152))
	if cz == 0 {
		goto i
	}
	aW = 0
	S = 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	T = cA + S
	U = 8424487
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, l0, T-8, U)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, l0, T-4, U)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, l0, T, U)
	a = m.M
	b = m.StepsLeft
	aX = aW + 1
	cK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+292))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+152))
	if uint32(aX) < uint32(cM) {
		aW = aX
		S = S + 28
		goto D
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j == 0 {
		goto d
	}
	aY = 1
	switch j&(j<<(uint(aY)%32)^-1)&3 - aY {
	case 0:
		goto d
	case 1:
		goto E
	case 2:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8501204)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cP != 0 {
		goto F
	}
	aZ = 0
G:
	V = aZ
H:
	if j == V {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k == 0 {
		goto e
	}
	a1 = 1
	switch k&(k<<(uint(a1)%32)^-1)&3 - a1 {
	case 0:
		goto e
	case 1:
		goto I
	case 2:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8496894)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cX != 0 {
		goto J
	}
	a2 = 0
K:
	W = a2
L:
	if k == W {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if a4 != 0 {
		goto M
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if Y == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if g != 0 {
		goto O
	}
	w = 0
P:
	Z = g + w<<2
	x = Z + w<<3
	if g == 0 {
		goto Q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(dd) {
		y = g
		p = Z
		goto f
	}
	n = g + 4
	o = w<<2 + g + 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(o) {
		y = n
		p = o
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(de) < 2 {
		n = n + 4
		o = o + 8
		goto R
	}
	y = n
	p = o
f:
	if p == x {
		goto j
	}
	be = y
	aa = p
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32, int32))(m, bf, l0)
	a = m.M
	b = m.StepsLeft
	q = aa + 8
	z = be + 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(q) {
		goto U
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(dh) < 2 {
		q = q + 8
		z = z + 4
		goto T
	}
U:
	if q != x {
		be = z
		aa = q
		goto S
	}
j:
	if f == 0 {
		goto c
	}
	bg = 1
	di = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(bg)))
	if di != bg {
		goto c
	}
	m.StepsLeft = b - 1
	dj = Fn7358(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	C = A
	af = 0 - (int32(uint32(B)>>2)+1)&3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l0, C, 8413418)
	a = m.M
	b = m.StepsLeft
	ag = C + 4
	ah = af + 1
	if ah != 0 {
		C = ag
		af = ah
		goto V
	}
	ai = ag
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[79])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = c + 188
	am = D
	an = ak
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)+332))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, l0, E+bD, 8408786)
	a = m.M
	b = m.StepsLeft
	ao = an + 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+96))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+288))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(ao) < uint32(bH) {
		E = E + 20
		am = F
		an = ao
		goto W
	}
	s = F
	aq = ap
	goto o
p:
	G = c + 176
	ar = s
	as = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+336))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, l0, G+bJ, 8408741)
	a = m.M
	b = m.StepsLeft
	at = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+96))
	H = *(*int32)(unsafe.Add(a, uint32(au)+288))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+184))
	if uint32(at) < uint32(bN) {
		G = G + 4
		ar = H
		as = at
		goto X
	}
	I = H
	av = au
	goto q
r:
	J = c + 176
	aw = I
	ax = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+344))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, l0, J+bP, 8425848)
	a = m.M
	b = m.StepsLeft
	ay = ax + 1
	az = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+288))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	if uint32(ay) < uint32(bT) {
		J = J + 20
		aw = aA
		ax = ay
		goto Y
	}
	aB = az
	goto s
t:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	K = bU
	aD = aC << 2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bV != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn7368(m, L, l0)
	a = m.M
	b = m.StepsLeft
ab:
	aE = 4
	aF = aD - aE
	if aF != 0 {
		K = K + aE
		aD = aF
		goto Z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aG = b1
	goto u
aa:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, l0, L+4, 8427782)
	a = m.M
	b = m.StepsLeft
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b0)
	goto ab
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+140))
	aI = aH * 72
	e = b2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int64)(unsafe.Add(a, uint32(e+48)))
	if 237 < uint64(dk&510) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 1 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+60))))
	if b3 == 1 {
		goto ad
	}
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	aK = c + 176 + b5
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i == 0 {
		goto a
	}
	aL = 1
	switch i&(i<<(uint(aL)%32)^-1)&3 - aL {
	case 0:
		goto a
	case 1:
		goto af
	case 2:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8483533)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b8 != 0 {
		goto ag
	}
	aM = 0
ah:
	O = aM
ai:
	if i == O {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
a:
	aO = 72
	aP = aI - aO
	if aP != 0 {
		aI = aP
		e = e + aO
		goto ac
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+288))
	t = cf
	goto w
ad:
	if aJ == 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+61))))
	if b4 != 0 {
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i & -4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8483533)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cc != 0 {
		goto aj
	}
	aN = 0
ak:
	O = aN
	goto ai
ag:
	aM = b9
	goto ah
aj:
	aN = cd | 2
	goto ak
x:
	aQ = 0
	P = c + 176
	aR = t
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+352))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, l0, P+ch, 8497009)
	a = m.M
	b = m.StepsLeft
	aS = aQ + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Q = *(*int32)(unsafe.Add(a, uint32(cl)+288))
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	if uint32(aS) < uint32(cm) {
		aQ = aS
		P = P + 4
		aR = Q
		goto al
	}
	aT = Q
	goto y
z:
	cn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(int32(1))))
	goto A
B:
	R = c + 184
	aU = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+288))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+340))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, l0, R+cr, 8508885)
	a = m.M
	b = m.StepsLeft
	aV = aU + 1
	cv = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(aV) < uint32(cv) {
		R = R + 36
		aU = aV
		goto am
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j & -4
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+24))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8501204)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cT != 0 {
		goto an
	}
	a0 = 0
ao:
	V = a0
	goto H
F:
	aZ = cQ
	goto G
an:
	a0 = cU | 2
	goto ao
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k & -4
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8496894)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c1 != 0 {
		goto ap
	}
	a3 = 0
aq:
	W = a3
	goto L
J:
	a2 = cY
	goto K
ap:
	a3 = c2 | 2
	goto aq
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	u = a5
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a6 != 0 {
		goto as
	}
at:
	bd = u + 12
	if bd != a5+a4*12 {
		u = bd
		goto ar
	}
	goto N
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a7 = a6 << 2
	v = c3
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	if l == 0 {
		goto g
	}
	a8 = 1
	switch l&(l<<(uint(a8)%32)^-1)&3 - a8 {
	case 0:
		goto g
	case 1:
		goto av
	case 2:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8413418)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c6 != 0 {
		goto aw
	}
	a9 = 0
ax:
	X = a9
ay:
	if l == X {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = X
g:
	bb = 4
	bc = a7 - bb
	if bc != 0 {
		a7 = bc
		v = v + bb
		goto au
	}
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l & -4
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+24))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8413418)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if da != 0 {
		goto az
	}
	ba = 0
aA:
	X = ba
	goto ay
aw:
	a9 = c7
	goto ax
az:
	ba = db | 2
	goto aA
O:
	w = int32(1) << (uint(32-dc) % 32)
	goto P
Q:
	y = 0
	p = Z
	goto f
}
func Fn7584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cQ, c, D, d, cR, aT, e, Q, E, cS, cT, cU, F, cV, cW int32
	var cX, aU, aV, R, cY, S, aW, aX, aY, T, cZ, aZ, a0, j, c0, v int32
	var a1, U, V, a2, a3, a4, W, a5, a6, X, c1, a7, a8, i, g, c2 int32
	var a9, c3, ba, c4, bb, c5, bc, c6, c7, c8, bd, c9, be, bf, Y, Z int32
	var aa, bg, ab, bh, ac, bi, ad, bj, ae, bk, af, bl, ag, bm, ah, bn int32
	var ai, w, aj, ak, al, am, an, bo, G, bp, bq, br, bs, bt, da, db int32
	var H, dc, x, ao, bu, I, bv, bw, bx, by, bz, dd, de, bA, df, dg int32
	var l, dh, ap, aq, ar, as, bB, bC, n, f, o, p, di, y, at, bD int32
	var dj, dk, dl, bE, z, au, av, aw, ax, ay, bF, J, bG, bH, bI, bJ int32
	var bK, dm, dn, K, do, q, az, aA, dp, dq, dr, ds, aB, A, r, k int32
	var B, bL, bM, aC, bN, bO, bP, bQ, bR, dt, bS, bT, du, bU, dv, aD int32
	var bV, dw, aE, L, s, bW, bX, bY, dx, dy, bZ, dz, dA, dB, b0, b1 int32
	var aF, aG, dC, b2, b3, b4, b5, N, b6, b7, aH, b8, dD, b9, ca, cb int32
	var h, cc, dE, dF, dG, dH, dI, dJ, dK, dL, cd, aI, ce, cf, cg, ch int32
	var ci, aJ, cj, dM, ck, cl, cm, aK, cn, dN, co, aL, cp, dO, dP, cq int32
	var cr, cs, ct, cu, cv, dQ, aM, dR, dS, cw, t, aN, cx, cy, aO, cz int32
	var cA, cB, cC, cD, dT, cE, cF, dU, cG, dV, aP, cH, aQ, cI, u, cJ int32
	var aR, cK, O, cL, cM, dW, aS, cN, P int32
	var cO, cP int64
	_, _, _ = dc, di, do
	C = 0
	cQ = m.G0
	c = cQ - 144
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(d-4) < 4294967294 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT&64 != 0 {
		goto r
	}
	e = cR
s:
	Q = aT & 1024
	if Q != 0 {
		goto t
	}
	if e != 0 {
		goto u
	}
	F = 2
v:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if 25 < uint32((cV-97)&65535) {
		goto f
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if 25 < uint32((cW-97)&65535) {
		goto f
	}
	if d == 2 {
		j = C
		goto g
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if uint32((cX-97)&65535) < 26 {
		j = C
		goto g
	}
f:
	if Q != 0 {
		goto w
	}
	if d == 0 {
		goto o
	}
	if e != 0 {
		goto x
	}
	aX = 2
y:
	aY = d << 1
	T = aX
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if 26 <= uint32((cZ&65503-65)&65535) {
		goto e
	}
	aZ = 2
	a0 = aY - aZ
	if a0 != 0 {
		aY = a0
		T = T + aZ
		goto z
	}
	j = 1
g:
	*(*int64)(unsafe.Add(a, uint32(c)+65)) = 0
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(c0)
	v = c + 65
	if Q != 0 {
		goto A
	}
	if d == 0 {
		goto i
	}
	if e != 0 {
		goto B
	}
	U = 2
C:
	V = 1
	a2 = d << (uint(V) % 32)
	a3 = a2 - 2
	a4 = c - -64
	W = U
	a5 = int32(uint32(a3)>>(uint(V)%32)) + V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	X = a4 + a6
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c1)
	a7 = W + 2
	a8 = a5 - a6
	if a8 != 0 {
		a4 = X
		W = a7
		a5 = a8
		goto D
	}
	if uint32(a3) < 14 {
		goto i
	}
	i = X
	g = a7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(c2)
	a9 = 2
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+a9))))
	*(*uint8)(unsafe.Add(a, uint32(i+a9))) = uint8(c3)
	ba = 4
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+ba))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(c4)
	bb = 6
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bb))))
	*(*uint8)(unsafe.Add(a, uint32(i+ba))) = uint8(c5)
	bc = 8
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bc))))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	*(*uint8)(unsafe.Add(a, uint32(i+bb))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(c8)
	bd = i + bc
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(c9)
	be = g + 16
	if be != U+a2 {
		i = bd
		g = be
		goto E
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(d)
	if j != 0 {
		Y = d
		Z = v
		goto j
	}
	ai = d
	w = v
	aj = 0
p:
	switch ai&255 - 2 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
k:
	l = c - -64
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch dh - 2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		k = 0
	}
c:
	if k|aj == 1 {
		goto J
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = dw
K:
	if aE != 0 {
		goto L
	}
	L = 5
M:
	if L&1 != 0 {
		P = 0
		goto l
	}
	if L != 0 {
		P = L
		goto l
	}
e:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cO
	cP = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cP
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cO
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = s
	bW = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bW
	bX = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bX
	bY = c - -64
	m.StepsLeft = b - 1
	dx = Fn7572(m, l0, l1, bY)
	a = m.M
	b = m.StepsLeft
	if dx == s {
		u = s
		goto h
	}
	m.StepsLeft = b - 1
	Fn2187(m, c+12, bY)
	a = m.M
	b = m.StepsLeft
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if dy&1 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn2195(m, c+61, c - -64)
	a = m.M
	b = m.StepsLeft
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	if dA != 0 {
		goto O
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	b0 = dB
P:
	if b0&255 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = s
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	if cJ != 0 {
		goto R
	}
S:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if cK != 0 {
		goto T
	}
	aS = aR
U:
	if aS != bX {
		goto V
	}
W:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cN == bW {
		P = u
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	P = u
l:
	m.G0 = c + 144
	m.StepsLeft = b
	return P
r:
	e = D + 8
	goto s
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if uint32((aa-65)&255) < 26 {
		goto X
	}
	bg = aa
Y:
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(bg)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+66)))
	if uint32((ab-65)&255) < 26 {
		goto Z
	}
	bh = ab
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(bh)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	if uint32((ac-65)&255) < 26 {
		goto ab
	}
	bi = ac
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(bi)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if uint32((ad-65)&255) < 26 {
		goto ad
	}
	bj = ad
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bj)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if uint32((ae-65)&255) < 26 {
		goto af
	}
	bk = ae
ag:
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(bk)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if uint32((af-65)&255) < 26 {
		goto ah
	}
	bl = af
ai:
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(bl)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+71)))
	if uint32((ag-65)&255) < 26 {
		goto aj
	}
	bm = ag
ak:
	*(*uint8)(unsafe.Add(a, uint32(c)+71)) = uint8(bm)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if uint32((ah-65)&255) < 26 {
		goto al
	}
	bn = ah
am:
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(bn)
	ai = Y
	w = Z
	aj = 1
	goto p
o:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(c)+65)) = 0
	Y = bf
	Z = c + 65
	goto j
t:
	if e != 0 {
		goto an
	}
	E = 1
ao:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 25 < uint32((cS-97)&255) {
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if 25 < uint32((cT-97)&255) {
		goto f
	}
	if d == 2 {
		j = C
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if 26 <= uint32((cU-97)&255) {
		goto f
	}
	j = C
	goto g
an:
	E = e
	goto ao
u:
	F = e
	goto v
w:
	if d == 0 {
		goto o
	}
	if e != 0 {
		goto ap
	}
	aU = 1
aq:
	aV = d
	R = aU
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 26 <= uint32((cY&223-65)&255) {
		goto e
	}
	S = 1
	aW = aV - S
	if aW != 0 {
		aV = aW
		R = R + S
		goto ar
	}
	j = S
	goto g
ap:
	aU = e
	goto aq
x:
	aX = e
	goto y
A:
	if d == 0 {
		goto i
	}
	if d != 0 {
		goto as
	}
at:
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(d)
	if j != 0 {
		Y = d
		Z = v
		goto j
	}
	ai = d
	w = v
	aj = 0
	goto p
as:
	if e != 0 {
		goto au
	}
	a1 = 1
av:
	base.MemoryCopy(m, v, a1, d)
	goto at
au:
	a1 = e
	goto av
B:
	U = e
	goto C
X:
	bg = aa + 32
	goto Y
Z:
	bh = ab + 32
	goto aa
ab:
	bi = ac + 32
	goto ac
ad:
	bj = ad + 32
	goto ae
af:
	bk = ae + 32
	goto ag
ah:
	bl = af + 32
	goto ai
aj:
	bm = ag + 32
	goto ak
al:
	bn = ah + 32
	goto am
F:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c)+65)))
	dg = int32(*(*uint16)(unsafe.Add(a, _consts[102])))
	if df == dg {
		goto e
	}
	goto k
G:
	ak = 6
	al = 25384432
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(uint32(ak) >> 1)
	an = al + am<<2
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	G = 8
	bp = 65535
	bq = (bo<<(uint(G)%32) | int32(uint32(bo)>>(uint(G)%32))) & bp
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c)+65)))
	bs = (br<<(uint(G)%32) | int32(uint32(br)>>(uint(G)%32))) & bp
	if bq != bs {
		goto ax
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(an+2))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c+67))))
	H = da - db
ay:
	dc = base.B2i32(H < 0)
	if H < 0 {
		goto az
	}
	x = al
aA:
	if H < 0 {
		goto aB
	}
	ao = am
aC:
	if ao != 0 {
		ak = ao
		al = x
		goto aw
	}
	if x == 25384456 {
		goto k
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+65)))
	I = 8
	bv = 65535
	bw = (bu<<(uint(I)%32) | int32(uint32(bu)>>(uint(I)%32))) & bv
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	by = (bx<<(uint(I)%32) | int32(uint32(bx)>>(uint(I)%32))) & bv
	if bw != by {
		goto aD
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c+67))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	bA = dd - de
aE:
	if 0 <= bA {
		goto e
	}
	goto k
ax:
	if uint32(bq) < uint32(bs) {
		goto aF
	}
	bt = 1
aG:
	H = bt
	goto ay
aF:
	bt = -1
	goto aG
az:
	x = an + 4
	goto aA
aB:
	ao = ak + (am ^ -1)
	goto aC
aD:
	if uint32(bw) < uint32(by) {
		goto aH
	}
	bz = 1
aI:
	bA = bz
	goto aE
aH:
	bz = -1
	goto aI
d:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(r)
	k = 1
	goto c
I:
	au = l + 1
	av = 25381072
	aw = 420
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(uint32(aw) >> 1)
	ay = av + ax<<2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	J = 8
	bG = 65535
	bH = (bF<<(uint(J)%32) | int32(uint32(bF)>>(uint(J)%32))) & bG
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	bJ = (bI<<(uint(J)%32) | int32(uint32(bI)>>(uint(J)%32))) & bG
	if bH != bJ {
		goto aK
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ay+2))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	K = dm - dn
aL:
	do = base.B2i32(K < 0)
	if K < 0 {
		goto aM
	}
	q = av
aN:
	if K < 0 {
		goto aO
	}
	az = ax
aP:
	if az != 0 {
		av = q
		aw = az
		goto aJ
	}
	aA = 0
	if q == 25382752 {
		k = aA
		goto c
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if dp^dq|(dr^ds) != 0 {
		k = aA
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q+1680)))
	if aB == 0 {
		k = aA
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto aQ
	}
	if A == 0 {
		r = A
		goto d
	}
	base.MemoryCopy(m, au, aB, A)
	r = A
	goto d
H:
	ap = l + 1
	aq = 25381008
	ar = 8
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(uint32(ar) >> 1)
	bB = 3
	bC = aq + as*bB
	n = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	f = 8
	o = 65535
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	di = base.B2i32((n<<(uint(f)%32)|int32(uint32(n)>>(uint(f)%32)))&o-(p<<(uint(f)%32)|int32(uint32(p)>>(uint(f)%32)))&o < 0)
	if (n<<(uint(f)%32)|int32(uint32(n)>>(uint(f)%32)))&o-(p<<(uint(f)%32)|int32(uint32(p)>>(uint(f)%32)))&o < 0 {
		goto aS
	}
	y = aq
aT:
	if (n<<(uint(f)%32)|int32(uint32(n)>>(uint(f)%32)))&o-(p<<(uint(f)%32)|int32(uint32(p)>>(uint(f)%32)))&o < 0 {
		goto aU
	}
	at = as
aV:
	if at != 0 {
		aq = y
		ar = at
		goto aR
	}
	bD = 0
	if y == 25381032 {
		k = bD
		goto c
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if dj != dk {
		k = bD
		goto c
	}
	dl = base.I32_div_s(y-25381008, int32(3))
	bE = *(*int32)(unsafe.Add(a, uint32(dl<<2)+uint32(_consts[103])))
	m.StepsLeft = b - 1
	z = Fn1018(m, bE)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto aW
	}
	if z == 0 {
		r = z
		goto d
	}
	base.MemoryCopy(m, ap, bE, z)
	r = z
	goto d
aS:
	y = bC + bB
	goto aT
aU:
	at = ar + (as ^ -1)
	goto aV
aW:
	r = 0
	goto d
aK:
	if uint32(bH) < uint32(bJ) {
		goto aX
	}
	bK = 1
aY:
	K = bK
	goto aL
aX:
	bK = -1
	goto aY
aM:
	q = ay + 4
	goto aN
aO:
	az = aw + (ax ^ -1)
	goto aP
aQ:
	r = 0
	goto d
J:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if uint32(B) <= 2 {
		goto aZ
	}
	if uint32(B) < 1073741823 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dt + bS
	bT = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bT)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = du - bS
	bV = bT
a0:
	aE = bV
	goto K
m:
	bV = aD
	goto a0
a:
	m.StepsLeft = b - 1
	dv = Fn5977(m, l0, w, B, 0)
	a = m.M
	b = m.StepsLeft
	aD = dv
	goto m
a1:
	bU = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	if bU != 0 {
		aD = bU
		goto m
	}
	goto a
aZ:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto a1
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[105])))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if B == 1 {
		goto a2
	}
	if base.I32_extend8_s(aC) < 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[106]))))
	if bN == 255 {
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if bO < 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[106]))))
	if bP == 255 {
		goto a
	}
	bQ = bM + bN<<8 + bP<<2
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 0 {
		goto a
	}
	aD = bR
	goto m
a2:
	bQ = bM + aC<<2 + 16384
	goto a3
L:
	L = aE
	goto M
O:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 137438953472
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 | b1
	aF = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	aG = 0
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if b2 != 0 {
		goto a4
	}
	b3 = aG
a5:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	if b4 != 0 {
		goto a6
	}
	b5 = 0
a7:
	N = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b6 == N {
		aK = N
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aH = 9
	b8 = b6*aH - aH
	dD = base.I32_div_u_s(b8, aH)
	b9 = dD + 1
	ca = b9 & 7
	if 63 <= uint32(b8) {
		goto a8
	}
	cg = N
	ch = b7
a9:
	ci = cg
	aJ = ch
	cj = ca * 9
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	ck = ci + dM + 1
	cl = 9
	cm = cj - cl
	if cm != 0 {
		ci = ck
		aJ = aJ + cl
		cj = cm
		goto ba
	}
	aK = ck
q:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if cn != 0 {
		goto bb
	}
	ct = aG
bc:
	cu = aK + (dC + b3 + b5) + ct
	cv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cv != 0 {
		goto bd
	}
	aM = cu
be:
	if 33 <= uint32(aM) {
		goto bf
	}
	cw = aF
bg:
	m.StepsLeft = b - 1
	t = Fn2205(m, c - -64, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(t) <= 2 {
		goto bh
	}
	if uint32(t) < 1073741823 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dT + cE
	cF = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, cF)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dU - cE
	cH = cF
bi:
	aQ = cH
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cI == aF {
		u = aQ
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	u = aQ
	goto h
N:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(bZ)
	b0 = bZ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 531, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = s
	goto h
a4:
	b3 = b2 + b1
	goto a5
a6:
	b5 = b4 + 1
	goto a7
a8:
	cb = N
	h = b7
	cc = b9 & 1073741816
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(h+63))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(h+54))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(h+45))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(h+36))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h+27))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cd = 8
	aI = dE + (dF + (dG + (dH + (dI + (dJ + (dK + (cb + dL))))))) + cd
	ce = h + 72
	cf = cc - cd
	if cf != 0 {
		cb = aI
		h = ce
		cc = cf
		goto bk
	}
	if ca == 0 {
		aK = aI
		goto q
	}
	cg = aI
	ch = ce
	goto a9
bb:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+116))
	co = cn << 2
	aL = dN
	cp = aG
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	dP = Fn1018(m, dO)
	a = m.M
	b = m.StepsLeft
	cq = dP + cp + 1
	cr = 4
	cs = co - cr
	if cs != 0 {
		co = cs
		aL = aL + cr
		cp = cq
		goto bl
	}
	ct = cq
	goto bc
bd:
	m.StepsLeft = b - 1
	dQ = Fn1018(m, cv)
	a = m.M
	b = m.StepsLeft
	aM = dQ + cu + 1
	goto be
bm:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	goto bj
bf:
	m.StepsLeft = b - 1
	dR = Fn11124(m, c+12, aM, 64)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto bm
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = dS
	goto bg
n:
	cH = aP
	goto bi
b:
	m.StepsLeft = b - 1
	dV = Fn5977(m, l0, aN, t, 0)
	a = m.M
	b = m.StepsLeft
	aP = dV
	goto n
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[104])))
	if cG != 0 {
		aP = cG
		goto n
	}
	goto b
bh:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto bn
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[105])))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if t == 1 {
		goto bo
	}
	if base.I32_extend8_s(aO) < 0 {
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[106]))))
	if cz == 255 {
		goto b
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(aN)+1)))
	if cA < 0 {
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[106]))))
	if cB == 255 {
		goto b
	}
	cC = cy + cz<<8 + cB<<2
bp:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD == 0 {
		goto b
	}
	aP = cD
	goto n
bo:
	cC = cy + aO<<2 + 16384
	goto bp
R:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	O = aR
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	if cL != 0 {
		goto br
	}
bs:
	cM = O + 4
	if uint32(cM) < uint32(aR+cK<<2) {
		O = cM
		goto bq
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aS = dW
	goto U
br:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	goto bs
V:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto W
}
func Fn7610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, cE, c, cF, q, cG, G, aF, aG, cH, cI, aH, cJ, cK, cL, j int32
	var cM, r, f, H, aI, s, aJ, aK, cN, aL, cO, cP, cQ, Y, Z, aM int32
	var aN, aa, aO, aP, cR, aQ, aR, aS, I, cS, aT, aU, aV, aW, aX, aY int32
	var cT, cU, aZ, cV, a0, cW, cX, x, a1, a2, a3, cY, cZ, a4, a5, c0 int32
	var c1, a6, ab, c2, a7, c3, c4, a8, c5, ac, l, c6, a9, ba, c7, ad int32
	var bb, c8, y, J, c9, ae, da, db, dc, dd, de, df, dg, dh, di, bc int32
	var dj, bd, be, bf, d, K, dk, n, bg, af, t, bh, dl, dm, bi, ag int32
	var ah, ai, bj, dn, do, dp, dq, dr, aj, ds, dt, du, dv, bk, bl, bm int32
	var z, dw, A, dx, bn, B, dy, bo, bp, ak, dz, bq, br, C, dA, bs int32
	var bt, dB, al, bu, bv, am, bw, dC, dD, o, dE, dF, bx, dG, k, dH int32
	var dI, dJ, dK, by, bz, dL, bA, bB, an, g, bC, bD, bE, bF, dM, bG int32
	var dN, i, u, h, L, bH, v, bI, bJ, dO, bK, dP, dQ, dR, ao, ap int32
	var bL, bM, aq, bN, bO, dS, bP, bQ, bR, N, dT, bS, bT, bU, bV, bW int32
	var bX, dU, dV, bY, dW, bZ, dX, dY, O, D, b0, dZ, b1, P, b2, Q int32
	var b3, b4, ar, b5, b6, d0, as, d1, d2, b7, at, au, R, av, S, d3 int32
	var b8, b9, d4, aw, ca, d5, d6, cb, d7, cc, cd, d8, d9, ea, ax, eb int32
	var ec, ce, ed, cf, cg, ee, e, T, p, ch, ay, w, ci, ef, eg, cj int32
	var az, aA, aB, ck, eh, ei, ej, ek, el, cl, em, aC, en, eo, ep, eq int32
	var cm, cn, co, er, es, cp, cq, cr, E, cs, ct, F, et, U, cu, aD int32
	var cv, V, cw, cx, eu, aE, ev, ew int32
	var ex, cy, cz, ey, cA, cB, cC, W, ez, cD int64
	_, _, _, _ = dB, dH, dI, dJ
	X = 0
	cE = m.G0
	c = cE - 528
	m.G0 = c
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ex = *(*int64)(unsafe.Add(a, uint32(cF-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+148)) = uint32(ex)
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cG
	cy = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cy
	G = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = cy
	aF = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	aG = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cI != 0 {
		goto r
	}
	aH = 8637704
s:
	m.StepsLeft = b - 1
	cJ = Fn7613(m, l0, aH, 8432024, c+12)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		U = X
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch cK {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	z = c + 148
	dw = m.G0
	A = dw - 16
	m.G0 = A
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	cC = *(*int64)(unsafe.Add(a, uint32(dx+32)))
	if cC&-4294967296 != -523986010112 {
		goto v
	}
w:
	B = 0
	m.StepsLeft = b - 1
	dy = Fn7612(m, l0, z)
	a = m.M
	b = m.StepsLeft
	if dy == B {
		g = B
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	W = *(*int64)(unsafe.Add(a, uint32(bo+24)))
	bp = 16
	ak = *(*int32)(unsafe.Add(a, uint32(bo+bp)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dz&bp == 0 {
		goto x
	}
	br = ak
y:
	m.StepsLeft = b - 1
	C = Fn5993(m, l0, br)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		g = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	m.StepsLeft = b - 1
	dA = Fn1015(m, C, 8522472)
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		goto z
	}
	bs = 8637602
A:
	bt = base.I32_wrap_i64(W)
	dB = base.B2i32(W&-4294967296 == -523986010112)
	if W&-4294967296 == -523986010112 {
		goto B
	}
	al = bt & 3
C:
	if al == 2 {
		goto D
	}
	bu = base.B2i32(al == 1)
E:
	bv = 2
	if W&-4294967296 == -523986010112 {
		goto F
	}
	am = int32(uint32(bt)>>(uint(bv)%32)) & 3
G:
	if am == 2 {
		goto H
	}
	bw = base.B2i32(am == 1)
I:
	m.StepsLeft = b - 1
	dC = Fn10790(m, bs, bu, bw, A+12)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 0 < dD {
		goto J
	}
	m.StepsLeft = b - 1
	o = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(dE+32))) = base.I64_extend_i32_u(o)
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = dF & -1048576
	dG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dG != 0 {
		g = o
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	dH = 48
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	dJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(int32(24))))
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	by = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(dK) < uint32(by) {
		g = o
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	dL = *(*int32)(unsafe.Add(a, uint32(bz)+968))
	if dL != 0 {
		g = o
		goto a
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if bB == -1 {
		goto K
	}
	an = bB
L:
	if uint32(bA) < uint32(an) {
		g = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn3485(m, bz+832, k, 5, bA, an)
	a = m.M
	b = m.StepsLeft
	g = o
a:
	m.G0 = A + 16
	if g == 0 {
		U = X
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = G
	bC = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bC
	bD = c + 200
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 34359738368
	m.StepsLeft = b - 1
	bE = Fn7480(m, g, c - -64, c+264, c+188)
	a = m.M
	b = m.StepsLeft
	if bE&1 != 0 {
		goto M
	}
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+268))
	h = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if u != 0 {
		goto N
	}
	L = 2
O:
	if uint32(h) <= 15 {
		goto P
	}
	m.StepsLeft = b - 1
	dU = Fn330(m, L, h)
	a = m.M
	b = m.StepsLeft
	if dU != 0 {
		goto f
	}
	if uint32(h) < 1073741823 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dV + bY
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dW - bY
	bZ = i
Q:
	O = bZ
n:
	D = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = O
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = b0
	if O != 0 {
		goto R
	}
	cp = i
	cq = b0
	cr = D
S:
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq
	E = cp
g:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bD != cs {
		goto T
	}
U:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if ct == bC {
		F = E
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	F = E
h:
	if F == 0 {
		U = X
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(et-16))) = base.I64_extend_i32_u(F) | -498216206336
	U = 1
e:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aG != cu {
		goto V
	}
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cv != 0 {
		goto X
	}
	aE = aD
Y:
	if aE != aF {
		goto Z
	}
aa:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	m.G0 = c + 528
	m.StepsLeft = b
	return U
r:
	aH = cH
	goto s
u:
	j = 0
	cM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cz = *(*int64)(unsafe.Add(a, uint32(cM)))
	r = base.I32_wrap_i64(int64(uint64(cz) >> 32))
	f = base.I32_wrap_i64(cz)
	if r != 0 {
		goto ab
	}
	H = 2
ac:
	if uint32(f) <= 15 {
		goto ad
	}
	m.StepsLeft = b - 1
	cT = Fn330(m, H, f)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		goto i
	}
	if uint32(f) < 1073741823 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cU + aZ
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cV - aZ
	a0 = j
ae:
	x = a0
o:
	a1 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = x
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = a2
	if x != 0 {
		goto af
	}
	bk = j
	bl = a2
	bm = a1
ag:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	F = bk
	goto h
t:
	m.StepsLeft = b - 1
	cL = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	F = cL
	goto h
ab:
	H = r
	goto ac
i:
	m.StepsLeft = b - 1
	cX = Fn5975(m, l0, r, f, j)
	a = m.M
	b = m.StepsLeft
	x = cX
	goto o
c:
	m.StepsLeft = b - 1
	cW = Fn5976(m, l0, r, f, j)
	a = m.M
	b = m.StepsLeft
	x = cW
	goto o
ad:
	if f == 0 {
		goto i
	}
	aI = f & 3
	if 4 <= uint32(f) {
		goto ah
	}
	aM = j
	aN = j
ai:
	aa = H + aN<<1
	aO = aM
	aP = aI
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aQ = cR | aO
	aR = aP - 1
	if aR != 0 {
		aa = aa + 2
		aO = aQ
		aP = aR
		goto aj
	}
	aS = aQ
ak:
	if uint32(aS&65535) <= 255 {
		goto i
	}
	if 2 < uint32(f) {
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[105])))
	if f == 1 {
		goto al
	}
	if 127 < uint32(I) {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[106]))))
	if aU == 255 {
		goto c
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if 127 < uint32(aV) {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[106]))))
	if aW == 255 {
		goto c
	}
	aX = aT + aU<<8 + aW<<2
am:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		a0 = aY
		goto ae
	}
	goto c
ah:
	s = H
	aJ = j
	aK = j
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	aL = 4
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(s+aL))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	Y = cN | (cO | (cP | (cQ | aJ)))
	Z = aK + aL
	if f&12 != Z {
		s = s + 8
		aJ = Y
		aK = Z
		goto an
	}
	if aI == 0 {
		aS = Y
		goto ak
	}
	aM = Y
	aN = Z
	goto ai
al:
	if 255 < uint32(I) {
		goto c
	}
	aX = aT + I<<2 + 16384
	goto am
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[83])))
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(cY)+440)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 360 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = G
	a4 = 25362088
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = l0 + 56
	cA = -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = ey | cA
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = base.I64_extend_i32_u(x) | cA
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = cZ
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[83])))
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)+1888))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+1976))
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = c1
	a6 = c + 400
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = a6
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = ab
	c2 = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(c2)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	m.StepsLeft = b - 1
	a7 = Fn5438(m, l0, c+376, c+264)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = a4
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if a6 != a8 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = q
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 264
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = c5
	if a7 == 0 {
		aj = ab
		goto p
	}
	ac = 0
	m.StepsLeft = b - 1
	l = Fn1181(m, l0, 1, ac, ac)
	a = m.M
	b = m.StepsLeft
	if l == ac {
		aj = ab
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = c6 - 16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if 2 <= uint32(ba) {
		goto aq
	}
	bd = a9
ar:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 1
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(be))) = base.I64_extend_i32_u(bf) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(bf&-1048576)))
	if d != 0 {
		goto as
	}
at:
	aj = l
p:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+192))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bk = aj
	bl = du
	bm = dv
	goto ag
ao:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	c7 = m.G1
	ad = 8
	bb = ba - 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cB = *(*int64)(unsafe.Add(a, uint32(c8+ad)))
	if uint64(cB) < 18446743571198377984 {
		goto d
	}
	y = base.I32_wrap_i64(cB)
	J = y & -1048576
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if c9 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+32))
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if da == 0 {
		goto d
	}
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(db)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto d
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if dc == 1 {
		goto av
	}
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	di = *(*int32)(unsafe.Add(a, uint32(dh<<2)+uint32(_consts[84])))
	m.StepsLeft = b - 1
	Fn3508(m, dg, y, di)
	a = m.M
	b = m.StepsLeft
d:
	bc = bb - 1
	if bc != 0 {
		ad = ad + 8
		bb = bc
		goto au
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = dj - 16
	goto ar
av:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+68))
	df = *(*int32)(unsafe.Add(a, uint32(c7+172)))
	if de != df {
		goto d
	}
	goto aw
as:
	K = 1
	dk = *(*int32)(unsafe.Add(a, uint32(be-16)))
	n = int32(uint32(dk) >> 21)
	bg = *(*int32)(unsafe.Add(a, uint32(d)+188))
	af = l | K
	if bg != af {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(n) < uint32(t) {
		goto ax
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bi = dm + t
	if uint32(bi) < uint32(n) {
		goto j
	}
	ag = n + K
	ah = bi
ay:
	if uint32(n) < uint32(t) {
		goto az
	}
	ai = t
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ai
	if uint32(ag) < uint32(ah) {
		goto aB
	}
	bj = ag
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bj - ai
aD:
	goto at
j:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if dn != 1 {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if do != 0 {
		goto k
	}
	if bg != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = af
	dq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(dq) < uint32(dr) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
k:
	goto aD
ax:
	bh = n + K
	if uint32(bh) < uint32(t) {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ag = bh
	ah = dl + t
	goto ay
az:
	ai = n
	goto aA
aB:
	bj = ah
	goto aC
aG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	dp = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto aG
	}
	goto aF
v:
	bn = base.I32_wrap_i64(cC)
	if bn != 0 {
		g = bn
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	bq = Fn5955(m, ak, l0)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		g = B
		goto a
	}
	br = bq
	goto y
z:
	bs = C
	goto A
B:
	al = 0
	goto C
D:
	bu = 2
	goto E
F:
	am = 0
	goto G
H:
	bw = bv
	goto I
J:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	g = B
	goto a
K:
	an = by
	goto L
M:
	switch bE&254 - 2 {
	case 0:
		goto aH
	default:
	case 2:
		goto aI
	case 4:
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if l0 != 0 {
		goto aK
	}
aL:
	E = 0
	goto g
aI:
	bF = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, bF, 1)
	a = m.M
	b = m.StepsLeft
	E = bF
	goto g
aH:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	E = 0
	goto g
aK:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dM + bG
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dN - bG
	goto aL
N:
	L = u
	goto O
f:
	m.StepsLeft = b - 1
	dY = Fn5975(m, l0, u, h, i)
	a = m.M
	b = m.StepsLeft
	O = dY
	goto n
b:
	m.StepsLeft = b - 1
	dX = Fn5976(m, l0, u, h, i)
	a = m.M
	b = m.StepsLeft
	O = dX
	goto n
P:
	if h == 0 {
		goto f
	}
	bH = h & 3
	if 4 <= uint32(h) {
		goto aM
	}
	bL = i
	bM = i
aN:
	aq = L + bM<<1
	bN = bL
	bO = bH
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bP = dS | bN
	bQ = bO - 1
	if bQ != 0 {
		aq = aq + 2
		bN = bP
		bO = bQ
		goto aO
	}
	bR = bP
aP:
	if uint32(bR&65535) <= 255 {
		goto f
	}
	if 2 < uint32(h) {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[105])))
	if h == 1 {
		goto aQ
	}
	if 127 < uint32(N) {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[106]))))
	if bT == 255 {
		goto b
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if 127 < uint32(bU) {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[106]))))
	if bV == 255 {
		goto b
	}
	bW = bS + bT<<8 + bV<<2
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX != 0 {
		bZ = bX
		goto Q
	}
	goto b
aM:
	v = L
	bI = i
	bJ = i
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(v+6))))
	bK = 4
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(v+bK))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ao = dO | (dP | (dQ | (dR | bI)))
	ap = bJ + bK
	if h&12 != ap {
		v = v + 8
		bI = ao
		bJ = ap
		goto aS
	}
	if bH == 0 {
		bR = ao
		goto aP
	}
	bL = ao
	bM = ap
	goto aN
aQ:
	if 255 < uint32(N) {
		goto b
	}
	bW = bS + N<<2 + 16384
	goto aR
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	b1 = 0
	m.StepsLeft = b - 1
	P = Fn1181(m, l0, dZ, b1, b1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = P
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 164
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = b2
	if P != 0 {
		goto aT
	}
	cm = i
	cn = b2
	co = q
aU:
	*(*int32)(unsafe.Add(a, uint32(co))) = cn
	er = *(*int32)(unsafe.Add(a, uint32(c)+180))
	es = *(*int32)(unsafe.Add(a, uint32(c)+176))
	cp = cm
	cq = er
	cr = es
	goto S
aT:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+192))
	b3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3-12)))
	if uint32(b4) < uint32(Q) {
		goto aV
	}
	as = Q
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = d1
	if as != 0 {
		goto aX
	}
aY:
	em = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aC = em
q:
	en = *(*int32)(unsafe.Add(a, uint32(c)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+168))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cm = aC
	cn = ep
	co = eq
	goto aU
aV:
	ar = b3 + b4<<3
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ar))) = -506806140927
	b5 = ar + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b5 != b6+Q<<3 {
		ar = b5
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6-12))) = Q
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	as = d0
	goto aW
aX:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	b7 = c + 400
	at = 0
	au = at
	R = at
	av = at
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b8 = R + d2
	b9 = b8 + 4
	d4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.StepsLeft = b - 1
	aw = Fn5972(m, l0, d3, au, d4-au, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aw
	if aw == S {
		aC = S
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[83])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if d6 != 0 {
		goto a1
	}
	cb = 440
a2:
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(d5+cb))))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 360 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = G
	cc = 25362088
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = l0 + 56
	cD = -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = ez | cD
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = base.I64_extend_i32_u(aw) | cD
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d7
	cd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[83])))
	d8 = *(*int32)(unsafe.Add(a, uint32(cd)+1888))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(cd)+1976))
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 0
	ea = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(ea)
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 0
	m.StepsLeft = b - 1
	ax = Fn5438(m, l0, c+376, c+344)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cc
	eb = *(*int32)(unsafe.Add(a, uint32(c)+364))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ce = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if b7 != ce {
		goto a3
	}
a4:
	if ax == 0 {
		aC = S
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b9)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cg-16)))
	*(*int64)(unsafe.Add(a, uint32(R+cg))) = base.I64_extend_i32_u(ax) | -498216206336
	e = *(*int32)(unsafe.Add(a, uint32(ax&-1048576)))
	if e != 0 {
		goto a5
	}
a6:
	cl = R + 8
	if as<<3 != cl {
		au = ed
		R = cl
		av = av + 1
		goto a0
	}
	goto aY
a1:
	cb = 1020
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	T = 1
	p = av + int32(uint32(ee)>>21)
	ch = *(*int32)(unsafe.Add(a, uint32(e)+188))
	ay = cf | T
	if ch != ay {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(p) < uint32(w) {
		goto a7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+196))
	cj = eg + w
	if uint32(cj) < uint32(p) {
		goto l
	}
	az = p + T
	aA = cj
a8:
	if uint32(p) < uint32(w) {
		goto a9
	}
	aB = w
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aB
	if uint32(az) < uint32(aA) {
		goto bb
	}
	ck = az
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ck - aB
bd:
	goto a6
l:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if eh != 1 {
		goto m
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay&-1048576)))
	if ei != 0 {
		goto m
	}
	if ch != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = ay
	ek = *(*int32)(unsafe.Add(a, uint32(e)+172))
	el = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(ek) < uint32(el) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
m:
	goto bd
a7:
	ci = p + T
	if uint32(ci) < uint32(w) {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+196))
	az = ci
	aA = ef + w
	goto a8
a9:
	aB = p
	goto ba
bb:
	ck = aA
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	ej = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		goto bg
	}
	goto bf
T:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	V = aD
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	if cw != 0 {
		goto bi
	}
bj:
	cx = V + 4
	if uint32(cx) < uint32(aD+cv<<2) {
		V = cx
		goto bh
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = eu
	goto Y
bi:
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto bj
Z:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aa
}
func Fn7721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g9, c, o, ha, R, hb, cy, cz, hc, cA, aa, cB, ab, aA, cC, cD int32
	var aB, hd, cE, cF, cG, cH, ac, aC, aD, he, cI, cJ, cK, cL, S, l int32
	var cM, cN, hf, H, ad, aE, cO, cP, aF, cQ, cR, cS, aG, cT, aH, aI int32
	var cU, cV, aJ, cW, ae, af, cX, cY, aK, cZ, c0, aL, c1, c2, c3, aM int32
	var aN, c4, c5, aO, c6, x, hg, T, c7, c8, ag, c9, da, db, aP, dc int32
	var dd, de, ah, I, p, hh, hi, df, y, dg, dh, aQ, hj, aR, aS, aT int32
	var di, dj, dk, aU, dl, dm, dn, do, dp, hk, aV, aW, aX, dq, dr, aY int32
	var ds, dt, du, dv, aZ, dw, a0, a1, a2, dx, dy, a3, dz, dA, dB, dC int32
	var hl, a4, a5, a6, dD, dE, dF, a7, dG, dH, dI, dJ, dK, g, dL, dM int32
	var dN, dO, a8, a9, ba, ai, J, q, hm, hn, dP, z, dQ, dR, bb, ho int32
	var bc, bd, be, dS, dT, dU, bf, dV, dW, dX, dY, dZ, hp, bg, bh, bi int32
	var d0, d1, bj, d2, d3, d4, d5, bk, d6, bl, bm, bn, d7, d8, bo, d9 int32
	var ea, eb, ec, hq, bp, bq, br, ed, ee, ef, bs, eg, eh, ei, ej, ek int32
	var h, el, em, en, hr, U, hs, eo, ep, ht, eq, aj, er, es, et, bt int32
	var eu, ev, ew, ex, ey, ez, eA, eB, bu, bv, bw, eC, eD, eE, eF, eG int32
	var ak, hu, eH, r, hv, hw, A, al, eI, V, bx, s, am, hx, e, hy int32
	var W, eJ, by, eK, eL, hz, K, hA, hB, eM, hC, eN, hD, eO, eP, an int32
	var hE, ao, n, eQ, hF, bz, eR, hG, bA, eS, eT, hH, eU, bB, X, hI int32
	var hJ, eV, hK, eW, hL, eX, d, eY, hM, i, hN, eZ, e0, bC, e1, e2 int32
	var e3, e4, hO, ap, aq, ar, e5, bD, hP, B, C, e6, e7, bE, hQ, e8 int32
	var hR, bF, e9, hS, fa, bG, hT, fb, fc, fd, fe, bH, hU, ff, hV, fg int32
	var fh, fi, D, fj, Y, t, hW, f, hX, L, fk, bI, fl, fm, hY, N int32
	var hZ, h0, fn, h1, fo, h2, fp, as, h3, at, u, fq, h4, bJ, fr, h5 int32
	var bK, fs, ft, h6, fu, bL, h7, h8, fv, h9, fw, ia, fx, ib, bM, bN int32
	var O, fy, fz, au, fA, bO, fB, fC, bP, fD, fE, fF, bQ, bR, fG, fH int32
	var bS, fI, av, ic, Z, fJ, fK, fL, bT, fM, fN, aw, fO, fP, bU, fQ int32
	var ax, P, v, id, ie, fR, E, fS, fT, bV, ig, bW, bX, bY, fU, fV int32
	var fW, bZ, fX, fY, fZ, f0, f1, ih, b0, b1, b2, f2, f3, b3, f4, f5 int32
	var f6, f7, b4, f8, b5, b6, b7, f9, ga, b8, gb, gc, gd, ge, ii, b9 int32
	var ca, cb, gf, gg, gh, cc, gi, gj, gk, gl, gm, j, gn, gp, gq, gr int32
	var gs, gt, gu, cd, gv, ce, ay, Q, w, ij, ik, gw, F, gx, gy, cf int32
	var il, cg, ch, ci, gz, gA, gB, cj, gC, gD, gE, gF, gG, im, ck, cl int32
	var cm, gH, gI, cn, gJ, gK, gL, gM, co, gN, cp, cq, cr, gO, gP, cs int32
	var gQ, gR, gS, gT, in, ct, cu, cv, gU, gV, gW, cw, gX, gY, gZ, g0 int32
	var g1, k, g2, g3, g4, g5, G, io, ip, az, g6, cx, iq, g7, ir, is int32
	var g8 int32
	_, _ = hz, hY
	g9 = m.G0
	c = g9 - 176
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ha == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	hb = *(*int32)(unsafe.Add(a, uint32(o)))
	cy = 192
	if hb&cy == cy {
		goto F
	}
	cz = 20
G:
	hc = *(*int32)(unsafe.Add(a, uint32(o+cz)))
	cA = hc * -1640531527
	if uint32(cA) <= 1 {
		goto H
	}
	aa = cA & -2
I:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	ab = int32(uint32(aa) >> (uint(cB) % 32))
	aA = *(*int32)(unsafe.Add(a, uint32(R+ab<<2)))
	if aA == 0 {
		goto k
	}
	cC = 32 - cB
	if R != 0 {
		goto J
	}
	cD = 0
K:
	aB = R + cD<<2
	if aa == aA&-2 {
		goto L
	}
M:
	cE = -1
	cF = int32(int64(cE<<(uint(cC)%32)) ^ int64(cE))
	cG = cF & (ab + 1)
	cH = *(*int32)(unsafe.Add(a, uint32(R+cG<<2)))
	if cH == 0 {
		goto k
	}
	ac = cG
	aC = 2
	aD = cH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == aD&-2 {
		goto O
	}
P:
	cI = (ac + aC) & cF
	cJ = *(*int32)(unsafe.Add(a, uint32(R+cI<<2)))
	if cJ != 0 {
		ac = cI
		aC = aC + 1
		aD = cJ
		goto N
	}
k:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if hr == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(o)))
	eo = 192
	if hs&eo == eo {
		goto Q
	}
	ep = 20
R:
	ht = *(*int32)(unsafe.Add(a, uint32(o+ep)))
	eq = ht * -1640531527
	if uint32(eq) <= 1 {
		goto S
	}
	aj = eq & -2
T:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	es = int32(uint32(aj) >> (uint(er) % 32))
	et = es << 2
	bt = *(*int32)(unsafe.Add(a, uint32(U+et)))
	if bt == 0 {
		goto e
	}
	eu = 32 - er
	if U != 0 {
		goto U
	}
	ev = 0
V:
	ew = U + ev<<2
	if aj == bt&-2 {
		goto W
	}
X:
	ey = -1
	ez = int32(int64(ey<<(uint(eu)%32)) ^ int64(ey))
	eA = ez & (es + 1)
	eB = *(*int32)(unsafe.Add(a, uint32(U+eA<<2)))
	if eB == 0 {
		goto e
	}
	bu = eA
	bv = 2
	bw = eB
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == bw&-2 {
		goto Z
	}
aa:
	eD = (bu + bv) & ez
	eE = *(*int32)(unsafe.Add(a, uint32(U+eD<<2)))
	if eE != 0 {
		bu = eD
		bv = bv + 1
		bw = eE
		goto Y
	}
e:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eH = c + 108
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = eH
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	hw = Fn5971(m, eH, l1, hv)
	a = m.M
	b = m.StepsLeft
	if hw == r {
		cx = r
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1 | 1
	A = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	al = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if eI != 0 {
		goto ab
	}
	V = 2
ac:
	bx = 32
	s = c + 8
	am = 0
	hx = m.G0
	e = hx - 144
	m.G0 = e
	if s == am {
		d = am
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < hy {
		d = am
		goto f
	}
	W = 0
	if base.B2i32(base.B2i32(A == W)|(base.B2i32(V == W)|base.B2i32(al == W)) == W)&1 == W {
		goto ad
	}
	eJ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(eJ)
	by = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = by
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(eJ)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = by
	eK = e + 12
	eL = 0
	m.StepsLeft = b - 1
	hz = Fn8749(m, eK, V, eL, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn10601(m, eK, e+80, e+79, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = by
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hA&4 == eL {
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eM = hB - 4
	hC = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = hC - 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if eN != 0 {
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eO = hD - 4
	if eO == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
l:
	eP = 0
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an <= eP {
		goto ae
	}
	X = eP
af:
	*(*int32)(unsafe.Add(a, uint32(K))) = 25837860
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if hI&4 == 0 {
		d = X
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eV = hJ - 4
	hK = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = hK - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		d = X
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eX = hL - 4
	if eX == 25542640 {
		d = X
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	d = X
f:
	m.G0 = e + 144
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eY == 15 {
		goto ag
	}
	bM = eY
ah:
	if bM <= 0 {
		goto ai
	}
	if bM != 7 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	az = r
s:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g6 == A {
		cx = az
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, g6)
	a = m.M
	b = m.StepsLeft
	cx = az
r:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if iq == 0 {
		goto t
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if g7 == c+144 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, g7)
	a = m.M
	b = m.StepsLeft
t:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+108))
	is = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	g8 = cx
al:
	m.G0 = c + 176
	m.StepsLeft = b
	return g8
u:
	if ak == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3402(m, l1, ak)
	a = m.M
	b = m.StepsLeft
	g8 = ak
	goto al
F:
	cz = 28
	goto G
H:
	aa = -2
	goto I
J:
	cD = int32(1) << (uint(cC) % 32)
	goto K
v:
	if uint32(cL) < 2 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(aB+cK<<3)+4))
	l = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	cN = int32(uint32(cM)>>10) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cN)
	hf = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cM&64 != 0 {
		goto am
	}
	H = hf
an:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	if cN != 0 {
		goto ao
	}
	if l == 0 {
		goto ap
	}
	ae = 0
	if l != 1 {
		goto aq
	}
	c4 = ae
	c5 = ae
ar:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(H+c5<<1))))
	if uint32((aO-97)&65535) < 26 {
		goto as
	}
	c6 = aO
at:
	x = (c6&65535 ^ base.I32_rotl(c4, int32(5))) * -1640531527
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hg == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c7 = -2
	c8 = x * -1640531527
	if uint32(c8) <= 1 {
		goto au
	}
	ag = c8 & c7
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	da = int32(uint32(ag) >> (uint(c9) % 32))
	db = da << 2
	aP = *(*int32)(unsafe.Add(a, uint32(T+db)))
	if aP == 0 {
		goto e
	}
	dc = 32 - c9
	if T != 0 {
		goto aw
	}
	dd = 0
ax:
	de = T + dd<<2
	if ag == aP&-2 {
		goto ay
	}
az:
	dL = -1
	dM = int32(int64(dL<<(uint(dc)%32)) ^ int64(dL))
	dN = dM & (da + 1)
	dO = *(*int32)(unsafe.Add(a, uint32(T+dN<<2)))
	if dO == 0 {
		goto e
	}
	a8 = dN
	a9 = 2
	ba = dO
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == ba&-2 {
		goto aB
	}
aC:
	el = (a8 + a9) & dM
	em = *(*int32)(unsafe.Add(a, uint32(T+el<<2)))
	if em != 0 {
		a8 = el
		a9 = a9 + 1
		ba = em
		goto aA
	}
	goto e
L:
	hd = *(*int32)(unsafe.Add(a, uint32(aB+ab<<3)))
	if hd == o {
		cK = ab
		cL = aA
		goto v
	}
	goto M
O:
	he = *(*int32)(unsafe.Add(a, uint32(aB+ac<<3)))
	if he == o {
		cK = ac
		cL = aD
		goto v
	}
	goto P
am:
	H = S + 8
	goto an
ao:
	if l == 0 {
		goto aD
	}
	ad = 0
	if l != 1 {
		goto aE
	}
	cU = ad
	cV = ad
aF:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(cU+H))))
	if uint32((aJ-97)&255) < 26 {
		goto aG
	}
	cW = aJ
aH:
	x = (cW&255 ^ base.I32_rotl(cV, int32(5))) * -1640531527
	goto i
aD:
	x = 0
	goto i
aE:
	aE = ad
	cO = ad
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = aE + H
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if uint32((aF-97)&255) < 26 {
		goto aJ
	}
	cQ = aF
aK:
	cR = 255
	cS = 5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cP+1))))
	if uint32((aG-97)&cR) < 26 {
		goto aL
	}
	cT = aG
aM:
	aH = (base.I32_rotl((cQ&cR^base.I32_rotl(cO, cS))*-1640531527, cS) ^ cT&255) * -1640531527
	aI = aE + 2
	if l&-2 != aI {
		aE = aI
		cO = aH
		goto aI
	}
	if l&1 == 0 {
		x = aH
		goto i
	}
	cU = aI
	cV = aH
	goto aF
aJ:
	cQ = aF - 32
	goto aK
aL:
	cT = aG - 32
	goto aM
aG:
	cW = aJ - 32
	goto aH
ap:
	x = 0
	goto i
aq:
	af = H
	cX = ae
	cY = ae
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(af+2))))
	if uint32((aK-97)&65535) < 26 {
		goto aO
	}
	cZ = aK
aP:
	c0 = 65535
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if uint32((aL-97)&c0) < 26 {
		goto aQ
	}
	c1 = aL
aR:
	c2 = 5
	c3 = -1640531527
	aM = (cZ&c0 ^ base.I32_rotl((c1&65535^base.I32_rotl(cX, c2))*c3, c2)) * c3
	aN = cY + 2
	if l&-2 != aN {
		af = af + 4
		cX = aM
		cY = aN
		goto aN
	}
	if l&1 == 0 {
		x = aM
		goto i
	}
	c4 = aM
	c5 = aN
	goto ar
aO:
	cZ = aK - 32
	goto aP
aQ:
	c1 = aL - 32
	goto aR
as:
	c6 = aO - 32
	goto at
au:
	ag = c7
	goto av
aw:
	dd = int32(1) << (uint(dc) % 32)
	goto ax
w:
	if 1 < uint32(en) {
		ak = S
		goto u
	}
	goto e
ay:
	ah = *(*int32)(unsafe.Add(a, uint32(de+db)))
	I = c + 28
	p = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if p != hh {
		g = 0
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	if df&64 != 0 {
		goto aS
	}
	y = hi
aT:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if df&1024 != 0 {
		goto aU
	}
	aZ = 1
	if dg&aZ != 0 {
		goto aV
	}
	if p == 0 {
		g = aZ
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = y
	a5 = hl
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if uint32((a6-97)&65535) < 26 {
		goto aX
	}
	dD = a6
aY:
	dE = 65535
	dF = dD & dE
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if uint32((a7-97)&dE) < 26 {
		goto aZ
	}
	dG = a7
a0:
	dH = dG & 65535
	dI = base.B2i32(dF == dH)
	if dH != dF {
		g = dI
		goto a
	}
	dJ = 2
	dK = a4 + dJ
	if uint32(dK) < uint32(y+p<<1) {
		a4 = dK
		a5 = a5 + dJ
		goto aW
	}
	g = dI
a:
	if g != 0 {
		en = aP
		goto w
	}
	goto az
aS:
	y = ah + 8
	goto aT
aU:
	dh = y + p
	aQ = 1
	if dg&aQ != 0 {
		goto a1
	}
	if p == 0 {
		g = aQ
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(I)))
	aV = y
	aW = hk
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if uint32((aX-97)&65535) < 26 {
		goto a3
	}
	dq = aX
a4:
	dr = dq & 65535
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((aY-97)&255) < 26 {
		goto a5
	}
	ds = aY
a6:
	dt = ds & 255
	du = base.B2i32(dr == dt)
	if dt != dr {
		g = du
		goto a
	}
	dv = aV + 1
	if uint32(dv) < uint32(dh) {
		aV = dv
		aW = aW + 2
		goto a2
	}
	g = du
	goto a
a1:
	if p == 0 {
		g = aQ
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = y
	aS = hj
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if uint32((aT-97)&255) < 26 {
		goto a8
	}
	di = aT
a9:
	dj = 255
	dk = di & dj
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if uint32((aU-97)&dj) < 26 {
		goto ba
	}
	dl = aU
bb:
	dm = dl & 255
	dn = base.B2i32(dk == dm)
	if dm != dk {
		g = dn
		goto a
	}
	do = 1
	dp = aR + do
	if uint32(dp) < uint32(dh) {
		aR = dp
		aS = aS + do
		goto a7
	}
	g = dn
	goto a
a8:
	di = aT - 32
	goto a9
ba:
	dl = aU - 32
	goto bb
a3:
	dq = aX - 32
	goto a4
a5:
	ds = aY - 32
	goto a6
aV:
	if p == 0 {
		g = aZ
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = y
	a1 = dw
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if uint32((a2-97)&65535) < 26 {
		goto bd
	}
	dx = a2
be:
	dy = dx & 65535
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((a3-97)&255) < 26 {
		goto bf
	}
	dz = a3
bg:
	dA = dz & 255
	dB = base.B2i32(dy == dA)
	if dA != dy {
		g = dB
		goto a
	}
	dC = a1 + 1
	if uint32(dC) < uint32(dw+p) {
		a0 = a0 + 2
		a1 = dC
		goto bc
	}
	g = dB
	goto a
bd:
	dx = a2 - 32
	goto be
bf:
	dz = a3 - 32
	goto bg
aX:
	dD = a6 - 32
	goto aY
aZ:
	dG = a7 - 32
	goto a0
aB:
	ai = *(*int32)(unsafe.Add(a, uint32(de+a8<<2)))
	J = c + 28
	q = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if q != hm {
		h = 0
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dP&64 != 0 {
		goto bh
	}
	z = hn
bi:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dP&1024 != 0 {
		goto bj
	}
	bk = 1
	if dQ&bk != 0 {
		goto bk
	}
	if q == 0 {
		h = bk
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(J)))
	bp = z
	bq = hq
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if uint32((br-97)&65535) < 26 {
		goto bm
	}
	ed = br
bn:
	ee = 65535
	ef = ed & ee
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32((bs-97)&ee) < 26 {
		goto bo
	}
	eg = bs
bp:
	eh = eg & 65535
	ei = base.B2i32(ef == eh)
	if eh != ef {
		h = ei
		goto b
	}
	ej = 2
	ek = bp + ej
	if uint32(ek) < uint32(z+q<<1) {
		bp = ek
		bq = bq + ej
		goto bl
	}
	h = ei
b:
	if h != 0 {
		en = ba
		goto w
	}
	goto aC
bh:
	z = ai + 8
	goto bi
bj:
	dR = z + q
	bb = 1
	if dQ&bb != 0 {
		goto bq
	}
	if q == 0 {
		h = bb
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	bg = z
	bh = hp
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if uint32((bi-97)&65535) < 26 {
		goto bs
	}
	d0 = bi
bt:
	d1 = d0 & 65535
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if uint32((bj-97)&255) < 26 {
		goto bu
	}
	d2 = bj
bv:
	d3 = d2 & 255
	d4 = base.B2i32(d1 == d3)
	if d3 != d1 {
		h = d4
		goto b
	}
	d5 = bg + 1
	if uint32(d5) < uint32(dR) {
		bg = d5
		bh = bh + 2
		goto br
	}
	h = d4
	goto b
bq:
	if q == 0 {
		h = bb
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = z
	bd = ho
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if uint32((be-97)&255) < 26 {
		goto bx
	}
	dS = be
by:
	dT = 255
	dU = dS & dT
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32((bf-97)&dT) < 26 {
		goto bz
	}
	dV = bf
bA:
	dW = dV & 255
	dX = base.B2i32(dU == dW)
	if dW != dU {
		h = dX
		goto b
	}
	dY = 1
	dZ = bc + dY
	if uint32(dZ) < uint32(dR) {
		bc = dZ
		bd = bd + dY
		goto bw
	}
	h = dX
	goto b
bx:
	dS = be - 32
	goto by
bz:
	dV = bf - 32
	goto bA
bs:
	d0 = bi - 32
	goto bt
bu:
	d2 = bj - 32
	goto bv
bk:
	if q == 0 {
		h = bk
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = z
	bm = d6
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if uint32((bn-97)&65535) < 26 {
		goto bC
	}
	d7 = bn
bD:
	d8 = d7 & 65535
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if uint32((bo-97)&255) < 26 {
		goto bE
	}
	d9 = bo
bF:
	ea = d9 & 255
	eb = base.B2i32(d8 == ea)
	if ea != d8 {
		h = eb
		goto b
	}
	ec = bm + 1
	if uint32(ec) < uint32(d6+q) {
		bl = bl + 2
		bm = ec
		goto bB
	}
	h = eb
	goto b
bC:
	d7 = bn - 32
	goto bD
bE:
	d9 = bo - 32
	goto bF
bm:
	ed = br - 32
	goto bn
bo:
	eg = bs - 32
	goto bp
Q:
	ep = 28
	goto R
S:
	aj = -2
	goto T
U:
	ev = int32(1) << (uint(eu) % 32)
	goto V
x:
	if uint32(eF) < 2 {
		goto e
	}
	ak = eG
	goto u
W:
	ex = *(*int32)(unsafe.Add(a, uint32(et+ew)))
	if ex == o {
		eF = bt
		eG = ex
		goto x
	}
	goto X
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(ew+bu<<2)))
	if eC == o {
		eF = bw
		eG = eC
		goto x
	}
	goto aa
ab:
	V = eI
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	d = am
	goto f
ae:
	hE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(e)+84)))
	if ao < 0 {
		goto bG
	}
	n = ao >> 5
bH:
	if 0 < an {
		goto m
	}
	eQ = 1
	if ao&eQ != 0 {
		bB = eQ
		goto y
	}
	if base.B2i32(bx < n)|base.B2i32(n <= 0) != 0 {
		bA = an
		goto z
	}
	hF = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ao&2 != 0 {
		goto bI
	}
	bz = hF
bJ:
	if bz == A {
		bA = an
		goto z
	}
	eR = n << 1
	if eR != 0 {
		goto bK
	}
bL:
	hG = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = hG
z:
	eS = 0
	if base.B2i32(n < eS)|base.B2i32(eS < bA) != 0 {
		goto m
	}
	if uint32(n) < uint32(bx) {
		goto bM
	}
	if bx == n {
		goto bN
	}
	eU = 15
bO:
	bB = eU
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	X = n
	goto af
bG:
	n = hE
	goto bH
bI:
	bz = K + 6
	goto bJ
bK:
	base.MemoryCopy(m, A, bz, eR)
	goto bL
bM:
	eT = 0
	*(*uint16)(unsafe.Add(a, uint32(A+n<<1))) = uint16(eT)
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if hH == -124 {
		bB = eT
		goto y
	}
	goto m
bN:
	eU = -124
	goto bO
aj:
	m.StepsLeft = b - 1
	Fn11038(m, l1, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	az = r
	goto s
ag:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(hM) < uint32(d) {
		goto bP
	}
bQ:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fj
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	t = c + 8
	hW = m.G0
	f = hW - 144
	m.G0 = f
	if t == fj {
		goto g
	}
	hX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < hX {
		goto g
	}
	L = 0
	if base.B2i32(base.B2i32(Y == L)|(base.B2i32(V == L)|base.B2i32(al == L)) == L)&base.B2i32(L < d) == L {
		goto bR
	}
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(fk)
	bI = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bI
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	fl = f + 12
	fm = 0
	m.StepsLeft = b - 1
	hY = Fn8749(m, fl, V, fm, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn10601(m, fl, f+80, f+79, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hZ&4 == fm {
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fn = h0 - 4
	h1 = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = h1 - 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	if fo != 0 {
		goto n
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fp = h2 - 4
	if fp == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
n:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if as <= 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(N))) = 25837860
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if h7&4 == 0 {
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fv = h8 - 4
	h9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = h9 - 1
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	if fw != 0 {
		goto g
	}
	ia = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fx = ia - 4
	if fx == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, fx)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = f + 144
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = ib
	goto ah
bP:
	i = c + 28
	hN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eZ = d - hN
	if eZ != 1 {
		goto bU
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap == c+44 {
		goto bV
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aq == 0 {
		goto bW
	}
	if 536870911 < uint32(aq) {
		goto o
	}
	ar = 1
	e5 = aq << 2
	B = aq<<(uint(ar)%32) | base.B2i32(uint32(ar) < uint32(ar<<(uint(0-base.I32_clz(e5-ar))%32)-e5))
	C = ap
p:
	if c+44 == C {
		goto bX
	}
	fc = 1
	fd = B << (uint(fc) % 32)
	m.StepsLeft = b - 1
	fe = Fn1064(m, C, fd)
	a = m.M
	b = m.StepsLeft
	if fe != 0 {
		fh = fe
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bH&1 == 0 {
		goto bY
	}
	ff = bH & -2
	hV = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	m.StepsLeft = b - 1
	fg = Fn5610(m, hV, 2, fd, C, ff)
	a = m.M
	b = m.StepsLeft
	if fg != 0 {
		fh = fg
		goto A
	}
	D = 0
h:
	if D == 0 {
		goto ak
	}
	goto bQ
o:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if bD&1 != 0 {
		goto bZ
	}
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+74)) = uint8(hP)
	D = 0
	goto h
bU:
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = e0 + eZ
	if base.B2i32(uint32(bC) < uint32(e0))|base.B2i32(536870911 < uint32(bC)) != 0 {
		goto o
	}
	e1 = 0
	e2 = 1
	e3 = (e1 - base.I32_clz(bC<<(uint(e2)%32)-e2)) & 31
	if e3 == e1 {
		goto o
	}
	e4 = 1
	hO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = int32(uint32(e4<<(uint(e3)%32)) >> (uint(e4) % 32))
	C = hO
	goto p
bV:
	B = 64
	C = ap
	goto p
bW:
	B = 1
	C = ap
	goto p
bZ:
	m.StepsLeft = b - 1
	Fn6732(m, bD&-2)
	a = m.M
	b = m.StepsLeft
	D = 0
	goto h
B:
	D = fi
	goto h
bX:
	e6 = B << 1
	m.StepsLeft = b - 1
	e7 = Fn1061(m, e6)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		goto b0
	}
	fa = C
	bG = e7
b1:
	hT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fb = hT << 1
	if fb != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bG
	D = 1
	goto h
b0:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if bE&1 == 0 {
		goto b4
	}
	e8 = bE & -2
	hR = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	bF = 0
	m.StepsLeft = b - 1
	e9 = Fn5610(m, hR, bF, e6, bF, e8)
	a = m.M
	b = m.StepsLeft
	if e9 == bF {
		fi = 0
		goto B
	}
	hS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fa = hS
	bG = e9
	goto b1
b4:
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+73)) = uint8(hQ)
	D = 0
	goto h
b2:
	base.MemoryCopy(m, bG, fa, fb)
	goto b3
A:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fh
	fi = fc
	goto B
bY:
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+73)) = uint8(hU)
	D = 0
	goto h
bR:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto g
bS:
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(f)+84)))
	if at < 0 {
		goto b5
	}
	u = at >> 5
b6:
	if 0 < as {
		goto q
	}
	fq = 1
	if at&fq != 0 {
		bL = fq
		goto C
	}
	if base.B2i32(d < u)|base.B2i32(u <= 0) != 0 {
		bK = as
		goto D
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if at&2 != 0 {
		goto b7
	}
	bJ = h4
b8:
	if bJ == Y {
		bK = as
		goto D
	}
	fr = u << 1
	if fr != 0 {
		goto b9
	}
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = h5
D:
	fs = 0
	if base.B2i32(u < fs)|base.B2i32(fs < bK) != 0 {
		goto q
	}
	if uint32(u) < uint32(d) {
		goto cb
	}
	if d == u {
		goto cc
	}
	fu = 15
cd:
	bL = fu
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	goto bT
b5:
	u = h3
	goto b6
b7:
	bJ = N + 6
	goto b8
b9:
	base.MemoryCopy(m, Y, bJ, fr)
	goto ca
cb:
	ft = 0
	*(*uint16)(unsafe.Add(a, uint32(Y+u<<1))) = uint16(ft)
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if h6 == -124 {
		bL = ft
		goto C
	}
	goto q
cc:
	fu = -124
	goto cd
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	bN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	if d == O {
		av = O
		goto E
	}
	fy = 0
	if d != 1 {
		goto ce
	}
	fG = O
	fH = fy
cf:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bN+fH<<1))))
	if uint32((bS-97)&65535) < 26 {
		goto cg
	}
	fI = bS
ch:
	av = (fI&65535 ^ base.I32_rotl(fG, int32(5))) * -1640531527
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ic == 0 {
		G = O
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	fK = 32 - fJ
	if Z != 0 {
		goto ci
	}
	fL = 0
cj:
	bT = Z + fL<<2
	fM = -2
	fN = av * -1640531527
	if uint32(fN) <= 1 {
		goto ck
	}
	aw = fN & fM
cl:
	fO = int32(uint32(aw) >> (uint(fJ) % 32))
	fP = fO << 2
	bU = bT + fP
	fQ = *(*int32)(unsafe.Add(a, uint32(Z+fP)))
	if fQ == 0 {
		G = bU
		goto j
	}
	if aw == fQ&-2 {
		goto cm
	}
cn:
	gn = -1
	gp = int32(int64(gn<<(uint(fK)%32)) ^ int64(gn))
	gq = gp & (fO + 1)
	gr = gq << 2
	gs = bT + gr
	gt = *(*int32)(unsafe.Add(a, uint32(Z+gr)))
	if gt == 0 {
		G = gs
		goto j
	}
	gu = gt
	cd = 2
	gv = gq
	ce = gs
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == gu&-2 {
		goto cp
	}
cq:
	g2 = (cd + gv) & gp
	g3 = g2 << 2
	g4 = bT + g3
	g5 = *(*int32)(unsafe.Add(a, uint32(Z+g3)))
	if g5 != 0 {
		gu = g5
		cd = cd + 1
		gv = g2
		ce = g4
		goto co
	}
	G = g4
j:
	io = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn3402(m, l1, io)
	a = m.M
	b = m.StepsLeft
	ip = *(*int32)(unsafe.Add(a, uint32(G)))
	az = ip
	goto s
ce:
	fz = O
	au = bN
	fA = fy
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(au+2))))
	if uint32((bO-97)&65535) < 26 {
		goto cs
	}
	fB = bO
ct:
	fC = 65535
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if uint32((bP-97)&fC) < 26 {
		goto cu
	}
	fD = bP
cv:
	fE = 5
	fF = -1640531527
	bQ = (fB&fC ^ base.I32_rotl((fD&65535^base.I32_rotl(fz, fE))*fF, fE)) * fF
	bR = fA + 2
	if d&-2 != bR {
		fz = bQ
		au = au + 4
		fA = bR
		goto cr
	}
	if d&1 == 0 {
		av = bQ
		goto E
	}
	fG = bQ
	fH = bR
	goto cf
cs:
	fB = bO - 32
	goto ct
cu:
	fD = bP - 32
	goto cv
cg:
	fI = bS - 32
	goto ch
ci:
	fL = int32(1) << (uint(fK) % 32)
	goto cj
ck:
	aw = fM
	goto cl
cm:
	ax = *(*int32)(unsafe.Add(a, uint32(bU)))
	P = c + 8
	v = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	id = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if v != id {
		j = 0
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fR&64 != 0 {
		goto cw
	}
	E = ie
cx:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if fR&1024 != 0 {
		goto cy
	}
	b4 = 1
	if fS&b4 != 0 {
		goto cz
	}
	if v == 0 {
		j = b4
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(P)))
	b9 = E
	ca = ii
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if uint32((cb-97)&65535) < 26 {
		goto cB
	}
	gf = cb
cC:
	gg = 65535
	gh = gf & gg
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if uint32((cc-97)&gg) < 26 {
		goto cD
	}
	gi = cc
cE:
	gj = gi & 65535
	gk = base.B2i32(gh == gj)
	if gj != gh {
		j = gk
		goto c
	}
	gl = 2
	gm = b9 + gl
	if uint32(gm) < uint32(E+v<<1) {
		b9 = gm
		ca = ca + gl
		goto cA
	}
	j = gk
c:
	if j != 0 {
		G = bU
		goto j
	}
	goto cn
cw:
	E = ax + 8
	goto cx
cy:
	fT = E + v
	bV = 1
	if fS&bV != 0 {
		goto cF
	}
	if v == 0 {
		j = bV
		goto c
	}
	ih = *(*int32)(unsafe.Add(a, uint32(P)))
	b0 = E
	b1 = ih
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if uint32((b2-97)&65535) < 26 {
		goto cH
	}
	f2 = b2
cI:
	f3 = f2 & 65535
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if uint32((b3-97)&255) < 26 {
		goto cJ
	}
	f4 = b3
cK:
	f5 = f4 & 255
	f6 = base.B2i32(f3 == f5)
	if f5 != f3 {
		j = f6
		goto c
	}
	f7 = b0 + 1
	if uint32(f7) < uint32(fT) {
		b0 = f7
		b1 = b1 + 2
		goto cG
	}
	j = f6
	goto c
cF:
	if v == 0 {
		j = bV
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(P)))
	bW = E
	bX = ig
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if uint32((bY-97)&255) < 26 {
		goto cM
	}
	fU = bY
cN:
	fV = 255
	fW = fU & fV
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if uint32((bZ-97)&fV) < 26 {
		goto cO
	}
	fX = bZ
cP:
	fY = fX & 255
	fZ = base.B2i32(fW == fY)
	if fY != fW {
		j = fZ
		goto c
	}
	f0 = 1
	f1 = bW + f0
	if uint32(f1) < uint32(fT) {
		bW = f1
		bX = bX + f0
		goto cL
	}
	j = fZ
	goto c
cM:
	fU = bY - 32
	goto cN
cO:
	fX = bZ - 32
	goto cP
cH:
	f2 = b2 - 32
	goto cI
cJ:
	f4 = b3 - 32
	goto cK
cz:
	if v == 0 {
		j = b4
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(P)))
	b5 = E
	b6 = f8
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if uint32((b7-97)&65535) < 26 {
		goto cR
	}
	f9 = b7
cS:
	ga = f9 & 65535
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if uint32((b8-97)&255) < 26 {
		goto cT
	}
	gb = b8
cU:
	gc = gb & 255
	gd = base.B2i32(ga == gc)
	if gc != ga {
		j = gd
		goto c
	}
	ge = b6 + 1
	if uint32(ge) < uint32(f8+v) {
		b5 = b5 + 2
		b6 = ge
		goto cQ
	}
	j = gd
	goto c
cR:
	f9 = b7 - 32
	goto cS
cT:
	gb = b8 - 32
	goto cU
cB:
	gf = cb - 32
	goto cC
cD:
	gi = cc - 32
	goto cE
cp:
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	Q = c + 8
	w = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if w != ij {
		k = 0
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gw&64 != 0 {
		goto cV
	}
	F = ik
cW:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if gw&1024 != 0 {
		goto cX
	}
	co = 1
	if gx&co != 0 {
		goto cY
	}
	if w == 0 {
		k = co
		goto d
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	ct = F
	cu = in
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if uint32((cv-97)&65535) < 26 {
		goto c0
	}
	gU = cv
c1:
	gV = 65535
	gW = gU & gV
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if uint32((cw-97)&gV) < 26 {
		goto c2
	}
	gX = cw
c3:
	gY = gX & 65535
	gZ = base.B2i32(gW == gY)
	if gY != gW {
		k = gZ
		goto d
	}
	g0 = 2
	g1 = ct + g0
	if uint32(g1) < uint32(F+w<<1) {
		ct = g1
		cu = cu + g0
		goto cZ
	}
	k = gZ
d:
	if k != 0 {
		G = ce
		goto j
	}
	goto cq
cV:
	F = ay + 8
	goto cW
cX:
	gy = F + w
	cf = 1
	if gx&cf != 0 {
		goto c4
	}
	if w == 0 {
		k = cf
		goto d
	}
	im = *(*int32)(unsafe.Add(a, uint32(Q)))
	ck = F
	cl = im
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	if uint32((cm-97)&65535) < 26 {
		goto c6
	}
	gH = cm
c7:
	gI = gH & 65535
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if uint32((cn-97)&255) < 26 {
		goto c8
	}
	gJ = cn
c9:
	gK = gJ & 255
	gL = base.B2i32(gI == gK)
	if gK != gI {
		k = gL
		goto d
	}
	gM = ck + 1
	if uint32(gM) < uint32(gy) {
		ck = gM
		cl = cl + 2
		goto c5
	}
	k = gL
	goto d
c4:
	if w == 0 {
		k = cf
		goto d
	}
	il = *(*int32)(unsafe.Add(a, uint32(Q)))
	cg = F
	ch = il
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if uint32((ci-97)&255) < 26 {
		goto db
	}
	gz = ci
dc:
	gA = 255
	gB = gz & gA
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if uint32((cj-97)&gA) < 26 {
		goto dd
	}
	gC = cj
de:
	gD = gC & 255
	gE = base.B2i32(gB == gD)
	if gD != gB {
		k = gE
		goto d
	}
	gF = 1
	gG = cg + gF
	if uint32(gG) < uint32(gy) {
		cg = gG
		ch = ch + gF
		goto da
	}
	k = gE
	goto d
db:
	gz = ci - 32
	goto dc
dd:
	gC = cj - 32
	goto de
c6:
	gH = cm - 32
	goto c7
c8:
	gJ = cn - 32
	goto c9
cY:
	if w == 0 {
		k = co
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(Q)))
	cp = F
	cq = gN
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if uint32((cr-97)&65535) < 26 {
		goto dg
	}
	gO = cr
dh:
	gP = gO & 65535
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if uint32((cs-97)&255) < 26 {
		goto di
	}
	gQ = cs
dj:
	gR = gQ & 255
	gS = base.B2i32(gP == gR)
	if gR != gP {
		k = gS
		goto d
	}
	gT = cq + 1
	if uint32(gT) < uint32(gN+w) {
		cp = cp + 2
		cq = gT
		goto df
	}
	k = gS
	goto d
dg:
	gO = cr - 32
	goto dh
di:
	gQ = cs - 32
	goto dj
c0:
	gU = cv - 32
	goto c1
c2:
	gX = cw - 32
	goto c3
}
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var da, b, u, y, db, aR, E, dc, z, dd, v, de, df, aS, aT, aU int32
	var dg, aV, aW, aX, aY, dh, aZ, a0, ad, di, a1, a2, a3, a4, a5, ae int32
	var dj, a6, dk, a7, a8, dl, a9, dm, F, af, dn, ag, do, dp, dq, dr int32
	var w, ds, dt, ba, bb, bc, du, bd, be, bf, bg, dv, bh, bi, ah, dw int32
	var bj, bk, dx, dy, bl, bm, ai, bn, G, dz, bo, bp, bq, br, dA, bs int32
	var dB, A, dC, dD, bt, dE, dF, x, dG, dH, bu, bv, bw, dI, bx, by int32
	var bz, bA, dJ, bB, bC, aj, dK, bD, bE, dL, dM, bF, bG, ak, bH, H int32
	var dN, bI, bJ, bK, bL, dO, bM, dP, dQ, dR, dS, s int32
	var j, h, B, i, bN, dT, q, r, c, dU, dV, dW, bO, dX, al, I int64
	var am, J, dY, bP, bQ, bR, bS, dZ, bT, bU, bV, bW, an, ao, bX, bY int64
	var bZ, b0, b1, b2, d0, d1, ap, l, t, b3, b4, K, b5, d, d2, d3 int64
	var d4, b6, d5, aq, L, ar, N, d6, b7, b8, b9, ca, d7, cb, cc, cd int64
	var ce, as, at, cf, cg, ch, ci, cj, ck, d8, d9, au, n, C, av, cl int64
	var cm, O, cn, aw, co, cp, ax, cq, ea, P, cr, cs, eb, ct, Q, ec int64
	var ed, k, e, ee, ef, eg, cu, eh, ay, R, az, S, ei, cv, cw, cx int64
	var cy, ej, cz, cA, cB, cC, aA, aB, cD, cE, cF, cG, cH, cI, ek, el int64
	var aC, o, aD, aE, aF, cJ, cK, T, cL, f, em, en, eo, cM, ep, aG int64
	var U, aH, V, eq, cN, cO, cP, cQ, er, cR, cS, cT, cU, aI, aJ, cV int64
	var cW, cX, cY, cZ, c0, es, et, aK, p, aL, aM, aN, c1, c2, W, c3 int64
	var D, X, Y, Z, aa, aO, eu, ev, ew, ex, ey, ez, eA, eB, eC, c4 int64
	var c5, c6, aP, ab, eD, eE, eF, eG, eH, eI, eJ, eK, c7, c8, c9, aQ int64
	var ac, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0 int64
	da = m.G0
	b = da - 208
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = -1
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if i < 0 {
		q = B
		goto f
	}
	if base.B2i32(i == 0) == 0 {
		goto g
	}
	if h < 0 {
		q = B
		goto f
	}
	if h != 0 {
		goto g
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if bN < 0 {
		q = B
		goto f
	}
	if bN != 0 {
		goto g
	}
	if j < 0 {
		q = B
		goto f
	}
	if j != 0 {
		goto g
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if dT < 0 {
		q = B
		goto f
	}
g:
	q = 1
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	switch l7 - 2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	f = base.I64_extend_i32_u(l6)
	switch int32(3) {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 208
	m.StepsLeft = g
	return s
h:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	if base.B2i32(base.B2i32(D|X|Z == aO)&F == af)|base.B2i32(D < aO) == af {
		goto B
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = g - 1
	do = Fn7809(m, l0, l5, l3, b+136, ag, b+16)
	a = m.M
	g = m.StepsLeft
	if do == ag {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dp
	ev = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ey
	dq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dq == 0 {
		goto C
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	bq = b + 48
	br = b + 168
	m.StepsLeft = g - 1
	dA = Fn8284(m, l0, l4, bq, br)
	a = m.M
	g = m.StepsLeft
	if dA == bp {
		goto i
	}
	bs = 0
	m.StepsLeft = g - 1
	dB = Fn8292(m, l0, br, l4, bq, bs, b+88)
	a = m.M
	g = m.StepsLeft
	if dB == bs {
		goto i
	}
n:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	m.StepsLeft = g - 1
	dC = Fn7809(m, l0, l5, l3, b+104, A, b+36)
	a = m.M
	g = m.StepsLeft
	if dC == A {
		s = A
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	eD = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = eG
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dE == bt {
		goto D
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bJ
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	bK = b + 48
	bL = b + 168
	m.StepsLeft = g - 1
	dO = Fn8284(m, l0, l4, bK, bL)
	a = m.M
	g = m.StepsLeft
	if dO == bJ {
		goto i
	}
	bM = 0
	m.StepsLeft = g - 1
	dP = Fn8292(m, l0, bL, l4, bK, bM, b+16)
	a = m.M
	g = m.StepsLeft
	if dP == bM {
		s = A
		goto e
	}
E:
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l9))) = Y
	eL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l9)+16)) = eL
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l9)+24)) = dQ
	eM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eM
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dR
	eN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l9)+36)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l9)+28)) = eS
	dS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l9)+76)) = dS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l9)+68)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l9)+60)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l9)+52)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l9)+44)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l9)+104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l9)+96)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l9)+88)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l9)+80)) = e0
	s = 1
	goto e
r:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	y = b + 88
	m.StepsLeft = g - 1
	db = Fn7809(m, l0, l5, l3, b+168, u, y)
	a = m.M
	g = m.StepsLeft
	if db == u {
		s = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	co = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aR = 16
	E = b + aR
	dc = m.G0
	z = dc - aR
	m.G0 = z
	dd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	v = *(*int32)(unsafe.Add(a, uint32(y)))
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = base.I32_rem_s(v, int32(100))
	if df != 0 {
		goto F
	}
	aS = 15
G:
	if aS&v != 0 {
		goto H
	}
	aT = 25534708
I:
	aU = 4
	dg = *(*int32)(unsafe.Add(a, uint32(de<<2+aT-aU)))
	aV = v - 1601
	aW = 400
	aX = base.I32_div_s(aV, aW)
	aY = v - 1901
	dh = base.I32_div_s(aY, int32(-100))
	aZ = v - 1969
	a0 = base.I32_div_s(aZ, aU)
	ad = 31
	di = base.I32_rem_s(aY, int32(100))
	cp = base.I64_extend_i32_s(dd + (v*365 + dg + aX + dh + a0) + (aV-aX*aW)>>(uint(ad)%32) + int32(uint32(di)>>(uint(ad)%32)) + (aZ-a0<<2)>>(uint(ad)%32) - 719051)
	ax = cp + co
	cq = 0
	m.StepsLeft = g - 1
	Fn580(m, z, ax, ax>>63, 86400000, cq)
	a = m.M
	g = m.StepsLeft
	if base.B2i32(co < cq)^base.B2i32(ax < cp) != 0 {
		goto o
	}
	ea = *(*int64)(unsafe.Add(a, uint32(z)+8))
	P = *(*int64)(unsafe.Add(a, uint32(z)))
	if ea != P>>63 {
		goto o
	}
	cr = 1000
	cs = base.I64_div_s(P, cr)
	if uint64(cs+(P-cs*cr)>>63+8640000086400) < 17280000172800 {
		goto J
	}
o:
	a1 = 0
	m.StepsLeft = g - 1
	Fn1069(m, l0, 753, a1)
	a = m.M
	g = m.StepsLeft
	a9 = a1
K:
	m.G0 = z + 16
	if a9 == 0 {
		s = u
		goto e
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	m.StepsLeft = g - 1
	dm = Fn7815(m, l0, l5, y, E, 4, b+48)
	a = m.M
	g = m.StepsLeft
	if dm == 0 {
		s = u
		goto e
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	k = ec + ed
	e = base.I64_extend_i32_u(l6)
	switch int32(3) {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = base.I64_extend_i32_u(l6)
	switch int32(3) {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c = base.I64_extend_i32_u(l6)
	switch int32(3) {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	b3 = c * q
	if l8 != 0 {
		goto am
	}
	b4 = t
an:
	K = c*l + b4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	b5 = K + b3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	D = K
	X = 0
	Y = K
	Z = 0
	aa = b5
	F = 1
	goto h
j:
	l = ap
	goto a
ad:
	d0 = base.I64_rem_s(i, c)
	d1 = base.I64_div_s(i, c)
	ap = base.I64_extend_i32_u(base.B2i32(0 < d0)) + d1
	goto j
al:
	if i <= 0 {
		goto ao
	}
	an = 1
ap:
	ao = base.I64_div_s(i, c)
	bX = i - ao*c
	bY = bX >> 63
	bZ = (bX ^ bY - bY) << 1
	if uint64(c) < uint64(bZ) {
		goto aq
	}
	b0 = 0
ar:
	if c == bZ {
		goto as
	}
	b1 = 0
at:
	if base.I32_wrap_i64(ao)&1 != 0 {
		goto au
	}
	b2 = 0
av:
	l = b0 + ao + b2
	goto a
ak:
	dZ = base.I64_div_s(i, c)
	if i <= 0 {
		goto aw
	}
	bT = 1
ax:
	bU = base.I64_rem_s(i, c)
	bV = bU >> 63
	if uint64(c) < uint64((bU^bV-bV)<<1) {
		goto ay
	}
	bW = 0
az:
	l = dZ + bW
	goto a
aj:
	dY = base.I64_div_s(i, c)
	if i <= 0 {
		goto aA
	}
	bP = 1
aB:
	bQ = base.I64_rem_s(i, c)
	bR = bQ >> 63
	if uint64(c) <= uint64((bQ^bR-bR)<<1) {
		goto aC
	}
	bS = 0
aD:
	l = dY + bS
	goto a
ai:
	am = base.I64_div_s(i, c)
	J = base.I64_rem_s(i, c)
	if J < 0 {
		goto aE
	}
	if J == 0 {
		ap = am
		goto j
	}
	l = am + base.I64_extend_i32_u(base.B2i32(uint64(c) < uint64(J<<1)))
	goto a
ah:
	al = base.I64_div_s(i, c)
	I = base.I64_rem_s(i, c)
	if 0 < I {
		goto aF
	}
	if 0 <= I {
		ap = al
		goto j
	}
	l = al - base.I64_extend_i32_u(base.B2i32(uint64(c) < uint64(0-I<<1)))
	goto a
ag:
	dX = base.I64_div_s(i, c)
	l = dX
	goto a
af:
	dW = base.I64_div_s(i, c)
	bO = base.I64_rem_s(i, c)
	l = dW + bO>>63 + base.I64_extend_i32_u(base.B2i32(0 < bO))
	goto a
ae:
	dU = base.I64_div_s(i, c)
	dV = base.I64_rem_s(i, c)
	l = dU + dV>>63
	goto a
aF:
	l = al + base.I64_extend_i32_u(base.B2i32(uint64(c) <= uint64(I<<1)))
	goto a
aE:
	l = am - base.I64_extend_i32_u(base.B2i32(uint64(c) <= uint64(0-J<<1)))
	goto a
aA:
	bP = -1
	goto aB
aC:
	bS = bP
	goto aD
aw:
	bT = -1
	goto ax
ay:
	bW = bT
	goto az
ao:
	an = -1
	goto ap
aq:
	b0 = an
	goto ar
as:
	b1 = an
	goto at
au:
	b2 = b1
	goto av
am:
	b4 = b3
	goto an
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	cl = d * q
	if l8 != 0 {
		goto aG
	}
	cm = C
aH:
	O = d*n + cm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	cn = O + cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	D = av
	X = O
	Y = O
	Z = 0
	aa = cn
	F = 1
	goto h
k:
	n = au
	goto b
U:
	d8 = base.I64_rem_s(h, d)
	d9 = base.I64_div_s(h, d)
	au = base.I64_extend_i32_u(base.B2i32(0 < d8)) + d9
	goto k
ac:
	if h <= 0 {
		goto aI
	}
	as = 1
aJ:
	at = base.I64_div_s(h, d)
	cf = h - at*d
	cg = cf >> 63
	ch = (cf ^ cg - cg) << 1
	if uint64(d) < uint64(ch) {
		goto aK
	}
	ci = 0
aL:
	if d == ch {
		goto aM
	}
	cj = 0
aN:
	if base.I32_wrap_i64(at)&1 != 0 {
		goto aO
	}
	ck = 0
aP:
	n = ci + at + ck
	goto b
ab:
	d7 = base.I64_div_s(h, d)
	if h <= 0 {
		goto aQ
	}
	cb = 1
aR:
	cc = base.I64_rem_s(h, d)
	cd = cc >> 63
	if uint64(d) < uint64((cc^cd-cd)<<1) {
		goto aS
	}
	ce = 0
aT:
	n = d7 + ce
	goto b
aa:
	d6 = base.I64_div_s(h, d)
	if h <= 0 {
		goto aU
	}
	b7 = 1
aV:
	b8 = base.I64_rem_s(h, d)
	b9 = b8 >> 63
	if uint64(d) <= uint64((b8^b9-b9)<<1) {
		goto aW
	}
	ca = 0
aX:
	n = d6 + ca
	goto b
Z:
	ar = base.I64_div_s(h, d)
	N = base.I64_rem_s(h, d)
	if N < 0 {
		goto aY
	}
	if N == 0 {
		au = ar
		goto k
	}
	n = ar + base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(N<<1)))
	goto b
Y:
	aq = base.I64_div_s(h, d)
	L = base.I64_rem_s(h, d)
	if 0 < L {
		goto aZ
	}
	if 0 <= L {
		au = aq
		goto k
	}
	n = aq - base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(0-L<<1)))
	goto b
X:
	d5 = base.I64_div_s(h, d)
	n = d5
	goto b
W:
	d4 = base.I64_div_s(h, d)
	b6 = base.I64_rem_s(h, d)
	n = d4 + b6>>63 + base.I64_extend_i32_u(base.B2i32(0 < b6))
	goto b
V:
	d2 = base.I64_div_s(h, d)
	d3 = base.I64_rem_s(h, d)
	n = d2 + d3>>63
	goto b
aZ:
	n = aq + base.I64_extend_i32_u(base.B2i32(uint64(d) <= uint64(L<<1)))
	goto b
aY:
	n = ar - base.I64_extend_i32_u(base.B2i32(uint64(d) <= uint64(0-N<<1)))
	goto b
aU:
	b7 = -1
	goto aV
aW:
	ca = b7
	goto aX
aQ:
	cb = -1
	goto aR
aS:
	ce = cb
	goto aT
aI:
	as = -1
	goto aJ
aK:
	ci = as
	goto aL
aM:
	cj = as
	goto aN
aO:
	ck = cj
	goto aP
aG:
	cm = cl
	goto aH
F:
	aS = 3
	goto G
H:
	aT = 25534656
	goto I
J:
	eb = base.I64_div_u_s(P+46387767571200000, int64(86400000))
	a2 = 3
	a3 = base.I32_wrap_i64(eb)<<2 | a2
	a4 = 146097
	a5 = base.I32_div_u_s(a3, a4)
	ct = base.I64_extend_i32_u(a3-a5*a4|a2) * 2939745
	ae = base.I32_wrap_i64(ct)
	dj = base.B2i32(3598247879 < uint32(ae))
	*(*int32)(unsafe.Add(a, uint32(E))) = a5*100 + base.I32_wrap_i64(int64(uint64(ct)>>32)) + dj - 1468000
	a6 = 1
	dk = base.I32_div_u_s(ae, int32(11758980))
	a7 = dk*2141 + 132377
	if 3598247879 < uint32(ae) {
		goto a0
	}
	a8 = a6
a1:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = int32(uint32(a7)>>16) + a8
	dl = base.I32_div_u_s(a7&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dl + 1
	a9 = a6
	goto K
a0:
	a8 = -11
	goto a1
c:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	cJ = q * e
	if l8 != 0 {
		goto a2
	}
	cK = aD
a3:
	T = e*o + cK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	cL = cJ + T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	D = aF
	X = aE
	Y = T
	Z = T
	aa = cL
	F = 1
	goto h
l:
	o = aC
	goto c
L:
	ek = base.I64_rem_s(k, e)
	el = base.I64_div_s(k, e)
	aC = base.I64_extend_i32_u(base.B2i32(0 < ek)) + el
	goto l
T:
	if k <= 0 {
		goto a4
	}
	aA = 1
a5:
	aB = base.I64_div_s(k, e)
	cD = k - aB*e
	cE = cD >> 63
	cF = (cD ^ cE - cE) << 1
	if uint64(e) < uint64(cF) {
		goto a6
	}
	cG = 0
a7:
	if e == cF {
		goto a8
	}
	cH = 0
a9:
	if base.I32_wrap_i64(aB)&1 != 0 {
		goto ba
	}
	cI = 0
bb:
	o = cG + aB + cI
	goto c
S:
	ej = base.I64_div_s(k, e)
	if k <= 0 {
		goto bc
	}
	cz = 1
bd:
	cA = base.I64_rem_s(k, e)
	cB = cA >> 63
	if uint64(e) < uint64((cA^cB-cB)<<1) {
		goto be
	}
	cC = 0
bf:
	o = ej + cC
	goto c
R:
	ei = base.I64_div_s(k, e)
	if k <= 0 {
		goto bg
	}
	cv = 1
bh:
	cw = base.I64_rem_s(k, e)
	cx = cw >> 63
	if uint64(e) <= uint64((cw^cx-cx)<<1) {
		goto bi
	}
	cy = 0
bj:
	o = ei + cy
	goto c
Q:
	az = base.I64_div_s(k, e)
	S = base.I64_rem_s(k, e)
	if S < 0 {
		goto bk
	}
	if S == 0 {
		aC = az
		goto l
	}
	o = az + base.I64_extend_i32_u(base.B2i32(uint64(e) < uint64(S<<1)))
	goto c
P:
	ay = base.I64_div_s(k, e)
	R = base.I64_rem_s(k, e)
	if 0 < R {
		goto bl
	}
	if 0 <= R {
		aC = ay
		goto l
	}
	o = ay - base.I64_extend_i32_u(base.B2i32(uint64(e) < uint64(0-R<<1)))
	goto c
O:
	eh = base.I64_div_s(k, e)
	o = eh
	goto c
N:
	eg = base.I64_div_s(k, e)
	cu = base.I64_rem_s(k, e)
	o = eg + cu>>63 + base.I64_extend_i32_u(base.B2i32(0 < cu))
	goto c
M:
	ee = base.I64_div_s(k, e)
	ef = base.I64_rem_s(k, e)
	o = ee + ef>>63
	goto c
bl:
	o = ay + base.I64_extend_i32_u(base.B2i32(uint64(e) <= uint64(R<<1)))
	goto c
bk:
	o = az - base.I64_extend_i32_u(base.B2i32(uint64(e) <= uint64(0-S<<1)))
	goto c
bg:
	cv = -1
	goto bh
bi:
	cy = cv
	goto bj
bc:
	cz = -1
	goto bd
be:
	cC = cz
	goto bf
a4:
	aA = -1
	goto a5
a6:
	cG = aA
	goto a7
a8:
	cH = aA
	goto a9
ba:
	cI = cH
	goto bb
a2:
	cK = cJ
	goto a3
d:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	c1 = q * f
	if l8 != 0 {
		goto bm
	}
	c2 = 0
bn:
	W = f*p + c2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	c3 = W + c1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	D = aN
	X = aM
	Y = W
	Z = aL
	aa = c3
	F = base.B2i32(W == 0)
	goto h
m:
	p = aK
	goto d
s:
	es = base.I64_rem_s(j, f)
	et = base.I64_div_s(j, f)
	aK = base.I64_extend_i32_u(base.B2i32(0 < es)) + et
	goto m
A:
	if j <= 0 {
		goto bo
	}
	aI = 1
bp:
	aJ = base.I64_div_s(j, f)
	cV = j - aJ*f
	cW = cV >> 63
	cX = (cV ^ cW - cW) << 1
	if uint64(f) < uint64(cX) {
		goto bq
	}
	cY = 0
br:
	if f == cX {
		goto bs
	}
	cZ = 0
bt:
	if base.I32_wrap_i64(aJ)&1 != 0 {
		goto bu
	}
	c0 = 0
bv:
	p = cY + aJ + c0
	goto d
z:
	er = base.I64_div_s(j, f)
	if j <= 0 {
		goto bw
	}
	cR = 1
bx:
	cS = base.I64_rem_s(j, f)
	cT = cS >> 63
	if uint64(f) < uint64((cS^cT-cT)<<1) {
		goto by
	}
	cU = 0
bz:
	p = er + cU
	goto d
y:
	eq = base.I64_div_s(j, f)
	if j <= 0 {
		goto bA
	}
	cN = 1
bB:
	cO = base.I64_rem_s(j, f)
	cP = cO >> 63
	if uint64(f) <= uint64((cO^cP-cP)<<1) {
		goto bC
	}
	cQ = 0
bD:
	p = eq + cQ
	goto d
x:
	aH = base.I64_div_s(j, f)
	V = base.I64_rem_s(j, f)
	if V < 0 {
		goto bE
	}
	if V == 0 {
		aK = aH
		goto m
	}
	p = aH + base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(V<<1)))
	goto d
w:
	aG = base.I64_div_s(j, f)
	U = base.I64_rem_s(j, f)
	if 0 < U {
		goto bF
	}
	if 0 <= U {
		aK = aG
		goto m
	}
	p = aG - base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(0-U<<1)))
	goto d
v:
	ep = base.I64_div_s(j, f)
	p = ep
	goto d
u:
	eo = base.I64_div_s(j, f)
	cM = base.I64_rem_s(j, f)
	p = eo + cM>>63 + base.I64_extend_i32_u(base.B2i32(0 < cM))
	goto d
t:
	em = base.I64_div_s(j, f)
	en = base.I64_rem_s(j, f)
	p = em + en>>63
	goto d
bF:
	p = aG + base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(U<<1)))
	goto d
bE:
	p = aH - base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(0-V<<1)))
	goto d
bA:
	cN = -1
	goto bB
bC:
	cQ = cN
	goto bD
bw:
	cR = -1
	goto bx
by:
	cU = cR
	goto bz
bo:
	aI = -1
	goto bp
bq:
	cY = aI
	goto br
bs:
	cZ = aI
	goto bt
bu:
	c0 = cZ
	goto bv
bm:
	c2 = c1
	goto bn
i:
	s = 0
	goto e
B:
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	goto n
C:
	ez = int64(*(*int32)(unsafe.Add(a, uint32(b)+72)))
	eA = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	eB = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	eC = int64(*(*int32)(unsafe.Add(a, uint32(b)+68)))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dt = base.I32_rem_s(w, int32(100))
	if dt != 0 {
		goto bG
	}
	ba = 15
bH:
	if ba&w != 0 {
		goto bI
	}
	bb = 25534708
bJ:
	bc = 4
	du = *(*int32)(unsafe.Add(a, uint32(ds<<2+bb-bc)))
	bd = w - 1601
	be = 400
	bf = base.I32_div_s(bd, be)
	bg = w - 1901
	dv = base.I32_div_s(bg, int32(-100))
	bh = w - 1969
	bi = base.I32_div_s(bh, bc)
	ah = 31
	dw = base.I32_rem_s(bg, int32(100))
	c4 = ez + (eA*60000 + eB*3600000 + eC*1000) + base.I64_extend_i32_s(dr+(w*365+du+bf+dv+bi)+(bd-bf*be)>>(uint(ah)%32)+int32(uint32(dw)>>(uint(ah)%32))+(bh-bi<<2)>>(uint(ah)%32)-719051)*86400000
	c5 = 1000
	c6 = base.I64_div_s(c4, c5)
	aP = c4 - c6*c5
	bj = base.I32_wrap_i64(aP)
	if aP < 0 {
		goto bK
	}
	bk = bj
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = dx + dy*1000
	bm = 0
	if bm < bl {
		goto bM
	}
	ai = bm
bN:
	if 999999 <= ai {
		goto bO
	}
	bn = ai
bP:
	G = bk*1000000 + bn
	dz = base.B2i32(999999999 < uint32(G))
	if 999999999 < uint32(G) {
		goto bQ
	}
	bo = G
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(dz) + (aP>>63 + c6)
	goto n
bG:
	ba = 3
	goto bH
bI:
	bb = 25534656
	goto bJ
bK:
	bk = bj + 1000
	goto bL
bM:
	ai = bl
	goto bN
bO:
	bn = 999999
	goto bP
bQ:
	bo = G - 1000000000
	goto bR
D:
	eH = int64(*(*int32)(unsafe.Add(a, uint32(b)+72)))
	eI = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	eJ = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	eK = int64(*(*int32)(unsafe.Add(a, uint32(b)+68)))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dH = base.I32_rem_s(x, int32(100))
	if dH != 0 {
		goto bS
	}
	bu = 15
bT:
	if bu&x != 0 {
		goto bU
	}
	bv = 25534708
bV:
	bw = 4
	dI = *(*int32)(unsafe.Add(a, uint32(dG<<2+bv-bw)))
	bx = x - 1601
	by = 400
	bz = base.I32_div_s(bx, by)
	bA = x - 1901
	dJ = base.I32_div_s(bA, int32(-100))
	bB = x - 1969
	bC = base.I32_div_s(bB, bw)
	aj = 31
	dK = base.I32_rem_s(bA, int32(100))
	c7 = eH + (eI*60000 + eJ*3600000 + eK*1000) + base.I64_extend_i32_s(dF+(x*365+dI+bz+dJ+bC)+(bx-bz*by)>>(uint(aj)%32)+int32(uint32(dK)>>(uint(aj)%32))+(bB-bC<<2)>>(uint(aj)%32)-719051)*86400000
	c8 = 1000
	c9 = base.I64_div_s(c7, c8)
	aQ = c7 - c9*c8
	bD = base.I32_wrap_i64(aQ)
	if aQ < 0 {
		goto bW
	}
	bE = bD
bX:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bF = dL + dM*1000
	bG = 0
	if bG < bF {
		goto bY
	}
	ak = bG
bZ:
	if 999999 <= ak {
		goto b0
	}
	bH = ak
b1:
	H = bE*1000000 + bH
	dN = base.B2i32(999999999 < uint32(H))
	if 999999999 < uint32(H) {
		goto b2
	}
	bI = H
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(dN) + (aQ>>63 + c9)
	goto E
bS:
	bu = 3
	goto bT
bU:
	bv = 25534656
	goto bV
bW:
	bE = bD + 1000
	goto bX
bY:
	ak = bF
	goto bZ
b0:
	bH = 999999
	goto b1
b2:
	bI = H - 1000000000
	goto b3
}
func Fn8579(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, by, c, bz, G, bA, bB, bC, H, bD, I, J, K, bE, bF, bG int32
	var bH, L, bI, N, bJ, O, P, bK, Q, R, S, bL, bM, bN, bO, T int32
	var bP, U, bQ, V, o, n, e, bR, bS, bT, d, bU, W, bV, bW, bX int32
	var X, Y, p, bY, Z, u, aa, q, ab, bZ, b0, b1, ac, b2, ad, ae int32
	var af, b3, ag, b4, b5, ah, b6, ai, b7, aj, b8, b9, ca, f, cb, ak int32
	var al, cc, am, an, cd, ao, ap, ce, cf, g, cg, aq, ar, ch, as, at int32
	var ci, au, av, cj, ck, aw, cl, j, ax, ay, v, cm, az, cn, aA, co int32
	var aB, cp, cq, cr, cs, ct, cu, aC, cv, aD, cw, aE, aF, cx, k, aG int32
	var w, cy, aH, cz, aI, cA, aJ, cB, cC, cD, cE, cF, cG, aK, cH, aL int32
	var cI, aM, cJ, aN, l, cK, aO, cL, cM, aP, x, r, cN, cO, cP, cQ int32
	var cR, cS, aQ, cT, aR, cU, aS, cV, h, cW, aT, aU, cX, aV, aW, cY int32
	var cZ, i, c0, aX, aY, c1, aZ, a0, c2, c3, a1, c4, a2, c5, a3, c6 int32
	var a4, c7, a5, c8, a6, c9, a7, da, a8, db, a9, dc, ba, dd, bb, de int32
	var bc, df, bd, dg, be, dh, bf, di, bg, dj, bh, dk, bi, dl, bj, dm int32
	var bk, dn, bl, do, bm, dp, bn, dq, bo, dr, bp, ds, dt, bq, s, du int32
	var br, y, bs, t, bt, bu, dv, dw, bv, dx, bw, bx, z int32
	var A, B, C, dy, dz, D, E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bE, bL, b3, cf, ck, cr, cD, cP, cZ, c3, c4, c5, c6, c7, c8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do
	_, _, _, _ = dp, dq, dr, ds
	F = 0
	by = m.G0
	c = by - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bz == F {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, _consts[122]))
	if dx <= 0 {
		goto o
	}
	z = 25955128
p:
	m.G0 = c + 96
	m.StepsLeft = b
	return z
o:
	bw = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[123])))
	if bw != 0 {
		goto r
	}
	bx = 25955128
s:
	z = bx
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[108])) = 4783
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(G)
	A = 0
	*(*int64)(unsafe.Add(a, _consts[109])) = A
	*(*int64)(unsafe.Add(a, _consts[110])) = 4294967321
	*(*int32)(unsafe.Add(a, _consts[111])) = 25955180
	*(*int32)(unsafe.Add(a, _consts[112])) = 25808120
	bA = 25955128
	*(*int32)(unsafe.Add(a, _consts[113])) = 25808064
	*(*int64)(unsafe.Add(a, _consts[114])) = A
	*(*int64)(unsafe.Add(a, _consts[115])) = A
	*(*int64)(unsafe.Add(a, _consts[116])) = 4785074604081152
	bB = 0
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(bB)
	m.StepsLeft = b - 1
	bC = Fn8705(m, bA)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(G)
	m.StepsLeft = b - 1
	H = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 0
b:
	m.StepsLeft = b - 1
	P = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
c:
	o = 0
	n = c + 16
	m.StepsLeft = b - 1
	e = Fn8848(m, o, o, 8409831, o, n)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < bR {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25799256
	bS = 8504591
	bT = m.G0
	d = bT - 144
	m.G0 = d
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < bU {
		goto d
	}
	W = d + 32
	base.MemoryFill(m, W, int32(0), int32(112))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if bV != 0 {
		goto v
	}
	X = e
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, X, d+12, c+20, n)
	a = m.M
	b = m.StepsLeft
x:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Y != 0 {
		goto y
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aa = 0
	if base.B2i32(u == aa)|base.B2i32(u == 25542640) == aa {
		goto A
	}
B:
	q = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ab = 0
	if base.B2i32(q == 25542640)|base.B2i32(q == ab)|base.B2i32(q == d+52) == ab {
		goto C
	}
D:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if bZ != 19700503 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if b0 != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, d+32)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 144
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < b1 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto E
	}
	b2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(b2)
	ad = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = c + 24
	af = 0
	m.StepsLeft = b - 1
	b3 = Fn8749(m, ae, 25799108, af, 47)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn8729(m, ac, ae, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if b4&4 == af {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = b7 - 4
	if aj == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b8 <= 0 {
		goto F
	}
	m.StepsLeft = b - 1
	dt = Fn8674(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
a:
	if e == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bq != 0 {
		goto G
	}
H:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bs = 0
	if base.B2i32(y == bs)|base.B2i32(y == 25542640) == bs {
		goto I
	}
J:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bt = 0
	if base.B2i32(t == 25542640)|base.B2i32(t == bt)|base.B2i32(t == e+20) == bt {
		goto K
	}
L:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bu
	dv = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(dv != 19700503) != 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if dw != 19641227 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
f:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[122])) = bv
	if bv <= 0 {
		goto o
	}
	z = 25955128
	goto p
t:
	bD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bD)
	I = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	J = c + 24
	K = 0
	m.StepsLeft = b - 1
	bE = Fn8749(m, J, 25798960, K, 54)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bF = Fn8729(m, H, J, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[119])) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bG&4 == K {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	L = bH - 4
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bI - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	O = bJ - 4
	if O == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	bK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bK)
	Q = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	R = c + 24
	S = 0
	m.StepsLeft = b - 1
	bL = Fn8749(m, R, 25799070, S, 18)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bM = Fn8729(m, P, R, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[120])) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bN&4 == S {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = bO - 4
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bP - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = bQ - 4
	if V == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	bW = Fn8850(m, e, bS, W, n)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < bX {
		goto x
	}
	X = bW
	goto w
y:
	p = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = bY - 1
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if Z != 0 {
		p = Z
		goto M
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	goto a
F:
	b9 = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	ca = Fn8688(m, ag, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[125])) = ca
	m.StepsLeft = b - 1
	f = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[126])) = f
	m.StepsLeft = b - 1
	g = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[127])) = g
	m.StepsLeft = b - 1
	aw = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 0
S:
	m.StepsLeft = b - 1
	aF = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < cJ {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto V
	}
	l = c + 24
	cK = 25799228
	aO = 0
	cL = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	cM = int32(*(*uint16)(unsafe.Add(a, _consts[130])))
	if cM == aO {
		goto g
	}
	aP = aO
	x = 25799230
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = aP + 1
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if cN != 0 {
		aP = r
		x = x + 2
		goto W
	}
	if r == 0 {
		goto g
	}
	if r < 0 {
		goto X
	}
	m.StepsLeft = b - 1
	cP = Fn8749(m, l, cK, 0, r)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	cQ = Fn8729(m, aN, l, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[131])) = cQ
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cR&4 == 0 {
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aQ = cS - 4
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cT - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = cU - 4
	if aS == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
h:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < cV {
		goto a
	}
Y:
	m.StepsLeft = b - 1
	h = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[132])) = h
	m.StepsLeft = b - 1
	i = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[133])) = i
	a1 = *(*int32)(unsafe.Add(a, _consts[123]))
	if a1 != 0 {
		goto ad
	}
ae:
	a2 = *(*int32)(unsafe.Add(a, _consts[119]))
	if a2 != 0 {
		goto af
	}
ag:
	a3 = *(*int32)(unsafe.Add(a, _consts[120]))
	if a3 != 0 {
		goto ah
	}
ai:
	a4 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a4 != 0 {
		goto aj
	}
ak:
	a5 = *(*int32)(unsafe.Add(a, _consts[135]))
	if a5 != 0 {
		goto al
	}
am:
	a6 = *(*int32)(unsafe.Add(a, _consts[136]))
	if a6 != 0 {
		goto an
	}
ao:
	a7 = *(*int32)(unsafe.Add(a, _consts[137]))
	if a7 != 0 {
		goto ap
	}
aq:
	a8 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a8 != 0 {
		goto ar
	}
as:
	a9 = *(*int32)(unsafe.Add(a, _consts[125]))
	if a9 != 0 {
		goto at
	}
au:
	ba = *(*int32)(unsafe.Add(a, _consts[126]))
	if ba != 0 {
		goto av
	}
aw:
	bb = *(*int32)(unsafe.Add(a, _consts[127]))
	if bb != 0 {
		goto ax
	}
ay:
	bc = *(*int32)(unsafe.Add(a, _consts[138]))
	if bc != 0 {
		goto az
	}
aA:
	bd = *(*int32)(unsafe.Add(a, _consts[139]))
	if bd != 0 {
		goto aB
	}
aC:
	be = *(*int32)(unsafe.Add(a, _consts[140]))
	if be != 0 {
		goto aD
	}
aE:
	bf = *(*int32)(unsafe.Add(a, _consts[141]))
	if bf != 0 {
		goto aF
	}
aG:
	bg = *(*int32)(unsafe.Add(a, _consts[128]))
	if bg != 0 {
		goto aH
	}
aI:
	bh = *(*int32)(unsafe.Add(a, _consts[129]))
	if bh != 0 {
		goto aJ
	}
aK:
	bi = *(*int32)(unsafe.Add(a, _consts[142]))
	if bi != 0 {
		goto aL
	}
aM:
	bj = *(*int32)(unsafe.Add(a, _consts[143]))
	if bj != 0 {
		goto aN
	}
aO:
	bk = *(*int32)(unsafe.Add(a, _consts[144]))
	if bk != 0 {
		goto aP
	}
aQ:
	bl = *(*int32)(unsafe.Add(a, _consts[145]))
	if bl != 0 {
		goto aR
	}
aS:
	bm = *(*int32)(unsafe.Add(a, _consts[146]))
	if bm != 0 {
		goto aT
	}
aU:
	bn = *(*int32)(unsafe.Add(a, _consts[131]))
	if bn != 0 {
		goto aV
	}
aW:
	bo = *(*int32)(unsafe.Add(a, _consts[132]))
	if bo != 0 {
		goto aX
	}
aY:
	bp = *(*int32)(unsafe.Add(a, _consts[133]))
	if bp == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ds = Fn8705(m, bp)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = B
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(f))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 52
	ak = *(*int32)(unsafe.Add(a, _consts[134]))
	if ak != 0 {
		goto aZ
	}
	al = 25955128
a0:
	m.StepsLeft = b - 1
	cc = Fn8688(m, f, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, _consts[135]))
	if am != 0 {
		goto a1
	}
	an = 25955128
a2:
	m.StepsLeft = b - 1
	cd = Fn8688(m, cc, an)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, _consts[125]))
	if ao != 0 {
		goto a3
	}
	ap = 25955128
a4:
	m.StepsLeft = b - 1
	ce = Fn8688(m, cd, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cf = Fn8705(m, ce)
	a = m.M
	b = m.StepsLeft
	goto O
aZ:
	al = ak
	goto a0
a1:
	an = am
	goto a2
a3:
	ap = ao
	goto a4
P:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = C
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(g))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 52
	aq = *(*int32)(unsafe.Add(a, _consts[136]))
	if aq != 0 {
		goto a5
	}
	ar = 25955128
a6:
	m.StepsLeft = b - 1
	ch = Fn8688(m, g, ar)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, _consts[137]))
	if as != 0 {
		goto a7
	}
	at = 25955128
a8:
	m.StepsLeft = b - 1
	ci = Fn8688(m, ch, at)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, _consts[125]))
	if au != 0 {
		goto a9
	}
	av = 25955128
ba:
	m.StepsLeft = b - 1
	cj = Fn8688(m, ci, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ck = Fn8705(m, cj)
	a = m.M
	b = m.StepsLeft
	goto Q
a5:
	ar = aq
	goto a6
a7:
	at = as
	goto a8
a9:
	av = au
	goto ba
R:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25799204
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	dy = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dy
	j = c + 24
	ax = c + 8
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if ay&17 != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if v == 0 {
		goto i
	}
	if v < 0 {
		goto bb
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	cr = Fn8749(m, j, cq, 0, v)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	cs = Fn8729(m, aw, j, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[128])) = cs
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ct&4 == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = cu - 4
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = cw - 4
	if aE == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
j:
	goto S
bb:
	if ay&4 == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = cm - 4
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cn - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = co - 4
	if aB == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
k:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25799212
	cx = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	dz = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = dz
	k = c + 24
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if aG&17 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		goto l
	}
	if w < 0 {
		goto bc
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cD = Fn8749(m, k, cC, 0, w)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	cE = Fn8729(m, aF, k, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[129])) = cE
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cF&4 == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aK = cG - 4
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cH - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = cI - 4
	if aM == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
m:
	goto U
bc:
	if aG&4 == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cz - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aJ = cA - 4
	if aJ == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
n:
	cB = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	goto l
V:
	*(*int32)(unsafe.Add(a, _consts[131])) = 0
	goto Y
X:
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cO)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto g
Z:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = D
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(h))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 52
	aT = *(*int32)(unsafe.Add(a, _consts[131]))
	if aT != 0 {
		goto bd
	}
	aU = 25955128
be:
	m.StepsLeft = b - 1
	cX = Fn8688(m, h, aU)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[126]))
	if aV != 0 {
		goto bf
	}
	aW = 25955128
bg:
	m.StepsLeft = b - 1
	cY = Fn8688(m, cX, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cZ = Fn8705(m, cY)
	a = m.M
	b = m.StepsLeft
	goto aa
bd:
	aU = aT
	goto be
bf:
	aW = aV
	goto bg
ab:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = E
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(i))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 52
	aX = *(*int32)(unsafe.Add(a, _consts[131]))
	if aX != 0 {
		goto bh
	}
	aY = 25955128
bi:
	m.StepsLeft = b - 1
	c1 = Fn8688(m, i, aY)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, _consts[127]))
	if aZ != 0 {
		goto bj
	}
	a0 = 25955128
bk:
	m.StepsLeft = b - 1
	c2 = Fn8688(m, c1, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn8705(m, c2)
	a = m.M
	b = m.StepsLeft
	goto ac
bh:
	aY = aX
	goto bi
bj:
	a0 = aZ
	goto bk
ad:
	m.StepsLeft = b - 1
	c4 = Fn8705(m, a1)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	m.StepsLeft = b - 1
	c5 = Fn8705(m, a2)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	c6 = Fn8705(m, a3)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	c7 = Fn8705(m, a4)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	c8 = Fn8705(m, a5)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	c9 = Fn8705(m, a6)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	m.StepsLeft = b - 1
	da = Fn8705(m, a7)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	m.StepsLeft = b - 1
	db = Fn8705(m, a8)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	dc = Fn8705(m, a9)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	dd = Fn8705(m, ba)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	de = Fn8705(m, bb)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	df = Fn8705(m, bc)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = b - 1
	dg = Fn8705(m, bd)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	m.StepsLeft = b - 1
	dh = Fn8705(m, be)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	di = Fn8705(m, bf)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	dj = Fn8705(m, bg)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	dk = Fn8705(m, bh)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = b - 1
	dl = Fn8705(m, bi)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	m.StepsLeft = b - 1
	dm = Fn8705(m, bj)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	m.StepsLeft = b - 1
	dn = Fn8705(m, bk)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn8705(m, bl)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	dp = Fn8705(m, bm)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	dq = Fn8705(m, bn)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	dr = Fn8705(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aY
G:
	s = bq
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(s)+64))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = du - 1
	br = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if br != 0 {
		s = br
		goto bl
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto L
r:
	bx = bw
	goto s
}
func Fn9881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, dL, d, bk, dM, dN, dO, dP, g, dQ, dR, af, bl, bm, bn, dS int32
	var ag, dT, bo, dU, dV, bp, dW, ah, dX, dY, dZ, d0, bq, i, br, k int32
	var d1, c, bs, ai, aj, d2, N, d3, j, bt, bu, d4, d5, bv, bw, d6 int32
	var ak, al, O, bx, am, an, d7, t, d8, d9, by, bz, ea, bA, q, eb int32
	var bB, bC, ec, ao, P, bD, ed, bE, h, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, bF, Q, bG int32
	var ey, bH, ez, eA, eB, bI, eC, bJ, eD, bK, f, v, R, eE, S, ap int32
	var E, bL, bM, aq, ar, bN, eF, as, bO, eG, bP, w, eH, x, bQ, bR int32
	var at, bS, bT, eI, eJ, bU, eK, T, eL, bV, bW, eM, bX, eN, bY, eO int32
	var eP, bZ, b0, eQ, au, b1, b2, eR, U, b3, b4, av, eS, aw, b5, b6 int32
	var eT, ax, b7, b8, b9, ay, ca, eU, az, eV, eW, eX, aA, cb, eY, cc int32
	var eZ, e, y, V, e0, W, aB, F, cd, ce, aC, aD, cf, e1, aE, cg int32
	var e2, ch, z, e3, A, ci, cj, aF, ck, cl, e4, e5, cm, e6, X, e7 int32
	var cn, co, e8, cp, e9, cq, fa, fb, fc, cr, aG, fd, cs, Y, ct, fe int32
	var G, cu, aH, H, cv, aI, cw, Z, cx, cy, I, cz, aJ, aK, aL, cA int32
	var aM, cB, cC, aa, cD, cE, cF, ff, n, aN, cG, cH, cI, aO, cJ, cK int32
	var fg, aP, cL, fh, aQ, cM, fi, cN, B, cO, l, cP, cQ, fj, aR, cR int32
	var cS, fk, fl, cT, J, r, o, aS, cU, cV, aT, cW, cX, fm, aU, cY int32
	var fn, aV, cZ, fo, c0, fp, fq, fr, p, aW, c1, c2, aX, c3, c4, fs int32
	var aY, c5, ft, aZ, c6, fu, c7, a0, c8, c9, da, a1, db, dc, fv, a2 int32
	var dd, fw, a3, de, fx, df, fy, dg, s, fz, dh, di, dj, fA, dk, fB int32
	var a4, fC, dl, dm, dn, a5, K, a6, fD, a7, fE, fF, do, fG, ab, dp int32
	var a8, fH, fI, fJ, dq, fK, a9, dr, ds, dt, ba, du, dv, fL, bb, dw int32
	var fM, bc, dx, fN, dy, dz, dA, bd, dB, dC, fO, be, fP, fQ, fR, bf int32
	var dD, fS, dE int32
	var dF, dG, dH, C, fT, fU, fV, dI, dJ, dK, fW, fX, u, ac, fY, fZ float64
	var f0, f1, f2, f3, f4, f5, bg, bh, L, bi, D float64
	var f6, f7, bj, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var ad, gl int64
	ae = 0
	dL = m.G0
	d = dL - 224
	m.G0 = d
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	m.StepsLeft = b - 1
	m.T0[dN].(func(*base.Module, int32, int32, int32, int32))(m, bk, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae < dO {
		goto c
	}
	dP = m.G0
	g = dP - 80
	m.G0 = g
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if dQ != 0 {
		goto K
	}
L:
	m.G0 = g + 80
	bq = 96
	i = d + bq
	br = l0 + 4
	m.StepsLeft = b - 1
	dH = Fn9525(m, l1)
	a = m.M
	b = m.StepsLeft
	k = l2 + bq
	d1 = m.G0
	c = d1 - 240
	m.G0 = c
	bs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if bs <= 0 {
		t = ae
		goto m
	}
	C = base.F64_mul(base.F64_abs(dH), float64(1.0000000000000002))
	ai = bs - 1
	aj = ae
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(br)+52))
	N = *(*int32)(unsafe.Add(a, uint32(d2+aj)))
	fT = *(*float64)(unsafe.Add(a, uint32(N)+104))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d3)))
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if bu == bt {
		goto N
	}
	m.StepsLeft = b - 1
	d5 = Fn1015(m, bu, 8408990)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		u = C
		goto n
	}
	if base.F64_lt(C, float64(0)) != 0 {
		goto O
	}
	dI = C
P:
	dJ = base.F64_add(dI, float64(0.5))
	if base.F64_gt(dJ, float64(17)) != 0 {
		goto Q
	}
	dK = dJ
R:
	bv = base.I32_trunc_sat_f64_s(dK) << 3
	fW = *(*float64)(unsafe.Add(a, uint32(bv)+uint32(_consts[147])))
	fX = *(*float64)(unsafe.Add(a, uint32(bv)+uint32(_consts[148])))
	u = base.F64_mul(base.F64_add(fW, fX), float64(0.5))
n:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if bw != 0 {
		goto S
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(j)+160))
	f1 = *(*float64)(unsafe.Add(a, uint32(j)+152))
	L = base.F64_div(base.F64_mul(u, f0), f1)
d:
	if base.F64_ge(L, fT) != 0 {
		t = N
		goto m
	}
	if ai != 0 {
		ai = ai - 1
		aj = aj + 4
		goto M
	}
	t = N
m:
	if k == 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d8 != 0 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+120))
	by = int32(*(*int16)(unsafe.Add(a, uint32(t)+116)))
	if by < 0 {
		goto T
	}
	bz = by >> 5
U:
	if 0 < bz {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 562954248388608
	*(*int32)(unsafe.Add(a, uint32(k))) = 4
b:
	m.StepsLeft = b - 1
	Fn10796(m, c+80, t+4, dH, k, l3)
	a = m.M
	b = m.StepsLeft
	f = c + 16
	v = t + 176
	R = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = R
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 36
	eE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	S = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if S != 0 {
		goto W
	}
	ap = 8637602
X:
	m.StepsLeft = b - 1
	E = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto Y
	}
Z:
	if S != 0 {
		goto e
	}
aa:
	gb = *(*int64)(unsafe.Add(a, uint32(v)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = gb
	eF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eF <= 0 {
		goto o
	}
	as = 0
	bO = R
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(eG+as)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == eH {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	T = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto ae
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bY + 1
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(eO+bY<<2))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
o:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eP
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b0
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(eQ)
	au = c + 96
	if bZ == au {
		goto af
	}
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = au
p:
	gd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = gd
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = U
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(i)+72)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	av = c + 36
	if av != U {
		goto ag
	}
	b5 = d + 172
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = b5
	b6 = b3 << 2
	if b6 != 0 {
		goto ah
	}
ai:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = eT
	gf = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = gf
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ax
	if base.B2i32(b4 == ax)|base.B2i32(U == 25542640) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if b7 <= 0 {
		goto j
	}
	b8 = 0
	b9 = b7
	ay = b8
	ca = b8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	az = *(*int32)(unsafe.Add(a, uint32(eU+ay)))
	if az != 0 {
		goto ak
	}
	aA = b9
al:
	cb = ca + 1
	if cb < aA {
		b9 = aA
		ay = ay + 4
		ca = cb
		goto aj
	}
j:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if eY == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cc == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = c + 240
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eZ {
		goto k
	}
	e = d + 16
	y = d + 152
	V = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = V
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + 36
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = e0
	W = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if W != 0 {
		goto am
	}
	aB = 8637602
an:
	m.StepsLeft = b - 1
	F = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto ao
	}
ap:
	if W != 0 {
		goto f
	}
aq:
	gg = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gg
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if e1 <= 0 {
		goto r
	}
	aE = 0
	cg = V
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(e2+aE)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z == e3 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	X = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto au
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cq + 1
	fa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fa+cq<<2))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
r:
	m.StepsLeft = b - 1
	Fn9563(m, e, l3)
	a = m.M
	b = m.StepsLeft
	fb = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(fb)
	fc = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 25879776
	cr = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cr != 0 {
		goto av
	}
	aG = 8637602
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = aG
	m.StepsLeft = b - 1
	fd = Fn1018(m, aG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = fd
	gi = *(*int64)(unsafe.Add(a, uint32(d)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gi
	cs = d + 8
	Y = d + 84
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 5 {
		B = 6
		goto g
	}
	cu = 2
	aH = *(*int32)(unsafe.Add(a, uint32(G<<(uint(cu)%32))+uint32(_consts[149])))
	H = G + 1
	cv = *(*int32)(unsafe.Add(a, uint32(H<<(uint(cu)%32))+uint32(_consts[149])))
	if cv <= aH {
		B = H
		goto g
	}
	aI = cv
	cw = aH
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = cw
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = Z + aI
	cy = 2
	I = base.I32_div_s(cx, cy)
	cz = *(*int32)(unsafe.Add(a, uint32(I<<(uint(cy)%32))+uint32(_consts[150])))
	m.StepsLeft = b - 1
	aJ = Fn1018(m, cz)
	a = m.M
	b = m.StepsLeft
	if aJ <= 0 {
		goto aA
	}
	aK = cz
	aL = ct
	cA = aJ
	aM = fe
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto s
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if cB < cC {
		goto aC
	}
	if cC < cB {
		goto s
	}
	aa = 1
	cD = cA - aa
	if cD != 0 {
		aK = aK + aa
		aL = aL - aa
		cA = cD
		aM = aM + aa
		goto aB
	}
	cE = aJ
aD:
	if ct <= cE {
		goto aE
	}
aC:
	cF = I + 1
	if cF < aI {
		Z = cF
		goto az
	}
	B = H
g:
	if B != 24 {
		G = B
		goto ax
	}
	cO = 0
aF:
	if cO == 0 {
		goto aG
	}
aH:
	J = l2 + 336
	r = d + 84
	if J != r {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = 25879776
	p = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p != 0 {
		goto aK
	}
aL:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c8 = 0
	if base.B2i32(a0 == c8)|base.B2i32(a0 == 25542640) == c8 {
		goto aM
	}
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 0 < c9 {
		goto aO
	}
aP:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if fx == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if df == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
t:
	fy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fy {
		goto k
	}
	dg = d + 96 | 4
	s = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = s
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if s <= fz {
		goto aQ
	}
	if s <= 0 {
		goto h
	}
	dh = s << 3
	if dh == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	di = Fn1061(m, dh)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		goto h
	}
	dj = di
aS:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if fA == 0 {
		a4 = s
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	if dk == 25542640 {
		a4 = s
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	a4 = fB
u:
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = s
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = dj
	dl = a4
aT:
	if dl <= 0 {
		goto h
	}
	dm = l1 + 8
	dn = 0
	a5 = dn
	K = dn
	a6 = 0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(fD+a6)))
	fE = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	switch fE - 1 {
	case 0:
		goto aV
	default:
	case 4:
		goto aW
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 224
	m.StepsLeft = b
	return
K:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dF = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(dF, float64(0)) != 0 {
		goto aX
	}
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bo
	dU = 48
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bo
v:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if dV == 1 {
		goto aY
	}
aZ:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ah
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bj
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = bj
	dX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	Fn9531(m, l1, g+32, dX, dY)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+57)) = uint8(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d0 + dR
	goto L
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 18
	af = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = af
	f6 = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = f6
	dG = base.F64_abs(dF)
	bl = 0
	bm = g + 28
	bn = g + 24
	m.StepsLeft = b - 1
	dS = Fn10887(m, dG, bl, bl, g+16, bm, bn)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = af
	f7 = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f7
	ag = 0
	m.StepsLeft = b - 1
	Fn10875(m, dG, ag, ag, g+8, bm, bn)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*uint8)(unsafe.Add(a, uint32(af+dT))) = uint8(ag)
	goto v
aY:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bp != 25542640 {
		goto a0
	}
a1:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(dW)
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto a1
l:
	L = bh
	goto d
a2:
	f2 = *(*float64)(unsafe.Add(a, uint32(j)+168))
	f3 = *(*float64)(unsafe.Add(a, uint32(j)+152))
	f4 = *(*float64)(unsafe.Add(a, uint32(j)+160))
	f5 = *(*float64)(unsafe.Add(a, uint32(j)+176))
	bg = base.F64_sub(base.F64_mul(base.F64_add(C, f2), base.F64_div(f3, f4)), f5)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+184)))
	if d7 != 1 {
		bh = bg
		goto l
	}
	if base.F64_eq(bg, float64(0)) != 0 {
		goto a3
	}
	bh = base.F64_div(float64(1), bg)
	goto l
N:
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if d4 == 0 {
		goto a2
	}
	fU = *(*float64)(unsafe.Add(a, uint32(j)+152))
	fV = *(*float64)(unsafe.Add(a, uint32(j)+160))
	u = base.F64_div(base.F64_mul(C, fU), fV)
	goto n
O:
	dI = base.F64_neg(C)
	goto P
Q:
	dK = float64(17)
	goto R
S:
	m.StepsLeft = b - 1
	d6 = Fn1015(m, bw, 8408990)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		bh = u
		goto l
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto a4
	}
	ac = u
a5:
	if base.F64_ge(ac, float64(55.8)) != 0 {
		goto a6
	}
	ak = 18
	al = bt
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(uint32(ak+al) >> 1)
	fY = *(*float64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[147])))
	if base.F64_lt(ac, fY) == 0 {
		goto a8
	}
	am = O
	an = al
a9:
	if an < am {
		ak = am
		al = an
		goto a7
	}
ba:
	L = base.F64_convert_i32_u(O)
	goto d
a4:
	ac = base.F64_neg(u)
	goto a5
a6:
	L = float64(17)
	goto d
a8:
	bx = O + 1
	fZ = *(*float64)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[147])))
	if base.F64_gt(ac, fZ) == 0 {
		goto ba
	}
	am = ak
	an = bx
	goto a9
a3:
	L = math.Float64frombits(uint64(0x7ff0000000000000))
	goto d
T:
	bz = d9
	goto U
V:
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	bA = 0
	m.StepsLeft = b - 1
	q = Fn8750(m, c+128, t+112, bA)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bA < eb {
		goto bb
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if bC&1 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25909580
bd:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bF
w:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ez
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(k))) = ga
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if eA&4 == 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bI = eB - 4
	eC = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = eC - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bK = eD - 4
	if bK == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	goto b
bb:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bB
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25909580
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Q
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 20
	bG = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = q
	ey = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bG < Q {
		goto be
	}
	bH = bG >> 5
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = bH
	m.StepsLeft = b - 1
	Fn9838(m, c+224, c+192, l3)
	a = m.M
	b = m.StepsLeft
	goto w
bc:
	ec = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = base.I32_extend16_s(bC)
	if ao < 0 {
		goto bg
	}
	P = ao >> 5
bh:
	bD = P & (P >> 31)
	if P-bD < 20 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ao&2 != 0 {
		goto bi
	}
	bE = ed
bj:
	h = bD<<1 + bE
	if h == 25909580 {
		goto x
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ee != 112 {
		goto a
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if ef != 114 {
		goto a
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if eg != 101 {
		goto a
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if eh != 99 {
		goto a
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if ei != 105 {
		goto a
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if ej != 115 {
		goto a
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if ek != 105 {
		goto a
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	if el != 111 {
		goto a
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if em != 110 {
		goto a
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(h)+18)))
	if en != 45 {
		goto a
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if eo != 105 {
		goto a
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(h)+22)))
	if ep != 110 {
		goto a
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	if eq != 99 {
		goto a
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(h)+26)))
	if er != 114 {
		goto a
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	if es != 101 {
		goto a
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(h)+30)))
	if et != 109 {
		goto a
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(h)+32)))
	if eu != 101 {
		goto a
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(h)+34)))
	if ev != 110 {
		goto a
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(h)+36)))
	if ew != 116 {
		goto a
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(h)+38)))
	if ex == 47 {
		goto x
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25909580
	goto bd
bg:
	P = ec
	goto bh
bi:
	bE = q + 6
	goto bj
be:
	bH = ey
	goto bf
y:
	if E != 0 {
		goto bk
	}
bl:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(E+ar))) = uint8(bN)
	if S == bN {
		goto e
	}
	goto aa
W:
	ap = S
	goto X
Y:
	bL = E + 1
	if bL == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	aq = Fn1061(m, bL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aq
	if aq != 0 {
		ar = aq
		goto y
	}
	goto Z
bm:
	bM = 25542640
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bM
	ar = bM
	goto y
bk:
	base.MemoryCopy(m, ar, ap, E)
	goto bl
ac:
	if w == 8 {
		goto bn
	}
	x = w << 1
bo:
	if x <= 0 {
		goto e
	}
	bQ = x << 2
	if bQ == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	bR = Fn1061(m, bQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto e
	}
	at = bR
bq:
	if w <= 0 {
		goto z
	}
	if uint32(w) < uint32(x) {
		goto br
	}
	bS = x
bs:
	bT = bS << 2
	if bT == 0 {
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, at, eI, bT)
z:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if eJ == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
A:
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	goto ad
bn:
	x = 32
	goto bo
bp:
	at = 25542640
	goto bq
br:
	bS = w
	goto bs
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = eL
	gc = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(T))) = gc
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bV + bW
	eM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(eM+bV<<2))) = T
	bX = bO + bW
	eN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eN <= bX {
		goto o
	}
	as = as + 4
	bO = bX
	goto ab
af:
	b1 = d + 116
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b1
	b2 = b0 << 2
	if b2 == 0 {
		goto p
	}
	base.MemoryCopy(m, b1, au, b2)
	goto p
ag:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = eS
	ge = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = ge
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aw
	goto j
ah:
	base.MemoryCopy(m, b5, av, b6)
	goto ai
ak:
	eV = *(*int32)(unsafe.Add(a, uint32(az)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	m.StepsLeft = b - 1
	m.T0[eW].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	eX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aA = eX
	goto al
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dr = 0
	if base.B2i32(a9 == dr)|base.B2i32(a9 == 25542640) == dr {
		goto bt
	}
bu:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if 0 < ds {
		goto bv
	}
bw:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+168)))
	if fN == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if dy == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, dy)
	a = m.M
	b = m.StepsLeft
B:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if 0 < dz {
		goto bx
	}
by:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	if fS == 0 {
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if dE == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto c
C:
	if F != 0 {
		goto bz
	}
bA:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(F+aD))) = uint8(cf)
	if W == cf {
		goto f
	}
	goto aq
am:
	aB = W
	goto an
ao:
	cd = F + 1
	if cd == 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	aC = Fn1061(m, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aC
	if aC != 0 {
		aD = aC
		goto C
	}
	goto ap
bB:
	ce = 25542640
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ce
	aD = ce
	goto C
bz:
	base.MemoryCopy(m, aD, aB, F)
	goto bA
as:
	if z == 8 {
		goto bC
	}
	A = z << 1
bD:
	if A <= 0 {
		goto f
	}
	ci = A << 2
	if ci == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	cj = Fn1061(m, ci)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto f
	}
	aF = cj
bF:
	if z <= 0 {
		goto D
	}
	if uint32(z) < uint32(A) {
		goto bG
	}
	ck = A
bH:
	cl = ck << 2
	if cl == 0 {
		goto D
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, aF, e4, cl)
D:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if e5 == 0 {
		goto E
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cm == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
E:
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	goto at
bC:
	A = 32
	goto bD
bE:
	aF = 25542640
	goto bF
bG:
	ck = z
	goto bH
au:
	e7 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e7
	gh = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(X))) = gh
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cn + co
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e8+cn<<2))) = X
	cp = cg + co
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if e9 <= cp {
		goto r
	}
	aE = aE + 4
	cg = cp
	goto ar
av:
	aG = cr
	goto aw
aE:
	if cx < -1 {
		B = H
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(Y)+10)) = uint8(G)
	ff = I - aH
	*(*uint16)(unsafe.Add(a, uint32(Y)+8)) = uint16(ff)
	n = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if n != 0 {
		goto bI
	}
bJ:
	cO = 1
	goto aF
bK:
	if Z < I {
		aI = I
		cw = Z
		goto ay
	}
	B = H
	goto g
s:
	goto bK
aA:
	cE = 0
	goto aD
bI:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+52))
	cG = 0
	if base.B2i32(aN == cG)|base.B2i32(aN == 25542640) == cG {
		goto bL
	}
bM:
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < cH {
		goto bN
	}
bO:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if fi == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cN == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
F:
	if n != 25542640 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 0
	goto bJ
bL:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	cI = 0
	aO = cI
	cJ = cI
	cK = cH
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(fg+aO)))
	cL = 0
	if base.B2i32(aP == cL)|base.B2i32(aP == 25542640) == cL {
		goto bS
	}
	aQ = cK
bT:
	cM = cJ + 1
	if cM < aQ {
		aO = aO + 4
		cJ = cM
		cK = aQ
		goto bR
	}
	goto bO
bS:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = fh
	goto bT
bP:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto bQ
aG:
	m.StepsLeft = b - 1
	l = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l
	goto aH
bU:
	gj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = gj
	cP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cQ
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(fj)
	aR = d + 36
	if cP == aR {
		goto bW
	}
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aR
G:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = fl
	gk = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = gk
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cT
	goto bV
bW:
	cR = l + 20
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cR
	cS = cQ << 2
	if cS == 0 {
		goto G
	}
	base.MemoryCopy(m, cR, aR, cS)
	goto G
aI:
	o = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if o == 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+52))
	cU = 0
	if base.B2i32(aS == cU)|base.B2i32(aS == 25542640) == cU {
		goto bX
	}
bY:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 0 < cV {
		goto bZ
	}
b0:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if fo == 0 {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if c0 == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
I:
	if o == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
H:
	fp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+10)))
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(fq)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	*(*uint16)(unsafe.Add(a, uint32(J)+8)) = uint16(fr)
	goto aJ
bX:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	aT = 0
	cW = cV
	cX = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(fm+aT)))
	cY = 0
	if base.B2i32(aU == cY)|base.B2i32(aU == 25542640) == cY {
		goto b2
	}
	aV = cW
b3:
	cZ = cX + 1
	if cZ < aV {
		aT = aT + 4
		cW = aV
		cX = cZ
		goto b1
	}
	goto b0
b2:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = fn
	goto b3
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+52))
	c1 = 0
	if base.B2i32(aW == c1)|base.B2i32(aW == 25542640) == c1 {
		goto b4
	}
b5:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < c2 {
		goto b6
	}
b7:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if fu == 0 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c7 == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
J:
	if p != 25542640 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto aL
b4:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	aX = 0
	c3 = c2
	c4 = 0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(fs+aX)))
	c5 = 0
	if base.B2i32(aY == c5)|base.B2i32(aY == 25542640) == c5 {
		goto cb
	}
	aZ = c3
cc:
	c6 = c4 + 1
	if c6 < aZ {
		aX = aX + 4
		c3 = aZ
		c4 = c6
		goto ca
	}
	goto b7
cb:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = ft
	goto cc
b8:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto b9
aM:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	da = 0
	a1 = da
	db = c9
	dc = da
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(fv+a1)))
	dd = 0
	if base.B2i32(a2 == dd)|base.B2i32(a2 == 25542640) == dd {
		goto ce
	}
	a3 = db
cf:
	de = dc + 1
	if de < a3 {
		a1 = a1 + 4
		db = a3
		dc = de
		goto cd
	}
	goto aP
ce:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = fw
	goto cf
h:
	goto k
aQ:
	dl = s
	goto aT
aR:
	dj = 25542640
	goto aS
i:
	dq = K + 1
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if dq < fK {
		a5 = a5 + 8
		K = dq
		a6 = a6 + 4
		goto aU
	}
	goto h
aW:
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	gl = *(*int64)(unsafe.Add(a, uint32(a7)+16))
	*(*int64)(unsafe.Add(a, uint32(fJ+a5))) = gl
	goto i
aV:
	bi = *(*float64)(unsafe.Add(a, uint32(a7)+16))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if fF == 1 {
		goto cg
	}
ch:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ab
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(dm))) = ad
	*(*uint16)(unsafe.Add(a, uint32(dm)+8)) = uint16(ab)
	if base.I64_reinterpret_f64(bi) < ad {
		goto ci
	}
	a8 = ab
	D = bi
cj:
	if base.F64_ne(D, D) != 0 {
		goto ck
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(D)&9223372036854775807) {
		goto cl
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = K
	goto i
cg:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if do != 25542640 {
		goto co
	}
cp:
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(fG)
	goto ch
co:
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
	goto cp
ci:
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(dp)
	a8 = dp
	D = base.F64_neg(bi)
	goto cj
ck:
	fH = a8 | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = K
	goto i
cl:
	fI = a8 | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = K
	goto i
cm:
	m.StepsLeft = b - 1
	Fn9530(m, l1, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, l1)
	a = m.M
	b = m.StepsLeft
	goto cn
bt:
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	dt = 0
	ba = dt
	du = ds
	dv = dt
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+160))
	bb = *(*int32)(unsafe.Add(a, uint32(fL+ba)))
	dw = 0
	if base.B2i32(bb == dw)|base.B2i32(bb == 25542640) == dw {
		goto cr
	}
	bc = du
cs:
	dx = dv + 1
	if dx < bc {
		ba = ba + 4
		du = bc
		dv = dx
		goto cq
	}
	goto bw
cr:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(d)+156))
	bc = fM
	goto cs
bx:
	dA = 0
	bd = dA
	dB = dA
	dC = dz
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+104))
	be = *(*int32)(unsafe.Add(a, uint32(fO+bd)))
	if be != 0 {
		goto cu
	}
	bf = dC
cv:
	dD = dB + 1
	if dD < bf {
		bd = bd + 4
		dB = dD
		dC = bf
		goto ct
	}
	goto by
cu:
	fP = *(*int32)(unsafe.Add(a, uint32(be)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	m.StepsLeft = b - 1
	m.T0[fQ].(func(*base.Module, int32))(m, be)
	a = m.M
	b = m.StepsLeft
	fR = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bf = fR
	goto cv
}
func Fn10222(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bJ, c, V, W, bK, bL, v, bM, X, Y, Z, aa, bN, bO, bP, bQ int32
	var w, bR, ab, ac, ad, ae, bS, bT, bU, bV, x, bW, af, ag, ah, ai int32
	var bX, bY, bZ, aj, b0, ak, b1, b2, al, am, k, y, b3, z, b4, A int32
	var b5, B, an, ao, b6, ap, aq, l, n, b7, b8, ar, as, at, b9, au int32
	var av, ca, cb, o, e, cc, aw, ax, ay, cd, ce, az, cf, aA, cg, aB int32
	var ch, aC, aD, ci, cj, aE, aF, ck, C, cl, aG, aH, p, D, cm, E int32
	var cn, F, co, G, aI, aJ, cp, aK, aL, q, r, cq, cr, aM, aN, aO int32
	var cs, aP, aQ, ct, cu, s, f, cv, aR, aS, aT, cw, cx, aU, cy, aV int32
	var cz, aW, cA, aX, aY, H, I, J, K, aZ, a0, L, cB, a1, a2, cC int32
	var a3, cD, a4, cE, a5, N, a6, cF, cG, cH, cI, O, a7, cJ, a8, cK int32
	var a9, cL, cM, cN, ba, bb, d, P, cO, cP, cQ, cR, cS, bc, bd, cT int32
	var be, i, bf, bg, cU, Q, cV, cW, cX, cY, cZ, bh, bi, c0, bj, j int32
	var bk, bl, c1, c2, R, g, c3, bm, bn, bo, c4, c5, bp, c6, c7, c8 int32
	var bq, c9, br, da, bs, db, dc, bt, dd, bu, de, bv int32
	var h, bw, t, bx, by, bz, bA, u, bB, bC, S, bD, T, U, bE, bF int64
	var bG, bH, bI int64
	var df, dg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bP, bU, bZ, b0, b1, ca, cd, ck, ct, cw, cD, cF, cH, cN, cU
	_, _, _ = c1, c4, c6
	bJ = m.G0
	c = bJ - 608
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 0 < h {
		goto i
	}
	V = base.I32_wrap_i64(h)
j:
	switch V + 6 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	if h < 0 {
		goto q
	}
	if h == 0 {
		goto r
	}
	al = 512
	bw = h
	am = c + 80
s:
	k = al - 1
	y = am
	t = bw
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 10
	by = base.I64_div_u_s(t, bx)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(by*4294967286+t))+uint32(_consts[151]))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(b3)
	z = y + 2
	if t < bx {
		goto u
	}
	if k != 0 {
		k = k - 1
		y = z
		t = by
		goto t
	}
u:
	if k == 0 {
		B = z
		goto v
	}
	A = z
w:
	b5 = 0
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(b5)
	B = A
v:
	an = 2
	ao = B - an
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if b6 == 45 {
		goto x
	}
	ap = 0
y:
	aq = c + 80 | ap
	if uint32(aq) < uint32(ao) {
		goto z
	}
A:
	b9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	au = c + 80
	av = 0
	m.StepsLeft = b - 1
	ca = Fn8749(m, c+16, au, av, (B-au)>>1)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if o < av {
		goto B
	}
	e = o >> 5
C:
	if e != 0 {
		goto D
	}
	az = o
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if az&4 == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = ch - 4
	if aC == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
b:
	aD = 10
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ci == aD {
		H = aD
		goto g
	}
	cj = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cj)
	aE = c + 80
	aF = 0
	m.StepsLeft = b - 1
	ck = Fn8749(m, l1, aE, aF, 1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = base.I64_extend_i32_s(C)
	if C < aF {
		goto F
	}
	if C == 0 {
		goto G
	}
	aG = 512
	bA = bz
	aH = c + 80
H:
	p = aG - 1
	D = aH
	u = bA
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 10
	bC = base.I64_div_s(u, bB)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC*4294967286+u))+uint32(_consts[151]))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cm)
	E = D + 2
	if 18446744073709551596 < uint64(u-bB) {
		goto J
	}
	if p != 0 {
		p = p - 1
		D = E
		u = bC
		goto I
	}
J:
	if p == 0 {
		G = E
		goto K
	}
	F = E
L:
	co = 0
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(co)
	G = F
K:
	aI = 2
	aJ = G - aI
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if cp == 45 {
		goto M
	}
	aK = 0
N:
	aL = c + 80 | aK
	if uint32(aL) < uint32(aJ) {
		goto O
	}
P:
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	aP = c + 80
	aQ = 0
	m.StepsLeft = b - 1
	ct = Fn8749(m, c+16, aP, aQ, (G-aP)>>1)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if s < aQ {
		goto Q
	}
	f = s >> 5
R:
	if f != 0 {
		goto S
	}
	aU = s
T:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if aU&4 == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cz - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = cA - 4
	if aX == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
c:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aY != 0 {
		H = aY
		goto g
	}
	L = 0
h:
	cB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	a1 = L - cB
	if a1 <= 0 {
		goto a
	}
	a2 = a1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 62
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cC)
	a3 = 1
	m.StepsLeft = b - 1
	cD = Fn8749(m, l1, c+80, 0, a3)
	a = m.M
	b = m.StepsLeft
	a4 = a2 - a3
	if a4 != 0 {
		a2 = a4
		goto U
	}
a:
	cE = 58
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cE)
	a5 = c + 80
	N = 0
	a6 = 1
	m.StepsLeft = b - 1
	cF = Fn8749(m, l1, a5, N, a6)
	a = m.M
	b = m.StepsLeft
	cG = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cG)
	m.StepsLeft = b - 1
	cH = Fn8749(m, l1, a5, N, a6)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if O < N {
		goto V
	}
	a7 = O >> 5
W:
	if a7 == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O&2 != 0 {
		goto X
	}
	a8 = cJ
Y:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if cK != 32 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if a9 != 0 {
		goto Z
	}
aa:
	cM = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cM)
	m.StepsLeft = b - 1
	cN = Fn8749(m, l1, c+80, 0, 1)
	a = m.M
	b = m.StepsLeft
d:
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(ba)
	bb = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bb
	m.StepsLeft = b - 1
	d = Fn8750(m, c+80, l0+16, 0)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P != 0 {
		goto ab
	}
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if Q != 0 {
		goto ad
	}
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if R < 0 {
		goto af
	}
	g = R >> 5
ag:
	if g != 0 {
		goto ah
	}
ai:
	c5 = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+606)) = uint16(c5)
	bp = 0
	m.StepsLeft = b - 1
	c6 = Fn8749(m, l1, c+606, bp, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if c7&4 == bp {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = c8 - 4
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = da - 4
	if bs == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if db&4 == 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = dc - 4
	dd = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = de - 4
	if bv == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 608
	m.StepsLeft = b
	return
k:
	ak = 25896682
	m.StepsLeft = b - 1
	b1 = Fn8749(m, l1, ak, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	goto a
l:
	aj = 25896690
	m.StepsLeft = b - 1
	b0 = Fn8749(m, l1, aj, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	goto a
m:
	bV = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bV)
	x = c + 80
	m.StepsLeft = b - 1
	bW = Fn8749(m, l1, x, 0, 1)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if af != 0 {
		goto aj
	}
	ag = 46
ak:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ag)
	ah = 0
	ai = 1
	m.StepsLeft = b - 1
	bX = Fn8749(m, bW, x, ah, ai)
	a = m.M
	b = m.StepsLeft
	bY = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bY)
	m.StepsLeft = b - 1
	bZ = Fn8749(m, bX, x, ah, ai)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	bQ = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bQ)
	w = c + 80
	m.StepsLeft = b - 1
	bR = Fn8749(m, l1, w, 0, 1)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if ab != 0 {
		goto al
	}
	ac = 46
am:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ac)
	ad = 0
	ae = 1
	m.StepsLeft = b - 1
	bS = Fn8749(m, bR, w, ad, ae)
	a = m.M
	b = m.StepsLeft
	bT = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bT)
	m.StepsLeft = b - 1
	bU = Fn8749(m, bS, w, ad, ae)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	bL = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bL)
	v = c + 80
	m.StepsLeft = b - 1
	bM = Fn8749(m, l1, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if X != 0 {
		goto an
	}
	Y = 46
ao:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(Y)
	Z = 0
	aa = 1
	m.StepsLeft = b - 1
	bN = Fn8749(m, bM, v, Z, aa)
	a = m.M
	b = m.StepsLeft
	bO = 120
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bO)
	m.StepsLeft = b - 1
	bP = Fn8749(m, bN, v, Z, aa)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	W = 25896676
	m.StepsLeft = b - 1
	bK = Fn8749(m, l1, W, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	goto a
i:
	V = -7
	goto j
an:
	Y = X
	goto ao
al:
	ac = ab
	goto am
aj:
	ag = af
	goto ak
r:
	b4 = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(b4)
	A = c + 80 | 2
	goto w
q:
	b2 = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(b2)
	al = 511
	bw = 0 - h
	am = c + 80 | 2
	goto s
x:
	ap = an
	goto y
z:
	l = aq
	n = ao
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b7)
	ar = 2
	as = n - ar
	at = l + ar
	if uint32(at) < uint32(as) {
		l = at
		n = as
		goto ap
	}
	goto A
B:
	e = cb
	goto C
D:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o&2 != 0 {
		goto aq
	}
	aw = cc
ar:
	ax = 0
	if ax < e {
		goto as
	}
	ay = ax
at:
	m.StepsLeft = b - 1
	cd = Fn8749(m, l1, aw, e>>31&e, ay)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	az = ce
	goto E
aq:
	aw = c + 22
	goto ar
as:
	ay = e
	goto at
g:
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	if S <= 0 {
		L = 0
		goto h
	}
	bD = base.I64_extend_i32_u(H)
	m.StepsLeft = b - 1
	df = Fn5608(m, base.F64_convert_i64_u(S))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn5608(m, base.F64_convert_i32_s(H))
	a = m.M
	b = m.StepsLeft
	I = base.I32_trunc_sat_f64_s(base.F64_div(df, dg))
	if I&1 != 0 {
		goto au
	}
	T = bD
av:
	J = I + 1
	if 2 <= uint32(J&65535) {
		goto aw
	}
	bI = T
ax:
	if S < bI {
		goto ay
	}
	a0 = J
az:
	L = base.I32_extend16_s(a0)
	goto h
G:
	cn = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cn)
	F = c + 80 | 2
	goto L
F:
	cl = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cl)
	aG = 511
	bA = 0 - bz
	aH = aE | 2
	goto H
M:
	aK = aI
	goto N
O:
	q = aL
	r = aJ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cr)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cq)
	aM = 2
	aN = r - aM
	aO = q + aM
	if uint32(aO) < uint32(aN) {
		q = aO
		r = aN
		goto aA
	}
	goto P
Q:
	f = cu
	goto R
S:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s&2 != 0 {
		goto aB
	}
	aR = cv
aC:
	aS = 0
	if aS < f {
		goto aD
	}
	aT = aS
aE:
	m.StepsLeft = b - 1
	cw = Fn8749(m, l1, aR, f>>31&f, aT)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	aU = cx
	goto T
aB:
	aR = c + 22
	goto aC
aD:
	aT = f
	goto aE
au:
	T = 1
	goto av
aw:
	K = J
	U = bD
	bE = T
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = U * U
	if K&2 != 0 {
		goto aG
	}
	bG = 1
aH:
	bH = bG * bE
	aZ = K & 65535
	if 3 < uint32(aZ) {
		K = int32(uint32(aZ) >> 1)
		U = bF
		bE = bH
		goto aF
	}
	bI = bH
	goto ax
aG:
	bG = bF
	goto aH
ay:
	a0 = I
	goto az
V:
	a7 = cI
	goto W
X:
	a8 = l0 + 22
	goto Y
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cL == 0 {
		goto d
	}
	goto aa
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(P)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	m.StepsLeft = b - 1
	m.T0[cP].(func(*base.Module, int32, int32))(m, P, c+16)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if bc&2 != 0 {
		goto aI
	}
	bd = cS
aJ:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	be = base.I32_extend16_s(bc)
	if be < 0 {
		goto aK
	}
	i = be >> 5
aL:
	bf = 0
	if bf < i {
		goto aM
	}
	bg = bf
aN:
	m.StepsLeft = b - 1
	cU = Fn8759(m, d, cR, 0, bd, i>>31&i, bg)
	a = m.M
	b = m.StepsLeft
	goto ac
aI:
	bd = c + 22
	goto aJ
aK:
	i = cT
	goto aL
aM:
	bg = i
	goto aN
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, Q, c+16)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if bh&2 != 0 {
		goto aO
	}
	bi = cZ
aP:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = base.I32_extend16_s(bh)
	if bj < 0 {
		goto aQ
	}
	j = bj >> 5
aR:
	bk = 0
	if bk < j {
		goto aS
	}
	bl = bk
aT:
	m.StepsLeft = b - 1
	c1 = Fn8759(m, d, cY, 0, bi, j>>31&j, bl)
	a = m.M
	b = m.StepsLeft
	goto ae
aO:
	bi = c + 22
	goto aP
aQ:
	j = c0
	goto aR
aS:
	bl = j
	goto aT
af:
	g = c2
	goto ag
ah:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R&2 != 0 {
		goto aU
	}
	bm = c3
aV:
	bn = 0
	if bn < g {
		goto aW
	}
	bo = bn
aX:
	m.StepsLeft = b - 1
	c4 = Fn8749(m, l1, bm, g>>31&g, bo)
	a = m.M
	b = m.StepsLeft
	goto ai
aU:
	bm = d + 6
	goto aV
aW:
	bo = g
	goto aX
}
func Fn10429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eS, c, eT, bZ, eU, eV, b0, eW, eX, aQ, j, eY, eZ, b1, e0 int32
	var aR, b2, ah, b3, b4, aS, b5, e1, b6, b7, e2, ai, b8, aj, U, b9 int32
	var ca, ak, aT, cb, e3, al, aU, cc, aV, aW, cd, e4, e5, ce, cf, cg int32
	var aX, e6, V, e7, e8, ch, ci, e9, aY, fa, fb, cj, ck, fc, fd, cl int32
	var fe, ff, fg, am, i, aZ, cm, cn, a0, a1, fh, co, k, a2, G, cp int32
	var fi, fj, fk, a3, a4, an, a5, cq, a6, d, s, H, ao, a7, t, cr int32
	var a8, ap, cs, ct, cu, cv, cw, a9, fl, fm, fn, cx, cy, cz, ba, cA int32
	var bb, cB, fo, W, f, cC, cD, cE, cF, bc, cG, cH, cI, cJ, bd, cK int32
	var cL, cM, cN, cO, be, I, cP, aq, fp, fq, cQ, bf, cR, X, u, ar int32
	var cS, fr, cT, cU, v, bg, cV, as, cW, cX, C, bh, bi, bj, at, cY int32
	var fs, cZ, ft, fu, fv, au, c0, c1, c2, c3, c4, w, fw, fx, c5, fy int32
	var bk, c6, c7, p, bl, bm, fz, av, fA, fB, c8, aw, fC, fD, fE, l int32
	var J, K, c9, Y, fF, bn, da, db, bo, bp, fG, dc, n, bq, L, dd int32
	var fH, fI, fJ, br, bs, Z, e, de, q, N, ax, bt, x, df, bu, ay int32
	var dg, dh, di, dj, dk, bv, fK, fL, fM, dl, dm, dn, bw, do, bx, dp int32
	var fN, aa, g, dq, dr, ds, dt, by, du, dv, dw, dx, bz, dy, dz, dA int32
	var dB, dC, bA, O, dD, az, fO, fP, dE, bB, dF, ab, y, aA, dG, fQ int32
	var dH, dI, z, bC, dJ, aB, dK, dL, D, bD, bE, bF, aC, dM, fR, dN int32
	var fS, fT, fU, aD, dO, dP, dQ, dR, dS, A, fV, fW, dT, fX, bG, dU int32
	var dV, r, bH, bI, fY, aE, fZ, f0, dW, aF, f1, f2, f3, o, P, Q int32
	var dX, ac, f4, bJ, dY, dZ, bK, f5, f6, f7, h, bL, f8, ad, f9, ga int32
	var gb, d0, d1, gc, bM, gd, ge, d2, gf, gg, gh, gi, gj, d3, gk, gl int32
	var d4, B, gm, gn, gp, gq, d5, bN, gr, d6, ae, gs, d7, d8, gt, d9 int32
	var aG, bO, ea, eb, ec, ed, gu, gv, gw, gx, gy, ee, gz, ef, gA, eg int32
	var gB, gC, gD, gE, eh, gF, ei, gG, ej, bP, aH, bQ, af, ek, R, el int32
	var em, E, en, gH, bR, gI, eo, aI, ep, gJ, bS, gK, aJ, gL, gM, aK int32
	var bT, eq, aL, bU, S, gN, bV, T, gO, er, es, et, gP, eu, ev, gQ int32
	var aM, ew, gR, gS, ex, gT, gU, gV, aN, gW, ag, ey, bW, gX, gY, ez int32
	var gZ, eA, g0, eB, g1, g2, eC, g3, eD, g4, eE, eF, eG, g5, g6, g7 int32
	var g8, g9, ha, hb int32
	var eH, eI, eJ, hc, eK, hd, he, eL, eM, eN, hf, hg, hh int64
	var eO, aO, eP, bX, eQ, aP, eR, bY float64
	_, _, _, _, _, _, _ = e7, f9, gp, gu, gP, gQ, gW
	F = 0
	eS = m.G0
	c = eS - 176
	m.G0 = c
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(eT) <= 31 {
		goto U
	}
	aQ = l0 + 96
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if 32 <= uint32(eY) {
		goto V
	}
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if 0 < b1 {
		goto X
	}
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fc = *(*int32)(unsafe.Add(a, uint32(ck)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+128))
	m.StepsLeft = b - 1
	m.T0[fd].(func(*base.Module, int32, int32))(m, ck, aQ)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	m.StepsLeft = b - 1
	m.T0[ff].(func(*base.Module, int32, int32, int32, int32))(m, cl, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 176
	m.StepsLeft = b
	return
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	eU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+128))
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32))(m, bZ, l0+160)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	eW = *(*int32)(unsafe.Add(a, uint32(b0)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int32, int32, int32))(m, b0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	eF = 12
	eG = ai * eF
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	g6 = *(*int32)(unsafe.Add(a, uint32(eG+g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+28))
	m.StepsLeft = b - 1
	m.T0[g8].(func(*base.Module, int32, int32, int32, int32))(m, l2, 5, g6, c+eF)
	a = m.M
	b = m.StepsLeft
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < g9 {
		goto Z
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	hb = *(*int32)(unsafe.Add(a, uint32(ha+eG)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = hb + j
	goto c
p:
	ek = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ek)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	R = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aQ
	el = 160
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l0 + el
	em = c + el
	E = c + 12
	en = c + 76
	gH = m.G0
	bR = gH - 16
	m.G0 = bR
	gI = *(*int32)(unsafe.Add(a, uint32(en)))
	if 0 < gI {
		goto q
	}
	if base.B2i32(em == 0)&1|0 != 0 {
		goto r
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	aI = base.I32_extend16_s(eo)
	ep = eo & 17
	if ep != 0 {
		bS = 0
		goto D
	}
	if aI&2 != 0 {
		bS = R + 10
		goto D
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	bS = gJ
D:
	gK = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aI < 0 {
		goto aa
	}
	aJ = aI >> 5
ab:
	if aJ != 0 {
		goto ac
	}
ad:
	if ep != 0 {
		aK = 0
		goto E
	}
	if aI&2 != 0 {
		aK = R + 10
		goto E
	}
	gM = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aK = gM
E:
	if aJ < 2 {
		goto q
	}
	bT = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 1
	aL = bT + eq
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aK+bT<<(uint(eq)%32)))))
	if uint32(bU) <= 255 {
		goto af
	}
	eu = aK + aL<<1
	ev = bU - 256
	m.StepsLeft = b - 1
	gQ = Fn8749(m, E, eu, 0, ev)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = eu
	aM = ev + aL
F:
	if aM < aJ {
		bT = aM
		goto ae
	}
q:
	m.G0 = bR + 16
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gR = *(*int32)(unsafe.Add(a, uint32(ew)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+128))
	m.StepsLeft = b - 1
	m.T0[gS].(func(*base.Module, int32, int32))(m, ew, E)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gT = *(*int32)(unsafe.Add(a, uint32(ex)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+44))
	m.StepsLeft = b - 1
	m.T0[gU].(func(*base.Module, int32, int32, int32, int32))(m, ex, i, l2, l3)
	a = m.M
	b = m.StepsLeft
	gV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gW = base.B2i32(aN < 0)
	if aN < 0 {
		goto ag
	}
	ag = aN
ah:
	if ag < af {
		goto ai
	}
	ey = af
aj:
	if ag < aH+af {
		goto ak
	}
	bW = bQ - aH + ag
al:
	if aN < 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bW
an:
	*(*int32)(unsafe.Add(a, uint32(E))) = 25837860
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if gX&4 == 0 {
		goto s
	}
	gY = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ez = gY - 4
	gZ = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	if eA != 0 {
		goto s
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eB = g0 - 4
	if eB == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if g1&4 == 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eC = g2 - 4
	g3 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = g3 - 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	if eD != 0 {
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = g4 - 4
	if eE == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	bP = 0
	aH = bP
	bQ = bP
	af = bP
	goto p
j:
	d2 = dZ * 12
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	gg = *(*int32)(unsafe.Add(a, uint32(d2+gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(h)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+28))
	m.StepsLeft = b - 1
	m.T0[gi].(func(*base.Module, int32, int32, int32, int32))(m, h, 5, gg, c+76)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if gj <= 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	m.StepsLeft = b - 1
	m.T0[gC].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	if gD&4 == 0 {
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eh = gE - 4
	gF = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = gF - 1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	if ei != 0 {
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ej = gG - 4
	if ej == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto m
ar:
	fg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(fg)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	am = 0
	m.StepsLeft = b - 1
	i = Fn8750(m, c+96, l1, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25872676
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aZ <= am {
		aH = F
		bQ = F
		af = F
		goto p
	}
	cm = i + 6
	if 0 <= j {
		goto as
	}
	db = aZ
	bo = 4
	bp = F
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	dc = fG + bo
	n = *(*int32)(unsafe.Add(a, uint32(dc+4)))
	if n != 0 {
		goto au
	}
	bJ = db
av:
	dY = bp + 1
	if dY < bJ {
		db = bJ
		bo = bo + 12
		bp = dY
		goto at
	}
	goto G
V:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if eZ != 0 {
		goto ar
	}
	goto W
X:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	b2 = base.I32_extend16_s(aR)
	if b2 < 0 {
		goto aw
	}
	ah = b2 >> 5
ax:
	if j < ah {
		goto ay
	}
	b3 = ah
az:
	b4 = 0
	if b4 <= j {
		goto aA
	}
	aS = b4
aB:
	b5 = ah - aS
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aR&2 != 0 {
		goto aC
	}
	b6 = e1
aD:
	b7 = aS<<1 + b6
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	ai = F
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = e2 + ai*12
	aj = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if base.B2i32(aj == 0)|aR&1 != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if U < b5 {
		goto aF
	}
	b9 = b5
aG:
	ca = 0
	if ca <= U {
		goto aH
	}
	ak = ca
aI:
	if U < 0 {
		goto aJ
	}
	al = U
aK:
	if ak < al {
		goto aL
	}
	aU = al
aM:
	cc = 0
	if base.B2i32(b7 == aj)|base.B2i32(aU <= cc) == cc {
		goto aN
	}
aO:
	if al != ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aX = c + 96
	e6 = m.G0
	V = e6 - 16
	m.G0 = V
	if aX != 0 {
		goto aP
	}
aQ:
	m.G0 = V + 16
	eO = float64(1.838821689216e+17)
	hc = *(*int64)(unsafe.Add(a, uint32(c)+96))
	eK = 1000
	hd = *(*int64)(unsafe.Add(a, uint32(c)+104))
	he = base.I64_div_s(hd, eK)
	aO = base.F64_convert_i64_s(hc*eK + he)
	if base.F64_gt(aO, eO) != 0 {
		goto aR
	}
	eP = float64(-1.84303902528e+17)
	if base.F64_lt(aO, eP) != 0 {
		goto aS
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(aO)&9223372036854775807) {
		goto aq
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	aY = e9
	bX = aO
H:
	*(*float64)(unsafe.Add(a, uint32(l2)+128)) = bX
	fa = aY&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(fa)
	base.MemoryFill(m, l2+4, int32(0), int32(120))
	fb = 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(fb)
	goto m
aw:
	ah = e0
	goto ax
ay:
	b3 = j
	goto az
aA:
	aS = b3
	goto aB
aC:
	b6 = l1 + 6
	goto aD
t:
	cj = ai + 1
	if cj != b1 {
		ai = cj
		goto aE
	}
	goto Y
aF:
	b9 = U
	goto aG
aH:
	ak = b9
	goto aI
aJ:
	aT = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = aT + 2
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aT+aj))))
	if e3 != 0 {
		aT = cb
		goto aT
	}
	al = (cb - 2) >> 1
	goto aK
aL:
	aU = ak
	goto aM
aN:
	aV = b7
	aW = aj
	cd = aU + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if e4 != e5 {
		goto t
	}
	ce = 2
	cf = 1
	cg = cd - cf
	if cf < cg {
		aV = aV + ce
		aW = aW + ce
		cd = cg
		goto aU
	}
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	m.StepsLeft = b - 1
	e7 = Fn918(m, 0, 1000, V+8)
	a = m.M
	b = m.StepsLeft
	eH = *(*int64)(unsafe.Add(a, uint32(V)+8))
	eI = 1000000000
	eJ = base.I64_div_u_s(eH, eI)
	*(*int64)(unsafe.Add(a, uint32(aX))) = eJ
	e8 = base.I32_div_u_s(base.I32_wrap_i64(eH-eJ*eI), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = base.I64_extend_i32_u(e8)
	goto aQ
aR:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if ch&16 != 0 {
		aY = ch
		bX = eO
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto m
aS:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if ci&16 != 0 {
		aY = ci
		bX = eP
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto m
I:
	f5 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(f5)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	m.StepsLeft = b - 1
	h = m.T0[f7].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	bL = c + 160
	f8 = m.G0
	ad = f8 - 16
	m.G0 = ad
	if bL != 0 {
		goto aV
	}
aW:
	m.G0 = ad + 16
	hf = *(*int64)(unsafe.Add(a, uint32(c)+168))
	hg = base.I64_div_s(hf, int64(1000))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < gb {
		goto j
	}
	eQ = float64(1.838821689216e+17)
	hh = *(*int64)(unsafe.Add(a, uint32(c)+160))
	aP = base.F64_convert_i64_s(hg + hh*1000)
	if base.F64_gt(aP, eQ) != 0 {
		goto aX
	}
	eR = float64(-1.84303902528e+17)
	if base.F64_lt(aP, eR) != 0 {
		goto aY
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(aP)&9223372036854775807) {
		goto ap
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	bM = gc
	bY = aP
J:
	*(*float64)(unsafe.Add(a, uint32(h)+128)) = bY
	gd = bM&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(gd)
	base.MemoryFill(m, h+4, int32(0), int32(120))
	ge = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(ge)
	goto j
as:
	cn = aZ
	a0 = 4
	a1 = F
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	co = fh + a0
	k = *(*int32)(unsafe.Add(a, uint32(co+4)))
	if k != 0 {
		goto a0
	}
	bn = cn
a1:
	da = a1 + 1
	if da < bn {
		cn = bn
		a0 = a0 + 12
		a1 = da
		goto aZ
	}
	goto G
a0:
	a2 = -1
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	if G == 0 {
		Y = a2
		goto u
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	if cp&1 != 0 {
		Y = a2
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G < 0 {
		goto a2
	}
a3:
	fk = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a3 = base.I32_extend16_s(cp)
	if a3&2 != 0 {
		goto a4
	}
	a4 = fk
a5:
	if a3 < 0 {
		goto a6
	}
	an = a3 >> 5
a7:
	if j < an {
		goto a8
	}
	a5 = an
a9:
	cq = 0
	if cq < a5 {
		goto ba
	}
	a6 = cq
bb:
	d = a4 + a6<<1
	s = an - a6
	if base.B2i32(k == 0)|base.B2i32(G < -1) != 0 {
		J = d
		goto h
	}
	if base.B2i32(d == 0)|base.B2i32(s < -1) != 0 {
		goto a
	}
	if s&G < 0 {
		goto bc
	}
	if G < 0 {
		goto bd
	}
	W = G
be:
	if W == 0 {
		J = d
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(f&-2048 == 55296)|base.B2i32(W != 1) == 0 {
		goto bf
	}
	v = W << 1
	if s < 0 {
		goto bg
	}
	if s < W {
		goto a
	}
	c6 = s << 1
	if c6 == v-2 {
		goto a
	}
	c7 = d + c6
	p = d
	bl = d + v
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = p + 2
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if fz != f {
		goto v
	}
	if v != 2 {
		goto bi
	}
	aw = bm
bj:
	if base.B2i32(f&64512 != 56320)|base.B2i32(d == p) == 0 {
		goto bk
	}
bl:
	if aw == c7 {
		l = p
		goto d
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(aw-2))))
	if fD&-1024 != 55296 {
		l = p
		goto d
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if fE&64512 != 56320 {
		l = p
		goto d
	}
v:
	if bm != c7-v+2 {
		p = bm
		bl = bl + 2
		goto bh
	}
a:
	l = 0
d:
	K = l
n:
	if K != 0 {
		goto bm
	}
	c9 = -1
bn:
	Y = c9
u:
	if j <= Y {
		dZ = a1
		bK = Y
		goto I
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	bn = fF
	goto a1
a2:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if fj == 0 {
		Y = a2
		goto u
	}
	goto a3
a4:
	a4 = cm
	goto a5
a6:
	an = fi
	goto a7
a8:
	a5 = j
	goto a9
ba:
	a6 = a5
	goto bb
h:
	K = J
	goto n
bc:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if H == 0 {
		J = d
		goto h
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if a7|base.B2i32(H&63488 == 55296) == 0 {
		goto bo
	}
	if ao&65535 == 0 {
		goto a
	}
	t = d
	cr = ao
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = t + 2
	if cr&65535 != H {
		goto w
	}
	if a7 != 0 {
		goto bq
	}
	a9 = a8
br:
	if base.B2i32(H&64512 != 56320)|base.B2i32(d == t) == 0 {
		goto bs
	}
bt:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(a9-2))))
	if fm&64512 != 55296 {
		l = t
		goto d
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if fn&64512 != 56320 {
		l = t
		goto d
	}
w:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if cx != 0 {
		t = a8
		cr = cx
		goto bp
	}
	goto a
bu:
	cy = d
	cz = ao
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz&65535 == 0 {
		goto a
	}
	ba = cy + 2
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if cA != H {
		cy = ba
		cz = cA
		goto bv
	}
	l = ba
	goto d
bo:
	if ao&65535 != H {
		goto bu
	}
	J = d
	goto h
bq:
	ap = 2
	cs = a7
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(t+ap))))
	if ct == 0 {
		goto a
	}
	if ct != cs&65535 {
		goto w
	}
	cu = 2
	cv = ap + cu
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(k+ap+cu))))
	if cw != 0 {
		ap = cv
		cs = cw
		goto bw
	}
	a9 = t + cv
	goto br
bs:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if fl&64512 == 55296 {
		goto w
	}
	goto bt
bd:
	bb = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = bb + 2
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(k+bb))))
	if fo != 0 {
		bb = cB
		goto bx
	}
	W = (cB - 2) >> 1
	goto be
bf:
	if s < 0 {
		goto by
	}
	if s == 0 {
		goto a
	}
	ar = d
	cS = s << 1
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if f == fr {
		J = ar
		goto h
	}
	cT = 2
	cU = cS - cT
	if cU != 0 {
		ar = ar + cT
		cS = cU
		goto bz
	}
	goto a
by:
	if f&63488 != 55296 {
		goto bA
	}
	cH = 0
	if d == cH {
		u = cH
		goto f
	}
	cI = 0
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cJ == cI {
		u = cI
		goto f
	}
	bd = d + 2
	if cJ == f {
		goto bB
	}
	cM = 0
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if cN == cM {
		u = cM
		goto f
	}
	cO = cN
	be = f & 56320
bC:
	I = d
	cP = cO
	aq = bd
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP != f {
		goto K
	}
	if be == 55296 {
		goto bE
	}
	if be != 56320 {
		u = aq
		goto f
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if fp&64512 == 55296 {
		goto K
	}
	u = aq
f:
	K = u
	goto n
k:
	u = X
	goto f
bA:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cC == f {
		X = d
		goto k
	}
	cD = d
	cE = cC
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 0
	if cE == cF {
		u = cF
		goto f
	}
	bc = cD + 2
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if cG != f {
		cD = bc
		cE = cG
		goto bF
	}
	X = bc
	goto k
bB:
	cK = 55296
	if f&56320 != cK {
		X = d
		goto k
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if cL&64512 == 56320 {
		cO = cL
		be = cK
		goto bC
	}
	X = d
	goto k
bG:
	u = 0
	goto f
L:
	cR = 2
	if bf != 0 {
		I = I + cR
		cP = bf
		aq = aq + cR
		goto bD
	}
	goto bG
bE:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(I+4))))
	if cQ&64512 == 56320 {
		bf = cQ
		goto L
	}
	X = I + 2
	goto k
K:
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(I+4))))
	bf = fq
	goto L
bg:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bg == 0 {
		goto a
	}
	cV = 2
	as = d + cV
	if v != cV {
		goto bH
	}
	if bg == f {
		goto bI
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if c1 != 0 {
		c3 = c1
		goto M
	}
	goto a
bH:
	cW = d + v
	cX = bg
	C = d
	bh = as
	bi = cW
	bj = cW - 2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX&65535 != f {
		goto x
	}
	at = 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(C+at))))
	if cY == 0 {
		goto a
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(k+at))))
	if cY != fs {
		goto x
	}
	cZ = at + 2
	if v != cZ {
		at = cZ
		goto bK
	}
	if base.B2i32(d == C)|base.B2i32(f&64512 != 56320) == 0 {
		goto bL
	}
bM:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if fu&64512 != 55296 {
		l = C
		goto d
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if fv&64512 != 56320 {
		l = C
		goto d
	}
x:
	au = 2
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if c0 != 0 {
		cX = c0
		C = C + au
		bh = bh + au
		bi = bi + au
		bj = bj + au
		goto bJ
	}
	goto a
bL:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if ft&64512 == 55296 {
		goto x
	}
	goto bM
M:
	c4 = c3
	w = as
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c4&65535 != f {
		goto N
	}
	if base.B2i32(f&64512 != 56320) == 0 {
		goto bO
	}
bP:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if fx&64512 != 55296 {
		goto bQ
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	if c5&64512 == 56320 {
		bk = c5
		goto O
	}
	K = w
	goto n
bR:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if c2&64512 != 56320 {
		l = d
		goto d
	}
	c3 = c2
	goto M
bI:
	if f&64512 == 55296 {
		goto bR
	}
	J = d
	goto h
O:
	if bk&65535 != 0 {
		c4 = bk
		w = w + 2
		goto bN
	}
	goto a
N:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	bk = fy
	goto O
bO:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if fw&64512 == 55296 {
		goto N
	}
	goto bP
bQ:
	K = w
	goto n
bi:
	av = 2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(p+av))))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(k+av))))
	if fA != fB {
		goto v
	}
	c8 = av + 2
	if v != c8 {
		av = c8
		goto bS
	}
	aw = bl
	goto bj
bk:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if fC&64512 == 55296 {
		goto v
	}
	goto bl
bm:
	c9 = (K - a4) >> 1
	goto bn
au:
	bq = -1
	L = *(*int32)(unsafe.Add(a, uint32(dc)))
	if L == 0 {
		ac = bq
		goto y
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	if dd&1 != 0 {
		ac = bq
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if L < 0 {
		goto bT
	}
bU:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = base.I32_extend16_s(dd)
	if br&2 != 0 {
		goto bV
	}
	bs = fJ
bW:
	if br < 0 {
		goto bX
	}
	Z = br >> 5
bY:
	e = bs + Z>>31&Z<<1
	de = 0
	if de < Z {
		goto bZ
	}
	q = de
b0:
	if base.B2i32(n == 0)|base.B2i32(L < -1) != 0 {
		P = e
		goto i
	}
	if base.B2i32(e == 0)|base.B2i32(q < -1) != 0 {
		goto b
	}
	if q&L < 0 {
		goto b1
	}
	if L < 0 {
		goto b2
	}
	aa = L
b3:
	if aa == 0 {
		P = e
		goto i
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if base.B2i32(g&-2048 == 55296)|base.B2i32(aa != 1) == 0 {
		goto b4
	}
	z = aa << 1
	if q < 0 {
		goto b5
	}
	if q < aa {
		goto b
	}
	dU = q << 1
	if dU == z-2 {
		goto b
	}
	dV = e + dU
	r = e
	bH = e + z
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = r + 2
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if fY != g {
		goto z
	}
	if z != 2 {
		goto b7
	}
	aF = bI
b8:
	if base.B2i32(g&64512 != 56320)|base.B2i32(e == r) == 0 {
		goto b9
	}
ca:
	if aF == dV {
		o = r
		goto e
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(aF-2))))
	if f2&-1024 != 55296 {
		o = r
		goto e
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if f3&64512 != 56320 {
		o = r
		goto e
	}
z:
	if bI != dV-z+2 {
		r = bI
		bH = bH + 2
		goto b6
	}
b:
	o = 0
e:
	Q = o
o:
	if Q != 0 {
		goto cb
	}
	dX = -1
cc:
	ac = dX
y:
	if j <= ac {
		dZ = bp
		bK = ac
		goto I
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	bJ = f4
	goto av
bT:
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fI == 0 {
		ac = bq
		goto y
	}
	goto bU
bV:
	bs = cm
	goto bW
bX:
	Z = fH
	goto bY
bZ:
	q = Z
	goto b0
i:
	Q = P
	goto o
b1:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if N == 0 {
		P = e
		goto i
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if bt|base.B2i32(N&63488 == 55296) == 0 {
		goto cd
	}
	if ax&65535 == 0 {
		goto b
	}
	x = e
	df = ax
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = x + 2
	if df&65535 != N {
		goto A
	}
	if bt != 0 {
		goto cf
	}
	bv = bu
cg:
	if base.B2i32(N&64512 != 56320)|base.B2i32(e == x) == 0 {
		goto ch
	}
ci:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(bv-2))))
	if fL&64512 != 55296 {
		o = x
		goto e
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if fM&64512 != 56320 {
		o = x
		goto e
	}
A:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dl != 0 {
		x = bu
		df = dl
		goto ce
	}
	goto b
cj:
	dm = e
	dn = ax
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dn&65535 == 0 {
		goto b
	}
	bw = dm + 2
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if do != N {
		dm = bw
		dn = do
		goto ck
	}
	o = bw
	goto e
cd:
	if ax&65535 != N {
		goto cj
	}
	P = e
	goto i
cf:
	ay = 2
	dg = bt
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(x+ay))))
	if dh == 0 {
		goto b
	}
	if dh != dg&65535 {
		goto A
	}
	di = 2
	dj = ay + di
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(n+ay+di))))
	if dk != 0 {
		ay = dj
		dg = dk
		goto cl
	}
	bv = x + dj
	goto cg
ch:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(x-2))))
	if fK&64512 == 55296 {
		goto A
	}
	goto ci
b2:
	bx = 0
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = bx + 2
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(n+bx))))
	if fN != 0 {
		bx = dp
		goto cm
	}
	aa = (dp - 2) >> 1
	goto b3
b4:
	if q < 0 {
		goto cn
	}
	if q == 0 {
		goto b
	}
	aA = e
	dG = q << 1
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if g == fQ {
		P = aA
		goto i
	}
	dH = 2
	dI = dG - dH
	if dI != 0 {
		aA = aA + dH
		dG = dI
		goto co
	}
	goto b
cn:
	if g&63488 != 55296 {
		goto cp
	}
	dv = 0
	if e == dv {
		y = dv
		goto g
	}
	dw = 0
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dx == dw {
		y = dw
		goto g
	}
	bz = e + 2
	if dx == g {
		goto cq
	}
	dA = 0
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if dB == dA {
		y = dA
		goto g
	}
	dC = dB
	bA = g & 56320
cr:
	O = e
	dD = dC
	az = bz
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD != g {
		goto P
	}
	if bA == 55296 {
		goto ct
	}
	if bA != 56320 {
		y = az
		goto g
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if fO&64512 == 55296 {
		goto P
	}
	y = az
g:
	Q = y
	goto o
l:
	y = ab
	goto g
cp:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dq == g {
		ab = e
		goto l
	}
	dr = e
	ds = dq
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 0
	if ds == dt {
		y = dt
		goto g
	}
	by = dr + 2
	du = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if du != g {
		dr = by
		ds = du
		goto cu
	}
	ab = by
	goto l
cq:
	dy = 55296
	if g&56320 != dy {
		ab = e
		goto l
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if dz&64512 == 56320 {
		dC = dz
		bA = dy
		goto cr
	}
	ab = e
	goto l
cv:
	y = 0
	goto g
Q:
	dF = 2
	if bB != 0 {
		O = O + dF
		dD = bB
		az = az + dF
		goto cs
	}
	goto cv
ct:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(O+4))))
	if dE&64512 == 56320 {
		bB = dE
		goto Q
	}
	ab = O + 2
	goto l
P:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(O+4))))
	bB = fP
	goto Q
b5:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bC == 0 {
		goto b
	}
	dJ = 2
	aB = e + dJ
	if z != dJ {
		goto cw
	}
	if bC == g {
		goto cx
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if dP != 0 {
		dR = dP
		goto R
	}
	goto b
cw:
	dK = e + z
	dL = bC
	D = e
	bD = aB
	bE = dK
	bF = dK - 2
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dL&65535 != g {
		goto B
	}
	aC = 2
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(D+aC))))
	if dM == 0 {
		goto b
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(n+aC))))
	if dM != fR {
		goto B
	}
	dN = aC + 2
	if z != dN {
		aC = dN
		goto cz
	}
	if base.B2i32(e == D)|base.B2i32(g&64512 != 56320) == 0 {
		goto cA
	}
cB:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if fT&64512 != 55296 {
		o = D
		goto e
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if fU&64512 != 56320 {
		o = D
		goto e
	}
B:
	aD = 2
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if dO != 0 {
		dL = dO
		D = D + aD
		bD = bD + aD
		bE = bE + aD
		bF = bF + aD
		goto cy
	}
	goto b
cA:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(D-2))))
	if fS&64512 == 55296 {
		goto B
	}
	goto cB
R:
	dS = dR
	A = aB
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dS&65535 != g {
		goto S
	}
	if base.B2i32(g&64512 != 56320) == 0 {
		goto cD
	}
cE:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if fW&64512 != 55296 {
		goto cF
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if dT&64512 == 56320 {
		bG = dT
		goto T
	}
	Q = A
	goto o
cG:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if dQ&64512 != 56320 {
		o = e
		goto e
	}
	dR = dQ
	goto R
cx:
	if g&64512 == 55296 {
		goto cG
	}
	P = e
	goto i
T:
	if bG&65535 != 0 {
		dS = bG
		A = A + 2
		goto cC
	}
	goto b
S:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	bG = fX
	goto T
cD:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if fV&64512 == 55296 {
		goto S
	}
	goto cE
cF:
	Q = A
	goto o
b7:
	aE = 2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(r+aE))))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(n+aE))))
	if fZ != f0 {
		goto z
	}
	dW = aE + 2
	if z != dW {
		aE = dW
		goto cH
	}
	aF = bH
	goto b8
b9:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(r-2))))
	if f1&64512 == 55296 {
		goto z
	}
	goto ca
cb:
	dX = (Q - bs) >> 1
	goto cc
aV:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	m.StepsLeft = b - 1
	f9 = Fn918(m, 0, 1000, ad+8)
	a = m.M
	b = m.StepsLeft
	eL = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	eM = 1000000000
	eN = base.I64_div_u_s(eL, eM)
	*(*int64)(unsafe.Add(a, uint32(bL))) = eN
	ga = base.I32_div_u_s(base.I32_wrap_i64(eL-eN*eM), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = base.I64_extend_i32_u(ga)
	goto aW
aX:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	if d0&16 != 0 {
		bM = d0
		bY = eQ
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	goto j
aY:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	if d1&16 != 0 {
		bM = d1
		bY = eR
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	goto j
ao:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gk = *(*int32)(unsafe.Add(a, uint32(d3)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+128))
	m.StepsLeft = b - 1
	m.T0[gl].(func(*base.Module, int32, int32))(m, d3, aQ)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	B = c + 12
	gm = *(*int32)(unsafe.Add(a, uint32(d4)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+32))
	m.StepsLeft = b - 1
	gp = m.T0[gn].(func(*base.Module, int32, int32, int32, int32) int32)(m, d4, h, B, c+80)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	d5 = *(*int32)(unsafe.Add(a, uint32(gq+d2)+4))
	bN = 0
	gr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if d6 < bN {
		goto cI
	}
	ae = d6 >> 5
cJ:
	gs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if d7&2 != 0 {
		goto cK
	}
	d8 = gs
cL:
	gt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d9 = base.I32_extend16_s(d7)
	if d9 < 0 {
		goto cM
	}
	aG = d9 >> 5
cN:
	if bN < aG {
		goto cO
	}
	bO = aG
cP:
	ea = aG - bO
	if ae < ea {
		goto cQ
	}
	eb = ea
cR:
	ec = 0
	if ec <= ae {
		goto cS
	}
	ed = ec
cT:
	m.StepsLeft = b - 1
	gu = Fn8759(m, i, bK, d5, d8, bO, ed)
	a = m.M
	b = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, uint32(h)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	m.StepsLeft = b - 1
	m.T0[gw].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B))) = 25837860
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if gx&4 == 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ee = gy - 4
	gz = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = gz - 1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	if ef != 0 {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eg = gA - 4
	if eg == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
C:
	aH = ae
	bQ = d5
	af = bK
	goto p
cI:
	ae = gr
	goto cJ
cK:
	d8 = c + 18
	goto cL
cM:
	aG = gt
	goto cN
cO:
	bO = bN
	goto cP
cQ:
	eb = ae
	goto cR
cS:
	ed = eb
	goto cT
r:
	*(*int32)(unsafe.Add(a, uint32(en))) = 1
	goto q
aa:
	aJ = gK
	goto ab
ac:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if uint32(ek) < uint32(gL) {
		goto r
	}
	goto ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(em+bU<<2)))
	if base.B2i32(S == 0)|base.B2i32(S == E) != 0 {
		goto r
	}
	gN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	if bV < 0 {
		goto cU
	}
	T = bV >> 5
cV:
	if T == 0 {
		aM = aL
		goto F
	}
	gO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if bV&2 != 0 {
		goto cW
	}
	er = gO
cX:
	es = 0
	if es < T {
		goto cY
	}
	et = es
cZ:
	m.StepsLeft = b - 1
	gP = Fn8749(m, E, er, T>>31&T, et)
	a = m.M
	b = m.StepsLeft
	aM = aL
	goto F
cU:
	T = gN
	goto cV
cW:
	er = S + 6
	goto cX
cY:
	et = T
	goto cZ
ag:
	ag = gV
	goto ah
ai:
	ey = ag
	goto aj
ak:
	bW = ey
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bW
	goto an
Z:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	goto c
}
