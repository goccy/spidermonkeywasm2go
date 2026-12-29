//go:build !arm64 && !amd64

package p33

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p32"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, dr, A, C, aO, aP, aQ, aR, aS, D, I, J, h, E, ds, X int32
	var c, i, K, aT, aU, aV, aW, aX, Y, Z, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, o, p, aa, F, d, ab int32
	var G, ac, be, bf, bg, bh, ad, ae, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, q, r, by, af, e, ag, L, ah int32
	var bz, bA, bB, bC, ai, aj, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, s, t, bT, bU, l, u, bV, ak, al, bW int32
	var N, am, an, bX, bY, dt, bZ, du, b0, dv, b1, b2, dw, b3, b4, b5 int32
	var b6, b7, ao, b8, b9, O, ca, ap, aq, cb, H, ar, P, dx, as, at int32
	var n, v, Q, cc, B, cd, ce, cf, dy, au, cg, av, aw, ch, R, f int32
	var g, S, ci, cj, ck, cl, cm, cn, ax, ay, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, w, x, cE, cF, az, dz int32
	var cG, aA, T, cH, U, j, k, cI, aB, cJ, aC, cK, cL, cM, cN, cO int32
	var cP, cQ, aD, aE, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, y, z, aF, aG int32
	var dA, df, aH, aI, V, aJ, aK, dg, dh, aL, di, dj, dk, W, aM, dl int32
	var dm int32
	var dn, do, dp, dq, dB, dC, dD, dE int64
	_ = ds
	aN = 0
	dr = m.G0
	A = dr - 336
	m.G0 = A
	dn = 4611686018427387904
	do = base.I64_extend_i32_u(l1)
	dp = base.I64_div_u_s(dn, do)
	if 4097 <= uint32(l1) {
		goto B
	}
	aQ = 64
	aR = l1 - int32(uint32(l1)>>1)
	if uint32(aQ) <= uint32(aR) {
		goto C
	}
	aS = aR
D:
	D = aS
E:
	dq = base.I64_extend_i32_u(base.B2i32(dp*do != dn)) + dp
	I = 1
	J = aN
	h = aN
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 0
	ds = base.B2i32(uint32(h) < uint32(l1))
	if uint32(h) < uint32(l1) {
		goto G
	}
	ap = 1
	aq = E
H:
	if uint32(J) < 2 {
		dj = I
		dk = J
		goto i
	}
	cb = h * 11
	H = I
	ar = J
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ar - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(P+(A+270)))))
	if uint32(dx) < uint32(aq) {
		dj = H
		dk = ar
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(A+4+P<<2)))
	at = 1
	n = int32(uint32(as) >> (uint(at) % 32))
	v = int32(uint32(H) >> (uint(at) % 32))
	Q = n + v
	cc = 0
	if base.B2i32(uint32(Q) <= uint32(l3))&base.B2i32((as|H)&at == cc) == cc {
		goto J
	}
	aL = Q << 1
K:
	di = 1
	if uint32(di) < uint32(P) {
		H = aL
		ar = P
		goto I
	}
	W = di
	aM = aL
L:
	*(*uint8)(unsafe.Add(a, uint32(A+270+W))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(A+4+W<<2))) = aM
	if uint32(h) < uint32(l1) {
		goto M
	}
	if aM&1 == 0 {
		goto N
	}
O:
	m.G0 = A + 336
	m.StepsLeft = b
	return
B:
	C = 1
	aO = base.I32_clz(l1|C) ^ 31
	aP = int32(uint32(aO)>>(uint(C)%32)) + aO&C
	D = int32(uint32(int32(int64(C<<(uint(aP)%32))+int64(int32(uint32(l1)>>(uint(aP)%32))))) >> (uint(C) % 32))
	goto E
C:
	aS = aQ
	goto D
G:
	X = h * 11
	c = l0 + X
	i = l1 - h
	if uint32(i) < uint32(D) {
		goto j
	}
	if 2 <= uint32(i) {
		goto P
	}
	b4 = i
Q:
	b5 = 1
	O = b4<<(uint(b5)%32) | b5
k:
	ca = 1
	ap = O
	aq = base.I32_wrap_i64(base.I64_clz(dq*base.I64_extend_i32_u(h<<1+int32(uint32(O)>>(uint(ca)%32))) ^ (base.I64_extend_i32_u(h-int32(uint32(I)>>(uint(ca)%32)))+base.I64_extend_i32_u(h))*dq))
	goto H
j:
	if uint32(i) < uint32(D) {
		goto R
	}
	b6 = D
S:
	if l4 == 0 {
		O = b6 << 1
		goto k
	}
	b7 = 32
	if uint32(b7) <= uint32(i) {
		goto T
	}
	ao = i
U:
	b8 = 0
	m.StepsLeft = b - 1
	Fn224(m, c, ao, l2, l3, b8, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	O = ao<<(uint(b9)%32) | b9
	goto k
P:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aT != K {
		Y = K
		Z = aT
		goto l
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aU != aV {
		Y = aV
		Z = aU
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if aW == aX {
		goto V
	}
	Y = aX
	Z = aW
l:
	if uint32(Z) < uint32(Y) {
		goto m
	}
n:
	af = 2
	if i == af {
		l = af
		u = E
		goto a
	}
	e = c
	ag = K
	L = af
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+22))))
	if ag&255 != ah {
		ai = ah
		aj = ag
		goto o
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e+23))))
	if bz != bA {
		ai = bA
		aj = bz
		goto o
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if bB == bC {
		goto X
	}
	ai = bC
	aj = bB
o:
	if uint32(ai) <= uint32(aj&255) {
		goto g
	}
	l = L
	u = E
a:
	if uint32(l) < uint32(D) {
		goto j
	}
	if u == 0 {
		goto p
	}
	bV = int32(uint32(l) >> 1)
	if bV == 0 {
		goto p
	}
	ak = l0
	al = l0 + l*11
	bW = bV
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ak + X
	dB = *(*int64)(unsafe.Add(a, uint32(N)))
	am = al + X
	an = 11
	bX = am - an
	dC = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(N))) = dC
	*(*int64)(unsafe.Add(a, uint32(bX))) = dB
	bY = N + 8
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	bZ = am - 3
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(du)
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(dt)
	b0 = N + 10
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = 1
	b2 = am - b1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(dv)
	b3 = bW - b1
	if b3 != 0 {
		ak = ak + an
		al = al - an
		bW = b3
		goto Y
	}
p:
	b4 = l
	goto Q
q:
	l = i
	u = bU
	goto a
m:
	aa = 2
	F = 1
	if i == aa {
		l = aa
		u = F
		goto a
	}
	d = c
	ab = K
	G = aa
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+22))))
	if ab&255 != ac {
		ad = ab
		ae = ac
		goto r
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d+23))))
	if be != bf {
		ad = be
		ae = bf
		goto r
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if bg == bh {
		goto aa
	}
	ad = bg
	ae = bh
r:
	if uint32(ad&255) < uint32(ae) {
		goto s
	}
	l = G
	u = F
	goto a
V:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aY != aZ {
		o = aY
		p = aZ
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if a0 != a1 {
		o = a0
		p = a1
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a2 != a3 {
		o = a2
		p = a3
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if a4 != a5 {
		o = a4
		p = a5
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if a6 != a7 {
		o = a6
		p = a7
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if a8 != a9 {
		o = a8
		p = a9
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ba != bb {
		o = ba
		p = bb
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bc == bd {
		goto n
	}
	o = bc
	p = bd
b:
	if uint32(p) <= uint32(o) {
		goto n
	}
	goto m
ab:
	bU = F
	goto q
s:
	by = G + 1
	if i != by {
		d = d + 11
		ab = ac
		G = by
		goto Z
	}
	goto ab
aa:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	if bi != bj {
		q = bi
		r = bj
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if bk != bl {
		q = bk
		r = bl
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if bm != bn {
		q = bm
		r = bn
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	if bo != bp {
		q = bo
		r = bp
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	if bq != br {
		q = bq
		r = br
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+19))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+30))))
	if bs != bt {
		q = bs
		r = bt
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+31))))
	if bu != bv {
		q = bu
		r = bv
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+21))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if bw == bx {
		l = G
		u = F
		goto a
	}
	q = bw
	r = bx
c:
	if uint32(r) <= uint32(q) {
		l = G
		u = F
		goto a
	}
	goto s
ac:
	bU = E
	goto q
g:
	bT = L + 1
	if i != bT {
		e = e + 11
		ag = ah
		L = bT
		goto W
	}
	goto ac
X:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+25))))
	if bD != bE {
		s = bE
		t = bD
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if bF != bG {
		s = bG
		t = bF
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if bH != bI {
		s = bI
		t = bH
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+28))))
	if bJ != bK {
		s = bK
		t = bJ
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e+29))))
	if bL != bM {
		s = bM
		t = bL
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e+19))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e+30))))
	if bN != bO {
		s = bO
		t = bN
		goto d
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+31))))
	if bP != bQ {
		s = bQ
		t = bP
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e+21))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
	if bR == bS {
		goto g
	}
	s = bS
	t = bR
d:
	if uint32(t) < uint32(s) {
		l = L
		u = E
		goto a
	}
	goto g
R:
	b6 = i
	goto S
T:
	ao = b7
	goto U
i:
	W = dk
	aM = dj
	goto L
t:
	if H&1 == 0 {
		goto ad
	}
ae:
	cf = 0
	if base.B2i32(v == cf)|base.B2i32(n == cf) != 0 {
		goto h
	}
	dy = base.B2i32(uint32(v) < uint32(n))
	if uint32(v) < uint32(n) {
		goto af
	}
	au = n
ag:
	if uint32(l3) < uint32(au) {
		goto h
	}
	cg = 11
	av = B + n*cg
	aw = au * cg
	if aw != 0 {
		goto ah
	}
ai:
	R = l2 + aw
	if dy == 0 {
		goto aj
	}
	U = l0 - 11 + cb
	j = R
	k = av
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 11
	aB = k - cI
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = j - cI
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cJ != cK {
		aD = cJ
		aE = cK
		goto u
	}
	cL = 10
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k-cL))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j-cL))))
	if cM != cN {
		aD = cM
		aE = cN
		goto u
	}
	cO = 9
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k-cO))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j-cO))))
	if cP == cQ {
		goto al
	}
	aD = cP
	aE = cQ
u:
	if uint32(aD) < uint32(aE) {
		goto v
	}
w:
	aF = 0
	aG = aC
am:
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+7))
	*(*int32)(unsafe.Add(a, uint32(U)+7)) = dA
	dE = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(U))) = dE
	df = 11
	aH = aC + aF*df
	aI = aB + (aF^1)*df
	if B != aI {
		goto an
	}
ao:
	V = l2
	aJ = aH
	aK = aI
x:
	dg = aJ - V
	if dg == 0 {
		goto h
	}
	base.MemoryCopy(m, aK, V, dg)
h:
	dh = 1
	aL = Q<<(uint(dh)%32) | dh
	goto K
ap:
	cd = 1
	m.StepsLeft = b - 1
	Fn224(m, B, n, l2, l3, base.I32_clz(n|cd)<<(uint(cd)%32)^62, 0)
	a = m.M
	b = m.StepsLeft
	goto t
J:
	B = l0 + (h-Q)*11
	if as&1 == 0 {
		goto ap
	}
	goto t
ad:
	ce = 1
	m.StepsLeft = b - 1
	Fn224(m, B+n*11, v, l2, l3, base.I32_clz(v|ce)<<(uint(ce)%32)^62, 0)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	au = v
	goto ag
ah:
	if uint32(v) < uint32(n) {
		goto aq
	}
	ch = B
ar:
	base.MemoryCopy(m, l2, ch, aw)
	goto ai
aq:
	ch = av
	goto ar
aj:
	f = l2
	g = av
	S = B
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ci != cj {
		ax = ci
		ay = cj
		goto y
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ck != cl {
		ax = ck
		ay = cl
		goto y
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cm == cn {
		goto at
	}
	ax = cm
	ay = cn
y:
	if uint32(ax) < uint32(ay) {
		goto z
	}
A:
	cE = 1
	cF = 0
	az = f
au:
	dz = *(*int32)(unsafe.Add(a, uint32(az)+7))
	*(*int32)(unsafe.Add(a, uint32(S)+7)) = dz
	dD = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(S))) = dD
	cG = 11
	aA = S + cG
	T = f + cE*cG
	if T == R {
		V = T
		aJ = R
		aK = aA
		goto x
	}
	cH = g + cF*11
	if cH != l0+cb {
		f = T
		g = cH
		S = aA
		goto as
	}
	V = T
	aJ = R
	aK = aA
	goto x
z:
	cE = 0
	cF = 1
	az = g
	goto au
at:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if co != cp {
		w = co
		x = cp
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cq != cr {
		w = cq
		x = cr
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if cs != ct {
		w = cs
		x = ct
		goto e
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if cu != cv {
		w = cu
		x = cv
		goto e
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if cw != cx {
		w = cw
		x = cx
		goto e
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cy != cz {
		w = cy
		x = cz
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if cA != cB {
		w = cA
		x = cB
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if cC == cD {
		goto A
	}
	w = cC
	x = cD
e:
	if uint32(x) <= uint32(w) {
		goto A
	}
	goto z
v:
	aF = 1
	aG = aB
	goto am
al:
	cR = 8
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k-cR))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j-cR))))
	if cS != cT {
		y = cS
		z = cT
		goto f
	}
	cU = 7
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k-cU))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j-cU))))
	if cV != cW {
		y = cV
		z = cW
		goto f
	}
	cX = 6
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k-cX))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j-cX))))
	if cY != cZ {
		y = cY
		z = cZ
		goto f
	}
	c0 = 5
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(k-c0))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j-c0))))
	if c1 != c2 {
		y = c1
		z = c2
		goto f
	}
	c3 = 4
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k-c3))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(j-c3))))
	if c4 != c5 {
		y = c4
		z = c5
		goto f
	}
	c6 = 3
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k-c6))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(j-c6))))
	if c7 != c8 {
		y = c7
		z = c8
		goto f
	}
	c9 = 2
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k-c9))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(j-c9))))
	if da != db {
		y = da
		z = db
		goto f
	}
	dc = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(k-dc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(j-dc))))
	if dd == de {
		goto w
	}
	y = dd
	z = de
f:
	if uint32(z) <= uint32(y) {
		goto w
	}
	goto v
an:
	if l2 != aH {
		U = U - 11
		j = aH
		k = aI
		goto ak
	}
	goto ao
M:
	dl = 1
	I = ap
	J = W + dl
	h = int32(uint32(ap)>>(uint(dl)%32)) + h
	goto F
N:
	dm = 1
	m.StepsLeft = b - 1
	Fn224(m, l0, l1, l2, l3, base.I32_clz(l1|dm)<<(uint(dm)%32)^62, 0)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var AU, co, gG, k, o, cv, aj, dl, p, q, AV, cw, cx, gH, gI, gJ int32
	var gK, dm, dn, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, aw, ax, cp, cy, g1, g2, g3, g4, do, dp, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, ay, az, hl int32
	var hm, hn, ho, hp, dq, dr, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, aA, aB, ds, hG, b, dt, AW, hH, hI, hJ int32
	var hK, hL, hM, hN, du, dv, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, aC, aD, h4, dw, cz, dx, dy, cq, h5, h6 int32
	var h7, g, cA, dz, h8, h9, ia, ib, ic, id, dA, dB, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, aE, aF, iw int32
	var ix, cB, iy, cC, iz, dC, iA, AX, iB, iC, iD, iE, iF, iG, iH, iI int32
	var dD, dE, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, aG, aH, i0, i1, cD, i2, cE, i3, i4, AY, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, dF, dG, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, aI, aJ, ju, jv, cF, jw, cG, jx int32
	var jy, AZ, jz, jA, jB, jC, jD, jE, jF, jG, dH, dI, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, aK, aL, jY int32
	var jZ, cH, j0, dJ, j1, j2, A0, j3, dK, cI, dL, dM, j4, N, cJ, dN int32
	var j5, j6, j7, j8, j9, ka, dO, dP, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, aM, aN, ks, kt, cK, ku, dQ int32
	var kv, kw, kx, A1, ky, dR, cL, kz, ak, dS, kA, kB, A2, cM, dT, kC int32
	var kD, dU, ch, cN, A3, kE, kF, A4, kG, dV, dW, kH, kI, kJ, A5, A6 int32
	var aO, kK, A7, kL, cO, kM, A8, ce, ci, kN, kO, A9, Ba, kP, Bb, Bc int32
	var Bd, kQ, Be, Bf, kR, dX, cP, dY, dZ, cr, kS, kT, kU, h, d0, cf int32
	var kV, kW, kX, kY, kZ, k0, d1, d2, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, aP, aQ, lh, li, d3, lj, Bg, lk int32
	var ll, lm, ln, lo, lp, lq, lr, d4, d5, ls, lt, lu, lv, lw, lx, ly int32
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, aR, aS, lI, lJ, lK, Bh, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, d6, d7, lT, lU, lV, lW, lX, lY, lZ int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, aT, aU, mf, mg, mh, Bi, mi int32
	var mj, mk, ml, mm, mn, mo, mp, d8, d9, mq, mr, ms, mt, mu, mv, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, aV, aW, mH, ea, eb, mI int32
	var ec, mJ, mK, Bj, mL, ed, cQ, ee, ef, mM, O, eg, cR, mN, mO, mP int32
	var mQ, mR, mS, eh, ei, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, aX, aY, na, ej, ek, nb, el, nc, nd, ne int32
	var Bk, nf, em, cS, al, ng, en, nh, Bl, eo, cs, cT, ni, ep, cj, cU int32
	var Bm, nj, nk, Bn, nl, eq, er, nm, nn, no, Bo, es, Bp, r, c, an int32
	var cg, np, ao, f, Bq, Br, nq, nr, ns, nt, nu, nv, et, eu, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, aZ, a0 int32
	var a1, cV, ev, nM, nN, nO, nP, ew, ex, nQ, nR, nS, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, a2, a3, oa int32
	var ob, oc, od, oe, of, og, ey, ez, eA, s, y, z, oh, ad, oi, oj int32
	var ok, ol, om, eB, eC, on, oo, op, oq, or, os, ot, ou, ov, ow, ox int32
	var oy, oz, oA, oB, oC, a4, a5, ap, oD, oE, oF, oG, oH, oI, eD, eE int32
	var eF, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int32
	var oY, oZ, o0, o1, a6, a7, eG, o2, o3, o4, o5, o6, P, Q, cW, cX int32
	var o7, o8, o9, pa, pb, pc, eH, eI, pd, pe, pf, pg, ph, pi, pj, pk int32
	var pl, pm, pn, po, pp, pq, pr, ps, a8, a9, eJ, eK, Bs, Bt, Bu, Bv int32
	var pt, pu, pv, pw, px, py, eL, eM, pz, pA, pB, pC, pD, pE, pF, pG int32
	var pH, pI, pJ, pK, pL, pM, pN, pO, ba, bb, bc, cY, eN, pP, pQ, pR int32
	var pS, eO, eP, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5 int32
	var p6, p7, p8, p9, qa, qb, qc, bd, be, qd, qe, qf, qg, qh, qi, qj int32
	var eQ, eR, eS, t, A, B, qk, ae, ql, qm, qn, qo, qp, eT, eU, qq int32
	var qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, bf int32
	var bg, aq, qG, qH, qI, qJ, qK, qL, eV, eW, eX, qM, qN, qO, qP, qQ int32
	var qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, bh, bi int32
	var eY, q5, q6, q7, q8, q9, R, S, cZ, c0, ra, rb, rc, rd, re, rf int32
	var eZ, e0, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt int32
	var ru, rv, bj, bk, e1, e2, Bw, Bx, By, Bz, am, rw, rx, ry, rz, rA int32
	var rB, e3, e4, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, rQ, rR, bl, bm, bn, c1, e5, rS, rT, rU, rV, e6, e7, rW, rX int32
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd int32
	var se, sf, bo, bp, sg, sh, si, sj, sk, sl, sm, e8, e9, fa, u, C int32
	var D, sn, af, so, sp, sq, sr, ss, fb, fc, st, su, sv, sw, sx, sy int32
	var sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, bq, br, ar, sJ, sK, sL int32
	var sM, sN, sO, fd, fe, ff, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY int32
	var sZ, s0, s1, s2, s3, s4, s5, s6, s7, bs, bt, fg, s8, s9, ta, tb int32
	var tc, T, U, c2, c3, td, te, tf, tg, th, ti, fh, fi, tj, tk, tl int32
	var tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, bu, bv, fj int32
	var fk, BA, BB, BC, BD, tz, i, bw, tA, tB, tC, tD, tE, tF, fl, fm int32
	var tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var bx, by, bz, c4, fn, tW, tX, tY, tZ, fo, fp, t0, t1, t2, t3, t4 int32
	var t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, bA int32
	var bB, uk, ul, um, un, uo, up, uq, fq, fr, fs, v, E, F, ur, ag int32
	var us, ut, uu, uv, uw, ft, fu, ux, uy, uz, uA, uB, uC, uD, uE, uF int32
	var uG, uH, uI, uJ, uK, uL, uM, bC, bD, as, uN, uO, uP, uQ, uR, uS int32
	var fv, fw, fx, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5 int32
	var u6, u7, u8, u9, va, vb, bE, bF, fy, vc, vd, ve, vf, vg, V, W int32
	var c5, c6, vh, vi, vj, vk, vl, vm, fz, fA, vn, vo, vp, vq, vr, vs int32
	var vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, bG, bH, fB, fC, BE, BF int32
	var BG, BH, vD, vE, e, av, vF, vG, vH, vI, vJ, vK, fD, fE, vL, vM int32
	var vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, bI, bJ int32
	var bK, c7, fF, v1, v2, v3, v4, fG, fH, v5, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, bL, bM, wp int32
	var wq, wr, ws, wt, wu, wv, fI, fJ, fK, w, G, H, ww, ah, wx, wy int32
	var wz, wA, wB, fL, fM, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM int32
	var wN, wO, wP, wQ, wR, bN, bO, at, wS, wT, wU, wV, wW, wX, fN, fO int32
	var fP, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc int32
	var xd, xe, xf, xg, bP, bQ, fQ, xh, xi, xj, xk, xl, X, Y, c8, c9 int32
	var xm, xn, xo, xp, xq, xr, fR, fS, xs, xt, xu, xv, xw, xx, xy, xz int32
	var xA, xB, xC, xD, xE, xF, xG, xH, bR, bS, fT, fU, BI, BJ, BK, BL int32
	var j, bT, xI, xJ, xK, xL, xM, xN, fV, fW, xO, xP, xQ, xR, xS, xT int32
	var xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, bU, bV, bW, da, fX, x4 int32
	var x5, x6, x7, fY, fZ, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi int32
	var yj, yk, yl, ym, yn, yo, yp, yq, yr, bX, bY, ys, yt, yu, yv, yw int32
	var yx, yy, f0, f1, f2, x, I, J, yz, ai, yA, yB, yC, yD, yE, f3 int32
	var f4, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT int32
	var yU, bZ, b0, au, yV, yW, yX, yY, yZ, y0, f5, f6, f7, y1, y2, y3 int32
	var y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj int32
	var b1, b2, f8, zk, zl, zm, zn, zo, Z, aa, db, dc, zp, zq, zr, zs int32
	var zt, zu, f9, ga, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, b3, b4, gb, gc, BM, BN, BO, BP, b5, dd, zL, n int32
	var zM, BQ, ct, ck, zN, gd, zO, ge, zP, gf, gg, BR, BS, BT, gh, zQ int32
	var zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, b6, b7 int32
	var de, df, dg, gi, gj, gk, gl, gm, gn, gp, BU, K, cl, z5, z6, z7 int32
	var gq, gr, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, b8, b9, BV, ab, Ag, Ah int32
	var Ai, Aj, Ak, l, dh, Al, BW, cu, cm, Am, gs, An, gt, Ao, gu, gv int32
	var BX, BY, BZ, gw, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA int32
	var AB, AC, AD, ca, cb, di, dj, dk, gx, gy, gz, gA, gB, gC, gD, B0 int32
	var L, cn, AE, AF, AG, gE, gF, AH, AI, AJ, AK, AL, AM, AN, AO, cc int32
	var cd, B1, ac, AP, AQ int32
	var B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch int64
	var Ci, Cj, Ck, Cl, AR, AS, AT, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu int64
	var Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK int64
	var CL, CM, CN, CO, CP, CQ, CR int64
	AU = m.G0
	co = AU - 16
	m.G0 = co
	if uint32(l1) < 33 {
		goto b9
	}
	gG = l2 - 11
	k = l0
	o = l1
	cv = l4
	aj = l5
al:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if cv == 0 {
		goto ca
	}
	dl = int32(uint32(o) >> 3)
	p = k + dl*77
	q = k + dl*44
	if 64 <= uint32(o) {
		goto cb
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cx != cw {
		dm = cw
		dn = cx
		goto am
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gH != gI {
		dm = gH
		dn = gI
		goto am
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if gJ == gK {
		goto cc
	}
	dm = gJ
	dn = gK
am:
	cp = base.B2i32(uint32(dm) < uint32(dn))
an:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cy != cx {
		do = cy
		dp = cx
		goto ao
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if g1 != g2 {
		do = g1
		dp = g2
		goto ao
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if g3 == g4 {
		goto cd
	}
	do = g3
	dp = g4
ao:
	hl = base.B2i32(uint32(do) < uint32(dp))
ce:
	if hl != cp {
		b = k
		goto Z
	}
cf:
	if cy != cw {
		dq = cy
		dr = cw
		goto ap
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if hm != hn {
		dq = hm
		dr = hn
		goto ap
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if ho == hp {
		goto cg
	}
	dq = ho
	dr = hp
ap:
	ds = base.B2i32(uint32(dq) < uint32(dr))
aq:
	if ds^cp != 0 {
		goto ch
	}
	hG = q
ci:
	b = hG
Z:
	dt = cv - 1
	AW = *(*int32)(unsafe.Add(a, uint32(b)+7))
	*(*int32)(unsafe.Add(a, uint32(co)+7)) = AW
	B2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(co))) = B2
	hH = base.I32_div_u_s(b-k, int32(11))
	if aj == 0 {
		goto aa
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hI != hJ {
		du = hI
		dv = hJ
		goto ar
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if hK != hL {
		du = hK
		dv = hL
		goto ar
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	if hM == hN {
		goto cj
	}
	du = hM
	dv = hN
ar:
	if uint32(du) < uint32(dv) {
		goto aa
	}
ab:
	if uint32(l3) < uint32(o) {
		goto as
	}
	kR = o * 11
	dX = l2 + kR
	cP = k
	dY = 0
	dZ = dX
	cr = hH
ck:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	kS = cr - 3
	if uint32(kS) <= uint32(cr) {
		goto cl
	}
	kT = 0
cm:
	kU = k + kT*11
	if uint32(cP) < uint32(kU) {
		goto cn
	}
	cQ = cP
	ee = dY
	ef = dZ
co:
	mM = k + cr*11
	if uint32(cQ) < uint32(mM) {
		goto cp
	}
	cS = cQ
	al = ee
	ng = ef
cq:
	if o != cr {
		goto cr
	}
	eo = al * 11
	if eo != 0 {
		goto cs
	}
ct:
	if o == al {
		goto W
	}
	cs = o - al
	cT = k + eo
	ni = 0
	if al+1 != o {
		goto cu
	}
	er = ni
cv:
	nm = 11
	nn = cT + er*nm
	no = dX + (er^-1)*nm
	Bo = *(*int32)(unsafe.Add(a, uint32(no)+7))
	*(*int32)(unsafe.Add(a, uint32(nn)+7)) = Bo
	Cl = *(*int64)(unsafe.Add(a, uint32(no)))
	*(*int64)(unsafe.Add(a, uint32(nn))) = Cl
cw:
	if uint32(al) <= uint32(o) {
		goto cx
	}
	es = 25335936
	Bp = m.G0
	r = Bp - 32
	m.G0 = r
	if uint32(al) <= uint32(o) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	AS = 154618822656
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(r+12) | AS
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(r+8) | AS
	m.StepsLeft = d - 1
	Fn197(m, 8389200, r+16, es)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = co + 16
	m.StepsLeft = d
	return
ac:
	if uint32(an) < 2 {
		goto W
	}
	cg = int32(uint32(an) >> 1)
	if uint32(an) <= 15 {
		goto cz
	}
	am = l2 + an*11
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if rw != rx {
		e3 = rx
		e4 = rw
		goto at
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ry != rz {
		e3 = rz
		e4 = ry
		goto at
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if rA == rB {
		goto cA
	}
	e3 = rB
	e4 = rA
at:
	bn = base.B2i32(uint32(e4) < uint32(e3))
au:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if c1 != e5 {
		e6 = e5
		e7 = c1
		goto av
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	if rS != rT {
		e6 = rT
		e7 = rS
		goto av
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if rU == rV {
		goto cB
	}
	e6 = rV
	e7 = rU
av:
	rW = 11
	rX = c + bn*rW
	rY = c + (bn^1)*rW
	if uint32(e6) <= uint32(e7) {
		e8 = rX
		e9 = rY
		goto ad
	}
	sj = e5
	sk = rX
	sl = rY
	sm = 2
cC:
	fa = sj
	u = sk
	C = sl
	D = c + 33
	sn = sm
cD:
	af = c + sn*11
	so = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if so != fa {
		fb = fa
		fc = so
		goto aw
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if sp != sq {
		fb = sq
		fc = sp
		goto aw
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if sr == ss {
		goto cE
	}
	fb = ss
	fc = sr
aw:
	ar = base.B2i32(uint32(fc) < uint32(fb))
ax:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if sJ != sK {
		fd = sJ
		fe = sK
		goto ay
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if sL != sM {
		fd = sL
		fe = sM
		goto ay
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if sN == sO {
		goto cF
	}
	fd = sN
	fe = sO
ay:
	if ar != 0 {
		goto cG
	}
	ff = u
cH:
	if uint32(fd) < uint32(fe) {
		s8 = ff
		goto az
	}
	ta = ff
cI:
	if ar != 0 {
		goto cJ
	}
	tb = D
cK:
	if ar != 0 {
		goto cL
	}
	tc = C
cM:
	T = tb
	U = tc
	c2 = af
	c3 = ta
aA:
	td = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if td != te {
		fh = td
		fi = te
		goto aB
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if tf != tg {
		fh = tf
		fi = tg
		goto aB
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if th == ti {
		goto cN
	}
	fh = th
	fi = ti
aB:
	if uint32(fh) < uint32(fi) {
		goto aC
	}
aD:
	fj = T
	fk = U
cO:
	BA = *(*int32)(unsafe.Add(a, uint32(c3)+7))
	*(*int32)(unsafe.Add(a, uint32(am)+7)) = BA
	Cw = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(am))) = Cw
	BB = *(*int32)(unsafe.Add(a, uint32(fk)+7))
	*(*int32)(unsafe.Add(a, uint32(am)+18)) = BB
	Cx = *(*int64)(unsafe.Add(a, uint32(fk)))
	*(*int64)(unsafe.Add(a, uint32(am)+11)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(fj)))
	*(*int64)(unsafe.Add(a, uint32(am)+22)) = Cy
	BC = *(*int32)(unsafe.Add(a, uint32(fj)+7))
	*(*int32)(unsafe.Add(a, uint32(am)+29)) = BC
	Cz = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(am)+33)) = Cz
	BD = *(*int32)(unsafe.Add(a, uint32(c2)+7))
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = BD
	tz = 44
	i = c + tz
	bw = am + tz
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	if tA != tB {
		fl = tB
		fm = tA
		goto aE
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if tC != tD {
		fl = tD
		fm = tC
		goto aE
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	if tE == tF {
		goto cP
	}
	fl = tF
	fm = tE
aE:
	bz = base.B2i32(uint32(fm) < uint32(fl))
aF:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+33)))
	if c4 != fn {
		fo = fn
		fp = c4
		goto aG
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+23)))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+34)))
	if tW != tX {
		fo = tX
		fp = tW
		goto aG
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+35)))
	if tY == tZ {
		goto cQ
	}
	fo = tZ
	fp = tY
aG:
	t0 = 11
	t1 = i + bz*t0
	t2 = i + (bz^1)*t0
	if uint32(fo) <= uint32(fp) {
		fq = t1
		fr = t2
		goto ae
	}
	un = fn
	uo = t1
	up = t2
	uq = 2
cR:
	fs = un
	v = uo
	E = up
	F = c + 77
	ur = uq
cS:
	ag = i + ur*11
	us = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if us != fs {
		ft = fs
		fu = us
		goto aH
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if ut != uu {
		ft = uu
		fu = ut
		goto aH
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if uv == uw {
		goto cT
	}
	ft = uw
	fu = uv
aH:
	as = base.B2i32(uint32(fu) < uint32(ft))
aI:
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uN != uO {
		fv = uN
		fw = uO
		goto aJ
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if uP != uQ {
		fv = uP
		fw = uQ
		goto aJ
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if uR == uS {
		goto cU
	}
	fv = uR
	fw = uS
aJ:
	if as != 0 {
		goto cV
	}
	fx = v
cW:
	if uint32(fv) < uint32(fw) {
		vc = fx
		goto aK
	}
	ve = fx
cX:
	if as != 0 {
		goto cY
	}
	vf = F
cZ:
	if as != 0 {
		goto c0
	}
	vg = E
c1:
	V = vf
	W = vg
	c5 = ag
	c6 = ve
aL:
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if vh != vi {
		fz = vh
		fA = vi
		goto aM
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if vj != vk {
		fz = vj
		fA = vk
		goto aM
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if vl == vm {
		goto c2
	}
	fz = vl
	fA = vm
aM:
	if uint32(fz) < uint32(fA) {
		goto aN
	}
aO:
	fB = V
	fC = W
c3:
	BE = *(*int32)(unsafe.Add(a, uint32(c6)+7))
	*(*int32)(unsafe.Add(a, uint32(bw)+7)) = BE
	CA = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(bw))) = CA
	BF = *(*int32)(unsafe.Add(a, uint32(fC)+7))
	*(*int32)(unsafe.Add(a, uint32(bw)+18)) = BF
	CB = *(*int64)(unsafe.Add(a, uint32(fC)))
	*(*int64)(unsafe.Add(a, uint32(bw)+11)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(fB)))
	*(*int64)(unsafe.Add(a, uint32(bw)+22)) = CC
	BG = *(*int32)(unsafe.Add(a, uint32(fB)+7))
	*(*int32)(unsafe.Add(a, uint32(bw)+29)) = BG
	CD = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(bw)+33)) = CD
	BH = *(*int32)(unsafe.Add(a, uint32(c5)+7))
	*(*int32)(unsafe.Add(a, uint32(bw)+40)) = BH
	vD = 8
	m.StepsLeft = d - 1
	Fn228(m, am, vD, l2)
	a = m.M
	d = m.StepsLeft
	vE = cg * 11
	e = c + vE
	av = am + 88
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if vF != vG {
		fD = vG
		fE = vF
		goto aP
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if vH != vI {
		fD = vI
		fE = vH
		goto aP
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if vJ == vK {
		goto c4
	}
	fD = vK
	fE = vJ
aP:
	bK = base.B2i32(uint32(fE) < uint32(fD))
aQ:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	if c7 != fF {
		fG = fF
		fH = c7
		goto aR
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	if v1 != v2 {
		fG = v2
		fH = v1
		goto aR
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if v3 == v4 {
		goto c5
	}
	fG = v4
	fH = v3
aR:
	v5 = 11
	v6 = e + bK*v5
	v7 = e + (bK^1)*v5
	if uint32(fG) <= uint32(fH) {
		fI = v6
		fJ = v7
		goto af
	}
	ws = fF
	wt = v6
	wu = v7
	wv = 2
c6:
	fK = ws
	w = wt
	G = wu
	H = e + 33
	ww = wv
c7:
	ah = e + ww*11
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if wx != fK {
		fL = fK
		fM = wx
		goto aS
	}
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if wy != wz {
		fL = wz
		fM = wy
		goto aS
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if wA == wB {
		goto c8
	}
	fL = wB
	fM = wA
aS:
	at = base.B2i32(uint32(fM) < uint32(fL))
aT:
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if wS != wT {
		fN = wS
		fO = wT
		goto aU
	}
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if wU != wV {
		fN = wU
		fO = wV
		goto aU
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	if wW == wX {
		goto c9
	}
	fN = wW
	fO = wX
aU:
	if at != 0 {
		goto da
	}
	fP = w
db:
	if uint32(fN) < uint32(fO) {
		xh = fP
		goto aV
	}
	xj = fP
dc:
	if at != 0 {
		goto dd
	}
	xk = H
de:
	if at != 0 {
		goto df
	}
	xl = G
dg:
	X = xk
	Y = xl
	c8 = ah
	c9 = xj
aW:
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if xm != xn {
		fR = xm
		fS = xn
		goto aX
	}
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if xo != xp {
		fR = xo
		fS = xp
		goto aX
	}
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if xq == xr {
		goto dh
	}
	fR = xq
	fS = xr
aX:
	if uint32(fR) < uint32(fS) {
		goto aY
	}
aZ:
	fT = X
	fU = Y
di:
	BI = *(*int32)(unsafe.Add(a, uint32(c9)+7))
	*(*int32)(unsafe.Add(a, uint32(av)+7)) = BI
	CE = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(av))) = CE
	BJ = *(*int32)(unsafe.Add(a, uint32(fU)+7))
	*(*int32)(unsafe.Add(a, uint32(av)+18)) = BJ
	CF = *(*int64)(unsafe.Add(a, uint32(fU)))
	*(*int64)(unsafe.Add(a, uint32(av)+11)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(fT)))
	*(*int64)(unsafe.Add(a, uint32(av)+22)) = CG
	BK = *(*int32)(unsafe.Add(a, uint32(fT)+7))
	*(*int32)(unsafe.Add(a, uint32(av)+29)) = BK
	CH = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(av)+33)) = CH
	BL = *(*int32)(unsafe.Add(a, uint32(c8)+7))
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = BL
	j = e + 44
	bT = am + 132
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if xI != xJ {
		fV = xJ
		fW = xI
		goto a0
	}
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if xK != xL {
		fV = xL
		fW = xK
		goto a0
	}
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	if xM == xN {
		goto dj
	}
	fV = xN
	fW = xM
a0:
	bW = base.B2i32(uint32(fW) < uint32(fV))
a1:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+33)))
	if da != fX {
		fY = fX
		fZ = da
		goto a2
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+23)))
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+34)))
	if x4 != x5 {
		fY = x5
		fZ = x4
		goto a2
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+35)))
	if x6 == x7 {
		goto dk
	}
	fY = x7
	fZ = x6
a2:
	x8 = 11
	x9 = j + bW*x8
	ya = j + (bW^1)*x8
	if uint32(fY) <= uint32(fZ) {
		f0 = x9
		f1 = ya
		goto ag
	}
	yv = fX
	yw = x9
	yx = ya
	yy = 2
dl:
	f2 = yv
	x = yw
	I = yx
	J = e + 77
	yz = yy
dm:
	ai = j + yz*11
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if yA != f2 {
		f3 = f2
		f4 = yA
		goto a3
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if yB != yC {
		f3 = yC
		f4 = yB
		goto a3
	}
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if yD == yE {
		goto dn
	}
	f3 = yE
	f4 = yD
a3:
	au = base.B2i32(uint32(f4) < uint32(f3))
a4:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if yV != yW {
		f5 = yV
		f6 = yW
		goto a5
	}
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if yX != yY {
		f5 = yX
		f6 = yY
		goto a5
	}
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	if yZ == y0 {
		goto do
	}
	f5 = yZ
	f6 = y0
a5:
	if au != 0 {
		goto dp
	}
	f7 = x
dq:
	if uint32(f5) < uint32(f6) {
		zk = f7
		goto a6
	}
	zm = f7
dr:
	if au != 0 {
		goto ds
	}
	zn = J
dt:
	if au != 0 {
		goto du
	}
	zo = I
dv:
	Z = zn
	aa = zo
	db = ai
	dc = zm
a7:
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if zp != zq {
		f9 = zp
		ga = zq
		goto a8
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if zr != zs {
		f9 = zr
		ga = zs
		goto a8
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if zt == zu {
		goto dw
	}
	f9 = zt
	ga = zu
a8:
	if uint32(f9) < uint32(ga) {
		goto a9
	}
ba:
	gb = Z
	gc = aa
dx:
	BM = *(*int32)(unsafe.Add(a, uint32(dc)+7))
	*(*int32)(unsafe.Add(a, uint32(bT)+7)) = BM
	CI = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = CI
	BN = *(*int32)(unsafe.Add(a, uint32(gc)+7))
	*(*int32)(unsafe.Add(a, uint32(bT)+18)) = BN
	CJ = *(*int64)(unsafe.Add(a, uint32(gc)))
	*(*int64)(unsafe.Add(a, uint32(bT)+11)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(gb)))
	*(*int64)(unsafe.Add(a, uint32(bT)+22)) = CK
	BO = *(*int32)(unsafe.Add(a, uint32(gb)+7))
	*(*int32)(unsafe.Add(a, uint32(bT)+29)) = BO
	CL = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(bT)+33)) = CL
	BP = *(*int32)(unsafe.Add(a, uint32(db)+7))
	*(*int32)(unsafe.Add(a, uint32(bT)+40)) = BP
	m.StepsLeft = d - 1
	Fn228(m, av, 8, l2+vE)
	a = m.M
	d = m.StepsLeft
	b5 = vD
bb:
	if uint32(b5) < uint32(cg) {
		goto dy
	}
dz:
	if uint32(b5) < uint32(an-cg) {
		goto dA
	}
dB:
	m.StepsLeft = d - 1
	Fn228(m, l2, an, c)
	a = m.M
	d = m.StepsLeft
	goto W
b9:
	c = l0
	an = l1
	goto ac
as:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = d - 1
	Fn223(m, k, o, l2, l3, 1)
	a = m.M
	d = m.StepsLeft
	goto W
cb:
	m.StepsLeft = d - 1
	AV = Fn225(m, k, q, p, dl)
	a = m.M
	d = m.StepsLeft
	b = AV
	goto Z
cc:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if gL != gM {
		aw = gL
		ax = gM
		goto w
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if gN != gO {
		aw = gN
		ax = gO
		goto w
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if gP != gQ {
		aw = gP
		ax = gQ
		goto w
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if gR != gS {
		aw = gR
		ax = gS
		goto w
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	if gT != gU {
		aw = gT
		ax = gU
		goto w
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if gV != gW {
		aw = gV
		ax = gW
		goto w
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if gX != gY {
		aw = gX
		ax = gY
		goto w
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	if gZ == g0 {
		cp = 0
		goto an
	}
	aw = gZ
	ax = g0
w:
	cp = base.B2i32(uint32(aw) < uint32(ax))
	goto an
cd:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if g5 != g6 {
		ay = g6
		az = g5
		goto a
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if g7 != g8 {
		ay = g8
		az = g7
		goto a
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if g9 != ha {
		ay = ha
		az = g9
		goto a
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if hb != hc {
		ay = hc
		az = hb
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	if hd != he {
		ay = he
		az = hd
		goto a
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if hf != hg {
		ay = hg
		az = hf
		goto a
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if hh != hi {
		ay = hi
		az = hh
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	if hj != hk {
		ay = hk
		az = hj
		goto a
	}
	if cp == 0 {
		goto cf
	}
	b = k
	goto Z
a:
	hl = base.B2i32(uint32(az) < uint32(ay))
	goto ce
cg:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if hq != hr {
		aA = hr
		aB = hq
		goto x
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if hs != ht {
		aA = ht
		aB = hs
		goto x
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if hu != hv {
		aA = hv
		aB = hu
		goto x
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if hw != hx {
		aA = hx
		aB = hw
		goto x
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	if hy != hz {
		aA = hz
		aB = hy
		goto x
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if hA != hB {
		aA = hB
		aB = hA
		goto x
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if hC != hD {
		aA = hD
		aB = hC
		goto x
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if hE == hF {
		ds = 0
		goto aq
	}
	aA = hF
	aB = hE
x:
	ds = base.B2i32(uint32(aB) < uint32(aA))
	goto aq
ch:
	hG = p
	goto ci
aa:
	if uint32(l3) < uint32(o) {
		goto as
	}
	h4 = o * 11
	dw = l2 + h4
	cz = k
	dx = dw
	dy = 0
	cq = hH
dC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h5 = cq - 3
	if uint32(h5) <= uint32(cq) {
		goto dD
	}
	h6 = 0
dE:
	h7 = k + h6*11
	if uint32(cz) < uint32(h7) {
		goto dF
	}
	cI = cz
	dL = dx
	dM = dy
dG:
	j4 = k + cq*11
	if uint32(cI) < uint32(j4) {
		goto dH
	}
	cL = cI
	kz = dL
	ak = dM
dI:
	if o != cq {
		goto dJ
	}
	cM = ak * 11
	if cM != 0 {
		goto dK
	}
dL:
	dT = o - ak
	if o == ak {
		goto bc
	}
	kC = k + cM
	kD = 0
	if ak+1 != o {
		goto dM
	}
	dW = kD
dN:
	kH = 11
	kI = kC + dW*kH
	kJ = dw + (dW^-1)*kH
	A5 = *(*int32)(unsafe.Add(a, uint32(kJ)+7))
	*(*int32)(unsafe.Add(a, uint32(kI)+7)) = A5
	Cb = *(*int64)(unsafe.Add(a, uint32(kJ)))
	*(*int64)(unsafe.Add(a, uint32(kI))) = Cb
bc:
	if ak == 0 {
		goto ab
	}
	if uint32(ak) <= uint32(o) {
		goto dO
	}
	A6 = m.G0
	aO = A6 - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 25338864
	kK = 1
	*(*uint16)(unsafe.Add(a, uint32(aO)+28)) = uint16(kK)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = aO + 12
	A7 = m.G0
	kL = 16
	cO = A7 - kL
	m.G0 = cO
	kM = aO + 20
	Cc = *(*int64)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = kM
	*(*int64)(unsafe.Add(a, uint32(cO)+4)) = Cc
	A8 = m.G0
	ce = A8 - kL
	m.G0 = ce
	ci = cO + 4
	kN = *(*int32)(unsafe.Add(a, uint32(ci)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	if kO&kK != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ci
	Bd = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+8)))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+9)))
	m.StepsLeft = d - 1
	Fn535(m, ce, 25335264, Bd, Be, Bf)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	if hO != hP {
		aC = hO
		aD = hP
		goto y
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if hQ != hR {
		aC = hQ
		aD = hR
		goto y
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+5)))
	if hS != hT {
		aC = hS
		aD = hT
		goto y
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+6)))
	if hU != hV {
		aC = hU
		aD = hV
		goto y
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+7)))
	if hW != hX {
		aC = hW
		aD = hX
		goto y
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if hY != hZ {
		aC = hY
		aD = hZ
		goto y
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+9)))
	if h0 != h1 {
		aC = h0
		aD = h1
		goto y
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+10)))
	if h2 == h3 {
		goto ab
	}
	aC = h2
	aD = h3
y:
	if uint32(aD) <= uint32(aC) {
		goto ab
	}
	goto aa
dD:
	h6 = h5
	goto dE
dF:
	g = cz
	cA = dx
	dz = dy
dQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h8 != h9 {
		dA = h8
		dB = h9
		goto bd
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if ia != ib {
		dA = ia
		dB = ib
		goto bd
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if ic == id {
		goto dR
	}
	dA = ic
	dB = id
bd:
	ie = cA - 11
	if uint32(dA) < uint32(dB) {
		ix = ie
		goto be
	}
	cB = ie
bf:
	iy = 0
	cC = cB
	iz = cB
dS:
	dC = 11
	iA = iz + dz*dC
	AX = *(*int32)(unsafe.Add(a, uint32(g)+7))
	*(*int32)(unsafe.Add(a, uint32(iA)+7)) = AX
	B3 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(iA))) = B3
	iB = iy + dz
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	iD = g + dC
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	if iC != iE {
		dD = iE
		dE = iC
		goto bg
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if iF != iG {
		dD = iG
		dE = iF
		goto bg
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	if iH == iI {
		goto dT
	}
	dD = iI
	dE = iH
bg:
	iJ = cC - 11
	if uint32(dE) < uint32(dD) {
		i1 = iJ
		goto bh
	}
	cD = iJ
bi:
	i2 = 0
	cE = cD
	i3 = cD
dU:
	i4 = iB*dC + i3
	AY = *(*int32)(unsafe.Add(a, uint32(g+18)))
	*(*int32)(unsafe.Add(a, uint32(i4)+7)) = AY
	B4 = *(*int64)(unsafe.Add(a, uint32(iD)))
	*(*int64)(unsafe.Add(a, uint32(i4))) = B4
	i5 = i2 + iB
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i7 = g + 22
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if i6 != i8 {
		dF = i8
		dG = i6
		goto bj
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	if i9 != ja {
		dF = ja
		dG = i9
		goto bj
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	if jb == jc {
		goto dV
	}
	dF = jc
	dG = jb
bj:
	jd = cE - 11
	if uint32(dG) < uint32(dF) {
		jv = jd
		goto bk
	}
	cF = jd
bl:
	jw = 0
	cG = cF
	jx = cF
dW:
	jy = i5*11 + jx
	AZ = *(*int32)(unsafe.Add(a, uint32(g+29)))
	*(*int32)(unsafe.Add(a, uint32(jy)+7)) = AZ
	B5 = *(*int64)(unsafe.Add(a, uint32(i7)))
	*(*int64)(unsafe.Add(a, uint32(jy))) = B5
	jz = jw + i5
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jB = g + 33
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if jA != jC {
		dH = jA
		dI = jC
		goto bm
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(g+34))))
	if jD != jE {
		dH = jD
		dI = jE
		goto bm
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(g+35))))
	if jF == jG {
		goto dX
	}
	dH = jF
	dI = jG
bm:
	jH = cG - 11
	if uint32(dH) < uint32(dI) {
		jZ = jH
		goto bn
	}
	cH = jH
bo:
	j0 = cH
	dJ = cH
	j1 = 0
dY:
	j2 = j0 + jz*11
	A0 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	*(*int32)(unsafe.Add(a, uint32(j2)+7)) = A0
	B6 = *(*int64)(unsafe.Add(a, uint32(jB)))
	*(*int64)(unsafe.Add(a, uint32(j2))) = B6
	j3 = j1 + jz
	dK = g + 44
	if uint32(dK) < uint32(h7) {
		g = dK
		cA = dJ
		dz = j3
		goto dQ
	}
	cI = dK
	dL = dJ
	dM = j3
	goto dG
be:
	iy = 1
	cC = ix
	iz = l2
	goto dS
dR:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if ig != ih {
		aE = ig
		aF = ih
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if ii != ij {
		aE = ii
		aF = ij
		goto b
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if ik != il {
		aE = ik
		aF = il
		goto b
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if im != in {
		aE = im
		aF = in
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	if io != ip {
		aE = io
		aF = ip
		goto b
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if iq != ir {
		aE = iq
		aF = ir
		goto b
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if is != it {
		aE = is
		aF = it
		goto b
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	if iu != iv {
		aE = iu
		aF = iv
		goto b
	}
	cB = cA - 11
	goto bf
b:
	iw = cA - 11
	if uint32(aF) <= uint32(aE) {
		cB = iw
		goto bf
	}
	ix = iw
	goto be
bh:
	i2 = 1
	cE = i1
	i3 = l2
	goto dU
dT:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	if iK != iL {
		aG = iL
		aH = iK
		goto c
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	if iM != iN {
		aG = iN
		aH = iM
		goto c
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if iO != iP {
		aG = iP
		aH = iO
		goto c
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	if iQ != iR {
		aG = iR
		aH = iQ
		goto c
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(g+18))))
	if iS != iT {
		aG = iT
		aH = iS
		goto c
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(g+19))))
	if iU != iV {
		aG = iV
		aH = iU
		goto c
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(g+20))))
	if iW != iX {
		aG = iX
		aH = iW
		goto c
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	if iY != iZ {
		aG = iZ
		aH = iY
		goto c
	}
	cD = cC - 11
	goto bi
c:
	i0 = cC - 11
	if uint32(aG) <= uint32(aH) {
		cD = i0
		goto bi
	}
	i1 = i0
	goto bh
bk:
	jw = 1
	cG = jv
	jx = l2
	goto dW
dV:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(g+25))))
	if je != jf {
		aI = jf
		aJ = je
		goto d
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(g+26))))
	if jg != jh {
		aI = jh
		aJ = jg
		goto d
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(g+27))))
	if ji != jj {
		aI = jj
		aJ = ji
		goto d
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(g+28))))
	if jk != jl {
		aI = jl
		aJ = jk
		goto d
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(g+29))))
	if jm != jn {
		aI = jn
		aJ = jm
		goto d
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(g+30))))
	if jo != jp {
		aI = jp
		aJ = jo
		goto d
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(g+31))))
	if jq != jr {
		aI = jr
		aJ = jq
		goto d
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(g+32))))
	if js != jt {
		aI = jt
		aJ = js
		goto d
	}
	cF = cE - 11
	goto bl
d:
	ju = cE - 11
	if uint32(aI) <= uint32(aJ) {
		cF = ju
		goto bl
	}
	jv = ju
	goto bk
bn:
	j0 = l2
	dJ = jZ
	j1 = 1
	goto dY
dX:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+36))))
	if jI != jJ {
		aK = jI
		aL = jJ
		goto e
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(g+37))))
	if jK != jL {
		aK = jK
		aL = jL
		goto e
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(g+38))))
	if jM != jN {
		aK = jM
		aL = jN
		goto e
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(g+39))))
	if jO != jP {
		aK = jO
		aL = jP
		goto e
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(g+40))))
	if jQ != jR {
		aK = jQ
		aL = jR
		goto e
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(g+41))))
	if jS != jT {
		aK = jS
		aL = jT
		goto e
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(g+42))))
	if jU != jV {
		aK = jU
		aL = jV
		goto e
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(g+43))))
	if jW != jX {
		aK = jW
		aL = jX
		goto e
	}
	cH = cG - 11
	goto bo
e:
	jY = cG - 11
	if uint32(aL) <= uint32(aK) {
		cH = jY
		goto bo
	}
	jZ = jY
	goto bn
dH:
	N = cI
	cJ = dL
	dN = dM
dZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if j5 != j6 {
		dO = j5
		dP = j6
		goto bp
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	if j7 != j8 {
		dO = j7
		dP = j8
		goto bp
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	if j9 == ka {
		goto d0
	}
	dO = j9
	dP = ka
bp:
	kb = cJ - 11
	if uint32(dO) < uint32(dP) {
		kt = kb
		goto bq
	}
	cK = kb
br:
	ku = cK
	dQ = cK
	kv = 0
d1:
	kw = 11
	kx = ku + dN*kw
	A1 = *(*int32)(unsafe.Add(a, uint32(N)+7))
	*(*int32)(unsafe.Add(a, uint32(kx)+7)) = A1
	B7 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(kx))) = B7
	ky = kv + dN
	dR = N + kw
	if uint32(dR) < uint32(j4) {
		N = dR
		cJ = dQ
		dN = ky
		goto dZ
	}
	cL = dR
	kz = dQ
	ak = ky
	goto dI
bq:
	ku = l2
	dQ = kt
	kv = 1
	goto d1
d0:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	if kc != kd {
		aM = kc
		aN = kd
		goto f
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(N+4))))
	if ke != kf {
		aM = ke
		aN = kf
		goto f
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	if kg != kh {
		aM = kg
		aN = kh
		goto f
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(N+6))))
	if ki != kj {
		aM = ki
		aN = kj
		goto f
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(N+7))))
	if kk != kl {
		aM = kk
		aN = kl
		goto f
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	if km != kn {
		aM = km
		aN = kn
		goto f
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(N+9))))
	if ko != kp {
		aM = ko
		aN = kp
		goto f
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(N+10))))
	if kq != kr {
		aM = kq
		aN = kr
		goto f
	}
	cK = cJ - 11
	goto br
f:
	ks = cJ - 11
	if uint32(aN) <= uint32(aM) {
		cK = ks
		goto br
	}
	kt = ks
	goto bq
dJ:
	dS = 11
	kA = kz - dS
	kB = kA + ak*dS
	A2 = *(*int32)(unsafe.Add(a, uint32(cL)+7))
	*(*int32)(unsafe.Add(a, uint32(kB)+7)) = A2
	B8 = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(kB))) = B8
	cz = cL + dS
	dx = kA
	dy = ak
	cq = o
	goto dC
dK:
	base.MemoryCopy(m, k, l2, cM)
	goto dL
dM:
	dU = kD
	ch = kC
	cN = h4 + gG
d2:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(cN)+7))
	*(*int32)(unsafe.Add(a, uint32(ch)+7)) = A3
	B9 = *(*int64)(unsafe.Add(a, uint32(cN)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = B9
	kE = 11
	kF = dw + (dU^-2)*kE
	Ca = *(*int64)(unsafe.Add(a, uint32(kF)))
	*(*int64)(unsafe.Add(a, uint32(ch+kE))) = Ca
	A4 = *(*int32)(unsafe.Add(a, uint32(kF)+7))
	*(*int32)(unsafe.Add(a, uint32(ch+18))) = A4
	kG = 22
	dV = dU + 2
	if dT&-2 != dV {
		dU = dV
		ch = ch + kG
		cN = cN - kG
		goto d2
	}
	if dT&1 == 0 {
		goto bc
	}
	dW = dV
	goto dN
dO:
	m.StepsLeft = d - 1
	Fn224(m, k+cM, dT, l2, l3, dt, co)
	a = m.M
	d = m.StepsLeft
	if uint32(ak) < 33 {
		c = k
		an = ak
		goto ac
	}
	o = ak
	cv = dt
	goto al
dP:
	A9 = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = int32(uint32(kO) >> 1)
	*(*int32)(unsafe.Add(a, uint32(ce))) = A9
	Ba = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+8)))
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+9)))
	m.StepsLeft = d - 1
	Fn535(m, ce, 25335236, Ba, Bb, Bc)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	kT = kS
	goto cm
cn:
	h = cP
	d0 = dY
	cf = dZ
d3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if kV != kW {
		d1 = kV
		d2 = kW
		goto bs
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if kX != kY {
		d1 = kX
		d2 = kY
		goto bs
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if kZ == k0 {
		goto d4
	}
	d1 = kZ
	d2 = k0
bs:
	if uint32(d1) < uint32(d2) {
		goto bt
	}
bu:
	lh = 1
	li = l2
d5:
	d3 = 11
	lj = li + d0*d3
	Bg = *(*int32)(unsafe.Add(a, uint32(h)+7))
	*(*int32)(unsafe.Add(a, uint32(lj)+7)) = Bg
	Cd = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(lj))) = Cd
	lk = lh + d0
	ll = h + d3
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if lm != ln {
		d4 = lm
		d5 = ln
		goto bv
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if lo != lp {
		d4 = lo
		d5 = lp
		goto bv
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if lq == lr {
		goto d6
	}
	d4 = lq
	d5 = lr
bv:
	if uint32(d4) < uint32(d5) {
		goto bw
	}
bx:
	lI = 1
	lJ = l2
d7:
	lK = lk*d3 + lJ
	Bh = *(*int32)(unsafe.Add(a, uint32(h+18)))
	*(*int32)(unsafe.Add(a, uint32(lK)+7)) = Bh
	Ce = *(*int64)(unsafe.Add(a, uint32(ll)))
	*(*int64)(unsafe.Add(a, uint32(lK))) = Ce
	lL = lI + lk
	lM = h + 22
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if lN != lO {
		d6 = lN
		d7 = lO
		goto by
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(h+23))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if lP != lQ {
		d6 = lP
		d7 = lQ
		goto by
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if lR == lS {
		goto d8
	}
	d6 = lR
	d7 = lS
by:
	if uint32(d6) < uint32(d7) {
		goto bz
	}
bA:
	mf = 1
	mg = l2
d9:
	mh = lL*11 + mg
	Bi = *(*int32)(unsafe.Add(a, uint32(h+29)))
	*(*int32)(unsafe.Add(a, uint32(mh)+7)) = Bi
	Cf = *(*int64)(unsafe.Add(a, uint32(lM)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = Cf
	mi = mf + lL
	mj = h + 33
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if mk != ml {
		d8 = mk
		d9 = ml
		goto bB
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(h+34))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mm != mn {
		d8 = mm
		d9 = mn
		goto bB
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(h+35))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if mo == mp {
		goto ea
	}
	d8 = mo
	d9 = mp
bB:
	mq = cf - 44
	if uint32(d8) < uint32(d9) {
		ea = mq
		goto bC
	}
	eb = mq
bD:
	mI = 1
	ec = eb
	mJ = l2
eb:
	mK = mi*11 + mJ
	Bj = *(*int32)(unsafe.Add(a, uint32(h+40)))
	*(*int32)(unsafe.Add(a, uint32(mK)+7)) = Bj
	Cg = *(*int64)(unsafe.Add(a, uint32(mj)))
	*(*int64)(unsafe.Add(a, uint32(mK))) = Cg
	mL = mI + mi
	ed = h + 44
	if uint32(ed) < uint32(kU) {
		h = ed
		d0 = mL
		cf = ec
		goto d3
	}
	cQ = ed
	ee = mL
	ef = ec
	goto co
bt:
	lh = 0
	li = cf - 11
	goto d5
d4:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if k1 != k2 {
		aP = k1
		aQ = k2
		goto z
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if k3 != k4 {
		aP = k3
		aQ = k4
		goto z
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if k5 != k6 {
		aP = k5
		aQ = k6
		goto z
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if k7 != k8 {
		aP = k7
		aQ = k8
		goto z
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if k9 != la {
		aP = k9
		aQ = la
		goto z
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if lb != lc {
		aP = lb
		aQ = lc
		goto z
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ld != le {
		aP = ld
		aQ = le
		goto z
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if lf == lg {
		goto bu
	}
	aP = lf
	aQ = lg
z:
	if uint32(aQ) <= uint32(aP) {
		goto bu
	}
	goto bt
bw:
	lI = 0
	lJ = cf - 22
	goto d7
d6:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ls != lt {
		aR = ls
		aS = lt
		goto A
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(h+15))))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if lu != lv {
		aR = lu
		aS = lv
		goto A
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if lw != lx {
		aR = lw
		aS = lx
		goto A
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ly != lz {
		aR = ly
		aS = lz
		goto A
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if lA != lB {
		aR = lA
		aS = lB
		goto A
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(h+19))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if lC != lD {
		aR = lC
		aS = lD
		goto A
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(h+20))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if lE != lF {
		aR = lE
		aS = lF
		goto A
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(h+21))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if lG == lH {
		goto bx
	}
	aR = lG
	aS = lH
A:
	if uint32(aS) <= uint32(aR) {
		goto bx
	}
	goto bw
bz:
	mf = 0
	mg = cf - 33
	goto d9
d8:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(h+25))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if lT != lU {
		aT = lT
		aU = lU
		goto B
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(h+26))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if lV != lW {
		aT = lV
		aU = lW
		goto B
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(h+27))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if lX != lY {
		aT = lX
		aU = lY
		goto B
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if lZ != l6 {
		aT = lZ
		aU = l6
		goto B
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+29))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if l7 != l8 {
		aT = l7
		aU = l8
		goto B
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+30))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l9 != ma {
		aT = l9
		aU = ma
		goto B
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(h+31))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if mb != mc {
		aT = mb
		aU = mc
		goto B
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if md == me {
		goto bA
	}
	aT = md
	aU = me
B:
	if uint32(aU) <= uint32(aT) {
		goto bA
	}
	goto bz
bC:
	mI = 0
	ec = ea
	mJ = ea
	goto eb
ea:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(h+36))))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if mr != ms {
		aV = mr
		aW = ms
		goto g
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(h+37))))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if mt != mu {
		aV = mt
		aW = mu
		goto g
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(h+38))))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if mv != mw {
		aV = mv
		aW = mw
		goto g
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(h+39))))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if mx != my {
		aV = mx
		aW = my
		goto g
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(h+40))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if mz != mA {
		aV = mz
		aW = mA
		goto g
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(h+41))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if mB != mC {
		aV = mB
		aW = mC
		goto g
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(h+42))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if mD != mE {
		aV = mD
		aW = mE
		goto g
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(h+43))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if mF != mG {
		aV = mF
		aW = mG
		goto g
	}
	eb = cf - 44
	goto bD
g:
	mH = cf - 44
	if uint32(aW) <= uint32(aV) {
		eb = mH
		goto bD
	}
	ea = mH
	goto bC
cp:
	O = cQ
	eg = ee
	cR = ef
ec:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if mN != mO {
		eh = mN
		ei = mO
		goto bE
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mP != mQ {
		eh = mP
		ei = mQ
		goto bE
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if mR == mS {
		goto ed
	}
	eh = mR
	ei = mS
bE:
	mT = cR - 11
	if uint32(eh) < uint32(ei) {
		ej = mT
		goto bF
	}
	ek = mT
bG:
	nb = 1
	el = ek
	nc = l2
ee:
	nd = 11
	ne = nc + eg*nd
	Bk = *(*int32)(unsafe.Add(a, uint32(O)+7))
	*(*int32)(unsafe.Add(a, uint32(ne)+7)) = Bk
	Ch = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(ne))) = Ch
	nf = nb + eg
	em = O + nd
	if uint32(em) < uint32(mM) {
		O = em
		eg = nf
		cR = el
		goto ec
	}
	cS = em
	al = nf
	ng = el
	goto cq
bF:
	nb = 0
	el = ej
	nc = ej
	goto ee
ed:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if mU != mV {
		aX = mU
		aY = mV
		goto h
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(O+4))))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if mW != mX {
		aX = mW
		aY = mX
		goto h
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(O+5))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if mY != mZ {
		aX = mY
		aY = mZ
		goto h
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+6))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if m0 != m1 {
		aX = m0
		aY = m1
		goto h
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+7))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if m2 != m3 {
		aX = m2
		aY = m3
		goto h
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if m4 != m5 {
		aX = m4
		aY = m5
		goto h
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(O+9))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if m6 != m7 {
		aX = m6
		aY = m7
		goto h
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+10))))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if m8 != m9 {
		aX = m8
		aY = m9
		goto h
	}
	ek = cR - 11
	goto bG
h:
	na = cR - 11
	if uint32(aY) <= uint32(aX) {
		ek = na
		goto bG
	}
	ej = na
	goto bF
cr:
	en = 11
	nh = l2 + al*en
	Bl = *(*int32)(unsafe.Add(a, uint32(cS)+7))
	*(*int32)(unsafe.Add(a, uint32(nh)+7)) = Bl
	Ci = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(nh))) = Ci
	cP = cS + en
	dY = al + 1
	dZ = ng - en
	cr = o
	goto ck
cs:
	base.MemoryCopy(m, k, l2, eo)
	goto ct
cu:
	ep = ni
	cj = cT
	cU = kR + gG
ef:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(cU)+7))
	*(*int32)(unsafe.Add(a, uint32(cj)+7)) = Bm
	Cj = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = Cj
	nj = 11
	nk = dX + (ep^-2)*nj
	Ck = *(*int64)(unsafe.Add(a, uint32(nk)))
	*(*int64)(unsafe.Add(a, uint32(cj+nj))) = Ck
	Bn = *(*int32)(unsafe.Add(a, uint32(nk)+7))
	*(*int32)(unsafe.Add(a, uint32(cj+18))) = Bn
	nl = 22
	eq = ep + 2
	if cs&-2 != eq {
		ep = eq
		cj = cj + nl
		cU = cU - nl
		goto ef
	}
	if cs&1 == 0 {
		goto cw
	}
	er = eq
	goto cv
cx:
	if uint32(cs) < 33 {
		c = cT
		an = cs
		goto ac
	}
	k = cT
	o = cs
	cv = dt
	aj = 0
	goto al
eg:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	AT = 154618822656
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(r+12) | AT
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(r+8) | AT
	m.StepsLeft = d - 1
	Fn197(m, 8389257, r+16, es)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	if base.B2i32(uint32(al) <= uint32(o))|base.B2i32(uint32(o) < uint32(o)) != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	AR = 154618822656
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(r+12) | AR
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(r+8) | AR
	m.StepsLeft = d - 1
	Fn197(m, 8389105, r+16, es)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	np = cg * 11
	ao = l2 + np
	f = c + np
	if uint32(an) <= 7 {
		goto eh
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if nq != nr {
		et = nr
		eu = nq
		goto bH
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ns != nt {
		et = nt
		eu = ns
		goto bH
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if nu == nv {
		goto ei
	}
	et = nv
	eu = nu
bH:
	a1 = base.B2i32(uint32(eu) < uint32(et))
bI:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if cV != ev {
		ew = ev
		ex = cV
		goto bJ
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	if nM != nN {
		ew = nN
		ex = nM
		goto bJ
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if nO == nP {
		goto ej
	}
	ew = nP
	ex = nO
bJ:
	nQ = 11
	nR = c + a1*nQ
	nS = c + (a1^1)*nQ
	if uint32(ew) <= uint32(ex) {
		ey = nR
		ez = nS
		goto ah
	}
	od = ev
	oe = nR
	of = nS
	og = 2
ek:
	eA = od
	s = oe
	y = of
	z = c + 33
	oh = og
el:
	ad = c + oh*11
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if oi != eA {
		eB = eA
		eC = oi
		goto bK
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if oj != ok {
		eB = ok
		eC = oj
		goto bK
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if ol == om {
		goto em
	}
	eB = om
	eC = ol
bK:
	ap = base.B2i32(uint32(eC) < uint32(eB))
bL:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if oD != oE {
		eD = oD
		eE = oE
		goto bM
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if oF != oG {
		eD = oF
		eE = oG
		goto bM
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if oH == oI {
		goto en
	}
	eD = oH
	eE = oI
bM:
	if ap != 0 {
		goto eo
	}
	eF = s
ep:
	if uint32(eD) < uint32(eE) {
		o2 = eF
		goto bN
	}
	o4 = eF
eq:
	if ap != 0 {
		goto er
	}
	o5 = z
es:
	if ap != 0 {
		goto et
	}
	o6 = y
eu:
	P = o5
	Q = o6
	cW = ad
	cX = o4
bO:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o7 != o8 {
		eH = o7
		eI = o8
		goto bP
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if o9 != pa {
		eH = o9
		eI = pa
		goto bP
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if pb == pc {
		goto ev
	}
	eH = pb
	eI = pc
bP:
	if uint32(eH) < uint32(eI) {
		goto bQ
	}
bR:
	eJ = P
	eK = Q
ew:
	Bs = *(*int32)(unsafe.Add(a, uint32(cX)+7))
	*(*int32)(unsafe.Add(a, uint32(l2)+7)) = Bs
	Co = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Co
	Bt = *(*int32)(unsafe.Add(a, uint32(eK)+7))
	*(*int32)(unsafe.Add(a, uint32(l2)+18)) = Bt
	Cp = *(*int64)(unsafe.Add(a, uint32(eK)))
	*(*int64)(unsafe.Add(a, uint32(l2)+11)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(eJ)))
	*(*int64)(unsafe.Add(a, uint32(l2)+22)) = Cq
	Bu = *(*int32)(unsafe.Add(a, uint32(eJ)+7))
	*(*int32)(unsafe.Add(a, uint32(l2)+29)) = Bu
	Cr = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(l2)+33)) = Cr
	Bv = *(*int32)(unsafe.Add(a, uint32(cW)+7))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = Bv
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if pt != pu {
		eL = pu
		eM = pt
		goto bS
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if pv != pw {
		eL = pw
		eM = pv
		goto bS
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	py = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if px == py {
		goto ex
	}
	eL = py
	eM = px
bS:
	bc = base.B2i32(uint32(eM) < uint32(eL))
bT:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	if cY != eN {
		eO = eN
		eP = cY
		goto bU
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if pP != pQ {
		eO = pQ
		eP = pP
		goto bU
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if pR == pS {
		goto ey
	}
	eO = pS
	eP = pR
bU:
	pT = 11
	pU = f + bc*pT
	pV = f + (bc^1)*pT
	if uint32(eO) <= uint32(eP) {
		eQ = pU
		eR = pV
		goto ai
	}
	qg = eN
	qh = pU
	qi = pV
	qj = 2
ez:
	eS = qg
	t = qh
	A = qi
	B = f + 33
	qk = qj
eA:
	ae = f + qk*11
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ql != eS {
		eT = eS
		eU = ql
		goto bV
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if qm != qn {
		eT = qn
		eU = qm
		goto bV
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if qo == qp {
		goto eB
	}
	eT = qp
	eU = qo
bV:
	aq = base.B2i32(uint32(eU) < uint32(eT))
bW:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if qG != qH {
		eV = qG
		eW = qH
		goto bX
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if qI != qJ {
		eV = qI
		eW = qJ
		goto bX
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if qK == qL {
		goto eC
	}
	eV = qK
	eW = qL
bX:
	if aq != 0 {
		goto eD
	}
	eX = t
eE:
	if uint32(eV) < uint32(eW) {
		q5 = eX
		goto bY
	}
	q7 = eX
eF:
	if aq != 0 {
		goto eG
	}
	q8 = B
eH:
	if aq != 0 {
		goto eI
	}
	q9 = A
eJ:
	R = q8
	S = q9
	cZ = ae
	c0 = q7
bZ:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ra != rb {
		eZ = ra
		e0 = rb
		goto b0
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if rc != rd {
		eZ = rc
		e0 = rd
		goto b0
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if re == rf {
		goto eK
	}
	eZ = re
	e0 = rf
b0:
	if uint32(eZ) < uint32(e0) {
		goto b1
	}
b2:
	e1 = R
	e2 = S
eL:
	Bw = *(*int32)(unsafe.Add(a, uint32(c0)+7))
	*(*int32)(unsafe.Add(a, uint32(ao)+7)) = Bw
	Cs = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = Cs
	Bx = *(*int32)(unsafe.Add(a, uint32(e2)+7))
	*(*int32)(unsafe.Add(a, uint32(ao)+18)) = Bx
	Ct = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(ao)+11)) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(e1)))
	*(*int64)(unsafe.Add(a, uint32(ao)+22)) = Cu
	By = *(*int32)(unsafe.Add(a, uint32(e1)+7))
	*(*int32)(unsafe.Add(a, uint32(ao)+29)) = By
	Cv = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(ao)+33)) = Cv
	Bz = *(*int32)(unsafe.Add(a, uint32(cZ)+7))
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = Bz
	b5 = 4
	goto bb
eh:
	Bq = *(*int32)(unsafe.Add(a, uint32(c)+7))
	*(*int32)(unsafe.Add(a, uint32(l2)+7)) = Bq
	Cm = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Cm
	Br = *(*int32)(unsafe.Add(a, uint32(f)+7))
	*(*int32)(unsafe.Add(a, uint32(ao)+7)) = Br
	Cn = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = Cn
	b5 = 1
	goto bb
ei:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if nw != nx {
		aZ = nw
		a0 = nx
		goto C
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ny != nz {
		aZ = ny
		a0 = nz
		goto C
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if nA != nB {
		aZ = nA
		a0 = nB
		goto C
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if nC != nD {
		aZ = nC
		a0 = nD
		goto C
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if nE != nF {
		aZ = nE
		a0 = nF
		goto C
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if nG != nH {
		aZ = nG
		a0 = nH
		goto C
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if nI != nJ {
		aZ = nI
		a0 = nJ
		goto C
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if nK == nL {
		a1 = 0
		goto bI
	}
	aZ = nK
	a0 = nL
C:
	a1 = base.B2i32(uint32(aZ) < uint32(a0))
	goto bI
ah:
	eA = cV
	s = ey
	y = ez
	z = c + 22
	oh = 3
	goto el
ej:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if nT != nU {
		a2 = nU
		a3 = nT
		goto i
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	if nV != nW {
		a2 = nW
		a3 = nV
		goto i
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if nX != nY {
		a2 = nY
		a3 = nX
		goto i
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if nZ != n0 {
		a2 = n0
		a3 = nZ
		goto i
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if n1 != n2 {
		a2 = n2
		a3 = n1
		goto i
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if n3 != n4 {
		a2 = n4
		a3 = n3
		goto i
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if n5 != n6 {
		a2 = n6
		a3 = n5
		goto i
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if n7 != n8 {
		a2 = n8
		a3 = n7
		goto i
	}
	n9 = 11
	ey = c + a1*n9
	ez = c + (a1^1)*n9
	goto ah
i:
	oa = 11
	ob = c + a1*oa
	oc = c + (a1^1)*oa
	if uint32(a2) <= uint32(a3) {
		ey = ob
		ez = oc
		goto ah
	}
	od = cV
	oe = ob
	of = oc
	og = 2
	goto ek
em:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if on != oo {
		a4 = on
		a5 = oo
		goto D
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if op != oq {
		a4 = op
		a5 = oq
		goto D
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if or != os {
		a4 = or
		a5 = os
		goto D
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(z)+6)))
	if ot != ou {
		a4 = ot
		a5 = ou
		goto D
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(s)+7)))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if ov != ow {
		a4 = ov
		a5 = ow
		goto D
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ox != oy {
		a4 = ox
		a5 = oy
		goto D
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if oz != oA {
		a4 = oz
		a5 = oA
		goto D
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+10)))
	if oB == oC {
		ap = 0
		goto bL
	}
	a4 = oB
	a5 = oC
D:
	ap = base.B2i32(uint32(a4) < uint32(a5))
	goto bL
bN:
	if ap != 0 {
		goto eM
	}
	o3 = z
eN:
	P = ad
	Q = o3
	cW = y
	cX = o2
	goto bO
en:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if oJ != oK {
		a6 = oJ
		a7 = oK
		goto j
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if oL != oM {
		a6 = oL
		a7 = oM
		goto j
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if oN != oO {
		a6 = oN
		a7 = oO
		goto j
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+6)))
	if oP != oQ {
		a6 = oP
		a7 = oQ
		goto j
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+7)))
	if oR != oS {
		a6 = oR
		a7 = oS
		goto j
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if oT != oU {
		a6 = oT
		a7 = oU
		goto j
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if oV != oW {
		a6 = oV
		a7 = oW
		goto j
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+10)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+10)))
	if oX != oY {
		a6 = oX
		a7 = oY
		goto j
	}
	if ap != 0 {
		goto eO
	}
	oZ = z
eP:
	if ap != 0 {
		goto eQ
	}
	o0 = y
eR:
	if ap != 0 {
		goto eS
	}
	o1 = s
eT:
	P = oZ
	Q = o0
	cW = ad
	cX = o1
	goto bO
eo:
	eF = z
	goto ep
j:
	if ap != 0 {
		goto eU
	}
	eG = s
eV:
	if uint32(a7) <= uint32(a6) {
		o4 = eG
		goto eq
	}
	o2 = eG
	goto bN
eO:
	oZ = y
	goto eP
eQ:
	o0 = s
	goto eR
eS:
	o1 = z
	goto eT
eU:
	eG = z
	goto eV
eM:
	o3 = s
	goto eN
er:
	o5 = y
	goto es
et:
	o6 = s
	goto eu
bQ:
	eJ = Q
	eK = P
	goto ew
ev:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	if pd != pe {
		a8 = pd
		a9 = pe
		goto E
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if pf != pg {
		a8 = pf
		a9 = pg
		goto E
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	if ph != pi {
		a8 = ph
		a9 = pi
		goto E
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+6)))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	if pj != pk {
		a8 = pj
		a9 = pk
		goto E
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+7)))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if pl != pm {
		a8 = pl
		a9 = pm
		goto E
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if pn != po {
		a8 = pn
		a9 = po
		goto E
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if pp != pq {
		a8 = pp
		a9 = pq
		goto E
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+10)))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(P)+10)))
	if pr == ps {
		goto bR
	}
	a8 = pr
	a9 = ps
E:
	if uint32(a9) <= uint32(a8) {
		goto bR
	}
	goto bQ
ex:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if pz != pA {
		ba = pz
		bb = pA
		goto F
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if pB != pC {
		ba = pB
		bb = pC
		goto F
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if pD != pE {
		ba = pD
		bb = pE
		goto F
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if pF != pG {
		ba = pF
		bb = pG
		goto F
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if pH != pI {
		ba = pH
		bb = pI
		goto F
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if pJ != pK {
		ba = pJ
		bb = pK
		goto F
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if pL != pM {
		ba = pL
		bb = pM
		goto F
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if pN == pO {
		bc = 0
		goto bT
	}
	ba = pN
	bb = pO
F:
	bc = base.B2i32(uint32(ba) < uint32(bb))
	goto bT
ai:
	eS = cY
	t = eQ
	A = eR
	B = f + 22
	qk = 3
	goto eA
ey:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if pW != pX {
		bd = pX
		be = pW
		goto k
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	if pY != pZ {
		bd = pZ
		be = pY
		goto k
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if p0 != p1 {
		bd = p1
		be = p0
		goto k
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	if p2 != p3 {
		bd = p3
		be = p2
		goto k
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if p4 != p5 {
		bd = p5
		be = p4
		goto k
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if p6 != p7 {
		bd = p7
		be = p6
		goto k
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if p8 != p9 {
		bd = p9
		be = p8
		goto k
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if qa != qb {
		bd = qb
		be = qa
		goto k
	}
	qc = 11
	eQ = f + bc*qc
	eR = f + (bc^1)*qc
	goto ai
k:
	qd = 11
	qe = f + bc*qd
	qf = f + (bc^1)*qd
	if uint32(bd) <= uint32(be) {
		eQ = qe
		eR = qf
		goto ai
	}
	qg = cY
	qh = qe
	qi = qf
	qj = 2
	goto ez
eB:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	if qq != qr {
		bf = qq
		bg = qr
		goto G
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if qs != qt {
		bf = qs
		bg = qt
		goto G
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if qu != qv {
		bf = qu
		bg = qv
		goto G
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if qw != qx {
		bf = qw
		bg = qx
		goto G
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+7)))
	if qy != qz {
		bf = qy
		bg = qz
		goto G
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if qA != qB {
		bf = qA
		bg = qB
		goto G
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if qC != qD {
		bf = qC
		bg = qD
		goto G
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+10)))
	if qE == qF {
		aq = 0
		goto bW
	}
	bf = qE
	bg = qF
G:
	aq = base.B2i32(uint32(bf) < uint32(bg))
	goto bW
bY:
	if aq != 0 {
		goto eW
	}
	q6 = B
eX:
	R = ae
	S = q6
	cZ = A
	c0 = q5
	goto bZ
eC:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if qM != qN {
		bh = qM
		bi = qN
		goto l
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if qO != qP {
		bh = qO
		bi = qP
		goto l
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	if qQ != qR {
		bh = qQ
		bi = qR
		goto l
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	if qS != qT {
		bh = qS
		bi = qT
		goto l
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+7)))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+7)))
	if qU != qV {
		bh = qU
		bi = qV
		goto l
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if qW != qX {
		bh = qW
		bi = qX
		goto l
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+9)))
	if qY != qZ {
		bh = qY
		bi = qZ
		goto l
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+10)))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+10)))
	if q0 != q1 {
		bh = q0
		bi = q1
		goto l
	}
	if aq != 0 {
		goto eY
	}
	q2 = B
eZ:
	if aq != 0 {
		goto e0
	}
	q3 = A
e1:
	if aq != 0 {
		goto e2
	}
	q4 = t
e3:
	R = q2
	S = q3
	cZ = ae
	c0 = q4
	goto bZ
eD:
	eX = B
	goto eE
l:
	if aq != 0 {
		goto e4
	}
	eY = t
e5:
	if uint32(bi) <= uint32(bh) {
		q7 = eY
		goto eF
	}
	q5 = eY
	goto bY
eY:
	q2 = A
	goto eZ
e0:
	q3 = t
	goto e1
e2:
	q4 = B
	goto e3
e4:
	eY = B
	goto e5
eW:
	q6 = t
	goto eX
eG:
	q8 = A
	goto eH
eI:
	q9 = t
	goto eJ
b1:
	e1 = S
	e2 = R
	goto eL
eK:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	if rg != rh {
		bj = rg
		bk = rh
		goto H
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if ri != rj {
		bj = ri
		bk = rj
		goto H
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if rk != rl {
		bj = rk
		bk = rl
		goto H
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if rm != rn {
		bj = rm
		bk = rn
		goto H
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(S)+7)))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+7)))
	if ro != rp {
		bj = ro
		bk = rp
		goto H
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if rq != rr {
		bj = rq
		bk = rr
		goto H
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if rs != rt {
		bj = rs
		bk = rt
		goto H
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(S)+10)))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+10)))
	if ru == rv {
		goto b2
	}
	bj = ru
	bk = rv
H:
	if uint32(bk) <= uint32(bj) {
		goto b2
	}
	goto b1
cA:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if rC != rD {
		bl = rC
		bm = rD
		goto I
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if rE != rF {
		bl = rE
		bm = rF
		goto I
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if rG != rH {
		bl = rG
		bm = rH
		goto I
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if rI != rJ {
		bl = rI
		bm = rJ
		goto I
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if rK != rL {
		bl = rK
		bm = rL
		goto I
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if rM != rN {
		bl = rM
		bm = rN
		goto I
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if rO != rP {
		bl = rO
		bm = rP
		goto I
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if rQ == rR {
		bn = 0
		goto au
	}
	bl = rQ
	bm = rR
I:
	bn = base.B2i32(uint32(bl) < uint32(bm))
	goto au
ad:
	fa = c1
	u = e8
	C = e9
	D = c + 22
	sn = 3
	goto cD
cB:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if rZ != r0 {
		bo = r0
		bp = rZ
		goto m
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	if r1 != r2 {
		bo = r2
		bp = r1
		goto m
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if r3 != r4 {
		bo = r4
		bp = r3
		goto m
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if r5 != r6 {
		bo = r6
		bp = r5
		goto m
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if r7 != r8 {
		bo = r8
		bp = r7
		goto m
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if r9 != sa {
		bo = sa
		bp = r9
		goto m
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if sb != sc {
		bo = sc
		bp = sb
		goto m
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if sd != se {
		bo = se
		bp = sd
		goto m
	}
	sf = 11
	e8 = c + bn*sf
	e9 = c + (bn^1)*sf
	goto ad
m:
	sg = 11
	sh = c + bn*sg
	si = c + (bn^1)*sg
	if uint32(bo) <= uint32(bp) {
		e8 = sh
		e9 = si
		goto ad
	}
	sj = c1
	sk = sh
	sl = si
	sm = 2
	goto cC
cE:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	if st != su {
		bq = st
		br = su
		goto J
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if sv != sw {
		bq = sv
		br = sw
		goto J
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	if sx != sy {
		bq = sx
		br = sy
		goto J
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	if sz != sA {
		bq = sz
		br = sA
		goto J
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+7)))
	if sB != sC {
		bq = sB
		br = sC
		goto J
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if sD != sE {
		bq = sD
		br = sE
		goto J
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if sF != sG {
		bq = sF
		br = sG
		goto J
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+10)))
	if sH == sI {
		ar = 0
		goto ax
	}
	bq = sH
	br = sI
J:
	ar = base.B2i32(uint32(bq) < uint32(br))
	goto ax
az:
	if ar != 0 {
		goto e6
	}
	s9 = D
e7:
	T = af
	U = s9
	c2 = C
	c3 = s8
	goto aA
cF:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if sP != sQ {
		bs = sP
		bt = sQ
		goto n
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if sR != sS {
		bs = sR
		bt = sS
		goto n
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+5)))
	if sT != sU {
		bs = sT
		bt = sU
		goto n
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+6)))
	if sV != sW {
		bs = sV
		bt = sW
		goto n
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+7)))
	if sX != sY {
		bs = sX
		bt = sY
		goto n
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if sZ != s0 {
		bs = sZ
		bt = s0
		goto n
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if s1 != s2 {
		bs = s1
		bt = s2
		goto n
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+10)))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+10)))
	if s3 != s4 {
		bs = s3
		bt = s4
		goto n
	}
	if ar != 0 {
		goto e8
	}
	s5 = D
e9:
	if ar != 0 {
		goto fa
	}
	s6 = C
fb:
	if ar != 0 {
		goto fc
	}
	s7 = u
fd:
	T = s5
	U = s6
	c2 = af
	c3 = s7
	goto aA
cG:
	ff = D
	goto cH
n:
	if ar != 0 {
		goto fe
	}
	fg = u
ff:
	if uint32(bt) <= uint32(bs) {
		ta = fg
		goto cI
	}
	s8 = fg
	goto az
e8:
	s5 = C
	goto e9
fa:
	s6 = u
	goto fb
fc:
	s7 = D
	goto fd
fe:
	fg = D
	goto ff
e6:
	s9 = u
	goto e7
cJ:
	tb = C
	goto cK
cL:
	tc = u
	goto cM
aC:
	fj = U
	fk = T
	goto cO
cN:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	if tj != tk {
		bu = tj
		bv = tk
		goto K
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if tl != tm {
		bu = tl
		bv = tm
		goto K
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+5)))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if tn != to {
		bu = tn
		bv = to
		goto K
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	if tp != tq {
		bu = tp
		bv = tq
		goto K
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+7)))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(T)+7)))
	if tr != ts {
		bu = tr
		bv = ts
		goto K
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if tt != tu {
		bu = tt
		bv = tu
		goto K
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if tv != tw {
		bu = tv
		bv = tw
		goto K
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(U)+10)))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(T)+10)))
	if tx == ty {
		goto aD
	}
	bu = tx
	bv = ty
K:
	if uint32(bv) <= uint32(bu) {
		goto aD
	}
	goto aC
cP:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if tG != tH {
		bx = tG
		by = tH
		goto L
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if tI != tJ {
		bx = tI
		by = tJ
		goto L
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if tK != tL {
		bx = tK
		by = tL
		goto L
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if tM != tN {
		bx = tM
		by = tN
		goto L
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if tO != tP {
		bx = tO
		by = tP
		goto L
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	if tQ != tR {
		bx = tQ
		by = tR
		goto L
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if tS != tT {
		bx = tS
		by = tT
		goto L
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+21)))
	if tU == tV {
		bz = 0
		goto aF
	}
	bx = tU
	by = tV
L:
	bz = base.B2i32(uint32(bx) < uint32(by))
	goto aF
ae:
	fs = c4
	v = fq
	E = fr
	F = c + 66
	ur = 3
	goto cS
cQ:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if t3 != t4 {
		bA = t4
		bB = t3
		goto o
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+37)))
	if t5 != t6 {
		bA = t6
		bB = t5
		goto o
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+38)))
	if t7 != t8 {
		bA = t8
		bB = t7
		goto o
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(i)+39)))
	if t9 != ua {
		bA = ua
		bB = t9
		goto o
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if ub != uc {
		bA = uc
		bB = ub
		goto o
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(i)+30)))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if ud != ue {
		bA = ue
		bB = ud
		goto o
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+31)))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(i)+42)))
	if uf != ug {
		bA = ug
		bB = uf
		goto o
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(i)+43)))
	if uh != ui {
		bA = ui
		bB = uh
		goto o
	}
	uj = 11
	fq = i + bz*uj
	fr = i + (bz^1)*uj
	goto ae
o:
	uk = 11
	ul = i + bz*uk
	um = i + (bz^1)*uk
	if uint32(bA) <= uint32(bB) {
		fq = ul
		fr = um
		goto ae
	}
	un = c4
	uo = ul
	up = um
	uq = 2
	goto cR
cT:
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	if ux != uy {
		bC = ux
		bD = uy
		goto M
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if uz != uA {
		bC = uz
		bD = uA
		goto M
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if uB != uC {
		bC = uB
		bD = uC
		goto M
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if uD != uE {
		bC = uD
		bD = uE
		goto M
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(F)+7)))
	if uF != uG {
		bC = uF
		bD = uG
		goto M
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if uH != uI {
		bC = uH
		bD = uI
		goto M
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if uJ != uK {
		bC = uJ
		bD = uK
		goto M
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+10)))
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+10)))
	if uL == uM {
		as = 0
		goto aI
	}
	bC = uL
	bD = uM
M:
	as = base.B2i32(uint32(bC) < uint32(bD))
	goto aI
aK:
	if as != 0 {
		goto fg
	}
	vd = F
fh:
	V = ag
	W = vd
	c5 = E
	c6 = vc
	goto aL
cU:
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	if uT != uU {
		bE = uT
		bF = uU
		goto p
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if uV != uW {
		bE = uV
		bF = uW
		goto p
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	if uX != uY {
		bE = uX
		bF = uY
		goto p
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+6)))
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	if uZ != u0 {
		bE = uZ
		bF = u0
		goto p
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+7)))
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+7)))
	if u1 != u2 {
		bE = u1
		bF = u2
		goto p
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if u3 != u4 {
		bE = u3
		bF = u4
		goto p
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if u5 != u6 {
		bE = u5
		bF = u6
		goto p
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+10)))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+10)))
	if u7 != u8 {
		bE = u7
		bF = u8
		goto p
	}
	if as != 0 {
		goto fi
	}
	u9 = F
fj:
	if as != 0 {
		goto fk
	}
	va = E
fl:
	if as != 0 {
		goto fm
	}
	vb = v
fn:
	V = u9
	W = va
	c5 = ag
	c6 = vb
	goto aL
cV:
	fx = F
	goto cW
p:
	if as != 0 {
		goto fo
	}
	fy = v
fp:
	if uint32(bF) <= uint32(bE) {
		ve = fy
		goto cX
	}
	vc = fy
	goto aK
fi:
	u9 = E
	goto fj
fk:
	va = v
	goto fl
fm:
	vb = F
	goto fn
fo:
	fy = F
	goto fp
fg:
	vd = v
	goto fh
cY:
	vf = E
	goto cZ
c0:
	vg = v
	goto c1
aN:
	fB = W
	fC = V
	goto c3
c2:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if vn != vo {
		bG = vn
		bH = vo
		goto N
	}
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if vp != vq {
		bG = vp
		bH = vq
		goto N
	}
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	if vr != vs {
		bG = vr
		bH = vs
		goto N
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	if vt != vu {
		bG = vt
		bH = vu
		goto N
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+7)))
	if vv != vw {
		bG = vv
		bH = vw
		goto N
	}
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if vx != vy {
		bG = vx
		bH = vy
		goto N
	}
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if vz != vA {
		bG = vz
		bH = vA
		goto N
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+10)))
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+10)))
	if vB == vC {
		goto aO
	}
	bG = vB
	bH = vC
N:
	if uint32(bH) <= uint32(bG) {
		goto aO
	}
	goto aN
c4:
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if vL != vM {
		bI = vL
		bJ = vM
		goto O
	}
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if vN != vO {
		bI = vN
		bJ = vO
		goto O
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if vP != vQ {
		bI = vP
		bJ = vQ
		goto O
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if vR != vS {
		bI = vR
		bJ = vS
		goto O
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if vT != vU {
		bI = vT
		bJ = vU
		goto O
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if vV != vW {
		bI = vV
		bJ = vW
		goto O
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if vX != vY {
		bI = vX
		bJ = vY
		goto O
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if vZ == v0 {
		bK = 0
		goto aQ
	}
	bI = vZ
	bJ = v0
O:
	bK = base.B2i32(uint32(bI) < uint32(bJ))
	goto aQ
af:
	fK = c7
	w = fI
	G = fJ
	H = e + 22
	ww = 3
	goto c7
c5:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if v8 != v9 {
		bL = v9
		bM = v8
		goto q
	}
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	if wa != wb {
		bL = wb
		bM = wa
		goto q
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	if wc != wd {
		bL = wd
		bM = wc
		goto q
	}
	we = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	if we != wf {
		bL = wf
		bM = we
		goto q
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if wg != wh {
		bL = wh
		bM = wg
		goto q
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if wi != wj {
		bL = wj
		bM = wi
		goto q
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if wk != wl {
		bL = wl
		bM = wk
		goto q
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if wm != wn {
		bL = wn
		bM = wm
		goto q
	}
	wo = 11
	fI = e + bK*wo
	fJ = e + (bK^1)*wo
	goto af
q:
	wp = 11
	wq = e + bK*wp
	wr = e + (bK^1)*wp
	if uint32(bL) <= uint32(bM) {
		fI = wq
		fJ = wr
		goto af
	}
	ws = c7
	wt = wq
	wu = wr
	wv = 2
	goto c6
c8:
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	if wC != wD {
		bN = wC
		bO = wD
		goto P
	}
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if wE != wF {
		bN = wE
		bO = wF
		goto P
	}
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if wG != wH {
		bN = wG
		bO = wH
		goto P
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	if wI != wJ {
		bN = wI
		bO = wJ
		goto P
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+7)))
	if wK != wL {
		bN = wK
		bO = wL
		goto P
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if wM != wN {
		bN = wM
		bO = wN
		goto P
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if wO != wP {
		bN = wO
		bO = wP
		goto P
	}
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+10)))
	if wQ == wR {
		at = 0
		goto aT
	}
	bN = wQ
	bO = wR
P:
	at = base.B2i32(uint32(bN) < uint32(bO))
	goto aT
aV:
	if at != 0 {
		goto fq
	}
	xi = H
fr:
	X = ah
	Y = xi
	c8 = G
	c9 = xh
	goto aW
c9:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	if wY != wZ {
		bP = wY
		bQ = wZ
		goto r
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if w0 != w1 {
		bP = w0
		bQ = w1
		goto r
	}
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if w2 != w3 {
		bP = w2
		bQ = w3
		goto r
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+6)))
	if w4 != w5 {
		bP = w4
		bQ = w5
		goto r
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+7)))
	if w6 != w7 {
		bP = w6
		bQ = w7
		goto r
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if w8 != w9 {
		bP = w8
		bQ = w9
		goto r
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	if xa != xb {
		bP = xa
		bQ = xb
		goto r
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+10)))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+10)))
	if xc != xd {
		bP = xc
		bQ = xd
		goto r
	}
	if at != 0 {
		goto fs
	}
	xe = H
ft:
	if at != 0 {
		goto fu
	}
	xf = G
fv:
	if at != 0 {
		goto fw
	}
	xg = w
fx:
	X = xe
	Y = xf
	c8 = ah
	c9 = xg
	goto aW
da:
	fP = H
	goto db
r:
	if at != 0 {
		goto fy
	}
	fQ = w
fz:
	if uint32(bQ) <= uint32(bP) {
		xj = fQ
		goto dc
	}
	xh = fQ
	goto aV
fs:
	xe = G
	goto ft
fu:
	xf = w
	goto fv
fw:
	xg = H
	goto fx
fy:
	fQ = H
	goto fz
fq:
	xi = w
	goto fr
dd:
	xk = G
	goto de
df:
	xl = w
	goto dg
aY:
	fT = Y
	fU = X
	goto di
dh:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if xs != xt {
		bR = xs
		bS = xt
		goto Q
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if xu != xv {
		bR = xu
		bS = xv
		goto Q
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if xw != xx {
		bR = xw
		bS = xx
		goto Q
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(X)+6)))
	if xy != xz {
		bR = xy
		bS = xz
		goto Q
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+7)))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+7)))
	if xA != xB {
		bR = xA
		bS = xB
		goto Q
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if xC != xD {
		bR = xC
		bS = xD
		goto Q
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+9)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+9)))
	if xE != xF {
		bR = xE
		bS = xF
		goto Q
	}
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+10)))
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(X)+10)))
	if xG == xH {
		goto aZ
	}
	bR = xG
	bS = xH
Q:
	if uint32(bS) <= uint32(bR) {
		goto aZ
	}
	goto aY
dj:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if xO != xP {
		bU = xO
		bV = xP
		goto R
	}
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if xQ != xR {
		bU = xQ
		bV = xR
		goto R
	}
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if xS != xT {
		bU = xS
		bV = xT
		goto R
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if xU != xV {
		bU = xU
		bV = xV
		goto R
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if xW != xX {
		bU = xW
		bV = xX
		goto R
	}
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if xY != xZ {
		bU = xY
		bV = xZ
		goto R
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if x0 != x1 {
		bU = x0
		bV = x1
		goto R
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+21)))
	if x2 == x3 {
		bW = 0
		goto a1
	}
	bU = x2
	bV = x3
R:
	bW = base.B2i32(uint32(bU) < uint32(bV))
	goto a1
ag:
	f2 = da
	x = f0
	I = f1
	J = e + 66
	yz = 3
	goto dm
dk:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if yb != yc {
		bX = yc
		bY = yb
		goto s
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(j)+37)))
	if yd != ye {
		bX = ye
		bY = yd
		goto s
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+38)))
	if yf != yg {
		bX = yg
		bY = yf
		goto s
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+39)))
	if yh != yi {
		bX = yi
		bY = yh
		goto s
	}
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+29)))
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if yj != yk {
		bX = yk
		bY = yj
		goto s
	}
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+30)))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if yl != ym {
		bX = ym
		bY = yl
		goto s
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+31)))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if yn != yo {
		bX = yo
		bY = yn
		goto s
	}
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if yp != yq {
		bX = yq
		bY = yp
		goto s
	}
	yr = 11
	f0 = j + bW*yr
	f1 = j + (bW^1)*yr
	goto ag
s:
	ys = 11
	yt = j + bW*ys
	yu = j + (bW^1)*ys
	if uint32(bX) <= uint32(bY) {
		f0 = yt
		f1 = yu
		goto ag
	}
	yv = da
	yw = yt
	yx = yu
	yy = 2
	goto dl
dn:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	if yF != yG {
		bZ = yF
		b0 = yG
		goto S
	}
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if yH != yI {
		bZ = yH
		b0 = yI
		goto S
	}
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if yJ != yK {
		bZ = yJ
		b0 = yK
		goto S
	}
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+6)))
	if yL != yM {
		bZ = yL
		b0 = yM
		goto S
	}
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+7)))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+7)))
	if yN != yO {
		bZ = yN
		b0 = yO
		goto S
	}
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if yP != yQ {
		bZ = yP
		b0 = yQ
		goto S
	}
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if yR != yS {
		bZ = yR
		b0 = yS
		goto S
	}
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+10)))
	if yT == yU {
		au = 0
		goto a4
	}
	bZ = yT
	b0 = yU
S:
	au = base.B2i32(uint32(bZ) < uint32(b0))
	goto a4
a6:
	if au != 0 {
		goto fA
	}
	zl = J
fB:
	Z = ai
	aa = zl
	db = I
	dc = zk
	goto a7
do:
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	if y1 != y2 {
		b1 = y1
		b2 = y2
		goto t
	}
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if y3 != y4 {
		b1 = y3
		b2 = y4
		goto t
	}
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+5)))
	if y5 != y6 {
		b1 = y5
		b2 = y6
		goto t
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+6)))
	if y7 != y8 {
		b1 = y7
		b2 = y8
		goto t
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+7)))
	if y9 != za {
		b1 = y9
		b2 = za
		goto t
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if zb != zc {
		b1 = zb
		b2 = zc
		goto t
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	if zd != ze {
		b1 = zd
		b2 = ze
		goto t
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(I)+10)))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+10)))
	if zf != zg {
		b1 = zf
		b2 = zg
		goto t
	}
	if au != 0 {
		goto fC
	}
	zh = J
fD:
	if au != 0 {
		goto fE
	}
	zi = I
fF:
	if au != 0 {
		goto fG
	}
	zj = x
fH:
	Z = zh
	aa = zi
	db = ai
	dc = zj
	goto a7
dp:
	f7 = J
	goto dq
t:
	if au != 0 {
		goto fI
	}
	f8 = x
fJ:
	if uint32(b2) <= uint32(b1) {
		zm = f8
		goto dr
	}
	zk = f8
	goto a6
fC:
	zh = I
	goto fD
fE:
	zi = x
	goto fF
fG:
	zj = J
	goto fH
fI:
	f8 = J
	goto fJ
fA:
	zl = x
	goto fB
ds:
	zn = I
	goto dt
du:
	zo = x
	goto dv
a9:
	gb = aa
	gc = Z
	goto dx
dw:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if zv != zw {
		b3 = zv
		b4 = zw
		goto T
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if zx != zy {
		b3 = zx
		b4 = zy
		goto T
	}
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+5)))
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if zz != zA {
		b3 = zz
		b4 = zA
		goto T
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+6)))
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+6)))
	if zB != zC {
		b3 = zB
		b4 = zC
		goto T
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+7)))
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+7)))
	if zD != zE {
		b3 = zD
		b4 = zE
		goto T
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if zF != zG {
		b3 = zF
		b4 = zG
		goto T
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if zH != zI {
		b3 = zH
		b4 = zI
		goto T
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+10)))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+10)))
	if zJ == zK {
		goto ba
	}
	b3 = zJ
	b4 = zK
T:
	if uint32(b4) <= uint32(b3) {
		goto ba
	}
	goto a9
dy:
	dd = b5 * 11
	zL = cg - b5
fK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	n = l2 + dd
	zM = c + dd
	BQ = *(*int32)(unsafe.Add(a, uint32(zM)+7))
	*(*int32)(unsafe.Add(a, uint32(n)+7)) = BQ
	CM = *(*int64)(unsafe.Add(a, uint32(zM)))
	*(*int64)(unsafe.Add(a, uint32(n))) = CM
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ck = n - 11
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if zN != ct {
		gf = ct
		gg = zN
		goto b3
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(n-10))))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if gd != zO {
		gf = zO
		gg = gd
		goto b3
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(n-9))))
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if ge == zP {
		goto fL
	}
	gf = zP
	gg = ge
b3:
	if uint32(gf) <= uint32(gg) {
		goto aj
	}
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	de = BT
	df = BS
	dg = BR
fM:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	CN = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(n))) = CN
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	BU = *(*int32)(unsafe.Add(a, uint32(ck)+7))
	*(*int32)(unsafe.Add(a, uint32(n)+7)) = BU
	if l2 == ck {
		goto fN
	}
	K = ck
fO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cl = K - 11
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if ct != z5 {
		gq = ct
		gr = z5
		goto b4
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(K-10))))
	if z6 != de&255 {
		gq = de
		gr = z6
		goto b4
	}
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(K-9))))
	if df == z7 {
		goto fP
	}
	gq = df
	gr = z7
b4:
	if uint32(gr) < uint32(gq&255) {
		goto b5
	}
	ab = K
X:
	*(*uint8)(unsafe.Add(a, uint32(ab)+10)) = uint8(gm)
	*(*uint8)(unsafe.Add(a, uint32(ab)+9)) = uint8(gn)
	*(*uint8)(unsafe.Add(a, uint32(ab)+8)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(ab)+7)) = uint8(gi)
	*(*uint8)(unsafe.Add(a, uint32(ab)+6)) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint32(ab)+5)) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint32(ab)+4)) = uint8(gl)
	*(*uint8)(unsafe.Add(a, uint32(ab)+3)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(ab)+2)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(ab)+1)) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ct)
aj:
	Ag = zL - 1
	if Ag != 0 {
		dd = dd + 11
		zL = Ag
		goto fK
	}
	goto dz
fL:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(n-8))))
	if zQ != gh {
		b6 = gh
		b7 = zQ
		goto U
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(n-7))))
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if zR != zS {
		b6 = zS
		b7 = zR
		goto U
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(n-6))))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if zT != zU {
		b6 = zU
		b7 = zT
		goto U
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(n-5))))
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if zV != zW {
		b6 = zW
		b7 = zV
		goto U
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	if zX != zY {
		b6 = zY
		b7 = zX
		goto U
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(n-3))))
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if zZ != z0 {
		b6 = z0
		b7 = zZ
		goto U
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(n-2))))
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if z1 != z2 {
		b6 = z2
		b7 = z1
		goto U
	}
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if z3 == z4 {
		goto aj
	}
	b6 = z4
	b7 = z3
U:
	if uint32(b6) <= uint32(b7) {
		goto aj
	}
	de = gd
	df = ge
	dg = gh
	goto fM
fN:
	ab = ck
	goto X
fQ:
	ab = cl
	goto X
b5:
	BV = *(*int32)(unsafe.Add(a, uint32(cl)+7))
	*(*int32)(unsafe.Add(a, uint32(K)+7)) = BV
	CO = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(K))) = CO
	if l2 != cl {
		K = cl
		goto fO
	}
	goto fQ
fP:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(K-8))))
	if dg != z8 {
		b8 = dg
		b9 = z8
		goto u
	}
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(K-7))))
	if gl != z9 {
		b8 = gl
		b9 = z9
		goto u
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(K-6))))
	if gk != Aa {
		b8 = gk
		b9 = Aa
		goto u
	}
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(K-5))))
	if gj != Ab {
		b8 = gj
		b9 = Ab
		goto u
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(K-4))))
	if gi != Ac {
		b8 = gi
		b9 = Ac
		goto u
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(K-3))))
	if gp != Ad {
		b8 = gp
		b9 = Ad
		goto u
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	if gn != Ae {
		b8 = gn
		b9 = Ae
		goto u
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	if gm != Af {
		b8 = gm
		b9 = Af
		goto u
	}
	ab = K
	goto X
u:
	if uint32(b9) < uint32(b8&255) {
		goto b5
	}
	ab = K
	goto X
dA:
	Ah = 11
	Ai = cg * Ah
	Aj = l2 + Ai
	Ak = b5*Ah + Ai
	l = l2 + Ak
	dh = c + Ak
	Al = cg + b5 - an
fR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	BW = *(*int32)(unsafe.Add(a, uint32(dh)+7))
	*(*int32)(unsafe.Add(a, uint32(l)+7)) = BW
	CP = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l))) = CP
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cm = l - 11
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if Am != cu {
		gu = cu
		gv = Am
		goto b6
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l-10))))
	An = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if gs != An {
		gu = An
		gv = gs
		goto b6
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l-9))))
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if gt == Ao {
		goto fS
	}
	gu = Ao
	gv = gt
b6:
	if uint32(gu) <= uint32(gv) {
		goto ak
	}
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	di = BZ
	dj = BY
	dk = BX
fT:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	CQ = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(l))) = CQ
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	B0 = *(*int32)(unsafe.Add(a, uint32(cm)+7))
	*(*int32)(unsafe.Add(a, uint32(l)+7)) = B0
	if Aj == cm {
		goto fU
	}
	L = cm
fV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cn = L - 11
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if cu != AE {
		gE = cu
		gF = AE
		goto b7
	}
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(L-10))))
	if AF != di&255 {
		gE = di
		gF = AF
		goto b7
	}
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(L-9))))
	if dj == AG {
		goto fW
	}
	gE = dj
	gF = AG
b7:
	if uint32(gF) < uint32(gE&255) {
		goto b8
	}
	ac = L
Y:
	*(*uint8)(unsafe.Add(a, uint32(ac)+10)) = uint8(gB)
	*(*uint8)(unsafe.Add(a, uint32(ac)+9)) = uint8(gC)
	*(*uint8)(unsafe.Add(a, uint32(ac)+8)) = uint8(gD)
	*(*uint8)(unsafe.Add(a, uint32(ac)+7)) = uint8(gx)
	*(*uint8)(unsafe.Add(a, uint32(ac)+6)) = uint8(gy)
	*(*uint8)(unsafe.Add(a, uint32(ac)+5)) = uint8(gz)
	*(*uint8)(unsafe.Add(a, uint32(ac)+4)) = uint8(gA)
	*(*uint8)(unsafe.Add(a, uint32(ac)+3)) = uint8(dk)
	*(*uint8)(unsafe.Add(a, uint32(ac)+2)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cu)
ak:
	AP = 11
	AQ = Al + 1
	if AQ != 0 {
		l = l + AP
		dh = dh + AP
		Al = AQ
		goto fR
	}
	goto dB
fS:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(l-8))))
	if Ap != gw {
		ca = gw
		cb = Ap
		goto V
	}
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(l-7))))
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if Aq != Ar {
		ca = Ar
		cb = Aq
		goto V
	}
	As = int32(*(*uint8)(unsafe.Add(a, uint32(l-6))))
	At = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if As != At {
		ca = At
		cb = As
		goto V
	}
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(l-5))))
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if Au != Av {
		ca = Av
		cb = Au
		goto V
	}
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	if Aw != Ax {
		ca = Ax
		cb = Aw
		goto V
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(l-3))))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Ay != Az {
		ca = Az
		cb = Ay
		goto V
	}
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(l-2))))
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if AA != AB {
		ca = AB
		cb = AA
		goto V
	}
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	if AC == AD {
		goto ak
	}
	ca = AD
	cb = AC
V:
	if uint32(ca) <= uint32(cb) {
		goto ak
	}
	di = gs
	dj = gt
	dk = gw
	goto fT
fU:
	ac = cm
	goto Y
fX:
	ac = cn
	goto Y
b8:
	B1 = *(*int32)(unsafe.Add(a, uint32(cn)+7))
	*(*int32)(unsafe.Add(a, uint32(L)+7)) = B1
	CR = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(L))) = CR
	if Aj != cn {
		L = cn
		goto fV
	}
	goto fX
fW:
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(L-8))))
	if dk != AH {
		cc = dk
		cd = AH
		goto v
	}
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(L-7))))
	if gA != AI {
		cc = gA
		cd = AI
		goto v
	}
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(L-6))))
	if gz != AJ {
		cc = gz
		cd = AJ
		goto v
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(L-5))))
	if gy != AK {
		cc = gy
		cd = AK
		goto v
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(L-4))))
	if gx != AL {
		cc = gx
		cd = AL
		goto v
	}
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(L-3))))
	if gD != AM {
		cc = gD
		cd = AM
		goto v
	}
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(L-2))))
	if gC != AN {
		cc = gC
		cd = AN
		goto v
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(L-1))))
	if gB != AO {
		cc = gB
		cd = AO
		goto v
	}
	ac = L
	goto Y
v:
	if uint32(cd) < uint32(cc&255) {
		goto b8
	}
	ac = L
	goto Y
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dt, rn, c, ba, L, e8, ro, gT, rp, e9, gU, gV, fa, fb, cc, fc int32
	var bb, au, bc, fd, bd, du, av, D, gW, fe, rq, rr, rs, gX, af, gY int32
	var ff, cd, gZ, g0, aw, rt, ru, rv, aQ, ce, rw, g1, rx, g2, g3, cf int32
	var g4, g5, cg, ry, g6, fg, g7, g8, g9, ha, rz, hb, fh, hc, hd, fi int32
	var rA, rB, he, ax, hf, rC, ag, hg, hh, dv, rD, rE, rF, dw, j, hi int32
	var hj, p, F, hk, rG, rH, hl, hm, rI, hn, rJ, fj, ho, hp, hq, hr int32
	var ch, hs, ht, rK, rL, hu, hv, rM, hw, rN, fk, hx, hy, hz, hA, ci int32
	var hB, hC, hD, hE, cj, G, rO, hF, be, rP, rQ, fl, hG, rR, ay, hH int32
	var hI, hJ, hK, hL, ah, hM, h, k, hN, hO, hP, hQ, N, hR, rS, ai int32
	var hS, hT, hU, dx, rT, aj, hV, dy, fm, ck, rU, rV, rW, rX, cl, hW int32
	var fn, rY, hX, rZ, hY, r0, hZ, r1, r2, r3, r4, h0, h1, r5, r6, dz int32
	var H, h2, cm, h3, O, bf, r7, h4, h5, h6, h7, r8, h8, r9, cn, fo int32
	var P, bg, co, dA, dB, h9, fp, bh, ia, ib, ic, id, ie, ig, ih, dC int32
	var ii, dD, sa, sb, ij, dE, cp, ik, il, im, in, io, ip, dF, e, cq int32
	var iq, ir, is, fq, it, fr, fs, ft, iu, iv, iw, ix, iy, iz, fu, iA int32
	var fv, iB, iC, sc, az, iD, sd, iE, dG, iF, se, aR, bi, iG, iH, sf int32
	var sg, iI, sh, si, sj, iJ, sk, sl, sm, Q, iK, s, iL, iM, iN, iO int32
	var cr, sn, so, sp, sq, aS, cs, sr, iP, ss, iQ, iR, ct, iS, iT, cu int32
	var st, iU, fw, iV, iW, iX, iY, su, iZ, fx, i0, i1, fy, sv, sw, i2 int32
	var aA, i3, sx, fz, sy, sz, sA, sB, sC, i4, aB, u, l, sD, i5, i6 int32
	var sE, sF, i7, sG, sH, sI, sJ, aT, cv, sK, i8, sL, i9, ja, cw, jb int32
	var jc, cx, sM, jd, fA, je, jf, jg, jh, sN, ji, fB, jj, jk, fC, sO int32
	var sP, jl, aC, jm, jn, aU, cy, sQ, jo, sR, jp, jq, cz, jr, js, cA int32
	var sS, jt, fD, ju, jv, jw, jx, sT, jy, fE, jz, jA, fF, sU, sV, jB int32
	var aD, jC, sW, jD, bj, ak, sX, jE, jF, sY, sZ, jG, s0, s1, s2, s3 int32
	var aV, cB, s4, jH, s5, jI, jJ, cC, jK, jL, cD, s6, jM, fG, jN, jO int32
	var jP, jQ, s7, jR, fH, jS, jT, fI, s8, s9, jU, aE, jV, jW, aW, cE int32
	var ta, jX, tb, jY, jZ, cF, j0, j1, cG, tc, j2, fJ, j3, j4, j5, j6 int32
	var td, j7, fK, j8, j9, fL, te, tf, ka, aF, kb, tg, kc, bk, R, bl int32
	var kd, ke, kf, th, ti, tj, kg, tk, tl, fM, fN, i, bm, kh, ki, kj int32
	var tm, tn, to, kk, tp, tq, fO, fP, n, kl, km, I, kn, tr, ts, ko int32
	var kp, tt, kq, tu, fQ, kr, ks, kt, ku, cH, kv, kw, tv, tw, kx, ky int32
	var tx, kz, ty, fR, kA, kB, kC, kD, cI, kE, kF, kG, kH, aX, dH, fS int32
	var kI, y, z, A, kJ, v, w, kK, S, kL, T, cJ, cK, cL, aG, q int32
	var cM, bn, tz, kM, kN, kO, kP, tA, kQ, tB, cN, fT, U, bo, cO, dI int32
	var dJ, kR, fU, bp, kS, kT, kU, kV, kW, kX, kY, dK, kZ, dL, tC, tD int32
	var dM, k0, cP, k1, bq, tE, k2, k3, k4, k5, tF, k6, tG, cQ, fV, V int32
	var br, cR, dN, dO, k7, fW, bs, k8, k9, la, lb, lc, ld, le, dP, lf int32
	var dQ, tH, tI, dR, lg, cS, lh, li, tJ, aY, tK, tL, E, lj, dS, lk int32
	var ll, lm, o, ln, lo, tM, lp, lq, tN, tO, lr, tP, tQ, tR, tS, cT int32
	var tT, ls, tU, lt, lu, cU, lv, lw, cV, tV, lx, fX, ly, lz, lA, lB int32
	var tW, lC, fY, lD, lE, fZ, tX, tY, lF, aH, lG, lH, cW, tZ, lI, t0 int32
	var lJ, lK, cX, lL, lM, cY, t1, lN, f0, lO, lP, lQ, lR, t2, lS, f1 int32
	var lT, lU, f2, t3, t4, lV, aI, lW, t5, al, bt, dT, t6, lX, lY, t7 int32
	var t8, lZ, t9, ua, ub, uc, cZ, ud, l5, ue, l6, l7, c0, l8, l9, c1 int32
	var uf, ma, f3, mb, mc, md, me, ug, mf, f4, mg, mh, f5, uh, ui, mi int32
	var aJ, mj, mk, c2, uj, ml, uk, mm, mn, c3, mo, mp, c4, ul, mq, f6 int32
	var mr, ms, mt, mu, um, mv, f7, mw, mx, f8, un, uo, my, aK, mz, up int32
	var aZ, mA, mB, mC, mD, f9, ga, gb, dU, dV, mE, aL, aM, mF, mG, bu int32
	var mH, bv, uq, mI, mJ, mK, mL, ur, mM, mN, am, us, c5, gc, W, bw int32
	var c6, dW, dX, mO, gd, bx, mP, mQ, mR, mS, mT, mU, mV, dY, mW, dZ int32
	var ut, uu, mX, ge, mY, uv, by, mZ, bz, uw, m0, m1, m2, ux, m3, m4 int32
	var m5, an, uy, c7, gf, X, bA, c8, d0, d1, m6, gg, bB, m7, m8, m9 int32
	var na, nb, nc, nd, d2, ne, d3, uz, uA, nf, ng, nh, gh, uB, ni, bC int32
	var nj, bD, uC, nk, nl, nm, uD, nn, no, np, ao, uE, c9, gi, Y, bE int32
	var da, d4, d5, nq, gj, bF, nr, ns, nt, nu, nv, nw, nx, d6, ny, d7 int32
	var uF, uG, nz, nA, nB, bG, nC, bH, uH, nD, nE, nF, nG, uI, nH, nI int32
	var ap, uJ, db, gk, Z, bI, dc, d8, d9, nJ, gl, bJ, nK, nL, nM, nN int32
	var nO, nP, nQ, ea, nR, eb, uK, uL, nS, gm, nT, nU, uM, x, nV, nW int32
	var nX, bK, uN, nY, nZ, n0, n1, uO, n2, aq, uP, dd, gn, aa, bL, de int32
	var ec, ed, n3, gp, bM, n4, n5, n6, n7, n8, n9, oa, ee, ob, ef, uQ int32
	var uR, gq, oc, od, uS, oe, bN, uT, of, og, oh, oi, uU, oj, ar, uV int32
	var df, gr, ab, bO, dg, eg, eh, ok, gs, bP, ol, om, on, oo, op, oq int32
	var or, ei, os, ej, uW, uX, ot, ou, ov, gt, uY, ow, ox, bQ, uZ, oy int32
	var oz, oA, oB, u0, oC, as, u1, dh, gu, ac, bR, di, ek, el, oD, gv int32
	var bS, oE, oF, oG, oH, oI, oJ, oK, em, oL, en, u2, u3, oM, oN, oO int32
	var oP, bT, u4, oQ, oR, oS, oT, u5, oU, at, u6, dj, gw, ad, bU, dk int32
	var eo, ep, oV, gx, bV, oW, oX, oY, oZ, o0, o1, o2, eq, o3, er, u7 int32
	var u8, gy, o4, o5, o6, u9, B, gz, o7, es, o8, et, aN, va, eu, vb int32
	var dl, vc, ev, vd, ew, ve, dm, vf, ex, o9, a0, vg, pa, pb, pc, ey int32
	var bW, vh, pd, pe, pf, gA, ae, pg, ph, vi, pi, vj, vk, gB, vl, ez int32
	var vm, pj, vn, pk, vo, pl, pm, a1, aO, aP, a2, dn, bX, vp, pn, eA int32
	var po, vq, pp, bY, eB, bZ, vr, pq, gC, pr, vs, ps, b0, pt, pu, a3 int32
	var pv, vt, gD, pw, eC, b1, px, vu, gE, py, gF, pz, eD, gG, vv, f int32
	var eE, gH, vw, g, vx, pA, vy, gI, pB, pC, pD, pE, J, pF, vz, pG int32
	var pH, vA, pI, vB, pJ, gJ, pK, pL, pM, a4, a5, pN, vC, eF, vD, eG int32
	var vE, pO, b2, vF, eH, eI, vG, eJ, vH, pP, b3, pQ, a6, vI, pR, pS int32
	var pT, b4, vJ, pU, pV, pW, pX, eK, eL, pY, a7, vK, pZ, p0, p1, p2 int32
	var b5, vL, p3, p4, p5, p6, eM, eN, vM, p7, p8, vN, p9, qa, qb, gK int32
	var vO, eO, vP, eP, vQ, qc, b6, vR, eQ, eR, vS, eS, vT, qd, b7, qe int32
	var gL, a8, vU, qf, qg, qh, qi, qj, b8, gM, b9, qk, vV, ql, qm, qn int32
	var qo, gN, ca, qp, qq, a9, qr, vW, qs, qt, qu, qv, t, cb, vX, qw int32
	var qx, qy, qz, C, eT, vY, vZ, v0, v1, eU, v2, v3, v4, v5, v6, v7 int32
	var qA, v8, K, qB, v9, wa, qC, qD, wb, qE, wc, gO, qF, qG, qH, qI int32
	var do, qJ, qK, wd, we, qL, qM, wf, qN, wg, gP, qO, qP, qQ, qR, dp int32
	var qS, qT, qU, qV, dq, eV, eW, qW, qX, r, wh, wi, wj, wk, wl, wm int32
	var wn, wo, wp, wq, wr, qY, ws, d, eX, qZ, q0, q1, q2, q3, q4, gQ int32
	var eY, eZ, e0, q5, e1, wt, wu, wv, ww, dr, ds int32
	var wx, wy, wz, wA, wB, e2, q6, e3, q7, e4, q8, e5, q9, ra, rb, rc int64
	var rd, re, rf, e6, gR, rg, rh, ri, rj, rk, rl, rm, gS, e7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r7, tz, tE, uq, uw, uC, uH, uN, uT, uZ, u4, vb, ve, vg, vh, vk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vm, vp, vr, vt, vu, vD, vG, vI, vJ, vK, vL, vM, vN, vP, vS, vU
	_, _, _ = vV, vW, vX
	dt = 0
	rn = m.G0
	c = rn - 576
	m.G0 = c
	if uint32(l4) < uint32(l2) {
		goto by
	}
	ba = l2
bz:
	if ba == 0 {
		goto bA
	}
	L = dt
	e8 = l3
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	gT = l1 + L
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if ro != rp {
		goto bC
	}
	e9 = L + 1
	if ba != e9 {
		L = e9
		e8 = e8 + 2
		goto bB
	}
	fa = l2 - ba
	fb = e9
	cc = ba
	fc = l1 + ba
aE:
	bb = fa
	au = l3 + cc<<1
	bc = l4 - cc
	fd = fb
	bd = cc
	du = l1
	av = fc
aF:
	if bb|bc == 0 {
		goto bD
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D&8 != 0 {
		goto bE
	}
	gX = fd
	af = dt
bF:
	gY = 0
	if base.B2i32(bc == gY)|(bd|base.B2i32(bb == gY)) != 0 {
		cj = gX
		goto p
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if ff < 0 {
		cj = ff
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+ff<<2)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if uint32(aw) <= 4095 {
		goto bG
	}
	aQ = cd + 36
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	rw = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	if uint32(aw) < uint32(g1) {
		goto bH
	}
	ax = ce - 2
e:
	if uint32(ax) < uint32(ce) {
		goto bI
	}
	hf = aQ
bJ:
	rC = *(*int32)(unsafe.Add(a, uint32(hf)))
	ag = rC
bK:
	hg = ag & 255
	if uint32(hg) < 192 {
		goto bL
	}
	hh = 193
	if hg == hh {
		dw = ag
		j = ag - hh
		goto X
	}
	if ag&15 != 6 {
		cj = ag
		goto p
	}
	dv = int32(uint32(ag) >> 13)
	rD = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if uint32(rD) <= uint32(dv) {
		dw = dv
		j = -196608
		goto X
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cd)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE+dv<<3)+4))
	dw = dv
	j = rF
X:
	if j == 0 {
		cj = dw
		goto p
	}
	hi = g0 & -65536
	hj = 192
	if g0&hj != hj {
		goto bM
	}
	p = 0
bN:
	if base.B2i32(uint32(j) < uint32(af))&base.B2i32(33554432 < uint32(j))|(base.B2i32(p == 0)|base.B2i32(j == p)|base.B2i32(uint32(p) < uint32(af))&base.B2i32(33554432 < uint32(p))) != 0 {
		cj = p
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F != 0 {
		goto bO
	}
	hC = hi
	hD = j
bP:
	if uint32(hC) < uint32(hD) {
		goto bQ
	}
	hE = 1
bR:
	dr = c
	ds = hE
s:
	m.G0 = dr + 576
	m.StepsLeft = b
	return ds
by:
	ba = l4
	goto bz
bA:
	fa = l2
	fb = dt
	cc = 0
	fc = l1
	goto aE
bC:
	gU = 0
	gV = 1
	if uint32(l2) < uint32(L) {
		goto bS
	}
	if uint32(l4) < uint32(L) {
		goto bT
	}
	fa = l2 - L
	fb = L
	cc = L
	fc = gT
	goto aE
bS:
	bb = l2
	au = l3
	bc = l4
	fd = L
	bd = gU
	du = gV
	av = l1
	goto aF
bT:
	bb = l2
	au = l3
	bc = l4
	fd = L
	bd = gU
	du = gV
	av = l1
	goto aF
bD:
	dr = c
	ds = 0
	goto s
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+44)))
	if rO != 1 {
		goto bU
	}
	sc = m.G0
	az = sc - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 119
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 25204082
	iD = 1
	*(*uint16)(unsafe.Add(a, uint32(az)+28)) = uint16(iD)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 21663800
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = az + 12
	sd = m.G0
	iE = 16
	dG = sd - iE
	m.G0 = dG
	iF = az + 20
	wB = *(*int64)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = iF
	*(*int64)(unsafe.Add(a, uint32(dG)+4)) = wB
	se = m.G0
	aR = se - iE
	m.G0 = aR
	bi = dG + 4
	iG = *(*int32)(unsafe.Add(a, uint32(bi)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	if iH&iD != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bi
	sj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+8)))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+9)))
	m.StepsLeft = b - 1
	Fn535(m, aR, 25335264, sj, sk, sl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	dw = ag
	j = ag & -65536
	goto X
bW:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22688736)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gW = int32(uint32(D)>>5) & 3
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	rq = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if uint32(rq) <= uint32(gW) {
		goto bW
	}
	rr = *(*int32)(unsafe.Add(a, uint32(fe)))
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(rr+gW<<1))))
	gX = fe
	af = rs << 16
	goto bF
bG:
	rt = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(rt+int32(uint32(aw)>>5)&2046))))
	rv = *(*int32)(unsafe.Add(a, uint32(gZ+(ru+aw&63)<<2)))
	ag = rv
	goto bK
aG:
	ax = he + aw&15
	goto e
bX:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+44)))
	if rx != 0 {
		goto bY
	}
	g2 = 1020
bZ:
	g3 = g2 + int32(uint32(aw)>>14)
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(cf) <= uint32(g3) {
		ax = ce - 1
		goto e
	}
	g4 = 1
	g5 = ce - g4
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(cg+g3<<(uint(g4)%32)))))
	g6 = ry + int32(uint32(aw)>>9)&31
	if uint32(cf) <= uint32(g6) {
		ax = g5
		goto e
	}
	fg = int32(uint32(aw) >> 4)
	g7 = fg & 31
	g8 = int32(*(*int16)(unsafe.Add(a, uint32(cg+g6<<1))))
	g9 = g8 & 65535
	if 0 <= g8 {
		goto b0
	}
	hb = ce - 1
	fh = g9&32767 + (fg&24 | int32(uint32(g7)>>3))
	if uint32(cf) <= uint32(fh) {
		ax = hb
		goto e
	}
	hc = fg & 7
	hd = hc + fh + 1
	if uint32(cf) <= uint32(hd) {
		ax = hb
		goto e
	}
	fi = 1
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(cg+hd<<(uint(fi)%32)))))
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(cg+fh<<(uint(fi)%32)))))
	he = rA | rB<<(uint(hc<<(uint(fi)%32)+2)%32)&196608
	goto aG
bY:
	if uint32(g1) < 4097 {
		goto bX
	}
	g2 = 64
	goto bZ
b0:
	ha = g9 + g7
	if uint32(cf) <= uint32(ha) {
		ax = g5
		goto e
	}
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(cg+ha<<1))))
	he = rz
	goto aG
bI:
	hf = rw + ax<<2
	goto bJ
bM:
	p = hi
	goto bN
bO:
	hk = int32(uint32(p) >> 24)
	rG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(rG) <= uint32(hk) {
		ch = p
		goto t
	}
	rH = *(*int32)(unsafe.Add(a, uint32(F)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(rH+hk))))
	hm = 0
	if base.B2i32(hl == hm)&base.B2i32(2 <= uint32(p)) == hm {
		goto b1
	}
	rI = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if uint32(rI) <= uint32(p) {
		ch = p
		goto t
	}
	hn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if hn == 0 {
		ch = p
		goto t
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fj = rJ
	ho = hn << 2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(hp) <= uint32(p|65535) {
		goto b3
	}
	ch = hp<<24 + p
t:
	hs = ch
b4:
	ht = int32(uint32(j) >> 24)
	rK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(rK) <= uint32(ht) {
		ci = j
		goto u
	}
	rL = *(*int32)(unsafe.Add(a, uint32(F)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(rL+ht))))
	hv = 0
	if base.B2i32(hu == hv)&base.B2i32(2 <= uint32(j)) == hv {
		goto b5
	}
	rM = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if uint32(rM) <= uint32(j) {
		ci = j
		goto u
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if hw == 0 {
		ci = j
		goto u
	}
	rN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fk = rN
	hx = hw << 2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(fk)))
	if uint32(hy) <= uint32(j|65535) {
		goto b7
	}
	ci = hy<<24 + j
u:
	hB = ci
b8:
	hC = hs
	hD = hB
	goto bP
b1:
	hs = p&16777215 | hl<<24
	goto b4
b3:
	hq = 4
	hr = ho - hq
	if hr != 0 {
		fj = fj + hq
		ho = hr
		goto b2
	}
	ch = p
	goto t
b5:
	hB = j&16777215 | hu<<24
	goto b8
b7:
	hz = 4
	hA = hx - hz
	if hA != 0 {
		fk = fk + hz
		hx = hA
		goto b6
	}
	ci = j
	goto u
bQ:
	hE = -1
	goto bR
Y:
	qZ = 7
	if base.B2i32(D&qZ != qZ)|eX != 0 {
		dr = d
		ds = eX
		goto s
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	q1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	q3 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	gS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+212)) = gS
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(d)+196)) = e7
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = e7
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = q3
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = q2
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = q1
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = q0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = hL
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = av
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = q4
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = q4
	*(*int64)(unsafe.Add(a, uint32(d)+420)) = gS
	*(*int64)(unsafe.Add(a, uint32(d)+404)) = e7
	*(*int64)(unsafe.Add(a, uint32(d)+396)) = e7
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = q3
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = q2
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = q1
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = q0
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = hP
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = gS
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gQ = Fn263(m, d+152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eY = Fn269(m, d+360)
	a = m.M
	b = m.StepsLeft
	if gQ == 1114112 {
		goto ca
	}
	if eY == 1114112 {
		e1 = 1
		goto aH
	}
	if gQ == 65534 {
		goto cb
	}
	eZ = gQ
cc:
	if eY == 65534 {
		goto cd
	}
	e0 = eY
ce:
	if eZ == e0 {
		goto b9
	}
	e1 = base.B2i32(e0 < eZ) - base.B2i32(eZ < e0)
aH:
	wt = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if 3 <= uint32(wt) {
		goto cf
	}
cg:
	wv = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if uint32(wv) < 3 {
		dr = d
		ds = e1
		goto s
	}
	ww = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	Fn1062(m, ww)
	a = m.M
	b = m.StepsLeft
	dr = d
	ds = e1
	goto s
aI:
	ws = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, ws)
	a = m.M
	b = m.StepsLeft
	d = c
	eX = qY
	goto Y
a:
	wh = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if 7 <= uint32(wh) {
		goto ch
	}
ci:
	wj = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if 11 <= uint32(wj) {
		goto cj
	}
ck:
	wl = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if 7 <= uint32(wl) {
		goto cl
	}
cm:
	wn = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if 11 <= uint32(wn) {
		goto cn
	}
co:
	wp = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 9 <= uint32(wp) {
		goto cp
	}
cq:
	wr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(wr) <= 8 {
		d = c
		eX = r
		goto Y
	}
	qY = r
	goto aI
c:
	dU = c + 144
	dV = c + 72
	m.StepsLeft = b - 1
	Fn259(m, c+152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn267(m, c+360)
	a = m.M
	b = m.StepsLeft
	mE = 4
	aL = c + 80 | mE
	aM = c + 8 | mE
	mF = dt
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e2 = Fn260(m, c+152)
	a = m.M
	b = m.StepsLeft
	q6 = int64(uint64(e2) >> 32)
	mG = base.I32_wrap_i64(q6)
	if base.B2i32(uint32(mG) < uint32(af))&base.B2i32(144115192370823168 <= uint64(e2)) == 0 {
		goto cr
	}
	by = 8
	mZ = c + by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	uw = base.B2i32(uint32(by) < uint32(bz))
	if uint32(by) < uint32(bz) {
		goto cs
	}
	m0 = 64
ct:
	m1 = *(*int32)(unsafe.Add(a, uint32(mZ+m0)))
	if uint32(by) < uint32(bz) {
		goto cu
	}
	m2 = 8
cv:
	if m1 != m2 {
		goto cw
	}
	m5 = 8
	an = c + m5
	uy = m.G0
	c7 = uy - 16
	m.G0 = c7
	gf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	X = *(*int32)(unsafe.Add(a, uint32(an)+64))
	if uint32(m5) < uint32(X) {
		goto cx
	}
	bA = X
cy:
	if bA == -1 {
		goto aK
	}
	if bA != 0 {
		goto cz
	}
	c8 = 0
cA:
	if c8 == -1 {
		goto aK
	}
	d0 = c8 + 1
	if uint32(d0) < uint32(bA) {
		goto cB
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(an)))
	m6 = 8
	if uint32(X) <= uint32(m6) {
		goto cC
	}
	gg = X
cD:
	if 8 <= uint32(c8) {
		goto cE
	}
	if 9 <= uint32(X) {
		goto cF
	}
Z:
	m.G0 = c7 + 16
	uz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nf = uA
	ng = uz
	nh = aM
cG:
	*(*int64)(unsafe.Add(a, uint32(nf+ng<<3))) = e2 & -4294967296
	gh = nh
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uB = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = uB + 1
	m.StepsLeft = b - 1
	e3 = Fn260(m, c+152)
	a = m.M
	b = m.StepsLeft
	q7 = int64(uint64(e3) >> 32)
	if base.B2i32(q7 == 0) == 0 {
		goto cI
	}
cJ:
	bC = 8
	nj = c + bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	uC = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto cK
	}
	nk = 64
cL:
	nl = *(*int32)(unsafe.Add(a, uint32(nj+nk)))
	if uint32(bC) < uint32(bD) {
		goto cM
	}
	nm = 8
cN:
	if nl != nm {
		goto cO
	}
	np = 8
	ao = c + np
	uE = m.G0
	c9 = uE - 16
	m.G0 = c9
	gi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if uint32(np) < uint32(Y) {
		goto cP
	}
	bE = Y
cQ:
	if bE == -1 {
		goto aL
	}
	if bE != 0 {
		goto cR
	}
	da = 0
cS:
	if da == -1 {
		goto aL
	}
	d4 = da + 1
	if uint32(d4) < uint32(bE) {
		goto cT
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	nq = 8
	if uint32(Y) <= uint32(nq) {
		goto cU
	}
	gj = Y
cV:
	if 8 <= uint32(da) {
		goto cW
	}
	if 9 <= uint32(Y) {
		goto cX
	}
aa:
	m.G0 = c9 + 16
	uF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nz = uG
	nA = uF
	nB = aM
cY:
	*(*int64)(unsafe.Add(a, uint32(nz+nA<<3))) = e3 & -4294967296
	gh = nB
	goto cH
b:
	kJ = 36
	v = k + kJ
	w = h + kJ
	kK = c + 480
	S = c + 476
	kL = c + 272
	T = c + 268
	cJ = y
	cK = z
	cL = ai
	aG = bd
	q = A
	cM = hT
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+348))
	tz = base.B2i32(10 < uint32(bn))
	if 10 < uint32(bn) {
		goto cZ
	}
	kM = 196
c0:
	kN = *(*int32)(unsafe.Add(a, uint32(c+152+kM)))
	if 10 < uint32(bn) {
		goto c1
	}
	kO = 10
c2:
	if kN != kO {
		goto c3
	}
	tB = m.G0
	cN = tB - 16
	m.G0 = cN
	fT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+80))
	if 10 < uint32(U) {
		goto c4
	}
	bo = U
c5:
	if bo == -1 {
		goto aM
	}
	if bo != 0 {
		goto c6
	}
	cO = 0
c7:
	if cO == -1 {
		goto aM
	}
	dI = cO + 1
	if uint32(dI) < uint32(bo) {
		goto c8
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	kR = 10
	if uint32(U) <= uint32(kR) {
		goto c9
	}
	fU = U
da:
	if 10 <= uint32(cO) {
		goto db
	}
	if 11 <= uint32(U) {
		goto dc
	}
ac:
	m.G0 = cN + 16
	tC = *(*int32)(unsafe.Add(a, uint32(c)+272))
	tD = *(*int32)(unsafe.Add(a, uint32(c)+268))
	dM = tC
	k0 = kL
	cP = tD
dd:
	if dM == 0 {
		goto aN
	}
	k1 = dM << 3
	if k1 == 0 {
		goto aN
	}
	base.MemoryCopy(m, cP+8, cP, k1)
aN:
	*(*int32)(unsafe.Add(a, uint32(k0))) = dM + 1
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cP))) = cM
	bq = *(*int32)(unsafe.Add(a, uint32(c)+556))
	tE = base.B2i32(10 < uint32(bq))
	if 10 < uint32(bq) {
		goto de
	}
	k2 = 196
df:
	k3 = *(*int32)(unsafe.Add(a, uint32(c+360+k2)))
	if 10 < uint32(bq) {
		goto dg
	}
	k4 = 10
dh:
	if k3 != k4 {
		goto di
	}
	tG = m.G0
	cQ = tG - 16
	m.G0 = cQ
	fV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	V = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if 10 < uint32(V) {
		goto dj
	}
	br = V
dk:
	if br == -1 {
		goto aO
	}
	if br != 0 {
		goto dl
	}
	cR = 0
dm:
	if cR == -1 {
		goto aO
	}
	dN = cR + 1
	if uint32(dN) < uint32(br) {
		goto dn
	}
	dO = *(*int32)(unsafe.Add(a, uint32(S)))
	k7 = 10
	if uint32(V) <= uint32(k7) {
		goto do
	}
	fW = V
dp:
	if 10 <= uint32(cR) {
		goto dq
	}
	if 11 <= uint32(V) {
		goto dr
	}
ad:
	m.G0 = cQ + 16
	tH = *(*int32)(unsafe.Add(a, uint32(c)+480))
	tI = *(*int32)(unsafe.Add(a, uint32(c)+476))
	dR = tH
	lg = kK
	cS = tI
ds:
	if dR == 0 {
		goto aP
	}
	lh = dR << 3
	if lh == 0 {
		goto aP
	}
	base.MemoryCopy(m, cS+8, cS, lh)
aP:
	li = 1
	*(*int32)(unsafe.Add(a, uint32(lg))) = dR + li
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cS))) = cM
	if aG == li {
		goto c
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aG+(du-2)))))
	tK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(tK+int32(uint32(aY)>>5)&6))))
	E = *(*int32)(unsafe.Add(a, uint32(tJ+(aY&63+tL)<<2)))
	if E&1073741568 == 55552 {
		goto dt
	}
	if E&1073741312 == 55296 {
		goto du
	}
	lj = 0
dv:
	dS = lj | aY
dw:
	if E&1073741823 != 0 {
		goto dx
	}
	o = aY
dy:
	ln = 1
	if cK&ln == 0 {
		goto dz
	}
	if uint32(o) <= 4095 {
		goto dA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)+20))
	tT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ls = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if uint32(o) < uint32(ls) {
		goto dB
	}
	aH = cT - 2
f:
	if uint32(aH) < uint32(cT) {
		goto dC
	}
	lG = w
dD:
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	if lH != 192 {
		al = lH
		goto ae
	}
	cW = *(*int32)(unsafe.Add(a, uint32(v)+20))
	tZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(o) < uint32(lI) {
		goto dE
	}
	aI = cW - 2
g:
	if uint32(aI) < uint32(cW) {
		goto dF
	}
	lW = v
dG:
	t5 = *(*int32)(unsafe.Add(a, uint32(lW)))
	al = t5
ae:
	if base.B2i32(al&2048 == 0)|base.B2i32(uint32(al&255) < 192) != 0 {
		bt = al
		dT = o
		goto aQ
	}
	if al&15 == 9 {
		f9 = al
		ga = 1
		gb = o
		goto aR
	}
	bt = al
	dT = o
aQ:
	if cJ != 1 {
		aZ = cJ
		goto v
	}
	if uint32(q) <= 4095 {
		goto dH
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ud = *(*int32)(unsafe.Add(a, uint32(w)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if uint32(q) < uint32(l5) {
		goto dI
	}
	aJ = cZ - 2
h:
	if uint32(aJ) < uint32(cZ) {
		goto dJ
	}
	mj = w
dK:
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	if mk != 192 {
		aZ = mk
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	uj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(q) < uint32(ml) {
		goto dL
	}
	aK = c2 - 2
i:
	if uint32(aK) < uint32(c2) {
		goto dM
	}
	mz = v
dN:
	up = *(*int32)(unsafe.Add(a, uint32(mz)))
	aZ = up
v:
	mA = 1
	mB = base.B2i32(uint32(aZ&255) < 192)
	mC = aZ & 15
	if base.B2i32(mB == 0)&base.B2i32(mC == 8) != 0 {
		f9 = bt
		ga = mA
		gb = dT
		goto aR
	}
	mD = 10
	if base.B2i32(be == 0)|base.B2i32(uint32(bt&255) < 192)|(aZ&3840|base.B2i32(mC != mD))|(base.B2i32(bt&15 != mD)|mB) != 0 {
		goto c
	}
	f9 = bt
	ga = mA
	gb = dT
aR:
	cJ = f9
	cK = ga
	cL = E
	aG = aG - 1
	q = gb
	cM = dS
	goto ab
aS:
	y = cq
	z = 1
	A = e
	goto b
af:
	if H&1073741823 == 0 {
		goto dO
	}
	if H&65504 != 0 {
		goto dP
	}
	iM = 0
dQ:
	if iM == 0 {
		goto dR
	}
	iO = H & 32767
	if dF == 0 {
		u = cq
		l = iO
		goto q
	}
	cr = iO
aT:
	if uint32(e) <= 4095 {
		goto dS
	}
	aS = h + 36
	cs = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	sr = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	if uint32(e) < uint32(iP) {
		goto dT
	}
	aA = cs - 2
j:
	if uint32(aA) < uint32(cs) {
		goto dU
	}
	i3 = aS
dV:
	sx = *(*int32)(unsafe.Add(a, uint32(i3)))
	fz = sx
dW:
	if fz == 192 {
		goto dX
	}
	aB = fz
dY:
	if uint32(aB&255) < 192 {
		goto dZ
	}
	if aB&2048 == 0 {
		goto d0
	}
	if aB&15 == 9 {
		y = aB
		z = 1
		A = e
		goto b
	}
	u = aB
	l = cr
q:
	if uint32(s) <= 4095 {
		goto d1
	}
	aT = h + 36
	cv = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	sK = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	if uint32(s) < uint32(i8) {
		goto d2
	}
	aC = cv - 2
k:
	if uint32(aC) < uint32(cv) {
		goto d3
	}
	jm = aT
d4:
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	if jn != 192 {
		bj = h
		ak = jn
		goto aU
	}
	aU = k + 36
	cy = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	sQ = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if uint32(s) < uint32(jo) {
		goto d5
	}
	aD = cy - 2
l:
	if uint32(aD) < uint32(cy) {
		goto d6
	}
	jC = aU
d7:
	sW = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = sW
d8:
	bj = k
	ak = jD
aU:
	if uint32(l) <= 4095 {
		goto d9
	}
	aV = h + 36
	cB = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	s4 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	jH = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	if uint32(l) < uint32(jH) {
		goto ea
	}
	aE = cB - 2
m:
	if uint32(aE) < uint32(cB) {
		goto eb
	}
	jV = aV
ec:
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	if jW != 192 {
		bk = h
		R = jW
		goto aV
	}
	aW = k + 36
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	ta = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	if uint32(l) < uint32(jX) {
		goto ed
	}
	aF = cE - 2
n:
	if uint32(aF) < uint32(cE) {
		goto ee
	}
	kb = aW
ef:
	tg = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = tg
eg:
	bk = k
	R = kc
aV:
	if uint32(ak&255) < 192 {
		fN = ak
		goto aW
	}
	bl = ak
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl&255 == 193 {
		goto ei
	}
	kd = 0
	ke = bl & 15
	if ke != 10 {
		goto ej
	}
	if be != 0 {
		i = kd
		goto r
	}
	kg = int32(uint32(bl) >> 13)
	tk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if uint32(tk) <= uint32(kg) {
		goto ek
	}
	tl = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(tl+kg<<2)))
	if 192 <= uint32(fM&255) {
		bl = fM
		goto eh
	}
	fN = fM
aW:
	i = fN & -65536
r:
	if uint32(R&255) < 192 {
		fP = R
		goto aX
	}
	bm = R
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = 193
	if bm&255 == kh {
		n = bm - kh
		goto ag
	}
	ki = bm & 15
	if ki != 10 {
		goto em
	}
	if be != 0 {
		goto ah
	}
	kk = int32(uint32(bm) >> 13)
	tp = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if uint32(tp) <= uint32(kk) {
		goto en
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(tq+kk<<2)))
	if 192 <= uint32(fO&255) {
		bm = fO
		goto el
	}
	fP = fO
aX:
	n = fP & -65536
ag:
	kl = 0
	km = 33554432
	if base.B2i32(n == kl)|base.B2i32(i == kl)|base.B2i32(n == i)|(base.B2i32(uint32(i) < uint32(af))&base.B2i32(uint32(km) < uint32(i))|base.B2i32(uint32(n) < uint32(af))&base.B2i32(uint32(km) < uint32(n))) != 0 {
		goto ah
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I != 0 {
		goto eo
	}
	kF = i
	kG = n
ep:
	if uint32(kF) < uint32(kG) {
		goto eq
	}
	kH = 1
er:
	r = kH
	goto a
es:
	if uint32(fr) < uint32(ft) {
		goto et
	}
	iK = 1
eu:
	r = iK
	goto a
ev:
	sm = m.G0
	Q = sm - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 21531136
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c + 575
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(Q+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(Q) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, Q+16, 21531152)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hF
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hF
	be = D & 4096
	if be != 0 {
		goto ew
	}
	fl = cj
ex:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	rR = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	if rR != 256 {
		goto ev
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	wx = *(*int64)(unsafe.Add(a, uint32(ay)))
	wy = *(*int64)(unsafe.Add(a, uint32(ay)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	hK = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = G
	hL = bb + av
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hL
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = av
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = ah
	hM = 65535
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hM
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = hM
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = hK
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hJ
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hI
	*(*uint8)(unsafe.Add(a, uint32(c)+355)) = uint8(ah)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+354)) = uint8(hN)
	*(*uint8)(unsafe.Add(a, uint32(c)+353)) = uint8(fl)
	hO = int32(uint32(be) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(hO)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = wy
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = wx
	*(*uint8)(unsafe.Add(a, uint32(c)+563)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+562)) = uint8(hN)
	*(*uint8)(unsafe.Add(a, uint32(c)+561)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = hI
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = hJ
	wz = *(*int64)(unsafe.Add(a, uint32(ay)))
	wA = *(*int64)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = G
	hP = au + bc<<1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = hP
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 281470681808895
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = hK
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = wA
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = wz
	if bd == ah {
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(bd+du-1))))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(hR+int32(uint32(N)>>5)&6))))
	ai = *(*int32)(unsafe.Add(a, uint32(hQ+(N&63+rS)<<2)))
	if ai&1073741568 == 55552 {
		goto ey
	}
	if ai&1073741312 == 55296 {
		goto ez
	}
	hS = 0
eA:
	hT = hS | N
eB:
	hU = c + 556
	if bb == 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = av + 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(hR+int32(uint32(dx)>>5)&6))))
	aj = *(*int32)(unsafe.Add(a, uint32(hQ+(dx&63+rT)<<2)))
	if aj&1073741568 == 55552 {
		goto eD
	}
	if aj&1073741312 == 55296 {
		goto eE
	}
	hV = 0
eF:
	dy = hV | dx
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = dy
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fm
	if bc == 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = au + 2
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if uint32((ck - -8192)&65535) <= 63487 {
		goto eI
	}
	cl = c + 448
	hW = ck & 65535
	if 56319 < uint32(hW) {
		goto ai
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cl)))
	rY = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if fn == rY {
		goto ai
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	if hX&64512 != 56320 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fn + 2
	rZ = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	hY = hW<<10 + hX - 56613888
	m.StepsLeft = b - 1
	r0 = Fn256(m, rZ, hY)
	a = m.M
	b = m.StepsLeft
	h0 = hY
	h1 = r0
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(c))) = h0
	r5 = *(*int32)(unsafe.Add(a, uint32(c)))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = r5
	H = r6
eK:
	if dz == 1114112 {
		goto eL
	}
	if H&1073741312 == 55296 {
		goto eM
	}
	h2 = 0
eN:
	if H&1073741568 == 55552 {
		goto eO
	}
	cm = h2 | dz
eP:
	h3 = c + 480
	O = c + 476
	bf = *(*int32)(unsafe.Add(a, uint32(c)+556))
	r7 = base.B2i32(10 < uint32(bf))
	if 10 < uint32(bf) {
		goto eQ
	}
	h4 = 196
eR:
	h5 = *(*int32)(unsafe.Add(a, uint32(c+360+h4)))
	if 10 < uint32(bf) {
		goto eS
	}
	h6 = 10
eT:
	if h5 != h6 {
		goto eU
	}
	r9 = m.G0
	cn = r9 - 16
	m.G0 = cn
	fo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+80))
	if 10 < uint32(P) {
		goto eV
	}
	bg = P
eW:
	if bg == -1 {
		goto aY
	}
	if bg != 0 {
		goto eX
	}
	co = 0
eY:
	if co == -1 {
		goto aY
	}
	dA = co + 1
	if uint32(dA) < uint32(bg) {
		goto eZ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	h9 = 10
	if uint32(P) <= uint32(h9) {
		goto e0
	}
	fp = P
e1:
	if 10 <= uint32(co) {
		goto e2
	}
	if 11 <= uint32(P) {
		goto e3
	}
aj:
	m.G0 = cn + 16
	sa = *(*int32)(unsafe.Add(a, uint32(c)+480))
	sb = *(*int32)(unsafe.Add(a, uint32(c)+476))
	ij = h3
	dE = sa
	cp = sb
e4:
	if dE == 0 {
		goto aZ
	}
	ik = dE << 3
	if ik == 0 {
		goto aZ
	}
	base.MemoryCopy(m, cp+8, cp, ik)
aZ:
	il = 1
	*(*int32)(unsafe.Add(a, uint32(ij))) = dE + il
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(cp))) = cm
	if ai&1073741823 != 0 {
		goto e5
	}
	ip = N
e6:
	dF = il
	e = ip
	cq = 1
e7:
	if aj&1073741823 == 0 {
		goto e8
	}
	if aj&65504 != 0 {
		goto e9
	}
	iq = 0
fa:
	if iq == 0 {
		goto fb
	}
	s = aj & 32767
	goto af
ew:
	rP = *(*int32)(unsafe.Add(a, uint32(l0)))
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(rP)+16)))
	fl = rQ
	goto ex
ey:
	hT = N | -16777216
	goto eB
ez:
	hS = ai << 24
	goto eA
eC:
	y = 1
	z = 0
	A = N
	goto b
eD:
	dy = dx | -16777216
	goto eG
eE:
	hV = aj << 24
	goto eF
eH:
	y = fm
	z = 0
	A = N
	goto b
eI:
	rU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	rV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(rV+int32(uint32(ck)>>5)&2046))))
	rX = *(*int32)(unsafe.Add(a, uint32(rU+(rW+ck&63)<<2)))
	dz = ck
	H = rX
	goto eK
ai:
	hZ = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(r1)+2046)))
	r3 = *(*int32)(unsafe.Add(a, uint32(hZ)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(r2<<2+r3+244)))
	h0 = 65533
	h1 = r4
	goto eJ
eL:
	y = fm
	z = 0
	A = N
	goto b
eM:
	h2 = H << 24
	goto eN
eO:
	cm = dz | -16777216
	goto eP
eQ:
	h4 = 120
	goto eR
eS:
	h6 = bf
	goto eT
eU:
	if 10 < uint32(bf) {
		goto fc
	}
	h7 = hU
fd:
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if 10 < uint32(bf) {
		goto fe
	}
	h8 = O
ff:
	ij = h7
	dE = h5
	cp = h8
	goto e4
fc:
	h7 = h3
	goto fd
fe:
	h8 = r8
	goto ff
w:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = dA
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	goto aj
a0:
	ii = P << 3
	if ii == 0 {
		dD = dC
		goto w
	}
	base.MemoryCopy(m, dC, O, ii)
	dD = dC
	goto w
e3:
	ig = fo << 3
	if ig != 0 {
		goto fg
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = fo
	ih = fp << 3
	if base.B2i32(536870911 < uint32(P))|base.B2i32(2147483645 <= uint32(ih)) == 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = ih
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, cn+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	bg = fo
	goto eW
eX:
	co = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bg)) % 32))
	goto eY
e0:
	fp = h9
	goto e1
e2:
	if P == dA {
		goto aj
	}
	if 536870910 < uint32(co) {
		goto ak
	}
	bh = dA << 3
	if 2147483644 < uint32(bh) {
		goto ak
	}
	if uint32(P) < 11 {
		goto fj
	}
	if 536870911 < uint32(P) {
		goto ak
	}
	if uint32(fp<<3) < 2147483645 {
		goto fk
	}
ak:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn193(m, 4, bh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	m.StepsLeft = b - 1
	ie = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ie != 0 {
		dC = ie
		goto a0
	}
	goto x
fk:
	if bh == 0 {
		goto fm
	}
	m.StepsLeft = b - 1
	id = Fn1064(m, dB, bh)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		goto x
	}
	dD = id
	goto w
fj:
	if bh == 0 {
		goto fl
	}
	m.StepsLeft = b - 1
	ia = Fn1061(m, bh)
	a = m.M
	b = m.StepsLeft
	if ia == 0 {
		goto x
	}
	dC = ia
	goto a0
fm:
	ib = 0
	m.StepsLeft = b - 1
	ic = Fn10868(m, 4, ib)
	a = m.M
	b = m.StepsLeft
	if ic == ib {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, dB)
	a = m.M
	b = m.StepsLeft
	dD = ic
	goto w
fg:
	base.MemoryCopy(m, O, dB, ig)
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn1062(m, dB)
	a = m.M
	b = m.StepsLeft
	goto aj
e5:
	if ai&65504 != 0 {
		goto fn
	}
	im = 0
fo:
	if im == 0 {
		goto fp
	}
	ip = ai & 32767
	goto e6
fn:
	im = ai & 1073676288
	goto fo
fp:
	in = 1
	io = 0
	if ai == in {
		dF = io
		e = N
		cq = 194
		goto e7
	}
	y = in
	z = io
	A = N
	goto b
e8:
	s = dy & 16777215
	goto af
fq:
	ir = dy & 16777215
	if H != 1 {
		s = ir
		goto af
	}
	is = 44032
	fq = ir - is
	it = 588
	fr = base.I32_div_u_s(fq, it)
	fs = cm&16777215 - is
	ft = base.I32_div_u_s(fs, it)
	if fr != ft {
		goto es
	}
	iu = 588
	iv = 65535
	iw = 28
	ix = base.I32_div_u_s((fq-fr*iu)&iv, iw)
	iy = base.I32_div_u_s((fs-ft*iu)&iv, iw)
	if ix == iy {
		goto fr
	}
	if uint32(ix) < uint32(iy) {
		goto fs
	}
	iB = 1
ft:
	r = iB
	goto a
e9:
	iq = aj & 1073676288
	goto fa
fb:
	if aj == 1 {
		goto fq
	}
	goto aS
fu:
	if uint32(fv) < uint32(fu) {
		goto fv
	}
	iC = 1
fw:
	r = iC
	goto a
fr:
	iz = 28
	fu = base.I32_rem_u_s(fs, iz)
	iA = 0
	fv = base.I32_rem_u_s(fq, iz)
	if base.B2i32(fu == iA)|base.B2i32(fv == iA) != 0 {
		goto c
	}
	if fv != fu {
		goto fu
	}
	goto c
fs:
	iB = -1
	goto ft
fv:
	iC = -1
	goto fw
bV:
	sf = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = int32(uint32(iH) >> 1)
	*(*int32)(unsafe.Add(a, uint32(aR))) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+8)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+9)))
	m.StepsLeft = b - 1
	Fn535(m, aR, 25335236, sg, sh, si)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	iK = -1
	goto eu
dO:
	iL = cm & 16777215
	if dF != 0 {
		cr = iL
		goto aT
	}
	u = cq
	l = iL
	goto q
dP:
	iM = H & 1073676288
	goto dQ
dR:
	if H != 1 {
		goto aS
	}
	iN = cm & 16777215
	if dF == 0 {
		u = cq
		l = iN
		goto q
	}
	cr = iN
	goto aT
dS:
	sn = *(*int32)(unsafe.Add(a, uint32(h)+52))
	so = *(*int32)(unsafe.Add(a, uint32(h)+40))
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(so+int32(uint32(e)>>5)&1022))))
	sq = *(*int32)(unsafe.Add(a, uint32(sn+(sp+e&63)<<2)))
	fz = sq
	goto dW
a1:
	aA = i2 + e&15
	goto j
fx:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+44)))
	if ss != 0 {
		goto fy
	}
	iQ = 1020
fz:
	iR = iQ + int32(uint32(e)>>14)
	ct = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32(ct) <= uint32(iR) {
		aA = cs - 1
		goto j
	}
	iS = 1
	iT = cs - iS
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(cu+iR<<(uint(iS)%32)))))
	iU = st + int32(uint32(e)>>9)&31
	if uint32(ct) <= uint32(iU) {
		aA = iT
		goto j
	}
	fw = int32(uint32(e) >> 4)
	iV = fw & 31
	iW = int32(*(*int16)(unsafe.Add(a, uint32(cu+iU<<1))))
	iX = iW & 65535
	if 0 <= iW {
		goto fA
	}
	iZ = cs - 1
	fx = iX&32767 + (fw&24 | int32(uint32(iV)>>3))
	if uint32(ct) <= uint32(fx) {
		aA = iZ
		goto j
	}
	i0 = fw & 7
	i1 = i0 + fx + 1
	if uint32(ct) <= uint32(i1) {
		aA = iZ
		goto j
	}
	fy = 1
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(cu+i1<<(uint(fy)%32)))))
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(cu+fx<<(uint(fy)%32)))))
	i2 = sv | sw<<(uint(i0<<(uint(fy)%32)+2)%32)&196608
	goto a1
fy:
	if uint32(iP) < 4097 {
		goto fx
	}
	iQ = 64
	goto fz
fA:
	iY = iX + iV
	if uint32(ct) <= uint32(iY) {
		aA = iT
		goto j
	}
	su = int32(*(*uint16)(unsafe.Add(a, uint32(cu+iY<<1))))
	i2 = su
	goto a1
dU:
	i3 = sr + aA<<2
	goto dV
dX:
	if uint32(e) <= 4095 {
		goto fB
	}
	m.StepsLeft = b - 1
	sC = Fn256(m, k+36, e)
	a = m.M
	b = m.StepsLeft
	i4 = sC
fC:
	aB = i4
	goto dY
fB:
	sy = *(*int32)(unsafe.Add(a, uint32(k)+52))
	sz = *(*int32)(unsafe.Add(a, uint32(k)+40))
	sA = int32(*(*uint16)(unsafe.Add(a, uint32(sz+int32(uint32(e)>>5)&134217726))))
	sB = *(*int32)(unsafe.Add(a, uint32(sy+(sA+e&63)<<2)))
	i4 = sB
	goto fC
dZ:
	u = aB
	l = cr
	goto q
d0:
	u = aB
	l = cr
	goto q
d1:
	sD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	i5 = s & 63
	i6 = int32(uint32(s)>>6) << 1
	sE = *(*int32)(unsafe.Add(a, uint32(h)+40))
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(i6+sE))))
	i7 = *(*int32)(unsafe.Add(a, uint32(sD+(i5+sF)<<2)))
	if i7 != 192 {
		bj = h
		ak = i7
		goto aU
	}
	sG = *(*int32)(unsafe.Add(a, uint32(k)+52))
	sH = *(*int32)(unsafe.Add(a, uint32(k)+40))
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(sH+i6))))
	sJ = *(*int32)(unsafe.Add(a, uint32(sG+(i5+sI)<<2)))
	jD = sJ
	goto d8
a2:
	aC = jl + s&15
	goto k
fD:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+44)))
	if sL != 0 {
		goto fE
	}
	i9 = 1020
fF:
	ja = i9 + int32(uint32(s)>>14)
	cw = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(cw) <= uint32(ja) {
		aC = cv - 1
		goto k
	}
	jb = 1
	jc = cv - jb
	cx = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(cx+ja<<(uint(jb)%32)))))
	jd = sM + int32(uint32(s)>>9)&31
	if uint32(cw) <= uint32(jd) {
		aC = jc
		goto k
	}
	fA = int32(uint32(s) >> 4)
	je = fA & 31
	jf = int32(*(*int16)(unsafe.Add(a, uint32(cx+jd<<1))))
	jg = jf & 65535
	if 0 <= jf {
		goto fG
	}
	ji = cv - 1
	fB = jg&32767 + (fA&24 | int32(uint32(je)>>3))
	if uint32(cw) <= uint32(fB) {
		aC = ji
		goto k
	}
	jj = fA & 7
	jk = jj + fB + 1
	if uint32(cw) <= uint32(jk) {
		aC = ji
		goto k
	}
	fC = 1
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(cx+jk<<(uint(fC)%32)))))
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(cx+fB<<(uint(fC)%32)))))
	jl = sO | sP<<(uint(jj<<(uint(fC)%32)+2)%32)&196608
	goto a2
fE:
	if uint32(i8) < 4097 {
		goto fD
	}
	i9 = 64
	goto fF
fG:
	jh = jg + je
	if uint32(cw) <= uint32(jh) {
		aC = jc
		goto k
	}
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(cx+jh<<1))))
	jl = sN
	goto a2
d3:
	jm = sK + aC<<2
	goto d4
a3:
	aD = jB + s&15
	goto l
fH:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+44)))
	if sR != 0 {
		goto fI
	}
	jp = 1020
fJ:
	jq = jp + int32(uint32(s)>>14)
	cz = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(cz) <= uint32(jq) {
		aD = cy - 1
		goto l
	}
	jr = 1
	js = cy - jr
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(cA+jq<<(uint(jr)%32)))))
	jt = sS + int32(uint32(s)>>9)&31
	if uint32(cz) <= uint32(jt) {
		aD = js
		goto l
	}
	fD = int32(uint32(s) >> 4)
	ju = fD & 31
	jv = int32(*(*int16)(unsafe.Add(a, uint32(cA+jt<<1))))
	jw = jv & 65535
	if 0 <= jv {
		goto fK
	}
	jy = cy - 1
	fE = jw&32767 + (fD&24 | int32(uint32(ju)>>3))
	if uint32(cz) <= uint32(fE) {
		aD = jy
		goto l
	}
	jz = fD & 7
	jA = jz + fE + 1
	if uint32(cz) <= uint32(jA) {
		aD = jy
		goto l
	}
	fF = 1
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(cA+jA<<(uint(fF)%32)))))
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(cA+fE<<(uint(fF)%32)))))
	jB = sU | sV<<(uint(jz<<(uint(fF)%32)+2)%32)&196608
	goto a3
fI:
	if uint32(jo) < 4097 {
		goto fH
	}
	jp = 64
	goto fJ
fK:
	jx = jw + ju
	if uint32(cz) <= uint32(jx) {
		aD = js
		goto l
	}
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(cA+jx<<1))))
	jB = sT
	goto a3
d6:
	jC = sQ + aD<<2
	goto d7
d9:
	sX = *(*int32)(unsafe.Add(a, uint32(h)+52))
	jE = l & 63
	jF = int32(uint32(l)>>6) << 1
	sY = *(*int32)(unsafe.Add(a, uint32(h)+40))
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(jF+sY))))
	jG = *(*int32)(unsafe.Add(a, uint32(sX+(jE+sZ)<<2)))
	if jG != 192 {
		bk = h
		R = jG
		goto aV
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	s1 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(s1+jF))))
	s3 = *(*int32)(unsafe.Add(a, uint32(s0+(jE+s2)<<2)))
	kc = s3
	goto eg
a4:
	aE = jU + l&15
	goto m
fL:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+44)))
	if s5 != 0 {
		goto fM
	}
	jI = 1020
fN:
	jJ = jI + int32(uint32(l)>>14)
	cC = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(cC) <= uint32(jJ) {
		aE = cB - 1
		goto m
	}
	jK = 1
	jL = cB - jK
	cD = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(cD+jJ<<(uint(jK)%32)))))
	jM = s6 + int32(uint32(l)>>9)&31
	if uint32(cC) <= uint32(jM) {
		aE = jL
		goto m
	}
	fG = int32(uint32(l) >> 4)
	jN = fG & 31
	jO = int32(*(*int16)(unsafe.Add(a, uint32(cD+jM<<1))))
	jP = jO & 65535
	if 0 <= jO {
		goto fO
	}
	jR = cB - 1
	fH = jP&32767 + (fG&24 | int32(uint32(jN)>>3))
	if uint32(cC) <= uint32(fH) {
		aE = jR
		goto m
	}
	jS = fG & 7
	jT = jS + fH + 1
	if uint32(cC) <= uint32(jT) {
		aE = jR
		goto m
	}
	fI = 1
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(cD+jT<<(uint(fI)%32)))))
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(cD+fH<<(uint(fI)%32)))))
	jU = s8 | s9<<(uint(jS<<(uint(fI)%32)+2)%32)&196608
	goto a4
fM:
	if uint32(jH) < 4097 {
		goto fL
	}
	jI = 64
	goto fN
fO:
	jQ = jP + jN
	if uint32(cC) <= uint32(jQ) {
		aE = jL
		goto m
	}
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(cD+jQ<<1))))
	jU = s7
	goto a4
eb:
	jV = s4 + aE<<2
	goto ec
a5:
	aF = ka + l&15
	goto n
fP:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+44)))
	if tb != 0 {
		goto fQ
	}
	jY = 1020
fR:
	jZ = jY + int32(uint32(l)>>14)
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if uint32(cF) <= uint32(jZ) {
		aF = cE - 1
		goto n
	}
	j0 = 1
	j1 = cE - j0
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(cG+jZ<<(uint(j0)%32)))))
	j2 = tc + int32(uint32(l)>>9)&31
	if uint32(cF) <= uint32(j2) {
		aF = j1
		goto n
	}
	fJ = int32(uint32(l) >> 4)
	j3 = fJ & 31
	j4 = int32(*(*int16)(unsafe.Add(a, uint32(cG+j2<<1))))
	j5 = j4 & 65535
	if 0 <= j4 {
		goto fS
	}
	j7 = cE - 1
	fK = j5&32767 + (fJ&24 | int32(uint32(j3)>>3))
	if uint32(cF) <= uint32(fK) {
		aF = j7
		goto n
	}
	j8 = fJ & 7
	j9 = j8 + fK + 1
	if uint32(cF) <= uint32(j9) {
		aF = j7
		goto n
	}
	fL = 1
	te = int32(*(*uint16)(unsafe.Add(a, uint32(cG+j9<<(uint(fL)%32)))))
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(cG+fK<<(uint(fL)%32)))))
	ka = te | tf<<(uint(j8<<(uint(fL)%32)+2)%32)&196608
	goto a5
fQ:
	if uint32(jX) < 4097 {
		goto fP
	}
	jY = 64
	goto fR
fS:
	j6 = j5 + j3
	if uint32(cF) <= uint32(j6) {
		aF = j1
		goto n
	}
	td = int32(*(*uint16)(unsafe.Add(a, uint32(cG+j6<<1))))
	ka = td
	goto a5
ee:
	kb = ta + aF<<2
	goto ef
ei:
	i = bl - 193
	goto r
ej:
	if ke != 6 {
		i = kd
		goto r
	}
	kf = int32(uint32(bl) >> 13)
	th = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if uint32(th) <= uint32(kf) {
		i = -196608
		goto r
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bj)))
	tj = *(*int32)(unsafe.Add(a, uint32(ti+kf<<3)+4))
	i = tj
	goto r
ek:
	fN = -195323
	goto aW
ah:
	aX = 1
	dH = ak & 15
	if base.B2i32(dH != 8)|base.B2i32(uint32(ak&255) < 192) == 0 {
		goto fT
	}
	fS = R & 15
	if base.B2i32(fS != 8)|base.B2i32(uint32(R&255) < 192) == 0 {
		goto fU
	}
	if base.B2i32(be == 0)|base.B2i32(uint32(u&255) < 192)|base.B2i32(u&15 != 10) != 0 {
		goto c
	}
	if 192 <= uint32(ak&255) {
		goto fV
	}
	if uint32(R&255) < 192 {
		goto c
	}
	if fS == 10 {
		y = u
		z = aX
		A = e
		goto b
	}
	goto c
em:
	if ki != 6 {
		goto ah
	}
	kj = int32(uint32(bm) >> 13)
	tm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if uint32(tm) <= uint32(kj) {
		n = -196608
		goto ag
	}
	tn = *(*int32)(unsafe.Add(a, uint32(bk)))
	to = *(*int32)(unsafe.Add(a, uint32(tn+kj<<3)+4))
	n = to
	goto ag
en:
	fP = -195323
	goto aX
eo:
	kn = int32(uint32(i) >> 24)
	tr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(tr) <= uint32(kn) {
		cH = i
		goto y
	}
	ts = *(*int32)(unsafe.Add(a, uint32(I)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ts+kn))))
	kp = 0
	if base.B2i32(ko == kp)&base.B2i32(2 <= uint32(i)) == kp {
		goto fW
	}
	tt = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(tt) <= uint32(i) {
		cH = i
		goto y
	}
	kq = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if kq == 0 {
		cH = i
		goto y
	}
	tu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fQ = tu
	kr = kq << 2
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if uint32(ks) <= uint32(i|65535) {
		goto fY
	}
	cH = ks<<24 + i
y:
	kv = cH
fZ:
	kw = int32(uint32(n) >> 24)
	tv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(tv) <= uint32(kw) {
		cI = n
		goto z
	}
	tw = *(*int32)(unsafe.Add(a, uint32(I)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(tw+kw))))
	ky = 0
	if base.B2i32(kx == ky)&base.B2i32(2 <= uint32(n)) == ky {
		goto f0
	}
	tx = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(tx) <= uint32(n) {
		cI = n
		goto z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if kz == 0 {
		cI = n
		goto z
	}
	ty = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fR = ty
	kA = kz << 2
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = *(*int32)(unsafe.Add(a, uint32(fR)))
	if uint32(kB) <= uint32(n|65535) {
		goto f2
	}
	cI = kB<<24 + n
z:
	kE = cI
f3:
	kF = kv
	kG = kE
	goto ep
fW:
	kv = i&16777215 | ko<<24
	goto fZ
fY:
	kt = 4
	ku = kr - kt
	if ku != 0 {
		fQ = fQ + kt
		kr = ku
		goto fX
	}
	cH = i
	goto y
f0:
	kE = n&16777215 | kx<<24
	goto f3
f2:
	kC = 4
	kD = kA - kC
	if kD != 0 {
		fR = fR + kC
		kA = kD
		goto f1
	}
	cI = n
	goto z
eq:
	kH = -1
	goto er
fT:
	y = u
	z = aX
	A = e
	goto b
fU:
	y = u
	z = aX
	A = e
	goto b
f4:
	if uint32(R&255) <= 191 {
		goto f5
	}
	kI = base.B2i32(fS == 10)
	if kI&base.B2i32(R&3840 == 0) != 0 {
		goto f6
	}
	if base.B2i32(dH == 10)^kI != 0 {
		y = u
		z = aX
		A = e
		goto b
	}
	goto c
fV:
	if ak&3840|base.B2i32(dH != 10) != 0 {
		goto f4
	}
	y = u
	z = aX
	A = e
	goto b
f5:
	if dH == 10 {
		y = u
		z = aX
		A = e
		goto b
	}
	goto c
f6:
	y = u
	z = aX
	A = e
	goto b
cZ:
	kM = 120
	goto c0
c1:
	kO = bn
	goto c2
c3:
	if 10 < uint32(bn) {
		goto f7
	}
	kP = c + 348
f8:
	tA = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if 10 < uint32(bn) {
		goto f9
	}
	kQ = T
ga:
	dM = kN
	k0 = kP
	cP = kQ
	goto dd
f7:
	kP = kL
	goto f8
f9:
	kQ = tA
	goto ga
A:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = dI
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(T))) = dL
	goto ac
a6:
	kZ = U << 3
	if kZ == 0 {
		dL = dK
		goto A
	}
	base.MemoryCopy(m, dK, T, kZ)
	dL = dK
	goto A
dc:
	kX = fT << 3
	if kX != 0 {
		goto gb
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = fT
	kY = fU << 3
	if base.B2i32(536870911 < uint32(U))|base.B2i32(2147483645 <= uint32(kY)) == 0 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = kY
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, cN+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	bo = fT
	goto c5
c6:
	cO = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bo)) % 32))
	goto c7
c9:
	fU = kR
	goto da
db:
	if U == dI {
		goto ac
	}
	if 536870910 < uint32(cO) {
		goto al
	}
	bp = dI << 3
	if 2147483644 < uint32(bp) {
		goto al
	}
	if uint32(U) < 11 {
		goto ge
	}
	if 536870911 < uint32(U) {
		goto al
	}
	if uint32(fU<<3) < 2147483645 {
		goto gf
	}
al:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn193(m, 4, bp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	m.StepsLeft = b - 1
	kW = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		dK = kW
		goto a6
	}
	goto B
gf:
	if bp == 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	kV = Fn1064(m, dJ, bp)
	a = m.M
	b = m.StepsLeft
	if kV == 0 {
		goto B
	}
	dL = kV
	goto A
ge:
	if bp == 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	kS = Fn1061(m, bp)
	a = m.M
	b = m.StepsLeft
	if kS == 0 {
		goto B
	}
	dK = kS
	goto a6
gh:
	kT = 0
	m.StepsLeft = b - 1
	kU = Fn10868(m, 4, kT)
	a = m.M
	b = m.StepsLeft
	if kU == kT {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	dL = kU
	goto A
gb:
	base.MemoryCopy(m, T, dJ, kX)
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto ac
de:
	k2 = 120
	goto df
dg:
	k4 = bq
	goto dh
di:
	if 10 < uint32(bq) {
		goto gi
	}
	k5 = hU
gj:
	tF = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if 10 < uint32(bq) {
		goto gk
	}
	k6 = S
gl:
	dR = k3
	lg = k5
	cS = k6
	goto ds
gi:
	k5 = kK
	goto gj
gk:
	k6 = tF
	goto gl
C:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = dN
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	goto ad
a7:
	lf = V << 3
	if lf == 0 {
		dQ = dP
		goto C
	}
	base.MemoryCopy(m, dP, S, lf)
	dQ = dP
	goto C
dr:
	ld = fV << 3
	if ld != 0 {
		goto gm
	}
gn:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = fV
	le = fW << 3
	if base.B2i32(536870911 < uint32(V))|base.B2i32(2147483645 <= uint32(le)) == 0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = le
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, cQ+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	br = fV
	goto dk
dl:
	cR = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(br)) % 32))
	goto dm
do:
	fW = k7
	goto dp
dq:
	if V == dN {
		goto ad
	}
	if 536870910 < uint32(cR) {
		goto am
	}
	bs = dN << 3
	if 2147483644 < uint32(bs) {
		goto am
	}
	if uint32(V) < 11 {
		goto gq
	}
	if 536870911 < uint32(V) {
		goto am
	}
	if uint32(fW<<3) < 2147483645 {
		goto gr
	}
am:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn193(m, 4, bs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	m.StepsLeft = b - 1
	lc = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if lc != 0 {
		dP = lc
		goto a7
	}
	goto D
gr:
	if bs == 0 {
		goto gt
	}
	m.StepsLeft = b - 1
	lb = Fn1064(m, dO, bs)
	a = m.M
	b = m.StepsLeft
	if lb == 0 {
		goto D
	}
	dQ = lb
	goto C
gq:
	if bs == 0 {
		goto gs
	}
	m.StepsLeft = b - 1
	k8 = Fn1061(m, bs)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		goto D
	}
	dP = k8
	goto a7
gt:
	k9 = 0
	m.StepsLeft = b - 1
	la = Fn10868(m, 4, k9)
	a = m.M
	b = m.StepsLeft
	if la == k9 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	dQ = la
	goto C
gm:
	base.MemoryCopy(m, S, dO, ld)
	goto gn
gp:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	goto ad
dt:
	dS = aY | -16777216
	goto dw
du:
	lj = E << 24
	goto dv
dx:
	if E&65504 != 0 {
		goto gu
	}
	lk = 0
gv:
	if lk == 0 {
		goto gw
	}
	o = E & 32767
	goto dy
gu:
	lk = E & 1073676288
	goto gv
gw:
	ll = base.B2i32(E == 1)
	if cK&ll != 0 {
		bt = -195323
		dT = aY
		goto aQ
	}
	if E == 1 {
		goto gx
	}
	lm = 1
gy:
	cJ = lm
	cK = ll
	cL = E
	aG = aG - 1
	q = aY
	cM = dS
	goto ab
gx:
	lm = -195323
	goto gy
dz:
	lo = 1
	cJ = ln
	cK = lo
	cL = E
	aG = aG - lo
	q = o
	cM = dS
	goto ab
dA:
	tM = *(*int32)(unsafe.Add(a, uint32(h)+52))
	lp = o & 63
	lq = int32(uint32(o)>>6) << 1
	tN = *(*int32)(unsafe.Add(a, uint32(h)+40))
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(lq+tN))))
	lr = *(*int32)(unsafe.Add(a, uint32(tM+(lp+tO)<<2)))
	if lr != 192 {
		al = lr
		goto ae
	}
	tP = *(*int32)(unsafe.Add(a, uint32(k)+52))
	tQ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(tQ+lq))))
	tS = *(*int32)(unsafe.Add(a, uint32(tP+(lp+tR)<<2)))
	al = tS
	goto ae
a8:
	aH = lF + o&15
	goto f
gz:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	if tU != 0 {
		goto gA
	}
	lt = 1020
gB:
	lu = lt + int32(uint32(o)>>14)
	cU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(cU) <= uint32(lu) {
		aH = cT - 1
		goto f
	}
	lv = 1
	lw = cT - lv
	cV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(cV+lu<<(uint(lv)%32)))))
	lx = tV + int32(uint32(o)>>9)&31
	if uint32(cU) <= uint32(lx) {
		aH = lw
		goto f
	}
	fX = int32(uint32(o) >> 4)
	ly = fX & 31
	lz = int32(*(*int16)(unsafe.Add(a, uint32(cV+lx<<1))))
	lA = lz & 65535
	if 0 <= lz {
		goto gC
	}
	lC = cT - 1
	fY = lA&32767 + (fX&24 | int32(uint32(ly)>>3))
	if uint32(cU) <= uint32(fY) {
		aH = lC
		goto f
	}
	lD = fX & 7
	lE = lD + fY + 1
	if uint32(cU) <= uint32(lE) {
		aH = lC
		goto f
	}
	fZ = 1
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(cV+lE<<(uint(fZ)%32)))))
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(cV+fY<<(uint(fZ)%32)))))
	lF = tX | tY<<(uint(lD<<(uint(fZ)%32)+2)%32)&196608
	goto a8
gA:
	if uint32(ls) < 4097 {
		goto gz
	}
	lt = 64
	goto gB
gC:
	lB = lA + ly
	if uint32(cU) <= uint32(lB) {
		aH = lw
		goto f
	}
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(cV+lB<<1))))
	lF = tW
	goto a8
dC:
	lG = tT + aH<<2
	goto dD
a9:
	aI = lV + o&15
	goto g
gD:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+44)))
	if t0 != 0 {
		goto gE
	}
	lJ = 1020
gF:
	lK = lJ + int32(uint32(o)>>14)
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(cX) <= uint32(lK) {
		aI = cW - 1
		goto g
	}
	lL = 1
	lM = cW - lL
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+lK<<(uint(lL)%32)))))
	lN = t1 + int32(uint32(o)>>9)&31
	if uint32(cX) <= uint32(lN) {
		aI = lM
		goto g
	}
	f0 = int32(uint32(o) >> 4)
	lO = f0 & 31
	lP = int32(*(*int16)(unsafe.Add(a, uint32(cY+lN<<1))))
	lQ = lP & 65535
	if 0 <= lP {
		goto gG
	}
	lS = cW - 1
	f1 = lQ&32767 + (f0&24 | int32(uint32(lO)>>3))
	if uint32(cX) <= uint32(f1) {
		aI = lS
		goto g
	}
	lT = f0 & 7
	lU = lT + f1 + 1
	if uint32(cX) <= uint32(lU) {
		aI = lS
		goto g
	}
	f2 = 1
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+lU<<(uint(f2)%32)))))
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+f1<<(uint(f2)%32)))))
	lV = t3 | t4<<(uint(lT<<(uint(f2)%32)+2)%32)&196608
	goto a9
gE:
	if uint32(lI) < 4097 {
		goto gD
	}
	lJ = 64
	goto gF
gG:
	lR = lQ + lO
	if uint32(cX) <= uint32(lR) {
		aI = lM
		goto g
	}
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+lR<<1))))
	lV = t2
	goto a9
dF:
	lW = tZ + aI<<2
	goto dG
dH:
	t6 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	lX = q & 63
	lY = int32(uint32(q)>>6) << 1
	t7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(lY+t7))))
	lZ = *(*int32)(unsafe.Add(a, uint32(t6+(lX+t8)<<2)))
	if lZ != 192 {
		aZ = lZ
		goto v
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	ua = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(ua+lY))))
	uc = *(*int32)(unsafe.Add(a, uint32(t9+(lX+ub)<<2)))
	aZ = uc
	goto v
ba:
	aJ = mi + q&15
	goto h
gH:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	if ue != 0 {
		goto gI
	}
	l6 = 1020
gJ:
	l7 = l6 + int32(uint32(q)>>14)
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(c0) <= uint32(l7) {
		aJ = cZ - 1
		goto h
	}
	l8 = 1
	l9 = cZ - l8
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(c1+l7<<(uint(l8)%32)))))
	ma = uf + int32(uint32(q)>>9)&31
	if uint32(c0) <= uint32(ma) {
		aJ = l9
		goto h
	}
	f3 = int32(uint32(q) >> 4)
	mb = f3 & 31
	mc = int32(*(*int16)(unsafe.Add(a, uint32(c1+ma<<1))))
	md = mc & 65535
	if 0 <= mc {
		goto gK
	}
	mf = cZ - 1
	f4 = md&32767 + (f3&24 | int32(uint32(mb)>>3))
	if uint32(c0) <= uint32(f4) {
		aJ = mf
		goto h
	}
	mg = f3 & 7
	mh = mg + f4 + 1
	if uint32(c0) <= uint32(mh) {
		aJ = mf
		goto h
	}
	f5 = 1
	uh = int32(*(*uint16)(unsafe.Add(a, uint32(c1+mh<<(uint(f5)%32)))))
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(c1+f4<<(uint(f5)%32)))))
	mi = uh | ui<<(uint(mg<<(uint(f5)%32)+2)%32)&196608
	goto ba
gI:
	if uint32(l5) < 4097 {
		goto gH
	}
	l6 = 64
	goto gJ
gK:
	me = md + mb
	if uint32(c0) <= uint32(me) {
		aJ = l9
		goto h
	}
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(c1+me<<1))))
	mi = ug
	goto ba
dJ:
	mj = ud + aJ<<2
	goto dK
bb:
	aK = my + q&15
	goto i
gL:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+44)))
	if uk != 0 {
		goto gM
	}
	mm = 1020
gN:
	mn = mm + int32(uint32(q)>>14)
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(c3) <= uint32(mn) {
		aK = c2 - 1
		goto i
	}
	mo = 1
	mp = c2 - mo
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ul = int32(*(*uint16)(unsafe.Add(a, uint32(c4+mn<<(uint(mo)%32)))))
	mq = ul + int32(uint32(q)>>9)&31
	if uint32(c3) <= uint32(mq) {
		aK = mp
		goto i
	}
	f6 = int32(uint32(q) >> 4)
	mr = f6 & 31
	ms = int32(*(*int16)(unsafe.Add(a, uint32(c4+mq<<1))))
	mt = ms & 65535
	if 0 <= ms {
		goto gO
	}
	mv = c2 - 1
	f7 = mt&32767 + (f6&24 | int32(uint32(mr)>>3))
	if uint32(c3) <= uint32(f7) {
		aK = mv
		goto i
	}
	mw = f6 & 7
	mx = mw + f7 + 1
	if uint32(c3) <= uint32(mx) {
		aK = mv
		goto i
	}
	f8 = 1
	un = int32(*(*uint16)(unsafe.Add(a, uint32(c4+mx<<(uint(f8)%32)))))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(c4+f7<<(uint(f8)%32)))))
	my = un | uo<<(uint(mw<<(uint(f8)%32)+2)%32)&196608
	goto bb
gM:
	if uint32(ml) < 4097 {
		goto gL
	}
	mm = 64
	goto gN
gO:
	mu = mt + mr
	if uint32(c3) <= uint32(mu) {
		aK = mp
		goto i
	}
	um = int32(*(*uint16)(unsafe.Add(a, uint32(c4+mu<<1))))
	my = um
	goto bb
dM:
	mz = uj + aK<<2
	goto dN
E:
	if D&1024 == 0 {
		goto an
	}
	vC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	vD = base.B2i32(8 < uint32(eF))
	if 8 < uint32(eF) {
		goto gP
	}
	eG = c + 80
gQ:
	vE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if 8 < uint32(eF) {
		goto gR
	}
	pO = eF
gS:
	b2 = eG + pO<<3
	vF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eH = 8
	eI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	vG = base.B2i32(uint32(eH) < uint32(eI))
	if uint32(eH) < uint32(eI) {
		goto gT
	}
	eJ = c + eH
gU:
	vH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(eH) < uint32(eI) {
		goto gV
	}
	pP = eI
gW:
	b3 = eJ + pP<<3
	if et == 0 {
		goto gX
	}
	pY = eG
	a7 = eJ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = base.B2i32(a7 == b3)
	if a7 == b3 {
		goto gY
	}
	pZ = 8
gZ:
	p0 = a7 + pZ
	if a7 == b3 {
		goto g0
	}
	p1 = a7
g1:
	rg = *(*int64)(unsafe.Add(a, uint32(p1)))
	p2 = base.I32_wrap_i64(int64(uint64(rg)>>16)) & 65535
	if p2 == 0 {
		a7 = p0
		goto bc
	}
	b5 = pY
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = base.B2i32(b5 == b2)
	if b5 == b2 {
		goto g3
	}
	p3 = 8
g4:
	p4 = b5 + p3
	if b5 == b2 {
		goto g5
	}
	p5 = b5
g6:
	rh = *(*int64)(unsafe.Add(a, uint32(p5)))
	if rh&4294901760 == 0 {
		b5 = p4
		goto g2
	}
	p6 = 49152
	eM = base.I32_wrap_i64(rg) & p6
	eN = base.I32_wrap_i64(rh) & p6
	if eM == eN {
		goto g7
	}
	vM = base.B2i32(uint32(eM) < uint32(eN))
	if uint32(eM) < uint32(eN) {
		goto g8
	}
	p7 = 1
g9:
	if D&256 == 0 {
		r = p7
		goto a
	}
	if uint32(eM) < uint32(eN) {
		goto ha
	}
	p8 = -1
hb:
	r = p8
	goto a
d:
	if uint32(a5) < uint32(a4) {
		goto hc
	}
	pN = 1
hd:
	r = pN
	goto a
o:
	pF = int32(uint32(B) >> 24)
	if uint32(ph) <= uint32(pF) {
		a4 = B
		a5 = J
		goto d
	}
	vz = *(*int32)(unsafe.Add(a, uint32(ae)))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(vz+pF))))
	pH = 0
	if base.B2i32(pG == pH)&base.B2i32(2 <= uint32(B)) == pH {
		goto he
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(vA) <= uint32(B) {
		a4 = B
		a5 = J
		goto d
	}
	pI = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if pI == 0 {
		a4 = B
		a5 = J
		goto d
	}
	vB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	pJ = pI << 2
	gJ = vB
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if uint32(pK) <= uint32(B|65535) {
		goto hg
	}
	a4 = pK<<24 + B
	a5 = J
	goto d
hh:
	vx = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(vx) <= uint32(x) {
		J = x
		goto o
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if pA == 0 {
		J = x
		goto o
	}
	vy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gI = vy
	pB = pA << 2
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = *(*int32)(unsafe.Add(a, uint32(gI)))
	if uint32(pC) <= uint32(x|65535) {
		goto hj
	}
	J = pC<<24 + x
	goto o
hk:
	a1 = pl
	aO = gB
	aP = pj
	a2 = pk
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = a2 + aO<<3
	bX = a2
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = base.B2i32(bX == dn)
	if bX == dn {
		goto hn
	}
	pn = 8
ho:
	eA = bX + pn
	if bX == dn {
		goto hp
	}
	po = bX
hq:
	vq = *(*int32)(unsafe.Add(a, uint32(po)+4))
	if 33554431 < uint32(vq-1) {
		bX = eA
		goto hm
	}
	pp = int32(uint32(dn-eA) >> 3)
	bY = aO + (pp ^ -1)
	if uint32(bY) <= uint32(aO) {
		goto hr
	}
	eD = 0
	gG = 21531120
	vv = m.G0
	f = vv - 32
	m.G0 = f
	if uint32(eD) <= uint32(aO) {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	rb = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | rb
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | rb
	m.StepsLeft = b - 1
	Fn197(m, 8389200, f+16, gG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	if uint32(ey) < uint32(gA) {
		goto hu
	}
	pm = 1
hv:
	r = pm
	goto a
hw:
	vj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vk = base.B2i32(8 < uint32(aN))
	if 8 < uint32(aN) {
		goto hx
	}
	gB = aN
hy:
	if gB == 0 {
		goto E
	}
	vl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+144))
	vm = base.B2i32(8 < uint32(ez))
	if 8 < uint32(ez) {
		goto hz
	}
	pj = ez
hA:
	vn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 8 < uint32(aN) {
		goto hB
	}
	pk = c + 8
hC:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 8 < uint32(ez) {
		goto hD
	}
	pl = c + 80
hE:
	goto hk
hF:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ae == 0 {
		a4 = B
		a5 = x
		goto d
	}
	pg = int32(uint32(x) >> 24)
	ph = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(ph) <= uint32(pg) {
		J = x
		goto o
	}
	vi = *(*int32)(unsafe.Add(a, uint32(ae)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(vi+pg))))
	if base.B2i32(pi == 0)&base.B2i32(2 <= uint32(x)) != 0 {
		goto hh
	}
	J = x&16777215 | pi<<24
	goto o
hG:
	o7 = 7
	es = D & o7
	if es != o7 {
		goto hH
	}
	o8 = es
hI:
	if uint32(es) < 4 {
		goto hJ
	}
	et = o8
hK:
	if et == 0 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if D&2048 != 0 {
		goto hw
	}
	va = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+144))
	vb = base.B2i32(8 < uint32(eu))
	if 8 < uint32(eu) {
		goto hL
	}
	dl = c + 80
hM:
	vc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if 8 < uint32(eu) {
		goto hN
	}
	ev = eu
hO:
	vd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ew = 8
	ve = base.B2i32(uint32(ew) < uint32(aN))
	if uint32(ew) < uint32(aN) {
		goto hP
	}
	dm = c + ew
hQ:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ew) < uint32(aN) {
		goto hR
	}
	ex = aN
hS:
	o9 = dl
	a0 = dm
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vg = base.B2i32(a0 == dm+ex<<3)
	if a0 == dm+ex<<3 {
		goto hT
	}
	pa = 8
hU:
	pb = a0 + pa
	if a0 == dm+ex<<3 {
		goto hV
	}
	pc = a0
hW:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(pc)+2)))
	if ey == 0 {
		a0 = pb
		goto bd
	}
	bW = o9
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = base.B2i32(bW == dl+ev<<3)
	if bW == dl+ev<<3 {
		goto hY
	}
	pd = 8
hZ:
	pe = bW + pd
	if bW == dl+ev<<3 {
		goto h0
	}
	pf = bW
h1:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(pf)+2)))
	if gA == 0 {
		bW = pe
		goto hX
	}
	if gA != ey {
		goto ht
	}
	if ey != 256 {
		o9 = pe
		a0 = pb
		goto bd
	}
	goto E
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e4 = Fn268(m, c+360)
	a = m.M
	b = m.StepsLeft
	q8 = int64(uint64(e4) >> 32)
	nW = base.I32_wrap_i64(q8)
	if base.B2i32(uint32(nW) < uint32(af))&base.B2i32(144115192370823168 <= uint64(e4)) == 0 {
		goto h2
	}
	oe = c + 80
	bN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	uT = base.B2i32(8 < uint32(bN))
	if 8 < uint32(bN) {
		goto h3
	}
	of = 64
h4:
	og = *(*int32)(unsafe.Add(a, uint32(oe+of)))
	if 8 < uint32(bN) {
		goto h5
	}
	oh = 8
h6:
	if og != oh {
		goto h7
	}
	ar = c + 80
	uV = m.G0
	df = uV - 16
	m.G0 = df
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if 8 < uint32(ab) {
		goto h8
	}
	bO = ab
h9:
	if bO == -1 {
		goto be
	}
	if bO != 0 {
		goto ia
	}
	dg = 0
ib:
	if dg == -1 {
		goto be
	}
	eg = dg + 1
	if uint32(eg) < uint32(bO) {
		goto ic
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ar)))
	ok = 8
	if uint32(ab) <= uint32(ok) {
		goto id
	}
	gs = ab
ie:
	if 8 <= uint32(dg) {
		goto ig
	}
	if 9 <= uint32(ab) {
		goto ih
	}
ap:
	m.G0 = df + 16
	uW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	uX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ot = uW
	ou = aL
	ov = uX
ii:
	*(*int64)(unsafe.Add(a, uint32(ov+ot<<3))) = e4 & -4294967296
	gt = ou
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = uY + 1
	m.StepsLeft = b - 1
	e5 = Fn268(m, c+360)
	a = m.M
	b = m.StepsLeft
	q9 = int64(uint64(e5) >> 32)
	if base.B2i32(q9 == 0) == 0 {
		goto ik
	}
il:
	ox = c + 80
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	uZ = base.B2i32(8 < uint32(bQ))
	if 8 < uint32(bQ) {
		goto im
	}
	oy = 64
in:
	oz = *(*int32)(unsafe.Add(a, uint32(ox+oy)))
	if 8 < uint32(bQ) {
		goto io
	}
	oA = 8
ip:
	if oz != oA {
		goto iq
	}
	as = c + 80
	u1 = m.G0
	dh = u1 - 16
	m.G0 = dh
	gu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(as)+64))
	if 8 < uint32(ac) {
		goto ir
	}
	bR = ac
is:
	if bR == -1 {
		goto bf
	}
	if bR != 0 {
		goto it
	}
	di = 0
iu:
	if di == -1 {
		goto bf
	}
	ek = di + 1
	if uint32(ek) < uint32(bR) {
		goto iv
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	oD = 8
	if uint32(ac) <= uint32(oD) {
		goto iw
	}
	gv = ac
ix:
	if 8 <= uint32(di) {
		goto iy
	}
	if 9 <= uint32(ac) {
		goto iz
	}
aq:
	m.G0 = dh + 16
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oM = u2
	oN = aL
	oO = u3
iA:
	*(*int64)(unsafe.Add(a, uint32(oO+oM<<3))) = e5 & -4294967296
	gt = oN
	goto ij
cr:
	bu = 8
	mH = c + bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	uq = base.B2i32(uint32(bu) < uint32(bv))
	if uint32(bu) < uint32(bv) {
		goto iB
	}
	mI = 64
iC:
	mJ = *(*int32)(unsafe.Add(a, uint32(mH+mI)))
	if uint32(bu) < uint32(bv) {
		goto iD
	}
	mK = 8
iE:
	if mJ != mK {
		goto iF
	}
	mN = 8
	am = c + mN
	us = m.G0
	c5 = us - 16
	m.G0 = c5
	gc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	W = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if uint32(mN) < uint32(W) {
		goto iG
	}
	bw = W
iH:
	if bw == -1 {
		goto bg
	}
	if bw != 0 {
		goto iI
	}
	c6 = 0
iJ:
	if c6 == -1 {
		goto bg
	}
	dW = c6 + 1
	if uint32(dW) < uint32(bw) {
		goto iK
	}
	dX = *(*int32)(unsafe.Add(a, uint32(am)))
	mO = 8
	if uint32(W) <= uint32(mO) {
		goto iL
	}
	gd = W
iM:
	if 8 <= uint32(c6) {
		goto iN
	}
	if 9 <= uint32(W) {
		goto iO
	}
ar:
	m.G0 = c5 + 16
	ut = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mX = ut
	ge = aM
	mY = uu
iP:
	*(*int64)(unsafe.Add(a, uint32(mY+mX<<3))) = e2
	uv = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = uv + 1
	if q6 == 0 {
		goto aJ
	}
	x = mG
	nV = mF
	goto ao
iB:
	mI = 4
	goto iC
iD:
	mK = bv
	goto iE
iF:
	if uint32(bu) < uint32(bv) {
		goto iQ
	}
	mL = dV
iR:
	ur = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bu) < uint32(bv) {
		goto iS
	}
	mM = mH
iT:
	mX = mJ
	ge = mL
	mY = mM
	goto iP
iQ:
	mL = aM
	goto iR
iS:
	mM = ur
	goto iT
F:
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = dW
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ
	goto ar
bh:
	mW = W << 3
	if mW == 0 {
		dZ = dY
		goto F
	}
	base.MemoryCopy(m, dY, am, mW)
	dZ = dY
	goto F
iO:
	mU = gc << 3
	if mU != 0 {
		goto iU
	}
iV:
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = gc
	mV = gd << 3
	if base.B2i32(536870911 < uint32(W))|base.B2i32(2147483641 <= uint32(mV)) == 0 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = mV
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, c5+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iG:
	bw = gc
	goto iH
iI:
	c6 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bw)) % 32))
	goto iJ
iL:
	gd = mO
	goto iM
iN:
	if W == dW {
		goto ar
	}
	if 536870910 < uint32(c6) {
		goto as
	}
	bx = dW << 3
	if 2147483640 < uint32(bx) {
		goto as
	}
	if uint32(W) < 9 {
		goto iX
	}
	if 536870911 < uint32(W) {
		goto as
	}
	if uint32(gd<<3) < 2147483641 {
		goto iY
	}
as:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn193(m, 8, bx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iZ:
	m.StepsLeft = b - 1
	mT = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if mT != 0 {
		dY = mT
		goto bh
	}
	goto G
iY:
	if bx == 0 {
		goto i0
	}
	m.StepsLeft = b - 1
	mS = Fn1064(m, dX, bx)
	a = m.M
	b = m.StepsLeft
	if mS == 0 {
		goto G
	}
	dZ = mS
	goto F
iX:
	if bx == 0 {
		goto iZ
	}
	m.StepsLeft = b - 1
	mP = Fn1061(m, bx)
	a = m.M
	b = m.StepsLeft
	if mP == 0 {
		goto G
	}
	dY = mP
	goto bh
i0:
	mQ = 0
	m.StepsLeft = b - 1
	mR = Fn10868(m, 8, mQ)
	a = m.M
	b = m.StepsLeft
	if mR == mQ {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	dZ = mR
	goto F
iU:
	base.MemoryCopy(m, am, dX, mU)
	goto iV
iW:
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto ar
cs:
	m0 = 4
	goto ct
cu:
	m2 = bz
	goto cv
cw:
	ux = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(by) < uint32(bz) {
		goto i1
	}
	m3 = mZ
i2:
	if uint32(by) < uint32(bz) {
		goto i3
	}
	m4 = dV
i4:
	nf = m3
	ng = m1
	nh = m4
	goto cG
i1:
	m3 = ux
	goto i2
i3:
	m4 = aM
	goto i4
H:
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = d0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(an))) = d3
	goto Z
bi:
	ne = X << 3
	if ne == 0 {
		d3 = d2
		goto H
	}
	base.MemoryCopy(m, d2, an, ne)
	d3 = d2
	goto H
cF:
	nc = gf << 3
	if nc != 0 {
		goto i5
	}
i6:
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = gf
	nd = gg << 3
	if base.B2i32(536870911 < uint32(X))|base.B2i32(2147483641 <= uint32(nd)) == 0 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = nd
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, c7+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	bA = gf
	goto cy
cz:
	c8 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bA)) % 32))
	goto cA
cC:
	gg = m6
	goto cD
cE:
	if X == d0 {
		goto Z
	}
	if 536870910 < uint32(c8) {
		goto at
	}
	bB = d0 << 3
	if 2147483640 < uint32(bB) {
		goto at
	}
	if uint32(X) < 9 {
		goto i8
	}
	if 536870911 < uint32(X) {
		goto at
	}
	if uint32(gg<<3) < 2147483641 {
		goto i9
	}
at:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn193(m, 8, bB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	m.StepsLeft = b - 1
	nb = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if nb != 0 {
		d2 = nb
		goto bi
	}
	goto I
i9:
	if bB == 0 {
		goto jb
	}
	m.StepsLeft = b - 1
	na = Fn1064(m, d1, bB)
	a = m.M
	b = m.StepsLeft
	if na == 0 {
		goto I
	}
	d3 = na
	goto H
i8:
	if bB == 0 {
		goto ja
	}
	m.StepsLeft = b - 1
	m7 = Fn1061(m, bB)
	a = m.M
	b = m.StepsLeft
	if m7 == 0 {
		goto I
	}
	d2 = m7
	goto bi
jb:
	m8 = 0
	m.StepsLeft = b - 1
	m9 = Fn10868(m, 8, m8)
	a = m.M
	b = m.StepsLeft
	if m9 == m8 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	d3 = m9
	goto H
i5:
	base.MemoryCopy(m, an, d1, nc)
	goto i6
i7:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto Z
jc:
	bG = 8
	nC = c + bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	uH = base.B2i32(uint32(bG) < uint32(bH))
	if uint32(bG) < uint32(bH) {
		goto jd
	}
	nD = 64
je:
	nE = *(*int32)(unsafe.Add(a, uint32(nC+nD)))
	if uint32(bG) < uint32(bH) {
		goto jf
	}
	nF = 8
jg:
	if nE != nF {
		goto jh
	}
	nI = 8
	ap = c + nI
	uJ = m.G0
	db = uJ - 16
	m.G0 = db
	gk = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	if uint32(nI) < uint32(Z) {
		goto ji
	}
	bI = Z
jj:
	if bI == -1 {
		goto bj
	}
	if bI != 0 {
		goto jk
	}
	dc = 0
jl:
	if dc == -1 {
		goto bj
	}
	d8 = dc + 1
	if uint32(d8) < uint32(bI) {
		goto jm
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	nJ = 8
	if uint32(Z) <= uint32(nJ) {
		goto jn
	}
	gl = Z
jo:
	if 8 <= uint32(dc) {
		goto jp
	}
	if 9 <= uint32(Z) {
		goto jq
	}
au:
	m.G0 = db + 16
	uK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nS = uK
	gm = aM
	nT = uL
jr:
	*(*int64)(unsafe.Add(a, uint32(nT+nS<<3))) = e3
	nU = 1
	uM = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = uM + nU
	x = ni
	nV = nU
	goto ao
cI:
	ni = base.I32_wrap_i64(q7)
	if base.B2i32(uint32(af) <= uint32(ni))|base.B2i32(uint64(e3) < 144115192370823168) != 0 {
		goto jc
	}
	goto cJ
cK:
	nk = 4
	goto cL
cM:
	nm = bD
	goto cN
cO:
	uD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bC) < uint32(bD) {
		goto js
	}
	nn = nj
jt:
	if uint32(bC) < uint32(bD) {
		goto ju
	}
	no = dV
jv:
	nz = nn
	nA = nl
	nB = no
	goto cY
js:
	nn = uD
	goto jt
ju:
	no = aM
	goto jv
J:
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = d4
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ao))) = d7
	goto aa
bk:
	ny = Y << 3
	if ny == 0 {
		d7 = d6
		goto J
	}
	base.MemoryCopy(m, d6, ao, ny)
	d7 = d6
	goto J
cX:
	nw = gi << 3
	if nw != 0 {
		goto jw
	}
jx:
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = gi
	nx = gj << 3
	if base.B2i32(536870911 < uint32(Y))|base.B2i32(2147483641 <= uint32(nx)) == 0 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = nx
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, c9+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	bE = gi
	goto cQ
cR:
	da = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bE)) % 32))
	goto cS
cU:
	gj = nq
	goto cV
cW:
	if Y == d4 {
		goto aa
	}
	if 536870910 < uint32(da) {
		goto av
	}
	bF = d4 << 3
	if 2147483640 < uint32(bF) {
		goto av
	}
	if uint32(Y) < 9 {
		goto jz
	}
	if 536870911 < uint32(Y) {
		goto av
	}
	if uint32(gj<<3) < 2147483641 {
		goto jA
	}
av:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn193(m, 8, bF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jB:
	m.StepsLeft = b - 1
	nv = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if nv != 0 {
		d6 = nv
		goto bk
	}
	goto K
jA:
	if bF == 0 {
		goto jC
	}
	m.StepsLeft = b - 1
	nu = Fn1064(m, d5, bF)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		goto K
	}
	d7 = nu
	goto J
jz:
	if bF == 0 {
		goto jB
	}
	m.StepsLeft = b - 1
	nr = Fn1061(m, bF)
	a = m.M
	b = m.StepsLeft
	if nr == 0 {
		goto K
	}
	d6 = nr
	goto bk
jC:
	ns = 0
	m.StepsLeft = b - 1
	nt = Fn10868(m, 8, ns)
	a = m.M
	b = m.StepsLeft
	if nt == ns {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	d7 = nt
	goto J
jw:
	base.MemoryCopy(m, ao, d5, nw)
	goto jx
jy:
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	goto aa
jd:
	nD = 4
	goto je
jf:
	nF = bH
	goto jg
jh:
	if uint32(bG) < uint32(bH) {
		goto jD
	}
	nG = dV
jE:
	uI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bG) < uint32(bH) {
		goto jF
	}
	nH = nC
jG:
	nS = nE
	gm = nG
	nT = nH
	goto jr
jD:
	nG = aM
	goto jE
jF:
	nH = uI
	goto jG
L:
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = d8
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(ap))) = eb
	goto au
bl:
	nR = Z << 3
	if nR == 0 {
		eb = ea
		goto L
	}
	base.MemoryCopy(m, ea, ap, nR)
	eb = ea
	goto L
jq:
	nP = gk << 3
	if nP != 0 {
		goto jH
	}
jI:
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = gk
	nQ = gl << 3
	if base.B2i32(536870911 < uint32(Z))|base.B2i32(2147483641 <= uint32(nQ)) == 0 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = nQ
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, db+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jm:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	bI = gk
	goto jj
jk:
	dc = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bI)) % 32))
	goto jl
jn:
	gl = nJ
	goto jo
jp:
	if Z == d8 {
		goto au
	}
	if 536870910 < uint32(dc) {
		goto aw
	}
	bJ = d8 << 3
	if 2147483640 < uint32(bJ) {
		goto aw
	}
	if uint32(Z) < 9 {
		goto jK
	}
	if 536870911 < uint32(Z) {
		goto aw
	}
	if uint32(gl<<3) < 2147483641 {
		goto jL
	}
aw:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn193(m, 8, bJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	m.StepsLeft = b - 1
	nO = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if nO != 0 {
		ea = nO
		goto bl
	}
	goto M
jL:
	if bJ == 0 {
		goto jN
	}
	m.StepsLeft = b - 1
	nN = Fn1064(m, d9, bJ)
	a = m.M
	b = m.StepsLeft
	if nN == 0 {
		goto M
	}
	eb = nN
	goto L
jK:
	if bJ == 0 {
		goto jM
	}
	m.StepsLeft = b - 1
	nK = Fn1061(m, bJ)
	a = m.M
	b = m.StepsLeft
	if nK == 0 {
		goto M
	}
	ea = nK
	goto bl
jN:
	nL = 0
	m.StepsLeft = b - 1
	nM = Fn10868(m, 8, nL)
	a = m.M
	b = m.StepsLeft
	if nM == nL {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	eb = nM
	goto L
jH:
	base.MemoryCopy(m, ap, d9, nP)
	goto jI
jJ:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto au
bm:
	if B != x {
		goto hF
	}
	if x != 1 {
		mF = gz
		goto aJ
	}
	goto hG
h2:
	nX = c + 80
	bK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	uN = base.B2i32(8 < uint32(bK))
	if 8 < uint32(bK) {
		goto jO
	}
	nY = 64
jP:
	nZ = *(*int32)(unsafe.Add(a, uint32(nX+nY)))
	if 8 < uint32(bK) {
		goto jQ
	}
	n0 = 8
jR:
	if nZ != n0 {
		goto jS
	}
	aq = c + 80
	uP = m.G0
	dd = uP - 16
	m.G0 = dd
	gn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	if 8 < uint32(aa) {
		goto jT
	}
	bL = aa
jU:
	if bL == -1 {
		goto bn
	}
	if bL != 0 {
		goto jV
	}
	de = 0
jW:
	if de == -1 {
		goto bn
	}
	ec = de + 1
	if uint32(ec) < uint32(bL) {
		goto jX
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aq)))
	n3 = 8
	if uint32(aa) <= uint32(n3) {
		goto jY
	}
	gp = aa
jZ:
	if 8 <= uint32(de) {
		goto j0
	}
	if 9 <= uint32(aa) {
		goto j1
	}
ax:
	m.G0 = dd + 16
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	uR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gq = aL
	oc = uQ
	od = uR
j2:
	*(*int64)(unsafe.Add(a, uint32(od+oc<<3))) = e4
	uS = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = uS + 1
	if q8 == 0 {
		goto ao
	}
	B = nW
	gz = nV
	goto bm
jO:
	nY = 4
	goto jP
jQ:
	n0 = bK
	goto jR
jS:
	if 8 < uint32(bK) {
		goto j3
	}
	n1 = dU
j4:
	uO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 8 < uint32(bK) {
		goto j5
	}
	n2 = nX
j6:
	gq = n1
	oc = nZ
	od = n2
	goto j2
j3:
	n1 = aL
	goto j4
j5:
	n2 = uO
	goto j6
N:
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = ec
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef
	goto ax
bo:
	ob = aa << 3
	if ob == 0 {
		ef = ee
		goto N
	}
	base.MemoryCopy(m, ee, aq, ob)
	ef = ee
	goto N
j1:
	n9 = gn << 3
	if n9 != 0 {
		goto j7
	}
j8:
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = gn
	oa = gp << 3
	if base.B2i32(536870911 < uint32(aa))|base.B2i32(2147483641 <= uint32(oa)) == 0 {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = oa
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, dd+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jX:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jT:
	bL = gn
	goto jU
jV:
	de = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bL)) % 32))
	goto jW
jY:
	gp = n3
	goto jZ
j0:
	if aa == ec {
		goto ax
	}
	if 536870910 < uint32(de) {
		goto ay
	}
	bM = ec << 3
	if 2147483640 < uint32(bM) {
		goto ay
	}
	if uint32(aa) < 9 {
		goto ka
	}
	if 536870911 < uint32(aa) {
		goto ay
	}
	if uint32(gp<<3) < 2147483641 {
		goto kb
	}
ay:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn193(m, 8, bM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kc:
	m.StepsLeft = b - 1
	n8 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if n8 != 0 {
		ee = n8
		goto bo
	}
	goto O
kb:
	if bM == 0 {
		goto kd
	}
	m.StepsLeft = b - 1
	n7 = Fn1064(m, ed, bM)
	a = m.M
	b = m.StepsLeft
	if n7 == 0 {
		goto O
	}
	ef = n7
	goto N
ka:
	if bM == 0 {
		goto kc
	}
	m.StepsLeft = b - 1
	n4 = Fn1061(m, bM)
	a = m.M
	b = m.StepsLeft
	if n4 == 0 {
		goto O
	}
	ee = n4
	goto bo
kd:
	n5 = 0
	m.StepsLeft = b - 1
	n6 = Fn10868(m, 8, n5)
	a = m.M
	b = m.StepsLeft
	if n6 == n5 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	ef = n6
	goto N
j7:
	base.MemoryCopy(m, aq, ed, n9)
	goto j8
j9:
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	goto ax
h3:
	of = 4
	goto h4
h5:
	oh = bN
	goto h6
h7:
	if 8 < uint32(bN) {
		goto ke
	}
	oi = dU
kf:
	uU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 8 < uint32(bN) {
		goto kg
	}
	oj = oe
kh:
	ot = og
	ou = oi
	ov = oj
	goto ii
ke:
	oi = aL
	goto kf
kg:
	oj = uU
	goto kh
P:
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = eg
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ar))) = ej
	goto ap
bp:
	os = ab << 3
	if os == 0 {
		ej = ei
		goto P
	}
	base.MemoryCopy(m, ei, ar, os)
	ej = ei
	goto P
ih:
	oq = gr << 3
	if oq != 0 {
		goto ki
	}
kj:
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = gr
	or = gs << 3
	if base.B2i32(536870911 < uint32(ab))|base.B2i32(2147483641 <= uint32(or)) == 0 {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = or
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, df+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ic:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h8:
	bO = gr
	goto h9
ia:
	dg = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bO)) % 32))
	goto ib
id:
	gs = ok
	goto ie
ig:
	if ab == eg {
		goto ap
	}
	if 536870910 < uint32(dg) {
		goto az
	}
	bP = eg << 3
	if 2147483640 < uint32(bP) {
		goto az
	}
	if uint32(ab) < 9 {
		goto kl
	}
	if 536870911 < uint32(ab) {
		goto az
	}
	if uint32(gs<<3) < 2147483641 {
		goto km
	}
az:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn193(m, 8, bP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kn:
	m.StepsLeft = b - 1
	op = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if op != 0 {
		ei = op
		goto bp
	}
	goto Q
km:
	if bP == 0 {
		goto ko
	}
	m.StepsLeft = b - 1
	oo = Fn1064(m, eh, bP)
	a = m.M
	b = m.StepsLeft
	if oo == 0 {
		goto Q
	}
	ej = oo
	goto P
kl:
	if bP == 0 {
		goto kn
	}
	m.StepsLeft = b - 1
	ol = Fn1061(m, bP)
	a = m.M
	b = m.StepsLeft
	if ol == 0 {
		goto Q
	}
	ei = ol
	goto bp
ko:
	om = 0
	m.StepsLeft = b - 1
	on = Fn10868(m, 8, om)
	a = m.M
	b = m.StepsLeft
	if on == om {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	ej = on
	goto P
ki:
	base.MemoryCopy(m, ar, eh, oq)
	goto kj
kk:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto ap
kp:
	oP = c + 80
	bT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	u4 = base.B2i32(8 < uint32(bT))
	if 8 < uint32(bT) {
		goto kq
	}
	oQ = 64
kr:
	oR = *(*int32)(unsafe.Add(a, uint32(oP+oQ)))
	if 8 < uint32(bT) {
		goto ks
	}
	oS = 8
kt:
	if oR != oS {
		goto ku
	}
	at = c + 80
	u6 = m.G0
	dj = u6 - 16
	m.G0 = dj
	gw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(at)+64))
	if 8 < uint32(ad) {
		goto kv
	}
	bU = ad
kw:
	if bU == -1 {
		goto bq
	}
	if bU != 0 {
		goto kx
	}
	dk = 0
ky:
	if dk == -1 {
		goto bq
	}
	eo = dk + 1
	if uint32(eo) < uint32(bU) {
		goto kz
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	oV = 8
	if uint32(ad) <= uint32(oV) {
		goto kA
	}
	gx = ad
kB:
	if 8 <= uint32(dk) {
		goto kC
	}
	if 9 <= uint32(ad) {
		goto kD
	}
aA:
	m.G0 = dj + 16
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gy = aL
	o4 = u7
	o5 = u8
kE:
	*(*int64)(unsafe.Add(a, uint32(o5+o4<<3))) = e5
	o6 = 1
	u9 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = u9 + o6
	B = ow
	gz = o6
	goto bm
ik:
	ow = base.I32_wrap_i64(q9)
	if base.B2i32(uint32(af) <= uint32(ow))|base.B2i32(uint64(e5) < 144115192370823168) != 0 {
		goto kp
	}
	goto il
im:
	oy = 4
	goto in
io:
	oA = bQ
	goto ip
iq:
	if 8 < uint32(bQ) {
		goto kF
	}
	oB = dU
kG:
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 8 < uint32(bQ) {
		goto kH
	}
	oC = ox
kI:
	oM = oz
	oN = oB
	oO = oC
	goto iA
kF:
	oB = aL
	goto kG
kH:
	oC = u0
	goto kI
R:
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = ek
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(as))) = en
	goto aq
br:
	oL = ac << 3
	if oL == 0 {
		en = em
		goto R
	}
	base.MemoryCopy(m, em, as, oL)
	en = em
	goto R
iz:
	oJ = gu << 3
	if oJ != 0 {
		goto kJ
	}
kK:
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = gu
	oK = gv << 3
	if base.B2i32(536870911 < uint32(ac))|base.B2i32(2147483641 <= uint32(oK)) == 0 {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = oK
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, dh+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	bR = gu
	goto is
it:
	di = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bR)) % 32))
	goto iu
iw:
	gv = oD
	goto ix
iy:
	if ac == ek {
		goto aq
	}
	if 536870910 < uint32(di) {
		goto aB
	}
	bS = ek << 3
	if 2147483640 < uint32(bS) {
		goto aB
	}
	if uint32(ac) < 9 {
		goto kM
	}
	if 536870911 < uint32(ac) {
		goto aB
	}
	if uint32(gv<<3) < 2147483641 {
		goto kN
	}
aB:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn193(m, 8, bS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	m.StepsLeft = b - 1
	oI = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if oI != 0 {
		em = oI
		goto br
	}
	goto S
kN:
	if bS == 0 {
		goto kP
	}
	m.StepsLeft = b - 1
	oH = Fn1064(m, el, bS)
	a = m.M
	b = m.StepsLeft
	if oH == 0 {
		goto S
	}
	en = oH
	goto R
kM:
	if bS == 0 {
		goto kO
	}
	m.StepsLeft = b - 1
	oE = Fn1061(m, bS)
	a = m.M
	b = m.StepsLeft
	if oE == 0 {
		goto S
	}
	em = oE
	goto br
kP:
	oF = 0
	m.StepsLeft = b - 1
	oG = Fn10868(m, 8, oF)
	a = m.M
	b = m.StepsLeft
	if oG == oF {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	en = oG
	goto R
kJ:
	base.MemoryCopy(m, as, el, oJ)
	goto kK
kL:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto aq
kq:
	oQ = 4
	goto kr
ks:
	oS = bT
	goto kt
ku:
	if 8 < uint32(bT) {
		goto kQ
	}
	oT = dU
kR:
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 8 < uint32(bT) {
		goto kS
	}
	oU = oP
kT:
	gy = oT
	o4 = oR
	o5 = oU
	goto kE
kQ:
	oT = aL
	goto kR
kS:
	oU = u5
	goto kT
T:
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = eo
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	goto aA
bs:
	o3 = ad << 3
	if o3 == 0 {
		er = eq
		goto T
	}
	base.MemoryCopy(m, eq, at, o3)
	er = eq
	goto T
kD:
	o1 = gw << 3
	if o1 != 0 {
		goto kU
	}
kV:
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = gw
	o2 = gx << 3
	if base.B2i32(536870911 < uint32(ad))|base.B2i32(2147483641 <= uint32(o2)) == 0 {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = o2
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, dj+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kz:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kv:
	bU = gw
	goto kw
kx:
	dk = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bU)) % 32))
	goto ky
kA:
	gx = oV
	goto kB
kC:
	if ad == eo {
		goto aA
	}
	if 536870910 < uint32(dk) {
		goto aC
	}
	bV = eo << 3
	if 2147483640 < uint32(bV) {
		goto aC
	}
	if uint32(ad) < 9 {
		goto kX
	}
	if 536870911 < uint32(ad) {
		goto aC
	}
	if uint32(gx<<3) < 2147483641 {
		goto kY
	}
aC:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn193(m, 8, bV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kZ:
	m.StepsLeft = b - 1
	o0 = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if o0 != 0 {
		eq = o0
		goto bs
	}
	goto U
kY:
	if bV == 0 {
		goto k0
	}
	m.StepsLeft = b - 1
	oZ = Fn1064(m, ep, bV)
	a = m.M
	b = m.StepsLeft
	if oZ == 0 {
		goto U
	}
	er = oZ
	goto T
kX:
	if bV == 0 {
		goto kZ
	}
	m.StepsLeft = b - 1
	oW = Fn1061(m, bV)
	a = m.M
	b = m.StepsLeft
	if oW == 0 {
		goto U
	}
	eq = oW
	goto bs
k0:
	oX = 0
	m.StepsLeft = b - 1
	oY = Fn10868(m, 8, oX)
	a = m.M
	b = m.StepsLeft
	if oY == oX {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	er = oY
	goto T
kU:
	base.MemoryCopy(m, at, ep, o1)
	goto kV
kW:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto aA
hH:
	o8 = 3
	goto hI
hJ:
	et = es
	goto hK
hL:
	dl = va
	goto hM
hN:
	ev = vc
	goto hO
hP:
	dm = vd
	goto hQ
hR:
	ex = vf
	goto hS
hT:
	pa = 0
	goto hU
hV:
	pc = 22688752
	goto hW
hY:
	pd = 0
	goto hZ
h0:
	pf = 22688752
	goto h1
hx:
	gB = vj
	goto hy
hz:
	pj = vl
	goto hA
hB:
	pk = vn
	goto hC
hD:
	pl = vo
	goto hE
hu:
	pm = -1
	goto hv
hn:
	pn = 0
	goto ho
hp:
	po = 22688752
	goto hq
k1:
	if dn != eA {
		a1 = gC
		aO = pp
		aP = ps
		a2 = eA
		goto hl
	}
	goto E
k2:
	eE = 0
	gH = 21531104
	vw = m.G0
	g = vw - 32
	m.G0 = g
	if uint32(eE) <= uint32(aP) {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	re = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | re
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | re
	m.StepsLeft = b - 1
	Fn197(m, 8389200, g+16, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	eB = a1 + aP<<3
	bZ = a1
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = base.B2i32(bZ == eB)
	if bZ == eB {
		goto k5
	}
	pq = 8
k6:
	gC = bZ + pq
	if bZ == eB {
		goto k7
	}
	pr = bZ
k8:
	vs = *(*int32)(unsafe.Add(a, uint32(pr)+4))
	if 33554431 < uint32(vs-1) {
		bZ = gC
		goto k4
	}
	ps = int32(uint32(eB-gC) >> 3)
	b0 = aP + (ps ^ -1)
	if uint32(aP) < uint32(b0) {
		goto k2
	}
	pt = 3
	pu = a1 + b0<<(uint(pt)%32)
	a3 = a2 + bY<<(uint(pt)%32)
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = a3 - 8
	vt = base.B2i32(a3 == a2)
	if a3 == a2 {
		goto k9
	}
	gD = pv
la:
	if a3 == a2 {
		goto lb
	}
	pw = pv
lc:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(pw)+2)))
	if eC == 0 {
		a3 = gD
		goto bt
	}
	b1 = pu
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = b1 - 8
	vu = base.B2i32(a1 == b1)
	if a1 == b1 {
		goto le
	}
	gE = px
lf:
	if a1 == b1 {
		goto lg
	}
	py = px
lh:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(py)+2)))
	if gF == 0 {
		b1 = gE
		goto ld
	}
	if eC == gF {
		goto li
	}
	if uint32(eC) < uint32(gF) {
		goto lj
	}
	pz = 1
lk:
	r = pz
	goto a
k5:
	pq = 0
	goto k6
k7:
	pr = 22688752
	goto k8
k9:
	gD = a3
	goto la
lb:
	pw = 22688752
	goto lc
le:
	gE = b1
	goto lf
lg:
	py = 22688752
	goto lh
li:
	if eC == 256 {
		goto k1
	}
	pu = gE
	a3 = gD
	goto bt
lj:
	pz = -1
	goto lk
ll:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	rc = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | rc
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | rc
	m.StepsLeft = b - 1
	Fn197(m, 8389257, f+16, gG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	if base.B2i32(uint32(eD) <= uint32(bY))|base.B2i32(uint32(aO) < uint32(bY)) != 0 {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bY
	ra = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | ra
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | ra
	m.StepsLeft = b - 1
	Fn197(m, 8389105, f+16, gG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lm:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	rf = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | rf
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | rf
	m.StepsLeft = b - 1
	Fn197(m, 8389257, g+16, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	if base.B2i32(uint32(eE) <= uint32(b0))|base.B2i32(uint32(aP) < uint32(b0)) != 0 {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b0
	rd = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | rd
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | rd
	m.StepsLeft = b - 1
	Fn197(m, 8389105, g+16, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	pD = 4
	pE = pB - pD
	if pE != 0 {
		gI = gI + pD
		pB = pE
		goto hi
	}
	J = x
	goto o
he:
	a4 = B&16777215 | pG<<24
	a5 = J
	goto d
hg:
	pL = 4
	pM = pJ - pL
	if pM != 0 {
		pJ = pM
		gJ = gJ + pL
		goto hf
	}
	a4 = B
	a5 = J
	goto d
hc:
	pN = -1
	goto hd
an:
	qb = 0
	if D&6 == qb {
		r = qb
		goto a
	}
	if D&1536 == 512 {
		goto ln
	}
	gK = 16191
lo:
	vO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	vP = base.B2i32(8 < uint32(eO))
	if 8 < uint32(eO) {
		goto lp
	}
	eP = c + 80
lq:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if 8 < uint32(eO) {
		goto lr
	}
	qc = eO
ls:
	b6 = eP + qc<<3
	vR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = 8
	eR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	vS = base.B2i32(uint32(eQ) < uint32(eR))
	if uint32(eQ) < uint32(eR) {
		goto lt
	}
	eS = c + eQ
lu:
	vT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(eQ) < uint32(eR) {
		goto lv
	}
	qd = eR
lw:
	b7 = eS + qd<<3
	qe = eP
	gL = 0
	a8 = eS
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vU = base.B2i32(a8 == b7)
	if a8 == b7 {
		goto lx
	}
	qf = 8
ly:
	qg = a8 + qf
	if a8 == b7 {
		goto lz
	}
	qh = a8
lA:
	ri = *(*int64)(unsafe.Add(a, uint32(qh)))
	qi = base.I32_wrap_i64(ri)
	qj = gL | qi
	b8 = qi & gK
	gM = b8 & 65535
	if gM == 0 {
		gL = qj
		a8 = qg
		goto bu
	}
	b9 = qe
	qk = qj
lB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = base.B2i32(b9 == b6)
	if b9 == b6 {
		goto lC
	}
	ql = 8
lD:
	qm = b9 + ql
	if b9 == b6 {
		goto lE
	}
	qn = b9
lF:
	rj = *(*int64)(unsafe.Add(a, uint32(qn)))
	qo = base.I32_wrap_i64(rj)
	gN = qk | qo
	ca = qo & gK
	qp = ca & 65535
	if qp == 0 {
		b9 = qm
		qk = gN
		goto lB
	}
	if qp != gM {
		goto lG
	}
	if gM != 256 {
		qe = qm
		gL = gN
		a8 = qg
		goto bu
	}
	qq = 0
	if base.B2i32(gN&192 == qq)&(gz^-1)|base.B2i32(uint32(et) < 3) != 0 {
		r = qq
		goto a
	}
	a9 = eS
	qr = eP
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vW = base.B2i32(a9 == b7)
	if a9 == b7 {
		goto lH
	}
	qs = a9
lI:
	if a9 == b7 {
		goto lJ
	}
	qt = 8
lK:
	qu = a9 + qt
	rk = *(*int64)(unsafe.Add(a, uint32(qs)))
	qv = base.I32_wrap_i64(rk)
	if uint32(qv&65535) < 257 {
		goto lL
	}
	t = qv | -193
lM:
	if t == 0 {
		a9 = qu
		goto bv
	}
	cb = qr
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vX = base.B2i32(cb == b6)
	if cb == b6 {
		goto lO
	}
	qw = 8
lP:
	qx = cb + qw
	if cb == b6 {
		goto lQ
	}
	qy = cb
lR:
	rl = *(*int64)(unsafe.Add(a, uint32(qy)))
	qz = base.I32_wrap_i64(rl)
	if 257 <= uint32(qz&65535) {
		goto lS
	}
	rm = int64(uint64(rl) >> 32)
	if rm == 0 {
		cb = qx
		goto lN
	}
	C = base.I32_wrap_i64(rm)
lT:
	if C != t {
		goto lU
	}
	if t != 1 {
		a9 = qu
		qr = qx
		goto bv
	}
	eT = c + 360
	vY = *(*int32)(unsafe.Add(a, uint32(eT)+80))
	if 7 <= uint32(vY) {
		goto lV
	}
lW:
	v0 = *(*int32)(unsafe.Add(a, uint32(eT)+196))
	if 11 <= uint32(v0) {
		goto lX
	}
lY:
	eU = c + 152
	v2 = *(*int32)(unsafe.Add(a, uint32(eU)+80))
	if 7 <= uint32(v2) {
		goto lZ
	}
l0:
	v4 = *(*int32)(unsafe.Add(a, uint32(eU)+196))
	if 11 <= uint32(v4) {
		goto l1
	}
l2:
	v6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 9 <= uint32(v6) {
		goto l3
	}
l4:
	qA = 0
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(v8) < 9 {
		d = c
		eX = qA
		goto Y
	}
	qY = qA
	goto aI
gP:
	eG = vC
	goto gQ
gR:
	pO = vE
	goto gS
gT:
	eJ = vF
	goto gU
gV:
	pP = vH
	goto gW
l5:
	vN = base.B2i32(uint32(eK) < uint32(eL))
	if uint32(eK) < uint32(eL) {
		goto l6
	}
	p9 = -1
l7:
	if D&256 != 0 {
		r = p9
		goto a
	}
	if uint32(eK) < uint32(eL) {
		goto l8
	}
	qa = 1
l9:
	r = qa
	goto a
gX:
	pQ = eG
	a6 = eJ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vI = base.B2i32(a6 == b3)
	if a6 == b3 {
		goto ma
	}
	pR = 8
mb:
	pS = a6 + pR
	if a6 == b3 {
		goto mc
	}
	pT = a6
md:
	e6 = *(*int64)(unsafe.Add(a, uint32(pT)))
	if base.B2i32(e6&4294967295 == 0)|base.B2i32(uint64(e6) < 4294967296) != 0 {
		a6 = pS
		goto bw
	}
	b4 = pQ
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = base.B2i32(b4 == b2)
	if b4 == b2 {
		goto mf
	}
	pU = 8
mg:
	pV = b4 + pU
	if b4 == b2 {
		goto mh
	}
	pW = b4
mi:
	gR = *(*int64)(unsafe.Add(a, uint32(pW)))
	if base.B2i32(gR&4294967295 == 0)|base.B2i32(uint64(gR) < 4294967296) != 0 {
		b4 = pV
		goto me
	}
	pX = 49152
	eK = base.I32_wrap_i64(e6) & pX
	eL = base.I32_wrap_i64(gR) & pX
	if eK != eL {
		goto l5
	}
	if e6&4294901760 != 16777216 {
		pQ = pV
		a6 = pS
		goto bw
	}
	goto an
ma:
	pR = 0
	goto mb
mc:
	pT = 22688752
	goto md
mf:
	pU = 0
	goto mg
mh:
	pW = 22688752
	goto mi
gY:
	pZ = 0
	goto gZ
g0:
	p1 = 22688752
	goto g1
g3:
	p3 = 0
	goto g4
g5:
	p5 = 22688752
	goto g6
g7:
	if p2 == 256 {
		goto an
	}
	pY = p4
	a7 = p0
	goto bc
g8:
	p7 = -1
	goto g9
ha:
	p8 = 1
	goto hb
l6:
	p9 = 1
	goto l7
l8:
	qa = -1
	goto l9
ln:
	gK = -193
	goto lo
lp:
	eP = vO
	goto lq
lr:
	qc = vQ
	goto ls
lt:
	eS = vR
	goto lu
lv:
	qd = vT
	goto lw
lG:
	if D&256 == 0 {
		eV = b8
		eW = ca
		goto aD
	}
	if uint32(b8&65535) < 257 {
		dq = b8
		goto bx
	}
	if ri&4294901760 == 0 {
		goto mj
	}
	dq = b8 ^ -16384
bx:
	if uint32(ca&65535) <= 256 {
		eV = dq
		eW = ca
		goto aD
	}
	if rj&4294901760 == 0 {
		goto mk
	}
	eV = dq
	eW = ca ^ -16384
aD:
	qW = 65535
	if uint32(eV&qW) < uint32(eW&qW) {
		goto ml
	}
	qX = 1
mm:
	r = qX
	goto a
lx:
	qf = 0
	goto ly
lz:
	qh = 22688752
	goto lA
lC:
	ql = 0
	goto lD
lE:
	qn = 22688752
	goto lF
lU:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K != 0 {
		goto mn
	}
	qT = t
	qU = C
mo:
	if uint32(qT) < uint32(qU) {
		goto mp
	}
	qV = 1
mq:
	r = qV
	goto a
lH:
	qs = 22688752
	goto lI
lJ:
	qt = 0
	goto lK
lL:
	t = base.I32_wrap_i64(int64(uint64(rk) >> 32))
	goto lM
lO:
	qw = 0
	goto lP
lQ:
	qy = 22688752
	goto lR
lS:
	C = qz | -193
	goto lT
lV:
	vZ = *(*int32)(unsafe.Add(a, uint32(eT)+32))
	m.StepsLeft = b - 1
	Fn1062(m, vZ)
	a = m.M
	b = m.StepsLeft
	goto lW
lX:
	v1 = *(*int32)(unsafe.Add(a, uint32(eT)+116))
	m.StepsLeft = b - 1
	Fn1062(m, v1)
	a = m.M
	b = m.StepsLeft
	goto lY
lZ:
	v3 = *(*int32)(unsafe.Add(a, uint32(eU)+32))
	m.StepsLeft = b - 1
	Fn1062(m, v3)
	a = m.M
	b = m.StepsLeft
	goto l0
l1:
	v5 = *(*int32)(unsafe.Add(a, uint32(eU)+116))
	m.StepsLeft = b - 1
	Fn1062(m, v5)
	a = m.M
	b = m.StepsLeft
	goto l2
l3:
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn1062(m, v7)
	a = m.M
	b = m.StepsLeft
	goto l4
mn:
	qB = int32(uint32(t) >> 24)
	v9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(v9) <= uint32(qB) {
		do = t
		goto V
	}
	wa = *(*int32)(unsafe.Add(a, uint32(K)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(wa+qB))))
	qD = 0
	if base.B2i32(qC == qD)&base.B2i32(2 <= uint32(t)) == qD {
		goto mr
	}
	wb = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if uint32(wb) <= uint32(t) {
		do = t
		goto V
	}
	qE = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if qE == 0 {
		do = t
		goto V
	}
	wc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gO = wc
	qF = qE << 2
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gO)))
	if uint32(qG) <= uint32(t|65535) {
		goto mt
	}
	do = qG<<24 + t
V:
	qJ = do
mu:
	qK = int32(uint32(C) >> 24)
	wd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(wd) <= uint32(qK) {
		dp = C
		goto W
	}
	we = *(*int32)(unsafe.Add(a, uint32(K)))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(we+qK))))
	qM = 0
	if base.B2i32(qL == qM)&base.B2i32(2 <= uint32(C)) == qM {
		goto mv
	}
	wf = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if uint32(wf) <= uint32(C) {
		dp = C
		goto W
	}
	qN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if qN == 0 {
		dp = C
		goto W
	}
	wg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gP = wg
	qO = qN << 2
mw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = *(*int32)(unsafe.Add(a, uint32(gP)))
	if uint32(qP) <= uint32(C|65535) {
		goto mx
	}
	dp = qP<<24 + C
W:
	qS = dp
my:
	qT = qJ
	qU = qS
	goto mo
mr:
	qJ = t&16777215 | qC<<24
	goto mu
mt:
	qH = 4
	qI = qF - qH
	if qI != 0 {
		gO = gO + qH
		qF = qI
		goto ms
	}
	do = t
	goto V
mv:
	qS = C&16777215 | qL<<24
	goto my
mx:
	qQ = 4
	qR = qO - qQ
	if qR != 0 {
		gP = gP + qQ
		qO = qR
		goto mw
	}
	dp = C
	goto W
mp:
	qV = -1
	goto mq
mj:
	dq = b8 + 16384
	goto bx
mk:
	eV = dq
	eW = ca + 16384
	goto aD
ml:
	qX = -1
	goto mm
ch:
	wi = *(*int32)(unsafe.Add(a, uint32(c)+392))
	m.StepsLeft = b - 1
	Fn1062(m, wi)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	wk = *(*int32)(unsafe.Add(a, uint32(c)+476))
	m.StepsLeft = b - 1
	Fn1062(m, wk)
	a = m.M
	b = m.StepsLeft
	goto ck
cl:
	wm = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn1062(m, wm)
	a = m.M
	b = m.StepsLeft
	goto cm
cn:
	wo = *(*int32)(unsafe.Add(a, uint32(c)+268))
	m.StepsLeft = b - 1
	Fn1062(m, wo)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	wq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn1062(m, wq)
	a = m.M
	b = m.StepsLeft
	goto cq
ca:
	if eY != 1114112 {
		goto mz
	}
	q5 = 0
mA:
	e1 = q5
	goto aH
cb:
	eZ = -1
	goto cc
cd:
	e0 = -1
	goto ce
mz:
	q5 = -1
	goto mA
cf:
	wu = *(*int32)(unsafe.Add(a, uint32(d)+412))
	m.StepsLeft = b - 1
	Fn1062(m, wu)
	a = m.M
	b = m.StepsLeft
	goto cg
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e6, lA, c, lB, e7, cl, s, e8, e9, ah, q, fa, fb, fc, h, j int32
	var k, l, f, fd, ap, fe, ff, bz, cm, lC, fg, cn, lD, Q, co, bA int32
	var fh, lE, lF, fi, fj, cp, fk, lG, lH, aM, aN, aq, aO, cq, fl, fm int32
	var fn, aP, fo, cr, cs, fp, fq, fr, fs, B, aQ, R, lI, ct, lJ, lK int32
	var ft, fu, fv, fw, lL, cu, bB, cv, fx, fy, ar, as, bC, bD, lM, cw int32
	var lN, fz, fA, lO, fB, fC, lP, fD, C, fE, fF, fG, fH, lQ, fI, fJ int32
	var lR, fK, fL, lS, fM, fN, D, fO, fP, fQ, fR, lT, fS, fT, lU, fU int32
	var fV, lV, fW, fX, E, fY, fZ, f0, f1, lW, f2, f3, lX, f4, f5, lY int32
	var f6, f7, F, f8, f9, ga, gb, lZ, gc, gd, l5, ge, gf, l6, gg, gh int32
	var G, gi, gj, gk, gl, l7, gm, gn, l8, gp, gq, l9, gr, gs, H, gt int32
	var gu, gv, gw, ma, gx, gy, mb, gz, gA, mc, gB, gC, I, gD, gE, gF int32
	var gG, md, gH, gI, me, gJ, gK, mf, gL, gM, J, gN, gO, gP, gQ, mg int32
	var gR, gS, mh, gT, gU, mi, gV, gW, K, gX, gY, gZ, g0, mj, g1, g2 int32
	var mk, g3, g4, ml, g5, L, cx, mm, g6, o, ai, d, i, mn, g7, mo int32
	var cy, mp, g8, g9, ha, hb, hc, hd, he, cz, cA, hf, hg, cB, cC, mq int32
	var hh, aj, N, e, cD, bE, hi, hj, n, at, O, hk, hl, hm, hn, mr int32
	var ho, hp, ms, hq, hr, mt, hs, ht, cE, bF, g, hu, cF, hv, t, S int32
	var mu, mv, mw, mx, my, mz, mA, hw, hx, bG, aR, cG, hy, hz, hA, bH int32
	var mB, mC, hB, cH, mD, bI, cI, hC, hD, hE, hF, hG, aS, aT, hH, cJ int32
	var mE, cK, bJ, hI, cL, hJ, hK, mF, T, w, U, V, W, cM, hL, hM int32
	var mG, hN, hO, mH, mI, mJ, mK, mL, hP, hQ, au, hR, cN, hS, bK, cO int32
	var cP, hT, mM, mN, cQ, mO, aU, aV, cR, mP, cS, hU, mQ, mR, cT, hV int32
	var mS, mT, hW, cU, cV, aW, cW, hX, hY, mU, bL, cX, u, mV, aX, aY int32
	var cY, mW, cZ, hZ, mX, mY, c0, h0, mZ, m0, h1, c1, h2, c2, m1, c3 int32
	var c4, m2, m3, X, m4, aZ, a0, c5, m5, c6, h3, m6, m7, c7, h4, m8 int32
	var m9, h5, na, c8, h6, Y, av, bM, aw, a1, c9, nb, da, h7, nc, nd int32
	var db, ne, h8, dc, nf, ng, bN, nh, ni, h9, ia, ib, ic, id, nj, a2 int32
	var dd, nk, de, ie, nl, nm, df, ig, nn, no, ih, a3, ii, dg, np, ij int32
	var ik, il, nq, im, in, io, ak, bO, al, bP, nr, ip, v, dh, iq, di int32
	var dj, dk, ax, ir, dl, is, bQ, it, iu, a4, a5, iv, ns, nt, bR, dm int32
	var dn, do, nu, iw, am, ix, ay, iy, iz, a6, nv, iA, iB, bS, iC, iD int32
	var dp, iE, nw, dq, bT, dr, nx, ds, dt, du, iF, dv, Z, x, iG, iH int32
	var iI, iJ, iK, iL, az, iM, iN, iO, iP, iQ, iR, iS, dw, P, dx, dy int32
	var iT, iU, iV, iW, iX, dz, iY, iZ, i0, i1, i2, i3, an, dA, i4, bU int32
	var i5, ny, i6, nz, i7, i8, aA, bV, i9, dB, nA, ja, jb, a7, dC, jc int32
	var jd, je, jf, jg, jh, bW, bX, bY, ji, jj, dD, y, r, z, dE, nB int32
	var jk, jl, nC, jm, dF, jn, jo, a8, jp, bZ, jq, jr, dG, js, nD, jt int32
	var ju, jv, jw, nE, a9, jx, dH, jy, dI, jz, dJ, jA, dK, jB, p, aB int32
	var ba, dL, jC, jD, dM, nF, jE, jF, jG, b0, jH, jI, jJ, dN, jK, jL int32
	var nG, jM, dO, b1, dP, jN, b2, dQ, jO, jP, jQ, dR, jR, dS, aa, bb int32
	var dT, nH, dU, jS, nI, nJ, dV, jT, nK, nL, nM, nN, bc, dW, nO, dX int32
	var jU, nP, nQ, dY, jV, nR, nS, b3, bd, jW, b4, dZ, jX, jY, jZ, nT int32
	var b5, j0, j1, j2, nU, d0, d1, j3, be, j4, aC, nV, nW, b6, nX, nY int32
	var d2, bf, j5, b7, j6, j7, j8, bg, j9, ka, nZ, kb, kc, d3, kd, d4 int32
	var ke, d5, n0, kf, kg, n1, d6, kh, b8, d7, ki, n2, bh, bi, d8, n3 int32
	var d9, kj, n4, n5, ea, kk, n6, n7, kl, b9, bj, km, ca, kn, eb, ec int32
	var ko, n8, n9, aD, ed, kp, oa, ob, ee, oc, od, aE, ef, oe, kq, of int32
	var cb, kr, eg, eh, ks, og, bk, bl, ei, oh, ej, kt, oi, oj, ek, ku int32
	var ok, ol, om, on, bm, el, oo, em, kv, op, oq, en, kw, or, os, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, ot, cc, kJ, cd, kK int32
	var eo, ep, kL, ou, ov, eq, kM, kN, er, ow, kO, kP, bn, kQ, ox, oy int32
	var kR, kS, oz, es, kT, kU, et, kV, bo, kW, eu, ab, bp, ev, oA, ew int32
	var kX, oB, oC, ex, kY, oD, oE, oF, oG, bq, ey, oH, ez, kZ, oI, oJ int32
	var eA, k0, oK, oL, oM, oN, aF, eB, oO, eC, k1, oP, oQ, eD, k2, oR int32
	var oS, oT, oU, br, eE, oV, eF, k3, oW, oX, eG, k4, oY, oZ, k5, k6 int32
	var aG, ao, ac, ad, aH, aI, bs, ce, ae, af, eH, bt, eI, o0, eJ, k7 int32
	var o1, o2, eK, k8, o3, o4, o5, o6, bu, eL, o7, eM, k9, o8, o9, eN int32
	var la, pa, pb, bv, eO, pc, eP, lb, pd, pe, eQ, lc, pf, pg, ph, pi int32
	var bw, eR, pj, eS, ld, pk, pl, eT, le, pm, pn, aJ int32
	var po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD int64
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT int64
	var pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, lf, eU, lg, lh, eV, li, cf, lj int64
	var aK, cg, lk, eW, eX, ll, lm, ln, lo, qy, eY, lp, eZ, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, ch, A, qK, lq, ci, aL float64
	var lr, e0, ls, lt, bx, lu, lv, cj, ck, e1, lw, lx, e2, ly, ag, lz float64
	var by, e3, e4, e5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lF, lM, mR, mT, mY, m0, m3, m7, m9, nd, nf, nh, nj, nm, no, nr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nB, nJ, nL, nN, nQ, nS, nW, nY, n1, n5, n7, ob, od, of, oj, ol
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = on, oq, os, oC, oE, oG, oJ, oL, oN, oQ, oS, oU, oX, oZ, o2, o4
	_, _, _, _, _, _, _, _ = o6, o9, pb, pe, pg, pi, pl, pn
	e6 = 0
	lA = m.G0
	c = lA - 864
	m.G0 = c
	lB = m.G1
	e7 = 40
	cl = lB + e7
	s = c - -64
	e8 = c + 63
	e9 = s | 8
	ah = s | 9
	q = c + e7
	fa = l1
	fb = e6
	fc = e6
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = fa
	j = 0
	k = fb
	l = fc
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k^2147483647 < j {
		goto b
	}
	f = j + k
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fd != 0 {
		goto ay
	}
	if l0 != 0 {
		aJ = f
		goto r
	}
	if l == 0 {
		goto az
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if fD == 0 {
		goto aA
	}
	C = l3 + 8
	switch fD - 9 {
	case 0:
		goto aB
	case 1, 4, 14:
		goto aC
	case 2, 5, 11, 15:
		goto aD
	case 3, 10, 12, 13:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 16:
		goto aJ
	case 17:
		goto aK
	default:
	}
c:
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fN == 0 {
		goto aL
	}
	D = l3 + 16
	switch fN - 9 {
	case 0:
		goto aM
	case 1, 4, 14:
		goto aN
	case 2, 5, 11, 15:
		goto aO
	case 3, 10, 12, 13:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 16:
		goto aU
	case 17:
		goto aV
	default:
	}
d:
	fX = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if fX == 0 {
		goto aW
	}
	E = l3 + 24
	switch fX - 9 {
	case 0:
		goto aX
	case 1, 4, 14:
		goto aY
	case 2, 5, 11, 15:
		goto aZ
	case 3, 10, 12, 13:
		goto a0
	case 6:
		goto a1
	case 7:
		goto a2
	case 8:
		goto a3
	case 9:
		goto a4
	case 16:
		goto a5
	case 17:
		goto a6
	default:
	}
e:
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f7 == 0 {
		goto a7
	}
	F = l3 + 32
	switch f7 - 9 {
	case 0:
		goto a8
	case 1, 4, 14:
		goto a9
	case 2, 5, 11, 15:
		goto ba
	case 3, 10, 12, 13:
		goto bb
	case 6:
		goto bc
	case 7:
		goto bd
	case 8:
		goto be
	case 9:
		goto bf
	case 16:
		goto bg
	case 17:
		goto bh
	default:
	}
f:
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gh == 0 {
		goto bi
	}
	G = l3 + 40
	switch gh - 9 {
	case 0:
		goto bj
	case 1, 4, 14:
		goto bk
	case 2, 5, 11, 15:
		goto bl
	case 3, 10, 12, 13:
		goto bm
	case 6:
		goto bn
	case 7:
		goto bo
	case 8:
		goto bp
	case 9:
		goto bq
	case 16:
		goto br
	case 17:
		goto bs
	default:
	}
g:
	gs = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gs == 0 {
		goto bt
	}
	H = l3 + 48
	switch gs - 9 {
	case 0:
		goto bu
	case 1, 4, 14:
		goto bv
	case 2, 5, 11, 15:
		goto bw
	case 3, 10, 12, 13:
		goto bx
	case 6:
		goto by
	case 7:
		goto bz
	case 8:
		goto bA
	case 9:
		goto bB
	case 16:
		goto bC
	case 17:
		goto bD
	default:
	}
h:
	gC = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gC == 0 {
		goto bE
	}
	I = l3 + 56
	switch gC - 9 {
	case 0:
		goto bF
	case 1, 4, 14:
		goto bG
	case 2, 5, 11, 15:
		goto bH
	case 3, 10, 12, 13:
		goto bI
	case 6:
		goto bJ
	case 7:
		goto bK
	case 8:
		goto bL
	case 9:
		goto bM
	case 16:
		goto bN
	case 17:
		goto bO
	default:
	}
i:
	gM = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gM == 0 {
		goto bP
	}
	J = l3 - -64
	switch gM - 9 {
	case 0:
		goto bQ
	case 1, 4, 14:
		goto bR
	case 2, 5, 11, 15:
		goto bS
	case 3, 10, 12, 13:
		goto bT
	case 6:
		goto bU
	case 7:
		goto bV
	case 8:
		goto bW
	case 9:
		goto bX
	case 16:
		goto bY
	case 17:
		goto bZ
	default:
	}
j:
	gW = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gW == 0 {
		goto b0
	}
	K = l3 + 72
	switch gW - 9 {
	case 0:
		goto b1
	case 1, 4, 14:
		goto b2
	case 2, 5, 11, 15:
		goto b3
	case 3, 10, 12, 13:
		goto b4
	case 6:
		goto b5
	case 7:
		goto b6
	case 8:
		goto b7
	case 9:
		goto b8
	case 16:
		goto b9
	case 17:
		goto ca
	default:
	}
k:
	aJ = 1
r:
	m.G0 = c + 864
	m.StepsLeft = b
	return aJ
u:
	aJ = -1
	goto r
cb:
	*(*int32)(unsafe.Add(a, uint32(cl))) = 61
	goto u
b:
	goto cb
o:
	bs = aG - ao
	if bs < ad {
		goto cc
	}
	ce = bs
cd:
	if ac^2147483647 < ce {
		goto b
	}
	ae = ac + ce
	if ae < d {
		goto ce
	}
	af = ae
cf:
	if uint32(fh) < uint32(af) {
		goto b
	}
	eH = aH & 73728
	if eH|base.B2i32(d <= ae) != 0 {
		goto E
	}
	bt = af - ae
	eI = 256
	o0 = base.B2i32(uint32(bt) < uint32(eI))
	if uint32(bt) < uint32(eI) {
		goto cg
	}
	eJ = eI
ch:
	if eJ != 0 {
		goto ci
	}
cj:
	if o0 == 0 {
		goto ck
	}
	k8 = bt
cl:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o3&32 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	o4 = Fn984(m, c+96, k8, l0)
	a = m.M
	b = m.StepsLeft
E:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o5&32 == 0 {
		goto cm
	}
cn:
	if base.B2i32(eH != 65536)|base.B2i32(d <= ae) != 0 {
		goto F
	}
	bu = af - ae
	eL = 256
	o7 = base.B2i32(uint32(bu) < uint32(eL))
	if uint32(bu) < uint32(eL) {
		goto co
	}
	eM = eL
cp:
	if eM != 0 {
		goto cq
	}
cr:
	if o7 == 0 {
		goto cs
	}
	la = bu
ct:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pa&32 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	pb = Fn984(m, c+96, la, l0)
	a = m.M
	b = m.StepsLeft
F:
	if ad <= bs {
		goto G
	}
	bv = ce - bs
	eO = 256
	pc = base.B2i32(uint32(bv) < uint32(eO))
	if uint32(bv) < uint32(eO) {
		goto cu
	}
	eP = eO
cv:
	if eP != 0 {
		goto cw
	}
cx:
	if pc == 0 {
		goto cy
	}
	lc = bv
cz:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pf&32 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	pg = Fn984(m, c+96, lc, l0)
	a = m.M
	b = m.StepsLeft
G:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ph&32 == 0 {
		goto cA
	}
cB:
	if base.B2i32(eH != 8192)|base.B2i32(d <= ae) != 0 {
		h = n
		j = af
		k = f
		l = i
		goto a
	}
	bw = af - ae
	eR = 256
	pj = base.B2i32(uint32(bw) < uint32(eR))
	if uint32(bw) < uint32(eR) {
		goto cC
	}
	eS = eR
cD:
	if eS != 0 {
		goto cE
	}
cF:
	if pj == 0 {
		goto cG
	}
	le = bw
cH:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pm&32 != 0 {
		h = n
		j = af
		k = f
		l = i
		goto a
	}
	m.StepsLeft = b - 1
	pn = Fn984(m, c+96, le, l0)
	a = m.M
	b = m.StepsLeft
	h = n
	j = af
	k = f
	l = i
	goto a
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(k6)
	aG = q
	ao = c + 39
	ac = 0
	ad = 1
	aH = bF
	aI = 8401515
	goto o
I:
	ky = av + t<<26>>31&9
	if 11 < uint32(e) {
		e3 = aL
		goto J
	}
	kz = 12 - e
	kA = kz & 7
	if kA == 0 {
		goto cI
	}
	kB = e - 12
	kC = kA
	lw = float64(16)
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 1
	kE = kB + kD
	lx = base.F64_mul(lw, float64(16))
	kF = kC - kD
	if kF != 0 {
		kB = kE
		kC = kF
		lw = lx
		goto cJ
	}
	kG = 0 - kE
	e2 = lx
cK:
	if uint32(e) <= 4 {
		goto cL
	}
	by = e2
cM:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	if ot == 45 {
		goto cN
	}
	e3 = base.F64_sub(base.F64_add(aL, by), by)
J:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if cc != 0 {
		goto cO
	}
	ov = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ov)
	eq = e8
cP:
	kM = 2
	kN = Y | kM
	er = eq - kM
	ow = t + 15
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(ow)
	if cc < 0 {
		goto cQ
	}
	kO = 43
cR:
	*(*uint8)(unsafe.Add(a, uint32(eq-1))) = uint8(kO)
	kP = 0
	bn = c - -64
	e4 = e3
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = base.I32_trunc_sat_f64_s(e4)
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[0]))))
	oy = ox | t&32
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(oy)
	e5 = base.F64_mul(base.F64_sub(e4, base.F64_convert_i32_s(kQ)), float64(16))
	kR = 1
	kS = bn + kR
	if base.B2i32(g&8 == kP)&base.B2i32(e <= kP)&base.F64_eq(e5, float64(0))|base.B2i32(kS-(c - -64) != kR) == 0 {
		goto cT
	}
	es = kS
cU:
	if base.F64_ne(e5, float64(0)) != 0 {
		bn = es
		e4 = e5
		goto cS
	}
	kT = s - er
	kU = kT + kN
	if 2147483645-kU < e {
		goto b
	}
	et = g & 73728
	kV = 2
	bo = es - (c - -64)
	if bo-kV < e {
		goto cV
	}
	kW = bo
cW:
	if e != 0 {
		goto cX
	}
	eu = bo
cY:
	ab = eu + kU
	if et|base.B2i32(d <= ab) != 0 {
		goto K
	}
	bp = d - ab
	ev = 256
	oA = base.B2i32(uint32(bp) < uint32(ev))
	if uint32(bp) < uint32(ev) {
		goto cZ
	}
	ew = ev
c0:
	if ew != 0 {
		goto c1
	}
c2:
	if oA == 0 {
		goto c3
	}
	kY = bp
c4:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oD&32 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	oE = Fn984(m, c+608, kY, l0)
	a = m.M
	b = m.StepsLeft
K:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oF&32 == 0 {
		goto c5
	}
c6:
	if base.B2i32(et != 65536)|base.B2i32(d <= ab) != 0 {
		goto L
	}
	bq = d - ab
	ey = 256
	oH = base.B2i32(uint32(bq) < uint32(ey))
	if uint32(bq) < uint32(ey) {
		goto c7
	}
	ez = ey
c8:
	if ez != 0 {
		goto c9
	}
da:
	if oH == 0 {
		goto db
	}
	k0 = bq
dc:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	oL = Fn984(m, c+608, k0, l0)
	a = m.M
	b = m.StepsLeft
L:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oM&32 == 0 {
		goto dd
	}
de:
	aF = eu - bo
	if aF <= 0 {
		goto M
	}
	eB = 256
	oO = base.B2i32(uint32(aF) < uint32(eB))
	if uint32(aF) < uint32(eB) {
		goto df
	}
	eC = eB
dg:
	if eC != 0 {
		goto dh
	}
di:
	if oO == 0 {
		goto dj
	}
	k2 = aF
dk:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oR&32 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	oS = Fn984(m, c+608, k2, l0)
	a = m.M
	b = m.StepsLeft
M:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oT&32 == 0 {
		goto dl
	}
dm:
	if base.B2i32(et != 8192)|base.B2i32(d <= ab) != 0 {
		goto N
	}
	br = d - ab
	eE = 256
	oV = base.B2i32(uint32(br) < uint32(eE))
	if uint32(br) < uint32(eE) {
		goto dn
	}
	eF = eE
do:
	if eF != 0 {
		goto dp
	}
dq:
	if oV == 0 {
		goto dr
	}
	k4 = br
ds:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oY&32 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	oZ = Fn984(m, c+608, k4, l0)
	a = m.M
	b = m.StepsLeft
N:
	if ab < d {
		goto dt
	}
	k5 = ab
du:
	h = n
	j = k5
	k = f
	l = i
	goto a
y:
	if base.B2i32(dS != 8192)|base.B2i32(d <= aa) != 0 {
		goto O
	}
	bm = d - aa
	el = 256
	oo = base.B2i32(uint32(bm) < uint32(el))
	if uint32(bm) < uint32(el) {
		goto dv
	}
	em = el
dw:
	if em != 0 {
		goto dx
	}
dy:
	if oo == 0 {
		goto dz
	}
	kw = bm
dA:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if or&32 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	os = Fn984(m, c+608, kw, l0)
	a = m.M
	b = m.StepsLeft
O:
	if aa < d {
		goto dB
	}
	kx = aa
dC:
	h = n
	j = kx
	k = f
	l = i
	goto a
dD:
	if p < 0 {
		eg = p
		goto P
	}
	if uint32(y) < uint32(z) {
		goto dE
	}
	kl = y + 4
dF:
	b9 = y
	bj = p
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(b9)))
	if km != 0 {
		goto dH
	}
	n9 = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(n9)
	aD = e9
dI:
	if y != b9 {
		goto dJ
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oa&32 == 0 {
		goto dK
	}
dL:
	ee = aD + 1
	if bj|ba == 0 {
		aE = ee
		goto v
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oc&32 != 0 {
		aE = ee
		goto v
	}
	m.StepsLeft = b - 1
	od = Fn984(m, 8582255, 1, l0)
	a = m.M
	b = m.StepsLeft
	aE = ee
v:
	ef = ah - aE
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oe&32 == 0 {
		goto dM
	}
dN:
	cb = bj - ef
	kr = b9 + 4
	if uint32(kl) <= uint32(kr) {
		eg = cb
		goto P
	}
	if 0 <= cb {
		b9 = kr
		bj = cb
		goto dG
	}
	eg = cb
P:
	eh = 18
	ks = eg + eh
	og = m.G0
	bk = og - 256
	m.G0 = bk
	if 0|base.B2i32(ks <= eh) != 0 {
		goto Q
	}
	bl = ks - eh
	ei = 256
	oh = base.B2i32(uint32(bl) < uint32(ei))
	if uint32(bl) < uint32(ei) {
		goto dO
	}
	ej = ei
dP:
	if ej != 0 {
		goto dQ
	}
dR:
	if oh == 0 {
		goto dS
	}
	ku = bl
dT:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ok&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ol = Fn984(m, bk, ku, l0)
	a = m.M
	b = m.StepsLeft
Q:
	m.G0 = bk + 256
	om = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if om&32 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	on = Fn984(m, dR, s-dR, l0)
	a = m.M
	b = m.StepsLeft
	goto y
dU:
	aG = q
	ao = h
	ac = 0
	ad = e
	aH = g
	aI = 8401515
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(cl))) = 28
	goto u
s:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mn != 46 {
		goto dV
	}
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if g7 == 42 {
		goto dW
	}
	hc = o + 1
	hd = g7 - 48
	if 9 < uint32(hd) {
		goto dX
	}
	he = hc
	cz = 0
	cA = hd
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cz) <= 214748364 {
		goto dZ
	}
	cB = -1
d0:
	cC = he + 1
	mq = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	hh = mq - 48
	if uint32(hh) < 10 {
		he = cC
		cz = cB
		cA = hh
		goto dY
	}
	aj = cC
	N = 1
	e = cB
q:
	cD = aj
	bE = 0
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	if uint32(hi-123) < 4294967238 {
		goto p
	}
	hj = 1
	n = cD + hj
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bE*58+hi)+uint32(_consts[1]))))
	if uint32((at-hj)&255) < 8 {
		cD = n
		bE = at
		goto d1
	}
	if at != 27 {
		goto d2
	}
	if 0 <= aq {
		goto p
	}
	ht = 0
	if l0 == ht {
		h = n
		j = ht
		k = f
		l = i
		goto a
	}
R:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cE&32 != 0 {
		goto u
	}
	bF = ai & -65537
	if ai&8192 != 0 {
		goto d3
	}
	g = ai
d4:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	cF = base.I32_extend8_s(hu)
	if hu&15 == 3 {
		goto d5
	}
	hv = cF
d6:
	if bE != 0 {
		goto d7
	}
	t = cF
d8:
	switch t - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto d9
	default:
		goto dU
	case 2:
		goto ea
	case 18:
		goto eb
	case 23, 55:
		bG = e
		aR = g
		cG = t
		goto S
	case 34:
		goto ec
	case 35, 40:
		goto ed
	case 44:
		goto ee
	case 45:
		goto ef
	case 46:
		goto eg
	case 47:
		goto eh
	case 50:
		goto ei
	case 52:
		goto ej
	}
ay:
	ap = h
	fe = fd
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = fe & 255
	if ff != 0 {
		goto el
	}
	Q = ap
	co = ap
T:
	bA = co - h
	fh = f ^ 2147483647
	if fh < bA {
		goto b
	}
	if l0 == 0 {
		goto U
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lE&32 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	lF = Fn984(m, h, bA, l0)
	a = m.M
	b = m.StepsLeft
U:
	if bA != 0 {
		h = Q
		j = bA
		k = f
		goto a
	}
	fi = Q + 1
	fj = -1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(Q)+1)))
	fk = cp - 48
	if 9 < uint32(fk) {
		aM = fi
		aN = cp
		aq = fj
		aO = l
		goto V
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if lG != 36 {
		aM = fi
		aN = cp
		aq = fj
		aO = l
		goto V
	}
	lH = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	aM = Q + 3
	aN = lH
	aq = fk
	aO = 1
V:
	cq = 0
	fl = aN - 32
	if 31 < uint32(fl) {
		goto em
	}
	fm = int32(1) << (uint(fl) % 32)
	if fm&75913 == 0 {
		goto en
	}
	fn = fm
	aP = aM + 1
	fo = cq
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = fn | fo
	cs = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	fp = 32
	fq = cs - fp
	if uint32(fp) <= uint32(fq) {
		B = aP
		aQ = cs
		R = cr
		goto z
	}
	fr = 1
	fs = fr << (uint(fq) % 32)
	if fs&75913 != 0 {
		fn = fs
		aP = aP + fr
		fo = cr
		goto eo
	}
	B = aP
	aQ = cs
	R = cr
z:
	if aQ == 42 {
		goto ep
	}
	fx = 0
	fy = aQ - 48
	if 9 < uint32(fy) {
		o = B
		ai = R
		d = fx
		i = aO
		goto s
	}
	ar = B
	as = fy
	bC = fx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bC) <= 214748364 {
		goto eq
	}
	lO = int32(*(*int8)(unsafe.Add(a, uint32(ar)+1)))
	fB = lO - 48
	if uint32(fB) < 10 {
		ar = ar + 1
		as = fB
		bC = -1
		goto W
	}
	goto b
er:
	fC = ap + 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	ap = fC
	fe = lP
	goto ek
el:
	if ff != 37 {
		goto er
	}
	bz = ap
	cm = ap
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if lC != 37 {
		Q = bz
		co = cm
		goto T
	}
	fg = cm + 1
	cn = bz + 2
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if lD == 37 {
		bz = cn
		cm = fg
		goto es
	}
	Q = cn
	co = fg
	goto T
em:
	B = aM
	aQ = aN
	R = cq
	goto z
en:
	B = aM
	aQ = aN
	R = cq
	goto z
ep:
	lI = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	ct = lI - 48
	if 9 < uint32(ct) {
		goto X
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if lJ != 36 {
		goto X
	}
	if l0 == 0 {
		goto et
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l3+ct<<3)))
	ft = lK
eu:
	cu = B + 3
	bB = ft
	cv = 1
ev:
	if 0 <= bB {
		o = cu
		ai = R
		d = bB
		i = cv
		goto s
	}
	o = cu
	ai = R | 8192
	d = 0 - bB
	i = cv
	goto s
X:
	if aO != 0 {
		goto p
	}
	fu = B + 1
	if l0 == 0 {
		goto ew
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fw + 4
	lL = *(*int32)(unsafe.Add(a, uint32(fw)))
	cu = fu
	bB = lL
	cv = 0
	goto ev
et:
	*(*int32)(unsafe.Add(a, uint32(l4+ct<<2))) = 10
	ft = 0
	goto eu
ew:
	fv = 0
	o = fu
	ai = R
	d = fv
	i = fv
	goto s
eq:
	bD = bC * 10
	lM = base.B2i32(uint32(bD^2147483647) < uint32(as))
	if uint32(bD^2147483647) < uint32(as) {
		goto ex
	}
	cw = bD + as
ey:
	lN = int32(*(*int8)(unsafe.Add(a, uint32(ar)+1)))
	fz = ar + 1
	fA = lN - 48
	if uint32(fA) < 10 {
		ar = fz
		as = fA
		bC = cw
		goto W
	}
	if uint32(bD^2147483647) < uint32(as) {
		goto b
	}
	o = fz
	ai = R
	d = cw
	i = aO
	goto s
ex:
	cw = -1
	goto ey
az:
	aJ = 0
	goto r
l:
	cx = L << 2
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cx+l4)))
	if mm != 0 {
		goto p
	}
	g6 = cx + 4
	if g6 != 40 {
		cx = g6
		goto ez
	}
	aJ = 1
	goto r
aA:
	L = 1
	goto l
aE:
	lS = *(*int32)(unsafe.Add(a, uint32(l2)))
	fM = (lS + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = fM + 8
	pu = *(*int64)(unsafe.Add(a, uint32(fM)))
	*(*int64)(unsafe.Add(a, uint32(C))) = pu
	goto c
aD:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fL + 4
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(fL))))
	*(*int64)(unsafe.Add(a, uint32(C))) = pt
	goto c
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fK + 4
	ps = int64(*(*int32)(unsafe.Add(a, uint32(fK))))
	*(*int64)(unsafe.Add(a, uint32(C))) = ps
	goto c
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fJ + 4
	lR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = lR
	goto c
aK:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	lQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	fI = (lQ + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = fI + 8
	qA = *(*float64)(unsafe.Add(a, uint32(fI)))
	*(*float64)(unsafe.Add(a, uint32(C))) = qA
	goto c
aI:
	fH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fH + 4
	pr = int64(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*int64)(unsafe.Add(a, uint32(C))) = pr
	goto c
aH:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fG + 4
	pq = int64(*(*int8)(unsafe.Add(a, uint32(fG))))
	*(*int64)(unsafe.Add(a, uint32(C))) = pq
	goto c
aG:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF + 4
	pp = int64(*(*uint16)(unsafe.Add(a, uint32(fF))))
	*(*int64)(unsafe.Add(a, uint32(C))) = pp
	goto c
aF:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fE + 4
	po = int64(*(*int16)(unsafe.Add(a, uint32(fE))))
	*(*int64)(unsafe.Add(a, uint32(C))) = po
	goto c
aL:
	L = 2
	goto l
aP:
	lV = *(*int32)(unsafe.Add(a, uint32(l2)))
	fW = (lV + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = fW + 8
	pB = *(*int64)(unsafe.Add(a, uint32(fW)))
	*(*int64)(unsafe.Add(a, uint32(D))) = pB
	goto d
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fV + 4
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(fV))))
	*(*int64)(unsafe.Add(a, uint32(D))) = pA
	goto d
aN:
	fU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fU + 4
	pz = int64(*(*int32)(unsafe.Add(a, uint32(fU))))
	*(*int64)(unsafe.Add(a, uint32(D))) = pz
	goto d
aM:
	fT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fT + 4
	lU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = lU
	goto d
aV:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	lT = *(*int32)(unsafe.Add(a, uint32(l2)))
	fS = (lT + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = fS + 8
	qB = *(*float64)(unsafe.Add(a, uint32(fS)))
	*(*float64)(unsafe.Add(a, uint32(D))) = qB
	goto d
aT:
	fR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fR + 4
	py = int64(*(*uint8)(unsafe.Add(a, uint32(fR))))
	*(*int64)(unsafe.Add(a, uint32(D))) = py
	goto d
aS:
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fQ + 4
	px = int64(*(*int8)(unsafe.Add(a, uint32(fQ))))
	*(*int64)(unsafe.Add(a, uint32(D))) = px
	goto d
aR:
	fP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fP + 4
	pw = int64(*(*uint16)(unsafe.Add(a, uint32(fP))))
	*(*int64)(unsafe.Add(a, uint32(D))) = pw
	goto d
aQ:
	fO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fO + 4
	pv = int64(*(*int16)(unsafe.Add(a, uint32(fO))))
	*(*int64)(unsafe.Add(a, uint32(D))) = pv
	goto d
aW:
	L = 3
	goto l
a0:
	lY = *(*int32)(unsafe.Add(a, uint32(l2)))
	f6 = (lY + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = f6 + 8
	pI = *(*int64)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(E))) = pI
	goto e
aZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f5 + 4
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(f5))))
	*(*int64)(unsafe.Add(a, uint32(E))) = pH
	goto e
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f4 + 4
	pG = int64(*(*int32)(unsafe.Add(a, uint32(f4))))
	*(*int64)(unsafe.Add(a, uint32(E))) = pG
	goto e
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f3 + 4
	lX = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = lX
	goto e
a6:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	lW = *(*int32)(unsafe.Add(a, uint32(l2)))
	f2 = (lW + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = f2 + 8
	qC = *(*float64)(unsafe.Add(a, uint32(f2)))
	*(*float64)(unsafe.Add(a, uint32(E))) = qC
	goto e
a4:
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f1 + 4
	pF = int64(*(*uint8)(unsafe.Add(a, uint32(f1))))
	*(*int64)(unsafe.Add(a, uint32(E))) = pF
	goto e
a3:
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f0 + 4
	pE = int64(*(*int8)(unsafe.Add(a, uint32(f0))))
	*(*int64)(unsafe.Add(a, uint32(E))) = pE
	goto e
a2:
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fZ + 4
	pD = int64(*(*uint16)(unsafe.Add(a, uint32(fZ))))
	*(*int64)(unsafe.Add(a, uint32(E))) = pD
	goto e
a1:
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fY + 4
	pC = int64(*(*int16)(unsafe.Add(a, uint32(fY))))
	*(*int64)(unsafe.Add(a, uint32(E))) = pC
	goto e
a7:
	L = 4
	goto l
bb:
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gg = (l6 + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gg + 8
	pP = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(F))) = pP
	goto f
ba:
	gf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gf + 4
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(gf))))
	*(*int64)(unsafe.Add(a, uint32(F))) = pO
	goto f
a9:
	ge = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ge + 4
	pN = int64(*(*int32)(unsafe.Add(a, uint32(ge))))
	*(*int64)(unsafe.Add(a, uint32(F))) = pN
	goto f
a8:
	gd = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gd + 4
	l5 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l5
	goto f
bh:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	lZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	gc = (lZ + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc + 8
	qD = *(*float64)(unsafe.Add(a, uint32(gc)))
	*(*float64)(unsafe.Add(a, uint32(F))) = qD
	goto f
bf:
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gb + 4
	pM = int64(*(*uint8)(unsafe.Add(a, uint32(gb))))
	*(*int64)(unsafe.Add(a, uint32(F))) = pM
	goto f
be:
	ga = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ga + 4
	pL = int64(*(*int8)(unsafe.Add(a, uint32(ga))))
	*(*int64)(unsafe.Add(a, uint32(F))) = pL
	goto f
bd:
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f9 + 4
	pK = int64(*(*uint16)(unsafe.Add(a, uint32(f9))))
	*(*int64)(unsafe.Add(a, uint32(F))) = pK
	goto f
bc:
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f8 + 4
	pJ = int64(*(*int16)(unsafe.Add(a, uint32(f8))))
	*(*int64)(unsafe.Add(a, uint32(F))) = pJ
	goto f
bi:
	L = 5
	goto l
bm:
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gr = (l9 + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gr + 8
	pW = *(*int64)(unsafe.Add(a, uint32(gr)))
	*(*int64)(unsafe.Add(a, uint32(G))) = pW
	goto g
bl:
	gq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gq + 4
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(gq))))
	*(*int64)(unsafe.Add(a, uint32(G))) = pV
	goto g
bk:
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gp + 4
	pU = int64(*(*int32)(unsafe.Add(a, uint32(gp))))
	*(*int64)(unsafe.Add(a, uint32(G))) = pU
	goto g
bj:
	gn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn + 4
	l8 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = l8
	goto g
bs:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	l7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gm = (l7 + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gm + 8
	qE = *(*float64)(unsafe.Add(a, uint32(gm)))
	*(*float64)(unsafe.Add(a, uint32(G))) = qE
	goto g
bq:
	gl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gl + 4
	pT = int64(*(*uint8)(unsafe.Add(a, uint32(gl))))
	*(*int64)(unsafe.Add(a, uint32(G))) = pT
	goto g
bp:
	gk = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gk + 4
	pS = int64(*(*int8)(unsafe.Add(a, uint32(gk))))
	*(*int64)(unsafe.Add(a, uint32(G))) = pS
	goto g
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gj + 4
	pR = int64(*(*uint16)(unsafe.Add(a, uint32(gj))))
	*(*int64)(unsafe.Add(a, uint32(G))) = pR
	goto g
bn:
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gi + 4
	pQ = int64(*(*int16)(unsafe.Add(a, uint32(gi))))
	*(*int64)(unsafe.Add(a, uint32(G))) = pQ
	goto g
bt:
	L = 6
	goto l
bx:
	mc = *(*int32)(unsafe.Add(a, uint32(l2)))
	gB = (mc + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gB + 8
	p3 = *(*int64)(unsafe.Add(a, uint32(gB)))
	*(*int64)(unsafe.Add(a, uint32(H))) = p3
	goto h
bw:
	gA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gA + 4
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(gA))))
	*(*int64)(unsafe.Add(a, uint32(H))) = p2
	goto h
bv:
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gz + 4
	p1 = int64(*(*int32)(unsafe.Add(a, uint32(gz))))
	*(*int64)(unsafe.Add(a, uint32(H))) = p1
	goto h
bu:
	gy = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gy + 4
	mb = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(H))) = mb
	goto h
bD:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ma = *(*int32)(unsafe.Add(a, uint32(l2)))
	gx = (ma + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gx + 8
	qF = *(*float64)(unsafe.Add(a, uint32(gx)))
	*(*float64)(unsafe.Add(a, uint32(H))) = qF
	goto h
bB:
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gw + 4
	p0 = int64(*(*uint8)(unsafe.Add(a, uint32(gw))))
	*(*int64)(unsafe.Add(a, uint32(H))) = p0
	goto h
bA:
	gv = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gv + 4
	pZ = int64(*(*int8)(unsafe.Add(a, uint32(gv))))
	*(*int64)(unsafe.Add(a, uint32(H))) = pZ
	goto h
bz:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 4
	pY = int64(*(*uint16)(unsafe.Add(a, uint32(gu))))
	*(*int64)(unsafe.Add(a, uint32(H))) = pY
	goto h
by:
	gt = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gt + 4
	pX = int64(*(*int16)(unsafe.Add(a, uint32(gt))))
	*(*int64)(unsafe.Add(a, uint32(H))) = pX
	goto h
bE:
	L = 7
	goto l
bI:
	mf = *(*int32)(unsafe.Add(a, uint32(l2)))
	gL = (mf + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gL + 8
	qa = *(*int64)(unsafe.Add(a, uint32(gL)))
	*(*int64)(unsafe.Add(a, uint32(I))) = qa
	goto i
bH:
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gK + 4
	p9 = int64(*(*uint32)(unsafe.Add(a, uint32(gK))))
	*(*int64)(unsafe.Add(a, uint32(I))) = p9
	goto i
bG:
	gJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gJ + 4
	p8 = int64(*(*int32)(unsafe.Add(a, uint32(gJ))))
	*(*int64)(unsafe.Add(a, uint32(I))) = p8
	goto i
bF:
	gI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gI + 4
	me = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(I))) = me
	goto i
bO:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	md = *(*int32)(unsafe.Add(a, uint32(l2)))
	gH = (md + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gH + 8
	qG = *(*float64)(unsafe.Add(a, uint32(gH)))
	*(*float64)(unsafe.Add(a, uint32(I))) = qG
	goto i
bM:
	gG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gG + 4
	p7 = int64(*(*uint8)(unsafe.Add(a, uint32(gG))))
	*(*int64)(unsafe.Add(a, uint32(I))) = p7
	goto i
bL:
	gF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gF + 4
	p6 = int64(*(*int8)(unsafe.Add(a, uint32(gF))))
	*(*int64)(unsafe.Add(a, uint32(I))) = p6
	goto i
bK:
	gE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gE + 4
	p5 = int64(*(*uint16)(unsafe.Add(a, uint32(gE))))
	*(*int64)(unsafe.Add(a, uint32(I))) = p5
	goto i
bJ:
	gD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gD + 4
	p4 = int64(*(*int16)(unsafe.Add(a, uint32(gD))))
	*(*int64)(unsafe.Add(a, uint32(I))) = p4
	goto i
bP:
	L = 8
	goto l
bT:
	mi = *(*int32)(unsafe.Add(a, uint32(l2)))
	gV = (mi + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gV + 8
	qh = *(*int64)(unsafe.Add(a, uint32(gV)))
	*(*int64)(unsafe.Add(a, uint32(J))) = qh
	goto j
bS:
	gU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gU + 4
	qg = int64(*(*uint32)(unsafe.Add(a, uint32(gU))))
	*(*int64)(unsafe.Add(a, uint32(J))) = qg
	goto j
bR:
	gT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gT + 4
	qf = int64(*(*int32)(unsafe.Add(a, uint32(gT))))
	*(*int64)(unsafe.Add(a, uint32(J))) = qf
	goto j
bQ:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gS + 4
	mh = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = mh
	goto j
bZ:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	mg = *(*int32)(unsafe.Add(a, uint32(l2)))
	gR = (mg + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = gR + 8
	qH = *(*float64)(unsafe.Add(a, uint32(gR)))
	*(*float64)(unsafe.Add(a, uint32(J))) = qH
	goto j
bX:
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gQ + 4
	qe = int64(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	*(*int64)(unsafe.Add(a, uint32(J))) = qe
	goto j
bW:
	gP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gP + 4
	qd = int64(*(*int8)(unsafe.Add(a, uint32(gP))))
	*(*int64)(unsafe.Add(a, uint32(J))) = qd
	goto j
bV:
	gO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gO + 4
	qc = int64(*(*uint16)(unsafe.Add(a, uint32(gO))))
	*(*int64)(unsafe.Add(a, uint32(J))) = qc
	goto j
bU:
	gN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gN + 4
	qb = int64(*(*int16)(unsafe.Add(a, uint32(gN))))
	*(*int64)(unsafe.Add(a, uint32(J))) = qb
	goto j
b0:
	L = 9
	goto l
b4:
	ml = *(*int32)(unsafe.Add(a, uint32(l2)))
	g5 = (ml + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = g5 + 8
	qo = *(*int64)(unsafe.Add(a, uint32(g5)))
	*(*int64)(unsafe.Add(a, uint32(K))) = qo
	goto k
b3:
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g4 + 4
	qn = int64(*(*uint32)(unsafe.Add(a, uint32(g4))))
	*(*int64)(unsafe.Add(a, uint32(K))) = qn
	goto k
b2:
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g3 + 4
	qm = int64(*(*int32)(unsafe.Add(a, uint32(g3))))
	*(*int64)(unsafe.Add(a, uint32(K))) = qm
	goto k
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g2 + 4
	mk = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = mk
	goto k
ca:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	mj = *(*int32)(unsafe.Add(a, uint32(l2)))
	g1 = (mj + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = g1 + 8
	qI = *(*float64)(unsafe.Add(a, uint32(g1)))
	*(*float64)(unsafe.Add(a, uint32(K))) = qI
	goto k
b8:
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g0 + 4
	ql = int64(*(*uint8)(unsafe.Add(a, uint32(g0))))
	*(*int64)(unsafe.Add(a, uint32(K))) = ql
	goto k
b7:
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gZ + 4
	qk = int64(*(*int8)(unsafe.Add(a, uint32(gZ))))
	*(*int64)(unsafe.Add(a, uint32(K))) = qk
	goto k
b6:
	gY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gY + 4
	qj = int64(*(*uint16)(unsafe.Add(a, uint32(gY))))
	*(*int64)(unsafe.Add(a, uint32(K))) = qj
	goto k
b5:
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gX + 4
	qi = int64(*(*int16)(unsafe.Add(a, uint32(gX))))
	*(*int64)(unsafe.Add(a, uint32(K))) = qi
	goto k
dV:
	aj = o
	N = 0
	e = -1
	goto q
dW:
	mo = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	cy = mo - 48
	if 9 < uint32(cy) {
		goto Y
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if mp != 36 {
		goto Y
	}
	if l0 == 0 {
		goto eA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l3+cy<<3)))
	aj = o + 4
	N = base.B2i32(0 <= g8)
	e = g8
	goto q
Y:
	if i != 0 {
		goto p
	}
	g9 = o + 2
	if l0 == 0 {
		goto eB
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ha + 4
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	aj = g9
	N = base.B2i32(0 <= hb)
	e = hb
	goto q
eA:
	*(*int32)(unsafe.Add(a, uint32(l4+cy<<2))) = 10
	aj = o + 4
	N = 1
	e = 0
	goto q
eB:
	aj = g9
	N = 1
	e = 0
	goto q
dX:
	aj = hc
	N = 1
	e = 0
	goto q
dZ:
	hf = cz * 10
	if uint32(hf^2147483647) < uint32(cA) {
		goto eC
	}
	hg = hf + cA
eD:
	cB = hg
	goto d0
eC:
	hg = -1
	goto eD
d2:
	if at == 0 {
		goto p
	}
	if 0 <= aq {
		goto eE
	}
	if l0 == 0 {
		goto eF
	}
	O = c + 40
	switch at - 9 {
	case 0:
		goto eG
	case 1, 4, 14:
		goto eH
	case 2, 5, 11, 15:
		goto eI
	case 3, 10, 12, 13:
		goto eJ
	case 6:
		goto eK
	case 7:
		goto eL
	case 8:
		goto eM
	case 9:
		goto eN
	case 16:
		goto eO
	case 17:
		goto eP
	default:
	}
m:
	goto R
eE:
	if l0 != 0 {
		qp = *(*int64)(unsafe.Add(a, uint32(l3+aq<<3)))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = qp
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aq<<2))) = at
	fa = n
	fb = f
	fc = i
	goto ax
eF:
	aJ = 0
	goto r
eJ:
	mt = *(*int32)(unsafe.Add(a, uint32(l2)))
	hs = (mt + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = hs + 8
	qw = *(*int64)(unsafe.Add(a, uint32(hs)))
	*(*int64)(unsafe.Add(a, uint32(O))) = qw
	goto m
eI:
	hr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hr + 4
	qv = int64(*(*uint32)(unsafe.Add(a, uint32(hr))))
	*(*int64)(unsafe.Add(a, uint32(O))) = qv
	goto m
eH:
	hq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hq + 4
	qu = int64(*(*int32)(unsafe.Add(a, uint32(hq))))
	*(*int64)(unsafe.Add(a, uint32(O))) = qu
	goto m
eG:
	hp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hp + 4
	ms = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ms
	goto m
eP:
	m.StepsLeft = b - 1
	Fn1056(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	mr = *(*int32)(unsafe.Add(a, uint32(l2)))
	ho = (mr + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = ho + 8
	qJ = *(*float64)(unsafe.Add(a, uint32(ho)))
	*(*float64)(unsafe.Add(a, uint32(O))) = qJ
	goto m
eN:
	hn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hn + 4
	qt = int64(*(*uint8)(unsafe.Add(a, uint32(hn))))
	*(*int64)(unsafe.Add(a, uint32(O))) = qt
	goto m
eM:
	hm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hm + 4
	qs = int64(*(*int8)(unsafe.Add(a, uint32(hm))))
	*(*int64)(unsafe.Add(a, uint32(O))) = qs
	goto m
eL:
	hl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hl + 4
	qr = int64(*(*uint16)(unsafe.Add(a, uint32(hl))))
	*(*int64)(unsafe.Add(a, uint32(O))) = qr
	goto m
eK:
	hk = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hk + 4
	qq = int64(*(*int16)(unsafe.Add(a, uint32(hk))))
	*(*int64)(unsafe.Add(a, uint32(O))) = qq
	goto m
d3:
	g = bF
	goto d4
d9:
	na = base.B2i32(e < 0)
	if N&na != 0 {
		goto b
	}
	ch = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	if base.I64_reinterpret_f64(ch) < 0 {
		goto eQ
	}
	if g&2048 != 0 {
		goto eR
	}
	c8 = g & 1
	if c8 != 0 {
		goto eS
	}
	h6 = 8401526
eT:
	Y = c8
	av = h6
	A = ch
	bM = base.B2i32(c8 == 0)
Z:
	if base.F64_lt(A, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto eU
	}
	a3 = c + 92
	ln = base.I64_reinterpret_f64(A)
	ii = 2047
	dg = base.I32_wrap_i64(int64(uint64(ln)>>52)) & ii
	if dg != ii {
		goto eV
	}
	lq = A
eW:
	ci = lq
aa:
	aL = base.F64_add(ci, ci)
	if base.F64_ne(aL, float64(0)) != 0 {
		goto eX
	}
	il = t | 32
	if il == 97 {
		goto I
	}
	nq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if e < 0 {
		goto eY
	}
	im = e
eZ:
	ak = nq
	bO = il
	lr = aL
	al = im
e0:
	bP = 0
	nr = base.B2i32(ak < bP)
	if ak < bP {
		goto e1
	}
	ip = 288
e2:
	v = c + 96 + ip
	dh = v
	e0 = lr
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = base.I32_trunc_sat_f64_u(e0)
	*(*int32)(unsafe.Add(a, uint32(dh))) = iq
	di = dh + 4
	ls = base.F64_mul(base.F64_sub(e0, base.F64_convert_i32_u(iq)), float64(1e+09))
	if base.F64_ne(ls, float64(0)) != 0 {
		dh = di
		e0 = ls
		goto e3
	}
	if ak <= 0 {
		goto e4
	}
	dj = di
	dk = ak
	ax = v
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = 29
	if uint32(ir) <= uint32(dk) {
		goto e6
	}
	dl = dk
e7:
	is = dj - 4
	if uint32(is) < uint32(ax) {
		a4 = ax
		goto ab
	}
	bQ = is
	lo = 0
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = int64(*(*uint32)(unsafe.Add(a, uint32(bQ))))
	eY = qy<<(uint(base.I64_extend_i32_u(dl))%64) + lo
	lp = 1000000000
	eZ = base.I64_div_u_s(eY, lp)
	qz = eY - eZ*lp
	*(*uint32)(unsafe.Add(a, uint32(bQ))) = uint32(qz)
	it = bQ - 4
	if uint32(ax) <= uint32(it) {
		bQ = it
		lo = eZ
		goto e8
	}
	if uint64(eY) < 1000000000 {
		a4 = ax
		goto ab
	}
	iu = ax - 4
	*(*uint32)(unsafe.Add(a, uint32(iu))) = uint32(eZ)
	a4 = iu
ab:
	a5 = dj
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a4) < uint32(a5) {
		goto fa
	}
fb:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bR = nt - dl
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bR
	if 0 < bR {
		dj = a5
		dk = bR
		ax = a4
		goto e5
	}
	dm = a5
	dn = bR
	do = a4
fc:
	if dn < 0 {
		goto fd
	}
	Z = dm
	x = do
fe:
	if uint32(Z) <= uint32(x) {
		az = 0
		goto ac
	}
	iG = (v - x) >> 2 * 9
	iH = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(iH) < 10 {
		az = iG
		goto ac
	}
	iI = 10
	iJ = iG
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = iJ + 1
	iL = iI * 10
	if uint32(iL) <= uint32(iH) {
		iI = iL
		iJ = iK
		goto ff
	}
	az = iK
ac:
	if bO != 102 {
		goto fg
	}
	iM = 0
fh:
	iN = base.B2i32(bO == 103)
	iO = al - iM - iN&base.B2i32(al != 0)
	iP = 9
	if iO < (Z-v)>>2*iP-iP {
		goto fi
	}
	dD = Z
	y = x
	r = az
fj:
	z = dD
	dE = dD - v
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = base.B2i32(uint32(z) <= uint32(y))
	if uint32(z) <= uint32(y) {
		goto fl
	}
	jk = 4
	jl = z - jk
	nC = *(*int32)(unsafe.Add(a, uint32(jl)))
	if nC == 0 {
		z = jl
		dE = dE - jk
		goto fk
	}
fl:
	if iN == 0 {
		goto fm
	}
	jm = -1
	if al != 0 {
		goto fn
	}
	dF = 1
fo:
	jn = base.B2i32(r < dF) & base.B2i32(-5 < r)
	if jn != 0 {
		goto fp
	}
	jo = jm
fq:
	a8 = jo + dF
	if jn != 0 {
		goto fr
	}
	jp = -2
fs:
	bZ = jp + t
	jq = g & 8
	if jq != 0 {
		p = a8
		aB = bZ
		ba = jq
		goto A
	}
	jr = -9
	if uint32(z) <= uint32(y) {
		a9 = jr
		goto B
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z-4)))
	if dG == 0 {
		a9 = jr
		goto B
	}
	js = 0
	nD = base.I32_rem_u_s(dG, int32(10))
	if nD != 0 {
		a9 = js
		goto B
	}
	jt = js
	ju = 10
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = jt - 1
	jw = ju * 10
	nE = base.I32_rem_u_s(dG, jw)
	if nE == 0 {
		jt = jv
		ju = jw
		goto ft
	}
	a9 = jv
B:
	jx = dE >> 2 * 9
	if bZ&-33 == 70 {
		goto fu
	}
	dJ = 0
	jA = jx + r + a9 - 9
	if dJ < jA {
		goto fv
	}
	dK = dJ
fw:
	if a8 < dK {
		goto fx
	}
	jB = dK
fy:
	p = jB
	aB = bZ
	ba = dJ
A:
	dL = p | ba
	if dL != 0 {
		goto fz
	}
	jC = 2147483646
fA:
	if jC < p {
		goto b
	}
	jD = 0
	dM = p + base.B2i32(dL != jD) + 1
	nF = base.B2i32(aB&-33 != 70)
	if nF == jD {
		goto fB
	}
	if r == 0 {
		goto fC
	}
	jG = r >> 31
	b0 = r ^ jG - jG
	jH = s
	jI = s
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = 1
	dN = jH - jJ
	jK = 10
	jL = base.I32_div_u_s(b0, jK)
	nG = b0 - jL*jK | 48
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(nG)
	jM = jI - jJ
	if 9 < uint32(b0) {
		b0 = jL
		jH = dN
		jI = jM
		goto fD
	}
	dO = dN
	b1 = jM
fE:
	if 1 < s-b1 {
		b2 = dO
		goto ad
	}
	dP = dO + (c + 62 - b1)
	jN = b1 - c - 62
	if jN == 0 {
		b2 = dP
		goto ad
	}
	base.MemoryFill(m, dP, int32(48), jN)
	b2 = dP
ad:
	dQ = b2 - 2
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(aB)
	if r < 0 {
		goto fF
	}
	jO = 43
fG:
	*(*uint8)(unsafe.Add(a, uint32(b2-1))) = uint8(jO)
	jP = s - dQ
	if dM^2147483647 < jP {
		goto b
	}
	jQ = jP
	dR = dQ
fH:
	jR = jQ + dM
	if Y^2147483647 < jR {
		goto b
	}
	dS = g & 73728
	aa = jR + Y
	if dS|base.B2i32(d <= aa) != 0 {
		goto ae
	}
	bb = d - aa
	dT = 256
	nH = base.B2i32(uint32(bb) < uint32(dT))
	if uint32(bb) < uint32(dT) {
		goto fI
	}
	dU = dT
fJ:
	if dU != 0 {
		goto fK
	}
fL:
	if nH == 0 {
		goto fM
	}
	jT = bb
fN:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nK&32 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	nL = Fn984(m, c+608, jT, l0)
	a = m.M
	b = m.StepsLeft
ae:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nM&32 == 0 {
		goto fO
	}
fP:
	if base.B2i32(dS != 65536)|base.B2i32(d <= aa) != 0 {
		goto af
	}
	bc = d - aa
	dW = 256
	nO = base.B2i32(uint32(bc) < uint32(dW))
	if uint32(bc) < uint32(dW) {
		goto fQ
	}
	dX = dW
fR:
	if dX != 0 {
		goto fS
	}
fT:
	if nO == 0 {
		goto fU
	}
	jV = bc
fV:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nR&32 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	nS = Fn984(m, c+608, jV, l0)
	a = m.M
	b = m.StepsLeft
af:
	if aB&-33 != 70 {
		goto dD
	}
	if uint32(v) < uint32(y) {
		goto fW
	}
	b3 = y
fX:
	bd = b3
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if jW != 0 {
		goto fZ
	}
	if bd != b3 {
		d0 = 9
		goto ag
	}
f0:
	nU = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(nU)
	aC = e9
w:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nV&32 == 0 {
		goto f1
	}
f2:
	b6 = bd + 4
	if uint32(b6) <= uint32(v) {
		bd = b6
		goto fY
	}
	if dL == 0 {
		goto ah
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nX&32 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	nY = Fn984(m, 8582255, 1, l0)
	a = m.M
	b = m.StepsLeft
ah:
	if p <= 0 {
		goto f3
	}
	if uint32(z) <= uint32(b6) {
		goto f4
	}
	d2 = b6
	bf = p
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if j5 == 0 {
		goto f6
	}
	b7 = j5
	j6 = ah
	j7 = ah
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = 1
	bg = j6 - j8
	j9 = 10
	ka = base.I32_div_u_s(b7, j9)
	nZ = b7 - ka*j9 | 48
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(nZ)
	kb = j7 - j8
	if 9 < uint32(b7) {
		b7 = ka
		j6 = bg
		j7 = kb
		goto f7
	}
	if uint32(bg) <= uint32(c - -64) {
		d5 = bg
		goto ai
	}
	kc = bg
	d3 = kb
f8:
	kd = c - -64
	d4 = kc + kd - d3
	ke = d3 - kd
	if ke == 0 {
		d5 = d4
		goto ai
	}
	base.MemoryFill(m, d4, int32(48), ke)
	d5 = d4
ai:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n0&32 == 0 {
		goto f9
	}
ga:
	d6 = bf - 9
	kh = d2 + 4
	if uint32(z) <= uint32(kh) {
		b8 = d6
		goto C
	}
	if 9 < bf {
		d2 = kh
		bf = d6
		goto f5
	}
	b8 = d6
C:
	d7 = 9
	ki = b8 + d7
	n2 = m.G0
	bh = n2 - 256
	m.G0 = bh
	if 0|base.B2i32(ki <= d7) != 0 {
		goto aj
	}
	bi = ki - d7
	d8 = 256
	n3 = base.B2i32(uint32(bi) < uint32(d8))
	if uint32(bi) < uint32(d8) {
		goto gb
	}
	d9 = d8
gc:
	if d9 != 0 {
		goto gd
	}
ge:
	if n3 == 0 {
		goto gf
	}
	kk = bi
gg:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n6&32 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	n7 = Fn984(m, bh, kk, l0)
	a = m.M
	b = m.StepsLeft
aj:
	m.G0 = bh + 256
	goto y
t:
	m4 = m.G0
	aZ = m4 - 256
	m.G0 = aZ
	if (g^8192)&73728|base.B2i32(d <= X) != 0 {
		goto ak
	}
	a0 = d - X
	c5 = 256
	m5 = base.B2i32(uint32(a0) < uint32(c5))
	if uint32(a0) < uint32(c5) {
		goto gh
	}
	c6 = c5
gi:
	if c6 != 0 {
		goto gj
	}
gk:
	if m5 == 0 {
		goto gl
	}
	h4 = a0
gm:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m8&32 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	m9 = Fn984(m, aZ, h4, l0)
	a = m.M
	b = m.StepsLeft
ak:
	m.G0 = aZ + 256
	if X < d {
		goto gn
	}
	h5 = X
gp:
	h = n
	j = h5
	k = f
	l = i
	goto a
al:
	aW = 0
	cW = cV
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if hX == 0 {
		u = aW
		goto am
	}
	hY = c + 4
	if hY == 0 {
		goto gr
	}
	m.StepsLeft = b - 1
	mU = Fn963(m, hY, hX)
	a = m.M
	b = m.StepsLeft
	bL = mU
gs:
	if bL < 0 {
		goto u
	}
	if uint32(cU-aW) < uint32(bL) {
		u = aW
		goto am
	}
	cX = aW + bL
	if uint32(cX) < uint32(cU) {
		aW = cX
		cW = cW + 4
		goto gq
	}
	u = cX
am:
	if u < 0 {
		goto b
	}
	mV = m.G0
	aX = mV - 256
	m.G0 = aX
	if g&73728|base.B2i32(d <= u) != 0 {
		goto an
	}
	aY = d - u
	cY = 256
	mW = base.B2i32(uint32(aY) < uint32(cY))
	if uint32(aY) < uint32(cY) {
		goto gt
	}
	cZ = cY
gu:
	if cZ != 0 {
		goto gv
	}
gw:
	if mW == 0 {
		goto gx
	}
	h0 = aY
gy:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mZ&32 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	m0 = Fn984(m, aX, h0, l0)
	a = m.M
	b = m.StepsLeft
an:
	m.G0 = aX + 256
	if u == 0 {
		goto gz
	}
	h1 = 0
	c1 = cV
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if h2 == 0 {
		X = u
		goto t
	}
	c2 = c + 4
	if c2 == 0 {
		goto gB
	}
	m.StepsLeft = b - 1
	m1 = Fn963(m, c2, h2)
	a = m.M
	b = m.StepsLeft
	c3 = m1
gC:
	c4 = c3 + h1
	if uint32(u) < uint32(c4) {
		X = u
		goto t
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m2&32 == 0 {
		goto gD
	}
gE:
	if uint32(c4) < uint32(u) {
		h1 = c4
		c1 = c1 + 4
		goto gA
	}
	X = u
	goto t
gF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(lm)
	hW = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hW
	cU = -1
	cV = hW
	goto al
eb:
	if e != 0 {
		goto gG
	}
	cQ = 0
	mO = m.G0
	aU = mO - 256
	m.G0 = aU
	if g&73728|base.B2i32(d <= cQ) != 0 {
		goto ao
	}
	aV = d - cQ
	cR = 256
	mP = base.B2i32(uint32(aV) < uint32(cR))
	if uint32(aV) < uint32(cR) {
		goto gH
	}
	cS = cR
gI:
	if cS != 0 {
		goto gJ
	}
gK:
	if mP == 0 {
		goto gL
	}
	hV = aV
gM:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mS&32 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	mT = Fn984(m, aU, hV, l0)
	a = m.M
	b = m.StepsLeft
ao:
	m.G0 = aU + 256
	X = cQ
	goto t
ea:
	lm = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(lm == 0) == 0 {
		goto gF
	}
	k6 = 0
	goto H
ap:
	hR = 2147483647
	if uint32(hR) <= uint32(e) {
		goto gN
	}
	cN = e
gO:
	m.StepsLeft = b - 1
	hS = Fn1010(m, au, 0, cN)
	a = m.M
	b = m.StepsLeft
	if hS != 0 {
		goto gP
	}
	bK = cN
gQ:
	cO = bK + au
	cP = 0
	hT = 8401515
	if cP <= e {
		aG = cO
		ao = au
		ac = cP
		ad = bK
		aH = bF
		aI = hT
		goto o
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if mM == 0 {
		aG = cO
		ao = au
		ac = cP
		ad = bK
		aH = bF
		aI = hT
		goto o
	}
	goto b
ei:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hP != 0 {
		goto gR
	}
	hQ = 8593826
gS:
	au = hQ
	goto ap
ee:
	hN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(hN) <= 76 {
		goto gT
	}
	hO = 0
gU:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(hO<<1)+uint32(_consts[2]))))
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI+52)+92))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+20))
	m.StepsLeft = b - 1
	mL = Fn948(m, mH+25349936, mK)
	a = m.M
	b = m.StepsLeft
	au = mL
	goto ap
ec:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	k6 = mG
	goto H
n:
	if N&base.B2i32(w < 0) != 0 {
		goto b
	}
	if N != 0 {
		goto gV
	}
	cM = W
gW:
	ll = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if ll != 0 {
		goto aq
	}
	if w != 0 {
		goto aq
	}
	aG = q
	ao = q
	ac = U
	ad = 0
	aH = cM
	aI = V
	goto o
x:
	if uint64(aK) < 4294967296 {
		goto gX
	}
	hH = q
	cg = aK
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = hH - 1
	lk = 10
	eW = base.I64_div_u_s(cg, lk)
	mE = base.I32_wrap_i64(cg-eW*lk) | 48
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(mE)
	if 42949672959 < uint64(cg) {
		hH = cJ
		cg = eW
		goto gY
	}
	cK = cJ
	eX = eW
gZ:
	if eX == 0 {
		T = cK
		w = e
		U = aS
		V = aT
		W = g
		goto n
	}
	bJ = base.I32_wrap_i64(eX)
	hI = cK
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = hI - 1
	hJ = 10
	hK = base.I32_div_u_s(bJ, hJ)
	mF = bJ - hK*hJ | 48
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(mF)
	if 9 < uint32(bJ) {
		bJ = hK
		hI = cL
		goto g0
	}
	T = cL
	w = e
	U = aS
	V = aT
	W = g
	goto n
ed:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if cf < 0 {
		goto g1
	}
	if g&2048 != 0 {
		goto g2
	}
	hF = g & 1
	if hF != 0 {
		goto g3
	}
	hG = 8401515
g4:
	aS = hF
	aK = cf
	aT = hG
	goto x
eg:
	lh = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(lh == 0) == 0 {
		goto g5
	}
	bI = q
g6:
	cI = 0
	hC = 8401515
	if g&8 == cI {
		T = bI
		w = e
		U = cI
		V = hC
		W = g
		goto n
	}
	hD = c + 41 - bI
	if hD < e {
		goto g7
	}
	hE = hD
g8:
	T = bI
	w = hE
	U = cI
	V = hC
	W = g
	goto n
S:
	hy = 0
	hz = 8401515
	lf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if lf == 0 {
		goto g9
	}
	hA = q
	eU = lf
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = hA - 1
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eU)&15)+uint32(_consts[0]))))
	mC = mB | cG&32
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(mC)
	lg = int64(uint64(eU) >> 4)
	if lg != 0 {
		hA = bH
		eU = lg
		goto ha
	}
	if aR&8 == 0 {
		T = bH
		w = bG
		U = hy
		V = hz
		W = aR
		goto n
	}
	T = bH
	w = bG
	U = 2
	V = int32(uint32(cG)>>4) + 8401515
	W = aR
	goto n
eh:
	hw = 8
	if uint32(e) <= uint32(hw) {
		goto hb
	}
	hx = e
hc:
	bG = hx
	aR = g | 8
	cG = 120
	goto S
ef:
	S = 0
	switch bE {
	case 0:
		goto hd
	case 1:
		goto he
	case 2:
		goto hf
	case 3:
		goto hg
	case 4:
		goto hh
	default:
		h = n
		j = S
		k = f
		l = i
		goto a
	case 6:
		goto hi
	case 7:
		goto hj
	}
ej:
	qx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aS = 0
	aK = qx
	aT = 8401515
	goto x
d5:
	hv = cF & -45
	goto d6
d7:
	t = hv
	goto d8
hj:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(mA))) = base.I64_extend_i32_s(f)
	h = n
	j = S
	k = f
	l = i
	goto a
hi:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(mz))) = f
	h = n
	j = S
	k = f
	l = i
	goto a
hh:
	my = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(f)
	h = n
	j = S
	k = f
	l = i
	goto a
hg:
	mx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*uint16)(unsafe.Add(a, uint32(mx))) = uint16(f)
	h = n
	j = S
	k = f
	l = i
	goto a
hf:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(mw))) = base.I64_extend_i32_s(f)
	h = n
	j = S
	k = f
	l = i
	goto a
he:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(mv))) = f
	h = n
	j = S
	k = f
	l = i
	goto a
hd:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(mu))) = f
	h = n
	j = S
	k = f
	l = i
	goto a
hb:
	hx = hw
	goto hc
g9:
	T = q
	w = bG
	U = hy
	V = hz
	W = aR
	goto n
g5:
	hB = q
	eV = lh
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = hB - 1
	mD = base.I32_wrap_i64(eV)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(mD)
	li = int64(uint64(eV) >> 3)
	if li != 0 {
		hB = cH
		eV = li
		goto hk
	}
	bI = cH
	goto g6
g7:
	hE = e
	goto g8
g1:
	lj = 0 - cf
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lj
	aS = 1
	aK = lj
	aT = 8401515
	goto x
g2:
	aS = 1
	aK = cf
	aT = 8401516
	goto x
g3:
	hG = 8401517
	goto g4
gX:
	cK = q
	eX = aK
	goto gZ
gV:
	cM = W & -65537
	goto gW
aq:
	hL = base.B2i32(ll == 0) + (q - T)
	if hL < w {
		goto hl
	}
	hM = hL
hm:
	aG = q
	ao = T
	ac = U
	ad = hM
	aH = cM
	aI = V
	goto o
hl:
	hM = w
	goto hm
gT:
	hO = hN
	goto gU
gR:
	hQ = hP
	goto gS
gN:
	cN = hR
	goto gO
gP:
	bK = hS - au
	goto gQ
gG:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cU = e
	cV = mN
	goto al
gH:
	cS = aV
	goto gI
gJ:
	base.MemoryFill(m, aU, int32(32), cS)
	goto gK
gL:
	hU = aV
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mQ&32 == 0 {
		goto ho
	}
hp:
	cT = hU - 256
	if 255 < uint32(cT) {
		hU = cT
		goto hn
	}
	hV = cT
	goto gM
ho:
	m.StepsLeft = b - 1
	mR = Fn984(m, aU, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto hp
gr:
	bL = 0
	goto gs
gt:
	cZ = aY
	goto gu
gv:
	base.MemoryFill(m, aX, int32(32), cZ)
	goto gw
gx:
	hZ = aY
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mX&32 == 0 {
		goto hr
	}
hs:
	c0 = hZ - 256
	if 255 < uint32(c0) {
		hZ = c0
		goto hq
	}
	h0 = c0
	goto gy
hr:
	m.StepsLeft = b - 1
	mY = Fn984(m, aX, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto hs
gz:
	X = 0
	goto t
gB:
	c3 = 0
	goto gC
gD:
	m.StepsLeft = b - 1
	m3 = Fn984(m, c2, c3, l0)
	a = m.M
	b = m.StepsLeft
	goto gE
gh:
	c6 = a0
	goto gi
gj:
	base.MemoryFill(m, aZ, int32(32), c6)
	goto gk
gl:
	h3 = a0
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m6&32 == 0 {
		goto hu
	}
hv:
	c7 = h3 - 256
	if 255 < uint32(c7) {
		h3 = c7
		goto ht
	}
	h4 = c7
	goto gm
hu:
	m.StepsLeft = b - 1
	m7 = Fn984(m, aZ, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto hv
gn:
	h5 = d
	goto gp
eQ:
	Y = 1
	av = 8401525
	A = base.F64_neg(ch)
	bM = 0
	goto Z
eR:
	Y = 1
	av = 8401528
	A = ch
	bM = 0
	goto Z
eS:
	h6 = 8401531
	goto eT
eU:
	aw = Y + 3
	if g&8192|base.B2i32(uint32(d) <= uint32(aw)) != 0 {
		bN = cE
		goto ar
	}
	a1 = d - aw
	c9 = 256
	nb = base.B2i32(uint32(a1) < uint32(c9))
	if uint32(a1) < uint32(c9) {
		goto hw
	}
	da = c9
hx:
	if da != 0 {
		goto hy
	}
hz:
	if nb == 0 {
		goto hA
	}
	h8 = a1
	dc = cE
hB:
	if dc&32 != 0 {
		bN = dc
		goto ar
	}
	m.StepsLeft = b - 1
	nf = Fn984(m, c+608, h8, l0)
	a = m.M
	b = m.StepsLeft
	ng = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = ng
ar:
	if bN&32 != 0 {
		goto hC
	}
	m.StepsLeft = b - 1
	nh = Fn984(m, av, Y, l0)
	a = m.M
	b = m.StepsLeft
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	h9 = ni
hD:
	if h9&32 == 0 {
		goto hE
	}
hF:
	if base.B2i32(g&73728 != 8192)|base.B2i32(uint32(d) <= uint32(aw)) != 0 {
		goto as
	}
	a2 = d - aw
	dd = 256
	nk = base.B2i32(uint32(a2) < uint32(dd))
	if uint32(a2) < uint32(dd) {
		goto hG
	}
	de = dd
hH:
	if de != 0 {
		goto hI
	}
hJ:
	if nk == 0 {
		goto hK
	}
	ig = a2
hL:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nn&32 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	no = Fn984(m, c+608, ig, l0)
	a = m.M
	b = m.StepsLeft
as:
	if uint32(aw) < uint32(d) {
		goto hM
	}
	ih = aw
hN:
	h = n
	j = ih
	k = f
	l = i
	goto a
hw:
	da = a1
	goto hx
hy:
	base.MemoryFill(m, c+608, int32(32), da)
	goto hz
hA:
	h7 = a1
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nc&32 == 0 {
		goto hP
	}
hQ:
	db = h7 - 256
	if 255 < uint32(db) {
		h7 = db
		goto hO
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0)))
	h8 = db
	dc = ne
	goto hB
hP:
	m.StepsLeft = b - 1
	nd = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto hQ
hC:
	h9 = bN
	goto hD
hE:
	ia = t & 32
	if ia != 0 {
		goto hR
	}
	ib = 8555919
hS:
	if ia != 0 {
		goto hT
	}
	ic = 8561165
hU:
	if base.F64_ne(A, A) != 0 {
		goto hV
	}
	id = ic
hW:
	m.StepsLeft = b - 1
	nj = Fn984(m, id, 3, l0)
	a = m.M
	b = m.StepsLeft
	goto hF
hR:
	ib = 8477138
	goto hS
hT:
	ic = 8497340
	goto hU
hV:
	id = ib
	goto hW
hG:
	de = a2
	goto hH
hI:
	base.MemoryFill(m, c+608, int32(32), de)
	goto hJ
hK:
	ie = a2
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nl&32 == 0 {
		goto hY
	}
hZ:
	df = ie - 256
	if 255 < uint32(df) {
		ie = df
		goto hX
	}
	ig = df
	goto hL
hY:
	m.StepsLeft = b - 1
	nm = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto hZ
hM:
	ih = d
	goto hN
h0:
	in = ij - 29
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = in
	if e < 0 {
		goto h1
	}
	io = e
h2:
	ak = in
	bO = ik
	lr = base.F64_mul(aL, float64(2.68435456e+08))
	al = io
	goto e0
eV:
	if dg != 0 {
		*(*int32)(unsafe.Add(a, uint32(a3))) = dg - 1022
		lq = base.F64_reinterpret_i64(ln&-9218868437227405313 | 4602678819172646912)
		goto eW
	}
	if base.F64_eq(A, float64(0)) == 0 {
		m.StepsLeft = b - 1
		qK = Fn1051(m, base.F64_mul(A, float64(1.8446744073709552e+19)), a3)
		a = m.M
		b = m.StepsLeft
		np = *(*int32)(unsafe.Add(a, uint32(a3)))
		*(*int32)(unsafe.Add(a, uint32(a3))) = np + -64
		ci = qK
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	ci = A
	goto aa
eX:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ij - 1
	ik = t | 32
	if ik != 97 {
		goto h0
	}
	goto I
eY:
	im = 6
	goto eZ
h1:
	io = 6
	goto h2
e1:
	ip = bP
	goto e2
e4:
	dm = di
	dn = ak
	do = v
	goto fc
e6:
	dl = ir
	goto e7
fa:
	iv = a5 - 4
	ns = *(*int32)(unsafe.Add(a, uint32(iv)))
	if ns == 0 {
		a5 = iv
		goto e9
	}
	goto fb
fd:
	nu = base.I32_div_u_s(al+25, int32(9))
	iw = nu + 1
	am = dm
	ix = dn
	ay = do
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = 9
	iz = 0 - ix
	if uint32(iy) <= uint32(iz) {
		goto h4
	}
	a6 = iz
h5:
	if uint32(am) <= uint32(ay) {
		goto h6
	}
	iB = -1
	bS = ay
	iC = 0
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = iC + int32(uint32(iD)>>(uint(a6)%32))
	dp = int32(int64(iB<<(uint(a6)%32))^int64(iB)) & iD * int32(base.Ui32(int32(1000000000))>>(uint(a6)%32))
	iE = bS + 4
	if uint32(iE) < uint32(am) {
		bS = iE
		iC = dp
		goto h7
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if nw != 0 {
		goto h8
	}
	dq = 4
h9:
	if dp == 0 {
		bT = am
		dr = dq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	bT = am + 4
	dr = dq
at:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ds = nx + a6
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ds
	dt = dr + ay
	if bO == 102 {
		goto ia
	}
	du = dt
ib:
	iF = 2
	if iw < (bT-du)>>(uint(iF)%32) {
		goto ic
	}
	dv = bT
id:
	if ds < 0 {
		am = dv
		ix = ds
		ay = dt
		goto h3
	}
	Z = dv
	x = dt
	goto fe
h4:
	a6 = iy
	goto h5
h6:
	nv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if nv != 0 {
		goto ie
	}
	iA = 4
ig:
	bT = am
	dr = iA
	goto at
ie:
	iA = 0
	goto ig
h8:
	dq = 0
	goto h9
ia:
	du = v
	goto ib
ic:
	dv = du + iw<<(uint(iF)%32)
	goto id
fg:
	iM = az
	goto fh
fi:
	iQ = iO + 9216
	iR = base.I32_div_s(iQ, int32(9))
	iS = iR << 2
	if ak < bP {
		goto ih
	}
	dw = -3804
ii:
	P = iS + (dw + (c + 96))
	dx = 10
	dy = iQ - iR*9
	if 7 < dy {
		an = dx
		goto au
	}
	iT = 8 - dy
	iU = 7
	iV = iT & iU
	if uint32(iU) <= uint32(dy-1) {
		goto ij
	}
	iZ = dx
ik:
	i0 = iZ
	i1 = iV
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = i0 * 10
	i3 = i1 - 1
	if i3 != 0 {
		i0 = i2
		i1 = i3
		goto il
	}
	an = i2
au:
	dA = *(*int32)(unsafe.Add(a, uint32(P)))
	i4 = base.I32_div_u_s(dA, an)
	bU = dA - i4*an
	i5 = P + 4
	if base.B2i32(bU == 0)&base.B2i32(i5 == Z) != 0 {
		bW = x
		bX = az
		bY = P
		goto D
	}
	if i4&1 == 0 {
		goto im
	}
in:
	bx = float64(9.007199254740994e+15)
av:
	if Z == i5 {
		goto io
	}
	lu = float64(1.5)
ip:
	i6 = int32(uint32(an) >> 1)
	if bU == i6 {
		goto iq
	}
	lv = float64(1.5)
ir:
	if uint32(bU) < uint32(i6) {
		goto is
	}
	cj = lv
it:
	if bM != 0 {
		ck = bx
		e1 = cj
		goto aw
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if nz != 45 {
		ck = bx
		e1 = cj
		goto aw
	}
	ck = base.F64_neg(bx)
	e1 = base.F64_neg(cj)
aw:
	i7 = dA - bU
	*(*int32)(unsafe.Add(a, uint32(P))) = i7
	if base.F64_eq(base.F64_add(ck, e1), ck) != 0 {
		bW = x
		bX = az
		bY = P
		goto D
	}
	i8 = an + i7
	*(*int32)(unsafe.Add(a, uint32(P))) = i8
	if 1000000000 <= uint32(i8) {
		goto iu
	}
	a7 = x
	dC = P
iv:
	jc = (v - a7) >> 2 * 9
	jd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(jd) < 10 {
		bW = a7
		bX = jc
		bY = dC
		goto D
	}
	je = 10
	jf = jc
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = jf + 1
	jh = je * 10
	if uint32(jh) <= uint32(jd) {
		je = jh
		jf = jg
		goto iw
	}
	bW = a7
	bX = jg
	bY = dC
D:
	ji = bY + 4
	if uint32(ji) < uint32(Z) {
		goto ix
	}
	jj = Z
iy:
	dD = jj
	y = bW
	r = bX
	goto fj
ih:
	dw = -4092
	goto ii
ij:
	iW = dx
	iX = iT & -8
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = iW * 100000000
	iY = iX - 8
	if iY != 0 {
		iW = dz
		iX = iY
		goto iz
	}
	if iV == 0 {
		an = dz
		goto au
	}
	iZ = dz
	goto ik
im:
	lt = float64(9.007199254740992e+15)
	if base.B2i32(an != 1000000000)|base.B2i32(uint32(P) <= uint32(x)) != 0 {
		bx = lt
		goto av
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(P-4))))
	if ny&1 == 0 {
		bx = lt
		goto av
	}
	goto in
io:
	lu = float64(1)
	goto ip
iq:
	lv = lu
	goto ir
is:
	cj = float64(0.5)
	goto it
iu:
	aA = c + 92 + (dw + iS)
	bV = x
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 0
	if uint32(aA) < uint32(bV) {
		goto iB
	}
	dB = bV
iC:
	nA = *(*int32)(unsafe.Add(a, uint32(aA)))
	ja = nA + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ja
	jb = aA - 4
	if 999999999 < uint32(ja) {
		aA = jb
		bV = dB
		goto iA
	}
	a7 = dB
	dC = jb + 4
	goto iv
iB:
	i9 = bV - 4
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	dB = i9
	goto iC
ix:
	jj = ji
	goto iy
fm:
	p = al
	aB = t
	ba = g & 8
	goto A
fn:
	dF = al
	goto fo
fp:
	jo = r ^ jm
	goto fq
fr:
	jp = -1
	goto fs
fu:
	dH = 0
	jy = a9 + jx - 9
	if dH < jy {
		goto iD
	}
	dI = dH
iE:
	if a8 < dI {
		goto iF
	}
	jz = dI
iG:
	p = jz
	aB = bZ
	ba = dH
	goto A
iD:
	dI = jy
	goto iE
iF:
	jz = a8
	goto iG
fv:
	dK = jA
	goto fw
fx:
	jB = a8
	goto fy
fz:
	jC = 2147483645
	goto fA
fB:
	if dM^2147483647 < r {
		goto b
	}
	jE = 0
	if jE < r {
		goto iH
	}
	jF = jE
iI:
	jQ = jF
	dR = bM
	goto fH
iH:
	jF = r
	goto iI
fC:
	dO = s
	b1 = s
	goto fE
fF:
	jO = 45
	goto fG
fI:
	dU = bb
	goto fJ
fK:
	base.MemoryFill(m, c+608, int32(32), dU)
	goto fL
fM:
	jS = bb
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 == 0 {
		goto iK
	}
iL:
	dV = jS - 256
	if 255 < uint32(dV) {
		jS = dV
		goto iJ
	}
	jT = dV
	goto fN
iK:
	m.StepsLeft = b - 1
	nJ = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto iL
fO:
	m.StepsLeft = b - 1
	nN = Fn984(m, av, Y, l0)
	a = m.M
	b = m.StepsLeft
	goto fP
fQ:
	dX = bc
	goto fR
fS:
	base.MemoryFill(m, c+608, int32(48), dX)
	goto fT
fU:
	jU = bc
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nP&32 == 0 {
		goto iN
	}
iO:
	dY = jU - 256
	if 255 < uint32(dY) {
		jU = dY
		goto iM
	}
	jV = dY
	goto fV
iN:
	m.StepsLeft = b - 1
	nQ = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto iO
fW:
	b3 = v
	goto fX
ag:
	d1 = c - -64
	j3 = d0 + e8
	if uint32(d1) < uint32(j3) {
		goto iP
	}
	be = j3
iQ:
	j4 = d0 + d1 - be
	if j4 == 0 {
		aC = be
		goto w
	}
	base.MemoryFill(m, be, int32(48), j4)
	aC = be
	goto w
fZ:
	b4 = jW
	dZ = 8
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = c - -64
	jY = 10
	jZ = base.I32_div_u_s(b4, jY)
	nT = b4 - jZ*jY | 48
	*(*uint8)(unsafe.Add(a, uint32(jX+dZ))) = uint8(nT)
	b5 = dZ - 1
	if 9 < uint32(b4) {
		b4 = jZ
		dZ = b5
		goto iR
	}
	j0 = b5 + 1
	j1 = jX + j0
	if bd != b3 {
		goto iS
	}
	if b5 != 8 {
		aC = j1
		goto w
	}
	goto f0
iS:
	j2 = 2
	if b5+j2 < j2 {
		aC = j1
		goto w
	}
	d0 = j0
	goto ag
iP:
	be = d1
	goto iQ
f1:
	m.StepsLeft = b - 1
	nW = Fn984(m, aC, ah-aC, l0)
	a = m.M
	b = m.StepsLeft
	goto f2
f3:
	b8 = p
	goto C
f4:
	b8 = p
	goto C
f6:
	kc = ah
	d3 = ah
	goto f8
f9:
	kf = 9
	if uint32(kf) <= uint32(bf) {
		goto iT
	}
	kg = bf
iU:
	m.StepsLeft = b - 1
	n1 = Fn984(m, d5, kg, l0)
	a = m.M
	b = m.StepsLeft
	goto ga
iT:
	kg = kf
	goto iU
gb:
	d9 = bi
	goto gc
gd:
	base.MemoryFill(m, bh, int32(48), d9)
	goto ge
gf:
	kj = bi
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n4&32 == 0 {
		goto iW
	}
iX:
	ea = kj - 256
	if 255 < uint32(ea) {
		kj = ea
		goto iV
	}
	kk = ea
	goto gg
iW:
	m.StepsLeft = b - 1
	n5 = Fn984(m, bh, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto iX
dE:
	kl = z
	goto dF
dH:
	ca = km
	kn = ah
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = kn - 1
	ec = 10
	ko = base.I32_div_u_s(ca, ec)
	n8 = ca - ko*ec | 48
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(n8)
	if base.B2i32(uint32(ca) < uint32(ec)) == 0 {
		ca = ko
		kn = eb
		goto iY
	}
	aD = eb
	goto dI
dJ:
	ed = c - -64
	if uint32(aD) <= uint32(ed) {
		aE = aD
		goto v
	}
	kp = aD - ed
	if kp != 0 {
		goto iZ
	}
i0:
	aE = c - -64
	goto v
iZ:
	base.MemoryFill(m, ed, int32(48), kp)
	goto i0
dK:
	m.StepsLeft = b - 1
	ob = Fn984(m, aD, 1, l0)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	if ef < bj {
		goto i1
	}
	kq = bj
i2:
	m.StepsLeft = b - 1
	of = Fn984(m, aE, kq, l0)
	a = m.M
	b = m.StepsLeft
	goto dN
i1:
	kq = ef
	goto i2
dO:
	ej = bl
	goto dP
dQ:
	base.MemoryFill(m, bk, int32(48), ej)
	goto dR
dS:
	kt = bl
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 == 0 {
		goto i4
	}
i5:
	ek = kt - 256
	if 255 < uint32(ek) {
		kt = ek
		goto i3
	}
	ku = ek
	goto dT
i4:
	m.StepsLeft = b - 1
	oj = Fn984(m, bk, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto i5
dv:
	em = bm
	goto dw
dx:
	base.MemoryFill(m, c+608, int32(32), em)
	goto dy
dz:
	kv = bm
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if op&32 == 0 {
		goto i7
	}
i8:
	en = kv - 256
	if 255 < uint32(en) {
		kv = en
		goto i6
	}
	kw = en
	goto dA
i7:
	m.StepsLeft = b - 1
	oq = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto i8
dB:
	kx = d
	goto dC
cI:
	kG = kz
	e2 = float64(16)
	goto cK
cL:
	kH = kG
	ly = e2
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = float64(16)
	lz = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(ly, ag), ag), ag), ag), ag), ag), ag), ag)
	kI = kH - 8
	if kI != 0 {
		kH = kI
		ly = lz
		goto i9
	}
	by = lz
	goto cM
cN:
	e3 = base.F64_neg(base.F64_add(by, base.F64_sub(base.F64_neg(aL), by)))
	goto J
cO:
	kJ = cc >> 31
	cd = cc ^ kJ - kJ
	kK = s
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = kK - 1
	ep = 10
	kL = base.I32_div_u_s(cd, ep)
	ou = cd - kL*ep | 48
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(ou)
	if base.B2i32(uint32(cd) < uint32(ep)) == 0 {
		cd = kL
		kK = eo
		goto ja
	}
	eq = eo
	goto cP
cQ:
	kO = 45
	goto cR
cT:
	oz = 46
	*(*uint8)(unsafe.Add(a, uint32(bn)+1)) = uint8(oz)
	es = bn + 2
	goto cU
cV:
	kW = e + kV
	goto cW
cX:
	eu = kW
	goto cY
cZ:
	ew = bp
	goto c0
c1:
	base.MemoryFill(m, c+608, int32(32), ew)
	goto c2
c3:
	kX = bp
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oB&32 == 0 {
		goto jc
	}
jd:
	ex = kX - 256
	if 255 < uint32(ex) {
		kX = ex
		goto jb
	}
	kY = ex
	goto c4
jc:
	m.StepsLeft = b - 1
	oC = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jd
c5:
	m.StepsLeft = b - 1
	oG = Fn984(m, ky, kN, l0)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	ez = bq
	goto c8
c9:
	base.MemoryFill(m, c+608, int32(48), ez)
	goto da
db:
	kZ = bq
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 == 0 {
		goto jf
	}
jg:
	eA = kZ - 256
	if 255 < uint32(eA) {
		kZ = eA
		goto je
	}
	k0 = eA
	goto dc
jf:
	m.StepsLeft = b - 1
	oJ = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jg
dd:
	m.StepsLeft = b - 1
	oN = Fn984(m, c - -64, bo, l0)
	a = m.M
	b = m.StepsLeft
	goto de
df:
	eC = aF
	goto dg
dh:
	base.MemoryFill(m, c+608, int32(48), eC)
	goto di
dj:
	k1 = aF
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oP&32 == 0 {
		goto ji
	}
jj:
	eD = k1 - 256
	if 255 < uint32(eD) {
		k1 = eD
		goto jh
	}
	k2 = eD
	goto dk
ji:
	m.StepsLeft = b - 1
	oQ = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jj
dl:
	m.StepsLeft = b - 1
	oU = Fn984(m, er, kT, l0)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	eF = br
	goto do
dp:
	base.MemoryFill(m, c+608, int32(32), eF)
	goto dq
dr:
	k3 = br
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oW&32 == 0 {
		goto jl
	}
jm:
	eG = k3 - 256
	if 255 < uint32(eG) {
		k3 = eG
		goto jk
	}
	k4 = eG
	goto ds
jl:
	m.StepsLeft = b - 1
	oX = Fn984(m, c+608, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jm
dt:
	k5 = d
	goto du
cc:
	ce = ad
	goto cd
ce:
	af = d
	goto cf
cg:
	eJ = bt
	goto ch
ci:
	base.MemoryFill(m, c+96, int32(32), eJ)
	goto cj
ck:
	k7 = bt
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o1&32 == 0 {
		goto jo
	}
jp:
	eK = k7 - 256
	if 255 < uint32(eK) {
		k7 = eK
		goto jn
	}
	k8 = eK
	goto cl
jo:
	m.StepsLeft = b - 1
	o2 = Fn984(m, c+96, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jp
cm:
	m.StepsLeft = b - 1
	o6 = Fn984(m, aI, ac, l0)
	a = m.M
	b = m.StepsLeft
	goto cn
co:
	eM = bu
	goto cp
cq:
	base.MemoryFill(m, c+96, int32(48), eM)
	goto cr
cs:
	k9 = bu
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o8&32 == 0 {
		goto jr
	}
js:
	eN = k9 - 256
	if 255 < uint32(eN) {
		k9 = eN
		goto jq
	}
	la = eN
	goto ct
jr:
	m.StepsLeft = b - 1
	o9 = Fn984(m, c+96, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto js
cu:
	eP = bv
	goto cv
cw:
	base.MemoryFill(m, c+96, int32(48), eP)
	goto cx
cy:
	lb = bv
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pd&32 == 0 {
		goto ju
	}
jv:
	eQ = lb - 256
	if 255 < uint32(eQ) {
		lb = eQ
		goto jt
	}
	lc = eQ
	goto cz
ju:
	m.StepsLeft = b - 1
	pe = Fn984(m, c+96, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jv
cA:
	m.StepsLeft = b - 1
	pi = Fn984(m, ao, bs, l0)
	a = m.M
	b = m.StepsLeft
	goto cB
cC:
	eS = bw
	goto cD
cE:
	base.MemoryFill(m, c+96, int32(32), eS)
	goto cF
cG:
	ld = bw
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pk&32 == 0 {
		goto jx
	}
jy:
	eT = ld - 256
	if 255 < uint32(eT) {
		ld = eT
		goto jw
	}
	le = eT
	goto cH
jx:
	m.StepsLeft = b - 1
	pl = Fn984(m, c+96, 256, l0)
	a = m.M
	b = m.StepsLeft
	goto jy
}
func Fn3841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, pv, l, pw, px, p, g4, py, aI, pz, de, g5, g6, g7, pA, g8 int32
	var pB, pC, aJ, df, g9, ha, hb, pD, hc, pE, pF, aK, dg, hd, he, hf int32
	var pG, hg, pH, dh, di, pI, bl, pJ, hh, pK, hi, dj, bm, hj, pL, bn int32
	var hk, hl, hm, pM, ab, bo, dk, dl, pN, hn, q, pO, pP, dm, n, pQ int32
	var pR, dn, pS, pT, ho, do, hp, hq, hr, pU, pV, hs, dp, ht, hu, pW int32
	var pX, hv, pY, bp, bq, pZ, hw, dq, hx, hy, p0, p1, hz, p2, dr, ac int32
	var ds, hA, p3, dt, du, p4, hB, br, hC, p5, dv, dw, F, C, p6, p7 int32
	var hD, p8, c, p9, hE, qa, dx, hF, bs, qb, hG, dy, dz, dA, hH, dB int32
	var dC, hI, dD, z, s, Q, qc, qd, d, dE, hJ, qe, qf, hK, hL, qg int32
	var qh, qi, qj, qk, hM, hN, ql, qm, hO, qn, qo, hP, qp, dF, qq, hQ int32
	var qr, hR, qs, hS, qt, qu, bt, hT, qv, qw, dG, bu, aL, bv, dH, qx int32
	var qy, qz, dI, qA, qB, bw, qC, qD, hU, qE, dJ, qF, qG, qH, qI, qJ int32
	var aM, qK, hV, qL, qM, bx, qN, qO, hW, qP, dK, qQ, qR, hX, qS, qT int32
	var qU, hY, by, hZ, qV, qW, qX, qY, h0, h, qZ, dL, q0, q1, q2, q3 int32
	var h1, bz, h2, q4, q5, q6, q7, h3, q8, dM, q9, h4, ra, h5, rb, rc int32
	var rd, h6, h7, re, rf, h8, rg, h9, rh, ri, rj, dN, ia, dO, rk, rl int32
	var rm, dP, rn, ro, bA, rp, rq, ib, rr, dQ, ic, rs, rt, ru, rv, rw int32
	var id, aN, ie, y, dR, at, ig, ih, dS, ii, dT, ij, ik, dU, rx, il int32
	var im, dV, in, dW, dX, io, ip, iq, ry, ad, dY, dZ, d0, d1, ir, is int32
	var d2, rz, it, aO, rA, iu, rB, rC, bB, rD, rE, iv, rF, d3, rG, rH int32
	var rI, G, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW int32
	var bC, rX, rY, rZ, r0, iw, r1, r2, d4, ix, d5, r3, r4, r5, d6, r6 int32
	var r7, bD, r8, r9, iy, sa, d7, sb, iz, sc, iA, sd, se, d8, sf, d9 int32
	var iB, sg, ea, sh, si, sj, sk, sl, sm, sn, bE, eb, ec, so, aP, aQ int32
	var ed, sp, sq, sr, ss, st, iC, iD, su, sv, iE, iF, iG, aR, ee, iH int32
	var ef, iI, iJ, iK, iL, iM, eg, iN, eh, ei, ej, iO, sw, sx, iP, iQ int32
	var sy, sz, iR, iS, ek, iT, iU, sA, iV, iW, iX, aS, el, iY, em, iZ int32
	var i0, i1, i2, i3, en, i4, eo, ep, eq, i5, ae, au, av, sB, sC, sD int32
	var W, er, sE, sF, es, sG, sH, sI, sJ, i6, bF, i7, sK, sL, sM, sN int32
	var i8, sO, et, sP, i9, sQ, ja, sR, sS, sT, jb, jc, sU, sV, jd, sW int32
	var bG, sX, je, bH, sY, jf, X, sZ, f, s0, s1, s2, jg, bI, s3, jh int32
	var R, S, s4, s5, ji, aT, jj, e, jk, s6, s7, jl, jm, s8, s9, ta int32
	var tb, tc, jn, jo, td, te, jp, tf, tg, jq, th, eu, ti, jr, tj, js int32
	var tk, jt, tl, tm, ju, H, jv, tn, to, ev, tp, ew, tq, aU, bJ, tr int32
	var ex, ts, tt, tu, ey, tv, tw, bK, tx, ty, jw, tz, ez, tA, tB, tC int32
	var eA, tD, tE, bL, tF, tG, jx, tH, eB, af, jy, eC, tI, tJ, jz, eD int32
	var jA, tK, jB, tL, tM, jC, jD, eE, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var jE, tV, eF, jF, eG, tW, tX, tY, eH, tZ, t0, bM, t1, t2, jG, t3 int32
	var bN, t4, t5, t6, jH, jI, jJ, jK, jL, jM, jN, t7, jO, eI, t8, aV int32
	var bO, t9, eJ, ua, ub, uc, eK, ud, ue, bP, uf, ug, jP, uh, eL, ui int32
	var uj, uk, eM, ul, um, bQ, un, uo, jQ, up, eN, ag, jR, uq, ur, us int32
	var ut, uu, uv, jS, jT, uw, A, ux, jU, jV, jW, eO, jX, uy, uz, ah int32
	var uA, uB, uC, jY, uD, uE, uF, uG, uH, jZ, uI, j0, uJ, ai, uK, uL int32
	var j1, eP, uM, uN, uO, uP, uQ, uR, uS, uT, j2, uU, eQ, uV, uW, uX int32
	var uY, j3, bR, j4, uZ, u0, u1, u2, j5, u3, eR, u4, j6, u5, j7, u6 int32
	var u7, u8, j8, j9, u9, va, ka, vb, eS, vc, kb, bS, vd, ve, eT, vf int32
	var aw, ax, T, vg, kc, vh, vi, vj, kd, i, ke, vk, vl, vm, vn, vo int32
	var vp, kf, bT, aW, kg, eU, bU, eV, kh, eW, bV, ki, eX, bW, kj, kk int32
	var kl, km, kn, bX, ko, kp, bY, eY, vq, kq, bZ, eZ, vr, b0, kr, ks int32
	var kt, ku, b1, e0, vs, e1, kv, e2, b2, kw, e3, b3, kx, ky, B, e4 int32
	var kz, b4, e5, e6, e7, kA, kB, vt, e8, kC, e9, b5, kD, fa, b6, kE int32
	var kF, fb, kG, fc, b7, kH, kI, b8, kJ, kK, kL, b9, fd, vu, kM, fe int32
	var kN, ca, kO, cb, ff, vv, kP, cc, fg, vw, fh, kQ, cd, kR, fi, fj int32
	var kS, kT, vx, fk, kU, fl, ce, kV, fm, cf, kW, kX, fn, kY, ay, kZ int32
	var vy, vz, vA, fo, vB, r, vC, vD, vE, vF, az, vG, vH, k0, fp, k1 int32
	var vI, k2, vJ, vK, k3, k4, fq, fr, vL, k5, k6, aj, aX, vM, vN, k7 int32
	var vO, vP, vQ, k8, vR, vS, vT, vU, vV, vW, vX, vY, k9, la, vZ, v0 int32
	var v1, v2, Y, v3, v4, ak, aY, v5, v6, lb, v7, v8, v9, lc, wa, wb int32
	var wc, wd, we, wf, wg, wh, ld, le, wi, lf, lg, lh, li, lj, lk, ll int32
	var fs, lm, ft, ln, fu, lo, lp, fv, wj, wk, lq, lr, ls, I, wl, Z int32
	var wm, wn, wo, wp, wq, wr, ws, wt, lt, wu, cg, wv, ww, wx, lu, wy int32
	var wz, wA, aZ, lv, wB, wC, wD, ch, wE, wF, wG, wH, wI, wJ, wK, wL int32
	var wM, ci, t, lw, wN, fw, aA, aB, a0, lx, cj, fx, ly, wO, wP, lz int32
	var aC, lA, ck, cl, wQ, wR, fy, lB, wS, wT, cm, cn, a1, lC, fz, wU int32
	var lD, fA, lE, lF, fB, fC, aD, aE, a2, lG, co, fD, lH, wV, wW, lI int32
	var aF, lJ, cp, cq, wX, wY, fE, lK, wZ, w0, cr, cs, a3, lL, fF, w1 int32
	var lM, lN, w2, v, a4, lO, fG, a5, lP, w3, lQ, fH, lR, fI, fJ, lS int32
	var lT, w4, w5, lU, fK, lV, lW, lX, lY, aG, fL, lZ, w6, w7, l3, fM int32
	var l4, w8, w9, l5, fN, l6, xa, xb, l7, fO, l8, xc, xd, l9, ma, mb int32
	var mc, ct, md, me, xe, mf, mg, aH, mh, mi, a6, cu, fP, xf, J, mj int32
	var fQ, mk, ml, mm, fR, mn, fS, mo, cv, xg, mp, mq, fT, mr, ms, mt int32
	var cw, K, mu, fU, mv, mw, mx, fV, my, mz, xh, mA, al, xi, fW, mB int32
	var cx, mC, xj, mD, xk, fX, am, a7, xl, xm, mE, xn, xo, xp, mF, xq int32
	var xr, xs, xt, xu, xv, xw, xx, mG, an, xy, mH, xz, mI, mJ, mK, xA int32
	var xB, mL, cy, xC, xD, xE, xF, mM, mN, mO, cz, cA, D, mP, fY, mQ int32
	var xG, xH, fZ, mR, xI, mS, mT, mU, xJ, mV, f0, cB, mW, mX, a8, xK int32
	var xL, xM, xN, xO, xP, mY, xQ, mZ, xR, xS, m0, m1, f1, m2, xT, f2 int32
	var m3, a9, m4, m5, cC, cD, E, m6, f3, m7, xU, xV, f4, m8, xW, m9 int32
	var na, nb, xX, nc, f5, cE, nd, ne, ba, xY, xZ, x0, x1, x2, x3, nf int32
	var x4, ng, x5, x6, nh, ni, nj, nk, nl, cF, nm, f6, cG, f7, nn, cH int32
	var no, f8, np, nq, nr, ns, nt, cI, nu, cJ, f9, x7, cK, ga, x8, nv int32
	var nw, nx, cL, gb, x9, gc, ny, cM, nz, gd, nA, nB, ge, nC, cN, gf int32
	var gg, nD, nE, ya, gh, nF, cO, nG, gi, nH, nI, nJ, gj, nK, nL, cP int32
	var nM, nN, nO, cQ, gk, yb, nP, cR, cS, gl, yc, cT, gm, yd, nQ, nR int32
	var gn, nS, nT, ye, gp, nU, cU, nV, gq, nW, nX, nY, nZ, gr, n0, gs int32
	var n1, gt, n2, n3, gu, yf, yg, n4, n5, n6, L, yh, aa, yi, yj, yk int32
	var yl, ym, yn, yo, n7, cV, bb, g, N, cW, cX, n8, yp, yq, n9, yr int32
	var ys, cY, gv, yt, oa, gw, ob, oc, yu, od, oe, of, gx, cZ, c0, gy int32
	var c1, yv, gz, c2, yw, c3, og, oh, yx, yy, O, ao, bc, yz, yA, oi int32
	var yB, yC, yD, oj, yE, yF, yG, yH, yI, yJ, yK, yL, ok, ap, bd, yM int32
	var yN, ol, yO, yP, yQ, om, yR, yS, yT, yU, yV, yW, yX, yY, gA, on int32
	var c4, oo, op, yZ, gB, y0, u, y1, oq, y2, gC, or, y3, os, ot, y4 int32
	var y5, ou, ov, gD, gE, ow, y6, y7, ox, oy, c5, gF, gG, gH, y8, gI int32
	var y9, gJ, oz, oA, c6, za, gK, gL, gM, zb, j, o, zc, zd, gN, ze int32
	var zf, oB, gO, oC, oD, zg, zh, oE, gP, oF, oG, zi, zj, oH, zk, c7 int32
	var zl, oI, gQ, oJ, oK, zm, zn, oL, zo, gR, oM, gS, c8, oN, zp, c9 int32
	var oO, zq, gT, U, zr, oP, zs, oQ, oR, be, zt, oS, oT, oU, oV, zu int32
	var oW, oX, gU, oY, zv, gV, gW, zw, oZ, da, o0, zx, gX, gY, zy, zz int32
	var zA, zB, zC, zD, o1, o2, o3, zE, o4, V, gZ, zF, o5, o6, o7, o8 int32
	var zG, zH, o9, w, k, zI, bf, zJ, bg, pa, pb, pc, zK, pd, zL, zM int32
	var zN, zO, bh, bi, pe, pf, pg, zP, ph, zQ, zR, zS, zT, bj, bk, pi int32
	var pj, pk, zU, pl, zV, zW, zX, aq, pm, ar, pn, as, po, pp, g0 int32
	var g1, pq, pr, ps, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9 int64
	var Aa, Ab, pt, Ac, Ad, Ae, g2, g3, Af, Ag, db, dc, Ah, x, dd, pu int64
	var Ai, Aj, Ak int64
	_, _, _, _, _, _, _ = qs, rb, sR, tk, u6, wm, zF
	P = 0
	pv = m.G0
	l = pv - 672
	m.G0 = l
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+2308))
	if pw == P {
		g0 = l
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l)+656)) = 0
	g1 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+616)) = g1
	*(*int64)(unsafe.Add(a, uint32(l)+624)) = g1
	*(*int64)(unsafe.Add(a, uint32(l)+632)) = g1
	px = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l)+664)) = px
	p = l + 616
	g4 = 4096
	py = m.G0
	aI = py - 16
	m.G0 = aI
	pz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if pz != 0 {
		goto al
	}
bh:
	pC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if pC != 0 {
		goto bi
	}
bj:
	pF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if pF != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g4
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = g4
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = dh
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = dh
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dh
	m.G0 = aI + 16
	di = l + 32
	pI = m.G0
	bl = pI - 16
	m.G0 = bl
	pJ = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	hh = Fn918(m, pJ, 1, bl+8)
	a = m.M
	b = m.StepsLeft
	if hh != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = 0
	pq = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	pr = 1000000000
	ps = base.I64_div_u_s(pq, pr)
	*(*int64)(unsafe.Add(a, uint32(di))) = ps
	zY = pq - ps*pr
	*(*uint32)(unsafe.Add(a, uint32(di)+8)) = uint32(zY)
bn:
	m.G0 = bl + 16
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+1756))
	if hi == 0 {
		F = P
		C = P
		goto d
	}
	zZ = int64(*(*int32)(unsafe.Add(a, uint32(l)+40)))
	z0 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+1752))
	bm = dj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bm)))
	pL = *(*int32)(unsafe.Add(a, uint32(hj)+64))
	if pL != 0 {
		goto bp
	}
	dw = bm + 4
	if uint32(dw) < uint32(dj) {
		F = P
		C = P
		goto d
	}
	if uint32(dw) < uint32(dj+hi<<2) {
		bm = dw
		goto bo
	}
	F = P
	C = P
d:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	hD = p6 | p7
	if C|hD&1 == 0 {
		w = l
		goto s
	}
	p8 = m.G0
	c = p8 - 400
	m.G0 = c
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p9 == 1 {
		X = l0
		goto J
	}
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 27
	qa = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(qa+172)))
	hF = *(*int32)(unsafe.Add(a, uint32(dx)+132))
	if hF == hE {
		goto K
	}
	bs = hF
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+34)))
	if qb == 0 {
		goto br
	}
	dy = dx + 68
	dz = c + 264
	dA = c + 224
	hH = c + 192
	dB = c + 152
	dC = c + 128
	hI = c + 96
	dD = c + 56
	z = c + 36
	s = c + 312
	Q = bs
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	if qd != l0 {
		goto t
	}
	d = c + 308
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dE
	hJ = c + 312
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+36)))
	if qe&1 == dE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	qh = Fn7120(m, hJ, Q, 0)
	a = m.M
	b = m.StepsLeft
	qi = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch qi - 1 {
	case 0:
		goto L
	case 1:
		goto bu
	default:
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if hS != 2 {
		goto bv
	}
	qt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if qt == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn6589(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = g0 + 672
	m.StepsLeft = b
	return
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = g5
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g6
	if g7 != 0 {
		goto bw
	}
	g8 = g6
bx:
	if g8 == 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, de)
	a = m.M
	b = m.StepsLeft
	pB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if pB != 0 {
		goto al
	}
	goto bh
bw:
	m.StepsLeft = b - 1
	Fn2133(m, g7)
	a = m.M
	b = m.StepsLeft
	pA = *(*int32)(unsafe.Add(a, uint32(p)))
	g8 = pA
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto bz
bi:
	aJ = l + 624
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = g9
	hb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ha
	if hb != 0 {
		goto bB
	}
	hc = ha
bC:
	if hc == 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, df)
	a = m.M
	b = m.StepsLeft
	pE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if pE != 0 {
		goto bA
	}
	goto bj
bB:
	m.StepsLeft = b - 1
	Fn2133(m, hb)
	a = m.M
	b = m.StepsLeft
	pD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hc = pD
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	goto bE
bk:
	aK = l + 632
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aK)))
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = hd
	he = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = hd
	hf = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = he
	if hf != 0 {
		goto bG
	}
	hg = he
bH:
	if hg == 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, dg)
	a = m.M
	b = m.StepsLeft
	pH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if pH != 0 {
		goto bF
	}
	goto bl
bG:
	m.StepsLeft = b - 1
	Fn2133(m, hf)
	a = m.M
	b = m.StepsLeft
	pG = *(*int32)(unsafe.Add(a, uint32(aK)))
	hg = pG
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	goto bJ
bm:
	pK = m.G1
	*(*int32)(unsafe.Add(a, uint32(pK+40))) = hh
	goto bn
bp:
	bn = hj
	hk = bm
	hl = P
	hm = P
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bn)+60))
	ab = hl + 1
	bo = pM
	dk = hm
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bo)))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+648)))
	if pN == 0 {
		goto bM
	}
	ac = dk
bN:
	ds = bo + 4
	hA = *(*int32)(unsafe.Add(a, uint32(bn)+60))
	if uint32(hA) <= uint32(ds) {
		goto bO
	}
bP:
	dt = hk + 4
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1752))
	if uint32(dt) < uint32(du) {
		F = ab
		C = ac
		goto d
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+1756))
	hB = du + p4<<2
	if uint32(hB) <= uint32(dt) {
		F = ab
		C = ac
		goto d
	}
	br = dt
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(br)))
	p5 = *(*int32)(unsafe.Add(a, uint32(hC)+64))
	if p5 != 0 {
		bn = hC
		hk = br
		hl = ab
		hm = ac
		goto bK
	}
	dv = br + 4
	if uint32(dv) < uint32(du) {
		F = ab
		C = ac
		goto d
	}
	if uint32(dv) < uint32(hB) {
		br = dv
		goto bQ
	}
	F = ab
	C = ac
	goto d
bM:
	hn = 1
	q = l + 616
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if pO == hn {
		goto bR
	}
	dm = dl
bS:
	n = dm + 564
	pQ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	pR = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dn = pQ + pR
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = dn
	pS = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if uint32(pS) < uint32(dn) {
		goto bT
	}
bU:
	pT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if pT != 0 {
		goto bV
	}
bW:
	pV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if pV != 0 {
		goto bX
	}
bY:
	pX = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = pX
	if hv != 0 {
		goto bZ
	}
b0:
	pY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = pY
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	bp = dm + 572
	bq = l + 624
	pZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if pZ != 0 {
		goto b1
	}
b2:
	p1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = p1
	if hz != 0 {
		goto b3
	}
b4:
	p2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p2
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = dr
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = dr
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dr
	ac = dk + hn
	goto bN
bR:
	*(*int64)(unsafe.Add(a, uint32(dl)+640)) = zZ + z0*1000000000
	pP = *(*int32)(unsafe.Add(a, uint32(bo)))
	dm = pP
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = dn
	goto bU
bV:
	ho = *(*int32)(unsafe.Add(a, uint32(n)+16))
	do = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	if do != 0 {
		goto b5
	}
	hq = l + 632
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = ho
	if hr == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn2133(m, hr)
	a = m.M
	b = m.StepsLeft
M:
	pU = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = pU
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	goto bW
b5:
	hp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ho
	if hp == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn2133(m, hp)
	a = m.M
	b = m.StepsLeft
	goto M
bX:
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if dp != 0 {
		goto b6
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = hs
	if hu == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn2133(m, hu)
	a = m.M
	b = m.StepsLeft
N:
	pW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = pW
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto bY
b6:
	ht = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = hs
	if ht == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn2133(m, ht)
	a = m.M
	b = m.StepsLeft
	goto N
bZ:
	m.StepsLeft = b - 1
	Fn2133(m, hv)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	hw = *(*int32)(unsafe.Add(a, uint32(bq)))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	if dq != 0 {
		goto b7
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = hw
	if hy == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn2133(m, hy)
	a = m.M
	b = m.StepsLeft
O:
	p0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	goto b2
b7:
	hx = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = hw
	if hx == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn2133(m, hx)
	a = m.M
	b = m.StepsLeft
	goto O
b3:
	m.StepsLeft = b - 1
	Fn2133(m, hz)
	a = m.M
	b = m.StepsLeft
	goto b4
bO:
	p3 = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if uint32(ds) < uint32(hA+p3<<2) {
		ab = ab + 1
		bo = ds
		dk = ac
		goto bL
	}
	goto bP
s:
	k = w + 616
	zI = m.G0
	bf = zI - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	zJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if zJ != 0 {
		goto an
	}
b8:
	zO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if zO != 0 {
		goto b9
	}
ca:
	zT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if zT != 0 {
		goto cb
	}
cc:
	m.G0 = bf + 16
	aq = *(*int32)(unsafe.Add(a, uint32(w)+632))
	*(*int32)(unsafe.Add(a, uint32(w)+632)) = 0
	if aq != 0 {
		goto cd
	}
ce:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+624))
	*(*int32)(unsafe.Add(a, uint32(w)+624)) = 0
	if ar != 0 {
		goto cf
	}
cg:
	as = *(*int32)(unsafe.Add(a, uint32(w)+616))
	po = 0
	*(*int32)(unsafe.Add(a, uint32(w)+616)) = po
	if as == po {
		g0 = w
		goto I
	}
	if as != 0 {
		goto ch
	}
ci:
	g0 = w
	goto I
cj:
	sZ = m.G0
	f = sZ - 240
	m.G0 = f
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if s0 == 1 {
		goto u
	}
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1+172)))
	jg = *(*int32)(unsafe.Add(a, uint32(s2)+132))
	if jg == 0 {
		goto u
	}
	bI = jg
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+34)))
	if s3 == 0 {
		goto cl
	}
	R = f + 164
	S = bI
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	if X == s5 {
		goto cn
	}
co:
	kb = S
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(kb)+8))
	if bS == 0 {
		goto u
	}
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+34)))
	if vd == 0 {
		kb = bS
		goto cp
	}
	S = bS
	goto cm
P:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = c + 400
	goto cj
K:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if jf == 0 {
		X = l0
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, jf)
	a = m.M
	b = m.StepsLeft
	X = l0
	goto J
br:
	hG = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if hG != 0 {
		bs = hG
		goto bq
	}
	goto K
t:
	je = Q
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(je)+8))
	if bH == 0 {
		goto K
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+34)))
	if sY == 0 {
		je = bH
		goto cq
	}
	Q = bH
	goto bs
cr:
	qu = *(*int32)(unsafe.Add(a, uint32(c)+376))
	bt = qu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bt {
	case 0:
		goto t
	case 1:
		goto cs
	case 2:
		goto ct
	default:
		goto k
	}
L:
	qo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if qo != 8 {
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)))
	qp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(qp)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if qq == 1 {
		goto cu
	}
	hR = hP
cv:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	qs = Fn7120(m, hJ, hR, dF)
	a = m.M
	b = m.StepsLeft
	goto e
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	qf = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(hK)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qf
	hL = *(*int32)(unsafe.Add(a, uint32(Q)+120))
	if hL == hK {
		goto L
	}
	qg = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qg
	goto L
bu:
	qj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if qj != 0 {
		goto e
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if qk&1 == 0 {
		goto e
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)))
	hN = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if ql == 1 {
		goto cw
	}
	hO = hM
cx:
	*(*int32)(unsafe.Add(a, uint32(qh))) = hN
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hO
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	qn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(qn)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	goto e
cw:
	*(*int32)(unsafe.Add(a, uint32(hM)+36)) = hN
	qm = *(*int32)(unsafe.Add(a, uint32(d)))
	hO = qm
	goto cx
cu:
	if dF != 0 {
		goto cy
	}
	hQ = 0
cz:
	*(*int32)(unsafe.Add(a, uint32(hP)+36)) = hQ
	qr = *(*int32)(unsafe.Add(a, uint32(d)))
	hR = qr
	goto cv
cy:
	hQ = dF | 1
	goto cz
am:
	goto cr
bv:
	if uint32(hS) < 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	goto k
ap:
	switch dG {
	case 0, 1, 7:
		goto cB
	case 2:
		goto cC
	default:
	case 6:
		goto cD
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch sF - 1 {
	case 0:
		goto cE
	case 1:
		goto cF
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	qv = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if qv == 0 {
		goto t
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)+316))
	dG = qw
	goto ap
cs:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+316))
	switch hT - 3 {
	case 0, 5:
		goto t
	default:
		dG = hT
		goto ap
	}
Q:
	sD = m.G0
	W = sD - 1056
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8449415
	er = W + 32
	m.StepsLeft = b - 1
	Fn3720(m, er, 8452071, W+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	sE = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, sE, 8631474, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = er
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	sC = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	*(*int32)(unsafe.Add(a, uint32(by))) = sC
	goto a
R:
	sp = *(*int32)(unsafe.Add(a, uint32(dx)+112))
	sq = *(*int32)(unsafe.Add(a, uint32(ic)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+4))
	iC = 0
	m.StepsLeft = b - 1
	iD = Fn4905(m, aN, sp, st+564, iC)
	a = m.M
	b = m.StepsLeft
	if y == iC {
		goto Q
	}
	if aP == 0 {
		goto cH
	}
	sw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if sw == 1 {
		goto cI
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	sy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	iR = 32 - sz
	iS = int32(1) << (uint(iR) % 32)
	if ed != 0 {
		goto cJ
	}
	ek = 0
cK:
	if uint32(iQ+sy) < uint32(int32(uint32(ek*3)>>2)) {
		ae = aP
		au = aQ
		av = y
		goto l
	}
	iT = 2
	if uint32(iQ) < uint32(int32(uint32(ek)>>(uint(iT)%32))) {
		goto cL
	}
	iU = iS
cM:
	m.StepsLeft = b - 1
	sA = Fn2608(m, c+8, iU)
	a = m.M
	b = m.StepsLeft
	if sA == 2 {
		goto Q
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	iW = 32 - iV
	iX = int32(1) << (uint(iW) % 32)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = int32(uint32(y) >> (uint(iV) % 32))
	iY = 2
	em = aS + el<<(uint(iY)%32)
	iZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if uint32(iZ) < uint32(iY) {
		goto cN
	}
	i1 = -1
	i2 = el
	i3 = em
	en = 1
	i4 = iZ
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4 | eo
	ep = (i2 + en) & int32(int64(i1<<(uint(iW)%32))^int64(i1))
	eq = aS + ep<<2
	i5 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if uint32(eo) < uint32(i5) {
		i2 = ep
		i3 = eq
		en = en + eo
		i4 = i5
		goto cO
	}
	ae = aS + iX<<2 + ep<<3
	au = eq
	av = y
l:
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = iD
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN
	sB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sB + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = iD
	goto a
S:
	eb = base.I32_wrap_i64(int64(uint64(dd) >> 32))
	ec = base.I32_wrap_i64(dd)
	if ec == 0 {
		aP = dR
		aQ = eb
		ed = bE
		goto R
	}
	so = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 2 <= uint32(so) {
		goto cG
	}
	aP = ec
	aQ = eb
	ed = bE
	goto R
aq:
	sf = *(*int32)(unsafe.Add(a, uint32(d8-4)))
	if sf != 11 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	iB = d9 & 3
	if 2 <= uint32(iB) {
		goto cP
	}
	sg = *(*int32)(unsafe.Add(a, uint32(d9&-4+32)))
	ea = sg
cQ:
	sh = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+4))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk)+648)))
	if sl != 0 {
		goto a
	}
	sm = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	sn = 1
	*(*uint8)(unsafe.Add(a, uint32(sm&-4)+152)) = uint8(sn)
	goto a
cD:
	se = *(*int32)(unsafe.Add(a, uint32(c)+312))
	d8 = se
	goto aq
cR:
	aO = aL & -4
	rA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	iu = rA & 1
	if bv == 2 {
		goto cS
	}
	if iu != 0 {
		goto cT
	}
	bB = aO
cU:
	rD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	if rD&1 != 0 {
		goto cV
	}
	iv = bB
cW:
	rF = *(*int32)(unsafe.Add(a, uint32(iv+32)))
	d3 = rF
ar:
	rG = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rH = 1
	*(*uint8)(unsafe.Add(a, uint32(rG&-4)+152)) = uint8(rH)
	rI = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = c + 32 | 4
	x = 0
	*(*int64)(unsafe.Add(a, uint32(dD))) = x
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = x
	G = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(hI))) = x
	*(*int64)(unsafe.Add(a, uint32(hI)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(hH))) = x
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(dA))) = x
	*(*int64)(unsafe.Add(a, uint32(dC))) = x
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(dB))) = x
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(dB)+16)) = G
	rJ = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(rJ)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dy
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25432296
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rI
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(dz))) = x
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(dz)+16)) = G
	*(*uint8)(unsafe.Add(a, uint32(c)+300)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 256
	m.StepsLeft = b - 1
	Fn4940(m, c+32, s)
	a = m.M
	b = m.StepsLeft
	rK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if rK == G {
		goto T
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c)+248))
	rM = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if uint32(rM) <= uint32(rL) {
		goto T
	}
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rN = *(*int32)(unsafe.Add(a, uint32(c)+272))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+4))
	rP = 1
	*(*uint8)(unsafe.Add(a, uint32(rO&-4)+152)) = uint8(rP)
	m.StepsLeft = b - 1
	Fn4946(m, c+32)
	a = m.M
	b = m.StepsLeft
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if rQ == 0 {
		goto T
	}
	rR = *(*int32)(unsafe.Add(a, uint32(c)+248))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if uint32(rR) < uint32(rS) {
		goto cX
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25432296
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+300)))
	if uint32(rT) < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
as:
	by = hY - 4
	hZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if hZ == 0 {
		goto a
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+9)))
	if qV != 0 {
		goto a
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+380)))
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(qW)
	qX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = qX
	if bt == 1 {
		goto cZ
	}
	z4 = *(*int64)(unsafe.Add(a, uint32(s)+56))
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(s)+48))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(z))) = Ab
	h0 = 2
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = c + 32
	qZ = *(*int32)(unsafe.Add(a, uint32(h)+68))
	switch qZ - 1 {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	qU = *(*int32)(unsafe.Add(a, uint32(c)+312))
	hY = qU
	goto as
cB:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+312))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = aL & 3
	if 2 <= uint32(bv) {
		goto c4
	}
	dI = aL & -4
	qA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	if qA&1 != 0 {
		goto c5
	}
	bw = dI
c6:
	qC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)))))
	if qC&1 != 0 {
		goto c7
	}
	hU = bw
c8:
	qE = *(*int32)(unsafe.Add(a, uint32(hU+32)))
	dJ = qE
at:
	qF = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+648)))
	if qJ == 1 {
		goto a
	}
	switch dG {
	case 0, 7:
		goto cR
	case 1:
		goto c9
	case 2:
		hY = bu
		goto as
	default:
		goto a
	case 6:
		d8 = bu
		goto aq
	}
c4:
	if bv == 3 {
		goto P
	}
	dH = aL & -4
	qx = 0
	qy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dH)))))
	if qy&1 == qx {
		dJ = dH
		goto at
	}
	qz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dH)))))
	dJ = qz & -8
	goto at
c5:
	qB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)))))
	bw = qB & -8
	goto c6
c7:
	qD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)))))
	hU = qD & -8
	goto c8
c9:
	aM = aL & -4
	qK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	hV = qK & 1
	if bv == 2 {
		goto da
	}
	if hV != 0 {
		goto db
	}
	bx = aM
dc:
	qN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	if qN&1 != 0 {
		goto dd
	}
	hW = bx
de:
	qP = *(*int32)(unsafe.Add(a, uint32(hW+32)))
	dK = qP
au:
	qQ = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ&-4)+152)) = uint8(qR)
	hX = *(*int32)(unsafe.Add(a, uint32(bu-32)))
	qS = *(*int32)(unsafe.Add(a, uint32(hX)+92))
	if qS == 0 {
		goto a
	}
	qT = 1
	*(*uint8)(unsafe.Add(a, uint32(hX)+104)) = uint8(qT)
	goto a
da:
	if hV == 0 {
		dK = aM
		goto au
	}
	qL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	dK = qL & -8
	goto au
db:
	qM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	bx = qM & -8
	goto dc
dd:
	qO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	hW = qO & -8
	goto de
cZ:
	qY = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = qY
	z1 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(z))) = z3
	h0 = 1
	goto c0
df:
	ri = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ri == 1 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607764
	base.Wasm_trap_unreachable()
	for {
	}
av:
	goto df
aw:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if h9 != 2 {
		goto dh
	}
	rh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if rh != 0 {
		goto c1
	}
	goto av
m:
	q6 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	switch q6 - 1 {
	case 0:
		goto di
	case 1:
		goto dj
	default:
	}
v:
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4934(m, dL)
	a = m.M
	b = m.StepsLeft
	goto m
c3:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, c+36, q5)
	a = m.M
	b = m.StepsLeft
	goto m
c2:
	dL = c + 36
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if q0 != 1 {
		goto ax
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch q1 {
	case 0, 1:
		h1 = dL
	default:
		goto ax
	case 7:
		goto dk
	}
dl:
	bz = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.StepsLeft = b - 1
	Fn4934(m, dL)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h)))
	q4 = *(*int32)(unsafe.Add(a, uint32(h2)+36))
	if q4 == bz {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h2)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz-4))) = 9
	goto m
dk:
	q2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+120))
	h1 = q3 + 20
	goto dl
dj:
	rc = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if rc != 0 {
		goto v
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	if rd&1 == 0 {
		goto v
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	re = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if re == 1 {
		goto dm
	}
	h8 = h6
dn:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = h8
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	rg = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(rg)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 1
	goto v
di:
	q7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q7 != 8 {
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h)))
	q8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if q9 == 1 {
		goto do
	}
	h5 = h3
dp:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 2
	m.StepsLeft = b - 1
	rb = Fn7120(m, c+36, h5, dM)
	a = m.M
	b = m.StepsLeft
	goto aw
do:
	if dM != 0 {
		goto dq
	}
	h4 = 0
dr:
	*(*int32)(unsafe.Add(a, uint32(h3)+36)) = h4
	ra = *(*int32)(unsafe.Add(a, uint32(h)))
	h5 = ra
	goto dp
dq:
	h4 = dM | 1
	goto dr
dm:
	*(*int32)(unsafe.Add(a, uint32(h6)+36)) = h7
	rf = *(*int32)(unsafe.Add(a, uint32(h)))
	h8 = rf
	goto dn
dh:
	if uint32(h9) < 2 {
		goto av
	}
	goto k
dg:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(rj)+12))
	ia = dN & 3
	if 2 <= uint32(ia) {
		goto ds
	}
	dP = dN & -4
	rn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dP)))))
	if rn&1 != 0 {
		goto dt
	}
	bA = dP
du:
	rp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	if rp&1 != 0 {
		goto dv
	}
	ib = bA
dw:
	rr = *(*int32)(unsafe.Add(a, uint32(ib+32)))
	dQ = rr
ay:
	ic = dQ + 12
	rs = *(*int32)(unsafe.Add(a, uint32(ic)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+4))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv)+648)))
	if rw != 0 {
		goto a
	}
	id = -2
	aN = *(*int32)(unsafe.Add(a, uint32(by)))
	ie = aN * -480352335
	if uint32(ie) <= 1 {
		goto dx
	}
	y = ie & id
dy:
	dR = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at == dR {
		goto dz
	}
	pt = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ih = base.I32_wrap_i64(pt) & 255
	dS = int32(uint32(y) >> (uint(ih) % 32))
	ii = 2
	dT = at + dS<<(uint(ii)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = dT
	ij = 32 - ih
	ik = at + int32(1)<<(uint(ij)%32)<<(uint(ii)%32) + dS<<3
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = ik
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU == 0 {
		goto dA
	}
	if dU&-2 != y {
		goto az
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ik)))
	if rx != aN {
		goto az
	}
	Ad = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bE = at
	dd = Ad
	goto S
ds:
	if ia == 3 {
		goto P
	}
	dO = dN & -4
	rk = 0
	rl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO)))))
	if rl&1 == rk {
		dQ = dO
		goto ay
	}
	rm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO)))))
	dQ = rm & -8
	goto ay
dt:
	ro = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dP)))))
	bA = ro & -8
	goto du
dv:
	rq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	ib = rq & -8
	goto dw
dx:
	y = id
	goto dy
dz:
	ig = 0
	aP = dR
	aQ = ig
	ed = ig
	goto R
dA:
	Ac = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bE = at
	dd = Ac
	goto S
az:
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(il)
	im = -1
	Ae = *(*int64)(unsafe.Add(a, uint32(c)+384))
	dV = 1
	in = dS
	dW = at
	dX = dU
	io = dT
	ip = il
	g2 = pt
	g3 = Ae
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = c + 384
	if ip != 0 {
		ad = dW
		dY = iq
		db = g2
		dc = g3
		dZ = 1
		goto aA
	}
	if dX == 1 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = dX | 1
	Ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ry = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ry
	dY = c + 392
	db = Ag
	dc = g3
	dZ = 0
aA:
	d0 = (dV + in) & int32(int64(im<<(uint(ij)%32))^int64(im))
	d1 = ad + d0<<2
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = d1
	if ad != 0 {
		goto dD
	}
	ir = 0
dE:
	is = ad + ir<<2 + d0<<3
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = is
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 != 0 {
		goto dF
	}
	it = dY
dG:
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = dc
	Ah = *(*int64)(unsafe.Add(a, uint32(it)))
	bE = ad
	dd = Ah
	goto S
dC:
	Af = *(*int64)(unsafe.Add(a, uint32(c)+392))
	ad = dW
	dY = iq
	db = g2
	dc = Af
	dZ = 1
	goto aA
dD:
	ir = int32(1) << (uint(32-base.I32_wrap_i64(db)&255) % 32)
	goto dE
aB:
	dV = dV + 1
	in = d0
	dW = ad
	dX = d2
	io = d1
	ip = dZ
	g2 = db
	g3 = dc
	goto dB
dF:
	if d2&-2 != y {
		goto aB
	}
	rz = *(*int32)(unsafe.Add(a, uint32(is)))
	if rz != aN {
		goto aB
	}
	it = c + 392
	goto dG
cS:
	if iu == 0 {
		d3 = aO
		goto ar
	}
	rB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	d3 = rB & -8
	goto ar
cT:
	rC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	bB = rC & -8
	goto cU
cV:
	rE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	iv = rE & -8
	goto cW
cY:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rV
	rW = m.G0
	bC = rW - 16
	m.G0 = bC
	rX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if rX == 7 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 0
	iw = bC + 12
	m.StepsLeft = b - 1
	r1 = Fn4930(m, s, iw)
	a = m.M
	b = m.StepsLeft
	if r1 != 0 {
		goto dI
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(s)))
	d4 = *(*int32)(unsafe.Add(a, uint32(r2)+12))
	ix = d4 & 3
	if 2 <= uint32(ix) {
		goto dJ
	}
	d6 = d4 & -4
	r6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d6)))))
	if r6&1 != 0 {
		goto dK
	}
	bD = d6
dL:
	r8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)))))
	if r8&1 != 0 {
		goto dM
	}
	iy = bD
dN:
	sa = *(*int32)(unsafe.Add(a, uint32(iy+32)))
	d7 = sa
aC:
	sb = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	iz = sb&-4 + 28
dO:
	sc = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = sc
dP:
	m.G0 = bC + 16
	sd = 1
	*(*uint8)(unsafe.Add(a, uint32(iA)+70)) = uint8(sd)
	goto a
dQ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	rY = *(*int32)(unsafe.Add(a, uint32(s)+24))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+120))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+24))
	iA = r0
	goto dP
dI:
	iz = iw
	goto dO
dJ:
	if ix == 3 {
		goto dQ
	}
	d5 = d4 & -4
	r3 = 0
	r4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	if r4&1 == r3 {
		d7 = d5
		goto aC
	}
	r5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	d7 = r5 & -8
	goto aC
dK:
	r7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d6)))))
	bD = r7 & -8
	goto dL
dM:
	r9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)))))
	iy = r9 & -8
	goto dN
dR:
	ea = d9 & -4
	goto cQ
cP:
	if iB-3 != 0 {
		goto dR
	}
	goto P
cH:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	sv = Fn2608(m, c+8, int32(1)<<(uint(32-su)%32))
	a = m.M
	b = m.StepsLeft
	if sv == 2 {
		goto Q
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	iF = 32 - iE
	iG = int32(1) << (uint(iF) % 32)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ee = int32(uint32(y) >> (uint(iE) % 32))
	iH = 2
	ef = aR + ee<<(uint(iH)%32)
	iI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if uint32(iI) < uint32(iH) {
		goto dS
	}
	iK = -1
	iL = ee
	iM = ef
	eg = 1
	iN = iI
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(iM))) = iN | eh
	ei = (iL + eg) & int32(int64(iK<<(uint(iF)%32))^int64(iK))
	ej = aR + ei<<2
	iO = *(*int32)(unsafe.Add(a, uint32(ej)))
	if uint32(eh) < uint32(iO) {
		iL = ei
		iM = ej
		eg = eg + eh
		iN = iO
		goto dT
	}
	ae = aR + iG<<2 + ei<<3
	au = ej
	av = y
	goto l
dS:
	if aR != 0 {
		goto dU
	}
	iJ = 0
dV:
	ae = aR + iJ<<2 + ee<<3
	au = ef
	av = y
	goto l
dU:
	iJ = iG
	goto dV
cI:
	sx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = sx - iP
	ae = aP
	au = aQ
	av = y | iP
	goto l
cJ:
	ek = iS
	goto cK
cL:
	iU = iT << (uint(iR) % 32)
	goto cM
cN:
	if aS != 0 {
		goto dW
	}
	i0 = 0
dX:
	ae = aS + i0<<2 + el<<3
	au = em
	av = y
	goto l
dW:
	i0 = iX
	goto dX
dY:
	if uint32(bG) < 2 {
		bt = bG
		goto ao
	}
	goto cA
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if bG != 2 {
		goto dY
	}
	sX = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if sX != 0 {
		goto a
	}
	bt = bG
	goto ao
n:
	sM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch sM - 1 {
	case 0:
		goto dZ
	case 1:
		goto d0
	default:
	}
w:
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4934(m, es)
	a = m.M
	b = m.StepsLeft
	goto n
cF:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, c+312, sL)
	a = m.M
	b = m.StepsLeft
	goto n
cE:
	es = c + 312
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if sG != 1 {
		goto aE
	}
	sH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch sH {
	case 0, 1:
		i6 = es
	default:
		goto aE
	case 7:
		goto d1
	}
d2:
	bF = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.StepsLeft = b - 1
	Fn4934(m, es)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto n
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d)))
	sK = *(*int32)(unsafe.Add(a, uint32(i7)+36))
	if sK == bF {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i7)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF-4))) = 9
	goto n
d1:
	sI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+120))
	i6 = sJ + 20
	goto d2
d0:
	sS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if sS != 0 {
		goto w
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if sT&1 == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d)))
	jc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if sU == 1 {
		goto d3
	}
	jd = jb
d4:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = jd
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	sW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(sW)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	goto w
dZ:
	sN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sN != 8 {
		goto w
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	sO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(sO)))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if sP == 1 {
		goto d5
	}
	ja = i8
d6:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	sR = Fn7120(m, c+312, ja, et)
	a = m.M
	b = m.StepsLeft
	goto aD
d5:
	if et != 0 {
		goto d7
	}
	i9 = 0
d8:
	*(*int32)(unsafe.Add(a, uint32(i8)+36)) = i9
	sQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ja = sQ
	goto d6
d7:
	i9 = et | 1
	goto d8
d3:
	*(*int32)(unsafe.Add(a, uint32(jb)+36)) = jc
	sV = *(*int32)(unsafe.Add(a, uint32(d)))
	jd = sV
	goto d4
u:
	m.G0 = f + 240
	ve = *(*int32)(unsafe.Add(a, uint32(X)+2308))
	eT = *(*int32)(unsafe.Add(a, uint32(ve+104)))
	if eT == 0 {
		cV = l1
		bb = l2
		g = l
		N = X
		cW = F
		cX = C
		goto aF
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+8)))
	if vf&1 != 0 {
		cV = l1
		bb = l2
		g = l
		N = X
		cW = F
		cX = C
		goto aF
	}
	aw = l1
	ax = l2
	T = eT
	vg = l
	kc = X
	vh = base.B2i32(F == C)
	vi = F
	vj = C
	kd = hD
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(T)))
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+8)))
	if vh != 0 {
		goto aG
	}
	vl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+4))
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(vo)+648)))
	if vp != 1 {
		goto aG
	}
	if kd&1 == 0 {
		goto b
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	aW = 0
	kg = *(*int32)(unsafe.Add(a, uint32(T)+112))
	if kg == aW {
		B = aW
		goto f
	}
	eU = kg << 2
	bU = *(*int32)(unsafe.Add(a, uint32(T)+108))
	if kf != 0 {
		goto ea
	}
	if bT == 0 {
		B = aW
		goto f
	}
	e1 = bU
	kv = eU
	e2 = aW
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	kw = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if kw&1 == 0 {
		b3 = e2
		goto aH
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if e3&251658240 == 83886080 {
		b3 = e2
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = kw & -4
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = (e3+16777216)&251658240 | e3&-251658241
	b3 = 1
aH:
	kx = 4
	ky = kv - kx
	if ky != 0 {
		e1 = e1 + kx
		kv = ky
		e2 = b3
		goto eb
	}
	B = b3
f:
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if e4 == 0 {
		ay = B
		goto o
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e4+12)))
	if kz == 0 {
		ay = B
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e4+8)))
	e5 = b4 + kz<<2
	if kf != 0 {
		goto ec
	}
	if bT == 0 {
		ay = B
		goto o
	}
	fi = b4
	fj = B
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = *(*int32)(unsafe.Add(a, uint32(fi)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS - -64)))
	if kT != 0 {
		goto ee
	}
	fn = fj
ef:
	kY = fi + 4
	if kY != e5 {
		fi = kY
		fj = fn
		goto ed
	}
	ay = fn
o:
	if ay == 0 {
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if kZ&3 != 0 {
		goto b
	}
	vy = *(*int32)(unsafe.Add(a, uint32(kZ)+28))
	if vy == 0 {
		goto b
	}
	vz = *(*int32)(unsafe.Add(a, uint32(kc)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+68))
	m.StepsLeft = b - 1
	Fn4916(m, vA, i, 1, 0)
	a = m.M
	b = m.StepsLeft
b:
	if vk&1 == 0 {
		T = ke
		goto d9
	}
	cV = aw
	bb = ax
	g = vg
	N = kc
	cW = vi
	cX = vj
aF:
	n8 = 78
	if cW != cX {
		gM = n8
		goto U
	}
	yp = *(*int32)(unsafe.Add(a, uint32(N)+2308))
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+164))
	if yq != 0 {
		gM = n8
		goto U
	}
	n9 = g + 32
	base.MemoryFill(m, n9, int32(0), int32(582))
	m.StepsLeft = b - 1
	Fn2508(m, n9, N, 41)
	a = m.M
	b = m.StepsLeft
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+608)))
	if yr != 0 {
		goto aI
	}
eg:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	jh = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if jh != 0 {
		bI = jh
		goto ck
	}
	goto u
eh:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	goto eh
cn:
	ji = 42
	aT = 0
	m.StepsLeft = b - 1
	Fn4977(m, ji, 8572172, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4977(m, ji, 8472383, aT)
	a = m.M
	b = m.StepsLeft
	jj = 1
	e = f + 160
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aT
	jk = f + 164
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+36)))
	if s6&jj == aT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 2
	m.StepsLeft = b - 1
	s9 = Fn7120(m, jk, S, 0)
	a = m.M
	b = m.StepsLeft
	ta = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch ta - 1 {
	case 0:
		goto V
	case 1:
		goto ek
	default:
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if jt != 2 {
		goto el
	}
	tl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if tl == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn6589(m, e)
	a = m.M
	b = m.StepsLeft
	goto g
em:
	tm = *(*int32)(unsafe.Add(a, uint32(f)+228))
	ju = tm
	H = jj
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ju {
	case 0:
		goto W
	case 1:
		goto eo
	case 2:
		goto ep
	default:
		goto k
	}
V:
	tg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if tg != 8 {
		goto g
	}
	jq = *(*int32)(unsafe.Add(a, uint32(e)))
	th = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if ti == 1 {
		goto eq
	}
	js = jq
er:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 2
	m.StepsLeft = b - 1
	tk = Fn7120(m, jk, js, eu)
	a = m.M
	b = m.StepsLeft
	goto g
ej:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	s7 = *(*int32)(unsafe.Add(a, uint32(S)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	jl = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(jl)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s7
	jm = *(*int32)(unsafe.Add(a, uint32(S)+120))
	if jm == jl {
		goto V
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(jm)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s8
	goto V
ek:
	tb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if tb != 0 {
		goto g
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if tc&1 == 0 {
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)))
	jo = *(*int32)(unsafe.Add(a, uint32(e)+60))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if td == 1 {
		goto es
	}
	jp = jn
et:
	*(*int32)(unsafe.Add(a, uint32(s9))) = jo
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jp
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	tf = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(tf)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	goto g
es:
	*(*int32)(unsafe.Add(a, uint32(jn)+36)) = jo
	te = *(*int32)(unsafe.Add(a, uint32(e)))
	jp = te
	goto et
eq:
	if eu != 0 {
		goto eu
	}
	jr = 0
ev:
	*(*int32)(unsafe.Add(a, uint32(jq)+36)) = jr
	tj = *(*int32)(unsafe.Add(a, uint32(e)))
	js = tj
	goto er
eu:
	jr = eu | 1
	goto ev
aJ:
	goto em
el:
	if uint32(jt) < 2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8472413, 0)
	a = m.M
	b = m.StepsLeft
	goto co
W:
	goto ew
aK:
	switch ev {
	case 0:
		ew = 8525645
		goto X
	case 1:
		goto ex
	case 2:
		goto ey
	case 3:
		goto ez
	case 4:
		goto eA
	case 5:
		goto eB
	case 6:
		goto eC
	case 7:
		goto eD
	case 8:
		goto eE
	case 9:
		goto eF
	default:
		jE = ev
	}
eG:
	switch jE {
	case 0, 7:
		goto eH
	default:
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch uU - 1 {
	case 0:
		goto eI
	case 1:
		goto eJ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	tn = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if tn == 0 {
		goto W
	}
	to = *(*int32)(unsafe.Add(a, uint32(f)+168))
	ev = to
	goto aK
eo:
	jv = *(*int32)(unsafe.Add(a, uint32(f)+168))
	switch jv - 3 {
	case 0, 5:
		goto W
	default:
		ev = jv
		goto aK
	}
c:
	tU = *(*int32)(unsafe.Add(a, uint32(f)+168))
	jE = tU
	goto eG
eE:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	tT = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = tT
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467773, f+16)
	a = m.M
	b = m.StepsLeft
	goto c
ez:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	tS = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = tS
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467795, f+32)
	a = m.M
	b = m.StepsLeft
	goto c
eB:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = H
	tR = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = tR
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467881, f+48)
	a = m.M
	b = m.StepsLeft
	goto c
eF:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = H
	tQ = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = tQ
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467909, f+96)
	a = m.M
	b = m.StepsLeft
	goto c
eA:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = H
	tP = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = tP
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467817, f+80)
	a = m.M
	b = m.StepsLeft
	goto c
ey:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = H
	tO = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = tO
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467942, f - -64)
	a = m.M
	b = m.StepsLeft
	goto c
X:
	tq = *(*int32)(unsafe.Add(a, uint32(R)))
	aU = *(*int32)(unsafe.Add(a, uint32(tq)+12))
	bJ = aU & 3
	tr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if tr == 1 {
		goto eK
	}
	if 2 <= uint32(bJ) {
		goto eL
	}
	eA = aU & -4
	tD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA)))))
	if tD&1 != 0 {
		goto eM
	}
	bL = eA
eN:
	tF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)))))
	if tF&1 != 0 {
		goto eO
	}
	jx = bL
eP:
	tH = *(*int32)(unsafe.Add(a, uint32(jx+32)))
	eB = tH
aL:
	af = eB
Y:
	jy = *(*int32)(unsafe.Add(a, uint32(f)+164))
	eC = *(*int32)(unsafe.Add(a, uint32(af)+12))
	tI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eC)))))
	if tI&1 != 0 {
		goto eQ
	}
	jz = eC
eR:
	pu = *(*int64)(unsafe.Add(a, uint32(jz+24)))
	if pu&-4294967296 == -523986010112 {
		goto ei
	}
	eD = 0
	jA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(pu))+60))
	if jA != 0 {
		goto eS
	}
	jB = eD
eT:
	tL = *(*int32)(unsafe.Add(a, uint32(af)+36))
	tM = *(*int32)(unsafe.Add(a, uint32(af)+32))
	jC = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if base.B2i32(7 < uint32(jC))|base.B2i32(int32(1)<<(uint(jC)%32)&131 == 0) != 0 {
		eE = eD
		goto aM
	}
	jD = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	if jD&2 != 0 {
		eE = eD
		goto aM
	}
	eE = jD & -4
aM:
	*(*int32)(unsafe.Add(a, uint32(f+128))) = tM
	*(*int32)(unsafe.Add(a, uint32(f+132))) = tL
	*(*int32)(unsafe.Add(a, uint32(f+136))) = eE
	*(*int32)(unsafe.Add(a, uint32(f+140))) = af
	tN = *(*int32)(unsafe.Add(a, uint32(f)+172))
	*(*int32)(unsafe.Add(a, uint32(f+144))) = tN
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = ew
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = jy
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = jB
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8592430, f+112)
	a = m.M
	b = m.StepsLeft
	goto c
ex:
	ew = 8509956
	goto X
eD:
	ew = 8495082
	goto X
eC:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	tp = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = tp
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467860, f)
	a = m.M
	b = m.StepsLeft
	goto c
eU:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	if 2 <= uint32(bJ) {
		goto eV
	}
	ey = aU & -4
	tv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ey)))))
	if tv&1 != 0 {
		goto eW
	}
	bK = ey
eX:
	tx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	if tx&1 != 0 {
		goto eY
	}
	jw = bK
eZ:
	tz = *(*int32)(unsafe.Add(a, uint32(jw+32)))
	af = tz
	goto Y
e0:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	if bJ == 3 {
		goto e0
	}
	ex = aU & -4
	ts = 0
	tt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)))))
	if tt&1 == ts {
		eB = ex
		goto aL
	}
	tu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)))))
	af = tu & -8
	goto Y
eW:
	tw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ey)))))
	bK = tw & -8
	goto eX
eY:
	ty = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	jw = ty & -8
	goto eZ
eL:
	if bJ == 3 {
		goto eU
	}
	ez = aU & -4
	tA = 0
	tB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ez)))))
	if tB&1 == tA {
		eB = ez
		goto aL
	}
	tC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ez)))))
	af = tC & -8
	goto Y
eM:
	tE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA)))))
	bL = tE & -8
	goto eN
eO:
	tG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)))))
	jx = tG & -8
	goto eP
eQ:
	tJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eC)))))
	jz = tJ & -8
	goto eR
eS:
	tK = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = tK
	goto eT
eH:
	tV = *(*int32)(unsafe.Add(a, uint32(R)))
	eF = *(*int32)(unsafe.Add(a, uint32(tV)+12))
	jF = eF & 3
	if 2 <= uint32(jF) {
		goto e1
	}
	eH = eF & -4
	tZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)))))
	if tZ&1 != 0 {
		goto e2
	}
	bM = eH
e3:
	t1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM)))))
	if t1&1 != 0 {
		goto e4
	}
	jG = bM
e5:
	t3 = *(*int32)(unsafe.Add(a, uint32(jG+32)))
	bN = t3
aN:
	t4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if t4 == 7 {
		goto e6
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if jJ&3 != 0 {
		goto x
	}
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+28))
	if jK == 0 {
		goto x
	}
	jL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if uint32(jL) < uint32(jN) {
		goto x
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	if uint32(jN+t7) < uint32(jL) {
		goto x
	}
	eI = 0
aO:
	if eI != 0 {
		goto h
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(R)))
	aV = *(*int32)(unsafe.Add(a, uint32(t8)+12))
	bO = aV & 3
	t9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if t9 == 1 {
		goto e7
	}
	if 2 <= uint32(bO) {
		goto e8
	}
	eM = aV & -4
	ul = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eM)))))
	if ul&1 != 0 {
		goto e9
	}
	bQ = eM
fa:
	un = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)))))
	if un&1 != 0 {
		goto fb
	}
	jQ = bQ
fc:
	up = *(*int32)(unsafe.Add(a, uint32(jQ+32)))
	eN = up
aP:
	ag = eN
Z:
	jR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if jR&3 != 0 {
		goto h
	}
	uq = *(*int32)(unsafe.Add(a, uint32(jR)+28))
	if uq == 0 {
		goto h
	}
	ur = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+4))
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(uu)+648)))
	if uv != 0 {
		goto h
	}
	jS = 0
	jT = ag & -1048576
	uw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	A = *(*int32)(unsafe.Add(a, uint32(uw&-4)+28))
	ux = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jU = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if 4 <= uint32(ux-jU) {
		goto fd
	}
fe:
	uJ = *(*int32)(unsafe.Add(a, uint32(A)+84))
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = uJ + 1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+44))
	uK = *(*int32)(unsafe.Add(a, uint32(jT)+32))
	uL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uK)+8))))
	j1 = 0
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+28)))
	if base.B2i32(uL == j1)|eP&256 == j1 {
		goto ff
	}
fg:
	uO = eP | 256
	*(*uint16)(unsafe.Add(a, uint32(ai)+28)) = uint16(uO)
	uP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uP != 7 {
		goto fh
	}
	goto h
fi:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	if jF == 3 {
		goto fi
	}
	eG = eF & -4
	tW = 0
	tX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eG)))))
	if tX&1 == tW {
		bN = eG
		goto aN
	}
	tY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eG)))))
	bN = tY & -8
	goto aN
e2:
	t0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)))))
	bM = t0 & -8
	goto e3
e4:
	t2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM)))))
	jG = t2 & -8
	goto e5
fj:
	jO = *(*int32)(unsafe.Add(a, uint32(jI)+28))
	eI = base.B2i32(jO == 0) | base.B2i32(jH != jO)
	goto aO
e6:
	t5 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+120))
	jH = *(*int32)(unsafe.Add(a, uint32(t6)+24))
	*(*int32)(unsafe.Add(a, uint32(f+236))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if jI&3 == 0 {
		goto fj
	}
	eI = 1
	goto aO
x:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	if 2 <= uint32(bO) {
		goto fl
	}
	eK = aV & -4
	ud = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eK)))))
	if ud&1 != 0 {
		goto fm
	}
	bP = eK
fn:
	uf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)))))
	if uf&1 != 0 {
		goto fo
	}
	jP = bP
fp:
	uh = *(*int32)(unsafe.Add(a, uint32(jP+32)))
	ag = uh
	goto Z
fq:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	if bO == 3 {
		goto fq
	}
	eJ = aV & -4
	ua = 0
	ub = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eJ)))))
	if ub&1 == ua {
		eN = eJ
		goto aP
	}
	uc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eJ)))))
	ag = uc & -8
	goto Z
fm:
	ue = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eK)))))
	bP = ue & -8
	goto fn
fo:
	ug = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)))))
	jP = ug & -8
	goto fp
e8:
	if bO == 3 {
		goto fk
	}
	eL = aV & -4
	ui = 0
	uj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eL)))))
	if uj&1 == ui {
		eN = eL
		goto aP
	}
	uk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eL)))))
	ag = uk & -8
	goto Z
e9:
	um = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eM)))))
	bQ = um & -8
	goto fa
fb:
	uo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)))))
	jQ = uo & -8
	goto fc
fd:
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+32))
	jW = jU
	eO = jS
	jX = jS
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = *(*int32)(unsafe.Add(a, uint32(jW+A+eO)))
	uz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ah = uy + (uz + A)
	uA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if uA == 0 {
		goto aQ
	}
	uB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jV)+8))))
	if uB == 0 {
		goto aQ
	}
	uC = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	m.StepsLeft = b - 1
	Fn4921(m, A, uC)
	a = m.M
	b = m.StepsLeft
aQ:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = jY
	uD = *(*int32)(unsafe.Add(a, uint32(A)+44))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+25)))
	uG = uF & 128
	*(*uint8)(unsafe.Add(a, uint32(ah)+25)) = uint8(uG)
	*(*uint16)(unsafe.Add(a, uint32(ah)+26)) = uint16(jY)
	uH = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	*(*int32)(unsafe.Add(a, uint32(ah))) = uE + uH
	jZ = jX + 1
	uI = *(*int32)(unsafe.Add(a, uint32(A)+24))
	j0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if uint32(jZ) < uint32(int32(uint32(uI-j0)>>2)) {
		jW = j0
		eO = eO + 4
		jX = jZ
		goto fr
	}
	goto fe
fh:
	uQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	uR = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(ai&-1048576)+4))
	uT = 1
	*(*uint8)(unsafe.Add(a, uint32(uS)+uint32(_consts[7]))) = uint8(uT)
	j2 = eP & 31
	m.StepsLeft = b - 1
	Fn4370(m, uQ-j2, j2+uR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	uM = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if uM != 0 {
		goto ft
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if uN != 0 {
		goto fs
	}
	goto fg
fu:
	ju = eS
	H = H + 1
	goto en
aR:
	goto fu
aS:
	eS = *(*int32)(unsafe.Add(a, uint32(f)+228))
	if eS != 2 {
		goto fv
	}
	vc = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if vc != 0 {
		goto h
	}
	goto aR
p:
	u1 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch u1 - 1 {
	case 0:
		goto fw
	case 1:
		goto fx
	default:
	}
y:
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4934(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto p
eJ:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, f+164, u0)
	a = m.M
	b = m.StepsLeft
	goto p
eI:
	eQ = f + 164
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if uV != 1 {
		goto aT
	}
	uW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch uW {
	case 0, 1:
		j3 = eQ
	default:
		goto aT
	case 7:
		goto fy
	}
fz:
	bR = *(*int32)(unsafe.Add(a, uint32(j3)))
	m.StepsLeft = b - 1
	Fn4934(m, eQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	uZ = *(*int32)(unsafe.Add(a, uint32(j4)+36))
	if uZ == bR {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j4)+36)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR-4))) = 9
	goto p
fy:
	uX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+120))
	j3 = uY + 20
	goto fz
fx:
	u7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if u7 != 0 {
		goto y
	}
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if u8&1 == 0 {
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e)))
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if u9 == 1 {
		goto fA
	}
	ka = j8
fB:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ka
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	vb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(vb)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j9
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	goto y
fw:
	u2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u2 != 8 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(e)))
	u3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if u4 == 1 {
		goto fC
	}
	j7 = j5
fD:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 2
	m.StepsLeft = b - 1
	u6 = Fn7120(m, f+164, j7, eR)
	a = m.M
	b = m.StepsLeft
	goto aS
fC:
	if eR != 0 {
		goto fE
	}
	j6 = 0
fF:
	*(*int32)(unsafe.Add(a, uint32(j5)+36)) = j6
	u5 = *(*int32)(unsafe.Add(a, uint32(e)))
	j7 = u5
	goto fD
fE:
	j6 = eR | 1
	goto fF
fA:
	*(*int32)(unsafe.Add(a, uint32(j8)+36)) = j9
	va = *(*int32)(unsafe.Add(a, uint32(e)))
	ka = va
	goto fB
fv:
	if uint32(eS) < 2 {
		goto aR
	}
	goto k
aG:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fo&3 != 0 {
		goto z
	}
	vB = *(*int32)(unsafe.Add(a, uint32(fo)+28))
	if vB == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	r = Fn4982(m, fo, aw, i)
	a = m.M
	b = m.StepsLeft
	vC = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if vC == 2 {
		goto z
	}
	vD = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if vD != 0 {
		goto z
	}
	vE = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	vF = m.G0
	az = vF - 16
	m.G0 = az
	vG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	vH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k0 = vG - vH
	if 4 <= uint32(k0) {
		goto fG
	}
fH:
	vJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(r)))
	k3 = vJ - vK
	if uint32(k3) < 8 {
		goto fI
	}
	k4 = 0
	fq = k4
	fr = k4
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = -523986010112
	vL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(int32(uint32(vL-k5)>>3)) <= uint32(fq) {
		goto fK
	}
	m.StepsLeft = b - 1
	Fn1436(m, r+k5+fr, az)
	a = m.M
	b = m.StepsLeft
	k6 = fq + 1
	if k6 != int32(uint32(k3)>>3) {
		fq = k6
		fr = fr + 8
		goto fJ
	}
fI:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if aj == 0 {
		goto A
	}
	aX = aj & -1048576
	vM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if vM == 0 {
		goto fL
	}
	vN = *(*int32)(unsafe.Add(a, uint32(aj-8)))
	k7 = vN & -4
fM:
	vO = *(*int32)(unsafe.Add(a, uint32(k7)))
	vP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(vO)+8))))
	if vP == 0 {
		goto A
	}
	vQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX+int32(uint32(aj)>>6)&16380-192)))))
	if int32(uint32(vQ)>>(uint(int32(uint32(aj)>>3))%32))&1 != 0 {
		goto A
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+16)))
	if vR == 1 {
		goto fN
	}
fO:
	vW = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(aj&-4096)+4)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, vW, aj, vY)
	a = m.M
	b = m.StepsLeft
A:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = k9
	la = vE + 996
	if r&1048575 == k9 {
		goto fP
	}
	vZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r&-1048576|int32(uint32(r)>>17)&4)+192))))
	if int32(uint32(vZ)>>(uint(int32(uint32(r)>>14))%32))&1 != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn3417(m, la, r)
	a = m.M
	b = m.StepsLeft
aU:
	m.G0 = az + 16
z:
	v0 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if v0 == 0 {
		goto q
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+152)))
	if v1 != 0 {
		goto q
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Y = Fn4980(m, v2&-4, i)
	a = m.M
	b = m.StepsLeft
	v3 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if v3 == 2 {
		goto q
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ak == 0 {
		goto B
	}
	aY = ak & -1048576
	v5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if v5 == 0 {
		goto fQ
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	lb = v6 & -4
fR:
	v7 = *(*int32)(unsafe.Add(a, uint32(lb)))
	v8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v7)+8))))
	if v8 == 0 {
		goto B
	}
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY+int32(uint32(ak)>>6)&16380-192)))))
	if int32(uint32(v9)>>(uint(int32(uint32(ak)>>3))%32))&1 != 0 {
		goto B
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(lc)+16)))
	if wa == 1 {
		goto fS
	}
fT:
	wf = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-4096)+4)))
	wh = *(*int32)(unsafe.Add(a, uint32(wg<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, wf, ak, wh)
	a = m.M
	b = m.StepsLeft
B:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = ld
	le = v4 + 996
	if Y&1048575 == ld {
		goto fU
	}
	wi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y&-1048576|int32(uint32(Y)>>17)&4)+192))))
	if int32(uint32(wi)>>(uint(int32(uint32(Y)>>14))%32))&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3417(m, le, Y)
	a = m.M
	b = m.StepsLeft
q:
	lf = *(*int32)(unsafe.Add(a, uint32(i)+44))
	lg = 255
	lh = lf & lg
	if lh != lg {
		goto fV
	}
fW:
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = 3
	if li&lj == lj {
		goto fX
	}
	lk = li & -4
	ll = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(lk)+124)), uint32(ll))
	fs = *(*int32)(unsafe.Add(a, uint32(lk)+40))
	if fs == ll {
		goto C
	}
	lm = *(*int32)(unsafe.Add(a, uint32(fs+12)))
	if lm == 0 {
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs+8)))
	ln = lm << 2
	fu = ln - 4
	lo = 28
	if fu&lo != lo {
		goto fY
	}
	ls = ft
fZ:
	if uint32(fu) < 28 {
		goto C
	}
	I = ls
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wl = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = 0
	wm = 76
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wl)+76)), uint32(Z))
	wn = *(*int32)(unsafe.Add(a, uint32(I+4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wn)+76)), uint32(Z))
	wo = *(*int32)(unsafe.Add(a, uint32(I+8)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wo)+76)), uint32(Z))
	wp = *(*int32)(unsafe.Add(a, uint32(I+12)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wp)+76)), uint32(Z))
	wq = *(*int32)(unsafe.Add(a, uint32(I+16)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wq)+76)), uint32(Z))
	wr = *(*int32)(unsafe.Add(a, uint32(I+20)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wr)+76)), uint32(Z))
	ws = *(*int32)(unsafe.Add(a, uint32(I+24)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ws)+76)), uint32(Z))
	wt = *(*int32)(unsafe.Add(a, uint32(I+28)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wt)+76)), uint32(Z))
	lt = I + 32
	if lt != ft+ln {
		I = lt
		goto f0
	}
C:
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if wu != 1 {
		t = T
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+2308))
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(ww)+160)))
	if wx != 0 {
		aZ = cg
		goto aa
	}
	lu = cg & -4
	wy = *(*int32)(unsafe.Add(a, uint32(lu)+24))
	if wy != 0 {
		aZ = cg
		goto aa
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(lu)+152)))
	if wz != 0 {
		aZ = cg
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4973(m, i, aw)
	a = m.M
	b = m.StepsLeft
	wA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aZ = wA
aa:
	if aZ&3 == 0 {
		goto f1
	}
f2:
	wB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	ch = *(*int32)(unsafe.Add(a, uint32(wD)+4))
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+832)))
	if wE&4 != 0 {
		ci = ch
		goto ab
	}
	wF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if wF&1 != 0 {
		ci = ch
		goto ab
	}
	wG = *(*int32)(unsafe.Add(a, uint32(aw)))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+742)))
	if wI != 0 {
		ci = ch
		goto ab
	}
	m.StepsLeft = b - 1
	Fn6889(m, i)
	a = m.M
	b = m.StepsLeft
	wJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+4))
	ci = wM
ab:
	m.StepsLeft = b - 1
	Fn4318(m, ci+304, i)
	a = m.M
	b = m.StepsLeft
	goto b
ea:
	if bT == 0 {
		goto f3
	}
	kl = eU - 4
	if kl == 0 {
		goto f4
	}
	km = 1
	kn = int32(uint32(kl)>>2) + km
	bX = bU
	ko = 0
	kp = kn & 2147483646
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if eY&251658240 != 83886080 {
		goto f6
	}
	kq = ko
f7:
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if eZ&251658240 != 83886080 {
		goto f8
	}
	b0 = kq
f9:
	kr = bX + 8
	ks = kp - 2
	if ks != 0 {
		bX = kr
		ko = b0
		kp = ks
		goto f5
	}
	if kn&km == 0 {
		B = b0
		goto f
	}
	kt = kr
	ku = b0
ga:
	b1 = *(*int32)(unsafe.Add(a, uint32(kt)))
	e0 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if e0&251658240 == 83886080 {
		B = ku
		goto f
	}
	vs = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = vs & -4
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = (e0+16777216)&251658240 | e0&-251658241
	B = 1
	goto f
f3:
	eV = bU
	kh = eU
	eW = aW
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(eV)))
	ki = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if ki&1 != 0 {
		bW = eW
		goto aW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if eX&251658240 == 83886080 {
		bW = eW
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = ki & -4
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = (eX+16777216)&251658240 | eX&-251658241
	bW = 1
aW:
	kj = 4
	kk = kh - kj
	if kk != 0 {
		eV = eV + kj
		kh = kk
		eW = bW
		goto gb
	}
	B = bW
	goto f
f4:
	kt = bU
	ku = 0
	goto ga
f6:
	vq = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = vq & -4
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = (eY+16777216)&251658240 | eY&-251658241
	kq = 1
	goto f7
f8:
	vr = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = vr & -4
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = (eZ+16777216)&251658240 | eZ&-251658241
	b0 = 1
	goto f9
ec:
	if bT == 0 {
		goto gc
	}
	fc = b4
	b7 = B
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = *(*int32)(unsafe.Add(a, uint32(fc)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH - -64)))
	if kI == 0 {
		cd = b7
		goto aX
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(kH+60)))
	kJ = kI << 2
	kK = 4
	kL = kJ - kK
	if kL&kK != 0 {
		goto ge
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	fd = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if fd&251658240 != 83886080 {
		goto gf
	}
	kM = b7
gg:
	fe = kM
	kN = b8 + 4
gh:
	if kL == 0 {
		cd = fe
		goto aX
	}
	ca = kN
	kO = fe
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ff = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if ff&251658240 != 83886080 {
		goto gj
	}
	kP = kO
gk:
	cc = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if fg&251658240 != 83886080 {
		goto gl
	}
	fh = kP
gm:
	kQ = ca + 8
	if kQ != b8+kJ {
		ca = kQ
		kO = fh
		goto gi
	}
	cd = fh
aX:
	kR = fc + 4
	if kR != e5 {
		fc = kR
		b7 = cd
		goto gd
	}
	ay = cd
	goto o
gc:
	e6 = b4
	e7 = B
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = *(*int32)(unsafe.Add(a, uint32(e6)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA - -64)))
	if kB != 0 {
		goto gp
	}
	fb = e7
gq:
	kG = e6 + 4
	if kG != e5 {
		e6 = kG
		e7 = fb
		goto gn
	}
	ay = fb
	goto o
gp:
	vt = *(*int32)(unsafe.Add(a, uint32(kA+60)))
	e8 = vt
	kC = kB << 2
	e9 = e7
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)))
	kD = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if kD&1 != 0 {
		b6 = e9
		goto aY
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if fa&251658240 == 83886080 {
		b6 = e9
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = kD & -4
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = (fa+16777216)&251658240 | fa&-251658241
	b6 = 1
aY:
	kE = 4
	kF = kC - kE
	if kF != 0 {
		e8 = e8 + kE
		kC = kF
		e9 = b6
		goto gr
	}
	fb = b6
	goto gq
ge:
	fe = b7
	kN = b8
	goto gh
gf:
	vu = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = vu & -4
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = (fd+16777216)&251658240 | fd&-251658241
	kM = 1
	goto gg
gj:
	vv = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = vv & -4
	*(*int32)(unsafe.Add(a, uint32(cb)+20)) = (ff+16777216)&251658240 | ff&-251658241
	kP = 1
	goto gk
gl:
	vw = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = vw & -4
	*(*int32)(unsafe.Add(a, uint32(cc)+20)) = (fg+16777216)&251658240 | fg&-251658241
	fh = 1
	goto gm
ee:
	vx = *(*int32)(unsafe.Add(a, uint32(kS+60)))
	fk = vx
	kU = kT << 2
	fl = fj
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(fk)))
	kV = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if kV&1 == 0 {
		cf = fl
		goto aZ
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if fm&251658240 == 83886080 {
		cf = fl
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = kV & -4
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = (fm+16777216)&251658240 | fm&-251658241
	cf = 1
aZ:
	kW = 4
	kX = kU - kW
	if kX != 0 {
		fk = fk + kW
		kU = kX
		fl = cf
		goto gs
	}
	fn = cf
	goto ef
fG:
	fp = 0
	k1 = int32(uint32(k0) >> 2)
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	vI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	Fn1585(m, vI+r+fp, az+12)
	a = m.M
	b = m.StepsLeft
	k2 = k1 - 1
	if k2 != 0 {
		fp = fp + 4
		k1 = k2
		goto gt
	}
	goto fH
gu:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	goto gu
fL:
	k7 = aX + 32
	goto fM
fN:
	vS = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+68))
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU+172)))
	if vT != vV {
		goto A
	}
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn3416(m, la, r)
	a = m.M
	b = m.StepsLeft
	goto aU
fQ:
	lb = aY + 32
	goto fR
fS:
	wb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+68))
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd+172)))
	if wc != we {
		goto B
	}
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn3416(m, le, Y)
	a = m.M
	b = m.StepsLeft
	goto q
fV:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = lh + 1 | lf&-256
	goto fW
fX:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	goto C
fY:
	lp = 0 - (int32(uint32(fu)>>2)+1)&7
	fv = ft
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wj = *(*int32)(unsafe.Add(a, uint32(fv)))
	wk = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(wj)+76)), uint32(wk))
	lq = fv + 4
	lr = lp + 1
	if lr != 0 {
		lp = lr
		fv = lq
		goto gv
	}
	ls = lq
	goto fZ
aV:
	lw = 0
	wN = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if wN == lw {
		goto a0
	}
	fw = t + 40
	aA = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if aA == 0 {
		goto a1
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	lx = a0 << 3
	cj = aB + lx
	if a0 == 0 {
		aC = aB
		goto a2
	}
	fx = lw
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = aB + fx
	wO = *(*int32)(unsafe.Add(a, uint32(ly)))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(wO+104))))
	if wP != 1 {
		aC = ly
		goto a2
	}
	lz = fx + 8
	if lx != lz {
		fx = lz
		goto gw
	}
	cm = cj
	cn = aB
	a1 = a0
ac:
	lC = 3
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = a1 - (cn+a1<<(uint(lC)%32)-cm)>>(uint(lC)%32)
	fz = *(*int32)(unsafe.Add(a, uint32(t)+52))
	wU = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if wU != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = 0
	lD = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if lD != 8 {
		goto gx
	}
gy:
	m.StepsLeft = b - 1
	Fn1062(m, fz)
	a = m.M
	b = m.StepsLeft
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(fw)))
	lE = *(*int32)(unsafe.Add(a, uint32(fA+12)))
	if lE != 0 {
		goto gz
	}
	v = fA
gA:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fG = lO << 2
	a5 = a4 + fG
	lP = *(*int32)(unsafe.Add(a, uint32(v)))
	if lO == 0 {
		goto gB
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fH = fG - 4
	lR = 12
	if fH&lR == lR {
		goto gC
	}
	fI = a4
	fJ = lQ
	lS = 0 - (int32(uint32(fH)>>2)+1)&3
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fI)))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+104)))
	if w4 == 0 {
		goto gE
	}
	fK = fJ
gF:
	lV = fI + 4
	lW = lS + 1
	if lW != 0 {
		fI = lV
		fJ = fK
		lS = lW
		goto gD
	}
	lX = lV
	lY = fK
gG:
	if 12 <= uint32(fH) {
		goto gH
	}
gI:
	mc = *(*int32)(unsafe.Add(a, uint32(lP&-1048576)+32))
	ct = a4
	md = fG
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(ct)))
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(me)+104)))
	if xe == 0 {
		goto gK
	}
	mf = 4
	mg = md - mf
	if mg != 0 {
		ct = ct + mf
		md = mg
		goto gJ
	}
	cv = a5
ad:
	xg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	mq = 2
	fT = xg + mp<<(uint(mq)%32)
	mr = fT - cv
	ms = 0
	mt = ms - mr
	if mt < ms {
		goto gL
	}
	mA = mp
gM:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = mA - mr>>(uint(mq)%32)
	al = *(*int32)(unsafe.Add(a, uint32(fw)))
	xi = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if xi != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 0
	if al != 0 {
		goto gN
	}
gO:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 0
a0:
	mG = i & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(mG)+32))
	xy = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if xy != 4 {
		goto a3
	}
	mH = mG - -64
	xz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mH+int32(uint32(i)>>6)&16380-256)))))
	mI = int32(uint32(i) >> 3)
	if int32(uint32(xz)>>(uint(mI)%32))&1 != 0 {
		goto a3
	}
	mJ = 1
	mK = mI&131071 + mJ
	xA = 0
	xB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mH+int32(uint32(mK)>>3)&32764-256)))))
	if int32(uint32(xB)>>(uint(mK)%32))&mJ == xA {
		goto ae
	}
a3:
	mL = 0
	m.StepsLeft = b - 1
	Fn4977(m, 32, 8449391, mL)
	a = m.M
	b = m.StepsLeft
	cy = t + 48
	xC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+4))
	mM = xF + 564
	mN = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if mN&-4 != 108 {
		goto gP
	}
gQ:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if f1 == 0 {
		goto ae
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(f1+12)))
	if m2 == 0 {
		goto ae
	}
	xT = *(*int32)(unsafe.Add(a, uint32(f1+8)))
	f2 = xT
	m3 = m2 << 2
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(a9)+84))
	if m4&-4 != 108 {
		goto gS
	}
gT:
	nj = 4
	nk = m3 - nj
	if nk != 0 {
		f2 = f2 + nj
		m3 = nk
		goto gR
	}
ae:
	if kd&1 != 0 {
		goto gU
	}
gV:
	nZ = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+152)) = uint8(nZ)
	gr = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if gr == nZ {
		goto b
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(gr+12)))
	if n0 == 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(gr+8)))
	n1 = n0 << 2
	gt = n1 - 4
	n2 = 28
	if gt&n2 != n2 {
		goto gW
	}
	n6 = gs
gX:
	if uint32(gt) < 28 {
		goto b
	}
	L = n6
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int32)(unsafe.Add(a, uint32(L)))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(yh)+104)) = uint8(aa)
	yi = *(*int32)(unsafe.Add(a, uint32(L+4)))
	*(*uint8)(unsafe.Add(a, uint32(yi)+104)) = uint8(aa)
	yj = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*uint8)(unsafe.Add(a, uint32(yj)+104)) = uint8(aa)
	yk = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*uint8)(unsafe.Add(a, uint32(yk)+104)) = uint8(aa)
	yl = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*uint8)(unsafe.Add(a, uint32(yl)+104)) = uint8(aa)
	ym = *(*int32)(unsafe.Add(a, uint32(L+20)))
	*(*uint8)(unsafe.Add(a, uint32(ym)+104)) = uint8(aa)
	yn = *(*int32)(unsafe.Add(a, uint32(L+24)))
	*(*uint8)(unsafe.Add(a, uint32(yn)+104)) = uint8(aa)
	yo = *(*int32)(unsafe.Add(a, uint32(L+28)))
	*(*uint8)(unsafe.Add(a, uint32(yo)+104)) = uint8(aa)
	n7 = L + 32
	if n7 != n1+gs {
		L = n7
		goto gY
	}
	goto b
f1:
	lv = aZ & -4
	if lv != 0 {
		t = lv
		goto aV
	}
	goto f2
a2:
	if aC == cj {
		cm = aC
		cn = aB
		a1 = a0
		goto ac
	}
	lA = aC + 8
	if lA == cj {
		cm = aC
		cn = aB
		a1 = a0
		goto ac
	}
	ck = aC
	cl = lA
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(wQ+104))))
	if wR == 1 {
		goto g0
	}
	fy = ck
g1:
	lB = cl + 8
	if lB != cj {
		ck = fy
		cl = lB
		goto gZ
	}
	wS = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	wT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cm = fy
	cn = wT
	a1 = wS
	goto ac
g0:
	Ai = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(ck))) = Ai
	fy = ck + 8
	goto g1
gx:
	m.StepsLeft = b - 1
	Fn1062(m, lD)
	a = m.M
	b = m.StepsLeft
	goto gy
gz:
	lF = *(*int32)(unsafe.Add(a, uint32(fA+8)))
	fB = lF
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if aD == 0 {
		goto a4
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	lG = a2 << 3
	co = aE + lG
	if a2 == 0 {
		aF = aE
		goto a5
	}
	fD = 0
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = aE + fD
	wV = *(*int32)(unsafe.Add(a, uint32(lH)))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(wV+104))))
	if wW != 1 {
		aF = lH
		goto a5
	}
	lI = fD + 8
	if lG != lI {
		fD = lI
		goto g3
	}
	cr = co
	cs = aE
	a3 = a2
af:
	lL = 3
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = a3 - (cs+a3<<(uint(lL)%32)-cr)>>(uint(lL)%32)
	fF = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	w1 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	if w1 != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = 0
	lM = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if lM != 8 {
		goto g4
	}
g5:
	m.StepsLeft = b - 1
	Fn1062(m, fF)
	a = m.M
	b = m.StepsLeft
a4:
	lN = fB + 4
	if lN != lF+lE<<2 {
		fB = lN
		goto g2
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(fw)))
	v = w2
	goto gA
a5:
	if aF == co {
		cr = aF
		cs = aE
		a3 = a2
		goto af
	}
	lJ = aF + 8
	if lJ == co {
		cr = aF
		cs = aE
		a3 = a2
		goto af
	}
	cp = aF
	cq = lJ
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wX = *(*int32)(unsafe.Add(a, uint32(cq)))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(wX+104))))
	if wY == 1 {
		goto g7
	}
	fE = cp
g8:
	lK = cq + 8
	if lK != co {
		cp = fE
		cq = lK
		goto g6
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	w0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cr = fE
	cs = w0
	a3 = wZ
	goto af
g7:
	Aj = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = Aj
	fE = cp + 8
	goto g8
g4:
	m.StepsLeft = b - 1
	Fn1062(m, lM)
	a = m.M
	b = m.StepsLeft
	goto g5
a6:
	if aH == a5 {
		cv = aH
		goto ad
	}
	mi = aH + 4
	if mi == a5 {
		cv = aH
		goto ad
	}
	a6 = aH
	cu = mi
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cu)))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+104)))
	if xf == 0 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = fP
	if J != 0 {
		goto hb
	}
hc:
	fS = a6 + 4
hd:
	mo = cu + 4
	if mo != a5 {
		a6 = fS
		cu = mo
		goto g9
	}
	cv = fS
	goto ad
gB:
	w3 = *(*int32)(unsafe.Add(a, uint32(lP&-1048576)+32))
	aH = a4
	mh = w3
	goto a6
gC:
	lX = a4
	lY = lQ
	goto gG
gE:
	w5 = *(*int32)(unsafe.Add(a, uint32(lT)+96))
	lU = fJ - w5
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = lU
	fK = lU
	goto gF
gH:
	aG = lX
	fL = lY
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+104)))
	if w6 == 0 {
		goto hf
	}
	fM = fL
hg:
	l4 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+104)))
	if w8 == 0 {
		goto hh
	}
	fN = fM
hi:
	l6 = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+104)))
	if xa == 0 {
		goto hj
	}
	fO = fN
hk:
	l8 = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+104)))
	if xc == 0 {
		goto hl
	}
	ma = fO
hm:
	mb = aG + 16
	if mb != a5 {
		aG = mb
		fL = ma
		goto he
	}
	goto gI
hf:
	w7 = *(*int32)(unsafe.Add(a, uint32(lZ)+96))
	l3 = fL - w7
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l3
	fM = l3
	goto hg
hh:
	w9 = *(*int32)(unsafe.Add(a, uint32(l4)+96))
	l5 = fM - w9
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l5
	fN = l5
	goto hi
hj:
	xb = *(*int32)(unsafe.Add(a, uint32(l6)+96))
	l7 = fN - xb
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l7
	fO = l7
	goto hk
hl:
	xd = *(*int32)(unsafe.Add(a, uint32(l8)+96))
	l9 = fO - xd
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l9
	ma = l9
	goto hm
gK:
	m.StepsLeft = b - 1
	Fn4976(m, me, mc)
	a = m.M
	b = m.StepsLeft
	aH = ct
	mh = mc
	goto a6
ha:
	m.StepsLeft = b - 1
	Fn4976(m, fP, mh)
	a = m.M
	b = m.StepsLeft
	fS = a6
	goto hd
hb:
	mj = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if mj != 4 {
		goto hn
	}
ho:
	fQ = J + 8
	m.StepsLeft = b - 1
	Fn2610(m, fQ)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(J)+24))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	if mk != 0 {
		goto hp
	}
hq:
	ml = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	if ml != 0 {
		goto hr
	}
hs:
	mm = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	if mm != 0 {
		goto ht
	}
hu:
	fR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	if fR != 0 {
		goto hv
	}
hw:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto hc
hn:
	m.StepsLeft = b - 1
	Fn1062(m, mj)
	a = m.M
	b = m.StepsLeft
	goto ho
hp:
	m.StepsLeft = b - 1
	Fn2133(m, mk)
	a = m.M
	b = m.StepsLeft
	goto hq
hr:
	m.StepsLeft = b - 1
	Fn2133(m, ml)
	a = m.M
	b = m.StepsLeft
	goto hs
ht:
	m.StepsLeft = b - 1
	Fn2133(m, mm)
	a = m.M
	b = m.StepsLeft
	goto hu
hv:
	mn = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	if mn != 8 {
		goto hx
	}
hy:
	m.StepsLeft = b - 1
	Fn1062(m, fR)
	a = m.M
	b = m.StepsLeft
	goto hw
hx:
	m.StepsLeft = b - 1
	Fn1062(m, mn)
	a = m.M
	b = m.StepsLeft
	goto hy
gL:
	cw = mt + fT
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	if K != 0 {
		goto hA
	}
hB:
	mz = cw + 4
	if uint32(mz) < uint32(fT) {
		cw = mz
		goto hz
	}
	xh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	mA = xh
	goto gM
hA:
	mu = *(*int32)(unsafe.Add(a, uint32(K)+60))
	if mu != 4 {
		goto hC
	}
hD:
	fU = K + 8
	m.StepsLeft = b - 1
	Fn2610(m, fU)
	a = m.M
	b = m.StepsLeft
	mv = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	if mv != 0 {
		goto hE
	}
hF:
	mw = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	if mw != 0 {
		goto hG
	}
hH:
	mx = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	if mx != 0 {
		goto hI
	}
hJ:
	fV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	if fV != 0 {
		goto hK
	}
hL:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto hB
hC:
	m.StepsLeft = b - 1
	Fn1062(m, mu)
	a = m.M
	b = m.StepsLeft
	goto hD
hE:
	m.StepsLeft = b - 1
	Fn2133(m, mv)
	a = m.M
	b = m.StepsLeft
	goto hF
hG:
	m.StepsLeft = b - 1
	Fn2133(m, mw)
	a = m.M
	b = m.StepsLeft
	goto hH
hI:
	m.StepsLeft = b - 1
	Fn2133(m, mx)
	a = m.M
	b = m.StepsLeft
	goto hJ
hK:
	my = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if my != 8 {
		goto hM
	}
hN:
	m.StepsLeft = b - 1
	Fn1062(m, fV)
	a = m.M
	b = m.StepsLeft
	goto hL
hM:
	m.StepsLeft = b - 1
	Fn1062(m, my)
	a = m.M
	b = m.StepsLeft
	goto hN
gN:
	fW = *(*int32)(unsafe.Add(a, uint32(al)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if mB != 0 {
		goto hO
	}
	fX = fW
hP:
	if fX != 4 {
		goto hQ
	}
hR:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto D
	}
	a7 = am & -1048576
	xl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if xl == 0 {
		goto hS
	}
	xm = *(*int32)(unsafe.Add(a, uint32(am-8)))
	mE = xm & -4
hT:
	xn = *(*int32)(unsafe.Add(a, uint32(mE)))
	xo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xn)+8))))
	if xo == 0 {
		goto D
	}
	xp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(am)>>6)&16380-192)))))
	if int32(uint32(xp)>>(uint(int32(uint32(am)>>3))%32))&1 != 0 {
		goto D
	}
	mF = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+16)))
	if xq == 1 {
		goto hU
	}
hV:
	xv = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(am&-4096)+4)))
	xx = *(*int32)(unsafe.Add(a, uint32(xw<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, xv, am, xx)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto gO
hO:
	cx = fW
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	if mC != 0 {
		goto hX
	}
hY:
	mD = cx + 4
	if uint32(mD) < uint32(fW+mB<<2) {
		cx = mD
		goto hW
	}
	xk = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fX = xk
	goto hP
hX:
	m.StepsLeft = b - 1
	xj = Fn4971(m, mC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, xj)
	a = m.M
	b = m.StepsLeft
	goto hY
hQ:
	m.StepsLeft = b - 1
	Fn1062(m, fX)
	a = m.M
	b = m.StepsLeft
	goto hR
hS:
	mE = a7 + 32
	goto hT
hU:
	xr = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+68))
	xt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(xt+172)))
	if xs != xu {
		goto D
	}
	goto hV
gP:
	mO = mN
	cz = mL
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = t + 156 + cz<<2
	D = cy + mO + cz*20
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if mP&28 != 8 {
		goto E
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if fY == 0 {
		goto E
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if mQ == 0 {
		goto E
	}
	xG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	xH = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	fZ = xH + 4
	mR = mQ << 3
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xI = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if xG != xI {
		goto h1
	}
	mU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if mU == D {
		goto a7
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(an)))
	mV = mU
	f0 = 0
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cB = Fn4905(m, mV, xJ, mM, 1)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
h4:
	mW = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if mW != D {
		mV = mW
		f0 = cB
		goto h2
	}
a7:
	m0 = cz + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if uint32(m0) < uint32(int32(uint32(m1-108)>>2)) {
		mO = m1
		cz = m0
		goto hZ
	}
	goto gQ
E:
	mX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if D != mX {
		goto h5
	}
	mZ = mP
h6:
	xR = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+17)) = uint16(xR)
	xS = mZ & 128
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(xS)
	goto a7
h1:
	mS = 8
	mT = mR - mS
	if mT != 0 {
		fZ = fZ + mS
		mR = mT
		goto h0
	}
	goto E
h3:
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = cB
	goto h4
h5:
	a8 = mX
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if xK != 0 {
		goto h8
	}
h9:
	xN = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(cA))) = xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	xP = xO - 1
	*(*uint8)(unsafe.Add(a, uint32(D)+17)) = uint8(xP)
	mY = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if mY != D {
		a8 = mY
		goto h7
	}
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	mZ = xQ
	goto h6
h8:
	xL = *(*int32)(unsafe.Add(a, uint32(an)+4))
	xM = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	m.StepsLeft = b - 1
	Fn4907(m, xL, a8, xM)
	a = m.M
	b = m.StepsLeft
	goto h9
gS:
	m5 = m4
	cC = 0
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = a9 + 108 + cC<<2
	E = a9 + m5 + cC*20
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if m6&28 != 8 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if f3 == 0 {
		goto F
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	if m7 == 0 {
		goto F
	}
	xU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	xV = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	f4 = xV + 4
	m8 = m7 << 3
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xW = *(*int32)(unsafe.Add(a, uint32(f4)))
	if xU != xW {
		goto ic
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if nb == E {
		goto a8
	}
	xX = *(*int32)(unsafe.Add(a, uint32(an)))
	nc = nb
	f5 = 0
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cE = Fn4905(m, nc, xX, mM, 1)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
ig:
	nd = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if nd != E {
		nc = nd
		f5 = cE
		goto id
	}
a8:
	nh = cC + 1
	ni = *(*int32)(unsafe.Add(a, uint32(a9)+84))
	if uint32(nh) < uint32(int32(uint32(ni-108)>>2)) {
		m5 = ni
		cC = nh
		goto ia
	}
	goto gT
F:
	ne = *(*int32)(unsafe.Add(a, uint32(cD)))
	if E != ne {
		goto ih
	}
	ng = m6
ii:
	x5 = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+17)) = uint16(x5)
	x6 = ng & 128
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(x6)
	goto a8
ic:
	m9 = 8
	na = m8 - m9
	if na != 0 {
		f4 = f4 + m9
		m8 = na
		goto ib
	}
	goto F
ie:
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = cE
	goto ig
ih:
	ba = ne
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if xY != 0 {
		goto ik
	}
il:
	x1 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(cD))) = x1
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	x3 = x2 - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+17)) = uint8(x3)
	nf = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if nf != E {
		ba = nf
		goto ij
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	ng = x4
	goto ii
ik:
	xZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.StepsLeft = b - 1
	Fn4907(m, xZ, ba, x0)
	a = m.M
	b = m.StepsLeft
	goto il
gU:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	nm = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if nm == 0 {
		goto i
	}
	f6 = nm << 2
	cG = *(*int32)(unsafe.Add(a, uint32(t)+108))
	if nl != 0 {
		goto im
	}
	if cF == 0 {
		goto i
	}
	gc = cG
	ny = f6
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(gc)))
	nz = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if nz&1 == 0 {
		goto a9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if gd&251658240 == 83886080 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = nz & -4
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = (gd+16777216)&251658240 | gd&-251658241
a9:
	nA = 4
	nB = ny - nA
	if nB != 0 {
		gc = gc + nA
		ny = nB
		goto in
	}
i:
	ge = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if ge == 0 {
		goto r
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ge+12)))
	if nC == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ge+8)))
	gf = cN + nC<<2
	if nl != 0 {
		goto io
	}
	if cF == 0 {
		goto r
	}
	gn = cN
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(gn)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS - -64)))
	if nT != 0 {
		goto iq
	}
ir:
	nY = gn + 4
	if nY != gf {
		gn = nY
		goto ip
	}
r:
	goto gV
im:
	if cF == 0 {
		goto is
	}
	nr = f6 - 4
	if nr == 0 {
		goto it
	}
	ns = 1
	nt = int32(uint32(nr)>>2) + ns
	cI = cG
	nu = nt & 2147483646
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if f9&251658240 != 83886080 {
		goto iv
	}
iw:
	cK = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if ga&251658240 != 83886080 {
		goto ix
	}
iy:
	nv = cI + 8
	nw = nu - 2
	if nw != 0 {
		cI = nv
		nu = nw
		goto iu
	}
	if nt&ns == 0 {
		goto i
	}
	nx = nv
iz:
	cL = *(*int32)(unsafe.Add(a, uint32(nx)))
	gb = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if gb&251658240 == 83886080 {
		goto i
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = x9 & -4
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = (gb+16777216)&251658240 | gb&-251658241
	goto i
is:
	f7 = cG
	nn = f6
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f7)))
	no = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if no&1 != 0 {
		goto ba
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if f8&251658240 == 83886080 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = no & -4
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = (f8+16777216)&251658240 | f8&-251658241
ba:
	np = 4
	nq = nn - np
	if nq != 0 {
		f7 = f7 + np
		nn = nq
		goto iA
	}
	goto i
it:
	nx = cG
	goto iz
iv:
	x7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = x7 & -4
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = (f9+16777216)&251658240 | f9&-251658241
	goto iw
ix:
	x8 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = x8 & -4
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = (ga+16777216)&251658240 | ga&-251658241
	goto iy
io:
	if cF == 0 {
		goto iB
	}
	gj = cN
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nK = *(*int32)(unsafe.Add(a, uint32(gj)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK - -64)))
	if nL == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(nK+60)))
	nM = nL << 2
	nN = 4
	nO = nM - nN
	if nO&nN != 0 {
		goto iD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	gk = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	if gk&251658240 != 83886080 {
		goto iE
	}
iF:
	nP = cP + 4
iG:
	if nO == 0 {
		goto bb
	}
	cR = nP
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if gl&251658240 != 83886080 {
		goto iI
	}
iJ:
	cT = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	gm = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if gm&251658240 != 83886080 {
		goto iK
	}
iL:
	nQ = cR + 8
	if nQ != cP+nM {
		cR = nQ
		goto iH
	}
bb:
	nR = gj + 4
	if nR != gf {
		gj = nR
		goto iC
	}
	goto r
iB:
	gg = cN
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = *(*int32)(unsafe.Add(a, uint32(gg)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD - -64)))
	if nE != 0 {
		goto iN
	}
iO:
	nJ = gg + 4
	if nJ != gf {
		gg = nJ
		goto iM
	}
	goto r
iN:
	ya = *(*int32)(unsafe.Add(a, uint32(nD+60)))
	gh = ya
	nF = nE << 2
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(gh)))
	nG = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if nG&1 != 0 {
		goto bc
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if gi&251658240 == 83886080 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = nG & -4
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = (gi+16777216)&251658240 | gi&-251658241
bc:
	nH = 4
	nI = nF - nH
	if nI != 0 {
		gh = gh + nH
		nF = nI
		goto iP
	}
	goto iO
iD:
	nP = cP
	goto iG
iE:
	yb = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = yb & -4
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = (gk+16777216)&251658240 | gk&-251658241
	goto iF
iI:
	yc = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = yc & -4
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = (gl+16777216)&251658240 | gl&-251658241
	goto iJ
iK:
	yd = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = yd & -4
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = (gm+16777216)&251658240 | gm&-251658241
	goto iL
iq:
	ye = *(*int32)(unsafe.Add(a, uint32(nS+60)))
	gp = ye
	nU = nT << 2
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(gp)))
	nV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if nV&1 == 0 {
		goto bd
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	if gq&251658240 == 83886080 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = nV & -4
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = (gq+16777216)&251658240 | gq&-251658241
bd:
	nW = 4
	nX = nU - nW
	if nX != 0 {
		gp = gp + nW
		nU = nX
		goto iQ
	}
	goto ir
gW:
	n3 = 0 - (int32(uint32(gt)>>2)+1)&7
	gu = gs
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yf = *(*int32)(unsafe.Add(a, uint32(gu)))
	yg = 0
	*(*uint8)(unsafe.Add(a, uint32(yf)+104)) = uint8(yg)
	n4 = gu + 4
	n5 = n3 + 1
	if n5 != 0 {
		n3 = n5
		gu = n4
		goto iR
	}
	n6 = n4
	goto gX
U:
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if zb != 1 {
		goto iS
	}
iT:
	oM = *(*int32)(unsafe.Add(a, uint32(N)+1756))
	if oM == 0 {
		goto j
	}
	gS = *(*int32)(unsafe.Add(a, uint32(N)+1752))
	c8 = gS
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c8)))
	zp = *(*int32)(unsafe.Add(a, uint32(oN)+64))
	if zp != 0 {
		goto iV
	}
	gY = c8 + 4
	if uint32(gY) < uint32(gS) {
		goto j
	}
	if uint32(gY) < uint32(gS+oM<<2) {
		c8 = gY
		goto iU
	}
j:
	zy = *(*int32)(unsafe.Add(a, uint32(cV)))
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+548))
	if zA == 0 {
		w = g
		goto s
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = gM
	if zD != 0 {
		goto iW
	}
	o1 = 78
iX:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = o1
	if zC != 0 {
		goto iY
	}
	o2 = 78
iZ:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = o2
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cW
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 382252089433
	if zB != 0 {
		goto i0
	}
	o3 = 78
i1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o3
	zE = m.G0
	o4 = 32
	V = zE - o4
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = 160
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 0
	gZ = g + o4
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = gZ
	m.StepsLeft = b - 1
	zF = Fn10906(m, V+16, 8534732, g)
	a = m.M
	b = m.StepsLeft
	o5 = 159
	o6 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(o5) <= uint32(o6) {
		goto i2
	}
	o7 = o6
i3:
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(gZ+o7))) = uint8(o8)
	m.G0 = V + 32
	zG = *(*int32)(unsafe.Add(a, uint32(cV)))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	o9 = *(*int32)(unsafe.Add(a, uint32(zH)+552))
	if o9 == o8 {
		w = g
		goto s
	}
	m.StepsLeft = b - 1
	m.T0[o9].(func(*base.Module, int32, int32, int32))(m, 13, 8422987, gZ)
	a = m.M
	b = m.StepsLeft
	w = g
	goto s
ag:
	gM = 89
	goto U
ah:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if gL == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(ob))) = gL
	goto ag
be:
	oA = oz << 2
	c6 = *(*int32)(unsafe.Add(a, uint32(oA+(g+36))))
	if c6 == 0 {
		goto i4
	}
	za = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(oA+ob))) = c6
	gK = za
	goto ah
i5:
	if of&oe == 0 {
		goto i6
	}
	gJ = c3
	oz = gy + 3
	goto be
i7:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(g)+604)))
	if ys == 0 {
		goto i8
	}
	yx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+600)))
	yy = *(*int32)(unsafe.Add(a, uint32(g)+592))
	O = yx + yy
	ao = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ao == 0 {
		goto G
	}
	bc = ao & -1048576
	yz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if yz == 0 {
		goto i9
	}
	yA = *(*int32)(unsafe.Add(a, uint32(ao-8)))
	oi = yA & -4
ja:
	yB = *(*int32)(unsafe.Add(a, uint32(oi)))
	yC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yB)+8))))
	if yC == 0 {
		goto G
	}
	yD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(ao)>>6)&16380-192)))))
	if int32(uint32(yD)>>(uint(int32(uint32(ao)>>3))%32))&1 != 0 {
		goto G
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+16)))
	if yE == 1 {
		goto jb
	}
jc:
	yJ = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(ao&-4096)+4)))
	yL = *(*int32)(unsafe.Add(a, uint32(yK<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, yJ, ao, yL)
	a = m.M
	b = m.StepsLeft
G:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ok
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ap == ok {
		goto H
	}
	bd = ap & -1048576
	yM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if yM != 0 {
		goto jd
	}
	ol = bd + 32
je:
	yO = *(*int32)(unsafe.Add(a, uint32(ol)))
	yP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yO)+8))))
	if yP == 0 {
		goto H
	}
	yQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd+int32(uint32(ap)>>6)&16380-192)))))
	if int32(uint32(yQ)>>(uint(int32(uint32(ap)>>3))%32))&1 != 0 {
		goto H
	}
	om = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(om)+16)))
	if yR == 1 {
		goto jf
	}
jg:
	yW = *(*int32)(unsafe.Add(a, uint32(om)+4))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(ap&-4096)+4)))
	yY = *(*int32)(unsafe.Add(a, uint32(yX<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, yW, ap, yY)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(O)+100))
	on = *(*int32)(unsafe.Add(a, uint32(O)+104))
	if on != 0 {
		goto jh
	}
	gB = gA
ji:
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = 0
	if gB != 4 {
		goto jj
	}
jk:
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+608)))
	if y0 == 0 {
		goto i7
	}
	u = g + 32
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+572)))
	if y1 != 0 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
jm:
	goto eg
i8:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cY == 0 {
		goto ag
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)+552))
	if gv == 0 {
		goto jn
	}
	yt = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = oa
	*(*int32)(unsafe.Add(a, uint32(g)+552)) = oa
	gw = yt
jo:
	ob = cY + 4
	oc = 1
	yu = *(*int32)(unsafe.Add(a, uint32(cY)))
	od = int32(uint32(yu) >> (uint(oc) % 32))
	if od == 0 {
		gJ = gw
		oz = oc
		goto be
	}
	oe = 1
	of = od + oe
	gx = gw
	cZ = cY + 12
	c0 = g + 44
	gy = 0
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0-4)))
	if c1 == 0 {
		goto jq
	}
	yv = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(cZ-4))) = c1
	gz = yv
jr:
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c2 == 0 {
		goto js
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c2
	c3 = yw
jt:
	og = 8
	oh = gy + 2
	if oh != of&-2 {
		gx = c3
		cZ = cZ + og
		c0 = c0 + og
		gy = oh
		goto jp
	}
	goto i5
jn:
	gw = 0
	goto jo
jq:
	gz = gx
	goto jr
js:
	c3 = gz
	goto jt
i9:
	oi = bc + 32
	goto ja
jb:
	yF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+68))
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH+172)))
	if yG != yI {
		goto G
	}
	goto jc
jd:
	yN = *(*int32)(unsafe.Add(a, uint32(ap-8)))
	ol = yN & -4
	goto je
jf:
	yS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+68))
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU+172)))
	if yT != yV {
		goto H
	}
	goto jg
jh:
	c4 = gA
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	if oo != 0 {
		goto jv
	}
jw:
	op = c4 + 4
	if uint32(op) < uint32(gA+on<<2) {
		c4 = op
		goto ju
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(O)+100))
	gB = yZ
	goto ji
jv:
	m.StepsLeft = b - 1
	Fn1062(m, oo)
	a = m.M
	b = m.StepsLeft
	goto jw
jj:
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+100)) = 4
	goto jk
jx:
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+608)))
	if y9 != 0 {
		goto aI
	}
	goto jm
jy:
	m.StepsLeft = b - 1
	Fn10874(m, gF, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	m.StepsLeft = b - 1
	Fn10874(m, gD, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jl:
	oq = *(*int32)(unsafe.Add(a, uint32(u)+556))
	y2 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+568)))
	gC = oq + y2
	*(*uint16)(unsafe.Add(a, uint32(u)+568)) = uint16(gC)
	or = gC & 65535
	if uint32(or) <= 4095 {
		goto jA
	}
	ou = gC
jB:
	if ou&65535 != 4096 {
		goto bf
	}
	ov = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+572)) = uint8(ov)
	gD = *(*int32)(unsafe.Add(a, uint32(u)+548))
	if 3 <= uint32(gD) {
		goto jz
	}
	gE = g + 556 + gD<<3
	ow = *(*int32)(unsafe.Add(a, uint32(gE)))
	y6 = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	if ow != y6 {
		goto jC
	}
	ox = ov
jD:
	*(*int32)(unsafe.Add(a, uint32(gE))) = ox
	oy = 3
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+548))
	if uint32(c5) <= uint32(oy) {
		goto jE
	}
	gF = c5
jF:
	gG = c5
	gH = c5<<3 + u + 524
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gG == gF {
		goto jy
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if y8 == 0 {
		goto jH
	}
jI:
	m.StepsLeft = b - 1
	Fn2511(m, u)
	a = m.M
	b = m.StepsLeft
bf:
	goto jx
jA:
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+564)))
	if or != y3 {
		goto bf
	}
	os = int32(*(*uint16)(unsafe.Add(a, uint32(u)+566)))
	ot = oq + os
	*(*uint16)(unsafe.Add(a, uint32(u)+568)) = uint16(ot)
	y4 = *(*int32)(unsafe.Add(a, uint32(u)+560))
	y5 = *(*int32)(unsafe.Add(a, uint32(os+y4)))
	*(*int32)(unsafe.Add(a, uint32(u)+564)) = y5
	ou = ot
	goto jB
jC:
	y7 = *(*int32)(unsafe.Add(a, uint32(ow)+8))
	ox = y7
	goto jD
jE:
	gF = oy
	goto jF
jH:
	gI = gG + 1
	*(*int32)(unsafe.Add(a, uint32(u)+548)) = gI
	if gI != 3 {
		gG = gI
		gH = gH + 8
		goto jG
	}
	goto jI
i6:
	gK = c3
	goto ah
i4:
	gK = gJ
	goto ah
iS:
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	o = g + 616
	zc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	zd = *(*int32)(unsafe.Add(a, uint32(o)+36))
	gN = zc + zd
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = gN
	ze = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if uint32(ze) < uint32(gN) {
		goto jJ
	}
jK:
	zf = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if zf != 0 {
		goto jL
	}
jM:
	zh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if zh != 0 {
		goto jN
	}
jO:
	zj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = zj
	if oH != 0 {
		goto jP
	}
jQ:
	zk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = zk
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	c7 = g + 624
	zl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if zl != 0 {
		goto jR
	}
jS:
	zn = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = zn
	if oL != 0 {
		goto jT
	}
jU:
	zo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = zo
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = gR
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = gR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = gR
	goto iT
jJ:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = gN
	goto jK
jL:
	oB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	if gO != 0 {
		goto jV
	}
	oD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = oB
	if oD == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn2133(m, oD)
	a = m.M
	b = m.StepsLeft
ai:
	zg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = zg
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	goto jM
jV:
	oC = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = oB
	if oC == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn2133(m, oC)
	a = m.M
	b = m.StepsLeft
	goto ai
jN:
	oE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	gP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = 0
	if gP != 0 {
		goto jW
	}
	oG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = oE
	if oG == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn2133(m, oG)
	a = m.M
	b = m.StepsLeft
aj:
	zi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = zi
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = 0
	goto jO
jW:
	oF = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = oE
	if oF == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn2133(m, oF)
	a = m.M
	b = m.StepsLeft
	goto aj
jP:
	m.StepsLeft = b - 1
	Fn2133(m, oH)
	a = m.M
	b = m.StepsLeft
	goto jQ
jR:
	oI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = 0
	if gQ != 0 {
		goto jX
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = oI
	if oK == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn2133(m, oK)
	a = m.M
	b = m.StepsLeft
ak:
	zm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = zm
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = 0
	goto jS
jX:
	oJ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = oI
	if oJ == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn2133(m, oJ)
	a = m.M
	b = m.StepsLeft
	goto ak
jT:
	m.StepsLeft = b - 1
	Fn2133(m, oL)
	a = m.M
	b = m.StepsLeft
	goto jU
iV:
	c9 = oN
	oO = c8
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zq = *(*int32)(unsafe.Add(a, uint32(c9)+60))
	gT = zq
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(gT)))
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+648)))
	if zr == 0 {
		goto j0
	}
j1:
	gU = gT + 4
	oY = *(*int32)(unsafe.Add(a, uint32(c9)+60))
	if uint32(oY) <= uint32(gU) {
		goto j2
	}
j3:
	gV = oO + 4
	gW = *(*int32)(unsafe.Add(a, uint32(N)+1752))
	if uint32(gV) < uint32(gW) {
		goto j
	}
	zw = *(*int32)(unsafe.Add(a, uint32(N)+1756))
	oZ = gW + zw<<2
	if uint32(oZ) <= uint32(gV) {
		goto j
	}
	da = gV
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(da)))
	zx = *(*int32)(unsafe.Add(a, uint32(o0)+64))
	if zx != 0 {
		c9 = o0
		oO = da
		goto jY
	}
	gX = da + 4
	if uint32(gX) < uint32(gW) {
		goto j
	}
	if uint32(gX) < uint32(oZ) {
		da = gX
		goto j4
	}
	goto j
j0:
	oP = *(*int32)(unsafe.Add(a, uint32(U)+624))
	if oP != 0 {
		goto j5
	}
	oW = 0
j6:
	*(*int64)(unsafe.Add(a, uint32(U)+628)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, oW)
	a = m.M
	b = m.StepsLeft
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(U)+632)) = oX
	*(*int32)(unsafe.Add(a, uint32(U)+624)) = oX
	Ak = *(*int64)(unsafe.Add(a, uint32(U)+616))
	*(*int64)(unsafe.Add(a, uint32(U)+616)) = Ak&-256 + 286
	goto j1
j5:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(U)+616)))
	oQ = int32(1) << (uint(32-zs) % 32)
	oR = oQ
	be = oP
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zt = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(zt) < 2 {
		goto bg
	}
	oS = be + oQ<<2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = 0
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU
	if oT == oU {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn1062(m, oT)
	a = m.M
	b = m.StepsLeft
bg:
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	oV = oR - 1
	if oV != 0 {
		oR = oV
		be = be + 4
		goto j7
	}
	zu = *(*int32)(unsafe.Add(a, uint32(U)+624))
	oW = zu
	goto j6
j2:
	zv = *(*int32)(unsafe.Add(a, uint32(c9)+64))
	if uint32(gU) < uint32(oY+zv<<2) {
		gT = gU
		goto jZ
	}
	goto j3
iW:
	o1 = 89
	goto iX
iY:
	o2 = 89
	goto iZ
i0:
	o3 = 89
	goto i1
i2:
	o7 = o5
	goto i3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = pa
	pc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = pb
	if pc != 0 {
		goto j8
	}
	pd = pb
j9:
	if pd == 0 {
		goto ka
	}
kb:
	zL = *(*int32)(unsafe.Add(a, uint32(k)+36))
	zM = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = zL + (bg - zM)
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bg)
	a = m.M
	b = m.StepsLeft
	zN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if zN != 0 {
		goto an
	}
	goto b8
j8:
	m.StepsLeft = b - 1
	Fn2133(m, pc)
	a = m.M
	b = m.StepsLeft
	zK = *(*int32)(unsafe.Add(a, uint32(k)))
	pd = zK
	goto j9
ka:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto kb
b9:
	bh = w + 624
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = pe
	pg = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = pf
	if pg != 0 {
		goto kd
	}
	ph = pf
ke:
	if ph == 0 {
		goto kf
	}
kg:
	zQ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	zR = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = zQ + (bi - zR)
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bi)
	a = m.M
	b = m.StepsLeft
	zS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if zS != 0 {
		goto kc
	}
	goto ca
kd:
	m.StepsLeft = b - 1
	Fn2133(m, pg)
	a = m.M
	b = m.StepsLeft
	zP = *(*int32)(unsafe.Add(a, uint32(bh)))
	ph = zP
	goto ke
kf:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto kg
cb:
	bj = w + 632
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = pi
	pk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = pj
	if pk != 0 {
		goto ki
	}
	pl = pj
kj:
	if pl == 0 {
		goto kk
	}
kl:
	zV = *(*int32)(unsafe.Add(a, uint32(k)+36))
	zW = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = zV + (bk - zW)
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bk)
	a = m.M
	b = m.StepsLeft
	zX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if zX != 0 {
		goto kh
	}
	goto cc
ki:
	m.StepsLeft = b - 1
	Fn2133(m, pk)
	a = m.M
	b = m.StepsLeft
	zU = *(*int32)(unsafe.Add(a, uint32(bj)))
	pl = zU
	goto kj
kk:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	goto kl
cd:
	if aq != 0 {
		goto km
	}
kn:
	goto ce
km:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aq + 16
	pm = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	if pm != 0 {
		goto ko
	}
kp:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto kn
ko:
	m.StepsLeft = b - 1
	Fn2133(m, pm)
	a = m.M
	b = m.StepsLeft
	goto kp
cf:
	if ar != 0 {
		goto kq
	}
kr:
	goto cg
kq:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ar + 16
	pn = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	if pn != 0 {
		goto ks
	}
kt:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto kr
ks:
	m.StepsLeft = b - 1
	Fn2133(m, pn)
	a = m.M
	b = m.StepsLeft
	goto kt
ch:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = as + 16
	pp = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	if pp != 0 {
		goto ku
	}
kv:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto ci
ku:
	m.StepsLeft = b - 1
	Fn2133(m, pp)
	a = m.M
	b = m.StepsLeft
	goto kv
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var xh, c, o, bU, k5, xi, k6, ea, bg, k7, D, eb, bh, bi, bj, q int32
	var bk, au, ec, k8, k9, la, a4, ed, ee, lb, ef, xj, lc, ld, le, eg int32
	var lf, lg, a5, xk, lh, li, lj, xl, lk, ll, xm, lm, ln, xn, lo, lp int32
	var lq, xo, lr, ls, eh, ei, lt, lu, lv, lw, lx, ly, lz, lA, bl, lB int32
	var lC, lD, lE, ej, lF, lG, lH, bV, bW, lI, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, lR, lS, bX, bY, lT, lU, lV, lW, ek, lX, el, lY, lZ, xp int32
	var bZ, l3, xq, xr, em, l4, xs, en, xt, l5, xu, l6, xv, xw, xx, xy int32
	var xz, xA, xB, y, l7, b0, xC, xD, b1, eo, ep, eq, xE, xF, er, aH int32
	var xG, es, et, xH, l8, xI, xJ, xK, xL, a6, l9, ma, xM, xN, xO, eu int32
	var mb, xP, ev, xQ, mc, xR, md, xS, xT, xU, xV, xW, xX, xY, me, xZ int32
	var mf, x0, b2, x1, x2, b3, ew, ex, ey, x3, x4, ez, n, x5, mg, eA int32
	var b4, x6, x7, b5, eB, eC, eD, x8, x9, eE, I, b6, ya, yb, b7, eF int32
	var eG, eH, yc, yd, eI, mh, eJ, mi, eK, ye, mj, mk, yf, eL, yg, yh int32
	var yi, b8, yj, yk, b9, eM, eN, eO, yl, ym, eP, z, ml, mm, O, mn int32
	var mo, ah, mp, mq, mr, eQ, ca, aI, yn, yo, ms, yp, mt, yq, yr, mu int32
	var ys, yt, yu, eR, mv, yv, mw, yw, mx, yx, my, yy, yz, yA, yB, mz int32
	var P, mA, mB, ai, mC, mD, mE, eS, cb, aJ, yC, yD, mF, yE, mG, yF int32
	var yG, mH, yH, yI, yJ, eT, mI, yK, mJ, yL, mK, yM, mL, yN, yO, yP int32
	var yQ, cc, yR, yS, cd, eU, eV, eW, yT, yU, eX, e, yV, eY, eZ, yW int32
	var mM, ce, e0, mN, yX, yY, mO, cf, bm, e1, e2, mP, yZ, mQ, e3, mR int32
	var y0, mS, mT, e4, e5, mU, y1, y2, e6, mV, mW, mX, cg, e7, mY, y3 int32
	var mZ, m0, e8, e9, m1, y4, y5, fa, y6, y7, fb, m2, y8, bn, y9, m3 int32
	var za, m4, zb, zc, zd, fc, m5, ze, m6, fd, m7, zf, m8, zg, av, ch int32
	var m9, fe, na, nb, zh, zi, ff, zj, zk, zl, zm, nc, zn, zo, aw, ci int32
	var nd, fg, ne, nf, zp, zq, fh, zr, zs, ng, zt, zu, aK, zv, zw, cj int32
	var zx, zy, ck, fi, fj, fk, zz, zA, fl, A, nh, ni, Q, nj, nk, aj int32
	var nl, nm, nn, fm, cl, aL, zB, zC, no, zD, np, zE, zF, nq, zG, zH int32
	var zI, fn, nr, zJ, ns, zK, nt, zL, nu, zM, zN, zO, zP, zQ, zR, zS int32
	var zT, cm, zU, zV, cn, fo, fp, fq, zW, zX, fr, B, zY, fs, nv, R int32
	var nw, nx, ak, ny, nz, nA, ft, co, aM, zZ, z0, nB, z1, nC, z2, z3 int32
	var nD, z4, z5, z6, fu, nE, z7, nF, z8, nG, z9, nH, Aa, Ab, Ac, Ad int32
	var Ae, cp, Af, Ag, cq, fv, fw, fx, Ah, Ai, fy, g, nI, cr, Aj, Ak int32
	var cs, fz, fA, fB, Al, Am, fC, a7, An, fD, fE, Ao, nJ, nK, nL, nM int32
	var nN, nO, S, T, U, Ap, nP, nQ, fF, Aq, al, fG, am, nR, Ar, aN int32
	var nS, aO, bo, fH, nT, fI, fJ, nU, nV, nW, fK, nX, nY, nZ, fL, ct int32
	var n0, n1, n2, n3, cu, As, n4, fM, At, n5, fN, n6, fO, n7, Au, n8 int32
	var aP, bp, fP, n9, fQ, fR, oa, ob, oc, fS, od, oe, of, fT, cv, og int32
	var oh, oi, oj, cw, Av, ok, fU, Aw, ol, fV, om, fW, on, Ax, oo, aQ int32
	var bq, fX, op, fY, fZ, oq, or, os, f0, ot, ou, ov, f1, cx, ow, ox int32
	var oy, oz, cy, Ay, oA, f2, Az, oB, f3, oC, f4, oD, AA, aR, oE, aS int32
	var br, f5, oF, f6, f7, oG, oH, oI, f8, oJ, oK, oL, f9, cz, oM, oN int32
	var oO, oP, cA, AB, oQ, ga, AC, oR, gb, oS, gc, oT, AD, oU, aT, bs int32
	var gd, oV, ge, gf, oW, oX, oY, gg, oZ, o0, o1, gh, cB, o2, o3, o4 int32
	var o5, cC, AE, o6, gi, AF, o7, AG, AH, AI, gj, o8, AJ, o9, AK, pa int32
	var AL, pb, AM, AN, cD, pc, gk, AO, aU, pd, J, AP, gl, pe, AQ, pf int32
	var gm, pg, AR, AS, ph, pi, gn, gp, pj, AT, AU, gq, pk, AV, gr, gs int32
	var AW, AX, cE, AY, AZ, cF, gt, gu, gv, A0, A1, gw, pl, A2, cG, A3 int32
	var A4, cH, gx, gy, gz, A5, A6, gA, pm, bt, pn, V, po, pp, an, pq int32
	var pr, ps, gB, cI, aV, A7, A8, pt, A9, pu, Ba, Bb, pv, Bc, Bd, Be int32
	var gC, pw, Bf, px, Bg, py, Bh, pz, Bi, Bj, Bk, Bl, aa, gD, pA, Bm int32
	var Bn, pB, pC, gE, gF, pD, Bo, Bp, gG, gH, a8, gI, Bq, aW, pE, K int32
	var Br, gJ, pF, Bs, pG, gK, pH, Bt, Bu, pI, pJ, gL, gM, pK, Bv, Bw int32
	var gN, pL, Bx, k, By, Bz, gO, pM, BA, pN, BB, pO, BC, pP, BD, BE int32
	var pQ, BF, pR, pS, cJ, BG, BH, cK, gP, gQ, gR, BI, BJ, gS, a9, BK int32
	var gT, gU, BL, pT, cL, pU, BM, pV, gV, bu, pW, E, gW, bv, bw, bx int32
	var r, by, ax, gX, pX, pY, pZ, ba, gY, gZ, p0, g0, BN, p1, p2, p3 int32
	var g1, p4, p5, bb, BO, p6, p7, p8, BP, p9, qa, BQ, qb, qc, BR, qd int32
	var qe, qf, BS, qg, qh, g2, g3, qi, qj, qk, ql, qm, qn, qo, qp, bz int32
	var qq, qr, qs, qt, g4, qu, qv, qw, cM, cN, qx, qy, qz, qA, qB, qC int32
	var qD, qE, qF, qG, qH, cO, cP, qI, qJ, qK, qL, g5, qM, g6, qN, qO int32
	var BT, cQ, qP, BU, qQ, g7, BV, qR, qS, qT, qU, qV, qW, qX, g8, qY int32
	var g9, qZ, q0, q1, ha, hb, q2, cR, q3, q4, q5, q6, q7, q8, q9, ra int32
	var rb, rc, BW, p, BX, cS, rd, BY, re, hc, bA, rf, F, hd, bB, bC int32
	var bD, s, bE, ay, he, rg, rh, ri, bc, hf, hg, rj, hh, BZ, rk, rl int32
	var rm, hi, rn, ro, bd, B0, rp, rq, rr, B1, rs, rt, B2, ru, rv, B3 int32
	var rw, rx, ry, B4, rz, rA, hj, hk, rB, rC, rD, rE, rF, rG, rH, rI int32
	var bF, rJ, rK, rL, rM, hl, rN, rO, rP, cT, cU, rQ, rR, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, cV, cW, r1, r2, r3, r4, hm, r5, hn, r6 int32
	var r7, B5, cX, r8, B6, B7, W, G, B8, r9, aX, cY, B9, Ca, cZ, ho int32
	var hp, hq, Cb, Cc, hr, h, Cd, hs, ht, Ce, sa, hu, sb, Cf, Cg, sc int32
	var sd, hv, hw, se, Ch, Ci, hx, c0, Cj, Ck, c1, hy, hz, hA, Cl, Cm int32
	var hB, j, c2, Cn, Co, c3, hC, hD, hE, Cp, Cq, hF, sf, c4, Cr, Cs int32
	var c5, hG, hH, hI, Ct, Cu, hJ, ao, c6, Cv, sg, Cw, sh, si, hK, hL int32
	var sj, Cx, Cy, hM, Cz, sk, hN, sl, CA, sm, hO, CB, sn, hP, so, sp int32
	var sq, bG, c7, CC, CD, c8, hQ, hR, hS, CE, CF, hT, hU, sr, ss, CG int32
	var st, su, CH, hV, c9, CI, CJ, da, hW, hX, hY, CK, CL, hZ, ap, db int32
	var CM, sv, CN, sw, sx, h0, h1, sy, CO, CP, h2, CQ, sz, h3, sA, CR int32
	var sB, h4, CS, sC, h5, sD, sE, sF, bH, dc, CT, CU, dd, h6, h7, h8 int32
	var CV, CW, h9, ia, sG, sH, CX, sI, sJ, CY, ib, de, CZ, C0, df, ic int32
	var id, ie, C1, C2, ig, t, C3, sK, C4, az, ih, C5, C6, aA, ii, C7 int32
	var sL, X, sM, sN, aq, sO, sP, sQ, ij, dg, aY, C8, C9, sR, Da, sS int32
	var Db, Dc, sT, Dd, De, Df, ik, sU, Dg, sV, Dh, sW, Di, sX, Dj, Dk int32
	var Dl, Dm, ab, il, sY, Dn, Do, sZ, s0, im, in, s1, Dp, Dq, io, ip int32
	var s2, dh, s3, f, di, s4, Dr, s5, iq, bI, s6, H, ir, bJ, bK, bL int32
	var u, bM, aB, is, s7, s8, s9, be, it, iu, ta, iv, Ds, tb, tc, td int32
	var iw, te, tf, bf, Dt, tg, th, ti, Du, tj, tk, Dv, tl, tm, Dw, tn int32
	var to, tp, Dx, tq, tr, ix, iy, ts, tt, tu, tv, tw, tx, ty, tz, bN int32
	var tA, tB, tC, tD, iz, tE, tF, tG, dj, dk, tH, tI, tJ, tK, tL, tM int32
	var tN, tO, tP, tQ, tR, dl, dm, tS, tT, tU, tV, iA, tW, iB, tX, tY int32
	var Dy, dn, tZ, t0, Dz, DA, C, iC, DB, l, do, DC, DD, dp, iD, iE int32
	var iF, DE, DF, iG, d, dq, DG, DH, dr, iH, iI, iJ, DI, DJ, iK, t1 int32
	var iL, DK, ds, DL, DM, dt, iM, iN, iO, DN, DO, iP, iQ, iR, t2, t3 int32
	var iS, iT, bO, du, DP, DQ, dv, iU, iV, iW, DR, DS, iX, iY, t4, t5 int32
	var DT, t6, t7, DU, DV, DW, dw, DX, DY, dx, iZ, i0, i1, DZ, D0, i2 int32
	var bP, i3, t8, t9, ua, bQ, dy, D1, D2, dz, i4, i5, i6, D3, D4, i7 int32
	var i8, ub, uc, D5, ud, ue, D6, i9, dA, D7, D8, dB, ja, jb, jc, D9 int32
	var Ea, jd, i, Eb, je, jf, Ec, uf, jg, ug, Ed, Ee, uh, ui, jh, ji int32
	var uj, Ef, Eg, jj, dC, Eh, Ei, dD, jk, jl, jm, Ej, Ek, jn, ac, dE int32
	var El, uk, Em, ul, um, jo, jp, un, En, Eo, jq, Ep, uo, jr, up, Eq int32
	var uq, js, Er, ur, jt, us, Es, ut, uu, uv, bR, dF, Et, Eu, dG, ju int32
	var jv, jw, Ev, Ew, jx, jy, uw, ux, Ex, uy, Ey, uz, dH, Ez, EA, dI int32
	var jz, jA, jB, EB, EC, jC, ar, dJ, ED, uA, EE, uB, uC, jD, jE, uD int32
	var EF, EG, jF, EH, uE, jG, uF, EI, uG, jH, EJ, uH, jI, uI, uJ, uK int32
	var bS, dK, EK, EL, dL, jJ, jK, jL, EM, EN, jM, jN, uL, uM, EO, uN int32
	var uO, EP, jO, dM, EQ, ER, dN, jP, jQ, jR, ES, ET, jS, v, EU, uP int32
	var EV, aC, jT, EW, EX, aD, jU, EY, EZ, aE, jV, E0, uQ, Y, uR, uS int32
	var as, uT, uU, uV, jW, dO, aZ, E1, E2, uW, E3, uX, E4, E5, uY, E6 int32
	var E7, E8, jX, uZ, E9, u0, Fa, u1, Fb, u2, Fc, Fd, Fe, Ff, ad, jY int32
	var u3, Fg, Fh, u4, u5, jZ, j0, u6, Fi, Fj, j1, j2, u7, u8, j3, Fk int32
	var a0, u9, L, Fl, j4, va, Fm, vb, j5, vc, Fn, Fo, vd, ve, j6, j7 int32
	var vf, Fp, Fq, j8, vg, Fr, dP, Fs, Ft, j9, vh, Fu, vi, Fv, vj, Fw int32
	var vk, Fx, Fy, vl, dQ, Fz, FA, dR, ka, kb, kc, FB, FC, kd, w, FD int32
	var ke, kf, FE, vm, kg, vn, FF, FG, vo, vp, kh, ki, vq, FH, FI, kj int32
	var FJ, FK, kk, vr, FL, kl, vs, vt, FM, FN, FO, FP, FQ, FR, FS, vu int32
	var dS, FT, vv, vw, dT, FU, vx, bT, vy, FV, FW, km, vz, vA, FX, FY int32
	var FZ, F0, F1, F2, F3, F4, vB, F5, kn, vC, dU, F6, vD, vE, vF, dV int32
	var F7, vG, dW, vH, F8, F9, ko, vI, vJ, Ga, Gb, Gc, Gd, Ge, Gf, Gg int32
	var Gh, Gi, kp, vK, vL, Gj, Gk, Gl, Gm, Gn, Go, Gp, vM, ae, kq, vN int32
	var Gq, Gr, vO, vP, kr, ks, vQ, Gs, Gt, kt, ku, vR, kv, Gu, a1, vS int32
	var N, Gv, kw, vT, Gw, vU, kx, vV, Gx, Gy, vW, vX, ky, kz, vY, Gz int32
	var GA, kA, vZ, GB, dX, GC, GD, kB, v0, GE, v1, GF, v2, GG, v3, GH int32
	var GI, v4, dY, GJ, GK, dZ, kC, kD, kE, GL, GM, kF, x, GN, kG, kH int32
	var GO, v5, kI, v6, GP, GQ, v7, v8, kJ, kK, v9, GR, GS, kL, GT, wa int32
	var GU, kM, wb, d0, GV, wc, wd, we, d1, GW, wf, d2, wg, GX, GY, kN int32
	var wh, wi, GZ, G1, G2, G3, G4, G5, G6, G7, G8, kO, wj, wk, G9, Ha int32
	var Hb, Hc, Hd, He, Hf, wl, Hg, kP, wm, Hh, kQ, wn, wo, Hi, Hj, Hk int32
	var Hl, Hm, Hn, Ho, wp, d3, Hp, wq, wr, d4, Hq, ws, d5, wt, Hr, Hs int32
	var kR, wu, wv, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, ww, af, kS, wx, HB int32
	var HC, wy, wz, kT, kU, wA, HD, HE, kV, kW, HF, wB, HG, HH, HI, wC int32
	var Z, wD, wE, at, wF, wG, wH, kX, d6, a2, HJ, HK, wI, HL, wJ, HM int32
	var HN, wK, HO, HP, HQ, kY, wL, HR, wM, HS, wN, HT, wO, HU, HV, HW int32
	var HX, d7, wP, wQ, wR, wS, ag, HY, aF, kZ, HZ, wT, H0, d8, H1, H2 int32
	var aG, k0, H3 int32
	var wU, k1, wV, H4, H5, H6, H7, H8, wW, H9, Ia, Ib, Ic, Id, Ie, wX int64
	var d9, a3, wY, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir int64
	var Is, wZ, k2, w0, It, Iu, Iv, Iw, Ix, w1, Iy, Iz, IA, IB, IC, ID int64
	var w2, k3, w3, IE, IF, IG, IH, II, w4, IJ, IK, IL, IM, IN, IO, w5 int64
	var w6, w7, w8, w9, k4, xa, IP, IQ, IR, IS, IT, xb, IU, IV, IW, IX int64
	var IY, IZ, xc, xd, xe, xf, xg, I0, I1, I2, I3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xu, xw, xB, xR, xT, xY, yx, yz, yM, yO, za, zc, zi, zk, zq, zs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zL, zN, z9, Ab, AL, Bh, Bj, BC, Di, Dk, Fb, Fd, Fw, FQ, F1, Ge
	_, _, _, _, _, _, _, _ = Gn, GG, G4, Hd, Hm, Hx, HT, HV
	xh = m.G0
	c = xh - 400
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto br
	}
bs:
	xq = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if xq == 1 {
		goto bt
	}
bu:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l7 == 0 {
		goto bv
	}
	a6 = l7
bw:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ma = 0
	if base.B2i32(l9&144 == ma)|base.B2i32(l9&1 == ma) != 0 {
		goto l
	}
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if xM&4 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4080(m, a6, y)
	a = m.M
	b = m.StepsLeft
	xN = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if xN != 1 {
		goto l
	}
	xO = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	eu = *(*int32)(unsafe.Add(a, uint32(xO)+16))
	mb = 0
	xP = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(xP)+20))
	xQ = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if mb < xQ {
		goto bx
	}
by:
	m.StepsLeft = b - 1
	xT = Fn3887(m, ev, 8628997, 22)
	a = m.M
	b = m.StepsLeft
	xU = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+12))
	xW = *(*int32)(unsafe.Add(a, uint32(l0)))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+8))
	m.StepsLeft = b - 1
	xY = m.T0[xX].(func(*base.Module, int32, int32, int32) int32)(m, l0, xV, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, ev)
	a = m.M
	b = m.StepsLeft
l:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if me&144 == 0 {
		goto F
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if xZ != 0 {
		goto F
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if mf&2 == 0 {
		goto bz
	}
F:
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	x1 = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if uint32(x1) <= 51 {
		goto bA
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ex = (0-ew)&7 + ew
	ey = ex + 52
	x3 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if base.B2i32(uint32(x3) < uint32(ey))|base.B2i32(uint32(ey) < uint32(ew)) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ey
	if ex != 0 {
		n = ex
		goto bB
	}
G:
	m.StepsLeft = b - 1
	x4 = Fn2611(m, b2, 52)
	a = m.M
	b = m.StepsLeft
	ez = x4
bC:
	if ez == 0 {
		goto b
	}
	n = ez
bB:
	x5 = x0 & 1
	mg = 0
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = mg
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(me)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eA
	*(*int32)(unsafe.Add(a, uint32(n)+17)) = mg
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25407456
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)))
	x6 = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	if uint32(x6) <= 11 {
		goto bD
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b5 == 0 {
		goto H
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eC = (0-eB)&7 + eB
	eD = eC + 12
	x8 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if base.B2i32(uint32(x8) < uint32(eD))|base.B2i32(uint32(eD) < uint32(eB)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = eD
	if eC != 0 {
		I = eC
		goto bE
	}
H:
	m.StepsLeft = b - 1
	x9 = Fn2611(m, b4, 12)
	a = m.M
	b = m.StepsLeft
	eE = x9
bF:
	if eE == 0 {
		goto bG
	}
	I = eE
bE:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967296
	b6 = *(*int32)(unsafe.Add(a, uint32(eA)))
	ya = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	if uint32(ya) <= 11 {
		goto bH
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eG = (0-eF)&7 + eF
	eH = eG + 12
	yc = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if base.B2i32(uint32(yc) < uint32(eH))|base.B2i32(uint32(eH) < uint32(eF)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = eH
	if eG != 0 {
		mh = eG
		goto bI
	}
I:
	m.StepsLeft = b - 1
	yd = Fn2611(m, b6, 12)
	a = m.M
	b = m.StepsLeft
	eI = yd
bJ:
	if eI == 0 {
		goto bK
	}
	mh = eI
bI:
	*(*int32)(unsafe.Add(a, uint32(I))) = mh
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(x5)
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = I
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if eJ < mi {
		goto bL
	}
	eK = 1
	ye = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	Fn3979(m, I, mi<<(uint(eK)%32)|eK, ye)
	a = m.M
	b = m.StepsLeft
	mj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = mj + eK
	mk = mj
bM:
	yf = *(*int32)(unsafe.Add(a, uint32(I)))
	eL = yf + mk*12
	*(*int32)(unsafe.Add(a, uint32(eL))) = -1
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = 1
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if yg != 1 {
		goto J
	}
	m.StepsLeft = b - 1
	yh = Fn4023(m, n, l1)
	a = m.M
	b = m.StepsLeft
	if yh != 0 {
		goto J
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	yj = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	if uint32(yj) <= 43 {
		goto bN
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	eN = (0-eM)&7 + eM
	eO = eN + 44
	yl = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if base.B2i32(uint32(yl) < uint32(eO))|base.B2i32(uint32(eO) < uint32(eM)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = eO
	if eN != 0 {
		z = eN
		goto bO
	}
K:
	m.StepsLeft = b - 1
	ym = Fn2611(m, b8, 44)
	a = m.M
	b = m.StepsLeft
	eP = ym
bP:
	if eP == 0 {
		goto b
	}
	z = eP
bO:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ml
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(yi)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = 25407368
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if mm == ml {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(mm)))
	if O == 0 {
		goto m
	}
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if mn == 0 {
		goto bQ
	}
	ah = mn
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if uint32(z) < uint32(mp) {
		goto bR
	}
	if uint32(z) <= uint32(mp) {
		goto M
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if mr != 0 {
		ah = mr
		goto L
	}
	eQ = ah
	ca = ah + 4
N:
	m.StepsLeft = b - 1
	aI = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bU < 2 {
		goto n
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(o)))
	xi = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	k6 = xi
	ea = k5 + 8
	bg = 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wU = *(*int64)(unsafe.Add(a, uint32(ea)))
	if uint32(k6+1) < uint32(base.I32_wrap_i64(wU)) {
		goto bU
	}
	if bg == bU {
		goto n
	}
	D = bg
	eb = bg
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	k1 = *(*int64)(unsafe.Add(a, uint32(bh+eb<<3)))
	bi = base.I32_wrap_i64(int64(uint64(k1) >> 32))
	bj = base.I32_wrap_i64(k1)
	q = D
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = q << 3
	au = q
	ec = bh - 8 + bk
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = 0
	if au <= k8 {
		a4 = k8
		goto bY
	}
	wV = *(*int64)(unsafe.Add(a, uint32(ec)))
	if uint32(bi+1) < uint32(base.I32_wrap_i64(wV)) {
		goto bZ
	}
	k9 = 1
	la = au - k9
	if uint32(bj) <= uint32(base.I32_wrap_i64(int64(uint64(wV)>>32))+k9) {
		au = la
		ec = ec - 8
		goto bX
	}
	a4 = la + 1
bY:
	if q == a4 {
		goto b0
	}
	ls = a4 << 3
	eh = bh + ls
	ei = a4 + 1
	if q == ei {
		goto b1
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bk+bh-4)))
	if uint32(bi) < uint32(lx) {
		goto b2
	}
	ly = bi
b3:
	lz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if uint32(bj) < uint32(lz) {
		goto b4
	}
	lA = lz
b5:
	if D <= q {
		goto g
	}
	bl = D - q
	if q <= a4 {
		goto b6
	}
	lP = 0
	if q+1 != D {
		goto b7
	}
	lX = lP
b8:
	el = 3
	lY = lX << (uint(el) % 32)
	lZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Ie = *(*int64)(unsafe.Add(a, uint32(lZ+q<<(uint(el)%32)+lY)))
	*(*int64)(unsafe.Add(a, uint32(lY+(lZ+ei<<(uint(el)%32))))) = Ie
g:
	xp = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(xp+ls))) = base.I64_extend_i32_u(lA) | base.I64_extend_i32_u(ly)<<32
	bZ = D - q + a4 + 1
O:
	l3 = eb + 1
	if l3 < bU {
		D = bZ
		eb = l3
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bZ
n:
	goto bs
bU:
	k7 = bg + 1
	if bU != k7 {
		k6 = base.I32_wrap_i64(int64(uint64(wU) >> 32))
		ea = ea + 8
		bg = k7
		goto bT
	}
	goto n
bZ:
	q = au - 1
	goto bW
b0:
	if q < D {
		goto b9
	}
	lr = bh
ca:
	*(*int64)(unsafe.Add(a, uint32(lr+q<<3))) = k1
	bZ = D + 1
	goto O
b9:
	ed = D - q
	ee = ed & 3
	if ee != 0 {
		goto cb
	}
	eg = ed
cc:
	if uint32(q-D) <= 4294967292 {
		goto cd
	}
ce:
	xo = *(*int32)(unsafe.Add(a, uint32(o)))
	lr = xo
	goto ca
cb:
	lb = ee
	ef = D << 3
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xj = *(*int32)(unsafe.Add(a, uint32(o)))
	lc = xj + ef
	ld = 8
	H4 = *(*int64)(unsafe.Add(a, uint32(lc-ld)))
	*(*int64)(unsafe.Add(a, uint32(lc))) = H4
	le = lb - 1
	if le != 0 {
		lb = le
		ef = ef - ld
		goto cf
	}
	eg = ed - ee
	goto cc
cd:
	lf = 3
	lg = eg + 4
	a5 = eg<<(uint(lf)%32) + q<<(uint(lf)%32) - 32
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = *(*int32)(unsafe.Add(a, uint32(o)))
	lh = xk + a5
	li = 32
	lj = 24
	H5 = *(*int64)(unsafe.Add(a, uint32(lh+lj)))
	*(*int64)(unsafe.Add(a, uint32(lh+li))) = H5
	xl = *(*int32)(unsafe.Add(a, uint32(o)))
	lk = xl + a5
	ll = 16
	H6 = *(*int64)(unsafe.Add(a, uint32(lk+ll)))
	*(*int64)(unsafe.Add(a, uint32(lk+lj))) = H6
	xm = *(*int32)(unsafe.Add(a, uint32(o)))
	lm = xm + a5
	ln = 8
	H7 = *(*int64)(unsafe.Add(a, uint32(lm+ln)))
	*(*int64)(unsafe.Add(a, uint32(lm+ll))) = H7
	xn = *(*int32)(unsafe.Add(a, uint32(o)))
	lo = xn + a5
	H8 = *(*int64)(unsafe.Add(a, uint32(lo)))
	*(*int64)(unsafe.Add(a, uint32(lo+ln))) = H8
	lp = 4
	lq = lg - lp
	if lp < lq {
		lg = lq
		a5 = a5 - li
		goto cg
	}
	goto ce
b1:
	wW = *(*int64)(unsafe.Add(a, uint32(eh)))
	lt = base.I32_wrap_i64(int64(uint64(wW) >> 32))
	if uint32(lt) < uint32(bi) {
		goto ch
	}
	lu = lt
ci:
	lv = base.I32_wrap_i64(wW)
	if uint32(bj) < uint32(lv) {
		goto cj
	}
	lw = lv
ck:
	*(*int64)(unsafe.Add(a, uint32(eh))) = base.I64_extend_i32_u(lu)<<32 | base.I64_extend_i32_u(lw)
	bZ = D
	goto O
ch:
	lu = bi
	goto ci
cj:
	lw = bj
	goto ck
b2:
	ly = lx
	goto b3
b4:
	lA = bj
	goto b5
b6:
	if bl&1 != 0 {
		goto cl
	}
	ej = bl
cm:
	if D == q+1 {
		goto g
	}
	lF = ej << 3
	lG = 0
	if lG < au {
		goto cn
	}
	lH = lG
co:
	bV = lF + lH<<3
	bW = lF + bk - 8
	lI = ej + 2
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(o)))
	Ia = *(*int64)(unsafe.Add(a, uint32(bW+lJ)))
	*(*int64)(unsafe.Add(a, uint32(lJ+bV))) = Ia
	lK = *(*int32)(unsafe.Add(a, uint32(o)))
	lL = 8
	Ib = *(*int64)(unsafe.Add(a, uint32(bW+lK-lL)))
	*(*int64)(unsafe.Add(a, uint32(lK+bV-lL))) = Ib
	lM = 16
	lN = 2
	lO = lI - lN
	if lN < lO {
		bV = bV - lM
		bW = bW - lM
		lI = lO
		goto cp
	}
	goto g
cl:
	lB = bl - 1
	lC = 3
	lD = lB << (uint(lC) % 32)
	lE = *(*int32)(unsafe.Add(a, uint32(o)))
	H9 = *(*int64)(unsafe.Add(a, uint32(lE+bk+lD)))
	*(*int64)(unsafe.Add(a, uint32(lD+(lE+ei<<(uint(lC)%32))))) = H9
	ej = lB
	goto cm
cn:
	lH = au
	goto co
b7:
	lQ = 0
	if lQ < au {
		goto cq
	}
	lR = lQ
cr:
	lS = lP
	bX = lR<<3 + 16
	bY = bk
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(o)))
	lU = 8
	Ic = *(*int64)(unsafe.Add(a, uint32(lT+bY)))
	*(*int64)(unsafe.Add(a, uint32(lT+bX-lU))) = Ic
	lV = *(*int32)(unsafe.Add(a, uint32(o)))
	Id = *(*int64)(unsafe.Add(a, uint32(lV+bY+lU)))
	*(*int64)(unsafe.Add(a, uint32(lV+bX))) = Id
	lW = 16
	ek = lS + 2
	if bl&-2 != ek {
		lS = ek
		bX = bX + lW
		bY = bY + lW
		goto cs
	}
	if bl&1 == 0 {
		goto g
	}
	lX = ek
	goto b8
cq:
	lR = au
	goto cr
bt:
	xr = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	em = *(*int32)(unsafe.Add(a, uint32(xr)+16))
	l4 = 0
	xs = *(*int32)(unsafe.Add(a, uint32(em)+8))
	en = *(*int32)(unsafe.Add(a, uint32(xs)+20))
	xt = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if l4 < xt {
		goto ct
	}
cu:
	m.StepsLeft = b - 1
	xw = Fn3887(m, en, 8628958, 26)
	a = m.M
	b = m.StepsLeft
	xx = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+12))
	xz = *(*int32)(unsafe.Add(a, uint32(l0)))
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+8))
	m.StepsLeft = b - 1
	xB = m.T0[xA].(func(*base.Module, int32, int32, int32) int32)(m, l0, xy, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, en)
	a = m.M
	b = m.StepsLeft
	goto bu
ct:
	l5 = l4
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	xu = Fn3887(m, en, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	l6 = l5 + 1
	xv = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if l6 < xv {
		l5 = l6
		goto cv
	}
	goto cu
b:
	H2 = m.G0
	aG = H2 - 1056
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 8402548
	k0 = aG + 32
	m.StepsLeft = b - 1
	Fn3720(m, k0, 8452071, aG+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aG))) = k0
	H3 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, H3, 8631474, aG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = k0
	base.Wasm_trap_unreachable()
	for {
	}
c:
	wT = 0
	H0 = m.G0
	d8 = H0 - 16
	m.G0 = d8
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = wT
	*(*int32)(unsafe.Add(a, uint32(d8))) = wT
	m.StepsLeft = b - 1
	H1 = Fn10873(m, 8584077, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = H1
	base.Wasm_trap_unreachable()
	for {
	}
d:
	HY = m.G0
	aF = HY - 1056
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 8487058
	kZ = aF + 32
	m.StepsLeft = b - 1
	Fn3720(m, kZ, 8452071, aF+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aF))) = kZ
	HZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, HZ, 8631474, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kZ
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	xC = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	if uint32(xC) <= 11 {
		goto cx
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 == 0 {
		goto P
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ep = (0-eo)&7 + eo
	eq = ep + 12
	xE = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if base.B2i32(uint32(xE) < uint32(eq))|base.B2i32(uint32(eq) < uint32(eo)) != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = eq
	if ep != 0 {
		aH = ep
		goto cy
	}
P:
	m.StepsLeft = b - 1
	xF = Fn2611(m, b0, 12)
	a = m.M
	b = m.StepsLeft
	er = xF
cz:
	if er == 0 {
		goto cA
	}
	aH = er
cy:
	xG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	es = *(*int32)(unsafe.Add(a, uint32(c+368)))
	et = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et < es {
		goto cB
	}
	l8 = 0
cC:
	*(*int32)(unsafe.Add(a, uint32(aH))) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if xI == 0 {
		goto cw
	}
	xJ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	xK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4079(m, xJ, aH, 0, xK)
	a = m.M
	b = m.StepsLeft
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = xL
	goto bw
cA:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	xD = Fn2612(m, b0, 12)
	a = m.M
	b = m.StepsLeft
	er = xD
	goto cz
cB:
	m.StepsLeft = b - 1
	xH = Fn4037(m, xG, es)
	a = m.M
	b = m.StepsLeft
	l8 = xH
	goto cC
bx:
	mc = mb
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	xR = Fn3887(m, ev, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	md = mc + 1
	xS = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if md < xS {
		mc = md
		goto cD
	}
	goto by
a:
	m.G0 = c + 400
	m.StepsLeft = b
	return ag
bz:
	if mf&1 == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	yR = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	if uint32(yR) <= 11 {
		goto cF
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cd == 0 {
		goto Q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	eV = (0-eU)&7 + eU
	eW = eV + 12
	yT = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if base.B2i32(uint32(yT) < uint32(eW))|base.B2i32(uint32(eW) < uint32(eU)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = eW
	if eV != 0 {
		e = eV
		goto cG
	}
Q:
	m.StepsLeft = b - 1
	yU = Fn2611(m, cc, 12)
	a = m.M
	b = m.StepsLeft
	eX = yU
cH:
	if eX == 0 {
		goto cI
	}
	e = eX
cG:
	yV = *(*int32)(unsafe.Add(a, uint32(c+332)))
	eY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	if eZ < eY {
		goto cJ
	}
	mM = 0
cK:
	*(*int32)(unsafe.Add(a, uint32(e))) = mM
	ce = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if e0 <= ce {
		cf = ce
		bm = ce
		goto R
	}
	mN = *(*int32)(unsafe.Add(a, uint32(a6)))
	yX = *(*int32)(unsafe.Add(a, uint32(mN)))
	if yX != 0 {
		cf = ce
		bm = 0
		goto R
	}
	yY = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	mO = 1
	cf = yY + mO
	bm = mO
R:
	if bm < e0 {
		goto cL
	}
	cg = cf
cM:
	if uint32(cg) <= 1114110 {
		goto cN
	}
S:
	y6 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if y6 != 1 {
		aK = e
		goto T
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fb = *(*int32)(unsafe.Add(a, uint32(y7)+16))
	m2 = 0
	y8 = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y8)+20))
	y9 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if m2 < y9 {
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	zc = Fn3887(m, bn, 8539833, 19)
	a = m.M
	b = m.StepsLeft
	zd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < zd {
		goto cQ
	}
cR:
	m.StepsLeft = b - 1
	zu = Fn3887(m, bn, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, zu)
	a = m.M
	b = m.StepsLeft
	aK = e
T:
	zv = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if zv == 0 {
		goto cS
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if zQ != 1 {
		goto U
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if zR != 42 {
		goto U
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	zT = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	cm = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	if uint32(zU) <= 43 {
		goto cT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto V
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fp = (0-fo)&7 + fo
	fq = fp + 44
	zW = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if base.B2i32(uint32(zW) < uint32(fq))|base.B2i32(uint32(fq) < uint32(fo)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = fq
	if fp != 0 {
		B = fp
		goto cU
	}
V:
	m.StepsLeft = b - 1
	zX = Fn2611(m, cm, 44)
	a = m.M
	b = m.StepsLeft
	fr = zX
cV:
	if fr == 0 {
		goto b
	}
	B = fr
cU:
	zY = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = fs
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(zS)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = zY
	*(*int32)(unsafe.Add(a, uint32(B)+17)) = fs
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = 25407192
	nv = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if nv == fs {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(nv)))
	if R == 0 {
		goto o
	}
	nw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if nw == 0 {
		goto cW
	}
	ak = nw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if uint32(B) < uint32(ny) {
		goto cX
	}
	if uint32(B) <= uint32(ny) {
		goto X
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if nA != 0 {
		ak = nA
		goto W
	}
	ft = ak
	co = ak + 4
Y:
	m.StepsLeft = b - 1
	aM = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto cY
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	x2 = Fn2612(m, b2, 52)
	a = m.M
	b = m.StepsLeft
	ez = x2
	goto bC
bK:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	x7 = Fn2612(m, b4, 12)
	a = m.M
	b = m.StepsLeft
	eE = x7
	goto bF
bH:
	m.StepsLeft = b - 1
	yb = Fn2612(m, b6, 12)
	a = m.M
	b = m.StepsLeft
	eI = yb
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = eJ + 1
	mk = eJ
	goto bM
J:
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if mz == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(mz)))
	if P == 0 {
		goto p
	}
	mA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if mA == 0 {
		goto cZ
	}
	ai = mA
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if uint32(n) < uint32(mC) {
		goto c0
	}
	if uint32(n) <= uint32(mC) {
		goto aa
	}
	mE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if mE != 0 {
		ai = mE
		goto Z
	}
	eS = ai
	cb = ai + 4
ab:
	m.StepsLeft = b - 1
	aJ = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	yk = Fn2612(m, b8, 44)
	a = m.M
	b = m.StepsLeft
	eP = yk
	goto bP
m:
	yt = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if yt != 1 {
		ag = z
		goto a
	}
	yu = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	eR = *(*int32)(unsafe.Add(a, uint32(yu)+16))
	mv = 0
	yv = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(yv)+20))
	yw = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if mv < yw {
		goto c2
	}
c3:
	m.StepsLeft = b - 1
	yz = Fn3887(m, mw, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	yA = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+8))
	m.StepsLeft = b - 1
	Fn4070(m, yB, z)
	a = m.M
	b = m.StepsLeft
	ag = z
	goto a
M:
	goto m
bQ:
	mo = O + 4
	eQ = mo
	ca = mo
	goto N
bR:
	mq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if mq != 0 {
		ah = mq
		goto L
	}
	eQ = ah
	ca = ah
	goto N
bS:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eQ
	*(*int64)(unsafe.Add(a, uint32(aI))) = 0
	yn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = yn
	*(*int32)(unsafe.Add(a, uint32(ca))) = aI
	yo = *(*int32)(unsafe.Add(a, uint32(O)))
	ms = *(*int32)(unsafe.Add(a, uint32(yo)))
	if ms != 0 {
		goto c4
	}
	mt = aI
c5:
	yq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn3977(m, yq, mt)
	a = m.M
	b = m.StepsLeft
	yr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	mu = 1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = yr + mu
	ys = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ys + mu
	goto M
c4:
	*(*int32)(unsafe.Add(a, uint32(O))) = ms
	yp = *(*int32)(unsafe.Add(a, uint32(ca)))
	mt = yp
	goto c5
c2:
	mx = mv
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	yx = Fn3887(m, mw, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	my = mx + 1
	yy = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if my < yy {
		mx = my
		goto c6
	}
	goto c3
p:
	yI = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if yI != 1 {
		ag = n
		goto a
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	eT = *(*int32)(unsafe.Add(a, uint32(yJ)+16))
	mI = 0
	yK = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(yK)+20))
	yL = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if mI < yL {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	yO = Fn3887(m, mJ, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	yP = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+8))
	m.StepsLeft = b - 1
	Fn4070(m, yQ, n)
	a = m.M
	b = m.StepsLeft
	ag = n
	goto a
aa:
	goto p
cZ:
	mB = P + 4
	eS = mB
	cb = mB
	goto ab
c0:
	mD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if mD != 0 {
		ai = mD
		goto Z
	}
	eS = ai
	cb = ai
	goto ab
c1:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	yC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = yC
	*(*int32)(unsafe.Add(a, uint32(cb))) = aJ
	yD = *(*int32)(unsafe.Add(a, uint32(P)))
	mF = *(*int32)(unsafe.Add(a, uint32(yD)))
	if mF != 0 {
		goto c9
	}
	mG = aJ
da:
	yF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b - 1
	Fn3977(m, yF, mG)
	a = m.M
	b = m.StepsLeft
	yG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mH = 1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = yG + mH
	yH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = yH + mH
	goto aa
c9:
	*(*int32)(unsafe.Add(a, uint32(P))) = mF
	yE = *(*int32)(unsafe.Add(a, uint32(cb)))
	mG = yE
	goto da
c7:
	mK = mI
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	yM = Fn3887(m, mJ, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	mL = mK + 1
	yN = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if mL < yN {
		mK = mL
		goto db
	}
	goto c8
cE:
	aK = a6
	goto T
cI:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.StepsLeft = b - 1
	yS = Fn2612(m, cc, 12)
	a = m.M
	b = m.StepsLeft
	eX = yS
	goto cH
cJ:
	m.StepsLeft = b - 1
	yW = Fn4037(m, yV, eY)
	a = m.M
	b = m.StepsLeft
	mM = yW
	goto cK
cL:
	e1 = cf
	e2 = bm << 3
	mP = e0 - bm
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	wX = *(*int64)(unsafe.Add(a, uint32(yZ+e2)))
	mQ = base.I32_wrap_i64(wX) - 1
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e3 < mR {
		goto dd
	}
	mS = 1
	mT = mR<<(uint(mS)%32) | mS
	m.StepsLeft = b - 1
	e4 = Fn4037(m, y, mT)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < e5 {
		goto de
	}
	e6 = e5
df:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = mT
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e6 + 1
	*(*int64)(unsafe.Add(a, uint32(e4+e6<<3))) = base.I64_extend_i32_u(e1) | base.I64_extend_i32_u(mQ)<<32
dg:
	mV = 1
	mW = base.I32_wrap_i64(int64(uint64(wX)>>32)) + mV
	mX = mP - mV
	if mX != 0 {
		e1 = mW
		e2 = e2 + 8
		mP = mX
		goto dc
	}
	cg = mW
	goto cM
dd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e3 + 1
	y0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(y0+e3<<3))) = base.I64_extend_i32_u(e1) | base.I64_extend_i32_u(mQ)<<32
	goto dg
de:
	mU = e5 << 3
	if mU != 0 {
		goto dh
	}
di:
	y2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e6 = y2
	goto df
dh:
	y1 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, e4, y1, mU)
	goto di
cN:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e7 < mY {
		goto dj
	}
	mZ = 1
	m0 = mY<<(uint(mZ)%32) | mZ
	m.StepsLeft = b - 1
	e8 = Fn4037(m, y, m0)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < e9 {
		goto dk
	}
	fa = e9
dl:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = m0
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fa + 1
	*(*int64)(unsafe.Add(a, uint32(e8+fa<<3))) = base.I64_extend_i32_u(cg) | 4785070309113856
	goto S
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e7 + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(y3+e7<<3))) = base.I64_extend_i32_u(cg) | 4785070309113856
	goto S
dk:
	m1 = e9 << 3
	if m1 != 0 {
		goto dm
	}
dn:
	y5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fa = y5
	goto dl
dm:
	y4 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, e8, y4, m1)
	goto dn
cO:
	m3 = m2
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	za = Fn3887(m, bn, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m4 = m3 + 1
	zb = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if m4 < zb {
		m3 = m4
		goto do
	}
	goto cP
cQ:
	fc = 4
	m5 = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ze = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	m6 = Fn3887(m, bn, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	fd = fc + ze
	m7 = fd - 4
	zf = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = zf
	m8 = c + 28
	zg = m.G0
	av = zg - 48
	m.G0 = av
	ch = *(*int32)(unsafe.Add(a, uint32(m8)))
	if ch <= 65535 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = ch
	ff = av + 35
	m.StepsLeft = b - 1
	Fn3707(m, ff, 8389327, av+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zj = Fn1018(m, ff)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zk = Fn3887(m, m6, ff, zj)
	a = m.M
	b = m.StepsLeft
dr:
	m.G0 = av + 48
	zl = *(*int32)(unsafe.Add(a, uint32(m7)))
	zm = *(*int32)(unsafe.Add(a, uint32(fd)))
	if zl != zm {
		goto ds
	}
dt:
	ng = m5 + 1
	zt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ng < zt {
		fc = fc + 8
		m5 = ng
		goto dp
	}
	goto cR
dq:
	m9 = ch & 65535
	*(*int32)(unsafe.Add(a, uint32(av))) = m9
	fe = av + 35
	if uint32(m9) < 256 {
		goto du
	}
	na = 8401501
dv:
	if uint32((ch-33)&65535) < 94 {
		goto dw
	}
	nb = na
dx:
	m.StepsLeft = b - 1
	Fn3886(m, fe, nb, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zh = Fn1018(m, fe)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zi = Fn3887(m, m6, fe, zh)
	a = m.M
	b = m.StepsLeft
	goto dr
du:
	na = 8401508
	goto dv
dw:
	nb = 8534825
	goto dx
ds:
	m.StepsLeft = b - 1
	nc = Fn3887(m, bn, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	zn = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = zn
	zo = m.G0
	aw = zo - 48
	m.G0 = aw
	ci = *(*int32)(unsafe.Add(a, uint32(m8)))
	if ci <= 65535 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = ci
	fh = aw + 35
	m.StepsLeft = b - 1
	Fn3707(m, fh, 8389327, aw+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zr = Fn1018(m, fh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zs = Fn3887(m, nc, fh, zr)
	a = m.M
	b = m.StepsLeft
dz:
	m.G0 = aw + 48
	goto dt
dy:
	nd = ci & 65535
	*(*int32)(unsafe.Add(a, uint32(aw))) = nd
	fg = aw + 35
	if uint32(nd) < 256 {
		goto dA
	}
	ne = 8401501
dB:
	if uint32((ci-33)&65535) < 94 {
		goto dC
	}
	nf = ne
dD:
	m.StepsLeft = b - 1
	Fn3886(m, fg, nf, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zp = Fn1018(m, fg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zq = Fn3887(m, nc, fg, zp)
	a = m.M
	b = m.StepsLeft
	goto dz
dA:
	ne = 8401508
	goto dB
dC:
	nf = 8534825
	goto dD
cS:
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	zx = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	if uint32(zx) <= 43 {
		goto dE
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	fj = (0-fi)&7 + fi
	fk = fj + 44
	zz = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if base.B2i32(uint32(zz) < uint32(fk))|base.B2i32(uint32(fk) < uint32(fi)) != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = fk
	if fj != 0 {
		A = fj
		goto dF
	}
ac:
	m.StepsLeft = b - 1
	zA = Fn2611(m, cj, 44)
	a = m.M
	b = m.StepsLeft
	fl = zA
dG:
	if fl == 0 {
		goto b
	}
	A = fl
dF:
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = nh
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(zw)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = 25407368
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if ni == nh {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ni)))
	if Q == 0 {
		goto q
	}
	nj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if nj == 0 {
		goto dH
	}
	aj = nj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if uint32(A) < uint32(nl) {
		goto dI
	}
	if uint32(A) <= uint32(nl) {
		goto ae
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if nn != 0 {
		aj = nn
		goto ad
	}
	fm = aj
	cl = aj + 4
af:
	m.StepsLeft = b - 1
	aL = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.StepsLeft = b - 1
	zy = Fn2612(m, cj, 44)
	a = m.M
	b = m.StepsLeft
	fl = zy
	goto dG
q:
	zH = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if zH != 1 {
		ag = A
		goto a
	}
	zI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fn = *(*int32)(unsafe.Add(a, uint32(zI)+16))
	nr = 0
	zJ = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(zJ)+20))
	zK = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	if nr < zK {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	zN = Fn3887(m, ns, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	zO = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+8))
	m.StepsLeft = b - 1
	Fn4070(m, zP, A)
	a = m.M
	b = m.StepsLeft
	ag = A
	goto a
ae:
	goto q
dH:
	nk = Q + 4
	fm = nk
	cl = nk
	goto af
dI:
	nm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if nm != 0 {
		aj = nm
		goto ad
	}
	fm = aj
	cl = aj
	goto af
dJ:
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(aL))) = 0
	zB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = zB
	*(*int32)(unsafe.Add(a, uint32(cl))) = aL
	zC = *(*int32)(unsafe.Add(a, uint32(Q)))
	no = *(*int32)(unsafe.Add(a, uint32(zC)))
	if no != 0 {
		goto dM
	}
	np = aL
dN:
	zE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	Fn3977(m, zE, np)
	a = m.M
	b = m.StepsLeft
	zF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	nq = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = zF + nq
	zG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = zG + nq
	goto ae
dM:
	*(*int32)(unsafe.Add(a, uint32(Q))) = no
	zD = *(*int32)(unsafe.Add(a, uint32(cl)))
	np = zD
	goto dN
dK:
	nt = nr
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	zL = Fn3887(m, ns, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	nu = nt + 1
	zM = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	if nu < zM {
		nt = nu
		goto dO
	}
	goto dL
U:
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	Af = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	if uint32(Af) <= 47 {
		goto dP
	}
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if cq == 0 {
		goto ag
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	fw = (0-fv)&7 + fv
	fx = fw + 48
	Ah = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if base.B2i32(uint32(Ah) < uint32(fx))|base.B2i32(uint32(fx) < uint32(fv)) != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = fx
	if fw != 0 {
		g = fw
		goto dQ
	}
ag:
	m.StepsLeft = b - 1
	Ai = Fn2611(m, cp, 48)
	a = m.M
	b = m.StepsLeft
	fy = Ai
dR:
	if fy == 0 {
		goto b
	}
	g = fy
dQ:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = nI
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Ae)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+17)) = nI
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = y
	*(*int32)(unsafe.Add(a, uint32(g))) = 25407544
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	Aj = *(*int32)(unsafe.Add(a, uint32(cr)+32))
	if uint32(Aj) <= 11 {
		goto dS
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto ah
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fA = (0-fz)&7 + fz
	fB = fA + 12
	Al = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if base.B2i32(uint32(Al) < uint32(fB))|base.B2i32(uint32(fB) < uint32(fz)) != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = fB
	if fA != 0 {
		a7 = fA
		goto dT
	}
ah:
	m.StepsLeft = b - 1
	Am = Fn2611(m, cr, 12)
	a = m.M
	b = m.StepsLeft
	fC = Am
dU:
	if fC == 0 {
		goto dV
	}
	a7 = fC
dT:
	An = *(*int32)(unsafe.Add(a, uint32(c+368)))
	fD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(a7))) = fE
	if fE < fD {
		goto dW
	}
	nJ = 0
dX:
	*(*int32)(unsafe.Add(a, uint32(a7))) = nJ
	nK = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+44)) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = a7
	d9 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = d9
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d9
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = d9
	nL = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = nL
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = d9
	nM = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = nM
	nN = c + 268
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = nN
	nO = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = nO
	S = c + 256
	T = c + 180
	U = c + 104
	Ap = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if nK < Ap {
		goto dY
	}
dZ:
	AH = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if AH == 1 {
		goto d0
	}
d1:
	cD = c + 28
	pc = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	gk = 0
	AO = m.G0
	aU = AO - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if pd == gk {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = pd
	m.StepsLeft = b - 1
	J = Fn3993(m, pc, aU+8, aU+12)
	a = m.M
	b = m.StepsLeft
	AP = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if AP != 0 {
		goto d3
	}
d4:
	m.StepsLeft = b - 1
	Fn4081(m, J)
	a = m.M
	b = m.StepsLeft
	gr = J
d5:
	m.G0 = aU + 16
	if gr != 0 {
		goto d6
	}
d7:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = a8
	gI = 0
	Bq = m.G0
	aW = Bq - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = a8
	pE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if pE == gI {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = pE
	m.StepsLeft = b - 1
	K = Fn3993(m, a8, aW+8, aW+12)
	a = m.M
	b = m.StepsLeft
	Br = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if Br != 0 {
		goto d9
	}
ea:
	m.StepsLeft = b - 1
	Fn4081(m, K)
	a = m.M
	b = m.StepsLeft
	k = K
eb:
	m.G0 = aW + 16
	if k == 0 {
		goto r
	}
	By = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if By == 1 {
		goto ec
	}
ed:
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = 4575657221408423936
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 0
	m.StepsLeft = b - 1
	pQ = Fn606(m, 100)
	a = m.M
	b = m.StepsLeft
	if pQ != 0 {
		goto ee
	}
	pR = a8
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 1
	pS = c + 396
	cJ = *(*int32)(unsafe.Add(a, uint32(pR)))
	BG = *(*int32)(unsafe.Add(a, uint32(cJ)+32))
	if uint32(BG) <= 11 {
		goto eg
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto ai
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	gQ = (0-gP)&7 + gP
	gR = gQ + 12
	BI = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if base.B2i32(uint32(BI) < uint32(gR))|base.B2i32(uint32(gR) < uint32(gP)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = gR
	if gQ != 0 {
		a9 = gQ
		goto eh
	}
ai:
	m.StepsLeft = b - 1
	BJ = Fn2611(m, cJ, 12)
	a = m.M
	b = m.StepsLeft
	gS = BJ
ei:
	if gS == 0 {
		goto ej
	}
	a9 = gS
eh:
	BK = *(*int32)(unsafe.Add(a, uint32(pS)))
	gT = *(*int32)(unsafe.Add(a, uint32(c+352)))
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(a9))) = gU
	if gU < gT {
		goto ek
	}
	pT = 0
el:
	*(*int32)(unsafe.Add(a, uint32(a9))) = pT
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = pS
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = c + 364
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = c + 368
	cL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cL < 2 {
		goto s
	}
	pU = *(*int32)(unsafe.Add(a, uint32(k)))
	BM = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	pV = BM
	gV = pU + 8
	bu = 1
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(gV)))
	if uint32(pV+1) < uint32(base.I32_wrap_i64(wZ)) {
		goto en
	}
	if bu == cL {
		goto s
	}
	E = bu
	gW = bu
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	k2 = *(*int64)(unsafe.Add(a, uint32(bv+gW<<3)))
	bw = base.I32_wrap_i64(int64(uint64(k2) >> 32))
	bx = base.I32_wrap_i64(k2)
	r = E
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = r << 3
	ax = r
	gX = bv - 8 + by
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = 0
	if ax <= pX {
		ba = pX
		goto er
	}
	w0 = *(*int64)(unsafe.Add(a, uint32(gX)))
	if uint32(bw+1) < uint32(base.I32_wrap_i64(w0)) {
		goto es
	}
	pY = 1
	pZ = ax - pY
	if uint32(bx) <= uint32(base.I32_wrap_i64(int64(uint64(w0)>>32))+pY) {
		ax = pZ
		gX = gX - 8
		goto eq
	}
	ba = pZ + 1
er:
	if r == ba {
		goto et
	}
	qh = ba << 3
	g2 = bv + qh
	g3 = ba + 1
	if r == g3 {
		goto eu
	}
	qm = *(*int32)(unsafe.Add(a, uint32(by+bv-4)))
	if uint32(bw) < uint32(qm) {
		goto ev
	}
	qn = bw
ew:
	qo = *(*int32)(unsafe.Add(a, uint32(g2)))
	if uint32(bx) < uint32(qo) {
		goto ex
	}
	qp = qo
ey:
	if E <= r {
		goto h
	}
	bz = E - r
	if r <= ba {
		goto ez
	}
	qE = 0
	if r+1 != E {
		goto eA
	}
	qM = qE
eB:
	g6 = 3
	qN = qM << (uint(g6) % 32)
	qO = *(*int32)(unsafe.Add(a, uint32(k)))
	ID = *(*int64)(unsafe.Add(a, uint32(qO+r<<(uint(g6)%32)+qN)))
	*(*int64)(unsafe.Add(a, uint32(qN+(qO+g3<<(uint(g6)%32))))) = ID
h:
	BT = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(BT+qh))) = base.I64_extend_i32_u(qp) | base.I64_extend_i32_u(qn)<<32
	cQ = E - r + ba + 1
aj:
	qP = gW + 1
	if qP < cL {
		E = cQ
		gW = qP
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cQ
s:
	BU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < BU {
		goto eC
	}
eD:
	p = *(*int32)(unsafe.Add(a, uint32(c)+364))
	BX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if BX != 0 {
		goto eE
	}
eF:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if s2 == 0 {
		goto r
	}
	dh = s2
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	f = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if di < 2 {
		goto t
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(f)))
	Dr = *(*int32)(unsafe.Add(a, uint32(s4)+4))
	s5 = Dr
	iq = s4 + 8
	bI = 1
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w9 = *(*int64)(unsafe.Add(a, uint32(iq)))
	if uint32(s5+1) < uint32(base.I32_wrap_i64(w9)) {
		goto eI
	}
	if bI == di {
		goto t
	}
	H = bI
	ir = bI
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	k4 = *(*int64)(unsafe.Add(a, uint32(bJ+ir<<3)))
	bK = base.I32_wrap_i64(int64(uint64(k4) >> 32))
	bL = base.I32_wrap_i64(k4)
	u = H
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = u << 3
	aB = u
	is = bJ - 8 + bM
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = 0
	if aB <= s7 {
		be = s7
		goto eM
	}
	xa = *(*int64)(unsafe.Add(a, uint32(is)))
	if uint32(bK+1) < uint32(base.I32_wrap_i64(xa)) {
		goto eN
	}
	s8 = 1
	s9 = aB - s8
	if uint32(bL) <= uint32(base.I32_wrap_i64(int64(uint64(xa)>>32))+s8) {
		aB = s9
		is = is - 8
		goto eL
	}
	be = s9 + 1
eM:
	if u == be {
		goto eO
	}
	tr = be << 3
	ix = bJ + tr
	iy = be + 1
	if u == iy {
		goto eP
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bM+bJ-4)))
	if uint32(bK) < uint32(tw) {
		goto eQ
	}
	tx = bK
eR:
	ty = *(*int32)(unsafe.Add(a, uint32(ix)))
	if uint32(bL) < uint32(ty) {
		goto eS
	}
	tz = ty
eT:
	if H <= u {
		goto i
	}
	bN = H - u
	if u <= be {
		goto eU
	}
	tO = 0
	if u+1 != H {
		goto eV
	}
	tW = tO
eW:
	iB = 3
	tX = tW << (uint(iB) % 32)
	tY = *(*int32)(unsafe.Add(a, uint32(f)))
	IZ = *(*int64)(unsafe.Add(a, uint32(tY+u<<(uint(iB)%32)+tX)))
	*(*int64)(unsafe.Add(a, uint32(tX+(tY+iy<<(uint(iB)%32))))) = IZ
i:
	Dy = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(Dy+tr))) = base.I64_extend_i32_u(tz) | base.I64_extend_i32_u(tx)<<32
	dn = H - u + be + 1
ak:
	tZ = ir + 1
	if tZ < di {
		H = dn
		ir = tZ
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dn
t:
	t0 = 16
	xc = base.I64_extend_i32_u(int32(uint32(s3)>>(uint(t0)%32))) | base.I64_extend_i32_u(s3&65535)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = xc
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = xc
	C = *(*int32)(unsafe.Add(a, uint32(c)+396))
	iC = c + 8
	DB = m.G0
	l = DB - t0
	m.G0 = l
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	DC = *(*int32)(unsafe.Add(a, uint32(do)+32))
	if uint32(DC) <= 11 {
		goto eX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if dp == 0 {
		goto al
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	iE = (0-iD)&7 + iD
	iF = iE + 12
	DE = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if base.B2i32(uint32(DE) < uint32(iF))|base.B2i32(uint32(iF) < uint32(iD)) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = iF
	if iE != 0 {
		d = iE
		goto eY
	}
al:
	m.StepsLeft = b - 1
	DF = Fn2611(m, do, 12)
	a = m.M
	b = m.StepsLeft
	iG = DF
eZ:
	if iG == 0 {
		goto e
	}
	d = iG
eY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934592
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	DG = *(*int32)(unsafe.Add(a, uint32(dq)+32))
	if uint32(DG) <= 23 {
		goto e0
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto am
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	iI = (0-iH)&7 + iH
	iJ = iI + 24
	DI = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if base.B2i32(uint32(DI) < uint32(iJ))|base.B2i32(uint32(iJ) < uint32(iH)) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = iJ
	if iI != 0 {
		t1 = iI
		goto e1
	}
am:
	m.StepsLeft = b - 1
	DJ = Fn2611(m, dq, 24)
	a = m.M
	b = m.StepsLeft
	iK = DJ
e2:
	if iK == 0 {
		goto e3
	}
	t1 = iK
e1:
	*(*int32)(unsafe.Add(a, uint32(d))) = t1
	iL = *(*int32)(unsafe.Add(a, uint32(iC)))
	DK = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	if iL == DK {
		goto e4
	}
	xe = *(*int64)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	D7 = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	if uint32(D7) <= 11 {
		goto e5
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB == 0 {
		goto an
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	jb = (0-ja)&7 + ja
	jc = jb + 12
	D9 = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if base.B2i32(uint32(D9) < uint32(jc))|base.B2i32(uint32(jc) < uint32(ja)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = jc
	if jb != 0 {
		i = jb
		goto e6
	}
an:
	m.StepsLeft = b - 1
	Ea = Fn2611(m, dA, 12)
	a = m.M
	b = m.StepsLeft
	jd = Ea
e7:
	if jd == 0 {
		goto e8
	}
	i = jd
e6:
	Eb = *(*int32)(unsafe.Add(a, uint32(l)))
	je = *(*int32)(unsafe.Add(a, uint32(l+12)))
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jf
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = je
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	if jf < je {
		goto e9
	}
	uf = 0
fa:
	*(*int32)(unsafe.Add(a, uint32(i))) = uf
	jg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if jg < ug {
		goto fb
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(l)))
	uh = 1
	ui = ug<<(uint(uh)%32) | uh
	m.StepsLeft = b - 1
	jh = Fn11164(m, Ee, ui, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	ji = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < ji {
		goto fc
	}
	jj = ji
fd:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ui
	*(*int32)(unsafe.Add(a, uint32(i))) = jh
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jj + 1
	*(*int64)(unsafe.Add(a, uint32(jh+jj<<3))) = xe
fe:
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	Eh = *(*int32)(unsafe.Add(a, uint32(dC)+32))
	if uint32(Eh) <= 15 {
		goto ff
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ao
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	jl = (0-jk)&7 + jk
	jm = jl + 16
	Ej = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	if base.B2i32(uint32(Ej) < uint32(jm))|base.B2i32(uint32(jm) < uint32(jk)) != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = jm
	if jl != 0 {
		ac = jl
		goto fg
	}
ao:
	m.StepsLeft = b - 1
	Ek = Fn2611(m, dC, 16)
	a = m.M
	b = m.StepsLeft
	jn = Ek
fh:
	if jn == 0 {
		goto e
	}
	ac = jn
fg:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dE
	*(*uint16)(unsafe.Add(a, uint32(ac)+8)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ac))) = 25409020
	El = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if El == dE {
		goto fi
	}
	jr = dE
fj:
	if jr&21 != 4 {
		goto ap
	}
	up = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < up {
		goto fk
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = jr | 16
ap:
	jt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	us = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jt < us {
		goto fm
	}
	uu = 1
	uv = us<<(uint(uu)%32) | uu
	xf = base.I64_extend_i32_u(uv) * 12
	if base.I32_wrap_i64(int64(uint64(xf)>>32)) != 0 {
		goto aq
	}
	bR = base.I32_wrap_i64(xf)
	if bR < 0 {
		goto aq
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	Et = *(*int32)(unsafe.Add(a, uint32(dF)+32))
	if uint32(Et) < uint32(bR) {
		goto fn
	}
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if dG == 0 {
		goto ar
	}
	ju = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	jv = (0-ju)&7 + ju
	jw = jv + bR
	Ev = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if base.B2i32(uint32(Ev) < uint32(jw))|base.B2i32(uint32(jw) < uint32(ju)) != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = jw
	if jv != 0 {
		jy = jv
		goto fo
	}
ar:
	m.StepsLeft = b - 1
	Ew = Fn2611(m, dF, bR)
	a = m.M
	b = m.StepsLeft
	jx = Ew
fp:
	if jx == 0 {
		goto fq
	}
	jy = jx
fo:
	uw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uw <= 0 {
		goto as
	}
	ux = uw * 12
	if ux == 0 {
		goto as
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, jy, Ex, ux)
as:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = uv
	*(*int32)(unsafe.Add(a, uint32(d))) = jy
	uy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = uy + 1
	Ey = *(*int32)(unsafe.Add(a, uint32(d)))
	uz = Ey + uy*12
	*(*int32)(unsafe.Add(a, uint32(uz)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(uz))) = 8589934591
at:
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	Ez = *(*int32)(unsafe.Add(a, uint32(dH)+32))
	if uint32(Ez) <= 15 {
		goto fr
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if dI == 0 {
		goto au
	}
	jz = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	jA = (0-jz)&7 + jz
	jB = jA + 16
	EB = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if base.B2i32(uint32(EB) < uint32(jB))|base.B2i32(uint32(jB) < uint32(jz)) != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = jB
	if jA != 0 {
		ar = jA
		goto fs
	}
au:
	m.StepsLeft = b - 1
	EC = Fn2611(m, dH, 16)
	a = m.M
	b = m.StepsLeft
	jC = EC
ft:
	if jC == 0 {
		goto e
	}
	ar = jC
fs:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dJ
	*(*uint16)(unsafe.Add(a, uint32(ar)+8)) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ar))) = 25409020
	ED = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ED == dJ {
		goto fu
	}
	jG = dJ
fv:
	if jG&21 != 4 {
		goto av
	}
	uF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < uF {
		goto fw
	}
fx:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = jG | 16
av:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jI < uI {
		goto fy
	}
	uJ = 1
	uK = uI<<(uint(uJ)%32) | uJ
	xg = base.I64_extend_i32_u(uK) * 12
	if base.I32_wrap_i64(int64(uint64(xg)>>32)) != 0 {
		goto aw
	}
	bS = base.I32_wrap_i64(xg)
	if bS < 0 {
		goto aw
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	EK = *(*int32)(unsafe.Add(a, uint32(dK)+32))
	if uint32(EK) < uint32(bS) {
		goto fz
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if dL == 0 {
		goto ax
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	jK = (0-jJ)&7 + jJ
	jL = jK + bS
	EM = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if base.B2i32(uint32(EM) < uint32(jL))|base.B2i32(uint32(jL) < uint32(jJ)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = jL
	if jK != 0 {
		jN = jK
		goto fA
	}
ax:
	m.StepsLeft = b - 1
	EN = Fn2611(m, dK, bS)
	a = m.M
	b = m.StepsLeft
	jM = EN
fB:
	if jM == 0 {
		goto fC
	}
	jN = jM
fA:
	uL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uL <= 0 {
		goto ay
	}
	uM = uL * 12
	if uM == 0 {
		goto ay
	}
	EO = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, jN, EO, uM)
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = uK
	*(*int32)(unsafe.Add(a, uint32(d))) = jN
	uN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = uN + 1
	uO = uN
fD:
	EP = *(*int32)(unsafe.Add(a, uint32(d)))
	jO = EP + uO*12
	*(*int32)(unsafe.Add(a, uint32(jO))) = -1
	*(*int32)(unsafe.Add(a, uint32(jO)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(jO)+4)) = 1
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	EQ = *(*int32)(unsafe.Add(a, uint32(dM)+32))
	if uint32(EQ) <= 51 {
		goto fE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if dN == 0 {
		goto az
	}
	jP = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	jQ = (0-jP)&7 + jP
	jR = jQ + 52
	ES = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if base.B2i32(uint32(ES) < uint32(jR))|base.B2i32(uint32(jR) < uint32(jP)) != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = jR
	if jQ != 0 {
		v = jQ
		goto fF
	}
az:
	m.StepsLeft = b - 1
	ET = Fn2611(m, dM, 52)
	a = m.M
	b = m.StepsLeft
	jS = ET
fG:
	if jS == 0 {
		goto e
	}
	v = jS
fF:
	EU = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	uP = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = uP
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(Dz)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = EU
	*(*int32)(unsafe.Add(a, uint32(v)+17)) = uP
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+48)) = uint8(DA)
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(v))) = 25407456
	m.G0 = l + 16
	uQ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if uQ == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if Y == 0 {
		goto u
	}
	uR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uR == 0 {
		goto fH
	}
	as = uR
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uT = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if uint32(v) < uint32(uT) {
		goto fI
	}
	if uint32(v) <= uint32(uT) {
		goto aB
	}
	uV = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uV != 0 {
		as = uV
		goto aA
	}
	jW = as
	dO = as + 4
aC:
	m.StepsLeft = b - 1
	aZ = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto fJ
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	zV = Fn2612(m, cm, 44)
	a = m.M
	b = m.StepsLeft
	fr = zV
	goto cV
o:
	z5 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if z5 != 1 {
		ag = B
		goto a
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fu = *(*int32)(unsafe.Add(a, uint32(z6)+16))
	nE = 0
	z7 = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(z7)+20))
	z8 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if nE < z8 {
		goto fK
	}
fL:
	m.StepsLeft = b - 1
	Ab = Fn3887(m, nF, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Ac = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Ad, B)
	a = m.M
	b = m.StepsLeft
	ag = B
	goto a
X:
	goto o
cW:
	nx = R + 4
	ft = nx
	co = nx
	goto Y
cX:
	nz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if nz != 0 {
		ak = nz
		goto W
	}
	ft = ak
	co = ak
	goto Y
cY:
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ft
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	zZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = zZ
	*(*int32)(unsafe.Add(a, uint32(co))) = aM
	z0 = *(*int32)(unsafe.Add(a, uint32(R)))
	nB = *(*int32)(unsafe.Add(a, uint32(z0)))
	if nB != 0 {
		goto fM
	}
	nC = aM
fN:
	z2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	Fn3977(m, z2, nC)
	a = m.M
	b = m.StepsLeft
	z3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	nD = 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = z3 + nD
	z4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = z4 + nD
	goto X
fM:
	*(*int32)(unsafe.Add(a, uint32(R))) = nB
	z1 = *(*int32)(unsafe.Add(a, uint32(co)))
	nC = z1
	goto fN
fK:
	nG = nE
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	z9 = Fn3887(m, nF, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	nH = nG + 1
	Aa = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if nH < Aa {
		nG = nH
		goto fO
	}
	goto fL
dP:
	m.StepsLeft = b - 1
	Ag = Fn2612(m, cp, 48)
	a = m.M
	b = m.StepsLeft
	fy = Ag
	goto dR
dV:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	Ak = Fn2612(m, cr, 12)
	a = m.M
	b = m.StepsLeft
	fC = Ak
	goto dU
dW:
	m.StepsLeft = b - 1
	Ao = Fn4037(m, An, fD)
	a = m.M
	b = m.StepsLeft
	nJ = Ao
	goto dX
dY:
	nP = 0
	nQ = nP
	fF = nP
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(aK)))
	a3 = *(*int64)(unsafe.Add(a, uint32(Aq+fF)))
	wY = int64(uint64(a3) >> 32)
	al = base.I32_wrap_i64(wY)
	if 55295 <= uint64(wY) {
		goto fQ
	}
	fG = al
fR:
	am = base.I32_wrap_i64(a3)
	if uint32(am) <= uint32(fG) {
		goto fS
	}
fT:
	if uint64(a3) < 237494511599616 {
		goto f
	}
	n5 = 55296
	if uint32(am) <= uint32(n5) {
		goto fU
	}
	fN = am
fV:
	n6 = 56319
	if uint32(n6) <= uint32(al) {
		goto fW
	}
	fO = al
fX:
	if uint32(fN) <= uint32(fO) {
		goto fY
	}
fZ:
	if uint64(a3) < 241892558110720 {
		goto f
	}
	ol = 56320
	if uint32(am) <= uint32(ol) {
		goto f0
	}
	fV = am
f1:
	om = 57343
	if uint32(om) <= uint32(al) {
		goto f2
	}
	fW = al
f3:
	if uint32(fV) <= uint32(fW) {
		goto f4
	}
f5:
	if uint64(a3) < 246290604621824 {
		goto f
	}
	oB = 57344
	if uint32(am) <= uint32(oB) {
		goto f6
	}
	f3 = am
f7:
	oC = 65535
	if uint32(oC) <= uint32(al) {
		goto f8
	}
	f4 = al
f9:
	if uint32(f3) <= uint32(f4) {
		goto ga
	}
gb:
	if uint64(a3) < 281474976710656 {
		goto f
	}
	oR = 65536
	if uint32(am) <= uint32(oR) {
		goto gc
	}
	gb = am
gd:
	oS = 1114111
	if uint32(oS) <= uint32(al) {
		goto ge
	}
	gc = al
gf:
	if uint32(gc) < uint32(gb) {
		goto f
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c)+260))
	AD = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if oT == AD {
		goto gg
	}
	o6 = oT
gh:
	gi = o6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gi
	if gi == 0 {
		goto c
	}
	AF = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int64)(unsafe.Add(a, uint32(AF+gi<<3-8))) = base.I64_extend_i32_u(gb) | base.I64_extend_i32_u(gc)<<32
f:
	o7 = nQ + 1
	AG = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if o7 < AG {
		nQ = o7
		fF = fF + 8
		goto fP
	}
	goto dZ
fQ:
	fG = 55295
	goto fR
fS:
	nR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if nR == Ar {
		goto gi
	}
	n4 = nR
gj:
	fM = n4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fM
	if fM == 0 {
		goto c
	}
	At = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(At+fM<<3-8))) = a3&4294967295 | base.I64_extend_i32_u(fG)<<32
	goto fT
gi:
	aN = c + 28
	nS = 0
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != c+40 {
		goto gk
	}
	m.StepsLeft = b - 1
	fH = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto gl
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if nT != 0 {
		goto gm
	}
gn:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(aN))) = fH
gp:
	n3 = 1
gq:
	cu = n3
v:
	if cu == 0 {
		goto d
	}
	As = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n4 = As
	goto gj
aD:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = n1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n2
	goto gp
gr:
	fK = 1
	nX = 0
	nY = bo << 4
	nZ = bo<<(uint(fK)%32) | base.B2i32(7 < uint32(fK<<(uint(nX-base.I32_clz(nY-fK))%32)-nY))
	m.StepsLeft = b - 1
	fL = Fn1061(m, nZ<<3)
	a = m.M
	b = m.StepsLeft
	if fL == nX {
		n3 = nS
		goto gq
	}
	ct = nS
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ig = *(*int64)(unsafe.Add(a, uint32(ct+aO)))
	*(*int64)(unsafe.Add(a, uint32(ct+fL))) = Ig
	n0 = ct + 8
	if uint32(aO+n0) < uint32(aO+bo<<3) {
		ct = n0
		goto gs
	}
	n1 = nZ
	n2 = fL
	goto aD
gt:
	m.StepsLeft = b - 1
	nW = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if nW != 0 {
		n1 = 1
		n2 = nW
		goto aD
	}
	cu = 0
	goto v
gk:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bo == 0 {
		goto gt
	}
	if uint32(bo) < 134217728 {
		goto gr
	}
	cu = 0
	goto v
gl:
	cu = 0
	goto v
gm:
	fI = fH
	fJ = aO
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	If = *(*int64)(unsafe.Add(a, uint32(fJ)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = If
	nU = 8
	nV = fJ + nU
	if uint32(nV) < uint32(aO+nT<<3) {
		fI = fI + nU
		fJ = nV
		goto gu
	}
	goto gn
fU:
	fN = n5
	goto fV
fW:
	fO = n6
	goto fX
fY:
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n7 == Au {
		goto gv
	}
	ok = n7
gw:
	fU = ok + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fU
	if fU == 0 {
		goto c
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(Aw+fU<<3-8))) = base.I64_extend_i32_u(fN) | base.I64_extend_i32_u(fO)<<32
	goto fZ
gv:
	n8 = 0
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if aP != c+116 {
		goto gx
	}
	m.StepsLeft = b - 1
	fP = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		goto gy
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if n9 != 0 {
		goto gz
	}
gA:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
gB:
	oj = 1
gC:
	cw = oj
w:
	if cw == 0 {
		goto d
	}
	Av = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ok = Av
	goto gw
aE:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = oh
	*(*int32)(unsafe.Add(a, uint32(U))) = oi
	goto gB
gD:
	fS = 1
	od = 0
	oe = bp << 4
	of = bp<<(uint(fS)%32) | base.B2i32(7 < uint32(fS<<(uint(od-base.I32_clz(oe-fS))%32)-oe))
	m.StepsLeft = b - 1
	fT = Fn1061(m, of<<3)
	a = m.M
	b = m.StepsLeft
	if fT == od {
		oj = n8
		goto gC
	}
	cv = n8
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ii = *(*int64)(unsafe.Add(a, uint32(cv+aP)))
	*(*int64)(unsafe.Add(a, uint32(cv+fT))) = Ii
	og = cv + 8
	if uint32(aP+og) < uint32(aP+bp<<3) {
		cv = og
		goto gE
	}
	oh = of
	oi = fT
	goto aE
gF:
	m.StepsLeft = b - 1
	oc = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if oc != 0 {
		oh = 1
		oi = oc
		goto aE
	}
	cw = 0
	goto w
gx:
	bp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bp == 0 {
		goto gF
	}
	if uint32(bp) < 134217728 {
		goto gD
	}
	cw = 0
	goto w
gy:
	cw = 0
	goto w
gz:
	fQ = fP
	fR = aP
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ih = *(*int64)(unsafe.Add(a, uint32(fR)))
	*(*int64)(unsafe.Add(a, uint32(fQ))) = Ih
	oa = 8
	ob = fR + oa
	if uint32(ob) < uint32(aP+n9<<3) {
		fQ = fQ + oa
		fR = ob
		goto gG
	}
	goto gA
f0:
	fV = ol
	goto f1
f2:
	fW = om
	goto f3
f4:
	on = *(*int32)(unsafe.Add(a, uint32(c)+184))
	Ax = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if on == Ax {
		goto gH
	}
	oA = on
gI:
	f2 = oA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = f2
	if f2 == 0 {
		goto c
	}
	Az = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int64)(unsafe.Add(a, uint32(Az+f2<<3-8))) = base.I64_extend_i32_u(fV) | base.I64_extend_i32_u(fW)<<32
	goto f5
gH:
	oo = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aQ != c+192 {
		goto gJ
	}
	m.StepsLeft = b - 1
	fX = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if fX == 0 {
		goto gK
	}
	op = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if op != 0 {
		goto gL
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(T))) = fX
gN:
	oz = 1
gO:
	cy = oz
x:
	if cy == 0 {
		goto d
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+184))
	oA = Ay
	goto gI
aF:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ox
	*(*int32)(unsafe.Add(a, uint32(T))) = oy
	goto gN
gP:
	f0 = 1
	ot = 0
	ou = bq << 4
	ov = bq<<(uint(f0)%32) | base.B2i32(7 < uint32(f0<<(uint(ot-base.I32_clz(ou-f0))%32)-ou))
	m.StepsLeft = b - 1
	f1 = Fn1061(m, ov<<3)
	a = m.M
	b = m.StepsLeft
	if f1 == ot {
		oz = oo
		goto gO
	}
	cx = oo
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ik = *(*int64)(unsafe.Add(a, uint32(cx+aQ)))
	*(*int64)(unsafe.Add(a, uint32(cx+f1))) = Ik
	ow = cx + 8
	if uint32(aQ+ow) < uint32(aQ+bq<<3) {
		cx = ow
		goto gQ
	}
	ox = ov
	oy = f1
	goto aF
gR:
	m.StepsLeft = b - 1
	os = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if os != 0 {
		ox = 1
		oy = os
		goto aF
	}
	cy = 0
	goto x
gJ:
	bq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if bq == 0 {
		goto gR
	}
	if uint32(bq) < 134217728 {
		goto gP
	}
	cy = 0
	goto x
gK:
	cy = 0
	goto x
gL:
	fY = fX
	fZ = aQ
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ij = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(fY))) = Ij
	oq = 8
	or = fZ + oq
	if uint32(or) < uint32(aQ+op<<3) {
		fY = fY + oq
		fZ = or
		goto gS
	}
	goto gM
f6:
	f3 = oB
	goto f7
f8:
	f4 = oC
	goto f9
ga:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	AA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if oD == AA {
		goto gT
	}
	oQ = oD
gU:
	ga = oQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ga
	if ga == 0 {
		goto c
	}
	AC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(AC+ga<<3-8))) = base.I64_extend_i32_u(f3) | base.I64_extend_i32_u(f4)<<32
	goto gb
gT:
	aR = c + 28
	oE = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != c+40 {
		goto gV
	}
	m.StepsLeft = b - 1
	f5 = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		goto gW
	}
	oF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if oF != 0 {
		goto gX
	}
gY:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(aR))) = f5
gZ:
	oP = 1
g0:
	cA = oP
y:
	if cA == 0 {
		goto d
	}
	AB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	oQ = AB
	goto gU
aG:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(aR))) = oO
	goto gZ
g1:
	f8 = 1
	oJ = 0
	oK = br << 4
	oL = br<<(uint(f8)%32) | base.B2i32(7 < uint32(f8<<(uint(oJ-base.I32_clz(oK-f8))%32)-oK))
	m.StepsLeft = b - 1
	f9 = Fn1061(m, oL<<3)
	a = m.M
	b = m.StepsLeft
	if f9 == oJ {
		oP = oE
		goto g0
	}
	cz = oE
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Im = *(*int64)(unsafe.Add(a, uint32(cz+aS)))
	*(*int64)(unsafe.Add(a, uint32(cz+f9))) = Im
	oM = cz + 8
	if uint32(aS+oM) < uint32(aS+br<<3) {
		cz = oM
		goto g2
	}
	oN = oL
	oO = f9
	goto aG
g3:
	m.StepsLeft = b - 1
	oI = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if oI != 0 {
		oN = 1
		oO = oI
		goto aG
	}
	cA = 0
	goto y
gV:
	br = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if br == 0 {
		goto g3
	}
	if uint32(br) < 134217728 {
		goto g1
	}
	cA = 0
	goto y
gW:
	cA = 0
	goto y
gX:
	f6 = f5
	f7 = aS
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Il = *(*int64)(unsafe.Add(a, uint32(f7)))
	*(*int64)(unsafe.Add(a, uint32(f6))) = Il
	oG = 8
	oH = f7 + oG
	if uint32(oH) < uint32(aS+oF<<3) {
		f6 = f6 + oG
		f7 = oH
		goto g4
	}
	goto gY
gc:
	gb = oR
	goto gd
ge:
	gc = oS
	goto gf
gg:
	oU = 0
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if aT != c+268 {
		goto g5
	}
	m.StepsLeft = b - 1
	gd = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if gd == 0 {
		goto g6
	}
	oV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if oV != 0 {
		goto g7
	}
g8:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
g9:
	o5 = 1
ha:
	cC = o5
z:
	if cC == 0 {
		goto d
	}
	AE = *(*int32)(unsafe.Add(a, uint32(c)+260))
	o6 = AE
	goto gh
aH:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = o3
	*(*int32)(unsafe.Add(a, uint32(S))) = o4
	goto g9
hb:
	gg = 1
	oZ = 0
	o0 = bs << 4
	o1 = bs<<(uint(gg)%32) | base.B2i32(7 < uint32(gg<<(uint(oZ-base.I32_clz(o0-gg))%32)-o0))
	m.StepsLeft = b - 1
	gh = Fn1061(m, o1<<3)
	a = m.M
	b = m.StepsLeft
	if gh == oZ {
		o5 = oU
		goto ha
	}
	cB = oU
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Io = *(*int64)(unsafe.Add(a, uint32(cB+aT)))
	*(*int64)(unsafe.Add(a, uint32(cB+gh))) = Io
	o2 = cB + 8
	if uint32(aT+o2) < uint32(aT+bs<<3) {
		cB = o2
		goto hc
	}
	o3 = o1
	o4 = gh
	goto aH
hd:
	m.StepsLeft = b - 1
	oY = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if oY != 0 {
		o3 = 1
		o4 = oY
		goto aH
	}
	cC = 0
	goto z
g5:
	bs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bs == 0 {
		goto hd
	}
	if uint32(bs) < 134217728 {
		goto hb
	}
	cC = 0
	goto z
g6:
	cC = 0
	goto z
g7:
	ge = gd
	gf = aT
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	In = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(ge))) = In
	oW = 8
	oX = gf + oW
	if uint32(oX) < uint32(aT+oV<<3) {
		ge = ge + oW
		gf = oX
		goto he
	}
	goto g8
d0:
	AI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	gj = *(*int32)(unsafe.Add(a, uint32(AI)+16))
	o8 = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(AJ)+20))
	AK = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if o8 < AK {
		goto hf
	}
hg:
	m.StepsLeft = b - 1
	AN = Fn3887(m, o9, 8436006, 20)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, AN)
	a = m.M
	b = m.StepsLeft
	goto d1
hf:
	pa = o8
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	AL = Fn3887(m, o9, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	pb = pa + 1
	AM = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if pb < AM {
		pa = pb
		goto hh
	}
	goto hg
d2:
	gr = 0
	goto d5
d3:
	gl = gk
	pe = gk
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	pf = AQ + gl
	gm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if gm < pg {
		goto hj
	}
	Iq = *(*int64)(unsafe.Add(a, uint32(pf)))
	AS = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ph = 1
	pi = pg<<(uint(ph)%32) | ph
	m.StepsLeft = b - 1
	gn = Fn4037(m, AS, pi)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 0 < gp {
		goto hk
	}
	gq = gp
hl:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = pi
	*(*int32)(unsafe.Add(a, uint32(J))) = gn
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gq + 1
	*(*int64)(unsafe.Add(a, uint32(gn+gq<<3))) = Iq
hm:
	pk = pe + 1
	AV = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if uint32(pk) < uint32(AV) {
		gl = gl + 8
		pe = pk
		goto hi
	}
	goto d4
hj:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gm + 1
	AR = *(*int32)(unsafe.Add(a, uint32(J)))
	Ip = *(*int64)(unsafe.Add(a, uint32(pf)))
	*(*int64)(unsafe.Add(a, uint32(AR+gm<<3))) = Ip
	goto hm
hk:
	pj = gp << 3
	if pj != 0 {
		goto hn
	}
ho:
	AU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gq = AU
	goto hl
hn:
	AT = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, gn, AT, pj)
	goto ho
d6:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	cE = *(*int32)(unsafe.Add(a, uint32(gs)))
	AY = *(*int32)(unsafe.Add(a, uint32(cE)+32))
	if uint32(AY) <= 15 {
		goto hp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if cF == 0 {
		goto aI
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	gu = (0-gt)&7 + gt
	gv = gu + 16
	A0 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if base.B2i32(uint32(A0) < uint32(gv))|base.B2i32(uint32(gv) < uint32(gt)) != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = gv
	if gu != 0 {
		pl = gu
		goto hq
	}
aI:
	m.StepsLeft = b - 1
	A1 = Fn2611(m, cE, 16)
	a = m.M
	b = m.StepsLeft
	gw = A1
hr:
	if gw == 0 {
		goto hs
	}
	pl = gw
hq:
	m.StepsLeft = b - 1
	A2 = Fn4155(m, pl, gs, gr, 0)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(gs)))
	A3 = *(*int32)(unsafe.Add(a, uint32(cG)+32))
	if uint32(A3) <= 51 {
		goto ht
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH == 0 {
		goto aJ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	gy = (0-gx)&7 + gx
	gz = gy + 52
	A5 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if base.B2i32(uint32(A5) < uint32(gz))|base.B2i32(uint32(gz) < uint32(gx)) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = gz
	if gy != 0 {
		pm = gy
		goto hu
	}
aJ:
	m.StepsLeft = b - 1
	A6 = Fn2611(m, cG, 52)
	a = m.M
	b = m.StepsLeft
	gA = A6
hv:
	if gA == 0 {
		goto hw
	}
	pm = gA
hu:
	m.StepsLeft = b - 1
	bt = Fn4035(m, pm, A2, AW, l2, AX)
	a = m.M
	b = m.StepsLeft
	pn = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if pn == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(pn)))
	if V == 0 {
		goto A
	}
	po = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if po == 0 {
		goto hx
	}
	an = po
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if uint32(bt) < uint32(pq) {
		goto hy
	}
	if uint32(bt) <= uint32(pq) {
		goto aL
	}
	ps = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ps != 0 {
		an = ps
		goto aK
	}
	gB = an
	cI = an + 4
aM:
	m.StepsLeft = b - 1
	aV = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto hz
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	m.StepsLeft = b - 1
	AZ = Fn2612(m, cE, 16)
	a = m.M
	b = m.StepsLeft
	gw = AZ
	goto hr
ht:
	m.StepsLeft = b - 1
	A4 = Fn2612(m, cG, 52)
	a = m.M
	b = m.StepsLeft
	gA = A4
	goto hv
A:
	Bd = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Bd == 1 {
		goto hA
	}
hB:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if gD < pA {
		goto hC
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	pB = 1
	pC = pA<<(uint(pB)%32) | pB
	m.StepsLeft = b - 1
	gE = Fn11164(m, Bn, pC, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	gF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if 0 < gF {
		goto hD
	}
	gG = gF
hE:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = pC
	*(*int32)(unsafe.Add(a, uint32(aa))) = gE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = gG + 1
	gH = gE + gG<<3
hF:
	*(*int32)(unsafe.Add(a, uint32(gH))) = bt
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = 0
	goto d7
aL:
	goto A
hx:
	pp = V + 4
	gB = pp
	cI = pp
	goto aM
hy:
	pr = *(*int32)(unsafe.Add(a, uint32(an)))
	if pr != 0 {
		an = pr
		goto aK
	}
	gB = an
	cI = an
	goto aM
hz:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = gB
	*(*int64)(unsafe.Add(a, uint32(aV))) = 0
	A7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = A7
	*(*int32)(unsafe.Add(a, uint32(cI))) = aV
	A8 = *(*int32)(unsafe.Add(a, uint32(V)))
	pt = *(*int32)(unsafe.Add(a, uint32(A8)))
	if pt != 0 {
		goto hG
	}
	pu = aV
hH:
	Ba = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	Fn3977(m, Ba, pu)
	a = m.M
	b = m.StepsLeft
	Bb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	pv = 1
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = Bb + pv
	Bc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = Bc + pv
	goto aL
hG:
	*(*int32)(unsafe.Add(a, uint32(V))) = pt
	A9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	pu = A9
	goto hH
hA:
	Be = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	gC = *(*int32)(unsafe.Add(a, uint32(Be)+16))
	pw = 0
	Bf = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	px = *(*int32)(unsafe.Add(a, uint32(Bf)+20))
	Bg = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if pw < Bg {
		goto hI
	}
hJ:
	m.StepsLeft = b - 1
	Bj = Fn3887(m, px, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Bk = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Bl, bt)
	a = m.M
	b = m.StepsLeft
	goto hB
hI:
	py = pw
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Bh = Fn3887(m, px, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	pz = py + 1
	Bi = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if pz < Bi {
		py = pz
		goto hK
	}
	goto hJ
hC:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = gD + 1
	Bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	gH = Bm + gD<<3
	goto hF
hD:
	pD = gF << 3
	if pD != 0 {
		goto hL
	}
hM:
	Bp = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gG = Bp
	goto hE
hL:
	Bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	base.MemoryCopy(m, gE, Bo, pD)
	goto hM
r:
	u8 = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	j3 = 0
	Fk = m.G0
	a0 = Fk - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if u9 == j3 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = u9
	m.StepsLeft = b - 1
	L = Fn3993(m, u8, a0+8, a0+12)
	a = m.M
	b = m.StepsLeft
	Fl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if Fl != 0 {
		goto hO
	}
hP:
	m.StepsLeft = b - 1
	Fn4081(m, L)
	a = m.M
	b = m.StepsLeft
	dP = L
hQ:
	m.G0 = a0 + 16
	if dP != 0 {
		goto hR
	}
hS:
	vR = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	kv = 0
	Gu = m.G0
	a1 = Gu - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if vS == kv {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = vS
	m.StepsLeft = b - 1
	N = Fn3993(m, vR, a1+8, a1+12)
	a = m.M
	b = m.StepsLeft
	Gv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if Gv != 0 {
		goto hU
	}
hV:
	m.StepsLeft = b - 1
	Fn4081(m, N)
	a = m.M
	b = m.StepsLeft
	dX = N
hW:
	m.G0 = a1 + 16
	if dX != 0 {
		goto hX
	}
hY:
	HF = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if 33 <= HF {
		goto hZ
	}
h0:
	wB = *(*int32)(unsafe.Add(a, uint32(g)+40))
	HG = *(*int32)(unsafe.Add(a, uint32(wB)+8))
	if HG == 1 {
		goto h1
	}
	wC = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if wC == 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(wC)))
	if Z == 0 {
		goto B
	}
	wD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if wD == 0 {
		goto h2
	}
	at = wD
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wF = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if uint32(g) < uint32(wF) {
		goto h3
	}
	if uint32(g) <= uint32(wF) {
		goto aO
	}
	wH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if wH != 0 {
		at = wH
		goto aN
	}
	kX = at
	d6 = at + 4
aP:
	m.StepsLeft = b - 1
	a2 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto h4
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	k = 0
	goto eb
d9:
	gJ = gI
	pF = gI
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(S)))
	pG = Bs + gJ
	gK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gK < pH {
		goto h6
	}
	Is = *(*int64)(unsafe.Add(a, uint32(pG)))
	Bu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	pI = 1
	pJ = pH<<(uint(pI)%32) | pI
	m.StepsLeft = b - 1
	gL = Fn4037(m, Bu, pJ)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 0 < gM {
		goto h7
	}
	gN = gM
h8:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = pJ
	*(*int32)(unsafe.Add(a, uint32(K))) = gL
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gN + 1
	*(*int64)(unsafe.Add(a, uint32(gL+gN<<3))) = Is
h9:
	pL = pF + 1
	Bx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(pL) < uint32(Bx) {
		gJ = gJ + 8
		pF = pL
		goto h5
	}
	goto ea
h6:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gK + 1
	Bt = *(*int32)(unsafe.Add(a, uint32(K)))
	Ir = *(*int64)(unsafe.Add(a, uint32(pG)))
	*(*int64)(unsafe.Add(a, uint32(Bt+gK<<3))) = Ir
	goto h9
h7:
	pK = gM << 3
	if pK != 0 {
		goto ia
	}
ib:
	Bw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gN = Bw
	goto h8
ia:
	Bv = *(*int32)(unsafe.Add(a, uint32(K)))
	base.MemoryCopy(m, gL, Bv, pK)
	goto ib
ec:
	Bz = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	gO = *(*int32)(unsafe.Add(a, uint32(Bz)+16))
	pM = 0
	BA = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	pN = *(*int32)(unsafe.Add(a, uint32(BA)+20))
	BB = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if pM < BB {
		goto ic
	}
id:
	m.StepsLeft = b - 1
	BE = Fn3887(m, pN, 8435495, 29)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, BE)
	a = m.M
	b = m.StepsLeft
	goto ed
ic:
	pO = pM
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	BC = Fn3887(m, pN, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	pP = pO + 1
	BD = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if pP < BD {
		pO = pP
		goto ie
	}
	goto id
ee:
	m.StepsLeft = b - 1
	Fn4086(m, c+368, pQ)
	a = m.M
	b = m.StepsLeft
	BF = *(*int32)(unsafe.Add(a, uint32(c)+396))
	pR = BF
	goto ef
ej:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.StepsLeft = b - 1
	BH = Fn2612(m, cJ, 12)
	a = m.M
	b = m.StepsLeft
	gS = BH
	goto ei
ek:
	m.StepsLeft = b - 1
	BL = Fn4037(m, BK, gT)
	a = m.M
	b = m.StepsLeft
	pT = BL
	goto el
en:
	pW = bu + 1
	if cL != pW {
		pV = base.I32_wrap_i64(int64(uint64(wZ) >> 32))
		gV = gV + 8
		bu = pW
		goto em
	}
	goto s
es:
	r = ax - 1
	goto ep
et:
	if r < E {
		goto ig
	}
	qg = bv
ih:
	*(*int64)(unsafe.Add(a, uint32(qg+r<<3))) = k2
	cQ = E + 1
	goto aj
ig:
	gY = E - r
	gZ = gY & 3
	if gZ != 0 {
		goto ii
	}
	g1 = gY
ij:
	if uint32(r-E) <= 4294967292 {
		goto ik
	}
il:
	BS = *(*int32)(unsafe.Add(a, uint32(k)))
	qg = BS
	goto ih
ii:
	p0 = gZ
	g0 = E << 3
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BN = *(*int32)(unsafe.Add(a, uint32(k)))
	p1 = BN + g0
	p2 = 8
	It = *(*int64)(unsafe.Add(a, uint32(p1-p2)))
	*(*int64)(unsafe.Add(a, uint32(p1))) = It
	p3 = p0 - 1
	if p3 != 0 {
		p0 = p3
		g0 = g0 - p2
		goto im
	}
	g1 = gY - gZ
	goto ij
ik:
	p4 = 3
	p5 = g1 + 4
	bb = g1<<(uint(p4)%32) + r<<(uint(p4)%32) - 32
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BO = *(*int32)(unsafe.Add(a, uint32(k)))
	p6 = BO + bb
	p7 = 32
	p8 = 24
	Iu = *(*int64)(unsafe.Add(a, uint32(p6+p8)))
	*(*int64)(unsafe.Add(a, uint32(p6+p7))) = Iu
	BP = *(*int32)(unsafe.Add(a, uint32(k)))
	p9 = BP + bb
	qa = 16
	Iv = *(*int64)(unsafe.Add(a, uint32(p9+qa)))
	*(*int64)(unsafe.Add(a, uint32(p9+p8))) = Iv
	BQ = *(*int32)(unsafe.Add(a, uint32(k)))
	qb = BQ + bb
	qc = 8
	Iw = *(*int64)(unsafe.Add(a, uint32(qb+qc)))
	*(*int64)(unsafe.Add(a, uint32(qb+qa))) = Iw
	BR = *(*int32)(unsafe.Add(a, uint32(k)))
	qd = BR + bb
	Ix = *(*int64)(unsafe.Add(a, uint32(qd)))
	*(*int64)(unsafe.Add(a, uint32(qd+qc))) = Ix
	qe = 4
	qf = p5 - qe
	if qe < qf {
		p5 = qf
		bb = bb - p7
		goto in
	}
	goto il
eu:
	w1 = *(*int64)(unsafe.Add(a, uint32(g2)))
	qi = base.I32_wrap_i64(int64(uint64(w1) >> 32))
	if uint32(qi) < uint32(bw) {
		goto io
	}
	qj = qi
ip:
	qk = base.I32_wrap_i64(w1)
	if uint32(bx) < uint32(qk) {
		goto iq
	}
	ql = qk
ir:
	*(*int64)(unsafe.Add(a, uint32(g2))) = base.I64_extend_i32_u(qj)<<32 | base.I64_extend_i32_u(ql)
	cQ = E
	goto aj
io:
	qj = bw
	goto ip
iq:
	ql = bx
	goto ir
ev:
	qn = qm
	goto ew
ex:
	qp = bx
	goto ey
ez:
	if bz&1 != 0 {
		goto is
	}
	g4 = bz
it:
	if E == r+1 {
		goto h
	}
	qu = g4 << 3
	qv = 0
	if qv < ax {
		goto iu
	}
	qw = qv
iv:
	cM = qu + qw<<3
	cN = qu + by - 8
	qx = g4 + 2
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = *(*int32)(unsafe.Add(a, uint32(k)))
	Iz = *(*int64)(unsafe.Add(a, uint32(cN+qy)))
	*(*int64)(unsafe.Add(a, uint32(qy+cM))) = Iz
	qz = *(*int32)(unsafe.Add(a, uint32(k)))
	qA = 8
	IA = *(*int64)(unsafe.Add(a, uint32(cN+qz-qA)))
	*(*int64)(unsafe.Add(a, uint32(qz+cM-qA))) = IA
	qB = 16
	qC = 2
	qD = qx - qC
	if qC < qD {
		cM = cM - qB
		cN = cN - qB
		qx = qD
		goto iw
	}
	goto h
is:
	qq = bz - 1
	qr = 3
	qs = qq << (uint(qr) % 32)
	qt = *(*int32)(unsafe.Add(a, uint32(k)))
	Iy = *(*int64)(unsafe.Add(a, uint32(qt+by+qs)))
	*(*int64)(unsafe.Add(a, uint32(qs+(qt+g3<<(uint(qr)%32))))) = Iy
	g4 = qq
	goto it
iu:
	qw = ax
	goto iv
eA:
	qF = 0
	if qF < ax {
		goto ix
	}
	qG = qF
iy:
	qH = qE
	cO = qG<<3 + 16
	cP = by
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qI = *(*int32)(unsafe.Add(a, uint32(k)))
	qJ = 8
	IB = *(*int64)(unsafe.Add(a, uint32(qI+cP)))
	*(*int64)(unsafe.Add(a, uint32(qI+cO-qJ))) = IB
	qK = *(*int32)(unsafe.Add(a, uint32(k)))
	IC = *(*int64)(unsafe.Add(a, uint32(qK+cP+qJ)))
	*(*int64)(unsafe.Add(a, uint32(qK+cO))) = IC
	qL = 16
	g5 = qH + 2
	if bz&-2 != g5 {
		qH = g5
		cO = cO + qL
		cP = cP + qL
		goto iz
	}
	if bz&1 == 0 {
		goto h
	}
	qM = g5
	goto eB
ix:
	qG = ax
	goto iy
eC:
	qQ = 0
	g7 = 4
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BV = *(*int32)(unsafe.Add(a, uint32(k)))
	qR = BV + g7
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = 1023
	qU = qS & qT
	qV = -9216
	qW = qU | qV
	qX = 10
	g8 = int32(uint32(qS) >> (uint(qX) % 32))
	qY = 10304
	g9 = g8 - qY
	qZ = *(*int32)(unsafe.Add(a, uint32(qR-4)))
	q0 = qZ & qT
	q1 = q0 | qV
	ha = int32(uint32(qZ) >> (uint(qX) % 32))
	hb = ha - qY
	q2 = 65535
	if ha&q2 == g8&q2 {
		goto iB
	}
	if q0 != 0 {
		goto iC
	}
	q5 = hb
iD:
	if qU != 1023 {
		goto iE
	}
	q8 = g9
iF:
	q9 = 65535
	ra = q5 & q9
	rb = q8 & q9
	if uint32(rb) < uint32(ra) {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn4087(m, c+352, ra, rb, 56320, 57343)
	a = m.M
	b = m.StepsLeft
aQ:
	rc = qQ + 1
	BW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if rc < BW {
		qQ = rc
		g7 = g7 + 8
		goto iA
	}
	goto eD
iB:
	cR = 65535
	m.StepsLeft = b - 1
	Fn4087(m, c+352, hb&cR, g9&cR, q1&cR, qW&cR)
	a = m.M
	b = m.StepsLeft
	goto aQ
iC:
	q3 = 65535
	q4 = hb & q3
	m.StepsLeft = b - 1
	Fn4087(m, c+352, q4, q4, q1&q3, 57343)
	a = m.M
	b = m.StepsLeft
	q5 = ha - 10303
	goto iD
iE:
	q6 = 65535
	q7 = g9 & q6
	m.StepsLeft = b - 1
	Fn4087(m, c+352, q7, q7, 56320, qW&q6)
	a = m.M
	b = m.StepsLeft
	q8 = g8 - 10305
	goto iF
eE:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cS < 2 {
		goto C
	}
	rd = *(*int32)(unsafe.Add(a, uint32(p)))
	BY = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	re = BY
	hc = rd + 8
	bA = 1
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = *(*int64)(unsafe.Add(a, uint32(hc)))
	if uint32(re+1) < uint32(base.I32_wrap_i64(w2)) {
		goto iH
	}
	if bA == cS {
		goto C
	}
	F = bA
	hd = bA
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	k3 = *(*int64)(unsafe.Add(a, uint32(bB+hd<<3)))
	bC = base.I32_wrap_i64(int64(uint64(k3) >> 32))
	bD = base.I32_wrap_i64(k3)
	s = F
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = s << 3
	ay = s
	he = bB - 8 + bE
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = 0
	if ay <= rg {
		bc = rg
		goto iL
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(he)))
	if uint32(bC+1) < uint32(base.I32_wrap_i64(w3)) {
		goto iM
	}
	rh = 1
	ri = ay - rh
	if uint32(bD) <= uint32(base.I32_wrap_i64(int64(uint64(w3)>>32))+rh) {
		ay = ri
		he = he - 8
		goto iK
	}
	bc = ri + 1
iL:
	if s == bc {
		goto iN
	}
	rA = bc << 3
	hj = bB + rA
	hk = bc + 1
	if s == hk {
		goto iO
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bE+bB-4)))
	if uint32(bC) < uint32(rF) {
		goto iP
	}
	rG = bC
iQ:
	rH = *(*int32)(unsafe.Add(a, uint32(hj)))
	if uint32(bD) < uint32(rH) {
		goto iR
	}
	rI = rH
iS:
	if F <= s {
		goto j
	}
	bF = F - s
	if s <= bc {
		goto iT
	}
	rX = 0
	if s+1 != F {
		goto iU
	}
	r5 = rX
iV:
	hn = 3
	r6 = r5 << (uint(hn) % 32)
	r7 = *(*int32)(unsafe.Add(a, uint32(p)))
	IO = *(*int64)(unsafe.Add(a, uint32(r7+s<<(uint(hn)%32)+r6)))
	*(*int64)(unsafe.Add(a, uint32(r6+(r7+hk<<(uint(hn)%32))))) = IO
j:
	B5 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(B5+rA))) = base.I64_extend_i32_u(rI) | base.I64_extend_i32_u(rG)<<32
	cX = F - s + bc + 1
aR:
	r8 = hd + 1
	if r8 < cS {
		F = cX
		hd = r8
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cX
C:
	w5 = 246286309710848
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = w5
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w5
	W = *(*int32)(unsafe.Add(a, uint32(c)+396))
	G = *(*int32)(unsafe.Add(a, uint32(c)+364))
	B8 = m.G0
	r9 = 16
	aX = B8 - r9
	m.G0 = aX
	w6 = *(*int64)(unsafe.Add(a, uint32(c+r9)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 1
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	B9 = *(*int32)(unsafe.Add(a, uint32(cY)+32))
	if uint32(B9) <= 11 {
		goto iW
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto aS
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	hp = (0-ho)&7 + ho
	hq = hp + 12
	Cb = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if base.B2i32(uint32(Cb) < uint32(hq))|base.B2i32(uint32(hq) < uint32(ho)) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = hq
	if hp != 0 {
		h = hp
		goto iX
	}
aS:
	m.StepsLeft = b - 1
	Cc = Fn2611(m, cY, 12)
	a = m.M
	b = m.StepsLeft
	hr = Cc
iY:
	if hr == 0 {
		goto iZ
	}
	h = hr
iX:
	Cd = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	hs = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(h))) = ht
	if ht < hs {
		goto i0
	}
	sa = 0
i1:
	*(*int32)(unsafe.Add(a, uint32(h))) = sa
	hu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hu < sb {
		goto i2
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	sc = 1
	sd = sb<<(uint(sc)%32) | sc
	m.StepsLeft = b - 1
	hv = Fn11164(m, Cg, sd, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < hw {
		goto i3
	}
	hx = hw
i4:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = sd
	*(*int32)(unsafe.Add(a, uint32(h))) = hv
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hx + 1
	*(*int64)(unsafe.Add(a, uint32(hv+hx<<3))) = w6
i5:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	Cj = *(*int32)(unsafe.Add(a, uint32(c0)+32))
	if uint32(Cj) <= 11 {
		goto i6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto aT
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	hz = (0-hy)&7 + hy
	hA = hz + 12
	Cl = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if base.B2i32(uint32(Cl) < uint32(hA))|base.B2i32(uint32(hA) < uint32(hy)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = hA
	if hz != 0 {
		j = hz
		goto i7
	}
aT:
	m.StepsLeft = b - 1
	Cm = Fn2611(m, c0, 12)
	a = m.M
	b = m.StepsLeft
	hB = Cm
i8:
	if hB == 0 {
		goto k
	}
	j = hB
i7:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 8589934592
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	Cn = *(*int32)(unsafe.Add(a, uint32(c2)+32))
	if uint32(Cn) <= 23 {
		goto i9
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if c3 == 0 {
		goto aU
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	hD = (0-hC)&7 + hC
	hE = hD + 24
	Cp = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if base.B2i32(uint32(Cp) < uint32(hE))|base.B2i32(uint32(hE) < uint32(hC)) != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = hE
	if hD != 0 {
		sf = hD
		goto ja
	}
aU:
	m.StepsLeft = b - 1
	Cq = Fn2611(m, c2, 24)
	a = m.M
	b = m.StepsLeft
	hF = Cq
jb:
	if hF == 0 {
		goto jc
	}
	sf = hF
ja:
	*(*int32)(unsafe.Add(a, uint32(j))) = sf
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	Cr = *(*int32)(unsafe.Add(a, uint32(c4)+32))
	if uint32(Cr) <= 15 {
		goto jd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 == 0 {
		goto aV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	hH = (0-hG)&7 + hG
	hI = hH + 16
	Ct = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if base.B2i32(uint32(Ct) < uint32(hI))|base.B2i32(uint32(hI) < uint32(hG)) != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = hI
	if hH != 0 {
		ao = hH
		goto je
	}
aV:
	m.StepsLeft = b - 1
	Cu = Fn2611(m, c4, 16)
	a = m.M
	b = m.StepsLeft
	hJ = Cu
jf:
	if hJ == 0 {
		goto k
	}
	ao = hJ
je:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = c6
	*(*uint16)(unsafe.Add(a, uint32(ao)+8)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25409020
	Cv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Cv == c6 {
		goto jg
	}
	hN = c6
jh:
	if hN&21 != 4 {
		goto aW
	}
	sl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 0 < sl {
		goto ji
	}
jj:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = hN | 16
aW:
	hP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	so = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if hP < so {
		goto jk
	}
	sp = 1
	sq = so<<(uint(sp)%32) | sp
	w7 = base.I64_extend_i32_u(sq) * 12
	if base.I32_wrap_i64(int64(uint64(w7)>>32)) != 0 {
		goto aX
	}
	bG = base.I32_wrap_i64(w7)
	if bG < 0 {
		goto aX
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	CC = *(*int32)(unsafe.Add(a, uint32(c7)+32))
	if uint32(CC) < uint32(bG) {
		goto jl
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto aY
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	hR = (0-hQ)&7 + hQ
	hS = hR + bG
	CE = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if base.B2i32(uint32(CE) < uint32(hS))|base.B2i32(uint32(hS) < uint32(hQ)) != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = hS
	if hR != 0 {
		hU = hR
		goto jm
	}
aY:
	m.StepsLeft = b - 1
	CF = Fn2611(m, c7, bG)
	a = m.M
	b = m.StepsLeft
	hT = CF
jn:
	if hT == 0 {
		goto jo
	}
	hU = hT
jm:
	sr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if sr <= 0 {
		goto aZ
	}
	ss = sr * 12
	if ss == 0 {
		goto aZ
	}
	CG = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, hU, CG, ss)
aZ:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = sq
	*(*int32)(unsafe.Add(a, uint32(j))) = hU
	st = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = st + 1
	su = st
jp:
	CH = *(*int32)(unsafe.Add(a, uint32(j)))
	hV = CH + su*12
	*(*int32)(unsafe.Add(a, uint32(hV))) = -1
	*(*int32)(unsafe.Add(a, uint32(hV)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = 1
	c9 = *(*int32)(unsafe.Add(a, uint32(W)))
	CI = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	if uint32(CI) <= 15 {
		goto jq
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto a0
	}
	hW = *(*int32)(unsafe.Add(a, uint32(da)+4))
	hX = (0-hW)&7 + hW
	hY = hX + 16
	CK = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if base.B2i32(uint32(CK) < uint32(hY))|base.B2i32(uint32(hY) < uint32(hW)) != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = hY
	if hX != 0 {
		ap = hX
		goto jr
	}
a0:
	m.StepsLeft = b - 1
	CL = Fn2611(m, c9, 16)
	a = m.M
	b = m.StepsLeft
	hZ = CL
js:
	if hZ == 0 {
		goto k
	}
	ap = hZ
jr:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = db
	*(*uint16)(unsafe.Add(a, uint32(ap)+8)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25409020
	CM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if CM == db {
		goto jt
	}
	h3 = db
ju:
	if h3&21 != 4 {
		goto a1
	}
	sA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < sA {
		goto jv
	}
jw:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = h3 | 16
a1:
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	sD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h5 < sD {
		goto jx
	}
	sE = 1
	sF = sD<<(uint(sE)%32) | sE
	w8 = base.I64_extend_i32_u(sF) * 12
	if base.I32_wrap_i64(int64(uint64(w8)>>32)) != 0 {
		goto a2
	}
	bH = base.I32_wrap_i64(w8)
	if bH < 0 {
		goto a2
	}
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	CT = *(*int32)(unsafe.Add(a, uint32(dc)+32))
	if uint32(CT) < uint32(bH) {
		goto jy
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if dd == 0 {
		goto a3
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	h7 = (0-h6)&7 + h6
	h8 = h7 + bH
	CV = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	if base.B2i32(uint32(CV) < uint32(h8))|base.B2i32(uint32(h8) < uint32(h6)) != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = h8
	if h7 != 0 {
		ia = h7
		goto jz
	}
a3:
	m.StepsLeft = b - 1
	CW = Fn2611(m, dc, bH)
	a = m.M
	b = m.StepsLeft
	h9 = CW
jA:
	if h9 == 0 {
		goto jB
	}
	ia = h9
jz:
	sG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if sG <= 0 {
		goto a4
	}
	sH = sG * 12
	if sH == 0 {
		goto a4
	}
	CX = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, ia, CX, sH)
a4:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = sF
	*(*int32)(unsafe.Add(a, uint32(j))) = ia
	sI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = sI + 1
	sJ = sI
jC:
	CY = *(*int32)(unsafe.Add(a, uint32(j)))
	ib = CY + sJ*12
	*(*int32)(unsafe.Add(a, uint32(ib))) = -1
	*(*int32)(unsafe.Add(a, uint32(ib)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = 1
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	CZ = *(*int32)(unsafe.Add(a, uint32(de)+32))
	if uint32(CZ) <= 51 {
		goto jD
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df == 0 {
		goto a5
	}
	ic = *(*int32)(unsafe.Add(a, uint32(df)+4))
	id = (0-ic)&7 + ic
	ie = id + 52
	C1 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if base.B2i32(uint32(C1) < uint32(ie))|base.B2i32(uint32(ie) < uint32(ic)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = ie
	if id != 0 {
		t = id
		goto jE
	}
a5:
	m.StepsLeft = b - 1
	C2 = Fn2611(m, de, 52)
	a = m.M
	b = m.StepsLeft
	ig = C2
jF:
	if ig == 0 {
		goto k
	}
	t = ig
jE:
	C3 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	sK = 0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = sK
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(B6)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = C3
	*(*int32)(unsafe.Add(a, uint32(t)+17)) = sK
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+48)) = uint8(B7)
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(t))) = 25407456
	m.G0 = aX + 16
	sL = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if sL == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(sL)))
	if X == 0 {
		goto D
	}
	sM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if sM == 0 {
		goto jG
	}
	aq = sM
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if uint32(t) < uint32(sO) {
		goto jH
	}
	if uint32(t) <= uint32(sO) {
		goto a7
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if sQ != 0 {
		aq = sQ
		goto a6
	}
	ij = aq
	dg = aq + 4
a8:
	m.StepsLeft = b - 1
	aY = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto jI
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iH:
	rf = bA + 1
	if cS != rf {
		re = base.I32_wrap_i64(int64(uint64(w2) >> 32))
		hc = hc + 8
		bA = rf
		goto iG
	}
	goto C
iM:
	s = ay - 1
	goto iJ
iN:
	if s < F {
		goto jJ
	}
	rz = bB
jK:
	*(*int64)(unsafe.Add(a, uint32(rz+s<<3))) = k3
	cX = F + 1
	goto aR
jJ:
	hf = F - s
	hg = hf & 3
	if hg != 0 {
		goto jL
	}
	hi = hf
jM:
	if uint32(s-F) <= 4294967292 {
		goto jN
	}
jO:
	B4 = *(*int32)(unsafe.Add(a, uint32(p)))
	rz = B4
	goto jK
jL:
	rj = hg
	hh = F << 3
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(p)))
	rk = BZ + hh
	rl = 8
	IE = *(*int64)(unsafe.Add(a, uint32(rk-rl)))
	*(*int64)(unsafe.Add(a, uint32(rk))) = IE
	rm = rj - 1
	if rm != 0 {
		rj = rm
		hh = hh - rl
		goto jP
	}
	hi = hf - hg
	goto jM
jN:
	rn = 3
	ro = hi + 4
	bd = hi<<(uint(rn)%32) + s<<(uint(rn)%32) - 32
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(p)))
	rp = B0 + bd
	rq = 32
	rr = 24
	IF = *(*int64)(unsafe.Add(a, uint32(rp+rr)))
	*(*int64)(unsafe.Add(a, uint32(rp+rq))) = IF
	B1 = *(*int32)(unsafe.Add(a, uint32(p)))
	rs = B1 + bd
	rt = 16
	IG = *(*int64)(unsafe.Add(a, uint32(rs+rt)))
	*(*int64)(unsafe.Add(a, uint32(rs+rr))) = IG
	B2 = *(*int32)(unsafe.Add(a, uint32(p)))
	ru = B2 + bd
	rv = 8
	IH = *(*int64)(unsafe.Add(a, uint32(ru+rv)))
	*(*int64)(unsafe.Add(a, uint32(ru+rt))) = IH
	B3 = *(*int32)(unsafe.Add(a, uint32(p)))
	rw = B3 + bd
	II = *(*int64)(unsafe.Add(a, uint32(rw)))
	*(*int64)(unsafe.Add(a, uint32(rw+rv))) = II
	rx = 4
	ry = ro - rx
	if rx < ry {
		ro = ry
		bd = bd - rq
		goto jQ
	}
	goto jO
iO:
	w4 = *(*int64)(unsafe.Add(a, uint32(hj)))
	rB = base.I32_wrap_i64(int64(uint64(w4) >> 32))
	if uint32(rB) < uint32(bC) {
		goto jR
	}
	rC = rB
jS:
	rD = base.I32_wrap_i64(w4)
	if uint32(bD) < uint32(rD) {
		goto jT
	}
	rE = rD
jU:
	*(*int64)(unsafe.Add(a, uint32(hj))) = base.I64_extend_i32_u(rC)<<32 | base.I64_extend_i32_u(rE)
	cX = F
	goto aR
jR:
	rC = bC
	goto jS
jT:
	rE = bD
	goto jU
iP:
	rG = rF
	goto iQ
iR:
	rI = bD
	goto iS
iT:
	if bF&1 != 0 {
		goto jV
	}
	hl = bF
jW:
	if F == s+1 {
		goto j
	}
	rN = hl << 3
	rO = 0
	if rO < ay {
		goto jX
	}
	rP = rO
jY:
	cT = rN + rP<<3
	cU = rN + bE - 8
	rQ = hl + 2
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = *(*int32)(unsafe.Add(a, uint32(p)))
	IK = *(*int64)(unsafe.Add(a, uint32(cU+rR)))
	*(*int64)(unsafe.Add(a, uint32(rR+cT))) = IK
	rS = *(*int32)(unsafe.Add(a, uint32(p)))
	rT = 8
	IL = *(*int64)(unsafe.Add(a, uint32(cU+rS-rT)))
	*(*int64)(unsafe.Add(a, uint32(rS+cT-rT))) = IL
	rU = 16
	rV = 2
	rW = rQ - rV
	if rV < rW {
		cT = cT - rU
		cU = cU - rU
		rQ = rW
		goto jZ
	}
	goto j
jV:
	rJ = bF - 1
	rK = 3
	rL = rJ << (uint(rK) % 32)
	rM = *(*int32)(unsafe.Add(a, uint32(p)))
	IJ = *(*int64)(unsafe.Add(a, uint32(rM+bE+rL)))
	*(*int64)(unsafe.Add(a, uint32(rL+(rM+hk<<(uint(rK)%32))))) = IJ
	hl = rJ
	goto jW
jX:
	rP = ay
	goto jY
iU:
	rY = 0
	if rY < ay {
		goto j0
	}
	rZ = rY
j1:
	r0 = rX
	cV = rZ<<3 + 16
	cW = bE
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(p)))
	r2 = 8
	IM = *(*int64)(unsafe.Add(a, uint32(r1+cW)))
	*(*int64)(unsafe.Add(a, uint32(r1+cV-r2))) = IM
	r3 = *(*int32)(unsafe.Add(a, uint32(p)))
	IN = *(*int64)(unsafe.Add(a, uint32(r3+cW+r2)))
	*(*int64)(unsafe.Add(a, uint32(r3+cV))) = IN
	r4 = 16
	hm = r0 + 2
	if bF&-2 != hm {
		r0 = hm
		cV = cV + r4
		cW = cW + r4
		goto j2
	}
	if bF&1 == 0 {
		goto j
	}
	r5 = hm
	goto iV
j0:
	rZ = ay
	goto j1
iZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iW:
	m.StepsLeft = b - 1
	Ca = Fn2612(m, cY, 12)
	a = m.M
	b = m.StepsLeft
	hr = Ca
	goto iY
i0:
	m.StepsLeft = b - 1
	Ce = Fn4037(m, Cd, hs)
	a = m.M
	b = m.StepsLeft
	sa = Ce
	goto i1
i2:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hu + 1
	Cf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(Cf+hu<<3))) = w6
	goto i5
i3:
	se = hw << 3
	if se != 0 {
		goto j3
	}
j4:
	Ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hx = Ci
	goto i4
j3:
	Ch = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, hv, Ch, se)
	goto j4
k:
	C6 = m.G0
	aA = C6 - 1056
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 8402548
	ii = aA + 32
	m.StepsLeft = b - 1
	Fn3720(m, ii, 8452071, aA+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aA))) = ii
	C7 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, C7, 8631474, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ii
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	m.StepsLeft = b - 1
	Ck = Fn2612(m, c0, 12)
	a = m.M
	b = m.StepsLeft
	hB = Ck
	goto i8
jc:
	C4 = m.G0
	az = C4 - 1056
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 8398187
	ih = az + 32
	m.StepsLeft = b - 1
	Fn3720(m, ih, 8452071, az+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(az))) = ih
	C5 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, C5, 8631474, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ih
	base.Wasm_trap_unreachable()
	for {
	}
i9:
	m.StepsLeft = b - 1
	Co = Fn2612(m, c2, 24)
	a = m.M
	b = m.StepsLeft
	hF = Co
	goto jb
jd:
	m.StepsLeft = b - 1
	Cs = Fn2612(m, c4, 16)
	a = m.M
	b = m.StepsLeft
	hJ = Cs
	goto jf
jg:
	sg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < sg {
		goto j5
	}
	sh = 1
	si = sg<<(uint(sh)%32) | sh
	m.StepsLeft = b - 1
	hK = Fn4037(m, W, si)
	a = m.M
	b = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 0 < hL {
		goto j6
	}
	hM = hL
j7:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = si
	*(*int32)(unsafe.Add(a, uint32(G))) = hK
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = hM + 1
	*(*int64)(unsafe.Add(a, uint32(hK+hM<<3))) = 4785070309113856
j8:
	Cz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	sk = Cz ^ 1
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = sk
	hN = sk
	goto jh
j5:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1
	Cw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(Cw))) = 4785070309113856
	goto j8
j6:
	sj = hL << 3
	if sj != 0 {
		goto j9
	}
ka:
	Cy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hM = Cy
	goto j7
j9:
	Cx = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, hK, Cx, sj)
	goto ka
ji:
	CA = *(*int32)(unsafe.Add(a, uint32(G)))
	sm = sl
	hO = CA
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CB = *(*int32)(unsafe.Add(a, uint32(hO)))
	if uint32(CB) < 65536 {
		goto aW
	}
	sn = sm - 1
	if sn != 0 {
		sm = sn
		hO = hO + 8
		goto kb
	}
	goto jj
jk:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = hP + 1
	su = hP
	goto jp
jo:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jl:
	m.StepsLeft = b - 1
	CD = Fn2612(m, c7, bG)
	a = m.M
	b = m.StepsLeft
	hT = CD
	goto jn
jq:
	m.StepsLeft = b - 1
	CJ = Fn2612(m, c9, 16)
	a = m.M
	b = m.StepsLeft
	hZ = CJ
	goto js
jt:
	sv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < sv {
		goto kc
	}
	sw = 1
	sx = sv<<(uint(sw)%32) | sw
	m.StepsLeft = b - 1
	h0 = Fn4037(m, W, sx)
	a = m.M
	b = m.StepsLeft
	h1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < h1 {
		goto kd
	}
	h2 = h1
ke:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = sx
	*(*int32)(unsafe.Add(a, uint32(h))) = h0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h2 + 1
	*(*int64)(unsafe.Add(a, uint32(h0+h2<<3))) = 4785070309113856
kf:
	CQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	sz = CQ ^ 1
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = sz
	h3 = sz
	goto ju
kc:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	CN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(CN))) = 4785070309113856
	goto kf
kd:
	sy = h1 << 3
	if sy != 0 {
		goto kg
	}
kh:
	CP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h2 = CP
	goto ke
kg:
	CO = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, h0, CO, sy)
	goto kh
jv:
	CR = *(*int32)(unsafe.Add(a, uint32(h)))
	sB = sA
	h4 = CR
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CS = *(*int32)(unsafe.Add(a, uint32(h4)))
	if uint32(CS) < 65536 {
		goto a1
	}
	sC = sB - 1
	if sC != 0 {
		sB = sC
		h4 = h4 + 8
		goto ki
	}
	goto jw
jx:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h5 + 1
	sJ = h5
	goto jC
jB:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	m.StepsLeft = b - 1
	CU = Fn2612(m, dc, bH)
	a = m.M
	b = m.StepsLeft
	h9 = CU
	goto jA
jD:
	m.StepsLeft = b - 1
	C0 = Fn2612(m, de, 52)
	a = m.M
	b = m.StepsLeft
	ig = C0
	goto jF
D:
	De = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if De == 1 {
		goto kj
	}
kk:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+40))
	il = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	sY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if il < sY {
		goto kl
	}
	Do = *(*int32)(unsafe.Add(a, uint32(g)+36))
	sZ = 1
	s0 = sY<<(uint(sZ)%32) | sZ
	m.StepsLeft = b - 1
	im = Fn11164(m, Do, s0, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	in = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 0 < in {
		goto km
	}
	io = in
kn:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = s0
	*(*int32)(unsafe.Add(a, uint32(ab))) = im
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = io + 1
	ip = im + io<<3
ko:
	*(*int32)(unsafe.Add(a, uint32(ip))) = t
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = 0
	goto eF
a7:
	goto D
jG:
	sN = X + 4
	ij = sN
	dg = sN
	goto a8
jH:
	sP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if sP != 0 {
		aq = sP
		goto a6
	}
	ij = aq
	dg = aq
	goto a8
jI:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ij
	*(*int64)(unsafe.Add(a, uint32(aY))) = 0
	C8 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = C8
	*(*int32)(unsafe.Add(a, uint32(dg))) = aY
	C9 = *(*int32)(unsafe.Add(a, uint32(X)))
	sR = *(*int32)(unsafe.Add(a, uint32(C9)))
	if sR != 0 {
		goto kp
	}
	sS = aY
kq:
	Db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	Fn3977(m, Db, sS)
	a = m.M
	b = m.StepsLeft
	Dc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	sT = 1
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Dc + sT
	Dd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Dd + sT
	goto a7
kp:
	*(*int32)(unsafe.Add(a, uint32(X))) = sR
	Da = *(*int32)(unsafe.Add(a, uint32(dg)))
	sS = Da
	goto kq
kj:
	Df = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ik = *(*int32)(unsafe.Add(a, uint32(Df)+16))
	sU = 0
	Dg = *(*int32)(unsafe.Add(a, uint32(ik)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(Dg)+20))
	Dh = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if sU < Dh {
		goto kr
	}
ks:
	m.StepsLeft = b - 1
	Dk = Fn3887(m, sV, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Dl = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Dm, t)
	a = m.M
	b = m.StepsLeft
	goto kk
kr:
	sW = sU
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Di = Fn3887(m, sV, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	sX = sW + 1
	Dj = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if sX < Dj {
		sW = sX
		goto kt
	}
	goto ks
kl:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = il + 1
	Dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	ip = Dn + il<<3
	goto ko
km:
	s1 = in << 3
	if s1 != 0 {
		goto ku
	}
kv:
	Dq = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	io = Dq
	goto kn
ku:
	Dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	base.MemoryCopy(m, im, Dp, s1)
	goto kv
eI:
	s6 = bI + 1
	if di != s6 {
		s5 = base.I32_wrap_i64(int64(uint64(w9) >> 32))
		iq = iq + 8
		bI = s6
		goto eH
	}
	goto t
eN:
	u = aB - 1
	goto eK
eO:
	if u < H {
		goto kw
	}
	tq = bJ
kx:
	*(*int64)(unsafe.Add(a, uint32(tq+u<<3))) = k4
	dn = H + 1
	goto ak
kw:
	it = H - u
	iu = it & 3
	if iu != 0 {
		goto ky
	}
	iw = it
kz:
	if uint32(u-H) <= 4294967292 {
		goto kA
	}
kB:
	Dx = *(*int32)(unsafe.Add(a, uint32(f)))
	tq = Dx
	goto kx
ky:
	ta = iu
	iv = H << 3
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(f)))
	tb = Ds + iv
	tc = 8
	IP = *(*int64)(unsafe.Add(a, uint32(tb-tc)))
	*(*int64)(unsafe.Add(a, uint32(tb))) = IP
	td = ta - 1
	if td != 0 {
		ta = td
		iv = iv - tc
		goto kC
	}
	iw = it - iu
	goto kz
kA:
	te = 3
	tf = iw + 4
	bf = iw<<(uint(te)%32) + u<<(uint(te)%32) - 32
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(f)))
	tg = Dt + bf
	th = 32
	ti = 24
	IQ = *(*int64)(unsafe.Add(a, uint32(tg+ti)))
	*(*int64)(unsafe.Add(a, uint32(tg+th))) = IQ
	Du = *(*int32)(unsafe.Add(a, uint32(f)))
	tj = Du + bf
	tk = 16
	IR = *(*int64)(unsafe.Add(a, uint32(tj+tk)))
	*(*int64)(unsafe.Add(a, uint32(tj+ti))) = IR
	Dv = *(*int32)(unsafe.Add(a, uint32(f)))
	tl = Dv + bf
	tm = 8
	IS = *(*int64)(unsafe.Add(a, uint32(tl+tm)))
	*(*int64)(unsafe.Add(a, uint32(tl+tk))) = IS
	Dw = *(*int32)(unsafe.Add(a, uint32(f)))
	tn = Dw + bf
	IT = *(*int64)(unsafe.Add(a, uint32(tn)))
	*(*int64)(unsafe.Add(a, uint32(tn+tm))) = IT
	to = 4
	tp = tf - to
	if to < tp {
		tf = tp
		bf = bf - th
		goto kD
	}
	goto kB
eP:
	xb = *(*int64)(unsafe.Add(a, uint32(ix)))
	ts = base.I32_wrap_i64(int64(uint64(xb) >> 32))
	if uint32(ts) < uint32(bK) {
		goto kE
	}
	tt = ts
kF:
	tu = base.I32_wrap_i64(xb)
	if uint32(bL) < uint32(tu) {
		goto kG
	}
	tv = tu
kH:
	*(*int64)(unsafe.Add(a, uint32(ix))) = base.I64_extend_i32_u(tt)<<32 | base.I64_extend_i32_u(tv)
	dn = H
	goto ak
kE:
	tt = bK
	goto kF
kG:
	tv = bL
	goto kH
eQ:
	tx = tw
	goto eR
eS:
	tz = bL
	goto eT
eU:
	if bN&1 != 0 {
		goto kI
	}
	iz = bN
kJ:
	if H == u+1 {
		goto i
	}
	tE = iz << 3
	tF = 0
	if tF < aB {
		goto kK
	}
	tG = tF
kL:
	dj = tE + tG<<3
	dk = tE + bM - 8
	tH = iz + 2
kM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(f)))
	IV = *(*int64)(unsafe.Add(a, uint32(dk+tI)))
	*(*int64)(unsafe.Add(a, uint32(tI+dj))) = IV
	tJ = *(*int32)(unsafe.Add(a, uint32(f)))
	tK = 8
	IW = *(*int64)(unsafe.Add(a, uint32(dk+tJ-tK)))
	*(*int64)(unsafe.Add(a, uint32(tJ+dj-tK))) = IW
	tL = 16
	tM = 2
	tN = tH - tM
	if tM < tN {
		dj = dj - tL
		dk = dk - tL
		tH = tN
		goto kM
	}
	goto i
kI:
	tA = bN - 1
	tB = 3
	tC = tA << (uint(tB) % 32)
	tD = *(*int32)(unsafe.Add(a, uint32(f)))
	IU = *(*int64)(unsafe.Add(a, uint32(tD+bM+tC)))
	*(*int64)(unsafe.Add(a, uint32(tC+(tD+iy<<(uint(tB)%32))))) = IU
	iz = tA
	goto kJ
kK:
	tG = aB
	goto kL
eV:
	tP = 0
	if tP < aB {
		goto kN
	}
	tQ = tP
kO:
	tR = tO
	dl = tQ<<3 + 16
	dm = bM
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = *(*int32)(unsafe.Add(a, uint32(f)))
	tT = 8
	IX = *(*int64)(unsafe.Add(a, uint32(tS+dm)))
	*(*int64)(unsafe.Add(a, uint32(tS+dl-tT))) = IX
	tU = *(*int32)(unsafe.Add(a, uint32(f)))
	IY = *(*int64)(unsafe.Add(a, uint32(tU+dm+tT)))
	*(*int64)(unsafe.Add(a, uint32(tU+dl))) = IY
	tV = 16
	iA = tR + 2
	if bN&-2 != iA {
		tR = iA
		dl = dl + tV
		dm = dm + tV
		goto kP
	}
	if bN&1 == 0 {
		goto i
	}
	tW = iA
	goto eW
kN:
	tQ = aB
	goto kO
e:
	EZ = m.G0
	aE = EZ - 1056
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 8402548
	jV = aE + 32
	m.StepsLeft = b - 1
	Fn3720(m, jV, 8452071, aE+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aE))) = jV
	E0 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, E0, 8631474, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = jV
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.StepsLeft = b - 1
	DD = Fn2612(m, do, 12)
	a = m.M
	b = m.StepsLeft
	iG = DD
	goto eZ
kQ:
	EX = m.G0
	aD = EX - 1056
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 8398187
	jU = aD + 32
	m.StepsLeft = b - 1
	Fn3720(m, jU, 8452071, aD+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aD))) = jU
	EY = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, EY, 8631474, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = jU
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	EV = m.G0
	aC = EV - 1056
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 8398187
	jT = aC + 32
	m.StepsLeft = b - 1
	Fn3720(m, jT, 8452071, aC+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aC))) = jT
	EW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, EW, 8631474, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = jT
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.StepsLeft = b - 1
	DH = Fn2612(m, dq, 24)
	a = m.M
	b = m.StepsLeft
	iK = DH
	goto e2
e4:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	DL = *(*int32)(unsafe.Add(a, uint32(ds)+32))
	if uint32(DL) <= 1 {
		goto kR
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if dt == 0 {
		goto a9
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	iN = (0-iM)&7 + iM
	iO = iN + 2
	DN = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if base.B2i32(uint32(DN) < uint32(iO))|base.B2i32(uint32(iO) < uint32(iM)) != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = iO
	if iN != 0 {
		iQ = iN
		goto kS
	}
a9:
	m.StepsLeft = b - 1
	DO = Fn2611(m, ds, 2)
	a = m.M
	b = m.StepsLeft
	iP = DO
kT:
	if iP == 0 {
		goto kQ
	}
	iQ = iP
kS:
	*(*int32)(unsafe.Add(a, uint32(l))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if iR < t2 {
		goto kU
	}
	iS = 1
	iT = t2<<(uint(iS)%32) | iS
	bO = iT << (uint(iS) % 32)
	if 0 <= bO|iT {
		goto kV
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	m.StepsLeft = b - 1
	DM = Fn2612(m, ds, 2)
	a = m.M
	b = m.StepsLeft
	iP = DM
	goto kT
ba:
	DV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	DW = *(*int32)(unsafe.Add(a, uint32(l)))
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	DX = *(*int32)(unsafe.Add(a, uint32(dw)+32))
	if uint32(DX) <= 11 {
		goto kW
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto bb
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	i0 = (0-iZ)&7 + iZ
	i1 = i0 + 12
	DZ = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if base.B2i32(uint32(DZ) < uint32(i1))|base.B2i32(uint32(i1) < uint32(iZ)) != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = i1
	if i0 != 0 {
		bP = i0
		goto kX
	}
bb:
	m.StepsLeft = b - 1
	D0 = Fn2611(m, dw, 12)
	a = m.M
	b = m.StepsLeft
	i2 = D0
kY:
	if i2 == 0 {
		goto e
	}
	bP = i2
kX:
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = DV
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = DW
	*(*int32)(unsafe.Add(a, uint32(bP))) = 25409348
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i3 < t8 {
		goto kZ
	}
	t9 = 1
	ua = t8<<(uint(t9)%32) | t9
	xd = base.I64_extend_i32_u(ua) * 12
	if base.I32_wrap_i64(int64(uint64(xd)>>32)) != 0 {
		goto bc
	}
	bQ = base.I32_wrap_i64(xd)
	if bQ < 0 {
		goto bc
	}
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	D1 = *(*int32)(unsafe.Add(a, uint32(dy)+32))
	if uint32(D1) < uint32(bQ) {
		goto k0
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz == 0 {
		goto bd
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	i5 = (0-i4)&7 + i4
	i6 = i5 + bQ
	D3 = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if base.B2i32(uint32(D3) < uint32(i6))|base.B2i32(uint32(i6) < uint32(i4)) != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = i6
	if i5 != 0 {
		i8 = i5
		goto k1
	}
bd:
	m.StepsLeft = b - 1
	D4 = Fn2611(m, dy, bQ)
	a = m.M
	b = m.StepsLeft
	i7 = D4
k2:
	if i7 == 0 {
		goto k3
	}
	i8 = i7
k1:
	ub = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ub <= 0 {
		goto be
	}
	uc = ub * 12
	if uc == 0 {
		goto be
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, i8, D5, uc)
be:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ua
	*(*int32)(unsafe.Add(a, uint32(d))) = i8
	ud = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ud + 1
	ue = ud
k4:
	D6 = *(*int32)(unsafe.Add(a, uint32(d)))
	i9 = D6 + ue*12
	*(*int32)(unsafe.Add(a, uint32(i9))) = -1
	*(*int32)(unsafe.Add(a, uint32(i9)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(i9)+4)) = 0
	goto at
kU:
	t3 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iR + t3
	*(*uint16)(unsafe.Add(a, uint32(iQ+iR<<(uint(t3)%32)))) = uint16(iL)
	goto ba
k5:
	t6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t7 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t6 + t7
	DU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*uint16)(unsafe.Add(a, uint32(DU+t6<<(uint(t7)%32)))) = uint16(iL)
	goto ba
k6:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kV:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	DP = *(*int32)(unsafe.Add(a, uint32(du)+32))
	if uint32(DP) < uint32(bO) {
		goto k7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto bf
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	iV = (0-iU)&7 + iU
	iW = iV + bO
	DR = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if base.B2i32(uint32(DR) < uint32(iW))|base.B2i32(uint32(iW) < uint32(iU)) != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = iW
	if iV != 0 {
		iY = iV
		goto k8
	}
bf:
	m.StepsLeft = b - 1
	DS = Fn2611(m, du, bO)
	a = m.M
	b = m.StepsLeft
	iX = DS
k9:
	if iX == 0 {
		goto k6
	}
	iY = iX
k8:
	t4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if t4 <= 0 {
		goto bg
	}
	t5 = t4 << 1
	if t5 == 0 {
		goto bg
	}
	DT = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, iY, DT, t5)
bg:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = iT
	*(*int32)(unsafe.Add(a, uint32(l))) = iY
	goto k5
k7:
	m.StepsLeft = b - 1
	DQ = Fn2612(m, du, bO)
	a = m.M
	b = m.StepsLeft
	iX = DQ
	goto k9
kW:
	m.StepsLeft = b - 1
	DY = Fn2612(m, dw, 12)
	a = m.M
	b = m.StepsLeft
	i2 = DY
	goto kY
kZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i3 + 1
	ue = i3
	goto k4
k3:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k0:
	m.StepsLeft = b - 1
	D2 = Fn2612(m, dy, bQ)
	a = m.M
	b = m.StepsLeft
	i7 = D2
	goto k2
e8:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	m.StepsLeft = b - 1
	D8 = Fn2612(m, dA, 12)
	a = m.M
	b = m.StepsLeft
	jd = D8
	goto e7
e9:
	m.StepsLeft = b - 1
	Ec = Fn4037(m, Eb, je)
	a = m.M
	b = m.StepsLeft
	uf = Ec
	goto fa
fb:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jg + 1
	Ed = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(Ed+jg<<3))) = xe
	goto fe
fc:
	uj = ji << 3
	if uj != 0 {
		goto la
	}
lb:
	Eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jj = Eg
	goto fd
la:
	Ef = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, jh, Ef, uj)
	goto lb
ff:
	m.StepsLeft = b - 1
	Ei = Fn2612(m, dC, 16)
	a = m.M
	b = m.StepsLeft
	jn = Ei
	goto fh
fi:
	uk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < uk {
		goto lc
	}
	ul = 1
	um = uk<<(uint(ul)%32) | ul
	m.StepsLeft = b - 1
	jo = Fn4037(m, C, um)
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < jp {
		goto ld
	}
	jq = jp
le:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = um
	*(*int32)(unsafe.Add(a, uint32(i))) = jo
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jq + 1
	*(*int64)(unsafe.Add(a, uint32(jo+jq<<3))) = 4785070309113856
lf:
	Ep = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	uo = Ep ^ 1
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = uo
	jr = uo
	goto fj
lc:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	Em = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(Em))) = 4785070309113856
	goto lf
ld:
	un = jp << 3
	if un != 0 {
		goto lg
	}
lh:
	Eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jq = Eo
	goto le
lg:
	En = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, jo, En, un)
	goto lh
fk:
	Eq = *(*int32)(unsafe.Add(a, uint32(i)))
	uq = up
	js = Eq
li:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Er = *(*int32)(unsafe.Add(a, uint32(js)))
	if uint32(Er) < 65536 {
		goto ap
	}
	ur = uq - 1
	if ur != 0 {
		uq = ur
		js = js + 8
		goto li
	}
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jt + 1
	Es = *(*int32)(unsafe.Add(a, uint32(d)))
	ut = Es + jt*12
	*(*int32)(unsafe.Add(a, uint32(ut)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(ut))) = 8589934591
	goto at
fq:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	m.StepsLeft = b - 1
	Eu = Fn2612(m, dF, bR)
	a = m.M
	b = m.StepsLeft
	jx = Eu
	goto fp
fr:
	m.StepsLeft = b - 1
	EA = Fn2612(m, dH, 16)
	a = m.M
	b = m.StepsLeft
	jC = EA
	goto ft
fu:
	uA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < uA {
		goto lj
	}
	uB = 1
	uC = uA<<(uint(uB)%32) | uB
	m.StepsLeft = b - 1
	jD = Fn4037(m, C, uC)
	a = m.M
	b = m.StepsLeft
	jE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < jE {
		goto lk
	}
	jF = jE
ll:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = uC
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = jF + 1
	*(*int64)(unsafe.Add(a, uint32(jD+jF<<3))) = 4785070309113856
lm:
	EH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	uE = EH ^ 1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = uE
	jG = uE
	goto fv
lj:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	EE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(EE))) = 4785070309113856
	goto lm
lk:
	uD = jE << 3
	if uD != 0 {
		goto ln
	}
lo:
	EG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jF = EG
	goto ll
ln:
	EF = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, jD, EF, uD)
	goto lo
fw:
	EI = *(*int32)(unsafe.Add(a, uint32(f)))
	uG = uF
	jH = EI
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(jH)))
	if uint32(EJ) < 65536 {
		goto av
	}
	uH = uG - 1
	if uH != 0 {
		uG = uH
		jH = jH + 8
		goto lp
	}
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jI + 1
	uO = jI
	goto fD
fC:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	m.StepsLeft = b - 1
	EL = Fn2612(m, dK, bS)
	a = m.M
	b = m.StepsLeft
	jM = EL
	goto fB
fE:
	m.StepsLeft = b - 1
	ER = Fn2612(m, dM, 52)
	a = m.M
	b = m.StepsLeft
	jS = ER
	goto fG
u:
	E7 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if E7 == 1 {
		goto lq
	}
lr:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+40))
	jY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if jY < u3 {
		goto ls
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(g)+36))
	u4 = 1
	u5 = u3<<(uint(u4)%32) | u4
	m.StepsLeft = b - 1
	jZ = Fn11164(m, Fh, u5, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	j0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 0 < j0 {
		goto lt
	}
	j1 = j0
lu:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = u5
	*(*int32)(unsafe.Add(a, uint32(ad))) = jZ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j1 + 1
	j2 = jZ + j1<<3
lv:
	*(*int32)(unsafe.Add(a, uint32(j2))) = v
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = 0
	u7 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if u7 != 0 {
		dh = u7
		goto eG
	}
	goto r
aB:
	goto u
fH:
	uS = Y + 4
	jW = uS
	dO = uS
	goto aC
fI:
	uU = *(*int32)(unsafe.Add(a, uint32(as)))
	if uU != 0 {
		as = uU
		goto aA
	}
	jW = as
	dO = as
	goto aC
fJ:
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = jW
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	E1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = E1
	*(*int32)(unsafe.Add(a, uint32(dO))) = aZ
	E2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	uW = *(*int32)(unsafe.Add(a, uint32(E2)))
	if uW != 0 {
		goto lw
	}
	uX = aZ
lx:
	E4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	Fn3977(m, E4, uX)
	a = m.M
	b = m.StepsLeft
	E5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	uY = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = E5 + uY
	E6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = E6 + uY
	goto aB
lw:
	*(*int32)(unsafe.Add(a, uint32(Y))) = uW
	E3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	uX = E3
	goto lx
lq:
	E8 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	jX = *(*int32)(unsafe.Add(a, uint32(E8)+16))
	uZ = 0
	E9 = *(*int32)(unsafe.Add(a, uint32(jX)+8))
	u0 = *(*int32)(unsafe.Add(a, uint32(E9)+20))
	Fa = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if uZ < Fa {
		goto ly
	}
lz:
	m.StepsLeft = b - 1
	Fd = Fn3887(m, u0, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Fe = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Ff, v)
	a = m.M
	b = m.StepsLeft
	goto lr
ly:
	u1 = uZ
lA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fb = Fn3887(m, u0, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	u2 = u1 + 1
	Fc = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if u2 < Fc {
		u1 = u2
		goto lA
	}
	goto lz
ls:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = jY + 1
	Fg = *(*int32)(unsafe.Add(a, uint32(ad)))
	j2 = Fg + jY<<3
	goto lv
lt:
	u6 = j0 << 3
	if u6 != 0 {
		goto lB
	}
lC:
	Fj = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	j1 = Fj
	goto lu
lB:
	Fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	base.MemoryCopy(m, jZ, Fi, u6)
	goto lC
hN:
	dP = 0
	goto hQ
hO:
	j4 = j3
	va = j3
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(U)))
	vb = Fm + j4
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	vc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if j5 < vc {
		goto lE
	}
	I1 = *(*int64)(unsafe.Add(a, uint32(vb)))
	Fo = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	vd = 1
	ve = vc<<(uint(vd)%32) | vd
	m.StepsLeft = b - 1
	j6 = Fn4037(m, Fo, ve)
	a = m.M
	b = m.StepsLeft
	j7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 0 < j7 {
		goto lF
	}
	j8 = j7
lG:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ve
	*(*int32)(unsafe.Add(a, uint32(L))) = j6
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j8 + 1
	*(*int64)(unsafe.Add(a, uint32(j6+j8<<3))) = I1
lH:
	vg = va + 1
	Fr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(vg) < uint32(Fr) {
		j4 = j4 + 8
		va = vg
		goto lD
	}
	goto hP
lE:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j5 + 1
	Fn = *(*int32)(unsafe.Add(a, uint32(L)))
	I0 = *(*int64)(unsafe.Add(a, uint32(vb)))
	*(*int64)(unsafe.Add(a, uint32(Fn+j5<<3))) = I0
	goto lH
lF:
	vf = j7 << 3
	if vf != 0 {
		goto lI
	}
lJ:
	Fq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j8 = Fq
	goto lG
lI:
	Fp = *(*int32)(unsafe.Add(a, uint32(L)))
	base.MemoryCopy(m, j6, Fp, vf)
	goto lJ
hR:
	Fs = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Fs == 1 {
		goto lK
	}
lL:
	vl = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = vl
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(vl)))
	Fz = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	if uint32(Fz) <= 11 {
		goto lM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if dR == 0 {
		goto bh
	}
	ka = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	kb = (0-ka)&7 + ka
	kc = kb + 12
	FB = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if base.B2i32(uint32(FB) < uint32(kc))|base.B2i32(uint32(kc) < uint32(ka)) != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = kc
	if kb != 0 {
		w = kb
		goto lN
	}
bh:
	m.StepsLeft = b - 1
	FC = Fn2611(m, dQ, 12)
	a = m.M
	b = m.StepsLeft
	kd = FC
lO:
	if kd == 0 {
		goto lP
	}
	w = kd
lN:
	FD = *(*int32)(unsafe.Add(a, uint32(c+368)))
	ke = *(*int32)(unsafe.Add(a, uint32(c+352)))
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = kf
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ke
	*(*int32)(unsafe.Add(a, uint32(w))) = kf
	if kf < ke {
		goto lQ
	}
	vm = 0
lR:
	*(*int32)(unsafe.Add(a, uint32(w))) = vm
	kg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	vn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if kg < vn {
		goto lS
	}
	FG = *(*int32)(unsafe.Add(a, uint32(c)+368))
	vo = 1
	vp = vn<<(uint(vo)%32) | vo
	m.StepsLeft = b - 1
	kh = Fn11164(m, FG, vp, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	ki = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < ki {
		goto lT
	}
	kj = ki
lU:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = vp
	*(*int32)(unsafe.Add(a, uint32(w))) = kh
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = kj + 1
	*(*int64)(unsafe.Add(a, uint32(kh+kj<<3))) = 246286309710848
lV:
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if FJ == 1 {
		goto lW
	}
	vB = 0
	F5 = m.G0
	kn = F5 - 32
	m.G0 = kn
	vC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if vC == -1 {
		goto lX
	}
	vD = vC
lY:
	vE = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	vF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if vF == -1 {
		goto lZ
	}
	vG = vF
l0:
	dW = 0
	m.StepsLeft = b - 1
	vH = Fn4101(m, kn+12, dW, l2, l1, vD, vG, dW, dW)
	a = m.M
	b = m.StepsLeft
	F8 = *(*int32)(unsafe.Add(a, uint32(vH)+4))
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	ko = Fn4034(m, vE, w, vB, F8, F9)
	a = m.M
	b = m.StepsLeft
	vI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if vI == dW {
		goto bi
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	if vJ == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn4053(m, vJ, ko)
	a = m.M
	b = m.StepsLeft
bi:
	Ga = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Ga == 1 {
		goto l1
	}
l2:
	m.StepsLeft = b - 1
	Gh = Fn4100(m, vH, l1, ko)
	a = m.M
	b = m.StepsLeft
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	kp = Fn4034(m, vE, dP, vB, Gh, Gi)
	a = m.M
	b = m.StepsLeft
	vK = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if vK == 0 {
		goto bj
	}
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	if vL == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4053(m, vL, kp)
	a = m.M
	b = m.StepsLeft
bj:
	Gj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Gj == 1 {
		goto l3
	}
l4:
	m.G0 = kn + 32
	vM = kp
l5:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+40))
	kq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if kq < vN {
		goto l6
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(g)+36))
	vO = 1
	vP = vN<<(uint(vO)%32) | vO
	m.StepsLeft = b - 1
	kr = Fn11164(m, Gr, vP, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	ks = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if 0 < ks {
		goto l7
	}
	kt = ks
l8:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = vP
	*(*int32)(unsafe.Add(a, uint32(ae))) = kr
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kt + 1
	ku = kr + kt<<3
l9:
	*(*int32)(unsafe.Add(a, uint32(ku))) = vM
	*(*int32)(unsafe.Add(a, uint32(ku)+4)) = 0
	goto hS
lK:
	Ft = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	j9 = *(*int32)(unsafe.Add(a, uint32(Ft)+16))
	vh = 0
	Fu = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	vi = *(*int32)(unsafe.Add(a, uint32(Fu)+20))
	Fv = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if vh < Fv {
		goto ma
	}
mb:
	m.StepsLeft = b - 1
	Fy = Fn3887(m, vi, 8445060, 26)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, Fy)
	a = m.M
	b = m.StepsLeft
	goto lL
ma:
	vj = vh
mc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fw = Fn3887(m, vi, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	vk = vj + 1
	Fx = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if vk < Fx {
		vj = vk
		goto mc
	}
	goto mb
lP:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lM:
	m.StepsLeft = b - 1
	FA = Fn2612(m, dQ, 12)
	a = m.M
	b = m.StepsLeft
	kd = FA
	goto lO
lQ:
	m.StepsLeft = b - 1
	FE = Fn4037(m, FD, ke)
	a = m.M
	b = m.StepsLeft
	vm = FE
	goto lR
lS:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = kg + 1
	FF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(FF+kg<<3))) = 246286309710848
	goto lV
lT:
	vq = ki << 3
	if vq != 0 {
		goto md
	}
me:
	FI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kj = FI
	goto lU
md:
	FH = *(*int32)(unsafe.Add(a, uint32(w)))
	base.MemoryCopy(m, kh, FH, vq)
	goto me
lW:
	FK = m.G0
	kk = FK - 32
	m.G0 = kk
	vr = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	kl = Fn4034(m, vr, dP, 1, l2, FL)
	a = m.M
	b = m.StepsLeft
	vs = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if vs == 0 {
		goto bk
	}
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	if vt == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn4053(m, vt, kl)
	a = m.M
	b = m.StepsLeft
bk:
	FM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if FM == 1 {
		goto mf
	}
mg:
	vu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if vu == -1 {
		goto mh
	}
	vv = vu
mi:
	vw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if vw == -1 {
		goto mj
	}
	vx = vw
mk:
	bT = 0
	m.StepsLeft = b - 1
	vy = Fn4101(m, kk+12, bT, kl, l1, vv, vx, bT, bT)
	a = m.M
	b = m.StepsLeft
	FV = *(*int32)(unsafe.Add(a, uint32(vy)+4))
	FW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	km = Fn4034(m, vr, w, bT, FV, FW)
	a = m.M
	b = m.StepsLeft
	vz = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if vz == bT {
		goto bl
	}
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	if vA == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn4053(m, vA, km)
	a = m.M
	b = m.StepsLeft
bl:
	FX = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if FX == 1 {
		goto ml
	}
mm:
	m.StepsLeft = b - 1
	F4 = Fn4100(m, vy, l1, km)
	a = m.M
	b = m.StepsLeft
	m.G0 = kk + 32
	vM = F4
	goto l5
mf:
	FN = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	FO = *(*int32)(unsafe.Add(a, uint32(FN)+16))
	m.StepsLeft = b - 1
	FP = Fn4127(m, FO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	FQ = Fn3887(m, FP, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	FR = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+8))
	m.StepsLeft = b - 1
	Fn4070(m, FS, kl)
	a = m.M
	b = m.StepsLeft
	goto mg
mh:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= dS {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dS + 1
mo:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dS
	vv = dS
	goto mi
mn:
	FT = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(FT)
	goto mo
mj:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= dT {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dT + 1
mq:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dT
	vx = dT
	goto mk
mp:
	FU = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(FU)
	goto mq
ml:
	FY = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+16))
	m.StepsLeft = b - 1
	F0 = Fn4127(m, FZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	F1 = Fn3887(m, F0, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	F2 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+8))
	m.StepsLeft = b - 1
	Fn4070(m, F3, km)
	a = m.M
	b = m.StepsLeft
	goto mm
lX:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= dU {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dU + 1
ms:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dU
	vD = dU
	goto lY
mr:
	F6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(F6)
	goto ms
lZ:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= dV {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dV + 1
mu:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dV
	vG = dV
	goto l0
mt:
	F7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(F7)
	goto mu
l1:
	Gb = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+16))
	m.StepsLeft = b - 1
	Gd = Fn4127(m, Gc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ge = Fn3887(m, Gd, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Gf = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Gg, ko)
	a = m.M
	b = m.StepsLeft
	goto l2
l3:
	Gk = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+16))
	m.StepsLeft = b - 1
	Gm = Fn4127(m, Gl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Gn = Fn3887(m, Gm, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Go = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Gp, kp)
	a = m.M
	b = m.StepsLeft
	goto l4
l6:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kq + 1
	Gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	ku = Gq + kq<<3
	goto l9
l7:
	vQ = ks << 3
	if vQ != 0 {
		goto mv
	}
mw:
	Gt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	kt = Gt
	goto l8
mv:
	Gs = *(*int32)(unsafe.Add(a, uint32(ae)))
	base.MemoryCopy(m, kr, Gs, vQ)
	goto mw
hT:
	dX = 0
	goto hW
hU:
	kw = kv
	vT = kv
mx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(T)))
	vU = Gw + kw
	kx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if kx < vV {
		goto my
	}
	I3 = *(*int64)(unsafe.Add(a, uint32(vU)))
	Gy = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	vW = 1
	vX = vV<<(uint(vW)%32) | vW
	m.StepsLeft = b - 1
	ky = Fn4037(m, Gy, vX)
	a = m.M
	b = m.StepsLeft
	kz = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if 0 < kz {
		goto mz
	}
	kA = kz
mA:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = vX
	*(*int32)(unsafe.Add(a, uint32(N))) = ky
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = kA + 1
	*(*int64)(unsafe.Add(a, uint32(ky+kA<<3))) = I3
mB:
	vZ = vT + 1
	GB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(vZ) < uint32(GB) {
		kw = kw + 8
		vT = vZ
		goto mx
	}
	goto hV
my:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = kx + 1
	Gx = *(*int32)(unsafe.Add(a, uint32(N)))
	I2 = *(*int64)(unsafe.Add(a, uint32(vU)))
	*(*int64)(unsafe.Add(a, uint32(Gx+kx<<3))) = I2
	goto mB
mz:
	vY = kz << 3
	if vY != 0 {
		goto mC
	}
mD:
	GA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kA = GA
	goto mA
mC:
	Gz = *(*int32)(unsafe.Add(a, uint32(N)))
	base.MemoryCopy(m, ky, Gz, vY)
	goto mD
hX:
	GC = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if GC == 1 {
		goto mE
	}
mF:
	v4 = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = v4
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 1
	dY = *(*int32)(unsafe.Add(a, uint32(v4)))
	GJ = *(*int32)(unsafe.Add(a, uint32(dY)+32))
	if uint32(GJ) <= 11 {
		goto mG
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto bm
	}
	kC = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	kD = (0-kC)&7 + kC
	kE = kD + 12
	GL = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	if base.B2i32(uint32(GL) < uint32(kE))|base.B2i32(uint32(kE) < uint32(kC)) != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = kE
	if kD != 0 {
		x = kD
		goto mH
	}
bm:
	m.StepsLeft = b - 1
	GM = Fn2611(m, dY, 12)
	a = m.M
	b = m.StepsLeft
	kF = GM
mI:
	if kF == 0 {
		goto mJ
	}
	x = kF
mH:
	GN = *(*int32)(unsafe.Add(a, uint32(c+368)))
	kG = *(*int32)(unsafe.Add(a, uint32(c+352)))
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = kH
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(x))) = kH
	if kH < kG {
		goto mK
	}
	v5 = 0
mL:
	*(*int32)(unsafe.Add(a, uint32(x))) = v5
	kI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	v6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if kI < v6 {
		goto mM
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	v7 = 1
	v8 = v6<<(uint(v7)%32) | v7
	m.StepsLeft = b - 1
	kJ = Fn11164(m, GQ, v8, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	kK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < kK {
		goto mN
	}
	kL = kK
mO:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v8
	*(*int32)(unsafe.Add(a, uint32(x))) = kJ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = kL + 1
	*(*int64)(unsafe.Add(a, uint32(kJ+kL<<3))) = 241888263198720
mP:
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if GT == 1 {
		goto mQ
	}
	wl = 0
	Hg = m.G0
	kP = Hg - 32
	m.G0 = kP
	wm = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	kQ = Fn4034(m, wm, dX, wl, l2, Hh)
	a = m.M
	b = m.StepsLeft
	wn = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if wn == wl {
		goto bn
	}
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	if wo == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn4053(m, wo, kQ)
	a = m.M
	b = m.StepsLeft
bn:
	Hi = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Hi == 1 {
		goto mR
	}
mS:
	wp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if wp == -1 {
		goto mT
	}
	wq = wp
mU:
	wr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if wr == -1 {
		goto mV
	}
	ws = wr
mW:
	d5 = 0
	m.StepsLeft = b - 1
	wt = Fn4101(m, kP+12, d5, kQ, l1, wq, ws, d5, d5)
	a = m.M
	b = m.StepsLeft
	Hr = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	kR = Fn4034(m, wm, x, 1, Hr, Hs)
	a = m.M
	b = m.StepsLeft
	wu = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if wu == d5 {
		goto bo
	}
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	if wv == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn4053(m, wv, kR)
	a = m.M
	b = m.StepsLeft
bo:
	Ht = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Ht == 1 {
		goto mX
	}
mY:
	m.StepsLeft = b - 1
	HA = Fn4100(m, wt, l1, kR)
	a = m.M
	b = m.StepsLeft
	m.G0 = kP + 32
	ww = HA
mZ:
	af = *(*int32)(unsafe.Add(a, uint32(g)+40))
	kS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	wx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if kS < wx {
		goto m0
	}
	HC = *(*int32)(unsafe.Add(a, uint32(g)+36))
	wy = 1
	wz = wx<<(uint(wy)%32) | wy
	m.StepsLeft = b - 1
	kT = Fn11164(m, HC, wz, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	kU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if 0 < kU {
		goto m1
	}
	kV = kU
m2:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = wz
	*(*int32)(unsafe.Add(a, uint32(af))) = kT
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = kV + 1
	kW = kT + kV<<3
m3:
	*(*int32)(unsafe.Add(a, uint32(kW))) = ww
	*(*int32)(unsafe.Add(a, uint32(kW)+4)) = 0
	goto hY
mE:
	GD = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	kB = *(*int32)(unsafe.Add(a, uint32(GD)+16))
	v0 = 0
	GE = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(GE)+20))
	GF = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	if v0 < GF {
		goto m4
	}
m5:
	m.StepsLeft = b - 1
	GI = Fn3887(m, v1, 8445032, 27)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, GI)
	a = m.M
	b = m.StepsLeft
	goto mF
m4:
	v2 = v0
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	GG = Fn3887(m, v1, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	v3 = v2 + 1
	GH = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	if v3 < GH {
		v2 = v3
		goto m6
	}
	goto m5
mJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mG:
	m.StepsLeft = b - 1
	GK = Fn2612(m, dY, 12)
	a = m.M
	b = m.StepsLeft
	kF = GK
	goto mI
mK:
	m.StepsLeft = b - 1
	GO = Fn4037(m, GN, kG)
	a = m.M
	b = m.StepsLeft
	v5 = GO
	goto mL
mM:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = kI + 1
	GP = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(GP+kI<<3))) = 241888263198720
	goto mP
mN:
	v9 = kK << 3
	if v9 != 0 {
		goto m7
	}
m8:
	GS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kL = GS
	goto mO
m7:
	GR = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, kJ, GR, v9)
	goto m8
mQ:
	wa = 1
	GU = m.G0
	kM = GU - 32
	m.G0 = kM
	wb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if wb == -1 {
		goto m9
	}
	wc = wb
na:
	wd = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	we = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if we == -1 {
		goto nb
	}
	wf = we
nc:
	d2 = 0
	m.StepsLeft = b - 1
	wg = Fn4101(m, kM+12, d2, l2, l1, wc, wf, d2, d2)
	a = m.M
	b = m.StepsLeft
	GX = *(*int32)(unsafe.Add(a, uint32(wg)+4))
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	kN = Fn4034(m, wd, x, wa, GX, GY)
	a = m.M
	b = m.StepsLeft
	wh = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if wh == d2 {
		goto bp
	}
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	if wi == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn4053(m, wi, kN)
	a = m.M
	b = m.StepsLeft
bp:
	GZ = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if GZ == 1 {
		goto nd
	}
ne:
	m.StepsLeft = b - 1
	G7 = Fn4100(m, wg, l1, kN)
	a = m.M
	b = m.StepsLeft
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m.StepsLeft = b - 1
	kO = Fn4034(m, wd, dX, wa, G7, G8)
	a = m.M
	b = m.StepsLeft
	wj = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if wj == 0 {
		goto bq
	}
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	if wk == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn4053(m, wk, kO)
	a = m.M
	b = m.StepsLeft
bq:
	G9 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if G9 == 1 {
		goto nf
	}
ng:
	m.G0 = kM + 32
	ww = kO
	goto mZ
m9:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= d0 {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 + 1
ni:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d0
	wc = d0
	goto na
nh:
	GV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(GV)
	goto ni
nb:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= d1 {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d1 + 1
nk:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d1
	wf = d1
	goto nc
nj:
	GW = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(GW)
	goto nk
nd:
	G1 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	G2 = *(*int32)(unsafe.Add(a, uint32(G1)+16))
	m.StepsLeft = b - 1
	G3 = Fn4127(m, G2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G4 = Fn3887(m, G3, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	G5 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	G6 = *(*int32)(unsafe.Add(a, uint32(G5)+8))
	m.StepsLeft = b - 1
	Fn4070(m, G6, kN)
	a = m.M
	b = m.StepsLeft
	goto ne
nf:
	Ha = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+16))
	m.StepsLeft = b - 1
	Hc = Fn4127(m, Hb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Hd = Fn3887(m, Hc, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	He = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Hf, kO)
	a = m.M
	b = m.StepsLeft
	goto ng
mR:
	Hj = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+16))
	m.StepsLeft = b - 1
	Hl = Fn4127(m, Hk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Hm = Fn3887(m, Hl, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Hn = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Ho, kQ)
	a = m.M
	b = m.StepsLeft
	goto mS
mT:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= d3 {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d3 + 1
nm:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d3
	wq = d3
	goto mU
nl:
	Hp = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(Hp)
	goto nm
mV:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 65535 <= d4 {
		goto nn
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d4 + 1
no:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d4
	ws = d4
	goto mW
nn:
	Hq = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(Hq)
	goto no
mX:
	Hu = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+16))
	m.StepsLeft = b - 1
	Hw = Fn4127(m, Hv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Hx = Fn3887(m, Hw, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	Hy = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+8))
	m.StepsLeft = b - 1
	Fn4070(m, Hz, kR)
	a = m.M
	b = m.StepsLeft
	goto mY
m0:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = kS + 1
	HB = *(*int32)(unsafe.Add(a, uint32(af)))
	kW = HB + kS<<3
	goto m3
m1:
	wA = kU << 3
	if wA != 0 {
		goto np
	}
nq:
	HE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	kV = HE
	goto m2
np:
	HD = *(*int32)(unsafe.Add(a, uint32(af)))
	base.MemoryCopy(m, kT, HD, wA)
	goto nq
hZ:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10
	goto h0
E:
	wP = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if nN != wP {
		goto nr
	}
ns:
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if nM != wQ {
		goto nt
	}
nu:
	wR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if nL != wR {
		goto nv
	}
nw:
	wS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if wS == nO {
		ag = d7
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, wS)
	a = m.M
	b = m.StepsLeft
	ag = d7
	goto a
h1:
	HH = *(*int32)(unsafe.Add(a, uint32(wB)))
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	d7 = HI
	goto E
B:
	HP = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if HP != 1 {
		d7 = g
		goto E
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	kY = *(*int32)(unsafe.Add(a, uint32(HQ)+16))
	wL = 0
	HR = *(*int32)(unsafe.Add(a, uint32(kY)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(HR)+20))
	HS = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if wL < HS {
		goto nx
	}
ny:
	m.StepsLeft = b - 1
	HV = Fn3887(m, wM, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	HW = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+8))
	m.StepsLeft = b - 1
	Fn4070(m, HX, g)
	a = m.M
	b = m.StepsLeft
	d7 = g
	goto E
aO:
	goto B
h2:
	wE = Z + 4
	kX = wE
	d6 = wE
	goto aP
h3:
	wG = *(*int32)(unsafe.Add(a, uint32(at)))
	if wG != 0 {
		at = wG
		goto aN
	}
	kX = at
	d6 = at
	goto aP
h4:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = kX
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	HJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = HJ
	*(*int32)(unsafe.Add(a, uint32(d6))) = a2
	HK = *(*int32)(unsafe.Add(a, uint32(Z)))
	wI = *(*int32)(unsafe.Add(a, uint32(HK)))
	if wI != 0 {
		goto nz
	}
	wJ = a2
nA:
	HM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	Fn3977(m, HM, wJ)
	a = m.M
	b = m.StepsLeft
	HN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	wK = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = HN + wK
	HO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = HO + wK
	goto aO
nz:
	*(*int32)(unsafe.Add(a, uint32(Z))) = wI
	HL = *(*int32)(unsafe.Add(a, uint32(d6)))
	wJ = HL
	goto nA
nx:
	wN = wL
nB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	HT = Fn3887(m, wM, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	wO = wN + 1
	HU = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if wO < HU {
		wN = wO
		goto nB
	}
	goto ny
nr:
	m.StepsLeft = b - 1
	Fn1062(m, wP)
	a = m.M
	b = m.StepsLeft
	goto ns
nt:
	m.StepsLeft = b - 1
	Fn1062(m, wQ)
	a = m.M
	b = m.StepsLeft
	goto nu
nv:
	m.StepsLeft = b - 1
	Fn1062(m, wR)
	a = m.M
	b = m.StepsLeft
	goto nw
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, as, F, f, at, e, u, au, G, av, H, v, aw, ax, I, J int32
	var ay, az, K, aA, L, N, aB, aC, aD, g, aE, aF, h, aG, aH, aI int32
	var O, P, aJ, aK, Q, aL, aM, R, S, aN, T, U, aO, aP, aQ, aR int32
	var c, aS, aT, i, V, aU, k, aV, aW, aX, W, aY, aZ, a0, X, a1 int32
	var l, w, a2, x, Y, d, j, Z, y, n, o, a3, a4, a5, aa, a6 int32
	var ab, ac, z, ad, a7, ae, a8, af, ag, p, q, a9, ba, bb, bc, ah int32
	var A, bd, ai, aj, be, bf, bg, bh, bi, ak, al, bj, am, bk, bl, bm int32
	var B, bn, bo, an, r, bp, bq, C, br, ao, bs, ap, bt, bu, bv, bw int32
	var D, aq, bx, ar, by, s, bz, bA int32
	var E, bB, bC, bD, bE int64
	t = 0
	as = m.G0
	F = 16
	f = as - F
	m.G0 = f
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(at+F)))
	if e == t {
		goto a
	}
	u = e & -1048576
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au != 0 {
		goto a
	}
	G = u - -64
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(e)>>6)&16380-256)))))
	H = int32(uint32(e) >> 3)
	if int32(uint32(av)>>(uint(H)%32))&1 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aw != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aA == 1 {
		goto a
	}
	L = 1
	N = H&131071 + L
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aC)>>(uint(N)%32))&L == aB {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aD
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aI != 0 {
		goto i
	}
	T = t
	U = h
j:
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	aQ = Fn1079(m, aO, l1, aP+T<<3)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto f
	}
	aR = m.G0
	c = aR - 160
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l1 + 52
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aT
	if E&-4294967296 != -498216206336 {
		goto b
	}
	i = base.I32_wrap_i64(E)
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(k != 25515568)&base.B2i32(k != 25515592) == 0 {
		goto k
	}
	if k == 25455664 {
		goto l
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if aX&48 == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if X == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if a1 != 0 {
		goto c
	}
b:
	l = 0
	m.StepsLeft = b - 1
	w = Fn6416(m, l1, l, c+152, 25355324)
	a = m.M
	b = m.StepsLeft
	if w == l {
		r = l
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn11038(m, l1, 14, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	r = l
d:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = c + 160
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if g != 0 {
		goto n
	}
	ao = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ao
	if C != 0 {
		goto p
	}
q:
	ap = 0
	if r == ap {
		s = ap
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	bw = Fn1079(m, bu, l1, bv-16)
	a = m.M
	b = m.StepsLeft
	s = bw
e:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	m.G0 = f + 16
	m.StepsLeft = b
	return s
h:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	I = 7
	J = e & I
	if J == I {
		goto r
	}
	K = J
s:
	m.StepsLeft = b - 1
	Fn3508(m, ax, e&-8, K)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[8])))
	K = az
	goto s
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	aq = 0
	if g != 0 {
		goto t
	}
	ar = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ar
	if D == 0 {
		s = aq
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)+792))
	*(*int32)(unsafe.Add(a, uint32(D)+792)) = by - 1
	s = aq
	goto e
i:
	O = -8
	P = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = O + 8
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	aM = Fn1079(m, aK, l1, Q+aL)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto f
	}
	R = P + 1
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(R) < uint32(S) {
		O = Q
		P = R
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	T = S
	U = aN
	goto j
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 44
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 | 1
	Y = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	d = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 500001 <= uint32(j) {
		goto w
	}
	y = j + 3
	n = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(n) < uint32(y) {
		goto x
	}
	ae = y
y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ae
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	af = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 16
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = -506806140923
	if j != 0 {
		goto z
	}
A:
	A = 1
g:
	if A != 0 {
		goto B
	}
	B = x
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8637672
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if an == Y {
		r = B
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	r = B
	goto d
k:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+17))))
	if aV&1 != 0 {
		goto c
	}
	goto b
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if aW&1 != 0 {
		goto c
	}
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, W, i)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto b
	}
	goto c
w:
	Z = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 118, Z)
	a = m.M
	b = m.StepsLeft
	A = Z
	goto g
x:
	o = y - n
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(a3-n) < uint32(o) {
		goto D
	}
	aa = n
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = 3
	ac = a6 + aa<<(uint(ab)%32)
	z = ac
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = -523986010112
	ad = z + 8
	if uint32(ad) < uint32(ac+o<<(uint(ab)%32)) {
		z = ad
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ae = a7 + o
	goto y
D:
	m.StepsLeft = b - 1
	a4 = Fn162(m, c+56, o)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
		aa = a5
		goto E
	}
	A = 0
	goto g
G:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ag = 0
	p = ag
	q = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(a9) <= uint32(p) {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(ba) <= uint32(p) {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	bB = *(*int64)(unsafe.Add(a, uint32(bc+q)))
	*(*int64)(unsafe.Add(a, uint32(bb+q))) = bB
	ah = p + 1
	if j != ah {
		p = ah
		q = q + 8
		goto I
	}
	goto A
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(bg-16))) = bC
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = 3
	bD = *(*int64)(unsafe.Add(a, uint32(be+bf<<(uint(ak)%32))))
	*(*int64)(unsafe.Add(a, uint32(bh+bi<<(uint(ak)%32)))) = bD
	m.StepsLeft = b - 1
	al = Fn5158(m, l1, d, aj)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto J
	}
K:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	B = al
	goto C
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = 16
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(bk-am))))
	*(*int64)(unsafe.Add(a, uint32(bj-am))) = bE | -498216206336
	goto K
n:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = br
	goto o
p:
	bs = *(*int32)(unsafe.Add(a, uint32(C)+792))
	*(*int32)(unsafe.Add(a, uint32(C)+792)) = bs - 1
	goto q
t:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = bx
	goto u
}
func Fn6147(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, jK, d, jL, jM, bj, dT, dU, dV, ar, bk, as, bl, dW, dX, bm int32
	var bn, dY, dZ, jN, jO, jP, jQ, d0, d1, at, au, bo, d2, d3, bp, d4 int32
	var jR, jS, jT, av, d5, jU, jV, d6, jW, E, d7, bq, jX, d8, aw, br int32
	var jY, d9, ea, eb, ec, ed, jZ, f, t, j0, ee, ef, j1, eg, j2, j3 int32
	var j4, j5, j6, j7, eh, j8, j9, ei, ka, ej, kb, kc, ax, kd, bs, bt int32
	var bu, ay, bv, az, aA, bw, bx, ek, el, ke, kf, kg, kh, em, en, by int32
	var eo, bz, ep, eq, ki, kj, bA, bB, er, es, et, bC, eu, ev, kk, kl int32
	var km, kn, ew, ex, ey, ko, ez, kp, eA, eB, kq, kr, ks, ag, bD, kt int32
	var ku, kv, kw, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, kx, g, u int32
	var ky, eM, eN, kz, eO, kA, kB, kC, kD, kE, kF, eP, kG, eQ, eR, eS int32
	var eT, bE, bF, eU, eV, eW, eX, eY, eZ, e0, e1, bG, e2, bH, e3, bI int32
	var bJ, e4, e5, e6, e7, e8, bK, n, ah, ai, bL, e9, bM, fa, fb, F int32
	var fc, fd, fe, bN, ff, fg, bO, bP, fh, bQ, fi, aj, fj, bR, bS, fk int32
	var aB, aC, fl, fm, fn, fo, fp, bT, kH, fq, fr, kI, kJ, bU, fs, ft int32
	var fu, fv, fw, kK, h, v, kL, fx, fy, kM, fz, kN, kO, kP, kQ, kR int32
	var kS, fA, kT, fB, fC, fD, fE, bV, G, fF, bW, kU, fG, bX, fH, fI int32
	var kV, kW, kX, kY, fJ, fK, aD, aE, bY, fL, fM, fN, fO, fP, kZ, aF int32
	var bZ, k0, fQ, fR, fS, fT, fU, k1, i, w, k2, fV, fW, k3, fX, k4 int32
	var k5, k6, k7, k8, k9, fY, la, lb, aG, fZ, lc, ld, f0, le, lf, aH int32
	var lg, lh, aI, li, lj, aJ, lk, ll, lm, x, aK, f1, ln, lo, lp, f2 int32
	var r, f3, lq, f4, lr, ls, lt, lu, lv, lw, l, b0, lx, f5, ly, f6 int32
	var f7, lz, lA, f8, f9, lB, lC, y, q, lD, lE, ga, gb, gc, lF, j int32
	var lG, gd, H, lH, lI, ge, lJ, lK, lL, lM, s, gf, aL, lN, lO, gg int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, ak, gh, gi, gj, b1, lY, gk int32
	var lZ, I, gl, c, k, l1, l2, o, e, l3, l4, b2, gm, gn, gp, l5 int32
	var aM, gq, gr, gs, J, b3, aN, b4, b5, b6, b7, gt, gu, gv, gw, gx int32
	var gy, K, b8, aO, b9, ca, cb, cc, gz, gA, gB, aP, gC, gD, gE, L int32
	var cd, aQ, ce, cf, cg, ch, gF, gG, gH, gI, gJ, gK, N, ci, aR, cj int32
	var ck, cl, cm, gL, gM, gN, aS, gO, gP, gQ, O, P, gR, gS, gT, cn int32
	var co, cp, cq, gU, gV, gW, gX, gY, Q, R, gZ, g0, g1, cr, cs, ct int32
	var cu, g2, g3, aT, g4, g5, g6, S, T, g7, g8, g9, cv, cw, cx, cy int32
	var ha, hb, hc, hd, he, U, V, hf, hg, hh, cz, cA, cB, cC, hi, hj int32
	var aU, hk, hl, hm, W, X, hn, ho, hp, hq, cD, cE, cF, cG, hr, hs int32
	var ht, hu, hv, Y, Z, hw, hx, hy, hz, cH, cI, cJ, cK, hA, hB, aV int32
	var hC, aW, aX, hD, cL, cM, hE, aY, aZ, hF, cN, cO, a0, hG, hH, hI int32
	var aa, ab, hJ, hK, hL, hM, cP, cQ, cR, cS, hN, hO, hP, hQ, hR, ac int32
	var ad, hS, hT, hU, hV, cT, cU, cV, cW, hW, hX, a1, hY, hZ, h0, a2 int32
	var h1, a3, a4, h2, h3, h4, cX, h5, h6, cY, cZ, h7, h8, h9, ia, ib int32
	var ic, a5, id, a6, a7, ie, ig, ih, c0, ii, ij, c1, c2, ik, il, im int32
	var a8, in, a9, c3, io, ip, iq, c4, ir, is, it, c5, iu, c6, c7, iv int32
	var iw, c8, ix, iy, ba, c9, iz, iA, iB, da, iC, iD, iE, db, iF, dc int32
	var dd, iG, iH, de, iI, iJ, iK, df, dg, bb, dh, l6, di, l7, iL, iM int32
	var iN, dj, dk, bc, dl, l8, dm, l9, iO, iP, iQ, iR, dn, do, bd, dp int32
	var ma, dq, mb, iS, iT, iU, dr, ds, be, dt, mc, du, md, iV, iW, iX int32
	var iY, dv, dw, al, ae, am, iZ, i0, i1, dx, i2, i3, i4, i5, an, i6 int32
	var i7, dy, dz, ao, af, ap, i8, i9, ja, dA, jb, jc, jd, je, aq, jf int32
	var jg, jh, me, mf, z, dB, dC, mg, bf, mh, dD, dE, mi, bg, mj int32
	var A, mk, ml, mm, mn, mo, dF, mp, mq, mr, ms, B, mt, C, mu, mv int64
	var mw, dG, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, dH int64
	var mK, mL, mM, mN, mO, mP, D, mQ, mR, mS, dI, mT, mU, mV, mW, mX int64
	var ji, jj, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, dJ, dK, dL, dM, dN, dO, jk, nM, dP, jl, jm, jn int64
	var nN, dQ, jo, jp, jq, nO, dR, jr, js, jt, nP, dS, ju, jv, bh, bi int64
	var nQ int64
	var jw, nR, jx, jy, nS, jz, jA, nT, jB, jC, nU, jD, jE, jF, jG, jH float64
	var jI, jJ, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8 float64
	var n9, oa, ob, oc, od, oe float64
	p = 0
	jK = m.G0
	d = jK - 32
	m.G0 = d
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	switch jL - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = jM
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(bj) <= 8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	dU = p
	dV = bj
J:
	ar = p
	bk = dU
	as = dV
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto K
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if A&-4294967296 == -541165879296 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	dY = bn + 52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	*(*int32)(unsafe.Add(a, uint32(bn)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	if uint64(A) <= 18446743536838639615 {
		goto M
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	jO = Fn1672(m, jN, d+24, d+8)
	a = m.M
	b = m.StepsLeft
	if jO == 0 {
		goto e
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d0 = jQ
	d1 = jP
	jx = nR
N:
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0
	if base.F64_gt(jx, float64(0)) == 0 {
		goto p
	}
O:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(au) <= uint32(at) {
		goto P
	}
	bo = at + 1
	if uint32(au) <= uint32(bo) {
		dB = au
		dC = bo
		goto j
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d3 = 3
	mk = *(*int64)(unsafe.Add(a, uint32(d2+at<<(uint(d3)%32))))
	*(*int64)(unsafe.Add(a, uint32(d2+bo<<(uint(d3)%32)))) = mk
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	d4 = bp - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d4
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(bp) <= uint32(jR) {
		av = bp
		goto q
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aw = d4
	br = jS
Q:
	if uint32(br) <= uint32(aw) {
		dD = aw
		dE = br
		goto k
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d9 = jY + aw<<3
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if ea != 0 {
		goto R
	}
	ed = 0
	jZ = m.G0
	f = jZ - 96
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	j0 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	ee = 52
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = f + ee
	dF = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dF
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dF
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = t + 56
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 80
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = j0
	mp = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = mq
	ef = t + ee
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ef
	j1 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j1
	mr = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = mr | -498216206336
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	m.StepsLeft = b - 1
	eg = Fn5157(m, t, f+24, 8637704, f+32, f+8, ed)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		goto S
	}
T:
	j2 = *(*int32)(unsafe.Add(a, uint32(f)))
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j7
	m.G0 = f + 96
	if eg != 0 {
		goto U
	}
	eh = 0
V:
	j8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(j8)
	z = eh
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return z
k:
	mi = m.G0
	bg = mi - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD
	m.StepsLeft = b - 1
	mj = Fn10873(m, 8584077, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mj
	base.Wasm_trap_unreachable()
	for {
	}
j:
	mg = m.G0
	bf = mg - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC
	m.StepsLeft = b - 1
	mh = Fn10873(m, 8584077, bf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mh
	base.Wasm_trap_unreachable()
	for {
	}
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+4)))
	if ln&48 != 0 {
		goto s
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if lo == 25436536 {
		goto W
	}
	lp = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if base.B2i32(25493792 <= uint32(f2))&base.B2i32(uint32(f2) < 25494656) != 0 {
		goto s
	}
	r = aK
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+4)))
	if lq&48 != 0 {
		goto Y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if lr != 25437567 {
		goto Z
	}
	ls = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+672))
	lu = *(*int32)(unsafe.Add(a, uint32(f3)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	if lt == lv {
		goto aa
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+9)))
	if lw != 0 {
		y = 0
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if l == 0 {
		y = l
		goto d
	}
	b0 = l & -1048576
	lx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lx != 0 {
		y = l
		goto d
	}
	f5 = b0 - -64
	ly = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f5+int32(uint32(l)>>6)&16380-256)))))
	f6 = int32(uint32(l) >> 3)
	if int32(uint32(ly)>>(uint(f6)%32))&1 != 0 {
		y = l
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	lz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7)+8))))
	if lz != 0 {
		goto ab
	}
	lA = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	if lA == 1 {
		y = l
		goto d
	}
	f8 = 1
	f9 = f6&131071 + f8
	lB = 0
	lC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f5+int32(uint32(f9)>>3)&32764-256)))))
	if int32(uint32(lC)>>(uint(f9)%32))&f8 == lB {
		y = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, l)
	a = m.M
	b = m.StepsLeft
	y = l
d:
	q = y
f:
	if q != 0 {
		goto ac
	}
ad:
	if q == 0 {
		goto ae
	}
	lD = *(*int32)(unsafe.Add(a, uint32(q)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	ga = *(*int32)(unsafe.Add(a, uint32(lE)))
	if base.B2i32(25493792 <= uint32(ga))&base.B2i32(uint32(ga) < 25494656) != 0 {
		j = q
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ll))) = lm
	z = 0
	goto c
u:
	bV = fC
	G = fD
	fF = fE
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == 0 {
		goto af
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if D&-4294967296 == -541165879296 {
		goto ag
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fH = bX + 52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	*(*int32)(unsafe.Add(a, uint32(bX)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fI
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	if uint64(D) <= 18446743536838639615 {
		goto ah
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	kW = Fn1672(m, kV, d+24, d+8)
	a = m.M
	b = m.StepsLeft
	if kW == 0 {
		goto e
	}
	kX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fJ = kY
	fK = kX
	jD = nU
ai:
	*(*int32)(unsafe.Add(a, uint32(fK))) = fJ
	if base.F64_gt(jD, float64(0)) == 0 {
		goto w
	}
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aE) <= uint32(aD) {
		goto ak
	}
	bY = aD + 1
	if uint32(aE) <= uint32(bY) {
		goto al
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fM = 3
	mQ = *(*int64)(unsafe.Add(a, uint32(fL+aD<<(uint(fM)%32))))
	*(*int64)(unsafe.Add(a, uint32(fL+bY<<(uint(fM)%32)))) = mQ
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	fO = fN - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = fO
	fP = 0
	if fN == fP {
		aG = fP
		goto x
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aF = fO
	bZ = kZ
am:
	if uint32(bZ) <= uint32(aF) {
		goto an
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fQ = k0 + aF<<3
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if fR != 0 {
		goto ao
	}
	fU = 0
	k1 = m.G0
	i = k1 - 96
	m.G0 = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	k2 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	fV = 52
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = i + fV
	dI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = dI
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = dI
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = w + 56
	*(*uint8)(unsafe.Add(a, uint32(i)+40)) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = i + 80
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = k2
	mT = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = mU
	fW = w + fV
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = fW
	k3 = *(*int32)(unsafe.Add(a, uint32(w)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k3
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = mV | -498216206336
	*(*int32)(unsafe.Add(a, uint32(i))) = fW
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
	m.StepsLeft = b - 1
	fX = Fn5157(m, w, i+24, 8637704, i+32, i+8, fU)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		goto ap
	}
aq:
	k4 = *(*int32)(unsafe.Add(a, uint32(i)))
	k5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	k9 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9
	m.G0 = i + 96
	if fX != 0 {
		goto ar
	}
	fY = 0
as:
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(la)
	z = fY
	goto c
l:
	ay = bs
	bv = p
	az = bt
	aA = bu
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ay {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if C&-4294967296 == -541165879296 {
		goto av
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	eu = bC + 52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	*(*int32)(unsafe.Add(a, uint32(bC)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ev
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	if uint64(C) <= 18446743536838639615 {
		goto aw
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	kl = Fn1672(m, kk, d+24, d+8)
	a = m.M
	b = m.StepsLeft
	if kl == 0 {
		goto e
	}
	km = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ew = kn
	ex = km
	jB = nT
ax:
	*(*int32)(unsafe.Add(a, uint32(ex))) = ew
	if base.F64_gt(jB, float64(0)) == 0 {
		goto y
	}
ay:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ey + 1
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eA = ko + ey<<3
az:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = eB + 1
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	mu = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(kq+eB<<3))) = mu
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ag = ks
	bD = kr
aA:
	if uint32(bD) < uint32(ag) {
		goto aB
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(eC) <= uint32(eD) {
		goto aC
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eR = 3
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bE = eS + eT<<(uint(eR)%32)
	bF = eQ + ag<<(uint(eR)%32)
	eU = ag
	eV = eT
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = mB
	eW = 8
	eX = 1
	eY = eV + eX
	eZ = eU + eX
	if uint32(eZ) <= uint32(bD) {
		bE = bE + eW
		bF = bF + eW
		eU = eZ
		eV = eY
		goto aD
	}
	e0 = eS
	e1 = eY
	bG = eD
	e2 = eQ
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if uint32(bG) < uint32(bH) {
		goto n
	}
	e3 = 3
	bI = e2 + bH<<(uint(e3)%32)
	bJ = e0 + e1<<(uint(e3)%32)
	e4 = bH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = mC
	e5 = 8
	e6 = e4 + 1
	if uint32(e6) <= uint32(bG) {
		bI = bI + e5
		bJ = bJ + e5
		e4 = e6
		goto aF
	}
n:
	e7 = bv
	e8 = 1
aG:
	bK = e8
	n = e7
	ah = az
	ai = aA
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto aH
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	fr = kH + fq<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fr
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bK = 0
	n = fr
	ah = kI
	ai = fq
	goto z
H:
	bs = 2
	bt = p
	bu = p
	goto l
G:
	bs = 1
	bt = p
	bu = p
	goto l
F:
	dU = 1
	dV = p
	goto J
E:
	fC = 1
	fD = p
	fE = p
	goto u
I:
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dT
	fC = p
	fD = dT
	fE = bj
	goto u
U:
	bk = 1
	goto o
aI:
	ar = ei
	bk = 0
	as = ka
	goto o
P:
	kc = m.G0
	ax = kc - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	m.StepsLeft = b - 1
	kd = Fn10873(m, 8584077, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kd
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ej = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ej
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = kb + as<<3
	bs = 0
	bt = as
	bu = ej
	goto l
aK:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ei = j9 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ei
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	goto aI
A:
	if uint32(d7) < uint32(E) {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bq) <= uint32(E) {
		dD = E
		dE = bq
		goto k
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	mm = *(*int64)(unsafe.Add(a, uint32(jX+E<<3)))
	d8 = E - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d8
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = mm
	aw = d8
	br = bq
	goto Q
K:
	bl = as - 1
	if uint32(bl) <= uint32(ar) {
		goto aJ
	}
	dW = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dW
	dX = ar + 3
	if uint32(bl) < uint32(dX) {
		goto aL
	}
	bm = dX
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bm
	E = dW
	d7 = bm
	goto A
aL:
	bm = bl
	goto aM
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(d5) <= uint32(av) {
		dB = d5
		dC = av
		goto j
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ml = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(jU+av<<3))) = ml
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	d6 = jV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d6
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	E = d6
	d7 = jW
	goto A
p:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	av = jT + 1
	goto q
L:
	if base.I32_wrap_i64(A) <= 0 {
		goto p
	}
	goto O
M:
	if uint64(A) < 18446743528248705024 {
		goto aN
	}
	jw = base.F64_convert_i32_s(base.I32_wrap_i64(A))
aO:
	d0 = dZ
	d1 = dY
	jx = jw
	goto N
aN:
	jw = base.F64_reinterpret_i64(A)
	goto aO
R:
	mn = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mo
	eb = 2
	if ea == eb {
		goto aP
	}
	ec = eb
aQ:
	eh = ec
	goto V
aP:
	ec = 3
	goto aQ
S:
	ms = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ms
	goto T
au:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if B&-4294967296 == -541165879296 {
		goto aR
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ek = bx + 52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	*(*int32)(unsafe.Add(a, uint32(bx)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = el
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	if uint64(B) <= 18446743536838639615 {
		goto aS
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	kf = Fn1672(m, ke, d+24, d+8)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		goto e
	}
	kg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	em = kh
	en = kg
	jz = nS
aT:
	*(*int32)(unsafe.Add(a, uint32(en))) = em
	if base.F64_gt(jz, float64(0)) == 0 {
		goto B
	}
aU:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = by
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eo + 1
	ag = by
	bD = eo
	goto aA
at:
	if uint32(az) <= uint32(aA) {
		goto r
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bw
	e7 = bw
	e8 = bw
	goto aG
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(ep) < uint32(bz) {
		goto n
	}
	eq = bz << 3
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bA = kj + eq
	bB = eq + ki
	er = bz
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = mt
	es = 8
	et = er + 1
	if uint32(et) <= uint32(ep) {
		bA = bA + es
		bB = bB + es
		er = et
		goto aV
	}
	goto n
aR:
	if base.I32_wrap_i64(B) <= 0 {
		goto B
	}
	goto aU
aS:
	if uint64(B) < 18446743528248705024 {
		goto aW
	}
	jy = base.F64_convert_i32_s(base.I32_wrap_i64(B))
aX:
	em = el
	en = ek
	jz = jy
	goto aT
aW:
	jy = base.F64_reinterpret_i64(B)
	goto aX
y:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ez + 1
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eA = kp + ez<<3
	goto az
av:
	if base.I32_wrap_i64(C) <= 0 {
		goto y
	}
	goto ay
aw:
	if uint64(C) < 18446743528248705024 {
		goto aY
	}
	jA = base.F64_convert_i32_s(base.I32_wrap_i64(C))
aZ:
	ew = ev
	ex = eu
	jB = jA
	goto ax
aY:
	jA = base.F64_reinterpret_i64(C)
	goto aZ
aB:
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	e0 = kv
	e1 = kt
	bG = kw
	e2 = ku
	goto aE
a0:
	ay = 2
	goto m
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eF = 3
	eG = eE + eC<<(uint(eF)%32)
	eH = eE + ag<<(uint(eF)%32)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if eI != 0 {
		goto a1
	}
	eL = 0
	kx = m.G0
	g = kx - 96
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ky = *(*int32)(unsafe.Add(a, uint32(u)+56))
	eM = 52
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = g + eM
	dG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = dG
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = dG
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = u + 56
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = g + 80
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ky
	mx = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = my
	eN = u + eM
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eN
	kz = *(*int32)(unsafe.Add(a, uint32(u)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = kz
	mz = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = mz | -498216206336
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	m.StepsLeft = b - 1
	eO = Fn5157(m, u, g+24, 8637704, g+32, g+8, eL)
	a = m.M
	b = m.StepsLeft
	if eO != 0 {
		goto a2
	}
a3:
	kA = *(*int32)(unsafe.Add(a, uint32(g)))
	kB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	kF = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kF
	m.G0 = g + 96
	if eO != 0 {
		goto a0
	}
	eP = 0
a4:
	kG = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(kG)
	z = eP
	goto c
a1:
	mv = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mw
	eJ = 2
	if eI == eJ {
		goto a5
	}
	eK = eJ
a6:
	eP = eK
	goto a4
a5:
	eK = 3
	goto a6
a2:
	mA = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mA
	goto a3
a7:
	ay = 1
	bv = n
	az = ah
	aA = ai
	goto m
a8:
	fB = ai << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fB
	mO = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = base.I64_rotl(mO, int64(32))
	ay = 0
	bv = n
	az = ah
	aA = fB
	goto m
a9:
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bU = kJ + bM<<3
	fs = bU + 8
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if ft != 0 {
		goto ba
	}
	fw = 0
	kK = m.G0
	h = kK - 96
	m.G0 = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	kL = *(*int32)(unsafe.Add(a, uint32(v)+56))
	fx = 52
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = h + fx
	dH = -523986010112
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = dH
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = dH
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = v + 56
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = h + 80
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = kL
	mK = *(*int64)(unsafe.Add(a, uint32(fs)))
	*(*int64)(unsafe.Add(a, uint32(h)+88)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(h)+80)) = mL
	fy = v + fx
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fy
	kM = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = kM
	mM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = mM | -498216206336
	*(*int32)(unsafe.Add(a, uint32(h))) = fy
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	m.StepsLeft = b - 1
	fz = Fn5157(m, v, h+24, 8637704, h+32, h+8, fw)
	a = m.M
	b = m.StepsLeft
	if fz != 0 {
		goto bb
	}
bc:
	kN = *(*int32)(unsafe.Add(a, uint32(h)))
	kO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(h)+52))
	kS = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kS
	m.G0 = h + 96
	if fz != 0 {
		goto a7
	}
	fA = 0
bd:
	kT = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(kT)
	z = fA
	goto c
aH:
	if uint32(ah) <= uint32(n) {
		goto a8
	}
	bL = 1
	e9 = n - bL
	bM = e9 + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bM
	fa = ah - bL
	fb = e9 + ai<<(uint(bL)%32)
	if uint32(fa) < uint32(fb) {
		goto be
	}
	F = fb
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = F
	if uint32(bM) < uint32(F) {
		goto a9
	}
	if uint32(F) < uint32(n) {
		bT = n
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	fe = F - n
	bN = (fe + 1) & 3
	if bN != 0 {
		goto bg
	}
	aj = n
bh:
	if uint32(fe) < 3 {
		bT = aj
		goto C
	}
	fj = aj << 3
	bR = fc
	bS = fd
	fk = F - aj + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = fj + bS
	aC = fj + bR
	mE = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = mE
	fl = 8
	mF = *(*int64)(unsafe.Add(a, uint32(aC+fl)))
	*(*int64)(unsafe.Add(a, uint32(aB+fl))) = mF
	fm = 16
	mG = *(*int64)(unsafe.Add(a, uint32(aC+fm)))
	*(*int64)(unsafe.Add(a, uint32(aB+fm))) = mG
	fn = 24
	mH = *(*int64)(unsafe.Add(a, uint32(aC+fn)))
	*(*int64)(unsafe.Add(a, uint32(aB+fn))) = mH
	fo = 32
	fp = fk - 4
	if fp != 0 {
		bR = bR + fo
		bS = bS + fo
		fk = fp
		goto bi
	}
	bT = aj
C:
	bK = 1
	n = bT
	goto z
be:
	F = fa
	goto bf
bg:
	ff = 3
	fg = n << (uint(ff) % 32)
	bO = fg + fd
	bP = fc + fg
	fh = bN << (uint(ff) % 32)
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = mD
	bQ = 8
	fi = fh - bQ
	if fi != 0 {
		bO = bO + bQ
		bP = bP + bQ
		fh = fi
		goto bj
	}
	aj = bN + n
	goto bh
ba:
	mI = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(fs)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mJ
	fu = 2
	if ft == fu {
		goto bk
	}
	fv = fu
bl:
	fA = fv
	goto bd
bk:
	fv = 3
	goto bl
bb:
	mN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mN
	goto bc
ar:
	bV = 1
	goto v
bm:
	bV = 0
	G = f0
	fF = le
	goto v
al:
	lj = m.G0
	aJ = lj - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bY
	m.StepsLeft = b - 1
	lk = Fn10873(m, 8584077, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lk
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	lh = m.G0
	aI = lh - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI))) = aD
	m.StepsLeft = b - 1
	li = Fn10873(m, 8584077, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = li
	base.Wasm_trap_unreachable()
	for {
	}
an:
	lf = m.G0
	aH = lf - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aH))) = aF
	m.StepsLeft = b - 1
	lg = Fn10873(m, 8584077, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lg
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(fZ) <= uint32(aG) {
		dB = fZ
		dC = aG
		goto j
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	mX = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(lc+aG<<3))) = mX
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	f0 = ld + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = f0
	le = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	goto bm
w:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aG = lb + 1
	goto x
af:
	if uint32(fF) <= uint32(G) {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bW) <= uint32(G) {
		dD = G
		dE = bW
		goto k
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	mP = *(*int64)(unsafe.Add(a, uint32(kU+G<<3)))
	fG = G - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = fG
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = mP
	aF = fG
	bZ = bW
	goto am
ag:
	if base.I32_wrap_i64(D) <= 0 {
		goto w
	}
	goto aj
ah:
	if uint64(D) < 18446743528248705024 {
		goto bn
	}
	jC = base.F64_convert_i32_s(base.I32_wrap_i64(D))
bo:
	fJ = fI
	fK = fH
	jD = jC
	goto ai
bn:
	jC = base.F64_reinterpret_i64(D)
	goto bo
ao:
	mR = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mS
	fS = 2
	if fR == fS {
		goto bp
	}
	fT = fS
bq:
	fY = fT
	goto as
bp:
	fT = 3
	goto bq
ap:
	mW = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mW
	goto aq
t:
	lG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = lG
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	gd = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if gd != 0 {
		I = gd
		goto g
	}
	H = 0
	lH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH-16))))
	if lI&8 != 0 {
		s = H
		goto b
	}
	ji = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if ji&-4294967296 == -515396075520 {
		s = H
		goto b
	}
	ge = base.I32_wrap_i64(ji)
	if ge == 0 {
		s = H
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, uint32(ge+40)))
	if base.B2i32(jj&8 == 0) == 0 {
		goto br
	}
	if jj&16 == 0 {
		s = H
		goto b
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if lJ != 0 {
		s = H
		goto b
	}
	lK = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if lK != 0 {
		s = H
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if lL != 0 {
		s = 1
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(lM != 0)
b:
	gf = s
bs:
	if gf != 0 {
		goto a
	}
	aL = 0
	lN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN-16))))
	if lO&8 == aL {
		I = aL
		goto g
	}
	gg = *(*int32)(unsafe.Add(a, uint32(j+16)))
	lP = *(*int32)(unsafe.Add(a, uint32(gg)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if lR != 25489056 {
		I = aL
		goto g
	}
	lS = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if lS == 0 {
		I = aL
		goto g
	}
	lT = *(*int32)(unsafe.Add(a, uint32(gg+16)))
	lU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lT)+8))))
	lV = *(*int32)(unsafe.Add(a, uint32(j+32)))
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	ak = *(*int32)(unsafe.Add(a, uint32(lX)))
	if base.B2i32(uint32(ak) < 25493792)|base.B2i32(25494656 <= uint32(ak)) != 0 {
		goto bt
	}
	gh = 25494368
	if uint32(ak) < uint32(gh) {
		goto bu
	}
	gi = gh
bv:
	if uint32(ak) < 25494080 {
		goto bw
	}
	gj = gi
bx:
	b1 = base.I32_div_s(ak-gj, int32(24))
	if base.B2i32(14 < uint32(b1))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(b1)%32))&1 == 0) != 0 {
		goto by
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[19])))
	gk = lY
bz:
	lZ = base.I32_div_u_s(lU-lV, gk)
	I = lZ
g:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(gl) < uint32(I) {
		goto bA
	}
	c = I
bB:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l2 = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	o = l2 & 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l3 = *(*int32)(unsafe.Add(a, uint32(k)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	gm = 25494368
	if uint32(b2) < uint32(gm) {
		goto bC
	}
	gn = gm
bD:
	if uint32(b2) < 25494080 {
		goto bE
	}
	gp = gn
bF:
	l5 = base.I32_div_s(b2-gp, int32(24))
	switch l5 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 9:
		goto bP
	case 10:
		goto bQ
	case 11:
		goto bR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = aK
	goto t
D:
	gc = 0
	m.StepsLeft = b - 1
	Fn11038(m, x, gb, gc, 1)
	a = m.M
	b = m.StepsLeft
	lF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(x+12))) = lF
	z = gc
	goto c
W:
	gb = 123
	goto D
Y:
	q = r
	goto f
Z:
	q = r
	goto f
aa:
	q = r
	goto f
ab:
	m.StepsLeft = b - 1
	Fn3537(m, l)
	a = m.M
	b = m.StepsLeft
	q = l
	goto f
ac:
	if r != q {
		r = q
		goto X
	}
	goto ad
ae:
	gb = 124
	goto D
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jh = l0 + 48
	if jg != jh {
		goto bS
	}
bT:
	nQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+124)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nQ | -498216206336
	me = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(me))) = mf
	z = 1
	goto c
br:
	gf = 1
	goto bs
by:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	gk = 1
	goto bz
bu:
	gi = 25494080
	goto bv
bw:
	gj = 25493792
	goto bx
bA:
	c = gl
	goto bB
bR:
	iX = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto bU
	}
	if c == 0 {
		goto a
	}
	i7 = c
	dy = e
	dz = iX
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int64)(unsafe.Add(a, uint32(dy)))
	ao = base.I32_wrap_i64(int64(uint64(bi)>>48)) & 32768
	af = base.I32_wrap_i64(int64(uint64(bi) >> 32))
	ap = af & 2147483647
	if 2146435072 <= uint32(ap) {
		goto bW
	}
	if 1089470464 <= uint32(ap) {
		goto bX
	}
	i9 = base.I32_wrap_i64(bi)
	if 1058013184 <= uint32(ap) {
		goto bY
	}
	if uint32(ap) < 1046478848 {
		aq = ao
		goto h
	}
	dA = af&1048575 | 1048576
	jb = int32(uint32(ap) >> 20)
	jc = 1018 - jb
	jd = int32(uint32(dA) >> (uint(1019-jb) % 32))
	je = -1
	aq = int32(uint32(dA)>>(uint(jc)%32))&(jd|base.B2i32(dA&int32(int64(je<<(uint(jc)%32))^int64(je))|i9 != 0))&1 + (jd | ao)
h:
	*(*uint16)(unsafe.Add(a, uint32(dz))) = uint16(aq)
	jf = i7 - 1
	if jf != 0 {
		i7 = jf
		dy = dy + 8
		dz = dz + 2
		goto bV
	}
	goto a
bQ:
	iQ = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto bZ
	}
	if c == 0 {
		goto a
	}
	iU = c
	dr = e
	ds = iQ
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if dt != 0 {
		goto b1
	}
	jv = 0
b2:
	*(*int64)(unsafe.Add(a, uint32(ds))) = jv
	iV = 8
	iW = iU - 1
	if iW != 0 {
		iU = iW
		dr = dr + iV
		ds = ds + iV
		goto b0
	}
	goto a
bP:
	iJ = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto b3
	}
	if c == 0 {
		goto a
	}
	iN = c
	dj = e
	dk = iJ
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if dl != 0 {
		goto b5
	}
	jp = 0
b6:
	*(*int64)(unsafe.Add(a, uint32(dk))) = jp
	iO = 8
	iP = iN - 1
	if iP != 0 {
		iN = iP
		dj = dj + iO
		dk = dk + iO
		goto b4
	}
	goto a
bO:
	a8 = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto b7
	}
	if c == 0 {
		goto a
	}
	iy = 0
	if c != 1 {
		goto b8
	}
	dd = iy
b9:
	iG = *(*int32)(unsafe.Add(a, uint32(e+dd<<3)))
	iH = 0
	if iH < iG {
		goto ca
	}
	de = iH
cb:
	if 255 <= de {
		goto cc
	}
	iI = de
cd:
	*(*uint8)(unsafe.Add(a, uint32(dd+a8))) = uint8(iI)
	goto a
bN:
	a1 = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto ce
	}
	if c == 0 {
		goto a
	}
	ia = 3
	ib = c & ia
	ic = 0
	if uint32(ia) <= uint32(c-1) {
		goto cf
	}
	ii = ic
cg:
	ij = ii << 3
	c1 = ij + a1
	c2 = e + ij
	ik = ib
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = *(*float64)(unsafe.Add(a, uint32(c2)))
	*(*float64)(unsafe.Add(a, uint32(c1))) = oe
	il = 8
	im = ik - 1
	if im != 0 {
		c1 = c1 + il
		c2 = c2 + il
		ik = im
		goto ch
	}
	goto a
bM:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto ci
	}
	if c == 0 {
		goto a
	}
	hP = 3
	hQ = c & hP
	hR = 0
	if uint32(hP) <= uint32(c-1) {
		goto cj
	}
	cU = hR
ck:
	cV = a0 + cU<<2
	cW = e + cU<<3
	hW = hQ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(cW)))
	*(*float32)(unsafe.Add(a, uint32(cV))) = base.F32_demote_f64(n4)
	hX = hW - 1
	if hX != 0 {
		cV = cV + 4
		cW = cW + 8
		hW = hX
		goto cl
	}
	goto a
bL:
	aV = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto cm
	}
	if c == 0 {
		goto a
	}
	hE = 0
	if c != 1 {
		goto cn
	}
	cO = hE
co:
	dO = *(*int64)(unsafe.Add(a, uint32(e+cO<<3)))
	if uint64(dO) < 18446743528248705024 {
		goto cp
	}
	jJ = base.F64_convert_i32_s(base.I32_wrap_i64(dO))
cq:
	*(*int32)(unsafe.Add(a, uint32(aV+cO<<2))) = base.I32_trunc_sat_f64_u(jJ)
	goto a
bK:
	aU = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto cr
	}
	if c == 0 {
		goto a
	}
	ht = 3
	hu = c & ht
	hv = 0
	if uint32(ht) <= uint32(c-1) {
		goto cs
	}
	cI = hv
ct:
	cJ = aU + cI<<2
	cK = e + cI<<3
	hA = hu
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*uint32)(unsafe.Add(a, uint32(cJ))) = uint32(nL)
	hB = hA - 1
	if hB != 0 {
		cJ = cJ + 4
		cK = cK + 8
		hA = hB
		goto cu
	}
	goto a
bJ:
	aT = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto cv
	}
	if c == 0 {
		goto a
	}
	hc = 3
	hd = c & hc
	he = 0
	if uint32(hc) <= uint32(c-1) {
		goto cw
	}
	cA = he
cx:
	cB = aT + cA<<1
	cC = e + cA<<3
	hi = hd
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(nB)
	hj = hi - 1
	if hj != 0 {
		cB = cB + 2
		cC = cC + 8
		hi = hj
		goto cy
	}
	goto a
bI:
	aS = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto cz
	}
	if c == 0 {
		goto a
	}
	gW = 3
	gX = c & gW
	gY = 0
	if uint32(gW) <= uint32(c-1) {
		goto cA
	}
	cs = gY
cB:
	ct = aS + cs<<1
	cu = e + cs<<3
	g2 = gX
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(nr)
	g3 = g2 - 1
	if g3 != 0 {
		ct = ct + 2
		cu = cu + 8
		g2 = g3
		goto cC
	}
	goto a
bH:
	aP = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto cD
	}
	if c == 0 {
		goto a
	}
	gI = 3
	gJ = c & gI
	gK = 0
	if uint32(gI) <= uint32(c-1) {
		goto cE
	}
	ck = gK
cF:
	cl = aP + ck
	cm = e + ck<<3
	gL = gJ
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(nh)
	gM = 1
	gN = gL - gM
	if gN != 0 {
		cl = cl + gM
		cm = cm + 8
		gL = gN
		goto cG
	}
	goto a
bG:
	aM = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if o != 0 {
		goto cH
	}
	if c == 0 {
		goto a
	}
	gw = 3
	gx = c & gw
	gy = 0
	if uint32(gw) <= uint32(c-1) {
		goto cI
	}
	ca = gy
cJ:
	cb = aM + ca
	cc = e + ca<<3
	gz = gx
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(m7)
	gA = 1
	gB = gz - gA
	if gB != 0 {
		cb = cb + gA
		cc = cc + 8
		gz = gB
		goto cK
	}
	goto a
bC:
	gn = 25494080
	goto bD
bE:
	gp = 25493792
	goto bF
cH:
	if c == 0 {
		goto a
	}
	gq = 3
	gr = c & gq
	gs = 0
	if uint32(gq) <= uint32(c-1) {
		goto cL
	}
	b5 = gs
cM:
	b6 = aM + b5
	b7 = e + b5<<3
	gt = gr
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(m2)
	gu = 1
	gv = gt - gu
	if gv != 0 {
		b6 = b6 + gu
		b7 = b7 + 8
		gt = gv
		goto cN
	}
	goto a
cL:
	J = e
	b3 = gs
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aM + b3
	mY = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(mY)
	mZ = *(*int64)(unsafe.Add(a, uint32(J+8)))
	*(*uint8)(unsafe.Add(a, uint32(aN+1))) = uint8(mZ)
	m0 = *(*int64)(unsafe.Add(a, uint32(J+16)))
	*(*uint8)(unsafe.Add(a, uint32(aN+2))) = uint8(m0)
	m1 = *(*int64)(unsafe.Add(a, uint32(J+24)))
	*(*uint8)(unsafe.Add(a, uint32(aN+3))) = uint8(m1)
	b4 = b3 + 4
	if c&-4 != b4 {
		J = J + 32
		b3 = b4
		goto cO
	}
	if gr == 0 {
		goto a
	}
	b5 = b4
	goto cM
cI:
	K = e
	b8 = gy
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = aM + b8
	m3 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(m3)
	m4 = *(*int64)(unsafe.Add(a, uint32(K+8)))
	*(*uint8)(unsafe.Add(a, uint32(aO+1))) = uint8(m4)
	m5 = *(*int64)(unsafe.Add(a, uint32(K+16)))
	*(*uint8)(unsafe.Add(a, uint32(aO+2))) = uint8(m5)
	m6 = *(*int64)(unsafe.Add(a, uint32(K+24)))
	*(*uint8)(unsafe.Add(a, uint32(aO+3))) = uint8(m6)
	b9 = b8 + 4
	if c&-4 != b9 {
		K = K + 32
		b8 = b9
		goto cP
	}
	if gx == 0 {
		goto a
	}
	ca = b9
	goto cJ
cD:
	if c == 0 {
		goto a
	}
	gC = 3
	gD = c & gC
	gE = 0
	if uint32(gC) <= uint32(c-1) {
		goto cQ
	}
	cf = gE
cR:
	cg = aP + cf
	ch = e + cf<<3
	gF = gD
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(nc)
	gG = 1
	gH = gF - gG
	if gH != 0 {
		cg = cg + gG
		ch = ch + 8
		gF = gH
		goto cS
	}
	goto a
cQ:
	L = e
	cd = gE
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP + cd
	m8 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(m8)
	m9 = *(*int64)(unsafe.Add(a, uint32(L+8)))
	*(*uint8)(unsafe.Add(a, uint32(aQ+1))) = uint8(m9)
	na = *(*int64)(unsafe.Add(a, uint32(L+16)))
	*(*uint8)(unsafe.Add(a, uint32(aQ+2))) = uint8(na)
	nb = *(*int64)(unsafe.Add(a, uint32(L+24)))
	*(*uint8)(unsafe.Add(a, uint32(aQ+3))) = uint8(nb)
	ce = cd + 4
	if c&-4 != ce {
		L = L + 32
		cd = ce
		goto cT
	}
	if gD == 0 {
		goto a
	}
	cf = ce
	goto cR
cE:
	N = e
	ci = gK
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aP + ci
	nd = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(nd)
	ne = *(*int64)(unsafe.Add(a, uint32(N+8)))
	*(*uint8)(unsafe.Add(a, uint32(aR+1))) = uint8(ne)
	nf = *(*int64)(unsafe.Add(a, uint32(N+16)))
	*(*uint8)(unsafe.Add(a, uint32(aR+2))) = uint8(nf)
	ng = *(*int64)(unsafe.Add(a, uint32(N+24)))
	*(*uint8)(unsafe.Add(a, uint32(aR+3))) = uint8(ng)
	cj = ci + 4
	if c&-4 != cj {
		N = N + 32
		ci = cj
		goto cU
	}
	if gJ == 0 {
		goto a
	}
	ck = cj
	goto cF
cz:
	if c == 0 {
		goto a
	}
	gO = 3
	gP = c & gO
	gQ = 0
	if uint32(gO) <= uint32(c-1) {
		goto cV
	}
	co = gQ
cW:
	cp = aS + co<<1
	cq = e + co<<3
	gU = gP
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(nm)
	gV = gU - 1
	if gV != 0 {
		cp = cp + 2
		cq = cq + 8
		gU = gV
		goto cX
	}
	goto a
cV:
	O = aS
	P = e
	gR = gQ
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ni)
	gS = 8
	nj = *(*int64)(unsafe.Add(a, uint32(P+gS)))
	*(*uint16)(unsafe.Add(a, uint32(O+2))) = uint16(nj)
	gT = 4
	nk = *(*int64)(unsafe.Add(a, uint32(P+16)))
	*(*uint16)(unsafe.Add(a, uint32(O+gT))) = uint16(nk)
	nl = *(*int64)(unsafe.Add(a, uint32(P+24)))
	*(*uint16)(unsafe.Add(a, uint32(O+6))) = uint16(nl)
	cn = gR + gT
	if c&-4 != cn {
		O = O + gS
		P = P + 32
		gR = cn
		goto cY
	}
	if gP == 0 {
		goto a
	}
	co = cn
	goto cW
cA:
	Q = aS
	R = e
	gZ = gY
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(nn)
	g0 = 8
	no = *(*int64)(unsafe.Add(a, uint32(R+g0)))
	*(*uint16)(unsafe.Add(a, uint32(Q+2))) = uint16(no)
	g1 = 4
	np = *(*int64)(unsafe.Add(a, uint32(R+16)))
	*(*uint16)(unsafe.Add(a, uint32(Q+g1))) = uint16(np)
	nq = *(*int64)(unsafe.Add(a, uint32(R+24)))
	*(*uint16)(unsafe.Add(a, uint32(Q+6))) = uint16(nq)
	cr = gZ + g1
	if c&-4 != cr {
		Q = Q + g0
		R = R + 32
		gZ = cr
		goto cZ
	}
	if gX == 0 {
		goto a
	}
	cs = cr
	goto cB
cv:
	if c == 0 {
		goto a
	}
	g4 = 3
	g5 = c & g4
	g6 = 0
	if uint32(g4) <= uint32(c-1) {
		goto c0
	}
	cw = g6
c1:
	cx = aT + cw<<1
	cy = e + cw<<3
	ha = g5
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(nw)
	hb = ha - 1
	if hb != 0 {
		cx = cx + 2
		cy = cy + 8
		ha = hb
		goto c2
	}
	goto a
c0:
	S = aT
	T = e
	g7 = g6
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(ns)
	g8 = 8
	nt = *(*int64)(unsafe.Add(a, uint32(T+g8)))
	*(*uint16)(unsafe.Add(a, uint32(S+2))) = uint16(nt)
	g9 = 4
	nu = *(*int64)(unsafe.Add(a, uint32(T+16)))
	*(*uint16)(unsafe.Add(a, uint32(S+g9))) = uint16(nu)
	nv = *(*int64)(unsafe.Add(a, uint32(T+24)))
	*(*uint16)(unsafe.Add(a, uint32(S+6))) = uint16(nv)
	cv = g7 + g9
	if c&-4 != cv {
		S = S + g8
		T = T + 32
		g7 = cv
		goto c3
	}
	if g5 == 0 {
		goto a
	}
	cw = cv
	goto c1
cw:
	U = aT
	V = e
	hf = he
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(nx)
	hg = 8
	ny = *(*int64)(unsafe.Add(a, uint32(V+hg)))
	*(*uint16)(unsafe.Add(a, uint32(U+2))) = uint16(ny)
	hh = 4
	nz = *(*int64)(unsafe.Add(a, uint32(V+16)))
	*(*uint16)(unsafe.Add(a, uint32(U+hh))) = uint16(nz)
	nA = *(*int64)(unsafe.Add(a, uint32(V+24)))
	*(*uint16)(unsafe.Add(a, uint32(U+6))) = uint16(nA)
	cz = hf + hh
	if c&-4 != cz {
		U = U + hg
		V = V + 32
		hf = cz
		goto c4
	}
	if hd == 0 {
		goto a
	}
	cA = cz
	goto cx
cr:
	if c == 0 {
		goto a
	}
	hk = 3
	hl = c & hk
	hm = 0
	if uint32(hk) <= uint32(c-1) {
		goto c5
	}
	cE = hm
c6:
	cF = aU + cE<<2
	cG = e + cE<<3
	hr = hl
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*uint32)(unsafe.Add(a, uint32(cF))) = uint32(nG)
	hs = hr - 1
	if hs != 0 {
		cF = cF + 4
		cG = cG + 8
		hr = hs
		goto c7
	}
	goto a
c5:
	W = aU
	X = e
	hn = hm
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(nC)
	ho = 4
	hp = 8
	nD = *(*int64)(unsafe.Add(a, uint32(X+hp)))
	*(*uint32)(unsafe.Add(a, uint32(W+ho))) = uint32(nD)
	hq = 16
	nE = *(*int64)(unsafe.Add(a, uint32(X+hq)))
	*(*uint32)(unsafe.Add(a, uint32(W+hp))) = uint32(nE)
	nF = *(*int64)(unsafe.Add(a, uint32(X+24)))
	*(*uint32)(unsafe.Add(a, uint32(W+12))) = uint32(nF)
	cD = hn + ho
	if c&-4 != cD {
		W = W + hq
		X = X + 32
		hn = cD
		goto c8
	}
	if hl == 0 {
		goto a
	}
	cE = cD
	goto c6
cs:
	Y = aU
	Z = e
	hw = hv
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(nH)
	hx = 4
	hy = 8
	nI = *(*int64)(unsafe.Add(a, uint32(Z+hy)))
	*(*uint32)(unsafe.Add(a, uint32(Y+hx))) = uint32(nI)
	hz = 16
	nJ = *(*int64)(unsafe.Add(a, uint32(Z+hz)))
	*(*uint32)(unsafe.Add(a, uint32(Y+hy))) = uint32(nJ)
	nK = *(*int64)(unsafe.Add(a, uint32(Z+24)))
	*(*uint32)(unsafe.Add(a, uint32(Y+12))) = uint32(nK)
	cH = hw + hx
	if c&-4 != cH {
		Y = Y + hz
		Z = Z + 32
		hw = cH
		goto c9
	}
	if hu == 0 {
		goto a
	}
	cI = cH
	goto ct
cm:
	if c == 0 {
		goto a
	}
	hC = 0
	if c != 1 {
		goto da
	}
	cM = hC
db:
	dL = *(*int64)(unsafe.Add(a, uint32(e+cM<<3)))
	if uint64(dL) < 18446743528248705024 {
		goto dc
	}
	jG = base.F64_convert_i32_s(base.I32_wrap_i64(dL))
dd:
	*(*int32)(unsafe.Add(a, uint32(aV+cM<<2))) = base.I32_trunc_sat_f64_u(jG)
	goto a
da:
	aW = aV
	aX = e
	hD = hC
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(aX)))
	if uint64(dJ) < 18446743528248705024 {
		goto df
	}
	jE = base.F64_convert_i32_s(base.I32_wrap_i64(dJ))
dg:
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.I32_trunc_sat_f64_u(jE)
	dK = *(*int64)(unsafe.Add(a, uint32(aX+8)))
	if uint64(dK) < 18446743528248705024 {
		goto dh
	}
	jF = base.F64_convert_i32_s(base.I32_wrap_i64(dK))
di:
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = base.I32_trunc_sat_f64_u(jF)
	cL = hD + 2
	if c&-2 != cL {
		aW = aW + 8
		aX = aX + 16
		hD = cL
		goto de
	}
	if c&1 == 0 {
		goto a
	}
	cM = cL
	goto db
df:
	jE = base.F64_reinterpret_i64(dJ)
	goto dg
dh:
	jF = base.F64_reinterpret_i64(dK)
	goto di
dc:
	jG = base.F64_reinterpret_i64(dL)
	goto dd
cn:
	aY = aV
	aZ = e
	hF = hE
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if uint64(dM) < 18446743528248705024 {
		goto dk
	}
	jH = base.F64_convert_i32_s(base.I32_wrap_i64(dM))
dl:
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.I32_trunc_sat_f64_u(jH)
	dN = *(*int64)(unsafe.Add(a, uint32(aZ+8)))
	if uint64(dN) < 18446743528248705024 {
		goto dm
	}
	jI = base.F64_convert_i32_s(base.I32_wrap_i64(dN))
dn:
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = base.I32_trunc_sat_f64_u(jI)
	cN = hF + 2
	if c&-2 != cN {
		aY = aY + 8
		aZ = aZ + 16
		hF = cN
		goto dj
	}
	if c&1 == 0 {
		goto a
	}
	cO = cN
	goto co
dk:
	jH = base.F64_reinterpret_i64(dM)
	goto dl
dm:
	jI = base.F64_reinterpret_i64(dN)
	goto dn
cp:
	jJ = base.F64_reinterpret_i64(dO)
	goto cq
ci:
	if c == 0 {
		goto a
	}
	hG = 3
	hH = c & hG
	hI = 0
	if uint32(hG) <= uint32(c-1) {
		goto do
	}
	cQ = hI
dp:
	cR = a0 + cQ<<2
	cS = e + cQ<<3
	hN = hH
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(cS)))
	*(*float32)(unsafe.Add(a, uint32(cR))) = base.F32_demote_f64(nZ)
	hO = hN - 1
	if hO != 0 {
		cR = cR + 4
		cS = cS + 8
		hN = hO
		goto dq
	}
	goto a
do:
	aa = a0
	ab = e
	hJ = hI
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*float64)(unsafe.Add(a, uint32(ab)))
	*(*float32)(unsafe.Add(a, uint32(aa))) = base.F32_demote_f64(nV)
	hK = 4
	hL = 8
	nW = *(*float64)(unsafe.Add(a, uint32(ab+hL)))
	*(*float32)(unsafe.Add(a, uint32(aa+hK))) = base.F32_demote_f64(nW)
	hM = 16
	nX = *(*float64)(unsafe.Add(a, uint32(ab+hM)))
	*(*float32)(unsafe.Add(a, uint32(aa+hL))) = base.F32_demote_f64(nX)
	nY = *(*float64)(unsafe.Add(a, uint32(ab+24)))
	*(*float32)(unsafe.Add(a, uint32(aa+12))) = base.F32_demote_f64(nY)
	cP = hJ + hK
	if c&-4 != cP {
		aa = aa + hM
		ab = ab + 32
		hJ = cP
		goto dr
	}
	if hH == 0 {
		goto a
	}
	cQ = cP
	goto dp
cj:
	ac = a0
	ad = e
	hS = hR
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	*(*float32)(unsafe.Add(a, uint32(ac))) = base.F32_demote_f64(n0)
	hT = 4
	hU = 8
	n1 = *(*float64)(unsafe.Add(a, uint32(ad+hU)))
	*(*float32)(unsafe.Add(a, uint32(ac+hT))) = base.F32_demote_f64(n1)
	hV = 16
	n2 = *(*float64)(unsafe.Add(a, uint32(ad+hV)))
	*(*float32)(unsafe.Add(a, uint32(ac+hU))) = base.F32_demote_f64(n2)
	n3 = *(*float64)(unsafe.Add(a, uint32(ad+24)))
	*(*float32)(unsafe.Add(a, uint32(ac+12))) = base.F32_demote_f64(n3)
	cT = hS + hT
	if c&-4 != cT {
		ac = ac + hV
		ad = ad + 32
		hS = cT
		goto ds
	}
	if hQ == 0 {
		goto a
	}
	cU = cT
	goto ck
ce:
	if c == 0 {
		goto a
	}
	hY = 3
	hZ = c & hY
	h0 = 0
	if uint32(hY) <= uint32(c-1) {
		goto dt
	}
	h5 = h0
du:
	h6 = h5 << 3
	cY = h6 + a1
	cZ = e + h6
	h7 = hZ
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(cZ)))
	*(*float64)(unsafe.Add(a, uint32(cY))) = n9
	h8 = 8
	h9 = h7 - 1
	if h9 != 0 {
		cY = cY + h8
		cZ = cZ + h8
		h7 = h9
		goto dv
	}
	goto a
dt:
	a2 = 0
	h1 = h0
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = a2 + a1
	a4 = a2 + e
	n5 = *(*float64)(unsafe.Add(a, uint32(a4)))
	*(*float64)(unsafe.Add(a, uint32(a3))) = n5
	h2 = 8
	n6 = *(*float64)(unsafe.Add(a, uint32(a4+h2)))
	*(*float64)(unsafe.Add(a, uint32(a3+h2))) = n6
	h3 = 16
	n7 = *(*float64)(unsafe.Add(a, uint32(a4+h3)))
	*(*float64)(unsafe.Add(a, uint32(a3+h3))) = n7
	h4 = 24
	n8 = *(*float64)(unsafe.Add(a, uint32(a4+h4)))
	*(*float64)(unsafe.Add(a, uint32(a3+h4))) = n8
	cX = h1 + 4
	if c&-4 != cX {
		a2 = a2 + 32
		h1 = cX
		goto dw
	}
	if hZ == 0 {
		goto a
	}
	h5 = cX
	goto du
cf:
	a5 = 0
	id = ic
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = a5 + a1
	a7 = a5 + e
	oa = *(*float64)(unsafe.Add(a, uint32(a7)))
	*(*float64)(unsafe.Add(a, uint32(a6))) = oa
	ie = 8
	ob = *(*float64)(unsafe.Add(a, uint32(a7+ie)))
	*(*float64)(unsafe.Add(a, uint32(a6+ie))) = ob
	ig = 16
	oc = *(*float64)(unsafe.Add(a, uint32(a7+ig)))
	*(*float64)(unsafe.Add(a, uint32(a6+ig))) = oc
	ih = 24
	od = *(*float64)(unsafe.Add(a, uint32(a7+ih)))
	*(*float64)(unsafe.Add(a, uint32(a6+ih))) = od
	c0 = id + 4
	if c&-4 != c0 {
		a5 = a5 + 32
		id = c0
		goto dx
	}
	if ib == 0 {
		goto a
	}
	ii = c0
	goto cg
b7:
	if c == 0 {
		goto a
	}
	in = 0
	if c != 1 {
		goto dy
	}
	c7 = in
dz:
	iv = *(*int32)(unsafe.Add(a, uint32(e+c7<<3)))
	iw = 0
	if iw < iv {
		goto dA
	}
	c8 = iw
dB:
	if 255 <= c8 {
		goto dC
	}
	ix = c8
dD:
	*(*uint8)(unsafe.Add(a, uint32(c7+a8))) = uint8(ix)
	goto a
dy:
	a9 = e
	c3 = in
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = c3 + a8
	ip = *(*int32)(unsafe.Add(a, uint32(a9)))
	iq = 0
	if iq < ip {
		goto dF
	}
	c4 = iq
dG:
	if 255 <= c4 {
		goto dH
	}
	ir = c4
dI:
	*(*uint8)(unsafe.Add(a, uint32(io))) = uint8(ir)
	is = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	it = 0
	if it < is {
		goto dJ
	}
	c5 = it
dK:
	if 255 <= c5 {
		goto dL
	}
	iu = c5
dM:
	*(*uint8)(unsafe.Add(a, uint32(io+1))) = uint8(iu)
	c6 = c3 + 2
	if c&-2 != c6 {
		a9 = a9 + 16
		c3 = c6
		goto dE
	}
	if c&1 == 0 {
		goto a
	}
	c7 = c6
	goto dz
dF:
	c4 = ip
	goto dG
dH:
	ir = 255
	goto dI
dJ:
	c5 = is
	goto dK
dL:
	iu = 255
	goto dM
dA:
	c8 = iv
	goto dB
dC:
	ix = 255
	goto dD
b8:
	ba = e
	c9 = iy
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = c9 + a8
	iA = *(*int32)(unsafe.Add(a, uint32(ba)))
	iB = 0
	if iB < iA {
		goto dO
	}
	da = iB
dP:
	if 255 <= da {
		goto dQ
	}
	iC = da
dR:
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(iC)
	iD = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	iE = 0
	if iE < iD {
		goto dS
	}
	db = iE
dT:
	if 255 <= db {
		goto dU
	}
	iF = db
dV:
	*(*uint8)(unsafe.Add(a, uint32(iz+1))) = uint8(iF)
	dc = c9 + 2
	if c&-2 != dc {
		ba = ba + 16
		c9 = dc
		goto dN
	}
	if c&1 == 0 {
		goto a
	}
	dd = dc
	goto b9
dO:
	da = iA
	goto dP
dQ:
	iC = 255
	goto dR
dS:
	db = iD
	goto dT
dU:
	iF = 255
	goto dV
ca:
	de = iG
	goto cb
cc:
	iI = 255
	goto cd
b3:
	if c == 0 {
		goto a
	}
	iK = c
	df = e
	dg = iJ
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if dh != 0 {
		goto dX
	}
	jm = 0
dY:
	*(*int64)(unsafe.Add(a, uint32(dg))) = jm
	iL = 8
	iM = iK - 1
	if iM != 0 {
		iK = iM
		df = df + iL
		dg = dg + iL
		goto dW
	}
	goto a
dX:
	l6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(dh) < 3 {
		goto dZ
	}
	di = l6
d0:
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(di))))
	if dh != 1 {
		goto d1
	}
	dP = jk
d2:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if l7&8 != 0 {
		goto d3
	}
	jl = dP
d4:
	jm = jl
	goto dY
dZ:
	di = bb + 8
	goto d0
d1:
	nM = int64(*(*uint32)(unsafe.Add(a, uint32(di)+4)))
	dP = nM<<32 | jk
	goto d2
d3:
	jl = 0 - dP
	goto d4
b5:
	l8 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(dl) < 3 {
		goto d5
	}
	dm = l8
d6:
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(dm))))
	if dl != 1 {
		goto d7
	}
	dQ = jn
d8:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if l9&8 != 0 {
		goto d9
	}
	jo = dQ
ea:
	jp = jo
	goto b6
d5:
	dm = bc + 8
	goto d6
d7:
	nN = int64(*(*uint32)(unsafe.Add(a, uint32(dm)+4)))
	dQ = nN<<32 | jn
	goto d8
d9:
	jo = 0 - dQ
	goto ea
bZ:
	if c == 0 {
		goto a
	}
	iR = c
	dn = e
	do = iQ
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if dp != 0 {
		goto ec
	}
	js = 0
ed:
	*(*int64)(unsafe.Add(a, uint32(do))) = js
	iS = 8
	iT = iR - 1
	if iT != 0 {
		iR = iT
		dn = dn + iS
		do = do + iS
		goto eb
	}
	goto a
ec:
	ma = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(dp) < 3 {
		goto ee
	}
	dq = ma
ef:
	jq = int64(*(*uint32)(unsafe.Add(a, uint32(dq))))
	if dp != 1 {
		goto eg
	}
	dR = jq
eh:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if mb&8 != 0 {
		goto ei
	}
	jr = dR
ej:
	js = jr
	goto ed
ee:
	dq = bd + 8
	goto ef
eg:
	nO = int64(*(*uint32)(unsafe.Add(a, uint32(dq)+4)))
	dR = nO<<32 | jq
	goto eh
ei:
	jr = 0 - dR
	goto ej
b1:
	mc = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if uint32(dt) < 3 {
		goto ek
	}
	du = mc
el:
	jt = int64(*(*uint32)(unsafe.Add(a, uint32(du))))
	if dt != 1 {
		goto em
	}
	dS = jt
en:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if md&8 != 0 {
		goto eo
	}
	ju = dS
ep:
	jv = ju
	goto b2
ek:
	du = be + 8
	goto el
em:
	nP = int64(*(*uint32)(unsafe.Add(a, uint32(du)+4)))
	dS = nP<<32 | jt
	goto en
eo:
	ju = 0 - dS
	goto ep
bU:
	if c == 0 {
		goto a
	}
	iY = c
	dv = e
	dw = iX
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int64)(unsafe.Add(a, uint32(dv)))
	al = base.I32_wrap_i64(int64(uint64(bh)>>48)) & 32768
	ae = base.I32_wrap_i64(int64(uint64(bh) >> 32))
	am = ae & 2147483647
	if 2146435072 <= uint32(am) {
		goto er
	}
	if 1089470464 <= uint32(am) {
		goto es
	}
	i0 = base.I32_wrap_i64(bh)
	if 1058013184 <= uint32(am) {
		goto et
	}
	if uint32(am) < 1046478848 {
		an = al
		goto i
	}
	dx = ae&1048575 | 1048576
	i2 = int32(uint32(am) >> 20)
	i3 = 1018 - i2
	i4 = int32(uint32(dx) >> (uint(1019-i2) % 32))
	i5 = -1
	an = int32(uint32(dx)>>(uint(i3)%32))&(i4|base.B2i32(dx&int32(int64(i5<<(uint(i3)%32))^int64(i5))|i0 != 0))&1 + (i4 | al)
i:
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(an)
	i6 = iY - 1
	if i6 != 0 {
		iY = i6
		dv = dv + 8
		dw = dw + 2
		goto eq
	}
	goto a
er:
	if bh&4503599627370495 == 0 {
		goto eu
	}
	iZ = int32(uint32(ae)>>10)&511 | 512
ev:
	an = al | iZ | 31744
	goto i
eu:
	iZ = 0
	goto ev
es:
	an = al | 31744
	goto i
et:
	i1 = int32(uint32(ae) >> 10)
	an = (i1|base.B2i32(ae&511|i0 != 0))&int32(uint32(ae)>>9)&1 + (i1&2097151 - 1032192 | al)
	goto i
bW:
	if bi&4503599627370495 == 0 {
		goto ew
	}
	i8 = int32(uint32(af)>>10)&511 | 512
ex:
	aq = ao | i8 | 31744
	goto h
ew:
	i8 = 0
	goto ex
bX:
	aq = ao | 31744
	goto h
bY:
	ja = int32(uint32(af) >> 10)
	aq = (ja|base.B2i32(af&511|i9 != 0))&int32(uint32(af)>>9)&1 + (ja&2097151 - 1032192 | ao)
	goto h
bS:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = jh
	goto bT
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, jw, d, jx, jy, jz, jA, jB, jC, jD, dW, jE, dX, b3, dY, dZ int32
	var d0, U, N, d1, b4, d2, d3, d4, b5, d5, d6, d7, b6, d8, d9, ea int32
	var b7, eb, ec, b8, ag, jF, jG, ed, jH, ee, b9, ef, eg, eh, a4, a5 int32
	var a6, a7, a8, aE, jI, jJ, ei, jK, ej, ca, ek, el, em, jL, jM, jN int32
	var jO, en, jP, eo, cb, ep, eq, er, G, es, aa, V, cc, cd, et, eu int32
	var ce, cf, q, O, ev, cg, ew, ex, ey, ez, ch, eA, eB, eC, ci, eD int32
	var eE, eF, cj, eG, eH, ck, ah, jQ, jR, jS, aF, eI, eJ, eK, a9, ba int32
	var bb, bc, z, aG, jT, jU, jV, aH, eL, eM, eN, jW, jX, jY, jZ, aI int32
	var eO, eP, eQ, eR, cl, eS, eT, eU, eV, cm, eW, eX, eY, cn, eZ, e0 int32
	var e1, co, e2, e3, cp, ai, j0, j1, j2, aJ, e4, e5, e6, bd, be, bf int32
	var bg, cq, cr, j3, cs, ct, j4, j5, j6, j7, j8, aj, e7, e8, e9, cu int32
	var cv, fa, fb, cw, cx, cy, cz, cA, bh, fc, fd, cB, cC, fe, aK, j9 int32
	var ff, ka, kb, fg, kc, fh, kd, ke, kf, kg, I, D, P, aL, bi, cD int32
	var W, X, cE, fi, cF, fj, fk, fl, fm, fn, cG, fo, fp, fq, cH, fr int32
	var fs, ft, cI, fu, fv, bj, ak, kh, ki, cJ, fw, kj, fx, cK, fy, fz int32
	var fA, fB, fC, kk, kl, km, aM, fD, fE, fF, kn, ko, kp, aN, fG, fH int32
	var fI, bk, bl, bm, bn, bo, bp, kq, kr, fJ, cL, fK, ks, fL, cM, fM int32
	var fN, fO, fP, kt, fQ, aO, aP, fR, cN, fS, fT, x, fU, ku, J, fV int32
	var fW, cO, cP, cQ, cR, cS, fX, cT, kv, kw, kx, fY, ky, cU, fZ, kz int32
	var f0, kA, f1, kB, f2, f3, bq, kC, f4, f5, f6, f7, cV, f8, f9, cW int32
	var br, ga, bs, gb, Q, kD, K, gc, gd, ge, gf, gg, gh, gi, gj, kE int32
	var gk, kF, kG, gl, kH, gm, gn, kI, gp, gq, gr, kJ, kK, kL, kM, aQ int32
	var bt, gs, gt, gu, gv, bu, kN, gw, gx, kO, cX, cY, cZ, gy, aR, gz int32
	var kP, gA, kQ, y, kR, al, kS, gB, gC, gD, gE, gF, gG, c0, kT, am int32
	var an, bv, bw, aS, bx, by, gH, gI, gJ, kU, kV, gK, kW, kX, kY, gL int32
	var kZ, ao, c1, k0, k1, k2, gM, gN, gO, c2, aT, k3, k4, gP, c3, k5 int32
	var gQ, gR, ap, k6, k7, gS, gT, c4, c5, gU, c6, gV, gW, r, g, gX int32
	var c, L, H, E, bz, s, t, c7, k8, u, v, bA, bB, k9, aU, gY int32
	var gZ, g0, la, aV, g1, g2, g3, g4, c8, g5, g6, g7, g8, c9, g9, ha int32
	var hb, da, hc, hd, he, db, hf, hg, dc, bC, bD, bE, bF, A, Y, hh int32
	var aq, lb, hi, dd, hj, hk, hl, bG, lc, ld, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, bH, hA, hB, le, ar, de, lf, lg int32
	var lh, hC, hD, hE, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var bI, bJ, bK, bL, hF, hG, aW, R, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, bM, hY, lu, as, df, lv, lw int32
	var lx, hZ, h0, h1, bN, bO, bP, at, bQ, h2, ly, au, dg, lz, lA, lB int32
	var h3, h4, h5, dh, lC, bR, lD, B, h6, di, h7, h8, F, w, av, h9 int32
	var dj, ia, dk, ib, ic, dl, lE, id, ie, dm, ig, dn, ih, do, ii, lF int32
	var dp, ab, dq, dr, ds, ij, ik, dt, lG, lH, il, bS, du, dv, lI, im int32
	var in, aX, io, aY, lJ, lK, ip, iq, dw, dx, ir, dy, is, it, iu, iv int32
	var iw, dz, ix, dA, iy, dB, dC, iz, lL, lM, lN, iA, iB, lO, lP, iC int32
	var iD, dD, iE, iF, lQ, iG, iH, dE, dF, iI, dG, iJ, iK, iL, iM, iN int32
	var dH, iO, dI, iP, dJ, dK, iQ, lR, Z, ac, ad, lS, iR, lT, aZ, iS int32
	var iT, bT, iU, lU, aw, dL, lV, lW, lX, iV, iW, iX, bU, iY, lY, ax int32
	var dM, lZ, l3, l4, iZ, i0, i1, i2, l5, i3, l6, l7, l8, l9, a0, i4 int32
	var i5, i6, e, h, i, o, p, j, k, ma, mb, i7, mc, i8, dN, bV int32
	var md, S, i9, ja, me, mf, mg, dO, jb, jc, mh, jd, bW, mi, mj, mk int32
	var bX, ml, mm, mn, dP, je, dQ, jf, bY, mo, jg, mp, C, a1, ae, a2 int32
	var a3, jh, ji, jj, ay, mq, T, mr, jk, ms, mt, mu, mv, jl, dR, jm int32
	var jn, jo, mw, mx, my, jp, dS, jq, jr, js, az, l, n, jt, mz, bZ int32
	var mA int32
	var af, ju, aA, mB, mC, mD, mE, mF, mG, aB, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, mP, aC, mQ, mR, mS, mT, mU, aD, mV, mW, mX, mY, dT, mZ int64
	var jv, m0, m1, m2, dU, dV, m3, m4, b0, b1, m5, b2, m6, m7, m8, m9 int64
	_ = kS
	f = 0
	jw = m.G0
	d = jw - 336
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = f
	*(*uint8)(unsafe.Add(a, uint32(d)+280)) = uint8(f)
	m.StepsLeft = b - 1
	jx = Fn7056(m, l0, 11, l1, d+280, 8536702)
	a = m.M
	b = m.StepsLeft
	if jx == f {
		l = d
		n = f
		goto a
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	if jy == 0 {
		goto as
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U == N {
		ag = U
		goto i
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	b4 = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b4
	d2 = d1 & 255
	if 0 <= d1 {
		goto at
	}
	if U == b4 {
		ag = U
		goto i
	}
	d3 = d2 & 127
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(N)+1)))
	b5 = N + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	d5 = d4 & 255
	if 0 <= d4 {
		goto au
	}
	if U == b5 {
		ag = U
		goto i
	}
	d6 = d5<<7&16256 | d3
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	b6 = N + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b6
	d8 = d7 & 255
	if 0 <= d7 {
		goto av
	}
	if U == b6 {
		ag = U
		goto i
	}
	d9 = d8<<14&2080768 | d6
	ea = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	b7 = N + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	eb = ea & 255
	if 0 <= ea {
		goto aw
	}
	if U == b7 {
		ag = U
		goto i
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	b8 = N + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8
	if uint32(ec) <= 15 {
		goto ax
	}
	ag = b8
i:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 8433163
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = jG + ag - jF
	ed = d + 112
	jH = m.G0
	ee = 16
	b9 = jH - ee
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = ed
	m.StepsLeft = b - 1
	ef = Fn5133(m, 8452102, ed)
	a = m.M
	b = m.StepsLeft
	m.G0 = b9 + ee
	if ef == 0 {
		l = d
		n = f
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ef
	if eh == 0 {
		l = d
		n = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	l = d
	n = f
a:
	m.G0 = l + 336
	m.StepsLeft = b
	return n
z:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jt = 0
	mz = m.G0
	bZ = mz - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = jt
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jt
	m.StepsLeft = b - 1
	mA = Fn10873(m, 8584077, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mA
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614587
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = c2
	*(*uint8)(unsafe.Add(a, uint32(d)+280)) = uint8(c2)
	m.StepsLeft = b - 1
	aT = Fn7057(m, l0, 25522442, 4, l1, d+280)
	a = m.M
	b = m.StepsLeft
	if aT == c2 {
		C = l0
		a1 = l1
		ae = d
		a2 = aT
		a3 = f
		goto p
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	if k3 == 0 {
		C = l0
		a1 = l1
		ae = d
		a2 = aT
		a3 = f
		goto p
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+296)))
	if k4 != 0 {
		goto ay
	}
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = dT
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = dT
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+296)) = uint8(gP)
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = dT
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = 27
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = 4294967295
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	*(*int32)(unsafe.Add(a, uint32(l1)+288)) = c3 - gP
	if c3 == 0 {
		goto az
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = gR
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = ap
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gS = ap + k6 - k7
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = gS
	gT = 4
	c4 = k5 + c3<<(uint(gT)%32)
	c5 = c4 - gT
	gU = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = c4 - 8
	gV = *(*int32)(unsafe.Add(a, uint32(c6)))
	gW = ap + (gU - gV)
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = gW
	if gU == gV {
		e = l0
		h = l1
		i = d
		o = c5
		p = c6
		j = aT
		k = f
		goto b
	}
	r = l0
	g = l1
	gX = 0
	c = d
	L = gW
	H = ap
	E = c4 - 16
	bz = gS - ap
	s = c5
	t = c6
	c7 = gR
	k8 = gQ
	u = aT
	v = f
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bB = H + 1
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = bB
	if uint32(bA) < uint32(gX&255) {
		goto aC
	}
	if 14 <= uint32(bA) {
		goto aD
	}
	if bB == L {
		aq = L
		goto j
	}
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	c8 = H + 2
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = c8
	g5 = g4 & 255
	g6 = 0
	if g6 <= g4 {
		goto aE
	}
	if c8 == L {
		aq = L
		goto j
	}
	g7 = g5 & 127
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	c9 = H + 3
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = c9
	g9 = g8 & 255
	if 0 <= g8 {
		goto aF
	}
	if c9 == L {
		aq = L
		goto j
	}
	ha = g9<<7&16256 | g7
	hb = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	da = H + 4
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = da
	hc = hb & 255
	if 0 <= hb {
		goto aG
	}
	if da == L {
		aq = L
		goto j
	}
	hd = hc<<14&2080768 | ha
	he = int32(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	db = H + 5
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = db
	hf = he & 255
	if 0 <= he {
		goto aH
	}
	if db == L {
		aq = L
		goto j
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	dc = H + 6
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = dc
	if 15 < uint32(hg) {
		hh = dc
		goto aI
	}
	A = dc
	Y = hf<<21&266338304 | hg<<28 | hd
aJ:
	if uint32(Y) <= uint32(L-A) {
		goto aK
	}
	hh = A
aI:
	aq = hh
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8489080
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + bz
	lb = m.G0
	hi = 16
	dd = lb - hi
	m.G0 = dd
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = c
	m.StepsLeft = b - 1
	hj = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + hi
	if hj == 0 {
		e = r
		h = g
		i = c
		o = s
		p = t
		j = u
		k = v
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = hj
	if hk == 0 {
		e = r
		h = g
		i = c
		o = s
		p = t
		j = u
		k = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, hk)
	a = m.M
	b = m.StepsLeft
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
b:
	ma = *(*int32)(unsafe.Add(a, uint32(o)))
	mb = *(*int32)(unsafe.Add(a, uint32(p)))
	i7 = ma - mb
	mc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(mc-i8) < uint32(i7) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i7 + i8
	dN = 25522442
	bV = i + 280
	md = m.G0
	S = md - 48
	m.G0 = S
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if i9 == 0 {
		goto F
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ja == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = ja
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = dN
	m.StepsLeft = b - 1
	Fn7053(m, e, 8452175, S+32)
	a = m.M
	b = m.StepsLeft
	me = *(*int32)(unsafe.Add(a, uint32(e)))
	mf = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = me + (mf - mg)
	dO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dO == 0 {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(dO)))
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = jc
	if jb != 0 {
		jf = jb
		goto G
	}
	bY = jc
B:
	m.G0 = S + 48
	if bY != 0 {
		C = e
		a1 = h
		ae = i
		a2 = j
		a3 = k
		goto p
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+296)))
	if mo == 0 {
		C = e
		a1 = h
		ae = i
		a2 = j
		a3 = k
		goto p
	}
	jg = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if jg != 0 {
		goto aL
	}
aM:
	mp = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+296)) = uint8(mp)
	C = e
	a1 = h
	ae = i
	a2 = j
	a3 = k
p:
	if a2 == 0 {
		l = ae
		n = a3
		goto a
	}
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jj = base.B2i32(jh == ji)
	if jh == ji {
		l = ae
		n = jj
		goto a
	}
	ay = 0
	mq = m.G0
	T = mq - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = ay
	*(*uint8)(unsafe.Add(a, uint32(T)+20)) = uint8(ay)
	m.StepsLeft = b - 1
	mr = Fn7057(m, C, ay, ay, a1, T+20)
	a = m.M
	b = m.StepsLeft
	if mr == ay {
		az = ay
		goto k
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+28)))
	if jk == 0 {
		goto aO
	}
	mw = *(*int32)(unsafe.Add(a, uint32(C)))
	mx = *(*int32)(unsafe.Add(a, uint32(T)+24))
	my = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = mw + (mx - my)
	jp = 1
	dS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if dS == 0 {
		az = jp
		goto k
	}
	jq = *(*int32)(unsafe.Add(a, uint32(dS)))
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(dS))) = jr
	if jq == jr {
		az = jp
		goto k
	}
	js = jq
aP:
	m.StepsLeft = b - 1
	Fn1062(m, js)
	a = m.M
	b = m.StepsLeft
	az = base.B2i32(jk != 0)
k:
	m.G0 = T + 32
	if az != 0 {
		goto aN
	}
	l = ae
	n = jj
	goto a
as:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if jz == 0 {
		goto o
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if jA == 0 {
		goto o
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)))
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 8411122
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = jC + jD - jB
	dW = d + 96
	jE = m.G0
	dX = 16
	b3 = jE - dX
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = dW
	m.StepsLeft = b - 1
	dY = Fn5133(m, 8452102, dW)
	a = m.M
	b = m.StepsLeft
	m.G0 = b3 + dX
	if dY == 0 {
		l = d
		n = f
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY
	if d0 == 0 {
		l = d
		n = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, d0)
	a = m.M
	b = m.StepsLeft
	l = d
	n = f
	goto a
H:
	if 100001 <= uint32(aE) {
		goto aQ
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if jL == 0 {
		goto I
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if aE == jM {
		goto I
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 8411122
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = jO + a8 - jN
	en = d + 192
	jP = m.G0
	eo = 16
	cb = jP - eo
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = en
	m.StepsLeft = b - 1
	ep = Fn5133(m, 8452102, en)
	a = m.M
	b = m.StepsLeft
	m.G0 = cb + eo
	if ep == 0 {
		l = d
		n = f
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep
	if er == 0 {
		l = d
		n = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	l = d
	n = f
	goto a
q:
	a8 = a6
	aE = int32(int64(a7<<(uint(a5)%32)) | int64(a4))
	goto H
ax:
	a8 = b8
	aE = eb<<21&266338304 | ec<<28 | d9
	goto H
at:
	a4 = f
	a5 = 0
	a6 = b4
	a7 = d2
	goto q
au:
	a4 = d3
	a5 = 7
	a6 = b5
	a7 = d5
	goto q
av:
	a4 = d6
	a5 = 14
	a6 = b6
	a7 = d8
	goto q
aw:
	a4 = d9
	a5 = 21
	a6 = b7
	a7 = eb
	goto q
aQ:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = 8433140
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = jJ + a8 - jI
	ei = d + 128
	jK = m.G0
	ej = 16
	ca = jK - ej
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = ei
	m.StepsLeft = b - 1
	ek = Fn5133(m, 8452102, ei)
	a = m.M
	b = m.StepsLeft
	m.G0 = ca + ej
	if ek == 0 {
		l = d
		n = f
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ek
	if em == 0 {
		l = d
		n = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	l = d
	n = f
	goto a
I:
	if aE != 0 {
		goto aR
	}
	gK = a8
aS:
	kW = *(*int32)(unsafe.Add(a, uint32(d)+284))
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kW == kX+gK-kY {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8536702
	gL = d + 144
	kZ = m.G0
	ao = kZ - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = gL
	m.StepsLeft = b - 1
	c1 = Fn5133(m, 8471808, gL)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		goto aT
	}
aU:
	m.G0 = ao + 16
	l = d
	n = f
	goto a
aR:
	G = l2 + 48
	es = d + 224
	aa = d + 216
	V = d + 200 | 4
	cc = f
	cd = f
	et = f
	eu = aE
	ce = f
	cf = f
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == O {
		ah = q
		goto l
	}
	ev = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	cg = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cg
	ew = ev & 255
	ex = 0
	if ex <= ev {
		goto aW
	}
	if q == cg {
		ah = q
		goto l
	}
	ey = ew & 127
	ez = int32(*(*int8)(unsafe.Add(a, uint32(O)+1)))
	ch = O + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ch
	eA = ez & 255
	if 0 <= ez {
		goto aX
	}
	if q == ch {
		ah = q
		goto l
	}
	eB = eA<<7&16256 | ey
	eC = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	ci = O + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ci
	eD = eC & 255
	if 0 <= eC {
		goto aY
	}
	if q == ci {
		ah = q
		goto l
	}
	eE = eD<<14&2080768 | eB
	eF = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	cj = O + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cj
	eG = eF & 255
	if 0 <= eF {
		goto aZ
	}
	if q == cj {
		ah = q
		goto l
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	ck = O + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ck
	if uint32(eH) <= 15 {
		goto a0
	}
	ah = ck
l:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(l0)))
	jS = m.G0
	aF = jS - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 8524786
	*(*int32)(unsafe.Add(a, uint32(aF))) = jQ + ah - jR
	m.StepsLeft = b - 1
	eI = Fn5132(m, 8452102, aF)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		goto J
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI
	if eK == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = aF + 16
	l = d
	n = f
	goto a
a1:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	if kU == 0 {
		goto z
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gK = kV
	goto aS
a2:
	if aS != 0 {
		goto o
	}
	l = d
	n = f
	goto a
K:
	if 3 <= uint32(aG) {
		goto a3
	}
	if aG == 1 {
		goto a4
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if jW == 0 {
		goto a5
	}
	switch aG {
	case 0:
		cs = aG
		ct = z
		goto L
	default:
		I = q
		D = z
		P = cc
		aL = 0
		bi = cd & -256
		cD = -1
		W = ce
		X = cf
		cE = 1
	case 2:
		goto a6
	}
M:
	if I == D {
		ak = D
		goto e
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	cF = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cF
	fj = fi & 255
	fk = 0
	if fi < fk {
		goto a7
	}
	bk = cF
	bl = 0
	bm = fk
	bn = fj
C:
	bo = bk
	bp = int32(int64(bn<<(uint(bl)%32)) | int64(bm))
a8:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)))
	fJ = kq + bo - kr
	if uint32(I-bo) < uint32(bp) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo + bp
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	kt = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if fP == kt {
		goto ba
	}
	gA = fP
bb:
	kQ = *(*int32)(unsafe.Add(a, uint32(G)))
	y = kQ + gA*72
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = aD
	kR = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+56)) = uint8(kR)
	if cE != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bi
	mV = *(*int64)(unsafe.Add(a, uint32(d)+248))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(d)+264))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(d)+272))
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = mY
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+56)) = uint8(al)
	kS = base.B2i32(P == al)
	if P == al {
		goto bd
	}
	gB = P
be:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gB
	if P == al {
		goto bf
	}
	gC = 0
bg:
	if P == al {
		goto bh
	}
	gD = 0
bi:
	gE = gC
	gF = gD
	gG = 1
bj:
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = base.I64_extend_i32_u(fJ) | base.I64_extend_i32_u(bp)<<32
	c0 = 1
	kT = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = kT + c0
	an = gG
	bv = c0
	bw = 0
	aS = et & c0
	bx = gE
	by = gF
D:
	if bw != 0 {
		goto bk
	}
bl:
	gI = an
bm:
	if bv != 0 {
		goto bn
	}
	goto a2
r:
	z = ba
	aG = int32(int64(bb<<(uint(a9)%32)) | int64(bc))
	goto K
a0:
	z = ck
	aG = eG<<21&266338304 | eH<<28 | eE
	goto K
aW:
	a9 = 0
	ba = cg
	bb = ew
	bc = ex
	goto r
aX:
	a9 = 7
	ba = ch
	bb = eA
	bc = ey
	goto r
aY:
	a9 = 14
	ba = ci
	bb = eD
	bc = eB
	goto r
aZ:
	a9 = 21
	ba = cj
	bb = eG
	bc = eE
	goto r
a3:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(l0)))
	jV = m.G0
	aH = jV - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 8524750
	*(*int32)(unsafe.Add(a, uint32(aH))) = jT + z - jU
	m.StepsLeft = b - 1
	eL = Fn5132(m, 8452102, aH)
	a = m.M
	b = m.StepsLeft
	if eL == 0 {
		goto N
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL
	if eN == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
N:
	m.G0 = aH + 16
	l = d
	n = f
	goto a
f:
	an = P
	bv = am
	bw = aL
	aS = 0
	bx = W
	by = X
	goto D
bo:
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	kp = m.G0
	aN = kp - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 8399996
	*(*int32)(unsafe.Add(a, uint32(aN))) = kn + cq - ko
	m.StepsLeft = b - 1
	fG = Fn5132(m, 8452102, aN)
	a = m.M
	b = m.StepsLeft
	if fG == 0 {
		goto O
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fG
	if fI == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, fI)
	a = m.M
	b = m.StepsLeft
O:
	m.G0 = aN + 16
	l = d
	n = f
	goto a
bp:
	fB = fu<<21&266338304 | fv<<28 | fs
	if uint32(fB) < 1073741825 {
		bo = bj
		bp = fB
		goto a8
	}
	fC = 0
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(l0)))
	km = m.G0
	aM = km - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 8496379
	*(*int32)(unsafe.Add(a, uint32(aM))) = kk + bj - kl
	m.StepsLeft = b - 1
	fD = Fn5132(m, 8452102, aM)
	a = m.M
	b = m.StepsLeft
	if fD == fC {
		goto P
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fD
	if fF == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, fF)
	a = m.M
	b = m.StepsLeft
P:
	m.G0 = aM + 16
	an = P
	bv = fC
	bw = aL
	aS = 0
	bx = W
	by = X
	goto D
e:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 8498840
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ki + ak - kh
	cJ = 0
	fw = d + 160
	kj = m.G0
	fx = 16
	cK = kj - fx
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = fw
	m.StepsLeft = b - 1
	fy = Fn5133(m, 8452102, fw)
	a = m.M
	b = m.StepsLeft
	m.G0 = cK + fx
	if fy == 0 {
		am = cJ
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy
	if fA == 0 {
		am = cJ
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, fA)
	a = m.M
	b = m.StepsLeft
	am = cJ
	goto f
a7:
	if cF == I {
		goto bq
	}
	fm = fj & 127
	fn = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	cG = D + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	fo = fn & 255
	if 0 <= fn {
		goto br
	}
	if cG == I {
		goto bs
	}
	fp = fo<<7&16256 | fm
	fq = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	cH = D + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cH
	fr = fq & 255
	if 0 <= fq {
		goto bt
	}
	if cH == I {
		goto bu
	}
	fs = fr<<14&2080768 | fp
	ft = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	cI = D + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cI
	fu = ft & 255
	if 0 <= ft {
		goto bv
	}
	if cI == I {
		goto bw
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	bj = D + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	if uint32(fv) < 16 {
		goto bp
	}
	ak = bj
	goto e
Q:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if fl == 1 {
		l = d
		n = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	l = d
	n = f
	goto a
a4:
	I = q
	D = z
	P = cc
	aL = 0
	bi = cd & -256
	cD = -1
	W = ce
	X = cf
	cE = 1
	goto M
a5:
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(l0)))
	jZ = m.G0
	aI = jZ - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 8471655
	*(*int32)(unsafe.Add(a, uint32(aI))) = jX + z - jY
	m.StepsLeft = b - 1
	eO = Fn5132(m, 8452102, aI)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		goto R
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO
	if eQ == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
R:
	m.G0 = aI + 16
	l = d
	n = f
	goto a
L:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(es))) = af
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = 4294967296
	ju = 510
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = ju
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = ju
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4+cs*48))))
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = af
	if j5 == 1 {
		goto bx
	}
	aA = 254
by:
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = aA
	m.StepsLeft = b - 1
	j6 = Fn7150(m, l0, l1, d+184, d+304)
	a = m.M
	b = m.StepsLeft
	if j6 == 0 {
		goto Q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = j8 - ct
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if uint32(j7) < uint32(aj+e7) {
		goto bz
	}
	ff = e7
bA:
	if aj != 0 {
		goto bB
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = aA
	kb = *(*int32)(unsafe.Add(a, uint32(d)+208))
	fg = kb + aj
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = fg
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+328)))
	if kc != 0 {
		goto bD
	}
	fh = 2
bE:
	mD = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = mG
	kd = *(*int32)(unsafe.Add(a, uint32(d)+204))
	ke = *(*int32)(unsafe.Add(a, uint32(d)+212))
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = kg
	D = kf
	P = kd
	aL = 1
	bi = fh
	cD = cs
	W = fg
	X = ke
	cE = 0
	goto M
a6:
	if q == z {
		ai = q
		goto m
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	cl = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
	eS = eR & 255
	eT = 0
	if eT <= eR {
		goto bF
	}
	if q == cl {
		ai = q
		goto m
	}
	eU = eS & 127
	eV = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	cm = z + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cm
	eW = eV & 255
	if 0 <= eV {
		goto bG
	}
	if q == cm {
		ai = q
		goto m
	}
	eX = eW<<7&16256 | eU
	eY = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	cn = z + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cn
	eZ = eY & 255
	if 0 <= eY {
		goto bH
	}
	if q == cn {
		ai = q
		goto m
	}
	e0 = eZ<<14&2080768 | eX
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	co = z + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = co
	e2 = e1 & 255
	if 0 <= e1 {
		goto bI
	}
	if q == co {
		ai = q
		goto m
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	cp = z + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cp
	if uint32(e3) <= 15 {
		goto bJ
	}
	ai = cp
m:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	j2 = m.G0
	aJ = j2 - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 8400017
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j0 + ai - j1
	m.StepsLeft = b - 1
	e4 = Fn5132(m, 8452102, aJ)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto S
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4
	if e6 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = aJ + 16
	l = d
	n = f
	goto a
T:
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if uint32(j3) <= uint32(cr) {
		goto bo
	}
	cs = cr
	ct = cq
	goto L
s:
	cq = bg
	cr = int32(int64(bd<<(uint(be)%32)) | int64(bf))
	goto T
bJ:
	cq = cp
	cr = e2<<21&266338304 | e3<<28 | e0
	goto T
bF:
	bd = eS
	be = 0
	bf = eT
	bg = cl
	goto s
bG:
	bd = eW
	be = 7
	bf = eU
	bg = cm
	goto s
bH:
	bd = eZ
	be = 14
	bf = eX
	bg = cn
	goto s
bI:
	bd = e2
	be = 21
	bf = e0
	bg = co
	goto s
bx:
	aA = 252
	goto by
bz:
	e8 = 1
	if aj != e8 {
		goto bK
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if cw == 1 {
		cB = e8
		goto U
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if cx == 0 {
		goto bL
	}
	if 1073741823 < uint32(cx) {
		goto bM
	}
	cy = 1
	cz = cx << (uint(cy) % 32)
	cA = cw
	bh = cz | base.B2i32(cz != cy<<(uint(0-base.I32_clz(cz-cy))%32))
V:
	m.StepsLeft = b - 1
	fc = Fn1064(m, cA, bh)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(V))) = fc
	fd = 1
bO:
	aK = fd
t:
	if aK == 0 {
		goto Q
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+208))
	ff = j9
	goto bA
U:
	m.StepsLeft = b - 1
	cC = Fn1061(m, cB)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto bP
	}
	fe = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if fe != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	aK = 1
	goto t
bK:
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cu = e9 + aj
	if base.B2i32(uint32(cu) < uint32(e9))|base.B2i32(1073741823 < uint32(cu)) != 0 {
		fd = 0
		goto bO
	}
	cv = 1
	fa = cv << (uint(0-base.I32_clz(cu-cv)) % 32)
	fb = *(*int32)(unsafe.Add(a, uint32(V)))
	if fb != cv {
		cA = fb
		bh = fa
		goto V
	}
	cB = fa
	goto U
bL:
	cA = cw
	bh = 1
	goto V
bM:
	aK = 0
	goto t
bN:
	aK = 0
	goto t
bP:
	aK = 0
	goto t
bQ:
	base.MemoryCopy(m, cC, int32(1), fe)
	goto bR
bB:
	ka = *(*int32)(unsafe.Add(a, uint32(d)+204))
	base.MemoryCopy(m, ka+ff, ct, aj)
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(aa))) = aA
	mB = *(*int64)(unsafe.Add(a, uint32(d)+312))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(d)+320))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = mC
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = aA
	fh = 1
	goto bE
bq:
	ak = I
	goto e
br:
	bk = cG
	bl = 7
	bm = fm
	bn = fo
	goto C
bs:
	ak = I
	goto e
bt:
	bk = cH
	bl = 14
	bm = fp
	bn = fr
	goto C
bu:
	ak = I
	goto e
bv:
	bk = cI
	bl = 21
	bm = fs
	bn = fu
	goto C
bw:
	ak = I
	goto e
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 8528243
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = fJ
	cL = 0
	fK = d + 176
	ks = m.G0
	fL = 16
	cM = ks - fL
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = fK
	m.StepsLeft = b - 1
	fM = Fn5133(m, 8452102, fK)
	a = m.M
	b = m.StepsLeft
	m.G0 = cM + fL
	if fM == 0 {
		am = cL
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM
	if fO == 0 {
		am = cL
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
	am = cL
	goto f
ba:
	fQ = 0
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO != 72 {
		goto bS
	}
	fR = 0
	m.StepsLeft = b - 1
	cN = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	if cN == fR {
		aR = fR
		goto u
	}
	fS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fS == 0 {
		goto W
	}
	fT = 72
	x = fQ
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = x + 72
	ku = *(*int32)(unsafe.Add(a, uint32(fU)))
	J = x + cN
	fV = J + 8
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(fV))) = aB
	*(*int32)(unsafe.Add(a, uint32(J))) = ku
	fW = J + 16
	*(*int64)(unsafe.Add(a, uint32(fW))) = aB
	cO = J + 24
	*(*int64)(unsafe.Add(a, uint32(cO))) = aB
	cP = J + 32
	*(*int64)(unsafe.Add(a, uint32(cP))) = aB
	cQ = J + 40
	*(*int64)(unsafe.Add(a, uint32(cQ))) = aB
	cR = J + 48
	*(*int64)(unsafe.Add(a, uint32(cR))) = aB
	cS = J + 56
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(fX)
	cT = x + 128
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if kv == fX {
		goto X
	}
	kw = *(*int32)(unsafe.Add(a, uint32(x+80)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(x+88)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = kx
	fY = x + 92
	ky = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(J+20))) = ky
	cU = x + 84
	fZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fZ != 1 {
		goto bU
	}
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(J+12))) = f0
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	mL = *(*int64)(unsafe.Add(a, uint32(x+120)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(x+112)))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(x+104)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(x+96)))
	*(*int64)(unsafe.Add(a, uint32(cO))) = mO
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(f0)
	if kA == 0 {
		goto X
	}
bV:
	f1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if f1 != 1 {
		goto bW
	}
bX:
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(kB)
X:
	mP = *(*int64)(unsafe.Add(a, uint32(x+136)))
	*(*int64)(unsafe.Add(a, uint32(J - -64))) = mP
	if uint32(x+144) < uint32(fS*fT+fT) {
		x = fU
		goto bT
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if f2 == 0 {
		goto W
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = f3
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bq+56))))
	if kC == 0 {
		goto Y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	if f4 == 1 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, f4)
	a = m.M
	b = m.StepsLeft
Y:
	f5 = bq + 72
	if uint32(f5) < uint32(f3+f2*72) {
		bq = f5
		goto bY
	}
W:
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f6
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	aR = f6
u:
	if aR == 0 {
		goto bZ
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	gA = kP
	goto bb
Z:
	aR = gy
	goto u
E:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	gy = 1
	goto Z
b0:
	cV = 1
	f8 = 0
	f9 = aP * 144
	cW = aP<<(uint(cV)%32) | base.B2i32(71 < uint32(cV<<(uint(f8-base.I32_clz(f9-cV))%32)-f9))
	m.StepsLeft = b - 1
	br = Fn1061(m, cW*72)
	a = m.M
	b = m.StepsLeft
	if br == f8 {
		gy = fQ
		goto Z
	}
	ga = aO
	bs = 0
	gb = aP
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aO + bs
	kD = *(*int32)(unsafe.Add(a, uint32(Q)))
	K = bs + br
	gc = K + 8
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(gc))) = aC
	*(*int32)(unsafe.Add(a, uint32(K))) = kD
	gd = K + 16
	*(*int64)(unsafe.Add(a, uint32(gd))) = aC
	ge = K + 24
	*(*int64)(unsafe.Add(a, uint32(ge))) = aC
	gf = K + 32
	*(*int64)(unsafe.Add(a, uint32(gf))) = aC
	gg = K + 40
	*(*int64)(unsafe.Add(a, uint32(gg))) = aC
	gh = K + 48
	*(*int64)(unsafe.Add(a, uint32(gh))) = aC
	gi = 56
	gj = K + gi
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(gj))) = uint8(kE)
	gk = Q + gi
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if kF != 0 {
		goto b2
	}
	aQ = ga
	bt = gb
b3:
	gs = -64
	mU = *(*int64)(unsafe.Add(a, uint32(Q-gs)))
	*(*int64)(unsafe.Add(a, uint32(K-gs))) = mU
	gt = 72
	gu = aQ + bt*gt
	gv = bs + gt
	if uint32(aO+gv) < uint32(gu) {
		ga = aQ
		bs = gv
		gb = bt
		goto b1
	}
	if bt == 0 {
		goto b4
	}
	bu = aQ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bu+56))))
	if kN == 0 {
		goto aa
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	if gw == 1 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, gw)
	a = m.M
	b = m.StepsLeft
aa:
	gx = bu + 72
	if uint32(gx) < uint32(gu) {
		bu = gx
		goto b5
	}
	kO = *(*int32)(unsafe.Add(a, uint32(G)))
	cX = kO
	cY = br
	cZ = cW
	goto E
b6:
	m.StepsLeft = b - 1
	f7 = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	if f7 != 0 {
		cX = aO
		cY = f7
		cZ = 1
		goto E
	}
	aR = 0
	goto u
bS:
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aP == 0 {
		goto b6
	}
	if uint32(aP) < 14913081 {
		goto b0
	}
	aR = 0
	goto u
bU:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = fZ
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	*(*int64)(unsafe.Add(a, uint32(cU))) = 1
	mH = *(*int64)(unsafe.Add(a, uint32(x+96)))
	mI = *(*int64)(unsafe.Add(a, uint32(x+104)))
	mJ = *(*int64)(unsafe.Add(a, uint32(x+112)))
	mK = *(*int64)(unsafe.Add(a, uint32(x+120)))
	kz = 1
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(kz)
	*(*int64)(unsafe.Add(a, uint32(cR))) = mK
	*(*int64)(unsafe.Add(a, uint32(cQ))) = mJ
	*(*int64)(unsafe.Add(a, uint32(cP))) = mI
	*(*int64)(unsafe.Add(a, uint32(cO))) = mH
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1062(m, f1)
	a = m.M
	b = m.StepsLeft
	goto bX
b2:
	kG = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = kG
	gl = Q + 16
	kH = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = kH
	gm = 20
	gn = Q + gm
	kI = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(K+gm))) = kI
	gp = Q + 12
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if gq != 1 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K+12))) = 1
b8:
	mQ = *(*int64)(unsafe.Add(a, uint32(Q+48)))
	*(*int64)(unsafe.Add(a, uint32(gh))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(Q+40)))
	*(*int64)(unsafe.Add(a, uint32(gg))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(Q+32)))
	*(*int64)(unsafe.Add(a, uint32(gf))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(Q+24)))
	*(*int64)(unsafe.Add(a, uint32(ge))) = mT
	kJ = 1
	*(*uint8)(unsafe.Add(a, uint32(gj))) = uint8(kJ)
	kK = 0
	*(*uint8)(unsafe.Add(a, uint32(gk))) = uint8(kK)
	kL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = kM
	bt = kL
	goto b3
b7:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = gq
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(gn))) = gr
	*(*int32)(unsafe.Add(a, uint32(gp))) = 1
	*(*int32)(unsafe.Add(a, uint32(gl))) = gr
	goto b8
b4:
	cX = aQ
	cY = br
	cZ = cW
	goto E
bZ:
	gz = 0
	an = P
	bv = gz
	bw = aL
	aS = gz
	bx = W
	by = X
	goto D
bc:
	gE = W
	gF = X
	gG = P
	goto bj
bd:
	gB = al
	goto be
bf:
	gC = W
	goto bg
bh:
	gD = X
	goto bi
bk:
	gH = 1
	if an == gH {
		gI = gH
		goto bm
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto bl
bn:
	gJ = eu - 1
	if gJ == 0 {
		goto a1
	}
	cc = gI
	cd = bi
	et = aS
	eu = gJ
	ce = bx
	cf = by
	goto aV
aT:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k1 + k2 - k0
	m.StepsLeft = b - 1
	gM = Fn5132(m, 8452102, ao)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		goto ab
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM
	if gO == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, gO)
	a = m.M
	b = m.StepsLeft
ab:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto aU
b9:
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
aC:
	k9 = m.G0
	aU = k9 - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 8440697
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + bz
	m.StepsLeft = b - 1
	gY = Fn5132(m, 8452102, aU)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		goto ac
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c+304)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = gY
	if g0 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, g0)
	a = m.M
	b = m.StepsLeft
ac:
	m.G0 = aU + 16
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
aD:
	la = m.G0
	aV = la - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 8525330
	*(*int32)(unsafe.Add(a, uint32(aV))) = bB + bz
	m.StepsLeft = b - 1
	g1 = Fn5132(m, 8452102, aV)
	a = m.M
	b = m.StepsLeft
	if g1 == 0 {
		goto ad
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c+304)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g1
	if g3 == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, g3)
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = aV + 16
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = k8
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = A
	hl = A + bz
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = hl
	bG = A + Y
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bG
	switch bA - 1 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	case 3:
		goto cd
	case 4:
		goto ce
	case 5:
		goto cf
	case 6:
		goto cg
	case 7:
		goto ch
	case 8:
		goto ci
	case 9:
		goto cj
	case 10:
		goto ck
	case 11:
		goto cl
	case 12:
		goto cm
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4294967295
	m.StepsLeft = b - 1
	lc = Fn7426(m, c+248, E, 8512641, c+200)
	a = m.M
	b = m.StepsLeft
	if lc == 0 {
		e = r
		h = g
		i = c
		o = s
		p = t
		j = u
		k = v
		goto b
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(g)+296)))
	if ld == 0 {
		goto z
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = mZ
c:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if l7 != l8 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = bG
	if L != bG {
		gX = bA + 1
		H = bG
		goto aB
	}
	goto b9
v:
	A = bC
	Y = int32(int64(bF<<(uint(bE)%32)) | int64(bD))
	goto aJ
aE:
	bC = c8
	bD = g6
	bE = 0
	bF = g5
	goto v
aF:
	bC = c9
	bD = g7
	bE = 7
	bF = g9
	goto v
aG:
	bC = da
	bD = ha
	bE = 14
	bF = hc
	goto v
aH:
	bC = db
	bD = hd
	bE = 21
	bF = hf
	goto v
ae:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+296)))
	if l5 == 0 {
		goto z
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if i3 != 0 {
		goto co
	}
cp:
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = m8
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = l6
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+212))
	*(*int64)(unsafe.Add(a, uint32(g)+276)) = m9
	goto c
d:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if i2 == 0 {
		e = r
		h = g
		i = c
		o = s
		p = t
		j = u
		k = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, i2)
	a = m.M
	b = m.StepsLeft
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
af:
	if uint32(bL) <= 1000000 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8471142
	bU = c + 248
	iY = c + 32
	lY = m.G0
	ax = lY - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = iY
	m.StepsLeft = b - 1
	dM = Fn5133(m, 8445832, iY)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		goto cr
	}
cs:
	m.G0 = ax + 16
	goto d
w:
	bL = int32(int64(bJ<<(uint(bI)%32)) | int64(bK))
	goto af
cm:
	m.StepsLeft = b - 1
	lt = Fn7427(m, c+248, E, 8497014, 8478596, 1000)
	a = m.M
	b = m.StepsLeft
	if lt == 0 {
		e = r
		h = g
		i = c
		o = s
		p = t
		j = u
		k = v
		goto b
	}
	goto c
cl:
	m.StepsLeft = b - 1
	ls = Fn7427(m, c+248, E, 8508224, 8478596, 1000)
	a = m.M
	b = m.StepsLeft
	if ls != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
ck:
	m.StepsLeft = b - 1
	lr = Fn7428(m, c+248, E, 8497014, 1000000)
	a = m.M
	b = m.StepsLeft
	if lr != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
cj:
	m.StepsLeft = b - 1
	lq = Fn7427(m, c+248, E, 8508224, 8524817, 10000)
	a = m.M
	b = m.StepsLeft
	if lq != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
ci:
	m.StepsLeft = b - 1
	lp = Fn7428(m, c+248, E, 8413119, 100000)
	a = m.M
	b = m.StepsLeft
	if lp != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
ch:
	m.StepsLeft = b - 1
	lo = Fn7428(m, c+248, E, 8413106, 10000000)
	a = m.M
	b = m.StepsLeft
	if lo != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
cg:
	m.StepsLeft = b - 1
	ln = Fn7428(m, c+248, E, 8483554, 1000000)
	a = m.M
	b = m.StepsLeft
	if ln != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
cf:
	m.StepsLeft = b - 1
	lm = Fn7428(m, c+248, E, 8396298, 100)
	a = m.M
	b = m.StepsLeft
	if lm != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
ce:
	m.StepsLeft = b - 1
	ll = Fn7428(m, c+248, E, 8514814, 100000)
	a = m.M
	b = m.StepsLeft
	if ll != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
cd:
	m.StepsLeft = b - 1
	lk = Fn7428(m, c+248, E, 8508224, 1000000)
	a = m.M
	b = m.StepsLeft
	if lk != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
cc:
	m.StepsLeft = b - 1
	lj = Fn7427(m, c+248, E, 8533527, 8481976, 3827160)
	a = m.M
	b = m.StepsLeft
	if lj != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
cb:
	m.StepsLeft = b - 1
	li = Fn7427(m, c+248, E, 8533527, 8483111, 50000)
	a = m.M
	b = m.StepsLeft
	if li != 0 {
		goto c
	}
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
ca:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = hm
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 27
	if Y == hm {
		goto n
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = A + 1
	ho = hn & 255
	hp = 0
	if hp <= hn {
		goto ct
	}
	if Y == 1 {
		goto n
	}
	hq = ho & 127
	hr = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = A + 2
	hs = hr & 255
	if 0 <= hr {
		goto cu
	}
	if Y == 2 {
		goto n
	}
	ht = hs<<7&16256 | hq
	hu = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = A + 3
	hv = hu & 255
	if 0 <= hu {
		goto cv
	}
	if Y == 3 {
		goto n
	}
	hw = hv<<14&2080768 | ht
	hx = int32(*(*int8)(unsafe.Add(a, uint32(A)+3)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = A + 4
	hy = hx & 255
	if 0 <= hx {
		goto cw
	}
	if Y == 4 {
		goto n
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = A + 5
	if !(15 < uint32(hz)) {
		bL = hy<<21&266338304 | hz<<28 | hw
		goto af
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8471142
	bH = c + 248
	hA = 16
	hB = c + hA
	le = m.G0
	ar = le - hA
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hB
	m.StepsLeft = b - 1
	de = Fn5133(m, 8445850, hB)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		goto cx
	}
cy:
	m.G0 = ar + 16
	goto d
ct:
	bI = 0
	bJ = ho
	bK = hp
	goto w
cu:
	bI = 7
	bJ = hs
	bK = hq
	goto w
cv:
	bI = 14
	bJ = hv
	bK = ht
	goto w
cw:
	bI = 21
	bJ = hy
	bK = hw
	goto w
cx:
	lf = *(*int32)(unsafe.Add(a, uint32(bH)))
	lg = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(ar))) = lg + lh - lf
	m.StepsLeft = b - 1
	hC = Fn5132(m, 8452102, ar)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		goto ag
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hC
	if hE == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, hE)
	a = m.M
	b = m.StepsLeft
ag:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto cy
cq:
	if bL == 0 {
		goto ae
	}
	hF = 0
	hG = bL
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+252))
	R = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if aW == R {
		goto g
	}
	hH = R + 1
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = hH
	hI = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	hJ = hI & 255
	hK = 0
	if hK <= hI {
		goto cA
	}
	if aW == hH {
		goto g
	}
	hL = hJ & 127
	hM = R + 2
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = hM
	hN = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	hO = hN & 255
	if 0 <= hN {
		goto cB
	}
	if aW == hM {
		goto g
	}
	hP = hO<<7&16256 | hL
	hQ = R + 3
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = hQ
	hR = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	hS = hR & 255
	if 0 <= hR {
		goto cC
	}
	if aW == hQ {
		goto g
	}
	hT = hS<<14&2080768 | hP
	hU = R + 4
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = hU
	hV = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	hW = hV & 255
	if 0 <= hV {
		goto cD
	}
	if aW == hU {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = R + 5
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if 15 < uint32(hX) {
		goto g
	}
	at = hW<<21&266338304 | hX<<28 | hT
cE:
	if uint32(at) <= 999999 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8471142
	bT = c + 248
	iU = c - -64
	lU = m.G0
	aw = lU - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = iU
	m.StepsLeft = b - 1
	dL = Fn5133(m, 8516604, iU)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		goto cG
	}
cH:
	m.G0 = aw + 16
	goto d
x:
	at = int32(int64(bO<<(uint(bN)%32)) | int64(bP))
	goto cE
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8471142
	bM = c + 248
	hY = c + 48
	lu = m.G0
	as = lu - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = hY
	m.StepsLeft = b - 1
	df = Fn5133(m, 8400175, hY)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto cI
	}
cJ:
	m.G0 = as + 16
	goto d
cA:
	bN = 0
	bO = hJ
	bP = hK
	goto x
cB:
	bN = 7
	bO = hO
	bP = hL
	goto x
cC:
	bN = 14
	bO = hS
	bP = hP
	goto x
cD:
	bN = 21
	bO = hW
	bP = hT
	goto x
cI:
	lv = *(*int32)(unsafe.Add(a, uint32(bM)))
	lw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(as))) = lw + lx - lv
	m.StepsLeft = b - 1
	hZ = Fn5132(m, 8452102, as)
	a = m.M
	b = m.StepsLeft
	if hZ == 0 {
		goto ah
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ
	if h1 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, h1)
	a = m.M
	b = m.StepsLeft
ah:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto cJ
cF:
	if uint32(at) < uint32(hF) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 4294967295
	dh = c + 296
	m.StepsLeft = b - 1
	lC = Fn7426(m, c+248, E, 8471142, dh)
	a = m.M
	b = m.StepsLeft
	if lC == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = at
	bR = 0
	lD = m.G0
	B = lD - 16
	m.G0 = B
	h6 = -2
	di = c + 292
	h7 = *(*int32)(unsafe.Add(a, uint32(di)))
	h8 = h7 * -1640531527
	if uint32(h8) <= 1 {
		goto cL
	}
	F = h8 & h6
cM:
	w = c + 200
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if av == 0 {
		goto cN
	}
	jv = *(*int64)(unsafe.Add(a, uint32(w)))
	h9 = base.I32_wrap_i64(jv) & 255
	dj = int32(uint32(F) >> (uint(h9) % 32))
	ia = 2
	dk = av + dj<<(uint(ia)%32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dk
	ib = 32 - h9
	ic = av + int32(1)<<(uint(ib)%32)<<(uint(ia)%32) + dj*12
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ic
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == 0 {
		goto cO
	}
	if dl&-2 != F {
		goto ai
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ic)))
	if lE != h7 {
		goto ai
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bS = av
	b2 = m1
aj:
	du = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	dv = base.I32_wrap_i64(b2)
	if dv == 0 {
		im = bS
		in = du
		goto ak
	}
	lI = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(lI) < 2 {
		aX = dv
		io = bS
		aY = du
		goto al
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(dv)+4)) = m6
	aZ = 1
y:
	m.G0 = B + 16
	if aZ == 0 {
		goto d
	}
	iS = 1
	iT = hG - iS
	if iT == 0 {
		goto ae
	}
	hF = at + iS
	hG = iT
	goto cz
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8471142
	bQ = c + 248
	h2 = c + 80
	ly = m.G0
	au = ly - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = h2
	m.StepsLeft = b - 1
	dg = Fn5133(m, 8400153, h2)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto cP
	}
cQ:
	m.G0 = au + 16
	goto d
cP:
	lz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	lA = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(au))) = lA + lB - lz
	m.StepsLeft = b - 1
	h3 = Fn5132(m, 8452102, au)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		goto am
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h3
	if h5 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, h5)
	a = m.M
	b = m.StepsLeft
am:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto cQ
cL:
	F = h6
	goto cM
al:
	if F == 0 {
		aZ = bR
		goto y
	}
	if aX == 0 {
		goto cR
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if lM == 1 {
		goto cS
	}
	iB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	iC = 32 - lP
	iD = int32(1) << (uint(iC) % 32)
	if io != 0 {
		goto cT
	}
	dD = 0
cU:
	if uint32(iB+lO) < uint32(int32(uint32(dD*3)>>2)) {
		Z = aX
		ac = F
		ad = aY
		goto h
	}
	iE = 2
	if uint32(iB) < uint32(int32(uint32(dD)>>(uint(iE)%32))) {
		goto cV
	}
	iF = iD
cW:
	m.StepsLeft = b - 1
	lQ = Fn1127(m, w, iF)
	a = m.M
	b = m.StepsLeft
	switch lQ - 1 {
	case 0:
		goto cX
	case 1:
		aZ = bR
		goto y
	default:
		Z = aX
		ac = F
		ad = aY
	}
h:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	lS = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = lS
	m7 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = m7
	iR = 1
	lT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = lT + iR
	aZ = iR
	goto y
ak:
	aX = 0
	io = im
	aY = in
	goto al
cN:
	im = 0
	in = bR
	goto ak
cO:
	m0 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bS = av
	b2 = m0
	goto aj
ai:
	id = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(id)
	ie = -1
	m2 = *(*int64)(unsafe.Add(a, uint32(B)))
	dm = 1
	ig = id
	dn = dl
	ih = dk
	do = av
	ii = dj
	dU = jv
	dV = m2
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ig != 0 {
		dp = B
		ab = do
		b0 = dU
		b1 = dV
		dq = 1
		goto an
	}
	if dn == 1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = dn | 1
	m4 = *(*int64)(unsafe.Add(a, uint32(w)))
	lF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dp = B + 8
	ab = lF
	b0 = m4
	b1 = dV
	dq = 0
an:
	dr = (dm + ii) & int32(int64(ie<<(uint(ib)%32))^int64(ie))
	ds = ab + dr<<2
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ds
	if ab != 0 {
		goto c0
	}
	ij = 0
c1:
	ik = ab + ij<<2 + dr*12
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ik
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt != 0 {
		goto c2
	}
	il = dp
c3:
	*(*int64)(unsafe.Add(a, uint32(B))) = b1
	m5 = *(*int64)(unsafe.Add(a, uint32(il)))
	bS = ab
	b2 = m5
	goto aj
cZ:
	m3 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	dp = B
	ab = do
	b0 = dU
	b1 = m3
	dq = 1
	goto an
c0:
	ij = int32(1) << (uint(32-base.I32_wrap_i64(b0)&255) % 32)
	goto c1
ao:
	dm = dm + 1
	ig = dq
	dn = dt
	ih = ds
	do = ab
	ii = dr
	dU = b0
	dV = b1
	goto cY
c2:
	if dt&-2 != F {
		goto ao
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ik)))
	lH = *(*int32)(unsafe.Add(a, uint32(di)))
	if lG != lH {
		goto ao
	}
	il = B + 8
	goto c3
cR:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	lK = Fn1127(m, w, int32(1)<<(uint(32-lJ)%32))
	a = m.M
	b = m.StepsLeft
	if lK == 2 {
		aZ = bR
		goto y
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	iq = 32 - ip
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = int32(uint32(F) >> (uint(ip) % 32))
	ir = 2
	dy = dw + dx<<(uint(ir)%32)
	is = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(is) < uint32(ir) {
		goto c4
	}
	iu = -1
	iv = dx
	iw = is
	dz = 1
	ix = dy
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(ix))) = iw | dA
	iy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dB = (iv + dz) & int32(int64(iu<<(uint(iq)%32))^int64(iu))
	dC = iy + dB<<2
	iz = *(*int32)(unsafe.Add(a, uint32(dC)))
	if uint32(dA) < uint32(iz) {
		iv = dB
		iw = iz
		dz = dz + dA
		ix = dC
		goto c5
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = iy + int32(1)<<(uint(32-lL)%32)<<2 + dB*12
	ac = F
	ad = dC
	goto h
c4:
	if dw != 0 {
		goto c6
	}
	it = 0
c7:
	Z = dw + it<<2 + dx*12
	ac = F
	ad = dy
	goto h
c6:
	it = int32(1) << (uint(iq) % 32)
	goto c7
cS:
	lN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = lN - iA
	Z = aX
	ac = F | iA
	ad = aY
	goto h
cT:
	dD = iD
	goto cU
cX:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	iH = 32 - iG
	dE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dF = int32(uint32(F) >> (uint(iG) % 32))
	iI = 2
	dG = dE + dF<<(uint(iI)%32)
	iJ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if uint32(iJ) < uint32(iI) {
		goto c8
	}
	iL = -1
	iM = dF
	iN = iJ
	dH = 1
	iO = dG
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(iO))) = iN | dI
	iP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dJ = (iM + dH) & int32(int64(iL<<(uint(iH)%32))^int64(iL))
	dK = iP + dJ<<2
	iQ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if uint32(dI) < uint32(iQ) {
		iM = dJ
		iN = iQ
		dH = dH + dI
		iO = dK
		goto c9
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = iP + int32(1)<<(uint(32-lR)%32)<<2 + dJ*12
	ac = F
	ad = dK
	goto h
cV:
	iF = iE << (uint(iC) % 32)
	goto cW
c8:
	if dE != 0 {
		goto da
	}
	iK = 0
db:
	Z = dE + iK<<2 + dF*12
	ac = F
	ad = dG
	goto h
da:
	iK = int32(1) << (uint(iH) % 32)
	goto db
cG:
	lV = *(*int32)(unsafe.Add(a, uint32(bT)))
	lW = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(aw))) = lW + lX - lV
	m.StepsLeft = b - 1
	iV = Fn5132(m, 8452102, aw)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		goto ap
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iV
	if iX == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, iX)
	a = m.M
	b = m.StepsLeft
ap:
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto cH
cr:
	lZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	l3 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(ax))) = l3 + l4 - lZ
	m.StepsLeft = b - 1
	iZ = Fn5132(m, 8452102, ax)
	a = m.M
	b = m.StepsLeft
	if iZ == 0 {
		goto aq
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = iZ
	if i1 == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, i1)
	a = m.M
	b = m.StepsLeft
aq:
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	goto cs
co:
	m.StepsLeft = b - 1
	Fn1062(m, i3)
	a = m.M
	b = m.StepsLeft
	goto cp
cn:
	l9 = m.G0
	a0 = l9 - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 8471619
	*(*int32)(unsafe.Add(a, uint32(a0))) = hl
	m.StepsLeft = b - 1
	i4 = Fn5132(m, 8452102, a0)
	a = m.M
	b = m.StepsLeft
	if i4 == 0 {
		goto ar
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c+304)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i4
	if i6 == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, i6)
	a = m.M
	b = m.StepsLeft
ar:
	m.G0 = a0 + 16
	e = r
	h = g
	i = c
	o = s
	p = t
	j = u
	k = v
	goto b
A:
	bY = 0
	goto B
G:
	m.StepsLeft = b - 1
	Fn1062(m, jf)
	a = m.M
	b = m.StepsLeft
	goto A
F:
	mh = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = mh - jd
	mi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = mi + mj - (jd + mk)
	if bW == bX {
		goto dc
	}
	if uint32(bX) < uint32(bW) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bX - bW
	m.StepsLeft = b - 1
	Fn7053(m, e, 8523451, S+16)
	a = m.M
	b = m.StepsLeft
de:
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	mm = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ml + (mm - mn)
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dP == 0 {
		goto A
	}
	je = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if je == dQ {
		bY = dQ
		goto B
	}
	jf = je
	goto G
dc:
	bY = 1
	goto B
dd:
	*(*int32)(unsafe.Add(a, uint32(S))) = dN
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bW - bX
	m.StepsLeft = b - 1
	Fn7053(m, e, 8444805, S)
	a = m.M
	b = m.StepsLeft
	goto de
aL:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	goto aM
aO:
	ms = *(*int32)(unsafe.Add(a, uint32(C)))
	mt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 8471872
	*(*int32)(unsafe.Add(a, uint32(T))) = mt + mu - ms
	mv = m.G0
	jl = 16
	dR = mv - jl
	m.G0 = dR
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = T
	m.StepsLeft = b - 1
	jm = Fn5133(m, 8452102, T)
	a = m.M
	b = m.StepsLeft
	m.G0 = dR + jl
	if jm == 0 {
		goto df
	}
	jn = *(*int32)(unsafe.Add(a, uint32(C)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jm
	if jo != 0 {
		js = jo
		goto aP
	}
	az = 0
	goto k
df:
	az = 0
	goto k
}
func Fn8492(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g7, d, g8, g9, c, ha, bS, hb, bz, et, hc, bT, bU, hd, al, bV int32
	var eu, bW, ev, he, hf, ew, hg, bA, ex, hh, bX, bY, hi, am, bZ, ey int32
	var b0, ez, hj, hk, eA, hl, bB, eB, hm, b1, b2, hn, an, b3, eC, b4 int32
	var eD, ho, hp, eE, hq, bC, eF, hr, b5, b6, hs, ao, b7, eG, b8, eH int32
	var ht, hu, eI, hv, bD, eJ, hw, b9, ca, hx, ap, cb, eK, cc, eL, hy int32
	var hz, eM, hA, bE, eN, hB, cd, ce, hC, aq, cf, eO, cg, eP, hD, hE int32
	var eQ, hF, bF, eR, hG, ch, ci, hH, ar, cj, eS, ck, eT, hI, hJ, eU int32
	var hK, bG, eV, hL, cl, cm, hM, as, cn, eW, co, eX, hN, hO, eY, hP int32
	var bH, eZ, hQ, cp, cq, hR, at, cr, e0, cs, e1, hS, hT, e2, hU, bI int32
	var e3, hV, ct, cu, hW, au, cv, e4, cw, e5, hX, hY, e6, hZ, bJ, e7 int32
	var h0, cx, cy, h1, av, cz, e8, cA, e9, h2, h3, fa, h4, bK, fb, h5 int32
	var cB, cC, h6, aw, cD, fc, cE, fd, h7, h8, fe, h9, bL, ff, ia, cF int32
	var cG, ib, ax, cH, fg, cI, fh, ic, id, fi, ie, bM, fj, ig, cJ, cK int32
	var ih, ay, cL, fk, cM, fl, ii, ij, fm, ik, bN, fn, il, cN, cO, im int32
	var az, cP, fo, cQ, fp, in, io, fq, ip, bO, fr, iq, cR, cS, ir, aA int32
	var cT, fs, cU, ft, is, it, fu, iu, bP, fv, iv, cV, cW, iw, aB, cX int32
	var fw, cY, fx, ix, iy, fy, iz, bQ, fz, iA, cZ, c0, iB, aC, c1, fA int32
	var c2, fB, iC, iD, fC, iE, bR, fD, iF, c3, c4, iG, aD, c5, fE, c6 int32
	var fF, iH, iI, c7, f, z, aE, S, iJ, aF, c8, fG, c9, fH, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, aG, da, fI, db, fJ, dc, e, x, fK, aH int32
	var T, iS, aI, dd, fL, de, fM, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, aJ, df, fN, dg, fO, dh, g, A, aK, U, i3, aL, di, fP, dj int32
	var fQ, i4, i5, i6, i7, i8, i9, ja, jb, aM, dk, fR, dl, fS, dm, h int32
	var B, aN, V, jc, aO, dn, fT, do, fU, jd, je, jf, jg, jh, ji, jj int32
	var jk, aP, dp, fV, dq, fW, dr, i, C, aQ, W, jl, aR, ds, fX, dt int32
	var fY, jm, jn, jo, jp, jq, jr, js, jt, aS, du, fZ, dv, f0, dw, j int32
	var D, aT, X, ju, aU, dx, f1, dy, f2, jv, jw, jx, jy, jz, jA, jB int32
	var jC, aV, dz, f3, dA, f4, dB, k, E, aW, Y, jD, aX, dC, f5, dD int32
	var f6, jE, jF, jG, jH, jI, jJ, jK, jL, aY, dE, f7, dF, f8, dG, l int32
	var F, aZ, Z, jM, a0, dH, f9, dI, ga, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, a1, dJ, gb, dK, gc, gd, n, G, a2, aa, jV, a3, dL, ge, dM int32
	var gf, jW, jX, jY, jZ, j0, j1, j2, j3, a4, dN, gg, dO, gh, gi, o int32
	var H, a5, ab, j4, a6, dP, gj, dQ, gk, j5, j6, j7, j8, j9, ka, kb int32
	var kc, a7, dR, gl, dS, gm, gn, p, I, a8, ac, kd, a9, dT, gp, dU int32
	var gq, ke, kf, kg, kh, ki, kj, kk, kl, ba, dV, gr, dW, gs, gt, q int32
	var J, bb, ad, km, bc, dX, gu, dY, gv, kn, ko, kp, kq, kr, ks, kt int32
	var ku, bd, dZ, gw, d0, gx, gy, r, K, be, ae, kv, bf, d1, gz, d2 int32
	var gA, kw, kx, ky, kz, kA, kB, kC, kD, bg, d3, gB, d4, gC, gD, s int32
	var L, bh, af, kE, bi, d5, gE, d6, gF, kF, kG, kH, kI, kJ, kK, kL int32
	var kM, bj, d7, gG, d8, gH, gI, t, N, bk, ag, kN, bl, d9, gJ, ea int32
	var gK, kO, kP, kQ, kR, kS, kT, kU, kV, bm, eb, gL, ec, gM, gN, u int32
	var O, bn, ah, kW, bo, ed, gO, ee, gP, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, bp, ef, gQ, eg, gR, gS, v, P, bq, ai, k5, br, eh, gT, ei int32
	var gU, k6, k7, k8, k9, la, lb, lc, ld, bs, ej, gV, ek, gW, gX, w int32
	var Q, bt, aj, le, bu, el, gY, em, gZ, lf, lg, lh, li, lj, lk, ll int32
	var lm, bv, en, g0, eo, g1, g2, y, R, bw, ak, ln, bx, ep, g3, eq int32
	var g4, lo, lp, lq, lr, ls, lt, lu, by, er, g5, es, g6, lv int32
	var lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int64
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0, l1 int64
	var l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh int64
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int64
	var nk int64
	_ = iI
	g7 = m.G0
	d = g7 - 48
	m.G0 = d
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if g8 != 0 {
		goto b
	}
	g9 = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(g9)
	m.StepsLeft = b - 1
	c = Fn1061(m, 688)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
b:
	lv = *(*int32)(unsafe.Add(a, _consts[21]))
	m.G0 = d + 48
	m.StepsLeft = b
	return lv
ah:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ha)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c))) = 19
	bS = c + 4
	hb = m.G0
	bz = hb - 32
	m.G0 = bz
	et = *(*int32)(unsafe.Add(a, _consts[22]))
	if et == 0 {
		goto ai
	}
	bT = et
aj:
	if bS == bT {
		goto ak
	}
	bU = c + 8
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if hd != 2 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(bS)+28))
	if al == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eu = 0
	if base.B2i32(bV == eu)|base.B2i32(bV == 25542640) == eu {
		goto al
	}
am:
	bW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ev = 0
	if base.B2i32(bW == ev)|base.B2i32(bW == 25542640) == ev {
		goto an
	}
ao:
	if al == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
u:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(he)
	m.StepsLeft = b - 1
	Fn8478(m, bU, bT+4)
	a = m.M
	b = m.StepsLeft
ak:
	m.G0 = bz + 32
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(hf)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25543456
	ew = c + 40
	hg = m.G0
	bA = hg - 32
	m.G0 = bA
	ex = *(*int32)(unsafe.Add(a, _consts[22]))
	if ex == 0 {
		goto ap
	}
	bX = ex
aq:
	if ew == bX {
		goto ar
	}
	bY = c + 44
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if hi != 2 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(ew)+28))
	if am == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ey = 0
	if base.B2i32(bZ == ey)|base.B2i32(bZ == 25542640) == ey {
		goto as
	}
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ez = 0
	if base.B2i32(b0 == ez)|base.B2i32(b0 == 25542640) == ez {
		goto au
	}
av:
	if am == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
v:
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(hj)
	m.StepsLeft = b - 1
	Fn8478(m, bY, bX+4)
	a = m.M
	b = m.StepsLeft
ar:
	m.G0 = bA + 32
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25543456
	eA = c + 76
	hl = m.G0
	bB = hl - 32
	m.G0 = bB
	eB = *(*int32)(unsafe.Add(a, _consts[22]))
	if eB == 0 {
		goto aw
	}
	b1 = eB
ax:
	if eA == b1 {
		goto ay
	}
	b2 = c + 80
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if hn != 2 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(eA)+28))
	if an == 0 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eC = 0
	if base.B2i32(b3 == eC)|base.B2i32(b3 == 25542640) == eC {
		goto az
	}
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eD = 0
	if base.B2i32(b4 == eD)|base.B2i32(b4 == 25542640) == eD {
		goto aB
	}
aC:
	if an == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
w:
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(ho)
	m.StepsLeft = b - 1
	Fn8478(m, b2, b1+4)
	a = m.M
	b = m.StepsLeft
ay:
	m.G0 = bB + 32
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25543456
	eE = c + 112
	hq = m.G0
	bC = hq - 32
	m.G0 = bC
	eF = *(*int32)(unsafe.Add(a, _consts[22]))
	if eF == 0 {
		goto aD
	}
	b5 = eF
aE:
	if eE == b5 {
		goto aF
	}
	b6 = c + 116
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if hs != 2 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(eE)+28))
	if ao == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eG = 0
	if base.B2i32(b7 == eG)|base.B2i32(b7 == 25542640) == eG {
		goto aG
	}
aH:
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eH = 0
	if base.B2i32(b8 == eH)|base.B2i32(b8 == 25542640) == eH {
		goto aI
	}
aJ:
	if ao == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
x:
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ht)
	m.StepsLeft = b - 1
	Fn8478(m, b6, b5+4)
	a = m.M
	b = m.StepsLeft
aF:
	m.G0 = bC + 32
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(hu)
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25543456
	eI = c + 148
	hv = m.G0
	bD = hv - 32
	m.G0 = bD
	eJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if eJ == 0 {
		goto aK
	}
	b9 = eJ
aL:
	if eI == b9 {
		goto aM
	}
	ca = c + 152
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if hx != 2 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(eI)+28))
	if ap == 0 {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eK = 0
	if base.B2i32(cb == eK)|base.B2i32(cb == 25542640) == eK {
		goto aN
	}
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eL = 0
	if base.B2i32(cc == eL)|base.B2i32(cc == 25542640) == eL {
		goto aP
	}
aQ:
	if ap == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
y:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(hy)
	m.StepsLeft = b - 1
	Fn8478(m, ca, b9+4)
	a = m.M
	b = m.StepsLeft
aM:
	m.G0 = bD + 32
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(hz)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543456
	eM = c + 184
	hA = m.G0
	bE = hA - 32
	m.G0 = bE
	eN = *(*int32)(unsafe.Add(a, _consts[22]))
	if eN == 0 {
		goto aR
	}
	cd = eN
aS:
	if eM == cd {
		goto aT
	}
	ce = c + 188
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if hC != 2 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(eM)+28))
	if aq == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eO = 0
	if base.B2i32(cf == eO)|base.B2i32(cf == 25542640) == eO {
		goto aU
	}
aV:
	cg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eP = 0
	if base.B2i32(cg == eP)|base.B2i32(cg == 25542640) == eP {
		goto aW
	}
aX:
	if aq == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
z:
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(hD)
	m.StepsLeft = b - 1
	Fn8478(m, ce, cd+4)
	a = m.M
	b = m.StepsLeft
aT:
	m.G0 = bE + 32
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(hE)
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 25543456
	eQ = c + 220
	hF = m.G0
	bF = hF - 32
	m.G0 = bF
	eR = *(*int32)(unsafe.Add(a, _consts[22]))
	if eR == 0 {
		goto aY
	}
	ch = eR
aZ:
	if eQ == ch {
		goto a0
	}
	ci = c + 224
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if hH != 2 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(eQ)+28))
	if ar == 0 {
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eS = 0
	if base.B2i32(cj == eS)|base.B2i32(cj == 25542640) == eS {
		goto a1
	}
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eT = 0
	if base.B2i32(ck == eT)|base.B2i32(ck == 25542640) == eT {
		goto a3
	}
a4:
	if ar == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
A:
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(hI)
	m.StepsLeft = b - 1
	Fn8478(m, ci, ch+4)
	a = m.M
	b = m.StepsLeft
a0:
	m.G0 = bF + 32
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(hJ)
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 25543456
	eU = c + 256
	hK = m.G0
	bG = hK - 32
	m.G0 = bG
	eV = *(*int32)(unsafe.Add(a, _consts[22]))
	if eV == 0 {
		goto a5
	}
	cl = eV
a6:
	if eU == cl {
		goto a7
	}
	cm = c + 260
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if hM != 2 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(eU)+28))
	if as == 0 {
		goto B
	}
	cn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eW = 0
	if base.B2i32(cn == eW)|base.B2i32(cn == 25542640) == eW {
		goto a8
	}
a9:
	co = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eX = 0
	if base.B2i32(co == eX)|base.B2i32(co == 25542640) == eX {
		goto ba
	}
bb:
	if as == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
B:
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(hN)
	m.StepsLeft = b - 1
	Fn8478(m, cm, cl+4)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = bG + 32
	hO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 25543456
	eY = c + 292
	hP = m.G0
	bH = hP - 32
	m.G0 = bH
	eZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if eZ == 0 {
		goto bc
	}
	cp = eZ
bd:
	if eY == cp {
		goto be
	}
	cq = c + 296
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if hR != 2 {
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(eY)+28))
	if at == 0 {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(at)+8))
	e0 = 0
	if base.B2i32(cr == e0)|base.B2i32(cr == 25542640) == e0 {
		goto bf
	}
bg:
	cs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	e1 = 0
	if base.B2i32(cs == e1)|base.B2i32(cs == 25542640) == e1 {
		goto bh
	}
bi:
	if at == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
C:
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(hS)
	m.StepsLeft = b - 1
	Fn8478(m, cq, cp+4)
	a = m.M
	b = m.StepsLeft
be:
	m.G0 = bH + 32
	hT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+332)) = uint8(hT)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 25543456
	e2 = c + 328
	hU = m.G0
	bI = hU - 32
	m.G0 = bI
	e3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e3 == 0 {
		goto bj
	}
	ct = e3
bk:
	if e2 == ct {
		goto bl
	}
	cu = c + 332
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if hW != 2 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(e2)+28))
	if au == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e4 = 0
	if base.B2i32(cv == e4)|base.B2i32(cv == 25542640) == e4 {
		goto bm
	}
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e5 = 0
	if base.B2i32(cw == e5)|base.B2i32(cw == 25542640) == e5 {
		goto bo
	}
bp:
	if au == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
D:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(hX)
	m.StepsLeft = b - 1
	Fn8478(m, cu, ct+4)
	a = m.M
	b = m.StepsLeft
bl:
	m.G0 = bI + 32
	hY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(hY)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 25543456
	e6 = c + 364
	hZ = m.G0
	bJ = hZ - 32
	m.G0 = bJ
	e7 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e7 == 0 {
		goto bq
	}
	cx = e7
br:
	if e6 == cx {
		goto bs
	}
	cy = c + 368
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if h1 != 2 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(e6)+28))
	if av == 0 {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(av)+8))
	e8 = 0
	if base.B2i32(cz == e8)|base.B2i32(cz == 25542640) == e8 {
		goto bt
	}
bu:
	cA = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e9 = 0
	if base.B2i32(cA == e9)|base.B2i32(cA == 25542640) == e9 {
		goto bv
	}
bw:
	if av == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
E:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(h2)
	m.StepsLeft = b - 1
	Fn8478(m, cy, cx+4)
	a = m.M
	b = m.StepsLeft
bs:
	m.G0 = bJ + 32
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+404)) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 25543456
	fa = c + 400
	h4 = m.G0
	bK = h4 - 32
	m.G0 = bK
	fb = *(*int32)(unsafe.Add(a, _consts[22]))
	if fb == 0 {
		goto bx
	}
	cB = fb
by:
	if fa == cB {
		goto bz
	}
	cC = c + 404
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if h6 != 2 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(fa)+28))
	if aw == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fc = 0
	if base.B2i32(cD == fc)|base.B2i32(cD == 25542640) == fc {
		goto bA
	}
bB:
	cE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fd = 0
	if base.B2i32(cE == fd)|base.B2i32(cE == 25542640) == fd {
		goto bC
	}
bD:
	if aw == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
F:
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(h7)
	m.StepsLeft = b - 1
	Fn8478(m, cC, cB+4)
	a = m.M
	b = m.StepsLeft
bz:
	m.G0 = bK + 32
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+440)) = uint8(h8)
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 25543456
	fe = c + 436
	h9 = m.G0
	bL = h9 - 32
	m.G0 = bL
	ff = *(*int32)(unsafe.Add(a, _consts[22]))
	if ff == 0 {
		goto bE
	}
	cF = ff
bF:
	if fe == cF {
		goto bG
	}
	cG = c + 440
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if ib != 2 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(fe)+28))
	if ax == 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fg = 0
	if base.B2i32(cH == fg)|base.B2i32(cH == 25542640) == fg {
		goto bH
	}
bI:
	cI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fh = 0
	if base.B2i32(cI == fh)|base.B2i32(cI == 25542640) == fh {
		goto bJ
	}
bK:
	if ax == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
G:
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(ic)
	m.StepsLeft = b - 1
	Fn8478(m, cG, cF+4)
	a = m.M
	b = m.StepsLeft
bG:
	m.G0 = bL + 32
	id = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+476)) = uint8(id)
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 25543456
	fi = c + 472
	ie = m.G0
	bM = ie - 32
	m.G0 = bM
	fj = *(*int32)(unsafe.Add(a, _consts[22]))
	if fj == 0 {
		goto bL
	}
	cJ = fj
bM:
	if fi == cJ {
		goto bN
	}
	cK = c + 476
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if ih != 2 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(fi)+28))
	if ay == 0 {
		goto H
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fk = 0
	if base.B2i32(cL == fk)|base.B2i32(cL == 25542640) == fk {
		goto bO
	}
bP:
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fl = 0
	if base.B2i32(cM == fl)|base.B2i32(cM == 25542640) == fl {
		goto bQ
	}
bR:
	if ay == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
H:
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(ii)
	m.StepsLeft = b - 1
	Fn8478(m, cK, cJ+4)
	a = m.M
	b = m.StepsLeft
bN:
	m.G0 = bM + 32
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(ij)
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = 25543456
	fm = c + 508
	ik = m.G0
	bN = ik - 32
	m.G0 = bN
	fn = *(*int32)(unsafe.Add(a, _consts[22]))
	if fn == 0 {
		goto bS
	}
	cN = fn
bT:
	if fm == cN {
		goto bU
	}
	cO = c + 512
	im = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if im != 2 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(fm)+28))
	if az == 0 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fo = 0
	if base.B2i32(cP == fo)|base.B2i32(cP == 25542640) == fo {
		goto bV
	}
bW:
	cQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fp = 0
	if base.B2i32(cQ == fp)|base.B2i32(cQ == 25542640) == fp {
		goto bX
	}
bY:
	if az == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
I:
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(in)
	m.StepsLeft = b - 1
	Fn8478(m, cO, cN+4)
	a = m.M
	b = m.StepsLeft
bU:
	m.G0 = bN + 32
	io = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+548)) = uint8(io)
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 25543456
	fq = c + 544
	ip = m.G0
	bO = ip - 32
	m.G0 = bO
	fr = *(*int32)(unsafe.Add(a, _consts[22]))
	if fr == 0 {
		goto bZ
	}
	cR = fr
b0:
	if fq == cR {
		goto b1
	}
	cS = c + 548
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if ir != 2 {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(fq)+28))
	if aA == 0 {
		goto J
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fs = 0
	if base.B2i32(cT == fs)|base.B2i32(cT == 25542640) == fs {
		goto b2
	}
b3:
	cU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ft = 0
	if base.B2i32(cU == ft)|base.B2i32(cU == 25542640) == ft {
		goto b4
	}
b5:
	if aA == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
J:
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(is)
	m.StepsLeft = b - 1
	Fn8478(m, cS, cR+4)
	a = m.M
	b = m.StepsLeft
b1:
	m.G0 = bO + 32
	it = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(it)
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 25543456
	fu = c + 580
	iu = m.G0
	bP = iu - 32
	m.G0 = bP
	fv = *(*int32)(unsafe.Add(a, _consts[22]))
	if fv == 0 {
		goto b6
	}
	cV = fv
b7:
	if fu == cV {
		goto b8
	}
	cW = c + 584
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if iw != 2 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(fu)+28))
	if aB == 0 {
		goto K
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fw = 0
	if base.B2i32(cX == fw)|base.B2i32(cX == 25542640) == fw {
		goto b9
	}
ca:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fx = 0
	if base.B2i32(cY == fx)|base.B2i32(cY == 25542640) == fx {
		goto cb
	}
cc:
	if aB == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
K:
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(ix)
	m.StepsLeft = b - 1
	Fn8478(m, cW, cV+4)
	a = m.M
	b = m.StepsLeft
b8:
	m.G0 = bP + 32
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+620)) = uint8(iy)
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 25543456
	fy = c + 616
	iz = m.G0
	bQ = iz - 32
	m.G0 = bQ
	fz = *(*int32)(unsafe.Add(a, _consts[22]))
	if fz == 0 {
		goto cd
	}
	cZ = fz
ce:
	if fy == cZ {
		goto cf
	}
	c0 = c + 620
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if iB != 2 {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(fy)+28))
	if aC == 0 {
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fA = 0
	if base.B2i32(c1 == fA)|base.B2i32(c1 == 25542640) == fA {
		goto cg
	}
ch:
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fB = 0
	if base.B2i32(c2 == fB)|base.B2i32(c2 == 25542640) == fB {
		goto ci
	}
cj:
	if aC == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
L:
	iC = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(iC)
	m.StepsLeft = b - 1
	Fn8478(m, c0, cZ+4)
	a = m.M
	b = m.StepsLeft
cf:
	m.G0 = bQ + 32
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = 25543456
	fC = c + 652
	iE = m.G0
	bR = iE - 32
	m.G0 = bR
	fD = *(*int32)(unsafe.Add(a, _consts[22]))
	if fD == 0 {
		goto ck
	}
	c3 = fD
cl:
	if fC == c3 {
		goto cm
	}
	c4 = c + 656
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if iG != 2 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(fC)+28))
	if aD == 0 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fE = 0
	if base.B2i32(c5 == fE)|base.B2i32(c5 == 25542640) == fE {
		goto cn
	}
co:
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fF = 0
	if base.B2i32(c6 == fF)|base.B2i32(c6 == 25542640) == fF {
		goto cp
	}
cq:
	if aD == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
M:
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(iH)
	m.StepsLeft = b - 1
	Fn8478(m, c4, c3+4)
	a = m.M
	b = m.StepsLeft
cm:
	m.G0 = bR + 32
	*(*int32)(unsafe.Add(a, _consts[23])) = 4740
	iI = 25954732
	*(*int32)(unsafe.Add(a, _consts[21])) = bS
	c7 = 0
	m.StepsLeft = b - 1
	f = Fn8485(m, d+12, 8637602, c7, c7, c7)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	if f != z+648 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if iR != 2 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aG == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fI = 0
	if base.B2i32(da == fI)|base.B2i32(da == 25542640) == fI {
		goto cs
	}
ct:
	db = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fJ = 0
	if base.B2i32(db == fJ)|base.B2i32(db == 25542640) == fJ {
		goto cu
	}
cv:
	if aG == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
c:
	dc = 0
	m.StepsLeft = b - 1
	e = Fn8485(m, d+12, 8477023, dc, dc, dc)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	if e == x {
		goto N
	}
	fK = 4
	aH = e + fK
	T = x + fK
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if iS != 2 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if aI == 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fL = 0
	if base.B2i32(dd == fL)|base.B2i32(dd == 25542640) == fL {
		goto cw
	}
cx:
	de = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fM = 0
	if base.B2i32(de == fM)|base.B2i32(de == 25542640) == fM {
		goto cy
	}
cz:
	if aI == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
O:
	iT = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(iT)
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	switch iU {
	case 0:
		goto t
	case 1:
		goto cA
	case 2:
		goto cB
	default:
	}
a:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(bz)+28)) = 0
	m.StepsLeft = b - 1
	hc = Fn8475(m, bz+28)
	a = m.M
	b = m.StepsLeft
	bT = hc
	goto aj
al:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(bA)+28)) = 0
	m.StepsLeft = b - 1
	hh = Fn8475(m, bA+28)
	a = m.M
	b = m.StepsLeft
	bX = hh
	goto aq
as:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(bB)+28)) = 0
	m.StepsLeft = b - 1
	hm = Fn8475(m, bB+28)
	a = m.M
	b = m.StepsLeft
	b1 = hm
	goto ax
az:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(bC)+28)) = 0
	m.StepsLeft = b - 1
	hr = Fn8475(m, bC+28)
	a = m.M
	b = m.StepsLeft
	b5 = hr
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(bD)+28)) = 0
	m.StepsLeft = b - 1
	hw = Fn8475(m, bD+28)
	a = m.M
	b = m.StepsLeft
	b9 = hw
	goto aL
aN:
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(bE)+28)) = 0
	m.StepsLeft = b - 1
	hB = Fn8475(m, bE+28)
	a = m.M
	b = m.StepsLeft
	cd = hB
	goto aS
aU:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(bF)+28)) = 0
	m.StepsLeft = b - 1
	hG = Fn8475(m, bF+28)
	a = m.M
	b = m.StepsLeft
	ch = hG
	goto aZ
a1:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bG)+28)) = 0
	m.StepsLeft = b - 1
	hL = Fn8475(m, bG+28)
	a = m.M
	b = m.StepsLeft
	cl = hL
	goto a6
a8:
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(bH)+28)) = 0
	m.StepsLeft = b - 1
	hQ = Fn8475(m, bH+28)
	a = m.M
	b = m.StepsLeft
	cp = hQ
	goto bd
bf:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(bI)+28)) = 0
	m.StepsLeft = b - 1
	hV = Fn8475(m, bI+28)
	a = m.M
	b = m.StepsLeft
	ct = hV
	goto bk
bm:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(bJ)+28)) = 0
	m.StepsLeft = b - 1
	h0 = Fn8475(m, bJ+28)
	a = m.M
	b = m.StepsLeft
	cx = h0
	goto br
bt:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(bK)+28)) = 0
	m.StepsLeft = b - 1
	h5 = Fn8475(m, bK+28)
	a = m.M
	b = m.StepsLeft
	cB = h5
	goto by
bA:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(bL)+28)) = 0
	m.StepsLeft = b - 1
	ia = Fn8475(m, bL+28)
	a = m.M
	b = m.StepsLeft
	cF = ia
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(bM)+28)) = 0
	m.StepsLeft = b - 1
	ig = Fn8475(m, bM+28)
	a = m.M
	b = m.StepsLeft
	cJ = ig
	goto bM
bO:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(bN)+28)) = 0
	m.StepsLeft = b - 1
	il = Fn8475(m, bN+28)
	a = m.M
	b = m.StepsLeft
	cN = il
	goto bT
bV:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = 0
	m.StepsLeft = b - 1
	iq = Fn8475(m, bO+28)
	a = m.M
	b = m.StepsLeft
	cR = iq
	goto b0
b2:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(bP)+28)) = 0
	m.StepsLeft = b - 1
	iv = Fn8475(m, bP+28)
	a = m.M
	b = m.StepsLeft
	cV = iv
	goto b7
b9:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(bQ)+28)) = 0
	m.StepsLeft = b - 1
	iA = Fn8475(m, bQ+28)
	a = m.M
	b = m.StepsLeft
	cZ = iA
	goto ce
cg:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(bR)+28)) = 0
	m.StepsLeft = b - 1
	iF = Fn8475(m, bR+28)
	a = m.M
	b = m.StepsLeft
	c3 = iF
	goto cl
cn:
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto cq
cC:
	*(*int32)(unsafe.Add(a, uint32(y))) = 25543456
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if lu != 2 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if by == 0 {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(by)+8))
	g5 = 0
	if base.B2i32(er == g5)|base.B2i32(er == 25542640) == g5 {
		goto cD
	}
cE:
	es = *(*int32)(unsafe.Add(a, uint32(by)+4))
	g6 = 0
	if base.B2i32(es == g6)|base.B2i32(es == 25542640) == g6 {
		goto cF
	}
cG:
	if by == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto b
cr:
	aE = f + 4
	S = z + 652
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if iJ != 2 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+676))
	if aF == 0 {
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fG = 0
	if base.B2i32(c8 == fG)|base.B2i32(c8 == 25542640) == fG {
		goto cH
	}
cI:
	c9 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fH = 0
	if base.B2i32(c9 == fH)|base.B2i32(c9 == 25542640) == fH {
		goto cJ
	}
cK:
	if aF == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
P:
	iK = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(iK)
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch iL {
	case 0:
		goto c
	case 1:
		goto cL
	case 2:
		goto cM
	default:
		goto a
	}
cH:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto cK
cM:
	iM = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+652)) = uint8(iM)
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(iN)
	iO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+676)) = iO
	lA = *(*int64)(unsafe.Add(a, uint32(f)+5))
	*(*int64)(unsafe.Add(a, uint32(z)+653)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(f)+13))
	*(*int64)(unsafe.Add(a, uint32(z)+661)) = lB
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+21)))
	*(*uint16)(unsafe.Add(a, uint32(z)+669)) = uint16(iP)
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+23))
	*(*int32)(unsafe.Add(a, uint32(z)+671)) = iQ
	goto c
cL:
	lw = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(S))) = lz
	goto c
cs:
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto cv
t:
	dh = 0
	m.StepsLeft = b - 1
	g = Fn8485(m, d+12, 8456731, dh, dh, dh)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	if g != A+36 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25543456
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if jb != 2 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aM == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fR = 0
	if base.B2i32(dk == fR)|base.B2i32(dk == 25542640) == fR {
		goto cO
	}
cP:
	dl = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fS = 0
	if base.B2i32(dl == fS)|base.B2i32(dl == 25542640) == fS {
		goto cQ
	}
cR:
	if aM == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
d:
	dm = 0
	m.StepsLeft = b - 1
	h = Fn8485(m, d+12, 8519724, dm, dm, dm)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != B+72 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 25543456
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if jk != 2 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aP == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fV = 0
	if base.B2i32(dp == fV)|base.B2i32(dp == 25542640) == fV {
		goto cT
	}
cU:
	dq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fW = 0
	if base.B2i32(dq == fW)|base.B2i32(dq == 25542640) == fW {
		goto cV
	}
cW:
	if aP == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
e:
	dr = 0
	m.StepsLeft = b - 1
	i = Fn8485(m, d+12, 8423037, dr, dr, dr)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	if i != C+108 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 25543456
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if jt != 2 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if aS == 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fZ = 0
	if base.B2i32(du == fZ)|base.B2i32(du == 25542640) == fZ {
		goto cY
	}
cZ:
	dv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	f0 = 0
	if base.B2i32(dv == f0)|base.B2i32(dv == 25542640) == f0 {
		goto c0
	}
c1:
	if aS == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
f:
	dw = 0
	m.StepsLeft = b - 1
	j = Fn8485(m, d+12, 8537296, dw, dw, dw)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	if j != D+144 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25543456
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if jC != 2 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aV == 0 {
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	f3 = 0
	if base.B2i32(dz == f3)|base.B2i32(dz == 25542640) == f3 {
		goto c3
	}
c4:
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	f4 = 0
	if base.B2i32(dA == f4)|base.B2i32(dA == 25542640) == f4 {
		goto c5
	}
c6:
	if aV == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
g:
	dB = 0
	m.StepsLeft = b - 1
	k = Fn8485(m, d+12, 8468919, dB, dB, dB)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	if k != E+180 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 25543456
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if jL != 2 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if aY == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	f7 = 0
	if base.B2i32(dE == f7)|base.B2i32(dE == 25542640) == f7 {
		goto c8
	}
c9:
	dF = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	f8 = 0
	if base.B2i32(dF == f8)|base.B2i32(dF == 25542640) == f8 {
		goto da
	}
db:
	if aY == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
h:
	dG = 0
	m.StepsLeft = b - 1
	l = Fn8485(m, d+12, 8487953, dG, dG, dG)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	if l != F+216 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25543456
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if jU != 2 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if a1 == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gb = 0
	if base.B2i32(dJ == gb)|base.B2i32(dJ == 25542640) == gb {
		goto dd
	}
de:
	dK = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gc = 0
	if base.B2i32(dK == gc)|base.B2i32(dK == 25542640) == gc {
		goto df
	}
dg:
	if a1 == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
i:
	gd = 0
	m.StepsLeft = b - 1
	n = Fn8485(m, d+12, 8456731, 8550303, gd, gd)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, _consts[21]))
	if n != G+252 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 25543456
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if j3 != 2 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if a4 == 0 {
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	gg = 0
	if base.B2i32(dN == gg)|base.B2i32(dN == 25542640) == gg {
		goto di
	}
dj:
	dO = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	gh = 0
	if base.B2i32(dO == gh)|base.B2i32(dO == 25542640) == gh {
		goto dk
	}
dl:
	if a4 == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
j:
	gi = 0
	m.StepsLeft = b - 1
	o = Fn8485(m, d+12, 8519724, 8567421, gi, gi)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	if o != H+288 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 25543456
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if kc != 2 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if a7 == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gl = 0
	if base.B2i32(dR == gl)|base.B2i32(dR == 25542640) == gl {
		goto dn
	}
do:
	dS = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gm = 0
	if base.B2i32(dS == gm)|base.B2i32(dS == 25542640) == gm {
		goto dp
	}
dq:
	if a7 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
k:
	gn = 0
	m.StepsLeft = b - 1
	p = Fn8485(m, d+12, 8423037, 8545115, gn, gn)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	if p != I+324 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 25543456
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if kl != 2 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ba == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gr = 0
	if base.B2i32(dV == gr)|base.B2i32(dV == 25542640) == gr {
		goto ds
	}
dt:
	dW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gs = 0
	if base.B2i32(dW == gs)|base.B2i32(dW == 25542640) == gs {
		goto du
	}
dv:
	if ba == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
l:
	gt = 0
	m.StepsLeft = b - 1
	q = Fn8485(m, d+12, 8537296, 8552774, gt, gt)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if q != J+360 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 25543456
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ku != 2 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if bd == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	gw = 0
	if base.B2i32(dZ == gw)|base.B2i32(dZ == 25542640) == gw {
		goto dx
	}
dy:
	d0 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gx = 0
	if base.B2i32(d0 == gx)|base.B2i32(d0 == 25542640) == gx {
		goto dz
	}
dA:
	if bd == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
m:
	gy = 0
	m.StepsLeft = b - 1
	r = Fn8485(m, d+12, 8468919, 8550138, gy, gy)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	if r != K+396 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 25543456
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if kD != 2 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if bg == 0 {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	gB = 0
	if base.B2i32(d3 == gB)|base.B2i32(d3 == 25542640) == gB {
		goto dC
	}
dD:
	d4 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gC = 0
	if base.B2i32(d4 == gC)|base.B2i32(d4 == 25542640) == gC {
		goto dE
	}
dF:
	if bg == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
n:
	gD = 0
	m.StepsLeft = b - 1
	s = Fn8485(m, d+12, 8487953, 8555871, gD, gD)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	if s != L+432 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 25543456
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if kM != 2 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if bj == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	gG = 0
	if base.B2i32(d7 == gG)|base.B2i32(d7 == 25542640) == gG {
		goto dH
	}
dI:
	d8 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gH = 0
	if base.B2i32(d8 == gH)|base.B2i32(d8 == 25542640) == gH {
		goto dJ
	}
dK:
	if bj == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
o:
	gI = 0
	m.StepsLeft = b - 1
	t = Fn8485(m, d+12, 8487953, 8541799, gI, gI)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	if t != N+468 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 25543456
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if kV != 2 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if bm == 0 {
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	gL = 0
	if base.B2i32(eb == gL)|base.B2i32(eb == 25542640) == gL {
		goto dM
	}
dN:
	ec = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	gM = 0
	if base.B2i32(ec == gM)|base.B2i32(ec == 25542640) == gM {
		goto dO
	}
dP:
	if bm == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
p:
	gN = 0
	m.StepsLeft = b - 1
	u = Fn8485(m, d+12, 8477023, 8572426, gN, gN)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	if u != O+504 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 25543456
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if k4 != 2 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if bp == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	gQ = 0
	if base.B2i32(ef == gQ)|base.B2i32(ef == 25542640) == gQ {
		goto dR
	}
dS:
	eg = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gR = 0
	if base.B2i32(eg == gR)|base.B2i32(eg == 25542640) == gR {
		goto dT
	}
dU:
	if bp == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
q:
	gS = 0
	m.StepsLeft = b - 1
	v = Fn8485(m, d+12, 8477023, 8546231, gS, gS)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	if v != P+540 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 25543456
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ld != 2 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if bs == 0 {
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	gV = 0
	if base.B2i32(ej == gV)|base.B2i32(ej == 25542640) == gV {
		goto dW
	}
dX:
	ek = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gW = 0
	if base.B2i32(ek == gW)|base.B2i32(ek == 25542640) == gW {
		goto dY
	}
dZ:
	if bs == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
r:
	gX = 0
	m.StepsLeft = b - 1
	w = Fn8485(m, d+12, 8477023, 8572861, gX, gX)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	if w != Q+576 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 25543456
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if lm != 2 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bv == 0 {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	g0 = 0
	if base.B2i32(en == g0)|base.B2i32(en == 25542640) == g0 {
		goto d1
	}
d2:
	eo = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	g1 = 0
	if base.B2i32(eo == g1)|base.B2i32(eo == 25542640) == g1 {
		goto d3
	}
d4:
	if bv == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
s:
	g2 = 0
	m.StepsLeft = b - 1
	y = Fn8485(m, d+12, 8456731, 8572861, g2, g2)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	if y == R+612 {
		goto cC
	}
	bw = y + 4
	ak = R + 616
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ln != 2 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)+640))
	if bx == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	g3 = 0
	if base.B2i32(ep == g3)|base.B2i32(ep == 25542640) == g3 {
		goto d5
	}
d6:
	eq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	g4 = 0
	if base.B2i32(eq == g4)|base.B2i32(eq == 25542640) == g4 {
		goto d7
	}
d8:
	if bx == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
Q:
	lo = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(lo)
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	switch lp {
	case 0:
		goto b
	case 1:
		goto d9
	case 2:
		goto ea
	default:
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if i2 != 2 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aJ == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fN = 0
	if base.B2i32(df == fN)|base.B2i32(df == 25542640) == fN {
		goto eb
	}
ec:
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fO = 0
	if base.B2i32(dg == fO)|base.B2i32(dg == 25542640) == fO {
		goto ed
	}
ee:
	if aJ == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto t
cw:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto cz
cA:
	lD = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lG
	goto N
cB:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	iW = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(iW)
	iX = *(*int32)(unsafe.Add(a, uint32(e)+13))
	*(*int32)(unsafe.Add(a, uint32(x)+13)) = iX
	lC = *(*int64)(unsafe.Add(a, uint32(e)+5))
	*(*int64)(unsafe.Add(a, uint32(x)+5)) = lC
	iY = *(*int32)(unsafe.Add(a, uint32(e)+17))
	*(*int32)(unsafe.Add(a, uint32(x)+17)) = iY
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+21)))
	*(*uint16)(unsafe.Add(a, uint32(x)+21)) = uint16(iZ)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = iV
	i0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(i0)
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+23))
	*(*int32)(unsafe.Add(a, uint32(x)+23)) = i1
	goto N
eb:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto ee
cN:
	aK = g + 4
	U = A + 40
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if i3 != 2 {
		goto R
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)+64))
	if aL == 0 {
		goto R
	}
	di = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fP = 0
	if base.B2i32(di == fP)|base.B2i32(di == 25542640) == fP {
		goto ef
	}
eg:
	dj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fQ = 0
	if base.B2i32(dj == fQ)|base.B2i32(dj == 25542640) == fQ {
		goto eh
	}
ei:
	if aL == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
R:
	i4 = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(i4)
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	switch i5 {
	case 0:
		goto d
	case 1:
		goto ej
	case 2:
		goto ek
	default:
		goto a
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto ei
ek:
	i6 = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+40)) = uint8(i6)
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(i7)
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = i8
	lL = *(*int64)(unsafe.Add(a, uint32(g)+5))
	*(*int64)(unsafe.Add(a, uint32(A)+41)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(g)+13))
	*(*int64)(unsafe.Add(a, uint32(A)+49)) = lM
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+21)))
	*(*uint16)(unsafe.Add(a, uint32(A)+57)) = uint16(i9)
	ja = *(*int32)(unsafe.Add(a, uint32(g)+23))
	*(*int32)(unsafe.Add(a, uint32(A)+59)) = ja
	goto d
ej:
	lH = *(*int64)(unsafe.Add(a, uint32(aK)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(U))) = lK
	goto d
cO:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	aN = h + 4
	V = B + 76
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if jc != 2 {
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)+100))
	if aO == 0 {
		goto S
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fT = 0
	if base.B2i32(dn == fT)|base.B2i32(dn == 25542640) == fT {
		goto el
	}
em:
	do = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fU = 0
	if base.B2i32(do == fU)|base.B2i32(do == 25542640) == fU {
		goto en
	}
eo:
	if aO == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
S:
	jd = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(jd)
	je = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch je {
	case 0:
		goto e
	case 1:
		goto ep
	case 2:
		goto eq
	default:
		goto a
	}
el:
	m.StepsLeft = b - 1
	Fn1062(m, dn)
	a = m.M
	b = m.StepsLeft
	goto em
en:
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
	goto eo
eq:
	jf = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+76)) = uint8(jf)
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(jg)
	jh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(B)+100)) = jh
	lR = *(*int64)(unsafe.Add(a, uint32(h)+5))
	*(*int64)(unsafe.Add(a, uint32(B)+77)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(h)+13))
	*(*int64)(unsafe.Add(a, uint32(B)+85)) = lS
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(h)+21)))
	*(*uint16)(unsafe.Add(a, uint32(B)+93)) = uint16(ji)
	jj = *(*int32)(unsafe.Add(a, uint32(h)+23))
	*(*int32)(unsafe.Add(a, uint32(B)+95)) = jj
	goto e
ep:
	lN = *(*int64)(unsafe.Add(a, uint32(aN)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(V))) = lQ
	goto e
cT:
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn1062(m, dq)
	a = m.M
	b = m.StepsLeft
	goto cW
cX:
	aQ = i + 4
	W = C + 112
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if jl != 2 {
		goto T
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)+136))
	if aR == 0 {
		goto T
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	fX = 0
	if base.B2i32(ds == fX)|base.B2i32(ds == 25542640) == fX {
		goto er
	}
es:
	dt = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fY = 0
	if base.B2i32(dt == fY)|base.B2i32(dt == 25542640) == fY {
		goto et
	}
eu:
	if aR == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
T:
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(jm)
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	switch jn {
	case 0:
		goto f
	case 1:
		goto ev
	case 2:
		goto ew
	default:
		goto a
	}
er:
	m.StepsLeft = b - 1
	Fn1062(m, ds)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	goto eu
ew:
	jo = 2
	*(*uint8)(unsafe.Add(a, uint32(C)+112)) = uint8(jo)
	jp = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(jp)
	jq = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+136)) = jq
	lX = *(*int64)(unsafe.Add(a, uint32(i)+5))
	*(*int64)(unsafe.Add(a, uint32(C)+113)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(i)+13))
	*(*int64)(unsafe.Add(a, uint32(C)+121)) = lY
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(i)+21)))
	*(*uint16)(unsafe.Add(a, uint32(C)+129)) = uint16(jr)
	js = *(*int32)(unsafe.Add(a, uint32(i)+23))
	*(*int32)(unsafe.Add(a, uint32(C)+131)) = js
	goto f
ev:
	lT = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(W))) = lW
	goto f
cY:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	goto c1
c2:
	aT = j + 4
	X = D + 148
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ju != 2 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aU == 0 {
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	f1 = 0
	if base.B2i32(dx == f1)|base.B2i32(dx == 25542640) == f1 {
		goto ex
	}
ey:
	dy = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	f2 = 0
	if base.B2i32(dy == f2)|base.B2i32(dy == 25542640) == f2 {
		goto ez
	}
eA:
	if aU == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
U:
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	switch jw {
	case 0:
		goto g
	case 1:
		goto eB
	case 2:
		goto eC
	default:
		goto a
	}
ex:
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn1062(m, dy)
	a = m.M
	b = m.StepsLeft
	goto eA
eC:
	jx = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+148)) = uint8(jx)
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(jy)
	jz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+172)) = jz
	l3 = *(*int64)(unsafe.Add(a, uint32(j)+5))
	*(*int64)(unsafe.Add(a, uint32(D)+149)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(j)+13))
	*(*int64)(unsafe.Add(a, uint32(D)+157)) = l4
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+21)))
	*(*uint16)(unsafe.Add(a, uint32(D)+165)) = uint16(jA)
	jB = *(*int32)(unsafe.Add(a, uint32(j)+23))
	*(*int32)(unsafe.Add(a, uint32(D)+167)) = jB
	goto g
eB:
	lZ = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = lZ
	l0 = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = l0
	l1 = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = l1
	l2 = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(X))) = l2
	goto g
c3:
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	aW = k + 4
	Y = E + 184
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if jD != 2 {
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)+208))
	if aX == 0 {
		goto V
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	f5 = 0
	if base.B2i32(dC == f5)|base.B2i32(dC == 25542640) == f5 {
		goto eD
	}
eE:
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	f6 = 0
	if base.B2i32(dD == f6)|base.B2i32(dD == 25542640) == f6 {
		goto eF
	}
eG:
	if aX == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
V:
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(jE)
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	switch jF {
	case 0:
		goto h
	case 1:
		goto eH
	case 2:
		goto eI
	default:
		goto a
	}
eD:
	m.StepsLeft = b - 1
	Fn1062(m, dC)
	a = m.M
	b = m.StepsLeft
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
	goto eG
eI:
	jG = 2
	*(*uint8)(unsafe.Add(a, uint32(E)+184)) = uint8(jG)
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(E)+208)) = jI
	l9 = *(*int64)(unsafe.Add(a, uint32(k)+5))
	*(*int64)(unsafe.Add(a, uint32(E)+185)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(k)+13))
	*(*int64)(unsafe.Add(a, uint32(E)+193)) = ma
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+21)))
	*(*uint16)(unsafe.Add(a, uint32(E)+201)) = uint16(jJ)
	jK = *(*int32)(unsafe.Add(a, uint32(k)+23))
	*(*int32)(unsafe.Add(a, uint32(E)+203)) = jK
	goto h
eH:
	l5 = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = l8
	goto h
c8:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	goto db
dc:
	aZ = l + 4
	Z = F + 220
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if jM != 2 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+244))
	if a0 == 0 {
		goto W
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	f9 = 0
	if base.B2i32(dH == f9)|base.B2i32(dH == 25542640) == f9 {
		goto eJ
	}
eK:
	dI = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ga = 0
	if base.B2i32(dI == ga)|base.B2i32(dI == 25542640) == ga {
		goto eL
	}
eM:
	if a0 == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
W:
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(jN)
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	switch jO {
	case 0:
		goto i
	case 1:
		goto eN
	case 2:
		goto eO
	default:
		goto a
	}
eJ:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
	goto eM
eO:
	jP = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+220)) = uint8(jP)
	jQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+244)) = jR
	mf = *(*int64)(unsafe.Add(a, uint32(l)+5))
	*(*int64)(unsafe.Add(a, uint32(F)+221)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l)+13))
	*(*int64)(unsafe.Add(a, uint32(F)+229)) = mg
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+21)))
	*(*uint16)(unsafe.Add(a, uint32(F)+237)) = uint16(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(l)+23))
	*(*int32)(unsafe.Add(a, uint32(F)+239)) = jT
	goto i
eN:
	mb = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = md
	me = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = me
	goto i
dd:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto de
df:
	m.StepsLeft = b - 1
	Fn1062(m, dK)
	a = m.M
	b = m.StepsLeft
	goto dg
dh:
	a2 = n + 4
	aa = G + 256
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if jV != 2 {
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+280))
	if a3 == 0 {
		goto X
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ge = 0
	if base.B2i32(dL == ge)|base.B2i32(dL == 25542640) == ge {
		goto eP
	}
eQ:
	dM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gf = 0
	if base.B2i32(dM == gf)|base.B2i32(dM == 25542640) == gf {
		goto eR
	}
eS:
	if a3 == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
X:
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(jW)
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	switch jX {
	case 0:
		goto j
	case 1:
		goto eT
	case 2:
		goto eU
	default:
		goto a
	}
eP:
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	goto eS
eU:
	jY = 2
	*(*uint8)(unsafe.Add(a, uint32(G)+256)) = uint8(jY)
	jZ = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(G)+280)) = j0
	ml = *(*int64)(unsafe.Add(a, uint32(n)+5))
	*(*int64)(unsafe.Add(a, uint32(G)+257)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(n)+13))
	*(*int64)(unsafe.Add(a, uint32(G)+265)) = mm
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+21)))
	*(*uint16)(unsafe.Add(a, uint32(G)+273)) = uint16(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(n)+23))
	*(*int32)(unsafe.Add(a, uint32(G)+275)) = j2
	goto j
eT:
	mh = *(*int64)(unsafe.Add(a, uint32(a2)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = mk
	goto j
di:
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	a5 = o + 4
	ab = H + 292
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if j4 != 2 {
		goto Y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+316))
	if a6 == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gj = 0
	if base.B2i32(dP == gj)|base.B2i32(dP == 25542640) == gj {
		goto eV
	}
eW:
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gk = 0
	if base.B2i32(dQ == gk)|base.B2i32(dQ == 25542640) == gk {
		goto eX
	}
eY:
	if a6 == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
Y:
	j5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(j5)
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	switch j6 {
	case 0:
		goto k
	case 1:
		goto eZ
	case 2:
		goto e0
	default:
		goto a
	}
eV:
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
	goto eY
e0:
	j7 = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+292)) = uint8(j7)
	j8 = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(H)+316)) = j9
	mr = *(*int64)(unsafe.Add(a, uint32(o)+5))
	*(*int64)(unsafe.Add(a, uint32(H)+293)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(o)+13))
	*(*int64)(unsafe.Add(a, uint32(H)+301)) = ms
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(o)+21)))
	*(*uint16)(unsafe.Add(a, uint32(H)+309)) = uint16(ka)
	kb = *(*int32)(unsafe.Add(a, uint32(o)+23))
	*(*int32)(unsafe.Add(a, uint32(H)+311)) = kb
	goto k
eZ:
	mn = *(*int64)(unsafe.Add(a, uint32(a5)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = mq
	goto k
dn:
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
	goto do
dp:
	m.StepsLeft = b - 1
	Fn1062(m, dS)
	a = m.M
	b = m.StepsLeft
	goto dq
dr:
	a8 = p + 4
	ac = I + 328
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if kd != 2 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+352))
	if a9 == 0 {
		goto Z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	gp = 0
	if base.B2i32(dT == gp)|base.B2i32(dT == 25542640) == gp {
		goto e1
	}
e2:
	dU = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gq = 0
	if base.B2i32(dU == gq)|base.B2i32(dU == 25542640) == gq {
		goto e3
	}
e4:
	if a9 == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
Z:
	ke = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ke)
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	switch kf {
	case 0:
		goto l
	case 1:
		goto e5
	case 2:
		goto e6
	default:
		goto a
	}
e1:
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
	goto e4
e6:
	kg = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+328)) = uint8(kg)
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(kh)
	ki = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(I)+352)) = ki
	mx = *(*int64)(unsafe.Add(a, uint32(p)+5))
	*(*int64)(unsafe.Add(a, uint32(I)+329)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(p)+13))
	*(*int64)(unsafe.Add(a, uint32(I)+337)) = my
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(p)+21)))
	*(*uint16)(unsafe.Add(a, uint32(I)+345)) = uint16(kj)
	kk = *(*int32)(unsafe.Add(a, uint32(p)+23))
	*(*int32)(unsafe.Add(a, uint32(I)+347)) = kk
	goto l
e5:
	mt = *(*int64)(unsafe.Add(a, uint32(a8)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = mw
	goto l
ds:
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	goto dt
du:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto dv
dw:
	bb = q + 4
	ad = J + 364
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if km != 2 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)+388))
	if bc == 0 {
		goto aa
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	gu = 0
	if base.B2i32(dX == gu)|base.B2i32(dX == 25542640) == gu {
		goto e7
	}
e8:
	dY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gv = 0
	if base.B2i32(dY == gv)|base.B2i32(dY == 25542640) == gv {
		goto e9
	}
fa:
	if bc == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
aa:
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(kn)
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	switch ko {
	case 0:
		goto m
	case 1:
		goto fb
	case 2:
		goto fc
	default:
		goto a
	}
e7:
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto fa
fc:
	kp = 2
	*(*uint8)(unsafe.Add(a, uint32(J)+364)) = uint8(kp)
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+388)) = kr
	mD = *(*int64)(unsafe.Add(a, uint32(q)+5))
	*(*int64)(unsafe.Add(a, uint32(J)+365)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(q)+13))
	*(*int64)(unsafe.Add(a, uint32(J)+373)) = mE
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(q)+21)))
	*(*uint16)(unsafe.Add(a, uint32(J)+381)) = uint16(ks)
	kt = *(*int32)(unsafe.Add(a, uint32(q)+23))
	*(*int32)(unsafe.Add(a, uint32(J)+383)) = kt
	goto m
fb:
	mz = *(*int64)(unsafe.Add(a, uint32(bb)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = mC
	goto m
dx:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn1062(m, d0)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	be = r + 4
	ae = K + 400
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if kv != 2 {
		goto ab
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)+424))
	if bf == 0 {
		goto ab
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	gz = 0
	if base.B2i32(d1 == gz)|base.B2i32(d1 == 25542640) == gz {
		goto fd
	}
fe:
	d2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gA = 0
	if base.B2i32(d2 == gA)|base.B2i32(d2 == 25542640) == gA {
		goto ff
	}
fg:
	if bf == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
ab:
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(kw)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	switch kx {
	case 0:
		goto n
	case 1:
		goto fh
	case 2:
		goto fi
	default:
		goto a
	}
fd:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto fg
fi:
	ky = 2
	*(*uint8)(unsafe.Add(a, uint32(K)+400)) = uint8(ky)
	kz = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(kz)
	kA = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(K)+424)) = kA
	mJ = *(*int64)(unsafe.Add(a, uint32(r)+5))
	*(*int64)(unsafe.Add(a, uint32(K)+401)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(r)+13))
	*(*int64)(unsafe.Add(a, uint32(K)+409)) = mK
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(r)+21)))
	*(*uint16)(unsafe.Add(a, uint32(K)+417)) = uint16(kB)
	kC = *(*int32)(unsafe.Add(a, uint32(r)+23))
	*(*int32)(unsafe.Add(a, uint32(K)+419)) = kC
	goto n
fh:
	mF = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = mI
	goto n
dC:
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn1062(m, d4)
	a = m.M
	b = m.StepsLeft
	goto dF
dG:
	bh = s + 4
	af = L + 436
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if kE != 2 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)+460))
	if bi == 0 {
		goto ac
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	gE = 0
	if base.B2i32(d5 == gE)|base.B2i32(d5 == 25542640) == gE {
		goto fj
	}
fk:
	d6 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gF = 0
	if base.B2i32(d6 == gF)|base.B2i32(d6 == 25542640) == gF {
		goto fl
	}
fm:
	if bi == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
ac:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(kF)
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	switch kG {
	case 0:
		goto o
	case 1:
		goto fn
	case 2:
		goto fo
	default:
		goto a
	}
fj:
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn1062(m, d6)
	a = m.M
	b = m.StepsLeft
	goto fm
fo:
	kH = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+436)) = uint8(kH)
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(L)+460)) = kJ
	mP = *(*int64)(unsafe.Add(a, uint32(s)+5))
	*(*int64)(unsafe.Add(a, uint32(L)+437)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(s)+13))
	*(*int64)(unsafe.Add(a, uint32(L)+445)) = mQ
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(s)+21)))
	*(*uint16)(unsafe.Add(a, uint32(L)+453)) = uint16(kK)
	kL = *(*int32)(unsafe.Add(a, uint32(s)+23))
	*(*int32)(unsafe.Add(a, uint32(L)+455)) = kL
	goto o
fn:
	mL = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(af))) = mO
	goto o
dH:
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	goto dK
dL:
	bk = t + 4
	ag = N + 472
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if kN != 2 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)+496))
	if bl == 0 {
		goto ad
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	gJ = 0
	if base.B2i32(d9 == gJ)|base.B2i32(d9 == 25542640) == gJ {
		goto fp
	}
fq:
	ea = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gK = 0
	if base.B2i32(ea == gK)|base.B2i32(ea == 25542640) == gK {
		goto fr
	}
fs:
	if bl == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
ad:
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(kO)
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	switch kP {
	case 0:
		goto p
	case 1:
		goto ft
	case 2:
		goto fu
	default:
		goto a
	}
fp:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
	goto fs
fu:
	kQ = 2
	*(*uint8)(unsafe.Add(a, uint32(N)+472)) = uint8(kQ)
	kR = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(kR)
	kS = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(N)+496)) = kS
	mV = *(*int64)(unsafe.Add(a, uint32(t)+5))
	*(*int64)(unsafe.Add(a, uint32(N)+473)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(t)+13))
	*(*int64)(unsafe.Add(a, uint32(N)+481)) = mW
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(t)+21)))
	*(*uint16)(unsafe.Add(a, uint32(N)+489)) = uint16(kT)
	kU = *(*int32)(unsafe.Add(a, uint32(t)+23))
	*(*int32)(unsafe.Add(a, uint32(N)+491)) = kU
	goto p
ft:
	mR = *(*int64)(unsafe.Add(a, uint32(bk)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = mU
	goto p
dM:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	bn = u + 4
	ah = O + 508
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if kW != 2 {
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)+532))
	if bo == 0 {
		goto ae
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gO = 0
	if base.B2i32(ed == gO)|base.B2i32(ed == 25542640) == gO {
		goto fv
	}
fw:
	ee = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gP = 0
	if base.B2i32(ee == gP)|base.B2i32(ee == 25542640) == gP {
		goto fx
	}
fy:
	if bo == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
ae:
	kX = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(kX)
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	switch kY {
	case 0:
		goto q
	case 1:
		goto fz
	case 2:
		goto fA
	default:
		goto a
	}
fv:
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	goto fw
fx:
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
	goto fy
fA:
	kZ = 2
	*(*uint8)(unsafe.Add(a, uint32(O)+508)) = uint8(kZ)
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(k0)
	k1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(O)+532)) = k1
	m1 = *(*int64)(unsafe.Add(a, uint32(u)+5))
	*(*int64)(unsafe.Add(a, uint32(O)+509)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(u)+13))
	*(*int64)(unsafe.Add(a, uint32(O)+517)) = m2
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+21)))
	*(*uint16)(unsafe.Add(a, uint32(O)+525)) = uint16(k2)
	k3 = *(*int32)(unsafe.Add(a, uint32(u)+23))
	*(*int32)(unsafe.Add(a, uint32(O)+527)) = k3
	goto q
fz:
	mX = *(*int64)(unsafe.Add(a, uint32(bn)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = m0
	goto q
dR:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	goto dU
dV:
	bq = v + 4
	ai = P + 544
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if k5 != 2 {
		goto af
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)+568))
	if br == 0 {
		goto af
	}
	eh = *(*int32)(unsafe.Add(a, uint32(br)+8))
	gT = 0
	if base.B2i32(eh == gT)|base.B2i32(eh == 25542640) == gT {
		goto fB
	}
fC:
	ei = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gU = 0
	if base.B2i32(ei == gU)|base.B2i32(ei == 25542640) == gU {
		goto fD
	}
fE:
	if br == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
af:
	k6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(k6)
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	switch k7 {
	case 0:
		goto r
	case 1:
		goto fF
	case 2:
		goto fG
	default:
		goto a
	}
fB:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto fE
fG:
	k8 = 2
	*(*uint8)(unsafe.Add(a, uint32(P)+544)) = uint8(k8)
	k9 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(k9)
	la = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(P)+568)) = la
	m7 = *(*int64)(unsafe.Add(a, uint32(v)+5))
	*(*int64)(unsafe.Add(a, uint32(P)+545)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(v)+13))
	*(*int64)(unsafe.Add(a, uint32(P)+553)) = m8
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(v)+21)))
	*(*uint16)(unsafe.Add(a, uint32(P)+561)) = uint16(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(v)+23))
	*(*int32)(unsafe.Add(a, uint32(P)+563)) = lc
	goto r
fF:
	m3 = *(*int64)(unsafe.Add(a, uint32(bq)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(bq)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = m6
	goto r
dW:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto dZ
d0:
	bt = w + 4
	aj = Q + 580
	le = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if le != 2 {
		goto ag
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+604))
	if bu == 0 {
		goto ag
	}
	el = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	gY = 0
	if base.B2i32(el == gY)|base.B2i32(el == 25542640) == gY {
		goto fH
	}
fI:
	em = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gZ = 0
	if base.B2i32(em == gZ)|base.B2i32(em == 25542640) == gZ {
		goto fJ
	}
fK:
	if bu == 25542640 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
ag:
	lf = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(lf)
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	switch lg {
	case 0:
		goto s
	case 1:
		goto fL
	case 2:
		goto fM
	default:
		goto a
	}
fH:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto fK
fM:
	lh = 2
	*(*uint8)(unsafe.Add(a, uint32(Q)+580)) = uint8(lh)
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(li)
	lj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+604)) = lj
	nd = *(*int64)(unsafe.Add(a, uint32(w)+5))
	*(*int64)(unsafe.Add(a, uint32(Q)+581)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(w)+13))
	*(*int64)(unsafe.Add(a, uint32(Q)+589)) = ne
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(w)+21)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+597)) = uint16(lk)
	ll = *(*int32)(unsafe.Add(a, uint32(w)+23))
	*(*int32)(unsafe.Add(a, uint32(Q)+599)) = ll
	goto s
fL:
	m9 = *(*int64)(unsafe.Add(a, uint32(bt)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = nc
	goto s
d1:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1062(m, eo)
	a = m.M
	b = m.StepsLeft
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
	goto d8
ea:
	lq = 2
	*(*uint8)(unsafe.Add(a, uint32(R)+616)) = uint8(lq)
	lr = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(R)+640)) = lr
	nj = *(*int64)(unsafe.Add(a, uint32(y)+5))
	*(*int64)(unsafe.Add(a, uint32(R)+617)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(y)+13))
	*(*int64)(unsafe.Add(a, uint32(R)+625)) = nk
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(y)+21)))
	*(*uint16)(unsafe.Add(a, uint32(R)+633)) = uint16(ls)
	lt = *(*int32)(unsafe.Add(a, uint32(y)+23))
	*(*int32)(unsafe.Add(a, uint32(R)+635)) = lt
	goto b
d9:
	nf = *(*int64)(unsafe.Add(a, uint32(bw)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = ni
	goto b
cD:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1062(m, es)
	a = m.M
	b = m.StepsLeft
	goto cG
}
