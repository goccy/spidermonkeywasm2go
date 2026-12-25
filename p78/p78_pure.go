//go:build !arm64 && !amd64

package p78

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p77"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var O uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, B, at, bO, bP, bQ, bR, bS, j, au, bT, av, bU, bV, bW int32
	var bX, bY, bZ, e, P, b0, aw, b1, ax, ay, b2, b3, az, aA, b4, b5 int32
	var l, h, b6, b7, b8, aB, b9, ca, cb, cc, k, cd, C, ce, aC, Q int32
	var aD, cf, cg, aE, ch, ci, n, d, D, o, i, aF, cj, ck, aG, aH int32
	var cl, cm, aI, aJ, cn, co, cp, E, cq, aK, cr, cs, aL, aM, ct, cu int32
	var aN, p, cv, q, cw, f, aO, aP, cx, cy, R, F, aQ, cz, aR, aS int32
	var G, cA, aT, aU, aV, aW, S, T, U, V, W, cB, X, H, cC, Y int32
	var Z, aX, aY, cD, aZ, cE, a0, a1, a2, cF, cG, r, cH, g, a3, a4 int32
	var cI, cJ, aa, I, a5, cK, a6, a7, J, cL, a8, a9, ba, bb, ab, ac int32
	var ad, ae, af, cM, ag, K, cN, ah, ai, bc, s, bd, cO, cP, be, bf int32
	var bg, cQ, cR, cS, cT, bh, cU, cV, bi, cW, cX, bj, cY, cZ, c0, c1 int32
	var aj, c2, c3, bk, c4, bl, c5, c6, bm, c7, c8, bn, c9, da, db, dc int32
	var ak, dd, de, bo, df int32
	var y, dg, w, L, bp, dh, z, bq, br, al, bs, bt, di, dj, bu, bv int64
	var am, bw, bx, an, dk, by, A, bz, bA, ao, bB, bC, dl, dm, bD, bE int64
	var ap, bF, bG, N, x, bH int64
	var aq, bI, t, bJ, u, bK, bL, bM, bN, ar, as float64
	_, _, _, _, _, _ = cC, cN, c2, c4, dd, df
	v = m.G0
	c = v + -64
	m.G0 = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y&-4294967296 != -498216206336 {
		w = y
		goto d
	}
	B = base.I32_wrap_i64(y)
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(at)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP == 25361976 {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bQ&48 != 0 {
		w = y
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS != 25437567 {
		w = y
		goto d
	}
	j = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if bT&48 != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bU != 25437567 {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+672))
	bX = *(*int32)(unsafe.Add(a, uint32(au)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bW == bY {
		goto w
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+9)))
	if bZ != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	P = e & -1048576
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b0 != 0 {
		l = e
		goto b
	}
	aw = P - -64
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>6)&16380-256)))))
	ax = int32(uint32(e) >> 3)
	if int32(uint32(b1)>>(uint(ax)%32))&1 != 0 {
		l = e
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+32))
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	if b2 != 0 {
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if b3 == 1 {
		l = e
		goto b
	}
	az = 1
	aA = ax&131071 + az
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(aA)>>3)&32764-256)))))
	if int32(uint32(b5)>>(uint(aA)%32))&az == b4 {
		l = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	l = e
b:
	h = l
c:
	if h != 0 {
		goto y
	}
z:
	if h == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 == 25361976 {
		C = h
		goto j
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = dg
d:
	if 18446743528248705024 <= uint64(w) {
		goto B
	}
	aB = 0
C:
	switch aB {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto D
	case 6:
		goto E
	case 8:
		goto F
	case 10:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = 8530192
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+40)))
	m.StepsLeft = b - 1
	bm = Fn927(m, c6)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c7 < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	c8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bn = c8
M:
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	db = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if db == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	dc = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	dd = Fn985(m, bl, dc, 1, ak)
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
N:
	m.StepsLeft = b - 1
	de = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	bo = 25925896
	m.StepsLeft = b - 1
	df = Fn985(m, bm, de, 1, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = da
	*(*int32)(unsafe.Add(a, _consts[2])) = c9
	if base.B2i32(bn == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bh = 8530256
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU+40)))
	m.StepsLeft = b - 1
	bi = Fn927(m, cV)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	if cW < 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	cX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bj = cX
R:
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if c0 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	c1 = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	c2 = Fn985(m, bh, c1, 1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aj)
	a = m.M
	b = m.StepsLeft
S:
	m.StepsLeft = b - 1
	c3 = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = 25925896
	m.StepsLeft = b - 1
	c4 = Fn985(m, bi, c3, 1, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cZ
	*(*int32)(unsafe.Add(a, _consts[2])) = cY
	if base.B2i32(bj == 0) == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT+40))) = ai
	goto k
W:
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS+40))) = a3
	goto l
X:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR+40))) = Z
	goto k
Y:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ+40))) = aO
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	m.G0 = c - -64
	m.StepsLeft = b
	return be
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 12
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + -20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	aC = 16
	aq = *(*float64)(unsafe.Add(a, uint32(C+aC)))
	if l1 != 0 {
		goto Z
	}
	Q = 8637704
aa:
	L = *(*int64)(unsafe.Add(a, uint32(Q)))
	if uint64(L) <= 18446743536838639615 {
		goto ab
	}
	aD = 0
	m.StepsLeft = b - 1
	cf = Fn1672(m, l0, Q, v+-32)
	a = m.M
	b = m.StepsLeft
	if cf == aD {
		bd = aD
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = cg
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	n = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto ae
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto af
	}
	aI = D + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aJ == 0 {
		goto ag
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cp = Fn1015(m, cn, co)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto ah
	}
	aL = aI
ai:
	aM = aL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	ct = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cu - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN == 0 {
		goto aj
	}
ak:
	p = ct
al:
	if base.F64_ne(aq, aq) != 0 {
		goto am
	}
	z = base.I64_trunc_sat_f64_s(aq)
	if p != 0 {
		goto an
	}
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aO = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto Y
	}
	aP = f + 24
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cx != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 658
	dj = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dj
	bu = 1000
	bv = base.I64_div_s(z, bu)
	am = (z-bv*bu)>>63 + bv
	if am < -8640000000000 {
		goto aq
	}
	bw = am
ar:
	if 8640000000000 < am {
		goto as
	}
	bx = bw
at:
	m.StepsLeft = b - 1
	cy = Fn6465(m, aP, f+112, bx, v+-56)
	a = m.M
	b = m.StepsLeft
	R = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = F & 128
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = F & 15
	if aR == R {
		T = R
		U = R
		goto f
	}
	aS = m.G1
	G = aS + 52
	cA = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cA != aT&1073741823 {
		Y = 63
		goto g
	}
	if F&3 != 1 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aU == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aU - 1
	Z = 0
au:
	if Z != 0 {
		goto X
	}
	aX = cy
av:
	an = base.I64_extend_i32_s(aX) + z
aw:
	t = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if base.F64_eq(t, t) != 0 {
		goto ax
	}
	bM = t
ay:
	dk = base.I64_div_u_s(an+46387767571200000, int64(86400000))
	aY = 3
	cD = base.I32_rem_u_s(base.I32_wrap_i64(dk)<<2|aY, int32(146097))
	aZ = (cD | aY) * 2939745
	cE = base.I32_div_u_s(aZ, int32(11758980))
	a0 = cE * 2141
	a1 = int32(uint32(a0+132377) >> 16)
	if 3598247879 < uint32(aZ) {
		goto az
	}
	a2 = a1
aA:
	cF = base.I32_div_u_s((a0+1305)&65535, int32(2141))
	m.StepsLeft = b - 1
	bN = Fn1377(m, bM, base.F64_convert_i32_s(a2), base.F64_convert_i32_u(cF+1))
	a = m.M
	b = m.StepsLeft
	by = base.I64_rem_s(an, int64(86400000))
	if uint64(base.I64_reinterpret_f64(bN)&9223372036854775807) < 9218868437227405312 {
		goto aB
	}
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
aC:
	if base.F64_lt(base.F64_abs(ar), float64(8.6400000864e+15)) != 0 {
		goto aD
	}
	N = int64(-9223372036854775807 - 1)
aE:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = x
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = x
	*(*int64)(unsafe.Add(a, uint32(s+56))) = x
	*(*int64)(unsafe.Add(a, uint32(s+48))) = x
	*(*int64)(unsafe.Add(a, uint32(s+40))) = x
	*(*int64)(unsafe.Add(a, uint32(s+32))) = x
	bH = N >> 63
	if 8640000000000000 < uint64(N^bH-bH) {
		goto aF
	}
	as = base.F64_convert_i64_s(N)
aG:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = as
	*(*float64)(unsafe.Add(a, uint32(l2))) = as
	bd = 1
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	be = bd
	bf = cO
	bg = cP
	goto m
o:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + -20
	be = 0
	bf = cd
	bg = l0 + 12
	goto m
s:
	C = B
	goto j
u:
	h = j
	goto c
v:
	h = j
	goto c
w:
	h = j
	goto c
x:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
y:
	if h != j {
		j = h
		goto t
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8464665
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, v+-48, 2)
	a = m.M
	b = m.StepsLeft
	goto o
F:
	k = 8477382
	goto a
G:
	k = 8534366
	goto a
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	k = cc
	goto a
I:
	k = 8411591
	goto a
K:
	k = 8479425
	goto a
J:
	k = 8493787
	goto a
D:
	k = 8480040
	goto a
E:
	k = 8529440
	goto a
B:
	aB = base.I32_wrap_i64(int64(uint64(w)>>32)) & 15
	goto C
Z:
	Q = l2 + aC
	goto aa
ab:
	if uint64(L) < 18446743528248705024 {
		goto aH
	}
	bI = base.F64_convert_i32_s(base.I32_wrap_i64(L))
aI:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bI
	aE = C
	goto ad
aH:
	bI = base.F64_reinterpret_i64(L)
	goto aI
ae:
	p = 0
	goto al
ag:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 3
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bp
	dh = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dh
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bp
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = ck - aF
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG == 0 {
		goto aK
	}
aL:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aH == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cl = Fn6462(m, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cm != 0 {
		goto e
	}
aM:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto aM
aK:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aL
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 3
	E = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if E == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = cq - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
p:
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cr + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = cs
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ak
am:
	an = 0
	goto aw
an:
	cv = m.G0
	q = cv - 32
	m.G0 = q
	bq = 1000
	br = base.I64_div_s(z, bq)
	al = (z-br*bq)>>63 + br
	if al < -8640000000000 {
		goto aN
	}
	bs = al
aO:
	if 8640000000000 < al {
		goto aP
	}
	bt = bs
aQ:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	di = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = di
	m.StepsLeft = b - 1
	cw = Fn6465(m, p, p+88, bt, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	aX = cw
	goto av
aN:
	bs = -8639999913600
	goto aO
aP:
	bt = 8640000000000
	goto aQ
ao:
	m.StepsLeft = b - 1
	Fn6461(m, aP)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	bw = -8639999913600
	goto ar
as:
	bx = 8640000000000
	goto at
g:
	Z = Y
	goto au
f:
	V = f + 4
aR:
	O++
	if O&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	cB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(W), base.Ui32(T)))
	if W != cB {
		goto aR
	}
	X = 0
	if base.B2i32(aR == X)|base.B2i32(aQ == X) == X {
		goto aS
	}
aT:
	H = 0
	if base.B2i32(cz == H)&base.B2i32(H <= W) != 0 {
		Y = H
		goto g
	}
	cC = base.AtomicNotify(m, V, int32(0), int32(1))
	Y = H
	goto g
n:
	if aQ != 0 {
		goto aU
	}
aV:
	aV = aT << 1 & (F << 29) >> 31 & 2147483647
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aW))) = S
	if S == aS+124 {
		T = aV
		U = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S-4))) = aW
	T = aV
	U = G
	goto f
aU:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = f + 16
	goto aV
aS:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = 0
	goto aT
ax:
	bJ = float64(0)
	if base.F64_eq(t, bJ) != 0 {
		u = bJ
		goto q
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
		u = t
		goto q
	}
	u = base.F64_add(base.F64_trunc(t), float64(0))
q:
	if base.F64_le(u, float64(99)) != 0 {
		goto aW
	}
	bK = u
aX:
	if base.F64_ge(u, float64(0)) != 0 {
		goto aY
	}
	bL = u
aZ:
	bM = bL
	goto ay
aW:
	bK = base.F64_add(u, float64(1900))
	goto aX
aY:
	bL = bK
	goto aZ
az:
	a2 = a1 - 12
	goto aA
aB:
	ar = base.F64_add(base.F64_mul(bN, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(by>>63)&86400000+base.I32_wrap_i64(by)))
	goto aC
aD:
	A = base.I64_trunc_sat_f64_s(ar)
	if p != 0 {
		goto a0
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	a3 = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto W
	}
	a4 = g + 24
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cI != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 657
	dm = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = dm
	bD = 1000
	bE = base.I64_div_s(A, bD)
	ap = (A-bE*bD)>>63 + bE
	if ap < -8640000000000 {
		goto a3
	}
	bF = ap
a4:
	if 8640000000000 < ap {
		goto a5
	}
	bG = bF
a6:
	m.StepsLeft = b - 1
	cJ = Fn6465(m, a4, g+72, bG, c)
	a = m.M
	b = m.StepsLeft
	aa = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = I & 128
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = I & 15
	if a6 == aa {
		ac = aa
		ad = aa
		goto h
	}
	a7 = m.G1
	J = a7 + 52
	cL = *(*int32)(unsafe.Add(a, uint32(J)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cL != a8&1073741823 {
		ah = 63
		goto i
	}
	if I&3 != 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a9 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a9 - 1
	ai = 0
a7:
	if ai != 0 {
		goto V
	}
	bc = cJ
a8:
	N = A - base.I64_extend_i32_s(bc)
	goto aE
a0:
	cG = m.G0
	r = cG - 32
	m.G0 = r
	bz = 1000
	bA = base.I64_div_s(A, bz)
	ao = (A-bA*bz)>>63 + bA
	if ao < -8640000000000 {
		goto a9
	}
	bB = ao
ba:
	if 8640000000000 < ao {
		goto bb
	}
	bC = bB
bc:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	dl = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dl
	m.StepsLeft = b - 1
	cH = Fn6465(m, p, p+48, bC, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	bc = cH
	goto a8
a9:
	bB = -8639999913600
	goto ba
bb:
	bC = 8640000000000
	goto bc
a1:
	m.StepsLeft = b - 1
	Fn6461(m, a4)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	bF = -8639999913600
	goto a4
a5:
	bG = 8640000000000
	goto a6
i:
	ai = ah
	goto a7
h:
	ae = g + 4
bd:
	O++
	if O&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	cM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(af), base.Ui32(ac)))
	if af != cM {
		goto bd
	}
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(a5 == ag) == ag {
		goto be
	}
bf:
	K = 0
	if base.B2i32(cK == K)&base.B2i32(K <= af) != 0 {
		ah = K
		goto i
	}
	cN = base.AtomicNotify(m, ae, int32(0), int32(1))
	ah = K
	goto i
r:
	if a5 != 0 {
		goto bg
	}
bh:
	ba = a8 << 1 & (I << 29) >> 31 & 2147483647
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ab
	if ab == a7+124 {
		ac = ba
		ad = J
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = bb
	ac = ba
	ad = J
	goto h
bg:
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = g + 16
	goto bh
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = 0
	goto bf
aF:
	as = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aG
Q:
	bj = 0
	goto R
T:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto U
L:
	bn = 0
	goto M
O:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn1504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var N uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, B, av, bU, bV, bW, bX, bY, j, aw, bZ, ax, b0, b1, b2 int32
	var b3, b4, b5, e, O, b6, ay, b7, az, aA, b8, b9, aB, aC, ca, cb int32
	var n, h, cc, cd, ce, aD, cf, cg, ch, ci, k, cj, P, ck, aE, Q int32
	var aF, cl, cm, cn, co, o, d, C, p, i, aG, cp, cq, aH, aI, cr int32
	var cs, aJ, aK, ct, cu, cv, D, cw, aL, cx, cy, aM, aN, cz, cA, aO int32
	var q, cB, r, cC, f, aP, aQ, cD, cE, R, E, aR, cF, aS, aT, F int32
	var cG, aU, aV, aW, aX, S, T, U, V, W, cH, X, G, cI, Y, Z int32
	var aY, aZ, cJ, s, cK, g, a0, a1, cL, cM, aa, H, a2, cN, a3, a4 int32
	var I, cO, a5, a6, a7, a8, ab, ac, ad, ae, af, cP, ag, J, cQ, ah int32
	var ai, a9, t, ba, cR, cS, bb, bc, bd, cT, cU, be, cV, cW, bf, cX int32
	var cY, bg, cZ, c0, c1, c2, aj, c3, c4, bh, c5, bi, c6, bj, bk, c7 int32
	var c8, bl, c9, da, bm, db, dc, dd, de, ak, df, dg, bn, dh int32
	var y, di, v, K, z, bo, dj, bp, bq, al, br, bs, dk, dl, bt, bu int64
	var am, bv, bw, l, bx, by, w, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, A, bJ, bK, an, bL, bM, dm, dn, bN, bO, ao, bP, bQ, L, x int64
	var bR int64
	var ap, bS, aq, ar, bT, as, at, au float64
	_, _, _, _, _, _ = cI, cQ, c3, c5, df, dh
	u = m.G0
	c = u + -64
	m.G0 = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y&-4294967296 != -498216206336 {
		v = y
		goto d
	}
	B = base.I32_wrap_i64(y)
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 25361976 {
		goto r
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if bW&48 != 0 {
		v = y
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bY != 25437567 {
		v = y
		goto d
	}
	j = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if bZ&48 != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if b0 != 25437567 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+672))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b2 == b4 {
		goto v
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+9)))
	if b5 != 0 {
		n = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		n = e
		goto b
	}
	O = e & -1048576
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b6 != 0 {
		n = e
		goto b
	}
	ay = O - -64
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(e)>>6)&16380-256)))))
	az = int32(uint32(e) >> 3)
	if int32(uint32(b7)>>(uint(az)%32))&1 != 0 {
		n = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+32))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if b8 != 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if b9 == 1 {
		n = e
		goto b
	}
	aB = 1
	aC = az&131071 + aB
	ca = 0
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(aC)>>3)&32764-256)))))
	if int32(uint32(cb)>>(uint(aC)%32))&aB == ca {
		n = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	n = e
b:
	h = n
c:
	if h != 0 {
		goto x
	}
y:
	if h == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce == 25361976 {
		P = h
		goto j
	}
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = di
d:
	if 18446743528248705024 <= uint64(v) {
		goto A
	}
	aD = 0
B:
	switch aD {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto C
	case 6:
		goto D
	case 8:
		goto E
	case 10:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c6 = m.G1
	bj = 40
	*(*int32)(unsafe.Add(a, uint32(c6+bj))) = bi
	bk = 8530192
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+bj)))
	m.StepsLeft = b - 1
	bl = Fn927(m, c8)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c9 < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	da = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bm = da
L:
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if dd == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	de = Fn1018(m, bk)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	df = Fn985(m, bk, de, 1, ak)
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
M:
	m.StepsLeft = b - 1
	dg = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	bn = 25925896
	m.StepsLeft = b - 1
	dh = Fn985(m, bl, dg, 1, bn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dc
	*(*int32)(unsafe.Add(a, _consts[2])) = db
	if base.B2i32(bm == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = 8530256
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV+40)))
	m.StepsLeft = b - 1
	bf = Fn927(m, cW)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	if cX < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	cY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bg = cY
Q:
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if c1 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	c2 = Fn1018(m, be)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	c3 = Fn985(m, be, c2, 1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aj)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	c4 = Fn1018(m, bf)
	a = m.M
	b = m.StepsLeft
	bh = 25925896
	m.StepsLeft = b - 1
	c5 = Fn985(m, bf, c4, 1, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = c0
	*(*int32)(unsafe.Add(a, _consts[2])) = cZ
	if base.B2i32(bg == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(cU+40))) = a0
	goto l
V:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT+40))) = aP
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	m.G0 = c - -64
	m.StepsLeft = b
	return bb
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 12
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + -20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	aE = 16
	ap = *(*float64)(unsafe.Add(a, uint32(P+aE)))
	if l1 != 0 {
		goto W
	}
	Q = 8637704
X:
	K = *(*int64)(unsafe.Add(a, uint32(Q)))
	if uint64(K) <= 18446743536838639615 {
		goto Y
	}
	aF = 0
	m.StepsLeft = b - 1
	cl = Fn1672(m, l0, Q, u+-32)
	a = m.M
	b = m.StepsLeft
	if cl == aF {
		ba = aF
		goto Z
	}
aa:
	if base.F64_ne(ap, ap) != 0 {
		goto ab
	}
	z = base.I64_trunc_sat_f64_s(ap)
	cm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	o = *(*int32)(unsafe.Add(a, uint32(co)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if d == 0 {
		goto ac
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	p = *(*int32)(unsafe.Add(a, uint32(o)+788))
	if p == 0 {
		goto ad
	}
	aJ = C + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if aK == 0 {
		goto ae
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cv = Fn1015(m, ct, cu)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto af
	}
	aM = aJ
ag:
	aN = aM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+788))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = cA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO == 0 {
		goto ah
	}
ai:
	q = cz
aj:
	if q != 0 {
		goto ak
	}
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aP = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto V
	}
	aQ = f + 24
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cD != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 658
	dl = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dl
	bt = 1000
	bu = base.I64_div_s(z, bt)
	am = (z-bu*bt)>>63 + bu
	if am < -8640000000000 {
		goto an
	}
	bv = am
ao:
	if 8640000000000 < am {
		goto ap
	}
	bw = bv
aq:
	m.StepsLeft = b - 1
	cE = Fn6465(m, aQ, f+112, bw, u+-56)
	a = m.M
	b = m.StepsLeft
	R = 0
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = E & 128
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = E & 15
	if aS == R {
		T = R
		U = R
		goto f
	}
	aT = m.G1
	F = aT + 52
	cG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cG != aU&1073741823 {
		Y = 63
		goto g
	}
	if E&3 != 1 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aV == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aV - 1
	Z = 0
ar:
	if Z != 0 {
		bi = Z
		goto k
	}
	aY = cE
as:
	l = base.I64_extend_i32_s(aY) + z
	aq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if uint64(base.I64_reinterpret_f64(aq)&9223372036854775807) <= 9218868437227405311 {
		goto at
	}
	as = math.Float64frombits(uint64(0x7ff8000000000000))
au:
	bH = 86400000
	bI = base.I64_div_s(l, bH)
	if uint64(base.I64_reinterpret_f64(as)&9223372036854775807) < 9218868437227405312 {
		goto av
	}
	at = math.Float64frombits(uint64(0x7ff8000000000000))
aw:
	if base.F64_lt(base.F64_abs(at), float64(8.6400000864e+15)) != 0 {
		goto ax
	}
	L = int64(-9223372036854775807 - 1)
ay:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = -523986010112
	*(*int64)(unsafe.Add(a, uint32(t+72))) = x
	*(*int64)(unsafe.Add(a, uint32(t - -64))) = x
	*(*int64)(unsafe.Add(a, uint32(t+56))) = x
	*(*int64)(unsafe.Add(a, uint32(t+48))) = x
	*(*int64)(unsafe.Add(a, uint32(t+40))) = x
	*(*int64)(unsafe.Add(a, uint32(t+32))) = x
	bR = L >> 63
	if 8640000000000000 < uint64(L^bR-bR) {
		goto az
	}
	au = base.F64_convert_i64_s(L)
aA:
	*(*float64)(unsafe.Add(a, uint32(t+16))) = au
	*(*float64)(unsafe.Add(a, uint32(l2))) = au
aB:
	ba = 1
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bb = ba
	bc = cR
	bd = cS
	goto m
o:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + -20
	bb = 0
	bc = cj
	bd = l0 + 12
	goto m
r:
	P = B
	goto j
t:
	h = j
	goto c
u:
	h = j
	goto c
v:
	h = j
	goto c
w:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
x:
	if j != h {
		j = h
		goto s
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8448702
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, u+-48, 2)
	a = m.M
	b = m.StepsLeft
	goto o
E:
	k = 8477382
	goto a
F:
	k = 8534366
	goto a
G:
	cf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	k = ci
	goto a
H:
	k = 8411591
	goto a
J:
	k = 8479425
	goto a
I:
	k = 8493787
	goto a
C:
	k = 8480040
	goto a
D:
	k = 8529440
	goto a
A:
	aD = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto B
W:
	Q = l2 + aE
	goto X
Y:
	if uint64(K) < 18446743528248705024 {
		goto aC
	}
	bS = base.F64_convert_i32_s(base.I32_wrap_i64(K))
aD:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bS
	goto aa
aC:
	bS = base.F64_reinterpret_i64(K)
	goto aD
ab:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto aB
ac:
	q = 0
	goto aj
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 3
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bo
	dj = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dj
	cp = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bo
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = cq - aG
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH == 0 {
		goto aF
	}
aG:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+788))
	*(*int32)(unsafe.Add(a, uint32(o)+788)) = i
	if aI == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cr = Fn6462(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(o)+788))
	if cs != 0 {
		goto e
	}
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(o)+788)) = 0
	goto aH
aF:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aG
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 3
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = d
	if D == 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	aL = cw - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
p:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cx + 1
	m.StepsLeft = b - 1
	Fn6460(m, p)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = cy
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ai
ak:
	cB = m.G0
	r = cB - 32
	m.G0 = r
	bp = 1000
	bq = base.I64_div_s(z, bp)
	al = (z-bq*bp)>>63 + bq
	if al < -8640000000000 {
		goto aI
	}
	br = al
aJ:
	if 8640000000000 < al {
		goto aK
	}
	bs = br
aL:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 658
	dk = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dk
	m.StepsLeft = b - 1
	cC = Fn6465(m, q, q+88, bs, r+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	aY = cC
	goto as
aI:
	br = -8639999913600
	goto aJ
aK:
	bs = 8640000000000
	goto aL
al:
	m.StepsLeft = b - 1
	Fn6461(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	bv = -8639999913600
	goto ao
ap:
	bw = 8640000000000
	goto aq
g:
	Z = Y
	goto ar
f:
	V = f + 4
aM:
	N++
	if N&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	cH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(W), base.Ui32(T)))
	if W != cH {
		goto aM
	}
	X = 0
	if base.B2i32(aS == X)|base.B2i32(aR == X) == X {
		goto aN
	}
aO:
	G = 0
	if base.B2i32(cF == G)&base.B2i32(G <= W) != 0 {
		Y = G
		goto g
	}
	cI = base.AtomicNotify(m, V, int32(0), int32(1))
	Y = G
	goto g
n:
	if aR != 0 {
		goto aP
	}
aQ:
	aW = aU << 1 & (E << 29) >> 31 & 2147483647
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aX))) = S
	if S == aT+124 {
		T = aW
		U = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S-4))) = aX
	T = aW
	U = F
	goto f
aP:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = f + 16
	goto aQ
aN:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = 0
	goto aO
at:
	ar = float64(0)
	if base.F64_eq(aq, ar) != 0 {
		goto aR
	}
	bT = base.F64_add(base.F64_trunc(aq), ar)
aS:
	bx = 1000
	by = base.I64_div_s(l, bx)
	w = 63
	bz = 60
	bA = base.I64_rem_s((l-by*bx)>>(uint(w)%64)+by, bz)
	aZ = 60
	bB = 3600000
	bC = base.I64_div_s(l, bB)
	bD = base.I64_rem_s((l-bC*bB)>>(uint(w)%64)+bC, int64(24))
	bE = 60000
	bF = base.I64_div_s(l, bE)
	bG = base.I64_rem_s((l-bF*bE)>>(uint(w)%64)+bF, bz)
	as = base.F64_add(bT, base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(bA>>(uint(w)%64))&aZ+base.I32_wrap_i64(bA)), float64(1000)), base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(bD>>(uint(w)%64))&24+base.I32_wrap_i64(bD)), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(bG>>(uint(w)%64))&aZ+base.I32_wrap_i64(bG)), float64(60000)))))
	goto au
aR:
	bT = ar
	goto aS
av:
	at = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((l-bI*bH)>>63+bI)), float64(8.64e+07)), as)
	goto aw
ax:
	A = base.I64_trunc_sat_f64_s(at)
	if q != 0 {
		goto aT
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	a0 = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto U
	}
	a1 = g + 24
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cL != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 657
	dn = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = dn
	bN = 1000
	bO = base.I64_div_s(A, bN)
	ao = (A-bO*bN)>>63 + bO
	if ao < -8640000000000 {
		goto aW
	}
	bP = ao
aX:
	if 8640000000000 < ao {
		goto aY
	}
	bQ = bP
aZ:
	m.StepsLeft = b - 1
	cM = Fn6465(m, a1, g+72, bQ, c)
	a = m.M
	b = m.StepsLeft
	aa = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = H & 128
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = H & 15
	if a3 == aa {
		ac = aa
		ad = aa
		goto h
	}
	a4 = m.G1
	I = a4 + 52
	cO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cO != a5&1073741823 {
		ah = 63
		goto i
	}
	if H&3 != 1 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a6 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a6 - 1
	ai = 0
a0:
	if ai != 0 {
		bi = ai
		goto k
	}
	a9 = cM
a1:
	L = A - base.I64_extend_i32_s(a9)
	goto ay
aT:
	cJ = m.G0
	s = cJ - 32
	m.G0 = s
	bJ = 1000
	bK = base.I64_div_s(A, bJ)
	an = (A-bK*bJ)>>63 + bK
	if an < -8640000000000 {
		goto a2
	}
	bL = an
a3:
	if 8640000000000 < an {
		goto a4
	}
	bM = bL
a5:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 657
	dm = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dm
	m.StepsLeft = b - 1
	cK = Fn6465(m, q, q+48, bM, s+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + 32
	a9 = cK
	goto a1
a2:
	bL = -8639999913600
	goto a3
a4:
	bM = 8640000000000
	goto a5
aU:
	m.StepsLeft = b - 1
	Fn6461(m, a1)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	bP = -8639999913600
	goto aX
aY:
	bQ = 8640000000000
	goto aZ
i:
	ai = ah
	goto a0
h:
	ae = g + 4
a6:
	N++
	if N&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	cP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(af), base.Ui32(ac)))
	if af != cP {
		goto a6
	}
	ag = 0
	if base.B2i32(a3 == ag)|base.B2i32(a2 == ag) == ag {
		goto a7
	}
a8:
	J = 0
	if base.B2i32(cN == J)&base.B2i32(J <= af) != 0 {
		ah = J
		goto i
	}
	cQ = base.AtomicNotify(m, ae, int32(0), int32(1))
	ah = J
	goto i
q:
	if a2 != 0 {
		goto a9
	}
ba:
	a7 = a5 << 1 & (H << 29) >> 31 & 2147483647
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	if ab == a4+124 {
		ac = a7
		ad = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = a8
	ac = a7
	ad = I
	goto h
a9:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = g + 16
	goto ba
a7:
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = 0
	goto a8
az:
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aA
P:
	bg = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
K:
	bm = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn1999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, by, c, am, L, bz, h, an, ao, q, bA, bB, bC, r, e, bD int32
	var bE, bF, bG, bH, z, ap, bI, aq, k, ar, bJ, as, at, bK, bL, bM int32
	var N, s, bN, au, av, bO, aw, ax, bP, ay, az, aA, aB, O, bQ, aC int32
	var x, aD, bR, aE, A, B, bS, bT, bU, P, aF, bV, bW, aG, Q, R int32
	var bX, bY, aH, bZ, b0, S, aI, C, aJ, b1, b2, aK, aL, aM, D, aN int32
	var T, U, E, F, b3, b4, aO, b5, b6, aP, b7, b8, aQ, b9, ca, V int32
	var aR, cb, l, cc, cd, ce, cf, cg, W, aS, ch, ci, cj, X, ck, cl int32
	var n, d, f, j, Y, g, t, G, aT, aU, aV, aW, Z, cm, cn, co int32
	var aa, ab, i, cp, aX, aY, cq, cr, cs, ac, u, ct, aZ, a0, cu, a1 int32
	var a2, cv, a3, a4, a5, a6, a7, cw, a8, a9, ad, y, cx, cy, ba, H int32
	var I, cz, cA, cB, ae, bb, cC, cD, bc, af, ag, bd, cE, cF, be, cG int32
	var cH, bf, p, bg, bh, ah, bi, bj, bk, bl, cI, bm, bn, ai, aj, v int32
	var bo, bp, cJ, J, cK, bq, cL, cM, br, bs, K, bt, cN, cO, cP, bu int32
	var cQ, bv, cR, w, cS, cT, cU, cV, cW, ak, bw, cX, cY, bx, o int32
	_, _, _, _, _ = bW, ci, cD, cQ, cY
	al = 0
	by = m.G0
	c = by - 48
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am&16 == al {
		goto v
	}
	h = l1
	an = am
w:
	ao = h + 8
	q = l0 + 56
	if an&1024 != 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 28
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cl&64 != 0 {
		goto y
	}
	n = ck
z:
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d == 0 {
		i = X
		goto a
	}
	f = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(n+f<<1))))
	if j&64512 != 55296 {
		goto f
	}
	Y = f + 1
	if uint32(d) <= uint32(Y) {
		goto f
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(n+Y<<1))))
	if g&64512 != 56320 {
		goto f
	}
	t = base.B2i32(base.B2i32(j != 55297) == 0)
	G = 65535
	if t&base.B2i32(uint32(g) < 56360)|t&base.B2i32(uint32((g+9040)&G) < 36)|(t&base.B2i32(uint32((g+8848)&G) < 11)|t&base.B2i32(uint32((g+8836)&G) < 15))|(t&base.B2i32(uint32((g+8820)&G) < 7)|t&base.B2i32(g&57342 == 56724)) != 0 {
		i = f
		goto a
	}
	aT = base.B2i32(base.B2i32(j != 55299) == 0)
	aU = 65535
	if aT&base.B2i32(uint32((g+9088)&aU) < 51)|aT&base.B2i32(uint32((g+8880)&aU) < 22) != 0 {
		i = f
		goto a
	}
	aV = g & 57312
	if base.B2i32(j == 55302)&base.B2i32(aV == 56480) != 0 {
		i = f
		goto a
	}
	aW = base.B2i32(base.B2i32(j != 55323) == 0)
	if aW&base.B2i32(aV == 56896)|aW&base.B2i32(uint32((g+8544)&65535) < 25) != 0 {
		i = f
		goto a
	}
	if base.B2i32(j == 55354)&base.B2i32(uint32((g+8960)&65535) < 34) == 0 {
		aa = Y
		goto g
	}
	i = f
a:
	if i == d {
		w = h
		goto h
	}
	if uint32(d) < 13 {
		af = 1
		goto k
	}
	if 1073741823 <= uint32(d) {
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+1308)))
	if cs != 1 {
		goto c
	}
	ac = (d<<1 + 7) & -8
	if 1024 < uint32(ac) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	a0 = aZ + ac
	if uint32(ct) < uint32(a0) {
		goto C
	}
	a3 = aZ
	a4 = a0
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	H = a3
	I = 1
i:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch cz - 2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	af = 1
k:
	ag = af
m:
	if ag == 0 {
		w = 0
		goto h
	}
	bd = i << 1
	if bd != 0 {
		goto G
	}
H:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cH != 0 {
		goto I
	}
	bf = c
J:
	m.StepsLeft = b - 1
	p = Fn2000(m, bf, n, i, d, d)
	a = m.M
	b = m.StepsLeft
	if uint32(d) <= uint32(p) {
		goto K
	}
	bg = (d - p) & 3
	if bg == 0 {
		goto L
	}
	bh = p
	ah = n + p<<1
	bi = d
	bj = bg
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bh + bk
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bm = bi + base.B2i32(cI == 304)
	bn = bj - bk
	if bn != 0 {
		bh = bl
		ah = ah + 2
		bi = bm
		bj = bn
		goto M
	}
	ai = bl
	aj = bm
N:
	if uint32(p-d) <= 4294967292 {
		goto O
	}
	K = aj
P:
	bt = 0
	m.StepsLeft = b - 1
	cN = Fn5989(m, c, l0, d, K)
	a = m.M
	b = m.StepsLeft
	if cN == bt {
		w = bt
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cP != 0 {
		goto Q
	}
	bu = c
R:
	m.StepsLeft = b - 1
	cQ = Fn2000(m, bu, n, p, d, K)
	a = m.M
	b = m.StepsLeft
	bv = K
S:
	m.StepsLeft = b - 1
	cR = Fn5991(m, c, l0, bv, 0)
	a = m.M
	b = m.StepsLeft
	w = cR
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380908
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch cU - 2 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		o = w
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
v:
	m.StepsLeft = b - 1
	L = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		bz = *(*int32)(unsafe.Add(a, uint32(L)))
		h = L
		an = bz
		goto w
	}
	o = 0
	goto b
x:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bC&64 != 0 {
		goto V
	}
	r = bB
W:
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch e {
	case 0:
		k = e
		ar = al
		goto n
	case 1:
		goto X
	default:
	}
	z = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z+r))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))))
	if bI != ap {
		k = z
		ar = 1
		goto n
	}
	aq = z + 1
	if e != aq {
		z = aq
		goto Y
	}
	l = h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380888
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch ce - 2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		o = l
		goto b
	}
V:
	r = ao
	goto W
n:
	if k == e {
		l = h
		goto d
	}
	if uint32(e) < 25 {
		Q = 1
		goto o
	}
	if 1073741823 <= uint32(e) {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1308)))
	if bM != 1 {
		goto e
	}
	N = (e + 7) & 2147483640
	if 1024 < uint32(N) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	av = au + N
	if uint32(bN) < uint32(av) {
		goto ac
	}
	ay = au
	az = av
ad:
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	A = ay
	B = 1
j:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch bS - 2 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	Q = 1
o:
	R = Q
q:
	if R == 0 {
		l = 0
		goto d
	}
	if k != 0 {
		goto ag
	}
ah:
	if ar == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b0 != 0 {
		goto ai
	}
	S = c
aj:
	aI = (e - k) & 3
	if aI != 0 {
		goto ak
	}
	D = k
al:
	if 4294967292 < uint32(k-e) {
		goto r
	}
	aN = e
	T = r
	U = S
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + U
	F = D + T
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b4)
	aO = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+aO))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(E+aO))) = uint8(b6)
	aP = 2
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(F+aP))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(E+aP))) = uint8(b8)
	aQ = 3
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F+aQ))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(E+aQ))) = uint8(ca)
	V = 4
	aR = aN - V
	if D != aR {
		aN = aR
		T = T + V
		U = U + V
		goto am
	}
r:
	m.StepsLeft = b - 1
	cb = Fn5990(m, c, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	l = cb
	goto d
X:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[9]))))
	bH = *(*int32)(unsafe.Add(a, uint32(bE+bG<<2)+uint32(_consts[11])))
	l = bH
	goto d
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bJ + as
	at = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, at)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bK - as
	R = at
	goto q
e:
	if uint32(e) <= 513 {
		goto an
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, e+9)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	aD = 1
	bR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(aD))
	aE = x + 8
	*(*uint8)(unsafe.Add(a, uint32(aE+e))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e + aD
	A = aE
	B = 3
	goto j
ac:
	m.StepsLeft = b - 1
	bO = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if bO != 99 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = aw + N
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(bP) < uint32(ax) {
		goto e
	}
	ay = aw
	az = ax
	goto ad
an:
	aA = 2
	m.StepsLeft = b - 1
	aB = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		A = aB
		B = aA
		goto j
	}
	O = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	aC = Fn5610(m, bQ, O, e, O, l0)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		A = aC
		B = aA
		goto j
	}
	Q = O
	goto o
ao:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	R = 0
	goto q
s:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto p
af:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	P = bU - 8
	aF = 1
	bV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(aF)))
	if bV != aF {
		goto p
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	aG = P
	goto s
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aG = bT
	goto s
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bY != 0 {
		goto ap
	}
	aH = c
aq:
	base.MemoryCopy(m, aH, r, k)
	goto ah
ap:
	aH = bX
	goto aq
ai:
	S = bZ
	goto aj
ak:
	C = k
	aJ = aI
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C+r))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(C+S))) = uint8(b2)
	aK = 1
	aL = C + aK
	aM = aJ - aK
	if aM != 0 {
		C = aL
		aJ = aM
		goto ar
	}
	D = aL
	goto al
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	W = cg - 8
	aS = 1
	ch = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(aS)))
	if ch != aS {
		o = l
		goto b
	}
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	o = l
	goto b
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	o = l
	goto b
y:
	n = ao
	goto z
as:
	i = ab
	goto a
g:
	ab = aa + 1
	if uint32(ab) < uint32(d) {
		f = ab
		goto A
	}
	goto as
f:
	if uint32(j) <= 127 {
		goto at
	}
	Z = 6
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(Z)%32)))+uint32(_consts[12]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j&63|cm<<(uint(Z)%32))+uint32(_consts[13]))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn*Z)+uint32(_consts[14]))))
	if co != 0 {
		i = f
		goto a
	}
	aa = f
	goto g
at:
	if 26 <= uint32((j-65)&65535) {
		aa = f
		goto g
	}
	i = f
	goto a
B:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cp + aX
	aY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aY)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cq - aX
	ag = aY
	goto m
c:
	if uint32(d) <= 256 {
		goto au
	}
	ad = d << 1
	m.StepsLeft = b - 1
	y = Fn1061(m, ad+10)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	cx = 1
	cy = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(cx))
	ba = y + 8
	*(*uint16)(unsafe.Add(a, uint32(ba+ad))) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ad + 2
	H = ba
	I = 3
	goto i
C:
	m.StepsLeft = b - 1
	cu = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if cu != 99 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = a1 + ac
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(cv) < uint32(a2) {
		goto c
	}
	a3 = a1
	a4 = a2
	goto D
au:
	a5 = 2
	a6 = d << 1
	m.StepsLeft = b - 1
	a7 = Fn1061(m, a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		H = a7
		I = a5
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = 0
	m.StepsLeft = b - 1
	a9 = Fn5610(m, cw, a8, a6, a8, l0)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		H = a9
		I = a5
		goto i
	}
	af = 0
	goto k
av:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = 0
	goto m
t:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto l
F:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = cB - 8
	bb = 1
	cC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(bb)))
	if cC != bb {
		goto l
	}
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	bc = ae
	goto t
E:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = cA
	goto t
G:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cF != 0 {
		goto aw
	}
	be = c
ax:
	base.MemoryCopy(m, be, n, bd)
	goto H
aw:
	be = cE
	goto ax
I:
	bf = cG
	goto J
K:
	bv = d
	goto S
L:
	ai = p
	aj = d
	goto N
O:
	v = n + ai<<1
	bo = aj
	bp = d - ai
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	J = 304
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	bq = 4
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(v+bq))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(v+6))))
	br = bo + base.B2i32(cJ == J) + base.B2i32(cK == J) + base.B2i32(cL == J) + base.B2i32(cM == J)
	bs = bp - bq
	if bs != 0 {
		v = v + 8
		bo = br
		bp = bs
		goto ay
	}
	K = br
	goto P
Q:
	bu = cO
	goto R
u:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	o = w
	goto b
U:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ak = cW - 8
	bw = 1
	cX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ak))), base.Ui32(bw)))
	if cX != bw {
		o = w
		goto b
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	bx = ak
	goto u
T:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bx = cV
	goto u
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aZ, n, ac, i, a0, o, a1, ad, v, w, ae, a2, d, D, e int32
	var a3, af, ag, a4, a5, ah, ai, aj, a6, x, ak, a7, E, F, a8, p int32
	var G, al, H, am, a9, ba, I, an, bb, q, ao, bc, ap, y, z, aq int32
	var bd, r, J, ar, K, as, be, s, L, at, N, au, O, P, t, bf int32
	var av, bg, Q, bh, bi, R, j, S, aw, ax, T, ay, az, bj, U, aA int32
	var bk, V, aB, bl, aC, W, k, X, aD, aE, Y, aF, aG, bm, Z, aH int32
	var bn, aa, aI, bo, aJ, bp, bq, aK, br, aL, bs, aM, bt, aN, c, g int32
	var bu, aO, aP, aQ, h, A, B, aR, bv, aS, bw, bx, f, by, bz, aT int32
	var aU, bA, aV, bB, aW, aX, ab, bC, bD, bE, l, bF int32
	var bG, aY, u int64
	_ = by
	C = 0
	aZ = m.G0
	n = aZ - 288
	m.G0 = n
	ac = 12
	m.StepsLeft = b - 1
	i = Fn909(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(base.B2i32(a0 != C))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn2270(m, n+ac, l2)
	a = m.M
	b = m.StepsLeft
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+268)))
	if a1 == 1 {
		goto q
	}
r:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	h = aN
	A = 5
	B = C
f:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if aR != o+12 {
		goto s
	}
t:
	if A&1 == 0 {
		goto u
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	bw = A & 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bw)
	if h == aS {
		l = B
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bx != 1178881536 {
		l = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	f = h + 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 25887292
	m.StepsLeft = b - 1
	by = Fn9506(m, h+376)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = 25882208
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+344)))
	if bz == 1 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879664
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+148)))
	if bA == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if aV == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
h:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bB != 1 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW != 25542640 {
		goto x
	}
y:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if aX == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25887260
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	l = bE
g:
	if l == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if bF != 1313231360 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9547(m, l+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if l == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = n + 288
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	if e == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 392)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto E
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aO
	aP = aO
	aQ = 3
F:
	h = aP
	A = aQ
	B = e
	goto f
q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(n)+284)) = ad
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = n + 284
	a2 = m.G0
	d = a2 - 576
	m.G0 = d
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(248)))
	m.StepsLeft = b - 1
	e = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	af = 0
	if base.B2i32(a3&3 == af)|base.B2i32(D == af) != 0 {
		goto j
	}
	base.MemoryFill(m, e, int32(0), D)
j:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = 3
	ag = 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = 38654705671
	a4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+108)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = -2
	a5 = 65533
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 4
	ah = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+46)) = uint8(ah)
	ai = 25879776
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	*(*uint8)(unsafe.Add(a, uint32(e)+34)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = 1313231360
	aj = e + 192
	a6 = m.G0
	x = a6 - 32
	m.G0 = x
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if ak == 0 {
		goto H
	}
	E = ak
I:
	if aj == E {
		goto J
	}
	F = e + 196
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a8 != 2 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	if p == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = 0
	if base.B2i32(G == al)|base.B2i32(G == 25542640) == al {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = 0
	if base.B2i32(H == am)|base.B2i32(H == 25542640) == am {
		goto M
	}
N:
	if p == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
c:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a9)
	m.StepsLeft = b - 1
	Fn8478(m, F, E+4)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = x + 32
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(e)+240)) = aY
	*(*int64)(unsafe.Add(a, uint32(e)+232)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = 25837860
	if v == 0 {
		goto O
	}
	if -1 <= w {
		goto P
	}
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(d)+524)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	ap = d + 40
	y = 0
	m.StepsLeft = b - 1
	Fn9852(m, ap, d+512, y, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn8485(m, d+4, base.I32_wrap_i64(bG), y, y, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn9539(m, d+272, ap, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9546(m, e+8, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9547(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = 25543456
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bd != 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if r == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ar = 0
	if base.B2i32(J == ar)|base.B2i32(J == 25542640) == ar {
		goto Q
	}
R:
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = 0
	if base.B2i32(K == as)|base.B2i32(K == 25542640) == as {
		goto S
	}
T:
	if r == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 25543456
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if be != 2 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if s == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	at = 0
	if base.B2i32(L == at)|base.B2i32(L == 25542640) == at {
		goto U
	}
V:
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = 0
	if base.B2i32(N == au)|base.B2i32(N == 25542640) == au {
		goto W
	}
X:
	if s == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if O != 0 {
		goto Y
	}
Z:
	P = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if P != 0 {
		goto aa
	}
ab:
	t = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if t == 0 {
		goto l
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bf == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if av == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
m:
	if t == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
l:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+152))
	switch bg - 1 {
	case 0, 1:
		goto ac
	default:
	}
n:
	R = d + 68
	*(*int32)(unsafe.Add(a, uint32(R))) = 25879776
	j = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if j != 0 {
		goto ad
	}
ae:
	W = d + 56
	*(*int32)(unsafe.Add(a, uint32(W))) = 25879776
	k = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if k != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = 25837860
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+516)))
	if bp&4 == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+528))
	aK = bq - 4
	br = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = br - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+528))
	aM = bs - 4
	if aM == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 576
	bt = *(*int32)(unsafe.Add(a, uint32(n)+284))
	if bt <= 0 {
		goto C
	}
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 7
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	m.StepsLeft = b - 1
	a7 = Fn8475(m, x+28)
	a = m.M
	b = m.StepsLeft
	E = a7
	goto I
K:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(ba)
	goto k
P:
	if w == -1 {
		goto ah
	}
	q = w
ai:
	if q <= 1023 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = q
	ao = 65512
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+528)) = v
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = base.B2i32(w == -1) + q
	goto k
ah:
	I = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = I + 2
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(I+v))))
	if bb != 0 {
		I = an
		goto al
	}
	q = (an - 2) >> 1
	goto ai
aj:
	ao = q<<5 | 8
	goto ak
Q:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	if O != 25542640 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 0
	goto Z
am:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto an
aa:
	if P != 25542640 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 0
	goto ab
ao:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto ap
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if Q == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	goto n
ad:
	S = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aw = 0
	if base.B2i32(S == aw)|base.B2i32(S == 25542640) == aw {
		goto aq
	}
ar:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 0 < ax {
		goto as
	}
at:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bl == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aC == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
o:
	if j != 25542640 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	goto ae
aq:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	T = 0
	ay = ax
	az = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bj+T)))
	aA = 0
	if base.B2i32(U == aA)|base.B2i32(U == 25542640) == aA {
		goto ax
	}
	V = ay
ay:
	aB = az + 1
	if aB < V {
		T = T + 4
		ay = V
		az = aB
		goto aw
	}
	goto at
ax:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = bk
	goto ay
au:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto av
af:
	X = *(*int32)(unsafe.Add(a, uint32(k)+52))
	aD = 0
	if base.B2i32(X == aD)|base.B2i32(X == 25542640) == aD {
		goto az
	}
aA:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < aE {
		goto aB
	}
aC:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bo == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aJ == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
p:
	if k != 25542640 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	goto ag
az:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	Y = 0
	aF = aE
	aG = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(bm+Y)))
	aH = 0
	if base.B2i32(Z == aH)|base.B2i32(Z == 25542640) == aH {
		goto aG
	}
	aa = aF
aH:
	aI = aG + 1
	if aI < aa {
		Y = Y + 4
		aF = aa
		aG = aI
		goto aF
	}
	goto aC
aG:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = bn
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto aE
D:
	h = ad
	A = 5
	B = C
	goto f
E:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 20
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25887260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1178881536
	*(*int32)(unsafe.Add(a, uint32(c))) = 1430672896
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+316)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	*(*uint16)(unsafe.Add(a, uint32(c)+368)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 8637602
	bu = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+386)) = uint8(bu)
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	aP = c
	aQ = g
	goto F
s:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto B
v:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+336))
	if aT != 25542640 {
		goto aI
	}
aJ:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+344)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = aU
	goto w
aI:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto aJ
x:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	m.StepsLeft = b - 1
	m.T0[bD].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn2553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cn, c, co, F, aD, U, d, g, p, cp, v, aE, aF, G, aG, V int32
	var aH, W, aI, aJ, aK, aL, cq, aM, aN, aO, aP, aQ, X, Y, Z, aR int32
	var aS, cr, aT, aU, aV, aW, aX, aY, cs, ct, cu, cv, q, cw, w, H int32
	var aZ, aa, a0, ab, a1, a2, a3, a4, cx, a5, a6, a7, a8, a9, ac, ad int32
	var ae, ba, bb, cy, bc, bd, be, bf, bg, bh, x, bi, I, bj, bk, bl int32
	var cz, cA, bm, cB, cC, cD, cE, J, cF, cG, cH, cI, cJ, e, af, cK int32
	var bn, bo, bp, bq, br, bs, k, cL, K, y, ag, cM, L, z, cN, N int32
	var cO, cP, f, A, B, bt, cQ, bu, cR, cS, cT, cU, cV, cW, cX, ah int32
	var l, C, cY, cZ, bv, c0, c1, c2, bw, c3, c4, c5, c6, c7, c8, c9 int32
	var bx, ai, by, da, O, h, bz, db, dc, bA, bB, aj, bC, dd, bD, P int32
	var ak, bE, al, am, bF, bG, bH, an, bI, bJ, ao, bK, ap, aq, ar, de int32
	var bL, bM, as, df, bN, bO, dg, bP, bQ, dh, at, di, dj, au, D, i int32
	var dk, dl, dm, dn, bR, bS, do, bT, bU, av, aw, bV, Q, ax, bW, bX int32
	var r, ay, bY, n, bZ, b0, j, dp, dq, dr, ds, b1, b2, dt, b3, b4 int32
	var az, du, R, b5, o, s, dv, b6, dw, b7, aA, dx, b8, dy, dz, b9 int32
	var dA, dB, ca, t, S, dC, E, dD, cb, u, cc, dE, dF, cd, ce, dG int32
	var aB, cf, cg, dH, dI, T, dJ, ch, ci, dK, aC, dL, dM, dN, dO, cj int32
	var dP, ck, cl int32
	var cm, dQ int64
	_, _, _, _, _, _, _, _ = cG, dk, dl, dm, dp, dq, dr, dN
	cn = m.G0
	c = cn - 32
	m.G0 = c
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if co == 1 {
		goto q
	}
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bs)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k != 0 {
		goto r
	}
	K = 0
s:
	y = k + K<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	ag = y + K<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	if k == 0 {
		N = y
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 < uint32(cM) {
		N = y
		goto i
	}
	L = k + 4
	z = K<<2 + k + 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(z) {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cN) < 2 {
		L = L + 4
		z = z + 8
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	N = z
i:
	cO = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if N != ag {
		goto v
	}
w:
	E = c + 8
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if dD != 1 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dQ = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = dQ + 256
	u = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	cd = 32 - dF
	ce = int32(1) << (uint(cd) % 32)
	dG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if dG != 0 {
		goto x
	}
	aB = 0
y:
	if uint32(cc+dE) < uint32(int32(uint32(aB*3)>>2)) {
		goto f
	}
	cf = 2
	if uint32(cc) < uint32(int32(uint32(aB)>>(uint(cf)%32))) {
		goto z
	}
	cg = ce
A:
	m.StepsLeft = b - 1
	dH = Fn2503(m, u, cg, 0)
	a = m.M
	b = m.StepsLeft
	if dH != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2583(m, u)
	a = m.M
	b = m.StepsLeft
f:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(E)+21)))
	if dI != 1 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	ch = dJ << 2
	if 12 <= uint32(ch) {
		goto B
	}
	aC = 4
C:
	dL = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if dL == 0 {
		goto g
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if int32(uint32(aC)>>(uint(32-dM)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dN = Fn2503(m, T, aC, 0)
	a = m.M
	b = m.StepsLeft
g:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cj = dO
D:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	ck = 1
	cl = dP ^ ck | base.B2i32(cj != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cl)
	m.G0 = c + 32
	m.StepsLeft = b
	return (cl ^ -1) & ck
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aD == 0 {
		goto E
	}
	U = l0 + 32
	d = F
	g = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cp == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = -2
	aF = p * -480352335
	if uint32(aF) <= 1 {
		goto G
	}
	G = aF & aE
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	V = int32(uint32(G) >> (uint(aG) % 32))
	aH = v + V<<2
	W = *(*int32)(unsafe.Add(a, uint32(aH)))
	if W == 0 {
		goto d
	}
	aI = 32 - aG
	if v != 0 {
		goto I
	}
	aJ = 0
J:
	aK = v + aJ<<2
	if G == W&-2 {
		goto K
	}
L:
	aM = -1
	aN = int32(int64(aM<<(uint(aI)%32)) ^ int64(aM))
	aO = aN & (V + 1)
	aP = v + aO<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto d
	}
	X = aQ
	Y = aO
	Z = 2
	aR = aP
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == X&-2 {
		goto N
	}
O:
	aT = (Y + Z) & aN
	aU = v + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		X = aV
		Y = aT
		Z = Z + 1
		aR = aU
		goto M
	}
d:
	cs = 0
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if ct&1 == cs {
		e = d
		goto a
	}
	cu = 0
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	q = cv & -8
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cw == cu {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q != 0 {
		goto P
	}
	H = -2
Q:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aa = int32(uint32(H) >> (uint(aZ) % 32))
	a0 = w + aa<<2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ab == 0 {
		e = d
		goto a
	}
	a1 = 32 - aZ
	if w != 0 {
		goto R
	}
	a2 = 0
S:
	a3 = w + a2<<2
	if H == ab&-2 {
		goto T
	}
U:
	a5 = -1
	a6 = int32(int64(a5<<(uint(a1)%32)) ^ int64(a5))
	a7 = a6 & (aa + 1)
	a8 = w + a7<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 0 {
		e = d
		goto a
	}
	ac = a9
	ad = a7
	ae = 2
	ba = a8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == ac&-2 {
		goto W
	}
X:
	bc = (ad + ae) & a6
	bd = w + bc<<2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != 0 {
		ac = be
		ad = bc
		ae = ae + 1
		ba = bd
		goto V
	}
	e = d
a:
	af = g + 4
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if af != cK+bn<<2 {
		d = e
		g = af
		goto F
	}
	bo = bn
	bp = e
	bq = af
Y:
	br = bo - (bq-bp)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = br
	cj = br
	goto D
E:
	bo = 0
	bp = F
	bq = F + aD<<2
	goto Y
j:
	bj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bj != 0 {
		goto Z
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(x&-1048576)+8)))
	if cA != 4 {
		e = d
		goto a
	}
	bm = 1
aa:
	cB = 0
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if cC&1 == cB {
		goto ab
	}
	cH = 0
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	*(*int32)(unsafe.Add(a, uint32(g))) = cI & -8
	m.StepsLeft = b - 1
	Fn2552(m, U, I, g, g)
	a = m.M
	b = m.StepsLeft
	if bm == cH {
		goto k
	}
	e = d
	goto a
G:
	G = aE
	goto H
I:
	aJ = int32(1) << (uint(aI) % 32)
	goto J
l:
	if 1 < uint32(aW) {
		x = p
		bi = aX
		I = aY
		goto j
	}
	goto d
K:
	aL = aK + V<<3
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cq == p {
		aW = W
		aX = aH
		aY = aL
		goto l
	}
	goto L
N:
	aS = aK + Y<<3
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cr == p {
		aW = X
		aX = aR
		aY = aS
		goto l
	}
	goto O
P:
	H = q * -480352335
	goto Q
R:
	a2 = int32(1) << (uint(a1) % 32)
	goto S
m:
	if uint32(bf) < 2 {
		e = d
		goto a
	}
	x = q
	bi = bg
	I = bh
	goto j
T:
	a4 = a3 + aa<<3
	cx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cx == q {
		bf = ab
		bg = a0
		bh = a4
		goto m
	}
	goto U
W:
	bb = a3 + ad<<3
	cy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cy == q {
		bf = ac
		bg = ba
		bh = bb
		goto m
	}
	goto X
k:
	if d != g {
		goto ac
	}
ad:
	e = d + 4
	goto a
ae:
	if bl == 0 {
		e = d
		goto a
	}
	goto k
Z:
	bk = -1048576
	bl = *(*int32)(unsafe.Add(a, uint32(bj&bk)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(x&bk)+8)))
	if cz != 4 {
		goto ae
	}
	bm = base.B2i32(bl == 0)
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(I) | base.I64_extend_i32_u(bi)<<32
	m.StepsLeft = b - 1
	Fn2547(m, U, c+8)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cE != 0 {
		goto af
	}
	J = 0
ag:
	if uint32(J) < 5 {
		e = d
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(J)>>2)) < uint32(cF) {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn2503(m, U, int32(uint32(J)>>1), 0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
af:
	J = int32(1) << (uint(32-cD) % 32)
	goto ag
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	goto ad
r:
	K = bs << (uint(32-cL) % 32)
	goto s
v:
	cP = m.G1
	f = l0 - -64
	A = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	bt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bt != 0 {
		goto ai
	}
	bu = 0
aj:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(B&-1048576)+8)))
	if cR == 4 {
		goto ak
	}
	bQ = B
al:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bu&dh != 1 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(di)>>1)) <= uint32(at) {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dj == at {
		goto am
	}
	b8 = at
an:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(dy+b8<<2))) = bQ
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dz + 1
h:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = dA + 8
	S = dB + 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ca) <= uint32(t) {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dC) < 2 {
		t = t + 8
		S = S + 4
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	if t != ca {
		A = t
		goto ah
	}
	goto w
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(bt&-1048576)))
	bu = base.B2i32(cQ != 0)
	goto aj
ak:
	cS = 0
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if cT&1 == cS {
		goto aq
	}
	cW = 0
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	ah = cX & -8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	if l == cW {
		goto e
	}
	C = l & -1048576
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	if cY == 0 {
		goto ar
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l-8)))
	bv = cZ & -4
as:
	c0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)+8))))
	if c1 == 0 {
		goto e
	}
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(c2)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+32))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	if c3 == 1 {
		goto at
	}
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, c7, l, c9)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	bx = 8
	ai = c + bx
	by = c + 4
	da = m.G0
	O = da - 16
	m.G0 = O
	h = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	cm = *(*int64)(unsafe.Add(a, uint32(ai)))
	bz = base.I32_wrap_i64(cm)
	db = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	*(*int64)(unsafe.Add(a, uint32(bz))) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cm
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	Fn2547(m, h, O+bx)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bB = 32 - bA
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = -2
	dd = *(*int32)(unsafe.Add(a, uint32(by)))
	bD = dd * -480352335
	if uint32(bD) <= 1 {
		goto av
	}
	P = bD & bC
aw:
	ak = int32(uint32(P) >> (uint(bA) % 32))
	bE = 2
	al = aj + ak<<(uint(bE)%32)
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) < uint32(bE) {
		goto ax
	}
	bG = -1
	bH = ak
	an = 1
	bI = al
	bJ = am
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ | ao
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = (bH + an) & int32(int64(bG<<(uint(bB)%32))^int64(bG))
	aq = bK + ap<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ao) < uint32(ar) {
		bH = ap
		an = an + ao
		bI = aq
		bJ = ar
		goto ay
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bL = aq
	bM = ar
	as = bK + int32(1)<<(uint(32-de)%32)<<2 + ap<<3
az:
	if bM == 1 {
		goto aA
	}
	bO = P
aB:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bO
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	dg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dg + bP
	*(*uint8)(unsafe.Add(a, uint32(ai)+20)) = uint8(bP)
	m.G0 = O + 16
	bQ = ah
	goto al
aq:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2547(m, cU, c+8)
	a = m.M
	b = m.StepsLeft
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(cV)
	goto h
ar:
	bv = C + 32
	goto as
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	c6 = *(*int32)(unsafe.Add(a, uint32(cP+172)))
	if c5 != c6 {
		goto e
	}
	goto au
av:
	P = bC
	goto aw
ax:
	if aj != 0 {
		goto aC
	}
	bF = 0
aD:
	bL = al
	bM = am
	as = aj + bF<<2 + ak<<3
	goto az
aC:
	bF = int32(1) << (uint(bB) % 32)
	goto aD
aA:
	df = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = df - bN
	bO = P | bN
	goto aB
n:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b9
	goto h
am:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if au == 4 {
		goto aE
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Q != 0 {
		goto aF
	}
	r = 1
aG:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = r << 2
	m.StepsLeft = b - 1
	n = Fn1064(m, au, bY)
	a = m.M
	b = m.StepsLeft
	bZ = base.B2i32(uint32(r) <= uint32(ay))
	b0 = 0
	if bZ|base.B2i32(n == b0) == b0 {
		goto aH
	}
	if n != 0 {
		o = n
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	R = Fn3834(m, du, 2, bY, au)
	a = m.M
	b = m.StepsLeft
	b5 = 0
	if bZ|base.B2i32(R == b5) == b5 {
		goto aI
	}
	if R != 0 {
		o = R
		goto b
	}
o:
	aA = 0
p:
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b8 = dx
	goto an
c:
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b6 = dv << 2
	if b6 != 0 {
		goto aJ
	}
aK:
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	aA = b7
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	aA = 1
	goto p
aE:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != 0 {
		goto aL
	}
	aw = 0
	m.StepsLeft = b - 1
	bV = Fn3834(m, i, aw, 4, aw)
	a = m.M
	b = m.StepsLeft
	if bV == aw {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1132(m, f, 4)
	a = m.M
	b = m.StepsLeft
	s = bV
	goto c
aL:
	dk = 48
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	dm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(4))))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(dn) < uint32(bR) {
		s = D
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	do = *(*int32)(unsafe.Add(a, uint32(bS)+968))
	if do != 0 {
		s = D
		goto c
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bU == -1 {
		goto aM
	}
	av = bU
aN:
	if uint32(bT) < uint32(av) {
		s = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn3485(m, bS+832, i, 5, bT, av)
	a = m.M
	b = m.StepsLeft
	s = D
	goto c
aM:
	av = bR
	goto aN
aF:
	if 268435455 < uint32(Q) {
		goto o
	}
	ax = 1
	bW = 3
	bX = Q << (uint(bW) % 32)
	r = Q<<(uint(ax)%32) | base.B2i32(uint32(bW) < uint32(ax<<(uint(0-base.I32_clz(bX-ax))%32)-bX))
	goto aG
aH:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	dp = 48
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	dr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((r-ay)<<2)))
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(ds) < uint32(b1) {
		o = n
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(b2)+968))
	if dt != 0 {
		o = n
		goto b
	}
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if b4 == -1 {
		goto aO
	}
	az = b4
aP:
	if uint32(b3) < uint32(az) {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, b2+832, j, 5, b3, az)
	a = m.M
	b = m.StepsLeft
	o = n
	goto b
aO:
	az = b1
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn1132(m, f, (r-ay)<<2)
	a = m.M
	b = m.StepsLeft
	o = R
	goto b
aJ:
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, s, dw, b6)
	goto aK
x:
	aB = ce
	goto y
z:
	cg = cf << (uint(cd) % 32)
	goto A
B:
	ci = 1
	dK = base.I32_div_u_s(ch|2, int32(3))
	aC = ci << (uint(0-base.I32_clz(dK-ci)) % 32)
	goto C
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aX, f, aY, W, aZ, j, X, Y, Z, p, q, a0, a1, r, B int32
	var aa, ab, a2, a3, a4, C, a5, k, ac, ad, a6, a7, ae, af, l, D int32
	var a8, ag, a9, ba, bb, bc, bd, i, ah, be, ai, bf, s, bg, bh, t int32
	var E, F, G, bi, bj, H, bk, bl, d, bm, aj, bn, bo, u, bp, ak int32
	var al, bq, am, an, br, ao, bs, bt, bu, bv, bw, ap, bx, aq, ar, I int32
	var n, e, as, at, au, by, av, aw, bz, ax, v, bA, ay, bB, az, aA int32
	var bC, w, bD, h, bE, bF, x, aB, bG, aC, aD, bH, bI, bJ, bK, bL int32
	var bM, bN, aE, aF, bO, bP, bQ, aG, bR, bS, y, bT, bU, z, J, K int32
	var L, bV, bW, N, bX, bY, O, aH, aI, aJ, aK, P, aL, aM, bZ, aN int32
	var A, b0, aO, b1, b2, aP, aQ, Q, b3, aR, R, b4, S, b5, T, aS int32
	var aT, aU, g, b6, b7, b8, U, aV, b9, aW, c int32
	var ca, V, cb, cc int64
	o = 0
	aX = m.G0
	f = aX - 48
	m.G0 = f
	if base.B2i32(uint32((l2-56)&255) < 16)|base.B2i32(uint32(l2-73) < 6)|base.B2i32(l2 == 17) == o {
		goto s
	}
	aZ = m.G0
	j = aZ - 32
	m.G0 = j
	X = l0 + 624
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Z = Y << 5
	p = X + Z
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((q-17)&255) <= 1 {
		goto t
	}
	m.StepsLeft = b - 1
	a7 = Fn3364(m, q&255)
	a = m.M
	b = m.StepsLeft
	ae = q
	af = Z
	l = a7
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0+af+628)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	if a9&1 == 0 {
		goto v
	}
w:
	if l == 536871040 {
		goto x
	}
	if l != 536870925 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8432773
	m.StepsLeft = b - 1
	bb = Fn2688(m, l0, D, 171, j)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto d
	}
	i = 536870925
e:
	m.G0 = j + 32
	if i == 0 {
		c = o
		goto a
	}
	ah = l0 + 628
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ca = *(*int64)(unsafe.Add(a, uint32(ah+be<<5)))
	if i == 536870925 {
		goto y
	}
z:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(bg) <= 23 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = (0-E)&7 + E
	G = F + 24
	bi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(bi) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	if F != 0 {
		d = F
		goto k
	}
j:
	m.StepsLeft = b - 1
	bj = Fn2611(m, s, 24)
	a = m.M
	b = m.StepsLeft
	H = bj
B:
	if H != 0 {
		d = H
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+73)) = uint8(bl)
	c = o
a:
	m.G0 = f + 48
	m.StepsLeft = b
	return c
s:
	if uint32(l2) <= 125 {
		goto C
	}
	W = 8573029
D:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, f+16, 1)
	a = m.M
	b = m.StepsLeft
	c = o
	goto a
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[17])))
	W = aY
	goto D
E:
	m.StepsLeft = b - 1
	Fn10874(m, B, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if r&-268435456 == 268435456 {
		goto F
	}
	C = r & -268238848
	if C != 537001984 {
		goto G
	}
	k = 2
b:
	if k != a1-a0 {
		goto H
	}
	ac = q
I:
	ad = Y << 5
	a6 = *(*int32)(unsafe.Add(a, uint32(X+ad)+16))
	ae = ac
	af = ad
	l = a6
	goto u
F:
	B = r & 268435455
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+276))
	if uint32(ab) <= uint32(B) {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+272))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+B<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	k = a4
	goto b
J:
	k = 3
	goto b
G:
	if C == 536936448 {
		k = 1
		goto b
	}
	if C != 536870912 {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r&65535*12)+uint32(_consts[18])))
	k = a5
	goto b
H:
	ac = 126
	goto I
d:
	i = 0
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8482065
	m.StepsLeft = b - 1
	bd = Fn2688(m, l0, D, 171, j+16)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		i = 536871040
		goto e
	}
	goto d
i:
	m.StepsLeft = b - 1
	bc = Fn2679(m, l0, l, D, l4, ae&255)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto d
	}
	i = l
	goto e
v:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+33)))
	if ba&64 == 0 {
		goto i
	}
	goto w
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)+168))
	*(*int32)(unsafe.Add(a, uint32(ai)+168)) = bf + 1
	goto z
k:
	bm = 1030
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bm)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ca
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bo = bn & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bo)
	u = l0 + 948
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = *(*int64)(unsafe.Add(a, uint32(ah+bp<<5)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ak != 0 {
		goto K
	}
	an = f + 47
	m.StepsLeft = b - 1
	br = Fn3324(m, u, an, 1)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto c
	}
	ao = an
L:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bs == 110 {
		goto M
	}
	O = base.I32_wrap_i64(V)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aI = 1
	aJ = aH + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aK - aI) & 3
	P = 0
	if base.B2i32(l3 == P)|base.B2i32(l5 == P) == P {
		goto N
	}
	if l5 == 0 {
		goto l
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	aR = b3
O:
	switch aR&65535 - 1094 {
	case 0:
		goto P
	case 1:
		goto l
	default:
	}
Q:
	S = 0
	m.StepsLeft = b - 1
	b5 = Fn2649(m, l0, S, l4, 1, S, S)
	a = m.M
	b = m.StepsLeft
	T = b5
R:
	if T == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = T
	U = d
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = V
	aV = 0
	m.StepsLeft = b - 1
	b9 = Fn2682(m, l0, i, l1, f+8, aV)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto T
	}
	aW = aV
U:
	c = aW
	goto a
A:
	m.StepsLeft = b - 1
	bh = Fn2612(m, s, 24)
	a = m.M
	b = m.StepsLeft
	H = bh
	goto B
c:
	c = 0
	goto a
K:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak - al
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	am = (bq + al) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = am
	ao = l0 + am<<5 + 624
	goto L
n:
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	b6 = 1148
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b8 = b7 & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = cb | cc<<32
	U = g
	goto m
M:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bt != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bv = Fn3324(m, u, f+47, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bw + ap
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = (bx - ap) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	ar = aq
W:
	I = *(*int32)(unsafe.Add(a, uint32(l0+(ar<<5+32)&96+628)))
	n = 0
	m.StepsLeft = b - 1
	e = Fn2650(m, l0, base.B2i32(l5 != n), l4, 1, n, n)
	a = m.M
	b = m.StepsLeft
	if e == n {
		c = n
		goto a
	}
	as = 0
	if base.B2i32(l3 == as)|base.B2i32(l5 == as) != 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if at != 0 {
		goto X
	}
	aw = f + 47
	m.StepsLeft = b - 1
	bz = Fn3324(m, u, aw, 1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto c
	}
	ax = aw
Y:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if base.B2i32(v == 65)|base.B2i32(v == 94) == 0 {
		goto Z
	}
aa:
	if v != 94 {
		goto ab
	}
	if 4 <= uint32(l1) {
		goto ac
	}
	bC = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bC)
	w = 0
	bD = m.G0
	h = bD - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(w)
	m.StepsLeft = b - 1
	bE = Fn2739(m, l0, h+4, 235, h+12)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if 3 <= uint32(bF) {
		goto ad
	}
	m.G0 = h + 16
	if bE == 0 {
		c = w
		goto a
	}
	x = 0
	m.StepsLeft = b - 1
	aB = Fn2649(m, l0, x, l4, 1, x, x)
	a = m.M
	b = m.StepsLeft
	if aB == x {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = aB
o:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aC != 1099 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bJ != 0 {
		goto f
	}
p:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bL = bK | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bL)
f:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bM != 1030 {
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bN&1 != 0 {
		goto g
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aE != 1099 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bQ != 0 {
		goto h
	}
q:
	aG = 1
ag:
	if aG == 0 {
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bS = bR | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bS)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bT) <= 23 {
		goto ah
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = (0-J)&7 + J
	L = K + 24
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bV) < uint32(L))|base.B2i32(uint32(L) < uint32(J)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	if K != 0 {
		g = K
		goto n
	}
r:
	m.StepsLeft = b - 1
	bW = Fn2611(m, y, 24)
	a = m.M
	b = m.StepsLeft
	N = bW
ai:
	if N != 0 {
		g = N
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+73)) = uint8(bY)
	c = 0
	goto a
V:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ar = bu
	goto W
X:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = at - au
	by = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	av = (by + au) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = av
	ax = l0 + av<<5 + 624
	goto Y
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bA + ay
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bB - ay) & 3
	goto aa
aj:
	bG = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bG)
	goto o
ab:
	if v != 65 {
		goto aj
	}
	az = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, I, 233, az)
	a = m.M
	b = m.StepsLeft
	c = az
	goto a
ac:
	aA = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, I, 234, aA)
	a = m.M
	b = m.StepsLeft
	c = aA
	goto a
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if aC != 1047 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+69)))
	if bH&24 != 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	if bI == 0 {
		goto p
	}
	goto f
h:
	aG = 0
	goto ag
af:
	if aE != 1047 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+69)))
	if bO&24 != 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aF)+60))
	if bP == 0 {
		goto q
	}
	goto h
ah:
	m.StepsLeft = b - 1
	bU = Fn2612(m, y, 24)
	a = m.M
	b = m.StepsLeft
	N = bU
	goto ai
l:
	if l1 == 5 {
		goto ak
	}
	aT = 6
	if l1&aT != aT {
		U = d
		goto m
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, O, 153, aU)
	a = m.M
	b = m.StepsLeft
	c = aU
	goto a
N:
	if aJ != 0 {
		goto al
	}
	aM = f + 47
	m.StepsLeft = b - 1
	bZ = Fn3324(m, u, aM, 1)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto c
	}
	aN = aM
am:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if base.B2i32(A == 65)|base.B2i32(A == 94) == 0 {
		goto an
	}
ao:
	if A == 94 {
		goto ap
	}
	if A == 65 {
		goto aq
	}
	Q = 1095
ar:
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(Q)
	aR = Q
	goto O
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aH
	aL = aK & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aL
	aN = l0 + aL<<5 + 624
	goto am
an:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b0 + aO
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b1 - aO) & 3
	goto ao
ap:
	b2 = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(b2)
	aP = 6
	if l1&aP != aP {
		goto Q
	}
	aQ = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, O, 332, aQ)
	a = m.M
	b = m.StepsLeft
	c = aQ
	goto a
aq:
	Q = 1094
	goto ar
P:
	R = 0
	m.StepsLeft = b - 1
	b4 = Fn2650(m, l0, R, l4, 1, R, R)
	a = m.M
	b = m.StepsLeft
	T = b4
	goto R
S:
	c = 0
	goto a
ak:
	aS = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, O, 152, aS)
	a = m.M
	b = m.StepsLeft
	c = aS
	goto a
T:
	aW = U
	goto U
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	e := m.M
	var fP, aE, b9, ca, O, P, ba, Q, cb, fQ, cc, b, q, u, al, bb int32
	var cd, ce, cf, am, aF, cg, bc, bd, ch, ci, cj, ck, cl, cm, be, cn int32
	var bf, co, cp, cq, cr, R, E, an, F, aG, Y, cs, y, ct, aH, cu int32
	var cv, k, Z, cw, cx, cy, cz, bg, cA, cB, cC, cD, bh, cE, aI, cF int32
	var bi, cG, cH, cI, cJ, cK, bj, fR, aJ, fS, fT, fU, fV, fW, cL, cM int32
	var cN, cO, cP, d, r, v, ao, bk, cQ, cR, cS, ap, aK, cT, bl, bm int32
	var cU, cV, cW, cX, cY, cZ, bn, c0, bo, c1, c2, c3, c4, S, G, aq int32
	var H, aL, aa, c5, z, c6, aM, c7, c8, l, ab, c9, da, db, dc, bp int32
	var dd, de, df, dg, bq, dh, aN, di, br, dj, dk, dl, dm, dn, bs, fX int32
	var aO, fY, fZ, f0, do, dp, dq, f1, aP, aQ, dr, ac, ds, f2, A, f3 int32
	var dt, j, ar, bt, du, bu, B, f4, f5, as, aR, aS, dv, bv, f6, ad int32
	var dw, dx, bw, f7, dy, f8, bx, dz, f9, dA, by, ga, dB, dC, dD, dE int32
	var bz, gb, dF, gc, dG, dH, dI, T, gd, dJ, ge, gf, a, s, w, at int32
	var bA, dK, dL, dM, au, aT, dN, bB, bC, dO, dP, dQ, dR, dS, dT, bD int32
	var dU, bE, dV, dW, dX, dY, U, I, av, J, aU, ae, dZ, C, d0, aV int32
	var d1, d2, n, af, d3, d4, d5, d6, bF, d7, d8, d9, ea, bG, eb, aW int32
	var ec, bH, ed, ee, ef, eg, eh, bI, gg, gh, gi, c, t, x, aw, bJ int32
	var ei, ej, ek, ax, aX, el, bK, bL, em, en, eo, ep, eq, er, bM, es int32
	var bN, et, eu, ev, ew, V, K, ay, L, aY, ag, ex, D, ey, aZ, ez int32
	var eA, o, ah, eB, eC, eD, eE, bO, eF, eG, eH, eI, bP, eJ, a0, eK int32
	var bQ, eL, eM, eN, eO, eP, bR, az, a1, gj, gk, gl, a2, gm, gn, gp int32
	var N, eQ, gq, eR, eS, eT, gr, aA, a3, a4, eU, bS, gs, ai, eV, eW int32
	var bT, gt, eX, gu, bU, eY, gv, eZ, bV, gw, e0, e1, e2, e3, bW, gx int32
	var e4, gy, e5, e6, e7, W, gz, e8, gA, e9, gB, gC, a5, gD, aB, a6 int32
	var a7, fa, bX, gE, aj, fb, fc, bY, gF, fd, gG, bZ, fe, gH, ff, b0 int32
	var gI, fg, fh, fi, fj, b1, gJ, fk, gK, fl, fm, fn, X, gL, fo, gM int32
	var gN, gO, fp, fq, fr, fs, ft, gP, fu, gQ, b2, gR, gS, gT, gU, gV int32
	var gW, b3, f, gX, gY, gZ, g0, g1, g2, g3, fv, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, fw, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, fx, hN, hO, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, fy, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, fz, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, fA, iL, fB, iM, iN, iO, i, p, fC int32
	var iP, b4, fD, b5, iQ, iR, fE, fF, g, b6, fG, aC, iS, iT, b7, iU int32
	var fH, fI, iV, iW, iX, iY, iZ, fJ, i0, a8, aD, i1, i2, b8, i3, fK int32
	var ak, fL, i4, i5, i6, fM, i7, i8, i9, fN, ja, jb, a9 int32
	var fO int64
	fP = m.G0
	aE = fP - 16
	m.G0 = aE
	b9 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	ca = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(ca) <= uint32(b9) {
		ac = l3
		goto p
	}
	O = l3
	P = b9
	ba = ca
R:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	Q = int32(*(*uint16)(unsafe.Add(e, uint32(P))))
	if uint32(Q) <= 127 {
		goto S
	}
	if uint32(ba) <= uint32(P) {
		ac = O
		goto p
	}
	if Q&64512 != 55296 {
		goto r
	}
	cN = P + 2
	if uint32(ba) <= uint32(cN) {
		goto r
	}
	cO = int32(*(*uint16)(unsafe.Add(e, uint32(cN))))
	if cO&64512 != 56320 {
		goto r
	}
	cP = 10
	d = Q<<(uint(cP)%32) + cO - 56613888
	if base.B2i32(uint32(d-70475) < 3)|base.B2i32(uint32(d-70471) < 2)|(base.B2i32(uint32(d-70459) < uint32(cP))|base.B2i32(uint32(d-70453) < 5)) != 0 {
		goto d
	}
	r = d & -2
	if base.B2i32(r == 70450)|base.B2i32(uint32(d-70442) < 7)|(base.B2i32(uint32(d-70419) < 22)|base.B2i32(uint32(d-70415) < 2))|base.B2i32(uint32(d-70405) < 8) != 0 {
		goto d
	}
	v = d & -4
	ao = 10
	bk = 4
	cQ = 18
	cR = 23
	cS = 22
	if base.B2i32(v == 70400)|base.B2i32(uint32(d-70384) < uint32(ao))|(base.B2i32(uint32(d-70320) < 59)|base.B2i32(uint32(d-70303) < uint32(ao)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < uint32(bk))|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < 7)))|(base.B2i32(uint32(d-70206) < uint32(bk))|base.B2i32(uint32(d-70163) < 37)|(base.B2i32(d == 70108)|base.B2i32(uint32(d-70144) < uint32(cQ)))|(base.B2i32(uint32(d-70094) < 13)|base.B2i32(uint32(d-70089) < uint32(bk))|(base.B2i32(d == 70006)|base.B2i32(uint32(d-70016) < 69))))|(base.B2i32(v == 69956)|base.B2i32(uint32(d-69968) < 36)|(base.B2i32(uint32(d-69942) < uint32(ao))|base.B2i32(uint32(d-69888) < 53))|(base.B2i32(uint32(d-69872) < uint32(ao))|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69826)|base.B2i32(uint32(d-69759) < 60)))|(base.B2i32(uint32(d-69734) < 16)|base.B2i32(uint32(d-69632) < 71)|(base.B2i32(uint32(d-69600) < uint32(cR))|base.B2i32(uint32(d-69552) < 21))|(base.B2i32(uint32(d-69488) < uint32(cS))|base.B2i32(uint32(d-69424) < 33)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69370) < 35)))))|(base.B2i32(r == 69296)|base.B2i32(uint32(d-69314) < 6)|(base.B2i32(uint32(d-69291) < 2)|base.B2i32(uint32(d-69248) < 42))|(base.B2i32(uint32(d-68975) < uint32(cR))|base.B2i32(uint32(d-68969) < 5)|(base.B2i32(uint32(d-68928) < 38)|base.B2i32(uint32(d-68912) < uint32(ao))))|(base.B2i32(uint32(d-68864) < 40)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < uint32(cQ)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < uint32(cS))|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < 30))))) != 0 {
		goto d
	}
	ap = d & -8
	aK = 29
	cT = 3
	bl = 2
	bm = 26
	cU = 22
	cV = 19
	cW = 23
	cX = 6
	cY = 52
	cZ = 7
	bn = 15
	c0 = 11
	bo = 36
	c1 = 30
	if base.B2i32(ap == 68288)|base.B2i32(uint32(d-68224) < uint32(aK))|(base.B2i32(d == 68159)|base.B2i32(uint32(d-68192) < uint32(aK)))|(base.B2i32(uint32(d-68152) < uint32(cT))|base.B2i32(uint32(d-68121) < uint32(aK))|(base.B2i32(uint32(d-68117) < uint32(cT))|base.B2i32(uint32(d-68108) < 8)))|(base.B2i32(v == 68096)|base.B2i32(uint32(d-68101) < uint32(bl))|(base.B2i32(r == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(bm))|base.B2i32(uint32(d-67872) < uint32(bm))|(base.B2i32(r == 67828)|base.B2i32(uint32(d-67840) < uint32(cU)))))|(base.B2i32(uint32(d-67808) < uint32(cV))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(cW))|base.B2i32(uint32(d-67647) < uint32(cW)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(bl))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44)))|(base.B2i32(uint32(d-67584) < uint32(cX))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(cX)))|(base.B2i32(ap == 67424)|base.B2i32(uint32(d-67392) < uint32(cU))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(cY))))))|(base.B2i32(uint32(d-67003) < uint32(bl))|base.B2i32(uint32(d-66995) < uint32(cZ))|(base.B2i32(uint32(d-66979) < uint32(bn))|base.B2i32(uint32(d-66967) < uint32(c0)))|(base.B2i32(r == 66964)|base.B2i32(uint32(d-66956) < uint32(cZ))|(base.B2i32(uint32(d-66940) < uint32(bn))|base.B2i32(uint32(d-66928) < uint32(c0))))|(base.B2i32(uint32(d-66864) < uint32(cY))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(bo))|base.B2i32(uint32(d-66736) < uint32(bo)))|(base.B2i32(uint32(d-66720) < 10)|base.B2i32(uint32(d-66560) < 158)|(base.B2i32(ap == 66504)|base.B2i32(uint32(d-66513) < 5))))|(base.B2i32(uint32(d-66464) < uint32(bo))|base.B2i32(uint32(d-66432) < uint32(c1))|(base.B2i32(uint32(d-66384) < 43)|base.B2i32(uint32(d-66349) < uint32(c1)))|(base.B2i32(d&-32 == 66304)|base.B2i32(d == 66272)|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < uint32(aK))))|(base.B2i32(d == 66045)|base.B2i32(uint32(d-65856) < 53)|(base.B2i32(uint32(d-65664) < 123)|base.B2i32(uint32(d-65616) < 14))|(base.B2i32(r == 65596)|base.B2i32(uint32(d-65599) < uint32(bn))|(base.B2i32(uint32(d-65576) < uint32(cV))|base.B2i32(uint32(d-65536) < 12))))))|base.B2i32(uint32(d-65549) < uint32(bm)) != 0 {
		goto d
	}
	switch d - 70480 {
	case 0, 7:
		goto h
	default:
	}
	if uint32(d-70528) < 10 {
		goto d
	}
	c2 = d - 70493
	if base.B2i32(uint32(c2) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(c2))%64)))&1) != 0 {
		goto h
	}
	if base.B2i32(uint32(d-70544) < 38)|base.B2i32(uint32(d-70583) < 10) != 0 {
		goto d
	}
	switch d - 70594 {
	case 0, 3:
		goto h
	default:
	}
	c3 = 50
	c4 = 55
	S = 8
	G = 25
	aq = 31
	H = 7
	aL = 5
	aa = 4
	c5 = 65
	z = 2
	c6 = 3
	aM = 6
	c7 = 23
	c8 = 46
	l = 10
	ab = 9
	c9 = 17
	da = 57
	db = 75
	dc = 45
	bp = 30
	dd = 22
	de = 44
	df = 74
	if base.B2i32(uint32(d-121403) < uint32(c3))|base.B2i32(uint32(d-121344) < uint32(c4))|(base.B2i32(uint32(d-120782) < uint32(c3))|base.B2i32(uint32(d-120772) < uint32(S)))|(base.B2i32(uint32(d-120746) < uint32(G))|base.B2i32(uint32(d-120714) < uint32(aq))|(base.B2i32(uint32(d-120688) < uint32(G))|base.B2i32(uint32(d-120656) < uint32(aq))))|(base.B2i32(uint32(d-120630) < uint32(G))|base.B2i32(uint32(d-120598) < uint32(aq))|(base.B2i32(uint32(d-120572) < uint32(G))|base.B2i32(uint32(d-120540) < uint32(aq)))|(base.B2i32(uint32(d-120514) < uint32(G))|base.B2i32(uint32(d-120488) < uint32(G))|(base.B2i32(uint32(d-120146) < 340)|base.B2i32(uint32(d-120138) < uint32(H)))))|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120128) < uint32(aL))|(base.B2i32(uint32(d-120123) < uint32(aa))|base.B2i32(uint32(d-120094) < 28))|(base.B2i32(uint32(d-120086) < uint32(H))|base.B2i32(uint32(d-120077) < uint32(S))|(base.B2i32(uint32(d-120071) < uint32(aa))|base.B2i32(uint32(d-120005) < uint32(c5))))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119997) < uint32(H))|(base.B2i32(uint32(d-119982) < 12)|base.B2i32(uint32(d-119977) < uint32(aa)))|(base.B2i32(d == 119970)|base.B2i32(uint32(d-119973) < uint32(z))|(base.B2i32(r == 119966)|base.B2i32(uint32(d-119894) < 71)))))|(base.B2i32(uint32(d-119808) < 85)|base.B2i32(uint32(d-119362) < uint32(c6))|(base.B2i32(uint32(d-119210) < uint32(aa))|base.B2i32(uint32(d-119173) < uint32(H)))|(base.B2i32(uint32(d-119163) < uint32(S))|base.B2i32(uint32(d-119149) < uint32(aM))|(base.B2i32(uint32(d-119141) < uint32(aL))|base.B2i32(uint32(d-118576) < uint32(c7))))|(base.B2i32(uint32(d-118528) < uint32(c8))|base.B2i32(uint32(d-118000) < uint32(l))|(base.B2i32(uint32(d-113821) < uint32(z))|base.B2i32(uint32(d-113808) < uint32(l)))|(base.B2i32(uint32(d-113792) < uint32(ab))|base.B2i32(uint32(d-113776) < 13)|(base.B2i32(uint32(d-113664) < 107)|base.B2i32(uint32(d-110960) < 396))))|(base.B2i32(v == 110948)|base.B2i32(d == 110933)|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110928) < uint32(c6)))|(base.B2i32(uint32(d-110592) < 291)|base.B2i32(uint32(d-110589) < uint32(z))|(base.B2i32(v == 110576)|base.B2i32(uint32(d-110581) < uint32(H))))|(base.B2i32(uint32(d-101760) < 115)|base.B2i32(uint32(d-101631) < 32)|(base.B2i32(uint32(d-94208) < 7382)|base.B2i32(uint32(d-94192) < uint32(H)))|(base.B2i32(r == 94176)|base.B2i32(uint32(d-94179) < uint32(z))|(base.B2i32(uint32(d-94095) < uint32(c9))|base.B2i32(uint32(d-94031) < uint32(da)))))))|(base.B2i32(uint32(d-93952) < uint32(db))|base.B2i32(uint32(d-93883) < uint32(G))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93856) < uint32(G)))|(base.B2i32(uint32(d-93552) < uint32(l))|base.B2i32(uint32(d-93504) < uint32(dc))|(base.B2i32(uint32(d-93053) < 19)|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(v == 92992)|base.B2i32(uint32(d-93008) < uint32(l))|(base.B2i32(uint32(d-92928) < uint32(c4))|base.B2i32(uint32(d-92912) < uint32(aL)))|(base.B2i32(uint32(d-92880) < uint32(bp))|base.B2i32(uint32(d-92864) < uint32(l))|(base.B2i32(uint32(d-92784) < 79)|base.B2i32(uint32(d-92768) < uint32(l)))))|(base.B2i32(uint32(d-92736) < uint32(aq))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < 58)|base.B2i32(uint32(d-82944) < 583))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78912) < uint32(dd))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97)))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922))|(base.B2i32(uint32(d-73552) < 11)|base.B2i32(uint32(d-73534) < uint32(aL))|(base.B2i32(uint32(d-73490) < 41)|base.B2i32(uint32(d-73472) < uint32(c9))))))|(base.B2i32(uint32(d-73440) < uint32(c7))|base.B2i32(uint32(d-73184) < uint32(l))|(base.B2i32(uint32(d-73136) < uint32(de))|base.B2i32(uint32(d-73120) < uint32(l)))|(base.B2i32(r == 73104)|base.B2i32(uint32(d-73107) < uint32(aM))|(base.B2i32(uint32(d-73066) < 37)|base.B2i32(uint32(d-73063) < uint32(z))))|(base.B2i32(uint32(d-73056) < uint32(aM))|base.B2i32(uint32(d-73040) < uint32(l))|(base.B2i32(r == 73020)|base.B2i32(uint32(d-73023) < uint32(ab)))|(base.B2i32(d == 73018)|base.B2i32(uint32(d-72971) < uint32(de))|(base.B2i32(r == 72968)|base.B2i32(uint32(d-72960) < uint32(H)))))|(base.B2i32(uint32(d-72873) < 14)|base.B2i32(uint32(d-72850) < uint32(dd))|(base.B2i32(uint32(d-72818) < uint32(bp))|base.B2i32(uint32(d-72784) < uint32(l)))|(base.B2i32(uint32(d-72760) < uint32(ab))|base.B2i32(uint32(d-72714) < uint32(dc))|(base.B2i32(uint32(d-72704) < uint32(ab))|base.B2i32(uint32(d-72688) < uint32(l))))|(base.B2i32(ap == 72544)|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|(base.B2i32(d == 72263)|base.B2i32(uint32(d-72272) < uint32(df))|(base.B2i32(uint32(d-72192) < 63)|base.B2i32(uint32(d-72163) < uint32(z))))))))|(base.B2i32(uint32(d-72154) < uint32(S))|base.B2i32(uint32(d-72106) < uint32(c8))|(base.B2i32(ap == 72096)|base.B2i32(uint32(d-72016) < uint32(l)))|(base.B2i32(uint32(d-71995) < uint32(ab))|base.B2i32(uint32(d-71991) < uint32(z))|(base.B2i32(uint32(d-71960) < uint32(bp))|base.B2i32(uint32(d-71957) < uint32(z))))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71948) < uint32(S))|(base.B2i32(uint32(d-71935) < uint32(S))|base.B2i32(uint32(d-71840) < uint32(df)))|(base.B2i32(uint32(d-71680) < 59)|base.B2i32(uint32(d-71488) < uint32(H))|(base.B2i32(uint32(d-71472) < uint32(l))|base.B2i32(uint32(d-71453) < 15))))|(base.B2i32(uint32(d-71424) < 27)|base.B2i32(uint32(d-71376) < 20)|(base.B2i32(uint32(d-71360) < uint32(l))|base.B2i32(uint32(d-71296) < uint32(da)))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71248) < uint32(l))|(base.B2i32(uint32(d-71168) < uint32(c5))|base.B2i32(uint32(d-71128) < uint32(aM))))|(base.B2i32(uint32(d-71096) < uint32(ab))|base.B2i32(uint32(d-71040) < 54)|(base.B2i32(d == 70855)|base.B2i32(uint32(d-70864) < uint32(l)))|(base.B2i32(uint32(d-70784) < 70)|base.B2i32(uint32(d-70750) < uint32(aa))|(base.B2i32(uint32(d-70736) < uint32(l))|base.B2i32(uint32(d-70656) < uint32(db))))))|(base.B2i32(uint32(d-70625) < uint32(z))|base.B2i32(uint32(d-70599) < uint32(aa))|base.B2i32(uint32(d-70604) < uint32(S)))) != 0 {
		goto d
	}
	dg = d - 121461
	if base.B2i32(dg == 0)|base.B2i32(dg == 15) != 0 {
		goto h
	}
	bq = 2
	dh = 10
	aN = 7
	di = 15
	br = 31
	dj = 5
	if base.B2i32(uint32(d-126497) < uint32(bq))|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(v == 126464)|base.B2i32(uint32(d-125264) < uint32(dh)))|(base.B2i32(uint32(d-125184) < 76)|base.B2i32(uint32(d-125136) < uint32(aN))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < uint32(di))))|(base.B2i32(v == 124904)|base.B2i32(uint32(d-124909) < uint32(bq))|(base.B2i32(r == 124670)|base.B2i32(uint32(d-124896) < uint32(aN)))|(base.B2i32(uint32(d-124640) < 22)|base.B2i32(uint32(d-124608) < uint32(br))|(base.B2i32(uint32(d-124368) < 43)|base.B2i32(uint32(d-124112) < 42))))|(base.B2i32(uint32(d-123584) < 58)|base.B2i32(uint32(d-123536) < uint32(br))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123200) < uint32(dh)))|(base.B2i32(uint32(d-123184) < 14)|base.B2i32(uint32(d-123136) < 45)|(base.B2i32(d == 123023)|base.B2i32(uint32(d-122928) < 62)))|(base.B2i32(uint32(d-122918) < uint32(dj))|base.B2i32(uint32(d-122915) < uint32(bq))|(base.B2i32(uint32(d-122907) < uint32(aN))|base.B2i32(uint32(d-122888) < 17))|(base.B2i32(uint32(d-122880) < uint32(aN))|base.B2i32(uint32(d-122661) < 6)|(base.B2i32(uint32(d-122624) < uint32(br))|base.B2i32(uint32(d-121499) < uint32(dj))))))|base.B2i32(uint32(d-121505) < uint32(di)) != 0 {
		goto d
	}
	switch d - 126500 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(v == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto d
	}
	dk = d - 126521
	if base.B2i32(uint32(dk) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(dk))%64)))&1) != 0 {
		goto h
	}
	dl = 10
	dm = 17
	dn = 4
	if base.B2i32(uint32(d-201552) < 8490)|base.B2i32(uint32(d-196608) < 4939)|(base.B2i32(uint32(d-194560) < 542)|base.B2i32(uint32(d-191472) < 622))|(base.B2i32(uint32(d-183984) < 7473)|base.B2i32(uint32(d-178208) < 5774)|(base.B2i32(uint32(d-173824) < 4382)|base.B2i32(uint32(d-131072) < 42720)))|(base.B2i32(uint32(d-130032) < uint32(dl))|base.B2i32(uint32(d-126635) < uint32(dm))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3))|(base.B2i32(uint32(d-126603) < uint32(dm))|base.B2i32(uint32(d-126592) < uint32(dl))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(dn)))))|(base.B2i32(v == 126580)|base.B2i32(uint32(d-126572) < 7)|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(dn)))) != 0 {
		goto d
	}
	if uint32(d-126561) < 2 {
		goto h
	}
	bs = base.B2i32(uint32(d-917760) < 240)
w:
	if bs == 0 {
		ac = O
		goto p
	}
	fX = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	do = fX
	dp = 2
T:
	dq = do + dp<<1
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = dq
	aP = O
	aQ = dq
x:
	dr = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(aQ) < uint32(dr) {
		O = aP
		P = aQ
		ba = dr
		goto R
	}
	ac = aP
p:
	if ac == 1 {
		goto U
	}
	gW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	b3 = (gW - l2) >> 1
	if l4 != 0 {
		goto y
	}
	f = 0
	switch b3 - 2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	default:
		g = f
	}
a:
	b6 = g
ae:
	if b6 == 0 {
		goto y
	}
	fG = int32(*(*uint8)(unsafe.Add(e, uint32(b6)+4)))
	aC = l0 - 948
	iS = int32(*(*uint8)(unsafe.Add(e, uint32(aC)+764)))
	iT = iS | 2
	*(*uint8)(unsafe.Add(e, uint32(aC)+764)) = uint8(iT)
	b7 = 1
	iU = *(*int32)(unsafe.Add(e, uint32(aC)+752))
	fH = (iU + b7) & 3
	*(*int32)(unsafe.Add(e, uint32(aC)+752)) = fH
	fI = aC + fH<<5
	*(*uint8)(unsafe.Add(e, uint32(fI)+624)) = uint8(fG)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(fG)
	iV = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	iW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	iX = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int64)(unsafe.Add(e, uint32(fI)+628)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(iV+int32(uint32(iW-iX)>>(uint(b7)%32)))<<32
	a9 = b7
s:
	m.G0 = aE + 16
	m.StepsLeft = h
	return a9
t:
	f1 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	aP = 1
	aQ = f1
	goto x
S:
	cb = P + 2
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = cb
	fQ = int32(*(*uint8)(unsafe.Add(e, uint32(Q)+uint32(_consts[19]))))
	if fQ != 0 {
		goto af
	}
	if Q == 92 {
		goto ag
	}
	cM = P
ah:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = cM
	ac = O
	goto p
af:
	aP = O
	aQ = cb
	goto x
ag:
	m.StepsLeft = h - 1
	cc = Fn11133(m, l0+4, aE+12, 952, 188)
	e = m.M
	h = m.StepsLeft
	if cc != 0 {
		goto ai
	}
	fW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cL = fW
aj:
	cM = cL - 2
	goto ah
ai:
	b = *(*int32)(unsafe.Add(e, uint32(aE)+12))
	if 65536 <= uint32(b) {
		goto ak
	}
	if uint32(b) <= 127 {
		goto al
	}
	aJ = 6
	fS = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(b)>>(uint(aJ)%32)))+uint32(_consts[12]))))
	fT = int32(*(*uint8)(unsafe.Add(e, uint32(b&63|fS<<(uint(aJ)%32))+uint32(_consts[13]))))
	fU = int32(*(*uint8)(unsafe.Add(e, uint32(fT*aJ)+uint32(_consts[20]))))
	if fU&aJ != 0 {
		goto t
	}
z:
	fV = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cL = fV - cc<<1
	goto aj
ak:
	if base.B2i32(uint32(b-70475) < 3)|base.B2i32(uint32(b-70471) < 2)|(base.B2i32(uint32(b-70459) < 10)|base.B2i32(uint32(b-70453) < 5)) != 0 {
		goto e
	}
	q = b & -2
	if base.B2i32(q == 70450)|base.B2i32(uint32(b-70442) < 7)|(base.B2i32(uint32(b-70419) < 22)|base.B2i32(uint32(b-70415) < 2))|base.B2i32(uint32(b-70405) < 8) != 0 {
		goto e
	}
	u = b & -4
	al = 10
	bb = 4
	cd = 18
	ce = 23
	cf = 22
	if base.B2i32(u == 70400)|base.B2i32(uint32(b-70384) < uint32(al))|(base.B2i32(uint32(b-70320) < 59)|base.B2i32(uint32(b-70303) < uint32(al)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < uint32(bb))|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < 7)))|(base.B2i32(uint32(b-70206) < uint32(bb))|base.B2i32(uint32(b-70163) < 37)|(base.B2i32(b == 70108)|base.B2i32(uint32(b-70144) < uint32(cd)))|(base.B2i32(uint32(b-70094) < 13)|base.B2i32(uint32(b-70089) < uint32(bb))|(base.B2i32(b == 70006)|base.B2i32(uint32(b-70016) < 69))))|(base.B2i32(u == 69956)|base.B2i32(uint32(b-69968) < 36)|(base.B2i32(uint32(b-69942) < uint32(al))|base.B2i32(uint32(b-69888) < 53))|(base.B2i32(uint32(b-69872) < uint32(al))|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69826)|base.B2i32(uint32(b-69759) < 60)))|(base.B2i32(uint32(b-69734) < 16)|base.B2i32(uint32(b-69632) < 71)|(base.B2i32(uint32(b-69600) < uint32(ce))|base.B2i32(uint32(b-69552) < 21))|(base.B2i32(uint32(b-69488) < uint32(cf))|base.B2i32(uint32(b-69424) < 33)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69370) < 35)))))|(base.B2i32(q == 69296)|base.B2i32(uint32(b-69314) < 6)|(base.B2i32(uint32(b-69291) < 2)|base.B2i32(uint32(b-69248) < 42))|(base.B2i32(uint32(b-68975) < uint32(ce))|base.B2i32(uint32(b-68969) < 5)|(base.B2i32(uint32(b-68928) < 38)|base.B2i32(uint32(b-68912) < uint32(al))))|(base.B2i32(uint32(b-68864) < 40)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < uint32(cd)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < uint32(cf))|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < 30))))) != 0 {
		goto e
	}
	am = b & -8
	aF = 29
	cg = 3
	bc = 2
	bd = 26
	ch = 22
	ci = 19
	cj = 23
	ck = 6
	cl = 52
	cm = 7
	be = 15
	cn = 11
	bf = 36
	co = 30
	if base.B2i32(am == 68288)|base.B2i32(uint32(b-68224) < uint32(aF))|(base.B2i32(b == 68159)|base.B2i32(uint32(b-68192) < uint32(aF)))|(base.B2i32(uint32(b-68152) < uint32(cg))|base.B2i32(uint32(b-68121) < uint32(aF))|(base.B2i32(uint32(b-68117) < uint32(cg))|base.B2i32(uint32(b-68108) < 8)))|(base.B2i32(u == 68096)|base.B2i32(uint32(b-68101) < uint32(bc))|(base.B2i32(q == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(bd))|base.B2i32(uint32(b-67872) < uint32(bd))|(base.B2i32(q == 67828)|base.B2i32(uint32(b-67840) < uint32(ch)))))|(base.B2i32(uint32(b-67808) < uint32(ci))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(cj))|base.B2i32(uint32(b-67647) < uint32(cj)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(bc))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44)))|(base.B2i32(uint32(b-67584) < uint32(ck))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(ck)))|(base.B2i32(am == 67424)|base.B2i32(uint32(b-67392) < uint32(ch))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(cl))))))|(base.B2i32(uint32(b-67003) < uint32(bc))|base.B2i32(uint32(b-66995) < uint32(cm))|(base.B2i32(uint32(b-66979) < uint32(be))|base.B2i32(uint32(b-66967) < uint32(cn)))|(base.B2i32(q == 66964)|base.B2i32(uint32(b-66956) < uint32(cm))|(base.B2i32(uint32(b-66940) < uint32(be))|base.B2i32(uint32(b-66928) < uint32(cn))))|(base.B2i32(uint32(b-66864) < uint32(cl))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(bf))|base.B2i32(uint32(b-66736) < uint32(bf)))|(base.B2i32(uint32(b-66720) < 10)|base.B2i32(uint32(b-66560) < 158)|(base.B2i32(am == 66504)|base.B2i32(uint32(b-66513) < 5))))|(base.B2i32(uint32(b-66464) < uint32(bf))|base.B2i32(uint32(b-66432) < uint32(co))|(base.B2i32(uint32(b-66384) < 43)|base.B2i32(uint32(b-66349) < uint32(co)))|(base.B2i32(b&-32 == 66304)|base.B2i32(b == 66272)|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < uint32(aF))))|(base.B2i32(b == 66045)|base.B2i32(uint32(b-65856) < 53)|(base.B2i32(uint32(b-65664) < 123)|base.B2i32(uint32(b-65616) < 14))|(base.B2i32(q == 65596)|base.B2i32(uint32(b-65599) < uint32(be))|(base.B2i32(uint32(b-65576) < uint32(ci))|base.B2i32(uint32(b-65536) < 12))))))|base.B2i32(uint32(b-65549) < uint32(bd)) != 0 {
		goto e
	}
	switch b - 70480 {
	case 0, 7:
		goto i
	default:
	}
	if uint32(b-70528) < 10 {
		goto e
	}
	cp = b - 70493
	if base.B2i32(uint32(cp) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(cp))%64)))&1) != 0 {
		goto i
	}
	if base.B2i32(uint32(b-70544) < 38)|base.B2i32(uint32(b-70583) < 10) != 0 {
		goto e
	}
	switch b - 70594 {
	case 0, 3:
		goto i
	default:
	}
	cq = 50
	cr = 55
	R = 8
	E = 25
	an = 31
	F = 7
	aG = 5
	Y = 4
	cs = 65
	y = 2
	ct = 3
	aH = 6
	cu = 23
	cv = 46
	k = 10
	Z = 9
	cw = 17
	cx = 57
	cy = 75
	cz = 45
	bg = 30
	cA = 22
	cB = 44
	cC = 74
	if base.B2i32(uint32(b-121403) < uint32(cq))|base.B2i32(uint32(b-121344) < uint32(cr))|(base.B2i32(uint32(b-120782) < uint32(cq))|base.B2i32(uint32(b-120772) < uint32(R)))|(base.B2i32(uint32(b-120746) < uint32(E))|base.B2i32(uint32(b-120714) < uint32(an))|(base.B2i32(uint32(b-120688) < uint32(E))|base.B2i32(uint32(b-120656) < uint32(an))))|(base.B2i32(uint32(b-120630) < uint32(E))|base.B2i32(uint32(b-120598) < uint32(an))|(base.B2i32(uint32(b-120572) < uint32(E))|base.B2i32(uint32(b-120540) < uint32(an)))|(base.B2i32(uint32(b-120514) < uint32(E))|base.B2i32(uint32(b-120488) < uint32(E))|(base.B2i32(uint32(b-120146) < 340)|base.B2i32(uint32(b-120138) < uint32(F)))))|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120128) < uint32(aG))|(base.B2i32(uint32(b-120123) < uint32(Y))|base.B2i32(uint32(b-120094) < 28))|(base.B2i32(uint32(b-120086) < uint32(F))|base.B2i32(uint32(b-120077) < uint32(R))|(base.B2i32(uint32(b-120071) < uint32(Y))|base.B2i32(uint32(b-120005) < uint32(cs))))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119997) < uint32(F))|(base.B2i32(uint32(b-119982) < 12)|base.B2i32(uint32(b-119977) < uint32(Y)))|(base.B2i32(b == 119970)|base.B2i32(uint32(b-119973) < uint32(y))|(base.B2i32(q == 119966)|base.B2i32(uint32(b-119894) < 71)))))|(base.B2i32(uint32(b-119808) < 85)|base.B2i32(uint32(b-119362) < uint32(ct))|(base.B2i32(uint32(b-119210) < uint32(Y))|base.B2i32(uint32(b-119173) < uint32(F)))|(base.B2i32(uint32(b-119163) < uint32(R))|base.B2i32(uint32(b-119149) < uint32(aH))|(base.B2i32(uint32(b-119141) < uint32(aG))|base.B2i32(uint32(b-118576) < uint32(cu))))|(base.B2i32(uint32(b-118528) < uint32(cv))|base.B2i32(uint32(b-118000) < uint32(k))|(base.B2i32(uint32(b-113821) < uint32(y))|base.B2i32(uint32(b-113808) < uint32(k)))|(base.B2i32(uint32(b-113792) < uint32(Z))|base.B2i32(uint32(b-113776) < 13)|(base.B2i32(uint32(b-113664) < 107)|base.B2i32(uint32(b-110960) < 396))))|(base.B2i32(u == 110948)|base.B2i32(b == 110933)|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110928) < uint32(ct)))|(base.B2i32(uint32(b-110592) < 291)|base.B2i32(uint32(b-110589) < uint32(y))|(base.B2i32(u == 110576)|base.B2i32(uint32(b-110581) < uint32(F))))|(base.B2i32(uint32(b-101760) < 115)|base.B2i32(uint32(b-101631) < 32)|(base.B2i32(uint32(b-94208) < 7382)|base.B2i32(uint32(b-94192) < uint32(F)))|(base.B2i32(q == 94176)|base.B2i32(uint32(b-94179) < uint32(y))|(base.B2i32(uint32(b-94095) < uint32(cw))|base.B2i32(uint32(b-94031) < uint32(cx)))))))|(base.B2i32(uint32(b-93952) < uint32(cy))|base.B2i32(uint32(b-93883) < uint32(E))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93856) < uint32(E)))|(base.B2i32(uint32(b-93552) < uint32(k))|base.B2i32(uint32(b-93504) < uint32(cz))|(base.B2i32(uint32(b-93053) < 19)|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(u == 92992)|base.B2i32(uint32(b-93008) < uint32(k))|(base.B2i32(uint32(b-92928) < uint32(cr))|base.B2i32(uint32(b-92912) < uint32(aG)))|(base.B2i32(uint32(b-92880) < uint32(bg))|base.B2i32(uint32(b-92864) < uint32(k))|(base.B2i32(uint32(b-92784) < 79)|base.B2i32(uint32(b-92768) < uint32(k)))))|(base.B2i32(uint32(b-92736) < uint32(an))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < 58)|base.B2i32(uint32(b-82944) < 583))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78912) < uint32(cA))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97)))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922))|(base.B2i32(uint32(b-73552) < 11)|base.B2i32(uint32(b-73534) < uint32(aG))|(base.B2i32(uint32(b-73490) < 41)|base.B2i32(uint32(b-73472) < uint32(cw))))))|(base.B2i32(uint32(b-73440) < uint32(cu))|base.B2i32(uint32(b-73184) < uint32(k))|(base.B2i32(uint32(b-73136) < uint32(cB))|base.B2i32(uint32(b-73120) < uint32(k)))|(base.B2i32(q == 73104)|base.B2i32(uint32(b-73107) < uint32(aH))|(base.B2i32(uint32(b-73066) < 37)|base.B2i32(uint32(b-73063) < uint32(y))))|(base.B2i32(uint32(b-73056) < uint32(aH))|base.B2i32(uint32(b-73040) < uint32(k))|(base.B2i32(q == 73020)|base.B2i32(uint32(b-73023) < uint32(Z)))|(base.B2i32(b == 73018)|base.B2i32(uint32(b-72971) < uint32(cB))|(base.B2i32(q == 72968)|base.B2i32(uint32(b-72960) < uint32(F)))))|(base.B2i32(uint32(b-72873) < 14)|base.B2i32(uint32(b-72850) < uint32(cA))|(base.B2i32(uint32(b-72818) < uint32(bg))|base.B2i32(uint32(b-72784) < uint32(k)))|(base.B2i32(uint32(b-72760) < uint32(Z))|base.B2i32(uint32(b-72714) < uint32(cz))|(base.B2i32(uint32(b-72704) < uint32(Z))|base.B2i32(uint32(b-72688) < uint32(k))))|(base.B2i32(am == 72544)|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|(base.B2i32(b == 72263)|base.B2i32(uint32(b-72272) < uint32(cC))|(base.B2i32(uint32(b-72192) < 63)|base.B2i32(uint32(b-72163) < uint32(y))))))))|(base.B2i32(uint32(b-72154) < uint32(R))|base.B2i32(uint32(b-72106) < uint32(cv))|(base.B2i32(am == 72096)|base.B2i32(uint32(b-72016) < uint32(k)))|(base.B2i32(uint32(b-71995) < uint32(Z))|base.B2i32(uint32(b-71991) < uint32(y))|(base.B2i32(uint32(b-71960) < uint32(bg))|base.B2i32(uint32(b-71957) < uint32(y))))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71948) < uint32(R))|(base.B2i32(uint32(b-71935) < uint32(R))|base.B2i32(uint32(b-71840) < uint32(cC)))|(base.B2i32(uint32(b-71680) < 59)|base.B2i32(uint32(b-71488) < uint32(F))|(base.B2i32(uint32(b-71472) < uint32(k))|base.B2i32(uint32(b-71453) < 15))))|(base.B2i32(uint32(b-71424) < 27)|base.B2i32(uint32(b-71376) < 20)|(base.B2i32(uint32(b-71360) < uint32(k))|base.B2i32(uint32(b-71296) < uint32(cx)))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71248) < uint32(k))|(base.B2i32(uint32(b-71168) < uint32(cs))|base.B2i32(uint32(b-71128) < uint32(aH))))|(base.B2i32(uint32(b-71096) < uint32(Z))|base.B2i32(uint32(b-71040) < 54)|(base.B2i32(b == 70855)|base.B2i32(uint32(b-70864) < uint32(k)))|(base.B2i32(uint32(b-70784) < 70)|base.B2i32(uint32(b-70750) < uint32(Y))|(base.B2i32(uint32(b-70736) < uint32(k))|base.B2i32(uint32(b-70656) < uint32(cy))))))|(base.B2i32(uint32(b-70625) < uint32(y))|base.B2i32(uint32(b-70599) < uint32(Y))|base.B2i32(uint32(b-70604) < uint32(R)))) != 0 {
		goto e
	}
	cD = b - 121461
	if base.B2i32(cD == 0)|base.B2i32(cD == 15) != 0 {
		goto i
	}
	bh = 2
	cE = 10
	aI = 7
	cF = 15
	bi = 31
	cG = 5
	if base.B2i32(uint32(b-126497) < uint32(bh))|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(u == 126464)|base.B2i32(uint32(b-125264) < uint32(cE)))|(base.B2i32(uint32(b-125184) < 76)|base.B2i32(uint32(b-125136) < uint32(aI))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < uint32(cF))))|(base.B2i32(u == 124904)|base.B2i32(uint32(b-124909) < uint32(bh))|(base.B2i32(q == 124670)|base.B2i32(uint32(b-124896) < uint32(aI)))|(base.B2i32(uint32(b-124640) < 22)|base.B2i32(uint32(b-124608) < uint32(bi))|(base.B2i32(uint32(b-124368) < 43)|base.B2i32(uint32(b-124112) < 42))))|(base.B2i32(uint32(b-123584) < 58)|base.B2i32(uint32(b-123536) < uint32(bi))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123200) < uint32(cE)))|(base.B2i32(uint32(b-123184) < 14)|base.B2i32(uint32(b-123136) < 45)|(base.B2i32(b == 123023)|base.B2i32(uint32(b-122928) < 62)))|(base.B2i32(uint32(b-122918) < uint32(cG))|base.B2i32(uint32(b-122915) < uint32(bh))|(base.B2i32(uint32(b-122907) < uint32(aI))|base.B2i32(uint32(b-122888) < 17))|(base.B2i32(uint32(b-122880) < uint32(aI))|base.B2i32(uint32(b-122661) < 6)|(base.B2i32(uint32(b-122624) < uint32(bi))|base.B2i32(uint32(b-121499) < uint32(cG))))))|base.B2i32(uint32(b-121505) < uint32(cF)) != 0 {
		goto e
	}
	switch b - 126500 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(u == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto e
	}
	cH = b - 126521
	if base.B2i32(uint32(cH) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(cH))%64)))&1) != 0 {
		goto i
	}
	cI = 10
	cJ = 17
	cK = 4
	if base.B2i32(uint32(b-201552) < 8490)|base.B2i32(uint32(b-196608) < 4939)|(base.B2i32(uint32(b-194560) < 542)|base.B2i32(uint32(b-191472) < 622))|(base.B2i32(uint32(b-183984) < 7473)|base.B2i32(uint32(b-178208) < 5774)|(base.B2i32(uint32(b-173824) < 4382)|base.B2i32(uint32(b-131072) < 42720)))|(base.B2i32(uint32(b-130032) < uint32(cI))|base.B2i32(uint32(b-126635) < uint32(cJ))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3))|(base.B2i32(uint32(b-126603) < uint32(cJ))|base.B2i32(uint32(b-126592) < uint32(cI))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(cK)))))|(base.B2i32(u == 126580)|base.B2i32(uint32(b-126572) < 7)|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(cK)))) != 0 {
		goto e
	}
	if uint32(b-126561) < 2 {
		goto i
	}
	bj = base.B2i32(uint32(b-917760) < 240)
A:
	if bj != 0 {
		goto t
	}
	goto z
e:
	bj = 1
	goto A
i:
	bj = 1
	goto A
al:
	fR = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[19]))))
	if fR == 0 {
		goto z
	}
	goto t
r:
	aO = 6
	fY = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(Q)>>(uint(aO)%32)))+uint32(_consts[12]))))
	fZ = int32(*(*uint8)(unsafe.Add(e, uint32(Q&63|fY<<(uint(aO)%32))+uint32(_consts[13]))))
	f0 = int32(*(*uint8)(unsafe.Add(e, uint32(fZ*aO)+uint32(_consts[20]))))
	if f0&aO == 0 {
		ac = O
		goto p
	}
	do = P
	dp = 1
	goto T
d:
	bs = 1
	goto w
h:
	bs = 1
	goto w
B:
	fN = l0 - 184
	ja = int32(*(*uint8)(unsafe.Add(e, uint32(fN))))
	jb = ja | 4
	*(*uint8)(unsafe.Add(e, uint32(fN))) = uint8(jb)
	a9 = 0
	goto s
C:
	if a8 == 0 {
		goto B
	}
	aD = l0 - 948
	i1 = int32(*(*uint8)(unsafe.Add(e, uint32(aD)+764)))
	i2 = i1 | 2
	*(*uint8)(unsafe.Add(e, uint32(aD)+764)) = uint8(i2)
	b8 = 1
	i3 = *(*int32)(unsafe.Add(e, uint32(aD)+752))
	fK = (i3 + b8) & 3
	*(*int32)(unsafe.Add(e, uint32(aD)+752)) = fK
	ak = aD + fK<<5 + 624
	fO = base.I64_extend_i32_u(l1)
	if l4 != 0 {
		goto am
	}
	fM = 17
	*(*uint8)(unsafe.Add(e, uint32(ak))) = uint8(fM)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(fM)
	i7 = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	i8 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	i9 = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int32)(unsafe.Add(e, uint32(ak)+16)) = a8
	*(*int64)(unsafe.Add(e, uint32(ak)+4)) = base.I64_extend_i32_u(i7+int32(uint32(i8-i9)>>1))<<32 | fO
	a9 = b8
	goto s
U:
	ds = 0
	f2 = m.G0
	A = f2 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = ds
	f3 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = l2
	dt = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(l2) < uint32(dt) {
		goto an
	}
ao:
	ft = l0 - 184
	gP = int32(*(*uint8)(unsafe.Add(e, uint32(ft))))
	fu = 1
	gQ = gP | fu
	*(*uint8)(unsafe.Add(e, uint32(ft))) = uint8(gQ)
	b2 = fu
D:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = f3
	m.G0 = A + 16
	if b2 == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	gS = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	gT = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	gU = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	m.StepsLeft = h - 1
	gV = Fn3179(m, gR, gS, gT, gU)
	e = m.M
	h = m.StepsLeft
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = 0
	a8 = gV
	goto C
an:
	j = l0 + 8
	ar = l2
	bt = ds
	du = dt
ap:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bu = ar + 2
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = bu
	B = int32(*(*uint16)(unsafe.Add(e, uint32(ar))))
	if uint32(B) <= 127 {
		goto aq
	}
	if base.B2i32(B&64512 != 55296)|base.B2i32(uint32(du) <= uint32(bu)) != 0 {
		az = B
		goto u
	}
	gh = int32(*(*uint16)(unsafe.Add(e, uint32(bu))))
	if gh&64512 != 56320 {
		az = B
		goto u
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = ar + 4
	gi = int32(*(*uint16)(unsafe.Add(e, uint32(ar)+2)))
	c = gi + B<<10 - 56613888
	if uint32(c) < 65536 {
		az = c
		goto u
	}
	if base.B2i32(uint32(c-70475) < 3)|base.B2i32(uint32(c-70471) < 2)|(base.B2i32(uint32(c-70459) < 10)|base.B2i32(uint32(c-70453) < 5)) != 0 {
		goto f
	}
	t = c & -2
	if base.B2i32(t == 70450)|base.B2i32(uint32(c-70442) < 7)|(base.B2i32(uint32(c-70419) < 22)|base.B2i32(uint32(c-70415) < 2))|base.B2i32(uint32(c-70405) < 8) != 0 {
		goto f
	}
	x = c & -4
	aw = 10
	bJ = 4
	ei = 18
	ej = 23
	ek = 22
	if base.B2i32(x == 70400)|base.B2i32(uint32(c-70384) < uint32(aw))|(base.B2i32(uint32(c-70320) < 59)|base.B2i32(uint32(c-70303) < uint32(aw)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < uint32(bJ))|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < 7)))|(base.B2i32(uint32(c-70206) < uint32(bJ))|base.B2i32(uint32(c-70163) < 37)|(base.B2i32(c == 70108)|base.B2i32(uint32(c-70144) < uint32(ei)))|(base.B2i32(uint32(c-70094) < 13)|base.B2i32(uint32(c-70089) < uint32(bJ))|(base.B2i32(c == 70006)|base.B2i32(uint32(c-70016) < 69))))|(base.B2i32(x == 69956)|base.B2i32(uint32(c-69968) < 36)|(base.B2i32(uint32(c-69942) < uint32(aw))|base.B2i32(uint32(c-69888) < 53))|(base.B2i32(uint32(c-69872) < uint32(aw))|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69826)|base.B2i32(uint32(c-69759) < 60)))|(base.B2i32(uint32(c-69734) < 16)|base.B2i32(uint32(c-69632) < 71)|(base.B2i32(uint32(c-69600) < uint32(ej))|base.B2i32(uint32(c-69552) < 21))|(base.B2i32(uint32(c-69488) < uint32(ek))|base.B2i32(uint32(c-69424) < 33)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69370) < 35)))))|(base.B2i32(t == 69296)|base.B2i32(uint32(c-69314) < 6)|(base.B2i32(uint32(c-69291) < 2)|base.B2i32(uint32(c-69248) < 42))|(base.B2i32(uint32(c-68975) < uint32(ej))|base.B2i32(uint32(c-68969) < 5)|(base.B2i32(uint32(c-68928) < 38)|base.B2i32(uint32(c-68912) < uint32(aw))))|(base.B2i32(uint32(c-68864) < 40)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < uint32(ei)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < uint32(ek))|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < 30))))) != 0 {
		goto f
	}
	ax = c & -8
	aX = 29
	el = 3
	bK = 2
	bL = 26
	em = 22
	en = 19
	eo = 23
	ep = 6
	eq = 52
	er = 7
	bM = 15
	es = 11
	bN = 36
	et = 30
	if base.B2i32(ax == 68288)|base.B2i32(uint32(c-68224) < uint32(aX))|(base.B2i32(c == 68159)|base.B2i32(uint32(c-68192) < uint32(aX)))|(base.B2i32(uint32(c-68152) < uint32(el))|base.B2i32(uint32(c-68121) < uint32(aX))|(base.B2i32(uint32(c-68117) < uint32(el))|base.B2i32(uint32(c-68108) < 8)))|(base.B2i32(x == 68096)|base.B2i32(uint32(c-68101) < uint32(bK))|(base.B2i32(t == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(bL))|base.B2i32(uint32(c-67872) < uint32(bL))|(base.B2i32(t == 67828)|base.B2i32(uint32(c-67840) < uint32(em)))))|(base.B2i32(uint32(c-67808) < uint32(en))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(eo))|base.B2i32(uint32(c-67647) < uint32(eo)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(bK))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44)))|(base.B2i32(uint32(c-67584) < uint32(ep))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(ep)))|(base.B2i32(ax == 67424)|base.B2i32(uint32(c-67392) < uint32(em))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(eq))))))|(base.B2i32(uint32(c-67003) < uint32(bK))|base.B2i32(uint32(c-66995) < uint32(er))|(base.B2i32(uint32(c-66979) < uint32(bM))|base.B2i32(uint32(c-66967) < uint32(es)))|(base.B2i32(t == 66964)|base.B2i32(uint32(c-66956) < uint32(er))|(base.B2i32(uint32(c-66940) < uint32(bM))|base.B2i32(uint32(c-66928) < uint32(es))))|(base.B2i32(uint32(c-66864) < uint32(eq))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(bN))|base.B2i32(uint32(c-66736) < uint32(bN)))|(base.B2i32(uint32(c-66720) < 10)|base.B2i32(uint32(c-66560) < 158)|(base.B2i32(ax == 66504)|base.B2i32(uint32(c-66513) < 5))))|(base.B2i32(uint32(c-66464) < uint32(bN))|base.B2i32(uint32(c-66432) < uint32(et))|(base.B2i32(uint32(c-66384) < 43)|base.B2i32(uint32(c-66349) < uint32(et)))|(base.B2i32(c&-32 == 66304)|base.B2i32(c == 66272)|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < uint32(aX))))|(base.B2i32(c == 66045)|base.B2i32(uint32(c-65856) < 53)|(base.B2i32(uint32(c-65664) < 123)|base.B2i32(uint32(c-65616) < 14))|(base.B2i32(t == 65596)|base.B2i32(uint32(c-65599) < uint32(bM))|(base.B2i32(uint32(c-65576) < uint32(en))|base.B2i32(uint32(c-65536) < 12))))))|base.B2i32(uint32(c-65549) < uint32(bL)) != 0 {
		goto f
	}
	switch c - 70480 {
	case 0, 7:
		goto j
	default:
	}
	if uint32(c-70528) < 10 {
		goto f
	}
	eu = c - 70493
	if base.B2i32(uint32(eu) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(eu))%64)))&1) != 0 {
		goto j
	}
	if base.B2i32(uint32(c-70544) < 38)|base.B2i32(uint32(c-70583) < 10) != 0 {
		goto f
	}
	switch c - 70594 {
	case 0, 3:
		goto j
	default:
	}
	ev = 50
	ew = 55
	V = 8
	K = 25
	ay = 31
	L = 7
	aY = 5
	ag = 4
	ex = 65
	D = 2
	ey = 3
	aZ = 6
	ez = 23
	eA = 46
	o = 10
	ah = 9
	eB = 17
	eC = 57
	eD = 75
	eE = 45
	bO = 30
	eF = 22
	eG = 44
	eH = 74
	if base.B2i32(uint32(c-121403) < uint32(ev))|base.B2i32(uint32(c-121344) < uint32(ew))|(base.B2i32(uint32(c-120782) < uint32(ev))|base.B2i32(uint32(c-120772) < uint32(V)))|(base.B2i32(uint32(c-120746) < uint32(K))|base.B2i32(uint32(c-120714) < uint32(ay))|(base.B2i32(uint32(c-120688) < uint32(K))|base.B2i32(uint32(c-120656) < uint32(ay))))|(base.B2i32(uint32(c-120630) < uint32(K))|base.B2i32(uint32(c-120598) < uint32(ay))|(base.B2i32(uint32(c-120572) < uint32(K))|base.B2i32(uint32(c-120540) < uint32(ay)))|(base.B2i32(uint32(c-120514) < uint32(K))|base.B2i32(uint32(c-120488) < uint32(K))|(base.B2i32(uint32(c-120146) < 340)|base.B2i32(uint32(c-120138) < uint32(L)))))|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120128) < uint32(aY))|(base.B2i32(uint32(c-120123) < uint32(ag))|base.B2i32(uint32(c-120094) < 28))|(base.B2i32(uint32(c-120086) < uint32(L))|base.B2i32(uint32(c-120077) < uint32(V))|(base.B2i32(uint32(c-120071) < uint32(ag))|base.B2i32(uint32(c-120005) < uint32(ex))))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119997) < uint32(L))|(base.B2i32(uint32(c-119982) < 12)|base.B2i32(uint32(c-119977) < uint32(ag)))|(base.B2i32(c == 119970)|base.B2i32(uint32(c-119973) < uint32(D))|(base.B2i32(t == 119966)|base.B2i32(uint32(c-119894) < 71)))))|(base.B2i32(uint32(c-119808) < 85)|base.B2i32(uint32(c-119362) < uint32(ey))|(base.B2i32(uint32(c-119210) < uint32(ag))|base.B2i32(uint32(c-119173) < uint32(L)))|(base.B2i32(uint32(c-119163) < uint32(V))|base.B2i32(uint32(c-119149) < uint32(aZ))|(base.B2i32(uint32(c-119141) < uint32(aY))|base.B2i32(uint32(c-118576) < uint32(ez))))|(base.B2i32(uint32(c-118528) < uint32(eA))|base.B2i32(uint32(c-118000) < uint32(o))|(base.B2i32(uint32(c-113821) < uint32(D))|base.B2i32(uint32(c-113808) < uint32(o)))|(base.B2i32(uint32(c-113792) < uint32(ah))|base.B2i32(uint32(c-113776) < 13)|(base.B2i32(uint32(c-113664) < 107)|base.B2i32(uint32(c-110960) < 396))))|(base.B2i32(x == 110948)|base.B2i32(c == 110933)|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110928) < uint32(ey)))|(base.B2i32(uint32(c-110592) < 291)|base.B2i32(uint32(c-110589) < uint32(D))|(base.B2i32(x == 110576)|base.B2i32(uint32(c-110581) < uint32(L))))|(base.B2i32(uint32(c-101760) < 115)|base.B2i32(uint32(c-101631) < 32)|(base.B2i32(uint32(c-94208) < 7382)|base.B2i32(uint32(c-94192) < uint32(L)))|(base.B2i32(t == 94176)|base.B2i32(uint32(c-94179) < uint32(D))|(base.B2i32(uint32(c-94095) < uint32(eB))|base.B2i32(uint32(c-94031) < uint32(eC)))))))|(base.B2i32(uint32(c-93952) < uint32(eD))|base.B2i32(uint32(c-93883) < uint32(K))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93856) < uint32(K)))|(base.B2i32(uint32(c-93552) < uint32(o))|base.B2i32(uint32(c-93504) < uint32(eE))|(base.B2i32(uint32(c-93053) < 19)|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(x == 92992)|base.B2i32(uint32(c-93008) < uint32(o))|(base.B2i32(uint32(c-92928) < uint32(ew))|base.B2i32(uint32(c-92912) < uint32(aY)))|(base.B2i32(uint32(c-92880) < uint32(bO))|base.B2i32(uint32(c-92864) < uint32(o))|(base.B2i32(uint32(c-92784) < 79)|base.B2i32(uint32(c-92768) < uint32(o)))))|(base.B2i32(uint32(c-92736) < uint32(ay))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < 58)|base.B2i32(uint32(c-82944) < 583))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78912) < uint32(eF))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97)))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922))|(base.B2i32(uint32(c-73552) < 11)|base.B2i32(uint32(c-73534) < uint32(aY))|(base.B2i32(uint32(c-73490) < 41)|base.B2i32(uint32(c-73472) < uint32(eB))))))|(base.B2i32(uint32(c-73440) < uint32(ez))|base.B2i32(uint32(c-73184) < uint32(o))|(base.B2i32(uint32(c-73136) < uint32(eG))|base.B2i32(uint32(c-73120) < uint32(o)))|(base.B2i32(t == 73104)|base.B2i32(uint32(c-73107) < uint32(aZ))|(base.B2i32(uint32(c-73066) < 37)|base.B2i32(uint32(c-73063) < uint32(D))))|(base.B2i32(uint32(c-73056) < uint32(aZ))|base.B2i32(uint32(c-73040) < uint32(o))|(base.B2i32(t == 73020)|base.B2i32(uint32(c-73023) < uint32(ah)))|(base.B2i32(c == 73018)|base.B2i32(uint32(c-72971) < uint32(eG))|(base.B2i32(t == 72968)|base.B2i32(uint32(c-72960) < uint32(L)))))|(base.B2i32(uint32(c-72873) < 14)|base.B2i32(uint32(c-72850) < uint32(eF))|(base.B2i32(uint32(c-72818) < uint32(bO))|base.B2i32(uint32(c-72784) < uint32(o)))|(base.B2i32(uint32(c-72760) < uint32(ah))|base.B2i32(uint32(c-72714) < uint32(eE))|(base.B2i32(uint32(c-72704) < uint32(ah))|base.B2i32(uint32(c-72688) < uint32(o))))|(base.B2i32(ax == 72544)|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|(base.B2i32(c == 72263)|base.B2i32(uint32(c-72272) < uint32(eH))|(base.B2i32(uint32(c-72192) < 63)|base.B2i32(uint32(c-72163) < uint32(D))))))))|(base.B2i32(uint32(c-72154) < uint32(V))|base.B2i32(uint32(c-72106) < uint32(eA))|(base.B2i32(ax == 72096)|base.B2i32(uint32(c-72016) < uint32(o)))|(base.B2i32(uint32(c-71995) < uint32(ah))|base.B2i32(uint32(c-71991) < uint32(D))|(base.B2i32(uint32(c-71960) < uint32(bO))|base.B2i32(uint32(c-71957) < uint32(D))))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71948) < uint32(V))|(base.B2i32(uint32(c-71935) < uint32(V))|base.B2i32(uint32(c-71840) < uint32(eH)))|(base.B2i32(uint32(c-71680) < 59)|base.B2i32(uint32(c-71488) < uint32(L))|(base.B2i32(uint32(c-71472) < uint32(o))|base.B2i32(uint32(c-71453) < 15))))|(base.B2i32(uint32(c-71424) < 27)|base.B2i32(uint32(c-71376) < 20)|(base.B2i32(uint32(c-71360) < uint32(o))|base.B2i32(uint32(c-71296) < uint32(eC)))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71248) < uint32(o))|(base.B2i32(uint32(c-71168) < uint32(ex))|base.B2i32(uint32(c-71128) < uint32(aZ))))|(base.B2i32(uint32(c-71096) < uint32(ah))|base.B2i32(uint32(c-71040) < 54)|(base.B2i32(c == 70855)|base.B2i32(uint32(c-70864) < uint32(o)))|(base.B2i32(uint32(c-70784) < 70)|base.B2i32(uint32(c-70750) < uint32(ag))|(base.B2i32(uint32(c-70736) < uint32(o))|base.B2i32(uint32(c-70656) < uint32(eD))))))|(base.B2i32(uint32(c-70625) < uint32(D))|base.B2i32(uint32(c-70599) < uint32(ag))|base.B2i32(uint32(c-70604) < uint32(V)))) != 0 {
		goto f
	}
	eI = c - 121461
	if base.B2i32(eI == 0)|base.B2i32(eI == 15) != 0 {
		goto j
	}
	bP = 2
	eJ = 10
	a0 = 7
	eK = 15
	bQ = 31
	eL = 5
	if base.B2i32(uint32(c-126497) < uint32(bP))|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(x == 126464)|base.B2i32(uint32(c-125264) < uint32(eJ)))|(base.B2i32(uint32(c-125184) < 76)|base.B2i32(uint32(c-125136) < uint32(a0))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < uint32(eK))))|(base.B2i32(x == 124904)|base.B2i32(uint32(c-124909) < uint32(bP))|(base.B2i32(t == 124670)|base.B2i32(uint32(c-124896) < uint32(a0)))|(base.B2i32(uint32(c-124640) < 22)|base.B2i32(uint32(c-124608) < uint32(bQ))|(base.B2i32(uint32(c-124368) < 43)|base.B2i32(uint32(c-124112) < 42))))|(base.B2i32(uint32(c-123584) < 58)|base.B2i32(uint32(c-123536) < uint32(bQ))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123200) < uint32(eJ)))|(base.B2i32(uint32(c-123184) < 14)|base.B2i32(uint32(c-123136) < 45)|(base.B2i32(c == 123023)|base.B2i32(uint32(c-122928) < 62)))|(base.B2i32(uint32(c-122918) < uint32(eL))|base.B2i32(uint32(c-122915) < uint32(bP))|(base.B2i32(uint32(c-122907) < uint32(a0))|base.B2i32(uint32(c-122888) < 17))|(base.B2i32(uint32(c-122880) < uint32(a0))|base.B2i32(uint32(c-122661) < 6)|(base.B2i32(uint32(c-122624) < uint32(bQ))|base.B2i32(uint32(c-121499) < uint32(eL))))))|base.B2i32(uint32(c-121505) < uint32(eK)) != 0 {
		goto f
	}
	switch c - 126500 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(x == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto f
	}
	eM = c - 126521
	if base.B2i32(uint32(eM) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(eM))%64)))&1) != 0 {
		goto j
	}
	eN = 10
	eO = 17
	eP = 4
	if base.B2i32(uint32(c-201552) < 8490)|base.B2i32(uint32(c-196608) < 4939)|(base.B2i32(uint32(c-194560) < 542)|base.B2i32(uint32(c-191472) < 622))|(base.B2i32(uint32(c-183984) < 7473)|base.B2i32(uint32(c-178208) < 5774)|(base.B2i32(uint32(c-173824) < 4382)|base.B2i32(uint32(c-131072) < 42720)))|(base.B2i32(uint32(c-130032) < uint32(eN))|base.B2i32(uint32(c-126635) < uint32(eO))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3))|(base.B2i32(uint32(c-126603) < uint32(eO))|base.B2i32(uint32(c-126592) < uint32(eN))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(eP)))))|(base.B2i32(x == 126580)|base.B2i32(uint32(c-126572) < 7)|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(eP)))) != 0 {
		goto f
	}
	if uint32(c-126561) < 2 {
		goto j
	}
	bR = base.B2i32(uint32(c-917760) < 240)
E:
	if bR != 0 {
		N = c
		goto q
	}
l:
	b2 = 1
	goto D
F:
	fr = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	fs = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(fr) < uint32(fs) {
		ar = fr
		bt = fq
		du = fs
		goto ap
	}
	goto ao
G:
	gO = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	fp = gO + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = fp
	fq = fp
	goto F
v:
	b2 = 0
	goto D
q:
	eQ = N - 1114112
	if uint32(eQ) <= 4293918719 {
		goto ar
	}
	gq = int32(uint32(N)>>10) - 10304
	*(*uint16)(unsafe.Add(e, uint32(A)+14)) = uint16(gq)
	eR = N&1023 | -9216
	eS = A + 12
as:
	*(*uint16)(unsafe.Add(e, uint32(eS))) = uint16(eR)
	eT = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	gr = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if eT == gr {
		goto at
	}
	e8 = eT
au:
	gA = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	e9 = 1
	gB = int32(*(*uint16)(unsafe.Add(e, uint32(A)+14)))
	*(*uint16)(unsafe.Add(e, uint32(gA+e8<<(uint(e9)%32)))) = uint16(gB)
	gC = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	a5 = gC + e9
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = a5
	if uint32(eQ) < 4293918720 {
		fq = a5
		goto F
	}
	gD = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if gD == a5 {
		goto av
	}
	fo = a5
aw:
	gM = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	gN = int32(*(*uint16)(unsafe.Add(e, uint32(A)+12)))
	*(*uint16)(unsafe.Add(e, uint32(gM+fo<<1))) = uint16(gN)
	goto G
ax:
	a2 = 6
	gm = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(a)>>(uint(a2)%32)))+uint32(_consts[12]))))
	gn = int32(*(*uint8)(unsafe.Add(e, uint32(a&63|gm<<(uint(a2)%32))+uint32(_consts[13]))))
	gp = int32(*(*uint8)(unsafe.Add(e, uint32(gn*a2)+uint32(_consts[20]))))
	if gp&a2 == 0 {
		goto l
	}
	N = a
	goto q
aq:
	if B != 35 {
		goto ay
	}
az:
	f5 = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if f5 == bt {
		goto aA
	}
	dJ = bt
aB:
	ge = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	*(*uint16)(unsafe.Add(e, uint32(ge+dJ<<1))) = uint16(B)
	goto G
aC:
	if B != 92 {
		goto l
	}
	m.StepsLeft = h - 1
	gf = Fn11133(m, l0+4, A+8, 952, 188)
	e = m.M
	h = m.StepsLeft
	if gf == 0 {
		goto l
	}
	a = *(*int32)(unsafe.Add(e, uint32(A)+8))
	if 65536 <= uint32(a) {
		goto aD
	}
	if 127 < uint32(a) {
		goto ax
	}
	gg = int32(*(*uint8)(unsafe.Add(e, uint32(a)+uint32(_consts[19]))))
	if gg == 0 {
		goto l
	}
	N = a
	goto q
ay:
	f4 = int32(*(*uint8)(unsafe.Add(e, uint32(B)+uint32(_consts[19]))))
	if f4&1 == 0 {
		goto aC
	}
	goto az
aA:
	as = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if as == l0+24 {
		goto aE
	}
	aR = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if aR == 0 {
		goto aF
	}
	if 536870911 < uint32(aR) {
		goto aG
	}
	aS = 1
	dv = aR << 2
	ad = aR<<(uint(aS)%32) | base.B2i32(uint32(aS) < uint32(aS<<(uint(0-base.I32_clz(dv-aS))%32)-dv))
H:
	if l0+24 == as {
		goto aH
	}
	dC = 1
	dD = ad << (uint(dC) % 32)
	m.StepsLeft = h - 1
	dE = Fn1064(m, as, dD)
	e = m.M
	h = m.StepsLeft
	if dE != 0 {
		dH = dE
		goto I
	}
	bz = *(*int32)(unsafe.Add(e, uint32(j)))
	if bz&1 == 0 {
		goto aI
	}
	dF = bz & -2
	gc = *(*int32)(unsafe.Add(e, uint32(dF)+112))
	m.StepsLeft = h - 1
	dG = Fn5610(m, gc, 2, dD, as, dF)
	e = m.M
	h = m.StepsLeft
	if dG != 0 {
		dH = dG
		goto I
	}
	T = 0
m:
	if T == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	dJ = gd
	goto aB
aG:
	bv = *(*int32)(unsafe.Add(e, uint32(j)))
	if bv&1 != 0 {
		goto aJ
	}
	f6 = 1
	*(*uint8)(unsafe.Add(e, uint32(bv)+74)) = uint8(f6)
	T = 0
	goto m
aE:
	ad = 64
	goto H
aF:
	ad = 1
	goto H
aJ:
	m.StepsLeft = h - 1
	Fn6732(m, bv&-2)
	e = m.M
	h = m.StepsLeft
	T = 0
	goto m
J:
	T = dI
	goto m
aH:
	dw = ad << 1
	m.StepsLeft = h - 1
	dx = Fn1061(m, dw)
	e = m.M
	h = m.StepsLeft
	if dx == 0 {
		goto aK
	}
	dA = as
	by = dx
aL:
	ga = *(*int32)(unsafe.Add(e, uint32(j)+8))
	dB = ga << 1
	if dB != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = by
	T = 1
	goto m
aK:
	bw = *(*int32)(unsafe.Add(e, uint32(j)))
	if bw&1 == 0 {
		goto aO
	}
	dy = bw & -2
	f8 = *(*int32)(unsafe.Add(e, uint32(dy)+112))
	bx = 0
	m.StepsLeft = h - 1
	dz = Fn5610(m, f8, bx, dw, bx, dy)
	e = m.M
	h = m.StepsLeft
	if dz == bx {
		dI = 0
		goto J
	}
	f9 = *(*int32)(unsafe.Add(e, uint32(j)+4))
	dA = f9
	by = dz
	goto aL
aO:
	f7 = 1
	*(*uint8)(unsafe.Add(e, uint32(bw)+73)) = uint8(f7)
	T = 0
	goto m
aM:
	base.MemoryCopy(m, by, dA, dB)
	goto aN
I:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = dH
	dI = dC
	goto J
aI:
	gb = 1
	*(*uint8)(unsafe.Add(e, uint32(bz)+73)) = uint8(gb)
	T = 0
	goto m
aD:
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < 10)|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto g
	}
	s = a & -2
	if base.B2i32(s == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto g
	}
	w = a & -4
	at = 10
	bA = 4
	dK = 18
	dL = 23
	dM = 22
	if base.B2i32(w == 70400)|base.B2i32(uint32(a-70384) < uint32(at))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(at)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(bA))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(bA))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(dK)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(bA))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(w == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(at))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(at))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(dL))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(dM))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(s == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(dL))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(at))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(dK)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(dM))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto g
	}
	au = a & -8
	aT = 29
	dN = 3
	bB = 2
	bC = 26
	dO = 22
	dP = 19
	dQ = 23
	dR = 6
	dS = 52
	dT = 7
	bD = 15
	dU = 11
	bE = 36
	dV = 30
	if base.B2i32(au == 68288)|base.B2i32(uint32(a-68224) < uint32(aT))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(aT)))|(base.B2i32(uint32(a-68152) < uint32(dN))|base.B2i32(uint32(a-68121) < uint32(aT))|(base.B2i32(uint32(a-68117) < uint32(dN))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(w == 68096)|base.B2i32(uint32(a-68101) < uint32(bB))|(base.B2i32(s == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(bC))|base.B2i32(uint32(a-67872) < uint32(bC))|(base.B2i32(s == 67828)|base.B2i32(uint32(a-67840) < uint32(dO)))))|(base.B2i32(uint32(a-67808) < uint32(dP))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(dQ))|base.B2i32(uint32(a-67647) < uint32(dQ)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(bB))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(dR))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(dR)))|(base.B2i32(au == 67424)|base.B2i32(uint32(a-67392) < uint32(dO))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(dS))))))|(base.B2i32(uint32(a-67003) < uint32(bB))|base.B2i32(uint32(a-66995) < uint32(dT))|(base.B2i32(uint32(a-66979) < uint32(bD))|base.B2i32(uint32(a-66967) < uint32(dU)))|(base.B2i32(s == 66964)|base.B2i32(uint32(a-66956) < uint32(dT))|(base.B2i32(uint32(a-66940) < uint32(bD))|base.B2i32(uint32(a-66928) < uint32(dU))))|(base.B2i32(uint32(a-66864) < uint32(dS))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(bE))|base.B2i32(uint32(a-66736) < uint32(bE)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(au == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(bE))|base.B2i32(uint32(a-66432) < uint32(dV))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(dV)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(aT))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(s == 65596)|base.B2i32(uint32(a-65599) < uint32(bD))|(base.B2i32(uint32(a-65576) < uint32(dP))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(bC)) != 0 {
		goto g
	}
	switch a - 70480 {
	case 0, 7:
		goto k
	default:
	}
	if uint32(a-70528) < 10 {
		goto g
	}
	dW = a - 70493
	if base.B2i32(uint32(dW) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(dW))%64)))&1) != 0 {
		goto k
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto g
	}
	switch a - 70594 {
	case 0, 3:
		goto k
	default:
	}
	dX = 50
	dY = 55
	U = 8
	I = 25
	av = 31
	J = 7
	aU = 5
	ae = 4
	dZ = 65
	C = 2
	d0 = 3
	aV = 6
	d1 = 23
	d2 = 46
	n = 10
	af = 9
	d3 = 17
	d4 = 57
	d5 = 75
	d6 = 45
	bF = 30
	d7 = 22
	d8 = 44
	d9 = 74
	if base.B2i32(uint32(a-121403) < uint32(dX))|base.B2i32(uint32(a-121344) < uint32(dY))|(base.B2i32(uint32(a-120782) < uint32(dX))|base.B2i32(uint32(a-120772) < uint32(U)))|(base.B2i32(uint32(a-120746) < uint32(I))|base.B2i32(uint32(a-120714) < uint32(av))|(base.B2i32(uint32(a-120688) < uint32(I))|base.B2i32(uint32(a-120656) < uint32(av))))|(base.B2i32(uint32(a-120630) < uint32(I))|base.B2i32(uint32(a-120598) < uint32(av))|(base.B2i32(uint32(a-120572) < uint32(I))|base.B2i32(uint32(a-120540) < uint32(av)))|(base.B2i32(uint32(a-120514) < uint32(I))|base.B2i32(uint32(a-120488) < uint32(I))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(J)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(aU))|(base.B2i32(uint32(a-120123) < uint32(ae))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(J))|base.B2i32(uint32(a-120077) < uint32(U))|(base.B2i32(uint32(a-120071) < uint32(ae))|base.B2i32(uint32(a-120005) < uint32(dZ))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(J))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(ae)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(C))|(base.B2i32(s == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(d0))|(base.B2i32(uint32(a-119210) < uint32(ae))|base.B2i32(uint32(a-119173) < uint32(J)))|(base.B2i32(uint32(a-119163) < uint32(U))|base.B2i32(uint32(a-119149) < uint32(aV))|(base.B2i32(uint32(a-119141) < uint32(aU))|base.B2i32(uint32(a-118576) < uint32(d1))))|(base.B2i32(uint32(a-118528) < uint32(d2))|base.B2i32(uint32(a-118000) < uint32(n))|(base.B2i32(uint32(a-113821) < uint32(C))|base.B2i32(uint32(a-113808) < uint32(n)))|(base.B2i32(uint32(a-113792) < uint32(af))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(w == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(d0)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(C))|(base.B2i32(w == 110576)|base.B2i32(uint32(a-110581) < uint32(J))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(J)))|(base.B2i32(s == 94176)|base.B2i32(uint32(a-94179) < uint32(C))|(base.B2i32(uint32(a-94095) < uint32(d3))|base.B2i32(uint32(a-94031) < uint32(d4)))))))|(base.B2i32(uint32(a-93952) < uint32(d5))|base.B2i32(uint32(a-93883) < uint32(I))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(I)))|(base.B2i32(uint32(a-93552) < uint32(n))|base.B2i32(uint32(a-93504) < uint32(d6))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(w == 92992)|base.B2i32(uint32(a-93008) < uint32(n))|(base.B2i32(uint32(a-92928) < uint32(dY))|base.B2i32(uint32(a-92912) < uint32(aU)))|(base.B2i32(uint32(a-92880) < uint32(bF))|base.B2i32(uint32(a-92864) < uint32(n))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(n)))))|(base.B2i32(uint32(a-92736) < uint32(av))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(d7))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(aU))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(d3))))))|(base.B2i32(uint32(a-73440) < uint32(d1))|base.B2i32(uint32(a-73184) < uint32(n))|(base.B2i32(uint32(a-73136) < uint32(d8))|base.B2i32(uint32(a-73120) < uint32(n)))|(base.B2i32(s == 73104)|base.B2i32(uint32(a-73107) < uint32(aV))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(C))))|(base.B2i32(uint32(a-73056) < uint32(aV))|base.B2i32(uint32(a-73040) < uint32(n))|(base.B2i32(s == 73020)|base.B2i32(uint32(a-73023) < uint32(af)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(d8))|(base.B2i32(s == 72968)|base.B2i32(uint32(a-72960) < uint32(J)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(d7))|(base.B2i32(uint32(a-72818) < uint32(bF))|base.B2i32(uint32(a-72784) < uint32(n)))|(base.B2i32(uint32(a-72760) < uint32(af))|base.B2i32(uint32(a-72714) < uint32(d6))|(base.B2i32(uint32(a-72704) < uint32(af))|base.B2i32(uint32(a-72688) < uint32(n))))|(base.B2i32(au == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(d9))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(C))))))))|(base.B2i32(uint32(a-72154) < uint32(U))|base.B2i32(uint32(a-72106) < uint32(d2))|(base.B2i32(au == 72096)|base.B2i32(uint32(a-72016) < uint32(n)))|(base.B2i32(uint32(a-71995) < uint32(af))|base.B2i32(uint32(a-71991) < uint32(C))|(base.B2i32(uint32(a-71960) < uint32(bF))|base.B2i32(uint32(a-71957) < uint32(C))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(U))|(base.B2i32(uint32(a-71935) < uint32(U))|base.B2i32(uint32(a-71840) < uint32(d9)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(J))|(base.B2i32(uint32(a-71472) < uint32(n))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(n))|base.B2i32(uint32(a-71296) < uint32(d4)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(n))|(base.B2i32(uint32(a-71168) < uint32(dZ))|base.B2i32(uint32(a-71128) < uint32(aV))))|(base.B2i32(uint32(a-71096) < uint32(af))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(n)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(ae))|(base.B2i32(uint32(a-70736) < uint32(n))|base.B2i32(uint32(a-70656) < uint32(d5))))))|(base.B2i32(uint32(a-70625) < uint32(C))|base.B2i32(uint32(a-70599) < uint32(ae))|base.B2i32(uint32(a-70604) < uint32(U)))) != 0 {
		goto g
	}
	ea = a - 121461
	if base.B2i32(ea == 0)|base.B2i32(ea == 15) != 0 {
		goto k
	}
	bG = 2
	eb = 10
	aW = 7
	ec = 15
	bH = 31
	ed = 5
	if base.B2i32(uint32(a-126497) < uint32(bG))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(w == 126464)|base.B2i32(uint32(a-125264) < uint32(eb)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(aW))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(ec))))|(base.B2i32(w == 124904)|base.B2i32(uint32(a-124909) < uint32(bG))|(base.B2i32(s == 124670)|base.B2i32(uint32(a-124896) < uint32(aW)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(bH))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(bH))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(eb)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(ed))|base.B2i32(uint32(a-122915) < uint32(bG))|(base.B2i32(uint32(a-122907) < uint32(aW))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(aW))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(bH))|base.B2i32(uint32(a-121499) < uint32(ed))))))|base.B2i32(uint32(a-121505) < uint32(ec)) != 0 {
		goto g
	}
	switch a - 126500 {
	case 0, 3:
		goto k
	default:
	}
	if base.B2i32(w == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto g
	}
	ee = a - 126521
	if base.B2i32(uint32(ee) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(ee))%64)))&1) != 0 {
		goto k
	}
	ef = 10
	eg = 17
	eh = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(ef))|base.B2i32(uint32(a-126635) < uint32(eg))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(eg))|base.B2i32(uint32(a-126592) < uint32(ef))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(eh)))))|(base.B2i32(w == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(eh)))) != 0 {
		goto g
	}
	if uint32(a-126561) < 2 {
		goto k
	}
	bI = base.B2i32(uint32(a-917760) < 240)
K:
	if bI == 0 {
		goto l
	}
	N = a
	goto q
g:
	bI = 1
	goto K
k:
	bI = 1
	goto K
u:
	a1 = 6
	gj = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(az)>>(uint(a1)%32)))+uint32(_consts[12]))))
	gk = int32(*(*uint8)(unsafe.Add(e, uint32(az&63|gj<<(uint(a1)%32))+uint32(_consts[13]))))
	gl = int32(*(*uint8)(unsafe.Add(e, uint32(gk*a1)+uint32(_consts[20]))))
	if gl&a1 == 0 {
		goto l
	}
	N = az
	goto q
f:
	bR = 1
	goto E
j:
	bR = 1
	goto E
ar:
	eR = N
	eS = A + 14
	goto as
at:
	aA = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aA == l0+24 {
		goto aP
	}
	a3 = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if a3 == 0 {
		goto aQ
	}
	if 536870911 < uint32(a3) {
		goto aR
	}
	a4 = 1
	eU = a3 << 2
	ai = a3<<(uint(a4)%32) | base.B2i32(uint32(a4) < uint32(a4<<(uint(0-base.I32_clz(eU-a4))%32)-eU))
L:
	if l0+24 == aA {
		goto aS
	}
	e1 = 1
	e2 = ai << (uint(e1) % 32)
	m.StepsLeft = h - 1
	e3 = Fn1064(m, aA, e2)
	e = m.M
	h = m.StepsLeft
	if e3 != 0 {
		e6 = e3
		goto M
	}
	bW = *(*int32)(unsafe.Add(e, uint32(j)))
	if bW&1 == 0 {
		goto aT
	}
	e4 = bW & -2
	gy = *(*int32)(unsafe.Add(e, uint32(e4)+112))
	m.StepsLeft = h - 1
	e5 = Fn5610(m, gy, 2, e2, aA, e4)
	e = m.M
	h = m.StepsLeft
	if e5 != 0 {
		e6 = e5
		goto M
	}
	W = 0
n:
	if W == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	e8 = gz
	goto au
aR:
	bS = *(*int32)(unsafe.Add(e, uint32(j)))
	if bS&1 != 0 {
		goto aU
	}
	gs = 1
	*(*uint8)(unsafe.Add(e, uint32(bS)+74)) = uint8(gs)
	W = 0
	goto n
aP:
	ai = 64
	goto L
aQ:
	ai = 1
	goto L
aU:
	m.StepsLeft = h - 1
	Fn6732(m, bS&-2)
	e = m.M
	h = m.StepsLeft
	W = 0
	goto n
N:
	W = e7
	goto n
aS:
	eV = ai << 1
	m.StepsLeft = h - 1
	eW = Fn1061(m, eV)
	e = m.M
	h = m.StepsLeft
	if eW == 0 {
		goto aV
	}
	eZ = aA
	bV = eW
aW:
	gw = *(*int32)(unsafe.Add(e, uint32(j)+8))
	e0 = gw << 1
	if e0 != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = bV
	W = 1
	goto n
aV:
	bT = *(*int32)(unsafe.Add(e, uint32(j)))
	if bT&1 == 0 {
		goto aZ
	}
	eX = bT & -2
	gu = *(*int32)(unsafe.Add(e, uint32(eX)+112))
	bU = 0
	m.StepsLeft = h - 1
	eY = Fn5610(m, gu, bU, eV, bU, eX)
	e = m.M
	h = m.StepsLeft
	if eY == bU {
		e7 = 0
		goto N
	}
	gv = *(*int32)(unsafe.Add(e, uint32(j)+4))
	eZ = gv
	bV = eY
	goto aW
aZ:
	gt = 1
	*(*uint8)(unsafe.Add(e, uint32(bT)+73)) = uint8(gt)
	W = 0
	goto n
aX:
	base.MemoryCopy(m, bV, eZ, e0)
	goto aY
M:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = e6
	e7 = e1
	goto N
aT:
	gx = 1
	*(*uint8)(unsafe.Add(e, uint32(bW)+73)) = uint8(gx)
	W = 0
	goto n
av:
	aB = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aB == l0+24 {
		goto a0
	}
	a6 = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if a6 == 0 {
		goto a1
	}
	if 536870911 < uint32(a6) {
		goto a2
	}
	a7 = 1
	fa = a6 << 2
	aj = a6<<(uint(a7)%32) | base.B2i32(uint32(a7) < uint32(a7<<(uint(0-base.I32_clz(fa-a7))%32)-fa))
O:
	if l0+24 == aB {
		goto a3
	}
	fh = 1
	fi = aj << (uint(fh) % 32)
	m.StepsLeft = h - 1
	fj = Fn1064(m, aB, fi)
	e = m.M
	h = m.StepsLeft
	if fj != 0 {
		fm = fj
		goto P
	}
	b1 = *(*int32)(unsafe.Add(e, uint32(j)))
	if b1&1 == 0 {
		goto a4
	}
	fk = b1 & -2
	gK = *(*int32)(unsafe.Add(e, uint32(fk)+112))
	m.StepsLeft = h - 1
	fl = Fn5610(m, gK, 2, fi, aB, fk)
	e = m.M
	h = m.StepsLeft
	if fl != 0 {
		fm = fl
		goto P
	}
	X = 0
o:
	if X == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	fo = gL
	goto aw
a2:
	bX = *(*int32)(unsafe.Add(e, uint32(j)))
	if bX&1 != 0 {
		goto a5
	}
	gE = 1
	*(*uint8)(unsafe.Add(e, uint32(bX)+74)) = uint8(gE)
	X = 0
	goto o
a0:
	aj = 64
	goto O
a1:
	aj = 1
	goto O
a5:
	m.StepsLeft = h - 1
	Fn6732(m, bX&-2)
	e = m.M
	h = m.StepsLeft
	X = 0
	goto o
Q:
	X = fn
	goto o
a3:
	fb = aj << 1
	m.StepsLeft = h - 1
	fc = Fn1061(m, fb)
	e = m.M
	h = m.StepsLeft
	if fc == 0 {
		goto a6
	}
	ff = aB
	b0 = fc
a7:
	gI = *(*int32)(unsafe.Add(e, uint32(j)+8))
	fg = gI << 1
	if fg != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = b0
	X = 1
	goto o
a6:
	bY = *(*int32)(unsafe.Add(e, uint32(j)))
	if bY&1 == 0 {
		goto ba
	}
	fd = bY & -2
	gG = *(*int32)(unsafe.Add(e, uint32(fd)+112))
	bZ = 0
	m.StepsLeft = h - 1
	fe = Fn5610(m, gG, bZ, fb, bZ, fd)
	e = m.M
	h = m.StepsLeft
	if fe == bZ {
		fn = 0
		goto Q
	}
	gH = *(*int32)(unsafe.Add(e, uint32(j)+4))
	ff = gH
	b0 = fe
	goto a7
ba:
	gF = 1
	*(*uint8)(unsafe.Add(e, uint32(bY)+73)) = uint8(gF)
	X = 0
	goto o
a8:
	base.MemoryCopy(m, b0, ff, fg)
	goto a9
P:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = fm
	fn = fh
	goto Q
a4:
	gJ = 1
	*(*uint8)(unsafe.Add(e, uint32(b1)+73)) = uint8(gJ)
	X = 0
	goto o
y:
	iY = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	iZ = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	if l2 != 0 {
		goto bb
	}
	fJ = 2
bc:
	m.StepsLeft = h - 1
	i0 = Fn3179(m, iY, iZ, fJ, b3)
	e = m.M
	h = m.StepsLeft
	a8 = i0
	goto C
c:
	fC = p << 3
	iP = *(*int32)(unsafe.Add(e, uint32(fC)+uint32(_consts[21])))
	b4 = l2
	fD = b3
	b5 = iP
bd:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	iQ = int32(*(*uint16)(unsafe.Add(e, uint32(b4))))
	iR = int32(*(*uint8)(unsafe.Add(e, uint32(b5))))
	if iQ != iR {
		g = f
		goto a
	}
	fE = 1
	fF = fD - fE
	if fF != 0 {
		b4 = b4 + 2
		fD = fF
		b5 = b5 + fE
		goto bd
	}
	g = fC + 25397712
	goto a
be:
	p = 32
	goto c
b:
	b6 = i<<3 + 25397712
	goto ae
bf:
	i = 51
	goto b
ad:
	iO = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	switch iO - 109 {
	case 0:
		p = 37
		goto c
	case 1:
		goto bg
	default:
		g = f
		goto a
	}
ac:
	iN = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch iN - 105 {
	case 0:
		p = 38
		goto c
	default:
		g = f
		goto a
	case 7:
		goto bh
	}
ab:
	iL = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	fB = iL - 98
	if fB == 0 {
		p = 8
		goto c
	}
	if fB != 12 {
		g = f
		goto a
	}
	iM = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch iM - 99 {
	case 0:
		p = 7
		goto c
	default:
		g = f
		goto a
	case 3:
		goto bi
	}
aa:
	iJ = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch iJ - 100 {
	case 0:
		p = 9
		goto c
	case 1:
		goto bj
	case 2:
		goto bk
	default:
		g = f
		goto a
	case 12:
		goto bl
	}
Z:
	in = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch in - 100 {
	case 0:
		p = 10
		goto c
	case 1:
		goto be
	default:
		g = f
		goto a
	case 5:
		goto bm
	case 12:
		goto bn
	case 14:
		goto bo
	case 15:
		goto bp
	case 16:
		goto bq
	}
Y:
	hD = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	switch hD - 97 {
	case 0:
		goto br
	default:
		g = f
		goto a
	case 2:
		goto bs
	case 4:
		goto bt
	case 8:
		goto bu
	case 11:
		goto bv
	case 13:
		goto bw
	case 14:
		goto bx
	case 18:
		goto by
	}
X:
	hc = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	switch hc - 105 {
	case 0:
		goto bz
	default:
		g = f
		goto a
	case 3:
		goto bA
	case 6:
		goto bB
	case 10:
		goto bC
	case 11:
		goto bD
	case 12:
		goto bE
	}
W:
	g2 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	switch g2 - 114 {
	case 0:
		goto bF
	default:
		g = f
		goto a
	case 2:
		goto bG
	case 5:
		goto bH
	case 7:
		goto bI
	}
V:
	gX = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	switch gX - 102 {
	case 0:
		goto bJ
	default:
		g = f
		goto a
	case 8:
		goto bK
	case 9:
		goto bL
	case 13:
	}
	g1 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if g1 != 97 {
		g = f
		goto a
	}
	i = 43
	goto b
bL:
	g0 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if g0 != 100 {
		g = f
		goto a
	}
	i = 11
	goto b
bK:
	gZ = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if gZ != 105 {
		g = f
		goto a
	}
	i = 17
	goto b
bJ:
	gY = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch gY - 105 {
	case 0:
		i = 16
		goto b
	default:
		g = f
		goto a
	case 6:
		goto bf
	}
bI:
	ha = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if ha != 116 {
		g = f
		goto a
	}
	hb = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hb != 114 {
		g = f
		goto a
	}
	i = 24
	goto b
bH:
	g8 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if g8 != 110 {
		g = f
		goto a
	}
	g9 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g9 != 101 {
		g = f
		goto a
	}
	i = 19
	goto b
bG:
	g6 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g6 != 101 {
		g = f
		goto a
	}
	g7 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch g7 - 103 {
	case 0:
		i = 48
		goto b
	default:
		g = f
		goto a
	case 5:
		goto bM
	case 12:
		goto bN
	}
bF:
	g3 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	fv = g3 - 102
	if fv != 0 {
		goto bO
	}
	g4 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g4 != 111 {
		g = f
		goto a
	}
	i = 14
	goto b
bP:
	g5 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g5 != 97 {
		g = f
		goto a
	}
	i = 27
	goto b
bO:
	if fv == 16 {
		goto bP
	}
	g = f
	goto a
bN:
	i = 52
	goto b
bM:
	i = 49
	goto b
bE:
	hy = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	fw = hy - 101
	if fw != 0 {
		goto bQ
	}
	hz = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hz != 109 {
		g = f
		goto a
	}
	hA = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hA != 110 {
		g = f
		goto a
	}
	i = 36
	goto b
bD:
	ht = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch ht - 109 {
	case 0:
		goto bR
	default:
		g = f
		goto a
	case 10:
		goto bS
	}
bC:
	ho = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	switch ho - 97 {
	case 0:
		goto bT
	default:
		g = f
		goto a
	case 11:
		goto bU
	}
bB:
	hl = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hl != 102 {
		g = f
		goto a
	}
	hm = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hm != 114 {
		g = f
		goto a
	}
	hn = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hn != 109 {
		g = f
		goto a
	}
	i = 47
	goto b
bA:
	hi = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hi != 110 {
		g = f
		goto a
	}
	hj = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hj != 117 {
		g = f
		goto a
	}
	hk = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hk != 108 {
		g = f
		goto a
	}
	i = 2
	goto b
bz:
	hd = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch hd - 116 {
	case 0:
		goto bV
	default:
		g = f
		goto a
	case 2:
	}
	hg = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hg != 100 {
		g = f
		goto a
	}
	hh = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hh != 111 {
		g = f
		goto a
	}
	i = 28
	goto b
bV:
	he = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if he != 115 {
		g = f
		goto a
	}
	hf = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hf != 104 {
		g = f
		goto a
	}
	i = 22
	goto b
bU:
	hr = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hr != 101 {
		g = f
		goto a
	}
	hs = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hs != 101 {
		g = f
		goto a
	}
	i = 12
	goto b
bT:
	hp = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hp != 99 {
		g = f
		goto a
	}
	hq = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hq != 101 {
		g = f
		goto a
	}
	i = 4
	goto b
bS:
	hw = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hw != 104 {
		g = f
		goto a
	}
	hx = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hx != 105 {
		g = f
		goto a
	}
	i = 30
	goto b
bR:
	hu = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hu != 97 {
		g = f
		goto a
	}
	hv = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hv != 101 {
		g = f
		goto a
	}
	i = 50
	goto b
bW:
	hB = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hB != 101 {
		g = f
		goto a
	}
	hC = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hC != 114 {
		g = f
		goto a
	}
	i = 1
	goto b
bQ:
	if fw == 15 {
		goto bW
	}
	g = f
	goto a
by:
	id = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch id - 99 {
	case 0:
		goto bX
	default:
		g = f
		goto a
	case 3:
		goto bY
	}
bx:
	h9 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if h9 != 116 {
		g = f
		goto a
	}
	ia = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if ia != 104 {
		g = f
		goto a
	}
	ib = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ib != 114 {
		g = f
		goto a
	}
	ic = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if ic != 119 {
		g = f
		goto a
	}
	i = 23
	goto b
bw:
	h4 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if h4 != 115 {
		g = f
		goto a
	}
	fy = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if fy != 117 {
		goto bZ
	}
	h7 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h7 != 105 {
		g = f
		goto a
	}
	h8 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if h8 != 103 {
		g = f
		goto a
	}
	i = 26
	goto b
bv:
	hX = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch hX - 119 {
	case 0:
		goto b0
	default:
		g = f
		goto a
	case 2:
		goto b1
	}
bu:
	hT = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hT != 97 {
		g = f
		goto a
	}
	hU = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hU != 119 {
		g = f
		goto a
	}
	hV = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hV != 97 {
		g = f
		goto a
	}
	hW = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hW != 116 {
		g = f
		goto a
	}
	i = 45
	goto b
bt:
	hM = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	fx = hM - 101
	if fx != 0 {
		goto b2
	}
	hN = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hN != 100 {
		g = f
		goto a
	}
	hO = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hO != 114 {
		g = f
		goto a
	}
	hP = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hP != 102 {
		g = f
		goto a
	}
	i = 46
	goto b
bs:
	hI = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hI != 99 {
		g = f
		goto a
	}
	hJ = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hJ != 97 {
		g = f
		goto a
	}
	hK = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hK != 116 {
		g = f
		goto a
	}
	hL = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hL != 104 {
		g = f
		goto a
	}
	i = 5
	goto b
br:
	hE = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hE != 98 {
		g = f
		goto a
	}
	hF = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hF != 114 {
		g = f
		goto a
	}
	hG = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hG != 101 {
		g = f
		goto a
	}
	hH = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hH != 107 {
		g = f
		goto a
	}
	i = 3
	goto b
b3:
	hQ = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hQ != 115 {
		g = f
		goto a
	}
	hR = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hR != 114 {
		g = f
		goto a
	}
	hS = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hS != 112 {
		g = f
		goto a
	}
	i = 35
	goto b
b2:
	if fx == 16 {
		goto b3
	}
	g = f
	goto a
b1:
	h1 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if h1 != 100 {
		g = f
		goto a
	}
	h2 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if h2 != 105 {
		g = f
		goto a
	}
	h3 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h3 != 101 {
		g = f
		goto a
	}
	i = 56
	goto b
b0:
	hY = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hY != 101 {
		g = f
		goto a
	}
	hZ = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hZ != 104 {
		g = f
		goto a
	}
	h0 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h0 != 105 {
		g = f
		goto a
	}
	i = 29
	goto b
bZ:
	if fy != 97 {
		g = f
		goto a
	}
	h5 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h5 != 121 {
		g = f
		goto a
	}
	h6 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if h6 != 99 {
		g = f
		goto a
	}
	i = 44
	goto b
bY:
	ik = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if ik != 101 {
		g = f
		goto a
	}
	il = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if il != 97 {
		g = f
		goto a
	}
	im = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if im == 108 {
		i = f
		goto b
	}
	g = f
	goto a
bX:
	ie = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	switch ie - 115 {
	case 0:
		goto b4
	case 1:
	default:
		g = f
		goto a
	}
	ii = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ii != 110 {
		g = f
		goto a
	}
	ij = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if ij != 111 {
		g = f
		goto a
	}
	i = 6
	goto b
b4:
	ig = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ig != 97 {
		g = f
		goto a
	}
	ih = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if ih != 108 {
		g = f
		goto a
	}
	i = 33
	goto b
bq:
	iA = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+10)))
	fz = iA - 102
	if fz != 0 {
		goto b5
	}
	iB = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if iB != 111 {
		g = f
		goto a
	}
	iC = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iC != 121 {
		g = f
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iD != 112 {
		g = f
		goto a
	}
	iE = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if iE != 101 {
		g = f
		goto a
	}
	i = 25
	goto b
bp:
	io = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	switch io - 114 {
	case 0:
		goto b6
	default:
		g = f
		goto a
	case 2:
		goto b7
	}
bo:
	p = 20
	goto c
bn:
	p = 42
	goto c
bm:
	p = 31
	goto c
b7:
	it = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+10)))
	switch it - 99 {
	case 0:
		goto b8
	default:
		g = f
		goto a
	case 5:
		goto b9
	}
b6:
	ip = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+10)))
	if ip != 101 {
		g = f
		goto a
	}
	iq = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iq != 111 {
		g = f
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ir != 117 {
		g = f
		goto a
	}
	is = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if is != 99 {
		g = f
		goto a
	}
	i = 54
	goto b
b9:
	ix = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if ix != 99 {
		g = f
		goto a
	}
	iy = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iy != 119 {
		g = f
		goto a
	}
	iz = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iz != 105 {
		g = f
		goto a
	}
	i = 21
	goto b
b8:
	iu = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if iu != 105 {
		g = f
		goto a
	}
	iv = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iv != 116 {
		g = f
		goto a
	}
	iw = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iw != 97 {
		g = f
		goto a
	}
	i = 53
	goto b
ca:
	iF = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if iF != 101 {
		g = f
		goto a
	}
	iG = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iG != 97 {
		g = f
		goto a
	}
	iH = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iH != 114 {
		g = f
		goto a
	}
	iI = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if iI != 103 {
		g = f
		goto a
	}
	i = 55
	goto b
b5:
	if fz == 14 {
		goto ca
	}
	g = f
	goto a
bl:
	iK = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	fA = iK - 97
	if fA == 0 {
		p = 39
		goto c
	}
	if fA != 17 {
		g = f
		goto a
	}
	p = 40
	goto c
bk:
	p = 13
	goto c
bj:
	p = 34
	goto c
bi:
	p = 15
	goto c
bh:
	p = 41
	goto c
bg:
	p = 18
	goto c
bb:
	fJ = l2
	goto bc
am:
	fL = 18
	*(*uint8)(unsafe.Add(e, uint32(ak))) = uint8(fL)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(fL)
	i4 = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	i5 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	i6 = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int32)(unsafe.Add(e, uint32(ak)+16)) = a8
	*(*int64)(unsafe.Add(e, uint32(ak)+4)) = base.I64_extend_i32_u(i4+int32(uint32(i5-i6)>>1))<<32 | fO
	a9 = b8
	goto s
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	e := m.M
	var fP, aE, b9, ca, O, P, ba, Q, cb, fQ, cc, b, q, u, al, bb int32
	var cd, ce, cf, am, aF, cg, bc, bd, ch, ci, cj, ck, cl, cm, be, cn int32
	var bf, co, cp, cq, cr, R, E, an, F, aG, Y, cs, y, ct, aH, cu int32
	var cv, k, Z, cw, cx, cy, cz, bg, cA, cB, cC, cD, bh, cE, aI, cF int32
	var bi, cG, cH, cI, cJ, cK, bj, fR, aJ, fS, fT, fU, fV, fW, cL, cM int32
	var cN, cO, cP, d, r, v, ao, bk, cQ, cR, cS, ap, aK, cT, bl, bm int32
	var cU, cV, cW, cX, cY, cZ, bn, c0, bo, c1, c2, c3, c4, S, G, aq int32
	var H, aL, aa, c5, z, c6, aM, c7, c8, l, ab, c9, da, db, dc, bp int32
	var dd, de, df, dg, bq, dh, aN, di, br, dj, dk, dl, dm, dn, bs, fX int32
	var aO, fY, fZ, f0, do, dp, dq, f1, aP, aQ, dr, ac, ds, f2, A, f3 int32
	var dt, j, ar, bt, du, bu, B, f4, f5, as, aR, aS, dv, bv, f6, ad int32
	var dw, dx, bw, f7, dy, f8, bx, dz, f9, dA, by, ga, dB, dC, dD, dE int32
	var bz, gb, dF, gc, dG, dH, dI, T, gd, dJ, ge, gf, a, s, w, at int32
	var bA, dK, dL, dM, au, aT, dN, bB, bC, dO, dP, dQ, dR, dS, dT, bD int32
	var dU, bE, dV, dW, dX, dY, U, I, av, J, aU, ae, dZ, C, d0, aV int32
	var d1, d2, n, af, d3, d4, d5, d6, bF, d7, d8, d9, ea, bG, eb, aW int32
	var ec, bH, ed, ee, ef, eg, eh, bI, gg, gh, gi, c, t, x, aw, bJ int32
	var ei, ej, ek, ax, aX, el, bK, bL, em, en, eo, ep, eq, er, bM, es int32
	var bN, et, eu, ev, ew, V, K, ay, L, aY, ag, ex, D, ey, aZ, ez int32
	var eA, o, ah, eB, eC, eD, eE, bO, eF, eG, eH, eI, bP, eJ, a0, eK int32
	var bQ, eL, eM, eN, eO, eP, bR, az, a1, gj, gk, gl, a2, gm, gn, gp int32
	var N, eQ, gq, eR, eS, eT, gr, aA, a3, a4, eU, bS, gs, ai, eV, eW int32
	var bT, gt, eX, gu, bU, eY, gv, eZ, bV, gw, e0, e1, e2, e3, bW, gx int32
	var e4, gy, e5, e6, e7, W, gz, e8, gA, e9, gB, gC, a5, gD, aB, a6 int32
	var a7, fa, bX, gE, aj, fb, fc, bY, gF, fd, gG, bZ, fe, gH, ff, b0 int32
	var gI, fg, fh, fi, fj, b1, gJ, fk, gK, fl, fm, fn, X, gL, fo, gM int32
	var gN, gO, fp, fq, fr, fs, ft, gP, fu, gQ, b2, gR, gS, gT, gU, gV int32
	var gW, b3, f, gX, gY, gZ, g0, g1, g2, g3, fv, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, fw, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, fx, hN, hO, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, fy, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, fz, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, fA, iL, fB, iM, iN, iO, i, p, fC int32
	var iP, b4, fD, b5, iQ, iR, fE, fF, g, b6, fG, aC, iS, iT, b7, iU int32
	var fH, fI, iV, iW, iX, iY, iZ, fJ, i0, a8, aD, i1, i2, b8, i3, fK int32
	var ak, fL, i4, i5, i6, fM, i7, i8, i9, fN, ja, jb, a9 int32
	var fO int64
	fP = m.G0
	aE = fP - 16
	m.G0 = aE
	b9 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	ca = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(ca) <= uint32(b9) {
		ac = l3
		goto p
	}
	O = l3
	P = b9
	ba = ca
R:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	Q = int32(*(*uint16)(unsafe.Add(e, uint32(P))))
	if uint32(Q) <= 127 {
		goto S
	}
	if uint32(ba) <= uint32(P) {
		ac = O
		goto p
	}
	if Q&64512 != 55296 {
		goto r
	}
	cN = P + 2
	if uint32(ba) <= uint32(cN) {
		goto r
	}
	cO = int32(*(*uint16)(unsafe.Add(e, uint32(cN))))
	if cO&64512 != 56320 {
		goto r
	}
	cP = 10
	d = Q<<(uint(cP)%32) + cO - 56613888
	if base.B2i32(uint32(d-70475) < 3)|base.B2i32(uint32(d-70471) < 2)|(base.B2i32(uint32(d-70459) < uint32(cP))|base.B2i32(uint32(d-70453) < 5)) != 0 {
		goto d
	}
	r = d & -2
	if base.B2i32(r == 70450)|base.B2i32(uint32(d-70442) < 7)|(base.B2i32(uint32(d-70419) < 22)|base.B2i32(uint32(d-70415) < 2))|base.B2i32(uint32(d-70405) < 8) != 0 {
		goto d
	}
	v = d & -4
	ao = 10
	bk = 4
	cQ = 18
	cR = 23
	cS = 22
	if base.B2i32(v == 70400)|base.B2i32(uint32(d-70384) < uint32(ao))|(base.B2i32(uint32(d-70320) < 59)|base.B2i32(uint32(d-70303) < uint32(ao)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < uint32(bk))|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < 7)))|(base.B2i32(uint32(d-70206) < uint32(bk))|base.B2i32(uint32(d-70163) < 37)|(base.B2i32(d == 70108)|base.B2i32(uint32(d-70144) < uint32(cQ)))|(base.B2i32(uint32(d-70094) < 13)|base.B2i32(uint32(d-70089) < uint32(bk))|(base.B2i32(d == 70006)|base.B2i32(uint32(d-70016) < 69))))|(base.B2i32(v == 69956)|base.B2i32(uint32(d-69968) < 36)|(base.B2i32(uint32(d-69942) < uint32(ao))|base.B2i32(uint32(d-69888) < 53))|(base.B2i32(uint32(d-69872) < uint32(ao))|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69826)|base.B2i32(uint32(d-69759) < 60)))|(base.B2i32(uint32(d-69734) < 16)|base.B2i32(uint32(d-69632) < 71)|(base.B2i32(uint32(d-69600) < uint32(cR))|base.B2i32(uint32(d-69552) < 21))|(base.B2i32(uint32(d-69488) < uint32(cS))|base.B2i32(uint32(d-69424) < 33)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69370) < 35)))))|(base.B2i32(r == 69296)|base.B2i32(uint32(d-69314) < 6)|(base.B2i32(uint32(d-69291) < 2)|base.B2i32(uint32(d-69248) < 42))|(base.B2i32(uint32(d-68975) < uint32(cR))|base.B2i32(uint32(d-68969) < 5)|(base.B2i32(uint32(d-68928) < 38)|base.B2i32(uint32(d-68912) < uint32(ao))))|(base.B2i32(uint32(d-68864) < 40)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < uint32(cQ)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < uint32(cS))|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < 30))))) != 0 {
		goto d
	}
	ap = d & -8
	aK = 29
	cT = 3
	bl = 2
	bm = 26
	cU = 22
	cV = 19
	cW = 23
	cX = 6
	cY = 52
	cZ = 7
	bn = 15
	c0 = 11
	bo = 36
	c1 = 30
	if base.B2i32(ap == 68288)|base.B2i32(uint32(d-68224) < uint32(aK))|(base.B2i32(d == 68159)|base.B2i32(uint32(d-68192) < uint32(aK)))|(base.B2i32(uint32(d-68152) < uint32(cT))|base.B2i32(uint32(d-68121) < uint32(aK))|(base.B2i32(uint32(d-68117) < uint32(cT))|base.B2i32(uint32(d-68108) < 8)))|(base.B2i32(v == 68096)|base.B2i32(uint32(d-68101) < uint32(bl))|(base.B2i32(r == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(bm))|base.B2i32(uint32(d-67872) < uint32(bm))|(base.B2i32(r == 67828)|base.B2i32(uint32(d-67840) < uint32(cU)))))|(base.B2i32(uint32(d-67808) < uint32(cV))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(cW))|base.B2i32(uint32(d-67647) < uint32(cW)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(bl))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44)))|(base.B2i32(uint32(d-67584) < uint32(cX))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(cX)))|(base.B2i32(ap == 67424)|base.B2i32(uint32(d-67392) < uint32(cU))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(cY))))))|(base.B2i32(uint32(d-67003) < uint32(bl))|base.B2i32(uint32(d-66995) < uint32(cZ))|(base.B2i32(uint32(d-66979) < uint32(bn))|base.B2i32(uint32(d-66967) < uint32(c0)))|(base.B2i32(r == 66964)|base.B2i32(uint32(d-66956) < uint32(cZ))|(base.B2i32(uint32(d-66940) < uint32(bn))|base.B2i32(uint32(d-66928) < uint32(c0))))|(base.B2i32(uint32(d-66864) < uint32(cY))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(bo))|base.B2i32(uint32(d-66736) < uint32(bo)))|(base.B2i32(uint32(d-66720) < 10)|base.B2i32(uint32(d-66560) < 158)|(base.B2i32(ap == 66504)|base.B2i32(uint32(d-66513) < 5))))|(base.B2i32(uint32(d-66464) < uint32(bo))|base.B2i32(uint32(d-66432) < uint32(c1))|(base.B2i32(uint32(d-66384) < 43)|base.B2i32(uint32(d-66349) < uint32(c1)))|(base.B2i32(d&-32 == 66304)|base.B2i32(d == 66272)|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < uint32(aK))))|(base.B2i32(d == 66045)|base.B2i32(uint32(d-65856) < 53)|(base.B2i32(uint32(d-65664) < 123)|base.B2i32(uint32(d-65616) < 14))|(base.B2i32(r == 65596)|base.B2i32(uint32(d-65599) < uint32(bn))|(base.B2i32(uint32(d-65576) < uint32(cV))|base.B2i32(uint32(d-65536) < 12))))))|base.B2i32(uint32(d-65549) < uint32(bm)) != 0 {
		goto d
	}
	switch d - 70480 {
	case 0, 7:
		goto h
	default:
	}
	if uint32(d-70528) < 10 {
		goto d
	}
	c2 = d - 70493
	if base.B2i32(uint32(c2) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(c2))%64)))&1) != 0 {
		goto h
	}
	if base.B2i32(uint32(d-70544) < 38)|base.B2i32(uint32(d-70583) < 10) != 0 {
		goto d
	}
	switch d - 70594 {
	case 0, 3:
		goto h
	default:
	}
	c3 = 50
	c4 = 55
	S = 8
	G = 25
	aq = 31
	H = 7
	aL = 5
	aa = 4
	c5 = 65
	z = 2
	c6 = 3
	aM = 6
	c7 = 23
	c8 = 46
	l = 10
	ab = 9
	c9 = 17
	da = 57
	db = 75
	dc = 45
	bp = 30
	dd = 22
	de = 44
	df = 74
	if base.B2i32(uint32(d-121403) < uint32(c3))|base.B2i32(uint32(d-121344) < uint32(c4))|(base.B2i32(uint32(d-120782) < uint32(c3))|base.B2i32(uint32(d-120772) < uint32(S)))|(base.B2i32(uint32(d-120746) < uint32(G))|base.B2i32(uint32(d-120714) < uint32(aq))|(base.B2i32(uint32(d-120688) < uint32(G))|base.B2i32(uint32(d-120656) < uint32(aq))))|(base.B2i32(uint32(d-120630) < uint32(G))|base.B2i32(uint32(d-120598) < uint32(aq))|(base.B2i32(uint32(d-120572) < uint32(G))|base.B2i32(uint32(d-120540) < uint32(aq)))|(base.B2i32(uint32(d-120514) < uint32(G))|base.B2i32(uint32(d-120488) < uint32(G))|(base.B2i32(uint32(d-120146) < 340)|base.B2i32(uint32(d-120138) < uint32(H)))))|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120128) < uint32(aL))|(base.B2i32(uint32(d-120123) < uint32(aa))|base.B2i32(uint32(d-120094) < 28))|(base.B2i32(uint32(d-120086) < uint32(H))|base.B2i32(uint32(d-120077) < uint32(S))|(base.B2i32(uint32(d-120071) < uint32(aa))|base.B2i32(uint32(d-120005) < uint32(c5))))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119997) < uint32(H))|(base.B2i32(uint32(d-119982) < 12)|base.B2i32(uint32(d-119977) < uint32(aa)))|(base.B2i32(d == 119970)|base.B2i32(uint32(d-119973) < uint32(z))|(base.B2i32(r == 119966)|base.B2i32(uint32(d-119894) < 71)))))|(base.B2i32(uint32(d-119808) < 85)|base.B2i32(uint32(d-119362) < uint32(c6))|(base.B2i32(uint32(d-119210) < uint32(aa))|base.B2i32(uint32(d-119173) < uint32(H)))|(base.B2i32(uint32(d-119163) < uint32(S))|base.B2i32(uint32(d-119149) < uint32(aM))|(base.B2i32(uint32(d-119141) < uint32(aL))|base.B2i32(uint32(d-118576) < uint32(c7))))|(base.B2i32(uint32(d-118528) < uint32(c8))|base.B2i32(uint32(d-118000) < uint32(l))|(base.B2i32(uint32(d-113821) < uint32(z))|base.B2i32(uint32(d-113808) < uint32(l)))|(base.B2i32(uint32(d-113792) < uint32(ab))|base.B2i32(uint32(d-113776) < 13)|(base.B2i32(uint32(d-113664) < 107)|base.B2i32(uint32(d-110960) < 396))))|(base.B2i32(v == 110948)|base.B2i32(d == 110933)|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110928) < uint32(c6)))|(base.B2i32(uint32(d-110592) < 291)|base.B2i32(uint32(d-110589) < uint32(z))|(base.B2i32(v == 110576)|base.B2i32(uint32(d-110581) < uint32(H))))|(base.B2i32(uint32(d-101760) < 115)|base.B2i32(uint32(d-101631) < 32)|(base.B2i32(uint32(d-94208) < 7382)|base.B2i32(uint32(d-94192) < uint32(H)))|(base.B2i32(r == 94176)|base.B2i32(uint32(d-94179) < uint32(z))|(base.B2i32(uint32(d-94095) < uint32(c9))|base.B2i32(uint32(d-94031) < uint32(da)))))))|(base.B2i32(uint32(d-93952) < uint32(db))|base.B2i32(uint32(d-93883) < uint32(G))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93856) < uint32(G)))|(base.B2i32(uint32(d-93552) < uint32(l))|base.B2i32(uint32(d-93504) < uint32(dc))|(base.B2i32(uint32(d-93053) < 19)|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(v == 92992)|base.B2i32(uint32(d-93008) < uint32(l))|(base.B2i32(uint32(d-92928) < uint32(c4))|base.B2i32(uint32(d-92912) < uint32(aL)))|(base.B2i32(uint32(d-92880) < uint32(bp))|base.B2i32(uint32(d-92864) < uint32(l))|(base.B2i32(uint32(d-92784) < 79)|base.B2i32(uint32(d-92768) < uint32(l)))))|(base.B2i32(uint32(d-92736) < uint32(aq))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < 58)|base.B2i32(uint32(d-82944) < 583))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78912) < uint32(dd))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97)))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922))|(base.B2i32(uint32(d-73552) < 11)|base.B2i32(uint32(d-73534) < uint32(aL))|(base.B2i32(uint32(d-73490) < 41)|base.B2i32(uint32(d-73472) < uint32(c9))))))|(base.B2i32(uint32(d-73440) < uint32(c7))|base.B2i32(uint32(d-73184) < uint32(l))|(base.B2i32(uint32(d-73136) < uint32(de))|base.B2i32(uint32(d-73120) < uint32(l)))|(base.B2i32(r == 73104)|base.B2i32(uint32(d-73107) < uint32(aM))|(base.B2i32(uint32(d-73066) < 37)|base.B2i32(uint32(d-73063) < uint32(z))))|(base.B2i32(uint32(d-73056) < uint32(aM))|base.B2i32(uint32(d-73040) < uint32(l))|(base.B2i32(r == 73020)|base.B2i32(uint32(d-73023) < uint32(ab)))|(base.B2i32(d == 73018)|base.B2i32(uint32(d-72971) < uint32(de))|(base.B2i32(r == 72968)|base.B2i32(uint32(d-72960) < uint32(H)))))|(base.B2i32(uint32(d-72873) < 14)|base.B2i32(uint32(d-72850) < uint32(dd))|(base.B2i32(uint32(d-72818) < uint32(bp))|base.B2i32(uint32(d-72784) < uint32(l)))|(base.B2i32(uint32(d-72760) < uint32(ab))|base.B2i32(uint32(d-72714) < uint32(dc))|(base.B2i32(uint32(d-72704) < uint32(ab))|base.B2i32(uint32(d-72688) < uint32(l))))|(base.B2i32(ap == 72544)|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|(base.B2i32(d == 72263)|base.B2i32(uint32(d-72272) < uint32(df))|(base.B2i32(uint32(d-72192) < 63)|base.B2i32(uint32(d-72163) < uint32(z))))))))|(base.B2i32(uint32(d-72154) < uint32(S))|base.B2i32(uint32(d-72106) < uint32(c8))|(base.B2i32(ap == 72096)|base.B2i32(uint32(d-72016) < uint32(l)))|(base.B2i32(uint32(d-71995) < uint32(ab))|base.B2i32(uint32(d-71991) < uint32(z))|(base.B2i32(uint32(d-71960) < uint32(bp))|base.B2i32(uint32(d-71957) < uint32(z))))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71948) < uint32(S))|(base.B2i32(uint32(d-71935) < uint32(S))|base.B2i32(uint32(d-71840) < uint32(df)))|(base.B2i32(uint32(d-71680) < 59)|base.B2i32(uint32(d-71488) < uint32(H))|(base.B2i32(uint32(d-71472) < uint32(l))|base.B2i32(uint32(d-71453) < 15))))|(base.B2i32(uint32(d-71424) < 27)|base.B2i32(uint32(d-71376) < 20)|(base.B2i32(uint32(d-71360) < uint32(l))|base.B2i32(uint32(d-71296) < uint32(da)))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71248) < uint32(l))|(base.B2i32(uint32(d-71168) < uint32(c5))|base.B2i32(uint32(d-71128) < uint32(aM))))|(base.B2i32(uint32(d-71096) < uint32(ab))|base.B2i32(uint32(d-71040) < 54)|(base.B2i32(d == 70855)|base.B2i32(uint32(d-70864) < uint32(l)))|(base.B2i32(uint32(d-70784) < 70)|base.B2i32(uint32(d-70750) < uint32(aa))|(base.B2i32(uint32(d-70736) < uint32(l))|base.B2i32(uint32(d-70656) < uint32(db))))))|(base.B2i32(uint32(d-70625) < uint32(z))|base.B2i32(uint32(d-70599) < uint32(aa))|base.B2i32(uint32(d-70604) < uint32(S)))) != 0 {
		goto d
	}
	dg = d - 121461
	if base.B2i32(dg == 0)|base.B2i32(dg == 15) != 0 {
		goto h
	}
	bq = 2
	dh = 10
	aN = 7
	di = 15
	br = 31
	dj = 5
	if base.B2i32(uint32(d-126497) < uint32(bq))|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(v == 126464)|base.B2i32(uint32(d-125264) < uint32(dh)))|(base.B2i32(uint32(d-125184) < 76)|base.B2i32(uint32(d-125136) < uint32(aN))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < uint32(di))))|(base.B2i32(v == 124904)|base.B2i32(uint32(d-124909) < uint32(bq))|(base.B2i32(r == 124670)|base.B2i32(uint32(d-124896) < uint32(aN)))|(base.B2i32(uint32(d-124640) < 22)|base.B2i32(uint32(d-124608) < uint32(br))|(base.B2i32(uint32(d-124368) < 43)|base.B2i32(uint32(d-124112) < 42))))|(base.B2i32(uint32(d-123584) < 58)|base.B2i32(uint32(d-123536) < uint32(br))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123200) < uint32(dh)))|(base.B2i32(uint32(d-123184) < 14)|base.B2i32(uint32(d-123136) < 45)|(base.B2i32(d == 123023)|base.B2i32(uint32(d-122928) < 62)))|(base.B2i32(uint32(d-122918) < uint32(dj))|base.B2i32(uint32(d-122915) < uint32(bq))|(base.B2i32(uint32(d-122907) < uint32(aN))|base.B2i32(uint32(d-122888) < 17))|(base.B2i32(uint32(d-122880) < uint32(aN))|base.B2i32(uint32(d-122661) < 6)|(base.B2i32(uint32(d-122624) < uint32(br))|base.B2i32(uint32(d-121499) < uint32(dj))))))|base.B2i32(uint32(d-121505) < uint32(di)) != 0 {
		goto d
	}
	switch d - 126500 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(v == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto d
	}
	dk = d - 126521
	if base.B2i32(uint32(dk) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(dk))%64)))&1) != 0 {
		goto h
	}
	dl = 10
	dm = 17
	dn = 4
	if base.B2i32(uint32(d-201552) < 8490)|base.B2i32(uint32(d-196608) < 4939)|(base.B2i32(uint32(d-194560) < 542)|base.B2i32(uint32(d-191472) < 622))|(base.B2i32(uint32(d-183984) < 7473)|base.B2i32(uint32(d-178208) < 5774)|(base.B2i32(uint32(d-173824) < 4382)|base.B2i32(uint32(d-131072) < 42720)))|(base.B2i32(uint32(d-130032) < uint32(dl))|base.B2i32(uint32(d-126635) < uint32(dm))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3))|(base.B2i32(uint32(d-126603) < uint32(dm))|base.B2i32(uint32(d-126592) < uint32(dl))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(dn)))))|(base.B2i32(v == 126580)|base.B2i32(uint32(d-126572) < 7)|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(dn)))) != 0 {
		goto d
	}
	if uint32(d-126561) < 2 {
		goto h
	}
	bs = base.B2i32(uint32(d-917760) < 240)
w:
	if bs == 0 {
		ac = O
		goto p
	}
	fX = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	do = fX
	dp = 2
T:
	dq = do + dp<<1
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = dq
	aP = O
	aQ = dq
x:
	dr = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(aQ) < uint32(dr) {
		O = aP
		P = aQ
		ba = dr
		goto R
	}
	ac = aP
p:
	if ac == 1 {
		goto U
	}
	gW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	b3 = (gW - l2) >> 1
	if l4 != 0 {
		goto y
	}
	f = 0
	switch b3 - 2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	default:
		g = f
	}
a:
	b6 = g
ae:
	if b6 == 0 {
		goto y
	}
	fG = int32(*(*uint8)(unsafe.Add(e, uint32(b6)+4)))
	aC = l0 - 936
	iS = int32(*(*uint8)(unsafe.Add(e, uint32(aC)+764)))
	iT = iS | 2
	*(*uint8)(unsafe.Add(e, uint32(aC)+764)) = uint8(iT)
	b7 = 1
	iU = *(*int32)(unsafe.Add(e, uint32(aC)+752))
	fH = (iU + b7) & 3
	*(*int32)(unsafe.Add(e, uint32(aC)+752)) = fH
	fI = aC + fH<<5
	*(*uint8)(unsafe.Add(e, uint32(fI)+624)) = uint8(fG)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(fG)
	iV = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	iW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	iX = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int64)(unsafe.Add(e, uint32(fI)+628)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(iV+int32(uint32(iW-iX)>>(uint(b7)%32)))<<32
	a9 = b7
s:
	m.G0 = aE + 16
	m.StepsLeft = h
	return a9
t:
	f1 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	aP = 1
	aQ = f1
	goto x
S:
	cb = P + 2
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = cb
	fQ = int32(*(*uint8)(unsafe.Add(e, uint32(Q)+uint32(_consts[19]))))
	if fQ != 0 {
		goto af
	}
	if Q == 92 {
		goto ag
	}
	cM = P
ah:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = cM
	ac = O
	goto p
af:
	aP = O
	aQ = cb
	goto x
ag:
	m.StepsLeft = h - 1
	cc = Fn11133(m, l0+4, aE+12, 940, 176)
	e = m.M
	h = m.StepsLeft
	if cc != 0 {
		goto ai
	}
	fW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cL = fW
aj:
	cM = cL - 2
	goto ah
ai:
	b = *(*int32)(unsafe.Add(e, uint32(aE)+12))
	if 65536 <= uint32(b) {
		goto ak
	}
	if uint32(b) <= 127 {
		goto al
	}
	aJ = 6
	fS = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(b)>>(uint(aJ)%32)))+uint32(_consts[12]))))
	fT = int32(*(*uint8)(unsafe.Add(e, uint32(b&63|fS<<(uint(aJ)%32))+uint32(_consts[13]))))
	fU = int32(*(*uint8)(unsafe.Add(e, uint32(fT*aJ)+uint32(_consts[20]))))
	if fU&aJ != 0 {
		goto t
	}
z:
	fV = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cL = fV - cc<<1
	goto aj
ak:
	if base.B2i32(uint32(b-70475) < 3)|base.B2i32(uint32(b-70471) < 2)|(base.B2i32(uint32(b-70459) < 10)|base.B2i32(uint32(b-70453) < 5)) != 0 {
		goto e
	}
	q = b & -2
	if base.B2i32(q == 70450)|base.B2i32(uint32(b-70442) < 7)|(base.B2i32(uint32(b-70419) < 22)|base.B2i32(uint32(b-70415) < 2))|base.B2i32(uint32(b-70405) < 8) != 0 {
		goto e
	}
	u = b & -4
	al = 10
	bb = 4
	cd = 18
	ce = 23
	cf = 22
	if base.B2i32(u == 70400)|base.B2i32(uint32(b-70384) < uint32(al))|(base.B2i32(uint32(b-70320) < 59)|base.B2i32(uint32(b-70303) < uint32(al)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < uint32(bb))|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < 7)))|(base.B2i32(uint32(b-70206) < uint32(bb))|base.B2i32(uint32(b-70163) < 37)|(base.B2i32(b == 70108)|base.B2i32(uint32(b-70144) < uint32(cd)))|(base.B2i32(uint32(b-70094) < 13)|base.B2i32(uint32(b-70089) < uint32(bb))|(base.B2i32(b == 70006)|base.B2i32(uint32(b-70016) < 69))))|(base.B2i32(u == 69956)|base.B2i32(uint32(b-69968) < 36)|(base.B2i32(uint32(b-69942) < uint32(al))|base.B2i32(uint32(b-69888) < 53))|(base.B2i32(uint32(b-69872) < uint32(al))|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69826)|base.B2i32(uint32(b-69759) < 60)))|(base.B2i32(uint32(b-69734) < 16)|base.B2i32(uint32(b-69632) < 71)|(base.B2i32(uint32(b-69600) < uint32(ce))|base.B2i32(uint32(b-69552) < 21))|(base.B2i32(uint32(b-69488) < uint32(cf))|base.B2i32(uint32(b-69424) < 33)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69370) < 35)))))|(base.B2i32(q == 69296)|base.B2i32(uint32(b-69314) < 6)|(base.B2i32(uint32(b-69291) < 2)|base.B2i32(uint32(b-69248) < 42))|(base.B2i32(uint32(b-68975) < uint32(ce))|base.B2i32(uint32(b-68969) < 5)|(base.B2i32(uint32(b-68928) < 38)|base.B2i32(uint32(b-68912) < uint32(al))))|(base.B2i32(uint32(b-68864) < 40)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < uint32(cd)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < uint32(cf))|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < 30))))) != 0 {
		goto e
	}
	am = b & -8
	aF = 29
	cg = 3
	bc = 2
	bd = 26
	ch = 22
	ci = 19
	cj = 23
	ck = 6
	cl = 52
	cm = 7
	be = 15
	cn = 11
	bf = 36
	co = 30
	if base.B2i32(am == 68288)|base.B2i32(uint32(b-68224) < uint32(aF))|(base.B2i32(b == 68159)|base.B2i32(uint32(b-68192) < uint32(aF)))|(base.B2i32(uint32(b-68152) < uint32(cg))|base.B2i32(uint32(b-68121) < uint32(aF))|(base.B2i32(uint32(b-68117) < uint32(cg))|base.B2i32(uint32(b-68108) < 8)))|(base.B2i32(u == 68096)|base.B2i32(uint32(b-68101) < uint32(bc))|(base.B2i32(q == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(bd))|base.B2i32(uint32(b-67872) < uint32(bd))|(base.B2i32(q == 67828)|base.B2i32(uint32(b-67840) < uint32(ch)))))|(base.B2i32(uint32(b-67808) < uint32(ci))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(cj))|base.B2i32(uint32(b-67647) < uint32(cj)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(bc))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44)))|(base.B2i32(uint32(b-67584) < uint32(ck))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(ck)))|(base.B2i32(am == 67424)|base.B2i32(uint32(b-67392) < uint32(ch))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(cl))))))|(base.B2i32(uint32(b-67003) < uint32(bc))|base.B2i32(uint32(b-66995) < uint32(cm))|(base.B2i32(uint32(b-66979) < uint32(be))|base.B2i32(uint32(b-66967) < uint32(cn)))|(base.B2i32(q == 66964)|base.B2i32(uint32(b-66956) < uint32(cm))|(base.B2i32(uint32(b-66940) < uint32(be))|base.B2i32(uint32(b-66928) < uint32(cn))))|(base.B2i32(uint32(b-66864) < uint32(cl))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(bf))|base.B2i32(uint32(b-66736) < uint32(bf)))|(base.B2i32(uint32(b-66720) < 10)|base.B2i32(uint32(b-66560) < 158)|(base.B2i32(am == 66504)|base.B2i32(uint32(b-66513) < 5))))|(base.B2i32(uint32(b-66464) < uint32(bf))|base.B2i32(uint32(b-66432) < uint32(co))|(base.B2i32(uint32(b-66384) < 43)|base.B2i32(uint32(b-66349) < uint32(co)))|(base.B2i32(b&-32 == 66304)|base.B2i32(b == 66272)|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < uint32(aF))))|(base.B2i32(b == 66045)|base.B2i32(uint32(b-65856) < 53)|(base.B2i32(uint32(b-65664) < 123)|base.B2i32(uint32(b-65616) < 14))|(base.B2i32(q == 65596)|base.B2i32(uint32(b-65599) < uint32(be))|(base.B2i32(uint32(b-65576) < uint32(ci))|base.B2i32(uint32(b-65536) < 12))))))|base.B2i32(uint32(b-65549) < uint32(bd)) != 0 {
		goto e
	}
	switch b - 70480 {
	case 0, 7:
		goto i
	default:
	}
	if uint32(b-70528) < 10 {
		goto e
	}
	cp = b - 70493
	if base.B2i32(uint32(cp) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(cp))%64)))&1) != 0 {
		goto i
	}
	if base.B2i32(uint32(b-70544) < 38)|base.B2i32(uint32(b-70583) < 10) != 0 {
		goto e
	}
	switch b - 70594 {
	case 0, 3:
		goto i
	default:
	}
	cq = 50
	cr = 55
	R = 8
	E = 25
	an = 31
	F = 7
	aG = 5
	Y = 4
	cs = 65
	y = 2
	ct = 3
	aH = 6
	cu = 23
	cv = 46
	k = 10
	Z = 9
	cw = 17
	cx = 57
	cy = 75
	cz = 45
	bg = 30
	cA = 22
	cB = 44
	cC = 74
	if base.B2i32(uint32(b-121403) < uint32(cq))|base.B2i32(uint32(b-121344) < uint32(cr))|(base.B2i32(uint32(b-120782) < uint32(cq))|base.B2i32(uint32(b-120772) < uint32(R)))|(base.B2i32(uint32(b-120746) < uint32(E))|base.B2i32(uint32(b-120714) < uint32(an))|(base.B2i32(uint32(b-120688) < uint32(E))|base.B2i32(uint32(b-120656) < uint32(an))))|(base.B2i32(uint32(b-120630) < uint32(E))|base.B2i32(uint32(b-120598) < uint32(an))|(base.B2i32(uint32(b-120572) < uint32(E))|base.B2i32(uint32(b-120540) < uint32(an)))|(base.B2i32(uint32(b-120514) < uint32(E))|base.B2i32(uint32(b-120488) < uint32(E))|(base.B2i32(uint32(b-120146) < 340)|base.B2i32(uint32(b-120138) < uint32(F)))))|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120128) < uint32(aG))|(base.B2i32(uint32(b-120123) < uint32(Y))|base.B2i32(uint32(b-120094) < 28))|(base.B2i32(uint32(b-120086) < uint32(F))|base.B2i32(uint32(b-120077) < uint32(R))|(base.B2i32(uint32(b-120071) < uint32(Y))|base.B2i32(uint32(b-120005) < uint32(cs))))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119997) < uint32(F))|(base.B2i32(uint32(b-119982) < 12)|base.B2i32(uint32(b-119977) < uint32(Y)))|(base.B2i32(b == 119970)|base.B2i32(uint32(b-119973) < uint32(y))|(base.B2i32(q == 119966)|base.B2i32(uint32(b-119894) < 71)))))|(base.B2i32(uint32(b-119808) < 85)|base.B2i32(uint32(b-119362) < uint32(ct))|(base.B2i32(uint32(b-119210) < uint32(Y))|base.B2i32(uint32(b-119173) < uint32(F)))|(base.B2i32(uint32(b-119163) < uint32(R))|base.B2i32(uint32(b-119149) < uint32(aH))|(base.B2i32(uint32(b-119141) < uint32(aG))|base.B2i32(uint32(b-118576) < uint32(cu))))|(base.B2i32(uint32(b-118528) < uint32(cv))|base.B2i32(uint32(b-118000) < uint32(k))|(base.B2i32(uint32(b-113821) < uint32(y))|base.B2i32(uint32(b-113808) < uint32(k)))|(base.B2i32(uint32(b-113792) < uint32(Z))|base.B2i32(uint32(b-113776) < 13)|(base.B2i32(uint32(b-113664) < 107)|base.B2i32(uint32(b-110960) < 396))))|(base.B2i32(u == 110948)|base.B2i32(b == 110933)|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110928) < uint32(ct)))|(base.B2i32(uint32(b-110592) < 291)|base.B2i32(uint32(b-110589) < uint32(y))|(base.B2i32(u == 110576)|base.B2i32(uint32(b-110581) < uint32(F))))|(base.B2i32(uint32(b-101760) < 115)|base.B2i32(uint32(b-101631) < 32)|(base.B2i32(uint32(b-94208) < 7382)|base.B2i32(uint32(b-94192) < uint32(F)))|(base.B2i32(q == 94176)|base.B2i32(uint32(b-94179) < uint32(y))|(base.B2i32(uint32(b-94095) < uint32(cw))|base.B2i32(uint32(b-94031) < uint32(cx)))))))|(base.B2i32(uint32(b-93952) < uint32(cy))|base.B2i32(uint32(b-93883) < uint32(E))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93856) < uint32(E)))|(base.B2i32(uint32(b-93552) < uint32(k))|base.B2i32(uint32(b-93504) < uint32(cz))|(base.B2i32(uint32(b-93053) < 19)|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(u == 92992)|base.B2i32(uint32(b-93008) < uint32(k))|(base.B2i32(uint32(b-92928) < uint32(cr))|base.B2i32(uint32(b-92912) < uint32(aG)))|(base.B2i32(uint32(b-92880) < uint32(bg))|base.B2i32(uint32(b-92864) < uint32(k))|(base.B2i32(uint32(b-92784) < 79)|base.B2i32(uint32(b-92768) < uint32(k)))))|(base.B2i32(uint32(b-92736) < uint32(an))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < 58)|base.B2i32(uint32(b-82944) < 583))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78912) < uint32(cA))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97)))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922))|(base.B2i32(uint32(b-73552) < 11)|base.B2i32(uint32(b-73534) < uint32(aG))|(base.B2i32(uint32(b-73490) < 41)|base.B2i32(uint32(b-73472) < uint32(cw))))))|(base.B2i32(uint32(b-73440) < uint32(cu))|base.B2i32(uint32(b-73184) < uint32(k))|(base.B2i32(uint32(b-73136) < uint32(cB))|base.B2i32(uint32(b-73120) < uint32(k)))|(base.B2i32(q == 73104)|base.B2i32(uint32(b-73107) < uint32(aH))|(base.B2i32(uint32(b-73066) < 37)|base.B2i32(uint32(b-73063) < uint32(y))))|(base.B2i32(uint32(b-73056) < uint32(aH))|base.B2i32(uint32(b-73040) < uint32(k))|(base.B2i32(q == 73020)|base.B2i32(uint32(b-73023) < uint32(Z)))|(base.B2i32(b == 73018)|base.B2i32(uint32(b-72971) < uint32(cB))|(base.B2i32(q == 72968)|base.B2i32(uint32(b-72960) < uint32(F)))))|(base.B2i32(uint32(b-72873) < 14)|base.B2i32(uint32(b-72850) < uint32(cA))|(base.B2i32(uint32(b-72818) < uint32(bg))|base.B2i32(uint32(b-72784) < uint32(k)))|(base.B2i32(uint32(b-72760) < uint32(Z))|base.B2i32(uint32(b-72714) < uint32(cz))|(base.B2i32(uint32(b-72704) < uint32(Z))|base.B2i32(uint32(b-72688) < uint32(k))))|(base.B2i32(am == 72544)|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|(base.B2i32(b == 72263)|base.B2i32(uint32(b-72272) < uint32(cC))|(base.B2i32(uint32(b-72192) < 63)|base.B2i32(uint32(b-72163) < uint32(y))))))))|(base.B2i32(uint32(b-72154) < uint32(R))|base.B2i32(uint32(b-72106) < uint32(cv))|(base.B2i32(am == 72096)|base.B2i32(uint32(b-72016) < uint32(k)))|(base.B2i32(uint32(b-71995) < uint32(Z))|base.B2i32(uint32(b-71991) < uint32(y))|(base.B2i32(uint32(b-71960) < uint32(bg))|base.B2i32(uint32(b-71957) < uint32(y))))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71948) < uint32(R))|(base.B2i32(uint32(b-71935) < uint32(R))|base.B2i32(uint32(b-71840) < uint32(cC)))|(base.B2i32(uint32(b-71680) < 59)|base.B2i32(uint32(b-71488) < uint32(F))|(base.B2i32(uint32(b-71472) < uint32(k))|base.B2i32(uint32(b-71453) < 15))))|(base.B2i32(uint32(b-71424) < 27)|base.B2i32(uint32(b-71376) < 20)|(base.B2i32(uint32(b-71360) < uint32(k))|base.B2i32(uint32(b-71296) < uint32(cx)))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71248) < uint32(k))|(base.B2i32(uint32(b-71168) < uint32(cs))|base.B2i32(uint32(b-71128) < uint32(aH))))|(base.B2i32(uint32(b-71096) < uint32(Z))|base.B2i32(uint32(b-71040) < 54)|(base.B2i32(b == 70855)|base.B2i32(uint32(b-70864) < uint32(k)))|(base.B2i32(uint32(b-70784) < 70)|base.B2i32(uint32(b-70750) < uint32(Y))|(base.B2i32(uint32(b-70736) < uint32(k))|base.B2i32(uint32(b-70656) < uint32(cy))))))|(base.B2i32(uint32(b-70625) < uint32(y))|base.B2i32(uint32(b-70599) < uint32(Y))|base.B2i32(uint32(b-70604) < uint32(R)))) != 0 {
		goto e
	}
	cD = b - 121461
	if base.B2i32(cD == 0)|base.B2i32(cD == 15) != 0 {
		goto i
	}
	bh = 2
	cE = 10
	aI = 7
	cF = 15
	bi = 31
	cG = 5
	if base.B2i32(uint32(b-126497) < uint32(bh))|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(u == 126464)|base.B2i32(uint32(b-125264) < uint32(cE)))|(base.B2i32(uint32(b-125184) < 76)|base.B2i32(uint32(b-125136) < uint32(aI))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < uint32(cF))))|(base.B2i32(u == 124904)|base.B2i32(uint32(b-124909) < uint32(bh))|(base.B2i32(q == 124670)|base.B2i32(uint32(b-124896) < uint32(aI)))|(base.B2i32(uint32(b-124640) < 22)|base.B2i32(uint32(b-124608) < uint32(bi))|(base.B2i32(uint32(b-124368) < 43)|base.B2i32(uint32(b-124112) < 42))))|(base.B2i32(uint32(b-123584) < 58)|base.B2i32(uint32(b-123536) < uint32(bi))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123200) < uint32(cE)))|(base.B2i32(uint32(b-123184) < 14)|base.B2i32(uint32(b-123136) < 45)|(base.B2i32(b == 123023)|base.B2i32(uint32(b-122928) < 62)))|(base.B2i32(uint32(b-122918) < uint32(cG))|base.B2i32(uint32(b-122915) < uint32(bh))|(base.B2i32(uint32(b-122907) < uint32(aI))|base.B2i32(uint32(b-122888) < 17))|(base.B2i32(uint32(b-122880) < uint32(aI))|base.B2i32(uint32(b-122661) < 6)|(base.B2i32(uint32(b-122624) < uint32(bi))|base.B2i32(uint32(b-121499) < uint32(cG))))))|base.B2i32(uint32(b-121505) < uint32(cF)) != 0 {
		goto e
	}
	switch b - 126500 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(u == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto e
	}
	cH = b - 126521
	if base.B2i32(uint32(cH) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(cH))%64)))&1) != 0 {
		goto i
	}
	cI = 10
	cJ = 17
	cK = 4
	if base.B2i32(uint32(b-201552) < 8490)|base.B2i32(uint32(b-196608) < 4939)|(base.B2i32(uint32(b-194560) < 542)|base.B2i32(uint32(b-191472) < 622))|(base.B2i32(uint32(b-183984) < 7473)|base.B2i32(uint32(b-178208) < 5774)|(base.B2i32(uint32(b-173824) < 4382)|base.B2i32(uint32(b-131072) < 42720)))|(base.B2i32(uint32(b-130032) < uint32(cI))|base.B2i32(uint32(b-126635) < uint32(cJ))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3))|(base.B2i32(uint32(b-126603) < uint32(cJ))|base.B2i32(uint32(b-126592) < uint32(cI))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(cK)))))|(base.B2i32(u == 126580)|base.B2i32(uint32(b-126572) < 7)|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(cK)))) != 0 {
		goto e
	}
	if uint32(b-126561) < 2 {
		goto i
	}
	bj = base.B2i32(uint32(b-917760) < 240)
A:
	if bj != 0 {
		goto t
	}
	goto z
e:
	bj = 1
	goto A
i:
	bj = 1
	goto A
al:
	fR = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[19]))))
	if fR == 0 {
		goto z
	}
	goto t
r:
	aO = 6
	fY = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(Q)>>(uint(aO)%32)))+uint32(_consts[12]))))
	fZ = int32(*(*uint8)(unsafe.Add(e, uint32(Q&63|fY<<(uint(aO)%32))+uint32(_consts[13]))))
	f0 = int32(*(*uint8)(unsafe.Add(e, uint32(fZ*aO)+uint32(_consts[20]))))
	if f0&aO == 0 {
		ac = O
		goto p
	}
	do = P
	dp = 1
	goto T
d:
	bs = 1
	goto w
h:
	bs = 1
	goto w
B:
	fN = l0 - 172
	ja = int32(*(*uint8)(unsafe.Add(e, uint32(fN))))
	jb = ja | 4
	*(*uint8)(unsafe.Add(e, uint32(fN))) = uint8(jb)
	a9 = 0
	goto s
C:
	if a8 == 0 {
		goto B
	}
	aD = l0 - 936
	i1 = int32(*(*uint8)(unsafe.Add(e, uint32(aD)+764)))
	i2 = i1 | 2
	*(*uint8)(unsafe.Add(e, uint32(aD)+764)) = uint8(i2)
	b8 = 1
	i3 = *(*int32)(unsafe.Add(e, uint32(aD)+752))
	fK = (i3 + b8) & 3
	*(*int32)(unsafe.Add(e, uint32(aD)+752)) = fK
	ak = aD + fK<<5 + 624
	fO = base.I64_extend_i32_u(l1)
	if l4 != 0 {
		goto am
	}
	fM = 17
	*(*uint8)(unsafe.Add(e, uint32(ak))) = uint8(fM)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(fM)
	i7 = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	i8 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	i9 = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int32)(unsafe.Add(e, uint32(ak)+16)) = a8
	*(*int64)(unsafe.Add(e, uint32(ak)+4)) = base.I64_extend_i32_u(i7+int32(uint32(i8-i9)>>1))<<32 | fO
	a9 = b8
	goto s
U:
	ds = 0
	f2 = m.G0
	A = f2 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = ds
	f3 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = l2
	dt = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(l2) < uint32(dt) {
		goto an
	}
ao:
	ft = l0 - 172
	gP = int32(*(*uint8)(unsafe.Add(e, uint32(ft))))
	fu = 1
	gQ = gP | fu
	*(*uint8)(unsafe.Add(e, uint32(ft))) = uint8(gQ)
	b2 = fu
D:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = f3
	m.G0 = A + 16
	if b2 == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	gS = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	gT = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	gU = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	m.StepsLeft = h - 1
	gV = Fn3179(m, gR, gS, gT, gU)
	e = m.M
	h = m.StepsLeft
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = 0
	a8 = gV
	goto C
an:
	j = l0 + 8
	ar = l2
	bt = ds
	du = dt
ap:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bu = ar + 2
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = bu
	B = int32(*(*uint16)(unsafe.Add(e, uint32(ar))))
	if uint32(B) <= 127 {
		goto aq
	}
	if base.B2i32(B&64512 != 55296)|base.B2i32(uint32(du) <= uint32(bu)) != 0 {
		az = B
		goto u
	}
	gh = int32(*(*uint16)(unsafe.Add(e, uint32(bu))))
	if gh&64512 != 56320 {
		az = B
		goto u
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = ar + 4
	gi = int32(*(*uint16)(unsafe.Add(e, uint32(ar)+2)))
	c = gi + B<<10 - 56613888
	if uint32(c) < 65536 {
		az = c
		goto u
	}
	if base.B2i32(uint32(c-70475) < 3)|base.B2i32(uint32(c-70471) < 2)|(base.B2i32(uint32(c-70459) < 10)|base.B2i32(uint32(c-70453) < 5)) != 0 {
		goto f
	}
	t = c & -2
	if base.B2i32(t == 70450)|base.B2i32(uint32(c-70442) < 7)|(base.B2i32(uint32(c-70419) < 22)|base.B2i32(uint32(c-70415) < 2))|base.B2i32(uint32(c-70405) < 8) != 0 {
		goto f
	}
	x = c & -4
	aw = 10
	bJ = 4
	ei = 18
	ej = 23
	ek = 22
	if base.B2i32(x == 70400)|base.B2i32(uint32(c-70384) < uint32(aw))|(base.B2i32(uint32(c-70320) < 59)|base.B2i32(uint32(c-70303) < uint32(aw)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < uint32(bJ))|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < 7)))|(base.B2i32(uint32(c-70206) < uint32(bJ))|base.B2i32(uint32(c-70163) < 37)|(base.B2i32(c == 70108)|base.B2i32(uint32(c-70144) < uint32(ei)))|(base.B2i32(uint32(c-70094) < 13)|base.B2i32(uint32(c-70089) < uint32(bJ))|(base.B2i32(c == 70006)|base.B2i32(uint32(c-70016) < 69))))|(base.B2i32(x == 69956)|base.B2i32(uint32(c-69968) < 36)|(base.B2i32(uint32(c-69942) < uint32(aw))|base.B2i32(uint32(c-69888) < 53))|(base.B2i32(uint32(c-69872) < uint32(aw))|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69826)|base.B2i32(uint32(c-69759) < 60)))|(base.B2i32(uint32(c-69734) < 16)|base.B2i32(uint32(c-69632) < 71)|(base.B2i32(uint32(c-69600) < uint32(ej))|base.B2i32(uint32(c-69552) < 21))|(base.B2i32(uint32(c-69488) < uint32(ek))|base.B2i32(uint32(c-69424) < 33)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69370) < 35)))))|(base.B2i32(t == 69296)|base.B2i32(uint32(c-69314) < 6)|(base.B2i32(uint32(c-69291) < 2)|base.B2i32(uint32(c-69248) < 42))|(base.B2i32(uint32(c-68975) < uint32(ej))|base.B2i32(uint32(c-68969) < 5)|(base.B2i32(uint32(c-68928) < 38)|base.B2i32(uint32(c-68912) < uint32(aw))))|(base.B2i32(uint32(c-68864) < 40)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < uint32(ei)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < uint32(ek))|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < 30))))) != 0 {
		goto f
	}
	ax = c & -8
	aX = 29
	el = 3
	bK = 2
	bL = 26
	em = 22
	en = 19
	eo = 23
	ep = 6
	eq = 52
	er = 7
	bM = 15
	es = 11
	bN = 36
	et = 30
	if base.B2i32(ax == 68288)|base.B2i32(uint32(c-68224) < uint32(aX))|(base.B2i32(c == 68159)|base.B2i32(uint32(c-68192) < uint32(aX)))|(base.B2i32(uint32(c-68152) < uint32(el))|base.B2i32(uint32(c-68121) < uint32(aX))|(base.B2i32(uint32(c-68117) < uint32(el))|base.B2i32(uint32(c-68108) < 8)))|(base.B2i32(x == 68096)|base.B2i32(uint32(c-68101) < uint32(bK))|(base.B2i32(t == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(bL))|base.B2i32(uint32(c-67872) < uint32(bL))|(base.B2i32(t == 67828)|base.B2i32(uint32(c-67840) < uint32(em)))))|(base.B2i32(uint32(c-67808) < uint32(en))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(eo))|base.B2i32(uint32(c-67647) < uint32(eo)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(bK))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44)))|(base.B2i32(uint32(c-67584) < uint32(ep))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(ep)))|(base.B2i32(ax == 67424)|base.B2i32(uint32(c-67392) < uint32(em))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(eq))))))|(base.B2i32(uint32(c-67003) < uint32(bK))|base.B2i32(uint32(c-66995) < uint32(er))|(base.B2i32(uint32(c-66979) < uint32(bM))|base.B2i32(uint32(c-66967) < uint32(es)))|(base.B2i32(t == 66964)|base.B2i32(uint32(c-66956) < uint32(er))|(base.B2i32(uint32(c-66940) < uint32(bM))|base.B2i32(uint32(c-66928) < uint32(es))))|(base.B2i32(uint32(c-66864) < uint32(eq))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(bN))|base.B2i32(uint32(c-66736) < uint32(bN)))|(base.B2i32(uint32(c-66720) < 10)|base.B2i32(uint32(c-66560) < 158)|(base.B2i32(ax == 66504)|base.B2i32(uint32(c-66513) < 5))))|(base.B2i32(uint32(c-66464) < uint32(bN))|base.B2i32(uint32(c-66432) < uint32(et))|(base.B2i32(uint32(c-66384) < 43)|base.B2i32(uint32(c-66349) < uint32(et)))|(base.B2i32(c&-32 == 66304)|base.B2i32(c == 66272)|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < uint32(aX))))|(base.B2i32(c == 66045)|base.B2i32(uint32(c-65856) < 53)|(base.B2i32(uint32(c-65664) < 123)|base.B2i32(uint32(c-65616) < 14))|(base.B2i32(t == 65596)|base.B2i32(uint32(c-65599) < uint32(bM))|(base.B2i32(uint32(c-65576) < uint32(en))|base.B2i32(uint32(c-65536) < 12))))))|base.B2i32(uint32(c-65549) < uint32(bL)) != 0 {
		goto f
	}
	switch c - 70480 {
	case 0, 7:
		goto j
	default:
	}
	if uint32(c-70528) < 10 {
		goto f
	}
	eu = c - 70493
	if base.B2i32(uint32(eu) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(eu))%64)))&1) != 0 {
		goto j
	}
	if base.B2i32(uint32(c-70544) < 38)|base.B2i32(uint32(c-70583) < 10) != 0 {
		goto f
	}
	switch c - 70594 {
	case 0, 3:
		goto j
	default:
	}
	ev = 50
	ew = 55
	V = 8
	K = 25
	ay = 31
	L = 7
	aY = 5
	ag = 4
	ex = 65
	D = 2
	ey = 3
	aZ = 6
	ez = 23
	eA = 46
	o = 10
	ah = 9
	eB = 17
	eC = 57
	eD = 75
	eE = 45
	bO = 30
	eF = 22
	eG = 44
	eH = 74
	if base.B2i32(uint32(c-121403) < uint32(ev))|base.B2i32(uint32(c-121344) < uint32(ew))|(base.B2i32(uint32(c-120782) < uint32(ev))|base.B2i32(uint32(c-120772) < uint32(V)))|(base.B2i32(uint32(c-120746) < uint32(K))|base.B2i32(uint32(c-120714) < uint32(ay))|(base.B2i32(uint32(c-120688) < uint32(K))|base.B2i32(uint32(c-120656) < uint32(ay))))|(base.B2i32(uint32(c-120630) < uint32(K))|base.B2i32(uint32(c-120598) < uint32(ay))|(base.B2i32(uint32(c-120572) < uint32(K))|base.B2i32(uint32(c-120540) < uint32(ay)))|(base.B2i32(uint32(c-120514) < uint32(K))|base.B2i32(uint32(c-120488) < uint32(K))|(base.B2i32(uint32(c-120146) < 340)|base.B2i32(uint32(c-120138) < uint32(L)))))|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120128) < uint32(aY))|(base.B2i32(uint32(c-120123) < uint32(ag))|base.B2i32(uint32(c-120094) < 28))|(base.B2i32(uint32(c-120086) < uint32(L))|base.B2i32(uint32(c-120077) < uint32(V))|(base.B2i32(uint32(c-120071) < uint32(ag))|base.B2i32(uint32(c-120005) < uint32(ex))))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119997) < uint32(L))|(base.B2i32(uint32(c-119982) < 12)|base.B2i32(uint32(c-119977) < uint32(ag)))|(base.B2i32(c == 119970)|base.B2i32(uint32(c-119973) < uint32(D))|(base.B2i32(t == 119966)|base.B2i32(uint32(c-119894) < 71)))))|(base.B2i32(uint32(c-119808) < 85)|base.B2i32(uint32(c-119362) < uint32(ey))|(base.B2i32(uint32(c-119210) < uint32(ag))|base.B2i32(uint32(c-119173) < uint32(L)))|(base.B2i32(uint32(c-119163) < uint32(V))|base.B2i32(uint32(c-119149) < uint32(aZ))|(base.B2i32(uint32(c-119141) < uint32(aY))|base.B2i32(uint32(c-118576) < uint32(ez))))|(base.B2i32(uint32(c-118528) < uint32(eA))|base.B2i32(uint32(c-118000) < uint32(o))|(base.B2i32(uint32(c-113821) < uint32(D))|base.B2i32(uint32(c-113808) < uint32(o)))|(base.B2i32(uint32(c-113792) < uint32(ah))|base.B2i32(uint32(c-113776) < 13)|(base.B2i32(uint32(c-113664) < 107)|base.B2i32(uint32(c-110960) < 396))))|(base.B2i32(x == 110948)|base.B2i32(c == 110933)|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110928) < uint32(ey)))|(base.B2i32(uint32(c-110592) < 291)|base.B2i32(uint32(c-110589) < uint32(D))|(base.B2i32(x == 110576)|base.B2i32(uint32(c-110581) < uint32(L))))|(base.B2i32(uint32(c-101760) < 115)|base.B2i32(uint32(c-101631) < 32)|(base.B2i32(uint32(c-94208) < 7382)|base.B2i32(uint32(c-94192) < uint32(L)))|(base.B2i32(t == 94176)|base.B2i32(uint32(c-94179) < uint32(D))|(base.B2i32(uint32(c-94095) < uint32(eB))|base.B2i32(uint32(c-94031) < uint32(eC)))))))|(base.B2i32(uint32(c-93952) < uint32(eD))|base.B2i32(uint32(c-93883) < uint32(K))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93856) < uint32(K)))|(base.B2i32(uint32(c-93552) < uint32(o))|base.B2i32(uint32(c-93504) < uint32(eE))|(base.B2i32(uint32(c-93053) < 19)|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(x == 92992)|base.B2i32(uint32(c-93008) < uint32(o))|(base.B2i32(uint32(c-92928) < uint32(ew))|base.B2i32(uint32(c-92912) < uint32(aY)))|(base.B2i32(uint32(c-92880) < uint32(bO))|base.B2i32(uint32(c-92864) < uint32(o))|(base.B2i32(uint32(c-92784) < 79)|base.B2i32(uint32(c-92768) < uint32(o)))))|(base.B2i32(uint32(c-92736) < uint32(ay))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < 58)|base.B2i32(uint32(c-82944) < 583))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78912) < uint32(eF))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97)))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922))|(base.B2i32(uint32(c-73552) < 11)|base.B2i32(uint32(c-73534) < uint32(aY))|(base.B2i32(uint32(c-73490) < 41)|base.B2i32(uint32(c-73472) < uint32(eB))))))|(base.B2i32(uint32(c-73440) < uint32(ez))|base.B2i32(uint32(c-73184) < uint32(o))|(base.B2i32(uint32(c-73136) < uint32(eG))|base.B2i32(uint32(c-73120) < uint32(o)))|(base.B2i32(t == 73104)|base.B2i32(uint32(c-73107) < uint32(aZ))|(base.B2i32(uint32(c-73066) < 37)|base.B2i32(uint32(c-73063) < uint32(D))))|(base.B2i32(uint32(c-73056) < uint32(aZ))|base.B2i32(uint32(c-73040) < uint32(o))|(base.B2i32(t == 73020)|base.B2i32(uint32(c-73023) < uint32(ah)))|(base.B2i32(c == 73018)|base.B2i32(uint32(c-72971) < uint32(eG))|(base.B2i32(t == 72968)|base.B2i32(uint32(c-72960) < uint32(L)))))|(base.B2i32(uint32(c-72873) < 14)|base.B2i32(uint32(c-72850) < uint32(eF))|(base.B2i32(uint32(c-72818) < uint32(bO))|base.B2i32(uint32(c-72784) < uint32(o)))|(base.B2i32(uint32(c-72760) < uint32(ah))|base.B2i32(uint32(c-72714) < uint32(eE))|(base.B2i32(uint32(c-72704) < uint32(ah))|base.B2i32(uint32(c-72688) < uint32(o))))|(base.B2i32(ax == 72544)|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|(base.B2i32(c == 72263)|base.B2i32(uint32(c-72272) < uint32(eH))|(base.B2i32(uint32(c-72192) < 63)|base.B2i32(uint32(c-72163) < uint32(D))))))))|(base.B2i32(uint32(c-72154) < uint32(V))|base.B2i32(uint32(c-72106) < uint32(eA))|(base.B2i32(ax == 72096)|base.B2i32(uint32(c-72016) < uint32(o)))|(base.B2i32(uint32(c-71995) < uint32(ah))|base.B2i32(uint32(c-71991) < uint32(D))|(base.B2i32(uint32(c-71960) < uint32(bO))|base.B2i32(uint32(c-71957) < uint32(D))))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71948) < uint32(V))|(base.B2i32(uint32(c-71935) < uint32(V))|base.B2i32(uint32(c-71840) < uint32(eH)))|(base.B2i32(uint32(c-71680) < 59)|base.B2i32(uint32(c-71488) < uint32(L))|(base.B2i32(uint32(c-71472) < uint32(o))|base.B2i32(uint32(c-71453) < 15))))|(base.B2i32(uint32(c-71424) < 27)|base.B2i32(uint32(c-71376) < 20)|(base.B2i32(uint32(c-71360) < uint32(o))|base.B2i32(uint32(c-71296) < uint32(eC)))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71248) < uint32(o))|(base.B2i32(uint32(c-71168) < uint32(ex))|base.B2i32(uint32(c-71128) < uint32(aZ))))|(base.B2i32(uint32(c-71096) < uint32(ah))|base.B2i32(uint32(c-71040) < 54)|(base.B2i32(c == 70855)|base.B2i32(uint32(c-70864) < uint32(o)))|(base.B2i32(uint32(c-70784) < 70)|base.B2i32(uint32(c-70750) < uint32(ag))|(base.B2i32(uint32(c-70736) < uint32(o))|base.B2i32(uint32(c-70656) < uint32(eD))))))|(base.B2i32(uint32(c-70625) < uint32(D))|base.B2i32(uint32(c-70599) < uint32(ag))|base.B2i32(uint32(c-70604) < uint32(V)))) != 0 {
		goto f
	}
	eI = c - 121461
	if base.B2i32(eI == 0)|base.B2i32(eI == 15) != 0 {
		goto j
	}
	bP = 2
	eJ = 10
	a0 = 7
	eK = 15
	bQ = 31
	eL = 5
	if base.B2i32(uint32(c-126497) < uint32(bP))|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(x == 126464)|base.B2i32(uint32(c-125264) < uint32(eJ)))|(base.B2i32(uint32(c-125184) < 76)|base.B2i32(uint32(c-125136) < uint32(a0))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < uint32(eK))))|(base.B2i32(x == 124904)|base.B2i32(uint32(c-124909) < uint32(bP))|(base.B2i32(t == 124670)|base.B2i32(uint32(c-124896) < uint32(a0)))|(base.B2i32(uint32(c-124640) < 22)|base.B2i32(uint32(c-124608) < uint32(bQ))|(base.B2i32(uint32(c-124368) < 43)|base.B2i32(uint32(c-124112) < 42))))|(base.B2i32(uint32(c-123584) < 58)|base.B2i32(uint32(c-123536) < uint32(bQ))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123200) < uint32(eJ)))|(base.B2i32(uint32(c-123184) < 14)|base.B2i32(uint32(c-123136) < 45)|(base.B2i32(c == 123023)|base.B2i32(uint32(c-122928) < 62)))|(base.B2i32(uint32(c-122918) < uint32(eL))|base.B2i32(uint32(c-122915) < uint32(bP))|(base.B2i32(uint32(c-122907) < uint32(a0))|base.B2i32(uint32(c-122888) < 17))|(base.B2i32(uint32(c-122880) < uint32(a0))|base.B2i32(uint32(c-122661) < 6)|(base.B2i32(uint32(c-122624) < uint32(bQ))|base.B2i32(uint32(c-121499) < uint32(eL))))))|base.B2i32(uint32(c-121505) < uint32(eK)) != 0 {
		goto f
	}
	switch c - 126500 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(x == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto f
	}
	eM = c - 126521
	if base.B2i32(uint32(eM) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(eM))%64)))&1) != 0 {
		goto j
	}
	eN = 10
	eO = 17
	eP = 4
	if base.B2i32(uint32(c-201552) < 8490)|base.B2i32(uint32(c-196608) < 4939)|(base.B2i32(uint32(c-194560) < 542)|base.B2i32(uint32(c-191472) < 622))|(base.B2i32(uint32(c-183984) < 7473)|base.B2i32(uint32(c-178208) < 5774)|(base.B2i32(uint32(c-173824) < 4382)|base.B2i32(uint32(c-131072) < 42720)))|(base.B2i32(uint32(c-130032) < uint32(eN))|base.B2i32(uint32(c-126635) < uint32(eO))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3))|(base.B2i32(uint32(c-126603) < uint32(eO))|base.B2i32(uint32(c-126592) < uint32(eN))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(eP)))))|(base.B2i32(x == 126580)|base.B2i32(uint32(c-126572) < 7)|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(eP)))) != 0 {
		goto f
	}
	if uint32(c-126561) < 2 {
		goto j
	}
	bR = base.B2i32(uint32(c-917760) < 240)
E:
	if bR != 0 {
		N = c
		goto q
	}
l:
	b2 = 1
	goto D
F:
	fr = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	fs = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(fr) < uint32(fs) {
		ar = fr
		bt = fq
		du = fs
		goto ap
	}
	goto ao
G:
	gO = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	fp = gO + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = fp
	fq = fp
	goto F
v:
	b2 = 0
	goto D
q:
	eQ = N - 1114112
	if uint32(eQ) <= 4293918719 {
		goto ar
	}
	gq = int32(uint32(N)>>10) - 10304
	*(*uint16)(unsafe.Add(e, uint32(A)+14)) = uint16(gq)
	eR = N&1023 | -9216
	eS = A + 12
as:
	*(*uint16)(unsafe.Add(e, uint32(eS))) = uint16(eR)
	eT = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	gr = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if eT == gr {
		goto at
	}
	e8 = eT
au:
	gA = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	e9 = 1
	gB = int32(*(*uint16)(unsafe.Add(e, uint32(A)+14)))
	*(*uint16)(unsafe.Add(e, uint32(gA+e8<<(uint(e9)%32)))) = uint16(gB)
	gC = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	a5 = gC + e9
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = a5
	if uint32(eQ) < 4293918720 {
		fq = a5
		goto F
	}
	gD = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if gD == a5 {
		goto av
	}
	fo = a5
aw:
	gM = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	gN = int32(*(*uint16)(unsafe.Add(e, uint32(A)+12)))
	*(*uint16)(unsafe.Add(e, uint32(gM+fo<<1))) = uint16(gN)
	goto G
ax:
	a2 = 6
	gm = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(a)>>(uint(a2)%32)))+uint32(_consts[12]))))
	gn = int32(*(*uint8)(unsafe.Add(e, uint32(a&63|gm<<(uint(a2)%32))+uint32(_consts[13]))))
	gp = int32(*(*uint8)(unsafe.Add(e, uint32(gn*a2)+uint32(_consts[20]))))
	if gp&a2 == 0 {
		goto l
	}
	N = a
	goto q
aq:
	if B != 35 {
		goto ay
	}
az:
	f5 = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if f5 == bt {
		goto aA
	}
	dJ = bt
aB:
	ge = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	*(*uint16)(unsafe.Add(e, uint32(ge+dJ<<1))) = uint16(B)
	goto G
aC:
	if B != 92 {
		goto l
	}
	m.StepsLeft = h - 1
	gf = Fn11133(m, l0+4, A+8, 940, 176)
	e = m.M
	h = m.StepsLeft
	if gf == 0 {
		goto l
	}
	a = *(*int32)(unsafe.Add(e, uint32(A)+8))
	if 65536 <= uint32(a) {
		goto aD
	}
	if 127 < uint32(a) {
		goto ax
	}
	gg = int32(*(*uint8)(unsafe.Add(e, uint32(a)+uint32(_consts[19]))))
	if gg == 0 {
		goto l
	}
	N = a
	goto q
ay:
	f4 = int32(*(*uint8)(unsafe.Add(e, uint32(B)+uint32(_consts[19]))))
	if f4&1 == 0 {
		goto aC
	}
	goto az
aA:
	as = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if as == l0+24 {
		goto aE
	}
	aR = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if aR == 0 {
		goto aF
	}
	if 536870911 < uint32(aR) {
		goto aG
	}
	aS = 1
	dv = aR << 2
	ad = aR<<(uint(aS)%32) | base.B2i32(uint32(aS) < uint32(aS<<(uint(0-base.I32_clz(dv-aS))%32)-dv))
H:
	if l0+24 == as {
		goto aH
	}
	dC = 1
	dD = ad << (uint(dC) % 32)
	m.StepsLeft = h - 1
	dE = Fn1064(m, as, dD)
	e = m.M
	h = m.StepsLeft
	if dE != 0 {
		dH = dE
		goto I
	}
	bz = *(*int32)(unsafe.Add(e, uint32(j)))
	if bz&1 == 0 {
		goto aI
	}
	dF = bz & -2
	gc = *(*int32)(unsafe.Add(e, uint32(dF)+112))
	m.StepsLeft = h - 1
	dG = Fn5610(m, gc, 2, dD, as, dF)
	e = m.M
	h = m.StepsLeft
	if dG != 0 {
		dH = dG
		goto I
	}
	T = 0
m:
	if T == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	dJ = gd
	goto aB
aG:
	bv = *(*int32)(unsafe.Add(e, uint32(j)))
	if bv&1 != 0 {
		goto aJ
	}
	f6 = 1
	*(*uint8)(unsafe.Add(e, uint32(bv)+74)) = uint8(f6)
	T = 0
	goto m
aE:
	ad = 64
	goto H
aF:
	ad = 1
	goto H
aJ:
	m.StepsLeft = h - 1
	Fn6732(m, bv&-2)
	e = m.M
	h = m.StepsLeft
	T = 0
	goto m
J:
	T = dI
	goto m
aH:
	dw = ad << 1
	m.StepsLeft = h - 1
	dx = Fn1061(m, dw)
	e = m.M
	h = m.StepsLeft
	if dx == 0 {
		goto aK
	}
	dA = as
	by = dx
aL:
	ga = *(*int32)(unsafe.Add(e, uint32(j)+8))
	dB = ga << 1
	if dB != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = by
	T = 1
	goto m
aK:
	bw = *(*int32)(unsafe.Add(e, uint32(j)))
	if bw&1 == 0 {
		goto aO
	}
	dy = bw & -2
	f8 = *(*int32)(unsafe.Add(e, uint32(dy)+112))
	bx = 0
	m.StepsLeft = h - 1
	dz = Fn5610(m, f8, bx, dw, bx, dy)
	e = m.M
	h = m.StepsLeft
	if dz == bx {
		dI = 0
		goto J
	}
	f9 = *(*int32)(unsafe.Add(e, uint32(j)+4))
	dA = f9
	by = dz
	goto aL
aO:
	f7 = 1
	*(*uint8)(unsafe.Add(e, uint32(bw)+73)) = uint8(f7)
	T = 0
	goto m
aM:
	base.MemoryCopy(m, by, dA, dB)
	goto aN
I:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = dH
	dI = dC
	goto J
aI:
	gb = 1
	*(*uint8)(unsafe.Add(e, uint32(bz)+73)) = uint8(gb)
	T = 0
	goto m
aD:
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < 10)|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto g
	}
	s = a & -2
	if base.B2i32(s == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto g
	}
	w = a & -4
	at = 10
	bA = 4
	dK = 18
	dL = 23
	dM = 22
	if base.B2i32(w == 70400)|base.B2i32(uint32(a-70384) < uint32(at))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(at)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(bA))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(bA))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(dK)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(bA))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(w == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(at))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(at))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(dL))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(dM))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(s == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(dL))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(at))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(dK)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(dM))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto g
	}
	au = a & -8
	aT = 29
	dN = 3
	bB = 2
	bC = 26
	dO = 22
	dP = 19
	dQ = 23
	dR = 6
	dS = 52
	dT = 7
	bD = 15
	dU = 11
	bE = 36
	dV = 30
	if base.B2i32(au == 68288)|base.B2i32(uint32(a-68224) < uint32(aT))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(aT)))|(base.B2i32(uint32(a-68152) < uint32(dN))|base.B2i32(uint32(a-68121) < uint32(aT))|(base.B2i32(uint32(a-68117) < uint32(dN))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(w == 68096)|base.B2i32(uint32(a-68101) < uint32(bB))|(base.B2i32(s == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(bC))|base.B2i32(uint32(a-67872) < uint32(bC))|(base.B2i32(s == 67828)|base.B2i32(uint32(a-67840) < uint32(dO)))))|(base.B2i32(uint32(a-67808) < uint32(dP))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(dQ))|base.B2i32(uint32(a-67647) < uint32(dQ)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(bB))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(dR))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(dR)))|(base.B2i32(au == 67424)|base.B2i32(uint32(a-67392) < uint32(dO))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(dS))))))|(base.B2i32(uint32(a-67003) < uint32(bB))|base.B2i32(uint32(a-66995) < uint32(dT))|(base.B2i32(uint32(a-66979) < uint32(bD))|base.B2i32(uint32(a-66967) < uint32(dU)))|(base.B2i32(s == 66964)|base.B2i32(uint32(a-66956) < uint32(dT))|(base.B2i32(uint32(a-66940) < uint32(bD))|base.B2i32(uint32(a-66928) < uint32(dU))))|(base.B2i32(uint32(a-66864) < uint32(dS))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(bE))|base.B2i32(uint32(a-66736) < uint32(bE)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(au == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(bE))|base.B2i32(uint32(a-66432) < uint32(dV))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(dV)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(aT))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(s == 65596)|base.B2i32(uint32(a-65599) < uint32(bD))|(base.B2i32(uint32(a-65576) < uint32(dP))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(bC)) != 0 {
		goto g
	}
	switch a - 70480 {
	case 0, 7:
		goto k
	default:
	}
	if uint32(a-70528) < 10 {
		goto g
	}
	dW = a - 70493
	if base.B2i32(uint32(dW) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(dW))%64)))&1) != 0 {
		goto k
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto g
	}
	switch a - 70594 {
	case 0, 3:
		goto k
	default:
	}
	dX = 50
	dY = 55
	U = 8
	I = 25
	av = 31
	J = 7
	aU = 5
	ae = 4
	dZ = 65
	C = 2
	d0 = 3
	aV = 6
	d1 = 23
	d2 = 46
	n = 10
	af = 9
	d3 = 17
	d4 = 57
	d5 = 75
	d6 = 45
	bF = 30
	d7 = 22
	d8 = 44
	d9 = 74
	if base.B2i32(uint32(a-121403) < uint32(dX))|base.B2i32(uint32(a-121344) < uint32(dY))|(base.B2i32(uint32(a-120782) < uint32(dX))|base.B2i32(uint32(a-120772) < uint32(U)))|(base.B2i32(uint32(a-120746) < uint32(I))|base.B2i32(uint32(a-120714) < uint32(av))|(base.B2i32(uint32(a-120688) < uint32(I))|base.B2i32(uint32(a-120656) < uint32(av))))|(base.B2i32(uint32(a-120630) < uint32(I))|base.B2i32(uint32(a-120598) < uint32(av))|(base.B2i32(uint32(a-120572) < uint32(I))|base.B2i32(uint32(a-120540) < uint32(av)))|(base.B2i32(uint32(a-120514) < uint32(I))|base.B2i32(uint32(a-120488) < uint32(I))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(J)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(aU))|(base.B2i32(uint32(a-120123) < uint32(ae))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(J))|base.B2i32(uint32(a-120077) < uint32(U))|(base.B2i32(uint32(a-120071) < uint32(ae))|base.B2i32(uint32(a-120005) < uint32(dZ))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(J))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(ae)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(C))|(base.B2i32(s == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(d0))|(base.B2i32(uint32(a-119210) < uint32(ae))|base.B2i32(uint32(a-119173) < uint32(J)))|(base.B2i32(uint32(a-119163) < uint32(U))|base.B2i32(uint32(a-119149) < uint32(aV))|(base.B2i32(uint32(a-119141) < uint32(aU))|base.B2i32(uint32(a-118576) < uint32(d1))))|(base.B2i32(uint32(a-118528) < uint32(d2))|base.B2i32(uint32(a-118000) < uint32(n))|(base.B2i32(uint32(a-113821) < uint32(C))|base.B2i32(uint32(a-113808) < uint32(n)))|(base.B2i32(uint32(a-113792) < uint32(af))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(w == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(d0)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(C))|(base.B2i32(w == 110576)|base.B2i32(uint32(a-110581) < uint32(J))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(J)))|(base.B2i32(s == 94176)|base.B2i32(uint32(a-94179) < uint32(C))|(base.B2i32(uint32(a-94095) < uint32(d3))|base.B2i32(uint32(a-94031) < uint32(d4)))))))|(base.B2i32(uint32(a-93952) < uint32(d5))|base.B2i32(uint32(a-93883) < uint32(I))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(I)))|(base.B2i32(uint32(a-93552) < uint32(n))|base.B2i32(uint32(a-93504) < uint32(d6))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(w == 92992)|base.B2i32(uint32(a-93008) < uint32(n))|(base.B2i32(uint32(a-92928) < uint32(dY))|base.B2i32(uint32(a-92912) < uint32(aU)))|(base.B2i32(uint32(a-92880) < uint32(bF))|base.B2i32(uint32(a-92864) < uint32(n))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(n)))))|(base.B2i32(uint32(a-92736) < uint32(av))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(d7))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(aU))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(d3))))))|(base.B2i32(uint32(a-73440) < uint32(d1))|base.B2i32(uint32(a-73184) < uint32(n))|(base.B2i32(uint32(a-73136) < uint32(d8))|base.B2i32(uint32(a-73120) < uint32(n)))|(base.B2i32(s == 73104)|base.B2i32(uint32(a-73107) < uint32(aV))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(C))))|(base.B2i32(uint32(a-73056) < uint32(aV))|base.B2i32(uint32(a-73040) < uint32(n))|(base.B2i32(s == 73020)|base.B2i32(uint32(a-73023) < uint32(af)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(d8))|(base.B2i32(s == 72968)|base.B2i32(uint32(a-72960) < uint32(J)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(d7))|(base.B2i32(uint32(a-72818) < uint32(bF))|base.B2i32(uint32(a-72784) < uint32(n)))|(base.B2i32(uint32(a-72760) < uint32(af))|base.B2i32(uint32(a-72714) < uint32(d6))|(base.B2i32(uint32(a-72704) < uint32(af))|base.B2i32(uint32(a-72688) < uint32(n))))|(base.B2i32(au == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(d9))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(C))))))))|(base.B2i32(uint32(a-72154) < uint32(U))|base.B2i32(uint32(a-72106) < uint32(d2))|(base.B2i32(au == 72096)|base.B2i32(uint32(a-72016) < uint32(n)))|(base.B2i32(uint32(a-71995) < uint32(af))|base.B2i32(uint32(a-71991) < uint32(C))|(base.B2i32(uint32(a-71960) < uint32(bF))|base.B2i32(uint32(a-71957) < uint32(C))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(U))|(base.B2i32(uint32(a-71935) < uint32(U))|base.B2i32(uint32(a-71840) < uint32(d9)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(J))|(base.B2i32(uint32(a-71472) < uint32(n))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(n))|base.B2i32(uint32(a-71296) < uint32(d4)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(n))|(base.B2i32(uint32(a-71168) < uint32(dZ))|base.B2i32(uint32(a-71128) < uint32(aV))))|(base.B2i32(uint32(a-71096) < uint32(af))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(n)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(ae))|(base.B2i32(uint32(a-70736) < uint32(n))|base.B2i32(uint32(a-70656) < uint32(d5))))))|(base.B2i32(uint32(a-70625) < uint32(C))|base.B2i32(uint32(a-70599) < uint32(ae))|base.B2i32(uint32(a-70604) < uint32(U)))) != 0 {
		goto g
	}
	ea = a - 121461
	if base.B2i32(ea == 0)|base.B2i32(ea == 15) != 0 {
		goto k
	}
	bG = 2
	eb = 10
	aW = 7
	ec = 15
	bH = 31
	ed = 5
	if base.B2i32(uint32(a-126497) < uint32(bG))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(w == 126464)|base.B2i32(uint32(a-125264) < uint32(eb)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(aW))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(ec))))|(base.B2i32(w == 124904)|base.B2i32(uint32(a-124909) < uint32(bG))|(base.B2i32(s == 124670)|base.B2i32(uint32(a-124896) < uint32(aW)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(bH))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(bH))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(eb)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(ed))|base.B2i32(uint32(a-122915) < uint32(bG))|(base.B2i32(uint32(a-122907) < uint32(aW))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(aW))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(bH))|base.B2i32(uint32(a-121499) < uint32(ed))))))|base.B2i32(uint32(a-121505) < uint32(ec)) != 0 {
		goto g
	}
	switch a - 126500 {
	case 0, 3:
		goto k
	default:
	}
	if base.B2i32(w == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto g
	}
	ee = a - 126521
	if base.B2i32(uint32(ee) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(ee))%64)))&1) != 0 {
		goto k
	}
	ef = 10
	eg = 17
	eh = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(ef))|base.B2i32(uint32(a-126635) < uint32(eg))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(eg))|base.B2i32(uint32(a-126592) < uint32(ef))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(eh)))))|(base.B2i32(w == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(eh)))) != 0 {
		goto g
	}
	if uint32(a-126561) < 2 {
		goto k
	}
	bI = base.B2i32(uint32(a-917760) < 240)
K:
	if bI == 0 {
		goto l
	}
	N = a
	goto q
g:
	bI = 1
	goto K
k:
	bI = 1
	goto K
u:
	a1 = 6
	gj = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(az)>>(uint(a1)%32)))+uint32(_consts[12]))))
	gk = int32(*(*uint8)(unsafe.Add(e, uint32(az&63|gj<<(uint(a1)%32))+uint32(_consts[13]))))
	gl = int32(*(*uint8)(unsafe.Add(e, uint32(gk*a1)+uint32(_consts[20]))))
	if gl&a1 == 0 {
		goto l
	}
	N = az
	goto q
f:
	bR = 1
	goto E
j:
	bR = 1
	goto E
ar:
	eR = N
	eS = A + 14
	goto as
at:
	aA = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aA == l0+24 {
		goto aP
	}
	a3 = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if a3 == 0 {
		goto aQ
	}
	if 536870911 < uint32(a3) {
		goto aR
	}
	a4 = 1
	eU = a3 << 2
	ai = a3<<(uint(a4)%32) | base.B2i32(uint32(a4) < uint32(a4<<(uint(0-base.I32_clz(eU-a4))%32)-eU))
L:
	if l0+24 == aA {
		goto aS
	}
	e1 = 1
	e2 = ai << (uint(e1) % 32)
	m.StepsLeft = h - 1
	e3 = Fn1064(m, aA, e2)
	e = m.M
	h = m.StepsLeft
	if e3 != 0 {
		e6 = e3
		goto M
	}
	bW = *(*int32)(unsafe.Add(e, uint32(j)))
	if bW&1 == 0 {
		goto aT
	}
	e4 = bW & -2
	gy = *(*int32)(unsafe.Add(e, uint32(e4)+112))
	m.StepsLeft = h - 1
	e5 = Fn5610(m, gy, 2, e2, aA, e4)
	e = m.M
	h = m.StepsLeft
	if e5 != 0 {
		e6 = e5
		goto M
	}
	W = 0
n:
	if W == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	e8 = gz
	goto au
aR:
	bS = *(*int32)(unsafe.Add(e, uint32(j)))
	if bS&1 != 0 {
		goto aU
	}
	gs = 1
	*(*uint8)(unsafe.Add(e, uint32(bS)+74)) = uint8(gs)
	W = 0
	goto n
aP:
	ai = 64
	goto L
aQ:
	ai = 1
	goto L
aU:
	m.StepsLeft = h - 1
	Fn6732(m, bS&-2)
	e = m.M
	h = m.StepsLeft
	W = 0
	goto n
N:
	W = e7
	goto n
aS:
	eV = ai << 1
	m.StepsLeft = h - 1
	eW = Fn1061(m, eV)
	e = m.M
	h = m.StepsLeft
	if eW == 0 {
		goto aV
	}
	eZ = aA
	bV = eW
aW:
	gw = *(*int32)(unsafe.Add(e, uint32(j)+8))
	e0 = gw << 1
	if e0 != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = bV
	W = 1
	goto n
aV:
	bT = *(*int32)(unsafe.Add(e, uint32(j)))
	if bT&1 == 0 {
		goto aZ
	}
	eX = bT & -2
	gu = *(*int32)(unsafe.Add(e, uint32(eX)+112))
	bU = 0
	m.StepsLeft = h - 1
	eY = Fn5610(m, gu, bU, eV, bU, eX)
	e = m.M
	h = m.StepsLeft
	if eY == bU {
		e7 = 0
		goto N
	}
	gv = *(*int32)(unsafe.Add(e, uint32(j)+4))
	eZ = gv
	bV = eY
	goto aW
aZ:
	gt = 1
	*(*uint8)(unsafe.Add(e, uint32(bT)+73)) = uint8(gt)
	W = 0
	goto n
aX:
	base.MemoryCopy(m, bV, eZ, e0)
	goto aY
M:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = e6
	e7 = e1
	goto N
aT:
	gx = 1
	*(*uint8)(unsafe.Add(e, uint32(bW)+73)) = uint8(gx)
	W = 0
	goto n
av:
	aB = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aB == l0+24 {
		goto a0
	}
	a6 = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if a6 == 0 {
		goto a1
	}
	if 536870911 < uint32(a6) {
		goto a2
	}
	a7 = 1
	fa = a6 << 2
	aj = a6<<(uint(a7)%32) | base.B2i32(uint32(a7) < uint32(a7<<(uint(0-base.I32_clz(fa-a7))%32)-fa))
O:
	if l0+24 == aB {
		goto a3
	}
	fh = 1
	fi = aj << (uint(fh) % 32)
	m.StepsLeft = h - 1
	fj = Fn1064(m, aB, fi)
	e = m.M
	h = m.StepsLeft
	if fj != 0 {
		fm = fj
		goto P
	}
	b1 = *(*int32)(unsafe.Add(e, uint32(j)))
	if b1&1 == 0 {
		goto a4
	}
	fk = b1 & -2
	gK = *(*int32)(unsafe.Add(e, uint32(fk)+112))
	m.StepsLeft = h - 1
	fl = Fn5610(m, gK, 2, fi, aB, fk)
	e = m.M
	h = m.StepsLeft
	if fl != 0 {
		fm = fl
		goto P
	}
	X = 0
o:
	if X == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	fo = gL
	goto aw
a2:
	bX = *(*int32)(unsafe.Add(e, uint32(j)))
	if bX&1 != 0 {
		goto a5
	}
	gE = 1
	*(*uint8)(unsafe.Add(e, uint32(bX)+74)) = uint8(gE)
	X = 0
	goto o
a0:
	aj = 64
	goto O
a1:
	aj = 1
	goto O
a5:
	m.StepsLeft = h - 1
	Fn6732(m, bX&-2)
	e = m.M
	h = m.StepsLeft
	X = 0
	goto o
Q:
	X = fn
	goto o
a3:
	fb = aj << 1
	m.StepsLeft = h - 1
	fc = Fn1061(m, fb)
	e = m.M
	h = m.StepsLeft
	if fc == 0 {
		goto a6
	}
	ff = aB
	b0 = fc
a7:
	gI = *(*int32)(unsafe.Add(e, uint32(j)+8))
	fg = gI << 1
	if fg != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = b0
	X = 1
	goto o
a6:
	bY = *(*int32)(unsafe.Add(e, uint32(j)))
	if bY&1 == 0 {
		goto ba
	}
	fd = bY & -2
	gG = *(*int32)(unsafe.Add(e, uint32(fd)+112))
	bZ = 0
	m.StepsLeft = h - 1
	fe = Fn5610(m, gG, bZ, fb, bZ, fd)
	e = m.M
	h = m.StepsLeft
	if fe == bZ {
		fn = 0
		goto Q
	}
	gH = *(*int32)(unsafe.Add(e, uint32(j)+4))
	ff = gH
	b0 = fe
	goto a7
ba:
	gF = 1
	*(*uint8)(unsafe.Add(e, uint32(bY)+73)) = uint8(gF)
	X = 0
	goto o
a8:
	base.MemoryCopy(m, b0, ff, fg)
	goto a9
P:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = fm
	fn = fh
	goto Q
a4:
	gJ = 1
	*(*uint8)(unsafe.Add(e, uint32(b1)+73)) = uint8(gJ)
	X = 0
	goto o
y:
	iY = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	iZ = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	if l2 != 0 {
		goto bb
	}
	fJ = 2
bc:
	m.StepsLeft = h - 1
	i0 = Fn3179(m, iY, iZ, fJ, b3)
	e = m.M
	h = m.StepsLeft
	a8 = i0
	goto C
c:
	fC = p << 3
	iP = *(*int32)(unsafe.Add(e, uint32(fC)+uint32(_consts[21])))
	b4 = l2
	fD = b3
	b5 = iP
bd:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	iQ = int32(*(*uint16)(unsafe.Add(e, uint32(b4))))
	iR = int32(*(*uint8)(unsafe.Add(e, uint32(b5))))
	if iQ != iR {
		g = f
		goto a
	}
	fE = 1
	fF = fD - fE
	if fF != 0 {
		b4 = b4 + 2
		fD = fF
		b5 = b5 + fE
		goto bd
	}
	g = fC + 25397712
	goto a
be:
	p = 32
	goto c
b:
	b6 = i<<3 + 25397712
	goto ae
bf:
	i = 51
	goto b
ad:
	iO = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	switch iO - 109 {
	case 0:
		p = 37
		goto c
	case 1:
		goto bg
	default:
		g = f
		goto a
	}
ac:
	iN = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch iN - 105 {
	case 0:
		p = 38
		goto c
	default:
		g = f
		goto a
	case 7:
		goto bh
	}
ab:
	iL = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	fB = iL - 98
	if fB == 0 {
		p = 8
		goto c
	}
	if fB != 12 {
		g = f
		goto a
	}
	iM = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch iM - 99 {
	case 0:
		p = 7
		goto c
	default:
		g = f
		goto a
	case 3:
		goto bi
	}
aa:
	iJ = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch iJ - 100 {
	case 0:
		p = 9
		goto c
	case 1:
		goto bj
	case 2:
		goto bk
	default:
		g = f
		goto a
	case 12:
		goto bl
	}
Z:
	in = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch in - 100 {
	case 0:
		p = 10
		goto c
	case 1:
		goto be
	default:
		g = f
		goto a
	case 5:
		goto bm
	case 12:
		goto bn
	case 14:
		goto bo
	case 15:
		goto bp
	case 16:
		goto bq
	}
Y:
	hD = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	switch hD - 97 {
	case 0:
		goto br
	default:
		g = f
		goto a
	case 2:
		goto bs
	case 4:
		goto bt
	case 8:
		goto bu
	case 11:
		goto bv
	case 13:
		goto bw
	case 14:
		goto bx
	case 18:
		goto by
	}
X:
	hc = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	switch hc - 105 {
	case 0:
		goto bz
	default:
		g = f
		goto a
	case 3:
		goto bA
	case 6:
		goto bB
	case 10:
		goto bC
	case 11:
		goto bD
	case 12:
		goto bE
	}
W:
	g2 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	switch g2 - 114 {
	case 0:
		goto bF
	default:
		g = f
		goto a
	case 2:
		goto bG
	case 5:
		goto bH
	case 7:
		goto bI
	}
V:
	gX = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	switch gX - 102 {
	case 0:
		goto bJ
	default:
		g = f
		goto a
	case 8:
		goto bK
	case 9:
		goto bL
	case 13:
	}
	g1 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if g1 != 97 {
		g = f
		goto a
	}
	i = 43
	goto b
bL:
	g0 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if g0 != 100 {
		g = f
		goto a
	}
	i = 11
	goto b
bK:
	gZ = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if gZ != 105 {
		g = f
		goto a
	}
	i = 17
	goto b
bJ:
	gY = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch gY - 105 {
	case 0:
		i = 16
		goto b
	default:
		g = f
		goto a
	case 6:
		goto bf
	}
bI:
	ha = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if ha != 116 {
		g = f
		goto a
	}
	hb = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hb != 114 {
		g = f
		goto a
	}
	i = 24
	goto b
bH:
	g8 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if g8 != 110 {
		g = f
		goto a
	}
	g9 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g9 != 101 {
		g = f
		goto a
	}
	i = 19
	goto b
bG:
	g6 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g6 != 101 {
		g = f
		goto a
	}
	g7 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch g7 - 103 {
	case 0:
		i = 48
		goto b
	default:
		g = f
		goto a
	case 5:
		goto bM
	case 12:
		goto bN
	}
bF:
	g3 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	fv = g3 - 102
	if fv != 0 {
		goto bO
	}
	g4 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g4 != 111 {
		g = f
		goto a
	}
	i = 14
	goto b
bP:
	g5 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if g5 != 97 {
		g = f
		goto a
	}
	i = 27
	goto b
bO:
	if fv == 16 {
		goto bP
	}
	g = f
	goto a
bN:
	i = 52
	goto b
bM:
	i = 49
	goto b
bE:
	hy = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	fw = hy - 101
	if fw != 0 {
		goto bQ
	}
	hz = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hz != 109 {
		g = f
		goto a
	}
	hA = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hA != 110 {
		g = f
		goto a
	}
	i = 36
	goto b
bD:
	ht = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch ht - 109 {
	case 0:
		goto bR
	default:
		g = f
		goto a
	case 10:
		goto bS
	}
bC:
	ho = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	switch ho - 97 {
	case 0:
		goto bT
	default:
		g = f
		goto a
	case 11:
		goto bU
	}
bB:
	hl = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hl != 102 {
		g = f
		goto a
	}
	hm = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hm != 114 {
		g = f
		goto a
	}
	hn = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hn != 109 {
		g = f
		goto a
	}
	i = 47
	goto b
bA:
	hi = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hi != 110 {
		g = f
		goto a
	}
	hj = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hj != 117 {
		g = f
		goto a
	}
	hk = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hk != 108 {
		g = f
		goto a
	}
	i = 2
	goto b
bz:
	hd = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch hd - 116 {
	case 0:
		goto bV
	default:
		g = f
		goto a
	case 2:
	}
	hg = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hg != 100 {
		g = f
		goto a
	}
	hh = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hh != 111 {
		g = f
		goto a
	}
	i = 28
	goto b
bV:
	he = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if he != 115 {
		g = f
		goto a
	}
	hf = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hf != 104 {
		g = f
		goto a
	}
	i = 22
	goto b
bU:
	hr = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hr != 101 {
		g = f
		goto a
	}
	hs = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hs != 101 {
		g = f
		goto a
	}
	i = 12
	goto b
bT:
	hp = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hp != 99 {
		g = f
		goto a
	}
	hq = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hq != 101 {
		g = f
		goto a
	}
	i = 4
	goto b
bS:
	hw = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hw != 104 {
		g = f
		goto a
	}
	hx = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hx != 105 {
		g = f
		goto a
	}
	i = 30
	goto b
bR:
	hu = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hu != 97 {
		g = f
		goto a
	}
	hv = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hv != 101 {
		g = f
		goto a
	}
	i = 50
	goto b
bW:
	hB = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if hB != 101 {
		g = f
		goto a
	}
	hC = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hC != 114 {
		g = f
		goto a
	}
	i = 1
	goto b
bQ:
	if fw == 15 {
		goto bW
	}
	g = f
	goto a
by:
	id = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch id - 99 {
	case 0:
		goto bX
	default:
		g = f
		goto a
	case 3:
		goto bY
	}
bx:
	h9 = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if h9 != 116 {
		g = f
		goto a
	}
	ia = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if ia != 104 {
		g = f
		goto a
	}
	ib = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ib != 114 {
		g = f
		goto a
	}
	ic = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if ic != 119 {
		g = f
		goto a
	}
	i = 23
	goto b
bw:
	h4 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if h4 != 115 {
		g = f
		goto a
	}
	fy = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if fy != 117 {
		goto bZ
	}
	h7 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h7 != 105 {
		g = f
		goto a
	}
	h8 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if h8 != 103 {
		g = f
		goto a
	}
	i = 26
	goto b
bv:
	hX = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	switch hX - 119 {
	case 0:
		goto b0
	default:
		g = f
		goto a
	case 2:
		goto b1
	}
bu:
	hT = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hT != 97 {
		g = f
		goto a
	}
	hU = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hU != 119 {
		g = f
		goto a
	}
	hV = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hV != 97 {
		g = f
		goto a
	}
	hW = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hW != 116 {
		g = f
		goto a
	}
	i = 45
	goto b
bt:
	hM = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	fx = hM - 101
	if fx != 0 {
		goto b2
	}
	hN = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hN != 100 {
		g = f
		goto a
	}
	hO = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hO != 114 {
		g = f
		goto a
	}
	hP = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hP != 102 {
		g = f
		goto a
	}
	i = 46
	goto b
bs:
	hI = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hI != 99 {
		g = f
		goto a
	}
	hJ = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hJ != 97 {
		g = f
		goto a
	}
	hK = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hK != 116 {
		g = f
		goto a
	}
	hL = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hL != 104 {
		g = f
		goto a
	}
	i = 5
	goto b
br:
	hE = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hE != 98 {
		g = f
		goto a
	}
	hF = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hF != 114 {
		g = f
		goto a
	}
	hG = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hG != 101 {
		g = f
		goto a
	}
	hH = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hH != 107 {
		g = f
		goto a
	}
	i = 3
	goto b
b3:
	hQ = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	if hQ != 115 {
		g = f
		goto a
	}
	hR = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hR != 114 {
		g = f
		goto a
	}
	hS = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if hS != 112 {
		g = f
		goto a
	}
	i = 35
	goto b
b2:
	if fx == 16 {
		goto b3
	}
	g = f
	goto a
b1:
	h1 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if h1 != 100 {
		g = f
		goto a
	}
	h2 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if h2 != 105 {
		g = f
		goto a
	}
	h3 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h3 != 101 {
		g = f
		goto a
	}
	i = 56
	goto b
b0:
	hY = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if hY != 101 {
		g = f
		goto a
	}
	hZ = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if hZ != 104 {
		g = f
		goto a
	}
	h0 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h0 != 105 {
		g = f
		goto a
	}
	i = 29
	goto b
bZ:
	if fy != 97 {
		g = f
		goto a
	}
	h5 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if h5 != 121 {
		g = f
		goto a
	}
	h6 = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if h6 != 99 {
		g = f
		goto a
	}
	i = 44
	goto b
bY:
	ik = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if ik != 101 {
		g = f
		goto a
	}
	il = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if il != 97 {
		g = f
		goto a
	}
	im = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if im == 108 {
		i = f
		goto b
	}
	g = f
	goto a
bX:
	ie = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	switch ie - 115 {
	case 0:
		goto b4
	case 1:
	default:
		g = f
		goto a
	}
	ii = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ii != 110 {
		g = f
		goto a
	}
	ij = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if ij != 111 {
		g = f
		goto a
	}
	i = 6
	goto b
b4:
	ig = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ig != 97 {
		g = f
		goto a
	}
	ih = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if ih != 108 {
		g = f
		goto a
	}
	i = 33
	goto b
bq:
	iA = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+10)))
	fz = iA - 102
	if fz != 0 {
		goto b5
	}
	iB = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if iB != 111 {
		g = f
		goto a
	}
	iC = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iC != 121 {
		g = f
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iD != 112 {
		g = f
		goto a
	}
	iE = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if iE != 101 {
		g = f
		goto a
	}
	i = 25
	goto b
bp:
	io = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	switch io - 114 {
	case 0:
		goto b6
	default:
		g = f
		goto a
	case 2:
		goto b7
	}
bo:
	p = 20
	goto c
bn:
	p = 42
	goto c
bm:
	p = 31
	goto c
b7:
	it = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+10)))
	switch it - 99 {
	case 0:
		goto b8
	default:
		g = f
		goto a
	case 5:
		goto b9
	}
b6:
	ip = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+10)))
	if ip != 101 {
		g = f
		goto a
	}
	iq = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iq != 111 {
		g = f
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if ir != 117 {
		g = f
		goto a
	}
	is = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if is != 99 {
		g = f
		goto a
	}
	i = 54
	goto b
b9:
	ix = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if ix != 99 {
		g = f
		goto a
	}
	iy = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iy != 119 {
		g = f
		goto a
	}
	iz = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iz != 105 {
		g = f
		goto a
	}
	i = 21
	goto b
b8:
	iu = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if iu != 105 {
		g = f
		goto a
	}
	iv = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iv != 116 {
		g = f
		goto a
	}
	iw = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iw != 97 {
		g = f
		goto a
	}
	i = 53
	goto b
ca:
	iF = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+8)))
	if iF != 101 {
		g = f
		goto a
	}
	iG = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	if iG != 97 {
		g = f
		goto a
	}
	iH = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+4)))
	if iH != 114 {
		g = f
		goto a
	}
	iI = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+6)))
	if iI != 103 {
		g = f
		goto a
	}
	i = 55
	goto b
b5:
	if fz == 14 {
		goto ca
	}
	g = f
	goto a
bl:
	iK = int32(*(*uint16)(unsafe.Add(e, uint32(l2)+2)))
	fA = iK - 97
	if fA == 0 {
		p = 39
		goto c
	}
	if fA != 17 {
		g = f
		goto a
	}
	p = 40
	goto c
bk:
	p = 13
	goto c
bj:
	p = 34
	goto c
bi:
	p = 15
	goto c
bh:
	p = 41
	goto c
bg:
	p = 18
	goto c
bb:
	fJ = l2
	goto bc
am:
	fL = 18
	*(*uint8)(unsafe.Add(e, uint32(ak))) = uint8(fL)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(fL)
	i4 = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	i5 = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	i6 = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int32)(unsafe.Add(e, uint32(ak)+16)) = a8
	*(*int64)(unsafe.Add(e, uint32(ak)+4)) = base.I64_extend_i32_u(i4+int32(uint32(i5-i6)>>1))<<32 | fO
	a9 = b8
	goto s
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, g, av, aw, d, ax, ay, H, I, i, az, J, v, K, w, L int32
	var x, N, aA, aB, aC, O, P, Q, k, o, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, R, S, aP, aQ, aR, aS, aT, T, U, j int32
	var aU, V, y, W, z, X, A, Y, aV, aW, aX, Z, aa, ab, l, p int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ac, ad, ba, bb int32
	var bc, bd, be, ae, bf, bg, bh, B, C, h, af, bi, ag, bj, bk, bl int32
	var n, bm, bn, ah, bo, bp, bq, br, D, bs, ai, bt, q, bu, bv, aj int32
	var bw, bx, by, ak, bz, al, E, bA, r, bB, am, bC, bD, bE, F, bF int32
	var e, an, c, bG, bH, bI, f, bJ, ao, bK, s, bL, bM, bN, bO, ap int32
	var t, G, bP, bQ, bR, aq, bS, u, bT int32
	var bU, ar, as, at, bV, bW, bX, bY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aF, aI, aL, aO, aT, aX, a0, a3, a6, a9, be, bk, bn, bP
	au = m.G0
	g = au - 32
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if av != 0 {
		goto i
	}
	ai = 0
	bt = m.G0
	q = bt - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	m.StepsLeft = b - 1
	bu = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = 0
	bS = m.G0
	u = bS - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	m.StepsLeft = b - 1
	bT = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bT
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G != 0 {
		goto l
	}
m:
	m.G0 = g + 32
	m.StepsLeft = b
	return t
a:
	bE = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bE+160)))
	bF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 3
	if l2 != 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if bL == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.StepsLeft = b - 1
	bO = Fn3502(m, bN, l1, 1)
	a = m.M
	b = m.StepsLeft
	ap = bO
o:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bF
	t = ap
	goto d
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj == 0 {
		goto h
	}
	bw = 0
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if bx == bw {
		goto h
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(by)
h:
	ak = 0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bz != 0 {
		t = ak
		goto d
	}
	if D == 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bv != 0 {
		goto a
	}
	goto g
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(ax) {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	I = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if I != 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if U != 0 {
		goto v
	}
w:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+3260))
	switch bh - 3 {
	case 0:
		goto x
	case 1:
		B = 29
		C = 8505312
		goto e
	default:
	case 3:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600757
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = I
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch az {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605244
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto u
b:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T != 0 {
		i = T
		goto z
	}
	goto D
B:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, i+12, 8500685)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	S = i - 4
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, S, d)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	J = *(*int32)(unsafe.Add(a, uint32(i-40)))
	if J == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i-44)))
	K = J << 2
	w = K - 4
	L = 12
	if w&L != L {
		goto E
	}
	Q = v
F:
	if uint32(w) < 12 {
		goto b
	}
	k = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 8453941
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, d, k, o)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, k+4, o)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, d, k+8, o)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, k+12, o)
	a = m.M
	b = m.StepsLeft
	R = k + 16
	if R != v+K {
		k = R
		goto G
	}
	goto b
E:
	x = v
	N = 0 - (int32(uint32(w)>>2)+1)&3
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, x, 8453941)
	a = m.M
	b = m.StepsLeft
	O = x + 4
	P = N + 1
	if P != 0 {
		x = O
		N = P
		goto H
	}
	Q = O
	goto F
v:
	j = U
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch aU {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605244
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto w
c:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae != 0 {
		j = ae
		goto I
	}
	goto M
K:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, d, j+12, 8500685)
	a = m.M
	b = m.StepsLeft
	goto c
L:
	ad = j - 4
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, ad, d)
	a = m.M
	b = m.StepsLeft
	goto c
J:
	V = *(*int32)(unsafe.Add(a, uint32(j-40)))
	if V == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j-44)))
	W = V << 2
	z = W - 4
	X = 12
	if z&X != X {
		goto N
	}
	ab = y
O:
	if uint32(z) < 12 {
		goto c
	}
	l = ab
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 8453941
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, d, l, p)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, l+4, p)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, d, l+8, p)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, d, l+12, p)
	a = m.M
	b = m.StepsLeft
	ac = l + 16
	if ac != y+W {
		l = ac
		goto P
	}
	goto c
N:
	A = y
	Y = 0 - (int32(uint32(z)>>2)+1)&3
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, d, A, 8453941)
	a = m.M
	b = m.StepsLeft
	Z = A + 4
	aa = Y + 1
	if aa != 0 {
		A = Z
		Y = aa
		goto Q
	}
	ab = Z
	goto O
e:
	h = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h != 0 {
		goto R
	}
S:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+3276))
	if br != 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if D == 0 {
		goto r
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 0 < bU {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bs&1 != 0 {
		goto a
	}
	if D == 1 {
		t = 0
		goto d
	}
	goto g
y:
	B = 30
	C = 8505284
	goto e
x:
	B = 28
	C = 8526363
	goto e
R:
	af = 0
	bi = g + 12
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bj) <= uint32(ag) {
		goto T
	}
U:
	bk = 4
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+4))))
	n = bl + ag*40
	bm = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(C))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+4)), uint32(af))
	bn = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bi))
	ah = 1
	bo = af | B<<16 | ah
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+32)), uint32(bo))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+24)), uint32(bm))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	bq = bp + ah
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(bq))
	goto S
T:
	m.StepsLeft = b - 1
	Fn5250(m, h)
	a = m.M
	b = m.StepsLeft
	goto U
p:
	al = 16
	E = g + al
	bA = m.G0
	r = bA - al
	m.G0 = r
	bB = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	am = Fn918(m, bB, 1, r+8)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	ar = *(*int64)(unsafe.Add(a, uint32(r)+8))
	as = 1000000000
	at = base.I64_div_u_s(ar, as)
	*(*int64)(unsafe.Add(a, uint32(E))) = at
	bV = ar - at*as
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(bV)
W:
	m.G0 = r + 16
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bD != 0 {
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	bX = int64(*(*int32)(unsafe.Add(a, uint32(g)+24)))
	bY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if uint64(bW) <= uint64(bX+bY*1000000000) {
		t = ak
		goto d
	}
	goto q
V:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC+40))) = am
	goto W
n:
	e = 0
	an = m.G0
	c = (an - 2688) & -64
	m.G0 = c
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2632)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(c)+2624)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2560)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+2304)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+2240)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1984)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1600)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1344)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1280)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1024)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+960)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+704)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	bH = Fn3701(m, c, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3702(m, c)
	a = m.M
	b = m.StepsLeft
	if bH == e {
		s = e
		goto f
	}
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2632)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(c)+2624)) = 0
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2560)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+2304)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+2240)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1984)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1600)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1344)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1280)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1024)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+960)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+704)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	bJ = Fn3701(m, c, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3702(m, c)
	a = m.M
	b = m.StepsLeft
	if bJ == f {
		s = e
		goto f
	}
	ao = 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if bK == 0 {
		s = ao
		goto f
	}
	m.StepsLeft = b - 1
	Fn3565(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = ao
f:
	m.G0 = an
	ap = s
	goto o
l:
	bP = 8
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	bR = bQ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+8)), uint32(bR))
	goto m
}
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aG, bF, aH, bG, bH, aI, s, bI, v, bJ, bK, w, K, L, N int32
	var bL, bM, O, d, aJ, aK, f, aL, aM, k, aN, aO, aP, P, x, o int32
	var bN, bO, aQ, bP, aR, bQ, bR, aS, bS, bT, y, bU, bV, z, Q, R int32
	var S, bW, bX, T, c, p, bY, aT, A, bZ, aU, aV, B, U, t, b0 int32
	var b1, b2, V, aW, b3, aX, aY, W, X, aZ, b4, b5, Y, C, a0, Z int32
	var a1, aa, ab, b6, ac, r, e, b7, D, b8, b9, E, ad, ae, af, ca int32
	var cb, ag, j, a2, a3, cc, a4, cd, a5, a6, ah, ai, a7, ce, cf, aj int32
	var cg, a8, ak, a9, ch, ba, al, ci, bb, am, bc, cj, bd, be, an, ao int32
	var bf, ck, cl, ap, aq, bg, cm, bh, bi, ar, as, bj, cn, co, at, cp int32
	var cq, F, cr, cs, G, au, av, aw, ct, cu, ax, g, cv, H, cw, cx int32
	var cy, cz, cA, cB, cC, ay, bk, cD, I, cE, cF, bl, bm, bn, cG, cH int32
	var bo, bp, bq, br, cI, az, u, bs, h, bt, bu, l, bv, bw, bx, aA int32
	var J, q, cJ, cK, by, cL, bz, cM, cN, bA, cO, cP, aB, aC, cQ, aD int32
	var bB, cR, bC, cS, bD, cT, bE, cU, cV, cW, cX, aE, cY, n, aF, cZ int32
	_, _ = cT, cV
	i = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG != 0 {
		goto w
	}
	aH = 0
x:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aI = 0
	s = aH + base.B2i32(bH != aI)
	if s == aI {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bU) <= 11 {
		goto z
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = (0-Q)&7 + Q
	S = R + 12
	bW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bW) < uint32(S))|base.B2i32(uint32(S) < uint32(Q)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	if R != 0 {
		c = R
		goto A
	}
f:
	m.StepsLeft = b - 1
	bX = Fn2611(m, y, 12)
	a = m.M
	b = m.StepsLeft
	T = bX
B:
	if T == 0 {
		goto a
	}
	c = T
A:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p < s {
		goto C
	}
	aT = 0
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		r = p
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bZ == 0 {
		r = p
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = A + 4
	if aU == aV {
		r = p
		goto b
	}
	B = aU
	U = p
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(B)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+144))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V < aW {
		goto G
	}
	aX = 1
	aY = aW<<(uint(aX)%32) | aX
	m.StepsLeft = b - 1
	W = Fn11164(m, i, aY, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < X {
		goto H
	}
	Y = X
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(W+Y<<2))) = t
	C = U
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if a0 != 0 {
		goto J
	}
	aa = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aa != b6 {
		aa = ab
		goto K
	}
	ac = ab
L:
	if ac != aV {
		B = ac
		U = C
		goto E
	}
	r = C
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(b8) <= 15 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = (0-ad)&7 + ad
	af = ae + 16
	ca = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(ca) < uint32(af))|base.B2i32(uint32(af) < uint32(ad)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = af
	if ae != 0 {
		j = ae
		goto N
	}
i:
	m.StepsLeft = b - 1
	cb = Fn2611(m, D, 16)
	a = m.M
	b = m.StepsLeft
	ag = cb
O:
	if ag == 0 {
		goto a
	}
	j = ag
N:
	a2 = 4
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = 25409020
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc == a3 {
		goto P
	}
	ak = a2
Q:
	if ak&21 != 4 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < a9 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak | 16
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am < bc {
		goto T
	}
	bd = 1
	be = bc<<(uint(bd)%32) | bd
	m.StepsLeft = b - 1
	an = Fn11164(m, i, be, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ao {
		goto U
	}
	ap = ao
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(an+ap<<2))) = j
h:
	if r == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq < bg {
		goto W
	}
	bh = 1
	bi = bg<<(uint(bh)%32) | bh
	m.StepsLeft = b - 1
	ar = Fn11164(m, i, bi, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < as {
		goto X
	}
	at = as
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 1
	*(*int32)(unsafe.Add(a, uint32(ar+at<<2))) = r
k:
	if s == 1 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(cr) <= 15 {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)+4))
	av = (0-au)&7 + au
	aw = av + 16
	ct = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(ct) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aw
	if av != 0 {
		g = av
		goto ab
	}
l:
	m.StepsLeft = b - 1
	cu = Fn2611(m, F, 16)
	a = m.M
	b = m.StepsLeft
	ax = cu
ac:
	if ax == 0 {
		goto a
	}
	g = ax
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 25408364
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+28))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+32))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cC < 2 {
		az = g
		goto m
	}
	ay = 4
	bk = 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(cD+ay)))
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+28))
	m.StepsLeft = b - 1
	bl = m.T0[cF].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bl < bm {
		goto ae
	}
	bn = bm
af:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+32))
	m.StepsLeft = b - 1
	bo = m.T0[cH].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bo < bp {
		goto ag
	}
	bq = bo
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = bk + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br < cI {
		ay = ay + 4
		bk = br
		goto ad
	}
	az = g
m:
	m.StepsLeft = b - 1
	u = Fn4075(m, az, l1, l2)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if bs == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	if h == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt == 0 {
		goto ai
	}
	l = bt
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(u) < uint32(bv) {
		goto aj
	}
	if uint32(u) <= uint32(bv) {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bx != 0 {
		l = bx
		goto n
	}
	aA = l
	J = l + 4
p:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cY = m.G0
	n = cY - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8402548
	aF = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, aF, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	cZ = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn973(m, cZ, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aF
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return aE
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	bB = 0
	cR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bB < cS {
		goto al
	}
r:
	m.StepsLeft = b - 1
	cV = Fn3887(m, bC, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(aC)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	m.StepsLeft = b - 1
	Fn4070(m, cX, aB)
	a = m.M
	b = m.StepsLeft
	aE = aB
	goto d
w:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bF
	goto x
y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(bJ) <= 43 {
		goto am
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = (0-K)&7 + K
	N = L + 44
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(bL) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	if L != 0 {
		d = L
		goto an
	}
s:
	m.StepsLeft = b - 1
	bM = Fn2611(m, v, 44)
	a = m.M
	b = m.StepsLeft
	O = bM
ao:
	if O == 0 {
		goto a
	}
	d = O
an:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407368
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if aK == aJ {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	if f == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL == 0 {
		goto ap
	}
	k = aL
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(d) < uint32(aN) {
		goto aq
	}
	if uint32(d) <= uint32(aN) {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aP != 0 {
		k = aP
		goto t
	}
	P = k
	x = k + 4
v:
	m.StepsLeft = b - 1
	o = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	bK = Fn2612(m, v, 44)
	a = m.M
	b = m.StepsLeft
	O = bK
	goto ao
e:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bT == 0 {
		aE = d
		goto d
	}
	aB = d
	aC = l1 + 1076
	goto q
u:
	goto e
ap:
	aM = f + 4
	P = aM
	x = aM
	goto v
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO != 0 {
		k = aO
		goto t
	}
	P = k
	x = k
	goto v
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if aQ != 0 {
		goto as
	}
	aR = o
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bQ, aR)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bR + aS
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bS + aS
	goto u
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	aR = bP
	goto at
z:
	m.StepsLeft = b - 1
	bV = Fn2612(m, y, 12)
	a = m.M
	b = m.StepsLeft
	T = bV
	goto B
C:
	m.StepsLeft = b - 1
	bY = Fn11164(m, i, s, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	aT = bY
	goto D
F:
	C = t
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b3+V<<2))) = t
	C = U
	goto g
H:
	aZ = X << 2
	if aZ != 0 {
		goto au
	}
av:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = b5
	goto I
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, W, b4, aZ)
	goto av
J:
	Z = a0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a1 != 0 {
		Z = a1
		goto aw
	}
	ac = Z
	goto L
M:
	m.StepsLeft = b - 1
	b9 = Fn2612(m, D, 16)
	a = m.M
	b = m.StepsLeft
	ag = b9
	goto O
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < a4 {
		goto ax
	}
	a5 = 1
	a6 = a4<<(uint(a5)%32) | a5
	m.StepsLeft = b - 1
	ah = Fn4037(m, i, a6)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < ai {
		goto ay
	}
	aj = ai
az:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj + 1
	*(*int64)(unsafe.Add(a, uint32(ah+aj<<3))) = 4785070309113856
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = cg ^ 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a8
	ak = a8
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = 4785070309113856
	goto aA
ay:
	a7 = ai << 3
	if a7 != 0 {
		goto aB
	}
aC:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = cf
	goto az
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, ah, ce, a7)
	goto aC
R:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = a9
	al = ch
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ci) < 65536 {
		goto j
	}
	bb = ba - 1
	if bb != 0 {
		ba = bb
		al = al + 8
		goto aD
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cj+am<<2))) = j
	goto h
U:
	bf = ao << 2
	if bf != 0 {
		goto aE
	}
aF:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cl
	goto V
aE:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, an, ck, bf)
	goto aF
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cm+aq<<2))) = r
	goto k
X:
	bj = as << 2
	if bj != 0 {
		goto aG
	}
aH:
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = co
	goto Y
aG:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, ar, cn, bj)
	goto aH
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	az = cq
	goto m
aa:
	m.StepsLeft = b - 1
	cs = Fn2612(m, F, 16)
	a = m.M
	b = m.StepsLeft
	ax = cs
	goto ac
ae:
	bn = bl
	goto af
ag:
	bq = bp
	goto ah
c:
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if cP != 1 {
		aE = u
		goto d
	}
	aB = u
	aC = l1 + 1076
	goto q
o:
	goto c
ai:
	bu = h + 4
	aA = bu
	J = bu
	goto p
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if bw != 0 {
		l = bw
		goto n
	}
	aA = l
	J = l
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(cK)))
	if by != 0 {
		goto aI
	}
	bz = q
aJ:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn3977(m, cM, bz)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cN + bA
	cO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cO + bA
	goto o
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	bz = cL
	goto aJ
al:
	bD = bB
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cT = Fn3887(m, bC, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	bE = bD + 1
	cU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bE < cU {
		bD = bE
		goto aK
	}
	goto r
	goto r
}
func Fn4847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, ar, as, u, at, au, av, v, aw, ax, f, ay, az, aA int32
	var w, aB, aC, aD, aE, aF, aG, aH, x, aI, aJ, aK, y, aL, aM, g int32
	var aN, aO, aP, z, aQ, aR, aS, aT, aU, A, aV, aW, aX, B, aY, aZ int32
	var a0, C, a1, a2, D, a3, a4, E, a5, a6, a7, F, a8, a9, h, ba int32
	var bb, bc, G, bd, be, bf, bg, bh, bi, bj, bk, bl, H, I, bm, bn int32
	var bo, J, bp, bq, br, K, bs, bt, i, bu, bv, bw, L, bx, N, by int32
	var bz, bA, O, j, bB, bC, P, bD, bE, bF, Q, bG, bH, k, bI, bJ int32
	var bK, R, bL, bM, bN, bO, bP, bQ, bR, bS, bT, S, T, bU, bV, bW int32
	var U, bX, bY, bZ, V, b0, b1, l, b2, b3, b4, W, b5, X, b6, b7 int32
	var b8, Y, n, b9, ca, Z, cb, cc, cd, aa, ce, cf, o, cg, ch, ci int32
	var ab, cj, ck, cl, cm, cn, ac, co, cp, cq, ad, cr, cs, ct, ae, cu int32
	var cv, af, cw, cx, ag, cy, cz, cA, ah, cB, cC, p, cD, cE, cF, ai int32
	var cG, cH, cI, cJ, cK, aj, cL, cM, cN, ak, cO, cP, cQ, al, cR, cS int32
	var q, cT, cU, cV, am, cW, cX, cY, cZ, c0, an, r, s, c1, c2, c3 int32
	var ao, c4, c5, c6, c7, c8, ap, t int32
	var c9, aq int64
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	aq = base.I64_rotl(c9<<32+541165879296, int64(31))
	if 6 < uint64(aq) {
		goto a
	}
	switch base.I32_wrap_i64(aq) - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3, 4:
		goto a
	case 5:
		goto e
	default:
	}
	if d == e {
		goto f
	}
	Z = d
g:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = 11
	*(*uint8)(unsafe.Add(a, uint32(Z+cb))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa
	o = aa
h:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cg == o {
		goto i
	}
	ab = o
j:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+cj))) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cl + 1
k:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cn + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == co {
		goto l
	}
	ad = ac
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = 243
	*(*uint8)(unsafe.Add(a, uint32(ad+cr))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = ct + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = ae
n:
	s = af
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c1 == s {
		goto p
	}
	ao = s
q:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+c4))) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c6 + 1
r:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c8 + ap
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t + ap
	m.StepsLeft = b - 1
	Fn4706(m, l0, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return t
a:
	if d == e {
		goto s
	}
	ag = d
t:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = 10
	*(*uint8)(unsafe.Add(a, uint32(ag+cy))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = cA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	p = ah
u:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cD == p {
		goto v
	}
	ai = p
w:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+cG))) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cI + 1
x:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cK + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj == cL {
		goto y
	}
	ak = aj
z:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cP = 244
	*(*uint8)(unsafe.Add(a, uint32(ak+cO))) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	q = al
A:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cT == q {
		goto B
	}
	am = q
C:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cW))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cY + 1
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c0 + an
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r + an
	m.StepsLeft = b - 1
	Fn4706(m, l0, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return r
c:
	if d == e {
		goto E
	}
	P = d
F:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = 3
	*(*uint8)(unsafe.Add(a, uint32(P+bD))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	k = Q
G:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bI == k {
		goto H
	}
	R = k
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(R+bL))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bN + 1
J:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bP + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[25])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+2112))
	S = l0 + 16
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == bU {
		goto K
	}
	U = T
L:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = 69
	*(*uint8)(unsafe.Add(a, uint32(U+bX))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	l = V
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b2 == l {
		goto N
	}
	W = l
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+b5))) = uint8(X)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6 + X
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b8 + Y
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(bT), 8)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n + Y
	m.StepsLeft = b - 1
	Fn4706(m, l0, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return n
b:
	if d == e {
		goto Q
	}
	E = d
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = 2
	*(*uint8)(unsafe.Add(a, uint32(E+a5))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	h = F
S:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ba == h {
		goto T
	}
	G = h
U:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(G+bd))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bf + 1
V:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bh + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+1300))
	H = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == bm {
		goto W
	}
	J = I
X:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = 69
	*(*uint8)(unsafe.Add(a, uint32(J+bp))) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = br + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	i = K
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bu == i {
		goto Z
	}
	L = i
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+bx))) = uint8(N)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = by + N
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bA + O
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(bl), 8)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j + O
	m.StepsLeft = b - 1
	Fn4706(m, l0, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return j
d:
	if d == e {
		goto ac
	}
	x = d
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = 6
	*(*uint8)(unsafe.Add(a, uint32(x+aI))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	g = y
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN == g {
		goto af
	}
	z = g
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aQ))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + 1
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aU + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == aV {
		goto ai
	}
	B = A
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = 246
	*(*uint8)(unsafe.Add(a, uint32(B+aY))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	D = C
ak:
	s = D
	goto o
e:
	if d == e {
		goto al
	}
	u = d
am:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(u+at))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = av + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	f = v
an:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == f {
		goto ao
	}
	w = f
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
ar:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = ax
	goto an
al:
	m.StepsLeft = b - 1
	ar = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto ar
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = as
	goto am
as:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto aq
ao:
	m.StepsLeft = b - 1
	az = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto as
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = aA
	goto ap
at:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = aM
	goto ae
ac:
	m.StepsLeft = b - 1
	aG = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = aH
	goto ad
au:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	goto ah
af:
	m.StepsLeft = b - 1
	aO = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto au
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = aP
	goto ag
av:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = a2
	goto ak
ai:
	m.StepsLeft = b - 1
	aW = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto av
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = aX
	goto aj
aw:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = a9
	goto S
Q:
	m.StepsLeft = b - 1
	a3 = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = a4
	goto R
ax:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bg)
	goto V
T:
	m.StepsLeft = b - 1
	bb = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = bc
	goto U
ay:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = bt
	goto Y
W:
	m.StepsLeft = b - 1
	bn = Fn1773(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto ay
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = bo
	goto X
az:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bz)
	goto ab
Z:
	m.StepsLeft = b - 1
	bv = Fn1773(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto az
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = bw
	goto aa
aA:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = bH
	goto G
E:
	m.StepsLeft = b - 1
	bB = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto aA
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = bC
	goto F
aB:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bO)
	goto J
H:
	m.StepsLeft = b - 1
	bJ = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto aB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = bK
	goto I
aC:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = b1
	goto M
K:
	m.StepsLeft = b - 1
	bV = Fn1773(m, S, 1)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto aC
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = bW
	goto L
aD:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b7)
	goto P
N:
	m.StepsLeft = b - 1
	b3 = Fn1773(m, S, 1)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto aD
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = b4
	goto O
aE:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = cf
	goto h
f:
	m.StepsLeft = b - 1
	b9 = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto aE
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = ca
	goto g
aF:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cm)
	goto k
i:
	m.StepsLeft = b - 1
	ch = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto aF
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = ci
	goto j
aG:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = cv
	goto n
l:
	m.StepsLeft = b - 1
	cp = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = cq
	goto m
aH:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = cC
	goto u
s:
	m.StepsLeft = b - 1
	cw = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto aH
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = cx
	goto t
aI:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cJ)
	goto x
v:
	m.StepsLeft = b - 1
	cE = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto aI
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = cF
	goto w
aJ:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = cS
	goto A
y:
	m.StepsLeft = b - 1
	cM = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		goto aJ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = cN
	goto z
aK:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cZ)
	goto D
B:
	m.StepsLeft = b - 1
	cU = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto aK
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = cV
	goto C
aL:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(c7)
	goto r
p:
	m.StepsLeft = b - 1
	c2 = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if c2 == 0 {
		goto aL
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = c3
	goto q
}
func Fn4972(m *base.Module, l0 int32, l1 int32) int32 {
	var co uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cp, C, cq, cr, aC, cs, p, S, ct, D, h, aD, cu, cv, cw int32
	var cx, cy, aE, cz, T, E, aF, cA, aG, aH, F, cB, aI, aJ, aK, aL int32
	var U, V, W, X, Y, cC, Z, G, cD, aa, ab, cE, aM, aN, cF, cG int32
	var aO, cH, cI, aP, cJ, cK, cL, cM, ac, cN, cO, aQ, cP, cQ, aR, aS int32
	var cR, cS, aT, cT, cU, aU, cV, cW, cX, cY, ad, cZ, c0, aV, c1, aW int32
	var aX, c2, c3, r, aY, ae, af, c4, H, aZ, a0, ag, c5, c6, a1, c7 int32
	var a2, i, a3, c8, a4, c9, da, db, dc, dd, de, df, I, ah, dg, dh int32
	var di, c, a5, J, dj, dk, ai, a6, dl, a7, dm, dn, do, dp, d, a8 int32
	var dq, s, dr, aj, a9, ba, bb, ds, bc, dt, du, t, ak, bd, be, bf int32
	var dv, bg, dw, dx, u, al, bh, bi, bj, dy, bk, dz, am, an, dA, bl int32
	var dB, dC, bm, dD, bn, bo, dE, bp, bq, ao, br, dF, bs, v, w, bt int32
	var x, dG, dH, dI, dJ, dK, bu, bv, dL, bw, dM, n, dN, bx, dO, dP int32
	var dQ, by, bz, dR, bA, dS, K, dT, dU, dV, ap, bB, dW, bC, q, j int32
	var dX, bD, bE, dY, dZ, bF, bG, bH, d0, y, bI, bJ, bK, L, bL, N int32
	var aq, bM, bN, bO, ar, d1, bP, bQ, bR, bS, as, O, at, d2, bT, bU int32
	var bV, bW, e, d3, d4, bX, d5, bY, d6, f, d7, d8, bZ, k, d9, ea int32
	var eb, ec, b0, b1, ed, b2, b3, au, l, ee, ef, av, eg, eh, ei, b4 int32
	var b5, ej, aw, ek, el, em, b6, P, en, b7, ax, b8, ay, b9, az, ca int32
	var eo, cb, cc, cd, ce, g, ep, o, eq, er, es, et, eu, ev, ew, cf int32
	var ex, ey, ez, eA, eB, aA, eC, eD, Q, aB, eE, eF, cg, eG, eH, eI int32
	var ch, eJ, eK, ci, eL, cj, eM, eN, z, A int32
	var ck, cl, cm, R, cn int64
	_, _, _, _, _, _, _, _, _, _, _ = cD, cN, cP, cZ, c1, d9, ea, eb, en, ex, eC
	B = 0
	cp = m.G0
	C = cp - 16
	m.G0 = C
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+548))
	if cr == B {
		aW = B
		goto j
	}
	m.StepsLeft = b - 1
	aC = Fn6607(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		A = B
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = *(*int64)(unsafe.Add(a, uint32(cs+24)))
	if ck&-4294967296 == -523986010112 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	S = p + 432
	ct = m.G0
	D = ct - 16
	m.G0 = D
	*(*uint32)(unsafe.Add(a, uint32(D)+12)) = uint32(ck)
	h = p + 440
	m.StepsLeft = b - 1
	aD = Fn1044(m, h)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto u
	}
	cE = m.G1
	aM = 40
	*(*int32)(unsafe.Add(a, uint32(cE+aM))) = aD
	aN = 8530256
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+aM)))
	m.StepsLeft = b - 1
	aO = Fn927(m, cG)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	if cH < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	cI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aP = cI
w:
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if cL == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	cM = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	ac = 25925896
	m.StepsLeft = b - 1
	cN = Fn985(m, aN, cM, 1, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ac)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	cO = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = 25925896
	m.StepsLeft = b - 1
	cP = Fn985(m, aO, cO, 1, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cK
	*(*int32)(unsafe.Add(a, _consts[2])) = cJ
	if base.B2i32(aP == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = C + 16
	m.StepsLeft = b
	return A
d:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(z))
	A = 1
	goto c
k:
	eM = *(*int32)(unsafe.Add(a, uint32(cj)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	z = eN
	goto d
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = 1073741824
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	if uint32(aX) <= uint32(r) {
		goto B
	}
	aY = r
C:
	ae = aY << 2
	af = ae + 156
	c4 = base.B2i32(uint32(af) < uint32(ae))
	if uint32(af) < uint32(ae) {
		goto D
	}
	H = af
E:
	cl = base.I64_extend_i32_u(r) * 20
	aZ = base.I32_wrap_i64(int64(uint64(cl) >> 32))
	if aZ != 0 {
		goto F
	}
	a0 = base.I32_wrap_i64(cl)
G:
	ag = H + a0
	c5 = base.B2i32(uint32(ag) < uint32(H))
	if c5|c4|base.B2i32(1073741823 < uint32(r))|aZ != 0 {
		goto H
	}
	a2 = 0
	if uint32(ag) < uint32(H) {
		goto I
	}
	i = ag
J:
	m.StepsLeft = b - 1
	a3 = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto K
	}
	c = a3
	a5 = r
L:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cm
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	dk = dj & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = 3
	if ai&a6 == a6 {
		goto M
	}
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai&-4)+124))))
	a7 = dl
N:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = R
	dp = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dp
	d = c + 56
	a8 = 256
	dq = m.G0
	s = dq - 16
	m.G0 = s
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dr != 0 {
		goto l
	}
O:
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if du != 0 {
		goto P
	}
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dx != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a8
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	m.G0 = s + 16
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = i - 48
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a5<<2 + 108
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
	dA = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dA
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bl&131072 != 0 {
		goto T
	}
	bm = bl
U:
	if bm&262144 != 0 {
		goto V
	}
W:
	bn = c + 48
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bo == 0 {
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bq = bp
	ao = bp + 33
Y:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br != 0 {
		goto Z
	}
aa:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU != c {
		goto A
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(dV)+2308))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 104
	bB = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = c
	*(*int32)(unsafe.Add(a, uint32(ap)+108)) = c
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(dW)+776))
	if bC == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(bC)+440))
	if q == 0 {
		goto e
	}
	j = 0
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int64)(unsafe.Add(a, uint32(dX+24)))
	if cn&-4294967296 != -523986010112 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if aE != 0 {
		aW = aC
		goto j
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	A = B
	goto c
ad:
	cQ = m.G1
	aR = 40
	*(*int32)(unsafe.Add(a, uint32(cQ+aR))) = ab
	aS = 8530192
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR+aR)))
	m.StepsLeft = b - 1
	aT = Fn927(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	if cT < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aU = cU
af:
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	cW = *(*int32)(unsafe.Add(a, _consts[3]))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if cX == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cY = Fn1018(m, aS)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	cZ = Fn985(m, aS, cY, 1, ad)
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
ag:
	m.StepsLeft = b - 1
	c0 = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	aV = 25925896
	m.StepsLeft = b - 1
	c1 = Fn985(m, aT, c0, 1, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cW
	*(*int32)(unsafe.Add(a, _consts[2])) = cV
	if base.B2i32(aU == 0) == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if 0 < cu {
		goto m
	}
al:
	cx = *(*int32)(unsafe.Add(a, uint32(S)+116))
	if cx != 0 {
		goto am
	}
	aE = 1
an:
	m.StepsLeft = b - 1
	cz = Fn11036(m, p+464, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		goto aj
	}
	T = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = E & 128
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = E & 15
	if aG == T {
		V = T
		W = T
		goto f
	}
	aH = m.G1
	F = aH + 52
	cB = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cB != aI&1073741823 {
		aa = 63
		goto g
	}
	if E&3 != 1 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aJ == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aJ - 1
	ab = 0
ao:
	if ab != 0 {
		goto ad
	}
	m.G0 = D + 16
	goto ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cv = Fn1039(m, p+464, h, 0)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto ak
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if 0 < cw {
		goto m
	}
	goto al
am:
	m.StepsLeft = b - 1
	cy = Fn6605(m, p+512, D+12)
	a = m.M
	b = m.StepsLeft
	aE = cy
	goto an
g:
	ab = aa
	goto ao
f:
	X = p + 444
ap:
	co++
	if co&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	cC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(X))), base.Ui32(Y), base.Ui32(V)))
	if Y != cC {
		goto ap
	}
	Z = 0
	if base.B2i32(aG == Z)|base.B2i32(aF == Z) == Z {
		goto aq
	}
ar:
	G = 0
	if base.B2i32(cA == G)&base.B2i32(G <= Y) != 0 {
		aa = G
		goto g
	}
	cD = base.AtomicNotify(m, X, int32(0), int32(1))
	aa = G
	goto g
n:
	if aF != 0 {
		goto as
	}
at:
	aK = aI << 1 & (E << 29) >> 31 & 2147483647
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aL))) = U
	if U == aH+124 {
		V = aK
		W = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U-4))) = aL
	V = aK
	W = F
	goto f
as:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = p + 456
	goto at
aq:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = 0
	goto ar
v:
	aP = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
ae:
	aU = 0
	goto af
ah:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ai
B:
	aY = aX
	goto C
D:
	H = 0
	goto E
F:
	a0 = 0
	goto G
H:
	if l1 != 0 {
		goto au
	}
av:
	A = 0
	goto c
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c6 + a1
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c7 - a1
	goto av
I:
	i = a2
	goto J
K:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a4 = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9+172)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+968))
	if dc != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3511(m, c8+832)
	a = m.M
	b = m.StepsLeft
	switch a4 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if ah == 0 {
		A = a2
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+24))
	c = ah
	a5 = di
	goto L
o:
	goto az
h:
	ah = 0
	goto o
i:
	if I != 0 {
		ah = I
		goto o
	}
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto h
aw:
	m.StepsLeft = b - 1
	df = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	I = df
	goto i
ay:
	m.StepsLeft = b - 1
	de = Fn1064(m, a4, i)
	a = m.M
	b = m.StepsLeft
	I = de
	goto i
ax:
	m.StepsLeft = b - 1
	dd = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	I = dd
	goto i
M:
	a7 = int32(uint32(ai) >> 2)
	goto N
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a9
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if bb != 0 {
		goto aA
	}
	bc = ba
aB:
	if bc == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aj)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dt != 0 {
		goto l
	}
	goto O
aA:
	m.StepsLeft = b - 1
	Fn2133(m, bb)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = ds
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto aD
P:
	t = c + 64
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if bf != 0 {
		goto aF
	}
	bg = be
aG:
	if bg == 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ak)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dw != 0 {
		goto aE
	}
	goto Q
aF:
	m.StepsLeft = b - 1
	Fn2133(m, bf)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = dv
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto aI
R:
	u = c + 72
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bh
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bj != 0 {
		goto aK
	}
	bk = bi
aL:
	if bk == 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, al)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dz != 0 {
		goto aJ
	}
	goto S
aK:
	m.StepsLeft = b - 1
	Fn2133(m, bj)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = dy
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto aN
T:
	dB = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bm = dC
	goto U
V:
	dD = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(dD)
	goto W
X:
	dE = *(*int32)(unsafe.Add(a, 8))
	bq = dE
	ao = 0
	goto Y
aO:
	dS = m.G0
	K = dS - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	m.StepsLeft = b - 1
	dT = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dT
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(dF)+776))
	v = 0
	w = ao
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[28]))))
	if x != 33 {
		goto aQ
	}
	by = v
	bz = bt
aR:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bz<<3)+uint32(_consts[29]))))
	bA = w + dR
	if br+ao != bA {
		v = by
		w = bA
		goto aP
	}
	goto aa
aQ:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if dG == 0 {
		goto aS
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[31])))
	bu = dK
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bv != 0 {
		goto aU
	}
	bw = 0
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	n = dM + bn + v*20
	*(*int32)(unsafe.Add(a, uint32(c+156+v<<2))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w - bw
	dN = 288
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(dN)
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(bx)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	dP = dO & 128
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	by = v + 1
	bz = dQ
	goto aR
aS:
	if 33 <= uint32(x) {
		goto aO
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bs)+272))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bs+276+x<<2)))
	bu = dI + dJ
	goto aT
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	bw = dL + 33
	goto aV
p:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	d9 = 48
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	eb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(i)))
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(ec) < uint32(b0) {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)+968))
	if ed != 0 {
		goto b
	}
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if b3 == -1 {
		goto aW
	}
	au = b3
aX:
	if uint32(b2) < uint32(au) {
		goto b
	}
	l = b1 + 832
	ee = 5
	ef = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ef+172)))
	eg = *(*int32)(unsafe.Add(a, uint32(av)+112))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+968))
	if eh != 0 {
		goto b
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(b4)
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(b2) | base.I64_extend_i32_u(au)<<32
	if ei == b5 {
		goto aY
	}
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(ez)
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if eA != 99 {
		goto b
	}
aZ:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(ee))
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(eB)+68))
	eC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aA)+1260)), base.Ui32(int32(2))))
	eD = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aA)+1276)), uint32(eD))
	m.StepsLeft = b - 1
	Fn7353(m, aA)
	a = m.M
	b = m.StepsLeft
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&3 == 0 {
		goto a0
	}
a1:
	z = 0
	goto d
e:
	d8 = *(*int32)(unsafe.Add(a, _consts[27]))
	bZ = d8
	goto p
a2:
	if f == 0 {
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bZ = d7
	goto p
ab:
	bD = base.I32_wrap_i64(cn)
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+64))
	if bE == 0 {
		f = j
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bD)+68))
	if dY != 0 {
		f = j
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = 5
	bG = base.I32_rotl((dZ^base.I32_rotl(bE, bF))*-1640531527, bF)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bG == bH {
		f = j
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d0 == 0 {
		f = j
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = -2
	bJ = bH ^ bG
	bK = bJ * -480352335
	if uint32(bK) <= 1 {
		goto a3
	}
	L = bK & bI
a4:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(uint32(L) >> (uint(bL) % 32))
	aq = *(*int32)(unsafe.Add(a, uint32(y+N<<2)))
	if aq == 0 {
		f = j
		goto a
	}
	bM = bJ * -1640531527
	bN = 32 - bL
	if y != 0 {
		goto a5
	}
	bO = 0
a6:
	ar = y + bO<<2
	if L == aq&-2 {
		goto a7
	}
a8:
	bP = -1
	bQ = int32(int64(bP<<(uint(bN)%32)) ^ int64(bP))
	bR = bQ & (N + 1)
	bS = *(*int32)(unsafe.Add(a, uint32(y+bR<<2)))
	if bS == 0 {
		f = j
		goto a
	}
	as = 2
	O = bR
	at = bS
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == at&-2 {
		goto ba
	}
bb:
	bT = (as + O) & bQ
	bU = *(*int32)(unsafe.Add(a, uint32(y+bT<<2)))
	if bU != 0 {
		as = as + 1
		O = bT
		at = bU
		goto a9
	}
	f = j
a:
	goto a2
a3:
	L = bI
	goto a4
a5:
	bO = int32(1) << (uint(bN) % 32)
	goto a6
q:
	if uint32(bW) < 2 {
		f = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar+bV<<3)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d3 == 0 {
		f = j
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bX
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 24
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	bY = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(bY))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = e
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = d6
	f = 1
	goto a
a7:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar+N<<3)))
	if d1 == bM {
		bV = N
		bW = aq
		goto q
	}
	goto a8
ba:
	d2 = *(*int32)(unsafe.Add(a, uint32(ar+O<<3)))
	if d2 == bM {
		bV = O
		bW = at
		goto q
	}
	goto bb
aW:
	au = b0
	goto aX
aY:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(ej)+68))
	if aw != av {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(av)+112))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+968))
	if el&-2 == 2 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(em)+3668)) = uint8(b6)
	P = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	en = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(P)+4020)), base.Ui32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+944))
	if b7 == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+940))
	b8 = b7 << 2
	ay = b8 - 4
	b9 = 28
	if ay&b9 != b9 {
		goto bc
	}
	ce = ax
bd:
	if uint32(ay) < 28 {
		goto s
	}
	g = ce
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(ep)+2316)) = uint8(o)
	eq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(eq)+2316)) = uint8(o)
	er = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(er)+2316)) = uint8(o)
	es = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(es)+2316)) = uint8(o)
	et = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(et)+2316)) = uint8(o)
	eu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(eu)+2316)) = uint8(o)
	ev = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(ev)+2316)) = uint8(o)
	ew = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(ew)+2316)) = uint8(o)
	cf = g + 32
	if cf != ax+b8 {
		g = cf
		goto be
	}
s:
	ex = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P)+4020)), base.Ui32(int32(1))))
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if ey == 99 {
		goto aZ
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	az = ax
	ca = 0 - (int32(uint32(ay)>>2)+1)&7
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(eo)+2316)) = uint8(cb)
	cc = az + 4
	cd = ca + cb
	if cd != 0 {
		az = cc
		ca = cd
		goto bf
	}
	ce = cc
	goto bd
a0:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aB != 0 {
		goto bg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if ci != 0 {
		cj = ci
		goto k
	}
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if eL != 0 {
		z = 8
		goto d
	}
	goto a1
bg:
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if eE != 0 {
		goto bh
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if ch != 0 {
		cj = ch
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	z = eK
	goto d
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(eF)+776))
	eG = *(*int32)(unsafe.Add(a, uint32(cg)+252))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(cg)+112))
	z = eH + eI
	goto d
}
func Fn5469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bP, c, t, at, au, bQ, av, aw, bR, ax, ay, k, bS, az, O, P int32
	var bT, o, Q, B, aA, R, bU, aB, S, aC, aD, T, aE, aF, u, bV int32
	var aG, bW, v, U, aH, bX, aI, aJ, bY, aK, aL, aM, aN, V, W, C int32
	var p, q, D, X, d, Y, bZ, w, aO, aP, aQ, Z, aR, b0, b1, aS int32
	var aT, b2, aa, aU, E, aV, aW, ab, ac, aX, aY, b3, aZ, a0, a1, a2 int32
	var a3, ad, a4, ae, af, a5, a6, a7, a8, b4, a9, ba, bb, ag, bc, x int32
	var y, ah, r, bd, z, b5, b6, be, b7, b8, b9, bf, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, bg, cj, ck, bh, bi, F, bj, cl, cm, l, f int32
	var G, bk, H, bl, cn, co, bm, I, bn, s, bo, A, cp, cq, bp, cr int32
	var cs, ct, bq, cu, cv, cw, cx, cy, cz, cA, br, cB, J, cC, cD, K int32
	var cE, cF, L, cG, g, h, bs, bt, cH, bu, cI, cJ, i, cK, cL, cM int32
	var bv, bw, cN, bx, by, ai, j, cO, cP, aj, cQ, cR, cS, bz, bA, cT int32
	var ak, cU, cV, cW, bB, N, cX, bC, al, bD, am, bE, an, bF, cY, bG int32
	var bH, bI, bJ, e, cZ, n, c0, c1, c2, c3, c4, c5, c6, bK, c7, c8 int32
	var c9, da, db, ao, dc, dd, de, df, bL, bM, dg, ap, dh, aq, bN, ar int32
	var di, as, bO int32
	_, _, _, _, _, _, _ = cI, cJ, cK, cL, cX, c7, dc
	bP = m.G0
	c = bP - 160
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if at == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if au == 0 {
		goto q
	}
	ax = at
	ay = t
	k = au
r:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(ax) < uint32(bS) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 137438953472
	az = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	O = 0
	P = ay
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bT == O {
		goto t
	}
	aG = O
u:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bW+aG<<2))) = P
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	aH = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aH != 0 {
		O = U
		P = aH
		goto s
	}
	if U != 0 {
		goto v
	}
	cB = m.G0
	J = cB - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	m.StepsLeft = b - 1
	cC = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cC
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
h:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dg < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ap = l0 + 1104
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ap == dh {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ar = l0 + 1128
	di = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ar == di {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto b
q:
	m.StepsLeft = b - 1
	bQ = Fn5470(m, t, l0)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if av == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+80))
	ax = bR
	ay = aw
	k = av
	goto r
i:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bM == az {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	o = c + 20
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q != c+32 {
		goto A
	}
	aA = 0
	m.StepsLeft = b - 1
	R = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if R == aA {
		u = aA
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = bU << 2
	if aB != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 64
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	u = 1
c:
	if u == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = bV
	goto u
j:
	aE = 0
	m.StepsLeft = b - 1
	aF = Fn1064(m, Q, T<<2)
	a = m.M
	b = m.StepsLeft
	if aF == aE {
		u = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	u = 1
	goto c
D:
	S = 1
	aC = 3
	aD = B << (uint(aC) % 32)
	T = B<<(uint(S)%32) | base.B2i32(uint32(aC) < uint32(S<<(uint(0-base.I32_clz(aD-S))%32)-aD))
	goto j
A:
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if B == 0 {
		T = 1
		goto j
	}
	if uint32(B) <= 268435455 {
		goto D
	}
	u = 0
	goto c
B:
	base.MemoryCopy(m, R, Q, aB)
	goto C
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == h {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if bs == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	bt = -1048576
	cH = *(*int32)(unsafe.Add(a, uint32(h&bt)+32))
	bu = 40
	cI = 48
	cJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cH)+48)), base.Ui32(bu)))
	i = *(*int32)(unsafe.Add(a, uint32(g&bt)+32))
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	cL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(bu)))
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(cM) < uint32(bv) {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	cN = *(*int32)(unsafe.Add(a, uint32(bw)+968))
	if cN != 0 {
		goto a
	}
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	by = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if by == -1 {
		goto F
	}
	ai = by
G:
	if uint32(bx) < uint32(ai) {
		goto a
	}
	j = bw + 832
	cO = 5
	cP = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cP+172)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+968))
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(bz)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(bx) | base.I64_extend_i32_u(ai)<<32
	if cS == bA {
		goto H
	}
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(c9)
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if da != 99 {
		goto a
	}
I:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(cO))
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(db)+68))
	dc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ao)+1260)), base.Ui32(int32(2))))
	dd = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao)+1276)), uint32(dd))
	m.StepsLeft = b - 1
	Fn7353(m, ao)
	a = m.M
	b = m.StepsLeft
a:
	de = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = de
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 16777215
	df = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = df
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	bL = g
J:
	*(*int32)(unsafe.Add(a, uint32(bL)+80)) = 0
	goto i
K:
	cF = m.G0
	L = cF - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	m.StepsLeft = b - 1
	cG = Fn10873(m, 8584077, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cG
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cD = m.G0
	K = cD - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	m.StepsLeft = b - 1
	cE = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cE
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bX = m.G1
	aI = bX + 172
	aJ = k + 8
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(bY+v<<2)))
	aL = aK
	aM = 0
	aN = v
	V = v
	W = aK
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = W + 44
	p = aL
	q = aM
	D = aN
	X = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(C-40)))
	if d == 2 {
		l = p
		f = q
		G = D
		goto k
	}
	if base.B2i32(p == W)&base.B2i32(q == X) != 0 {
		goto l
	}
	Y = c + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if bZ == 0 {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	aP = 32 - aO
	if w != 0 {
		goto P
	}
	aQ = 0
Q:
	Z = w + aQ<<2
	aR = d & 7
	if aR != 0 {
		goto R
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = 192
	if b1&aS == aS {
		goto S
	}
	aT = 20
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	aa = b2
m:
	aU = aa * -1640531527
	if uint32(aU) <= 1 {
		goto U
	}
	E = aU & -2
V:
	aV = int32(uint32(E) >> (uint(aO) % 32))
	aW = aV << 2
	ab = Z + aW
	ac = aW + w
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aX == 0 {
		x = ab
		y = ac
		goto d
	}
	if E == aX&-2 {
		goto W
	}
X:
	aZ = -1
	a0 = int32(int64(aZ<<(uint(aP)%32)) ^ int64(aZ))
	a1 = a0 & (aV + 1)
	a2 = a1 << 2
	a3 = Z + a2
	ad = a2 + w
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a4 == 0 {
		x = a3
		y = ad
		goto d
	}
	ae = 2
	af = a3
	a5 = a4
	a6 = ad
	a7 = a1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == a5&-2 {
		goto Z
	}
aa:
	a9 = (ae + a7) & a0
	ba = a9 << 2
	bb = Z + ba
	ag = ba + w
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bc != 0 {
		ae = ae + 1
		af = bb
		a5 = bc
		a6 = ag
		a7 = a9
		goto Y
	}
	x = bb
	y = ag
d:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Y))) = x
ab:
	ah = p + q<<2
	r = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	switch r & 7 {
	case 0, 4:
		goto ac
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = d
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ah)+44)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = p | q
	*(*int32)(unsafe.Add(a, uint32(ci))) = bg
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != cj {
		goto ad
	}
	bh = k
ae:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bg
l:
	bi = q + 1
	if bi != 8 {
		l = p
		f = bi
		G = D
		goto k
	}
	F = D - 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bj) <= uint32(F) {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+F<<2)))
	l = cm
	f = 0
	G = F
k:
	bk = X + 1
	if bk != 8 {
		C = C + 4
		p = l
		q = f
		D = G
		X = bk
		goto N
	}
	if V != 0 {
		goto af
	}
	if f == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if uint32(f) <= 7 {
		goto n
	}
	g = l
	goto g
O:
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	goto ab
P:
	aQ = int32(1) << (uint(aP) % 32)
	goto Q
R:
	if aR != 4 {
		aa = d * -1640531527
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	aa = b0
	goto m
S:
	aT = 28
	goto T
U:
	E = -2
	goto V
W:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aY&-8+aY&7<<2)+4))
	if b3 == d {
		x = ab
		y = ac
		goto d
	}
	goto X
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a8&-8+a8&7<<2)+4))
	if b4 == d {
		x = af
		y = a6
		goto d
	}
	goto aa
ac:
	bd = r & -8
	z = r & -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b5 == 0 {
		goto ah
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bd-8)))
	be = b6 & -4
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(be)))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)+8))))
	if b8 == 0 {
		goto e
	}
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(b9)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+32))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	if ca == 1 {
		goto aj
	}
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, ce, bd, cg)
	a = m.M
	b = m.StepsLeft
	goto e
ah:
	be = z + 32
	goto ai
aj:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+68))
	cd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cc != cd {
		goto e
	}
	goto ak
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ck != d {
		goto l
	}
	bh = aJ
	goto ae
af:
	H = V - 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bl) <= uint32(H) {
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn+H<<2)))
	aL = l
	aM = f
	aN = G
	V = H
	W = co
	goto M
n:
	I = l + f<<2 + 4
	bn = f - 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	switch s & 7 {
	case 0, 4:
		goto am
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	br = bn + 1
	if br != 0 {
		I = I + 4
		bn = br
		goto al
	}
	g = l
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto n
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if bm == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	g = bm
	goto g
am:
	bo = s & -8
	A = s & -1048576
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if cp == 0 {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bo-8)))
	bp = cq & -4
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(bp)))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)+8))))
	if cs == 0 {
		goto f
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(ct)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if cu == 1 {
		goto aq
	}
ar:
	cy = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, cy, bo, cA)
	a = m.M
	b = m.StepsLeft
	goto f
ao:
	bp = A + 32
	goto ap
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cw != cx {
		goto f
	}
	goto ar
E:
	bL = h
	goto J
F:
	ai = bv
	goto G
H:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(cT)+68))
	if ak != aj {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+968))
	if cV&-2 == 2 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(cW)+3668)) = uint8(bB)
	N = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	cX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+944))
	if bC == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(N)+940))
	bD = bC << 2
	am = bD - 4
	bE = 28
	if am&bE != bE {
		goto as
	}
	bJ = al
at:
	if uint32(am) < 28 {
		goto p
	}
	e = bJ
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ)+2316)) = uint8(n)
	c0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(c0)+2316)) = uint8(n)
	c1 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(c1)+2316)) = uint8(n)
	c2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(c2)+2316)) = uint8(n)
	c3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(c3)+2316)) = uint8(n)
	c4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(c4)+2316)) = uint8(n)
	c5 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(c5)+2316)) = uint8(n)
	c6 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(c6)+2316)) = uint8(n)
	bK = e + 32
	if bK != al+bD {
		e = bK
		goto au
	}
p:
	c7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(int32(1))))
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if c8 == 99 {
		goto I
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
as:
	an = al
	bF = 0 - (int32(uint32(am)>>2)+1)&7
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+2316)) = uint8(bG)
	bH = an + 4
	bI = bF + bG
	if bI != 0 {
		an = bH
		bF = bI
		goto av
	}
	bJ = bH
	goto at
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aq + 3936
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+3940)) = ap
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = as + 3816
	bO = *(*int32)(unsafe.Add(a, uint32(as)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+3820)) = ar
	goto z
}
func Fn5668(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, a4, aw, ax, E, a5, a6 int64
	var F, G, H, a7, a8, a9, I, ay, ba, bb, J, K, bc, L, N, O int32
	var bd, be, bf, bg, P, az, bh, bi, bj, Q, R, bk, bl, b, p, l int32
	var S, bm, aA, bn, q, T, bo, bp, bq, br, U, bs, bt, bu, bv, f int32
	var V, aB, bw, bx, by, bz, g, bA, W, bB, h, X, bC, aC, aD, aE int32
	var r, s, bD, Y, Z, aF, bE, i, aa, bF, j, ab, bG, n, d, k int32
	var o, aG, ac, bH, ad, aH, t, aI, ae, af, u, ag, ah, aJ, aK, bI int32
	var aL, aM, aN, aO, ai, aP, aj, ak, aQ, aR, aS, al, aT, am, v, w int32
	var x, y, aU, z, aV, aW, aX, aY, aZ, a0, an, ao, ap, aq, ar, as int32
	var A, B, a1, a2, a3, at, au, av, bJ, C, bK, bL, D, bM int32
	_ = bC
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+76))
	if uint32(F) < uint32(a7) {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = m.G0
	D = bL - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	m.StepsLeft = c - 1
	bM = Fn10873(m, 8584077, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bM
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G0
	C = bJ - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	m.StepsLeft = c - 1
	bK = Fn10873(m, 8584077, C)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bK
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+80))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+F*20)+18)))
	if a9&4 == 0 {
		goto j
	}
	J = H
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+100))
	if uint32(bc) <= uint32(K) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+76))
	if uint32(bd) <= uint32(L) {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)+104))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+80))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+L*20)+18)))
	if bg&4 == 0 {
		goto l
	}
	Q = K
	R = O
m:
	bk = *(*int32)(unsafe.Add(a, uint32(R)+108))
	if uint32(bk) <= uint32(Q) {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)+112))
	b = *(*int32)(unsafe.Add(a, uint32(bl+Q<<2)))
	p = be + K*20
	l = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	switch l {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3, 4, 7:
		goto p
	case 5, 6:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10, 11:
		goto t
	case 12, 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 16:
		goto x
	default:
	}
y:
	m.StepsLeft = c
	return l0
j:
	I = F - 1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ay) <= uint32(I) {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+I<<2)))))
	J = bb
	goto k
l:
	P = L - 1
	az = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(az) <= uint32(P) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh+P<<2)))))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = bj
	R = bi
	goto m
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if n&16 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n&7 == 0 {
		goto z
	}
	aH = n & 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n&2 == 0 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aH != 0 {
		goto B
	}
	ar = d
	as = o + d<<2
	A = t
	B = aT
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a1&1073741823 != 0 {
		goto b
	}
	if a1&1073741824 != 0 {
		goto D
	}
	if uint32(ar) < uint32(ae) {
		at = A
		au = B
		goto d
	}
	a3 = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a3
	at = A
	au = a3
d:
	av = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
	if av != k {
		ar = av
		as = as + 4
		A = at
		B = au
		goto C
	}
b:
	goto y
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(ab)
	bG = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
w:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(aa)
	bF = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
v:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 21474836480
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(aF)
	bE = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bD
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
u:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bC = base.B2i32(l != 11)
	if l != 11 {
		goto E
	}
	aC = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aC
	if l != 11 {
		goto G
	}
	aD = 0
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aD
	if l != 11 {
		goto I
	}
	aE = 6
J:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aE)
	goto a
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bA
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(W)
	bB = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	aB = b + 16
	if bt&1 == V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934592
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(by)
	bz = 30
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bz)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	m.StepsLeft = c
	return l0
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = br
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(U)
	bs = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bp
	goto a
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 17196646400
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(T)
	bo = 36
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	goto a
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bm
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(aA)
	bn = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934592
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(bw)
	bx = 23
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bx)
	goto a
E:
	aC = -1
	goto F
G:
	aD = -1
	goto H
I:
	aE = 0
	goto J
z:
	aG = d
	ac = o + d<<2
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bH&1073741823 != 0 {
		goto b
	}
	ad = aG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad
	if ad != k {
		aG = ad
		ac = ac + 4
		goto L
	}
	goto b
A:
	if aH != 0 {
		goto M
	}
	aP = d
	aj = o + d<<2
	ak = t
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aQ&1073741823 != 0 {
		goto b
	}
	if aQ&1073741824 != 0 {
		goto O
	}
	aS = ak
P:
	al = aP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	if al != k {
		aP = al
		aj = aj + 4
		ak = aS
		goto N
	}
	goto b
M:
	af = d
	u = o + d<<2
	ag = t
	ah = aI
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ&1073741823 != 0 {
		goto b
	}
	if uint32(af) < uint32(ae) {
		goto R
	}
	aL = ah
	aM = aJ
S:
	if aM&1073741824 != 0 {
		goto T
	}
	aO = ag
U:
	ai = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	if ai != k {
		af = ai
		u = u + 4
		ag = aO
		ah = aL
		goto Q
	}
	goto b
R:
	aK = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(aK)
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	aL = aK
	aM = bI
	goto S
T:
	aN = ag + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aN
	aO = aN
	goto U
O:
	aR = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aR
	aS = aR
	goto P
B:
	am = d
	v = o + d<<2
	w = t
	x = aI
	y = aT
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if aU&1073741823 != 0 {
		goto b
	}
	if uint32(am) < uint32(ae) {
		goto W
	}
	if aU&1073741824 == 0 {
		aZ = x
		goto e
	}
	aX = x
X:
	aY = w + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aY
	an = aY
	ao = aX
	ap = y
f:
	aq = am + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
	if aq != k {
		am = aq
		v = v + 4
		w = an
		x = ao
		y = ap
		goto V
	}
	goto b
e:
	a0 = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a0
	an = w
	ao = aZ
	ap = a0
	goto f
W:
	z = x + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(z)
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if aV&1073741824 != 0 {
		aX = z
		goto X
	}
	aW = 0
	if base.B2i32(n&8 == aW)|base.B2i32(aV&1073741823 == aW) != 0 {
		an = w
		ao = z
		ap = y
		goto f
	}
	aZ = z
	goto e
D:
	a2 = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a2
	at = a2
	au = B
	goto d
}
func Fn6023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, w, k, R, aj, aK, I, l, A, br, bs, bt, bu, ak, S, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, al, bE, bF, am, bG, aL, d0, bH int32
	var aM, an, bI, bJ, bK, d1, bL, d2, T, ao, aN, d3, J, n, B, bM int32
	var bN, bO, bP, ap, U, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aq, bZ int32
	var b0, ar, b1, aO, d4, b2, aP, as, b3, b4, b5, d5, b6, V, at, aQ int32
	var K, o, C, b7, b8, b9, ca, au, W, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, av, ck, cl, aw, cm, aR, d6, cn, aS, ax, co, cp, cq, d7 int32
	var cr, d8, d9, e, cs, c, aT, ea, D, ct, cu, cv, cw, eb, ec, ed int32
	var X, aU, cx, ee, f, cy, cz, cA, cB, cC, Y, Z, ef, cD, eg, eh int32
	var ei, ej, ek, el, em, en, cE, ay, cF, L, j, aV, eo, cG, ep, cH int32
	var eq, cI, er, es, et, cJ, aW, cK, eu, cL, cM, cN, cO, ev, ew, cP int32
	var d, ex, ey, ez, eA, aX, aa, h, cQ, N, cR, eB, eC, cS, aY, aZ int32
	var a0, cT, eD, eE, eF, eG, eH, cU, eI, s, eJ, eK, eL, eM, cV, cW int32
	var eN, cX, cY, a1, t, eO, eP, a2, eQ, eR, eS, cZ, c0, eT, a3, eU int32
	var eV, eW, c1, az, eX, c2, a4, c3, a5, c4, a6, c5, eY, c6, c7, c8 int32
	var c9, p, eZ, x, e0, e1, e2, e3, e4, e5, e6, da, e7, e8, e9, fa int32
	var fb, a7, fc, fd, a8, a9, ab, i, db, O, dc, fe, ff, dd, ba, bb int32
	var bc, de, fg, fh, fi, fj, fk, bd, q, r, df, fl, fm, fn, dg, fo int32
	var u, fp, dh, di, ac, fq, be, E, bf, fr, fs, dj, dk, ft, fu, fv int32
	var fw, fx, fy, bg, bh, dl, fz, fA, fB, dm, fC, v, fD, dn, do, ad int32
	var fE, bi, F, bj, fF, fG, dp, dq, fH, fI, fJ, fK, fL, fM, bk, G int32
	var dr, ds, P, g, ae, aA, bl, aB, bm, fN, dt, y, aC, du, fO, dv int32
	var dw, aD, aE, fP, dx, fQ, af, fR, dy, fS, dz, dA, dB, dC, H, ag int32
	var dD, dE, dF, dG, aF, ah, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aG int32
	var dQ, dR, aH, dS, bn, fT, dT, bo, aI, dU, dV, dW, fU, dX, z int32
	var dY, fV, fW, fX, ai, aJ, dZ, bp, fY, bq, fZ int64
	_, _, _, _, _, _ = eJ, eK, eL, eX, e7, fc
	Q = 0
	dY = 0
	w = m.G0
	k = w + -64
	m.G0 = k
	switch l1 + 65505 {
	case 0, 6:
		goto G
	default:
	case 4:
		goto H
	}
	ai = base.I64_extend_i32_u(l2)
	aJ = dY
r:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d9)))
	if base.B2i32(uint64(aJ) < 2147483648)&base.B2i32(uint64(ai) <= 2147483647) == 0 {
		goto I
	}
	c = base.I32_wrap_i64(ai)
	switch l1 + 65501 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = e
	bh = w + -4
	m.StepsLeft = b - 1
	Fn5282(m, w+-12, e, c, 8637760)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(k)+52))
	fz = *(*int32)(unsafe.Add(a, uint32(k)+60))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+88))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+796))
	if fB == 0 {
		G = dl
		goto f
	}
	dm = 0
	fC = m.G0
	v = fC - 16
	m.G0 = v
	fD = *(*int32)(unsafe.Add(a, uint32(bh)))
	dn = *(*int32)(unsafe.Add(a, uint32(fD)+88))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+248))
	*(*int32)(unsafe.Add(a, uint32(dn)+248)) = dm
	if do == dm {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+1100))
	if 1 < fE {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	*(*int32)(unsafe.Add(a, uint32(ad)+160)) = bi + 1
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(F)+84))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1304)))
	if fF != 0 {
		bk = bi
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(F)+1100))
	if fG == 4 {
		bk = bi
		goto t
	}
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(bj)+1304)) = uint8(dp)
	dq = 12
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F + dq
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = do
	fH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = v + 4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(F)+88))
	m.StepsLeft = b - 1
	Fn5501(m, fI, F, v+dq)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(bj)+1304)) = uint8(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	bk = fM - dp
t:
	*(*int32)(unsafe.Add(a, uint32(ad)+160)) = bk
s:
	m.G0 = v + 16
	G = dl
f:
	if G == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(G) | -498216206336
	dr = 1
	if ai == 0 {
		z = dr
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G+16)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = P + 8
	ae = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aA = c
	bl = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if uint32(bm) < uint32(aB) {
		goto g
	}
	if bm == aB {
		goto N
	}
	dt = bm - aB
	if uint32(aA) < uint32(dt) {
		goto O
	}
	y = dt
P:
	if y != 0 {
		goto Q
	}
R:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(aC) < uint32(du) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn10874(m, aC, du)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619816
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = k - -64
	m.StepsLeft = b
	return z
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if uint32(aN) < uint32(ao) {
		goto g
	}
	if 8 <= uint32(aN-ao) {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, d3, 472, w+-16, 1)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto b
G:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uint32(aK) < uint32(aj) {
		goto g
	}
	if !(8 <= uint32(aK-aj)) {
		d2 = *(*int32)(unsafe.Add(a, uint32(R)))
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8527521
		m.StepsLeft = b - 1
		Fn11038(m, d2, 472, w+-48, 1)
		a = m.M
		b = m.StepsLeft
		z = 0
		goto b
	}
	if aj == aK {
		goto m
	}
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	I = 8
	l = R + I
	A = *(*int32)(unsafe.Add(a, uint32(R)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(br) <= uint32(bs) {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ai = fV
	aJ = dY
	goto r
W:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bt = bs - br
	if uint32(I) <= uint32(bt) {
		goto X
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(bu-ak) < uint32(I) {
		goto h
	}
	S = I + ak
	bv = bu - S
	if uint32(I-bt) < uint32(bv) {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	al = bD - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(al) < uint32(bE) {
		goto Z
	}
	bJ = bE
	bK = al
aa:
	m.StepsLeft = b - 1
	Fn10874(m, bK, bJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto V
u:
	goto h
X:
	m.StepsLeft = b - 1
	Fn2398(m, l, A, I)
	a = m.M
	b = m.StepsLeft
	goto u
Y:
	if uint32(S) <= uint32(ak) {
		goto h
	}
	bw = ak
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(by) < uint32(bx) {
		goto W
	}
	bz = by - bx
	bA = S - bw
	if uint32(bz) < uint32(bA) {
		goto ac
	}
	bB = bA
ad:
	m.StepsLeft = b - 1
	Fn2398(m, l, A, bB)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(bC) < uint32(S) {
		bw = bC
		goto ab
	}
	goto h
ac:
	bB = bz
	goto ad
ae:
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	bL = d1 + aM
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bL - am
	goto u
Z:
	bF = 12
	am = bv
	bG = al
	aL = bD*bF - bF
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = d0 + aL
	aM = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if uint32(am) <= uint32(aM) {
		goto ae
	}
	an = bG - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	bI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(an) < uint32(bI) {
		am = am - aM
		bG = an
		aL = aL - 12
		goto af
	}
	bJ = bI
	bK = an
	goto aa
ag:
	fW = *(*int64)(unsafe.Add(a, uint32(ao)))
	J = 8
	n = T + J
	B = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bM) <= uint32(bN) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if ao != aN {
		goto ag
	}
	goto m
ai:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if uint32(aQ) < uint32(at) {
		goto g
	}
	if 8 <= uint32(aQ-at) {
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, d8, 472, w+-32, 1)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto b
ak:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bO = bN - bM
	if uint32(J) <= uint32(bO) {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(bP-ap) < uint32(J) {
		goto i
	}
	U = J + ap
	bQ = bP - U
	if uint32(J-bO) < uint32(bQ) {
		goto am
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aq = bY - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(aq) < uint32(bZ) {
		goto an
	}
	b4 = bZ
	b5 = aq
ao:
	m.StepsLeft = b - 1
	Fn10874(m, b5, b4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto ai
v:
	goto i
al:
	m.StepsLeft = b - 1
	Fn2398(m, n, B, J)
	a = m.M
	b = m.StepsLeft
	goto v
am:
	if uint32(U) <= uint32(ap) {
		goto i
	}
	bR = ap
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bT) < uint32(bS) {
		goto ak
	}
	bU = bT - bS
	bV = U - bR
	if uint32(bU) < uint32(bV) {
		goto aq
	}
	bW = bV
ar:
	m.StepsLeft = b - 1
	Fn2398(m, n, B, bW)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(bX) < uint32(U) {
		bR = bX
		goto ap
	}
	goto i
aq:
	bW = bU
	goto ar
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	b6 = d5 + aP
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b6 - ar
	goto v
an:
	b0 = 12
	ar = bQ
	b1 = aq
	aO = bY*b0 - b0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b2 = d4 + aO
	aP = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	if uint32(ar) <= uint32(aP) {
		goto as
	}
	as = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(as) < uint32(b3) {
		ar = ar - aP
		b1 = as
		aO = aO - 12
		goto at
	}
	b4 = b3
	b5 = as
	goto ao
aj:
	if at == aQ {
		goto m
	}
	fX = *(*int64)(unsafe.Add(a, uint32(at)))
	K = 8
	o = V + K
	C = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(b7) <= uint32(b8) {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ai = fW
	aJ = fX
	goto r
aw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b9 = b8 - b7
	if uint32(K) <= uint32(b9) {
		goto ax
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)+28))
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ca-au) < uint32(K) {
		goto j
	}
	W = K + au
	cb = ca - W
	if uint32(K-b9) < uint32(cb) {
		goto ay
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	av = cj - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	ck = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(av) < uint32(ck) {
		goto az
	}
	cp = ck
	cq = av
aA:
	m.StepsLeft = b - 1
	Fn10874(m, cq, cp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto av
w:
	goto j
ax:
	m.StepsLeft = b - 1
	Fn2398(m, o, C, K)
	a = m.M
	b = m.StepsLeft
	goto w
ay:
	if uint32(W) <= uint32(au) {
		goto j
	}
	cc = au
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ce) < uint32(cd) {
		goto aw
	}
	cf = ce - cd
	cg = W - cc
	if uint32(cf) < uint32(cg) {
		goto aC
	}
	ch = cg
aD:
	m.StepsLeft = b - 1
	Fn2398(m, o, C, ch)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ci) < uint32(W) {
		cc = ci
		goto aB
	}
	goto j
aC:
	ch = cf
	goto aD
aE:
	d7 = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	cr = d7 + aS
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cr - aw
	goto w
az:
	cl = 12
	aw = cb
	cm = av
	aR = cj*cl - cl
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cn = d6 + aR
	aS = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	if uint32(aw) <= uint32(aS) {
		goto aE
	}
	ax = cm - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	co = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(ax) < uint32(co) {
		aw = aw - aS
		cm = ax
		aR = aR - 12
		goto aF
	}
	cp = co
	cq = ax
	goto aA
I:
	cs = 0
	m.StepsLeft = b - 1
	Fn11038(m, e, 33, cs, 1)
	a = m.M
	b = m.StepsLeft
	z = cs
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = e
	aU = w + -4
	cx = w + -12
	ee = m.G0
	f = ee - 32
	m.G0 = f
	if 97 <= uint32(c) {
		goto aG
	}
	if c == 0 {
		goto aH
	}
	if uint32(c) < 17 {
		goto aI
	}
	if uint32(c) < 33 {
		goto aJ
	}
	if uint32(c) < 65 {
		goto aK
	}
	cF = 24
aL:
	L = cF
	j = Q
e:
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e + 12
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eo
	if aV == 0 {
		goto aM
	}
	cK = aV
aN:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+88))
	cL = 4
	m.StepsLeft = b - 1
	cM = Fn5881(m, e, 25454080, eu, cK, cL, 0)
	a = m.M
	b = m.StepsLeft
	cN = e + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cM
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f + cL
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cO
	if cM != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
x:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
aP:
	bd = 0
	if j == bd {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	q = bd
	r = 0
a:
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(cx))) = q
	m.G0 = f + 32
	df = *(*int32)(unsafe.Add(a, uint32(k)+52))
	fl = *(*int32)(unsafe.Add(a, uint32(k)+60))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+88))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+796))
	if fn == 0 {
		G = df
		goto f
	}
	dg = 0
	fo = m.G0
	u = fo - 16
	m.G0 = u
	fp = *(*int32)(unsafe.Add(a, uint32(aU)))
	dh = *(*int32)(unsafe.Add(a, uint32(fp)+88))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+248))
	*(*int32)(unsafe.Add(a, uint32(dh)+248)) = dg
	if di == dg {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aU)))
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+1100))
	if 1 < fq {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	*(*int32)(unsafe.Add(a, uint32(ac)+160)) = be + 1
	E = *(*int32)(unsafe.Add(a, uint32(aU)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+84))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1304)))
	if fr != 0 {
		bg = be
		goto z
	}
	fs = *(*int32)(unsafe.Add(a, uint32(E)+1100))
	if fs == 4 {
		bg = be
		goto z
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+1304)) = uint8(dj)
	dk = 12
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E + dk
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = di
	ft = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u + 4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+88))
	m.StepsLeft = b - 1
	Fn5501(m, fu, E, u+dk)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(bf)+1304)) = uint8(fx)
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	bg = fy - dj
z:
	*(*int32)(unsafe.Add(a, uint32(ac)+160)) = bg
y:
	m.G0 = u + 16
	G = df
	goto f
J:
	aT = base.I32_wrap_i64(aJ)
	ea = m.G0
	D = ea - 16
	m.G0 = D
	if c < 0 {
		goto aR
	}
	if aT < 0 {
		goto aS
	}
	if uint32(aT) < uint32(c) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	m.StepsLeft = b - 1
	Fn5299(m, D+4, e, c, aT, 8637760)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+88))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+796))
	if ed == 0 {
		X = cw
		goto k
	}
	m.StepsLeft = b - 1
	Fn5496(m, D+12)
	a = m.M
	b = m.StepsLeft
	X = cw
k:
	m.G0 = D + 16
	G = X
	goto f
aR:
	ct = 0
	m.StepsLeft = b - 1
	Fn1069(m, e, 33, ct)
	a = m.M
	b = m.StepsLeft
	X = ct
	goto k
aS:
	cu = 0
	m.StepsLeft = b - 1
	Fn1069(m, e, 33, cu)
	a = m.M
	b = m.StepsLeft
	X = cu
	goto k
aT:
	cv = 0
	m.StepsLeft = b - 1
	Fn1069(m, e, 625, cv)
	a = m.M
	b = m.StepsLeft
	X = cv
	goto k
aG:
	cy = 8
	cz = 1
	cA = 0
	if c == cA {
		Y = cA
		goto A
	}
	dZ = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(cz)
	cB = base.I32_wrap_i64(dZ)
	if uint32(c|cz) < 65536 {
		Y = cB
		goto A
	}
	if base.I32_wrap_i64(int64(uint64(dZ)>>32)) != 0 {
		goto aU
	}
	cC = cB
aV:
	Y = cC
A:
	m.StepsLeft = b - 1
	Z = Fn1061(m, Y)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto B
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(Z-4))))
	cD = 0
	if base.B2i32(ef&3 == cD)|base.B2i32(Y == cD) != 0 {
		goto B
	}
	base.MemoryFill(m, Z, int32(0), Y)
B:
	if Z != 0 {
		L = cy
		j = Z
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+112))
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh+172)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+968))
	if ek != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn3511(m, eg+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cC = -1
	goto aV
n:
	if ay != 0 {
		L = cy
		j = ay
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, e)
	a = m.M
	b = m.StepsLeft
	q = Q
	r = 0
	goto a
aW:
	cE = 0
a0:
	ay = cE
	goto n
aX:
	m.StepsLeft = b - 1
	en = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	cE = en
	goto a0
aZ:
	m.StepsLeft = b - 1
	em = Fn1064(m, 0, c)
	a = m.M
	b = m.StepsLeft
	ay = em
	goto n
aY:
	m.StepsLeft = b - 1
	el = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	ay = el
	goto n
aH:
	L = 8
	j = Q
	goto e
aI:
	L = 12
	j = Q
	goto e
aJ:
	L = 16
	j = Q
	goto e
aK:
	cF = 20
	goto aL
aO:
	cP = 0
	m.StepsLeft = b - 1
	d = Fn1633(m, e, L, 1, f+12, cP)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	if d == cP {
		goto aP
	}
	if j != 0 {
		goto a1
	}
	a8 = d + 48
	if c != 0 {
		goto a2
	}
a3:
	a9 = d + 40
	*(*int64)(unsafe.Add(a, uint32(a9))) = -541165879168
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -532575944704
	ab = 2
	bq = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = bq
	if uint64(bq) < 18446743571198377984 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bq)&-1048576)))
	if i == 0 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if db != d {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(ab) < uint32(O) {
		goto a4
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+196))
	dd = ff + O
	if uint32(dd) < uint32(ab) {
		goto o
	}
	ba = 3
	bb = dd
a5:
	if uint32(ab) < uint32(O) {
		goto a6
	}
	bc = O
a7:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bc
	if uint32(ba) < uint32(bb) {
		goto a8
	}
	de = ba
a9:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = de - bc
ba:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_extend_i32_u(a8)
	fZ = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = fZ&4294967288 | -541165879296
	q = d
	r = a8
	goto a
aM:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(ep+56)))
	eq = *(*int32)(unsafe.Add(a, uint32(cH)+216))
	if eq != 0 {
		goto bb
	}
	cI = cG + 72
	m.StepsLeft = b - 1
	er = Fn6632(m, e, cI, 27, 1)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto x
	}
	es = *(*int32)(unsafe.Add(a, uint32(cI)))
	et = *(*int32)(unsafe.Add(a, uint32(es+56)))
	cJ = et
bc:
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)+220))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aW
	if aW == 0 {
		goto x
	}
	cK = aW
	goto aN
bb:
	cJ = cH
	goto bc
a1:
	aX = d + 40
	*(*int64)(unsafe.Add(a, uint32(aX))) = -541165879168
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -532575944704
	aa = 2
	bp = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = bp
	if uint64(bp) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bp)&-1048576)))
	if h == 0 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cQ != d {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(aa) < uint32(N) {
		goto bd
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cS = eC + N
	if uint32(cS) < uint32(aa) {
		goto p
	}
	aY = 3
	aZ = cS
be:
	if uint32(aa) < uint32(N) {
		goto bf
	}
	a0 = N
bg:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = a0
	if uint32(aY) < uint32(aZ) {
		goto bh
	}
	cT = aY
bi:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cT - a0
bj:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_extend_i32_u(j)
	fY = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = fY&4294967288 | -541165879295
	if c == 0 {
		q = d
		r = j
		goto a
	}
	cU = d & -1048576
	eI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if eI != 0 {
		q = d
		r = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(cU)+32))
	eJ = 48
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	eL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(c)))
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(eM) < uint32(cV) {
		q = d
		r = j
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	eN = *(*int32)(unsafe.Add(a, uint32(cW)+968))
	if eN != 0 {
		q = d
		r = j
		goto a
	}
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if cY == -1 {
		goto bk
	}
	a1 = cY
bl:
	if uint32(cX) < uint32(a1) {
		q = d
		r = j
		goto a
	}
	t = cW + 832
	eO = 5
	eP = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(eP+172)))
	eQ = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+968))
	if eR != 0 {
		goto q
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	cZ = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+2349)) = uint16(cZ)
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+2348)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(t)+2351)) = uint8(cZ)
	*(*int64)(unsafe.Add(a, uint32(t)+2340)) = base.I64_extend_i32_u(cX) | base.I64_extend_i32_u(a1)<<32
	if eS == c0 {
		goto bm
	}
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2316)) = uint8(e9)
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+3196))))
	if fa != 99 {
		goto q
	}
bn:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+3196)), uint32(eO))
	fb = *(*int32)(unsafe.Add(a, uint32(t)))
	a7 = *(*int32)(unsafe.Add(a, uint32(fb)+68))
	fc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a7)+1260)), base.Ui32(int32(2))))
	fd = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a7)+1276)), uint32(fd))
	m.StepsLeft = b - 1
	Fn7353(m, a7)
	a = m.M
	b = m.StepsLeft
q:
	q = d
	r = j
	goto a
bo:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto bj
p:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if eD != 1 {
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if eE != 0 {
		goto d
	}
	if cQ != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = d
	eG = *(*int32)(unsafe.Add(a, uint32(h)+172))
	eH = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(eG) < uint32(eH) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto d
bd:
	cR = 3
	if uint32(cR) < uint32(N) {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aY = cR
	aZ = eB + N
	goto be
bf:
	a0 = aa
	goto bg
bh:
	cT = aZ
	goto bi
bp:
	m.StepsLeft = b - 1
	eF = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto bo
	}
	goto bq
bk:
	a1 = cV
	goto bl
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(eT)+68))
	if a3 != a2 {
		goto C
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+968))
	if eV&-2 == 2 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(eW)+3668)) = uint8(c1)
	az = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	eX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(az)+4020)), base.Ui32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(az)+944))
	if c2 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(az)+940))
	c3 = c2 << 2
	a5 = c3 - 4
	c4 = 28
	if a5&c4 != c4 {
		goto br
	}
	c9 = a4
bs:
	if uint32(a5) < 28 {
		goto D
	}
	p = c9
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ)+2316)) = uint8(x)
	e0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*uint8)(unsafe.Add(a, uint32(e0)+2316)) = uint8(x)
	e1 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*uint8)(unsafe.Add(a, uint32(e1)+2316)) = uint8(x)
	e2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*uint8)(unsafe.Add(a, uint32(e2)+2316)) = uint8(x)
	e3 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*uint8)(unsafe.Add(a, uint32(e3)+2316)) = uint8(x)
	e4 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	*(*uint8)(unsafe.Add(a, uint32(e4)+2316)) = uint8(x)
	e5 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(x)
	e6 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(x)
	da = p + 32
	if da != a4+c3 {
		p = da
		goto bt
	}
D:
	e7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(az)+4020)), base.Ui32(int32(1))))
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+3196))))
	if e8 == 99 {
		goto bn
	}
	goto q
C:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
br:
	a6 = a4
	c5 = 0 - (int32(uint32(a5)>>2)+1)&7
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(eY)+2316)) = uint8(c6)
	c7 = a6 + 4
	c8 = c5 + c6
	if c8 != 0 {
		a6 = c7
		c5 = c8
		goto bu
	}
	c9 = c7
	goto bs
a2:
	base.MemoryFill(m, a8, int32(0), c)
	goto a3
bv:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ba
o:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if fg != 1 {
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if fh != 0 {
		goto c
	}
	if db != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = d
	fj = *(*int32)(unsafe.Add(a, uint32(i)+172))
	fk = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(fj) < uint32(fk) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto c
a4:
	dc = 3
	if uint32(dc) < uint32(O) {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ba = dc
	bb = fe + O
	goto a5
a6:
	bc = ab
	goto a7
a8:
	de = bb
	goto a9
bw:
	m.StepsLeft = b - 1
	fi = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if fi == 0 {
		goto bv
	}
	goto bx
aQ:
	q = bd
	r = 0
	goto a
L:
	z = 0
	goto b
by:
	H = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ag = (0 - c) & 7
	dD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dD) <= uint32(dE) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if c != 0 {
		goto bA
	}
bB:
	fN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, fN, 472, k, 1)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto b
bA:
	base.MemoryFill(m, ds, int32(0), c)
	goto bB
O:
	y = aA
	goto P
Q:
	base.MemoryCopy(m, bl+ds, aB, y)
	goto R
bC:
	dC = aA - y
	if dC != 0 {
		aA = dC
		bl = y + bl
		goto M
	}
	goto by
bD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn10874(m, af, dy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dv = fO + aC*12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aD) < uint32(dw) {
		goto bI
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aE) < uint32(aD) {
		goto bH
	}
	fP = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if aE != dw+fP {
		goto bG
	}
	if uint32(aE-aD) < uint32(y) {
		goto bF
	}
	dx = y + aD
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dx
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fQ + y
	if dx != aE {
		goto E
	}
	af = aC + 1
	fR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(fR) <= uint32(af) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dy) <= uint32(af) {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dz = fS + af*12
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dA + dB
	if dB == 0 {
		goto bD
	}
E:
	goto bC
bJ:
	z = dr
	goto b
bK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	dF = dE - dD
	if uint32(ag) <= uint32(dF) {
		goto bL
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(dG-aF) < uint32(ag) {
		goto l
	}
	ah = ag + aF
	dH = dG - ah
	if uint32(ag-dF) < uint32(dH) {
		goto bM
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aG = dP - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(aG) < uint32(dQ) {
		goto bN
	}
	dV = dQ
	dW = aG
bO:
	m.StepsLeft = b - 1
	Fn10874(m, dW, dV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto bJ
F:
	goto l
bL:
	m.StepsLeft = b - 1
	Fn2398(m, g, H, ag)
	a = m.M
	b = m.StepsLeft
	goto F
bM:
	if uint32(ah) <= uint32(aF) {
		goto l
	}
	dI = aF
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dK) < uint32(dJ) {
		goto bK
	}
	dL = dK - dJ
	dM = ah - dI
	if uint32(dL) < uint32(dM) {
		goto bQ
	}
	dN = dM
bR:
	m.StepsLeft = b - 1
	Fn2398(m, g, H, dN)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(dO) < uint32(ah) {
		dI = dO
		goto bP
	}
	goto l
bQ:
	dN = dL
	goto bR
bS:
	fU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	dX = fU + bo
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dX - aH
	goto F
bN:
	dR = 12
	aH = dH
	dS = aG
	bn = dP*dR - dR
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = fT + bn
	bo = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	if uint32(aH) <= uint32(bo) {
		goto bS
	}
	aI = dS - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	dU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(aI) < uint32(dU) {
		aH = aH - bo
		dS = aI
		bn = bn - 12
		goto bT
	}
	dV = dU
	dW = aI
	goto bO
}
func Fn6050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dn, h, ab, do, bf, ac, bg, bh, bi, ad, dp, ae, N, dq, dr, ds int32
	var O, bj, dt, du, dv, af, bk, bl, bm, ag, dw, dx, ah, P, bn, dy int32
	var ai, bo, dz, bp, bq, br, dA, aj, ak, dB, bs, bt, Q, dC, c, bu int32
	var dD, dE, al, bv, bw, bx, am, by, dF, dG, z, bz, bA, bB, an, ao int32
	var bC, dH, ap, dI, bD, i, dJ, A, bE, aq, bF, R, bG, bH, bI, bJ int32
	var ar, bK, bL, bM, dK, bN, bO, bP, bQ, bR, as, at, au, bS, dL, bT int32
	var bU, bV, av, aw, bW, dM, dN, bX, bY, dO, dP, S, dQ, bZ, b0, dR int32
	var b1, b2, b3, dS, dT, dU, b4, b5, q, ax, b6, B, d, b7, t, b8 int32
	var dV, dW, b9, ay, az, aA, ca, dX, dY, dZ, d0, d1, u, cb, d2, k int32
	var d3, d4, d5, d6, cc, cd, d7, ce, cf, aB, l, d8, d9, aC, ea, eb int32
	var ec, cg, ch, ed, aD, ee, ef, eg, ci, T, eh, cj, aE, ck, aF, cl int32
	var aG, cm, ei, cn, co, cp, cq, j, ej, p, ek, el, em, en, eo, ep int32
	var eq, cr, er, es, et, eu, ev, aH, ew, ex, ey, v, ez, eA, cs, ct int32
	var aI, eB, eC, aJ, cu, eD, n, eE, cv, cw, C, eF, aK, r, aL, eG int32
	var eH, cx, cy, eI, eJ, eK, eL, eM, eN, aM, D, cz, aN, U, eO, eP int32
	var eQ, cA, eR, o, eS, cB, cC, E, eT, aO, s, aP, eU, eV, cD, cE int32
	var eW, eX, eY, eZ, e0, e1, aQ, e2, e3, cF, w, e4, cG, e5, e6, e7 int32
	var aR, cH, cI, cJ, aS, e8, e9, aT, V, cK, fa, aU, cL, fb, cM, cN int32
	var cO, fc, aV, aW, fd, cP, cQ, W, cR, cS, aX, cT, cU, fe, ff, fg int32
	var fh, F, g, X, fi, fj, cV, cW, cX, fk, aY, G, H, cY, I, Y int32
	var fl, aZ, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, e, cZ, x, c0 int32
	var fw, fx, c1, a0, a1, a2, c2, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var Z, J, c3, K, aa, fH, a3, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, f, c4, y, c5, fS, fT, c6, a4, a5, a6, c7, fU, fV, fW, fX int32
	var fY, L, a7, fZ, c8, f0, a8 int32
	var f1, a9, c9, da, ba, db, f2, dc, bb, dd, f3, bc, de, f4, df, dg int64
	var dh, di, dj, dk, dl, bd, dm, be int64
	_, _, _, _, _, _, _, _, _, _ = dQ, dT, d3, d4, d5, eh, er, ew, fg, fG
	dn = m.G0
	h = dn - 16
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(ab+20))))
	if f1<<32 == -498216206336 {
		a8 = 1
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	bf = *(*int32)(unsafe.Add(a, uint32(do)))
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 25494368
	if uint32(ac) < uint32(bg) {
		goto C
	}
	bh = bg
D:
	if uint32(ac) < 25494080 {
		goto E
	}
	bi = bh
F:
	ad = base.I32_div_s(ac-bi, int32(24))
	if base.B2i32(14 < uint32(ad))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ad)%32))&1 == 0) != 0 {
		goto G
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = N
	dr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[33])))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(O+40)))
	bj = base.I32_wrap_i64(a9)
	dt = base.B2i32(a9&-4294967296 == -523986010112)
	if dt|base.B2i32(O+48 != bj) != 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	af = *(*int32)(unsafe.Add(a, uint32(dv)))
	bk = 25494368
	if uint32(af) < uint32(bk) {
		goto H
	}
	bl = bk
I:
	if uint32(af) < 25494080 {
		goto J
	}
	bm = bl
K:
	ag = base.I32_div_s(af-bm, int32(24))
	if base.B2i32(14 < uint32(ag))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ag)%32))&1 == 0) != 0 {
		goto L
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[33])))
	dx = *(*int32)(unsafe.Add(a, uint32(O+16)+8))
	if 97 <= uint32(dw*dx) {
		goto q
	}
	Q = 0
i:
	if Q != 0 {
		goto M
	}
	D = dp * ds
	if D < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	aN = h + 4
	m.StepsLeft = b - 1
	Fn5282(m, h+8, l0, D, 8637760)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+88))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+796))
	if eQ != 0 {
		goto O
	}
P:
	if U == 0 {
		goto Q
	}
	if D != 0 {
		goto R
	}
S:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if e4 != 0 {
		F = w
		goto h
	}
	bb = *(*int64)(unsafe.Add(a, uint32(w+40)))
	cG = base.I32_wrap_i64(bb)
	e5 = base.B2i32(bb&-4294967296 == -523986010112)
	if e5|base.B2i32(w+48 != cG) != 0 {
		goto r
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aR = *(*int32)(unsafe.Add(a, uint32(e7)))
	cH = 25494368
	if uint32(aR) < uint32(cH) {
		goto T
	}
	cI = cH
U:
	if uint32(aR) < 25494080 {
		goto V
	}
	cJ = cI
W:
	aS = base.I32_div_s(aR-cJ, int32(24))
	if base.B2i32(14 < uint32(aS))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aS)%32))&1 == 0) != 0 {
		goto X
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[33])))
	e9 = *(*int32)(unsafe.Add(a, uint32(w+16)+8))
	if 97 <= uint32(e8*e9) {
		goto r
	}
	W = 0
j:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		F = cR
		goto h
	}
	dd = *(*int64)(unsafe.Add(a, uint32(cR+40)))
	if dd&-4294967296 != -523986010112 {
		goto Y
	}
	cS = 0
Z:
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = (D + 7) & -8
	if cT == 0 {
		F = aX
		goto h
	}
	cU = aX & -1048576
	fe = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fe != 0 {
		F = aX
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cU)+32))
	fg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ff)+48)), base.Ui32(cT)))
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = fh
h:
	f3 = int64(*(*uint32)(unsafe.Add(a, uint32(U+16))))
	*(*int64)(unsafe.Add(a, uint32(F+40))) = f3
	g = U
aa:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if bc&-4294967296 == -515396075520 {
		goto ab
	}
	fi = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi-16))))
	if fj&8 != 0 {
		goto ac
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(bc)+40)))
	df = f4 & 64
ad:
	cW = g + 16
	dg = *(*int64)(unsafe.Add(a, uint32(g+40)))
	dh = 0
	if base.B2i32(dg&64 == dh)^base.B2i32(df != dh) != 0 {
		aY = cW
		G = X
		goto s
	}
	cX = cW
	di = dg & 4294967295
ae:
	*(*int64)(unsafe.Add(a, uint32(g+40))) = di ^ -541165879232
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = cX
	G = fk
s:
	dj = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if base.B2i32(dj&-4294967296 == -498216206336)&base.B2i32(dj&4294967295 != 0) == 0 {
		goto af
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	m.StepsLeft = b - 1
	fG = Fn5308(m, fF+104, l0, g, G)
	a = m.M
	b = m.StepsLeft
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(g) | -498216206336
	J = 0
	c3 = Z + 16
	dm = *(*int64)(unsafe.Add(a, uint32(c3)))
	if uint64(dm) < 18446743571198377984 {
		goto e
	}
	K = base.I32_wrap_i64(dm)
	aa = K & -1048576
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fH != 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+8))))
	if fI == 0 {
		goto e
	}
	fJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(fJ)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if fK == 1 {
		goto ah
	}
ai:
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, fP, K, fR)
	a = m.M
	b = m.StepsLeft
e:
	be = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = be
	if uint64(be) < 18446743571198377984 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(be)&-1048576)))
	if f == 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if c4 != Z {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(J) < uint32(y) {
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+196))
	c6 = fT + y
	if uint32(c6) < uint32(J) {
		goto k
	}
	a4 = 1
	a5 = c6
ak:
	if uint32(J) < uint32(y) {
		goto al
	}
	a6 = y
am:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = a6
	if uint32(a4) < uint32(a5) {
		goto an
	}
	c7 = a4
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = c7 - a6
ap:
	L = 1
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ae
	if ae != 0 {
		goto aq
	}
	c8 = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c8
	if a7 == 0 {
		a8 = L
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+792))
	*(*int32)(unsafe.Add(a, uint32(a7)+792)) = f0 - 1
	a8 = L
p:
	m.G0 = h + 16
	m.StepsLeft = b
	return a8
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bh = 25494080
	goto D
E:
	bi = 25493792
	goto F
L:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if a9&-4294967296 == -523986010112 {
		goto as
	}
	ah = bj
at:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bn == 0 {
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ai = dy
	bo = bn << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1048575 < uint32(ah-dz) {
		goto av
	}
	Q = 0
	goto i
H:
	bl = 25494080
	goto I
J:
	bm = 25493792
	goto K
as:
	ah = 0
	goto at
t:
	br = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if br == 0 {
		goto aw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(P)+80))
	aj = dA
	ak = br<<2 - 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	bs = ah - dB
	if uint32(bs) < 1048576 {
		goto ay
	}
	bt = 4
	if ak != 0 {
		aj = aj + bt
		ak = ak - bt
		goto ax
	}
ay:
	Q = base.B2i32(1048575 < uint32(bs))
	goto i
av:
	bp = 4
	bq = bo - bp
	if bq != 0 {
		ai = ai + bp
		bo = bq
		goto au
	}
	goto t
aw:
	Q = 1
	goto i
M:
	dC = m.G0
	c = dC - 32
	m.G0 = c
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int32)(unsafe.Add(a, uint32(bu)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	al = *(*int32)(unsafe.Add(a, uint32(dE)))
	bv = 25494368
	if uint32(al) < uint32(bv) {
		goto az
	}
	bw = bv
aA:
	if uint32(al) < 25494080 {
		goto aB
	}
	bx = bw
aC:
	am = base.I32_div_s(al-bx, int32(24))
	by = 0
	if base.B2i32(14 < uint32(am))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(am)%32))&1 == by) == by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if aI != 0 {
		g = aI
		goto aa
	}
	L = 0
	goto l
aF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586202
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bw = 25494080
	goto aA
aB:
	bx = 25493792
	goto aC
aD:
	dF = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[34])))
	dG = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	z = dF * dG
	if z < 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	m.StepsLeft = b - 1
	bz = Fn11186(m, l0, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	bA = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	if bz == 0 {
		goto aG
	}
	an = (z + 7) & -8
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = ao & -1048576
	dH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dH != 0 {
		goto aH
	}
	b1 = ao
	b2 = bC
	b3 = 0
aI:
	if b3|base.B2i32(an == 0) != 0 {
		goto aJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	dT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dS)+48)), base.Ui32(an)))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = dU
aK:
	b5 = 40
	da = *(*int64)(unsafe.Add(a, uint32(b4+b5)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = q + b5
	*(*int64)(unsafe.Add(a, uint32(ax))) = -541165879296
	b6 = 24
	*(*int64)(unsafe.Add(a, uint32(q+b6))) = base.I64_extend_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -532575944704
	B = 2
	ba = *(*int64)(unsafe.Add(a, uint32(c+b6)))
	*(*int64)(unsafe.Add(a, uint32(q+32))) = ba
	if uint64(ba) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ba)&-1048576)))
	if d == 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if b7 != q {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(B) < uint32(t) {
		goto aL
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+196))
	b9 = dW + t
	if uint32(b9) < uint32(B) {
		goto m
	}
	ay = 3
	az = b9
aM:
	if uint32(B) < uint32(t) {
		goto aN
	}
	aA = t
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aA
	if uint32(ay) < uint32(az) {
		goto aP
	}
	ca = ay
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ca - aA
aR:
	if da&-4294967296 != -523986010112 {
		goto aS
	}
	db = 0
aT:
	*(*int64)(unsafe.Add(a, uint32(q+16))) = db
	f2 = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = f2&4294967288 | -541165879295
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		v = u
		goto f
	}
	cb = u & -1048576
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if d2 != 0 {
		v = u
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(cb)+32))
	d3 = 48
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	d5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(z)))
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(d6) < uint32(cc) {
		v = u
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)+968))
	if d7 != 0 {
		v = u
		goto f
	}
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if cf == -1 {
		goto aU
	}
	aB = cf
aV:
	if uint32(ce) < uint32(aB) {
		v = u
		goto f
	}
	l = cd + 832
	d8 = 5
	d9 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(d9+172)))
	ea = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+968))
	if eb != 0 {
		goto n
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(cg)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(ce) | base.I64_extend_i32_u(aB)<<32
	if ec == ch {
		goto aW
	}
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(et)
	eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if eu != 99 {
		goto n
	}
aX:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(d8))
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(ev)+68))
	ew = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aH)+1260)), base.Ui32(int32(2))))
	ex = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aH)+1276)), uint32(ex))
	m.StepsLeft = b - 1
	Fn7353(m, aH)
	a = m.M
	b = m.StepsLeft
n:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = ey
f:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = eA
	ct = ez
	aI = v
aY:
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+796))
	if eC != 0 {
		goto aZ
	}
a0:
	m.G0 = c + 32
	goto aE
aG:
	cs = bB
	ct = bA
	aI = 0
	goto aY
aH:
	c9 = *(*int64)(unsafe.Add(a, uint32(ao+40)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dI = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = dI - an
	if c9&-4294967296 != -523986010112 {
		goto a1
	}
	bD = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bD
	i = ap + 40
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dJ == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bE = -2
	aq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bF = aq * -480352335
	if uint32(bF) <= 1 {
		goto a3
	}
	R = bF & bE
a4:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bH = int32(uint32(R) >> (uint(bG) % 32))
	bI = bH << 2
	bJ = A + bI
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ar == 0 {
		goto c
	}
	bK = 32 - bG
	if A != 0 {
		goto a5
	}
	bL = 0
a6:
	bM = A + bL<<2
	if R == ar&-2 {
		goto a7
	}
a8:
	bN = -1
	bO = int32(int64(bN<<(uint(bK)%32)) ^ int64(bN))
	bP = bO & (bH + 1)
	bQ = A + bP<<2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 0 {
		goto c
	}
	as = 2
	at = bR
	au = bP
	bS = bQ
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == at&-2 {
		goto ba
	}
bb:
	bT = (as + au) & bO
	bU = A + bT<<2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV != 0 {
		as = as + 1
		at = bV
		au = bT
		bS = bU
		goto a9
	}
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = bZ & -1048576
	dR = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = bZ
	b2 = b0
	b3 = dR
	goto aI
a1:
	bD = base.I32_wrap_i64(c9)
	goto a2
a3:
	R = bE
	goto a4
a5:
	bL = int32(1) << (uint(bK) % 32)
	goto a6
u:
	if uint32(av) < 2 {
		goto c
	}
	if av&1 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
bd:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = 1
	bY = dN - bX
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bY
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dP != 0 {
		goto be
	}
	S = 0
bf:
	if base.B2i32(uint32(S) < 5)|base.B2i32(uint32(int32(uint32(S)>>2)) < uint32(bY)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dQ = Fn1135(m, i, int32(uint32(S)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(bI+bM)))
	if dK == aq {
		av = ar
		aw = bJ
		goto u
	}
	goto a8
ba:
	dL = *(*int32)(unsafe.Add(a, uint32(bM+au<<2)))
	if dL == aq {
		av = at
		aw = bS
		goto u
	}
	goto bb
bc:
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bW
	dM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dM + bW
	goto bd
be:
	S = bX << (uint(32-dO) % 32)
	goto bf
aJ:
	b4 = b1
	goto aK
bg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto aR
m:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if dX != 1 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if dY != 0 {
		goto b
	}
	if b7 != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = q
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(d0) < uint32(d1) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
aL:
	b8 = 3
	if uint32(b8) < uint32(t) {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ay = b8
	az = dV + t
	goto aM
aN:
	aA = B
	goto aO
aP:
	ca = az
	goto aQ
bh:
	m.StepsLeft = b - 1
	dZ = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto bg
	}
	goto bi
aS:
	db = da & 4294967295
	goto aT
aU:
	aB = cc
	goto aV
aW:
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(ed)+68))
	if aD != aC {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+968))
	if ef&-2 == 2 {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(eg)+3668)) = uint8(ci)
	T = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	eh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(T)+4020)), base.Ui32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(T)+944))
	if cj == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)+940))
	ck = cj << 2
	aF = ck - 4
	cl = 28
	if aF&cl != cl {
		goto bj
	}
	cq = aE
bk:
	if uint32(aF) < 28 {
		goto w
	}
	j = cq
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(ej)+2316)) = uint8(p)
	ek = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(ek)+2316)) = uint8(p)
	el = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(el)+2316)) = uint8(p)
	em = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(em)+2316)) = uint8(p)
	en = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(en)+2316)) = uint8(p)
	eo = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(eo)+2316)) = uint8(p)
	ep = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(ep)+2316)) = uint8(p)
	eq = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(eq)+2316)) = uint8(p)
	cr = j + 32
	if cr != aE+ck {
		j = cr
		goto bl
	}
w:
	er = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T)+4020)), base.Ui32(int32(1))))
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if es == 99 {
		goto aX
	}
	goto n
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	aG = aE
	cm = 0 - (int32(uint32(aF)>>2)+1)&7
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(ei)+2316)) = uint8(cn)
	co = aG + 4
	cp = cm + cn
	if cp != 0 {
		aG = co
		cm = cp
		goto bm
	}
	cq = co
	goto bk
aZ:
	aJ = c + 20
	cu = 0
	eD = m.G0
	n = eD - 16
	m.G0 = n
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cv = *(*int32)(unsafe.Add(a, uint32(eE)+88))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+248))
	*(*int32)(unsafe.Add(a, uint32(cv)+248)) = cu
	if cw == cu {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eF = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < eF {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aK + 1
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+84))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1304)))
	if eG != 0 {
		aM = aK
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)+1100))
	if eH == 4 {
		aM = aK
		goto y
	}
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+1304)) = uint8(cx)
	cy = 12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r + cy
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cw
	eI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	m.StepsLeft = b - 1
	Fn5501(m, eJ, r, n+cy)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(aL)+1304)) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aM = eN - cx
y:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aM
x:
	m.G0 = n + 16
	goto a0
N:
	cz = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, cz, 1)
	a = m.M
	b = m.StepsLeft
	L = cz
	goto l
O:
	cA = 0
	eR = m.G0
	o = eR - 16
	m.G0 = o
	eS = *(*int32)(unsafe.Add(a, uint32(aN)))
	cB = *(*int32)(unsafe.Add(a, uint32(eS)+88))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+248))
	*(*int32)(unsafe.Add(a, uint32(cB)+248)) = cA
	if cC == cA {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(aN)))
	eT = *(*int32)(unsafe.Add(a, uint32(E)+1100))
	if 1 < eT {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+160))
	*(*int32)(unsafe.Add(a, uint32(E)+160)) = aO + 1
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+84))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1304)))
	if eU != 0 {
		aQ = aO
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if eV == 4 {
		aQ = aO
		goto A
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+1304)) = uint8(cD)
	cE = 12
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s + cE
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cC
	eW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(s)+88))
	m.StepsLeft = b - 1
	Fn5501(m, eX, s, o+cE)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+1304)) = uint8(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+160))
	aQ = e1 - cD
A:
	*(*int32)(unsafe.Add(a, uint32(E)+160)) = aQ
z:
	m.G0 = o + 16
	goto P
Q:
	L = 0
	goto l
R:
	e2 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int64)(unsafe.Add(a, uint32(e3+40)))
	if dc&-4294967296 != -523986010112 {
		goto bn
	}
	cF = 0
bo:
	base.MemoryCopy(m, e2, cF, D)
	goto S
bn:
	cF = base.I32_wrap_i64(dc)
	goto bo
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if bb&-4294967296 == -523986010112 {
		goto bp
	}
	aT = cG
bq:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if cK == 0 {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aU = fa
	cL = cK << 2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1048575 < uint32(aT-fb) {
		goto bs
	}
	W = 0
	goto j
T:
	cI = 25494080
	goto U
V:
	cJ = 25493792
	goto W
bp:
	aT = 0
	goto bq
B:
	cO = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if cO == 0 {
		goto bt
	}
	fc = *(*int32)(unsafe.Add(a, uint32(V)+80))
	aV = fc
	aW = cO<<2 - 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aV)))
	cP = aT - fd
	if uint32(cP) < 1048576 {
		goto bv
	}
	cQ = 4
	if aW != 0 {
		aV = aV + cQ
		aW = aW - cQ
		goto bu
	}
bv:
	W = base.B2i32(1048575 < uint32(cP))
	goto j
bs:
	cM = 4
	cN = cL - cM
	if cN != 0 {
		aU = aU + cM
		cL = cN
		goto br
	}
	goto B
bt:
	W = 1
	goto j
Y:
	cS = base.I32_wrap_i64(dd)
	goto Z
ab:
	df = bc & 4294967295
	goto ad
ac:
	cV = g + 16
	de = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if base.B2i32(de&64 == 0) == 0 {
		aY = cV
		G = X
		goto s
	}
	cX = cV
	di = de & 4294967295
	goto ae
af:
	if G != 0 {
		goto bw
	}
	dk = -532575944704
bx:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dk
	H = 2
	cY = g + 32
	dl = *(*int64)(unsafe.Add(a, uint32(cY)))
	if uint64(dl) < 18446743571198377984 {
		goto g
	}
	I = base.I32_wrap_i64(dl)
	Y = I & -1048576
	fl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fl != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if fm == 0 {
		goto g
	}
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(fn)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto g
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if fo == 1 {
		goto by
	}
bz:
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, ft, I, fv)
	a = m.M
	b = m.StepsLeft
g:
	bd = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(cY))) = bd
	if uint64(bd) < 18446743571198377984 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bd)&-1048576)))
	if e == 0 {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if cZ != g {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(H) < uint32(x) {
		goto bA
	}
	fx = *(*int32)(unsafe.Add(a, uint32(e)+196))
	c1 = fx + x
	if uint32(c1) < uint32(H) {
		goto o
	}
	a0 = 3
	a1 = c1
bB:
	if uint32(H) < uint32(x) {
		goto bC
	}
	a2 = x
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = a2
	if uint32(a0) < uint32(a1) {
		goto bE
	}
	c2 = a0
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = c2 - a2
bG:
	goto ag
bw:
	dk = base.I64_extend_i32_u(G) | -498216206336
	goto bx
by:
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+68))
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr+172)))
	if fq != fs {
		goto g
	}
	goto bz
bH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto bG
o:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if fy != 1 {
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if fz != 0 {
		goto d
	}
	if cZ != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	fB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(fB) < uint32(fC) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto d
bA:
	c0 = 3
	if uint32(c0) < uint32(x) {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a0 = c0
	a1 = fw + x
	goto bB
bC:
	a2 = H
	goto bD
bE:
	c2 = a1
	goto bF
bI:
	m.StepsLeft = b - 1
	fA = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		goto bH
	}
	goto bJ
ah:
	fL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+68))
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN+172)))
	if fM != fO {
		goto e
	}
	goto ai
bK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto ap
k:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if fU != 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if fV != 0 {
		goto a
	}
	if c4 != 0 {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = Z
	fX = *(*int32)(unsafe.Add(a, uint32(f)+172))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(fX) < uint32(fY) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto a
aj:
	c5 = 1
	if uint32(c5) < uint32(y) {
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a4 = c5
	a5 = fS + y
	goto ak
al:
	a6 = J
	goto am
an:
	c7 = a5
	goto ao
bL:
	m.StepsLeft = b - 1
	fW = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto bK
	}
	goto bM
aq:
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c8 = fZ
	goto ar
}
func Fn6134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, bX, j, aq, bY, o, H, u, ar, as, at, au, av, aw, ax float64
	var bZ, p, v, w, ay, az, aA, aB, aC, aD, aE, aF float64
	var b0, c, b1, g, b2, aG, q, b3, b4, aH, b5, b6, b7, b8, k, aI int32
	var I, b9, ca, aJ, cb, cc, cd, ce, cf, cg, ch, ci, cj, x, aK, aL int32
	var aM, V, ck, aN, cl, d, aO, cm, cn, aP, aQ, aR, co, cp, aS, cq int32
	var aT, cr, cs, ct, J, aU, aV, cu, K, cv, cw, W, aW, aX, aY, aZ int32
	var a0, a1, a2, cx, X, L, N, a3, y, a4, a5, a6, a7, cy, cz, O int32
	var l, a8, z, a9, ba, bb, cA, P, bc, bd, cB, be, bf, bg, Y, Z int32
	var e, i, bh, r, cC, cD, bi, cE, cF, cG, cH, n, bj, Q, cI, cJ int32
	var bk, cK, cL, cM, cN, cO, cP, cQ, cR, cS, A, bl, bm, bn, aa, cT int32
	var bo, cU, s, bp, f, h, cV, cW, ab, bq, br, bs, cX, bt, cY, cZ int32
	var bu, c0, bv, R, ac, c1, ad, c2, S, ae, c3, af, c4, B, t, C int32
	var bw, bx, by, ag, bz, bA, bB, bC, bD, T, c5, D, c6, c7, ah, c8 int32
	var c9 int32
	var bE, bF, bG, U, bH, bI, bJ, bK, E, ai, bL, bM, F, bN, bO, bP int64
	var bQ, da, db, dc, dd, de, aj, ak, df, bR, dg, al, bS, bT, bU, dh int64
	var am, bV, bW, an, G, di, dj int64
	ao = float64(0)
	b0 = m.G0
	c = b0 - 48
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b1-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	aG = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if aG != 0 {
		d = aG
		goto d
	}
	q = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3-16))))
	if b4&8 != 0 {
		k = q
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bE&-4294967296 == -515396075520 {
		k = q
		goto b
	}
	aH = base.I32_wrap_i64(bE)
	if aH == 0 {
		k = q
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(aH+40)))
	if base.B2i32(bF&8 == 0) == 0 {
		goto v
	}
	if bF&16 == 0 {
		k = q
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if b5 != 0 {
		k = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if b6 != 0 {
		k = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if b7 != 0 {
		k = 1
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(b8 != 0)
b:
	aI = k
w:
	if aI != 0 {
		goto x
	}
	I = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9-16))))
	if ca&8 == I {
		d = I
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd != 25489056 {
		d = I
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if ce == 0 {
		d = I
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)+8))))
	ch = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	x = *(*int32)(unsafe.Add(a, uint32(cj)))
	if base.B2i32(uint32(x) < 25493792)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto y
	}
	aK = 25494368
	if uint32(x) < uint32(aK) {
		goto z
	}
	aL = aK
A:
	if uint32(x) < 25494080 {
		goto B
	}
	aM = aL
C:
	V = base.I32_div_s(x-aM, int32(24))
	if base.B2i32(14 < uint32(V))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(V)%32))&1 == 0) != 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[34])))
	aN = ck
E:
	cl = base.I32_div_u_s(cg-ch, aN)
	d = cl
d:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if base.B2i32(uint32(aP) < 25494080)|base.B2i32(25494368 <= uint32(aP)) != 0 {
		goto F
	}
	aQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, aQ, 1)
	a = m.M
	b = m.StepsLeft
	ah = aQ
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	m.G0 = c + 48
	m.StepsLeft = b
	return ah
F:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ct != 0 {
		goto G
	}
	J = 8637704
H:
	aU = 16
	aV = c + aU
	cu = m.G0
	K = cu - aU
	m.G0 = K
	cv = *(*int32)(unsafe.Add(a, uint32(aO)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = 25494368
	if uint32(W) < uint32(aW) {
		goto I
	}
	aX = aW
J:
	if uint32(W) < 25494080 {
		goto K
	}
	aY = aX
L:
	aZ = base.I32_div_s(W-aY, int32(24))
	if uint32(aZ) < 9 {
		goto r
	}
	a0 = 0
	switch aZ - 9 {
	case 0, 1:
		goto M
	case 2:
		goto r
	case 3, 4, 5:
		goto N
	default:
		L = a0
	}
h:
	m.G0 = K + 16
	if L == 0 {
		D = 0
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(N) <= 1 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	ai = E & -4294967296
	if ai == -523986010112 {
		O = N
		l = 0
		goto i
	}
	if ai == -541165879296 {
		goto P
	}
	if uint64(E) < 18446743528248705024 {
		goto Q
	}
	if ai != -489626271744 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))))
	if a7&2048 == 0 {
		goto s
	}
	u = base.F64_convert_i32_u(int32(uint32(a7) >> 16))
j:
	ar = base.F64_convert_i32_u(d)
	if base.F64_lt(ar, u) != 0 {
		goto R
	}
	as = u
S:
	aw = as
T:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = cz
	l = base.I32_trunc_sat_f64_u(aw)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	if uint32(O) < 3 {
		e = l
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	bM = bL & -4294967296
	if bM == -523986010112 {
		e = l
		goto f
	}
	if bM == -541165879296 {
		goto U
	}
	ba = 16
	bb = a8 + ba
	ax = float64(0)
	cA = m.G0
	P = cA - ba
	m.G0 = P
	F = *(*int64)(unsafe.Add(a, uint32(bb)))
	bN = F & -4294967296
	if bN == -541165879296 {
		goto V
	}
	if uint64(F) < 18446743528248705024 {
		goto W
	}
	if bN != -489626271744 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))))
	if bc&2048 == 0 {
		goto t
	}
	w = base.F64_convert_i32_u(int32(uint32(bc) >> 16))
k:
	ay = base.F64_convert_i32_u(d)
	if base.F64_lt(ay, w) != 0 {
		goto X
	}
	az = w
Y:
	aD = az
Z:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = base.I32_trunc_sat_f64_u(aD)
	be = 1
aa:
	m.G0 = P + 16
	if be != 0 {
		e = l
		goto f
	}
	D = 0
e:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	ah = D
	goto q
x:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co-16))))
	if cp&8 != 0 {
		goto l
	}
	bG = *(*int64)(unsafe.Add(a, uint32(aR+16)))
	if bG&-4294967296 == -515396075520 {
		goto l
	}
	aS = base.I32_wrap_i64(bG)
	if aS == 0 {
		goto l
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aS+40))))
	if cq&8 != 0 {
		aT = 602
		goto ab
	}
l:
	aT = 605
ab:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aT, 0, 1)
	a = m.M
	b = m.StepsLeft
	ah = 0
	goto q
v:
	aI = 1
	goto w
D:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aN = 1
	goto E
z:
	aL = 25494080
	goto A
B:
	aM = 25493792
	goto C
G:
	J = cs
	goto H
N:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
u:
	L = 1
	goto h
r:
	U = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(U) <= 18446743536838639615 {
		goto ac
	}
	a2 = 0
	m.StepsLeft = b - 1
	cx = Fn1672(m, l0, J, K+8)
	a = m.M
	b = m.StepsLeft
	if cx == a2 {
		L = a2
		goto h
	}
	bX = *(*float64)(unsafe.Add(a, uint32(K)+8))
	j = bX
ad:
	X = 0
	bH = base.I64_reinterpret_f64(j)
	bI = bH & 9223372036854775807
	bJ = 9218868437227405312
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == X)|(base.B2i32(bH == int64(-9223372036854775807-1))|base.B2i32(bI == bJ)|base.B2i32(uint64(bJ) < uint64(bI)))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == X)|base.F64_ne(j, base.F64_trunc(j))) == X {
		goto ae
	}
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	aq = j
ag:
	bK = base.I64_reinterpret_f64(aq)
ah:
	*(*int64)(unsafe.Add(a, uint32(aV))) = bK
	goto u
I:
	aX = 25494080
	goto J
K:
	aY = 25493792
	goto L
M:
	m.StepsLeft = b - 1
	a1 = Fn5385(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		L = a0
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(a1) | -493921239040
	goto u
ac:
	if uint64(U) < 18446743528248705024 {
		goto ai
	}
	ap = base.F64_convert_i32_s(base.I32_wrap_i64(U))
aj:
	j = ap
	goto ad
ai:
	ap = base.F64_reinterpret_i64(U)
	goto aj
ae:
	bK = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto ah
af:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ag
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if bh != 0 {
		s = bh
		goto g
	}
	r = 0
	cC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC-16))))
	if cD&8 != 0 {
		n = r
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if bO&-4294967296 == -515396075520 {
		n = r
		goto c
	}
	bi = base.I32_wrap_i64(bO)
	if bi == 0 {
		n = r
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(bi+40)))
	if base.B2i32(bP&8 == 0) == 0 {
		goto ak
	}
	if bP&16 == 0 {
		n = r
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if cE != 0 {
		n = r
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if cF != 0 {
		n = r
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if cG != 0 {
		n = 1
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	n = base.B2i32(cH != 0)
c:
	bj = n
al:
	if bj != 0 {
		goto am
	}
	Q = 0
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI-16))))
	if cJ&8 == Q {
		s = Q
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM != 25489056 {
		s = Q
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if cN == 0 {
		s = Q
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)+8))))
	cQ = *(*int32)(unsafe.Add(a, uint32(i+32)))
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	A = *(*int32)(unsafe.Add(a, uint32(cS)))
	if base.B2i32(uint32(A) < 25493792)|base.B2i32(25494656 <= uint32(A)) != 0 {
		goto an
	}
	bl = 25494368
	if uint32(A) < uint32(bl) {
		goto ao
	}
	bm = bl
ap:
	if uint32(A) < 25494080 {
		goto aq
	}
	bn = bm
ar:
	aa = base.I32_div_s(A-bn, int32(24))
	if base.B2i32(14 < uint32(aa))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aa)%32))&1 == 0) != 0 {
		goto as
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[34])))
	bo = cT
at:
	cU = base.I32_div_u_s(cP-cQ, bo)
	s = cU
g:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(s) < uint32(bp) {
		goto au
	}
	f = bp
av:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	if uint32(f) <= uint32(e) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	bq = 25494368
	if uint32(ab) < uint32(bq) {
		goto aw
	}
	br = bq
ax:
	if uint32(ab) < 25494080 {
		goto ay
	}
	bs = br
az:
	cX = base.I32_div_s(ab-bs, int32(24))
	switch cX {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8:
		goto aI
	case 9:
		goto aJ
	case 10:
		goto aK
	case 11:
		goto aL
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	e = Z
	goto f
O:
	Y = d
	Z = 0
	goto m
P:
	y = base.I32_wrap_i64(E)
	if 0 <= y {
		goto aM
	}
	a5 = 0
	if uint32(a5-y) <= uint32(d) {
		goto aN
	}
	a6 = a5
aO:
	O = N
	l = a6
	goto i
aM:
	if uint32(d) < uint32(y) {
		goto aP
	}
	a4 = y
aQ:
	O = N
	l = a4
	goto i
aP:
	a4 = d
	goto aQ
aN:
	a6 = d + y
	goto aO
aR:
	at = float64(0)
	au = base.F64_add(H, base.F64_convert_i32_u(d))
	if base.F64_lt(au, at) != 0 {
		goto aS
	}
	av = au
aT:
	aw = av
	goto T
aU:
	D = 0
	goto e
Q:
	o = base.F64_reinterpret_i64(E)
aV:
	if base.F64_eq(o, float64(0)) != 0 {
		u = ao
		goto j
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		goto aW
	}
	H = base.F64_add(base.F64_trunc(o), float64(0))
aX:
	if base.F64_ge(H, float64(0)) == 0 {
		goto aR
	}
	u = H
	goto j
s:
	m.StepsLeft = b - 1
	cy = Fn1672(m, l0, a3+8, c+40)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto aU
	}
	bY = *(*float64)(unsafe.Add(a, uint32(c)+40))
	o = bY
	goto aV
aW:
	if base.F64_eq(o, o) != 0 {
		H = o
		goto aX
	}
	u = ao
	goto j
R:
	as = ar
	goto S
aS:
	av = at
	goto aT
aY:
	bf = 0
	if uint32(bf-z) <= uint32(d) {
		goto aZ
	}
	bg = bf
a0:
	Y = bg
	Z = l
	goto m
U:
	z = base.I32_wrap_i64(bL)
	if z < 0 {
		goto aY
	}
	if uint32(d) < uint32(z) {
		goto a1
	}
	a9 = z
a2:
	Y = a9
	Z = l
	goto m
a1:
	a9 = d
	goto a2
a3:
	aA = float64(0)
	aB = base.F64_add(v, base.F64_convert_i32_u(d))
	if base.F64_lt(aB, aA) != 0 {
		goto a4
	}
	aC = aB
a5:
	aD = aC
	goto Z
n:
	if base.F64_ge(v, float64(0)) == 0 {
		goto a3
	}
	w = v
	goto k
V:
	v = base.F64_convert_i32_s(base.I32_wrap_i64(F))
	goto n
W:
	p = base.F64_reinterpret_i64(F)
a6:
	if base.F64_eq(p, float64(0)) != 0 {
		w = ax
		goto k
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		goto a7
	}
	v = base.F64_add(base.F64_trunc(p), float64(0))
	goto n
t:
	bd = 0
	m.StepsLeft = b - 1
	cB = Fn1672(m, l0, bb, P+8)
	a = m.M
	b = m.StepsLeft
	if cB == bd {
		be = bd
		goto aa
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(P)+8))
	p = bZ
	goto a6
a7:
	if base.F64_eq(p, p) != 0 {
		v = p
		goto n
	}
	w = ax
	goto k
X:
	az = ay
	goto Y
a4:
	aC = aA
	goto a5
aZ:
	bg = d + z
	goto a0
a:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	*(*int64)(unsafe.Add(a, uint32(c5-16))) = dj | -498216206336
	D = 1
	goto e
aA:
	di = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6305(m, h, di, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aL:
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(an) < 18446743528248705024 {
		goto a8
	}
	G = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(an)))
a9:
	B = base.I32_wrap_i64(int64(uint64(G)>>48)) & 32768
	t = base.I32_wrap_i64(int64(uint64(G) >> 32))
	C = t & 2147483647
	if 2146435072 <= uint32(C) {
		goto ba
	}
	if 1089470464 <= uint32(C) {
		goto bb
	}
	bx = base.I32_wrap_i64(G)
	if 1058013184 <= uint32(C) {
		goto bc
	}
	if 1046478848 <= uint32(C) {
		goto bd
	}
	bD = B
be:
	T = bD
o:
	m.StepsLeft = b - 1
	Fn6313(m, h, T, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aK:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ae == 0 {
		goto bf
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(ae) < 3 {
		goto bg
	}
	af = c3
bh:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	if ae != 1 {
		goto bi
	}
	am = bU
bj:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c4&8 != 0 {
		goto bk
	}
	bV = am
bl:
	bW = bV
bm:
	m.StepsLeft = b - 1
	Fn6311(m, h, bW, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aJ:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ac == 0 {
		goto bn
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ac) < 3 {
		goto bo
	}
	ad = c1
bp:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	if ac != 1 {
		goto bq
	}
	al = bR
br:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c2&8 != 0 {
		goto bs
	}
	bS = al
bt:
	bT = bS
bu:
	m.StepsLeft = b - 1
	Fn6311(m, h, bT, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aI:
	df = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6310(m, h, df, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aH:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(ak) < 18446743528248705024 {
		goto bv
	}
	aF = base.F64_convert_i32_s(base.I32_wrap_i64(ak))
bw:
	m.StepsLeft = b - 1
	Fn6309(m, h, aF, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aG:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(aj) < 18446743528248705024 {
		goto bx
	}
	aE = base.F64_convert_i32_s(base.I32_wrap_i64(aj))
by:
	m.StepsLeft = b - 1
	Fn6308(m, h, base.F32_demote_f64(aE), e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aF:
	de = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6307(m, h, de, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aE:
	dd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6307(m, h, dd, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aD:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6306(m, h, dc, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aC:
	db = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6306(m, h, db, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
aB:
	da = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6305(m, h, da, e, f)
	a = m.M
	b = m.StepsLeft
	goto a
am:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY-16))))
	if cZ&8 != 0 {
		goto p
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(bt+16)))
	if bQ&-4294967296 == -515396075520 {
		goto p
	}
	bu = base.I32_wrap_i64(bQ)
	if bu == 0 {
		goto p
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+40))))
	if c0&8 != 0 {
		bv = 602
		goto bz
	}
p:
	bv = 605
bz:
	m.StepsLeft = b - 1
	Fn11038(m, l0, bv, 0, 1)
	a = m.M
	b = m.StepsLeft
	D = 0
	goto e
ak:
	bj = 1
	goto al
as:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bo = 1
	goto at
ao:
	bm = 25494080
	goto ap
aq:
	bn = 25493792
	goto ar
au:
	f = s
	goto av
aw:
	br = 25494080
	goto ax
ay:
	bs = 25493792
	goto az
bx:
	aE = base.F64_reinterpret_i64(aj)
	goto by
bv:
	aF = base.F64_reinterpret_i64(ak)
	goto bw
bn:
	bT = 0
	goto bu
bo:
	ad = R + 8
	goto bp
bq:
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(ad)+4)))
	al = dg<<32 | bR
	goto br
bs:
	bS = 0 - al
	goto bt
bf:
	bW = 0
	goto bm
bg:
	af = S + 8
	goto bh
bi:
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(af)+4)))
	am = dh<<32 | bU
	goto bj
bk:
	bV = 0 - am
	goto bl
a8:
	G = an
	goto a9
ba:
	if G&4503599627370495 == 0 {
		goto bA
	}
	bw = int32(uint32(t)>>10)&511 | 512
bB:
	T = B | bw | 31744
	goto o
bA:
	bw = 0
	goto bB
bb:
	T = B | 31744
	goto o
bc:
	by = int32(uint32(t) >> 10)
	T = (by|base.B2i32(t&511|bx != 0))&int32(uint32(t)>>9)&1 + (by&2097151 - 1032192 | B)
	goto o
bd:
	ag = t&1048575 | 1048576
	bz = int32(uint32(C) >> 20)
	bA = 1018 - bz
	bB = int32(uint32(ag) >> (uint(1019-bz) % 32))
	bC = -1
	bD = int32(uint32(ag)>>(uint(bA)%32))&(bB|base.B2i32(ag&int32(int64(bC<<(uint(bA)%32))^int64(bC))|bx != 0))&1 + (bB | B)
	goto be
}
func Fn6207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var J, bI, b, bJ, bK, bL, f, af, h, bM, bN, ag, bO, bP, bQ, bR int32
	var l, ah, bS, bT, ai, bU, bV, bW, bX, bY, bZ, b0, b1, b2, s, aj int32
	var ak, al, K, b3, am, b4, o, b5, an, ao, A, b6, b7, L, N, O int32
	var ap, t, P, aq, ar, as, at, Q, au, p, av, B, q, C, b8, D int32
	var aw, R, ax, ay, az, S, d, T, b9, ca, c, cb, cc, aA, U, cd int32
	var ce, cf, aB, cg, ch, V, ci, aC, aD, aE, aF, cj, ck, W, cl, aG int32
	var aH, aI, aJ, cm, cn, X, co, aK, aL, aM, Y, cp, aN, aO, aP, aQ int32
	var cq, cr, E, cs, aR, aS, aT, ct, aU, aV, aW, aX, cu, cv, Z, cw int32
	var aY, aZ, a0, F, cx, a1, a2, a3, cy, a4, a5, a6, a7, cz, cA, u int32
	var cB, a8, a9, ba, cC, bb, bc, bd, cD, be, bf, bg, bh, cE, cF, i int32
	var bi, cG, cH, cI, cJ, bj, bk, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, G, aa, cU, v, w, ab, bl, bm, bn, bo, ac, bp, H, cV, cW int32
	var cX, ad, g, bq, r, cY, cZ, br, c0, c1, c2, c3, n, bs, c4, c5 int32
	var bt, c6, c7, c8, c9, da, db, dc, dd, de, x, bu, bv, bw, ae, df int32
	var bx, dg, by, dh, di, dj, bz, bA, dk, dl, dm, dn, y, do, dp, bB int32
	var bC, bD, k, I, bE, dq, j, z, bF, bG, bH int64
	var dr float64
	J = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+4)))
	if bL&16 == J {
		q = J
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if af != 0 {
		o = af
		goto d
	}
	h = 0
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM-16))))
	if bN&8 != 0 {
		l = h
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bC&-4294967296 == -515396075520 {
		l = h
		goto b
	}
	ag = base.I32_wrap_i64(bC)
	if ag == 0 {
		l = h
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(bD&8 == 0) == 0 {
		goto p
	}
	if bD&16 == 0 {
		l = h
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bO != 0 {
		l = h
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bP != 0 {
		l = h
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bQ != 0 {
		l = 1
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = base.B2i32(bR != 0)
b:
	ah = l
q:
	if ah != 0 {
		o = h
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS-16))))
	if bT&8 == 0 {
		o = h
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != 25489056 {
		o = h
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bX == 0 {
		o = h
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)+8))))
	b0 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto r
	}
	aj = 25494368
	if uint32(s) < uint32(aj) {
		goto s
	}
	ak = aj
t:
	if uint32(s) < 25494080 {
		goto u
	}
	al = ak
v:
	K = base.I32_div_s(s-al, int32(24))
	if base.B2i32(14 < uint32(K))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(K)%32))&1 == 0) != 0 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[34])))
	am = b3
x:
	b4 = base.I32_div_u_s(bZ-b0, am)
	o = b4
d:
	if base.B2i32(uint32(o-l4) < uint32(l3))|base.B2i32(uint32(o) < uint32(l4)) != 0 {
		q = J
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an-12)))
	if uint32(l3) < uint32(ao) {
		goto y
	}
	A = ao
z:
	if A == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+40)))
	L = 0
	N = an
	O = b7 + l4<<2
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	k = *(*int64)(unsafe.Add(a, uint32(N)))
	I = k & -4294967296
	if 18446743536838639616 <= uint64(k) {
		goto C
	}
	if I == -541165879296 {
		goto D
	}
	ap = 0
	if 18446743528248705023 < uint64(k) {
		p = ap
		goto e
	}
	t = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(t) < 1023)|base.B2i32(1106 < uint32(t)) != 0 {
		p = ap
		goto e
	}
	P = (t - 1023) & 65535
	aq = 52
	if 1076 <= uint32(t) {
		goto E
	}
	bE = int64(uint64(k) >> (uint(base.I64_extend_i32_u(aq-P)) % 64))
F:
	ar = base.I32_wrap_i64(bE)
	as = 1
	at = as << (uint(P) % 32)
	if uint32(t) < 1055 {
		goto G
	}
	Q = ar
H:
	if k < 0 {
		goto I
	}
	au = Q
J:
	p = au
e:
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	av = L + 1
	if A != av {
		L = av
		N = N + 8
		O = O + 4
		goto B
	}
	B = A
k:
	if l3 == B {
		bB = 1
		goto K
	}
	q = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	C = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	if uint32(l3) <= uint32(q) {
		goto L
	}
	D = b + 16
	aw = 2
	R = l0 + 48
	ax = 1
	ay = b + 52
	az = b + 32
	S = q<<(uint(ax)%32) | ax
	d = q
	T = q<<(uint(aw)%32) + l4<<(uint(aw)%32)
M:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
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
	Z = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto Q
	}
	u = 1
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cB)
	a8 = d - Z*100000000
	a9 = 1000000
	ba = base.I32_div_u_s(a8, a9)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cC)
	bb = a8 - ba*a9
	bc = 10000
	bd = base.I32_div_u_s(bb, bc)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cD)
	be = bb - bd*bc
	bf = 65535
	bg = 100
	bh = base.I32_div_u_s(be&bf, bg)
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cE)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32((be-bh*bg)&bf<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cF)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bi = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bi == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
S:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if bj != 0 {
		goto T
	}
U:
	m.StepsLeft = e - 1
	cK = Fn6978(m, l0, l2, az, ay, D)
	a = m.M
	e = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cK != 0 {
		goto l
	}
	y = 0
g:
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	bB = y
K:
	m.G0 = b + 80
	m.StepsLeft = e
	return bB
p:
	ah = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = 1
	goto x
s:
	ak = 25494080
	goto t
u:
	al = 25493792
	goto v
y:
	A = l3
	goto z
A:
	B = 0
	goto k
C:
	if base.B2i32(I == -532575944704)|base.B2i32(I == -523986010112) != 0 {
		p = 0
		goto e
	}
	if I != -515396075520 {
		B = L
		goto k
	}
	p = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto e
D:
	p = base.I32_wrap_i64(k)
	goto e
E:
	bE = k << (uint(base.I64_extend_i32_u(P-aq)) % 64)
	goto F
G:
	Q = int32(int64(ar&(at-as)) + int64(at))
	goto H
I:
	au = 0 - Q
	goto J
L:
	y = 1
	goto g
m:
	y = 0
	goto g
R:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto S
O:
	if uint32(d) <= 9999 {
		goto V
	}
	V = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto W
	}
	W = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(W)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cl)
	aG = d - V*10000
	aH = 65535
	aI = 100
	aJ = base.I32_div_u_s(aG&aH, aI)
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(W)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32((aG-aJ*aI)&aH<<(uint(W)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cn)
	i = b + 76
	goto a
V:
	if uint32(d) <= 99 {
		goto X
	}
	aA = d & 65535
	U = base.I32_div_u_s(aA, int32(100))
	if uint32(d) <= 999 {
		goto Y
	}
	aB = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(aB)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32((d-U*100)&65535<<(uint(aB)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ch)
	i = b + 74
	goto a
X:
	if !(uint32(d) <= 9) {
		cc = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cc)
		i = b + 72
		goto a
	}
	cb = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cb)
	i = b + 71
	goto a
Y:
	cd = U | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cd)
	ce = base.I32_rem_u_s(aA, int32(100))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<1)+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cf)
	i = b + 73
	goto a
W:
	ci = V | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ci)
	aC = base.I32_rem_u_s(d, int32(10000))
	aD = 100
	aE = base.I32_div_u_s(aC, aD)
	aF = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<(uint(aF)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32((aC-aE*aD)&65535<<(uint(aF)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ck)
	i = b + 75
	goto a
P:
	X = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		E = 1
		cs = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(E)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cs)
		aR = d - X*1000000
		aS = 10000
		aT = base.I32_div_u_s(aR, aS)
		ct = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(E)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ct)
		aU = aR - aT*aS
		aV = 65535
		aW = 100
		aX = base.I32_div_u_s(aU&aV, aW)
		cu = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<(uint(E)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cu)
		cv = int32(*(*uint16)(unsafe.Add(a, uint32((aU-aX*aW)&aV<<(uint(E)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cv)
		i = b + 78
		goto a
	}
	co = X + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(co)
	aK = base.I32_rem_u_s(d, int32(1000000))
	aL = 10000
	aM = base.I32_div_u_s(aK, aL)
	Y = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(Y)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cp)
	aN = aK - aM*aL
	aO = 65535
	aP = 100
	aQ = base.I32_div_u_s(aN&aO, aP)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(Y)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cq)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32((aN-aQ*aP)&aO<<(uint(Y)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cr)
	i = b + 77
	goto a
Q:
	cw = Z | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cw)
	aY = base.I32_rem_u_s(d, int32(100000000))
	aZ = 1000000
	a0 = base.I32_div_u_s(aY, aZ)
	F = 1
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(F)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cx)
	a1 = aY - a0*aZ
	a2 = 10000
	a3 = base.I32_div_u_s(a1, a2)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(F)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cy)
	a4 = a1 - a3*a2
	a5 = 65535
	a6 = 100
	a7 = base.I32_div_u_s(a4&a5, a6)
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(F)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cz)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32((a4-a7*a6)&a5<<(uint(F)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cA)
	i = b + 79
	goto a
l:
	G = b + 24
	aa = 0
	cU = m.G0
	v = cU - 16
	m.G0 = v
	j = *(*int64)(unsafe.Add(a, uint32(D)))
	z = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto Z
	}
	if z == -541165879296 {
		goto aa
	}
	if 18446743528248705023 < uint64(j) {
		H = aa
		goto h
	}
	w = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(w) < 1023)|base.B2i32(1106 < uint32(w)) != 0 {
		H = aa
		goto h
	}
	ab = (w - 1023) & 65535
	bl = 52
	if 1076 <= uint32(w) {
		goto ab
	}
	bF = int64(uint64(j) >> (uint(base.I64_extend_i32_u(bl-ab)) % 64))
ac:
	bm = base.I32_wrap_i64(bF)
	bn = 1
	bo = bn << (uint(ab) % 32)
	if uint32(w) < 1055 {
		goto ad
	}
	ac = bm
ae:
	if j < 0 {
		goto af
	}
	bp = ac
ag:
	H = bp
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
i:
	ad = 1
n:
	m.G0 = v + 16
	if ad == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bq != 0 {
		goto ah
	}
	r = 0
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY-16))))
	if cZ&8 != 0 {
		n = r
		goto c
	}
	bG = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bG&-4294967296 == -515396075520 {
		n = r
		goto c
	}
	br = base.I32_wrap_i64(bG)
	if br == 0 {
		n = r
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(bH&8 == 0) == 0 {
		goto ai
	}
	if bH&16 == 0 {
		n = r
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if c0 != 0 {
		n = r
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if c1 != 0 {
		n = r
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if c2 != 0 {
		n = 1
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	n = base.B2i32(c3 != 0)
c:
	bs = n
aj:
	if bs != 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4-16))))
	if c5&8 == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 != 25489056 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c9 == 0 {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da)+8))))
	dc = *(*int32)(unsafe.Add(a, uint32(g+32)))
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	x = *(*int32)(unsafe.Add(a, uint32(de)))
	if base.B2i32(uint32(x) < 25493792)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto ak
	}
	bu = 25494368
	if uint32(x) < uint32(bu) {
		goto al
	}
	bv = bu
am:
	if uint32(x) < 25494080 {
		goto an
	}
	bw = bv
ao:
	ae = base.I32_div_s(x-bw, int32(24))
	if base.B2i32(14 < uint32(ae))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ae)%32))&1 == 0) != 0 {
		goto ap
	}
	df = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[34])))
	bx = df
aq:
	dg = base.I32_div_u_s(db-dc, bx)
	by = dg
ar:
	if uint32(by) <= uint32(l4+d) {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+40)))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(di+T))) = dj
f:
	bz = 1
	bA = d + bz
	if l3 != bA {
		S = S + 2
		d = bA
		T = T + 4
		goto M
	}
	y = bz
	goto g
as:
	m.StepsLeft = e - 1
	cP = m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, az, ay, D)
	a = m.M
	e = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cP != 0 {
		goto l
	}
	y = 0
	goto g
T:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if bk != 0 {
		goto as
	}
	goto U
at:
	if z == -489626271744 {
		goto au
	}
	m.StepsLeft = e - 1
	cW = Fn1672(m, l0, D, v+8)
	a = m.M
	e = m.StepsLeft
	if cW != 0 {
		goto o
	}
	ad = 0
	goto n
Z:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		H = aa
		goto h
	}
	if z != -515396075520 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = base.B2i32(base.I32_wrap_i64(j) != 0)
	goto i
aa:
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(j)
	goto i
ab:
	bF = j << (uint(base.I64_extend_i32_u(ab-bl)) % 64)
	goto ac
ad:
	ac = int32(int64(bm&(bo-bn)) + int64(bo))
	goto ae
af:
	bp = 0 - ac
	goto ag
o:
	dr = *(*float64)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = e - 1
	cX = Fn5867(m, dr)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	goto i
au:
	m.StepsLeft = e - 1
	cV = Fn1806(m, l0, base.I32_wrap_i64(j), v+8)
	a = m.M
	e = m.StepsLeft
	if cV != 0 {
		goto o
	}
	ad = 0
	goto n
ah:
	by = bq
	goto ar
ai:
	bs = 1
	goto aj
ap:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bx = 1
	goto aq
al:
	bv = 25494080
	goto am
an:
	bw = 25493792
	goto ao
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aL, b, aM, aN, O, P, p, Q, R, y, aO, e, S, q, j, aP int32
	var aQ, aR, T, aS, U, V, W, X, aT, Y, aU, aV, aW, z, Z, aa int32
	var ab, h, ac, aX, aY, aZ, ad, a0, a1, a2, ae, af, r, ag, ah, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ai, aj, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, ak, al, bp, bq, s, br, bs, k, A int32
	var bt, l, am, bu, an, t, ao, bv, B, ap, bw, aq, ar, as, bx, C int32
	var at, by, au, av, bz, bA, bB, bC, bD, D, bE, aw, ax, bF, bG, ay int32
	var bH, az, u, f, bI, bJ, bK, bL, bM, E, n, v, bN, F, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, d, aA, bY, bZ, b0, G, aB, aC int32
	var b1, b2, b3, b4, b5, b6, aD, b7, b8, g, aE, b9, ca, cb, cc, cd int32
	var H, aF, ce, cf, cg, I, ch, ci, cj, ck, aG, cl, J, o, w, cm int32
	var K, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, i, L, cy, aH int32
	var cz, x, cA, cB int32
	var aI, N, aJ, aK int64
	_, _, _, _ = a7, bk, b8, ch
	aL = m.G0
	b = aL - 80
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	O = *(*int32)(unsafe.Add(a, uint32(aN+56)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+1024))
	if P == 0 {
		goto j
	}
	A = P
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 12
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	aw = A
l:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 20
	bG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = int32(uint32(bG)>>6) & 31
	if uint32(ay) <= 16 {
		goto m
	}
	az = 25
n:
	u = 0
	m.StepsLeft = c - 1
	f = Fn1633(m, l0, az, u, b+48, u)
	a = m.M
	c = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if f == u {
		x = u
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+4)))
	if bL&1984 != 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = bM
p:
	aI = *(*int64)(unsafe.Add(a, uint32(E)))
	if uint64(aI) < 18446743571198377984 {
		goto c
	}
	n = base.I32_wrap_i64(aI)
	v = n & -1048576
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if bN != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if bO == 0 {
		goto c
	}
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bP)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if bQ == 1 {
		goto q
	}
r:
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	Fn3508(m, bV, n, bX)
	a = m.M
	c = m.StepsLeft
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E))) = N
	if uint64(N) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if d == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aA != f {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch bY {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
s:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if b1 != 1 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if b2 != 0 {
		goto a
	}
	if aA != 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(b4) < uint32(b5) {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if b6 == 0 {
		goto x
	}
y:
	g = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+144))
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+968))
	if ca == 3 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if cb != 99 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = cd - 1
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aF) <= uint32(H) {
		goto z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(g))) = cf - -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = *(*int32)(unsafe.Add(a, uint32(cg)+68))
	ch = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(I)+1260)), base.Ui32(int32(1))))
	ci = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+1276)), uint32(ci))
	m.StepsLeft = c - 1
	Fn7353(m, I)
	a = m.M
	c = m.StepsLeft
a:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aG = int32(uint32(ck)>>6) & 31
	if 2 <= uint32(aG) {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = cl + (1-aG)<<3
B:
	aJ = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(aJ) < 18446743571198377984 {
		goto d
	}
	o = base.I32_wrap_i64(aJ)
	w = o & -1048576
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if cm != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if cn == 0 {
		goto d
	}
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(co)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if cp == 1 {
		goto C
	}
D:
	cu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	Fn3508(m, cu, o, cw)
	a = m.M
	c = m.StepsLeft
d:
	if l2 != 0 {
		goto E
	}
	aK = -515396075520
F:
	*(*int64)(unsafe.Add(a, uint32(J))) = aK
	x = f
f:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	m.G0 = b + 80
	m.StepsLeft = c
	return x
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cz
	x = aH
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	l = k + 128
	am = b + 40
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bu != 1 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+256))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ao != 0 {
		goto H
	}
I:
	as = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if as != 0 {
		goto J
	}
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bz != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bC) < uint32(bD) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, k, 20)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	if D != 0 {
		aw = D
		goto l
	}
	x = 0
	goto f
j:
	p = O + 1024
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	y = b + 40
	aO = m.G0
	e = aO - 16
	m.G0 = e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if S == R {
		goto N
	}
	q = S
O:
	switch q - 2 {
	case 0:
		j = Q
		goto b
	default:
	case 3:
		goto P
	case 7:
		goto Q
	case 11:
		goto R
	case 15:
		goto S
	case 19:
		goto T
	case 23:
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ab = 12
	h = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	if z != 0 {
		goto W
	}
	ak = ac
	al = h
X:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto g
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	T = *(*int32)(unsafe.Add(a, uint32(aR+j<<2)+876))
	if T != 0 {
		goto Y
	}
	m.StepsLeft = c - 1
	U = Fn5434(m, l0, q)
	a = m.M
	c = m.StepsLeft
	V = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	if U == 0 {
		goto Z
	}
	X = e + 12
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = 0
	m.StepsLeft = c - 1
	aU = Fn1633(m, l0, q, base.B2i32(aT != Y), X, Y)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = aU
	Z = aW
	aa = aV
ab:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	m.G0 = e + 16
	goto V
P:
	j = 1
	goto b
U:
	j = 6
	goto b
T:
	j = 5
	goto b
S:
	j = 4
	goto b
R:
	j = 3
	goto b
Q:
	j = 2
	goto b
N:
	q = 2
	goto O
Z:
	z = 0
	Z = W
	aa = V
	goto ab
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 20
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	X = e + 12
	goto aa
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	if s == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if k != 0 {
		goto G
	}
	A = s
	goto k
W:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[25])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+1976))
	ad = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	a2 = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	ae = 56
	af = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	r = b + 20
	ag = b + 32
	ah = b + 36
	m.StepsLeft = c - 1
	a3 = Fn7000(m, l0, r, ag, b+ae, ah)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if a3 != 0 {
		goto ad
	}
h:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = bo
	al = bn
	goto X
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -515396075519
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	bf = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	ai = b + 32
	aj = b + 36
	m.StepsLeft = c - 1
	bg = Fn7000(m, l0, r, ai, b+56, aj)
	a = m.M
	c = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bg != 0 {
		goto af
	}
ag:
	goto h
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6 == 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	a7 = Fn1070(m, ah, l0, r, ag)
	a = m.M
	c = m.StepsLeft
	goto h
af:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bj == 0 {
		goto ac
	}
	m.StepsLeft = c - 1
	bk = Fn1070(m, aj, l0, r, ai)
	a = m.M
	c = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	B = bv
	ap = ao << 2
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(an-bw) <= 1048575 {
		goto e
	}
	aq = 4
	ar = ap - aq
	if ar != 0 {
		B = B + aq
		ap = ar
		goto ai
	}
	goto I
J:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+80))
	C = bx
	at = as << 2
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(an-by) <= 1048575 {
		goto e
	}
	au = 4
	av = at - au
	if av != 0 {
		C = C + au
		at = av
		goto aj
	}
	goto K
L:
	m.StepsLeft = c - 1
	bA = Fn1535(m, l, k+156)
	a = m.M
	c = m.StepsLeft
	if bA == 0 {
		goto ah
	}
	goto M
m:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[36]))))
	az = bH
	goto n
o:
	E = f + 16
	goto p
q:
	bR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+68))
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+172)))
	if bS != bU {
		goto c
	}
	goto r
ak:
	cx = m.G0
	i = cx - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8579281
	L = i + 32
	m.StepsLeft = c - 1
	Fn3720(m, L, 8452071, i+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	cy = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = c - 1
	Fn973(m, cy, 8631474, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	aB = 1
	if uint32(G) <= uint32(aB) {
		goto al
	}
	aC = G
am:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aC
	goto a
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	G = b0
	goto i
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	G = bZ + 1
	goto i
al:
	aC = aB
	goto am
v:
	m.StepsLeft = c - 1
	b3 = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if b3 == 0 {
		goto ak
	}
	goto w
x:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aD)
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+252))
	b8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b7)+2284)), base.Ui32(aD)))
	goto y
z:
	m.StepsLeft = c - 1
	Fn10874(m, H, aF)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = f + 24
	goto B
C:
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+68))
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs+172)))
	if cr != ct {
		goto d
	}
	goto D
E:
	aK = -515396075519
	goto F
}
func Fn6746(m *base.Module, l0 int32) {
	var V uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, W, ax, ay, X, az, aA, Y, aB, aC, Z, aD, aE, aa, aF int32
	var aG, ab, aH, aI, ac, aJ, aK, ad, aL, aM, ae, aN, o, b4, b5, u int32
	var af, b6, ag, ah, b7, aO, aP, b8, aQ, aR, aS, h, G, b9, ca, i int32
	var v, cb, d, cc, aT, cd, aU, H, aV, aW, aX, ce, ai, aY, cf, aj int32
	var cg, ch, w, ci, p, cj, ck, cl, x, cm, y, cn, aZ, co, z, cp int32
	var q, cq, cr, cs, a0, ct, a1, r, cu, ak, a2, s, a3, a4, a5, a6 int32
	var a7, a8, cv, al, t, a9, ba, bb, bc, cw, I, am, cx, cy, cz, cA int32
	var cB, bd, cC, cD, cE, be, cF, cG, cH, bf, bg, cI, cJ, bh, cK, bi int32
	var cL, cM, cN, cO, cP, cQ, cR, bj, cS, cT, J, cU, cV, cW, bk, cX int32
	var K, an, cY, cZ, bl, c0, L, ao, c1, c2, c3, N, ap, c4, c5, c int32
	var c6, A, c7, B, bm, bn, bo, c8, bp, c9, da, db, dc, C, D, bq int32
	var br, bs, dd, bt, de, df, dg, dh, E, F, bu, bv, bw, di, bx, dj int32
	var dk, dl, k, by, l, bz, n, bA, f, bB, bC, aq, bD, O, bE, bF int32
	var bG, dm, P, Q, bH, bI, bJ, dn, ar, g, bK, bL, as, bM, R, bN int32
	var bO, bP, do, S, T, bQ, bR, bS, dp, at, j, bT, bU, au, bV, U int32
	var dq, bW, bX, bY, dr, av, bZ, b0, b1, b2, b3 int32
	_, _, _ = b8, cP, cW
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1264))
	if o != 0 {
		goto r
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if h != 0 {
		goto t
	}
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+1304))
	if a0 != 0 {
		goto v
	}
w:
	ct = m.G1
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(ct+172))) = a1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1388))
	*(*int32)(unsafe.Add(a, uint32(l0)+1388)) = a1
	if r != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1368)) = 25514720
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	*(*int32)(unsafe.Add(a, uint32(l0)+1384)) = 0
	if t != 0 {
		goto z
	}
A:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1380)))
	if cw != 0 {
		goto e
	}
	I = l0 + 1372
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am == I {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
	*(*int32)(unsafe.Add(a, uint32(cx))) = am
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0)+1376)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+1372)) = I
e:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1352)))
	if cz == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
	*(*int32)(unsafe.Add(a, uint32(l0)+1336)) = cA - 1
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+1340))
	if 0 < cB {
		goto B
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1344)))
	if cE != 1 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+1348))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32, int32))(m, be, 10)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
	if cH <= 0 {
		goto a
	}
	bf = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1348))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.StepsLeft = b - 1
	m.T0[cJ].(func(*base.Module, int32, int32, int32))(m, bg, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	bh = bf + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
	if bh < cK {
		bf = bh
		goto C
	}
a:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+1348))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32, int32))(m, bi, 93)
	a = m.M
	b = m.StepsLeft
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1345)) = uint8(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	m.StepsLeft = b - 1
	cP = Fn965(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1332)))
	if cQ == 1 {
		goto D
	}
E:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = bj
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1352)))
	if cS == bj {
		goto f
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1352)) = uint8(cT)
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1288))
	*(*int32)(unsafe.Add(a, uint32(l0)+1288)) = 0
	if J != 0 {
		goto F
	}
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
	if bk != l0+1248 {
		goto H
	}
I:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1220)))
	if cX != 0 {
		goto g
	}
	K = l0 + 1212
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if an == K {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
	*(*int32)(unsafe.Add(a, uint32(cY))) = an
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = K
g:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	if bl != l0+1176 {
		goto J
	}
K:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1136)))
	if c0 != 0 {
		goto h
	}
	L = l0 + 1128
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if ao == L {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+1132))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ao
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+1132))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = L
h:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1112)))
	if c3 != 0 {
		goto i
	}
	N = l0 + 1104
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if ap == N {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+1108))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ap
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+1108))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = N
i:
	c = l0 + 1044
	c6 = m.G0
	A = c6 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c7 != 0 {
		goto j
	}
L:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dc != 0 {
		goto M
	}
N:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dh != 0 {
		goto O
	}
P:
	m.G0 = A + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = 0
	if k != 0 {
		goto Q
	}
R:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = 0
	if l != 0 {
		goto S
	}
T:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if n != 0 {
		goto U
	}
V:
	f = l0 + 744
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bC != 0 {
		goto W
	}
	P = bB
X:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	Q = l0 + 756
	if Q != P {
		goto Y
	}
	bH = P
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(f)+140))
	bJ = l0 + 896
	if bI != bJ {
		goto aa
	}
	ar = bH
ab:
	if ar != Q {
		goto ac
	}
ad:
	g = l0 + 464
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bL != 0 {
		goto ae
	}
	S = bK
af:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	T = l0 + 476
	if T != S {
		goto ag
	}
	bQ = S
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(g)+140))
	bS = l0 + 616
	if bR != bS {
		goto ai
	}
	at = bQ
aj:
	if at != T {
		goto ak
	}
al:
	j = l0 + 184
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bU != 0 {
		goto am
	}
	av = bT
an:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	bZ = l0 + 196
	if bZ != av {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	b1 = l0 + 336
	if b0 != b1 {
		goto aq
	}
ar:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if b2 != l0+336 {
		goto as
	}
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if b3 != l0+196 {
		goto au
	}
av:
	m.StepsLeft = b
	return
p:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw != 0 {
		goto aw
	}
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay != 0 {
		goto ay
	}
az:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA != 0 {
		goto aA
	}
aB:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aC != 0 {
		goto aC
	}
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE != 0 {
		goto aE
	}
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aG != 0 {
		goto aG
	}
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aI != 0 {
		goto aI
	}
aJ:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aK != 0 {
		goto aK
	}
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aM != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto q
aw:
	W = aw
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		W = ax
		goto aO
	}
	goto ax
ay:
	X = ay
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		X = az
		goto aP
	}
	goto az
aA:
	Y = aA
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		Y = aB
		goto aQ
	}
	goto aB
aC:
	Z = aC
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		Z = aD
		goto aR
	}
	goto aD
aE:
	aa = aE
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aa = aF
		goto aS
	}
	goto aF
aG:
	ab = aG
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		ab = aH
		goto aT
	}
	goto aH
aI:
	ac = aI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		ac = aJ
		goto aU
	}
	goto aJ
aK:
	ad = aK
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		ad = aL
		goto aV
	}
	goto aL
aM:
	ae = aM
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		ae = aN
		goto aW
	}
	goto aN
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b4 == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b5 == 0 {
		goto b
	}
	u = o + 12
aX:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(af), base.Ui32(af|-2147483648)))
	if af != b6 {
		goto aX
	}
	ag = o + 8
aY:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	b7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ag))), base.Ui32(ah), base.Ui32(ah+1)))
	if ah != b7 {
		goto aY
	}
	aO = 2147483647
	aP = 0
	b8 = base.AtomicNotify(m, ag, aP, aO)
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aQ&aO == aP {
		goto b
	}
	aR = aQ
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, u, 0, aR)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if aS&2147483647 != 0 {
		aR = aS
		goto aZ
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if G != 0 {
		goto a0
	}
a1:
	i = h + 12
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		p = v
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if cb&1 != 0 {
		p = v
		goto c
	}
	d = v
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aT
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aU != 0 {
		goto a3
	}
a4:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cf != 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == d {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aj
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ch
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		p = w
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ci&1 == 0 {
		d = w
		goto a2
	}
	p = w
c:
	if i == p {
		goto l
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cj&1 != 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ck))) = p
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = i
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		q = x
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if cm&1 != 0 {
		q = x
		goto d
	}
	y = x
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aZ
	co = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = co
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		q = z
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if cp&1 == 0 {
		y = z
		goto a5
	}
	q = z
d:
	if q == h {
		goto m
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cq&1 != 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(cr))) = q
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cs
m:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto u
a0:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1044)))
	if b9 == 1 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto a1
a6:
	ca = *(*int32)(unsafe.Add(a, uint32(G)+1024))
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto a7
a3:
	H = d + 16
	aV = aU
	aW = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	if aX != 0 {
		goto a9
	}
	ai = aV
ba:
	aY = aW + 1
	if uint32(aY) < uint32(ai) {
		H = H + 4
		aV = ai
		aW = aY
		goto a8
	}
	goto a4
a9:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = ce
	goto ba
v:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+416)))
	if cu == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+404))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+408))
	if a2 != 0 {
		goto bb
	}
	al = ak
bc:
	if al == 32 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto y
bb:
	s = ak
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = s + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	if a4 != 0 {
		goto be
	}
bf:
	a5 = s + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	if a6 != 0 {
		goto bg
	}
bh:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if a7 != 0 {
		goto bi
	}
bj:
	a8 = s + 32
	if uint32(a8) < uint32(ak+a2<<5) {
		s = a8
		goto bd
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)+404))
	al = cv
	goto bc
be:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto bj
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if a9 != 56 {
		goto bk
	}
bl:
	ba = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if ba != 56 {
		goto bm
	}
bn:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bb != 56 {
		goto bo
	}
bp:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bc != 56 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto A
bk:
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto br
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1348))
	cC = *(*int32)(unsafe.Add(a, uint32(bd)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	m.StepsLeft = b - 1
	m.T0[cD].(func(*base.Module, int32, int32))(m, bd, 32)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	m.StepsLeft = b - 1
	Fn964(m, cR)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto K
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bo != 0 {
		goto bs
	}
	bp = bn
bt:
	if bp == 0 {
		goto bu
	}
bv:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	da = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c9 + (B - da)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, B)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if db != 0 {
		goto j
	}
	goto L
bs:
	m.StepsLeft = b - 1
	Fn2133(m, bo)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = c8
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto bv
M:
	C = l0 + 1052
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if bs != 0 {
		goto bx
	}
	bt = br
by:
	if bt == 0 {
		goto bz
	}
bA:
	de = *(*int32)(unsafe.Add(a, uint32(c)+36))
	df = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = de + (D - df)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, D)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dg != 0 {
		goto bw
	}
	goto N
bx:
	m.StepsLeft = b - 1
	Fn2133(m, bs)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = dd
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto bA
O:
	E = l0 + 1060
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bw != 0 {
		goto bC
	}
	bx = bv
bD:
	if bx == 0 {
		goto bE
	}
bF:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dj + (F - dk)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, F)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dl != 0 {
		goto bB
	}
	goto P
bC:
	m.StepsLeft = b - 1
	Fn2133(m, bw)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	bx = di
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto bF
Q:
	if k != 0 {
		goto bG
	}
bH:
	goto R
bG:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if by != 0 {
		goto bI
	}
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2133(m, by)
	a = m.M
	b = m.StepsLeft
	goto bJ
S:
	if l != 0 {
		goto bK
	}
bL:
	goto T
bK:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 16
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if bz != 0 {
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2133(m, bz)
	a = m.M
	b = m.StepsLeft
	goto bN
U:
	if n != 0 {
		goto bO
	}
bP:
	goto V
bO:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 16
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if bA != 0 {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2133(m, bA)
	a = m.M
	b = m.StepsLeft
	goto bR
W:
	aq = bB
	bD = bC << 2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(aq)))
	if O != 0 {
		goto bT
	}
bU:
	bF = 4
	bG = bD - bF
	if bG != 0 {
		aq = aq + bF
		bD = bG
		goto bS
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	P = dm
	goto X
bT:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if bE != O+12 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto bW
Y:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	bH = Q
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = bJ
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = dn
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	as = bK
	bM = bL << 2
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(as)))
	if R != 0 {
		goto bY
	}
bZ:
	bO = 4
	bP = bM - bO
	if bP != 0 {
		as = as + bO
		bM = bP
		goto bX
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	S = do
	goto af
bY:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if bN != R+12 {
		goto b0
	}
b1:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto b1
ag:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	bQ = T
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = bS
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	at = dp
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	au = bT
	bV = bU << 2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(au)))
	if U != 0 {
		goto b3
	}
b4:
	bX = 4
	bY = bV - bX
	if bY != 0 {
		au = au + bX
		bV = bY
		goto b2
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	av = dr
	goto an
b3:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+392)))
	if dq == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bW == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto b4
ao:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = b1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto av
}
func Fn6855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, d, ai, x, n, aj, bp, ak, al, bq, y, q, e, am, br, bs int32
	var bt, G, bu, an, o, ao, bv, bw, H, ap, bx, aq, r, by, bz, ar int32
	var bA, bB, bC, bD, l, as, z, bE, bF, at, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, s, au, av, aw, I, bP, ax, bQ, t, bR, bS, A, bT int32
	var i, c, bU, ay, bV, az, g, bW, bX, aA, aB, bY, u, aC, aD, aE int32
	var J, aF, bZ, b0, aG, aH, b1, K, aI, B, aJ, aK, L, N, aL, aM int32
	var b2, aN, aO, aP, aQ, aR, O, aS, P, Q, aT, aU, aV, aW, b3, aX int32
	var aY, aZ, R, a0, v, w, S, a1, b4, b5, T, a2, b6, b7, b8, U int32
	var V, a3, b9, W, ca, X, a4, Y, cb, Z, a5, a6, cc, cd, ce, cf int32
	var cg, ch, ci, cj, aa, ck, f, cl, cm, cn, co, cp, cq, cr, cs, a7 int32
	var ct, a8, a9, ba, bb, bc, bd, j, k, C, ab, cu, cv, cw, be, cx int32
	var cy, cz, cA, bf, cB, ac, cC, cD, cE, D, ad, cF, ae, bg, cG, E int32
	var af, cH, bh, bi, h, bj, cI, cJ, cK, cL, cM, cN, cO, F, p int32
	var bk, ag, cP, ah, bl, bm, cQ, bn int64
	bo = m.G0
	d = bo - 32
	m.G0 = d
	if l2 == 0 {
		goto C
	}
	ai = 1
	x = int32(uint32(l1) >> (uint(ai) % 32))
	bk = base.I64_extend_i32_u(x)
	n = l2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(bp)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if al == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if bq == 0 {
		goto l
	}
	p = 0
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return p
C:
	p = 1
	goto e
E:
	p = af
	goto e
l:
	y = aj
	q = ak
	e = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1&ai != 0 {
		goto F
	}
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		A = y
		goto i
	}
	if l1&6 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an&64 != 0 {
		goto G
	}
	o = bu
H:
	ao = an & 1024
	if ao != 0 {
		goto I
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	H = bw
J:
	if uint32((H-48)&65535) < 10 {
		goto n
	}
	ap = H & 65535
	switch ap - 73 {
	case 0, 5:
		goto n
	case 1, 2, 3, 4:
		goto f
	default:
	}
	if ap != 45 {
		goto f
	}
n:
	if ao != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o + G<<1
	m.StepsLeft = b - 1
	Fn6193(m, d, d+16)
	a = m.M
	b = m.StepsLeft
L:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bx == 0 {
		goto f
	}
	cP = *(*int64)(unsafe.Add(a, uint32(d)))
	ah = cP
M:
	aq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if aq != 0 {
		t = aq
		goto g
	}
	r = 0
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by-16))))
	if bz&8 != 0 {
		l = r
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if bl&-4294967296 == -515396075520 {
		l = r
		goto b
	}
	ar = base.I32_wrap_i64(bl)
	if ar == 0 {
		l = r
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(ar+40)))
	if base.B2i32(bm&8 == 0) == 0 {
		goto N
	}
	if bm&16 == 0 {
		l = r
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bA != 0 {
		l = r
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if bB != 0 {
		l = r
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if bC != 0 {
		l = 1
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	l = base.B2i32(bD != 0)
b:
	as = l
O:
	if as != 0 {
		goto P
	}
	z = 0
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE-16))))
	if bF&8 == z {
		t = z
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI != 25489056 {
		t = z
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if bJ == 0 {
		t = z
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)+8))))
	bM = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto Q
	}
	au = 25494368
	if uint32(s) < uint32(au) {
		goto R
	}
	av = au
S:
	if uint32(s) < 25494080 {
		goto T
	}
	aw = av
U:
	I = base.I32_div_s(s-aw, int32(24))
	if base.B2i32(14 < uint32(I))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(I)%32))&1 == 0) != 0 {
		goto V
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[34])))
	ax = bP
W:
	bQ = base.I32_div_u_s(bL-bM, ax)
	t = bQ
g:
	if uint64(ah) < uint64(base.I64_extend_i32_u(t)) {
		goto X
	}
P:
	bR = 512
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bR)
	E = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	af = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if cH != 0 {
		p = af
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	if base.B2i32(base.B2i32(h == 25511560)|base.B2i32(h == 25511672)|(base.B2i32(h == 25511648)|base.B2i32(h == 25511608))|(base.B2i32(h == 25511536)|base.B2i32(h == 25511512)|(base.B2i32(h == 25511488)|base.B2i32(h == 25511584))) == bj)&base.B2i32(h != 25511464) == bj {
		goto Y
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if cJ&48 != 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cK != 25500332 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n+24)))
	F = cL
p:
	if F != 0 {
		n = F
		goto D
	}
	goto E
Z:
	p = 0
	goto e
c:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	bf = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if bf == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if cB == 0 {
		goto q
	}
	p = 0
	goto e
k:
	E = e
	goto j
r:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cu&8 != 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C+ab<<2)+44))
	be = cw
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = be
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cx)
	goto k
a:
	C = j
	ab = k
	goto r
s:
	j = bd
	k = 1
	goto a
t:
	j = bc
	k = 2
	goto a
u:
	j = bb
	k = 3
	goto a
v:
	j = ba
	k = 4
	goto a
w:
	j = a9
	k = 5
	goto a
x:
	j = a8
	k = 6
	goto a
ac:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(ah)
	ct = 4
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(ct)
	goto k
i:
	bT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = bT & 15
	if i == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bU&64 != 0 {
		goto ad
	}
ae:
	a6 = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cc == l1 {
		j = c
		k = a6
		goto a
	}
	if i == 1 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd == l1 {
		bd = c
		goto s
	}
	if uint32(i) < 3 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ce == l1 {
		bc = c
		goto t
	}
	if i == 3 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cf == l1 {
		bb = c
		goto u
	}
	if uint32(i) < 5 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cg == l1 {
		ba = c
		goto v
	}
	if i == 5 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ch == l1 {
		a9 = c
		goto w
	}
	if uint32(i) < 7 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ci == l1 {
		a8 = c
		goto x
	}
	if i == 7 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cj == l1 {
		a7 = c
		goto af
	}
d:
	aa = c
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ck&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cl == l1 {
		j = f
		k = a6
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cm == l1 {
		bd = f
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cn == l1 {
		bc = f
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if co == l1 {
		bb = f
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cp == l1 {
		ba = f
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cq == l1 {
		a9 = f
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cr == l1 {
		a8 = f
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cs != l1 {
		aa = f
		goto ag
	}
	a7 = f
af:
	j = a7
	k = 7
	goto a
f:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	A = bS
	goto i
F:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(am-12)))
	if uint32(br) <= uint32(x) {
		goto ah
	}
	ag = *(*int64)(unsafe.Add(a, uint32(am+x<<3)))
	bs = base.B2i32(ag&-4294967296 == -506806140928)
	if bs&base.B2i32(base.I32_wrap_i64(ag) != 1) != 0 {
		goto ac
	}
	if ag&-4294967296 != -506806140928 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = x
		bt = 3
		*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(bt)
		goto k
	}
ah:
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		A = y
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	ah = bk
	goto M
G:
	o = l1 + 8
	goto H
I:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = bv
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G + o
	m.StepsLeft = b - 1
	Fn6195(m, d, d+24)
	a = m.M
	b = m.StepsLeft
	goto L
N:
	as = 1
	goto O
V:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ax = 1
	goto W
R:
	av = 25494080
	goto S
T:
	aw = 25493792
	goto U
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ay == 0 {
		goto ai
	}
	g = ay
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 != bW {
		goto ak
	}
	aA = g
al:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB != 0 {
		U = aB
		goto y
	}
	goto c
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= b9 {
		goto am
	}
an:
	goto ae
ai:
	m.StepsLeft = b - 1
	bV = Fn5470(m, c, l0)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if az == 0 {
		goto z
	}
	g = az
	goto aj
y:
	V = U & -8
	if V == 0 {
		goto c
	}
	a3 = U & 7
	if base.B2i32(c == V)&base.B2i32(uint32(i) <= uint32(a3)) != 0 {
		goto c
	}
	C = V
	ab = a3
	goto r
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bY == 0 {
		goto ap
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aD = 32 - aC
	if u != 0 {
		goto aq
	}
	aE = 0
ar:
	J = u + aE<<2
	aF = l1 & 7
	if aF != 0 {
		goto as
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = 192
	if b0&aG == aG {
		goto at
	}
	aH = 20
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+aH)))
	K = b1
A:
	aI = K * -1640531527
	if uint32(aI) <= 1 {
		goto av
	}
	B = aI & -2
aw:
	aJ = int32(uint32(B) >> (uint(aC) % 32))
	aK = aJ << 2
	L = J + aK
	N = aK + u
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if aL == 0 {
		v = L
		w = N
		goto h
	}
	if B == aL&-2 {
		goto ax
	}
ay:
	aN = -1
	aO = int32(int64(aN<<(uint(aD)%32)) ^ int64(aN))
	aP = aO & (aJ + 1)
	aQ = aP << 2
	aR = J + aQ
	O = aQ + u
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if aS == 0 {
		v = aR
		w = O
		goto h
	}
	P = 2
	Q = aR
	aT = aS
	aU = O
	aV = aP
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == aT&-2 {
		goto aA
	}
aB:
	aX = (P + aV) & aO
	aY = aX << 2
	aZ = J + aY
	R = aY + u
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a0 != 0 {
		P = P + 1
		Q = aZ
		aT = a0
		aU = R
		aV = aX
		goto az
	}
	v = aZ
	w = R
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v
aC:
	cQ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cQ
	bn = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	S = 0
	a1 = base.I32_wrap_i64(bn)
	if a1 == S {
		T = S
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bn)>>32)))))
	if uint32(b4) < 2 {
		T = S
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	T = b5
B:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(b7) < 2 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	U = b8
	goto y
ak:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bX != l1 {
		goto ao
	}
	aA = g + 8
	goto al
ap:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto aC
aq:
	aE = int32(1) << (uint(aD) % 32)
	goto ar
as:
	if aF != 4 {
		K = l1 * -1640531527
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1^4)+8))
	K = bZ
	goto A
at:
	aH = 28
	goto au
av:
	B = -2
	goto aw
ax:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM&-8+aM&7<<2)+4))
	if b2 == l1 {
		v = L
		w = N
		goto h
	}
	goto ay
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aW&-8+aW&7<<2)+4))
	if b3 == l1 {
		v = Q
		w = aU
		goto h
	}
	goto aB
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	W = l0 + 1104
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if W == ca {
		goto aD
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Y = l0 + 1128
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Y == cb {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto an
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = X + 3936
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a4
	*(*int32)(unsafe.Add(a, uint32(a4))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+3940)) = W
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Z + 3816
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+3820)) = Y
	goto aG
aa:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(C+ab<<1)+36)))
	be = cv
	goto ab
q:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(ac)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	if cC != 0 {
		E = ac
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	D = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if D == 0 {
		E = ac
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(cF)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bg == 0 {
		y = ad
		q = ae
		e = D
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cG == 0 {
		y = ad
		q = ae
		e = D
		goto m
	}
	goto Z
Y:
	cI = *(*int32)(unsafe.Add(a, uint32(n+16)))
	F = cI
	goto p
o:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if cM&2 != 0 {
		p = af
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	F = cO
	goto p
}
func Fn6910(m *base.Module, l0 int32, l1 int32) int32 {
	var cf uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cg, d, aK, e, ch, ci, c, aL, aM, aN, cj, aO, f, j, O int32
	var s, aP, aQ, aR, A, aS, aT, P, ck, t, cl, cm, aU, aV, Q, u int32
	var cn, co, aW, aX, cp, R, S, T, aY, aZ, a0, U, a1, V, a2, a3 int32
	var W, a4, X, Y, a5, a6, cq, Z, k, aa, a7, B, a8, a9, ab, cr int32
	var v, cs, ct, ba, bb, ac, w, cu, cv, bc, bd, cw, ad, ae, af, be int32
	var bf, bg, ag, bh, ah, bi, cx, bj, bk, cy, cz, bl, cA, cB, bm, cC int32
	var cD, cE, cF, ai, cG, cH, bn, cI, C, aj, ak, cJ, al, h, bo, x int32
	var bp, cK, cL, cM, cN, l, cO, cP, i, bq, cQ, cR, cS, cT, D, am int32
	var br, n, o, y, z, an, cU, cV, bs, bt, bu, bv, bw, E, bx, by int32
	var bz, ao, bA, bB, bC, ap, bD, aq, ar, bE, cW, bF, cX, cY, bG, bH int32
	var cZ, c0, bI, bJ, as, bK, bL, c1, bM, bN, bO, bP, bQ, F, bR, bS int32
	var bT, at, bU, bV, bW, au, bX, av, aw, bY, c2, bZ, p, q, r, ax int32
	var c3, c4, c5, g, c6, ay, G, b0, c7, b1, b2, H, c8, b3, b4, b5 int32
	var b6, az, aA, aB, c9, aC, da, aD, I, db, aE, aF, b7, dc, dd, de int32
	var df, b8, J, dg, b9, ca, dh, di, cb, dj, dk, cc, dl, dm, dn, do int32
	var aG, dp, dq, cd, dr int32
	var ce, ds, dt, du, aH, aI, dv, dw, K, L, dx, N int64
	_, _, _, _, _, _, _, _, _ = ch, cG, cI, cP, c4, c6, db, dp, dr
	aJ = 0
	cg = m.G0
	d = cg - 16
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aK == aJ {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto r
	}
	c = aK
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL == 1 {
		goto t
	}
u:
	aN = -2
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = cj * -1640531527
	if uint32(aO) <= 1 {
		goto v
	}
	f = aO & aN
w:
	j = c + 8
	O = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s == O {
		goto x
	}
	ce = *(*int64)(unsafe.Add(a, uint32(j)))
	aP = base.I32_wrap_i64(ce) & 255
	aQ = int32(uint32(f) >> (uint(aP) % 32))
	aR = 2
	A = s + aQ<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	aS = 32 - aP
	aT = A + int32(1)<<(uint(aS)%32)<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P == 0 {
		goto y
	}
	if P&-2 != f {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t+32))))
	aU = int32(uint32(cm)>>4) & 3
	if aU != 0 {
		goto z
	}
	aV = t
A:
	Q = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(u+32))))
	aW = int32(uint32(co)>>4) & 3
	if aW != 0 {
		goto B
	}
	aX = u
C:
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if Q != cp {
		goto d
	}
	R = 0
	if Q == R {
		V = R
		goto l
	}
	S = t
	T = u
	aY = Q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aZ == a0 {
		goto E
	}
	V = aZ - a0
l:
	if V != 0 {
		goto d
	}
	dt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = s
	N = dt
m:
	aj = base.I32_wrap_i64(int64(uint64(N) >> 32))
	ak = base.I32_wrap_i64(N)
	if ak == 0 {
		y = aj
		z = O
		an = C
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cJ) < 2 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto G
	}
	l = 1
	cO = 0
	cP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(al))), base.Ui32(l)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	if i == cO {
		g = l
		goto a
	}
	bq = 1
	cQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(bq)))
	if cQ&2147483647 != bq {
		g = l
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cR == 0 {
		n = i
		o = l
		goto b
	}
	cS = 0
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if cT < cS {
		n = i
		o = l
		goto b
	}
	D = i
	am = l
H:
	br = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if br == 0 {
		n = D
		o = am
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	n = D
	o = am
b:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	g = o
a:
	if aL != 0 {
		goto I
	}
J:
	if e == 0 {
		J = g
		goto f
	}
	b7 = 1
	dc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(b7)))
	if dc&2147483647 != b7 {
		J = g
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dd == 0 {
		goto g
	}
	de = 0
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if df < de {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	J = g
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
K:
	dg = m.G1
	b9 = 40
	*(*int32)(unsafe.Add(a, uint32(dg+b9))) = aF
	ca = 8530192
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh+b9)))
	m.StepsLeft = b - 1
	cb = Fn927(m, di)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	if dj < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	dk = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cc = dk
M:
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	dm = *(*int32)(unsafe.Add(a, _consts[3]))
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if dn == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	do = Fn1018(m, ca)
	a = m.M
	b = m.StepsLeft
	aG = 25925896
	m.StepsLeft = b - 1
	dp = Fn985(m, ca, do, 1, aG)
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
N:
	m.StepsLeft = b - 1
	dq = Fn1018(m, cb)
	a = m.M
	b = m.StepsLeft
	cd = 25925896
	m.StepsLeft = b - 1
	dr = Fn985(m, cb, dq, 1, cd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dm
	*(*int32)(unsafe.Add(a, _consts[2])) = dl
	if base.B2i32(cc == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = 1
	goto f
r:
	ch = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1))))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c = ci
	goto s
e:
	if f == 0 {
		goto h
	}
	if z == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if cX == 1 {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bI = 32 - c0
	bJ = int32(1) << (uint(bI) % 32)
	if an != 0 {
		goto S
	}
	as = 0
T:
	if uint32(bH+cZ) < uint32(int32(uint32(as*3)>>2)) {
		p = y
		q = z
		r = f
		goto c
	}
	bK = 2
	if uint32(bH) < uint32(int32(uint32(as)>>(uint(bK)%32))) {
		goto U
	}
	bL = bJ
V:
	m.StepsLeft = b - 1
	c1 = Fn1135(m, j, bL)
	a = m.M
	b = m.StepsLeft
	if c1 == 2 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bN = 32 - bM
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = int32(uint32(f) >> (uint(bM) % 32))
	bQ = 2
	F = bO + bP<<(uint(bQ)%32)
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bR) < uint32(bQ) {
		goto W
	}
	bT = -1
	at = 1
	bU = F
	bV = bP
	bW = bR
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW | au
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = int32(int64(bT<<(uint(bN)%32))^int64(bT)) & (at + bV)
	aw = bX + av<<2
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(au) < uint32(bY) {
		at = at + au
		bU = aw
		bV = av
		bW = bY
		goto X
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bZ = 2
	p = aw
	q = bX + int32(1)<<(uint(32-c2)%32)<<(uint(bZ)%32) + av<<(uint(bZ)%32)
	r = f
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	ax = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c3 + ax
	c4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(ax)))
	g = ax
	goto a
Y:
	cx = m.G1
	bj = 40
	*(*int32)(unsafe.Add(a, uint32(cx+bj))) = aM
	bk = 8530256
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy+bj)))
	m.StepsLeft = b - 1
	bl = Fn927(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	if cA < 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	cB = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bm = cB
aa:
	cC = *(*int32)(unsafe.Add(a, _consts[2]))
	cD = *(*int32)(unsafe.Add(a, _consts[3]))
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if cE == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cF = Fn1018(m, bk)
	a = m.M
	b = m.StepsLeft
	ai = 25925896
	m.StepsLeft = b - 1
	cG = Fn985(m, bk, cF, 1, ai)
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
ab:
	m.StepsLeft = b - 1
	cH = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	bn = 25925896
	m.StepsLeft = b - 1
	cI = Fn985(m, bl, cH, 1, bn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cD
	*(*int32)(unsafe.Add(a, _consts[2])) = cC
	if base.B2i32(bm == 0) == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	aM = Fn1044(m, 25954216)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto Y
	}
	goto u
v:
	f = aN
	goto w
x:
	y = aJ
	z = O
	an = 0
	goto e
y:
	ds = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = s
	N = ds
	goto m
d:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a2)
	a3 = -1
	du = *(*int64)(unsafe.Add(a, uint32(d)))
	W = 1
	a4 = A
	X = P
	Y = s
	a5 = a2
	a6 = aQ
	aH = ce
	aI = du
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 != 0 {
		Z = d
		k = Y
		K = aH
		L = aI
		aa = 1
		goto n
	}
	if X == 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = X | 1
	dw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = d + 8
	k = cq
	K = dw
	L = aI
	aa = 0
n:
	a7 = (W + a6) & int32(int64(a3<<(uint(aS)%32))^int64(a3))
	B = k + a7<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	if k != 0 {
		goto ag
	}
	a8 = 0
ah:
	a9 = B + a8<<2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		goto ai
	}
	bi = Z
aj:
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	dx = *(*int64)(unsafe.Add(a, uint32(bi)))
	C = k
	N = dx
	goto m
z:
	aV = cl + t - aU<<2
	goto A
B:
	aX = cn + u - aW<<2
	goto C
E:
	U = 1
	a1 = aY - U
	if a1 != 0 {
		S = S + U
		T = T + U
		aY = a1
		goto D
	}
	V = R
	goto l
af:
	dv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Z = d
	k = Y
	K = aH
	L = dv
	aa = 1
	goto n
ag:
	a8 = int32(1) << (uint(32-base.I32_wrap_i64(K)&255) % 32)
	goto ah
i:
	W = W + 1
	a4 = B
	X = ab
	Y = k
	a5 = aa
	a6 = a7
	aH = K
	aI = L
	goto ae
ai:
	if ab&-2 != f {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a9)))
	v = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(v+32))))
	ba = int32(uint32(ct)>>4) & 3
	if ba != 0 {
		goto ak
	}
	bb = v
al:
	ac = *(*int32)(unsafe.Add(a, uint32(bb)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	bc = int32(uint32(cv)>>4) & 3
	if bc != 0 {
		goto am
	}
	bd = w
an:
	cw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ac != cw {
		goto i
	}
	ad = 0
	if ac == ad {
		ah = ad
		goto o
	}
	ae = v
	af = w
	be = ac
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bf == bg {
		goto ap
	}
	ah = bf - bg
o:
	if ah != 0 {
		goto i
	}
	bi = d + 8
	goto aj
ak:
	bb = cs + v - ba<<2
	goto al
am:
	bd = cu + w - bc<<2
	goto an
ap:
	ag = 1
	bh = be - ag
	if bh != 0 {
		ae = ae + ag
		af = af + ag
		be = bh
		goto ao
	}
	ah = ad
	goto o
Z:
	bm = 0
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ad
F:
	y = aj
	z = ak
	an = C
	goto e
G:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo
	x = 1
	if h == bo {
		g = x
		goto a
	}
	bp = 1
	cK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(bp)))
	if cK&2147483647 != bp {
		g = x
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cL == 0 {
		n = h
		o = x
		goto b
	}
	cM = 0
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if cM <= cN {
		D = h
		am = x
		goto H
	}
	n = h
	o = x
	goto b
h:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(c5)
	g = 0
	goto a
Q:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	cV = Fn1135(m, j, int32(1)<<(uint(32-cU)%32))
	a = m.M
	b = m.StepsLeft
	if cV == 2 {
		goto h
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bt = 32 - bs
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = int32(uint32(f) >> (uint(bs) % 32))
	bw = 2
	E = bu + bv<<(uint(bw)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bx) < uint32(bw) {
		goto aq
	}
	bz = -1
	ao = 1
	bA = E
	bB = bv
	bC = bx
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC | ap
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = int32(int64(bz<<(uint(bt)%32))^int64(bz)) & (ao + bB)
	ar = bD + aq<<2
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(ap) < uint32(bE) {
		ao = ao + ap
		bA = ar
		bB = aq
		bC = bE
		goto ar
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bF = 2
	p = ar
	q = bD + int32(1)<<(uint(32-cW)%32)<<(uint(bF)%32) + aq<<(uint(bF)%32)
	r = f
	goto c
aq:
	if bu != 0 {
		goto as
	}
	by = 0
at:
	p = E
	q = E + by<<2
	r = f
	goto c
as:
	by = int32(1) << (uint(bt) % 32)
	goto at
R:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cY - bG
	p = y
	q = z
	r = f | bG
	goto c
S:
	as = bJ
	goto T
U:
	bL = bK << (uint(bI) % 32)
	goto V
W:
	if bO != 0 {
		goto au
	}
	bS = 0
av:
	p = F
	q = F + bS<<2
	r = f
	goto c
au:
	bS = int32(1) << (uint(bN) % 32)
	goto av
I:
	c6 = 25954216
	ay = 0
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	b0 = G & 128
	c7 = *(*int32)(unsafe.Add(a, _consts[38]))
	b1 = G & 15
	if b1 == ay {
		aA = ay
		aB = ay
		goto j
	}
	b2 = m.G1
	H = b2 + 52
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b3 = *(*int32)(unsafe.Add(a, _consts[39]))
	if c8 != b3&1073741823 {
		aE = 63
		goto k
	}
	if G&3 != 1 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b4 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = b4 - 1
	aF = 0
aw:
	if aF != 0 {
		goto K
	}
	goto J
k:
	aF = aE
	goto aw
j:
	c9 = 25954220
ax:
	cf++
	if cf&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, _consts[39]))
	da = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[39])), base.Ui32(aC), base.Ui32(aA)))
	if aC != da {
		goto ax
	}
	aD = 0
	if base.B2i32(b1 == aD)|base.B2i32(b0 == aD) == aD {
		goto ay
	}
az:
	I = 0
	if base.B2i32(c7 == I)&base.B2i32(I <= aC) != 0 {
		aE = I
		goto k
	}
	db = base.AtomicNotify(m, c9, int32(0), int32(1))
	aE = I
	goto k
p:
	if b0 != 0 {
		goto aA
	}
aB:
	b5 = b3 << 1 & (G << 29) >> 31 & 2147483647
	b6 = *(*int32)(unsafe.Add(a, _consts[41]))
	az = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b6))) = az
	if az == b2+124 {
		aA = b5
		aB = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(az-4))) = b6
	aA = b5
	aB = H
	goto j
aA:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = 25954232
	goto aB
ay:
	*(*int32)(unsafe.Add(a, uint32(aB)+80)) = 0
	goto az
L:
	cc = 0
	goto M
O:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn7107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bm, c, bn, bo, bp, bq, br, bs, Y, bt, Z, D, aa, ab, ac int32
	var r, bu, ad, ae, bv, i, bw, h, e, af, E, ag, ah, ai, F, aj int32
	var ak, al, G, am, an, ao, H, ap, aq, I, j, bx, by, ar, J, as int32
	var bz, K, at, au, av, t, u, v, w, aw, x, bA, bB, L, f, g int32
	var bC, ax, N, ay, az, aA, aB, O, aC, aD, aE, P, aF, aG, aH, Q int32
	var aI, aJ, R, k, bD, bE, aK, aL, bF, aM, S, aN, aO, aP, y, z int32
	var A, B, l, C, aQ, aR, aS, aT, bG, aU, T, aV, aW, aX, aY, aZ int32
	var bH, a0, bI, bJ, bK, bL, bM, a1, bN, n, U, bO, bP, bQ, a2, a3 int32
	var a4, s, a5, a6, bR, a7, V, a8, a9, ba, bS, bb, bc, bT, o, bU int32
	var bV, bW, bd, be, bX, bf, W, bg, bh, bi, p, d, bj, bk, bY, q int32
	var bZ, bl int32
	X = 0
	bm = m.G0
	c = bm - 112
	m.G0 = c
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+324)))
	if bn == X {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == e {
		j = h
		goto c
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	E = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	ag = af & 255
	if 0 <= af {
		goto n
	}
	if h == E {
		j = h
		goto c
	}
	ah = ag & 127
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	F = e + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	aj = ai & 255
	if 0 <= ai {
		goto o
	}
	if h == F {
		j = h
		goto c
	}
	ak = aj<<7&16256 | ah
	al = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	G = e + 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	am = al & 255
	if 0 <= al {
		goto p
	}
	if h == G {
		j = h
		goto c
	}
	an = am<<14&2080768 | ak
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	H = e + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	ap = ao & 255
	if 0 <= ao {
		goto q
	}
	if h == H {
		j = h
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	I = e + 5
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	if uint32(aq) <= 15 {
		goto r
	}
	j = I
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8410949
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by + j - bx
	ar = 0
	J = 16
	as = c + J
	bz = m.G0
	K = bz - J
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = as
	m.StepsLeft = b - 1
	at = Fn5133(m, 8452102, as)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + J
	if at == 0 {
		d = ar
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	if av != 0 {
		p = av
		goto b
	}
	d = ar
a:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	*(*int32)(unsafe.Add(a, uint32(bl)+80)) = 0
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = bj + 24
	bY = m.G0
	q = bY - 1888
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+1864)) = bk
	m.StepsLeft = b - 1
	Fn2613(m, q+1868, bk)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ+164))) = q + 1856
	*(*int64)(unsafe.Add(a, uint32(q)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = 0
	goto a
b:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto g
m:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bo != bp {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+3980))
	if r == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if ad != 0 {
		goto u
	}
	ae = r + 24
	bv = m.G0
	i = bv - 1888
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+1864)) = ae
	m.StepsLeft = b - 1
	Fn2613(m, i+1868, ae)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(bw+164))) = i + 1856
	*(*int64)(unsafe.Add(a, uint32(i)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8472000
	*(*int32)(unsafe.Add(a, uint32(c))) = br + bs - bq
	Y = 0
	bt = m.G0
	Z = 16
	D = bt - Z
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	m.StepsLeft = b - 1
	aa = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + Z
	if aa == 0 {
		d = Y
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if ac != 0 {
		p = ac
		goto b
	}
	d = Y
	goto a
t:
	d = 1
	goto a
v:
	bl = r
	goto h
u:
	if ad != 1 {
		goto v
	}
	bj = r
	goto i
j:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == bA-bB {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8411062
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bW + aw - bV
	bd = 0
	be = c + 96
	bX = m.G0
	bf = 16
	W = bX - bf
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	m.StepsLeft = b - 1
	bg = Fn5133(m, 8452102, be)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + bf
	if bg == 0 {
		d = bd
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if bi == 0 {
		d = bd
		goto a
	}
	p = bi
	goto b
e:
	aw = w
	x = int32(int64(v<<(uint(t)%32)) | int64(u))
	goto j
r:
	aw = I
	x = ap<<21&266338304 | aq<<28 | an
	goto j
n:
	t = 0
	u = X
	v = ag
	w = E
	goto e
o:
	t = 7
	u = ah
	v = aj
	w = F
	goto e
p:
	t = 14
	u = ak
	v = am
	w = G
	goto e
q:
	t = 21
	u = an
	v = ap
	w = H
	goto e
w:
	if x != 0 {
		goto x
	}
y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+324)))
	if bI == 0 {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bJ != bK+bL-bM {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+3980))
	if s != 0 {
		goto B
	}
	d = 1
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if bb != 0 {
		goto C
	}
	bc = s + 24
	bT = m.G0
	o = bT - 1888
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+1864)) = bc
	m.StepsLeft = b - 1
	Fn2613(m, o+1868, bc)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU+164))) = o + 1856
	*(*int64)(unsafe.Add(a, uint32(o)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8496294
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aY
	a5 = 0
	a6 = c + 80
	bR = m.G0
	a7 = 16
	V = bR - a7
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a6
	m.StepsLeft = b - 1
	a8 = Fn5133(m, 8452102, a6)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + a7
	if a8 == 0 {
		d = a5
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	if ba != 0 {
		p = ba
		goto b
	}
	d = a5
	goto a
x:
	L = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == g {
		k = f
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	N = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	ay = ax & 255
	az = 0
	if az <= ax {
		goto F
	}
	if N == f {
		k = f
		goto d
	}
	aA = ay & 127
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	O = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	aC = aB & 255
	if 0 <= aB {
		goto G
	}
	if O == f {
		k = f
		goto d
	}
	aD = aC<<7&16256 | aA
	aE = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	P = g + 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	aF = aE & 255
	if 0 <= aE {
		goto H
	}
	if P == f {
		k = f
		goto d
	}
	aG = aF<<14&2080768 | aD
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	Q = g + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	aI = aH & 255
	if 0 <= aH {
		goto I
	}
	if Q == f {
		k = f
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	R = g + 5
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	if uint32(aJ) <= 15 {
		goto J
	}
	k = R
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8444766
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bE + k - bD
	aK = 0
	aL = c + 48
	bF = m.G0
	aM = 16
	S = bF - aM
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aL
	m.StepsLeft = b - 1
	aN = Fn5133(m, 8452102, aL)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + aM
	if aN == 0 {
		d = aK
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if aP != 0 {
		p = aP
		goto b
	}
	d = aK
	goto a
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 7654322 <= uint32(C) {
		goto K
	}
	aY = l + aR - aQ
	if uint32(f-l) < uint32(C) {
		goto D
	}
	aZ = l + C
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	m.StepsLeft = b - 1
	bH = Fn7148(m, l2, L+bC, aY, l, aZ)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto g
	}
	a0 = L + 1
	if x != a0 {
		L = a0
		goto E
	}
	goto y
f:
	l = y
	C = int32(int64(A<<(uint(z)%32)) | int64(B))
	goto k
J:
	l = R
	C = aI<<21&266338304 | aJ<<28 | aG
	goto k
F:
	y = N
	z = 0
	A = ay
	B = az
	goto f
G:
	y = O
	z = 7
	A = aC
	B = aA
	goto f
H:
	y = P
	z = 14
	A = aF
	B = aD
	goto f
I:
	y = Q
	z = 21
	A = aI
	B = aG
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8496236
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l + aR - aQ
	aS = 0
	aT = c - -64
	bG = m.G0
	aU = 16
	T = bG - aU
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aT
	m.StepsLeft = b - 1
	aV = Fn5133(m, 8452102, aT)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aU
	if aV == 0 {
		d = aS
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if aX != 0 {
		p = aX
		goto b
	}
	d = aS
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8519371
	a1 = c + 32
	bN = m.G0
	n = bN - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a1
	m.StepsLeft = b - 1
	U = Fn5133(m, 8471808, a1)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto L
	}
M:
	m.G0 = n + 16
	goto g
L:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + bQ - bO
	m.StepsLeft = b - 1
	a2 = Fn5132(m, 8452102, n)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2
	if a4 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	bl = s
	goto h
C:
	if bb != 1 {
		goto N
	}
	bj = s
	goto i
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, by, c, af, J, ag, bz, p, bA, bB, bC, bD, bE, bF, bG, K int32
	var bH, ah, ai, aj, bI, L, ak, bJ, bK, al, bL, am, bM, bN, bO, e int32
	var an, ao, N, ap, bP, o, O, bQ, q, bR, aq, bS, ar, bT, as, bU int32
	var bV, at, au, av, bW, bX, bY, bZ, b0, b1, b2, v, b3, w, aw, b4 int32
	var ax, x, ay, b5, az, y, aA, b6, aB, b7, l, z, P, aC, Q, r int32
	var aD, b8, b9, aE, R, aF, ca, S, aG, cb, aH, cc, cd, aI, T, aJ int32
	var ce, U, cf, A, cg, aK, V, aL, aM, ch, d, ci, aN, aO, cj, aP int32
	var ck, aQ, cl, cm, cn, co, aR, aS, cp, aT, aU, cq, aV, cr, cs, ct int32
	var aW, cu, s, cv, cw, cx, cy, i, aX, aY, cz, B, cA, g, W, aZ int32
	var a0, cB, f, a1, j, k, a2, a3, a4, cC, cD, a5, X, cE, cF, cG int32
	var a6, a7, a8, a9, cH, ba, cI, cJ, cK, C, cL, cM, cN, bb, bc, bd int32
	var cO, cP, Y, be, cQ, h, cR, bf, bg, t, cS, Z, n, aa, cT, cU int32
	var bh, bi, cV, cW, cX, cY, cZ, c0, ab, c1, c2, c3, c4, D, c5, E int32
	var bj, c6, bk, F, bl, c7, bm, G, bn, c8, bo, ac, bp, H, bq, br int32
	var c9, ad, bs, bt, da, db, dc, dd, u, bu, de, bv, df, dg, bw, dh int32
	var di, bx int32
	var dj, dk, ae, dl int64
	_, _ = bY, dd
	I = 0
	by = m.G0
	c = by - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = l1
	af = 16
	J = l2 + af
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = J
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = base.B2i32(dj == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(c)+332)) = uint8(ag)
	bz = m.G0
	p = bz - af
	m.G0 = p
	bA = *(*int32)(unsafe.Add(a, _consts[43]))
	if bA == I {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, _consts[44]))
	if bB == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[45]))
	if bC == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	if bD == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, _consts[47]))
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)))))
	if bF < 3 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bG == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = I
	m.StepsLeft = b - 1
	K = Fn5133(m, 8526882, I)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	bH = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, bH, 3, 8452465, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = p + 16
	if ag == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c)+284)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 25362108
	ah = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = ah
	ai = c + 292
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ai
	aj = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aj
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 160 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ah
	ak = c + 200
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 268
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8637788
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(L)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+340))
	al = *(*int32)(unsafe.Add(a, uint32(bK)))
	if al == L {
		goto y
	}
	am = 25355324
	m.StepsLeft = b - 1
	bM = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, am, 3, c+276, am, c+176, 25355312, c+159)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	if bN != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8512684
	m.StepsLeft = b - 1
	Fn11038(m, l0, 121, c+16, 1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8637672
	df = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	bw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if ak != bw {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 25362068
	dh = *(*int32)(unsafe.Add(a, uint32(c)+268))
	di = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	bx = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if bx == ai {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = c + 336
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25518096
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+32, 1)
	a = m.M
	b = m.StepsLeft
	goto j
i:
	if l1 == 0 {
		goto B
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(J)+4)))
	if dk<<32 != -498216206336 {
		goto C
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = N
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(N)
	if l1 == 1 {
		goto D
	}
	ap = l2 + 24
E:
	m.StepsLeft = b - 1
	bP = Fn7098(m, c+144, l0, ap)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7180(m, c+140, l0, 8512684)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if o == 0 {
		goto e
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = O
	ae = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ae
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(bQ)
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	dl = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*uint32)(unsafe.Add(a, uint32(c)+76)) = uint32(dl)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bR
	aq = c + 80
	m.StepsLeft = b - 1
	bS = Fn7190(m, l0, c+76, aq)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto F
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	D = c + 80
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+36)))
	if c5 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E == 0 {
		goto k
	}
	bj = 1
	c6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(bj)))
	if c6 != bj {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bk != 1 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
k:
	F = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if F == 0 {
		goto l
	}
	bl = 1
	c7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(bl)))
	if c7 != bl {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bm != 1 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
l:
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G == 0 {
		goto c
	}
	bn = 1
	c8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(bn)))
	if c8 != bn {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bo != 1 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn7181(m, c+120)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bp != 0 {
		goto M
	}
	ad = ac
N:
	if ad != 4 {
		goto O
	}
P:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	if bs != 0 {
		goto Q
	}
R:
	bt = 1
	da = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+4)), base.Ui32(bt)))
	if da != bt {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.StepsLeft = b - 1
	dd = m.T0[dc].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if u == 0 {
		goto d
	}
	bu = 1
	de = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(bu)))
	if de != bu {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	if bv != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(bL)
	goto i
B:
	bO = m.G0
	e = bO - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	an = e + 96
	m.StepsLeft = b - 1
	Fn1068(m, an, e+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ao = e + 48
	m.StepsLeft = b - 1
	Fn1068(m, ao, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(e))) = 8512684
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 144
	goto d
C:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 383, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	ap = 8637704
	goto E
F:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	as = 1
	m.StepsLeft = b - 1
	bU = Fn5321(m, ar, as)
	a = m.M
	b = m.StepsLeft
	bV = bU ^ as
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bV)
	at = c + 48
	m.StepsLeft = b - 1
	Fn7106(m, at, o, aq, c+136, c+124)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = au
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	m.StepsLeft = b - 1
	Fn7181(m, at)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if bW == av {
		goto U
	}
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	v = c + 80
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if b3 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == 0 {
		goto m
	}
	aw = 1
	b4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(aw)))
	if b4 != aw {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ax != 1 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
m:
	x = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if x == 0 {
		goto n
	}
	ay = 1
	b5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(ay)))
	if b5 != ay {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az != 1 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
n:
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y == 0 {
		goto f
	}
	aA = 1
	b6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(aA)))
	if b6 != aA {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aB != 1 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
f:
	b7 = m.G0
	l = b7 - 32
	m.G0 = l
	z = c + 124
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if P == 0 {
		goto o
	}
	aC = 3
	if uint32(aC) <= uint32(P) {
		goto ac
	}
	Q = P
ad:
	r = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(aD) <= uint32(r) {
		goto af
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+r<<2)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b9
	aE = 0
	R = 16
	aF = l + R
	ca = m.G0
	S = ca - R
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aF
	aG = 1
	m.StepsLeft = b - 1
	cb = Fn6547(m, l0, aG, 344, aG, aF)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + R
	if cb == 0 {
		U = aE
		goto p
	}
	aH = r + 1
	if aH != Q {
		r = aH
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(cc) <= uint32(Q) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 8527788
	cd = m.G0
	aI = 16
	T = cd - aI
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	aJ = 1
	m.StepsLeft = b - 1
	ce = Fn6547(m, l0, aJ, 344, aJ, l)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aI
	if ce == 0 {
		U = aE
		goto p
	}
o:
	U = 1
p:
	m.G0 = l + 32
	if U == 0 {
		goto c
	}
	if au == 0 {
		goto ag
	}
	V = c + 324
	aL = 69
	aM = 0
	ch = m.G0
	d = ch - 32
	m.G0 = d
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM
	aO = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if cj&1 == aM {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+ck<<3)))
	cl = *(*int32)(unsafe.Add(a, uint32(aP-16)))
	if aQ == cl {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	m.StepsLeft = b - 1
	cm = Fn6852(m, l0, d+28, aL, d+16)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if cm == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aR != 0 {
		s = aR
		goto g
	}
q:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(cp+56)))
	aU = 552
	cq = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	if cq != 0 {
		goto ai
	}
	aV = aS + 72
	m.StepsLeft = b - 1
	cr = Fn6632(m, l0, aV, aL, 1)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto aj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+56)))
	aW = ct
ak:
	cu = *(*int32)(unsafe.Add(a, uint32(aW+aU)+4))
	s = cu
g:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cx
	if s == 0 {
		goto al
	}
	cy = m.G0
	i = cy - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l0
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aX
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	cz = 25520392
	B = i + 12
	cA = m.G0
	g = cA - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aZ == aY {
		goto am
	}
	f = aZ
an:
	switch f {
	case 0, 9, 10, 11:
		goto ao
	case 1:
		goto ap
	case 2, 3, 4:
		j = 0
		k = f
		goto a
	case 5, 6, 7:
		goto aq
	default:
	case 13, 14, 15:
		goto ar
	case 17, 18, 19:
		goto as
	case 21, 22, 23:
		goto at
	case 25, 26, 27:
		a1 = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	bY = Fn5321(m, bX, 0)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto ab
af:
	cf = m.G0
	A = cf - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	m.StepsLeft = b - 1
	cg = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cg
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Q = aC
	goto ad
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aK == 0 {
		m.StepsLeft = b - 1
		Fn11038(m, l0, 134, 0, 1)
		a = m.M
		b = m.StepsLeft
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	m.StepsLeft = b - 1
	Fn11038(m, l0, 346, c, 3)
	a = m.M
	b = m.StepsLeft
	goto c
ah:
	s = 0
	goto g
ai:
	aW = aT
	goto ak
aj:
	s = 0
	goto g
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	goto c
al:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto s
au:
	if bd == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a3 == a2 {
		X = a2
		goto t
	}
	a4 = 0
	cC = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if cC == a4 {
		X = a4
		goto t
	}
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cD&128 != 0 {
		goto aw
	}
	a5 = 1
ax:
	X = a5
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(c+88)))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	a6 = Fn5881(m, l0, cz, cE, cF, j, cG)
	a = m.M
	b = m.StepsLeft
	a7 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a8
	if a6 != 0 {
		goto ay
	}
	bb = a8
	bc = a7
	bd = aX
az:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	m.G0 = g + 16
	goto au
aq:
	j = 2
	k = f
	goto a
r:
	j = 16
	k = a1
	goto a
am:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if 16 < uint32(a0) {
		a1 = 25
		goto r
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[36]))))
	f = cB
	goto an
at:
	j = 12
	k = f
	goto a
as:
	j = 8
	k = f
	goto a
ap:
	j = 7
	k = f
	goto a
ar:
	j = 6
	k = f
	goto a
ao:
	j = 4
	k = f
	goto a
aw:
	a5 = 2
	goto ax
ay:
	a9 = 1
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if cH != 0 {
		C = a9
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, _consts[48]))
	if ba == 0 {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	if cI == 0 {
		goto u
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cJ&16 == 0 {
		C = a9
		goto h
	}
u:
	if W == 0 {
		goto aA
	}
	cK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	C = cK & 1
h:
	m.StepsLeft = b - 1
	cL = Fn1633(m, l0, (k+X)&255, C, g+12, W)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = cN
	bc = cM
	bd = cL
	goto az
aA:
	C = 0
	goto h
av:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+796))
	if cP != 0 {
		goto aB
	}
aC:
	m.G0 = i + 32
	goto s
aB:
	Y = i + 28
	be = 0
	cQ = m.G0
	h = cQ - 16
	m.G0 = h
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	bf = *(*int32)(unsafe.Add(a, uint32(cR)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+248))
	*(*int32)(unsafe.Add(a, uint32(bf)+248)) = be
	if bg == be {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 1 < cS {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = Z + 1
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+84))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1304)))
	if cT != 0 {
		ab = Z
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if cU == 4 {
		ab = Z
		goto w
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+1304)) = uint8(bh)
	bi = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n + bi
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bg
	cV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = b - 1
	Fn5501(m, cW, n, h+bi)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+1304)) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	ab = c0 - bh
w:
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = ab
v:
	m.G0 = h + 16
	goto aC
G:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	H = ac
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	if bq != 0 {
		goto aE
	}
aF:
	br = H + 4
	if uint32(br) < uint32(ac+bp<<2) {
		H = br
		goto aD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ad = c9
	goto N
aE:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto aF
O:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto T
z:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cA, c, cB, aP, ae, aQ, aR, cC, Q, cD, o, af, aS, aT, cE int32
	var l, aU, u, v, aV, aW, aX, cF, cG, aY, ag, cH, cI, cJ, aZ, a0 int32
	var a1, a2, cK, a3, cL, cM, cN, R, cO, cP, cQ, a4, a5, k, cR, S int32
	var cS, p, cT, cU, cV, cW, a6, a7, cX, a8, a9, ah, q, cY, cZ, ai int32
	var c0, c1, c2, ba, bb, c3, aj, c4, c5, c6, bc, T, c7, bd, ak, be int32
	var al, bf, am, bg, c8, bh, bi, bj, bk, n, c9, w, da, db, dc, dd int32
	var de, df, dg, bl, dh, di, dj, dk, dl, an, dm, dn, bm, d, bn, U int32
	var do, dp, bo, ao, bp, bq, br, dq, dr, ds, dt, du, dv, bs, dw, dx int32
	var r, bt, dy, dz, dA, dB, dC, ap, bu, dD, dE, dF, aq, dG, dH, V int32
	var e, bv, F, dI, dJ, bw, ar, bx, as, by, bz, dK, dL, dM, dN, dO int32
	var dP, bA, dQ, dR, s, bB, dS, dT, dU, dV, dW, at, bC, dX, dY, dZ int32
	var au, d0, d1, d2, d3, av, bD, d4, t, d5, bE, bF, G, d6, aw, B int32
	var ax, d7, d8, bG, bH, d9, ea, eb, ec, ed, ee, ay, j, bI, H, ef int32
	var eg, f, eh, bJ, ei, ej, ek, bK, el, em, en, eo, az, bL, x, bM int32
	var W, ep, eq, bN, bO, er, es, g, et, bP, eu, ev, ew, bQ, ex, ey int32
	var ez, eA, aA, bR, y, bS, X, eB, eC, bT, Y, I, aB, bU, J, Z int32
	var eD, aC, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, h, bV, D, bW int32
	var eO, eP, bX, aD, aE, aF, bY, eQ, eR, eS, eT, eU, aa, K, bZ, L int32
	var ab, eV, aG, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, i, b0, E int32
	var b1, e6, e7, b2, aH, aI, aJ, b3, e8, e9, fa, fb, fc, fd, b4, fe int32
	var ff, b5, b6, fg, fh, fi, fj, ac, fk, fl, b7, fm, fn, fo, b8, aK int32
	var b9, ca, fp, fq, fr, cb, cc, cd, fs, ft, ce, cf, cg, fu, fv, ch int32
	var ci, cj, fw, fx, ck, cl, ad, N, cm, fy, fz, fA, fB, O, P, cn int32
	var fC, co, fD, z, aL, fE, fF, A, aM, fG int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, fH, cy, aN, fI, cz, aO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cT, cU, cV, c7, dh, dm, dx, dG, dR, d0, ef, er, fB
	C = 0
	cA = m.G0
	c = cA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(C)
	m.StepsLeft = b - 1
	cB = Fn7098(m, c+52, l0, l2)
	a = m.M
	b = m.StepsLeft
	if cB == C {
		O = C
		goto f
	}
	if l4 != 0 {
		goto D
	}
	aP = 8495033
E:
	m.StepsLeft = b - 1
	Fn7180(m, c+48, l0, aP)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ae == 0 {
		O = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aQ
	aR = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	cC = 25519568
	Q = c - -64
	cD = m.G0
	o = cD - 16
	m.G0 = o
	af = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aS == aR {
		goto F
	}
	l = aS
G:
	switch l {
	case 0, 9, 10, 11:
		goto H
	case 1:
		goto I
	case 2, 3, 4:
		u = 0
		v = l
		goto a
	case 5, 6, 7:
		goto J
	default:
	case 13, 14, 15:
		goto K
	case 17, 18, 19:
		goto L
	case 21, 22, 23:
		goto M
	case 25, 26, 27:
		aU = l
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fF = m.G0
	A = fF - 1056
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 8579281
	aM = A + 32
	m.StepsLeft = b - 1
	Fn3720(m, aM, 8452071, A+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	fG = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn973(m, fG, 8631474, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aM
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fD = m.G0
	z = fD - 1056
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 8579281
	aL = z + 32
	m.StepsLeft = b - 1
	Fn3720(m, aL, 8452071, z+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	fE = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn973(m, fE, 8631474, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aL
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if P == 0 {
		goto p
	}
	cn = 1
	fC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(cn)))
	if fC != cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	if co != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = c + 96
	m.StepsLeft = b
	return O
D:
	aP = 8495000
	goto E
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+796))
	if d3 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bI
	if k == 0 {
		goto T
	}
	H = 0
	ef = 8637760
	eg = m.G0
	f = eg - 32
	m.G0 = f
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eh
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if bJ == H {
		goto U
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	en = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	eo = Fn5881(m, l0, 25515592, em, bJ, en, 0)
	a = m.M
	b = m.StepsLeft
	az = eo
V:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = az
	if az != 0 {
		goto q
	}
	W = 0
r:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	if W != 0 {
		goto W
	}
	ch = bN
	ci = H
	cj = j
X:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ch
	fw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ck = fw
	cl = fx
	ad = ci
Y:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if N == 0 {
		O = ad
		goto f
	}
	cm = 1
	fy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+4)), base.Ui32(cm)))
	if fy != cm {
		O = ad
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.StepsLeft = b - 1
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	O = ad
	goto f
Z:
	if k == 0 {
		goto b
	}
	cR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ae)+4)), base.Ui32(int32(1))))
	S = k & -1048576
	cS = *(*int32)(unsafe.Add(a, uint32(S)))
	if cS != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(S)+32))
	cT = 48
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	cV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(int32(56))))
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if uint32(cW) < uint32(a6) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if cX != 0 {
		goto c
	}
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if a9 == -1 {
		goto aa
	}
	ah = a9
ab:
	if uint32(a8) < uint32(ah) {
		goto c
	}
	q = a7 + 832
	cY = 5
	cZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cZ+172)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+968))
	if c1 != 0 {
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+2349)) = uint16(ba)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2348)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(q)+2351)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(q)+2340)) = base.I64_extend_i32_u(a8) | base.I64_extend_i32_u(ah)<<32
	if c2 == bb {
		goto ac
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2316)) = uint8(dj)
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+3196))))
	if dk != 99 {
		goto c
	}
ad:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+3196)), uint32(cY))
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(dl)+68))
	dm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(an)+1260)), base.Ui32(int32(2))))
	dn = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(an)+1276)), uint32(dn))
	m.StepsLeft = b - 1
	Fn7353(m, an)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(k+16))) = base.I64_extend_i32_u(ae)
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(k+24))) = base.I64_extend_i32_u(bm) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(bm&-1048576)))
	if d == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bn != k {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(U) {
		goto ae
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bo = dp + U
	if bo == 0 {
		goto j
	}
	ao = bo
af:
	bp = base.B2i32(U != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = bp
	bq = 2
	if uint32(ao) <= uint32(bq) {
		goto ag
	}
	br = ao
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = br - bp
g:
	*(*int64)(unsafe.Add(a, uint32(k+32))) = base.I64_extend_i32_u(l4) | -515396075520
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	if V != 0 {
		goto ai
	}
	cp = -532575944704
aj:
	*(*int64)(unsafe.Add(a, uint32(k+40))) = cp
	if V == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(V&-1048576)))
	if e == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bv != k {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if 4 <= uint32(F) {
		goto ak
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bw = dJ + F
	if uint32(bw) < 3 {
		goto k
	}
	ar = bw
al:
	bx = 3
	if uint32(bx) <= uint32(F) {
		goto am
	}
	as = F
an:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = as
	by = 4
	if uint32(ar) <= uint32(by) {
		goto ao
	}
	bz = ar
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bz - as
	goto b
a:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	if aW == aV {
		ag = aV
		goto s
	}
	aX = 0
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if cF == aX {
		ag = aX
		goto s
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if cG&128 != 0 {
		goto aq
	}
	aY = 1
ar:
	ag = aY
s:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cI = *(*int32)(unsafe.Add(a, _consts[32]))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	aZ = Fn5881(m, l0, cC, cH, cI, u, cJ)
	a = m.M
	b = m.StepsLeft
	a0 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a1
	if aZ != 0 {
		goto as
	}
	a4 = a1
	a5 = a0
	k = aQ
at:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	m.G0 = o + 16
	goto Z
J:
	u = 2
	v = l
	goto a
o:
	u = 16
	v = aU
	goto a
F:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if 16 < uint32(aT) {
		aU = 25
		goto o
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[36]))))
	l = cE
	goto G
M:
	u = 12
	v = l
	goto a
L:
	u = 8
	v = l
	goto a
I:
	u = 7
	v = l
	goto a
K:
	u = 6
	v = l
	goto a
H:
	u = 4
	v = l
	goto a
aq:
	aY = 2
	goto ar
as:
	a2 = 1
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cK != 0 {
		R = a2
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a3 == 0 {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if cL == 0 {
		goto t
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if cM&16 == 0 {
		R = a2
		goto l
	}
t:
	if af == 0 {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)+4))
	R = cN & 1
l:
	m.StepsLeft = b - 1
	cO = Fn1633(m, l0, (v+ag)&255, R, o+12, af)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = cQ
	a5 = cP
	k = cO
	goto at
au:
	R = 0
	goto l
aa:
	ah = a6
	goto ab
ac:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(c3)+68))
	if aj != ai {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+968))
	if c5&-2 == 2 {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(c6)+3668)) = uint8(bc)
	T = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	c7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(T)+4020)), base.Ui32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(T)+944))
	if bd == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(T)+940))
	be = bd << 2
	al = be - 4
	bf = 28
	if al&bf != bf {
		goto av
	}
	bk = ak
aw:
	if uint32(al) < 28 {
		goto v
	}
	n = bk
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+2316)) = uint8(w)
	da = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*uint8)(unsafe.Add(a, uint32(da)+2316)) = uint8(w)
	db = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*uint8)(unsafe.Add(a, uint32(db)+2316)) = uint8(w)
	dc = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*uint8)(unsafe.Add(a, uint32(dc)+2316)) = uint8(w)
	dd = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*uint8)(unsafe.Add(a, uint32(dd)+2316)) = uint8(w)
	de = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*uint8)(unsafe.Add(a, uint32(de)+2316)) = uint8(w)
	df = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*uint8)(unsafe.Add(a, uint32(df)+2316)) = uint8(w)
	dg = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*uint8)(unsafe.Add(a, uint32(dg)+2316)) = uint8(w)
	bl = n + 32
	if bl != ak+be {
		n = bl
		goto ax
	}
v:
	dh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T)+4020)), base.Ui32(int32(1))))
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+3196))))
	if di == 99 {
		goto ad
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
av:
	am = ak
	bg = 0 - (int32(uint32(al)>>2)+1)&7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(c8)+2316)) = uint8(bh)
	bi = am + 4
	bj = bg + bh
	if bj != 0 {
		am = bi
		bg = bj
		goto ay
	}
	bk = bi
	goto aw
j:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if dq != 1 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	if dr != 0 {
		goto g
	}
	if bn != 0 {
		goto az
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = k
	dt = *(*int32)(unsafe.Add(a, uint32(d)+172))
	du = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(dt) < uint32(du) {
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if dv == 0 {
		goto aB
	}
aC:
	r = *(*int32)(unsafe.Add(a, uint32(d)+256))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+144))
	dy = *(*int32)(unsafe.Add(a, uint32(bt)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+968))
	if dz == 3 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if dA != 99 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ap = dC - 1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(bu) <= uint32(ap) {
		goto aD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+ap<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(r))) = dE - -1048576
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	aq = *(*int32)(unsafe.Add(a, uint32(dF)+68))
	dG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aq)+1260)), base.Ui32(int32(1))))
	dH = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aq)+1276)), uint32(dH))
	m.StepsLeft = b - 1
	Fn7353(m, aq)
	a = m.M
	b = m.StepsLeft
w:
	goto g
ae:
	if U != 2 {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ao = do + 2
	goto af
ag:
	br = bq
	goto ah
az:
	m.StepsLeft = b - 1
	ds = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto O
	}
	goto aA
aB:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(bs)
	dw = *(*int32)(unsafe.Add(a, uint32(d)+252))
	dx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dw)+2284)), base.Ui32(bs)))
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn10874(m, ap, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cp = base.I64_extend_i32_u(V) | -498216206336
	goto aj
k:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if dK != 1 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if dL != 0 {
		goto b
	}
	if bv != 0 {
		goto aE
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = k
	dN = *(*int32)(unsafe.Add(a, uint32(e)+172))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(dN) < uint32(dO) {
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if dP == 0 {
		goto aG
	}
aH:
	s = *(*int32)(unsafe.Add(a, uint32(e)+256))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+144))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+968))
	if dT == 3 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)+204))
	if dU != 99 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s)+208)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	at = dW - 1
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(bC) <= uint32(at) {
		goto aI
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+at<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(s))) = dY - -1048576
	dZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	au = *(*int32)(unsafe.Add(a, uint32(dZ)+68))
	d0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(au)+1260)), base.Ui32(int32(1))))
	d1 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+1276)), uint32(d1))
	m.StepsLeft = b - 1
	Fn7353(m, au)
	a = m.M
	b = m.StepsLeft
x:
	goto b
ak:
	if F != 4 {
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ar = dI + 4
	goto al
am:
	as = bx
	goto an
ao:
	bz = by
	goto ap
aE:
	m.StepsLeft = b - 1
	dM = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		goto N
	}
	goto aF
aG:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(bA)
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+252))
	dR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dQ)+2284)), base.Ui32(bA)))
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10874(m, at, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	av = c + 84
	bD = 0
	d4 = m.G0
	t = d4 - 16
	m.G0 = t
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	bE = *(*int32)(unsafe.Add(a, uint32(d5)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+248))
	*(*int32)(unsafe.Add(a, uint32(bE)+248)) = bD
	if bF == bD {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+1100))
	if 1 < d6 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)+160))
	*(*int32)(unsafe.Add(a, uint32(G)+160)) = aw + 1
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(B)+84))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1304)))
	if d7 != 0 {
		ay = aw
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)+1100))
	if d8 == 4 {
		ay = aw
		goto z
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+1304)) = uint8(bG)
	bH = 12
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B + bH
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bF
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(B)+88))
	m.StepsLeft = b - 1
	Fn5501(m, ea, B, t+bH)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+1304)) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(G)+160))
	ay = ee - bG
z:
	*(*int32)(unsafe.Add(a, uint32(G)+160)) = ay
y:
	m.G0 = t + 16
	goto S
T:
	ck = j
	cl = bI
	ad = 0
	goto Y
q:
	bL = 0
	m.StepsLeft = b - 1
	x = Fn3237(m, l0, 1, 0, f+20)
	a = m.M
	b = m.StepsLeft
	if x == bL {
		W = bL
		goto r
	}
	cq = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = cq | -541165879296
	if base.B2i32(cq&96 == 0) == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(3869))
	m.StepsLeft = b - 1
	Fn1206(m, x, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(x+32))) = 0
aK:
	bM = *(*int32)(unsafe.Add(a, _consts[55]))
	if bM != 0 {
		goto aL
	}
aM:
	W = x
	goto r
U:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+56)))
	bK = *(*int32)(unsafe.Add(a, uint32(ek+908)))
	if bK == 0 {
		m.StepsLeft = b - 1
		el = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		az = el
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bK
	goto q
aJ:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(x+32))) = cr
	cs = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	if cs == cr {
		goto aN
	}
	ct = cs | -498216206336
aO:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ct
	m.StepsLeft = b - 1
	Fn1206(m, x, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto aK
aN:
	ct = -532575944704
	goto aO
aL:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(bM) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, x, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto aM
W:
	bO = 0
	er = 8637760
	es = m.G0
	g = es - 32
	m.G0 = g
	et = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = et
	bP = *(*int32)(unsafe.Add(a, _consts[32]))
	if bP == bO {
		goto aP
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ez = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	eA = Fn5881(m, l0, 25515592, ey, bP, ez, 0)
	a = m.M
	b = m.StepsLeft
	aA = eA
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aA
	if aA != 0 {
		goto A
	}
	X = 0
B:
	eB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	m.G0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bT
	if X != 0 {
		goto aR
	}
	ce = bT
	cf = H
	cg = j
aS:
	*(*int32)(unsafe.Add(a, uint32(cg))) = ce
	fu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ch = fu
	ci = cf
	cj = fv
	goto X
A:
	bR = 0
	m.StepsLeft = b - 1
	y = Fn3237(m, l0, 1, 0, g+20)
	a = m.M
	b = m.StepsLeft
	if y == bR {
		X = bR
		goto B
	}
	cu = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = cu | -541165879296
	if base.B2i32(cu&96 == 0) == 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(3870))
	m.StepsLeft = b - 1
	Fn1206(m, y, 1, g+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(y+32))) = 0
aU:
	bS = *(*int32)(unsafe.Add(a, _consts[55]))
	if bS != 0 {
		goto aV
	}
aW:
	X = y
	goto B
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+56)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ew+908)))
	if bQ == 0 {
		m.StepsLeft = b - 1
		ex = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		aA = ex
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bQ
	goto A
aT:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(y+32))) = cv
	cw = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	if cw == cv {
		goto aX
	}
	cx = cw | -498216206336
aY:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cx
	m.StepsLeft = b - 1
	Fn1206(m, y, 1, g+24)
	a = m.M
	b = m.StepsLeft
	goto aU
aX:
	cx = -532575944704
	goto aY
aV:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(bS) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, y, 3, g+24)
	a = m.M
	b = m.StepsLeft
	goto aW
aR:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fH | -498216206336
	I = 4
	aB = c - -64
	bU = Y + 48
	cy = *(*int64)(unsafe.Add(a, uint32(bU)))
	if uint64(cy) < 18446743571198377984 {
		goto h
	}
	J = base.I32_wrap_i64(cy)
	Z = J & -1048576
	eD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eD != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if eE == 0 {
		goto h
	}
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(eF)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto h
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if eG == 1 {
		goto aZ
	}
a0:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, eL, J, eN)
	a = m.M
	b = m.StepsLeft
h:
	aN = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = aN
	if uint64(aN) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aN)&-1048576)))
	if h == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bV != Y {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(I) < uint32(D) {
		goto a1
	}
	eP = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bX = eP + D
	if uint32(bX) < uint32(I) {
		goto m
	}
	aD = 5
	aE = bX
a2:
	if uint32(I) < uint32(D) {
		goto a3
	}
	aF = D
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aF
	if uint32(aD) < uint32(aE) {
		goto a5
	}
	bY = aD
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bY - aF
a7:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fI | -498216206336
	K = 4
	bZ = aa + 48
	cz = *(*int64)(unsafe.Add(a, uint32(bZ)))
	if uint64(cz) < 18446743571198377984 {
		goto i
	}
	L = base.I32_wrap_i64(cz)
	ab = L & -1048576
	eV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eV != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if eW == 0 {
		goto i
	}
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(eX)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto i
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if eY == 1 {
		goto a8
	}
a9:
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, e3, L, e5)
	a = m.M
	b = m.StepsLeft
i:
	aO = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = aO
	if uint64(aO) < 18446743571198377984 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO)&-1048576)))
	if i == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if b0 != aa {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(K) < uint32(E) {
		goto ba
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	b2 = e7 + E
	if uint32(b2) < uint32(K) {
		goto n
	}
	aH = 5
	aI = b2
bb:
	if uint32(K) < uint32(E) {
		goto bc
	}
	aJ = E
bd:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aJ
	if uint32(aH) < uint32(aI) {
		goto be
	}
	b3 = aH
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = b3 - aJ
bg:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fe
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b4
	ff = *(*int32)(unsafe.Add(a, uint32(b4+56)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ff)+512))
	if b5 != 0 {
		ac = b5
		goto C
	}
	b6 = 0
	m.StepsLeft = b - 1
	fg = Fn6632(m, l0, c+72, 64, 1)
	a = m.M
	b = m.StepsLeft
	if fg == b6 {
		ac = b6
		goto C
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+56)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+512))
	ac = fj
C:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b7
	if ac != 0 {
		goto bh
	}
	b8 = b7
	aK = 0
	b9 = j
bi:
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ca
	if aK != 0 {
		goto bj
	}
	cb = ca
	cc = H
	cd = j
bk:
	*(*int32)(unsafe.Add(a, uint32(cd))) = cb
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = fs
	cf = cc
	cg = ft
	goto aS
aZ:
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+68))
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+172)))
	if eI != eK {
		goto h
	}
	goto a0
bl:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto a7
m:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if eQ != 1 {
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if eR != 0 {
		goto d
	}
	if bV != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = Y
	eT = *(*int32)(unsafe.Add(a, uint32(h)+172))
	eU = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(eT) < uint32(eU) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto d
a1:
	bW = 5
	if uint32(bW) < uint32(D) {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aD = bW
	aE = eO + D
	goto a2
a3:
	aF = I
	goto a4
a5:
	bY = aE
	goto a6
bm:
	m.StepsLeft = b - 1
	eS = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto bl
	}
	goto bn
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+68))
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+172)))
	if e0 != e2 {
		goto i
	}
	goto a9
bo:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bg
n:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if e8 != 1 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if e9 != 0 {
		goto e
	}
	if b0 != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aa
	fb = *(*int32)(unsafe.Add(a, uint32(i)+172))
	fc = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(fb) < uint32(fc) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto e
ba:
	b1 = 5
	if uint32(b1) < uint32(E) {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aH = b1
	aI = e6 + E
	goto bb
bc:
	aJ = K
	goto bd
be:
	b3 = aI
	goto bf
bp:
	m.StepsLeft = b - 1
	fa = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if fa == 0 {
		goto bo
	}
	goto bq
bh:
	m.StepsLeft = b - 1
	fm = Fn1976(m, l0, c+92, l1)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b8 = fo
	aK = fm
	b9 = fn
	goto bi
bj:
	m.StepsLeft = b - 1
	fp = Fn1100(m, l0, c+72, c+32, c+20, 1)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cb = fq
	cc = fp
	cd = fr
	goto bk
P:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn7354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, p, V, W, X, Y, aY, aZ, i, q, Z, j, aa, r int32
	var s, a0, k, e, c, ab, t, ac, a1, a2, ad, ae, af, a3, ag, ah int32
	var u, v, w, x, ai, y, aj, z, a4, a5, ak, a6, al, am, a7, A int32
	var an, ao, ap, aq, a8, ar, a9, B, as, at, au, av, l, ba, aw, ax int32
	var bb, C, D, E, F, ay, G, az, H, n, f, d, aA, I, aB, bc int32
	var bd, aC, aD, aE, be, aF, aG, J, K, L, N, aH, O, aI, P, bf int32
	var bg, aJ, bh, aK, aL, bi, Q, aM, aN, aO, aP, bj, aQ, bk, aR, aS int32
	var aT, o, bl, aU, aV, R int32
	var aW, bm, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, by, bz int64
	var aX, bA, bB, bC, bD, bE, bF, h, bG, bH, bI, bJ, bK, bL, bM, bN int64
	S = 0
	T = 1
	if l1 != T {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aZ == 112 {
		F = T
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		j = 1
		goto b
	}
	if 9586980 < uint32(i) {
		goto m
	}
	q = 1
	Z = i * 224
	j = i<<(uint(q)%32) | base.B2i32(111 < uint32(q<<(uint(0-base.I32_clz(Z-q))%32)-Z))
b:
	aa = 0
	aW = base.I64_extend_i32_u(j) * 112
	if base.I32_wrap_i64(int64(uint64(aW)>>32)) != 0 {
		D = aa
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, base.I32_wrap_i64(aW))
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		D = aa
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a0 == 0 {
		C = s
		goto d
	}
	k = S
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k + r
	c = k + s
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bn
	ab = 24
	t = c + ab
	bo = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e+ab))) = bo
	ac = 16
	bp = *(*int64)(unsafe.Add(a, uint32(c+ac)))
	*(*int64)(unsafe.Add(a, uint32(e+ac))) = bp
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 != 0 {
		goto o
	}
p:
	ad = 32
	bq = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(e+ad))) = bq
	ae = 40
	br = *(*int64)(unsafe.Add(a, uint32(c+ae)))
	*(*int64)(unsafe.Add(a, uint32(e+ae))) = br
	af = 48
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+af))))
	ag = e + 56
	g = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+af))) = uint16(a3)
	ah = e - -64
	*(*int64)(unsafe.Add(a, uint32(ah))) = g
	u = e + 72
	*(*int64)(unsafe.Add(a, uint32(u))) = g
	v = e + 80
	*(*int64)(unsafe.Add(a, uint32(v))) = g
	w = e + 88
	*(*int64)(unsafe.Add(a, uint32(w))) = g
	x = e + 96
	*(*int64)(unsafe.Add(a, uint32(x))) = g
	ai = 104
	y = e + ai
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aj)
	z = c + ai
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a4 == aj {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5
	ak = c - -64
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6
	al = 68
	am = c + al
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e+al))) = a7
	A = c + 60
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if an != 1 {
		goto q
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e+60))) = aq
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bw = *(*int64)(unsafe.Add(a, uint32(c+96)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(w))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c+80)))
	*(*int64)(unsafe.Add(a, uint32(v))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bz
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aq)
	if a8 == 0 {
		goto e
	}
r:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if ar != 1 {
		goto s
	}
t:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(a9)
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 112
	au = B + as*at
	av = k + at
	if uint32(s+av) < uint32(au) {
		k = av
		goto n
	}
	if as == 0 {
		C = B
		goto d
	}
	l = B
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l+104))))
	if ba == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+60)))
	if aw == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
f:
	ax = l + 112
	if uint32(ax) < uint32(au) {
		l = ax
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = bb
d:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	D = 1
c:
	E = D
g:
	m.StepsLeft = b
	return E
a:
	ay = 0
	aX = base.I64_extend_i32_u(F) * 112
	if base.I32_wrap_i64(int64(uint64(aX)>>32)) != 0 {
		R = ay
		goto h
	}
	m.StepsLeft = b - 1
	G = Fn1061(m, base.I32_wrap_i64(aX))
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		R = ay
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = n + G
	d = n + H
	bA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bB
	aA = 24
	I = d + aA
	bC = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f+aA))) = bC
	aB = 16
	bD = *(*int64)(unsafe.Add(a, uint32(d+aB)))
	*(*int64)(unsafe.Add(a, uint32(f+aB))) = bD
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bc != 0 {
		goto w
	}
x:
	aC = 32
	bE = *(*int64)(unsafe.Add(a, uint32(d+aC)))
	*(*int64)(unsafe.Add(a, uint32(f+aC))) = bE
	aD = 40
	bF = *(*int64)(unsafe.Add(a, uint32(d+aD)))
	*(*int64)(unsafe.Add(a, uint32(f+aD))) = bF
	aE = 48
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d+aE))))
	aF = f + 56
	h = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = h
	*(*uint16)(unsafe.Add(a, uint32(f+aE))) = uint16(be)
	aG = f - -64
	*(*int64)(unsafe.Add(a, uint32(aG))) = h
	J = f + 72
	*(*int64)(unsafe.Add(a, uint32(J))) = h
	K = f + 80
	*(*int64)(unsafe.Add(a, uint32(K))) = h
	L = f + 88
	*(*int64)(unsafe.Add(a, uint32(L))) = h
	N = f + 96
	*(*int64)(unsafe.Add(a, uint32(N))) = h
	aH = 104
	O = f + aH
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aI)
	P = d + aH
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bf == aI {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+56)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg
	aJ = d - -64
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh
	aK = 68
	aL = d + aK
	bi = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f+aK))) = bi
	Q = d + 60
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aM != 1 {
		goto y
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(f+60))) = aP
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bK = *(*int64)(unsafe.Add(a, uint32(d+96)))
	*(*int64)(unsafe.Add(a, uint32(N))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(d+88)))
	*(*int64)(unsafe.Add(a, uint32(L))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(d+80)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(d+72)))
	*(*int64)(unsafe.Add(a, uint32(J))) = bN
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aP)
	if bj == 0 {
		goto j
	}
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aQ != 1 {
		goto A
	}
B:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bk)
j:
	aR = n + 112
	if uint32(H+aR) < uint32(H+az*112) {
		n = aR
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aT
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o+104))))
	if bl == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o+60)))
	if aU == 1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
k:
	aV = o + 112
	if uint32(aV) < uint32(aT+aS*112) {
		o = aV
		goto C
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	R = 1
h:
	m.StepsLeft = b
	return R
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = U + l1
	if base.B2i32(uint32(p) < uint32(U))|base.B2i32(9586980 < uint32(p)) != 0 {
		E = 0
		goto g
	}
	V = 0
	W = (V - base.I32_clz(p*112-1)) & 31
	if uint32(W) < 7 {
		E = V
		goto g
	}
	X = 112
	Y = base.I32_div_u_s(int32(1)<<(uint(W)%32), X)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY != X {
		j = Y
		goto b
	}
	F = Y
	goto a
m:
	m.StepsLeft = b
	return 0
o:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a2)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e+60))) = an
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	*(*int32)(unsafe.Add(a, uint32(ak))) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(c+72)))
	bt = *(*int64)(unsafe.Add(a, uint32(c+80)))
	bu = *(*int64)(unsafe.Add(a, uint32(c+88)))
	bv = *(*int64)(unsafe.Add(a, uint32(c+96)))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(x))) = bv
	*(*int64)(unsafe.Add(a, uint32(w))) = bu
	*(*int64)(unsafe.Add(a, uint32(v))) = bt
	*(*int64)(unsafe.Add(a, uint32(u))) = bs
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto t
w:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bd)
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(f+60))) = aM
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aN
	bG = *(*int64)(unsafe.Add(a, uint32(d+72)))
	bH = *(*int64)(unsafe.Add(a, uint32(d+80)))
	bI = *(*int64)(unsafe.Add(a, uint32(d+88)))
	bJ = *(*int64)(unsafe.Add(a, uint32(d+96)))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(N))) = bJ
	*(*int64)(unsafe.Add(a, uint32(L))) = bI
	*(*int64)(unsafe.Add(a, uint32(K))) = bH
	*(*int64)(unsafe.Add(a, uint32(J))) = bG
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn7474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var q, cW, e, cX, ay, az, cY, cZ, aA, aB, aC, aD, r, aE, A, s int32
	var aF, c0, aG, aH, aI, aJ, l, b, c, c1, c2, aK, T, c3, c4, c5 int32
	var aL, c6, c7, U, c8, aM, aN, aO, aP, c9, da, V, db, aQ, aR, aS int32
	var aT, dc, dd, W, de, aU, aV, aW, X, df, aX, aY, aZ, a0, dg, dh int32
	var B, di, a1, a2, a3, dj, a4, a5, a6, a7, dk, dl, Y, dm, a8, a9 int32
	var ba, C, dn, bb, bc, bd, do, be, bf, bg, bh, dp, dq, t, dr, bi int32
	var bj, bk, ds, bl, bm, bn, dt, bo, bp, bq, br, du, dv, f, d, dw int32
	var dx, bs, Z, dy, dz, dA, bt, dB, dC, aa, dD, bu, bv, bw, bx, dE int32
	var dF, ab, dG, by, bz, bA, bB, dH, dI, ac, dJ, bC, bD, bE, ad, dK int32
	var bF, bG, bH, bI, dL, dM, D, dN, bJ, bK, bL, dO, bM, bN, bO, bP int32
	var dP, dQ, ae, dR, bQ, bR, bS, E, dS, bT, bU, bV, dT, bW, bX, bY int32
	var bZ, dU, dV, u, dW, b0, b1, b2, dX, b3, b4, b5, dY, b6, b7, b8 int32
	var b9, dZ, d0, g, k, v, d1, ca, cb, cc, d2, cd, ce, cf, d3, cg int32
	var ch, ci, cj, d4, d5, j, ck, d6, af, d7, d8, ag, F, ah, d9, ea int32
	var G, w, cl, cm, ai, cn, H, co, eb, I, cp, aj, cq, x, ak, ec int32
	var n, cr, cs, ct, ed, al, ee, ef, am, cu, eg, eh, J, y, cv, cw int32
	var an, cx, K, cy, ei, L, cz, ao, cA, ap, aq, ej, o, ar, cB, cC int32
	var ek, as, el, em, at, cD, en, eo, N, z, cE, au, cF, cG, ep, cH int32
	var eq int32
	var cI, av, cJ, cK, er, cL, cM, cN, es, aw, et, cO, eu, O, ev, cP float64
	var ew float64
	var P, Q, ex, R, ey, ez, cQ, S, p, cR, h, cS, cT, ax, cU, cV int64
	q = 0
	cW = m.G0
	e = cW - 16
	m.G0 = e
	switch l2 - 8 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586040
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	m.StepsLeft = i
	return
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	if p <= S {
		goto k
	}
	c0 = 45
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c0)
	if r != 0 {
		goto l
	}
	cR = 0
m:
	aG = r - 1000000000
	aH = aG >> 31
	if r != 0 {
		goto n
	}
	aI = 0
o:
	aJ = 9
	h = cR - S
	l = aI
p:
	b = l0 + aJ
	if h == 0 {
		j = b
		goto e
	}
	if uint64(h) <= 4294967295 {
		goto q
	}
	if uint64(h) < 10000000000 {
		goto r
	}
	cS = 10000000000
	cT = base.I64_div_u_s(h, cS)
	d = base.I32_wrap_i64(cT)
	if uint32(d) <= 999999 {
		goto s
	}
	if uint32(d) <= 99999999 {
		goto t
	}
	ae = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto u
	}
	u = 1
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dW)
	b0 = d - ae*100000000
	b1 = 1000000
	b2 = base.I32_div_u_s(b0, b1)
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dX)
	b3 = b0 - b2*b1
	b4 = 10000
	b5 = base.I32_div_u_s(b3, b4)
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dY)
	b6 = b3 - b5*b4
	b7 = 65535
	b8 = 100
	b9 = base.I32_div_u_s(b6&b7, b8)
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dZ)
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32((b6-b9*b8)&b7<<(uint(u)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(d0)
	g = b + 10
b:
	k = g
	ax = h - cT*cS
v:
	cU = 100000000
	cV = base.I64_div_u_s(ax, cU)
	v = 1
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cV)<<(uint(v)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(d1)
	ca = base.I32_wrap_i64(ax - cV*cU)
	cb = 1000000
	cc = base.I32_div_u_s(ca, cb)
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<(uint(v)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(d2)
	cd = ca - cc*cb
	ce = 10000
	cf = base.I32_div_u_s(cd, ce)
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<(uint(v)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(d3)
	cg = cd - cf*ce
	ch = 65535
	ci = 100
	cj = base.I32_div_u_s(cg&ch, ci)
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<(uint(v)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(d4)
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32((cg-cj*ci)&ch<<(uint(v)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(d5)
	j = k + 10
e:
	ck = 0
	if A|base.B2i32(l != ck) == ck {
		goto a
	}
	if aE != 0 {
		goto w
	}
	ag = base.I32_rem_u_s(l, int32(100000000))
	if h != 0 {
		F = j
		ah = ag
		goto f
	}
	if uint32(l) < 100000000 {
		G = j
		w = ag
		cl = 1
		goto x
	}
	F = j
	ah = ag
f:
	d9 = base.I32_div_u_s(l, int32(100000000))
	ea = d9 + 48
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ea)
	G = F + 1
	w = ah
	cl = 0
x:
	cm = 0
	if A|base.B2i32(w != cm) == cm {
		goto a
	}
	ai = 10000000
	cn = base.I32_div_u_s(w, ai)
	H = w - cn*ai
	co = cl & base.B2i32(uint32(w) < uint32(ai))
	if co == 0 {
		goto y
	}
	I = G
z:
	cp = 0
	if A|base.B2i32(H != cp) == cp {
		goto a
	}
	aj = 1000000
	cq = base.I32_div_u_s(H, aj)
	x = H - cq*aj
	ak = co & base.B2i32(uint32(H) < uint32(aj))
	if ak == 0 {
		goto A
	}
	n = I
B:
	cr = 0
	if s|base.B2i32(x != cr) == cr {
		goto a
	}
	if aF == 0 {
		goto C
	}
	if ak != 0 {
		goto D
	}
	al = n
E:
	ee = 46
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ee)
	ef = base.I32_rem_u_s(x, int32(100000))
	am = al + 1
	cu = ef
F:
	eg = base.I32_div_u_s(x, int32(100000))
	eh = eg | 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(eh)
	J = am + 1
	y = cu
	cv = 0
G:
	cw = 0
	if s|base.B2i32(y != cw) == cw {
		goto a
	}
	an = 10000
	cx = base.I32_div_u_s(y, an)
	K = y - cx*an
	cy = cv & base.B2i32(uint32(y) < uint32(an))
	if cy == 0 {
		goto H
	}
	L = J
I:
	cz = 0
	if s|base.B2i32(K != cz) == cz {
		goto a
	}
	ao = 1000
	cA = base.I32_div_u_s(K&65535, ao)
	ap = K - cA*ao
	aq = cy & base.B2i32(uint32(K) < uint32(ao))
	if aq == 0 {
		goto J
	}
	o = L
K:
	ar = ap & 65535
	if ar == 0 {
		goto a
	}
	if s == 0 {
		goto L
	}
	if aq != 0 {
		goto M
	}
	as = o
N:
	el = 46
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(el)
	em = base.I32_rem_u_s(ap&65535, int32(100))
	at = as + 1
	cD = em
O:
	en = base.I32_div_u_s(ap&65535, int32(100))
	eo = en | 48
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eo)
	N = at + 1
	z = cD
	cE = 0
P:
	if z == 0 {
		goto a
	}
	au = 10
	cF = base.I32_div_u_s(z&255, au)
	cG = z - cF*au
	if cE&base.B2i32(uint32(z) < uint32(au)) == 0 {
		goto Q
	}
	cH = N
R:
	if cG&255 == 0 {
		goto a
	}
	eq = cG | 48
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(eq)
	goto a
g:
	r = aD
	aE = aA
	A = aB
	s = aC
	S = cQ
	aF = 0
	goto d
S:
	cP = float64(0)
	ew = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = i - 1
	Fn7823(m, e, cP, cP, ew, cI, cJ, cK)
	a = m.M
	i = m.StepsLeft
	ez = *(*int64)(unsafe.Add(a, uint32(e)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = 1
	aB = q
	aC = q
	cQ = ez
	aD = cZ
	goto g
j:
	cO = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_eq(cO, float64(0)) != 0 {
		goto T
	}
	O = float64(0)
	ev = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = i - 1
	Fn7823(m, e, O, O, O, O, ev, cO)
	a = m.M
	i = m.StepsLeft
	ey = *(*int64)(unsafe.Add(a, uint32(e)))
	az = 1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = q
	aB = az
	aC = az
	cQ = ey
	aD = cY
	goto g
i:
	cL = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	cM = float64(0)
	cN = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_ne(cL, cM)|base.F64_ne(cN, cM) == 0 {
		goto U
	}
	aw = float64(0)
	et = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = i - 1
	Fn7823(m, e, aw, aw, aw, et, cL, cN)
	a = m.M
	i = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ex = *(*int64)(unsafe.Add(a, uint32(e)))
	ay = 1
	r = cX
	aE = q
	A = ay
	s = q
	S = ex
	aF = ay
	goto d
h:
	cI = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	av = float64(0)
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	cK = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_ne(cI, av)|base.F64_ne(cJ, av)|base.F64_ne(cK, av) != 0 {
		goto S
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	er = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	*(*float64)(unsafe.Add(a, uint32(l0))) = er
	goto a
U:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	es = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	*(*float64)(unsafe.Add(a, uint32(l0))) = es
	goto a
T:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	eu = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eu
	goto a
k:
	aJ = 8
	h = S
	l = r
	goto p
l:
	cR = -1
	goto m
n:
	aI = aG ^ aH - aH
	goto o
q:
	c = base.I32_wrap_i64(h)
	if uint32(c) <= 999999 {
		goto V
	}
	if uint32(c) <= 99999999 {
		goto W
	}
	Y = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto X
	}
	t = 1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(t)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dr)
	bi = c - Y*100000000
	bj = 1000000
	bk = base.I32_div_u_s(bi, bj)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(t)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ds)
	bl = bi - bk*bj
	bm = 10000
	bn = base.I32_div_u_s(bl, bm)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<(uint(t)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dt)
	bo = bl - bn*bm
	bp = 65535
	bq = 100
	br = base.I32_div_u_s(bo&bp, bq)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(br<<(uint(t)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32((bo-br*bq)&bp<<(uint(t)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(dv)
	f = b + 10
c:
	j = f
	goto e
V:
	if uint32(c) <= 9999 {
		goto Y
	}
	U = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto Z
	}
	V = 1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(V)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(db)
	aQ = c - U*10000
	aR = 65535
	aS = 100
	aT = base.I32_div_u_s(aQ&aR, aS)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(V)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dc)
	dd = int32(*(*uint16)(unsafe.Add(a, uint32((aQ-aT*aS)&aR<<(uint(V)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dd)
	f = b + 6
	goto c
Y:
	if uint32(c) <= 99 {
		goto aa
	}
	aK = c & 65535
	T = base.I32_div_u_s(aK, int32(100))
	if uint32(c) <= 999 {
		goto ab
	}
	aL = 1
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(aL)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c6)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32((c-T*100)&65535<<(uint(aL)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(c7)
	f = b + 4
	goto c
aa:
	if !(uint32(c) <= 9) {
		c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c2)
		f = b + 2
		goto c
	}
	c1 = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c1)
	f = b + 1
	goto c
ab:
	c3 = T | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c3)
	c4 = base.I32_rem_u_s(aK, int32(100))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<1)+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(c5)
	f = b + 3
	goto c
Z:
	c8 = U | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c8)
	aM = base.I32_rem_u_s(c, int32(10000))
	aN = 100
	aO = base.I32_div_u_s(aM, aN)
	aP = 1
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(aP)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(c9)
	da = int32(*(*uint16)(unsafe.Add(a, uint32((aM-aO*aN)&65535<<(uint(aP)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(da)
	f = b + 5
	goto c
W:
	W = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		B = 1
		di = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(B)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(di)
		a1 = c - W*1000000
		a2 = 10000
		a3 = base.I32_div_u_s(a1, a2)
		dj = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(B)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dj)
		a4 = a1 - a3*a2
		a5 = 65535
		a6 = 100
		a7 = base.I32_div_u_s(a4&a5, a6)
		dk = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(B)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dk)
		dl = int32(*(*uint16)(unsafe.Add(a, uint32((a4-a7*a6)&a5<<(uint(B)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dl)
		f = b + 8
		goto c
	}
	de = W + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(de)
	aU = base.I32_rem_u_s(c, int32(1000000))
	aV = 10000
	aW = base.I32_div_u_s(aU, aV)
	X = 1
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(X)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(df)
	aX = aU - aW*aV
	aY = 65535
	aZ = 100
	a0 = base.I32_div_u_s(aX&aY, aZ)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(X)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dg)
	dh = int32(*(*uint16)(unsafe.Add(a, uint32((aX-a0*aZ)&aY<<(uint(X)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(dh)
	f = b + 7
	goto c
X:
	dm = Y | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dm)
	a8 = base.I32_rem_u_s(c, int32(100000000))
	a9 = 1000000
	ba = base.I32_div_u_s(a8, a9)
	C = 1
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(C)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dn)
	bb = a8 - ba*a9
	bc = 10000
	bd = base.I32_div_u_s(bb, bc)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<(uint(C)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(do)
	be = bb - bd*bc
	bf = 65535
	bg = 100
	bh = base.I32_div_u_s(be&bf, bg)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(C)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32((be-bh*bg)&bf<<(uint(C)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(dq)
	f = b + 9
	goto c
r:
	k = b
	ax = h
	goto v
s:
	if uint32(d) <= 9999 {
		goto ac
	}
	aa = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto ad
	}
	ab = 1
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(ab)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dG)
	by = d - aa*10000
	bz = 65535
	bA = 100
	bB = base.I32_div_u_s(by&bz, bA)
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<(uint(ab)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dH)
	dI = int32(*(*uint16)(unsafe.Add(a, uint32((by-bB*bA)&bz<<(uint(ab)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dI)
	g = b + 6
	goto b
ac:
	if uint32(d) <= 99 {
		goto ae
	}
	bs = d & 65535
	Z = base.I32_div_u_s(bs, int32(100))
	if uint32(d) <= 999 {
		goto af
	}
	bt = 1
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(bt)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dB)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32((d-Z*100)&65535<<(uint(bt)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dC)
	g = b + 4
	goto b
ae:
	if !(uint32(d) <= 9) {
		dx = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dx)
		g = b + 2
		goto b
	}
	dw = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dw)
	g = b + 1
	goto b
af:
	dy = Z | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dy)
	dz = base.I32_rem_u_s(bs, int32(100))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz<<1)+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dA)
	g = b + 3
	goto b
ad:
	dD = aa | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dD)
	bu = base.I32_rem_u_s(d, int32(10000))
	bv = 100
	bw = base.I32_div_u_s(bu, bv)
	bx = 1
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<(uint(bx)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dE)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32((bu-bw*bv)&65535<<(uint(bx)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dF)
	g = b + 5
	goto b
t:
	ac = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		D = 1
		dN = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(D)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dN)
		bJ = d - ac*1000000
		bK = 10000
		bL = base.I32_div_u_s(bJ, bK)
		dO = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<(uint(D)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dO)
		bM = bJ - bL*bK
		bN = 65535
		bO = 100
		bP = base.I32_div_u_s(bM&bN, bO)
		dP = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<(uint(D)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dP)
		dQ = int32(*(*uint16)(unsafe.Add(a, uint32((bM-bP*bO)&bN<<(uint(D)%32))+uint32(_consts[35]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dQ)
		g = b + 8
		goto b
	}
	dJ = ac + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dJ)
	bC = base.I32_rem_u_s(d, int32(1000000))
	bD = 10000
	bE = base.I32_div_u_s(bC, bD)
	ad = 1
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<(uint(ad)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dK)
	bF = bC - bE*bD
	bG = 65535
	bH = 100
	bI = base.I32_div_u_s(bF&bG, bH)
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<(uint(ad)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dL)
	dM = int32(*(*uint16)(unsafe.Add(a, uint32((bF-bI*bH)&bG<<(uint(ad)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(dM)
	g = b + 7
	goto b
u:
	dR = ae | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dR)
	bQ = base.I32_rem_u_s(d, int32(100000000))
	bR = 1000000
	bS = base.I32_div_u_s(bQ, bR)
	E = 1
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<(uint(E)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dS)
	bT = bQ - bS*bR
	bU = 10000
	bV = base.I32_div_u_s(bT, bU)
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<(uint(E)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dT)
	bW = bT - bV*bU
	bX = 65535
	bY = 100
	bZ = base.I32_div_u_s(bW&bX, bY)
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<(uint(E)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(dU)
	dV = int32(*(*uint16)(unsafe.Add(a, uint32((bW-bZ*bY)&bX<<(uint(E)%32))+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(dV)
	g = b + 9
	goto b
w:
	if h == 0 {
		goto ag
	}
	af = j
ah:
	d7 = 46
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(d7)
	d8 = base.I32_rem_u_s(l, int32(100000000))
	F = af + 1
	ah = d8
	goto f
ag:
	d6 = 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(d6)
	af = j + 1
	goto ah
y:
	eb = cn + 48
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(eb)
	I = G + 1
	goto z
A:
	ec = cq + 48
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ec)
	n = I + 1
	goto B
C:
	cs = 100000
	ct = base.I32_rem_u_s(x, cs)
	if ak&base.B2i32(uint32(x) < uint32(cs)) == 0 {
		am = n
		cu = ct
		goto F
	}
	J = n
	y = ct
	cv = 1
	goto G
D:
	ed = 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ed)
	al = n + 1
	goto E
H:
	ei = cx + 48
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ei)
	L = J + 1
	goto I
J:
	ej = cA + 48
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ej)
	o = L + 1
	goto K
L:
	cB = 100
	cC = base.I32_rem_u_s(ar, cB)
	if aq&base.B2i32(uint32(ar) < uint32(cB)) == 0 {
		at = o
		cD = cC
		goto O
	}
	N = o
	z = cC
	cE = 1
	goto P
M:
	ek = 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ek)
	as = o + 1
	goto N
Q:
	ep = cF + 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ep)
	cH = N + 1
	goto R
}
func Fn7548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, er, c, es, et, eu, aK, aL, aM, aN, i, ev, b3, aO, b4, ew int32
	var aP, ex, d, A, ey, l, ez, e, eA, b5, n, b6, b7, b8, eB, b9 int32
	var ca, B, o, cb, p, C, eC, aQ, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, f, cc, j, cd, eN, eO, ce, aR, aS, aT, cf, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, cg, eX, D, E, aU, ch, aV, eY, F, aW, G int32
	var aX, eZ, H, ci, e0, cj, e1, aY, I, ck, J, K, cl, cm, aZ, e2 int32
	var L, cn, e3, co, e4, a0, a1, e5, N, O, cp, cq, cr, e6, cs, a2 int32
	var a3, q, e7, ct, a4, e8, cu, e9, cv, cw, cx, cy, cz, P, cA, a5 int32
	var r, cB, cC, a6, cD, cE, cF, cG, cH, fa, cI, cJ, fb, cK, fc, a7 int32
	var a8, fd, fe, ff, cL, fg, Q, R, a9, cM, ba, fh, S, bb, T, bc int32
	var fi, U, cN, fj, cO, fk, bd, V, cP, W, X, cQ, cR, be, fl, Y int32
	var cS, fm, cT, fn, bf, bg, fo, Z, aa, cU, cV, cW, fp, cX, bh, bi int32
	var s, fq, cY, bj, fr, bk, cZ, c0, c1, c2, bl, bm, c3, h, c4, c5 int32
	var c6, bn, t, c7, c8, bo, c9, da, db, dc, dd, fs, de, df, ft, dg int32
	var fu, bp, bq, fv, fw, dh, fx, fy, di, fz, ab, ac, br, dj, bs, fA int32
	var ad, bt, ae, bu, fB, af, dk, fC, dl, fD, bv, ag, dm, ah, ai, dn int32
	var do, bw, fE, aj, dp, fF, dq, fG, bx, by, fH, ak, al, dr, ds, dt int32
	var fI, du, bz, bA, u, fJ, dv, bB, fK, dw, v, dx, am, k, dy, dz int32
	var bC, dA, dB, dC, dD, dE, fL, dF, dG, fM, dH, fN, bD, bE, fO, fP int32
	var fQ, fR, dI, fS, an, ao, bF, dJ, bG, fT, ap, bH, aq, bI, fU, ar int32
	var dK, fV, dL, fW, bJ, as, dM, at, au, dN, dO, bK, fX, av, dP, fY int32
	var dQ, fZ, bL, bM, f0, aw, ax, dR, dS, dT, f1, dU, bN, bO, w, f2 int32
	var dV, bP, f3, dW, dX, dY, f4, f5, f6, dZ, f7, ay, az, bQ, d0, bR int32
	var f8, aA, bS, aB, bT, f9, aC, d1, ga, d2, gb, bU, aD, d3, aE, aF int32
	var d4, d5, bV, gc, aG, d6, gd, d7, ge, bW, bX, gf, aH, aI, d8, d9 int32
	var ea, gg, eb, bY, bZ, x, gh, ec, b0, gi, ed, ee, gj, ef, gk, g int32
	var gl, gm, eg, b1, gn, gp, eh, gq, aJ, gr int32
	var gs, y, ei, ej, ek, el, em, gt, gu, en, eo, ep, b2, gv, gw, gx int64
	var gy, eq, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO int64
	z = 0
	er = m.G0
	c = er - 208
	m.G0 = c
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	gs = *(*int64)(unsafe.Add(a, uint32(es-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+204)) = uint32(gs)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l0 + 12
	et = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = et
	m.StepsLeft = b - 1
	eu = Fn10925(m, l0, c+204, 3, 25524808, 25524800)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		b1 = z
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+204))
	y = *(*int64)(unsafe.Add(a, uint32(aK+120)))
	if y&-4294967296 == -523986010112 {
		goto H
	}
	aL = base.I32_wrap_i64(int64(uint64(y)>>40)) & 3
	aM = base.I32_wrap_i64(int64(uint64(y)>>42))&15 - 1
	aN = base.I32_wrap_i64(int64(uint64(y) >> 32))
	i = base.I32_wrap_i64(y)
I:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | b3
	aO = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b4 = aK + 16
	ei = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[25])))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ex
	ej = -489626271744
	if ei&-4294967296 == -523986010112 {
		goto J
	}
	ek = ei&4294967295 | ej
K:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ek
	d = c + 40
	el = *(*int64)(unsafe.Add(a, uint32(aK+24)))
	if el&-4294967296 != -523986010112 {
		goto L
	}
	A = 0
M:
	ey = *(*int32)(unsafe.Add(a, uint32(aP)+316))
	if A == ey {
		goto N
	}
	if A == 0 {
		g = z
		goto a
	}
	cu = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cu
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)+1304))
	cv = e9
	cw = cu
	eq = base.I64_extend_i32_u(A) | -489626271744
	cx = aO
O:
	cy = 4
	cz = cx + cw<<(uint(cy)%32)
	*(*int32)(unsafe.Add(a, uint32(cz-8))) = cv
	*(*int64)(unsafe.Add(a, uint32(cz-16))) = eq
	P = 0
	cA = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(cA)%32))+uint32(_consts[56])))
	r = aL | cy
	if uint32(r) <= uint32(cA) {
		goto P
	}
	if uint32(r) < 1073741823 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fa + cI
	cJ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, cJ)
	a = m.M
	b = m.StepsLeft
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fb - cI
	a8 = cJ
Q:
	if a8 == 0 {
		g = P
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[25])))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+1740))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cL == fg {
		goto R
	}
	cY = cL
S:
	bj = cY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	if bj == 0 {
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bk = 4
	cZ = fr + bj<<(uint(bk)%32)
	c0 = 8
	*(*int32)(unsafe.Add(a, uint32(cZ-c0))) = ff
	c1 = 16
	*(*int64)(unsafe.Add(a, uint32(cZ-c1))) = base.I64_extend_i32_u(a8) | -489626271744
	c2 = 240
	bl = P
	bm = -40
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[57])))
	switch c3 - 2 {
	case 0:
		h = i
		goto b
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 9:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585902
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eh = 0
	gq = m.G0
	aJ = gq - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eh
	m.StepsLeft = b - 1
	gr = Fn10873(m, 8584077, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gr
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601144
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+196))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	m.G0 = c + 208
	m.StepsLeft = b
	return b1
H:
	aL = 1
	aM = 255
	aN = 34
	i = 572662306
	goto I
J:
	ek = ej
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	gl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	eg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eg == aO {
		b1 = g
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	b1 = g
	goto n
L:
	A = base.I32_wrap_i64(el)
	goto M
N:
	em = *(*int64)(unsafe.Add(a, uint32(b4)))
	if em&-4294967296 != -523986010112 {
		goto ae
	}
	l = 0
af:
	ez = m.G0
	e = ez - 80
	m.G0 = e
	eA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b5&64 != 0 {
		goto ag
	}
	n = eA
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b5&1024 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b6
	if n != 0 {
		goto aj
	}
	b8 = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = b8
	gu = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gu
	m.StepsLeft = b - 1
	Fn7590(m, e+52, e+24)
	a = m.M
	b = m.StepsLeft
al:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if eB == 0 {
		goto am
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+60)))
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(b9)
	en = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = en
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = en
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(b9)
	m.StepsLeft = b - 1
	ca = Fn7591(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 80
	if ca == 0 {
		g = z
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+204))
	eo = base.I64_extend_i32_u(ca) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eo
	o = 1
	cb = B + 24
	ep = *(*int64)(unsafe.Add(a, uint32(cb)))
	if uint64(ep) < 18446743571198377984 {
		goto h
	}
	p = base.I32_wrap_i64(ep)
	C = p & -1048576
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if eC != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+32))
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if eD == 0 {
		goto h
	}
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(eE)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto h
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if eF == 1 {
		goto an
	}
ao:
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, eK, p, eM)
	a = m.M
	b = m.StepsLeft
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = b2
	if uint64(b2) < 18446743571198377984 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2)&-1048576)))
	if f == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if cc != B {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(o) < uint32(j) {
		goto ap
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ce = eO + j
	if uint32(ce) < uint32(o) {
		goto o
	}
	aR = 2
	aS = ce
aq:
	if uint32(o) < uint32(j) {
		goto ar
	}
	aT = j
as:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aT
	if uint32(aR) < uint32(aS) {
		goto at
	}
	cf = aR
au:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = cf - aT
av:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[25])))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+1304))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cg == eX {
		goto aw
	}
	ct = cg
ax:
	a4 = ct + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a4
	if a4 == 0 {
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cv = eW
	cw = a4
	eq = eo
	cx = e8
	goto O
ae:
	l = base.I32_wrap_i64(em)
	goto af
ag:
	n = l + 8
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b6
	if n != 0 {
		goto ay
	}
	b7 = 1
az:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = b7
	gt = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gt
	m.StepsLeft = b - 1
	Fn5128(m, e+52, e+32)
	a = m.M
	b = m.StepsLeft
	goto al
ay:
	b7 = n
	goto az
aj:
	b8 = n
	goto ak
am:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+68))
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+172)))
	if eH != eJ {
		goto h
	}
	goto ao
aA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto av
o:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if eP != 1 {
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if eQ != 0 {
		goto f
	}
	if cc != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = B
	eS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(eS) < uint32(eT) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto f
ap:
	cd = 2
	if uint32(cd) < uint32(j) {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aR = cd
	aS = eN + j
	goto aq
ar:
	aT = o
	goto as
at:
	cf = aS
	goto au
aB:
	m.StepsLeft = b - 1
	eR = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto aA
	}
	goto aC
aw:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == c+64 {
		goto aD
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto aE
	}
	if uint32(E) <= 67108863 {
		goto aF
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV&1 != 0 {
		goto aG
	}
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+74)) = uint8(eY)
	q = 0
i:
	if q == 0 {
		g = z
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = e7
	goto ax
p:
	aW = F << 4
	m.StepsLeft = b - 1
	G = Fn1061(m, aW)
	a = m.M
	b = m.StepsLeft
	if c+64 == D {
		goto aH
	}
	if G == 0 {
		goto aI
	}
	a0 = D
	a1 = G
aJ:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e5 == 0 {
		goto aK
	}
	N = a1
	O = a0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = gy
	cp = 16
	cq = O + cp
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cq) < uint32(cr+e6<<4) {
		N = N + cp
		O = cq
		goto aL
	}
	cs = cr
aM:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	a2 = a1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	a3 = 1
y:
	q = a3
	goto i
aD:
	F = 16
	goto p
aE:
	F = 1
	goto p
aF:
	aU = 1
	ch = E << 5
	F = E<<(uint(aU)%32) | base.B2i32(15 < uint32(aU<<(uint(0-base.I32_clz(ch-aU))%32)-ch))
	goto p
aG:
	m.StepsLeft = b - 1
	Fn6732(m, aV&-2)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto i
aH:
	if G == 0 {
		goto aN
	}
	aY = D
	I = G
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ck == 0 {
		a2 = I
		goto x
	}
	J = I
	K = aY
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(J))) = gw
	cl = 16
	cm = K + cl
	if uint32(cm) < uint32(aY+ck<<4) {
		J = J + cl
		K = cm
		goto aP
	}
	a2 = I
	goto x
aN:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&1 == 0 {
		goto aQ
	}
	H = 0
	ci = aX & -2
	e0 = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	m.StepsLeft = b - 1
	cj = Fn5610(m, e0, H, aW, H, ci)
	a = m.M
	b = m.StepsLeft
	if cj == H {
		a3 = H
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = e1
	I = cj
	goto aO
aQ:
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+73)) = uint8(eZ)
	q = 0
	goto i
aI:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ&1 == 0 {
		goto aR
	}
	L = 0
	cn = aZ & -2
	e3 = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	m.StepsLeft = b - 1
	co = Fn5610(m, e3, L, aW, L, cn)
	a = m.M
	b = m.StepsLeft
	if co == L {
		a3 = L
		goto y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = e4
	a1 = co
	goto aJ
aR:
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+73)) = uint8(e2)
	q = 0
	goto i
aK:
	cs = a0
	goto aM
q:
	a8 = a7
	goto Q
c:
	m.StepsLeft = b - 1
	fc = Fn5977(m, l0, a5, r, P)
	a = m.M
	b = m.StepsLeft
	a7 = fc
	goto q
aS:
	cK = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[58])))
	if cK != 0 {
		a7 = cK
		goto q
	}
	goto c
P:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[10])))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if r == 1 {
		goto aT
	}
	if base.I32_extend8_s(a6) < 0 {
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[59]))))
	if cD == 255 {
		goto c
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(a5)+1)))
	if cE < 0 {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[59]))))
	if cF == 255 {
		goto c
	}
	cG = cC + cD<<8 + cF<<2
aU:
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH == 0 {
		goto c
	}
	a7 = cH
	goto q
aT:
	cG = cC + a6<<2 + 16384
	goto aU
R:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q == c+64 {
		goto aV
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		goto aW
	}
	if uint32(R) <= 67108863 {
		goto aX
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&1 != 0 {
		goto aY
	}
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+74)) = uint8(fh)
	s = 0
j:
	if s == 0 {
		g = P
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cY = fq
	goto S
r:
	bb = S << 4
	m.StepsLeft = b - 1
	T = Fn1061(m, bb)
	a = m.M
	b = m.StepsLeft
	if c+64 == Q {
		goto aZ
	}
	if T == 0 {
		goto a0
	}
	bf = Q
	bg = T
a1:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fo == 0 {
		goto a2
	}
	Z = bg
	aa = bf
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = gC
	cU = 16
	cV = aa + cU
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cV) < uint32(cW+fp<<4) {
		Z = Z + cU
		aa = cV
		goto a3
	}
	cX = cW
a4:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	bh = bg
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh
	bi = 1
A:
	s = bi
	goto j
aV:
	S = 16
	goto r
aW:
	S = 1
	goto r
aX:
	a9 = 1
	cM = R << 5
	S = R<<(uint(a9)%32) | base.B2i32(15 < uint32(a9<<(uint(0-base.I32_clz(cM-a9))%32)-cM))
	goto r
aY:
	m.StepsLeft = b - 1
	Fn6732(m, ba&-2)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto j
aZ:
	if T == 0 {
		goto a5
	}
	bd = Q
	V = T
a6:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP == 0 {
		bh = V
		goto z
	}
	W = V
	X = bd
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(W))) = gA
	cQ = 16
	cR = X + cQ
	if uint32(cR) < uint32(bd+cP<<4) {
		W = W + cQ
		X = cR
		goto a7
	}
	bh = V
	goto z
a5:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&1 == 0 {
		goto a8
	}
	U = 0
	cN = bc & -2
	fj = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	m.StepsLeft = b - 1
	cO = Fn5610(m, fj, U, bb, U, cN)
	a = m.M
	b = m.StepsLeft
	if cO == U {
		bi = U
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = fk
	V = cO
	goto a6
a8:
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+73)) = uint8(fi)
	s = 0
	goto j
a0:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be&1 == 0 {
		goto a9
	}
	Y = 0
	cS = be & -2
	fm = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	m.StepsLeft = b - 1
	cT = Fn5610(m, fm, Y, bb, Y, cS)
	a = m.M
	b = m.StepsLeft
	if cT == Y {
		bi = Y
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = fn
	bg = cT
	goto a1
a9:
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+73)) = uint8(fl)
	s = 0
	goto j
a2:
	cX = bf
	goto a4
ba:
	if 0 <= base.I32_extend8_s(aM) {
		goto bb
	}
bc:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ee
	gj = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(gj)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	ef = Fn5438(m, l0, d, c+8)
	a = m.M
	b = m.StepsLeft
	if ef == ee {
		g = v
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(gk-16))) = base.I64_extend_i32_u(ef) | -498216206336
	g = 1
	goto a
b:
	c4 = int32(uint32(h)>>1) & 7
	if 5 <= uint32(c4) {
		goto ad
	}
	c5 = 2
	c6 = c4 << (uint(c5) % 32)
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[60])))
	t = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[61])))
	if uint32(t) <= uint32(c5) {
		goto bd
	}
	if uint32(t) < 1073741823 {
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	de = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fs + de
	df = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, df)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ft - de
	bq = df
be:
	if bq == 0 {
		g = bl
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[25])))
	dh = c3 << 2
	fx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[62])))
	fy = *(*int32)(unsafe.Add(a, uint32(fw+fx)))
	di = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if di == fz {
		goto bf
	}
	dv = di
bg:
	bB = dv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bB
	if bB == 0 {
		goto g
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dw = fK + bB<<4
	*(*int32)(unsafe.Add(a, uint32(dw-8))) = fy
	*(*int64)(unsafe.Add(a, uint32(dw-16))) = base.I64_extend_i32_u(bq) | -489626271744
	v = 0
	dx = h & 1
	if dx != 0 {
		goto bh
	}
	am = 8468080
bi:
	if dx != 0 {
		goto bj
	}
	k = 4
bk:
	if uint32(k) <= 2 {
		goto bl
	}
	if uint32(k) < 1073741823 {
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fL + dF
	dG = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dG)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fM - dF
	bE = dG
bm:
	if bE == 0 {
		g = v
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[25])))
	fQ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[63])))
	fR = *(*int32)(unsafe.Add(a, uint32(fP+fQ)))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dI == fS {
		goto bn
	}
	dV = dI
bo:
	bP = dV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bP
	if bP == 0 {
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dW = 4
	dX = f3 + bP<<(uint(dW)%32)
	*(*int32)(unsafe.Add(a, uint32(dX-8))) = fR
	*(*int64)(unsafe.Add(a, uint32(dX-16))) = base.I64_extend_i32_u(bE) | -489626271744
	dY = bm + dW
	if dY != 0 {
		bl = v
		bm = dY
		goto T
	}
	goto ba
U:
	h = int32(uint32(i&c2) >> (uint(bk) % 32))
	goto b
ac:
	h = int32(uint32(aN&c2) >> (uint(bk) % 32))
	goto b
ab:
	h = aN
	goto b
aa:
	h = int32(uint32(i) >> 28)
	goto b
Z:
	h = int32(uint32(i) >> 24)
	goto b
Y:
	h = int32(uint32(i) >> 20)
	goto b
X:
	h = int32(uint32(i) >> (uint(c1) % 32))
	goto b
W:
	h = int32(uint32(i) >> 12)
	goto b
V:
	h = int32(uint32(i) >> (uint(c0) % 32))
	goto b
s:
	bq = bp
	goto be
d:
	m.StepsLeft = b - 1
	fu = Fn5977(m, l0, bn, t, 0)
	a = m.M
	b = m.StepsLeft
	bp = fu
	goto s
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[58])))
	if dg != 0 {
		bp = dg
		goto s
	}
	goto d
bd:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto bp
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[10])))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if t == 1 {
		goto bq
	}
	if base.I32_extend8_s(bo) < 0 {
		goto d
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[59]))))
	if c9 == 255 {
		goto d
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(bn)+1)))
	if da < 0 {
		goto d
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[59]))))
	if db == 255 {
		goto d
	}
	dc = c8 + c9<<8 + db<<2
br:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd == 0 {
		goto d
	}
	bp = dd
	goto s
bq:
	dc = c8 + bo<<2 + 16384
	goto br
bf:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == c+64 {
		goto bs
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == 0 {
		goto bt
	}
	if uint32(ac) <= 67108863 {
		goto bu
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&1 != 0 {
		goto bv
	}
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+74)) = uint8(fA)
	u = 0
k:
	if u == 0 {
		g = bl
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dv = fJ
	goto bg
t:
	bt = ad << 4
	m.StepsLeft = b - 1
	ae = Fn1061(m, bt)
	a = m.M
	b = m.StepsLeft
	if c+64 == ab {
		goto bw
	}
	if ae == 0 {
		goto bx
	}
	bx = ab
	by = ae
by:
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fH == 0 {
		goto bz
	}
	ak = by
	al = bx
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = gG
	dr = 16
	ds = al + dr
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ds) < uint32(dt+fI<<4) {
		ak = ak + dr
		al = ds
		goto bA
	}
	du = dt
bB:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	bz = by
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bz
	bA = 1
C:
	u = bA
	goto k
bs:
	ad = 16
	goto t
bt:
	ad = 1
	goto t
bu:
	br = 1
	dj = ac << 5
	ad = ac<<(uint(br)%32) | base.B2i32(15 < uint32(br<<(uint(0-base.I32_clz(dj-br))%32)-dj))
	goto t
bv:
	m.StepsLeft = b - 1
	Fn6732(m, bs&-2)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto k
bw:
	if ae == 0 {
		goto bC
	}
	bv = ab
	ag = ae
bD:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm == 0 {
		bz = ag
		goto B
	}
	ah = ag
	ai = bv
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = gE
	dn = 16
	do = ai + dn
	if uint32(do) < uint32(bv+dm<<4) {
		ah = ah + dn
		ai = do
		goto bE
	}
	bz = ag
	goto B
bC:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu&1 == 0 {
		goto bF
	}
	af = 0
	dk = bu & -2
	fC = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	m.StepsLeft = b - 1
	dl = Fn5610(m, fC, af, bt, af, dk)
	a = m.M
	b = m.StepsLeft
	if dl == af {
		bA = af
		goto C
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = fD
	ag = dl
	goto bD
bF:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+73)) = uint8(fB)
	u = 0
	goto k
bx:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&1 == 0 {
		goto bG
	}
	aj = 0
	dp = bw & -2
	fF = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	m.StepsLeft = b - 1
	dq = Fn5610(m, fF, aj, bt, aj, dp)
	a = m.M
	b = m.StepsLeft
	if dq == aj {
		bA = aj
		goto C
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = fG
	by = dq
	goto by
bG:
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+73)) = uint8(fE)
	u = 0
	goto k
bz:
	du = bx
	goto bB
bh:
	am = 8431056
	goto bi
bj:
	k = 6
	goto bk
u:
	bE = bD
	goto bm
e:
	m.StepsLeft = b - 1
	fN = Fn5977(m, l0, am, k, 0)
	a = m.M
	b = m.StepsLeft
	bD = fN
	goto u
bH:
	dH = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	if dH != 0 {
		bD = dH
		goto u
	}
	goto e
bl:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto bH
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[10])))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if k == 1 {
		goto bI
	}
	if base.I32_extend8_s(bC) < 0 {
		goto e
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[59]))))
	if dA == 255 {
		goto e
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(am)+1)))
	if dB < 0 {
		goto e
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[59]))))
	if dC == 255 {
		goto e
	}
	dD = dz + dA<<8 + dC<<2
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE == 0 {
		goto e
	}
	bD = dE
	goto u
bI:
	dD = dz + bC<<2 + 16384
	goto bJ
bn:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an == c+64 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao == 0 {
		goto bL
	}
	if uint32(ao) <= 67108863 {
		goto bM
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&1 != 0 {
		goto bN
	}
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+74)) = uint8(fT)
	w = 0
l:
	if w == 0 {
		g = v
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dV = f2
	goto bo
v:
	bH = ap << 4
	m.StepsLeft = b - 1
	aq = Fn1061(m, bH)
	a = m.M
	b = m.StepsLeft
	if c+64 == an {
		goto bO
	}
	if aq == 0 {
		goto bP
	}
	bL = an
	bM = aq
bQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f0 == 0 {
		goto bR
	}
	aw = bM
	ax = bL
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = gK
	dR = 16
	dS = ax + dR
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dS) < uint32(dT+f1<<4) {
		aw = aw + dR
		ax = dS
		goto bS
	}
	dU = dT
bT:
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
	bN = bM
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	bO = 1
E:
	w = bO
	goto l
bK:
	ap = 16
	goto v
bL:
	ap = 1
	goto v
bM:
	bF = 1
	dJ = ao << 5
	ap = ao<<(uint(bF)%32) | base.B2i32(15 < uint32(bF<<(uint(0-base.I32_clz(dJ-bF))%32)-dJ))
	goto v
bN:
	m.StepsLeft = b - 1
	Fn6732(m, bG&-2)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto l
bO:
	if aq == 0 {
		goto bU
	}
	bJ = an
	as = aq
bV:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dM == 0 {
		bN = as
		goto D
	}
	at = as
	au = bJ
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(at))) = gI
	dN = 16
	dO = au + dN
	if uint32(dO) < uint32(bJ+dM<<4) {
		at = at + dN
		au = dO
		goto bW
	}
	bN = as
	goto D
bU:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI&1 == 0 {
		goto bX
	}
	ar = 0
	dK = bI & -2
	fV = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	m.StepsLeft = b - 1
	dL = Fn5610(m, fV, ar, bH, ar, dK)
	a = m.M
	b = m.StepsLeft
	if dL == ar {
		bO = ar
		goto E
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = fW
	as = dL
	goto bV
bX:
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+73)) = uint8(fU)
	w = 0
	goto l
bP:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK&1 == 0 {
		goto bY
	}
	av = 0
	dP = bK & -2
	fY = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	m.StepsLeft = b - 1
	dQ = Fn5610(m, fY, av, bH, av, dP)
	a = m.M
	b = m.StepsLeft
	if dQ == av {
		bO = av
		goto E
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = fZ
	bM = dQ
	goto bQ
bY:
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+73)) = uint8(fX)
	w = 0
	goto l
bR:
	dU = bL
	goto bT
bb:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[25])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+616))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dZ == f7 {
		goto bZ
	}
	ec = dZ
b0:
	b0 = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0
	if b0 == 0 {
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ed = gi + b0<<4
	*(*int32)(unsafe.Add(a, uint32(ed-8))) = f6
	*(*int64)(unsafe.Add(a, uint32(ed-16))) = base.I64_extend_i32_u(aM)&255 | -541165879296
	goto bc
bZ:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay == c+64 {
		goto b1
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az == 0 {
		goto b2
	}
	if uint32(az) <= 67108863 {
		goto b3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR&1 != 0 {
		goto b4
	}
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+74)) = uint8(f8)
	x = 0
m:
	if x == 0 {
		g = v
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ec = gh
	goto b0
w:
	bS = aA << 4
	m.StepsLeft = b - 1
	aB = Fn1061(m, bS)
	a = m.M
	b = m.StepsLeft
	if c+64 == ay {
		goto b5
	}
	if aB == 0 {
		goto b6
	}
	bW = ay
	bX = aB
b7:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gf == 0 {
		goto b8
	}
	aH = bX
	aI = bW
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = gO
	d8 = 16
	d9 = aI + d8
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(d9) < uint32(ea+gg<<4) {
		aH = aH + d8
		aI = d9
		goto b9
	}
	eb = ea
ca:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	bY = bX
F:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bY
	bZ = 1
G:
	x = bZ
	goto m
b1:
	aA = 16
	goto w
b2:
	aA = 1
	goto w
b3:
	bQ = 1
	d0 = az << 5
	aA = az<<(uint(bQ)%32) | base.B2i32(15 < uint32(bQ<<(uint(0-base.I32_clz(d0-bQ))%32)-d0))
	goto w
b4:
	m.StepsLeft = b - 1
	Fn6732(m, bR&-2)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto m
b5:
	if aB == 0 {
		goto cb
	}
	bU = ay
	aD = aB
cc:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d3 == 0 {
		bY = aD
		goto F
	}
	aE = aD
	aF = bU
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = gM
	d4 = 16
	d5 = aF + d4
	if uint32(d5) < uint32(bU+d3<<4) {
		aE = aE + d4
		aF = d5
		goto cd
	}
	bY = aD
	goto F
cb:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT&1 == 0 {
		goto ce
	}
	aC = 0
	d1 = bT & -2
	ga = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	m.StepsLeft = b - 1
	d2 = Fn5610(m, ga, aC, bS, aC, d1)
	a = m.M
	b = m.StepsLeft
	if d2 == aC {
		bZ = aC
		goto G
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = gb
	aD = d2
	goto cc
ce:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+73)) = uint8(f9)
	x = 0
	goto m
b6:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV&1 == 0 {
		goto cf
	}
	aG = 0
	d6 = bV & -2
	gd = *(*int32)(unsafe.Add(a, uint32(d6)+112))
	m.StepsLeft = b - 1
	d7 = Fn5610(m, gd, aG, bS, aG, d6)
	a = m.M
	b = m.StepsLeft
	if d7 == aG {
		bZ = aG
		goto G
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = ge
	bX = d7
	goto b7
cf:
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(bV)+73)) = uint8(gc)
	x = 0
	goto m
b8:
	eb = bW
	goto ca
}
func Fn7590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var x, a3, f, u, g, a4, Q, R, y, z, A, a5, S, B, T, U int32
	var C, D, V, a6, W, X, Y, Z, aa, ab, i, j, a7, ac, a8, ad int32
	var a9, ae, ba, af, bb, bc, bd, be, ag, ah, bf, ai, E, F, G, bg int32
	var aj, H, ak, al, I, J, am, bh, an, ao, ap, aq, ar, as, k, l int32
	var bi, at, bj, au, bk, av, bl, aw, bm, bn, bo, bp, ax, ay, az, q int32
	var e, bq, br, bs, bt, bu, aA, aB, K, aC, L, aD, aE, N, O, aF int32
	var bv, aG, aH, aI, aJ, aK, aL, n, o, bw, aM, bx, aN, by, aO, bz int32
	var aP, bA, bB, bC, bD, aQ, aR, d, c, aS, bE, bF, bG, bH, aT, aU int32
	var bI, bJ, aV, aW, aX, bK, bL, bM, bN, aY, aZ, h, bO, a0, bP int32
	var v, w, p, r, P, a1, t, s, bQ, a2 int64
	x = 0
	a3 = m.G0
	f = a3 - 16
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	w = int64(uint64(v) >> 32)
	u = base.I32_wrap_i64(w)
	g = base.I32_wrap_i64(v)
	if w != 2 {
		goto d
	}
	if uint64(v) < 8589934592 {
		goto c
	}
	y = 2
e:
	z = y << 1
	A = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(A+g))))
	if 26 <= uint32((a5-97)&65535) {
		goto c
	}
	S = A + 2
	if z != S {
		A = S
		goto f
	}
	B = z - 2
	T = 14
	if B&T == T {
		goto g
	}
	U = 1
	C = g
	D = f
	V = 0 - (int32(uint32(B)>>(uint(U)%32))+U)&7
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(a6)
	W = 1
	X = D + W
	Y = C + 2
	Z = V + W
	if Z != 0 {
		C = Y
		D = X
		V = Z
		goto h
	}
	aa = Y
	ab = X
i:
	if 14 <= uint32(B) {
		goto j
	}
k:
	ah = y + base.B2i32(w != 2)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u - ah
	az = ah
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + az<<1
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = int64(uint64(p) >> 32)
	q = base.I32_wrap_i64(r)
	e = base.I32_wrap_i64(p)
	if p&-4294967296 != 17179869184 {
		goto m
	}
n:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if 25 < uint32((br-65)&65535) {
		d = e
		c = q
		t = p
		s = r
		goto b
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if 25 < uint32((bs-97)&65535) {
		d = e
		c = q
		t = p
		s = r
		goto b
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 25 < uint32((bt-97)&65535) {
		d = e
		c = q
		t = p
		s = r
		goto b
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if 25 < uint32((bu-97)&65535) {
		d = e
		c = q
		t = p
		s = r
		goto b
	}
	aA = f | 3
	aB = 4
	if uint32(aB) <= uint32(q) {
		goto o
	}
	K = q
p:
	aC = K << 1
	L = aC - 2
	aD = 14
	if L&aD == aD {
		goto q
	}
	aE = 1
	N = e
	O = aA
	aF = (int32(uint32(L)>>(uint(aE)%32)) + aE) & 7
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bv)
	aG = 1
	aH = O + aG
	aI = N + 2
	aJ = aF - aG
	if aJ != 0 {
		N = aI
		O = aH
		aF = aJ
		goto r
	}
	aK = aI
	aL = aH
s:
	if 14 <= uint32(L) {
		goto t
	}
u:
	aR = K + base.B2i32(r != 4)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q - aR
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + aR<<1
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	a1 = int64(uint64(P) >> 32)
	d = base.I32_wrap_i64(P)
	c = base.I32_wrap_i64(a1)
	t = P
	s = a1
b:
	if s != 2 {
		goto v
	}
w:
	if uint32(c) < 2 {
		h = c
		goto a
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 25 < uint32((bE-65)&65535) {
		h = c
		goto a
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if 25 < uint32((bF-65)&65535) {
		h = c
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bH)
	aT = c - 2
	if uint32(aT) <= uint32(c) {
		goto x
	}
	aU = 0
y:
	h = aU - base.B2i32(c != 2)
a:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bO)
	bQ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(a0)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a0)
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	m.StepsLeft = b
	return
z:
	if w != 3 {
		goto A
	}
B:
	ai = 3
	if uint32(ai) <= uint32(u) {
		goto C
	}
	E = u
D:
	F = E << 1
	G = x
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(G+g))))
	if 26 <= uint32((bg-97)&65535) {
		goto c
	}
	aj = G + 2
	if F != aj {
		G = aj
		goto E
	}
	H = F - 2
	ak = 14
	if H&ak == ak {
		goto F
	}
	al = 1
	I = g
	J = f
	am = (int32(uint32(H)>>(uint(al)%32)) + al) & 7
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bh)
	an = 1
	ao = J + an
	ap = I + 2
	aq = am - an
	if aq != 0 {
		I = ap
		J = ao
		am = aq
		goto G
	}
	ar = ap
	as = ao
H:
	if 14 <= uint32(H) {
		goto I
	}
J:
	ay = E + base.B2i32(17179869183 < uint64(v))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u - ay
	az = ay
	goto l
d:
	if uint64(v) < 12884901888 {
		goto c
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if a4 != 45 {
		goto z
	}
	Q = 2
	if uint32(Q) <= uint32(u) {
		goto K
	}
	R = u
L:
	y = R
	goto e
K:
	R = Q
	goto L
g:
	aa = g
	ab = f
	goto i
j:
	i = aa
	j = ab
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(a7)
	ac = 2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(a8)
	ad = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ad))))
	*(*uint8)(unsafe.Add(a, uint32(j+ac))) = uint8(a9)
	ae = 6
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+ae))))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(ba)
	af = 8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i+af))))
	*(*uint8)(unsafe.Add(a, uint32(j+ad))) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	*(*uint8)(unsafe.Add(a, uint32(j+ae))) = uint8(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i+14))))
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(be)
	ag = i + 16
	if ag != g+z {
		i = ag
		j = j + af
		goto M
	}
	goto k
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if bf != 45 {
		goto c
	}
	goto B
C:
	E = ai
	goto D
F:
	ar = g
	as = f
	goto H
I:
	k = ar
	l = as
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bi)
	at = 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k+at))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(bj)
	au = 4
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k+au))))
	*(*uint8)(unsafe.Add(a, uint32(l+at))) = uint8(bk)
	av = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k+av))))
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(bl)
	aw = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k+aw))))
	*(*uint8)(unsafe.Add(a, uint32(l+au))) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k+10))))
	*(*uint8)(unsafe.Add(a, uint32(l+5))) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	*(*uint8)(unsafe.Add(a, uint32(l+av))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k+14))))
	*(*uint8)(unsafe.Add(a, uint32(l+7))) = uint8(bp)
	ax = k + 16
	if ax != g+F {
		k = ax
		l = l + aw
		goto N
	}
	goto J
m:
	if uint64(p) < 21474836480 {
		d = e
		c = q
		t = p
		s = r
		goto b
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if bq != 45 {
		d = e
		c = q
		t = p
		s = r
		goto b
	}
	goto n
o:
	K = aB
	goto p
q:
	aK = e
	aL = aA
	goto s
t:
	n = aK
	o = aL
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bw)
	aM = 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM))))
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(bx)
	aN = 4
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN))))
	*(*uint8)(unsafe.Add(a, uint32(o+aM))) = uint8(by)
	aO = 6
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n+aO))))
	*(*uint8)(unsafe.Add(a, uint32(o+3))) = uint8(bz)
	aP = 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n+aP))))
	*(*uint8)(unsafe.Add(a, uint32(o+aN))) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n+10))))
	*(*uint8)(unsafe.Add(a, uint32(o+5))) = uint8(bB)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(n+12))))
	*(*uint8)(unsafe.Add(a, uint32(o+aO))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n+14))))
	*(*uint8)(unsafe.Add(a, uint32(o+7))) = uint8(bD)
	aQ = n + 16
	if aQ != e+aC {
		n = aQ
		o = o + aP
		goto O
	}
	goto u
P:
	if s != 3 {
		goto Q
	}
	if uint32(c) < 3 {
		h = c
		goto a
	}
R:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aV = 48
	aW = 65535
	aX = 9
	if base.B2i32(uint32(aX) < uint32((bJ-aV)&aW))|base.B2i32(uint32(aX) < uint32((aS-aV)&aW)) != 0 {
		h = c
		goto a
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((bK-48)&65535) {
		h = c
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(bN)
	aY = c - 3
	if uint32(aY) <= uint32(c) {
		goto S
	}
	aZ = 0
T:
	h = aZ - base.B2i32(c != 3)
	goto a
v:
	if uint64(t) < 12884901888 {
		h = c
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aS != 45 {
		goto P
	}
	goto w
x:
	aU = aT
	goto y
Q:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if bI != 45 {
		h = c
		goto a
	}
	if 2 < uint32(c) {
		goto R
	}
	h = c
	goto a
S:
	aZ = aY
	goto T
}
func Fn7634(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a1, b, Y, a2, Z, v, a3, o, a4, a5, w, aa, x, ab, a6, a7 int32
	var ac, a8, ad, h, y, z, A, ae, af, ag, B, ah, C, p, i, ai int32
	var e, a9, ba, bb, D, aj, bc, j, q, ak, r, bd, al, am, E, be int32
	var bf, bg, F, bh, G, bi, s, f, bj, t, H, an, ao, I, ap, aq int32
	var ar, J, as, K, L, at, au, N, av, O, P, bk, d, bl, k, l int32
	var aw, bm, ax, u, ay, az, aA, Q, aB, aC, aD, aE, bn, bo, aF, aG int32
	var aH, aI, R, S, T, aJ, bp, bq, aK, aL, aM, aN, br, bs, U, bt int32
	var bu, bv, bw, g, aO, aP, bx, aQ, aR, by, bz, bA, aS, aT, bB, bC int32
	var bD, aU, bE, V, aV, W, bF, bG, bH, aW, bI, bJ, aX, bK, bL, bM int32
	var bN, aY, bO, bP, bQ, bR, bS, bT, bU, bV, aZ, bW, bX, bY, bZ, n int32
	var b0, b1, a0, X int32
	var b2, b3, b4 int64
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y-8)))
	m.StepsLeft = c - 1
	Fn7642(m, b+40, a2)
	a = m.M
	c = m.StepsLeft
	Z = Y - 16
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if v == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25494944
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(a4)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+41)))
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	m.StepsLeft = c - 1
	w = Fn10035(m, b+92, b+44)
	a = m.M
	c = m.StepsLeft
	aa = b + 24
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o < x {
		goto m
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+41)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+43))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(a7)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(a6)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(v)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+76))
	if a8 != ac {
		goto b
	}
	ad = w + 4
	m.StepsLeft = c - 1
	h = Fn1018(m, ad)
	a = m.M
	c = m.StepsLeft
	if v != h {
		goto b
	}
	y = 0
	if h == y {
		C = y
		goto g
	}
	z = ad
	A = b + 5
	ae = h
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if af == ag {
		goto o
	}
	C = af - ag
g:
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if h != 0 {
		goto p
	}
q:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	m.StepsLeft = c - 1
	i = Fn10594(m, 1, b+92, b+44)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if base.B2i32(i == p)|base.B2i32(p < ai) == p {
		goto r
	}
	if i == 0 {
		D = ai
		goto s
	}
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = c - 1
	m.T0[ba].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = bb
s:
	if D <= 0 {
		goto u
	}
	if D == 7 {
		goto v
	}
	aj = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, aj, 1)
	a = m.M
	c = m.StepsLeft
	n = aj
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25494944
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a0 == 4 {
		X = n
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
	X = n
h:
	m.G0 = b + 112
	m.StepsLeft = c
	return X
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(Z))) = -523986010112
	X = 1
	goto h
c:
	n = 0
	goto e
y:
	m.StepsLeft = c - 1
	Fn8586(m, aX)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	goto c
b:
	m.StepsLeft = c - 1
	aZ = Fn7450(m, l0, aa)
	a = m.M
	c = m.StepsLeft
	if aZ == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(aZ) | -498216206336
	n = 1
	goto e
m:
	if x == 1 {
		goto b
	}
	if x != 7 {
		ab = 0
		m.StepsLeft = c - 1
		Fn11038(m, l0, 532, ab, 1)
		a = m.M
		c = m.StepsLeft
		n = ab
		goto e
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto c
o:
	B = 1
	ah = ae - B
	if ah != 0 {
		z = z + B
		A = A + B
		ae = ah
		goto n
	}
	C = y
	goto g
p:
	base.MemoryCopy(m, b+92, b+41, h)
	goto q
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 8589934591
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if j == r {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if al == 0 {
		goto a
	}
	am = b + 60
	m.StepsLeft = c - 1
	E = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, j, am, b+92)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	if E == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < be {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if bf == 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg + 1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = q + 7312
	m.StepsLeft = c - 1
	bi = Fn7720(m, G, l0)
	a = m.M
	c = m.StepsLeft
	if bi == F {
		goto f
	}
	s = E
	f = bh
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if f == 0 {
		goto A
	}
	t = 0
	if f != 1 {
		goto B
	}
	at = t
	au = t
C:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(at+s))))
	if uint32((N-97)&255) < 26 {
		goto D
	}
	av = N
E:
	O = (av&255 ^ base.I32_rotl(au, int32(5))) * -1640531527
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	P = b + 92
	bk = m.G0
	d = bk - 16
	m.G0 = d
	bl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	if bl == 0 {
		goto F
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	aw = -2
	bm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ax = bm * -1640531527
	if uint32(ax) <= uint32(k) {
		goto G
	}
	u = ax & aw
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))))
	az = int32(uint32(u) >> (uint(ay) % 32))
	aA = az << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l+aA)))
	if Q == 0 {
		g = k
		goto d
	}
	aB = 32 - ay
	if l != 0 {
		goto I
	}
	aC = 0
J:
	aD = l + aC<<2
	if u == Q&-2 {
		goto K
	}
L:
	aF = -1
	aG = int32(int64(aF<<(uint(aB)%32)) ^ int64(aF))
	aH = aG & (az + 1)
	aI = *(*int32)(unsafe.Add(a, uint32(l+aH<<2)))
	if aI == 0 {
		g = k
		goto d
	}
	R = aI
	S = aH
	T = 2
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u == R&-2 {
		goto N
	}
O:
	aK = (S + T) & aG
	aL = *(*int32)(unsafe.Add(a, uint32(l+aK<<2)))
	if aL != 0 {
		R = aL
		S = aK
		T = T + 1
		goto M
	}
	g = k
d:
	m.G0 = d + 16
	if g == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		goto P
	}
Q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if bD == 0 {
		goto R
	}
S:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	if V == aU {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aV == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	W = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, V, am, b+92)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if W == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < bF {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if bG == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH + 1
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	bJ = Fn7720(m, G, l0)
	a = m.M
	c = m.StepsLeft
	if bJ != 0 {
		s = W
		f = bI
		goto z
	}
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	goto c
T:
	b2 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(e))) = b2
	bc = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bc
	b3 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	j = e
	goto i
r:
	m.StepsLeft = c - 1
	e = Fn1061(m, 28)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	goto t
u:
	j = 0
	goto i
v:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto c
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY != 0 {
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	goto b
A:
	O = 0
	goto j
B:
	H = t
	an = t
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = H + s
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if uint32((I-97)&255) < 26 {
		goto W
	}
	ap = I
X:
	aq = 255
	ar = 5
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if uint32((J-97)&aq) < 26 {
		goto Y
	}
	as = J
Z:
	K = (base.I32_rotl((ap&aq^base.I32_rotl(an, ar))*-1640531527, ar) ^ as&255) * -1640531527
	L = H + 2
	if f&-2 != L {
		H = L
		an = K
		goto V
	}
	if f&1 == 0 {
		O = K
		goto j
	}
	at = L
	au = K
	goto C
W:
	ap = I - 32
	goto X
Y:
	as = J - 32
	goto Z
D:
	av = N - 32
	goto E
F:
	g = 1
	goto d
G:
	u = aw
	goto H
I:
	aC = int32(1) << (uint(aB) % 32)
	goto J
k:
	if uint32(aM) < 2 {
		g = k
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	m.StepsLeft = c - 1
	U = Fn7721(m, G, l0, d+12)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		goto aa
	}
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	g = base.B2i32(U != 0)
	goto d
K:
	aE = aA + aD
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = c - 1
	bo = Fn7719(m, bn, P)
	a = m.M
	c = m.StepsLeft
	if bo != 0 {
		aM = Q
		aN = aE
		goto k
	}
	goto L
N:
	aJ = aD + S<<2
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = c - 1
	bq = Fn7719(m, bp, P)
	a = m.M
	c = m.StepsLeft
	if bq != 0 {
		aM = R
		aN = aJ
		goto k
	}
	goto O
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	Fn3402(m, l0, bt)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bu
	*(*int32)(unsafe.Add(a, uint32(b+76))) = U
	goto ab
P:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aP == bx {
		goto ac
	}
	aS = aO
	aT = aP
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bB+aT<<2))) = aS
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 1
	goto Q
ac:
	aQ = 1
	aR = 3
	m.StepsLeft = c - 1
	by = Fn11042(m, aa, aQ, 2, aR, aR, 268435455, 4, aQ)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = bA
	aT = bz
	goto ad
R:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 8589934591
	goto S
U:
	m.StepsLeft = c - 1
	Fn8586(m, aY)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	goto b
}
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var q, a2, b, I, af, c, e, J, a3, P, ag, Q, ah, ai, aj, ak int32
	var a4, a5, a6, w, R, al, K, S, a7, T, am, L, U, a8, V, an int32
	var ao, ap, aq, f, r, s, t, ar, g, p, n, a9, ba, W int32
	var as, at, au, av, aw, d, ax, X, Y, x, Z, bb, bc, y, aa, z int64
	var ab, ay, az, A, aA, B, ac, aB, aC, C, u, aD, N, aE, aF, v int64
	var aG, aH, aI, D, O, ad, aJ, aK, aL, aM, aN, o, E, F, k, G int64
	var aO, ae, aP, h, aQ, aR, H, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var l, bm, i float64
	q = 0
	a2 = m.G0
	b = a2 - 144
	m.G0 = b
	I = -1
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	if as < 0 {
		goto h
	}
	if base.B2i32(as == 0) == 0 {
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at < 0 {
		goto j
	}
	if base.B2i32(at == 0) == 0 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if au < 0 {
		goto l
	}
	if base.B2i32(au == 0) == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if av < 0 {
		goto n
	}
	if base.B2i32(av == 0) == 0 {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if aw < 0 {
		goto p
	}
	af = 1
q:
	c = base.I32_wrap_i64(int64(uint64(aw) >> 63))
	e = af
b:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	m.StepsLeft = j - 1
	a3 = Fn7840(m, l0, l1, l2, l4, l5, l6, l7, l8, J, b+32)
	a = m.M
	j = m.StepsLeft
	if a3 == J {
		W = q
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c != 0 {
		goto r
	}
	ah = Q
s:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if c != 0 {
		goto t
	}
	Y = X
u:
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	if x == Y {
		goto v
	}
	ai = base.B2i32(Y <= x)
w:
	if ai == 1 {
		goto x
	}
y:
	m.StepsLeft = j - 1
	a4 = Fn7840(m, l0, l1, l2, l4, l5, l6, l7, l8, 1, b+32)
	a = m.M
	j = m.StepsLeft
	if a4 == 0 {
		W = q
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	w = a6
	R = a5
	y = bc
	aa = bb
	al = 1
z:
	K = R - w
	if base.B2i32(K < R) == base.B2i32(0 < w) {
		goto A
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = 1
	e = I
	goto b
i:
	c = q
	e = 1
	goto b
j:
	c = 1
	e = I
	goto b
k:
	c = q
	e = 1
	goto b
l:
	c = 1
	e = I
	goto b
m:
	c = q
	e = 1
	goto b
n:
	c = 1
	e = I
	goto b
o:
	c = q
	e = 1
	goto b
p:
	af = -1
	goto q
f:
	m.G0 = b + 144
	m.StepsLeft = j
	return W
r:
	ah = ag
	goto s
t:
	Y = ax
	goto u
v:
	ai = base.B2i32(uint32(ah) <= uint32(P))
	goto w
x:
	if c != 0 {
		goto B
	}
	aj = ag
C:
	if c != 0 {
		goto D
	}
	Z = ax
E:
	if Z == x {
		goto F
	}
	ak = base.B2i32(x <= Z)
G:
	if ak != 0 {
		w = Q
		R = P
		y = X
		aa = x
		al = 0
		goto z
	}
	goto y
B:
	aj = Q
	goto C
D:
	Z = X
	goto E
F:
	ak = base.B2i32(uint32(P) <= uint32(aj))
	goto G
c:
	*(*int32)(unsafe.Add(a, uint32(l10)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l10)+32)) = 0
	bf = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l10))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l10)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l10)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l10)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l10)+44)) = bk
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l10)+52)) = bl
	ba = al | p
	*(*uint8)(unsafe.Add(a, uint32(l10)+72)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(l10)+64)) = i
	W = 1
	goto f
g:
	g = ar
	p = 1
	n = b - -64
	goto c
d:
	ar = b + 112
	goto g
A:
	z = aa - y
	S = base.B2i32(z < aa) ^ base.B2i32(0 < y)
	if K < 0 {
		goto H
	}
	if S != 0 {
		goto e
	}
	T = K
	A = z
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = am - w
	if base.B2i32(L < am) != base.B2i32(0 < w) {
		goto e
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	B = aA - y
	U = base.B2i32(B < aA) ^ base.B2i32(0 < y)
	if L < 0 {
		goto J
	}
	if U != 0 {
		goto e
	}
	V = L
	C = B
K:
	u = 1000000000
	aD = A * u
	N = aD + base.I64_extend_i32_s(T)
	an = 31
	aE = 63
	aF = -1000000000
	v = 32
	aG = 4294967295
	aH = base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(aD))) + (base.I64_extend_i32_s(T>>(uint(an)%32)) + A>>(uint(aE)%64)&aF) + int64(uint64(int64(uint64(A)>>(uint(v)%64))*u+int64(uint64(A&aG*u)>>(uint(v)%64)))>>(uint(v)%64))
	aI = C * u
	D = aI + base.I64_extend_i32_s(V)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	O = base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(aI))) + (base.I64_extend_i32_s(V>>(uint(an)%32)) + C>>(uint(aE)%64)&aF) + int64(uint64(int64(uint64(C)>>(uint(v)%64))*u+int64(uint64(C&aG*u)>>(uint(v)%64)))>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	if 0 <= O {
		goto L
	}
	ad = 0
	aJ = ad - D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	if D != ad {
		goto M
	}
	aK = ad
N:
	aL = aK - O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = 0
	if N != aM {
		goto O
	}
	aN = aM
P:
	o = aJ
	E = aL
	F = aN - aH
	k = 0 - N
Q:
	l = math.Float64frombits(uint64(0xffffffffffffffff))
	switch l9 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		f = 1
		i = l
		goto a
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ab = z - 1
	a7 = base.B2i32(z <= ab)
	if S|a7 != 0 {
		goto e
	}
	if z <= ab {
		goto Z
	}
	ay = ab
aa:
	if S != 0 {
		goto ab
	}
	az = ay
ac:
	T = K + 1000000000
	A = az
	goto I
Z:
	ay = 0
	goto aa
ab:
	az = -1
	goto ac
J:
	ac = B - 1
	a8 = base.B2i32(B <= ac)
	if U|a8 != 0 {
		goto e
	}
	if B <= ac {
		goto ad
	}
	aB = ac
ae:
	if U != 0 {
		goto af
	}
	aC = aB
ag:
	V = L + 1000000000
	C = aC
	goto K
ad:
	aB = 0
	goto ae
af:
	aC = -1
	goto ag
L:
	o = D
	E = O
	F = aH
	k = N
	goto Q
M:
	aK = -1
	goto N
O:
	aN = -1
	goto P
a:
	if base.B2i32(o == k)&base.B2i32(E == F) != 0 {
		goto d
	}
	r = b + 80
	s = b + 48
	t = 0
	if k|F == 0 {
		g = r
		p = t
		n = s
		goto c
	}
	switch f {
	case 0:
		g = r
		p = t
		n = s
		goto c
	case 1:
		goto d
	default:
	}
	a0 = F<<1 | int64(uint64(k)>>63)
	if E != a0 {
		goto ah
	}
	a1 = k << 1
	if uint64(a1) < uint64(o) {
		g = r
		p = t
		n = s
		goto c
	}
	if uint64(o) < uint64(a1) {
		goto d
	}
	switch f - 2 {
	case 0:
		g = r
		p = t
		n = s
		goto c
	case 1:
		goto d
	default:
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	be = base.I64_div_s(bd, base.I64_extend_i32_u(l7))
	if be&1 == 0 {
		g = r
		p = t
		n = s
		goto c
	}
	ar = b + 112
	goto g
R:
	f = c ^ 1
	i = l
	goto a
Y:
	f = 4
	i = l
	goto a
X:
	f = 2
	i = l
	goto a
W:
	f = 3
	i = l
	goto a
V:
	if c != 0 {
		goto ai
	}
	aq = 2
aj:
	f = aq
	i = l
	goto a
U:
	if c != 0 {
		goto ak
	}
	ap = 3
al:
	f = ap
	i = l
	goto a
S:
	f = c
	i = l
	goto a
T:
	ao = 0
	if l7 != 1 {
		f = ao
		i = l
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aO = G * o
	ae = base.I64_extend_i32_s(e)
	aP = aO + k*ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	h = 32
	aQ = int64(uint64(k) >> (uint(h) % 64))
	aR = int64(uint64(ae) >> (uint(h) % 64))
	H = 4294967295
	aS = k & H
	aT = base.I64_extend_i32_u(e)
	aU = int64(uint64(aS*aT)>>(uint(h)%64)) + aQ*aT
	aV = int64(uint64(G) >> (uint(h) % 64))
	aW = int64(uint64(o) >> (uint(h) % 64))
	aX = G & H
	aY = o & H
	aZ = int64(uint64(aX*aY)>>(uint(h)%64)) + aV*aY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(aO))) + (F*ae + k*base.I64_extend_i32_s(e>>31) + aQ*aR + int64(uint64(aU)>>(uint(h)%64)) + int64(uint64(aR*aS+aU&H)>>(uint(h)%64)) + E*G + G>>63*o + aV*aW) + int64(uint64(aZ)>>(uint(h)%64)) + int64(uint64(aX*aW+aZ&H)>>(uint(h)%64))
	m.StepsLeft = j - 1
	bm = Fn8030(m, b, b+16)
	a = m.M
	j = m.StepsLeft
	f = ao
	i = bm
	goto a
ak:
	ap = 2
	goto al
ai:
	aq = 3
	goto aj
ah:
	if a0 < E {
		g = r
		p = t
		n = s
		goto c
	}
	goto d
	goto d
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, aw, b, W, d, X, Y, ax, Z, ay, aa, ab, e, ac, f, p int32
	var q, r, az, s, t, u, aA, v, n, w, aB, x, o, ad, ae, y int32
	var af, aC, ag, aD, h int32
	var z, A, B, C, D, E, F, G, H, I, ah, ai, i, J, aj, ak int64
	var K, al, am, j, L, an, ao, N, k, O, ap, aq, l, ar int64
	var g, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, P, Q, R, S, T float64
	var U, as, at, au, aO, aP, aQ, aR, aS, aT, aU, aV, aW, av, aX, aY float64
	var aZ, a0, a1, a2, a3 float64
	V = 0
	aw = m.G0
	b = aw - 192
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(W-8)))
	z = *(*int64)(unsafe.Add(a, uint32(d+16)))
	A = *(*int64)(unsafe.Add(a, uint32(d+24)))
	B = *(*int64)(unsafe.Add(a, uint32(d+32)))
	C = *(*int64)(unsafe.Add(a, uint32(d+40)))
	D = *(*int64)(unsafe.Add(a, uint32(d+48)))
	E = *(*int64)(unsafe.Add(a, uint32(d+56)))
	F = *(*int64)(unsafe.Add(a, uint32(d - -64)))
	G = *(*int64)(unsafe.Add(a, uint32(d+72)))
	X = 80
	H = *(*int64)(unsafe.Add(a, uint32(d+X)))
	I = *(*int64)(unsafe.Add(a, uint32(d+88)))
	Y = b + 112
	base.MemoryFill(m, Y, V, X)
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ax != 0 {
		goto e
	}
	Z = 8637704
f:
	m.StepsLeft = c - 1
	ay = Fn7833(m, l0, Z, Y)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		h = V
		goto d
	}
	if l1 != 0 {
		goto g
	}
h:
	if uint64(H) < 18446743528248705024 {
		goto i
	}
	P = base.F64_convert_i32_s(base.I32_wrap_i64(H))
j:
	if uint64(G) < 18446743528248705024 {
		goto k
	}
	Q = base.F64_convert_i32_s(base.I32_wrap_i64(G))
l:
	if uint64(F) < 18446743528248705024 {
		goto m
	}
	R = base.F64_convert_i32_s(base.I32_wrap_i64(F))
n:
	if uint64(E) < 18446743528248705024 {
		goto o
	}
	S = base.F64_convert_i32_s(base.I32_wrap_i64(E))
p:
	if uint64(D) < 18446743528248705024 {
		goto q
	}
	T = base.F64_convert_i32_s(base.I32_wrap_i64(D))
r:
	if uint64(C) < 18446743528248705024 {
		goto s
	}
	U = base.F64_convert_i32_s(base.I32_wrap_i64(C))
t:
	aa = 2
	if uint64(z) < 18446743528248705024 {
		goto u
	}
	as = base.F64_convert_i32_s(base.I32_wrap_i64(z))
v:
	if base.F64_ne(as, float64(0)) != 0 {
		e = aa
		goto a
	}
	if uint64(A) < 18446743528248705024 {
		goto w
	}
	at = base.F64_convert_i32_s(base.I32_wrap_i64(A))
x:
	if base.F64_ne(at, float64(0)) != 0 {
		e = 3
		goto a
	}
	if uint64(B) < 18446743528248705024 {
		goto y
	}
	au = base.F64_convert_i32_s(base.I32_wrap_i64(B))
z:
	if base.F64_ne(au, float64(0)) != 0 {
		e = 4
		goto a
	}
	if base.F64_ne(U, float64(0)) != 0 {
		e = 5
		goto a
	}
	if base.F64_ne(T, float64(0)) != 0 {
		e = 6
		goto a
	}
	if base.F64_ne(S, float64(0)) != 0 {
		e = 7
		goto a
	}
	if base.F64_ne(R, float64(0)) != 0 {
		e = 8
		goto a
	}
	if base.F64_ne(Q, float64(0)) != 0 {
		e = 9
		goto a
	}
	if base.F64_ne(P, float64(0)) != 0 {
		goto A
	}
	ab = 11
B:
	e = ab
a:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(aO, float64(0)) != 0 {
		f = aa
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+120))
	if base.F64_ne(aP, float64(0)) != 0 {
		goto C
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(aQ, float64(0)) != 0 {
		goto D
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_ne(aR, float64(0)) != 0 {
		goto E
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_ne(aS, float64(0)) != 0 {
		goto F
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+152))
	if base.F64_ne(aT, float64(0)) != 0 {
		goto G
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(aU, float64(0)) != 0 {
		goto H
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+168))
	if base.F64_ne(aV, float64(0)) != 0 {
		goto I
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(aW, float64(0)) != 0 {
		goto J
	}
	ac = 11
K:
	f = ac
b:
	if uint32(f) < uint32(e) {
		goto L
	}
	p = e
M:
	if uint32(p) <= 4 {
		goto N
	}
	if uint64(I) < 18446743528248705024 {
		goto O
	}
	av = base.F64_convert_i32_s(base.I32_wrap_i64(I))
P:
	m.StepsLeft = c - 1
	Fn7823(m, b+16, T, S, R, Q, P, av)
	a = m.M
	c = m.StepsLeft
	ah = base.I64_trunc_sat_f64_s(U) * 86400
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i = ah + ai
	q = base.B2i32(ah < 0) ^ base.B2i32(i < ai)
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 1000000000 <= r {
		goto Q
	}
	if q != 0 {
		goto c
	}
	s = r
	K = i
R:
	aX = *(*float64)(unsafe.Add(a, uint32(b)+144))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+152))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+160))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+168))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+176))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+184))
	m.StepsLeft = c - 1
	Fn7823(m, b+16, aX, aY, aZ, a0, a1, a2)
	a = m.M
	c = m.StepsLeft
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+136))
	al = base.I64_trunc_sat_f64_s(a3) * 86400
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = am + al
	t = base.B2i32(al < 0) ^ base.B2i32(j < am)
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 1000000000 <= u {
		goto S
	}
	if t != 0 {
		goto c
	}
	v = u
	N = j
T:
	n = v + s
	if base.B2i32(v < 0) != base.B2i32(n < s) {
		goto c
	}
	k = N + K
	w = base.B2i32(N < 0) ^ base.B2i32(k < K)
	if 1000000000 <= n {
		goto U
	}
	if w != 0 {
		goto c
	}
	x = n
	l = k
V:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	o = 0
	ar = -9007199254740992
	if l == ar {
		goto W
	}
	ad = base.B2i32(ar < l)
X:
	if ad != 0 {
		goto Y
	}
	ae = o
Z:
	if ae == 0 {
		goto aa
	}
	y = b + 16
	af = 0
	base.MemoryFill(m, y, af, int32(80))
	m.StepsLeft = c - 1
	aC = Fn7825(m, l0, b+96, p, y)
	a = m.M
	c = m.StepsLeft
	if aC == af {
		h = o
		goto d
	}
	m.StepsLeft = c - 1
	ag = Fn7832(m, l0, y)
	a = m.M
	c = m.StepsLeft
	if ag == 0 {
		h = o
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aD-16))) = base.I64_extend_i32_u(ag) | -498216206336
	h = 1
d:
	m.G0 = b + 192
	m.StepsLeft = c
	return h
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = W
	goto f
g:
	g = float64(0)
	aE = *(*float64)(unsafe.Add(a, uint32(b)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = base.F64_sub(g, aE)
	aF = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_sub(g, aF)
	aG = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = base.F64_sub(g, aG)
	aH = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_sub(g, aH)
	aI = *(*float64)(unsafe.Add(a, uint32(b)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = base.F64_sub(g, aI)
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(g, aJ)
	aK = *(*float64)(unsafe.Add(a, uint32(b)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = base.F64_sub(g, aK)
	aL = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_sub(g, aL)
	aM = *(*float64)(unsafe.Add(a, uint32(b)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_sub(g, aM)
	aN = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_sub(g, aN)
	goto h
i:
	P = base.F64_reinterpret_i64(H)
	goto j
k:
	Q = base.F64_reinterpret_i64(G)
	goto l
m:
	R = base.F64_reinterpret_i64(F)
	goto n
o:
	S = base.F64_reinterpret_i64(E)
	goto p
q:
	T = base.F64_reinterpret_i64(D)
	goto r
s:
	U = base.F64_reinterpret_i64(C)
	goto t
u:
	as = base.F64_reinterpret_i64(z)
	goto v
w:
	at = base.F64_reinterpret_i64(A)
	goto x
y:
	au = base.F64_reinterpret_i64(B)
	goto z
A:
	ab = 10
	goto B
C:
	f = 3
	goto b
D:
	f = 4
	goto b
E:
	f = 5
	goto b
F:
	f = 6
	goto b
G:
	f = 7
	goto b
H:
	f = 8
	goto b
I:
	f = 9
	goto b
J:
	ac = 10
	goto K
L:
	p = f
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8469294
	m.StepsLeft = c - 1
	Fn11038(m, l0, 743, b, 1)
	a = m.M
	c = m.StepsLeft
	h = 0
	goto d
O:
	av = base.F64_reinterpret_i64(I)
	goto P
Q:
	J = i + 1
	az = base.B2i32(J < i)
	if q|az != 0 {
		goto c
	}
	if J < i {
		goto ab
	}
	aj = J
ac:
	if q != 0 {
		goto ad
	}
	ak = aj
ae:
	s = r - 1000000000
	K = ak
	goto R
ab:
	aj = 0
	goto ac
ad:
	ak = 1
	goto ae
S:
	L = j + 1
	aA = base.B2i32(L < j)
	if t|aA != 0 {
		goto c
	}
	if L < j {
		goto af
	}
	an = L
ag:
	if t != 0 {
		goto ah
	}
	ao = an
ai:
	v = u - 1000000000
	N = ao
	goto T
af:
	an = 0
	goto ag
ah:
	ao = 1
	goto ai
U:
	O = k + 1
	aB = base.B2i32(O < k)
	if w|aB != 0 {
		goto c
	}
	if O < k {
		goto aj
	}
	ap = O
ak:
	if w != 0 {
		goto al
	}
	aq = ap
am:
	x = n - 1000000000
	l = aq
	goto V
aj:
	ap = 0
	goto ak
al:
	aq = 1
	goto am
W:
	ad = x
	goto X
Y:
	ae = base.B2i32(l <= 9007199254740991)
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, 0, 1)
	a = m.M
	c = m.StepsLeft
	h = o
	goto d
}
func Fn8083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, i, ag, ah, ai, r, s, h, t, u, v, aj, ak, al int64
	var am, b, an, w, j, x, k, ao, y, l, n, z, A, ap, aq, B int32
	var C, ar, o, D, p, E, F, as, at, au, G, av, H, I, aw, J int32
	var K, L, N, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, q, O, P, f, aS, aT, Q, R int32
	var aU, aV, S, T, aW, U, V, d, aX, aY, aZ, a0 int32
	var a1, W, X, Y, Z, aa, ab, ac, ad, ae, af, e float64
	g = 0
	am = m.G0
	b = am - 384
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = 8
	j = *(*int32)(unsafe.Add(a, uint32(an-w)))
	x = 25538884
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x
	i = *(*int64)(unsafe.Add(a, uint32(j+24)))
	k = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ag = *(*int64)(unsafe.Add(a, uint32(j+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ao
	y = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = k & 255
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k >> 12
	l = base.I32_wrap_i64(i)
	n = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l & n
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = int32(uint32(k)>>(uint(w)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = int32(uint32(l)>>10) & n
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = int32(uint32(l)>>20) & n
	z = 63
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = base.I32_wrap_i64(int64(uint64(i)>>30)) & z
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = base.I32_wrap_i64(int64(uint64(i)>>36)) & z
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = base.I32_wrap_i64(int64(uint64(i)>>42)) & 31
	A = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 176 | A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 240 | A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aq != 0 {
		goto f
	}
	B = 8637704
g:
	C = b + 192
	m.StepsLeft = c - 1
	ar = Fn8065(m, l0, B, 8637704, C)
	a = m.M
	c = m.StepsLeft
	if ar == 0 {
		d = 0
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	o = base.I32_wrap_i64(ah)
	D = 255
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	p = base.I32_wrap_i64(ai)
	if o&D != p&D {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(au) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(G)+8))
	s = r & -4294967296
	if s == -523986010112 {
		goto c
	}
	if s != -498216206336 {
		goto i
	}
	J = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
	K = base.I32_wrap_i64(r)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = L
	if K == 0 {
		U = L
		V = J
		goto d
	}
	N = 11
	m.StepsLeft = c - 1
	ax = Fn8059(m, l0, l1, b+312, 2, N, N, 5, b+160)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+304))
	az = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if ax != 0 {
		goto e
	}
	d = 0
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	m.G0 = b + 384
	m.StepsLeft = c
	return d
f:
	B = ap
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 16 <= uint32(o&255) {
		goto l
	}
	if 16 <= uint32(p&255) {
		goto k
	}
	E = 15
	F = 2
	as = *(*int32)(unsafe.Add(a, uint32(p&E<<(uint(F)%32))+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o&E<<(uint(F)%32))+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	m.StepsLeft = c - 1
	Fn11038(m, l0, 749, b+16, 1)
	a = m.M
	c = m.StepsLeft
	d = 0
	goto a
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aA != aB {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aC != aD {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aE != aF {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aG != aH {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aI != aJ {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aK != aL {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aM != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aO != aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aQ != aR {
		goto b
	}
	q = 0
	O = b + 304
	base.MemoryFill(m, O, q, int32(80))
	m.StepsLeft = c - 1
	P = Fn7832(m, l0, O)
	a = m.M
	c = m.StepsLeft
	if P == q {
		d = q
		goto a
	}
	T = P
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aW-16))) = base.I64_extend_i32_u(T) | -498216206336
	d = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 21474836491
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	av = Fn6542(m, l0, G+8, b+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l1 != 0 {
		goto n
	}
	H = 8520143
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if I != 0 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = aw
	V = l0 + 12
	goto d
n:
	H = 8481507
	goto o
p:
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	goto q
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	m.StepsLeft = c - 1
	aS = Fn8028(m, l0, b+256, C, b+296, b+160, b+112)
	a = m.M
	c = m.StepsLeft
	if aS == f {
		d = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Q = b + 304
	R = 0
	base.MemoryFill(m, Q, R, int32(80))
	m.StepsLeft = c - 1
	aU = Fn7825(m, l0, b+144, aT, Q)
	a = m.M
	c = m.StepsLeft
	if aU == R {
		d = f
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+328))
	t = base.I64_trunc_sat_f64_s(a1)
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	v = t + u
	if base.B2i32(t < 0) != base.B2i32(v < u) {
		goto j
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*float64)(unsafe.Add(a, uint32(b)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*float64)(unsafe.Add(a, uint32(b)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = base.F64_convert_i64_s(v)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = ac
	aj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	ad = base.F64_convert_i64_s(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = ad
	ak = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ae = base.F64_convert_i64_s(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = ae
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	af = base.F64_convert_i64_s(al)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = af
	m.StepsLeft = c - 1
	aV = Fn7827(m, l0, b+32)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		d = f
		goto a
	}
	if l1 == 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	S = Fn7832(m, l0, b+32)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		d = f
		goto a
	}
	T = S
	goto m
r:
	e = float64(0)
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_sub(e, W)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(e, X)
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_sub(e, Y)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_sub(e, Z)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_sub(e, aa)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_sub(e, ab)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_sub(e, ac)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_sub(e, ad)
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_sub(e, ae)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_sub(e, af)
	goto s
}
func Fn8331(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aQ, b, aR, o, aS, t, aT, aU, C, U, aV, V, aW, p, W, aX int32
	var j, X, aY, D, aZ, e, Y, E, Z, u, F, a0, G, aa, H, ab int32
	var ac, ad, ae, af, ag, ah, ai, I, a1, a2, aj, ak, a3, a4, a5, q int32
	var al, am, a6, a7, a8, a9, ba, bb, bc, bd, J, K, be, v, bf, L int32
	var g, bg, an, ao, bh, d, bi, ap, bj, aq, bk, N, bl, bm, bn, bo int32
	var bp, ar, bq, O, as, at, br, w, au, bs, bt, P, bu, bv, f, bw int32
	var h, bx, by, x, bz, bA, y, bB, bC, av, bD, bE, bF, bG, r, bH int32
	var bI, bJ, bK int32
	var bL, bM, bN, aw, Q, ax, ay, R, az, aA, s, S, aB, aC, aD, T int64
	var i, aE, k, aF, aG, aH, aI, aJ, aK, aL, aM, bO, aN, bP, bQ, z int64
	var l, A, n, aO, aP, B, bR, bS, bT, bU int64
	var bV float64
	aQ = m.G0
	b = aQ - 576
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(aR-8)))
	bL = int64(*(*int8)(unsafe.Add(a, uint32(o+40))))
	bV = *(*float64)(unsafe.Add(a, uint32(o+16)))
	bM = *(*int64)(unsafe.Add(a, uint32(o+24)))
	bN = *(*int64)(unsafe.Add(a, uint32(o+32)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 520 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = o
	*(*uint32)(unsafe.Add(a, uint32(b)+552)) = uint32(bN)
	*(*uint32)(unsafe.Add(a, uint32(b)+544)) = uint32(bM)
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 25536176
	t = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_trunc_sat_f64_s(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL&4294967295 | -541165879296
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aU != 0 {
		goto g
	}
	C = 8637704
h:
	aw = *(*int64)(unsafe.Add(a, uint32(C)))
	if aw&-4294967296 != -498216206336 {
		goto i
	}
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = p
	W = base.I32_wrap_i64(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = W
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 508
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aX
	j = 0
	if W == j {
		r = j
		goto a
	}
	X = b + 516
	m.StepsLeft = c - 1
	aY = Fn8058(m, l0, X)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		r = j
		goto a
	}
	D = b + 536
	m.StepsLeft = c - 1
	aZ = Fn8290(m, l0, D, b+496)
	a = m.M
	c = m.StepsLeft
	if aZ == 0 {
		r = j
		goto a
	}
	e = b + 460
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	ax = 1000000000
	ay = base.I64_div_s(Q, ax)
	R = Q - ay*ax
	Y = base.I32_wrap_i64(R)
	if R < 0 {
		goto j
	}
	E = Y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	u = Z + E
	if base.B2i32(E < 0) == base.B2i32(u < Z) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+508))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	m.G0 = b + 576
	m.StepsLeft = c
	return r
g:
	C = aT
	goto h
i:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = U
	m.StepsLeft = c - 1
	aV = Fn6542(m, l0, C, b+288)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516047
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	if V != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 508
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aW
	r = U
	goto a
m:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto n
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = a4
	bP = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 25536256
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = t
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 25536196
	q = b + 304
	al = 0
	base.MemoryFill(m, q, al, int32(112))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 288 | am
	z = -1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 416 | am
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = t
	m.StepsLeft = c - 1
	a6 = Fn7794(m, l0, b+448, b+432, al, q)
	a = m.M
	c = m.StepsLeft
	if a6 != 0 {
		goto p
	}
	av = j
q:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	r = av
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = Y + 1000000000
	goto k
l:
	az = R>>63 + ay
	aA = *(*int64)(unsafe.Add(a, uint32(D)))
	s = aA + az
	F = base.B2i32(az < 0) ^ base.B2i32(s < aA)
	if 1000000000 <= u {
		goto r
	}
	if F != 0 {
		goto e
	}
	aD = s
	G = u
s:
	aa = 1000000
	H = base.I32_div_s(G, aa)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	ab = G - H*aa
	ac = 1000
	ad = base.I32_div_s(ab, ac)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab - ad*ac
	T = 1000
	i = base.I64_extend_i32_s(H) + aD*T
	aE = base.I64_div_s(i, T)
	k = 63
	aF = 60
	aG = base.I64_rem_s((i-aE*T)>>(uint(k)%64)+aE, aF)
	ae = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(aG>>(uint(k)%64))&ae + base.I32_wrap_i64(aG)
	aH = 60000
	aI = base.I64_div_s(i, aH)
	aJ = base.I64_rem_s((i-aI*aH)>>(uint(k)%64)+aI, aF)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(aJ>>(uint(k)%64))&ae + base.I32_wrap_i64(aJ)
	aK = 3600000
	aL = base.I64_div_s(i, aK)
	aM = base.I64_rem_s((i-aL*aK)>>(uint(k)%64)+aL, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(aM>>(uint(k)%64))&24 + base.I32_wrap_i64(aM)
	bO = base.I64_div_u_s(i+46387767571200000, int64(86400000))
	af = 3
	ag = base.I32_wrap_i64(bO)<<2 | af
	ah = 146097
	ai = base.I32_div_u_s(ag, ah)
	aN = base.I64_extend_i32_u(ag-ai*ah|af) * 2939745
	I = base.I32_wrap_i64(aN)
	a1 = base.B2i32(3598247879 < uint32(I))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai*100 + base.I32_wrap_i64(int64(uint64(aN)>>32)) + a1 - 1468000
	a2 = base.I32_div_u_s(I, int32(11758980))
	aj = a2*2141 + 132377
	if 3598247879 < uint32(I) {
		goto t
	}
	ak = 1
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(aj)>>16) + ak
	a3 = base.I32_div_u_s(aj&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3 + 1
	goto o
r:
	S = s + 1
	a0 = base.B2i32(S < s)
	if F|a0 != 0 {
		goto e
	}
	if S < s {
		goto v
	}
	aB = S
w:
	if F != 0 {
		goto x
	}
	aC = aB
y:
	aD = aC
	G = u - 1000000000
	goto s
v:
	aB = 0
	goto w
x:
	aC = 1
	goto y
t:
	ak = -11
	goto u
p:
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = base.F64_convert_i32_s(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*float64)(unsafe.Add(a, uint32(b)+376)) = base.F64_convert_i32_s(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = base.F64_convert_i32_s(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bd | 3704
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536196
	J = b + 176
	K = 0
	base.MemoryFill(m, J, K, int32(112))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	A = -1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	v = b + 560
	m.StepsLeft = c - 1
	bf = Fn7820(m, l0, v, X, 12281, K, 1, J)
	a = m.M
	c = m.StepsLeft
	if bf == K {
		y = j
		goto c
	}
	L = b + 48
	m.StepsLeft = c - 1
	Fn7822(m, L, v, q, J)
	a = m.M
	c = m.StepsLeft
	base.MemoryCopy(m, q, L, int32(108))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bg) < 2 {
		O = g
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(an)+8))
	aP = aO & -4294967296
	if aP == -523986010112 {
		O = 0
		goto f
	}
	if aP != -498216206336 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aq = base.I32_wrap_i64(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	if aq == 0 {
		goto b
	}
	N = b + 56
	m.StepsLeft = c - 1
	bl = Fn8055(m, l0, N, b+44)
	a = m.M
	c = m.StepsLeft
	if bl == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	bm = Fn8056(m, l0, N, b+40)
	a = m.M
	c = m.StepsLeft
	if bm == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	bn = Fn8036(m, l0, N, b+36)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	ar = 0
	if bn == ar {
		y = ar
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = bq
f:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	at = b + 48
	m.StepsLeft = c - 1
	br = Fn8024(m, l0, v, q, O, at)
	a = m.M
	c = m.StepsLeft
	if br == as {
		x = g
		goto d
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	au = b + 552
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = b + 16
	m.StepsLeft = c - 1
	bu = Fn8306(m, l0, at, w, bR, au, bs, bt, w, P)
	a = m.M
	c = m.StepsLeft
	if bu == w {
		x = g
		goto d
	}
	bv = m.G0
	f = bv - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bw = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25542440, 8637760, f)
	a = m.M
	c = m.StepsLeft
	if h != 0 {
		goto A
	}
B:
	m.G0 = f + 16
	if h == 0 {
		x = g
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(by-16))) = base.I64_extend_i32_u(h) | -498216206336
	x = 1
d:
	y = x
c:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	av = y
	goto q
b:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	y = 0
	goto c
z:
	ao = 0
	bh = m.G0
	d = bh - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	m.StepsLeft = c - 1
	bi = Fn6542(m, l0, an+8, d+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, d)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	if ap != 0 {
		goto C
	}
D:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	goto b
C:
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
	goto D
A:
	bS = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*float64)(unsafe.Add(a, uint32(h+16))) = base.F64_convert_i64_s(bS)
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(P)+8)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = bT | -541165879296
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	*(*int64)(unsafe.Add(a, uint32(f))) = bU | -498216206336
	m.StepsLeft = c - 1
	Fn1206(m, h, 2, f)
	a = m.M
	c = m.StepsLeft
	bx = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	*(*int64)(unsafe.Add(a, uint32(h+40))) = base.I64_extend_i32_u(bx) | -539018395648
	goto B
}
func Fn9563(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, dO, c, dP, aK, dQ, dR, aL, dS, dT, bK, aM, ay, aN, bL, R int32
	var bM, dU, dV, aO, bN, bO, bP, aP, dW, aQ, dX, g, aa, S, aR, q int32
	var dY, aS, ab, bQ, dZ, bR, d0, d1, aT, d2, d3, d4, d5, d6, bS, bT int32
	var d7, d8, d9, ea, bU, eb, ec, h, ac, T, aU, r, ed, aV, ad, bV int32
	var ee, bW, ef, eg, aW, eh, ei, ej, ek, el, bX, bY, em, en, eo, ep int32
	var bZ, eq, er, i, ae, U, aX, s, es, aY, af, b0, et, b1, eu, ev int32
	var aZ, ew, ex, ey, ez, eA, b2, b3, eB, eC, eD, eE, b4, eF, eG, K int32
	var az, eH, ag, b5, b6, a0, b7, aA, eI, aB, eJ, eK, eL, a1, a2, b8 int32
	var b9, a3, ca, cb, eM, cc, cd, ce, aC, cf, eN, cg, eO, eP, j, L int32
	var aD, a4, t, eQ, ch, ci, eR, u, a5, ah, cj, eS, ck, eT, eU, a6 int32
	var eV, eW, eX, eY, eZ, cl, cm, e0, e1, e2, e3, cn, e4, e5, e6, co int32
	var N, k, ai, a7, v, e7, a8, aj, cp, e8, cq, e9, fa, a9, fb, fc int32
	var fd, fe, ff, cr, cs, fg, fh, fi, fj, ct, fk, fl, l, ak, V, ba int32
	var w, fm, bb, al, cu, fn, cv, fo, fp, bc, fq, fr, fs, ft, fu, cw int32
	var cx, fv, fw, fx, fy, cy, fz, fA, O, fB, bd, cz, cA, be, d, am int32
	var W, bf, x, fC, bg, an, cB, fD, cC, fE, fF, bh, fG, fH, fI, fJ int32
	var fK, cD, cE, fL, fM, fN, fO, cF, fP, fQ, fR, fS, cG, fT, fU, fV int32
	var fW, fX, fY, bi, fZ, f0, cH, f1, cI, cJ, f2, f3, f4, f5, f6, f7 int32
	var cK, f8, cL, f9, ga, gb, gc, gd, cM, cN, cO, bj, bk, cP, cQ, ge int32
	var cR, gf, cS, cT, cU, H, X, n, bl, y, gg, cV, cW, gh, z, bm int32
	var ao, cX, gi, cY, gj, gk, bn, gl, gm, gn, gp, gq, cZ, c0, gr, gs int32
	var gt, gu, c1, gv, gw, gx, gy, e, I, gz, ap, o, bo, A, gA, c2 int32
	var c3, gB, B, bp, aq, c4, gC, c5, gD, gE, bq, gF, gG, gH, gI, gJ int32
	var c6, c7, gK, gL, gM, gN, c8, gO, gP, gQ, gR, J, gS, ar, p, br int32
	var C, gT, c9, da, gU, D, bs, as, db, gV, dc, gW, gX, bt, gY, gZ int32
	var g0, g1, g2, dd, de, g3, g4, g5, g6, df, g7, g8, dg, g9, dh, f int32
	var at, Y, bu, E, ha, bv, au, di, hb, dj, hc, hd, bw, he, hf, hg int32
	var hh, hi, dk, dl, hj, hk, hl, hm, dm, hn, ho, P, aE, hp, av, dn int32
	var do, bx, dp, aF, hq, aG, hr, hs, ht, by, bz, dq, dr, bA, ds, dt int32
	var hu, du, dv, dw, aH, dx, hv, dy, hw, hx, Q, aI, bB, F, hy, dz int32
	var dA, hz, G, bC, aw, dB, hA, dC, hB, hC, bD, hD, hE, hF, hG, hH int32
	var dD, dE, hI, hJ, hK, hL, dF, hM, hN, hO, dG, hP, ax, bE, dH, hQ int32
	var bF, dI, dJ, dK, bG, hR, bH, hS, hT, hU, dL int32
	var hV, bI, bJ, aJ, dM, hW, dN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d2, d5, eh, ek, ew, ez, eO, eP, eV, eY, fb, fe, fq, ft, fG, fJ
	_, _, _, _, _, _, _, _, _, _, _, _ = gl, gp, gF, gI, gY, g1, he, hh, hw, hx, hD, hG
	Z = 0
	dO = m.G0
	c = dO - 112
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z < dP {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK == 0 {
		goto O
	}
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dQ == 1 {
		goto Q
	}
	bK = aK
R:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 65
	if aM < bK {
		goto S
	}
	dh = Z
T:
	if dh != 0 {
		goto q
	}
	hW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if hW == 0 {
		goto q
	}
	f = c + 56
	at = 8582271
	Y = 5
	bu = m.G0
	E = bu + -64
	m.G0 = E
	ha = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ha {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+52))
	di = bv + au
	if di == at {
		goto U
	}
	if base.B2i32(uint32(at) < uint32(bv))|base.B2i32(uint32(di) <= uint32(at)) != 0 {
		goto w
	}
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y < hd-au {
		goto w
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = bw
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bu + -47
	m.StepsLeft = b - 1
	he = Fn8440(m, bu+-56, at, Y, l1)
	a = m.M
	b = m.StepsLeft
	hf = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	hh = Fn8440(m, f, hf, hg, l1)
	a = m.M
	b = m.StepsLeft
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if hi == bw {
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dk == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = E - -64
	dN = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	m.StepsLeft = b - 1
	aE = Fn8441(m, c, dN, l1)
	a = m.M
	b = m.StepsLeft
	if uint64(dN) < 1001 {
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hp {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if av <= 0 {
		aH = P
		goto x
	}
	dn = av & 3
	do = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 4 <= uint32(av) {
		goto V
	}
	dq = P
	dr = P
W:
	bA = dq + do
	ds = dr
	dt = dn
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	du = ds + base.B2i32(hu == 48)
	dv = 1
	dw = dt - dv
	if dw != 0 {
		bA = bA + dv
		ds = du
		dt = dw
		goto X
	}
	aH = du
x:
	if aH != av-1 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if hv != 49 {
		goto r
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dy
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dy)
	m.StepsLeft = b - 1
	hw = Fn8440(m, aE, 8521425, 2, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hx = Fn8441(m, aE, base.I64_extend_i32_s(aH), l1)
	a = m.M
	b = m.StepsLeft
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bB = m.G0
	F = bB + -64
	m.G0 = F
	hy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hy {
		goto b
	}
	dz = 0
	if Q|base.B2i32(aI == dz) != 0 {
		goto Y
	}
	dA = dz
Z:
	if dA == 0 {
		goto aa
	}
	if aI < 0 {
		goto ab
	}
	G = aI
ac:
	if G <= 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dB = bC + aw
	if dB == Q {
		goto ad
	}
	if base.B2i32(uint32(Q) < uint32(bC))|base.B2i32(uint32(dB) <= uint32(Q)) != 0 {
		goto y
	}
	hC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G < hC-aw {
		goto y
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bB + -47
	m.StepsLeft = b - 1
	hD = Fn8440(m, bB+-56, Q, G, l1)
	a = m.M
	b = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	hG = Fn8440(m, f, hE, hF, l1)
	a = m.M
	b = m.StepsLeft
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if hH == bD {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dD == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = F - -64
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hO == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if dG == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, dG)
	a = m.M
	b = m.StepsLeft
q:
	hP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hP {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ax == 0 {
		goto ae
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dI = 0
	if base.B2i32(bF == dI)|base.B2i32(bF == 25542640) == dI {
		goto af
	}
ag:
	dJ = ax + 1
	if dJ == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bG = Fn1061(m, dJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bG
	if bG != 0 {
		bH = bG
		goto z
	}
ai:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if hR == 0 {
		goto s
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
s:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if hU == 0 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dL == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = c + 112
	m.StepsLeft = b
	return
O:
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if hV == 0 {
		goto n
	}
	goto P
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = 0
	m.StepsLeft = b - 1
	Fn8607(m, dR, aK, 4, 5495, aL, aL, l1)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL < dS {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = dT
	goto R
S:
	ay = 0
	aN = Z
	bL = 1
	R = Z
	bM = Z
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+ay)))
	aO = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if bL == 0 {
		goto al
	}
	bO = 0
	bP = base.B2i32(bO <= aO)
	aP = base.B2i32(aO < bO) | aN
am:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dW {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dX == 2 {
		goto an
	}
	if aP&1 != 0 {
		goto ao
	}
	if aQ == 0 {
		O = R
		goto o
	}
	l = c + 56
	ak = 8582501
	V = 1
	ba = m.G0
	w = ba + -64
	m.G0 = w
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fm {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+52))
	cu = bb + al
	if cu == ak {
		goto ap
	}
	if base.B2i32(uint32(ak) < uint32(bb))|base.B2i32(uint32(cu) <= uint32(ak)) != 0 {
		goto A
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if V < fp-al {
		goto A
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ba + -47
	m.StepsLeft = b - 1
	fq = Fn8440(m, ba+-56, ak, V, l1)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	ft = Fn8440(m, l, fr, fs, l1)
	a = m.M
	b = m.StepsLeft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if fu == bc {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cw == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = w - -64
	O = R
o:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(fB+ay)))
	cz = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	cA = cz >> 31
	be = cz ^ cA - cA
	switch be - 1 {
	case 0:
		goto B
	case 1:
		H = 8582287
		X = 7
		goto u
	case 2:
		goto aq
	default:
	}
	if uint32(be) <= 15 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
v:
	dg = bM + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dg < g9 {
		ay = ay + 4
		aN = aP
		bL = bP
		R = O
		bM = dg
		goto ak
	}
	dh = O
	goto T
al:
	bN = 0
	bP = bN
	aP = base.B2i32(bN <= aO) & aN
	goto am
an:
	if aQ == 0 {
		O = R
		goto o
	}
	g = c + 56
	aa = 8582295
	S = 5
	aR = m.G0
	q = aR + -64
	m.G0 = q
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dY {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bQ = aS + ab
	if bQ == aa {
		goto as
	}
	if base.B2i32(uint32(aa) < uint32(aS))|base.B2i32(uint32(bQ) <= uint32(aa)) != 0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S < d1-ab {
		goto C
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aR + -47
	m.StepsLeft = b - 1
	d2 = Fn8440(m, aR+-56, aa, S, l1)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+60))
	m.StepsLeft = b - 1
	d5 = Fn8440(m, g, d3, d4, l1)
	a = m.M
	b = m.StepsLeft
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if d6 == aT {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bS == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = q - -64
	O = R
	goto o
as:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(dZ-ab <= S) {
		bR = S + ab
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = bR
		d0 = 0
		*(*uint8)(unsafe.Add(a, uint32(bR+aS))) = uint8(d0)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto i
C:
	bT = 0
	m.StepsLeft = b - 1
	d7 = Fn8438(m, g, ab+6, bT, l1)
	a = m.M
	b = m.StepsLeft
	if d7 == bT {
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, d8+d9, aa, S)
	ea = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bU = ea + S
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = bU
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(eb+bU))) = uint8(ec)
	goto i
ao:
	if aQ == 0 {
		goto at
	}
	i = c + 56
	ae = 8582271
	U = 5
	aX = m.G0
	s = aX + -64
	m.G0 = s
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < es {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+52))
	b0 = aY + af
	if b0 == ae {
		goto au
	}
	if base.B2i32(uint32(ae) < uint32(aY))|base.B2i32(uint32(b0) <= uint32(ae)) != 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U < ev-af {
		goto D
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aX + -47
	m.StepsLeft = b - 1
	ew = Fn8440(m, aX+-56, ae, U, l1)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(s)+60))
	m.StepsLeft = b - 1
	ez = Fn8440(m, i, ex, ey, l1)
	a = m.M
	b = m.StepsLeft
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if eA == aZ {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if b2 == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = s - -64
av:
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if bI == 0 {
		O = R
		goto o
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	m.StepsLeft = b - 1
	az = Fn8441(m, c, bI, l1)
	a = m.M
	b = m.StepsLeft
	if uint64(bI) < 1001 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eH {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ag <= 0 {
		aC = K
		goto E
	}
	b5 = ag & 3
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 4 <= uint32(ag) {
		goto aw
	}
	b8 = K
	b9 = K
ax:
	a3 = b8 + b6
	ca = b9
	cb = b5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cc = ca + base.B2i32(eM == 48)
	cd = 1
	ce = cb - cd
	if ce != 0 {
		a3 = a3 + cd
		ca = cc
		cb = ce
		goto ay
	}
	aC = cc
E:
	if aC != ag-1 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if eN != 49 {
		goto t
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cg)
	m.StepsLeft = b - 1
	eO = Fn8440(m, az, 8521425, 2, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eP = Fn8441(m, az, base.I64_extend_i32_s(aC), l1)
	a = m.M
	b = m.StepsLeft
t:
	j = c + 56
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = m.G0
	t = a4 + -64
	m.G0 = t
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eQ {
		goto c
	}
	ch = 0
	if L|base.B2i32(aD == ch) != 0 {
		goto az
	}
	ci = ch
aA:
	if ci == 0 {
		goto aB
	}
	if aD < 0 {
		goto aC
	}
	u = aD
aD:
	if u <= 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+52))
	cj = a5 + ah
	if cj == L {
		goto aE
	}
	if base.B2i32(uint32(L) < uint32(a5))|base.B2i32(uint32(cj) <= uint32(L)) != 0 {
		goto F
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u < eU-ah {
		goto F
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a4 + -47
	m.StepsLeft = b - 1
	eV = Fn8440(m, a4+-56, L, u, l1)
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(t)+60))
	m.StepsLeft = b - 1
	eY = Fn8440(m, j, eW, eX, l1)
	a = m.M
	b = m.StepsLeft
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if eZ == a6 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cl == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = t - -64
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e6 == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if co == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
G:
	N = 1
	k = c + 56
	ai = 8582501
	a7 = m.G0
	v = a7 + -64
	m.G0 = v
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e7 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cp = a8 + aj
	if cp == ai {
		goto aF
	}
	if base.B2i32(uint32(ai) < uint32(a8))|base.B2i32(uint32(cp) <= uint32(ai)) != 0 {
		goto H
	}
	fa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N < fa-aj {
		goto H
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a7 + -47
	m.StepsLeft = b - 1
	fb = Fn8440(m, a7+-56, ai, N, l1)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	fe = Fn8440(m, k, fc, fd, l1)
	a = m.M
	b = m.StepsLeft
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ff == a9 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cr == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = v - -64
	O = N
	goto o
at:
	h = c + 56
	ac = 8582272
	T = 4
	aU = m.G0
	r = aU + -64
	m.G0 = r
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ed {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+52))
	bV = aV + ad
	if bV == ac {
		goto aG
	}
	if base.B2i32(uint32(ac) < uint32(aV))|base.B2i32(uint32(bV) <= uint32(ac)) != 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if T < eg-ad {
		goto I
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU + -47
	m.StepsLeft = b - 1
	eh = Fn8440(m, aU+-56, ac, T, l1)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+60))
	m.StepsLeft = b - 1
	ek = Fn8440(m, h, ei, ej, l1)
	a = m.M
	b = m.StepsLeft
	el = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if el == aW {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bX == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = r - -64
	goto av
aG:
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(ee-ad <= T) {
		bW = T + ad
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = bW
		ef = 0
		*(*uint8)(unsafe.Add(a, uint32(bW+aV))) = uint8(ef)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto l
I:
	bY = 0
	m.StepsLeft = b - 1
	em = Fn8438(m, h, ad+5, bY, l1)
	a = m.M
	b = m.StepsLeft
	if em == bY {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	eo = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, en+eo, ac, T)
	ep = *(*int32)(unsafe.Add(a, uint32(h)+52))
	bZ = ep + T
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = bZ
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(eq+bZ))) = uint8(er)
	goto l
au:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(et-af <= U) {
		b1 = U + af
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = b1
		eu = 0
		*(*uint8)(unsafe.Add(a, uint32(b1+aY))) = uint8(eu)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto j
D:
	b3 = 0
	m.StepsLeft = b - 1
	eB = Fn8438(m, i, af+6, b3, l1)
	a = m.M
	b = m.StepsLeft
	if eB == b3 {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	eD = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, eC+eD, ae, U)
	eE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	b4 = eE + U
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = b4
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(eF+b4))) = uint8(eG)
	goto j
aw:
	a0 = K
	b7 = K
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = a0 + b6
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = 48
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	a1 = b7 + base.B2i32(eI == aB) + base.B2i32(eJ == aB) + base.B2i32(eK == aB) + base.B2i32(eL == aB)
	a2 = a0 + 4
	if ag&2147483644 != a2 {
		a0 = a2
		b7 = a1
		goto aH
	}
	if b5 == 0 {
		aC = a1
		goto E
	}
	b8 = a2
	b9 = a1
	goto ax
az:
	ci = base.B2i32(-1 <= aD)
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
aC:
	m.StepsLeft = b - 1
	eR = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	u = eR
	goto aD
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(eS-ah <= u) {
		ck = u + ah
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = ck
		eT = 0
		*(*uint8)(unsafe.Add(a, uint32(ck+a5))) = uint8(eT)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto c
F:
	cm = 0
	m.StepsLeft = b - 1
	e0 = Fn8438(m, j, u+ah+1, cm, l1)
	a = m.M
	b = m.StepsLeft
	if e0 == cm {
		goto c
	}
	if u != 0 {
		goto aI
	}
aJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	cn = e3 + u
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = cn
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e4+cn))) = uint8(e5)
	goto c
aI:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, e1+e2, L, u)
	goto aJ
aF:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(e8-aj <= N) {
		cq = N + aj
		*(*int32)(unsafe.Add(a, uint32(k)+52)) = cq
		e9 = 0
		*(*uint8)(unsafe.Add(a, uint32(cq+a8))) = uint8(e9)
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto k
H:
	cs = 0
	m.StepsLeft = b - 1
	fg = Fn8438(m, k, aj+2, cs, l1)
	a = m.M
	b = m.StepsLeft
	if fg == cs {
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	fi = *(*int32)(unsafe.Add(a, uint32(k)+52))
	base.MemoryCopy(m, fh+fi, ai, N)
	fj = *(*int32)(unsafe.Add(a, uint32(k)+52))
	ct = fj + N
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = ct
	fk = *(*int32)(unsafe.Add(a, uint32(k)))
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(fk+ct))) = uint8(fl)
	goto k
ap:
	fn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(fn-al <= V) {
		cv = V + al
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = cv
		fo = 0
		*(*uint8)(unsafe.Add(a, uint32(cv+bb))) = uint8(fo)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto h
A:
	cx = 0
	m.StepsLeft = b - 1
	fv = Fn8438(m, l, al+2, cx, l1)
	a = m.M
	b = m.StepsLeft
	if fv == cx {
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, fw+fx, ak, V)
	fy = *(*int32)(unsafe.Add(a, uint32(l)+52))
	cy = fy + V
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = cy
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(fz+cy))) = uint8(fA)
	goto h
B:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gx {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	switch gy + 59 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	default:
	case 59:
		goto aS
	case 62:
		goto aT
	case 65:
		goto aU
	case 68:
		goto aV
	case 71:
		goto aW
	case 74:
		goto aX
	case 77:
		goto aY
	case 80:
		goto aZ
	case 83:
		goto a0
	case 86:
		goto a1
	case 87:
		goto a2
	case 88:
		goto a3
	case 89:
		goto J
	case 90:
		goto a4
	case 91:
		goto a5
	case 92:
		goto a6
	case 95:
		goto a7
	case 98:
		goto a8
	case 101:
		goto a9
	case 104:
		goto ba
	case 107:
		goto bb
	case 110:
		goto bc
	case 113:
		goto bd
	case 116:
		goto be
	case 119:
		e = 25882912
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	goto v
u:
	n = c + 56
	bl = m.G0
	y = bl + -64
	m.G0 = y
	gg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gg {
		goto d
	}
	cV = 0
	if H|base.B2i32(X == cV) != 0 {
		goto bf
	}
	cW = cV
bg:
	if cW == 0 {
		goto bh
	}
	if X < 0 {
		goto bi
	}
	z = X
bj:
	if z <= 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+52))
	cX = bm + ao
	if cX == H {
		goto bk
	}
	if base.B2i32(uint32(H) < uint32(bm))|base.B2i32(uint32(cX) <= uint32(H)) != 0 {
		goto K
	}
	gk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if z < gk-ao {
		goto K
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = bn
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bl + -47
	m.StepsLeft = b - 1
	gl = Fn8440(m, bl+-56, H, z, l1)
	a = m.M
	b = m.StepsLeft
	gm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+60))
	m.StepsLeft = b - 1
	gp = Fn8440(m, n, gm, gn, l1)
	a = m.M
	b = m.StepsLeft
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if gq == bn {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cZ == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = y - -64
	goto B
aq:
	H = 8582301
	X = 6
	goto u
ar:
	d = c + 56
	am = 8402060
	W = 3
	bf = m.G0
	x = bf + -64
	m.G0 = x
	fC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fC {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cB = bg + an
	if cB == am {
		goto bl
	}
	if base.B2i32(uint32(am) < uint32(bg))|base.B2i32(uint32(cB) <= uint32(am)) != 0 {
		goto L
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W < fF-an {
		goto L
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bf + -47
	m.StepsLeft = b - 1
	fG = Fn8440(m, bf+-56, am, W, l1)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	fJ = Fn8440(m, d, fH, fI, l1)
	a = m.M
	b = m.StepsLeft
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if fK == bh {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if cD == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = x - -64
	bJ = base.I64_extend_i32_u(be)
	if bJ < 0 {
		goto bm
	}
	if bJ == 0 {
		goto bn
	}
bo:
	aJ = bJ
	bi = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 0 {
		goto bq
	}
	dM = base.I64_div_s(aJ, int64(10))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	f0 = Fn8438(m, d, fZ+2, 0, l1)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		goto br
	}
bs:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f6 <= 0 {
		aJ = dM
		bi = bi - 1
		goto bp
	}
p:
	H = 8582501
	X = 1
	goto u
bl:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(fD-an <= W) {
		cC = W + an
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = cC
		fE = 0
		*(*uint8)(unsafe.Add(a, uint32(cC+bg))) = uint8(fE)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto m
L:
	cE = 0
	m.StepsLeft = b - 1
	fL = Fn8438(m, d, an+4, cE, l1)
	a = m.M
	b = m.StepsLeft
	if fL == cE {
		goto m
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, fM+fN, am, W)
	fO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cF = fO + W
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cF
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(fP+cF))) = uint8(fQ)
	goto m
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cN = bi + cM
	cO = cM - 1
	if cO <= cN {
		goto p
	}
	bj = cN
	bk = cO
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = cP + bj
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = cP + bk
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(gf)
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(ge)
	cS = 1
	cT = bj + cS
	cU = bk - cS
	if cT < cU {
		bj = cT
		bk = cU
		goto bt
	}
	goto p
bn:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cK = 0
	m.StepsLeft = b - 1
	f8 = Fn8438(m, d, f7+2, cK, l1)
	a = m.M
	b = m.StepsLeft
	if f8 == cK {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cL + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ga = 48
	*(*uint8)(unsafe.Add(a, uint32(cL+f9))) = uint8(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(gb+gc))) = uint8(gd)
	goto p
bm:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	fS = Fn8438(m, d, fR+2, 0, l1)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		goto bu
	}
bv:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fY <= 0 {
		goto bo
	}
	goto p
bu:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cG + 1
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = 45
	*(*uint8)(unsafe.Add(a, uint32(cG+fT))) = uint8(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(fV+fW))) = uint8(fX)
	goto bv
br:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cH + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = base.I32_wrap_i64(aJ - dM*10)
	cJ = cI >> 31
	f2 = cI ^ cJ - cJ + 48
	*(*uint8)(unsafe.Add(a, uint32(cH+f1))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f3+f4))) = uint8(f5)
	goto bs
bf:
	cW = base.B2i32(-1 <= X)
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto d
bi:
	m.StepsLeft = b - 1
	gh = Fn1018(m, H)
	a = m.M
	b = m.StepsLeft
	z = gh
	goto bj
bk:
	gi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(gi-ao <= z) {
		cY = z + ao
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = cY
		gj = 0
		*(*uint8)(unsafe.Add(a, uint32(cY+bm))) = uint8(gj)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto d
K:
	c0 = 0
	m.StepsLeft = b - 1
	gr = Fn8438(m, n, z+ao+1, c0, l1)
	a = m.M
	b = m.StepsLeft
	if gr == c0 {
		goto d
	}
	if z != 0 {
		goto bw
	}
bx:
	gu = *(*int32)(unsafe.Add(a, uint32(n)+52))
	c1 = gu + z
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = c1
	gv = *(*int32)(unsafe.Add(a, uint32(n)))
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(gv+c1))) = uint8(gw)
	goto d
bw:
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	gt = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, gs+gt, H, z)
	goto bx
J:
	gQ = *(*int32)(unsafe.Add(a, _consts[72]))
	gR = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = *(*int32)(unsafe.Add(a, uint32(gQ+gR<<2)))
	if J != 0 {
		goto by
	}
	ar = 0
bz:
	p = c + 56
	br = m.G0
	C = br + -64
	m.G0 = C
	gT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gT {
		goto e
	}
	c9 = 0
	if J|base.B2i32(ar == c9) != 0 {
		goto bA
	}
	da = c9
bB:
	if da == 0 {
		goto bC
	}
	if ar < 0 {
		goto bD
	}
	D = ar
bE:
	if D <= 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+52))
	db = bs + as
	if db == J {
		goto bF
	}
	if base.B2i32(uint32(J) < uint32(bs))|base.B2i32(uint32(db) <= uint32(J)) != 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if D < gX-as {
		goto M
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = br + -47
	m.StepsLeft = b - 1
	gY = Fn8440(m, br+-56, J, D, l1)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.StepsLeft = b - 1
	g1 = Fn8440(m, p, gZ, g0, l1)
	a = m.M
	b = m.StepsLeft
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if g2 == bt {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dd == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = C - -64
	goto v
a:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != 0 {
		goto bG
	}
	ap = 0
bH:
	o = c + 56
	bo = m.G0
	A = bo + -64
	m.G0 = A
	gA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gA {
		goto f
	}
	c2 = 0
	if I|base.B2i32(ap == c2) != 0 {
		goto bI
	}
	c3 = c2
bJ:
	if c3 == 0 {
		goto bK
	}
	if ap < 0 {
		goto bL
	}
	B = ap
bM:
	if B <= 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+52))
	c4 = bp + aq
	if c4 == I {
		goto bN
	}
	if base.B2i32(uint32(I) < uint32(bp))|base.B2i32(uint32(c4) <= uint32(I)) != 0 {
		goto N
	}
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if B < gE-aq {
		goto N
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = bq
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(A)+16)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bo + -47
	m.StepsLeft = b - 1
	gF = Fn8440(m, bo+-56, I, B, l1)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(A)+60))
	m.StepsLeft = b - 1
	gI = Fn8440(m, o, gG, gH, l1)
	a = m.M
	b = m.StepsLeft
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if gJ == bq {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if c6 == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = A - -64
	goto J
aK:
	e = 25883160
	goto a
aL:
	e = 25883152
	goto a
aM:
	e = 25883144
	goto a
aN:
	e = 25883136
	goto a
aO:
	e = 25883128
	goto a
aP:
	e = 25883120
	goto a
aQ:
	e = 25883112
	goto a
aR:
	e = 25883104
	goto a
aS:
	e = 25883096
	goto a
aT:
	e = 25883088
	goto a
aU:
	e = 25883080
	goto a
aV:
	e = 25883072
	goto a
aW:
	e = 25883064
	goto a
aX:
	e = 25883056
	goto a
aY:
	e = 25883048
	goto a
aZ:
	e = 25883040
	goto a
a0:
	e = 25883032
	goto a
a1:
	e = 25883024
	goto a
a2:
	e = 25883016
	goto a
a3:
	e = 25883008
	goto a
a4:
	e = 25883000
	goto a
a5:
	e = 25882992
	goto a
a6:
	e = 25882984
	goto a
a7:
	e = 25882976
	goto a
a8:
	e = 25882968
	goto a
a9:
	e = 25882960
	goto a
ba:
	e = 25882952
	goto a
bb:
	e = 25882944
	goto a
bc:
	e = 25882936
	goto a
bd:
	e = 25882928
	goto a
be:
	e = 25882920
	goto a
bG:
	m.StepsLeft = b - 1
	gz = Fn1018(m, I)
	a = m.M
	b = m.StepsLeft
	ap = gz
	goto bH
bI:
	c3 = base.B2i32(-1 <= ap)
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto f
bL:
	m.StepsLeft = b - 1
	gB = Fn1018(m, I)
	a = m.M
	b = m.StepsLeft
	B = gB
	goto bM
bN:
	gC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(gC-aq <= B) {
		c5 = B + aq
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = c5
		gD = 0
		*(*uint8)(unsafe.Add(a, uint32(c5+bp))) = uint8(gD)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto f
N:
	c7 = 0
	m.StepsLeft = b - 1
	gK = Fn8438(m, o, B+aq+1, c7, l1)
	a = m.M
	b = m.StepsLeft
	if gK == c7 {
		goto f
	}
	if B != 0 {
		goto bO
	}
bP:
	gN = *(*int32)(unsafe.Add(a, uint32(o)+52))
	c8 = gN + B
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = c8
	gO = *(*int32)(unsafe.Add(a, uint32(o)))
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(gO+c8))) = uint8(gP)
	goto f
bO:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	gM = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, gL+gM, I, B)
	goto bP
by:
	m.StepsLeft = b - 1
	gS = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	ar = gS
	goto bz
bA:
	da = base.B2i32(-1 <= ar)
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto e
bD:
	m.StepsLeft = b - 1
	gU = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	D = gU
	goto bE
bF:
	gV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(gV-as <= D) {
		dc = D + as
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = dc
		gW = 0
		*(*uint8)(unsafe.Add(a, uint32(dc+bs))) = uint8(gW)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto e
M:
	de = 0
	m.StepsLeft = b - 1
	g3 = Fn8438(m, p, D+as+1, de, l1)
	a = m.M
	b = m.StepsLeft
	if g3 == de {
		goto e
	}
	if D != 0 {
		goto bQ
	}
bR:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	df = g6 + D
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = df
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(g7+df))) = uint8(g8)
	goto e
bQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(p)))
	g5 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	base.MemoryCopy(m, g4+g5, J, D)
	goto bR
U:
	hb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(hb-au <= Y) {
		dj = Y + au
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = dj
		hc = 0
		*(*uint8)(unsafe.Add(a, uint32(dj+bv))) = uint8(hc)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto g
w:
	dl = 0
	m.StepsLeft = b - 1
	hj = Fn8438(m, f, au+6, dl, l1)
	a = m.M
	b = m.StepsLeft
	if hj == dl {
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(f)))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, hk+hl, at, Y)
	hm = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dm = hm + Y
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dm
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(hn+dm))) = uint8(ho)
	goto g
V:
	bx = P
	dp = P
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bx + do
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = 48
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(aF+2))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	by = dp + base.B2i32(hq == aG) + base.B2i32(hr == aG) + base.B2i32(hs == aG) + base.B2i32(ht == aG)
	bz = bx + 4
	if av&2147483644 != bz {
		bx = bz
		dp = by
		goto bS
	}
	if dn == 0 {
		aH = by
		goto x
	}
	dq = bz
	dr = by
	goto W
Y:
	dA = base.B2i32(-1 <= aI)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
ab:
	m.StepsLeft = b - 1
	hz = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	G = hz
	goto ac
ad:
	hA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(hA-aw <= G) {
		dC = G + aw
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = dC
		hB = 0
		*(*uint8)(unsafe.Add(a, uint32(dC+bC))) = uint8(hB)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto b
y:
	dE = 0
	m.StepsLeft = b - 1
	hI = Fn8438(m, f, G+aw+1, dE, l1)
	a = m.M
	b = m.StepsLeft
	if hI == dE {
		goto b
	}
	if G != 0 {
		goto bT
	}
bU:
	hL = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dF = hL + G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dF
	hM = *(*int32)(unsafe.Add(a, uint32(f)))
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(hM+dF))) = uint8(hN)
	goto b
bT:
	hJ = *(*int32)(unsafe.Add(a, uint32(f)))
	hK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, hJ+hK, Q, G)
	goto bU
z:
	if ax != 0 {
		goto bV
	}
bW:
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+bH))) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if hT != 0 {
		goto s
	}
	goto aj
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dH = 0
	if base.B2i32(bE == dH)|base.B2i32(bE == 25542640) == dH {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto ai
bX:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto bY
af:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	dK = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dK
	bH = dK
	goto z
bV:
	base.MemoryCopy(m, bH, hQ, ax)
	goto bW
}
func Fn9916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bZ, e, T, f, b0, l, b1, U, aA, aB, aC, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, d, q, ce, n, cf, V, aD, aE int32
	var aF, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, c, cs, aG int32
	var W, ct, i, z, C, D, cu, aH, cv, aI, cw, aJ, cx, aK, aL, cy int32
	var cz, aM, cA, aN, cB, aO, cC, cD, aP, cE, aQ, cF, aR, X, aS, cG int32
	var A, aT, cH, aU, cI, o, cJ, Y, aV, aW, aX, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, Z, cW, aY, aZ, x, a0, cX, p, cY int32
	var aa, a1, a2, a3, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var a4, ab, db, E, dc, k, dd, de, a5, ac, df, a6, F, a7, a8, a9 int32
	var G, ad, dg, dh, ba, bb, bc, bd, g, ae, di, af, be, dj, bf, dk int32
	var dl, dm, dn, do, bg, dp, bh, dq, bi, dr, bj, ds, dt, du, h, bk int32
	var bl, ag, y, dv, ah, bm, ai, bn, bo, aj, bp, ak, bq, br, al, bs int32
	var bt, am, bu, bv, an, bw, bx, r, u, s, B, dw, ao, H, I, ap int32
	var by, aq, bz, bA, ar, J, as, K, bB, bC, bD, at, au, L, bE, av int32
	var bF, bG, aw, t, v, dx, dy, dz, w, dA, dB, bH, dC, bI, dD, bJ int32
	var bK, N, dE, bL, ax, bM, O, bN, bO, dF, dG, bP, P, dH, bQ, ay int32
	var bR, Q, bS, bT, dI, dJ, bU, R, dK, bV, az, bW, S, bX, bY, dL int32
	var dM int32
	_, _, _, _, _ = cR, cV, c6, da, ds
	j = 0
	bZ = m.G0
	e = bZ - 80
	m.G0 = e
	T = 25891744
	m.StepsLeft = b - 1
	f = Fn8848(m, j, j, T, 2, l1)
	a = m.M
	b = m.StepsLeft
	b0 = m.G0
	l = b0 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	if l1 == j {
		d = j
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b1 {
		d = j
		goto a
	}
	if f == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(U&-268435456 != 536870912)&base.B2i32(U&-536870912 != 1073741824) == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	d = j
a:
	m.G0 = l + 16
	q = 0
	ce = m.G0
	n = ce - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	if l1 == q {
		c = q
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cf {
		c = q
		goto b
	}
	if d == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(V&-268435456 != 536870912)&base.B2i32(V&-536870912 != 1073741824) == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	c = q
b:
	m.G0 = n + 16
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25837860
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aG
	m.StepsLeft = b - 1
	W = Fn8857(m, c, 25891761, e+76, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ct <= aG {
		goto J
	}
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
K:
	aU = 25891766
	cI = m.G0
	o = cI - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aU
	if l1 == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cJ {
		goto c
	}
	if c == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(Y&-268435456 != 536870912)&base.B2i32(Y&-536870912 != 1073741824) == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
c:
	m.G0 = o + 16
	Z = -1
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cW {
		x = Z
		goto h
	}
	if d == 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aY&-268435456 != 1879048192 {
		goto O
	}
	aZ = 4
	x = aY << (uint(aZ) % 32) >> (uint(aZ) % 32)
h:
	a0 = 25891772
	cX = m.G0
	p = cX - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a0
	if l1 == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cY {
		goto d
	}
	if c == 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aa&-268435456 != 536870912)&base.B2i32(aa&-536870912 != 1073741824) == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
d:
	m.G0 = p + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a4 <= 0 {
		goto R
	}
	if a4 == 7 {
		w = 0
		goto e
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	w = 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25837860
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if dA&4 == 0 {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bH = dB - 4
	dC = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = dC - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = dD - 4
	if bJ == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
i:
	if c == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bK != 0 {
		goto S
	}
T:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = 0
	if base.B2i32(ax == bM)|base.B2i32(ax == 25542640) == bM {
		goto U
	}
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = 0
	if base.B2i32(O == 25542640)|base.B2i32(O == bN)|base.B2i32(O == c+20) == bN {
		goto W
	}
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	dF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(dF != 19700503) != 0 {
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dG != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
j:
	if d == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bP != 0 {
		goto Y
	}
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = 0
	if base.B2i32(ay == bR)|base.B2i32(ay == 25542640) == bR {
		goto aa
	}
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = 0
	if base.B2i32(Q == 25542640)|base.B2i32(Q == bS)|base.B2i32(Q == d+20) == bS {
		goto ac
	}
ad:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bT
	dI = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dI != 19700503) != 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dJ != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
k:
	if f == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bU != 0 {
		goto ae
	}
af:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bW = 0
	if base.B2i32(az == bW)|base.B2i32(az == 25542640) == bW {
		goto ag
	}
ah:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bX = 0
	if base.B2i32(S == 25542640)|base.B2i32(S == bX)|base.B2i32(S == f+20) == bX {
		goto ai
	}
aj:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bY
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bY
	dL = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(dL != 19700503) != 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if dM != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = e + 80
	m.StepsLeft = b
	return w
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = j
	goto a
G:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aB = l + 8
	m.StepsLeft = b - 1
	aC = Fn8891(m, aA+20, U, l+4, aB)
	a = m.M
	b = m.StepsLeft
	if aC == -1 {
		goto ak
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	cd = Fn8846(m, aA, aC, ca, -1, cb, cc, 0, j, l1)
	a = m.M
	b = m.StepsLeft
	d = cd
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	d = j
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if b2 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	b3 = Fn8856(m, f, aB, l+12, l1)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b4 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	b8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	b9 = Fn8846(m, b3, b5, b6, -1, b7, b8, 0, j, l1)
	a = m.M
	b = m.StepsLeft
	d = b9
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = q
	goto b
I:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = n + 8
	m.StepsLeft = b - 1
	aF = Fn8891(m, aD+20, V, n+4, aE)
	a = m.M
	b = m.StepsLeft
	if aF == -1 {
		goto al
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	cr = Fn8846(m, aD, aF, co, -1, cp, cq, 0, q, l1)
	a = m.M
	b = m.StepsLeft
	c = cr
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	c = q
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if cg == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ch = Fn8856(m, d, aE, n+12, l1)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ci {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	cn = Fn8846(m, ch, cj, ck, -1, cl, cm, 0, q, l1)
	a = m.M
	b = m.StepsLeft
	c = cn
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = W
	i = e + 8
	z = *(*int32)(unsafe.Add(a, uint32(e)+76))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if C&16 == 0 {
		goto am
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	goto K
am:
	D = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if D == 0 {
		goto an
	}
	aK = -1
	aL = base.B2i32(z == aK)
	if aL&0|base.B2i32(z < aK) == 0 {
		goto ao
	}
ap:
	if C&4 == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = cz - 4
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cA - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aO = cB - 4
	if aO == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
n:
	cC = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto m
an:
	if C&4 == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = cu - 4
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = cw - 4
	if aJ == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
o:
	cx = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cx)
	goto m
x:
	if C&4 == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = cD - 4
	cE = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cE - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aR = cF - 4
	if aR == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
p:
	if z == -1 {
		goto aq
	}
	A = z
ar:
	if A <= 1023 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	aT = 65512
at:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A + 1
	goto m
ao:
	if aL|0 != 0 {
		goto x
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(D+z<<1))))
	if cy == 0 {
		goto x
	}
	goto ap
aq:
	X = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = X + 2
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(D+X))))
	if cG != 0 {
		X = aS
		goto au
	}
	A = (aS - 2) >> 1
	goto ar
as:
	aT = A<<5 | 8
	goto at
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = o + 8
	m.StepsLeft = b - 1
	aX = Fn8891(m, aV+20, Y, o+4, aW)
	a = m.M
	b = m.StepsLeft
	if aX == -1 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	cV = Fn8846(m, aV, aX, cS, -1, cT, cU, 0, d, l1)
	a = m.M
	b = m.StepsLeft
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aU
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if cK == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	cL = Fn8856(m, c, aW, o+12, l1)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cM {
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	cR = Fn8846(m, cL, cN, cO, -1, cP, cQ, 0, d, l1)
	a = m.M
	b = m.StepsLeft
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	x = Z
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	x = Z
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto d
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = p + 8
	m.StepsLeft = b - 1
	a3 = Fn8891(m, a1+20, aa, p+4, a2)
	a = m.M
	b = m.StepsLeft
	if a3 == -1 {
		goto aw
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	da = Fn8846(m, a1, a3, c7, -1, c8, c9, 0, d, l1)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if cZ == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	c0 = Fn8856(m, c, a2, p+12, l1)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < c1 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	c6 = Fn8846(m, c0, c2, c3, -1, c4, c5, 0, d, l1)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	ag = 0
	if bk <= ag {
		goto ax
	}
	if h == 0 {
		w = ag
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	m.StepsLeft = b - 1
	m.T0[dz].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	w = ag
	goto e
R:
	if d == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ab&-268435456 != 1879048192 {
		goto u
	}
	db = base.B2i32(ab&268435455 == 1)
	E = e + 8
	dc = m.G0
	k = dc - 80
	m.G0 = k
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dd {
		h = j
		goto q
	}
	if x <= 1 {
		goto ay
	}
	if ab&268435455 == 1 {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if a5&2 != 0 {
		goto az
	}
	ac = de
aA:
	if ac == 0 {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a6 = base.I32_extend16_s(a5)
	if a6 < 0 {
		goto aB
	}
	F = a6 >> 5
aC:
	a7 = F & (F >> 31)
	a8 = F - a7
	if a8 == 0 {
		goto C
	}
	a9 = x
	G = ac + a7<<1
	ad = a8
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 1 {
		goto r
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if dg&-1024 != 55296 {
		goto r
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	if dh&64512 != 56320 {
		goto r
	}
	ba = 4
	bb = -2
aE:
	bc = a9 - 1
	bd = ad + bb
	if bd != 0 {
		a9 = bc
		G = G + ba
		ad = bd
		goto aD
	}
	if bc == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	h = j
q:
	m.G0 = k + 80
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 0 {
		goto A
	}
	bl = 0
	if bl < bk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	w = bl
	goto e
s:
	h = 0
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto s
B:
	m.StepsLeft = b - 1
	g = Fn1061(m, 84)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto aF
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+72)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 10
	di = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(di)
	af = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(g))) = 25891684
	be = 25891700
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = be
	dj = 328
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 11
	bf = 4
	m.StepsLeft = b - 1
	dk = Fn8750(m, g+bf, k+16, ae)
	a = m.M
	b = m.StepsLeft
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(g)+77)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(g)+73)) = dm
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if dn&bf == ae {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bg = do - 4
	dp = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = dp - 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bi = dq - 4
	if bi == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
t:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dr <= 0 {
		goto aG
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto s
az:
	ac = e + 14
	goto aA
aB:
	F = df
	goto aC
r:
	ba = 2
	bb = -1
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto s
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = x
	bj = 0
	m.StepsLeft = b - 1
	ds = Fn8750(m, dk, E, bj)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g)+73)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(g)+72)) = uint8(db)
	h = g
	goto q
ax:
	y = h + 73
	if l0 == 0 {
		goto aH
	}
	ah = 8
	if (y^l0)&3 != 0 {
		goto aI
	}
	if l0&3 == 0 {
		goto aJ
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bm)
	if bm == 0 {
		goto aK
	}
	ai = h + 74
	bn = 7
	bo = 0
	aj = l0 + 1
	if base.B2i32(aj&3 == bo)|0 == bo {
		goto aL
	}
	r = bn
	u = aj
	s = ai
	B = 1
g:
	if B == 0 {
		aw = s
		goto D
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dw == 0 {
		goto aM
	}
	if uint32(r) < 4 {
		J = r
		as = u
		K = s
		goto E
	}
	ao = r
	H = u
	I = s
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	by = -2139062144
	if (16843008-ap|ap)&by != by {
		bB = ao
		bC = H
		bD = I
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	aq = 4
	bz = I + aq
	bA = H + aq
	ar = ao - aq
	if 3 < uint32(ar) {
		ao = ar
		H = bA
		I = bz
		goto aN
	}
	J = ar
	as = bA
	K = bz
E:
	if J == 0 {
		aw = K
		goto D
	}
	bB = J
	bC = as
	bD = K
aO:
	at = bB
	au = bC
	L = bD
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bE)
	if bE == 0 {
		goto aQ
	}
	av = 1
	bF = L + av
	bG = at - av
	if bG != 0 {
		at = bG
		au = au + av
		L = bF
		goto aP
	}
	aw = bF
D:
	t = 0
	v = aw
f:
	if t != 0 {
		goto aR
	}
aS:
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+81)) = uint8(dx)
	w = h
	goto e
aH:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(dv)
	w = h
	goto e
aI:
	J = ah
	as = l0
	K = y
	goto E
aJ:
	r = ah
	u = l0
	s = y
	B = 1
	goto g
aK:
	t = ah
	v = y
	goto f
aL:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bp)
	if bp == 0 {
		t = bn
		v = ai
		goto f
	}
	ak = h + 75
	bq = 6
	br = 0
	al = l0 + 2
	if base.B2i32(al&3 == br)|0 != br {
		r = bq
		u = al
		s = ak
		B = 1
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bs)
	if bs == 0 {
		t = bq
		v = ak
		goto f
	}
	bt = 3
	am = h + 76
	bu = 5
	bv = 0
	an = l0 + bt
	if base.B2i32(an&bt == bv)|0 != bv {
		r = bu
		u = an
		s = am
		B = 1
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bw)
	if bw == 0 {
		t = bu
		v = am
		goto f
	}
	bx = 4
	r = bx
	u = l0 + bx
	s = h + 77
	B = 1
	goto g
aM:
	t = r
	v = s
	goto f
aQ:
	t = at
	v = L
	goto f
aR:
	base.MemoryFill(m, v, int32(0), t)
	goto aS
S:
	N = bK
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)+64))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = dE - 1
	bL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bL != 0 {
		N = bL
		goto aT
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	P = bP
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(P)+64))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = dH - 1
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bQ != 0 {
		P = bQ
		goto aU
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	R = bU
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = dK - 1
	bV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bV != 0 {
		R = bV
		goto aV
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto aj
}
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aF, b, aG, aH, aI, o, e, aJ, S, T, p, B, U, aK, aL int32
	var V, k, W, C, aM, aN, i, aO, X, Y, aP, Z, D, q, aQ, aa int32
	var aR, aS, v, aT, ab, E, F, aU, ac, aV, aW, g, ad, aX, aY, w int32
	var aZ, l, ae, G, a0, a1, af, ag, a2, a3, f, h, a4, x, ah, d int32
	var H, a5, a6, ai, aj, ak, al, a7, r, a8, y, I, am, an, a9, ba int32
	var ao, bb, s, bc, J, bd, K, ap, aq, be, ar, bf, t, as, bg, bh int32
	var bi, L, at, j, n, bj, bk, au, bl, av, bm, aw, bn, ax, ay, bo int32
	var bp, bq, z, br, bs, bt, bu, bv, az, bw, aA, bx, by, aB, bz, aC int32
	var bA, aD, aE int32
	var u, N, O, P, bB int64
	var Q, R, bC, bD float64
	_, _ = bc, bg
	A = 0
	aF = m.G0
	b = aF - 256
	m.G0 = b
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aG == A {
		goto n
	}
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 25837860
	o = 0
	m.StepsLeft = c - 1
	e = Fn8750(m, b+188, l1, o)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25808856
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(o)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(b)+192)))
	if S < o {
		goto o
	}
	T = S >> 5
p:
	if T <= 0 {
		z = A
		goto f
	}
	p = 0
	B = A
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = b + 16
	m.StepsLeft = c - 1
	Fn10214(m, aL, e, b+176, float64(10), l6, l7, V)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	k = V
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if W != 6 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if C == 0 {
		goto t
	}
	m.StepsLeft = c - 1
	aM = Fn899(m, C, 25838104, 25879644, 0)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		k = C + 8
		goto r
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
v:
	i = 0
b:
	if l5 == 0 {
		f = p
		h = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aO != 0 {
		x = p
		ah = i
		goto w
	}
	if p == 0 {
		goto x
	}
	g = p
y:
	ad = b + 16
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	m.StepsLeft = c - 1
	m.T0[aY].(func(*base.Module, int32, int32, int32, int32))(m, g, e, ad, b+176)
	a = m.M
	c = m.StepsLeft
	w = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w < aZ {
		f = g
		h = w
		goto a
	}
	l = ad
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ae != 6 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if G == 0 {
		af = g
		ag = w
		goto g
	}
	m.StepsLeft = c - 1
	a0 = Fn899(m, G, 25838104, 25879644, 0)
	a = m.M
	c = m.StepsLeft
	if a0 != 0 {
		l = G + 8
		goto z
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = g
	h = w
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a4 == 0 {
		j = f
		n = B
		goto c
	}
	x = f
	ah = h
w:
	d = b + 112
	H = base.I32_extend8_s(ah)
	if H == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ai {
		goto D
	}
	aj = 0
E:
	ak = 1
	al = aj + ak
	m.StepsLeft = c - 1
	Fn9537(m, d, al)
	a = m.M
	c = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if a7 == ak {
		goto F
	}
	bB = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_extend_i32_s(H) | bB&-16
G:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba + al
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao + bb
	s = 0
	m.StepsLeft = c - 1
	bc = Fn8759(m, e, s, ao, s, s, s)
	a = m.M
	c = m.StepsLeft
	J = B + 1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(b)+192)))
	if K < s {
		goto H
	}
	ap = K >> 5
I:
	if ap <= 0 {
		j = x
		n = J
		goto c
	}
	aq = K
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq&2 != 0 {
		goto K
	}
	ar = be
L:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bf != 32 {
		j = x
		n = J
		goto c
	}
	t = 0
	as = 1
	m.StepsLeft = c - 1
	bg = Fn8759(m, e, t, as, t, t, t)
	a = m.M
	c = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bh + as
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(b)+192)))
	if L < t {
		goto M
	}
	at = L >> 5
N:
	if 0 < at {
		aq = L
		goto J
	}
	j = x
	n = J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bj&4 == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = bk - 4
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bl - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = bm - 4
	if aw == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aw)
	a = m.M
	c = m.StepsLeft
d:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(b)+192)))
	if ax < 0 {
		goto O
	}
	ay = ax >> 5
P:
	if 0 < ay {
		goto Q
	}
R:
	if j == 0 {
		z = n
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	m.StepsLeft = c - 1
	m.T0[bq].(func(*base.Module, int32))(m, j)
	a = m.M
	c = m.StepsLeft
	z = n
f:
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br != 0 {
		goto S
	}
T:
	m.StepsLeft = c - 1
	bC = Fn9525(m, b+112)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
	m.StepsLeft = c - 1
	bD = m.T0[bv].(func(*base.Module, int32, float64, float64) float64)(m, l0, bC, l3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9332(m, l8)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l8)+8)) = bD
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l8)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25882208
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if bw != az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aA == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if bx&4 == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = by - 4
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bz - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = bA - 4
	if aD == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aD)
	a = m.M
	c = m.StepsLeft
e:
	aE = 1
U:
	m.G0 = b + 256
	m.StepsLeft = c
	return aE
n:
	m.StepsLeft = c - 1
	aH = Fn10237(m, l0, l1, l2, l3, float64(0), l5, l6, l7, l8)
	a = m.M
	c = m.StepsLeft
	aE = aH
	goto U
o:
	T = aJ
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = 2147483647
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = -2147483648
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	goto v
V:
	Q = *(*float64)(unsafe.Add(a, uint32(k)+8))
	if base.F64_gt(Q, float64(2.147483647e+09)) != 0 {
		goto j
	}
	if base.F64_lt(Q, float64(-2.147483648e+09)) != 0 {
		goto k
	}
	i = base.I32_trunc_sat_f64_s(Q)
	goto b
W:
	O = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if 2147483648 <= O {
		goto j
	}
	if O <= -2147483649 {
		goto k
	}
	i = base.I32_wrap_i64(O)
	goto b
X:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	i = aN
	goto b
s:
	switch W - 1 {
	case 0:
		goto V
	case 1:
		goto X
	default:
		goto u
	case 4:
		goto W
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = g
	h = 2147483647
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = g
	h = -2147483648
	goto a
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = c - 1
	m.T0[a3].(func(*base.Module, int32))(m, v)
	a = m.M
	c = m.StepsLeft
	f = D
	h = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	f = af
	h = ag
	goto a
x:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	if Y == X {
		goto Z
	}
	Z = Y
aa:
	D = 0
	m.StepsLeft = c - 1
	q = Fn11024(m, Z, b+12, 25895896)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aQ {
		f = D
		h = i
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	m.StepsLeft = c - 1
	v = m.T0[aS].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	if ab == 0 {
		goto ab
	}
ac:
	if v == 0 {
		af = D
		ag = i
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aW {
		goto Y
	}
	g = v
	goto y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	m.StepsLeft = c - 1
	aP = Fn8475(m, b+252)
	a = m.M
	c = m.StepsLeft
	Z = aP
	goto aa
ab:
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if E != 0 {
		goto ad
	}
	F = q
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if E != 0 {
		goto af
	}
	ac = 4
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ac)))
	m.StepsLeft = c - 1
	m.T0[aV].(func(*base.Module, int32))(m, F)
	a = m.M
	c = m.StepsLeft
	goto ac
ad:
	F = E
	goto ae
af:
	ac = 12
	goto ag
ah:
	R = *(*float64)(unsafe.Add(a, uint32(l)+8))
	if base.F64_gt(R, float64(2.147483647e+09)) != 0 {
		goto l
	}
	if base.F64_lt(R, float64(-2.147483648e+09)) != 0 {
		goto m
	}
	f = g
	h = base.I32_trunc_sat_f64_s(R)
	goto a
ai:
	P = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if 2147483648 <= P {
		goto l
	}
	if P <= -2147483649 {
		goto m
	}
	f = g
	h = base.I32_wrap_i64(P)
	goto a
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = g
	h = a1
	goto a
A:
	switch ae - 1 {
	case 0:
		goto ah
	case 1:
		goto aj
	default:
		goto B
	case 4:
		goto ai
	}
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aj = ai
	goto E
F:
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if 0 < r {
		goto ak
	}
	m.StepsLeft = c - 1
	y = Fn1061(m, 2)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if r != 0 {
		goto al
	}
am:
	am = 1 - r
	if am != 0 {
		goto an
	}
ao:
	if I != 25542640 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = y
	an = y
ar:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(H)
	goto G
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	an = a8
	goto ar
al:
	base.MemoryCopy(m, y, I, r)
	goto am
an:
	base.MemoryFill(m, y+r, int32(0), am)
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	goto aq
H:
	ap = bd
	goto I
K:
	ar = e + 6
	goto L
M:
	at = bi
	goto N
O:
	ay = bn
	goto P
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bo != 0 {
		p = j
		B = n
		goto q
	}
	goto R
S:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs - z
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt - z
	goto T
}
func Fn10287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, a7, b, a8, a9, K, af, ba, bb, bc, ag, bd, ah, ai, E, be int32
	var F, L, c, N, i, A, bf, k, O, aj, ak, bg, bh, bi, P, al int32
	var am, bj, Q, G, R, an, ao, S, ap, p, bk, aq, v, bl, bm, bn int32
	var bo, bp, w, bq, ar, s, as, at, au, av, q, x, br, aw, y, bs int32
	var bt, bu, bv, bw, bx, by, bz, T, bA, ax, U, f, ay, bB, az, bC int32
	var aA, bD, aB, bE, aC, bF, t, aD, aE, aF, aG, r, bG, aH, z, bH int32
	var bI, bJ, bK, bL, e, bM, V, aI, aJ, aK, bN, W, H, X, aL, aM int32
	var Y, aN, u, bO, Z, aO, bP, aP, B, aQ, C, aa, bQ, aR, aS, aT int32
	var ab, ac, aU, bR, bS, aV, aW, aX, aY, g, h, l, o, n, j, aZ int32
	var a0, a1, a2, ad, D, bT, ae, bU, a3, I int32
	var bV, a4, a5, bW, a6 float64
	var bX int64
	J = 0
	a7 = m.G0
	b = a7 - 144
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if J < a8 {
		I = J
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = a9 + l1<<4
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af&-2 == 12 {
		goto m
	}
	ag = l1
	a5 = float64(0)
n:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25897748
	ai = l0 + 14
	E = b + 86
	be = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = ag
	L = be
	c = ah
	N = 0
	i = J
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A = L + F<<4
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if bf == 6 {
		goto p
	}
	k = F + 1
	O = L + k<<4
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if aj&-2 == 12 {
		goto q
	}
	P = 1
	if N&255 != 0 {
		l = c
		o = P
		n = i
		j = k
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if al&1 != 0 {
		goto d
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = base.I32_extend16_s(al)
	if Q < 0 {
		goto r
	}
	G = Q >> 5
s:
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if R < G {
		goto t
	}
	an = G
u:
	ao = 0
	if ao <= R {
		goto v
	}
	S = ao
w:
	ap = G - S
	if am < ap {
		goto x
	}
	p = ap
y:
	if p <= 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Q&2 != 0 {
		goto z
	}
	aq = bk
A:
	v = S<<1 + aq
	if v == 25897748 {
		goto f
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bl != 111 {
		goto d
	}
	if uint32(p) < 2 {
		goto f
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if base.B2i32(p == 2)|base.B2i32(bm != 116) != 0 {
		goto d
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if bn != 104 {
		goto d
	}
	if uint32(p) < 4 {
		goto f
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	if base.B2i32(p == 4)|base.B2i32(bo != 101) != 0 {
		goto d
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	if bp != 114 {
		goto d
	}
	if p == 5 {
		goto i
	}
d:
	if 31 < uint32(c&65535) {
		e = c
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	m.StepsLeft = d - 1
	m.T0[by].(func(*base.Module, int32, int32, int32, float64, int32))(m, b+16, l2, l3, base.F64_sub(l4, a5), l5)
	a = m.M
	d = m.StepsLeft
	if c&4 == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	ax = bA - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	if ax != 0 {
		goto j
	}
	m.StepsLeft = d - 1
	Fn1062(m, T)
	a = m.M
	d = m.StepsLeft
j:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(U)
	f = base.I32_extend16_s(U)
	ay = U & 2
	if ay == 0 {
		goto B
	}
	az = f >> 5 << 1
	if az != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if f&4 == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = bC - 4
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bD - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = bE - 4
	if aC == 25542640 {
		goto e
	}
	m.StepsLeft = d - 1
	Fn1062(m, aC)
	a = m.M
	d = m.StepsLeft
e:
	if base.B2i32(i == 0)|f&1 != 0 {
		e = f
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f < 0 {
		goto E
	}
	t = f >> 5
F:
	aD = t & (t >> 31)
	aE = t - aD
	if t < aE {
		goto G
	}
	aF = aE
H:
	aG = 0
	if aG <= t {
		goto I
	}
	r = aG
J:
	if r <= 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay != 0 {
		goto K
	}
	aH = bG
L:
	z = aD<<1 + aH
	if z == 25897748 {
		goto g
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bH != 111 {
		e = f
		goto c
	}
	if uint32(r) < 2 {
		goto g
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if base.B2i32(r == 2)|base.B2i32(bI != 116) != 0 {
		e = f
		goto c
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if bJ != 104 {
		e = f
		goto c
	}
	if uint32(r) < 4 {
		goto g
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if base.B2i32(r == 4)|base.B2i32(bK != 101) != 0 {
		e = f
		goto c
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	if base.B2i32(bL != 114)|base.B2i32(r != 5) != 0 {
		e = f
		goto c
	}
	l = f
	o = P
	n = i
	j = k
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+j<<4)+12))
	if j < a0 {
		goto M
	}
	a1 = j
N:
	a2 = a1 + 1
	if a2 < bd {
		F = a2
		L = aZ
		c = l
		N = o
		i = n
		goto o
	}
	ad = l
	D = n
k:
	if ad&4 == 0 {
		I = D
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = bT - 4
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	a3 = bU - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	if a3 != 0 {
		I = D
		goto h
	}
	m.StepsLeft = d - 1
	Fn1062(m, ae)
	a = m.M
	d = m.StepsLeft
	I = D
h:
	m.G0 = b + 144
	m.StepsLeft = d
	return I
m:
	if af == 12 {
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(K)+10)))
	bV = *(*float64)(unsafe.Add(a, uint32(bb+bc<<3)))
	a4 = bV
P:
	ag = l1 + 1
	a5 = a4
	goto n
O:
	ba = int32(*(*int16)(unsafe.Add(a, uint32(K)+10)))
	a4 = base.F64_convert_i32_s(ba)
	goto P
p:
	ad = c
	D = i
	goto k
q:
	ak = F + 2
	if aj == 12 {
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(O)+10)))
	bW = *(*float64)(unsafe.Add(a, uint32(bh+bi<<3)))
	a6 = bW
R:
	if base.F64_ne(a6, l4) != 0 {
		l = c
		o = N
		n = i
		j = ak
		goto b
	}
	ad = c
	D = ak
	goto k
Q:
	bg = int32(*(*int16)(unsafe.Add(a, uint32(O)+10)))
	a6 = base.F64_convert_i32_s(bg)
	goto R
a:
	l = g
	o = h
	n = k
	j = k
	goto b
i:
	w = 0
	if i != 0 {
		l = c
		o = w
		n = i
		j = k
		goto b
	}
	if c&1 != 0 {
		g = c
		h = w
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = base.I32_extend16_s(c)
	if ar < 0 {
		goto S
	}
	s = ar >> 5
T:
	as = s & (s >> 31)
	at = s - as
	if s < at {
		goto U
	}
	au = at
V:
	av = 0
	if av <= s {
		goto W
	}
	q = av
X:
	x = base.B2i32(q == 5)
	if q <= 0 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c&2 != 0 {
		goto Z
	}
	aw = br
aa:
	y = as<<1 + aw
	if y == 25897748 {
		goto ab
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bs != 111 {
		g = c
		h = w
		goto a
	}
	if uint32(q) < 2 {
		goto ac
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if bt != 116 {
		g = c
		h = w
		goto a
	}
	if q == 2 {
		goto ad
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if bu != 104 {
		g = c
		h = w
		goto a
	}
	if uint32(q) < 4 {
		goto ae
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if bv != 101 {
		g = c
		h = w
		goto a
	}
	if q == 4 {
		g = c
		h = x
		goto a
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	g = c
	h = base.B2i32(bw == 114) & base.B2i32(q == 5)
	goto a
f:
	if p != 5 {
		goto d
	}
	goto i
r:
	G = bj
	goto s
t:
	an = R
	goto u
v:
	S = an
	goto w
x:
	p = am
	goto y
z:
	aq = ai
	goto A
S:
	s = bq
	goto T
U:
	au = s
	goto V
W:
	q = au
	goto X
Y:
	g = c
	h = x
	goto a
Z:
	aw = E
	goto aa
ab:
	g = c
	h = x
	goto a
ac:
	g = c
	h = x
	goto a
ad:
	g = c
	h = x
	goto a
ae:
	g = c
	h = x
	goto a
c:
	if e&1 != 0 {
		goto af
	}
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aJ&1 != 0 {
		l = e
		o = aI
		n = i
		j = k
		goto b
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = base.I32_extend16_s(aJ)
	if W < 0 {
		goto ag
	}
	H = W >> 5
ah:
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if X < H {
		goto ai
	}
	aL = H
aj:
	aM = 0
	if aM <= X {
		goto ak
	}
	Y = aM
al:
	aN = H - Y
	if aK < aN {
		goto am
	}
	u = aN
an:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e&2 != 0 {
		goto ao
	}
	Z = bO
ap:
	if Z == 0 {
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = base.I32_extend16_s(e)
	if aP < 0 {
		goto ar
	}
	B = aP >> 5
as:
	aQ = 0
	if aQ < B {
		goto at
	}
	C = aQ
au:
	if u < C {
		goto av
	}
	aa = C
aw:
	if aa <= 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W&2 != 0 {
		goto ax
	}
	aR = bQ
ay:
	aS = Y<<1 + aR
	aT = Z + B>>31&B<<1
	if aS == aT {
		goto l
	}
	ab = aS
	ac = aT
	aU = aa + 1
az:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bR != bS {
		l = e
		o = aI
		n = i
		j = k
		goto b
	}
	aV = 2
	aW = 1
	aX = aU - aW
	if aW < aX {
		ab = ab + aV
		ac = ac + aV
		aU = aX
		goto az
	}
l:
	aY = base.B2i32(u == C)
	if u != C {
		l = e
		o = aY
		n = i
		j = k
		goto b
	}
	g = e
	h = aY
	goto a
B:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bX
	if 0 <= f {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	goto e
C:
	base.MemoryCopy(m, E, b+22, az)
	goto D
g:
	if r == 5 {
		l = f
		o = P
		n = i
		j = k
		goto b
	}
	e = f
	goto c
E:
	t = bF
	goto F
G:
	aF = t
	goto H
I:
	r = aF
	goto J
K:
	aH = E
	goto L
af:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	V = bM & 1
	if V != 0 {
		g = e
		h = V
		goto a
	}
	l = e
	o = V
	n = i
	j = k
	goto b
ag:
	H = bN
	goto ah
ai:
	aL = X
	goto aj
ak:
	Y = aL
	goto al
am:
	u = aK
	goto an
ao:
	Z = E
	goto ap
aq:
	aO = base.B2i32(u == 0)
	if u == 0 {
		g = e
		h = aO
		goto a
	}
	l = e
	o = aO
	n = i
	j = k
	goto b
ar:
	B = bP
	goto as
at:
	C = B
	goto au
av:
	aa = u
	goto aw
ax:
	aR = ai
	goto ay
M:
	a1 = a0
	goto N
}
func Fn10622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, av, aw, ax, B, ay, C, az, D, aA, aB, aC, E, aD, F int32
	var aE, G, H, I, i, J, K, g, L, N, j, O, P, Q, R, S int32
	var u, w, T, d, aF, e, x, aG, h, U, aH, y, v, aI, aJ, V int32
	var aK, W, z, aL, X, aM, Y, aN, Z, k, l, aO, aP, aa, aQ, aR int32
	var aS, ab, aT, n, aU, aV, ac, aW, ad, o, aX, aY, ae, aZ, af, p int32
	var a0, a1, ag, a2, q, a3, a4, ah, a5, ai, r, a6, a7, aj, a8, ak int32
	var s, a9, ba, al, bb, t, bc, bd, am, be, an, bf, bg, A, f, bh int32
	var ao, ap, aq, ar, as, at, bi int32
	_, _, _, _, _, _, _, _, _, _, _ = aN, aQ, aT, aW, aZ, a2, a5, a8, bb, be, bi
	au = m.G0
	c = au - 16
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < av {
		goto j
	}
	if uint32(l1-86400000) <= 4122167296 {
		goto k
	}
	I = l1 >> 31
	i = l1 ^ I - I
	J = 3600000
	K = base.I32_div_u_s(i, J)
	g = i - K*J
	L = 60000
	N = base.I32_div_u_s(g, L)
	j = g - N*L
	O = base.I32_div_u_s(j&65535, int32(1000))
	if 0 <= l1 {
		goto l
	}
	if 999 < uint32(j) {
		u = 820
		goto c
	}
	if uint32(g) < 60000 {
		goto m
	}
	R = 816
n:
	if l2 != 0 {
		goto o
	}
	S = 816
p:
	u = S
c:
	w = *(*int32)(unsafe.Add(a, uint32(u+l0)))
	T = 0
	m.StepsLeft = b - 1
	d = Fn8750(m, l3, l0+680, T)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T < aF {
		goto q
	}
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+748)))
	if A < 0 {
		goto s
	}
	f = A >> 5
t:
	if f == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if A&2 != 0 {
		goto u
	}
	ao = bh
v:
	ap = f >> 31 & f
	aq = f - ap
	if f < aq {
		goto w
	}
	ar = aq
x:
	as = 0
	if as <= f {
		goto y
	}
	at = as
z:
	m.StepsLeft = b - 1
	bi = Fn8749(m, d, ao, ap, at)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aw&4 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	B = ax - 4
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ay - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	D = az - 4
	if D == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
e:
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aA)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	goto d
k:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aB&4 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aD - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	G = aE - 4
	if G == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
f:
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	goto d
l:
	if 999 < uint32(j) {
		u = 812
		goto c
	}
	if uint32(g) < 60000 {
		goto A
	}
	P = 808
B:
	if l2 != 0 {
		goto C
	}
	Q = 808
D:
	u = Q
	goto c
A:
	P = 824
	goto B
C:
	Q = P
	goto D
m:
	R = 828
	goto n
o:
	S = R
	goto p
q:
	e = l0 + 572
	x = 36000000
	aG = base.I32_div_u_s(i, x)
	h = 2
	U = 600000
	aH = base.I32_div_u_s(g, U)
	y = 255
	v = 10
	aI = base.I32_rem_u_s(K&y, v)
	aJ = base.I32_rem_u_s(N&y, v)
	V = base.I32_div_u_s(O, v)
	aK = base.B2i32(uint32(i) < uint32(x))
	W = 0
	z = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	X = *(*int32)(unsafe.Add(a, uint32(aL+z<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	switch aM {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	case 4:
		goto I
	}
a:
	an = z + 1
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if an < bf {
		z = an
		goto E
	}
	goto r
I:
	if base.B2i32(9999 < uint32(j)) == 0 {
		goto J
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+V<<(uint(h)%32))))
	if uint32(s) <= 65535 {
		goto K
	}
	if 1114111 < uint32(s) {
		goto g
	}
	a9 = s&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a9)
	ba = int32(uint32(s)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ba)
	al = 2
L:
	m.StepsLeft = b - 1
	bb = Fn8749(m, d, c+12, 0, al)
	a = m.M
	b = m.StepsLeft
g:
	t = *(*int32)(unsafe.Add(a, uint32(e+(O-V*v)&y<<(uint(h)%32))))
	if uint32(t) <= 65535 {
		goto M
	}
	if 1114111 < uint32(t) {
		goto a
	}
	bc = t&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bc)
	bd = int32(uint32(t)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bd)
	am = 2
N:
	m.StepsLeft = b - 1
	be = Fn8749(m, d, c+12, 0, am)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	if base.B2i32(599999 < uint32(g)) == 0 {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+aH<<(uint(h)%32))))
	if uint32(p) <= 65535 {
		goto P
	}
	if 1114111 < uint32(p) {
		goto h
	}
	a0 = p&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a0)
	a1 = int32(uint32(p)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(a1)
	ag = 2
Q:
	m.StepsLeft = b - 1
	a2 = Fn8749(m, d, c+12, 0, ag)
	a = m.M
	b = m.StepsLeft
h:
	q = *(*int32)(unsafe.Add(a, uint32(e+aJ<<(uint(h)%32))))
	if uint32(q) <= 65535 {
		goto R
	}
	if 1114111 < uint32(q) {
		goto a
	}
	a3 = q&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a3)
	a4 = int32(uint32(q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(a4)
	ah = 2
S:
	m.StepsLeft = b - 1
	a5 = Fn8749(m, d, c+12, 0, ah)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	Z = 0
	if aK&base.B2i32(l2 == W) == Z {
		goto T
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l) <= 65535 {
		goto U
	}
	if 1114111 < uint32(l) {
		goto b
	}
	aO = l&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aO)
	aP = int32(uint32(l)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aP)
	aa = 2
V:
	m.StepsLeft = b - 1
	aQ = Fn8749(m, d, c+12, 0, aa)
	a = m.M
	b = m.StepsLeft
b:
	n = *(*int32)(unsafe.Add(a, uint32(e+aI<<(uint(h)%32))))
	if uint32(n) <= 65535 {
		goto W
	}
	if 1114111 < uint32(n) {
		goto a
	}
	aU = n&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aU)
	aV = int32(uint32(n)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aV)
	ac = 2
X:
	m.StepsLeft = b - 1
	aW = Fn8749(m, d, c+12, 0, ac)
	a = m.M
	b = m.StepsLeft
	goto a
F:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	aN = Fn8749(m, d, Y, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	goto a
i:
	m.StepsLeft = b - 1
	aT = Fn8749(m, d, c+12, Z, ab)
	a = m.M
	b = m.StepsLeft
	goto b
Y:
	if 1114111 < uint32(k) {
		goto b
	}
	aR = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aR)
	aS = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aS)
	ab = 2
	goto i
T:
	if uint32(i) < uint32(x) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+aG<<(uint(h)%32))))
	if 65535 < uint32(k) {
		goto Y
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(k)
	ab = 1
	goto i
U:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(l)
	aa = 1
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(n)
	ac = 1
	goto X
O:
	ad = base.B2i32(uint32(g) < uint32(U))
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(o) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(o) {
		goto ab
	}
	aX = o&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aX)
	aY = int32(uint32(o)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aY)
	ae = 2
ac:
	m.StepsLeft = b - 1
	aZ = Fn8749(m, d, c+12, 0, ae)
	a = m.M
	b = m.StepsLeft
ab:
	af = ad - 1
	if af != 0 {
		ad = af
		goto Z
	}
	goto h
aa:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(o)
	ae = 1
	goto ac
P:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(p)
	ag = 1
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(q)
	ah = 1
	goto S
J:
	ai = base.B2i32(uint32(j) < 10000)
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r) <= 65535 {
		goto ae
	}
	if 1114111 < uint32(r) {
		goto af
	}
	a6 = r&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a6)
	a7 = int32(uint32(r)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(a7)
	aj = 2
ag:
	m.StepsLeft = b - 1
	a8 = Fn8749(m, d, c+12, 0, aj)
	a = m.M
	b = m.StepsLeft
af:
	ak = ai - 1
	if ak != 0 {
		ai = ak
		goto ad
	}
	goto g
ae:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(r)
	aj = 1
	goto ag
K:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(s)
	al = 1
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(t)
	am = 1
	goto N
s:
	f = bg
	goto t
u:
	ao = l0 + 750
	goto v
w:
	ar = f
	goto x
y:
	at = ar
	goto z
}
func Fn10816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cF, f, cG, a0, cH, a1, a2, cI, cJ, a3, cK, cL, k, at, au int32
	var a4, av, aw, R, a5, ax, cM, cN, S, cO, a6, a7, a8, cP, ay, D int32
	var cQ, az, a9, ba, cR, bb, bc, bd, aA, T, cS, cT, be, bf, U, bg int32
	var cU, aB, V, bh, aC, bi, E, cV, bj, aD, aE, bk, W, cW, bl, aF int32
	var bm, cX, bn, cY, X, bo, bp, bq, t, i, h, br, cZ, u, c0, aG int32
	var bs, bt, bu, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, c int32
	var bv, dd, v, de, aH, bw, bx, by, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, bz, dr, w, ds, aI, bA, bB, bC, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, bD, F, dG, bE, K, Y, bF int32
	var aJ, dH, dI, dJ, aK, Z, bG, bH, j, dK, x, dL, aL, bI, bJ, bK int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bL, dY, y, dZ int32
	var aM, bM, bN, bO, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var bP, ec, ed, bQ, J, r, e, d, bR, ee, z, ef, aN, bS, bT, bU int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, g, n, p, es int32
	var aa, et, eu, L, ev, ew, ex, ey, ez, eA, eB, eC, eD, o, bV, eE int32
	var A, eF, aO, bW, bX, bY, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, bZ, eS, N, eT, eU, aP, b0, aQ, b1, eV, b2, eW, eX, eY int32
	var eZ, e0, b3, e1, e2, e3, e4, e5, e6, e7, b4, b5, G, q, e8, ab int32
	var e9, fa, O, fb, fc, fd, fe, ff, fg, fh, fi, fj, B, fk, b6, C int32
	var b7, ac, fl, b8, aR, b9, ad, ca, cb, fm, fn, cc, ae, fo, cd, aS int32
	var ce, af, cf, cg, fp, fq, aT, aU, fr, ch, aV, ag, fs, ci, cj, ck int32
	var ah, ai, aj, ft, cl, ak, fu, cm, cn, fv, fw, al, co, cp, cq, P int32
	var fx, aW, fy, cr, cs, l, am, ct, an, fz, cu, aX, cv, ao, cw, cx int32
	var fA, fB, cy, ap, fC, cz, aY, cA, aq, cB, cC, fD, fE, fF, fG, fH int32
	var H, fI, cD, Q, ar, cE, aZ, fJ, fK, fL, as, fM, fN, fO, fP, fQ int32
	var s int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dm, dq, dA, dE, dT, dX, d7, eb, eN, eR, eY, eZ, e6, fy
	I = 0
	cF = m.G0
	f = cF - 464
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I < cG {
		s = I
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a0&1 == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	s = I
a:
	m.G0 = f + 464
	m.StepsLeft = b
	return s
M:
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if cI == 0 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[76]))
	if a7 <= 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	s = I
	goto a
K:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = base.I32_extend16_s(a0)
	if a1 < 0 {
		goto O
	}
	a2 = a1 >> 5
P:
	if a2 < 129 {
		goto M
	}
	goto L
O:
	a2 = cH
	goto P
s:
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = 0
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a8&1 != 0 {
		goto Q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = base.I32_extend16_s(a8)
	if ay < 0 {
		goto R
	}
	D = ay >> 5
S:
	if uint32(D-130) < 4294967167 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay&2 != 0 {
		goto T
	}
	az = cQ
U:
	a9 = f + 176
	if az == a9 {
		goto t
	}
	ba = D << 1
	if ba == 0 {
		goto u
	}
	base.MemoryCopy(m, a9, az, ba)
u:
	if uint32(D) <= 128 {
		goto V
	}
	if D == 129 {
		goto W
	}
	bb = 15
X:
	bc = bb
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = bc
v:
	bd = f + 176
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bd
	aA = bd
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if T == 0 {
		goto aa
	}
	if uint32(T) <= 127 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	s = 0
	goto a
N:
	cJ = 1
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(cJ)
	a3 = 0
	cK = 4
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cL <= a3 {
		goto ad
	}
ae:
	S = 0
w:
	*(*int32)(unsafe.Add(a, _consts[77])) = S
	if S == 0 {
		goto af
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cO <= 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
ag:
	*(*int32)(unsafe.Add(a, _consts[78])) = 6563
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[76])) = a6
	if 0 < a6 {
		s = I
		goto a
	}
	goto s
ad:
	m.StepsLeft = b - 1
	k = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1056964608
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = at
	au = at * 12
	if au == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	av = Fn1061(m, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av == 0 {
		goto ak
	}
	aw = av
al:
	R = aw
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 0
	a5 = R + 12
	if uint32(a5) < uint32(au+aw) {
		R = a5
		goto am
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ax
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+49)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(at), float32(0.5)))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax < cN {
		goto x
	}
	S = k
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	S = 0
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto ae
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto x
aj:
	a4 = 25542640
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	aw = a4
	goto al
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto ah
Q:
	bc = 1
	goto Y
t:
	if D < 0 {
		goto v
	}
	goto u
R:
	D = cP
	goto S
T:
	az = l0 + 6
	goto U
V:
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(f+176+D<<1))) = uint16(cR)
	goto v
W:
	bb = -124
	goto X
aa:
	cT = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	be = Fn8593(m, cT, f+176)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		s = be
		goto a
	}
	bf = 2147483647
	U = f + 32
	bg = 129
	if base.B2i32(U == 0)|0 != 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aB < 0 {
		goto an
	}
	V = aB >> 5
ao:
	bh = 0
	if V <= bh {
		goto ap
	}
	aC = bh
aq:
	bi = V - aC
	if bf < bi {
		goto ar
	}
	E = bi
as:
	if E <= bg {
		goto at
	}
au:
	if E < bg {
		goto av
	}
l:
	bn = U | 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if cY != 0 {
		goto aw
	}
ax:
	t = 0
	i = f + 448
	m.StepsLeft = b - 1
	h = Fn8848(m, t, t, 25910048, 2, i)
	a = m.M
	b = m.StepsLeft
	br = 25910060
	cZ = m.G0
	u = cZ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = br
	if i == t {
		c = t
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < c0 {
		c = t
		goto e
	}
	if h == 0 {
		goto ay
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if base.B2i32(aG&-268435456 != 536870912)&base.B2i32(aG&-536870912 != 1073741824) == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
	c = t
e:
	m.G0 = u + 16
	bv = 25910068
	dd = m.G0
	v = dd - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bv
	if i == 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < de {
		goto f
	}
	if c == 0 {
		goto aA
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aH&-268435456 != 536870912)&base.B2i32(aH&-536870912 != 1073741824) == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
f:
	m.G0 = v + 16
	bz = f + 32
	dr = m.G0
	w = dr - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	if i == 0 {
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ds {
		goto g
	}
	if c == 0 {
		goto aC
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aI&-268435456 != 536870912)&base.B2i32(aI&-536870912 != 1073741824) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
g:
	m.G0 = w + 16
	dF = *(*int32)(unsafe.Add(a, uint32(f)+448))
	if dF <= 0 {
		goto aE
	}
	Z = I
aF:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = bG
	bH = 25910077
	j = f + 448
	dK = m.G0
	x = dK - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bH
	if j == bG {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dL {
		goto h
	}
	if h == 0 {
		goto aG
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if base.B2i32(aL&-268435456 != 536870912)&base.B2i32(aL&-536870912 != 1073741824) == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 17
h:
	m.G0 = x + 16
	bL = 25910068
	dY = m.G0
	y = dY - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bL
	if j == 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dZ {
		goto i
	}
	if c == 0 {
		goto aI
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aM&-268435456 != 536870912)&base.B2i32(aM&-536870912 != 1073741824) == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 17
i:
	m.G0 = y + 16
	m.StepsLeft = b - 1
	bP = Fn8857(m, c, f+32, 0, j)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		goto aK
	}
aL:
	ed = m.G0
	bQ = 16
	J = ed - bQ
	m.G0 = J
	r = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = r
	e = J + 12
	m.StepsLeft = b - 1
	d = Fn8848(m, r, r, 8575778, 2, e)
	a = m.M
	b = m.StepsLeft
	bR = 8445920
	ee = m.G0
	z = ee - bQ
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bR
	if e == r {
		g = r
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ef {
		g = r
		goto j
	}
	if d == 0 {
		goto aM
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(aN&-268435456 != 536870912)&base.B2i32(aN&-536870912 != 1073741824) == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	g = r
j:
	m.G0 = z + 16
	m.StepsLeft = b - 1
	n = Fn10597(m, g, l0, e)
	a = m.M
	b = m.StepsLeft
	p = 0
	es = m.G0
	aa = es - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = p
	if e == p {
		o = p
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < et {
		o = p
		goto b
	}
	if g == 0 {
		goto aO
	}
	if n < 0 {
		goto y
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if eu <= n {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(L) >> 28) {
	case 0, 6:
		goto aP
	case 1, 7, 14:
		goto aQ
	case 2, 4, 5:
		goto aR
	case 3:
		goto aS
	case 8, 9:
		goto aT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	o = p
b:
	m.G0 = aa + 16
	bV = 8445751
	eE = m.G0
	A = eE - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bV
	if e == 0 {
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < eF {
		goto k
	}
	if d == 0 {
		goto aU
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(aO&-268435456 != 536870912)&base.B2i32(aO&-536870912 != 1073741824) == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
k:
	m.G0 = A + 16
	bZ = 0
	eS = m.G0
	N = eS - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bZ
	if e == bZ {
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < eT {
		goto d
	}
	if d == 0 {
		goto aW
	}
	if n < 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if eU <= n {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+88))
	b0 = int32(uint32(aP) >> 28)
	if 14 < uint32(b0) {
		goto d
	}
	aQ = int32(1) << (uint(b0) % 32)
	if aQ&16579 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	eZ = Fn8839(m, d, d, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = N + 16
	if d == 0 {
		C = o
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 0 < e7 {
		C = o
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if b4&-268435456 != 1879048192 {
		C = o
		goto m
	}
	b5 = 4
	G = b4 << (uint(b5) % 32) >> (uint(b5) % 32)
	q = 0
	e8 = m.G0
	ab = e8 - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	if e == q {
		B = q
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < e9 {
		B = q
		goto c
	}
	if g == 0 {
		goto aY
	}
	if G < 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if fa <= G {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(O) >> 28) {
	case 0, 6:
		goto aZ
	case 1, 7, 14:
		goto a0
	case 2, 4, 5:
		goto a1
	case 3:
		goto a2
	case 8, 9:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	B = q
c:
	m.G0 = ab + 16
	fk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 0 < fk {
		goto a4
	}
	b6 = B
a5:
	C = b6
m:
	if g == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b7 != 0 {
		goto a6
	}
a7:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = 0
	if base.B2i32(aR == b9)|base.B2i32(aR == 25542640) == b9 {
		goto a8
	}
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = 0
	if base.B2i32(ad == 25542640)|base.B2i32(ad == ca)|base.B2i32(ad == g+20) == ca {
		goto ba
	}
bb:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cb
	fm = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(fm != 19700503) != 0 {
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if fn != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
n:
	if d == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cc != 0 {
		goto bc
	}
bd:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = 0
	if base.B2i32(aS == ce)|base.B2i32(aS == 25542640) == ce {
		goto be
	}
bf:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cf = 0
	if base.B2i32(af == 25542640)|base.B2i32(af == cf)|base.B2i32(af == d+20) == cf {
		goto bg
	}
bh:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg
	fp = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(fp != 19700503) != 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if fq != 19641227 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = J + 16
	if C != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	l = 0
	am = Z
p:
	if c == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ct != 0 {
		goto bj
	}
bk:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = 0
	if base.B2i32(aX == cv)|base.B2i32(aX == 25542640) == cv {
		goto bl
	}
bm:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = 0
	if base.B2i32(ao == 25542640)|base.B2i32(ao == cw)|base.B2i32(ao == c+20) == cw {
		goto bn
	}
bo:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cx
	fA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(fA != 19700503) != 0 {
		goto q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if fB != 19641227 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
q:
	if h == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cy != 0 {
		goto bp
	}
bq:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cA = 0
	if base.B2i32(aY == cA)|base.B2i32(aY == 25542640) == cA {
		goto br
	}
bs:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = 0
	if base.B2i32(aq == 25542640)|base.B2i32(aq == cB)|base.B2i32(aq == h+20) == cB {
		goto bt
	}
bu:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = cC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(fD != 19700503) != 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if fE != 19641227 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
r:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fF {
		s = l
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	fH = Fn8593(m, fG, f+176)
	a = m.M
	b = m.StepsLeft
	if fH != 0 {
		goto B
	}
	H = 0
	fI = m.G0
	cD = 16
	Q = fI - cD
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = H
	ar = Q + 12
	m.StepsLeft = b - 1
	cE = Fn8848(m, H, H, 8575778, 2, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ = Fn8855(m, cE, 8445920, H, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fJ = Fn10597(m, aZ, l0, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fK = Fn8847(m, aZ, fJ, H, ar)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	Fn8838(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, cE)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + cD
	if fL <= H {
		goto bv
	}
	as = H
bw:
	if as == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	fM = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f)+456)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+452)) = l
	m.StepsLeft = b - 1
	Fn8594(m, f+460, fM, f+24, f+20, 3, l1)
	a = m.M
	b = m.StepsLeft
B:
	if am == 0 {
		s = l
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fN {
		s = l
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	fP = Fn8593(m, fO, l)
	a = m.M
	b = m.StepsLeft
	if fP != 0 {
		s = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	fQ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f)+456)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+452)) = l
	m.StepsLeft = b - 1
	Fn8594(m, f+460, fQ, f+16, f+12, 3, l1)
	a = m.M
	b = m.StepsLeft
	s = l
	goto a
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cS)>>(uint(T)%32))&1 != 0 {
		aA = aA + 2
		goto Z
	}
	goto ac
an:
	V = cU
	goto ao
ap:
	aC = V
	goto aq
ar:
	E = bf
	goto as
at:
	if 0 < E {
		goto bx
	}
by:
	if E < 0 {
		goto l
	}
	goto au
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB&2 != 0 {
		goto bz
	}
	bj = cV
bA:
	aD = U
	aE = aC<<1 + bj
	bk = E + 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32(W) <= 127 {
		goto bC
	}
bD:
	bl = 0
bE:
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bl)
	aF = 1
	bm = bk - aF
	if aF < bm {
		aD = aD + aF
		aE = aE + 2
		bk = bm
		goto bB
	}
	goto by
bz:
	bj = l0 + 6
	goto bA
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cW)>>(uint(W)%32))&1 != 0 {
		bl = W
		goto bE
	}
	goto bD
av:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(U+E))) = uint8(cX)
	goto l
aw:
	X = bn
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bo == 47 {
		goto bG
	}
	bq = bo
bH:
	if bq != 0 {
		X = X + 1
		goto bF
	}
	goto ax
bG:
	bp = 58
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bp)
	bq = bp
	goto bH
ay:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	c = t
	goto e
az:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = u + 8
	m.StepsLeft = b - 1
	bu = Fn8891(m, bs+20, aG, u+4, bt)
	a = m.M
	b = m.StepsLeft
	if bu == -1 {
		goto bI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	da = *(*int32)(unsafe.Add(a, uint32(h+12)))
	db = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	dc = Fn8846(m, bs, bu, c9, -1, da, db, 0, t, i)
	a = m.M
	b = m.StepsLeft
	c = dc
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	c = t
	goto e
bI:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = br
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+92)))
	if c1 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	c2 = Fn8856(m, h, bt, u+12, i)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < c3 {
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	c8 = Fn8846(m, c2, c4, c5, -1, c6, c7, 0, t, i)
	a = m.M
	b = m.StepsLeft
	c = c8
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto f
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = v + 8
	m.StepsLeft = b - 1
	by = Fn8891(m, bw+20, aH, v+4, bx)
	a = m.M
	b = m.StepsLeft
	if by == -1 {
		goto bJ
	}
	dn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	do = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	dq = Fn8846(m, bw, by, dn, -1, do, dp, 0, c, i)
	a = m.M
	b = m.StepsLeft
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bv
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if df == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	dg = Fn8856(m, c, bx, v+12, i)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < dh {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	dm = Fn8846(m, dg, di, dj, -1, dk, dl, 0, c, i)
	a = m.M
	b = m.StepsLeft
	goto f
aC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto g
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = w + 8
	m.StepsLeft = b - 1
	bC = Fn8891(m, bA+20, aI, w+4, bB)
	a = m.M
	b = m.StepsLeft
	if bC == -1 {
		goto bK
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	dE = Fn8846(m, bA, bC, dB, -1, dC, dD, 0, c, i)
	a = m.M
	b = m.StepsLeft
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	goto g
bK:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if dt == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	du = Fn8856(m, c, bB, w+12, i)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < dv {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	dA = Fn8846(m, du, dw, dx, -1, dy, dz, 0, c, i)
	a = m.M
	b = m.StepsLeft
	goto g
aE:
	bD = 1
	F = 0
	dG = m.G0
	bE = 16
	K = dG - bE
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = F
	Y = K + 12
	m.StepsLeft = b - 1
	bF = Fn8848(m, F, F, 8575778, 2, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn8855(m, bF, 8445920, F, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dH = Fn10597(m, aJ, l0, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dI = Fn8847(m, aJ, dH, F, Y)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	Fn8838(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + bE
	if dJ <= F {
		goto bL
	}
	aK = F
bM:
	if aK != 0 {
		l = aK
		am = bD
		goto p
	}
	Z = bD
	goto aF
bL:
	aK = dI
	goto bM
aG:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto h
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = x + 8
	m.StepsLeft = b - 1
	bK = Fn8891(m, bI+20, aL, x+4, bJ)
	a = m.M
	b = m.StepsLeft
	if bK == -1 {
		goto bN
	}
	dU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	dX = Fn8846(m, bI, bK, dU, -1, dV, dW, 0, c, j)
	a = m.M
	b = m.StepsLeft
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	goto h
bN:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bH
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+92)))
	if dM == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	dN = Fn8856(m, h, bJ, x+12, j)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dO {
		goto F
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dS = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	dT = Fn8846(m, dN, dP, dQ, -1, dR, dS, 0, c, j)
	a = m.M
	b = m.StepsLeft
	goto h
aI:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto i
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = y + 8
	m.StepsLeft = b - 1
	bO = Fn8891(m, bM+20, aM, y+4, bN)
	a = m.M
	b = m.StepsLeft
	if bO == -1 {
		goto bO
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ea = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	eb = Fn8846(m, bM, bO, d8, -1, d9, ea, 0, c, j)
	a = m.M
	b = m.StepsLeft
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	goto i
bO:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bL
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if d0 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	d1 = Fn8856(m, c, bN, y+12, j)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < d2 {
		goto G
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	d7 = Fn8846(m, d1, d3, d4, -1, d5, d6, 0, c, j)
	a = m.M
	b = m.StepsLeft
	goto i
aK:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+448))
	if ec <= 0 {
		l = bP
		am = Z
		goto p
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = r
	goto j
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = z + 8
	m.StepsLeft = b - 1
	bU = Fn8891(m, bS+20, aN, z+4, bT)
	a = m.M
	b = m.StepsLeft
	if bU == -1 {
		goto bP
	}
	eo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	er = Fn8846(m, bS, bU, eo, -1, ep, eq, 0, r, e)
	a = m.M
	b = m.StepsLeft
	g = er
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	g = r
	goto j
bP:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bR
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eg == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	eh = Fn8856(m, d, bT, z+12, e)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ei {
		goto H
	}
	ej = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+8))
	el = *(*int32)(unsafe.Add(a, uint32(d+12)))
	em = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	en = Fn8846(m, eh, ej, ek, -1, el, em, 0, r, e)
	a = m.M
	b = m.StepsLeft
	g = en
	goto j
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	o = p
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	o = p
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	o = p
	goto b
aS:
	m.StepsLeft = b - 1
	eD = Fn8843(m, g, L, n, p, e)
	a = m.M
	b = m.StepsLeft
	o = eD
	goto b
aT:
	eA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	eB = Fn8894(m, eA+20, L, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eC = Fn8843(m, g, eB, n, p, e)
	a = m.M
	b = m.StepsLeft
	o = eC
	goto b
aR:
	ex = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ey = Fn8892(m, ex+20, L, n, aa+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ez = Fn8843(m, g, ey, n, p, e)
	a = m.M
	b = m.StepsLeft
	o = ez
	goto b
aP:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ew = Fn8876(m, ev+20, L, p)
	a = m.M
	b = m.StepsLeft
	o = ew
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto k
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = A + 8
	m.StepsLeft = b - 1
	bY = Fn8891(m, bW+20, aO, A+4, bX)
	a = m.M
	b = m.StepsLeft
	if bY == -1 {
		goto bQ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	eR = Fn8846(m, bW, bY, eO, -1, eP, eQ, 0, d, e)
	a = m.M
	b = m.StepsLeft
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto k
bQ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bV
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eG == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	eH = Fn8856(m, d, bX, A+12, e)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < eI {
		goto I
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	eN = Fn8846(m, eH, eJ, eK, -1, eL, eM, 0, d, e)
	a = m.M
	b = m.StepsLeft
	goto k
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto d
bR:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = 12
	m.StepsLeft = b - 1
	e1 = Fn8892(m, e0+20, aP, n, N+b3)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(d+b3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	e6 = Fn8846(m, e2, e1, e3, n, e4, e5, 0, d, e)
	a = m.M
	b = m.StepsLeft
	goto d
aX:
	if aQ&52 != 0 {
		goto bR
	}
	if aQ&768 == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	eV = Fn8894(m, b1+20, aP, n)
	a = m.M
	b = m.StepsLeft
	b2 = 0
	eW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	eY = Fn8846(m, b1, eV, b2, n, eW, eX, b2, d, e)
	a = m.M
	b = m.StepsLeft
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	B = q
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	B = q
	goto c
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	B = q
	goto c
a2:
	m.StepsLeft = b - 1
	fj = Fn8843(m, g, O, G, q, e)
	a = m.M
	b = m.StepsLeft
	B = fj
	goto c
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	fh = Fn8894(m, fg+20, O, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fi = Fn8843(m, g, fh, G, q, e)
	a = m.M
	b = m.StepsLeft
	B = fi
	goto c
a1:
	fd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	fe = Fn8892(m, fd+20, O, G, ab+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ff = Fn8843(m, g, fe, G, q, e)
	a = m.M
	b = m.StepsLeft
	B = ff
	goto c
aZ:
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	fc = Fn8876(m, fb+20, O, q)
	a = m.M
	b = m.StepsLeft
	B = fc
	goto c
a4:
	b6 = o
	goto a5
a6:
	ac = b7
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fl - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if b8 != 0 {
		ac = b8
		goto bS
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	ae = cc
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = fo - 1
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if cd != 0 {
		ae = cd
		goto bT
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	aT = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT + 2
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(aT+C))))
	if fr != 0 {
		aT = aU
		goto bU
	}
	ch = aU - 2
	aV = ch >> 1
	if aV <= 0 {
		goto J
	}
	if ch&2 != 0 {
		goto bV
	}
	cj = C
	ck = f + 32
bW:
	if aU == 4 {
		goto J
	}
	ah = cj
	ai = ck
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if uint32(aj) <= 127 {
		goto bY
	}
bZ:
	cl = 0
b0:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cl)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ah+2))))
	if uint32(ak) <= 127 {
		goto b1
	}
b2:
	cm = 0
b3:
	cn = ai + 1
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(cm)
	if f+aV+31 != cn {
		ah = ah + 4
		ai = ai + 2
		goto bX
	}
J:
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(f+32+aV))) = uint8(fv)
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if fw != 0 {
		goto b4
	}
b5:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = P
	m.StepsLeft = b - 1
	fx = Fn8857(m, c, f+32, P, f+448)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(f)+448))
	fy = base.B2i32(P < aW)
	if P < aW {
		goto b6
	}
	cr = fx
b7:
	if P < aW {
		goto b8
	}
	cs = Z
b9:
	l = cr
	am = cs
	goto p
bV:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(ag) <= 127 {
		goto ca
	}
cb:
	ci = 0
cc:
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(ci)
	cj = C + 2
	ck = f + 32 | 1
	goto bW
ca:
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(fs)>>(uint(ag)%32))&1 != 0 {
		ci = ag
		goto cc
	}
	goto cb
bY:
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(ft)>>(uint(aj)%32))&1 != 0 {
		cl = aj
		goto b0
	}
	goto bZ
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(fu)>>(uint(ak)%32))&1 != 0 {
		cm = ak
		goto b3
	}
	goto b2
b4:
	al = bn
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if co == 47 {
		goto ce
	}
	cq = co
cf:
	if cq != 0 {
		al = al + 1
		goto cd
	}
	goto b5
ce:
	cp = 58
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cp)
	cq = cp
	goto cf
b6:
	cr = C
	goto b7
b8:
	cs = 1
	goto b9
bj:
	an = ct
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(an)+64))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = fz - 1
	cu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if cu != 0 {
		an = cu
		goto cg
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto bo
bp:
	ap = cy
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = fC - 1
	cz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if cz != 0 {
		ap = cz
		goto ch
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	as = fK
	goto bw
}
func Fn10844(m *base.Module, l0 float64) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j := m.M
	var aA, b, c, a, aB, I, J, K, L, w, N, O, x, aC int32
	var y int64
	var g, z, P, Q, R, k, s, S, T, U, p, V, W, X, A, Y float64
	var t, B, C, Z, aa, ab, ac, ad, aD, ae, aE, D, af, ag, ah, E float64
	var ai, aj, ak, aF, n, o, F, al, am, an, q, G, h, ao, u, ap float64
	var aq, e, ar, as, at, v, au, av, f, aw, ax, ay, r, H, i, az float64
	var l float64
	_, _ = aB, aC
	aA = m.G0
	b = aA - 48
	m.G0 = b
	y = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(y) >> 32))
	a = c & 2147483647
	if uint32(a) <= 1072243195 {
		goto j
	}
	if 2146435072 <= uint32(a) {
		goto k
	}
	if uint32(a) <= 1074752122 {
		goto l
	}
	if uint32(a) <= 1075594811 {
		goto m
	}
	if 1094263290 < uint32(a) {
		goto n
	}
b:
	I = int32(uint32(a) >> 20)
	k = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	s = base.F64_add(l0, base.F64_mul(k, float64(-1.5707963267341256)))
	S = base.F64_mul(k, float64(6.077100506506192e-11))
	T = base.F64_sub(s, S)
	if I-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(T))>>52))&2047 < 17 {
		t = T
		B = s
		C = S
		goto c
	}
	U = base.F64_mul(k, float64(6.077100506303966e-11))
	p = base.F64_sub(s, U)
	V = base.F64_sub(base.F64_mul(k, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(s, p), U))
	W = base.F64_sub(p, V)
	if I-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(W))>>52))&2047 < 50 {
		goto o
	}
	X = base.F64_mul(k, float64(2.0222662487111665e-21))
	A = base.F64_sub(p, X)
	Y = base.F64_sub(base.F64_mul(k, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(p, A), X))
	t = base.F64_sub(A, Y)
	B = A
	C = Y
c:
	n = t
	x = base.I32_trunc_sat_f64_s(k)
	o = base.F64_sub(base.F64_sub(B, t), C)
d:
	switch x&3 - 1 {
	case 0:
		v = n
		au = o
		goto e
	case 1:
		q = n
		G = o
		goto f
	case 2:
		u = n
		ap = o
		goto g
	default:
		r = n
		H = o
	}
p:
	i = base.F64_mul(r, r)
	az = base.F64_mul(r, i)
	l = base.F64_sub(r, base.F64_add(base.F64_mul(az, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(i, base.F64_sub(base.F64_mul(H, float64(0.5)), base.F64_mul(az, base.F64_add(base.F64_mul(base.F64_mul(i, base.F64_mul(i, i)), base.F64_add(base.F64_mul(i, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), H)))
a:
	m.G0 = b + 48
	m.StepsLeft = d
	return l
j:
	if base.B2i32(base.I32_trunc_sat_f64_s(l0) == 0)&base.B2i32(uint32(a) <= 1045430271) != 0 {
		l = l0
		goto a
	}
	g = base.F64_mul(l0, l0)
	l = base.F64_add(l0, base.F64_mul(base.F64_mul(l0, g), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(g, base.F64_mul(g, g)), base.F64_add(base.F64_mul(g, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))))
	goto a
k:
	l = base.F64_sub(l0, l0)
	goto a
e:
	av = float64(1)
	f = base.F64_mul(v, v)
	aw = base.F64_mul(f, float64(0.5))
	ax = base.F64_sub(av, aw)
	ay = base.F64_mul(f, f)
	l = base.F64_add(ax, base.F64_add(base.F64_sub(base.F64_sub(av, ax), aw), base.F64_sub(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(ay, ay), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(v, au))))
	goto a
g:
	aq = float64(1)
	e = base.F64_mul(u, u)
	ar = base.F64_mul(e, float64(0.5))
	as = base.F64_sub(aq, ar)
	at = base.F64_mul(e, e)
	l = base.F64_neg(base.F64_add(as, base.F64_add(base.F64_sub(base.F64_sub(aq, as), ar), base.F64_sub(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(at, at), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(u, ap)))))
	goto a
f:
	h = base.F64_mul(q, q)
	ao = base.F64_mul(q, h)
	l = base.F64_neg(base.F64_sub(q, base.F64_add(base.F64_mul(ao, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(h, base.F64_sub(base.F64_mul(G, float64(0.5)), base.F64_mul(ao, base.F64_add(base.F64_mul(base.F64_mul(h, base.F64_mul(h, h)), base.F64_add(base.F64_mul(h, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), G))))
	goto a
q:
	aC = base.B2i32(0 < c)
	if 0 < c {
		goto r
	}
	F = float64(1.2154201013012384e-10)
s:
	if 0 < c {
		goto t
	}
	al = float64(3.1415926534682512)
u:
	am = base.F64_add(l0, al)
	an = base.F64_add(F, am)
	q = an
	G = base.F64_add(F, base.F64_sub(am, an))
	goto f
v:
	aF = *(*float64)(unsafe.Add(j, uint32(b)+8))
	n = ae
	x = O
	o = aF
	goto d
h:
	aj = base.F64_add(l0, ai)
	ak = base.F64_add(aj, E)
	u = ak
	ap = base.F64_add(E, base.F64_sub(aj, ak))
	goto g
w:
	E = float64(-1.8231301519518578e-10)
	ai = float64(-4.712388980202377)
	goto h
i:
	ag = base.F64_add(l0, af)
	ah = base.F64_add(ag, D)
	v = ah
	au = base.F64_add(D, base.F64_sub(ag, ah))
	goto e
x:
	D = float64(-6.077100506506192e-11)
	af = float64(-1.5707963267341256)
	goto i
n:
	J = 20
	K = int32(uint32(a)>>(uint(J)%32)) - 1046
	Z = base.F64_reinterpret_i64(y&4294967295 | base.I64_extend_i32_u(a-K<<(uint(J)%32))<<32)
	aa = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(Z))
	*(*float64)(unsafe.Add(j, uint32(b)+16)) = aa
	ab = float64(1.6777216e+07)
	ac = base.F64_mul(base.F64_sub(Z, aa), ab)
	ad = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ac))
	*(*float64)(unsafe.Add(j, uint32(b)+24)) = ad
	*(*float64)(unsafe.Add(j, uint32(b)+32)) = base.F64_mul(base.F64_sub(ac, ad), ab)
	L = 4
	w = b + 32
y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	N = L - 1
	aD = *(*float64)(unsafe.Add(j, uint32(w)))
	if base.F64_eq(aD, float64(0)) != 0 {
		L = N
		w = w - 8
		goto y
	}
	m.StepsLeft = d - 1
	O = Fn10841(m, b+16, b, K, N)
	j = m.M
	d = m.StepsLeft
	ae = *(*float64)(unsafe.Add(j, uint32(b)))
	if 0 <= y {
		goto v
	}
	aE = *(*float64)(unsafe.Add(j, uint32(b)+8))
	n = base.F64_neg(ae)
	x = 0 - O
	o = base.F64_neg(aE)
	goto d
l:
	if c&1048575 == 598523 {
		goto b
	}
	if 1073928572 < uint32(a) {
		goto q
	}
	if 0 < c {
		goto x
	}
	E = float64(6.077100506506192e-11)
	ai = float64(1.5707963267341256)
	goto h
m:
	if uint32(a) <= 1075183036 {
		goto z
	}
	if a == 1075388923 {
		goto b
	}
	aB = base.B2i32(0 < c)
	if 0 < c {
		goto A
	}
	z = float64(2.430840202602477e-10)
B:
	if 0 < c {
		goto C
	}
	P = float64(6.2831853069365025)
D:
	Q = base.F64_add(l0, P)
	R = base.F64_add(z, Q)
	r = R
	H = base.F64_add(z, base.F64_sub(Q, R))
	goto p
z:
	if a == 1074977148 {
		goto b
	}
	if 0 < c {
		goto w
	}
	D = float64(1.8231301519518578e-10)
	af = float64(4.712388980202377)
	goto i
A:
	z = float64(-2.430840202602477e-10)
	goto B
C:
	P = float64(-6.2831853069365025)
	goto D
o:
	t = W
	B = p
	C = V
	goto c
r:
	F = float64(-1.2154201013012384e-10)
	goto s
t:
	al = float64(-3.1415926534682512)
	goto u
}
func Fn11043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, g, j, bk, bl, bm, am, bn, bo, bp, u, bq, br, bs, bt, bu int32
	var bv, c, bw, an, ao, ap, k, L, v, bx, by, aq, bz, bA, bB, bC int32
	var bD, w, ar, as, bE, at, au, av, x, N, aw, ax, ay, az, O, aA int32
	var P, aB, l, bF, aC, bG, y, aD, bH, bI, aE, bJ, aF, bK, bL, bM int32
	var bN, aG, aH, bO, Q, R, bP, d, bQ, bR, p, bS, bT, bU, bV, bW int32
	var bX, aI, bY, bZ, b0, b1, aJ, aK, aL, b2, aM, b3, b4, b5, b6, b7 int32
	var S, b8, b9, ca, cb, cc, t, cd, ce, cf, cg, ch, E, ci, cj, T int32
	var ck, e, cl, cm, q, cn, co, cp, cq, cr, cs, aN, ct, cu, cv, cw int32
	var aO, aP, aQ, cx, aR, cy, cz, cA, cB, cC, U, cD, cE, cF, cG, cH int32
	var F, cI, cJ, V, cK, cL, cM, z, aS, G, A, cN, h, B, cO, aT int32
	var W, aU, cP, aV, cQ, X, cR, C, aW, aX, Y, aY, cS, cT, aZ, cU int32
	var cV, cW, cX, n, cY, a0, Z, a1, cZ, a2, c0, a3, aa, a4, c1, c2 int32
	var a5, a6, c3, H, ab, a7, c4, ac, c5, f, ad, c6, c7, ae, c8, c9 int32
	var a8, da, a9, af, db, ba, bb, dc, dd, I, de, J, df, dg, dh, di int32
	var ag, dj, dk, K, dl, dm, ah, bc, dn, i, do, bd, be, D, dp, ai int32
	var r, aj, dq, dr, bf, bg, ds, dt, du, dv, dw, dx, ak, dy, dz, dA int32
	var s, dB, dC, al, dD, dE, dF int32
	var dG, o, bh, bi int64
	_, _, _ = bo, br, dD
	bj = m.G0
	g = bj - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	if j != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = l2 + 16
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(base.B2i32(dG == -506806140923))
	bv = m.G0
	c = bv - 48
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = 12
	ao = c + an
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	k = l0 + an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	L = c + 20
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if l3 == ap {
		w = v
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bx&1 == 0 {
		w = v
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v+by<<3)))
	bz = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if aq == bz {
		w = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	m.StepsLeft = b - 1
	bA = Fn6852(m, l0, c+44, 4, L)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bA == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	w = bD
e:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ar == 1 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	as = Fn1186(m, l0, ar, w, L)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(bE-16))) = base.I64_extend_i32_u(as) | -498216206336
y:
	s = 1
a:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	m.G0 = c + 48
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if al != 0 {
		goto z
	}
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return s
s:
	bk = 8398765
	bl = 8453647
	bm = g + 12
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bn) <= uint32(am) {
		goto B
	}
C:
	bo = 4
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	u = bp + am*40
	bq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(bk))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+4)), uint32(bl))
	br = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(bm))
	bs = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+32)), uint32(bs))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+24)), uint32(bq))
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	bu = bt + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(bu))
	goto t
B:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
u:
	s = 0
	goto a
E:
	if 18446743532543672320 <= uint64(o) {
		goto F
	}
	av = 0
	x = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if base.B2i32(uint32(x) < 1023)|base.B2i32(1106 < uint32(x)) == av {
		goto G
	}
	P = av
H:
	if base.F64_eq(base.F64_convert_i32_u(P), base.F64_reinterpret_i64(o)) != 0 {
		l = P
		goto j
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, aB, 1)
	a = m.M
	b = m.StepsLeft
	s = aB
	goto a
v:
	o = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(o) < 18446743536838639616 {
		goto E
	}
	goto w
x:
	s = 0
	goto a
j:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	y = *(*int32)(unsafe.Add(a, uint32(bG+56)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aD != 0 {
		goto I
	}
J:
	aE = *(*int32)(unsafe.Add(a, uint32(y)+872))
	if aE != 0 {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if bJ == 0 {
		goto L
	}
	aG = y
M:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aH
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bO
	Q = 0
	if aH == Q {
		E = Q
		goto f
	}
	R = 0
	bP = m.G0
	d = bP - 48
	m.G0 = d
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	p = Fn5881(m, l0, 25358736, bQ, bR, R, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	if p == R {
		t = R
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bT&15 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[25])))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+1004))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	aI = 44
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + aI
	bY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b0 & 15
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b1
	aJ = 0
	aK = d + 32
	aL = 20
	m.StepsLeft = b - 1
	b2 = Fn5466(m, l0, aK, d+aL, d+aI, aL, d+16)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto O
	}
	S = aJ
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	if S == 0 {
		t = aJ
		goto g
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = cc
g:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	m.G0 = d + 48
	if t == 0 {
		E = Q
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	*(*int32)(unsafe.Add(a, uint32(ch)+872)) = t
	E = t
f:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	V = E
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	if V != 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	s = 0
	goto a
F:
	at = base.I32_wrap_i64(o)
	if 0 <= at {
		l = at
		goto j
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, au, 1)
	a = m.M
	b = m.StepsLeft
	s = au
	goto a
G:
	N = (x - 1023) & 65535
	aw = 52
	if 1076 <= uint32(x) {
		goto R
	}
	bh = int64(uint64(o) >> (uint(base.I64_extend_i32_u(aw-N)) % 64))
S:
	ax = base.I32_wrap_i64(bh)
	ay = 1
	az = ay << (uint(N) % 32)
	if uint32(x) < 1055 {
		goto T
	}
	O = ax
U:
	if o < 0 {
		goto V
	}
	aA = O
W:
	P = aA
	goto H
R:
	bh = o << (uint(base.I64_extend_i32_u(N-aw)) % 64)
	goto S
T:
	O = int32(int64(ax&(az-ay)) + int64(az))
	goto U
V:
	aA = 0 - O
	goto W
k:
	if l == 0 {
		z = 17
		goto l
	}
	if 14 < uint32(l) {
		z = 5
		goto l
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[82]))))
	z = cM
l:
	aS = z & 255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[83]))))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1311)))
	if cN != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	c5 = Fn3396(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	f = c5
h:
	ad = 0
	if f == ad {
		K = ad
		goto m
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = bi
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bi
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c7 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(c6))
	ae = z & 255
	if base.B2i32(28 <= uint32(ae))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(ae)%32))&1 == c7) != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+28))) = l
	c8 = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(f+24))) = c8
	if l < 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25516624
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+796))
	if da != 0 {
		goto aa
	}
ab:
	a9 = 65533
	if uint32(a9) <= uint32(l) {
		goto ac
	}
	af = l
ad:
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(db-8)))
	if uint32(ba) < uint32(af) {
		goto ae
	}
af:
	K = f
m:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+796))
	if dm != 0 {
		goto ag
	}
ah:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	if K == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(dA-16))) = base.I64_extend_i32_u(K) | -498216206336
	goto y
n:
	T = 0
	ck = m.G0
	e = ck - 48
	m.G0 = e
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	q = Fn5881(m, l0, 25358736, cl, cm, T, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cn
	if q == T {
		F = T
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if co&15 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[25])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+1004))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	aN = 44
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0 + aN
	ct = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cv & 15
	cw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cw
	aO = 0
	aP = e + 32
	aQ = 20
	m.StepsLeft = b - 1
	cx = Fn5466(m, l0, aP, e+aQ, e+aN, aQ, e+16)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto ak
	}
	U = aO
al:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	if U == 0 {
		F = aO
		goto i
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, e+12)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = cH
i:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	m.G0 = e + 48
	V = F
	goto Q
I:
	bH = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if bH == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if aD != bI {
		goto n
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	goto k
L:
	aF = aC + 72
	m.StepsLeft = b - 1
	bK = Fn6632(m, l0, aF, 4, 1)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		bM = *(*int32)(unsafe.Add(a, uint32(aF)))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+56)))
		aG = bN
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bL
	E = 0
	goto f
N:
	t = p
	goto g
O:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	b7 = Fn5880(m, l0, b3, int32(uint32(b4)>>6)&31, aK, b5, b6, 0)
	a = m.M
	b = m.StepsLeft
	S = b7
	goto P
aj:
	F = q
	goto i
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aR)))
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cC = Fn5880(m, l0, cy, int32(uint32(cz)>>6)&31, aP, cA, cB, 0)
	a = m.M
	b = m.StepsLeft
	U = cC
	goto al
X:
	h = A + 1400
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	W = aT + 8
	aU = W + G
	if uint32(aU) <= uint32(cO) {
		goto am
	}
	X = 0
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aW = Fn3680(m, C)
	a = m.M
	b = m.StepsLeft
	if aW == 99 {
		goto an
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cU != 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cV+832, aW)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, _consts[85]))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cR+cW))))
	if cX != 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = a0 + 8
	a1 = Z + G
	if uint32(a1) <= uint32(cY) {
		goto ao
	}
	m.StepsLeft = b - 1
	c0 = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if c0 != 99 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = a3 + 8
	a4 = G + aa
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(c1) < uint32(a4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	*(*int32)(unsafe.Add(a, uint32(a3))) = X | h
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a5 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a5
	if a5 != 200 {
		H = aa
		goto c
	}
	a6 = aa
ap:
	ab = n
	a7 = a6
aq:
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(ab)+156)) = h
	ac = a7
o:
	f = ac
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	*(*int32)(unsafe.Add(a, uint32(aT))) = h
	cP = *(*int32)(unsafe.Add(a, uint32(A)+1416))
	aV = cP + 1
	*(*int32)(unsafe.Add(a, uint32(A)+1416)) = aV
	if aV != 200 {
		f = W
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1408)) = cQ
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = h
	f = W
	goto h
c:
	ac = H
	goto o
an:
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = aX + 8
	aY = Y + G
	cS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(cS) < uint32(aY) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = X | h
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = cT + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aZ
	if aZ != 200 {
		H = Y
		goto c
	}
	ab = C
	a7 = Y
	goto aq
ar:
	ac = 0
	goto o
b:
	m.StepsLeft = b - 1
	c3 = Fn3396(m, l0, z&255)
	a = m.M
	b = m.StepsLeft
	H = c3
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	*(*int32)(unsafe.Add(a, uint32(a0))) = X | h
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a2
	if a2 == 200 {
		a6 = Z
		goto ap
	}
	H = Z
	goto c
Y:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, c9+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(a8)+248)) = f
	goto ab
ac:
	af = a9
	goto ad
ae:
	if ba != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if dc&64 == 0 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb)))
	I = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(I)+72))
	J = *(*int32)(unsafe.Add(a, uint32(de+56)))
	df = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if df != f {
		goto as
	}
	ag = I + 1140
p:
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if dj != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, f)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	dk = Fn6989(m, f, l0, af)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		K = ad
		goto m
	}
	goto af
at:
	ag = I + 1148
	goto p
as:
	dg = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if dg != 0 {
		goto au
	}
av:
	di = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if f != di {
		goto d
	}
	ag = I + 1156
	goto p
au:
	dh = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if f == dh {
		goto at
	}
	goto av
ag:
	ah = c + 36
	bc = 0
	dn = m.G0
	i = dn - 16
	m.G0 = i
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	bd = *(*int32)(unsafe.Add(a, uint32(do)+88))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+248))
	*(*int32)(unsafe.Add(a, uint32(bd)+248)) = bc
	if be == bc {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(ah)))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+1100))
	if 1 < dp {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ai + 1
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+84))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1304)))
	if dq != 0 {
		ak = ai
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+1100))
	if dr == 4 {
		ak = ai
		goto r
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+1304)) = uint8(bf)
	bg = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r + bg
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = be
	ds = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(r)+88))
	m.StepsLeft = b - 1
	Fn5501(m, dt, r, i+bg)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+1304)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(D)+160))
	ak = dx - bf
r:
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ak
q:
	m.G0 = i + 16
	goto ah
ai:
	s = 0
	goto a
z:
	dD = 8
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	dF = dE - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+8)), uint32(dF))
	goto A
}
