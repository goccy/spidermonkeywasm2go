//go:build !arm64 && !amd64

package p71

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p70"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, U, ai, a8, c5, c6, c7, c8, c9, au, av, a9, ba, bb, bc, bd int64
	var be, da, bf, bg int64
	var F, w, bh, bi, bj, V, db, aj, dc, dd, aw, ax, de, df, bk, W int32
	var dg, dh, bl, X, di, n, dj, dk, dl, dm, dn, do, Y, bm, bn, dp int32
	var dq, c, dr, f, bo, ds, bp, dt, d, bq, du, ay, br, dv, dw, z int32
	var A, bs, dx, bt, dy, dz, dA, dB, dC, dD, g, az, dE, bu, dF, bv int32
	var bw, dG, dH, bx, by, dI, dJ, L, o, aA, dK, dL, N, p, q, bz int32
	var bA, bB, dM, dN, dO, e, ak, al, bC, x, dP, dQ, bD, dR, dS, dT int32
	var dU, G, bE, dV, dW, bF, dX, dY, dZ, d0, d1, d2, d3, d4, d5, Z int32
	var bG, bH, bI, aB, d6, bJ, d7, y, d8, d9, bK, ea, eb, ec, ed, H int32
	var bL, ee, ef, bM, eg, eh, ei, ej, ek, el, em, en, eo, aa, bN, bO int32
	var bP, aC, ep, bQ, eq, ab, er, es, aD, bR, bS, bT, aE, et, I, eu int32
	var ev, ew, aF, bU, aG, ex, ey, aH, aI, ac, ez, eA, aJ, bV, bW, eB int32
	var eC, aK, B, bX, eD, bY, eE, eF, eG, eH, eI, eJ, h, aL, eK, bZ int32
	var eL, b0, b1, eM, eN, b2, b3, eO, eP, O, r, b4, eQ, eR, aM, ad int32
	var eS, b5, eT, eU, aN, C, b6, eV, b7, eW, eX, eY, eZ, e0, e1, i int32
	var aO, e2, b8, e3, b9, ca, e4, e5, cb, cc, e6, e7, P, s, aP, e8 int32
	var e9, aQ, ae, fa, fb, aR, fc, fd, cd, aS, af, fe, ff, ce, cf, cg int32
	var fg, fh, am, D, ch, fi, ci, fj, fk, fl, fm, fn, fo, j, aT, fp int32
	var cj, fq, ck, cl, fr, fs, cm, cn, ft, fu, Q, t, co, fv, fw, an int32
	var ag, ao, fx, fy, fz, aU, fA, fB, cp, E, cq, fC, cr, fD, fE, fF int32
	var fG, fH, fI, k, aV, fJ, cs, fK, ct, cu, fL, fM, cv, cw, fN, fO int32
	var R, u, cx, fP, fQ, cy, ap, fR, cz, fS, cA, cB, cC, fT, aW, fU int32
	var T, fV, cD, cE, cF, cG, fW, aX, cH, cI, fX, J, cJ, fY, cK, fZ int32
	var aY, cL, f0, aZ, aq, f1, f2, a0, cM, cN, a1, a2, cO, cP, cQ, a3 int32
	var cR, cS, cT, f3, a4, K, f4, ah, f5, ar, f6, S, f7, a5, a6, f8 int32
	var f9, ga, cU, gb, cV, v, l, gc, gd, ge, gf, gg, cW, cX, gh, cY int32
	var cZ, gi, as, gj, c0, gk, c1, gl, gm, a7, c2, c3, c4, gn, gp int32
	_, _, _, _, _, _, _ = c8, dg, di, fV, f2, f5, gj
	at = 0
	F = m.G0
	w = F + -64
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = l0
	bh = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = bh
	bi = l0
	bj = bh
	U = at
	ai = at
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bj) <= uint32(bi) {
		goto w
	}
	V = F + -16
	db = m.G0
	aj = db - 16
	m.G0 = aj
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(dd) <= uint32(dc) {
		ax = 0
		goto x
	}
	m.StepsLeft = b - 1
	aw = Fn33(m, V, aj+8)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		ax = aw
		goto x
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	c5 = int64(uint64(a8) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(V)+8)) = uint32(c5)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = base.I32_wrap_i64(a8) & 7
	ax = aw
x:
	m.G0 = aj + 16
	if ax == 0 {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(w)+56))
	switch de - 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	n = F + -16
	dj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	switch dj {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	case 5:
		goto K
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = do
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	bm = Y
L:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(bn) < uint32(bm) {
		goto M
	}
N:
	au = U
	av = ai
y:
	dp = *(*int32)(unsafe.Add(a, uint32(w)+52))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+48))
	bi = dq
	bj = dp
	U = au
	ai = av
	goto E
O:
	c = F + -28
	dr = m.G0
	f = dr - 16
	m.G0 = f
	bo = base.I32_wrap_i64(ai)
	if bo != 0 {
		goto P
	}
Q:
	bp = 8510553
	m.StepsLeft = b - 1
	dt = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, c, bp, dt)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = f + 16
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	v = F + -40
	l = F + -52
	gc = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if cV <= gc {
		goto R
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn618(m, l, ge, gf)
	a = m.M
	b = m.StepsLeft
S:
	gg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if cW < 0 {
		goto T
	}
	cX = cW
U:
	if cX != 0 {
		goto V
	}
W:
	gl = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if gl < 0 {
		goto X
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c2 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bf = base.I64_extend_i32_u(c2) | base.I64_extend_i32_u(a7)<<32
aa:
	bg = bf
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c4 != 0 {
		goto ac
	}
ad:
	gn = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if gn < 0 {
		goto ae
	}
af:
	m.G0 = w - -64
	m.StepsLeft = b
	return bg
w:
	goto O
G:
	dh = m.G0
	bl = 16
	X = dh - bl
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	m.StepsLeft = b - 1
	di = Fn33(m, F+-16, X+8)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	m.G0 = X + bl
	au = c7
	av = ai
	goto y
F:
	df = m.G0
	bk = 16
	W = df - bk
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	m.StepsLeft = b - 1
	dg = Fn33(m, F+-16, W+8)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	m.G0 = W + bk
	au = U
	av = c6
	goto y
K:
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = dn + 4
	goto s
J:
	m.StepsLeft = b - 1
	c9 = Fn28(m, n)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = dm + base.I32_wrap_i64(c9)
	goto s
I:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = dl + 8
	goto s
H:
	m.StepsLeft = b - 1
	c8 = Fn28(m, n)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = dk
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	goto N
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if U == 0 {
		goto z
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(U))+16))
	if a9&-4294967296 != -498216206336 {
		goto z
	}
	d = base.I32_wrap_i64(a9)
	if d != 0 {
		goto ah
	}
z:
	bq = 8513288
	m.StepsLeft = b - 1
	du = Fn1018(m, bq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, c, bq, du)
	a = m.M
	b = m.StepsLeft
	goto i
P:
	ds = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ds != 0 {
		goto ag
	}
	goto Q
ah:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	br = f + 11
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = *(*int32)(unsafe.Add(a, uint32(dw)))
	if z == 25358440 {
		goto ai
	}
	if z == 25358528 {
		goto aj
	}
	if z == 25358416 {
		goto ak
	}
	if base.B2i32(uint32(z) < 25493792)|base.B2i32(25494656 <= uint32(z)) == 0 {
		goto al
	}
	A = d
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if dx&48 != 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if dy != 25437567 {
		goto ao
	}
	dz = *(*int32)(unsafe.Add(a, uint32(A&-1048576)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+672))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dA == dC {
		goto ap
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+9)))
	if dD != 0 {
		L = 0
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if g == 0 {
		L = g
		goto d
	}
	az = g & -1048576
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if dE != 0 {
		L = g
		goto d
	}
	bu = az - -64
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(g)>>6)&16380-256)))))
	bv = int32(uint32(g) >> 3)
	if int32(uint32(dF)>>(uint(bv)%32))&1 != 0 {
		L = g
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(az)+32))
	dG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)+8))))
	if dG != 0 {
		goto aq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dH == 1 {
		L = g
		goto d
	}
	bx = 1
	by = bv&131071 + bx
	dI = 0
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(by)>>3)&32764-256)))))
	if int32(uint32(dJ)>>(uint(by)%32))&bx == dI {
		L = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	L = g
d:
	o = L
k:
	if o != 0 {
		goto ar
	}
as:
	aA = 0
	if o == aA {
		aG = aA
		goto A
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	N = *(*int32)(unsafe.Add(a, uint32(dL)))
	if base.B2i32(N == 25358440)|base.B2i32(N == 25358528)|base.B2i32(N == 25358416) != 0 {
		p = o
		q = N
		goto j
	}
	if base.B2i32(uint32(N) < 25493792)|base.B2i32(25494656 <= uint32(N)) != 0 {
		aG = aA
		goto A
	}
	p = o
	q = N
j:
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) == 0 {
		goto at
	}
	if q == 25358416 {
		goto au
	}
	bz = 0
av:
	if q == 25358528 {
		goto aw
	}
	bA = bz
ax:
	if q == 25358440 {
		goto ay
	}
	bB = bA
az:
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	e = bB
	ak = dO
aA:
	al = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bC = 0
	if base.B2i32(base.B2i32(ak == 25358440)|base.B2i32(ak == 25358528) == bC)&base.B2i32(ak != 25358416) == bC {
		goto aB
	}
	if al != 0 {
		ab = al
		goto l
	}
	y = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8-16))))
	if d9&8 != 0 {
		H = y
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if bc&-4294967296 == -515396075520 {
		H = y
		goto a
	}
	bK = base.I32_wrap_i64(bc)
	if bK == 0 {
		H = y
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(bK+40)))
	if base.B2i32(bd&8 == 0) == 0 {
		goto aC
	}
	if bd&16 == 0 {
		H = y
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if ea != 0 {
		H = y
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if eb != 0 {
		H = y
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if ec != 0 {
		H = 1
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	H = base.B2i32(ed != 0)
a:
	bL = H
aD:
	if bL != 0 {
		I = y
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee-16))))
	if ef&8 == 0 {
		ab = y
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eg = *(*int32)(unsafe.Add(a, uint32(bM)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei != 25489056 {
		ab = y
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if ej == 0 {
		ab = y
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bM+16)))
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ek)+8))))
	em = *(*int32)(unsafe.Add(a, uint32(e+32)))
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aa = *(*int32)(unsafe.Add(a, uint32(eo)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto aE
	}
	bN = 25494368
	if uint32(aa) < uint32(bN) {
		goto aF
	}
	bO = bN
aG:
	if uint32(aa) < 25494080 {
		goto aH
	}
	bP = bO
aI:
	aC = base.I32_div_s(aa-bP, int32(24))
	if base.B2i32(14 < uint32(aC))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aC)%32))&1 == 0) != 0 {
		goto aJ
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[1])))
	bQ = ep
aK:
	eq = base.I32_div_u_s(el-em, bQ)
	ab = eq
l:
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aD = *(*int32)(unsafe.Add(a, uint32(es)))
	bR = 25494368
	if uint32(aD) < uint32(bR) {
		goto aL
	}
	bS = bR
aM:
	if uint32(aD) < 25494080 {
		goto aN
	}
	bT = bS
aO:
	aE = base.I32_div_s(aD-bT, int32(24))
	if base.B2i32(14 < uint32(aE))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aE)%32))&1 == 0) != 0 {
		goto aP
	}
	et = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[1])))
	I = et * ab
b:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu-16))))
	ew = int32(uint32(ev)>>3) & 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(ew)
	be = *(*int64)(unsafe.Add(a, uint32(e+40)))
	if be&-4294967296 != -523986010112 {
		goto aQ
	}
	aF = 0
aR:
	if aF != 0 {
		goto aS
	}
	bU = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = bU
	*(*int32)(unsafe.Add(a, uint32(f+12))) = I
	aG = p
A:
	if aG == 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = fT + 1
	if uint32(aW) < 2147483639 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cU = 8402429
	m.StepsLeft = b - 1
	gb = Fn1018(m, cU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, c, cU, gb)
	a = m.M
	b = m.StepsLeft
	goto i
aP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	p = d
	q = z
	goto j
aj:
	p = d
	q = z
	goto j
ak:
	p = d
	q = z
	goto j
al:
	p = d
	q = z
	goto j
an:
	o = A
	goto k
ao:
	o = A
	goto k
ap:
	o = A
	goto k
aq:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	o = g
	goto k
ar:
	if A != o {
		A = o
		goto am
	}
	goto as
at:
	e = p
	ak = q
	goto aA
au:
	bz = p
	goto av
aw:
	bA = p
	goto ax
ay:
	bB = p
	goto az
aB:
	if al != 0 {
		I = al
		goto b
	}
	x = 0
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP-16))))
	if dQ&8 != 0 {
		G = x
		goto c
	}
	ba = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if ba&-4294967296 == -515396075520 {
		G = x
		goto c
	}
	bD = base.I32_wrap_i64(ba)
	if bD == 0 {
		G = x
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(bD+40)))
	if base.B2i32(bb&8 == 0) == 0 {
		goto aY
	}
	if bb&16 == 0 {
		G = x
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if dR != 0 {
		G = x
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if dS != 0 {
		G = x
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if dT != 0 {
		G = 1
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	G = base.B2i32(dU != 0)
c:
	bE = G
aZ:
	if bE != 0 {
		I = x
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV-16))))
	if dW&8 == 0 {
		I = x
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dX = *(*int32)(unsafe.Add(a, uint32(bF)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ != 25489056 {
		I = x
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if d0 == 0 {
		I = x
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bF+16)))
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d1)+8))))
	d3 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	Z = *(*int32)(unsafe.Add(a, uint32(d5)))
	if base.B2i32(uint32(Z) < 25493792)|base.B2i32(25494656 <= uint32(Z)) != 0 {
		goto a0
	}
	bG = 25494368
	if uint32(Z) < uint32(bG) {
		goto a1
	}
	bH = bG
a2:
	if uint32(Z) < 25494080 {
		goto a3
	}
	bI = bH
a4:
	aB = base.I32_div_s(Z-bI, int32(24))
	if base.B2i32(14 < uint32(aB))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aB)%32))&1 == 0) != 0 {
		goto a5
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[1])))
	bJ = d6
a6:
	d7 = base.I32_div_u_s(d2-d3, bJ)
	I = d7
	goto b
aY:
	bE = 1
	goto aZ
a5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bJ = 1
	goto a6
a1:
	bH = 25494080
	goto a2
a3:
	bI = 25493792
	goto a4
aC:
	bL = 1
	goto aD
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bQ = 1
	goto aK
aF:
	bO = 25494080
	goto aG
aH:
	bP = 25493792
	goto aI
aL:
	bS = 25494080
	goto aM
aN:
	bT = 25493792
	goto aO
aQ:
	aF = base.I32_wrap_i64(be)
	goto aR
aS:
	bU = aF
	goto aT
aU:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aH = *(*int32)(unsafe.Add(a, uint32(ey)))
	if base.B2i32(aH == 25454080)|base.B2i32(aH == 25454032)|base.B2i32(aH == 25454056) != 0 {
		goto a7
	}
	aI = d
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ac = Fn5120(m, aI)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto a9
	}
ba:
	if ac == 0 {
		goto bb
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	bV = base.B2i32(aJ == 25454080) | (base.B2i32(aJ == 25454032) | base.B2i32(aJ == 25454056))
bc:
	bW = bV
bd:
	if bW != 0 {
		goto be
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cd = *(*int32)(unsafe.Add(a, uint32(fd)))
	if base.B2i32(cd == 25489032)|base.B2i32(cd == 25489056) != 0 {
		goto bf
	}
	aS = d
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	af = Fn5120(m, aS)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto bh
	}
bi:
	if af == 0 {
		goto bj
	}
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	ce = *(*int32)(unsafe.Add(a, uint32(ff)))
	cf = base.B2i32(ce == 25489032) | base.B2i32(ce == 25489056)
bk:
	cg = cf
bl:
	if cg == 0 {
		goto aX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	am = *(*int32)(unsafe.Add(a, uint32(fh)))
	if am == 25489032 {
		goto bm
	}
	if am == 25489056 {
		goto bn
	}
	D = d
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if fi&48 != 0 {
		goto bp
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if fj != 25437567 {
		goto bq
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D&-1048576)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+672))
	fm = *(*int32)(unsafe.Add(a, uint32(ch)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fl == fn {
		goto br
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if fo != 0 {
		Q = 0
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if j == 0 {
		Q = j
		goto e
	}
	aT = j & -1048576
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if fp != 0 {
		Q = j
		goto e
	}
	cj = aT - -64
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cj+int32(uint32(j)>>6)&16380-256)))))
	ck = int32(uint32(j) >> 3)
	if int32(uint32(fq)>>(uint(ck)%32))&1 != 0 {
		Q = j
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	fr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl)+8))))
	if fr != 0 {
		goto bs
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if fs == 1 {
		Q = j
		goto e
	}
	cm = 1
	cn = ck&131071 + cm
	ft = 0
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cj+int32(uint32(cn)>>3)&32764-256)))))
	if int32(uint32(fu)>>(uint(cn)%32))&cm == ft {
		Q = j
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, j)
	a = m.M
	b = m.StepsLeft
	Q = j
e:
	t = Q
m:
	if t != 0 {
		goto bt
	}
bu:
	co = 0
	if t == co {
		aU = co
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(t)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	an = *(*int32)(unsafe.Add(a, uint32(fw)))
	if an == 25489032 {
		ag = t
		ao = an
		goto u
	}
	if an != 25489056 {
		goto t
	}
	ag = t
	ao = an
u:
	if ao == 25489056 {
		goto bv
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	aU = fz
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aU
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if cp == 25489032 {
		goto bw
	}
	if cp == 25489056 {
		goto bx
	}
	E = d
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if fC&48 != 0 {
		goto bz
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if fD != 25437567 {
		goto bA
	}
	fE = *(*int32)(unsafe.Add(a, uint32(E&-1048576)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+672))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fF == fH {
		goto bB
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+9)))
	if fI != 0 {
		R = 0
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if k == 0 {
		R = k
		goto f
	}
	aV = k & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fJ != 0 {
		R = k
		goto f
	}
	cs = aV - -64
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs+int32(uint32(k)>>6)&16380-256)))))
	ct = int32(uint32(k) >> 3)
	if int32(uint32(fK)>>(uint(ct)%32))&1 != 0 {
		R = k
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cu)+8))))
	if fL != 0 {
		goto bC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if fM == 1 {
		R = k
		goto f
	}
	cv = 1
	cw = ct&131071 + cv
	fN = 0
	fO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs+int32(uint32(cw)>>3)&32764-256)))))
	if int32(uint32(fO)>>(uint(cw)%32))&cv == fN {
		R = k
		goto f
	}
	m.StepsLeft = b - 1
	Fn3593(m, k)
	a = m.M
	b = m.StepsLeft
	R = k
f:
	u = R
n:
	if u != 0 {
		goto bD
	}
bE:
	cx = 0
	if u == cx {
		cB = cx
		goto bF
	}
	fP = *(*int32)(unsafe.Add(a, uint32(u)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cy = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if cy == 25489032 {
		ap = u
		goto v
	}
	if cy != 25489056 {
		goto t
	}
	ap = u
v:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(f+11))) = uint8(fR)
	cz = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if fS != 0 {
		goto bG
	}
	cA = 24
bH:
	cB = cz + cA
bF:
	cC = cB
bI:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cC
	goto aV
a7:
	bV = 1
	goto bc
a9:
	if aI != ac {
		aI = ac
		goto a8
	}
	goto ba
bb:
	bW = 0
	goto bd
be:
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aK = *(*int32)(unsafe.Add(a, uint32(eC)))
	if aK == 25454080 {
		goto bJ
	}
	if aK == 25454032 {
		goto bK
	}
	if aK == 25454056 {
		goto bL
	}
	B = d
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if eD&48 != 0 {
		goto bN
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eE != 25437567 {
		goto bO
	}
	eF = *(*int32)(unsafe.Add(a, uint32(B&-1048576)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+672))
	eH = *(*int32)(unsafe.Add(a, uint32(bX)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if eG == eI {
		goto bP
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+9)))
	if eJ != 0 {
		O = 0
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if h == 0 {
		O = h
		goto g
	}
	aL = h & -1048576
	eK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eK != 0 {
		O = h
		goto g
	}
	bZ = aL - -64
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ+int32(uint32(h)>>6)&16380-256)))))
	b0 = int32(uint32(h) >> 3)
	if int32(uint32(eL)>>(uint(b0)%32))&1 != 0 {
		O = h
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)+8))))
	if eM != 0 {
		goto bQ
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if eN == 1 {
		O = h
		goto g
	}
	b2 = 1
	b3 = b0&131071 + b2
	eO = 0
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ+int32(uint32(b3)>>3)&32764-256)))))
	if int32(uint32(eP)>>(uint(b3)%32))&b2 == eO {
		O = h
		goto g
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
	O = h
g:
	r = O
o:
	if r != 0 {
		goto bR
	}
bS:
	b4 = 0
	if r == b4 {
		b5 = b4
		goto bT
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	aM = *(*int32)(unsafe.Add(a, uint32(eR)))
	if base.B2i32(aM == 25454080)|base.B2i32(aM == 25454032) != 0 {
		ad = r
		goto p
	}
	if aM != 25454056 {
		goto t
	}
	ad = r
p:
	eS = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	b5 = eS
bT:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b5
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aN = *(*int32)(unsafe.Add(a, uint32(eU)))
	if aN == 25454080 {
		goto bU
	}
	if aN == 25454032 {
		goto bV
	}
	if aN == 25454056 {
		goto bW
	}
	C = d
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	if eV&48 != 0 {
		goto bY
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if eW != 25437567 {
		goto bZ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(C&-1048576)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+672))
	eZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if eY == e0 {
		goto b0
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+9)))
	if e1 != 0 {
		P = 0
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if i == 0 {
		P = i
		goto h
	}
	aO = i & -1048576
	e2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if e2 != 0 {
		P = i
		goto h
	}
	b8 = aO - -64
	e3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8+int32(uint32(i)>>6)&16380-256)))))
	b9 = int32(uint32(i) >> 3)
	if int32(uint32(e3)>>(uint(b9)%32))&1 != 0 {
		P = i
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	e4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ca)+8))))
	if e4 != 0 {
		goto b1
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if e5 == 1 {
		P = i
		goto h
	}
	cb = 1
	cc = b9&131071 + cb
	e6 = 0
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8+int32(uint32(cc)>>3)&32764-256)))))
	if int32(uint32(e7)>>(uint(cc)%32))&cb == e6 {
		P = i
		goto h
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
	P = i
h:
	s = P
q:
	if s != 0 {
		goto b2
	}
b3:
	aP = 0
	if s == aP {
		aR = aP
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(s)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if base.B2i32(aQ == 25454080)|base.B2i32(aQ == 25454032) != 0 {
		ae = s
		goto r
	}
	if aQ != 25454056 {
		aR = aP
		goto C
	}
	ae = s
r:
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(fa)
	fb = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	aR = fb
C:
	cC = aR
	goto bI
bJ:
	ad = d
	goto p
bK:
	ad = d
	goto p
bL:
	ad = d
	goto p
bN:
	r = B
	goto o
bO:
	r = B
	goto o
bP:
	r = B
	goto o
bQ:
	m.StepsLeft = b - 1
	Fn3537(m, h)
	a = m.M
	b = m.StepsLeft
	r = h
	goto o
bR:
	if B != r {
		B = r
		goto bM
	}
	goto bS
bU:
	ae = d
	goto r
bV:
	ae = d
	goto r
bW:
	ae = d
	goto r
bY:
	s = C
	goto q
bZ:
	s = C
	goto q
b0:
	s = C
	goto q
b1:
	m.StepsLeft = b - 1
	Fn3537(m, i)
	a = m.M
	b = m.StepsLeft
	s = i
	goto q
b2:
	if s != C {
		C = s
		goto bX
	}
	goto b3
bf:
	cf = 1
	goto bk
bh:
	if aS != af {
		aS = af
		goto bg
	}
	goto bi
bj:
	cg = 0
	goto bl
bm:
	ag = d
	ao = am
	goto u
bn:
	ag = d
	ao = am
	goto u
bp:
	t = D
	goto m
bq:
	t = D
	goto m
br:
	t = D
	goto m
bs:
	m.StepsLeft = b - 1
	Fn3537(m, j)
	a = m.M
	b = m.StepsLeft
	t = j
	goto m
bt:
	if D != t {
		D = t
		goto bo
	}
	goto bu
bv:
	fx = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fx)+8))))
	aU = fy
	goto B
bw:
	ap = d
	goto v
bx:
	ap = d
	goto v
bz:
	u = E
	goto n
bA:
	u = E
	goto n
bB:
	u = E
	goto n
bC:
	m.StepsLeft = b - 1
	Fn3537(m, k)
	a = m.M
	b = m.StepsLeft
	u = k
	goto n
bD:
	if u != E {
		E = u
		goto by
	}
	goto bE
bG:
	cA = 96
	goto bH
b4:
	fX = 66
	J = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if 0 <= J {
		goto b5
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = fZ & 2147483647
	cL = aY - 1
	if cK != cL {
		goto b6
	}
	if 2147483639 <= uint32(aY) {
		goto b7
	}
	aZ = aY
	aq = cL
b8:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f2 = base.B2i32(J < 0)
	if J < 0 {
		goto b9
	}
	a0 = 10
ca:
	cM = a0 << 1
	if uint32(cM) < uint32(aZ) {
		goto cb
	}
	cN = cM
cc:
	if 1073741811 < uint32(a0) {
		goto cd
	}
	a1 = cN&2147483640 + 8
ce:
	m.StepsLeft = b - 1
	a2 = Fn909(m, a1)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != 0 {
		goto cf
	}
cg:
	if J < 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1 | -2147483648
	cQ = a2
	a3 = aq
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3 + 1
	cR = cQ
	cS = a3
ck:
	cT = cR + cS
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cT)+1)) = uint8(f3)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(fX)
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a4 == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == 0 {
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	f5 = base.B2i32(ah < 0)
	if ah < 0 {
		goto cl
	}
	ar = 10
cm:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah < 0 {
		goto cn
	}
	S = ah
co:
	if uint32(ar-S) < uint32(K) {
		goto cp
	}
	if K != 0 {
		goto cq
	}
D:
	goto i
aW:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	fV = base.B2i32(T < 0)
	if T < 0 {
		goto cr
	}
	cD = 10
cs:
	if uint32(cD) < uint32(aW) {
		goto ct
	}
cu:
	goto b4
cr:
	cD = fU&2147483647 - 1
	goto cs
ct:
	cE = aW & 2147483640
	m.StepsLeft = b - 1
	cF = Fn909(m, cE+8)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T < 0 {
		goto cv
	}
	aX = T
cw:
	cH = aX + 1
	if cH != 0 {
		goto cx
	}
cy:
	if T < 0 {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cE - 2147483640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	goto cu
cv:
	aX = fW
	goto cw
cx:
	if T < 0 {
		goto cB
	}
	cI = c
cC:
	base.MemoryCopy(m, cF, cI, cH)
	goto cy
cB:
	cI = cG
	goto cC
cz:
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto cA
b7:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	cJ = 10
	if J == cJ {
		aZ = 11
		aq = cJ
		goto b8
	}
	fY = (J + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(fY)
	cR = c
	cS = J
	goto ck
b6:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = f0
	a3 = cK
	goto cj
b9:
	a0 = f1&2147483647 - 1
	goto ca
cb:
	cN = aZ
	goto cc
cd:
	a1 = 2147483640
	goto ce
cf:
	if J < 0 {
		goto cD
	}
	cP = c
cE:
	base.MemoryCopy(m, a2, cP, aq)
	goto cg
cD:
	cP = cO
	goto cE
ch:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto ci
cl:
	ar = f4&2147483647 - 1
	goto cm
cn:
	S = f6
	goto co
cp:
	m.StepsLeft = b - 1
	Fn613(m, c, ar, K+S-ar, S, S, K, a4)
	a = m.M
	b = m.StepsLeft
	goto D
cq:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah < 0 {
		goto cF
	}
	a5 = c
cG:
	if K != 0 {
		goto cH
	}
cI:
	a6 = K + S
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if f8 < 0 {
		goto cJ
	}
	f9 = a6 & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f9)
cK:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+a5))) = uint8(ga)
	goto D
cF:
	a5 = f7
	goto cG
cH:
	base.MemoryCopy(m, S+a5, a4, K)
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	goto cK
R:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gd
	da = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = da
	goto S
T:
	cX = gg
	goto U
V:
	m.StepsLeft = b - 1
	Fn34(m, v, 1, 2)
	a = m.M
	b = m.StepsLeft
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cY = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if cY < 0 {
		goto cL
	}
	cZ = cY
cM:
	m.StepsLeft = b - 1
	Fn35(m, v, base.I64_extend_i32_u(cZ))
	a = m.M
	b = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(l)))
	as = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	gj = base.B2i32(as < 0)
	if as < 0 {
		goto cN
	}
	c0 = l
cO:
	gk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if as < 0 {
		goto cP
	}
	c1 = as
cQ:
	m.StepsLeft = b - 1
	Fn46(m, v, c0, c1)
	a = m.M
	b = m.StepsLeft
	goto W
cL:
	cZ = gh
	goto cM
cN:
	c0 = gi
	goto cO
cP:
	c1 = gk
	goto cQ
X:
	gm = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1062(m, gm)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	if a7 == 0 {
		bf = 0
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	bg = 0
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto ad
ae:
	gp = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, gp)
	a = m.M
	b = m.StepsLeft
	goto af
}
func Fn240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bC, x, r, y, d, j, ae, af, H, ag, n, bD, ah, c, I int32
	var ai, J, K, aj, ak, al, am, an, e, L, bE, ao, N, O, s, ap int32
	var P, Q, aq, ar, bF, t, as, bG, at, au, R, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, o, z, aE, A, aF, f, p, aG, u, aH, S, T int32
	var aI, aJ, aK, aL, U, aM, V, aN, aO, aP, W, aQ, X, Y, aR, aS int32
	var bH, B, aT, aU, aV, aW, aX, aY, aZ, bI, g, a0, bJ, a1, C, a2 int32
	var bK, k, q, a3, a4, bL, bM, a5, bN, bO, bP, a6, bQ, bR, v, h int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, w, Z, a7, a8, a9, i, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, D, ba, bb, bc, bd, be, b8, bf, E, bg int32
	var aa, b9, bh, ca int32
	var cb, cc, bi, bj, bk, bl, bm, bn, bo, bp, cd, ce, cf, cg, ch, bq int64
	var ci, br, bs, cj, ck, cl, cm, cn, co, cp, ab, cq, bt, bu, F, cr int64
	var cs, bv, ct, bw, bx, cu, cv, cw, by, ac, bz, bA, G, bB, ad, cx int64
	var cy int64
	l = 0
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	bi = Fn231(m, cb, cc, l1)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC == l {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = int64(uint64(bi) >> 25)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	w = v & base.I32_wrap_i64(bi)
	Z = l
	a7 = l
	a8 = l
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(h+w)))
	bz = ac ^ by&127*72340172838076673
	bA = (bz ^ -1) & (bz - 72340172838076673) & -9187201950435737472
	if base.B2i32(bA == 0) == 0 {
		goto k
	}
l:
	ad = ac & -9187201950435737472
	if a7 == 0 {
		goto m
	}
	D = Z
n:
	if ad&(ac<<1) != 0 {
		goto o
	}
	ba = D
	bb = 1
p:
	bc = a8 + 8
	w = (bc + w) & v
	Z = ba
	a7 = bb
	a8 = bc
	goto j
h:
	x = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = r + 1
	if y != 0 {
		goto q
	}
c:
	bI = m.G0
	g = bI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 21522636
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 21522664
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	bJ = m.G0
	a1 = 16
	C = bJ - a1
	m.G0 = C
	a2 = g + 20
	cw = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = cw
	bK = m.G0
	k = bK - a1
	m.G0 = k
	q = C + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4&a0 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	bP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, k, 25335264, bP, bQ, bR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto i
d:
	z = o + 8
	aE = o << 3
	A = z + aE
	if base.B2i32(uint32(A) < uint32(z))|base.B2i32(2147483640 < uint32(A)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto s
	}
	f = aE + aF
	if z != 0 {
		goto t
	}
u:
	p = o - 1
	if uint32(o) < 9 {
		goto v
	}
	aG = int32(uint32(o)>>3) * 7
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto x
	}
	cn = *(*int64)(unsafe.Add(a, uint32(u)))
	co = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(x)))
	aH = r
	S = u
	T = 0
	ab = (cn ^ -1) & -9187201950435737472
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto z
	}
	aM = S
	V = T
	F = ab
A:
	aN = 3
	aO = int32(uint32(base.I32_wrap_i64(base.I64_ctz(F)))>>(uint(aN)%32)) + V
	m.StepsLeft = b - 1
	cr = Fn231(m, cp, co, u-aO<<(uint(aN)%32)-8)
	a = m.M
	b = m.StepsLeft
	aP = base.I32_wrap_i64(cr)
	W = p & aP
	cs = *(*int64)(unsafe.Add(a, uint32(f+W)))
	bv = cs & -9187201950435737472
	if bv == 0 {
		goto B
	}
	aR = W
	bx = bv
C:
	aS = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bx)))>>3) + aR) & p
	bH = int32(*(*int8)(unsafe.Add(a, uint32(f+aS))))
	if 0 <= bH {
		goto D
	}
	B = aS
E:
	aT = int32(uint32(aP) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(B+f))) = uint8(aT)
	aU = 8
	*(*uint8)(unsafe.Add(a, uint32(f+(B-aU)&p+aU))) = uint8(aT)
	aV = -1
	aW = 3
	cv = *(*int64)(unsafe.Add(a, uint32(u+(aO^aV)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(f+(B^aV)<<(uint(aW)%32)))) = cv
	aX = aH - 1
	if aX != 0 {
		aH = aX
		S = aM
		T = V
		ab = (F - 1) & F
		goto y
	}
	aY = r
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG - aY
	if d == 0 {
		goto b
	}
	aZ = (d<<3 + 15) & -8
	if d+aZ == -9 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u-aZ)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = d + 1
	ae = int32(uint32(j) >> 3)
	af = ae * 7
	if uint32(d) < 8 {
		goto G
	}
	H = af
H:
	if uint32(int32(uint32(H)>>1)) < uint32(y) {
		goto I
	}
	if j != 0 {
		goto J
	}
	aA = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA - r
	goto b
L:
	aB = 4
	aC = 8
	if uint32(n) < uint32(aB) {
		goto M
	}
	aD = n&aC + aC
N:
	o = aD
	goto d
G:
	H = d
	goto H
I:
	ag = H + 1
	if uint32(y) < uint32(ag) {
		goto O
	}
	n = y
P:
	if uint32(n) < 15 {
		goto L
	}
	if uint32(n) <= 536870911 {
		goto Q
	}
	goto c
O:
	n = ag
	goto P
Q:
	bD = base.I32_div_u_s(n<<3, int32(7))
	ah = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(bD-1)) % 32))
	if 536870910 < uint32(ah) {
		goto c
	}
	o = ah + 1
	goto d
J:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = ae + base.B2i32(j&7 != 0)
	if I != 1 {
		goto R
	}
	am = l
S:
	an = c + am
	bp = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(an))) = int64(uint64(bp^-1)>>7)&72340172838076673 + (bp | 9187201950435737471)
T:
	if 8 <= uint32(j) {
		goto U
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, j)
e:
	ce = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(x)))
	e = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = c + e
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bE != 128 {
		goto f
	}
	ao = 3
	N = c + (e^-1)<<(uint(ao)%32)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cg = Fn231(m, cf, ce, c-e<<(uint(ao)%32)-8)
	a = m.M
	b = m.StepsLeft
	O = base.I32_wrap_i64(cg)
	s = d & O
	ch = *(*int64)(unsafe.Add(a, uint32(c+s)))
	bq = ch & -9187201950435737472
	if bq == 0 {
		goto X
	}
	aq = s
	bs = bq
Y:
	ar = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bs)))>>3) + aq) & d
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c+ar))))
	if 0 <= bF {
		goto Z
	}
	t = ar
aa:
	if 8 <= uint32((t-s^(e-s))&d) {
		goto ab
	}
	ax = int32(uint32(O) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ax)
	ay = 8
	*(*uint8)(unsafe.Add(a, uint32(c+d&(e-ay)+ay))) = uint8(ax)
f:
	if e != d {
		e = e + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ac
	}
	az = af
ad:
	aA = az
	goto K
R:
	ai = I & 1073741822
	J = l
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + J
	bj = *(*int64)(unsafe.Add(a, uint32(K)))
	bk = -1
	bl = 7
	bm = 72340172838076673
	bn = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(K))) = int64(uint64(bj^bk)>>(uint(bl)%64))&bm + (bj | bn)
	aj = K + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = int64(uint64(bo^bk)>>(uint(bl)%64))&bm + (bo | bn)
	ak = J + 16
	al = ai - 2
	if al != 0 {
		ai = al
		J = ak
		goto ae
	}
	if I&1 == 0 {
		goto T
	}
	am = ak
	goto S
U:
	cd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j+c))) = cd
	goto e
X:
	ap = s
	P = 8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = (ap + P) & d
	ci = *(*int64)(unsafe.Add(a, uint32(c+Q)))
	br = ci & -9187201950435737472
	if br == 0 {
		ap = Q
		P = P + 8
		goto af
	}
	aq = Q
	bs = br
	goto Y
Z:
	cj = *(*int64)(unsafe.Add(a, uint32(c)))
	t = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cj&-9187201950435737472))) >> 3)
	goto aa
ag:
	cl = *(*int64)(unsafe.Add(a, uint32(N)))
	cm = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cm
	*(*int64)(unsafe.Add(a, uint32(R))) = cl
	goto W
ab:
	as = t + c
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = int32(uint32(O) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	au = 8
	*(*uint8)(unsafe.Add(a, uint32(c+(t-au)&d+au))) = uint8(at)
	R = c + (t^-1)<<3
	if bG != 255 {
		goto ag
	}
	av = 255
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(av)
	aw = 8
	*(*uint8)(unsafe.Add(a, uint32(c+d&(e-aw)+aw))) = uint8(av)
	ck = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(R))) = ck
	goto f
ac:
	az = d
	goto ad
M:
	aD = aB
	goto N
s:
	m.StepsLeft = b - 1
	Fn193(m, 8, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.MemoryFill(m, f, int32(255), z)
	goto u
v:
	aG = p
	goto w
x:
	aY = 0
	goto F
z:
	aI = S
	aJ = T
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 8
	aL = aJ + aK
	U = aI + aK
	cq = *(*int64)(unsafe.Add(a, uint32(U)))
	bt = -9187201950435737472
	bu = cq & bt
	if bu == bt {
		aI = U
		aJ = aL
		goto ah
	}
	aM = U
	V = aL
	F = bu ^ -9187201950435737472
	goto A
B:
	aQ = W
	X = 8
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = (aQ + X) & p
	ct = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	bw = ct & -9187201950435737472
	if bw == 0 {
		aQ = Y
		X = X + 8
		goto ai
	}
	aR = Y
	bx = bw
	goto C
D:
	cu = *(*int64)(unsafe.Add(a, uint32(f)))
	B = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cu&-9187201950435737472))) >> 3)
	goto E
r:
	bL = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = int32(uint32(a4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, k, 25335236, bM, bN, bO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b
	return
o:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(h+D))))
	if 0 <= bd {
		goto aj
	}
	bf = bd
	E = D
ak:
	bg = base.I32_wrap_i64(by) & 127
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(bg)
	aa = 8
	*(*uint8)(unsafe.Add(a, uint32(h+(E-aa)&v+aa))) = uint8(bg)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b9 - bf&bh
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ca + bh
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h-E<<3-aa))) = cy
	goto g
k:
	G = bA
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 3
	i = h - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(G)))>>(uint(a9)%32))+w)&v<<(uint(a9)%32)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if bS != b0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i-7))))
	if bT != b1 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i-6))))
	if bU != b2 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i-5))))
	if bV != b3 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	if bW != b4 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i-3))))
	if bX != b5 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i-2))))
	if bY != b6 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	if bZ == b7 {
		goto g
	}
a:
	bB = (G - 1) & G
	if base.B2i32(bB == 0) == 0 {
		G = bB
		goto al
	}
	goto l
m:
	if ad == 0 {
		ba = Z
		bb = 0
		goto p
	}
	D = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ad)))>>3) + w) & v
	goto n
aj:
	cx = *(*int64)(unsafe.Add(a, uint32(h)))
	be = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cx&-9187201950435737472))) >> 3)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+be))))
	bf = b8
	E = be
	goto ak
}
func Fn292(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bH, s, z, A, d, l, ae, af, I, ag, o, bI, ah, ai, aj int32
	var ak, p, al, J, K, B, am, e, q, an, t, ao, L, N, ap, aq int32
	var ar, as, O, at, P, au, av, Q, aw, R, S, ax, ay, bJ, C, az int32
	var aA, aB, aC, aD, aE, bK, aF, aG, aH, c, T, aI, U, V, aJ, aK int32
	var aL, aM, aN, f, W, bL, aO, g, X, u, aP, Y, Z, aQ, aR, bM int32
	var v, aS, bN, aT, aU, h, aV, aW, bO, aX, aY, bP, bQ, bR, bS, bT int32
	var bU, aZ, a0, bV, i, a1, bW, a2, D, a3, bX, n, r, a4, a5, bY int32
	var bZ, a6, b0, b1, b2, a7, b3, b4, w, j, x, aa, a8, a9, y, ba int32
	var bb, E, bc, bd, be, bf, bg, b5, bh, F, bi, bj, b6, bk, b7, bl int32
	var b8 int32
	var b9, ca, bm, bn, cb, cc, cd, ab, ce, bo, bp, G, cf, cg, bq, ch int64
	var br, bs, ci, cj, bt, bu, bv, bw, bx, by, bz, ck, cl, cm, cn, co int64
	var bA, cp, bB, bC, cq, cr, cs, bD, ac, bE, bF, H, bG, ad, ct, cu int64
	k = 0
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	bm = Fn234(m, b9, ca, l1)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bH == k {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = int64(uint64(bm) >> 25)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w & base.I32_wrap_i64(bm)
	aa = k
	a8 = k
	a9 = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(j+x)))
	bE = ac ^ bD&127*72340172838076673
	bF = (bE ^ -1) & (bE - 72340172838076673) & -9187201950435737472
	if base.B2i32(bF == 0) == 0 {
		goto i
	}
j:
	ad = ac & -9187201950435737472
	if a8 == 0 {
		goto k
	}
	E = aa
l:
	if ad&(ac<<1) != 0 {
		goto m
	}
	bc = E
	bd = 1
n:
	be = a9 + 8
	x = (be + x) & w
	aa = bc
	a8 = bd
	a9 = be
	goto h
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = s + 1
	if z != 0 {
		goto o
	}
p:
	bV = m.G0
	i = bV - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 21522636
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 21522664
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	bW = m.G0
	a2 = 16
	D = bW - a2
	m.G0 = D
	a3 = i + 20
	cs = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a3
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = cs
	bX = m.G0
	n = bX - a2
	m.G0 = n
	r = D + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5&a1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+9)))
	m.StepsLeft = b - 1
	Fn535(m, n, 25335264, b2, b3, b4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto g
o:
	A = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = d + 1
	ae = int32(uint32(l) >> 3)
	af = ae * 7
	if uint32(d) < 8 {
		goto r
	}
	I = af
s:
	if uint32(int32(uint32(I)>>1)) < uint32(z) {
		goto t
	}
	if l != 0 {
		goto u
	}
	a0 = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0 - s
	goto a
b:
	goto p
r:
	I = d
	goto s
t:
	ag = I + 1
	if uint32(z) < uint32(ag) {
		goto w
	}
	o = z
x:
	if 15 <= uint32(o) {
		goto y
	}
	ai = 4
	aj = 8
	if uint32(o) < uint32(ai) {
		goto z
	}
	ak = o&aj + aj
A:
	p = ak
B:
	bn = base.I64_extend_i32_u(p) * 10
	if base.I32_wrap_i64(int64(uint64(bn)>>32)) != 0 {
		goto b
	}
	al = base.I32_wrap_i64(bn)
	if 4294967288 < uint32(al) {
		goto b
	}
	J = (al + 7) & -8
	K = p + 8
	B = J + K
	if base.B2i32(uint32(B) < uint32(J))|base.B2i32(2147483640 < uint32(B)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto C
	}
	e = J + am
	if K != 0 {
		goto D
	}
E:
	q = p - 1
	if uint32(p) < 9 {
		goto F
	}
	an = int32(uint32(p)>>3) * 7
G:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto H
	}
	cb = *(*int64)(unsafe.Add(a, uint32(t)))
	cc = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(A)))
	ao = s
	L = t
	N = k
	ab = (cb ^ -1) & -9187201950435737472
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto J
	}
	at = L
	P = N
	G = ab
K:
	au = int32(uint32(base.I32_wrap_i64(base.I64_ctz(G)))>>3) + P
	m.StepsLeft = b - 1
	cf = Fn234(m, cd, cc, t+au*-10-10)
	a = m.M
	b = m.StepsLeft
	av = base.I32_wrap_i64(cf)
	Q = q & av
	cg = *(*int64)(unsafe.Add(a, uint32(e+Q)))
	bq = cg & -9187201950435737472
	if bq == 0 {
		goto L
	}
	ax = Q
	bs = bq
M:
	ay = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bs)))>>3) + ax) & q
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(e+ay))))
	if 0 <= bJ {
		goto N
	}
	C = ay
O:
	az = int32(uint32(av) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(az)
	aA = 8
	*(*uint8)(unsafe.Add(a, uint32(e+(C-aA)&q+aA))) = uint8(az)
	aB = -1
	aC = 10
	aD = e + (C^aB)*aC
	aE = t + (au^aB)*aC
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aD)+8)) = uint16(bK)
	cj = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = cj
	aF = ao - 1
	if aF != 0 {
		ao = aF
		L = at
		N = P
		ab = (G - 1) & G
		goto I
	}
	aG = s
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an - aG
	if d == 0 {
		goto a
	}
	aH = (d*10 + 17) & -8
	if d+aH == -9 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, t-aH)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	o = ag
	goto x
y:
	if 536870911 < uint32(o) {
		goto b
	}
	bI = base.I32_div_u_s(o<<3, int32(7))
	ah = 1
	p = int32(base.Ui32(int32(-1))>>(uint(base.I32_clz(bI-ah))%32)) + ah
	goto B
z:
	ak = ai
	goto A
C:
	m.StepsLeft = b - 1
	Fn193(m, 8, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.MemoryFill(m, e, int32(255), K)
	goto E
F:
	an = q
	goto G
H:
	aG = 0
	goto P
J:
	ap = L
	aq = N
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 8
	as = aq + ar
	O = ap + ar
	ce = *(*int64)(unsafe.Add(a, uint32(O)))
	bo = -9187201950435737472
	bp = ce & bo
	if bp == bo {
		ap = O
		aq = as
		goto Q
	}
	at = O
	P = as
	G = bp ^ -9187201950435737472
	goto K
L:
	aw = Q
	R = 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (aw + R) & q
	ch = *(*int64)(unsafe.Add(a, uint32(e+S)))
	br = ch & -9187201950435737472
	if br == 0 {
		aw = S
		R = R + 8
		goto R
	}
	ax = S
	bs = br
	goto M
N:
	ci = *(*int64)(unsafe.Add(a, uint32(e)))
	C = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ci&-9187201950435737472))) >> 3)
	goto O
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = ae + base.B2i32(l&7 != 0)
	if T != 1 {
		goto S
	}
	aM = k
T:
	aN = c + aM
	bz = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = int64(uint64(bz^-1)>>7)&72340172838076673 + (bz | 9187201950435737471)
U:
	if 8 <= uint32(l) {
		goto V
	}
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, c, l)
c:
	cl = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(A)))
	f = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = c + f
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bL != 128 {
		goto d
	}
	aO = 10
	g = c + (f^-1)*aO
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cn = Fn234(m, cm, cl, c+f*-10-aO)
	a = m.M
	b = m.StepsLeft
	X = base.I32_wrap_i64(cn)
	u = d & X
	co = *(*int64)(unsafe.Add(a, uint32(c+u)))
	bA = co & -9187201950435737472
	if bA == 0 {
		goto Y
	}
	aQ = u
	bC = bA
Z:
	aR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bC)))>>3) + aQ) & d
	bM = int32(*(*int8)(unsafe.Add(a, uint32(c+aR))))
	if 0 <= bM {
		goto aa
	}
	v = aR
ab:
	if 8 <= uint32((v-u^(f-u))&d) {
		goto ac
	}
	aX = int32(uint32(X) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aX)
	aY = 8
	*(*uint8)(unsafe.Add(a, uint32(c+d&(f-aY)+aY))) = uint8(aX)
d:
	if f != d {
		f = f + 1
		goto W
	}
	if uint32(d) < 8 {
		goto ad
	}
	aZ = af
ae:
	a0 = aZ
	goto v
S:
	aI = T & 1073741822
	U = k
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = c + U
	bt = *(*int64)(unsafe.Add(a, uint32(V)))
	bu = -1
	bv = 7
	bw = 72340172838076673
	bx = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(V))) = int64(uint64(bt^bu)>>(uint(bv)%64))&bw + (bt | bx)
	aJ = V + 8
	by = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = int64(uint64(by^bu)>>(uint(bv)%64))&bw + (by | bx)
	aK = U + 16
	aL = aI - 2
	if aL != 0 {
		aI = aL
		U = aK
		goto af
	}
	if T&1 == 0 {
		goto U
	}
	aM = aK
	goto T
V:
	ck = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l+c))) = ck
	goto c
Y:
	aP = u
	Y = 8
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = (aP + Y) & d
	cp = *(*int64)(unsafe.Add(a, uint32(c+Z)))
	bB = cp & -9187201950435737472
	if bB == 0 {
		aP = Z
		Y = Y + 8
		goto ag
	}
	aQ = Z
	bC = bB
	goto Z
aa:
	cq = *(*int64)(unsafe.Add(a, uint32(c)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cq&-9187201950435737472))) >> 3)
	goto ab
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bR
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(bT)
	goto X
ac:
	aS = v + c
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = int32(uint32(X) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	aU = 8
	*(*uint8)(unsafe.Add(a, uint32(c+(v-aU)&d+aU))) = uint8(aT)
	h = c + (v^-1)*10
	if bN != 255 {
		goto ah
	}
	aV = 255
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aV)
	aW = 8
	*(*uint8)(unsafe.Add(a, uint32(c+d&(f-aW)+aW))) = uint8(aV)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(bO)
	cr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cr
	goto d
ad:
	aZ = d
	goto ae
q:
	bY = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = int32(uint32(a5) >> 1)
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, n, 25335236, bZ, b0, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return
m:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(j+E))))
	if 0 <= bf {
		goto ai
	}
	bh = bf
	F = E
aj:
	bi = base.I32_wrap_i64(bD) & 127
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(bi)
	bj = 8
	*(*uint8)(unsafe.Add(a, uint32(j+(F-bj)&w+bj))) = uint8(bi)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b6 - bh&bk
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b7 + bk
	bl = j + F*-10 - 10
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bl)+8)) = uint16(b8)
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bl))) = cu
	goto e
i:
	H = bF
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j+(int32(uint32(base.I32_wrap_i64(base.I64_ctz(H)))>>3)+x)&w*-10-10+y))))
	if ba == bb {
		goto am
	}
an:
	if ba == bb {
		goto e
	}
	bG = (H - 1) & H
	if base.B2i32(bG == 0) == 0 {
		H = bG
		goto ak
	}
	goto j
am:
	if y != 9 {
		y = y + 1
		goto al
	}
	goto an
k:
	if ad == 0 {
		bc = aa
		bd = 0
		goto n
	}
	E = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ad)))>>3) + x) & w
	goto l
ai:
	ct = *(*int64)(unsafe.Add(a, uint32(j)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ct&-9187201950435737472))) >> 3)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+bg))))
	bh = b5
	F = bg
	goto aj
}
func Fn606(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var j, k, l, av, n, bt, o, p, bu, aw, ax, g, q, r, s, ay int32
	var t, bv, h, u, bw, az, a, f, aA, v, aB, w, aC, aD, b, aE int32
	var x, aF, y, aG, z, aH, A, aI, B, aJ, C, aK, D, aL, E, aM int32
	var F, aN, G, aO, H, aP, I, aQ, J, aR, K, aS, L, aT, N, aU int32
	var O, aV, P, aW, Q, aX, R, aY, S, aZ, T, a0, U, a1, V, a2 int32
	var W, a3, X, a4, Y, a5, Z, a6, aa, a7, ab, a8, ac, a9, ad, ba int32
	var ae, bb, af, bc, ag, bd, ah, be, ai, bf, aj, bg, ak, bh, al, bi int32
	var am, bj, an, bk, ao, bl, ap, bm, aq, bn, ar, bo, as, bp, at, bx int32
	var au, by, bq, bz, br, i, bA, bs, bB, bC, c int32
	_, _, _ = bt, bv, bC
	if uint32(l0) <= 211 {
		goto d
	}
	if uint32(l0) < 4294967292 {
		goto e
	}
	bz = m.G0
	br = 16
	i = bz - br
	m.G0 = i
	*(*int32)(unsafe.Add(e, uint32(i))) = 8402110
	bA = m.G0
	bs = bA - br
	m.G0 = bs
	*(*int32)(unsafe.Add(e, uint32(bs)+12)) = i
	bB = *(*int32)(unsafe.Add(e, _consts[2]))
	m.StepsLeft = d - 1
	bC = Fn1052(m, bB, 8627305, i)
	e = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn10872(m)
	e = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = d
	return c
d:
	j = 48
	k = 25341024
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = int32(uint32(j) >> 1)
	av = k + l<<2
	n = *(*int32)(unsafe.Add(e, uint32(av)))
	bt = base.B2i32(uint32(n) < uint32(l0))
	if uint32(n) < uint32(l0) {
		goto g
	}
	o = k
h:
	if uint32(n) < uint32(l0) {
		goto i
	}
	p = l
j:
	if p != 0 {
		j = p
		k = o
		goto f
	}
	bu = *(*int32)(unsafe.Add(e, uint32(o)))
	c = bu
	goto a
g:
	o = av + 4
	goto h
i:
	p = j + (l ^ -1)
	goto j
e:
	aw = 210
	ax = base.I32_div_u_s(l0, aw)
	g = ax * aw
	q = 48
	r = 25341216
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s = int32(uint32(q) >> 1)
	ay = r + s<<2
	t = *(*int32)(unsafe.Add(e, uint32(ay)))
	bv = base.B2i32(uint32(t) < uint32(l0-g))
	if uint32(t) < uint32(l0-g) {
		goto l
	}
	h = r
m:
	if uint32(t) < uint32(l0-g) {
		goto n
	}
	u = s
o:
	if u != 0 {
		q = u
		r = h
		goto k
	}
	bw = *(*int32)(unsafe.Add(e, uint32(h)))
	az = (h - 25341216) >> 2
	a = bw + g
	f = -168
	aA = ax
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = *(*int32)(unsafe.Add(e, uint32(f)+uint32(_consts[3])))
	aB = base.I32_div_u_s(a, v)
	if uint32(aB) < uint32(v) {
		c = a
		goto a
	}
	if a == v*aB {
		goto b
	}
	w = *(*int32)(unsafe.Add(e, uint32(f)+uint32(_consts[4])))
	aC = base.I32_div_u_s(a, w)
	if uint32(aC) < uint32(w) {
		c = a
		goto a
	}
	if a == w*aC {
		goto b
	}
	aD = f + 8
	if aD != 0 {
		f = aD
		goto c
	}
	b = 211
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aE = base.I32_div_u_s(a, b)
	if uint32(aE) < uint32(b) {
		c = a
		goto a
	}
	if a == aE*b {
		goto b
	}
	x = b + 10
	aF = base.I32_div_u_s(a, x)
	if uint32(aF) < uint32(x) {
		c = a
		goto a
	}
	if a == x*aF {
		goto b
	}
	y = b + 12
	aG = base.I32_div_u_s(a, y)
	if uint32(aG) < uint32(y) {
		c = a
		goto a
	}
	if a == y*aG {
		goto b
	}
	z = b + 16
	aH = base.I32_div_u_s(a, z)
	if uint32(aH) < uint32(z) {
		c = a
		goto a
	}
	if a == z*aH {
		goto b
	}
	A = b + 18
	aI = base.I32_div_u_s(a, A)
	if uint32(aI) < uint32(A) {
		c = a
		goto a
	}
	if a == A*aI {
		goto b
	}
	B = b + 22
	aJ = base.I32_div_u_s(a, B)
	if uint32(aJ) < uint32(B) {
		c = a
		goto a
	}
	if a == B*aJ {
		goto b
	}
	C = b + 28
	aK = base.I32_div_u_s(a, C)
	if uint32(aK) < uint32(C) {
		c = a
		goto a
	}
	if a == C*aK {
		goto b
	}
	D = b + 30
	aL = base.I32_div_u_s(a, D)
	if uint32(aL) < uint32(D) {
		c = a
		goto a
	}
	if a == D*aL {
		goto b
	}
	E = b + 36
	aM = base.I32_div_u_s(a, E)
	if uint32(aM) < uint32(E) {
		c = a
		goto a
	}
	if a == E*aM {
		goto b
	}
	F = b + 40
	aN = base.I32_div_u_s(a, F)
	if uint32(aN) < uint32(F) {
		c = a
		goto a
	}
	if a == F*aN {
		goto b
	}
	G = b + 42
	aO = base.I32_div_u_s(a, G)
	if uint32(aO) < uint32(G) {
		c = a
		goto a
	}
	if a == G*aO {
		goto b
	}
	H = b + 46
	aP = base.I32_div_u_s(a, H)
	if uint32(aP) < uint32(H) {
		c = a
		goto a
	}
	if a == H*aP {
		goto b
	}
	I = b + 52
	aQ = base.I32_div_u_s(a, I)
	if uint32(aQ) < uint32(I) {
		c = a
		goto a
	}
	if a == I*aQ {
		goto b
	}
	J = b + 58
	aR = base.I32_div_u_s(a, J)
	if uint32(aR) < uint32(J) {
		c = a
		goto a
	}
	if a == J*aR {
		goto b
	}
	K = b + 60
	aS = base.I32_div_u_s(a, K)
	if uint32(aS) < uint32(K) {
		c = a
		goto a
	}
	if a == K*aS {
		goto b
	}
	L = b + 66
	aT = base.I32_div_u_s(a, L)
	if uint32(aT) < uint32(L) {
		c = a
		goto a
	}
	if a == L*aT {
		goto b
	}
	N = b + 70
	aU = base.I32_div_u_s(a, N)
	if uint32(aU) < uint32(N) {
		c = a
		goto a
	}
	if a == N*aU {
		goto b
	}
	O = b + 72
	aV = base.I32_div_u_s(a, O)
	if uint32(aV) < uint32(O) {
		c = a
		goto a
	}
	if a == O*aV {
		goto b
	}
	P = b + 78
	aW = base.I32_div_u_s(a, P)
	if uint32(aW) < uint32(P) {
		c = a
		goto a
	}
	if a == P*aW {
		goto b
	}
	Q = b + 82
	aX = base.I32_div_u_s(a, Q)
	if uint32(aX) < uint32(Q) {
		c = a
		goto a
	}
	if a == Q*aX {
		goto b
	}
	R = b + 88
	aY = base.I32_div_u_s(a, R)
	if uint32(aY) < uint32(R) {
		c = a
		goto a
	}
	if a == R*aY {
		goto b
	}
	S = b + 96
	aZ = base.I32_div_u_s(a, S)
	if uint32(aZ) < uint32(S) {
		c = a
		goto a
	}
	if a == S*aZ {
		goto b
	}
	T = b + 100
	a0 = base.I32_div_u_s(a, T)
	if uint32(a0) < uint32(T) {
		c = a
		goto a
	}
	if a == T*a0 {
		goto b
	}
	U = b + 102
	a1 = base.I32_div_u_s(a, U)
	if uint32(a1) < uint32(U) {
		c = a
		goto a
	}
	if a == U*a1 {
		goto b
	}
	V = b + 106
	a2 = base.I32_div_u_s(a, V)
	if uint32(a2) < uint32(V) {
		c = a
		goto a
	}
	if a == V*a2 {
		goto b
	}
	W = b + 108
	a3 = base.I32_div_u_s(a, W)
	if uint32(a3) < uint32(W) {
		c = a
		goto a
	}
	if a == W*a3 {
		goto b
	}
	X = b + 112
	a4 = base.I32_div_u_s(a, X)
	if uint32(a4) < uint32(X) {
		c = a
		goto a
	}
	if a == X*a4 {
		goto b
	}
	Y = b + 120
	a5 = base.I32_div_u_s(a, Y)
	if uint32(a5) < uint32(Y) {
		c = a
		goto a
	}
	if a == Y*a5 {
		goto b
	}
	Z = b + 126
	a6 = base.I32_div_u_s(a, Z)
	if uint32(a6) < uint32(Z) {
		c = a
		goto a
	}
	if a == Z*a6 {
		goto b
	}
	aa = b + 130
	a7 = base.I32_div_u_s(a, aa)
	if uint32(a7) < uint32(aa) {
		c = a
		goto a
	}
	if a == aa*a7 {
		goto b
	}
	ab = b + 136
	a8 = base.I32_div_u_s(a, ab)
	if uint32(a8) < uint32(ab) {
		c = a
		goto a
	}
	if a == ab*a8 {
		goto b
	}
	ac = b + 138
	a9 = base.I32_div_u_s(a, ac)
	if uint32(a9) < uint32(ac) {
		c = a
		goto a
	}
	if a == ac*a9 {
		goto b
	}
	ad = b + 142
	ba = base.I32_div_u_s(a, ad)
	if uint32(ba) < uint32(ad) {
		c = a
		goto a
	}
	if a == ad*ba {
		goto b
	}
	ae = b + 148
	bb = base.I32_div_u_s(a, ae)
	if uint32(bb) < uint32(ae) {
		c = a
		goto a
	}
	if a == ae*bb {
		goto b
	}
	af = b + 150
	bc = base.I32_div_u_s(a, af)
	if uint32(bc) < uint32(af) {
		c = a
		goto a
	}
	if a == af*bc {
		goto b
	}
	ag = b + 156
	bd = base.I32_div_u_s(a, ag)
	if uint32(bd) < uint32(ag) {
		c = a
		goto a
	}
	if a == ag*bd {
		goto b
	}
	ah = b + 162
	be = base.I32_div_u_s(a, ah)
	if uint32(be) < uint32(ah) {
		c = a
		goto a
	}
	if a == ah*be {
		goto b
	}
	ai = b + 166
	bf = base.I32_div_u_s(a, ai)
	if uint32(bf) < uint32(ai) {
		c = a
		goto a
	}
	if a == ai*bf {
		goto b
	}
	aj = b + 168
	bg = base.I32_div_u_s(a, aj)
	if uint32(bg) < uint32(aj) {
		c = a
		goto a
	}
	if a == aj*bg {
		goto b
	}
	ak = b + 172
	bh = base.I32_div_u_s(a, ak)
	if uint32(bh) < uint32(ak) {
		c = a
		goto a
	}
	if a == ak*bh {
		goto b
	}
	al = b + 178
	bi = base.I32_div_u_s(a, al)
	if uint32(bi) < uint32(al) {
		c = a
		goto a
	}
	if a == al*bi {
		goto b
	}
	am = b + 180
	bj = base.I32_div_u_s(a, am)
	if uint32(bj) < uint32(am) {
		c = a
		goto a
	}
	if a == am*bj {
		goto b
	}
	an = b + 186
	bk = base.I32_div_u_s(a, an)
	if uint32(bk) < uint32(an) {
		c = a
		goto a
	}
	if a == an*bk {
		goto b
	}
	ao = b + 190
	bl = base.I32_div_u_s(a, ao)
	if uint32(bl) < uint32(ao) {
		c = a
		goto a
	}
	if a == ao*bl {
		goto b
	}
	ap = b + 192
	bm = base.I32_div_u_s(a, ap)
	if uint32(bm) < uint32(ap) {
		c = a
		goto a
	}
	if a == ap*bm {
		goto b
	}
	aq = b + 196
	bn = base.I32_div_u_s(a, aq)
	if uint32(bn) < uint32(aq) {
		c = a
		goto a
	}
	if a == aq*bn {
		goto b
	}
	ar = b + 198
	bo = base.I32_div_u_s(a, ar)
	if uint32(bo) < uint32(ar) {
		c = a
		goto a
	}
	if a == ar*bo {
		goto b
	}
	as = b + 208
	bp = base.I32_div_u_s(a, as)
	if uint32(bp) < uint32(as) {
		c = a
		goto a
	}
	if a != as*bp {
		b = b + 210
		goto p
	}
b:
	at = az + 1
	bx = base.B2i32(at == 48)
	if at == 48 {
		goto q
	}
	au = at
r:
	by = *(*int32)(unsafe.Add(e, uint32(au<<2)+uint32(_consts[4])))
	bq = bx + aA
	az = au
	a = by + bq*210
	f = -168
	aA = bq
	goto c
l:
	h = ay + 4
	goto m
n:
	u = q + (s ^ -1)
	goto o
q:
	au = 0
	goto r
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var db, f, E, i, al, bo, bp, J, dc, V, am, an, bq, t, dd, br int32
	var de, l, df, dg, dh, di, ao, u, bs, ap, bt, K, dj, bu, bv, g int32
	var dk, e, d, h, bw, bx, by, bz, bA, bB, bC, aq, bD, bE, W, dl int32
	var dm, ar, dn, as, at, do, dp, bF, bG, dq, dr, ds, au, av, bH, dt int32
	var du, v, bI, aw, bJ, bK, X, dv, dw, ax, dx, ay, az, dy, dz, bL int32
	var bM, dA, dB, dC, aA, aB, bN, dD, dE, w, bO, bP, aC, dF, dG, dH int32
	var bQ, aD, dI, Y, Z, aE, bR, aa, bS, aF, F, aG, aH, bT, bU, bV int32
	var aI, bW, n, dJ, bX, L, N, aJ, aK, bY, bZ, b0, aL, b1, b2, aM int32
	var aN, aO, aP, dK, b3, b4, dL, b5, b6, dM, dN, b7, dO, dP, dQ, aQ int32
	var dR, dS, aR, b8, b9, ab, dT, dU, aS, dV, aT, aU, dW, dX, ca, cb int32
	var dY, dZ, d0, aV, aW, cc, d1, d2, x, cd, ce, d3, cf, aX, d4, d5 int32
	var cg, ch, ci, cj, d6, ck, d7, cl, aY, d8, d9, ea, j, q, y, aZ int32
	var a0, cm, eb, a1, ec, cn, ed, co, a2, ee, ef, cp, a3, eg, z, eh int32
	var cq, cr, A, O, cs, ct, G, ac, a4, cu, ei, cv, cw, cx, a5, ad int32
	var ej, ek, el, r, a6, B, em, H, en, cy, cz, C, P, cA, cB, I int32
	var ae, a7, cC, eo, cD, cE, cF, a8, af, ep, eq, er, s, a9, Q, cG int32
	var cH, c, es, cI, et, eu, cJ, ev, ba, cK, bb, bc, bd, be, cL, cM int32
	var R, o, bf, cN, ew, S, ex, ey, cO, cP, cQ, ag, D, cR, cS, cT int32
	var bg, bh, ah, T, cU, U, cV, ai, bi, cW, cX, cY, ez int32
	var eA, eB, eC, eD, bj, bk, cZ, c0, aj, eE, c1, c2, eF, c3, ak, bl int64
	var c4, c5, bm, c6, eG, eH, eI, eJ, eK, eL, bn, eM, c7, c8, c9, da int64
	var eN, k, p int64
	db = m.G0
	f = db - 128
	m.G0 = f
	E = l1
	i = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if al != 37 {
		goto L
	}
	bo = 0
	bp = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	switch J - 45 {
	case 0, 3:
		goto M
	case 1, 2:
		V = bo
		am = J
		an = bp
		goto p
	default:
	}
	if J != 95 {
		V = bo
		am = J
		an = bp
		goto p
	}
M:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	V = J
	am = dc
	an = 2
p:
	bq = am & 255
	t = E + an + base.B2i32(bq == 43)
	dd = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if uint32(dd-48) <= 9 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	ao = 0
	u = t
O:
	bs = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bt = ap - 67
	if base.B2i32(22 < uint32(bt))|base.B2i32(int32(1)<<(uint(bt)%32)&4194329 == bs) != 0 {
		K = bs
		goto q
	}
	if ao != 0 {
		K = ao
		goto q
	}
	K = base.B2i32(t != u)
q:
	switch ap - 69 {
	case 0, 10:
		goto P
	default:
		bu = u
		bv = ap
	}
Q:
	g = f + 16
	dk = m.G0
	e = dk - 80
	m.G0 = e
	d = 48
	h = f + 124
	bw = base.I32_extend8_s(bv)
	switch bw - 37 {
	case 0:
		goto R
	default:
		c = 0
	case 28:
		goto S
	case 29:
		goto T
	case 30:
		goto U
	case 31:
		Q = 8399445
		goto j
	case 33:
		goto V
	case 34, 66:
		goto W
	case 35:
		goto X
	case 36:
		goto Y
	case 40:
		goto Z
	case 45:
		goto aa
	case 46:
		goto ab
	case 47:
		goto ac
	case 48:
		goto ad
	case 49:
		goto ae
	case 50:
		goto af
	case 51:
		goto ag
	case 52:
		goto ah
	case 53:
		goto ai
	case 60:
		goto aj
	case 61, 67:
		goto ak
	case 62:
		H = 131112
		goto l
	case 63:
		bB = d
		goto r
	case 64:
		goto al
	case 69:
		goto am
	case 72:
		goto an
	case 73:
		goto ao
	case 75:
		goto ap
	case 77:
		goto aq
	case 78:
		goto ar
	case 79:
		goto as
	case 80:
		goto at
	case 82:
		goto au
	case 83:
		goto av
	case 84:
		goto aw
	case 85:
		goto ax
	}
a:
	m.G0 = e + 80
	if c == 0 {
		bi = i
		goto ay
	}
	if K == 0 {
		goto az
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch cI - 43 {
	case 0, 2:
		goto aA
	default:
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+124))
	ba = c
	cK = cI
	bb = et
aB:
	if cK&255 != 48 {
		R = ba
		o = bb
		goto s
	}
	bc = ba
	bd = bb
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = bc + 1
	cL = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if 9 < uint32(cL-48) {
		goto aD
	}
	cM = bd - 1
	if cL == 48 {
		bc = be
		bd = cM
		goto aC
	}
	R = be
	o = cM
s:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = o
	bf = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = bf + 1
	ew = int32(*(*int8)(unsafe.Add(a, uint32(R+bf))))
	if uint32(ew-48) < 10 {
		bf = cN
		goto aE
	}
	if uint32(o) < uint32(K) {
		goto aF
	}
	S = o
aG:
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ex < -1900 {
		goto aH
	}
	if bq != 43 {
		ag = S
		D = i
		goto t
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ey == 67 {
		goto aI
	}
	cO = 5
aJ:
	if uint32(o^-1+S+cN) < uint32(cO) {
		ag = S
		D = i
		goto t
	}
	cP = 43
aK:
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(cP)
	cQ = 1
	ag = S - cQ
	D = i + cQ
t:
	if base.B2i32(uint32(ag) <= uint32(o))|base.B2i32(100 <= uint32(D)) != 0 {
		bh = R
		ah = o
		T = D
		goto u
	}
	cR = ag + (o ^ -1)
	cS = 99 - D
	if uint32(cR) < uint32(cS) {
		goto aL
	}
	cT = cS
aM:
	bg = cT + 1
	if bg != 0 {
		goto aN
	}
aO:
	bh = R
	ah = o
	T = bg + D
u:
	cU = 100 - T
	if uint32(ah) < uint32(cU) {
		goto aP
	}
	U = cU
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = U
	if U != 0 {
		goto aR
	}
aS:
	cV = bu
	ai = U + T
aT:
	if uint32(ai) < 100 {
		E = cV + 1
		i = ai
		goto K
	}
	bi = ai
ay:
	if bi == 100 {
		goto aU
	}
	cW = bi
aV:
	cX = cW
	cY = 0
aW:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+cX))) = uint8(ez)
	m.G0 = f + 128
	m.StepsLeft = b
	return cY
aX:
	cX = i
	cY = i
	goto aW
L:
	if al == 0 {
		goto aX
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(al)
	cV = E
	ai = i + 1
	goto aT
N:
	br = f + 12
	de = m.G0
	l = de - 128
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, l, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eA = Fn1007(m, l, 10, 1, 4294967295)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto aY
	}
aZ:
	m.G0 = l + 128
	di = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = base.I32_wrap_i64(eA)
	u = di
	goto O
aY:
	df = *(*int32)(unsafe.Add(a, uint32(l)+104))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(br))) = df + (t + (dg - dh))
	goto aZ
P:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bu = u + 1
	bv = dj
	goto Q
j:
	m.StepsLeft = b - 1
	cG = Fn942(m, g, Q, l2, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto a0
	}
	cH = 0
a1:
	c = cH
	goto a
l:
	if H == 14 {
		goto a2
	}
	cz = 65535
	C = H & cz
	P = H >> 16
	if base.B2i32(C != cz)|base.B2i32(5 < P) == 0 {
		goto a3
	}
	I = 8637602
	switch P - 1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
		s = I
	case 3:
		goto a6
	case 4:
		goto a7
	}
c:
	a9 = s
v:
	Q = a9
	goto j
aq:
	H = 131115
	goto l
f:
	m.StepsLeft = b - 1
	em = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	c = B
	goto a
k:
	if z == 14 {
		goto a8
	}
	cr = 65535
	A = z & cr
	O = z >> 16
	if base.B2i32(A != cr)|base.B2i32(5 < O) == 0 {
		goto a9
	}
	G = 8637602
	switch O - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
		r = G
	case 3:
		goto bc
	case 4:
		goto bd
	}
d:
	a6 = r
w:
	B = a6
	goto f
be:
	z = bx | 131072
	goto k
e:
	if V != 0 {
		goto bf
	}
	aZ = y
bg:
	if aZ != 95 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	cn = e + 32
	ed = m.G0
	co = 16
	a2 = ed - co
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cn
	m.StepsLeft = b - 1
	ee = Fn996(m, g, 100, 8524464, cn)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + co
	*(*int32)(unsafe.Add(a, uint32(h))) = ee
	c = g
	goto a
b:
	q = 2
	y = j
	p = k
	goto e
bi:
	eN = base.I64_rem_s(aj, int64(100))
	j = d
	k = eN
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	c = 8627206
	goto a
ai:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if d9 < 0 {
		goto bj
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	B = ea
	goto f
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if d5 < 0 {
		goto bk
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ch = 3600
	ci = base.I32_div_s(cg, ch)
	cj = 100
	d6 = base.I32_div_s(base.I32_extend16_s(cg-ci*ch), int32(60))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ci*cj + base.I32_extend16_s(d6)
	ck = e - -64
	d7 = m.G0
	cl = 16
	aY = d7 - cl
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = ck
	m.StepsLeft = b - 1
	d8 = Fn996(m, g, cj, 8532880, ck)
	a = m.M
	b = m.StepsLeft
	m.G0 = aY + cl
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	c = g
	goto a
ah:
	c9 = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	da = c9 + 1900
	if c9 < 8100 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = da
	ce = e + 48
	d3 = m.G0
	cf = 16
	aX = d3 - cf
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ce
	m.StepsLeft = b - 1
	d4 = Fn996(m, g, 100, 8524470, ce)
	a = m.M
	b = m.StepsLeft
	m.G0 = aX + cf
	*(*int32)(unsafe.Add(a, uint32(h))) = d4
	c = g
	goto a
aw:
	eM = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	c7 = base.I64_rem_s(eM+1900, int64(100))
	c8 = c7 >> 63
	j = d
	k = c7 ^ c8 - c8
	goto b
ag:
	H = 131114
	goto l
av:
	H = 131113
	goto l
m:
	q = 1
	y = d
	p = bn
	goto e
au:
	eL = int64(*(*int32)(unsafe.Add(a, uint32(l2)+24)))
	bn = eL
	goto m
ae:
	aR = 53
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ab = 7
	dT = base.I32_rem_u_s(b9+6, ab)
	dU = base.I32_div_u_s(b8-dT+ab, ab)
	aS = b9 - b8
	dV = base.I32_rem_u_s(aS+369, ab)
	aT = dU + base.B2i32(uint32(dV) < 3)
	if aT != aR {
		goto bm
	}
	d0 = base.I32_rem_u_s(aS+371, int32(7))
	switch d0 - 3 {
	case 0:
		goto bn
	case 1:
		x = aR
		goto g
	default:
	}
x:
	x = 1
g:
	cd = x
bo:
	j = d
	k = base.I64_extend_i32_u(cd)
	goto b
af:
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aQ = 7
	dR = base.I32_rem_u_s(dQ+6, aQ)
	dS = base.I32_div_u_s(dP-dR+aQ, aQ)
	j = d
	k = base.I64_extend_i32_u(dS)
	goto b
ad:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b7 = 7
	dO = base.I32_div_u_s(dM-dN+b7, b7)
	j = d
	k = base.I64_extend_i32_u(dO)
	goto b
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if b5 != 0 {
		goto bp
	}
	b6 = 7
bq:
	bn = base.I64_extend_i32_s(b6)
	goto m
ac:
	Q = 8548669
	goto j
as:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	c = 8637601
	goto a
ab:
	eK = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	j = d
	k = eK
	goto b
ar:
	aD = 0
	dI = m.G0
	Y = dI - 16
	m.G0 = Y
	c3 = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 12 <= uint32(Z) {
		goto br
	}
	aF = Z
	ak = c3
bs:
	F = Y + 12
	if uint64(ak-2) <= 136 {
		goto bt
	}
	bl = ak - 100
	c4 = 400
	c5 = base.I64_div_s(bl, c4)
	bm = bl - c5*c4
	bW = base.I32_wrap_i64(bm)
	if bm < 0 {
		goto bu
	}
	n = bW
bv:
	if n != 0 {
		goto bw
	}
	aJ = aD
	aK = 1
bx:
	if F != 0 {
		aL = aK
		b1 = aJ
		b2 = aD
		goto y
	}
	aM = aK
	aN = aJ
	aO = aD
z:
	c6 = bl*31536000 + base.I64_extend_i32_s(aO+(aN*24+(base.I32_wrap_i64(bm>>63)+base.I32_wrap_i64(c5))*97)-aM)*86400 + 946771200
by:
	aP = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[5])))
	dK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dK != 0 {
		goto bz
	}
	b3 = aP
bA:
	if 1 < aF {
		goto bB
	}
	b4 = aP
bC:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eG = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	eH = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	eI = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	m.G0 = Y + 16
	eJ = int64(*(*int32)(unsafe.Add(a, uint32(l2)+36)))
	bn = eI + (c6 + base.I64_extend_i32_s(b4) + base.I64_extend_i32_s(dL-1)*86400 + eG*3600 + eH*60) - eJ
	goto m
aa:
	Q = 8556314
	goto j
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 11 < dH {
		goto bD
	}
	bQ = 131110
bE:
	z = bQ
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	c = 8637599
	goto a
Z:
	eF = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	j = d
	k = eF
	goto b
an:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j = d
	k = base.I64_extend_i32_s(dG + 1)
	goto b
am:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q = 3
	y = d
	p = base.I64_extend_i32_s(dF + 1)
	goto e
Y:
	bP = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto bF
	}
	c1 = base.I64_extend_i32_s(aC)
	if 12 < aC {
		goto bG
	}
	c2 = c1
bH:
	q = bP
	y = d
	p = c2
	goto e
X:
	eE = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	j = d
	k = eE
	goto b
W:
	bj = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	bk = bj + 1900
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if bC <= 2 {
		goto bI
	}
	if uint32(bC) < 361 {
		aj = bk
		goto A
	}
	aw = 53
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = 7
	dv = base.I32_rem_u_s(bK+6, X)
	dw = base.I32_div_u_s(bJ-dv+X, X)
	ax = bK - bJ
	dx = base.I32_rem_u_s(ax+369, X)
	ay = dw + base.B2i32(uint32(dx) < 3)
	if ay != aw {
		goto bJ
	}
	dC = base.I32_rem_u_s(ax+371, int32(7))
	switch dC - 3 {
	case 0:
		goto bK
	case 1:
		w = aw
		goto h
	default:
	}
B:
	w = 1
h:
	bO = w
bL:
	if bO == 1 {
		goto bM
	}
	c0 = bk
bN:
	aj = c0
A:
	if bw == 103 {
		goto bi
	}
	q = 4
	y = d
	p = aj
	goto e
V:
	Q = 8532903
	goto j
r:
	eD = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	j = bB
	k = eD
	goto b
al:
	bB = 95
	goto r
U:
	eB = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	eC = base.I64_div_s(eB+1900, int64(100))
	j = d
	k = eC
	goto b
T:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 11 < uint32(bA) {
		B = 8582501
		goto f
	}
	z = bA + 131098
	goto k
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 11 < uint32(bz) {
		B = 8582501
		goto f
	}
	z = bz + 131086
	goto k
S:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if 6 < uint32(by) {
		B = 8582501
		goto f
	}
	z = by + 131079
	goto k
aj:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(bx) <= 6 {
		goto be
	}
	B = 8582501
	goto f
bI:
	aq = 53
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = 7
	dl = base.I32_rem_u_s(bE+6, W)
	dm = base.I32_div_u_s(bD-dl+W, W)
	ar = bE - bD
	dn = base.I32_rem_u_s(ar+369, W)
	as = dm + base.B2i32(uint32(dn) < 3)
	if as != aq {
		goto bO
	}
	ds = base.I32_rem_u_s(ar+371, int32(7))
	switch ds - 3 {
	case 0:
		goto bP
	case 1:
		v = aq
		goto i
	default:
	}
C:
	v = 1
i:
	bI = v
bQ:
	if bI == 1 {
		goto bR
	}
	cZ = bj + 1899
bS:
	aj = cZ
	goto A
bO:
	if as != 0 {
		v = as
		goto i
	}
	at = 52
	do = base.I32_rem_u_s(ar+6, int32(7))
	switch do - 4 {
	case 0:
	case 1:
		goto bT
	default:
		v = at
		goto i
	}
D:
	bI = 53
	goto bQ
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bF = base.I32_rem_s(dp, int32(400))
	if bF&3 != 1 {
		v = at
		goto i
	}
	bG = (bF + 1899) & 65535
	dq = base.I32_rem_u_s(bG, int32(400))
	dr = base.I32_rem_u_s(bG, int32(100))
	if dr != 0 {
		goto D
	}
	if dq != 0 {
		v = at
		goto i
	}
	goto D
bP:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 2147481747 < au {
		goto bU
	}
	av = au
bV:
	if av&3 != 0 {
		goto C
	}
	bH = av + 1900
	dt = base.I32_rem_s(bH, int32(400))
	du = base.I32_rem_s(bH, int32(100))
	if base.B2i32(dt == 0)|du != 0 {
		v = aq
		goto i
	}
	goto C
bU:
	av = au - 2000
	goto bV
bR:
	cZ = bk
	goto bS
bJ:
	if ay != 0 {
		w = ay
		goto h
	}
	az = 52
	dy = base.I32_rem_u_s(ax+6, int32(7))
	switch dy - 4 {
	case 0:
	case 1:
		goto bW
	default:
		w = az
		goto h
	}
E:
	bO = 53
	goto bL
bW:
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bL = base.I32_rem_s(dz, int32(400))
	if bL&3 != 1 {
		w = az
		goto h
	}
	bM = (bL + 1899) & 65535
	dA = base.I32_rem_u_s(bM, int32(400))
	dB = base.I32_rem_u_s(bM, int32(100))
	if dB != 0 {
		goto E
	}
	if dA != 0 {
		w = az
		goto h
	}
	goto E
bK:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 2147481747 < aA {
		goto bX
	}
	aB = aA
bY:
	if aB&3 != 0 {
		goto B
	}
	bN = aB + 1900
	dD = base.I32_rem_s(bN, int32(400))
	dE = base.I32_rem_s(bN, int32(100))
	if base.B2i32(dD == 0)|dE != 0 {
		w = aw
		goto h
	}
	goto B
bX:
	aB = aA - 2000
	goto bY
bM:
	c0 = bj + 1901
	goto bN
bF:
	q = bP
	y = d
	p = 12
	goto e
bG:
	c2 = c1 - 12
	goto bH
bD:
	bQ = 131111
	goto bE
br:
	aE = 12
	bR = base.I32_div_s(Z, aE)
	aa = Z - bR*aE
	if aa < 0 {
		goto bZ
	}
	bS = aa
b0:
	aF = bS
	ak = base.I64_extend_i32_s(bR+aa>>31) + c3
	goto bs
bZ:
	bS = aa + aE
	goto b0
bt:
	aG = base.I32_wrap_i64(ak)
	aH = (aG - 68) >> 2
	if aG&3 == 0 {
		goto b1
	}
	if F == 0 {
		aI = aH
		goto F
	}
	bU = aH
	bV = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	aI = bU
F:
	c6 = base.I64_extend_i32_s(aG*31536000 + aI*86400 + 2087447296)
	goto by
b1:
	bT = aH - 1
	if F == 0 {
		aI = bT
		goto F
	}
	bU = bT
	bV = 1
	goto b2
y:
	*(*int32)(unsafe.Add(a, uint32(F))) = aL
	aM = aL
	aN = b1
	aO = b2
	goto z
b3:
	bY = int32(uint32(N) >> 2)
	bZ = 0
	b0 = base.B2i32(N&3 == bZ)
	if F == bZ {
		aM = b0
		aN = L
		aO = bY
		goto z
	}
	aL = b0
	b1 = L
	b2 = bY
	goto y
bu:
	n = bW + 400
	goto bv
bw:
	if 200 <= n {
		goto b4
	}
	dJ = base.B2i32(99 < n)
	if 99 < n {
		goto b5
	}
	bX = n
b6:
	L = dJ
	N = bX
G:
	if N != 0 {
		goto b3
	}
	aJ = L
	aK = 0
	goto bx
b4:
	if !(300 <= uint32(n)) {
		L = 2
		N = n - 200
		goto G
	}
	L = 3
	N = n - 300
	goto G
b5:
	bX = n - 100
	goto b6
bz:
	b3 = aP + 86400
	goto bA
bB:
	b4 = b3
	goto bC
bp:
	b6 = b5
	goto bq
bm:
	if aT != 0 {
		x = aT
		goto g
	}
	aU = 52
	dW = base.I32_rem_u_s(aS+6, int32(7))
	switch dW - 4 {
	case 0:
	case 1:
		goto b7
	default:
		x = aU
		goto g
	}
H:
	cd = 53
	goto bo
b7:
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ca = base.I32_rem_s(dX, int32(400))
	if ca&3 != 1 {
		x = aU
		goto g
	}
	cb = (ca + 1899) & 65535
	dY = base.I32_rem_u_s(cb, int32(400))
	dZ = base.I32_rem_u_s(cb, int32(100))
	if dZ != 0 {
		goto H
	}
	if dY != 0 {
		x = aU
		goto g
	}
	goto H
bn:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 2147481747 < aV {
		goto b8
	}
	aW = aV
b9:
	if aW&3 != 0 {
		goto x
	}
	cc = aW + 1900
	d1 = base.I32_rem_s(cc, int32(400))
	d2 = base.I32_rem_s(cc, int32(100))
	if base.B2i32(d1 == 0)|d2 != 0 {
		x = aR
		goto g
	}
	goto x
b8:
	aW = aV - 2000
	goto b9
bl:
	q = 4
	y = d
	p = da
	goto e
bk:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	c = 8637602
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	c = 8637602
	goto a
ca:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	ef = m.G0
	cp = 16
	a3 = ef - cp
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = e
	m.StepsLeft = b - 1
	eg = Fn996(m, g, 100, 8524457, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + cp
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	c = g
	goto a
bf:
	aZ = V
	goto bg
bh:
	if aZ != 45 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	a0 = 16
	cm = e + a0
	eb = m.G0
	a1 = eb - a0
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cm
	m.StepsLeft = b - 1
	ec = Fn996(m, g, 100, 8524471, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + a0
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	c = g
	goto a
a8:
	eh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eh != 0 {
		goto cb
	}
	cq = 8558739
cc:
	a6 = cq
	goto w
cb:
	cq = 8574429
	goto cc
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(l3+O<<2)))
	if cs != 0 {
		goto cd
	}
	ct = 8572277
ce:
	a6 = ct
	goto w
cd:
	ct = cs + 8
	goto ce
I:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ej == 0 {
		r = ad
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l3+O<<2)))
	m.StepsLeft = b - 1
	el = Fn948(m, ad, ek)
	a = m.M
	b = m.StepsLeft
	r = el
	goto d
n:
	if A != 0 {
		goto cf
	}
	a5 = ac
cg:
	if O == 1 {
		r = a5
		goto d
	}
	ad = a5
	goto I
bd:
	if 3 < uint32(A) {
		r = G
		goto d
	}
	ac = 25352544
	goto n
bc:
	if A == 0 {
		ad = G
		goto I
	}
	r = G
	goto d
bb:
	if 49 < uint32(A) {
		r = G
		goto d
	}
	ac = 25352224
	goto n
ba:
	if 1 < uint32(A) {
		r = G
		goto d
	}
	ac = 25352214
	goto n
cf:
	a4 = ac
	cu = A
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ei = Fn1018(m, a4)
	a = m.M
	b = m.StepsLeft
	cv = 1
	cw = ei + a4 + cv
	cx = cu - cv
	if cx != 0 {
		a4 = cw
		cu = cx
		goto ch
	}
	a5 = cw
	goto cg
a2:
	en = *(*int32)(unsafe.Add(a, uint32(l3)))
	if en != 0 {
		goto ci
	}
	cy = 8558739
cj:
	a9 = cy
	goto v
ci:
	cy = 8574429
	goto cj
a3:
	cA = *(*int32)(unsafe.Add(a, uint32(l3+P<<2)))
	if cA != 0 {
		goto ck
	}
	cB = 8572277
cl:
	a9 = cB
	goto v
ck:
	cB = cA + 8
	goto cl
J:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ep == 0 {
		s = af
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l3+P<<2)))
	m.StepsLeft = b - 1
	er = Fn948(m, af, eq)
	a = m.M
	b = m.StepsLeft
	s = er
	goto c
o:
	if C != 0 {
		goto cm
	}
	a8 = ae
cn:
	if P == 1 {
		s = a8
		goto c
	}
	af = a8
	goto J
a7:
	if 3 < uint32(C) {
		s = I
		goto c
	}
	ae = 25352544
	goto o
a6:
	if C == 0 {
		af = I
		goto J
	}
	s = I
	goto c
a5:
	if 49 < uint32(C) {
		s = I
		goto c
	}
	ae = 25352224
	goto o
a4:
	if 1 < uint32(C) {
		s = I
		goto c
	}
	ae = 25352214
	goto o
cm:
	a7 = ae
	cC = C
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eo = Fn1018(m, a7)
	a = m.M
	b = m.StepsLeft
	cD = 1
	cE = eo + a7 + cD
	cF = cC - cD
	if cF != 0 {
		a7 = cE
		cC = cF
		goto co
	}
	a8 = cE
	goto cn
a0:
	cH = g
	goto a1
az:
	es = *(*int32)(unsafe.Add(a, uint32(f)+124))
	bh = c
	ah = es
	T = i
	goto u
aA:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cJ = 1
	ev = *(*int32)(unsafe.Add(a, uint32(f)+124))
	ba = c + cJ
	cK = eu
	bb = ev - cJ
	goto aB
aD:
	R = bc
	o = bd
	goto s
aF:
	S = K
	goto aG
aH:
	cP = 45
	goto aK
aI:
	cO = 3
	goto aJ
aL:
	cT = cR
	goto aM
aN:
	base.MemoryFill(m, l0+D, int32(48), bg)
	goto aO
aP:
	U = ah
	goto aQ
aR:
	base.MemoryCopy(m, l0+T, bh, U)
	goto aS
aU:
	cW = 99
	goto aV
}
func Fn1982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, af, ag, ah, k, bz, bA, ai, aj, ak, al, am, an, ao, ap, aq int64
	var bB, bC, ar, as, bD, bE, bF, at, au, bG, av, aw, bH, bI, ax, bJ int64
	var ay, J, bK, az, K, bL, aA, aB, aC, aD, L, bM, bN, bO, bP, bQ int64
	var bR, bS int64
	var bT, b, bU, aE, C, bV, aF, bW, o, bX, aG, aH, bY, bZ, b0, b1 int32
	var D, b2, b3, aI, q, b4, b5, aJ, b6, b7, aK, b8, b9, l, aL, ca int32
	var aM, cb, cc, cd, ce, cf, cg, i, N, ch, aN, ci, aO, aP, cj, ck int32
	var aQ, aR, cl, cm, p, j, cn, co, cp, aS, aT, aU, O, cq, cr, aV int32
	var aW, cs, ct, cu, aX, cv, cw, cx, cy, cz, cA, P, aY, cB, cC, d int32
	var aZ, a0, Q, cD, a1, cE, a2, cF, cG, a3, a4, cH, a5, a6, a7, a8 int32
	var cI, a9, ba, bb, R, cJ, bc, cK, bd, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, v, be, bf, w, E, cU, S, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, e, bg, r, bh, c5, c6, bi, T, U, V, bj, c7, c8 int32
	var c9, da, db, x, bk, y, F, dc, W, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, f, bl, s, bm, dn, do, bn, X, Y, Z, bo, dp, dq int32
	var dr, ds, dt, du, z, bp, A, G, dv, aa, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, g, bq, t, br, dG, dH, bs, ab, ac, ad, bt, dI int32
	var dJ, dK, dL, dM, dN, bu, dO, dP, n, dQ, h, dR, H, u, dS, dT int32
	var dU, bv, dV, dW, dX, bw, bx, by, I, dY, dZ, d0, d1, B, d2, d3 int32
	ae = 0
	bT = m.G0
	b = bT - 192
	m.G0 = b
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25380736
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aE = 56
	C = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bX = *(*int32)(unsafe.Add(a, uint32(aF+aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+512))
	if aG != 0 {
		D = aG
		goto o
	}
	aH = 0
	m.StepsLeft = c - 1
	bY = Fn6632(m, l0, b+72, 64, 1)
	a = m.M
	c = m.StepsLeft
	if bY == aH {
		D = aH
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+56)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+512))
	D = b1
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	if D == 0 {
		goto t
	}
	m.StepsLeft = c - 1
	q = Fn1976(m, l0, b+176, l2)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if b6&48 != 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b7 == 25436536 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == 25380976 {
		goto p
	}
	l = q
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if ca&48 != 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if cb != 25437567 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+672))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cd == cf {
		goto z
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+9)))
	if cg != 0 {
		p = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if i == 0 {
		p = i
		goto b
	}
	N = i & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if ch != 0 {
		p = i
		goto b
	}
	aN = N - -64
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN+int32(uint32(i)>>6)&16380-256)))))
	aO = int32(uint32(i) >> 3)
	if int32(uint32(ci)>>(uint(aO)%32))&1 != 0 {
		p = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)+32))
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)+8))))
	if cj != 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if ck == 1 {
		p = i
		goto b
	}
	aQ = 1
	aR = aO&131071 + aQ
	cl = 0
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN+int32(uint32(aR)>>3)&32764-256)))))
	if int32(uint32(cm)>>(uint(aR)%32))&aQ == cl {
		p = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, i)
	a = m.M
	c = m.StepsLeft
	p = i
b:
	j = p
i:
	if j != 0 {
		goto B
	}
C:
	if j != 0 {
		goto D
	}
	aS = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, aS, 1)
	a = m.M
	c = m.StepsLeft
	B = aS
j:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	m.G0 = b + 192
	m.StepsLeft = c
	return B
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	B = 0
	goto j
u:
	B = 0
	goto j
q:
	aU = b + 48
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = ag
	O = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	ah = -541165879296
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(l4) | ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(l3) | ah
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	aW = b + 180
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	m.StepsLeft = c - 1
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, aV, l0, aW, b+184)
	a = m.M
	c = m.StepsLeft
	if cu == O {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aX != 0 {
		goto E
	}
	P = 0
F:
	aY = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -541165879296
	bz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if ai == 0 {
		goto G
	}
	aj = ai | -498216206336
H:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if ak == 0 {
		goto I
	}
	al = ak | -498216206336
J:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	if am == 0 {
		goto K
	}
	an = am | -498216206336
L:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	if ao == 0 {
		goto M
	}
	ap = ao | -498216206336
N:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	if P != 0 {
		goto O
	}
	aq = -532575944704
P:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	cB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB | -498216206336
	bC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = bC&4294967279 | -541165879280
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int64)(unsafe.Add(a, uint32(d+16)))
	aZ = base.I32_wrap_i64(as)
	if aZ&1 != 0 {
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if bd != cN {
		goto a
	}
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(d+28))))
	if bG<<32 != -523986010112 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cO != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aw = av & -4294967296
	if aw != -532575944704 {
		goto R
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cS != 0 {
		goto a
	}
S:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cT != 0 {
		goto a
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if bI<<32 != -532575944704 {
		goto a
	}
	if aw == -532575944704 {
		goto T
	}
	ax = 768
U:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = (as|ar<<16)&4294967039 | ax | -541165879296
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	v = 1
	be = b + 168
	bf = d + 24
	ay = *(*int64)(unsafe.Add(a, uint32(bf)))
	if uint64(ay) < 18446743571198377984 {
		goto f
	}
	w = base.I32_wrap_i64(ay)
	E = w & -1048576
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if cU != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	if cV == 0 {
		goto f
	}
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cW)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if cX == 1 {
		goto V
	}
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, c2, w, c4)
	a = m.M
	c = m.StepsLeft
f:
	J = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = J
	if uint64(J) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if e == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bg != d {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(v) < uint32(r) {
		goto X
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bi = c6 + r
	if uint32(bi) < uint32(v) {
		goto k
	}
	T = 2
	U = bi
Y:
	if uint32(v) < uint32(r) {
		goto Z
	}
	V = r
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = V
	if uint32(T) < uint32(U) {
		goto ab
	}
	bj = T
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bj - V
ad:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	x = 4
	bk = d + 48
	az = *(*int64)(unsafe.Add(a, uint32(bk)))
	if uint64(az) < 18446743571198377984 {
		goto g
	}
	y = base.I32_wrap_i64(az)
	F = y & -1048576
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if dc != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(F)+32))
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if dd == 0 {
		goto g
	}
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(de)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto g
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if df == 1 {
		goto ae
	}
af:
	dk = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, dk, y, dm)
	a = m.M
	c = m.StepsLeft
g:
	K = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = K
	if uint64(K) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if f == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bl != d {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(x) < uint32(s) {
		goto ag
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bn = do + s
	if uint32(bn) < uint32(x) {
		goto l
	}
	X = 5
	Y = bn
ah:
	if uint32(x) < uint32(s) {
		goto ai
	}
	Z = s
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = Z
	if uint32(X) < uint32(Y) {
		goto ak
	}
	bo = X
al:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bo - Z
am:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if du&156 != 0 {
		goto an
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	if aA == 0 {
		goto ao
	}
	aB = aA | -498216206336
ap:
	aC = aB
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	z = 5
	bp = d + 56
	aD = *(*int64)(unsafe.Add(a, uint32(bp)))
	if uint64(aD) < 18446743571198377984 {
		goto h
	}
	A = base.I32_wrap_i64(aD)
	G = A & -1048576
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	if dv != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if dw == 0 {
		goto h
	}
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(dx)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto h
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if dy == 1 {
		goto ar
	}
as:
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, dD, A, dF)
	a = m.M
	c = m.StepsLeft
h:
	L = *(*int64)(unsafe.Add(a, uint32(b+168)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = L
	if uint64(L) < 18446743571198377984 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if g == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bq != d {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(z) < uint32(t) {
		goto at
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bs = dH + t
	if uint32(bs) < uint32(z) {
		goto m
	}
	ab = 6
	ac = bs
au:
	if uint32(z) < uint32(t) {
		goto av
	}
	ad = t
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ad
	if uint32(ab) < uint32(ac) {
		goto ax
	}
	bt = ab
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bt - ad
az:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = dN + 16
	bM = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = bM&4294967291 | -541165879292
	I = 1
n:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	B = I
	goto j
p:
	aT = q
	goto q
v:
	aK = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, aK, 1)
	a = m.M
	c = m.StepsLeft
	B = aK
	goto j
x:
	j = l
	goto i
y:
	j = l
	goto i
z:
	j = l
	goto i
A:
	m.StepsLeft = c - 1
	Fn3537(m, i)
	a = m.M
	c = m.StepsLeft
	j = i
	goto i
B:
	if l != j {
		l = j
		goto w
	}
	goto C
D:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp == 25380976 {
		aT = j
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = b - -64
	dQ = m.G0
	h = dQ - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	dR = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(dR)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	H = h + 32
	m.StepsLeft = c - 1
	u = Fn6851(m, l0, 25377664, 8637760, H)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto aA
	}
aB:
	m.G0 = h + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if u == 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	dV = Fn1971(m, l0, aY, b+176)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bw = dV
	bx = dX
	by = dW
aD:
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	I = bw
	goto n
r:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	I = O
	goto n
E:
	cv = *(*int32)(unsafe.Add(a, uint32(aX+56)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.StepsLeft = c - 1
	cz = Fn6436(m, cy, l0, aW)
	a = m.M
	c = m.StepsLeft
	if cz == 0 {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	P = cA
	goto F
G:
	aj = -532575944704
	goto H
I:
	al = -532575944704
	goto J
K:
	an = -532575944704
	goto L
M:
	ap = -532575944704
	goto N
O:
	aq = base.I64_extend_i32_u(P) | -498216206336
	goto P
Q:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(bD|bE) != 0 {
		goto a
	}
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if bF<<32 != -532575944704 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != 0 {
		goto aE
	}
aF:
	if aZ&2 != 0 {
		goto aG
	}
	a3 = 40
aH:
	au = *(*int64)(unsafe.Add(a, uint32(b - -64 + a3)))
	if au&-4294967296 == -498216206336 {
		goto aI
	}
aJ:
	m.StepsLeft = c - 1
	cK = Fn1970(m, l0, aY, b - -64)
	a = m.M
	c = m.StepsLeft
	I = cK
	goto n
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cE != 25380976 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(Q+40)))
	if at&-4294967296 != -498216206336 {
		goto s
	}
	a2 = base.I32_wrap_i64(at)
	if a2 == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	if cF != 0 {
		goto a
	}
s:
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cG != a0 {
		goto a
	}
	goto aF
aG:
	a3 = 32
	goto aH
aI:
	a4 = base.I32_wrap_i64(au)
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 25455664 {
		goto aK
	}
	bb = a5
	R = a6
aL:
	if R != 25515568 {
		goto aM
	}
aN:
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = cJ
aO:
	if bc != a0 {
		goto a
	}
	goto aJ
aK:
	a7 = a4
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == 25455664 {
		a7 = a8
		goto aP
	}
	bb = a9
	R = ba
	goto aL
aM:
	if R != 25515592 {
		bc = 0
		goto aO
	}
	goto aN
R:
	cP = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+56)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if cR != base.I32_wrap_i64(av) {
		goto a
	}
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	if bH == 0 {
		goto S
	}
	goto a
T:
	ax = 256
	goto U
V:
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+68))
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+172)))
	if cZ != c1 {
		goto f
	}
	goto W
aQ:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ad
k:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if c7 != 1 {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if c8 != 0 {
		goto c
	}
	if bg != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	da = *(*int32)(unsafe.Add(a, uint32(e)+172))
	db = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(da) < uint32(db) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto c
X:
	bh = 2
	if uint32(bh) < uint32(r) {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	T = bh
	U = c5 + r
	goto Y
Z:
	V = v
	goto aa
ab:
	bj = U
	goto ac
aR:
	m.StepsLeft = c - 1
	c9 = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if c9 == 0 {
		goto aQ
	}
	goto aS
ae:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+68))
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di+172)))
	if dh != dj {
		goto g
	}
	goto af
aT:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto am
l:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dp != 1 {
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dq != 0 {
		goto d
	}
	if bl != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	ds = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ds) < uint32(dt) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ag:
	bm = 5
	if uint32(bm) < uint32(s) {
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+196))
	X = bm
	Y = dn + s
	goto ah
ai:
	Z = x
	goto aj
ak:
	bo = Y
	goto al
aU:
	m.StepsLeft = c - 1
	dr = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if dr == 0 {
		goto aT
	}
	goto aV
an:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	aC = bL
	goto aq
ao:
	aB = -532575944704
	goto ap
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+68))
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB+172)))
	if dA != dC {
		goto h
	}
	goto as
aW:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto az
m:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dI != 1 {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dJ != 0 {
		goto e
	}
	if bq != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	dL = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dL) < uint32(dM) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto e
at:
	br = 6
	if uint32(br) < uint32(t) {
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ab = br
	ac = dG + t
	goto au
av:
	ad = z
	goto aw
ax:
	bt = ac
	goto ay
aX:
	m.StepsLeft = c - 1
	dK = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if dK == 0 {
		goto aW
	}
	goto aY
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bN = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bO
	dT = *(*int32)(unsafe.Add(a, uint32(n)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+56))
	bP = *(*int64)(unsafe.Add(a, uint32(n)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(n)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bQ
	m.StepsLeft = c - 1
	Fn2035(m, u, dS, H, h+24, dT, dU, h+16, h+8)
	a = m.M
	c = m.StepsLeft
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(n)+24)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bR | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, u, 9, H)
	a = m.M
	c = m.StepsLeft
	bS = *(*int64)(unsafe.Add(a, uint32(n)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bS
	m.StepsLeft = c - 1
	Fn1121(m, u, 10, H)
	a = m.M
	c = m.StepsLeft
	goto aB
aC:
	bw = 0
	bx = bv
	by = o
	goto aD
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, af, ag, k, bu, bv, ah, ai, aj, ak, al, am, an, ao, ap, bw int64
	var bx, aq, ar, by, bz, bA, as, at, bB, au, av, bC, bD, aw, bE, ax int64
	var I, bF, ay, J, bG, az, aA, aB, aC, K, bH, bI, bJ, bK, bL, bM int64
	var bN int64
	var bO, b, bP, aD, C, bQ, aE, bR, o, bS, aF, aG, bT, bU, bV, bW int32
	var D, bX, bY, aH, q, bZ, b0, aI, b1, b2, b3, b4, l, aJ, b5, aK int32
	var b6, b7, b8, b9, ca, cb, i, L, cc, aL, cd, aM, aN, ce, cf, aO int32
	var aP, cg, ch, p, j, ci, cj, ck, cl, cm, aQ, aR, N, cn, co, aS int32
	var aT, cp, cq, cr, aU, cs, ct, cu, cv, cw, cx, O, aV, cy, cz, d int32
	var aW, aX, P, cA, aY, cB, aZ, cC, cD, a0, a1, cE, a2, a3, a4, a5 int32
	var cF, a6, a7, a8, Q, cG, a9, cH, ba, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, v, bb, bc, w, E, cR, R, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, e, bd, r, be, c2, c3, bf, S, T, U, bg, c4, c5 int32
	var c6, c7, c8, x, bh, y, F, c9, V, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, f, bi, s, bj, dk, dl, bk, W, X, Y, bl, dm, dn int32
	var do, dp, dq, dr, z, bm, A, G, ds, Z, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, g, bn, t, bo, dD, dE, bp, aa, ab, ac, bq, dF int32
	var dG, dH, dI, dJ, dK, br, dL, dM, n, dN, h, dO, H, u, dP, dQ int32
	var dR, bs, dS, dT, dU, B, dV, dW, dX, dY, dZ, d0, bt, d1, d2, ad int32
	ae = 0
	bO = m.G0
	b = bO - 192
	m.G0 = b
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25380736
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = 56
	C = l0 + aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bS = *(*int32)(unsafe.Add(a, uint32(aE+aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+512))
	if aF != 0 {
		D = aF
		goto o
	}
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn6632(m, l0, b+72, 64, 1)
	a = m.M
	c = m.StepsLeft
	if bT == aG {
		D = aG
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+56)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+512))
	D = bW
o:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	if D == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	q = Fn1976(m, l0, b+176, l2)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if b1&48 != 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b2 == 25436536 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 25380976 {
		goto p
	}
	l = q
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if b5&48 != 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if b6 != 25437567 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+672))
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if b8 == ca {
		goto z
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+9)))
	if cb != 0 {
		p = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if i == 0 {
		p = i
		goto b
	}
	L = i & -1048576
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if cc != 0 {
		p = i
		goto b
	}
	aL = L - -64
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL+int32(uint32(i)>>6)&16380-256)))))
	aM = int32(uint32(i) >> 3)
	if int32(uint32(cd)>>(uint(aM)%32))&1 != 0 {
		p = i
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)+32))
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if ce != 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if cf == 1 {
		p = i
		goto b
	}
	aO = 1
	aP = aM&131071 + aO
	cg = 0
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL+int32(uint32(aP)>>3)&32764-256)))))
	if int32(uint32(ch)>>(uint(aP)%32))&aO == cg {
		p = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, i)
	a = m.M
	c = m.StepsLeft
	p = i
b:
	j = p
i:
	if j != 0 {
		goto B
	}
C:
	if j != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
k:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	ad = 0
q:
	m.G0 = b + 192
	m.StepsLeft = c
	return ad
r:
	aR = b + 48
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = ag
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -541165879293
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -541165879294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ag
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	aT = b + 180
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	m.StepsLeft = c - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, aS, l0, aT, b+184)
	a = m.M
	c = m.StepsLeft
	if cr == N {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aU != 0 {
		goto E
	}
	O = 0
F:
	aV = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -541165879296
	bu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if ah == 0 {
		goto G
	}
	ai = ah | -498216206336
H:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if aj == 0 {
		goto I
	}
	ak = aj | -498216206336
J:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	if al == 0 {
		goto K
	}
	am = al | -498216206336
L:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	if an == 0 {
		goto M
	}
	ao = an | -498216206336
N:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	if O != 0 {
		goto O
	}
	ap = -532575944704
P:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	cy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw | -498216206336
	bx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aq = bx&4294967287 | -541165879288
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int64)(unsafe.Add(a, uint32(d+16)))
	aW = base.I32_wrap_i64(ar)
	if aW&1 != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if ba != cK {
		goto a
	}
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(d+28))))
	if bB<<32 != -523986010112 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cL != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+136))
	av = au & -4294967296
	if av != -532575944704 {
		goto R
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cP != 0 {
		goto a
	}
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cQ != 0 {
		goto a
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if bD<<32 != -532575944704 {
		goto a
	}
	if av == -532575944704 {
		goto T
	}
	aw = 768
U:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = (ar|aq<<16)&4294967039 | aw | -541165879296
	bE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	v = 1
	bb = b + 168
	bc = d + 24
	ax = *(*int64)(unsafe.Add(a, uint32(bc)))
	if uint64(ax) < 18446743571198377984 {
		goto f
	}
	w = base.I32_wrap_i64(ax)
	E = w & -1048576
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	if cR != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if cS == 0 {
		goto f
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cT)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if cU == 1 {
		goto V
	}
W:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, cZ, w, c1)
	a = m.M
	c = m.StepsLeft
f:
	I = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = I
	if uint64(I) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if e == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bd != d {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(v) < uint32(r) {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bf = c3 + r
	if uint32(bf) < uint32(v) {
		goto l
	}
	S = 2
	T = bf
Y:
	if uint32(v) < uint32(r) {
		goto Z
	}
	U = r
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = U
	if uint32(S) < uint32(T) {
		goto ab
	}
	bg = S
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bg - U
ad:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	x = 4
	bh = d + 48
	ay = *(*int64)(unsafe.Add(a, uint32(bh)))
	if uint64(ay) < 18446743571198377984 {
		goto g
	}
	y = base.I32_wrap_i64(ay)
	F = y & -1048576
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c9 != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)+32))
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if da == 0 {
		goto g
	}
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(db)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if dc == 1 {
		goto ae
	}
af:
	dh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(di<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, dh, y, dj)
	a = m.M
	c = m.StepsLeft
g:
	J = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = J
	if uint64(J) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if f == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bi != d {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(x) < uint32(s) {
		goto ag
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bk = dl + s
	if uint32(bk) < uint32(x) {
		goto m
	}
	W = 5
	X = bk
ah:
	if uint32(x) < uint32(s) {
		goto ai
	}
	Y = s
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = Y
	if uint32(W) < uint32(X) {
		goto ak
	}
	bl = W
al:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bl - Y
am:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dr&156 != 0 {
		goto an
	}
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	if az == 0 {
		goto ao
	}
	aA = az | -498216206336
ap:
	aB = aA
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	z = 5
	bm = d + 56
	aC = *(*int64)(unsafe.Add(a, uint32(bm)))
	if uint64(aC) < 18446743571198377984 {
		goto h
	}
	A = base.I32_wrap_i64(aC)
	G = A & -1048576
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if ds != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if dt == 0 {
		goto h
	}
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(du)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto h
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if dv == 1 {
		goto ar
	}
as:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, dA, A, dC)
	a = m.M
	c = m.StepsLeft
h:
	K = *(*int64)(unsafe.Add(a, uint32(b+168)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = K
	if uint64(K) < 18446743571198377984 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if g == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bn != d {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(z) < uint32(t) {
		goto at
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bp = dE + t
	if uint32(bp) < uint32(z) {
		goto n
	}
	aa = 6
	ab = bp
au:
	if uint32(z) < uint32(t) {
		goto av
	}
	ac = t
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ac
	if uint32(aa) < uint32(ab) {
		goto ax
	}
	bq = aa
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bq - ac
az:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = dK + 16
	bH = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(br))) = bH&4294967291 | -541165879292
	B = 1
j:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	bt = 0
	if B == bt {
		ad = bt
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+56)))
	ad = d2
	goto q
p:
	aQ = q
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	goto k
v:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto k
x:
	j = l
	goto i
y:
	j = l
	goto i
z:
	j = l
	goto i
A:
	m.StepsLeft = c - 1
	Fn3537(m, i)
	a = m.M
	c = m.StepsLeft
	j = i
	goto i
B:
	if l != j {
		l = j
		goto w
	}
	goto C
D:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 25380976 {
		aQ = j
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = b - -64
	dN = m.G0
	h = dN - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	dO = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(dO)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	H = h + 32
	m.StepsLeft = c - 1
	u = Fn6851(m, l0, 25377664, 8637760, H)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto aA
	}
aB:
	m.G0 = h + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	if u == 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	dS = Fn1971(m, l0, aV, b+176)
	a = m.M
	c = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	B = dS
	goto j
s:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	B = N
	goto j
E:
	cs = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.StepsLeft = c - 1
	cw = Fn6436(m, cv, l0, aT)
	a = m.M
	c = m.StepsLeft
	if cw == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	O = cx
	goto F
G:
	ai = -532575944704
	goto H
I:
	ak = -532575944704
	goto J
K:
	am = -532575944704
	goto L
M:
	ao = -532575944704
	goto N
O:
	ap = base.I64_extend_i32_u(O) | -498216206336
	goto P
Q:
	by = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(by|bz) != 0 {
		goto a
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if bA<<32 != -532575944704 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P != 0 {
		goto aD
	}
aE:
	if aW&2 != 0 {
		goto aF
	}
	a0 = 40
aG:
	at = *(*int64)(unsafe.Add(a, uint32(b - -64 + a0)))
	if at&-4294967296 == -498216206336 {
		goto aH
	}
aI:
	m.StepsLeft = c - 1
	cH = Fn1970(m, l0, aV, b - -64)
	a = m.M
	c = m.StepsLeft
	B = cH
	goto j
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cB != 25380976 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if as&-4294967296 != -498216206336 {
		goto t
	}
	aZ = base.I32_wrap_i64(as)
	if aZ == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	if cC != 0 {
		goto a
	}
t:
	cD = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cD != aX {
		goto a
	}
	goto aE
aF:
	a0 = 32
	goto aG
aH:
	a1 = base.I32_wrap_i64(at)
	cE = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 25455664 {
		goto aJ
	}
	a8 = a2
	Q = a3
aK:
	if Q != 25515568 {
		goto aL
	}
aM:
	cG = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = cG
aN:
	if a9 != aX {
		goto a
	}
	goto aI
aJ:
	a4 = a1
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 25455664 {
		a4 = a5
		goto aO
	}
	a8 = a6
	Q = a7
	goto aK
aL:
	if Q != 25515592 {
		a9 = 0
		goto aN
	}
	goto aM
R:
	cM = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+56)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if cO != base.I32_wrap_i64(au) {
		goto a
	}
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	if bC == 0 {
		goto S
	}
	goto a
T:
	aw = 256
	goto U
V:
	cV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX+172)))
	if cW != cY {
		goto f
	}
	goto W
aP:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ad
l:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if c4 != 1 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if c5 != 0 {
		goto c
	}
	if bd != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(c7) < uint32(c8) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto c
X:
	be = 2
	if uint32(be) < uint32(r) {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	S = be
	T = c2 + r
	goto Y
Z:
	U = v
	goto aa
ab:
	bg = T
	goto ac
aQ:
	m.StepsLeft = c - 1
	c6 = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if c6 == 0 {
		goto aP
	}
	goto aR
ae:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+68))
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df+172)))
	if de != dg {
		goto g
	}
	goto af
aS:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto am
m:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dm != 1 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dn != 0 {
		goto d
	}
	if bi != 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	dp = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dp) < uint32(dq) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ag:
	bj = 5
	if uint32(bj) < uint32(s) {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+196))
	W = bj
	X = dk + s
	goto ah
ai:
	Y = x
	goto aj
ak:
	bl = X
	goto al
aT:
	m.StepsLeft = c - 1
	do = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if do == 0 {
		goto aS
	}
	goto aU
an:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	aB = bG
	goto aq
ao:
	aA = -532575944704
	goto ap
ar:
	dw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy+172)))
	if dx != dz {
		goto h
	}
	goto as
aV:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto az
n:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dF != 1 {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dG != 0 {
		goto e
	}
	if bn != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	dI = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dI) < uint32(dJ) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto e
at:
	bo = 6
	if uint32(bo) < uint32(t) {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aa = bo
	ab = dD + t
	goto au
av:
	ac = z
	goto aw
ax:
	bq = ab
	goto ay
aW:
	m.StepsLeft = c - 1
	dH = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if dH == 0 {
		goto aV
	}
	goto aX
aA:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bJ
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+56))
	bK = *(*int64)(unsafe.Add(a, uint32(n)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(n)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bL
	m.StepsLeft = c - 1
	Fn2035(m, u, dP, H, h+24, dQ, dR, h+16, h+8)
	a = m.M
	c = m.StepsLeft
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(n)+24)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bM | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, u, 9, H)
	a = m.M
	c = m.StepsLeft
	bN = *(*int64)(unsafe.Add(a, uint32(n)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bN
	m.StepsLeft = c - 1
	Fn1121(m, u, 10, H)
	a = m.M
	c = m.StepsLeft
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	B = 0
	goto j
}
func Fn2817(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bN, e, S, g, bO, bP, bQ, bR, bS, s, at, n, bT, w, x int32
	var au, bU, t, u, bV, y, z, bW, bX, bY, av, bZ, aw, b0, ax, b1 int32
	var ay, b2, az, T, aA, aB, d, aC, b3, b4, b5, b6, b7, A, B, b8 int32
	var b9, C, ca, cb, cc, cd, ce, cf, D, cg, ch, ci, cj, ck, E, F int32
	var cl, cm, cn, aD, aE, co, cp, aF, cq, cr, aG, cs, ct, q, cu, G int32
	var cv, U, cw, cx, cy, cz, cA, aH, f, aI, cB, aJ, aK, cC, aL, cD int32
	var V, aM, aN, aO, cE, cF, cG, aP, W, aQ, cH, cI, cJ, aR, aS, cK int32
	var aT, cL, aU, X, aV, aW, v, cM, cN, c, Y, H, aX, cO, o, Z int32
	var cP, cQ, aY, I, aa, aZ, cR, a0, cS, cT, a1, cU, cV, cW, cX, cY int32
	var a2, cZ, c0, c1, a3, c2, ab, a4, a5, c3, r, c4, a6, a7, c5, c6 int32
	var c7, c8, a8, ac, ad, c9, ae, af, da, a9, ba, db, dc, bb, bc, bd int32
	var p, dd, de, ag, be, df, ah, j, J, dg, dh, di, bf, bg, dj, bh int32
	var dk, ai, aj, bi, ak, bj, al, bk, am, an, bl, dl, bm, bn, bo, bp int32
	var bq, ao, h, i, dm, k, br, dn, bs, do, bt, dp, bu, dq, bv, dr int32
	var bw, ds, bx, dt, by, bz, bA, bB, du, bC, bD, bE, bF, dv, ap, aq int32
	var bG, K, bH, ar, bI, bJ, dw, bK, dx, as, bL, dy, L, dz, dA, N int32
	var dB, dC, O, dD, dE, dF, P, dG, dH, Q, dI, l int32
	var bM, dJ, dK, dL int64
	R = 0
	bN = m.G0
	e = bN - 48
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if bO&8 == R {
		goto j
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+92)))
	if bP == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bQ = Fn2633(m, l0, S+60)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		l = R
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+96))
	s = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+392)))
	if at != 0 {
		goto s
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	av = s + 8
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = av + bY<<4
t:
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(bZ)
	aw = base.B2i32(at == 0)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&1 == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ax == b1 {
		goto k
	}
	az = ax
	T = 0
w:
	if T != 0 {
		goto x
	}
	aA = az
y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+12)))
	if 19 < uint32(aB) {
		goto z
	}
	if int32(1)<<(uint(aB)%32)&1029111 != 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = cn
B:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE | 16777216
j:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cp = Fn2624(m, co)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cp|aF&114688 != 0 {
		goto C
	}
D:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	if cq&6656 != 512 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if cr == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+56)))
	if cs == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ct = Fn2633(m, l0, aG+24)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(q)+56)))
	if cu == 0 {
		goto b
	}
	G = q + 24
	cv = m.G0
	U = cv - 48
	m.G0 = U
	cw = *(*int32)(unsafe.Add(a, uint32(G)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if G == cz {
		goto F
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+92)))
	aH = base.B2i32(q+60 == G) & base.B2i32(cA != 0)
G:
	m.StepsLeft = b - 1
	f = Fn2619(m, U+12, G, aH)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(cw|cy&4096 != 0) == 0 {
		goto l
	}
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if cI == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aT != cL {
		aU = aT
		X = 0
		goto m
	}
	v = 0
c:
	m.G0 = U + 48
	if v == 0 {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cM | 8388608
e:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if uint32(aX) <= uint32(Y) {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(H)+64))
	o = cO + Y*20
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z&4194560 != 0 {
		goto f
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	if cP&64 != 0 {
		goto f
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if cQ&24 != 0 {
		goto f
	}
	aY = Z | 134217728
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if I != 0 {
		goto L
	}
M:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if cV != 0 {
		goto N
	}
O:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if a2&2 != 0 {
		goto P
	}
	a3 = a2
Q:
	c2 = a3 | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(c2)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+100))
	if uint32(a5) <= uint32(ab) {
		goto R
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a4)+96))
	r = c3 + ab*36
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if c4&32 != 0 {
		goto S
	}
T:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	*(*uint16)(unsafe.Add(a, uint32(r)+32)) = uint16(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = dL
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	c8 = c7 | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(c8)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad != 0 {
		goto U
	}
	bb = a8
	bc = 0
V:
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+124))
	p = bc + bd
	if uint32(p) < uint32(bd) {
		goto W
	}
	ag = 1
	if p == 0 {
		l = ag
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 2147483649 <= uint32(p) {
		goto X
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(j)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if uint32(dg-J) < uint32(p) {
		goto Y
	}
	bf = J
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = bf + p
	bg = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if uint32(bg) <= uint32(ah) {
		goto aa
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+64))
	bh = dj + ah*20
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	dk = *(*int32)(unsafe.Add(a, uint32(j)+108))
	ai = dk + J<<2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+124))
	if bi != 0 {
		goto ab
	}
	bC = ai
	bD = aj
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		l = ag
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bE)))
	ap = dv
	aq = bC
	bG = bF << 2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ap)))
	bH = 0
	if base.B2i32(K == bH)|base.B2i32(K&-268435456 != 268435456) == bH {
		goto ae
	}
af:
	as = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	bL = bG - as
	if bL != 0 {
		ap = ap + as
		aq = aq + as
		bG = bL
		goto ad
	}
	l = ag
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dH = m.G0
	Q = dH - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	m.StepsLeft = b - 1
	dI = Fn10873(m, 8584077, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dI
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dF = m.G0
	P = dF - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(P))) = ah
	m.StepsLeft = b - 1
	dG = Fn10873(m, 8584077, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dG
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+73)) = uint8(dE)
	l = 0
	goto a
R:
	dC = m.G0
	O = dC - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(O))) = ab
	m.StepsLeft = b - 1
	dD = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dD
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dA = m.G0
	N = dA - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N))) = aa
	m.StepsLeft = b - 1
	dB = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dB
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dy = m.G0
	L = dy - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(L))) = Y
	m.StepsLeft = b - 1
	dz = Fn10873(m, 8584077, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dz
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if n != 0 {
		goto aj
	}
	w = 0
ak:
	x = n + w<<2
	au = x + w<<4
	if n == 0 {
		y = x
		z = R
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1 < uint32(bU) {
		goto al
	}
	t = w<<2 + n + 16
	u = n + 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(t) {
		y = t
		z = u
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bV) < 2 {
		t = t + 16
		u = u + 4
		goto am
	}
	y = t
	z = u
g:
	*(*int64)(unsafe.Add(a, uint32(e)+25)) = 0
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+33)) = 0
	goto t
aj:
	w = int32(1) << (uint(32-bT) % 32)
	goto ak
al:
	y = x
	z = n
	goto g
k:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aD&65536 == 0 {
		goto j
	}
	aE = aD
	goto B
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ay == b2 {
		goto k
	}
	az = 0
	T = ay
	goto w
v:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if b0 != 0 {
		goto an
	}
	goto b
x:
	aA = T
	goto y
A:
	d = e + 8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aC == 1 {
		goto ao
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if b4 == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = b5 + 16
	B = b6 + 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if uint32(b7) <= uint32(A) {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b8) < 2 {
		A = A + 16
		B = B + 4
		goto ap
	}
n:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if b9 != 0 {
		goto d
	}
	C = aC
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C&1 != 0 {
		goto aq
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cc == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd == ce {
		goto d
	}
ar:
	m.StepsLeft = b - 1
	cf = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if D == 1 {
		goto as
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ch == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = ci + 16
	F = cj + 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if uint32(ck) <= uint32(E) {
		C = D
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cl) <= 1 {
		E = E + 16
		F = F + 4
		goto at
	}
	C = D
	goto i
au:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	aw = cm
	goto u
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b3 + 16
	goto n
d:
	goto au
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ca != cb {
		goto ar
	}
	goto d
as:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cg + 16
	C = D
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aF | 8388608
	goto D
E:
	l = 0
	goto a
F:
	aH = 1
	goto G
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
p:
	v = 1
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if aI == 0 {
		goto av
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aK == cC {
		v = aJ
		goto c
	}
	V = aJ
	aM = aK
aw:
	if V != 0 {
		goto ax
	}
	aN = aM
ay:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+12)))
	if 19 < uint32(aO) {
		goto q
	}
	if int32(1)<<(uint(aO)%32)&937487 != 0 {
		goto r
	}
	if aI != 0 {
		goto az
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cF == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = 0
	W = cG
aB:
	if W != 0 {
		goto aC
	}
	aQ = aP
aD:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+13)))
	if cH == 0 {
		goto r
	}
	goto p
aE:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aL != cD {
		V = aL
		aM = 0
		goto aw
	}
	v = 0
	goto c
av:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cB != 0 {
		goto aE
	}
	goto o
ax:
	aN = V
	goto ay
r:
	m.StepsLeft = b - 1
	Fn2620(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
aA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = cE
	W = 0
	goto aB
aC:
	aQ = W
	goto aD
m:
	if X != 0 {
		goto aF
	}
	aV = aU
aG:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+12)))
	if 19 < uint32(aW) {
		goto q
	}
	if int32(1)<<(uint(aW)%32)&937487 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn2620(m, f)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cJ == 0 {
		goto o
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS == cK {
		v = aR
		goto c
	}
	aU = aR
	X = aS
	goto m
aF:
	aV = X
	goto aG
f:
	aY = Z & -134217729
	goto K
L:
	if I&-268435456 == 268435456 {
		goto aH
	}
	a1 = I
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a1
	goto M
aH:
	aa = I & 268435455
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+276))
	if uint32(aZ) <= uint32(aa) {
		goto ai
	}
	cR = *(*int32)(unsafe.Add(a, uint32(H)+272))
	a0 = *(*int32)(unsafe.Add(a, uint32(cR+aa<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cS | 6
	cT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a1 = cT
	goto aI
N:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cW | 1610612736
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(o)+18)))
	cY = cX | 8
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(cY)
	goto O
P:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+18)))
	c0 = cZ | 1
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(c0)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	a3 = c1
	goto Q
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a7 = base.I32_rotr(a6&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a7<<5&1073741824 | a7<<7 | int32(uint32(a6)>>2)
	goto T
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = ad - 1
	af = c9 + ad<<2 - 4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if da == 0 {
		goto aK
	}
aL:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	db = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	bb = ba
	bc = dc
	goto V
aK:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ae
	a9 = ae - 1
	if a9 != -1 {
		ae = a9
		af = af - 4
		goto aJ
	}
	goto aL
W:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(dd)+74)) = uint8(de)
	l = 0
	goto a
X:
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+74)) = uint8(df)
	l = 0
	goto a
Y:
	m.StepsLeft = b - 1
	dh = Fn11128(m, j+108, p, 16)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto ah
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)+112))
	bf = di
	goto Z
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+120))
	bj = bi << 2
	al = bj - 4
	bk = 28
	if al&bk == bk {
		goto aM
	}
	am = ak
	an = ai
	bl = 0 - (int32(uint32(al)>>2)+1)&7
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dl | 1879048192
	bm = 4
	bn = am + bm
	bo = an + bm
	bp = bl + 1
	if bp != 0 {
		am = bn
		an = bo
		bl = bp
		goto aN
	}
	bq = bn
	ao = bo
aO:
	if 28 <= uint32(al) {
		goto aP
	}
	bB = ao
aQ:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = bB
	bD = du
	goto ac
aM:
	bq = ak
	ao = ai
	goto aO
aP:
	h = bq
	i = ao
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	k = 1879048192
	*(*int32)(unsafe.Add(a, uint32(i))) = dm | k
	br = 4
	dn = *(*int32)(unsafe.Add(a, uint32(h+br)))
	*(*int32)(unsafe.Add(a, uint32(i+br))) = dn | k
	bs = 8
	do = *(*int32)(unsafe.Add(a, uint32(h+bs)))
	*(*int32)(unsafe.Add(a, uint32(i+bs))) = do | k
	bt = 12
	dp = *(*int32)(unsafe.Add(a, uint32(h+bt)))
	*(*int32)(unsafe.Add(a, uint32(i+bt))) = dp | k
	bu = 16
	dq = *(*int32)(unsafe.Add(a, uint32(h+bu)))
	*(*int32)(unsafe.Add(a, uint32(i+bu))) = dq | k
	bv = 20
	dr = *(*int32)(unsafe.Add(a, uint32(h+bv)))
	*(*int32)(unsafe.Add(a, uint32(i+bv))) = dr | k
	bw = 24
	ds = *(*int32)(unsafe.Add(a, uint32(h+bw)))
	*(*int32)(unsafe.Add(a, uint32(i+bw))) = ds | k
	bx = 28
	dt = *(*int32)(unsafe.Add(a, uint32(h+bx)))
	*(*int32)(unsafe.Add(a, uint32(i+bx))) = dt | k
	by = 32
	bz = i + by
	bA = h + by
	if bA != ak+bj {
		h = bA
		i = bz
		goto aR
	}
	bB = bz
	goto aQ
ae:
	ar = K & 268435455
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+276))
	if uint32(bJ) <= uint32(ar) {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bI)+272))
	bK = *(*int32)(unsafe.Add(a, uint32(dw+ar<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dx | 6
	goto af
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cl, d, s, ab, t, aE, aF, aG, aH, cm, cn, aI, b, co, cp, ac int32
	var p, aJ, l, cq, u, v, aK, aL, cr, q, r, cs, w, x, ct, cu int32
	var aM, cv, y, cw, cx, cy, cz, cA, cB, z, cC, cD, cE, cF, cG, A int32
	var B, cH, C, D, cI, aN, cJ, E, cK, aO, aP, aQ, aR, cL, cM, cN int32
	var cO, ad, ae, F, cP, cQ, G, af, ag, ah, cR, cS, ai, cT, k, n int32
	var aS, aj, aT, ak, aU, al, aV, am, cU, aW, aX, aY, aZ, a0, an, e int32
	var f, cV, a1, cW, a2, cX, a3, cY, a4, cZ, a5, c0, a6, c1, a7, c2 int32
	var a8, a9, ba, o, bb, bc, ao, bd, ap, be, aq, bf, ar, c3, bg, bh int32
	var bi, bj, bk, as, g, h, c4, bl, c5, bm, c6, bn, c7, bo, c8, bp int32
	var c9, bq, da, br, db, bs, bt, bu, at, au, bv, bw, av, bx, aw, by int32
	var ax, bz, ay, dc, bA, bB, bC, bD, bE, bF, i, j, dd, bG, de, bH int32
	var df, bI, dg, bJ, dh, bK, di, bL, dj, bM, dk, bN, bO, bP, bQ, dl int32
	var bR, bS, az, bT, H, bU, dm, dn, bV, bW, bX, bY, aA, do, bZ, dp int32
	var b0, dq, dr, ds, b1, dt, b2, du, b3, b4, dv, dw, dx, dy, dz, I int32
	var J, dA, dB, K, dC, dD, dE, dF, dG, dH, L, dI, dJ, dK, dL, dM int32
	var N, O, dN, dO, dP, dQ, b5, aB, b6, dR, b7, dS, dT, dU, b8, dV int32
	var dW, b9, ca, dX, dY, dZ, d0, d1, P, Q, d2, d3, R, d4, d5, d6 int32
	var d7, d8, d9, S, ea, eb, ec, ed, ee, T, U, ef, eg, eh, ei, cb int32
	var aC, cc, ej, cd, ek, el, em, ce, en, eo, cf, cg, ep, eq, er, es int32
	var et, V, W, eu, ev, X, ew, ex, ey, ez, eA, eB, Y, eC, eD, eE int32
	var eF, eG, Z, aa, eH, ch, ci, cj int32
	var aD, ck int64
	cl = m.G0
	d = cl - 160
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = t
	aE = d + 136
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = t
	aF = d + 96
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aD
	aG = d + 56
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	aH = ab + 8
	cm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aI = cn & 4096
	b = d + 4
	co = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if l2 != co {
		goto z
	}
	ac = 1
A:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+392)))
	if aJ != 0 {
		goto B
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cu)
	aM = p + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM + cv<<4
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ac)
	if ac != 0 {
		goto a
	}
	y = base.B2i32(aJ == 0)
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y&1 != 0 {
		goto D
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cy == 0 {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cz == cA {
		goto a
	}
F:
	m.StepsLeft = c - 1
	cB = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if cB != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if z == 1 {
		goto G
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cD == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = cE + 16
	B = cF + 4
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if uint32(cG) <= uint32(A) {
		y = z
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cH) <= 1 {
		A = A + 16
		B = B + 4
		goto I
	}
	y = z
	goto g
z:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+92)))
	ac = base.B2i32(s+60 == l2) & base.B2i32(cp != 0)
	goto A
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if C == 1 {
		goto J
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cJ == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == cK {
		goto q
	}
	aO = 0
	if aI != 0 {
		bR = E
		bS = aO
		goto r
	}
	aP = E
	aQ = aO
	aR = E
K:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+13)))
	az = aP
	bT = aQ
	H = cL << 30
L:
	if az != 0 {
		goto M
	}
	bU = bT
N:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+12)))
	switch dm {
	case 0, 1, 2, 6, 7, 9, 17, 18, 19:
		goto O
	case 3, 10, 11, 14:
		goto P
	case 4, 8, 12, 13, 15, 16:
		goto Q
	case 5:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l != 0 {
		goto S
	}
	u = 0
T:
	v = l + u<<2
	aK = v + u<<4
	aL = 0
	if l == aL {
		w = aL
		x = v
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(cr) {
		goto U
	}
	q = u<<2 + l + 16
	r = l + 4
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aK) <= uint32(q) {
		w = r
		x = q
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cs) < 2 {
		q = q + 16
		r = r + 4
		goto V
	}
	w = r
	x = q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = 0
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+25)) = 0
	goto C
S:
	u = int32(1) << (uint(32-cq) % 32)
	goto T
U:
	w = l
	x = v
	goto h
a:
	goto b
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto W
D:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cw != cx {
		goto F
	}
	goto a
G:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC + 16
	y = z
	goto g
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aG != ch {
		goto X
	}
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aF != ci {
		goto Z
	}
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if aE != cj {
		goto ab
	}
ac:
	m.G0 = d + 160
	m.StepsLeft = c
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
O:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605084
	base.Wasm_trap_unreachable()
	for {
	}
r:
	az = bR
	bT = bS
	H = 1073741824
	goto L
q:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ad = cM + (cN + cO)
	if ad != 0 {
		goto ad
	}
	bP = 0
ae:
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(bQ)
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bQ)
	goto i
J:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == cI {
		goto q
	}
	aN = 0
	if aI != 0 {
		bR = aN
		bS = D
		goto r
	}
	aP = aN
	aQ = D
	aR = D
	goto K
ad:
	ae = ad << 2
	F = ae + 12
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if uint32(cP) < uint32(F) {
		goto af
	}
	G = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if G == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ag = (0-af)&7 + af
	ah = ag + F
	cR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(cR) < uint32(ah))|base.B2i32(uint32(ah) < uint32(af)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	if ag != 0 {
		k = ag
		goto t
	}
s:
	m.StepsLeft = c - 1
	cS = Fn2611(m, aH, F)
	a = m.M
	c = m.StepsLeft
	ai = cS
ag:
	if ai != 0 {
		k = ai
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(cT)
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	n = k + 12
	if ae != 0 {
		goto ah
	}
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aS == 0 {
		o = n
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aT = aS << 2
	ak = aT - 4
	aU = 28
	if ak&aU != aU {
		goto aj
	}
	a0 = aj
	an = n
ak:
	if uint32(ak) < 28 {
		o = an
		goto u
	}
	e = a0
	f = an
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	a1 = 4
	cW = *(*int32)(unsafe.Add(a, uint32(e+a1)))
	*(*int32)(unsafe.Add(a, uint32(f+a1))) = cW
	a2 = 8
	cX = *(*int32)(unsafe.Add(a, uint32(e+a2)))
	*(*int32)(unsafe.Add(a, uint32(f+a2))) = cX
	a3 = 12
	cY = *(*int32)(unsafe.Add(a, uint32(e+a3)))
	*(*int32)(unsafe.Add(a, uint32(f+a3))) = cY
	a4 = 16
	cZ = *(*int32)(unsafe.Add(a, uint32(e+a4)))
	*(*int32)(unsafe.Add(a, uint32(f+a4))) = cZ
	a5 = 20
	c0 = *(*int32)(unsafe.Add(a, uint32(e+a5)))
	*(*int32)(unsafe.Add(a, uint32(f+a5))) = c0
	a6 = 24
	c1 = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	*(*int32)(unsafe.Add(a, uint32(f+a6))) = c1
	a7 = 28
	c2 = *(*int32)(unsafe.Add(a, uint32(e+a7)))
	*(*int32)(unsafe.Add(a, uint32(f+a7))) = c2
	a8 = 32
	a9 = f + a8
	ba = e + a8
	if ba != aT+aj {
		e = ba
		f = a9
		goto al
	}
	o = a9
u:
	bb = int32(uint32(o-n) >> 2)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bc != 0 {
		goto am
	}
	au = o
	bv = bb
an:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bw == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bx = bw << 2
	aw = bx - 4
	by = 28
	if aw&by == by {
		goto ao
	}
	ax = av
	bz = 0 - (int32(uint32(aw)>>2)+1)&7
	ay = au
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dc
	bA = 4
	bB = ay + bA
	bC = ax + bA
	bD = bz + 1
	if bD != 0 {
		ax = bC
		bz = bD
		ay = bB
		goto ap
	}
	bE = bC
	bF = bB
aq:
	if uint32(aw) < 28 {
		goto v
	}
	i = bE
	j = bF
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	bG = 4
	de = *(*int32)(unsafe.Add(a, uint32(i+bG)))
	*(*int32)(unsafe.Add(a, uint32(j+bG))) = de
	bH = 8
	df = *(*int32)(unsafe.Add(a, uint32(i+bH)))
	*(*int32)(unsafe.Add(a, uint32(j+bH))) = df
	bI = 12
	dg = *(*int32)(unsafe.Add(a, uint32(i+bI)))
	*(*int32)(unsafe.Add(a, uint32(j+bI))) = dg
	bJ = 16
	dh = *(*int32)(unsafe.Add(a, uint32(i+bJ)))
	*(*int32)(unsafe.Add(a, uint32(j+bJ))) = dh
	bK = 20
	di = *(*int32)(unsafe.Add(a, uint32(i+bK)))
	*(*int32)(unsafe.Add(a, uint32(j+bK))) = di
	bL = 24
	dj = *(*int32)(unsafe.Add(a, uint32(i+bL)))
	*(*int32)(unsafe.Add(a, uint32(j+bL))) = dj
	bM = 28
	dk = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	*(*int32)(unsafe.Add(a, uint32(j+bM))) = dk
	bN = 32
	bO = i + bN
	if bO != av+bx {
		i = bO
		j = j + bN
		goto ar
	}
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	bP = k
	goto ae
af:
	m.StepsLeft = c - 1
	cQ = Fn2612(m, aH, F)
	a = m.M
	c = m.StepsLeft
	ai = cQ
	goto ag
ah:
	base.MemoryFill(m, n, int32(0), ae)
	goto ai
aj:
	al = aj
	aV = 0 - (int32(uint32(ak)>>2)+1)&7
	am = n
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	aW = 4
	aX = am + aW
	aY = al + aW
	aZ = aV + 1
	if aZ != 0 {
		al = aY
		aV = aZ
		am = aX
		goto as
	}
	a0 = aY
	an = aX
	goto ak
am:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bd = bc << 2
	ap = bd - 4
	be = 28
	if ap&be == be {
		goto at
	}
	aq = ao
	bf = 0 - (int32(uint32(ap)>>2)+1)&7
	ar = o
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	bg = 4
	bh = ar + bg
	bi = aq + bg
	bj = bf + 1
	if bj != 0 {
		aq = bi
		bf = bj
		ar = bh
		goto au
	}
	bk = bi
	as = bh
av:
	if 28 <= uint32(ap) {
		goto aw
	}
	at = as
ax:
	au = at
	bv = int32(uint32(at-n) >> 2)
	goto an
at:
	bk = ao
	as = o
	goto av
aw:
	g = bk
	h = as
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	bl = 4
	c5 = *(*int32)(unsafe.Add(a, uint32(g+bl)))
	*(*int32)(unsafe.Add(a, uint32(h+bl))) = c5
	bm = 8
	c6 = *(*int32)(unsafe.Add(a, uint32(g+bm)))
	*(*int32)(unsafe.Add(a, uint32(h+bm))) = c6
	bn = 12
	c7 = *(*int32)(unsafe.Add(a, uint32(g+bn)))
	*(*int32)(unsafe.Add(a, uint32(h+bn))) = c7
	bo = 16
	c8 = *(*int32)(unsafe.Add(a, uint32(g+bo)))
	*(*int32)(unsafe.Add(a, uint32(h+bo))) = c8
	bp = 20
	c9 = *(*int32)(unsafe.Add(a, uint32(g+bp)))
	*(*int32)(unsafe.Add(a, uint32(h+bp))) = c9
	bq = 24
	da = *(*int32)(unsafe.Add(a, uint32(g+bq)))
	*(*int32)(unsafe.Add(a, uint32(h+bq))) = da
	br = 28
	db = *(*int32)(unsafe.Add(a, uint32(g+br)))
	*(*int32)(unsafe.Add(a, uint32(h+br))) = db
	bs = 32
	bt = h + bs
	bu = g + bs
	if bu != ao+bd {
		g = bu
		h = bt
		goto ay
	}
	at = bt
	goto ax
ao:
	bE = av
	bF = au
	goto aq
R:
	if C != 0 {
		goto az
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eh == 0 {
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	cb = 0
	aC = ei
aA:
	if aC != 0 {
		goto aB
	}
	cc = cb
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cd == ek {
		goto aD
	}
	ce = cd
aE:
	en = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(en+ce<<2))) = ej | H
	eo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eo + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cg == cf {
		goto aF
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eq == 0 {
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+4))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = er + 16
	W = es + 4
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if uint32(et) <= uint32(V) {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(eu) < 2 {
		V = V + 16
		W = W + 4
		goto aG
	}
w:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if ev != 0 {
		goto d
	}
	X = cg
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if X&1 != 0 {
		goto aH
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ey == 0 {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ez == eA {
		goto d
	}
aI:
	m.StepsLeft = c - 1
	eB = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if eB != 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if Y == 1 {
		goto aJ
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eD == 0 {
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = eE + 16
	aa = eF + 4
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if uint32(eG) <= uint32(Z) {
		X = Y
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(eH) <= 1 {
		Z = Z + 16
		aa = aa + 4
		goto aK
	}
	X = Y
	goto l
Q:
	if C != 0 {
		goto aL
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dP == 0 {
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = 0
	aB = dQ
aM:
	if aB != 0 {
		goto aN
	}
	b6 = b5
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if b7 == dS {
		goto aP
	}
	b8 = b7
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(dV+b8<<2))) = dR | H
	dW = *(*int32)(unsafe.Add(a, uint32(d)+88))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dW + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ca == b9 {
		goto aR
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dY == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = dZ + 16
	Q = d0 + 4
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if uint32(d1) <= uint32(P) {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(d2) < 2 {
		P = P + 16
		Q = Q + 4
		goto aS
	}
x:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if d3 != 0 {
		goto e
	}
	R = ca
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R&1 != 0 {
		goto aT
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if d6 == 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d7 == d8 {
		goto e
	}
aU:
	m.StepsLeft = c - 1
	d9 = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if d9 != 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if S == 1 {
		goto aV
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eb == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = ec + 16
	U = ed + 4
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if uint32(ee) <= uint32(T) {
		R = S
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(ef) <= 1 {
		T = T + 16
		U = U + 4
		goto aW
	}
	R = S
	goto n
P:
	if C == 0 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = bV
	bY = bV
	aA = 0
aY:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+12)))
	if aA != 0 {
		goto aZ
	}
	bZ = bY
a0:
	dp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if b0 == dq {
		goto a1
	}
	b1 = b0
a2:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if do == 10 {
		goto a3
	}
	b2 = 0
a4:
	*(*int32)(unsafe.Add(a, uint32(dt+b1<<2))) = dp | b2 | H
	du = *(*int32)(unsafe.Add(a, uint32(d)+128))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = du + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if b4 == b3 {
		goto a5
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dw == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = dx + 16
	J = dy + 4
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if uint32(dz) <= uint32(I) {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(dA) < 2 {
		I = I + 16
		J = J + 4
		goto a6
	}
y:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if dB != 0 {
		goto f
	}
	K = b4
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if K&1 != 0 {
		goto a7
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dE == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dF == dG {
		goto f
	}
a8:
	m.StepsLeft = c - 1
	dH = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if dH != 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if L == 1 {
		goto a9
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dJ == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = dK + 16
	O = dL + 4
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if uint32(dM) <= uint32(N) {
		K = L
		goto p
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(dN) <= 1 {
		N = N + 16
		O = O + 4
		goto ba
	}
	K = L
	goto p
M:
	bU = az
	goto N
bb:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = bW
	bY = 0
	aA = bW
	goto aY
aX:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dn != 0 {
		goto bb
	}
	goto c
aZ:
	bZ = aA
	goto a0
a1:
	m.StepsLeft = c - 1
	dr = Fn2730(m, d+120, 1)
	a = m.M
	c = m.StepsLeft
	if dr == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+128))
	b1 = ds
	goto a2
a3:
	b2 = -2147483648
	goto a4
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv + 16
	goto y
f:
	goto b
a7:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dC != dD {
		goto a8
	}
	goto f
a9:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI + 16
	K = L
	goto p
aL:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = dO
	aB = 0
	goto aM
aN:
	b6 = aB
	goto aO
aP:
	m.StepsLeft = c - 1
	dT = Fn2730(m, d+80, 1)
	a = m.M
	c = m.StepsLeft
	if dT == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	b8 = dU
	goto aQ
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX + 16
	goto x
e:
	goto b
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d4 != d5 {
		goto aU
	}
	goto e
aV:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ea + 16
	R = S
	goto n
az:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = eg
	aC = 0
	goto aA
aB:
	cc = aC
	goto aC
aD:
	m.StepsLeft = c - 1
	el = Fn2730(m, d+40, 1)
	a = m.M
	c = m.StepsLeft
	if el == 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ce = em
	goto aE
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ep + 16
	goto w
d:
	goto b
aH:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ew != ex {
		goto aI
	}
	goto d
aJ:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC + 16
	X = Y
	goto l
X:
	m.StepsLeft = c - 1
	Fn1062(m, ch)
	a = m.M
	c = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn1062(m, ci)
	a = m.M
	c = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn1062(m, cj)
	a = m.M
	c = m.StepsLeft
	goto ac
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, bY, bZ, c, s, b0, aB, t, aC, aD, aE, b1, aF, b2, b3, h int32
	var aG, T, aH, i, j, aI, aJ, aK, aL, aM, u, aN, v, aO, d, U int32
	var aP, aQ, aR, w, aS, aT, V, b4, aU, aV, aW, aX, W, X, Y, aY int32
	var aZ, b5, o, Z, aa, a0, x, a1, a2, ab, b6, a3, y, z, b7, a4 int32
	var b8, b9, ca, cb, a5, a6, a7, A, a8, a9, B, ba, bb, bc, ac, bd int32
	var be, bf, ad, bg, bh, ae, bi, cc, cd, bj, bk, ce, cf, af, bl, bm int32
	var bn, cg, bo, bp, bq, C, br, bs, D, bt, bu, bv, ag, bw, bx, by int32
	var ah, bz, bA, ai, bB, k, l, n, ch, aj, bC, e, bD, ak, al, bE int32
	var f, ci, cj, E, am, an, ao, ck, cl, p, bF, bG, q, F, cm, cn int32
	var g, co, cp, cq, cr, G, r, ap, bH, aq, ar, bI, as, H, I, bJ int32
	var bK, bL, at, bM, bN, J, K, bO, bP, bQ, L, cs, bR, au, bS, ct int32
	var N, cu, cv, bT, O, cw, av, cx, cy, cz, bU, bV, aw, cA, ax, bW int32
	var cB, P, cC, cD, cE int32
	var bX, cF, cG, cH, ay, az, cI, cJ, Q, R, cK, S, cL, cM, cN, cO int64
	aA = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = m.G0
	c = bZ - 48
	m.G0 = c
	s = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if b0 != s {
		ak = s
		goto g
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 27
	t = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if t == aB {
		goto h
	}
	if uint32(t) <= 536870912 {
		goto q
	}
r:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+73)) = uint8(b3)
	e = 0
a:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bD == 0 {
		ak = e
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	ak = e
g:
	m.G0 = c + 48
	if ak == 0 {
		ax = aA
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	bE = al + 8
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if uint32(ci) < uint32(f) {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if E == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+4))
	an = (0-am)&7 + am
	ao = an + f
	ck = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(ck) < uint32(ao))|base.B2i32(uint32(ao) < uint32(am)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ao
	if an != 0 {
		p = an
		goto k
	}
j:
	m.StepsLeft = b - 1
	cl = Fn2611(m, bE, f)
	a = m.M
	b = m.StepsLeft
	p = cl
k:
	if p == 0 {
		goto l
	}
	if f != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	F = *(*int32)(unsafe.Add(a, uint32(q)+228))
	if 268435456 <= uint32(F) {
		goto v
	}
	g = q + 224
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+78)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+77)))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+232))
	if cr == F {
		goto w
	}
	bR = F
x:
	au = bR + 1
	*(*int32)(unsafe.Add(a, uint32(q)+228)) = au
	if au == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = 4
	O = cv + au<<(uint(bT)%32)
	*(*int32)(unsafe.Add(a, uint32(O-bT))) = co
	cw = cp<<3 | cq
	*(*uint8)(unsafe.Add(a, uint32(O-8))) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(O-12))) = p
	*(*int32)(unsafe.Add(a, uint32(O-16))) = f
	av = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if cx == av {
		goto z
	}
	bU = av
A:
	bV = 1
	aw = bU + bV
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = aw
	if aw == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(cA+aw<<2-4))) = F | 1073741824
	ax = bV
i:
	m.StepsLeft = b
	return ax
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		e = s
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != 0 {
		goto C
	}
	T = 1
D:
	aH = 1
	i = 0
	j = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(h) {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aC = 1
	aD = 2
	aE = 3
	b1 = base.I32_div_u_s(t<<(uint(aD)%32)|aD, aE)
	if uint32(t) < uint32(aE) {
		goto G
	}
	aF = aC << (uint(0-base.I32_clz(b1-aC)) % 32)
H:
	m.StepsLeft = b - 1
	b2 = Fn1135(m, c+8, aF)
	a = m.M
	b = m.StepsLeft
	if b2 != 2 {
		goto h
	}
	goto r
G:
	aF = 4
	goto H
C:
	T = aG
	goto D
I:
	e = aj
	goto a
d:
	if aK < 0 {
		goto b
	}
	aN = -2
	v = aK & 2147483647
	aO = v * -1640531527
	if uint32(aO) <= 1 {
		goto J
	}
	d = aO & aN
K:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U != 0 {
		goto L
	}
	if d == 0 {
		goto b
	}
M:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	cb = Fn1135(m, c+8, int32(1)<<(uint(32-ca)%32))
	a = m.M
	b = m.StepsLeft
	if cb == 2 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a6 = 32 - a5
	a7 = int32(1) << (uint(a6) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = int32(uint32(d) >> (uint(a5) % 32))
	a9 = 2
	B = A + a8<<(uint(a9)%32)
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ba) < uint32(a9) {
		goto N
	}
	bc = -1
	ac = 1
	bd = a8
	be = B
	bf = ba
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf | ad
	bg = (ac + bd) & int32(int64(bc<<(uint(a6)%32))^int64(bc))
	bh = bg << 2
	ae = A + bh
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ad) < uint32(bi) {
		ac = ac + ad
		bd = bg
		be = ae
		bf = bi
		goto O
	}
	k = A + a7<<2 + bh
	l = ae
	n = d
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch + 1
b:
	aj = 1
	bC = u + aj
	if uint32(bC) <= uint32(h) {
		aH = bC
		i = u
		j = aj
		goto E
	}
	goto I
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	if 6 < uint32(aI) {
		e = j
		goto a
	}
	aJ = i + 5
	if uint32(h) < uint32(aJ) {
		e = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aH+T)))
	switch aI - 1 {
	case 0:
	case 1:
		goto P
	default:
		u = aJ
		goto d
	}
	aM = i + 13
	if uint32(aM) <= uint32(h) {
		u = aM
		goto d
	}
	e = j
	goto a
P:
	aL = i + 9
	if uint32(h) < uint32(aL) {
		e = j
		goto a
	}
	u = aL
	goto d
J:
	d = aN
	goto K
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if cc == 1 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	af = 32 - cf
	if uint32(bk+ce) < uint32(int32(uint32(int32(3)<<(uint(af)%32))>>2)) {
		k = z
		l = y
		n = d
		goto c
	}
	bl = 2
	bm = int32(1) << (uint(af) % 32)
	if uint32(bk) < uint32(int32(uint32(bm)>>(uint(bl)%32))) {
		goto S
	}
	bn = bm
T:
	m.StepsLeft = b - 1
	cg = Fn1135(m, c+8, bn)
	a = m.M
	b = m.StepsLeft
	if cg == 2 {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bp = 32 - bo
	bq = int32(1) << (uint(bp) % 32)
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = int32(uint32(d) >> (uint(bo) % 32))
	bs = 2
	D = C + br<<(uint(bs)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bt) < uint32(bs) {
		goto U
	}
	bv = -1
	ag = 1
	bw = br
	bx = D
	by = bt
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by | ah
	bz = (ag + bw) & int32(int64(bv<<(uint(bp)%32))^int64(bv))
	bA = bz << 2
	ai = C + bA
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(ah) < uint32(bB) {
		ag = ag + ah
		bw = bz
		bx = ai
		by = bB
		goto V
	}
	k = C + bq<<2 + bA
	l = ai
	n = d
	goto c
e:
	y = base.I32_wrap_i64(int64(uint64(S) >> 32))
	z = base.I32_wrap_i64(S)
	if z == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(b7) < 2 {
		goto m
	}
	a4 = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+78)))
	b9 = b8 | a4
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(b9)
	e = a4
	goto a
L:
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aP = base.I32_wrap_i64(bX) & 255
	aQ = int32(uint32(d) >> (uint(aP) % 32))
	aR = 2
	w = U + aQ<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	aS = 32 - aP
	aT = w + int32(1)<<(uint(aS)%32)<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if V == 0 {
		goto W
	}
	if V&-2 != d {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b4 != v {
		goto n
	}
	cG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	S = cG
	goto e
W:
	cF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	S = cF
	goto e
n:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aU)
	aV = -1
	cH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aW = aQ
	aX = w
	W = V
	X = j
	Y = U
	aY = aU
	ay = bX
	az = cH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c + 32
	if aY != 0 {
		o = Y
		Z = aZ
		Q = ay
		R = az
		aa = 1
		goto o
	}
	if W == 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = W | 1
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = b5
	Z = c + 40
	Q = cJ
	R = az
	aa = 0
o:
	a0 = (aW + X) & int32(int64(aV<<(uint(aS)%32))^int64(aV))
	x = o + a0<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	if o != 0 {
		goto Z
	}
	a1 = 0
aa:
	a2 = x + a1<<2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a2
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab != 0 {
		goto ab
	}
	a3 = Z
ac:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	cK = *(*int64)(unsafe.Add(a, uint32(a3)))
	S = cK
	goto e
Y:
	cI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	o = Y
	Z = aZ
	Q = ay
	R = cI
	aa = 1
	goto o
Z:
	a1 = int32(1) << (uint(32-base.I32_wrap_i64(Q)&255) % 32)
	goto aa
p:
	aW = a0
	aX = x
	W = ab
	X = X + 1
	Y = o
	aY = aa
	ay = Q
	az = R
	goto X
ab:
	if ab&-2 != d {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if v != b6 {
		goto p
	}
	a3 = c + 40
	goto ac
m:
	if d == 0 {
		goto b
	}
	if z != 0 {
		goto Q
	}
	goto M
N:
	if A != 0 {
		goto ad
	}
	bb = 0
ae:
	k = B + bb<<2
	l = B
	n = d
	goto c
ad:
	bb = a7
	goto ae
R:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cd - bj
	k = z
	l = y
	n = d | bj
	goto c
S:
	bn = bl << (uint(af) % 32)
	goto T
U:
	if C != 0 {
		goto af
	}
	bu = 0
ag:
	k = D + bu<<2
	l = D
	n = d
	goto c
af:
	bu = bq
	goto ag
l:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(cD)+73)) = uint8(cE)
	m.StepsLeft = b
	return 0
B:
	bW = 0
	cB = m.G0
	P = cB - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	m.StepsLeft = b - 1
	cC = Fn10873(m, 8584077, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cC
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	cj = Fn2612(m, bE, f)
	a = m.M
	b = m.StepsLeft
	p = cj
	goto k
t:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bF != 0 {
		goto ah
	}
	bG = 1
ai:
	base.MemoryCopy(m, p, bG, f)
	goto u
ah:
	bG = bF
	goto ai
v:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+74)) = uint8(cn)
	m.StepsLeft = b
	return 0
w:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 16 {
		goto aj
	}
	bL = 0
	m.StepsLeft = b - 1
	at = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if at == bL {
		L = bL
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bM != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	bQ = at
am:
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	L = 1
f:
	if L == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)+228))
	bR = cs
	goto x
aj:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r == 0 {
		goto an
	}
	if 67108863 < uint32(r) {
		L = 0
		goto f
	}
	ap = 1
	bH = r << 5
	aq = r
	ar = r<<(uint(ap)%32) | base.B2i32(15 < uint32(ap<<(uint(0-base.I32_clz(bH-ap))%32)-bH))
ao:
	bI = 0
	m.StepsLeft = b - 1
	as = Fn1061(m, ar<<4)
	a = m.M
	b = m.StepsLeft
	if as == bI {
		L = bI
		goto f
	}
	if aq != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ar
	bQ = as
	goto am
an:
	aq = 0
	ar = 1
	goto ao
ap:
	H = G
	I = as
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cM
	bJ = 16
	bK = H + bJ
	if uint32(bK) < uint32(G+aq<<4) {
		H = bK
		I = I + bJ
		goto ar
	}
	goto aq
ak:
	bN = 16
	J = bN
	K = at
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(K))) = cO
	bO = 16
	bP = J + bO
	if uint32(bP) < uint32(bM<<4+bN) {
		J = bP
		K = K + bO
		goto as
	}
	goto al
y:
	bS = 0
	ct = m.G0
	N = ct - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	m.StepsLeft = b - 1
	cu = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	cy = Fn1084(m, l0+312, 1)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		ax = aA
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bU = cz
	goto A
}
func Fn3124(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bI, dU, C, dV, dW, dX, dY, e, dZ, d0, ay, bJ, d1, d2, d3, d4 int32
	var d5, bK, d6, d7, d8, az, d9, v, aA, bL, ea, eb, ec, ed, ee, bM int32
	var ef, eg, eh, aB, ei, h, T, bN, bO, aC, U, bP, V, bQ, ej, ek int32
	var el, em, en, eo, bR, ep, eq, bS, er, es, W, X, bT, bU, et, Y int32
	var bV, bW, aD, Z, bX, bY, eu, ev, bZ, u, j, ew, f, b0, aE, ex int32
	var ey, aF, b1, ez, eA, eB, eC, eD, eE, b2, aa, eF, eG, b3, eH, eI int32
	var aG, eJ, O, b4, k, eK, ab, b5, eL, eM, eN, eO, eP, b6, eQ, eR int32
	var eS, eT, b7, eU, eV, b8, eW, eX, aH, eY, aI, aJ, i, eZ, e0, ac int32
	var b9, e1, e2, e3, e4, e5, ca, e6, e7, e8, e9, cb, fa, fb, cc, fc int32
	var fd, aK, fe, aL, ff, aM, l, fg, ad, cd, fh, fi, fj, fk, fl, ce int32
	var fm, fn, fo, fp, cf, fq, fr, cg, fs, ft, aN, fu, aO, P, n, fv int32
	var ae, ch, fw, fx, fy, fz, fA, ci, fB, fC, fD, fE, cj, fF, fG, ck int32
	var fH, fI, aP, fJ, aQ, A, G, fK, r, fL, fM, aR, aS, aT, fN, cl int32
	var aU, cm, aV, cn, fO, co, fP, cp, aW, cq, fQ, aX, aY, aZ, fR, cr int32
	var a0, cs, a1, ct, fS, cu, fT, cv, a2, cw, fU, cx, fV, o, fW, af int32
	var cy, fX, fY, fZ, f0, f1, cz, f2, f3, f4, f5, cA, f6, f7, cB, f8 int32
	var f9, a3, ga, a4, p, gb, ag, cC, gc, gd, ge, gf, gg, cD, gh, gi int32
	var gj, gk, cE, gl, gm, cF, gn, gp, a5, gq, a6, a7, B, H, gr, s int32
	var gs, gt, a8, a9, ba, gu, cG, bb, cH, bc, cI, gv, cJ, gw, cK, bd int32
	var cL, gx, be, bf, bg, gy, cM, bh, cN, bi, cO, gz, cP, gA, cQ, bj int32
	var cR, gB, cS, gC, gD, gE, gF, gG, gH, gI, gJ, bk, cT, gK, gL, gM int32
	var gN, gO, cU, gP, gQ, gR, bl, gS, w, bm, cV, gT, gU, gV, gW, gX int32
	var cW, gY, gZ, g0, bn, g1, g2, g3, g, ah, cX, cY, bo, ai, cZ, aj int32
	var c0, g4, g5, g6, g7, g8, g9, c1, ha, hb, c2, hc, hd, ak, al, c3 int32
	var c4, he, am, c5, c6, bp, an, c7, c8, hf, d, I, hg, t, D, Q int32
	var bq, J, hh, hi, R, br, c9, bs, bt, da, db, dc, dd, hj, de, df int32
	var dg, dh, bu, bv, bw, di, hk, dj, dk, dl, ao, dm, hl, dn, do, dp int32
	var dq, dr, bx, ds, hm, dt, hn, du, ho, hp, by, hq, bz, dv, hr, hs int32
	var dw, ht, hu, hv, dx, hw, hx, dy, hy, bA, dz, hz, hA, hB, hC, hD int32
	var dA, hE, hF, hG, bB, bC, hH, E, hI, bD, x, hJ, hK, hL, hM, ap int32
	var dB, K, dC, hN, hO, dD, aq, hP, hQ, hR, hS, hT, hU, hV, S, y int32
	var hW, hX, hY, hZ, ar, dE, L, dF, h0, h1, dG, as, h2, h3, h4, h5 int32
	var h6, h7, h8, dH, at, h9, ia, ib, ic, id, ie, dI, ig, F, dJ, ih int32
	var ii, ij, ik, il, im, bE, in, au, dK, io, dL, ip, q, iq, av, dM int32
	var ir, is, it, iu, iv, dN, iw, ix, iy, iz, dO, iA, iB, dP, iC, iD int32
	var bF, iE, bG, iF, bH, z, iG, iH, iI, iJ, aw, dQ, N, dR, iK, iL int32
	var dS, ax, iM, iN, iO, iP, iQ, iR, c int32
	var iS, iT, iU, iV, iW, iX, dT int64
	_, _, _, _, _, _, _ = eQ, e6, fm, fB, f2, gh, iw
	bI = 0
	dU = m.G0
	C = dU - 16
	m.G0 = C
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if dV == bI {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	m.StepsLeft = b - 1
	dY = Fn2985(m, dW, dX)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		goto k
	}
	c = bI
a:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+5)))
	if d0&192 != 0 {
		goto H
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+433)))
	if gJ != 1 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = bk + 1
	if cT < 0 {
		goto I
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bk == gM {
		goto J
	}
	cU = cT
K:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cU
	gP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(gP+bk))) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(e)+184))
	bl = gR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = bl
	gS = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(gS) < uint32(bl) {
		goto L
	}
M:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cV = bm + 1
	if cV < 0 {
		goto N
	}
	gV = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bm == gV {
		goto O
	}
	cW = cV
P:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cW
	gY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gZ = 164
	*(*uint8)(unsafe.Add(a, uint32(gY+bm))) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+184))
	bn = g0 - 1
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = bn
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(bn) <= uint32(g1) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = bn
e:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+6)))
	if g3&8 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+456))
	if ah != -1 {
		goto Q
	}
	d = g
R:
	I = 0
	hg = m.G0
	t = hg - 48
	m.G0 = t
	D = t + 16
	Q = *(*int32)(unsafe.Add(a, uint32(d)+420))
	bq = 536871021
	J = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+392)))
	if hh != 0 {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	if dl == 0 {
		goto b
	}
	ao = J + 8
	dm = dl << 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if hl == bq {
		dr = ao
		bx = I
		goto m
	}
	dn = 16
	do = dm - dn
	if do != 0 {
		ao = ao + dn
		dm = do
		goto T
	}
b:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	du = 0
	if base.B2i32(hn == du)|0 == du {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
n:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if hp != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn3088(m, t+8, Q, d, 536871021)
	a = m.M
	b = m.StepsLeft
	iX = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dT = iX
W:
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = dT
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = 536871021
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	m.StepsLeft = b - 1
	hq = Fn3141(m, t+16)
	a = m.M
	b = m.StepsLeft
	if hq == by {
		E = I
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = bz + 1
	if dv < 0 {
		goto X
	}
	dw = d + 12
	ht = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bz == ht {
		goto Y
	}
	dx = dv
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dx
	hw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hx = 166
	*(*uint8)(unsafe.Add(a, uint32(hw+bz))) = uint8(hx)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+184))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(hy) < uint32(dy) {
		goto aa
	}
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dz = bA + 1
	if dz < 0 {
		goto ac
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bA == hB {
		goto ad
	}
	dA = dz
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dA
	hE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hF = 164
	*(*uint8)(unsafe.Add(a, uint32(hE+bA))) = uint8(hF)
	hG = *(*int32)(unsafe.Add(a, uint32(d)+184))
	bB = 1
	bC = hG - bB
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bC
	hH = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bC) <= uint32(hH) {
		E = bB
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = bC
	E = bB
c:
	m.G0 = t + 48
	if E != 0 {
		goto l
	}
	c = 0
	goto a
H:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = ay + 1
	if bJ < 0 {
		goto af
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ay == d3 {
		goto ag
	}
	bK = bJ
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bK
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d6+ay))) = uint8(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	az = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = az
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(d9) < uint32(az) {
		goto ai
	}
aj:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bL = aA + 1
	if bL < 0 {
		goto ak
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aA == ec {
		goto al
	}
	bM = bL
am:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bM
	ef = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eg = 164
	*(*uint8)(unsafe.Add(a, uint32(ef+aA))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(v)+184))
	aB = eh - 1
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = aB
	ei = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(ei) < uint32(aB) {
		goto an
	}
ao:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+460))
	if T == -1 {
		goto o
	}
	bN = -1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bN
	bO = C + 8
	aC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if U == bN {
		goto p
	}
	bP = U + 5
	if bP < U {
		goto ap
	}
	if aC != bP {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = U
	W = 1
g:
	if W == 0 {
		goto aq
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bT = X - T
	bU = 0
	if base.B2i32(bT < X)^base.B2i32(bU < T) == bU {
		goto ar
	}
as:
	goto d
af:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d1)+74)) = uint8(d2)
	c = 0
	goto a
ag:
	m.StepsLeft = b - 1
	d4 = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		bK = d5 + 1
		goto ah
	}
	c = 0
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = az
	goto aj
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(ea)+74)) = uint8(eb)
	c = 0
	goto a
al:
	m.StepsLeft = b - 1
	ed = Fn11124(m, v+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		ee = *(*int32)(unsafe.Add(a, uint32(v)+20))
		bM = ee + 1
		goto am
	}
	c = 0
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = aB
	goto ao
o:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bZ = ev & 49152
	if bZ != 16384 {
		goto at
	}
	P = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	fv = 163
	ae = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ch = ae + 1
	if ch < P {
		goto au
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ae == fy {
		goto av
	}
	ci = ch
aw:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ci
	fB = 25498264
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if fC&1 != 0 {
		goto ax
	}
ay:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*uint8)(unsafe.Add(a, uint32(fE+ae))) = uint8(fv)
	cj = int32(*(*int8)(unsafe.Add(a, _consts[8])))
	if 0 <= cj {
		ck = cj
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(fF+ae)+1)))
	ck = fG + 2
az:
	fH = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	fI = *(*int32)(unsafe.Add(a, uint32(n)+184))
	aP = fH + (fI - ck)
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = aP
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(fJ) < uint32(aP) {
		goto aA
	}
aB:
	aQ = 1
q:
	if aQ == 0 {
		c = P
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(A)+420))
	fK = m.G0
	r = fK - 32
	m.G0 = r
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM&16390 == 16386 {
		goto aC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+320))
	if uint32(aX) < uint32(aY) {
		goto aD
	}
	cw = aX
aE:
	m.StepsLeft = b - 1
	Fn10874(m, cw, aY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = aC
	V = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bQ = V + 5
	if bQ < 0 {
		goto aF
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)+300))
	em = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(em-V) <= 4 {
		goto aG
	}
	bR = bQ
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bR
	ep = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eq = 151
	*(*uint8)(unsafe.Add(a, uint32(ep+V))) = uint8(eq)
	bS = *(*int32)(unsafe.Add(a, uint32(h)+184))
	er = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(er) < uint32(bS) {
		goto aI
	}
aJ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(es+V)+1)) = el
	W = 1
	goto g
aF:
	ej = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(ej)+74)) = uint8(ek)
	W = 0
	goto g
aG:
	m.StepsLeft = b - 1
	en = Fn2959(m, h+12, 5)
	a = m.M
	b = m.StepsLeft
	if en != 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(h)+20))
		bR = eo + 5
		goto aH
	}
	W = 0
	goto g
aI:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = bS
	goto aJ
aq:
	c = 0
	goto a
ar:
	et = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Y = T
	bV = bT
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = Y + (et + 1)
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	if aD == 0 {
		goto o
	}
	Z = Y + aD
	if base.B2i32(aD < 0) != base.B2i32(Z < Y) {
		goto d
	}
	bX = X - Z
	bY = 0
	if base.B2i32(bX < X)^base.B2i32(bY < Z) == bY {
		Y = Z
		bV = bX
		goto aK
	}
	goto as
h:
	a7 = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(B)+420))
	gr = m.G0
	s = gr - 32
	m.G0 = s
	gs = *(*int32)(unsafe.Add(a, uint32(B)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if gt&16390 == 16386 {
		goto aL
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(B)+320))
	if uint32(be) < uint32(bf) {
		goto aM
	}
	cR = be
aN:
	m.StepsLeft = b - 1
	Fn10874(m, cR, bf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if bZ != 32768 {
		goto h
	}
	u = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = m.G0
	f = ew - 608
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+82)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 64
	b0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b0
	base.MemoryFill(m, f+96, u, int32(512))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 2
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = 4831838307
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 536871406
	aE = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aE)
	ex = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(f)+22)) = 536871011
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	m.StepsLeft = b - 1
	ey = Fn3017(m, j, f+aE, f)
	a = m.M
	b = m.StepsLeft
	if ey == u {
		O = u
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b1 = aF + 5
	if b1 < 0 {
		goto aO
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	eC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(eC-aF) <= 4 {
		goto aP
	}
	b2 = b1
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b2
	aa = 1
	eF = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = eF + aa
	eG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b3 = eG + aF
	*(*int32)(unsafe.Add(a, uint32(b3)+1)) = eB
	eH = 59
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(j)+184))
	aG = eI + aa
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = aG
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(aG) <= uint32(eJ) {
		O = aa
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = aG
	O = aa
f:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b0 != b4 {
		goto aR
	}
aS:
	m.G0 = f + 608
	if O == 0 {
		c = u
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = 163
	ab = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b5 = ab + 1
	if b5 < 0 {
		goto aT
	}
	eN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ab == eN {
		goto aU
	}
	b6 = b5
aV:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b6
	eQ = 25498264
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if eR&1 != 0 {
		goto aW
	}
aX:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*uint8)(unsafe.Add(a, uint32(eT+ab))) = uint8(eK)
	b7 = int32(*(*int8)(unsafe.Add(a, _consts[8])))
	if 0 <= b7 {
		b8 = b7
		goto aY
	}
	eU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eU+ab)+1)))
	b8 = eV + 2
aY:
	eW = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	eX = *(*int32)(unsafe.Add(a, uint32(k)+184))
	aH = eW + (eX - b8)
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = aH
	eY = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(eY) < uint32(aH) {
		goto aZ
	}
a0:
	aI = 1
r:
	if aI == 0 {
		c = u
		goto a
	}
	aJ = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	eZ = Fn3011(m, i, 62, 536871406)
	a = m.M
	b = m.StepsLeft
	if eZ == aJ {
		aM = aJ
		goto s
	}
	e0 = 3
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b9 = ac + 1
	if b9 < 0 {
		goto a1
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac == e3 {
		goto a2
	}
	ca = b9
a3:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ca
	e6 = 25496984
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if e7&1 != 0 {
		goto a4
	}
a5:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*uint8)(unsafe.Add(a, uint32(e9+ac))) = uint8(e0)
	cb = int32(*(*int8)(unsafe.Add(a, _consts[11])))
	if 0 <= cb {
		cc = cb
		goto a6
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(fa+ac)+1)))
	cc = fb + 2
a6:
	fc = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	fd = *(*int32)(unsafe.Add(a, uint32(i)+184))
	aK = fc + (fd - cc)
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = aK
	fe = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(fe) < uint32(aK) {
		goto a7
	}
a8:
	aL = 1
t:
	if aL == 0 {
		aM = aJ
		goto s
	}
	m.StepsLeft = b - 1
	ff = Fn3011(m, i, 62, 536871011)
	a = m.M
	b = m.StepsLeft
	aM = ff
s:
	if aM == 0 {
		c = u
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	fg = 164
	ad = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cd = ad + 1
	if cd < 0 {
		goto a9
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ad == fj {
		goto ba
	}
	ce = cd
bb:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ce
	fm = 25498272
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fn&1 != 0 {
		goto bc
	}
bd:
	fp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*uint8)(unsafe.Add(a, uint32(fp+ad))) = uint8(fg)
	cf = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if 0 <= cf {
		cg = cf
		goto be
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(fq+ad)+1)))
	cg = fr + 2
be:
	fs = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	ft = *(*int32)(unsafe.Add(a, uint32(l)+184))
	aN = fs + (ft - cg)
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = aN
	fu = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(fu) < uint32(aN) {
		goto bf
	}
bg:
	aO = 1
u:
	if aO != 0 {
		goto h
	}
	c = u
	goto a
aO:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(ez)+74)) = uint8(eA)
	O = u
	goto f
aP:
	m.StepsLeft = b - 1
	eD = Fn2959(m, j+12, 5)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		O = u
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b2 = eE + 5
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	eL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(eL)+74)) = uint8(eM)
	aI = 0
	goto r
aU:
	m.StepsLeft = b - 1
	eO = Fn2959(m, k+12, 1)
	a = m.M
	b = m.StepsLeft
	if eO != 0 {
		eP = *(*int32)(unsafe.Add(a, uint32(k)+20))
		b6 = eP + 1
		goto aV
	}
	aI = 0
	goto r
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = eS + 1
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = aH
	goto a0
a1:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e1)+74)) = uint8(e2)
	aL = 0
	goto t
a2:
	m.StepsLeft = b - 1
	e4 = Fn2959(m, i+12, 1)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		e5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
		ca = e5 + 1
		goto a3
	}
	aL = 0
	goto t
a4:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+300))
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = e8 + 1
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = aK
	goto a8
a9:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(fh)+74)) = uint8(fi)
	aO = 0
	goto u
ba:
	m.StepsLeft = b - 1
	fk = Fn2959(m, l+12, 1)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		fl = *(*int32)(unsafe.Add(a, uint32(l)+20))
		ce = fl + 1
		goto bb
	}
	aO = 0
	goto u
bc:
	fo = *(*int32)(unsafe.Add(a, uint32(l)+300))
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = fo + 1
	goto bd
bf:
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = aN
	goto bg
au:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw)+74)) = uint8(fx)
	aQ = 0
	goto q
av:
	m.StepsLeft = b - 1
	fz = Fn2959(m, n+12, 1)
	a = m.M
	b = m.StepsLeft
	if fz != 0 {
		fA = *(*int32)(unsafe.Add(a, uint32(n)+20))
		ci = fA + 1
		goto aw
	}
	aQ = 0
	goto q
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+300))
	*(*int32)(unsafe.Add(a, uint32(n)+300)) = fD + 1
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = aP
	goto aB
bh:
	if fV == 0 {
		c = P
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = 144
	af = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cy = af + 1
	if cy < 0 {
		goto bi
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if af == fZ {
		goto bj
	}
	cz = cy
bk:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cz
	f2 = 25498112
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if f3&1 != 0 {
		goto bl
	}
bm:
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*uint8)(unsafe.Add(a, uint32(f5+af))) = uint8(fW)
	cA = int32(*(*int8)(unsafe.Add(a, _consts[17])))
	if 0 <= cA {
		cB = cA
		goto bn
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6+af)+1)))
	cB = f7 + 2
bn:
	f8 = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+184))
	a3 = f8 + (f9 - cB)
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = a3
	ga = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(ga) < uint32(a3) {
		goto bo
	}
bp:
	a4 = 1
v:
	if a4 == 0 {
		c = P
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	gb = 164
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cC = ag + 1
	if cC < 0 {
		goto bq
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ag == ge {
		goto br
	}
	cD = cC
bs:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cD
	gh = 25498272
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if gi&1 != 0 {
		goto bt
	}
bu:
	gk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*uint8)(unsafe.Add(a, uint32(gk+ag))) = uint8(gb)
	cE = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if 0 <= cE {
		cF = cE
		goto bv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl+ag)+1)))
	cF = gm + 2
bv:
	gn = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+184))
	a5 = gn + (gp - cF)
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = a5
	gq = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(gq) < uint32(a5) {
		goto bw
	}
bx:
	a6 = 1
w:
	if a6 == 0 {
		c = P
		goto a
	}
	goto h
by:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = b - 1
	Fn10874(m, a1, ct)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn10874(m, aV, cn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iS = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = iS
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 536871015
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	m.StepsLeft = b - 1
	fV = Fn3141(m, r)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	goto bh
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(G)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+320))
	if uint32(aR) < uint32(aS) {
		goto bC
	}
	cq = aR
bD:
	m.StepsLeft = b - 1
	Fn10874(m, cq, aS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn3104(m, r, G, 536871015, aU)
	a = m.M
	b = m.StepsLeft
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if fQ == 0 {
		goto bA
	}
	goto x
bC:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+308))
	fN = *(*int32)(unsafe.Add(a, uint32(A)+316))
	cl = aR
	aU = G
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(fN+cl<<2)))
	if -1879048192 <= cm {
		goto bG
	}
	co = aT + 396
bH:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fP == 14 {
		goto bE
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if uint32(aW) < uint32(aS) {
		cl = aW
		aU = cp
		goto bF
	}
	cq = aW
	goto bD
bG:
	aV = cm & 268435455
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+156))
	if uint32(cn) <= uint32(aV) {
		goto bB
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	co = fO + aV*20 + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3104(m, r, G, 536871015, a0)
	a = m.M
	b = m.StepsLeft
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if fU == 0 {
		goto by
	}
	goto x
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+308))
	fR = *(*int32)(unsafe.Add(a, uint32(A)+316))
	cr = aX
	a0 = G
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(fR+cr<<2)))
	if -1879048192 <= cs {
		goto bK
	}
	cu = aZ + 396
bL:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if fT == 0 {
		goto bI
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if uint32(a2) < uint32(aY) {
		cr = a2
		a0 = cv
		goto bJ
	}
	cw = a2
	goto aE
bK:
	a1 = cs & 268435455
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+156))
	if uint32(ct) <= uint32(a1) {
		goto bz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aZ)+152))
	cu = fS + a1*20 + 16
	goto bL
bi:
	fX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(fX)+74)) = uint8(fY)
	a4 = 0
	goto v
bj:
	m.StepsLeft = b - 1
	f0 = Fn2959(m, o+12, 1)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		f1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
		cz = f1 + 1
		goto bk
	}
	a4 = 0
	goto v
bl:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+300))
	*(*int32)(unsafe.Add(a, uint32(o)+300)) = f4 + 1
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = a3
	goto bp
bq:
	gc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(gc)+74)) = uint8(gd)
	a6 = 0
	goto w
br:
	m.StepsLeft = b - 1
	gf = Fn2959(m, p+12, 1)
	a = m.M
	b = m.StepsLeft
	if gf != 0 {
		gg = *(*int32)(unsafe.Add(a, uint32(p)+20))
		cD = gg + 1
		goto bs
	}
	a6 = 0
	goto w
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(p)+300))
	*(*int32)(unsafe.Add(a, uint32(p)+300)) = gj + 1
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = a5
	goto bx
bM:
	if gC == 0 {
		c = a7
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	gE = Fn2961(m, gD, 141)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		c = a7
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	if gG&49152 != 16384 {
		goto e
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if gH == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	gI = Fn2957(m, l0+232)
	a = m.M
	b = m.StepsLeft
	if gI != 0 {
		goto e
	}
	c = a7
	goto a
bN:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn10874(m, bi, cO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn10874(m, bc, cI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iT = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = iT
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 536871015
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	m.StepsLeft = b - 1
	gC = Fn3141(m, s)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + 32
	goto bM
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+320))
	if uint32(a8) < uint32(a9) {
		goto bR
	}
	cL = a8
bS:
	m.StepsLeft = b - 1
	Fn10874(m, cL, a9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn3104(m, s, H, 536871015, bb)
	a = m.M
	b = m.StepsLeft
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if gx == 0 {
		goto bP
	}
	goto y
bR:
	ba = *(*int32)(unsafe.Add(a, uint32(B)+308))
	gu = *(*int32)(unsafe.Add(a, uint32(B)+316))
	cG = a8
	bb = H
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(gu+cG<<2)))
	if -1879048192 <= cH {
		goto bV
	}
	cJ = ba + 396
bW:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if gw == 14 {
		goto bT
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if uint32(bd) < uint32(a9) {
		cG = bd
		bb = cK
		goto bU
	}
	cL = bd
	goto bS
bV:
	bc = cH & 268435455
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+156))
	if uint32(cI) <= uint32(bc) {
		goto bQ
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ba)+152))
	cJ = gv + bc*20 + 16
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn3104(m, s, H, 536871015, bh)
	a = m.M
	b = m.StepsLeft
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if gB == 0 {
		goto bN
	}
	goto y
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+308))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+316))
	cM = be
	bh = H
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(gy+cM<<2)))
	if -1879048192 <= cN {
		goto bZ
	}
	cP = bg + 396
b0:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if gA == 0 {
		goto bX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if uint32(bj) < uint32(bf) {
		cM = bj
		bh = cQ
		goto bY
	}
	cR = bj
	goto aN
bZ:
	bi = cN & 268435455
	cO = *(*int32)(unsafe.Add(a, uint32(bg)+156))
	if uint32(cO) <= uint32(bi) {
		goto bO
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bg)+152))
	cP = gz + bi*20 + 16
	goto b0
I:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(gK)+74)) = uint8(gL)
	c = 0
	goto a
J:
	m.StepsLeft = b - 1
	gN = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gN != 0 {
		gO = *(*int32)(unsafe.Add(a, uint32(e)+20))
		cU = gO + 1
		goto K
	}
	c = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = bl
	goto M
N:
	gT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(gT)+74)) = uint8(gU)
	c = 0
	goto a
O:
	m.StepsLeft = b - 1
	gW = Fn11124(m, w+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		gX = *(*int32)(unsafe.Add(a, uint32(w)+20))
		cW = gX + 1
		goto P
	}
	c = 0
	goto a
l:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if hI != 0 {
		goto b1
	}
b2:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if hV == 0 {
		goto F
	}
	S = 0
	y = l0 + 76
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hX = Fn3103(m, y, hW, S)
	a = m.M
	b = m.StepsLeft
	if hX == S {
		c = S
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+64)))
	if hY != 0 {
		goto b3
	}
b4:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if h8 != 0 {
		goto b5
	}
b6:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+88)))
	if ig&64 == 0 {
		goto b7
	}
	dL = dI
b8:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+5)))
	if ip&64 == 0 {
		goto b9
	}
ca:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	iq = 165
	av = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dM = av + 1
	if dM < 0 {
		goto cb
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if av == it {
		goto cc
	}
	dN = dM
cd:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = dN
	iw = 25498280
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ix&1 != 0 {
		goto ce
	}
cf:
	iz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*uint8)(unsafe.Add(a, uint32(iz+av))) = uint8(iq)
	dO = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= dO {
		dP = dO
		goto cg
	}
	iA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(iA+av)+1)))
	dP = iB + 2
cg:
	iC = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	iD = *(*int32)(unsafe.Add(a, uint32(q)+184))
	bF = iC + (iD - dP)
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = bF
	iE = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(iE) < uint32(bF) {
		goto ch
	}
ci:
	bG = 1
z:
	if bG == 0 {
		c = S
		goto a
	}
b9:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if iF == 0 {
		c = 1
		goto a
	}
	bH = 0
	z = l0 + 8
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	iH = Fn3103(m, z, iG, bH)
	a = m.M
	b = m.StepsLeft
	if iH == bH {
		c = bH
		goto a
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+64)))
	if iI != 0 {
		goto cj
	}
ck:
	c = 1
	goto a
Q:
	cX = -1
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cX
	cY = C + 12
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if ai == cX {
		goto A
	}
	cZ = ai + 5
	if cZ < ai {
		goto cl
	}
	if bo != cZ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ai
	ak = 1
i:
	if ak == 0 {
		goto cm
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c3 = al - ah
	c4 = 0
	if base.B2i32(c3 < al)^base.B2i32(c4 < ah) == c4 {
		goto cn
	}
co:
	goto d
cl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(cY))) = bo
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = bo
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = aj + 5
	if c0 < 0 {
		goto cp
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+300))
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(g7-aj) <= 4 {
		goto cq
	}
	c1 = c0
cr:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c1
	ha = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hb = 151
	*(*uint8)(unsafe.Add(a, uint32(ha+aj))) = uint8(hb)
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	hc = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(hc) < uint32(c2) {
		goto cs
	}
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(hd+aj)+1)) = g6
	ak = 1
	goto i
cp:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g4)+74)) = uint8(g5)
	ak = 0
	goto i
cq:
	m.StepsLeft = b - 1
	g8 = Fn2959(m, g+12, 5)
	a = m.M
	b = m.StepsLeft
	if g8 != 0 {
		g9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
		c1 = g9 + 5
		goto cr
	}
	ak = 0
	goto i
cs:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = c2
	goto ct
cm:
	c = 0
	goto a
cu:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = hf
	goto R
cn:
	he = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = ah
	c5 = c3
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = am + (he + 1)
	bp = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	if bp == 0 {
		goto cu
	}
	an = am + bp
	if base.B2i32(bp < 0) != base.B2i32(an < am) {
		goto d
	}
	c7 = al - an
	c8 = 0
	if base.B2i32(c7 < al)^base.B2i32(c8 < an) == c8 {
		am = an
		c5 = c7
		goto cv
	}
	goto co
m:
	ds = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+9)) = uint16(ds)
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(hm)
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(ds)
	if bx != 0 {
		goto cw
	}
	dt = dr
cx:
	iU = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = iU
	goto n
B:
	if uint32(dp) < 2 {
		goto b
	}
	dr = 0
	bx = dq
	goto m
S:
	hi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if hi == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(J)+8))
	br = 2107560900
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bs = int32(uint32(br) >> (uint(c9) % 32))
	bt = *(*int32)(unsafe.Add(a, uint32(R+bs<<2)))
	if bt == 0 {
		goto b
	}
	da = 32 - c9
	if R != 0 {
		goto cy
	}
	db = 0
cz:
	dc = R + db<<2
	if br == bt&-2 {
		goto cA
	}
cB:
	de = -1
	df = int32(int64(de<<(uint(da)%32)) ^ int64(de))
	dg = df & (bs + 1)
	dh = *(*int32)(unsafe.Add(a, uint32(R+dg<<2)))
	if dh == 0 {
		goto b
	}
	bu = 2
	bv = dg
	bw = dh
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == bw&-2 {
		goto cD
	}
cE:
	dj = (bu + bv) & df
	dk = *(*int32)(unsafe.Add(a, uint32(R+dj<<2)))
	if dk != 0 {
		bu = bu + 1
		bv = dj
		bw = dk
		goto cC
	}
	goto b
cy:
	db = int32(1) << (uint(da) % 32)
	goto cz
cA:
	dd = dc + bs<<4
	hj = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bq == hj {
		dp = bt
		dq = dd
		goto B
	}
	goto cB
cD:
	di = dc + bv<<4
	hk = *(*int32)(unsafe.Add(a, uint32(di)))
	if bq == hk {
		dp = bw
		dq = di
		goto B
	}
	goto cE
cw:
	dt = bx
	goto cx
U:
	ho = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ho
	iV = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = iV
	goto n
V:
	iW = *(*int64)(unsafe.Add(a, uint32(t)+16))
	dT = iW
	goto W
X:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hs = 1
	*(*uint8)(unsafe.Add(a, uint32(hr)+74)) = uint8(hs)
	E = I
	goto c
Y:
	m.StepsLeft = b - 1
	hu = Fn11124(m, dw, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		E = I
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = hv + 1
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = dy
	goto ab
ac:
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(hz)+74)) = uint8(hA)
	E = I
	goto c
ad:
	m.StepsLeft = b - 1
	hC = Fn11124(m, dw, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		E = I
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dA = hD + 1
	goto ae
b1:
	bD = 0
	x = l0 + 144
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hK = Fn3103(m, x, hJ, bD)
	a = m.M
	b = m.StepsLeft
	if hK == bD {
		c = bD
		goto a
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+64)))
	if hL != 0 {
		goto cF
	}
cG:
	goto b2
cF:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+44)))
	if hM == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = dB
	if ap == dB {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	if K != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
C:
	dD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if dD != 0 {
		goto cJ
	}
cK:
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hT
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+64)) = uint8(hU)
	goto cG
cH:
	dC = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if dC != K+44 {
		goto cL
	}
cM:
	hN = *(*int32)(unsafe.Add(a, uint32(K)))
	hO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto cI
cL:
	m.StepsLeft = b - 1
	Fn1062(m, dC)
	a = m.M
	b = m.StepsLeft
	goto cM
cJ:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(aq)+140))
	hQ = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(hP+hQ<<2))) = dD
	hR = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(aq)+144)) = hR + 1
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	goto cK
b3:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+44)))
	if hZ == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = dE
	if ar == dE {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	if L != 0 {
		goto cN
	}
cO:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
D:
	dG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dG != 0 {
		goto cP
	}
cQ:
	h5 = *(*int32)(unsafe.Add(a, uint32(y)))
	h6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h6
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+64)) = uint8(h7)
	goto b4
cN:
	dF = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if dF != L+44 {
		goto cR
	}
cS:
	h0 = *(*int32)(unsafe.Add(a, uint32(L)))
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto cO
cR:
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	goto cS
cP:
	as = *(*int32)(unsafe.Add(a, uint32(y)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(as)+140))
	h3 = *(*int32)(unsafe.Add(a, uint32(as)+144))
	*(*int32)(unsafe.Add(a, uint32(h2+h3<<2))) = dG
	h4 = *(*int32)(unsafe.Add(a, uint32(as)+144))
	*(*int32)(unsafe.Add(a, uint32(as)+144)) = h4 + 1
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	goto cQ
b5:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if dH != 0 {
		goto cT
	}
cU:
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	id = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(ie)
	goto b6
cT:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+140))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+144))
	*(*int32)(unsafe.Add(a, uint32(h9+ia<<2))) = dH
	ib = *(*int32)(unsafe.Add(a, uint32(at)+144))
	*(*int32)(unsafe.Add(a, uint32(at)+144)) = ib + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto cU
b7:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = 1
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(F)+380)))
	if ih == 0 {
		au = dJ
		goto j
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(F)+432)))
	if ii&1 != 0 {
		au = dJ
		goto j
	}
	ij = *(*int32)(unsafe.Add(a, uint32(F)+292))
	ik = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if ij == ik {
		goto cV
	}
cW:
	bE = 0
	m.StepsLeft = b - 1
	in = Fn2988(m, F, 5, bE)
	a = m.M
	b = m.StepsLeft
	if in == bE {
		au = bE
		goto j
	}
cX:
	au = 1
j:
	if au == 0 {
		c = S
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+88)))
	if io&64 == 0 {
		goto ca
	}
	dL = dK
	goto b8
cV:
	il = *(*int32)(unsafe.Add(a, uint32(F)+296))
	im = *(*int32)(unsafe.Add(a, uint32(F)+276))
	if il == im {
		goto cX
	}
	goto cW
cb:
	ir = *(*int32)(unsafe.Add(a, uint32(q)+4))
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(ir)+74)) = uint8(is)
	bG = 0
	goto z
cc:
	m.StepsLeft = b - 1
	iu = Fn2959(m, q+12, 1)
	a = m.M
	b = m.StepsLeft
	if iu != 0 {
		iv = *(*int32)(unsafe.Add(a, uint32(q)+20))
		dN = iv + 1
		goto cd
	}
	bG = 0
	goto z
ce:
	iy = *(*int32)(unsafe.Add(a, uint32(q)+300))
	*(*int32)(unsafe.Add(a, uint32(q)+300)) = iy + 1
	goto cf
ch:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = bF
	goto ci
cj:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+44)))
	if iJ == 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dQ
	if aw == dQ {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	if N != 0 {
		goto cY
	}
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
E:
	dS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dS != 0 {
		goto c0
	}
c1:
	iP = *(*int32)(unsafe.Add(a, uint32(z)))
	iQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+64)) = uint8(iR)
	goto ck
cY:
	dR = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if dR != N+44 {
		goto c2
	}
c3:
	iK = *(*int32)(unsafe.Add(a, uint32(N)))
	iL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto cZ
c2:
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
	goto c3
c0:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(ax)+140))
	iN = *(*int32)(unsafe.Add(a, uint32(ax)+144))
	*(*int32)(unsafe.Add(a, uint32(iM+iN<<2))) = dS
	iO = *(*int32)(unsafe.Add(a, uint32(ax)+144))
	*(*int32)(unsafe.Add(a, uint32(ax)+144)) = iO + 1
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	goto c1
}
func Fn3447(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aS, c, aT, e, o, aU, aV, aW, p, q, Z, aX, aa, aY, aZ int32
	var a0, a1, ab, a2, a3, a4, J, ac, a5, ad, a6, a7, a8, K, r, h int32
	var s, ae, a9, af, ag, ah, ba, bb, bc, bd, be, bf, bg, L, ai, bh int32
	var bi, bj, bk, N, t, i, u, aj, bl, ak, al, am, bm, bn, bo, bp int32
	var bq, br, bs, O, an, bt, bu, bv, bw, P, v, j, w, ao, bx, ap int32
	var aq, ar, by, bz, bA, bB, bC, bD, bE, Q, as, bF, bG, bH, bI, R int32
	var x, k, y, at, bJ, au, av, aw, bK, bL, bM, bN, bO, bP, bQ, S int32
	var ax, bR, bS, bT, bU, T, z, l, A, ay, bV, az, aA, aB, bW, bX int32
	var bY, bZ, b0, b1, b2, U, aC, b3, b4, b5, b6, f, B, b7, b8, b9 int32
	var C, D, aD, ca, aE, aF, aG, cb, cc, cd, ce, cf, cg, ch, V, aH int32
	var ci, cj, ck, cl, g, E, cm, cn, co, F, G, aI, cp, aJ, aK, aL int32
	var cq, cr, cs, ct, cu, cv, cw, W, aM, cx, cy, cz, cA, X, H, n int32
	var I, aN, cB, aO, aP, aQ, cC, cD, cE, cF, cG, cH, cI, Y, aR, cJ int32
	var cK, cL, cM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, a0, a4, a8, bc, bg, bk, bo, bs, bw, bA, bE, bI, bM, bQ, bU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bY, b2, b6, b9, cd, ch, cl, co, cs, cw, cA, cE, cI, cM
	d = 0
	aS = m.G0
	c = aS - 16
	m.G0 = c
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aT {
	case 0:
		goto b
	case 1:
		goto c
	case 2, 3, 4, 5, 6, 7:
		goto d
	case 8:
		goto e
	default:
	case 10, 11:
		goto f
	case 12, 13:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(X)))
	if H == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H != 1 {
		goto k
	}
	aR = d
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(X+8+aR<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ & -4
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, n, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	m.StepsLeft = b - 1
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, g, E+16, 8520690)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto a
	}
	if F != 1 {
		goto m
	}
	aM = d
n:
	cx = *(*int32)(unsafe.Add(a, uint32(E+24+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx & -4
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, g, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	m.StepsLeft = b - 1
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, f, B+24, 8512410)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto a
	}
	if C != 1 {
		goto o
	}
	aH = d
p:
	ci = *(*int32)(unsafe.Add(a, uint32(B+32+aH<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci & -4
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	m.StepsLeft = b - 1
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, f, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	if z == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != 1 {
		goto q
	}
	aC = d
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(T+16+aC<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3 & -4
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+24))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, l, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 1 {
		goto s
	}
	ax = d
t:
	bR = *(*int32)(unsafe.Add(a, uint32(R+8+ax<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR & -4
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+24))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, k, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	if v == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 1 {
		goto u
	}
	as = d
v:
	bF = *(*int32)(unsafe.Add(a, uint32(P+16+as<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF & -4
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, j, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if t == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 1 {
		goto w
	}
	an = d
x:
	bt = *(*int32)(unsafe.Add(a, uint32(N+16+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt & -4
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, i, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if r == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r != 1 {
		goto y
	}
	ai = d
z:
	bh = *(*int32)(unsafe.Add(a, uint32(K+8+ai<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bh & -4
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, h, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, e, o+16, 8470926)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto a
	}
	if p != 1 {
		goto A
	}
	ac = d
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(o+24+ac<<2)))
	ad = a5 & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if ad == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, e, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	q = o + 28
	Z = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q-4)))
	aa = aX & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if aa != 0 {
		goto D
	}
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = a1 & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	if ab != 0 {
		goto F
	}
G:
	J = Z + 2
	if p&-2 != J {
		q = q + 8
		Z = J
		goto C
	}
	if p&1 == 0 {
		goto a
	}
	ac = J
	goto B
D:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, e, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, e, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
	goto G
y:
	s = K + 12
	ae = d
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s-4)))
	af = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 & af
	ag = c + 12
	ah = 8511596
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, h, ag, ah)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd & af
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+24))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, h, ag, ah)
	a = m.M
	b = m.StepsLeft
	L = ae + 2
	if r&-2 != L {
		s = s + 8
		ae = L
		goto H
	}
	if r&1 == 0 {
		goto a
	}
	ai = L
	goto z
w:
	u = N + 20
	aj = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u-4)))
	ak = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl & ak
	al = c + 12
	am = 8511596
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, i, al, am)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bp & ak
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, i, al, am)
	a = m.M
	b = m.StepsLeft
	O = aj + 2
	if t&-2 != O {
		u = u + 8
		aj = O
		goto I
	}
	if t&1 == 0 {
		goto a
	}
	an = O
	goto x
u:
	w = P + 20
	ao = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w-4)))
	ap = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx & ap
	aq = c + 12
	ar = 8511596
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+24))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, j, aq, ar)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB & ap
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	m.StepsLeft = b - 1
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, j, aq, ar)
	a = m.M
	b = m.StepsLeft
	Q = ao + 2
	if v&-2 != Q {
		w = w + 8
		ao = Q
		goto J
	}
	if v&1 == 0 {
		goto a
	}
	as = Q
	goto v
s:
	y = R + 12
	at = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y-4)))
	au = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ & au
	av = c + 12
	aw = 8511596
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, k, av, aw)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bN & au
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	m.StepsLeft = b - 1
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, k, av, aw)
	a = m.M
	b = m.StepsLeft
	S = at + 2
	if x&-2 != S {
		y = y + 8
		at = S
		goto K
	}
	if x&1 == 0 {
		goto a
	}
	ax = S
	goto t
q:
	A = T + 20
	ay = d
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A-4)))
	az = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV & az
	aA = c + 12
	aB = 8511596
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	m.StepsLeft = b - 1
	bY = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, l, aA, aB)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ & az
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, l, aA, aB)
	a = m.M
	b = m.StepsLeft
	U = ay + 2
	if z&-2 != U {
		A = A + 8
		ay = U
		goto L
	}
	if z&1 == 0 {
		goto a
	}
	aC = U
	goto r
o:
	D = B + 36
	aD = d
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D-4)))
	aE = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca & aE
	aF = c + 12
	aG = 8511596
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+24))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, aF, aG)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce & aE
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+24))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, f, aF, aG)
	a = m.M
	b = m.StepsLeft
	V = aD + 2
	if C&-2 != V {
		D = D + 8
		aD = V
		goto M
	}
	if C&1 == 0 {
		goto a
	}
	aH = V
	goto p
m:
	G = E + 28
	aI = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G-4)))
	aJ = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp & aJ
	aK = c + 12
	aL = 8511596
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+24))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, g, aK, aL)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct & aJ
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+24))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, g, aK, aL)
	a = m.M
	b = m.StepsLeft
	W = aI + 2
	if F&-2 != W {
		G = G + 8
		aI = W
		goto N
	}
	if F&1 == 0 {
		goto a
	}
	aM = W
	goto n
k:
	I = X + 12
	aN = d
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I-4)))
	aO = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB & aO
	aP = c + 12
	aQ = 8511596
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+24))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, n, aP, aQ)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cF & aO
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+24))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, n, aP, aQ)
	a = m.M
	b = m.StepsLeft
	Y = aN + 2
	if H&-2 != Y {
		I = I + 8
		aN = Y
		goto O
	}
	if H&1 == 0 {
		goto a
	}
	aR = Y
	goto l
}
func Fn3484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var aE uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, eP, h, eQ, E, bJ, eR, aG, eS, bK, bL, bM, bN, bO, bP, bQ int32
	var w, bR, bS, bT, eT, W, bU, bV, eU, bW, eV, bX, eW, aH, bY, bZ int32
	var b0, b1, aI, b2, b3, b4, eX, b5, b6, aJ, eY, c, aK, eZ, e0, b7 int32
	var e1, e2, e3, b8, t, e4, e5, F, e6, b9, e7, ca, cb, cc, e8, cd int32
	var ce, cf, cg, ch, e9, fa, fb, fc, fd, G, ci, fe, ff, cj, fg, H int32
	var ck, fh, cl, fi, cm, cn, fj, I, fk, aL, fl, fm, x, fn, p, co int32
	var fo, fp, fq, fr, fs, cp, J, ft, aM, fu, X, fv, fw, cq, aN, fx int32
	var e, cr, cs, ct, cu, fy, fz, cv, d, aO, fA, fB, cw, fC, fD, fE int32
	var cx, u, fF, fG, K, fH, cy, fI, cz, cA, cB, fJ, cC, cD, cE, cF int32
	var cG, fK, fL, fM, fN, fO, L, cH, fP, fQ, cI, fR, N, cJ, fS, cK int32
	var fT, cL, cM, fU, O, fV, aP, fW, fX, y, fY, q, cN, fZ, f0, f1 int32
	var f2, f3, cO, P, f4, aQ, f5, Y, f6, f7, cP, f8, aR, cQ, f9, ga int32
	var gb, cR, gc, gd, cS, z, ge, Q, gf, cT, gg, cU, cV, cW, gh, cX int32
	var cY, cZ, c0, Z, gi, c1, gj, gk, gl, i, c2, aS, aT, gm, aU, gn int32
	var c3, gp, gq, gr, gs, gt, R, gu, aV, gv, aa, gw, gx, gy, c4, c5 int32
	var c6, A, l, aW, ab, c7, gz, c8, c9, ac, gA, da, db, dc, dd, aX int32
	var aY, aZ, a0, a1, gB, a2, ad, gC, a3, a4, gD, de, df, a5, gE, gF int32
	var gG, gH, dg, gI, dh, gJ, B, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var r, gT, gU, gV, gW, di, gX, gY, gZ, S, g0, g1, g2, g3, g4, g5 int32
	var dj, j, g6, g7, g8, g9, ha, ae, hb, hc, a6, hd, he, hf, C, hg int32
	var hh, dk, dl, a7, af, dm, hi, hj, dn, do, a8, dp, a9, hk, dq, hl int32
	var hm, hn, ho, ba, hp, hq, hr, hs, v, ht, dr, ds, hu, hv, hw, hx int32
	var hy, ag, hz, dt, hA, hB, hC, hD, f, hE, du, dv, dw, hF, T, hG int32
	var hH, hI, hJ, bb, hK, s, bc, dx, hL, hM, g, hN, dy, hO, ah, dz int32
	var hP, dA, hQ, n, bd, ai, dB, hR, dC, dD, aj, hS, dE, dF, dG, dH int32
	var be, bf, bg, bh, bi, hT, bj, ak, hU, bk, bl, hV, dI, bm, dJ, hW int32
	var hX, hY, hZ, dK, h0, dL, h1, dM, h2, h3, dN, D, h4, U, h5, dO int32
	var h6, dP, dQ, dR, h7, dS, dT, dU, dV, h8, dW, h9, ia, ib, k, dX int32
	var bn, bo, ic, bp, id, dY, ie, ig, ih, ii, ij, V, ik, bq, il, al int32
	var im, in, io, dZ, d0, d1, d2, d3, ip, iq, ir, d4, is, am, it, d5 int32
	var iu, d6, d7, iv, iw, d8, ix, iy, d9, iz, iA, iB, iC, br, iD, iE int32
	var ea, iF, eb, iG, iH, ec, iI, iJ, ed, iK, iL, iM, iN, bs, iO, iP int32
	var ee, iQ int32
	var iR, iS, ef, bt, an, iT, bu, eg, ao, eh, ei, bv, iU, iV, iW, iX int64
	var iY, iZ, bw, ej, ap, aq, i0, i1, ek, bx, ar, i2, by, el, as, em int64
	var en, bz, i3, i4, i5, i6, i7, i8, bA, eo, at, au, i9, ja, ep, bB int64
	var av, jb, bC, eq, aw, er, es, bD, jc, jd, et, je, eu, jf, jg, ev int64
	var ax, ew, ex, ey, jh, ji, jj, jk, bE, ez, ay, o, az, jl, eA, eB int64
	var eC, jm, jn, jo, jp, jq, eD, jr, js, jt, ju, eE, bF, aA, jv, bG int64
	var eF, aB, eG, eH, bH, jw, jx, eI, jy, eJ, jz, jA, eK, aC, eL, eM int64
	var eN, jB, jC, jD, jE, bI, eO, aD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eS, eY, e6, fo, fs, fz, fH, fZ, f3, f9, ga, gf, gn, gp, gt, gC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, g1, g8, ha, hh, hl, hp, hC, hG, hI, hU, h5, id, ie, ij, iD
	_, _, _ = iF, iO, iQ
	aF = 0
	eP = m.G0
	h = eP - 16
	m.G0 = h
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(eQ)+68))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bJ == aF {
		aG = aF
		goto r
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+16)))
	if eR != 1 {
		aG = 0
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(E)+84)) = 0
	aG = 1
r:
	eS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bK == 0 {
		aJ = aF
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bM = 1
	bN = (bK - bM) & 1073741823
	bO = bN + bM
	bP = 3
	bQ = bO & bP
	if uint32(bN) < uint32(bP) {
		goto L
	}
	w = bL
	bR = 0
	bS = bO & 2147483644
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	eT = *(*int32)(unsafe.Add(a, uint32(bT)+1736))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(bT)+1736)) = W
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(w+bU)))
	eU = *(*int32)(unsafe.Add(a, uint32(bV)+1736))
	*(*int32)(unsafe.Add(a, uint32(bV)+1736)) = W
	bW = *(*int32)(unsafe.Add(a, uint32(w+8)))
	eV = *(*int32)(unsafe.Add(a, uint32(bW)+1736))
	*(*int32)(unsafe.Add(a, uint32(bW)+1736)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(w+12)))
	eW = *(*int32)(unsafe.Add(a, uint32(bX)+1736))
	*(*int32)(unsafe.Add(a, uint32(bX)+1736)) = W
	aH = eW + (eV + (eU + (bR + eT)))
	bY = w + 16
	bZ = bS - bU
	if bZ != 0 {
		w = bY
		bR = aH
		bS = bZ
		goto M
	}
	if bQ == 0 {
		aJ = aH
		goto s
	}
	b0 = bY
	b1 = aH
N:
	aI = b0
	b2 = bQ
	b3 = b1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	eX = *(*int32)(unsafe.Add(a, uint32(b4)+1736))
	*(*int32)(unsafe.Add(a, uint32(b4)+1736)) = 0
	b5 = b3 + eX
	b6 = b2 - 1
	if b6 != 0 {
		aI = aI + 4
		b2 = b6
		b3 = b5
		goto O
	}
	aJ = b5
s:
	eY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+2316)) = aJ
	c = l0 + 144
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aK == 0 {
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+aK-1))))
	if e0 != 0 {
		goto d
	}
	b7 = aK
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	b8 = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e3+b7-b8))))
	*(*uint8)(unsafe.Add(a, uint32(e1+e2))) = uint8(t)
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = e4 + b8
	e5 = m.G0
	F = e5 - 16
	m.G0 = F
	m.StepsLeft = b - 1
	e6 = Fn914(m, 25349928, F)
	a = m.M
	b = m.StepsLeft
	if uint32(t) < 127 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b0 = bL
	b1 = 0
	goto N
d:
	fd = m.G0
	G = fd - 16
	m.G0 = G
	switch l3 - 66 {
	case 0:
		goto R
	case 1:
		x = 128
		goto e
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ci != 0 {
		goto S
	}
	cj = 127
T:
	if 66 <= uint32(l3) {
		goto U
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l3<<3)+uint32(_consts[22]))))
	H = fg
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(H) {
		goto W
	}
	ck = H << 4
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[23]))))
	if fh == cj {
		x = H
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[24]))))
	if cl != 127 {
		H = cl
		goto V
	}
	m.StepsLeft = b - 1
	fi = Fn3719(m, l3)
	a = m.M
	b = m.StepsLeft
	cm = 66
	cn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cn == 0 {
		aL = cm
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(fj+cn-1))))
	if base.B2i32(I == 0)|base.B2i32(I == 127) != 0 {
		aL = cm
		goto t
	}
	if 127 <= uint32(I) {
		goto X
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[25]))))
	aL = fk
t:
	m.StepsLeft = b - 1
	fl = Fn3719(m, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	m.StepsLeft = b - 1
	fm = Fn10873(m, 8451942, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fm
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fb = 128
	*(*uint8)(unsafe.Add(a, uint32(e9+fa))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fc + 1
	goto d
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ch != 0 {
		b7 = ch
		goto P
	}
	goto Y
aa:
	cg = 0
	m.StepsLeft = b - 1
	Fn10874(m, cg, cg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cf = 0
	m.StepsLeft = b - 1
	Fn10874(m, cf, cf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	iR = int64(*(*int32)(unsafe.Add(a, uint32(F)+8)))
	iS = *(*int64)(unsafe.Add(a, uint32(F)))
	ef = iR + iS*1000000000
	b9 = c - -64 + t<<3
	bt = *(*int64)(unsafe.Add(a, uint32(b9)))
	if uint64(ef) < uint64(bt) {
		goto ac
	}
	an = ef
ad:
	if t != 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = an
	cb = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cb == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cb - 1
	iT = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bu = iT
af:
	eg = 9223372036854775807
	ao = an - bu
	if uint64(eg) <= uint64(ao) {
		goto ag
	}
	eh = ao
ah:
	if 0 < ao {
		goto ai
	}
	ei = ao
aj:
	if uint64(bu) < uint64(an) {
		goto ak
	}
	bv = ei
al:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cc != 0 {
		goto am
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b9))) = 0
	ce = c + t<<3
	iV = *(*int64)(unsafe.Add(a, uint32(ce)+1104))
	*(*int64)(unsafe.Add(a, uint32(ce)+1104)) = iV + bv
	m.G0 = F + 16
	goto Z
ac:
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(e7)
	an = bt
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ca == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ca - 1
	bu = bt
	goto af
ag:
	eh = eg
	goto ah
ai:
	ei = int64(-9223372036854775807 - 1)
	goto aj
ak:
	bv = eh
	goto al
am:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cd = e8 + cc*2176 + t<<3 - 2072
	iU = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = iU + bv
	goto an
ao:
	fn = m.G0
	p = fn - 16
	m.G0 = p
	co = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if co == 0 {
		goto ap
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+co-1))))
	m.StepsLeft = b - 1
	fs = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	iY = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	iZ = *(*int64)(unsafe.Add(a, uint32(p)))
	bw = iY + iZ*1000000000
	cp = 127
	J = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fr == cp {
		goto aq
	}
	if J == 0 {
		cq = cp
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ft+J-1))))
	if 127 <= uint32(aM) {
		cq = aM
		goto u
	}
	ej = *(*int64)(unsafe.Add(a, uint32(c - -64 + aM<<3)))
	if uint64(ej) <= uint64(bw) {
		goto ar
	}
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fu)
	X = J
	ap = ej
f:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(fv+X))) = uint8(x)
	fw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fw + 1
	if 127 <= uint32(x) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(c+x<<3)+64)) = ap
	m.G0 = p + 16
	aN = 0
	fx = m.G0
	e = fx - 96
	m.G0 = e
	cr = 25954296
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cr
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 4294967296
	cs = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cs
	m.StepsLeft = b - 1
	ct = Fn1044(m, cr)
	a = m.M
	b = m.StepsLeft
	if ct == aN {
		goto at
	}
	d5 = ct
au:
	iu = m.G1
	d6 = 40
	*(*int32)(unsafe.Add(a, uint32(iu+d6))) = d5
	d7 = 8530256
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv+d6)))
	m.StepsLeft = b - 1
	d8 = Fn927(m, iw)
	a = m.M
	b = m.StepsLeft
	ix = *(*int32)(unsafe.Add(a, _consts[26]))
	if ix < 0 {
		goto av
	}
	m.StepsLeft = b - 1
	iy = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	d9 = iy
aw:
	iz = *(*int32)(unsafe.Add(a, _consts[27]))
	iA = *(*int32)(unsafe.Add(a, _consts[28]))
	iB = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if iB == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	iC = Fn1018(m, d7)
	a = m.M
	b = m.StepsLeft
	br = 25925896
	m.StepsLeft = b - 1
	iD = Fn985(m, d7, iC, 1, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, br)
	a = m.M
	b = m.StepsLeft
ax:
	m.StepsLeft = b - 1
	iE = Fn1018(m, d8)
	a = m.M
	b = m.StepsLeft
	ea = 25925896
	m.StepsLeft = b - 1
	iF = Fn985(m, d8, iE, 1, ea)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ea)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = iA
	*(*int32)(unsafe.Add(a, _consts[27])) = iz
	if base.B2i32(d9 == 0) == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn10874(m, H, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, l3, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = G + 16
	goto ao
R:
	x = 127
	goto e
S:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+ci-1))))
	cj = ff
	goto T
X:
	m.StepsLeft = b - 1
	Fn10874(m, I, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn10874(m, x, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn10874(m, cq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	fo = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	iW = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	iX = *(*int64)(unsafe.Add(a, uint32(p)))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	X = fp
	ap = iW + iX*1000000000
	goto f
aq:
	X = J
	ap = bw
	goto f
ar:
	X = J
	ap = bw
	goto f
v:
	eb = 8530192
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG+40)))
	m.StepsLeft = b - 1
	ec = Fn927(m, iH)
	a = m.M
	b = m.StepsLeft
	iI = *(*int32)(unsafe.Add(a, _consts[26]))
	if iI < 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	iJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ed = iJ
aB:
	iK = *(*int32)(unsafe.Add(a, _consts[27]))
	iL = *(*int32)(unsafe.Add(a, _consts[28]))
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if iM == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	iN = Fn1018(m, eb)
	a = m.M
	b = m.StepsLeft
	bs = 25925896
	m.StepsLeft = b - 1
	iO = Fn985(m, eb, iN, 1, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bs)
	a = m.M
	b = m.StepsLeft
aC:
	m.StepsLeft = b - 1
	iP = Fn1018(m, ec)
	a = m.M
	b = m.StepsLeft
	ee = 25925896
	m.StepsLeft = b - 1
	iQ = Fn985(m, ec, iP, 1, ee)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ee)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = iL
	*(*int32)(unsafe.Add(a, _consts[27])) = iK
	if base.B2i32(ed == 0) == 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	B = l0 + 4992
	m.StepsLeft = b - 1
	Fn3692(m, B, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3509(m, l0)
	a = m.M
	b = m.StepsLeft
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+2660))))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	if uint32(gK) < uint32(gL) {
		goto g
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if gM == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	if gN == gO {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3692(m, B, l1, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3509(m, l0)
	a = m.M
	b = m.StepsLeft
w:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gP
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+68))
	r = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	if r != 0 {
		goto aG
	}
aH:
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(g5)
	dj = m.G0
	j = dj + -64
	m.G0 = j
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if g6 == 0 {
		goto x
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = o
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = o
	m.StepsLeft = b - 1
	g8 = Fn3480(m, g7, dj+-48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = o
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	m.StepsLeft = b - 1
	ha = Fn3480(m, g9, j)
	a = m.M
	b = m.StepsLeft
	ae = 0
	m.StepsLeft = b - 1
	Fn3678(m, B, B, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3678(m, B, l0+5064, ae)
	a = m.M
	b = m.StepsLeft
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3489(m, hb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = o
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	if hc == 1 {
		goto aI
	}
aJ:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = az
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[43]))))
	if hd == 1 {
		goto aK
	}
	C = a6
aL:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3184)))
	if hg != 1 {
		goto x
	}
	hh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+112))
	dl = dk << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if dk == 0 {
		a8 = a7
		goto y
	}
	af = a7
	dm = dl
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(af)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+16)))
	if hj != 1 {
		a8 = af
		goto y
	}
	dn = 4
	do = dm - dn
	if do != 0 {
		af = af + dn
		dm = do
		goto aM
	}
z:
	hl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+3188)), base.Ui32(int32(1))))
x:
	m.G0 = j - -64
	hm = *(*int32)(unsafe.Add(a, uint32(h)))
	hn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(hm)+136)) = hn
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if ho == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba == 0 {
		goto g
	}
	hp = 8
	hq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)+8))))
	hr = hq - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ba)+8)), uint32(hr))
g:
	if A != 0 {
		goto aN
	}
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dM != 0 {
		goto aP
	}
	dN = 127
aQ:
	D = dN & 255
	h4 = m.G0
	U = h4 - 16
	m.G0 = U
	m.StepsLeft = b - 1
	h5 = Fn914(m, 25349928, U)
	a = m.M
	b = m.StepsLeft
	if uint32(D) < 127 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+40))) = a4
	goto v
at:
	cu = l0 + 4680
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	switch fy {
	case 0:
		A = aN
		goto a
	default:
	case 4:
		goto aT
	}
	d = l0 + 144
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aO == 0 {
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA+aO-1))))
	if fB != 0 {
		goto h
	}
	cw = aO
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cx = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(fE+cw-cx))))
	*(*uint8)(unsafe.Add(a, uint32(fC+fD))) = uint8(u)
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fF + cx
	fG = m.G0
	K = fG - 16
	m.G0 = K
	m.StepsLeft = b - 1
	fH = Fn914(m, 25349928, K)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < 127 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aW = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	c7 = ab & 128
	gz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c8 = ab & 15
	if c8 == aW {
		aY = aW
		aZ = aW
		goto i
	}
	c9 = m.G1
	ac = c9 + 52
	gA = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	da = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gA != da&1073741823 {
		a3 = 63
		goto j
	}
	if ab&3 != 1 {
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if db == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = db - 1
	a4 = 0
aW:
	if a4 != 0 {
		goto aS
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if gD != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if cs != dh {
		goto aZ
	}
a0:
	m.G0 = e + 96
	goto aF
aT:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aq
	m.StepsLeft = b - 1
	fz = Fn3478(m, cu, e+76, e+24)
	a = m.M
	b = m.StepsLeft
	cv = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))), uint32(cv))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = uint8(cv)
	A = aN
	goto a
h:
	fO = m.G0
	L = fO - 16
	m.G0 = L
	switch int32(-64) {
	case 0:
		goto a1
	case 1:
		y = 128
		goto k
	default:
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cH != 0 {
		goto a2
	}
	cI = 127
a3:
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	N = fR
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(N) {
		goto a5
	}
	cJ = N << 4
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23]))))
	if fS == cI {
		y = N
		goto k
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24]))))
	if cK != 127 {
		N = cK
		goto a4
	}
	m.StepsLeft = b - 1
	fT = Fn3719(m, 2)
	a = m.M
	b = m.StepsLeft
	cL = 66
	cM = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cM == 0 {
		aP = cL
		goto B
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cM-1))))
	if base.B2i32(O == 0)|base.B2i32(O == 127) != 0 {
		aP = cL
		goto B
	}
	if 127 <= uint32(O) {
		goto a6
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[25]))))
	aP = fV
B:
	m.StepsLeft = b - 1
	fW = Fn3719(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(L))) = fT
	m.StepsLeft = b - 1
	fX = Fn10873(m, 8451942, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fX
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fM = 128
	*(*uint8)(unsafe.Add(a, uint32(fK+fL))) = uint8(fM)
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fN + 1
	goto h
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cG != 0 {
		cw = cG
		goto aU
	}
	goto a7
a9:
	cF = 0
	m.StepsLeft = b - 1
	Fn10874(m, cF, cF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cE = 0
	m.StepsLeft = b - 1
	Fn10874(m, cE, cE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	i0 = int64(*(*int32)(unsafe.Add(a, uint32(K)+8)))
	i1 = *(*int64)(unsafe.Add(a, uint32(K)))
	ek = i0 + i1*1000000000
	cy = d - -64 + u<<3
	bx = *(*int64)(unsafe.Add(a, uint32(cy)))
	if uint64(ek) < uint64(bx) {
		goto bb
	}
	ar = ek
bc:
	if u != 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = ar
	cA = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cA == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = cA - 1
	i2 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	by = i2
be:
	el = 9223372036854775807
	as = ar - by
	if uint64(el) <= uint64(as) {
		goto bf
	}
	em = as
bg:
	if 0 < as {
		goto bh
	}
	en = as
bi:
	if uint64(by) < uint64(ar) {
		goto bj
	}
	bz = en
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cB != 0 {
		goto bl
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(cy))) = 0
	cD = d + u<<3
	i4 = *(*int64)(unsafe.Add(a, uint32(cD)+1104))
	*(*int64)(unsafe.Add(a, uint32(cD)+1104)) = i4 + bz
	m.G0 = K + 16
	goto a8
bb:
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(fI)
	ar = bx
	goto bc
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cz == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = cz - 1
	by = bx
	goto be
bf:
	em = el
	goto bg
bh:
	en = int64(-9223372036854775807 - 1)
	goto bi
bj:
	bz = em
	goto bk
bl:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cC = fJ + cB*2176 + u<<3 - 2072
	i3 = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(cC))) = i3 + bz
	goto bm
bn:
	fY = m.G0
	q = fY - 16
	m.G0 = q
	cN = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cN == 0 {
		goto bo
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1+cN-1))))
	m.StepsLeft = b - 1
	f3 = Fn914(m, 25349928, q)
	a = m.M
	b = m.StepsLeft
	i7 = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	i8 = *(*int64)(unsafe.Add(a, uint32(q)))
	bA = i7 + i8*1000000000
	cO = 127
	P = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if f2 == cO {
		goto bp
	}
	if P == 0 {
		cP = cO
		goto C
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f4+P-1))))
	if 127 <= uint32(aQ) {
		cP = aQ
		goto C
	}
	eo = *(*int64)(unsafe.Add(a, uint32(d - -64 + aQ<<3)))
	if uint64(eo) <= uint64(bA) {
		goto bq
	}
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(f5)
	Y = P
	at = eo
l:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(f6+Y))) = uint8(y)
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = f7 + 1
	if 127 <= uint32(y) {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(d+y<<3)+64)) = at
	m.G0 = q + 16
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3292)))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3292)) = uint8(aR)
	cQ = 1
	f9 = 4792
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))), uint32(cQ))
	au = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = au
	m.StepsLeft = b - 1
	ga = Fn3478(m, cu, e+76, e+8)
	a = m.M
	b = m.StepsLeft
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))), uint32(aR))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = uint8(aR)
	if f8 == cQ {
		goto bs
	}
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cR != 0 {
		goto bu
	}
	cS = 127
bv:
	z = cS & 255
	ge = m.G0
	Q = ge - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	gf = Fn914(m, 25349928, Q)
	a = m.M
	b = m.StepsLeft
	if uint32(z) < 127 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn10874(m, z, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn10874(m, N, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = L + 16
	goto bn
a1:
	y = 127
	goto k
a2:
	fP = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+cH-1))))
	cI = fQ
	goto a3
a6:
	m.StepsLeft = b - 1
	Fn10874(m, O, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.StepsLeft = b - 1
	Fn10874(m, y, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, cP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	fZ = Fn914(m, 25349928, q)
	a = m.M
	b = m.StepsLeft
	i5 = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	i6 = *(*int64)(unsafe.Add(a, uint32(q)))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	Y = f0
	at = i5 + i6*1000000000
	goto l
bp:
	Y = P
	at = bA
	goto l
bq:
	Y = P
	at = bA
	goto l
bs:
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3292)) = uint8(gb)
	goto bt
bu:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+cR-1))))
	cS = gd
	goto bv
bx:
	Z = 1
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if gi != 0 {
		A = Z
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if c1 == 0 {
		A = Z
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj+c1-1))))
	if gk != 128 {
		A = Z
		goto a
	}
	gl = m.G0
	i = gl - 16
	m.G0 = i
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if c2 != 0 {
		goto by
	}
	c5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, c5, c5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	c0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, c0, c0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	cZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	i9 = int64(*(*int32)(unsafe.Add(a, uint32(Q)+8)))
	ja = *(*int64)(unsafe.Add(a, uint32(Q)))
	ep = i9 + ja*1000000000
	cT = d - -64 + z<<3
	bB = *(*int64)(unsafe.Add(a, uint32(cT)))
	if uint64(ep) < uint64(bB) {
		goto bB
	}
	av = ep
bC:
	if z != 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = av
	cV = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cV == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = cV - 1
	jb = *(*int64)(unsafe.Add(a, uint32(d)+64))
	bC = jb
bE:
	eq = 9223372036854775807
	aw = av - bC
	if uint64(eq) <= uint64(aw) {
		goto bF
	}
	er = aw
bG:
	if 0 < aw {
		goto bH
	}
	es = aw
bI:
	if uint64(bC) < uint64(av) {
		goto bJ
	}
	bD = es
bK:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cW != 0 {
		goto bL
	}
bM:
	*(*int64)(unsafe.Add(a, uint32(cT))) = 0
	cY = d + z<<3
	jd = *(*int64)(unsafe.Add(a, uint32(cY)+1104))
	*(*int64)(unsafe.Add(a, uint32(cY)+1104)) = jd + bD
	m.G0 = Q + 16
	goto bx
bB:
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(gg)
	av = bB
	goto bC
bD:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cU == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = cU - 1
	bC = bB
	goto bE
bF:
	er = eq
	goto bG
bH:
	es = int64(-9223372036854775807 - 1)
	goto bI
bJ:
	bD = er
	goto bK
bL:
	gh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cX = gh + cW*2176 + z<<3 - 2072
	jc = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(cX))) = jc + bD
	goto bM
bN:
	A = Z
	goto a
D:
	m.StepsLeft = b - 1
	Fn10874(m, c6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	aS = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = aS
	if aS == 0 {
		goto E
	}
	aT = aS
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(gm+aT-1))))
	if uint32((aU-127)&255) < 2 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = aT - 1
	if aU != 0 {
		goto bP
	}
	et = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	gn = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	je = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	eu = 9223372036854775807
	jf = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	jg = *(*int64)(unsafe.Add(a, uint32(i)))
	ev = jf + jg*1000000000
	ax = ev - et
	if uint64(eu) <= uint64(ax) {
		goto bQ
	}
	ew = ax
bR:
	if 0 < ax {
		goto bS
	}
	ex = ax
bT:
	if uint64(et) < uint64(ev) {
		goto bU
	}
	ey = ex
bV:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = je + ey
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if c3 == 0 {
		goto bW
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+c3-1))))
	m.StepsLeft = b - 1
	gt = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	jj = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	jk = *(*int64)(unsafe.Add(a, uint32(i)))
	bE = jj + jk*1000000000
	R = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if gs == 127 {
		goto bX
	}
	if R == 0 {
		goto bY
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(gu+R-1))))
	if 127 <= uint32(aV) {
		c6 = aV
		goto D
	}
	ez = *(*int64)(unsafe.Add(a, uint32(d - -64 + aV<<3)))
	if uint64(ez) <= uint64(bE) {
		goto bZ
	}
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(gv)
	aa = R
	ay = ez
m:
	gw = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(gw+aa))) = uint8(gx)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ay
	gy = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = gy + 1
b0:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if c4 != 0 {
		aT = c4
		goto bO
	}
E:
	m.G0 = i + 16
	goto bN
bP:
	m.StepsLeft = b - 1
	Fn3730(m, d, aU)
	a = m.M
	b = m.StepsLeft
	goto b0
bQ:
	ew = eu
	goto bR
bS:
	ex = int64(-9223372036854775807 - 1)
	goto bT
bU:
	ey = ew
	goto bV
bW:
	m.StepsLeft = b - 1
	gp = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	jh = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	ji = *(*int64)(unsafe.Add(a, uint32(i)))
	gq = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	aa = gq
	ay = jh + ji*1000000000
	goto m
bX:
	aa = R
	ay = bE
	goto m
bY:
	c6 = 127
	goto D
bZ:
	aa = R
	ay = bE
	goto m
j:
	a4 = a3
	goto aW
i:
	a0 = l + 4
b1:
	aE++
	if aE&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	gB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(a0))), base.Ui32(a1), base.Ui32(aY)))
	if a1 != gB {
		goto b1
	}
	a2 = 0
	if base.B2i32(c8 == a2)|base.B2i32(c7 == a2) == a2 {
		goto b2
	}
b3:
	ad = 0
	if base.B2i32(gz == ad)&base.B2i32(ad <= a1) != 0 {
		a3 = ad
		goto j
	}
	gC = base.AtomicNotify(m, a0, int32(0), int32(1))
	a3 = ad
	goto j
A:
	if c7 != 0 {
		goto b4
	}
b5:
	dc = da << 1 & (ab << 29) >> 31 & 2147483647
	dd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aX
	if aX == c9+124 {
		aY = dc
		aZ = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aX-4))) = dd
	aY = dc
	aZ = ac
	goto i
b4:
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = l + 16
	goto b5
b2:
	*(*int32)(unsafe.Add(a, uint32(aZ)+80)) = 0
	goto b3
aX:
	de = 0
	df = de
	a5 = de
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)+76))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+a5)))
	gG = *(*int32)(unsafe.Add(a, _consts[48]))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+324))
	m.StepsLeft = b - 1
	m.T0[gH].(func(*base.Module, int32))(m, gF)
	a = m.M
	b = m.StepsLeft
	dg = df + 1
	gI = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if uint32(dg) < uint32(gI) {
		df = dg
		a5 = a5 + 4
		goto b6
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto a0
aG:
	gT = 8572122
	gU = 0
	gV = 8
	gW = h + gV
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(gX) <= uint32(di) {
		goto b7
	}
b8:
	gY = 4
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+4))))
	S = gZ + di*40
	g0 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S))), uint32(gT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S)+4)), uint32(gU))
	g1 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S)+8)), uint32(gW))
	g2 = 1704065
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S)+32)), uint32(g2))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S)+24)), uint32(g0))
	g3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	g4 = g3 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(g4))
	goto aH
b7:
	m.StepsLeft = b - 1
	Fn5250(m, r)
	a = m.M
	b = m.StepsLeft
	goto b8
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = 0
	goto aJ
aK:
	he = 0
	*(*uint16)(unsafe.Add(a, uint32(a6)+uint32(_consts[50]))) = uint16(he)
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	C = hf
	goto aL
y:
	dp = dl + a7
	if a8 == dp {
		goto z
	}
	a9 = a8
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	Fn3679(m, B, hk)
	a = m.M
	b = m.StepsLeft
	dq = a9 + 4
	if dq != dp {
		a9 = dq
		goto b9
	}
	goto z
aN:
	hs = m.G0
	v = hs - 16
	m.G0 = v
	jl = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if 0 < jl {
		goto F
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))))
	if ht&1 != 0 {
		goto F
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))))
	if dr == 1 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if ds == 0 {
		goto G
	}
	hu = 0
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ds)))))
	if hv == hu {
		goto G
	}
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = uint8(hw)
G:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))))
	if hx != 0 {
		goto b
	}
	if dr == 0 {
		goto ca
	}
cb:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = 1000
F:
	hC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))), base.Ui32(int32(1))))
	hD = m.G0
	f = hD - 32
	m.G0 = f
	hE = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if hE == 0 {
		goto cc
	}
	du = 25954296
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = du
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 4294967296
	dv = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dv
	m.StepsLeft = b - 1
	dw = Fn1044(m, du)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		d5 = dw
		goto au
	}
	hF = m.G0
	T = hF - 16
	m.G0 = T
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = 0
	hG = 25950264
	jq = *(*int64)(unsafe.Add(a, _consts[58]))
	eD = jq*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[58])) = eD
	hH = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(eD)>>33)), int32(100))
	if hH == 0 {
		goto cd
	}
ce:
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = uint8(hJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = 1
	bb = l0 + 4684
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if bb == hK {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	goto aO
ch:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = v + 16
	goto cg
ca:
	hy = m.G0
	ag = hy - 16
	m.G0 = ag
	hz = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	dt = Fn918(m, hz, 1, ag+8)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	eA = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	eB = 1000000000
	eC = base.I64_div_u_s(eA, eB)
	*(*int64)(unsafe.Add(a, uint32(v))) = eC
	jm = eA - eC*eB
	*(*uint32)(unsafe.Add(a, uint32(v)+8)) = uint32(jm)
cj:
	m.G0 = ag + 16
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))))
	if hB != 0 {
		goto ch
	}
	jn = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	jo = int64(*(*int32)(unsafe.Add(a, uint32(v)+8)))
	jp = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(jn) <= uint64(jo+jp*1000000000) {
		goto b
	}
	goto cb
ci:
	hA = m.G1
	*(*int32)(unsafe.Add(a, uint32(hA+40))) = dt
	goto cj
ck:
	h1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h1+40))) = bl
	goto v
n:
	m.G0 = f + 32
	goto b
cc:
	m.StepsLeft = b - 1
	Fn3489(m, l0+4680)
	a = m.M
	b = m.StepsLeft
	goto n
cl:
	n = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = 0
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	dB = ai & 128
	hR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dC = ai & 15
	if dC == bd {
		bf = bd
		bg = bd
		goto o
	}
	dD = m.G1
	aj = dD + 52
	hS = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if hS != dE&1073741823 {
		bk = 63
		goto p
	}
	if ai&3 != 1 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dF == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dF - 1
	bl = 0
cm:
	if bl != 0 {
		goto ck
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hV != 0 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dL == dv {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto n
cd:
	m.StepsLeft = b - 1
	hI = Fn914(m, 25349928, T)
	a = m.M
	b = m.StepsLeft
	jr = int64(*(*int32)(unsafe.Add(a, uint32(T)+8)))
	js = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = jr + js*1000000000
	goto ce
cf:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	bc = s + 2872
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = bc
	dx = *(*int32)(unsafe.Add(a, uint32(s)+2876))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = dx
	*(*int32)(unsafe.Add(a, uint32(dx))) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+2876)) = bb
	hL = *(*int32)(unsafe.Add(a, uint32(s)+2868))
	hM = *(*int32)(unsafe.Add(a, uint32(s)+2864))
	if uint32(hM) <= uint32(hL) {
		goto I
	}
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g == bc {
		goto I
	}
	hN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = dy
	hO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = hO
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 300
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+304))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dz))) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+304)) = g
	m.StepsLeft = b - 1
	Fn6647(m, ah, f+12)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(s)+2868))
	dA = hP + 1
	*(*int32)(unsafe.Add(a, uint32(s)+2868)) = dA
	hQ = *(*int32)(unsafe.Add(a, uint32(s)+2864))
	if uint32(dA) < uint32(hQ) {
		goto cp
	}
I:
	m.G0 = T + 16
	goto cl
p:
	bl = bk
	goto cm
o:
	bh = n + 4
cq:
	aE++
	if aE&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	hT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bh))), base.Ui32(bi), base.Ui32(bf)))
	if bi != hT {
		goto cq
	}
	bj = 0
	if base.B2i32(dC == bj)|base.B2i32(dB == bj) == bj {
		goto cr
	}
cs:
	ak = 0
	if base.B2i32(hR == ak)&base.B2i32(ak <= bi) != 0 {
		bk = ak
		goto p
	}
	hU = base.AtomicNotify(m, bh, int32(0), int32(1))
	bk = ak
	goto p
H:
	if dB != 0 {
		goto ct
	}
cu:
	dG = dE << 1 & (ai << 29) >> 31 & 2147483647
	dH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(dH))) = be
	if be == dD+124 {
		bf = dG
		bg = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(be-4))) = dH
	bf = dG
	bg = aj
	goto o
ct:
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = n + 16
	goto cu
cr:
	*(*int32)(unsafe.Add(a, uint32(bg)+80)) = 0
	goto cs
cn:
	dI = 0
	bm = dI
	dJ = dI
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+bm)))
	hY = *(*int32)(unsafe.Add(a, _consts[48]))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+324))
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int32))(m, hX)
	a = m.M
	b = m.StepsLeft
	dK = dJ + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(dK) < uint32(h0) {
		bm = bm + 4
		dJ = dK
		goto cv
	}
	goto co
aP:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+dM-1))))
	dN = h3
	goto aQ
cw:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if h8 != 0 {
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if dW == 0 {
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+dW-1))))
	if ia != 128 {
		goto c
	}
	ib = m.G0
	k = ib - 16
	m.G0 = k
	dX = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dX != 0 {
		goto cx
	}
	d0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, d0, d0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	dV = 0
	m.StepsLeft = b - 1
	Fn10874(m, dV, dV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	dU = 0
	m.StepsLeft = b - 1
	Fn10874(m, dU, dU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	jt = int64(*(*int32)(unsafe.Add(a, uint32(U)+8)))
	ju = *(*int64)(unsafe.Add(a, uint32(U)))
	eE = jt + ju*1000000000
	dO = c - -64 + D<<3
	bF = *(*int64)(unsafe.Add(a, uint32(dO)))
	if uint64(eE) < uint64(bF) {
		goto cA
	}
	aA = eE
cB:
	if D != 0 {
		goto cC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = aA
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dQ == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dQ - 1
	jv = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bG = jv
cD:
	eF = 9223372036854775807
	aB = aA - bG
	if uint64(eF) <= uint64(aB) {
		goto cE
	}
	eG = aB
cF:
	if 0 < aB {
		goto cG
	}
	eH = aB
cH:
	if uint64(bG) < uint64(aA) {
		goto cI
	}
	bH = eH
cJ:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dR != 0 {
		goto cK
	}
cL:
	*(*int64)(unsafe.Add(a, uint32(dO))) = 0
	dT = c + D<<3
	jx = *(*int64)(unsafe.Add(a, uint32(dT)+1104))
	*(*int64)(unsafe.Add(a, uint32(dT)+1104)) = jx + bH
	m.G0 = U + 16
	goto cw
cA:
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(h6)
	aA = bF
	goto cB
cC:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dP == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dP - 1
	bG = bF
	goto cD
cE:
	eG = eF
	goto cF
cG:
	eH = int64(-9223372036854775807 - 1)
	goto cH
cI:
	bH = eG
	goto cJ
cK:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = h7 + dR*2176 + D<<3 - 2072
	jw = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(dS))) = jw + bH
	goto cL
c:
	if aG != 0 {
		goto cM
	}
cN:
	m.G0 = h + 16
	m.StepsLeft = b
	return
J:
	m.StepsLeft = b - 1
	Fn10874(m, d1, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	bn = dX - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bn
	if bn == 0 {
		goto K
	}
	bo = bn
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ic+bo-1))))
	if uint32((bp-127)&255) < 2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bo - 1
	if bp != 0 {
		goto cP
	}
	eI = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	id = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	jy = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	eJ = 9223372036854775807
	jz = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	jA = *(*int64)(unsafe.Add(a, uint32(k)))
	eK = jz + jA*1000000000
	aC = eK - eI
	if uint64(eJ) <= uint64(aC) {
		goto cQ
	}
	eL = aC
cR:
	if 0 < aC {
		goto cS
	}
	eM = aC
cT:
	if uint64(eI) < uint64(eK) {
		goto cU
	}
	eN = eM
cV:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = jy + eN
	dY = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dY == 0 {
		goto cW
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+dY-1))))
	m.StepsLeft = b - 1
	ij = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	jD = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	jE = *(*int64)(unsafe.Add(a, uint32(k)))
	bI = jD + jE*1000000000
	V = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ii == 127 {
		goto cX
	}
	if V == 0 {
		goto cY
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ik+V-1))))
	if 127 <= uint32(bq) {
		d1 = bq
		goto J
	}
	eO = *(*int64)(unsafe.Add(a, uint32(c - -64 + bq<<3)))
	if uint64(eO) <= uint64(bI) {
		goto cZ
	}
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(il)
	al = V
	aD = eO
q:
	im = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(im+al))) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aD
	io = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = io + 1
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dZ != 0 {
		bo = dZ
		goto cO
	}
K:
	m.G0 = k + 16
	goto c
cP:
	m.StepsLeft = b - 1
	Fn3730(m, c, bp)
	a = m.M
	b = m.StepsLeft
	goto c0
cQ:
	eL = eJ
	goto cR
cS:
	eM = int64(-9223372036854775807 - 1)
	goto cT
cU:
	eN = eL
	goto cV
cW:
	m.StepsLeft = b - 1
	ie = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	jB = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	jC = *(*int64)(unsafe.Add(a, uint32(k)))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	al = ig
	aD = jB + jC*1000000000
	goto q
cX:
	al = V
	aD = bI
	goto q
cY:
	d1 = 127
	goto J
cZ:
	al = V
	aD = bI
	goto q
c1:
	d4 = 0
	is = m.G0
	am = is - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(am))) = d4
	m.StepsLeft = b - 1
	it = Fn10873(m, 8584077, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = it
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(E)+112))
	ip = *(*int32)(unsafe.Add(a, uint32(d3)+944))
	if ip == d2 {
		goto c1
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d3)+940))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = ir
	goto cN
av:
	d9 = 0
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	ed = 0
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aE
}
func Fn4270(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var bL, eI, h, eJ, eK, eL, g, S, i, bM, eM, bN, ba, bO, aF, aG int32
	var bP, T, ae, bb, bc, eN, bQ, bd, be, bR, bS, bT, eO, eP, bU, bV int32
	var bW, bf, bX, eQ, af, z, bY, bZ, bg, bh, b0, ag, ah, b1, ai, aj int32
	var bi, b2, b3, bj, b4, bk, b5, b6, b7, b8, b9, eR, ak, ca, al, eS int32
	var eT, eU, aH, aI, eV, eW, cb, aJ, cc, aK, cd, bl, bm, eX, ce, aL int32
	var A, eY, eZ, e0, cf, cg, ch, ci, cj, ck, am, e1, e2, cl, cm, aM int32
	var aN, cn, co, U, l, B, b, cp, j, V, n, W, e3, e4, cq, cr int32
	var X, C, an, aO, cs, bn, ct, cu, e5, bo, cv, cw, cx, cy, ao, ap int32
	var cz, aq, ar, e6, cA, aP, aQ, aR, aS, cB, cC, bp, cD, cE, e7, cF int32
	var cG, cH, cI, cJ, e8, cK, cL, cM, cN, cO, o, p, D, bq, cP, cQ int32
	var e9, cR, cS, cT, cU, fa, cV, br, cW, cX, cY, q, E, r, bs, cZ int32
	var c0, fb, c1, c2, c3, c4, fc, c5, bt, c6, c7, c8, F, G, as, bu int32
	var c9, da, aT, fd, db, fe, ff, dc, dd, de, df, at, Y, au, dg, dh int32
	var di, H, fg, fh, dj, dk, dl, dm, dn, aU, aV, do, bv, bw, dp, dq int32
	var aW, s, fi, fj, fk, fl, e, I, dr, bx, ds, by, dt, fm, fn, fo int32
	var du, aX, aY, dv, bz, bA, fp, dw, Z, t, J, c, dx, k, aa, u int32
	var ab, fq, fr, dy, dz, ac, K, av, aZ, dA, bB, dB, dC, fs, bC, dD int32
	var dE, dF, dG, aw, ax, dH, ay, az, ft, dI, a0, a1, a2, a3, dJ, dK int32
	var bD, dL, dM, fu, dN, dO, dP, dQ, dR, fv, dS, dT, dU, dV, dW, v int32
	var w, L, bE, dX, dY, fw, dZ, d0, d1, d2, fx, d3, bF, d4, d5, d6 int32
	var x, N, y, bG, d7, d8, fy, d9, ea, eb, ec, fz, ed, bH, ee, ef int32
	var eg, O, P, aA, bI, eh, ei, a4, fA, ej, fB, fC, ek, el, em, en int32
	var aB, ad, aC, eo, ep, eq, Q, fD, fE, er, es, et, eu, ev, a5, a6 int32
	var ew, bJ, bK, ex, ey, a7, ez, fF, fG, R, aD, fH, fI, fJ, eA, fK int32
	var eB, eC, eD, eE, eF, aE, fL, fM, eG, eH, a8, a9, fN, d int32
	bL = 0
	eI = m.G0
	h = eI - 16
	m.G0 = h
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if eJ != 123 {
		goto x
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eK&144 == 0 {
		goto G
	}
H:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	S = g - 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g < i {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bc = i + 1
J:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bc
	bQ = bc
	bd = 2097152
K:
	be = bd
	bR = bQ
	bS = bd - 48
L:
	bT = bS | 32
	if uint32(bT-55) < 4294967290 {
		aL = be
		A = i
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bU = be
	bV = bR
	bW = bT - 39
	bf = eO
	bX = eP
M:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	af = bU
	z = bV
	bY = bW
	bZ = bL
	bg = eQ
N:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bh = bZ<<4 + bY
	if 1114111 < uint32(bh) {
		aL = af
		A = i
		goto f
	}
	if i <= z {
		goto O
	}
	if uint32(h) < uint32(bX) {
		goto P
	}
	b0 = 1
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bf+z<<(uint(b0)%32)))))
	ah = z + b0
	if i <= ah {
		goto Q
	}
	if ag&64512 != 55296 {
		ai = ag
		aj = ah
		goto g
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bf+ah<<1))))
	if b1&64512 != 56320 {
		ai = ag
		aj = ah
		goto g
	}
	ai = ag<<10 + b1 - 56613888
	aj = z + 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aj
	bi = ai
	b2 = aj
	b3 = bg
R:
	bj = bi - 48
	if 10 <= uint32(bj) {
		goto S
	}
	bk = bj
T:
	if 0 <= bk {
		af = bi
		z = b2
		bY = bk
		bZ = bh
		bg = b3
		goto N
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ca != 125 {
		aL = ca
		A = ak
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if al < ak {
		goto U
	}
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak + ce
	d = ce
a:
	m.G0 = h + 16
	m.StepsLeft = f
	return d
x:
	co = 0
	U = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cp = 1
	j = b + cp
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cq = e3 | base.B2i32(e4&144 != co)
	if cq&cp != 0 {
		goto V
	}
	bp = l - 48
	if 10 <= uint32(bp) {
		goto W
	}
	cE = bp
X:
	if b <= B {
		goto Y
	}
	if uint32(W) <= uint32(U) {
		goto Z
	}
	cJ = 1
	if V&cJ != 0 {
		o = l
		p = B
		D = cJ
		goto h
	}
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	cK = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cK
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cL
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cL)
	cM = -1
	if 65535 < uint32(l) {
		goto aa
	}
	cN = cM
ab:
	if l == 2097152 {
		goto ac
	}
	cO = cN
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO + B
	o = cK
	p = b
	D = 1
h:
	bq = o - 48
	if 10 <= uint32(bq) {
		goto ae
	}
	cQ = bq
af:
	if b <= p {
		goto ag
	}
	if uint32(W) <= uint32(U) {
		goto ah
	}
	if D&1 != 0 {
		goto ai
	}
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fa)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	cV = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cV
	br = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(br)
	cW = -1
	if 65535 < uint32(o) {
		goto aj
	}
	cX = cW
ak:
	if o == 2097152 {
		goto al
	}
	cY = cX
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY + p
	q = b
	E = br
	r = cV
i:
	bs = r - 48
	if 10 <= uint32(bs) {
		goto an
	}
	c0 = bs
ao:
	if b <= q {
		goto ap
	}
	if uint32(W) <= uint32(U) {
		goto aq
	}
	if E&1 != 0 {
		goto ar
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	c5 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c5
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bt)
	c6 = -1
	if 65535 < uint32(r) {
		goto as
	}
	c7 = c6
at:
	if r == 2097152 {
		goto au
	}
	c8 = c7
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c8 + q
	F = c5
	G = b
	as = bt
j:
	bu = F - 48
	if 10 <= uint32(bu) {
		goto aw
	}
	da = bu
ax:
	aT = da + (c0+(cE<<4+cQ)<<4)<<4
	if b <= G {
		goto ay
	}
	if uint32(W) <= uint32(U) {
		goto az
	}
	if as&1 != 0 {
		at = aT
		goto d
	}
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dc
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dc)
	dd = -1
	if 65535 < uint32(F) {
		goto aA
	}
	de = dd
aB:
	if F == 2097152 {
		goto aC
	}
	df = de
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = df + G
	at = aT
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	dq = 1
aE:
	aW = dq
k:
	if aW == 0 {
		d = bL
		goto a
	}
	s = 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if fi&144 == 0 {
		goto aF
	}
aG:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fk&-1024 != 55296 {
		d = s
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fl != 92 {
		d = s
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I <= e {
		R = I
		goto l
	}
	dr = 1
	bx = e + dr
	ds = base.B2i32(I <= bx)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(by+e<<(uint(dr)%32)))))
	if base.B2i32(ds|base.B2i32(dt&64512 != 55296) == 0)|base.B2i32(dt != 117) != 0 {
		R = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bx
	if ds == 0 {
		goto aH
	}
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I + 1
m:
	dw = 0
	Z = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dx = 1
	k = c + dx
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dy = fq | base.B2i32(fr&144 != dw)
	if dy&dx != 0 {
		goto aI
	}
	bD = t - 48
	if 10 <= uint32(bD) {
		goto aJ
	}
	dM = bD
aK:
	if c <= J {
		goto aL
	}
	if uint32(ab) <= uint32(Z) {
		goto aM
	}
	dR = 1
	if aa&dR != 0 {
		v = t
		w = J
		L = dR
		goto n
	}
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	dS = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dS
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dT
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dT)
	dU = -1
	if 65535 < uint32(t) {
		goto aN
	}
	dV = dU
aO:
	if t == 2097152 {
		goto aP
	}
	dW = dV
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dW + J
	v = dS
	w = c
	L = 1
n:
	bE = v - 48
	if 10 <= uint32(bE) {
		goto aR
	}
	dY = bE
aS:
	if c <= w {
		goto aT
	}
	if uint32(ab) <= uint32(Z) {
		goto aU
	}
	if L&1 != 0 {
		goto aV
	}
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	d3 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d3
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bF)
	d4 = -1
	if 65535 < uint32(v) {
		goto aW
	}
	d5 = d4
aX:
	if v == 2097152 {
		goto aY
	}
	d6 = d5
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d6 + w
	x = c
	N = bF
	y = d3
o:
	bG = y - 48
	if 10 <= uint32(bG) {
		goto a0
	}
	d8 = bG
a1:
	if c <= x {
		goto a2
	}
	if uint32(ab) <= uint32(Z) {
		goto a3
	}
	if N&1 != 0 {
		goto a4
	}
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	ed = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ed
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bH)
	ee = -1
	if 65535 < uint32(y) {
		goto a5
	}
	ef = ee
a6:
	if y == 2097152 {
		goto a7
	}
	eg = ef
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eg + x
	O = ed
	P = c
	aA = bH
p:
	bI = O - 48
	if 10 <= uint32(bI) {
		goto a9
	}
	ei = bI
ba:
	a4 = ei + (d8+(dM<<4+dY)<<4)<<4
	if c <= P {
		goto bb
	}
	if uint32(ab) <= uint32(Z) {
		goto bc
	}
	if aA&1 != 0 {
		aB = a4
		goto e
	}
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ek
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ek)
	el = -1
	if 65535 < uint32(O) {
		goto bd
	}
	em = el
be:
	if O == 2097152 {
		goto bf
	}
	en = em
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = en + P
	aB = a4
e:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aB
	ey = 1
bh:
	a7 = ey
q:
	if a7 == 0 {
		goto z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ez&-1024 != 56320 {
		goto z
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ez + fF<<10&67107840 - 56613888
	d = s
	goto a
G:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if eL&1 == 0 {
		goto x
	}
	goto H
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	eY = base.B2i32(S < A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eY)
	if S < A {
		goto bi
	}
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A + 1
	d = cn
	goto a
I:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(bM) {
		goto bj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bO = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ba+g<<(uint(bO)%32)))))
	aG = g + bO
	if base.B2i32(aF&64512 != 55296)|base.B2i32(i <= aG) != 0 {
		T = aF
		ae = aG
		goto A
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(ba+aG<<1))))
	if bP&64512 != 56320 {
		T = aF
		ae = aG
		goto A
	}
	T = aF<<10 + bP - 56613888
	ae = g + 2
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ae
	bb = T - 48
	if 10 <= uint32(bb) {
		be = T
		bR = ae
		bS = bb
		goto L
	}
	bU = T
	bV = ae
	bW = bb
	bf = ba
	bX = bM
	goto M
bj:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eM != 0 {
		bQ = g
		bd = 123
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bN)
	bc = i
	goto J
B:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto y
bk:
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(b5)
	b6 = -1
	if 65535 < uint32(af) {
		goto bl
	}
	b7 = b6
bm:
	if af == 2097152 {
		goto bn
	}
	b8 = b7
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b8 + z
	b9 = i
	goto B
O:
	b9 = i + 1
	goto B
P:
	if bg&1 == 0 {
		goto bk
	}
	bi = af
	b2 = z
	b3 = 1
	goto R
Q:
	ai = ag
	aj = ah
	goto g
S:
	b4 = bj | 32
	if 5 < uint32(b4-49) {
		goto y
	}
	bk = b4 - 39
	goto T
bl:
	b7 = -2
	goto bm
bn:
	b8 = b6
	goto bo
U:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(eS) {
		goto bp
	}
	aI = 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cb = 0
	aJ = al + aI
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cc+al<<(uint(aI)%32)))))
	if base.B2i32((eV|base.B2i32(eW&144 != cb))&aI == cb)|base.B2i32(ak <= aJ)|base.B2i32(aK&64512 != 55296) != 0 {
		bl = aJ
		bm = aK
		goto C
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc+aJ<<1))))
	if cd&64512 != 56320 {
		bl = aJ
		bm = aK
		goto C
	}
	bl = al + 2
	bm = aK<<10 + cd - 56613888
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bl
	d = aI
	goto a
bp:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eT == 0 {
		eU = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eU)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		aH = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aH)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al - aH
		d = aH
		goto a
	}
	d = 1
	goto a
bi:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(eZ) {
		goto bq
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ck+S<<1))))
	if A <= g {
		aM = am
		aN = g
		goto r
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cl = 0
	if base.B2i32((e1|base.B2i32(e2&144 != cl))&1 == cl)|base.B2i32(am&64512 != 55296) != 0 {
		aM = am
		aN = g
		goto r
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(ck+g<<1))))
	if cm&64512 != 56320 {
		aM = am
		aN = g
		goto r
	}
	aM = am<<10 + cm - 56613888
	aN = g + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aN
	d = 0
	goto a
bq:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e0 != 0 {
		goto br
	}
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cg
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cg)
	ch = -1
	if 65535 < uint32(aL) {
		goto bs
	}
	ci = ch
bt:
	if aL == 2097152 {
		goto bu
	}
	cj = ci
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cj + S
	d = cf
	goto a
br:
	d = 0
	goto a
bs:
	ci = -2
	goto bt
bu:
	cj = ch
	goto bv
b:
	dg = -1
	if 65535 < uint32(l) {
		goto bw
	}
	dh = dg
bx:
	if l == 2097152 {
		goto by
	}
	di = dh
bz:
	H = di + B
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	fg = base.B2i32(H < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fg)
	if H < b {
		goto bA
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aW = dp
	goto k
V:
	cr = 4
	X = l
	C = B
	an = V
	aO = V
	cs = co
bB:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bn = X - 48
	if 10 <= uint32(bn) {
		goto bC
	}
	cu = bn
bD:
	if C < b {
		goto bE
	}
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	cA = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	aP = cA
	aQ = j
	aR = an
	aS = aO
s:
	cB = cu + cs<<4
	cC = cr - 1
	if cC != 0 {
		cr = cC
		X = aP
		C = aQ
		an = aR
		aO = aS
		cs = cB
		goto bB
	}
	at = cB
	goto d
bC:
	ct = bn | 32
	if 6 <= uint32(ct-49) {
		Y = X
		au = an
		goto b
	}
	cu = ct - 39
	goto bD
bE:
	if uint32(U) < uint32(W) {
		goto bF
	}
	cy = 1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(n+C<<(uint(cy)%32)))))
	ap = C + cy
	if b <= ap {
		goto bG
	}
	if ao&64512 != 55296 {
		aq = ao
		ar = ap
		goto t
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(n+ap<<1))))
	if cz&64512 != 56320 {
		aq = ao
		ar = ap
		goto t
	}
	aq = ao<<10 + cz - 56613888
	ar = C + 2
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	aP = aq
	aQ = ar
	aR = an
	aS = aO
	goto s
bF:
	if aO&1 != 0 {
		goto bH
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bo)
	cv = -1
	if 65535 < uint32(X) {
		goto bI
	}
	cw = cv
bJ:
	if X == 2097152 {
		goto bK
	}
	cx = cw
bL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cx + C
	aP = 2097152
	aQ = b
	aR = bo
	aS = 1
	goto s
bH:
	aP = X
	aQ = C
	aR = an
	aS = 1
	goto s
bI:
	cw = -2
	goto bJ
bK:
	cx = cv
	goto bL
bG:
	aq = ao
	ar = ap
	goto t
W:
	cD = bp | 32
	if 5 < uint32(cD-49) {
		Y = l
		au = V
		goto b
	}
	cE = cD - 39
	goto X
Y:
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	cF = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF
	o = cF
	p = j
	D = V
	goto h
Z:
	cG = 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(n+B<<(uint(cG)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cH
	cI = B + cG
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cI
	o = cH
	p = cI
	D = V
	goto h
aa:
	cN = -2
	goto ab
ac:
	cO = cM
	goto ad
ae:
	cP = bq | 32
	if 5 < uint32(cP-49) {
		Y = o
		au = D
		goto b
	}
	cQ = cP - 39
	goto af
ag:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	cR = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cR
	q = j
	E = D
	r = cR
	goto i
ah:
	cS = 1
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(n+p<<(uint(cS)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cT
	cU = p + cS
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cU
	q = cU
	E = D
	r = cT
	goto i
ai:
	q = p
	E = 1
	r = o
	goto i
aj:
	cX = -2
	goto ak
al:
	cY = cW
	goto am
an:
	cZ = bs | 32
	if !(5 < uint32(cZ-49)) {
		c0 = cZ - 39
		goto ao
	}
	Y = r
	au = E
	goto b
ap:
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	c1 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c1
	F = c1
	G = j
	as = E
	goto j
aq:
	c2 = 1
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(n+q<<(uint(c2)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c3
	c4 = q + c2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c4
	F = c3
	G = c4
	as = E
	goto j
ar:
	F = r
	G = q
	as = 1
	goto j
as:
	c7 = -2
	goto at
au:
	c8 = c6
	goto av
aw:
	c9 = bu | 32
	if 5 < uint32(c9-49) {
		Y = F
		au = as
		goto b
	}
	da = c9 - 39
	goto ax
ay:
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	at = aT
	goto d
az:
	db = 1
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(n+G<<(uint(db)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fe
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G + db
	at = aT
	goto d
aA:
	de = -2
	goto aB
aC:
	df = dd
	goto aD
bw:
	dh = -2
	goto bx
by:
	di = dg
	goto bz
bA:
	if uint32(U) < uint32(W) {
		goto bM
	}
	dn = 1
	aU = H + dn
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(n+H<<(uint(dn)%32)))))
	if base.B2i32(cq&base.B2i32(aU < b) == 0)|base.B2i32(aV&64512 != 55296) != 0 {
		bv = aV
		bw = aU
		goto D
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(n+aU<<1))))
	if do&64512 != 56320 {
		bv = aV
		bw = aU
		goto D
	}
	bv = aV<<10 + do - 56613888
	bw = H + 2
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bw
	aW = 0
	goto k
bM:
	if au&1 != 0 {
		dq = 0
		goto aE
	}
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dj
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dj)
	dk = -1
	if 65535 < uint32(Y) {
		goto bN
	}
	dl = dk
bO:
	if Y == 2097152 {
		goto bP
	}
	dm = dl
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dm + H
	aW = 0
	goto k
bN:
	dl = -2
	goto bO
bP:
	dm = dk
	goto bQ
aF:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if fj&1 == 0 {
		d = s
		goto a
	}
	goto aG
l:
	aD = e - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aD
	fH = base.B2i32(aD < R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fH)
	if aD < R {
		goto bR
	}
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fN)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = R + 1
	d = s
	goto a
aH:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(fm) {
		goto bS
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(by+bx<<1))))
	aY = e + 2
	if base.B2i32(aX&64512 != 55296)|base.B2i32(I <= aY) != 0 {
		bz = aX
		bA = aY
		goto E
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(by+aY<<1))))
	if dv&64512 != 56320 {
		bz = aX
		bA = aY
		goto E
	}
	bz = aX<<10 + dv - 56613888
	bA = e + 3
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bA
	goto m
bS:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fn != 0 {
		goto m
	}
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(du)
	goto m
z:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = fG
	goto l
c:
	eo = -1
	if 65535 < uint32(t) {
		goto bT
	}
	ep = eo
bU:
	if t == 2097152 {
		goto bV
	}
	eq = ep
bW:
	Q = eq + J
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q
	fD = base.B2i32(Q < c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fD)
	if Q < c {
		goto bX
	}
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	a7 = ex
	goto q
aI:
	dz = 4
	ac = t
	K = J
	av = aa
	aZ = aa
	dA = dw
bY:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bB = ac - 48
	if 10 <= uint32(bB) {
		goto bZ
	}
	dC = bB
b0:
	if K < c {
		goto b1
	}
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	dI = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dI
	a0 = dI
	a1 = k
	a2 = av
	a3 = aZ
u:
	dJ = dC + dA<<4
	dK = dz - 1
	if dK != 0 {
		dz = dK
		ac = a0
		K = a1
		av = a2
		aZ = a3
		dA = dJ
		goto bY
	}
	aB = dJ
	goto e
bZ:
	dB = bB | 32
	if 6 <= uint32(dB-49) {
		ad = ac
		aC = av
		goto c
	}
	dC = dB - 39
	goto b0
b1:
	if uint32(Z) < uint32(ab) {
		goto b2
	}
	dG = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(u+K<<(uint(dG)%32)))))
	ax = K + dG
	if c <= ax {
		goto b3
	}
	if aw&64512 != 55296 {
		ay = aw
		az = ax
		goto v
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(u+ax<<1))))
	if dH&64512 != 56320 {
		ay = aw
		az = ax
		goto v
	}
	ay = aw<<10 + dH - 56613888
	az = K + 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	a0 = ay
	a1 = az
	a2 = av
	a3 = aZ
	goto u
b2:
	if aZ&1 != 0 {
		goto b4
	}
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fs)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bC)
	dD = -1
	if 65535 < uint32(ac) {
		goto b5
	}
	dE = dD
b6:
	if ac == 2097152 {
		goto b7
	}
	dF = dE
b8:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dF + K
	a0 = 2097152
	a1 = c
	a2 = bC
	a3 = 1
	goto u
b4:
	a0 = ac
	a1 = K
	a2 = av
	a3 = 1
	goto u
b5:
	dE = -2
	goto b6
b7:
	dF = dD
	goto b8
b3:
	ay = aw
	az = ax
	goto v
aJ:
	dL = bD | 32
	if 5 < uint32(dL-49) {
		ad = t
		aC = aa
		goto c
	}
	dM = dL - 39
	goto aK
aL:
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	dN = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dN
	v = dN
	w = k
	L = aa
	goto n
aM:
	dO = 1
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(u+J<<(uint(dO)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dP
	dQ = J + dO
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dQ
	v = dP
	w = dQ
	L = aa
	goto n
aN:
	dV = -2
	goto aO
aP:
	dW = dU
	goto aQ
aR:
	dX = bE | 32
	if 5 < uint32(dX-49) {
		ad = v
		aC = L
		goto c
	}
	dY = dX - 39
	goto aS
aT:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	dZ = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dZ
	x = k
	N = L
	y = dZ
	goto o
aU:
	d0 = 1
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(u+w<<(uint(d0)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d1
	d2 = w + d0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d2
	x = d2
	N = L
	y = d1
	goto o
aV:
	x = w
	N = 1
	y = v
	goto o
aW:
	d5 = -2
	goto aX
aY:
	d6 = d4
	goto aZ
a0:
	d7 = bG | 32
	if !(5 < uint32(d7-49)) {
		d8 = d7 - 39
		goto a1
	}
	ad = y
	aC = N
	goto c
a2:
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fy)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	d9 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d9
	O = d9
	P = k
	aA = N
	goto p
a3:
	ea = 1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(u+x<<(uint(ea)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eb
	ec = x + ea
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ec
	O = eb
	P = ec
	aA = N
	goto p
a4:
	O = y
	P = x
	aA = 1
	goto p
a5:
	ef = -2
	goto a6
a7:
	eg = ee
	goto a8
a9:
	eh = bI | 32
	if 5 < uint32(eh-49) {
		ad = O
		aC = aA
		goto c
	}
	ei = eh - 39
	goto ba
bb:
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aB = a4
	goto e
bc:
	ej = 1
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(u+P<<(uint(ej)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P + ej
	aB = a4
	goto e
bd:
	em = -2
	goto be
bf:
	en = el
	goto bg
bT:
	ep = -2
	goto bU
bV:
	eq = eo
	goto bW
bX:
	if uint32(Z) < uint32(ab) {
		goto b9
	}
	ev = 1
	a5 = Q + ev
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(u+Q<<(uint(ev)%32)))))
	if base.B2i32(dy&base.B2i32(a5 < c) == 0)|base.B2i32(a6&64512 != 55296) != 0 {
		bJ = a6
		bK = a5
		goto F
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(u+a5<<1))))
	if ew&64512 != 56320 {
		bJ = a6
		bK = a5
		goto F
	}
	bJ = a6<<10 + ew - 56613888
	bK = Q + 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bK
	a7 = 0
	goto q
b9:
	if aC&1 != 0 {
		ey = 0
		goto bh
	}
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	er = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = er
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(er)
	es = -1
	if 65535 < uint32(ad) {
		goto ca
	}
	et = es
cb:
	if ad == 2097152 {
		goto cc
	}
	eu = et
cd:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eu + Q
	a7 = 0
	goto q
ca:
	et = -2
	goto cb
cc:
	eu = es
	goto cd
bR:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(fI) {
		goto ce
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(eF+aD<<1))))
	if R <= e {
		a8 = e
		a9 = aE
		goto w
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eG = 0
	if base.B2i32((fL|base.B2i32(fM&144 != eG))&1 == eG)|base.B2i32(aE&64512 != 55296) != 0 {
		a8 = e
		a9 = aE
		goto w
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eF+e<<1))))
	if eH&64512 != 56320 {
		a8 = e
		a9 = aE
		goto w
	}
	a8 = e + 1
	a9 = aE<<10 + eH - 56613888
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a8
	d = s
	goto a
ce:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fJ != 0 {
		d = s
		goto a
	}
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eA
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eA)
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fK)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = R
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	eC = -1
	if 65535 < uint32(eB) {
		goto cf
	}
	eD = eC
cg:
	if eB == 2097152 {
		goto ch
	}
	eE = eD
ci:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eE + aD
	d = s
	goto a
cf:
	eD = -2
	goto cg
ch:
	eE = eC
	goto ci
}
func Fn5221(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var av, E, F, G, e, s, H, i, j, I, J, K, L, d, t, aw int32
	var N, g, O, ax, P, Q, f, ay, az, b, aA, R, aB, u, S, v int32
	var aC, aD, aE, w, aF, aG, k, aH, aI, T, aJ, aK, aL, l, aM, U int32
	var x, aN, aO, y, V, z, aP, aQ, aR, A, aS, aT, n, aU, aV, W int32
	var aW, o, aX, aY, aZ, a0, B, C, a1, a2, X, Y, p, a3, Z, aa int32
	var ab, ac, ad, ae, a4, a5, a6, a7, a8, af, ag, a9, ba, D, bb, bc int32
	var h, ah, ai, aj, bd, ak, al, be, bf, bg, bh, bi, bj, bk, bl, am int32
	var an, ao, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, q, r, ap, aq, ar, bD, bE, bF, bG, as int32
	var bH, bI, bJ, bK, bL, bM, at, au, bN, bO, bP int64
	av = *(*int32)(unsafe.Add(a, uint32(l3)+272))
	E = 3
	F = av << (uint(E) % 32)
	G = base.I32_wrap_i64(l0) << (uint(E) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	s = e + F + G - 8
	H = base.B2i32(F != 0-G) & base.B2i32(uint32(e) < uint32(s))
	if H != 0 {
		goto g
	}
h:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = L
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(e-8))) = 4294967296
	N = 12
	g = e - N
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 48
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	O = e - 16
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	ax = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(ax)+36)) = g
	P = *(*int32)(unsafe.Add(a, uint32(d)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = O
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	az = m.G0
	b = az - 480
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aA + L
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+92))
	if aB == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = aL
c:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if aM&32 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if x == 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+68)))
	if aN != 1 {
		goto a
	}
	aO = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+68)) = uint8(aO)
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+60))
	V = y & 3
	if 2 <= uint32(V) {
		goto j
	}
	A = y & -4
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if aS&1 != 0 {
		goto k
	}
	n = A
l:
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if aU&1 != 0 {
		goto m
	}
	W = n
n:
	aW = *(*int32)(unsafe.Add(a, uint32(W+32)))
	o = aW
d:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 464
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = o
	aZ = *(*int32)(unsafe.Add(a, uint32(o+52)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	B = aY + a0 + 33
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	m.StepsLeft = c - 1
	Fn4321(m, d, l2, 8590586, b)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b + 448
	X = C & 254
	if X == 134 {
		goto o
	}
	Y = 3
p:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 25412120
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = e
	p = d + 52
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Z = b + 424
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	aa = b + 408
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = p
	bL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aa
	if X == 134 {
		goto q
	}
	at = -532575944704
r:
	ab = b + 416
	ac = b + 432
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 392
	m.StepsLeft = c - 1
	Fn4323(m, d, f, l2)
	a = m.M
	c = m.StepsLeft
	ad = b + 384
	if C&253 == 125 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+400))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if a5&4 != 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if a6&3 == 2 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if a7&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 364
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	ag = 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ag))))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+68))
	D = b + ag
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = D | 4
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 68
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	au = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = au
	bc = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(bc)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ah)
	ai = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h
	aj = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 4294967296
	bd = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 472
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4294902784
	ak = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ak
	al = a9 & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(base.B2i32(af|al == h))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 372
	m.StepsLeft = c - 1
	be = Fn4880(m, D)
	a = m.M
	c = m.StepsLeft
	if be == h {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+472))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+478)) = uint16(bi)
	m.StepsLeft = c - 1
	bj = Fn4344(m, d, D, bh, bg, bf, l2, 1, b+478)
	a = m.M
	c = m.StepsLeft
	if bj != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535128, 0)
	a = m.M
	c = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	am = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ak != am {
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj != an {
		goto v
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ai != ao {
		goto x
	}
y:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
b:
	m.StepsLeft = c - 1
	bq = Fn5182(m, d, B, ab, ac, b+400, ad, ay+72)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+424))
	by = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+464))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	m.G0 = b + 480
	if bq == 0 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(bG)+60)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bP = *(*int64)(unsafe.Add(a, uint32(as)+72))
	*(*int64)(unsafe.Add(a, uint32(as)+72)) = -523986010112
	m.StepsLeft = c
	return bP
g:
	i = s
	j = e
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bH = *(*int64)(unsafe.Add(a, uint32(j)))
	bI = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bI
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	I = 8
	J = j + I
	K = i - I
	if uint32(J) < uint32(K) {
		i = K
		j = J
		goto A
	}
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)+60))
	S = u & 3
	if 2 <= uint32(S) {
		goto B
	}
	w = u & -4
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if aF&1 != 0 {
		goto C
	}
	k = w
D:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if aH&1 != 0 {
		goto E
	}
	T = k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(T+32)))
	l = aJ
	goto c
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if S == 3 {
		goto G
	}
	v = u & -4
	aC = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aD&1 == aC {
		l = v
		goto c
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	l = aE & -8
	goto c
C:
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	k = aG & -8
	goto D
E:
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	T = aI & -8
	goto F
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if V == 3 {
		goto H
	}
	z = y & -4
	aP = 0
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if aQ&1 == aP {
		o = z
		goto d
	}
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	o = aR & -8
	goto d
k:
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	n = aT & -8
	goto l
m:
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	W = aV & -8
	goto n
o:
	Y = 4
	goto p
q:
	bM = *(*int64)(unsafe.Add(a, uint32(e)+24))
	at = bM
	goto r
e:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bl = bk + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(bl)
	goto s
t:
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	goto u
v:
	m.StepsLeft = c - 1
	Fn1062(m, an)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	if H != 0 {
		goto I
	}
f:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(bE)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
I:
	q = e
	r = s
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = *(*int64)(unsafe.Add(a, uint32(q)))
	bO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bO
	*(*int64)(unsafe.Add(a, uint32(r))) = bN
	ap = 8
	aq = q + ap
	ar = r - ap
	if uint32(aq) < uint32(ar) {
		q = aq
		r = ar
		goto J
	}
	goto f
	goto f
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dE, e, ag, dF, dG, dH, dI, dJ, bk, I, bl, dK, dL, bm, dM, r int32
	var bn, bo, ah, bp, bq, br, bs, bt, dN, bu, bv, dO, bw, dP, ai, bx int32
	var k, by, dQ, c, J, dR, bz, bA, bB, aj, ak, dS, bC, al, h, K int32
	var f, dT, L, dU, bD, bE, dV, dW, dX, am, l, dY, bF, bG, dZ, bH int32
	var bI, d0, bJ, bK, bL, bM, an, d1, bN, s, d2, d3, bO, N, O, d4 int32
	var d5, d6, ao, bP, d7, d8, bQ, ap, aq, d9, ea, n, ar, eb, bR, as int32
	var bS, bT, at, bU, P, au, bV, ec, bW, bX, av, bY, bZ, aw, ax, ed int32
	var b0, ay, az, aA, aB, b1, b2, aC, b3, aD, ee, b4, b5, aE, aF, ef int32
	var b6, b7, eg, eh, b8, ei, ej, ek, el, em, aG, b9, en, eo, ca, ep int32
	var d, Q, t, eq, aH, cb, er, es, cc, i, et, cd, eu, ce, aI, ev int32
	var ew, ex, ey, ez, eA, eB, eC, R, aJ, eD, eE, cf, j, aK, eF, cg int32
	var u, v, S, ch, o, ci, cj, ck, cl, aL, w, T, eG, eH, eI, eJ int32
	var x, cm, eK, aM, y, cn, co, U, cp, cq, cr, cs, z, aN, ct, cu int32
	var aO, aP, cv, aQ, A, cw, cx, aR, cy, cz, p, eL, cA, B, g, C int32
	var cB, aS, aT, q, cC, cD, cE, aU, cF, cG, D, aV, cH, cI, aW, cJ int32
	var cK, aX, E, cL, cM, cN, cO, cP, cQ, cR, cS, eM, cT, aY, cU, V int32
	var aZ, eN, cV, eO, W, X, cW, cX, Y, eP, a0, cY, a1, a2, cZ, c0 int32
	var c1, c2, a3, c3, a4, c4, a5, Z, c5, c6, aa, eQ, a6, c7, a7, a8 int32
	var c8, c9, da, db, ab, a9, ba, dc, dd, bb, eR, bc, eS, de, ac, df int32
	var dg, eT, eU, ad, ae, eV, eW, bd, eX, dh, eY, be, af, di, eZ, dj int32
	var F, dk, e0, e1, e2, dl, e3, bf, bg, G, dm, dn, bh, do, dp, dq int32
	var dr, ds, e4, dt, du, e5, dv, e6, bi, dw, dx, e7, e8, bj, H int32
	var e9, dy, fa, fb, fc, dz, dA, dB, dC, dD int64
	_, _, _, _ = d8, eo, eP, eQ
	dE = m.G0
	e = dE - 48
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	switch dF {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	k = l2 - 1
	by = 255
	if uint32(k&by) < uint32((l2^k)&by) {
		goto y
	}
	ep = m.G0
	d = ep - 48
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if t != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 48
	m.StepsLeft = b
	return H
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	bk = dJ & 8
	I = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 0 <= I {
		goto A
	}
	if bk != 0 {
		goto B
	}
	bm = e
C:
	m.StepsLeft = b - 1
	Fn1797(m, e+40, bm, e+33, I, l2)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	r = dM - e
	if uint32(r) <= 2 {
		goto D
	}
	if uint32(r) < 1073741823 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dN + bu
	bv = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bv)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dO - bu
	bx = bv
E:
	H = bx
	goto c
w:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[67])))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[68])))
	H = dI
	goto c
A:
	if bk != 0 {
		goto F
	}
	bl = I
G:
	m.StepsLeft = b - 1
	dK = Fn1791(m, l0, bl, l2)
	a = m.M
	b = m.StepsLeft
	H = dK
	goto c
F:
	bl = 0 - I
	goto G
B:
	dL = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dL)
	bm = e | 1
	goto C
f:
	bx = ai
	goto E
a:
	m.StepsLeft = b - 1
	dP = Fn5977(m, l0, e, r, 0)
	a = m.M
	b = m.StepsLeft
	ai = dP
	goto f
H:
	bw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[69])))
	if bw != 0 {
		ai = bw
		goto f
	}
	goto a
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[67])))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 1 {
		goto I
	}
	if base.I32_extend8_s(ah) < 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[70]))))
	if bp == 255 {
		goto a
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if bq < 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[70]))))
	if br == 255 {
		goto a
	}
	bs = bo + bp<<8 + br<<2
J:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto a
	}
	ai = bt
	goto f
I:
	bs = bo + ah<<2 + 16384
	goto J
y:
	dQ = m.G0
	c = dQ - 48
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(J)))
	bz = 8
	bA = dR & bz
	bB = 3
	aj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ak = aj - 1
	dS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(aj) < uint32(bB) {
		goto K
	}
	bC = dS
L:
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2+bC)))
	h = base.I32_ctz(l2)
	e9 = base.I64_div_u_s(base.I64_extend_i32_u(aj<<5-base.I32_clz(al))-1, base.I64_extend_i32_u(h))
	K = int32(uint32(bA)>>(uint(bB)%32)) + base.I32_wrap_i64(e9)
	f = K + 1
	if uint32(f) < 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608036
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380888
	ei = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch ek - 2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
m:
	m.G0 = c + 48
	H = b8
	goto c
n:
	aD = b2 - 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(b3)|int64(al<<(uint(aC)%32)))&k)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(n+aD))) = uint8(ee)
	b4 = int32(uint32(al) >> (uint(h-aC) % 32))
	if b4 != 0 {
		goto P
	}
	b7 = aD
Q:
	if bA != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	eh = Fn5992(m, c, l0, f)
	a = m.M
	b = m.StepsLeft
	b8 = eh
	goto l
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bC = J + bz
	goto L
M:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 28
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dT
	if uint32(f) < 25 {
		ap = 1
		goto o
	}
	if 1073741823 <= uint32(f) {
		goto U
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1308)))
	if dX != 1 {
		goto d
	}
	am = (K + 8) & 2147483640
	if 1024 < uint32(am) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = bF + am
	if uint32(dY) < uint32(bG) {
		goto V
	}
	bJ = bF
	bK = bG
W:
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	N = bJ
	O = 1
g:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch d4 - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	ap = 1
o:
	aq = ap
q:
	if aq == 0 {
		b8 = L
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ea != 0 {
		goto Z
	}
	n = c
aa:
	if ak == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if uint32(bR) < 3 {
		goto ac
	}
	as = eb
ad:
	if as != 0 {
		goto ae
	}
	bS = 4
af:
	bT = f
	at = 0
	bU = L
	P = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == bR {
		goto T
	}
	au = bT - 1
	bV = *(*int32)(unsafe.Add(a, uint32(bS+P<<2)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(bU)|int64(bV<<(uint(at)%32)))&k)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(n+au))) = uint8(ec)
	bW = h - at
	bX = int32(uint32(bV) >> (uint(bW) % 32))
	av = 32 - bW
	if uint32(h) <= uint32(av) {
		goto ah
	}
	az = au
	aA = av
	aB = bX
ai:
	b1 = P + 1
	if ak != b1 {
		bT = az
		at = aA
		bU = aB
		P = b1
		goto ag
	}
	b2 = az
	aC = aA
	b3 = aB
	goto n
U:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dU + bD
	bE = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bE)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dV - bD
	aq = bE
	goto q
d:
	if uint32(f) <= 513 {
		goto aj
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, K+10)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	d2 = 1
	d3 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(d2))
	bO = s + 8
	*(*uint8)(unsafe.Add(a, uint32(bO+f))) = uint8(d3)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K + 2
	N = bO
	O = 3
	goto g
V:
	m.StepsLeft = b - 1
	dZ = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if dZ != 99 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	bI = bH + am
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(d0) < uint32(bI) {
		goto d
	}
	bJ = bH
	bK = bI
	goto W
aj:
	bL = 2
	m.StepsLeft = b - 1
	bM = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		N = bM
		O = bL
		goto g
	}
	an = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bN = Fn5610(m, d1, an, f, an, l0)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		N = bN
		O = bL
		goto g
	}
	ap = an
	goto o
ak:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto p
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ao = d6 - 8
	bP = 1
	d7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ao))), base.Ui32(bP)))
	if d7 != bP {
		goto p
	}
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	bQ = ao
	goto r
X:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bQ = d5
	goto r
Z:
	n = d9
	goto aa
ab:
	b2 = f
	aC = 0
	b3 = L
	goto n
ac:
	as = ar + 8
	goto ad
ae:
	bS = as
	goto af
ah:
	bY = au
	bZ = av
	aw = bX
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bY - 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(k&aw)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(ax+n))) = uint8(ed)
	b0 = int32(uint32(aw) >> (uint(h) % 32))
	ay = bZ - h
	if uint32(h) <= uint32(ay) {
		bY = ax
		bZ = ay
		aw = b0
		goto al
	}
	az = ax
	aA = ay
	aB = b0
	goto ai
P:
	b5 = aD
	aE = b4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = b5 - 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(k&aE)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(aF+n))) = uint8(ef)
	b6 = int32(uint32(aE) >> (uint(h) % 32))
	if b6 != 0 {
		b5 = aF
		aE = b6
		goto am
	}
	b7 = aF
	goto Q
R:
	eg = 45
	*(*uint8)(unsafe.Add(a, uint32(b7+n-1))) = uint8(eg)
	goto S
s:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto m
O:
	em = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aG = em - 8
	b9 = 1
	en = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aG))), base.Ui32(b9)))
	if en != b9 {
		goto m
	}
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	ca = aG
	goto s
N:
	el = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = el
	goto s
an:
	H = bj
	goto c
ao:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(t) < 3 {
		goto ap
	}
	aH = eq
aq:
	if aH != 0 {
		goto ar
	}
	cb = 4
as:
	er = *(*int32)(unsafe.Add(a, uint32(t<<2+cb-4)))
	dy = 1
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[72]))))
	fb = base.I64_div_u_s(base.I64_extend_i32_u(t<<5-base.I32_clz(er))<<5-dy, fa-dy)
	es = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = 1
	i = base.I32_wrap_i64(fb) + int32(uint32(es)>>3)&cc + cc
	if 1073741823 <= uint32(i) {
		goto at
	}
	m.StepsLeft = b - 1
	ce = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto au
	}
	cf = t
	j = ce
av:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 32
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eF
	cg = l2 << 3
	u = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[73])))
	v = base.I32_clz(u)
	S = u << (uint(v) % 32)
	ch = S & 65535
	o = int32(uint32(S) >> 16)
	ci = 2
	cj = j - ci
	ck = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[74]))))
	aL = i
	w = aK
	T = cf - ck
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto ax
	}
	x = T + 1
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(cm) < uint32(x) {
		goto ao
	}
	eK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(cm) < 3 {
		goto ay
	}
	aM = eK
az:
	if aM != 0 {
		goto aA
	}
	y = 4
aB:
	if uint32(x) <= 1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = y
	fc = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fc
	dz = base.I64_extend_i32_u(x) | base.I64_extend_i32_u(y)<<32
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dz
	*(*int64)(unsafe.Add(a, uint32(d))) = dz
	cz = d + 8
	p = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1 < uint32(p) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8595808
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 48
	goto an
ap:
	aH = Q + 8
	goto aq
ar:
	cb = aH
	goto as
at:
	if l0 != 0 {
		goto aE
	}
aF:
	bj = 0
	goto h
aE:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = et + cd
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eu - cd
	goto aF
au:
	aI = 0
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew+172)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+968))
	if ez != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, ev+832)
	a = m.M
	b = m.StepsLeft
	switch aI {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if aJ == 0 {
		bj = aI
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	cf = eE
	j = aJ
	goto av
t:
	goto aJ
i:
	aJ = 0
	goto t
j:
	if R != 0 {
		aJ = R
		goto t
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
aG:
	m.StepsLeft = b - 1
	eC = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	R = eC
	goto j
aI:
	m.StepsLeft = b - 1
	eB = Fn1064(m, aI, i)
	a = m.M
	b = m.StepsLeft
	R = eB
	goto j
aH:
	m.StepsLeft = b - 1
	eA = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	R = eA
	goto j
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	bj = dx
	goto h
aK:
	dx = 0
	goto u
aL:
	eY = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = ad
	af = eY
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = base.I32_div_u_s(af, l2)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(af-di*l2)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(be+(j-1)))) = uint8(eZ)
	dj = be - 1
	if uint32(l2) <= uint32(af) {
		be = dj
		af = di
		goto aM
	}
	F = dj
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = F + 1
	if uint32(dk) < uint32(i) {
		goto aO
	}
aP:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if e2&8 != 0 {
		goto aQ
	}
	bf = F
aR:
	bg = bf + j
	G = i - bf
	if uint32(G) <= 2 {
		goto aS
	}
	if uint32(G) < 1073741823 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e4 + dt
	du = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, du)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e5 - dt
	dw = du
aT:
	dx = dw
	goto u
e:
	if uint32(l2) < uint32(ci) {
		ad = aL
		goto v
	}
	a9 = aL
	ba = ab
	dc = cl & 254
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = a9 + cj
	bb = base.I32_div_u_s(ba, l2)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ba-bb*l2)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(dd+1))) = uint8(eR)
	bc = base.I32_div_u_s(bb, l2)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bb-bc*l2)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(eS)
	de = 2
	ac = a9 - de
	df = dc - de
	if df != 0 {
		a9 = ac
		ba = bc
		dc = df
		goto aU
	}
	if cl&ck == 0 {
		ad = ac
		goto v
	}
	dg = 1
	eT = base.I32_rem_u_s(bc, l2)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+cj+dg))) = uint8(eU)
	ad = ac - dg
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(eW) < 3 {
		goto aV
	}
	bd = eV
aW:
	eX = *(*int32)(unsafe.Add(a, uint32(bd+T<<2)))
	dh = T - base.B2i32(eX == 0)
	if dh != 0 {
		aL = ad
		w = ae
		T = dh
		goto aw
	}
	goto aL
ax:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.StepsLeft = b - 1
	eI = Fn5359(m, l0, l1, u, d+28, d+16, int32(uint32(eH&8)>>3))
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		goto aK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = eJ
	goto e
ay:
	aM = w + 8
	goto az
aA:
	y = aM
	goto aB
aC:
	cn = 0
	if x == cn {
		ab = cn
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if v != 0 {
		goto aX
	}
	U = 0
aY:
	cp = base.I32_div_u_s(U, o)
	cq = co << (uint(v) % 32)
	cr = cq & 65535
	cs = int32(uint32(cq) >> 16)
	z = cp
	aN = U - cp*o
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(z) <= 65535)&base.B2i32(uint32(z*ch) <= uint32(aN<<16|cs)) == 0 {
		goto a0
	}
	aO = z
a1:
	aP = U<<16 | cs - aO*S
	cv = base.I32_div_u_s(aP, o)
	aQ = aP - cv*o
	A = cv
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(A) <= 65535)&base.B2i32(uint32(A*ch) <= uint32(aQ<<16|cr)) == 0 {
		goto a3
	}
	aR = A
a4:
	cy = 16
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + aO<<(uint(cy)%32)
	ab = int32(uint32(aP<<(uint(cy)%32)|cr-aR*S) >> (uint(v) % 32))
	goto e
aX:
	U = int32(uint32(co) >> (uint((aK-v)&31) % 32))
	goto aY
a0:
	ct = z - 1
	cu = aN + o
	if uint32(cu) < 65536 {
		z = ct
		aN = cu
		goto aZ
	}
	aO = ct
	goto a1
a3:
	cw = A - 1
	cx = aQ + o
	if uint32(cx) < 65536 {
		aQ = cx
		A = cw
		goto a2
	}
	aR = cw
	goto a4
a5:
	ab = int32(uint32(db) >> (uint(B) % 32))
	goto e
a6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eL) < uint32(p) {
		goto a6
	}
	cA = 0
	B = base.I32_clz(u)
	g = u << (uint(B) % 32)
	C = base.I32_clz(g)
	if C != 0 {
		goto a7
	}
	cB = cA
a8:
	aS = int32(int64(cB) | int64(int32(int64(g)^int64(int32(-1)))<<(uint(C)%32)))
	aT = g << (uint(C) % 32)
	q = int32(uint32(aT) >> 16)
	cC = base.I32_div_u_s(aS, q)
	cD = aT & 65535
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cE != 0 {
		goto a9
	}
	aU = 4
ba:
	cF = int32(-1) << (uint(C) % 32)
	cG = int32(uint32(cF) >> 16)
	D = cC
	aV = aS - cC*q
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(D) <= 65535)&base.B2i32(uint32(D*cD) <= uint32(aV<<16|cG)) == 0 {
		goto bc
	}
	aW = D
bd:
	cJ = aS<<16 | cG - aW*aT
	cK = base.I32_div_u_s(cJ, q)
	aX = cJ - cK*q
	E = cK
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(E) <= 65535)&base.B2i32(uint32(E*cD) <= uint32(aX<<16|cF&65535)) == 0 {
		goto bf
	}
	cN = E
bg:
	cO = cN + aW<<16
	cP = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if B != 0 {
		goto bh
	}
	c2 = p<<2 - 4
	a3 = cP + c2
	c3 = 0
	a4 = c2 + aU
	c4 = p
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = base.I64_extend_i32_u(c3)
	dD = dC * base.I64_extend_i32_u(cO)
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Z = a5 + base.I32_wrap_i64(dD)
	c5 = base.I32_wrap_i64(int64(uint64(dD)>>32) + dC + base.I64_extend_i32_u(base.B2i32(uint32(Z) < uint32(a5))))
	c6 = c5 + 1
	aa = a5 - c6*g
	eQ = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto bj
	}
	a6 = c6
bk:
	if uint32(Z) < uint32(aa) {
		goto bl
	}
	c7 = 0
bm:
	a7 = c7 + aa
	if uint32(g) <= uint32(a7) {
		goto bn
	}
	a8 = a7
	c8 = a6
bo:
	*(*int32)(unsafe.Add(a, uint32(a4))) = c8
	c9 = 4
	da = c4 - 1
	if da != 0 {
		a3 = a3 - c9
		c3 = a8
		a4 = a4 - c9
		c4 = da
		goto bi
	}
	db = a8
bp:
	goto a5
a7:
	cB = int32(base.Ui32(int32(-1)) >> (uint(cA-C) % 32))
	goto a8
a9:
	aU = cE
	goto ba
bc:
	cH = D - 1
	cI = q + aV
	if uint32(cI) < 65536 {
		D = cH
		aV = cI
		goto bb
	}
	aW = cH
	goto bd
bf:
	cL = E - 1
	cM = aX + q
	if uint32(cM) < 65536 {
		aX = cM
		E = cL
		goto be
	}
	cN = cL
	goto bg
bh:
	cQ = p << 2
	cR = cP + cQ
	cS = 4
	eM = *(*int32)(unsafe.Add(a, uint32(cR-cS)))
	cT = 32 - B
	aY = cQ + aU - cS
	cU = int32(uint32(eM) >> (uint(cT) % 32))
	V = cR - 8
	aZ = p
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cV = eN << (uint(B) % 32)
	if aZ != 1 {
		goto br
	}
	W = cV
bs:
	dA = base.I64_extend_i32_u(cU)
	dB = dA * base.I64_extend_i32_u(cO)
	X = W + base.I32_wrap_i64(dB)
	cW = base.I32_wrap_i64(int64(uint64(dB)>>32) + dA + base.I64_extend_i32_u(base.B2i32(uint32(X) < uint32(W))))
	cX = cW + 1
	Y = W - cX*g
	eP = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto bt
	}
	a0 = cX
bu:
	if uint32(X) < uint32(Y) {
		goto bv
	}
	cY = 0
bw:
	a1 = cY + Y
	if uint32(g) <= uint32(a1) {
		goto bx
	}
	a2 = a1
	cZ = a0
by:
	*(*int32)(unsafe.Add(a, uint32(aY))) = cZ
	c0 = 4
	c1 = aZ - 1
	if c1 != 0 {
		aY = aY - c0
		cU = a2
		V = V - c0
		aZ = c1
		goto bq
	}
	db = a2
	goto bp
br:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	W = int32(int64(int32(uint32(eO)>>(uint(cT)%32))) | int64(cV))
	goto bs
bt:
	a0 = cW
	goto bu
bv:
	cY = g
	goto bw
bx:
	a2 = a1 - g
	cZ = a0 + 1
	goto by
bj:
	a6 = c5
	goto bk
bl:
	c7 = g
	goto bm
bn:
	a8 = a7 - g
	c8 = a6 + 1
	goto bo
aV:
	bd = ae + 8
	goto aW
aO:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(F+j))))
	if e0 == 48 {
		F = dk
		goto aN
	}
	goto aP
aQ:
	dl = F - 1
	e3 = 45
	*(*uint8)(unsafe.Add(a, uint32(dl+j))) = uint8(e3)
	bf = dl
	goto aR
k:
	dw = bi
	goto aT
b:
	m.StepsLeft = b - 1
	e6 = Fn5977(m, l0, bg, G, 0)
	a = m.M
	b = m.StepsLeft
	bi = e6
	goto k
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[69])))
	if dv != 0 {
		bi = dv
		goto k
	}
	goto b
aS:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if G == 0 {
		goto bz
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[67])))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if G == 1 {
		goto bA
	}
	if base.I32_extend8_s(bh) < 0 {
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[70]))))
	if do == 255 {
		goto b
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(bg)+1)))
	if dp < 0 {
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[70]))))
	if dq == 255 {
		goto b
	}
	dr = dn + do<<8 + dq<<2
bB:
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ds == 0 {
		goto b
	}
	bi = ds
	goto k
bA:
	dr = dn + bh<<2 + 16384
	goto bB
}
func Fn5882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bG, b, bH, bI, bJ, bK, ag, C, ah, bL, bM, ai, aj, bN, bO, ak int32
	var bP, bQ, r, d, al, bR, s, bS, bT, e, h, bU, bV, am, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, an, b4, ao, ap, aq, b5, b6, ar, b7, as int32
	var at, D, E, b8, f, b9, au, F, av, aw, ax, G, ca, cb, ay, cc int32
	var cd, az, ce, cf, cg, ch, aA, H, ci, cj, ck, aB, cl, cm, aC, aD int32
	var g, cn, co, cp, cq, aE, cr, i, t, I, aF, aG, aH, u, aI, aJ int32
	var J, aK, K, cs, ct, cu, cv, aL, aM, aN, L, N, O, aO, aP, aQ int32
	var cw, P, j, Q, aR, v, aS, aT, R, aU, S, cx, cy, cz, cA, cB int32
	var aV, T, aW, cC, k, cD, aX, aY, cE, U, aZ, a0, a1, cF, a2, a3 int32
	var a4, a5, a6, w, a7, a8, a9, V, ba, bb, bc, W, bd, X, Y, be int32
	var cG, bf, bg, bh, bi, x, cH, bj, bk, bl, bm, bn, y, bo, bp, bq int32
	var Z, br, bs, bt, aa, bu, ab, ac, bv, cI, bw, l, n, cJ, bx, cK int32
	var ad, cL, cM, by, bz, bA, cN, cO, bB, bC, bD, cP, cQ, cR, cS, z int32
	var bE, cT, o, cU, cV, cW, ae, af, cX, cY, A, p, cZ, q, B, bF int64
	_ = ci
	bG = m.G0
	b = bG - 96
	m.G0 = b
	if uint32(l3) < 2 {
		r = l3
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+8)))
	if bI&1 != 0 {
		r = l3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	m.StepsLeft = c - 1
	bK = Fn1423(m, l3, b+40)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ah&1 == 0 {
		goto o
	}
	ak = ag
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	r = ak
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	al = d + 2192
	m.StepsLeft = c - 1
	Fn5888(m, b+56, al, b+40)
	a = m.M
	c = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = *(*int64)(unsafe.Add(a, uint32(bR)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(bT) < 2 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
		goto d
	}
	h = e & -1048576
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if bU == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e-8)))
	am = bV & -4
r:
	bW = *(*int32)(unsafe.Add(a, uint32(am)))
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)+8))))
	if bX != 0 {
		goto s
	}
	an = h - -64
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(e)>>6)&16380-256)))))
	ao = int32(uint32(e) >> 3)
	if int32(uint32(b4)>>(uint(ao)%32))&1 != 0 {
		goto d
	}
	ap = 1
	aq = ao&131071 + ap
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(aq)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(aq)%32))&ap == b5 {
		goto d
	}
	ar = 7
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	as = *(*int32)(unsafe.Add(a, uint32(b7<<2)+uint32(_consts[6])))
	if uint32(ar) <= uint32(as) {
		goto t
	}
	at = as
u:
	D = e | at
	E = 0
	b8 = m.G0
	f = b8 - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(E)
	b9 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b9+172)))
	if au != 0 {
		goto v
	}
	ax = E
w:
	G = D & -1048576
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if ca == 0 {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D&-8-8)))
	ay = cb & -4
y:
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if cd != 1 {
		goto z
	}
	aA = ax
A:
	if aA == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H == 0 {
		goto i
	}
	ci = 8
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	ck = cj - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+8)), uint32(ck))
i:
	m.G0 = f + 16
d:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	z = cl
f:
	m.G0 = b + 96
	m.StepsLeft = c
	return z
j:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	z = 0
	goto f
n:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto j
o:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = 31
	m.StepsLeft = c - 1
	bN = Fn5878(m, l0, b - -64, ah|1, bM, int32(uint32(ai)>>6)&(ai<<27>>(uint(aj)%32))&aj)
	a = m.M
	c = m.StepsLeft
	if bN == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = bO
	goto p
h:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	m.StepsLeft = c - 1
	aC = Fn5879(m, l0, l1, l2, b+52)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	if aC == 0 {
		goto B
	}
	m.StepsLeft = c - 1
	g = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(co))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cp
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cT = *(*int64)(unsafe.Add(a, uint32(cr)+4048))
	if cT != bE {
		goto D
	}
E:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(i) < 2 {
		goto a
	}
	t = d + 2208
	o = *(*int64)(unsafe.Add(a, uint32(d)+2208))
	I = *(*int32)(unsafe.Add(a, uint32(d)+2216))
	if I != 0 {
		goto F
	}
	x = i
	bF = o
G:
	m.StepsLeft = c - 1
	cH = Fn3768(m, t, int32(1)<<(uint(32-base.I32_wrap_i64(bF)&255)%32))
	a = m.M
	c = m.StepsLeft
	if cH == 2 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2208)))
	bk = 32 - bj
	bl = *(*int32)(unsafe.Add(a, uint32(d)+2216))
	bm = int32(uint32(x) >> (uint(bj) % 32))
	bn = 2
	y = bl + bm<<(uint(bn)%32)
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bo) < uint32(bn) {
		goto H
	}
	bq = -1
	Z = 1
	br = y
	bs = bm
	bt = bo
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bt | aa
	bu = *(*int32)(unsafe.Add(a, uint32(d)+2216))
	ab = int32(int64(bq<<(uint(bk)%32))^int64(bq)) & (Z + bs)
	ac = bu + ab<<2
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(aa) < uint32(bv) {
		Z = Z + aa
		br = ac
		bs = ab
		bt = bv
		goto I
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bw = 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu + int32(1)<<(uint(32-cI)%32)<<(uint(bw)%32) + ab<<(uint(bw)%32)
	l = ac
	n = x
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bx
	cK = *(*int32)(unsafe.Add(a, uint32(d)+2220))
	*(*int32)(unsafe.Add(a, uint32(d)+2220)) = cK + 1
	ad = bx
k:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	by = cL
	bz = ad
	bA = cM
J:
	*(*int32)(unsafe.Add(a, uint32(bA))) = by
	cN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = cN
	bC = cO
	bD = bz
K:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	cP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	z = bD
	goto f
q:
	am = h + 32
	goto r
s:
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(bY)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, b0, e, b2)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	z = b3
	goto f
t:
	at = ar
	goto u
v:
	F = *(*int32)(unsafe.Add(a, uint32(au)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	if F != 0 {
		goto L
	}
M:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aw)
	ax = aw
	goto w
L:
	av = 0
	m.StepsLeft = c - 1
	Fn1154(m, F, 8495374, av, f+8, 31, av)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	aB = 0
	m.StepsLeft = c - 1
	Fn10874(m, aB, aB)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = G + 32
	goto y
z:
	az = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(az)+3444))
	if ce == 0 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(az)+3440))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.StepsLeft = c - 1
	Fn3524(m, cg, D)
	a = m.M
	c = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aA = ch
	goto A
B:
	bB = l0
	bC = aD
	bD = 0
	goto K
C:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 16
	by = cn
	bz = 0
	bA = l0 + 20
	goto J
D:
	m.StepsLeft = c - 1
	Fn5888(m, b+56, al, b)
	a = m.M
	c = m.StepsLeft
	goto E
a:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	ad = 0
	goto k
F:
	aF = base.I32_wrap_i64(o) & 255
	aG = int32(uint32(i) >> (uint(aF) % 32))
	aH = 2
	u = I + aG<<(uint(aH)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aI = 32 - aF
	aJ = u + int32(1)<<(uint(aI)%32)<<(uint(aH)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J == 0 {
		goto O
	}
	if J&-2 != i {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if l1 != cs {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if l2 != ct {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if cu != aE {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if l4 != cv {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	q = cV
	B = o
l:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	if base.I32_wrap_i64(q) != 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(bi) <= 1 {
		goto a
	}
	x = bi
	bF = B
	goto G
O:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	q = cU
	B = o
	goto l
b:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aL)
	aM = -1
	cW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aN = u
	L = 1
	N = J
	O = I
	aO = aL
	aP = aG
	ae = cW
	af = o
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = b + 80
	if aO != 0 {
		P = aQ
		j = O
		A = ae
		p = af
		Q = 1
		goto m
	}
	if N == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = N | 1
	cY = *(*int64)(unsafe.Add(a, uint32(d)+2208))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+2216))
	P = b + 88
	j = cw
	A = ae
	p = cY
	Q = 0
m:
	aR = (L + aP) & int32(int64(aM<<(uint(aI)%32))^int64(aM))
	v = j + aR<<2
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	if j != 0 {
		goto S
	}
	aS = 0
T:
	aT = v + aS<<2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R != 0 {
		goto U
	}
	aV = P
V:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	cZ = *(*int64)(unsafe.Add(a, uint32(aV)))
	q = cZ
	B = p
	goto l
R:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	P = aQ
	j = O
	A = cX
	p = af
	Q = 1
	goto m
S:
	aS = int32(1) << (uint(32-base.I32_wrap_i64(p)&255) % 32)
	goto T
c:
	aN = v
	L = L + 1
	N = R
	O = j
	aO = Q
	aP = aR
	ae = A
	af = p
	goto Q
U:
	if R&-2 != i {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if l1 != cx {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if l2 != cy {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cz != cA {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if l4 != cB {
		goto c
	}
	aV = b + 88
	goto V
P:
	T = base.I32_wrap_i64(int64(uint64(q) >> 32))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 2 <= uint32(aW) {
		goto W
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(k) <= 1 {
		goto a
	}
	if aW == 1 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+2224))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+2220))
	U = 32 - base.I32_wrap_i64(B)&255
	if uint32(aY+cE) < uint32(int32(uint32(int32(3)<<(uint(U)%32))>>2)) {
		l = T
		n = k
		goto e
	}
	aZ = 2
	a0 = int32(1) << (uint(U) % 32)
	if uint32(aY) < uint32(int32(uint32(a0)>>(uint(aZ)%32))) {
		goto Y
	}
	a1 = a0
Z:
	m.StepsLeft = c - 1
	cF = Fn3768(m, t, a1)
	a = m.M
	c = m.StepsLeft
	if cF == 2 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2208)))
	a3 = 32 - a2
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+2216))
	a5 = int32(uint32(k) >> (uint(a2) % 32))
	a6 = 2
	w = a4 + a5<<(uint(a6)%32)
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a7) < uint32(a6) {
		goto aa
	}
	a9 = -1
	V = 1
	ba = w
	bb = a5
	bc = a7
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc | W
	bd = *(*int32)(unsafe.Add(a, uint32(d)+2216))
	X = int32(int64(a9<<(uint(a3)%32))^int64(a9)) & (V + bb)
	Y = bd + X<<2
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(W) < uint32(be) {
		V = V + W
		ba = Y
		bb = X
		bc = be
		goto ab
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bf = 2
	bg = Y
	bh = bd + int32(1)<<(uint(32-cG)%32)<<(uint(bf)%32) + X<<(uint(bf)%32)
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	l = bg
	n = k
	goto e
W:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = cC
	goto k
X:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+2224))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(d)+2224)) = cD - aX
	l = T
	n = k | aX
	goto e
Y:
	a1 = aZ << (uint(U) % 32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y + bp<<2
	l = y
	n = x
	goto e
af:
	bp = int32(1) << (uint(bk) % 32)
	goto ag
}
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
	var Z uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cK, p, c, e, aX, aY, aZ, aa, ab, a0, a1, cL, ac, a2, ad int32
	var B, a3, cM, a4, a5, C, cN, a6, a7, a8, a9, ae, af, ag, ah, ai int32
	var cO, aj, D, cP, ak, al, ba, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, o, c9, q, da, db, g int32
	var am, bb, dc, bc, x, E, bd, an, be, F, y, dd, bf, bg, bh, de int32
	var bi, bj, bk, bl, G, df, h, bm, dg, dh, di, dj, dk, bn, dl, bo int32
	var bp, dm, dn, bq, br, ao, bs, bt, ap, H, I, bu, J, do, bv, bw int32
	var bx, dp, by, aq, bz, bA, K, dq, i, bB, dr, ds, dt, du, dv, bC int32
	var dw, bD, bE, dx, dy, bF, dz, ar, as, at, bG, L, dA, bH, au, dB int32
	var bI, dC, bJ, dD, av, dE, f, dF, bK, dG, d, bL, dH, r, s, bM int32
	var aw, bN, ax, N, dI, bO, bP, dJ, dK, O, bQ, bR, P, t, ay, bS int32
	var Q, dL, j, bT, dM, dN, dO, dP, dQ, bU, dR, bV, bW, dS, bX, dT int32
	var az, bY, dU, aA, bZ, b0, aB, aC, R, aD, dV, b1, b2, b3, dW, b4 int32
	var aE, aF, S, u, aG, b5, T, dX, k, b6, dY, dZ, d0, d1, d2, b7 int32
	var d3, b8, b9, d4, ca, d5, aH, cb, d6, d7, z, d8, cc, d9, aI, ea int32
	var cd, eb, ec, ed, ee, aJ, ce, U, ef, l, cf, eg, eh, ei, ej, ek int32
	var cg, el, ch, ci, em, en, cj, eo, aK, A, aL, ck, n, ep, v, eq int32
	var cl, er, cm, cn, co, cp, es, cq, et, eu, ev, cr, ew, ex, cs, ey int32
	var ez, eA, ct, eB, aM, V, cu, eC, cv, cw, W, eD, cx, cy, cz, cA int32
	var aN, aO, aP, aQ, aR, eE, aS, X, eF, aT, aU, eG, eH, cB, eI, Y int32
	var eJ, eK, eL, cC, eM, eN, cD, eO, eP, cE, eQ, eR, eS, eT, aV, eU int32
	var eV, cF, eW, cG, eX, eY, cH, eZ, e0, cI, e1, e2, e3, e4, aW, e5 int32
	var e6, cJ, e7 int32
	var e8, e9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cP, df, dh, di, dj, dk, dl, dm, dq, ds, dt, du, dv, dw, dx, dC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dG, dL, dN, dO, dP, dQ, dR, dS, dX, dZ, d0, d1, d2, d3, d4, ef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, ei, ej, ek, el, em, eu, ew, ez, eB, eF, eU, eW, e5, e7
	w = 0
	cK = m.G0
	p = cK - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	e = c + 20
	m.StepsLeft = b - 1
	aX = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if aX == w {
		goto z
	}
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(eG+40))) = aX
A:
	cC = 8530256
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM+40)))
	m.StepsLeft = b - 1
	cD = Fn927(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, _consts[26]))
	if eO < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	eP = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cE = eP
C:
	eQ = *(*int32)(unsafe.Add(a, _consts[27]))
	eR = *(*int32)(unsafe.Add(a, _consts[28]))
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if eS == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	eT = Fn1018(m, cC)
	a = m.M
	b = m.StepsLeft
	aV = 25925896
	m.StepsLeft = b - 1
	eU = Fn985(m, cC, eT, 1, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aV)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	eV = Fn1018(m, cD)
	a = m.M
	b = m.StepsLeft
	cF = 25925896
	m.StepsLeft = b - 1
	eW = Fn985(m, cD, eV, 1, cF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = eR
	*(*int32)(unsafe.Add(a, _consts[27])) = eQ
	if base.B2i32(cE == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cG = 8530192
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX+40)))
	m.StepsLeft = b - 1
	cH = Fn927(m, eY)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, _consts[26]))
	if eZ < 0 {
		goto G
	}
	m.StepsLeft = b - 1
	e0 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cI = e0
H:
	e1 = *(*int32)(unsafe.Add(a, _consts[27]))
	e2 = *(*int32)(unsafe.Add(a, _consts[28]))
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if e3 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	e4 = Fn1018(m, cG)
	a = m.M
	b = m.StepsLeft
	aW = 25925896
	m.StepsLeft = b - 1
	e5 = Fn985(m, cG, e4, 1, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aW)
	a = m.M
	b = m.StepsLeft
I:
	m.StepsLeft = b - 1
	e6 = Fn1018(m, cH)
	a = m.M
	b = m.StepsLeft
	cJ = 25925896
	m.StepsLeft = b - 1
	e7 = Fn985(m, cH, e6, 1, cJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = e2
	*(*int32)(unsafe.Add(a, _consts[27])) = e1
	if base.B2i32(cI == 0) == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
L:
	eL = m.G1
	*(*int32)(unsafe.Add(a, uint32(eL+40))) = aU
	goto q
M:
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(eK+40))) = ck
	goto A
N:
	cB = 0
	eI = m.G0
	Y = eI - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	m.StepsLeft = b - 1
	eJ = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = eJ
	base.Wasm_trap_unreachable()
	for {
	}
O:
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(eH+40))) = al
	goto q
z:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 4 <= uint32(aY) {
		goto P
	}
	a1 = w
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cL + ac
	*(*uint8)(unsafe.Add(a, uint32(p)+14)) = uint8(a1)
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(ac)
	a2 = ac
R:
	ad = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = B & 128
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = B & 15
	if a4 == ad {
		af = ad
		ag = ad
		goto f
	}
	a5 = m.G1
	C = a5 + 52
	cN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cN != a6&1073741823 {
		ak = 63
		goto g
	}
	if B&3 != 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a7 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a7 - 1
	al = 0
S:
	if al != 0 {
		goto O
	}
	ba = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	if cR == ba {
		A = ba
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT == 0 {
		goto T
	}
U:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch cW {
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
	case 9:
		goto ae
	case 10:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
P:
	switch aY - 4 {
	case 0, 1, 2, 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		aa = w
		ab = w
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	a1 = 1
	goto Q
h:
	*(*uint8)(unsafe.Add(a, uint32(p)+14)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(p)+13)) = uint8(aa)
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(a0)
	a2 = a0
	goto R
ai:
	aZ = 1
	aa = aZ
	ab = aZ
	goto h
ah:
	aa = 1
	ab = w
	goto h
g:
	al = ak
	goto S
f:
	ah = c + 24
aj:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	cO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(ai), base.Ui32(af)))
	if ai != cO {
		goto aj
	}
	aj = 0
	if base.B2i32(a4 == aj)|base.B2i32(a3 == aj) == aj {
		goto ak
	}
al:
	D = 0
	if base.B2i32(cM == D)&base.B2i32(D <= ai) != 0 {
		ak = D
		goto g
	}
	cP = base.AtomicNotify(m, ah, int32(0), int32(1))
	ak = D
	goto g
r:
	if a3 != 0 {
		goto am
	}
an:
	a8 = a6 << 1 & (B << 29) >> 31 & 2147483647
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
	if ae == a5+124 {
		af = a8
		ag = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ae-4))) = a9
	af = a8
	ag = C
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = c + 36
	goto an
ak:
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = 0
	goto al
b:
	aL = 0
	if base.B2i32(c == aL)|base.B2i32(a2 == aL) == aL {
		goto ao
	}
ap:
	m.G0 = p + 16
	m.StepsLeft = b
	return A
c:
	A = 0
	goto b
T:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	e8 = *(*int64)(unsafe.Add(a, uint32(cV)+4040))
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(e8) <= uint64(e9+3) {
		goto c
	}
	goto U
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c9)))
	if q == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 300000 < uint32(db+o) {
		goto s
	}
	g = q + 8
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bb == dc {
		goto aq
	}
	bH = bb
ar:
	au = bH + 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = au
	if au == 0 {
		goto N
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = dB + au<<3
	*(*int32)(unsafe.Add(a, uint32(bI-8))) = am
	if am != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(bI-4))) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dD + o
	A = 1
	goto b
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	o = int32(uint32(c8) >> 1)
	goto a
af:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602982
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c6
	goto a
aa:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	o = int32(uint32(c5) >> 1)
	goto a
Z:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c3
	goto a
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	o = c2
	goto a
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c0
	goto a
W:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	o = cZ
	goto a
V:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cX
	goto a
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(f))) = 25515996
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 17179869185
	bK = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	if av != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL == dH {
		goto aw
	}
	cc = bL
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d9+cc<<2))) = f
	aI = 1
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ea + aI
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if eb != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(cd))) = f
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ee))) = o
	A = aI
	goto b
aq:
	bc = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != q+20 {
		goto aA
	}
	bd = 0
	m.StepsLeft = b - 1
	an = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if an == bd {
		L = bd
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if be == 0 {
		goto i
	}
	F = an
	y = x
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	bg = 4
	bh = y + bg
	de = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(F+bg))) = de
	*(*int32)(unsafe.Add(a, uint32(bh))) = bf
	bi = 8
	bj = y + bi
	if uint32(bj) < uint32(x+be<<3) {
		F = F + bi
		y = bj
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bk == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	G = bl
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	df = Fn5928(m, G+4)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	if h == 0 {
		goto j
	}
	bm = 1
	dg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(bm)))
	if dg != bm {
		goto j
	}
	m.StepsLeft = b - 1
	dh = Fn5928(m, h+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	di = Fn5928(m, h+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn5928(m, h+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dk = Fn5928(m, h+60)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if bn != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	bo = Fn932(m, h+20)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto aF
	}
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(dn+40))) = bo
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if L == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bH = dA
	goto ar
t:
	L = bG
	goto d
u:
	bG = 1
	goto t
k:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	goto u
aG:
	ao = 1
	bs = 0
	bt = E << 4
	ap = E<<(uint(ao)%32) | base.B2i32(7 < uint32(ao<<(uint(bs-base.I32_clz(bt-ao))%32)-bt))
	m.StepsLeft = b - 1
	H = Fn1061(m, ap<<3)
	a = m.M
	b = m.StepsLeft
	if H == bs {
		bG = bc
		goto t
	}
	I = bc
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = I + H
	J = I + x
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = do
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	bw = 4
	bx = J + bw
	dp = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bu+bw))) = dp
	*(*int32)(unsafe.Add(a, uint32(bx))) = bv
	by = 8
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = aq + bz<<3
	if uint32(J+by) < uint32(bA) {
		I = I + by
		goto aH
	}
	if bz == 0 {
		goto aI
	}
	K = aq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dq = Fn5928(m, K+4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	if i == 0 {
		goto l
	}
	bB = 1
	dr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(bB)))
	if dr != bB {
		goto l
	}
	m.StepsLeft = b - 1
	ds = Fn5928(m, i+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dt = Fn5928(m, i+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	du = Fn5928(m, i+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dv = Fn5928(m, i+60)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if bC != 0 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	bD = Fn932(m, i+20)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		goto aM
	}
	dy = m.G1
	*(*int32)(unsafe.Add(a, uint32(dy+40))) = bD
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	br = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		ar = x
		as = br
		at = 1
		goto k
	}
	L = 0
	goto d
aA:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == 0 {
		goto aN
	}
	if uint32(E) < 134217728 {
		goto aG
	}
	L = 0
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	goto u
j:
	bq = G + 8
	if uint32(bq) < uint32(bl+bk<<3) {
		G = bq
		goto aC
	}
	goto i
aO:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto j
aD:
	if uint32(bn) <= 2 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 0
	goto aE
aP:
	m.StepsLeft = b - 1
	dl = Fn5928(m, h+48)
	a = m.M
	b = m.StepsLeft
	goto aQ
aF:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if 8 <= uint32(bp) {
		goto aR
	}
	m.StepsLeft = b - 1
	dm = Fn5928(m, h+8)
	a = m.M
	b = m.StepsLeft
aS:
	goto aO
aR:
	if uint32(bp) < 11 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ar = aq
	as = H
	at = ap
	goto k
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = dz
	as = H
	at = ap
	goto k
l:
	bF = K + 8
	if uint32(bF) < uint32(bA) {
		K = bF
		goto aJ
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto l
aK:
	if uint32(bC) <= 2 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	goto aL
aV:
	m.StepsLeft = b - 1
	dw = Fn5928(m, i+48)
	a = m.M
	b = m.StepsLeft
	goto aW
aM:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if 8 <= uint32(bE) {
		goto aX
	}
	m.StepsLeft = b - 1
	dx = Fn5928(m, i+8)
	a = m.M
	b = m.StepsLeft
aY:
	goto aU
aX:
	if uint32(bE) < 11 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(am))), base.Ui32(int32(1))))
	goto at
au:
	dG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(av))), base.Ui32(int32(1))))
	goto av
aZ:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ce != 0 {
		goto a0
	}
	aK = aJ
a1:
	if aK != bK {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
aw:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != d+12 {
		goto a4
	}
	bM = 0
	m.StepsLeft = b - 1
	aw = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aw == bM {
		z = bM
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bN != 0 {
		goto a5
	}
	O = r
	bQ = 0
a6:
	bR = O + bQ<<2
	if uint32(O) < uint32(bR) {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	z = 1
e:
	if z == 0 {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = d8
	goto ax
v:
	m.StepsLeft = b - 1
	aC = Fn1061(m, aB<<2)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		z = 0
		goto e
	}
	if s == 0 {
		goto a9
	}
	R = r
	aD = aC
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV
	b1 = 4
	b2 = R + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = b3 + dW<<2
	if uint32(b2) < uint32(b4) {
		R = b2
		aD = aD + b1
		goto ba
	}
	aE = b3
	aF = b4
bb:
	if uint32(aE) < uint32(aF) {
		goto bc
	}
bd:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	z = 1
	goto e
be:
	aA = 1
	bZ = 3
	b0 = s << (uint(bZ) % 32)
	aB = s<<(uint(aA)%32) | base.B2i32(uint32(bZ) < uint32(aA<<(uint(0-base.I32_clz(b0-aA))%32)-b0))
	goto v
a4:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 0 {
		aB = 1
		goto v
	}
	if uint32(s) <= 268435455 {
		goto be
	}
	z = 0
	goto e
a5:
	ax = aw
	N = r
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	bO = 4
	bP = N + bO
	if uint32(bP) < uint32(r+bN<<2) {
		ax = ax + bO
		N = bP
		goto bf
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = dJ
	bQ = dK
	goto a6
bg:
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU+40))) = bV
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	P = O
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	if t != 0 {
		goto bi
	}
bj:
	bY = P + 4
	if uint32(bY) < uint32(bR) {
		P = bY
		goto bh
	}
	goto a8
bi:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bS != 0 {
		goto bk
	}
	az = ay
bl:
	if t+20 != az {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	Q = ay
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dL = Fn5928(m, Q+4)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if j == 0 {
		goto w
	}
	bT = 1
	dM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(bT)))
	if dM != bT {
		goto w
	}
	m.StepsLeft = b - 1
	dN = Fn5928(m, j+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dO = Fn5928(m, j+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dP = Fn5928(m, j+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dQ = Fn5928(m, j+60)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if bU != 0 {
		goto bp
	}
bq:
	m.StepsLeft = b - 1
	bV = Fn932(m, j+20)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto bg
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if 8 <= uint32(bW) {
		goto br
	}
	m.StepsLeft = b - 1
	dS = Fn5928(m, j+8)
	a = m.M
	b = m.StepsLeft
bs:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
w:
	bX = Q + 8
	if uint32(bX) < uint32(ay+bS<<3) {
		Q = bX
		goto bo
	}
	dT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	az = dT
	goto bl
bp:
	if uint32(bU) <= 2 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 0
	goto bq
bt:
	m.StepsLeft = b - 1
	dR = Fn5928(m, j+48)
	a = m.M
	b = m.StepsLeft
	goto bu
br:
	if uint32(bW) < 11 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto bn
a9:
	aE = r
	aF = r + s<<2
	goto bb
bv:
	d6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d6+40))) = b8
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	S = aE
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if u != 0 {
		goto bx
	}
by:
	cb = S + 4
	if uint32(cb) < uint32(aF) {
		S = cb
		goto bw
	}
	goto bd
bx:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if b5 != 0 {
		goto bz
	}
	aH = aG
bA:
	if u+20 != aH {
		goto bB
	}
bC:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	T = aG
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dX = Fn5928(m, T+4)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	if k == 0 {
		goto x
	}
	b6 = 1
	dY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(b6)))
	if dY != b6 {
		goto x
	}
	m.StepsLeft = b - 1
	dZ = Fn5928(m, k+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d0 = Fn5928(m, k+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn5928(m, k+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d2 = Fn5928(m, k+60)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if b7 != 0 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	b8 = Fn932(m, k+20)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto bv
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if 8 <= uint32(b9) {
		goto bG
	}
	m.StepsLeft = b - 1
	d4 = Fn5928(m, k+8)
	a = m.M
	b = m.StepsLeft
bH:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
x:
	ca = T + 8
	if uint32(ca) < uint32(aG+b5<<3) {
		T = ca
		goto bD
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aH = d5
	goto bA
bE:
	if uint32(b7) <= 2 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	goto bF
bI:
	m.StepsLeft = b - 1
	d3 = Fn5928(m, k+48)
	a = m.M
	b = m.StepsLeft
	goto bJ
bG:
	if uint32(b9) < 11 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto bC
ay:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if uint32(ed) <= uint32(o) {
		A = aI
		goto b
	}
	goto az
a0:
	U = aJ
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ef = Fn5928(m, U+4)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	if l == 0 {
		goto m
	}
	cf = 1
	eg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(cf)))
	if eg != cf {
		goto m
	}
	m.StepsLeft = b - 1
	eh = Fn5928(m, l+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ei = Fn5928(m, l+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ej = Fn5928(m, l+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ek = Fn5928(m, l+60)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if cg != 0 {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	ch = Fn932(m, l+20)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto bN
	}
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en+40))) = ch
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = eo
	goto a1
m:
	cj = U + 8
	if uint32(cj) < uint32(aJ+ce<<3) {
		U = cj
		goto bK
	}
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto m
bL:
	if uint32(cg) <= 2 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 0
	goto bM
bQ:
	m.StepsLeft = b - 1
	el = Fn5928(m, l+48)
	a = m.M
	b = m.StepsLeft
	goto bR
bN:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if 8 <= uint32(ci) {
		goto bS
	}
	m.StepsLeft = b - 1
	em = Fn5928(m, l+8)
	a = m.M
	b = m.StepsLeft
bT:
	goto bP
bS:
	if uint32(ci) < 11 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto a3
ao:
	m.StepsLeft = b - 1
	ck = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto M
	}
	n = c + 44
	ep = m.G0
	v = ep - 16
	m.G0 = v
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	cl = eq - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if er == 0 {
		goto n
	}
	cm = c + 48
	cn = *(*int32)(unsafe.Add(a, uint32(p+8)))
	co = cn + 8
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	if 4 <= uint32(cp) {
		goto bU
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = es
	cq = v + 8
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn6900(m, co, cq, et)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eu = Fn5928(m, cq)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = 1
	if uint32(ev-cr) <= uint32(cr) {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
n:
	m.G0 = v + 16
	aM = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = V & 128
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cv = V & 15
	if cv == aM {
		aO = aM
		aP = aM
		goto o
	}
	cw = m.G1
	W = cw + 52
	eD = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eD != cx&1073741823 {
		aT = 63
		goto p
	}
	if V&3 != 1 {
		goto y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cy == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cy - 1
	aU = 0
bX:
	if aU != 0 {
		goto L
	}
	goto ap
bY:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ex
	cs = v + 12
	ey = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn6901(m, co, cs, ey)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ez = Fn5928(m, cs)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ct = 1
	if uint32(eA-ct) <= uint32(ct) {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	goto n
bU:
	switch cp - 4 {
	case 0, 1, 2, 3, 5:
		goto bY
	case 4:
		goto b1
	case 6:
		goto b2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	ew = Fn5928(m, cm)
	a = m.M
	b = m.StepsLeft
	goto bW
bZ:
	m.StepsLeft = b - 1
	eB = Fn5928(m, cm)
	a = m.M
	b = m.StepsLeft
	goto b0
p:
	aU = aT
	goto bX
o:
	aQ = c + 24
b3:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aQ))), base.Ui32(aR), base.Ui32(aO)))
	if aR != eE {
		goto b3
	}
	aS = 0
	if base.B2i32(cv == aS)|base.B2i32(cu == aS) == aS {
		goto b4
	}
b5:
	X = 0
	if base.B2i32(eC == X)&base.B2i32(X <= aR) != 0 {
		aT = X
		goto p
	}
	eF = base.AtomicNotify(m, aQ, int32(0), int32(1))
	aT = X
	goto p
y:
	if cu != 0 {
		goto b6
	}
b7:
	cz = cx << 1 & (V << 29) >> 31 & 2147483647
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aN
	if aN == cw+124 {
		aO = cz
		aP = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aN-4))) = cA
	aO = cz
	aP = W
	goto o
b6:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = c + 36
	goto b7
b4:
	*(*int32)(unsafe.Add(a, uint32(aP)+80)) = 0
	goto b5
B:
	cE = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	cI = 0
	goto H
J:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d4, c, i, d5, by, bz, bA, j, ap, bB, aq, bC, ar, bD, bE, e int32
	var bF, A, bG, bH, d6, d7, d8, bI, d9, ea, eb, ec, bJ, as, ed, B int32
	var bK, bL, P, bM, Q, at, bN, bO, au, ee, bP, bQ, bR, bS, R, av int32
	var aw, ef, bT, bU, bV, bW, C, ax, eg, eh, bX, bY, ay, az, bZ, b0 int32
	var b1, b2, aA, aB, aC, aD, aE, ei, b3, b4, b5, b6, f, b7, D, b8 int32
	var b9, ej, ek, el, ca, em, en, eo, ep, cb, aF, eq, E, cc, cd, S int32
	var ce, T, aG, cf, cg, aH, er, ch, ci, cj, ck, U, aI, aJ, es, cl int32
	var cm, cn, co, F, aK, et, aL, l, r, cp, d, eu, ev, ew, ex, ey int32
	var ez, eA, cq, cr, eB, eC, V, s, W, eD, cs, X, aM, ct, eE, cu int32
	var cv, cw, cx, G, eF, eG, eH, cy, eI, Y, t, Z, eJ, cz, aa, aN int32
	var cA, eK, cB, cC, cD, cE, H, eL, eM, eN, cF, cG, eO, eP, ab, eQ int32
	var eR, cH, cI, cJ, u, aO, cK, aP, cL, aQ, cM, cN, cO, cP, eS, v int32
	var aR, cQ, ac, eT, eU, eV, ad, eW, cR, cS, cT, aS, aT, cU, cV, cW int32
	var cX, aU, aV, aW, aX, aY, eX, cY, cZ, c0, c1, g, c2, I, c3, c4 int32
	var eY, eZ, e0, c5, e1, e2, e3, e4, c6, aZ, e5, J, c7, c8, ae, c9 int32
	var af, a0, da, db, a1, e6, dc, dd, de, df, ag, a2, a3, e7, dg, dh int32
	var di, dj, K, a4, e8, a5, e9, n, a6, fa, fb, o, a7, fc, fd, p int32
	var a8, fe, a9, ba, bb, L, N, ah, ff, bc, dk, ai, O, h, bd, q int32
	var fg, fh, dl, dm, be, bf, dn, bg, do, dp, dq, bh, dr, ds, dt, bi int32
	var du, bj, bk, dv, fi, fj, fk, dw, dx, fl, fm, dy, dz, fn, bl, dA int32
	var dB, fo, dC, dD, bm, bn, dE, bo, dF, dG, dH, bp, dI, dJ, dK, bq int32
	var dL, br, bs, dM, fp, k, w, x, y, z, dN, fq, dO, aj, dP, fr int32
	var bt, dQ, fs, dR, dS, dT, ft, bu, dU, fu, dV, dW, fv, fw, fx, fy int32
	var fz, fA, dX, fB, bv int32
	var fC, fD, dY, fE, dZ, fF, fG, fH, fI, bw, fJ, ak, d0, fK, d1, fL int64
	var fM, fN, al, fO, fP, fQ, fR, fS, bx, fT, am, d2, fU, d3, fV, fW int64
	var fX, fY, an, ao int64
	_ = eQ
	d4 = m.G0
	c = d4 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	i = l0 + 16
	if l2 != 0 {
		goto N
	}
	j = -2
O:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == 0 {
		bc = j
		goto i
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aq = int32(uint32(j) >> (uint(bB) % 32))
	bC = 2
	ar = ap + aq<<(uint(bC)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	bD = ap + int32(1)<<(uint(32-bB)%32)<<(uint(bC)%32) + aq<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bE == 0 {
		goto P
	}
	if bE&-2 != j {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	if l2 != e {
		goto Q
	}
R:
	fH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	al = fH
r:
	l = base.I32_wrap_i64(int64(uint64(al) >> 32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cp = 0
	d = base.I32_wrap_i64(al)
	if base.B2i32(r == cp)|base.B2i32(d == cp) != 0 {
		a9 = d
		ba = l
		bb = j
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(eu) < 2 {
		L = d
		N = l
		ah = j
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(ew)
	if ev == 0 {
		goto S
	}
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, r, d, 8487296)
	a = m.M
	b = m.StepsLeft
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(cq)
	if eA == cq {
		goto T
	}
U:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cr == 0 {
		L = d
		N = l
		ah = j
		goto j
	}
	m.StepsLeft = b - 1
	Fn7025(m, cr+16, r)
	a = m.M
	b = m.StepsLeft
	L = d
	N = l
	ah = j
j:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 2 <= uint32(ff) {
		dX = L
		goto V
	}
	ai = L
	O = N
	h = ah
	bd = 0
t:
	m.StepsLeft = b - 1
	q = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto W
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(q))) = ao
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 27
	if uint32(h) < 2 {
		goto k
	}
	if bd != 0 {
		goto X
	}
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if fj == 1 {
		goto Y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	dy = 32 - fm
	dz = int32(1) << (uint(dy) % 32)
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fn != 0 {
		goto Z
	}
	bl = 0
aa:
	if uint32(dx+fl) < uint32(int32(uint32(bl*3)>>2)) {
		k = ai
		w = O
		x = h
		goto b
	}
	dA = 2
	if uint32(dx) < uint32(int32(uint32(bl)>>(uint(dA)%32))) {
		goto ab
	}
	dB = dz
ac:
	m.StepsLeft = b - 1
	fo = Fn7026(m, i, dB)
	a = m.M
	b = m.StepsLeft
	if fo == 2 {
		goto k
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	dD = 32 - dC
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bn = int32(uint32(h) >> (uint(dC) % 32))
	dE = 2
	bo = bm + bn<<(uint(dE)%32)
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(dF) < uint32(dE) {
		goto ad
	}
	dH = -1
	bp = 1
	dI = bn
	dJ = bo
	dK = dF
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK | bq
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	br = int32(int64(dH<<(uint(dD)%32))^int64(dH)) & (bp + dI)
	bs = dL + br<<2
	dM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(bq) < uint32(dM) {
		bp = bp + bq
		dI = br
		dJ = bs
		dK = dM
		goto ae
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = dL + int32(1)<<(uint(32-fp)%32)<<2 + br<<3
	w = bs
	x = h
b:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	if l2 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if y == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	z = y + 128
	dN = c + 40
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if fq != 1 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+256))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if dP != 0 {
		goto af
	}
ag:
	dT = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if dT != 0 {
		goto ah
	}
ai:
	fv = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if fv != 0 {
		goto aj
	}
u:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(fy) < uint32(fz) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 20)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fA + 1
	dX = k
V:
	fB = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bv = fB
v:
	m.G0 = c + 48
	m.StepsLeft = b
	return bv
k:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	bv = 0
	goto v
i:
	dk = 0
	ai = dk
	O = dk
	h = bc
	bd = 1
	goto t
w:
	bc = 0
	goto i
N:
	m.StepsLeft = b - 1
	d5 = Fn1423(m, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if d5 == 0 {
		goto w
	}
	by = -2
	fC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bz = base.I32_wrap_i64(fC) * -1640531527
	if uint32(bz) <= 1 {
		goto ak
	}
	bA = bz & by
al:
	j = bA
	goto O
ak:
	bA = by
	goto al
s:
	if a9 != 0 {
		L = a9
		N = ba
		ah = bb
		goto j
	}
	ai = 0
	O = ba
	h = bb
	bd = 1
	goto t
l:
	a9 = base.I32_wrap_i64(an)
	ba = base.I32_wrap_i64(int64(uint64(an) >> 32))
	bb = u
	goto s
am:
	fd = m.G0
	p = fd - 1056
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8524949
	a8 = p + 32
	m.StepsLeft = b - 1
	Fn3720(m, a8, 8452071, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	fe = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, fe, 8631474, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = a8
	base.Wasm_trap_unreachable()
	for {
	}
an:
	fY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	an = fY
	goto l
ao:
	fb = m.G0
	o = fb - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8524949
	a7 = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, a7, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, fc, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = a7
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	e9 = m.G0
	n = e9 - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8524949
	a6 = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, a6, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, fa, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = a6
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	al = fD
	goto r
f:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bX)
	bY = -1
	fI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ay = ar
	az = 1
	bZ = aq
	b0 = bX
	bw = fI
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = c + 16
	if b0 != 0 {
		aA = b1
		ak = bw
		aB = 1
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b2 == 1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b2 | 1
	aA = c + 24
	ak = bw
	aB = 0
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = (az + bZ) & int32(int64(bY<<(uint(32-eh)%32))^int64(bY))
	aE = aC + aD<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aE
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aC != 0 {
		goto as
	}
	b3 = 0
at:
	b4 = aC + b3<<2 + aD<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b5 == 0 {
		aL = aA
		goto m
	}
	if b5&-2 != j {
		goto n
	}
	b6 = c + 24
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	if f == l2 {
		aL = b6
		goto m
	}
	b7 = 0
	if base.B2i32(l2 == b7)|base.B2i32(f == b7) != 0 {
		goto n
	}
	D = 0
	b8 = f & -1048576
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == D {
		goto au
	}
	el = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ca = el & 3
av:
	if ca != 0 {
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	if en&16 == 0 {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d0 = *(*int64)(unsafe.Add(a, uint32(eo-8)))
	if 1 < uint64(d0) {
		d1 = d0
		goto z
	}
	aK = 0
A:
	if aK == 0 {
		goto n
	}
	fL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	et = Fn1423(m, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto ao
	}
	fM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if fL == fM {
		aL = b6
		goto m
	}
n:
	ay = aE
	az = az + 1
	bZ = aD
	b0 = aB
	bw = ak
	goto aq
Q:
	bF = 0
	if base.B2i32(l2 == bF)|base.B2i32(e == bF) != 0 {
		goto f
	}
	A = 0
	bG = e & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == A {
		goto aw
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bI = d8 & 3
ax:
	if bI != 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+4)))
	if ea&16 == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(eb-8)))
	if 1 < uint64(dY) {
		dZ = dY
		goto C
	}
	ax = 0
D:
	if ax == 0 {
		goto f
	}
	fF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	eg = Fn1423(m, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto ap
	}
	fG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if fF != fG {
		goto f
	}
	goto R
c:
	ax = C
	goto D
C:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = dZ
	C = 1
	goto c
B:
	if bH != 0 {
		goto ay
	}
	bJ = bG + 32
az:
	as = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ed = *(*int32)(unsafe.Add(a, uint32(as)+1724))
	if ed == 0 {
		goto aA
	}
	B = *(*int32)(unsafe.Add(a, uint32(as)+1720))
	bK = -2
	bL = e * -480352335
	if uint32(bL) <= 1 {
		goto aB
	}
	P = bL & bK
aC:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1712)))
	Q = int32(uint32(P) >> (uint(bM) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(B+Q<<2)))
	if at == 0 {
		C = A
		goto c
	}
	bN = 32 - bM
	if B != 0 {
		goto aD
	}
	bO = 0
aE:
	au = B + bO<<2
	if P == at&-2 {
		goto aF
	}
aG:
	bP = -1
	bQ = int32(int64(bP<<(uint(bN)%32)) ^ int64(bP))
	bR = bQ & (Q + 1)
	bS = *(*int32)(unsafe.Add(a, uint32(B+bR<<2)))
	if bS == 0 {
		C = A
		goto c
	}
	R = bR
	av = bS
	aw = 2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == av&-2 {
		goto aI
	}
aJ:
	bT = (R + aw) & bQ
	bU = *(*int32)(unsafe.Add(a, uint32(B+bT<<2)))
	if bU != 0 {
		R = bT
		av = bU
		aw = aw + 1
		goto aH
	}
	C = A
	goto c
aw:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6<<2)+uint32(_consts[75])))
	bI = d7
	goto ax
ay:
	ec = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bJ = ec & -4
	goto az
aA:
	ax = 0
	goto D
aB:
	P = bK
	goto aC
aD:
	bO = int32(1) << (uint(bN) % 32)
	goto aE
E:
	if uint32(bW) < 2 {
		C = A
		goto c
	}
	fE = *(*int64)(unsafe.Add(a, uint32(au+bV<<4)+8))
	dZ = fE
	goto C
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(au+Q<<4)))
	if ee == e {
		bV = Q
		bW = at
		goto E
	}
	goto aG
aI:
	ef = *(*int32)(unsafe.Add(a, uint32(au+R<<4)))
	if ef == e {
		bV = R
		bW = av
		goto E
	}
	goto aJ
aK:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	fN = *(*int64)(unsafe.Add(a, uint32(aL)))
	al = fN
	goto r
ar:
	fJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aA = b1
	ak = fJ
	aB = 1
	goto x
as:
	b3 = int32(1) << (uint(32-ei) % 32)
	goto at
m:
	goto aK
d:
	aK = F
	goto A
z:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = d1
	F = 1
	goto d
y:
	if b9 != 0 {
		goto aL
	}
	cb = b8 + 32
aM:
	aF = *(*int32)(unsafe.Add(a, uint32(cb)))
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+1724))
	if eq == 0 {
		goto aN
	}
	E = *(*int32)(unsafe.Add(a, uint32(aF)+1720))
	cc = -2
	cd = f * -480352335
	if uint32(cd) <= 1 {
		goto aO
	}
	S = cd & cc
aP:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1712)))
	T = int32(uint32(S) >> (uint(ce) % 32))
	aG = *(*int32)(unsafe.Add(a, uint32(E+T<<2)))
	if aG == 0 {
		F = D
		goto d
	}
	cf = 32 - ce
	if E != 0 {
		goto aQ
	}
	cg = 0
aR:
	aH = E + cg<<2
	if S == aG&-2 {
		goto aS
	}
aT:
	ch = -1
	ci = int32(int64(ch<<(uint(cf)%32)) ^ int64(ch))
	cj = ci & (T + 1)
	ck = *(*int32)(unsafe.Add(a, uint32(E+cj<<2)))
	if ck == 0 {
		F = D
		goto d
	}
	U = cj
	aI = ck
	aJ = 2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == aI&-2 {
		goto aV
	}
aW:
	cl = (U + aJ) & ci
	cm = *(*int32)(unsafe.Add(a, uint32(E+cl<<2)))
	if cm != 0 {
		U = cl
		aI = cm
		aJ = aJ + 1
		goto aU
	}
	F = D
	goto d
au:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej<<2)+uint32(_consts[75])))
	ca = ek
	goto av
aL:
	ep = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cb = ep & -4
	goto aM
aN:
	aK = 0
	goto A
aO:
	S = cc
	goto aP
aQ:
	cg = int32(1) << (uint(cf) % 32)
	goto aR
F:
	if uint32(co) < 2 {
		F = D
		goto d
	}
	fK = *(*int64)(unsafe.Add(a, uint32(aH+cn<<4)+8))
	d1 = fK
	goto z
aS:
	er = *(*int32)(unsafe.Add(a, uint32(aH+T<<4)))
	if er == f {
		cn = T
		co = aG
		goto F
	}
	goto aT
aV:
	es = *(*int32)(unsafe.Add(a, uint32(aH+U<<4)))
	if es == f {
		cn = U
		co = aI
		goto F
	}
	goto aW
T:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eB&1 != 0 {
		goto aX
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	eI = m.G0
	Y = eI - 16
	m.G0 = Y
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cy
	if t != 0 {
		goto aY
	}
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(cE&-1048576)))
	if H == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if eL != 1 {
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if d == eM {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1413(m, H+128, Y+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = Y + 16
a1:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cF = 1
	cG = eN - cF
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cG
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eP != 0 {
		goto a2
	}
	ab = 0
a3:
	if base.B2i32(uint32(ab) < 5)|base.B2i32(uint32(int32(uint32(ab)>>2)) < uint32(cG)) == 0 {
		goto a4
	}
a5:
	if l2 != 0 {
		goto a6
	}
	u = -2
a7:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aO == 0 {
		bc = u
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aP = int32(uint32(u) >> (uint(cK) % 32))
	cL = 2
	aQ = aO + aP<<(uint(cL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	cM = 32 - cK
	cN = aO + int32(1)<<(uint(cM)%32)<<(uint(cL)%32) + aP<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cO == 0 {
		goto a8
	}
	if u == cO&-2 {
		goto a9
	}
	cR = cM
ba:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cS)
	cT = -1
	fS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aS = aQ
	aT = 1
	cU = aP
	cV = cS
	bx = fS
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = c + 16
	if cV != 0 {
		aU = cW
		am = bx
		aV = 1
		goto G
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cX == 1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cX | 1
	aU = c + 24
	am = bx
	aV = 0
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aX = (aT + cU) & int32(int64(cT<<(uint(cR)%32))^int64(cT))
	aY = aW + aX<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aW != 0 {
		goto bd
	}
	cY = 0
be:
	cZ = aW + cY<<2 + aX<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c0 == 0 {
		a5 = aU
		goto o
	}
	if c0&-2 != u {
		goto p
	}
	c1 = c + 24
	g = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if g == l2 {
		a5 = c1
		goto o
	}
	c2 = 0
	if base.B2i32(l2 == c2)|base.B2i32(g == c2) != 0 {
		goto p
	}
	I = 0
	c3 = g & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == I {
		goto bf
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	c5 = e0 & 3
bg:
	if c5 != 0 {
		goto H
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+4)))
	if e2&16 == 0 {
		goto H
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(e3-8)))
	if 1 < uint64(d2) {
		d3 = d2
		goto I
	}
	a4 = 0
J:
	if a4 == 0 {
		goto p
	}
	fV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	e8 = Fn1423(m, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		goto am
	}
	fW = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if fV == fW {
		a5 = c1
		goto o
	}
p:
	aS = aY
	aT = aT + 1
	cU = aX
	cV = aV
	bx = am
	goto bb
S:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(ex)
	goto U
aX:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	eC = m.G0
	V = eC - 16
	m.G0 = V
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	if s != 0 {
		goto bh
	}
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(cx&-1048576)))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if eF != 1 {
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(G)+156))
	if d == eG {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1413(m, G+128, V+12)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = V + 16
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eH + 1
	goto a1
bh:
	W = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if W != 0 {
		goto bk
	}
bl:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if cw != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto bi
bk:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	cs = int32(1) << (uint(32-eD) % 32)
	X = cs<<2 + W + 16
	aM = W
	ct = cs
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(eE) < 2 {
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X-12)))
	if X == cu {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
K:
	cv = ct - 1
	if cv != 0 {
		X = X + 32
		aM = aM + 4
		ct = cv
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto bn
bj:
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = 0
	goto h
aY:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if Z != 0 {
		goto bp
	}
bq:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if cD != 0 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto aZ
bp:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	cz = int32(1) << (uint(32-eJ) % 32)
	aa = cz<<2 + Z + 16
	aN = Z
	cA = cz
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(eK) < 2 {
		goto L
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa-12)))
	if aa == cB {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
L:
	cC = cA - 1
	if cC != 0 {
		aa = aa + 32
		aN = aN + 4
		cA = cC
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto bs
a0:
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = 0
	goto g
a2:
	ab = cF << (uint(32-eO) % 32)
	goto a3
a4:
	m.StepsLeft = b - 1
	eQ = Fn7026(m, i, int32(uint32(ab)>>1))
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = b - 1
	eR = Fn1423(m, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto w
	}
	cH = -2
	fO = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cI = base.I32_wrap_i64(fO) * -1640531527
	if uint32(cI) <= 1 {
		goto bu
	}
	cJ = cI & cH
bv:
	u = cJ
	goto a7
bu:
	cJ = cH
	goto bv
a8:
	fP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	an = fP
	goto l
a9:
	cP = c + 12
	eS = m.G0
	v = eS - 16
	m.G0 = v
	aR = *(*int32)(unsafe.Add(a, uint32(cN)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if aR == cQ {
		goto bw
	}
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(cQ == ac) != 0 {
		ad = ac
		goto q
	}
	m.StepsLeft = b - 1
	eT = Fn1424(m, aR, v)
	a = m.M
	b = m.StepsLeft
	if eT == 0 {
		ad = ac
		goto q
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(v)))
	eU = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.StepsLeft = b - 1
	eV = Fn1423(m, eU, v+8)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		goto bx
	}
	fR = *(*int64)(unsafe.Add(a, uint32(v)+8))
	ad = base.B2i32(fQ == fR)
q:
	m.G0 = v + 16
	if ad != 0 {
		goto an
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cR = 32 - eW
	goto ba
bx:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	ad = 1
	goto q
by:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	fX = *(*int64)(unsafe.Add(a, uint32(a5)))
	an = fX
	goto l
bc:
	fT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aU = cW
	am = fT
	aV = 1
	goto G
bd:
	cY = int32(1) << (uint(32-eX) % 32)
	goto be
o:
	goto by
e:
	a4 = K
	goto J
I:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = d3
	K = 1
	goto e
H:
	if c4 != 0 {
		goto bz
	}
	c6 = c3 + 32
bA:
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)+1724))
	if e5 == 0 {
		goto bB
	}
	J = *(*int32)(unsafe.Add(a, uint32(aZ)+1720))
	c7 = -2
	c8 = g * -480352335
	if uint32(c8) <= 1 {
		goto bC
	}
	ae = c8 & c7
bD:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1712)))
	af = int32(uint32(ae) >> (uint(c9) % 32))
	a0 = *(*int32)(unsafe.Add(a, uint32(J+af<<2)))
	if a0 == 0 {
		K = I
		goto e
	}
	da = 32 - c9
	if J != 0 {
		goto bE
	}
	db = 0
bF:
	a1 = J + db<<2
	if ae == a0&-2 {
		goto bG
	}
bH:
	dc = -1
	dd = int32(int64(dc<<(uint(da)%32)) ^ int64(dc))
	de = dd & (af + 1)
	df = *(*int32)(unsafe.Add(a, uint32(J+de<<2)))
	if df == 0 {
		K = I
		goto e
	}
	ag = de
	a2 = df
	a3 = 2
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == a2&-2 {
		goto bJ
	}
bK:
	dg = (ag + a3) & dd
	dh = *(*int32)(unsafe.Add(a, uint32(J+dg<<2)))
	if dh != 0 {
		ag = dg
		a2 = dh
		a3 = a3 + 1
		goto bI
	}
	K = I
	goto e
bf:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY<<2)+uint32(_consts[75])))
	c5 = eZ
	goto bg
bz:
	e4 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	c6 = e4 & -4
	goto bA
bB:
	a4 = 0
	goto J
bC:
	ae = c7
	goto bD
bE:
	db = int32(1) << (uint(da) % 32)
	goto bF
M:
	if uint32(dj) < 2 {
		K = I
		goto e
	}
	fU = *(*int64)(unsafe.Add(a, uint32(a1+di<<4)+8))
	d3 = fU
	goto I
bG:
	e6 = *(*int32)(unsafe.Add(a, uint32(a1+af<<4)))
	if e6 == g {
		di = af
		dj = a0
		goto M
	}
	goto bH
bJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(a1+ag<<4)))
	if e7 == g {
		di = ag
		dj = a2
		goto M
	}
	goto bK
W:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	bv = 0
	goto v
X:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	fh = Fn7026(m, i, int32(1)<<(uint(32-fg)%32))
	a = m.M
	b = m.StepsLeft
	if fh == 2 {
		goto k
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	dm = 32 - dl
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bf = int32(uint32(h) >> (uint(dl) % 32))
	dn = 2
	bg = be + bf<<(uint(dn)%32)
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(do) < uint32(dn) {
		goto bL
	}
	dq = -1
	bh = 1
	dr = bf
	ds = bg
	dt = do
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt | bi
	du = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bj = int32(int64(dq<<(uint(dm)%32))^int64(dq)) & (bh + dr)
	bk = du + bj<<2
	dv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(bi) < uint32(dv) {
		bh = bh + bi
		dr = bj
		ds = bk
		dt = dv
		goto bM
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = du + int32(1)<<(uint(32-fi)%32)<<2 + bj<<3
	w = bk
	x = h
	goto b
bL:
	if be != 0 {
		goto bN
	}
	dp = 0
bO:
	k = be + dp<<2 + bf<<3
	w = bg
	x = h
	goto b
bN:
	dp = int32(1) << (uint(dm) % 32)
	goto bO
Y:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fk - dw
	k = ai
	w = O
	x = h | dw
	goto b
Z:
	bl = dz
	goto aa
ab:
	dB = dA << (uint(dy) % 32)
	goto ac
ad:
	if bm != 0 {
		goto bP
	}
	dG = 0
bQ:
	k = bm + dG<<2 + bn<<3
	w = bo
	x = h
	goto b
bP:
	dG = int32(1) << (uint(dD) % 32)
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fr = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bt = fr
	dQ = dP << 2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(dO-fs) <= 1048575 {
		goto a
	}
	dR = 4
	dS = dQ - dR
	if dS != 0 {
		bt = bt + dR
		dQ = dS
		goto bS
	}
	goto ag
ah:
	ft = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	bu = ft
	dU = dT << 2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(dO-fu) <= 1048575 {
		goto a
	}
	dV = 4
	dW = dU - dV
	if dW != 0 {
		bu = bu + dV
		dU = dW
		goto bT
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	fw = Fn1535(m, z, y+156)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		goto bR
	}
	goto u
	goto u
}
func Fn7089(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, n, E, o, F, p, G, aw, ax, ay, H, I, J, c, h, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, K, L, q, N, r int32
	var O, s, P, aL, aM, aN, Q, R, S, d, i, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, T, U, t, V, u, W, v, X, a0 int32
	var a1, a2, Y, Z, aa, e, j, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, ab, ac, w, ad, x, ae, y, af, bf, bg, bh, ag, ah int32
	var ai, f, k, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aj int32
	var ak, z, al, A, am, B, an, bu, bv, bw, ao, ap, aq, g, l, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, ar, as, bJ, C, at int32
	var au, av int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ay, aB, aE, aH, aK, aN, aQ, aT, aW, aZ, a2, a5, a8, bb, be, bh
	_, _, _, _, _, _, _, _, _ = bk, bn, bq, bt, bw, bz, bC, bF, bI
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if D == 0 {
	} else {
		n = *(*int32)(unsafe.Add(b, uint32(l0)))
		E = D << 2
		o = E - 4
		F = 12
		if o&F != F {
			p = n
			G = 0 - (int32(uint32(o)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aw = *(*int32)(unsafe.Add(b, uint32(l1)))
				ax = *(*int32)(unsafe.Add(b, uint32(aw)+12))
				m.StepsLeft = a - 1
				ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, 8413418)
				b = m.M
				a = m.StepsLeft
				H = p + 4
				I = G + 1
				if I != 0 {
					p = H
					G = I
					continue
				}
				break
				break
			}
			J = H
		} else {
			J = n
		}
		if uint32(o) < 12 {
		} else {
			c = J
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = 8413418
				az = *(*int32)(unsafe.Add(b, uint32(l1)))
				aA = *(*int32)(unsafe.Add(b, uint32(az)+12))
				m.StepsLeft = a - 1
				aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, h)
				b = m.M
				a = m.StepsLeft
				aC = *(*int32)(unsafe.Add(b, uint32(l1)))
				aD = *(*int32)(unsafe.Add(b, uint32(aC)+12))
				m.StepsLeft = a - 1
				aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, h)
				b = m.M
				a = m.StepsLeft
				aF = *(*int32)(unsafe.Add(b, uint32(l1)))
				aG = *(*int32)(unsafe.Add(b, uint32(aF)+12))
				m.StepsLeft = a - 1
				aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, h)
				b = m.M
				a = m.StepsLeft
				aI = *(*int32)(unsafe.Add(b, uint32(l1)))
				aJ = *(*int32)(unsafe.Add(b, uint32(aI)+12))
				m.StepsLeft = a - 1
				aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, h)
				b = m.M
				a = m.StepsLeft
				K = c + 16
				if K != n+E {
					c = K
					continue
				}
				break
				break
			}
		}
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if L == 0 {
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		N = L << 2
		r = N - 4
		O = 12
		if r&O != O {
			s = q
			P = 0 - (int32(uint32(r)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aL = *(*int32)(unsafe.Add(b, uint32(l1)))
				aM = *(*int32)(unsafe.Add(b, uint32(aL)+12))
				m.StepsLeft = a - 1
				aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l1, s, 8413418)
				b = m.M
				a = m.StepsLeft
				Q = s + 4
				R = P + 1
				if R != 0 {
					s = Q
					P = R
					continue
				}
				break
				break
			}
			S = Q
		} else {
			S = q
		}
		if uint32(r) < 12 {
		} else {
			d = S
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				i = 8413418
				aO = *(*int32)(unsafe.Add(b, uint32(l1)))
				aP = *(*int32)(unsafe.Add(b, uint32(aO)+12))
				m.StepsLeft = a - 1
				aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, i)
				b = m.M
				a = m.StepsLeft
				aR = *(*int32)(unsafe.Add(b, uint32(l1)))
				aS = *(*int32)(unsafe.Add(b, uint32(aR)+12))
				m.StepsLeft = a - 1
				aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+4, i)
				b = m.M
				a = m.StepsLeft
				aU = *(*int32)(unsafe.Add(b, uint32(l1)))
				aV = *(*int32)(unsafe.Add(b, uint32(aU)+12))
				m.StepsLeft = a - 1
				aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+8, i)
				b = m.M
				a = m.StepsLeft
				aX = *(*int32)(unsafe.Add(b, uint32(l1)))
				aY = *(*int32)(unsafe.Add(b, uint32(aX)+12))
				m.StepsLeft = a - 1
				aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+12, i)
				b = m.M
				a = m.StepsLeft
				T = d + 16
				if T != q+N {
					d = T
					continue
				}
				break
				break
			}
		}
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U == 0 {
	} else {
		t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		V = U << 2
		u = V - 4
		W = 12
		if u&W != W {
			v = t
			X = 0 - (int32(uint32(u)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				a0 = *(*int32)(unsafe.Add(b, uint32(l1)))
				a1 = *(*int32)(unsafe.Add(b, uint32(a0)+12))
				m.StepsLeft = a - 1
				a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, l1, v, 8413418)
				b = m.M
				a = m.StepsLeft
				Y = v + 4
				Z = X + 1
				if Z != 0 {
					v = Y
					X = Z
					continue
				}
				break
				break
			}
			aa = Y
		} else {
			aa = t
		}
		if uint32(u) < 12 {
		} else {
			e = aa
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				j = 8413418
				a3 = *(*int32)(unsafe.Add(b, uint32(l1)))
				a4 = *(*int32)(unsafe.Add(b, uint32(a3)+12))
				m.StepsLeft = a - 1
				a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, j)
				b = m.M
				a = m.StepsLeft
				a6 = *(*int32)(unsafe.Add(b, uint32(l1)))
				a7 = *(*int32)(unsafe.Add(b, uint32(a6)+12))
				m.StepsLeft = a - 1
				a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l1, e+4, j)
				b = m.M
				a = m.StepsLeft
				a9 = *(*int32)(unsafe.Add(b, uint32(l1)))
				ba = *(*int32)(unsafe.Add(b, uint32(a9)+12))
				m.StepsLeft = a - 1
				bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l1, e+8, j)
				b = m.M
				a = m.StepsLeft
				bc = *(*int32)(unsafe.Add(b, uint32(l1)))
				bd = *(*int32)(unsafe.Add(b, uint32(bc)+12))
				m.StepsLeft = a - 1
				be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l1, e+12, j)
				b = m.M
				a = m.StepsLeft
				ab = e + 16
				if ab != t+V {
					e = ab
					continue
				}
				break
				break
			}
		}
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if ac == 0 {
	} else {
		w = *(*int32)(unsafe.Add(b, uint32(l0)+36))
		ad = ac << 2
		x = ad - 4
		ae = 12
		if x&ae != ae {
			y = w
			af = 0 - (int32(uint32(x)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bf = *(*int32)(unsafe.Add(b, uint32(l1)))
				bg = *(*int32)(unsafe.Add(b, uint32(bf)+12))
				m.StepsLeft = a - 1
				bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, l1, y, 8413418)
				b = m.M
				a = m.StepsLeft
				ag = y + 4
				ah = af + 1
				if ah != 0 {
					y = ag
					af = ah
					continue
				}
				break
				break
			}
			ai = ag
		} else {
			ai = w
		}
		if uint32(x) < 12 {
		} else {
			f = ai
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = 8413418
				bi = *(*int32)(unsafe.Add(b, uint32(l1)))
				bj = *(*int32)(unsafe.Add(b, uint32(bi)+12))
				m.StepsLeft = a - 1
				bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, k)
				b = m.M
				a = m.StepsLeft
				bl = *(*int32)(unsafe.Add(b, uint32(l1)))
				bm = *(*int32)(unsafe.Add(b, uint32(bl)+12))
				m.StepsLeft = a - 1
				bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+4, k)
				b = m.M
				a = m.StepsLeft
				bo = *(*int32)(unsafe.Add(b, uint32(l1)))
				bp = *(*int32)(unsafe.Add(b, uint32(bo)+12))
				m.StepsLeft = a - 1
				bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+8, k)
				b = m.M
				a = m.StepsLeft
				br = *(*int32)(unsafe.Add(b, uint32(l1)))
				bs = *(*int32)(unsafe.Add(b, uint32(br)+12))
				m.StepsLeft = a - 1
				bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+12, k)
				b = m.M
				a = m.StepsLeft
				aj = f + 16
				if aj != w+ad {
					f = aj
					continue
				}
				break
				break
			}
		}
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if ak == 0 {
	} else {
		z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
		al = ak << 2
		A = al - 4
		am = 12
		if A&am != am {
			B = z
			an = 0 - (int32(uint32(A)>>2)+1)&3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				bu = *(*int32)(unsafe.Add(b, uint32(l1)))
				bv = *(*int32)(unsafe.Add(b, uint32(bu)+12))
				m.StepsLeft = a - 1
				bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, l1, B, 8413418)
				b = m.M
				a = m.StepsLeft
				ao = B + 4
				ap = an + 1
				if ap != 0 {
					B = ao
					an = ap
					continue
				}
				break
				break
			}
			aq = ao
		} else {
			aq = z
		}
		if uint32(A) < 12 {
		} else {
			g = aq
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = 8413418
				bx = *(*int32)(unsafe.Add(b, uint32(l1)))
				by = *(*int32)(unsafe.Add(b, uint32(bx)+12))
				m.StepsLeft = a - 1
				bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, l)
				b = m.M
				a = m.StepsLeft
				bA = *(*int32)(unsafe.Add(b, uint32(l1)))
				bB = *(*int32)(unsafe.Add(b, uint32(bA)+12))
				m.StepsLeft = a - 1
				bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+4, l)
				b = m.M
				a = m.StepsLeft
				bD = *(*int32)(unsafe.Add(b, uint32(l1)))
				bE = *(*int32)(unsafe.Add(b, uint32(bD)+12))
				m.StepsLeft = a - 1
				bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+8, l)
				b = m.M
				a = m.StepsLeft
				bG = *(*int32)(unsafe.Add(b, uint32(l1)))
				bH = *(*int32)(unsafe.Add(b, uint32(bG)+12))
				m.StepsLeft = a - 1
				bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+12, l)
				b = m.M
				a = m.StepsLeft
				ar = g + 16
				if ar != z+al {
					g = ar
					continue
				}
				break
				break
			}
		}
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if as != 0 {
		bJ = *(*int32)(unsafe.Add(b, uint32(l0)+60))
		C = bJ
		at = as * 24
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			Fn7434(m, C, l1)
			b = m.M
			a = m.StepsLeft
			au = 24
			av = at - au
			if av != 0 {
				C = C + au
				at = av
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7094(m *base.Module, l0 int32) int32 {
	var n uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, o, c, aH, cp, N, y, aI, cq, aJ, aK, z, cr, aL, aM, aN int32
	var aO, O, P, Q, R, S, cs, T, A, ct, U, V, r, aP, s, cu int32
	var aQ, cv, cw, cx, cy, cz, cA, g, h, aR, cB, aS, cC, cD, cE, cF int32
	var cG, cH, cI, i, j, aT, cJ, aU, cK, cL, W, cM, cN, cO, aV, cP int32
	var cQ, cR, k, l, aW, cS, aX, cT, aY, cU, cV, aZ, cW, cX, cY, t int32
	var u, a0, cZ, a1, c0, c1, c2, c3, c4, c5, a2, c6, c7, c8, c9, da int32
	var a3, db, dc, a4, dd, a5, de, X, B, a6, df, a7, a8, C, dg, a9 int32
	var ba, bb, bc, Y, Z, aa, ab, ac, dh, ad, D, di, ae, af, bd, dj int32
	var be, bf, dk, dl, bg, dm, dn, bh, do, dp, dq, dr, ag, ds, dt, bi int32
	var du, bj, dv, bk, bl, dw, dx, bm, dy, dz, bn, dA, dB, dC, dD, ah int32
	var dE, dF, bo, dG, bp, bq, ai, br, E, bs, bt, dH, aj, dI, ak, bu int32
	var bv, d, bw, dJ, F, bx, dK, by, bz, bA, bB, bC, bD, bE, G, bF int32
	var dL, bG, H, bH, dM, bI, I, bJ, dN, bK, J, bL, dO, bM, al, bN int32
	var dP, dQ, dR, am, bO, dS, dT, f, dU, bP, bQ, bR, bS, an, dV, bT int32
	var e, ao, bU, ap, p, bV, dW, aq, bW, dX, ar, bX, as, bY, at, q int32
	var bZ, dY, au, b0, dZ, av, aw, b1, K, v, ax, b2, b3, b4, b5, b6 int32
	var b7, d0, ay, az, b8, L, b9, d1, ca, d2, aA, d3, cb, d4, cc, cd int32
	var d5, d6, w, aB, d7, aC, aD, d8, ce, cf, d9, cg, ch, ci, aE, ea int32
	var cj, aF, eb, ck, cl, ec, ed, cm, ee, ef, cn, eg, eh, ei, ej, aG int32
	var ek, el, co, em int32
	_, _, _, _, _, _, _, _, _, _, _ = ct, di, ds, du, dE, dG, dV, d9, ea, ek, em
	x = m.G0
	o = x + -64
	m.G0 = o
	c = l0 + 8
	m.StepsLeft = b - 1
	aH = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto B
	}
	bd = aH
C:
	dj = m.G1
	be = 40
	*(*int32)(unsafe.Add(a, uint32(dj+be))) = bd
	bf = 8530256
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk+be)))
	m.StepsLeft = b - 1
	bg = Fn927(m, dl)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, _consts[26]))
	if dm < 0 {
		goto D
	}
	m.StepsLeft = b - 1
	dn = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bh = dn
E:
	do = *(*int32)(unsafe.Add(a, _consts[27]))
	dp = *(*int32)(unsafe.Add(a, _consts[28]))
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if dq == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	dr = Fn1018(m, bf)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	ds = Fn985(m, bf, dr, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ag)
	a = m.M
	b = m.StepsLeft
F:
	m.StepsLeft = b - 1
	dt = Fn1018(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = 25925896
	m.StepsLeft = b - 1
	du = Fn985(m, bg, dt, 1, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = dp
	*(*int32)(unsafe.Add(a, _consts[27])) = do
	if base.B2i32(bh == 0) == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = 0
	if bp != 0 {
		goto J
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	if bq != 0 {
		goto L
	}
M:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if br != 0 {
		goto N
	}
	aj = ai
O:
	if aj != 4 {
		goto P
	}
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	if 128 < dI {
		goto R
	}
	ak = 0
S:
	if ak == 0 {
		goto T
	}
	aF = ak
n:
	eb = m.G1
	ck = 40
	*(*int32)(unsafe.Add(a, uint32(eb+ck))) = aF
	cl = 8529987
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec+ck)))
	m.StepsLeft = b - 1
	cm = Fn927(m, ed)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[26]))
	if ee < 0 {
		goto U
	}
	m.StepsLeft = b - 1
	ef = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cn = ef
V:
	eg = *(*int32)(unsafe.Add(a, _consts[27]))
	eh = *(*int32)(unsafe.Add(a, _consts[28]))
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if ei == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	ej = Fn1018(m, cl)
	a = m.M
	b = m.StepsLeft
	aG = 25925896
	m.StepsLeft = b - 1
	ek = Fn985(m, cl, ej, 1, aG)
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
W:
	m.StepsLeft = b - 1
	el = Fn1018(m, cm)
	a = m.M
	b = m.StepsLeft
	co = 25925896
	m.StepsLeft = b - 1
	em = Fn985(m, cm, el, 1, co)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, co)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = eh
	*(*int32)(unsafe.Add(a, _consts[27])) = eg
	if base.B2i32(cn == 0) == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dv = m.G1
	bk = 40
	*(*int32)(unsafe.Add(a, uint32(dv+bk))) = bj
	bl = 8530192
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw+bk)))
	m.StepsLeft = b - 1
	bm = Fn927(m, dx)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, _consts[26]))
	if dy < 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	dz = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bn = dz
aa:
	dA = *(*int32)(unsafe.Add(a, _consts[27]))
	dB = *(*int32)(unsafe.Add(a, _consts[28]))
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if dC == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	dD = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	ah = 25925896
	m.StepsLeft = b - 1
	dE = Fn985(m, bl, dD, 1, ah)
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
ab:
	m.StepsLeft = b - 1
	dF = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	bo = 25925896
	m.StepsLeft = b - 1
	dG = Fn985(m, bm, dF, 1, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = dB
	*(*int32)(unsafe.Add(a, _consts[27])) = dA
	if base.B2i32(bn == 0) == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = cp + 1
	N = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = y & 128
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = y & 15
	if aJ == N {
		P = N
		Q = N
		goto h
	}
	aK = m.G1
	z = aK + 52
	cr = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cr != aL&1073741823 {
		U = 63
		goto i
	}
	if y&3 != 1 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aM == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM - 1
	V = 0
af:
	if V != 0 {
		bj = V
		goto o
	}
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	aP = 0
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	if base.B2i32(r == aP)|base.B2i32(s == aP) != 0 {
		g = r
		h = s
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, _consts[79]))
	if cu == 0 {
		g = r
		h = s
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aQ == 0 {
		g = r
		h = s
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, _consts[81]))
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)))))
	if cw < 3 {
		g = r
		h = s
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = cx & 16777215
	cy = 25936688
	m.StepsLeft = b - 1
	Fn2034(m, cy, aQ, 3, 8573154, x+-16)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, _consts[78]))
	cA = *(*int32)(unsafe.Add(a, _consts[77]))
	g = cA
	h = cz
c:
	aR = 0
	if base.B2i32(g == aR)|base.B2i32(h == aR) != 0 {
		i = g
		j = h
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, _consts[79]))
	if cB == 0 {
		i = g
		j = h
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, _consts[80]))
	if aS == 0 {
		i = g
		j = h
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, _consts[81]))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cC)))))
	if cD < 3 {
		i = g
		j = h
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cF
	cG = 25936688
	m.StepsLeft = b - 1
	Fn2034(m, cG, aS, 3, 8512319, x+-32)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[78]))
	cI = *(*int32)(unsafe.Add(a, _consts[77]))
	i = cI
	j = cH
d:
	aT = 0
	if base.B2i32(i == aT)|base.B2i32(j == aT) != 0 {
		k = i
		l = j
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[79]))
	if cJ == 0 {
		k = i
		l = j
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[80]))
	if aU == 0 {
		k = i
		l = j
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, _consts[81]))
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	if cL < 3 {
		k = i
		l = j
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+320))
	cN = *(*int32)(unsafe.Add(a, uint32(W)+316))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(W)+324)))
	if cO != 0 {
		goto ag
	}
	aV = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aV
	cP = 25936688
	m.StepsLeft = b - 1
	Fn2034(m, cP, aU, 3, 8512376, x+-48)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, _consts[78]))
	cR = *(*int32)(unsafe.Add(a, _consts[77]))
	k = cR
	l = cQ
e:
	aW = 0
	if base.B2i32(k == aW)|base.B2i32(l == aW) != 0 {
		t = k
		u = l
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, _consts[79]))
	if cS == 0 {
		t = k
		u = l
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	if aX == 0 {
		t = k
		u = l
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+152))
	cU = *(*int32)(unsafe.Add(a, _consts[81]))
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cU)))))
	if cV < 3 {
		t = k
		u = l
		goto f
	}
	if aY != -1 {
		goto ai
	}
	aZ = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	cW = 25936688
	m.StepsLeft = b - 1
	Fn2034(m, cW, aX, 3, 8512348, o)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, _consts[78]))
	cY = *(*int32)(unsafe.Add(a, _consts[77]))
	t = cY
	u = cX
f:
	a0 = 0
	if base.B2i32(t == a0)|base.B2i32(u == a0) != 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[79]))
	if cZ == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a1 == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[81]))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)))))
	if c1 < 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25936688, a1, 3, 8582470, 0)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn7095(m, l0+140)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c2 != 0 {
		goto ak
	}
al:
	c8 = *(*int32)(unsafe.Add(a, _consts[77]))
	if c8 == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if c9 == 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[79]))
	if da == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a3 == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[81]))
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(db)))))
	if dc < 3 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25936688, a3, 3, 8573105, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	a4 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		bd = a4
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	a5 = dd - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = a5
	if a5 == 0 {
		goto am
	}
an:
	X = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = B & 128
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = B & 15
	if a7 == X {
		Z = X
		aa = X
		goto j
	}
	a8 = m.G1
	C = a8 + 52
	dg = *(*int32)(unsafe.Add(a, uint32(C)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dg != a9&1073741823 {
		ae = 63
		goto k
	}
	if B&3 != 1 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ba == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba - 1
	af = 0
ao:
	if af != 0 {
		bj = af
		goto o
	}
	m.G0 = o - -64
	goto I
i:
	V = U
	goto af
h:
	R = l0 + 12
ap:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	cs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(S), base.Ui32(P)))
	if S != cs {
		goto ap
	}
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(aI == T) == T {
		goto aq
	}
ar:
	A = 0
	if base.B2i32(cq == A)&base.B2i32(A <= S) != 0 {
		U = A
		goto i
	}
	ct = base.AtomicNotify(m, R, int32(0), int32(1))
	U = A
	goto i
p:
	if aI != 0 {
		goto as
	}
at:
	aN = aL << 1 & (y << 29) >> 31 & 2147483647
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aO))) = O
	if O == aK+124 {
		P = aN
		Q = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O-4))) = aO
	P = aN
	Q = z
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = l0 + 24
	goto at
aq:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = 0
	goto ar
ag:
	aV = cM - cN
	goto ah
ai:
	aZ = aY
	goto aj
ak:
	c3 = *(*int32)(unsafe.Add(a, _consts[77]))
	if c3 == 0 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[78]))
	if c4 == 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[79]))
	if c5 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a2 == 0 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[81]))
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)))))
	if c7 < 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25936688, a2, 3, 8582437, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn7095(m, l0+180)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	de = Fn11036(m, l0+32, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		goto ae
	}
	goto an
k:
	af = ae
	goto ao
j:
	ab = l0 + 12
au:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	dh = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ab))), base.Ui32(ac), base.Ui32(Z)))
	if ac != dh {
		goto au
	}
	ad = 0
	if base.B2i32(a7 == ad)|base.B2i32(a6 == ad) == ad {
		goto av
	}
aw:
	D = 0
	if base.B2i32(df == D)&base.B2i32(D <= ac) != 0 {
		ae = D
		goto k
	}
	di = base.AtomicNotify(m, ab, int32(0), int32(1))
	ae = D
	goto k
q:
	if a6 != 0 {
		goto ax
	}
ay:
	bb = a9 << 1 & (B << 29) >> 31 & 2147483647
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bc))) = Y
	if Y == a8+124 {
		Z = bb
		aa = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Y-4))) = bc
	Z = bb
	aa = C
	goto j
ax:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = l0 + 24
	goto ay
av:
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = 0
	goto aw
D:
	bh = 0
	goto E
G:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto H
Z:
	bn = 0
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ad
J:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	E = ai
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	if bs != 0 {
		goto aA
	}
aB:
	bt = E + 4
	if uint32(bt) < uint32(ai+br<<2) {
		E = bt
		goto az
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	aj = dH
	goto O
aA:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto aB
P:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	ak = 28
	goto S
T:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if bu != 8 {
		goto aC
	}
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	if bv != 0 {
		goto aE
	}
aF:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if d == 0 {
		goto l
	}
	bw = 1
	dJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(bw)))
	if dJ != bw {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if F == 0 {
		goto r
	}
	bx = 1
	dK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(bx)))
	if dK != bx {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if by != 1 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
r:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 0
	if bz != 0 {
		goto aI
	}
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if bA != 8 {
		goto aK
	}
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if bB != 8 {
		goto aM
	}
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bC != 1 {
		goto aO
	}
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if bD != 8 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	bE = Fn932(m, d - -64)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aS
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(dR+40))) = bE
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aF
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if am == 0 {
		goto s
	}
	bO = 1
	dS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(am))), base.Ui32(bO)))
	if dS != bO {
		goto s
	}
	m.StepsLeft = b - 1
	dT = Fn7071(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
s:
	f = l0 + 224
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+56))))
	if dU == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610088
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
aG:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G == 0 {
		goto t
	}
	bF = 1
	dL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(bF)))
	if dL != bF {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bG != 1 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if H == 0 {
		goto u
	}
	bH = 1
	dM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(bH)))
	if dM != bH {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bI != 1 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
u:
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I == 0 {
		goto v
	}
	bJ = 1
	dN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(bJ)))
	if dN != bJ {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bK != 1 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
v:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto w
	}
	bL = 1
	dO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(bL)))
	if dO != bL {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bM != 1 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
w:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al == 0 {
		goto x
	}
	bN = 1
	dP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(al))), base.Ui32(bN)))
	if dP != bN {
		goto x
	}
	m.StepsLeft = b - 1
	dQ = Fn7071(m, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
x:
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	e = l0 + 80
	ao = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bU != 0 {
		goto a4
	}
	ar = ao
a5:
	if ar != 4 {
		goto a6
	}
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bX != 16 {
		goto a8
	}
a9:
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bY != 0 {
		goto ba
	}
	av = as
bb:
	if av != 4 {
		goto bc
	}
bd:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if b1 != 0 {
		goto be
	}
	ay = aw
bf:
	if ay != 4 {
		goto bg
	}
bh:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b8 != 0 {
		goto bi
	}
	aA = az
bj:
	if aA != 4 {
		goto bk
	}
bl:
	cd = l0 + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if d5 == 0 {
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if d6 == 0 {
		goto m
	}
	w = l0 + 44
bm:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	d7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(aB), base.Ui32(aB|-2147483648)))
	if aB != d7 {
		goto bm
	}
	aC = l0 + 40
bn:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	d8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aC))), base.Ui32(aD), base.Ui32(aD+1)))
	if aD != d8 {
		goto bn
	}
	ce = 2147483647
	cf = 0
	d9 = base.AtomicNotify(m, aC, cf, ce)
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if cg&ce == cf {
		goto m
	}
	ch = cg
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, w, 0, ch)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if ci&2147483647 != 0 {
		ch = ci
		goto bo
	}
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ea = base.B2i32(128 < aE)
	if 128 < aE {
		goto bp
	}
	cj = 0
bq:
	if 128 < aE {
		aF = cj
		goto n
	}
	m.StepsLeft = b
	return l0
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bP != 4 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bQ == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bS == bR {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	dV = base.B2i32(128 < an)
	if 128 < an {
		goto bt
	}
	bT = 0
bu:
	if 128 < an {
		aF = bT
		goto n
	}
	goto a3
br:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 4
	goto bs
bt:
	bT = 28
	goto bu
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cc = *(*int32)(unsafe.Add(a, _consts[82]))
	if base.B2i32(uint32(cc) <= uint32(au))&base.B2i32(uint32(au+d4) <= uint32(cc+146800640)) == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, _consts[82]))
	if base.B2i32(uint32(cb) <= uint32(aq))&base.B2i32(uint32(aq+d3) <= uint32(cb+146800640)) == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ap = ao
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto z
	}
	bV = 1
	dW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(bV)))
	if dW != bV {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	if aq != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
z:
	bW = ap + 4
	if uint32(bW) < uint32(ao+bU<<2) {
		ap = bW
		goto bz
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ar = dX
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	at = as
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	if q == 0 {
		goto A
	}
	bZ = 1
	dY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(bZ)))
	if dY != bZ {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	if au != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
A:
	b0 = at + 4
	if uint32(b0) < uint32(as+bY<<2) {
		at = b0
		goto bA
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = dZ
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	K = aw
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	if v != 0 {
		goto bC
	}
bD:
	b7 = K + 4
	if uint32(b7) < uint32(aw+b1<<2) {
		K = b7
		goto bB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = d0
	goto bf
bC:
	ax = 4532
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = ax + v
	b3 = *(*int32)(unsafe.Add(a, uint32(b2-16)))
	if b2-4 != b3 {
		goto bF
	}
bG:
	b4 = ax - 44
	if b4 != 0 {
		ax = b4
		goto bE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if b5 != 8 {
		goto bH
	}
bI:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b6 != 8 {
		goto bJ
	}
bK:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto bD
bF:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto bK
bg:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	L = az
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	if b9 != 0 {
		goto bM
	}
bN:
	ca = L + 4
	if uint32(ca) < uint32(az+b8<<2) {
		L = ca
		goto bL
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = d2
	goto bj
bM:
	m.StepsLeft = b - 1
	d1 = Fn7092(m, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto bN
bk:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto bl
by:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cj = 28
	goto bq
U:
	cn = 0
	goto V
X:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Y
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, bh, b, X, Y, bi, h, Z, aa, A, bj, o, v, bk, p, B int32
	var bl, ab, J, ac, bm, ad, ae, bn, af, K, ag, bo, ah, ai, L, C int32
	var aj, N, O, ak, bp, P, bq, al, am, D, an, br, bs, bt, ao, ap int32
	var bu, bv, bw, bx, by, bz, l, bA, d, bB, e, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, aq, bK, ar, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, k, q, t, as, bX, Q, at, au, bY, bZ, b0, av, aw, ax int32
	var b1, b2, ay, az, aA, aB, w, b3, b4, b5, j, b6, x, R, aC, aD int32
	var b7, f, b8, aE, aF, b9, aG, ca, aH, cb, cc, cd, ce, aI, aJ, cf int32
	var aK, aL, cg, aM, ch, ci, cj, aN, ck, y, cl, cm, cn, aO, aP, co int32
	var cp, aQ, i, cq, aR, aS, aT, cr, cs, ct, cu, E, S, cv, g, z int32
	var cw, aU, T, aV, aW, aX, cx, cy, U, F, aY, aZ, cz, a0, a1, cA int32
	var cB, V, cC, cD, cE, cF, a2, a3, a4, a5, cG, cH, r, cI, cJ, cK int32
	var cL, a6, cM, cN, G int32
	var cO, a7, a8, W, cP, n, s, H, a9, ba, cQ, bb, cR, cS, cT, cU int64
	var cV, I, bc, cW, bd, be, cX, bf, bg, cY int64
	u = 0
	bh = m.G0
	b = bh - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l1
	X = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = base.B2i32(cO == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(Y)
	if Y == u {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(X)))
	if a7&-4294967296 != -498216206336 {
		goto t
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(a7)
	A = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = A
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	m.StepsLeft = c - 1
	o = Fn6707(m, l0, 8413425, 7, b+48)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto u
	}
	a6 = u
v:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	G = a6
e:
	m.G0 = b + 224
	m.StepsLeft = c
	return G
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25518652
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+32, 1)
	a = m.M
	c = m.StepsLeft
	G = u
	goto e
s:
	bi = m.G0
	h = bi - 144
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	Z = h + 96
	m.StepsLeft = c - 1
	Fn1068(m, Z, h+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aa = h + 48
	m.StepsLeft = c - 1
	Fn1068(m, aa, h+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(h))) = 8515783
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, h)
	a = m.M
	c = m.StepsLeft
	m.G0 = h + 144
	G = u
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8514814
	m.StepsLeft = c - 1
	Fn11038(m, l0, 387, b+16, 3)
	a = m.M
	c = m.StepsLeft
	G = u
	goto e
u:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v&512 == 0 {
		N = o
		goto h
	}
	if v&2048 != 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if v&64 != 0 {
		goto x
	}
	p = bk
y:
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if v&1024 != 0 {
		goto z
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	af = (bn + 208) & 255
	if uint32(B) < 2 {
		C = af
		goto f
	}
	K = p + 2
	ag = af
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ah = ag*10 + (bo+208)&255
	ai = K + 2
	if uint32(ai) < uint32(p+B<<1) {
		K = ai
		ag = ah
		goto A
	}
	L = ah
B:
	if L < 0 {
		N = o
		goto h
	}
	C = L
f:
	aj = 1
	N = C<<(uint(aj)%32) | aj
h:
	O = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = N
	ak = 48
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0 + ak
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bp
	P = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = -523986010112
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bq
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(al) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + ak
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 168
	am = b + 56
	D = b + 176
	an = b + 196
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if ao != 0 {
		goto C
	}
D:
	m.StepsLeft = c - 1
	bu = Fn6978(m, l0, O, am, an, D)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bu != 0 {
		goto i
	}
	r = 0
b:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	a6 = r
	goto v
w:
	C = int32(uint32(v) >> 16)
	goto f
x:
	p = o + 8
	goto y
z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ab = (bl - 48) & 255
	if uint32(B) < 2 {
		C = ab
		goto f
	}
	J = p + 1
	ac = ab
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ad = ac*10 + (bm-48)&255
	ae = J + 1
	if uint32(ae) < uint32(p+B) {
		J = ae
		ac = ad
		goto E
	}
	L = ad
	goto B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 510
	l = 0
	bA = m.G0
	d = bA - 32
	m.G0 = d
	a8 = *(*int64)(unsafe.Add(a, uint32(D)))
	if a8&-4294967296 == -489626271744 {
		goto F
	}
	bB = m.G0
	e = bB - 16
	m.G0 = e
	W = *(*int64)(unsafe.Add(a, uint32(D)))
	if W&-4294967296 == -498216206336 {
		goto G
	}
	n = W
H:
	s = n & -4294967296
	if s != -541165879296 {
		goto I
	}
	m.StepsLeft = c - 1
	bG = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	c = m.StepsLeft
	k = bG
a:
	m.G0 = e + 16
	q = k
J:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	t = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	if q == 0 {
		goto K
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bX&16 != 0 {
		goto L
	}
	m.StepsLeft = c - 1
	Q = Fn5955(m, q, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	if Q != 0 {
		au = Q
		goto j
	}
	av = 0
	aw = t
	ax = at
M:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = av
	az = b1
	aA = b2
N:
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	m.G0 = d + 32
	if ay == 0 {
		r = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aB)
	w = b + 120
	m.StepsLeft = c - 1
	b3 = Fn7211(m, l0, O, 1, w)
	a = m.M
	c = m.StepsLeft
	if b3 == aB {
		r = l
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if b4 != 0 {
		goto O
	}
	H = 4294967295
P:
	b5 = m.G0
	j = b5 - 48
	m.G0 = j
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if b6 != 0 {
		goto Q
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if uint64(H) < uint64(cQ) {
		goto k
	}
	x = 1
c:
	m.G0 = j + 48
	if x == 0 {
		r = l
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if 10000001 <= uint64(bb) {
		goto R
	}
	R = b + 212
	aC = 74
	aD = 0
	b7 = m.G0
	f = b7 - 32
	m.G0 = f
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = f + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD
	aF = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if b9&1 == aD {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	ca = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+ca<<3)))
	cb = *(*int32)(unsafe.Add(a, uint32(aG-16)))
	if aH == cb {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aE
	m.StepsLeft = c - 1
	cc = Fn6852(m, l0, f+28, aC, f+16)
	a = m.M
	c = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if cc == 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aI != 0 {
		y = aI
		goto g
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(cf+56)))
	aL = 592
	cg = *(*int32)(unsafe.Add(a, uint32(aK+aL)))
	if cg != 0 {
		goto T
	}
	aM = aJ + 72
	m.StepsLeft = c - 1
	ch = Fn6632(m, l0, aM, aC, 1)
	a = m.M
	c = m.StepsLeft
	if ch == 0 {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+56)))
	aN = cj
V:
	ck = *(*int32)(unsafe.Add(a, uint32(aN+aL)+4))
	y = ck
g:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	if y == 0 {
		goto W
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	m.StepsLeft = c - 1
	aO = Fn7228(m, l0, b+48, b+116)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	if aO != 0 {
		goto X
	}
	a2 = aP
	a3 = l
	a4 = A
Y:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	a5 = a3
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	r = a5
	goto b
aa:
	m.StepsLeft = c - 1
	bx = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, O, am, an, D)
	a = m.M
	c = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bx != 0 {
		goto i
	}
	r = 0
	goto b
C:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ap != 0 {
		goto aa
	}
	goto D
F:
	q = base.I32_wrap_i64(a8)
	goto J
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[83])))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+1300))
	k = bW
	goto a
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	k = 0
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bC
	m.StepsLeft = c - 1
	bD = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		goto ac
	}
	cP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	n = cP
	goto H
ad:
	if uint64(n) <= 18446743528248705023 {
		goto ae
	}
	if s <= -493921239041 {
		goto af
	}
	if s != -493921239040 {
		goto ag
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bL
	m.StepsLeft = c - 1
	bM = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	k = bM
	goto a
I:
	if s != -489626271744 {
		goto ad
	}
	k = base.I32_wrap_i64(n)
	goto a
ae:
	m.StepsLeft = c - 1
	bH = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	c = m.StepsLeft
	k = bH
	goto a
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[83])))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+2112))
	k = bR
	goto a
af:
	if s == -532575944704 {
		goto ab
	}
	if s != -515396075520 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[83])))
	if base.I32_wrap_i64(n) != 0 {
		goto ah
	}
	aq = 544
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+aq)))
	k = bK
	goto a
ah:
	aq = 1876
	goto ai
ag:
	if s != -485331304448 {
		goto m
	}
	ar = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, ar)
	a = m.M
	c = m.StepsLeft
	k = ar
	goto a
K:
	ay = 0
	az = t
	aA = as
	goto N
j:
	m.StepsLeft = c - 1
	bY = Fn7384(m, l0, au, b+160)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = bY
	aw = bZ
	ax = b0
	goto M
L:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 20
	au = q
	goto j
O:
	H = -1
	goto P
aj:
	if uint64(a9) <= uint64(H) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 8498893
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 8515813
	m.StepsLeft = c - 1
	Fn11038(m, l0, 378, j+32, 3)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8498906
	*(*int32)(unsafe.Add(a, uint32(j))) = 8515813
	m.StepsLeft = c - 1
	Fn11038(m, l0, 378, j, 3)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto c
al:
	if uint64(ba) <= uint64(H) {
		goto aj
	}
	goto k
Q:
	a9 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	ba = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if uint64(ba) <= uint64(a9) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8515813
	m.StepsLeft = c - 1
	Fn11038(m, l0, 380, j+16, 3)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto c
ak:
	x = 1
	goto c
R:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 374, 0, 3)
	a = m.M
	c = m.StepsLeft
	r = l
	goto b
S:
	y = 0
	goto g
T:
	aN = aK
	goto V
U:
	y = 0
	goto g
W:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	a5 = l
	goto Z
X:
	if l1 == 1 {
		goto am
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bd = cW
an:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	cp = m.G0
	aQ = 32
	i = cp - aQ
	m.G0 = i
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i + 20
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25517672
	aS = 56
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l0 + aS
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cq
	be = *(*int64)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(i))) = be
	aT = b + aS
	m.StepsLeft = c - 1
	cr = Fn7436(m, l0, i, aT, i+28)
	a = m.M
	c = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	m.G0 = i + aQ
	if cr == aR {
		V = l
		goto n
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	if cX<<32 != -532575944704 {
		goto ao
	}
ap:
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cY | -498216206336
	V = 1
n:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a2 = cF
	a3 = V
	a4 = cE
	goto Y
am:
	if I&510 == 222 {
		goto aq
	}
	bc = -532575944704
ar:
	bd = bc
	goto an
aq:
	bc = -523986010112
	goto ar
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = 0
	S = base.I32_wrap_i64(bb)
	cv = m.G0
	g = cv - 48
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(cu+16)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 25517672
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cw
	bf = *(*int64)(unsafe.Add(a, uint32(z)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf
	m.StepsLeft = c - 1
	aU = Fn7436(m, l0, g+8, aT, g+40)
	a = m.M
	c = m.StepsLeft
	if aU == E {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(z)+88))
	T = int32(uint32(base.I32_wrap_i64(bg))>>1)&255 - 100
	if 16 < uint32(T) {
		goto o
	}
	aV = int32(1) << (uint(T) % 32)
	if aV&94176 != 0 {
		goto p
	}
	if aV&36864 != 0 {
		goto q
	}
	if T != 0 {
		goto o
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>9)))+15)))
	aX = 2
	if uint32(aW-aX) < uint32(aX) {
		goto p
	}
	switch aW {
	case 0:
		goto as
	case 1:
		goto q
	default:
	}
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if aU == 0 {
		V = l
		goto n
	}
	goto ap
au:
	m.StepsLeft = c - 1
	Fn10874(m, F, aZ)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	m.G0 = g + 48
	goto at
p:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cy
	if S == 0 {
		goto d
	}
	U = 0
	F = E
	aY = S
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if uint32(aZ) <= uint32(F) {
		goto au
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)+68))
	m.StepsLeft = c - 1
	Fn7178(m, cz+U, g+44)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	a1 = aY - a0
	if a1 != 0 {
		U = U + 4
		F = F + a0
		aY = a1
		goto av
	}
	goto d
q:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = c - 1
	Fn7370(m, z, E, S, cx, l0)
	a = m.M
	c = m.StepsLeft
	goto d
as:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, bZ, b, b0, b1, aP, b2, aQ, Y, Z, b3, A, b4, b5, b6, b7 int32
	var b8, b9, ca, aa, cb, F, cc, g, cd, G, ce, aR, aS, aT, cf, cg int32
	var ch, ab, ci, cj, ck, cl, cm, aU, H, aV, ac, cn, co, cp, cq, ad int32
	var ae, I, s, aW, aX, n, aY, af, ag, cr, cs, i, aZ, a0, J, a1 int32
	var a2, a3, ct, cu, cv, ah, cw, cx, a4, ai, aj, cy, p, cz, cA, v int32
	var cB, ak, a5, cC, al, cD, am, a6, cE, an, a7, a8, cF, cG, ao, cH int32
	var cI, cJ, cK, cL, e, ap, aq, cM, a9, ba, cN, cO, bb, cP, cQ, cR int32
	var cS, cT, cU, cV, K, cW, cX, bc, q, bd, cY, be, cZ, c0, c1, c2 int32
	var c3, c4, j, ar, c5, bf, c6, bg, bh, c7, c8, bi, bj, c9, da, t int32
	var o, db, dc, dd, de, as, bk, df, dg, L, dh, bl, bm, bn, bo, di int32
	var bp, dj, dk, bq, dl, br, dm, N, dn, do, at, au, dp, r, dq, dr int32
	var w, ds, av, bs, dt, aw, du, ax, bt, dv, ay, bu, bv, dw, dx, az int32
	var dy, dz, dA, dB, dC, f, aA, aB, dD, bw, bx, dE, dF, by, dG, dH int32
	var dI, dJ, dK, dL, dM, O, dN, dO, dP, aC, dQ, k, dR, dS, bz, dT int32
	var dU, dV, dW, dX, dY, dZ, P, u, d0, aD, bA, bB, d1, bC, d2, d int32
	var B, d3, Q, d4, aE, bD, bE, R, d5, d6, aF, bF, d7, bG, x, h int32
	var d8, aG, C, d9, bH, bI, ea, aH, eb, ec, bJ, bK, ed, ee, ef, eg int32
	var aI, eh, ei, ej, ek, el, bL, aJ, em, l, en, eo, bM, ep, eq, er int32
	var es, et, eu, ev, S, bN, ew, ex, ey, ez, T, U, D, bO, eA, bP int32
	var y, z, eB, eC, bQ, eD, eE, bR, aK, eF, eG, E, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, bS, bT, bU, bV int32
	var eP, bW, bX, bY, eQ, V, eR, aL, eS, eT, W, eU, aM, eV, eW, eX int64
	var aN, aO, eY, eZ int64
	_, _ = ej, ey
	X = 0
	bZ = m.G0
	b = bZ - 272
	m.G0 = b
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	if b1 == X {
		goto w
	}
	Z = 0
	b3 = m.G0
	A = b3 - 16
	m.G0 = A
	b4 = *(*int32)(unsafe.Add(a, _consts[84]))
	if b4 == Z {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b5 == 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b6 == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[87]))
	if b7 == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[88]))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	if b9 < 3 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ca == 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	m.StepsLeft = c - 1
	aa = Fn5133(m, 8526854, Z)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, cb, 3, 8452465, A)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = A + 16
	F = 0
	cc = m.G0
	g = cc - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	cd = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = c - 1
	G = Fn6851(m, l0, 25380976, 8637760, g+16)
	a = m.M
	c = m.StepsLeft
	if G == F {
		goto x
	}
	aR = G + 16
	*(*int64)(unsafe.Add(a, uint32(aR))) = -541165879296
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aS&512 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ch
	ac = aR
A:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(F|cn) | -541165879288
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = cp
	ae = co
	I = cq
m:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	m.G0 = g + 32
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = I
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = b + 244
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	if I != 0 {
		goto B
	}
	bS = aW
	bT = X
	bU = s
C:
	*(*int32)(unsafe.Add(a, uint32(bU))) = bS
	bV = bT
D:
	m.G0 = b + 272
	m.StepsLeft = c
	return bV
w:
	aP = 0
	b2 = m.G0
	aQ = 16
	Y = b2 - aQ
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aP
	m.StepsLeft = c - 1
	Fn6549(m, l0, 8581897, 1, aP)
	a = m.M
	c = m.StepsLeft
	m.G0 = Y + aQ
	bV = X
	goto D
x:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	ad = ce
	ae = l0 + 12
	I = F
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	ab = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ci
	m.StepsLeft = c - 1
	cj = Fn1962(m, l0, g+24)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	aU = 0
	if cj != 0 {
		goto E
	}
	H = aU
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	if H == 0 {
		ad = aV
		ae = ab
		I = aU
		goto m
	}
	ac = H + 16
	goto A
y:
	if aS&1024 == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+832)))
	if cf&1 != 0 {
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+961)))
	if cg != 0 {
		goto f
	}
	goto z
E:
	H = ck
	goto F
B:
	n = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l1
	aY = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aY
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(base.B2i32(eP == -506806140923))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 220
	ag = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -523986010112
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	if l1 == af {
		goto G
	}
	bW = *(*int64)(unsafe.Add(a, uint32(aY)))
	if bW&-4294967296 != -498216206336 {
		goto H
	}
	J = base.I32_wrap_i64(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = J
	if l1 == 1 {
		goto I
	}
	a1 = l2 + 24
J:
	bX = *(*int64)(unsafe.Add(a, uint32(a1)))
	bY = bX & -4294967296
	if bY != -523986010112 {
		goto K
	}
L:
	a2 = b + 216
	if uint32(l1) <= 2 {
		goto M
	}
	a3 = l2 + 32
N:
	eQ = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv != 25520392 {
		goto O
	}
	as = J
	bk = b + 208
P:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	df = *(*int32)(unsafe.Add(a, uint32(as+16)))
	m.StepsLeft = c - 1
	dg = Fn7284(m, l0, df, a2, 1, n)
	a = m.M
	c = m.StepsLeft
	if dg != 0 {
		goto n
	}
	aK = 0
o:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	E = aK
d:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bS = eO
	bT = E
	bU = eN
	goto C
n:
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eZ | -498216206336
	aK = 1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 34359738368
	bl = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	bm = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = 56
	bo = l0 + bn
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25362108
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = di
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	bp = b + bn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8637788
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+340))
	bq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if bq == L {
		goto Q
	}
	br = 25355324
	m.StepsLeft = c - 1
	dm = m.T0[bq].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, br, 3, b+132, br, b+32, 25355312, b+15)
	a = m.M
	c = m.StepsLeft
	if dm == 0 {
		goto R
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if dP != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8502773
	m.StepsLeft = c - 1
	Fn11038(m, l0, 121, b, 1)
	a = m.M
	c = m.StepsLeft
	aC = 0
	dQ = m.G0
	k = dQ - 16
	m.G0 = k
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dR < 2 {
		P = aC
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + 52
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dS
	bz = k + 8
	m.StepsLeft = c - 1
	dT = Fn5187(m, l0, bz)
	a = m.M
	c = m.StepsLeft
	if dT == 0 {
		goto S
	}
	m.StepsLeft = c - 1
	dW = Fn1981(m, l0, n, bz)
	a = m.M
	c = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	if dW == 0 {
		P = aC
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+232)))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(dZ-16))) = eX | -498216206336
	P = 1
g:
	m.G0 = k + 16
	y = 0
	z = P
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8637672
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bp != bQ {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25362068
	eD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	bR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm != bR {
		goto V
	}
W:
	if y == 0 {
		aK = z
		goto o
	}
	goto n
O:
	bc = b + 228
	q = J
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if cY&48 != 0 {
		goto Y
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cZ != 25437567 {
		goto Z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+672))
	c2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c1 == c3 {
		goto aa
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+9)))
	if c4 != 0 {
		t = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if j == 0 {
		t = j
		goto b
	}
	ar = j & -1048576
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c5 != 0 {
		t = j
		goto b
	}
	bf = ar - -64
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf+int32(uint32(j)>>6)&16380-256)))))
	bg = int32(uint32(j) >> 3)
	if int32(uint32(c6)>>(uint(bg)%32))&1 != 0 {
		t = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)+8))))
	if c7 != 0 {
		goto ab
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if c8 == 1 {
		t = j
		goto b
	}
	bi = 1
	bj = bg&131071 + bi
	c9 = 0
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf+int32(uint32(bj)>>3)&32764-256)))))
	if int32(uint32(da)>>(uint(bj)%32))&bi == c9 {
		t = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, j)
	a = m.M
	c = m.StepsLeft
	t = j
b:
	o = t
e:
	if o != 0 {
		goto ac
	}
ad:
	if o == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd != 25520392 {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	as = o
	bk = de
	goto P
h:
	ah = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cw < 2 {
		E = ah
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + a4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cx
	ai = b + 24
	aj = 0
	cy = m.G0
	p = cy - a4
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0 + 12
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cz
	m.StepsLeft = c - 1
	cA = Fn6741(m, l0, ai)
	a = m.M
	c = m.StepsLeft
	if cA == aj {
		ao = aj
		goto r
	}
	v = l0 + 1128
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if v == cB {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cC
	al = l0 + 1104
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if al == cD {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if v == cE {
		goto ai
	}
aj:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = a8
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cF == a8 {
		ao = 1
		goto r
	}
	m.StepsLeft = c - 1
	cG = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	ao = cG
r:
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	m.G0 = p + 16
	if ao == 0 {
		goto ak
	}
	cL = m.G0
	e = cL - 96
	m.G0 = e
	ap = 1
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	if base.I32_wrap_i64(V)&ap != 0 {
		K = ap
		goto i
	}
	if base.B2i32(V&8 == 0) == 0 {
		goto al
	}
	a9 = 32
	eR = *(*int64)(unsafe.Add(a, uint32(aq+a9)))
	ba = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eR
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
	aL = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cO
	eS = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eS
	m.StepsLeft = c - 1
	cP = Fn5157(m, l0, e+a9, 8637704, e+40, e+16, bb)
	a = m.M
	c = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	K = cP
i:
	m.G0 = e + 96
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	if K == 0 {
		E = ah
		goto d
	}
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eT | -498216206336
	E = 1
	goto d
G:
	cs = m.G0
	i = cs - 144
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 1
	aZ = i + 96
	m.StepsLeft = c - 1
	Fn1068(m, aZ, i+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	a0 = i + 48
	m.StepsLeft = c - 1
	Fn1068(m, a0, i+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(i))) = 8502773
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aZ
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, i)
	a = m.M
	c = m.StepsLeft
	m.G0 = i + 144
	goto h
H:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 385, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto h
am:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 388, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto h
I:
	a1 = 8637704
	goto J
K:
	if bY != -498216206336 {
		goto am
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+216)) = uint32(bX)
	goto L
M:
	a3 = 8637704
	goto N
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ak + 3816
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a5
	*(*int32)(unsafe.Add(a, uint32(a5))) = v
	*(*int32)(unsafe.Add(a, uint32(ak)+3820)) = v
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = am + 3936
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = al
	*(*int32)(unsafe.Add(a, uint32(am)+3940)) = al
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = an + 3816
	a7 = *(*int32)(unsafe.Add(a, uint32(an)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a7
	*(*int32)(unsafe.Add(a, uint32(a7))) = v
	*(*int32)(unsafe.Add(a, uint32(an)+3820)) = v
	goto aj
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	E = ah
	goto d
al:
	if V&16 != 0 {
		K = ap
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = V&4294967278 | -541165879280
	m.StepsLeft = c - 1
	cM = Fn1950(m, l0, n, ai, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	K = cM
	goto i
Y:
	o = q
	goto e
Z:
	o = q
	goto e
aa:
	o = q
	goto e
ab:
	m.StepsLeft = c - 1
	Fn3537(m, j)
	a = m.M
	c = m.StepsLeft
	o = j
	goto e
ac:
	if o != q {
		q = o
		goto X
	}
	goto ad
q:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(u)
	m.StepsLeft = c - 1
	d0 = Fn7098(m, b+256, l0, b+200)
	a = m.M
	c = m.StepsLeft
	if d0 == u {
		goto an
	}
	aD = 0
	bA = 116
	m.StepsLeft = c - 1
	bB = Fn1061(m, bA)
	a = m.M
	c = m.StepsLeft
	if bB != 0 {
		goto ao
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = 0
	m.StepsLeft = c - 1
	d2 = Fn5610(m, d1, bC, bA, bC, l0)
	a = m.M
	c = m.StepsLeft
	d = d2
ap:
	if d == 0 {
		T = u
		U = aD
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 25455728
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(B)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(B)
	Q = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d4
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = 3816
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE + bD
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = Q
	*(*int32)(unsafe.Add(a, uint32(aE)+3820)) = Q
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25519924
	*(*int32)(unsafe.Add(a, uint32(d))) = 25519876
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = aO
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aO
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aO
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(B)
	R = d + 100
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = R
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 17179869184
	d6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = d6
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aF + bD
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = R
	*(*int32)(unsafe.Add(a, uint32(aF)+3820)) = R
	m.StepsLeft = c - 1
	d7 = Fn7282(m, d, l0, 8502773)
	a = m.M
	c = m.StepsLeft
	if d7 != 0 {
		goto aq
	}
	bN = aD
ar:
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.StepsLeft = c - 1
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	T = u
	U = bN
j:
	D = *(*int32)(unsafe.Add(a, uint32(b+256)+8))
	if D == 0 {
		goto s
	}
	bO = 1
	eA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(bO)))
	if eA != bO {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	if bP != 0 {
		goto as
	}
at:
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
s:
	y = T
	z = U
	goto c
Q:
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(dl)
	goto q
R:
	N = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dn < 2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = -523986010112
	do = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = do
	at = b + 264
	au = 0
	dp = m.G0
	r = dp - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l0 + 12
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dq
	m.StepsLeft = c - 1
	dr = Fn6741(m, l0, at)
	a = m.M
	c = m.StepsLeft
	if dr == au {
		az = au
		goto t
	}
	w = l0 + 1128
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if w == ds {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dt
	aw = l0 + 1104
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aw == du {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if w == dv {
		goto az
	}
aA:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bv
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dw == bv {
		az = 1
		goto t
	}
	m.StepsLeft = c - 1
	dx = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	az = dx
t:
	dy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	m.G0 = r + 16
	if az == 0 {
		goto aB
	}
	dC = m.G0
	f = dC - 96
	m.G0 = f
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int64)(unsafe.Add(a, uint32(aB+16)))
	if base.I32_wrap_i64(W)&aA != 0 {
		O = aA
		goto k
	}
	if base.B2i32(W&8 == 0) == 0 {
		goto aC
	}
	bw = 32
	eU = *(*int64)(unsafe.Add(a, uint32(aB+bw)))
	bx = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eU
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bx
	aM = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dF
	eV = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = eV
	m.StepsLeft = c - 1
	dG = Fn5157(m, l0, f+bw, 8637704, f+40, f+16, by)
	a = m.M
	c = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dI = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	O = dG
k:
	m.G0 = f + 96
	dN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	if O == 0 {
		goto aD
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eW | -498216206336
	y = N
	z = 1
	goto c
au:
	y = N
	z = 0
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = av + 3816
	bs = *(*int32)(unsafe.Add(a, uint32(av)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs))) = w
	*(*int32)(unsafe.Add(a, uint32(av)+3820)) = w
	goto aw
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ax + 3936
	bt = *(*int32)(unsafe.Add(a, uint32(ax)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+3940)) = aw
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ay + 3816
	bu = *(*int32)(unsafe.Add(a, uint32(ay)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = w
	*(*int32)(unsafe.Add(a, uint32(ay)+3820)) = w
	goto aA
aB:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	y = N
	z = 0
	goto c
aC:
	if W&16 != 0 {
		O = aA
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(aB+16))) = W&4294967278 | -541165879280
	m.StepsLeft = c - 1
	dD = Fn1950(m, l0, n, at, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	O = dD
	goto k
aD:
	y = N
	z = 0
	goto c
S:
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	P = aC
	goto g
an:
	T = u
	U = 0
	goto j
ao:
	d = bB
	goto ap
aE:
	m.StepsLeft = c - 1
	ez = Fn6662(m, l0, d)
	a = m.M
	c = m.StepsLeft
	T = ez
	U = aD
	goto j
aq:
	bG = d + 36
	x = m.G0
	h = x + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	aG = d8
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	C = Fn5120(m, aG)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto aG
	}
aH:
	if C != 0 {
		goto aI
	}
aJ:
	bH = 0
	m.StepsLeft = c - 1
	Fn1071(m, l0, 385, bH)
	a = m.M
	c = m.StepsLeft
	bL = bH
aK:
	m.G0 = h - -64
	if bL != 0 {
		goto aE
	}
	aJ = 0
	em = m.G0
	l = em - 16
	m.G0 = l
	en = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if en < 2 {
		S = aJ
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l))) = l0 + 52
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = eo
	bM = l + 8
	m.StepsLeft = c - 1
	ep = Fn5187(m, l0, bM)
	a = m.M
	c = m.StepsLeft
	if ep == 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	es = Fn1981(m, l0, n, bM)
	a = m.M
	c = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	if es == 0 {
		S = aJ
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+232)))
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(ev-16))) = eY | -498216206336
	S = 1
l:
	m.G0 = l + 16
	bN = S
	goto ar
aG:
	if C != aG {
		aG = C
		goto aF
	}
	goto aH
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bI
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = l0 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + -28
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ea
	aH = 1
	m.StepsLeft = c - 1
	eb = Fn5321(m, bI, aH)
	a = m.M
	c = m.StepsLeft
	ec = eb ^ aH
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(ec)
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+55)))
	if ed == aH {
		goto aN
	}
	m.StepsLeft = c - 1
	ef = Fn7100(m, x+-52, bK, bJ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	eg = Fn7101(m, ef, bG)
	a = m.M
	c = m.StepsLeft
	if eg == 0 {
		goto u
	}
	aI = 1
v:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if eh == 0 {
		goto aO
	}
aP:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+36))
	el = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	bL = aI
	goto aK
aI:
	m.StepsLeft = c - 1
	d9 = Fn6192(m, l0, C, x+-4, x+-8, x+-9)
	a = m.M
	c = m.StepsLeft
	if d9 != 0 {
		goto aM
	}
	goto aJ
u:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	aI = 0
	goto v
aN:
	m.StepsLeft = c - 1
	ee = Fn7103(m, bK, bJ, bG)
	a = m.M
	c = m.StepsLeft
	if ee == 0 {
		goto u
	}
	aI = 1
	goto v
aO:
	ei = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.StepsLeft = c - 1
	ej = Fn5321(m, ei, 0)
	a = m.M
	c = m.StepsLeft
	goto aP
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	er = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	S = aJ
	goto l
as:
	m.StepsLeft = c - 1
	Fn1062(m, bP)
	a = m.M
	c = m.StepsLeft
	goto at
T:
	m.StepsLeft = c - 1
	Fn1062(m, bQ)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	m.StepsLeft = c - 1
	Fn1062(m, bR)
	a = m.M
	c = m.StepsLeft
	goto W
}
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c6, n, B, c7, c8, L, c9, i, al, am, g, q, da, w, db, dc int32
	var dd, an, de, df, dg, a5, dh, a6, di, Q, dj, dk, dl, a7, R, dm int32
	var dn, a8, do, dp, N, a9, dq, dr, S, ds, k, r, dt, ba, du, bb int32
	var dv, bc, bd, x, T, be, C, bf, bg, dw, bh, dx, dy, dz, ao, ap int32
	var bi, bj, aq, bk, bl, dA, bm, bn, bo, U, dB, bp, bq, br, bs, bt int32
	var bu, dC, dD, bv, dE, bw, dF, dG, ar, as, V, dH, j, at, e, y int32
	var bx, dI, dJ, dK, au, dL, dM, dN, by, dO, bz, dP, av, bA, aw, dQ int32
	var dR, bB, dS, bC, W, dT, dU, bD, dV, dW, O, bE, dX, dY, X, dZ int32
	var l, s, d0, bF, d1, bG, d2, bH, bI, z, Y, bJ, D, bK, bL, d3 int32
	var bM, d4, d5, d6, ax, ay, bN, bO, az, bP, bQ, d7, bR, bS, bT, Z int32
	var d8, bU, bV, bW, bX, bY, bZ, d9, ea, b0, eb, b1, ec, ed, aA, aB int32
	var aC, ee, ef, b2, eg, eh, d, b3, aD, aE, b4, h, t, ei, A, ej int32
	var ek, el, aF, em, en, eo, b5, ep, b6, eq, aa, er, es, et, eu, b7 int32
	var aG, ev, ew, ex, ey, b8, ez, eA, u, E, o, ab, b9, F, ca, cb int32
	var eB, cc, eC, eD, eE, aH, aI, cd, ce, aJ, cf, cg, eF, ch, ci, cj int32
	var ac, eG, ck, cl, cm, cn, co, cp, eH, eI, cq, eJ, cr, eK, eL, ad int32
	var cs, ct, eM, eN, eO, aK, aL, aM, cu, cv, eP, eQ, c, cw, aN, cx int32
	var f, G, cy, eR, eS, eT, aO, eU, eV, eW, cz, eX, cA, eY, aP, cB int32
	var aQ, eZ, e0, cC, e1, aR, aS, e2, e3, e4, e5, e6, cD, e7, e8, v int32
	var H, p, ae, cE, I, cF, cG, e9, cH, fa, fb, fc, aT, aU, cI, cJ int32
	var aV, cK, cL, fd, cM, cN, cO, af, fe, cP, cQ, cR, cS, cT, cU, ff int32
	var fg, cV, fh, cW, fi, fj, ag, cX, cY, fk, fl, fm, aW, aX, aY, cZ int32
	var aZ, c0, a0 int32
	var fn, c1, a1, fo, ah, fp, a2, a3, fq, c2, fr, fs, c3, ai, ft, fu int64
	var c4, c5 int64
	var a4, aj, J, P, ak, K float64
	_, _ = dj, er
	c6 = m.G0
	n = c6 - 32
	m.G0 = n
	B = l3 + 8
	if l4 == 0 {
		goto J
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ee != 0 {
		goto K
	}
	cv = l2 - 2
	if 10 <= uint32(cv) {
		goto L
	}
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[89])))
	eQ = m.G0
	c = eQ - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 34359738368
	cw = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = base.F64_eq(P, P)
	if cx != 0 {
		goto M
	}
	ak = math.Float64frombits(uint64(0x7ff0000000000001))
N:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = c + 112
	cy = 0
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if eR <= cy {
		goto O
	}
g:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 0 < e1 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+121)) = aS
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(e2)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = P
	if aR == aS {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if e3 != 1178881536 {
		goto k
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ft = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fu
	m.StepsLeft = b - 1
	Fn2211(m, c+24, aR, c+8, cx&base.B2i32(base.I64_reinterpret_f64(P) < 0), e4&1, c+36)
	a = m.M
	b = m.StepsLeft
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	switch e5 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	case 4:
		goto k
	case 6:
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = n + 32
	m.StepsLeft = b
	return a0
S:
	a0 = 0
	goto m
L:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585935
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585935
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l5))) = c5 | base.I64_extend_i32_u(c0)
	a0 = 1
	goto m
J:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c7 != 0 {
		goto U
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = 0
	dH = m.G0
	j = dH - 80
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(a4, a4) != 0 {
		goto V
	}
	aj = a4
W:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = j + 16
	bx = 0
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if dI <= bx {
		goto X
	}
h:
	dS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 0 < dS {
		goto i
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bC
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W == bC {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if dT != 1178881536 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if dU != 1430672896 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(bD)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32, int32, int32))(m, y, bD, j+12)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int16)(unsafe.Add(a, uint32(j)+20)))
	bE = 0
	dX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bE < dX {
		l = V
		s = bE
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if O < 0 {
		goto Y
	}
	X = O >> 5
Z:
	if O&17 != 0 {
		l = X
		s = 0
		goto n
	}
	if O&2 != 0 {
		l = X
		s = j + 22
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	l = X
	s = dZ
n:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 25837860
	if O&4 == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bF = d0 - 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bH = d2 - 4
	if bH == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
o:
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bI <= 0 {
		goto aa
	}
	if bI != 7 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = V
C:
	m.G0 = j + 80
	aC = aB
ab:
	if aC != 0 {
		c0 = aC
		c5 = -489626271744
		goto B
	}
	a0 = 0
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	m.StepsLeft = b - 1
	c8 = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = c8
	fn = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fn
	L = 0
	c9 = m.G0
	i = c9 - 80
	m.G0 = i
	al = 16
	c1 = *(*int64)(unsafe.Add(a, uint32(n+al)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = i + al
	da = m.G0
	w = da - al
	m.G0 = w
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if L < db {
		goto e
	}
	if am == 0 {
		goto ac
	}
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if dc != 1313231360 {
		goto ad
	}
	if g == 0 {
		goto ae
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dd != 1178881536 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(g)+348)) = 0
	an = 0
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = an
	*(*uint8)(unsafe.Add(a, uint32(g)+328)) = uint8(an)
	de = *(*int32)(unsafe.Add(a, uint32(g)+36))
	df = base.I32_div_s(de, int32(2))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if dg != 0 {
		goto ag
	}
	a5 = 20
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = a5
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+368)))
	if dh == 1 {
		goto ai
	}
aj:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+356)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = Q
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+336)) = a1
	*(*uint8)(unsafe.Add(a, uint32(g)+329)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(g)+320)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+360)) = a1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = base.I32_wrap_i64(int64(uint64(c1) >> 32))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = base.I32_wrap_i64(c1)
	fo = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = fo
	m.StepsLeft = b - 1
	dj = Fn9532(m, g+312, w, q)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q < dk {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9548(m, am+8, g+24, q)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = w + 16
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 0 < dl {
		goto j
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a7
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R == a7 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if dm != 1178881536 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if dn != 1430672896 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	do = *(*int32)(unsafe.Add(a, uint32(a8)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+12))
	m.StepsLeft = b - 1
	m.T0[dp].(func(*base.Module, int32, int32, int32))(m, q, a8, i+12)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*int16)(unsafe.Add(a, uint32(i)+20)))
	a9 = 0
	dq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a9 < dq {
		k = L
		r = a9
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if N < 0 {
		goto ak
	}
	S = N >> 5
al:
	if N&17 != 0 {
		k = S
		r = 0
		goto p
	}
	if N&2 != 0 {
		k = S
		r = i + 22
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+32))
	k = S
	r = ds
p:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	if N&4 == 0 {
		goto q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ba = dt - 4
	du = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = du - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bc = dv - 4
	if bc == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
q:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bd <= 0 {
		goto am
	}
	if bd != 7 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	as = L
D:
	m.G0 = i + 80
	aC = as
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	goto e
ag:
	a5 = df
	goto ah
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if a6 != 25542640 {
		goto an
	}
ao:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+368)) = uint8(di)
	goto aj
an:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto ao
am:
	x = 0
	if r != 0 {
		goto ap
	}
	T = 2
aq:
	if uint32(k) <= 15 {
		goto ar
	}
	m.StepsLeft = b - 1
	dC = Fn330(m, T, k)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		goto r
	}
	if uint32(k) < 1073741823 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dD + bv
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dE - bv
	bw = x
as:
	ar = bw
E:
	as = ar
	goto D
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	as = L
	goto D
ak:
	S = dr
	goto al
ap:
	T = r
	goto aq
r:
	m.StepsLeft = b - 1
	dG = Fn5975(m, l0, r, k, x)
	a = m.M
	b = m.StepsLeft
	ar = dG
	goto E
a:
	m.StepsLeft = b - 1
	dF = Fn5976(m, l0, r, k, x)
	a = m.M
	b = m.StepsLeft
	ar = dF
	goto E
ar:
	if k == 0 {
		goto r
	}
	be = k & 3
	if 4 <= uint32(k) {
		goto at
	}
	bi = x
	bj = x
au:
	aq = T + bj<<1
	bk = bi
	bl = be
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bm = dA | bk
	bn = bl - 1
	if bn != 0 {
		aq = aq + 2
		bk = bm
		bl = bn
		goto av
	}
	bo = bm
aw:
	if uint32(bo&65535) <= 255 {
		goto r
	}
	if 2 < uint32(k) {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[67])))
	if k == 1 {
		goto ax
	}
	if 127 < uint32(U) {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[70]))))
	if bq == 255 {
		goto a
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if 127 < uint32(br) {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[70]))))
	if bs == 255 {
		goto a
	}
	bt = bp + bq<<8 + bs<<2
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		bw = bu
		goto as
	}
	goto a
at:
	C = T
	bf = x
	bg = x
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(C+6))))
	bh = 4
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(C+bh))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(C+2))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	ao = dw | (dx | (dy | (dz | bf)))
	ap = bg + bh
	if k&12 != ap {
		C = C + 8
		bf = ao
		bg = ap
		goto az
	}
	if be == 0 {
		bo = ao
		goto aw
	}
	bi = ao
	bj = ap
	goto au
ax:
	if 255 < uint32(U) {
		goto a
	}
	bt = bp + U<<2 + 16384
	goto ay
V:
	aj = math.Float64frombits(uint64(0x7ff0000000000001))
	goto W
X:
	if at == 0 {
		goto aA
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if dJ != 1313231360 {
		goto aB
	}
	if e == 0 {
		goto aC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dK != 1178881536 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(e)+348)) = 0
	au = 0
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = au
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(au)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dM = base.I32_div_s(dL, int32(2))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if dN != 0 {
		goto aE
	}
	by = 20
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = by
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	if dO == 1 {
		goto aG
	}
aH:
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+328)) = uint16(av)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+336)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = av
	*(*int64)(unsafe.Add(a, uint32(e)+356)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = av
	if base.I64_reinterpret_f64(aj) < ah {
		goto aI
	}
	J = aj
	aw = bx
aJ:
	if base.F64_ne(J, J) != 0 {
		goto aK
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(J)&9223372036854775807) {
		goto aL
	}
	if base.F64_eq(J, float64(0)) != 0 {
		goto s
	}
	bB = e + 312
	m.StepsLeft = b - 1
	Fn9530(m, bB, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, bB)
	a = m.M
	b = m.StepsLeft
s:
	m.StepsLeft = b - 1
	Fn9548(m, at+8, e+24, y)
	a = m.M
	b = m.StepsLeft
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	goto h
aB:
	*(*int32)(unsafe.Add(a, uint32(y))) = 3
	goto h
aC:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(y))) = 3
	goto h
aE:
	by = dM
	goto aF
aG:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if bz != 25542640 {
		goto aM
	}
aN:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+368)) = uint8(dP)
	goto aH
aM:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto aN
aI:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(bA)
	J = base.F64_neg(aj)
	aw = bA
	goto aJ
aK:
	dQ = aw | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(dQ)
	goto s
aL:
	dR = aw | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(dR)
	goto s
aa:
	z = 0
	if s != 0 {
		goto aO
	}
	Y = 2
aP:
	if uint32(l) <= 15 {
		goto aQ
	}
	m.StepsLeft = b - 1
	d9 = Fn330(m, Y, l)
	a = m.M
	b = m.StepsLeft
	if d9 != 0 {
		goto t
	}
	if uint32(l) < 1073741823 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ea + b0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eb - b0
	b1 = z
aR:
	aA = b1
F:
	aB = aA
	goto C
i:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	aB = V
	goto C
Y:
	X = dY
	goto Z
aO:
	Y = s
	goto aP
t:
	m.StepsLeft = b - 1
	ed = Fn5975(m, l0, s, l, z)
	a = m.M
	b = m.StepsLeft
	aA = ed
	goto F
b:
	m.StepsLeft = b - 1
	ec = Fn5976(m, l0, s, l, z)
	a = m.M
	b = m.StepsLeft
	aA = ec
	goto F
aQ:
	if l == 0 {
		goto t
	}
	bJ = l & 3
	if 4 <= uint32(l) {
		goto aS
	}
	bN = z
	bO = z
aT:
	az = Y + bO<<1
	bP = bN
	bQ = bJ
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bR = d7 | bP
	bS = bQ - 1
	if bS != 0 {
		az = az + 2
		bP = bR
		bQ = bS
		goto aU
	}
	bT = bR
aV:
	if uint32(bT&65535) <= 255 {
		goto t
	}
	if 2 < uint32(l) {
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[67])))
	if l == 1 {
		goto aW
	}
	if 127 < uint32(Z) {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[70]))))
	if bV == 255 {
		goto b
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if 127 < uint32(bW) {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[70]))))
	if bX == 255 {
		goto b
	}
	bY = bU + bV<<8 + bX<<2
aX:
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 0 {
		b1 = bZ
		goto aR
	}
	goto b
aS:
	D = Y
	bK = z
	bL = z
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(D+6))))
	bM = 4
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(D+bM))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ax = d3 | (d4 | (d5 | (d6 | bK)))
	ay = bL + bM
	if l&12 != ay {
		D = D + 8
		bK = ax
		bL = ay
		goto aY
	}
	if bJ == 0 {
		bT = ax
		goto aV
	}
	bN = ax
	bO = ay
	goto aT
aW:
	if 255 < uint32(Z) {
		goto b
	}
	bY = bU + Z<<2 + 16384
	goto aX
G:
	if aZ == 0 {
		goto S
	}
	c0 = aZ
	c5 = -498216206336
	goto B
K:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	m.StepsLeft = b - 1
	ef = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ef
	b2 = l2 - 2
	if 10 <= uint32(b2) {
		goto T
	}
	fp = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fp
	eg = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[89])))
	eh = m.G0
	d = eh - 128
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 34359738368
	b3 = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b3
	a2 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = base.I32_wrap_i64(a2)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = d + 112
	ei = m.G0
	A = ei - 16
	m.G0 = A
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if aD < ej {
		goto f
	}
	if aE == 0 {
		goto aZ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ek != 1313231360 {
		goto a0
	}
	if h == 0 {
		goto a1
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if el != 1178881536 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(h)+348)) = 0
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(h)+304)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = aF
	*(*uint8)(unsafe.Add(a, uint32(h)+328)) = uint8(aF)
	em = *(*int32)(unsafe.Add(a, uint32(h)+36))
	en = base.I32_div_s(em, int32(2))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if eo != 0 {
		goto a3
	}
	b5 = 20
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = b5
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+368)))
	if ep == 1 {
		goto a5
	}
a6:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(h)+356)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+344)) = aa
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+336)) = a3
	*(*uint8)(unsafe.Add(a, uint32(h)+329)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(h)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(h)+360)) = a3
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = base.I32_wrap_i64(int64(uint64(a2) >> 32))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b4
	fq = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = fq
	m.StepsLeft = b - 1
	er = Fn9532(m, h+312, A, t)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa < es {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9548(m, aE+8, h+24, t)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = A + 16
	et = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if 0 < et {
		goto l
	}
	if 4294967296 <= uint64(a2) {
		goto a7
	}
	b7 = aD
a8:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = c2
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = c2
	if aG == 0 {
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if ev != 1178881536 {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	fr = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fs
	m.StepsLeft = b - 1
	Fn2211(m, d+24, aG, d+8, b7, ew&1, d+36)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	switch ex {
	case 0:
		goto a9
	default:
	case 2:
		goto ba
	case 4:
		goto l
	case 6:
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(t))) = 3
	goto f
a1:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto f
a2:
	*(*int32)(unsafe.Add(a, uint32(t))) = 3
	goto f
a3:
	b5 = en
	goto a4
a5:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+360))
	if b6 != 25542640 {
		goto bc
	}
bd:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+368)) = uint8(eq)
	goto a6
bc:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto bd
u:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	cu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b3 != cu {
		goto be
	}
bf:
	m.G0 = d + 128
	aZ = aM
	goto G
a9:
	u = 0
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	E = base.I32_wrap_i64(c3)
	o = base.I32_wrap_i64(int64(uint64(c3) >> 32))
	if E != 0 {
		goto bg
	}
	ab = 2
bh:
	if uint32(o) <= 15 {
		goto bi
	}
	m.StepsLeft = b - 1
	eH = Fn330(m, ab, o)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		goto v
	}
	if uint32(o) < 1073741823 {
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eI + cq
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eJ - cq
	cr = u
bj:
	ad = cr
H:
	cs = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ad
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = ct
	if ad == 0 {
		aK = ct
		aL = cs
		aM = u
		goto u
	}
	m.StepsLeft = b - 1
	eM = Fn7692(m, l0, d+120, d+36, 0, 1, base.I64_extend_i32_u(eg)|4294967296)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, uint32(d)+112))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aK = eO
	aL = eN
	aM = eM
	goto u
w:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 112
	aK = eA
	aL = l0 + 24
	aM = 0
	goto u
ba:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto w
bb:
	if l0 != 0 {
		goto bk
	}
bl:
	goto w
l:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto w
a7:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	b7 = base.B2i32(eu == 45)
	goto a8
bk:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ey + b8
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ez - b8
	goto bl
bg:
	ab = E
	goto bh
v:
	m.StepsLeft = b - 1
	eL = Fn5975(m, l0, E, o, u)
	a = m.M
	b = m.StepsLeft
	ad = eL
	goto H
c:
	m.StepsLeft = b - 1
	eK = Fn5976(m, l0, E, o, u)
	a = m.M
	b = m.StepsLeft
	ad = eK
	goto H
bi:
	if o == 0 {
		goto v
	}
	b9 = o & 3
	if 4 <= uint32(o) {
		goto bm
	}
	cd = u
	ce = u
bn:
	aJ = ab + ce<<1
	cf = cd
	cg = b9
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	ch = eF | cf
	ci = cg - 1
	if ci != 0 {
		aJ = aJ + 2
		cf = ch
		cg = ci
		goto bo
	}
	cj = ch
bp:
	if uint32(cj&65535) <= 255 {
		goto v
	}
	if 2 < uint32(o) {
		goto c
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[67])))
	if o == 1 {
		goto bq
	}
	if 127 < uint32(ac) {
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[70]))))
	if cl == 255 {
		goto c
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	if 127 < uint32(cm) {
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[70]))))
	if cn == 255 {
		goto c
	}
	co = ck + cl<<8 + cn<<2
br:
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 0 {
		cr = cp
		goto bj
	}
	goto c
bm:
	F = ab
	ca = u
	cb = u
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(F+6))))
	cc = 4
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(F+cc))))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aH = eB | (eC | (eD | (eE | ca)))
	aI = cb + cc
	if o&12 != aI {
		F = F + 8
		ca = aH
		cb = aI
		goto bs
	}
	if b9 == 0 {
		cj = aH
		goto bp
	}
	cd = aH
	ce = aI
	goto bn
bq:
	if 255 < uint32(ac) {
		goto c
	}
	co = ck + ac<<2 + 16384
	goto br
be:
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto bf
M:
	ak = P
	goto N
O:
	if aN == 0 {
		goto bt
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eS != 1313231360 {
		goto bu
	}
	if f == 0 {
		goto bv
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eT != 1178881536 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(f)+348)) = 0
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = aO
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(aO)
	eU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eV = base.I32_div_s(eU, int32(2))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if eW != 0 {
		goto bx
	}
	cz = 20
by:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = cz
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	if eX == 1 {
		goto bz
	}
bA:
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+328)) = uint16(aP)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+336)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = aP
	*(*int64)(unsafe.Add(a, uint32(f)+356)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = aP
	if base.I64_reinterpret_f64(ak) < ai {
		goto bB
	}
	K = ak
	aQ = cy
bC:
	if base.F64_ne(K, K) != 0 {
		goto bD
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto bE
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto x
	}
	cC = f + 312
	m.StepsLeft = b - 1
	Fn9530(m, cC, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, cC)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	Fn9548(m, aN+8, f+24, G)
	a = m.M
	b = m.StepsLeft
	goto g
bt:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto g
bu:
	*(*int32)(unsafe.Add(a, uint32(G))) = 3
	goto g
bv:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto g
bw:
	*(*int32)(unsafe.Add(a, uint32(G))) = 3
	goto g
bx:
	cz = eV
	goto by
bz:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if cA != 25542640 {
		goto bF
	}
bG:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+368)) = uint8(eY)
	goto bA
bF:
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	goto bG
bB:
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(cB)
	K = base.F64_neg(ak)
	aQ = cB
	goto bC
bD:
	eZ = aQ | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(eZ)
	goto x
bE:
	e0 = aQ | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(e0)
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cw != cZ {
		goto bH
	}
bI:
	m.G0 = c + 128
	aZ = aY
	goto G
P:
	v = 0
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	H = base.I32_wrap_i64(c4)
	p = base.I32_wrap_i64(int64(uint64(c4) >> 32))
	if H != 0 {
		goto bJ
	}
	ae = 2
bK:
	if uint32(p) <= 15 {
		goto bL
	}
	m.StepsLeft = b - 1
	ff = Fn330(m, ae, p)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		goto z
	}
	if uint32(p) < 1073741823 {
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fg + cV
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fh - cV
	cW = v
bM:
	ag = cW
I:
	cX = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ag
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cY
	if ag == 0 {
		aW = cY
		aX = cX
		aY = v
		goto y
	}
	m.StepsLeft = b - 1
	fk = Fn7692(m, l0, c+120, c+36, 0, 1, base.I64_extend_i32_u(eP)|4294967296)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aW = fm
	aX = fl
	aY = fk
	goto y
A:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 112
	aW = e8
	aX = l0 + 24
	aY = 0
	goto y
Q:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
R:
	if l0 != 0 {
		goto bN
	}
bO:
	goto A
k:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto A
bN:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e6 + cD
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e7 - cD
	goto bO
bJ:
	ae = H
	goto bK
z:
	m.StepsLeft = b - 1
	fj = Fn5975(m, l0, H, p, v)
	a = m.M
	b = m.StepsLeft
	ag = fj
	goto I
d:
	m.StepsLeft = b - 1
	fi = Fn5976(m, l0, H, p, v)
	a = m.M
	b = m.StepsLeft
	ag = fi
	goto I
bL:
	if p == 0 {
		goto z
	}
	cE = p & 3
	if 4 <= uint32(p) {
		goto bP
	}
	cI = v
	cJ = v
bQ:
	aV = ae + cJ<<1
	cK = cI
	cL = cE
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	cM = fd | cK
	cN = cL - 1
	if cN != 0 {
		aV = aV + 2
		cK = cM
		cL = cN
		goto bR
	}
	cO = cM
bS:
	if uint32(cO&65535) <= 255 {
		goto z
	}
	if 2 < uint32(p) {
		goto d
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cP = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[67])))
	if p == 1 {
		goto bT
	}
	if 127 < uint32(af) {
		goto d
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[70]))))
	if cQ == 255 {
		goto d
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if 127 < uint32(cR) {
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[70]))))
	if cS == 255 {
		goto d
	}
	cT = cP + cQ<<8 + cS<<2
bU:
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU != 0 {
		cW = cU
		goto bM
	}
	goto d
bP:
	I = ae
	cF = v
	cG = v
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(I+6))))
	cH = 4
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(I+cH))))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(I+2))))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aT = e9 | (fa | (fb | (fc | cF)))
	aU = cG + cH
	if p&12 != aU {
		I = I + 8
		cF = aT
		cG = aU
		goto bV
	}
	if cE == 0 {
		cO = aT
		goto bS
	}
	cI = aT
	cJ = aU
	goto bQ
bT:
	if 255 < uint32(af) {
		goto d
	}
	cT = cP + af<<2 + 16384
	goto bU
bH:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto bI
}
func Fn7756(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b9, b, ca, cb, ar, as, at, au, cc, n, cd, ce, Z, cf, cg int32
	var ch, ci, aa, cj, av, B, C, L, ab, ck, w, D, N, ac, cl, x int32
	var aw, cm, e, O, cn, co, cp, ax, P, cq, ay, Q, cr, cs, az, ct int32
	var cu, cv, cw, aA, cx, aB, cy, aC, aD, aE, aF, cz, aG, cA, aH, ad int32
	var cB, aI, aJ, E, cC, aK, cD, cE, cF, cG, cH, aL, aM, F, aN, s int32
	var t, cI, k, cJ, cK, R, cL, cM, cN, cO, cP, ae, cQ, aO, cR, o int32
	var aP, cS, cT, l, cU, cV, S, cW, cX, cY, cZ, c0, af, c1, aQ, c2 int32
	var p, aR, c3, c4, c5, c6, c7, aS, c8, f, T, c9, aT, U, aU, da int32
	var aV, i, aW, ag, aX, aY, d, j, db, h, dc, dd, de, ah, df, dg int32
	var dh, aZ, di, a0, dj, V, dk, a1, dl, ai, a2, dm, dn, aj, do, a3 int32
	var ak, dp, dq, a4, G, dr, ds, W, dt, a5, a6, a7, a8, X, a9, ba int32
	var du, al, dv, bb, bc, H, dw, bd, dx, dy, dz, dA, dB, be, bf, I int32
	var bg, bh, bi, bj, dC, dD, bk, bl, dE, dF, bm, bn, bo, bp, dG, dH int32
	var dI, bq, dJ, y, dK, dL, br, dM, dN, bs, dO, dP int32
	var dQ, dR, bt, dS, bu, bv, z, bw, dT, J, am, bx, A, by, dU, K int64
	var an, bz, dV, dW, q, bA, bB, bC, bD, bE, bF, bG, bH, bI, u, bJ int64
	var v, bK, bL, bM, bN, bO, bP, bQ, bR, Y, ao, dX, dY, dZ, d0, r int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, ap, aq, b7, b8 float64
	_, _, _, _ = dm, dn, dq, dt
	g = 0
	b9 = m.G0
	b = b9 - 208
	m.G0 = b
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int64)(unsafe.Add(a, uint32(ca-8)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ar != 0 {
		goto s
	}
	au = 8409139
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8517433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8446094
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	m.StepsLeft = c - 1
	Fn11038(m, l0, 546, b, 1)
	a = m.M
	c = m.StepsLeft
	bs = g
u:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	m.G0 = b + 208
	m.StepsLeft = c
	return bs
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603556
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25531660
	n = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cd == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = b + 88
	m.StepsLeft = c - 1
	cf = Fn7571(m, l0, ce, Z)
	a = m.M
	c = m.StepsLeft
	if cf != 0 {
		goto z
	}
	br = g
A:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	bs = br
	goto u
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(as)))
	bt = dR & -4294967296
	if base.B2i32(ar == 1)|base.B2i32(bt == -523986010112) == 0 {
		goto B
	}
C:
	if bt == -523986010112 {
		goto D
	}
	at = 8523506
E:
	au = at
	goto t
B:
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(as)+12)))
	if dS<<32 != -523986010112 {
		goto y
	}
	goto C
D:
	at = 8409139
	goto E
z:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 48 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25531660
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ch) <= 1 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = b - -64
	m.StepsLeft = c - 1
	cj = Fn7571(m, l0, ci+8, aa)
	a = m.M
	c = m.StepsLeft
	if cj == 0 {
		y = g
		goto d
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 18446743528248705023 < uint64(bu) {
		goto m
	}
	b1 = base.F64_reinterpret_i64(bu)
	if base.F64_eq(b1, b1) != 0 {
		goto m
	}
	av = 8409139
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8517433
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8446094
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	m.StepsLeft = c - 1
	Fn11038(m, l0, 548, b+16, 1)
	a = m.M
	c = m.StepsLeft
	y = g
d:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	br = y
	goto A
n:
	m.StepsLeft = c - 1
	B = Fn7759(m, l0, b+104)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		y = g
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(Z)))
	if uint64(z) <= 18446743536838639615 {
		goto G
	}
	C = 0
	if z&-4294967296 != -493921239040 {
		w = C
		goto e
	}
	L = base.I32_wrap_i64(z)
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if 2 < uint32(ab) {
		w = C
		goto e
	}
	if ab == 0 {
		goto H
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(L)+8)))
	if ab == 2 {
		goto I
	}
	J = bw
J:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ck&8 != 0 {
		goto K
	}
	if J < 0 {
		w = C
		goto e
	}
	am = J
L:
	if 18014398509481982 < uint64(am+9007199254740991) {
		w = C
		goto e
	}
	bx = am
M:
	b4 = base.F64_convert_i64_s(bx)
N:
	*(*float64)(unsafe.Add(a, uint32(b+200))) = b4
	w = 1
e:
	if w == 0 {
		goto o
	}
	A = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(A) <= 18446743536838639615 {
		goto O
	}
	D = 0
	if A&-4294967296 != -493921239040 {
		x = D
		goto f
	}
	N = base.I32_wrap_i64(A)
	ac = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if 2 < uint32(ac) {
		x = D
		goto f
	}
	if ac == 0 {
		goto P
	}
	by = int64(*(*uint32)(unsafe.Add(a, uint32(N)+8)))
	if ac == 2 {
		goto Q
	}
	K = by
R:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cl&8 != 0 {
		goto S
	}
	if K < 0 {
		x = D
		goto f
	}
	an = K
T:
	if 18014398509481982 < uint64(an+9007199254740991) {
		x = D
		goto f
	}
	bz = an
U:
	b6 = base.F64_convert_i64_s(bz)
V:
	*(*float64)(unsafe.Add(a, uint32(b+192))) = b6
	x = 1
f:
	if x == 0 {
		goto o
	}
	aw = b + 110
	ap = *(*float64)(unsafe.Add(a, uint32(b)+200))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+192))
	cm = m.G0
	e = cm - 96
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.F64_ne(ap, ap) != 0 {
		goto W
	}
	b7 = ap
X:
	if base.F64_ne(aq, aq) != 0 {
		goto Y
	}
	b8 = aq
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ax = e + 32
	m.StepsLeft = c - 1
	Fn9906(m, co, b7, b8, cp, ax)
	a = m.M
	c = m.StepsLeft
	P = 4
	cq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if 0 < cq {
		s = P
		t = g
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ay
	Q = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if Q == ay {
		s = P
		t = g
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cr != 1178881536 {
		s = P
		t = g
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cs != 1430672896 {
		s = P
		t = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(az)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	m.StepsLeft = c - 1
	m.T0[cu].(func(*base.Module, int32, int32, int32))(m, ax, az, e+28)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 25837860
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+36)))
	if cv&4 == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aA = cw - 4
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cx - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aC = cy - 4
	if aC == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, aC)
	a = m.M
	c = m.StepsLeft
j:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 < aD {
		goto aa
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF
	cz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aG = e + 32
	m.StepsLeft = c - 1
	cA = Fn10815(m, cn, cz, aG, e+28)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aH <= aF {
		goto ab
	}
	if aH == 7 {
		goto ac
	}
	aN = 4
ad:
	s = aN
	t = g
a:
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(t)
	m.G0 = e + 96
ae:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	if bo != 0 {
		goto af
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	if 6 <= uint32(bp) {
		goto v
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	dI = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[90])))
	bq = *(*int32)(unsafe.Add(a, uint32(dH+dI)))
	if bq == 0 {
		y = g
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(dJ-16))) = base.I64_extend_i32_u(bq) | -489626271744
	y = 1
	goto d
m:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if 18446743528248705023 < uint64(bv) {
		goto n
	}
	b2 = base.F64_reinterpret_i64(bv)
	if base.F64_eq(b2, b2) != 0 {
		goto n
	}
	av = 8523506
	goto F
o:
	cI = m.G0
	k = cI - 16
	m.G0 = k
	u = *(*int64)(unsafe.Add(a, uint32(Z)))
	bJ = u & -4294967296
	if bJ == -541165879296 {
		goto ag
	}
	if uint64(u) <= 18446743528248705023 {
		goto ah
	}
	if bJ == -493921239040 {
		goto ai
	}
	ae = base.I32_wrap_i64(u)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cQ&16 != 0 {
		o = ae
		goto b
	}
	aO = ae
aj:
	m.StepsLeft = c - 1
	cR = Fn5955(m, aO, l0)
	a = m.M
	c = m.StepsLeft
	o = cR
b:
	m.G0 = k + 16
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25531680
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	if o == 0 {
		goto ak
	}
	cT = m.G0
	l = cT - 16
	m.G0 = l
	v = *(*int64)(unsafe.Add(a, uint32(aa)))
	bK = v & -4294967296
	if bK == -541165879296 {
		goto al
	}
	if uint64(v) <= 18446743528248705023 {
		goto am
	}
	if bK == -493921239040 {
		goto an
	}
	af = base.I32_wrap_i64(v)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c1&16 != 0 {
		p = af
		goto c
	}
	aQ = af
ao:
	m.StepsLeft = c - 1
	c2 = Fn5955(m, aQ, l0)
	a = m.M
	c = m.StepsLeft
	p = c2
c:
	m.G0 = l + 16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25531680
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	if p == 0 {
		goto ap
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+144, b+188, l0)
	a = m.M
	c = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c4 == 0 {
		goto aq
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+128, b+172, l0)
	a = m.M
	c = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c6 == 0 {
		goto ar
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	aS = b + 110
	c8 = m.G0
	f = c8 - 80
	m.G0 = f
	bN = *(*int64)(unsafe.Add(a, uint32(b+40)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bN
	T = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = 32
	bO = *(*int64)(unsafe.Add(a, uint32(b+aT)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bO
	U = f + 60
	aU = f + 70
	da = m.G0
	aV = 16
	i = da - aV
	m.G0 = i
	bP = *(*int64)(unsafe.Add(a, uint32(f+aV)))
	bQ = *(*int64)(unsafe.Add(a, uint32(f+24)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aW
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = base.I32_wrap_i64(bQ)
	bR = 32
	aY = base.I32_wrap_i64(bP)
	d = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j = i + 12
	db = m.G0
	h = db - aT
	m.G0 = h
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW < dc {
		goto g
	}
	if ag == 0 {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dd != 1314014720 {
		goto at
	}
	if d == 0 {
		goto au
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de != 1178881536 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = 0
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ah
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(ah)
	df = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dg = base.I32_div_s(df, int32(2))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dh != 0 {
		goto aw
	}
	aZ = 20
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aZ
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if di == 1 {
		goto ay
	}
az:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+412)) = Y
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = Y
	*(*uint8)(unsafe.Add(a, uint32(d)+329)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = Y
	*(*uint8)(unsafe.Add(a, uint32(d)+392)) = uint8(V)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	if dk == 1 {
		goto aA
	}
aB:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = ai
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = ao
	*(*uint8)(unsafe.Add(a, uint32(d)+393)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = base.I32_wrap_i64(int64(uint64(bQ) >> (uint(bR) % 64)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aX
	dX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dX
	a2 = 8
	m.StepsLeft = c - 1
	dm = Fn9532(m, d+312, h+a2, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = base.I32_wrap_i64(int64(uint64(bP) >> (uint(bR) % 64)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY
	dY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = dY
	m.StepsLeft = c - 1
	dn = Fn9532(m, d+376, h, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9911(m, ag+a2, d+24, base.B2i32(aX == aY), j)
	a = m.M
	c = m.StepsLeft
g:
	m.G0 = h + 32
	aj = 4
	do = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 0 < do {
		X = aj
		goto k
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a3
	ak = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ak == a3 {
		X = aj
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if dp != 1178881536 {
		X = aj
		goto k
	}
	m.StepsLeft = c - 1
	dq = Fn9347(m, ak, i+8, j)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a4 <= 0 {
		goto aC
	}
	if a4 == 7 {
		goto aD
	}
	a8 = 4
aE:
	X = a8
k:
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
aF:
	m.G0 = i + 16
	a9 = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	if ba == a9 {
		goto aG
	}
	bg = a9
aH:
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bg)
	m.G0 = f + 80
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	if bh == bi {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, bh)
	a = m.M
	c = m.StepsLeft
p:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if bj != 0 {
		goto aJ
	}
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bk = dC
	bl = dD
aL:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	dE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bm = dE
	bn = dF
aM:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	goto ae
G:
	if uint64(z) < 18446743528248705024 {
		goto aN
	}
	b3 = base.F64_convert_i32_s(base.I32_wrap_i64(z))
aO:
	b4 = b3
	goto N
aN:
	b3 = base.F64_reinterpret_i64(z)
	goto aO
H:
	bx = 0
	goto M
I:
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	J = dT<<32 | bw
	goto J
K:
	if 9223372036854775808 < uint64(J) {
		w = C
		goto e
	}
	am = 0 - J
	goto L
O:
	if uint64(A) < 18446743528248705024 {
		goto aP
	}
	b5 = base.F64_convert_i32_s(base.I32_wrap_i64(A))
aQ:
	b6 = b5
	goto V
aP:
	b5 = base.F64_reinterpret_i64(A)
	goto aQ
P:
	bz = 0
	goto U
Q:
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(N)+12)))
	K = dU<<32 | by
	goto R
S:
	if 9223372036854775808 < uint64(K) {
		x = D
		goto f
	}
	an = 0 - K
	goto T
W:
	b7 = math.Float64frombits(uint64(0x7ff0000000000001))
	goto X
Y:
	b8 = math.Float64frombits(uint64(0x7ff0000000000001))
	goto Z
aa:
	if aD == 7 {
		goto aR
	}
	aE = 4
aS:
	s = aE
	t = g
	goto a
aR:
	aE = 2
	goto aS
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aG
	dV = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dV
	ad = e + 8
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch cB - 3 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
aV:
	F = 3
h:
	s = 0
	t = F
	goto a
q:
	F = aM
	goto h
aW:
	q = *(*int64)(unsafe.Add(a, uint32(aI)))
	bA = 56
	bB = 65280
	bC = 40
	bD = 16711680
	bE = 24
	bF = 4278190080
	bG = 8
	bH = q<<(uint(bA)%64) | q&bB<<(uint(bC)%64) | (q&bD<<(uint(bE)%64) | q&bF<<(uint(bG)%64)) | (int64(uint64(q)>>(uint(bG)%64))&bF | int64(uint64(q)>>(uint(bE)%64))&bD | (int64(uint64(q)>>(uint(bC)%64))&bB | int64(uint64(q)>>(uint(bA)%64))))
	bI = 7854384404607564032
	if base.B2i32(uint64(bI) < uint64(bH))-base.B2i32(uint64(bH) < uint64(bI)) != 0 {
		goto aX
	}
	aL = 1
aY:
	aM = aL
	goto q
aT:
	aJ = 4
	E = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = E + aJ
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if cC^7209071|(cD^101) == 0 {
		goto aZ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if cE^7798900|(cF^111) == 0 {
		aM = aJ
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(E+4))))
	if cG^6619238|(cH^119) != 0 {
		goto aV
	}
	F = 0
	goto h
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dW = *(*int64)(unsafe.Add(a, uint32(aI)))
	if dW != 31244212047773818 {
		goto aW
	}
	F = 5
	goto h
aZ:
	F = 2
	goto h
aX:
	aL = 3
	goto aY
ac:
	aN = 2
	goto ad
ag:
	m.StepsLeft = c - 1
	cJ = Fn1778(m, l0, base.I32_wrap_i64(u), 0)
	a = m.M
	c = m.StepsLeft
	o = cJ
	goto b
ah:
	if u == int64(-9223372036854775807-1) {
		goto a0
	}
	m.StepsLeft = c - 1
	R = Fn1790(m, l0, base.F64_reinterpret_i64(u), 10)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto a1
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cL&16 == 0 {
		aO = R
		goto aj
	}
	o = R
	goto b
a0:
	m.StepsLeft = c - 1
	cK = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	o = cK
	goto b
a1:
	o = 0
	goto b
ai:
	*(*uint32)(unsafe.Add(a, uint32(k)+12)) = uint32(u)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 32
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cM
	m.StepsLeft = c - 1
	cN = Fn5390(m, l0, k+12, 10)
	a = m.M
	c = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	o = cN
	goto b
ak:
	cS = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+110)) = uint16(cS)
	bm = n
	bn = aP
	goto aM
al:
	m.StepsLeft = c - 1
	cU = Fn1778(m, l0, base.I32_wrap_i64(v), 0)
	a = m.M
	c = m.StepsLeft
	p = cU
	goto c
am:
	if v == int64(-9223372036854775807-1) {
		goto a2
	}
	m.StepsLeft = c - 1
	S = Fn1790(m, l0, base.F64_reinterpret_i64(v), 10)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		goto a3
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cW&16 == 0 {
		aQ = S
		goto ao
	}
	p = S
	goto c
a2:
	m.StepsLeft = c - 1
	cV = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	p = cV
	goto c
a3:
	p = 0
	goto c
an:
	*(*uint32)(unsafe.Add(a, uint32(l)+12)) = uint32(v)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 32
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cX
	m.StepsLeft = c - 1
	cY = Fn5390(m, l0, l+12, 10)
	a = m.M
	c = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	p = cY
	goto c
ap:
	c3 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+110)) = uint16(c3)
	bk = n
	bl = aR
	goto aL
aq:
	c5 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+110)) = uint16(c5)
	goto p
ar:
	c7 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+110)) = uint16(c7)
	goto aI
as:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto g
at:
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto g
av:
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	goto g
aw:
	aZ = dg
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if a0 != 25542640 {
		goto a4
	}
a5:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(dj)
	goto az
a4:
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
	goto a5
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if a1 != 25542640 {
		goto a6
	}
a7:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+432)) = uint8(dl)
	goto aB
a6:
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
	goto a7
aC:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	dr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = c - 1
	ds = Fn10815(m, c9, dr, aU, j)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dt = base.B2i32(W <= G)
	if W <= G {
		goto a8
	}
	a5 = G
a9:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	if W == 7 {
		goto ba
	}
	a6 = 4
bb:
	if W <= G {
		goto bc
	}
	a7 = a6
bd:
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(a7)
	goto aF
a8:
	a5 = ds
	goto a9
ba:
	a6 = 2
	goto bb
bc:
	a7 = 0
	goto bd
aD:
	a8 = 2
	goto aE
aG:
	du = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = du
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aU
	dZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dZ
	al = f + 8
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	switch dv - 3 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
bg:
	I = 3
i:
	bg = I
	goto aH
r:
	I = bf
	goto i
bh:
	r = *(*int64)(unsafe.Add(a, uint32(bb)))
	bS = 56
	bT = 65280
	bU = 40
	bV = 16711680
	bW = 24
	bX = 4278190080
	bY = 8
	bZ = r<<(uint(bS)%64) | r&bT<<(uint(bU)%64) | (r&bV<<(uint(bW)%64) | r&bX<<(uint(bY)%64)) | (int64(uint64(r)>>(uint(bY)%64))&bX | int64(uint64(r)>>(uint(bW)%64))&bV | (int64(uint64(r)>>(uint(bU)%64))&bT | int64(uint64(r)>>(uint(bS)%64))))
	b0 = 7854384404607564032
	if base.B2i32(uint64(b0) < uint64(bZ))-base.B2i32(uint64(bZ) < uint64(b0)) != 0 {
		goto bi
	}
	be = 1
bj:
	bf = be
	goto r
be:
	bc = 4
	H = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	bd = H + bc
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dw^7209071|(dx^101) == 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(H)))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dy^7798900|(dz^111) == 0 {
		bf = bc
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(H+4))))
	if dA^6619238|(dB^119) != 0 {
		goto bg
	}
	I = 0
	goto i
bf:
	bb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d0 = *(*int64)(unsafe.Add(a, uint32(bb)))
	if d0 != 31244212047773818 {
		goto bh
	}
	I = 5
	goto i
bk:
	I = 2
	goto i
bi:
	be = 3
	goto bj
aJ:
	m.StepsLeft = c - 1
	Fn1062(m, bj)
	a = m.M
	c = m.StepsLeft
	goto aK
af:
	switch bo - 2 {
	case 0:
		goto bl
	default:
	case 2:
		goto bm
	case 4:
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = g
	goto d
bl:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto l
bn:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto l
bm:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto l
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, d, bz, ad, q, bA, bB, bC, l, ae, bD, af, bE, bF, bG, bH int32
	var bI, bJ, f, I, bK, ag, bL, ah, ai, bM, bN, aj, ak, bO, bP, o int32
	var h, bQ, bR, bS, J, bT, bU, bV, n, al, bW, am, bX, bY, bZ, b0 int32
	var b1, b2, g, K, b3, an, b4, ao, ap, b5, b6, aq, ar, b7, b8, p int32
	var i, b9, ca, cb, L, as, cc, N, O, at, au, cd, av, w, aw, ce int32
	var c, B, cf, cg, P, ax, ay, x, ch, az, y, aA, aB, aC, aD, ci int32
	var cj, ck, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, Q, cl int32
	var e, R, z, aQ, cm, aR, cn, co, S, aS, cp, aT, aU, aV, r, aW int32
	var cq, aX, cr, cs, T, ct, aY, U, cu, cv, aZ, a0, a1, j, cw, C int32
	var a2, a3, a4, s, cx, cy, cz, cA, cB, cC, a5, V, cD, a6, k, a7 int32
	var W, cE, cF, a8, a9, ba, cG, bb, bc, bd, be, bf, bg, cH, X, cI int32
	var bh, bi, cJ, cK, bj, bk, Y, bl, D, cL, Z, A, aa, bm, bn, E int32
	var cM, cN, t, cO, cP int32
	var bo, bp, cQ, cR, bq, cS, F, G, cT, br, bs, cU, cV, u, v, cW int64
	var cX, cY, cZ, bt, ab, c0, c1, c2, c3, bu, bv, bw, ac, c4, bx, H int64
	var c5, c6 float64
	by = m.G0
	d = by - 96
	m.G0 = d
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 80
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bz
	ad = d + 88
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bp&-4294967296 != -498216206336 {
		F = bo
		goto h
	}
	q = base.I32_wrap_i64(bp)
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 25536296 {
		goto o
	}
	l = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if bD&48 != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bE != 25437567 {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+672))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bG == bI {
		goto s
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if bJ != 0 {
		o = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if f == 0 {
		o = f
		goto b
	}
	I = f & -1048576
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if bK != 0 {
		o = f
		goto b
	}
	ag = I - -64
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>6)&16380-256)))))
	ah = int32(uint32(f) >> 3)
	if int32(uint32(bL)>>(uint(ah)%32))&1 != 0 {
		o = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)+32))
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if bM != 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bN == 1 {
		o = f
		goto b
	}
	aj = 1
	ak = ah&131071 + aj
	bO = 0
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(ak)>>3)&32764-256)))))
	if int32(uint32(bP)>>(uint(ak)%32))&aj == bO {
		o = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	o = f
b:
	h = o
f:
	if h != 0 {
		goto u
	}
v:
	if h == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS != 25536296 {
		goto j
	}
	J = h
w:
	c5 = *(*float64)(unsafe.Add(a, uint32(J+16)))
	cQ = *(*int64)(unsafe.Add(a, uint32(J+24)))
	*(*uint32)(unsafe.Add(a, uint32(l2)+8)) = uint32(cQ)
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_trunc_sat_f64_s(c5)
	t = 1
d:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	m.G0 = d + 96
	m.StepsLeft = b
	return t
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if F&-4294967296 != -489626271744 {
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+76)) = uint32(F)
	at = 24
	au = l0 + at
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = au
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cd
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = av
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
	w = d + 32
	aw = d + at
	ce = m.G0
	c = ce - 160
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(d+76)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cf&16 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	P = Fn5955(m, B, l0)
	a = m.M
	b = m.StepsLeft
	ax = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = P
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ay
	if P != 0 {
		x = P
		goto k
	}
	aZ = 0
	a0 = ay
	a1 = ax
A:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	m.G0 = c + 160
	if aZ == 0 {
		E = av
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(j+271820) <= 547579 {
		goto B
	}
	if j < 0 {
		goto C
	}
	if j != 275760 {
		goto e
	}
	a5 = 9
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V == a5 {
		goto D
	}
	if V < 10 {
		k = V
		goto a
	}
e:
	a6 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 730, a6, 1)
	a = m.M
	b = m.StepsLeft
	E = a6
i:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	t = E
	goto d
j:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV != 25542440 {
		goto E
	}
	L = q
F:
	c6 = *(*float64)(unsafe.Add(a, uint32(L+16)))
	cR = *(*int64)(unsafe.Add(a, uint32(L+24)))
	*(*uint32)(unsafe.Add(a, uint32(l2)+8)) = uint32(cR)
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_trunc_sat_f64_s(c6)
	t = 1
	goto d
o:
	J = q
	goto w
q:
	h = l
	goto f
r:
	h = l
	goto f
s:
	h = l
	goto f
t:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	h = f
	goto f
u:
	if h != l {
		l = h
		goto p
	}
	goto v
l:
	bq = *(*int64)(unsafe.Add(a, uint32(d)+88))
	if bq&-4294967296 != -498216206336 {
		F = bq
		goto h
	}
	as = 0
	m.StepsLeft = b - 1
	cc = Fn6869(m, l0, 3, ad)
	a = m.M
	b = m.StepsLeft
	if cc == as {
		t = as
		goto d
	}
	cS = *(*int64)(unsafe.Add(a, uint32(d)+88))
	F = cS
	goto h
E:
	n = q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if bW&48 != 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bX != 25437567 {
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+672))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if bZ == b1 {
		goto J
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if b2 != 0 {
		p = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if g == 0 {
		p = g
		goto c
	}
	K = g & -1048576
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b3 != 0 {
		p = g
		goto c
	}
	an = K - -64
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(g)>>6)&16380-256)))))
	ao = int32(uint32(g) >> 3)
	if int32(uint32(b4)>>(uint(ao)%32))&1 != 0 {
		p = g
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if b5 != 0 {
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if b6 == 1 {
		p = g
		goto c
	}
	aq = 1
	ar = ao&131071 + aq
	b7 = 0
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b8)>>(uint(ar)%32))&aq == b7 {
		p = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	p = g
c:
	i = p
g:
	if i != 0 {
		goto L
	}
M:
	if i == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb != 25542440 {
		goto l
	}
	L = i
	goto F
H:
	i = n
	goto g
I:
	i = n
	goto g
J:
	i = n
	goto g
K:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	i = g
	goto g
L:
	if n != i {
		n = i
		goto G
	}
	goto M
y:
	N = 0
	m.StepsLeft = b - 1
	O = Fn6416(m, l0, 1, ad, 25355324)
	a = m.M
	b = m.StepsLeft
	if O == N {
		t = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	t = N
	goto d
k:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if az&64 != 0 {
		goto N
	}
	y = ch
O:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az&1024 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aA
	if y != 0 {
		goto Q
	}
	aC = 2
R:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aC
	m.StepsLeft = b - 1
	Fn8248(m, c+8, c+120)
	a = m.M
	b = m.StepsLeft
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aD != 0 {
		goto T
	}
	cT = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bs
	cU = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = cV
	aF = 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aG) <= uint32(aF) {
		goto U
	}
	aH = aG
V:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aH
	aI = base.I32_wrap_i64(br)
	if aI == 60 {
		goto W
	}
	aJ = aI
X:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aJ
	aK = 0
	aL = base.I32_wrap_i64(bs)
	if aL != 2147483647 {
		goto Y
	}
	aM = aK
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aM
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(aO) <= uint32(aN) {
		goto aa
	}
	aP = aO
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aP
	Q = c + 120
	cl = m.G0
	e = cl - 96
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if 12 <= uint32(R-1) {
		goto ac
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	cp = base.I32_rem_s(aS, int32(100))
	if cp != 0 {
		goto ad
	}
	aT = 15
ae:
	if aT&aS != 0 {
		goto af
	}
	aU = 25534637
ag:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(R+aU))))
	if base.B2i32(0 < S)&base.B2i32(S <= aV) != 0 {
		T = 1
		goto m
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = r
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = v
	aW = e + 80
	m.StepsLeft = b - 1
	cq = Fn622(m, aW, 1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = v
	aX = e - -64
	m.StepsLeft = b - 1
	cr = Fn622(m, aX, aV)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	m.StepsLeft = b - 1
	cs = Fn1788(m, e+32, base.F64_convert_i32_s(S), r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	m.StepsLeft = b - 1
	Fn1069(m, l0, 754, e)
	a = m.M
	b = m.StepsLeft
	T = r
m:
	m.G0 = e + 96
	if T == 0 {
		U = aK
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = ct
	cW = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(w))) = cZ
	if aE != 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
ai:
	U = 1
n:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aZ = U
	a0 = cv
	a1 = cu
	goto A
z:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cg
	x = B
	goto k
N:
	y = x + 8
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aA
	if y != 0 {
		goto aj
	}
	aB = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aB
	m.StepsLeft = b - 1
	Fn8247(m, c+8, c+120)
	a = m.M
	b = m.StepsLeft
	goto S
aj:
	aB = y
	goto ak
Q:
	aC = y
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8414569
	m.StepsLeft = b - 1
	Fn11038(m, l0, aD, c, 1)
	a = m.M
	b = m.StepsLeft
	U = 0
	goto n
U:
	aH = aF
	goto V
W:
	aJ = 59
	goto X
Y:
	aM = aL
	goto Z
aa:
	aP = aN
	goto ab
ac:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = z
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = u
	aQ = e + 80
	m.StepsLeft = b - 1
	cm = Fn622(m, aQ, 1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = u
	aR = e - -64
	m.StepsLeft = b - 1
	cn = Fn622(m, aR, 12)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	m.StepsLeft = b - 1
	co = Fn1788(m, e+32, base.F64_convert_i32_s(R), z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	m.StepsLeft = b - 1
	Fn1069(m, l0, 754, e+16)
	a = m.M
	b = m.StepsLeft
	T = 0
	goto m
ad:
	aT = 3
	goto ae
af:
	aU = 25534624
	goto ag
ah:
	aY = 60
	*(*int64)(unsafe.Add(a, uint32(aw))) = base.I64_extend_i32_s(aE) * (base.I64_extend_i32_s((ck*aY+cj)*aY+ci)*1000000000 + cT)
	goto ai
a:
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ab = base.I64_rem_s(bt, int64(1000000000))
	a7 = base.I32_wrap_i64(ab)
	if ab < 0 {
		goto al
	}
	W = a7
am:
	c0 = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	c1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+48)))
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(d)+44)))
	c3 = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cF = base.I32_rem_s(j, int32(100))
	if cF != 0 {
		goto an
	}
	a8 = 15
ao:
	if a8&j != 0 {
		goto ap
	}
	a9 = 25534708
aq:
	ba = 4
	cG = *(*int32)(unsafe.Add(a, uint32(k<<2+a9-ba)))
	bb = j - 1969
	bc = base.I32_div_s(bb, ba)
	bd = j - 1601
	be = 400
	bf = base.I32_div_s(bd, be)
	bg = j - 1901
	cH = base.I32_div_s(bg, int32(-100))
	X = 31
	cI = base.I32_rem_s(bg, int32(100))
	bu = c0 + (c1*60000 + c2*3600000 + c3*1000) + base.I64_extend_i32_s(cE+(cG+(bc+(bf+j*365+cH)+(bd-bf*be)>>(uint(X)%32)+int32(uint32(cI)>>(uint(X)%32))+(bb-bc<<2)>>(uint(X)%32)))-719051)*86400000
	bv = 1000
	bw = base.I64_div_s(bu, bv)
	ac = bu - bw*bv
	bh = base.I32_wrap_i64(ac)
	if ac < 0 {
		goto ar
	}
	bi = bh
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bj = cJ + cK*1000
	bk = 0
	if bk < bj {
		goto at
	}
	Y = bk
au:
	if 999999 <= Y {
		goto av
	}
	bl = Y
aw:
	D = bi*1000000 + bl
	cL = base.B2i32(999999999 < uint32(D))
	if 999999999 < uint32(D) {
		goto ax
	}
	Z = D
ay:
	A = Z - W
	if base.B2i32(0 < W) != base.B2i32(A < Z) {
		goto x
	}
	c4 = base.I64_div_s(bt, int64(-1000000000))
	bx = 63
	H = base.I64_extend_i32_s(A>>31) + (base.I64_extend_i32_u(cL) + (c4 + int64(uint64(ab)>>(uint(bx)%64)) + bw + ac>>(uint(bx)%64)))
	if -8640000000000 <= H {
		goto az
	}
aA:
	bn = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 730, bn, 1)
	a = m.M
	b = m.StepsLeft
	E = bn
	goto i
B:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	k = cw
	goto a
C:
	if j != -271821 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(C == 4)&base.B2i32(a2 == 19) == 0 {
		goto aB
	}
	s = 4
	cx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cx != 0 {
		k = s
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cy != 0 {
		k = s
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cz != 0 {
		k = s
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cA != 0 {
		k = s
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cB != 0 {
		k = s
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cC != 0 {
		k = s
		goto a
	}
	goto e
aB:
	a3 = 4
	if C == a3 {
		goto aC
	}
	a4 = base.B2i32(a3 < C)
aD:
	if a4 != 0 {
		k = C
		goto a
	}
	goto e
aC:
	a4 = base.B2i32(19 < a2)
	goto aD
D:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 14 <= cD {
		goto e
	}
	k = a5
	goto a
al:
	W = a7 + 1000000000
	goto am
an:
	a8 = 3
	goto ao
ap:
	a9 = 25534656
	goto aq
ar:
	bi = bh + 1000
	goto as
at:
	Y = bj
	goto au
av:
	bl = 999999
	goto aw
ax:
	Z = D - 1000000000
	goto ay
aE:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2))) = H
	E = 1
	goto i
az:
	if A < 0 {
		goto aF
	}
	aa = A
aG:
	if H == 8640000000000 {
		goto aH
	}
	bm = base.B2i32(H < 8640000000001)
aI:
	if bm != 0 {
		goto aE
	}
	goto aA
aF:
	aa = A + 1000000000
	goto aG
aH:
	bm = base.B2i32(aa == 0)
	goto aI
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ba, bb, bc, bd, be, W, X, Y, Z, aa, ab, bf, bg, l, ac int64
	var ad, ae, bh, bi, bj, af, ag, n, C, ah, ai, o, D, E, k, F int64
	var aj, ak, al, u, v, G, am, bk, bl, p, an, ao, H, ap, aq, ar int64
	var j, as, at, bm, I, bn, au, av int64
	var bo, b, bp, q, aw, ax, bq, ay, br, bs, az, aA, bt, aB, aC, aD int32
	var J, aE, aF, bu, bv, bw, aG, bx, aH, aI, by, aJ, aK, aL, aM, bz int32
	var bA, bB, aN, bC, bD, bE, bF, aO, aP, K, aQ, w, x, aR, bG, bH int32
	var bI, bJ, bK, L, aS, y, bL, N, bM, bN, O, aT, bO, bP, P, aU int32
	var aV, r, s, bQ, f, Q, z, bR, g, bS, bT, aW, aX, aY, aZ, a0 int32
	var a1, a2, A, R, bU, S, T, bV, d, a3, a4, bW, U, a5, B, a6 int32
	var bX, bY, a7, V, bZ, a8, a9, e, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, h, cc, cd, ce, cf, cg, ch, ci float64
	var cj, ck, cl, i, cm, cn, co, cp, cq, cr, cs, ct, cu, cv float64
	_ = bW
	t = 0
	bo = m.G0
	b = bo - 304
	m.G0 = b
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	ba = int64(*(*int8)(unsafe.Add(a, uint32(q+40))))
	b4 = *(*float64)(unsafe.Add(a, uint32(q+16)))
	bb = *(*int64)(unsafe.Add(a, uint32(q+24)))
	bc = *(*int64)(unsafe.Add(a, uint32(q+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = q
	*(*uint32)(unsafe.Add(a, uint32(b)+280)) = uint32(bc)
	*(*uint32)(unsafe.Add(a, uint32(b)+272)) = uint32(bb)
	aw = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ax
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_trunc_sat_f64_s(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba&4294967295 | -541165879296
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 192 | ay
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 248 | ay
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ax
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bs != 0 {
		goto k
	}
	az = 8637704
l:
	aA = b + 208
	m.StepsLeft = c - 1
	bt = Fn8327(m, l0, az, 8637704, aA)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		e = 0
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	aB = base.I32_wrap_i64(bd)
	aC = 255
	aD = aB & aC
	be = *(*int64)(unsafe.Add(a, uint32(b)+232))
	J = base.I32_wrap_i64(be)
	if aD != J&aC {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bw) < 2 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	X = W & -4294967296
	if X == -523986010112 {
		goto d
	}
	if X != -498216206336 {
		goto n
	}
	aJ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = base.I32_wrap_i64(W)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	if aK == 0 {
		a8 = aL
		a9 = aJ
		goto e
	}
	aM = 11
	m.StepsLeft = c - 1
	bz = Fn8059(m, l0, l1, b+104, 2, aM, aM, 6, b+176)
	a = m.M
	c = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	aN = 0
	if bz == aN {
		e = aN
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if 6 <= bC {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aP = 32
	Y = *(*int64)(unsafe.Add(a, uint32(aO+aP)))
	Z = -4294967296
	aa = Y & Z
	K = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ab = *(*int64)(unsafe.Add(a, uint32(K+aP)))
	if ab&Z != -541165879296 {
		goto p
	}
	if aa != -541165879296 {
		goto b
	}
	if base.I32_wrap_i64(ab) == base.I32_wrap_i64(Y) {
		goto f
	}
b:
	y = 0
	bL = *(*int32)(unsafe.Add(a, uint32(K+16)))
	m.StepsLeft = c - 1
	N = Fn5450(m, l0, bL, y)
	a = m.M
	c = m.StepsLeft
	if N == y {
		e = y
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+16)))
	m.StepsLeft = c - 1
	O = Fn5450(m, l0, bN, 0)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		goto q
	}
r:
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	e = y
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	m.G0 = b + 304
	m.StepsLeft = c
	return e
k:
	az = br
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	e = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bZ-16))) = base.I64_extend_i32_u(V) | -498216206336
	e = 1
	goto a
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	A = a2 - a1
	if base.B2i32(0 < a1) != base.B2i32(A < a2) {
		goto s
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	n = ag - af
	R = base.B2i32(0 < af) ^ base.B2i32(n < ag)
	if A < 0 {
		goto t
	}
	if R != 0 {
		goto g
	}
	S = A
	o = n
u:
	T = b + 48
	bV = m.G0
	d = bV - 96
	m.G0 = d
	a3 = aZ - 5
	if 7 <= uint32(a3) {
		goto v
	}
	D = *(*int64)(unsafe.Add(a, uint32(a3<<3)+uint32(_consts[92])))
	E = base.I64_extend_i32_u(a0)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D * E
	k = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(int64(uint64(D)>>(uint(k)%64))*E+int64(uint64(D&4227857385*E)>>(uint(k)%64))) >> (uint(k) % 64))
	F = 1000000000
	aj = o * F
	ak = aj + base.I64_extend_i32_s(S)
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + (base.I64_extend_i32_s(S>>31) + o>>63&-1000000000 + int64(uint64(int64(uint64(o)>>(uint(k)%64))*F+int64(uint64(o&4294967295*F)>>(uint(k)%64)))>>(uint(k)%64)))
	a4 = d - -64
	m.StepsLeft = c - 1
	Fn8051(m, a4, d, d+16, aY)
	a = m.M
	c = m.StepsLeft
	al = 0
	u = *(*int64)(unsafe.Add(a, uint32(d)+16))
	v = *(*int64)(unsafe.Add(a, uint32(d)+64))
	G = u * v
	if G != al {
		goto w
	}
	am = al
x:
	bk = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bl = *(*int64)(unsafe.Add(a, uint32(d)+72))
	p = 32
	an = int64(uint64(u) >> (uint(p) % 64))
	ao = int64(uint64(v) >> (uint(p) % 64))
	H = 4294967295
	ap = u & H
	aq = v & H
	ar = int64(uint64(ap*aq)>>(uint(p)%64)) + ap*ao
	j = bk*v + u*bl + an*ao + int64(uint64(ar)>>(uint(p)%64)) + int64(uint64(aq*an+ar&H)>>(uint(p)%64))
	bW = base.B2i32(j < 0)
	if j < 0 {
		goto y
	}
	as = j
z:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = as
	if j < 0 {
		goto A
	}
	at = G
B:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, a4, d+48, d+32)
	a = m.M
	c = m.StepsLeft
	bm = *(*int64)(unsafe.Add(a, uint32(d)+64))
	I = j >> 63
	bn = *(*int64)(unsafe.Add(a, uint32(d)+80))
	au = I ^ bn - I
	U = base.I32_wrap_i64(au)
	if U < 0 {
		goto C
	}
	a5 = U
D:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a5
	av = 63
	*(*int64)(unsafe.Add(a, uint32(T))) = I ^ bm + int64(uint64(j)>>(uint(av)%64)) + au<<32>>(uint(av)%64)
	m.G0 = d + 96
	B = 0
	a6 = b + 96
	base.MemoryFill(m, a6, B, int32(80))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	m.StepsLeft = c - 1
	bY = Fn7825(m, l0, T, bX, a6)
	a = m.M
	c = m.StepsLeft
	if bY == B {
		e = B
		goto a
	}
	if l1 == 0 {
		goto E
	}
F:
	m.StepsLeft = c - 1
	a7 = Fn7832(m, l0, b+96)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		e = B
		goto a
	}
	V = a7
	goto c
f:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if bf != bg {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bO != bP {
		goto i
	}
	P = 0
	aU = b + 96
	base.MemoryFill(m, aU, P, int32(80))
	m.StepsLeft = c - 1
	aV = Fn7832(m, l0, aU)
	a = m.M
	c = m.StepsLeft
	if aV == P {
		e = P
		goto a
	}
	V = aV
	goto c
d:
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 25769803787
	aY = 3
	aZ = 11
	a0 = aT
	goto h
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if 16 <= uint32(aD) {
		goto H
	}
	if 16 <= uint32(J&255) {
		goto G
	}
	aE = 15
	aF = 2
	bu = *(*int32)(unsafe.Add(a, uint32(J&aE<<(uint(aF)%32))+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(aB&aE<<(uint(aF)%32))+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	m.StepsLeft = c - 1
	Fn11038(m, l0, 749, b+32, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	m.StepsLeft = c - 1
	bx = Fn6542(m, l0, aG+8, b+48)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	if l1 != 0 {
		goto I
	}
	aH = 8520143
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aI != 0 {
		goto K
	}
L:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = by
	a9 = l0 + 12
	goto e
I:
	aH = 8481507
	goto J
K:
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
	goto L
o:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aY = bD
	aZ = bE
	a0 = bF
	goto h
p:
	if aa == -541165879296 {
		goto b
	}
	aQ = 24
	w = *(*int32)(unsafe.Add(a, uint32(K+aQ)))
	x = *(*int32)(unsafe.Add(a, uint32(aO+aQ)))
	aR = 0
	if w == x {
		goto M
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bG != bH {
		L = aR
		goto j
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bI&8 != 0 {
		goto N
	}
O:
	m.StepsLeft = c - 1
	bK = Fn5958(m, w, x)
	a = m.M
	c = m.StepsLeft
	L = bK
j:
	aS = L
P:
	if aS == 0 {
		goto b
	}
	goto f
M:
	aS = 1
	goto P
N:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ&8 != 0 {
		L = aR
		goto j
	}
	goto O
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	m.StepsLeft = c - 1
	Fn11038(m, l0, 734, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	goto r
i:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	s = b + 48
	m.StepsLeft = c - 1
	bQ = Fn8309(m, l0, b+264, aA, b+176, s)
	a = m.M
	c = m.StepsLeft
	if bQ == r {
		e = r
		goto a
	}
	f = b + 96
	Q = 0
	z = 80
	base.MemoryFill(m, f, Q, z)
	bR = m.G0
	g = bR - z
	m.G0 = g
	base.MemoryFill(m, g, Q, z)
	m.StepsLeft = c - 1
	bS = Fn7825(m, l0, b+z, 6, g)
	a = m.M
	c = m.StepsLeft
	if bS != 0 {
		goto Q
	}
	aW = Q
R:
	m.G0 = g + 80
	if aW == 0 {
		e = r
		goto a
	}
	if l1 == 0 {
		goto S
	}
T:
	m.StepsLeft = c - 1
	aX = Fn7832(m, l0, b+96)
	a = m.M
	c = m.StepsLeft
	if aX == 0 {
		e = r
		goto a
	}
	V = aX
	goto c
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b5 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	ac = base.I64_trunc_sat_f64_s(b5)
	ad = *(*int64)(unsafe.Add(a, uint32(s)+24))
	ae = ac + ad
	if base.B2i32(ac < 0) != base.B2i32(ae < ad) {
		goto U
	}
	bh = *(*int64)(unsafe.Add(a, uint32(s)))
	bi = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	b6 = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = b6
	b7 = *(*float64)(unsafe.Add(a, uint32(g)+64))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = b7
	b8 = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = b8
	b9 = *(*float64)(unsafe.Add(a, uint32(g)+48))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = b9
	ca = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ca
	cb = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cb
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i64_s(ae)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i64_s(bj)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i64_s(bi)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i64_s(bh)
	m.StepsLeft = c - 1
	bT = Fn7827(m, l0, f)
	a = m.M
	c = m.StepsLeft
	aW = bT
	goto R
S:
	h = float64(0)
	cc = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = base.F64_sub(h, cc)
	cd = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_sub(h, cd)
	ce = *(*float64)(unsafe.Add(a, uint32(b)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = base.F64_sub(h, ce)
	cf = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(h, cf)
	cg = *(*float64)(unsafe.Add(a, uint32(b)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = base.F64_sub(h, cg)
	ch = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_sub(h, ch)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_sub(h, ci)
	cj = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_sub(h, cj)
	ck = *(*float64)(unsafe.Add(a, uint32(b)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_sub(h, ck)
	cl = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(h, cl)
	goto T
t:
	C = n - 1
	bU = base.B2i32(n <= C)
	if R|bU != 0 {
		goto g
	}
	if n <= C {
		goto V
	}
	ah = C
W:
	if R != 0 {
		goto X
	}
	ai = ah
Y:
	S = A + 1000000000
	o = ai
	goto u
V:
	ah = 0
	goto W
X:
	ai = -1
	goto Y
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
w:
	am = -1
	goto x
y:
	as = am - j
	goto z
A:
	at = 0 - G
	goto B
C:
	a5 = U + 1000000000
	goto D
E:
	i = float64(0)
	cm = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = base.F64_sub(i, cm)
	cn = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_sub(i, cn)
	co = *(*float64)(unsafe.Add(a, uint32(b)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = base.F64_sub(i, co)
	cp = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(i, cp)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = base.F64_sub(i, cq)
	cr = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_sub(i, cr)
	cs = *(*float64)(unsafe.Add(a, uint32(b)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_sub(i, cs)
	ct = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_sub(i, ct)
	cu = *(*float64)(unsafe.Add(a, uint32(b)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_sub(i, cu)
	cv = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(i, cv)
	goto F
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, bK, b, bL, x, ai, aj, ak, o, al, y, z, am, A, bM, bN int32
	var an, B, ao, C, D, ap, bO, E, F, G, p, H, bP, bQ, aq, ar int32
	var I, J, K, L, as, N, at, bR, au, bS, bT, av, k, bU, bV, bW int32
	var bX, O, aw, ax, P, ay, az, Q, q, R, aA, aB, bY, aC, bZ, r int32
	var S, aD, b0, aE, b1, b2, d, s, b3, b4, T, b5, b6, e, U, b7 int32
	var V, b8, W, aF, X, Y, aG, b9, aH, aI, aJ, aK, aL, aM, aN, f int32
	var g, aO, ca, aP, cb, aQ, cc, aR, cd, t, ce, cf, cg, ch, aS, aT int32
	var aU, ci, cj, ck, aV, cl, aW, cm, aX, cn, Z, co, cp, cq, aY, cr int32
	var aZ, cs, a0, aa, a1, ct, a2, cu, j, cv, a3, a4, cw, cx, a5, ab int32
	var cy, a6, u, a7, v, a8, cz, a9, ba, cA, bb, cB, cC, cD, cE, ac int32
	var cF, bc, cG, cH, cI, cJ, bd, cK, be, cL, bf, bg, cM, bh, cN, bi int32
	var bj, h, cO, bk, ad, bl, bm, cP, bn, cQ, cR, bo, bp, cS, cT, l int32
	var cU, w, ae, bq, cV, cW, cX, br, cY, af, ag, cZ, bs, bt, bu, bv int32
	var bw, bx, c0, by, bz, c1, c2, c3, c4, bA, c5, bB, c6, bC, c7, n int32
	var bD, c8, c9, da, bE, db, bF, dc, bG, dd, bH, bI, bJ, i int32
	ah = 0
	bK = m.G0
	b = bK - 240
	m.G0 = b
	bL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ah < bL {
		i = ah
		goto a
	}
	x = 1
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap <= 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	F = ap
	G = ai
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(uint32(F+G) >> 1)
	H = *(*int32)(unsafe.Add(a, uint32(bO+p<<2)))
	if 0 <= H {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aq = bQ + H&2147483647
v:
	m.StepsLeft = c - 1
	ar = Fn1015(m, l2, aq)
	a = m.M
	c = m.StepsLeft
	if ar < 0 {
		goto w
	}
	if ar == 0 {
		K = p
		L = E
		goto m
	}
	I = F
	J = p + 1
x:
	if J < I {
		F = I
		G = J
		goto t
	}
	k = 0
c:
	if k == 0 {
		i = x
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+32))
	m.StepsLeft = c - 1
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, l3, l6, l7)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bX {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	if O == 0 {
		i = x
		goto a
	}
	if O <= 0 {
		goto n
	}
	aw = O * 12
	if aw != 0 {
		goto z
	}
	P = 25542640
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ay != 25542640 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l5))) = P
	az = *(*int32)(unsafe.Add(a, uint32(l6)))
	if az <= 0 {
		bJ = az
		goto o
	}
	Q = l0 + 4
	q = 0
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = bW + q<<2
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	switch aA {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	r = base.I32_rem_u_s(aA&16777215, int32(19683))
	S = 27
	aD = base.I32_div_u_s(r, S)
	b0 = base.I32_rem_u_s(aD, S)
	aE = 96
	b1 = b0 | aE
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(b1)
	b2 = r - aD*S | aE
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(b2)
	d = b + 172
	s = b + 236
	if 729 <= uint32(r) {
		goto G
	}
	T = 2
H:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if s != 0 {
		goto I
	}
b:
	Z = P + q*12
	m.StepsLeft = c - 1
	co = Fn8528(m, Q, b+172, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 25837860
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if cp&4 == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aY = cq - 4
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cr - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a0 = cs - 4
	if a0 == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
f:
	aa = *(*int32)(unsafe.Add(a, uint32(R)))
	switch aa {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	if 3573547007 < uint32(aa) {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>22)&1020)+uint32(_consts[93])))
	if j == 0 {
		goto g
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))))
	if cv <= 0 {
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))))
	if a3 != 0 {
		goto L
	}
g:
	a4 = 25544530
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	cw = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
d:
	m.StepsLeft = c - 1
	cH = Fn8528(m, Q, b+108, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if cI&4 == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bd = cJ - 4
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cK - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bf = cL - 4
	if bf == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
h:
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 2 <= uint32(bg) {
		goto M
	}
N:
	bh = 25544530
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	cN = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
e:
	m.StepsLeft = c - 1
	c8 = Fn8528(m, Q, b+44, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if c9&4 == 0 {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bE = da - 4
	db = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = db - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bG = dc - 4
	if bG == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, bG)
	a = m.M
	c = m.StepsLeft
i:
	dd = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dd <= 0 {
		goto O
	}
	i = 0
a:
	m.G0 = b + 240
	m.StepsLeft = c
	return i
m:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+K<<2)))
	av = bT
Q:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = av
	k = 1
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak <= 0 {
		goto R
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+20))
	y = ak
	z = ai
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = y + z
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aj+am&-2))))
	if A < al {
		goto T
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	an = bN + A + (0 - al)
U:
	B = int32(uint32(am) >> 1)
	m.StepsLeft = c - 1
	ao = Fn1015(m, l2, an)
	a = m.M
	c = m.StepsLeft
	if ao < 0 {
		goto V
	}
	if ao == 0 {
		K = B
		L = o
		goto m
	}
	C = y
	D = B + 1
W:
	if D < C {
		y = C
		z = D
		goto S
	}
	k = 0
	goto c
R:
	k = 0
	goto c
T:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = bM + A
	goto U
V:
	C = B
	D = z
	goto W
s:
	k = 0
	goto c
u:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aq = bP + H
	goto v
w:
	I = p
	J = G
	goto x
P:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(as+K<<1))))
	at = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if at <= N {
		goto X
	}
	au = N
Y:
	av = au | 1610612736
	goto Q
X:
	bR = *(*int32)(unsafe.Add(a, uint32(L)+28))
	au = bR + (N - at)
	goto Y
y:
	i = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bJ * 3
	i = x
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	i = 0
	goto a
z:
	m.StepsLeft = c - 1
	ax = Fn1061(m, aw)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto n
	}
	P = ax
	goto A
B:
	m.StepsLeft = c - 1
	Fn1062(m, ay)
	a = m.M
	c = m.StepsLeft
	goto C
F:
	aC = 25544532
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aC
	bZ = 136
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	goto b
E:
	aB = 25544530
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aB
	bY = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	goto b
G:
	b3 = base.I32_div_u_s(r, int32(729))
	b4 = b3 + 96
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(b4)
	T = 3
	goto H
I:
	if T < 0 {
		goto Z
	}
	e = T
aa:
	U = 0
	m.StepsLeft = c - 1
	b7 = Fn8754(m, d, e, e, U, U, U)
	a = m.M
	c = m.StepsLeft
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if b7 != 0 {
		goto ab
	}
	if V&4 == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = ck - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cl - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = cm - 4
	if aX == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
j:
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto b
Z:
	m.StepsLeft = c - 1
	b6 = Fn1018(m, s)
	a = m.M
	c = m.StepsLeft
	e = b6
	goto aa
ab:
	if 0 < e {
		goto ac
	}
	aU = V
ad:
	ci = aU&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ci)
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	cj = aT | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cj)
	goto b
ac:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V&2 != 0 {
		goto af
	}
	W = b8
ag:
	aF = e & 7
	if aF == 0 {
		goto ah
	}
	X = s
	Y = W
	aG = aF
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(b9)
	aH = Y + 2
	aI = 1
	aJ = X + aI
	aK = aG - aI
	if aK != 0 {
		X = aJ
		Y = aH
		aG = aK
		goto ai
	}
	aL = aJ
	aM = aH
	aN = e & -8
aj:
	if 8 <= uint32(e) {
		goto ak
	}
al:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(e) {
		goto ae
	}
	aU = aT
	goto ad
af:
	W = b + 178
	goto ag
ah:
	aL = s
	aM = W
	aN = e
	goto aj
ak:
	f = aL
	g = aM
	aO = aN + 8
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ca)
	aP = 2
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+aP))) = uint16(cb)
	aQ = 4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+aP))))
	*(*uint16)(unsafe.Add(a, uint32(g+aQ))) = uint16(cc)
	aR = 6
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+aR))) = uint16(cd)
	t = 8
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	*(*uint16)(unsafe.Add(a, uint32(g+t))) = uint16(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+aR))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(ch)
	aS = aO - t
	if t < aS {
		f = f + t
		g = g + 16
		aO = aS
		goto am
	}
	goto al
K:
	a2 = 25544542
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	cu = 200
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	goto d
J:
	a1 = 25544530
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	ct = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	goto d
L:
	cx = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	a5 = 4
	ab = 0
	m.StepsLeft = c - 1
	cy = Fn8754(m, b+108, a5, a5, ab, ab, ab)
	a = m.M
	c = m.StepsLeft
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if cy != 0 {
		goto an
	}
	if a6&4 == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ac = cE - 4
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	bc = cF - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc
	if bc != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, ac)
	a = m.M
	c = m.StepsLeft
p:
	cG = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cG)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	goto d
an:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = 2
	v = a6 & a7
	if v != 0 {
		goto ao
	}
	a8 = u + a7
ap:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(cz)
	if v != 0 {
		goto aq
	}
	a9 = u
ar:
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(a3)
	if v != 0 {
		goto as
	}
	ba = u + 4
at:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))))
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(cA)
	if v != 0 {
		goto au
	}
	bb = u + 6
av:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	cD = cC&31 | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cD)
	goto d
ao:
	a8 = b + 116
	goto ap
aq:
	a9 = b + 114
	goto ar
as:
	ba = b + 118
	goto at
au:
	bb = b + 120
	goto av
aw:
	bi = bg & 16777215
	bj = base.I32_div_u_s(bi, int32(19683))
	if uint32(bi) < 14348907 {
		goto ax
	}
	h = bj - 729
ay:
	if uint32(h) <= 26 {
		goto az
	}
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	ag = 0
	m.StepsLeft = c - 1
	cZ = Fn8754(m, b+44, af, af, ag, ag, ag)
	a = m.M
	c = m.StepsLeft
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cZ != 0 {
		goto aA
	}
	if bs&4 == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bA = c4 - 4
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bC = c6 - 4
	if bC == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, bC)
	a = m.M
	c = m.StepsLeft
k:
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	goto e
M:
	cM = *(*int32)(unsafe.Add(a, uint32(l7)))
	if cM <= 0 {
		goto aw
	}
	goto N
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	goto e
q:
	if n <= 1023 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	bD = 65512
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n + 1
	goto l
ax:
	h = bj
	goto ay
az:
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if !(h < cO) {
		*(*int32)(unsafe.Add(a, uint32(l7))) = 2
		br = 25544530
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
		cY = 8
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cY)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bk != 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+h<<2)))
	bo = cR
aE:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bo
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bp
	cS = *(*int32)(unsafe.Add(a, uint32(l3)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	m.StepsLeft = c - 1
	l = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, l3, b+236, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	if l == bp {
		goto aF
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if -1 <= w {
		goto aG
	}
aH:
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	goto l
aD:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(bk+h<<1))))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	if bm <= ad {
		goto aI
	}
	bn = ad
aJ:
	bo = bn | 1610612736
	goto aE
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	bn = cP + (ad - bm)
	goto aJ
aF:
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cU)
	goto l
aG:
	if w == -1 {
		goto aK
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(l+w<<1))))
	if cW == 0 {
		n = w
		goto q
	}
	goto aH
aK:
	ae = 0
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = ae + 2
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(l+ae))))
	if cV != 0 {
		ae = bq
		goto aL
	}
	n = (bq - 2) >> 1
	goto q
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bu = 2
	bv = bs & bu
	if bv != 0 {
		goto aM
	}
	bw = bt + bu
aN:
	bx = base.I32_div_u_s(h&65535, int32(27))
	c0 = (bx | 64) & 255
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(c0)
	if bv != 0 {
		goto aO
	}
	by = bt
aP:
	bz = 64
	c1 = (h - bx*27 | bz) & 255
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(c1)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	c3 = c2&31 | bz
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(c3)
	goto e
aM:
	bw = b + 52
	goto aN
aO:
	by = b + 50
	goto aP
aB:
	bD = n<<5 | 8
	goto aC
O:
	bH = q + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bI <= bH {
		bJ = bI
		goto o
	}
	q = bH
	goto D
}
func Fn8861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gV, c, dH, bB, dI, ae, gW, dJ, dK, bC, dL, dM, bD, dN, dO, dP int32
	var bE, dQ, Q, af, aH, dR, dS, dT, bF, dU, dV, bG, aI, dW, bH, aJ int32
	var aK, bI, dX, dY, dZ, d0, ao, gX, d1, d2, d3, bJ, aL, bK, bL, d4 int32
	var d5, bM, d6, d7, d8, d9, ea, eb, gY, ec, bN, gZ, q, g0, ed, ee int32
	var ef, bO, eg, eh, ei, bP, ej, bQ, ek, bR, el, em, R, ag, aM, en int32
	var eo, ep, bS, eq, er, bT, aN, es, bU, aO, aP, bV, et, eu, ev, ew int32
	var ap, bW, ex, bX, bY, bZ, aQ, ey, b0, b1, ez, b2, g1, S, g2, g3 int32
	var b3, eA, eB, eC, g4, b4, g5, g6, r, b5, g7, b6, b7, g8, g9, b8 int32
	var eD, eE, eF, ha, b9, hb, aR, ca, hc, aS, eG, cb, eH, cc, cd, ce int32
	var aT, eI, cf, cg, aU, hd, ch, ci, eJ, eK, he, L, cj, ck, aq, ar int32
	var n, aV, hf, hg, cl, hh, hi, hj, hk, hl, hm, hn, eL, ho, aW, cm int32
	var hp, aX, hq, aY, hr, hs, cn, co, aZ, ht, eM, hu, a0, cp, hv, a1 int32
	var hw, a2, hx, hy, cq, cr, cs, eN, hz, hA, hB, a3, hC, hD, hE, ct int32
	var cu, cv, eO, eP, eQ, cw, eR, cx, cy, hF, eS, h, T, a4, k, cz int32
	var s, hG, eT, eU, hH, t, cA, as, eV, hI, eW, hJ, hK, cB, hL, hM int32
	var hN, cC, hO, eX, eY, hP, hQ, hR, hS, eZ, hT, hU, f, at, ah, cD int32
	var u, hV, cE, au, e0, hW, e1, hX, hY, cF, hZ, h0, h1, cG, h2, e2 int32
	var e3, h3, h4, h5, h6, e4, h7, h8, d, U, a5, cH, v, h9, e5, e6 int32
	var ia, w, cI, av, e7, ib, e8, ic, id, cJ, ie, ig, ih, ii, ij, e9 int32
	var fa, ik, il, im, in, fb, io, ip, V, a6, ai, cK, x, iq, fc, fd int32
	var ir, y, cL, aw, fe, is, ff, it, iu, cM, iv, iw, ix, iy, iz, fg int32
	var fh, iA, iB, iC, iD, fi, iE, iF, K, fj, iG, fk, fl, j, iH, i int32
	var W, a7, cN, z, iI, fm, fn, iJ, A, cO, ax, fo, iK, fp, iL, iM int32
	var cP, iN, iO, iP, cQ, iQ, fq, fr, iR, iS, iT, iU, fs, iV, iW, g int32
	var ay, aj, cR, B, iX, cS, az, ft, iY, fu, iZ, i0, cT, i1, i2, i3 int32
	var cU, i4, fv, fw, i5, i6, i7, i8, fx, i9, ja, e, X, a8, cV, C int32
	var jb, fy, fz, jc, D, cW, aA, fA, jd, fB, je, jf, cX, jg, jh, ji int32
	var jj, jk, fC, fD, jl, jm, jn, jo, fE, jp, jq, N, cY, cZ, aB, aC int32
	var o, a9, jr, js, c0, jt, ju, jv, jw, jx, jy, jz, fF, jA, ba, c1 int32
	var jB, bb, jC, bc, jD, jE, c2, c3, bd, jF, fG, jG, be, c4, jH, bf int32
	var jI, bg, jJ, jK, c5, c6, c7, fH, jL, jM, jN, Y, bh, ak, c8, E int32
	var jO, fI, fJ, jP, F, c9, aD, fK, jQ, fL, jR, jS, da, jT, jU, jV int32
	var jW, jX, fM, fN, jY, jZ, j0, j1, fO, j2, j3, j4, fP, j5, fQ, j6 int32
	var fR, O, fS, P, db, dc, aE, p, bi, j7, j8, dd, j9, ka, kb, kc int32
	var kd, ke, kf, fT, kg, bj, de, kh, bk, ki, bl, kj, kk, df, dg, bm int32
	var kl, fU, km, bn, dh, kn, bo, ko, bp, kp, kq, di, dj, dk, fV, kr int32
	var ks, kt, bq, ku, kv, kw, dl, dm, dn, fW, fX, fY, do, fZ, dp, dq int32
	var kx, f0, ky, f1, l, Z, br, al, dr, G, kz, f2, f3, kA, H, ds int32
	var aF, f4, kB, f5, kC, kD, dt, kE, kF, kG, kH, kI, f6, f7, kJ, kK int32
	var kL, kM, f8, kN, kO, du, kP, kQ, I, kR, f9, ga, gb, dv, gc, gd int32
	var ge, dw, gf, dx, gg, dy, gh, gi, aa, am, bs, gj, gk, gl, dz, gm int32
	var gn, dA, bt, gp, dB, bu, bv, dC, gq, gr, gs, gt, ab, kS, gu, kT int32
	var J, bw, kU, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, ac, an int32
	var bx, gG, gH, gI, dD, gJ, gK, dE, by, gL, dF, bz, bA, dG, gM, gN int32
	var gO, gP, ad, kV, gQ, kW, gR, kX, gS, kY, kZ, gT, aG int32
	var gU, k0, k1, k2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hd, hf, hn, hs, hy, hB, hL, hZ, ie, ii, iv, iy, iN, i1, jg, jj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jr, jz, jE, jK, jN, jT, jW, j7, kf, kk, kq, kt, kE, kH
	gV = m.G0
	c = gV - 624
	m.G0 = c
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(dH)
	bB = c + 548
	dI = c + 269
	ae = c + 32
	if (l1^ae)&3 != 0 {
		goto ak
	}
	if l1&3 == 0 {
		Q = l1
		af = ae
		goto p
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(dJ)
	if dJ == 0 {
		goto j
	}
	dK = c + 33
	bC = l1 + 1
	if bC&3 == 0 {
		goto al
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dL)
	if dL == 0 {
		goto j
	}
	dM = c + 34
	bD = l1 + 2
	if bD&3 == 0 {
		goto am
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(dN)
	if dN == 0 {
		goto j
	}
	dO = 3
	dP = c + 35
	bE = l1 + dO
	if bE&dO == 0 {
		goto an
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(dQ)
	if dQ == 0 {
		goto j
	}
	Q = l1 + 4
	af = c + 36
p:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	dR = -2139062144
	if (16843008-aH|aH)&dR != dR {
		bH = Q
		aJ = aH
		aK = af
		goto x
	}
	dS = Q
	dT = aH
	bF = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dT
	dU = 4
	dV = bF + dU
	bG = dS + dU
	aI = *(*int32)(unsafe.Add(a, uint32(bG)))
	dW = -2139062144
	if (16843008-aI|aI)&dW == dW {
		dS = bG
		dT = aI
		bF = dV
		goto ao
	}
	bH = bG
	aJ = aI
	aK = dV
x:
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aJ)
	if aJ&255 == 0 {
		goto j
	}
	bI = bH + 1
	dX = aK
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 1
	dZ = dX + dY
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(d0)
	if d0 != 0 {
		bI = bI + dY
		dX = dZ
		goto ap
	}
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ao = Fn8862(m, l1, l0, l7)
	a = m.M
	b = m.StepsLeft
	gX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < gX {
		goto aq
	}
	m.StepsLeft = b - 1
	d1 = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if d1 == 0 {
		goto ar
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d2 == 0 {
		goto as
	}
	d3 = 1
	bJ = l1 + d3
	aL = l2
	bK = d1 - d3
	bL = d2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 0
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if base.B2i32(bK == d4)|(base.B2i32(bL != d5)|base.B2i32(d5 == d4)) != 0 {
		d8 = aL
		d9 = bL
		goto au
	}
	bM = 1
	d6 = aL + bM
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if d7 != 0 {
		bJ = bJ + bM
		aL = d6
		bK = bK - bM
		bL = d7
		goto at
	}
	d8 = d6
	d9 = 0
au:
	ea = d8
	eb = d9
av:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	ec = eb - gY
aw:
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(base.B2i32(ec == 0))
	bN = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if bN != 0 {
		goto ax
	}
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if (q^l1)&3 != 0 {
		goto ay
	}
	if q&3 == 0 {
		R = q
		ag = l1
		goto q
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ed)
	if ed == 0 {
		goto l
	}
	ee = 1
	ef = l1 + ee
	bO = q + ee
	if bO&3 == 0 {
		goto az
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(eg)
	if eg == 0 {
		goto l
	}
	eh = 2
	ei = l1 + eh
	bP = q + eh
	if bP&3 == 0 {
		goto aA
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(ej)
	if ej == 0 {
		goto l
	}
	bQ = 3
	ek = l1 + bQ
	bR = q + bQ
	if bR&bQ == 0 {
		goto aB
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(el)
	if el == 0 {
		goto l
	}
	em = 4
	R = q + em
	ag = l1 + em
q:
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	en = -2139062144
	if (16843008-aM|aM)&en != en {
		bU = R
		aO = aM
		aP = ag
		goto y
	}
	eo = R
	ep = aM
	bS = ag
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ep
	eq = 4
	er = bS + eq
	bT = eo + eq
	aN = *(*int32)(unsafe.Add(a, uint32(bT)))
	es = -2139062144
	if (16843008-aN|aN)&es == es {
		eo = bT
		ep = aN
		bS = er
		goto aC
	}
	bU = bT
	aO = aN
	aP = er
y:
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aO)
	if aO&255 == 0 {
		goto l
	}
	bV = bU + 1
	et = aP
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = 1
	ev = et + eu
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(ew)
	if ew != 0 {
		bV = bV + eu
		et = ev
		goto aD
	}
l:
	ap = ao
aE:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if base.B2i32(bW == 0)|base.B2i32(bW != ex) != 0 {
		b0 = bW
		b1 = ex
		goto z
	}
	bX = l1 + 1
	bY = 8409832
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if aQ == 0 {
		b0 = aQ
		b1 = bZ
		goto z
	}
	ey = 1
	if aQ == bZ {
		bX = bX + ey
		bY = bY + ey
		goto aF
	}
	b0 = aQ
	b1 = bZ
z:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(base.B2i32(b0-b1 == ez))
	if bN == ez {
		goto v
	}
	m.StepsLeft = b - 1
	b2 = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto v
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+(l1-dH)))))
	if g1 == 95 {
		goto v
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = S
	*(*uint8)(unsafe.Add(a, uint32(bB)+16)) = uint8(S)
	gU = 0
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = gU
	*(*int64)(unsafe.Add(a, uint32(bB))) = gU
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 25543348
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k0
	m.StepsLeft = b - 1
	Fn8631(m, c+24, S, S, S, c+544, S, c+432)
	a = m.M
	b = m.StepsLeft
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	if g2 == S {
		goto aG
	}
v:
	m.StepsLeft = b - 1
	g3 = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	b3 = g3 + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 0
	if b3 == eA {
		b4 = eA
		goto aI
	}
	eB = b3 - 1
	eC = eB + l1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if g4 != 95 {
		b3 = eB
		goto aH
	}
	b4 = eC
aI:
	if b4 == 0 {
		goto aJ
	}
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(g5)
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(g6)
aK:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if kY == 0 {
		goto aL
	}
	gT = 1
aM:
	if bN == 0 {
		aG = ap
		goto r
	}
	if gT != 0 {
		goto j
	}
	aG = ap
r:
	m.G0 = c + 624
	m.StepsLeft = b
	return aG
ak:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bH = l1
	aJ = gW
	aK = ae
	goto x
al:
	Q = bC
	af = dK
	goto p
am:
	Q = bD
	af = dM
	goto p
an:
	Q = bE
	af = dP
	goto p
aq:
	aG = 0
	goto r
ar:
	ec = 0
	goto aw
as:
	ea = l2
	eb = 0
	goto av
ax:
	gZ = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = -128
	ap = 0
	goto aE
ay:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bU = q
	aO = g0
	aP = l1
	goto y
az:
	R = bO
	ag = ef
	goto q
aA:
	R = bP
	ag = ei
	goto q
aB:
	R = bR
	ag = ek
	goto q
k:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if kV == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if gQ == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, gQ)
	a = m.M
	b = m.StepsLeft
A:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	if kW == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if gR == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, gR)
	a = m.M
	b = m.StepsLeft
B:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+552)))
	if kX == 0 {
		goto C
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if gS == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, gS)
	a = m.M
	b = m.StepsLeft
C:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(ad)
	if ad == 0 {
		aG = ap
		goto r
	}
	goto aK
aN:
	J = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bw = J + 25839776
	if (bw^l1)&3 != 0 {
		goto aO
	}
	if bw&3 == 0 {
		ac = bw
		an = l1
		goto s
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(gv)
	if gv == 0 {
		goto m
	}
	gw = l1 + 1
	gx = J + 25839777
	if gx&3 == 0 {
		goto aP
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[101]))))
	*(*uint8)(unsafe.Add(a, uint32(gw))) = uint8(gy)
	if gy == 0 {
		goto m
	}
	gz = l1 + 2
	gA = J + 25839778
	if gA&3 == 0 {
		goto aQ
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(gB)
	if gB == 0 {
		goto m
	}
	gC = 3
	gD = l1 + gC
	gE = J + 25839779
	if gE&gC == 0 {
		goto aR
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(gF)
	if gF == 0 {
		goto m
	}
	ac = J + 25839780
	an = l1 + 4
s:
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	gG = -2139062144
	if (16843008-bx|bx)&gG != gG {
		dF = ac
		bz = bx
		bA = an
		goto D
	}
	gH = ac
	gI = bx
	dD = an
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = gI
	gJ = 4
	gK = dD + gJ
	dE = gH + gJ
	by = *(*int32)(unsafe.Add(a, uint32(dE)))
	gL = -2139062144
	if (16843008-by|by)&gL == gL {
		gH = dE
		gI = by
		dD = gK
		goto aS
	}
	dF = dE
	bz = by
	bA = gK
D:
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(bz)
	if bz&255 == 0 {
		goto m
	}
	dG = dF + 1
	gM = bA
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = 1
	gO = gM + gN
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	*(*uint8)(unsafe.Add(a, uint32(gO))) = uint8(gP)
	if gP != 0 {
		dG = dG + gN
		gM = gO
		goto aT
	}
m:
	ad = 1
	goto k
aJ:
	kT = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(kT)
	aG = ap
	goto r
aG:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = r
	b5 = 40
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = c + 553
	*(*uint16)(unsafe.Add(a, uint32(c)+552)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = c + 497
	*(*uint16)(unsafe.Add(a, uint32(c)+496)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = c + 441
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(r)
	m.StepsLeft = b - 1
	g7 = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = g7
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l1
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(b6)
	b7 = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = b7
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = b7
	k1 = *(*int64)(unsafe.Add(a, uint32(c)+204))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k1
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = c + 544
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = c + 488
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c + 432
	m.StepsLeft = b - 1
	Fn8631(m, c+16, c+376, c+320, c+260, r, r, c+600)
	a = m.M
	b = m.StepsLeft
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if r < g8 {
		goto aU
	}
	if l3 == 0 {
		goto aV
	}
aW:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = c + 385
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(c)+484))
	he = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if he != 0 {
		goto aX
	}
	if eK == 0 {
		goto aY
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = K
	fj = 40
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = c + 329
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = dI
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(K)
	m.StepsLeft = b - 1
	iG = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = iG
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = ae
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(fk)
	fl = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fl
	*(*uint8)(unsafe.Add(a, uint32(c)+620)) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = fl
	k2 = *(*int64)(unsafe.Add(a, uint32(c)+604))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k2
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = c + 260
	j = c + 316
	m.StepsLeft = b - 1
	Fn8631(m, c+8, c+204, c+612, K, K, K, j)
	a = m.M
	b = m.StepsLeft
	iH = *(*int32)(unsafe.Add(a, uint32(c)+312))
	i = c + 376
	W = *(*int32)(unsafe.Add(a, uint32(c)+544))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	cN = m.G0
	z = cN + -64
	m.G0 = z
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	if K < iI {
		g = i
		goto a
	}
	fm = 0
	if W|base.B2i32(a7 == fm) != 0 {
		goto aZ
	}
	fn = fm
a0:
	if fn == 0 {
		goto a1
	}
	if a7 < 0 {
		goto a2
	}
	A = a7
a3:
	if A <= 0 {
		g = i
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fo = cO + ax
	if fo == W {
		goto a4
	}
	if base.B2i32(uint32(W) < uint32(cO))|base.B2i32(uint32(fo) <= uint32(W)) != 0 {
		goto E
	}
	iM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A < iM-ax {
		goto E
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = cP
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cN + -47
	m.StepsLeft = b - 1
	iN = Fn8440(m, cN+-56, W, A, j)
	a = m.M
	b = m.StepsLeft
	iO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(z)+60))
	m.StepsLeft = b - 1
	cQ = Fn8440(m, i, iO, iP, j)
	a = m.M
	b = m.StepsLeft
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if iQ == cP {
		g = cQ
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fq == 25542640 {
		g = cQ
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, fq)
	a = m.M
	b = m.StepsLeft
	g = cQ
a:
	m.G0 = z - -64
	ay = 8539362
	aj = 1
	cR = m.G0
	B = cR + -64
	m.G0 = B
	iX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < iX {
		e = g
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ft = cS + az
	if ft == ay {
		goto a5
	}
	if base.B2i32(uint32(ay) < uint32(cS))|base.B2i32(uint32(ft) <= uint32(ay)) != 0 {
		goto F
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aj < i0-az {
		goto F
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = cT
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cR + -47
	m.StepsLeft = b - 1
	i1 = Fn8440(m, cR+-56, ay, aj, j)
	a = m.M
	b = m.StepsLeft
	i2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	cU = Fn8440(m, g, i2, i3, j)
	a = m.M
	b = m.StepsLeft
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if i4 == cT {
		e = cU
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if fv == 25542640 {
		e = cU
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	e = cU
h:
	m.G0 = B - -64
	if iH != 0 {
		goto a6
	}
	N = c + 204
	cY = c + 544
	cZ = c + 432
	aB = 0
	aC = m.G0
	o = aC + -64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(N)+8)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(N))) = c + 213
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = aB
	a9 = aC + -4
	m.StepsLeft = b - 1
	jr = Fn8440(m, N, 8469593, 4, a9)
	a = m.M
	b = m.StepsLeft
	js = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	if js != 0 {
		goto a7
	}
a8:
	jG = *(*int32)(unsafe.Add(a, uint32(cY)))
	be = 25847648
	c4 = 25856176
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = base.I32_div_s((c4-be)>>2, int32(4))
	bf = be + jH<<3
	jI = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.StepsLeft = b - 1
	bg = Fn1015(m, jG, jI+25842736)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto ba
	}
	jK = base.B2i32(bg < 0)
	if bg < 0 {
		goto bb
	}
	c5 = bf + 8
bc:
	if bg < 0 {
		goto bd
	}
	c6 = c4
be:
	if uint32(c5) < uint32(c6) {
		be = c5
		c4 = c6
		goto a9
	}
G:
	m.G0 = o - -64
	Y = *(*int32)(unsafe.Add(a, uint32(c)+204))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ak = c + 316
	c8 = m.G0
	E = c8 + -64
	m.G0 = E
	jO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 0 < jO {
		goto b
	}
	fI = 0
	if Y|base.B2i32(bh == fI) != 0 {
		goto bf
	}
	fJ = fI
bg:
	if fJ == 0 {
		goto bh
	}
	if bh < 0 {
		goto bi
	}
	F = bh
bj:
	if F <= 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fK = c9 + aD
	if fK == Y {
		goto bk
	}
	if base.B2i32(uint32(Y) < uint32(c9))|base.B2i32(uint32(fK) <= uint32(Y)) != 0 {
		goto H
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F < jS-aD {
		goto H
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = da
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c8 + -47
	m.StepsLeft = b - 1
	jT = Fn8440(m, c8+-56, Y, F, ak)
	a = m.M
	b = m.StepsLeft
	jU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	jW = Fn8440(m, e, jU, jV, ak)
	a = m.M
	b = m.StepsLeft
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if jX == da {
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fM == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, fM)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = E - -64
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if j4 == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if fP == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, fP)
	a = m.M
	b = m.StepsLeft
w:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+268)))
	if j5 == 0 {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if fQ == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, fQ)
	a = m.M
	b = m.StepsLeft
I:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if j6 == 0 {
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if fR == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fR)
	a = m.M
	b = m.StepsLeft
n:
	du = 0
	kP = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if du < kP {
		ab = du
		goto t
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if kQ == 0 {
		ab = du
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if (I^l1)&3 != 0 {
		goto bl
	}
	if I&3 == 0 {
		aa = I
		am = l1
		goto u
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f9)
	if f9 == 0 {
		goto o
	}
	ga = 1
	gb = l1 + ga
	dv = I + ga
	if dv&3 == 0 {
		goto bm
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(gb))) = uint8(gc)
	if gc == 0 {
		goto o
	}
	gd = 2
	ge = l1 + gd
	dw = I + gd
	if dw&3 == 0 {
		goto bn
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	*(*uint8)(unsafe.Add(a, uint32(ge))) = uint8(gf)
	if gf == 0 {
		goto o
	}
	dx = 3
	gg = l1 + dx
	dy = I + dx
	if dy&dx == 0 {
		goto bo
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(gg))) = uint8(gh)
	if gh == 0 {
		goto o
	}
	gi = 4
	aa = I + gi
	am = l1 + gi
u:
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	gj = -2139062144
	if (16843008-bs|bs)&gj != gj {
		dB = aa
		bu = bs
		bv = am
		goto J
	}
	gk = aa
	gl = bs
	dz = am
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = gl
	gm = 4
	gn = dz + gm
	dA = gk + gm
	bt = *(*int32)(unsafe.Add(a, uint32(dA)))
	gp = -2139062144
	if (16843008-bt|bt)&gp == gp {
		gk = dA
		gl = bt
		dz = gn
		goto bp
	}
	dB = dA
	bu = bt
	bv = gn
J:
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(bu)
	if bu&255 == 0 {
		goto o
	}
	dC = dB + 1
	gq = bv
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = 1
	gs = gq + gr
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(gs))) = uint8(gt)
	if gt != 0 {
		dC = dC + gr
		gq = gs
		goto bq
	}
o:
	ab = 1
t:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if kS == 0 {
		ad = ab
		goto k
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if gu == 25542640 {
		ad = ab
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	ad = ab
	goto k
aU:
	m.StepsLeft = b - 1
	g9 = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	b8 = g9 + 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 0
	if b8 == eD {
		b9 = eD
		goto bs
	}
	eE = b8 - 1
	eF = eE + l1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if ha != 95 {
		b8 = eE
		goto br
	}
	b9 = eF
bs:
	if b9 != 0 {
		hb = 0
		*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(hb)
		ad = 1
		goto k
	}
	ad = 0
	goto k
aV:
	aR = 25841136
	ca = 25842728
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = base.I32_div_s((ca-aR)>>2, int32(4))
	aS = aR + hc<<3
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[100]))))
	if base.B2i32(cb == 0)|base.B2i32(cb != eH) != 0 {
		cf = cb
		cg = eH
		goto K
	}
	cc = l1 + 1
	cd = eG + 25839777
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if aT == 0 {
		cf = aT
		cg = ce
		goto K
	}
	eI = 1
	if aT == ce {
		cc = cc + eI
		cd = cd + eI
		goto bu
	}
	cf = aT
	cg = ce
K:
	aU = cf - cg
	if aU == 0 {
		goto aN
	}
	hd = base.B2i32(aU < 0)
	if aU < 0 {
		goto bv
	}
	ch = aS + 8
bw:
	if aU < 0 {
		goto bx
	}
	ci = ca
by:
	if uint32(ch) < uint32(ci) {
		aR = ch
		ca = ci
		goto bt
	}
	goto aW
bv:
	ch = aR
	goto bw
bx:
	ci = aS
	goto by
bz:
	if l3 != 0 {
		goto L
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = O
	fS = 40
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = dI
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(O)
	P = c + 320
	db = c + 544
	dc = c + 260
	aE = m.G0
	p = aE + -64
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fS
	*(*uint16)(unsafe.Add(a, uint32(P)+8)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 329
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = O
	bi = aE + -4
	m.StepsLeft = b - 1
	j7 = Fn8440(m, P, 8469593, 4, bi)
	a = m.M
	b = m.StepsLeft
	j8 = *(*int32)(unsafe.Add(a, uint32(dc)+52))
	if j8 != 0 {
		goto bA
	}
bB:
	km = *(*int32)(unsafe.Add(a, uint32(db)))
	bn = 25847648
	dh = 25856176
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = base.I32_div_s((dh-bn)>>2, int32(4))
	bo = bn + kn<<3
	ko = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.StepsLeft = b - 1
	bp = Fn1015(m, km, ko+25842736)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto bD
	}
	kq = base.B2i32(bp < 0)
	if bp < 0 {
		goto bE
	}
	di = bo + 8
bF:
	if bp < 0 {
		goto bG
	}
	dj = dh
bH:
	if uint32(di) < uint32(dj) {
		bn = di
		dh = dj
		goto bC
	}
M:
	m.G0 = p - -64
	bq = *(*int32)(unsafe.Add(a, uint32(c)+372))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if bq != ku {
		dq = O
		goto N
	}
	if bq == 0 {
		goto bI
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c)+320))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+488))
	dl = 0
	if bq == dl {
		dp = dl
		goto O
	}
	dm = kv
	dn = kw
	fW = bq
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if fX == fY {
		goto bK
	}
	dp = fX - fY
O:
	dq = base.B2i32(dp == 0)
N:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if kx == 0 {
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if f0 == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
P:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c)+268)))
	if ky == 0 {
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if f1 == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, f1)
	a = m.M
	b = m.StepsLeft
Q:
	if dq != 0 {
		goto L
	}
	ab = 0
	goto t
aX:
	if eK == 0 {
		goto bz
	}
	L = c + 320
	cj = c + 544
	ck = c + 432
	aq = 0
	ar = m.G0
	n = ar + -64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(L)+8)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 329
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aq
	aV = ar + -4
	m.StepsLeft = b - 1
	hf = Fn8440(m, L, 8469593, 4, aV)
	a = m.M
	b = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	if hg != 0 {
		goto bL
	}
bM:
	hu = *(*int32)(unsafe.Add(a, uint32(cj)))
	a0 = 25847648
	cp = 25856176
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = base.I32_div_s((cp-a0)>>2, int32(4))
	a1 = a0 + hv<<3
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	a2 = Fn1015(m, hu, hw+25842736)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto bO
	}
	hy = base.B2i32(a2 < 0)
	if a2 < 0 {
		goto bP
	}
	cq = a1 + 8
bQ:
	if a2 < 0 {
		goto bR
	}
	cr = cp
bS:
	if uint32(cq) < uint32(cr) {
		a0 = cq
		cp = cr
		goto bN
	}
R:
	m.G0 = n - -64
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if a3 != hC {
		cy = 0
		goto S
	}
	if a3 == 0 {
		cy = 1
		goto S
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+320))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+488))
	ct = 0
	if a3 == ct {
		cx = ct
		goto T
	}
	cu = hD
	cv = hE
	eO = a3
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if eP == eQ {
		goto bU
	}
	cx = eP - eQ
T:
	cy = base.B2i32(cx == 0)
S:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if hF == 0 {
		goto U
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if eS == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, eS)
	a = m.M
	b = m.StepsLeft
U:
	h = c + 376
	T = *(*int32)(unsafe.Add(a, uint32(c)+544))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	k = c + 600
	cz = m.G0
	s = cz + -64
	m.G0 = s
	hG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < hG {
		f = h
		goto c
	}
	eT = 0
	if T|base.B2i32(a4 == eT) != 0 {
		goto bV
	}
	eU = eT
bW:
	if eU == 0 {
		goto bX
	}
	if a4 < 0 {
		goto bY
	}
	t = a4
bZ:
	if t <= 0 {
		f = h
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+52))
	eV = cA + as
	if eV == T {
		goto b0
	}
	if base.B2i32(uint32(T) < uint32(cA))|base.B2i32(uint32(eV) <= uint32(T)) != 0 {
		goto V
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t < hK-as {
		goto V
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cz + -47
	m.StepsLeft = b - 1
	hL = Fn8440(m, cz+-56, T, t, k)
	a = m.M
	b = m.StepsLeft
	hM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(s)+60))
	m.StepsLeft = b - 1
	cC = Fn8440(m, h, hM, hN, k)
	a = m.M
	b = m.StepsLeft
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if hO == cB {
		f = cC
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eX == 25542640 {
		f = cC
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	f = cC
c:
	m.G0 = s - -64
	at = 8539362
	ah = 1
	cD = m.G0
	u = cD + -64
	m.G0 = u
	hV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < hV {
		d = f
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+52))
	e0 = cE + au
	if e0 == at {
		goto b1
	}
	if base.B2i32(uint32(at) < uint32(cE))|base.B2i32(uint32(e0) <= uint32(at)) != 0 {
		goto W
	}
	hY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah < hY-au {
		goto W
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = cF
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cD + -47
	m.StepsLeft = b - 1
	hZ = Fn8440(m, cD+-56, at, ah, k)
	a = m.M
	b = m.StepsLeft
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	cG = Fn8440(m, f, h0, h1, k)
	a = m.M
	b = m.StepsLeft
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if h2 == cF {
		d = cG
		goto i
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e2 == 25542640 {
		d = cG
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
	d = cG
i:
	m.G0 = u - -64
	if cy != 0 {
		goto b2
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+488))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	ai = c + 600
	cK = m.G0
	x = cK + -64
	m.G0 = x
	iq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 0 < iq {
		goto d
	}
	fc = 0
	if V|base.B2i32(a6 == fc) != 0 {
		goto b3
	}
	fd = fc
b4:
	if fd == 0 {
		goto b5
	}
	if a6 < 0 {
		goto b6
	}
	y = a6
b7:
	if y <= 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fe = cL + aw
	if fe == V {
		goto b8
	}
	if base.B2i32(uint32(V) < uint32(cL))|base.B2i32(uint32(fe) <= uint32(V)) != 0 {
		goto X
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y < iu-aw {
		goto X
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = cM
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cK + -47
	m.StepsLeft = b - 1
	iv = Fn8440(m, cK+-56, V, y, ai)
	a = m.M
	b = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	iy = Fn8440(m, d, iw, ix, ai)
	a = m.M
	b = m.StepsLeft
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if iz == cM {
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if fg == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, fg)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = x - -64
	goto n
Y:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = eN
	hz = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(eN)
	m.StepsLeft = b - 1
	hA = Fn1018(m, cs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hB = Fn8440(m, L, cs, hA, ar+-4)
	a = m.M
	b = m.StepsLeft
	goto R
bL:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = cl
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ar + -51
	hh = *(*int32)(unsafe.Add(a, uint32(cj)))
	hi = *(*int32)(unsafe.Add(a, uint32(cj)+52))
	m.StepsLeft = b - 1
	hj = Fn8440(m, ar+-60, hh, hi, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hk = Fn8440(m, hj, 8539362, 1, aV)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint32(ck)))
	hm = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	m.StepsLeft = b - 1
	hn = Fn8440(m, hk, hl, hm, aV)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if cl < eL {
		aZ = aq
		goto Z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = 25847648
	cm = 25856176
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = base.I32_div_s((cm-aW)>>2, int32(4))
	aX = aW + hp<<3
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.StepsLeft = b - 1
	aY = Fn1015(m, ho, hq+25842736)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto ca
	}
	hs = base.B2i32(aY < 0)
	if aY < 0 {
		goto cb
	}
	cn = aX + 8
cc:
	if aY < 0 {
		goto cd
	}
	co = cm
ce:
	if uint32(cn) < uint32(co) {
		aW = cn
		cm = co
		goto b9
	}
	aZ = aq
Z:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if ht == 0 {
		goto aa
	}
	eM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eM == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
aa:
	if 0 < eL {
		goto R
	}
	if aZ != 0 {
		cs = aZ
		goto Y
	}
	goto bM
ca:
	hr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aZ = hr + 25847056
	goto Z
cb:
	cn = aW
	goto cc
cd:
	co = aX
	goto ce
bO:
	hx = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cs = hx + 25847056
	goto Y
bP:
	cq = a0
	goto bQ
bR:
	cr = a1
	goto bS
bU:
	cw = 1
	eR = eO - cw
	if eR != 0 {
		cu = cu + cw
		cv = cv + cw
		eO = eR
		goto bT
	}
	cx = ct
	goto T
bV:
	eU = base.B2i32(-1 <= a4)
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	f = h
	goto c
bY:
	m.StepsLeft = b - 1
	hH = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	t = hH
	goto bZ
b0:
	hI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(hI-as <= t) {
		eW = t + as
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = eW
		hJ = 0
		*(*uint8)(unsafe.Add(a, uint32(eW+cA))) = uint8(hJ)
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	f = h
	goto c
V:
	eY = 0
	m.StepsLeft = b - 1
	hP = Fn8438(m, h, t+as+1, eY, k)
	a = m.M
	b = m.StepsLeft
	if hP == eY {
		f = h
		goto c
	}
	if t != 0 {
		goto cf
	}
cg:
	hS = *(*int32)(unsafe.Add(a, uint32(h)+52))
	eZ = hS + t
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = eZ
	hT = *(*int32)(unsafe.Add(a, uint32(h)))
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(hT+eZ))) = uint8(hU)
	f = h
	goto c
cf:
	hQ = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, hQ+hR, T, t)
	goto cg
b1:
	hW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(hW-au <= ah) {
		e1 = ah + au
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = e1
		hX = 0
		*(*uint8)(unsafe.Add(a, uint32(e1+cE))) = uint8(hX)
		d = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	d = f
	goto i
W:
	e3 = 0
	m.StepsLeft = b - 1
	h3 = Fn8438(m, f, au+2, e3, k)
	a = m.M
	b = m.StepsLeft
	if h3 == e3 {
		d = f
		goto i
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(f)))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, h4+h5, at, ah)
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	e4 = h6 + ah
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = e4
	h7 = *(*int32)(unsafe.Add(a, uint32(f)))
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h7+e4))) = uint8(h8)
	d = f
	goto i
b2:
	U = *(*int32)(unsafe.Add(a, uint32(c)+432))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+484))
	cH = m.G0
	v = cH + -64
	m.G0 = v
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < h9 {
		goto e
	}
	e5 = 0
	if U|base.B2i32(a5 == e5) != 0 {
		goto ch
	}
	e6 = e5
ci:
	if e6 == 0 {
		goto cj
	}
	if a5 < 0 {
		goto ck
	}
	w = a5
cl:
	if w <= 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+52))
	e7 = cI + av
	if e7 == U {
		goto cm
	}
	if base.B2i32(uint32(U) < uint32(cI))|base.B2i32(uint32(e7) <= uint32(U)) != 0 {
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w < id-av {
		goto ab
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cH + -47
	m.StepsLeft = b - 1
	ie = Fn8440(m, cH+-56, U, w, k)
	a = m.M
	b = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	ii = Fn8440(m, d, ig, ih, k)
	a = m.M
	b = m.StepsLeft
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ij == cJ {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if e9 == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = v - -64
	goto n
ch:
	e6 = base.B2i32(-1 <= a5)
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto e
ck:
	m.StepsLeft = b - 1
	ia = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	w = ia
	goto cl
cm:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(ib-av <= w) {
		e8 = w + av
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = e8
		ic = 0
		*(*uint8)(unsafe.Add(a, uint32(e8+cI))) = uint8(ic)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto e
ab:
	fa = 0
	m.StepsLeft = b - 1
	ik = Fn8438(m, d, w+av+1, fa, k)
	a = m.M
	b = m.StepsLeft
	if ik == fa {
		goto e
	}
	if w != 0 {
		goto cn
	}
co:
	in = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fb = in + w
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fb
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(io+fb))) = uint8(ip)
	goto e
cn:
	il = *(*int32)(unsafe.Add(a, uint32(d)))
	im = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, il+im, U, w)
	goto co
b3:
	fd = base.B2i32(-1 <= a6)
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	goto d
b6:
	m.StepsLeft = b - 1
	ir = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	y = ir
	goto b7
b8:
	is = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(is-aw <= y) {
		ff = y + aw
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = ff
		it = 0
		*(*uint8)(unsafe.Add(a, uint32(ff+cL))) = uint8(it)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 5
	goto d
X:
	fh = 0
	m.StepsLeft = b - 1
	iA = Fn8438(m, d, y+aw+1, fh, ai)
	a = m.M
	b = m.StepsLeft
	if iA == fh {
		goto d
	}
	if y != 0 {
		goto cp
	}
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fi = iD + y
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fi
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(iE+fi))) = uint8(iF)
	goto d
cp:
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, iB+iC, V, y)
	goto cq
aY:
	ab = 0
	goto t
aZ:
	fn = base.B2i32(-1 <= a7)
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	g = i
	goto a
a2:
	m.StepsLeft = b - 1
	iJ = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	A = iJ
	goto a3
a4:
	iK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(iK-ax <= A) {
		fp = A + ax
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = fp
		iL = 0
		*(*uint8)(unsafe.Add(a, uint32(fp+cO))) = uint8(iL)
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 5
	g = i
	goto a
E:
	fr = 0
	m.StepsLeft = b - 1
	iR = Fn8438(m, i, A+ax+1, fr, j)
	a = m.M
	b = m.StepsLeft
	if iR == fr {
		g = i
		goto a
	}
	if A != 0 {
		goto cr
	}
cs:
	iU = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fs = iU + A
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fs
	iV = *(*int32)(unsafe.Add(a, uint32(i)))
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(iV+fs))) = uint8(iW)
	g = i
	goto a
cr:
	iS = *(*int32)(unsafe.Add(a, uint32(i)))
	iT = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, iS+iT, W, A)
	goto cs
a5:
	iY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(iY-az <= aj) {
		fu = aj + az
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = fu
		iZ = 0
		*(*uint8)(unsafe.Add(a, uint32(fu+cS))) = uint8(iZ)
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 5
	e = g
	goto h
F:
	fw = 0
	m.StepsLeft = b - 1
	i5 = Fn8438(m, g, az+2, fw, j)
	a = m.M
	b = m.StepsLeft
	if i5 == fw {
		e = g
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(g)))
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, i6+i7, ay, aj)
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fx = i8 + aj
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = fx
	i9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(i9+fx))) = uint8(ja)
	e = g
	goto h
a6:
	X = *(*int32)(unsafe.Add(a, uint32(c)+260))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	cV = m.G0
	C = cV + -64
	m.G0 = C
	jb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < jb {
		goto f
	}
	fy = 0
	if X|base.B2i32(a8 == fy) != 0 {
		goto ct
	}
	fz = fy
cu:
	if fz == 0 {
		goto cv
	}
	if a8 < 0 {
		goto cw
	}
	D = a8
cx:
	if D <= 0 {
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fA = cW + aA
	if fA == X {
		goto cy
	}
	if base.B2i32(uint32(X) < uint32(cW))|base.B2i32(uint32(fA) <= uint32(X)) != 0 {
		goto ac
	}
	jf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D < jf-aA {
		goto ac
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = cX
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cV + -47
	m.StepsLeft = b - 1
	jg = Fn8440(m, cV+-56, X, D, j)
	a = m.M
	b = m.StepsLeft
	jh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.StepsLeft = b - 1
	jj = Fn8440(m, e, jh, ji, j)
	a = m.M
	b = m.StepsLeft
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if jk == cX {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fC == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, fC)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = C - -64
	goto w
ct:
	fz = base.B2i32(-1 <= a8)
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto f
cw:
	m.StepsLeft = b - 1
	jc = Fn1018(m, X)
	a = m.M
	b = m.StepsLeft
	D = jc
	goto cx
cy:
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(jd-aA <= D) {
		fB = D + aA
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = fB
		je = 0
		*(*uint8)(unsafe.Add(a, uint32(fB+cW))) = uint8(je)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 5
	goto f
ac:
	fD = 0
	m.StepsLeft = b - 1
	jl = Fn8438(m, e, D+aA+1, fD, j)
	a = m.M
	b = m.StepsLeft
	if jl == fD {
		goto f
	}
	if D != 0 {
		goto cz
	}
cA:
	jo = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fE = jo + D
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fE
	jp = *(*int32)(unsafe.Add(a, uint32(e)))
	jq = 0
	*(*uint8)(unsafe.Add(a, uint32(jp+fE))) = uint8(jq)
	goto f
cz:
	jm = *(*int32)(unsafe.Add(a, uint32(e)))
	jn = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, jm+jn, X, D)
	goto cA
ad:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = fH
	jL = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(jL))) = uint8(fH)
	m.StepsLeft = b - 1
	jM = Fn1018(m, c7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn8440(m, N, c7, jM, aC+-4)
	a = m.M
	b = m.StepsLeft
	goto G
a7:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = c0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aC + -51
	jt = *(*int32)(unsafe.Add(a, uint32(cY)))
	ju = *(*int32)(unsafe.Add(a, uint32(cY)+52))
	m.StepsLeft = b - 1
	jv = Fn8440(m, aC+-60, jt, ju, a9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jw = Fn8440(m, jv, 8539362, 1, a9)
	a = m.M
	b = m.StepsLeft
	jx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	jy = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	m.StepsLeft = b - 1
	jz = Fn8440(m, jw, jx, jy, a9)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if c0 < fF {
		bd = aB
		goto ae
	}
	jA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ba = 25847648
	c1 = 25856176
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = base.I32_div_s((c1-ba)>>2, int32(4))
	bb = ba + jB<<3
	jC = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	bc = Fn1015(m, jA, jC+25842736)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto cC
	}
	jE = base.B2i32(bc < 0)
	if bc < 0 {
		goto cD
	}
	c2 = bb + 8
cE:
	if bc < 0 {
		goto cF
	}
	c3 = c1
cG:
	if uint32(c2) < uint32(c3) {
		ba = c2
		c1 = c3
		goto cB
	}
	bd = aB
ae:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if jF == 0 {
		goto af
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fG == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, fG)
	a = m.M
	b = m.StepsLeft
af:
	if 0 < fF {
		goto G
	}
	if bd != 0 {
		c7 = bd
		goto ad
	}
	goto a8
cC:
	jD = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = jD + 25847056
	goto ae
cD:
	c2 = ba
	goto cE
cF:
	c3 = bb
	goto cG
ba:
	jJ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	c7 = jJ + 25847056
	goto ad
bb:
	c5 = be
	goto bc
bd:
	c6 = bf
	goto be
bf:
	fJ = base.B2i32(-1 <= bh)
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	goto b
bi:
	m.StepsLeft = b - 1
	jP = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	F = jP
	goto bj
bk:
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(jQ-aD <= F) {
		fL = F + aD
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = fL
		jR = 0
		*(*uint8)(unsafe.Add(a, uint32(fL+c9))) = uint8(jR)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 5
	goto b
H:
	fN = 0
	m.StepsLeft = b - 1
	jY = Fn8438(m, e, F+aD+1, fN, ak)
	a = m.M
	b = m.StepsLeft
	if jY == fN {
		goto b
	}
	if F != 0 {
		goto cH
	}
cI:
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fO = j1 + F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fO
	j2 = *(*int32)(unsafe.Add(a, uint32(e)))
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(j2+fO))) = uint8(j3)
	goto b
cH:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, jZ+j0, Y, F)
	goto cI
L:
	l = c + 376
	Z = *(*int32)(unsafe.Add(a, uint32(c)+544))
	br = *(*int32)(unsafe.Add(a, uint32(c)+596))
	al = c + 600
	dr = m.G0
	G = dr + -64
	m.G0 = G
	kz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 < kz {
		goto g
	}
	f2 = 0
	if Z|base.B2i32(br == f2) != 0 {
		goto cJ
	}
	f3 = f2
cK:
	if f3 == 0 {
		goto cL
	}
	if br < 0 {
		goto cM
	}
	H = br
cN:
	if H <= 0 {
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+52))
	f4 = ds + aF
	if f4 == Z {
		goto cO
	}
	if base.B2i32(uint32(Z) < uint32(ds))|base.B2i32(uint32(f4) <= uint32(Z)) != 0 {
		goto ag
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H < kD-aF {
		goto ag
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = dt
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dr + -47
	m.StepsLeft = b - 1
	kE = Fn8440(m, dr+-56, Z, H, al)
	a = m.M
	b = m.StepsLeft
	kF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(G)+60))
	m.StepsLeft = b - 1
	kH = Fn8440(m, l, kF, kG, al)
	a = m.M
	b = m.StepsLeft
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if kI == dt {
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if f6 == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = G - -64
	goto n
ah:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = fV
	kr = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(fV)
	m.StepsLeft = b - 1
	ks = Fn1018(m, dk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kt = Fn8440(m, P, dk, ks, aE+-4)
	a = m.M
	b = m.StepsLeft
	goto M
bA:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = dd
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aE + -51
	j9 = *(*int32)(unsafe.Add(a, uint32(db)))
	ka = *(*int32)(unsafe.Add(a, uint32(db)+52))
	m.StepsLeft = b - 1
	kb = Fn8440(m, aE+-60, j9, ka, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kc = Fn8440(m, kb, 8539362, 1, bi)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ke = *(*int32)(unsafe.Add(a, uint32(dc)+52))
	m.StepsLeft = b - 1
	kf = Fn8440(m, kc, kd, ke, bi)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if dd < fT {
		bm = O
		goto ai
	}
	kg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bj = 25847648
	de = 25856176
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = base.I32_div_s((de-bj)>>2, int32(4))
	bk = bj + kh<<3
	ki = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.StepsLeft = b - 1
	bl = Fn1015(m, kg, ki+25842736)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto cQ
	}
	kk = base.B2i32(bl < 0)
	if bl < 0 {
		goto cR
	}
	df = bk + 8
cS:
	if bl < 0 {
		goto cT
	}
	dg = de
cU:
	if uint32(df) < uint32(dg) {
		bj = df
		de = dg
		goto cP
	}
	bm = O
ai:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if kl == 0 {
		goto aj
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fU == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
aj:
	if 0 < fT {
		goto M
	}
	if bm != 0 {
		dk = bm
		goto ah
	}
	goto bB
cQ:
	kj = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bm = kj + 25847056
	goto ai
cR:
	df = bj
	goto cS
cT:
	dg = bk
	goto cU
bD:
	kp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dk = kp + 25847056
	goto ah
bE:
	di = bn
	goto bF
bG:
	dj = bo
	goto bH
bI:
	dq = 1
	goto N
bK:
	do = 1
	fZ = fW - do
	if fZ != 0 {
		dm = dm + do
		dn = dn + do
		fW = fZ
		goto bJ
	}
	dp = dl
	goto O
cJ:
	f3 = base.B2i32(-1 <= br)
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	goto g
cM:
	m.StepsLeft = b - 1
	kA = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	H = kA
	goto cN
cO:
	kB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(kB-aF <= H) {
		f5 = H + aF
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = f5
		kC = 0
		*(*uint8)(unsafe.Add(a, uint32(f5+ds))) = uint8(kC)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 5
	goto g
ag:
	f7 = 0
	m.StepsLeft = b - 1
	kJ = Fn8438(m, l, H+aF+1, f7, al)
	a = m.M
	b = m.StepsLeft
	if kJ == f7 {
		goto g
	}
	if H != 0 {
		goto cV
	}
cW:
	kM = *(*int32)(unsafe.Add(a, uint32(l)+52))
	f8 = kM + H
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = f8
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(kN+f8))) = uint8(kO)
	goto g
cV:
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	kL = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, kK+kL, Z, H)
	goto cW
bl:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dB = I
	bu = kR
	bv = l1
	goto J
bm:
	aa = dv
	am = gb
	goto u
bn:
	aa = dw
	am = ge
	goto u
bo:
	aa = dy
	am = gg
	goto u
aO:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[100]))))
	dF = bw
	bz = kU
	bA = l1
	goto D
aP:
	ac = gx
	an = gw
	goto s
aQ:
	ac = gA
	an = gz
	goto s
aR:
	ac = gE
	an = gD
	goto s
aL:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 6581877
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	gT = base.B2i32(kZ != 0)
	goto aM
}
func Fn9635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bA, c, bB, ad, ae, af, h, d, v, ag, ah, w, ai, aj, bC int32
	var x, ak, bD, y, al, bE, am, an, ao, g, bF, bG, p, z, bH, bI int32
	var bJ, ap, bK, i, A, aq, B, ar, as, f, at, au, av, bL, aw, bM int32
	var bN, C, D, bO, bP, ax, bQ, bR, ay, bS, az, bT, aA, bU, E, aB int32
	var aC, bV, bW, aD, aE, q, bX, bY, aF, bZ, aG, b0, aH, r, F, b1 int32
	var aI, b2, j, G, aJ, H, aK, b3, I, aL, b4, aM, b5, aN, s, b6 int32
	var b7, aO, b8, aP, b9, aQ, J, ca, K, aR, aS, cb, aT, aU, cc, k int32
	var L, aV, N, aW, cd, O, aX, ce, aY, cf, aZ, cg, a0, a1, a2, a3 int32
	var ch, l, t, ci, n, P, a4, Q, a5, cj, a6, a7, ck, cl, a8, cm int32
	var a9, cn, ba, co, cp, R, cq, bb, o, e, S, bc, bd, T, be, bf int32
	var cr, U, bg, cs, V, bh, ct, bi, cu, W, bj, bk, bl, bm, bn, X int32
	var cv, Y, bo, cw, Z, bp, cx, bq, cy, cz, br, cA, bs, cB, bt, aa int32
	var ab, bu, cC, bv, cD, bw, cE, bx, cF, cG, ac, cH, by int32
	var bz, cI, cJ, cK int64
	u = 0
	bA = m.G0
	c = bA - 400
	m.G0 = c
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+644)))
	if bB&1 == u {
		goto d
	}
	ad = 13
	*(*uint8)(unsafe.Add(a, uint32(c)+346)) = uint8(ad)
	*(*uint16)(unsafe.Add(a, uint32(c)+344)) = uint16(ad)
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ae
	af = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = af
	h = c + 336
	m.StepsLeft = b - 1
	Fn9643(m, c+80, l0, h, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d != 0 {
		goto t
	}
u:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if uint32(an) < 32 {
		goto b
	}
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = bz
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = ao
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = c + 356
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = bz
	m.StepsLeft = b - 1
	g = Fn9569(m, l1, h, l3)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bF - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		J = u
	}
m:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(ca+J<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aS = aR >> 31
	if aR^aS-aS == 1 {
		goto c
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(cb)
	aT = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = aT
	aU = l0 + 4
	m.StepsLeft = b - 1
	Fn8478(m, c+204, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9644(m, c+16, c+200, 8456993, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = aT
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	if cc != 2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if k == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aV = 0
	if base.B2i32(L == aV)|base.B2i32(L == 25542640) == aV {
		goto x
	}
y:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = 0
	if base.B2i32(N == aW)|base.B2i32(N == 25542640) == aW {
		goto z
	}
A:
	if k == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
e:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if O < 0 {
		goto B
	}
	aX = O >> 5
C:
	if aX != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if O&4 == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = ce - 4
	cf = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cf - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a0 = cg - 4
	if a0 == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a2 = a1 >> 31
	if a1^a2-a2 == 1 {
		goto c
	}
	a3 = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = a3
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(ch)
	m.StepsLeft = b - 1
	Fn8478(m, c+168, aU)
	a = m.M
	b = m.StepsLeft
	l = c + 16
	t = c + 164
	m.StepsLeft = b - 1
	Fn9644(m, l, t, 8399914, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ci != 2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if n == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = 0
	if base.B2i32(P == a4)|base.B2i32(P == 25542640) == a4 {
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = 0
	if base.B2i32(Q == a5)|base.B2i32(Q == 25542640) == a5 {
		goto F
	}
G:
	if n == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
g:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if a6 < 0 {
		goto H
	}
	a7 = a6 >> 5
I:
	if a7 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ck&4 == 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = cl - 4
	cm = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cm - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if a9 != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ba = cn - 4
	if ba == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
c:
	co = *(*int32)(unsafe.Add(a, _consts[104]))
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	R = *(*int32)(unsafe.Add(a, uint32(co+cp<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = R
	if R != 0 {
		goto J
	}
	bb = 0
K:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bb
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cJ
	o = c + 152
	m.StepsLeft = b - 1
	Fn9577(m, o, c+8, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9643(m, c+16, l0, o, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = 25879776
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e != 0 {
		goto L
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)+388))
	bj = 0
	if base.B2i32(W == bj)|base.B2i32(W == 25542640) == bj {
		goto M
	}
N:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if 0 < bk {
		goto O
	}
P:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	if cx == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if bq == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
n:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+644)))
	if cy&4 == 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	br = cz - 4
	cA = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = cA - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	bt = cB - 4
	if bt == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
h:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+644)) = uint16(aa)
	ab = base.I32_extend16_s(aa)
	if aa&2 != 0 {
		goto Q
	}
	cK = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(l2)+652)) = cK
	if 0 <= ab {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+648)) = cF
b:
	if an&4 == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ac = cG - 4
	cH = *(*int32)(unsafe.Add(a, uint32(ac)))
	by = cH - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = by
	if by != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 400
	m.StepsLeft = b
	return
t:
	v = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ag = 0
	if base.B2i32(v == ag)|base.B2i32(v == 25542640) == ag {
		goto R
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < ah {
		goto T
	}
U:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bE == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
o:
	if d != 25542640 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto u
R:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	w = 0
	ai = ah
	aj = ae
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bC+w)))
	ak = 0
	if base.B2i32(x == ak)|base.B2i32(x == 25542640) == ak {
		goto Y
	}
	y = ai
Z:
	al = aj + 1
	if al < y {
		w = w + 4
		ai = y
		aj = al
		goto X
	}
	goto U
Y:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = bD
	goto Z
V:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto W
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	cu = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	goto a
v:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = p - 1
	bH = *(*int32)(unsafe.Add(a, uint32(bG+z<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if bI < 0 {
		goto aa
	}
	r = u
	F = z
ab:
	if F <= r {
		J = r
		goto m
	}
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(b1)
	aI = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aI
	m.StepsLeft = b - 1
	Fn8478(m, c+276, l0+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9644(m, c+16, c+272, 8445802, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aI
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	if b2 != 2 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if j == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = 0
	if base.B2i32(G == aJ)|base.B2i32(G == 25542640) == aJ {
		goto ac
	}
ad:
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = 0
	if base.B2i32(H == aK)|base.B2i32(H == 25542640) == aK {
		goto ae
	}
af:
	if j == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if I < 0 {
		goto ag
	}
	aL = I >> 5
ah:
	if aL != 1 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if I&2 != 0 {
		goto ai
	}
	aM = b4
aj:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if b5 == 48 {
		goto ak
	}
	aN = F
al:
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 25837860
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if b6&4 == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aO = b7 - 4
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aQ = b9 - 4
	if aQ == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
j:
	J = aN
	goto m
aa:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(bJ)
	ap = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ap
	m.StepsLeft = b - 1
	Fn8478(m, c+240, l0+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9644(m, c+272, c+236, 8460640, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ap
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if bK != 2 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if i == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = 0
	if base.B2i32(A == aq)|base.B2i32(A == 25542640) == aq {
		goto am
	}
an:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = 0
	if base.B2i32(B == ar)|base.B2i32(B == 25542640) == ar {
		goto ao
	}
ap:
	if i == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
k:
	as = *(*int32)(unsafe.Add(a, uint32(c)+280))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+276)))
	at = f >> 5
	if f < 0 {
		goto aq
	}
	au = at
ar:
	if au != 1 {
		goto as
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if f&2 != 0 {
		goto at
	}
	aw = bL
au:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bM == 49 {
		goto av
	}
	if 0 < p {
		goto aw
	}
ax:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
p:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 25837860
	if f&4 == 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+288))
	ay = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bS - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aA = bT - 4
	if aA == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto a
am:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto ap
q:
	q = c + 272
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bX&4 == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aF = bY - 4
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aH = b0 - 4
	if aH == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
l:
	r = aD
	F = aE
	goto ab
ay:
	aD = 0
	aE = C - 1
	goto q
av:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = bU
	aB = -1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = aB + 1
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if 0 <= bW {
		E = E + 4
		aB = aC
		goto az
	}
	aD = aC
	aE = z
	goto q
aq:
	au = as
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(f)
	if f&2 != 0 {
		goto aA
	}
	cI = *(*int64)(unsafe.Add(a, uint32(c)+284))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cI
	if 0 <= f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	goto a
aA:
	av = at << 1
	if av == 0 {
		goto p
	}
	base.MemoryCopy(m, c+22, c+278, av)
	goto p
at:
	aw = c + 278
	goto au
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = p
	D = bN + p<<2 - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if 0 <= bP {
		goto ay
	}
	ax = C - 1
	if 0 < ax {
		C = ax
		D = D - 4
		goto aB
	}
	goto ax
ac:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	aL = b3
	goto ah
ai:
	aM = c + 22
	goto aj
ak:
	aN = r
	goto al
x:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	aX = cd
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	a7 = cj
	goto I
J:
	m.StepsLeft = b - 1
	cq = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	bb = cq
	goto K
L:
	S = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bc = 0
	if base.B2i32(S == bc)|base.B2i32(S == 25542640) == bc {
		goto aC
	}
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < bd {
		goto aE
	}
aF:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ct == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
r:
	if e != 25542640 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto a
aC:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	T = 0
	be = bd
	bf = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(cr+T)))
	bg = 0
	if base.B2i32(U == bg)|base.B2i32(U == 25542640) == bg {
		goto aJ
	}
	V = be
aK:
	bh = bf + 1
	if bh < V {
		T = T + 4
		be = V
		bf = bh
		goto aI
	}
	goto aF
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = cs
	goto aK
aG:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto aH
M:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	bl = 0
	bm = bl
	bn = bk
	X = bl
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+344))
	Y = *(*int32)(unsafe.Add(a, uint32(cv+X)))
	bo = 0
	if base.B2i32(Y == bo)|base.B2i32(Y == 25542640) == bo {
		goto aM
	}
	Z = bn
aN:
	bp = bm + 1
	if bp < Z {
		bm = bp
		bn = Z
		X = X + 4
		goto aL
	}
	goto P
aM:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(c)+340))
	Z = cw
	goto aN
Q:
	if l2 == c-624 {
		goto s
	}
	bu = ab >> 5 << 1
	if bu == 0 {
		goto s
	}
	base.MemoryCopy(m, l2+646, c+22, bu)
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if ab&4 == 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bv = cC - 4
	cD = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = cD - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = cE - 4
	if bx == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bi, b, bj, D, i, bk, W, bl, bm, X, bn, n, Y, bo, bp, Z int32
	var aa, E, u, f, ab, bq, ac, ad, br, bs, bt, ae, bu, bv, af, l int32
	var ag, v, bw, ah, F, ai, w, aj, ak, bx, by, bz, e, al, am, an int32
	var bA, ao, G, x, bB, bC, bD, h, bE, ap, bF, bG, q, o, H, r int32
	var I, aq, bH, ar, bI, bJ, as, J, at, K, au, av, bK, bL, aw, ax int32
	var bM, bN, y, z, A, B, ay, bO, bP, az, bQ, aA, bR, aB, bS, g int32
	var bT, aC, aD, aE, bU, aF, aG, aH, aI, bV, C, L, N, bW, bX, aJ int32
	var bY, s, t, j, O, aK, aL, P, aM, aN, bZ, Q, aO, b0, R, aP int32
	var b1, aQ, p, b2, b3, b4, b5, aR, b6, b7, aS, b8, aT, b9, aU, ca int32
	var cb, aV, cc, aW, cd, aX, ce, cf, aY, cg, aZ, ch, a0, ci, a1, k int32
	var S, a2, a3, T, a4, a5, cj, U, a6, ck, V, a7, cl, a8, cm, a9 int32
	var ba, cn, bb, bc, co, cp, bd, cq, be, cr, bf int32
	var bg, d, cs, bh, ct, cu int64
	_, _ = bD, bF
	bi = m.G0
	b = bi - 800
	m.G0 = b
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bj {
		goto a
	}
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(92)))
	m.StepsLeft = c - 1
	i = Fn1061(m, D)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto l
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	W = 0
	if base.B2i32(bk&3 == W)|base.B2i32(D == W) != 0 {
		goto l
	}
	base.MemoryFill(m, i, int32(0), D)
l:
	if i == 0 {
		goto p
	}
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25837860
	bm = 65533
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = l2
	X = l2 + 2426
	bn = m.G0
	n = bn - 16
	m.G0 = n
	Y = *(*int32)(unsafe.Add(a, _consts[105]))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bo {
	case 0:
		E = 8637602
		goto e
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 800
	m.StepsLeft = c
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
s:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bz {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+496)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e
	bg = 281474976645120
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(al)
	am = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25888192
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+488)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+508)) = uint8(e)
	an = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = an
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+560)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+568)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+580)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+668)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+680)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+720)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+740)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+780)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = b + 376 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	if l == e {
		goto b
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bA == 0 {
		goto b
	}
	ao = 0
	G = l + 2
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = ao + 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if bB != 0 {
		ao = x
		G = G + 2
		goto t
	}
	if x == 0 {
		goto b
	}
	if x < 0 {
		goto u
	}
	m.StepsLeft = c - 1
	bD = Fn8749(m, b+36, l, 0, x)
	a = m.M
	c = m.StepsLeft
b:
	h = b + 376
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bE {
		goto c
	}
	ap = 0
	m.StepsLeft = c - 1
	bF = Fn8750(m, b+380, b+36, ap)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+400)) = b + 448
	m.StepsLeft = c - 1
	Fn9813(m, h, l3)
	a = m.M
	c = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ap < bG {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+396))
	o = *(*int32)(unsafe.Add(a, uint32(h)+392))
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	I = r >> 5
	if r < 0 {
		goto v
	}
	aq = I
w:
	if uint32(aq) <= uint32(q) {
		y = r
		z = q
		A = H
		B = I
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if r&2 != 0 {
		goto x
	}
	ar = bH
y:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+ar))))
	if bI != 59 {
		y = r
		z = q
		A = H
		B = I
		goto f
	}
	m.StepsLeft = c - 1
	bJ = Fn8768(m, o, q)
	a = m.M
	c = m.StepsLeft
	if uint32(bJ) < 65536 {
		goto z
	}
	as = 2
A:
	J = as + q
	*(*int32)(unsafe.Add(a, uint32(h)+396)) = J
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	au = K >> 5
	if K < 0 {
		goto B
	}
	av = au
C:
	if J == av {
		y = K
		z = J
		A = at
		B = au
		goto f
	}
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+404)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(h)+400)) = b + 608
	m.StepsLeft = c - 1
	Fn9813(m, h, l3)
	a = m.M
	c = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bL {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+392))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(aw)+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+396))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	y = ax
	z = bM
	A = bN
	B = ax >> 5
f:
	if y < 0 {
		goto D
	}
	ay = B
E:
	if z == ay {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65555
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25837860
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bO&4 == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = bP - 4
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = bR - 4
	if aB == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
g:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bS <= 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25888192
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+720)))
	if cm == 1 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 25882208
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if cn == 1 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 25837860
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if co&4 == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+396))
	bd = cp - 4
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cq - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+396))
	bf = cr - 4
	if bf == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
	goto a
e:
	u = 0
	m.StepsLeft = c - 1
	f = Fn8848(m, u, u, E, u, l3)
	a = m.M
	c = m.StepsLeft
	ab = 25891414
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u < bq {
		l = ab
		goto d
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	m.StepsLeft = c - 1
	ad = Fn9892(m, f, X, Y, l3, n+12)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac < br {
		l = ab
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bs <= 0 {
		goto L
	}
	m.StepsLeft = c - 1
	bt = Fn1015(m, 8469585, X)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		l = ad
		goto d
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	m.StepsLeft = c - 1
	bu = Fn9892(m, f, 8469585, Y, l3, n+12)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae < bv {
		goto M
	}
	af = bu
N:
	l = af
d:
	if f == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag != 0 {
		goto O
	}
P:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = 0
	if base.B2i32(F == ai)|base.B2i32(F == 25542640) == ai {
		goto Q
	}
R:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = 0
	if base.B2i32(w == 25542640)|base.B2i32(w == aj)|base.B2i32(w == f+20) == aj {
		goto S
	}
T:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	bx = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(bx != 19700503) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if by != 19641227 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
h:
	m.G0 = n + 16
	goto s
q:
	E = l1 + 19
	goto e
r:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if Z != 0 {
		goto U
	}
	aa = 8637602
V:
	E = aa
	goto e
U:
	aa = Z
	goto V
L:
	l = ad
	goto d
M:
	af = 25891414
	goto N
O:
	v = ag
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bw - 1
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ah != 0 {
		v = ah
		goto W
	}
	goto P
Q:
	m.StepsLeft = c - 1
	Fn1062(m, F)
	a = m.M
	c = m.StepsLeft
	goto R
S:
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	goto T
u:
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	goto b
v:
	aq = H
	goto w
x:
	ar = o + 6
	goto y
z:
	as = 1
	goto A
B:
	av = at
	goto C
D:
	ay = A
	goto E
F:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g
	bT = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(bT)
	aC = int32(*(*uint16)(unsafe.Add(a, _consts[107])))
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(aC)
	*(*uint16)(unsafe.Add(a, uint32(b)+364)) = uint16(aC)
	aD = b + 376
	m.StepsLeft = c - 1
	Fn9632(m, b+364, aD, l1)
	a = m.M
	c = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bU
	cs = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = cs
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25887744
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25887700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25887648
	aF = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(aF)
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bh = 377962889304
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bh
	aG = 25882852
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = 5789784
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = aH
	aI = b + 788
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	m.StepsLeft = c - 1
	bV = Fn1018(m, aI)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	C = b + 80
	m.StepsLeft = c - 1
	Fn9512(m, C, b+8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(L)
	N = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = N
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 109
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(aF)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = aH
	aJ = b + 796
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = aJ
	m.StepsLeft = c - 1
	bY = Fn1018(m, aJ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = bY
	cu = *(*int64)(unsafe.Add(a, uint32(b)+788))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	s = b + 16
	m.StepsLeft = c - 1
	Fn9512(m, s, b)
	a = m.M
	c = m.StepsLeft
	t = b + 36
	m.StepsLeft = c - 1
	Fn9783(m, t, bX, s, 1, g, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = 25879776
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if j != 0 {
		goto X
	}
Y:
	m.StepsLeft = c - 1
	p = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		goto Z
	}
aa:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25887744
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25887700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25887648
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if b6&4 == aR {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aS = b7 - 4
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aU = b9 - 4
	if aU == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 25837860
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if ca&4 == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aV = cb - 4
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cc - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aX = cd - 4
	if aX == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 25837860
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if ce&4 == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aY = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = ch - 4
	if a0 == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
k:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ci == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a1 == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(C))) = 25879776
	k = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if k != 0 {
		goto ab
	}
ac:
	goto G
X:
	O = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aK = 0
	if base.B2i32(O == aK)|base.B2i32(O == 25542640) == aK {
		goto ad
	}
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 0 < aL {
		goto af
	}
ag:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if b1 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, aQ)
	a = m.M
	c = m.StepsLeft
n:
	if j != 25542640 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	goto Y
ad:
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	goto ae
af:
	P = 0
	aM = aL
	aN = g
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(bZ+P)))
	aO = 0
	if base.B2i32(Q == aO)|base.B2i32(Q == 25542640) == aO {
		goto ak
	}
	R = aM
al:
	aP = aN + 1
	if aP < R {
		P = P + 4
		aM = R
		aN = aP
		goto aj
	}
	goto ag
ak:
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = b0
	goto al
ah:
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
	goto ai
Z:
	*(*int32)(unsafe.Add(a, uint32(p))) = 25886584
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738371
	m.StepsLeft = c - 1
	b2 = Fn9784(m, t, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738369
	m.StepsLeft = c - 1
	b3 = Fn9784(m, t, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738370
	m.StepsLeft = c - 1
	b4 = Fn9784(m, t, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 34359738368
	m.StepsLeft = c - 1
	b5 = Fn9784(m, t, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b5
	goto aa
ab:
	S = *(*int32)(unsafe.Add(a, uint32(k)+52))
	a2 = 0
	if base.B2i32(S == a2)|base.B2i32(S == 25542640) == a2 {
		goto am
	}
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < a3 {
		goto ao
	}
ap:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if cl == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a8 == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, a8)
	a = m.M
	c = m.StepsLeft
o:
	if k != 25542640 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	goto ac
am:
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
	goto an
ao:
	T = 0
	a4 = a3
	a5 = 0
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(cj+T)))
	a6 = 0
	if base.B2i32(U == a6)|base.B2i32(U == 25542640) == a6 {
		goto at
	}
	V = a4
au:
	a7 = a5 + 1
	if a7 < V {
		T = T + 4
		a4 = V
		a5 = a7
		goto as
	}
	goto ap
at:
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = ck
	goto au
aq:
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	goto ar
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if a9 != 25542640 {
		goto av
	}
aw:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+720)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ba
	goto I
av:
	m.StepsLeft = c - 1
	Fn1062(m, a9)
	a = m.M
	c = m.StepsLeft
	goto aw
J:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bb != 25542640 {
		goto ax
	}
ay:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bc
	goto K
ax:
	m.StepsLeft = c - 1
	Fn1062(m, bb)
	a = m.M
	c = m.StepsLeft
	goto ay
}
func Fn10594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bY, g, bZ, b0, aJ, aK, b1, aL, aM, aN, b2, b3, aO, ag, ah int32
	var ai, aP, L, N, O, aj, ak, al, d, aQ, b4, q, b5, am, aR, aS int32
	var aT, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, s, aU, e int32
	var v, c, B, an, F, ao, o, ap, ci, cj, ck, aV, t, r, P, cl int32
	var Q, cm, cn, G, co, cp, cq, cr, cs, ct, cu, cv, cw, i, cx, f int32
	var H, R, S, cy, aW, cz, aX, cA, aY, cB, aZ, a0, cC, cD, a1, cE int32
	var a2, cF, a3, cG, cH, a4, cI, a5, cJ, a6, aq, a7, cK, I, a8, cL int32
	var cM, a9, cN, ba, cO, bb, cP, cQ, cR, bc, cS, ar, w, cT, bd, be int32
	var bf, bg, bh, T, cU, cV, bi, bj, bk, x, cW, C, as, U, cX, cY int32
	var cZ, c0, bl, y, at, bm, c1, z, bn, bo, au, V, c2, bp, W, c3 int32
	var bq, X, c4, br, Y, c5, bs, Z, bt, D, av, bu, bv, aa, J, aw int32
	var ax, bw, bx, by, bz, bA, bB, bC, bD, ay, ab, c6, c7, az, ac, c8 int32
	var c9, bE, da, bF, db, bG, ad, aA, aB, aC, bH, dc, dd, bI, de, bJ int32
	var df, bK, bL, E, K, A, aD, aE, aF, h, dg, bM, u, bN, ae, dh int32
	var bO, aG, bP, af, bQ, bR, di, dj, aH, dk, bS, aI, bT, bU, j, dl int32
	var bV, k, dm, bW, bX, l, n int32
	_ = cY
	p = 0
	bY = m.G0
	g = bY - 96
	m.G0 = g
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < bZ {
		l = p
		n = g
		goto a
	}
	switch l0 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	l = p
	n = g
a:
	m.G0 = n + 96
	m.StepsLeft = b
	return l
d:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if l1 != 0 {
		goto H
	}
	bS = l2
	aI = g
	bT = O
	bU = aj
I:
	m.StepsLeft = b - 1
	j = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		bW = bS
		bX = aI
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = 32
	dl = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25837860
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(j))) = 25906384
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = bT
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = bV
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = bU
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = j + 68
	l = j
	n = aI
	goto a
J:
	aP = *(*int32)(unsafe.Add(a, _consts[108]))
	if aP <= 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	l = p
	n = g
	goto a
f:
	if 0 < ah {
		l = p
		n = g
		goto a
	}
	L = ai
	N = ag
	goto d
G:
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if b2 != 0 {
		goto J
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(b3)
	m.StepsLeft = b - 1
	Fn10595(m, 2, l2)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[108])) = aO
	ag = 25958200
	ah = aO
	ai = 25958204
	goto f
F:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if b1 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[111]))
	if aN <= 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN
	l = p
	n = g
	goto a
E:
	b0 = *(*int32)(unsafe.Add(a, _consts[112]))
	if b0 == 0 {
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, _consts[113]))
	if aK <= 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	l = p
	n = g
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	m.StepsLeft = b - 1
	Fn10595(m, 0, l2)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[113])) = aJ
	ag = 25958168
	ah = aJ
	ai = 25958172
	goto f
O:
	L = 25958172
	N = 25958168
	goto d
L:
	aL = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(aL)
	m.StepsLeft = b - 1
	Fn10595(m, aL, l2)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[111])) = aM
	ag = 25958184
	ah = aM
	ai = 25958188
	goto f
M:
	L = 25958188
	N = 25958184
	goto d
K:
	L = 25958204
	N = 25958200
	goto d
P:
	if base.B2i32(u == 0)|base.B2i32(u == 25542640) != 0 {
		l = aH
		n = A
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	l = aH
	n = A
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 7
	l = 0
	n = bX
	goto a
Q:
	m.StepsLeft = b - 1
	k = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		bW = E
		bX = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 32
	dm = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 25906384
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = k + 68
	l = k
	n = A
	goto a
H:
	m.StepsLeft = b - 1
	ak = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto R
	}
	al = 0
	m.StepsLeft = b - 1
	d = Fn8848(m, al, al, 8575778, 2, l2)
	a = m.M
	b = m.StepsLeft
	aQ = 8445920
	b4 = m.G0
	q = b4 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aQ
	if l2 == al {
		s = d
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b5 {
		s = d
		goto c
	}
	if d == 0 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(am&-268435456 != 536870912)&base.B2i32(am&-536870912 != 1073741824) == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	s = d
c:
	m.G0 = q + 16
	if O <= 0 {
		E = l2
		K = ak
		A = g
		aD = p
		aE = O
		aF = aj
		h = s
		goto r
	}
	aU = l1
	e = l2
	v = ak
	c = g
	B = p
	an = O
	F = 8
	ao = aj
	o = s
	ap = p
	ci = l1 + 1
	cj = g + 89
	ck = g + 30
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 2
	t = *(*int32)(unsafe.Add(a, uint32(ao+ap<<(uint(aV)%32))))
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = r
	P = c + 92
	cl = m.G0
	Q = cl - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r
	if e == r {
		i = r
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < cm {
		i = r
		goto b
	}
	if o == 0 {
		goto V
	}
	if t < 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if cn <= t {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+88))
	switch int32(uint32(G) >> 28) {
	case 0, 6:
		goto W
	case 1, 7, 14:
		goto X
	case 2, 4, 5:
		goto Y
	case 3:
		goto Z
	case 8, 9:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	i = r
b:
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if cx <= 0 {
		goto ab
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cL&4 == 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a9 = cM - 4
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cN - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = cO - 4
	if bb == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
g:
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cP)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < cQ {
		goto h
	}
	if aU != 0 {
		goto ad
	}
ae:
	if B < F {
		goto af
	}
	ay = F + 8
	ab = ay << 2
	if v == 25542640 {
		goto ag
	}
	if ab != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
ai:
	ad = 25542640
	aA = ay
t:
	*(*int32)(unsafe.Add(a, uint32(ad+B<<2))) = t
	aB = ad
	aC = B + 1
	bH = aA
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if dc&4 == 0 {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bI = dd - 4
	de = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = de - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bK = df - 4
	if bK == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
i:
	bL = ap + 1
	if bL != an {
		v = aB
		B = aC
		F = bH
		ap = bL
		goto U
	}
	E = e
	K = aB
	A = c
	aD = aC
	aE = an
	aF = ao
	h = o
r:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if dg <= 0 {
		goto ak
	}
	bM = 0
	if K == 25542640 {
		u = bM
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	u = bM
u:
	if h == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bN != 0 {
		goto al
	}
am:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = 0
	if base.B2i32(aG == bP)|base.B2i32(aG == 25542640) == bP {
		goto an
	}
ao:
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bQ = 0
	if base.B2i32(af == 25542640)|base.B2i32(af == bQ)|base.B2i32(af == h+20) == bQ {
		goto ap
	}
aq:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bR
	di = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(di != 19700503) != 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if dj != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
j:
	aH = 0
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	if aH < dk {
		goto P
	}
	if u != 0 {
		goto Q
	}
	bS = E
	aI = A
	bT = aE
	bU = aF
	goto I
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	l = 0
	n = g
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	s = d
	goto c
T:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = q + 8
	m.StepsLeft = b - 1
	aT = Fn8891(m, aR+20, am, q+4, aS)
	a = m.M
	b = m.StepsLeft
	if aT == -1 {
		goto ar
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	ch = Fn8846(m, aR, aT, ce, -1, cf, cg, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	s = ch
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	s = d
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aQ
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if b6 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	b7 = Fn8856(m, d, aS, q+12, l2)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b8 {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	cd = Fn8846(m, b7, b9, ca, -1, cb, cc, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	s = cd
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	i = r
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	i = r
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	i = r
	goto b
Z:
	m.StepsLeft = b - 1
	cw = Fn8843(m, o, G, t, P, e)
	a = m.M
	b = m.StepsLeft
	i = cw
	goto b
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	cu = Fn8894(m, ct+20, G, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn8843(m, o, cu, t, P, e)
	a = m.M
	b = m.StepsLeft
	i = cv
	goto b
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	cr = Fn8892(m, cq+20, G, t, Q+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn8843(m, o, cr, t, P, e)
	a = m.M
	b = m.StepsLeft
	i = cs
	goto b
W:
	co = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	cp = Fn8876(m, co+20, G, P)
	a = m.M
	b = m.StepsLeft
	i = cp
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	f = c + 24
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if R&16 == 0 {
		goto as
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	goto ac
as:
	S = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if S == 0 {
		goto at
	}
	aZ = -1
	a0 = base.B2i32(H == aZ)
	if a0&0|base.B2i32(H < aZ) == 0 {
		goto au
	}
av:
	if R&4 == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = cD - 4
	cE = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if a2 != 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = cF - 4
	if a3 == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
l:
	cG = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cG)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto k
at:
	if R&4 == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cz - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = cA - 4
	if aY == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
m:
	cB = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cB)
	goto k
w:
	if R&4 == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = cH - 4
	cI = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cI - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if a5 != 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = cJ - 4
	if a6 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
n:
	if H == -1 {
		goto aw
	}
	I = H
ax:
	if I <= 1023 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	a8 = 65512
az:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I + 1
	goto k
au:
	if a0|0 != 0 {
		goto w
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(S+H<<1))))
	if cC == 0 {
		goto w
	}
	goto av
aw:
	aq = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = aq + 2
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(S+aq))))
	if cK != 0 {
		aq = a7
		goto aA
	}
	I = (a7 - 2) >> 1
	goto ax
ay:
	a8 = I<<5 | 8
	goto az
x:
	aB = v
	aC = B
	bH = F
	goto aj
h:
	ac = c + 24
	*(*int32)(unsafe.Add(a, uint32(ac))) = 25837860
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if c8&4 == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bE = c9 - 4
	da = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = da - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bG = db - 4
	if bG == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
o:
	E = e
	K = v
	A = c
	aD = B
	aE = an
	aF = ao
	h = o
	goto r
ad:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(cR)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if bc&1 != 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = base.I32_extend16_s(bc)
	if ar < 0 {
		goto aB
	}
	w = ar >> 5
aC:
	if w <= 0 {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ar&2 != 0 {
		goto aD
	}
	bd = cT
aE:
	be = w>>31&w<<1 + bd
	if be == 25906352 {
		goto z
	}
	bf = 11
	if uint32(bf) <= uint32(w) {
		goto aF
	}
	bg = w
aG:
	bh = bg + 1
	T = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(T+be))))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(T)+uint32(_consts[114]))))
	if cU != cV {
		goto y
	}
	bi = 1
	bj = bh - bi
	if bi < bj {
		bh = bj
		T = T + 2
		goto aH
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25906352
	if w != 11 {
		goto A
	}
	D = 1
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	av = D
B:
	if 0 < av {
		goto h
	}
aI:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if bv != 0 {
		goto aJ
	}
	bD = bu
aK:
	if bD&255 != 0 {
		goto x
	}
	goto ae
A:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bk
	x = c + 92
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if cW <= bk {
		goto aL
	}
	y = 0
aM:
	if y == 0 {
		goto aN
	}
	at = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = at + 2
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(y+at))))
	if c1 != 0 {
		at = bm
		goto aO
	}
	z = (bm - 2) >> 1
	if z <= 0 {
		goto C
	}
	bn = 4
	if uint32(bn) <= uint32(z) {
		goto aP
	}
	bo = z
aQ:
	au = bo - 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(V) <= 127 {
		goto aR
	}
aS:
	bp = 0
aT:
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bp)
	if au == 0 {
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if uint32(W) <= 127 {
		goto aU
	}
aV:
	bq = 0
aW:
	*(*uint8)(unsafe.Add(a, uint32(c+89))) = uint8(bq)
	if au == 1 {
		goto p
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if uint32(X) <= 127 {
		goto aX
	}
aY:
	br = 0
aZ:
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(br)
	if au == 2 {
		goto p
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if uint32(Y) <= 127 {
		goto a0
	}
a1:
	bs = 0
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(bs)
p:
	if z <= 4 {
		goto C
	}
	D = 15
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25906352
	goto A
aB:
	w = cS
	goto aC
aD:
	bd = ck
	goto aE
aF:
	bg = bf
	goto aG
aL:
	C = 0
	m.StepsLeft = b - 1
	as = Fn8848(m, C, C, 8575778, 2, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	U = Fn8855(m, as, 8445920, C, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cX = Fn10597(m, U, c+24, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cY = Fn8855(m, as, 8441290, U, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cZ = Fn8847(m, U, cX, C, x)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn8838(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, as)
	a = m.M
	b = m.StepsLeft
	if c0 <= C {
		goto a3
	}
	bl = C
a4:
	y = bl
	goto aM
a3:
	bl = cZ
	goto a4
aN:
	D = 1
	goto e
C:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z < 0 {
		goto a5
	}
	if 0 < Z {
		goto a6
	}
	if 3 < uint32(z) {
		goto a7
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(c+88+z))) = uint8(bt)
	if Z != -124 {
		goto aI
	}
	D = bt
	goto e
aP:
	bo = bn
	goto aQ
aR:
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>3)&8188)+uint32(_consts[115])))
	if int32(uint32(c2)>>(uint(V)%32))&1 != 0 {
		bp = V
		goto aT
	}
	goto aS
aU:
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>3)&8188)+uint32(_consts[115])))
	if int32(uint32(c3)>>(uint(W)%32))&1 != 0 {
		bq = W
		goto aW
	}
	goto aV
aX:
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>3)&8188)+uint32(_consts[115])))
	if int32(uint32(c4)>>(uint(X)%32))&1 != 0 {
		br = X
		goto aZ
	}
	goto aY
a0:
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>3)&8188)+uint32(_consts[115])))
	if int32(uint32(c5)>>(uint(Y)%32))&1 != 0 {
		bs = Y
		goto a2
	}
	goto a1
a5:
	av = Z
	goto B
a6:
	av = Z
	goto B
a7:
	D = -124
	goto e
aJ:
	aa = bv
	J = bu
	aw = ci
	ax = cj
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 255
	if uint32((aa-65)&bw) < 26 {
		goto a9
	}
	bx = aa
ba:
	by = 255
	if uint32((J-65)&by) < 26 {
		goto bb
	}
	bz = J
bc:
	if base.B2i32(J&bw == 0)|base.B2i32(bx&by != bz&255) != 0 {
		goto x
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bC = 1
	if bB != 0 {
		aa = bB
		J = bA
		aw = aw + bC
		ax = ax + bC
		goto a8
	}
	bD = bA
	goto aK
a9:
	bx = aa | 32
	goto ba
bb:
	bz = J | 32
	goto bc
af:
	ad = v
	aA = F
	goto t
D:
	if az != 0 {
		ad = az
		aA = ay
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto h
ah:
	m.StepsLeft = b - 1
	c7 = Fn1064(m, v, ab)
	a = m.M
	b = m.StepsLeft
	az = c7
	goto D
ag:
	if ab == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	c6 = Fn1061(m, ab)
	a = m.M
	b = m.StepsLeft
	az = c6
	goto D
ak:
	u = K
	goto u
al:
	ae = bN
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = dh - 1
	bO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bO != 0 {
		ae = bO
		goto bd
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto aq
}
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bh, c, bi, bj, ag, bk, ah, bl, ai, bm, bn, bo, aj, ak, al int32
	var bp, bq, h, K, br, bs, bt, L, am, bu, an, N, o, j, O, P int32
	var Q, bv, ao, bw, p, ap, aq, ar, bx, by, R, bz, bA, as, at, au int32
	var bB, bC, S, bD, bE, av, aw, ax, bF, bG, bH, ay, v, bI, bJ, az int32
	var bK, w, bL, T, aA, aB, aC, aD, U, V, W, X, aE, bM, aF, aG int32
	var aH, q, x, Y, bN, bO, bP, bQ, aI, aJ, bR, r, bS, bT, aK, bU int32
	var aL, bV, aM, y, bW, bX, aN, bY, aO, bZ, aP, s, t, z, b0, aQ int32
	var u, b1, b2, k, b3, aR, aS, b4, Z, b5, b6, b7, b8, b9, aT, i int32
	var ca, cb, cc, aU, cd, aV, ce, cf, aW, cg, ch, ci, cj, ck, cl, cm int32
	var aX, cn, A, aY, aa, co, cp, e, ab, cq, cr, cs, ct, aZ, B, g int32
	var l, C, cu, cv, D, cw, a0, cx, E, a1, cy, a2, cz, a3, cA, a4 int32
	var ac, a5, cB, a6, F, a7, cC, cD, cE, a8, cF, cG, a9, cH, ba, cI int32
	var bb, cJ, bc, bd, G, H, I, ad, ae, J, af, cK, f, cL, cM, be int32
	var cN, bf, cO, bg, n int32
	_, _, _, _ = bA, bH, bR, cK
	d = 0
	bh = m.G0
	c = bh - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bi&4 == d {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ag = bj - 4
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bk - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ai = bl - 4
	if ai == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
f:
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bn {
		n = d
		goto c
	}
	if l3 == 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = l3 << 30 >> 31 & 3
	if l3&4 != 0 {
		goto s
	}
	al = ak
t:
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+60))
	m.StepsLeft = b - 1
	h = m.T0[bq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aj, l1, l2, al, l6)
	a = m.M
	b = m.StepsLeft
	K = 0
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	if K < br {
		n = K
		goto c
	}
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	if h != 0 {
		goto u
	}
v:
	s = 0
	t = d
w:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25907160
	z = l0 + 200
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if b0 != 0 {
		goto x
	}
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if aQ != 0 {
		goto z
	}
A:
	u = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if u < b1 {
		e = u
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if k != 0 {
		goto B
	}
C:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	if b9 == 0 {
		goto D
	}
E:
	cl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cl {
		e = u
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if cm != 0 {
		goto F
	}
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if aX != 0 {
		goto H
	}
I:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	aY = 0
	if base.B2i32(A == aY)|base.B2i32(cn <= aY) != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aa = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	m.StepsLeft = b - 1
	m.T0[cp].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
L:
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25907160
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ab != 0 {
		goto M
	}
N:
	cs = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cs <= 0 {
		goto O
	}
	f = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cL&4 == 0 {
		n = f
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+96))
	be = cM - 4
	cN = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cN - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		n = f
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bg = cO - 4
	if bg == 25542640 {
		n = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	n = f
c:
	m.G0 = c + 144
	m.StepsLeft = b
	return n
u:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bu <= 0 {
		goto Q
	}
	N = 0
	o = d
	j = d
	O = d
	P = L
	Q = d
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bv+j)))
	if ao != 0 {
		goto S
	}
	p = 0
T:
	if N < p {
		goto U
	}
	aB = N
	aC = P
	aD = Q
V:
	U = aB
	V = O
	W = aC
	X = aD
W:
	aE = o + 1
	bM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aE < bM {
		N = U
		o = aE
		j = j + 4
		O = V
		P = W
		Q = X
		goto R
	}
	aF = U
	aG = V
	aH = X
X:
	q = aF
	x = aH
	Y = base.B2i32(aG&255 != 0)
m:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bP <= 0 {
		goto Y
	}
	r = K
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bS&4 == 0 {
		f = r
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = bT - 4
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bU - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		f = r
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = bV - 4
	if aM == 25542640 {
		f = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	f = r
	goto b
r:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	goto v
s:
	al = ak | 24
	goto t
P:
	am = 0
	q = am
	x = d
	Y = am
	goto m
Q:
	an = 0
	q = an
	x = d
	Y = an
	goto m
S:
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	p = bw
	goto T
U:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if ap&1 != 0 {
		goto aa
	}
	aq = ap & 30
ab:
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bx <= o {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	R = *(*int32)(unsafe.Add(a, uint32(by+j)))
	if R == 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(R)+72)))
	if bz == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bA = Fn8750(m, c+80, R+4, 0)
	a = m.M
	b = m.StepsLeft
d:
	ay = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bI <= o {
		w = ay
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	az = *(*int32)(unsafe.Add(a, uint32(bJ+j)))
	if az == 0 {
		w = ay
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	w = bK
n:
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bL {
		goto ac
	}
	if base.I32_popcnt(w) != 1 {
		goto ad
	}
	T = 1
	switch base.I32_ctz(w) - T {
	case 0, 3:
		U = p
		V = T
		W = v
		X = T
		goto W
	case 1, 4:
		goto ae
	default:
	}
ad:
	aA = 0
af:
	aB = p
	aC = v
	aD = aA
	goto V
aa:
	aq = 2
	goto ab
g:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if as&1 != 0 {
		goto ag
	}
	at = as & 30
ah:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(at)
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bB <= o {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bC+j)))
	if S == 0 {
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+72)))
	if bD != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn8750(m, c+16, S+4, 0)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if aw != 0 {
		goto ai
	}
	ax = 8637602
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, bE, ax, c+80)
	a = m.M
	b = m.StepsLeft
	goto d
ag:
	at = 2
	goto ah
ai:
	ax = aw
	goto aj
ac:
	aF = p
	aG = O
	aH = Q
	goto X
ae:
	aA = 2
	goto af
ak:
	y = c + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bW&4 == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = bX - 4
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = bY - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aP = bZ - 4
	if aP == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
h:
	s = q
	t = x
	goto w
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aI < 0 {
		goto al
	}
	aJ = aI >> 5
am:
	if (base.B2i32(q != aJ-l2)|Y)&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bR = Fn8750(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	r = q
	goto Z
al:
	aJ = bQ
	goto am
x:
	m.StepsLeft = b - 1
	Fn10689(m, z, l6)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn10690(m, z, aQ, l1, l2, l2, c+16, l6)
	a = m.M
	b = m.StepsLeft
	goto A
i:
	if 0 < J {
		goto an
	}
ao:
	f = J
	goto b
O:
	if e == 0 {
		J = s
		af = t
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ == 0 {
		ad = s
		ae = t
		goto o
	}
	B = 0
	g = aZ
	l = s
	C = t
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B < cu {
		goto aq
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ad = l
	ae = C
o:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	J = ad
	af = ae
	goto i
J:
	ct = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ct <= 0 {
		J = s
		af = t
		goto i
	}
	f = 0
	goto b
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aR < 0 {
		goto ar
	}
	aS = aR >> 5
as:
	if b2 != aS-l2 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Z = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto L
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto C
ar:
	aS = b3
	goto as
at:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	if b4 == 0 {
		goto aw
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	e = Z
	goto a
D:
	aT = 0
	m.StepsLeft = b - 1
	i = Fn10594(m, 1, aT, l6)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ca <= aT {
		goto ax
	}
	if i == 0 {
		e = u
		goto a
	}
e:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cj {
		e = u
		goto a
	}
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(ck)
	goto E
ax:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	m.StepsLeft = b - 1
	aU = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, i, l6)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cd {
		goto e
	}
	aV = aU
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn10645(m, l0, aV)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+28))
	m.StepsLeft = b - 1
	aW = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, i, l6)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cg <= 0 {
		aV = aW
		goto ay
	}
	goto e
F:
	m.StepsLeft = b - 1
	Fn10689(m, z, l6)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn10690(m, z, aX, l1, l2, l2, c+16, l6)
	a = m.M
	b = m.StepsLeft
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	e = aa
	goto a
M:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.StepsLeft = b - 1
	m.T0[cr].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	goto N
az:
	ad = H
	ae = I
	goto o
j:
	if G != 0 {
		B = B + 1
		g = G
		l = H
		C = I
		goto ap
	}
	goto az
p:
	G = bc
	H = bd
	I = 0
	goto j
q:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cF&4 == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a9 = cG - 4
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cH - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bb = cI - 4
	if bb == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
k:
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 0
	bc = g
	bd = a8
	goto p
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = *(*int32)(unsafe.Add(a, uint32(cv+B<<2)))
	if D == 0 {
		goto aA
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cw < l {
		G = g
		H = l
		I = C
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if E == 0 {
		goto aB
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if a1&16 == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = cC
	bd = a0
	goto p
aA:
	if 0 <= l {
		G = g
		H = l
		I = C
		goto j
	}
	a8 = -1
	goto q
aB:
	a8 = a0
	goto q
aC:
	if a1&4 == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a2 = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cz - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a4 = cA - 4
	if a4 == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
l:
	ac = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = ac + 2
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(E+ac))))
	if cB != 0 {
		ac = a5
		goto aE
	}
	a6 = 1
	F = (a5 - 2) >> (uint(a6) % 32)
	if F <= 1023 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = F
	a7 = 65512
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = F + a6
	goto aD
aF:
	a7 = F<<5 | 8
	goto aG
an:
	*(*int32)(unsafe.Add(a, uint32(l5))) = af
	m.StepsLeft = b - 1
	cK = Fn8750(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	goto ao
}
func Fn10876(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, aA, b1, k, aB, u, P, b2, aC, Q, R, v, aD, S, T, aE int32
	var w, aF, U, g, l, aG, aH, aI, V, aJ, aK, aL, aM, n, o, W int32
	var h, x, p, aN, c, f, X, aO, y, z, aP, A, b3, aQ, b4, aR int32
	var b5, Y, b6, aS, aT, aU, B, aV, b7, aW, Z, aX, C, aa, i, D int32
	var E, aY, aZ, a0, F, a1, a2, a3, a4, a5, ab, G, H, a6, a7, ac int32
	var ad, a8, a9, ba, bb, b8, bc, ae, q, b9, bd, af, be, bf, d, I int32
	var ag, ah, r, bg, bh, bi, ai, bj, bk, bl, j, bm, s, bn, bo, bp int32
	var ca, J, bq, K, aj, br, L, t, bs, bt, bu, bv, bw, bx, ak, al int32
	var by, bz, bA, bB, am, bC int32
	var bD, N, an, bE, bF, ao, bG, O, bH, cb, bI, bJ, cc, bK, ap, aq int64
	var bL, cd, ar, bM, bN, as, bO, ce, cf, cg, ch, at, bP, ci, cj, au int64
	var bQ, bR, av, bS, ck, cl, bT, aw, bU, cm, bV, bW, cn, bX, ax, ay int64
	var bY, co, az, bZ, b0 int64
	e = 0
	if l1 == e {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if l1 <= 1185 {
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bC)
	goto b
i:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(b1)
	bC = aA
	goto e
c:
	if n != 0 {
		goto k
	}
	s = o
	bn = e
l:
	bo = s & 65535
	if bo == 0 {
		goto b
	}
	bp = base.I32_div_s(l1, int32(28))
	ca = bn + bp
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ca)
	J = base.I32_extend16_s(s)
	if 128 <= J {
		goto a
	}
	if J <= 0 {
		goto b
	}
	bq = 28
	K = l1 - bp*bq
	aj = bq - K
	br = l0 + 4
	L = 0
	if bo != 1 {
		goto m
	}
	by = L
	bz = L
n:
	bA = br + bz<<2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = int32(int64(bB<<(uint(K)%32))+int64(by)) & 268435455
	am = int32(uint32(bB) >> (uint(aj) % 32))
o:
	if am == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(br+J<<2))) = am
	bC = s + 1
	goto e
f:
	S = l0 + 4
	T = S
	aE = 0
	w = e
	O = bG
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_wrap_i64(O) & 268435455
	aF = 1
	U = aE + aF
	g = w + aF
	if base.B2i32(uint64(O) < 268435456) == 0 {
		T = T + 4
		aE = U
		w = g
		O = int64(uint64(O) >> 28)
		goto p
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	if aD&1 == 0 {
		n = v
		o = g
		goto c
	}
	if U == 1 {
		goto q
	}
	l = l0 + 8
	aG = 0
	bH = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = l - 4
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	bI = 5
	bJ = cb*bI + bH
	aI = 268435455
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.I32_wrap_i64(bJ) & aI
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	bK = 28
	ap = cc*bI + int64(uint64(bJ)>>(uint(bK)%64))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(ap) & aI
	aq = int64(uint64(ap) >> (uint(bK) % 64))
	V = aG + 2
	if U&-2 != V {
		l = l + 8
		aG = V
		bH = aq
		goto r
	}
	if g&1 == 0 {
		bM = aq
		bN = ap
		goto s
	}
	aJ = V
	bL = aq
t:
	aK = S + aJ<<2
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	ar = cd*5 + bL
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.I32_wrap_i64(ar) & 268435455
	bM = int64(uint64(ar) >> 28)
	bN = ar
s:
	if uint64(bN) < 268435456 {
		n = v
		o = g
		goto c
	}
	if 127 <= uint32(w&65535) {
		goto a
	}
	aL = 2
	aM = w + aL
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aM)
	*(*uint32)(unsafe.Add(a, uint32(S+g&65535<<(uint(aL)%32)))) = uint32(bM)
	n = v
	o = aM
	goto c
j:
	k = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k <= l1 {
		k = k << 1
		goto u
	}
	aB = k >> 2
	bD = 5
	if uint32(k) < 4 {
		goto v
	}
	u = aB
	P = e
	N = bD
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = N * N
	b2 = base.B2i32(2305843009213693951 < uint64(an))
	aC = l1 & u
	if aC != 0 {
		goto x
	}
	Q = P
y:
	if 2305843009213693951 < uint64(an) {
		goto z
	}
	bE = 5
A:
	if aC != 0 {
		goto B
	}
	bF = 1
C:
	ao = bF * an
	R = u >> 1
	if uint32(u) < 2 {
		goto D
	}
	if uint64(ao) < 4294967296 {
		u = R
		P = Q
		N = ao
		goto w
	}
D:
	if base.B2i32(N == 0) == 0 {
		v = R
		aD = Q
		bG = ao
		goto f
	}
	n = R
	o = e
	goto c
v:
	v = aB
	aD = e
	bG = bD
	goto f
x:
	Q = b2 | P
	goto y
z:
	bE = 1
	goto A
B:
	bF = bE
	goto C
q:
	aJ = 0
	bL = 0
	goto t
k:
	W = l0 + 8
	h = l0 + 4
	x = n
	p = o
	aN = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = base.I32_extend16_s(p)
	if c <= 64 {
		goto F
	}
	goto a
G:
	s = j
	bn = I
	goto l
g:
	if c < f {
		goto H
	}
	bc = aN
I:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f)
	ae = bc << 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ae)
	if 0 < base.I32_extend16_s(f) {
		goto J
	}
	if f&65535 != 0 {
		d = f
		I = ae
		goto h
	}
	be = 0
K:
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bf)
	d = be
	I = bf
h:
	if l1&x == 0 {
		goto L
	}
	ag = d & 65535
	if ag == 0 {
		goto M
	}
	ah = base.I32_extend16_s(d)
	if ah <= 0 {
		goto N
	}
	if ag == 1 {
		goto O
	}
	r = W
	bg = 0
	bU = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = r - 4
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(bh))))
	bV = 5
	bW = cm*bV + bU
	bi = 268435455
	*(*int32)(unsafe.Add(a, uint32(bh))) = base.I32_wrap_i64(bW) & bi
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bX = 28
	ax = cn*bV + int64(uint64(bW)>>(uint(bX)%64))
	*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_wrap_i64(ax) & bi
	ay = int64(uint64(ax) >> (uint(bX) % 64))
	ai = bg + 2
	if ah&32766 != ai {
		r = r + 8
		bg = ai
		bU = ay
		goto P
	}
	if d&1 == 0 {
		bZ = ay
		b0 = ax
		goto Q
	}
	bj = ai
	bY = ay
R:
	bk = h + bj<<2
	co = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	az = co*5 + bY
	*(*int32)(unsafe.Add(a, uint32(bk))) = base.I32_wrap_i64(az) & 268435455
	bZ = int64(uint64(az) >> 28)
	b0 = az
Q:
	if uint64(b0) < 268435456 {
		goto S
	}
	if 128 <= uint32(ag) {
		goto a
	}
	bl = d + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bl)
	*(*uint32)(unsafe.Add(a, uint32(h+ah<<2))) = uint32(bZ)
	j = bl
d:
	bm = 1
	if uint32(bm) < uint32(x) {
		x = x >> (uint(bm) % 32)
		p = j
		aN = I
		goto E
	}
	goto G
F:
	f = c << 1
	if base.I32_extend16_s(p) <= 0 {
		goto T
	}
	if 4 <= uint32(p&65535) {
		goto U
	}
	aT = 0
V:
	aU = 2
	B = h + aT<<(uint(aU)%32)
	aV = c & 3
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B+c<<(uint(aU)%32)))) = b7
	aW = aV - 1
	if aW != 0 {
		B = B + 4
		aV = aW
		goto W
	}
X:
	Z = c << 2
	aX = Z + h
	C = 1
	aa = l0 + Z
	i = 0
	as = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto Z
	}
	D = W + Z
	E = aa
	aY = 0
	bO = as
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 4
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(D-aZ))))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(E+aZ))))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	at = ce*cf + bO + cg*ch
	a0 = 8
	F = aY + 2
	if C&-2 != F {
		D = D + a0
		E = E - a0
		aY = F
		bO = at
		goto aa
	}
	if C&1 == 0 {
		au = at
		goto ab
	}
	a1 = F
	bP = at
	a2 = i - F
ac:
	a3 = 2
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(aX+a1<<(uint(a3)%32)))))
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(aX+a2<<(uint(a3)%32)))))
	au = ci*cj + bP
ab:
	*(*int32)(unsafe.Add(a, uint32(h+i<<2))) = base.I32_wrap_i64(au) & 268435455
	a4 = 1
	bQ = int64(uint64(au) >> 28)
	a5 = i + a4
	if c != a5 {
		C = C + a4
		aa = aa + 4
		i = a5
		as = bQ
		goto Y
	}
	bR = bQ
	goto g
T:
	bR = 0
	goto g
U:
	X = 2
	aO = int32(uint32(c)>>(uint(X)%32)) & 8191
	y = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + (l0 + c<<(uint(X)%32))
	aP = 4
	A = l0 + y
	b3 = *(*int32)(unsafe.Add(a, uint32(A+aP)))
	*(*int32)(unsafe.Add(a, uint32(z+aP))) = b3
	aQ = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(A+aQ)))
	*(*int32)(unsafe.Add(a, uint32(z+aQ))) = b4
	aR = 12
	b5 = *(*int32)(unsafe.Add(a, uint32(A+aR)))
	*(*int32)(unsafe.Add(a, uint32(z+aR))) = b5
	Y = 16
	b6 = *(*int32)(unsafe.Add(a, uint32(A+Y)))
	*(*int32)(unsafe.Add(a, uint32(z+Y))) = b6
	aS = y + Y
	if aO<<4 != aS {
		y = aS
		goto ad
	}
	if p&3 == 0 {
		goto X
	}
	aT = aO << (uint(X) % 32)
	goto V
Z:
	a1 = 0
	bP = as
	a2 = i
	goto ac
H:
	ab = W + c<<3
	G = c
	av = bR
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	a6 = G - H + 1
	if a6 < H {
		goto af
	}
	aw = av
ag:
	*(*int32)(unsafe.Add(a, uint32(h+G<<2))) = base.I32_wrap_i64(aw) & 268435455
	bb = G + 1
	if bb != f {
		ab = ab + 4
		G = bb
		av = int64(uint64(aw) >> 28)
		goto ae
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	bc = b8
	goto I
af:
	a7 = H << 2
	ac = l0 + c<<2 + a7
	ad = ab - a7
	a8 = a6
	bS = av
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	bT = ck*cl + bS
	a9 = 4
	ba = a8 + 1
	if ba < H {
		ac = ac - a9
		ad = ad + a9
		a8 = ba
		bS = bT
		goto ah
	}
	aw = bT
	goto ag
J:
	q = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+q&65535<<2)))
	if b9 != 0 {
		goto aj
	}
	bd = 1
	af = q - bd
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(af)
	if bd < base.I32_extend16_s(q) {
		q = af
		goto ai
	}
	be = af
	goto K
aj:
	d = q
	I = ae
	goto h
L:
	j = d
	goto d
M:
	j = 0
	goto d
N:
	j = d
	goto d
O:
	bj = 0
	bY = 0
	goto R
S:
	j = d
	goto d
m:
	t = l0 + 8
	bs = L
	bt = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = t - 4
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = 268435455
	*(*int32)(unsafe.Add(a, uint32(bu))) = int32(int64(bs)+int64(bv<<(uint(K)%32))) & bw
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(bx<<(uint(K)%32))+int64(int32(uint32(bv)>>(uint(aj)%32)))) & bw
	ak = int32(uint32(bx) >> (uint(aj) % 32))
	al = bt + 2
	if J&32766 != al {
		t = t + 8
		bs = ak
		bt = al
		goto ak
	}
	if s&1 == 0 {
		am = ak
		goto o
	}
	by = ak
	bz = al
	goto n
}
