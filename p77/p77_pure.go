//go:build !arm64 && !amd64

package p77

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p76"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn58(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, cw, d, bk, bl, bm, p, q, L, cx, ae, cy, cz, aI, aJ, cA int32
	var cB, bn, N, cC, n, s, bo, bp, aK, cD, cE, t, cF, cG, cH, bq int32
	var cI, cJ, cK, br, O, cL, o, u, bs, bt, aL, cM, cN, v, cO, cP int32
	var cQ, bu, cR, cS, cT, bv, P, cU, h, cV, cW, cX, cY, cZ, c0, Q int32
	var bw, bx, w, x, c1, c2, f, c3, aM, c4, af, c5, aN, c6, ag, c7 int32
	var c, R, by, k, bz, bA, bB, aO, c8, S, bC, l, bD, bE, bF, aP int32
	var c9, e, ah, bG, da, db, dc, bH, ai, aj, dd, de, df, ak, dg, dh int32
	var di, y, dj, dk, dl, dm, bI, bJ, dn, do, dp, bK, dq, dr, bL, bM int32
	var ds, aQ, aR, dt, du, bN, z, bO, dv, al, bP, dw, dx, j, aS, bQ int32
	var bR, T, aT, am, dy, aU, dz, dA, dB, dC, an, dD, dE, bS, bT, bU int32
	var dF, aV, aW, dG, ao, bV, dH, ap, dI, dJ, aX, U, dK, dL, A, dM int32
	var dN, dO, dP, dQ, dR, dS, aY, dT, dU, aZ, dV, dW, dX, aq, bW, dY int32
	var bX, ar, dZ, d0, a0, V, d1, d2, B, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, as, bY, ec, bZ, at, ed, ee, a1, W, ef, eg, C, eh, ei int32
	var ej, ek, el, em, en, a2, eo, ep, eq, au, b0, er, av, es, et, a3 int32
	var X, eu, ev, D, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aw, b1 int32
	var eG, ax, eH, eI, a4, Y, eJ, eK, E, eL, eM, eN, eO, eP, eQ, eR int32
	var a5, eS, a6, eT, eU, eV, eW, a7, eX, eY, eZ, a8, F, a9, e0, e1 int32
	var e2, b2, b3, b4, b5, b6, ba, e3, bb, e4, e5, ay, b7, e6, az, e7 int32
	var e8, bc, Z, e9, fa, G, fb, fc, fd, fe, ff, fg, fh, fi, fj, aA int32
	var b8, fk, aB, b9, fl, fm, bd, aa, fn, fo, H, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, aC, ca, fy, aD, cb, fz, fA, be, ab, fB, fC, I int32
	var fD, fE, fF, fG, fH, fI, fJ, aE, cc, fK, aF, cd, fL, fM, bf, ac int32
	var fN, fO, J, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, bg, bh, bi, f4, ce, f5, f6, f7, cf, f8, f9, cg, ga, gb int32
	var ch, i, g, gc, gd, ge, gf, gg, ci, cj, gh, ck, cl, gi, aG, gj int32
	var cm, gk, cn, gl, gm, bj, co, cp, cq, gn, gp, gq, gr, gs, gt int32
	var aH, r, cr, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, K, cs, ct int64
	var gE, gF, cu, cv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cC, cD, cL, cM, cU, dk, dE, dK, dL, dM, dN, dO, d1, d2, d3, d4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d5, ef, eg, eh, ei, ej, eu, ev, ew, ex, ey, eJ, eK, eL, eM, eN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e9, fa, fb, fc, fd, fn, fo, fp, fq, fr, fB, fC, fD, fE, fF, fN
	_, _, _, _, _, _ = fO, fP, fQ, fR, gj, gC
	ad = 0
	aH = 0
	cw = m.G0
	d = cw - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aH
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aH
	bk = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0
	bl = l0
	bm = bk
	p = ad
	q = ad
	r = aH
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bm) <= uint32(bl) {
		goto f
	}
	L = d + 48
	cx = m.G0
	ae = cx - 16
	m.G0 = ae
	cy = *(*int32)(unsafe.Add(a, uint32(L)))
	cz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(cz) <= uint32(cy) {
		aJ = 0
		goto g
	}
	m.StepsLeft = b - 1
	aI = Fn33(m, L, ae+8)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		aJ = aI
		goto g
	}
	cr = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	gu = int64(uint64(cr) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(L)+8)) = uint32(gu)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = base.I32_wrap_i64(cr) & 7
	aJ = aI
g:
	m.G0 = ae + 16
	if aJ == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch cA - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	h = d + 48
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch cV {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	case 5:
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = c0
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	bw = Q
s:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bx) < uint32(bw) {
		goto t
	}
u:
	w = p
	x = q
	K = r
a:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bl = c2
	bm = c1
	p = w
	q = x
	r = K
	goto i
v:
	f = d + 36
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aM = d + 80
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+91)))
	if c4 < 0 {
		goto w
	}
	af = aM
x:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aN = d - -64
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+75)))
	if c6 < 0 {
		goto y
	}
	ag = aN
z:
	c7 = m.G0
	c = c7 - 144
	m.G0 = c
	R = c + 132
	if af != 0 {
		goto A
	}
	by = 8637602
B:
	if af != 0 {
		goto C
	}
	k = 0
D:
	if uint32(k) < 2147483639 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto v
n:
	cT = m.G0
	bv = 16
	P = cT - bv
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	m.StepsLeft = b - 1
	cU = Fn33(m, d+48, P+8)
	a = m.M
	b = m.StepsLeft
	gB = *(*int64)(unsafe.Add(a, uint32(P)+8))
	m.G0 = P + bv
	w = p
	x = base.I32_wrap_i64(gB)
	K = r
	goto a
m:
	o = d + 36
	u = d + 48
	m.StepsLeft = b - 1
	gz = Fn28(m, u)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	aL = base.I32_wrap_i64(gz)
	if uint32(bs) < uint32(bt+aL) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn609(m, o, bt, aL)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cN + aL
G:
	v = d - -64
	cO = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if cO < 0 {
		goto H
	}
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cQ
	gA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(v))) = gA
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bu)
	cR = int32(*(*int8)(unsafe.Add(a, uint32(o)+11)))
	if cR < 0 {
		goto J
	}
K:
	w = p
	x = q
	K = r
	goto a
l:
	cK = m.G0
	br = 16
	O = cK - br
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	m.StepsLeft = b - 1
	cL = Fn33(m, d+48, O+8)
	a = m.M
	b = m.StepsLeft
	gy = *(*int64)(unsafe.Add(a, uint32(O)+8))
	m.G0 = O + br
	w = base.I32_wrap_i64(gy)
	x = q
	K = r
	goto a
k:
	n = d + 36
	s = d + 48
	m.StepsLeft = b - 1
	gw = Fn28(m, s)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = base.I32_wrap_i64(gw)
	if uint32(bo) < uint32(bp+aK) {
		goto L
	}
	m.StepsLeft = b - 1
	Fn609(m, n, bp, aK)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cE + aK
M:
	t = d + 80
	cF = int32(*(*int8)(unsafe.Add(a, uint32(t)+11)))
	if cF < 0 {
		goto N
	}
O:
	cH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cH
	gx = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(t))) = gx
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bq)
	cI = int32(*(*int8)(unsafe.Add(a, uint32(n)+11)))
	if cI < 0 {
		goto P
	}
Q:
	w = p
	x = q
	K = r
	goto a
j:
	cB = m.G0
	bn = 16
	N = cB - bn
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	m.StepsLeft = b - 1
	cC = Fn33(m, d+48, N+8)
	a = m.M
	b = m.StepsLeft
	gv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	m.G0 = N + bn
	w = p
	x = q
	K = gv
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	m.StepsLeft = b - 1
	cD = Fn40(m, n, 8637602)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto O
P:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto Q
F:
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	m.StepsLeft = b - 1
	cM = Fn40(m, o, 8637602)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto I
J:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto K
r:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = cZ + 4
	goto c
q:
	m.StepsLeft = b - 1
	gD = Fn28(m, h)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = cY + base.I32_wrap_i64(gD)
	goto c
p:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = cX + 8
	goto c
o:
	m.StepsLeft = b - 1
	gC = Fn28(m, h)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = cW
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	goto u
w:
	af = c3
	goto x
y:
	ag = c5
	goto z
A:
	by = af
	goto B
C:
	k = p
	goto D
R:
	S = c + 120
	if ag != 0 {
		goto S
	}
	bC = 8637602
T:
	if ag != 0 {
		goto U
	}
	l = 0
V:
	if uint32(l) < 2147483639 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if uint32(k) <= 10 {
		goto X
	}
	bz = 2147483640
	bA = k & bz
	m.StepsLeft = b - 1
	bB = Fn909(m, bA+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bA - bz
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	aO = bB
Y:
	if k != 0 {
		goto Z
	}
aa:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+k))) = uint8(c8)
	goto R
X:
	*(*uint8)(unsafe.Add(a, uint32(R)+11)) = uint8(k)
	aO = R
	goto Y
Z:
	base.MemoryCopy(m, aO, by, k)
	goto aa
S:
	bC = ag
	goto T
U:
	l = q
	goto V
ab:
	e = base.I32_wrap_i64(r)
	if e != 0 {
		goto ac
	}
ad:
	bG = 8393617
	m.StepsLeft = b - 1
	da = Fn1018(m, bG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, f, bG, da)
	a = m.M
	b = m.StepsLeft
ae:
	cf = c + 120
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(cf)+11)))
	if f8 < 0 {
		goto af
	}
ag:
	cg = c + 132
	ga = int32(*(*int8)(unsafe.Add(a, uint32(cg)+11)))
	if ga < 0 {
		goto ah
	}
ai:
	m.G0 = c + 144
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ch
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	i = d + 24
	g = d + 12
	gc = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if ch <= gc {
		goto aj
	}
	ge = *(*int32)(unsafe.Add(a, uint32(f)))
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn618(m, g, ge, gf)
	a = m.M
	b = m.StepsLeft
ak:
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if ci < 0 {
		goto al
	}
	cj = ci
am:
	if cj != 0 {
		goto an
	}
ao:
	gl = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if gl < 0 {
		goto ap
	}
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if co == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	cu = base.I64_extend_i32_u(co) | base.I64_extend_i32_u(bj)<<32
as:
	cv = cu
at:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 0 {
		goto au
	}
av:
	gn = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if gn < 0 {
		goto aw
	}
ax:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(aN)+11)))
	if gq < 0 {
		goto ay
	}
az:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(aM)+11)))
	if gs < 0 {
		goto aA
	}
aB:
	m.G0 = d + 96
	m.StepsLeft = b
	return cv
W:
	if uint32(l) <= 10 {
		goto aC
	}
	bD = 2147483640
	bE = l & bD
	m.StepsLeft = b - 1
	bF = Fn909(m, bE+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bE - bD
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	aP = bF
aD:
	if l != 0 {
		goto aE
	}
aF:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+l))) = uint8(c9)
	goto ab
aC:
	*(*uint8)(unsafe.Add(a, uint32(S)+11)) = uint8(l)
	aP = S
	goto aD
aE:
	base.MemoryCopy(m, aP, bC, l)
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ah + 12
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dc
	bH = *(*int32)(unsafe.Add(a, uint32(db)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = c + 108
	ai = c + 100
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(bH)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ak = *(*int32)(unsafe.Add(a, uint32(df)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+792))
	*(*int32)(unsafe.Add(a, uint32(ak)+792)) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = ak
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+84)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if di == 0 {
		goto aH
	}
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+1208))
	if bM == 0 {
		goto aJ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bM)))
	aQ = ds
aK:
	aR = c + 132
	m.StepsLeft = b - 1
	Fn108(m, aQ, aR, c+120)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	du = m.G0
	bN = 16
	z = du - bN
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aR
	bO = z + 8
	dv = m.G0
	al = dv - bN
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = dt
	bP = z + 4
	dw = *(*int32)(unsafe.Add(a, uint32(bP)))
	dx = m.G0
	j = dx - 32
	m.G0 = j
	aS = *(*int32)(unsafe.Add(a, uint32(al+12)))
	m.StepsLeft = b - 1
	Fn170(m, j+24, aS, dw)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		goto aL
	}
	T = j + 12
	m.StepsLeft = b - 1
	aT = Fn10869(m, 48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	am = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = am
	dy = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.StepsLeft = b - 1
	aU = Fn44(m, aT+16, dy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+28)) = am
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+20)) = cs
	*(*int64)(unsafe.Add(a, uint32(aU)+12)) = cs
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn171(m, aS, dA, bQ, dB)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = am
	if an != 0 {
		goto aM
	}
aN:
	bS = dC
	bT = 1
aO:
	*(*uint8)(unsafe.Add(a, uint32(bO)+4)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bS
	m.G0 = j + 32
	bU = 16
	m.G0 = al + bU
	dF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + bU
	m.StepsLeft = b - 1
	aV = Fn110(m, bL, aR, dF+28, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aW + 12
	dG = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dG
	if aV == 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(aV) | -498216206336
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aY + 52
	dT = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	*(*int32)(unsafe.Add(a, uint32(aY)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = c + 96
	m.StepsLeft = b - 1
	dV = Fn6959(m, dU, aZ, c+80)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		goto aQ
	}
aR:
	aq = c + 56
	bW = 8637602
	m.StepsLeft = b - 1
	dY = Fn1018(m, bW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aq, bW, dY)
	a = m.M
	b = m.StepsLeft
	bX = 16
	ar = c + bX
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn84(m, ar, dZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.G0
	a0 = d0 - bX
	m.G0 = a0
	m.StepsLeft = b - 1
	V = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn612(m, V, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d2 = Fn612(m, V, 8582551)
	a = m.M
	b = m.StepsLeft
	B = a0 + 4
	m.StepsLeft = b - 1
	Fn85(m, B, 8415160, aq, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, V, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d3 = Fn610(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, B, 8455847, ar, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, V, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d4 = Fn610(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d5 = Fn612(m, V, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = a0 + 16
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(ar)+11)))
	if d6 < 0 {
		goto aS
	}
aT:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(aq)+11)))
	if d8 < 0 {
		goto aU
	}
d:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
aV:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = bi
	if bi != 0 {
		goto aW
	}
	ce = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(bg)+84)) = ce
	if bh != 0 {
		goto aY
	}
aZ:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7
	goto ae
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah != 0 {
		goto aG
	}
	goto ad
aH:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = 0
	dk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(y)+1260)), base.Ui32(int32(8))))
	dl = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+1276)), uint32(dl))
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	m.StepsLeft = b - 1
	bI = Fn1044(m, dm)
	a = m.M
	b = m.StepsLeft
	if bI == dj {
		goto a0
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq+40))) = bI
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	goto aI
a2:
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(dr+40))) = bK
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+1268))
	if base.B2i32(bJ == 2)|base.B2i32(uint32(bJ-4) < 4294967293) == 0 {
		goto a4
	}
a5:
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	m.StepsLeft = b - 1
	bK = Fn1046(m, dp)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn7353(m, y)
	a = m.M
	b = m.StepsLeft
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(y)+1268)) = 2
	dn = *(*int32)(unsafe.Add(a, uint32(y)+1264))
	m.StepsLeft = b - 1
	do = Fn1033(m, dn)
	a = m.M
	b = m.StepsLeft
	if do != 0 {
		goto a3
	}
	goto a5
aJ:
	aQ = 0
	goto aK
aL:
	bS = bR
	bT = 0
	goto aO
aM:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j+16)+4)))
	if dD == 1 {
		goto a6
	}
	if an == 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
a7:
	goto aN
a6:
	m.StepsLeft = b - 1
	dE = Fn128(m, an+16)
	a = m.M
	b = m.StepsLeft
	goto a8
aP:
	ao = c + 72
	bV = 8637602
	m.StepsLeft = b - 1
	dH = Fn1018(m, bV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ao, bV, dH)
	a = m.M
	b = m.StepsLeft
	ap = c + 56
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn84(m, ap, dI)
	a = m.M
	b = m.StepsLeft
	dJ = m.G0
	aX = dJ - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	U = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn612(m, U, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn612(m, U, 8582551)
	a = m.M
	b = m.StepsLeft
	A = aX + 4
	m.StepsLeft = b - 1
	Fn85(m, A, 8415160, ao, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, U, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dM = Fn610(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, A, 8455847, ap, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, U, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dN = Fn610(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dO = Fn612(m, U, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = aX + 16
	dP = int32(*(*int8)(unsafe.Add(a, uint32(ap)+11)))
	if dP < 0 {
		goto a9
	}
ba:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(ao)+11)))
	if dR < 0 {
		goto bb
	}
bc:
	goto aV
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn1062(m, dS)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	eb = Fn6957(m, ea, aZ)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a2 + 52
	eo = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	*(*int32)(unsafe.Add(a, uint32(a2)+52)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	eq = Fn6961(m, ep, aZ, c - -64)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto bf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6738(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+1100))
	if 1 < eF {
		goto bg
	}
	ct = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if ct&-4294967296 == -498216206336 {
		goto bh
	}
bi:
	aC = c + 16
	ca = 8529440
	m.StepsLeft = b - 1
	fy = Fn1018(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aC, ca, fy)
	a = m.M
	b = m.StepsLeft
	aD = c + 44
	cb = 8637602
	m.StepsLeft = b - 1
	fz = Fn1018(m, cb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aD, cb, fz)
	a = m.M
	b = m.StepsLeft
	fA = m.G0
	be = fA - 16
	m.G0 = be
	m.StepsLeft = b - 1
	ab = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fB = Fn612(m, ab, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fC = Fn612(m, ab, 8582551)
	a = m.M
	b = m.StepsLeft
	I = be + 4
	m.StepsLeft = b - 1
	Fn85(m, I, 8415160, aC, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, ab, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn610(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, I, 8455847, aD, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, ab, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fE = Fn610(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fF = Fn612(m, ab, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + 16
	fG = int32(*(*int8)(unsafe.Add(a, uint32(aD)+11)))
	if fG < 0 {
		goto bj
	}
bk:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aC)+11)))
	if fI < 0 {
		goto bl
	}
b:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	goto d
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+1100))
	if base.B2i32(1 < dX) == 0 {
		goto bd
	}
	goto aR
aS:
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	d9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto d
be:
	as = c + 56
	bY = 8637602
	m.StepsLeft = b - 1
	ec = Fn1018(m, bY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, as, bY, ec)
	a = m.M
	b = m.StepsLeft
	bZ = 16
	at = c + bZ
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn84(m, at, ed)
	a = m.M
	b = m.StepsLeft
	ee = m.G0
	a1 = ee - bZ
	m.G0 = a1
	m.StepsLeft = b - 1
	W = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ef = Fn612(m, W, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eg = Fn612(m, W, 8582551)
	a = m.M
	b = m.StepsLeft
	C = a1 + 4
	m.StepsLeft = b - 1
	Fn85(m, C, 8415160, as, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, W, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eh = Fn610(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, C, 8455847, at, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, W, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ei = Fn610(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ej = Fn612(m, W, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + 16
	ek = int32(*(*int8)(unsafe.Add(a, uint32(at)+11)))
	if ek < 0 {
		goto bm
	}
bn:
	em = int32(*(*int8)(unsafe.Add(a, uint32(as)+11)))
	if em < 0 {
		goto bo
	}
bp:
	goto d
bm:
	el = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	goto bp
bf:
	au = c + 16
	b0 = 8637602
	m.StepsLeft = b - 1
	er = Fn1018(m, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, au, b0, er)
	a = m.M
	b = m.StepsLeft
	av = c + 44
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn84(m, av, es)
	a = m.M
	b = m.StepsLeft
	et = m.G0
	a3 = et - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	X = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eu = Fn612(m, X, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ev = Fn612(m, X, 8582551)
	a = m.M
	b = m.StepsLeft
	D = a3 + 4
	m.StepsLeft = b - 1
	Fn85(m, D, 8415160, au, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, X, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ew = Fn610(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, D, 8455847, av, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, X, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ex = Fn610(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ey = Fn612(m, X, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + 16
	ez = int32(*(*int8)(unsafe.Add(a, uint32(av)+11)))
	if ez < 0 {
		goto bq
	}
br:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(au)+11)))
	if eB < 0 {
		goto bs
	}
bt:
	goto b
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn1062(m, eA)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	goto bt
bg:
	aw = c + 16
	b1 = 8637602
	m.StepsLeft = b - 1
	eG = Fn1018(m, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aw, b1, eG)
	a = m.M
	b = m.StepsLeft
	ax = c + 44
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn84(m, ax, eH)
	a = m.M
	b = m.StepsLeft
	eI = m.G0
	a4 = eI - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	Y = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eJ = Fn612(m, Y, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eK = Fn612(m, Y, 8582551)
	a = m.M
	b = m.StepsLeft
	E = a4 + 4
	m.StepsLeft = b - 1
	Fn85(m, E, 8415160, aw, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, Y, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn610(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, E, 8455847, ax, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, Y, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eM = Fn610(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eN = Fn612(m, Y, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + 16
	eO = int32(*(*int8)(unsafe.Add(a, uint32(ax)+11)))
	if eO < 0 {
		goto bu
	}
bv:
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(aw)+11)))
	if eQ < 0 {
		goto bw
	}
bx:
	goto b
bu:
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	eR = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto bx
e:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	goto b
by:
	aE = c + 16
	cc = 8529440
	m.StepsLeft = b - 1
	fK = Fn1018(m, cc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aE, cc, fK)
	a = m.M
	b = m.StepsLeft
	aF = c + 32
	cd = 8637602
	m.StepsLeft = b - 1
	fL = Fn1018(m, cd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aF, cd, fL)
	a = m.M
	b = m.StepsLeft
	fM = m.G0
	bf = fM - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	ac = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fN = Fn612(m, ac, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fO = Fn612(m, ac, 8582551)
	a = m.M
	b = m.StepsLeft
	J = bf + 4
	m.StepsLeft = b - 1
	Fn85(m, J, 8415160, aE, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, ac, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn610(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, J, 8455847, aF, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, ac, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fQ = Fn610(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fR = Fn612(m, ac, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = bf + 16
	fS = int32(*(*int8)(unsafe.Add(a, uint32(aF)+11)))
	if fS < 0 {
		goto bz
	}
bA:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(aE)+11)))
	if fU < 0 {
		goto bB
	}
bC:
	goto e
bh:
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(ct)
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a5 + 12
	eS = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eS
	a6 = c + 52
	eT = *(*int32)(unsafe.Add(a, uint32(a6)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if base.B2i32(eW == 25380976) == 0 {
		goto bD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	eX = *(*int32)(unsafe.Add(a, uint32(a7)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if eZ == 25380976 {
		goto bE
	}
	a8 = a7
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn5120(m, a8)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto bG
	}
bH:
	a9 = 0
	if F == a9 {
		ba = a9
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if e2 != 25380976 {
		ba = a9
		goto h
	}
	b2 = F
bI:
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	b4 = 1
	b5 = 2
	if b3&b5 != 0 {
		goto bJ
	}
	b6 = b5
bK:
	ba = (0 - b3&b4) & b6
h:
	switch ba {
	case 0:
		goto bL
	case 1:
		goto by
	case 2:
		goto bM
	default:
	}
bD:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	goto bi
bL:
	aA = c + 16
	b8 = 8637602
	m.StepsLeft = b - 1
	fk = Fn1018(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aA, b8, fk)
	a = m.M
	b = m.StepsLeft
	aB = c + 32
	b9 = 8589771
	m.StepsLeft = b - 1
	fl = Fn1018(m, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, aB, b9, fl)
	a = m.M
	b = m.StepsLeft
	fm = m.G0
	bd = fm - 16
	m.G0 = bd
	m.StepsLeft = b - 1
	aa = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fn = Fn612(m, aa, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fo = Fn612(m, aa, 8582551)
	a = m.M
	b = m.StepsLeft
	H = bd + 4
	m.StepsLeft = b - 1
	Fn85(m, H, 8415160, aA, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, aa, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fp = Fn610(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, H, 8455847, aB, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, aa, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fq = Fn610(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fr = Fn612(m, aa, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = bd + 16
	fs = int32(*(*int8)(unsafe.Add(a, uint32(aB)+11)))
	if fs < 0 {
		goto bN
	}
bO:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(aA)+11)))
	if fu < 0 {
		goto bP
	}
bQ:
	goto e
bM:
	e3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	gE = *(*int64)(unsafe.Add(a, uint32(e3+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gE
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb + 52
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	*(*int32)(unsafe.Add(a, uint32(bb)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6748(m, e5, c+24, 1)
	a = m.M
	b = m.StepsLeft
	ay = c + 32
	b7 = 8637602
	m.StepsLeft = b - 1
	e6 = Fn1018(m, b7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ay, b7, e6)
	a = m.M
	b = m.StepsLeft
	az = c + 4
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn84(m, az, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.G0
	bc = e8 - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	Z = Fn40(m, f, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e9 = Fn612(m, Z, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn612(m, Z, 8582551)
	a = m.M
	b = m.StepsLeft
	G = bc + 4
	m.StepsLeft = b - 1
	Fn85(m, G, 8415160, ay, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, Z, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fb = Fn610(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, G, 8455847, az, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, Z, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fc = Fn610(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fd = Fn612(m, Z, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = bc + 16
	fe = int32(*(*int8)(unsafe.Add(a, uint32(az)+11)))
	if fe < 0 {
		goto bR
	}
bS:
	fg = int32(*(*int8)(unsafe.Add(a, uint32(ay)+11)))
	if fg < 0 {
		goto bT
	}
bU:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	goto e
bE:
	b2 = a7
	goto bI
bG:
	if F != a8 {
		a8 = F
		goto bF
	}
	goto bH
bJ:
	b6 = b4
	goto bK
bR:
	ff = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn1062(m, ff)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	fh = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	Fn1062(m, fh)
	a = m.M
	b = m.StepsLeft
	goto bU
bN:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	fv = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	goto bQ
bj:
	fH = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	Fn1062(m, fH)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
	goto b
bz:
	fT = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	Fn1062(m, fT)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	fV = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = b - 1
	Fn1062(m, fV)
	a = m.M
	b = m.StepsLeft
	goto bC
aW:
	f4 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ce = f4
	goto aX
aY:
	f5 = *(*int32)(unsafe.Add(a, uint32(bh)+792))
	*(*int32)(unsafe.Add(a, uint32(bh)+792)) = f5 - 1
	goto aZ
af:
	f9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.StepsLeft = b - 1
	Fn1062(m, f9)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	gb = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	Fn1062(m, gb)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gd
	gF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = gF
	goto ak
al:
	cj = gg
	goto am
an:
	m.StepsLeft = b - 1
	Fn34(m, i, 1, 2)
	a = m.M
	b = m.StepsLeft
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if ck < 0 {
		goto bV
	}
	cl = ck
bW:
	m.StepsLeft = b - 1
	Fn35(m, i, base.I64_extend_i32_u(cl))
	a = m.M
	b = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	gj = base.B2i32(aG < 0)
	if aG < 0 {
		goto bX
	}
	cm = g
bY:
	gk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG < 0 {
		goto bZ
	}
	cn = aG
b0:
	m.StepsLeft = b - 1
	Fn46(m, i, cm, cn)
	a = m.M
	b = m.StepsLeft
	goto ao
bV:
	cl = gh
	goto bW
bX:
	cm = gi
	goto bY
bZ:
	cn = gk
	goto b0
ap:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, gm)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	if bj == 0 {
		cu = 0
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	cv = 0
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto av
aw:
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, gp)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	gr = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	Fn1062(m, gr)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	gt = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = b - 1
	Fn1062(m, gt)
	a = m.M
	b = m.StepsLeft
	goto aB
}
func Fn355(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, K, br, w, L, bs, N, O, P, Q, bt, bu, bv, R, bw, S int32
	var bx, by, T, bz, bA, U, bB, V, bC, bD, W, x, X, bE, Y, Z int32
	var aa, ab, bF, r, s, ac, ad, ae, n, d, af, e, ag, ah, ai, aj int32
	var ak, al, am, an, ao, i, j, ap, o, p, aq, ar, as, at, y, z int32
	var au, t, bG, f, bH, av, bI, aw, k, A, ax, B, ay, az, aA, aB int32
	var C, u, aC, aD, aE, aF, D, aG, aH, aI, aJ, aK, aL, E, aM, aN int32
	var aO, aP, g, bJ, bK, bL, bM, h, aQ, bN, aR, v, aS, bO, l, q int32
	var aT, aU, bP, bQ, aV, bR, bS, bT, aW, bU, bV, bW, bX, aX, bY, aY int32
	var bZ, b0, aZ, b1, a0, F, a1, b2, a2, a3, a4, a5, b3, G, a6, b4 int32
	var a7, a8, a9, ba, b5, H, bb, b6, bc, bd, be, bf, b7, b8, bg, bh int32
	var bi, bj, I, bk, b9, bl, bm, bn, bo, ca, cb, cc, bp, cd, bq, b int32
	var ce int64
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K == br {
		goto p
	}
q:
	bM = m.G0
	h = bM - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 21525133
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 21525172
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	bN = m.G0
	aR = 16
	v = bN - aR
	m.G0 = v
	aS = h + 20
	ce = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aS
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = ce
	bO = m.G0
	l = bO - aR
	m.G0 = l
	q = v + 4
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU&aQ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+9)))
	m.StepsLeft = c - 1
	Fn535(m, l, 25335264, bT, bU, bV)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return b & 65535
s:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	bp = cc - 1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	bq = -1
	b = cb + bp&255*29 + base.I32_popcnt(cd&int32(int64(bq<<(uint(bp&15)%32))^int64(bq)))
	goto a
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 3 <= uint32(I) {
		goto u
	}
	if I != 1 {
		goto v
	}
	bn = 0
w:
	bo = bn
x:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = bo + ca
	goto a
y:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bh = bg - 7
	bi = bg - 1
	if uint32(bh) <= uint32(bi) {
		goto z
	}
	bj = 0
A:
	b = b8 - bj + bi*31
	goto a
B:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 3 <= uint32(H) {
		goto C
	}
	if H != 1 {
		goto D
	}
	be = 0
E:
	bf = be
F:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = bf + b7
	goto a
G:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 3 <= uint32(G) {
		goto H
	}
	if G != 1 {
		goto I
	}
	a9 = 0
J:
	ba = a9
K:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = ba + b5
	goto a
L:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 3 <= uint32(F) {
		goto M
	}
	if F != 1 {
		goto N
	}
	a4 = 0
O:
	a5 = a4
P:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = a5 + b3
	goto a
Q:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aZ = b0 - 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	a0 = -1
	b = bZ + aZ&255*29 + base.I32_popcnt(b1&int32(int64(a0<<(uint(aZ&15)%32))^int64(a0)))
	goto a
R:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aX = bX - 1
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	aY = -1
	b = bW + aX&255*29 + base.I32_popcnt(bY&int32(int64(aY<<(uint(aX&15)%32))^int64(aY)))
	goto a
p:
	switch K - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto R
	case 9:
		goto Q
	case 10:
		goto L
	case 11:
		goto G
	case 12:
		goto B
	case 13:
		goto y
	case 14:
		goto t
	default:
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 3 <= uint32(w) {
		goto aa
	}
	if w != 1 {
		goto ab
	}
	P = 0
ac:
	Q = P
ad:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = Q + bt
	goto a
Z:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bK == bL {
		goto s
	}
	goto q
Y:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) < 2 {
		g = 0
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = bH + 78
	bI = base.I32_rem_s(av, int32(25))
	if bI != 0 {
		goto ae
	}
	aw = 15
af:
	if aw&av != 0 {
		goto ag
	}
	k = 31
ah:
	if f == 2 {
		g = k
		goto b
	}
	if uint32(f) < 4 {
		goto ai
	}
	if f == 4 {
		goto aj
	}
	if uint32(f) < 6 {
		goto ak
	}
	if f == 6 {
		goto al
	}
	A = k + 155
	if uint32(f) < 8 {
		g = A
		goto b
	}
	ax = 7
	B = f - ax
	ay = B & 3
	if 11 <= uint32(f) {
		goto am
	}
	aI = A
	aJ = ax
an:
	aK = 0
	aL = aI
	E = aJ
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(E&255) < 13 {
		goto ap
	}
	aM = 0
aq:
	aN = aL + aM
	aO = 1
	aP = aK + aO
	if aP&255 != ay {
		aK = aP
		aL = aN
		E = E + aO
		goto ao
	}
	g = aN
b:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = g + bJ
	goto a
X:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(s) < 7 {
		n = r
		goto f
	}
	ac = 255
	ad = r & ac
	ae = 6
	switch (base.B2i32(uint32(ae) < uint32(ad)) - base.B2i32(uint32(ad) < uint32(ae))) & ac {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		n = r
	}
f:
	d = 1
	af = d << (uint(s) % 32)
	if af&10578 != 0 {
		goto at
	}
	if af&5281 != 0 {
		goto au
	}
	e = 0
av:
	switch n&255 - 1 {
	case 0:
		o = 0
		p = e
		goto d
	case 1:
		ap = e
		goto g
	case 2:
		am = 59
		an = e
		goto h
	case 3:
		ag = e
		goto i
	case 4:
		ah = e
		goto j
	case 5:
		i = 148
		j = e
		goto c
	case 6:
		ao = e
		goto k
	case 7:
		ai = e
		goto l
	case 8:
		aj = e
		goto m
	case 9:
		ak = e
		goto n
	case 10:
		al = e
		goto o
	default:
		ar = e
	}
aw:
	as = 325
	at = n & 255
	if uint32(at) <= 3 {
		goto ax
	}
	y = base.I32_extend8_s(ar) + as
ay:
	if uint32(at) < 6 {
		t = y
		goto e
	}
	z = y
az:
	if 6 < uint32(s) {
		goto aA
	}
	au = z
aB:
	t = au
e:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	b = t + bG
	goto a
W:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 3 <= uint32(x) {
		goto aC
	}
	if x != 1 {
		goto aD
	}
	aa = 0
aE:
	ab = aa
aF:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = ab + bF
	goto a
V:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	W = 30
	b = bC + bD*W - W
	goto a
U:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	U = bA - 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	V = -1
	b = bz + U&255*29 + base.I32_popcnt(bB&int32(int64(V<<(uint(U&15)%32))^int64(V)))
	goto a
T:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	T = 30
	b = bx + by*T - T
	goto a
S:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	R = bv - 1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	S = -1
	b = bu + R&255*29 + base.I32_popcnt(bw&int32(int64(S<<(uint(R&15)%32))^int64(S)))
	goto a
aa:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = base.I32_rem_s(L, int32(25))
	if bs != 0 {
		goto aG
	}
	N = 15
aH:
	if N&L != 0 {
		goto aI
	}
	O = 60
aJ:
	Q = int32(uint32(w*979+2094233)>>5) + O
	goto ad
aG:
	N = 3
	goto aH
aI:
	O = 59
	goto aJ
ab:
	P = 31
	goto ac
aC:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = base.I32_rem_s(X, int32(25))
	if bE != 0 {
		goto aK
	}
	Y = 15
aL:
	if Y&X != 0 {
		goto aM
	}
	Z = 60
aN:
	ab = int32(uint32(x*979+2094233)>>5) + Z
	goto aF
aK:
	Y = 3
	goto aL
aM:
	Z = 59
	goto aN
aD:
	aa = 31
	goto aE
d:
	if 3 < uint32(n&255) {
		goto aO
	}
	aq = 0
aP:
	t = o + base.I32_extend8_s(aq)
	goto e
g:
	o = 30
	p = ap
	goto d
c:
	z = i + base.I32_extend8_s(j)
	goto az
k:
	i = 177
	j = ao
	goto c
h:
	o = am
	p = an
	goto d
o:
	i = 295
	j = al
	goto c
n:
	i = 266
	j = ak
	goto c
m:
	i = 236
	j = aj
	goto c
l:
	i = 207
	j = ai
	goto c
j:
	o = 118
	p = ah
	goto d
i:
	o = 89
	p = ag
	goto d
at:
	switch n&255 - 1 {
	case 0:
		o = 0
		p = d
		goto d
	case 1:
		ap = d
		goto g
	case 2:
		am = 60
		an = d
		goto h
	case 3:
		ag = d
		goto i
	case 4:
		ah = d
		goto j
	case 5:
		i = 148
		j = d
		goto c
	case 6:
		ao = d
		goto k
	case 7:
		ai = d
		goto l
	case 8:
		aj = d
		goto m
	case 9:
		ak = d
		goto n
	case 10:
		al = d
		goto o
	default:
		ar = d
		goto aw
	}
ar:
	t = base.I32_extend8_s(base.I32_wrap_i64(int64(base.Ui64(int64(561859014951423))>>(uint(base.I64_extend_i32_u(s-7)&255<<3)%64)))) + 148
	goto e
as:
	n = r - 1
	goto f
au:
	e = 255
	goto av
aO:
	aq = p
	goto aP
ax:
	y = as
	goto ay
aA:
	au = z + 30
	goto aB
ae:
	aw = 3
	goto af
ag:
	k = 30
	goto ah
ai:
	g = k + 31
	goto b
aj:
	g = k + 62
	goto b
ak:
	g = k + 93
	goto b
al:
	g = k + 124
	goto b
am:
	az = 7
	aA = 0
	aB = A
	C = az
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = C & 255
	if uint32(u) < 13 {
		goto aR
	}
	aC = 0
aS:
	if uint32(u) < 12 {
		goto aT
	}
	aD = 0
aU:
	if uint32(u) < 11 {
		goto aV
	}
	aE = 0
aW:
	if uint32(u) < 10 {
		goto aX
	}
	aF = 0
aY:
	D = aB + aC + aD + aE + aF
	aG = 4
	aH = aA + aG
	if aH&255 != B&252 {
		aA = aH
		aB = D
		C = C + aG
		goto aQ
	}
	if ay == 0 {
		g = D
		goto b
	}
	aI = D
	aJ = B&-4 + az
	goto an
aR:
	aC = 30
	goto aS
aT:
	aD = 30
	goto aU
aV:
	aE = 30
	goto aW
aX:
	aF = 30
	goto aY
ap:
	aM = 30
	goto aq
r:
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = int32(uint32(aU) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+9)))
	m.StepsLeft = c - 1
	Fn535(m, l, 25335236, bQ, bR, bS)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = base.I32_rem_s(a1, int32(25))
	if b2 != 0 {
		goto aZ
	}
	a2 = 15
a0:
	if a2&a1 != 0 {
		goto a1
	}
	a3 = 60
a2:
	a5 = int32(uint32(F*979+2094233)>>5) + a3
	goto P
aZ:
	a2 = 3
	goto a0
a1:
	a3 = 59
	goto a2
N:
	a4 = 31
	goto O
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = base.I32_rem_s(a6, int32(25))
	if b4 != 0 {
		goto a3
	}
	a7 = 15
a4:
	if a7&a6 != 0 {
		goto a5
	}
	a8 = 60
a6:
	ba = int32(uint32(G*979+2094233)>>5) + a8
	goto K
a3:
	a7 = 3
	goto a4
a5:
	a8 = 59
	goto a6
I:
	a9 = 31
	goto J
C:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = base.I32_rem_s(bb, int32(25))
	if b6 != 0 {
		goto a7
	}
	bc = 15
a8:
	if bc&bb != 0 {
		goto a9
	}
	bd = 60
ba:
	bf = int32(uint32(H*979+2094233)>>5) + bd
	goto F
a7:
	bc = 3
	goto a8
a9:
	bd = 59
	goto ba
D:
	be = 31
	goto E
z:
	bj = bh
	goto A
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = base.I32_rem_s(bk, int32(25))
	if b9 != 0 {
		goto bb
	}
	bl = 15
bc:
	if bl&bk != 0 {
		goto bd
	}
	bm = 60
be:
	bo = int32(uint32(I*979+2094233)>>5) + bm
	goto x
bb:
	bl = 3
	goto bc
bd:
	bm = 59
	goto be
v:
	bn = 31
	goto w
}
func Fn366(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jp, e, aw, H, jq, dh, di, dj, dk, dl, dm, dn, do, jr, dp, ax int32
	var ay, az, I, aA, aB, dq, dr, ds, aC, aD, js, J, dt, du, aE, dv int32
	var dw, dx, aF, aG, aH, jt, ju, jv, jw, b, jx, K, jy, dy, jz, aI int32
	var dz, jA, jB, dA, dB, dC, dD, dE, dF, dG, dH, jC, dI, aJ, aK, aL int32
	var L, aM, aN, dJ, dK, dL, aO, aP, jD, N, dM, dN, aQ, dO, dP, dQ int32
	var aR, aS, aT, jE, jF, dR, O, aU, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, jG, d2, aV, aW, aX, P, aY, aZ, d3, d4, d5, a0, a1, jH int32
	var Q, d6, d7, a2, d8, d9, ea, a3, a4, a5, jI, jJ, R, jK, eb, jL int32
	var a6, ec, jM, jN, ed, ee, ef, eg, eh, ei, ej, ek, jO, el, a7, a8 int32
	var a9, S, ba, bb, em, en, eo, bc, bd, jP, T, ep, eq, be, er, es int32
	var et, bf, bg, bh, jQ, jR, eu, U, bi, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, jS, eF, bj, bk, bl, V, bm, bn, eG, eH, eI, bo, bp int32
	var jT, W, eJ, eK, bq, eL, eM, eN, br, bs, bt, jU, jV, eO, X, Y int32
	var u, Z, eP, eQ, eR, q, f, eS, g, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, l, n, e2, r, s, e3, e4, e5, e6, bu, bv, e7, aa, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, jW, fg, bw, bx, by, ab, bz, bA, fh int32
	var fi, fj, bB, bC, jX, ac, fk, fl, bD, fm, fn, fo, bE, bF, bG, jY int32
	var jZ, fp, ad, bH, fq, fr, ae, fs, i, ft, o, bI, fu, bJ, fv, fw int32
	var bK, fx, fy, af, fz, fA, fB, fC, bL, fD, fE, fF, fG, fH, fI, bM int32
	var fJ, fK, fL, fM, j, fN, v, j0, ag, j1, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, j2, fY, bN, bO, bP, ah, bQ, bR, fZ, f0, f1, bS int32
	var bT, j3, ai, f2, f3, bU, f4, f5, f6, bV, bW, bX, j4, j5, j6, j7 int32
	var k, f7, j8, f8, aj, f9, j9, p, t, ga, gb, ka, kb, gc, kc, kd int32
	var ke, gd, kf, kg, ak, bY, kh, ge, gf, ki, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, kj, gq, bZ, b0, b1, al, b2, b3, gr, gs, gt, b4, b5 int32
	var kk, am, gu, gv, b6, gw, gx, gy, b7, b8, b9, kl, km, an, ca, kn int32
	var gz, gA, ko, gB, gC, gD, gE, gF, gG, gH, gI, gJ, kp, gK, cb, cc int32
	var cd, ao, ce, cf, gL, gM, gN, cg, ch, kq, ap, gO, gP, ci, gQ, gR int32
	var gS, cj, ck, cl, kr, ks, aq, h, gT, kt, cm, gU, ku, cn, gV, kv int32
	var co, gW, kw, cp, gX, gY, kx, cq, gZ, ky, cr, g0, kz, g1, kA, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, kB, ha, cs, ct, cu, ar, cv, cw, hb int32
	var hc, hd, cx, cy, kC, as, he, hf, cz, hg, hh, hi, cA, cB, cC, kD int32
	var kE, at, cD, kF, hj, hk, kG, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var kH, hu, cE, cF, cG, au, cH, cI, hv, hw, hx, cJ, cK, kI, av, hy int32
	var hz, cL, hA, hB, hC, cM, cN, cO, kJ, kK, cP int32
	var hD, hE, cQ, hF, hG, hH, hI, w, cR, kL, kM, hJ, kN, kO, kP, hK int64
	var cS, kQ, hL, kR, hM, hN, cT, hO, hP, hQ, hR, x, cU, kS, kT, hS int64
	var kU, kV, kW, kX, kY, hT, hU, cV, hV, hW, hX, hY, y, cW, kZ, k0 int64
	var hZ, k1, k2, k3, h0, cX, k4, h1, k5, h2, h3, cY, h4, h5, h6, h7 int64
	var z, cZ, k6, k7, h8, k8, k9, la, lb, lc, h9, ia, c0, ib, ic, id int64
	var ie, A, c1, ld, le, ig, lf, lg, lh, li, lj, lk, ih, ii, ij, ik int64
	var il, c2, im, in, io, ip, iq, c3, ir, is, it, iu, B, c4, ll, lm int64
	var iv, ln, lo, lp, iw, c5, lq, lr, ix, iy, c6, iz, iA, iB, iC, C int64
	var c7, ls, lt, iD, lu, lv, lw, lx, ly, iE, lz, iF, iG, iH, iI, c8 int64
	var iJ, iK, iL, iM, D, c9, lA, lB, iN, lC, lD, lE, lF, iO, lG, iP int64
	var iQ, iR, iS, da, iT, iU, iV, iW, E, db, lH, lI, iX, lJ, lK, lL int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, dc, ja, jb, jc int64
	var jd, F, dd, lM, lN, je, lO, lP, lQ, lR, lS, jf, lT, jg, jh, ji int64
	var jj, de, jk, jl, jm, jn, G, df, lU, lV, jo, lW, lX, lY, d, lZ int64
	var dg int64
	_ = j1
	jp = m.G0
	e = jp - 16
	m.G0 = e
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if int32(1)<<(uint(H)%32)&18398 != 0 {
		goto X
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(aw+9))))
	jw = m.G0
	b = jw - 16
	m.G0 = b
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if jx == H {
		goto Y
	}
Z:
	j7 = m.G0
	k = j7 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 21525133
	f7 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(f7)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 21525284
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	j8 = m.G0
	f8 = 16
	aj = j8 - f8
	m.G0 = aj
	f9 = k + 20
	lx = *(*int64)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = f9
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = lx
	j9 = m.G0
	p = j9 - f8
	m.G0 = p
	t = aj + 4
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb&f7 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	ke = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+8)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+9)))
	m.StepsLeft = c - 1
	Fn535(m, p, 25335264, ke, kf, kg)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = c - 1
	cP = Fn1061(m, 8)
	a = m.M
	c = m.StepsLeft
	if cP == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(cP))) = dg
	m.G0 = e + 16
	m.StepsLeft = c
	return cP
X:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aw+9))))
	m.StepsLeft = c - 1
	hD = Fn341(m, H, jq, l0)
	a = m.M
	c = m.StepsLeft
	hE = hD - 1
	cQ = 146097
	hF = base.I64_div_s(hE, cQ)
	hG = hE - hF*cQ
	hH = hG >> 63
	hI = hH&cQ + hG
	dh = base.I32_wrap_i64(hI)
	di = 36524
	dj = base.I32_div_u_s(dh, di)
	dk = dh - dj*di
	dl = 65535
	dm = 1461
	dn = base.I32_div_u_s(dk&dl, dm)
	do = (dk - dn*dm) & dl
	jr = base.I32_div_u_s(do, int32(365))
	w = (hH+hF)*400 + base.I64_extend_i32_u(dj*100) + base.I64_extend_i32_u(dn<<2) + base.I64_extend_i32_u(jr) + base.I64_extend_i32_u(base.B2i32(uint32(do) < 1460)&base.B2i32(uint64(hI) < 146096))
	if w < -2147483648 {
		goto ac
	}
	ax = 1
	if 2147483647 < w {
		aF = ax
		aG = ax
		aH = ax
		goto g
	}
	cR = w + 2147483999
	kL = base.I64_div_u_s(cR, int64(100))
	kM = base.I64_div_u_s(cR, int64(400))
	ay = base.I32_wrap_i64(hD + w*-365 + kL - (kM + int64(uint64(cR)>>2)) - 49357)
	az = ay & 65535
	I = base.I32_wrap_i64(w)
	aA = I & 3
	aB = I & 15
	dq = base.I32_rem_s(I, int32(25))
	if dq != 0 {
		goto ad
	}
	dr = aB
ae:
	if dr != 0 {
		goto af
	}
	ds = 60
ag:
	if uint32(ds) <= uint32(az) {
		goto ah
	}
	js = base.I32_div_u_s((ay*12+361)&65533, int32(367))
	J = js
h:
	if J&255 != 1 {
		goto ai
	}
	dt = 0
aj:
	dw = J
	dx = dt
ak:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	aF = 9
	aG = ay - dx
	aH = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(e+aF))) = uint8(aG)
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if jt == 1 {
		goto al
	}
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	kO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	kP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	dg = kN | kO<<32 | kP<<40
	goto e
ac:
	dp = 1
	aF = dp
	aG = 0
	aH = dp
	goto g
i:
	if du != 0 {
		goto am
	}
	dv = 60
an:
	dw = aE
	dx = int32(uint32(aE&255*979+2094233)>>5) + dv
	goto ak
ad:
	dr = aA
	goto ae
af:
	ds = 59
	goto ag
ah:
	if dq == 0 {
		goto ao
	}
	aD = base.I32_div_u_s((az+base.B2i32(aA != 0))*12+373, int32(367))
	if 2 < uint32(aD&255) {
		du = aA
		aE = aD
		goto i
	}
	J = aD
	goto h
ao:
	aC = base.I32_div_u_s((az+base.B2i32(aB != 0))*12+373, int32(367))
	if uint32(aC&255) < 3 {
		J = aC
		goto h
	}
	du = aB
	aE = aC
	goto i
ai:
	dt = 31
	goto aj
am:
	dv = 59
	goto an
al:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ju != 0 {
		goto ap
	}
	hJ = 1105954078720
aq:
	dg = hJ
	goto e
ap:
	hJ = 34138547552255
	goto aq
a:
	*(*int64)(unsafe.Add(a, uint32(e))) = d
	m.G0 = b + 16
	lZ = *(*int64)(unsafe.Add(a, uint32(e)))
	dg = lZ
	goto e
ar:
	at = b + 4
	lS = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	jf = 10631
	lT = base.I64_div_s(lS*jf-jf, int64(30))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	jg = base.I64_extend_i32_u(int32(uint32(cD) >> 13))
	if cD&4096 != 0 {
		goto as
	}
	jh = jg
at:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	hj = 1
	hk = -1
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	hl = kG - hj
	ji = lT + jh + base.I64_extend_i32_u(kF-hj)&255 + base.I64_extend_i32_u(base.I32_popcnt(cD&int32(int64(hk<<(uint(hl&15)%32))^int64(hk)))+hl&255*29) + 227015
	jj = ji - 1
	de = 146097
	jk = base.I64_div_s(jj, de)
	jl = jj - jk*de
	jm = jl >> 63
	jn = jm&de + jl
	hm = base.I32_wrap_i64(jn)
	hn = 36524
	ho = base.I32_div_u_s(hm, hn)
	hp = hm - ho*hn
	hq = 65535
	hr = 1461
	hs = base.I32_div_u_s(hp&hq, hr)
	ht = (hp - hs*hr) & hq
	kH = base.I32_div_u_s(ht, int32(365))
	G = (jm+jk)*400 + base.I64_extend_i32_u(ho*100) + base.I64_extend_i32_u(hs<<2) + base.I64_extend_i32_u(kH) + base.I64_extend_i32_u(base.B2i32(uint32(ht) < 1460)&base.B2i32(uint64(jn) < 146096))
	if G < -2147483648 {
		goto au
	}
	cE = 1
	if 2147483647 < G {
		cM = cE
		cN = cE
		cO = cE
		goto j
	}
	df = G + 2147483999
	lU = base.I64_div_u_s(df, int64(100))
	lV = base.I64_div_u_s(df, int64(400))
	cF = base.I32_wrap_i64(ji + G*-365 + lU - (lV + int64(uint64(df)>>2)) - 49357)
	cG = cF & 65535
	au = base.I32_wrap_i64(G)
	cH = au & 3
	cI = au & 15
	hv = base.I32_rem_s(au, int32(25))
	if hv != 0 {
		goto av
	}
	hw = cI
aw:
	if hw != 0 {
		goto ax
	}
	hx = 60
ay:
	if uint32(hx) <= uint32(cG) {
		goto az
	}
	kI = base.I32_div_u_s((cF*12+361)&65533, int32(367))
	av = kI
k:
	if av&255 != 1 {
		goto aA
	}
	hy = 0
aB:
	hB = av
	hC = hy
aC:
	*(*uint8)(unsafe.Add(a, uint32(at)+8)) = uint8(hB)
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = au
	cM = 9
	cN = cF - hC
	cO = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(at+cM))) = uint8(cN)
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kJ == 1 {
		goto aD
	}
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lX = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lY = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = lW | lX<<32 | lY<<40
	goto a
aE:
	lR = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	d = lR
	goto a
aF:
	aq = b + 4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	iY = base.I64_extend_i32_s(h)
	iZ = iY<<3 + 21
	i0 = 33
	i1 = base.I64_div_s(iZ, i0)
	i2 = iY*365 + i1 + (iZ-i1*i0)>>63 + 226530
	if 1502 < h {
		goto aG
	}
	i3 = i2
aH:
	i4 = 255
	i5 = base.I64_extend_i32_u(gT) & i4
	i6 = 31
	if uint32(gT&255) < 8 {
		goto aI
	}
	i7 = i5*30 - 24
aJ:
	i8 = i3 + (base.I64_extend_i32_u(kt)&i4 + i7) - 1
	i9 = i8 - 1
	dc = 146097
	ja = base.I64_div_s(i9, dc)
	jb = i9 - ja*dc
	jc = jb >> 63
	jd = jc&dc + jb
	g2 = base.I32_wrap_i64(jd)
	g3 = 36524
	g4 = base.I32_div_u_s(g2, g3)
	g5 = g2 - g4*g3
	g6 = 65535
	g7 = 1461
	g8 = base.I32_div_u_s(g5&g6, g7)
	g9 = (g5 - g8*g7) & g6
	kB = base.I32_div_u_s(g9, int32(365))
	F = (jc+ja)*400 + base.I64_extend_i32_u(g4*100) + base.I64_extend_i32_u(g8<<2) + base.I64_extend_i32_u(kB) + base.I64_extend_i32_u(base.B2i32(uint32(g9) < 1460)&base.B2i32(uint64(jd) < 146096))
	if F < -2147483648 {
		goto aK
	}
	cs = 1
	if 2147483647 < F {
		cA = cs
		cB = cs
		cC = cs
		goto l
	}
	dd = F + 2147483999
	lM = base.I64_div_u_s(dd, int64(100))
	lN = base.I64_div_u_s(dd, int64(400))
	ct = base.I32_wrap_i64(i8 + F*-365 + lM - (lN + int64(uint64(dd)>>2)) - 49357)
	cu = ct & 65535
	ar = base.I32_wrap_i64(F)
	cv = ar & 3
	cw = ar & 15
	hb = base.I32_rem_s(ar, int32(25))
	if hb != 0 {
		goto aL
	}
	hc = cw
aM:
	if hc != 0 {
		goto aN
	}
	hd = 60
aO:
	if uint32(hd) <= uint32(cu) {
		goto aP
	}
	kC = base.I32_div_u_s((ct*12+361)&65533, int32(367))
	as = kC
m:
	if as&255 != 1 {
		goto aQ
	}
	he = 0
aR:
	hh = as
	hi = he
aS:
	*(*uint8)(unsafe.Add(a, uint32(aq)+8)) = uint8(hh)
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ar
	cA = 9
	cB = ct - hi
	cC = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(aq+cA))) = uint8(cB)
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kD == 1 {
		goto aT
	}
	lO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lP = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = lO | lP<<32 | lQ<<40
	goto a
aU:
	an = b + 4
	lF = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	iO = 10631
	lG = base.I64_div_s(lF*iO-iO, int64(30))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	iP = base.I64_extend_i32_u(int32(uint32(ca) >> 13))
	if ca&4096 != 0 {
		goto aV
	}
	iQ = iP
aW:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	gz = 1
	gA = -1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	gB = ko - gz
	iR = lG + iQ + base.I64_extend_i32_u(kn-gz)&255 + base.I64_extend_i32_u(base.I32_popcnt(ca&int32(int64(gA<<(uint(gB&15)%32))^int64(gA)))+gB&255*29) + 227015
	iS = iR - 1
	da = 146097
	iT = base.I64_div_s(iS, da)
	iU = iS - iT*da
	iV = iU >> 63
	iW = iV&da + iU
	gC = base.I32_wrap_i64(iW)
	gD = 36524
	gE = base.I32_div_u_s(gC, gD)
	gF = gC - gE*gD
	gG = 65535
	gH = 1461
	gI = base.I32_div_u_s(gF&gG, gH)
	gJ = (gF - gI*gH) & gG
	kp = base.I32_div_u_s(gJ, int32(365))
	E = (iV+iT)*400 + base.I64_extend_i32_u(gE*100) + base.I64_extend_i32_u(gI<<2) + base.I64_extend_i32_u(kp) + base.I64_extend_i32_u(base.B2i32(uint32(gJ) < 1460)&base.B2i32(uint64(iW) < 146096))
	if E < -2147483648 {
		goto aX
	}
	cb = 1
	if 2147483647 < E {
		cj = cb
		ck = cb
		cl = cb
		goto n
	}
	db = E + 2147483999
	lH = base.I64_div_u_s(db, int64(100))
	lI = base.I64_div_u_s(db, int64(400))
	cc = base.I32_wrap_i64(iR + E*-365 + lH - (lI + int64(uint64(db)>>2)) - 49357)
	cd = cc & 65535
	ao = base.I32_wrap_i64(E)
	ce = ao & 3
	cf = ao & 15
	gL = base.I32_rem_s(ao, int32(25))
	if gL != 0 {
		goto aY
	}
	gM = cf
aZ:
	if gM != 0 {
		goto a0
	}
	gN = 60
a1:
	if uint32(gN) <= uint32(cd) {
		goto a2
	}
	kq = base.I32_div_u_s((cc*12+361)&65533, int32(367))
	ap = kq
o:
	if ap&255 != 1 {
		goto a3
	}
	gO = 0
a4:
	gR = ap
	gS = gO
a5:
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ao
	cj = 9
	ck = cc - gS
	cl = 0
n:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(an+cj))) = uint8(ck)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kr == 1 {
		goto a6
	}
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lK = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = lJ | lK<<32 | lL<<40
	goto a
a7:
	ak = b + 4
	ly = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	iE = 10631
	lz = base.I64_div_s(ly*iE-iE, int64(30))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	iF = base.I64_extend_i32_u(int32(uint32(bY) >> 13))
	if bY&4096 != 0 {
		goto a8
	}
	iG = iF
a9:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	ge = 1
	gf = -1
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	gg = ki - ge
	iH = lz + iG + base.I64_extend_i32_u(kh-ge)&255 + base.I64_extend_i32_u(base.I32_popcnt(bY&int32(int64(gf<<(uint(gg&15)%32))^int64(gf)))+gg&255*29) + 227015
	iI = iH - 1
	c8 = 146097
	iJ = base.I64_div_s(iI, c8)
	iK = iI - iJ*c8
	iL = iK >> 63
	iM = iL&c8 + iK
	gh = base.I32_wrap_i64(iM)
	gi = 36524
	gj = base.I32_div_u_s(gh, gi)
	gk = gh - gj*gi
	gl = 65535
	gm = 1461
	gn = base.I32_div_u_s(gk&gl, gm)
	gp = (gk - gn*gm) & gl
	kj = base.I32_div_u_s(gp, int32(365))
	D = (iL+iJ)*400 + base.I64_extend_i32_u(gj*100) + base.I64_extend_i32_u(gn<<2) + base.I64_extend_i32_u(kj) + base.I64_extend_i32_u(base.B2i32(uint32(gp) < 1460)&base.B2i32(uint64(iM) < 146096))
	if D < -2147483648 {
		goto ba
	}
	bZ = 1
	if 2147483647 < D {
		b7 = bZ
		b8 = bZ
		b9 = bZ
		goto p
	}
	c9 = D + 2147483999
	lA = base.I64_div_u_s(c9, int64(100))
	lB = base.I64_div_u_s(c9, int64(400))
	b0 = base.I32_wrap_i64(iH + D*-365 + lA - (lB + int64(uint64(c9)>>2)) - 49357)
	b1 = b0 & 65535
	al = base.I32_wrap_i64(D)
	b2 = al & 3
	b3 = al & 15
	gr = base.I32_rem_s(al, int32(25))
	if gr != 0 {
		goto bb
	}
	gs = b3
bc:
	if gs != 0 {
		goto bd
	}
	gt = 60
be:
	if uint32(gt) <= uint32(b1) {
		goto bf
	}
	kk = base.I32_div_u_s((b0*12+361)&65533, int32(367))
	am = kk
q:
	if am&255 != 1 {
		goto bg
	}
	gu = 0
bh:
	gx = am
	gy = gu
bi:
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(gx)
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = al
	b7 = 9
	b8 = b0 - gy
	b9 = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(ak+b7))) = uint8(b8)
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kl == 1 {
		goto bj
	}
	lC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lD = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = lC | lD<<32 | lE<<40
	goto a
Y:
	switch H - 1 {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	default:
		goto aE
	case 5:
		goto bo
	case 6:
		goto bp
	case 7:
	case 8:
		goto a7
	case 9:
		goto aU
	case 13:
		goto aF
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j6 == jv {
		goto ar
	}
	goto Z
bp:
	fp = 4
	ad = b + fp
	bH = l0 + fp
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	ae = fr + 78
	fs = base.I32_rem_s(ae, int32(25))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if uint32(i) < 2 {
		j = fq
		goto b
	}
	if fs != 0 {
		goto bq
	}
	ft = 15
br:
	if ft&ae != 0 {
		goto bs
	}
	o = 31
bt:
	if i == 2 {
		j = o
		goto b
	}
	if uint32(i) < 4 {
		goto bu
	}
	if i == 4 {
		goto bv
	}
	if uint32(i) < 6 {
		goto bw
	}
	if i == 6 {
		goto bx
	}
	bI = o + 155
	if uint32(i) < 8 {
		j = bI
		goto b
	}
	fu = 7
	bJ = i - fu
	fv = bJ & 3
	if 11 <= uint32(i) {
		goto by
	}
	fF = bI
	fG = fu
bz:
	fH = 0
	fI = fF
	bM = fG
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bM&255) < 13 {
		goto bB
	}
	fJ = 0
bC:
	fK = fI + fJ
	fL = 1
	fM = fH + fL
	if fM&255 != fv {
		fH = fM
		fI = fK
		bM = bM + fL
		goto bA
	}
	j = fK
b:
	if fs != 0 {
		goto bD
	}
	fN = 15
bE:
	if fN&ae != 0 {
		goto bF
	}
	v = 366
bG:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+5)))
	ag = j + j0 + 80
	j1 = base.B2i32(uint32(v) < uint32(ag&65535))
	if uint32(v) < uint32(ag&65535) {
		goto bH
	}
	fO = ae
bI:
	iw = base.I64_extend_i32_s(fO)
	if uint32(v) < uint32(ag&65535) {
		goto bJ
	}
	fP = 0
bK:
	c5 = iw + 2147483999
	lq = base.I64_div_u_s(c5, int64(100))
	lr = base.I64_div_u_s(c5, int64(400))
	ix = iw*365 + base.I64_extend_i32_u(ag-fP)&65535 - lq + int64(uint64(c5)>>2) + lr - 520765235
	iy = ix - 1
	c6 = 146097
	iz = base.I64_div_s(iy, c6)
	iA = iy - iz*c6
	iB = iA >> 63
	iC = iB&c6 + iA
	fQ = base.I32_wrap_i64(iC)
	fR = 36524
	fS = base.I32_div_u_s(fQ, fR)
	fT = fQ - fS*fR
	fU = 65535
	fV = 1461
	fW = base.I32_div_u_s(fT&fU, fV)
	fX = (fT - fW*fV) & fU
	j2 = base.I32_div_u_s(fX, int32(365))
	C = (iB+iz)*400 + base.I64_extend_i32_u(fS*100) + base.I64_extend_i32_u(fW<<2) + base.I64_extend_i32_u(j2) + base.I64_extend_i32_u(base.B2i32(uint32(fX) < 1460)&base.B2i32(uint64(iC) < 146096))
	if C < -2147483648 {
		goto bL
	}
	bN = 1
	if 2147483647 < C {
		bV = bN
		bW = bN
		bX = bN
		goto r
	}
	c7 = C + 2147483999
	ls = base.I64_div_u_s(c7, int64(100))
	lt = base.I64_div_u_s(c7, int64(400))
	bO = base.I32_wrap_i64(ix + C*-365 + ls - (lt + int64(uint64(c7)>>2)) - 49357)
	bP = bO & 65535
	ah = base.I32_wrap_i64(C)
	bQ = ah & 3
	bR = ah & 15
	fZ = base.I32_rem_s(ah, int32(25))
	if fZ != 0 {
		goto bM
	}
	f0 = bR
bN:
	if f0 != 0 {
		goto bO
	}
	f1 = 60
bP:
	if uint32(f1) <= uint32(bP) {
		goto bQ
	}
	j3 = base.I32_div_u_s((bO*12+361)&65533, int32(367))
	ai = j3
s:
	if ai&255 != 1 {
		goto bR
	}
	f2 = 0
bS:
	f5 = ai
	f6 = f2
bT:
	*(*uint8)(unsafe.Add(a, uint32(ad)+8)) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ah
	bV = 9
	bW = bO - f6
	bX = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(ad+bV))) = uint8(bW)
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j4 == 1 {
		goto bU
	}
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = lu | lv<<32 | lw<<40
	goto a
bo:
	eO = 4
	X = b + eO
	Y = l0 + eO
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	li = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[2])))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	lj = int64(*(*int32)(unsafe.Add(a, uint32(Y))))
	if uint32(u) <= 6 {
		q = Z
		goto t
	}
	eP = 255
	eQ = Z & eP
	eR = 6
	switch (base.B2i32(uint32(eR) < uint32(eQ)) - base.B2i32(uint32(eQ) < uint32(eR))) & eP {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
		q = Z
	}
t:
	f = 1
	eS = f << (uint(u) % 32)
	if eS&10578 != 0 {
		goto bX
	}
	if eS&5281 != 0 {
		goto bY
	}
	g = 0
bZ:
	switch q&255 - 1 {
	case 0:
		r = 0
		s = g
		goto d
	case 1:
		e2 = g
		goto u
	case 2:
		eZ = g
		e0 = 59
		goto v
	case 3:
		eT = g
		goto w
	case 4:
		eU = g
		goto x
	case 5:
		l = 148
		n = g
		goto c
	case 6:
		e1 = g
		goto y
	case 7:
		eV = g
		goto z
	case 8:
		eW = g
		goto A
	case 9:
		eX = g
		goto B
	case 10:
		eY = g
		goto C
	default:
		e4 = g
	}
b0:
	e5 = 325
	e6 = q & 255
	if uint32(e6) <= 3 {
		goto b1
	}
	bu = base.I32_extend8_s(e4) + e5
b2:
	if uint32(e6) < 6 {
		aa = bu
		goto f
	}
	bv = bu
b3:
	if 6 < uint32(u) {
		goto b4
	}
	e7 = bv
b5:
	aa = e7
f:
	lk = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+9)))
	ih = lj*235 - 234
	ii = 19
	ij = base.I64_div_s(ih, ii)
	ik = 63
	il = ((ih-ij*ii)>>(uint(ik)%64)+ij)*765433 + 31524
	c2 = 181440
	im = base.I64_div_s(il, c2)
	in = il - im*c2
	io = in >> (uint(ik) % 64)
	ip = lk + (li + (io+im+base.I64_extend_i32_u(base.B2i32(174959 < io&c2+in)))*7 + base.I64_extend_i32_u(aa)&65535) - 1373430
	iq = ip - 1
	c3 = 146097
	ir = base.I64_div_s(iq, c3)
	is = iq - ir*c3
	it = is >> 63
	iu = it&c3 + is
	e8 = base.I32_wrap_i64(iu)
	e9 = 36524
	fa = base.I32_div_u_s(e8, e9)
	fb = e8 - fa*e9
	fc = 65535
	fd = 1461
	fe = base.I32_div_u_s(fb&fc, fd)
	ff = (fb - fe*fd) & fc
	jW = base.I32_div_u_s(ff, int32(365))
	B = (it+ir)*400 + base.I64_extend_i32_u(fa*100) + base.I64_extend_i32_u(fe<<2) + base.I64_extend_i32_u(jW) + base.I64_extend_i32_u(base.B2i32(uint32(ff) < 1460)&base.B2i32(uint64(iu) < 146096))
	if B < -2147483648 {
		goto b6
	}
	bw = 1
	if 2147483647 < B {
		bE = bw
		bF = bw
		bG = bw
		goto D
	}
	c4 = B + 2147483999
	ll = base.I64_div_u_s(c4, int64(100))
	lm = base.I64_div_u_s(c4, int64(400))
	bx = base.I32_wrap_i64(ip + B*-365 + ll - (lm + int64(uint64(c4)>>2)) - 49357)
	by = bx & 65535
	ab = base.I32_wrap_i64(B)
	bz = ab & 3
	bA = ab & 15
	fh = base.I32_rem_s(ab, int32(25))
	if fh != 0 {
		goto b7
	}
	fi = bA
b8:
	if fi != 0 {
		goto b9
	}
	fj = 60
ca:
	if uint32(fj) <= uint32(by) {
		goto cb
	}
	jX = base.I32_div_u_s((bx*12+361)&65533, int32(367))
	ac = jX
E:
	if ac&255 != 1 {
		goto cc
	}
	fk = 0
cd:
	fn = ac
	fo = fk
ce:
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ab
	bE = 9
	bF = bx - fo
	bG = 0
D:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(X+bE))) = uint8(bF)
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jY == 1 {
		goto cf
	}
	ln = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = ln | lo<<32 | lp<<40
	goto a
bn:
	eu = 4
	U = b + eu
	lb = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lc = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ev = base.I32_div_s(bi, eu)
	ew = 2
	h9 = lb + (base.I64_extend_i32_s(bi)*365 + lc*30) + base.I64_extend_i32_s((bi-ev<<(uint(ew)%32))>>31+ev) + 103209
	ia = h9 - 1
	c0 = 146097
	ib = base.I64_div_s(ia, c0)
	ic = ia - ib*c0
	id = ic >> 63
	ie = id&c0 + ic
	ex = base.I32_wrap_i64(ie)
	ey = 36524
	ez = base.I32_div_u_s(ex, ey)
	eA = ex - ez*ey
	eB = 65535
	eC = 1461
	eD = base.I32_div_u_s(eA&eB, eC)
	eE = (eA - eD*eC) & eB
	jS = base.I32_div_u_s(eE, int32(365))
	A = (id+ib)*400 + base.I64_extend_i32_u(ez*100) + base.I64_extend_i32_u(eD<<(uint(ew)%32)) + base.I64_extend_i32_u(jS) + base.I64_extend_i32_u(base.B2i32(uint32(eE) < 1460)&base.B2i32(uint64(ie) < 146096))
	if A < -2147483648 {
		goto cg
	}
	bj = 1
	if 2147483647 < A {
		br = bj
		bs = bj
		bt = bj
		goto F
	}
	c1 = A + 2147483999
	ld = base.I64_div_u_s(c1, int64(100))
	le = base.I64_div_u_s(c1, int64(400))
	bk = base.I32_wrap_i64(h9 + A*-365 + ld - (le + int64(uint64(c1)>>2)) - 49357)
	bl = bk & 65535
	V = base.I32_wrap_i64(A)
	bm = V & 3
	bn = V & 15
	eG = base.I32_rem_s(V, int32(25))
	if eG != 0 {
		goto ch
	}
	eH = bn
ci:
	if eH != 0 {
		goto cj
	}
	eI = 60
ck:
	if uint32(eI) <= uint32(bl) {
		goto cl
	}
	jT = base.I32_div_u_s((bk*12+361)&65533, int32(367))
	W = jT
G:
	if W&255 != 1 {
		goto cm
	}
	eJ = 0
cn:
	eM = W
	eN = eJ
co:
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	br = 9
	bs = bk - eN
	bt = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(U+br))) = uint8(bs)
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jU == 1 {
		goto cp
	}
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = lf | lg<<32 | lh<<40
	goto a
bm:
	R = b + 4
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	eb = -1
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	a6 = 1
	ec = jL - a6
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	h0 = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	cX = h0 + 2147483999
	k4 = base.I64_div_u_s(cX, int64(100))
	h1 = 400
	k5 = base.I64_div_u_s(cX, h1)
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	h2 = base.I64_extend_i32_u(base.I32_popcnt(jK&int32(int64(eb<<(uint(ec&15)%32))^int64(eb)))+ec&255*29) + (base.I64_extend_i32_u(int32(uint32(jM)>>(uint(a6)%32))) + (h0*365 - k4 + int64(uint64(cX)>>2) + k5) + base.I64_extend_i32_u(jN-a6)&255) - 520765216
	h3 = h2 - 1
	cY = 146097
	h4 = base.I64_div_s(h3, cY)
	h5 = h3 - h4*cY
	h6 = h5 >> 63
	h7 = h6&cY + h5
	ed = base.I32_wrap_i64(h7)
	ee = 36524
	ef = base.I32_div_u_s(ed, ee)
	eg = ed - ef*ee
	eh = 65535
	ei = 1461
	ej = base.I32_div_u_s(eg&eh, ei)
	ek = (eg - ej*ei) & eh
	jO = base.I32_div_u_s(ek, int32(365))
	z = (h6+h4)*h1 + base.I64_extend_i32_u(ef*100) + base.I64_extend_i32_u(ej<<2) + base.I64_extend_i32_u(jO) + base.I64_extend_i32_u(base.B2i32(uint32(ek) < 1460)&base.B2i32(uint64(h7) < 146096))
	if z < -2147483648 {
		goto cq
	}
	a7 = 1
	if 2147483647 < z {
		bf = a7
		bg = a7
		bh = a7
		goto H
	}
	cZ = z + 2147483999
	k6 = base.I64_div_u_s(cZ, int64(100))
	k7 = base.I64_div_u_s(cZ, int64(400))
	a8 = base.I32_wrap_i64(h2 + z*-365 + k6 - (k7 + int64(uint64(cZ)>>2)) - 49357)
	a9 = a8 & 65535
	S = base.I32_wrap_i64(z)
	ba = S & 3
	bb = S & 15
	em = base.I32_rem_s(S, int32(25))
	if em != 0 {
		goto cr
	}
	en = bb
cs:
	if en != 0 {
		goto ct
	}
	eo = 60
cu:
	if uint32(eo) <= uint32(a9) {
		goto cv
	}
	jP = base.I32_div_u_s((a8*12+361)&65533, int32(367))
	T = jP
I:
	if T&255 != 1 {
		goto cw
	}
	ep = 0
cx:
	es = T
	et = ep
cy:
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = S
	bf = 9
	bg = a8 - et
	bh = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(R+bf))) = uint8(bg)
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jQ == 1 {
		goto cz
	}
	k8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	k9 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	la = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = k8 | k9<<32 | la<<40
	goto a
bl:
	dR = 4
	O = b + dR
	kX = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kY = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	dS = base.I32_div_s(aU, dR)
	dT = 2
	hT = kX + (base.I64_extend_i32_s(aU)*365 + kY*30) + base.I64_extend_i32_s((aU-dS<<(uint(dT)%32))>>31+dS) + 103209
	hU = hT - 1
	cV = 146097
	hV = base.I64_div_s(hU, cV)
	hW = hU - hV*cV
	hX = hW >> 63
	hY = hX&cV + hW
	dU = base.I32_wrap_i64(hY)
	dV = 36524
	dW = base.I32_div_u_s(dU, dV)
	dX = dU - dW*dV
	dY = 65535
	dZ = 1461
	d0 = base.I32_div_u_s(dX&dY, dZ)
	d1 = (dX - d0*dZ) & dY
	jG = base.I32_div_u_s(d1, int32(365))
	y = (hX+hV)*400 + base.I64_extend_i32_u(dW*100) + base.I64_extend_i32_u(d0<<(uint(dT)%32)) + base.I64_extend_i32_u(jG) + base.I64_extend_i32_u(base.B2i32(uint32(d1) < 1460)&base.B2i32(uint64(hY) < 146096))
	if y < -2147483648 {
		goto cA
	}
	aV = 1
	if 2147483647 < y {
		a3 = aV
		a4 = aV
		a5 = aV
		goto J
	}
	cW = y + 2147483999
	kZ = base.I64_div_u_s(cW, int64(100))
	k0 = base.I64_div_u_s(cW, int64(400))
	aW = base.I32_wrap_i64(hT + y*-365 + kZ - (k0 + int64(uint64(cW)>>2)) - 49357)
	aX = aW & 65535
	P = base.I32_wrap_i64(y)
	aY = P & 3
	aZ = P & 15
	d3 = base.I32_rem_s(P, int32(25))
	if d3 != 0 {
		goto cB
	}
	d4 = aZ
cC:
	if d4 != 0 {
		goto cD
	}
	d5 = 60
cE:
	if uint32(d5) <= uint32(aX) {
		goto cF
	}
	jH = base.I32_div_u_s((aW*12+361)&65533, int32(367))
	Q = jH
K:
	if Q&255 != 1 {
		goto cG
	}
	d6 = 0
cH:
	d9 = Q
	ea = d6
cI:
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = P
	a3 = 9
	a4 = aW - ea
	a5 = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(O+a3))) = uint8(a4)
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jI == 1 {
		goto cJ
	}
	k1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	k2 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k3 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = k1 | k2<<32 | k3<<40
	goto a
bk:
	K = b + 4
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	dy = -1
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aI = 1
	dz = jz - aI
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	hK = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	cS = hK + 2147483999
	kQ = base.I64_div_u_s(cS, int64(100))
	hL = 400
	kR = base.I64_div_u_s(cS, hL)
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	hM = base.I64_extend_i32_u(base.I32_popcnt(jy&int32(int64(dy<<(uint(dz&15)%32))^int64(dy)))+dz&255*29) + (base.I64_extend_i32_u(int32(uint32(jA)>>(uint(aI)%32))) + (hK*365 - kQ + int64(uint64(cS)>>2) + kR) + base.I64_extend_i32_u(jB-aI)&255) - 520765216
	hN = hM - 1
	cT = 146097
	hO = base.I64_div_s(hN, cT)
	hP = hN - hO*cT
	hQ = hP >> 63
	hR = hQ&cT + hP
	dA = base.I32_wrap_i64(hR)
	dB = 36524
	dC = base.I32_div_u_s(dA, dB)
	dD = dA - dC*dB
	dE = 65535
	dF = 1461
	dG = base.I32_div_u_s(dD&dE, dF)
	dH = (dD - dG*dF) & dE
	jC = base.I32_div_u_s(dH, int32(365))
	x = (hQ+hO)*hL + base.I64_extend_i32_u(dC*100) + base.I64_extend_i32_u(dG<<2) + base.I64_extend_i32_u(jC) + base.I64_extend_i32_u(base.B2i32(uint32(dH) < 1460)&base.B2i32(uint64(hR) < 146096))
	if x < -2147483648 {
		goto cK
	}
	aJ = 1
	if 2147483647 < x {
		aR = aJ
		aS = aJ
		aT = aJ
		goto L
	}
	cU = x + 2147483999
	kS = base.I64_div_u_s(cU, int64(100))
	kT = base.I64_div_u_s(cU, int64(400))
	aK = base.I32_wrap_i64(hM + x*-365 + kS - (kT + int64(uint64(cU)>>2)) - 49357)
	aL = aK & 65535
	L = base.I32_wrap_i64(x)
	aM = L & 3
	aN = L & 15
	dJ = base.I32_rem_s(L, int32(25))
	if dJ != 0 {
		goto cL
	}
	dK = aN
cM:
	if dK != 0 {
		goto cN
	}
	dL = 60
cO:
	if uint32(dL) <= uint32(aL) {
		goto cP
	}
	jD = base.I32_div_u_s((aK*12+361)&65533, int32(367))
	N = jD
M:
	if N&255 != 1 {
		goto cQ
	}
	dM = 0
cR:
	dP = N
	dQ = dM
cS:
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	aR = 9
	aS = aK - dQ
	aT = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(K+aR))) = uint8(aS)
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jE == 1 {
		goto cT
	}
	kU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	kV = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	kW = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = kU | kV<<32 | kW<<40
	goto a
cK:
	dI = 1
	aR = dI
	aS = 0
	aT = dI
	goto L
N:
	if dN != 0 {
		goto cU
	}
	dO = 60
cV:
	dP = aQ
	dQ = int32(uint32(aQ&255*979+2094233)>>5) + dO
	goto cS
cL:
	dK = aM
	goto cM
cN:
	dL = 59
	goto cO
cP:
	if dJ == 0 {
		goto cW
	}
	aP = base.I32_div_u_s((aL+base.B2i32(aM != 0))*12+373, int32(367))
	if 2 < uint32(aP&255) {
		dN = aM
		aQ = aP
		goto N
	}
	N = aP
	goto M
cW:
	aO = base.I32_div_u_s((aL+base.B2i32(aN != 0))*12+373, int32(367))
	if uint32(aO&255) < 3 {
		N = aO
		goto M
	}
	dN = aN
	aQ = aO
	goto N
cQ:
	dM = 31
	goto cR
cU:
	dO = 59
	goto cV
cT:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if jF != 0 {
		goto cX
	}
	hS = 1105954078720
cY:
	d = hS
	goto a
cX:
	hS = 34138547552255
	goto cY
cA:
	d2 = 1
	a3 = d2
	a4 = 0
	a5 = d2
	goto J
O:
	if d7 != 0 {
		goto cZ
	}
	d8 = 60
c0:
	d9 = a2
	ea = int32(uint32(a2&255*979+2094233)>>5) + d8
	goto cI
cB:
	d4 = aY
	goto cC
cD:
	d5 = 59
	goto cE
cF:
	if d3 == 0 {
		goto c1
	}
	a1 = base.I32_div_u_s((aX+base.B2i32(aY != 0))*12+373, int32(367))
	if 2 < uint32(a1&255) {
		d7 = aY
		a2 = a1
		goto O
	}
	Q = a1
	goto K
c1:
	a0 = base.I32_div_u_s((aX+base.B2i32(aZ != 0))*12+373, int32(367))
	if uint32(a0&255) < 3 {
		Q = a0
		goto K
	}
	d7 = aZ
	a2 = a0
	goto O
cG:
	d6 = 31
	goto cH
cZ:
	d8 = 59
	goto c0
cJ:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if jJ != 0 {
		goto c2
	}
	hZ = 1105954078720
c3:
	d = hZ
	goto a
c2:
	hZ = 34138547552255
	goto c3
cq:
	el = 1
	bf = el
	bg = 0
	bh = el
	goto H
P:
	if eq != 0 {
		goto c4
	}
	er = 60
c5:
	es = be
	et = int32(uint32(be&255*979+2094233)>>5) + er
	goto cy
cr:
	en = ba
	goto cs
ct:
	eo = 59
	goto cu
cv:
	if em == 0 {
		goto c6
	}
	bd = base.I32_div_u_s((a9+base.B2i32(ba != 0))*12+373, int32(367))
	if 2 < uint32(bd&255) {
		eq = ba
		be = bd
		goto P
	}
	T = bd
	goto I
c6:
	bc = base.I32_div_u_s((a9+base.B2i32(bb != 0))*12+373, int32(367))
	if uint32(bc&255) < 3 {
		T = bc
		goto I
	}
	eq = bb
	be = bc
	goto P
cw:
	ep = 31
	goto cx
c4:
	er = 59
	goto c5
cz:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if jR != 0 {
		goto c7
	}
	h8 = 1105954078720
c8:
	d = h8
	goto a
c7:
	h8 = 34138547552255
	goto c8
cg:
	eF = 1
	br = eF
	bs = 0
	bt = eF
	goto F
Q:
	if eK != 0 {
		goto c9
	}
	eL = 60
da:
	eM = bq
	eN = int32(uint32(bq&255*979+2094233)>>5) + eL
	goto co
ch:
	eH = bm
	goto ci
cj:
	eI = 59
	goto ck
cl:
	if eG == 0 {
		goto db
	}
	bp = base.I32_div_u_s((bl+base.B2i32(bm != 0))*12+373, int32(367))
	if 2 < uint32(bp&255) {
		eK = bm
		bq = bp
		goto Q
	}
	W = bp
	goto G
db:
	bo = base.I32_div_u_s((bl+base.B2i32(bn != 0))*12+373, int32(367))
	if uint32(bo&255) < 3 {
		W = bo
		goto G
	}
	eK = bn
	bq = bo
	goto Q
cm:
	eJ = 31
	goto cn
c9:
	eL = 59
	goto da
cp:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if jV != 0 {
		goto dc
	}
	ig = 1105954078720
dd:
	d = ig
	goto a
dc:
	ig = 34138547552255
	goto dd
d:
	if 3 < uint32(q&255) {
		goto de
	}
	e3 = 0
df:
	aa = r + base.I32_extend8_s(e3)
	goto f
u:
	r = 30
	s = e2
	goto d
c:
	bv = l + base.I32_extend8_s(n)
	goto b3
y:
	l = 177
	n = e1
	goto c
v:
	r = e0
	s = eZ
	goto d
C:
	l = 295
	n = eY
	goto c
B:
	l = 266
	n = eX
	goto c
A:
	l = 236
	n = eW
	goto c
z:
	l = 207
	n = eV
	goto c
x:
	r = 118
	s = eU
	goto d
w:
	r = 89
	s = eT
	goto d
bX:
	switch q&255 - 1 {
	case 0:
		r = 0
		s = f
		goto d
	case 1:
		e2 = f
		goto u
	case 2:
		eZ = f
		e0 = 60
		goto v
	case 3:
		eT = f
		goto w
	case 4:
		eU = f
		goto x
	case 5:
		l = 148
		n = f
		goto c
	case 6:
		e1 = f
		goto y
	case 7:
		eV = f
		goto z
	case 8:
		eW = f
		goto A
	case 9:
		eX = f
		goto B
	case 10:
		eY = f
		goto C
	default:
		e4 = f
		goto b0
	}
bV:
	aa = base.I32_extend8_s(base.I32_wrap_i64(int64(base.Ui64(int64(561859014951423))>>(uint(base.I64_extend_i32_u(u-7)&255<<3)%64)))) + 148
	goto f
bW:
	q = Z - 1
	goto t
bY:
	g = 255
	goto bZ
de:
	e3 = s
	goto df
b1:
	bu = e5
	goto b2
b4:
	e7 = bv + 30
	goto b5
b6:
	fg = 1
	bE = fg
	bF = 0
	bG = fg
	goto D
R:
	if fl != 0 {
		goto dg
	}
	fm = 60
dh:
	fn = bD
	fo = int32(uint32(bD&255*979+2094233)>>5) + fm
	goto ce
b7:
	fi = bz
	goto b8
b9:
	fj = 59
	goto ca
cb:
	if fh == 0 {
		goto di
	}
	bC = base.I32_div_u_s((by+base.B2i32(bz != 0))*12+373, int32(367))
	if 2 < uint32(bC&255) {
		fl = bz
		bD = bC
		goto R
	}
	ac = bC
	goto E
di:
	bB = base.I32_div_u_s((by+base.B2i32(bA != 0))*12+373, int32(367))
	if uint32(bB&255) < 3 {
		ac = bB
		goto E
	}
	fl = bA
	bD = bB
	goto R
cc:
	fk = 31
	goto cd
dg:
	fm = 59
	goto dh
cf:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if jZ != 0 {
		goto dj
	}
	iv = 1105954078720
dk:
	d = iv
	goto a
dj:
	iv = 34138547552255
	goto dk
bq:
	ft = 3
	goto br
bs:
	o = 30
	goto bt
bu:
	j = o + 31
	goto b
bv:
	j = o + 62
	goto b
bw:
	j = o + 93
	goto b
bx:
	j = o + 124
	goto b
by:
	fw = 7
	bK = fw
	fx = bI
	fy = fq
dl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = bK & 255
	if uint32(af) < 13 {
		goto dm
	}
	fz = 0
dn:
	if uint32(af) < 12 {
		goto do
	}
	fA = 0
dp:
	if uint32(af) < 11 {
		goto dq
	}
	fB = 0
dr:
	if uint32(af) < 10 {
		goto ds
	}
	fC = 0
dt:
	bL = fx + fz + fA + fB + fC
	fD = 4
	fE = fy + fD
	if fE&255 != bJ&252 {
		bK = bK + fD
		fx = bL
		fy = fE
		goto dl
	}
	if fv == 0 {
		j = bL
		goto b
	}
	fF = bL
	fG = bJ&-4 + fw
	goto bz
dm:
	fz = 30
	goto dn
do:
	fA = 30
	goto dp
dq:
	fB = 30
	goto dr
ds:
	fC = 30
	goto dt
bB:
	fJ = 30
	goto bC
bD:
	fN = 3
	goto bE
bF:
	v = 365
	goto bG
bH:
	fO = fr + 79
	goto bI
bJ:
	fP = v
	goto bK
bL:
	fY = 1
	bV = fY
	bW = 0
	bX = fY
	goto r
S:
	if f3 != 0 {
		goto du
	}
	f4 = 60
dv:
	f5 = bU
	f6 = int32(uint32(bU&255*979+2094233)>>5) + f4
	goto bT
bM:
	f0 = bQ
	goto bN
bO:
	f1 = 59
	goto bP
bQ:
	if fZ == 0 {
		goto dw
	}
	bT = base.I32_div_u_s((bP+base.B2i32(bQ != 0))*12+373, int32(367))
	if 2 < uint32(bT&255) {
		f3 = bQ
		bU = bT
		goto S
	}
	ai = bT
	goto s
dw:
	bS = base.I32_div_u_s((bP+base.B2i32(bR != 0))*12+373, int32(367))
	if uint32(bS&255) < 3 {
		ai = bS
		goto s
	}
	f3 = bR
	bU = bS
	goto S
bR:
	f2 = 31
	goto bS
du:
	f4 = 59
	goto dv
bU:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if j5 != 0 {
		goto dx
	}
	iD = 1105954078720
dy:
	d = iD
	goto a
dx:
	iD = 34138547552255
	goto dy
aa:
	ka = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = int32(uint32(gb) >> 1)
	*(*int32)(unsafe.Add(a, uint32(p))) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+8)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+9)))
	m.StepsLeft = c - 1
	Fn535(m, p, 25335236, kb, kc, kd)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	iG = 0 - iF
	goto a9
ba:
	gq = 1
	b7 = gq
	b8 = 0
	b9 = gq
	goto p
T:
	if gv != 0 {
		goto dz
	}
	gw = 60
dA:
	gx = b6
	gy = int32(uint32(b6&255*979+2094233)>>5) + gw
	goto bi
bb:
	gs = b2
	goto bc
bd:
	gt = 59
	goto be
bf:
	if gr == 0 {
		goto dB
	}
	b5 = base.I32_div_u_s((b1+base.B2i32(b2 != 0))*12+373, int32(367))
	if 2 < uint32(b5&255) {
		gv = b2
		b6 = b5
		goto T
	}
	am = b5
	goto q
dB:
	b4 = base.I32_div_u_s((b1+base.B2i32(b3 != 0))*12+373, int32(367))
	if uint32(b4&255) < 3 {
		am = b4
		goto q
	}
	gv = b3
	b6 = b4
	goto T
bg:
	gu = 31
	goto bh
dz:
	gw = 59
	goto dA
bj:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if km != 0 {
		goto dC
	}
	iN = 1105954078720
dD:
	d = iN
	goto a
dC:
	iN = 34138547552255
	goto dD
aV:
	iQ = 0 - iP
	goto aW
aX:
	gK = 1
	cj = gK
	ck = 0
	cl = gK
	goto n
U:
	if gP != 0 {
		goto dE
	}
	gQ = 60
dF:
	gR = ci
	gS = int32(uint32(ci&255*979+2094233)>>5) + gQ
	goto a5
aY:
	gM = ce
	goto aZ
a0:
	gN = 59
	goto a1
a2:
	if gL == 0 {
		goto dG
	}
	ch = base.I32_div_u_s((cd+base.B2i32(ce != 0))*12+373, int32(367))
	if 2 < uint32(ch&255) {
		gP = ce
		ci = ch
		goto U
	}
	ap = ch
	goto o
dG:
	cg = base.I32_div_u_s((cd+base.B2i32(cf != 0))*12+373, int32(367))
	if uint32(cg&255) < 3 {
		ap = cg
		goto o
	}
	gP = cf
	ci = cg
	goto U
a3:
	gO = 31
	goto a4
dE:
	gQ = 59
	goto dF
a6:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ks != 0 {
		goto dH
	}
	iX = 1105954078720
dI:
	d = iX
	goto a
dH:
	iX = 34138547552255
	goto dI
aG:
	if 2489 <= uint32(h) {
		goto dJ
	}
	cm = 0
dK:
	gU = cm + 19
	ku = *(*int32)(unsafe.Add(a, uint32(gU<<2)+uint32(_consts[3])))
	if ku < h {
		goto dL
	}
	cn = cm
dM:
	gV = cn + 10
	kv = *(*int32)(unsafe.Add(a, uint32(gV<<2)+uint32(_consts[3])))
	if kv < h {
		goto dN
	}
	co = cn
dO:
	gW = co + 5
	kw = *(*int32)(unsafe.Add(a, uint32(gW<<2)+uint32(_consts[3])))
	if kw < h {
		goto dP
	}
	cp = co
dQ:
	gX = 2
	gY = cp + gX
	kx = *(*int32)(unsafe.Add(a, uint32(gY<<(uint(gX)%32))+uint32(_consts[3])))
	if kx < h {
		goto dR
	}
	cq = cp
dS:
	gZ = cq + 1
	ky = *(*int32)(unsafe.Add(a, uint32(gZ<<2)+uint32(_consts[3])))
	if ky < h {
		goto dT
	}
	cr = cq
dU:
	g0 = cr + 1
	kz = *(*int32)(unsafe.Add(a, uint32(g0<<2)+uint32(_consts[3])))
	if kz < h {
		goto dV
	}
	g1 = cr
dW:
	kA = *(*int32)(unsafe.Add(a, uint32(g1<<2)+uint32(_consts[3])))
	i3 = i2 - base.I64_extend_i32_u(base.B2i32(kA == h-1))
	goto aH
dJ:
	cm = 39
	goto dK
dL:
	cn = gU
	goto dM
dN:
	co = gV
	goto dO
dP:
	cp = gW
	goto dQ
dR:
	cq = gY
	goto dS
dT:
	cr = gZ
	goto dU
dV:
	g1 = g0
	goto dW
aI:
	i7 = i5*i6 - i6
	goto aJ
aK:
	ha = 1
	cA = ha
	cB = 0
	cC = ha
	goto l
V:
	if hf != 0 {
		goto dX
	}
	hg = 60
dY:
	hh = cz
	hi = int32(uint32(cz&255*979+2094233)>>5) + hg
	goto aS
aL:
	hc = cv
	goto aM
aN:
	hd = 59
	goto aO
aP:
	if hb == 0 {
		goto dZ
	}
	cy = base.I32_div_u_s((cu+base.B2i32(cv != 0))*12+373, int32(367))
	if 2 < uint32(cy&255) {
		hf = cv
		cz = cy
		goto V
	}
	as = cy
	goto m
dZ:
	cx = base.I32_div_u_s((cu+base.B2i32(cw != 0))*12+373, int32(367))
	if uint32(cx&255) < 3 {
		as = cx
		goto m
	}
	hf = cw
	cz = cx
	goto V
aQ:
	he = 31
	goto aR
dX:
	hg = 59
	goto dY
aT:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if kE != 0 {
		goto d0
	}
	je = 1105954078720
d1:
	d = je
	goto a
d0:
	je = 34138547552255
	goto d1
as:
	jh = 0 - jg
	goto at
au:
	hu = 1
	cM = hu
	cN = 0
	cO = hu
	goto j
W:
	if hz != 0 {
		goto d2
	}
	hA = 60
d3:
	hB = cL
	hC = int32(uint32(cL&255*979+2094233)>>5) + hA
	goto aC
av:
	hw = cH
	goto aw
ax:
	hx = 59
	goto ay
az:
	if hv == 0 {
		goto d4
	}
	cK = base.I32_div_u_s((cG+base.B2i32(cH != 0))*12+373, int32(367))
	if 2 < uint32(cK&255) {
		hz = cH
		cL = cK
		goto W
	}
	av = cK
	goto k
d4:
	cJ = base.I32_div_u_s((cG+base.B2i32(cI != 0))*12+373, int32(367))
	if uint32(cJ&255) < 3 {
		av = cJ
		goto k
	}
	hz = cI
	cL = cJ
	goto W
aA:
	hy = 31
	goto aB
d2:
	hA = 59
	goto d3
aD:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if kK != 0 {
		goto d5
	}
	jo = 1105954078720
d6:
	d = jo
	goto a
d5:
	jo = 34138547552255
	goto d6
ab:
	m.StepsLeft = c - 1
	Fn193(m, 4, 8)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fV, c, d, fW, fX, fY, fZ, f0, f1, e, V, cV, v, cW, cX, cY int32
	var f2, W, X, cZ, c0, c1, f3, Y, f4, f5, Z, aa, c2, f6, ab, c3 int32
	var f7, f8, ac, ad, c4, f9, ae, c5, ga, af, gb, gc, gd, ge, gf, c6 int32
	var N, gg, f, ag, c7, w, c8, c9, da, gh, ah, ai, db, dc, dd, gi int32
	var aj, gj, gk, ak, al, de, gl, am, df, gm, gn, an, ao, dg, gp, ap int32
	var dh, gq, aq, gr, gs, gt, gu, gv, gw, di, O, gx, g, ar, dj, x int32
	var dk, dl, dm, gy, as, at, dn, do, dp, gz, au, gA, gB, av, aw, dq int32
	var gC, ax, dr, gD, gE, ay, az, ds, gF, aA, dt, gG, aB, gH, du, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, h, aC, dv, y, dw, dx, dy, gQ, aD int32
	var aE, dz, dA, dB, gR, aF, gS, gT, aG, aH, dC, gU, aI, dD, gV, gW int32
	var aJ, aK, dE, gX, aL, dF, gY, aM, gZ, g0, dG, P, g1, i, aN, dH int32
	var z, dI, dJ, dK, g2, aO, aP, dL, dM, dN, g3, aQ, g4, g5, aR, aS int32
	var dO, g6, aT, dP, g7, g8, aU, aV, dQ, g9, aW, dR, ha, aX, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, j, aY, dS, A, dT, dU, dV, hk, aZ int32
	var a0, dW, dX, dY, hl, a1, hm, hn, a2, a3, dZ, ho, a4, d0, hp, hq int32
	var a5, a6, d1, hr, a7, d2, hs, a8, ht, hu, d3, Q, hv, k, a9, d4 int32
	var B, d5, d6, d7, hw, ba, bb, d8, d9, ea, hx, bc, hy, hz, bd, be int32
	var eb, hA, bf, ec, hB, hC, bg, bh, ed, hD, bi, ee, hE, bj, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, l, bk, ef, C, eg, eh, ei, hO, bl int32
	var bm, ej, ek, el, hP, bn, hQ, hR, bo, bp, em, hS, bq, en, hT, hU int32
	var br, bs, eo, hV, bt, ep, hW, bu, hX, hY, eq, R, hZ, n, bv, er int32
	var D, es, et, eu, h0, bw, bx, ev, ew, ex, h1, by, h2, h3, bz, bA int32
	var ey, h4, bB, ez, h5, h6, bC, bD, eA, h7, bE, eB, h8, bF, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, o, bG, eC, E, eD, eE, eF, ij, bH int32
	var bI, eG, eH, eI, ik, bJ, il, im, bK, bL, eJ, in, bM, eK, io, ip int32
	var bN, bO, eL, iq, bP, eM, ir, bQ, is, it, eN, S, iu, p, bR, eO int32
	var F, eP, eQ, eR, iv, bS, bT, eS, eT, eU, iw, bU, ix, iy, bV, bW int32
	var eV, iz, bX, eW, iA, iB, bY, bZ, eX, iC, b0, eY, iD, b1, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, q, b2, eZ, G, e0, e1, e2, iN, b3 int32
	var b4, e3, e4, e5, iO, b5, iP, iQ, b6, b7, e6, iR, b8, e7, iS, iT int32
	var b9, ca, e8, iU, cb, e9, iV, cc, iW, iX, fa, T, iY, r, cd, fb int32
	var H, fc, fd, fe, iZ, ce, cf, ff, fg, fh, i0, cg, i1, i2, ch, ci int32
	var fi, i3, cj, fj, i4, i5, ck, cl, fk, i6, cm, fl, i7, cn, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, s, co, fm, I, fn, fo, fp, jh, cp int32
	var cq, fq, fr, fs, ji, cr, jj, jk, cs, ct, ft, jl, cu, fu, jm, jn int32
	var cv, cw, fv, jo, cx, fw, jp, cy, jq, fx, fy, U, jr, t, cz, fz int32
	var J, fA, fB, fC, js, cA, cB, fD, fE, fF, jt, cC, ju, jv, cD, cE int32
	var fG, jw, cF, fH, jx, jy, cG, cH, fI, jz, cI, fJ, jA, cJ, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, u, cK, fK, K, fL, fM, fN, jK, cL int32
	var cM, fO, fP, fQ, jL, cN, jM, jN, cO, cP, fR, jO, cQ, fS, jP, jQ int32
	var cR, cS, fT, jR, cT, fU, jS, cU, jT, jU, jV, jW, L int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	fV = m.G0
	c = fV - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	m.StepsLeft = b - 1
	fZ = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, fW, 21520176, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if fZ != 0 {
		goto i
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if f0&128 == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	m.StepsLeft = b - 1
	ge = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, gb, 21519898, 1)
	a = m.M
	b = m.StepsLeft
	if ge != 0 {
		goto i
	}
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	jX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	c6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + c6
	N = c + 32
	gg = m.G0
	f = gg - c6
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if c7&33554432 == 0 {
		goto B
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ak = 3
	al = gk
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 15
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(al&de)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(ak+f+7))) = uint8(gl)
	am = ak - 1
	df = int32(uint32(al)>>4) & de
	if df != 0 {
		ak = am
		al = df
		goto C
	}
	m.StepsLeft = b - 1
	gm = Fn255(m, N, 25338920, 2, am+f+8, 3-am)
	a = m.M
	b = m.StepsLeft
	aq = gm
j:
	m.G0 = f + 16
	if aq != 0 {
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	m.StepsLeft = b - 1
	gu = m.T0[gt].(func(*base.Module, int32, int32, int32) int32)(m, gr, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 1
	if gu != 0 {
		goto a
	}
D:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if gv&128 != 0 {
		goto E
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l1)))
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	m.StepsLeft = b - 1
	gO = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, gL, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if gO != 0 {
		goto a
	}
	gP = m.G0
	h = gP - 16
	m.G0 = h
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dv&33554432 == 0 {
		goto F
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aG = 3
	aH = gT
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 15
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aH&dC)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aG+h+7))) = uint8(gU)
	aI = aG - 1
	dD = int32(uint32(aH)>>4) & dC
	if dD != 0 {
		aG = aI
		aH = dD
		goto G
	}
	m.StepsLeft = b - 1
	gV = Fn255(m, l1, 25338920, 2, aI+h+8, 3-aI)
	a = m.M
	b = m.StepsLeft
	aM = gV
k:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 2
	if aM != 0 {
		goto b
	}
H:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if gZ&128 != 0 {
		goto I
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	m.StepsLeft = b - 1
	hi = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, hf, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if hi != 0 {
		goto b
	}
	hj = m.G0
	j = hj - 16
	m.G0 = j
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dS&33554432 == 0 {
		goto J
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	a2 = 3
	a3 = hn
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 15
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a3&dZ)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(a2+j+7))) = uint8(ho)
	a4 = a2 - 1
	d0 = int32(uint32(a3)>>4) & dZ
	if d0 != 0 {
		a2 = a4
		a3 = d0
		goto K
	}
	m.StepsLeft = b - 1
	hp = Fn255(m, l1, 25338920, 2, a4+j+8, 3-a4)
	a = m.M
	b = m.StepsLeft
	a8 = hp
l:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 3
	if a8 != 0 {
		goto c
	}
L:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ht&128 == 0 {
		goto M
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(hu)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j4
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	d3 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + d3
	Q = c + 32
	hv = m.G0
	k = hv - d3
	m.G0 = k
	a9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if d4&33554432 == 0 {
		goto N
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bd = 3
	be = hz
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = 15
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(be&eb)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bd+k+7))) = uint8(hA)
	bf = bd - 1
	ec = int32(uint32(be)>>4) & eb
	if ec != 0 {
		bd = bf
		be = ec
		goto O
	}
	m.StepsLeft = b - 1
	hB = Fn255(m, Q, 25338920, 2, bf+k+8, 3-bf)
	a = m.M
	b = m.StepsLeft
	bj = hB
m:
	m.G0 = k + 16
	if bj != 0 {
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	m.StepsLeft = b - 1
	hI = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, hF, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 4
	if hI == 0 {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 5
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 6
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 7
	L = 1
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return L
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 4
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 3
	goto c
n:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if hX&128 != 0 {
		goto P
	}
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	ie = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	m.StepsLeft = b - 1
	ih = m.T0[ig].(func(*base.Module, int32, int32, int32) int32)(m, id, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if ih != 0 {
		goto d
	}
	ii = m.G0
	o = ii - 16
	m.G0 = o
	bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eC&33554432 == 0 {
		goto Q
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	bK = 3
	bL = im
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 15
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bL&eJ)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+o+7))) = uint8(in)
	bM = bK - 1
	eK = int32(uint32(bL)>>4) & eJ
	if eK != 0 {
		bK = bM
		bL = eK
		goto R
	}
	m.StepsLeft = b - 1
	io = Fn255(m, l1, 25338920, 2, bM+o+8, 3-bM)
	a = m.M
	b = m.StepsLeft
	bQ = io
o:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 5
	if bQ != 0 {
		goto e
	}
S:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if is&128 != 0 {
		goto T
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l1)))
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	m.StepsLeft = b - 1
	iL = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, iI, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if iL != 0 {
		goto e
	}
	iM = m.G0
	q = iM - 16
	m.G0 = q
	b2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eZ&33554432 == 0 {
		goto U
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	b6 = 3
	b7 = iQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = 15
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b7&e6)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(b6+q+7))) = uint8(iR)
	b8 = b6 - 1
	e7 = int32(uint32(b7)>>4) & e6
	if e7 != 0 {
		b6 = b8
		b7 = e7
		goto V
	}
	m.StepsLeft = b - 1
	iS = Fn255(m, l1, 25338920, 2, b8+q+8, 3-b8)
	a = m.M
	b = m.StepsLeft
	cc = iS
p:
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 6
	if cc != 0 {
		goto f
	}
W:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if iW&128 != 0 {
		goto X
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l1)))
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	m.StepsLeft = b - 1
	jf = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, jc, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if jf != 0 {
		goto f
	}
	jg = m.G0
	s = jg - 16
	m.G0 = s
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fm&33554432 == 0 {
		goto Y
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cs = 3
	ct = jk
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 15
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ct&ft)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(cs+s+7))) = uint8(jl)
	cu = cs - 1
	fu = int32(uint32(ct)>>4) & ft
	if fu != 0 {
		cs = cu
		ct = fu
		goto Z
	}
	m.StepsLeft = b - 1
	jm = Fn255(m, l1, 25338920, 2, cu+s+8, 3-cu)
	a = m.M
	b = m.StepsLeft
	cy = jm
q:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 7
	if cy != 0 {
		goto h
	}
aa:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if jq&128 != 0 {
		goto ab
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l1)))
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	m.StepsLeft = b - 1
	jI = m.T0[jH].(func(*base.Module, int32, int32, int32) int32)(m, jF, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if jI != 0 {
		goto h
	}
	jJ = m.G0
	u = jJ - 16
	m.G0 = u
	cK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fK&33554432 == 0 {
		goto ac
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cO = 3
	cP = jN
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 15
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cP&fR)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(cO+u+7))) = uint8(jO)
	cQ = cO - 1
	fS = int32(uint32(cP)>>4) & fR
	if fS != 0 {
		cO = cQ
		cP = fS
		goto ad
	}
	m.StepsLeft = b - 1
	jP = Fn255(m, l1, 25338920, 2, cQ+u+8, 3-cQ)
	a = m.M
	b = m.StepsLeft
	cU = jP
r:
	m.G0 = u + 16
	if cU != 0 {
		L = 1
		goto g
	}
ae:
	jT = *(*int32)(unsafe.Add(a, uint32(l1)))
	jU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+12))
	m.StepsLeft = b - 1
	jW = m.T0[jV].(func(*base.Module, int32, int32, int32) int32)(m, jT, 21519901, 1)
	a = m.M
	b = m.StepsLeft
	L = jW
	goto g
M:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	m.StepsLeft = b - 1
	hM = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, hJ, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if hM != 0 {
		goto c
	}
	hN = m.G0
	l = hN - 16
	m.G0 = l
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ef&33554432 == 0 {
		goto af
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	bo = 3
	bp = hR
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 15
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(bp&em)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bo+l+7))) = uint8(hS)
	bq = bo - 1
	en = int32(uint32(bp)>>4) & em
	if en != 0 {
		bo = bq
		bp = en
		goto ag
	}
	m.StepsLeft = b - 1
	hT = Fn255(m, l1, 25338920, 2, bq+l+8, 3-bq)
	a = m.M
	b = m.StepsLeft
	bu = hT
s:
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 4
	if bu != 0 {
		goto d
	}
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 1
	goto a
A:
	f1 = m.G0
	e = f1 - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cV&33554432 == 0 {
		goto ah
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	Z = 3
	aa = f5
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = 15
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa&c2)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+e+7))) = uint8(f6)
	ab = Z - 1
	c3 = int32(uint32(aa)>>4) & c2
	if c3 != 0 {
		Z = ab
		aa = c3
		goto ai
	}
	m.StepsLeft = b - 1
	f7 = Fn255(m, l1, 25338920, 2, ab+e+8, 3-ab)
	a = m.M
	b = m.StepsLeft
	af = f7
t:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 1
	if af == 0 {
		goto D
	}
	goto a
aj:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	ac = 3
	ad = f8
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = 15
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad&c4)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+e+12))) = uint8(f9)
	ae = ac - 1
	c5 = int32(uint32(ad)>>4) & c4
	if c5 != 0 {
		ac = ae
		ad = c5
		goto ak
	}
	m.StepsLeft = b - 1
	ga = Fn255(m, l1, 25338920, 2, ae+e+13, 3-ae)
	a = m.M
	b = m.StepsLeft
	af = ga
	goto t
ah:
	if cV&67108864 != 0 {
		goto aj
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 10 <= uint32(v) {
		goto al
	}
	W = 3
	X = v
am:
	if X != 0 {
		goto an
	}
	cZ = v
ao:
	if cZ == 0 {
		goto ap
	}
	Y = W
aq:
	m.StepsLeft = b - 1
	f4 = Fn255(m, l1, 1, 0, e+11+Y, 3-Y)
	a = m.M
	b = m.StepsLeft
	af = f4
	goto t
al:
	cW = 100
	cX = base.I32_div_u_s(v, cW)
	cY = 1
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32((v-cX*cW)&255<<(uint(cY)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(f2)
	W = cY
	X = cX
	goto am
an:
	cZ = 0
	goto ao
ap:
	c0 = 1
	c1 = W - c0
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(X<<(uint(c0)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(c1+(e+11)))) = uint8(f3)
	Y = c1
	goto aq
ar:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	an = 3
	ao = gn
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 15
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ao&dg)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(an+f+12))) = uint8(gp)
	ap = an - 1
	dh = int32(uint32(ao)>>4) & dg
	if dh != 0 {
		an = ap
		ao = dh
		goto as
	}
	m.StepsLeft = b - 1
	gq = Fn255(m, N, 25338920, 2, ap+f+13, 3-ap)
	a = m.M
	b = m.StepsLeft
	aq = gq
	goto j
B:
	if c7&67108864 != 0 {
		goto ar
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 10 <= uint32(w) {
		goto at
	}
	ah = 3
	ai = w
au:
	if ai != 0 {
		goto av
	}
	db = w
aw:
	if db == 0 {
		goto ax
	}
	aj = ah
ay:
	m.StepsLeft = b - 1
	gj = Fn255(m, N, 1, 0, f+11+aj, 3-aj)
	a = m.M
	b = m.StepsLeft
	aq = gj
	goto j
at:
	c8 = 100
	c9 = base.I32_div_u_s(w, c8)
	da = 1
	gh = int32(*(*uint16)(unsafe.Add(a, uint32((w-c9*c8)&255<<(uint(da)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(gh)
	ah = da
	ai = c9
	goto au
av:
	db = 0
	goto aw
ax:
	dc = 1
	dd = ah - dc
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<(uint(dc)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(dd+(f+11)))) = uint8(gi)
	aj = dd
	goto ay
E:
	jZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(gw)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jZ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	di = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + di
	O = c + 32
	gx = m.G0
	g = gx - di
	m.G0 = g
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dj&33554432 == 0 {
		goto az
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	av = 3
	aw = gB
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = 15
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aw&dq)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(av+g+7))) = uint8(gC)
	ax = av - 1
	dr = int32(uint32(aw)>>4) & dq
	if dr != 0 {
		av = ax
		aw = dr
		goto aA
	}
	m.StepsLeft = b - 1
	gD = Fn255(m, O, 25338920, 2, ax+g+8, 3-ax)
	a = m.M
	b = m.StepsLeft
	aB = gD
u:
	m.G0 = g + 16
	if aB != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	du = 2
	gI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	m.StepsLeft = b - 1
	gK = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, gH, 21519893, du)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + du
	if gK == 0 {
		goto H
	}
	goto b
aB:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ay = 3
	az = gE
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = 15
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(az&ds)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+g+12))) = uint8(gF)
	aA = ay - 1
	dt = int32(uint32(az)>>4) & ds
	if dt != 0 {
		ay = aA
		az = dt
		goto aC
	}
	m.StepsLeft = b - 1
	gG = Fn255(m, O, 25338920, 2, aA+g+13, 3-aA)
	a = m.M
	b = m.StepsLeft
	aB = gG
	goto u
az:
	if dj&67108864 != 0 {
		goto aB
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 10 <= uint32(x) {
		goto aD
	}
	as = 3
	at = x
aE:
	if at != 0 {
		goto aF
	}
	dn = x
aG:
	if dn == 0 {
		goto aH
	}
	au = as
aI:
	m.StepsLeft = b - 1
	gA = Fn255(m, O, 1, 0, g+11+au, 3-au)
	a = m.M
	b = m.StepsLeft
	aB = gA
	goto u
aD:
	dk = 100
	dl = base.I32_div_u_s(x, dk)
	dm = 1
	gy = int32(*(*uint16)(unsafe.Add(a, uint32((x-dl*dk)&255<<(uint(dm)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(gy)
	as = dm
	at = dl
	goto aE
aF:
	dn = 0
	goto aG
aH:
	do = 1
	dp = as - do
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(at<<(uint(do)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(dp+(g+11)))) = uint8(gz)
	au = dp
	goto aI
aJ:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aJ = 3
	aK = gW
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 15
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aK&dE)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+h+12))) = uint8(gX)
	aL = aJ - 1
	dF = int32(uint32(aK)>>4) & dE
	if dF != 0 {
		aJ = aL
		aK = dF
		goto aK
	}
	m.StepsLeft = b - 1
	gY = Fn255(m, l1, 25338920, 2, aL+h+13, 3-aL)
	a = m.M
	b = m.StepsLeft
	aM = gY
	goto k
F:
	if dv&67108864 != 0 {
		goto aJ
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if 10 <= uint32(y) {
		goto aL
	}
	aD = 3
	aE = y
aM:
	if aE != 0 {
		goto aN
	}
	dz = y
aO:
	if dz == 0 {
		goto aP
	}
	aF = aD
aQ:
	m.StepsLeft = b - 1
	gS = Fn255(m, l1, 1, 0, h+11+aF, 3-aF)
	a = m.M
	b = m.StepsLeft
	aM = gS
	goto k
aL:
	dw = 100
	dx = base.I32_div_u_s(y, dw)
	dy = 1
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32((y-dx*dw)&255<<(uint(dy)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(gQ)
	aD = dy
	aE = dx
	goto aM
aN:
	dz = 0
	goto aO
aP:
	dA = 1
	dB = aD - dA
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aE<<(uint(dA)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(dB+(h+11)))) = uint8(gR)
	aF = dB
	goto aQ
I:
	j1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g0)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j2
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	dG = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + dG
	P = c + 32
	g1 = m.G0
	i = g1 - dG
	m.G0 = i
	aN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if dH&33554432 == 0 {
		goto aR
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aR = 3
	aS = g5
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 15
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS&dO)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aR+i+7))) = uint8(g6)
	aT = aR - 1
	dP = int32(uint32(aS)>>4) & dO
	if dP != 0 {
		aR = aT
		aS = dP
		goto aS
	}
	m.StepsLeft = b - 1
	g7 = Fn255(m, P, 25338920, 2, aT+i+8, 3-aT)
	a = m.M
	b = m.StepsLeft
	aX = g7
v:
	m.G0 = i + 16
	if aX != 0 {
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, hb, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 3
	if he == 0 {
		goto L
	}
	goto c
aT:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aU = 3
	aV = g8
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 15
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV&dQ)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aU+i+12))) = uint8(g9)
	aW = aU - 1
	dR = int32(uint32(aV)>>4) & dQ
	if dR != 0 {
		aU = aW
		aV = dR
		goto aU
	}
	m.StepsLeft = b - 1
	ha = Fn255(m, P, 25338920, 2, aW+i+13, 3-aW)
	a = m.M
	b = m.StepsLeft
	aX = ha
	goto v
aR:
	if dH&67108864 != 0 {
		goto aT
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 10 <= uint32(z) {
		goto aV
	}
	aO = 3
	aP = z
aW:
	if aP != 0 {
		goto aX
	}
	dL = z
aY:
	if dL == 0 {
		goto aZ
	}
	aQ = aO
a0:
	m.StepsLeft = b - 1
	g4 = Fn255(m, P, 1, 0, i+11+aQ, 3-aQ)
	a = m.M
	b = m.StepsLeft
	aX = g4
	goto v
aV:
	dI = 100
	dJ = base.I32_div_u_s(z, dI)
	dK = 1
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32((z-dJ*dI)&255<<(uint(dK)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(g2)
	aO = dK
	aP = dJ
	goto aW
aX:
	dL = 0
	goto aY
aZ:
	dM = 1
	dN = aO - dM
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aP<<(uint(dM)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(dN+(i+11)))) = uint8(g3)
	aQ = dN
	goto a0
a1:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	a5 = 3
	a6 = hq
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 15
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(a6&d1)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(a5+j+12))) = uint8(hr)
	a7 = a5 - 1
	d2 = int32(uint32(a6)>>4) & d1
	if d2 != 0 {
		a5 = a7
		a6 = d2
		goto a2
	}
	m.StepsLeft = b - 1
	hs = Fn255(m, l1, 25338920, 2, a7+j+13, 3-a7)
	a = m.M
	b = m.StepsLeft
	a8 = hs
	goto l
J:
	if dS&67108864 != 0 {
		goto a1
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if 10 <= uint32(A) {
		goto a3
	}
	aZ = 3
	a0 = A
a4:
	if a0 != 0 {
		goto a5
	}
	dW = A
a6:
	if dW == 0 {
		goto a7
	}
	a1 = aZ
a8:
	m.StepsLeft = b - 1
	hm = Fn255(m, l1, 1, 0, j+11+a1, 3-a1)
	a = m.M
	b = m.StepsLeft
	a8 = hm
	goto l
a3:
	dT = 100
	dU = base.I32_div_u_s(A, dT)
	dV = 1
	hk = int32(*(*uint16)(unsafe.Add(a, uint32((A-dU*dT)&255<<(uint(dV)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(hk)
	aZ = dV
	a0 = dU
	goto a4
a5:
	dW = 0
	goto a6
a7:
	dX = 1
	dY = aZ - dX
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(a0<<(uint(dX)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(dY+(j+11)))) = uint8(hl)
	a1 = dY
	goto a8
a9:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bg = 3
	bh = hC
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 15
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bh&ed)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bg+k+12))) = uint8(hD)
	bi = bg - 1
	ee = int32(uint32(bh)>>4) & ed
	if ee != 0 {
		bg = bi
		bh = ee
		goto ba
	}
	m.StepsLeft = b - 1
	hE = Fn255(m, Q, 25338920, 2, bi+k+13, 3-bi)
	a = m.M
	b = m.StepsLeft
	bj = hE
	goto m
N:
	if d4&67108864 != 0 {
		goto a9
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if 10 <= uint32(B) {
		goto bb
	}
	ba = 3
	bb = B
bc:
	if bb != 0 {
		goto bd
	}
	d8 = B
be:
	if d8 == 0 {
		goto bf
	}
	bc = ba
bg:
	m.StepsLeft = b - 1
	hy = Fn255(m, Q, 1, 0, k+11+bc, 3-bc)
	a = m.M
	b = m.StepsLeft
	bj = hy
	goto m
bb:
	d5 = 100
	d6 = base.I32_div_u_s(B, d5)
	d7 = 1
	hw = int32(*(*uint16)(unsafe.Add(a, uint32((B-d6*d5)&255<<(uint(d7)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(hw)
	ba = d7
	bb = d6
	goto bc
bd:
	d8 = 0
	goto be
bf:
	d9 = 1
	ea = ba - d9
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bb<<(uint(d9)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(ea+(k+11)))) = uint8(hx)
	bc = ea
	goto bg
bh:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	br = 3
	bs = hU
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 15
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bs&eo)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(br+l+12))) = uint8(hV)
	bt = br - 1
	ep = int32(uint32(bs)>>4) & eo
	if ep != 0 {
		br = bt
		bs = ep
		goto bi
	}
	m.StepsLeft = b - 1
	hW = Fn255(m, l1, 25338920, 2, bt+l+13, 3-bt)
	a = m.M
	b = m.StepsLeft
	bu = hW
	goto s
af:
	if ef&67108864 != 0 {
		goto bh
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if 10 <= uint32(C) {
		goto bj
	}
	bl = 3
	bm = C
bk:
	if bm != 0 {
		goto bl
	}
	ej = C
bm:
	if ej == 0 {
		goto bn
	}
	bn = bl
bo:
	m.StepsLeft = b - 1
	hQ = Fn255(m, l1, 1, 0, l+11+bn, 3-bn)
	a = m.M
	b = m.StepsLeft
	bu = hQ
	goto s
bj:
	eg = 100
	eh = base.I32_div_u_s(C, eg)
	ei = 1
	hO = int32(*(*uint16)(unsafe.Add(a, uint32((C-eh*eg)&255<<(uint(ei)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(hO)
	bl = ei
	bm = eh
	goto bk
bl:
	ej = 0
	goto bm
bn:
	ek = 1
	el = bl - ek
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bm<<(uint(ek)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(el+(l+11)))) = uint8(hP)
	bn = el
	goto bo
P:
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(hY)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	eq = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + eq
	R = c + 32
	hZ = m.G0
	n = hZ - eq
	m.G0 = n
	bv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	er = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if er&33554432 == 0 {
		goto bp
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bz = 3
	bA = h3
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = 15
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA&ey)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+n+7))) = uint8(h4)
	bB = bz - 1
	ez = int32(uint32(bA)>>4) & ey
	if ez != 0 {
		bz = bB
		bA = ez
		goto bq
	}
	m.StepsLeft = b - 1
	h5 = Fn255(m, R, 25338920, 2, bB+n+8, 3-bB)
	a = m.M
	b = m.StepsLeft
	bF = h5
w:
	m.G0 = n + 16
	if bF != 0 {
		goto d
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	m.StepsLeft = b - 1
	ic = m.T0[ib].(func(*base.Module, int32, int32, int32) int32)(m, h9, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 5
	if ic == 0 {
		goto S
	}
	goto e
br:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bC = 3
	bD = h6
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 15
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD&eA)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bC+n+12))) = uint8(h7)
	bE = bC - 1
	eB = int32(uint32(bD)>>4) & eA
	if eB != 0 {
		bC = bE
		bD = eB
		goto bs
	}
	m.StepsLeft = b - 1
	h8 = Fn255(m, R, 25338920, 2, bE+n+13, 3-bE)
	a = m.M
	b = m.StepsLeft
	bF = h8
	goto w
bp:
	if er&67108864 != 0 {
		goto br
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if 10 <= uint32(D) {
		goto bt
	}
	bw = 3
	bx = D
bu:
	if bx != 0 {
		goto bv
	}
	ev = D
bw:
	if ev == 0 {
		goto bx
	}
	by = bw
by:
	m.StepsLeft = b - 1
	h2 = Fn255(m, R, 1, 0, n+11+by, 3-by)
	a = m.M
	b = m.StepsLeft
	bF = h2
	goto w
bt:
	es = 100
	et = base.I32_div_u_s(D, es)
	eu = 1
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32((D-et*es)&255<<(uint(eu)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(h0)
	bw = eu
	bx = et
	goto bu
bv:
	ev = 0
	goto bw
bx:
	ew = 1
	ex = bw - ew
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx<<(uint(ew)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(ex+(n+11)))) = uint8(h1)
	by = ex
	goto by
bz:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	bN = 3
	bO = ip
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 15
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bO&eL)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bN+o+12))) = uint8(iq)
	bP = bN - 1
	eM = int32(uint32(bO)>>4) & eL
	if eM != 0 {
		bN = bP
		bO = eM
		goto bA
	}
	m.StepsLeft = b - 1
	ir = Fn255(m, l1, 25338920, 2, bP+o+13, 3-bP)
	a = m.M
	b = m.StepsLeft
	bQ = ir
	goto o
Q:
	if eC&67108864 != 0 {
		goto bz
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if 10 <= uint32(E) {
		goto bB
	}
	bH = 3
	bI = E
bC:
	if bI != 0 {
		goto bD
	}
	eG = E
bE:
	if eG == 0 {
		goto bF
	}
	bJ = bH
bG:
	m.StepsLeft = b - 1
	il = Fn255(m, l1, 1, 0, o+11+bJ, 3-bJ)
	a = m.M
	b = m.StepsLeft
	bQ = il
	goto o
bB:
	eD = 100
	eE = base.I32_div_u_s(E, eD)
	eF = 1
	ij = int32(*(*uint16)(unsafe.Add(a, uint32((E-eE*eD)&255<<(uint(eF)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(ij)
	bH = eF
	bI = eE
	goto bC
bD:
	eG = 0
	goto bE
bF:
	eH = 1
	eI = bH - eH
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bI<<(uint(eH)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(eI+(o+11)))) = uint8(ik)
	bJ = eI
	goto bG
T:
	j7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(it)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j8
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	eN = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + eN
	S = c + 32
	iu = m.G0
	p = iu - eN
	m.G0 = p
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if eO&33554432 == 0 {
		goto bH
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	bV = 3
	bW = iy
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = 15
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bW&eV)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bV+p+7))) = uint8(iz)
	bX = bV - 1
	eW = int32(uint32(bW)>>4) & eV
	if eW != 0 {
		bV = bX
		bW = eW
		goto bI
	}
	m.StepsLeft = b - 1
	iA = Fn255(m, S, 25338920, 2, bX+p+8, 3-bX)
	a = m.M
	b = m.StepsLeft
	b1 = iA
x:
	m.G0 = p + 16
	if b1 != 0 {
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	m.StepsLeft = b - 1
	iH = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, iE, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 6
	if iH == 0 {
		goto W
	}
	goto f
bJ:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	bY = 3
	bZ = iB
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = 15
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bZ&eX)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bY+p+12))) = uint8(iC)
	b0 = bY - 1
	eY = int32(uint32(bZ)>>4) & eX
	if eY != 0 {
		bY = b0
		bZ = eY
		goto bK
	}
	m.StepsLeft = b - 1
	iD = Fn255(m, S, 25338920, 2, b0+p+13, 3-b0)
	a = m.M
	b = m.StepsLeft
	b1 = iD
	goto x
bH:
	if eO&67108864 != 0 {
		goto bJ
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if 10 <= uint32(F) {
		goto bL
	}
	bS = 3
	bT = F
bM:
	if bT != 0 {
		goto bN
	}
	eS = F
bO:
	if eS == 0 {
		goto bP
	}
	bU = bS
bQ:
	m.StepsLeft = b - 1
	ix = Fn255(m, S, 1, 0, p+11+bU, 3-bU)
	a = m.M
	b = m.StepsLeft
	b1 = ix
	goto x
bL:
	eP = 100
	eQ = base.I32_div_u_s(F, eP)
	eR = 1
	iv = int32(*(*uint16)(unsafe.Add(a, uint32((F-eQ*eP)&255<<(uint(eR)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(iv)
	bS = eR
	bT = eQ
	goto bM
bN:
	eS = 0
	goto bO
bP:
	eT = 1
	eU = bS - eT
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bT<<(uint(eT)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(eU+(p+11)))) = uint8(iw)
	bU = eU
	goto bQ
bR:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	b9 = 3
	ca = iT
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 15
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ca&e8)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(b9+q+12))) = uint8(iU)
	cb = b9 - 1
	e9 = int32(uint32(ca)>>4) & e8
	if e9 != 0 {
		b9 = cb
		ca = e9
		goto bS
	}
	m.StepsLeft = b - 1
	iV = Fn255(m, l1, 25338920, 2, cb+q+13, 3-cb)
	a = m.M
	b = m.StepsLeft
	cc = iV
	goto p
U:
	if eZ&67108864 != 0 {
		goto bR
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if 10 <= uint32(G) {
		goto bT
	}
	b3 = 3
	b4 = G
bU:
	if b4 != 0 {
		goto bV
	}
	e3 = G
bW:
	if e3 == 0 {
		goto bX
	}
	b5 = b3
bY:
	m.StepsLeft = b - 1
	iP = Fn255(m, l1, 1, 0, q+11+b5, 3-b5)
	a = m.M
	b = m.StepsLeft
	cc = iP
	goto p
bT:
	e0 = 100
	e1 = base.I32_div_u_s(G, e0)
	e2 = 1
	iN = int32(*(*uint16)(unsafe.Add(a, uint32((G-e1*e0)&255<<(uint(e2)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(iN)
	b3 = e2
	b4 = e1
	goto bU
bV:
	e3 = 0
	goto bW
bX:
	e4 = 1
	e5 = b3 - e4
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b4<<(uint(e4)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(e5+(q+11)))) = uint8(iO)
	b5 = e5
	goto bY
h:
	L = 1
	goto g
X:
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ka = *(*int64)(unsafe.Add(a, uint32(l1)))
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(iX)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ka
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j9
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	fa = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + fa
	T = c + 32
	iY = m.G0
	r = iY - fa
	m.G0 = r
	cd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if fb&33554432 == 0 {
		goto bZ
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ch = 3
	ci = i2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = 15
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(ci&fi)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(ch+r+7))) = uint8(i3)
	cj = ch - 1
	fj = int32(uint32(ci)>>4) & fi
	if fj != 0 {
		ch = cj
		ci = fj
		goto b0
	}
	m.StepsLeft = b - 1
	i4 = Fn255(m, T, 25338920, 2, cj+r+8, 3-cj)
	a = m.M
	b = m.StepsLeft
	cn = i4
y:
	m.G0 = r + 16
	if cn != 0 {
		goto f
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+12))
	m.StepsLeft = b - 1
	jb = m.T0[ja].(func(*base.Module, int32, int32, int32) int32)(m, i8, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 7
	if jb == 0 {
		goto aa
	}
	goto h
b1:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ck = 3
	cl = i5
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 15
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cl&fk)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ck+r+12))) = uint8(i6)
	cm = ck - 1
	fl = int32(uint32(cl)>>4) & fk
	if fl != 0 {
		ck = cm
		cl = fl
		goto b2
	}
	m.StepsLeft = b - 1
	i7 = Fn255(m, T, 25338920, 2, cm+r+13, 3-cm)
	a = m.M
	b = m.StepsLeft
	cn = i7
	goto y
bZ:
	if fb&67108864 != 0 {
		goto b1
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if 10 <= uint32(H) {
		goto b3
	}
	ce = 3
	cf = H
b4:
	if cf != 0 {
		goto b5
	}
	ff = H
b6:
	if ff == 0 {
		goto b7
	}
	cg = ce
b8:
	m.StepsLeft = b - 1
	i1 = Fn255(m, T, 1, 0, r+11+cg, 3-cg)
	a = m.M
	b = m.StepsLeft
	cn = i1
	goto y
b3:
	fc = 100
	fd = base.I32_div_u_s(H, fc)
	fe = 1
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32((H-fd*fc)&255<<(uint(fe)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(iZ)
	ce = fe
	cf = fd
	goto b4
b5:
	ff = 0
	goto b6
b7:
	fg = 1
	fh = ce - fg
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cf<<(uint(fg)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(fh+(r+11)))) = uint8(i0)
	cg = fh
	goto b8
b9:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cv = 3
	cw = jn
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 15
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cw&fv)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(cv+s+12))) = uint8(jo)
	cx = cv - 1
	fw = int32(uint32(cw)>>4) & fv
	if fw != 0 {
		cv = cx
		cw = fw
		goto ca
	}
	m.StepsLeft = b - 1
	jp = Fn255(m, l1, 25338920, 2, cx+s+13, 3-cx)
	a = m.M
	b = m.StepsLeft
	cy = jp
	goto q
Y:
	if fm&67108864 != 0 {
		goto b9
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if 10 <= uint32(I) {
		goto cb
	}
	cp = 3
	cq = I
cc:
	if cq != 0 {
		goto cd
	}
	fq = I
ce:
	if fq == 0 {
		goto cf
	}
	cr = cp
cg:
	m.StepsLeft = b - 1
	jj = Fn255(m, l1, 1, 0, s+11+cr, 3-cr)
	a = m.M
	b = m.StepsLeft
	cy = jj
	goto q
cb:
	fn = 100
	fo = base.I32_div_u_s(I, fn)
	fp = 1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32((I-fo*fn)&255<<(uint(fp)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(jh)
	cp = fp
	cq = fo
	goto cc
cd:
	fq = 0
	goto ce
cf:
	fr = 1
	fs = cp - fr
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cq<<(uint(fr)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(fs+(s+11)))) = uint8(ji)
	cr = fs
	goto cg
ab:
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	kc = *(*int64)(unsafe.Add(a, uint32(l1)))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(fx)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kc
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = kb
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	fy = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + fy
	U = c + 32
	jr = m.G0
	t = jr - fy
	m.G0 = t
	cz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fz = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if fz&33554432 == 0 {
		goto ch
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	cD = 3
	cE = jv
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = 15
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cE&fG)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(cD+t+7))) = uint8(jw)
	cF = cD - 1
	fH = int32(uint32(cE)>>4) & fG
	if fH != 0 {
		cD = cF
		cE = fH
		goto ci
	}
	m.StepsLeft = b - 1
	jx = Fn255(m, U, 25338920, 2, cF+t+8, 3-cF)
	a = m.M
	b = m.StepsLeft
	cJ = jx
z:
	m.G0 = t + 16
	if cJ != 0 {
		goto h
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+12))
	m.StepsLeft = b - 1
	jE = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, jB, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if jE == 0 {
		goto ae
	}
	L = fx
	goto g
cj:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	cG = 3
	cH = jy
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = 15
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(cH&fI)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(cG+t+12))) = uint8(jz)
	cI = cG - 1
	fJ = int32(uint32(cH)>>4) & fI
	if fJ != 0 {
		cG = cI
		cH = fJ
		goto ck
	}
	m.StepsLeft = b - 1
	jA = Fn255(m, U, 25338920, 2, cI+t+13, 3-cI)
	a = m.M
	b = m.StepsLeft
	cJ = jA
	goto z
ch:
	if fz&67108864 != 0 {
		goto cj
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if 10 <= uint32(J) {
		goto cl
	}
	cA = 3
	cB = J
cm:
	if cB != 0 {
		goto cn
	}
	fD = J
co:
	if fD == 0 {
		goto cp
	}
	cC = cA
cq:
	m.StepsLeft = b - 1
	ju = Fn255(m, U, 1, 0, t+11+cC, 3-cC)
	a = m.M
	b = m.StepsLeft
	cJ = ju
	goto z
cl:
	fA = 100
	fB = base.I32_div_u_s(J, fA)
	fC = 1
	js = int32(*(*uint16)(unsafe.Add(a, uint32((J-fB*fA)&255<<(uint(fC)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(js)
	cA = fC
	cB = fB
	goto cm
cn:
	fD = 0
	goto co
cp:
	fE = 1
	fF = cA - fE
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(cB<<(uint(fE)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(fF+(t+11)))) = uint8(jt)
	cC = fF
	goto cq
cr:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cR = 3
	cS = jQ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 15
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(cS&fT)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(cR+u+12))) = uint8(jR)
	cT = cR - 1
	fU = int32(uint32(cS)>>4) & fT
	if fU != 0 {
		cR = cT
		cS = fU
		goto cs
	}
	m.StepsLeft = b - 1
	jS = Fn255(m, l1, 25338920, 2, cT+u+13, 3-cT)
	a = m.M
	b = m.StepsLeft
	cU = jS
	goto r
ac:
	if fK&67108864 != 0 {
		goto cr
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if 10 <= uint32(K) {
		goto ct
	}
	cL = 3
	cM = K
cu:
	if cM != 0 {
		goto cv
	}
	fO = K
cw:
	if fO == 0 {
		goto cx
	}
	cN = cL
cy:
	m.StepsLeft = b - 1
	jM = Fn255(m, l1, 1, 0, u+11+cN, 3-cN)
	a = m.M
	b = m.StepsLeft
	cU = jM
	goto r
ct:
	fL = 100
	fM = base.I32_div_u_s(K, fL)
	fN = 1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32((K-fM*fL)&255<<(uint(fN)%32))+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(jK)
	cL = fN
	cM = fM
	goto cu
cv:
	fO = 0
	goto cw
cx:
	fP = 1
	fQ = cL - fP
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cM<<(uint(fP)%32))+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(fQ+(u+11)))) = uint8(jL)
	cN = fQ
	goto cy
}
func Fn1423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bn, c, h, ad, bo, bp, bq, ae, br, bs, bt, af, g, bu, u int32
	var bv, bw, bx, ag, ah, ai, by, bz, aj, ak, bA, al, am, n, an, i int32
	var ao, ap, aq, ar, k, bB, as, o, p, at, v, au, w, av, aw, x int32
	var bC, bD, ax, y, ay, z, az, A, aA, aB, bE, j, B, C, D, E int32
	var aC, aD, F, bF, aE, G, H, bG, aF, aG, aH, f, bH, aI, bI, bJ int32
	var bK, aJ, bL, bM, bN, bO, aK, bP, d, I, e, bQ, bR, bS, bT, aL int32
	var aM, J, bU, K, aN, L, aO, aP, aQ, N, aR, aS, aT, O, aU, P int32
	var Q, aV, bV, aW, aX, bW, bX, bY, aY, bZ, aZ, b0, b1, a0, a1, b2 int32
	var R, a2, a3, b3, a4, a5, S, b4, T, a6, U, a7, a8, a9, V, ba int32
	var bb, bc, W, bd, X, Y, be, b5, bf, bg, b6, b7, bh, b8, bi, b9 int32
	var q, l int32
	var bj, ca, bk, Z, cb, bl, cc, cd, ce, aa, ab, cf, cg, r, s, ch int64
	var t, ci, cj, bm, ck int64
	ac = 0
	bn = m.G0
	c = bn - 32
	m.G0 = c
	h = l0 & -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad == ac {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	ae = bq & 3
m:
	if ae != 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if bs&16 == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(bt-8)))
	if 2 <= uint64(bj) {
		goto n
	}
	af = l0 & -1048576
	g = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ca = *(*int64)(unsafe.Add(a, uint32(g)+3984))
	bk = 1
	Z = ca + bk
	*(*int64)(unsafe.Add(a, uint32(g)+3984)) = Z
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = bu - 16
	cb = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if cb == bk {
		goto o
	}
	ao = u
p:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = Z
	ap = 1
q:
	l = ap
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return l
e:
	aq = -2
	ar = l0 * -480352335
	if uint32(ar) <= 1 {
		goto r
	}
	k = ar & aq
s:
	if ad != 0 {
		goto t
	}
	as = h + 32
u:
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+1720))
	if p == 0 {
		goto v
	}
	bl = *(*int64)(unsafe.Add(a, uint32(o)+1712))
	at = base.I32_wrap_i64(bl) & 255
	v = int32(uint32(k) >> (uint(at) % 32))
	au = 2
	w = p + v<<(uint(au)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	av = 32 - at
	aw = p + int32(1)<<(uint(av)%32)<<(uint(au)%32) + v<<4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto w
	}
	if x&-2 != k {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bC != l0 {
		goto f
	}
	cd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	t = cd
g:
	G = base.I32_wrap_i64(int64(uint64(t) >> 32))
	H = base.I32_wrap_i64(t)
	if H == 0 {
		aF = G
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bG) < 2 {
		aG = H
		aH = G
		goto i
	}
	ci = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ci
	l = 1
	goto a
l:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	ae = bp
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bj
	l = 1
	goto a
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv&-1048576)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	ai = ah + 16
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(by) < uint32(ai) {
		goto x
	}
	al = ah
	am = ai
y:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = am
	i = al
z:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + 16
	ao = i
	goto p
c:
	n = 0
	m.StepsLeft = b - 1
	an = Fn3408(m, bw+996, 16, base.B2i32(ag != n), n)
	a = m.M
	b = m.StepsLeft
	if an == n {
		ap = n
		goto q
	}
	i = an
	goto z
x:
	m.StepsLeft = b - 1
	bz = Fn3680(m, g+5824)
	a = m.M
	b = m.StepsLeft
	if bz != 99 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	ak = aj + 16
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(bA) < uint32(ak) {
		goto c
	}
	al = aj
	am = ak
	goto y
r:
	k = aq
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if bH != 0 {
		goto A
	}
B:
	cj = *(*int64)(unsafe.Add(a, uint32(f)+3984))
	bm = cj + 1
	*(*int64)(unsafe.Add(a, uint32(f)+3984)) = bm
	*(*int64)(unsafe.Add(a, uint32(l1))) = bm
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN != 0 {
		goto C
	}
	aK = h + 32
D:
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	d = bP + 1712
	I = 0
	e = c + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bQ) < 2 {
		q = I
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 1 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a0 = 32 - b1
	a1 = int32(1) << (uint(a0) % 32)
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 != 0 {
		goto G
	}
	R = 0
H:
	if uint32(aZ+b0) < uint32(int32(uint32(R*3)>>2)) {
		goto b
	}
	a2 = 2
	if uint32(aZ) < uint32(int32(uint32(R)>>(uint(a2)%32))) {
		goto I
	}
	a3 = a1
J:
	m.StepsLeft = b - 1
	b3 = Fn2954(m, d, a3)
	a = m.M
	b = m.StepsLeft
	switch b3 - 1 {
	case 0:
		goto K
	case 1:
		q = I
		goto d
	default:
	}
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = b8
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = ck
	bi = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b9 + bi
	q = bi
d:
	l = q
	goto a
h:
	aG = 0
	aH = aF
	goto i
t:
	bB = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	as = bB & -4
	goto u
v:
	aF = 0
	goto h
w:
	cc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	t = cc
	goto g
f:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bD)
	ax = -1
	ce = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = p
	ay = v
	z = x
	az = w
	A = 1
	aA = ac
	aa = bl
	ab = ce
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = c + 8
	if aA != 0 {
		j = y
		B = aB
		r = aa
		s = ab
		C = 1
		goto j
	}
	if z == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = z | 1
	cg = *(*int64)(unsafe.Add(a, uint32(o)+1712))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+1720))
	j = bE
	B = c + 16
	r = cg
	s = ab
	C = 0
j:
	D = (ay + A) & int32(int64(ax<<(uint(av)%32))^int64(ax))
	E = j + D<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	if j != 0 {
		goto N
	}
	aC = 0
O:
	aD = j + aC<<2 + D<<4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto P
	}
	aE = B
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	ch = *(*int64)(unsafe.Add(a, uint32(aE)))
	t = ch
	goto g
M:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	j = y
	B = aB
	r = aa
	s = cf
	C = 1
	goto j
N:
	aC = int32(1) << (uint(32-base.I32_wrap_i64(r)&255) % 32)
	goto O
k:
	y = j
	ay = D
	z = F
	az = E
	A = A + 1
	aA = C
	aa = r
	ab = s
	goto L
P:
	if F&-2 != k {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF != l0 {
		goto k
	}
	aE = c + 16
	goto Q
A:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if aI == bI {
		goto R
	}
	aJ = aI
S:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bL+aJ<<2))) = l0
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = bM + 1
	goto B
R:
	m.StepsLeft = b - 1
	bJ = Fn11123(m, f+6624, 1, 16)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		l = 0
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	aJ = bK
	goto S
C:
	bO = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	aK = bO & -4
	goto D
E:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	bT = Fn2954(m, d, int32(1)<<(uint(32-bS)%32))
	a = m.M
	b = m.StepsLeft
	if bT == 2 {
		q = I
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aM = 32 - aL
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(uint32(bU) >> (uint(aL) % 32))
	aN = 2
	L = J + K<<(uint(aN)%32)
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aO) < uint32(aN) {
		goto T
	}
	aQ = -1
	N = 1
	aR = L
	aS = K
	aT = aO
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT | O
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = (N + aS) & int32(int64(aQ<<(uint(aM)%32))^int64(aQ))
	Q = aU + P<<2
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(O) < uint32(aV) {
		N = N + O
		aR = Q
		aS = P
		aT = aV
		goto U
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aW = Q
	aX = aU + int32(1)<<(uint(32-bV)%32)<<2 + P<<4
V:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	goto b
T:
	if J != 0 {
		goto W
	}
	aP = 0
X:
	aW = L
	aX = J + aP<<2 + K<<4
	goto V
W:
	aP = int32(1) << (uint(aM) % 32)
	goto X
F:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bY - aY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ | aY
	goto b
G:
	R = a1
	goto H
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a5 = 32 - a4
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = int32(uint32(b4) >> (uint(a4) % 32))
	a6 = 2
	U = S + T<<(uint(a6)%32)
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a7) < uint32(a6) {
		goto Y
	}
	a9 = -1
	V = 1
	ba = U
	bb = T
	bc = a7
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc | W
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = (V + bb) & int32(int64(a9<<(uint(a5)%32))^int64(a9))
	Y = bd + X<<2
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(W) < uint32(be) {
		V = V + W
		ba = Y
		bb = X
		bc = be
		goto Z
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bf = Y
	bg = bd + int32(1)<<(uint(32-b5)%32)<<2 + X<<4
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	goto b
I:
	a3 = a2 << (uint(a0) % 32)
	goto J
Y:
	if S != 0 {
		goto ab
	}
	a8 = 0
ac:
	bf = U
	bg = S + a8<<2 + T<<4
	goto aa
ab:
	a8 = int32(1) << (uint(a5) % 32)
	goto ac
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, c, y, as, bR, bS, bT, bU, bV, j, at, bW, au, bX, bY, bZ int32
	var b0, b1, b2, e, L, b3, av, b4, aw, ax, b5, b6, ay, az, b7, b8 int32
	var l, h, b9, ca, cb, aA, cc, cd, ce, cf, k, cg, N, ch, aB, O int32
	var aC, ci, aD, cj, ck, cl, cm, n, d, z, o, i, aE, cn, co, aF int32
	var aG, cp, cq, aH, aI, cr, cs, ct, A, cu, aJ, cv, cw, aK, aL, cx int32
	var cy, aM, p, cz, q, cA, f, aN, aO, cB, cC, P, B, aP, cD, aQ int32
	var aR, C, cE, aS, aT, aU, aV, Q, R, S, T, U, cF, V, D, cG int32
	var W, X, aW, aX, aY, cH, aZ, a0, cI, a1, cJ, a2, cK, a3, a4, cL int32
	var cM, r, cN, g, a5, a6, cO, cP, Y, E, a7, cQ, a8, a9, F, cR int32
	var ba, bb, bc, bd, Z, aa, ab, ac, ad, cS, ae, G, cT, af, ag, be int32
	var s, ah, cU, cV, bf, bg, bh, cW, cX, bi, cY, cZ, bj, c0, c1, bk int32
	var c2, c3, c4, c5, ai, c6, c7, bl, c8, bm, c9, bn, bo, da, db, bp int32
	var dc, dd, bq, de, df, dg, dh, aj, di, dj, br, dk int32
	var v, dl, t, H, I, w, bs, dm, bt, bu, ak, bv, bw, dn, do, bx int64
	var by, al, bz, bA, am, dp, dq, bB, bC, x, bD, bE, an, bF, bG, dr int64
	var ds, bH, bI, ao, bJ, bK, J, u, bL int64
	var ap, bM, bN, dt, bO, du, bP, aq, ar float64
	_, _, _, _, _, _ = cG, cT, c6, c8, di, dk
	bQ = m.G0
	c = bQ - 80
	m.G0 = c
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v&-4294967296 != -498216206336 {
		t = v
		goto d
	}
	y = base.I32_wrap_i64(v)
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 25361976 {
		goto t
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if bT&48 != 0 {
		t = v
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if bV != 25437567 {
		t = v
		goto d
	}
	j = y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bW&48 != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bX != 25437567 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+672))
	b0 = *(*int32)(unsafe.Add(a, uint32(at)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if bZ == b1 {
		goto x
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+9)))
	if b2 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	L = e & -1048576
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b3 != 0 {
		l = e
		goto b
	}
	av = L - -64
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(e)>>6)&16380-256)))))
	aw = int32(uint32(e) >> 3)
	if int32(uint32(b4)>>(uint(aw)%32))&1 != 0 {
		l = e
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)+32))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if b5 != 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if b6 == 1 {
		l = e
		goto b
	}
	ay = 1
	az = aw&131071 + ay
	b7 = 0
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(az)>>3)&32764-256)))))
	if int32(uint32(b8)>>(uint(az)%32))&ay == b7 {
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
		goto z
	}
A:
	if h == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == 25361976 {
		N = h
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = dl
d:
	if 18446743528248705024 <= uint64(t) {
		goto C
	}
	aA = 0
D:
	switch aA {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto E
	case 6:
		goto F
	case 8:
		goto G
	case 10:
		goto H
	case 12:
		goto I
	case 13:
		goto J
	case 14:
		goto K
	case 15:
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c9 = m.G1
	bn = 40
	*(*int32)(unsafe.Add(a, uint32(c9+bn))) = bm
	bo = 8530192
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da+bn)))
	m.StepsLeft = b - 1
	bp = Fn927(m, db)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	if dc < 0 {
		goto M
	}
	m.StepsLeft = b - 1
	dd = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bq = dd
N:
	de = *(*int32)(unsafe.Add(a, _consts[15]))
	df = *(*int32)(unsafe.Add(a, _consts[16]))
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if dg == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	dh = Fn1018(m, bo)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	di = Fn985(m, bo, dh, 1, aj)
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
O:
	m.StepsLeft = b - 1
	dj = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	br = 25925896
	m.StepsLeft = b - 1
	dk = Fn985(m, bp, dj, 1, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = df
	*(*int32)(unsafe.Add(a, _consts[15])) = de
	if base.B2i32(bq == 0) == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bi = 8530256
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+40)))
	m.StepsLeft = b - 1
	bj = Fn927(m, cZ)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c0 < 0 {
		goto R
	}
	m.StepsLeft = b - 1
	c1 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bk = c1
S:
	c2 = *(*int32)(unsafe.Add(a, _consts[15]))
	c3 = *(*int32)(unsafe.Add(a, _consts[16]))
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if c4 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	c5 = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	ai = 25925896
	m.StepsLeft = b - 1
	c6 = Fn985(m, bi, c5, 1, ai)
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
T:
	m.StepsLeft = b - 1
	c7 = Fn1018(m, bj)
	a = m.M
	b = m.StepsLeft
	bl = 25925896
	m.StepsLeft = b - 1
	c8 = Fn985(m, bj, c7, 1, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = c3
	*(*int32)(unsafe.Add(a, _consts[15])) = c2
	if base.B2i32(bk == 0) == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(cX+40))) = a5
	goto l
X:
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(cW+40))) = aN
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	m.G0 = c + 80
	m.StepsLeft = b
	return bf
j:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 12
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	aB = 16
	ap = *(*float64)(unsafe.Add(a, uint32(N+aB)))
	if l1 != 0 {
		goto Y
	}
	O = 8637704
Z:
	H = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(H) <= 18446743536838639615 {
		goto aa
	}
	aC = 0
	m.StepsLeft = b - 1
	ci = Fn1672(m, l0, O, c+48)
	a = m.M
	b = m.StepsLeft
	if ci == aC {
		ah = aC
		goto n
	}
ab:
	if uint32(l1) < 2 {
		goto o
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(I) <= 18446743536838639615 {
		goto ac
	}
	aD = 0
	m.StepsLeft = b - 1
	cj = Fn1672(m, l0, l2+24, c+40)
	a = m.M
	b = m.StepsLeft
	if cj == aD {
		ah = aD
		goto n
	}
o:
	if base.F64_ne(ap, ap) != 0 {
		goto ad
	}
	w = base.I64_trunc_sat_f64_s(ap)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	n = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto ae
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto af
	}
	aH = z + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aI == 0 {
		goto ag
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ct = Fn1015(m, cr, cs)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		goto ah
	}
	aK = aH
ai:
	aL = aK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = cy - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM == 0 {
		goto aj
	}
ak:
	p = cx
al:
	if p != 0 {
		goto am
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aN = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto X
	}
	aO = f + 24
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cB != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 658
	do = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = do
	bx = 1000
	by = base.I64_div_s(w, bx)
	al = (w-by*bx)>>63 + by
	if al < -8640000000000 {
		goto ap
	}
	bz = al
aq:
	if 8640000000000 < al {
		goto ar
	}
	bA = bz
as:
	m.StepsLeft = b - 1
	cC = Fn6465(m, aO, f+112, bA, c+8)
	a = m.M
	b = m.StepsLeft
	P = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = B & 128
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = B & 15
	if aQ == P {
		R = P
		S = P
		goto f
	}
	aR = m.G1
	C = aR + 52
	cE = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cE != aS&1073741823 {
		W = 63
		goto g
	}
	if B&3 != 1 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aT == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT - 1
	X = 0
at:
	if X != 0 {
		bm = X
		goto k
	}
	aW = cC
au:
	am = base.I64_extend_i32_s(aW) + w
	if 2 <= uint32(l1) {
		goto av
	}
	dq = base.I64_div_u_s(am+46387767571200000, int64(86400000))
	aZ = 3
	a0 = base.I32_wrap_i64(dq)<<2 | aZ
	cI = base.I32_rem_u_s(a0, int32(146097))
	a1 = cI | aZ
	cJ = base.I32_div_u_s(a1*2939745, int32(11758980))
	a2 = 2141
	cK = base.I32_div_u_s((cJ*a2+1305)&65535, a2)
	a3 = a0
	a4 = a1
	bO = base.F64_convert_i32_u(cK + 1)
aw:
	bB = base.I64_extend_i32_u(a4) * 2939745
	cL = base.I32_div_u_s(a3, int32(146097))
	du = *(*float64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	bP = Fn1377(m, base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(bB)>>32))+cL*100+base.B2i32(3598247879 < uint32(base.I32_wrap_i64(bB)))-1468000), du, bO)
	a = m.M
	b = m.StepsLeft
	bC = base.I64_rem_s(am, int64(86400000))
	if uint64(base.I64_reinterpret_f64(bP)&9223372036854775807) < 9218868437227405312 {
		goto ax
	}
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
ay:
	if base.F64_lt(base.F64_abs(aq), float64(8.6400000864e+15)) != 0 {
		goto az
	}
	J = int64(-9223372036854775807 - 1)
aA:
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = u
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = u
	*(*int64)(unsafe.Add(a, uint32(s+56))) = u
	*(*int64)(unsafe.Add(a, uint32(s+48))) = u
	*(*int64)(unsafe.Add(a, uint32(s+40))) = u
	*(*int64)(unsafe.Add(a, uint32(s+32))) = u
	bL = J >> 63
	if 8640000000000000 < uint64(J^bL-bL) {
		goto aB
	}
	ar = base.F64_convert_i64_s(J)
aC:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = ar
	*(*float64)(unsafe.Add(a, uint32(l2))) = ar
aD:
	ah = 1
n:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bf = ah
	bg = cU
	bh = cV
	goto m
q:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	bf = 0
	bg = cg
	bh = l0 + 12
	goto m
t:
	N = y
	goto j
v:
	h = j
	goto c
w:
	h = j
	goto c
x:
	h = j
	goto c
y:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
z:
	if j != h {
		j = h
		goto u
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8488340
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto q
G:
	k = 8477382
	goto a
H:
	k = 8534366
	goto a
I:
	cc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	k = cf
	goto a
J:
	k = 8411591
	goto a
L:
	k = 8479425
	goto a
K:
	k = 8493787
	goto a
E:
	k = 8480040
	goto a
F:
	k = 8529440
	goto a
C:
	aA = base.I32_wrap_i64(int64(uint64(t)>>32)) & 15
	goto D
Y:
	O = l2 + aB
	goto Z
aa:
	if uint64(H) < 18446743528248705024 {
		goto aE
	}
	bM = base.F64_convert_i32_s(base.I32_wrap_i64(H))
aF:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bM
	goto ab
aE:
	bM = base.F64_reinterpret_i64(H)
	goto aF
ac:
	if uint64(I) < 18446743528248705024 {
		goto aG
	}
	bN = base.F64_convert_i32_s(base.I32_wrap_i64(I))
aH:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bN
	goto o
aG:
	bN = base.F64_reinterpret_i64(I)
	goto aH
ad:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto aD
ae:
	p = 0
	goto al
ag:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 3
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bs
	dm = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dm
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bs
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = co - aE
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF == 0 {
		goto aJ
	}
aK:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aG == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cp = Fn6462(m, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cq != 0 {
		goto e
	}
aL:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto aL
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aK
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 3
	A = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if A == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = cu - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
r:
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cv + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = cw
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ak
am:
	cz = m.G0
	q = cz - 32
	m.G0 = q
	bt = 1000
	bu = base.I64_div_s(w, bt)
	ak = (w-bu*bt)>>63 + bu
	if ak < -8640000000000 {
		goto aM
	}
	bv = ak
aN:
	if 8640000000000 < ak {
		goto aO
	}
	bw = bv
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	dn = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dn
	m.StepsLeft = b - 1
	cA = Fn6465(m, p, p+88, bw, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	aW = cA
	goto au
aM:
	bv = -8639999913600
	goto aN
aO:
	bw = 8640000000000
	goto aP
an:
	m.StepsLeft = b - 1
	Fn6461(m, aO)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	bz = -8639999913600
	goto aq
ar:
	bA = 8640000000000
	goto as
g:
	X = W
	goto at
f:
	T = f + 4
aQ:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	cF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(U), base.Ui32(R)))
	if U != cF {
		goto aQ
	}
	V = 0
	if base.B2i32(aQ == V)|base.B2i32(aP == V) == V {
		goto aR
	}
aS:
	D = 0
	if base.B2i32(cD == D)&base.B2i32(D <= U) != 0 {
		W = D
		goto g
	}
	cG = base.AtomicNotify(m, T, int32(0), int32(1))
	W = D
	goto g
p:
	if aP != 0 {
		goto aT
	}
aU:
	aU = aS << 1 & (B << 29) >> 31 & 2147483647
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q
	if Q == aR+124 {
		R = aU
		S = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q-4))) = aV
	R = aU
	S = C
	goto f
aT:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = f + 16
	goto aU
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 0
	goto aS
av:
	dp = base.I64_div_u_s(am+46387767571200000, int64(86400000))
	aX = 3
	aY = base.I32_wrap_i64(dp)<<2 | aX
	cH = base.I32_rem_u_s(aY, int32(146097))
	dt = *(*float64)(unsafe.Add(a, uint32(c)+40))
	a3 = aY
	a4 = cH | aX
	bO = dt
	goto aw
ax:
	aq = base.F64_add(base.F64_mul(bP, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(bC>>63)&86400000+base.I32_wrap_i64(bC)))
	goto ay
az:
	x = base.I64_trunc_sat_f64_s(aq)
	if p != 0 {
		goto aV
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	a5 = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto W
	}
	a6 = g + 24
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cO != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 657
	ds = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = ds
	bH = 1000
	bI = base.I64_div_s(x, bH)
	ao = (x-bI*bH)>>63 + bI
	if ao < -8640000000000 {
		goto aY
	}
	bJ = ao
aZ:
	if 8640000000000 < ao {
		goto a0
	}
	bK = bJ
a1:
	m.StepsLeft = b - 1
	cP = Fn6465(m, a6, g+72, bK, c)
	a = m.M
	b = m.StepsLeft
	Y = 0
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = E & 128
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = E & 15
	if a8 == Y {
		aa = Y
		ab = Y
		goto h
	}
	a9 = m.G1
	F = a9 + 52
	cR = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cR != ba&1073741823 {
		af = 63
		goto i
	}
	if E&3 != 1 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bb == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bb - 1
	ag = 0
a2:
	if ag != 0 {
		bm = ag
		goto k
	}
	be = cP
a3:
	J = x - base.I64_extend_i32_s(be)
	goto aA
aV:
	cM = m.G0
	r = cM - 32
	m.G0 = r
	bD = 1000
	bE = base.I64_div_s(x, bD)
	an = (x-bE*bD)>>63 + bE
	if an < -8640000000000 {
		goto a4
	}
	bF = an
a5:
	if 8640000000000 < an {
		goto a6
	}
	bG = bF
a7:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	dr = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dr
	m.StepsLeft = b - 1
	cN = Fn6465(m, p, p+48, bG, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	be = cN
	goto a3
a4:
	bF = -8639999913600
	goto a5
a6:
	bG = 8640000000000
	goto a7
aW:
	m.StepsLeft = b - 1
	Fn6461(m, a6)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	bJ = -8639999913600
	goto aZ
a0:
	bK = 8640000000000
	goto a1
i:
	ag = af
	goto a2
h:
	ac = g + 4
a8:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(ad), base.Ui32(aa)))
	if ad != cS {
		goto a8
	}
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(a7 == ae) == ae {
		goto a9
	}
ba:
	G = 0
	if base.B2i32(cQ == G)&base.B2i32(G <= ad) != 0 {
		af = G
		goto i
	}
	cT = base.AtomicNotify(m, ac, int32(0), int32(1))
	af = G
	goto i
s:
	if a7 != 0 {
		goto bb
	}
bc:
	bc = ba << 1 & (E << 29) >> 31 & 2147483647
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	if Z == a9+124 {
		aa = bc
		ab = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = bd
	aa = bc
	ab = F
	goto h
bb:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = g + 16
	goto bc
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = 0
	goto ba
aB:
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aC
R:
	bk = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto V
M:
	bq = 0
	goto N
P:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, b, r, Q, aH, R, aI, S, T, U, i, aJ, V, aK, e, W int32
	var y, aL, d, aM, X, aN, z, Y, A, aO, j, k, aP, f, s, aQ int32
	var Z, aa, B, aR, ab, ac, aS, ad, ae, C, aT, af, ag, D, t, ah int32
	var E, ai, F, aU, l, aV, aW, G, aj, H, aX, g, u, aY, ak, h int32
	var v, aZ, al, am, I, a0, an, ao, a1, ap, aq, J, a2, ar, as, n int32
	var at, au, av, aw, a3, o, ax, a4, ay, az, aA, aB, aC, a5, a6, a7 int32
	var a8, aD, aE, a9, ba, bb, K, bc, bd, be, bf, w, bg, bh, bi, bj int32
	var bk, bl, L, N, O int32
	var aF, p, q, bm, x, P, bn, bo int64
	aG = m.G0
	b = aG - 112
	m.G0 = b
	if l1 != 0 {
		goto n
	}
	r = 8637704
o:
	aF = *(*int64)(unsafe.Add(a, uint32(r)))
	if aF&-4294967296 != -498216206336 {
		goto p
	}
	S = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = base.I32_wrap_i64(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if T == 0 {
		goto q
	}
	i = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	if uint32(l1) <= 1 {
		goto r
	}
	V = l2 + 24
s:
	p = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	e = b + 76
	W = b + 88
	q = p & -4294967296
	if q <= -489626271745 {
		goto t
	}
	if q == -485331304448 {
		goto u
	}
	if q != -489626271744 {
		goto c
	}
	G = base.I32_wrap_i64(p)
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj&8 == 0 {
		goto v
	}
	g = G
	u = aj
w:
	if u&512 == 0 {
		o = g
		goto b
	}
	if u&2048 != 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak&64 != 0 {
		goto y
	}
	h = aY
z:
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak&1024 != 0 {
		goto A
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ap = (a1 + 208) & 255
	if uint32(v) < 2 {
		n = ap
		goto d
	}
	aq = ap
	J = h + 2
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ar = aq*10 + (a2+208)&255
	as = J + 2
	if uint32(as) < uint32(h+v<<1) {
		aq = ar
		J = as
		goto B
	}
	n = ar
d:
	if n < 0 {
		o = g
		goto b
	}
	at = n
C:
	au = 1
	o = at<<(uint(au)%32) | au
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
g:
	ax = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if 3 < uint32(l1) {
		goto D
	}
	ay = r
E:
	bn = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	az = b + 48
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if uint32(l1) <= 2 {
		goto F
	}
	aA = l2 + 32
G:
	bo = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	aB = b + 32
	aC = b + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	aD = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if aD == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if aE == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	a9 = m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, ax, e, aB, aC, b+44)
	a = m.M
	c = m.StepsLeft
	if a9 != 0 {
		goto i
	}
	K = 0
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	w = K
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = w
	N = bl
	O = bk
k:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	m.G0 = b + 112
	m.StepsLeft = c
	return L
n:
	r = l2 + 16
	goto o
p:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	m.StepsLeft = c - 1
	aH = Fn6542(m, l0, r, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8424115
	*(*int32)(unsafe.Add(a, uint32(b))) = 8537657
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if R != 0 {
		goto H
	}
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	L = Q
	N = aI
	O = l0 + 12
	goto k
H:
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	goto I
q:
	L = 0
	N = U
	O = S
	goto k
r:
	V = 8637704
	goto s
u:
	o = base.I32_wrap_i64(p) | 4
	goto b
c:
	m.StepsLeft = c - 1
	a3 = Fn6727(m, l0, W, e)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto g
	}
	w = 0
	goto e
J:
	av = base.I32_wrap_i64(p)
	if av < 0 {
		goto c
	}
	aw = 1
	o = av<<(uint(aw)%32) | aw
	goto b
t:
	if q == -541165879296 {
		goto J
	}
	if q != -498216206336 {
		goto c
	}
	y = 0
	aL = m.G0
	d = aL - 16
	m.G0 = d
	bm = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	X = d + 8
	m.StepsLeft = c - 1
	aN = Fn6869(m, l0, 3, X)
	a = m.M
	c = m.StepsLeft
	if aN == y {
		l = y
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(d)+8))
	P = x & -4294967296
	if P != -541165879296 {
		goto K
	}
	ai = base.I32_wrap_i64(x)
	if ai < 0 {
		goto l
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai<<(uint(F)%32) | F
	l = F
a:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	m.G0 = d + 16
	if l != 0 {
		goto g
	}
	w = 0
	goto e
l:
	m.StepsLeft = c - 1
	aU = Fn6727(m, l0, X, e)
	a = m.M
	c = m.StepsLeft
	l = aU
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_wrap_i64(x) | 4
	l = 1
	goto a
K:
	if P == -485331304448 {
		goto L
	}
	if P != -489626271744 {
		goto l
	}
	z = base.I32_wrap_i64(x)
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y&8 == 0 {
		goto M
	}
	j = Y
	k = z
N:
	if j&512 == 0 {
		E = k
		goto m
	}
	if j&2048 != 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j&64 != 0 {
		goto P
	}
	f = aP
Q:
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j&1024 != 0 {
		goto R
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ad = (aS + 208) & 255
	if uint32(s) < 2 {
		t = ad
		goto f
	}
	ae = ad
	C = f + 2
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	af = ae*10 + (aT+208)&255
	ag = C + 2
	if uint32(ag) < uint32(f+s<<1) {
		ae = af
		C = ag
		goto S
	}
	D = af
T:
	if D < 0 {
		E = k
		goto m
	}
	t = D
f:
	ah = 1
	E = t<<(uint(ah)%32) | ah
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	l = 1
	goto a
M:
	m.StepsLeft = c - 1
	A = Fn6706(m, l0, z)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		l = y
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	j = aO
	k = A
	goto N
O:
	t = int32(uint32(j) >> 16)
	goto f
P:
	f = k + 8
	goto Q
R:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = (aQ - 48) & 255
	if uint32(s) < 2 {
		t = Z
		goto f
	}
	aa = Z
	B = f + 1
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ab = aa*10 + (aR-48)&255
	ac = B + 1
	if uint32(ac) < uint32(f+s) {
		aa = ab
		B = ac
		goto U
	}
	D = ab
	goto T
v:
	m.StepsLeft = c - 1
	H = Fn6706(m, l0, G)
	a = m.M
	c = m.StepsLeft
	if H != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(H)))
		g = H
		u = aX
		goto w
	}
	w = 0
	goto e
x:
	at = int32(uint32(u) >> 16)
	goto C
y:
	h = g + 8
	goto z
A:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	al = (aZ - 48) & 255
	if uint32(v) < 2 {
		n = al
		goto d
	}
	am = al
	I = h + 1
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	an = am*10 + (a0-48)&255
	ao = I + 1
	if uint32(ao) < uint32(h+v) {
		am = an
		I = ao
		goto V
	}
	n = an
	goto d
D:
	ay = l2 + 40
	goto E
F:
	aA = 8637704
	goto G
i:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(bb == 0)) | -515396075520
	K = 1
	goto j
h:
	m.StepsLeft = c - 1
	ba = Fn7013(m, l0, ax, e, aB, aC, b+44)
	a = m.M
	c = m.StepsLeft
	if ba != 0 {
		goto i
	}
	K = 0
	goto j
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, K, aj, ak, al, k, l, am, x, h, n, y, bc, an, L int32
	var ao, ap, bd, aq, i, be, bf, bg, ar, bh, as, z, N, O, P, Q int32
	var at, bi, bj, au, av, bk, bl, bm, aw, bn, ax, ay, az, j, R, bo int32
	var aA, S, T, q, bp, bq, br, aB, bs, aC, U, aD, aE, V, W, X int32
	var Y, aF, bt, bu, aG, aH, bv, bw, bx, aI, by, aJ, r, A, aK, bz int32
	var s, o, aL, p, bA, bB, bC, aM, bD, aN, aO, bE, aP, aQ, bF, aR int32
	var bG, Z, B, aS, aa, bH, aT, ab, aU, aV, ac, aW, aX, t, bI, aY int32
	var bJ, bK, bL, u, bM, g, bN, bO, aZ, v, bP, a0, bQ, a1, C, ad int32
	var bR, a2, ae, af, ag, a3, bS, bT, a4, bU, a5, bV, a6, d, e, f int32
	var a7, bW, bX, bY, a8, bZ, b0, a9, ba, D, bb, b1, E, b2, b3, F int32
	var b4, b5, G, b6, b7, H, b8, b9, I, ca, ah, ai, cb, J, cc int32
	var cd, ce int64
	w = m.G0
	b = w + -64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 17179869184
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ce
	al = w + -16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	if l1 == 0 {
		D = 1
		goto c
	}
	k = w + -28
	l = l1
	am = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == n {
		goto k
	}
	if uint32(n) <= uint32(x) {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = ay + x*12
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(am) < uint32(j) {
		goto m
	}
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(aK) <= uint32(r) {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	o = bz + r*12
	if s == n {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(aO) <= uint32(s) {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = bE + s*12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aQ) < uint32(bF) {
		goto r
	}
	u = aQ
s:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == u {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = base.B2i32(uint32(g) <= uint32(bN)) | base.B2i32(uint32(bO) < uint32(g))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	if uint32(g) <= uint32(u) {
		goto t
	}
	if aZ == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(g) <= uint32(bU) {
		goto v
	}
	a5 = 0
w:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bV) < uint32(g) {
		goto x
	}
	a6 = 0
y:
	d = u
	e = a6
	f = v
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 == bW {
		goto z
	}
	a8 = a7
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(bZ+a8<<3))) = base.I64_extend_i32_u(f)&65535 | (base.I64_extend_i32_u(e)<<16 | base.I64_extend_i32_u(d)<<32)
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b0 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != ba {
		l = ba
		am = a9
		goto j
	}
	D = base.B2i32(d == l1)
c:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if al != bb {
		goto B
	}
C:
	m.G0 = b - -64
	m.StepsLeft = c
	return D
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = 1
	m.StepsLeft = c - 1
	Fn2214(m, aj, aj+K*12, base.I32_clz(K)<<(uint(ak)%32)^62, ak)
	a = m.M
	c = m.StepsLeft
	goto i
d:
	cb = m.G0
	J = cb - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	m.StepsLeft = c - 1
	cc = Fn10873(m, 8584077, J)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cc
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b9 = m.G0
	I = b9 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	m.StepsLeft = c - 1
	ca = Fn10873(m, 8584077, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ca
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b7 = m.G0
	H = b7 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	m.StepsLeft = c - 1
	b8 = Fn10873(m, 8584077, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = b8
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b5 = m.G0
	G = b5 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G))) = S
	m.StepsLeft = c - 1
	b6 = Fn10873(m, 8584077, G)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = b6
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b3 = m.G0
	F = b3 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	m.StepsLeft = c - 1
	b4 = Fn10873(m, 8584077, F)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = b4
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b1 = m.G0
	E = b1 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(E))) = L
	m.StepsLeft = c - 1
	b2 = Fn10873(m, 8584077, E)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = b2
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 0 {
		goto F
	}
	av = 11
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(l) <= uint32(bk) {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bl) < uint32(l) {
		goto e
	}
	d = l
	e = 1
	f = av
	goto a
F:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = bc + y<<2
	L = *(*int32)(unsafe.Add(a, uint32(an-4)))
	ao = y - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ap) <= uint32(L) {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = bd + L*12
	i = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(be) < uint32(i) {
		goto G
	}
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(i) <= uint32(bg) {
		goto I
	}
	ar = 0
J:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bh) < uint32(i) {
		goto K
	}
	as = 0
L:
	z = as
M:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+8)))
	if ao == 0 {
		d = i
		e = z
		f = N
		goto a
	}
	O = an - 8
	P = y - 2
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(at) <= uint32(Q) {
		ah = Q
		ai = at
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+Q*12)+4))
	if bj != i {
		d = i
		e = z
		f = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	au = P - 1
	if au != -1 {
		O = O - 4
		P = au
		goto N
	}
	d = i
	e = z
	f = N
	goto a
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(i) <= uint32(bf) {
		z = 1
		goto M
	}
	goto H
I:
	ar = 2
	goto J
K:
	as = ar
	goto L
e:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(l) <= uint32(bm) {
		goto O
	}
	aw = 0
P:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bn) < uint32(l) {
		goto Q
	}
	ax = 0
R:
	d = l
	e = ax
	f = av
	goto a
O:
	aw = 2
	goto P
Q:
	ax = aw
	goto R
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R != 0 {
		goto S
	}
	aH = 11
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(j) <= uint32(bv) {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bw) < uint32(j) {
		goto f
	}
	d = j
	e = 1
	f = aH
	goto a
S:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = bo + R<<2 - 4
	S = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(n) <= uint32(S) {
		goto D
	}
	T = ay + S*12
	q = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bp) < uint32(q) {
		goto T
	}
U:
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(q) <= uint32(br) {
		goto V
	}
	aB = 0
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bs) < uint32(q) {
		goto X
	}
	aC = 0
Y:
	U = aC
Z:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(T)+8)))
	if uint32(j) < uint32(q) {
		goto aa
	}
	aE = T + 4
ab:
	V = *(*int32)(unsafe.Add(a, uint32(aE)))
	W = aA
	X = R - 1
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aF) <= uint32(Y) {
		ah = Y
		ai = aF
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+Y*12)+4))
	if bu != V {
		d = V
		e = U
		f = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	aG = X - 1
	if aG != -1 {
		W = W - 4
		X = aG
		goto ac
	}
	d = V
	e = U
	f = aD
	goto a
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(q) <= uint32(bq) {
		U = 1
		goto Z
	}
	goto U
V:
	aB = 2
	goto W
X:
	aC = aB
	goto Y
aa:
	aE = az
	goto ab
f:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(j) <= uint32(bx) {
		goto ad
	}
	aI = 0
ae:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(by) < uint32(j) {
		goto af
	}
	aJ = 0
ag:
	d = j
	e = aJ
	f = aH
	goto a
ad:
	aI = 2
	goto ae
af:
	aJ = aI
	goto ag
p:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(p) <= uint32(bA) {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if !(uint32(bB) < uint32(p)) {
		d = p
		e = 1
		f = aL
		goto a
	}
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(p) <= uint32(bC) {
		goto ai
	}
	aM = 0
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bD) < uint32(p) {
		goto ak
	}
	aN = 0
al:
	d = p
	e = aN
	f = aL
	goto a
ai:
	aM = 2
	goto aj
ak:
	aN = aM
	goto al
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aR == bG {
		goto am
	}
	aY = aR
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bJ+aY<<2))) = r
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK + 1
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	u = bL
	goto s
am:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != w+-16 {
		goto ao
	}
	aS = 0
	m.StepsLeft = c - 1
	aa = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if aa == aS {
		t = aS
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = bH << 2
	if aT != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	t = 1
b:
	if t == 0 {
		D = 0
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aY = bI
	goto an
g:
	aW = 0
	m.StepsLeft = c - 1
	aX = Fn1064(m, Z, ac<<2)
	a = m.M
	c = m.StepsLeft
	if aX == aW {
		t = aW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	t = 1
	goto b
ar:
	ab = 1
	aU = 3
	aV = B << (uint(aU) % 32)
	ac = B<<(uint(ab)%32) | base.B2i32(uint32(aU) < uint32(ab<<(uint(0-base.I32_clz(aV-ab))%32)-aV))
	goto g
ao:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if B == 0 {
		ac = 1
		goto g
	}
	if uint32(B) <= 268435455 {
		goto ar
	}
	t = 0
	goto b
ap:
	base.MemoryCopy(m, aa, Z, aT)
	goto aq
t:
	if aZ != 0 {
		goto as
	}
	C = 1
at:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 0 {
		goto au
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = bR + ad<<2 - 4
	af = ad - 1
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if uint32(a3) <= uint32(ag) {
		ah = ag
		ai = a3
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(a2)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+ag*12)+4))
	if g != bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	a4 = af - 1
	if a4 != -1 {
		ae = ae - 4
		af = a4
		goto av
	}
	d = g
	e = C
	f = v
	goto a
as:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(g) <= uint32(bP) {
		goto ax
	}
	a0 = 0
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bQ) < uint32(g) {
		goto az
	}
	a1 = 0
aA:
	C = a1
	goto at
ax:
	a0 = 2
	goto ay
az:
	a1 = a0
	goto aA
au:
	d = g
	e = C
	f = v
	goto a
aw:
	d = g
	e = C
	f = v
	goto a
u:
	d = u
	e = 1
	f = v
	goto a
v:
	a5 = 2
	goto w
x:
	a6 = a5
	goto y
z:
	m.StepsLeft = c - 1
	bX = Fn11094(m, l3, 3, 7, 4, 16, 128, 134217727)
	a = m.M
	c = m.StepsLeft
	if bX == 0 {
		D = 0
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a8 = bY
	goto A
B:
	m.StepsLeft = c - 1
	Fn1062(m, bb)
	a = m.M
	c = m.StepsLeft
	goto C
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bd, c, be, bf, bg, bh, bi, o, p, W, X, bj, bk, bl, d int32
	var bm, bn, l, Y, bo, v, w, Z, F, aa, ab, f, g, ac, bp, bq int32
	var br, bs, bt, bu, bv, ad, ae, af, ag, bw, bx, by, bz, bA, bB, ah int32
	var bC, bD, ai, aj, G, bE, bF, bG, ak, al, h, bH, am, bI, bJ, an int32
	var q, H, ao, x, y, bK, bL, ap, bM, I, bN, bO, bP, bQ, aq, ar int32
	var as, J, at, au, K, z, A, i, j, bR, av, bS, aw, bT, ax, bU int32
	var ay, bV, az, bW, aA, bX, aB, aC, aD, aE, aF, bY, bZ, b0, aG, b1 int32
	var aH, b2, aI, b3, aJ, aK, b4, aL, b5, aM, aN, aO, L, b6, b7, b8 int32
	var N, aP, aQ, aR, aS, k, b9, aT, ca, cb, aU, r, O, aV, B, C int32
	var cc, cd, aW, ce, P, cf, cg, ch, ci, aX, cj, Q, R, S, aY, t int32
	var ck, aZ, cl, e, cm, cn, co, cp, cq, cr, cs, ct, a0, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, a1, cF, a2, cG, a3, cH, cI, cJ int32
	var cK, a4, cL, a5, a6, n, cM, a7, cN, cO, a8, s, T, a9, D, E int32
	var cP, cQ, ba, cR, U, cS, cT, cU, cV, bb, bc int32
	var V, cW, cX int64
	u = 0
	bd = m.G0
	c = bd - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l1)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto h
	}
	bb = u
i:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if bc != 0 {
		goto j
	}
k:
	m.G0 = c + 96
	m.StepsLeft = b
	return bb
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	m.StepsLeft = b - 1
	o = m.T0[bi].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+87)) = p
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l2
	cW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cW
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	bj = X | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bk
	if W != 0 {
		goto l
	}
m:
	d = c + 40
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	bn = Fn6541(m, o, l2, 2, d, bm)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto n
	}
	a6 = u
o:
	n = c + 40
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+50)))
	if cM&4 == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if a7 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+50)))
	cO = cN & 251
	*(*uint8)(unsafe.Add(a, uint32(n)+50)) = uint8(cO)
c:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = a8
	s = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = a8
	if s != 0 {
		goto p
	}
q:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if cS&1 != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bb = a6
	goto i
l:
	cX = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	bl = X | 6
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(bl)
	goto m
n:
	l = o + 60
	Y = *(*int32)(unsafe.Add(a, uint32(o)+64))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if Y == bo {
		goto t
	}
	aZ = Y
u:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	e = cl + aZ*52
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	a0 = ct & 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	cv = a0 | cu&254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(cv)
	if a0 != 0 {
		goto v
	}
w:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cB
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	a1 = cD&-2 | cE&1
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(a1)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	a2 = a1&-3 | cF&2
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(a2)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	a3 = cG & 4
	cH = a3 | a2&251
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(cH)
	if a3 != 0 {
		goto x
	}
y:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+64))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = cK + a4
	a5 = a4
z:
	a6 = a5
	goto o
A:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(cL)
	a5 = 0
	goto z
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != 52 {
		goto B
	}
	Z = 0
	m.StepsLeft = b - 1
	F = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if F == Z {
		t = Z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aa == 0 {
		goto d
	}
	ab = 52
	f = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = f + F
	ac = f + 52
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f+56)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f+60)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f+68)))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f+72)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f+76)))
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bv
	ad = g + 28
	ae = f + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ag = af & 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bx = ag | bw&254
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bx)
	if ag != 0 {
		goto D
	}
E:
	bz = *(*int32)(unsafe.Add(a, uint32(f+84)))
	*(*int32)(unsafe.Add(a, uint32(g+32))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(f+88)))
	*(*int32)(unsafe.Add(a, uint32(g+36))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f+92)))
	*(*int32)(unsafe.Add(a, uint32(g+40))) = bB
	ah = f + 96
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+44))) = bC
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f+100))))
	*(*uint16)(unsafe.Add(a, uint32(g+48))) = uint16(bD)
	ai = g + 50
	aj = f + 102
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bF = G&7 | bE&248
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bF)
	if G&4 != 0 {
		goto F
	}
G:
	if uint32(f+104) < uint32(aa*ab+ab) {
		f = ac
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ak == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	h = al
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+50)))
	if bH&4 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if am == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+50)))
	bJ = bI & 251
	*(*uint8)(unsafe.Add(a, uint32(h)+50)) = uint8(bJ)
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = an
	q = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = an
	if q != 0 {
		goto I
	}
J:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if bN&1 != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	aq = h + 52
	if uint32(aq) < uint32(al+ak*52) {
		h = aq
		goto H
	}
d:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	t = ar
a:
	if t == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)+64))
	aZ = ck
	goto u
f:
	t = aY
	goto a
b:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	aY = 1
	goto f
M:
	J = 1
	at = 0
	au = w * 104
	K = w<<(uint(J)%32) | base.B2i32(51 < uint32(J<<(uint(at-base.I32_clz(au-J))%32)-au))
	m.StepsLeft = b - 1
	z = Fn1061(m, K*52)
	a = m.M
	b = m.StepsLeft
	if z == at {
		aY = 0
		goto f
	}
	A = u
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = z + A
	j = v + A
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	av = 4
	bS = *(*int32)(unsafe.Add(a, uint32(j+av)))
	*(*int32)(unsafe.Add(a, uint32(i+av))) = bS
	aw = 8
	bT = *(*int32)(unsafe.Add(a, uint32(j+aw)))
	*(*int32)(unsafe.Add(a, uint32(i+aw))) = bT
	ax = 12
	bU = *(*int32)(unsafe.Add(a, uint32(j+ax)))
	*(*int32)(unsafe.Add(a, uint32(i+ax))) = bU
	ay = 16
	bV = *(*int32)(unsafe.Add(a, uint32(j+ay)))
	*(*int32)(unsafe.Add(a, uint32(i+ay))) = bV
	az = 20
	bW = *(*int32)(unsafe.Add(a, uint32(j+az)))
	*(*int32)(unsafe.Add(a, uint32(i+az))) = bW
	aA = 24
	bX = *(*int32)(unsafe.Add(a, uint32(j+aA)))
	*(*int32)(unsafe.Add(a, uint32(i+aA))) = bX
	aB = 28
	aC = i + aB
	aD = j + aB
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = aE & 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bZ = aF | bY&254
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bZ)
	if aF != 0 {
		goto O
	}
P:
	aG = 32
	b1 = *(*int32)(unsafe.Add(a, uint32(j+aG)))
	*(*int32)(unsafe.Add(a, uint32(i+aG))) = b1
	aH = 36
	b2 = *(*int32)(unsafe.Add(a, uint32(j+aH)))
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b2
	aI = 40
	b3 = *(*int32)(unsafe.Add(a, uint32(j+aI)))
	*(*int32)(unsafe.Add(a, uint32(i+aI))) = b3
	aJ = 44
	aK = j + aJ
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+aJ))) = b4
	aL = 48
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(j+aL))))
	*(*uint16)(unsafe.Add(a, uint32(i+aL))) = uint16(b5)
	aM = 50
	aN = i + aM
	aO = j + aM
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	b7 = L&7 | b6&248
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(b7)
	if L&4 != 0 {
		goto Q
	}
R:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = 52
	aR = N + aP*aQ
	aS = A + aQ
	if uint32(v+aS) < uint32(aR) {
		A = aS
		goto N
	}
	if aP == 0 {
		goto S
	}
	k = N
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+50)))
	if b9&4 == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aT == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(k)+50)))
	cb = ca & 251
	*(*uint8)(unsafe.Add(a, uint32(k)+50)) = uint8(cb)
g:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aU
	r = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aU
	if r != 0 {
		goto U
	}
V:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if cf&1 != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	aX = k + 52
	if uint32(aX) < uint32(aR) {
		k = aX
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = cj
	R = K
	S = z
	goto b
Y:
	m.StepsLeft = b - 1
	as = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		Q = v
		R = 1
		S = as
		goto b
	}
	t = 0
	goto a
B:
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w == 0 {
		goto Y
	}
	if uint32(w) < 20648882 {
		goto M
	}
	t = 0
	goto a
D:
	by = af & 254
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(by)
	goto E
F:
	bG = G & 251
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bG)
	goto G
I:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ao != 0 {
		goto Z
	}
	I = H
aa:
	if q+12 != I {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto J
Z:
	x = H
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if y != 0 {
		goto ae
	}
af:
	ap = x + 4
	if uint32(ap) < uint32(H+ao<<2) {
		x = ap
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	I = bM
	goto aa
ae:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if bK&1 != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto ah
ab:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto ac
K:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	bQ = bP & 254
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(bQ)
	goto L
O:
	b0 = aE & 254
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(b0)
	goto P
Q:
	b8 = L & 251
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(b8)
	goto R
S:
	Q = N
	R = K
	S = z
	goto b
U:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aV != 0 {
		goto ai
	}
	P = O
aj:
	if r+12 != P {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto V
ai:
	B = O
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	if C != 0 {
		goto an
	}
ao:
	aW = B + 4
	if uint32(aW) < uint32(O+aV<<2) {
		B = aW
		goto am
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	P = ce
	goto aj
an:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	if cc&1 != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	goto aq
ak:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto al
W:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	ci = ch & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ci)
	goto X
v:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	cx = cw & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(cx)
	goto w
x:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	cJ = cI & 251
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(cJ)
	goto y
p:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a9 != 0 {
		goto ar
	}
	U = T
as:
	if s+12 != U {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto q
ar:
	D = T
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if E != 0 {
		goto aw
	}
ax:
	ba = D + 4
	if uint32(ba) < uint32(T+a9<<2) {
		D = ba
		goto av
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	U = cR
	goto as
aw:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+28)))
	if cP&1 != 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto az
at:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto au
r:
	cT = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	cV = cU & 254
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(cV)
	goto s
j:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[22])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(r&65535*12)+uint32(_consts[23])))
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
	br = Fn3351(m, u, an, 1)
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
	b5 = Fn2838(m, l0, S, l4, 1, S, S)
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
	b9 = Fn2867(m, l0, i, l1, f+8, aV)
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
	bv = Fn3351(m, u, f+47, 1)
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
	e = Fn2839(m, l0, base.B2i32(l5 != n), l4, 1, n, n)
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
	bz = Fn3351(m, u, aw, 1)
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
	aB = Fn2838(m, l0, x, l4, 1, x, x)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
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
	bZ = Fn3351(m, u, aM, 1)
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
	b4 = Fn2839(m, l0, R, l4, 1, R, R)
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
func Fn3170(m *base.Module, l0 int32, l1 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var ag, I, i, ah, ai, aj, ak, r, al, J, k, g, K, L, v, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, e, d int32
	var w, x, N, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var O, aO, aP, s, aQ, aR, P, aS, aT, aU, aV, aW, aX, aY, Q, b int32
	var c, l, p, aZ, R, S, y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, T, bf, U, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, V, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, h, j, z, A, W, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, X, Y, Z, B, o, C, D, E, F, G int32
	var aa, H, bT, bU, bV, t, q, bW, ab, bX, u, ac, ad, ae, af, f int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	ag = m.G0
	I = ag - 304
	m.G0 = I
	i = 1
	ah = base.I32_div_s(l1-l0, int32(12))
	switch ah {
	case 0, 1:
		f = i
		goto a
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
	h = l0 + 12
	j = l0 + 24
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(W) <= uint32(A) {
		goto m
	}
	if uint32(z) < uint32(A) {
		goto n
	}
	cU = *(*int64)(unsafe.Add(a, uint32(h)))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cV
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bQ) <= uint32(z) {
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(j)))
	cX = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cX
	*(*int64)(unsafe.Add(a, uint32(h))) = cW
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bR
b:
	X = l0 + 36
	if X == l1 {
		f = i
		goto a
	}
	Y = 0
	B = j
	C = X
	E = Y
	G = Y
	Z = B
	o = C
	D = E
	F = G
o:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	aa = 4
	H = *(*int32)(unsafe.Add(a, uint32(o+aa)))
	bT = *(*int32)(unsafe.Add(a, uint32(Z+aa)))
	if uint32(bT) <= uint32(H) {
		ad = F
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	t = D
p:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	q = l0 + t
	bW = *(*int32)(unsafe.Add(a, uint32(q+32)))
	*(*int32)(unsafe.Add(a, uint32(q+44))) = bW
	cY = *(*int64)(unsafe.Add(a, uint32(q+24)))
	*(*int64)(unsafe.Add(a, uint32(q+36))) = cY
	if t == -24 {
		u = l0
		goto q
	}
	ab = t - 12
	bX = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if uint32(H) < uint32(bX) {
		t = ab
		goto p
	}
	u = l0 + ab + 36
q:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	ac = F + 1
	if ac != 8 {
		ad = ac
		goto g
	}
	f = base.B2i32(o+12 == l1)
a:
	m.G0 = I + 304
	m.StepsLeft = n
	return f
l:
	Q = 12
	b = l0 + Q
	c = l0 + 24
	l = l0 + 36
	p = l1 - Q
	aZ = m.G0
	R = aZ - 192
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(a0) <= uint32(y) {
		goto r
	}
	if uint32(S) < uint32(y) {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	cx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	bb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bc) <= uint32(bb) {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	cy = *(*int64)(unsafe.Add(a, uint32(b)))
	cz = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
c:
	T = l0 + 40
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	U = l0 + 28
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bg) <= uint32(bf) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	cB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cB
	*(*int64)(unsafe.Add(a, uint32(l))) = cA
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bh
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bk) <= uint32(bj) {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	cC = *(*int64)(unsafe.Add(a, uint32(b)))
	cD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	*(*int64)(unsafe.Add(a, uint32(c))) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	bn = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bo) <= uint32(bn) {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bq
	cE = *(*int64)(unsafe.Add(a, uint32(l0)))
	cF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
f:
	br = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bs) <= uint32(br) {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bu
	cG = *(*int64)(unsafe.Add(a, uint32(l)))
	cH = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cH
	*(*int64)(unsafe.Add(a, uint32(p))) = cG
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bt
	bv = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	V = l0 + 28
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(bw) <= uint32(bv) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by
	cI = *(*int64)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cJ
	*(*int64)(unsafe.Add(a, uint32(l))) = cI
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bA) <= uint32(bz) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	cK = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	*(*int64)(unsafe.Add(a, uint32(c))) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	bD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bE) <= uint32(bD) {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bG
	cM = *(*int64)(unsafe.Add(a, uint32(l0)))
	cN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
e:
	m.G0 = R + 192
	f = i
	goto a
k:
	e = l0 + 24
	d = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(N) <= uint32(x) {
		goto t
	}
	if uint32(w) < uint32(x) {
		goto u
	}
	cg = *(*int64)(unsafe.Add(a, uint32(d)))
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ch
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(aK) <= uint32(w) {
		goto d
	}
	ci = *(*int64)(unsafe.Add(a, uint32(e)))
	cj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cj
	*(*int64)(unsafe.Add(a, uint32(d))) = ci
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	O = l0 + 28
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(aO) <= uint32(aN) {
		f = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = l1 - 12
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	ck = *(*int64)(unsafe.Add(a, uint32(e)))
	cl = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cl
	*(*int64)(unsafe.Add(a, uint32(s))) = ck
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	P = l0 + 16
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aS) <= uint32(aR) {
		f = i
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	cn = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cn
	*(*int64)(unsafe.Add(a, uint32(d))) = cm
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(aW) <= uint32(aV) {
		f = i
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(d)))
	cp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cp
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	f = i
	goto a
j:
	J = 12
	k = l1 - J
	g = l0 + J
	K = l1 - 8
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(am) <= uint32(v) {
		goto v
	}
	if uint32(L) < uint32(v) {
		goto w
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(g)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b7
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(ay) <= uint32(ax) {
		f = i
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aA
	b8 = *(*int64)(unsafe.Add(a, uint32(g)))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b9
	*(*int64)(unsafe.Add(a, uint32(k))) = b8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = az
	f = i
	goto a
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(aj) <= uint32(ai) {
		f = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = l1 - 12
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	*(*int64)(unsafe.Add(a, uint32(r))) = bY
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	f = i
	goto a
v:
	if uint32(v) <= uint32(L) {
		f = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	b0 = *(*int64)(unsafe.Add(a, uint32(g)))
	b1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b1
	*(*int64)(unsafe.Add(a, uint32(k))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	ap = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(aq) <= uint32(ap) {
		f = i
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(g)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b3
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	f = i
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	*(*int64)(unsafe.Add(a, uint32(k))) = b4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	f = i
	goto a
t:
	if uint32(x) <= uint32(w) {
		goto d
	}
	ca = *(*int64)(unsafe.Add(a, uint32(e)))
	cb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cb
	*(*int64)(unsafe.Add(a, uint32(d))) = ca
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(N) <= uint32(aD) {
		goto d
	}
	cc = *(*int64)(unsafe.Add(a, uint32(d)))
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cd
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	goto d
u:
	ce = *(*int64)(unsafe.Add(a, uint32(e)))
	cf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cf
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	goto d
r:
	if uint32(y) <= uint32(S) {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	cr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	*(*int64)(unsafe.Add(a, uint32(c))) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(a4) <= uint32(a3) {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	goto c
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	cv = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	goto c
m:
	if uint32(A) <= uint32(z) {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(j)))
	cP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cP
	*(*int64)(unsafe.Add(a, uint32(h))) = cO
	bH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bH
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(W) <= uint32(bJ) {
		goto b
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(h)))
	cR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cR
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	goto b
n:
	cS = *(*int64)(unsafe.Add(a, uint32(j)))
	cT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cT
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	goto b
h:
	f = 1
	goto a
g:
	ae = 12
	af = o + ae
	if l1 != af {
		B = o
		C = af
		E = D + ae
		G = ad
		Z = B
		o = C
		D = E
		F = G
		goto o
	}
	goto h
	goto h
}
func Fn3446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, J, c, K, ax, ay, az, aA, w, L, x, aB, N, aC, aD, aE int32
	var O, P, f, aF, aG, aH, aI, Q, R, aJ, aK, aL, aM, S, y, g int32
	var aN, aO, aP, aQ, T, U, aR, aS, aT, aU, V, z, h, aV, aW, aX int32
	var aY, W, X, aZ, a0, a1, a2, Y, A, i, a3, a4, a5, a6, Z, aa int32
	var a7, a8, a9, ba, ab, B, j, bb, bc, bd, be, ac, ad, bf, bg, bh int32
	var bi, ae, C, k, bj, bk, bl, bm, af, ag, bn, bo, bp, bq, ah, D int32
	var l, br, bs, bt, bu, ai, aj, bv, bw, bx, by, ak, E, n, bz, bA int32
	var bB, bC, al, am, bD, bE, bF, bG, an, F, bH, o, bI, p, d, bJ int32
	var ao, G, H, t, bK, e, I, bL, u, q, ap, r, bM, aq, bN, bO int32
	var bP, ar, as, at, s, v, au, bQ int32
	var av int64
	_, _, _ = az, aE, bP
	aw = m.G0
	J = 16
	c = aw - J
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K&J != 0 {
		goto t
	}
	w = K
u:
	if w&32 != 0 {
		goto a
	}
	if w&8 != 0 {
		goto v
	}
	L = 76
w:
	x = l0 + L
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = aB & -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	if N == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8412097)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if O == P&-8 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P&7 | O
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 2 {
		goto b
	}
	switch f & 7 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 2 {
		goto c
	}
	switch g & 7 {
	case 0:
		goto z
	default:
	case 4:
		goto A
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 2 {
		goto d
	}
	switch h & 7 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 2 {
		goto e
	}
	switch i & 7 {
	case 0:
		goto D
	default:
	case 4:
		goto E
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 2 {
		goto f
	}
	switch j & 7 {
	case 0:
		goto F
	default:
	case 4:
		goto G
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 2 {
		goto g
	}
	switch k & 7 {
	case 0:
		goto H
	default:
	case 4:
		goto I
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 2 {
		goto h
	}
	switch l & 7 {
	case 0:
		goto J
	default:
	case 4:
		goto K
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 2 {
		goto i
	}
	switch n & 7 {
	case 0:
		goto L
	default:
	case 4:
		goto M
	}
i:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bH&64 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == 0 {
		goto k
	}
	bI = m.G0
	p = bI - 16
	m.G0 = p
	av = 2
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(o))) = av
	d = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if d != 0 {
		goto N
	}
	ao = 0
O:
	G = ao << 2
	H = d + G
	t = H + G
	if d == 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(bK) {
		u = d
		q = H
		goto j
	}
	e = d + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = e + G
	if uint32(t) <= uint32(I) {
		u = e
		q = I
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bL) < 2 {
		e = e + 4
		goto Q
	}
	u = e
	q = I
j:
	if q != t {
		goto R
	}
S:
	m.G0 = p + 16
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, 8431500)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = aA
	goto u
v:
	L = 52
	goto w
l:
	if f == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto b
y:
	R = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f ^ R
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL != 0 {
		goto T
	}
	S = 2
U:
	y = S
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH != 0 {
		goto V
	}
	Q = 2
W:
	y = Q
	goto l
V:
	Q = aI
	goto W
T:
	S = aM | R
	goto U
m:
	if g == z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	goto c
A:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g ^ U
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aT != 0 {
		goto X
	}
	V = 2
Y:
	z = V
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP != 0 {
		goto Z
	}
	T = 2
aa:
	z = T
	goto m
Z:
	T = aQ
	goto aa
X:
	V = aU | U
	goto Y
n:
	if h == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	goto d
C:
	X = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h ^ X
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 0 {
		goto ab
	}
	Y = 2
ac:
	A = Y
	goto n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX != 0 {
		goto ad
	}
	W = 2
ae:
	A = W
	goto n
ad:
	W = aY
	goto ae
ab:
	Y = a2 | X
	goto ac
o:
	if i == B {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	goto e
E:
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i ^ aa
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a9 != 0 {
		goto af
	}
	ab = 2
ag:
	B = ab
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		goto ah
	}
	Z = 2
ai:
	B = Z
	goto o
ah:
	Z = a6
	goto ai
af:
	ab = ba | aa
	goto ag
p:
	if j == C {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	goto f
G:
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j ^ ad
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh != 0 {
		goto aj
	}
	ae = 2
ak:
	C = ae
	goto p
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		goto al
	}
	ac = 2
am:
	C = ac
	goto p
al:
	ac = be
	goto am
aj:
	ae = bi | ad
	goto ak
q:
	if k == D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	goto g
I:
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k ^ ag
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp != 0 {
		goto an
	}
	ah = 2
ao:
	D = ah
	goto q
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl != 0 {
		goto ap
	}
	af = 2
aq:
	D = af
	goto q
ap:
	af = bm
	goto aq
an:
	ah = bq | ag
	goto ao
r:
	if l == E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	goto h
K:
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l ^ aj
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bx != 0 {
		goto ar
	}
	ak = 2
as:
	E = ak
	goto r
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bt != 0 {
		goto at
	}
	ai = 2
au:
	E = ai
	goto r
at:
	ai = bu
	goto au
ar:
	ak = by | aj
	goto as
s:
	if n == F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	goto i
M:
	am = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n ^ am
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bF != 0 {
		goto av
	}
	an = 2
aw:
	F = an
	goto s
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8397142)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bB != 0 {
		goto ax
	}
	al = 2
ay:
	F = al
	goto s
ax:
	al = bC
	goto ay
av:
	an = bG | am
	goto aw
N:
	ao = int32(1) << (uint(32-bJ) % 32)
	goto O
P:
	u = 0
	q = H
	goto j
R:
	ap = u
	r = q
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = -8
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bM & aq
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, l1, p+12, 8467143)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar != as&aq {
		goto aA
	}
aB:
	at = 4
	s = r + at
	v = ap + at
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(s) {
		goto aD
	}
	au = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bQ) < 2 {
		s = s + au
		v = v + au
		goto aC
	}
aD:
	if s != t {
		ap = v
		r = s
		goto az
	}
	goto S
aA:
	*(*int32)(unsafe.Add(a, uint32(r))) = as&7 | ar
	goto aB
}
func Fn3728(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, G, H int32
	var o, p, q, r, s, t, u, v, w int64
	var d, e, I, f, x, J, g, y, K, h, z, L, i, A, N, j float64
	var B, O, k, C, P, l, D, Q, n, E, R float64
	F = m.G0
	c = F - 288
	m.G0 = c
	o = *(*int64)(unsafe.Add(b, uint32(l0)))
	if o == 9223372036854775807 {
		goto j
	}
	if o == int64(-9223372036854775807-1) {
		goto k
	}
	d = base.F64_mul(base.F64_div(base.F64_convert_i64_s(o), float64(1e+09)), float64(1000))
	if base.F64_lt(d, float64(0.001)) != 0 {
		e = d
		goto a
	}
	if base.F64_ge(d, float64(1)) == 0 {
		goto l
	}
	e = d
a:
	m.StepsLeft = a - 1
	I = Fn3469(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+256)) = base.I32_trunc_sat_f64_s(I)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+256)
	b = m.M
	a = m.StepsLeft
m:
	p = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if p == 9223372036854775807 {
		goto n
	}
	if p == int64(-9223372036854775807-1) {
		goto o
	}
	f = base.F64_mul(base.F64_div(base.F64_convert_i64_s(p), float64(1e+09)), float64(1000))
	if base.F64_lt(f, float64(0.001))|base.F64_ge(f, float64(1)) != 0 {
		x = f
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(c)+240)) = f
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+240)
	b = m.M
	a = m.StepsLeft
p:
	q = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	if q == 9223372036854775807 {
		goto q
	}
	if q == int64(-9223372036854775807-1) {
		goto r
	}
	g = base.F64_mul(base.F64_div(base.F64_convert_i64_s(q), float64(1e+09)), float64(1000))
	if base.F64_lt(g, float64(0.001))|base.F64_ge(g, float64(1)) != 0 {
		y = g
		goto c
	}
	*(*float64)(unsafe.Add(b, uint32(c)+208)) = g
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+208)
	b = m.M
	a = m.StepsLeft
s:
	r = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	if r == 9223372036854775807 {
		goto t
	}
	if r == int64(-9223372036854775807-1) {
		goto u
	}
	h = base.F64_mul(base.F64_div(base.F64_convert_i64_s(r), float64(1e+09)), float64(1000))
	if base.F64_lt(h, float64(0.001))|base.F64_ge(h, float64(1)) != 0 {
		z = h
		goto d
	}
	*(*float64)(unsafe.Add(b, uint32(c)+176)) = h
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+176)
	b = m.M
	a = m.StepsLeft
v:
	s = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	if s == 9223372036854775807 {
		goto w
	}
	if s == int64(-9223372036854775807-1) {
		goto x
	}
	i = base.F64_mul(base.F64_div(base.F64_convert_i64_s(s), float64(1e+09)), float64(1000))
	if base.F64_lt(i, float64(0.001))|base.F64_ge(i, float64(1)) != 0 {
		A = i
		goto e
	}
	*(*float64)(unsafe.Add(b, uint32(c)+144)) = i
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+144)
	b = m.M
	a = m.StepsLeft
y:
	t = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	if t == 9223372036854775807 {
		goto z
	}
	if t == int64(-9223372036854775807-1) {
		goto A
	}
	j = base.F64_mul(base.F64_div(base.F64_convert_i64_s(t), float64(1e+09)), float64(1000))
	if base.F64_lt(j, float64(0.001))|base.F64_ge(j, float64(1)) != 0 {
		B = j
		goto f
	}
	*(*float64)(unsafe.Add(b, uint32(c)+112)) = j
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+112)
	b = m.M
	a = m.StepsLeft
B:
	u = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	if u == 9223372036854775807 {
		goto C
	}
	if u == int64(-9223372036854775807-1) {
		goto D
	}
	k = base.F64_mul(base.F64_div(base.F64_convert_i64_s(u), float64(1e+09)), float64(1000))
	if base.F64_lt(k, float64(0.001))|base.F64_ge(k, float64(1)) != 0 {
		C = k
		goto g
	}
	*(*float64)(unsafe.Add(b, uint32(c)+80)) = k
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+80)
	b = m.M
	a = m.StepsLeft
E:
	v = *(*int64)(unsafe.Add(b, uint32(l0)+56))
	if v == 9223372036854775807 {
		goto F
	}
	if v == int64(-9223372036854775807-1) {
		goto G
	}
	l = base.F64_mul(base.F64_div(base.F64_convert_i64_s(v), float64(1e+09)), float64(1000))
	if base.F64_lt(l, float64(0.001))|base.F64_ge(l, float64(1)) != 0 {
		D = l
		goto h
	}
	*(*float64)(unsafe.Add(b, uint32(c)+48)) = l
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+48)
	b = m.M
	a = m.StepsLeft
H:
	w = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	if w == 9223372036854775807 {
		goto I
	}
	if w == int64(-9223372036854775807-1) {
		goto J
	}
	n = base.F64_mul(base.F64_div(base.F64_convert_i64_s(w), float64(1e+09)), float64(1000))
	if base.F64_lt(n, float64(0.001))|base.F64_ge(n, float64(1)) != 0 {
		E = n
		goto i
	}
	*(*float64)(unsafe.Add(b, uint32(c)+16)) = n
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+16)
	b = m.M
	a = m.StepsLeft
K:
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, l1, 8637599, 1)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 288
	m.StepsLeft = a
	return
l:
	*(*float64)(unsafe.Add(b, uint32(c)+272)) = d
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8498576, c+272)
	b = m.M
	a = m.StepsLeft
	goto m
j:
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
k:
	e = math.Float64frombits(uint64(0xfff0000000000000))
	goto a
b:
	m.StepsLeft = a - 1
	J = Fn3469(m, x)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = base.I32_trunc_sat_f64_s(J)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+224)
	b = m.M
	a = m.StepsLeft
	goto p
n:
	x = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
o:
	x = math.Float64frombits(uint64(0xfff0000000000000))
	goto b
c:
	m.StepsLeft = a - 1
	K = Fn3469(m, y)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+192)) = base.I32_trunc_sat_f64_s(K)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+192)
	b = m.M
	a = m.StepsLeft
	goto s
q:
	y = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
r:
	y = math.Float64frombits(uint64(0xfff0000000000000))
	goto c
d:
	m.StepsLeft = a - 1
	L = Fn3469(m, z)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = base.I32_trunc_sat_f64_s(L)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+160)
	b = m.M
	a = m.StepsLeft
	goto v
t:
	z = math.Float64frombits(uint64(0x7ff0000000000000))
	goto d
u:
	z = math.Float64frombits(uint64(0xfff0000000000000))
	goto d
e:
	m.StepsLeft = a - 1
	N = Fn3469(m, A)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = base.I32_trunc_sat_f64_s(N)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+128)
	b = m.M
	a = m.StepsLeft
	goto y
w:
	A = math.Float64frombits(uint64(0x7ff0000000000000))
	goto e
x:
	A = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
f:
	m.StepsLeft = a - 1
	O = Fn3469(m, B)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = base.I32_trunc_sat_f64_s(O)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+96)
	b = m.M
	a = m.StepsLeft
	goto B
z:
	B = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
A:
	B = math.Float64frombits(uint64(0xfff0000000000000))
	goto f
g:
	m.StepsLeft = a - 1
	P = Fn3469(m, C)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = base.I32_trunc_sat_f64_s(P)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c - -64)
	b = m.M
	a = m.StepsLeft
	goto E
C:
	C = math.Float64frombits(uint64(0x7ff0000000000000))
	goto g
D:
	C = math.Float64frombits(uint64(0xfff0000000000000))
	goto g
h:
	m.StepsLeft = a - 1
	Q = Fn3469(m, D)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = base.I32_trunc_sat_f64_s(Q)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c+32)
	b = m.M
	a = m.StepsLeft
	goto H
F:
	D = math.Float64frombits(uint64(0x7ff0000000000000))
	goto h
G:
	D = math.Float64frombits(uint64(0xfff0000000000000))
	goto h
i:
	m.StepsLeft = a - 1
	R = Fn3469(m, E)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = base.I32_trunc_sat_f64_s(R)
	m.StepsLeft = a - 1
	Fn5445(m, l1, 8524931, c)
	b = m.M
	a = m.StepsLeft
	goto K
I:
	E = math.Float64frombits(uint64(0x7ff0000000000000))
	goto i
J:
	E = math.Float64frombits(uint64(0xfff0000000000000))
	goto i
}
func Fn4823(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bV, af, x, bW, bX, bY, bZ, ag, ah, c, ai, aj, b0, ak, al int32
	var am, A, an, b1, b2, b3, ao, b4, b5, b6, ap, b7, b8, B, b9, ca int32
	var cb, aq, cc, cd, ce, cf, cg, ar, C, as, ch, ci, cj, at, ck, cl int32
	var cm, cn, au, d, D, av, co, cp, cq, aw, cr, cs, ct, ax, cu, cv int32
	var E, cw, cx, cy, ay, cz, cA, cB, cC, cD, az, F, aA, cE, cF, cG int32
	var aB, cH, cI, cJ, u, i, aC, aD, cK, cL, cM, aE, cN, cO, cP, aF int32
	var cQ, cR, G, cS, cT, cU, aG, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, j, H, aH, db, dc, dd, aI, de, df int32
	var dg, aJ, dh, di, I, dj, dk, dl, aK, dm, dn, do, dp, dq, dr, ds int32
	var z, aL, dt, J, du, dv, dw, dx, dy, dz, aM, e, K, aN, dA, dB int32
	var dC, aO, dD, dE, dF, aP, dG, dH, L, dI, dJ, dK, aQ, dL, dM, dN int32
	var dO, dP, aR, N, aS, dQ, dR, dS, aT, dT, dU, dV, O, P, dW, dX int32
	var k, aU, aV, dY, dZ, d0, aW, d1, d2, d3, aX, d4, d5, Q, d6, d7 int32
	var d8, aY, d9, ea, eb, ec, ed, v, ee, ef, eg, eh, ei, ej, ek, el int32
	var l, R, aZ, em, en, eo, a0, ep, eq, er, a1, es, et, S, eu, ev int32
	var ew, a2, ex, ey, ez, eA, eB, eC, eD, a3, w, eE, eF, a4, eG, eH int32
	var a5, a6, f, eI, T, a7, eJ, eK, eL, a8, eM, eN, eO, a9, eP, eQ int32
	var U, eR, eS, eT, ba, eU, eV, eW, eX, eY, bb, y, bc, eZ, e0, e1 int32
	var bd, e2, e3, e4, n, be, bf, e5, e6, e7, bg, e8, e9, fa, bh, fb int32
	var fc, V, fd, fe, ff, bi, fg, fh, fi, fj, fk, bj, fl, fm, fn, fo int32
	var fp, fq, bk, fr, fs, ft, bl, fu, fv, fw, bm, g, fx, W, bn, fy int32
	var fz, fA, bo, fB, fC, fD, bp, fE, fF, X, fG, fH, fI, bq, fJ, br int32
	var fK, fL, fM, bs, Y, bt, Z, fN, fO, bu, r, bv, h, s, bw, aa int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var t, p, q, bN, fP, ab, o, bO, bP, fQ, fR, fS, bQ, fT, bR, fU int32
	var bS, fV, fW, ac, fX, fY, fZ, bT, f0, f1, f2, f3, f4, ad int32
	var bU int64
	ae = 0
	bV = m.G0
	af = 16
	x = bV - af
	m.G0 = x
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+296))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY<<3)+uint32(_consts[24]))))
	if bZ&af == ae {
		ad = 65535
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if 6 < uint32(ag) {
		u = 65535
		goto e
	}
	ah = int32(1) << (uint(ag) % 32)
	if ah&104 == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = cn + 1
	if 256 <= au {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = d + 16
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if av == co {
		goto k
	}
	aw = av
l:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cs = 107
	*(*uint8)(unsafe.Add(a, uint32(aw+cr))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = ct + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	E = ax
m:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cw == E {
		goto n
	}
	ay = E
o:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+cz))) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cB + 1
p:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cD + az
	F = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = F + az
	m.StepsLeft = b - 1
	Fn4706(m, d, F)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aA == cE {
		goto q
	}
	aB = aA
r:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(aB+cH))) = uint8(au)
	cI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cI + 1
s:
	u = F
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = i + 16
	aD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aD == cK {
		goto t
	}
	aE = aD
u:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+cN))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aF = cP + 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aF
	G = aF
v:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if cS == G {
		goto w
	}
	aG = G
x:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+cV))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cX + 1
y:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = cZ + 1
	m.StepsLeft = b - 1
	Fn4706(m, i, u)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 25455664 {
		goto z
	}
	z = u
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if 6 < uint32(aL) {
		goto B
	}
	if int32(1)<<(uint(aL)%32)&104 == 0 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw == 25455664 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 256 <= aM {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = e + 16
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aN == dA {
		goto E
	}
	aO = aN
F:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dE = 107
	*(*uint8)(unsafe.Add(a, uint32(aO+dD))) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = dF + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aP
	L = aP
G:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dI == L {
		goto H
	}
	aQ = L
I:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+dL))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dN + 1
J:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dP + aR
	N = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = N + aR
	m.StepsLeft = b - 1
	Fn4706(m, e, N)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aS == dQ {
		goto K
	}
	aT = aS
L:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(aT+dT))) = uint8(aM)
	dU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dU + 1
M:
	O = J
	P = N
N:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(O+16)))
	m.StepsLeft = b - 1
	Fn11176(m, dW, z, O, dX, 6, 58)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = k + 16
	aV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aV == dY {
		goto O
	}
	aW = aV
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+d1))) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aX = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aX
	Q = aX
Q:
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if d6 == Q {
		goto R
	}
	aY = Q
S:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+d9))) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eb + 1
T:
	ed = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = ed + 1
	m.StepsLeft = b - 1
	Fn4706(m, k, P)
	a = m.M
	b = m.StepsLeft
	v = P
f:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ef == 0 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11171(m, eg, v, 14, 25)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+24)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	el = Fn11177(m, ek, v, 1, 26)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = l + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	em = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aZ == em {
		goto V
	}
	a0 = aZ
W:
	ep = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eq = 62
	*(*uint8)(unsafe.Add(a, uint32(a0+ep))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a1 = er + 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a1
	S = a1
X:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if eu == S {
		goto Y
	}
	a2 = S
Z:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+ex))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ez + 1
aa:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = eB + 1
	m.StepsLeft = b - 1
	Fn4706(m, l, el)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, R, ej>>1)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eD = Fn11177(m, eC, v, 1, 27)
	a = m.M
	b = m.StepsLeft
	a3 = eD
	w = v
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	m.StepsLeft = b - 1
	Fn11176(m, eE, a3, a4, eG, 6, 58)
	a = m.M
	b = m.StepsLeft
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if eH != 1 {
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if int32(1)<<(uint(a5)%32)&121 != 0 {
		goto ac
	}
	a6 = 0
ad:
	if a6 != 0 {
		goto ae
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eI = 0
	T = f + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if a7 == eJ {
		goto af
	}
	a8 = a7
ag:
	eM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eN = 107
	*(*uint8)(unsafe.Add(a, uint32(a8+eM))) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = eO + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a9
	U = a9
ah:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eR == U {
		goto ai
	}
	ba = U
aj:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+eU))) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eW + 1
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = eY + bb
	y = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = y + bb
	m.StepsLeft = b - 1
	Fn4706(m, f, y)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc == eZ {
		goto al
	}
	bd = bc
am:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(bd+e2))) = uint8(eI)
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e3 + 1
an:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = n + 16
	bf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bf == e5 {
		goto ao
	}
	bg = bf
ap:
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bg+e8))) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bh = fa + 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bh
	V = bh
aq:
	fd = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if fd == V {
		goto ar
	}
	bi = V
as:
	fg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+fg))) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = fi + 1
at:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = fk + 1
	m.StepsLeft = b - 1
	Fn4706(m, n, y)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp == 25455664 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	m.StepsLeft = b - 1
	Fn11176(m, bj, y, bk, fr, 6, 58)
	a = m.M
	b = m.StepsLeft
g:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if fs != 6 {
		ad = w
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw != 25455664 {
		bt = 0
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(bl+24)))
	bm = base.I32_wrap_i64(bU) >> 1
	if uint32(bm) < 2 {
		bt = bm
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bU&4294967288 == 0 {
		goto av
	}
	W = g + 16
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bn == fy {
		goto aw
	}
	bo = bn
ax:
	fB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fC = 28
	*(*uint8)(unsafe.Add(a, uint32(bo+fB))) = uint8(fC)
	fD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bp = fD + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bp
	X = bp
ay:
	fG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if fG == X {
		goto az
	}
	bq = X
aA:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+fJ))) = uint8(br)
	fK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fK + br
aB:
	fM = *(*int32)(unsafe.Add(a, uint32(g)+68))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = fM + bs
	m.StepsLeft = b - 1
	Fn4706(m, g, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, W, 1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = Y + bs
	m.StepsLeft = b - 1
	Fn4706(m, g, Y)
	a = m.M
	b = m.StepsLeft
	ab = Y
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = o + 16
	bP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bP == fQ {
		goto aC
	}
	bQ = bP
aD:
	fT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+fT))) = uint8(bR)
	fU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bS = fU + bR
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bS
	ac = bS
aE:
	fX = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if fX == ac {
		goto aF
	}
	bT = ac
aG:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bT+f0))) = uint8(f1)
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = f2 + 1
aH:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = f4 + 1
	m.StepsLeft = b - 1
	Fn4706(m, o, ab)
	a = m.M
	b = m.StepsLeft
	ad = w
d:
	m.G0 = x + 16
	m.StepsLeft = b
	return ad
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if ah&6 == 0 {
		goto aI
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aj = ai & 255
	switch aj {
	case 0, 3, 4, 5, 6:
		goto aJ
	default:
	case 2:
		ak = ae
		al = aj
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = b0
	al = 1
aK:
	am = al + int32(uint32(ai)>>8)&255 + ak
	if 256 <= am {
		goto c
	}
	A = c + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an == b1 {
		goto aL
	}
	ao = an
aM:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = 107
	*(*uint8)(unsafe.Add(a, uint32(ao+b4))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	B = ap
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b9 == B {
		goto aO
	}
	aq = B
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ce + 1
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cg + ar
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C + ar
	m.StepsLeft = b - 1
	Fn4706(m, c, C)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if as == ch {
		goto aR
	}
	at = as
aS:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(at+ck))) = uint8(am)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl + 1
aT:
	u = C
	goto e
aJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = b8
	goto aN
aL:
	m.StepsLeft = b - 1
	b2 = Fn1773(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = b3
	goto aM
aV:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cf)
	goto aQ
aO:
	m.StepsLeft = b - 1
	ca = Fn1773(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto aV
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = cb
	goto aP
aW:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cm)
	goto aT
aR:
	m.StepsLeft = b - 1
	ci = Fn1773(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto aW
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = cj
	goto aS
aX:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = cv
	goto m
k:
	m.StepsLeft = b - 1
	cp = Fn1773(m, D, 1)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto aX
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = cq
	goto l
aY:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cC)
	goto p
n:
	m.StepsLeft = b - 1
	cx = Fn1773(m, D, 1)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = cy
	goto o
aZ:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cJ)
	goto s
q:
	m.StepsLeft = b - 1
	cF = Fn1773(m, D, 1)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto aZ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = cG
	goto r
a0:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = cR
	goto v
t:
	m.StepsLeft = b - 1
	cL = Fn11088(m, aC, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aE = cM
	goto u
a1:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(cY)
	goto y
w:
	m.StepsLeft = b - 1
	cT = Fn11088(m, aC, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		goto a1
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aG = cU
	goto x
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11171(m, c5, u, 14, 25)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+24)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	da = Fn11177(m, c9, u, 1, 26)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = j + 16
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	db = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aH == db {
		goto a2
	}
	aI = aH
a3:
	de = *(*int32)(unsafe.Add(a, uint32(j)+16))
	df = 62
	*(*uint8)(unsafe.Add(a, uint32(aI+de))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aJ = dg + 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aJ
	I = aJ
a4:
	dj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dj == I {
		goto a5
	}
	aK = I
a6:
	dm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+dm))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = do + 1
a7:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = dq + 1
	m.StepsLeft = b - 1
	Fn4706(m, j, da)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, H, c8>>1)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	ds = Fn11177(m, dr, u, 1, 27)
	a = m.M
	b = m.StepsLeft
	z = ds
	goto A
a8:
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = di
	goto a4
a2:
	m.StepsLeft = b - 1
	dc = Fn1773(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto a8
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = dd
	goto a3
a9:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dp)
	goto a7
a5:
	m.StepsLeft = b - 1
	dk = Fn1773(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto a9
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aK = dl
	goto a6
B:
	v = z
	goto f
C:
	v = z
	goto f
D:
	dx = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dz = Fn11175(m, dy, u, 32, 87)
	a = m.M
	b = m.StepsLeft
	O = dx
	P = dz
	goto N
ba:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = dH
	goto G
E:
	m.StepsLeft = b - 1
	dB = Fn1773(m, K, 1)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto ba
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = dC
	goto F
bb:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(dO)
	goto J
H:
	m.StepsLeft = b - 1
	dJ = Fn1773(m, K, 1)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto bb
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = dK
	goto I
bc:
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(dV)
	goto M
K:
	m.StepsLeft = b - 1
	dR = Fn1773(m, K, 1)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto bc
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = dS
	goto L
bd:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(d4)
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Q = d5
	goto Q
O:
	m.StepsLeft = b - 1
	dZ = Fn11088(m, aU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto bd
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aW = d0
	goto P
be:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(ec)
	goto T
R:
	m.StepsLeft = b - 1
	d7 = Fn11088(m, aU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto be
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aY = d8
	goto S
U:
	a3 = v
	w = u
	goto ab
bf:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(l)+20))
	S = et
	goto X
V:
	m.StepsLeft = b - 1
	en = Fn1773(m, R, 1)
	a = m.M
	b = m.StepsLeft
	if en == 0 {
		goto bf
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a0 = eo
	goto W
bg:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(eA)
	goto aa
Y:
	m.StepsLeft = b - 1
	ev = Fn1773(m, R, 1)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto bg
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a2 = ew
	goto Z
ac:
	a6 = base.B2i32(uint32(a5) <= 6)
	goto ad
bh:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = eQ
	goto ah
af:
	m.StepsLeft = b - 1
	eK = Fn1773(m, T, 1)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto bh
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a8 = eL
	goto ag
bi:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(eX)
	goto ak
ai:
	m.StepsLeft = b - 1
	eS = Fn1773(m, T, 1)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto bi
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = eT
	goto aj
bj:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(e4)
	goto an
al:
	m.StepsLeft = b - 1
	e0 = Fn1773(m, T, 1)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		goto bj
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = e1
	goto am
bk:
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	V = fc
	goto aq
ao:
	m.StepsLeft = b - 1
	e6 = Fn11088(m, be, 1, 64)
	a = m.M
	b = m.StepsLeft
	if e6 == 0 {
		goto bk
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bg = e7
	goto ap
bl:
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(fj)
	goto at
ar:
	m.StepsLeft = b - 1
	fe = Fn11088(m, be, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto bl
	}
	ff = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bi = ff
	goto as
au:
	m.StepsLeft = b - 1
	Fn11180(m, bj, y, w, 0, 57)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	bu = 255
	r = 0
	bv = *(*int32)(unsafe.Add(a, uint32(x+8)))
	switch bv & bu {
	case 0, 3, 4, 5, 6:
		goto bm
	default:
		h = Z
	case 2:
		goto bn
	}
bo:
	s = int32(uint32(bv) >> 8)
	bw = 0
	aa = base.B2i32(h == bw)
	switch (4 - bt) & bu {
	case 0:
		goto bp
	case 1:
		goto bq
	case 2:
		p = bw
		q = r
		goto a
	case 3:
		goto br
	case 4:
		goto bs
	case 5:
		goto bt
	case 6:
		goto bu
	case 7:
		goto bv
	case 8:
		goto bw
	case 9:
		goto bx
	case 10:
		goto by
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604088
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	fx = Fn11175(m, g, w, 48, 87)
	a = m.M
	b = m.StepsLeft
	ab = fx
	goto i
bz:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = fF
	goto ay
aw:
	m.StepsLeft = b - 1
	fz = Fn1773(m, W, 1)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto bz
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = fA
	goto ax
bA:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(fL)
	goto aB
az:
	m.StepsLeft = b - 1
	fH = Fn1773(m, W, 1)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bq = fI
	goto aA
bB:
	ab = fP
	goto i
bn:
	h = 0
	goto bo
bm:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bN = p + q
	if 256 <= bN {
		goto bC
	}
	m.StepsLeft = b - 1
	fP = Fn4824(m, fO, bN)
	a = m.M
	b = m.StepsLeft
	goto bB
b:
	p = t
	q = fN
	goto a
by:
	bM = s + aa | -8
	if h == 0 {
		p = bM
		q = r
		goto a
	}
	t = bM
	goto b
bx:
	if h != 0 {
		goto bD
	}
	bK = -6
bE:
	bL = s&255 + bK
	if h != 0 {
		t = bL
		goto b
	}
	p = bL
	q = r
	goto a
bw:
	if h != 0 {
		goto bF
	}
	bI = -5
bG:
	bJ = s&255 + bI
	if h != 0 {
		t = bJ
		goto b
	}
	p = bJ
	q = r
	goto a
bv:
	if h != 0 {
		goto bH
	}
	bG = -4
bI:
	bH = s&255 + bG
	if h != 0 {
		t = bH
		goto b
	}
	p = bH
	q = r
	goto a
bu:
	bF = s + aa | -4
	if h != 0 {
		t = bF
		goto b
	}
	p = bF
	q = r
	goto a
bt:
	if h != 0 {
		goto bJ
	}
	bD = -2
bK:
	bE = s&255 + bD
	if h != 0 {
		t = bE
		goto b
	}
	p = bE
	q = r
	goto a
bs:
	if h != 0 {
		goto bL
	}
	bB = -1
bM:
	bC = s&255 + bB
	if h != 0 {
		t = bC
		goto b
	}
	p = bC
	q = r
	goto a
br:
	bA = s&255 - h
	if h != 0 {
		t = bA
		goto b
	}
	p = bA
	q = r
	goto a
bq:
	bz = s&255 + aa
	if h != 0 {
		t = bz
		goto b
	}
	p = bz
	q = r
	goto a
bp:
	if h != 0 {
		goto bN
	}
	bx = 2
bO:
	by = s&255 + bx
	if h != 0 {
		t = by
		goto b
	}
	p = by
	q = r
	goto a
bN:
	bx = 1
	goto bO
bL:
	bB = -2
	goto bM
bJ:
	bD = -3
	goto bK
bH:
	bG = -5
	goto bI
bF:
	bI = -6
	goto bG
bD:
	bK = -7
	goto bE
bC:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+60)) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ac = fW
	goto aE
aC:
	m.StepsLeft = b - 1
	fR = Fn11088(m, bO, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		goto bP
	}
	fS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bQ = fS
	goto aD
bQ:
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+60)) = uint8(f3)
	goto aH
aF:
	m.StepsLeft = b - 1
	fY = Fn11088(m, bO, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fY == 0 {
		goto bQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bT = fZ
	goto aG
}
func Fn5313(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, e, a7, aa, f, ab, a8, a9, ac, ad, ba, y, ae, af, bb, ag int32
	var z, ah, ai, g, aj, bc, n, ak, al, bd, am, be, an, bf, ao, o int32
	var ap, bg, aq, ar, as, at, p, au, h, av, aw, i, ax, A, B, ay int32
	var C, az, aA, aB, D, aC, aD, E, aE, aF, F, aG, G, aH, aI, aJ int32
	var c, d, bh, aK, bi, H, bj, q, j, r, I, bk, aL, aM, bl, bm int32
	var J, K, bn, bo, bp, bq, L, br, aN, k, aO, s, N, bs, aP, aQ int32
	var bt, bu, O, P, bv, bw, bx, by, Q, bz, l, t, R, bA, aR, aS int32
	var bB, u, bC, bD, bE, bF, bG, aT, bH, S, bI, T, aU, aV, U, v int32
	var V, bJ, aW, aX, bK, w, bL, bM, bN, bO, bP, bQ, bR, bS, bT, W int32
	var X, aY, aZ, a0, bU, x, bV, a1, a2, bW, Y, bX, bY, bZ int32
	var b0, a3, a4, a5, b1, Z int64
	_, _, _, _, _ = bp, bx, bF, bO, bZ
	a6 = m.G0
	e = a6 - 32
	m.G0 = e
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if a7 != 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = b0 + 256
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ac = 32 - a9
	ad = int32(1) << (uint(ac) % 32)
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ba != 0 {
		goto f
	}
	y = 0
g:
	if uint32(ab+a8) < uint32(int32(uint32(y*3)>>2)) {
		goto a
	}
	ae = 2
	if uint32(ab) < uint32(int32(uint32(y)>>(uint(ae)%32))) {
		goto h
	}
	af = ad
i:
	m.StepsLeft = b - 1
	bb = Fn5309(m, f, af, 0)
	a = m.M
	b = m.StepsLeft
	if bb != 2 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	a3 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a3 + 256
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if z == ag {
		goto a
	}
	ah = 32 - base.I32_wrap_i64(a3)&255
	ai = int32(1) << (uint(ah) % 32)
	if 2 <= uint32(ah) {
		goto j
	}
	o = z
	ap = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bg & -2
	aq = ap - 1
	if aq != 0 {
		o = o + 4
		ap = aq
		goto k
	}
l:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar == 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	as = base.I32_wrap_i64(a4) & 255
	at = 32 - as
	p = e + 24
	au = as
	h = ar
	av = at
	aw = int32(1) << (uint(at) % 32)
	i = 0
	a5 = a4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 2
	A = h + i<<(uint(ax)%32)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ay = 0
	if base.B2i32(uint32(ax) <= uint32(B))&base.B2i32(B&1 == ay) == ay {
		goto n
	}
	C = int32(uint32(B) >> (uint(au) % 32))
	az = h + C<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA&1 != 0 {
		goto o
	}
	F = C
	aG = aA
	G = az
p:
	if F == i {
		goto b
	}
	aH = 2
	aI = h + aw<<(uint(aH)%32)
	aJ = 28
	c = aI + i*aJ
	d = aI + F*aJ
	if uint32(aH) <= uint32(aG) {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = c + 20
	if T != aU {
		goto r
	}
	aV = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != 0 {
		goto s
	}
	w = U
t:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL
	if base.B2i32(w == 0)|base.B2i32(w == T) != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bM)+48)), base.Ui32(bN<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
b:
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	*(*int32)(unsafe.Add(a, uint32(G))) = bR | 1
	b1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = bT
	X = i
	Z = b1
u:
	if W == 0 {
		goto a
	}
	aY = base.I32_wrap_i64(Z) & 255
	aZ = 32 - aY
	a0 = int32(1) << (uint(aZ) % 32)
	if uint32(X) < uint32(a0) {
		au = aY
		h = W
		av = aZ
		aw = a0
		i = X
		a5 = Z
		goto m
	}
a:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if bU != 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+20))
	a1 = bV << 2
	if 12 <= uint32(a1) {
		goto v
	}
	Y = 4
w:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bX == 0 {
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if int32(uint32(Y)>>(uint(32-bY)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bZ = Fn5309(m, x, Y, 0)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return
f:
	y = ad
	goto g
h:
	af = ae << (uint(ac) % 32)
	goto i
j:
	g = z
	aj = ai & -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	n = -2
	*(*int32)(unsafe.Add(a, uint32(g))) = bc & n
	ak = 4
	al = g + ak
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bd & n
	am = g + 8
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = be & n
	an = g + 12
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf & n
	ao = aj - ak
	if ao != 0 {
		g = g + 16
		aj = ao
		goto x
	}
	goto l
n:
	W = h
	X = i + 1
	Z = a5
	goto u
o:
	aB = -1
	D = 1
	aC = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	E = (D + aC) & int32(int64(aB<<(uint(av)%32))^int64(aB))
	aE = h + E<<2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF&aD != 0 {
		D = D + aD
		aC = E
		goto y
	}
	F = E
	aG = aF
	G = aE
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bQ
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bP
	goto b
q:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bj
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = c + 20
	if q == j {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
d:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(K == j)|base.B2i32(K == J) == J {
		goto B
	}
C:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = d + 20
	if aN == k {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
e:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(P == k)|base.B2i32(P == O) == O {
		goto E
	}
F:
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != p {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	if Q != 0 {
		goto G
	}
	u = l
H:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bC
	if base.B2i32(u == 0)|base.B2i32(u == p) != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bD)+48)), base.Ui32(bE<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if H == 0 {
		goto d
	}
	r = q
	I = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	aL = 4
	aM = r + aL
	if uint32(aM) < uint32(q+H<<2) {
		r = aM
		I = I + aL
		goto I
	}
	goto d
B:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bn)+48)), base.Ui32(bo<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if L == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = aO
	N = j
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	aP = 4
	aQ = s + aP
	if uint32(aQ) < uint32(aO+L<<2) {
		s = aQ
		N = N + aP
		goto J
	}
	goto e
E:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bv)+48)), base.Ui32(bw<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	t = l
	R = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	aR = 4
	aS = t + aR
	if uint32(aS) < uint32(l+Q<<2) {
		t = aS
		R = R + aR
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = bB
	goto H
s:
	v = U
	V = aV
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	aW = 4
	aX = v + aW
	if uint32(aX) < uint32(U+S<<2) {
		v = aX
		V = V + aW
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = bK
	goto t
v:
	a2 = 1
	bW = base.I32_div_u_s(a1|2, int32(3))
	Y = a2 << (uint(0-base.I32_clz(bW-a2)) % 32)
	goto w
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, g, h, cA, aV, aW, cB, aX, cC, aY, aZ, G, cD, a0, a1 int32
	var cE, x, cF, af, y, cG, ag, a2, a3, cH, a4, a5, cI, cJ, cK, c int32
	var cL, cM, a6, H, r, cN, a7, a8, cO, a9, ba, cP, bb, bc, bd, ah int32
	var be, i, bf, ai, j, bg, aj, I, J, cQ, ak, K, cR, al, L, cS int32
	var am, an, bh, N, O, P, bi, cT, cU, ao, cV, cW, ap, aq, bj, ar int32
	var cX, cY, bk, bl, o, bm, bn, cZ, bo, bp, c0, z, c1, as, A, c2 int32
	var at, bq, br, c3, bs, bt, c4, c5, c6, d, c7, c8, bu, Q, s, c9 int32
	var bv, bw, da, bx, by, db, bz, bA, bB, au, bC, k, bD, av, l, bE int32
	var aw, R, dc, dd, ax, t, bF, de, ay, bG, S, az, bH, B, aA, aB int32
	var bI, T, C, bJ, df, dg, bK, bL, bM, dh, di, bN, aC, bO, bP, bQ int32
	var dj, dk, aD, U, dl, bR, dm, dn, bS, bT, f, do, bU, bV, dp, D int32
	var dq, aE, E, dr, aF, bW, bX, ds, bY, bZ, dt, du, dv, e, dw, dx int32
	var b0, V, u, dy, b1, b2, dz, b3, b4, dA, b5, b6, b7, aG, b8, n int32
	var b9, aH, ca, cb, cc, aI, W, dB, dC, aJ, p, cd, dD, aK, ce, X int32
	var aL, cf, aM, Y, Z, q, cg, ch, ci, cj, dE, aN, ck, aO, aP, cl int32
	var aa, cm, ab, aQ, cn, ac, dF, dG, co, cp, dH, dI, cq, cr, dJ, dK int32
	var aR, cs, dL, dM, aS, ct, cu, cv, ad, aT, cw, dN, dO, cx, cy, aU int32
	var ae, dP, cz, dQ, F int32
	_, _ = cC, dn
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if g == 0 {
		F = v
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if h == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = 8
	aW = cA & aV
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	aX = cB & aV
	if aX == 0 {
		goto t
	}
	if aW != 0 {
		goto u
	}
	o = g
	bm = l1
v:
	bn = 0
	if 32769 <= uint32(o) {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1313)))
	if uint32(bn) < uint32(c1) {
		goto x
	}
	m.StepsLeft = b - 1
	c6 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = c6
c:
	if d != 0 {
		goto y
	}
z:
	bC = 0
A:
	k = bC
d:
	if k == 0 {
		F = bn
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bm)))
	l = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bD != l {
		goto e
	}
	if aX != 0 {
		goto B
	}
	bE = l1
C:
	aw = *(*int32)(unsafe.Add(a, uint32(bE)))
	R = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bD) < 3 {
		goto D
	}
	ax = dd
E:
	if ax != 0 {
		goto F
	}
	t = 4
G:
	if l == 0 {
		goto m
	}
	bF = l << 2
	if bF != 0 {
		goto H
	}
I:
	S = t
	az = l - 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bH - 1
	if bH != 0 {
		goto m
	}
	if az != 0 {
		S = S + 4
		az = az - 1
		goto J
	}
m:
	if uint32(R) < uint32(o) {
		goto K
	}
	B = o
L:
	if uint32(l) < uint32(B) {
		goto b
	}
	if R == 0 {
		goto n
	}
	if uint32(R) < 3 {
		goto M
	}
	aA = dc
N:
	if aA != 0 {
		goto O
	}
	aB = 4
P:
	bI = 0
	if B != 1 {
		goto Q
	}
	bO = bI
R:
	bP = bO << 2
	bQ = t + bP
	dj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dk = *(*int32)(unsafe.Add(a, uint32(bP+aB)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dj & (dk ^ -1)
n:
	if l == 0 {
		goto o
	}
	aD = l - 1
	U = t
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	bR = dl + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto o
	}
	if aD != 0 {
		aD = aD - 1
		U = U + 4
		goto S
	}
o:
	m.StepsLeft = b - 1
	dm = Fn5355(m, l0, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return dm
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return F
s:
	m.StepsLeft = b
	return w
u:
	dn = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto T
	}
	bS = v
U:
	bT = 0
	f = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if 32769 <= uint32(f) {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1313)))
	if uint32(bT) < uint32(dq) {
		goto W
	}
	m.StepsLeft = b - 1
	dv = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = dv
f:
	if e != 0 {
		goto X
	}
Y:
	b8 = 0
Z:
	n = b8
g:
	if n == 0 {
		F = bT
		goto a
	}
	if uint32(g) < uint32(h) {
		goto aa
	}
	b9 = l1
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if uint32(ca) < uint32(f) {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cb != f {
		goto e
	}
	if uint32(g) < uint32(h) {
		goto ac
	}
	cc = l2
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(cc)))
	W = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cb) < 3 {
		goto ae
	}
	aJ = dC
af:
	if aJ != 0 {
		goto ag
	}
	p = 4
ah:
	if f == 0 {
		goto p
	}
	cd = f << 2
	if cd != 0 {
		goto ai
	}
aj:
	X = p
	aL = f - 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cf - 1
	if cf != 0 {
		goto p
	}
	if aL != 0 {
		X = X + 4
		aL = aL - 1
		goto ak
	}
p:
	if uint32(f) < uint32(W) {
		goto b
	}
	if W != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aW != 0 {
		goto an
	}
	cC = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto ao
	}
	aY = w
ap:
	aZ = 0
	G = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if 32769 <= uint32(G) {
		goto aq
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1313)))
	if uint32(aZ) < uint32(cF) {
		goto ar
	}
	m.StepsLeft = b - 1
	cK = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = cK
h:
	if c != 0 {
		goto as
	}
at:
	be = 0
au:
	i = be
i:
	if i == 0 {
		F = aZ
		goto a
	}
	if uint32(g) < uint32(h) {
		goto av
	}
	bf = l2
aw:
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(g) < uint32(h) {
		goto ax
	}
	bg = l1
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(bg)))
	I = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if uint32(I) < uint32(j) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(J) < uint32(j) {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(I) < 3 {
		goto az
	}
	ak = cQ
aA:
	if ak != 0 {
		goto aB
	}
	K = 4
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(J) < 3 {
		goto aD
	}
	al = cR
aE:
	if al != 0 {
		goto aF
	}
	L = 4
aG:
	if j == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(j) < 3 {
		goto aH
	}
	am = cS
aI:
	if am != 0 {
		goto aJ
	}
	an = 4
aK:
	bh = 0
	if j != 1 {
		goto aL
	}
	bj = bh
aM:
	ar = bj << 2
	cX = *(*int32)(unsafe.Add(a, uint32(K+ar)))
	cY = *(*int32)(unsafe.Add(a, uint32(ar+an)))
	*(*int32)(unsafe.Add(a, uint32(L+ar))) = cX | cY
q:
	if I != J {
		goto e
	}
	if j == I {
		goto aN
	}
	bk = (J - j) << 2
	if bk == 0 {
		goto aO
	}
	bl = j << 2
	base.MemoryCopy(m, L+bl, K+bl, bk)
	m.StepsLeft = b
	return i
an:
	o = h
	bm = l2
	goto v
ao:
	aY = v
	goto ap
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cD + a0
	a1 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, a1)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cE - a0
	i = a1
	goto i
ar:
	af = x + 1424
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = ag + 24
	if !(uint32(a2) <= uint32(cG)) {
		m.StepsLeft = b - 1
		cJ = Fn3395(m, l0, 1, 42, 16, af)
		a = m.M
		b = m.StepsLeft
		c = cJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | a3
	cH = *(*int32)(unsafe.Add(a, uint32(x)+1440))
	a4 = cH + a3
	*(*int32)(unsafe.Add(a, uint32(x)+1440)) = a4
	a5 = ag + 8
	if a4 != 200 {
		c = a5
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(x)+1432)) = cI
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = af
	c = a5
	goto h
as:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cL = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(cL))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if uint32(G) < 3 {
		be = c
		goto au
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	H = (G<<2 + 7) & 524280
	if base.B2i32(a6 == 0)|base.B2i32(1024 < uint32(H)) != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = a7 + H
	if uint32(cN) < uint32(a8) {
		goto aP
	}
	bb = a7
	bc = a8
aQ:
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	i = c
	goto i
j:
	m.StepsLeft = b - 1
	bd = Fn3406(m, cM+996, H, base.B2i32(a6 != 0))
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ah))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	goto at
aP:
	m.StepsLeft = b - 1
	cO = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if cO != 99 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = a9 + H
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(cP) < uint32(ba) {
		goto j
	}
	bb = a9
	bc = ba
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	i = c
	goto i
av:
	bf = l1
	goto aw
ax:
	bg = l2
	goto ay
az:
	ak = aj + 8
	goto aA
aB:
	K = ak
	goto aC
aD:
	al = i + 8
	goto aE
aF:
	L = al
	goto aG
aH:
	am = ai + 8
	goto aI
aJ:
	an = am
	goto aK
aL:
	N = an
	O = K
	P = L
	bi = bh
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cT | cU
	ao = 4
	cV = *(*int32)(unsafe.Add(a, uint32(O+ao)))
	cW = *(*int32)(unsafe.Add(a, uint32(N+ao)))
	*(*int32)(unsafe.Add(a, uint32(P+ao))) = cV | cW
	ap = 8
	aq = bi + 2
	if j&-2 != aq {
		N = N + ap
		O = O + ap
		P = P + ap
		bi = aq
		goto aS
	}
	if j&1 == 0 {
		goto q
	}
	bj = aq
	goto aM
aN:
	m.StepsLeft = b
	return i
aO:
	m.StepsLeft = b
	return i
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cZ + bo
	bp = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bp)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c0 - bo
	k = bp
	goto d
x:
	as = z + 1424
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = at + 24
	if !(uint32(bq) <= uint32(c2)) {
		m.StepsLeft = b - 1
		c5 = Fn3395(m, l0, 1, 42, 16, as)
		a = m.M
		b = m.StepsLeft
		d = c5
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	br = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = as | br
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+1440))
	bs = c3 + br
	*(*int32)(unsafe.Add(a, uint32(z)+1440)) = bs
	bt = at + 8
	if bs != 200 {
		d = bt
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1432)) = c4
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = as
	d = bt
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	c7 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(c7))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if uint32(o) < 3 {
		bC = d
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bu = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	Q = (o<<2 + 7) & 524280
	if base.B2i32(bu == 0)|base.B2i32(1024 < uint32(Q)) != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = bv + Q
	if uint32(c9) < uint32(bw) {
		goto aT
	}
	bz = bv
	bA = bw
aU:
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
	k = d
	goto d
k:
	m.StepsLeft = b - 1
	bB = Fn3406(m, c8+996, Q, base.B2i32(bu != 0))
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(au))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	goto z
aT:
	m.StepsLeft = b - 1
	da = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if da != 99 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	by = bx + Q
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(db) < uint32(by) {
		goto k
	}
	bz = bx
	bA = by
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	k = d
	goto d
B:
	bE = l2
	goto C
D:
	ax = k + 8
	goto E
F:
	t = ax
	goto G
H:
	de = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(l) < 3 {
		goto aW
	}
	ay = de
aX:
	if ay != 0 {
		goto aY
	}
	bG = 4
aZ:
	base.MemoryCopy(m, t, bG, bF)
	goto I
aW:
	ay = av + 8
	goto aX
aY:
	bG = ay
	goto aZ
K:
	B = R
	goto L
M:
	aA = aw + 8
	goto N
O:
	aB = aA
	goto P
Q:
	T = aB
	C = t
	bJ = bI
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	bK = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df & (dg ^ bK)
	bL = 4
	bM = C + bL
	dh = *(*int32)(unsafe.Add(a, uint32(bM)))
	di = *(*int32)(unsafe.Add(a, uint32(T+bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dh & (di ^ bK)
	bN = 8
	aC = bJ + 2
	if B&-2 != aC {
		T = T + bN
		C = C + bN
		bJ = aC
		goto a0
	}
	if B&1 == 0 {
		goto n
	}
	bO = aC
	goto R
T:
	bS = w
	goto U
V:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = do + bU
	bV = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bV)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dp - bU
	n = bV
	goto g
W:
	aE = D + 1424
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	bW = aF + 24
	if !(uint32(bW) <= uint32(dr)) {
		m.StepsLeft = b - 1
		du = Fn3395(m, l0, 1, 42, 16, aE)
		a = m.M
		b = m.StepsLeft
		e = du
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE | bX
	ds = *(*int32)(unsafe.Add(a, uint32(D)+1440))
	bY = ds + bX
	*(*int32)(unsafe.Add(a, uint32(D)+1440)) = bY
	bZ = aF + 8
	if bY != 200 {
		e = bZ
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(D)+1432)) = dt
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = aE
	e = bZ
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	dw = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dw))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	if uint32(f) < 3 {
		b8 = e
		goto Z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b0 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	V = (f<<2 + 7) & 524280
	if base.B2i32(b0 == 0)|base.B2i32(1024 < uint32(V)) != 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	b2 = b1 + V
	if uint32(dy) < uint32(b2) {
		goto a1
	}
	b5 = b1
	b6 = b2
a2:
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b5
	n = e
	goto g
l:
	m.StepsLeft = b - 1
	b7 = Fn3406(m, dx+996, V, base.B2i32(b0 != 0))
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aG))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG
	goto Y
a1:
	m.StepsLeft = b - 1
	dz = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if dz != 99 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	b4 = b3 + V
	dA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dA) < uint32(b4) {
		goto l
	}
	b5 = b3
	b6 = b4
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b7
	n = e
	goto g
aa:
	b9 = l2
	goto ab
ac:
	cc = l1
	goto ad
ae:
	aJ = n + 8
	goto af
ag:
	p = aJ
	goto ah
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(ca) < 3 {
		goto a4
	}
	aK = dD
a5:
	if aK != 0 {
		goto a6
	}
	ce = 4
a7:
	base.MemoryCopy(m, p, ce, cd)
	goto aj
a4:
	aK = aH + 8
	goto a5
a6:
	ce = aK
	goto a7
a8:
	cj = q + p
	dE = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = dE & (cg - 1)
	if Z == 0 {
		goto r
	}
	aN = 0
	ck = 1
	aO = aN - Z
	if uint32(aO) <= uint32(ck) {
		goto a9
	}
	aP = aO
ba:
	cl = aP & 3
	if 4 <= uint32(aO) {
		goto bb
	}
	ct = aN
bc:
	cu = ct << 2
	cv = 4
	ad = p + cu + q + cv
	aT = cu + Y + q + cv
	cw = cl
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dN & dO
	cx = 4
	cy = cw - 1
	if cy != 0 {
		ad = ad + cx
		aT = aT + cx
		cw = cy
		goto bd
	}
r:
	aU = f - 1
	ae = p
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ae)))
	cz = dP + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		goto bf
	}
	if aU != 0 {
		aU = aU - 1
		ae = ae + 4
		goto be
	}
bf:
	m.StepsLeft = b - 1
	dQ = Fn5355(m, l0, n)
	a = m.M
	b = m.StepsLeft
	F = dQ
	goto a
al:
	if uint32(W) < 3 {
		goto bg
	}
	aM = dB
bh:
	if aM != 0 {
		goto bi
	}
	Y = 4
bj:
	Z = 1 - W
	q = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if cg != 0 {
		goto a8
	}
	ch = 1
	ci = Z + ch
	if ci != ch {
		Z = ci
		q = q + 4
		goto bk
	}
	goto am
bg:
	aM = aI + 8
	goto bh
bi:
	Y = aM
	goto bj
a9:
	aP = ck
	goto ba
bb:
	aa = q
	cm = aN
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa + p
	aQ = 4
	cn = ab + aQ
	ac = aa + Y
	dF = *(*int32)(unsafe.Add(a, uint32(ac+aQ)))
	dG = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = dF & dG
	co = 8
	cp = ab + co
	dH = *(*int32)(unsafe.Add(a, uint32(ac+co)))
	dI = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = dH & dI
	cq = 12
	cr = ab + cq
	dJ = *(*int32)(unsafe.Add(a, uint32(ac+cq)))
	dK = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = dJ & dK
	aR = 16
	cs = ab + aR
	dL = *(*int32)(unsafe.Add(a, uint32(ac+aR)))
	dM = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = dL & dM
	aS = cm + aQ
	if aP&-4 != aS {
		aa = aa + aR
		cm = aS
		goto bl
	}
	if cl == 0 {
		goto r
	}
	ct = aS
	goto bc
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, g, aT, h, B, de, aU, aV, s, df, e, t, dg, Z, aW, aX int32
	var dh, aY, aZ, di, aa, dj, u, a0, ab, a1, a2, dk, dl, a3, dm, dn int32
	var do, dp, j, dq, ac, a4, a5, dr, a6, ds, ad, a7, a8, dt, du, a9 int32
	var ba, dv, C, ae, bb, dw, af, dx, k, bc, dy, bd, dz, ag, be, bf int32
	var D, ah, bg, bh, bi, E, ai, dA, aj, bj, bk, bl, bm, v, dB, f int32
	var w, dC, ak, bn, bo, dD, bp, bq, dE, al, dF, x, br, am, bs, bt int32
	var dG, dH, bu, dI, dJ, dK, dL, l, dM, an, bv, bw, dN, bx, dO, ao int32
	var by, bz, dP, dQ, bA, bB, dR, F, ap, bC, dS, aq, dT, i, bD, G int32
	var dU, bE, bF, dV, y, dW, ar, z, dX, as, bG, bH, dY, bI, bJ, dZ int32
	var d0, d1, d, bK, d2, bL, H, p, d3, bM, bN, d4, bO, bP, d5, bQ int32
	var bR, bS, at, bT, c, I, au, bU, d6, av, bV, bW, bX, bY, J, K int32
	var bZ, b0, L, aw, b1, b2, N, ax, b3, b4, b5, O, ay, d7, az, b6 int32
	var b7, b8, b9, ca, d8, aA, cb, cc, cd, ce, P, Q, R, d9, n, cf int32
	var aB, cg, ch, S, aC, ci, cj, ck, T, aD, ea, A, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, U, aE, cw, cx, cy, cz, cA, cB, cC int32
	var cD, V, q, o, eb, r, aF, W, cE, ec, X, aG, aH, aI, aJ, cF int32
	var aK, aL, cG, cH, aM, cI, cJ, aN, aO, cK, aP, cL, cM, cN, cO, cP int32
	var aQ, aR, cQ, cR, cS, ed, cT, ee int32
	var ef, cU, cV, cW, cX, Y, cY, cZ, c0, c1, c2, c3, c4, eg, c5, c6 int64
	var c7, c8, c9, eh, da, db, dc, dd int64
	aS = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aT
	B = aT
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if de != 48 {
		goto C
	}
	aU = 1
	aV = h + aU
	if aV != g {
		h = aV
		B = B + aU
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1313)))
	if df != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	dx = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	k = dx
g:
	if k == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	bc = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(bc))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bc
	m.StepsLeft = b
	return k
C:
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[25]))))
	cU = ef * base.I64_extend_i32_u(g-B)
	cV = cU - 1
	if 33554432 <= uint64(cV) {
		goto F
	}
	if uint64(cU) <= 1024 {
		goto G
	}
	G = base.I32_wrap_i64(int64(uint64(cV)>>10)) + 1
	if 32769 <= uint32(G) {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1313)))
	if 0 < uint32(dW) {
		goto I
	}
	m.StepsLeft = b - 1
	d1 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = d1
h:
	if d != 0 {
		goto J
	}
K:
	bT = 0
L:
	c = bT
i:
	if c != 0 {
		goto M
	}
	cT = 0
N:
	m.StepsLeft = b
	return cT
D:
	e = s + 1424
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aW = Z + 24
	if uint32(aW) <= uint32(dg) {
		goto O
	}
	aa = 1
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	a0 = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if a0 == 99 {
		goto P
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dn+832, a0)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, _consts[26]))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(dj+do))))
	if dp != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = ac + 8
	a5 = ac + 24
	if uint32(a5) <= uint32(dq) {
		goto Q
	}
	m.StepsLeft = b - 1
	ds = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if ds != 99 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = ad + 8
	a8 = ad + 24
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(dt) < uint32(a8) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa | e
	du = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = du + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a9
	if a9 != 200 {
		C = a7
		goto b
	}
	ba = a7
R:
	ae = j
	bb = ba
S:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(ae)+156)) = e
	af = bb
n:
	k = af
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e | aX
	dh = *(*int32)(unsafe.Add(a, uint32(s)+1440))
	aY = dh + aX
	*(*int32)(unsafe.Add(a, uint32(s)+1440)) = aY
	aZ = Z + 8
	if aY != 200 {
		k = aZ
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(s)+1432)) = di
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = e
	k = aZ
	goto g
b:
	af = C
	goto n
P:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = ab + 8
	a2 = ab + 24
	dk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dk) < uint32(a2) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | e
	dl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = dl + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a3
	if a3 != 200 {
		C = a1
		goto b
	}
	ae = u
	bb = a1
	goto S
T:
	af = 0
	goto n
a:
	m.StepsLeft = b - 1
	dv = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	C = dv
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa | e
	dr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = dr + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a6
	if a6 == 200 {
		ba = a4
		goto R
	}
	C = a4
	goto b
E:
	m.StepsLeft = b
	return 0
F:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dy + bd
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, 0, bd)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dz - 1
	m.StepsLeft = b
	return 0
c:
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ee)
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if uint32(g) <= uint32(h) {
		bm = aS
		goto o
	}
	ag = h
	be = aS
	bf = 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32((D-48)&255) < 10 {
		ah = -48
		goto p
	}
	if uint32((D-97)&255) < 26 {
		ah = -87
		goto p
	}
	if 25 < uint32((D-65)&255) {
		goto q
	}
	ah = -55
p:
	bg = ah + D
	if uint32(l2) <= uint32(bg) {
		goto q
	}
	bh = 0
	cW = base.I64_extend_i32_u(be) * base.I64_extend_i32_u(l2)
	bi = base.I32_wrap_i64(int64(uint64(cW) >> 32))
	if bi != 0 {
		goto V
	}
	E = base.I32_wrap_i64(cW)
W:
	ai = bg + E
	dA = base.B2i32(uint32(ai) < uint32(E))
	if uint32(ai) < uint32(E) {
		goto X
	}
	aj = ai
Y:
	bj = 0
	bk = base.B2i32(dA|base.B2i32(bi != bj) == bj) & bf
	bl = ag + 1
	if bl != g {
		ag = bl
		be = aj
		bf = bk
		goto U
	}
	if bk != 0 {
		bm = aj
		goto o
	}
	goto d
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if dB != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	dT = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = dT
j:
	if i == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	if l3 != 0 {
		goto ab
	}
	bD = 0
ac:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bD))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	m.StepsLeft = b
	return i
q:
	goto c
V:
	E = bh
	goto W
X:
	aj = bh
	goto Y
Z:
	f = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = ak + 24
	if uint32(bn) <= uint32(dC) {
		goto ad
	}
	al = 1
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	br = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if br == 99 {
		goto ae
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dI != 0 {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dJ+832, br)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, _consts[26]))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dF+dK))))
	if dL != 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	bv = an + 8
	bw = an + 24
	if uint32(bw) <= uint32(dM) {
		goto af
	}
	m.StepsLeft = b - 1
	dO = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if dO != 99 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	by = ao + 8
	bz = ao + 24
	dP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(dP) < uint32(bz) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	*(*int32)(unsafe.Add(a, uint32(ao))) = al | f
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bA
	if bA != 200 {
		F = by
		goto f
	}
	bB = by
ag:
	ap = l
	bC = bB
ah:
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(ap)+156)) = f
	aq = bC
r:
	i = aq
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f | bo
	dD = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	bp = dD + bo
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = bp
	bq = ak + 8
	if bp != 200 {
		i = bq
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = dE
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = f
	i = bq
	goto j
f:
	aq = F
	goto r
ae:
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	bs = am + 8
	bt = am + 24
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(dG) < uint32(bt) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	*(*int32)(unsafe.Add(a, uint32(am))) = al | f
	dH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = dH + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bu
	if bu != 200 {
		F = bs
		goto f
	}
	ap = x
	bC = bs
	goto ah
ai:
	aq = 0
	goto r
e:
	m.StepsLeft = b - 1
	dR = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	F = dR
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	*(*int32)(unsafe.Add(a, uint32(an))) = al | f
	dN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = dN + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bx
	if bx == 200 {
		bB = bv
		goto ag
	}
	F = bv
	goto f
aa:
	m.StepsLeft = b
	return 0
ab:
	bD = 8
	goto ac
aj:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dU + bE
	bF = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bF)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dV - bE
	c = bF
	goto i
I:
	ar = y + 1424
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	bG = as + 24
	if !(uint32(bG) <= uint32(dX)) {
		m.StepsLeft = b - 1
		d0 = Fn3395(m, l0, 1, 42, 16, ar)
		a = m.M
		b = m.StepsLeft
		d = d0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bG
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | bH
	dY = *(*int32)(unsafe.Add(a, uint32(y)+1440))
	bI = dY + bH
	*(*int32)(unsafe.Add(a, uint32(y)+1440)) = bI
	bJ = as + 8
	if bI != 200 {
		d = bJ
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1432)) = dZ
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = ar
	d = bJ
	goto h
J:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l3 != 0 {
		goto ak
	}
	bK = 0
al:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bK))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if uint32(G) < 3 {
		bT = d
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	H = (G<<2 + 7) & 524280
	if base.B2i32(bL == 0)|base.B2i32(1024 < uint32(H)) != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = bM + H
	if uint32(d3) < uint32(bN) {
		goto am
	}
	bQ = bM
	bR = bN
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ
	c = d
	goto i
ak:
	bK = 8
	goto al
k:
	m.StepsLeft = b - 1
	bS = Fn3406(m, d2+996, H, base.B2i32(bL != 0))
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(at))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	goto K
am:
	m.StepsLeft = b - 1
	d4 = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if d4 != 99 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	bP = bO + H
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(d5) < uint32(bP) {
		goto k
	}
	bQ = bO
	bR = bP
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	c = d
	goto i
M:
	I = c + 8
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au == 0 {
		goto s
	}
	bU = au << 2
	if bU == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(au) < 3 {
		goto ap
	}
	av = d6
aq:
	if av != 0 {
		goto ar
	}
	bV = 4
as:
	base.MemoryFill(m, bV, int32(0), bU)
s:
	bW = 0
	if base.B2i32(int32(1)<<(uint(l2)%32)&65556 == bW)|base.B2i32(16 < uint32(l2)) == bW {
		goto at
	}
	if uint32(h) < uint32(g) {
		goto au
	}
av:
	m.StepsLeft = b - 1
	ed = Fn5355(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cT = ed
	goto N
ap:
	av = I
	goto aq
ar:
	bV = av
	goto as
at:
	if uint32(g) <= uint32(h) {
		goto aw
	}
	bX = int32(base.Ui32(int32(32)) >> (uint(base.I32_clz((base.I32_clz(l2|1)&30^31)<<24)^7) % 32))
	bY = 0
	J = bY
	K = g
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 0
	b0 = K + (bY - B)
	if uint32(bX) < uint32(b0) {
		goto ay
	}
	L = b0
az:
	if L == 0 {
		b9 = bZ
		goto t
	}
	aw = 0 - L
	b1 = bZ
	b2 = 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aw+K))))
	if uint32((N-48)&255) < 10 {
		ax = -48
		goto u
	}
	if uint32((N-97)&255) < 26 {
		ax = -87
		goto u
	}
	if 25 < uint32((N-65)&255) {
		goto v
	}
	ax = -55
u:
	b3 = ax + N
	if uint32(l2) <= uint32(b3) {
		goto v
	}
	b4 = 0
	cX = base.I64_extend_i32_u(b1) * base.I64_extend_i32_u(l2)
	b5 = base.I32_wrap_i64(int64(uint64(cX) >> 32))
	if b5 != 0 {
		goto aB
	}
	O = base.I32_wrap_i64(cX)
aC:
	ay = b3 + O
	d7 = base.B2i32(uint32(ay) < uint32(O))
	if uint32(ay) < uint32(O) {
		goto aD
	}
	az = ay
aE:
	b6 = 0
	b7 = base.B2i32(d7|base.B2i32(b5 != b6) == b6) & b2
	b8 = aw + 1
	if b8 != 0 {
		aw = b8
		b1 = az
		b2 = b7
		goto aA
	}
	if b7 != 0 {
		b9 = az
		goto t
	}
	goto d
aw:
	m.StepsLeft = b
	return c
aF:
	m.StepsLeft = b
	return c
t:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ca) <= uint32(J) {
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(ca) < 3 {
		goto aG
	}
	aA = d8
aH:
	if aA != 0 {
		goto aI
	}
	cb = 4
aJ:
	*(*int32)(unsafe.Add(a, uint32(J<<2+cb))) = b9
	cc = K - L
	if uint32(h) < uint32(cc) {
		J = J + 1
		K = cc
		goto ax
	}
	goto aF
ay:
	L = bX
	goto az
v:
	goto c
aB:
	O = b4
	goto aC
aD:
	az = b4
	goto aE
aG:
	aA = I
	goto aH
aI:
	cb = aA
	goto aJ
au:
	cd = l2 << 3
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[28]))))
	Y = base.I64_extend_i32_u(l2)
	Q = h
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = g - Q
	d9 = base.B2i32(uint32(R) < uint32(P))
	if uint32(R) < uint32(P) {
		goto aL
	}
	n = P
aM:
	if n != 0 {
		goto aN
	}
	if uint32(R) < uint32(P) {
		goto aO
	}
	cx = ce
aP:
	V = cx
	q = 0
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) < 3 {
		goto aQ
	}
	aF = eb
aR:
	if aF != 0 {
		goto aS
	}
	W = 4
aT:
	cE = 0
	if o == cE {
		aQ = q
		aR = cE
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(X) < 3 {
		goto aU
	}
	aG = ec
aV:
	if aG != 0 {
		goto aW
	}
	aH = 4
aX:
	c3 = base.I64_extend_i32_u(V)
	if uint32(r) < uint32(X) {
		goto aY
	}
	aN = aH
	aO = W
	cK = q
	aP = X
	c9 = c2
	cL = o
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto x
	}
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	da = eh * c3
	db = c9 + base.I64_extend_i32_u(cK) + da&4294967295
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(db)
	dc = 32
	cM = base.I32_wrap_i64(int64(uint64(db) >> (uint(dc) % 64)))
	cN = 1
	cO = 4
	dd = int64(uint64(da) >> (uint(dc) % 64))
	cP = cL - cN
	if cP != 0 {
		aN = aN + cO
		aO = aO + cO
		cK = cM
		aP = aP - cN
		c9 = dd
		cL = cP
		goto aZ
	}
	aQ = cM
	aR = base.I32_wrap_i64(dd)
w:
	if uint32(r) <= uint32(o) {
		goto m
	}
	cQ = W + o<<2
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aR + aQ
	if uint32(r) <= uint32(o+1) {
		goto m
	}
	cR = (r + (o ^ -1)) << 2
	if cR == 0 {
		goto m
	}
	base.MemoryFill(m, cQ+4, int32(0), cR)
m:
	cS = Q + n
	if uint32(cS) < uint32(g) {
		Q = cS
		goto aK
	}
	goto av
y:
	if cD != 0 {
		V = cC
		q = A
		goto l
	}
	goto d
z:
	c1 = base.I64_extend_i32_u(cy) * Y
	cA = base.I32_wrap_i64(int64(uint64(c1) >> 32))
	if cA != 0 {
		goto a0
	}
	cB = base.I32_wrap_i64(c1)
a1:
	cC = cB
	cD = base.B2i32(cA == 0) & cz
	goto y
a2:
	if cr&cq == 0 {
		cC = U
		cD = aE
		goto y
	}
	cy = U
	cz = aE
	goto z
aL:
	n = R
	goto aM
aN:
	cf = 1
	aB = Q
	cg = n
	ch = 0
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((S-48)&255) < 10 {
		aC = -48
		goto A
	}
	if uint32((S-97)&255) < 26 {
		aC = -87
		goto A
	}
	if 25 < uint32((S-65)&255) {
		goto c
	}
	aC = -55
A:
	ci = aC + S
	if uint32(l2) <= uint32(ci) {
		goto c
	}
	cj = 0
	cY = base.I64_extend_i32_u(ch) * Y
	ck = base.I32_wrap_i64(int64(uint64(cY) >> 32))
	if ck != 0 {
		goto a4
	}
	T = base.I32_wrap_i64(cY)
a5:
	aD = ci + T
	ea = base.B2i32(uint32(aD) < uint32(T))
	if uint32(aD) < uint32(T) {
		goto a6
	}
	A = aD
a7:
	cl = 0
	cm = base.B2i32(ea|base.B2i32(ck != cl) == cl) & cf
	cn = 1
	co = cg - cn
	if co != 0 {
		cf = cm
		aB = aB + cn
		cg = co
		ch = A
		goto a3
	}
	if cm == 0 {
		goto d
	}
	if d9 == 0 {
		goto a8
	}
	if n == 1 {
		goto a9
	}
	cp = 1
	if n == 2 {
		goto ba
	}
	cq = 1
	cr = n - cq
	cs = l2
	ct = cr & -2
	cu = cp
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.I64_extend_i32_u(cs) * Y
	c0 = cZ & 4294967295 * Y
	cv = base.I32_wrap_i64(int64(uint64(cZ|c0) >> 32))
	if cv != 0 {
		goto bc
	}
	U = base.I32_wrap_i64(c0)
bd:
	aE = base.B2i32(cv == 0) & cu
	cw = ct - 2
	if cw != 0 {
		cs = U
		ct = cw
		cu = aE
		goto bb
	}
	goto a2
a4:
	T = cj
	goto a5
a6:
	A = cj
	goto a7
a8:
	V = ce
	q = A
	goto l
a9:
	V = l2
	q = A
	goto l
ba:
	cy = l2
	cz = cp
	goto z
bc:
	U = 0
	goto bd
aO:
	cx = l2
	goto aP
a0:
	cB = 0
	goto a1
aQ:
	aF = c + 8
	goto aR
aS:
	W = aF
	goto aT
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aG = c + 8
	goto aV
aW:
	aH = aG
	goto aX
aY:
	aI = aH
	aJ = r
	cF = q
	aK = X
	c4 = c2
	aL = W
	cG = o
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto x
	}
	if aJ != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	aQ = cH
	aR = base.I32_wrap_i64(c8)
	goto w
bf:
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	c5 = eg * c3
	c6 = c4 + base.I64_extend_i32_u(cF) + c5&4294967295
	*(*uint32)(unsafe.Add(a, uint32(aL))) = uint32(c6)
	c7 = 32
	cH = base.I32_wrap_i64(int64(uint64(c6) >> (uint(c7) % 64)))
	aM = 1
	cI = 4
	c8 = int64(uint64(c5) >> (uint(c7) % 64))
	cJ = cG - aM
	if cJ == 0 {
		goto bg
	}
	aI = aI + cI
	aJ = aJ - aM
	cF = cH
	aK = aK - aM
	c4 = c8
	aL = aL + cI
	cG = cJ
	goto be
}
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, g, aX, h, B, dc, aY, aZ, s, dd, e, t, de, Y, a0, a1 int32
	var df, a2, a3, dg, Z, dh, u, a4, aa, a5, a6, di, dj, a7, dk, dl int32
	var dm, dn, j, do, ab, a8, a9, dp, ba, dq, ac, bb, bc, dr, ds, bd int32
	var be, dt, C, ad, bf, du, ae, dv, k, bg, dw, bh, dx, af, bi, bj int32
	var D, ag, bk, bl, bm, E, ah, dy, ai, bn, bo, bp, dz, bq, v, dA int32
	var f, w, dB, aj, br, bs, dC, bt, bu, dD, ak, dE, x, bv, al, bw int32
	var bx, dF, dG, by, dH, dI, dJ, dK, l, dL, am, bz, bA, dM, bB, dN int32
	var an, bC, bD, dO, dP, bE, bF, dQ, F, ao, bG, dR, ap, dS, i, bH int32
	var G, dT, bI, bJ, dU, y, dV, aq, z, dW, ar, bK, bL, dX, bM, bN int32
	var dY, dZ, d0, d, bO, d1, bP, H, o, d2, bQ, bR, d3, bS, bT, d4 int32
	var bU, bV, bW, as, bX, c, I, at, bY, d5, au, bZ, b0, b1, b2, J int32
	var K, b3, av, aw, ax, ay, b4, b5, L, az, b6, b7, b8, N, aA, d6 int32
	var aB, b9, ca, cb, d7, cc, cd, d8, aC, ce, cf, cg, O, P, Q, d9 int32
	var p, aD, ch, aE, ci, R, aF, cj, ck, cl, S, aG, ea, A, cm, cn int32
	var co, eb, cp, cq, cr, cs, ct, cu, cv, T, aH, cw, cx, cy, cz, cA int32
	var cB, cC, cD, U, q, n, ec, r, aI, V, cE, ed, W, aJ, aK, aL int32
	var aM, cF, aN, aO, cG, cH, aP, cI, cJ, aQ, aR, cK, aS, cL, cM, cN int32
	var cO, cP, aT, aU, cQ, cR, ee, aV int32
	var ef, cS, cT, cU, cV, X, cW, cX, cY, cZ, c0, c1, c2, eg, c3, c4 int64
	var c5, c6, c7, eh, c8, c9, da, db int64
	aW = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aX
	B = aX
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if dc != 48 {
		goto E
	}
	aY = 2
	aZ = h + aY
	if aZ != g {
		h = aZ
		B = B + aY
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1313)))
	if uint32(l5) < uint32(dd) {
		goto F
	}
	m.StepsLeft = b - 1
	dv = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	k = dv
g:
	if k != 0 {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
		bg = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(bg))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = bg
		m.StepsLeft = b
		return k
	}
a:
	m.StepsLeft = b
	return 0
E:
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(l2&255)+uint32(_consts[25]))))
	cS = ef * base.I64_extend_i32_u(int32(uint32(g-B)>>1))
	cT = cS - 1
	if 33554432 <= uint64(cT) {
		goto G
	}
	if uint64(cS) <= 1024 {
		goto H
	}
	G = base.I32_wrap_i64(int64(uint64(cT)>>10)) + 1
	if 32769 <= uint32(G) {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1313)))
	if uint32(l5) < uint32(dV) {
		goto J
	}
	m.StepsLeft = b - 1
	d0 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = d0
h:
	if d != 0 {
		goto K
	}
L:
	bX = 0
M:
	c = bX
i:
	if c == 0 {
		goto a
	}
	I = c + 8
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if at == 0 {
		goto n
	}
	bY = at << 2
	if bY == 0 {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(at) < 3 {
		goto N
	}
	au = d5
O:
	if au != 0 {
		goto P
	}
	bZ = 4
Q:
	base.MemoryFill(m, bZ, int32(0), bY)
n:
	b0 = 0
	if base.B2i32(int32(1)<<(uint(l2)%32)&65556 == b0)|base.B2i32(16 < uint32(l2)) == b0 {
		goto R
	}
	if uint32(h) < uint32(g) {
		goto S
	}
T:
	m.StepsLeft = b - 1
	ee = Fn5355(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = ee
o:
	m.StepsLeft = b
	return aV
F:
	e = s + 1424
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	de = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = Y + 24
	if uint32(a0) <= uint32(de) {
		goto U
	}
	Z = 1
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	a4 = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if a4 == 99 {
		goto V
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dk != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dl+832, a4)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, _consts[26]))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dh+dm))))
	if dn != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = ab + 8
	a9 = ab + 24
	if uint32(a9) <= uint32(do) {
		goto W
	}
	m.StepsLeft = b - 1
	dq = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if dq != 99 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = ac + 8
	bc = ac + 24
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(dr) < uint32(bc) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z | e
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = ds + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bd
	if bd != 200 {
		C = bb
		goto c
	}
	be = bb
X:
	ad = j
	bf = be
Y:
	du = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(ad)+156)) = e
	ae = bf
p:
	k = ae
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e | a1
	df = *(*int32)(unsafe.Add(a, uint32(s)+1440))
	a2 = df + a1
	*(*int32)(unsafe.Add(a, uint32(s)+1440)) = a2
	a3 = Y + 8
	if a2 != 200 {
		k = a3
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(s)+1432)) = dg
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = e
	k = a3
	goto g
c:
	ae = C
	goto p
V:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = aa + 8
	a6 = aa + 24
	di = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(di) < uint32(a6) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | e
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = dj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	if a7 != 200 {
		C = a5
		goto c
	}
	ad = u
	bf = a5
	goto Y
Z:
	ae = 0
	goto p
b:
	m.StepsLeft = b - 1
	dt = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	C = dt
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z | e
	dp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ba = dp + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ba
	if ba == 200 {
		be = a8
		goto X
	}
	C = a8
	goto c
G:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dw + bh
	m.StepsLeft = b - 1
	Fn11038(m, l0, 695, 0, bh)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dx - 1
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if uint32(g) <= uint32(h) {
		bq = aW
		goto q
	}
	af = h
	bi = aW
	bj = 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if uint32((D-48)&65535) < 10 {
		ag = -48
		goto r
	}
	if uint32((D-97)&65535) < 26 {
		ag = -87
		goto r
	}
	if 25 < uint32((D-65)&65535) {
		goto s
	}
	ag = -55
r:
	bk = ag + D
	if uint32(l2) <= uint32(bk) {
		goto s
	}
	bl = 0
	cU = base.I64_extend_i32_u(bi) * base.I64_extend_i32_u(l2)
	bm = base.I32_wrap_i64(int64(uint64(cU) >> 32))
	if bm != 0 {
		goto ab
	}
	E = base.I32_wrap_i64(cU)
ac:
	ah = bk + E
	dy = base.B2i32(uint32(ah) < uint32(E))
	if uint32(ah) < uint32(E) {
		goto ad
	}
	ai = ah
ae:
	bn = 0
	bo = base.B2i32(dy|base.B2i32(bm != bn) == bn) & bj
	bp = af + 2
	if uint32(bp) < uint32(g) {
		af = bp
		bi = ai
		bj = bo
		goto aa
	}
	if bo != 0 {
		bq = ai
		goto q
	}
	goto d
q:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if uint32(l5) < uint32(dA) {
		goto af
	}
	m.StepsLeft = b - 1
	dS = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = dS
j:
	if i == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	if l3 != 0 {
		goto ag
	}
	bH = 0
ah:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bH))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	m.StepsLeft = b
	return i
s:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(dz)
	goto a
ab:
	E = bl
	goto ac
ad:
	ai = bl
	goto ae
af:
	f = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	br = aj + 24
	if uint32(br) <= uint32(dB) {
		goto ai
	}
	ak = 1
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bv = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if bv == 99 {
		goto aj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dH != 0 {
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dI+832, bv)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, _consts[26]))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dE+dJ))))
	if dK != 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = am + 8
	bA = am + 24
	if uint32(bA) <= uint32(dL) {
		goto ak
	}
	m.StepsLeft = b - 1
	dN = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if dN != 99 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = an + 8
	bD = an + 24
	dO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(dO) < uint32(bD) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	*(*int32)(unsafe.Add(a, uint32(an))) = ak | f
	dP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = dP + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bE
	if bE != 200 {
		F = bC
		goto f
	}
	bF = bC
al:
	ao = l
	bG = bF
am:
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(ao)+156)) = f
	ap = bG
t:
	i = ap
	goto j
ai:
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f | bs
	dC = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	bt = dC + bs
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = bt
	bu = aj + 8
	if bt != 200 {
		i = bu
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = dD
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = f
	i = bu
	goto j
f:
	ap = F
	goto t
aj:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = al + 8
	bx = al + 24
	dF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(dF) < uint32(bx) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | f
	dG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = dG + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = by
	if by != 200 {
		F = bw
		goto f
	}
	ao = x
	bG = bw
	goto am
an:
	ap = 0
	goto t
e:
	m.StepsLeft = b - 1
	dQ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	F = dQ
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	*(*int32)(unsafe.Add(a, uint32(am))) = ak | f
	dM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = dM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bB
	if bB == 200 {
		bF = bz
		goto al
	}
	F = bz
	goto f
ag:
	bH = 8
	goto ah
I:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dT + bI
	bJ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bJ)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dU - bI
	c = bJ
	goto i
J:
	aq = y + 1424
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	bK = ar + 24
	if !(uint32(bK) <= uint32(dW)) {
		m.StepsLeft = b - 1
		dZ = Fn3395(m, l0, 1, 42, 16, aq)
		a = m.M
		b = m.StepsLeft
		d = dZ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bL
	dX = *(*int32)(unsafe.Add(a, uint32(y)+1440))
	bM = dX + bL
	*(*int32)(unsafe.Add(a, uint32(y)+1440)) = bM
	bN = ar + 8
	if bM != 200 {
		d = bN
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1432)) = dY
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = aq
	d = bN
	goto h
K:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l3 != 0 {
		goto ao
	}
	bO = 0
ap:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bO))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if uint32(G) < 3 {
		bX = d
		goto M
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	H = (G<<2 + 7) & 524280
	if base.B2i32(bP == 0)|base.B2i32(1024 < uint32(H)) != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	bR = bQ + H
	if uint32(d2) < uint32(bR) {
		goto aq
	}
	bU = bQ
	bV = bR
ar:
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bU
	c = d
	goto i
ao:
	bO = 8
	goto ap
k:
	m.StepsLeft = b - 1
	bW = Fn3406(m, d1+996, H, base.B2i32(bP != 0))
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(as))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	goto L
aq:
	m.StepsLeft = b - 1
	d3 = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if d3 != 99 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = bS + H
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(d4) < uint32(bT) {
		goto k
	}
	bU = bS
	bV = bT
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bW
	c = d
	goto i
N:
	au = I
	goto O
P:
	bZ = au
	goto Q
at:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if uint32(g) <= uint32(h) {
		aV = c
		goto o
	}
	b1 = int32(base.Ui32(int32(32)) >> (uint(base.I32_clz((base.I32_clz(l2|1)&30^31)<<24)^7) % 32))
	b2 = 0
	J = b2
	K = g
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(uint32(K+(b2-B)) >> 1)
	if uint32(b1) < uint32(b3) {
		goto av
	}
	av = b3
aw:
	aw = K - av<<1
	ax = 0
	if av == ax {
		cc = ax
		goto u
	}
	ay = aw
	b4 = ax
	b5 = 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if uint32((L-48)&65535) < 10 {
		az = -48
		goto v
	}
	if uint32((L-97)&65535) < 26 {
		az = -87
		goto v
	}
	if 25 < uint32((L-65)&65535) {
		goto w
	}
	az = -55
v:
	b6 = az + L
	if uint32(l2) <= uint32(b6) {
		goto w
	}
	b7 = 0
	cV = base.I64_extend_i32_u(b4) * base.I64_extend_i32_u(l2)
	b8 = base.I32_wrap_i64(int64(uint64(cV) >> 32))
	if b8 != 0 {
		goto ay
	}
	N = base.I32_wrap_i64(cV)
az:
	aA = b6 + N
	d6 = base.B2i32(uint32(aA) < uint32(N))
	if uint32(aA) < uint32(N) {
		goto aA
	}
	aB = aA
aB:
	b9 = 0
	ca = base.B2i32(d6|base.B2i32(b8 != b9) == b9) & b5
	cb = ay + 2
	if uint32(cb) < uint32(K) {
		ay = cb
		b4 = aB
		b5 = ca
		goto ax
	}
	if ca != 0 {
		cc = aB
		goto u
	}
	goto d
aC:
	aV = c
	goto o
av:
	av = b1
	goto aw
u:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cd) <= uint32(J) {
		goto at
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cd) < 3 {
		goto aD
	}
	aC = d8
aE:
	if aC != 0 {
		goto aF
	}
	ce = 4
aG:
	*(*int32)(unsafe.Add(a, uint32(J<<2+ce))) = cc
	if uint32(h) < uint32(aw) {
		J = J + 1
		K = aw
		goto au
	}
	goto aC
w:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(d7)
	goto a
ay:
	N = b7
	goto az
aA:
	aB = b7
	goto aB
aD:
	aC = I
	goto aE
aF:
	ce = aC
	goto aG
S:
	cf = l2 << 3
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[27])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[28]))))
	X = base.I64_extend_i32_u(l2)
	P = h
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(uint32(g-P) >> 1)
	d9 = base.B2i32(uint32(Q) < uint32(O))
	if uint32(Q) < uint32(O) {
		goto aI
	}
	p = O
aJ:
	aD = P + p<<1
	if p != 0 {
		goto aK
	}
	if uint32(Q) < uint32(O) {
		goto aL
	}
	cx = cg
aM:
	U = cx
	q = 0
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = 0
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) < 3 {
		goto aN
	}
	aI = ec
aO:
	if aI != 0 {
		goto aP
	}
	V = 4
aQ:
	cE = 0
	if n == cE {
		aT = q
		aU = cE
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(W) < 3 {
		goto aR
	}
	aJ = ed
aS:
	if aJ != 0 {
		goto aT
	}
	aK = 4
aU:
	c1 = base.I64_extend_i32_u(U)
	if uint32(r) < uint32(W) {
		goto aV
	}
	aQ = aK
	aR = V
	cK = q
	aS = W
	c7 = c0
	cL = n
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == 0 {
		goto y
	}
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	c8 = eh * c1
	c9 = c7 + base.I64_extend_i32_u(cK) + c8&4294967295
	*(*uint32)(unsafe.Add(a, uint32(aR))) = uint32(c9)
	da = 32
	cM = base.I32_wrap_i64(int64(uint64(c9) >> (uint(da) % 64)))
	cN = 1
	cO = 4
	db = int64(uint64(c8) >> (uint(da) % 64))
	cP = cL - cN
	if cP != 0 {
		aQ = aQ + cO
		aR = aR + cO
		cK = cM
		aS = aS - cN
		c7 = db
		cL = cP
		goto aW
	}
	aT = cM
	aU = base.I32_wrap_i64(db)
x:
	if uint32(r) <= uint32(n) {
		goto m
	}
	cQ = V + n<<2
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aU + aT
	if uint32(r) <= uint32(n+1) {
		goto m
	}
	cR = (r + (n ^ -1)) << 2
	if cR == 0 {
		goto m
	}
	base.MemoryFill(m, cQ+4, int32(0), cR)
m:
	if uint32(aD) < uint32(g) {
		P = aD
		goto aH
	}
	goto T
aI:
	p = Q
	goto aJ
z:
	if cC != 0 {
		U = cD
		q = A
		goto l
	}
	goto d
A:
	cZ = base.I64_extend_i32_u(cz) * X
	cA = base.I32_wrap_i64(int64(uint64(cZ) >> 32))
	if cA != 0 {
		goto aX
	}
	cB = base.I32_wrap_i64(cZ)
aY:
	cC = base.B2i32(cA == 0) & cy
	cD = cB
	goto z
aZ:
	if cr&cq == 0 {
		cC = aH
		cD = T
		goto z
	}
	cy = aH
	cz = T
	goto A
aK:
	ch = 1
	aE = P
	ci = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32((R-48)&65535) < 10 {
		aF = -48
		goto B
	}
	if uint32((R-97)&65535) < 26 {
		aF = -87
		goto B
	}
	if 25 < uint32((R-65)&65535) {
		goto C
	}
	aF = -55
B:
	cj = aF + R
	if uint32(l2) <= uint32(cj) {
		goto C
	}
	ck = 0
	cW = base.I64_extend_i32_u(ci) * X
	cl = base.I32_wrap_i64(int64(uint64(cW) >> 32))
	if cl != 0 {
		goto a1
	}
	S = base.I32_wrap_i64(cW)
a2:
	aG = cj + S
	ea = base.B2i32(uint32(aG) < uint32(S))
	if uint32(aG) < uint32(S) {
		goto a3
	}
	A = aG
a4:
	cm = 0
	cn = base.B2i32(ea|base.B2i32(cl != cm) == cm) & ch
	co = aE + 2
	if uint32(co) < uint32(aD) {
		ch = cn
		aE = co
		ci = A
		goto a0
	}
	if cn == 0 {
		goto d
	}
	if d9 == 0 {
		goto a5
	}
	if p == 1 {
		goto a6
	}
	cp = 1
	if p == 2 {
		goto a7
	}
	cq = 1
	cr = p - cq
	cs = cp
	ct = l2
	cu = cr & -2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = base.I64_extend_i32_u(ct) * X
	cY = cX & 4294967295 * X
	cv = base.I32_wrap_i64(int64(uint64(cX|cY) >> 32))
	if cv != 0 {
		goto a9
	}
	T = base.I32_wrap_i64(cY)
ba:
	aH = base.B2i32(cv == 0) & cs
	cw = cu - 2
	if cw != 0 {
		cs = aH
		ct = T
		cu = cw
		goto a8
	}
	goto aZ
C:
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(eb)
	m.StepsLeft = b
	return 0
a1:
	S = ck
	goto a2
a3:
	A = ck
	goto a4
a5:
	U = cg
	q = A
	goto l
a6:
	U = l2
	q = A
	goto l
a7:
	cy = cp
	cz = l2
	goto A
a9:
	T = 0
	goto ba
aL:
	cx = l2
	goto aM
aX:
	cB = 0
	goto aY
aN:
	aI = c + 8
	goto aO
aP:
	V = aI
	goto aQ
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aJ = c + 8
	goto aS
aT:
	aK = aJ
	goto aU
aV:
	aL = aK
	aM = r
	cF = q
	aN = W
	c2 = c0
	aO = V
	cG = n
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 0 {
		goto y
	}
	if aM != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	aT = cH
	aU = base.I32_wrap_i64(c6)
	goto x
bc:
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(aL))))
	c3 = eg * c1
	c4 = c2 + base.I64_extend_i32_u(cF) + c3&4294967295
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(c4)
	c5 = 32
	cH = base.I32_wrap_i64(int64(uint64(c4) >> (uint(c5) % 64)))
	aP = 1
	cI = 4
	c6 = int64(uint64(c3) >> (uint(c5) % 64))
	cJ = cG - aP
	if cJ == 0 {
		goto bd
	}
	aL = aL + cI
	aM = aM - aP
	cF = cH
	aN = aN - aP
	c2 = c6
	aO = aO + cI
	cG = cJ
	goto bb
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aB, f, v, p, aC, G, g, s, w, H, x, I, J, aD, K int64
	var aE int64
	var aF, c, L, y, N, aG, t, O, aH, P, aI, Q, aJ, R, S, aK int32
	var aL, aM, T, aN, U, V, z, W, aO, aP, aQ, X, Y, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, Z, a2, a3, a4, a5, a6, A, a7 int32
	var aa, h, ab, B, ac, a8, a9, ba, bb, o, C, D, ad, ae, af, ag int32
	var q, d, bc, ah, ai, aj, ak, bd, al, be, bf, bg, am, bh, an, bi int32
	var E, ao, ap, aq, ar, r, e, bj, as, at, au, bk, av, bl, bm, bn int32
	var aw, bo, ax, bp, ay, i, bq, br, bs, bt, bu, bv, u int32
	var bw, j, az, k, bx, l, aA, n float64
	_, _, _, _, _ = aD, aE, aH, bh, bo
	F = 0
	aF = m.G0
	c = aF - 80
	m.G0 = c
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB != -506806140923 {
		goto q
	}
	L = l2 + 16
	if l1 != 0 {
		goto r
	}
	y = 8637704
s:
	f = *(*int64)(unsafe.Add(a, uint32(y)))
	if f&-2147483648 == -541165879296 {
		goto t
	}
	v = f & -4294967296
	if v == -523986010112 {
		p = 0
		goto f
	}
	if v == -541165879296 {
		k = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto c
	}
	if uint64(f) < 18446743528248705024 {
		goto u
	}
	if v != -489626271744 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if N&2048 == 0 {
		goto g
	}
	k = base.F64_convert_i32_u(int32(uint32(N) >> 16))
c:
	if base.F64_lt(k, float64(0))|base.F64_ge(k, float64(9.007199254740992e+15)) != 0 {
		goto v
	}
	p = base.I64_trunc_sat_f64_u(k)
f:
	t = 1
	O = l2 + 24
	aH = base.B2i32(uint32(l1) <= uint32(t))
	if uint32(l1) <= uint32(t) {
		goto w
	}
	P = O
x:
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(P)+4)))
	if aC<<32 == -498216206336 {
		goto y
	}
	A = t
	x = F
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = c + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	ab = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	B = c + 24
	ac = *(*int32)(unsafe.Add(a, uint32(L+l1<<3)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != a8 {
		goto A
	}
B:
	if A != 0 {
		goto C
	}
	I = x
D:
	if 2147483648 <= uint64(I) {
		goto E
	}
	o = base.I32_wrap_i64(p)
	if A == 0 {
		goto F
	}
	if o < 0 {
		goto G
	}
	E = o + 24
	ao = 1
	ap = 0
	if E == ap {
		r = ap
		goto h
	}
	K = base.I64_extend_i32_u(E) * base.I64_extend_i32_u(ao)
	aq = base.I32_wrap_i64(K)
	if uint32(E|ao) < 65536 {
		r = aq
		goto h
	}
	if base.I32_wrap_i64(int64(uint64(K)>>32)) != 0 {
		goto H
	}
	ar = aq
I:
	r = ar
h:
	m.StepsLeft = b - 1
	e = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto i
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	as = 0
	if base.B2i32(bj&3 == as)|base.B2i32(r == as) != 0 {
		goto i
	}
	base.MemoryFill(m, e, int32(0), r)
i:
	if e == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	at = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	m.StepsLeft = b - 1
	au = Fn11203(m, l0, e, o, B, 25489032)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto K
	}
	ay = au
L:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ay) | -498216206336
	i = 1
a:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	u = i
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return u
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8462551
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c, 1)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto e
j:
	u = 0
	goto e
r:
	y = L
	goto s
t:
	p = f & 2147483647
	goto f
u:
	j = base.F64_reinterpret_i64(f)
M:
	if base.F64_eq(j, float64(0)) != 0 {
		k = float64(0)
		goto c
	}
	if base.F64_eq(j, j) != 0 {
		goto N
	}
	az = float64(0)
O:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		k = az
		goto c
	}
	k = base.F64_add(base.F64_trunc(j), float64(0))
	goto c
g:
	m.StepsLeft = b - 1
	aG = Fn1672(m, l0, y, c+48)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto j
	}
	bw = *(*float64)(unsafe.Add(a, uint32(c)+48))
	j = bw
	goto M
N:
	az = j
	goto O
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto e
b:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	goto j
G:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586069
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586134
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
w:
	P = 8637704
	goto x
y:
	if uint32(l1) <= uint32(t) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	G = *(*int64)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aI
	Q = base.I32_wrap_i64(G)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = c + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = R
	S = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29])))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+1060))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = G&4294967295 | -498216206336
	T = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + T
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + T
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aN
	U = c + 76
	V = c + 56
	z = c + 24
	W = c + 44
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if X != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	aR = Fn6978(m, l0, W, V, U, z)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aR == 0 {
		goto b
	}
U:
	g = *(*int64)(unsafe.Add(a, uint32(c)+24))
	s = g & -4294967296
	a1 = base.B2i32(s == -523986010112)
	if s == -523986010112 {
		H = F
		goto k
	}
	if g&-2147483648 == -541165879296 {
		goto V
	}
	if s == -541165879296 {
		n = base.F64_convert_i32_s(base.I32_wrap_i64(g))
		goto d
	}
	if uint64(g) < 18446743528248705024 {
		goto W
	}
	if s != -489626271744 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))))
	if Z&2048 == 0 {
		goto l
	}
	n = base.F64_convert_i32_u(int32(uint32(Z) >> 16))
d:
	if base.F64_lt(n, float64(0))|base.F64_ge(n, float64(9.007199254740992e+15)) != 0 {
		goto X
	}
	w = base.I64_trunc_sat_f64_u(n)
Y:
	if uint64(p) <= uint64(w) {
		H = w
		goto k
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 625, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
Z:
	m.StepsLeft = b - 1
	aW = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, W, V, U, z)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if aW == 0 {
		goto b
	}
	goto U
S:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y != 0 {
		goto Z
	}
	goto T
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	A = a1
	x = H
	goto z
V:
	w = g & 2147483647
	goto Y
W:
	l = base.F64_reinterpret_i64(g)
aa:
	if base.F64_eq(l, float64(0)) != 0 {
		n = float64(0)
		goto d
	}
	if base.F64_eq(l, l) != 0 {
		goto ab
	}
	aA = float64(0)
ac:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		n = aA
		goto d
	}
	n = base.F64_add(base.F64_trunc(l), float64(0))
	goto d
l:
	m.StepsLeft = b - 1
	a2 = Fn1672(m, l0, z, c+48)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(c)+48))
	l = bx
	goto aa
ab:
	aA = l
	goto ac
X:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	m.StepsLeft = b - 1
	a9 = Fn6852(m, l0, c+56, 47, B)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if a9 == 0 {
		i = h
		goto a
	}
	goto B
C:
	I = p
	goto D
E:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 628, 0, 1)
	a = m.M
	b = m.StepsLeft
	i = h
	goto a
F:
	if o < 0 {
		goto Q
	}
	C = base.I32_wrap_i64(x)
	if C < 0 {
		goto P
	}
	D = C + 24
	ad = 1
	ae = 0
	if D == ae {
		q = ae
		goto m
	}
	J = base.I64_extend_i32_u(D) * base.I64_extend_i32_u(ad)
	af = base.I32_wrap_i64(J)
	if uint32(D|ad) < 65536 {
		q = af
		goto m
	}
	if base.I32_wrap_i64(int64(uint64(J)>>32)) != 0 {
		goto ad
	}
	ag = af
ae:
	q = ag
m:
	m.StepsLeft = b - 1
	d = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto n
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	ah = 0
	if base.B2i32(bc&3 == ah)|base.B2i32(q == ah) != 0 {
		goto n
	}
	base.MemoryFill(m, d, int32(0), q)
n:
	if d == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ai)
	aj = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	m.StepsLeft = b - 1
	ak = Fn11203(m, l0, d, C, B, 25489056)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto ag
	}
	ay = ak
	goto L
ad:
	ag = -1
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	i = h
	goto a
ag:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	if bd != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = h
	goto a
ai:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi+40))) = an
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	al = 1
	be = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(al)))
	if be == al {
		goto aj
	}
ak:
	goto o
aj:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bf != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, d+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+88))
	am = *(*int32)(unsafe.Add(a, _consts[30]))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	m.StepsLeft = b - 1
	an = Fn932(m, d+24)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1210(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d-am+96)
	a = m.M
	b = m.StepsLeft
	aD = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(base.I64_extend_i32_u(am+bg))))
	goto o
H:
	ar = -1
	goto I
J:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	i = h
	goto a
K:
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	if bk != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = h
	goto a
am:
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(bp+40))) = ax
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
al:
	av = 1
	bl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(av)))
	if bl == av {
		goto an
	}
ao:
	goto p
an:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bm != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, e+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		goto ao
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	m.StepsLeft = b - 1
	ax = Fn932(m, e+24)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1210(m, e+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e-aw+96)
	a = m.M
	b = m.StepsLeft
	aE = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(base.I64_extend_i32_u(aw+bn))))
	goto p
}
func Fn6449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, U, c, d, aI, A, n, F, aJ, o, p, aK, G, B, aL, aM int32
	var q, C, D, V, aN, W, aO, aP, aQ, X, aR, H, aS, r, Y, aT int32
	var I, aU, f, s, aV, aW, Z, g, t, aX, aY, aa, aZ, a0, a1, ab int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ac, j, h, u, ba, bb, ad, bc int32
	var bd, be, ae, bf, bg, bh, bi, bj, bk, bl, k, bm, af, bn, ag, bo int32
	var bp, bq, ah, br, bs, bt, bu, bv, bw, bx, by, ai, i, v, bz, bA int32
	var aj, bB, bC, bD, ak, bE, bF, bG, bH, bI, bJ, bK, bL, al, am, an int32
	var J, ao, bM, ap, E, K, aq, L, N, ar, as, O, at, au, av, P int32
	var aw, Q, R, S, bN, ax, ay, T, bO, az, aA, aB, bP, aC, bQ, e int32
	var w, x, bR, bS, aD, bT, bU, bV, aE, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, y, b4, aF, l, z, b5 int32
	var aG, b6 int64
	aH = m.G0
	U = 32
	c = aH - U
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d != 0 {
		goto h
	}
	A = 0
i:
	n = d + A<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	F = n + A*12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if d == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(aJ) {
		G = d
		B = n
		goto f
	}
	o = d + 4
	p = A<<2 + d + 12
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(p) {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aK) < 2 {
		o = o + 4
		p = p + 12
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	G = o
	B = p
f:
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	if B != F {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn3845(m, c+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	A = int32(1) << (uint(U-aI) % 32)
	goto i
j:
	G = 0
	B = n
	goto f
m:
	aM = m.G1
	q = aM + 172
	C = G
	D = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	if V == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8452998)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(X)
	if aQ == X {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = aR
r:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if H == aS {
		e = H
		w = D
		goto s
	}
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	r = base.I32_wrap_i64(aG)
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	b6 = *(*int64)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = base.I32_wrap_i64(int64(uint64(aG) >> 32))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aU&1 == Y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
		goto c
	}
	s = f & -1048576
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if aV != 0 {
		goto u
	}
	ag = s + 32
v:
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)+8))))
	if bp == 0 {
		goto c
	}
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bq)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+32))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if br == 1 {
		goto w
	}
x:
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, bv, f, bx)
	a = m.M
	b = m.StepsLeft
c:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = by + 1
a:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bL - al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	an = 32 - am
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = -2
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = bM * -480352335
	if uint32(ap) <= uint32(al) {
		goto y
	}
	E = ap & ao
z:
	K = int32(uint32(E) >> (uint(am) % 32))
	aq = 2
	L = J + K<<(uint(aq)%32)
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(aq) {
		goto A
	}
	as = -1
	O = 1
	at = K
	au = L
	av = N
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av | P
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = (O + at) & int32(int64(as<<(uint(an)%32))^int64(as))
	R = aw + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(S) {
		O = O + P
		at = Q
		au = R
		av = S
		goto B
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ax = R
	ay = S
	T = aw + int32(1)<<(uint(32-bN)%32)<<2 + Q*12
C:
	if ay == 1 {
		goto D
	}
	aA = E
E:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aA
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aB)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bP + aB
	aC = r
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bQ
	w = aC
s:
	if e == 0 {
		y = w
		goto d
	}
	x = e & -1048576
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if bR == 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e-8)))
	aD = bS & -4
H:
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)+8))))
	if bU == 0 {
		y = w
		goto d
	}
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(bV)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		y = w
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if bW == 1 {
		goto I
	}
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, b0, e, b2)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = b3
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = y + 12
	z = b4 + 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if uint32(aF) <= uint32(l) {
		goto K
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(b5) < 2 {
		l = l + 12
		z = z + 4
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	if l != aF {
		C = z
		D = l
		goto o
	}
	goto n
t:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == ai {
		goto a
	}
	v = i & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if bz == 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aj = bA & -4
M:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)+8))))
	if bC == 0 {
		goto a
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bD)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if bE == 1 {
		goto N
	}
O:
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, bI, i, bK)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	bn = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ag = bn & -4
	goto v
q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aW&1 != 0 {
		goto P
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == ac {
		k = j
		goto b
	}
	u = h & -1048576
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if ba == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h-8)))
	ad = bb & -4
R:
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if bd == 0 {
		k = j
		goto b
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(be)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		k = j
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if bf == 1 {
		goto S
	}
T:
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, bj, h, bl)
	a = m.M
	b = m.StepsLeft
	k = j
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bm - af
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(af)
	aC = k
	goto F
p:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(W)
	H = W
	goto r
P:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g == 0 {
		goto e
	}
	t = g & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX == 0 {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g-8)))
	aa = aY & -4
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if a0 == 0 {
		goto e
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(a1)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+32))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if a2 == 1 {
		goto W
	}
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, a6, g, a8)
	a = m.M
	b = m.StepsLeft
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9 + 1
	k = Z
	goto b
U:
	aa = t + 32
	goto V
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a4 != a5 {
		goto e
	}
	goto X
Q:
	ad = u + 32
	goto R
S:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if bh != bi {
		k = j
		goto b
	}
	goto T
w:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bt != bu {
		goto c
	}
	goto x
L:
	aj = v + 32
	goto M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+68))
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if bG != bH {
		goto a
	}
	goto O
y:
	E = ao
	goto z
A:
	if J != 0 {
		goto Y
	}
	ar = 0
Z:
	ax = L
	ay = N
	T = J + ar<<2 + K*12
	goto C
Y:
	ar = int32(1) << (uint(an) % 32)
	goto Z
D:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bO - az
	aA = E | az
	goto E
G:
	aD = x + 32
	goto H
I:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if bY != bZ {
		y = w
		goto d
	}
	goto g
	goto g
}
func Fn6632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, o, J, bb, bc, bd, y, be, z, bf, bg, i, bh, bi, am int32
	var bj, bk, bl, bm, bn, bo, an, bp, K, bq, br, bs, ao, bt, bu, A int32
	var bv, L, N, bw, ap, O, bx, by, r, bz, p, k, B, bA, P, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, Q, R, bL, s, bM, bN, bO int32
	var bP, C, aq, bQ, bR, bS, bT, ar, as, bU, bV, bW, bX, bY, bZ, b0 int32
	var at, b1, b2, b3, b4, au, b5, b6, D, b7, n, t, S, T, b8, e int32
	var av, b9, U, u, ca, aw, cb, cc, cd, ce, cf, cg, V, ch, ci, cj int32
	var ax, ck, cl, cm, cn, co, cp, cq, ay, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, az, cA, W, aA, X, aB, cB, aC, Y, Z, cC, f, aD, cD int32
	var aa, v, cE, aE, cF, cG, cH, cI, cJ, cK, ab, cL, cM, cN, aF, cO int32
	var cP, cQ, cR, cS, cT, cU, aG, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var aH, c4, ac, aI, aJ, aK, c5, ad, ae, aL, c6, c, aM, c7, aN, c8 int32
	var c9, da, db, aO, dc, aP, aQ, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, aR, dn, do, dp, dq, dr, ds, dt, du, aS, aT, dv, aU, dw, dx int32
	var af, dy, dz, aV, dA, E, dB, dC, ag, aW, dD, dE, aX, aY, dF, ah int32
	var aZ, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, a0, a1, dS int32
	var dT, dU, dV, dW, dX, F, dY, a2, a3, dZ, d0, G, d1, H, d2, d3 int32
	var w, d4, q, l, I, d5, ai, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, aj, ak, eg, x, eh, ei, g, ej, ek, el, em, a4, a5, a6, a7 int32
	var en, eo, a8, j, al, ep, a9, eq int32
	var ba, er int64
	h = m.G0
	d = h + -64
	m.G0 = d
	o = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	y = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	be = *(*int32)(unsafe.Add(a, uint32(y)+792))
	*(*int32)(unsafe.Add(a, uint32(y)+792)) = be + o
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = z
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1304)))
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(o)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[33])))
	if i != 0 {
		goto A
	}
	if l3 == 1 {
		a8 = 8453647
		goto l
	}
	j = o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bg
	*(*uint8)(unsafe.Add(a, uint32(z)+1304)) = uint8(bf)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	if J != 0 {
		goto B
	}
	a9 = 0
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a9
	if al != 0 {
		goto D
	}
E:
	m.G0 = d - -64
	m.StepsLeft = b
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	m.StepsLeft = b - 1
	Fn11038(m, l0, 84, d, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto b
m:
	en = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	j = a7
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
	a7 = a5
	goto m
a:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+40))
	em = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a4 = el
	a5 = g
	a6 = em
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aZ != 0 {
		goto F
	}
G:
	if l2 == 47 {
		goto H
	}
I:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	er = int64(*(*uint32)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = er | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+47)))
	if dR != 0 {
		goto J
	}
	a0 = 8
K:
	if base.B2i32(l2 != 59)&base.B2i32(l2 != 7) != 0 {
		goto L
	}
	a1 = 8
M:
	m.StepsLeft = b - 1
	dS = Fn6838(m, l0, l1, ar, h+-48, a1)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dS != 0 {
		goto h
	}
	g = 0
	goto a
A:
	m.StepsLeft = b - 1
	bh = Fn6631(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto N
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if am == 0 {
		j = o
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	if bj == 0 {
		j = o
		goto b
	}
	if l2 != 66 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(bo+56)))
	bp = *(*int32)(unsafe.Add(a, uint32(an)+660))
	if bp != 0 {
		goto i
	}
	K = 0
	bq = *(*int32)(unsafe.Add(a, uint32(an)+656))
	if bq != 0 {
		j = K
		goto b
	}
	m.StepsLeft = b - 1
	br = Fn6632(m, l0, l1, 82, 1)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		j = K
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(bs+56)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+660))
	if bt == 0 {
		j = K
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+528))
	if bu != 0 {
		j = 1
		goto b
	}
i:
	A = l2 - 3
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bv
	N = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = N
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ap == L {
		goto p
	}
	m.StepsLeft = b - 1
	O = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = O
	if O == 0 {
		a7 = L
		goto m
	}
	if uint32(A) < 4294967294 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	by = *(*int32)(unsafe.Add(a, uint32(bx+56)))
	r = by + l2<<3 + 4
	bz = m.G0
	p = bz - 16
	m.G0 = p
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if k == 0 {
		goto f
	}
	B = k & -1048576
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if bA != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bB == 0 {
		goto f
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bC)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bD == 1 {
		goto P
	}
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, bI, k, bK)
	a = m.M
	b = m.StepsLeft
f:
	Q = *(*int32)(unsafe.Add(a, uint32(h+-56)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q&-1048576)))
	if R == 0 {
		goto q
	}
	if k != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r
	m.StepsLeft = b - 1
	Fn1422(m, R, R+128, p+8, 20)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = p + 16
p:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.StepsLeft = b - 1
	C = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -24
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	if C == 0 {
		goto T
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[29])))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+l2<<2)+2144))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 48
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + -36
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bT
	ar = h + -28
	if 4294967294 <= uint32(A) {
		goto U
	}
V:
	n = h + -4
	t = h + -16
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if T != 0 {
		goto W
	}
	X = S
X:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aB != 0 {
		goto Y
	}
	Y = X
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto aa
	}
	aJ = Y
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if aK == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c5 = Fn5494(m, l0, t, aK)
	a = m.M
	b = m.StepsLeft
	if c5 != 0 {
		goto d
	}
	g = 0
	goto a
N:
	if l3 != 1 {
		j = o
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = bi
	goto l
O:
	if l2 != 2 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+56)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bn = Fn6632(m, l0, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	j = bn
	goto b
P:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if bF != bH {
		goto f
	}
	goto Q
q:
	if k == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if bM != 1 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)+156))
	if r == bN {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1413(m, s+128, p+12)
	a = m.M
	b = m.StepsLeft
	goto c
R:
	bL = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if bL != 0 {
		goto c
	}
	goto S
ac:
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = 0
	goto c
T:
	a4 = N
	a5 = 0
	a6 = aq
	goto n
U:
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if as != 0 {
		goto ad
	}
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bV
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(C) | -498216206336
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+47)))
	if b0 != 0 {
		goto af
	}
	at = 8
ag:
	m.StepsLeft = b - 1
	b1 = Fn6838(m, l0, l1, ar, h+-48, at)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b1 == 0 {
		goto ah
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	au = b4
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = m.G0
	D = b6 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = au
	if 97 <= uint32(l2) {
		goto aj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b5+56)))
	m.StepsLeft = b - 1
	Fn1585(m, b7+l2<<3, D+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 16
	goto V
ad:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(as)+28)))
	if bU&128 != 0 {
		au = C
		goto ai
	}
	goto ae
af:
	at = 14
	goto ag
ah:
	g = 0
	goto a
aj:
	m.StepsLeft = b - 1
	Fn10874(m, l2, 97)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ad != 0 {
		goto ak
	}
al:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aS == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if aT == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	dv = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, n)
	a = m.M
	b = m.StepsLeft
	if dv != 0 {
		goto j
	}
	g = 0
	goto a
W:
	b8 = m.G0
	e = b8 - 48
	m.G0 = e
	av = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b9 == 0 {
		W = av
		goto r
	}
	U = e + 44
	u = T
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ca
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	m.StepsLeft = b - 1
	cb = Fn1091(m, l0, e+12, U)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto an
	}
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
ap:
	W = 0
r:
	m.G0 = e + 48
	if W == 0 {
		goto aq
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aA == 0 {
		goto d
	}
	X = aA
	goto X
ar:
	W = av
	goto r
s:
	az = u + 20
	cA = *(*int32)(unsafe.Add(a, uint32(az)))
	if cA != 0 {
		u = az
		goto am
	}
	goto ar
as:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ct
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(ay) | -498216206336
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(u+14))))
	m.StepsLeft = b - 1
	cv = Fn6838(m, l0, n, U, e+24, cu&64511)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	if cv != 0 {
		goto s
	}
	goto ap
an:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+45)))
	if ci == 0 {
		goto at
	}
au:
	if cg&-33554432 != -1610612736 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[29])))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+184))
	if V != co {
		goto t
	}
u:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	goto s
t:
	m.StepsLeft = b - 1
	ay = Fn1092(m, l0, u, U)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto as
	}
	goto ao
at:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[29])))
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+1832))
	if V == ck {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+1900))
	if V == cl {
		goto u
	}
	goto au
aq:
	g = 0
	goto a
Y:
	m.StepsLeft = b - 1
	cB = Fn5494(m, l0, n, aB)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto av
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aC == 0 {
		goto d
	}
	Y = aC
	goto Z
av:
	g = 0
	goto a
aa:
	cC = m.G0
	f = cC - 48
	m.G0 = f
	aD = 1
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cD == 0 {
		ac = aD
		goto v
	}
	aa = f + 44
	v = Z
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 36
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cE
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE
	m.StepsLeft = b - 1
	cF = Fn1091(m, l0, f+12, aa)
	a = m.M
	b = m.StepsLeft
	if cF != 0 {
		goto ax
	}
ay:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
az:
	ac = 0
v:
	m.G0 = f + 48
	if ac == 0 {
		goto aA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aI == 0 {
		goto d
	}
	aJ = aI
	goto ab
aB:
	ac = aD
	goto v
w:
	aH = v + 20
	c4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if c4 != 0 {
		v = aH
		goto aw
	}
	goto aB
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cX
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aG) | -498216206336
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	m.StepsLeft = b - 1
	cZ = Fn6838(m, l0, t, aa, f+24, cY&64511)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if cZ != 0 {
		goto w
	}
	goto az
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+45)))
	if cM == 0 {
		goto aD
	}
aE:
	if cK&-33554432 != -1610612736 {
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[29])))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+184))
	if ab != cS {
		goto x
	}
y:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn1092(m, l0, v, aa)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto aC
	}
	goto ay
aD:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[29])))
	cO = *(*int32)(unsafe.Add(a, uint32(aF)+1832))
	if ab == cO {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aF)+1900))
	if ab == cP {
		goto y
	}
	goto aE
aA:
	g = 0
	goto a
ak:
	ae = 0
	aL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c6 = m.G0
	c = c6 - 80
	m.G0 = c
	aM = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	aN = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	ba = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(ad) | ba
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(aL) | ba
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[29])))
	db = *(*int32)(unsafe.Add(a, uint32(da)+1480))
	aO = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = c + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dc
	aQ = c + 76
	m.StepsLeft = b - 1
	dd = Fn6838(m, l0, c - -64, aQ, c+32, 6)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(c)+68))
	df = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	if dd != 0 {
		goto aF
	}
	aR = ae
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	du = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	m.G0 = c + 80
	if aR == 0 {
		g = ae
		goto a
	}
	goto al
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[29])))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dj
	m.StepsLeft = b - 1
	dk = Fn6838(m, l0, c+52, aQ, c+16, ae)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	aR = dk
	goto aG
j:
	if base.B2i32(l2 == 7)|base.B2i32(l2 == 59) != 0 {
		goto aH
	}
	aU = 1
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+47)))
	if dx != aU {
		E = aU
		goto k
	}
	af = 0
	m.StepsLeft = b - 1
	dy = Fn6844(m, l0, t, 1)
	a = m.M
	b = m.StepsLeft
	if dy == af {
		E = af
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	if dz != 0 {
		goto aI
	}
aJ:
	E = 1
k:
	if E == 0 {
		g = 0
		goto a
	}
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dB != 0 {
		goto aK
	}
	if uint32(A) <= 4294967293 {
		goto o
	}
	g = 1
	goto a
aI:
	aV = 0
	m.StepsLeft = b - 1
	dA = Fn6844(m, l0, n, aV)
	a = m.M
	b = m.StepsLeft
	if dA == aV {
		E = af
		goto k
	}
	goto aJ
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(dC)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aW&1 != 0 {
		goto aL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ag)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aY = 31
	m.StepsLeft = b - 1
	dF = Fn5878(m, l0, n, aW|1, dE, int32(uint32(aX)>>6)&(aX<<27>>(uint(aY)%32))&aY)
	a = m.M
	b = m.StepsLeft
	ah = dF
aM:
	if base.B2i32(ah == 0)|base.B2i32(4294967293 < uint32(A)) != 0 {
		g = ah
		goto a
	}
	goto o
aL:
	ah = 1
	goto aM
h:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dX = m.G0
	F = dX - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dW
	if 97 <= uint32(l2) {
		goto aN
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dV+56)))
	m.StepsLeft = b - 1
	Fn1585(m, dY+l2<<3, F+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + 16
	a2 = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if a3 == 0 {
		g = a2
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = m.G0
	G = d0 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a3
	if 97 <= uint32(l2) {
		goto aO
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(dZ+56)))
	w = d3 + l2<<3 + 4
	d4 = m.G0
	q = d4 - 16
	m.G0 = q
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto g
	}
	I = l & -1048576
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d5 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)+32))
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if d6 == 0 {
		goto g
	}
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(d7)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto g
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if d8 == 1 {
		goto aP
	}
aQ:
	ed = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, ed, l, ef)
	a = m.M
	b = m.StepsLeft
g:
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if ak == 0 {
		goto z
	}
	if l != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	m.StepsLeft = b - 1
	Fn1422(m, ak, ak+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = q + 16
	m.G0 = G + 16
	g = a2
	goto a
F:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+28)))
	if dG&128 != 0 {
		goto h
	}
	goto G
H:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+43)))
	if dL != 1 {
		goto h
	}
	goto I
J:
	a0 = 14
	goto K
L:
	a1 = a0
	goto M
aN:
	m.StepsLeft = b - 1
	Fn10874(m, l2, 97)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	d1 = m.G0
	H = d1 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(H))) = l2
	m.StepsLeft = b - 1
	d2 = Fn10873(m, 8584077, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = d2
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+68))
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb+172)))
	if ea != ec {
		goto g
	}
	goto aQ
z:
	if l == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if eh != 1 {
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if w == ei {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1413(m, x+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto e
aR:
	eg = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if eg != 0 {
		goto e
	}
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto e
B:
	ep = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a9 = ep
	goto C
D:
	eq = *(*int32)(unsafe.Add(a, uint32(al)+792))
	*(*int32)(unsafe.Add(a, uint32(al)+792)) = eq - 1
	goto E
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cn, n, aF, S, T, C, U, co, aG, cp, V, cq, W, aH, X, cr int32
	var Y, aI, o, cs, e, Z, aJ, ct, cu, cv, aK, aL, aM, aN, aO, cw int32
	var aa, ab, aP, D, aQ, aR, aS, cx, cy, aT, aU, cz, aV, E, ac, F int32
	var cA, cB, x, cC, ad, cD, ae, aW, af, cE, ag, aX, ah, cF, f, cG int32
	var s, G, cH, cI, cJ, cK, cL, cM, aY, aZ, cN, a0, H, t, cO, ai int32
	var cP, aj, a1, ak, cQ, al, a2, cR, cS, cT, cU, cV, cW, cX, cY, i int32
	var am, cZ, c0, c1, c2, c3, a3, d, j, c4, g, I, a4, c5, a5, an int32
	var c6, ao, J, a6, a7, a8, a9, c7, c8, c9, da, db, ba, u, bb, dc int32
	var K, dd, b, bc, de, df, bd, ap, dg, dh, di, be, dj, dk, aq, dl int32
	var bf, bg, bh, bi, dm, dn, ar, do, bj, bk, bl, bm, dp, dq, as, dr int32
	var bn, bo, bp, at, ds, bq, br, bs, bt, dt, du, L, dv, bu, bv, bw int32
	var dw, bx, by, bz, bA, dx, dy, au, dz, bB, bC, bD, N, dA, bE, bF int32
	var bG, dB, bH, bI, bJ, bK, dC, dD, y, dE, bL, bM, bN, dF, bO, bP int32
	var bQ, dG, bR, bS, bT, bU, dH, dI, k, bV, z, bW, bX, av, bY, bZ int32
	var b0, b1, b2, dJ, b3, b4, dK, b5, dL, aw, b6, v, dM, b7, dN, ax int32
	var dO, ay, b8, az, dP, aA, b9, ca, w, dQ, dR, dS, dT, cb, dU, A int32
	var l, B, dV, r, O, dW, cc, cd, aB, dX, ce, cf, dY, cg, ch, aC int32
	var dZ, ci, cj, aD, P, ck, aE, cl, p int32
	var q, Q, R int64
	var h, d0, d1, cm, d2 float64
	cn = m.G0
	n = cn - 16
	m.G0 = n
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_reinterpret_i64(q)
	if uint64(q) <= 18446743528248705023 {
		goto w
	}
	C = 0
	switch base.I32_wrap_i64(int64(uint64(q)>>32)) & 15 {
	case 0:
		goto i
	default:
	case 2:
		goto x
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		p = C
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = n + 16
	m.StepsLeft = c
	return p
d:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = cl
	p = cl
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B&512 == 0 {
		aE = l
		goto q
	}
	if B&2048 != 0 {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if B&64 != 0 {
		goto E
	}
	r = dV
F:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B&1024 != 0 {
		goto G
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	cg = (dY + 208) & 255
	if uint32(O) < 2 {
		P = cg
		goto j
	}
	ch = cg
	aC = r + 2
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	ci = ch*10 + (dZ+208)&255
	cj = aC + 2
	if uint32(cj) < uint32(r+O<<1) {
		ch = ci
		aC = cj
		goto H
	}
	aD = ci
I:
	if aD < 0 {
		aE = l
		goto q
	}
	P = aD
j:
	ck = 1
	aE = P<<(uint(ck)%32) | ck
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE
	p = 1
	goto b
g:
	if A == 0 {
		p = C
		goto b
	}
	l = A
	goto e
A:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[29])))
	if base.I32_wrap_i64(q) != 0 {
		goto J
	}
	cb = 544
K:
	dU = *(*int32)(unsafe.Add(a, uint32(dT+cb)))
	A = dU
	goto g
B:
	*(*uint32)(unsafe.Add(a, uint32(n)+12)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0 + 32
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cX
	cY = m.G0
	i = cY - 48
	m.G0 = i
	am = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	switch cZ {
	case 0:
		goto L
	case 1:
		goto M
	default:
		w = 0
	}
f:
	m.G0 = i + 48
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	A = w
	goto g
z:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[29])))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+2112))
	A = cW
	goto g
y:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[29])))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+1300))
	A = cT
	goto g
i:
	ah = 0
	cF = m.G0
	f = cF - 48
	m.G0 = f
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == ah)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == ah)|base.F64_ne(h, base.F64_trunc(h))) == ah {
		goto N
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = *(*int32)(unsafe.Add(a, uint32(s)+892))
	if G == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)+888))
	if cH != 10 {
		goto k
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(s)+880))
	if base.F64_ne(h, d1) != 0 {
		goto k
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cI&8 != 0 {
		t = G
		goto h
	}
	m.StepsLeft = c - 1
	cJ = Fn6706(m, l0, G)
	a = m.M
	c = m.StepsLeft
	t = cJ
h:
	m.G0 = f + 48
	if t != 0 {
		l = t
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cO < 2 {
		p = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ai = l0 + 1104
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ai == cP {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ak = l0 + 1128
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ak != cQ {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = al + 3816
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+3820)) = ak
	goto d
w:
	aF = 0
	if base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == aF)|(base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == aF)|base.B2i32(9218868437227405311 < uint64(q&9223372036854775807))) != 0 {
		goto i
	}
	S = base.I32_trunc_sat_f64_s(h)
	if base.B2i32(S < 0)|base.F64_ne(h, base.F64_convert_i32_s(S)) != 0 {
		goto i
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = S<<(uint(T)%32) | T
	p = T
	goto b
x:
	o = base.I32_wrap_i64(q)
	cs = m.G0
	e = cs - 32
	m.G0 = e
	if 256 <= uint32(o) {
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(cv+o<<2)+uint32(_consts[42])))
	if aK != 0 {
		F = aK
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	aN = e + 28
	aO = e + 16
R:
	aa = aN
	ab = aO
	aP = 1
	D = o
S:
	aQ = aa - ab
	if aQ <= 9 {
		goto T
	}
U:
	m.StepsLeft = c - 1
	cy = Fn622(m, ab, D)
	a = m.M
	c = m.StepsLeft
	aT = cy
V:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aU)
	if aP != 0 {
		goto W
	}
X:
	aV = e + 16
	m.StepsLeft = c - 1
	E = Fn6707(m, l0, aV, aT-aV, e+8)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		x = E
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+892)) = E
	*(*float64)(unsafe.Add(a, uint32(ac)+880)) = base.F64_convert_i32_s(o)
	*(*int32)(unsafe.Add(a, uint32(ac)+888)) = 10
	x = E
l:
	m.G0 = e + 32
	if x != 0 {
		l = x
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cC < 2 {
		p = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ad = l0 + 1104
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ad == cD {
		goto Y
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	af = l0 + 1128
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if af != cE {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ag + 3816
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+3820)) = af
	goto d
C:
	U = base.I32_wrap_i64(q)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if co&8 != 0 {
		l = U
		goto e
	}
	m.StepsLeft = c - 1
	aG = Fn6706(m, l0, U)
	a = m.M
	c = m.StepsLeft
	if aG != 0 {
		l = aG
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cp < 2 {
		p = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	V = l0 + 1104
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if V == cq {
		goto aa
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	X = l0 + 1128
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if X != cr {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Y + 3816
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+3820)) = X
	goto d
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = W + 3936
	aH = *(*int32)(unsafe.Add(a, uint32(W)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aH
	*(*int32)(unsafe.Add(a, uint32(aH))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+3940)) = V
	goto ab
r:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cA&8 != 0 {
		x = F
		goto l
	}
	m.StepsLeft = c - 1
	cB = Fn6706(m, l0, F)
	a = m.M
	c = m.StepsLeft
	x = cB
	goto l
ac:
	cw = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cw)
	aa = aM
	ab = e + 16 | 1
	aP = 0
	D = 0 - o
	goto S
m:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	aM = e + 28
	if o < aL {
		goto ac
	}
	aN = aM
	aO = e + 16
	goto R
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+892))
	if aJ == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+888))
	if ct != 10 {
		goto m
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(Z)+880))
	if base.F64_ne(d0, base.F64_convert_i32_s(o)) != 0 {
		goto m
	}
	F = aJ
	goto r
T:
	aR = 1
	aS = int32(uint32((32-base.I32_clz(D|aR))*1233) >> 12)
	cx = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[43])))
	if aQ < aS-base.B2i32(uint32(D) < uint32(cx))+aR {
		aT = aa
		goto V
	}
	goto U
W:
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ae + 3936
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3940)) = ad
	goto Z
N:
	m.StepsLeft = c - 1
	cG = Fn1780(m, l0, base.I32_trunc_sat_f64_s(h))
	a = m.M
	c = m.StepsLeft
	t = cG
	goto h
k:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	cK = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cK&1 != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	cL = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if cL == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 6
	*(*int64)(unsafe.Add(a, _consts[35])) = 94489280506
	cM = 101
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(cM)
	*(*int32)(unsafe.Add(a, _consts[37])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[38])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[39])) = 9
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f
	aY = f + 32
	m.StepsLeft = c - 1
	Fn10886(m, h, aY)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+cN))) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	m.StepsLeft = c - 1
	H = Fn6707(m, l0, f, aZ, aY)
	a = m.M
	c = m.StepsLeft
	if H == a0 {
		t = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+892)) = H
	*(*float64)(unsafe.Add(a, uint32(s)+880)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+888)) = 10
	t = H
	goto h
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aj + 3936
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+3940)) = ai
	goto P
n:
	if v == 0 {
		goto ad
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dM&8 != 0 {
		w = v
		goto f
	}
	m.StepsLeft = c - 1
	b7 = Fn6706(m, l0, v)
	a = m.M
	c = m.StepsLeft
	if b7 != 0 {
		w = b7
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dN < 2 {
		w = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ax = l0 + 1104
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ax == dO {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	az = l0 + 1128
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if az == dP {
		goto ag
	}
ah:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = ca
	w = ca
	goto f
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = c3 & 8
	d = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if 0 <= d {
		goto ai
	}
	if a3 != 0 {
		goto aj
	}
	b = i
ak:
	bc = i + 33
	if 10 <= bc-b {
		goto al
	}
	bV = bc
am:
	z = bV - i
	if uint32(z) <= 2 {
		goto an
	}
	if uint32(z) < 1073741823 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dJ + b3
	b4 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, b4)
	a = m.M
	c = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dK - b3
	b6 = b4
ao:
	v = b6
	goto n
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[41])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[42])))
	v = c2
	goto n
ai:
	if a3 != 0 {
		goto ap
	}
	j = d
aq:
	c4 = m.G0
	g = c4 - 48
	m.G0 = g
	if 256 <= uint32(j) {
		goto ar
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[41])))
	db = *(*int32)(unsafe.Add(a, uint32(da+j<<2)+uint32(_consts[42])))
	K = db
o:
	m.G0 = g + 48
	v = K
	goto n
ap:
	j = 0 - d
	goto aq
t:
	m.StepsLeft = c - 1
	u = Fn5978(m, l0, g, ba-g)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		K = u
		goto o
	}
	if base.B2i32(j < 0)|base.B2i32(65535 < uint32(j)) != 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if bb&2048 != 0 {
		goto u
	}
	dc = j<<16 | bb | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(dc))
u:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = u
	*(*float64)(unsafe.Add(a, uint32(an))) = cm
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 10
	K = u
	goto o
ar:
	cm = base.F64_convert_i32_s(j)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+892))
	if a4 == 0 {
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+888))
	if c5 != 10 {
		goto v
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(I)+880))
	if base.F64_eq(d2, cm) != 0 {
		K = a4
		goto o
	}
v:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(a5)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = R
	an = I + 880
	if j < a5 {
		goto as
	}
	ao = g
	J = j
at:
	a6 = g + 33
	a7 = a6 - ao
	if a7 <= 9 {
		goto au
	}
av:
	m.StepsLeft = c - 1
	c8 = Fn622(m, ao, J)
	a = m.M
	c = m.StepsLeft
	ba = c8
	goto t
as:
	c6 = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c6)
	ao = g | 1
	J = 0 - j
	goto at
au:
	a8 = 1
	a9 = int32(uint32((32-base.I32_clz(J|a8))*1233) >> 12)
	c7 = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[43])))
	if a7 < a9-base.B2i32(uint32(J) < uint32(c7))+a8 {
		ba = a6
		goto t
	}
	goto av
aj:
	dd = 45
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dd)
	b = i | 1
	goto ak
al:
	if uint32(d) <= 999999 {
		goto aw
	}
	if uint32(d) <= 99999999 {
		goto ax
	}
	au = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto ay
	}
	y = 1
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(au<<(uint(y)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dE)
	bL = d - au*100000000
	bM = 1000000
	bN = base.I32_div_u_s(bL, bM)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<(uint(y)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dF)
	bO = bL - bN*bM
	bP = 10000
	bQ = base.I32_div_u_s(bO, bP)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<(uint(y)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dG)
	bR = bO - bQ*bP
	bS = 65535
	bT = 100
	bU = base.I32_div_u_s(bR&bS, bT)
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<(uint(y)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dH)
	dI = int32(*(*uint16)(unsafe.Add(a, uint32((bR-bU*bT)&bS<<(uint(y)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(dI)
	k = b + 10
a:
	bV = k
	goto am
aw:
	if uint32(d) <= 9999 {
		goto az
	}
	aq = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto aA
	}
	ar = 1
	do = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(ar)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(do)
	bj = d - aq*10000
	bk = 65535
	bl = 100
	bm = base.I32_div_u_s(bj&bk, bl)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<(uint(ar)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32((bj-bm*bl)&bk<<(uint(ar)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dq)
	k = b + 6
	goto a
az:
	if uint32(d) <= 99 {
		goto aB
	}
	bd = d & 65535
	ap = base.I32_div_u_s(bd, int32(100))
	if uint32(d) <= 999 {
		goto aC
	}
	be = 1
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(be)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32((d-ap*100)&65535<<(uint(be)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dk)
	k = b + 4
	goto a
aB:
	if !(uint32(d) <= 9) {
		df = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[44]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(df)
		k = b + 2
		goto a
	}
	de = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(de)
	k = b + 1
	goto a
aC:
	dg = ap | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dg)
	dh = base.I32_rem_u_s(bd, int32(100))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<1)+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(di)
	k = b + 3
	goto a
aA:
	dl = aq | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dl)
	bf = base.I32_rem_u_s(d, int32(10000))
	bg = 100
	bh = base.I32_div_u_s(bf, bg)
	bi = 1
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(bi)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dm)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32((bf-bh*bg)&65535<<(uint(bi)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dn)
	k = b + 5
	goto a
ax:
	as = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		L = 1
		dv = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(L)%32))+uint32(_consts[44]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dv)
		bu = d - as*1000000
		bv = 10000
		bw = base.I32_div_u_s(bu, bv)
		dw = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<(uint(L)%32))+uint32(_consts[44]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(dw)
		bx = bu - bw*bv
		by = 65535
		bz = 100
		bA = base.I32_div_u_s(bx&by, bz)
		dx = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<(uint(L)%32))+uint32(_consts[44]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dx)
		dy = int32(*(*uint16)(unsafe.Add(a, uint32((bx-bA*bz)&by<<(uint(L)%32))+uint32(_consts[44]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dy)
		k = b + 8
		goto a
	}
	dr = as + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dr)
	bn = base.I32_rem_u_s(d, int32(1000000))
	bo = 10000
	bp = base.I32_div_u_s(bn, bo)
	at = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(at)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ds)
	bq = bn - bp*bo
	br = 65535
	bs = 100
	bt = base.I32_div_u_s(bq&br, bs)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<(uint(at)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32((bq-bt*bs)&br<<(uint(at)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(du)
	k = b + 7
	goto a
ay:
	dz = au | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dz)
	bB = base.I32_rem_u_s(d, int32(100000000))
	bC = 1000000
	bD = base.I32_div_u_s(bB, bC)
	N = 1
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<(uint(N)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(dA)
	bE = bB - bD*bC
	bF = 10000
	bG = base.I32_div_u_s(bE, bF)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<(uint(N)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(dB)
	bH = bE - bG*bF
	bI = 65535
	bJ = 100
	bK = base.I32_div_u_s(bH&bI, bJ)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<(uint(N)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(dC)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32((bH-bK*bJ)&bI<<(uint(N)%32))+uint32(_consts[44]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(dD)
	k = b + 9
	goto a
p:
	b6 = aw
	goto ao
c:
	m.StepsLeft = c - 1
	dL = Fn5978(m, l0, i, z)
	a = m.M
	c = m.StepsLeft
	aw = dL
	goto p
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[45])))
	if b5 != 0 {
		aw = b5
		goto p
	}
	goto c
an:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z == 0 {
		goto aD
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41])))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z == 1 {
		goto aE
	}
	if base.I32_extend8_s(av) < 0 {
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))))
	if bY == 255 {
		goto c
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if bZ < 0 {
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[46]))))
	if b0 == 255 {
		goto c
	}
	b1 = bX + bY<<8 + b0<<2
aF:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == 0 {
		goto c
	}
	aw = b2
	goto p
aE:
	b1 = bX + av<<2 + 16384
	goto aF
ad:
	w = 0
	goto f
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ay + 3936
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = b8
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+3940)) = ax
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aA + 3816
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b9
	*(*int32)(unsafe.Add(a, uint32(b9))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+3820)) = az
	goto ah
J:
	cb = 1876
	goto K
D:
	P = int32(uint32(B) >> 16)
	goto j
E:
	r = l + 8
	goto F
G:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cc = (dW - 48) & 255
	if uint32(O) < 2 {
		P = cc
		goto j
	}
	cd = cc
	aB = r + 1
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ce = cd*10 + (dX-48)&255
	cf = aB + 1
	if uint32(cf) < uint32(O+r) {
		cd = ce
		aB = cf
		goto aG
	}
	aD = ce
	goto I
}
func Fn6876(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, bE, b, bF, bG, bH, as, L, N, bI, f, O, at, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, P, au, Q, bT, bU, bV, R, bW, bX int32
	var t, bY, bZ, av, b0, p, b1, aw, b2, S, b3, u, T, ax, b4, b5 int32
	var ay, b6, b7, b8, b9, ca, U, az, V, cb, cc, cd, W, ce, cf, v int32
	var cg, ch, aA, ci, i, aB, cj, ck, cl, w, aC, aD, aE, aF, cm, cn int32
	var aG, co, aH, aI, aJ, cp, cq, cr, cs, ct, X, aK, Y, cu, cv, cw int32
	var Z, cx, cy, x, cz, cA, aL, cB, q, aa, cC, cD, aM, aN, cE, ab int32
	var cF, cG, cH, cI, cJ, ac, aO, ad, cK, cL, cM, ae, cN, cO, y, cP int32
	var cQ, aP, cR, k, aQ, aR, z, cS, A, aS, aT, aU, af, cT, cU, aV int32
	var g, j, aW, l, cV, aX, aY, B, ag, cW, cX, cY, aZ, ah, cZ, c0 int32
	var c1, a0, a1, a2, c2, a3, c3, c4, h, a4, ai, a5, a6, C, aj, a7 int32
	var a8, a9, ba, c5, bb, bc, bd, ak, be, al, bf, c6, bg, bh, c7, bi int32
	var bj, c8, bk, bl, c9, bm, bn, bo, D, E, am, an, F, ao, bp, bq int32
	var br, da, bs, bt, G, bu, db, dc, r, s, bv, dd, de, df, ap, bw int32
	var n, dg, dh, aq, di, dj, dk, o, dl, dm, H, dn, do, bx, dp, dq int32
	var dr, I, ds, dt, by, du, dv, dw, dx, ar, J, K, dy, bz, dz, bA int32
	var dA, dB, bB, dC, dD, dE int32
	var d, bC, bD int64
	_, _ = cV, dB
	e = 0
	d = 0
	bE = m.G0
	b = bE - 448
	m.G0 = b
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 180
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25432296
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+444)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 256
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	m.StepsLeft = c - 1
	Fn6591(m, b+56)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == e {
		goto l
	}
	L = 0
	N = as
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if N != 2 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bI != 2 {
		goto m
	}
	f = b + 56
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = 1
	if uint32(O-at) <= uint32(at) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25432296
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+444)))
	if uint32(dC) < 3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto g
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F != 1 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	r = dc
	s = 105
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	m.StepsLeft = c - 1
	Fn5445(m, l1, 8406500, b+32)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bv == 2 {
		goto w
	}
x:
	if bv != 1 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	ar = dw
z:
	J = ar
	K = ar
i:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if bz != 0 {
		goto A
	}
	bA = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy - bA
	m.StepsLeft = c - 1
	Fn5445(m, l1, 8637053, b)
	a = m.M
	c = m.StepsLeft
C:
	m.StepsLeft = c - 1
	dB = Fn6593(m, b+56)
	a = m.M
	c = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB != 0 {
		L = L + 1
		N = bB
		goto p
	}
	goto l
m:
	aJ = base.B2i32(N != 1)
	if aJ == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aK = X & 3
	if 2 <= uint32(aK) {
		goto F
	}
	Z = X & -4
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if cx&1 != 0 {
		goto G
	}
	x = Z
H:
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if cz&1 != 0 {
		goto I
	}
	aL = x
J:
	cB = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	q = cB
c:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if cC&1 != 0 {
		goto K
	}
	aM = aa
L:
	bD = *(*int64)(unsafe.Add(a, uint32(aM+24)))
	if bD&-4294967296 == -523986010112 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bD))+60))
	if aN != 0 {
		goto M
	}
	ab = 0
N:
	if aJ == 0 {
		goto O
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cH == 0 {
		goto P
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aO = ac & 3
	if 2 <= uint32(aO) {
		goto Q
	}
	ae = ac & -4
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if cN&1 != 0 {
		goto R
	}
	y = ae
S:
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if cP&1 != 0 {
		goto T
	}
	aP = y
U:
	cR = *(*int32)(unsafe.Add(a, uint32(aP+32)))
	k = cR
d:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR == aQ {
		am = ab
		an = aQ
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+52))
	A = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	aS = 33
	aT = A + aS
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	af = aT + aU
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(A+32))))
	aV = af + (cT - (aU + int32(uint32(cU)>>2)&12)) - aS
	if af == aV {
		goto V
	}
	g = af
	j = z
	aW = 0
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if l == -128 {
		E = j
		goto j
	}
	cV = base.B2i32(l < 0)
	if l < 0 {
		goto X
	}
	aX = 15
Y:
	aY = aW + aX&l
	if aR-aT < aY {
		E = j
		goto j
	}
	if l < 0 {
		goto Z
	}
	B = int32(uint32(l&240) >> 4)
aa:
	switch B {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	default:
		h = j
	}
a:
	a4 = 1
	ai = g + a4
	if a4<<(uint(B)%32)&482 != 0 {
		D = ai
		goto n
	}
	a5 = 3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B<<(uint(a5)%32))+uint32(_consts[47]))))
	C = base.I32_extend8_s(a6)
	if a6&a5 != 0 {
		goto ag
	}
	ak = ai
	be = C
ah:
	if uint32(C-1) < 3 {
		D = ak
		goto n
	}
	al = ak
	bf = be
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if c6 < 0 {
		goto aj
	}
	bg = 1
ak:
	bh = al + bg
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	if c7 < 0 {
		goto al
	}
	bi = 1
am:
	bj = bh + bi
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	if c8 < 0 {
		goto an
	}
	bk = 1
ao:
	bl = bj + bk
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if c9 < 0 {
		goto ap
	}
	bm = 1
aq:
	bn = bl + bm
	bo = bf - 4
	if bo != 0 {
		al = bn
		bf = bo
		goto ai
	}
	D = bn
n:
	if D != aV {
		g = D
		j = h
		aW = aY
		goto W
	}
	E = h
j:
	am = ab
	an = E
	goto h
k:
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = 1
	if uint32(T-ax) <= uint32(ax) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	S = b2
	goto k
q:
	if O != 2 {
		goto av
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if bJ == 2 {
		bK = *(*int32)(unsafe.Add(a, uint32(f)+60))
		bL = *(*int32)(unsafe.Add(a, uint32(bK)+288))
		bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
		bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
		S = bN
		goto k
	}
av:
	if O == 1 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if bQ == 0 {
		goto ax
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+44))
	P = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	au = P & 3
	if 2 <= uint32(au) {
		goto ay
	}
	R = P & -4
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if bW&1 != 0 {
		goto az
	}
	t = R
aA:
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if bY&1 != 0 {
		goto aB
	}
	av = t
aC:
	b0 = *(*int32)(unsafe.Add(a, uint32(av+32)))
	p = b0
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int64)(unsafe.Add(a, uint32(b1+24)))
	if bC&-4294967296 == -523986010112 {
		goto as
	}
	aw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC))+60))
	if aw != 0 {
		goto au
	}
	S = 0
	goto k
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	p = bP
	goto e
ax:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+360))
	p = bR
	goto e
ay:
	if au == 3 {
		goto at
	}
	Q = P & -4
	bT = 0
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if bU&1 == bT {
		p = Q
		goto e
	}
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	p = bV & -8
	goto e
az:
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	t = bX & -8
	goto aA
aB:
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	av = bZ & -8
	goto aC
aD:
	am = S
	an = aI
	goto h
ar:
	if T != 2 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if b4 != 2 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	aI = b5
aE:
	m.G0 = u + 16
	goto aD
aF:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	if T == ay {
		goto aG
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if b8 == 0 {
		goto aH
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+44))
	U = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	az = U & 3
	if 2 <= uint32(az) {
		goto aI
	}
	W = U & -4
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if ce&1 != 0 {
		goto aJ
	}
	v = W
aK:
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if cg&1 != 0 {
		goto aL
	}
	aA = v
aM:
	ci = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	i = ci
f:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aB != 0 {
		goto aN
	}
	aH = 0
aO:
	aI = aH
	goto aE
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	i = b7
	goto f
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+360))
	i = b9
	goto f
aI:
	if az == 3 {
		goto aF
	}
	V = U & -4
	cb = 0
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cc&1 == cb {
		i = V
		goto f
	}
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	i = cd & -8
	goto f
aJ:
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	v = cf & -8
	goto aK
aL:
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	aA = ch & -8
	goto aM
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+52))
	w = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	aC = 33
	aD = w + aC
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aF = aD + aE
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	aG = 12
	m.StepsLeft = c - 1
	co = Fn6877(m, cj, ck, aF, aF+(cm-(aE+int32(uint32(cn)>>2)&aG))-aC, aD, aB, u+aG)
	a = m.M
	c = m.StepsLeft
	aH = co
	goto aO
D:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	q = cq
	goto c
E:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+416))
	q = cs
	goto c
F:
	if aK == 3 {
		goto u
	}
	Y = X & -4
	cu = 0
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if cv&1 == cu {
		q = Y
		goto c
	}
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	q = cw & -8
	goto c
G:
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	x = cy & -8
	goto H
I:
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	aL = cA & -8
	goto J
K:
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	aM = cD & -8
	goto L
M:
	cE = *(*int32)(unsafe.Add(a, uint32(aN)))
	ab = cE
	goto N
O:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	k = cG
	goto d
P:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+416))
	k = cI
	goto d
Q:
	if aO == 3 {
		goto s
	}
	ad = ac & -4
	cK = 0
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if cL&1 == cK {
		k = ad
		goto d
	}
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	k = cM & -8
	goto d
R:
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	y = cO & -8
	goto S
T:
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	aP = cQ & -8
	goto U
V:
	E = z
	goto j
X:
	aX = 127
	goto Y
ab:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if !(c4 < 0) {
	}
	h = j
	goto a
ad:
	a3 = j + 1
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if 0 <= c3 {
		h = a3
		goto a
	}
	h = a3
	goto a
ac:
	h = j + 1
	goto a
af:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if ah < 0 {
		goto aP
	}
	a0 = ah
	a1 = 1
aQ:
	a2 = z + a0
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(g+1+a1))))
	if 0 <= c2 {
		h = a2
		goto a
	}
	h = a2
	goto a
ae:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if ag < 0 {
		goto aR
	}
	aZ = ag
aS:
	h = aZ + z
	goto a
Z:
	B = 8
	goto aa
aR:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	aZ = cW | (cX<<16 | ag&127<<24 | cY<<8)
	goto aS
aP:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	a0 = cZ | (c0<<16 | ah&127<<24 | c1<<8)
	a1 = 4
	goto aQ
ag:
	aj = ai
	a7 = C
	a8 = C & 3
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = 1
	ba = a7 - a9
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if c5 < 0 {
		goto aU
	}
	bb = a9
aV:
	bc = aj + bb
	bd = a8 - 1
	if bd != 0 {
		aj = bc
		a7 = ba
		a8 = bd
		goto aT
	}
	ak = bc
	be = ba
	goto ah
aU:
	bb = 4
	goto aV
aj:
	bg = 4
	goto ak
al:
	bi = 4
	goto am
an:
	bk = 4
	goto ao
ap:
	bm = 4
	goto aq
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if base.B2i32(F != 2)|base.B2i32(ao != 1) == 0 {
		goto aW
	}
	bs = 63
	if ao == 2 {
		goto aX
	}
	bt = bs
aY:
	if F != 2 {
		goto aZ
	}
	G = bt
a0:
	bu = 0
	switch F {
	case 0:
		r = bu
		s = G
		goto b
	default:
	case 2:
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bp != 0 {
		goto a2
	}
	bq = 73
a3:
	if bp == 1 {
		goto a4
	}
	br = bq
a5:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = da
	s = br
	goto b
a2:
	bq = 63
	goto a3
a4:
	br = 98
	goto a5
aX:
	bt = 87
	goto aY
aZ:
	G = bs
	goto a0
a1:
	if ao != 1 {
		r = bu
		s = G
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = db
	s = G
	goto b
a6:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dA
	m.StepsLeft = c - 1
	Fn5445(m, l1, 8637250, b+16)
	a = m.M
	c = m.StepsLeft
	goto C
w:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dd == 2 {
		goto a6
	}
	goto x
a7:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ar = dx
	goto z
y:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de == 0 {
		goto a7
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bw = ap & 3
	if 2 <= uint32(bw) {
		goto a8
	}
	o = ap & -4
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if dl&1 != 0 {
		goto a9
	}
	H = o
ba:
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if dn&1 != 0 {
		goto bb
	}
	bx = H
bc:
	dp = *(*int32)(unsafe.Add(a, uint32(bx+32)))
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if dq&1 != 0 {
		goto bd
	}
	I = o
be:
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if ds&1 != 0 {
		goto bf
	}
	by = I
bg:
	du = *(*int32)(unsafe.Add(a, uint32(by+32)))
	J = dp
	K = du
	goto i
a8:
	if bw == 3 {
		goto g
	}
	n = ap & -4
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if dg&1 != 0 {
		goto bh
	}
	aq = n
bi:
	di = 0
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if dj&1 == di {
		J = aq
		K = n
		goto i
	}
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	J = aq
	K = dk & -8
	goto i
bh:
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	aq = dh & -8
	goto bi
a9:
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	H = dm & -8
	goto ba
bb:
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	bx = do & -8
	goto bc
bd:
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	I = dr & -8
	goto be
bf:
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	by = dt & -8
	goto bg
A:
	dz = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = dz + 33
	goto B
r:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	m.G0 = b + 448
	m.StepsLeft = c
	return
}
func Fn7220(m *base.Module, l0 int32, l1 int32) int32 {
	var I uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bE, c, bF, J, r, bG, ar, o, bH, bI, A, bJ, bK, B, as int32
	var bL, at, g, bM, au, bN, bO, av, bP, bQ, aw, C, bR, bS, bT, bU int32
	var bV, ax, bW, bX, ay, bY, bZ, az, b0, K, b1, L, aA, b2, aB, aC int32
	var aD, aE, aF, b3, b4, b5, aG, aH, b6, aI, N, b7, b8, w, b9, aJ int32
	var ca, cb, cc, aK, cd, aL, aM, aN, ce, cf, cg, aO, f, ch, ci, O int32
	var aP, cj, aQ, ck, aR, cl, cm, cn, aS, co, aT, cp, aU, P, cq, u int32
	var h, Q, aV, aW, aX, cr, cs, ct, cu, s, aY, cv, R, aZ, x, e int32
	var a0, v, a1, cw, cx, a2, S, T, U, a3, cy, cz, cA, cB, cC, a4 int32
	var a5, cD, j, cE, cF, cG, cH, a6, a7, cI, a8, a9, V, k, cJ, cK int32
	var W, cL, cM, cN, ba, bb, cO, X, cP, cQ, cR, bc, D, cS, bd, Y int32
	var be, Z, bf, aa, bg, cT, bh, bi, bj, bk, i, cU, p, cV, cW, cX int32
	var cY, cZ, c0, c1, bl, c2, c3, c4, c5, c6, ab, c7, c8, c9, da, ac int32
	var bm, db, l, dc, bn, bo, y, dd, ad, t, ae, de, df, bp, bq, dg int32
	var dh, di, dj, dk, dl, af, ag, dm, br, ah, ai, dn, do, E, F, bs int32
	var z, G, dp, aj, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, d, bt int32
	var dA, dB, dC, ak, bu, bv, dD, dE, dF, dG, dH, dI, bw, dJ, dK, n int32
	var bx, dL, dM, dN, dO, dP, al, by, dQ, dR, dS, am, dT, dU, dV, dW int32
	var dX, H, dY, dZ, d0, d1, d2, q, an, d3 int32
	var bz, bA, d4, ao, bB, bC, d5, ap, d6, bD, d7 int64
	_, _, _, _, _, _, _, _, _, _, _ = co, ct, cE, cF, cG, cS, c2, c7, dK, dT, d4
	aq = 0
	bE = m.G0
	c = bE - 48
	m.G0 = c
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(bF-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	r = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = c + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bG
	o = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	if base.B2i32(base.B2i32(A == 25454080)|base.B2i32(A == 25454032) == aq)&base.B2i32(A != 25454056) == aq {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK == 0 {
		goto k
	}
	if A == 25489056 {
		goto l
	}
w:
	B = c + 44
	as = c + 32
	bL = m.G0
	at = 16
	g = bL - at
	m.G0 = g
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	au = *(*int32)(unsafe.Add(a, uint32(bM+at)))
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = *(*int32)(unsafe.Add(a, uint32(bO)))
	if base.B2i32(av == 25489032)|base.B2i32(av == 25489056) == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(au+16)))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT == 25489056 {
		w = C
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if uint32(aw) <= uint32(bU) {
		w = C
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = 16
	bW = *(*int32)(unsafe.Add(a, uint32(bV+ax)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+ax)))
	m.StepsLeft = b - 1
	ay = Fn5921(m, l0, bX, aw, 8637760)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bY
	if ay == 0 {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	az = 16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+az)))
	K = *(*int32)(unsafe.Add(a, uint32(b0+az)))
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+4))))
	if b1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d2 = m.G0
	q = d2 - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8579281
	an = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, an, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	d3 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn973(m, d3, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = an
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	m.G0 = c + 48
	m.StepsLeft = b
	return H
l:
	aJ = J + 16
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if base.B2i32(aK == 25489032)|base.B2i32(aK == 25489056) != 0 {
		goto n
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+40))))
	if cd&64 == 0 {
		goto n
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 604, aL, 1)
	a = m.M
	b = m.StepsLeft
	H = aL
	goto f
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617233
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bz = *(*int64)(unsafe.Add(a, uint32(o+40)))
	if bz&7 != 4 {
		goto k
	}
	if bz&16 == 0 {
		goto w
	}
	goto l
A:
	if w == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b9-16))) = base.I64_extend_i32_u(w) | -498216206336
	H = 1
	goto f
e:
	m.G0 = g + 16
	goto A
x:
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	w = bP
	goto e
g:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	w = N
	goto e
y:
	N = 0
	goto g
C:
	aI = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 480, aI)
	a = m.M
	b = m.StepsLeft
	N = aI
	goto g
m:
	I++
	if I&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+4))))
	aA = L + 1
	if aA == 0 {
		goto C
	}
	b2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(K)+4)), base.Ui32(L), base.Ui32(aA)))
	if b2 != L {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = aC + 16
	bA = *(*int64)(unsafe.Add(a, uint32(aD)))
	if uint64(bA) < 18446743571198377984 {
		goto h
	}
	aE = base.I32_wrap_i64(bA)
	aF = aE & -1048576
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if b3 != 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	if b5 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3551(m, aE)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(aD))) = base.I64_extend_i32_u(aB) | -498216206336
	aG = *(*int32)(unsafe.Add(a, uint32(aB&-1048576)))
	if aG != 0 {
		goto D
	}
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = b6
	goto g
D:
	aH = 0
	m.StepsLeft = b - 1
	Fn1174(m, aG, aC, aH, aH, 1)
	a = m.M
	b = m.StepsLeft
	goto E
B:
	H = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	aN = c + 12
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if base.B2i32(aO != 25489032)&base.B2i32(aO != 25489056) == aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	aU = 8
	P = c + aU
	cq = m.G0
	u = cq - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l0
	m.StepsLeft = b - 1
	h = Fn11186(m, l0, 8637760, aU, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aV = Q + 16
	aW = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if aW == 0 {
		s = aV
		goto o
	}
	aX = Q & -1048576
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cr != 0 {
		s = aV
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	ct = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cs)+48)), base.Ui32(aW)))
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	s = cu + 16
o:
	ao = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if ao&7 != 4 {
		goto G
	}
	if base.B2i32(ao&4294967272 == 0) == 0 {
		goto H
	}
	bB = *(*int64)(unsafe.Add(a, uint32(s)))
	aY = base.I32_wrap_i64(bB)
	bC = *(*int64)(unsafe.Add(a, uint32(aY-48)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aY-40))))
	if base.I32_wrap_i64(int64(uint64(bC&4294967295*base.I64_extend_i32_u(int32(1)<<(uint(cv)%32)))>>32))|base.B2i32(4294967296 <= uint64(bC)) != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ao&16 | -541165879294
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(s)+8)))
	m.StepsLeft = b - 1
	Fn5281(m, l0, P)
	a = m.M
	b = m.StepsLeft
	R = h + 40
	*(*int64)(unsafe.Add(a, uint32(R))) = -541165879296
	aZ = h + 24
	*(*int64)(unsafe.Add(a, uint32(aZ))) = d5
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -532575944704
	x = 2
	ap = *(*int64)(unsafe.Add(a, uint32(u+8)))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = ap
	if uint64(ap) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap)&-1048576)))
	if e == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if a0 != h {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(x) < uint32(v) {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a2 = cx + v
	if uint32(a2) < uint32(x) {
		goto i
	}
	S = 3
	T = a2
K:
	if uint32(x) < uint32(v) {
		goto L
	}
	U = v
M:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = U
	if uint32(S) < uint32(T) {
		goto N
	}
	a3 = S
O:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = a3 - U
P:
	*(*int64)(unsafe.Add(a, uint32(h+16))) = bB & 4294967295
	d6 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = d6&4294967288 | -541165879292
	a4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a4 == 0 {
		goto a
	}
	a5 = h & -1048576
	cD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cD != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	cE = 48
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	cG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(a4)))
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(cH) < uint32(a6) {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	cI = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if cI != 0 {
		goto a
	}
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if a9 == -1 {
		goto Q
	}
	V = a9
R:
	if uint32(a8) < uint32(V) {
		goto a
	}
	k = a7 + 832
	cJ = 5
	cK = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cK+172)))
	cL = *(*int32)(unsafe.Add(a, uint32(W)+112))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+968))
	if cM != 0 {
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(ba)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(a8) | base.I64_extend_i32_u(V)<<32
	if cN == bb {
		goto S
	}
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(c4)
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if c5 != 99 {
		goto a
	}
T:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(cJ))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(c6)+68))
	c7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ab)+1260)), base.Ui32(int32(2))))
	c8 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+1276)), uint32(c8))
	m.StepsLeft = b - 1
	Fn7353(m, ab)
	a = m.M
	b = m.StepsLeft
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+796))
	if da != 0 {
		goto U
	}
V:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
W:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E != 0 {
		goto X
	}
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	H = base.B2i32(E != 0)
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	goto W
Z:
	ag = 0
	dm = m.G0
	br = 16
	ah = dm - br
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8462372, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + br
	ai = ag
	goto j
aa:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	f = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	if ci == 0 {
		goto aa
	}
ab:
	I++
	if I&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	aP = O + 1
	if aP == 0 {
		goto Z
	}
	cj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f)+4)), base.Ui32(O), base.Ui32(aP)))
	if cj != O {
		goto ab
	}
	m.StepsLeft = b - 1
	aQ = Fn11203(m, l0, f, ch, 8637760, 25489032)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		ai = aQ
		goto j
	}
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	if ck != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ai = 0
	goto j
ad:
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp+40))) = aT
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aR = 1
	cl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4)), base.Ui32(aR)))
	if cl == aR {
		goto ae
	}
af:
	goto p
ae:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cm != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, f+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
		goto af
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+88))
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	m.StepsLeft = b - 1
	aT = Fn932(m, f+24)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1210(m, f+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f-aS+96)
	a = m.M
	b = m.StepsLeft
	d4 = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(base.I64_extend_i32_u(aS+cn))))
	goto p
I:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610374
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617197
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto P
i:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cy != 1 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cz != 0 {
		goto c
	}
	if a0 != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	cB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cB) < uint32(cC) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
J:
	a1 = 3
	if uint32(a1) < uint32(v) {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+196))
	S = a1
	T = cw + v
	goto K
L:
	U = x
	goto M
N:
	a3 = T
	goto O
ah:
	m.StepsLeft = b - 1
	cA = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto ag
	}
	goto ai
Q:
	V = a6
	goto R
S:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(cO)+68))
	if X != W {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(W)+112))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+968))
	if cQ&-2 == 2 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(X)+112))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(cR)+3668)) = uint8(bc)
	D = *(*int32)(unsafe.Add(a, uint32(X)+112))
	cS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+944))
	if bd == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+940))
	be = bd << 2
	Z = be - 4
	bf = 28
	if Z&bf != bf {
		goto aj
	}
	bk = Y
ak:
	if uint32(Z) < 28 {
		goto r
	}
	i = bk
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(cU)+2316)) = uint8(p)
	cV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*uint8)(unsafe.Add(a, uint32(cV)+2316)) = uint8(p)
	cW = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*uint8)(unsafe.Add(a, uint32(cW)+2316)) = uint8(p)
	cX = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint8)(unsafe.Add(a, uint32(cX)+2316)) = uint8(p)
	cY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*uint8)(unsafe.Add(a, uint32(cY)+2316)) = uint8(p)
	cZ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*uint8)(unsafe.Add(a, uint32(cZ)+2316)) = uint8(p)
	c0 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*uint8)(unsafe.Add(a, uint32(c0)+2316)) = uint8(p)
	c1 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*uint8)(unsafe.Add(a, uint32(c1)+2316)) = uint8(p)
	bl = i + 32
	if bl != Y+be {
		i = bl
		goto al
	}
r:
	c2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(int32(1))))
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if c3 == 99 {
		goto T
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aa = Y
	bg = 0 - (int32(uint32(Z)>>2)+1)&7
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+2316)) = uint8(bh)
	bi = aa + 4
	bj = bg + bh
	if bj != 0 {
		aa = bi
		bg = bj
		goto am
	}
	bk = bi
	goto ak
U:
	ac = u + 4
	bm = 0
	db = m.G0
	l = db - 16
	m.G0 = l
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	bn = *(*int32)(unsafe.Add(a, uint32(dc)+88))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+248))
	*(*int32)(unsafe.Add(a, uint32(bn)+248)) = bm
	if bo == bm {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+1100))
	if 1 < dd {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)+160))
	*(*int32)(unsafe.Add(a, uint32(y)+160)) = ad + 1
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+84))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1304)))
	if de != 0 {
		af = ad
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if df == 4 {
		af = ad
		goto t
	}
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+1304)) = uint8(bp)
	bq = 12
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t + bq
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bo
	dg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(t)+88))
	m.StepsLeft = b - 1
	Fn5501(m, dh, t, l+bq)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+1304)) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(y)+160))
	af = dl - bp
t:
	*(*int32)(unsafe.Add(a, uint32(y)+160)) = af
s:
	m.G0 = l + 16
	goto V
X:
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = F + 16
	bD = *(*int64)(unsafe.Add(a, uint32(bs)))
	if uint64(bD) < 18446743571198377984 {
		goto d
	}
	z = base.I32_wrap_i64(bD)
	G = z & -1048576
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if dp != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if dq == 0 {
		goto d
	}
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(dr)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto d
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if ds == 1 {
		goto an
	}
ao:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, dx, z, dz)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(bs))) = base.I64_extend_i32_u(E) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if d == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bt != F {
		goto ap
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch dA {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
ap:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if dD != 1 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if dE != 0 {
		goto b
	}
	if bt != 0 {
		goto as
	}
at:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = F
	dG = *(*int32)(unsafe.Add(a, uint32(d)+172))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(dG) < uint32(dH) {
		goto b
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if dI == 0 {
		goto au
	}
av:
	n = *(*int32)(unsafe.Add(a, uint32(d)+256))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+144))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+968))
	if dM == 3 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if dN != 99 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	al = dP - 1
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(by) <= uint32(al) {
		goto aw
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+al<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = dR - -1048576
	dS = *(*int32)(unsafe.Add(a, uint32(bx)))
	am = *(*int32)(unsafe.Add(a, uint32(dS)+68))
	dT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(am)+1260)), base.Ui32(int32(1))))
	dU = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(am)+1276)), uint32(dU))
	m.StepsLeft = b - 1
	Fn7353(m, am)
	a = m.M
	b = m.StepsLeft
b:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(dV-16))) = d7 | -498216206336
	goto Y
an:
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+68))
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv+172)))
	if du != dw {
		goto d
	}
	goto ao
u:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	bu = 1
	if uint32(ak) <= uint32(bu) {
		goto ax
	}
	bv = ak
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bv
	goto b
aq:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ak = dC
	goto u
ar:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ak = dB + 1
	goto u
ax:
	bv = bu
	goto ay
as:
	m.StepsLeft = b - 1
	dF = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		goto z
	}
	goto at
au:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(bw)
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+252))
	dK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dJ)+2284)), base.Ui32(bw)))
	goto av
aw:
	m.StepsLeft = b - 1
	Fn10874(m, al, by)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7222(m *base.Module, l0 int32, l1 int32) int32 {
	var bo uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bp, c, bq, D, s, br, ag, p, bs, bt, y, bu, ah, ai, bv int32
	var bw, aj, ak, al, bx, by, bz, am, bA, an, ao, ap, bB, bC, bD, aq int32
	var bE, e, bF, bG, E, ar, bH, as, bI, at, bJ, bK, bL, au, bM, av int32
	var bN, aw, ax, bO, ay, F, az, aA, G, bP, t, g, H, aB, aC, aD int32
	var bQ, bR, bS, bT, q, aE, bU, aF, I, w, f, aG, u, aH, bV, bW int32
	var aI, J, K, L, aJ, bX, bY, bZ, b0, b1, aK, aL, b2, i, b3, b4 int32
	var b5, b6, aM, aN, b7, aO, aP, N, j, b8, b9, O, ca, cb, cc, aQ int32
	var aR, cd, P, ce, cf, cg, aS, z, ch, aT, Q, aU, R, aV, S, aW int32
	var ci, aX, aY, aZ, a0, h, cj, n, ck, cl, cm, cn, co, cp, cq, a1 int32
	var cr, cs, ct, cu, cv, T, cw, cx, cy, cz, U, a2, cA, k, cB, a3 int32
	var a4, x, cC, V, r, W, cD, cE, a5, a6, cF, cG, cH, cI, cJ, cK int32
	var X, cL, cM, A, B, a7, v, a8, cN, cO, cP, Y, cQ, a9, cR, cS int32
	var cT, cU, cV, cW, cX, cY, d, ba, cZ, c0, c1, Z, bb, bc, c2, c3 int32
	var c4, c5, c6, c7, bd, c8, c9, l, be, da, db, dc, dd, de, aa, bf int32
	var df, dg, dh, ab, di, dj, dk, dl, dm, C, dn, do, dp, dq, dr, o int32
	var ac, ds int32
	var bg, bh, bi, bj, dt, ad, bk, bl, bm, du, ae, dv, bn, dw int64
	_, _, _, _, _, _, _, _, _, _, _ = bM, bS, b3, b4, b5, ch, cr, cw, c9, di, dt
	af = 0
	bp = m.G0
	c = bp - 48
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(bq-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = c + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = br
	bg = *(*int64)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	p = base.I32_wrap_i64(bg)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	y = *(*int32)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(base.B2i32(y == 25454080)|base.B2i32(y == 25454032) == af)&base.B2i32(y != 25454056) == af {
		goto q
	}
	if y != 25489056 {
		goto r
	}
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bu-16))) = bg&4294967295 | -498216206336
	C = 1
e:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	m.G0 = c + 48
	m.StepsLeft = b
	return C
t:
	dr = m.G0
	o = dr - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8579281
	ac = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, ac, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	ds = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn973(m, ds, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = D + 16
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.B2i32(am == 25489032)|base.B2i32(am == 25489056) != 0 {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+24)))
	if bA&64 == 0 {
		goto h
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 604, an, 1)
	a = m.M
	b = m.StepsLeft
	C = an
	goto e
r:
	ak = p + 16
	goto g
u:
	ah = 16
	ai = p + ah
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv-ah))))
	if bw != 0 {
		ak = ai
		goto g
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 428, aj, 1)
	a = m.M
	b = m.StepsLeft
	C = aj
	goto e
q:
	bh = *(*int64)(unsafe.Add(a, uint32(p+40)))
	if base.B2i32(bh&16 == 0) == 0 {
		goto s
	}
	if bh&7 == 4 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	ap = c + 12
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if base.B2i32(aq != 25489032)&base.B2i32(aq != 25489056) == ao {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	aA = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + aA
	G = c + 8
	bP = m.G0
	t = bP - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l0
	m.StepsLeft = b - 1
	g = Fn11186(m, l0, 8637760, aA, 5, 25454056)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aB = H + 16
	aC = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if aC == 0 {
		q = aB
		goto i
	}
	aD = H & -1048576
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bQ != 0 {
		q = aB
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	bS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bR)+48)), base.Ui32(aC)))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	q = bT + 16
i:
	ad = *(*int64)(unsafe.Add(a, uint32(q)+24))
	if ad&7 != 4 {
		goto w
	}
	if base.B2i32(ad&4294967272 == 0) == 0 {
		goto x
	}
	bk = *(*int64)(unsafe.Add(a, uint32(q)))
	aE = base.I32_wrap_i64(bk)
	bl = *(*int64)(unsafe.Add(a, uint32(aE-48)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE-40))))
	bm = bl & 4294967295 * base.I64_extend_i32_u(int32(1)<<(uint(bU)%32))
	if base.I32_wrap_i64(int64(uint64(bm)>>32))|base.B2i32(4294967296 <= uint64(bl)) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ad&16 | -541165879294
	du = int64(*(*uint32)(unsafe.Add(a, uint32(q)+8)))
	m.StepsLeft = b - 1
	Fn5281(m, l0, G)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+48))) = base.I64_extend_i32_u(base.I32_wrap_i64(bm))
	aF = g + 24
	*(*int64)(unsafe.Add(a, uint32(aF))) = du
	I = g + 40
	*(*int64)(unsafe.Add(a, uint32(I))) = -541165879280
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -532575944704
	w = 2
	ae = *(*int64)(unsafe.Add(a, uint32(t+8)))
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ae
	if uint64(ae) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ae)&-1048576)))
	if f == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aG != g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(w) < uint32(u) {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aI = bW + u
	if uint32(aI) < uint32(w) {
		goto f
	}
	J = 3
	K = aI
A:
	if uint32(w) < uint32(u) {
		goto B
	}
	L = u
C:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = L
	if uint32(J) < uint32(K) {
		goto D
	}
	aJ = J
E:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aJ - L
F:
	*(*int64)(unsafe.Add(a, uint32(g+16))) = bk & 4294967295
	dv = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dv&4294967288 | -541165879292
	aK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aK == 0 {
		goto a
	}
	aL = g & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b2 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	b3 = 48
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	b5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(aK)))
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(b6) < uint32(aM) {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if b7 != 0 {
		goto a
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aP == -1 {
		goto G
	}
	N = aP
H:
	if uint32(aO) < uint32(N) {
		goto a
	}
	j = aN + 832
	b8 = 5
	b9 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b9+172)))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+968))
	if cb != 0 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(aQ)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(aO) | base.I64_extend_i32_u(N)<<32
	if cc == aR {
		goto I
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(ct)
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cu != 99 {
		goto a
	}
J:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(b8))
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	cw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(T)+1260)), base.Ui32(int32(2))))
	cx = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T)+1276)), uint32(cx))
	m.StepsLeft = b - 1
	Fn7353(m, T)
	a = m.M
	b = m.StepsLeft
a:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+796))
	if cz != 0 {
		goto K
	}
L:
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
M:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A != 0 {
		goto N
	}
O:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	C = base.B2i32(A != 0)
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	bi = *(*int64)(unsafe.Add(a, uint32(e)+56))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	bj = bi & 4294967295 * base.I64_extend_i32_u(int32(1)<<(uint(bF)%32))
	if base.I32_wrap_i64(int64(uint64(bj)>>32))|base.B2i32(4294967296 <= uint64(bi)) == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	goto M
Q:
	ax = 0
	bO = m.G0
	ay = 16
	F = bO - ay
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ax
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8462372, 1, ax)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + ay
	az = 0
	goto j
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	if bG == 0 {
		goto R
	}
S:
	bo++
	if bo&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	ar = E + 1
	if ar == 0 {
		goto Q
	}
	bH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(E), base.Ui32(ar)))
	if bH != E {
		goto S
	}
	m.StepsLeft = b - 1
	as = Fn11203(m, l0, e, base.I32_wrap_i64(bj), 8637760, 25489056)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto T
	}
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	if bI != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aw = as
V:
	az = aw
	goto j
k:
	aw = 0
	goto V
W:
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN+40))) = av
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
U:
	at = 1
	bJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(at)))
	if bJ == at {
		goto X
	}
Y:
	goto k
X:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bK != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, e+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		goto Y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	au = *(*int32)(unsafe.Add(a, _consts[30]))
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	m.StepsLeft = b - 1
	av = Fn932(m, e+24)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1210(m, e+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e-au+96)
	a = m.M
	b = m.StepsLeft
	dt = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(base.I64_extend_i32_u(au+bL))))
	goto k
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610374
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617197
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto F
f:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bX != 1 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bY != 0 {
		goto c
	}
	if aG != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(b0) < uint32(b1) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
z:
	aH = 3
	if uint32(aH) < uint32(u) {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+196))
	J = aH
	K = bV + u
	goto A
B:
	L = w
	goto C
D:
	aJ = K
	goto E
aa:
	m.StepsLeft = b - 1
	bZ = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto Z
	}
	goto ab
G:
	N = aM
	goto H
I:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(cd)+68))
	if P != O {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+968))
	if cf&-2 == 2 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+112))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+3668)) = uint8(aS)
	z = *(*int32)(unsafe.Add(a, uint32(P)+112))
	ch = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+944))
	if aT == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)+940))
	aU = aT << 2
	R = aU - 4
	aV = 28
	if R&aV != aV {
		goto ac
	}
	a0 = Q
ad:
	if uint32(R) < 28 {
		goto m
	}
	h = a0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+2316)) = uint8(n)
	ck = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(ck)+2316)) = uint8(n)
	cl = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(n)
	cm = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(n)
	cn = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(n)
	co = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(co)+2316)) = uint8(n)
	cp = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(n)
	cq = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(n)
	a1 = h + 32
	if a1 != Q+aU {
		h = a1
		goto ae
	}
m:
	cr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(int32(1))))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cs == 99 {
		goto J
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	S = Q
	aW = 0 - (int32(uint32(R)>>2)+1)&7
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+2316)) = uint8(aX)
	aY = S + 4
	aZ = aW + aX
	if aZ != 0 {
		S = aY
		aW = aZ
		goto af
	}
	a0 = aY
	goto ad
K:
	U = t + 4
	a2 = 0
	cA = m.G0
	k = cA - 16
	m.G0 = k
	cB = *(*int32)(unsafe.Add(a, uint32(U)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cB)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+248))
	*(*int32)(unsafe.Add(a, uint32(a3)+248)) = a2
	if a4 == a2 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(U)))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+1100))
	if 1 < cC {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+160))
	*(*int32)(unsafe.Add(a, uint32(x)+160)) = V + 1
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+84))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1304)))
	if cD != 0 {
		X = V
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)+1100))
	if cE == 4 {
		X = V
		goto o
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+1304)) = uint8(a5)
	a6 = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r + a6
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a4
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+88))
	m.StepsLeft = b - 1
	Fn5501(m, cG, r, k+a6)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+1304)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(x)+160))
	X = cK - a5
o:
	*(*int32)(unsafe.Add(a, uint32(x)+160)) = X
n:
	m.G0 = k + 16
	goto L
N:
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = B + 16
	bn = *(*int64)(unsafe.Add(a, uint32(a7)))
	if uint64(bn) < 18446743571198377984 {
		goto d
	}
	v = base.I32_wrap_i64(bn)
	a8 = v & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cN != 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)+8))))
	if cP == 0 {
		goto d
	}
	Y = v & -1048576
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y|int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cQ)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	if cR == 1 {
		goto ag
	}
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	Fn3508(m, cW, v, cY)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(a7))) = base.I64_extend_i32_u(A) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if d == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ba != B {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch cZ {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
ai:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if c2 != 1 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if c3 != 0 {
		goto b
	}
	if ba != 0 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = B
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(c5) < uint32(c6) {
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if c7 == 0 {
		goto an
	}
ao:
	l = *(*int32)(unsafe.Add(a, uint32(d)+256))
	be = *(*int32)(unsafe.Add(a, uint32(l)+144))
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+968))
	if db == 3 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l)+204))
	if dc != 99 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+208)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aa = de - 1
	bf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(bf) <= uint32(aa) {
		goto ap
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(df+aa<<2)))
	*(*int32)(unsafe.Add(a, uint32(l)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(l))) = dg - -1048576
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	ab = *(*int32)(unsafe.Add(a, uint32(dh)+68))
	di = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ab)+1260)), base.Ui32(int32(1))))
	dj = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+1276)), uint32(dj))
	m.StepsLeft = b - 1
	Fn7353(m, ab)
	a = m.M
	b = m.StepsLeft
b:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(dk-16))) = dw | -498216206336
	goto O
ag:
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+68))
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU+172)))
	if cT != cV {
		goto d
	}
	goto ah
p:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	bb = 1
	if uint32(Z) <= uint32(bb) {
		goto aq
	}
	bc = Z
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bc
	goto b
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Z = c1
	goto p
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Z = c0 + 1
	goto p
aq:
	bc = bb
	goto ar
al:
	m.StepsLeft = b - 1
	c4 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto t
	}
	goto am
an:
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(bd)
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+252))
	c9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c8)+2284)), base.Ui32(bd)))
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10874(m, aa, bf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, e, g, I, bk, J, bl, bm, bn, bo, bp, bq, d, u, br, K int32
	var bs, L, N, bt, bu, O, P, bv, bw, h, c, bx, Q, by, bz, i int32
	var v, R, bA, j, S, T, U, V, bB, W, X, w, Y, bC, Z, aa int32
	var bD, ab, ac, bE, ad, o, bF, ae, bG, bH, x, k, af, ag, ah, ai int32
	var bI, aj, ak, y, al, bJ, bK, am, an, bL, ao, p, bM, ap, bN, bO int32
	var z, l, aq, ar, as, at, bP, au, av, A, aw, bQ, bR, ax, ay, bS int32
	var az, q, bT, aA, aB, aC, aD, aE, aF, aG, aH, aI, bU, B, C, aJ int32
	var aK, bV, n, aL, aM, aN, aO, bW, aP, aQ, D, aR, bX, aS, aT, bY int32
	var aU, aV, bZ, aW, aX, aY, aZ, a0, a1, a2, t, b0, a3, b1, a4, b2 int32
	var b3, b4, f, b5, b6 int32
	var a5, a6, a7, E, b7, a8, a9, ba, F, b8, bb, bc, bd, G, r, be int64
	var s, bf, bg, bh, bi, H int64
	var b9 float64
	bj = m.G0
	e = bj - 32
	m.G0 = e
	g = l2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if bk&48 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bl != 25437567 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+672))
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bn == bp {
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if bq != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if d == 0 {
		h = d
		goto b
	}
	u = d & -1048576
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if br != 0 {
		h = d
		goto b
	}
	K = u - -64
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(d)>>6)&16380-256)))))
	L = int32(uint32(d) >> 3)
	if int32(uint32(bs)>>(uint(L)%32))&1 != 0 {
		h = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if bt != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bu == 1 {
		h = d
		goto b
	}
	O = 1
	P = L&131071 + O
	bv = 0
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(P)>>3)&32764-256)))))
	if int32(uint32(bw)>>(uint(P)%32))&O == bv {
		h = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	h = d
b:
	c = h
c:
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx
	if c == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	if i == 25536320 {
		goto l
	}
	if i == 25540536 {
		goto m
	}
	if i == 25540512 {
		goto n
	}
	if i == 25540560 {
		goto o
	}
	if i == 25540488 {
		goto p
	}
	if i == 25536296 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8428180
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, e, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	m.G0 = e + 32
	m.StepsLeft = b
	return f
e:
	c = g
	goto c
f:
	c = g
	goto c
g:
	c = g
	goto c
h:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	c = d
	goto c
i:
	if g != c {
		g = c
		goto d
	}
	goto j
k:
	Q = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, Q, 1)
	a = m.M
	b = m.StepsLeft
	f = Q
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c+24))))
	if R == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bA = Fn7463(m, l0, l1, R)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		f = 0
		goto a
	}
r:
	j = v >> 12
	S = j - 1601
	T = 400
	U = base.I32_div_s(S, T)
	V = j - 1901
	bB = base.I32_div_s(V, int32(-100))
	W = j - 1969
	X = base.I32_div_s(W, int32(4))
	w = 31
	Y = 100
	bC = base.I32_rem_s(V, Y)
	Z = 2
	aa = 15
	bD = base.I32_rem_s(j, Y)
	if bD != 0 {
		goto s
	}
	ab = aa
t:
	if ab&j != 0 {
		goto u
	}
	ac = 25534708
v:
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>8)&aa<<(uint(Z)%32)+ac-4)))
	a5 = base.I64_extend_i32_s(j*365+v&255+U+bB+X+(S-U*T)>>(uint(w)%32)+int32(uint32(bC)>>(uint(w)%32))+(W-X<<(uint(Z)%32))>>(uint(w)%32)+bE-719051)*86400000 + 43200000
	a6 = 1000
	a7 = base.I64_div_s(a5, a6)
	E = a5 - a7*a6
	ad = base.I32_wrap_i64(E)
	if E < 0 {
		goto w
	}
	o = ad
x:
	bF = base.B2i32(999 < uint32(o))
	if 999 < uint32(o) {
		goto y
	}
	ae = o
z:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_s((E>>63+a7+base.I64_extend_i32_u(bF))*1000 + base.I64_extend_i32_s(ae))
	f = 1
	goto a
s:
	ab = 3
	goto t
u:
	ac = 25534656
	goto v
w:
	o = ad + 1000
	goto x
y:
	ae = o - 1000
	goto z
m:
	b7 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(c+24))))
	m.StepsLeft = b - 1
	bH = Fn7463(m, l0, l1, bG)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto A
	}
	x = base.I32_wrap_i64(b7)
	k = x >> 12
	af = k - 1601
	ag = 400
	ah = base.I32_div_s(af, ag)
	ai = k - 1901
	bI = base.I32_div_s(ai, int32(-100))
	aj = k - 1969
	ak = base.I32_div_s(aj, int32(4))
	y = 31
	al = 100
	bJ = base.I32_rem_s(ai, al)
	bK = base.I32_rem_s(k, al)
	if bK != 0 {
		goto B
	}
	am = 15
C:
	if am&k != 0 {
		goto D
	}
	an = 25534708
E:
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>6)&60+an-4)))
	a8 = base.I64_extend_i32_s(x&255+k*365+ah+bI+ak+(af-ah*ag)>>(uint(y)%32)+int32(uint32(bJ)>>(uint(y)%32))+(aj-ak<<2)>>(uint(y)%32)+bL-719051)*86400000 + 43200000
	a9 = 1000
	ba = base.I64_div_s(a8, a9)
	F = a8 - ba*a9
	ao = base.I32_wrap_i64(F)
	if F < 0 {
		goto F
	}
	p = ao
G:
	bM = base.B2i32(999 < uint32(p))
	if 999 < uint32(p) {
		goto H
	}
	ap = p
I:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_s((F>>63+ba+base.I64_extend_i32_u(bM))*1000 + base.I64_extend_i32_s(ap))
	f = 1
	goto a
A:
	f = 0
	goto a
B:
	am = 3
	goto C
D:
	an = 25534656
	goto E
F:
	p = ao + 1000
	goto G
H:
	ap = p - 1000
	goto I
n:
	b8 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(c+24))))
	m.StepsLeft = b - 1
	bO = Fn7463(m, l0, l1, bN)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto J
	}
	z = base.I32_wrap_i64(b8)
	l = z >> 12
	aq = l - 1601
	ar = 400
	as = base.I32_div_s(aq, ar)
	at = l - 1901
	bP = base.I32_div_s(at, int32(-100))
	au = l - 1969
	av = base.I32_div_s(au, int32(4))
	A = 31
	aw = 100
	bQ = base.I32_rem_s(at, aw)
	bR = base.I32_rem_s(l, aw)
	if bR != 0 {
		goto K
	}
	ax = 15
L:
	if ax&l != 0 {
		goto M
	}
	ay = 25534708
N:
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>6)&60+ay-4)))
	bb = base.I64_extend_i32_s(z&255+l*365+as+bP+av+(aq-as*ar)>>(uint(A)%32)+int32(uint32(bQ)>>(uint(A)%32))+(au-av<<2)>>(uint(A)%32)+bS-719051)*86400000 + 43200000
	bc = 1000
	bd = base.I64_div_s(bb, bc)
	G = bb - bd*bc
	az = base.I32_wrap_i64(G)
	if G < 0 {
		goto O
	}
	q = az
P:
	bT = base.B2i32(999 < uint32(q))
	if 999 < uint32(q) {
		goto Q
	}
	aA = q
R:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_s((G>>63+bd+base.I64_extend_i32_u(bT))*1000 + base.I64_extend_i32_s(aA))
	f = 1
	goto a
J:
	f = 0
	goto a
K:
	ax = 3
	goto L
M:
	ay = 25534656
	goto N
O:
	q = az + 1000
	goto P
Q:
	aA = q - 1000
	goto R
o:
	r = *(*int64)(unsafe.Add(a, uint32(c+16)))
	be = 63
	aB = base.I32_wrap_i64(int64(uint64(r)>>42)&31*3600000 + int64(uint64(r)>>20)&1023 + int64(uint64(r)>>36)&be*60000 + int64(uint64(r)>>30)&be*1000)
	aC = 1000
	aD = base.I32_rem_u_s(aB, aC)
	aE = 999999
	aF = base.I32_wrap_i64(r)
	aG = 1023
	aH = int32(uint32(aF)>>10)&aG*aC + aF&aG
	if uint32(aE) <= uint32(aH) {
		goto S
	}
	aI = aH
T:
	bU = base.I32_div_u_s(aD*1000000+aI, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_u(base.I64_extend_i32_u(aB-aD) + base.I64_extend_i32_u(bU))
	f = 1
	goto a
S:
	aI = aE
	goto T
p:
	B = *(*int32)(unsafe.Add(a, uint32(e+28)))
	C = *(*int32)(unsafe.Add(a, uint32(B+16)))
	s = *(*int64)(unsafe.Add(a, uint32(B+24)))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(B+32))))
	if aJ != 0 {
		goto U
	}
V:
	bf = 63
	n = C >> 12
	aL = n - 1601
	aM = 400
	aN = base.I32_div_s(aL, aM)
	aO = n - 1901
	bW = base.I32_div_s(aO, int32(-100))
	aP = n - 1969
	aQ = base.I32_div_s(aP, int32(4))
	D = 31
	aR = 100
	bX = base.I32_rem_s(aO, aR)
	aS = 2
	aT = 15
	bY = base.I32_rem_s(n, aR)
	if bY != 0 {
		goto W
	}
	aU = aT
X:
	if aU&n != 0 {
		goto Y
	}
	aV = 25534708
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>8)&aT<<(uint(aS)%32)+aV-4)))
	bg = int64(uint64(s)>>42)&31*3600000 + int64(uint64(s)>>20)&1023 + int64(uint64(s)>>36)&bf*60000 + int64(uint64(s)>>30)&bf*1000 + base.I64_extend_i32_s(n*365+C&255+aN+bW+aQ+(aL-aN*aM)>>(uint(D)%32)+int32(uint32(bX)>>(uint(D)%32))+(aP-aQ<<(uint(aS)%32))>>(uint(D)%32)+bZ-719051)*86400000
	bh = 1000
	bi = base.I64_div_s(bg, bh)
	H = bg - bi*bh
	aW = base.I32_wrap_i64(H)
	if H < 0 {
		goto aa
	}
	aX = aW
ab:
	aY = 999999
	aZ = base.I32_wrap_i64(s)
	a0 = 1023
	a1 = int32(uint32(aZ)>>10)&a0*1000 + aZ&a0
	if uint32(aY) <= uint32(a1) {
		goto ac
	}
	a2 = a1
ad:
	t = aX*1000000 + a2
	b0 = base.B2i32(999999999 < uint32(t))
	if 999999999 < uint32(t) {
		goto ae
	}
	a3 = t
af:
	b1 = base.I32_div_s(a3, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_s((H>>63+bi+base.I64_extend_i32_u(b0))*1000 + base.I64_extend_i32_s(b1))
	a4 = 1
ag:
	f = a4
	goto a
U:
	aK = 0
	m.StepsLeft = b - 1
	bV = Fn7463(m, l0, l1, aJ)
	a = m.M
	b = m.StepsLeft
	if bV == aK {
		a4 = aK
		goto ag
	}
	goto V
W:
	aU = 3
	goto X
Y:
	aV = 25534656
	goto Z
aa:
	aX = aW + 1000
	goto ab
ac:
	a2 = aY
	goto ad
ae:
	a3 = t - 1000000000
	goto af
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b3 = base.I32_div_s(b2, int32(1000000))
	b9 = *(*float64)(unsafe.Add(a, uint32(c+16)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i64_s(base.I64_extend_i32_s(b3) + base.I64_trunc_sat_f64_s(b9)*1000)
	f = 1
	goto a
}
func Fn7486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, eS, c, eT, eU, cc, eV, cd, p, ce, z, cf, A, cg, ch, ci int32
	var cj, q, r, ck, B, k, cl, C, cm, cn, eW, g, co, eX, cp, D int32
	var cq, eY, i, l, cr, cs, eZ, e0, ct, e1, e2, e3, cu, e4, e5, e6 int32
	var h, cv, e7, cw, E, cx, e8, j, n, cy, cz, e9, fa, cA, fb, fc int32
	var fd, cB, fe, ff, cC, aX, cD, cE, cF, fg, cG, cH, cI, cJ, aY, cK int32
	var cL, cM, cN, cO, fh, cP, cQ, fi, fj, fk, F, o, cR, cS, aZ, cT int32
	var cU, cV, cW, cX, fl, cY, cZ, fm, c0, fn, a0, a1, d, fo, fp, fq int32
	var c1, fr, G, H, a2, c2, a3, fs, I, a4, J, a5, ft, K, c3, fu int32
	var c4, fv, a6, L, c5, N, O, c6, c7, a7, fw, P, c8, fx, c9, fy int32
	var a8, a9, fz, Q, R, da, db, dc, fA, dd, ba, bb, s, fB, de, bc int32
	var fC, df, dg, dh, bd, t, di, dj, be, dk, dl, dm, dn, do, fD, dp int32
	var dq, fE, dr, fF, bf, bg, fG, fH, fI, ds, fJ, S, T, bh, dt, bi int32
	var fK, U, bj, V, bk, fL, W, du, fM, dv, fN, bl, X, dw, Y, Z int32
	var dx, dy, bm, fO, aa, dz, fP, dA, fQ, bn, bo, fR, ab, ac, dB, dC int32
	var dD, fS, dE, bp, bq, u, fT, dF, br, fU, dG, fV, fW, fX, dH, fY int32
	var ad, ae, bs, dI, bt, fZ, af, bu, ag, bv, f0, ah, dJ, f1, dK, f2 int32
	var bw, ai, dL, aj, ak, dM, dN, bx, f3, al, dO, f4, dP, f5, by, bz int32
	var f6, am, an, dQ, dR, dS, f7, dT, bA, bB, v, f8, dU, bC, f9, dV int32
	var ga, gb, gc, gd, dW, ge, ao, ap, bD, dX, bE, gf, aq, bF, ar, bG int32
	var gg, as, dY, gh, dZ, gi, bH, at, d0, au, av, d1, d2, bI, gj, aw int32
	var d3, gk, d4, gl, bJ, bK, gm, ax, ay, d5, d6, d7, gn, d8, bL, bM int32
	var w, gp, d9, bN, gq, ea, gr, gs, gt, eb, gu, az, aA, bO, ec, bP int32
	var gv, aB, bQ, aC, bR, gw, aD, ed, gx, ee, gy, bS, aE, ef, aF, aG int32
	var eg, eh, bT, gz, aH, ei, gA, ej, gB, bU, bV, gC, aI, aJ, ek, el int32
	var em, gD, en, bW, bX, x, gE, eo, bY, gF, ep, bZ, eq, gG, gH, gI int32
	var er, gJ, aK, aL, b0, es, b1, gK, aM, b2, aN, b3, gL, aO, et, gM int32
	var eu, gN, b4, aP, ev, aQ, aR, ew, ex, b5, gO, aS, ey, gP, ez, gQ int32
	var b6, b7, gR, aT, aU, eA, eB, eC, gS, eD, b8, b9, y, gT, eE, ca int32
	var gU, eF, eG, eH, gV, eI, gW, f, gX, gY, eJ, aV, gZ, g0, eK, g1 int32
	var aW, g2 int32
	var g3, eL, g4, g5, cb, eM, eN, eO, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, hf, hg, hh, eP, hi, hj, hk, hl, eQ, eR, hm, hn, ho, hp, hq int64
	var hr, hs, ht int64
	e = 0
	eS = m.G0
	c = eS - 208
	m.G0 = c
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	g3 = *(*int64)(unsafe.Add(a, uint32(eT-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+204)) = uint32(g3)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l0 + 12
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eU
	cc = c + 204
	m.StepsLeft = b - 1
	eV = Fn7446(m, l0, cc)
	a = m.M
	b = m.StepsLeft
	if eV == e {
		aV = e
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+204))
	eL = *(*int64)(unsafe.Add(a, uint32(cd+32)))
	if eL&-4294967296 == -523986010112 {
		q = e
		r = e
		goto f
	}
	p = base.I32_wrap_i64(eL)
	ce = 1
	z = p & ce
	cf = 3
	A = int32(uint32(p)>>(uint(ce)%32)) & cf
	cg = int32(uint32(p)>>7) & cf
	if cg == 0 {
		q = z
		r = A
		goto f
	}
	ch = 3
	ci = int32(uint32(p)>>(uint(ch)%32)) & ch
	if ci == 0 {
		q = z
		r = A
		goto f
	}
	cj = int32(uint32(p)>>5) & 3
	if cj == 0 {
		q = z
		r = A
		goto f
	}
	aY = z
	cK = ci
	cL = cg
	cM = A
	cN = cj
	cO = cd + 16
I:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | cP
	cQ = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fh
	eM = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cP
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[29])))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fk
	eN = -489626271744
	if eM&-4294967296 == -523986010112 {
		goto J
	}
	eO = eM&4294967295 | eN
K:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eO
	if aY != 0 {
		goto L
	}
	F = 8408719
M:
	if aY != 0 {
		goto N
	}
	o = 4
O:
	if uint32(o) <= 2 {
		goto P
	}
	if uint32(o) < 1073741823 {
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fl + cY
	cZ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, cZ)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fm - cY
	a1 = cZ
Q:
	if a1 == 0 {
		f = e
		goto a
	}
	d = c + 40
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[29])))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+1956))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c1 == fr {
		goto R
	}
	de = c1
S:
	bc = de + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bc
	if bc == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	df = fC + bc<<4
	*(*int32)(unsafe.Add(a, uint32(df-8))) = fq
	*(*int64)(unsafe.Add(a, uint32(df-16))) = base.I64_extend_i32_u(a1) | -489626271744
	dg = 2
	dh = cM << (uint(dg) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[49])))
	t = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[50])))
	if uint32(t) <= uint32(dg) {
		goto T
	}
	if uint32(t) < 1073741823 {
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fD + dp
	dq = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dq)
	a = m.M
	b = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fE - dp
	bg = dq
U:
	if bg == 0 {
		f = e
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[29])))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+1632))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ds == fJ {
		goto V
	}
	dF = ds
W:
	br = dF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = br
	if br == 0 {
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dG = fU + br<<4
	*(*int32)(unsafe.Add(a, uint32(dG-8))) = fI
	*(*int64)(unsafe.Add(a, uint32(dG-16))) = base.I64_extend_i32_u(bg) | -489626271744
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[29])))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+820))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dH == fY {
		goto X
	}
	dU = dH
Y:
	bC = dU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bC
	if bC == 0 {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dV = f9 + bC<<4
	*(*int32)(unsafe.Add(a, uint32(dV-8))) = fX
	*(*int64)(unsafe.Add(a, uint32(dV-16))) = base.I64_extend_i32_u(base.B2i32(cK == 1)) | -515396075520
	ga = *(*int32)(unsafe.Add(a, uint32(c)+204))
	eP = *(*int64)(unsafe.Add(a, uint32(ga+24)))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[29])))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+188))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dW == ge {
		goto Z
	}
	d9 = dW
aa:
	bN = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bN
	if bN == 0 {
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ea = gq + bN<<4
	*(*int32)(unsafe.Add(a, uint32(ea-8))) = gd
	eQ = -489626271744
	if eP&-4294967296 == -523986010112 {
		goto ab
	}
	eR = eP&4294967295 | eQ
ac:
	*(*int64)(unsafe.Add(a, uint32(ea-16))) = eR
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[29])))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+1308))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if eb == gu {
		goto ad
	}
	eo = eb
ae:
	bY = eo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bY
	if bY == 0 {
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ep = gF + bY<<4
	*(*int32)(unsafe.Add(a, uint32(ep-8))) = gt
	*(*int64)(unsafe.Add(a, uint32(ep-16))) = base.I64_extend_i32_u(base.B2i32(cN == 1)) | -515396075520
	switch cL {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		bZ = 8505038
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8584896
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eK = 0
	g1 = m.G0
	aW = g1 - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(aW))) = eK
	m.StepsLeft = b - 1
	g2 = Fn10873(m, 8584077, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = g2
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	m.G0 = c + 208
	m.StepsLeft = b
	return aV
f:
	m.StepsLeft = b - 1
	ck = Fn7445(m, l0, cc)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		aV = e
		goto e
	}
	B = c + 24
	k = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	cl = 7
	C = k & cl
	if C != cl {
		goto ai
	}
	cm = C
aj:
	if uint32(C) < 4 {
		goto ak
	}
	cn = cm
al:
	switch cn - 1 {
	case 0:
		aX = 2
		goto v
	case 1:
		goto am
	case 2:
		goto an
	case 3, 4, 5:
		goto ao
	case 6:
		goto ap
	default:
	}
	if k&1024 != 0 {
		goto aq
	}
	cC = 3
ar:
	aX = cC
v:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aX)
	if k&4096 != 0 {
		goto as
	}
	cD = 2
at:
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(cD)
	if k&256 != 0 {
		goto au
	}
	cE = 2
av:
	if k&512 != 0 {
		goto aw
	}
	cF = 3
ax:
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(cF)
	fg = int32(uint32(base.I32_extend8_s(k<<4))>>7) + 2
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(fg)
	cG = *(*int32)(unsafe.Add(a, uint32(c)+204))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	cb = 255
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*int64)(unsafe.Add(a, uint32(cG+32))) = base.I64_extend_i32_u(q|r<<1) | base.I64_extend_i32_u(cH)&cb<<3 | base.I64_extend_i32_u(cI)&cb<<5 | base.I64_extend_i32_u(cJ)&cb<<7 | -541165879296
	aY = q
	cK = cH
	cL = cJ
	cM = r
	cN = cI
	cO = cG + 16
	goto I
ap:
	e6 = m.G0
	h = e6 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 61
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 21519020
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 21519052
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	e7 = m.G0
	cw = 16
	E = e7 - cw
	m.G0 = E
	cx = h + 20
	g5 = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = g5
	e8 = m.G0
	j = e8 - cw
	m.G0 = j
	n = E + 4
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz&cv != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	fd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+8)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+9)))
	m.StepsLeft = b - 1
	Fn535(m, j, 25335264, fd, fe, ff)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eW = m.G0
	g = eW - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 63
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 21518972
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 21519004
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	eX = m.G0
	cp = 16
	D = eX - cp
	m.G0 = D
	cq = g + 20
	g4 = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = g4
	eY = m.G0
	i = eY - cp
	m.G0 = i
	l = D + 4
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs&co != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+8)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+9)))
	m.StepsLeft = b - 1
	Fn535(m, i, 25335264, e3, e4, e5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aX = 0
	goto v
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cm = 3
	goto aj
ak:
	cn = C
	goto al
az:
	eZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32(cs) >> 1)
	*(*int32)(unsafe.Add(a, uint32(i))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+8)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+9)))
	m.StepsLeft = b - 1
	Fn535(m, i, 25335236, e0, e1, e2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	e9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = int32(uint32(cz) >> 1)
	*(*int32)(unsafe.Add(a, uint32(j))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+8)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+9)))
	m.StepsLeft = b - 1
	Fn535(m, j, 25335236, fa, fb, fc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cC = 1
	goto ar
as:
	cD = 1
	goto at
au:
	cE = 1
	goto av
aw:
	cF = cE
	goto ax
J:
	eO = eN
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	gX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eJ == cQ {
		aV = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
	aV = f
	goto e
L:
	F = 8491066
	goto M
N:
	o = 6
	goto O
n:
	a1 = a0
	goto Q
b:
	m.StepsLeft = b - 1
	fn = Fn5977(m, l0, F, o, 0)
	a = m.M
	b = m.StepsLeft
	a0 = fn
	goto n
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[45])))
	if c0 != 0 {
		a0 = c0
		goto n
	}
	goto b
P:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o == 0 {
		goto aA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[41])))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if o == 1 {
		goto aB
	}
	if base.I32_extend8_s(aZ) < 0 {
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[46]))))
	if cT == 255 {
		goto b
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if cU < 0 {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[46]))))
	if cV == 255 {
		goto b
	}
	cW = cS + cT<<8 + cV<<2
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX == 0 {
		goto b
	}
	a0 = cX
	goto n
aB:
	cW = cS + aZ<<2 + 16384
	goto aC
R:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == c+64 {
		goto aD
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto aE
	}
	if uint32(H) <= 67108863 {
		goto aF
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3&1 != 0 {
		goto aG
	}
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+74)) = uint8(fs)
	s = 0
g:
	if s == 0 {
		f = e
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	de = fB
	goto S
o:
	a4 = I << 4
	m.StepsLeft = b - 1
	J = Fn1061(m, a4)
	a = m.M
	b = m.StepsLeft
	if c+64 == G {
		goto aH
	}
	if J == 0 {
		goto aI
	}
	a8 = G
	a9 = J
aJ:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fz == 0 {
		goto aK
	}
	Q = a9
	R = a8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = g9
	da = 16
	db = R + da
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(db) < uint32(dc+fA<<4) {
		Q = Q + da
		R = db
		goto aL
	}
	dd = dc
aM:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	ba = a9
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	bb = 1
x:
	s = bb
	goto g
aD:
	I = 16
	goto o
aE:
	I = 1
	goto o
aF:
	a2 = 1
	c2 = H << 5
	I = H<<(uint(a2)%32) | base.B2i32(15 < uint32(a2<<(uint(0-base.I32_clz(c2-a2))%32)-c2))
	goto o
aG:
	m.StepsLeft = b - 1
	Fn6732(m, a3&-2)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto g
aH:
	if J == 0 {
		goto aN
	}
	a6 = G
	L = J
aO:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c5 == 0 {
		ba = L
		goto w
	}
	N = L
	O = a6
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = g7
	c6 = 16
	c7 = O + c6
	if uint32(c7) < uint32(a6+c5<<4) {
		N = N + c6
		O = c7
		goto aP
	}
	ba = L
	goto w
aN:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5&1 == 0 {
		goto aQ
	}
	K = 0
	c3 = a5 & -2
	fu = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	m.StepsLeft = b - 1
	c4 = Fn5610(m, fu, K, a4, K, c3)
	a = m.M
	b = m.StepsLeft
	if c4 == K {
		bb = K
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = fv
	L = c4
	goto aO
aQ:
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(a5)+73)) = uint8(ft)
	s = 0
	goto g
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&1 == 0 {
		goto aR
	}
	P = 0
	c8 = a7 & -2
	fx = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	m.StepsLeft = b - 1
	c9 = Fn5610(m, fx, P, a4, P, c8)
	a = m.M
	b = m.StepsLeft
	if c9 == P {
		bb = P
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = fy
	a9 = c9
	goto aJ
aR:
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+73)) = uint8(fw)
	s = 0
	goto g
aK:
	dd = a8
	goto aM
p:
	bg = bf
	goto U
c:
	m.StepsLeft = b - 1
	fF = Fn5977(m, l0, bd, t, 0)
	a = m.M
	b = m.StepsLeft
	bf = fF
	goto p
aS:
	dr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45])))
	if dr != 0 {
		bf = dr
		goto p
	}
	goto c
T:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto aS
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[41])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if t == 1 {
		goto aT
	}
	if base.I32_extend8_s(be) < 0 {
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[46]))))
	if dk == 255 {
		goto c
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(bd)+1)))
	if dl < 0 {
		goto c
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[46]))))
	if dm == 255 {
		goto c
	}
	dn = dj + dk<<8 + dm<<2
aU:
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do == 0 {
		goto c
	}
	bf = do
	goto p
aT:
	dn = dj + be<<2 + 16384
	goto aU
V:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S == c+64 {
		goto aV
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T == 0 {
		goto aW
	}
	if uint32(T) <= 67108863 {
		goto aX
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi&1 != 0 {
		goto aY
	}
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+74)) = uint8(fK)
	u = 0
h:
	if u == 0 {
		f = e
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dF = fT
	goto W
q:
	bj = U << 4
	m.StepsLeft = b - 1
	V = Fn1061(m, bj)
	a = m.M
	b = m.StepsLeft
	if c+64 == S {
		goto aZ
	}
	if V == 0 {
		goto a0
	}
	bn = S
	bo = V
a1:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fR == 0 {
		goto a2
	}
	ab = bo
	ac = bn
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = hd
	dB = 16
	dC = ac + dB
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dC) < uint32(dD+fS<<4) {
		ab = ab + dB
		ac = dC
		goto a3
	}
	dE = dD
a4:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	bp = bo
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
	bq = 1
z:
	u = bq
	goto h
aV:
	U = 16
	goto q
aW:
	U = 1
	goto q
aX:
	bh = 1
	dt = T << 5
	U = T<<(uint(bh)%32) | base.B2i32(15 < uint32(bh<<(uint(0-base.I32_clz(dt-bh))%32)-dt))
	goto q
aY:
	m.StepsLeft = b - 1
	Fn6732(m, bi&-2)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto h
aZ:
	if V == 0 {
		goto a5
	}
	bl = S
	X = V
a6:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw == 0 {
		bp = X
		goto y
	}
	Y = X
	Z = bl
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = hb
	dx = 16
	dy = Z + dx
	if uint32(dy) < uint32(bl+dw<<4) {
		Y = Y + dx
		Z = dy
		goto a7
	}
	bp = X
	goto y
a5:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk&1 == 0 {
		goto a8
	}
	W = 0
	du = bk & -2
	fM = *(*int32)(unsafe.Add(a, uint32(du)+112))
	m.StepsLeft = b - 1
	dv = Fn5610(m, fM, W, bj, W, du)
	a = m.M
	b = m.StepsLeft
	if dv == W {
		bq = W
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = fN
	X = dv
	goto a6
a8:
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+73)) = uint8(fL)
	u = 0
	goto h
a0:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&1 == 0 {
		goto a9
	}
	aa = 0
	dz = bm & -2
	fP = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	m.StepsLeft = b - 1
	dA = Fn5610(m, fP, aa, bj, aa, dz)
	a = m.M
	b = m.StepsLeft
	if dA == aa {
		bq = aa
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = fQ
	bo = dA
	goto a1
a9:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+73)) = uint8(fO)
	u = 0
	goto h
a2:
	dE = bn
	goto a4
X:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == c+64 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		goto bb
	}
	if uint32(ae) <= 67108863 {
		goto bc
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&1 != 0 {
		goto bd
	}
	fZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+74)) = uint8(fZ)
	v = 0
i:
	if v == 0 {
		f = e
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dU = f8
	goto Y
r:
	bu = af << 4
	m.StepsLeft = b - 1
	ag = Fn1061(m, bu)
	a = m.M
	b = m.StepsLeft
	if c+64 == ad {
		goto be
	}
	if ag == 0 {
		goto bf
	}
	by = ad
	bz = ag
bg:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f6 == 0 {
		goto bh
	}
	am = bz
	an = by
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(am))) = hh
	dQ = 16
	dR = an + dQ
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dR) < uint32(dS+f7<<4) {
		am = am + dQ
		an = dR
		goto bi
	}
	dT = dS
bj:
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
	bA = bz
A:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bA
	bB = 1
B:
	v = bB
	goto i
ba:
	af = 16
	goto r
bb:
	af = 1
	goto r
bc:
	bs = 1
	dI = ae << 5
	af = ae<<(uint(bs)%32) | base.B2i32(15 < uint32(bs<<(uint(0-base.I32_clz(dI-bs))%32)-dI))
	goto r
bd:
	m.StepsLeft = b - 1
	Fn6732(m, bt&-2)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto i
be:
	if ag == 0 {
		goto bk
	}
	bw = ad
	ai = ag
bl:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dL == 0 {
		bA = ai
		goto A
	}
	aj = ai
	ak = bw
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = hf
	dM = 16
	dN = ak + dM
	if uint32(dN) < uint32(bw+dL<<4) {
		aj = aj + dM
		ak = dN
		goto bm
	}
	bA = ai
	goto A
bk:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv&1 == 0 {
		goto bn
	}
	ah = 0
	dJ = bv & -2
	f1 = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	m.StepsLeft = b - 1
	dK = Fn5610(m, f1, ah, bu, ah, dJ)
	a = m.M
	b = m.StepsLeft
	if dK == ah {
		bB = ah
		goto B
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = f2
	ai = dK
	goto bl
bn:
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+73)) = uint8(f0)
	v = 0
	goto i
bf:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&1 == 0 {
		goto bo
	}
	al = 0
	dO = bx & -2
	f4 = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	m.StepsLeft = b - 1
	dP = Fn5610(m, f4, al, bu, al, dO)
	a = m.M
	b = m.StepsLeft
	if dP == al {
		bB = al
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = f5
	bz = dP
	goto bg
bo:
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+73)) = uint8(f3)
	v = 0
	goto i
bh:
	dT = by
	goto bj
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == c+64 {
		goto bp
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap == 0 {
		goto bq
	}
	if uint32(ap) <= 67108863 {
		goto br
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&1 != 0 {
		goto bs
	}
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+74)) = uint8(gf)
	w = 0
j:
	if w == 0 {
		f = e
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d9 = gp
	goto aa
s:
	bF = aq << 4
	m.StepsLeft = b - 1
	ar = Fn1061(m, bF)
	a = m.M
	b = m.StepsLeft
	if c+64 == ao {
		goto bt
	}
	if ar == 0 {
		goto bu
	}
	bJ = ao
	bK = ar
bv:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gm == 0 {
		goto bw
	}
	ax = bK
	ay = bJ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = hl
	d5 = 16
	d6 = ay + d5
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(d6) < uint32(d7+gn<<4) {
		ax = ax + d5
		ay = d6
		goto bx
	}
	d8 = d7
by:
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	bL = bK
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bL
	bM = 1
D:
	w = bM
	goto j
bp:
	aq = 16
	goto s
bq:
	aq = 1
	goto s
br:
	bD = 1
	dX = ap << 5
	aq = ap<<(uint(bD)%32) | base.B2i32(15 < uint32(bD<<(uint(0-base.I32_clz(dX-bD))%32)-dX))
	goto s
bs:
	m.StepsLeft = b - 1
	Fn6732(m, bE&-2)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto j
bt:
	if ar == 0 {
		goto bz
	}
	bH = ao
	at = ar
bA:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 == 0 {
		bL = at
		goto C
	}
	au = at
	av = bH
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = hj
	d1 = 16
	d2 = av + d1
	if uint32(d2) < uint32(bH+d0<<4) {
		au = au + d1
		av = d2
		goto bB
	}
	bL = at
	goto C
bz:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&1 == 0 {
		goto bC
	}
	as = 0
	dY = bG & -2
	gh = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	m.StepsLeft = b - 1
	dZ = Fn5610(m, gh, as, bF, as, dY)
	a = m.M
	b = m.StepsLeft
	if dZ == as {
		bM = as
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = gi
	at = dZ
	goto bA
bC:
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+73)) = uint8(gg)
	w = 0
	goto j
bu:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI&1 == 0 {
		goto bD
	}
	aw = 0
	d3 = bI & -2
	gk = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	m.StepsLeft = b - 1
	d4 = Fn5610(m, gk, aw, bF, aw, d3)
	a = m.M
	b = m.StepsLeft
	if d4 == aw {
		bM = aw
		goto D
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = gl
	bK = d4
	goto bv
bD:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+73)) = uint8(gj)
	w = 0
	goto j
bw:
	d8 = bJ
	goto by
ab:
	eR = eQ
	goto ac
ad:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az == c+64 {
		goto bE
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aA == 0 {
		goto bF
	}
	if uint32(aA) <= 67108863 {
		goto bG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&1 != 0 {
		goto bH
	}
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+74)) = uint8(gv)
	x = 0
k:
	if x == 0 {
		f = e
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eo = gE
	goto ae
t:
	bQ = aB << 4
	m.StepsLeft = b - 1
	aC = Fn1061(m, bQ)
	a = m.M
	b = m.StepsLeft
	if c+64 == az {
		goto bI
	}
	if aC == 0 {
		goto bJ
	}
	bU = az
	bV = aC
bK:
	gC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gC == 0 {
		goto bL
	}
	aI = bV
	aJ = bU
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = hp
	ek = 16
	el = aJ + ek
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(el) < uint32(em+gD<<4) {
		aI = aI + ek
		aJ = el
		goto bM
	}
	en = em
bN:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	bW = bV
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bW
	bX = 1
F:
	x = bX
	goto k
bE:
	aB = 16
	goto t
bF:
	aB = 1
	goto t
bG:
	bO = 1
	ec = aA << 5
	aB = aA<<(uint(bO)%32) | base.B2i32(15 < uint32(bO<<(uint(0-base.I32_clz(ec-bO))%32)-ec))
	goto t
bH:
	m.StepsLeft = b - 1
	Fn6732(m, bP&-2)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto k
bI:
	if aC == 0 {
		goto bO
	}
	bS = az
	aE = aC
bP:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ef == 0 {
		bW = aE
		goto E
	}
	aF = aE
	aG = bS
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = hn
	eg = 16
	eh = aG + eg
	if uint32(eh) < uint32(bS+ef<<4) {
		aF = aF + eg
		aG = eh
		goto bQ
	}
	bW = aE
	goto E
bO:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR&1 == 0 {
		goto bR
	}
	aD = 0
	ed = bR & -2
	gx = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	m.StepsLeft = b - 1
	ee = Fn5610(m, gx, aD, bQ, aD, ed)
	a = m.M
	b = m.StepsLeft
	if ee == aD {
		bX = aD
		goto F
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = gy
	aE = ee
	goto bP
bR:
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+73)) = uint8(gw)
	x = 0
	goto k
bJ:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT&1 == 0 {
		goto bS
	}
	aH = 0
	ei = bT & -2
	gA = *(*int32)(unsafe.Add(a, uint32(ei)+112))
	m.StepsLeft = b - 1
	ej = Fn5610(m, gA, aH, bQ, aH, ei)
	a = m.M
	b = m.StepsLeft
	if ej == aH {
		bX = aH
		goto F
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = gB
	bV = ej
	goto bK
bS:
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+73)) = uint8(gz)
	x = 0
	goto k
bL:
	en = bU
	goto bN
m:
	m.StepsLeft = b - 1
	eq = Fn5977(m, l0, bZ, 5, 0)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		f = e
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[29])))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+164))
	er = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if er == gJ {
		goto bT
	}
	eE = er
bU:
	ca = eE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	if ca == 0 {
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eF = gU + ca<<4
	eG = 8
	*(*int32)(unsafe.Add(a, uint32(eF-eG))) = gI
	*(*int64)(unsafe.Add(a, uint32(eF-16))) = base.I64_extend_i32_u(eq) | -489626271744
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eH
	gV = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(gV)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	eI = Fn5438(m, l0, d, c+eG)
	a = m.M
	b = m.StepsLeft
	if eI == eH {
		f = e
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(gW-16))) = base.I64_extend_i32_u(eI) | -498216206336
	f = 1
	goto a
ah:
	bZ = 8456999
	goto m
af:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598663
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bZ = 8460304
	goto m
bT:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK == c+64 {
		goto bV
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL == 0 {
		goto bW
	}
	if uint32(aL) <= 67108863 {
		goto bX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&1 != 0 {
		goto bY
	}
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+74)) = uint8(gK)
	y = 0
l:
	if y == 0 {
		f = e
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eE = gT
	goto bU
u:
	b2 = aM << 4
	m.StepsLeft = b - 1
	aN = Fn1061(m, b2)
	a = m.M
	b = m.StepsLeft
	if c+64 == aK {
		goto bZ
	}
	if aN == 0 {
		goto b0
	}
	b6 = aK
	b7 = aN
b1:
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gR == 0 {
		goto b2
	}
	aT = b7
	aU = b6
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = ht
	eA = 16
	eB = aU + eA
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eB) < uint32(eC+gS<<4) {
		aT = aT + eA
		aU = eB
		goto b3
	}
	eD = eC
b4:
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	b8 = b7
G:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b8
	b9 = 1
H:
	y = b9
	goto l
bV:
	aM = 16
	goto u
bW:
	aM = 1
	goto u
bX:
	b0 = 1
	es = aL << 5
	aM = aL<<(uint(b0)%32) | base.B2i32(15 < uint32(b0<<(uint(0-base.I32_clz(es-b0))%32)-es))
	goto u
bY:
	m.StepsLeft = b - 1
	Fn6732(m, b1&-2)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto l
bZ:
	if aN == 0 {
		goto b5
	}
	b4 = aK
	aP = aN
b6:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ev == 0 {
		b8 = aP
		goto G
	}
	aQ = aP
	aR = b4
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hr
	ew = 16
	ex = aR + ew
	if uint32(ex) < uint32(b4+ev<<4) {
		aQ = aQ + ew
		aR = ex
		goto b7
	}
	b8 = aP
	goto G
b5:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3&1 == 0 {
		goto b8
	}
	aO = 0
	et = b3 & -2
	gM = *(*int32)(unsafe.Add(a, uint32(et)+112))
	m.StepsLeft = b - 1
	eu = Fn5610(m, gM, aO, b2, aO, et)
	a = m.M
	b = m.StepsLeft
	if eu == aO {
		b9 = aO
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = gN
	aP = eu
	goto b6
b8:
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+73)) = uint8(gL)
	y = 0
	goto l
b0:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&1 == 0 {
		goto b9
	}
	aS = 0
	ey = b5 & -2
	gP = *(*int32)(unsafe.Add(a, uint32(ey)+112))
	m.StepsLeft = b - 1
	ez = Fn5610(m, gP, aS, b2, aS, ey)
	a = m.M
	b = m.StepsLeft
	if ez == aS {
		b9 = aS
		goto H
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = gQ
	b7 = ez
	goto b1
b9:
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(b5)+73)) = uint8(gO)
	y = 0
	goto l
b2:
	eD = b6
	goto b4
}
func Fn7566(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, e, aK, cq, aL, ac, u, g, aM, aN, aO, q, n, cr, h, cs int32
	var ad, aP, aQ, aR, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var c, ae, aS, z, r, o, cF, i, cG, af, aT, aU, aV, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, d, ag, aW, aX, A, cT, aY int32
	var ah, aZ, B, a0, a1, cU, cV, a2, s, p, cW, j, cX, ai, a3, a4 int32
	var a5, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, f, aj, a6 int32
	var a7, C, da, a8, ak, a9, D, ba, bb, db, dc, bc, E, dd, bd, al int32
	var be, F, bf, bg, de, df, bh, am, bi, an, bj, dg, dh, di, dj, dk int32
	var dl, bk, G, dm, bl, ao, bm, H, bn, bo, dn, do, bp, I, dp, bq int32
	var ap, br, J, bs, bt, dq, dr, bu, K, ds, bv, aq, bw, L, bx, by int32
	var dt, du, bz, N, dv, bA, ar, bB, O, bC, bD, dw, dx, bE, P, dy int32
	var bF, as, bG, Q, bH, bI, dz, dA, bJ, R, dB, bK, at, bL, S, bM int32
	var bN, dC, dD, bO, T, dE, bP, au, bQ, U, bR, bS, dF, dG, bT, V int32
	var av, v, aw, w, bU, ax, bV, bW, ay, az, bX, dH, bY, bZ, b0, b1 int32
	var b2, b3, k, l, dI, b4, dJ, b5, dK, b6, dL, b7, dM, dN, dO, dP int32
	var b8, dQ, dR, t, dS, aA, b9, ca, cb, dT, W, x, aB, X, cc, dU int32
	var aC, cd, aD, aE, aF, Y, ce, aG, aH, aI, dV, cf, cg, y, Z, ch int32
	var ci, cj, aa, dW, ck, aJ, cl, ab, cm, cn, dX, dY int32
	var dZ, co, d0 int64
	cp = m.G0
	e = cp - 80
	m.G0 = e
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 8469585
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int64)(unsafe.Add(a, uint32(l2))) = l1
	aL = base.I32_wrap_i64(l1)
	ac = base.I32_wrap_i64(int64(uint64(l1) >> 32))
A:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = u
	m.StepsLeft = b - 1
	g = Fn8848(m, u, u, ac, u, e+68)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if u < aM {
		goto B
	}
	aO = 8433524
	q = 0
	n = e + 68
	cr = m.G0
	h = cr - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	if n == q {
		c = q
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < cs {
		c = q
		goto b
	}
	if g == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if base.B2i32(ad&-268435456 != 536870912)&base.B2i32(ad&-536870912 != 1073741824) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 17
	c = q
b:
	m.G0 = h + 16
	ae = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ae == 2 {
		goto c
	}
	if 0 < ae {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = 0
	o = e + 68
	cF = m.G0
	i = cF - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	if o == r {
		d = r
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < cG {
		d = r
		goto d
	}
	if c == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(af&-268435456 != 536870912)&base.B2i32(af&-536870912 != 1073741824) == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 17
	d = r
d:
	m.G0 = i + 16
	ag = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ag != 2 {
		goto H
	}
	if c != 0 {
		goto h
	}
c:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bT
	m.StepsLeft = b - 1
	V = Fn8857(m, g, 8412177, e+72, e+76)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if av != 2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
J:
	if g == 0 {
		ci = 4
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.StepsLeft = b - 1
	dS = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	aA = dS + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = 0
	if aA == b9 {
		W = b9
		goto L
	}
	ca = aA - 1
	cb = ca + t
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if dT != 95 {
		aA = ca
		goto K
	}
	W = cb
L:
	if W != 0 {
		goto M
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(aC == 0)|base.B2i32(aC != cd) != 0 {
		aG = aC
		aH = cd
		goto t
	}
	aD = t + 1
	aE = 8409832
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if Y == 0 {
		aG = Y
		aH = aF
		goto t
	}
	ce = 1
	if Y == aF {
		aD = aD + ce
		aE = aE + ce
		goto N
	}
	aG = Y
	aH = aF
t:
	if aG-aH != 0 {
		goto O
	}
	cf = 0
	m.StepsLeft = b - 1
	cg = Fn909(m, 1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(cf)
	y = cg
	Z = cf
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(e))) = co
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = co
	m.StepsLeft = b - 1
	Fn7566(m, l0, l1, e+8, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
a:
	if g == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cj != 0 {
		goto P
	}
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = 0
	if base.B2i32(aJ == cl)|base.B2i32(aJ == 25542640) == cl {
		goto R
	}
S:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cm = 0
	if base.B2i32(ab == 25542640)|base.B2i32(ab == cm)|base.B2i32(ab == g+20) == cm {
		goto T
	}
U:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = cn
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cn
	dX = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(dX != 19700503) != 0 {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if dY != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = e + 80
	m.StepsLeft = b
	return
z:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = aK
	ac = cq
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if aM == 7 {
		goto V
	}
	aN = 4
W:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aN)
	goto g
V:
	aN = 2
	goto W
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	c = q
	goto b
D:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = h + 8
	m.StepsLeft = b - 1
	aR = Fn8891(m, aP+20, ad, h+4, aQ)
	a = m.M
	b = m.StepsLeft
	if aR == -1 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	cE = Fn8846(m, aP, aR, cB, -1, cC, cD, 0, q, n)
	a = m.M
	b = m.StepsLeft
	c = cE
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	c = q
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if ct == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cu = Fn8856(m, g, aQ, h+12, n)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < cv {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cz = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	cA = Fn8846(m, cu, cw, cx, -1, cy, cz, 0, q, n)
	a = m.M
	b = m.StepsLeft
	c = cA
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if ae == 7 {
		goto Y
	}
	aS = 4
Z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aS)
	goto a
Y:
	aS = 2
	goto Z
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	d = r
	goto d
G:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = i + 8
	m.StepsLeft = b - 1
	aV = Fn8891(m, aT+20, af, i+4, aU)
	a = m.M
	b = m.StepsLeft
	if aV == -1 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	cS = Fn8846(m, aT, aV, cP, -1, cQ, cR, 0, r, o)
	a = m.M
	b = m.StepsLeft
	d = cS
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	d = r
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if cH == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	cI = Fn8856(m, c, aU, i+12, o)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < cJ {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	cO = Fn8846(m, cI, cK, cL, -1, cM, cN, 0, r, o)
	a = m.M
	b = m.StepsLeft
	d = cO
	goto d
h:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bO != 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = 0
	if base.B2i32(au == bQ)|base.B2i32(au == 25542640) == bQ {
		goto ad
	}
ae:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = 0
	if base.B2i32(U == 25542640)|base.B2i32(U == bR)|base.B2i32(U == c+20) == bR {
		goto af
	}
ag:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bS
	dF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(dF != 19700503) != 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dG != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
ah:
	if f != 0 {
		goto ai
	}
aj:
	if d != 0 {
		goto ak
	}
al:
	if c == 0 {
		goto c
	}
	goto h
am:
	if d != 0 {
		goto an
	}
ao:
	if c != 0 {
		goto h
	}
	goto c
H:
	if 0 < ag {
		goto ap
	}
	a2 = 8441539
	s = 0
	p = e + 68
	cW = m.G0
	j = cW - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	if p == s {
		f = s
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < cX {
		f = s
		goto e
	}
	if d == 0 {
		goto aq
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(ai&-268435456 != 536870912)&base.B2i32(ai&-536870912 != 1073741824) == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 17
	f = s
e:
	m.G0 = j + 16
	aj = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aj == 2 {
		goto am
	}
	if 0 < aj {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
	m.StepsLeft = b - 1
	bh = Fn8857(m, f, 8455522, e+76, e+68)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if am == 2 {
		goto ah
	}
	if 0 < am {
		goto at
	}
	if bh != 0 {
		goto au
	}
	an = 2
av:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if base.B2i32(bj != 1)|base.B2i32(aL != 4) != 0 {
		goto f
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if dg != 58 {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dh != 1953460082 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)))
	if di == 4 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 8469585
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 4
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dZ
	m.StepsLeft = b - 1
	Fn7566(m, l0, l1, e+24, e+16)
	a = m.M
	b = m.StepsLeft
w:
	if f != 0 {
		goto ay
	}
az:
	if d != 0 {
		goto aA
	}
aB:
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bu != 0 {
		goto aC
	}
aD:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = 0
	if base.B2i32(aq == bw)|base.B2i32(aq == 25542640) == bw {
		goto aE
	}
aF:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = 0
	if base.B2i32(L == 25542640)|base.B2i32(L == bx)|base.B2i32(L == c+20) == bx {
		goto aG
	}
aH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	dt = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(dt != 19700503) != 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if du != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
j:
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if ag == 7 {
		goto aI
	}
	aW = 4
aJ:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aW)
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aX != 0 {
		goto aK
	}
aL:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = 0
	if base.B2i32(ah == aZ)|base.B2i32(ah == 25542640) == aZ {
		goto aM
	}
aN:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = 0
	if base.B2i32(B == 25542640)|base.B2i32(B == a0)|base.B2i32(B == c+20) == a0 {
		goto aO
	}
aP:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	cU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(cU != 19700503) != 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cV != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
k:
	goto a
aI:
	aW = 2
	goto aJ
aK:
	A = aX
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)+64))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = cT - 1
	aY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aY != 0 {
		A = aY
		goto aQ
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto aP
aq:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	f = s
	goto e
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = j + 8
	m.StepsLeft = b - 1
	a5 = Fn8891(m, a3+20, ai, j+4, a4)
	a = m.M
	b = m.StepsLeft
	if a5 == -1 {
		goto aR
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	c9 = Fn8846(m, a3, a5, c6, -1, c7, c8, 0, s, p)
	a = m.M
	b = m.StepsLeft
	f = c9
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	f = s
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if cY == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	cZ = Fn8856(m, d, a4, j+12, p)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	c5 = Fn8846(m, cZ, c1, c2, -1, c3, c4, 0, s, p)
	a = m.M
	b = m.StepsLeft
	f = c5
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if aj == 7 {
		goto aS
	}
	a6 = 4
aT:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a6)
	if d != 0 {
		goto aU
	}
aV:
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bc != 0 {
		goto aW
	}
aX:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = 0
	if base.B2i32(al == be)|base.B2i32(al == 25542640) == be {
		goto aY
	}
aZ:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = 0
	if base.B2i32(F == 25542640)|base.B2i32(F == bf)|base.B2i32(F == c+20) == bf {
		goto a0
	}
a1:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	de = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(de != 19700503) != 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if df != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
l:
	goto a
aS:
	a6 = 2
	goto aT
aU:
	if d == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7 != 0 {
		goto a2
	}
a3:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = 0
	if base.B2i32(ak == a9)|base.B2i32(ak == 25542640) == a9 {
		goto a4
	}
a5:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = 0
	if base.B2i32(D == 25542640)|base.B2i32(D == ba)|base.B2i32(D == d+20) == ba {
		goto a6
	}
a7:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb
	db = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(db != 19700503) != 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dc != 19641227 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
m:
	goto aV
a2:
	C = a7
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(C)+64))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = da - 1
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if a8 != 0 {
		C = a8
		goto a8
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto a7
aW:
	E = bc
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)+64))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = dd - 1
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bd != 0 {
		E = bd
		goto a9
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto a1
at:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if am == 7 {
		goto ba
	}
	bi = 4
bb:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bi)
	goto w
ba:
	bi = 2
	goto bb
au:
	an = bh
	goto av
f:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = bj
	goto w
aw:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if dj == 1853120876 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(z)))
	if dk == 1650553441 {
		goto f
	}
	goto ax
ay:
	if f == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bk != 0 {
		goto bc
	}
bd:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = 0
	if base.B2i32(ao == bm)|base.B2i32(ao == 25542640) == bm {
		goto be
	}
bf:
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = 0
	if base.B2i32(H == 25542640)|base.B2i32(H == bn)|base.B2i32(H == f+20) == bn {
		goto bg
	}
bh:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bo
	dn = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(dn != 19700503) != 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if do != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
n:
	goto az
bc:
	G = bk
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)+64))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = dm - 1
	bl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bl != 0 {
		G = bl
		goto bi
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto bh
aA:
	if d == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bp != 0 {
		goto bj
	}
bk:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = 0
	if base.B2i32(ap == br)|base.B2i32(ap == 25542640) == br {
		goto bl
	}
bm:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = 0
	if base.B2i32(J == 25542640)|base.B2i32(J == bs)|base.B2i32(J == d+20) == bs {
		goto bn
	}
bo:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bt
	dq = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dq != 19700503) != 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dr != 19641227 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
o:
	goto aB
bj:
	I = bp
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)+64))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = dp - 1
	bq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bq != 0 {
		I = bq
		goto bp
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto bo
aC:
	K = bu
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)+64))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = ds - 1
	bv = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bv != 0 {
		K = bv
		goto bq
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto aH
an:
	if d == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bz != 0 {
		goto br
	}
bs:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = 0
	if base.B2i32(ar == bB)|base.B2i32(ar == 25542640) == bB {
		goto bt
	}
bu:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = 0
	if base.B2i32(O == 25542640)|base.B2i32(O == bC)|base.B2i32(O == d+20) == bC {
		goto bv
	}
bw:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
	dw = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dw != 19700503) != 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dx != 19641227 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
p:
	goto ao
br:
	N = bz
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)+64))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = dv - 1
	bA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bA != 0 {
		N = bA
		goto bx
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto bw
ai:
	if f == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bE != 0 {
		goto by
	}
bz:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = 0
	if base.B2i32(as == bG)|base.B2i32(as == 25542640) == bG {
		goto bA
	}
bB:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = 0
	if base.B2i32(Q == 25542640)|base.B2i32(Q == bH)|base.B2i32(Q == f+20) == bH {
		goto bC
	}
bD:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI
	dz = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(dz != 19700503) != 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if dA != 19641227 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
q:
	goto aj
by:
	P = bE
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P)+64))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = dy - 1
	bF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bF != 0 {
		P = bF
		goto bE
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto bD
ak:
	if d == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bJ != 0 {
		goto bF
	}
bG:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = 0
	if base.B2i32(at == bL)|base.B2i32(at == 25542640) == bL {
		goto bH
	}
bI:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = 0
	if base.B2i32(S == 25542640)|base.B2i32(S == bM)|base.B2i32(S == d+20) == bM {
		goto bJ
	}
bK:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bN
	dC = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dC != 19700503) != 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dD != 19641227 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
r:
	goto al
bF:
	R = bJ
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = dB - 1
	bK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bK != 0 {
		R = bK
		goto bL
	}
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto bK
ab:
	T = bO
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(T)+64))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = dE - 1
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bP != 0 {
		T = bP
		goto bM
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto ag
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bN:
	if av == 7 {
		goto bO
	}
	ch = 4
bP:
	ci = ch
	goto s
I:
	if 0 < av {
		goto bN
	}
	if V == 0 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aw = v + 1
	m.StepsLeft = b - 1
	w = Fn909(m, aw)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto bQ
	}
bR:
	if v == 0 {
		goto y
	}
	bU = v << 1
	ax = bU - 2
	bV = 14
	if ax&bV != bV {
		goto bS
	}
	b2 = w
	b3 = V
bT:
	if uint32(ax) < 14 {
		goto y
	}
	k = b2
	l = b3
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(dI)
	b4 = 2
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+b4))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(dJ)
	b5 = 4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l+b5))))
	*(*uint8)(unsafe.Add(a, uint32(k+b4))) = uint8(dK)
	b6 = 6
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l+b6))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(dL)
	b7 = 8
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l+b7))))
	*(*uint8)(unsafe.Add(a, uint32(k+b5))) = uint8(dM)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(dN)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	*(*uint8)(unsafe.Add(a, uint32(k+b6))) = uint8(dO)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l+14))))
	*(*uint8)(unsafe.Add(a, uint32(k+7))) = uint8(dP)
	b8 = l + 16
	if b8 != V+bU {
		k = k + b7
		l = b8
		goto bU
	}
y:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(dQ)
	y = w
	Z = v
	goto i
bQ:
	base.MemoryFill(m, w, int32(0), aw)
	goto bR
bS:
	bW = 1
	ay = w
	az = V
	bX = 0 - (int32(uint32(ax)>>(uint(bW)%32))+bW)&7
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dH)
	bY = 1
	bZ = ay + bY
	b0 = az + 2
	b1 = bX + bY
	if b1 != 0 {
		ay = bZ
		az = b0
		bX = b1
		goto bV
	}
	b2 = bZ
	b3 = b0
	goto bT
M:
	x = W - t
	aB = x + 1
	m.StepsLeft = b - 1
	X = Fn909(m, aB)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto bW
	}
bX:
	cc = 0
	if base.B2i32(x == cc)|base.B2i32(t == W) == cc {
		goto bY
	}
bZ:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(X+x))) = uint8(dU)
	y = X
	Z = x
	goto i
bW:
	base.MemoryFill(m, X, int32(0), aB)
	goto bX
bY:
	base.MemoryCopy(m, X, t, x)
	goto bZ
O:
	m.StepsLeft = b - 1
	aI = Fn909(m, 5)
	a = m.M
	b = m.StepsLeft
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+4)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1953460082
	y = aI
	Z = 4
	goto i
bO:
	ch = 2
	goto bP
P:
	aa = cj
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = dW - 1
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ck != 0 {
		aa = ck
		goto b0
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto U
}
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, eN, c, T, d, eO, bP, J, x, bQ, bR, bS, at, U, eP, eQ int32
	var eR, eS, au, av, bT, bU, bV, aw, bW, eT, bX, bY, bZ, b0, n, b1 int32
	var b2, y, b3, b4, eU, b5, eV, eW, eX, ax, ay, b6, b7, az, b8, b9 int32
	var eY, ca, cb, cc, V, cd, aA, eZ, ce, cf, W, cg, aB, ch, ci, cj int32
	var ck, aC, cl, X, cm, e0, e1, e2, e3, aD, aE, cn, co, cp, aF, cq int32
	var e4, cr, cs, ct, aG, aH, aI, cu, cv, aJ, cw, e5, cx, cy, aK, aL int32
	var cz, aM, cA, cB, z, cC, cD, e6, e7, cE, e8, e9, aN, aO, cF, cG int32
	var cH, aP, cI, cJ, fa, cK, cL, aQ, cM, cN, aR, fb, e, aS, fc, fd int32
	var cO, aT, A, fe, ff, fg, cP, cQ, fh, fi, fj, fk, Y, k, aU, cR int32
	var fl, cS, fm, aV, Z, aW, K, aX, aY, fn, cT, aa, o, aZ, cU, fo int32
	var cV, fp, fq, cW, a0, cX, fr, a1, l, cY, B, a2, a3, cZ, c0, c1 int32
	var c2, c3, c4, c5, p, c6, c7, L, a4, a5, c8, c9, da, db, a6, dc int32
	var dd, fs, de, ft, fu, df, fv, fw, a7, dg, q, dh, g, a8, fx, di int32
	var dj, fy, dk, fz, fA, fB, fC, fD, fE, fF, ab, a9, dl, N, dm, ba int32
	var bb, dn, bc, do, bd, dp, dq, dr, ds, dt, C, D, be, du, dv, bf int32
	var dw, dx, bg, dy, dz, bh, dA, dB, dC, bi, bj, dD, fG, bk, h, f int32
	var fH, ac, fI, fJ, fK, fL, fM, fN, fO, dE, fP, fQ, fR, bl, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, ad, dF, ae, bm, af, dG, f0, bn, dH, bo int32
	var dI, dJ, bp, dK, E, ag, dL, dM, ah, f1, f2, dN, f3, f4, dO, dP int32
	var f5, f6, dQ, bq, f7, ai, dR, aj, br, ak, dS, f8, bs, dT, bt, dU int32
	var dV, bu, dW, F, al, dX, dY, am, f9, ga, dZ, gb, gc, d0, d1, gd int32
	var ge, d2, bv, i, d3, d4, d5, j, bw, bx, r, gf, d6, d7, gg, gh int32
	var gi, gj, by, gk, d8, O, bz, gl, d9, s, ea, bA, gm, t, an, gn int32
	var bB, gp, gq, ao, eb, ec, gr, bC, ed, gs, ap, ee, gt, ef, gu, G int32
	var bD, P, eg, eh, bE, ei, ej, ek, el, em, gv, en, eo, gw, ep, gx int32
	var bF, bG, eq, Q, er, es, bH, et, eu, ev, ew, ex, gy, ey, ez, gz int32
	var eA, gA, bI, eB, bJ, gB, gC, gD, gE, bK, gF, eC, R, S, gG, eD int32
	var u, eE, bL, gH, v, aq, gI, bM, gJ, gK, ar, eF, eG, gL, bN, eH int32
	var gM, as, eI, gN, eJ, gO, H, bO, w int32
	var gP, eK, gQ, gR, gS, gT, gU, gV, gW, gX, eL, eM int64
	I = 0
	eN = m.G0
	c = eN - 128
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if d == I {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if bP&64 != 0 {
		goto N
	}
	J = eO
O:
	if bP&1024 != 0 {
		goto P
	}
	if J != 0 {
		goto Q
	}
	n = 2
R:
	if 15 < uint32(d) {
		goto S
	}
	b1 = d & 3
	b2 = 0
	if 4 <= uint32(d) {
		goto T
	}
	b6 = b2
	b7 = I
U:
	az = n + b6<<1
	b8 = b7
	b9 = b1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	ca = eY | b8
	cb = b9 - 1
	if cb != 0 {
		az = az + 2
		b8 = ca
		b9 = cb
		goto V
	}
	cc = ca
W:
	if uint32(cc&65535) < 128 {
		goto g
	}
f:
	if 7 <= uint32(l1) {
		goto k
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l2)))
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[29])))
	gE = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[52])))
	bK = *(*int32)(unsafe.Add(a, uint32(gD+gE)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gF&16 != 0 {
		R = bK
		goto u
	}
	m.StepsLeft = b - 1
	eC = Fn5955(m, bK, l0)
	a = m.M
	b = m.StepsLeft
	if eC != 0 {
		R = eC
		goto u
	}
	w = 0
e:
	m.G0 = c + 128
	m.StepsLeft = b
	return w
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583322
	base.Wasm_trap_unreachable()
	for {
	}
N:
	J = T + 8
	goto O
g:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(aR)
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fb
	e = c + 76
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if fc&4 != 0 {
		goto X
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if fd == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aI = 0
	cu = d << 1
	cv = cu & 2147483616
	if cv == aI {
		goto v
	}
	aJ = n
	cw = cv
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e5 = Fn326(m, aJ)
	a = m.M
	b = m.StepsLeft
	if e5 != 0 {
		goto aa
	}
	cN = 0
ab:
	if cN == 0 {
		goto f
	}
	goto g
ac:
	V = d & 2147483632
	if V == 0 {
		goto w
	}
	cd = V
	aA = x
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eZ = Fn311(m, aA)
	a = m.M
	b = m.StepsLeft
	if eZ != 0 {
		goto ae
	}
	aH = 0
x:
	if aH == 0 {
		goto f
	}
	goto g
P:
	if J != 0 {
		goto af
	}
	x = 1
ag:
	if 15 < uint32(d) {
		goto ac
	}
	bQ = d & 3
	bR = 0
	if 4 <= uint32(d) {
		goto ah
	}
	bT = I
	bU = bR
ai:
	bV = bT
	aw = bU + x
	bW = bQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bX = eT | bV
	bY = 1
	bZ = bW - bY
	if bZ != 0 {
		bV = bX
		aw = aw + bY
		bW = bZ
		goto aj
	}
	b0 = bX
ak:
	if base.I32_extend8_s(b0) < 0 {
		goto f
	}
	goto g
af:
	x = J
	goto ag
ah:
	bS = I
	at = bR
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = at + x
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	au = eP | (eQ | (eR | (eS | bS)))
	av = at + 4
	if d&12 != av {
		bS = au
		at = av
		goto al
	}
	if bQ == 0 {
		b0 = au
		goto ak
	}
	bT = au
	bU = av
	goto ai
Q:
	n = J
	goto R
T:
	y = n
	b3 = b2
	b4 = I
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	b5 = 4
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(y+b5))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ax = eU | (eV | (eW | (eX | b4)))
	ay = b3 + b5
	if d&12 != ay {
		y = y + 8
		b3 = ay
		b4 = ax
		goto am
	}
	if b1 == 0 {
		cc = ax
		goto W
	}
	b6 = ay
	b7 = ax
	goto U
w:
	W = d & 15
	if W == 0 {
		goto an
	}
	cg = x + V
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if W == 1 {
		aG = aB
		goto y
	}
	ch = W - 1
	ci = 3
	cj = ch & ci
	ck = 0
	if uint32(ci) <= uint32(W-2) {
		goto ao
	}
	cn = ck
	co = aB
ap:
	cp = cj
	aF = cn + V + x + 1
	cq = co
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cr = e4 | cq
	cs = 1
	ct = cp - cs
	if ct != 0 {
		cp = ct
		aF = aF + cs
		cq = cr
		goto aq
	}
	aG = cr
y:
	aH = base.B2i32(0 <= base.I32_extend8_s(aG))
	goto x
ae:
	ce = 16
	cf = cd - ce
	if cf != 0 {
		cd = cf
		aA = aA + ce
		goto ad
	}
	goto w
an:
	aH = 1
	goto x
ao:
	aC = ck
	cl = aB
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aC + cg
	cm = 4
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(X+cm))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	aD = e0 | (e1 | (e2 | (e3 | cl)))
	aE = aC + cm
	if ch&-4 != aE {
		aC = aE
		cl = aD
		goto ar
	}
	if cj == 0 {
		aG = aD
		goto y
	}
	cn = aE
	co = aD
	goto ap
v:
	aK = cu & 30
	if aK != 0 {
		goto as
	}
	cM = 1
at:
	cN = cM
	goto ab
aa:
	cx = 32
	cy = cw - cx
	if cy != 0 {
		aJ = aJ + cx
		cw = cy
		goto Z
	}
	goto v
as:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(n+d&1073741808<<1))))
	if aK == 2 {
		aQ = aL
		goto z
	}
	cz = 1
	aM = int32(uint32(aK-2) >> (uint(cz) % 32))
	cA = 3
	cB = aM & cA
	if uint32(cA) <= uint32(aM-cz) {
		goto au
	}
	cF = aL
	cG = aI
av:
	cH = 1
	aP = d<<(uint(cH)%32)&2147483616 + cG<<(uint(cH)%32) + n + 2
	cI = cF
	cJ = cB
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	cK = fa | cI
	cL = cJ - 1
	if cL != 0 {
		aP = aP + 2
		cI = cK
		cJ = cL
		goto aw
	}
	aQ = cK
z:
	cM = base.B2i32(uint32(aQ&65535) < 128)
	goto at
au:
	z = d<<1&2147483616 + n + 8
	cC = aL
	cD = aI
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	cE = 4
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(z-cE))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(z-6))))
	aN = e6 | (e7 | (e8 | (e9 | cC)))
	aO = cD + cE
	if aM&2147483644 != aO {
		z = z + 8
		cC = aN
		cD = aO
		goto ax
	}
	if cB == 0 {
		aQ = aN
		goto z
	}
	cF = aN
	cG = aO
	goto av
l:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if gf == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d6 == c+100 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, d6)
	a = m.M
	b = m.StepsLeft
A:
	d7 = 0
	switch bw {
	case 0, 2:
		goto ay
	default:
	}
m:
	if j != 0 {
		bJ = d7
		goto n
	}
	w = d7
	goto e
B:
	d5 = 0
	j = d3
	bw = d4
	bx = d5
	r = d5
	goto l
h:
	if aa == 0 {
		goto az
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	cU = aZ & 1024
	if cU != 0 {
		goto aA
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if fp == 0 {
		goto aB
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cW = c + 92
	a0 = fq
aC:
	if a0 != 0 {
		goto aD
	}
	cX = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cX
	fr = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fr
	gP = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = gP
	a1 = c + 73
	eK = *(*int64)(unsafe.Add(a, uint32(c+40)))
	l = base.I32_wrap_i64(eK)
	if l != 0 {
		goto aF
	}
aG:
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+2)) = uint8(fs)
aH:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c)+75)))
	if ft != 1 {
		goto aI
	}
	if cU != 0 {
		goto aJ
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if fv == 0 {
		goto aK
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a7 = fw
	dg = c + 92
aL:
	if a7 != 0 {
		goto aM
	}
	q = 1
aN:
	dh = 0
	g = *(*int32)(unsafe.Add(a, uint32(dg)))
	if g == dh {
		bi = q
		bj = dh
		goto C
	}
	a8 = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(a8+q))))
	if uint32((fx-65)&255) < 26 {
		goto aP
	}
	di = a8 + 1
	if g != di {
		a8 = di
		goto aO
	}
	bi = q
	bj = 0
C:
	if 7 <= uint32(l1) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	dD = 2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dD
	fG = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(dD)%32))+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fG
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gR
	bk = 0
	h = c + 24
	f = *(*int32)(unsafe.Add(a, uint32(c+32)+4))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fH == 24931 {
		goto aQ
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fJ == 25195 {
		goto i
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fK == 25451 {
		goto i
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fL == 26731 {
		goto i
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fM == 27499 {
		goto i
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fN != 28267 {
		goto aR
	}
i:
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	if fO != 3 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dE+2))))
	if fP^25977|(fQ^115) != 0 {
		goto a
	}
	i = 8500503
b:
	j = bj
	bw = bk
	bx = 1
	r = i
	goto l
X:
	aa = 1
	goto h
aS:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 103079215104
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 | cO
	aT = c + 100
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	A = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if A != 0 {
		goto aT
	}
	Y = aT
	k = aS
aU:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if aU&1024 != 0 {
		goto aV
	}
	fm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aU&64 != 0 {
		goto aW
	}
	aV = fm
aX:
	if aV != 0 {
		goto aY
	}
	Z = 2
aZ:
	if Y != 0 {
		goto a0
	}
	aW = 1
a1:
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(K) <= 15 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn320(m, Z, K, aW, K)
	a = m.M
	b = m.StepsLeft
D:
	aa = 1
	goto h
aT:
	if 25 <= uint32(A) {
		goto a3
	}
	cP = aT
	cQ = 0
a4:
	if A != 0 {
		goto a5
	}
a6:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fh + A
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if fi == 0 {
		goto aS
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = fk
	k = fj
	goto aU
a3:
	m.StepsLeft = b - 1
	fe = Fn5970(m, c+84, A)
	a = m.M
	b = m.StepsLeft
	if fe != 0 {
		ff = *(*int32)(unsafe.Add(a, uint32(e)+16))
		fg = *(*int32)(unsafe.Add(a, uint32(e)+12))
		cP = fg
		cQ = ff
		goto a4
	}
	aa = 0
	goto h
a5:
	base.MemoryFill(m, cP+cQ, int32(0), A)
	goto a6
aV:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cR != 0 {
		goto a7
	}
a8:
	aa = 1
	goto h
a7:
	fl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aU&64 != 0 {
		goto a9
	}
	cS = fl
ba:
	base.MemoryCopy(m, Y, cS, cR)
	goto a8
a9:
	cS = k + 8
	goto ba
aW:
	aV = k + 8
	goto aX
aY:
	Z = aV
	goto aZ
a0:
	aW = Y
	goto a1
a2:
	if K == 0 {
		goto D
	}
	aX = Z
	aY = aW
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(fn)
	cT = aX + 2
	if uint32(cT) < uint32(Z+K<<1) {
		aX = cT
		aY = aY + 1
		goto bb
	}
	goto D
az:
	d3 = aR
	d4 = 1
	goto B
aK:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aZ&64 != 0 {
		goto bc
	}
	cV = fo
bd:
	cW = o + 4
	a0 = cV
	goto aC
bc:
	cV = o + 8
	goto bd
aD:
	cX = a0
	goto aE
j:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(a1)+1)) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(a1)+2)) = uint8(de)
	goto aH
aF:
	cY = base.I32_wrap_i64(int64(uint64(eK) >> 32))
	B = 0
	a2 = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B+cY))))
	if uint32((a3&223-65)&255) < 26 {
		c0 = 1
		goto E
	}
	if uint32((a3-48)&255) < 10 {
		c0 = 2
		goto E
	}
	if base.B2i32(B == 0)|base.B2i32(a3 != 45) != 0 {
		goto j
	}
	cZ = B + 1
	if uint32(cZ) < uint32(l) {
		c3 = B
		c4 = cZ
		c5 = a2
		goto F
	}
	goto j
G:
	goto aG
F:
	if uint32(c3-3) <= 5 {
		goto bf
	}
	dd = c5
bg:
	if dd&255 != 0 {
		goto j
	}
	goto G
bh:
	c3 = l
	c4 = l + 1
	c5 = c1
	goto F
E:
	c1 = c0 | a2
	c2 = B + 1
	if l != c2 {
		B = c2
		a2 = c1
		goto be
	}
	goto bh
bf:
	p = c4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(p) {
		goto G
	}
	c6 = l - p
	c7 = 0
	L = c7
	a4 = c7
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(L+(p+cY)))))
	if uint32((a5&223-65)&255) < 26 {
		goto bk
	}
	if 10 <= uint32((a5-48)&255) {
		goto bl
	}
	c8 = 2
bm:
	c9 = c8 | a4
	da = L + 1
	if c6 != da {
		L = da
		a4 = c9
		goto bj
	}
	a6 = c6
	dc = c9
bn:
	if uint32(a6-3) < 6 {
		p = a6 + p + 1
		goto bi
	}
	dd = dc
	goto bg
bl:
	db = L + p
	if base.B2i32(a5 != 45)|base.B2i32(uint32(db) <= uint32(p))|base.B2i32(uint32(l) <= uint32(db+1)) != 0 {
		goto j
	}
	a6 = L
	dc = a4
	goto bn
bk:
	c8 = 1
	goto bm
aI:
	d3 = 0
	d4 = 2
	goto B
aJ:
	fu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aZ&64 != 0 {
		goto bo
	}
	df = fu
bp:
	a7 = df
	dg = o + 4
	goto aL
bo:
	df = o + 8
	goto bp
aM:
	q = a7
	goto aN
aP:
	m.StepsLeft = b - 1
	dj = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		N = dj
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dk = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz+172)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+112))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+968))
	if fC != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3511(m, fy+832)
	a = m.M
	b = m.StepsLeft
	switch dk {
	case 0:
		goto bq
	case 1:
		goto br
	case 2:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dm = g & 3
	if dm != 0 {
		goto bt
	}
	ds = q
	dt = N
bu:
	if 4 <= uint32(g) {
		goto bv
	}
bw:
	bi = N
	bj = N
	goto C
bx:
	if a9 != 0 {
		N = a9
		goto H
	}
	dl = 1
	j = 0
	bw = dl
	bx = dl
	r = 0
	goto l
I:
	goto bx
o:
	a9 = 0
	goto I
p:
	if ab != 0 {
		a9 = ab
		goto I
	}
	if l0 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto o
bq:
	m.StepsLeft = b - 1
	fF = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	ab = fF
	goto p
bs:
	m.StepsLeft = b - 1
	fE = Fn1064(m, dk, g)
	a = m.M
	b = m.StepsLeft
	ab = fE
	goto p
br:
	m.StepsLeft = b - 1
	fD = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	ab = fD
	goto p
bt:
	ba = q
	bb = N
	dn = dm
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((bc-65)&255) < 26 {
		goto bz
	}
	do = bc
bA:
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(do)
	bd = 1
	dp = bb + bd
	dq = ba + bd
	dr = dn - bd
	if dr != 0 {
		ba = dq
		bb = dp
		dn = dr
		goto by
	}
	ds = dq
	dt = dp
	goto bu
bz:
	do = bc + 32
	goto bA
bv:
	C = ds
	D = dt
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((be-65)&255) < 26 {
		goto bC
	}
	du = be
bD:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(du)
	dv = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C+dv))))
	if uint32((bf-65)&255) < 26 {
		goto bE
	}
	dw = bf
bF:
	*(*uint8)(unsafe.Add(a, uint32(D+dv))) = uint8(dw)
	dx = 2
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C+dx))))
	if uint32((bg-65)&255) < 26 {
		goto bG
	}
	dy = bg
bH:
	*(*uint8)(unsafe.Add(a, uint32(D+dx))) = uint8(dy)
	dz = 3
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(C+dz))))
	if uint32((bh-65)&255) < 26 {
		goto bI
	}
	dA = bh
bJ:
	*(*uint8)(unsafe.Add(a, uint32(D+dz))) = uint8(dA)
	dB = 4
	dC = C + dB
	if dC != q+g {
		C = dC
		D = D + dB
		goto bB
	}
	goto bw
bC:
	du = be + 32
	goto bD
bE:
	dw = bf + 32
	goto bF
bG:
	dy = bg + 32
	goto bH
bI:
	dA = bh + 32
	goto bJ
a:
	i = 0
	goto b
aQ:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	switch fI - 8 {
	case 0:
	default:
		goto a
	case 11:
		goto bK
	}
	gV = *(*int64)(unsafe.Add(a, uint32(ac)))
	if gV != 7161683750956069737 {
		goto a
	}
	i = 8481493
	goto b
bK:
	gS = *(*int64)(unsafe.Add(a, uint32(ac)))
	gT = *(*int64)(unsafe.Add(a, uint32(ac+8)))
	gU = *(*int64)(unsafe.Add(a, uint32(ac+11)))
	if base.B2i32(gS^7163380306121618533|(gT^7002364546223268141)|(gU^7882825887411172453) == 0) == 0 {
		goto a
	}
	i = 8537609
	goto b
aR:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fR == 29547 {
		goto bL
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fV == 29549 {
		goto bM
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fY != 26482 {
		goto bN
	}
bO:
	eL = *(*int64)(unsafe.Add(a, uint32(h)))
	ad = base.I32_wrap_i64(eL)
	if ad != 0 {
		goto bP
	}
	f3 = 25926336
	f4 = *(*int32)(unsafe.Add(a, _consts[54]))
	dO = f4
	dP = f3
bQ:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(dO+ad))))
	if f5 != 0 {
		bq = 0
		goto J
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(dP-538896)))
	dQ = f6
bR:
	bq = dQ
J:
	i = bq
	goto b
bL:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	switch fS - 7 {
	case 0:
		goto bS
	case 1:
	default:
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(bl)))
	if gW != 8751164131487409524 {
		goto a
	}
	i = 8576630
	goto b
bS:
	fT = *(*int32)(unsafe.Add(a, uint32(bl)))
	fU = *(*int32)(unsafe.Add(a, uint32(bl+3)))
	if fT^1835627120|(fU^2037539181) != 0 {
		goto a
	}
	i = 8578260
	goto b
bM:
	fW = *(*int32)(unsafe.Add(a, uint32(h)))
	if fW != 8 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gX = *(*int64)(unsafe.Add(a, uint32(fX)))
	if gX != 7809639168886205801 {
		goto a
	}
	i = 8478183
	goto b
bT:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if f7 != 31348 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(h)))
	ai = base.I32_wrap_i64(eM)
	if ai != 0 {
		goto bU
	}
	gb = 25926928
	gc = *(*int32)(unsafe.Add(a, _consts[55]))
	d0 = gc
	d1 = gb
bV:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(d0+ai))))
	if gd != 0 {
		bv = 0
		goto K
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d1-538896)))
	d2 = ge
bW:
	bv = d2
K:
	i = bv
	goto b
bN:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fZ != 25715 {
		goto bT
	}
	goto bO
bP:
	dF = base.I32_wrap_i64(int64(uint64(eL) >> 32))
	ae = bk
	bm = 147
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(uint32(bm) >> 1)
	dG = af<<2 + ae
	f0 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[54])))
	bn = dF
	dH = ad
	bo = f0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if dI != dJ {
		goto bZ
	}
	bp = 1
	dK = dH - bp
	if dK != 0 {
		bn = bn + bp
		dH = dK
		bo = bo + bp
		goto bY
	}
	E = ae
	ag = af
L:
	if ag != 0 {
		ae = E
		bm = ag
		goto bX
	}
	if E == 588 {
		bq = 0
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	dM = 0
	ah = dM
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dL+ah))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dF))))
	if f1 != f2 {
		dQ = dM
		goto bR
	}
	dN = ah + 1
	if ad != dN {
		ah = dN
		goto b0
	}
	dO = dL
	dP = E + 25926336
	goto bQ
bZ:
	if uint32(dJ) <= uint32(dI) {
		E = ae
		ag = af
		goto L
	}
	E = dG + 4
	ag = bm + (af ^ -1)
	goto L
bU:
	dR = base.I32_wrap_i64(int64(uint64(eM) >> 32))
	aj = bk
	br = 50
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(uint32(br) >> 1)
	dS = ak<<2 + aj
	f8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[55])))
	bs = dR
	dT = ai
	bt = f8
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dU != dV {
		goto b3
	}
	bu = 1
	dW = dT - bu
	if dW != 0 {
		bs = bs + bu
		dT = dW
		bt = bt + bu
		goto b2
	}
	F = aj
	al = ak
M:
	if al != 0 {
		aj = F
		br = al
		goto b1
	}
	if F == 200 {
		bv = 0
		goto K
	}
	dX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	dY = 0
	am = dY
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(dX+am))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(am+dR))))
	if f9 != ga {
		d2 = dY
		goto bW
	}
	dZ = am + 1
	if ai != dZ {
		am = dZ
		goto b4
	}
	d0 = dX
	d1 = F + 25926928
	goto bV
b3:
	if uint32(dV) <= uint32(dU) {
		F = aj
		al = ak
		goto M
	}
	F = dS + 4
	al = br + (ak ^ -1)
	goto M
n:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	w = bJ
	goto e
b5:
	if r != 0 {
		goto b6
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		w = eq
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if uint32(Q) <= 2 {
		goto b7
	}
	if uint32(Q) < 1073741823 {
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gy + ey
	ez = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ez)
	a = m.M
	b = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gz - ey
	eB = ez
b8:
	bJ = eB
	goto n
ay:
	if bx != 0 {
		goto b5
	}
	if 7 <= uint32(l1) {
		goto k
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l2)))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[29])))
	gj = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[52])))
	by = *(*int32)(unsafe.Add(a, uint32(gi+gj)))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gk&16 == 0 {
		goto b9
	}
	O = by
ca:
	bz = 0
	gl = m.G0
	d9 = 16
	s = gl - d9
	m.G0 = s
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if ea&d9 == bz {
		goto cb
	}
	t = O
	an = ea
cc:
	if an&1024 == 0 {
		goto cd
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eb = ao + 1
	m.StepsLeft = b - 1
	ec = Fn1061(m, eb)
	a = m.M
	b = m.StepsLeft
	if ec == 0 {
		goto ce
	}
	ap = ec
	ee = an
cf:
	if ao != 0 {
		goto cg
	}
ch:
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+ao))) = uint8(gu)
	G = ap
q:
	m.G0 = s + 16
	if G == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bD = Fn5450(m, l0, gg, 34)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto ci
	}
cj:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto m
b9:
	m.StepsLeft = b - 1
	d8 = Fn5955(m, by, l0)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		goto m
	}
	O = d8
	goto ca
cb:
	m.StepsLeft = b - 1
	bA = Fn5955(m, O, l0)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		G = bz
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bA)))
	t = bA
	an = gm
	goto cc
cd:
	gn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if an&64 != 0 {
		goto ck
	}
	bB = gn
cl:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bB
	gp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bB + gp<<1
	m.StepsLeft = b - 1
	Fn6423(m, s+12, l0, s+4)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = gq
	goto q
ck:
	bB = t + 8
	goto cl
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = 0
	m.StepsLeft = b - 1
	ed = Fn5610(m, gr, bC, eb, bC, l0)
	a = m.M
	b = m.StepsLeft
	if ed == bC {
		G = bz
		goto q
	}
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = ed
	ee = gs
	goto cf
cg:
	gt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ee&64 != 0 {
		goto cm
	}
	ef = gt
cn:
	base.MemoryCopy(m, ap, ef, ao)
	goto ch
cm:
	ef = t + 8
	goto cn
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c+16, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto cj
b6:
	m.StepsLeft = b - 1
	P = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	if uint32(P) <= 2 {
		goto co
	}
	if uint32(P) < 1073741823 {
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	en = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gv + en
	eo = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, eo)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gw - en
	bG = eo
cp:
	if j != 0 {
		bJ = bG
		goto n
	}
	w = bG
	goto e
r:
	bG = bF
	goto cp
d:
	m.StepsLeft = b - 1
	gx = Fn5977(m, l0, r, P, 0)
	a = m.M
	b = m.StepsLeft
	bF = gx
	goto r
cq:
	ep = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[45])))
	if ep != 0 {
		bF = ep
		goto r
	}
	goto d
co:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if P == 0 {
		goto cq
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[41])))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if P == 1 {
		goto cr
	}
	if base.I32_extend8_s(bE) < 0 {
		goto d
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[46]))))
	if ei == 255 {
		goto d
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if ej < 0 {
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[46]))))
	if ek == 255 {
		goto d
	}
	el = eh + ei<<8 + ek<<2
cs:
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em == 0 {
		goto d
	}
	bF = em
	goto r
cr:
	el = eh + bE<<2 + 16384
	goto cs
s:
	eB = bI
	goto b8
c:
	m.StepsLeft = b - 1
	gA = Fn5977(m, l0, j, Q, 0)
	a = m.M
	b = m.StepsLeft
	bI = gA
	goto s
ct:
	eA = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[45])))
	if eA != 0 {
		bI = eA
		goto s
	}
	goto c
b7:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Q == 0 {
		goto ct
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[41])))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 1 {
		goto cu
	}
	if base.I32_extend8_s(bH) < 0 {
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[46]))))
	if et == 255 {
		goto c
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if eu < 0 {
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[46]))))
	if ev == 255 {
		goto c
	}
	ew = es + et<<8 + ev<<2
cv:
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if ex == 0 {
		goto c
	}
	bI = ex
	goto s
cu:
	ew = es + bH<<2 + 16384
	goto cv
u:
	S = 0
	gG = m.G0
	eD = 16
	u = gG - eD
	m.G0 = u
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if eE&eD == S {
		goto cw
	}
	v = R
	aq = eE
cx:
	if aq&1024 == 0 {
		goto cy
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eF = ar + 1
	m.StepsLeft = b - 1
	eG = Fn1061(m, eF)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto cz
	}
	as = eG
	eI = aq
cA:
	if ar != 0 {
		goto cB
	}
cC:
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(as+ar))) = uint8(gO)
	H = as
t:
	m.G0 = u + 16
	if H == 0 {
		w = S
		goto e
	}
	m.StepsLeft = b - 1
	bO = Fn5450(m, l0, gB, 34)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto cD
	}
cE:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	w = S
	goto e
cw:
	m.StepsLeft = b - 1
	bL = Fn5955(m, R, l0)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		H = S
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = bL
	aq = gH
	goto cx
cy:
	gI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aq&64 != 0 {
		goto cF
	}
	bM = gI
cG:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bM
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bM + gJ<<1
	m.StepsLeft = b - 1
	Fn6423(m, u+12, l0, u+4)
	a = m.M
	b = m.StepsLeft
	gK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = gK
	goto t
cF:
	bM = v + 8
	goto cG
cz:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = 0
	m.StepsLeft = b - 1
	eH = Fn5610(m, gL, bN, eF, bN, l0)
	a = m.M
	b = m.StepsLeft
	if eH == bN {
		H = S
		goto t
	}
	gM = *(*int32)(unsafe.Add(a, uint32(v)))
	as = eH
	eI = gM
	goto cA
cB:
	gN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eI&64 != 0 {
		goto cH
	}
	eJ = gN
cI:
	base.MemoryCopy(m, as, eJ, ar)
	goto cC
cH:
	eJ = v + 8
	goto cI
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	goto cE
}
func Fn7887(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aX, b, E, f, af, ag, aY, aZ, ah, a0, ai, aj, ak, a1, F, a2 int32
	var a3, al, a4, a5, a6, a7, p, a8, a9, ba, am, bb, bc, an, ao, bd int32
	var be, bf, bg, g, ap, bh, k, bi, bj, bk, bl, bm, G, aq, e, q int32
	var bn, bo, bp, bq, ar, l, br, as, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, r, s, H, h, at, t, au, bB, bC, d, av, aw, bD, I, ax int32
	var J, ay, az, aA, bE, bF, aB, bG, bH, bI, bJ, bK, aC, aD, n int32
	var K, L, N, O, P, Q, R, S, T, U, aE, aF, u, V, W, j int64
	var X, aG, aH, aI, v, w, Y, aJ, bL, bM, o, aK, aL, Z, aM, aN int64
	var aO, i, aP, aQ, bN, aa, bO, aR, aS, x, aT, aU, aV, aW, bP, bQ int64
	var bR int64
	var ab, ac, ad, ae, y, z, A, B, C, D, bS, bT, bU, bV, bW, bX float64
	var bY float64
	_, _ = bi, bD
	aX = m.G0
	b = aX - 256
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(E-8)))
	K = *(*int64)(unsafe.Add(a, uint32(f+16)))
	L = *(*int64)(unsafe.Add(a, uint32(f+24)))
	N = *(*int64)(unsafe.Add(a, uint32(f+32)))
	O = *(*int64)(unsafe.Add(a, uint32(f+40)))
	P = *(*int64)(unsafe.Add(a, uint32(f+48)))
	Q = *(*int64)(unsafe.Add(a, uint32(f+56)))
	R = *(*int64)(unsafe.Add(a, uint32(f - -64)))
	S = *(*int64)(unsafe.Add(a, uint32(f+72)))
	T = *(*int64)(unsafe.Add(a, uint32(f+80)))
	U = *(*int64)(unsafe.Add(a, uint32(f+88)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 3
	af = 1
	ag = 255
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY == 0 {
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, uint32(E)))
	aF = aE & -4294967296
	if aF == -523986010112 {
		r = 11
		s = af
		H = ag
		goto d
	}
	if aF != -498216206336 {
		goto o
	}
	ai = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = base.I32_wrap_i64(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if aj == 0 {
		aC = ak
		aD = ai
		goto g
	}
	a1 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+171)) = uint8(a1)
	F = b + 96
	m.StepsLeft = c - 1
	a2 = Fn8053(m, l0, F, b+171)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	a3 = Fn8050(m, l0, F, b+172)
	a = m.M
	c = m.StepsLeft
	if a3 == 0 {
		goto h
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	a7 = Fn8046(m, l0, F, a6+1688, b+184)
	a = m.M
	c = m.StepsLeft
	if a7 != 0 {
		goto p
	}
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
f:
	n = 0
c:
	m.G0 = b + 256
	m.StepsLeft = c
	return n
g:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	goto f
d:
	if uint64(U) < 18446743528248705024 {
		goto s
	}
	ab = base.F64_convert_i32_s(base.I32_wrap_i64(U))
t:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
	if uint64(T) < 18446743528248705024 {
		goto u
	}
	ac = base.F64_convert_i32_s(base.I32_wrap_i64(T))
v:
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = ac
	if uint64(S) < 18446743528248705024 {
		goto w
	}
	ad = base.F64_convert_i32_s(base.I32_wrap_i64(S))
x:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
	if uint64(R) < 18446743528248705024 {
		goto y
	}
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(R))
z:
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = ae
	if uint64(Q) < 18446743528248705024 {
		goto A
	}
	y = base.F64_convert_i32_s(base.I32_wrap_i64(Q))
B:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	if uint64(P) < 18446743528248705024 {
		goto C
	}
	z = base.F64_convert_i32_s(base.I32_wrap_i64(P))
D:
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = z
	if uint64(O) < 18446743528248705024 {
		goto E
	}
	A = base.F64_convert_i32_s(base.I32_wrap_i64(O))
F:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	if uint64(N) < 18446743528248705024 {
		goto G
	}
	B = base.F64_convert_i32_s(base.I32_wrap_i64(N))
H:
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = B
	if uint64(L) < 18446743528248705024 {
		goto I
	}
	C = base.F64_convert_i32_s(base.I32_wrap_i64(L))
J:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = C
	if uint64(K) < 18446743528248705024 {
		goto K
	}
	D = base.F64_convert_i32_s(base.I32_wrap_i64(K))
L:
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = D
	if base.B2i32(r == 11)&base.B2i32(s == 1) == 0 {
		goto M
	}
N:
	m.StepsLeft = c - 1
	aB = Fn7893(m, l0, b+88, H)
	a = m.M
	c = m.StepsLeft
	if aB == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bG-16))) = base.I64_extend_i32_u(aB) | -489626271744
	n = 1
	goto c
n:
	r = 11
	s = af
	H = ag
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	m.StepsLeft = c - 1
	aZ = Fn6542(m, l0, E, b+176)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if ah != 0 {
		goto O
	}
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = a0
	aD = l0 + 12
	goto g
O:
	m.StepsLeft = c - 1
	Fn1062(m, ah)
	a = m.M
	c = m.StepsLeft
	goto P
i:
	ap = 1
	bh = m.G0
	k = bh - 16
	m.G0 = k
	if g == 0 {
		G = ap
		goto j
	}
	bi = 4
	bj = *(*int32)(unsafe.Add(a, _consts[57]))
	if bj <= g {
		goto Q
	}
R:
	if 12 <= uint32(g) {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bm
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, k)
	a = m.M
	c = m.StepsLeft
	G = 0
j:
	m.G0 = k + 16
	if G == 0 {
		goto e
	}
	if g&-2 == 6 {
		goto T
	}
	e = b + 176
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+171)))
	switch g - 1 {
	case 0, 1, 2, 3, 4, 5:
		goto U
	case 6:
		goto V
	case 7:
		goto k
	case 8:
		goto W
	case 9:
		goto X
	case 10:
		goto Y
	default:
	}
	ar = 255
	l = q & ar
	if l == ar {
		goto Z
	}
	if l == 0 {
		goto k
	}
	as = q & 255
	if uint32(as) <= 3 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	if uint32(as) <= 6 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 11
	bu = *(*int32)(unsafe.Add(a, uint32((0-l)<<2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	r = bx
	s = bw
	H = by
	goto d
l:
	ao = 0
	m.StepsLeft = c - 1
	bd = Fn8047(m, l0, an, ao, b+40)
	a = m.M
	c = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bd == ao {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = bg
	goto i
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if p == 0 {
		goto ac
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ba&16 != 0 {
		an = p
		goto l
	}
	m.StepsLeft = c - 1
	am = Fn5955(m, p, l0)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		an = am
		goto l
	}
	goto q
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	g = 0
	goto i
S:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bk = *(*int32)(unsafe.Add(a, _consts[61]))
	if g <= bk {
		G = ap
		goto j
	}
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8422299
	if g == 6 {
		goto ad
	}
	aq = 8502130
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	m.StepsLeft = c - 1
	Fn11038(m, l0, 723, b, 1)
	a = m.M
	c = m.StepsLeft
	goto e
ad:
	aq = 8452592
	goto ae
k:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967304
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bv)
	goto a
U:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967307
	bq = 9
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bq)
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967306
	bp = 6
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bp)
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967305
	bo = 3
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bo)
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967303
	bn = 254
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bn)
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967307
	br = 255
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(br)
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 9
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	bs = *(*int32)(unsafe.Add(a, uint32((3-l)<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	bt = *(*int32)(unsafe.Add(a, uint32((6-l)<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bt
	goto a
s:
	ab = base.F64_reinterpret_i64(U)
	goto t
u:
	ac = base.F64_reinterpret_i64(T)
	goto v
w:
	ad = base.F64_reinterpret_i64(S)
	goto x
y:
	ae = base.F64_reinterpret_i64(R)
	goto z
A:
	y = base.F64_reinterpret_i64(Q)
	goto B
C:
	z = base.F64_reinterpret_i64(P)
	goto D
E:
	A = base.F64_reinterpret_i64(O)
	goto F
G:
	B = base.F64_reinterpret_i64(N)
	goto H
I:
	C = base.F64_reinterpret_i64(L)
	goto J
K:
	D = base.F64_reinterpret_i64(K)
	goto L
m:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, 0, 1)
	a = m.M
	c = m.StepsLeft
	n = J
	goto c
M:
	if base.F64_ne(D, float64(0)) != 0 {
		h = 2
		goto b
	}
	if base.F64_ne(C, float64(0)) != 0 {
		h = 3
		goto b
	}
	if base.F64_ne(B, float64(0)) != 0 {
		h = 4
		goto b
	}
	if base.F64_ne(A, float64(0)) != 0 {
		h = 5
		goto b
	}
	if base.F64_ne(z, float64(0)) != 0 {
		h = 6
		goto b
	}
	if base.F64_ne(y, float64(0)) != 0 {
		h = 7
		goto b
	}
	h = 8
b:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_trunc_sat_f64_s(A)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(B)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_trunc_sat_f64_s(C)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(D)
	at = b + 72
	m.StepsLeft = c - 1
	Fn7823(m, at, z, y, ae, ad, ac, ab)
	a = m.M
	c = m.StepsLeft
	t = b + 176
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bC = m.G0
	d = bC - 96
	m.G0 = d
	av = r - 5
	if 7 <= uint32(av) {
		goto af
	}
	V = *(*int64)(unsafe.Add(a, uint32(av<<3)+uint32(_consts[56])))
	W = base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V * W
	j = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(int64(uint64(V)>>(uint(j)%64))*W+int64(uint64(V&4227857385*W)>>(uint(j)%64))) >> (uint(j) % 64))
	X = 1000000000
	aG = u * X
	aH = aG + base.I64_extend_i32_s(au)
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aH) < uint64(aG))) + (base.I64_extend_i32_s(au>>31) + u>>63&-1000000000 + int64(uint64(int64(uint64(u)>>(uint(j)%64))*X+int64(uint64(u&4294967295*X)>>(uint(j)%64)))>>(uint(j)%64)))
	aw = d - -64
	m.StepsLeft = c - 1
	Fn8051(m, aw, d, d+16, bB)
	a = m.M
	c = m.StepsLeft
	aI = 0
	v = *(*int64)(unsafe.Add(a, uint32(d)+16))
	w = *(*int64)(unsafe.Add(a, uint32(d)+64))
	Y = v * w
	if Y != aI {
		goto ag
	}
	aJ = aI
ah:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bM = *(*int64)(unsafe.Add(a, uint32(d)+72))
	o = 32
	aK = int64(uint64(v) >> (uint(o) % 64))
	aL = int64(uint64(w) >> (uint(o) % 64))
	Z = 4294967295
	aM = v & Z
	aN = w & Z
	aO = int64(uint64(aM*aN)>>(uint(o)%64)) + aM*aL
	i = bL*w + v*bM + aK*aL + int64(uint64(aO)>>(uint(o)%64)) + int64(uint64(aN*aK+aO&Z)>>(uint(o)%64))
	bD = base.B2i32(i < 0)
	if i < 0 {
		goto ai
	}
	aP = i
aj:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aP
	if i < 0 {
		goto ak
	}
	aQ = Y
al:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, aw, d+48, d+32)
	a = m.M
	c = m.StepsLeft
	bN = *(*int64)(unsafe.Add(a, uint32(d)+64))
	aa = i >> 63
	bO = *(*int64)(unsafe.Add(a, uint32(d)+80))
	aR = aa ^ bO - aa
	I = base.I32_wrap_i64(aR)
	if I < 0 {
		goto am
	}
	ax = I
an:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ax
	aS = 63
	*(*int64)(unsafe.Add(a, uint32(t))) = aa ^ bN + int64(uint64(i)>>(uint(aS)%64)) + aR<<32>>(uint(aS)%64)
	m.G0 = d + 96
	J = 0
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if 9007199254740991 < x {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aT = -9007199254740992
	if x == aT {
		goto ao
	}
	az = base.B2i32(aT < x)
ap:
	if az == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	aA = 0
	base.MemoryFill(m, t, aA, int32(80))
	m.StepsLeft = c - 1
	bE = Fn7825(m, l0, at, h, t)
	a = m.M
	c = m.StepsLeft
	if bE == aA {
		n = J
		goto c
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+200))
	aU = base.I64_trunc_sat_f64_s(bS)
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aW = aU + aV
	if base.B2i32(aU < 0) != base.B2i32(aW < aV) {
		goto r
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*float64)(unsafe.Add(a, uint32(b)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*float64)(unsafe.Add(a, uint32(b)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i64_s(aW)
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_convert_i64_s(bP)
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i64_s(bQ)
	bR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i64_s(bR)
	m.StepsLeft = c - 1
	bF = Fn7827(m, l0, b+88)
	a = m.M
	c = m.StepsLeft
	if bF == 0 {
		n = J
		goto c
	}
	goto N
af:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aJ = -1
	goto ah
ai:
	aP = aJ - i
	goto aj
ak:
	aQ = 0 - Y
	goto al
am:
	ax = I + 1000000000
	goto an
ao:
	az = base.B2i32(ay != 0)
	goto ap
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, d, dP, l, bT, dQ, bU, aC, bV, dR, bW, bX, p, aD, ak int32
	var q, bY, aE, aF, dS, dT, dU, al, bZ, dV, b0, e, aG, dW, dX, ab int32
	var c, aH, r, dY, b1, b2, dZ, s, aI, ac, b3, d0, b4, d1, d2, aJ int32
	var d3, d4, d5, d6, d7, b5, b6, d8, d9, ea, eb, b7, ec, ed, ee, ef int32
	var C, b8, eg, P, aK, am, Q, aL, aM, aN, eh, ei, b9, ca, aO, aP int32
	var aQ, ej, ek, cb, cc, aR, aS, cd, el, em, en, eo, ep, i, an, aT int32
	var t, eq, ce, cf, er, u, aU, ad, cg, es, ch, et, eu, aV, ev, ew int32
	var ex, ey, ez, ci, cj, eA, eB, eC, eD, ck, eE, eF, eG, g, eH, D int32
	var cl, eI, R, aW, ao, S, aX, aY, aZ, eJ, eK, cm, cn, a0, a1, a2 int32
	var eL, eM, co, cp, a3, a4, cq, eN, eO, eP, eQ, eR, j, ap, a5, v int32
	var eS, cr, cs, eT, w, a6, ae, ct, eU, cu, eV, eW, a7, eX, eY, eZ int32
	var e0, e1, cv, cw, e2, e3, e4, e5, cx, e6, e7, a8, e8, e9, fa, fb int32
	var n, fc, cy, cz, fd, cA, cB, f, aq, a9, ba, x, fe, cC, cD, ff int32
	var y, bb, af, cE, fg, cF, fh, fi, bc, fj, fk, fl, fm, fn, cG, cH int32
	var fo, fp, fq, fr, cI, fs, ft, fu, T, cJ, cK, fv, bd, cL, z, cM int32
	var cN, fw, h, fx, fy, be, ar, fz, cO, cP, fA, ag, fB, as, F, bf int32
	var at, cQ, cR, cS, cT, cU, fC, ah, fD, fE, cV, cW, au, bg, bh, ai int32
	var bi, fF, cX, cY, av, cZ, c0, c1, c2, c3, c4, c5, U, G, H, I int32
	var V, bj, c6, bk, bl, bm, aw, c7, bn, bo, fG, W, c8, fH, c9, bp int32
	var bq, X, da, db, dc, fI, dd, J, aj, Y, Z, K, br, L, de, fJ int32
	var df, A, ax, dg, bs, dh, di, bt, bu, bv, ay, dj, bw, bx, dk, by int32
	var dl, dm, bz, bA, bB, az, dn, bC, bD, do, bE, dp, dq, bF, bG, bH int32
	var aA, dr, bI, bJ, ds, dt, bK, du, dv, bL, bM, bN, aB, dw, bO, bP int32
	var dx, E, B, fK, fL, bQ, dy, dz, dA, fM, bR, dB, dC, fN, dD, dE int32
	var dF, bS, fO, dG, dH, fP, dI, dJ, fQ, dK, dL, dM, k, o, fR, dN int32
	var dO, aa int32
	_, _, _, _, _, _, _, _, _ = d3, d6, ev, ey, eX, e0, fj, fm, fF
	N = 0
	O = m.G0
	d = O + -64
	m.G0 = d
	dP = *(*int32)(unsafe.Add(a, uint32(l5)))
	if N < dP {
		aa = N
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto R
	}
	bT = l2
S:
	if bT != 0 {
		aa = N
		goto g
	}
	if l3 == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bV = 0
	if base.B2i32(aC == bV)|base.B2i32(aC <= bV) != 0 {
		aa = N
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto U
	}
	bW = 8522472
V:
	bX = aC
	p = bW
W:
	aD = 0
	ak = l2 & base.B2i32(l != aD)
	q = aD
	bY = aD
	aE = N
	aF = N
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 != 0 {
		goto Y
	}
	al = bY
Z:
	bZ = 0
	if al == bZ {
		e = bZ
		goto k
	}
	m.StepsLeft = b - 1
	dV = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	if 4 <= uint32(dV) {
		goto aa
	}
	b0 = 0
ab:
	e = b0
k:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O + -47
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aG)
	dW = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aG < dW {
		goto ac
	}
	if p != 0 {
		goto ad
	}
	ab = 0
ae:
	c = O + -56
	aH = m.G0
	r = aH + -64
	m.G0 = r
	dY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dY {
		goto b
	}
	b1 = 0
	if p|base.B2i32(ab == b1) != 0 {
		goto af
	}
	b2 = b1
ag:
	if b2 == 0 {
		goto ah
	}
	if ab < 0 {
		goto ai
	}
	s = ab
aj:
	if s <= 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b3 = aI + ac
	if b3 == p {
		goto ak
	}
	if base.B2i32(uint32(p) < uint32(aI))|base.B2i32(uint32(b3) <= uint32(p)) != 0 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s < d2-ac {
		goto l
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aH + -47
	m.StepsLeft = b - 1
	d3 = Fn8440(m, aH+-56, p, s, l5)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	m.StepsLeft = b - 1
	d6 = Fn8440(m, c, d4, d5, l5)
	a = m.M
	b = m.StepsLeft
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if d7 == aJ {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b5 == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = r - -64
	if ak == 0 {
		goto m
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ee == 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+60))
	C = ef + 2
	b8 = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if b8 < eg {
		aR = b8
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C <= P {
		aR = 1
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	am = aK + 1
	Q = C + P
	if base.B2i32(Q <= C)|base.B2i32(Q <= 0) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aL = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto n
	}
	if aK < 0 {
		goto o
	}
	if am < P {
		goto al
	}
	aM = P
am:
	if aM < Q {
		goto an
	}
	aN = Q
ao:
	if aN == 0 {
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aL, eh, aN)
o:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ei == 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9 == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
p:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aS = ca
q:
	if aS != 0 {
		goto ap
	}
aq:
	i = O + -56
	m.StepsLeft = b - 1
	an = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G0
	t = aT + -64
	m.G0 = t
	eq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eq {
		goto c
	}
	ce = 0
	if l|base.B2i32(an == ce) != 0 {
		goto ar
	}
	cf = ce
as:
	if cf == 0 {
		goto at
	}
	if an < 0 {
		goto au
	}
	u = an
av:
	if u <= 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cg = aU + ad
	if cg == l {
		goto aw
	}
	if base.B2i32(uint32(l) < uint32(aU))|base.B2i32(uint32(cg) <= uint32(l)) != 0 {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u < eu-ad {
		goto r
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aT + -47
	m.StepsLeft = b - 1
	ev = Fn8440(m, aT+-56, l, u, l5)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(t)+60))
	m.StepsLeft = b - 1
	ey = Fn8440(m, i, ew, ex, l5)
	a = m.M
	b = m.StepsLeft
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if ez == aV {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ci == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = t - -64
m:
	if e == 0 {
		goto s
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eG == 0 {
		goto s
	}
	g = O + -56
	eH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	D = eH + 2
	cl = 0
	eI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cl < eI {
		a3 = cl
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D <= R {
		a3 = 1
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ao = aW + 1
	S = D + R
	if base.B2i32(S <= D)|base.B2i32(S <= 0) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aX = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto t
	}
	if aW < 0 {
		goto u
	}
	if ao < R {
		goto ax
	}
	aY = R
ay:
	if aY < S {
		goto az
	}
	aZ = S
aA:
	if aZ == 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, aX, eJ, aZ)
u:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if eK == 0 {
		goto v
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
v:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	a4 = cn
w:
	if a4 != 0 {
		goto aB
	}
aC:
	j = O + -56
	m.StepsLeft = b - 1
	ap = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G0
	v = a5 + -64
	m.G0 = v
	eS = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eS {
		goto d
	}
	cr = 0
	if e|base.B2i32(ap == cr) != 0 {
		goto aD
	}
	cs = cr
aE:
	if cs == 0 {
		goto aF
	}
	if ap < 0 {
		goto aG
	}
	w = ap
aH:
	if w <= 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+52))
	ct = a6 + ae
	if ct == e {
		goto aI
	}
	if base.B2i32(uint32(e) < uint32(a6))|base.B2i32(uint32(ct) <= uint32(e)) != 0 {
		goto x
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w < eW-ae {
		goto x
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a5 + -47
	m.StepsLeft = b - 1
	eX = Fn8440(m, a5+-56, e, w, l5)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	e0 = Fn8440(m, j, eY, eZ, l5)
	a = m.M
	b = m.StepsLeft
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if e1 == a7 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cv == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = v - -64
s:
	a8 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if a8 < e8 {
		k = a8
		o = a8
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	n = Fn8593(m, fa, fb)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto aJ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < fc {
		goto y
	}
	cy = 95
	m.StepsLeft = b - 1
	cz = Fn1014(m, n, cy)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if fd == cy {
		goto aK
	}
	cA = 0
aL:
	if cA == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	f = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
aO:
	m.StepsLeft = b - 1
	Fn8933(m, l4, f, l5)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < fu {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = 95
	m.StepsLeft = b - 1
	cK = Fn1014(m, T, cJ)
	a = m.M
	b = m.StepsLeft
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fv == cJ {
		goto aP
	}
	bd = 0
aQ:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cL)
	z = bd + 1
	cM = 95
	m.StepsLeft = b - 1
	cN = Fn1014(m, z, cM)
	a = m.M
	b = m.StepsLeft
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if fw == cM {
		goto aR
	}
	h = cL
aS:
	if h == 0 {
		goto aT
	}
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fy)
	be = h - z
aU:
	ar = 0
	if be != 4 {
		goto aV
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((fz&223-91)&255) < 230 {
		goto aW
	}
	if h == 0 {
		goto aX
	}
	cO = 95
	m.StepsLeft = b - 1
	cP = Fn1014(m, h, cO)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if fA == cO {
		goto aY
	}
	ag = 0
aZ:
	if ag == 0 {
		goto a0
	}
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(fB)
	as = h
	F = ag
	bf = ag - h
	at = z
a1:
	if bf&-2 == 2 {
		goto a2
	}
	au = as
	bg = at
	bh = ar
	ai = bf
	bi = F
z:
	fF = base.B2i32(3 < uint32(ai))
	if 3 < uint32(ai) {
		goto a3
	}
	cX = au
a4:
	if 3 < uint32(ai) {
		goto a5
	}
	cY = 0
a6:
	U = cY
	G = T
	H = bg
	I = bh
	V = cX
h:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if base.B2i32(bj == 0)|base.B2i32(bj != c6) != 0 {
		bn = bj
		bo = c6
		goto A
	}
	bk = G + 1
	bl = 8522473
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if aw == 0 {
		bn = aw
		bo = bm
		goto A
	}
	c7 = 1
	if aw == bm {
		bk = bk + c7
		bl = bl + c7
		goto a7
	}
	bn = aw
	bo = bm
A:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 0 {
		goto a8
	}
	bp = W
a9:
	if bn-bo != 0 {
		goto ba
	}
	bq = fG
bb:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak != 0 {
		goto bc
	}
	da = X
bd:
	if I == 0 {
		J = bp
		aj = U
		Y = W
		Z = X
		K = bq
		br = V
		L = da
		goto B
	}
	if X != 0 {
		goto be
	}
	db = I
bf:
	if ak != 0 {
		goto bg
	}
	dc = X
bh:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if fI != 0 {
		goto bi
	}
	dd = dc
bj:
	J = bp
	aj = U
	Y = W
	Z = X
	K = bq
	br = V
	L = dd
B:
	if aj != 0 {
		goto bk
	}
	A = 0
bl:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K|ax != 0 {
		goto bm
	}
bn:
	if J|Y != 0 {
		goto bo
	}
bp:
	if Z|L != 0 {
		goto bq
	}
br:
	ds = 1
	if e|A != 0 {
		goto bs
	}
	dx = ds
bt:
	if br != 0 {
		goto f
	}
	if dx != 0 {
		k = aE
		o = ds
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	E = 1
	B = 0
	if e == B {
		k = E
		o = B
		goto a
	}
	if A == 0 {
		goto C
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if fK == 0 {
		goto C
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < fL {
		goto bu
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dB == 0 {
		k = E
		o = B
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[dB].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	k = E
	o = B
a:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fR == 0 {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dN == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
D:
	if o == 0 {
		aa = k
		goto g
	}
	dO = q + 1
	if dO != bX {
		q = dO
		bY = e
		aE = k
		aF = aF + 4
		goto X
	}
	aa = 0
g:
	m.G0 = d - -64
	m.StepsLeft = b
	return aa & 1
R:
	bT = 0
	goto S
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto bv
	}
	bU = 8522472
bw:
	bX = 1
	p = bU
	goto W
bv:
	bU = dQ
	goto bw
U:
	bW = dR
	goto V
Y:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dS <= q {
		e = 0
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+q<<2)))
	al = dU
	goto Z
aa:
	b0 = al
	goto ab
ac:
	aa = 0
	goto g
ad:
	m.StepsLeft = b - 1
	dX = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	ab = dX
	goto ae
af:
	b2 = base.B2i32(-1 <= ab)
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto b
ai:
	m.StepsLeft = b - 1
	dZ = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	s = dZ
	goto aj
ak:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(d0-ac <= s) {
		b4 = s + ac
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = b4
		d1 = 0
		*(*uint8)(unsafe.Add(a, uint32(b4+aI))) = uint8(d1)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto b
l:
	b6 = 0
	m.StepsLeft = b - 1
	d8 = Fn8438(m, c, s+ac+1, b6, l5)
	a = m.M
	b = m.StepsLeft
	if d8 == b6 {
		goto b
	}
	if s != 0 {
		goto bx
	}
by:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b7 = eb + s
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b7
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(ec+b7))) = uint8(ed)
	goto b
bx:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, d9+ea, p, s)
	goto by
i:
	aS = aR
	goto q
n:
	if C <= 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aO = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto E
	}
	if aK < 0 {
		goto F
	}
	if am < P {
		goto bz
	}
	aP = P
bA:
	if aP < C {
		goto bB
	}
	aQ = C
bC:
	if aQ == 0 {
		goto F
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aO, ej, aQ)
F:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ek == 0 {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
G:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aS = cc
	goto q
al:
	aM = am
	goto am
an:
	aN = aM
	goto ao
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	aR = 0
	goto i
bz:
	aP = am
	goto bA
bB:
	aQ = aP
	goto bC
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cd + 1
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	em = 95
	*(*uint8)(unsafe.Add(a, uint32(cd+el))) = uint8(em)
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(en+eo))) = uint8(ep)
	goto aq
ar:
	cf = base.B2i32(-1 <= an)
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto c
au:
	m.StepsLeft = b - 1
	er = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	u = er
	goto av
aw:
	es = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(es-ad <= u) {
		ch = u + ad
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = ch
		et = 0
		*(*uint8)(unsafe.Add(a, uint32(ch+aU))) = uint8(et)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto c
r:
	cj = 0
	m.StepsLeft = b - 1
	eA = Fn8438(m, i, u+ad+1, cj, l5)
	a = m.M
	b = m.StepsLeft
	if eA == cj {
		goto c
	}
	if u != 0 {
		goto bD
	}
bE:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ck = eD + u
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ck
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(eE+ck))) = uint8(eF)
	goto c
bD:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	eC = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, eB+eC, l, u)
	goto bE
j:
	a4 = a3
	goto w
t:
	if D <= 0 {
		goto H
	}
	m.StepsLeft = b - 1
	a0 = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto H
	}
	if aW < 0 {
		goto I
	}
	if ao < R {
		goto bF
	}
	a1 = R
bG:
	if a1 < D {
		goto bH
	}
	a2 = D
bI:
	if a2 == 0 {
		goto I
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, a0, eL, a2)
I:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if eM == 0 {
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if co == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
J:
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	a4 = cp
	goto w
ax:
	aY = ao
	goto ay
az:
	aZ = aY
	goto aA
H:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	a3 = 0
	goto j
bF:
	a1 = ao
	goto bG
bH:
	a2 = a1
	goto bI
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cq + 1
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eO = 95
	*(*uint8)(unsafe.Add(a, uint32(cq+eN))) = uint8(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(eP+eQ))) = uint8(eR)
	goto aC
aD:
	cs = base.B2i32(-1 <= ap)
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto d
aG:
	m.StepsLeft = b - 1
	eT = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	w = eT
	goto aH
aI:
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(eU-ae <= w) {
		cu = w + ae
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = cu
		eV = 0
		*(*uint8)(unsafe.Add(a, uint32(cu+a6))) = uint8(eV)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto d
x:
	cw = 0
	m.StepsLeft = b - 1
	e2 = Fn8438(m, j, w+ae+1, cw, l5)
	a = m.M
	b = m.StepsLeft
	if e2 == cw {
		goto d
	}
	if w != 0 {
		goto bJ
	}
bK:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	cx = e5 + w
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = cx
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(e6+cx))) = uint8(e7)
	goto d
bJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, e3+e4, e, w)
	goto bK
aJ:
	k = aE
	o = 1
	goto a
K:
	c5 = 0
	U = c5
	G = c2
	H = c3
	I = c4
	V = c5
	goto h
y:
	av = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak != 0 {
		goto bL
	}
	c1 = c0
bM:
	J = cZ
	aj = av
	Y = cZ
	Z = c0
	K = av
	br = av
	L = c1
	goto B
aK:
	cA = cz
	goto aL
aM:
	cB = 0
	c2 = n
	c3 = cB
	c4 = cB
	goto K
aN:
	m.StepsLeft = b - 1
	aq = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 9
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(a9)
	ba = m.G0
	x = ba + -64
	m.G0 = x
	fe = *(*int32)(unsafe.Add(a, uint32(l5)))
	if a9 < fe {
		goto e
	}
	cC = 0
	if n|base.B2i32(aq == cC) != 0 {
		goto bN
	}
	cD = cC
bO:
	if cD == 0 {
		goto bP
	}
	if aq < 0 {
		goto bQ
	}
	y = aq
bR:
	if y <= 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cE = bb + af
	if cE == n {
		goto bS
	}
	if base.B2i32(uint32(n) < uint32(bb))|base.B2i32(uint32(cE) <= uint32(n)) != 0 {
		goto L
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y < fi-af {
		goto L
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ba + -47
	m.StepsLeft = b - 1
	fj = Fn8440(m, ba+-56, n, y, l5)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	fm = Fn8440(m, f, fk, fl, l5)
	a = m.M
	b = m.StepsLeft
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if fn == bc {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if cG == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = x - -64
	goto aO
bN:
	cD = base.B2i32(-1 <= aq)
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto e
bQ:
	m.StepsLeft = b - 1
	ff = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	y = ff
	goto bR
bS:
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(fg-af <= y) {
		cF = y + af
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = cF
		fh = 0
		*(*uint8)(unsafe.Add(a, uint32(cF+bb))) = uint8(fh)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto e
L:
	cH = 0
	m.StepsLeft = b - 1
	fo = Fn8438(m, f, y+af+1, cH, l5)
	a = m.M
	b = m.StepsLeft
	if fo == cH {
		goto e
	}
	if y != 0 {
		goto bT
	}
bU:
	fr = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cI = fr + y
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cI
	fs = *(*int32)(unsafe.Add(a, uint32(f)))
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(fs+cI))) = uint8(ft)
	goto e
bT:
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, fp+fq, n, y)
	goto bU
aP:
	bd = cK
	goto aQ
aR:
	h = cN
	goto aS
aT:
	m.StepsLeft = b - 1
	fx = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	be = fx
	goto aU
a2:
	if F == 0 {
		goto bV
	}
	cT = 95
	m.StepsLeft = b - 1
	cU = Fn1014(m, F, cT)
	a = m.M
	b = m.StepsLeft
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if fC == cT {
		goto bW
	}
	ah = 0
bX:
	if ah == 0 {
		goto bY
	}
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(fE)
	cV = ah
	cW = ah - F
bZ:
	au = F
	bg = at
	bh = as
	ai = cW
	bi = cV
	goto z
a0:
	cQ = 0
	m.StepsLeft = b - 1
	cR = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	if cR&-2 != 2 {
		au = h
		bg = z
		bh = ar
		ai = cR
		bi = cQ
		goto z
	}
	U = 0
	G = T
	H = z
	I = h
	V = cQ
	goto h
aV:
	as = z
	F = h
	bf = be
	at = 0
	goto a1
aW:
	U = z
	G = T
	H = 0
	I = ar
	V = h
	goto h
aX:
	c2 = T
	c3 = z
	c4 = ar
	goto K
aY:
	ag = cP
	goto aZ
bV:
	cS = 0
	U = cS
	G = T
	H = at
	I = as
	V = cS
	goto h
bW:
	ah = cU
	goto bX
bY:
	m.StepsLeft = b - 1
	fD = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	cV = 0
	cW = fD
	goto bZ
a3:
	cX = bi
	goto a4
a5:
	cY = au
	goto a6
bL:
	c1 = av
	goto bM
a8:
	if W != 0 {
		goto b0
	}
	c8 = H
b1:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if fH != 0 {
		goto b2
	}
	c9 = W
b3:
	bp = c9
	goto a9
b0:
	c8 = W
	goto b1
b2:
	c9 = c8
	goto b3
ba:
	bq = G
	goto bb
bc:
	da = 0
	goto bd
be:
	db = X
	goto bf
bg:
	dc = 0
	goto bh
bi:
	dd = db
	goto bj
bk:
	if e != 0 {
		goto b4
	}
	de = aj
b5:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if fJ != 0 {
		goto b6
	}
	df = 0
b7:
	A = df
	goto bl
b4:
	de = e
	goto b5
b6:
	df = de
	goto b7
bm:
	dg = 0
	if base.B2i32(K == dg)^base.B2i32(ax == dg) != 0 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(bs == 0)|base.B2i32(bs != dh) != 0 {
		bw = bs
		bx = dh
		goto M
	}
	di = 1
	bt = ax + di
	bu = K + di
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if ay == 0 {
		bw = ay
		bx = bv
		goto M
	}
	dj = 1
	if ay == bv {
		bt = bt + dj
		bu = bu + dj
		goto b8
	}
	bw = ay
	bx = bv
M:
	if bw-bx != 0 {
		goto f
	}
	goto bn
bo:
	dk = 0
	if base.B2i32(J == dk)^base.B2i32(Y == dk) != 0 {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(by == 0)|base.B2i32(by != dl) != 0 {
		bC = by
		bD = dl
		goto N
	}
	dm = 1
	bz = Y + dm
	bA = J + dm
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if az == 0 {
		bC = az
		bD = bB
		goto N
	}
	dn = 1
	if az == bB {
		bz = bz + dn
		bA = bA + dn
		goto b9
	}
	bC = az
	bD = bB
N:
	if bC-bD != 0 {
		goto f
	}
	goto bp
bq:
	do = 0
	if base.B2i32(Z == do)^base.B2i32(L == do) != 0 {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(bE == 0)|base.B2i32(bE != dp) != 0 {
		bI = bE
		bJ = dp
		goto O
	}
	dq = 1
	bF = Z + dq
	bG = L + dq
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if aA == 0 {
		bI = aA
		bJ = bH
		goto O
	}
	dr = 1
	if aA == bH {
		bF = bF + dr
		bG = bG + dr
		goto ca
	}
	bI = aA
	bJ = bH
O:
	if bI-bJ != 0 {
		goto f
	}
	goto br
bs:
	dt = 0
	if base.B2i32(e == dt)^base.B2i32(A == dt) != 0 {
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(bK == 0)|base.B2i32(bK != du) != 0 {
		bO = bK
		bP = du
		goto P
	}
	dv = 1
	bL = e + dv
	bM = A + dv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if aB == 0 {
		bO = aB
		bP = bN
		goto P
	}
	dw = 1
	if aB == bN {
		bL = bL + dw
		bM = bM + dw
		goto cb
	}
	bO = aB
	bP = bN
P:
	dx = base.B2i32(bO-bP == 0)
	goto bt
C:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dC <= q {
		k = E
		o = B
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(fN+q<<2)))
	dE = dC - 1
	if uint32(q) < uint32(dE) {
		goto cc
	}
	dL = dE
cd:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dL
	if dD == 0 {
		k = E
		o = B
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dM == 0 {
		k = E
		o = B
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32))(m, dD)
	a = m.M
	b = m.StepsLeft
	k = E
	o = B
	goto a
bu:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dy = q << 2
	dz = *(*int32)(unsafe.Add(a, uint32(bQ+dy)))
	if dz == 0 {
		bR = bQ
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dA == 0 {
		bR = bQ
		goto Q
	}
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32))(m, dz)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bR = fM
Q:
	*(*int32)(unsafe.Add(a, uint32(dy+bR))) = A
	k = E
	o = B
	goto a
cc:
	dF = q
	bS = aF
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dG = fO + bS
	dH = 4
	fP = *(*int32)(unsafe.Add(a, uint32(dG+dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = fP
	dI = 1
	dJ = dF + dI
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dK = fQ - dI
	if dJ < dK {
		dF = dJ
		bS = bS + dH
		goto ce
	}
	dL = dK
	goto cd
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, t, c, u, ad, ae, O, aS, d, v, i, aT, p, af, ag, ah int32
	var ai, w, aj, n, ak, P, aU, aV, Q, al, aW, R, aX, am, aY, an int32
	var aZ, S, e, x, j, a0, q, ao, ap, aq, ar, y, as, o, at, T int32
	var a1, a2, U, au, a3, V, a4, av, a5, z, a6, a7, a8, W, X, aw int32
	var h, ax, ay, A, a9, ba, bb, B, C, bc, bd, f, D, k, be, r int32
	var az, aA, aB, aC, E, aD, F, Y, G, aE, bf, bg, aF, H, bh, Z int32
	var bi, aG, bj, aH, bk, g, I, l, bl, s, aI, aJ, aK, aL, J, aM int32
	var K, aa, L, aN, bm, bn, aO, N, bo, ab, bp, aP, bq, ac, br, aQ int32
	_ = br
	aR = m.G0
	t = aR - 16
	m.G0 = t
	if 6 <= uint32(l2) {
		goto p
	}
	h = l1
	ax = l2
q:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	A = ay & 32767
	if uint32(A) < 16384 {
		B = A
		C = h + 4
		goto e
	}
	if A != 32767 {
		goto r
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	B = ba | bb<<16
	C = h + 8
e:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(-1 <= k)&base.B2i32(k < D) != 0 {
		Z = k
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < be {
		goto a
	}
	if k <= -2 {
		goto s
	}
	if k < D {
		Z = k
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = 0
	if base.B2i32(r <= az)|base.B2i32(k < r) == az {
		goto t
	}
	if 1073741824 <= D {
		goto u
	}
	aA = 1
	aB = D << (uint(aA) % 32)
	aC = k + aA
	if aC < aB {
		goto v
	}
	E = aC
w:
	if E < r {
		goto x
	}
	aD = r
y:
	if 0 < r {
		goto z
	}
	F = E
A:
	if 536870912 <= F {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = F << 2
	aE = 25542640
	if Y == aE {
		goto C
	}
	if G == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	bg = Fn1064(m, Y, G)
	a = m.M
	b = m.StepsLeft
	aF = bg
E:
	H = aF
g:
	if H == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = bh
f:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(bi+Z<<2))) = (C - bd) >> (uint(aG) % 32)
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bj + aG
a:
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(-1 <= l)&base.B2i32(l < I) != 0 {
		ab = l
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bl {
		goto b
	}
	if l <= -2 {
		goto G
	}
	if l < I {
		ab = l
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = 0
	if base.B2i32(s <= aI)|base.B2i32(l < s) == aI {
		goto H
	}
	if 1073741824 <= I {
		goto I
	}
	aJ = 1
	aK = I << (uint(aJ) % 32)
	aL = l + aJ
	if aL < aK {
		goto J
	}
	J = aL
K:
	if J < s {
		goto L
	}
	aM = s
M:
	if 0 < s {
		goto N
	}
	K = J
O:
	if 536870912 <= K {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	L = K << 2
	aN = 25542640
	if aa == aN {
		goto Q
	}
	if L == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bn = Fn1064(m, aa, L)
	a = m.M
	b = m.StepsLeft
	aO = bn
S:
	N = aO
i:
	if N == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = bo
h:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aH < 0 {
		goto U
	}
	aP = aH >> 5
V:
	*(*int32)(unsafe.Add(a, uint32(bp+ab<<2))) = ax<<16 - 65536 | aP
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq + 1
b:
	*(*uint16)(unsafe.Add(a, uint32(t)+14)) = uint16(bc)
	ac = 0
	m.StepsLeft = b - 1
	br = Fn8749(m, l0+24, t+14, ac, 1)
	a = m.M
	b = m.StepsLeft
	if base.I32_extend16_s(ay) < ac {
		goto W
	}
	aQ = C + B<<1
X:
	m.G0 = t + 16
	m.StepsLeft = b
	return aQ
p:
	c = l1
	u = l2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = c + 4
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(ae) < 64512 {
		O = ad
		goto j
	}
	if ae == 65535 {
		O = c + 8
		goto j
	}
	O = c + 6
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(-1 <= i)&base.B2i32(i < v) != 0 {
		R = i
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		goto c
	}
	if i <= -2 {
		goto Z
	}
	if i < v {
		R = i
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = 0
	if base.B2i32(p <= af)|base.B2i32(i < p) == af {
		goto aa
	}
	if 1073741824 <= v {
		goto ab
	}
	ag = 1
	ah = v << (uint(ag) % 32)
	ai = i + ag
	if ai < ah {
		goto ac
	}
	w = ai
ad:
	if w < p {
		goto ae
	}
	aj = p
af:
	if 0 < p {
		goto ag
	}
	n = w
ah:
	if 536870912 <= n {
		goto ai
	}
	ak = n << 2
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P == 25542640 {
		goto aj
	}
	if n != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
al:
	al = 25542640
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = aW
k:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(aX+R<<2))) = (O - aS) >> (uint(am) % 32)
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY + am
c:
	an = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = int32(uint32(u) >> 1)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(-1 <= j)&base.B2i32(j < x) != 0 {
		V = j
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a0 {
		goto d
	}
	if j <= -2 {
		goto an
	}
	if j < x {
		V = j
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = 0
	if base.B2i32(q <= ao)|base.B2i32(j < q) == ao {
		goto ao
	}
	if 1073741824 <= x {
		goto ap
	}
	ap = 1
	aq = x << (uint(ap) % 32)
	ar = j + ap
	if ar < aq {
		goto aq
	}
	y = ar
ar:
	if y < q {
		goto as
	}
	as = q
at:
	if 0 < q {
		goto au
	}
	o = y
av:
	if 536870912 <= o {
		goto aw
	}
	at = o << 2
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T == 25542640 {
		goto ax
	}
	if o != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
az:
	au = 25542640
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = a3
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if an < 0 {
		goto aB
	}
	av = an >> 5
aC:
	*(*int32)(unsafe.Add(a, uint32(a4+V<<2))) = (u-S)<<16 | av
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a5 + 1
d:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(z) < 64512 {
		W = z
		X = ad
		goto m
	}
	if z == 65535 {
		goto aD
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	W = a8 | z<<16 + 67108864
	X = c + 6
m:
	aw = X + W<<1
	if 11 < uint32(u) {
		c = aw
		u = S
		goto Y
	}
	h = aw
	ax = S
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
ac:
	w = ah
	goto ad
ae:
	aj = w
	goto af
ag:
	n = aj
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
n:
	if Q != 0 {
		al = Q
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
ak:
	m.StepsLeft = b - 1
	aV = Fn1064(m, P, ak)
	a = m.M
	b = m.StepsLeft
	Q = aV
	goto n
aj:
	if n == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	aU = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	Q = aU
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
aq:
	y = aq
	goto ar
as:
	as = y
	goto at
au:
	o = as
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
o:
	if U != 0 {
		au = U
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
ay:
	m.StepsLeft = b - 1
	a2 = Fn1064(m, T, at)
	a = m.M
	b = m.StepsLeft
	U = a2
	goto o
ax:
	if o == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	a1 = Fn1061(m, at)
	a = m.M
	b = m.StepsLeft
	U = a1
	goto o
aB:
	av = aZ
	goto aC
aD:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	W = a6 | a7<<16
	X = c + 8
	goto m
r:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	B = a9 | A<<16 - 1073741824
	C = h + 6
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
v:
	E = aB
	goto w
x:
	aD = E
	goto y
z:
	F = aD
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
C:
	if G == 0 {
		aF = aE
		goto E
	}
	m.StepsLeft = b - 1
	bf = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	H = bf
	goto g
D:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	H = 25542640
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
J:
	J = aK
	goto K
L:
	aM = J
	goto M
N:
	K = aM
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
Q:
	if L == 0 {
		aO = aN
		goto S
	}
	m.StepsLeft = b - 1
	bm = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	N = bm
	goto i
R:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	N = 25542640
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
U:
	aP = bk
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	aQ = ac
	goto X
}
func Fn8867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dg, gw, c, gx, gy, dh, aJ, u, by, d, bz, gz, aK, am, di, gA int32
	var aL, dj, gB, gC, dk, gD, dl, dm, bA, aM, gE, dn, do, dp, dq, dr int32
	var aN, aO, ds, aP, gF, dt, aQ, gG, du, bB, dv, gH, gI, dw, dx, dy int32
	var gJ, gK, T, gL, aR, bC, dz, dA, gM, aS, gN, U, bD, dB, bE, bF int32
	var bG, aT, dC, bH, bI, aU, bJ, dD, bK, bL, bM, aV, dE, bN, bO, aW int32
	var dF, dG, gO, aX, gP, dH, dI, gQ, aY, gR, dJ, gS, aZ, a0, a1, bP int32
	var bQ, dK, gT, e, V, an, dL, g, W, a2, gU, a3, bR, o, gV, dM int32
	var dN, gW, p, bS, ao, dO, gX, dP, gY, gZ, bT, g0, g1, g2, g3, g4 int32
	var dQ, dR, g5, g6, g7, g8, dS, g9, ha, hb, hc, bU, bV, dT, hd, X int32
	var dU, he, dV, F, x, a4, hf, bW, hg, ap, hh, hi, dW, hj, G, aq int32
	var hk, hl, bX, hm, dX, hn, ho, hp, dY, hq, bY, dZ, hr, d0, y, ar int32
	var hs, Y, j, a5, ht, a6, bZ, q, hu, d1, d2, hv, r, b0, as, d3 int32
	var hw, d4, hx, hy, b1, hz, hA, hB, hC, hD, d5, d6, hE, hF, hG, hH int32
	var d7, hI, hJ, hK, hL, b2, b3, d8, hM, Z, d9, hN, ea, H, z, a7 int32
	var hO, b4, hP, at, hQ, hR, eb, hS, I, au, hT, hU, b5, hV, ec, hW int32
	var hX, hY, ed, hZ, b6, ee, h0, ef, A, av, h1, aa, ab, J, aw, eg int32
	var eh, b7, ei, b8, ej, b9, h2, ek, h3, h4, el, em, en, eo, ca, h5 int32
	var h6, ep, eq, cb, er, h7, es, et, eu, ev, ew, cc, h8, ex, ey, h9 int32
	var B, cd, ax, ce, ia, ez, ib, ic, id, eA, ie, cf, eB, ig, eC, ac int32
	var eD, ay, ih, ii, a8, cg, k, ch, s, ij, eE, eF, ik, t, ci, az int32
	var eG, il, eH, im, in, cj, io, ip, iq, ir, is, eI, eJ, it, iu, iv int32
	var iw, eK, ix, iy, ck, eL, cl, cm, cn, a9, eM, eN, iz, ad, eO, co int32
	var ba, bb, aA, cp, cq, eP, iA, ae, eQ, iB, eR, K, C, bc, iC, cr int32
	var iD, aB, iE, iF, eS, iG, L, aC, iH, iI, cs, iJ, eT, iK, iL, iM int32
	var eU, iN, ct, eV, iO, eW, D, aD, iP, N, iQ, iR, f, eX, cu, cv int32
	var eY, eZ, cw, cx, cy, bd, e0, cz, cA, be, e1, h, cB, cC, l, iS int32
	var e2, e3, cD, e4, e5, cE, e6, e7, e8, cF, e9, O, af, bf, fa, fb int32
	var fc, cG, fd, fe, cH, bg, ff, cI, bh, bi, cJ, fg, fh, fi, fj, v int32
	var iT, fk, fl, fm, cK, fn, fo, fp, cL, fq, cM, fr, cN, fs, ft, P int32
	var ag, bj, fu, fv, fw, cO, fx, fy, cP, bk, fz, cQ, bl, bm, cR, fA int32
	var fB, fC, fD, ah, aE, iU, aF, n, iV, fE, fF, cS, fG, fH, cT, fI int32
	var fJ, fK, cU, fL, Q, ai, bn, fM, fN, fO, cV, fP, fQ, cW, bo, fR int32
	var cX, bp, bq, cY, fS, fT, fU, fV, fW, iW, iX, fX, aG, cZ, iY, fY int32
	var c0, fZ, f0, f1, iZ, i0, c1, c2, c3, aH, c4, f2, c5, c6, w, i1 int32
	var f3, f4, f5, c7, f6, f7, f8, c8, f9, c9, ga, da, gb, gc, R, aj int32
	var br, gd, ge, gf, db, gg, gh, dc, bs, gi, dd, bt, bu, de, gj, gk int32
	var gl, gm, i2, i3, ak, al, i4, gn, bv, gp, i, E, gq, bw, i5, gr int32
	var df, gs, bx, gt, gu, i6, i7, S, i8, gv, aI int32
	_, _, _, _, _, _ = g0, g3, hz, hC, io, ir
	dg = 0
	gw = m.G0
	c = gw - 128
	m.G0 = c
	gx = *(*int32)(unsafe.Add(a, uint32(l8)))
	if dg < gx {
		goto Y
	}
	if l1&-268435456 == 805306368 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	aI = l7
q:
	m.G0 = c + 128
	m.StepsLeft = b
	return aI
Y:
	aI = l7
	goto q
ab:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 81
	d = c + 72
	bz = aJ + 4
	gz = *(*int32)(unsafe.Add(a, uint32(l8)))
	if by < gz {
		goto x
	}
	aK = bz
	am = u
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am < 0 {
		goto ad
	}
	if am == 0 {
		goto B
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = gA
	dj = am - 1
ae:
	if uint32(aL&65535) <= 127 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 26
ah:
	gK = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < gK {
		S = dg
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if gL == 47 {
		goto ai
	}
	dH = 47
	m.StepsLeft = b - 1
	dI = Fn1014(m, T, dH)
	a = m.M
	b = m.StepsLeft
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if gQ == dH {
		goto aj
	}
	aY = 0
ak:
	if aY != 0 {
		goto al
	}
	dJ = 0
am:
	gS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aZ = dJ
	a0 = gS
	a1 = T
y:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	m.StepsLeft = b - 1
	bQ = Fn8848(m, bP, a0, a1, 2, c+12)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bP < dK {
		goto an
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	e = aZ
	V = bQ
	an = gT
ao:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dL
	if e == dL {
		goto ap
	}
	m.StepsLeft = b - 1
	a8 = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 21
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cg)
	k = c + 12
	ch = m.G0
	s = ch + -64
	m.G0 = s
	ij = *(*int32)(unsafe.Add(a, uint32(l8)))
	if cg < ij {
		goto a
	}
	eE = 0
	if e|base.B2i32(a8 == eE) != 0 {
		goto aq
	}
	eF = eE
ar:
	if eF == 0 {
		goto as
	}
	if a8 < 0 {
		goto at
	}
	t = a8
au:
	if t <= 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+52))
	eG = ci + az
	if eG == e {
		goto av
	}
	if base.B2i32(uint32(e) < uint32(ci))|base.B2i32(uint32(eG) <= uint32(e)) != 0 {
		goto C
	}
	in = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t < in-az {
		goto C
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ch + -47
	m.StepsLeft = b - 1
	io = Fn8440(m, ch+-56, e, t, l8)
	a = m.M
	b = m.StepsLeft
	ip = *(*int32)(unsafe.Add(a, uint32(s)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(s)+60))
	m.StepsLeft = b - 1
	ir = Fn8440(m, k, ip, iq, l8)
	a = m.M
	b = m.StepsLeft
	is = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if is == cj {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eI == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, eI)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = s - -64
	ck = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ck {
		goto aw
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eL
	cl = ck
	cm = 0
	cn = l7
	a9 = an
	eM = eL
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a9)+36))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if iz == 0 {
		c1 = eN
		c2 = cl
		c3 = cm
		aH = cn
		c4 = a9
		goto D
	}
	ad = eN
	eO = cl
	co = cm
	ba = cn
	bb = a9
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eO {
		ak = l7
		al = ba
		goto i
	}
	aA = bb + 20
	cp = c + 8
	cq = c + 68
	eP = 0
	iA = m.G0
	ae = iA - 16
	m.G0 = ae
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = eP
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if iB == eP {
		N = ad
		goto j
	}
	eR = int32(uint32(ad) >> 28)
	if base.B2i32(eR == 2)|base.B2i32(ad < -1610612736)|base.B2i32(ad&-536870912 == 1073741824) == 0 {
		goto az
	}
	K = ad
	C = eQ
	bc = eR
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(iC == 0)|base.B2i32(K == -1) != 0 {
		N = K
		goto j
	}
	cr = bc & 14
	iD = base.B2i32(bc == 2)
	if bc == 2 {
		goto E
	}
	switch cr - 4 {
	case 0, 4:
		goto E
	default:
		N = K
	}
j:
	m.G0 = ae + 16
	if N == -1 {
		goto aB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	f = Fn8846(m, bb, N, iR, -1, l4, co, l6+1, ba, l8)
	a = m.M
	b = m.StepsLeft
	eX = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < eX {
		ak = l7
		al = f
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cu != 0 {
		goto aC
	}
aD:
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e1 = 0
	h = f + 20
	if base.B2i32(be == 25542640)|base.B2i32(be == e1)|base.B2i32(be == h) == e1 {
		goto aE
	}
aF:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cB
	m.StepsLeft = b - 1
	cC = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = cC
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	if 63 <= cC {
		goto aG
	}
	v = h
aH:
	if (e^v)&3 != 0 {
		goto aI
	}
	if e&3 == 0 {
		P = e
		ag = v
		goto s
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(fk)
	if fk == 0 {
		goto h
	}
	fl = 1
	fm = v + fl
	cK = e + fl
	if cK&3 == 0 {
		goto aJ
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(fn)
	if fn == 0 {
		goto h
	}
	fo = 2
	fp = v + fo
	cL = e + fo
	if cL&3 == 0 {
		goto aK
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	*(*uint8)(unsafe.Add(a, uint32(fp))) = uint8(fq)
	if fq == 0 {
		goto h
	}
	cM = 3
	fr = v + cM
	cN = e + cM
	if cN&cM == 0 {
		goto aL
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(fs)
	if fs == 0 {
		goto h
	}
	ft = 4
	P = e + ft
	ag = v + ft
s:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	fu = -2139062144
	if (16843008-bj|bj)&fu != fu {
		cQ = P
		bl = bj
		bm = ag
		goto F
	}
	fv = P
	fw = bj
	cO = ag
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fw
	fx = 4
	fy = cO + fx
	cP = fv + fx
	bk = *(*int32)(unsafe.Add(a, uint32(cP)))
	fz = -2139062144
	if (16843008-bk|bk)&fz == fz {
		fv = cP
		fw = bk
		cO = fy
		goto aM
	}
	cQ = cP
	bl = bk
	bm = fy
F:
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bl)
	if bl&255 == 0 {
		goto h
	}
	cR = cQ + 1
	fA = bm
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 1
	fC = fA + fB
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(fD)
	if fD != 0 {
		cR = cR + fB
		fA = fC
		goto aN
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+84))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ah+aE-1))))
	if iU != 47 {
		goto aO
	}
aP:
	fY = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < fY {
		ak = l7
		al = f
		goto i
	}
	c0 = fY
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if i0 != 0 {
		ad = fZ
		eO = c0
		co = f0
		ba = f
		bb = f1
		goto ay
	}
	c1 = fZ
	c2 = c0
	c3 = f0
	aH = f
	c4 = f1
D:
	if base.B2i32(c1 != -1)|base.B2i32(0 < c2) != 0 {
		ak = l7
		al = aH
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if f2 != 0 {
		goto aR
	}
	c5 = aH
	c6 = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l8))) = c6
	ak = l7
	al = c5
i:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if i4 == 0 {
		goto H
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gn == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, gn)
	a = m.M
	b = m.StepsLeft
H:
	if ck <= 0 {
		bv = al
		goto z
	}
	i = V
	E = ak
t:
	if i == 0 {
		S = E
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gq != 0 {
		goto aS
	}
aT:
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gs = 0
	if base.B2i32(df == gs)|base.B2i32(df == 25542640) == gs {
		goto aU
	}
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gt = 0
	if base.B2i32(bx == 25542640)|base.B2i32(bx == gt)|base.B2i32(bx == i+20) == gt {
		goto aW
	}
aX:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = gu
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gu
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(i6 != 19700503) != 0 {
		S = E
		goto r
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if i7 != 19641227 {
		S = E
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	S = E
r:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i8 == 0 {
		aI = S
		goto q
	}
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if gv == 25542640 {
		aI = S
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, gv)
	a = m.M
	b = m.StepsLeft
	aI = S
	goto q
Z:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = l1 & 268435455
	if dh != 0 {
		goto aY
	}
	aJ = 25856192
aZ:
	u = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 0 < u {
		goto ab
	}
	goto aa
aY:
	aJ = gy + dh<<2
	goto aZ
x:
	goto ah
B:
	gC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dk = 0
	m.StepsLeft = b - 1
	gD = Fn8438(m, d, u+gC+1, dk, l8)
	a = m.M
	b = m.StepsLeft
	if gD == dk {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < u {
		goto a0
	}
	dw = dm
	dx = dl
a1:
	dy = u + dx
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dy
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(dy+dw))) = uint8(gJ)
	goto x
ad:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if di != 0 {
		aL = di
		dj = am
		goto ae
	}
	goto B
af:
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gB)>>(uint(aL)%32))&1 != 0 {
		aK = aK + 2
		am = dj
		goto ac
	}
	goto ag
a0:
	bA = dm + dl
	if u&1 != 0 {
		goto a2
	}
	dp = bz
	dq = bA
	dr = u
a3:
	if u != 1 {
		goto a4
	}
a5:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = gI
	dx = gH
	goto a1
a2:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if uint32(aM) <= 127 {
		goto a6
	}
a7:
	dn = 0
a8:
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dn)
	do = 1
	dp = aJ + 6
	dq = bA + do
	dr = u - do
	goto a3
a6:
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gE)>>(uint(aM)%32))&1 != 0 {
		dn = aM
		goto a8
	}
	goto a7
a4:
	aN = dp
	aO = dq
	ds = dr + 2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if uint32(aP) <= 127 {
		goto ba
	}
bb:
	dt = 0
bc:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(dt)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aN+2))))
	if uint32(aQ) <= 127 {
		goto bd
	}
be:
	du = 0
bf:
	*(*uint8)(unsafe.Add(a, uint32(aO+1))) = uint8(du)
	bB = 2
	dv = ds - bB
	if bB < dv {
		aN = aN + 4
		aO = aO + bB
		ds = dv
		goto a9
	}
	goto a5
ba:
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gF)>>(uint(aP)%32))&1 != 0 {
		dt = aP
		goto bc
	}
	goto bb
bd:
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gG)>>(uint(aQ)%32))&1 != 0 {
		du = aQ
		goto bf
	}
	goto be
z:
	if V != bv {
		goto bg
	}
	gp = 0
bh:
	i = gp
	E = bv
	goto t
bi:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 2
	bv = l7
	goto z
an:
	*(*int32)(unsafe.Add(a, uint32(l8))) = dK
	i = bQ
	E = l7
	goto t
ai:
	aR = T + 1
	bC = 0
	dz = 47
	m.StepsLeft = b - 1
	dA = Fn1014(m, aR, dz)
	a = m.M
	b = m.StepsLeft
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if gM == dz {
		goto bj
	}
	aS = bC
bk:
	if aS != 0 {
		goto bl
	}
	U = bC
bm:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if base.B2i32(bD == 0)|base.B2i32(bD != dB) != 0 {
		bH = bD
		bI = dB
		goto I
	}
	bE = T + 2
	bF = 8566486
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if aT == 0 {
		bH = aT
		bI = bG
		goto I
	}
	dC = 1
	if aT == bG {
		bE = bE + dC
		bF = bF + dC
		goto bn
	}
	bH = aT
	bI = bG
I:
	if bH-bI == 0 {
		goto bo
	}
	aU = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(bJ == aU)|base.B2i32(bJ != dD) != 0 {
		bN = bJ
		bO = dD
		goto J
	}
	bK = T + 2
	bL = 8572581
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if aV == 0 {
		bN = aV
		bO = bM
		goto J
	}
	dE = 1
	if aV == bM {
		bK = bK + dE
		bL = bL + dE
		goto bp
	}
	bN = aV
	bO = bM
J:
	if bN-bO != 0 {
		goto bq
	}
	aW = aU
br:
	if U == 0 {
		goto bs
	}
	dF = 47
	m.StepsLeft = b - 1
	dG = Fn1014(m, U, dF)
	a = m.M
	b = m.StepsLeft
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if gO == dF {
		goto bt
	}
	aX = 0
bu:
	if aX == 0 {
		aZ = aU
		a0 = aW
		a1 = U
		goto y
	}
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(gP)
	aZ = aX + 1
	a0 = aW
	a1 = U
	goto y
bj:
	aS = dA
	goto bk
bl:
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(gN)
	U = aS + 1
	goto bm
bo:
	e = U
	V = bC
	an = l4
	goto ao
bq:
	aW = aR
	goto br
bs:
	aZ = aU
	a0 = aW
	a1 = 8637602
	goto y
bt:
	aX = dG
	goto bu
aj:
	aY = dI
	goto ak
al:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(gR)
	dJ = aY + 1
	goto am
ap:
	g = an + 20
	W = *(*int32)(unsafe.Add(a, uint32(an)+36))
	if l5 != 0 {
		goto bv
	}
	j = W
bw:
	if l2 != 0 {
		goto bx
	}
	if l3 == -1 {
		ay = j
		goto A
	}
	if base.B2i32(j&-268435456 != 536870912)&base.B2i32(j&-536870912 != 1073741824) == 0 {
		goto by
	}
	ax = -1
	if l3 < 0 {
		ac = ax
		goto k
	}
	ce = j & 268435455
	switch int32(uint32(j)>>28) - 8 {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
		ac = ax
	}
k:
	eD = ac
bB:
	ay = eD
A:
	if ay == -1 {
		goto bi
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	ii = Fn8846(m, an, ay, ih, -1, l4, 0, l6+1, l7, l8)
	a = m.M
	b = m.StepsLeft
	bv = ii
	goto z
bv:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a2
	gU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(a2)
	m.StepsLeft = b - 1
	a3 = Fn1018(m, l5)
	a = m.M
	b = m.StepsLeft
	bR = m.G0
	o = bR + -64
	m.G0 = o
	gV = *(*int32)(unsafe.Add(a, uint32(l8)))
	if a2 < gV {
		goto b
	}
	dM = 0
	if l5|base.B2i32(a3 == dM) != 0 {
		goto bC
	}
	dN = dM
bD:
	if dN == 0 {
		goto bE
	}
	if a3 < 0 {
		goto bF
	}
	p = a3
bG:
	if p <= 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dO = bS + ao
	if dO == l5 {
		goto bH
	}
	if base.B2i32(uint32(l5) < uint32(bS))|base.B2i32(uint32(dO) <= uint32(l5)) != 0 {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p < gZ-ao {
		goto K
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bR + -47
	m.StepsLeft = b - 1
	g0 = Fn8440(m, bR+-56, l5, p, l8)
	a = m.M
	b = m.StepsLeft
	g1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(o)+60))
	m.StepsLeft = b - 1
	g3 = Fn8440(m, d, g1, g2, l8)
	a = m.M
	b = m.StepsLeft
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if g4 == bT {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dQ == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = o - -64
	hb = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < hb {
		i = V
		E = a2
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hc
	bU = c + 12
	bV = c + 68
	dT = 0
	hd = m.G0
	X = hd - 16
	m.G0 = X
	dU = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dT
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if he == dT {
		Y = W
		goto l
	}
	dV = int32(uint32(W) >> 28)
	if base.B2i32(dV == 2)|base.B2i32(W < -1610612736)|base.B2i32(W&-536870912 == 1073741824) == 0 {
		goto bI
	}
	F = W
	x = dU
	a4 = dV
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(hf == 0)|base.B2i32(F == -1) != 0 {
		Y = F
		goto l
	}
	bW = a4 & 14
	hg = base.B2i32(a4 == 2)
	if a4 == 2 {
		goto L
	}
	switch bW - 4 {
	case 0, 4:
		goto L
	default:
		Y = F
	}
l:
	m.G0 = X + 16
	j = Y
	goto bw
bC:
	dN = base.B2i32(-1 <= a3)
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	goto b
bF:
	m.StepsLeft = b - 1
	gW = Fn1018(m, l5)
	a = m.M
	b = m.StepsLeft
	p = gW
	goto bG
bH:
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(gX-ao <= p) {
		dP = p + ao
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = dP
		gY = 0
		*(*uint8)(unsafe.Add(a, uint32(dP+bS))) = uint8(gY)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 5
	goto b
K:
	dR = 0
	m.StepsLeft = b - 1
	g5 = Fn8438(m, d, p+ao+1, dR, l8)
	a = m.M
	b = m.StepsLeft
	if g5 == dR {
		goto b
	}
	if p != 0 {
		goto bK
	}
bL:
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dS = g8 + p
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dS
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(g9+dS))) = uint8(ha)
	goto b
bK:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, g6+g7, l5, p)
	goto bL
bI:
	Y = -1
	goto l
bM:
	Y = ar
	goto l
L:
	m.StepsLeft = b - 1
	ap = Fn1013(m, x, 47)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	hi = Fn1018(m, x)
	a = m.M
	b = m.StepsLeft
	dW = hi + x
bO:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dW
	if base.B2i32(bW == 4)|hg != 0 {
		goto bP
	}
	G = -1
	if bW != 8 {
		ar = G
		goto M
	}
	m.StepsLeft = b - 1
	aq = Fn1009(m, x, X+12, 10)
	a = m.M
	b = m.StepsLeft
	if aq < 0 {
		y = G
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	if hl != 0 {
		y = G
		goto d
	}
	bX = F & 268435455
	switch int32(uint32(F)>>28) - 8 {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
		y = G
	}
d:
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	ar = y
M:
	hs = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ap != 0 {
		F = ar
		x = hs
		a4 = int32(uint32(ar) >> 28)
		goto bJ
	}
	goto bM
bN:
	if x != ap {
		hh = 0
		*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(hh)
		dW = ap + 1
		goto bO
	}
	Y = -1
	goto l
bP:
	*(*int32)(unsafe.Add(a, uint32(bV))) = x
	m.StepsLeft = b - 1
	hj = Fn8891(m, g, F, X+8, bV)
	a = m.M
	b = m.StepsLeft
	ar = hj
	goto M
bR:
	hp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dY = hp + bX<<1
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	if uint32(hq) <= uint32(aq) {
		y = G
		goto d
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(dY+aq<<1)+2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if dZ <= bY {
		goto bS
	}
	d0 = bY
bT:
	y = d0 | 1610612736
	goto d
bQ:
	if bX == 0 {
		y = G
		goto d
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = hm + bX<<2
	hn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if hn <= aq {
		y = G
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(dX+aq<<2)+4))
	y = ho
	goto d
bS:
	hr = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d0 = hr + (bY - dZ)
	goto bT
bx:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a5
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(a5)
	m.StepsLeft = b - 1
	a6 = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	bZ = m.G0
	q = bZ + -64
	m.G0 = q
	hu = *(*int32)(unsafe.Add(a, uint32(l8)))
	if a5 < hu {
		goto c
	}
	d1 = 0
	if l2|base.B2i32(a6 == d1) != 0 {
		goto bU
	}
	d2 = d1
bV:
	if d2 == 0 {
		goto bW
	}
	if a6 < 0 {
		goto bX
	}
	r = a6
bY:
	if r <= 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d3 = b0 + as
	if d3 == l2 {
		goto bZ
	}
	if base.B2i32(uint32(l2) < uint32(b0))|base.B2i32(uint32(d3) <= uint32(l2)) != 0 {
		goto N
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r < hy-as {
		goto N
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = b1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bZ + -47
	m.StepsLeft = b - 1
	hz = Fn8440(m, bZ+-56, l2, r, l8)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(q)+60))
	m.StepsLeft = b - 1
	hC = Fn8440(m, d, hA, hB, l8)
	a = m.M
	b = m.StepsLeft
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if hD == b1 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if d5 == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = q - -64
	hK = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < hK {
		i = V
		E = a5
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hL
	b2 = c + 12
	b3 = c + 68
	d8 = 0
	hM = m.G0
	Z = hM - 16
	m.G0 = Z
	d9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d8
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hN == d8 {
		aa = j
		goto m
	}
	ea = int32(uint32(j) >> 28)
	if base.B2i32(ea == 2)|base.B2i32(j < -1610612736)|base.B2i32(j&-536870912 == 1073741824) == 0 {
		goto b0
	}
	H = j
	z = d9
	a7 = ea
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(hO == 0)|base.B2i32(H == -1) != 0 {
		aa = H
		goto m
	}
	b4 = a7 & 14
	hP = base.B2i32(a7 == 2)
	if a7 == 2 {
		goto O
	}
	switch b4 - 4 {
	case 0, 4:
		goto O
	default:
		aa = H
	}
m:
	m.G0 = Z + 16
	ay = aa
	goto A
bU:
	d2 = base.B2i32(-1 <= a6)
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	goto c
bX:
	m.StepsLeft = b - 1
	hv = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	r = hv
	goto bY
bZ:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(hw-as <= r) {
		d4 = r + as
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = d4
		hx = 0
		*(*uint8)(unsafe.Add(a, uint32(d4+b0))) = uint8(hx)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 5
	goto c
N:
	d6 = 0
	m.StepsLeft = b - 1
	hE = Fn8438(m, d, r+as+1, d6, l8)
	a = m.M
	b = m.StepsLeft
	if hE == d6 {
		goto c
	}
	if r != 0 {
		goto b2
	}
b3:
	hH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d7 = hH + r
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d7
	hI = *(*int32)(unsafe.Add(a, uint32(d)))
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(hI+d7))) = uint8(hJ)
	goto c
b2:
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, hF+hG, l2, r)
	goto b3
b0:
	aa = -1
	goto m
b4:
	aa = av
	goto m
O:
	m.StepsLeft = b - 1
	at = Fn1013(m, z, 47)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	hR = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	eb = hR + z
b6:
	*(*int32)(unsafe.Add(a, uint32(b2))) = eb
	if base.B2i32(b4 == 4)|hP != 0 {
		goto b7
	}
	I = -1
	if b4 != 8 {
		av = I
		goto P
	}
	m.StepsLeft = b - 1
	au = Fn1009(m, z, Z+12, 10)
	a = m.M
	b = m.StepsLeft
	if au < 0 {
		A = I
		goto e
	}
	hT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if hU != 0 {
		A = I
		goto e
	}
	b5 = H & 268435455
	switch int32(uint32(H)>>28) - 8 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
		A = I
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	av = A
P:
	h1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if at != 0 {
		H = av
		z = h1
		a7 = int32(uint32(av) >> 28)
		goto b1
	}
	goto b4
b5:
	if z != at {
		hQ = 0
		*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(hQ)
		eb = at + 1
		goto b6
	}
	aa = -1
	goto m
b7:
	*(*int32)(unsafe.Add(a, uint32(b3))) = z
	m.StepsLeft = b - 1
	hS = Fn8891(m, g, H, Z+8, b3)
	a = m.M
	b = m.StepsLeft
	av = hS
	goto P
b9:
	hY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ed = hY + b5<<1
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if uint32(hZ) <= uint32(au) {
		A = I
		goto e
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ed+au<<1)+2)))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ee <= b6 {
		goto ca
	}
	ef = b6
cb:
	A = ef | 1610612736
	goto e
b8:
	if b5 == 0 {
		A = I
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = hV + b5<<2
	hW = *(*int32)(unsafe.Add(a, uint32(ec)))
	if hW <= au {
		A = I
		goto e
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ec+au<<2)+4))
	A = hX
	goto e
ca:
	h0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ef = h0 + (b6 - ee)
	goto cb
by:
	ab = c + 12
	J = -1
	if l3 < 0 {
		B = J
		goto f
	}
	aw = j & 268435455
	switch int32(uint32(j)>>28) - 2 {
	case 0:
		goto cc
	default:
		B = J
	case 2:
		goto cd
	case 3:
		goto ce
	}
f:
	cd = B
Q:
	ay = cd
	goto A
cd:
	if aw == 0 {
		B = J
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eu = et + aw<<2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev <= l3 {
		B = J
		goto f
	}
	ew = eu + 4
	if ab != 0 {
		goto cf
	}
cg:
	ey = 2
	h9 = *(*int32)(unsafe.Add(a, uint32(ew+ev<<(uint(ey)%32)+l3<<(uint(ey)%32))))
	B = h9
	goto f
ce:
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	el = h4 + aw<<1
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	if uint32(em) <= uint32(l3) {
		B = J
		goto f
	}
	en = el + 2
	if ab != 0 {
		goto ch
	}
ci:
	eq = 1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(en+l3<<(uint(eq)%32)+em<<(uint(eq)%32)))))
	er = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if er <= cb {
		goto cj
	}
	es = cb
ck:
	cd = es | 1610612736
	goto Q
cc:
	if aw == 0 {
		B = J
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = eg + aw<<2
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if uint32(b7) <= uint32(l3) {
		B = J
		goto f
	}
	ei = eh + 2
	b8 = 1
	if ab != 0 {
		goto cl
	}
cm:
	h3 = *(*int32)(unsafe.Add(a, uint32(ei+b7<<(uint(b8)%32)+(b7^-1)&b8<<(uint(b8)%32)+l3<<2)))
	cd = h3
	goto Q
cl:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ei+l3<<1))))
	if b9 < ej {
		goto cn
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ek = h2 + b9 - ej
co:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ek
	goto cm
cn:
	ek = b9 + eg
	goto co
ch:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(en+l3<<1))))
	if ca < eo {
		goto cp
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ep = h6 + ca - eo
cq:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	goto ci
cp:
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ep = h5 + ca
	goto cq
cj:
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	es = h7 + (cb - er)
	goto ck
cf:
	cc = *(*int32)(unsafe.Add(a, uint32(ew+l3<<2)))
	if 0 <= cc {
		goto cr
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ex = h8 + cc&2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ex
	goto cg
cr:
	ex = cc + et
	goto cs
bA:
	id = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eA = id + ce<<1
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	if uint32(ie) <= uint32(l3) {
		ac = ax
		goto k
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(eA+l3<<1)+2)))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if eB <= cf {
		goto ct
	}
	eC = cf
cu:
	ac = eC | 1610612736
	goto k
bz:
	if ce == 0 {
		ac = ax
		goto k
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ez = ia + ce<<2
	ib = *(*int32)(unsafe.Add(a, uint32(ez)))
	if ib <= l3 {
		ac = ax
		goto k
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ez+l3<<2)+4))
	eD = ic
	goto bB
ct:
	ig = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eC = ig + (cf - eB)
	goto cu
aq:
	eF = base.B2i32(-1 <= a8)
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	goto a
at:
	m.StepsLeft = b - 1
	ik = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	t = ik
	goto au
av:
	il = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(il-az <= t) {
		eH = t + az
		*(*int32)(unsafe.Add(a, uint32(k)+52)) = eH
		im = 0
		*(*uint8)(unsafe.Add(a, uint32(eH+ci))) = uint8(im)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 5
	goto a
C:
	eJ = 0
	m.StepsLeft = b - 1
	it = Fn8438(m, k, t+az+1, eJ, l8)
	a = m.M
	b = m.StepsLeft
	if it == eJ {
		goto a
	}
	if t != 0 {
		goto cv
	}
cw:
	iw = *(*int32)(unsafe.Add(a, uint32(k)+52))
	eK = iw + t
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eK
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(ix+eK))) = uint8(iy)
	goto a
cv:
	iu = *(*int32)(unsafe.Add(a, uint32(k)))
	iv = *(*int32)(unsafe.Add(a, uint32(k)+52))
	base.MemoryCopy(m, iu+iv, e, t)
	goto cw
aw:
	ak = 0
	al = l7
	goto i
aR:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	if (e^w)&3 != 0 {
		goto cx
	}
	if e&3 == 0 {
		R = e
		aj = w
		goto u
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(f3)
	if f3 == 0 {
		goto n
	}
	f4 = 1
	f5 = w + f4
	c7 = e + f4
	if c7&3 == 0 {
		goto cy
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	*(*uint8)(unsafe.Add(a, uint32(f5))) = uint8(f6)
	if f6 == 0 {
		goto n
	}
	f7 = 2
	f8 = w + f7
	c8 = e + f7
	if c8&3 == 0 {
		goto cz
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(f9)
	if f9 == 0 {
		goto n
	}
	c9 = 3
	ga = w + c9
	da = e + c9
	if da&c9 == 0 {
		goto cA
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	*(*uint8)(unsafe.Add(a, uint32(ga))) = uint8(gb)
	if gb == 0 {
		goto n
	}
	gc = 4
	R = e + gc
	aj = w + gc
u:
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	gd = -2139062144
	if (16843008-br|br)&gd != gd {
		dd = R
		bt = br
		bu = aj
		goto R
	}
	ge = R
	gf = br
	db = aj
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gf
	gg = 4
	gh = db + gg
	dc = ge + gg
	bs = *(*int32)(unsafe.Add(a, uint32(dc)))
	gi = -2139062144
	if (16843008-bs|bs)&gi == gi {
		ge = dc
		gf = bs
		db = gh
		goto cB
	}
	dd = dc
	bt = bs
	bu = gh
R:
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(bt)
	if bt&255 == 0 {
		goto n
	}
	de = dd + 1
	gj = bu
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 1
	gl = gj + gk
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	*(*uint8)(unsafe.Add(a, uint32(gl))) = uint8(gm)
	if gm != 0 {
		de = de + gk
		gj = gl
		goto cC
	}
n:
	i2 = *(*int32)(unsafe.Add(a, uint32(l8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = i2
	cm = c3
	cn = aH
	a9 = f2
	eM = i3
	goto ax
az:
	N = -1
	goto j
cD:
	N = aD
	goto j
E:
	m.StepsLeft = b - 1
	aB = Fn1013(m, C, 47)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	iF = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	eS = iF + C
cF:
	*(*int32)(unsafe.Add(a, uint32(cp))) = eS
	if base.B2i32(cr == 4)|iD != 0 {
		goto cG
	}
	L = -1
	if cr != 8 {
		aD = L
		goto S
	}
	m.StepsLeft = b - 1
	aC = Fn1009(m, C, ae+12, 10)
	a = m.M
	b = m.StepsLeft
	if aC < 0 {
		D = L
		goto g
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if iI != 0 {
		D = L
		goto g
	}
	cs = K & 268435455
	switch int32(uint32(K)>>28) - 8 {
	case 0:
		goto cH
	case 1:
		goto cI
	default:
		D = L
	}
g:
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	aD = D
S:
	iP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aB != 0 {
		K = aD
		C = iP
		bc = int32(uint32(aD) >> 28)
		goto aA
	}
	goto cD
cE:
	if C != aB {
		iE = 0
		*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(iE)
		eS = aB + 1
		goto cF
	}
	N = -1
	goto j
cG:
	*(*int32)(unsafe.Add(a, uint32(cq))) = C
	m.StepsLeft = b - 1
	iG = Fn8891(m, aA, K, ae+8, cq)
	a = m.M
	b = m.StepsLeft
	aD = iG
	goto S
cI:
	iM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	eU = iM + cs<<1
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if uint32(iN) <= uint32(aC) {
		D = L
		goto g
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(eU+aC<<1)+2)))
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if eV <= ct {
		goto cJ
	}
	eW = ct
cK:
	D = eW | 1610612736
	goto g
cH:
	if cs == 0 {
		D = L
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eT = iJ + cs<<2
	iK = *(*int32)(unsafe.Add(a, uint32(eT)))
	if iK <= aC {
		D = L
		goto g
	}
	iL = *(*int32)(unsafe.Add(a, uint32(eT+aC<<2)+4))
	D = iL
	goto g
cJ:
	iO = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	eW = iO + (ct - eV)
	goto cK
aB:
	iQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	c1 = -1
	c2 = iQ
	c3 = co
	aH = ba
	c4 = bb
	goto D
aC:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if base.B2i32(cv == 0)|base.B2i32(cv != eY) != 0 {
		cz = cv
		cA = eY
		goto T
	}
	eZ = 1
	cw = e + eZ
	cx = cu + eZ
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if bd == 0 {
		cz = bd
		cA = cy
		goto T
	}
	e0 = 1
	if bd == cy {
		cw = cw + e0
		cx = cx + e0
		goto cL
	}
	cz = bd
	cA = cy
T:
	if cz-cA == 0 {
		c0 = eX
		goto aQ
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	m.StepsLeft = b - 1
	l = Fn1061(m, cC+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	if l == 0 {
		goto cM
	}
	if (h^l)&3 != 0 {
		goto cN
	}
	if h&3 == 0 {
		O = h
		af = l
		goto v
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(e2)
	if e2 == 0 {
		goto o
	}
	e3 = l + 1
	cD = f + 21
	if cD&3 == 0 {
		goto cO
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(e4)
	if e4 == 0 {
		goto o
	}
	e5 = l + 2
	cE = f + 22
	if cE&3 == 0 {
		goto cP
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(e6)
	if e6 == 0 {
		goto o
	}
	e7 = 3
	e8 = l + e7
	cF = f + 23
	if cF&e7 == 0 {
		goto cQ
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(e9)
	if e9 == 0 {
		goto o
	}
	O = f + 24
	af = l + 4
v:
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	fa = -2139062144
	if (16843008-bf|bf)&fa != fa {
		cI = O
		bh = bf
		bi = af
		goto U
	}
	fb = O
	fc = bf
	cG = af
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fc
	fd = 4
	fe = cG + fd
	cH = fb + fd
	bg = *(*int32)(unsafe.Add(a, uint32(cH)))
	ff = -2139062144
	if (16843008-bg|bg)&ff == ff {
		fb = cH
		fc = bg
		cG = fe
		goto cR
	}
	cI = cH
	bh = bg
	bi = fe
U:
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bh)
	if bh&255 == 0 {
		goto o
	}
	cJ = cI + 1
	fg = bi
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 1
	fi = fg + fh
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(fj)
	if fj != 0 {
		cJ = cJ + fh
		fg = fi
		goto cS
	}
o:
	v = l
	goto aH
cM:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto h
cN:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cI = h
	bh = iS
	bi = l
	goto U
cO:
	O = cD
	af = e3
	goto v
cP:
	O = cE
	af = e5
	goto v
cQ:
	O = cF
	af = e8
	goto v
aI:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cQ = e
	bl = iT
	bm = v
	goto F
aJ:
	P = cK
	ag = fm
	goto s
aK:
	P = cL
	ag = fp
	goto s
aL:
	P = cN
	ag = fr
	goto s
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aE + 1
	if aE < 62 {
		cZ = ah
		goto V
	}
	aF = aE + 2
	if h == ah {
		goto cT
	}
	fW = 25542640
	if ah == fW {
		goto cU
	}
	if aF == 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	iX = Fn1064(m, ah, aF)
	a = m.M
	b = m.StepsLeft
	fX = iX
cW:
	aG = fX
W:
	if aG == 0 {
		c5 = f
		c6 = 7
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aG
	cZ = aG
V:
	iY = 47
	*(*uint16)(unsafe.Add(a, uint32(aE+cZ))) = uint16(iY)
	goto aP
cT:
	m.StepsLeft = b - 1
	n = Fn1061(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	if n == 0 {
		c5 = f
		c6 = 7
		goto G
	}
	if (h^n)&3 != 0 {
		goto cX
	}
	if h&3 == 0 {
		Q = h
		ai = n
		goto w
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(fE)
	if fE == 0 {
		goto p
	}
	fF = n + 1
	cS = f + 21
	if cS&3 == 0 {
		goto cY
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(fG)
	if fG == 0 {
		goto p
	}
	fH = n + 2
	cT = f + 22
	if cT&3 == 0 {
		goto cZ
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(fI)
	if fI == 0 {
		goto p
	}
	fJ = 3
	fK = n + fJ
	cU = f + 23
	if cU&fJ == 0 {
		goto c0
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(fL)
	if fL == 0 {
		goto p
	}
	Q = f + 24
	ai = n + 4
w:
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	fM = -2139062144
	if (16843008-bn|bn)&fM != fM {
		cX = Q
		bp = bn
		bq = ai
		goto X
	}
	fN = Q
	fO = bn
	cV = ai
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fO
	fP = 4
	fQ = cV + fP
	cW = fN + fP
	bo = *(*int32)(unsafe.Add(a, uint32(cW)))
	fR = -2139062144
	if (16843008-bo|bo)&fR == fR {
		fN = cW
		fO = bo
		cV = fQ
		goto c1
	}
	cX = cW
	bp = bo
	bq = fQ
X:
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(bp)
	if bp&255 == 0 {
		goto p
	}
	cY = cX + 1
	fS = bq
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	fU = fS + fT
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(fV)
	if fV != 0 {
		cY = cY + fT
		fS = fU
		goto c2
	}
p:
	cZ = n
	goto V
cX:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cX = h
	bp = iV
	bq = n
	goto X
cY:
	Q = cS
	ai = fF
	goto w
cZ:
	Q = cT
	ai = fH
	goto w
c0:
	Q = cU
	ai = fK
	goto w
cU:
	if aF == 0 {
		fX = fW
		goto cW
	}
	m.StepsLeft = b - 1
	iW = Fn1061(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = iW
	goto W
cV:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	aG = 25542640
	goto W
cx:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dd = e
	bt = i1
	bu = w
	goto R
cy:
	R = c7
	aj = f5
	goto u
cz:
	R = c8
	aj = f8
	goto u
cA:
	R = da
	aj = ga
	goto u
bg:
	gp = V
	goto bh
aS:
	bw = gq
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bw)+64))
	*(*int32)(unsafe.Add(a, uint32(bw)+64)) = i5 - 1
	gr = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if gr != 0 {
		bw = gr
		goto c3
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto aX
}
func Fn8901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aa, cu, g, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ab, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, ac, ad, ae, af, ag, ah, ai, aj, ak, t, al int32
	var am, an, ao, ap, R, aq, ar, S, T, U, as, o, y, z, at, A int32
	var V, bb, au, bc, bd, av, be, cv, cw, B, aw, C, D, bf, ax, bg int32
	var bh, ay, bi, cx, cy, bj, bk, bl, bm, bn, bo, bp, bq, e, h, p int32
	var u, q, az, E, F, G, br, bs, bt, aA, bu, aB, bv, cz, cA, r int32
	var v, f, i, s, bw, bx, by, aC, bz, W, bA, bB, cB, bC, bD, bE int32
	var c, cC, bF, bG, bH, d, aD, bI, cD, bJ, cE, cF, cG, H, I, bK int32
	var w, bL, l, bM, bN, aE, bO, bP, aF, bQ, bR, cH, bS, cI, cJ, aG int32
	var bT, bU, bV, cK, bW, cL, cM, J, bX, j, bY, bZ, cN, aH, aI, aJ int32
	var b0, b1, b2, aK, b3, cO, cP, cQ, K, b4, aL, aM, b5, cR, b6, cS int32
	var cT, cU, L, N, b7, x, b8, n, b9, ca, aN, cb, cc, aO, cd, ce int32
	var cV, cf, cW, cX, aP, cg, ch, ci, cY, cj, cZ, c0, O, ck, k, cl int32
	var cm, c1, aQ, aR, aS, cn, co, cp, aT, cq, c2, c3, c4, P, cr, cs int32
	var c5, c6, Q, c7, c8, X, Y, Z, ct int32
	_, _ = cB, cC
	aa = 0
	cu = m.G0
	g = cu - 192
	m.G0 = g
	if l5 != 0 {
		goto y
	}
z:
	if l3 != -1 {
		goto A
	}
	aV = 0
B:
	if l1 != -1 {
		goto C
	}
	aW = 0
D:
	aX = l4 & 4096
	aY = 8
	aZ = g + 160 | aY
	a0 = 0
	a1 = -1
	a2 = l0
	ab = l2
	a3 = l0
	a4 = aa
	a5 = aW
	a6 = aV
	a7 = l0
	a8 = l2
	a9 = aa
	ba = aa
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab
	ad = a0
	ae = a1
	af = a2
	ag = ab
	ah = a3
	ai = a4
	aj = a5
	ak = a6
	t = a7
	al = a8
	am = a9
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = ac
	ao = ad
	ap = ae
	R = af
	aq = -1
	ar = ag
	S = ah
	T = ai
	U = aj
	as = ak
	o = al
	y = am
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= ap {
		e = ap
		h = R
		p = S
		u = T
		q = U
		goto n
	}
	if aX != 0 {
		goto G
	}
	B = R
	aw = S
	C = T
	D = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != D {
		goto I
	}
J:
	if C == 0 {
		bo = B
		bp = aw
		bq = D
		goto q
	}
	ax = aZ + C*12
	bg = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	ay = ax - 12
	bi = *(*int32)(unsafe.Add(a, uint32(ax-20)))
	if bi == 0 {
		ax = ay
		bg = bh
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = cx
	aw = bi
	C = bh
	D = cy
	goto H
y:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = aU
	*(*int32)(unsafe.Add(a, uint32(l6))) = aU
	goto z
A:
	aV = l2 + l3<<1
	goto B
C:
	aW = l0 + l1<<1
	goto D
e:
	if l5 != 0 {
		goto L
	}
M:
	m.G0 = g + 192
	m.StepsLeft = b
	return Z
N:
	cs = 55296
	if base.B2i32(l4&32768 == 0)|base.B2i32(uint32(e) < uint32(cs))|base.B2i32(uint32(f) < uint32(cs)) != 0 {
		X = e
		Y = f
		goto o
	}
	if base.B2i32(h == q)|base.B2i32(56319 < uint32(e)) == 0 {
		goto O
	}
P:
	if base.B2i32(p == h-2)|base.B2i32(e&2147482624 != 56320) == 0 {
		goto Q
	}
R:
	Q = e - 10240
r:
	if base.B2i32(i == s)|base.B2i32(56319 < uint32(f)) == 0 {
		goto S
	}
T:
	if base.B2i32(r == i-2)|base.B2i32(f&2147482624 != 56320) == 0 {
		goto U
	}
V:
	X = Q
	Y = f - 10240
o:
	Z = X - Y
	goto e
W:
	if v != 0 {
		goto s
	}
	aM = g + 188
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = b5
	if uint32(d) <= 55295 {
		goto X
	}
	if uint32(d) <= 65535 {
		goto Y
	}
	if 1114111 < uint32(d) {
		L = 3596
		goto f
	}
	if 919551 < uint32(d) {
		L = 13540
		goto f
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[67]))))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cT<<1)+uint32(_consts[68]))))
	L = d&31 + cU<<2
f:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[68]))))
	if N&8 == 0 {
		goto Z
	}
	b7 = int32(uint32(N)>>3) & 8190
	x = b7 + 25593970
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(b7)+uint32(_consts[69]))))
	n = b8 & 65535
	if b8 < 0 {
		goto aa
	}
	if n&128 == 0 {
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n&127)+uint32(_consts[70]))))
	ca = 2
	if n&256 != 0 {
		goto ab
	}
	aN = x + b9<<1
ac:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	cc = int32(uint32(cb)>>4) & 15
	if cc == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + cb&15<<1 + 2
	k = cc
a:
	if k < 0 {
		goto s
	}
	if f&2147481600 != 55296 {
		aQ = e
		aR = h
		aS = t
		goto t
	}
	if f&1024 == 0 {
		cn = e
		co = h
		cp = t
		aT = i + 2
		goto ad
	}
	cl = h - 4
	if uint32(cl) < uint32(p) {
		aQ = e
		aR = h
		aS = t
		goto t
	}
	cm = 2
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	aQ = c1
	aR = h - cm
	aS = t - cm
t:
	cn = aQ
	co = aR
	cp = aS
	aT = i
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = r
	if uint32(k) <= 31 {
		goto ae
	}
	if uint32(k) <= 65535 {
		goto af
	}
	c3 = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(c3)
	c4 = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(c4)
	P = 2
h:
	cr = 1
	a0 = cr
	a1 = cn
	a2 = co
	ab = g
	a3 = p
	a4 = u
	a5 = q
	a6 = g + P<<(uint(cr)%32)
	a7 = cp
	a8 = o
	a9 = y
	ba = aT
	goto E
n:
	if 0 <= aq {
		r = an
		v = ao
		f = aq
		i = ar
		s = as
		goto u
	}
	az = an
	E = ao
	F = ar
	G = as
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != G {
		goto ah
	}
ai:
	if E != 0 {
		goto aj
	}
	r = az
	v = 0
	f = -1
	i = F
	s = G
u:
	if e == f {
		goto ak
	}
	if e < 0 {
		Z = -1
		goto e
	}
	if f < 0 {
		Z = 1
		goto e
	}
	cB = base.B2i32(e&2147481600 != 55296)
	if e&2147481600 != 55296 {
		c = e
		goto c
	}
	if e&1024 == 0 {
		goto al
	}
	bD = h - 4
	if uint32(bD) < uint32(p) {
		c = e
		goto c
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if bE&64512 != 55296 {
		c = e
		goto c
	}
	c = e + bE<<10 - 56613888
c:
	cC = base.B2i32(f&2147481600 != 55296)
	if f&2147481600 != 55296 {
		d = f
		goto d
	}
	if f&1024 == 0 {
		goto am
	}
	bG = i - 4
	if uint32(bG) < uint32(r) {
		d = f
		goto d
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if bH&64512 != 55296 {
		d = f
		goto d
	}
	d = f + bH<<10 - 56613888
d:
	if u != 0 {
		goto v
	}
	aD = g + 188
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = bI
	if uint32(c) <= 55295 {
		goto an
	}
	if uint32(c) <= 65535 {
		goto ao
	}
	if 1114111 < uint32(c) {
		H = 3596
		goto i
	}
	if 919551 < uint32(c) {
		H = 13540
		goto i
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[67]))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+cF<<1)+uint32(_consts[68]))))
	H = c&31 + cG<<2
i:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[68]))))
	if I&8 == 0 {
		goto ap
	}
	bK = int32(uint32(I)>>3) & 8190
	w = bK + 25593970
	bL = int32(*(*int16)(unsafe.Add(a, uint32(bK)+uint32(_consts[69]))))
	l = bL & 65535
	if bL < 0 {
		goto aq
	}
	if l&128 == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l&127)+uint32(_consts[70]))))
	bN = 2
	if l&256 != 0 {
		goto ar
	}
	aE = w + bM<<1
as:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	bP = int32(uint32(bO)>>4) & 15
	if bP == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + bO&15<<1 + 2
	j = bP
b:
	if j < 0 {
		goto v
	}
	if e&2147481600 != 55296 {
		aH = f
		aI = i
		aJ = o
		goto w
	}
	if e&1024 == 0 {
		b0 = f
		b1 = i
		b2 = o
		aK = h + 2
		goto at
	}
	bY = i - 4
	if uint32(bY) < uint32(r) {
		aH = f
		aI = i
		aJ = o
		goto w
	}
	bZ = 2
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	aH = cN
	aI = i - bZ
	aJ = o - bZ
w:
	b0 = aH
	b1 = aI
	b2 = aJ
	aK = h
at:
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = p
	if uint32(j) <= 31 {
		goto au
	}
	if uint32(j) <= 65535 {
		goto av
	}
	cP = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(g)+66)) = uint16(cP)
	cQ = int32(uint32(j)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(g)+64)) = uint16(cQ)
	K = 2
k:
	b4 = 1
	aL = g - -64
	an = r
	ao = v
	ap = -1
	R = aL
	aq = b0
	ar = b1
	S = aL
	T = b4
	U = aL + K<<(uint(b4)%32)
	as = s
	o = b2
	y = aK
	goto F
q:
	e = -1
	h = bo
	p = bp
	u = 0
	q = bq
	goto n
x:
	e = bj & 65535
	h = bk + 2
	p = bl
	u = bm
	q = bn
	goto n
G:
	z = R
	at = S
	A = T
	V = U
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != V {
		goto ax
	}
ay:
	if A == 0 {
		bo = z
		bp = at
		bq = V
		goto q
	}
	au = aZ + A*12
	bc = A
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = bc - 1
	av = au - 12
	be = *(*int32)(unsafe.Add(a, uint32(au-20)))
	if be == 0 {
		au = av
		bc = bd
		goto az
	}
	cv = *(*int32)(unsafe.Add(a, uint32(av-4)))
	cw = *(*int32)(unsafe.Add(a, uint32(av)))
	z = cv
	at = be
	A = bd
	V = cw
	goto aw
ax:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bb != 0 {
		bj = bb
		bk = z
		bl = at
		bm = A
		bn = V
		goto x
	}
	goto ay
I:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if D|bf != 0 {
		bj = bf
		bk = B
		bl = aw
		bm = C
		bn = D
		goto x
	}
	goto J
aA:
	r = az
	v = E
	f = br
	i = F + 2
	s = G
	goto u
ah:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	bs = 0
	if br|base.B2i32(aX == bs)&base.B2i32(G != bs) != 0 {
		goto aA
	}
	goto ai
aj:
	bt = E
	aA = g + 128 | aY + E*12
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt - 1
	aB = aA - 12
	bv = *(*int32)(unsafe.Add(a, uint32(aA-20)))
	if bv == 0 {
		bt = bu
		aA = aB
		goto aB
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	cA = *(*int32)(unsafe.Add(a, uint32(aB)))
	az = bv
	E = bu
	F = cz
	G = cA
	goto ag
ak:
	bw = 0
	if e < bw {
		Z = bw
		goto e
	}
	bx = -1
	if h == q {
		goto aC
	}
	by = 0
aD:
	if u != 0 {
		goto aE
	}
	aC = h
aF:
	if aC == 0 {
		ac = r
		ad = v
		ae = bx
		af = h
		ag = i
		ah = p
		ai = u
		aj = q
		ak = s
		al = o
		am = y
		goto p
	}
	if i == s {
		goto aG
	}
	bz = 0
aH:
	if v != 0 {
		goto aI
	}
	W = i
aJ:
	if W != 0 {
		goto aK
	}
	bA = t
aL:
	if W != 0 {
		goto aM
	}
	bB = o
aN:
	ac = r
	ad = v
	ae = bx
	af = h
	ag = i
	ah = p
	ai = u
	aj = q
	ak = s
	t = bA
	al = bB
	am = y
	goto p
aC:
	by = y
	goto aD
aE:
	aC = by
	goto aF
aG:
	bz = ba
	goto aH
aI:
	W = bz
	goto aJ
aK:
	bA = aC
	goto aL
aM:
	bB = W
	goto aN
al:
	if h == q {
		c = e
		goto c
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bC&64512 != 56320 {
		c = e
		goto c
	}
	c = e<<10 + bC - 56613888
	goto c
am:
	if i == s {
		d = f
		goto d
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bF&64512 != 56320 {
		d = f
		goto d
	}
	d = f<<10 + bF - 56613888
	goto d
v:
	goto W
aO:
	j = c ^ -1
	goto b
l:
	if c == J {
		goto aP
	}
	bX = bI
aQ:
	j = bX ^ J
	goto b
an:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[68]))))
	H = c&31 + cD<<2
	goto i
ao:
	if uint32(c) < 56320 {
		goto aR
	}
	bJ = 0
aS:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bJ)+uint32(_consts[68]))))
	H = c&31 + cE<<2
	goto i
aR:
	bJ = 640
	goto aS
ap:
	if I&2 == 0 {
		J = c
		goto l
	}
	J = c + base.I32_extend16_s(I)>>7
	goto l
j:
	if l&512 != 0 {
		goto aT
	}
	aF = 0
	if base.B2i32(I&2 == aF)|base.B2i32(l&16 == aF) == aF {
		goto aU
	}
	if l&2 != 0 {
		goto aV
	}
	if l&1 == 0 {
		goto aO
	}
	bU = 0
aW:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bU)%32))^int64(int32(-1)))&l)+uint32(_consts[70]))))
	if l&256 == 0 {
		goto aX
	}
	bW = w + bV<<2
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+2)))
	J = cL<<16 | cM
	goto l
aq:
	if l4&7 == 0 {
		goto aY
	}
	if c == 73 {
		goto aZ
	}
	if c != 304 {
		goto j
	}
	j = 105
	goto b
aY:
	if c == 73 {
		goto a0
	}
	if c != 304 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 25592320
	j = 2
	goto b
a0:
	j = 105
	goto b
aZ:
	j = 305
	goto b
ar:
	aE = w + bM<<(uint(bN)%32) + bN
	goto as
aT:
	j = c ^ -1
	goto b
aU:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[70]))))
	bR = 0
	if l&256 == bR {
		goto a1
	}
	bS = w + bQ<<2
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+2)))
	aG = cI<<16 | cJ
a2:
	if l&1024 != 0 {
		goto a3
	}
	bT = aG
a4:
	j = c + bT
	goto b
a1:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(w+bQ<<1))))
	aG = cH
	goto a2
a3:
	bT = bR - aG
	goto a4
aV:
	bU = 1
	goto aW
aX:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(w+bV<<1))))
	J = cK
	goto l
aP:
	bX = -1
	goto aQ
au:
	if j == 0 {
		goto a5
	}
	b3 = j << 1
	if b3 == 0 {
		K = j
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+188))
	base.MemoryCopy(m, g - -64, cO, b3)
	K = j
	goto k
a5:
	K = 0
	goto k
av:
	*(*uint16)(unsafe.Add(a, uint32(g)+64)) = uint16(j)
	K = 1
	goto k
s:
	goto N
a6:
	k = d ^ -1
	goto a
m:
	if d == O {
		goto a7
	}
	ck = b5
a8:
	k = ck ^ O
	goto a
X:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[68]))))
	L = d&31 + cR<<2
	goto f
Y:
	if uint32(d) < 56320 {
		goto a9
	}
	b6 = 0
ba:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+b6)+uint32(_consts[68]))))
	L = d&31 + cS<<2
	goto f
a9:
	b6 = 640
	goto ba
Z:
	if N&2 == 0 {
		O = d
		goto m
	}
	O = d + base.I32_extend16_s(N)>>7
	goto m
g:
	if n&512 != 0 {
		goto bb
	}
	aO = 0
	if base.B2i32(N&2 == aO)|base.B2i32(n&16 == aO) == aO {
		goto bc
	}
	if n&2 != 0 {
		goto bd
	}
	if n&1 == 0 {
		goto a6
	}
	ch = 0
be:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ch)%32))^int64(int32(-1)))&n)+uint32(_consts[70]))))
	if n&256 == 0 {
		goto bf
	}
	cj = x + ci<<2
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+2)))
	O = cZ<<16 | c0
	goto m
aa:
	if l4&7 == 0 {
		goto bg
	}
	if d == 73 {
		goto bh
	}
	if d != 304 {
		goto g
	}
	k = 105
	goto a
bg:
	if d == 73 {
		goto bi
	}
	if d != 304 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 25592320
	k = 2
	goto a
bi:
	k = 105
	goto a
bh:
	k = 305
	goto a
ab:
	aN = x + b9<<(uint(ca)%32) + ca
	goto ac
bb:
	k = d ^ -1
	goto a
bc:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[70]))))
	ce = 0
	if n&256 == ce {
		goto bj
	}
	cf = x + cd<<2
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+2)))
	aP = cW<<16 | cX
bk:
	if n&1024 != 0 {
		goto bl
	}
	cg = aP
bm:
	k = d + cg
	goto a
bj:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(x+cd<<1))))
	aP = cV
	goto bk
bl:
	cg = ce - aP
	goto bm
bd:
	ch = 1
	goto be
bf:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(x+ci<<1))))
	O = cY
	goto m
a7:
	ck = -1
	goto a8
ae:
	if k == 0 {
		goto bn
	}
	cq = k << 1
	if cq == 0 {
		P = k
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	base.MemoryCopy(m, g, c2, cq)
	P = k
	goto h
bn:
	P = 0
	goto h
af:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(k)
	P = 1
	goto h
O:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if c5&64512 == 56320 {
		Q = e
		goto r
	}
	goto P
Q:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	if c6&64512 == 55296 {
		Q = e
		goto r
	}
	goto R
S:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if c7&64512 == 56320 {
		X = Q
		Y = f
		goto o
	}
	goto T
U:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(i-4))))
	if c8&64512 == 55296 {
		X = Q
		Y = f
		goto o
	}
	goto V
L:
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = (t - l0) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = (o - l2) >> (uint(ct) % 32)
	goto M
}
func Fn9200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, fl, cc, fm, fn, fo, fp, fq, e, f, cd, fr, ce, fs, ap, aq int32
	var ft, ar, cf, fu, cg, fv, ch, ci, as, at, au, cj, ck, cl, av, cm int32
	var aw, cn, fw, fx, fy, h, fz, d, q, fA, c, co, fB, fC, cp, fD int32
	var ax, fE, ay, cq, fF, cr, az, cs, ct, fG, aA, y, cu, fH, fI, cv int32
	var aB, cw, aC, r, s, aD, aE, cx, z, fJ, cy, fK, fL, aF, t, u int32
	var cz, fM, aG, cA, A, cB, cC, fN, fO, cD, cE, g, v, w, aH, cF int32
	var fP, fQ, fR, cG, fS, aI, cH, fT, aJ, aK, fU, aL, cI, fV, cJ, fW int32
	var cK, cL, aM, aN, aO, cM, cN, cO, aP, cP, aQ, i, j, cQ, cR, cS int32
	var fX, cT, fY, aR, aS, fZ, aT, cU, f0, cV, f1, cW, f2, B, k, l int32
	var cX, cY, cZ, f3, c0, f4, aU, aV, f5, aW, c1, f6, c2, f7, c3, f8 int32
	var C, n, o, c4, c5, c6, f9, c7, ga, aX, aY, gb, aZ, c8, gc, c9 int32
	var gd, da, ge, D, db, dc, dd, de, gf, gg, df, dg, a0, gh, gi, dh int32
	var di, a1, gj, dj, a2, E, dk, dl, gk, dm, gl, a3, a4, gm, a5, dn int32
	var gn, do, gp, dp, gq, F, dq, a6, G, dr, ds, gr, dt, gs, a7, a8 int32
	var gt, a9, du, gu, dv, gv, dw, gw, H, gx, gy, dx, ba, I, dy, dz int32
	var gz, dA, gA, bb, bc, gB, bd, dB, gC, dC, gD, dD, gE, J, dE, be int32
	var K, dF, dG, gF, dH, gG, bf, bg, gH, bh, dI, gI, dJ, gJ, dK, gK int32
	var L, gL, gM, dL, bi, N, dM, dN, gN, dO, gO, bj, bk, gP, bl, dP int32
	var gQ, dQ, gR, dR, gS, O, dS, bm, P, dT, dU, gT, dV, gU, bn, bo int32
	var gV, bp, dW, gW, dX, gX, dY, gY, Q, gZ, g0, dZ, bq, R, d0, d1 int32
	var g1, d2, g2, br, bs, g3, bt, d3, g4, d4, g5, d5, g6, S, d6, bu int32
	var T, d7, d8, g7, d9, g8, bv, bw, g9, bx, ea, ha, eb, hb, ec, hc int32
	var U, hd, he, ed, by, V, ee, ef, hf, eg, hg, bz, bA, hh, bB, eh int32
	var hi, ei, hj, ej, hk, W, ek, bC, X, el, em, hl, en, hm, bD, bE int32
	var hn, bF, eo, ho, ep, hp, eq, hq, Y, hr, hs, er, bG, Z, es, et int32
	var ht, eu, hu, bH, bI, hv, bJ, ev, hw, ew, hx, ex, hy, aa, ey, bK int32
	var ab, ez, eA, hz, eB, hA, bL, bM, hB, bN, eC, hC, eD, hD, eE, hE int32
	var ac, hF, hG, eF, bO, ad, eG, eH, hH, eI, hI, bP, bQ, hJ, bR, eJ int32
	var hK, eK, hL, eL, hM, ae, eM, bS, af, eN, eO, hN, eP, hO, bT, bU int32
	var hP, bV, eQ, hQ, eR, hR, eS, hS, ag, hT, hU, eT, bW, ah, eU, eV int32
	var hV, eW, hW, bX, bY, hX, bZ, eX, hY, eY, hZ, eZ, h0, ai, e0, b0 int32
	var aj, e1, e2, h1, e3, h2, b1, b2, h3, b3, e4, h4, e5, h5, e6, h6 int32
	var ak, h7, h8, e7, b4, al, e8, e9, h9, fa, ia, b5, b6, ib, b7, fb int32
	var ic, fc, id, fd, ie, am, fe, b8, an, ff, fg, ig, fh, ih, b9, ca int32
	var ii, cb, fi, ij, fj, ik, fk, il, ao, im, in, io, ip, x int32
	p = 0
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = 4
	fm = *(*int32)(unsafe.Add(a, uint32(fl-cc)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo-cc)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if fn != fq {
		goto a
	}
	if l0 == l1 {
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if e != f {
		goto G
	}
	if e == 0 {
		goto H
	}
I:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if cd&1 != 0 {
		goto J
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if ce&1 != 0 {
		v = p
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = base.I32_extend16_s(cd)
	if ap < 0 {
		goto K
	}
	aq = ap >> 5
L:
	ft = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = base.I32_extend16_s(ce)
	if ar < 0 {
		goto M
	}
	cf = ar >> 5
N:
	if aq != cf {
		v = p
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ap&2 != 0 {
		goto O
	}
	cg = fu
P:
	fv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ar&2 != 0 {
		goto Q
	}
	ch = fv
R:
	ci = aq << 1
	as = 0
	if ci == as {
		aw = as
		goto C
	}
	at = cg
	au = ch
	cj = ci
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ck == cl {
		goto T
	}
	aw = ck - cl
C:
	cn = base.B2i32(aw == 0)
U:
	if cn == 0 {
		v = p
		goto d
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fw != fx {
		v = p
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+72))
	h = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+72))
	d = *(*int32)(unsafe.Add(a, uint32(fz)))
	q = 0
	fA = m.G0
	c = fA - 48
	m.G0 = c
	if d == h {
		goto V
	}
	co = 0
	if base.B2i32(h == co)|base.B2i32(d == co) != 0 {
		g = q
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fB != fC {
		g = q
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cp == 0 {
		g = q
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp != fD {
		g = q
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ax != fE {
		g = q
		goto b
	}
	if ax <= 0 {
		g = 1
		goto b
	}
	ay = -1
	cq = p
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	cr = 12
	az = fF + ay*cr + cr
	cs = ay
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = cs + 1
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az + 12
	if fG < 0 {
		az = aA
		cs = ct
		goto X
	}
	y = *(*int32)(unsafe.Add(a, uint32(aA-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	cu = *(*int32)(unsafe.Add(a, uint32(aA-8)))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	m.StepsLeft = b - 1
	fI = m.T0[fH].(func(*base.Module, int32) int32)(m, c+24)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = fI & 2147483647
	cw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = base.I32_rem_s(aB^67108864, cw)
	r = -1
	s = aC
	aD = cw
	aE = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = cv + s*12
	z = *(*int32)(unsafe.Add(a, uint32(cx)))
	if aB == z {
		goto Z
	}
	if 0 <= z {
		t = r
		u = aD
		goto D
	}
	if r < 0 {
		goto aa
	}
	aF = r
ab:
	if z == -2147483647 {
		A = aF
		goto e
	}
	t = aF
	u = aD
D:
	if aE == 0 {
		goto ac
	}
	aG = aE
ad:
	cA = base.I32_rem_s(s+aG, u)
	if cA != aC {
		r = t
		s = cA
		aD = u
		aE = aG
		goto Y
	}
	if 0 <= t {
		A = t
		goto e
	}
	if z != -2147483647 {
		goto ae
	}
	A = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cu
	cB = 12
	cC = *(*int32)(unsafe.Add(a, uint32(cv+A*cB)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cC
	fN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cC
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c+cB, c+8)
	a = m.M
	b = m.StepsLeft
	if fO != 0 {
		goto af
	}
	g = 0
b:
	m.G0 = c + 48
	v = base.B2i32(g != 0)
d:
	if v == 0 {
		goto a
	}
H:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if w != aH {
		goto ag
	}
	if w == 0 {
		goto ah
	}
ai:
	fP = *(*int32)(unsafe.Add(a, uint32(w)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	m.StepsLeft = b - 1
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, w, aH)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		goto a
	}
ah:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+132)))
	if cG&1 != 0 {
		goto aj
	}
	aI = 0
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+132)))
	if cH&1 != 0 {
		x = aI
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aJ = base.I32_extend16_s(cG)
	if aJ < 0 {
		goto ak
	}
	aK = aJ >> 5
al:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	aL = base.I32_extend16_s(cH)
	if aL < 0 {
		goto am
	}
	cI = aL >> 5
an:
	if aK != cI {
		x = aI
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if aJ&2 != 0 {
		goto ao
	}
	cJ = fV
ap:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aL&2 != 0 {
		goto aq
	}
	cK = fW
ar:
	cL = aK << 1
	aM = 0
	if cL == aM {
		aQ = aM
		goto E
	}
	aN = cJ
	aO = cK
	cM = cL
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cN == cO {
		goto at
	}
	aQ = cN - cO
E:
	if aQ != 0 {
		x = aI
		goto c
	}
au:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if i != j {
		goto av
	}
	if i == 0 {
		goto aw
	}
ax:
	cR = 0
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cS&1 != 0 {
		goto ay
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cT&1 != 0 {
		B = cR
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = base.I32_extend16_s(cS)
	if aR < 0 {
		goto az
	}
	aS = aR >> 5
aA:
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = base.I32_extend16_s(cT)
	if aT < 0 {
		goto aB
	}
	cU = aT >> 5
aC:
	if aS != cU {
		B = cR
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aR&2 != 0 {
		goto aD
	}
	cV = f0
aE:
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aT&2 != 0 {
		goto aF
	}
	cW = f1
aG:
	m.StepsLeft = b - 1
	f2 = Fn1011(m, cV, cW, aS<<1)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(f2 == 0)
f:
	if B == 0 {
		goto a
	}
aw:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	if k != l {
		goto aH
	}
	if k == 0 {
		goto aI
	}
aJ:
	cY = 0
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if cZ&1 != 0 {
		goto aK
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if c0&1 != 0 {
		C = cY
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = base.I32_extend16_s(cZ)
	if aU < 0 {
		goto aL
	}
	aV = aU >> 5
aM:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = base.I32_extend16_s(c0)
	if aW < 0 {
		goto aN
	}
	c1 = aW >> 5
aO:
	if aV != c1 {
		C = cY
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aU&2 != 0 {
		goto aP
	}
	c2 = f6
aQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aW&2 != 0 {
		goto aR
	}
	c3 = f7
aS:
	m.StepsLeft = b - 1
	f8 = Fn1011(m, c2, c3, aV<<1)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(f8 == 0)
g:
	if C == 0 {
		goto a
	}
aI:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1388))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+1388))
	if n != o {
		goto aT
	}
	if n == 0 {
		goto aU
	}
aV:
	c5 = 0
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if c6&1 != 0 {
		goto aW
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if c7&1 != 0 {
		D = c5
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = base.I32_extend16_s(c6)
	if aX < 0 {
		goto aX
	}
	aY = aX >> 5
aY:
	gb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = base.I32_extend16_s(c7)
	if aZ < 0 {
		goto aZ
	}
	c8 = aZ >> 5
a0:
	if aY != c8 {
		D = c5
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aX&2 != 0 {
		goto a1
	}
	c9 = gc
a2:
	gd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aZ&2 != 0 {
		goto a3
	}
	da = gd
a4:
	m.StepsLeft = b - 1
	ge = Fn1011(m, c9, da, aY<<1)
	a = m.M
	b = m.StepsLeft
	D = base.B2i32(ge == 0)
h:
	if D == 0 {
		goto a
	}
aU:
	db = 92
	dc = l0 + db
	dd = l1 + db
	de = 8637602
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+4)))
	switch gf {
	case 0:
		a0 = de
		goto i
	case 1:
		goto a5
	case 2:
		goto a6
	default:
	}
a7:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
F:
	m.StepsLeft = b
	return 1
G:
	if e == 0 {
		goto a
	}
	if f != 0 {
		goto I
	}
	goto a
J:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	cn = fr & 1
	goto U
K:
	aq = fs
	goto L
M:
	cf = ft
	goto N
O:
	cg = e + 10
	goto P
Q:
	ch = f + 10
	goto R
T:
	av = 1
	cm = cj - av
	if cm != 0 {
		at = at + av
		au = au + av
		cj = cm
		goto S
	}
	aw = as
	goto C
ae:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	g = 1
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cy
	m.StepsLeft = b - 1
	fK = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	if fK == 0 {
		fL = *(*int32)(unsafe.Add(a, uint32(d)+28))
		t = r
		u = fL
		goto D
	}
	A = s
	goto e
aa:
	aF = s
	goto ab
ac:
	cz = 1
	fM = base.I32_rem_s(aB, u-cz)
	aG = fM + cz
	goto ad
af:
	cD = 1
	cE = cq + cD
	if cE == ax {
		g = cD
		goto b
	}
	ay = ct
	cq = cE
	goto W
ag:
	cF = 0
	if base.B2i32(w == cF)|base.B2i32(aH == cF) != 0 {
		goto a
	}
	goto ai
c:
	m.StepsLeft = b
	return x
aj:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+132)))
	if fS&1 == 0 {
		goto a
	}
	goto au
ak:
	aK = fT
	goto al
am:
	cI = fU
	goto an
ao:
	cJ = l0 + 134
	goto ap
aq:
	cK = l1 + 134
	goto ar
at:
	aP = 1
	cP = cM - aP
	if cP != 0 {
		aN = aN + aP
		aO = aO + aP
		cM = cP
		goto as
	}
	aQ = aM
	goto E
av:
	cQ = 0
	if base.B2i32(i == cQ)|base.B2i32(j == cQ) != 0 {
		goto a
	}
	goto ax
ay:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	B = fX & 1
	goto f
az:
	aS = fY
	goto aA
aB:
	cU = fZ
	goto aC
aD:
	cV = i + 6
	goto aE
aF:
	cW = j + 6
	goto aG
aH:
	cX = 0
	if base.B2i32(k == cX)|base.B2i32(l == cX) != 0 {
		goto a
	}
	goto aJ
aK:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	C = f3 & 1
	goto g
aL:
	aV = f4
	goto aM
aN:
	c1 = f5
	goto aO
aP:
	c2 = k + 6
	goto aQ
aR:
	c3 = l + 6
	goto aS
aT:
	c4 = 0
	if base.B2i32(n == c4)|base.B2i32(o == c4) != 0 {
		goto a
	}
	goto aV
aW:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	D = f9 & 1
	goto h
aX:
	aY = ga
	goto aY
aZ:
	c8 = gb
	goto a0
a1:
	c9 = n + 6
	goto a2
a3:
	da = o + 6
	goto a4
a8:
	if base.B2i32(gj == 0) == 0 {
		goto a
	}
	dj = 192
	a2 = l0 + dj
	E = l1 + dj
	dk = 0
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+4)))
	if dl&1 != 0 {
		goto a9
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if dm&1 != 0 {
		F = dk
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = base.I32_extend16_s(dl)
	if a3 < 0 {
		goto ba
	}
	a4 = a3 >> 5
bb:
	gm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a5 = base.I32_extend16_s(dm)
	if a5 < 0 {
		goto bc
	}
	dn = a5 >> 5
bd:
	if a4 != dn {
		F = dk
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if a3&2 != 0 {
		goto be
	}
	do = gn
bf:
	gp = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if a5&2 != 0 {
		goto bg
	}
	dp = gp
bh:
	m.StepsLeft = b - 1
	gq = Fn1011(m, do, dp, a4<<1)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(gq == 0)
j:
	if F == 0 {
		goto a
	}
	dq = 256
	a6 = l0 + dq
	G = l1 + dq
	dr = 0
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	if ds&1 != 0 {
		goto bi
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if dt&1 != 0 {
		H = dr
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	a7 = base.I32_extend16_s(ds)
	if a7 < 0 {
		goto bj
	}
	a8 = a7 >> 5
bk:
	gt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a9 = base.I32_extend16_s(dt)
	if a9 < 0 {
		goto bl
	}
	du = a9 >> 5
bm:
	if a8 != du {
		H = dr
		goto k
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if a7&2 != 0 {
		goto bn
	}
	dv = gu
bo:
	gv = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if a9&2 != 0 {
		goto bp
	}
	dw = gv
bq:
	m.StepsLeft = b - 1
	gw = Fn1011(m, dv, dw, a8<<1)
	a = m.M
	b = m.StepsLeft
	H = base.B2i32(gw == 0)
k:
	if H == 0 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+320)))
	if gx != gy {
		goto a
	}
	dx = 324
	ba = l0 + dx
	I = l1 + dx
	dy = 0
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+4)))
	if dz&1 != 0 {
		goto br
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if dA&1 != 0 {
		J = dy
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bb = base.I32_extend16_s(dz)
	if bb < 0 {
		goto bs
	}
	bc = bb >> 5
bt:
	gB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bd = base.I32_extend16_s(dA)
	if bd < 0 {
		goto bu
	}
	dB = bd >> 5
bv:
	if bc != dB {
		J = dy
		goto l
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if bb&2 != 0 {
		goto bw
	}
	dC = gC
bx:
	gD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bd&2 != 0 {
		goto by
	}
	dD = gD
bz:
	m.StepsLeft = b - 1
	gE = Fn1011(m, dC, dD, bc<<1)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(gE == 0)
l:
	if J == 0 {
		goto a
	}
	dE = 388
	be = l0 + dE
	K = l1 + dE
	dF = 0
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	if dG&1 != 0 {
		goto bA
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if dH&1 != 0 {
		L = dF
		goto m
	}
	gG = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = base.I32_extend16_s(dG)
	if bf < 0 {
		goto bB
	}
	bg = bf >> 5
bC:
	gH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bh = base.I32_extend16_s(dH)
	if bh < 0 {
		goto bD
	}
	dI = bh >> 5
bE:
	if bg != dI {
		L = dF
		goto m
	}
	gI = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if bf&2 != 0 {
		goto bF
	}
	dJ = gI
bG:
	gJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bh&2 != 0 {
		goto bH
	}
	dK = gJ
bI:
	m.StepsLeft = b - 1
	gK = Fn1011(m, dJ, dK, bg<<1)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(gK == 0)
m:
	if L == 0 {
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+452)))
	if gL != gM {
		goto a
	}
	dL = 456
	bi = l0 + dL
	N = l1 + dL
	dM = 0
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+4)))
	if dN&1 != 0 {
		goto bJ
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if dO&1 != 0 {
		O = dM
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bj = base.I32_extend16_s(dN)
	if bj < 0 {
		goto bK
	}
	bk = bj >> 5
bL:
	gP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bl = base.I32_extend16_s(dO)
	if bl < 0 {
		goto bM
	}
	dP = bl >> 5
bN:
	if bk != dP {
		O = dM
		goto n
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if bj&2 != 0 {
		goto bO
	}
	dQ = gQ
bP:
	gR = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bl&2 != 0 {
		goto bQ
	}
	dR = gR
bR:
	m.StepsLeft = b - 1
	gS = Fn1011(m, dQ, dR, bk<<1)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(gS == 0)
n:
	if O == 0 {
		goto a
	}
	dS = 520
	bm = l0 + dS
	P = l1 + dS
	dT = 0
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+4)))
	if dU&1 != 0 {
		goto bS
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if dV&1 != 0 {
		Q = dT
		goto o
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = base.I32_extend16_s(dU)
	if bn < 0 {
		goto bT
	}
	bo = bn >> 5
bU:
	gV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bp = base.I32_extend16_s(dV)
	if bp < 0 {
		goto bV
	}
	dW = bp >> 5
bW:
	if bo != dW {
		Q = dT
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if bn&2 != 0 {
		goto bX
	}
	dX = gW
bY:
	gX = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bp&2 != 0 {
		goto bZ
	}
	dY = gX
b0:
	m.StepsLeft = b - 1
	gY = Fn1011(m, dX, dY, bo<<1)
	a = m.M
	b = m.StepsLeft
	Q = base.B2i32(gY == 0)
o:
	if Q == 0 {
		goto a
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+584)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+584)))
	if gZ != g0 {
		goto a
	}
	dZ = 588
	bq = l0 + dZ
	R = l1 + dZ
	d0 = 0
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+4)))
	if d1&1 != 0 {
		goto b1
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if d2&1 != 0 {
		S = d0
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	br = base.I32_extend16_s(d1)
	if br < 0 {
		goto b2
	}
	bs = br >> 5
b3:
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bt = base.I32_extend16_s(d2)
	if bt < 0 {
		goto b4
	}
	d3 = bt >> 5
b5:
	if bs != d3 {
		S = d0
		goto p
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if br&2 != 0 {
		goto b6
	}
	d4 = g4
b7:
	g5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if bt&2 != 0 {
		goto b8
	}
	d5 = g5
b9:
	m.StepsLeft = b - 1
	g6 = Fn1011(m, d4, d5, bs<<1)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(g6 == 0)
p:
	if S == 0 {
		goto a
	}
	d6 = 652
	bu = l0 + d6
	T = l1 + d6
	d7 = 0
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+4)))
	if d8&1 != 0 {
		goto ca
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if d9&1 != 0 {
		U = d7
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = base.I32_extend16_s(d8)
	if bv < 0 {
		goto cb
	}
	bw = bv >> 5
cc:
	g9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bx = base.I32_extend16_s(d9)
	if bx < 0 {
		goto cd
	}
	ea = bx >> 5
ce:
	if bw != ea {
		U = d7
		goto q
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if bv&2 != 0 {
		goto cf
	}
	eb = ha
cg:
	hb = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if bx&2 != 0 {
		goto ch
	}
	ec = hb
ci:
	m.StepsLeft = b - 1
	hc = Fn1011(m, eb, ec, bw<<1)
	a = m.M
	b = m.StepsLeft
	U = base.B2i32(hc == 0)
q:
	if U == 0 {
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+716)))
	if hd != he {
		goto a
	}
	ed = 720
	by = l0 + ed
	V = l1 + ed
	ee = 0
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(by)+4)))
	if ef&1 != 0 {
		goto cj
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if eg&1 != 0 {
		W = ee
		goto r
	}
	hg = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = base.I32_extend16_s(ef)
	if bz < 0 {
		goto ck
	}
	bA = bz >> 5
cl:
	hh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bB = base.I32_extend16_s(eg)
	if bB < 0 {
		goto cm
	}
	eh = bB >> 5
cn:
	if bA != eh {
		W = ee
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if bz&2 != 0 {
		goto co
	}
	ei = hi
cp:
	hj = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if bB&2 != 0 {
		goto cq
	}
	ej = hj
cr:
	m.StepsLeft = b - 1
	hk = Fn1011(m, ei, ej, bA<<1)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(hk == 0)
r:
	if W == 0 {
		goto a
	}
	ek = 784
	bC = l0 + ek
	X = l1 + ek
	el = 0
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
	if em&1 != 0 {
		goto cs
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if en&1 != 0 {
		Y = el
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bD = base.I32_extend16_s(em)
	if bD < 0 {
		goto ct
	}
	bE = bD >> 5
cu:
	hn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bF = base.I32_extend16_s(en)
	if bF < 0 {
		goto cv
	}
	eo = bF >> 5
cw:
	if bE != eo {
		Y = el
		goto s
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if bD&2 != 0 {
		goto cx
	}
	ep = ho
cy:
	hp = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if bF&2 != 0 {
		goto cz
	}
	eq = hp
cA:
	m.StepsLeft = b - 1
	hq = Fn1011(m, ep, eq, bE<<1)
	a = m.M
	b = m.StepsLeft
	Y = base.B2i32(hq == 0)
s:
	if Y == 0 {
		goto a
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+848)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+848)))
	if hr != hs {
		goto a
	}
	er = 852
	bG = l0 + er
	Z = l1 + er
	es = 0
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+4)))
	if et&1 != 0 {
		goto cB
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if eu&1 != 0 {
		aa = es
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = base.I32_extend16_s(et)
	if bH < 0 {
		goto cC
	}
	bI = bH >> 5
cD:
	hv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bJ = base.I32_extend16_s(eu)
	if bJ < 0 {
		goto cE
	}
	ev = bJ >> 5
cF:
	if bI != ev {
		aa = es
		goto t
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if bH&2 != 0 {
		goto cG
	}
	ew = hw
cH:
	hx = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if bJ&2 != 0 {
		goto cI
	}
	ex = hx
cJ:
	m.StepsLeft = b - 1
	hy = Fn1011(m, ew, ex, bI<<1)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(hy == 0)
t:
	if aa == 0 {
		goto a
	}
	ey = 916
	bK = l0 + ey
	ab = l1 + ey
	ez = 0
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+4)))
	if eA&1 != 0 {
		goto cK
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	if eB&1 != 0 {
		ac = ez
		goto u
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bL = base.I32_extend16_s(eA)
	if bL < 0 {
		goto cL
	}
	bM = bL >> 5
cM:
	hB = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bN = base.I32_extend16_s(eB)
	if bN < 0 {
		goto cN
	}
	eC = bN >> 5
cO:
	if bM != eC {
		ac = ez
		goto u
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if bL&2 != 0 {
		goto cP
	}
	eD = hC
cQ:
	hD = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bN&2 != 0 {
		goto cR
	}
	eE = hD
cS:
	m.StepsLeft = b - 1
	hE = Fn1011(m, eD, eE, bM<<1)
	a = m.M
	b = m.StepsLeft
	ac = base.B2i32(hE == 0)
u:
	if ac == 0 {
		goto a
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+980)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+980)))
	if hF != hG {
		goto a
	}
	eF = 984
	bO = l0 + eF
	ad = l1 + eF
	eG = 0
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+4)))
	if eH&1 != 0 {
		goto cT
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	if eI&1 != 0 {
		ae = eG
		goto v
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = base.I32_extend16_s(eH)
	if bP < 0 {
		goto cU
	}
	bQ = bP >> 5
cV:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bR = base.I32_extend16_s(eI)
	if bR < 0 {
		goto cW
	}
	eJ = bR >> 5
cX:
	if bQ != eJ {
		ae = eG
		goto v
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if bP&2 != 0 {
		goto cY
	}
	eK = hK
cZ:
	hL = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bR&2 != 0 {
		goto c0
	}
	eL = hL
c1:
	m.StepsLeft = b - 1
	hM = Fn1011(m, eK, eL, bQ<<1)
	a = m.M
	b = m.StepsLeft
	ae = base.B2i32(hM == 0)
v:
	if ae == 0 {
		goto a
	}
	eM = 1048
	bS = l0 + eM
	af = l1 + eM
	eN = 0
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+4)))
	if eO&1 != 0 {
		goto c2
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if eP&1 != 0 {
		ag = eN
		goto w
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	bT = base.I32_extend16_s(eO)
	if bT < 0 {
		goto c3
	}
	bU = bT >> 5
c4:
	hP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bV = base.I32_extend16_s(eP)
	if bV < 0 {
		goto c5
	}
	eQ = bV >> 5
c6:
	if bU != eQ {
		ag = eN
		goto w
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if bT&2 != 0 {
		goto c7
	}
	eR = hQ
c8:
	hR = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if bV&2 != 0 {
		goto c9
	}
	eS = hR
da:
	m.StepsLeft = b - 1
	hS = Fn1011(m, eR, eS, bU<<1)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(hS == 0)
w:
	if ag == 0 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1112)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1112)))
	if hT != hU {
		goto a
	}
	eT = 1116
	bW = l0 + eT
	ah = l1 + eT
	eU = 0
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+4)))
	if eV&1 != 0 {
		goto db
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+4)))
	if eW&1 != 0 {
		ai = eU
		goto x
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	bX = base.I32_extend16_s(eV)
	if bX < 0 {
		goto dc
	}
	bY = bX >> 5
dd:
	hX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bZ = base.I32_extend16_s(eW)
	if bZ < 0 {
		goto de
	}
	eX = bZ >> 5
df:
	if bY != eX {
		ai = eU
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if bX&2 != 0 {
		goto dg
	}
	eY = hY
dh:
	hZ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if bZ&2 != 0 {
		goto di
	}
	eZ = hZ
dj:
	m.StepsLeft = b - 1
	h0 = Fn1011(m, eY, eZ, bY<<1)
	a = m.M
	b = m.StepsLeft
	ai = base.B2i32(h0 == 0)
x:
	if ai == 0 {
		goto a
	}
	e0 = 1180
	b0 = l0 + e0
	aj = l1 + e0
	e1 = 0
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+4)))
	if e2&1 != 0 {
		goto dk
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if e3&1 != 0 {
		ak = e1
		goto y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = base.I32_extend16_s(e2)
	if b1 < 0 {
		goto dl
	}
	b2 = b1 >> 5
dm:
	h3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b3 = base.I32_extend16_s(e3)
	if b3 < 0 {
		goto dn
	}
	e4 = b3 >> 5
do:
	if b2 != e4 {
		ak = e1
		goto y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b1&2 != 0 {
		goto dp
	}
	e5 = h4
dq:
	h5 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if b3&2 != 0 {
		goto dr
	}
	e6 = h5
ds:
	m.StepsLeft = b - 1
	h6 = Fn1011(m, e5, e6, b2<<1)
	a = m.M
	b = m.StepsLeft
	ak = base.B2i32(h6 == 0)
y:
	if ak == 0 {
		goto a
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1244)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1244)))
	if h7 != h8 {
		goto a
	}
	e7 = 1248
	b4 = l0 + e7
	al = l1 + e7
	e8 = 0
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+4)))
	if e9&1 != 0 {
		goto dt
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	if fa&1 != 0 {
		am = e8
		goto z
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b5 = base.I32_extend16_s(e9)
	if b5 < 0 {
		goto du
	}
	b6 = b5 >> 5
dv:
	ib = *(*int32)(unsafe.Add(a, uint32(al)+8))
	b7 = base.I32_extend16_s(fa)
	if b7 < 0 {
		goto dw
	}
	fb = b7 >> 5
dx:
	if b6 != fb {
		am = e8
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if b5&2 != 0 {
		goto dy
	}
	fc = ic
dz:
	id = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if b7&2 != 0 {
		goto dA
	}
	fd = id
dB:
	m.StepsLeft = b - 1
	ie = Fn1011(m, fc, fd, b6<<1)
	a = m.M
	b = m.StepsLeft
	am = base.B2i32(ie == 0)
z:
	if am == 0 {
		goto a
	}
	fe = 1312
	b8 = l0 + fe
	an = l1 + fe
	ff = 0
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+4)))
	if fg&1 != 0 {
		goto dC
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	if fh&1 != 0 {
		ao = ff
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = base.I32_extend16_s(fg)
	if b9 < 0 {
		goto dD
	}
	ca = b9 >> 5
dE:
	ii = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cb = base.I32_extend16_s(fh)
	if cb < 0 {
		goto dF
	}
	fi = cb >> 5
dG:
	if ca != fi {
		ao = ff
		goto A
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if b9&2 != 0 {
		goto dH
	}
	fj = ij
dI:
	ik = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if cb&2 != 0 {
		goto dJ
	}
	fk = ik
dK:
	m.StepsLeft = b - 1
	il = Fn1011(m, fj, fk, ca<<1)
	a = m.M
	b = m.StepsLeft
	ao = base.B2i32(il == 0)
A:
	if ao == 0 {
		goto a
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1376)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1376)))
	if im != in {
		x = 0
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
	ip = *(*int32)(unsafe.Add(a, uint32(l1)+1392))
	x = base.B2i32(io == ip)
	goto c
B:
	m.StepsLeft = b - 1
	gj = Fn1015(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	goto a8
dL:
	a1 = l0 + 111
	goto B
i:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+4)))
	switch gh {
	case 0:
		a1 = de
		goto B
	case 1:
		goto dL
	case 2:
		goto dM
	default:
		goto a7
	}
a5:
	a0 = l1 + 111
	goto i
a6:
	gg = *(*int32)(unsafe.Add(a, uint32(dd)+28))
	df = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	if df != 0 {
		goto dN
	}
	dg = 8637602
dO:
	a0 = dg
	goto i
dN:
	dg = df
	goto dO
dM:
	gi = *(*int32)(unsafe.Add(a, uint32(dc)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	if dh != 0 {
		goto dP
	}
	di = 8637602
dQ:
	a1 = di
	goto B
dP:
	di = dh
	goto dQ
a9:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	F = gk & 1
	goto j
ba:
	a4 = gl
	goto bb
bc:
	dn = gm
	goto bd
be:
	do = l0 + 198
	goto bf
bg:
	dp = l1 + 198
	goto bh
bi:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	H = gr & 1
	goto k
bj:
	a8 = gs
	goto bk
bl:
	du = gt
	goto bm
bn:
	dv = l0 + 262
	goto bo
bp:
	dw = l1 + 262
	goto bq
br:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	J = gz & 1
	goto l
bs:
	bc = gA
	goto bt
bu:
	dB = gB
	goto bv
bw:
	dC = l0 + 330
	goto bx
by:
	dD = l1 + 330
	goto bz
bA:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	L = gF & 1
	goto m
bB:
	bg = gG
	goto bC
bD:
	dI = gH
	goto bE
bF:
	dJ = l0 + 394
	goto bG
bH:
	dK = l1 + 394
	goto bI
bJ:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	O = gN & 1
	goto n
bK:
	bk = gO
	goto bL
bM:
	dP = gP
	goto bN
bO:
	dQ = l0 + 462
	goto bP
bQ:
	dR = l1 + 462
	goto bR
bS:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	Q = gT & 1
	goto o
bT:
	bo = gU
	goto bU
bV:
	dW = gV
	goto bW
bX:
	dX = l0 + 526
	goto bY
bZ:
	dY = l1 + 526
	goto b0
b1:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	S = g1 & 1
	goto p
b2:
	bs = g2
	goto b3
b4:
	d3 = g3
	goto b5
b6:
	d4 = l0 + 594
	goto b7
b8:
	d5 = l1 + 594
	goto b9
ca:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	U = g7 & 1
	goto q
cb:
	bw = g8
	goto cc
cd:
	ea = g9
	goto ce
cf:
	eb = l0 + 658
	goto cg
ch:
	ec = l1 + 658
	goto ci
cj:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	W = hf & 1
	goto r
ck:
	bA = hg
	goto cl
cm:
	eh = hh
	goto cn
co:
	ei = l0 + 726
	goto cp
cq:
	ej = l1 + 726
	goto cr
cs:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	Y = hl & 1
	goto s
ct:
	bE = hm
	goto cu
cv:
	eo = hn
	goto cw
cx:
	ep = l0 + 790
	goto cy
cz:
	eq = l1 + 790
	goto cA
cB:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	aa = ht & 1
	goto t
cC:
	bI = hu
	goto cD
cE:
	ev = hv
	goto cF
cG:
	ew = l0 + 858
	goto cH
cI:
	ex = l1 + 858
	goto cJ
cK:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	ac = hz & 1
	goto u
cL:
	bM = hA
	goto cM
cN:
	eC = hB
	goto cO
cP:
	eD = l0 + 922
	goto cQ
cR:
	eE = l1 + 922
	goto cS
cT:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	ae = hH & 1
	goto v
cU:
	bQ = hI
	goto cV
cW:
	eJ = hJ
	goto cX
cY:
	eK = l0 + 990
	goto cZ
c0:
	eL = l1 + 990
	goto c1
c2:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	ag = hN & 1
	goto w
c3:
	bU = hO
	goto c4
c5:
	eQ = hP
	goto c6
c7:
	eR = l0 + 1054
	goto c8
c9:
	eS = l1 + 1054
	goto da
db:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	ai = hV & 1
	goto x
dc:
	bY = hW
	goto dd
de:
	eX = hX
	goto df
dg:
	eY = l0 + 1122
	goto dh
di:
	eZ = l1 + 1122
	goto dj
dk:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	ak = h1 & 1
	goto y
dl:
	b2 = h2
	goto dm
dn:
	e4 = h3
	goto do
dp:
	e5 = l0 + 1186
	goto dq
dr:
	e6 = l1 + 1186
	goto ds
dt:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	am = h9 & 1
	goto z
du:
	b6 = ia
	goto dv
dw:
	fb = ib
	goto dx
dy:
	fc = l0 + 1254
	goto dz
dA:
	fd = l1 + 1254
	goto dB
dC:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	ao = ig & 1
	goto A
dD:
	ca = ih
	goto dE
dF:
	fi = ii
	goto dG
dH:
	fj = l0 + 1318
	goto dI
dJ:
	fk = l1 + 1318
	goto dK
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aU, b, aV, aW, o, E, aX, aY, F, aZ, a0, a1, a2, a3, G, H int32
	var I, a4, a5, J, a6, K, a7, L, p, q, a8, N, a9, O, ba, P int32
	var bb, Q, R, r, s, k, S, bc, bd, be, bf, T, bg, U, bh, V int32
	var t, u, bi, W, bj, X, bk, Y, bl, Z, aa, bm, ab, v, w, ac int32
	var bn, bo, bp, bq, d, ad, e, br, bs, bt, ae, bu, af, bv, ag, x int32
	var ah, ai, bw, bx, by, bz, bA, bB, aj, bC, ak, bD, al, am, bE, bF int32
	var an, y, ao, z, A, ap, aq, B, C, bG, ar, as, bH, bI, f, h int32
	var g, bJ, i, bK, at, j, bL, au, av, bM, aw, l, D, ax, ay, az int32
	var aA, bN, bO, aB, bP, aC, aD, aE, aF, bQ, bR, aG, bS, aH, bT, aI int32
	var bU, bV, aJ, bW, aK, bX, aL, n, aM, aN, bY, bZ, b0, b1, aO, b2 int32
	var aP, b3, aQ, b4, b5, aR, b6, aS, b7, aT int32
	var b8, b9, ca, cb int64
	_, _, _ = bJ, bN, bP
	aU = m.G0
	b = aU - 288
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aV {
		goto q
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(o)
	E = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	if l2 == 0 {
		goto r
	}
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aY)
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = c - 1
	a1 = Fn9291(m, l1, aZ, l2, a0, l4, b+156)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F < a2 {
		goto s
	}
	G = 0
	m.StepsLeft = c - 1
	H = Fn8750(m, b+160, a1, G)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.StepsLeft = c - 1
	Fn9292(m, b+12, l1, H, I, l3, l5)
	a = m.M
	c = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if a4&4 == G {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	J = a5 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	L = a7 - 4
	if L == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, L)
	a = m.M
	c = m.StepsLeft
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(p)
	q = base.I32_extend16_s(p)
	if p&2 == 0 {
		goto t
	}
	N = q >> 5 << 1
	if N != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if q&4 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = a9 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ba - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = bb - 4
	if Q == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	r = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if r != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+228)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	if k&2 != 0 {
		goto x
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b9
	if k < 0 {
		goto y
	}
z:
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25837860
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if b0&4 == 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aO = b1 - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aQ = b3 - 4
	if aQ == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, aQ)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25837860
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if b4&4 == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aR = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aT = b7 - 4
	if aT == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = b + 288
	m.StepsLeft = c
	return
q:
	aW = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto d
A:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cb
	if n < 0 {
		goto B
	}
C:
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(bZ)
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = 0
	goto a
n:
	if l0 == b+224 {
		goto a
	}
	aN = aM >> 5 << 1
	if aN == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, b+230, aN)
	goto a
r:
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	aM = o
	goto n
s:
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto a
t:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = b8
	if 0 <= q {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a8
	goto b
u:
	base.MemoryCopy(m, b+230, b+18, N)
	goto v
g:
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+228)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if n&2 == 0 {
		goto A
	}
	aM = n
	goto n
o:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = c - 1
	bo = Fn9291(m, l1, bn, w, ac, l4, b+156)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		goto D
	}
	d = b + 12
	ad = 0
	m.StepsLeft = c - 1
	e = Fn8750(m, H, bo, ad)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.StepsLeft = c - 1
	Fn9292(m, d, l1, e, br, l3, l5)
	a = m.M
	c = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bs&4 == ad {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = bt - 4
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bu - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = bv - 4
	if ag == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(x)
	ah = base.I32_extend16_s(x)
	if x&2 != 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bx
	if ah < 0 {
		goto F
	}
G:
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bz)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&4 == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = bB - 4
	bC = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bC - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = bD - 4
	if al == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
j:
	am = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	an = w & (bF ^ -1)
	if an != 0 {
		goto H
	}
	B = am
I:
	C = l1 + 56 + B<<6
	bG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if ar < 0 {
		goto J
	}
	as = ar >> 5
K:
	if as == 0 {
		goto g
	}
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 25837860
	bI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bI)
	f = b + 92
	h = 0
	g = b + 12
	m.StepsLeft = c - 1
	bJ = Fn8759(m, f, h, h, g, h, 1)
	a = m.M
	c = m.StepsLeft
	i = l1 + 1080 + B*192
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if at < h {
		goto L
	}
	j = at >> 5
M:
	if j != 0 {
		goto N
	}
O:
	bO = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bO)
	aB = 0
	m.StepsLeft = c - 1
	bP = Fn8749(m, f, g, aB, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aC = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aD)
	aE = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = 3
	m.StepsLeft = c - 1
	Fn8545(m, g, C, aD, aF, l4)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn8547(m, g, b+80, aF, aC, l4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bQ&4 == aB {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bS - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = bT - 4
	if aI == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bU&4 == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = bV - 4
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bW - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = bX - 4
	if aL == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, aL)
	a = m.M
	c = m.StepsLeft
l:
	goto g
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	Fn9292(m, b+12, l1, b+224, I, l3|1, l5)
	a = m.M
	c = m.StepsLeft
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if be&4 == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	T = bf - 4
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bg - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	V = bh - 4
	if V == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(t)
	u = base.I32_extend16_s(t)
	if t&2 == 0 {
		goto P
	}
	W = u >> 5 << 1
	if W != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if u&4 == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = bj - 4
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bk - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = bl - 4
	if Z == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bm & -16385
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	v = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if v == 0 {
		goto g
	}
	if v&24576 == 16384 {
		goto p
	}
	w = v
	ac = ab
	goto o
w:
	s = 24576
	if base.B2i32(l2&s != s)|base.B2i32(r&s != 16384) != 0 {
		w = r
		ac = R
		goto o
	}
	goto p
x:
	if l0 == b+224 {
		goto a
	}
	S = k >> 5 << 1
	if S == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, b+230, S)
	goto a
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
	goto z
P:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ca
	if 0 <= u {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bi
	goto c
Q:
	base.MemoryCopy(m, b+230, b+18, W)
	goto R
D:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	goto a
E:
	if e == d {
		goto i
	}
	ai = ah >> 5 << 1
	if ai == 0 {
		goto i
	}
	base.MemoryCopy(m, e+6, b+18, ai)
	goto i
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = by
	goto G
H:
	y = an
	ao = am
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = 1
	A = ao + z
	if uint32(z) < uint32(y) {
		y = y >> (uint(z) % 32)
		ao = A
		goto S
	}
	ap = 16
	if uint32(ap) <= uint32(A) {
		goto T
	}
	aq = A
U:
	B = aq - 1
	goto I
T:
	aq = ap
	goto U
J:
	as = bG
	goto K
L:
	j = bK
	goto M
N:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if au&2 != 0 {
		goto V
	}
	av = bL
W:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = base.I32_extend16_s(au)
	if aw < 0 {
		goto X
	}
	l = aw >> 5
Y:
	if h < l {
		goto Z
	}
	D = l
aa:
	ax = l - D
	if j < ax {
		goto ab
	}
	ay = ax
ac:
	az = 0
	if az <= j {
		goto ad
	}
	aA = az
ae:
	m.StepsLeft = c - 1
	bN = Fn8749(m, f, av, D, aA)
	a = m.M
	c = m.StepsLeft
	goto O
V:
	av = i + 6
	goto W
X:
	l = bM
	goto Y
Z:
	D = h
	goto aa
ab:
	ay = j
	goto ac
ad:
	aA = ay
	goto ae
B:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bY
	goto C
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, c, bq, br, bs, ac, ad, U, ae, bt, bu, bv, af, bw, bx, ag int32
	var ah, ai, aj, by, bz, ak, bA, bB, al, am, an, ao, bC, bD, B, bE int32
	var ap, C, bF, aq, D, bG, ar, bH, bI, as, at, V, E, e, i, d int32
	var bJ, bK, bL, s, au, bM, t, bN, bO, W, av, X, aw, bP, ax, bQ int32
	var bR, bS, bT, bU, ay, bV, bW, bX, bY, bZ, b0, f, F, b1, G, b2 int32
	var b3, u, b4, b5, b6, b7, b8, b9, ca, cb, cc, l, cd, n, r, H int32
	var ce, I, cf, cg, v, ch, ci, cj, ck, cl, cm, cn, co, cp, j, cq int32
	var g, w, J, K, cr, az, cs, aA, ct, aB, cu, aC, aD, cv, cw, aE int32
	var cx, aF, cy, aG, cz, cA, aH, cB, aI, cC, aJ, Y, aK, cD, x, aL int32
	var cE, cF, aM, cG, aN, cH, aO, cI, q, o, L, p, cJ, N, cK, cL int32
	var y, cM, cN, cO, cP, cQ, cR, cS, cT, cU, k, cV, h, z, O, P int32
	var cW, aP, cX, aQ, cY, aR, cZ, aS, aT, c0, c1, aU, c2, aV, c3, aW int32
	var c4, c5, aX, c6, aY, c7, aZ, Z, a0, c8, A, a1, c9, da, a2, db int32
	var a3, dc, a4, dd, de, a5, df, dg, dh, di, a6, dj, a7, dk, a8, dl int32
	var dm, a9, dn, ba, do, bb, bc, Q, dp, bd, aa, be, R, bf, bg, dq int32
	var dr, bh, S, ds, bi, ab, bj, T, bk, bl, dt, du, dv, dw, bm, dx int32
	var bn, dy, bo int32
	_, _, _, _, _, _, _, _, _ = by, bC, bD, bJ, bS, bT, b0, df, dg
	bp = m.G0
	c = bp - 240
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 25837860
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1932)))
	switch br {
	case 0:
		U = 8637602
		goto h
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
A:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 240
	m.StepsLeft = b
	return
i:
	E = 0
	e = c + 160
	m.StepsLeft = b - 1
	i = Fn8848(m, E, 8453086, V, E, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn8850(m, i, 8446974, E, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bJ = Fn8850(m, d, c+164, d, e)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bK <= E {
		goto B
	}
	if d == 0 {
		goto g
	}
f:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc != 0 {
		goto C
	}
D:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = 0
	if base.B2i32(aa == be)|base.B2i32(aa == 25542640) == be {
		goto E
	}
F:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = 0
	if base.B2i32(R == 25542640)|base.B2i32(R == bf)|base.B2i32(R == d+20) == bf {
		goto G
	}
H:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bg
	dq = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dq != 19700503) != 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dr != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
g:
	if i == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bh != 0 {
		goto I
	}
J:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = 0
	if base.B2i32(ab == bj)|base.B2i32(ab == 25542640) == bj {
		goto K
	}
L:
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = 0
	if base.B2i32(T == 25542640)|base.B2i32(T == bk)|base.B2i32(T == i+20) == bk {
		goto M
	}
N:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = bl
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bl
	dt = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(dt != 19700503) != 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if du != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 25837860
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if dv&4 == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bm = dw - 4
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dx - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bo = dy - 4
	if bo == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto e
O:
	V = l0 + 1947
	goto i
h:
	ae = 0
	m.StepsLeft = b - 1
	bt = Fn8566(m, l1, U, ae, c+92, l2)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae < bu {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+172)))
	if af&1 != 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ag = base.I32_extend16_s(af)
	if ag < 0 {
		goto Q
	}
	ah = int32(uint32(ag&65504) >> 5)
R:
	ai = ah
S:
	aj = 0
	m.StepsLeft = b - 1
	by = Fn8759(m, c+168, 0, ai, bt, aj, bv)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj < bz {
		goto v
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+584)))
	if ak&1 != 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	al = base.I32_extend16_s(ak)
	if al < 0 {
		goto U
	}
	am = al >> 5
V:
	an = am
W:
	ao = 0
	m.StepsLeft = b - 1
	bC = Fn8759(m, l0+580, 0, an, l1, ao, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bD = Fn8750(m, l0+516, c+168, ao)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(B) <= 127 {
		goto X
	}
Y:
	ap = 0
Z:
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(ap)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if uint32(C) <= 127 {
		goto aa
	}
ab:
	aq = 0
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(aq)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(D) <= 127 {
		goto ad
	}
ae:
	ar = 0
af:
	*(*uint8)(unsafe.Add(a, uint32(c)+166)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1932)))
	switch bH {
	case 0:
		V = 8637602
		goto i
	case 1:
		goto O
	case 2:
		goto ag
	default:
		goto A
	}
y:
	U = l0 + 1947
	goto h
z:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1956))
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if ac != 0 {
		goto ah
	}
	ad = 8637602
ai:
	U = ad
	goto h
ah:
	ad = ac
	goto ai
P:
	bw = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(bw)
	ai = 0
	goto S
Q:
	ah = bx
	goto R
T:
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+584)) = uint16(bA)
	an = 0
	goto W
U:
	am = bB
	goto V
X:
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(bE)>>(uint(B)%32))&1 != 0 {
		ap = B
		goto Z
	}
	goto Y
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(bF)>>(uint(C)%32))&1 != 0 {
		aq = C
		goto ac
	}
	goto ab
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(bG)>>(uint(D)%32))&1 != 0 {
		ar = D
		goto af
	}
	goto ae
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+1956))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if as != 0 {
		goto aj
	}
	at = 8637602
ak:
	V = at
	goto i
aj:
	at = as
	goto ak
B:
	if d == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bL < 3 {
		goto f
	}
	s = 2
	au = 0
	bM = m.G0
	t = bM - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
	if e == au {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bN {
		goto d
	}
	if d == 0 {
		goto al
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bO <= s {
		goto am
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+88))
	av = int32(uint32(W) >> 28)
	if 14 < uint32(av) {
		goto d
	}
	X = int32(1) << (uint(av) % 32)
	if X&16579 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bT = Fn8839(m, d, d, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = t + 16
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = f
	F = c + 156
	b1 = m.G0
	G = b1 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = f
	if e == f {
		l = f
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < b2 {
		l = f
		goto a
	}
	if d == 0 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if b3 <= f {
		goto ap
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(u) >> 28) {
	case 0, 6:
		goto aq
	case 1, 7, 14:
		goto ar
	case 2, 4, 5:
		goto as
	case 3:
		goto at
	case 8, 9:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	l = f
a:
	m.G0 = G + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = l
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	r = 1
	H = c + 28
	ce = m.G0
	I = ce - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	if e == n {
		j = n
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < cf {
		j = n
		goto b
	}
	if d == 0 {
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cg <= r {
		goto aw
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(v) >> 28) {
	case 0, 6:
		goto ax
	case 1, 7, 14:
		goto ay
	case 2, 4, 5:
		goto az
	case 3:
		goto aA
	case 8, 9:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	j = n
b:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	cq = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if cq <= 0 {
		goto aC
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if cE&4 == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aM = cF - 4
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cG - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aO = cH - 4
	if aO == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
k:
	cI = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(cI)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
aD:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = o
	L = c + 236
	p = c + 160
	cJ = m.G0
	N = cJ - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = o
	if p == o {
		k = o
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < cK {
		k = o
		goto c
	}
	if d == 0 {
		goto aE
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cL <= q {
		goto aF
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(y) >> 28) {
	case 0, 6:
		goto aG
	case 1, 7, 14:
		goto aH
	case 2, 4, 5:
		goto aI
	case 3:
		goto aJ
	case 8, 9:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 5
	k = o
c:
	m.G0 = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	cV = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if cV <= 0 {
		goto aL
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if c9&4 == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = da - 4
	db = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = db - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a4 = dc - 4
	if a4 == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
l:
	dd = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(dd)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
aM:
	de = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if de <= 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if dh&4 == 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a6 = di - 4
	dj = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dj - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 != 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a8 = dk - 4
	if a8 == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if dl&4 == 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a9 = dm - 4
	dn = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dn - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bb = do - 4
	if bb == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto d
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = 12
	m.StepsLeft = b - 1
	bV = Fn8892(m, bU+20, W, s, t+ay)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	b0 = Fn8846(m, bW, bV, bX, s, bY, bZ, 0, d, e)
	a = m.M
	b = m.StepsLeft
	goto d
an:
	if X&52 != 0 {
		goto aP
	}
	if X&768 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bP = Fn8894(m, aw+20, W, s)
	a = m.M
	b = m.StepsLeft
	ax = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	bS = Fn8846(m, aw, bP, ax, s, bQ, bR, ax, d, e)
	a = m.M
	b = m.StepsLeft
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	l = f
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	l = f
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	l = f
	goto a
at:
	m.StepsLeft = b - 1
	cc = Fn8843(m, d, u, f, F, e)
	a = m.M
	b = m.StepsLeft
	l = cc
	goto a
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ca = Fn8894(m, b9+20, u, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cb = Fn8843(m, d, ca, f, F, e)
	a = m.M
	b = m.StepsLeft
	l = cb
	goto a
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	b7 = Fn8892(m, b6+20, u, f, G+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn8843(m, d, b7, f, F, e)
	a = m.M
	b = m.StepsLeft
	l = b8
	goto a
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	b5 = Fn8876(m, b4+20, u, F)
	a = m.M
	b = m.StepsLeft
	l = b5
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	j = n
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	j = n
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	j = n
	goto b
aA:
	m.StepsLeft = b - 1
	cp = Fn8843(m, d, v, r, H, e)
	a = m.M
	b = m.StepsLeft
	j = cp
	goto b
aB:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cn = Fn8894(m, cm+20, v, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	co = Fn8843(m, d, cn, r, H, e)
	a = m.M
	b = m.StepsLeft
	j = co
	goto b
az:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ck = Fn8892(m, cj+20, v, r, I+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cl = Fn8843(m, d, ck, r, H, e)
	a = m.M
	b = m.StepsLeft
	j = cl
	goto b
ax:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ci = Fn8876(m, ch+20, v, H)
	a = m.M
	b = m.StepsLeft
	j = ci
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = j
	g = c + 92
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if J&16 == 0 {
		goto aQ
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	goto aD
aQ:
	K = *(*int32)(unsafe.Add(a, uint32(c+236)))
	if K == 0 {
		goto aR
	}
	aC = -1
	aD = base.B2i32(w == aC)
	if aD&0|base.B2i32(w < aC) == 0 {
		goto aS
	}
aT:
	if J&4 == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = cw - 4
	cx = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cx - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = cy - 4
	if aG == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
o:
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cz)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto n
aR:
	if J&4 == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = cr - 4
	cs = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cs - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = ct - 4
	if aB == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
p:
	cu = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cu)
	goto n
w:
	if J&4 == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = cA - 4
	cB = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cB - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = cC - 4
	if aJ == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
q:
	if w == -1 {
		goto aU
	}
	x = w
aV:
	if x <= 1023 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	aL = 65512
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x + 1
	goto n
aS:
	if aD|0 != 0 {
		goto w
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(K+w<<1))))
	if cv == 0 {
		goto w
	}
	goto aT
aU:
	Y = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = Y + 2
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(K+Y))))
	if cD != 0 {
		Y = aK
		goto aY
	}
	x = (aK - 2) >> 1
	goto aV
aW:
	aL = x<<5 | 8
	goto aX
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	k = o
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	k = o
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(p))) = 17
	k = o
	goto c
aJ:
	m.StepsLeft = b - 1
	cU = Fn8843(m, d, y, q, L, p)
	a = m.M
	b = m.StepsLeft
	k = cU
	goto c
aK:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cS = Fn8894(m, cR+20, y, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn8843(m, d, cS, q, L, p)
	a = m.M
	b = m.StepsLeft
	k = cT
	goto c
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cP = Fn8892(m, cO+20, y, q, N+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cQ = Fn8843(m, d, cP, q, L, p)
	a = m.M
	b = m.StepsLeft
	k = cQ
	goto c
aG:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cN = Fn8876(m, cM+20, y, L)
	a = m.M
	b = m.StepsLeft
	k = cN
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = k
	h = c + 28
	z = *(*int32)(unsafe.Add(a, uint32(c)+236))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if O&16 == 0 {
		goto aZ
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	goto aM
aZ:
	P = *(*int32)(unsafe.Add(a, uint32(c+232)))
	if P == 0 {
		goto a0
	}
	aS = -1
	aT = base.B2i32(z == aS)
	if aT&0|base.B2i32(z < aS) == 0 {
		goto a1
	}
a2:
	if O&4 == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = c1 - 4
	c2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aW = c3 - 4
	if aW == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
s:
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(c4)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto r
a0:
	if O&4 == 0 {
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = cW - 4
	cX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cX - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aR = cY - 4
	if aR == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
t:
	cZ = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cZ)
	goto r
x:
	if O&4 == 0 {
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = c7 - 4
	if aZ == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
u:
	if z == -1 {
		goto a3
	}
	A = z
a4:
	if A <= 1023 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	a1 = 65512
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A + 1
	goto r
a1:
	if aT|0 != 0 {
		goto x
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(P+z<<1))))
	if c0 == 0 {
		goto x
	}
	goto a2
a3:
	Z = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = Z + 2
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(P+Z))))
	if c8 != 0 {
		Z = a0
		goto a7
	}
	A = (a0 - 2) >> 1
	goto a4
a5:
	a1 = A<<5 | 8
	goto a6
aN:
	a5 = 0
	m.StepsLeft = b - 1
	df = Fn8750(m, l0+1092, c+28, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn8750(m, l0+644, c+92, a5)
	a = m.M
	b = m.StepsLeft
	goto aO
C:
	Q = bc
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = dp - 1
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if bd != 0 {
		Q = bd
		goto a8
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	S = bh
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)+64))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = ds - 1
	bi = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bi != 0 {
		S = bi
		goto a9
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn9638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dp, c, a7, f, a8, dq, a9, dr, l, ds, aF, ba, bb, bc, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, bd, dF, n, dG, aG int32
	var be, bf, bg, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, Z, o, aa, u, dV, p, dW, aH, bh, bi, bj, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, bk, bl, d9, q, ea, aI, bm, bn int32
	var bo, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, d, bp, en int32
	var r, eo, aJ, bq, br, bs, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, s, eC, aK, bt, bu, bv, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, t, eQ, aL, bw, bx, by, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, g, ab, e4, ac, e5, e6, K int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, i, fg, h, L, ad, ae, fh int32
	var bz, fi, bA, fj, bB, fk, bC, bD, fl, fm, bE, fn, bF, fo, bG, fp int32
	var fq, bH, fr, bI, fs, bJ, aM, bK, ft, N, bL, fu, fv, v, w, H int32
	var af, fw, ag, fx, fy, O, fz, fA, fB, fC, fD, fE, fF, fG, fH, j int32
	var fI, fJ, e, P, ah, ai, fK, bM, fL, bN, fM, bO, fN, bP, bQ, fO int32
	var fP, bR, fQ, bS, fR, bT, fS, fT, bU, fU, bV, fV, bW, aN, bX, fW int32
	var Q, bY, fX, fY, bZ, fZ, b0, aj, R, f0, B, b1, b2, b3, b4, S int32
	var f1, aO, f2, T, b5, ak, aP, aQ, f3, b6, b7, b8, aR, b9, aS, f4 int32
	var f5, ca, cb, cc, C, f6, cd, f7, ce, f8, cf, f9, cg, D, aT, ch int32
	var aU, ga, I, gb, gc, x, al, U, ci, gd, am, cj, ge, gf, ck, gg int32
	var cl, cm, aV, an, gh, cn, co, cp, cq, cr, ao, ap, cs, aq, gi, ct int32
	var ar, gj, cu, aW, cv, gk, gl, cw, cx, cy, gm, gn, cz, gp, cA, as int32
	var V, gq, E, cB, cC, cD, cE, W, gr, aX, gs, X, cF, at, aY, aZ int32
	var gt, cG, cH, cI, a0, cJ, a1, gu, gv, cK, cL, cM, F, gw, cN, gx int32
	var cO, gy, cP, gz, cQ, G, cR, a2, gA, J, gB, gC, y, au, Y, cS int32
	var gD, av, cT, gE, gF, cU, gG, cV, cW, a3, aw, gH, cX, cY, cZ, c0 int32
	var c1, ax, ay, c2, az, gI, c3, aA, gJ, c4, a4, c5, gK, gL, c6, c7 int32
	var c8, gM, gN, gO, c9, gP, da, gQ, db, gR, gS, dc, gT, dd, gU, de int32
	var z, df, aB, gV, dg, a5, dh, aC, di, dj, gW, gX, A, dk, aD, gY int32
	var dl, a6, dm, aE, dn, do, gZ, g0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dq, dA, dE, dO, dS, d4, d8, ei, em, ew, eA, eK, eO, eY, e2, fZ
	_ = gp
	k = 0
	dp = m.G0
	c = dp - 448
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	a7 = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a7
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 17
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l0 + 73
	f = c + 332
	a8 = 112
	base.MemoryFill(m, f, k, a8)
	base.MemoryFill(m, c+220, k, a8)
	m.StepsLeft = b - 1
	dq = Fn8848(m, f, k, 8445268, 2, l0)
	a = m.M
	b = m.StepsLeft
	a9 = 8536773
	dr = m.G0
	l = dr - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a9
	if l0 == k {
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ds {
		goto c
	}
	if f == 0 {
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(aF&-268435456 != 536870912)&base.B2i32(aF&-536870912 != 1073741824) == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
c:
	m.G0 = l + 16
	bd = 8440773
	dF = m.G0
	n = dF - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bd
	if l0 == 0 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < dG {
		goto d
	}
	if f == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(aG&-268435456 != 536870912)&base.B2i32(aG&-536870912 != 1073741824) == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
d:
	m.G0 = n + 16
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < dT {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch dU {
	case 0:
		Z = 8637602
		goto n
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
S:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = l + 8
	m.StepsLeft = b - 1
	bc = Fn8891(m, ba+20, aF, l+4, bb)
	a = m.M
	b = m.StepsLeft
	if bc == -1 {
		goto X
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(c+344)))
	dD = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	dE = Fn8846(m, ba, bc, dB, -1, dC, dD, 0, f, l0)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a9
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if dt == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	du = Fn8856(m, f, bb, l+12, l0)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < dv {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(c+344)))
	dz = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	dA = Fn8846(m, du, dw, dx, -1, dy, dz, 0, f, l0)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
U:
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = n + 8
	m.StepsLeft = b - 1
	bg = Fn8891(m, be+20, aG, n+4, bf)
	a = m.M
	b = m.StepsLeft
	if bg == -1 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(c+344)))
	dR = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	dS = Fn8846(m, be, bg, dP, -1, dQ, dR, 0, f, l0)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bd
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if dH == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	dI = Fn8856(m, f, bf, n+12, l0)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(c+344)))
	dN = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	dO = Fn8846(m, dI, dK, dL, -1, dM, dN, 0, f, l0)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	z = c + 220
	df = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if df != 0 {
		goto Z
	}
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dh = 0
	if base.B2i32(a5 == dh)|base.B2i32(a5 == 25542640) == dh {
		goto ab
	}
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	di = 0
	if base.B2i32(aC == 25542640)|base.B2i32(aC == di)|base.B2i32(aC == c+240) == di {
		goto ad
	}
ae:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = dj
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dj
	gW = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if base.B2i32(z == 25542640)|base.B2i32(gW != 19700503) != 0 {
		goto D
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if gX != 19641227 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
D:
	A = c + 332
	dk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dk != 0 {
		goto af
	}
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dm = 0
	if base.B2i32(a6 == dm)|base.B2i32(a6 == 25542640) == dm {
		goto ah
	}
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dn = 0
	if base.B2i32(aE == 25542640)|base.B2i32(aE == dn)|base.B2i32(aE == c+352) == dn {
		goto aj
	}
ak:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = do
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = do
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if base.B2i32(A == 25542640)|base.B2i32(gZ != 19700503) != 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if g0 != 19641227 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = c + 448
	m.StepsLeft = b
	return l0
n:
	o = c + 332
	aa = c + 220
	u = c + 216
	dV = m.G0
	p = dV - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	if u == 0 {
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < dW {
		goto e
	}
	if o == 0 {
		goto al
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(aH&-268435456 != 536870912)&base.B2i32(aH&-536870912 != 1073741824) == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 17
e:
	m.G0 = p + 16
	bk = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if bk == 2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bk
ao:
	d = c + 220
	bp = 8412251
	en = m.G0
	r = en - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bp
	if l0 == 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < eo {
		goto f
	}
	if d == 0 {
		goto ap
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(aJ&-268435456 != 536870912)&base.B2i32(aJ&-536870912 != 1073741824) == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
f:
	m.G0 = r + 16
	eB = m.G0
	s = eB - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l2
	if l0 == 0 {
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < eC {
		goto g
	}
	if d == 0 {
		goto ar
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(aK&-268435456 != 536870912)&base.B2i32(aK&-536870912 != 1073741824) == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
g:
	m.G0 = s + 16
	eP = m.G0
	t = eP - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l3
	if l0 == 0 {
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < eQ {
		goto h
	}
	if d == 0 {
		goto at
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(aL&-268435456 != 536870912)&base.B2i32(aL&-536870912 != 1073741824) == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
h:
	m.G0 = t + 16
	e3 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(e3)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25837860
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	ab = c + 88
	e4 = m.G0
	ac = e4 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = g
	if l0 == g {
		i = g
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < e5 {
		i = g
		goto a
	}
	if d == 0 {
		goto av
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if e6 <= g {
		goto aw
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(K) >> 28) {
	case 0, 6:
		goto ax
	case 1, 7, 14:
		goto ay
	case 2, 4, 5:
		goto az
	case 3:
		goto aA
	case 8, 9:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	i = g
a:
	m.G0 = ac + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fg <= 0 {
		goto aC
	}
	fu = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(fu)
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
aD:
	fv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(fv)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	w = c + 220
	H = 1
	af = c + 24
	fw = m.G0
	ag = fw - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = v
	if l0 == v {
		j = v
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fx {
		j = v
		goto b
	}
	if w == 0 {
		goto aE
	}
	fy = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if fy <= H {
		goto aF
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+88))
	switch int32(uint32(O) >> 28) {
	case 0, 6:
		goto aG
	case 1, 7, 14:
		goto aH
	case 2, 4, 5:
		goto aI
	case 3:
		goto aJ
	case 8, 9:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	j = v
b:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = j
	e = c + 88
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ah&16 == 0 {
		goto aM
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fX {
		goto m
	}
	fY = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	bZ = 0
	m.StepsLeft = b - 1
	fZ = Fn8749(m, c+24, 25885196, bZ, 8)
	a = m.M
	b = m.StepsLeft
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aj = base.I32_extend16_s(b0)
	R = int32(*(*int16)(unsafe.Add(a, uint32(c)+156)))
	if b0&1 != 0 {
		goto aN
	}
	if R&1 != 0 {
		C = bZ
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if R < 0 {
		goto aO
	}
	B = R >> 5
aP:
	b1 = B & (B >> 31)
	b2 = B - b1
	if B < b2 {
		goto aQ
	}
	b3 = b2
aR:
	b4 = 0
	if b4 <= B {
		goto aS
	}
	S = b4
aT:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aj&2 != 0 {
		goto aU
	}
	aO = f1
aV:
	if aO == 0 {
		goto aW
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aj < 0 {
		goto aX
	}
	T = aj >> 5
aY:
	b5 = 0
	if b5 < T {
		goto aZ
	}
	ak = b5
a0:
	aP = base.B2i32(S == ak)
	if S < ak {
		goto a1
	}
	aQ = ak
a2:
	if aQ <= 0 {
		C = aP
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if R&2 != 0 {
		goto a3
	}
	b6 = f3
a4:
	b7 = b1<<1 + b6
	b8 = aO + T>>31&T<<1
	if b7 == b8 {
		C = aP
		goto i
	}
	aR = b7
	b9 = aQ + 1
	aS = b8
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if f4 != f5 {
		goto a6
	}
	ca = 2
	cb = 1
	cc = b9 - cb
	if cb < cc {
		aR = aR + ca
		b9 = cc
		aS = aS + ca
		goto a5
	}
	C = aP
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if aj&4 == 0 {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cd = f6 - 4
	f7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto p
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cf = f8 - 4
	if cf == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
p:
	if C != 0 {
		goto a7
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cg)
	D = l0 + 8
	aT = c + 152
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+4)))
	aU = base.I32_extend16_s(ch)
	if ch&17 != 0 {
		I = cg
		goto F
	}
	if aU&2 != 0 {
		I = c + 158
		goto F
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	I = ga
F:
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < gb {
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU < 0 {
		goto a8
	}
	x = aU >> 5
a9:
	al = I
	U = x
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U < 0 {
		goto bb
	}
	if U == 0 {
		goto G
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	am = gd
	cj = U - 1
bc:
	if uint32(am&65535) <= 127 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 26
H:
	gn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(gn)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	cz = 0
	m.StepsLeft = b - 1
	gp = Fn8749(m, c+24, 25885196, cz, 8)
	a = m.M
	b = m.StepsLeft
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	as = base.I32_extend16_s(cA)
	V = int32(*(*int16)(unsafe.Add(a, uint32(c)+92)))
	if cA&1 != 0 {
		goto bf
	}
	if V&1 != 0 {
		F = cz
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V < 0 {
		goto bg
	}
	E = V >> 5
bh:
	cB = E & (E >> 31)
	cC = E - cB
	if E < cC {
		goto bi
	}
	cD = cC
bj:
	cE = 0
	if cE <= E {
		goto bk
	}
	W = cE
bl:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if as&2 != 0 {
		goto bm
	}
	aX = gr
bn:
	if aX == 0 {
		goto bo
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if as < 0 {
		goto bp
	}
	X = as >> 5
bq:
	cF = 0
	if cF < X {
		goto br
	}
	at = cF
bs:
	aY = base.B2i32(W == at)
	if W < at {
		goto bt
	}
	aZ = at
bu:
	if aZ <= 0 {
		F = aY
		goto j
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if V&2 != 0 {
		goto bv
	}
	cG = gt
bw:
	cH = cB<<1 + cG
	cI = aX + X>>31&X<<1
	if cH == cI {
		F = aY
		goto j
	}
	a0 = cH
	cJ = aZ + 1
	a1 = cI
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gu != gv {
		goto by
	}
	cK = 2
	cL = 1
	cM = cJ - cL
	if cL < cM {
		a0 = a0 + cK
		cJ = cM
		a1 = a1 + cK
		goto bx
	}
	F = aY
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if as&4 == 0 {
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cN = gw - 4
	gx = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = gx - 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cO != 0 {
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = gy - 4
	if cP == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
r:
	if F != 0 {
		goto bz
	}
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(cQ)
	G = l0 - -64
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a2 = base.I32_extend16_s(cR)
	if cR&17 != 0 {
		J = cQ
		goto I
	}
	if a2&2 != 0 {
		J = c + 94
		goto I
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = gA
I:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < gB {
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a2 < 0 {
		goto bA
	}
	y = a2 >> 5
bB:
	au = J
	Y = y
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y < 0 {
		goto bD
	}
	if Y == 0 {
		goto J
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	av = gD
	cT = Y - 1
bE:
	if uint32(av&65535) <= 127 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 26
m:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if gN&4 == 0 {
		goto t
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c9 = gO - 4
	gP = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = gP - 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	if da != 0 {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	db = gQ - 4
	if db == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25837860
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if gR&4 == 0 {
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dc = gS - 4
	gT = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = gT - 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if dd != 0 {
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+168))
	de = gU - 4
	if de == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto l
V:
	Z = l1 + 5
	goto n
W:
	Z = l1 + 5
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto e
am:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = p + 8
	m.StepsLeft = b - 1
	bj = Fn8891(m, bh+20, aH, p+4, bi)
	a = m.M
	b = m.StepsLeft
	if bj == -1 {
		goto bH
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+344)))
	d7 = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	d8 = Fn8846(m, bh, bj, d5, -1, d6, d7, 0, aa, u)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	goto e
bH:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if dX == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	dY = Fn8856(m, o, bi, p+12, u)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < dZ {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+344)))
	d3 = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	d4 = Fn8846(m, dY, d0, d1, -1, d2, d3, 0, aa, u)
	a = m.M
	b = m.StepsLeft
	goto e
an:
	bl = 8409831
	d9 = m.G0
	q = d9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bl
	if l0 == 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ea {
		goto k
	}
	if o == 0 {
		goto bI
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if base.B2i32(aI&-268435456 != 536870912)&base.B2i32(aI&-536870912 != 1073741824) == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
k:
	m.G0 = q + 16
	goto ao
bI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto k
bJ:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = q + 8
	m.StepsLeft = b - 1
	bo = Fn8891(m, bm+20, aI, q+4, bn)
	a = m.M
	b = m.StepsLeft
	if bo == -1 {
		goto bK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(c+344)))
	el = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	em = Fn8846(m, bm, bo, ej, -1, ek, el, 0, aa, l0)
	a = m.M
	b = m.StepsLeft
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto k
bK:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bl
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if eb == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	ec = Fn8856(m, o, bn, q+12, l0)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ed {
		goto L
	}
	ee = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(c+344)))
	eh = *(*int32)(unsafe.Add(a, uint32(c+348)))
	m.StepsLeft = b - 1
	ei = Fn8846(m, ec, ee, ef, -1, eg, eh, 0, aa, l0)
	a = m.M
	b = m.StepsLeft
	goto k
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = r + 8
	m.StepsLeft = b - 1
	bs = Fn8891(m, bq+20, aJ, r+4, br)
	a = m.M
	b = m.StepsLeft
	if bs == -1 {
		goto bL
	}
	ex = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(c+232)))
	ez = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	eA = Fn8846(m, bq, bs, ex, -1, ey, ez, 0, d, l0)
	a = m.M
	b = m.StepsLeft
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto f
bL:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bp
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if ep == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	eq = Fn8856(m, d, br, r+12, l0)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < er {
		goto M
	}
	es = *(*int32)(unsafe.Add(a, uint32(r)+12))
	et = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(c+232)))
	ev = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	ew = Fn8846(m, eq, es, et, -1, eu, ev, 0, d, l0)
	a = m.M
	b = m.StepsLeft
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
as:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = s + 8
	m.StepsLeft = b - 1
	bv = Fn8891(m, bt+20, aK, s+4, bu)
	a = m.M
	b = m.StepsLeft
	if bv == -1 {
		goto bM
	}
	eL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(c+232)))
	eN = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	eO = Fn8846(m, bt, bv, eL, -1, eM, eN, 0, d, l0)
	a = m.M
	b = m.StepsLeft
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto g
bM:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l2
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eD == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	eE = Fn8856(m, d, bu, s+12, l0)
	a = m.M
	b = m.StepsLeft
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < eF {
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(c+232)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	eK = Fn8846(m, eE, eG, eH, -1, eI, eJ, 0, d, l0)
	a = m.M
	b = m.StepsLeft
	goto g
at:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = t + 8
	m.StepsLeft = b - 1
	by = Fn8891(m, bw+20, aL, t+4, bx)
	a = m.M
	b = m.StepsLeft
	if by == -1 {
		goto bN
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(c+232)))
	e1 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	e2 = Fn8846(m, bw, by, eZ, -1, e0, e1, 0, d, l0)
	a = m.M
	b = m.StepsLeft
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto h
bN:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l3
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eR == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	eS = Fn8856(m, d, bx, t+12, l0)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < eT {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(c+232)))
	eX = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	eY = Fn8846(m, eS, eU, eV, -1, eW, eX, 0, d, l0)
	a = m.M
	b = m.StepsLeft
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = g
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	i = g
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	i = g
	goto a
aA:
	m.StepsLeft = b - 1
	ff = Fn8843(m, d, K, g, ab, l0)
	a = m.M
	b = m.StepsLeft
	i = ff
	goto a
aB:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	fd = Fn8894(m, fc+20, K, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fe = Fn8843(m, d, fd, g, ab, l0)
	a = m.M
	b = m.StepsLeft
	i = fe
	goto a
az:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	fa = Fn8892(m, e9+20, K, g, ac+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fb = Fn8843(m, d, fa, g, ab, l0)
	a = m.M
	b = m.StepsLeft
	i = fb
	goto a
ax:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	e8 = Fn8876(m, e7+20, K, ab)
	a = m.M
	b = m.StepsLeft
	i = e8
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	h = c + 152
	L = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if ad&16 == 0 {
		goto bO
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	goto aD
bO:
	ae = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ae == 0 {
		goto bP
	}
	bC = -1
	bD = base.B2i32(L == bC)
	if bD&0|base.B2i32(L < bC) == 0 {
		goto bQ
	}
bR:
	if ad&4 == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bE = fm - 4
	fn = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = fn - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bG = fo - 4
	if bG == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
v:
	fp = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fp)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto u
bP:
	if ad&4 == 0 {
		goto w
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bz = fh - 4
	fi = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = fi - 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = fj - 4
	if bB == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
w:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fk)
	goto u
P:
	if ad&4 == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = fq - 4
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = fr - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto x
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bJ = fs - 4
	if bJ == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
x:
	if L == -1 {
		goto bS
	}
	N = L
bT:
	if N <= 1023 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	bL = 65512
bV:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N + 1
	goto u
bQ:
	if bD|0 != 0 {
		goto P
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(ae+L<<1))))
	if fl == 0 {
		goto P
	}
	goto bR
bS:
	aM = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = aM + 2
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ae+aM))))
	if ft != 0 {
		aM = bK
		goto bW
	}
	N = (bK - 2) >> 1
	goto bT
bU:
	bL = N<<5 | 8
	goto bV
aE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = v
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	j = v
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	j = v
	goto b
aJ:
	m.StepsLeft = b - 1
	fH = Fn8843(m, w, O, H, af, l0)
	a = m.M
	b = m.StepsLeft
	j = fH
	goto b
aK:
	fE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	fF = Fn8894(m, fE+20, O, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn8843(m, w, fF, H, af, l0)
	a = m.M
	b = m.StepsLeft
	j = fG
	goto b
aI:
	fB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	fC = Fn8892(m, fB+20, O, H, ag+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn8843(m, w, fC, H, af, l0)
	a = m.M
	b = m.StepsLeft
	j = fD
	goto b
aG:
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	fA = Fn8876(m, fz+20, O, af)
	a = m.M
	b = m.StepsLeft
	j = fA
	goto b
aL:
	fJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(fJ)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	goto m
aM:
	ai = *(*int32)(unsafe.Add(a, uint32(c+444)))
	if ai == 0 {
		goto bX
	}
	bP = -1
	bQ = base.B2i32(P == bP)
	if bQ&0|base.B2i32(P < bP) == 0 {
		goto bY
	}
bZ:
	if ah&4 == 0 {
		goto y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bR = fP - 4
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = fR - 4
	if bT == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
y:
	fS = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fS)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto o
bX:
	if ah&4 == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bM = fK - 4
	fL = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fL - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto z
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = fM - 4
	if bO == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
z:
	fN = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fN)
	goto o
Q:
	if ah&4 == 0 {
		goto A
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = fT - 4
	fU = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = fU - 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = fV - 4
	if bW == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
A:
	if P == -1 {
		goto b0
	}
	Q = P
b1:
	if Q <= 1023 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	bY = 65512
b3:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 1
	goto o
bY:
	if bQ|0 != 0 {
		goto Q
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(ai+P<<1))))
	if fO == 0 {
		goto Q
	}
	goto bZ
b0:
	aN = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = aN + 2
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aN))))
	if fW != 0 {
		aN = bX
		goto b4
	}
	Q = (bX - 2) >> 1
	goto b1
b2:
	bY = Q<<5 | 8
	goto b3
aN:
	C = R & 1
	goto i
aO:
	B = f0
	goto aP
aQ:
	b3 = B
	goto aR
aS:
	S = b3
	goto aT
aU:
	aO = c + 30
	goto aV
aW:
	C = base.B2i32(S == 0)
	goto i
aX:
	T = f2
	goto aY
aZ:
	ak = T
	goto a0
a1:
	aQ = S
	goto a2
a3:
	b6 = c + 158
	goto a4
a6:
	C = 0
	goto i
a7:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f9)
	goto H
q:
	goto H
a8:
	x = gc
	goto a9
G:
	gf = *(*int32)(unsafe.Add(a, uint32(D)+52))
	ck = 0
	m.StepsLeft = b - 1
	gg = Fn8438(m, D, x+gf+1, ck, l0)
	a = m.M
	b = m.StepsLeft
	if gg == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(D)+52))
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < x {
		goto b5
	}
	cw = cm
	cx = cl
b6:
	cy = cx + x
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = cy
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+cw))) = uint8(gm)
	goto q
bb:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ci != 0 {
		am = ci
		cj = U
		goto bc
	}
	goto G
bd:
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(ge)>>(uint(am)%32))&1 != 0 {
		al = al + 2
		U = cj
		goto ba
	}
	goto be
b5:
	aV = cl + cm
	if x&1 != 0 {
		goto b7
	}
	cp = aV
	cq = I
	cr = x
b8:
	if x != 1 {
		goto b9
	}
ca:
	gk = *(*int32)(unsafe.Add(a, uint32(D)))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+52))
	cw = gk
	cx = gl
	goto b6
b7:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(an) <= 127 {
		goto cb
	}
cc:
	cn = 0
cd:
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cn)
	co = 1
	cp = aV + co
	cq = I + 2
	cr = x - co
	goto b8
cb:
	gh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gh)>>(uint(an)%32))&1 != 0 {
		cn = an
		goto cd
	}
	goto cc
b9:
	ao = cp
	ap = cq
	cs = cr + 2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if uint32(aq) <= 127 {
		goto cf
	}
cg:
	ct = 0
ch:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ct)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap+2))))
	if uint32(ar) <= 127 {
		goto ci
	}
cj:
	cu = 0
ck:
	*(*uint8)(unsafe.Add(a, uint32(ao+1))) = uint8(cu)
	aW = 2
	cv = cs - aW
	if aW < cv {
		ao = ao + aW
		ap = ap + 4
		cs = cv
		goto ce
	}
	goto ca
cf:
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gi)>>(uint(aq)%32))&1 != 0 {
		ct = aq
		goto ch
	}
	goto cg
ci:
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gj)>>(uint(ar)%32))&1 != 0 {
		cu = ar
		goto ck
	}
	goto cj
bf:
	F = V & 1
	goto j
bg:
	E = gq
	goto bh
bi:
	cD = E
	goto bj
bk:
	W = cD
	goto bl
bm:
	aX = c + 30
	goto bn
bo:
	F = base.B2i32(W == 0)
	goto j
bp:
	X = gs
	goto bq
br:
	at = X
	goto bs
bt:
	aZ = W
	goto bu
bv:
	cG = c + 94
	goto bw
by:
	F = 0
	goto j
bz:
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(gz)
	goto m
s:
	goto m
bA:
	y = gC
	goto bB
J:
	gF = *(*int32)(unsafe.Add(a, uint32(G)+52))
	cU = 0
	m.StepsLeft = b - 1
	gG = Fn8438(m, G, y+gF+1, cU, l0)
	a = m.M
	b = m.StepsLeft
	if gG == cU {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < y {
		goto cl
	}
	c6 = cW
	c7 = cV
cm:
	c8 = c7 + y
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = c8
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(c8+c6))) = uint8(gM)
	goto s
bD:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if cS != 0 {
		av = cS
		cT = Y
		goto bE
	}
	goto J
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gE)>>(uint(av)%32))&1 != 0 {
		au = au + 2
		Y = cT
		goto bC
	}
	goto bG
cl:
	a3 = cV + cW
	if y&1 != 0 {
		goto cn
	}
	cZ = a3
	c0 = J
	c1 = y
co:
	if y != 1 {
		goto cp
	}
cq:
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = *(*int32)(unsafe.Add(a, uint32(G)+52))
	c6 = gK
	c7 = gL
	goto cm
cn:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if uint32(aw) <= 127 {
		goto cr
	}
cs:
	cX = 0
ct:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cX)
	cY = 1
	cZ = a3 + cY
	c0 = J + 2
	c1 = y - cY
	goto co
cr:
	gH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gH)>>(uint(aw)%32))&1 != 0 {
		cX = aw
		goto ct
	}
	goto cs
cp:
	ax = cZ
	ay = c0
	c2 = c1 + 2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if uint32(az) <= 127 {
		goto cv
	}
cw:
	c3 = 0
cx:
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(c3)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ay+2))))
	if uint32(aA) <= 127 {
		goto cy
	}
cz:
	c4 = 0
cA:
	*(*uint8)(unsafe.Add(a, uint32(ax+1))) = uint8(c4)
	a4 = 2
	c5 = c2 - a4
	if a4 < c5 {
		ax = ax + a4
		ay = ay + 4
		c2 = c5
		goto cu
	}
	goto cq
cv:
	gI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gI)>>(uint(az)%32))&1 != 0 {
		c3 = az
		goto cx
	}
	goto cw
cy:
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>3)&8188)+uint32(_consts[64])))
	if int32(uint32(gJ)>>(uint(aA)%32))&1 != 0 {
		c4 = aA
		goto cA
	}
	goto cz
Z:
	aB = df
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aB)+64))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = gV - 1
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if dg != 0 {
		aB = dg
		goto cB
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	aD = dk
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = gY - 1
	dl = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if dl != 0 {
		aD = dl
		goto cC
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto ak
}
func Fn9649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bJ, e, bK, au, z, bL, u, av, A, aw, B, o, ax, ay, v int32
	var az, bM, aA, aB, aC, f, l, n, aD, w, C, D, aE, E, F, bN int32
	var aF, bO, aG, bP, aH, bQ, aI, aJ, bR, G, H, I, aK, bS, bT, bU int32
	var J, bV, d, aL, x, aM, bW, bX, bY, aN, K, bZ, b0, h, aO, aP int32
	var b1, aQ, aR, b2, b3, aS, L, aT, aU, aV, N, aW, aX, b4, O, aY int32
	var b5, P, aZ, b6, a0, i, Q, a1, a2, R, a3, a4, b7, S, a5, b8 int32
	var T, a6, b9, a7, a8, ca, a9, ba, bb, cb, cc, cd, q, U, ce, cf int32
	var cg, c, g, ch, bc, bd, be, ci, V, cj, y, bf, ck, W, X, cl int32
	var r, Y, bg, Z, bh, cm, cn, co, s, aa, bi, ab, bj, ac, ad, t int32
	var cp, bk, ae, af, cq, ag, cr, cs, j, ah, bl, bm, ai, bn, bo, ct int32
	var aj, bp, cu, ak, bq, cv, br, k, al, bs, bt, am, bu, bv, cw, an int32
	var bw, cx, ao, bx, cy, by, ap, bz, bA, bB, aq, bC, bD, cz, ar, bE int32
	var cA, as, bF, cB, bG int32
	var bH, bI, cC, cD, cE, p int64
	_, _ = bW, cn
	at = 0
	bJ = m.G0
	e = bJ - 304
	m.G0 = e
	bK = *(*int32)(unsafe.Add(a, uint32(l7)))
	if at < bK {
	} else {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(e)+296)) = bH
		au = 0
		*(*int32)(unsafe.Add(a, uint32(e)+292)) = au
		*(*uint8)(unsafe.Add(a, uint32(e)+256)) = uint8(au)
		*(*int32)(unsafe.Add(a, uint32(e)+252)) = 8
		*(*int64)(unsafe.Add(a, uint32(e)+240)) = bH
		*(*int32)(unsafe.Add(a, uint32(e)+248)) = e + 260
		m.StepsLeft = b - 1
		z = Fn9569(m, l1, e+240, l7)
		a = m.M
		b = m.StepsLeft
		bL = *(*int32)(unsafe.Add(a, uint32(z)))
		if bL != 2 {
			*(*int32)(unsafe.Add(a, uint32(l7))) = 16
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(z)+4))
			*(*int32)(unsafe.Add(a, uint32(l6)+16)) = u
			av = u * 768
			A = u * 12
			if 67108863 < uint32(A) {
				aw = -1
			} else {
				aw = av | 4
			}
			m.StepsLeft = b - 1
			B = Fn1061(m, aw)
			a = m.M
			b = m.StepsLeft
			if B == 0 {
				w = at
			} else {
				*(*int32)(unsafe.Add(a, uint32(B))) = A
				o = B + 4
				if u == 0 {
					w = o
				} else {
					ax = av + -64
					ay = (int32(uint32(ax)>>6) + 1) & 4
					if ay != 0 {
						v = o
						az = ay
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							*(*int32)(unsafe.Add(a, uint32(v))) = 25837860
							bM = 2
							*(*uint16)(unsafe.Add(a, uint32(v+4))) = uint16(bM)
							aA = v - -64
							aB = az - 1
							if aB != 0 {
								v = aA
								az = aB
								continue
							}
							break
							break
						}
						aC = aA
					} else {
						aC = o
					}
					if uint32(ax) < 448 {
						w = o
					} else {
						f = aC
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							l = 25837860
							*(*int32)(unsafe.Add(a, uint32(f))) = l
							n = 2
							*(*uint16)(unsafe.Add(a, uint32(f+452))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f+448))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+388))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f+384))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+324))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f+320))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+260))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f+256))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+196))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f+192))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+132))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f+128))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+68))) = uint16(n)
							*(*int32)(unsafe.Add(a, uint32(f - -64))) = l
							*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(n)
							aD = f + 512
							if aD != o+A<<6 {
								f = aD
								continue
							}
							break
							break
						}
						w = o
					}
				}
			}
			C = *(*int32)(unsafe.Add(a, uint32(l6)+20))
			if C == 0 {
			} else {
				D = C - 4
				aE = *(*int32)(unsafe.Add(a, uint32(D)))
				if aE != 0 {
					E = aE << 6
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						F = E + C
						*(*int32)(unsafe.Add(a, uint32(F+-64))) = 25837860
						bN = int32(*(*uint8)(unsafe.Add(a, uint32(F-60))))
						if bN&4 == 0 {
						} else {
							aF = F - 48
							bO = *(*int32)(unsafe.Add(a, uint32(aF)))
							aG = bO - 4
							bP = *(*int32)(unsafe.Add(a, uint32(aG)))
							aH = bP - 1
							*(*int32)(unsafe.Add(a, uint32(aG))) = aH
							if aH != 0 {
							} else {
								bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
								aI = bQ - 4
								if aI == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, aI)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						aJ = E + -64
						if aJ != 0 {
							E = aJ
							continue
						}
						break
						break
					}
				} else {
				}
				if D == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, D)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l6)+20)) = w
			bR = *(*int32)(unsafe.Add(a, uint32(l6)+16))
			if 0 < bR {
				G = 0
				H = G
				I = G
				aK = G
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					bS = *(*int32)(unsafe.Add(a, uint32(l6)+20))
					bT = *(*int32)(unsafe.Add(a, uint32(z)+8))
					bU = *(*int32)(unsafe.Add(a, uint32(bT+I)))
					J = 0
					bV = m.G0
					d = bV - 80
					m.G0 = d
					bI = 0
					*(*int64)(unsafe.Add(a, uint32(d)+64)) = bI
					*(*int32)(unsafe.Add(a, uint32(d)+60)) = J
					*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(J)
					aL = 8
					*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL
					*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
					x = d + 28
					*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
					aM = d + aL
					m.StepsLeft = b - 1
					bW = Fn9564(m, aM, bU, l7)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9563(m, aM, l7)
					a = m.M
					b = m.StepsLeft
					bX = 255
					*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bX)
					bY = 65535
					*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bY)
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
					*(*int32)(unsafe.Add(a, uint32(e))) = 25879776
					aN = *(*int32)(unsafe.Add(a, uint32(d)+60))
					if aN != 0 {
						K = aN
					} else {
						K = 8637602
					}
					*(*int32)(unsafe.Add(a, uint32(d)+72)) = K
					m.StepsLeft = b - 1
					bZ = Fn1018(m, K)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(d)+76)) = bZ
					cC = *(*int64)(unsafe.Add(a, uint32(d)+72))
					*(*int64)(unsafe.Add(a, uint32(d))) = cC
					m.StepsLeft = b - 1
					b0 = Fn9507(m, d, e)
					a = m.M
					b = m.StepsLeft
					if b0 == 0 {
						m.StepsLeft = b - 1
						h = Fn1061(m, 64)
						a = m.M
						b = m.StepsLeft
						if h != 0 {
							cD = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(h))) = cD
							aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
							*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
							aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
							*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
							b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
							*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(b1)
							if aO == x {
								aQ = h + 20
								*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
								aR = aP << 2
								if aR == 0 {
								} else {
									base.MemoryCopy(m, aQ, x, aR)
								}
							} else {
								b2 = 0
								*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(b2)
								*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8
								*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
							}
							b3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
							*(*int32)(unsafe.Add(a, uint32(h)+52)) = b3
							cE = *(*int64)(unsafe.Add(a, uint32(d)+64))
							*(*int64)(unsafe.Add(a, uint32(h)+56)) = cE
							aS = 0
							*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
							*(*int32)(unsafe.Add(a, uint32(d)+60)) = aS
						} else {
						}
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
					} else {
					}
					L = *(*int32)(unsafe.Add(a, uint32(d)+60))
					aT = 0
					if base.B2i32(L == aT)|base.B2i32(L == 25542640) == aT {
						m.StepsLeft = b - 1
						Fn1062(m, L)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
					if 0 < aU {
						aV = 0
						N = aV
						aW = aU
						aX = aV
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
							O = *(*int32)(unsafe.Add(a, uint32(b4+N)))
							aY = 0
							if base.B2i32(O == aY)|base.B2i32(O == 25542640) == aY {
								m.StepsLeft = b - 1
								Fn1062(m, O)
								a = m.M
								b = m.StepsLeft
								b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
								P = b5
							} else {
								P = aW
							}
							aZ = aX + 1
							if aZ < P {
								N = N + 4
								aW = P
								aX = aZ
								continue
							}
							break
							break
						}
					} else {
					}
					b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
					if b6 == 0 {
					} else {
						a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
						if a0 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, a0)
							a = m.M
							b = m.StepsLeft
						}
					}
					m.G0 = d + 80
					m.StepsLeft = b - 1
					Fn9634(m, l0, e, l2, l3, H+bS, l7)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(e))) = 25879776
					i = *(*int32)(unsafe.Add(a, uint32(e)+4))
					if i != 0 {
						Q = *(*int32)(unsafe.Add(a, uint32(i)+52))
						a1 = 0
						if base.B2i32(Q == a1)|base.B2i32(Q == 25542640) == a1 {
							m.StepsLeft = b - 1
							Fn1062(m, Q)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
						if 0 < a2 {
							R = 0
							a3 = a2
							a4 = 0
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								b7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
								S = *(*int32)(unsafe.Add(a, uint32(b7+R)))
								a5 = 0
								if base.B2i32(S == a5)|base.B2i32(S == 25542640) == a5 {
									m.StepsLeft = b - 1
									Fn1062(m, S)
									a = m.M
									b = m.StepsLeft
									b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
									T = b8
								} else {
									T = a3
								}
								a6 = a4 + 1
								if a6 < T {
									R = R + 4
									a3 = T
									a4 = a6
									continue
								}
								break
								break
							}
						} else {
						}
						b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
						if b9 == 0 {
						} else {
							a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
							if a7 == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, a7)
								a = m.M
								b = m.StepsLeft
							}
						}
						if i != 25542640 {
							m.StepsLeft = b - 1
							Fn1062(m, i)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
					} else {
					}
					a8 = aK + 1
					ca = *(*int32)(unsafe.Add(a, uint32(l6)+16))
					if a8 < ca {
						H = H + 768
						I = I + 4
						aK = a8
						continue
					}
					break
					break
				}
			} else {
			}
			a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
			ba = 2
			if a9 != 0 {
				bb = base.B2i32(a9 != ba)
			} else {
				bb = ba
			}
			cb = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[71])))
			m.StepsLeft = b - 1
			cc = Fn9670(m, l0, cb, l7)
			a = m.M
			b = m.StepsLeft
			cd = *(*int32)(unsafe.Add(a, uint32(l7)))
			if 0 < cd {
			} else {
				m.StepsLeft = b - 1
				q = Fn1061(m, 12)
				a = m.M
				b = m.StepsLeft
				if q == 0 {
					*(*int32)(unsafe.Add(a, uint32(l7))) = 7
				} else {
					*(*int32)(unsafe.Add(a, uint32(q)+8)) = cc
					*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
					*(*int32)(unsafe.Add(a, uint32(q))) = 25885352
					U = *(*int32)(unsafe.Add(a, uint32(l6)+264))
					if U != 0 {
						ce = *(*int32)(unsafe.Add(a, uint32(U)))
						cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
						m.StepsLeft = b - 1
						m.T0[cf].(func(*base.Module, int32))(m, U)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(l6)+264)) = q
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l6)+12)) = l5
			*(*int32)(unsafe.Add(a, uint32(l6)+8)) = l4
			cg = m.G0
			c = cg - 240
			m.G0 = c
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(c)+96)) = -2
			ch = 65533
			*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(ch)
			*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
			*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
			bc = 17
			*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(bc)
			*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(g)
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
			bd = 25879776
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd
			*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(bc)
			*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(g)
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = bd
			p = 0
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
			be = 2
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
			*(*int32)(unsafe.Add(a, uint32(c)+184)) = g
			*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
			*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(g)
			*(*int64)(unsafe.Add(a, uint32(c)+164)) = p
			*(*int32)(unsafe.Add(a, uint32(c)+140)) = be
			*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(g)
			*(*int64)(unsafe.Add(a, uint32(c)+128)) = 38654705671
			*(*int64)(unsafe.Add(a, uint32(c)+120)) = p
			ci = 65535
			*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(ci)
			*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(g)
			*(*int64)(unsafe.Add(a, uint32(c)+152)) = p
			*(*int64)(unsafe.Add(a, uint32(c)+144)) = p
			*(*int32)(unsafe.Add(a, uint32(c)+188)) = 3
			*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25543456
			*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(g)
			V = c + 192
			cj = m.G0
			y = cj - 32
			m.G0 = y
			bf = *(*int32)(unsafe.Add(a, _consts[72]))
			if bf == 0 {
				*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
				m.StepsLeft = b - 1
				ck = Fn8475(m, y+28)
				a = m.M
				b = m.StepsLeft
				W = ck
			} else {
				W = bf
			}
			if V == W {
			} else {
				X = c + 196
				cl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
				if cl != 2 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(V)+28))
					if r == 0 {
					} else {
						Y = *(*int32)(unsafe.Add(a, uint32(r)+8))
						bg = 0
						if base.B2i32(Y == bg)|base.B2i32(Y == 25542640) == bg {
							m.StepsLeft = b - 1
							Fn1062(m, Y)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
						bh = 0
						if base.B2i32(Z == bh)|base.B2i32(Z == 25542640) == bh {
							m.StepsLeft = b - 1
							Fn1062(m, Z)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if r == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, r)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cm = 0
				*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cm)
				m.StepsLeft = b - 1
				Fn8478(m, X, W+4)
				a = m.M
				b = m.StepsLeft
			}
			m.G0 = y + 32
			m.StepsLeft = b - 1
			cn = Fn9539(m, e, c+8, l0)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(V))) = 25543456
			co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
			if co != 2 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)+220))
				if s == 0 {
				} else {
					aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
					bi = 0
					if base.B2i32(aa == bi)|base.B2i32(aa == 25542640) == bi {
						m.StepsLeft = b - 1
						Fn1062(m, aa)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
					bj = 0
					if base.B2i32(ab == bj)|base.B2i32(ab == 25542640) == bj {
						m.StepsLeft = b - 1
						Fn1062(m, ab)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if s == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, s)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			ac = *(*int32)(unsafe.Add(a, uint32(c)+168))
			if ac != 0 {
				if ac != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, ac)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
			} else {
			}
			ad = *(*int32)(unsafe.Add(a, uint32(c)+156))
			if ad != 0 {
				if ad != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, ad)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
			} else {
			}
			t = *(*int32)(unsafe.Add(a, uint32(c)+148))
			if t == 0 {
			} else {
				cp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
				if cp == 0 {
				} else {
					bk = *(*int32)(unsafe.Add(a, uint32(t)))
					if bk == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, bk)
						a = m.M
						b = m.StepsLeft
					}
				}
				if t == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				}
			}
			ae = c + 36
			af = c + 24
			cq = *(*int32)(unsafe.Add(a, uint32(c)+120))
			switch cq - 1 {
			case 0, 1:
				ag = *(*int32)(unsafe.Add(a, uint32(c)+124))
				if ag == 0 {
				} else {
					cr = *(*int32)(unsafe.Add(a, uint32(ag)))
					cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
					m.StepsLeft = b - 1
					m.T0[cs].(func(*base.Module, int32))(m, ag)
					a = m.M
					b = m.StepsLeft
				}
			default:
			}
			*(*int32)(unsafe.Add(a, uint32(ae))) = 25879776
			j = *(*int32)(unsafe.Add(a, uint32(ae)+4))
			if j != 0 {
				ah = *(*int32)(unsafe.Add(a, uint32(j)+52))
				bl = 0
				if base.B2i32(ah == bl)|base.B2i32(ah == 25542640) == bl {
					m.StepsLeft = b - 1
					Fn1062(m, ah)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
				if 0 < bm {
					ai = 0
					bn = bm
					bo = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
						aj = *(*int32)(unsafe.Add(a, uint32(ct+ai)))
						bp = 0
						if base.B2i32(aj == bp)|base.B2i32(aj == 25542640) == bp {
							m.StepsLeft = b - 1
							Fn1062(m, aj)
							a = m.M
							b = m.StepsLeft
							cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
							ak = cu
						} else {
							ak = bn
						}
						bq = bo + 1
						if bq < ak {
							ai = ai + 4
							bn = ak
							bo = bq
							continue
						}
						break
						break
					}
				} else {
				}
				cv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
				if cv == 0 {
				} else {
					br = *(*int32)(unsafe.Add(a, uint32(j)+8))
					if br == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, br)
						a = m.M
						b = m.StepsLeft
					}
				}
				if j != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(af))) = 25879776
			k = *(*int32)(unsafe.Add(a, uint32(af)+4))
			if k != 0 {
				al = *(*int32)(unsafe.Add(a, uint32(k)+52))
				bs = 0
				if base.B2i32(al == bs)|base.B2i32(al == 25542640) == bs {
					m.StepsLeft = b - 1
					Fn1062(m, al)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
				if 0 < bt {
					am = 0
					bu = bt
					bv = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
						an = *(*int32)(unsafe.Add(a, uint32(cw+am)))
						bw = 0
						if base.B2i32(an == bw)|base.B2i32(an == 25542640) == bw {
							m.StepsLeft = b - 1
							Fn1062(m, an)
							a = m.M
							b = m.StepsLeft
							cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
							ao = cx
						} else {
							ao = bu
						}
						bx = bv + 1
						if bx < ao {
							am = am + 4
							bu = ao
							bv = bx
							continue
						}
						break
						break
					}
				} else {
				}
				cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
				if cy == 0 {
				} else {
					by = *(*int32)(unsafe.Add(a, uint32(k)+8))
					if by == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, by)
						a = m.M
						b = m.StepsLeft
					}
				}
				if k != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, k)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(af)+4)) = 0
			} else {
			}
			m.G0 = c + 240
			m.StepsLeft = b - 1
			Fn9546(m, l6+24, e)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn9547(m, e)
			a = m.M
			b = m.StepsLeft
		}
		ap = *(*int32)(unsafe.Add(a, uint32(e)+292))
		bz = 0
		if base.B2i32(ap == bz)|base.B2i32(ap == 25542640) == bz {
			m.StepsLeft = b - 1
			Fn1062(m, ap)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		bA = *(*int32)(unsafe.Add(a, uint32(e)+244))
		if 0 < bA {
			bB = 0
			aq = bB
			bC = bA
			bD = bB
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				cz = *(*int32)(unsafe.Add(a, uint32(e)+248))
				ar = *(*int32)(unsafe.Add(a, uint32(cz+aq)))
				bE = 0
				if base.B2i32(ar == bE)|base.B2i32(ar == 25542640) == bE {
					m.StepsLeft = b - 1
					Fn1062(m, ar)
					a = m.M
					b = m.StepsLeft
					cA = *(*int32)(unsafe.Add(a, uint32(e)+244))
					as = cA
				} else {
					as = bC
				}
				bF = bD + 1
				if bF < as {
					aq = aq + 4
					bC = as
					bD = bF
					continue
				}
				break
				break
			}
		} else {
		}
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
		if cB == 0 {
		} else {
			bG = *(*int32)(unsafe.Add(a, uint32(e)+248))
			if bG == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bG)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = e + 304
	m.StepsLeft = b
	return
}
func Fn10718(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bV, c, bW, bX, ap, bY, bZ, e, P, Q, aq, R, S, A, ar, T int32
	var b0, b1, w, b2, as, b3, b4, h, b5, at, b6, b7, b8, au, av, B int32
	var b9, aw, U, ax, C, ay, ca, cb, cc, az, D, aA, cd, V, aB, E int32
	var aC, aD, ce, aE, d, p, cf, cg, ch, u, g, aF, F, ci, aG, cj int32
	var ck, i, W, cl, X, cm, Y, aH, Z, aa, aI, cn, aJ, aK, aL, aM int32
	var aN, aO, aP, j, k, aQ, co, aR, cp, aS, cq, aT, cr, G, cs, ct int32
	var cu, cv, aU, aV, aW, cw, cx, cy, aX, cz, aY, cA, aZ, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, a0, cN, ab, r, a1, cO, ac int32
	var f, cP, l, ad, cQ, ae, cR, af, a2, ag, ah, a3, cS, a4, a5, a6 int32
	var a7, a8, a9, ba, n, o, bb, cT, bc, cU, bd, cV, be, cW, H, cX int32
	var cY, cZ, c0, bf, bg, bh, c1, c2, c3, bi, c4, bj, c5, bk, c6, bl int32
	var ai, bm, bn, I, J, aj, ak, c7, bo, c8, bp, K, c9, bq, al, br int32
	var bs, bt, da, db, bu, dc, dd, de, am, an, bv, bw, bx, by, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, bz, dr, bA, ds, bB, bC int32
	var s, dt, du, dv, bD, dw, L, dx, ao, q, dy, bE, bF, dz, x, v int32
	var dA, bG, bH, bI, y, dB, dC, N, bJ, dD, dE, dF, bK, O, dG, z int32
	var dH, dI, dJ, dK, t, dL, dM, dN, bL, dO, bM, dP, dQ, dR, bN, dS int32
	var dT, dU, dV, dW, bO, dX, bP, dY, bQ, dZ, d0, bR, d1, d2, d3, d4 int32
	var d5, bS, d6, bT, d7, bU, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg int64
	_, _, _ = do, dI, dP
	bV = m.G0
	c = bV - 96
	m.G0 = c
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if bW == 0 {
		goto t
	}
u:
	m.G0 = c + 96
	m.StepsLeft = b
	return
t:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25907844
	ap = 0
	bY = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bZ <= ap {
		goto v
	}
w:
	w = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b2 <= 0 {
		goto x
	}
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b3 = 8637602
	b4 = m.G0
	h = b4 - 144
	m.G0 = h
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b5 {
		goto e
	}
	at = h + 32
	base.MemoryFill(m, at, int32(0), int32(112))
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if b6 != 0 {
		goto z
	}
	au = as
A:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, au, h+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
B:
	av = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if av != 0 {
		goto C
	}
D:
	U = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ax = 0
	if base.B2i32(U == ax)|base.B2i32(U == 25542640) == ax {
		goto E
	}
F:
	C = *(*int32)(unsafe.Add(a, uint32(h)+48))
	ay = 0
	if base.B2i32(C == 25542640)|base.B2i32(C == ay)|base.B2i32(C == h+52) == ay {
		goto G
	}
H:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if ca != 19700503 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if cb != 19641227 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, h+32)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = h + 144
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cc {
		goto f
	}
	az = c + 26
	D = -1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	V = D*12 + 8
	aB = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aB + 1
	if cd <= E {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = V + 12
	ce = *(*int32)(unsafe.Add(a, uint32(aC+V+4)))
	if ce < 0 {
		V = aD
		aB = E
		goto I
	}
	aE = aD + aC
	d = *(*int32)(unsafe.Add(a, uint32(aE-4)))
	if d == 25908492 {
		D = E
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = b - 1
	cf = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	if uint32(cf) < 5 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if cg^1635018093|(ch^58) != 0 {
		goto n
	}
	u = d + 4
	g = c + 20
	aF = 5
	F = p + aF
	m.StepsLeft = b - 1
	ci = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	aG = ci - aF
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if F != 0 {
		goto K
	}
g:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cE == 25908490 {
		goto L
	}
M:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 25908490 {
		goto N
	}
O:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cG == 25908490 {
		goto P
	}
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cH == 25908490 {
		goto R
	}
S:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cI == 25908490 {
		goto T
	}
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cJ == 25908490 {
		goto V
	}
W:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cK == 25908490 {
		goto X
	}
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cL {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, _consts[74]))
	if cM == 0 {
		goto Z
	}
aa:
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a0 != 0 {
		goto ab
	}
	ab = 0
ac:
	ea = *(*int64)(unsafe.Add(a, uint32(u)))
	eb = *(*int64)(unsafe.Add(a, uint32(d+12)))
	ec = *(*int64)(unsafe.Add(a, uint32(d+20)))
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(d+28))))
	if ea|eb|(ec|ed) == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto ae
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(a1)
	ee = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(r))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eg
	cO = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cO
	*(*uint8)(unsafe.Add(a, uint32(r)+29)) = uint8(a1)
	ac = r
af:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ac
	m.StepsLeft = b - 1
	Fn8594(m, c+92, cD, c+4, c, 3, l1)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if d4&4 == 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bS = d5 - 4
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bU = d7 - 4
	if bU == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d8 <= 0 {
		D = E
		goto m
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25907844
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn8591(m, d9)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	Q = P * 12
	if Q == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R == 0 {
		goto ai
	}
	S = R
aj:
	A = S
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 0
	ar = A + 12
	if uint32(ar) < uint32(Q+S) {
		A = ar
		goto ak
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(P), float32(0.5)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T < b1 {
		goto p
	}
	w = e
	goto l
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	w = 0
	goto l
p:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto p
ah:
	aq = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	S = aq
	goto aj
x:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 6453
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 6414
	goto y
z:
	m.StepsLeft = b - 1
	b7 = Fn8850(m, as, b3, at, l1)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b8 {
		goto B
	}
	au = b7
	goto A
C:
	B = av
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+64))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = b9 - 1
	aw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aw != 0 {
		B = aw
		goto al
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto H
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto o
J:
	bC = 0
	m.StepsLeft = b - 1
	s = Fn10594(m, 1, bC, l1)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dt <= bC {
		goto am
	}
	if s == 0 {
		goto f
	}
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto f
n:
	f = c + 20
	cP = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if p != 0 {
		goto an
	}
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(c)+24)))
	if ai < 0 {
		goto ao
	}
	bm = ai >> 5
ap:
	if 0 < bm {
		goto aq
	}
ar:
	by = d + 4
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+44))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dh == 25908490 {
		goto as
	}
at:
	di = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if di == 25908490 {
		goto au
	}
av:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dj == 25908490 {
		goto aw
	}
ax:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dk == 25908490 {
		goto ay
	}
az:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dl == 25908490 {
		goto aA
	}
aB:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dm == 25908490 {
		goto aC
	}
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dn == 25908490 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	do = Fn10704(m, dg, by, f, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dp&4 == 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = dq - 4
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dr - 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bB = ds - 4
	if bB == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	if aG < 0 {
		goto aG
	}
	i = aG
aH:
	W = 0
	m.StepsLeft = b - 1
	cl = Fn8754(m, g, i, i, W, W, W)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cl != 0 {
		goto aI
	}
	if X&4 == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cz - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = cA - 4
	if aZ == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
i:
	cB = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto g
aG:
	m.StepsLeft = b - 1
	ck = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	i = ck
	goto aH
aI:
	if 0 < i {
		goto aJ
	}
	aW = X
aK:
	cw = aW&31 | i<<5
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cw)
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	cx = aV | 65504
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cx)
	goto g
aJ:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if X&2 != 0 {
		goto aM
	}
	Y = cm
aN:
	aH = i & 7
	if aH == 0 {
		goto aO
	}
	Z = F
	aa = Y
	aI = aH
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(cn)
	aJ = aa + 2
	aK = 1
	aL = Z + aK
	aM = aI - aK
	if aM != 0 {
		Z = aL
		aa = aJ
		aI = aM
		goto aP
	}
	aN = aL
	aO = aJ
	aP = i & -8
aQ:
	if 8 <= uint32(i) {
		goto aR
	}
aS:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if 1023 < uint32(i) {
		goto aL
	}
	aW = aV
	goto aK
aM:
	Y = c + 26
	goto aN
aO:
	aN = F
	aO = Y
	aP = i
	goto aQ
aR:
	j = aN
	k = aO
	aQ = aP + 8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(co)
	aR = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+aR))) = uint16(cp)
	aS = 4
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j+aR))))
	*(*uint16)(unsafe.Add(a, uint32(k+aS))) = uint16(cq)
	aT = 6
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+aT))) = uint16(cr)
	G = 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j+aS))))
	*(*uint16)(unsafe.Add(a, uint32(k+G))) = uint16(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(k+10))) = uint16(ct)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j+aT))))
	*(*uint16)(unsafe.Add(a, uint32(k+12))) = uint16(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(k+14))) = uint16(cv)
	aU = aQ - G
	if G < aU {
		j = j + G
		k = k + 16
		aQ = aU
		goto aT
	}
	goto aS
L:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	m.StepsLeft = b - 1
	Fn10822(m)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	cN = Fn8593(m, a0, g)
	a = m.M
	b = m.StepsLeft
	ab = cN
	goto ac
ad:
	ac = 25907828
	goto af
an:
	m.StepsLeft = b - 1
	l = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	ad = 0
	m.StepsLeft = b - 1
	cQ = Fn8754(m, f, l, l, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cQ != 0 {
		goto aU
	}
	if ae&4 == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	if bj != 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = c5 - 4
	if bk == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
j:
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto h
aU:
	if 0 < l {
		goto aV
	}
	bh = ae
aW:
	c1 = bh&31 | l<<5
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(c1)
	goto h
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	c2 = bg | 65504
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(c2)
	goto h
aV:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae&2 != 0 {
		goto aY
	}
	af = cR
aZ:
	a2 = l & 7
	if a2 == 0 {
		goto a0
	}
	ag = p
	ah = af
	a3 = a2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cS)
	a4 = ah + 2
	a5 = 1
	a6 = ag + a5
	a7 = a3 - a5
	if a7 != 0 {
		ag = a6
		ah = a4
		a3 = a7
		goto a1
	}
	a8 = a6
	a9 = a4
	ba = l & -8
a2:
	if 8 <= uint32(l) {
		goto a3
	}
a4:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 1023 < uint32(l) {
		goto aX
	}
	bh = bg
	goto aW
aY:
	af = c + 26
	goto aZ
a0:
	a8 = p
	a9 = af
	ba = l
	goto a2
a3:
	n = a8
	o = a9
	bb = ba + 8
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cT)
	bc = 2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	*(*uint16)(unsafe.Add(a, uint32(o+bc))) = uint16(cU)
	bd = 4
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(n+bc))))
	*(*uint16)(unsafe.Add(a, uint32(o+bd))) = uint16(cV)
	be = 6
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	*(*uint16)(unsafe.Add(a, uint32(o+be))) = uint16(cW)
	H = 8
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(n+bd))))
	*(*uint16)(unsafe.Add(a, uint32(o+H))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+be))))
	*(*uint16)(unsafe.Add(a, uint32(o+12))) = uint16(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+14))) = uint16(c0)
	bf = bb - H
	if H < bf {
		n = n + H
		o = o + 16
		bb = bf
		goto a5
	}
	goto a4
ao:
	bm = bl
	goto ap
aq:
	bn = 0
	I = ai
	J = bn
	aj = bl
	ak = bn
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if I&2 != 0 {
		goto a7
	}
	bo = c7
a8:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bo+ak))))
	if c8 == 58 {
		goto a9
	}
	am = I
	an = aj
ba:
	bv = J + 1
	bw = base.I32_extend16_s(am)
	if bw < 0 {
		goto bb
	}
	bx = bw >> 5
bc:
	if bv < bx {
		I = am
		J = bv
		aj = an
		ak = ak + 2
		goto a6
	}
	goto ar
a7:
	bo = az
	goto a8
a9:
	bp = -1
	K = 0
	m.StepsLeft = b - 1
	c9 = Fn8754(m, f, bp, bp, 1, K, K)
	a = m.M
	b = m.StepsLeft
	bq = base.I32_extend16_s(I)
	if bq < K {
		goto bd
	}
	al = bq >> 5
be:
	br = 0
	if base.B2i32(c9 == K)|base.B2i32(al <= br) == br {
		goto bf
	}
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	am = de
	an = dd
	goto ba
bd:
	al = aj
	goto be
bf:
	bs = al - 1
	if uint32(J) < uint32(bs) {
		goto bh
	}
	bt = bs
bi:
	da = *(*int32)(unsafe.Add(a, uint32(c)+36))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if db&2 != 0 {
		goto bj
	}
	bu = da
bk:
	dc = 47
	*(*uint16)(unsafe.Add(a, uint32(bt<<1+bu))) = uint16(dc)
	goto bg
bh:
	bt = J
	goto bi
bj:
	bu = az
	goto bk
bb:
	bx = an
	goto bc
as:
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto aF
am:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+28))
	m.StepsLeft = b - 1
	bD = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, s, l1)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dw {
		goto c
	}
	L = bD
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	ao = 0
	m.StepsLeft = b - 1
	q = Fn8750(m, c+20, L, ao)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bE&17 != 0 {
		z = ao
		goto d
	}
	bF = q + 6
	dz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = base.I32_extend16_s(bE)
	if x < 0 {
		goto bm
	}
	v = x >> 5
bn:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = x & 2
	if bG != 0 {
		goto bo
	}
	bH = dA
bp:
	if v < bH {
		goto bq
	}
	if v == 2147483647 {
		z = ao
		goto d
	}
q:
	N = 0
	bJ = 1
	m.StepsLeft = b - 1
	dD = Fn8754(m, q, v+bJ, -1, bJ, N, N)
	a = m.M
	b = m.StepsLeft
	if dD == N {
		z = N
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dF&2 != 0 {
		goto br
	}
	bK = dE
bs:
	O = bK
r:
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(O+v<<1))) = uint16(dG)
	z = O
d:
	m.StepsLeft = b - 1
	dH = Fn8593(m, dy, z)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	dI = Fn10702(m, l0, L, l1)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+24))
	m.StepsLeft = b - 1
	t = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, l0, L, l1)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dL <= 0 {
		goto bt
	}
	if t == 0 {
		goto s
	}
b:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dV&4 == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = dW - 4
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dX - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bQ = dY - 4
	if bQ == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
k:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+28))
	m.StepsLeft = b - 1
	bR = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, s, l1)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d1 <= 0 {
		L = bR
		goto bl
	}
	goto c
bm:
	v = dz
	goto bn
bo:
	bH = 29
	goto bp
bq:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bG != 0 {
		goto bu
	}
	y = bI
bv:
	if x&8 != 0 {
		goto bw
	}
	if x&4 == 0 {
		O = y
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bI-4)))
	if dC != 1 {
		goto q
	}
	O = y
	goto r
bu:
	y = bF
	goto bv
bw:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(y+v<<1))))
	if dB != 0 {
		goto q
	}
	z = y
	goto d
br:
	bK = bF
	goto bs
bt:
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+28))
	m.StepsLeft = b - 1
	bL = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, t, l1)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dO {
		goto b
	}
	bM = bL
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dP = Fn10703(m, l0, bM, l1)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+28))
	m.StepsLeft = b - 1
	bN = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, t, l1)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dS <= 0 {
		bM = bN
		goto bx
	}
	goto b
	goto b
}
func Fn10840(m *base.Module, l0 float64) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j := m.M
	var aE, b, c, a, aF, I, J, K, L, w, N, O, x, aG int32
	var y int64
	var P, e, Q, R, S, z, T, U, V, k, s, W, X, Y, p, Z float64
	var aa, ab, A, ac, t, B, C, ad, ae, af, ag, ah, aH, ai, aI, aj float64
	var D, ak, al, am, E, an, ao, aJ, n, o, F, ap, aq, ar, u, as float64
	var at, f, au, av, aw, q, G, h, ax, r, H, i, ay, v, az, aA float64
	var g, aB, aC, aD, l float64
	_, _ = aF, aG
	aE = m.G0
	b = aE - 48
	m.G0 = b
	y = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(y) >> 32))
	a = c & 2147483647
	if uint32(a) <= 1072243195 {
		goto j
	}
	if 2146435072 <= uint32(a) {
		l = base.F64_sub(l0, l0)
		goto a
	}
	if uint32(a) <= 1074752122 {
		goto k
	}
	if uint32(a) <= 1075594811 {
		goto l
	}
	if 1094263290 < uint32(a) {
		goto m
	}
b:
	I = int32(uint32(a) >> 20)
	k = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	s = base.F64_add(l0, base.F64_mul(k, float64(-1.5707963267341256)))
	W = base.F64_mul(k, float64(6.077100506506192e-11))
	X = base.F64_sub(s, W)
	if I-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(X))>>52))&2047 < 17 {
		t = X
		B = s
		C = W
		goto c
	}
	Y = base.F64_mul(k, float64(6.077100506303966e-11))
	p = base.F64_sub(s, Y)
	Z = base.F64_sub(base.F64_mul(k, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(s, p), Y))
	aa = base.F64_sub(p, Z)
	if I-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aa))>>52))&2047 < 50 {
		goto n
	}
	ab = base.F64_mul(k, float64(2.0222662487111665e-21))
	A = base.F64_sub(p, ab)
	ac = base.F64_sub(base.F64_mul(k, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(p, A), ab))
	t = base.F64_sub(A, ac)
	B = A
	C = ac
c:
	n = t
	x = base.I32_trunc_sat_f64_s(k)
	o = base.F64_sub(base.F64_sub(B, t), C)
d:
	switch x&3 - 1 {
	case 0:
		r = n
		H = o
		goto e
	case 1:
		u = n
		as = o
		goto f
	case 2:
		q = n
		G = o
		goto g
	default:
		v = n
		az = o
	}
o:
	aA = float64(1)
	g = base.F64_mul(v, v)
	aB = base.F64_mul(g, float64(0.5))
	aC = base.F64_sub(aA, aB)
	aD = base.F64_mul(g, g)
	l = base.F64_add(aC, base.F64_add(base.F64_sub(base.F64_sub(aA, aC), aB), base.F64_sub(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(aD, aD), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(v, az))))
a:
	m.G0 = b + 48
	m.StepsLeft = d
	return l
j:
	if uint32(a) <= 1044816029 {
		goto p
	}
q:
	P = float64(1)
	e = base.F64_mul(l0, l0)
	Q = base.F64_mul(e, float64(0.5))
	R = base.F64_sub(P, Q)
	S = base.F64_mul(e, e)
	l = base.F64_add(R, base.F64_add(base.F64_sub(base.F64_sub(P, R), Q), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(S, S), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, math.Float64frombits(uint64(0x8000000000000000))))))
	goto a
p:
	if base.I32_trunc_sat_f64_s(l0) == 0 {
		l = float64(1)
		goto a
	}
	goto q
e:
	i = base.F64_mul(r, r)
	ay = base.F64_mul(r, i)
	l = base.F64_neg(base.F64_sub(r, base.F64_add(base.F64_mul(ay, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(i, base.F64_sub(base.F64_mul(H, float64(0.5)), base.F64_mul(ay, base.F64_add(base.F64_mul(base.F64_mul(i, base.F64_mul(i, i)), base.F64_add(base.F64_mul(i, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), H))))
	goto a
g:
	h = base.F64_mul(q, q)
	ax = base.F64_mul(q, h)
	l = base.F64_sub(q, base.F64_add(base.F64_mul(ax, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(h, base.F64_sub(base.F64_mul(G, float64(0.5)), base.F64_mul(ax, base.F64_add(base.F64_mul(base.F64_mul(h, base.F64_mul(h, h)), base.F64_add(base.F64_mul(h, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), G)))
	goto a
f:
	at = float64(1)
	f = base.F64_mul(u, u)
	au = base.F64_mul(f, float64(0.5))
	av = base.F64_sub(at, au)
	aw = base.F64_mul(f, f)
	l = base.F64_neg(base.F64_add(av, base.F64_add(base.F64_sub(base.F64_sub(at, av), au), base.F64_sub(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(aw, aw), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(u, as)))))
	goto a
r:
	aG = base.B2i32(0 < c)
	if 0 < c {
		goto s
	}
	F = float64(1.2154201013012384e-10)
t:
	if 0 < c {
		goto u
	}
	ap = float64(3.1415926534682512)
v:
	aq = base.F64_add(l0, ap)
	ar = base.F64_add(F, aq)
	u = ar
	as = base.F64_add(F, base.F64_sub(aq, ar))
	goto f
w:
	aJ = *(*float64)(unsafe.Add(j, uint32(b)+8))
	n = ai
	x = O
	o = aJ
	goto d
h:
	an = base.F64_add(l0, am)
	ao = base.F64_add(an, E)
	q = ao
	G = base.F64_add(E, base.F64_sub(an, ao))
	goto g
x:
	am = float64(-4.712388980202377)
	E = float64(-1.8231301519518578e-10)
	goto h
i:
	ak = base.F64_add(l0, aj)
	al = base.F64_add(ak, D)
	r = al
	H = base.F64_add(D, base.F64_sub(ak, al))
	goto e
y:
	aj = float64(-1.5707963267341256)
	D = float64(-6.077100506506192e-11)
	goto i
m:
	J = 20
	K = int32(uint32(a)>>(uint(J)%32)) - 1046
	ad = base.F64_reinterpret_i64(y&4294967295 | base.I64_extend_i32_u(a-K<<(uint(J)%32))<<32)
	ae = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ad))
	*(*float64)(unsafe.Add(j, uint32(b)+16)) = ae
	af = float64(1.6777216e+07)
	ag = base.F64_mul(base.F64_sub(ad, ae), af)
	ah = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ag))
	*(*float64)(unsafe.Add(j, uint32(b)+24)) = ah
	*(*float64)(unsafe.Add(j, uint32(b)+32)) = base.F64_mul(base.F64_sub(ag, ah), af)
	L = 4
	w = b + 32
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	N = L - 1
	aH = *(*float64)(unsafe.Add(j, uint32(w)))
	if base.F64_eq(aH, float64(0)) != 0 {
		L = N
		w = w - 8
		goto z
	}
	m.StepsLeft = d - 1
	O = Fn10841(m, b+16, b, K, N)
	j = m.M
	d = m.StepsLeft
	ai = *(*float64)(unsafe.Add(j, uint32(b)))
	if 0 <= y {
		goto w
	}
	aI = *(*float64)(unsafe.Add(j, uint32(b)+8))
	n = base.F64_neg(ai)
	x = 0 - O
	o = base.F64_neg(aI)
	goto d
k:
	if c&1048575 == 598523 {
		goto b
	}
	if 1073928572 < uint32(a) {
		goto r
	}
	if 0 < c {
		goto y
	}
	am = float64(1.5707963267341256)
	E = float64(6.077100506506192e-11)
	goto h
l:
	if uint32(a) <= 1075183036 {
		goto A
	}
	if a == 1075388923 {
		goto b
	}
	aF = base.B2i32(0 < c)
	if 0 < c {
		goto B
	}
	z = float64(2.430840202602477e-10)
C:
	if 0 < c {
		goto D
	}
	T = float64(6.2831853069365025)
E:
	U = base.F64_add(l0, T)
	V = base.F64_add(z, U)
	v = V
	az = base.F64_add(z, base.F64_sub(U, V))
	goto o
A:
	if a == 1074977148 {
		goto b
	}
	if 0 < c {
		goto x
	}
	aj = float64(4.712388980202377)
	D = float64(1.8231301519518578e-10)
	goto i
B:
	z = float64(-2.430840202602477e-10)
	goto C
D:
	T = float64(-6.2831853069365025)
	goto E
n:
	t = aa
	B = p
	C = Z
	goto c
s:
	F = float64(-1.2154201013012384e-10)
	goto t
u:
	ap = float64(-3.1415926534682512)
	goto v
}
