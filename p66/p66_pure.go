//go:build !arm64 && !amd64

package p66

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p65"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn174(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 == l1)
}
func Fn1090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, h, S, T, C, e, D, f, U, o, p, i, V, k, q int32
	var W, w, r, X, E, x, Y, Z, aa, ab, ac, l, n, ad, F, y int32
	var G, z, H, I, A, J, ae, af, ag, K, L, N, j, s, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, O, c, t, u, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, v, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, B, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, P int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ab, ag, aj, am, ap, as, av, ay, aB, aE, aH, aK, aN, aQ, aT, aW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZ, a2, a5, a8, bb, be, bh, bk, bn, bq, bt, bw, bz, bC, bF, bI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bL, bO, bR, bU, bX, b0, b3, b6, b9, cc, cf, ci, cl, co, cr, cu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cx, cA, cD, cG, cJ, cM, cP, cS, cV, cY, c1, c4, c7, da, dd, dg
	_, _, _, _, _, _, _ = dj, dm, dp, ds, dv, dy, dB
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if S != l1 {
		goto a
	}
	T = m.G0
	C = 32
	e = T - C
	m.G0 = e
	D = h + 664
	f = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+80)))
	if f != 0 {
		goto d
	}
	o = 0
e:
	p = f + o<<2
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	i = p + o*24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	if f == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(V) {
		w = f
		r = p
		goto b
	}
	k = f + 4
	q = o<<2 + f + 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(q) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(W) < 2 {
		k = k + 4
		q = q + 24
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	w = k
	r = q
b:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h + 744
	if r != i {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	m.StepsLeft = b - 1
	Fn5656(m, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 32
	F = *(*int32)(unsafe.Add(a, uint32(h)+824))
	if F == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+820))
	G = F << 3
	z = G - 8
	H = 24
	if z&H != H {
		goto k
	}
	N = y
l:
	if uint32(z) < 24 {
		goto c
	}
	j = N
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 8461365
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l0, j+4, s)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l0, j+12, s)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, j+20, s)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l0, j+28, s)
	a = m.M
	b = m.StepsLeft
	O = j + 32
	if O != G+y {
		j = O
		goto m
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	t = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = c + t
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, 8454193)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l0, u+4, 8468112)
	a = m.M
	b = m.StepsLeft
	if t == 768 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l0, u+8, 8454193)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l0, u+12, 8468112)
	a = m.M
	b = m.StepsLeft
	t = t + 16
	goto n
a:
	m.StepsLeft = b
	return
d:
	o = int32(1) << (uint(C-U) % 32)
	goto e
f:
	w = 0
	r = p
	goto b
i:
	E = w
	x = r
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l0, x+8, 8519829)
	a = m.M
	b = m.StepsLeft
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	l = x + 24
	n = E + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	if uint32(i) <= uint32(l) {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ad) < 2 {
		l = l + 24
		n = n + 4
		goto q
	}
r:
	if l != i {
		E = n
		x = l
		goto p
	}
	goto j
k:
	I = 3
	A = y
	J = 0 - (int32(uint32(z)>>(uint(I)%32))+1)&I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, A+4, 8461365)
	a = m.M
	b = m.StepsLeft
	K = A + 8
	L = J + 1
	if L != 0 {
		A = K
		J = L
		goto s
	}
	N = K
	goto l
o:
	d = 8468138
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+776, d)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+780, d)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+784, d)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+788, d)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+792, d)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+796, d)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+800, d)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+804, d)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+808, d)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+812, d)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+816, d)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+820, d)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+824, d)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+828, d)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+832, 8508254)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+836, 8402854)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+840, 8394407)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+844, 8463380)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+848, 8463405)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+852, 8441475)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+856, 8397178)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+860, 8455735)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+864, 8482058)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	m.StepsLeft = b - 1
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+868, 8454314)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	m.StepsLeft = b - 1
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+872, 8508604)
	a = m.M
	b = m.StepsLeft
	g = 8508776
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+876, g)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	m.StepsLeft = b - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+880, g)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+884, g)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+888, g)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+892, g)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	m.StepsLeft = b - 1
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+896, g)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+900, g)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	m.StepsLeft = b - 1
	cf = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+904, 8508726)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	m.StepsLeft = b - 1
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+908, 8508700)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	m.StepsLeft = b - 1
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+912, 8508748)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	m.StepsLeft = b - 1
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+916, 8508680)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+920))
	if v != 0 {
		goto t
	}
u:
	B = 8538167
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+20))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+924, B)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+928, B)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+932, B)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+24))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+956, 8538744)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+960, 8538711)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+964, 8537968)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+968, 8537936)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+24))
	m.StepsLeft = b - 1
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+972, 8539070)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	m.StepsLeft = b - 1
	cY = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+976, 8538227)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+980, 8538996)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+984, 8538007)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+24))
	m.StepsLeft = b - 1
	c7 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+988, 8539032)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+992, 8538397)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	m.StepsLeft = b - 1
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+996, 8538630)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+12))
	m.StepsLeft = b - 1
	dg = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+936 - -64, 8538775)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+28))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1004, 8538365)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	m.StepsLeft = b - 1
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1008, 8502634)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	m.StepsLeft = b - 1
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1012, 8502632)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	m.StepsLeft = b - 1
	ds = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1016, 8502573)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	m.StepsLeft = b - 1
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1020, 8502553)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	m.StepsLeft = b - 1
	dy = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1024, 8538571)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+1028, 8519893)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, l0, v+100, 8407371)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+24))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, l0, v+104, 8519940)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+24))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, l0, v+116, 8407389)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, ds, c, g, dt, du, dv, br, dw, dx, dy, z, dz, dA, dB, dC int32
	var dD, as, bs, bt, dE, dF, G, bu, dG, bv, at, dH, dI, dJ, au, av int32
	var dK, bw, dL, dM, dN, dO, dP, dQ, bx, by, bz, bA, bB, dR, i, bC int32
	var dS, dT, dU, bD, dV, bE, dW, d, aw, dX, A, dY, dZ, H, bF, d0 int32
	var I, bG, ax, bH, bI, ay, bJ, bK, az, n, aA, d1, d2, aB, J, bL int32
	var d3, K, bM, L, bN, N, aC, bO, d4, d5, aD, bP, d6, d7, aE, O int32
	var bQ, aF, aG, d8, d9, aH, ea, bR, bS, eb, bT, ec, aI, aJ, bU, bV int32
	var o, aK, ed, ee, aL, P, bW, ef, Q, bX, R, bY, S, aM, bZ, eg int32
	var eh, aN, ei, b0, ej, ek, b1, el, e, em, en, b2, b3, p, eo, ep int32
	var b4, eq, er, es, et, h, b5, eu, ev, b6, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, B, b7, b8, b9, aO, eF, ca, eG, j, eH, cb, cc, eI int32
	var T, k, eJ, cd, eK, U, ce, aP, cf, cg, aQ, ch, ci, aR, q, aS int32
	var eL, eM, aT, V, cj, eN, W, ck, X, cl, Y, aU, cm, eO, eP, aV int32
	var eQ, cn, eR, co, cp, aW, cq, eS, aX, C, aY, eT, cr, cs, eU, ct int32
	var eV, eW, cu, aZ, eX, a0, a1, cv, eY, cw, cx, cy, eZ, a2, a3, r int32
	var cz, cA, e0, Z, cB, a4, cC, cD, a5, cE, cF, a6, s, a7, e1, e2 int32
	var a8, aa, cG, e3, ab, cH, ac, cI, ad, a9, cJ, e4, e5, ba, e6, e7 int32
	var e8, D, bb, cK, cL, e9, cM, t, l, u, cN, fa, cO, fb, bc, bd int32
	var cP, cQ, v, be, fc, fd, bf, ae, cR, fe, af, cS, ag, cT, ah, bg int32
	var cU, ff, fg, bh, fh, cV, fi, fj, cW, w, ai, bi, fk, fl, aj, ak int32
	var cX, fm, cY, fn, fo, x, al, cZ, c0, c1, am, an, c2, c3, c4, fp int32
	var fq, bj, bk, bl, c5, f, c6, E, bm, c7, c8, F, c9, fr, fs, da int32
	var ao, db, dc, ft, dd, bn, de, df, fu, fv, fw, fx, fy, fz, dg, y int32
	var fA, fB, bo, fC, fD, fE, fF, ap, fG, dh, fH, aq, fI int32
	var bp, di, dj, fJ, fK, bq, dk, dl, fL, fM, fN, dm, dn, do, fO, fP int64
	var dp, fQ, fR, dq, fS, fT, fU, dr, fV, fW, fX int64
	_, _, _ = dx, dA, fC
	ar = 0
	ds = m.G0
	c = ds - 176
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	if g != 0 {
		goto B
	}
C:
	if l1 != 0 {
		goto D
	}
	as = 8637704
E:
	bp = *(*int64)(unsafe.Add(a, uint32(as)))
	di = bp & -4294967296
	if di == -498216206336 {
		goto F
	}
	if bp&-17179869184 == -532575944704 {
		goto G
	}
	m.StepsLeft = b - 1
	dF = Fn6871(m, l0, as)
	a = m.M
	b = m.StepsLeft
	G = dF
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	bu = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + bu
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dG
	if G == 0 {
		y = ar
		goto c
	}
	bv = c + 20
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if dH&16 == 0 {
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if dI&4 != 0 {
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(dJ)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av != 0 {
		goto I
	}
	if au != 25380952 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	dP = Fn1832(m, l0, bv, 24, l2)
	a = m.M
	b = m.StepsLeft
	y = dP
c:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bo != 0 {
		goto J
	}
K:
	m.G0 = c + 176
	m.StepsLeft = b
	return y
B:
	dt = 8429958
	du = 8445878
	dv = c + 24
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(dw) <= uint32(br) {
		goto L
	}
M:
	dx = 4
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+4))))
	z = dy + br*40
	dz = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(dt))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+4)), uint32(du))
	dA = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+8)), uint32(dv))
	dB = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+32)), uint32(dB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+24)), uint32(dz))
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	dD = dC + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(dD))
	goto C
L:
	m.StepsLeft = b - 1
	Fn5250(m, g)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	dh = 0
	fH = m.G0
	aq = fH - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(aq))) = dh
	m.StepsLeft = b - 1
	fI = Fn10873(m, 8584077, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fI
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fF = m.G0
	ap = fF - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	m.StepsLeft = b - 1
	fG = Fn10873(m, 8584077, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fG
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
D:
	as = l2 + 16
	goto E
F:
	G = base.I32_wrap_i64(bp)
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if di == -532575944704 {
		goto Q
	}
	bs = 8529440
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	bt = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + bt
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bt
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dE
	y = ar
	goto c
Q:
	bs = 8480040
	goto R
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 72 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8637788
	by = 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0 | by
	bz = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz
	bA = 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0 + bA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dQ
	bB = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bB
	dj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dj
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + bA
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	if bC == dS {
		goto S
	}
	bD = bC
T:
	dV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	bE = dV + bD<<3
	*(*int32)(unsafe.Add(a, uint32(bE))) = 669
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = c + 28
	dW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1]))) = dW + 1
U:
	d = c + 88
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	A = *(*int32)(unsafe.Add(a, uint32(dX-12)))
	if A == 0 {
		aE = aw
		O = A
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(A) <= uint32(dY) {
		aE = aw
		O = A
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	H = A - dZ
	bF = c + 112
	if H == 1 {
		goto V
	}
W:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = 1
	if H == bG {
		goto X
	}
	ay = H + I
	if base.B2i32(uint32(ay) < uint32(H))|base.B2i32(134217727 < uint32(ay)) != 0 {
		az = 0
		goto l
	}
	bJ = 1
	bK = 3
	az = int32(uint32(bJ<<(uint(0-base.I32_clz(ay<<(uint(bK)%32)-bJ))%32)) >> (uint(bK) % 32))
l:
	n = az
m:
	if n == 0 {
		goto Y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d2 != bF {
		goto Z
	}
	aB = n
aa:
	m.StepsLeft = b - 1
	J = Fn163(m, d, aB)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto ab
	}
ac:
	aD = base.B2i32(J != 0)
n:
	if aD == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6-12)))
	aE = bP
	O = d7
k:
	if O != 0 {
		goto ae
	}
	e = aE
af:
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b2 = *(*int32)(unsafe.Add(a, uint32(en)))
	if base.B2i32(uint32(b2) < 25493792)|base.B2i32(25494656 <= uint32(b2)) != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if b3 == 0 {
		goto ag
	}
	j = b3
ah:
	if uint32(j) < 268435454 {
		goto ai
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eH + cb
	cc = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, cc, cb)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eI - 1
	f = cc
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c6 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	if bm == 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	c8 = bm << 3
	F = c7
	c9 = c8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if fr != 669 {
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if fs != c+28 {
		goto o
	}
	da = F + 8
	if uint32(da) < uint32(c7+c8) {
		goto ak
	}
	bn = bm
al:
	if bn == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1]))) = bn - 1
h:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8637672
	fy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	dg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if dg == bz {
		y = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	y = f
	goto c
I:
	if au == 25380952 {
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dK != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bw == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dL = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l0, bv)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		y = ar
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+8)))
	if dO&4 != 0 {
		goto d
	}
	goto g
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto U
S:
	m.StepsLeft = b - 1
	dT = Fn11146(m, i+5184, 8)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		goto am
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	bD = dU
	goto T
Z:
	m.StepsLeft = b - 1
	L = Fn163(m, d, n)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto an
	}
ao:
	aD = base.B2i32(L != 0)
	goto n
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d0 == bF {
		aB = 16
		goto aa
	}
	goto W
X:
	if I == 0 {
		az = bG
		goto l
	}
	if 134217727 < uint32(I) {
		n = 0
		goto m
	}
	ax = 1
	bH = I << (uint(ax) % 32)
	bI = bH << 3
	n = base.B2i32(7 < uint32(ax<<(uint(0-base.I32_clz(bI-ax))%32)-bI)) | bH
	goto m
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&1 != 0 {
		goto ap
	}
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+74)) = uint8(d1)
aq:
	aD = 0
	goto n
ap:
	m.StepsLeft = b - 1
	Fn6732(m, aA&-2)
	a = m.M
	b = m.StepsLeft
	goto aq
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = K + bL
	if !(uint32(bM) < uint32(bL+d3<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
		goto ac
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(K+J))) = fJ
	K = K + 8
	goto ar
an:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = 0
	aC = bN
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = N + bN
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(bO) < uint32(aC+d4<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, aC)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
		goto ao
	}
	fK = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(N+L))) = fK
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = N + 8
	aC = d5
	goto as
ad:
	f = 0
	goto a
ae:
	bQ = 0
	aF = bQ
	aG = bQ
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bq = *(*int64)(unsafe.Add(a, uint32(d9+aF)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bq
	dk = bq & -4294967296
	if base.B2i32(base.I32_wrap_i64(bq) != 1)&base.B2i32(dk == -506806140928) != 0 {
		goto P
	}
	if dk != -506806140928 {
		goto au
	}
av:
	b1 = aG + 1
	if O != b1 {
		aF = aF + 8
		aG = b1
		goto at
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = el
	goto af
au:
	aH = 0
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	m.StepsLeft = b - 1
	bR = Fn1778(m, l0, aG, ea)
	a = m.M
	b = m.StepsLeft
	if bR == aH {
		f = aH
		goto a
	}
	dl = base.I64_extend_i32_u(bR) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dl
	bS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bS == eb {
		goto aw
	}
	b0 = bS
	dm = dl
ax:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(ej+b0<<3))) = dm
	ek = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ek + 1
	goto av
aw:
	bT = c + 112
	ec = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ec == bT {
		aL = 16
		goto ay
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI == 0 {
		goto az
	}
	if 134217727 < uint32(aI) {
		o = 0
		goto p
	}
	aJ = 1
	bU = aI << (uint(aJ) % 32)
	bV = bU << 3
	o = base.B2i32(7 < uint32(aJ<<(uint(0-base.I32_clz(bV-aJ))%32)-bV)) | bU
p:
	if o == 0 {
		goto aA
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ee != bT {
		goto aB
	}
	aL = o
ay:
	m.StepsLeft = b - 1
	P = Fn163(m, d, aL)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto aC
	}
aD:
	aN = base.B2i32(P != 0)
q:
	if aN == 0 {
		f = aH
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b0 = ei
	dm = fN
	goto ax
aB:
	m.StepsLeft = b - 1
	R = Fn163(m, d, o)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto aE
	}
aF:
	aN = base.B2i32(R != 0)
	goto q
az:
	o = 1
	goto p
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK&1 != 0 {
		goto aG
	}
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+74)) = uint8(ed)
aH:
	aN = 0
	goto q
aG:
	m.StepsLeft = b - 1
	Fn6732(m, aK&-2)
	a = m.M
	b = m.StepsLeft
	goto aH
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = Q + bW
	if !(uint32(bX) < uint32(bW+ef<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
		goto aD
	}
	fL = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(Q+P))) = fL
	Q = Q + 8
	goto aI
aE:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 0
	aM = bY
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = S + bY
	eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(bZ) < uint32(aM+eg<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, aM)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
		goto aF
	}
	fM = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(S+R))) = fM
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = S + 8
	aM = eh
	goto aJ
e:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(eW)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if aZ != 0 {
		goto aK
	}
	r = 0
aL:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(eV) < uint32(r+cz) {
		goto aM
	}
	D = cz
	bb = cu
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cL = cK & 15
	if cL == 0 {
		x = D
		goto i
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	cM = 48
	t = e9
	l = cL
	u = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t+l<<2)))
	if cN&7 != 4 {
		goto aO
	}
	w = u
aP:
	if base.B2i32(cK&cM != cM) == 0 {
		goto aQ
	}
	cY = 1
	if l != cY {
		l = l - cY
		u = w
		goto j
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if fn&16 == 0 {
		x = w
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+36))
	t = fo
	l = 8
	u = w
	goto j
ai:
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(T) < uint32(j) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j
	if j == 0 {
		goto e
	}
aS:
	aX = 0
	C = aX
	aY = aX
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	m.StepsLeft = b - 1
	cr = Fn1778(m, l0, C, eT)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		f = aX
		goto a
	}
	dp = base.I64_extend_i32_u(cr) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dp
	cs = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(cs) <= uint32(C) {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(eU+aY))) = dp
	ct = C + 1
	if j != ct {
		C = ct
		aY = aY + 8
		goto aT
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	goto e
ag:
	p = 0
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo-16))))
	if ep&8 != 0 {
		h = p
		goto b
	}
	dn = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if dn&-4294967296 == -515396075520 {
		h = p
		goto b
	}
	b4 = base.I32_wrap_i64(dn)
	if b4 == 0 {
		h = p
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b4+40)))
	if base.B2i32(do&8 == 0) == 0 {
		goto aU
	}
	if do&16 == 0 {
		h = p
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if eq != 0 {
		h = p
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if er != 0 {
		h = p
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if es != 0 {
		h = 1
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	h = base.B2i32(et != 0)
b:
	b5 = h
aV:
	if b5 != 0 {
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu-16))))
	if ev&8 == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if ey != 25489056 {
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if ez == 0 {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b6+16)))
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA)+8))))
	eC = *(*int32)(unsafe.Add(a, uint32(e+32)))
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	B = *(*int32)(unsafe.Add(a, uint32(eE)))
	if base.B2i32(uint32(B) < 25493792)|base.B2i32(25494656 <= uint32(B)) != 0 {
		goto aW
	}
	b7 = 25494368
	if uint32(B) < uint32(b7) {
		goto aX
	}
	b8 = b7
aY:
	if uint32(B) < 25494080 {
		goto aZ
	}
	b9 = b8
a0:
	aO = base.I32_div_s(B-b9, int32(24))
	if base.B2i32(14 < uint32(aO))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aO)%32))&1 == 0) != 0 {
		goto a1
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[4])))
	ca = eF
a2:
	eG = base.I32_div_u_s(eB-eC, ca)
	j = eG
	goto ah
aU:
	b5 = 1
	goto aV
a1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ca = 1
	goto a2
aX:
	b8 = 25494080
	goto aY
aZ:
	b9 = 25493792
	goto a0
aR:
	k = j - T
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(eJ-T) < uint32(k) {
		goto a3
	}
	cn = T
a4:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	co = 3
	cp = eR + cn<<(uint(co)%32)
	aW = cp
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aW))) = -523986010112
	cq = aW + 8
	if uint32(cq) < uint32(cp+k<<(uint(co)%32)) {
		aW = cq
		goto a5
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eS + k
	goto aS
a3:
	cd = c + 112
	if k == 1 {
		goto a6
	}
a7:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = 1
	if k == ce {
		goto a8
	}
	aQ = k + U
	if base.B2i32(uint32(aQ) < uint32(k))|base.B2i32(134217727 < uint32(aQ)) != 0 {
		aR = 0
		goto r
	}
	ch = 1
	ci = 3
	aR = int32(uint32(ch<<(uint(0-base.I32_clz(aQ<<(uint(ci)%32)-ch))%32)) >> (uint(ci) % 32))
r:
	q = aR
s:
	if q == 0 {
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if eM != cd {
		goto ba
	}
	aT = q
bb:
	m.StepsLeft = b - 1
	V = Fn163(m, d, aT)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto bc
	}
bd:
	aV = base.B2i32(V != 0)
t:
	if aV == 0 {
		goto be
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cn = eQ
	goto a4
ba:
	m.StepsLeft = b - 1
	X = Fn163(m, d, q)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto bf
	}
bg:
	aV = base.B2i32(X != 0)
	goto t
a6:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if eK == cd {
		aT = 16
		goto bb
	}
	goto a7
a8:
	if U == 0 {
		aR = ce
		goto r
	}
	if 134217727 < uint32(U) {
		q = 0
		goto s
	}
	aP = 1
	cf = U << (uint(aP) % 32)
	cg = cf << 3
	q = base.B2i32(7 < uint32(aP<<(uint(0-base.I32_clz(cg-aP))%32)-cg)) | cf
	goto s
a9:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&1 != 0 {
		goto bh
	}
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+74)) = uint8(eL)
bi:
	aV = 0
	goto t
bh:
	m.StepsLeft = b - 1
	Fn6732(m, aS&-2)
	a = m.M
	b = m.StepsLeft
	goto bi
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = W + cj
	if !(uint32(ck) < uint32(cj+eN<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
		goto bd
	}
	fO = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(W+V))) = fO
	W = W + 8
	goto bj
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 0
	aU = cl
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = Y + cl
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(cm) < uint32(aU+eO<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, aU)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
		goto bg
	}
	fP = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(Y+X))) = fP
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = Y + 8
	aU = eP
	goto bk
be:
	f = 0
	goto a
aK:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eX&16 == 0 {
		goto bl
	}
	a0 = 0
	a1 = aZ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	if cv != 0 {
		goto bn
	}
	cw = 8
	cx = a0 + cw
	cy = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if eZ&16 != 0 {
		a0 = cx
		a1 = cy
		goto bm
	}
	a2 = cx
	a3 = cw
u:
	r = a2 + a3
	goto aL
bl:
	a2 = 0
	a3 = 8
	goto u
bn:
	eY = *(*int32)(unsafe.Add(a, uint32(cv)+28))
	a2 = a0
	a3 = eY
	goto u
aM:
	cA = c + 112
	if r == 1 {
		goto bo
	}
bp:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cB = 1
	if r == cB {
		goto bq
	}
	a5 = r + Z
	if base.B2i32(uint32(a5) < uint32(r))|base.B2i32(134217727 < uint32(a5)) != 0 {
		a6 = 0
		goto v
	}
	cE = 1
	cF = 3
	a6 = int32(uint32(cE<<(uint(0-base.I32_clz(a5<<(uint(cF)%32)-cE))%32)) >> (uint(cF) % 32))
v:
	s = a6
w:
	if s == 0 {
		goto br
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e2 != cA {
		goto bs
	}
	a8 = s
bt:
	m.StepsLeft = b - 1
	aa = Fn163(m, d, a8)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto bu
	}
bv:
	ba = base.B2i32(aa != 0)
x:
	if ba == 0 {
		goto bw
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	D = e8
	bb = e7
	goto aN
bs:
	m.StepsLeft = b - 1
	ac = Fn163(m, d, s)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto bx
	}
by:
	ba = base.B2i32(ac != 0)
	goto x
bo:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e0 == cA {
		a8 = 16
		goto bt
	}
	goto bp
bq:
	if Z == 0 {
		a6 = cB
		goto v
	}
	if 134217727 < uint32(Z) {
		s = 0
		goto w
	}
	a4 = 1
	cC = Z << (uint(a4) % 32)
	cD = cC << 3
	s = base.B2i32(7 < uint32(a4<<(uint(0-base.I32_clz(cD-a4))%32)-cD)) | cC
	goto w
br:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&1 != 0 {
		goto bz
	}
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+74)) = uint8(e1)
bA:
	ba = 0
	goto x
bz:
	m.StepsLeft = b - 1
	Fn6732(m, a7&-2)
	a = m.M
	b = m.StepsLeft
	goto bA
bu:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = ab + cG
	if !(uint32(cH) < uint32(cG+e3<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = a8
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
		goto bv
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(ab+aa))) = fQ
	ab = ab + 8
	goto bB
bx:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = 0
	a9 = cI
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = ad + cI
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(cJ) < uint32(a9+e4<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, a9)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
		goto by
	}
	fR = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(ad+ac))) = fR
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = ad + 8
	a9 = e5
	goto bC
bw:
	f = 0
	goto a
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if x == D {
		bj = al
		bk = x
		goto y
	}
	cZ = 3
	c0 = D << (uint(cZ) % 32)
	c1 = x<<(uint(cZ)%32) - 8
	if c1 <= c0 {
		bj = al
		bk = x
		goto y
	}
	am = al + c1
	an = al + c0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int64)(unsafe.Add(a, uint32(an)))
	fW = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(an))) = fW
	*(*int64)(unsafe.Add(a, uint32(am))) = fV
	c2 = 8
	c3 = an + c2
	c4 = am - c2
	if uint32(c3) < uint32(c4) {
		am = c4
		an = c3
		goto bD
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bj = fp
	bk = fq
y:
	bl = 0
	m.StepsLeft = b - 1
	c5 = Fn1191(m, l0, bk, bj, bl)
	a = m.M
	b = m.StepsLeft
	if c5 == bl {
		f = bl
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c5) | -498216206336
	f = 1
	goto a
aO:
	dq = base.I64_extend_i32_u(cN) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dq
	fa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if fa == u {
		goto bE
	}
	cV = u
	dr = dq
bF:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(fi+cV<<3))) = dr
	fj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cW = fj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cW
	w = cW
	goto aP
bE:
	cO = c + 112
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fb == cO {
		bf = 16
		goto bG
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc == 0 {
		goto bH
	}
	if 134217727 < uint32(bc) {
		v = 0
		goto z
	}
	bd = 1
	cP = bc << (uint(bd) % 32)
	cQ = cP << 3
	v = base.B2i32(7 < uint32(bd<<(uint(0-base.I32_clz(cQ-bd))%32)-cQ)) | cP
z:
	if v == 0 {
		goto bI
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fd != cO {
		goto bJ
	}
	bf = v
bG:
	m.StepsLeft = b - 1
	ae = Fn163(m, d, bf)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto bK
	}
bL:
	bh = base.B2i32(ae != 0)
A:
	if bh == 0 {
		goto bM
	}
	fU = *(*int64)(unsafe.Add(a, uint32(c)+48))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cV = fh
	dr = fU
	goto bF
bJ:
	m.StepsLeft = b - 1
	ag = Fn163(m, d, v)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto bN
	}
bO:
	bh = base.B2i32(ag != 0)
	goto A
bH:
	v = 1
	goto z
bI:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be&1 != 0 {
		goto bP
	}
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+74)) = uint8(fc)
bQ:
	bh = 0
	goto A
bP:
	m.StepsLeft = b - 1
	Fn6732(m, be&-2)
	a = m.M
	b = m.StepsLeft
	goto bQ
bK:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = af + cR
	if !(uint32(cS) < uint32(cR+fe<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
		goto bL
	}
	fS = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(af+ae))) = fS
	af = af + 8
	goto bR
bN:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = 0
	bg = cT
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = ah + cT
	ff = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(cU) < uint32(bg+ff<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, bg)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
		goto bO
	}
	fT = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(ah+ag))) = fT
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = ah + 8
	bg = fg
	goto bS
bM:
	f = 0
	goto a
aQ:
	ai = t
	bi = l
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= 1 {
		goto bU
	}
	aj = ai
	ak = bi - 1
bV:
	cX = 2
	fm = *(*int32)(unsafe.Add(a, uint32(ak<<(uint(cX)%32)+aj)))
	if fm == cX {
		ai = aj
		bi = ak
		goto bT
	}
	t = aj
	l = ak
	u = w
	goto j
bU:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if fk&16 == 0 {
		x = w
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	aj = fl
	ak = 8
	goto bV
o:
	de = 8
	df = c9 - de
	if df != 0 {
		F = F + de
		c9 = df
		goto aj
	}
	goto h
ak:
	ao = da
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 8
	fX = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(ao-db))) = fX
	dc = ao + db
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	if uint32(dc) < uint32(ft+dd<<3) {
		ao = dc
		goto bW
	}
	bn = dd
	goto al
J:
	fC = 8
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)+8))))
	fE = fD - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bo)+8)), uint32(fE))
	goto K
}
func Fn2481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, bF, b, bG, bH, bI, i, bJ, j, bK, I, ax, J, bL, bM, bN int32
	var K, bO, bP, v, bQ, bR, ay, bS, bT, k, L, bU, bV, az, bW, l int32
	var aA, N, aB, bX, bY, bZ, O, aC, P, b0, b1, b2, Q, b3, b4, w int32
	var b5, b6, aD, b7, aE, aF, b8, R, b9, o, ca, cb, x, aG, S, cc int32
	var cd, ce, T, cf, cg, y, ch, ci, aH, cj, aI, U, V, ck, cl, aJ int32
	var cm, aK, W, aL, cn, co, cp, cq, n, p, aM, z, aN, X, cr, cs int32
	var ct, Y, cu, cv, A, cw, cx, aO, cy, aP, Z, aa, cz, cA, aQ, cB int32
	var aR, ab, aS, cC, cD, cE, aT, cF, cG, cH, aU, cI, cJ, cK, cL, h int32
	var cM, cN, cO, aV, q, cP, aW, aX, cQ, aY, aZ, cR, cS, cT, r, cU int32
	var cV, cW, cX, a0, cY, a1, a2, cZ, c0, c1, c2, c3, ac, c4, c5, c6 int32
	var c7, B, c8, c9, da, C, a3, db, a4, ad, dc, dd, a5, f, de, df int32
	var a6, dg, dh, di, ae, dj, af, a7, ag, dk, ah, a8, dl, dm, dn, a9 int32
	var ba, do, dp, dq, dr, bb, bc, ds, dt, du, dv, s, dw, bd, g, dx int32
	var d, dy, D, dz, be, bf, bg, dA, dB, dC, ai, dD, dE, dF, dG, dH int32
	var bh, E, bi, aj, dI, dJ, dK, dL, ak, al, F, bj, bk, dM, dN, bl int32
	var dO, dP, bm, bn, bo, dQ, e, dR, bp, dS, t, dT, bq, br, dU, dV int32
	var dW, dX, G, dY, dZ, bs, d0, d1, d2, bt, bu, bv, am, d3, d4, d5 int32
	var d6, d7, d8, d9, an, ea, ao, bw, eb, ap, ec, aq, bx, ar, ed, as int32
	var by, at, ee, au, bz, bA, bB, bC, av, ef, aw, eg, u, eh, ei int32
	var ej, bD, bE, ek, el, em, en, eo int64
	H = 0
	bF = m.G0
	b = bF - 48
	m.G0 = b
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	i = b + 16
	m.StepsLeft = c - 1
	bJ = Fn1079(m, bI, l0, i)
	a = m.M
	c = m.StepsLeft
	if bJ == H {
		u = H
		goto d
	}
	switch l2 {
	case 0:
		u = 1
		goto d
	case 1, 3:
		goto t
	case 2:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602442
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	m.G0 = b + 48
	m.StepsLeft = c
	return u
a:
	u = 0
	goto d
k:
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = bC
	switch bB - bC {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		u = 0
		goto d
	default:
	}
	av = l1 & -4
	em = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = em
	ef = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ef | 16
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ar = l0 + 1104
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ar == ed {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	at = l0 + 1128
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if at == ee {
		goto y
	}
z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bA
	u = bA
	goto d
g:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d9 != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn6748(m, l0, i, 1)
	a = m.M
	c = m.StepsLeft
	goto a
c:
	switch l2 - 2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620310
	base.Wasm_trap_unreachable()
	for {
	}
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	goto a
D:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	goto a
b:
	if n == 0 {
		goto E
	}
F:
	m.StepsLeft = c - 1
	C = Fn6613(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto G
	}
	if l2 == 1 {
		goto H
	}
	dQ = m.G0
	e = dQ - 32
	m.G0 = e
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bp = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bp
	dT = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	bq = *(*int32)(unsafe.Add(a, uint32(dT)+512))
	if bq != 0 {
		G = bq
		goto m
	}
	br = 0
	m.StepsLeft = c - 1
	dU = Fn6632(m, l0, e+28, 64, 1)
	a = m.M
	c = m.StepsLeft
	if dU == br {
		G = br
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+56)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+512))
	G = dX
m:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	if G == 0 {
		goto I
	}
	m.StepsLeft = c - 1
	d0 = Fn1976(m, l0, e+16, i)
	a = m.M
	c = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = d1
	bu = d0
	bv = d2
J:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv
	m.G0 = e + 32
	am = bu
K:
	if am == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(am) | -498216206336
	bB = j
	goto k
n:
	if l2 == 1 {
		goto g
	}
	m.StepsLeft = c - 1
	r = Fn6613(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	if r == 0 {
		goto l
	}
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(r+52))))
	if ek<<32 == -523986010112 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX != 25455592 {
		goto L
	}
	a1 = r
M:
	m.StepsLeft = c - 1
	Fn6612(m, a1, l0)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 == 25455592 {
		goto N
	}
O:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	goto c
h:
	bD = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.B2i32(bD&32 == 0) == 0 {
		goto P
	}
	if bD&64 == 0 {
		goto b
	}
	cO = m.G0
	aV = 16
	q = cO - aV
	m.G0 = q
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h+aV))))
	if cP&8 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cK = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(cK-16)))
	h = cL
	goto h
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if l1 == 0 {
		goto c
	}
	j = l1 & 3
	switch j - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		n = 0
		p = H
		goto e
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1&-4)+8))
	k = bK
f:
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if L == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bW) <= uint32(az) {
		goto o
	}
	l = l1 & -4
	aA = L + 8
	if aA != 0 {
		goto U
	}
	N = 4
V:
	if N != 0 {
		goto W
	}
	aB = 4
X:
	bX = *(*int32)(unsafe.Add(a, uint32(az<<2+aB)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX&-8)+4)))
	if bY == 14 {
		goto Y
	}
	o = 0
Z:
	switch j - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+40)))
	n = o
	p = int32(uint32(cb&4) >> 2)
e:
	if n|p == 0 {
		goto c
	}
	switch j - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto b
	default:
	}
	aU = l1 & -4
	cI = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+40)))
	if cJ&4 != 0 {
		goto R
	}
	goto b
T:
	bT = *(*int32)(unsafe.Add(a, uint32(l1&-4)+24))
	k = bT
	goto f
S:
	I = *(*int32)(unsafe.Add(a, uint32(l1&-4)+60))
	ax = I & 3
	if 2 <= uint32(ax) {
		goto ae
	}
	K = I & -4
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if bO&1 != 0 {
		goto af
	}
	v = K
ag:
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if bQ&1 != 0 {
		goto ah
	}
	ay = v
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(ay+32)))
	k = bS
	goto f
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if ax == 3 {
		goto aj
	}
	J = I & -4
	bL = 0
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bM&1 == bL {
		k = J
		goto f
	}
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	k = bN & -8
	goto f
af:
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	v = bP & -8
	goto ag
ah:
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	ay = bR & -8
	goto ai
U:
	N = aA
	goto V
W:
	aB = N
	goto X
Y:
	switch j {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	R = b8
p:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+41)))
	o = int32(uint32(b9&64) >> 6)
	goto Z
al:
	O = *(*int32)(unsafe.Add(a, uint32(l)+60))
	aC = O & 3
	if 2 <= uint32(aC) {
		goto am
	}
	Q = O & -4
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if b3&1 != 0 {
		goto an
	}
	w = Q
ao:
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if b5&1 != 0 {
		goto ap
	}
	aD = w
aq:
	b7 = *(*int32)(unsafe.Add(a, uint32(aD+32)))
	aE = b7
ar:
	aF = aE
as:
	R = aF
	goto p
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = bZ
	goto p
at:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if aC == 3 {
		goto at
	}
	P = O & -4
	b0 = 0
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if b1&1 == b0 {
		aE = P
		goto ar
	}
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	aF = b2 & -8
	goto as
an:
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	w = b4 & -8
	goto ao
ap:
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	aD = b6 & -8
	goto aq
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+40)))
	n = o
	p = int32(uint32(cq&4) >> 2)
	goto e
aa:
	x = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if x&2 != 0 {
		goto au
	}
	aG = x & 3
	if 2 <= uint32(aG) {
		goto av
	}
	T = x & -4
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if cf&1 != 0 {
		goto aw
	}
	y = T
ax:
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if ch&1 != 0 {
		goto ay
	}
	aH = y
az:
	cj = *(*int32)(unsafe.Add(a, uint32(aH+32)))
	aI = cj
aA:
	U = aI
aB:
	V = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if V != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
au:
	n = o
	p = 0
	goto e
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if aG == 3 {
		goto aE
	}
	S = x & -4
	cc = 0
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if cd&1 == cc {
		aI = S
		goto aA
	}
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	U = ce & -8
	goto aB
aw:
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	y = cg & -8
	goto ax
ay:
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	aH = ci & -8
	goto az
aF:
	n = o
	p = base.B2i32(co == 14) ^ 1
	goto e
aG:
	aK = V + 8
	if aK != 0 {
		goto aH
	}
	W = 4
aI:
	if W != 0 {
		goto aJ
	}
	aL = 4
aK:
	cn = *(*int32)(unsafe.Add(a, uint32(aJ<<2+aL)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn&-8)+4)))
	goto aF
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(U)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aJ) < uint32(cm) {
		goto aG
	}
	goto aD
aH:
	W = aK
	goto aI
aJ:
	aL = W
	goto aK
ad:
	aT = l1 & -4
	cF = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+40)))
	if cG&4 == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	h = cH
	goto h
ac:
	aM = l1 & -4
	z = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	if z&2 != 0 {
		goto b
	}
	aN = z & 3
	if 2 <= uint32(aN) {
		goto aL
	}
	Y = z & -4
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if cu&1 != 0 {
		goto aM
	}
	A = Y
aN:
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if cw&1 != 0 {
		goto aO
	}
	aO = A
aP:
	cy = *(*int32)(unsafe.Add(a, uint32(aO+32)))
	aP = cy
aQ:
	Z = aP
aR:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if aa != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	if aN == 3 {
		goto aU
	}
	X = z & -4
	cr = 0
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if cs&1 == cr {
		aP = X
		goto aQ
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	Z = ct & -8
	goto aR
aM:
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	A = cv & -8
	goto aN
aO:
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	aO = cx & -8
	goto aP
aV:
	if cD == 14 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	h = cE & -4
	goto h
aW:
	aR = aa + 8
	if aR != 0 {
		goto aX
	}
	ab = 4
aY:
	if ab != 0 {
		goto aZ
	}
	aS = 4
a0:
	cC = *(*int32)(unsafe.Add(a, uint32(aQ<<2+aS)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC&-8)+4)))
	goto aV
aS:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(aQ) < uint32(cB) {
		goto aW
	}
	goto aT
aX:
	ab = aR
	goto aY
aZ:
	aS = ab
	goto a0
P:
	cM = *(*int32)(unsafe.Add(a, uint32(h+32)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+41)))
	if cN&128 != 0 {
		goto n
	}
	goto b
a1:
	if int32(uint32(cT)>>7) == 0 {
		goto b
	}
	goto n
a2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	bE = *(*int64)(unsafe.Add(a, uint32(h+48)))
	if bE&-4294967296 == -489626271744 {
		goto a4
	}
	aX = 0
a5:
	m.StepsLeft = c - 1
	Fn5688(m, q+4, aW, aX)
	a = m.M
	c = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if cQ == 0 {
		goto a3
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aW)+376))
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if uint32(cR) <= uint32(aY) {
		goto a2
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+aY*36)+1)))
	m.G0 = q + 16
	goto a1
a4:
	aX = base.I32_wrap_i64(bE)
	goto a5
L:
	m.StepsLeft = c - 1
	a0 = Fn6690(m, l0, i, 1)
	a = m.M
	c = m.StepsLeft
	if a0 == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(a0) | -498216206336
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = cY
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(a2+56))) = -541165879290
	goto O
E:
	ac = l1 & -4
	switch j {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	B = c7
q:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if c8&32 == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B+32)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+41)))
	if da&64 == 0 {
		goto c
	}
	goto F
a7:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	B = c6 & -4
	goto q
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4-16)))
	B = c5
	goto q
G:
	if l2 == 1 {
		goto g
	}
	a3 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	ad = *(*int32)(unsafe.Add(a, uint32(C+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if dc&1 == 0 {
		goto a8
	}
	bb = C
	bc = ad
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(bc) | -498216206336
	m.StepsLeft = c - 1
	Fn6612(m, bb, l0)
	a = m.M
	c = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	goto c
a8:
	dd = m.G0
	a5 = 16
	f = dd - a5
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = de
	df = *(*int32)(unsafe.Add(a, uint32(b+44)))
	a6 = *(*int32)(unsafe.Add(a, uint32(df+56)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a5))))
	if dg&1 != 0 {
		goto ba
	}
	m.StepsLeft = c - 1
	dm = Fn1951(m, l0, f+12, i)
	a = m.M
	c = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dm != 0 {
		goto bb
	}
	a9 = 0
bc:
	ba = a9
bd:
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	m.G0 = f + 16
	if ba == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = dr
	bc = dq
	goto a9
ba:
	m.StepsLeft = c - 1
	dh = Fn6404(m, l0, 682, 0)
	a = m.M
	c = m.StepsLeft
	if dh != 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if di < 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ae = l0 + 1104
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ae == dj {
		goto be
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ag = l0 + 1128
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ag == dk {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
r:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = dl
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = af + 3936
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a7
	*(*int32)(unsafe.Add(a, uint32(a7))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+3940)) = ae
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ah + 3816
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+3820)) = ag
	goto bh
bb:
	a9 = dn
	goto bc
H:
	s = 0
	dw = m.G0
	bd = 16
	g = dw - bd
	m.G0 = g
	dx = m.G0
	d = dx - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	dy = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(dy)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = c - 1
	D = Fn6851(m, l0, 25380976, 8637760, d+bd)
	a = m.M
	c = m.StepsLeft
	if D == s {
		goto bi
	}
	be = D + 16
	*(*int64)(unsafe.Add(a, uint32(be))) = -541165879296
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if bf&512 != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dC
	aj = be
bl:
	dI = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = base.I64_extend_i32_u(s|dI) | -541165879288
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = dK
	al = dJ
	F = dL
s:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	m.G0 = d + 32
	bj = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	if F != 0 {
		goto bm
	}
	bm = bk
	bn = s
	bo = bj
bn:
	*(*int32)(unsafe.Add(a, uint32(bo))) = bm
	m.G0 = g + 16
	am = bn
	goto K
bi:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	ak = dz
	al = l0 + 12
	F = s
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	ai = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dD
	m.StepsLeft = c - 1
	dE = Fn1962(m, l0, d+24)
	a = m.M
	c = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	bh = 0
	if dE != 0 {
		goto bo
	}
	E = bh
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi
	if E == 0 {
		ak = bi
		al = ai
		F = bh
		goto s
	}
	aj = E + 16
	goto bl
bj:
	if bf&1024 == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+832)))
	if dA&1 != 0 {
		goto i
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+961)))
	if dB != 0 {
		goto i
	}
	goto bk
bo:
	E = dF
	goto bp
bm:
	m.StepsLeft = c - 1
	dM = Fn1950(m, l0, g+12, i, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dM != 0 {
		goto bq
	}
	bl = 0
br:
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = dP
	bn = bl
	bo = dO
	goto bn
bq:
	bl = dN
	goto br
I:
	bt = t
	bu = 0
	bv = bs
	goto J
B:
	bB = l1 & 3
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	an = l0 + 1104
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if an == ea {
		goto bs
	}
bt:
	el = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = el
	eb = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = l0 + 1128
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ap == ec {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = eb
	goto a
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ao + 3936
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bw
	*(*int32)(unsafe.Add(a, uint32(bw))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+3940)) = an
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aq + 3816
	bx = *(*int32)(unsafe.Add(a, uint32(aq)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+3820)) = ap
	goto bv
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = as + 3936
	by = *(*int32)(unsafe.Add(a, uint32(as)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = by
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+3940)) = ar
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = au + 3816
	bz = *(*int32)(unsafe.Add(a, uint32(au)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+3820)) = at
	goto z
v:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1&-4)+40)) = eo
	goto a
u:
	aw = l1 & -4
	en = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+40)) = en
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = eg | 1
	goto a
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cT, c, g, L, cU, cV, N, au, av, aw, cW, cX, ax, cY, cZ, i int32
	var c0, c1, c2, w, j, u, h, y, c3, z, c4, A, c5, O, c6, P int32
	var bK, Q, ay, bL, bM, R, az, c7, aA, S, aB, aC, x, bN, c8, c9 int32
	var da, aD, bO, bP, bQ, bR, bS, db, dc, bT, bU, aE, dd, T, de, bV int32
	var aF, df, U, dg, dh, V, aG, aH, aI, di, dj, aJ, dk, dl, d, dm int32
	var dn, do, bW, dp, B, aK, dq, bX, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, aL, dA, dB, aM, dC, dD, dE, aN, bY, aO, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, aP, dO, dP, C, W, bZ, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, aQ, d1, b0, b1, d2, n, d3, X, d4, d5, Y int32
	var aR, aS, aT, d6, d7, aU, d8, d9, o, ea, aV, eb, ec, ed, Z, b2 int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aW, ep, D, aa, eq int32
	var er, ab, aX, aY, aZ, es, et, a0, eu, ev, p, ew, ex, ey, ac, ez int32
	var eA, ad, a1, a2, a3, eB, eC, a4, eD, eE, f, eF, eG, eH, ae, eI int32
	var eJ, af, a5, a6, a7, eK, eL, a8, eM, eN, q, eO, b3, eP, eQ, eR int32
	var ag, b4, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, a9, e3, b5 int32
	var ah, e4, e5, ai, ba, bb, bc, e6, e7, bd, e8, e9, r, fa, aj, fb int32
	var fc, fd, fe, ak, ff, fg, al, be, bf, bg, fh, fi, bh, fj, fk, k int32
	var fl, fm, fn, fo, bi, bj, fp, am, fq, fr, an, bk, bl, bm, fs, ft int32
	var bn, fu, fv, s, fw, fx, fy, v, fz, fA, fB, b6, b7, b8, b9, ca int32
	var fC, fD, cb, bo, E, bp, cc, fE, bq, F, fF, fG, G, cd, br, ce int32
	var cf, cg, ch, ci, fH, cj, ck, cl, cm, bs, bt, cn, co, fI, cp, cq int32
	var bu, cr, fJ, fK, fL, fM, fN, fO, cs, ct, cu, cv, bv, fP, ao, H int32
	var bw, fQ, bx, ap, fR, fS, I, cw, by, cx, cy, cz, cA, cB, fT, cC int32
	var cD, cE, cF, bz, bA, cG, cH, fU, cI, cJ, bB, cK, fV, fW, fX, fY int32
	var fZ, cL, cM, cN, cO, bC, f0, aq, f1, cP, f2, bD, f3, J, f4, f5 int32
	var f6, ar, f7, f8, as, bE, bF, bG, f9, ga, bH, gb, gc, l, gd, ge int32
	var gf, t, gg, cQ, K, gh, gi, gj, e, gk, at, gl int32
	var bI, cR, bJ, gm, gn, gp, gq, gr, gs, gt, cS, gu, gv, gw, gx, gy int64
	var gz, gA int64
	_ = c7
	cT = m.G0
	c = cT - 80
	m.G0 = c
	g = l0 + 920
	L = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(cU) <= 31 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = (0-au)&7 + au
	aw = av + 32
	cW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(cW) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	if av != 0 {
		i = av
		goto l
	}
k:
	m.StepsLeft = b - 1
	cX = Fn2611(m, L, 32)
	a = m.M
	b = m.StepsLeft
	ax = cX
S:
	if ax != 0 {
		i = ax
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+73)) = uint8(cZ)
	e = 0
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gk = m.G0
	at = gk - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	m.StepsLeft = b - 1
	gl = Fn10873(m, 8584077, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gl
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c0 = 1096
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	c2 = c1 & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(c2)
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 16
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cR
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = i
	w = l0 + 88
	j = base.I32_wrap_i64(bI)
	u = *(*int32)(unsafe.Add(a, uint32(w)+532))
	h = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(u) < uint32(h) {
		goto V
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	cV = Fn2612(m, L, 32)
	a = m.M
	b = m.StepsLeft
	ax = cV
	goto S
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bN) <= uint32(x) {
		goto U
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	da = *(*int32)(unsafe.Add(a, uint32(c9+x<<2)))
	aD = j - da
	if x != 0 {
		goto W
	}
	bR = 1073741823
	if uint32(aD-bR) < 3221225472 {
		aE = bR
		goto n
	}
	bS = 1073741823
	db = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+52))
	bT = dc + aD
	if uint32(bS) <= uint32(bT) {
		goto X
	}
	bU = bT
Y:
	aE = bU
n:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = c8 + x
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = j
	if l2 != 0 {
		goto Z
	}
	bV = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(l4)+72)) = uint16(bV)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+92)))
	if df == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+96)) = aF + 60
	U = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dg = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if uint32(dg) <= 31 {
		goto ab
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aH = (0-aG)&7 + aG
	aI = aH + 32
	di = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if base.B2i32(uint32(di) < uint32(aI))|base.B2i32(uint32(aI) < uint32(aG)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aI
	if aH != 0 {
		d = aH
		goto p
	}
o:
	m.StepsLeft = b - 1
	dj = Fn2611(m, U, 32)
	a = m.M
	b = m.StepsLeft
	aJ = dj
ac:
	if aJ != 0 {
		d = aJ
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+73)) = uint8(dl)
	e = 0
	goto a
ad:
	m.StepsLeft = b - 1
	Fn10874(m, R, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn10874(m, O, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn10874(m, A, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn10874(m, z, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(y+u<<2)))
	if uint32(c3) <= uint32(j) {
		goto ah
	}
	P = 0
ai:
	bK = h - 2
	if uint32(bK) <= uint32(P) {
		goto aj
	}
	Q = P
	ay = bK
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 1
	bM = int32(uint32(ay-Q)>>(uint(bL)%32)) + Q
	R = bM + bL
	if uint32(h) <= uint32(R) {
		goto ad
	}
	az = *(*int32)(unsafe.Add(a, uint32(y+R<<2)))
	c7 = base.B2i32(uint32(j) < uint32(az))
	if uint32(j) < uint32(az) {
		goto al
	}
	aA = ay
am:
	if uint32(j) < uint32(az) {
		goto an
	}
	S = R
ao:
	if uint32(S) < uint32(aA) {
		Q = S
		ay = aA
		goto ak
	}
	aB = S
ap:
	*(*int32)(unsafe.Add(a, uint32(w)+532)) = aB
	aC = aB
q:
	x = aC
	goto m
ah:
	z = u + 1
	if uint32(h) <= uint32(z) {
		goto ag
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(y+z<<2)))
	if uint32(j) < uint32(c4) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(w)+532)) = z
	A = u + 2
	if uint32(h) <= uint32(A) {
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y+A<<2)))
	if uint32(j) < uint32(c5) {
		aC = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+532)) = A
	O = u + 3
	if uint32(h) <= uint32(O) {
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y+O<<2)))
	if uint32(j) < uint32(c6) {
		aC = A
		goto q
	}
	P = O
	goto ai
aq:
	x = u
	goto m
aj:
	aB = P
	goto ap
al:
	aA = bM
	goto am
an:
	S = Q
	goto ao
W:
	bO = 1073741823
	bP = aD + 1
	if uint32(bO) <= uint32(bP) {
		goto ar
	}
	bQ = bP
as:
	aE = bQ
	goto n
ar:
	bQ = bO
	goto as
X:
	bU = bS
	goto Y
Z:
	dd = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dd | 4194304
	T = 0
	m.StepsLeft = b - 1
	de = Fn2717(m, l0, l3, 536871013, j, T, T)
	a = m.M
	b = m.StepsLeft
	if de == T {
		e = T
		goto a
	}
	bV = 1
	goto aa
p:
	dm = 1025
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dm)
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	do = dn & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bJ
	bW = 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if dp == bW {
		C = bW
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if bX&7 != 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if aK != dr {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+460))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+32))
	if du == 0 {
		goto at
	}
r:
	dv = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+160))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dz
	gm = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gm
	aL = 0
	m.StepsLeft = b - 1
	dA = Fn3150(m, dy, dx, 536871021, aL, dw, dv, c+48)
	a = m.M
	b = m.StepsLeft
	if dA == aL {
		e = aL
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if dB != 0 {
		C = 1
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	aN = aM
	bY = dE
	aO = dC
au:
	if bY&7 != 0 {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	if aO != dF {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+460))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+32))
	if dI != 0 {
		goto f
	}
	C = 0
e:
	if l2 != 0 {
		goto av
	}
	cb = C
aw:
	bo = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cc = cb & 1
	fE = m.G0
	bq = fE - 32
	m.G0 = bq
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cc != 0 {
		goto ax
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if fG == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	br = int32(base.Ui32(int32(2107560900)) >> (uint(cd) % 32))
	ce = *(*int32)(unsafe.Add(a, uint32(G+br<<2)))
	if ce == 0 {
		goto b
	}
	cf = 32 - cd
	if G != 0 {
		goto ay
	}
	cg = 0
az:
	ch = G + cg<<2
	if ce&-2 == 2107560900 {
		goto aA
	}
aB:
	cj = -1
	ck = int32(int64(cj<<(uint(cf)%32)) ^ int64(cj))
	cl = ck & (br + 1)
	cm = *(*int32)(unsafe.Add(a, uint32(G+cl<<2)))
	if cm == 0 {
		goto b
	}
	bs = 2
	bt = cl
	cn = cm
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn&-2 == 2107560900 {
		goto aD
	}
aE:
	cp = (bs + bt) & ck
	cq = *(*int32)(unsafe.Add(a, uint32(G+cp<<2)))
	if cq != 0 {
		bs = bs + 1
		bt = cp
		cn = cq
		goto aC
	}
b:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if fM&16 != 0 {
		goto d
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(F)+68)))
	if fN&7 == 3 {
		goto d
	}
	ao = 1
g:
	m.G0 = bq + 32
	if ao == 0 {
		e = bo
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fQ = m.G0
	bx = fQ - 32
	m.G0 = bx
	ap = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cc != 0 {
		goto aF
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if fS == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	by = int32(base.Ui32(int32(79752416)) >> (uint(cw) % 32))
	cx = *(*int32)(unsafe.Add(a, uint32(I+by<<2)))
	if cx == 0 {
		goto c
	}
	cy = 32 - cw
	if I != 0 {
		goto aG
	}
	cz = 0
aH:
	cA = I + cz<<2
	if cx&-2 == 79752416 {
		goto aI
	}
aJ:
	cC = -1
	cD = int32(int64(cC<<(uint(cy)%32)) ^ int64(cC))
	cE = cD & (by + 1)
	cF = *(*int32)(unsafe.Add(a, uint32(I+cE<<2)))
	if cF == 0 {
		goto c
	}
	bz = 2
	bA = cE
	cG = cF
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG&-2 == 79752416 {
		goto aL
	}
aM:
	cI = (bz + bA) & cD
	cJ = *(*int32)(unsafe.Add(a, uint32(I+cI<<2)))
	if cJ != 0 {
		bz = bz + 1
		bA = cI
		cG = cJ
		goto aK
	}
c:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	if fY&16 != 0 {
		goto h
	}
	aq = 1
i:
	m.G0 = bx + 32
	if aq == 0 {
		e = bo
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(f1)+96))
	f2 = 7
	bD = 0
	f3 = m.G0
	J = f3 - 16
	m.G0 = J
	m.StepsLeft = b - 1
	f4 = Fn2617(m, l0, cP)
	a = m.M
	b = m.StepsLeft
	if f4 == bD {
		t = bD
		goto j
	}
	m.StepsLeft = b - 1
	Fn2678(m, J+8, l0, cP)
	a = m.M
	b = m.StepsLeft
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if f5 == 0 {
		t = bD
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(f7) <= 27 {
		goto aN
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bF = (0-bE)&7 + bE
	bG = bF + 28
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(f9) < uint32(bG))|base.B2i32(uint32(bG) < uint32(bE)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bG
	if bF != 0 {
		l = bF
		goto t
	}
s:
	m.StepsLeft = b - 1
	ga = Fn2611(m, ar, 28)
	a = m.M
	b = m.StepsLeft
	bH = ga
aO:
	if bH != 0 {
		l = bH
		goto t
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb)+73)) = uint8(gc)
	t = 0
j:
	m.G0 = J + 16
	if t == 0 {
		e = bo
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = gg
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cQ
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cQ
	gh = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(gh))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = t + 12
	gi = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = gi + 1
	m.StepsLeft = b - 1
	gj = Fn2722(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	e = gj
	goto a
ab:
	m.StepsLeft = b - 1
	dh = Fn2612(m, U, 32)
	a = m.M
	b = m.StepsLeft
	aJ = dh
	goto ac
at:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	aN = B
	bY = bX
	aO = aK
	goto au
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+160))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dN
	gn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gn
	aP = 0
	m.StepsLeft = b - 1
	dO = Fn3150(m, dM, dL, 536871016, aP, dK, dJ, c+32)
	a = m.M
	b = m.StepsLeft
	if dO == aP {
		e = aP
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	C = dP
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if C&1 != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+4)))
	if dR&7 != 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(W)+96))
	if bZ != dS {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+460))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+32))
	if dV == 0 {
		goto u
	}
v:
	dW = *(*int32)(unsafe.Add(a, uint32(bZ)+24))
	dX = *(*int32)(unsafe.Add(a, uint32(W)+160))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	gp = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gp
	aQ = 0
	m.StepsLeft = b - 1
	d1 = Fn3150(m, dZ, dY, 536871017, aQ, dX, dW, c+16)
	a = m.M
	b = m.StepsLeft
	if d1 == aQ {
		e = aQ
		goto a
	}
u:
	b0 = 0
	b1 = 536871021
	d2 = m.G0
	n = d2 - 32
	m.G0 = n
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gq = *(*int64)(unsafe.Add(a, uint32(l0+d3<<5+628)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if uint32(d4) <= 23 {
		goto aP
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aS = (0-aR)&7 + aR
	aT = aS + 24
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(d6) < uint32(aT))|base.B2i32(uint32(aT) < uint32(aR)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aT
	if aS != 0 {
		o = aS
		goto x
	}
w:
	m.StepsLeft = b - 1
	d7 = Fn2611(m, X, 24)
	a = m.M
	b = m.StepsLeft
	aU = d7
aQ:
	if aU != 0 {
		o = aU
		goto x
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+73)) = uint8(d9)
	D = 0
y:
	m.G0 = n + 32
	if D == 0 {
		e = b0
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eq = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(eq) <= 19 {
		goto aR
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aY = (0-aX)&7 + aX
	aZ = aY + 20
	es = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(es) < uint32(aZ))|base.B2i32(uint32(aZ) < uint32(aX)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aZ
	if aY != 0 {
		p = aY
		goto A
	}
z:
	m.StepsLeft = b - 1
	et = Fn2611(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	a0 = et
aS:
	if a0 != 0 {
		p = a0
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(eu)+73)) = uint8(ev)
	e = b0
	goto a
x:
	ea = 1030
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ea)
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = gq
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ec = eb & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if ed != 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+4)))
	if ef&7 != 0 {
		goto C
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	if b2 != eg {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+460))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	if ej == 0 {
		goto B
	}
C:
	ek = *(*int32)(unsafe.Add(a, uint32(b2)+24))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+160))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eo
	gr = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = gr
	aW = 0
	m.StepsLeft = b - 1
	ep = Fn3150(m, en, em, b1, aW, el, ek, n)
	a = m.M
	b = m.StepsLeft
	if ep == aW {
		D = aW
		goto y
	}
B:
	D = o
	goto y
aP:
	m.StepsLeft = b - 1
	d5 = Fn2612(m, X, 24)
	a = m.M
	b = m.StepsLeft
	aU = d5
	goto aQ
A:
	ew = 1109
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ey = ex & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(ey)
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = gs
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ez = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(ez) <= 31 {
		goto aT
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a2 = (0-a1)&7 + a1
	a3 = a2 + 32
	eB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(eB) < uint32(a3))|base.B2i32(uint32(a3) < uint32(a1)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a3
	if a2 != 0 {
		f = a2
		goto E
	}
D:
	m.StepsLeft = b - 1
	eC = Fn2611(m, ac, 32)
	a = m.M
	b = m.StepsLeft
	a4 = eC
aU:
	if a4 != 0 {
		f = a4
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(eD)+73)) = uint8(eE)
	e = 0
	goto a
aR:
	m.StepsLeft = b - 1
	er = Fn2612(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	a0 = er
	goto aS
E:
	eF = 1029
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eH = eG & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(eH)
	gt = *(*int64)(unsafe.Add(a, uint32(l1)))
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cS
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 16
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cS
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(eI) <= 23 {
		goto aV
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a6 = (0-a5)&7 + a5
	a7 = a6 + 24
	eK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(uint32(eK) < uint32(a7))|base.B2i32(uint32(a7) < uint32(a5)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a7
	if a6 != 0 {
		q = a6
		goto G
	}
F:
	m.StepsLeft = b - 1
	eL = Fn2611(m, ae, 24)
	a = m.M
	b = m.StepsLeft
	a8 = eL
aW:
	if a8 != 0 {
		q = a8
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(eM)+73)) = uint8(eN)
	e = 0
	goto a
aT:
	m.StepsLeft = b - 1
	eA = Fn2612(m, ac, 32)
	a = m.M
	b = m.StepsLeft
	a4 = eA
	goto aU
G:
	eO = 1030
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eO)
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 2305843443005390848
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gu
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eQ = eP & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if eR != 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+4)))
	if eT&7 != 0 {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+96))
	if b4 != eU {
		goto I
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+460))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+32))
	if eX == 0 {
		goto H
	}
I:
	eY = *(*int32)(unsafe.Add(a, uint32(b4)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e2
	gv = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = gv
	a9 = 0
	m.StepsLeft = b - 1
	e3 = Fn3150(m, e1, e0, 536871013, a9, eZ, eY, c)
	a = m.M
	b = m.StepsLeft
	if e3 == a9 {
		e = a9
		goto a
	}
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gw = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if uint32(e4) <= 19 {
		goto aX
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai == 0 {
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bb = (0-ba)&7 + ba
	bc = bb + 20
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if base.B2i32(uint32(e6) < uint32(bc))|base.B2i32(uint32(bc) < uint32(ba)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bc
	if bb != 0 {
		r = bb
		goto K
	}
J:
	m.StepsLeft = b - 1
	e7 = Fn2611(m, ah, 20)
	a = m.M
	b = m.StepsLeft
	bd = e7
aY:
	if bd != 0 {
		r = bd
		goto K
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e8)+73)) = uint8(e9)
	e = 0
	goto a
aV:
	m.StepsLeft = b - 1
	eJ = Fn2612(m, ae, 24)
	a = m.M
	b = m.StepsLeft
	a8 = eJ
	goto aW
K:
	fa = 1097
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	fc = fb & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(fc)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = base.I64_extend_i32_u(b5)<<32 | gw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b5
	fd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(fd))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r + 12
	fe = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fe + 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if uint32(ff) <= 27 {
		goto aZ
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al == 0 {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bf = (0-be)&7 + be
	bg = bf + 28
	fh = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if base.B2i32(uint32(fh) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bg
	if bf != 0 {
		k = bf
		goto M
	}
L:
	m.StepsLeft = b - 1
	fi = Fn2611(m, ak, 28)
	a = m.M
	b = m.StepsLeft
	bh = fi
a0:
	if bh != 0 {
		k = bh
		goto M
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(fj)+73)) = uint8(fk)
	bi = 0
a1:
	if bi == 0 {
		e = aj
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn11119(m, g, D, bi, 1111)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		e = aj
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(bj)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if uint32(fq) <= 19 {
		goto a2
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an == 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bl = (0-bk)&7 + bk
	bm = bl + 20
	fs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if base.B2i32(uint32(fs) < uint32(bm))|base.B2i32(uint32(bm) < uint32(bk)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bm
	if bl != 0 {
		s = bl
		goto O
	}
N:
	m.StepsLeft = b - 1
	ft = Fn2611(m, am, 20)
	a = m.M
	b = m.StepsLeft
	bn = ft
a3:
	if bn != 0 {
		s = bn
		goto O
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu)+73)) = uint8(fv)
	v = 0
a4:
	if v == 0 {
		e = aj
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fA))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v + 12
	fB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fB + 1
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if b6 == 1026 {
		goto a5
	}
	ca = b6
a6:
	if ca == 1047 {
		goto a7
	}
a8:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	cb = fD
	goto aw
aX:
	m.StepsLeft = b - 1
	e5 = Fn2612(m, ah, 20)
	a = m.M
	b = m.StepsLeft
	bd = e5
	goto aY
M:
	gx = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	fl = 1110
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(fl)
	fm = 135
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	fo = fn & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = gx | gy<<32
	bi = k
	goto a1
aZ:
	m.StepsLeft = b - 1
	fg = Fn2612(m, ak, 28)
	a = m.M
	b = m.StepsLeft
	bh = fg
	goto a0
O:
	fw = 1002
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fy = fx & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fy)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = base.I64_extend_i32_u(fp)<<32 | gz
	v = s
	goto a4
a2:
	m.StepsLeft = b - 1
	fr = Fn2612(m, am, 20)
	a = m.M
	b = m.StepsLeft
	bn = fr
	goto a3
a5:
	b7 = v
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if b9 == 1026 {
		b7 = b8
		goto a9
	}
	ca = b9
	goto a6
a7:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fC | 1
	goto a8
ba:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+92)))
	if fO == 0 {
		goto ba
	}
	cs = bq + 4
	ct = E + 60
	cu = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, cs, ct, cu)
	a = m.M
	b = m.StepsLeft
	cv = 0
	m.StepsLeft = b - 1
	bv = Fn2726(m, ct, E, cs, cu, 3, -1, cv)
	a = m.M
	b = m.StepsLeft
	if bv == cv {
		ao = bv
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = fP | 131072
	ao = bv
	goto g
ax:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if fF&2 != 0 {
		goto d
	}
	ao = 1
	goto g
ay:
	cg = int32(1) << (uint(cf) % 32)
	goto az
P:
	cr = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if cr == 0 {
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+cr<<3-8)))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+160))
	if uint32(fL) <= uint32(fK) {
		goto d
	}
	goto b
aA:
	ci = ch + br*84
	fH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if fH == 536871021 {
		bu = ci
		goto P
	}
	goto aB
aD:
	co = ch + bt*84
	fI = *(*int32)(unsafe.Add(a, uint32(co)))
	if fI == 536871021 {
		bu = co
		goto P
	}
	goto aE
bb:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+92)))
	if fZ == 0 {
		goto bb
	}
	cL = bx + 4
	cM = H + 60
	cN = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, cL, cM, cN)
	a = m.M
	b = m.StepsLeft
	cO = 0
	m.StepsLeft = b - 1
	bC = Fn2726(m, cM, H, cL, cN, 3, -1, cO)
	a = m.M
	b = m.StepsLeft
	if bC == cO {
		aq = bC
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f0 | 536870912
	aq = bC
	goto i
aF:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+7)))
	if fR&32 != 0 {
		goto h
	}
	aq = 1
	goto i
aG:
	cz = int32(1) << (uint(cy) % 32)
	goto aH
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if cK == 0 {
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+cK<<3-8)))
	fX = *(*int32)(unsafe.Add(a, uint32(H)+160))
	if uint32(fX) <= uint32(fW) {
		goto h
	}
	goto c
aI:
	cB = cA + by*84
	fT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if fT == 536871017 {
		bB = cB
		goto Q
	}
	goto aJ
aL:
	cH = cA + bA*84
	fU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fU == 536871017 {
		bB = cH
		goto Q
	}
	goto aM
t:
	gd = 1077
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(gd)
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	gf = ge & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(gf)
	gA = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gA
	t = l
	goto j
aN:
	m.StepsLeft = b - 1
	f8 = Fn2612(m, ar, 28)
	a = m.M
	b = m.StepsLeft
	bH = f8
	goto aO
}
func Fn3100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cb, H, eS, c, i, eT, aF, eU, aG, eV, eW, eX, eY, eZ, I int32
	var e0, e1, e2, e3, e4, J, e5, cc, K, cd, e6, s, e7, aH, e8, ce int32
	var cf, aI, e, x, l, u, y, cg, aJ, e9, aK, ch, L, ci, aL, aM int32
	var N, aN, aO, cj, ck, fa, cl, cm, cn, co, aP, cp, aQ, aR, cq, cr int32
	var cs, aS, ct, aT, O, P, Q, R, cu, S, cv, cw, cx, cy, cz, cA int32
	var aU, aV, aW, aX, aY, aZ, T, U, cB, cC, cD, a0, a1, a2, cE, fb int32
	var n, z, cF, cG, a3, fc, fd, fe, cH, ff, fg, fh, fi, cI, fj, fk int32
	var cJ, q, a4, fl, fm, a5, fn, fo, cK, fp, a6, a7, A, V, fq, fr int32
	var a8, fs, ft, fu, fv, fw, p, fx, fy, fz, fA, fB, fC, fD, fE, cL int32
	var W, cM, cN, fF, fG, fH, cO, fI, a9, fJ, f, B, o, v, C, cP int32
	var ba, fK, bb, cQ, X, cR, bc, bd, Y, be, bf, cS, cT, fL, cU, cV int32
	var cW, cX, bg, cY, bh, bi, cZ, c0, c1, bj, c2, bk, Z, aa, ab, ac int32
	var c3, ad, c4, c5, c6, c7, c8, c9, bl, bm, bn, bo, bp, bq, ae, af int32
	var da, db, dc, br, bs, bt, dd, fM, bu, fN, bv, g, bw, de, bx, df int32
	var by, dg, bz, dh, di, fO, bA, dj, bB, bC, j, dk, dl, bD, dm, bE int32
	var dn, fP, do, fQ, dp, dq, ag, bF, d, dr, fR, fS, fT, ds, dt, ah int32
	var du, dv, fU, D, ai, dw, dx, fV, fW, fX, dy, fY, bG, fZ, dz, f0 int32
	var f1, f2, dA, dB, f3, f4, aj, f5, f6, f7, f8, dC, bH, dD, f9, ga int32
	var gb, gc, t, bI, gd, dE, dF, dG, dH, dI, ge, dJ, gf, gg, gh, dK int32
	var gi, gj, dL, dM, dN, dO, ak, al, dP, dQ, gk, dR, dS, dT, gl, dU int32
	var bJ, gm, gn, gp, dV, bK, gq, gr, gs, gt, dW, dX, gu, gv, gw, am int32
	var dY, gx, gy, gz, gA, gB, dZ, gC, gD, gE, gF, d0, d1, gG, gH, d2 int32
	var gI, gJ, bL, gK, bM, bN, d3, gL, d4, gM, gN, gO, k, d5, d6, d7 int32
	var d8, bO, gP, E, bP, d9, ea, bQ, eb, ec, bR, gQ, bS, gR, an, ed int32
	var gS, ee, gT, bT, bU, ef, ao, ap, eg, eh, aq, ei, gU, ej, gV, gW int32
	var ek, bV, bW, ar, as, el, em, en, gX, eo, ep, eq, bX, F, gY, er int32
	var gZ, at, g0, bY, bZ, es, g1, g2, b0, g3, g4, g5, et, g6, g7, g8 int32
	var b1, g9, au, av, eu, ha, hb, hc, hd, he, ev, hf, hg, ew, hh, hi int32
	var ex, hj, ey, b2, ez, hk, hl, hm, hn, ho, eA, hp, hq, hr, b3, hs int32
	var ht, aw, eB, hu, r, hv, hw, ax, w, eC, hx, hy, hz, b4, b5, hA int32
	var b6, hB, ay, eD, az, eE, eF, eG, hC, b7, eH, b8, hD, hE, hF, hG int32
	var eI, b9, eJ, eK, eL, hH, eM, h, hI, aA, hJ, hK, aB, hL int32
	var eN, hM, ca, aC, aD, eO, eP, eQ, eR, aE, hN, hO, hP, hQ int64
	_, _ = gd, gC
	G = l2
	cb = l4
	H = 0
	eS = m.G0
	c = eS - 112
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+144))
	if aF == H {
		goto K
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+140))
	J = *(*int32)(unsafe.Add(a, uint32(e4+aF<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = aF - 1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+392)))
	if e5 == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cc == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryFill(m, J, int32(0), int32(393))
	K = J
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	if K == 0 {
		h = H
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cd != 0 {
		goto L
	}
	s = H
M:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+424))
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eN
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+74)) = uint16(aH)
	e8 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	ce = 16
	cf = l3 + ce
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cf
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aI
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hM
	e = c + 32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if x&ce == aH {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if l == u {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if x&7 == 0 {
		goto N
	}
	ch = x & 1
	L = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&2 == 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ch != 0 {
		goto P
	}
	aY = l
	aZ = y + l<<2
	T = L
	U = ct
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cB&1073741823 != 0 {
		goto b
	}
	if cB&1073741824 != 0 {
		goto R
	}
	if uint32(aY) < uint32(aL) {
		a0 = T
		a1 = U
		goto p
	}
	cD = U + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cD
	a0 = T
	a1 = cD
p:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a2
	if a2 != u {
		aY = a2
		aZ = aZ + 4
		T = a0
		U = a1
		goto Q
	}
b:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cE != fb {
		goto S
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bu
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+404))
	if uint32(fN) < uint32(bu) {
		goto U
	}
V:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bv
	g = *(*int32)(unsafe.Add(a, uint32(l1)+400))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if de != 0 {
		by = l1
		dg = de
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == 0 {
		goto W
	}
	df = *(*int32)(unsafe.Add(a, uint32(bx)+420))
	if df != 0 {
		by = bx
		dg = df
		goto q
	}
	bB = 0
	bC = bv
r:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bB
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	dk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dk != 0 {
		goto X
	}
Y:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dq
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(dq)
	ag = c + 96
	bF = m.G0
	d = bF + -64
	m.G0 = d
	if uint32((G-5)&255) <= 1 {
		goto Z
	}
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eQ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eQ
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(l3)))
	ds = 6
	dt = fS
	ah = fT
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	du = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(du)
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = du
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l3 + 16
	m.StepsLeft = b - 1
	Fn3101(m, bF+-56)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dv != fU {
		goto ab
	}
ac:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if f2&2 != 0 {
		goto ad
	}
	dA = 16777216
ae:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if dB != 4 {
		goto af
	}
ag:
	m.G0 = d - -64
	aj = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aj
	if 268435456 <= uint32(aj) {
		goto ah
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if aj == f6 {
		goto ai
	}
	dC = aj
aj:
	bH = dC + 1
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = bH
	if bH != 0 {
		goto ak
	}
	dD = 0
	m.StepsLeft = b - 1
	Fn10874(m, dD, dD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = eU + 1
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(eV) < uint32(aG) {
		goto al
	}
am:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if uint32(eX) < uint32(aG) {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	I = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		base.MemoryFill(m, I, int32(0), int32(400))
		e0 = *(*int32)(unsafe.Add(a, uint32(i)))
		e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
		*(*int32)(unsafe.Add(a, uint32(e0+e1<<2))) = I
		e2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = e2 + 1
		K = I
		goto o
	}
s:
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+73)) = uint8(e3)
	K = 0
	goto o
al:
	m.StepsLeft = b - 1
	eW = Fn2953(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if eW == 0 {
		goto s
	}
	goto am
an:
	eY = *(*int32)(unsafe.Add(a, uint32(i)+144))
	m.StepsLeft = b - 1
	eZ = Fn2953(m, i+140, aG-eY)
	a = m.M
	b = m.StepsLeft
	if eZ == 0 {
		goto s
	}
	goto ao
ap:
	hK = m.G0
	aB = hK - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE
	m.StepsLeft = b - 1
	hL = Fn10873(m, 8584077, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = hL
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hI = m.G0
	aA = hI - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz
	m.StepsLeft = b - 1
	hJ = Fn10873(m, 8584077, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = hJ
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 112
	m.StepsLeft = b
	return h
L:
	e6 = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	s = e6
	goto M
N:
	cg = l
	aJ = y + l<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if e9&1073741823 != 0 {
		goto b
	}
	aK = cg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aK
	if aK != u {
		cg = aK
		aJ = aJ + 4
		goto ar
	}
	goto b
O:
	if ch != 0 {
		goto as
	}
	cp = l
	aQ = y + l<<2
	aR = L
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cq&1073741823 != 0 {
		goto b
	}
	if cq&1073741824 != 0 {
		goto au
	}
	cs = aR
av:
	aS = cp + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aS
	if aS != u {
		cp = aS
		aQ = aQ + 4
		aR = cs
		goto at
	}
	goto b
as:
	aM = l
	N = y + l<<2
	aN = L
	aO = ci
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if cj&1073741823 != 0 {
		goto b
	}
	if uint32(aM) < uint32(aL) {
		goto ax
	}
	cl = aO
	cm = cj
ay:
	if cm&1073741824 != 0 {
		goto az
	}
	co = aN
aA:
	aP = aM + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aP
	if aP != u {
		aM = aP
		N = N + 4
		aN = co
		aO = cl
		goto aw
	}
	goto b
ax:
	ck = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(ck)
	fa = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = ck
	cm = fa
	goto ay
az:
	cn = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cn
	co = cn
	goto aA
au:
	cr = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cr
	cs = cr
	goto av
P:
	aT = l
	O = y + l<<2
	P = L
	Q = ci
	R = ct
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if cu&1073741823 != 0 {
		goto b
	}
	if uint32(aT) < uint32(aL) {
		goto aC
	}
	if cu&1073741824 == 0 {
		cz = Q
		goto t
	}
	cx = Q
aD:
	cy = P + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cy
	aU = cy
	aV = cx
	aW = R
u:
	aX = aT + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aX
	if aX != u {
		aT = aX
		O = O + 4
		P = aU
		Q = aV
		R = aW
		goto aB
	}
	goto b
t:
	cA = R + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cA
	aU = P
	aV = cz
	aW = cA
	goto u
aC:
	S = Q + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(S)
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if cv&1073741824 != 0 {
		cx = S
		goto aD
	}
	cw = 0
	if base.B2i32(x&8 == cw)|base.B2i32(cv&1073741823 == cw) != 0 {
		aU = P
		aV = S
		aW = R
		goto u
	}
	cz = S
	goto t
R:
	cC = T + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cC
	a0 = cC
	a1 = U
	goto p
S:
	n = cE
	z = H
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(cF) <= 16777215 {
		goto aF
	}
aG:
	a3 = 0
	m.StepsLeft = b - 1
	Fn2962(m, l1, a3, 293, a3)
	a = m.M
	b = m.StepsLeft
	h = a3
	goto a
aH:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(fc) <= uint32(n) {
		goto aI
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if fo&7 != 0 {
		goto aJ
	}
	cK = 0
aK:
	a6 = z & -16777216
	a7 = cK
	ca = 1
v:
	A = a6
	V = a7
	aC = ca
	aD = 4294901760
h:
	eO = base.I64_extend_i32_u(A)<<32 | aD | base.I64_extend_i32_u(V)<<8 | aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eO
	fq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+n<<2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eO
	a8 = 0
	m.StepsLeft = b - 1
	fs = Fn3096(m, l0, l1, fr&1073741823, c+8)
	a = m.M
	b = m.StepsLeft
	if fs == a8 {
		h = a8
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fv = *(*int32)(unsafe.Add(a, uint32(ft+fu<<2)))
	m.StepsLeft = b - 1
	fw = Fn3262(m, e7, l1, fv&1073741823, 1)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		h = a8
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(p) < uint32(fx) {
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(p) < uint32(fy) {
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(p) < uint32(fz) {
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(p) < uint32(fA) {
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(p) < uint32(fB) {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(fC) <= uint32(p) {
		goto d
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if fD != 0 {
		goto d
	}
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cL
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if W&7 == 0 {
		goto i
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(W&1 == cM)|base.B2i32(uint32(cN) <= uint32(p)) == cM {
		goto aL
	}
aM:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cO = *(*int32)(unsafe.Add(a, uint32(fH+p<<2)))
	if cO&1073741824 != 0 {
		goto aN
	}
	a9 = 0
	if base.B2i32(W&2 == a9)|(base.B2i32(W&8 == a9)|base.B2i32(cO&1073741823 == a9))&base.B2i32(uint32(p) < uint32(cN)) != 0 {
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fJ + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p + 1
	f = c + 32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if B&16 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+36))
	v = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if o == v {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if B&7 == 0 {
		goto aO
	}
	cQ = B & 1
	X = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(f)+42)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&2 == 0 {
		goto aP
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if cQ != 0 {
		goto aQ
	}
	bp = o
	bq = C + o<<2
	ae = X
	af = c2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(bq)))
	if da&1073741823 != 0 {
		goto c
	}
	if da&1073741824 != 0 {
		goto aS
	}
	if uint32(bp) < uint32(bc) {
		br = ae
		bs = af
		goto w
	}
	dc = af + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dc
	br = ae
	bs = dc
w:
	bt = bp + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bt
	if bt != v {
		bp = bt
		bq = bq + 4
		ae = br
		af = bs
		goto aR
	}
c:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if dd != fM {
		n = dd
		z = A
		goto aE
	}
	goto T
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(cG) < 16777216 {
		goto aH
	}
	goto aG
aJ:
	a6 = z & -16777216
	a7 = 0
	ca = 8
	goto v
aT:
	A = cG | z&-16777216
	V = q
	aC = 6
	aD = 0
	goto h
aU:
	A = a5 | cF
	V = q
	aC = 5
	aD = 0
	goto h
aV:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+74)))
	A = a5 | fp
	V = 1
	aC = 4
	aD = 0
	goto h
aI:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(n) < uint32(fd) {
		goto aW
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(n) < uint32(ff) {
		q = 2
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(n) < uint32(fg) {
		q = 3
		goto e
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(n) < uint32(fh) {
		goto aX
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(n) < uint32(fj) {
		q = 5
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(n) < uint32(fk) {
		goto aY
	}
	cJ = 8
aZ:
	q = cJ
e:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if a4&7 == 0 {
		cK = q
		goto aK
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+n<<2)+3)))
	if fm&64 != 0 {
		goto aT
	}
	a5 = z & -16777216
	if a4&1 != 0 {
		goto a0
	}
a1:
	if a4&2 != 0 {
		goto aU
	}
	a6 = a5
	a7 = 6
	ca = 3
	goto v
aW:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if fe&8 != 0 {
		goto a2
	}
	cH = 1
a3:
	q = cH
	goto e
a2:
	cH = 3
	goto a3
aX:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if fi&32 != 0 {
		goto a4
	}
	cI = 4
a5:
	q = cI
	goto e
a4:
	cI = 6
	goto a5
aY:
	cJ = 7
	goto aZ
a0:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(n) < uint32(fn) {
		goto aV
	}
	goto a1
aL:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+74)))
	fG = fF + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+74)) = uint16(fG)
	goto aM
aN:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fI + 1
	goto i
aO:
	cP = o
	ba = C + o<<2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fK&1073741823 != 0 {
		goto c
	}
	bb = cP + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bb
	if bb != v {
		cP = bb
		ba = ba + 4
		goto a6
	}
	goto c
aP:
	if cQ != 0 {
		goto a7
	}
	cY = o
	bh = C + o<<2
	bi = X
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cZ&1073741823 != 0 {
		goto c
	}
	if cZ&1073741824 != 0 {
		goto a9
	}
	c1 = bi
ba:
	bj = cY + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bj
	if bj != v {
		cY = bj
		bh = bh + 4
		bi = c1
		goto a8
	}
	goto c
a7:
	bd = o
	Y = C + o<<2
	be = X
	bf = cR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cS&1073741823 != 0 {
		goto c
	}
	if uint32(bd) < uint32(bc) {
		goto bc
	}
	cU = bf
	cV = cS
bd:
	if cV&1073741824 != 0 {
		goto be
	}
	cX = be
bf:
	bg = bd + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bg
	if bg != v {
		bd = bg
		Y = Y + 4
		be = cX
		bf = cU
		goto bb
	}
	goto c
bc:
	cT = bf + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(cT)
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	cU = cT
	cV = fL
	goto bd
be:
	cW = be + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cW
	cX = cW
	goto bf
a9:
	c0 = bi + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = c0
	c1 = c0
	goto ba
aQ:
	bk = o
	Z = C + o<<2
	aa = X
	ab = cR
	ac = c2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if c3&1073741823 != 0 {
		goto c
	}
	if uint32(bk) < uint32(bc) {
		goto bh
	}
	if c3&1073741824 == 0 {
		c8 = ab
		goto x
	}
	c6 = ab
bi:
	c7 = aa + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = c7
	bl = c7
	bm = c6
	bn = ac
y:
	bo = bk + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bo
	if bo != v {
		bk = bo
		Z = Z + 4
		aa = bl
		ab = bm
		ac = bn
		goto bg
	}
	goto c
x:
	c9 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = c9
	bl = aa
	bm = c8
	bn = c9
	goto y
bh:
	ad = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(ad)
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if c4&1073741824 != 0 {
		c6 = ad
		goto bi
	}
	c5 = 0
	if base.B2i32(B&8 == c5)|base.B2i32(c4&1073741823 == c5) != 0 {
		bl = aa
		bm = ad
		bn = ac
		goto y
	}
	c8 = ad
	goto x
aS:
	db = ae + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = db
	br = db
	bs = af
	goto w
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+404)) = bu
	goto V
q:
	bz = *(*int32)(unsafe.Add(a, uint32(dg)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(by)+320))
	if uint32(dh) <= uint32(bz) {
		goto aq
	}
	di = -1879048192
	fO = *(*int32)(unsafe.Add(a, uint32(by)+316))
	bA = *(*int32)(unsafe.Add(a, uint32(fO+bz<<2)))
	if bA <= di {
		goto bj
	}
	dj = bA
bk:
	bB = dj & 268435455
	bC = base.B2i32(-1879048193 < bA)
	goto r
W:
	bB = 0
	bC = bv
	goto r
bj:
	dj = di
	goto bk
X:
	dl = dk
	bD = cf
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dm&805306368 == 268435456 {
		goto bm
	}
bn:
	dp = dl - 1
	if dp != 0 {
		dl = dp
		bD = bD + 4
		goto bl
	}
	goto Y
bm:
	bE = dm & 268435455
	dn = *(*int32)(unsafe.Add(a, uint32(g)+276))
	if uint32(dn) <= uint32(bE) {
		goto ap
	}
	fP = *(*int32)(unsafe.Add(a, uint32(g)+272))
	do = *(*int32)(unsafe.Add(a, uint32(fP+bE<<2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(do)+8))
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = fQ | 6
	goto bn
Z:
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l3)))
	ds = 36
	dt = dr
	ah = dr
	goto aa
ab:
	D = dv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if ai&7 == 0 {
		goto j
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(ai&1 == dw)|base.B2i32(uint32(dx) <= uint32(D)) == dw {
		goto bp
	}
bq:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dy = *(*int32)(unsafe.Add(a, uint32(fX+D<<2)))
	if dy&1073741824 != 0 {
		goto br
	}
	bG = 0
	if base.B2i32(ai&2 == bG)|(base.B2i32(ai&8 == bG)|base.B2i32(dy&1073741823 == bG))&base.B2i32(uint32(D) < uint32(dx)) != 0 {
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fZ + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = D + 1
	m.StepsLeft = b - 1
	Fn3101(m, bF+-56)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dz != f0 {
		D = dz
		goto bo
	}
	goto ac
bp:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	fW = fV + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(fW)
	goto bq
br:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fY + 1
	goto j
ad:
	dA = f1
	goto ae
bs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
af:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if f3 != 0 {
		goto bs
	}
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(ag))) = dB
	goto ag
f:
	if ak == 0 {
		h = j
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+400))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+156))
	if uint32(al) < uint32(dQ) {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn10874(m, al, dQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+74)) = uint8(f5)
	ak = 0
	goto f
ak:
	eR = *(*int64)(unsafe.Add(a, uint32(c+88)))
	aE = *(*int64)(unsafe.Add(a, uint32(ag)))
	ga = *(*int32)(unsafe.Add(a, uint32(c+104)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c+111))))
	gc = *(*int32)(unsafe.Add(a, uint32(g)+152))
	t = gc + bH*20
	bI = 0
	*(*uint16)(unsafe.Add(a, uint32(t-2))) = uint16(bI)
	*(*uint8)(unsafe.Add(a, uint32(t-4))) = uint8(gb)
	*(*int32)(unsafe.Add(a, uint32(t-8))) = bI
	*(*int32)(unsafe.Add(a, uint32(t-16))) = ga
	gd = base.B2i32(aE&1095216660480 == 0)
	if aE&1095216660480 == 0 {
		goto bu
	}
	dE = base.I32_wrap_i64(aE)
bv:
	*(*int32)(unsafe.Add(a, uint32(t-12))) = dE
	dF = base.I32_wrap_i64(int64(uint64(eR)>>32)) & 255
	if dF != 0 {
		goto bw
	}
	dG = 0
bx:
	*(*int32)(unsafe.Add(a, uint32(t-20))) = dG
	dH = 0
	if aE&1095216660480 == 0 {
		goto by
	}
	dI = 2
bz:
	ge = base.B2i32(dF != dH) | dI
	*(*uint8)(unsafe.Add(a, uint32(t-3))) = uint8(ge)
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+188))
	gf = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if dJ == gf {
		goto bA
	}
	dK = dJ
bB:
	gi = *(*int32)(unsafe.Add(a, uint32(g)+184))
	*(*int32)(unsafe.Add(a, uint32(gi+dK<<2))) = l3
	gj = *(*int32)(unsafe.Add(a, uint32(g)+188))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = gj + dL
	ak = dL
	goto f
bC:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+73)) = uint8(f9)
	ak = 0
	goto f
ai:
	m.StepsLeft = b - 1
	f7 = Fn3253(m, g+152)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		goto bC
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+156))
	dC = f8
	goto aj
bu:
	dE = bI
	goto bv
bw:
	dG = base.I32_wrap_i64(eR)
	goto bx
by:
	dI = dH
	goto bz
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if dM != 0 {
		goto bE
	}
	dO = 0
	m.StepsLeft = b - 1
	Fn10874(m, dO, dO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	gg = Fn3372(m, g+184)
	a = m.M
	b = m.StepsLeft
	if gg == 0 {
		goto bD
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+188))
	dK = gh
	goto bB
bE:
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = dM - dN
	*(*uint8)(unsafe.Add(a, uint32(bw)+73)) = uint8(dN)
	ak = 0
	goto f
z:
	if dX == 0 {
		h = j
		goto a
	}
	if base.B2i32(int32(1)<<(uint(G)%32)&926 == 0)|base.B2i32(9 < uint32(G)) != 0 {
		goto A
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if gu != 1 {
		goto A
	}
	gv = 209
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dY = am + 5
	if dY < 0 {
		goto bF
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(gz-am) <= 4 {
		goto bG
	}
	dZ = dY
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dZ
	gC = 25498632
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if gD&1 != 0 {
		goto bI
	}
bJ:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d0 = gF + am
	*(*int32)(unsafe.Add(a, uint32(d0)+1)) = gw
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(gv)
	d1 = int32(*(*int8)(unsafe.Add(a, _consts[6])))
	if 0 <= d1 {
		d2 = d1
		goto bK
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+am)+1)))
	d2 = gH + 2
bK:
	gI = int32(*(*int8)(unsafe.Add(a, _consts[7])))
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	bL = gI + (gJ - d2)
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = bL
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(gK) < uint32(bL) {
		goto bL
	}
bM:
	bM = 1
B:
	if bM == 0 {
		h = j
		goto a
	}
A:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bN
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d3 != 0 {
		goto bN
	}
	d4 = -1
bO:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if gO == bN {
		goto bP
	}
	er = bN
bQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	at = gZ + er<<4
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(at))) = gM
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+212)) = g0 + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s == bY {
		goto C
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	es = bZ + 1
	if es < 0 {
		goto bR
	}
	b0 = l1 + 12
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bZ == g3 {
		goto bS
	}
	et = es
bT:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = et
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g7 = 177
	*(*uint8)(unsafe.Add(a, uint32(g6+bZ))) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	b1 = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = b1
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(g9) < uint32(b1) {
		goto bU
	}
bV:
	if uint32(s) < uint32(bY) {
		goto bW
	}
bX:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ez = b2 + 1
	if ez < 0 {
		goto bY
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b2 == hm {
		goto bZ
	}
	eA = ez
b0:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eA
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hq = 226
	*(*uint8)(unsafe.Add(a, uint32(hp+b2))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	b3 = hr - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = b3
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(b3) <= uint32(hs) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = b3
C:
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(cb)
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ht == 0 {
		goto D
	}
	aw = l0 + 32
	if cb != 0 {
		goto b1
	}
b2:
	b6 = 1
E:
	if b6 != 0 {
		goto D
	}
	h = j
	goto a
b3:
	dW = 0
	m.StepsLeft = b - 1
	Fn10874(m, dW, dW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	gk = *(*int32)(unsafe.Add(a, uint32(dP)+152))
	dR = gk + al*20
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+16)))
	if uint32(dS) <= 13 {
		goto b4
	}
b5:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+17)))
	dU = int32(uint32(gl&2) >> 1)
b6:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(dU)
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bJ
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if gm == bJ {
		goto b7
	}
	dV = bJ
b8:
	bK = dV + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+320)) = bK
	if bK == 0 {
		goto b3
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	*(*int32)(unsafe.Add(a, uint32(gq+bK<<2-4))) = al | 1610612736
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+364)))
	if gr == 0 {
		goto b9
	}
ca:
	dX = 1
	goto z
b4:
	dT = 1
	if dT<<(uint(dS)%32)&12800 != 0 {
		dU = dT
		goto b6
	}
	goto b5
b7:
	m.StepsLeft = b - 1
	gn = Fn1084(m, l1+312, 1)
	a = m.M
	b = m.StepsLeft
	if gn != 0 {
		gp = *(*int32)(unsafe.Add(a, uint32(l1)+320))
		dV = gp
		goto b8
	}
	dX = 0
	goto z
b9:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(gt)
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = gs
	goto ca
bF:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(gx)+74)) = uint8(gy)
	bM = 0
	goto B
bG:
	m.StepsLeft = b - 1
	gA = Fn2959(m, l1+12, 5)
	a = m.M
	b = m.StepsLeft
	if gA != 0 {
		gB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		dZ = gB + 5
		goto bH
	}
	bM = 0
	goto B
bI:
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	*(*int32)(unsafe.Add(a, uint32(l1)+300)) = gE + 1
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = bL
	goto bM
bN:
	gL = *(*int32)(unsafe.Add(a, uint32(d3)+60))
	d4 = gL
	goto bO
bP:
	k = l1 + 204
	d5 = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if d6 == 16 {
		goto cb
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if E == 0 {
		goto cc
	}
	if 67108863 < uint32(E) {
		goto cd
	}
	bP = 1
	d9 = E << 5
	ea = E
	bQ = E<<(uint(bP)%32) | base.B2i32(15 < uint32(bP<<(uint(0-base.I32_clz(d9-bP))%32)-d9))
ce:
	eb = bQ << 4
	m.StepsLeft = b - 1
	ec = Fn1061(m, eb)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		ek = ea
		bV = d6
		bW = ec
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if bR&1 != 0 {
		goto cf
	}
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+73)) = uint8(gQ)
	F = 0
g:
	if F == 0 {
		h = j
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	er = gY
	goto bQ
k:
	F = bX
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ep
	bX = 1
	goto k
F:
	if ek == 0 {
		goto cg
	}
	ar = bW
	as = bV
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = hQ
	el = 16
	em = as + el
	en = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(em) < uint32(en+gX<<4) {
		ar = ar + el
		as = em
		goto ch
	}
	eo = en
ci:
	m.StepsLeft = b - 1
	Fn1062(m, eo)
	a = m.M
	b = m.StepsLeft
	ep = bW
	eq = bQ
	goto G
cf:
	aq = 0
	ei = bR & -2
	gU = *(*int32)(unsafe.Add(a, uint32(ei)+112))
	m.StepsLeft = b - 1
	ej = Fn5610(m, gU, aq, eb, aq, ei)
	a = m.M
	b = m.StepsLeft
	if ej == aq {
		bX = aq
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = gV
	bV = gW
	bW = ej
	goto F
H:
	ef = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ef != 0 {
		goto cj
	}
ck:
	ep = bU
	eq = d5
	goto G
cl:
	an = 0
	ed = bO & -2
	gS = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	m.StepsLeft = b - 1
	ee = Fn5610(m, gS, an, 16, an, ed)
	a = m.M
	b = m.StepsLeft
	if ee == an {
		bX = an
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l1+208)))
	bT = gT
	bU = ee
	goto H
cb:
	d7 = 16
	m.StepsLeft = b - 1
	d8 = Fn1061(m, d7)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		bT = d7
		bU = d8
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if bO&1 != 0 {
		goto cl
	}
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+73)) = uint8(gP)
	F = 0
	goto g
cd:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS&1 != 0 {
		goto cm
	}
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(bS)+74)) = uint8(gR)
	F = 0
	goto g
cc:
	ea = 0
	bQ = d5
	goto ce
cm:
	m.StepsLeft = b - 1
	Fn6732(m, bS&-2)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto g
cj:
	ao = bU
	ap = bT
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = hO
	eg = 16
	eh = ap + eg
	if uint32(eh) < uint32(bT+ef<<4) {
		ao = ao + eg
		ap = eh
		goto cn
	}
	goto ck
cg:
	eo = bV
	goto ci
bR:
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g1)+74)) = uint8(g2)
	h = j
	goto a
bS:
	m.StepsLeft = b - 1
	g4 = Fn11124(m, b0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		h = j
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = g5 + 1
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = b1
	goto bV
bW:
	au = s
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eu = av + 4
	if eu < 0 {
		goto cp
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(hc-av) <= 3 {
		goto cq
	}
	ev = eu
cr:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ev
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hg = 178
	*(*uint8)(unsafe.Add(a, uint32(hf+av))) = uint8(hg)
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(hh) < uint32(ew) {
		goto cs
	}
ct:
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ex = hi + av
	*(*uint16)(unsafe.Add(a, uint32(ex)+1)) = uint16(au)
	hj = int32(uint32(au) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ex+3))) = uint8(hj)
	ey = au + 1
	if bY != ey {
		au = ey
		goto co
	}
	goto bX
cp:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(ha)+74)) = uint8(hb)
	h = j
	goto a
cq:
	m.StepsLeft = b - 1
	hd = Fn11124(m, b0, 4, 128)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		h = j
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ev = he + 4
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = ew
	goto ct
bY:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(hk)+74)) = uint8(hl)
	h = j
	goto a
bZ:
	m.StepsLeft = b - 1
	hn = Fn11124(m, b0, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		h = j
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eA = ho + 1
	goto b0
D:
	hB = m.G0
	ay = hB - 16
	m.G0 = ay
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eD != 0 {
		goto cu
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az == 0 {
		b7 = l1
		goto I
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)+420))
	if eE == 0 {
		b7 = az
		goto I
	}
	eF = az
	eG = eE
cv:
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+50)))
	eI = eF
	b9 = hC
cw:
	if uint32(b9) < 65535 {
		eK = b9
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 8471142
	eJ = 0
	m.StepsLeft = b - 1
	Fn2962(m, eI, eJ, 136, ay)
	a = m.M
	b = m.StepsLeft
	eM = eJ
cx:
	m.G0 = ay + 16
	h = eM
	goto a
b1:
	eB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	r = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto cy
	}
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(r))) = eB
cz:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = r
	if ax != 0 {
		goto cA
	}
	b4 = r
cB:
	b5 = 0
	if b4 == b5 {
		b6 = b5
		goto E
	}
	m.StepsLeft = b - 1
	hA = Fn3367(m, b4)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		b6 = b5
		goto E
	}
	goto b2
cy:
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(hv)+73)) = uint8(hw)
	goto cz
cA:
	w = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 0
	if w != 0 {
		goto cC
	}
cD:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	hz = *(*int32)(unsafe.Add(a, uint32(aw)))
	b4 = hz
	goto cB
cC:
	eC = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if eC != w+44 {
		goto cE
	}
cF:
	hx = *(*int32)(unsafe.Add(a, uint32(w)))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	goto cF
J:
	eL = 1
	hH = eK + eL
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(hH)
	eM = eL
	goto cx
l:
	eK = 1
	goto J
I:
	eH = *(*int32)(unsafe.Add(a, uint32(b7)+400))
	b8 = *(*int32)(unsafe.Add(a, uint32(eH)+460))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+52)))
	switch hD {
	case 0:
		goto cG
	case 1:
		goto cH
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	eF = l1
	eG = eD
	goto cv
m:
	hG = *(*int32)(unsafe.Add(a, uint32(eH)+388))
	eI = b7
	b9 = hG
	goto cw
cH:
	hF = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	if hF == -1 {
		goto l
	}
	goto m
cG:
	hE = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if hE != 0 {
		goto m
	}
	goto l
	goto l
}
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var ar uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ft, z, fu, T, bN, fv, fw, N, fx, fy, fz, k, bO, as, bP, bQ int32
	var fA, fB, bR, fC, fD, fE, bS, O, fF, bT, at, bU, fG, fH, bV, fI int32
	var Q, L, U, bW, fJ, fK, bX, fL, fM, bY, bZ, b0, c, h, fN, fO int32
	var d, P, R, l, b1, fP, fQ, fR, b2, fS, fT, au, fU, b3, b4, fV int32
	var fW, fX, fY, b5, fZ, V, f0, f1, b6, f2, A, b7, W, f3, b8, b9 int32
	var f4, f5, f6, f7, f8, f9, av, X, Y, ga, ca, gb, gc, gd, t, ge int32
	var gf, gg, gh, cb, cc, gi, cd, ce, aw, u, gj, gk, ax, gl, gm, gn int32
	var cf, cg, gp, ay, gq, gr, gs, ch, Z, gt, ci, az, cj, aA, ck, aB int32
	var cl, gu, cm, cn, co, cp, n, gv, B, gw, gx, gy, gz, gA, gB, gC int32
	var cq, gD, gE, gF, gG, gH, aC, gI, gJ, e, cr, cs, gK, ct, gL, cu int32
	var aD, aE, cv, aF, cw, cx, gM, gN, cy, cz, cA, cB, cC, aG, cD, cE int32
	var aa, cF, cG, ab, aH, cH, cI, aI, cJ, cK, cL, aJ, cM, aK, aL, aM int32
	var gO, cN, cO, cP, cQ, cR, gP, cS, cT, gQ, gR, cU, gS, cV, gT, cW int32
	var gU, gV, gW, gX, gY, aN, cX, gZ, g0, g1, aO, g2, g3, g4, C, aP int32
	var g5, cY, g6, ac, ad, cZ, g7, aQ, c0, g8, c1, c2, c3, g9, aR, c4 int32
	var ha, c5, c6, hb, hc, hd, he, c7, c8, hf, c9, D, hg, hh, hi, hj int32
	var hk, da, db, hl, dc, hm, dd, aS, de, aT, df, hn, ho, aU, hp, dg int32
	var hq, dh, di, hr, aV, hs, dj, dk, ht, E, aW, hu, hv, F, aX, hw int32
	var ae, hx, o, hy, S, dl, aY, dm, af, dn, do, dp, dq, aZ, dr, ds int32
	var dt, hz, du, dv, dw, dx, dy, a0, a1, a2, dz, hA, dA, dB, dC, a3 int32
	var a4, dD, hB, hC, dE, dF, hD, hE, ag, hF, i, dG, dH, hG, a5, hH int32
	var ah, dI, hI, v, hJ, hK, hL, hM, dJ, dK, hN, dL, dM, a6, w, hO int32
	var hP, a7, hQ, hR, hS, dN, dO, hT, a8, hU, hV, hW, dP, ai, hX, dQ int32
	var a9, dR, ba, dS, bb, dT, hY, dU, dV, dW, dX, p, hZ, G, h0, h1 int32
	var h2, h3, h4, h5, h6, dY, h7, h8, h9, ia, ib, bc, ic, id, j, dZ int32
	var d0, ie, d1, ig, d2, bd, be, d3, bf, d4, d5, ih, ii, d6, d7, d8 int32
	var d9, ea, bg, eb, ec, aj, ed, ee, ak, bh, ef, eg, bi, eh, ei, ej int32
	var bj, ek, bk, bl, bm, ij, el, em, en, eo, ep, ik, eq, er, il, im int32
	var es, in, et, io, eu, ip, iq, ir, is, it, bn, ev, iu, iv, iw, bo int32
	var ix, iy, iz, H, bp, iA, q, ew, iB, iC, iD, ex, iE, iF, bq, iG int32
	var ey, ez, iH, iI, iJ, iK, eA, iL, r, iM, iN, eB, iO, eC, al, iP int32
	var eD, eE, iQ, iR, iS, iT, iU, iV, br, am, an, iW, eF, iX, iY, iZ int32
	var x, i0, i1, i2, i3, eG, eH, i4, eI, eJ, bs, y, i5, i6, bt, i7 int32
	var i8, i9, eK, eL, ja, bu, jb, jc, jd, eM, ao, je, eN, bv, eO, bw int32
	var eP, bx, eQ, jf, eR, eS, eT, eU, s, jg, I, jh, ji, jj, jk, jl int32
	var jm, jn, eV, jo, jp, jq, jr, js, by, jt, ju, f, eW, eX, jv, eY int32
	var jw, eZ, bz, bA, e0, bB, e1, e2, jx, jy, e3, e4, e5, e6, e7, bC int32
	var e8, e9, ap, fa, fb, aq, bD, fc, fd, bE, fe, ff, fg, bF, fh, bG int32
	var bH, bI, jz, fi, fj, fk, fl, fm, jA, fn, fo, jB, jC, fp, jD, fq int32
	var jE, fr, jF, jG, jH, jI, jJ, bJ, fs, jK, jL, jM, bK, jN, jO, jP int32
	var J, bL, jQ, g, jR, jS, jT, K, bM, jU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ge, gf, gg, gt, gD, gI, g2, hd, hg, hh, hi, hF, hJ, hK, hL, hX
	_, _, _, _, _, _, _, _, _, _ = h7, ic, ix, i0, i1, i2, je, jo, jt, jN
	ft = m.G0
	z = ft - 16
	m.G0 = z
	fu = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	T = fu & -4
	bN = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = (bN+1)&16777215 | bN&-16777216
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if fv != 0 {
		goto e
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1308)))
	if fw != 1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(N)+152))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-1048576)+9)))
	if uint32(l1&1048575|fy<<20) <= uint32(fx) {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if fz&-536870912 == 1073741824 {
		goto C
	}
	k = l2 + 1592
D:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	as = bO + 8
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[8]))))
	bQ = as + bP
	fA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(bQ) <= uint32(fA) {
		goto E
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+68))
	bS = 0
	O = *(*int32)(unsafe.Add(a, uint32(fE)+80))
	m.StepsLeft = b - 1
	fF = Fn3680(m, O)
	a = m.M
	b = m.StepsLeft
	if fF != 99 {
		Q = bS
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	at = bT + 8
	bU = bP + at
	fG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(fG) < uint32(bU) {
		Q = bS
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = 2 | k
	fH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = fH + 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bV
	if bV != 200 {
		Q = at
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = k
	Q = at
f:
	if Q != 0 {
		c = Q
		goto d
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l2+l3<<2)+392))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32(U) < uint32(bW) {
		goto F
	}
	if U == 0 {
		goto G
	}
	bX = L + bW
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(fL)
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+2)))
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(fM)
H:
	bY = L + U
	if bY != 0 {
		c = bY
		goto d
	}
G:
	bZ = 0
	m.StepsLeft = b - 1
	b0 = Fn3394(m, l2+208, l3, bZ)
	a = m.M
	b = m.StepsLeft
	if b0 == bZ {
		goto I
	}
	c = b0
d:
	h = c & -1048576
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	if fN != 0 {
		goto J
	}
K:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[8]))))
	if d != 0 {
		goto L
	}
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P&32 != 0 {
		goto N
	}
	if base.B2i32(P&984 == 272)|base.B2i32(P&80 != 16) != 0 {
		g = d
		goto a
	}
	if P&4112 != 16 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if cY == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(cY)+256))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cZ != 0 {
		goto P
	}
Q:
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if c3 == 0 {
		ae = ac
		goto o
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	aR = g9
	c4 = c3 << 2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ac-ha) <= 1048575 {
		goto g
	}
	c5 = 4
	c6 = c4 - c5
	if c6 != 0 {
		aR = aR + c5
		c4 = c6
		goto R
	}
	ae = ac
o:
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ae
	o = hx + 112
	hy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hy == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dl = -2
	aY = *(*int32)(unsafe.Add(a, uint32(z+4)))
	dm = aY * -480352335
	if uint32(dm) <= 1 {
		goto S
	}
	af = dm & dl
T:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	do = int32(uint32(af) >> (uint(dn) % 32))
	dp = do << 2
	dq = S + dp
	aZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aZ == 0 {
		goto c
	}
	dr = 32 - dn
	if S != 0 {
		goto U
	}
	ds = 0
V:
	dt = S + ds<<2
	if af == aZ&-2 {
		goto W
	}
X:
	du = -1
	dv = int32(int64(du<<(uint(dr)%32)) ^ int64(du))
	dw = dv & (do + 1)
	dx = S + dw<<2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy == 0 {
		goto c
	}
	a0 = 2
	a1 = dy
	a2 = dw
	dz = dx
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == a1&-2 {
		goto Z
	}
aa:
	dA = (a0 + a2) & dv
	dB = S + dA<<2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC != 0 {
		a0 = a0 + 1
		a1 = dC
		a2 = dA
		dz = dB
		goto Y
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if dG&1016 == 144 {
		goto ab
	}
	dH = 4
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(c+dH)))
	a5 = hG << (uint(int32(uint32(dG^-1)>>10)&1) % 32)
	hH = m.G0
	ah = hH - 16
	m.G0 = ah
	dI = c & -1048576
	hI = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hI == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ae
	j = i + 40
	dZ = ah + 12
	d0 = 0
	ie = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bd = 32 - d2
	be = int32(1) << (uint(bd) % 32)
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d3 != 0 {
		goto ae
	}
	bf = d0
af:
	if uint32(int32(uint32(bf*3)>>2)) <= uint32(d1+ig) {
		goto ag
	}
	d8 = d2
	d9 = bd
	ea = be
	bg = d3
ah:
	eb = -2
	ec = ie * -480352335
	if uint32(ec) <= 1 {
		goto ai
	}
	aj = ec & eb
aj:
	ed = int32(uint32(aj) >> (uint(d8) % 32))
	ee = 2
	ak = bg + ed<<(uint(ee)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bh) < uint32(ee) {
		goto ak
	}
	eg = -1
	bi = 1
	eh = ak
	ei = ed
	ej = bh
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej | bj
	ek = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = (bi + ei) & int32(int64(eg<<(uint(d9)%32))^int64(eg))
	bl = ek + bk<<2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(bj) < uint32(bm) {
		bi = bi + bj
		eh = bl
		ei = bk
		ej = bm
		goto al
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	el = 2
	em = bl
	en = bm
	eo = ek + int32(1)<<(uint(32-ij)%32)<<(uint(el)%32) + bk<<(uint(el)%32)
am:
	ep = 1
	if en == ep {
		goto an
	}
	er = aj
ao:
	*(*int32)(unsafe.Add(a, uint32(em))) = er
	il = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = il
	im = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = im + 1
	es = ep
ap:
	if es == 0 {
		goto aq
	}
	in = *(*int32)(unsafe.Add(a, uint32(i)+64))
	et = int32(int64(in) + int64(a5))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = et
	io = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if uint32(et) <= uint32(io<<3) {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+144))
	ip = *(*int32)(unsafe.Add(a, uint32(eu)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+968))
	if iq == 3 {
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if ir != 99 {
		goto b
	}
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = is
	it = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bn = it - 1
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ev) <= uint32(bn) {
		goto ar
	}
	iu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(iu+bn<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(i))) = iv - -1048576
	iw = *(*int32)(unsafe.Add(a, uint32(eu)))
	bo = *(*int32)(unsafe.Add(a, uint32(iw)+68))
	ix = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bo)+1260)), base.Ui32(int32(1))))
	iy = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bo)+1276)), uint32(iy))
	m.StepsLeft = b - 1
	Fn7353(m, bo)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = ah + 16
	g = d
a:
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = jR + g
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jS + 1
	m.G0 = z + 16
	m.StepsLeft = b
	return c
as:
	jT = m.G0
	K = jT - 1056
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 8493466
	bM = K + 32
	m.StepsLeft = b - 1
	Fn3720(m, bM, 8452071, K+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	jU = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, jU, 8631474, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bM
	base.Wasm_trap_unreachable()
	for {
	}
at:
	q = c
au:
	ar++
	if ar&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if ew&1 != 0 {
		goto av
	}
	if ew&32 == 0 {
		goto p
	}
	ex = 12
aw:
	iE = *(*int32)(unsafe.Add(a, uint32(ex+q)))
	q = iE
	goto au
q:
	hv = m.G0
	F = hv - 1056
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8493466
	aX = F + 32
	m.StepsLeft = b - 1
	Fn3720(m, aX, 8452071, F+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	hw = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, hw, 8631474, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aX
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ht = m.G0
	E = ht - 1056
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8572203
	aW = E + 32
	m.StepsLeft = b - 1
	Fn3720(m, aW, 8452071, E+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	hu = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, hu, 8631474, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = T
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bO))) = k | 2
	fB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bR = fB + 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bR
	if bR != 200 {
		c = as
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = k
	c = as
	goto d
F:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[8]))))
	fK = U + fJ
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(fK)
	goto H
J:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(fO)
	goto K
L:
	base.MemoryCopy(m, c, l1, d)
	goto M
N:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1024 != 0 {
		goto at
	}
	l = c
ax:
	ar++
	if ar&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if b1&1 != 0 {
		goto ay
	}
	if b1&32 == 0 {
		goto r
	}
	b2 = 12
az:
	fS = *(*int32)(unsafe.Add(a, uint32(b2+l)))
	l = fS
	goto ax
aA:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&64 != 0 {
		goto aB
	}
	au = fT
aC:
	fU = 0
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if b3&1|R&16384 == fU {
		goto aD
	}
aE:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l&-1048576)+8)))
	if fW == 4 {
		g = d
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b3&64 != 0 {
		goto aF
	}
	b5 = fY
aG:
	if uint32((au-b5)>>1) <= uint32(fX) {
		g = d
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = fZ
aH:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f0 != 0 {
		goto aI
	}
	b6 = h + 32
aJ:
	if V < 0 {
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	A = V << 1
	m.StepsLeft = b - 1
	b7 = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto aK
	}
	Y = b7
aL:
	if A != 0 {
		goto aM
	}
aN:
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = 16
	gb = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ca))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	gc = ga&-38912 | ca
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(gc))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	gd = *(*int32)(unsafe.Add(a, uint32(h)))
	if gd == gb {
		goto aO
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	cr = z + 12
	cs = 0
	gK = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	aD = 32 - cu
	aE = int32(1) << (uint(aD) % 32)
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if cv != 0 {
		goto aP
	}
	aF = cs
aQ:
	if uint32(int32(uint32(aF*3)>>2)) <= uint32(ct+gL) {
		goto aR
	}
	cA = cu
	cB = aD
	cC = aE
	aG = cv
aS:
	cD = -2
	cE = gK * -480352335
	if uint32(cE) <= 1 {
		goto aT
	}
	aa = cE & cD
aU:
	cF = int32(uint32(aa) >> (uint(cA) % 32))
	cG = 2
	ab = aG + cF<<(uint(cG)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(aH) < uint32(cG) {
		goto aV
	}
	cI = -1
	aI = 1
	cJ = ab
	cK = cF
	cL = aH
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL | aJ
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	aK = (aI + cK) & int32(int64(cI<<(uint(cB)%32))^int64(cI))
	aL = cM + aK<<2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aJ) < uint32(aM) {
		aI = aI + aJ
		cJ = aL
		cK = aK
		cL = aM
		goto aW
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	cN = 2
	cO = aL
	cP = aM
	cQ = cM + int32(1)<<(uint(32-gO)%32)<<(uint(cN)%32) + aK<<(uint(cN)%32)
aX:
	cR = 1
	if cP == cR {
		goto aY
	}
	cT = aa
aZ:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cT
	gQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = gR + 1
	cU = cR
a0:
	if cU != 0 {
		goto a1
	}
	g4 = m.G0
	C = g4 - 1056
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 8528377
	aP = C + 32
	m.StepsLeft = b - 1
	Fn3720(m, aP, 8452071, C+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	g5 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, g5, 8631474, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto aA
ay:
	fP = 0
	fQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ&-8))))
	if fR&32 == fP {
		goto r
	}
	b2 = 8
	goto az
aB:
	au = c + 8
	goto aC
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(b4) <= uint32(int32(uint32(fV)>>4)) {
		V = b4
		goto aH
	}
	goto aE
aF:
	b5 = l + 8
	goto aG
aI:
	f1 = *(*int32)(unsafe.Add(a, uint32(c-8)))
	b6 = f1 & -4
	goto aJ
aK:
	W = 0
	f3 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(f3+172)))
	b9 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)+68))
	if b8 != f4 {
		av = W
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+968))
	if f6 != 0 {
		av = W
		goto h
	}
	m.StepsLeft = b - 1
	Fn3511(m, b9+832)
	a = m.M
	b = m.StepsLeft
	switch W {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if X == 0 {
		goto q
	}
	Y = X
	goto aL
h:
	X = av
	goto i
a2:
	m.StepsLeft = b - 1
	f9 = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	av = f9
	goto h
a4:
	m.StepsLeft = b - 1
	f8 = Fn1064(m, W, A)
	a = m.M
	b = m.StepsLeft
	X = f8
	goto i
a3:
	m.StepsLeft = b - 1
	f7 = Fn1063(m, A, 1)
	a = m.M
	b = m.StepsLeft
	X = f7
	goto i
aM:
	base.MemoryCopy(m, Y, au, A)
	goto aN
aO:
	t = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ge = 48
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	gg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(A)))
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(gh) < uint32(cb) {
		g = d
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	gi = *(*int32)(unsafe.Add(a, uint32(cc)+968))
	if gi != 0 {
		g = d
		goto a
	}
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if ce == -1 {
		goto a5
	}
	aw = ce
a6:
	if uint32(cd) < uint32(aw) {
		g = d
		goto a
	}
	u = cc + 832
	gj = 5
	gk = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gk+172)))
	gl = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+968))
	if gm != 0 {
		goto j
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+2349)) = uint16(cf)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+2348)) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(u)+2351)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(u)+2340)) = base.I64_extend_i32_u(cd) | base.I64_extend_i32_u(aw)<<32
	if gn == cg {
		goto a7
	}
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+2316)) = uint8(gF)
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+3196))))
	if gG != 99 {
		goto j
	}
a8:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+3196)), uint32(gj))
	gH = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	gI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aC)+1260)), base.Ui32(int32(2))))
	gJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aC)+1276)), uint32(gJ))
	m.StepsLeft = b - 1
	Fn7353(m, aC)
	a = m.M
	b = m.StepsLeft
j:
	g = d
	goto a
a5:
	aw = cb
	goto a6
a7:
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(gp)+68))
	if ay != ax {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+968))
	if gr&-2 == 2 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(gs)+3668)) = uint8(ch)
	Z = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	gt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Z)+4020)), base.Ui32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+944))
	if ci == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)+940))
	cj = ci << 2
	aA = cj - 4
	ck = 28
	if aA&ck != ck {
		goto a9
	}
	cp = az
ba:
	if uint32(aA) < 28 {
		goto t
	}
	n = cp
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(n)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(gv)+2316)) = uint8(B)
	gw = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*uint8)(unsafe.Add(a, uint32(gw)+2316)) = uint8(B)
	gx = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*uint8)(unsafe.Add(a, uint32(gx)+2316)) = uint8(B)
	gy = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*uint8)(unsafe.Add(a, uint32(gy)+2316)) = uint8(B)
	gz = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*uint8)(unsafe.Add(a, uint32(gz)+2316)) = uint8(B)
	gA = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*uint8)(unsafe.Add(a, uint32(gA)+2316)) = uint8(B)
	gB = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*uint8)(unsafe.Add(a, uint32(gB)+2316)) = uint8(B)
	gC = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*uint8)(unsafe.Add(a, uint32(gC)+2316)) = uint8(B)
	cq = n + 32
	if cq != az+cj {
		n = cq
		goto bb
	}
t:
	gD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+4020)), base.Ui32(int32(1))))
	gE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+3196))))
	if gE == 99 {
		goto a8
	}
	goto j
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	aB = az
	cl = 0 - (int32(uint32(aA)>>2)+1)&7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aB)))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(gu)+2316)) = uint8(cm)
	cn = aB + 4
	co = cl + cm
	if co != 0 {
		aB = cn
		cl = co
		goto bc
	}
	cp = cn
	goto ba
aP:
	aF = aE
	goto aQ
aR:
	cw = 2
	if uint32(ct) < uint32(int32(uint32(aF)>>(uint(cw)%32))) {
		goto bd
	}
	cx = aE
be:
	m.StepsLeft = b - 1
	gM = Fn1135(m, e+5864, cx)
	a = m.M
	b = m.StepsLeft
	if gM == 2 {
		cU = cs
		goto a0
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	cz = 32 - cy
	cA = cy
	cB = cz
	cC = int32(1) << (uint(cz) % 32)
	aG = gN
	goto aS
bd:
	cx = cw << (uint(aD) % 32)
	goto be
aT:
	aa = cD
	goto aU
aV:
	if aG != 0 {
		goto bf
	}
	cH = 0
bg:
	cO = ab
	cP = aH
	cQ = ab + cH<<2
	goto aX
bf:
	cH = cC
	goto bg
aY:
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = gP - cS
	cT = aa | cS
	goto aZ
a1:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	cV = gS + A
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = cV
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if uint32(cV) <= uint32(gT<<3) {
		g = d
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	gU = *(*int32)(unsafe.Add(a, uint32(cW)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+968))
	if gV == 3 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if gW != 99 {
		goto u
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	aN = gY - 1
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if uint32(cX) <= uint32(aN) {
		goto bh
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+aN<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = g0 - -1048576
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	aO = *(*int32)(unsafe.Add(a, uint32(g1)+68))
	g2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aO)+1260)), base.Ui32(int32(1))))
	g3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aO)+1276)), uint32(g3))
	m.StepsLeft = b - 1
	Fn7353(m, aO)
	a = m.M
	b = m.StepsLeft
u:
	g = d
	goto a
bh:
	m.StepsLeft = b - 1
	Fn10874(m, aN, cX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if P&4096 != 0 {
		goto bi
	}
	de = c + 8
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P&1024 != 0 {
		goto bj
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = 1
	di = aT << (uint(dh) % 32)
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if hr&1016 == 144 {
		goto bk
	}
	aV = di
bl:
	m.StepsLeft = b - 1
	hs = Fn3699(m, df, de, c, di, aV)
	a = m.M
	b = m.StepsLeft
	if hs != 0 {
		goto bm
	}
	dj = 0
bn:
	dk = dj
bo:
	g = dk + d
	goto a
O:
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = g6
	goto o
P:
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aQ = g7
	c0 = cZ << 2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(ac-g8) <= 1048575 {
		goto g
	}
	c1 = 4
	c2 = c0 - c1
	if c2 != 0 {
		aQ = aQ + c1
		c0 = c2
		goto bp
	}
	goto Q
bi:
	hb = *(*int32)(unsafe.Add(a, uint32(h)))
	if hb != 0 {
		g = d
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hc-8))), base.Ui32(int32(1))))
	he = *(*int32)(unsafe.Add(a, uint32(h)))
	if he != 0 {
		g = d
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c7&1016 == 144 {
		goto bq
	}
	c8 = 4
br:
	hf = *(*int32)(unsafe.Add(a, uint32(c+c8)))
	c9 = hf << (uint(int32(uint32(c7^-1)>>10)&1) % 32)
	if c9 == 0 {
		g = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hg = 48
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	hi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+48)), base.Ui32(c9)))
	hj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	hk = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if uint32(hj) < uint32(hk) {
		g = d
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	db = D + 60
	hl = *(*int32)(unsafe.Add(a, uint32(da)+968))
	if hl != 0 {
		goto v
	}
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+48)))))
	hm = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if dd == -1 {
		goto bs
	}
	aS = dd
bt:
	if uint32(dc) < uint32(aS) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3485(m, da+832, D, 5, dc, aS)
	a = m.M
	b = m.StepsLeft
v:
	g = d
	goto a
bq:
	c8 = 12
	goto br
bs:
	aS = hm
	goto bt
bj:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(c)))
	if ho&1016 == 144 {
		goto bu
	}
	aU = aT
bv:
	m.StepsLeft = b - 1
	hp = Fn3699(m, df, de, c, aT, aU)
	a = m.M
	b = m.StepsLeft
	if hp != 0 {
		goto bw
	}
	dg = 0
bx:
	dk = dg
	goto bo
bu:
	aU = hn
	goto bv
bw:
	dg = aU
	goto bx
bk:
	aV = hq << (uint(dh) % 32)
	goto bl
bm:
	dj = aV
	goto bn
S:
	af = dl
	goto T
U:
	ds = int32(1) << (uint(dr) % 32)
	goto V
w:
	if uint32(a3) < 2 {
		goto c
	}
	if a3&1 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
bz:
	hC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dE = 1
	dF = hC - dE
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dF
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	hE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hE != 0 {
		goto bA
	}
	ag = 0
bB:
	if base.B2i32(uint32(ag) < 5)|base.B2i32(uint32(int32(uint32(ag)>>2)) < uint32(dF)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	hF = Fn1135(m, o, int32(uint32(ag)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
W:
	hz = *(*int32)(unsafe.Add(a, uint32(dp+dt)))
	if hz == aY {
		a3 = aZ
		a4 = dq
		goto w
	}
	goto X
Z:
	hA = *(*int32)(unsafe.Add(a, uint32(dt+a2<<2)))
	if hA == aY {
		a3 = a1
		a4 = dz
		goto w
	}
	goto aa
by:
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dD
	hB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = hB + dD
	goto bz
bA:
	ag = dE << (uint(32-hD) % 32)
	goto bB
ab:
	dH = 12
	goto ac
aq:
	iz = m.G0
	H = iz - 1056
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8470436
	bp = H + 32
	m.StepsLeft = b - 1
	Fn3720(m, bp, 8452071, H+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	iA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, iA, 8631474, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if a5 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(dI)+32))
	hJ = 48
	hK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+48))))
	hL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+48)), base.Ui32(a5)))
	hM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+48))))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if uint32(hM) < uint32(dJ) {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	hN = *(*int32)(unsafe.Add(a, uint32(dK)+968))
	if hN != 0 {
		goto b
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+48))))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if dM == -1 {
		goto bC
	}
	a6 = dM
bD:
	if uint32(dL) < uint32(a6) {
		goto b
	}
	w = dK + 832
	hO = 5
	hP = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(hP+172)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+968))
	if hR != 0 {
		goto k
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	dN = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2349)) = uint16(dN)
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+2348)) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(w)+2351)) = uint8(dN)
	*(*int64)(unsafe.Add(a, uint32(w)+2340)) = base.I64_extend_i32_u(dL) | base.I64_extend_i32_u(a6)<<32
	if hS == dO {
		goto bE
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+2316)) = uint8(h9)
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+3196))))
	if ia != 99 {
		goto k
	}
bF:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+3196)), uint32(hO))
	ib = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(ib)+68))
	ic = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bc)+1260)), base.Ui32(int32(2))))
	id = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bc)+1276)), uint32(id))
	m.StepsLeft = b - 1
	Fn7353(m, bc)
	a = m.M
	b = m.StepsLeft
k:
	goto b
bC:
	a6 = dJ
	goto bD
bE:
	hT = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = *(*int32)(unsafe.Add(a, uint32(hT)+68))
	if a8 != a7 {
		goto x
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+968))
	if hV&-2 == 2 {
		goto x
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(hW)+3668)) = uint8(dP)
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	hX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ai)+4020)), base.Ui32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)+944))
	if dQ == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+940))
	dR = dQ << 2
	ba = dR - 4
	dS = 28
	if ba&dS != dS {
		goto bG
	}
	dX = a9
bH:
	if uint32(ba) < 28 {
		goto y
	}
	p = dX
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(p)))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(hZ)+2316)) = uint8(G)
	h0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*uint8)(unsafe.Add(a, uint32(h0)+2316)) = uint8(G)
	h1 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*uint8)(unsafe.Add(a, uint32(h1)+2316)) = uint8(G)
	h2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*uint8)(unsafe.Add(a, uint32(h2)+2316)) = uint8(G)
	h3 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*uint8)(unsafe.Add(a, uint32(h3)+2316)) = uint8(G)
	h4 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	*(*uint8)(unsafe.Add(a, uint32(h4)+2316)) = uint8(G)
	h5 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	*(*uint8)(unsafe.Add(a, uint32(h5)+2316)) = uint8(G)
	h6 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	*(*uint8)(unsafe.Add(a, uint32(h6)+2316)) = uint8(G)
	dY = p + 32
	if dY != a9+dR {
		p = dY
		goto bI
	}
y:
	h7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ai)+4020)), base.Ui32(int32(1))))
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+3196))))
	if h8 == 99 {
		goto bF
	}
	goto k
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	bb = a9
	dT = 0 - (int32(uint32(ba)>>2)+1)&7
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bb)))
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(hY)+2316)) = uint8(dU)
	dV = bb + 4
	dW = dT + dU
	if dW != 0 {
		bb = dV
		dT = dW
		goto bJ
	}
	dX = dV
	goto bH
ae:
	bf = be
	goto af
ag:
	d4 = 2
	if uint32(d1) < uint32(int32(uint32(bf)>>(uint(d4)%32))) {
		goto bK
	}
	d5 = be
bL:
	m.StepsLeft = b - 1
	ih = Fn1135(m, j, d5)
	a = m.M
	b = m.StepsLeft
	if ih == 2 {
		es = d0
		goto ap
	}
	ii = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	d7 = 32 - d6
	d8 = d6
	d9 = d7
	ea = int32(1) << (uint(d7) % 32)
	bg = ii
	goto ah
bK:
	d5 = d4 << (uint(bd) % 32)
	goto bL
ai:
	aj = eb
	goto aj
ak:
	if bg != 0 {
		goto bM
	}
	ef = 0
bN:
	em = ak
	en = bh
	eo = ak + ef<<2
	goto am
bM:
	ef = ea
	goto bN
an:
	ik = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ik - eq
	er = aj | eq
	goto ao
ar:
	m.StepsLeft = b - 1
	Fn10874(m, bn, ev)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&64 != 0 {
		goto bP
	}
	bq = iF
bQ:
	iG = 0
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if ey&1|R&16384 == iG {
		goto bR
	}
bS:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(q&-1048576)+8)))
	if iI == 4 {
		g = d
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ey&64 != 0 {
		goto bT
	}
	eA = iK
bU:
	if uint32(bq-eA) <= uint32(iJ) {
		g = d
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = iL
bV:
	iM = *(*int32)(unsafe.Add(a, uint32(h)))
	if iM != 0 {
		goto bW
	}
	eB = h + 32
bX:
	iO = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.StepsLeft = b - 1
	eC = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto bY
	}
	an = eC
bZ:
	if r != 0 {
		goto b0
	}
b1:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	eF = 1040
	iX = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(eF))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	iY = iW&-38912 | eF
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(iY))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	iZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if iZ == iX {
		goto b2
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = an
	eW = z + 8
	eX = 0
	jv = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	jw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	bz = 32 - eZ
	bA = int32(1) << (uint(bz) % 32)
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if e0 != 0 {
		goto b3
	}
	bB = eX
b4:
	if uint32(int32(uint32(bB*3)>>2)) <= uint32(eY+jw) {
		goto b5
	}
	e5 = eZ
	e6 = bz
	e7 = bA
	bC = e0
b6:
	e8 = -2
	e9 = jv * -480352335
	if uint32(e9) <= 1 {
		goto b7
	}
	ap = e9 & e8
b8:
	fa = int32(uint32(ap) >> (uint(e5) % 32))
	fb = 2
	aq = bC + fa<<(uint(fb)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bD) < uint32(fb) {
		goto b9
	}
	fd = -1
	bE = 1
	fe = aq
	ff = fa
	fg = bD
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg | bF
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	bG = (bE + ff) & int32(int64(fd<<(uint(e6)%32))^int64(fd))
	bH = fh + bG<<2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(bF) < uint32(bI) {
		bE = bE + bF
		fe = bH
		ff = bG
		fg = bI
		goto ca
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	fi = 2
	fj = bH
	fk = bI
	fl = fh + int32(1)<<(uint(32-jz)%32)<<(uint(fi)%32) + bG<<(uint(fi)%32)
cb:
	fm = 1
	if fk == fm {
		goto cc
	}
	fo = ap
cd:
	*(*int32)(unsafe.Add(a, uint32(fj))) = fo
	jB = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = jC + 1
	fp = fm
ce:
	if fp != 0 {
		goto cf
	}
	jP = m.G0
	J = jP - 1056
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8528377
	bL = J + 32
	m.StepsLeft = b - 1
	Fn3720(m, bL, 8452071, J+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	jQ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, jQ, 8631474, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bL
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto bO
av:
	iB = 0
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC&-8))))
	if iD&32 == iB {
		goto p
	}
	ex = 8
	goto aw
bP:
	bq = c + 8
	goto bQ
bR:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(ez) <= uint32(int32(uint32(iH)>>4)) {
		r = ez
		goto bV
	}
	goto bS
bT:
	eA = q + 8
	goto bU
bW:
	iN = *(*int32)(unsafe.Add(a, uint32(c-8)))
	eB = iN & -4
	goto bX
bY:
	al = 0
	iP = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iP+172)))
	eE = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eE)+68))
	if eD != iQ {
		br = al
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(eD)+112))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+968))
	if iS != 0 {
		br = al
		goto l
	}
	m.StepsLeft = b - 1
	Fn3511(m, eE+832)
	a = m.M
	b = m.StepsLeft
	switch al {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if am == 0 {
		goto as
	}
	an = am
	goto bZ
l:
	am = br
	goto m
cg:
	m.StepsLeft = b - 1
	iV = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	br = iV
	goto l
ci:
	m.StepsLeft = b - 1
	iU = Fn1064(m, al, r)
	a = m.M
	b = m.StepsLeft
	am = iU
	goto m
ch:
	m.StepsLeft = b - 1
	iT = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	am = iT
	goto m
b0:
	base.MemoryCopy(m, an, bq, r)
	goto b1
b2:
	x = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i0 = 48
	i1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+48))))
	i2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+48)), base.Ui32(r)))
	i3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+48))))
	eG = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if uint32(i3) < uint32(eG) {
		g = d
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(x)))
	i4 = *(*int32)(unsafe.Add(a, uint32(eH)+968))
	if i4 != 0 {
		g = d
		goto a
	}
	eI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+48))))
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if eJ == -1 {
		goto cj
	}
	bs = eJ
ck:
	if uint32(eI) < uint32(bs) {
		g = d
		goto a
	}
	y = eH + 832
	i5 = 5
	i6 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(i6+172)))
	i7 = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+968))
	if i8 != 0 {
		goto n
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	eK = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+2349)) = uint16(eK)
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+2348)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(y)+2351)) = uint8(eK)
	*(*int64)(unsafe.Add(a, uint32(y)+2340)) = base.I64_extend_i32_u(eI) | base.I64_extend_i32_u(bs)<<32
	if i9 == eL {
		goto cl
	}
	jq = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+2316)) = uint8(jq)
	jr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+3196))))
	if jr != 99 {
		goto n
	}
cm:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+3196)), uint32(i5))
	js = *(*int32)(unsafe.Add(a, uint32(y)))
	by = *(*int32)(unsafe.Add(a, uint32(js)+68))
	jt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(by)+1260)), base.Ui32(int32(2))))
	ju = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(by)+1276)), uint32(ju))
	m.StepsLeft = b - 1
	Fn7353(m, by)
	a = m.M
	b = m.StepsLeft
n:
	g = d
	goto a
cj:
	bs = eG
	goto ck
cl:
	ja = *(*int32)(unsafe.Add(a, uint32(y)))
	bu = *(*int32)(unsafe.Add(a, uint32(ja)+68))
	if bu != bt {
		goto z
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+968))
	if jc&-2 == 2 {
		goto z
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(jd)+3668)) = uint8(eM)
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	je = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ao)+4020)), base.Ui32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ao)+944))
	if eN == 0 {
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+940))
	eO = eN << 2
	bw = eO - 4
	eP = 28
	if bw&eP != eP {
		goto cn
	}
	eU = bv
co:
	if uint32(bw) < 28 {
		goto A
	}
	s = eU
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(s)))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(jg)+2316)) = uint8(I)
	jh = *(*int32)(unsafe.Add(a, uint32(s+4)))
	*(*uint8)(unsafe.Add(a, uint32(jh)+2316)) = uint8(I)
	ji = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*uint8)(unsafe.Add(a, uint32(ji)+2316)) = uint8(I)
	jj = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*uint8)(unsafe.Add(a, uint32(jj)+2316)) = uint8(I)
	jk = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*uint8)(unsafe.Add(a, uint32(jk)+2316)) = uint8(I)
	jl = *(*int32)(unsafe.Add(a, uint32(s+20)))
	*(*uint8)(unsafe.Add(a, uint32(jl)+2316)) = uint8(I)
	jm = *(*int32)(unsafe.Add(a, uint32(s+24)))
	*(*uint8)(unsafe.Add(a, uint32(jm)+2316)) = uint8(I)
	jn = *(*int32)(unsafe.Add(a, uint32(s+28)))
	*(*uint8)(unsafe.Add(a, uint32(jn)+2316)) = uint8(I)
	eV = s + 32
	if eV != bv+eO {
		s = eV
		goto cp
	}
A:
	jo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ao)+4020)), base.Ui32(int32(1))))
	jp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+3196))))
	if jp == 99 {
		goto cm
	}
	goto n
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	bx = bv
	eQ = 0 - (int32(uint32(bw)>>2)+1)&7
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bx)))
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(jf)+2316)) = uint8(eR)
	eS = bx + 4
	eT = eQ + eR
	if eT != 0 {
		bx = eS
		eQ = eT
		goto cq
	}
	eU = eS
	goto co
b3:
	bB = bA
	goto b4
b5:
	e1 = 2
	if uint32(eY) < uint32(int32(uint32(bB)>>(uint(e1)%32))) {
		goto cr
	}
	e2 = bA
cs:
	m.StepsLeft = b - 1
	jx = Fn1135(m, f+5864, e2)
	a = m.M
	b = m.StepsLeft
	if jx == 2 {
		fp = eX
		goto ce
	}
	jy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	e4 = 32 - e3
	e5 = e3
	e6 = e4
	e7 = int32(1) << (uint(e4) % 32)
	bC = jy
	goto b6
cr:
	e2 = e1 << (uint(bz) % 32)
	goto cs
b7:
	ap = e8
	goto b8
b9:
	if bC != 0 {
		goto ct
	}
	fc = 0
cu:
	fj = aq
	fk = bD
	fl = aq + fc<<2
	goto cb
ct:
	fc = e7
	goto cu
cc:
	jA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = jA - fn
	fo = ap | fn
	goto cd
cf:
	jD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	fq = jD + r
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = fq
	jE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if uint32(fq) <= uint32(jE<<3) {
		g = d
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	jF = *(*int32)(unsafe.Add(a, uint32(fr)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+968))
	if jG == 3 {
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if jH != 99 {
		goto B
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	bJ = jJ - 1
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if uint32(fs) <= uint32(bJ) {
		goto cv
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	jL = *(*int32)(unsafe.Add(a, uint32(jK+bJ<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = jL - -1048576
	jM = *(*int32)(unsafe.Add(a, uint32(fr)))
	bK = *(*int32)(unsafe.Add(a, uint32(jM)+68))
	jN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bK)+1260)), base.Ui32(int32(1))))
	jO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bK)+1276)), uint32(jO))
	m.StepsLeft = b - 1
	Fn7353(m, bK)
	a = m.M
	b = m.StepsLeft
B:
	g = d
	goto a
cv:
	m.StepsLeft = b - 1
	Fn10874(m, bJ, fs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bJ, c, bK, bL, bM, S, aF, aG, y, z, aH, s, A, t, h int32
	var B, aI, bN, bO, aJ, C, aK, bP, bQ, bR, aL, aM, D, aN, bS, bT int32
	var aO, T, aP, bU, u, bV, aQ, E, aR, U, bW, F, G, aS, V, bX int32
	var aT, aU, W, e, n, bY, aV, bZ, i, X, aW, b0, aX, b1, b2, Y int32
	var b3, aY, Z, b4, aZ, a0, a1, a2, l, H, aa, b5, ab, a3, ac, a4 int32
	var b6, a5, b7, b8, a6, a7, b9, ca, ad, a8, cb, a9, I, v, ba, bb int32
	var cc, w, j, J, cd, ce, cf, ae, cg, ch, ci, cj, ck, af, cl, ag int32
	var cm, bc, ah, g, bd, be, ai, K, bf, o, aj, p, ak, bg, L, cn int32
	var co, cp, bh, bi, N, cq, cr, cs, bj, al, bk, x, ct, bl, O, bm int32
	var am, cu, P, Q, bn, an, cv, cw, bo, bp, q, cx, bq, f, br, cy int32
	var k, ao, cz, ap, bs, cA, aq, ar, cB, bt, bu, as, cC, bv, cD, cE int32
	var cF, bw, cG, cH, at, bx, cI, by, au, bz, bA, bB, cJ, cK, av, cL int32
	var bC, aw, cM, bD, bE, bF, R, d, bG, ax, cN, cO, bH, ay, cP, cQ int32
	var cR, cS, cT, az, cU, aA, cV, cW, cX, cY, aB, cZ, c0, c1, c2, c3 int32
	var aC, c4, aD, c5, bI, c6, c7 int32
	var aE int64
	_, _, _, _ = bW, cu, c6, c7
	r = 0
	bJ = m.G0
	c = bJ - 176
	m.G0 = c
	if l1 == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	S = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = 2
	y = base.I32_div_s(aF, aG)
	if aF < aG {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aH = 1
	s = z - aH
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(S)+8))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if z <= aH {
		goto s
	}
	if z != 2 {
		goto t
	}
	D = A
	aN = y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if h <= bS {
		j = r
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if h < bT {
		j = r
		goto b
	}
	aO = aN - 1
	if aO != 0 {
		D = D + 8
		aN = aO
		goto u
	}
h:
	W = 1
	e = *(*int32)(unsafe.Add(a, uint32(S)+44))
	if e == 0 {
		j = W
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n == 0 {
		j = W
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bY == 0 {
		j = W
		goto b
	}
	aV = 0
	bZ = m.G0
	i = bZ - 16
	m.G0 = i
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if X <= aV {
		w = 1
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aW != 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aX <= 0 {
		w = 1
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Y = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+Y<<2)))
	aY = aX
	Z = b1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b4 == b3 {
		goto j
	}
	aZ = aY - 1
	if aZ != 0 {
		aY = aZ
		Z = Z + 4
		goto x
	}
	a0 = 1
	a1 = Y + a0
	if a1 != X {
		Y = a1
		goto w
	}
	w = a0
i:
	m.G0 = i + 16
	j = w
b:
	J = j
k:
	if J != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ah = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	g = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = 2
	ai = base.I32_div_s(bd, be)
	if bd < be {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bf = 1
	o = K - bf
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if K <= bf {
		goto z
	}
	if K != 2 {
		goto A
	}
	bi = ai
	N = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	if cq < ak {
		d = g
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(p+o<<2)))
	if cs < cr {
		d = g
		goto a
	}
	bj = bi - 1
	if bj != 0 {
		bi = bj
		N = N + 8
		goto B
	}
l:
	bp = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q == 0 {
		d = bp
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cx == 0 {
		d = bp
		goto a
	}
	bq = 0
	f = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	if f == bq {
		bG = bq
		goto C
	}
	br = 0
	cy = m.G0
	k = cy - 16
	m.G0 = k
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ao <= br {
		R = 1
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cz != 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bB <= 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	av = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK+av<<2)))
	bC = bB
	aw = cJ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cL != cM {
		goto G
	}
	bE = 1
	bF = av + bE
	if bF != ao {
		av = bF
		goto E
	}
	R = bE
m:
	m.G0 = k + 16
	d = R
a:
	bG = d
C:
	if bG != 0 {
		goto g
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aE
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c - -64
	m.StepsLeft = b - 1
	cN = Fn8670(m, c+12, l0, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cO = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bH = Fn8695(m, cN, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cP|cQ != 0 {
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cR&1 != 0 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	m.StepsLeft = b - 1
	Fn8696(m, l0, cS, cT, 2)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if az == 0 {
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if cU == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+44))
	if aA == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if cV == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn8935(m, az, aA)
	a = m.M
	b = m.StepsLeft
d:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cW|cX != 0 {
		goto o
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cY&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn8711(m, l0)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	aB = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cZ|c0 != 0 {
		goto e
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if c1&1 != 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	m.StepsLeft = b - 1
	Fn8696(m, l0, c2, c3, 2)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aC == 0 {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if c4 == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	if aD == 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if c5 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8935(m, aC, aD)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 1114112
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 4785074604146688
	bI = 2
	m.StepsLeft = b - 1
	Fn8696(m, l0, c+164, bI, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c6 = Fn8688(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c7 = Fn8674(m, bH)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = c + 176
	m.StepsLeft = b
	return
r:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bK|bL != 0 {
		goto g
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bM&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8711(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
s:
	if s&1 != 0 {
		goto H
	}
	C = A
	aK = y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if h <= bQ {
		goto J
	}
	aL = h
K:
	if aL < bP {
		J = 0
		goto k
	}
	aM = aK - 1
	if aM != 0 {
		C = C + 8
		aK = aM
		goto I
	}
	goto h
H:
	B = A
	aI = y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if h <= bN {
		j = r
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if h < bO {
		j = r
		goto b
	}
	aJ = aI - 1
	if aJ != 0 {
		B = B + 8
		aI = aJ
		goto L
	}
	goto h
J:
	bR = *(*int32)(unsafe.Add(a, uint32(t+s<<2)))
	aL = bR
	goto K
t:
	T = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = A + T<<3
	bU = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	u = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h <= u {
		goto N
	}
	aT = h
O:
	if bU <= aT {
		goto P
	}
	J = 0
	goto k
N:
	bV = *(*int32)(unsafe.Add(a, uint32(t+z<<2-8)))
	if u < bV {
		goto Q
	}
	V = s
R:
	if V&1 != 0 {
		J = 0
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t+V<<2)))
	aT = bX
	goto O
Q:
	aQ = s
	E = int32(uint32(s) >> 1)
	aR = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(t+E<<2)))
	bW = base.B2i32(u < U)
	if u < U {
		goto T
	}
	F = E
U:
	if u < U {
		goto V
	}
	G = aQ
W:
	aS = int32(uint32(F+G) >> 1)
	if F != aS {
		aQ = G
		E = aS
		aR = F
		goto S
	}
	V = G
	goto R
T:
	F = aR
	goto U
V:
	G = E
	goto W
P:
	aU = T + 1
	if aU == y {
		goto h
	}
	T = aU
	goto M
j:
	w = 0
	goto i
X:
	a2 = aW
	l = b0
	H = X
	aa = aV
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b5+aa<<2)))
	if a2 != 0 {
		goto Z
	}
	if l <= 0 {
		I = l
		v = H
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = ca
	a8 = l
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb == ab {
		goto j
	}
	a9 = a8 - 1
	if a9 != 0 {
		ad = ad + 4
		a8 = a9
		goto aa
	}
	I = l
	v = H
n:
	ba = 1
	bb = aa + ba
	if v <= bb {
		w = ba
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = cc
	l = I
	H = v
	aa = bb
	goto Y
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	goto X
Z:
	if l <= 0 {
		I = l
		v = H
		goto n
	}
	a3 = 0
	ac = a3
	a4 = a3
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b6+ac)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a5
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i+4, i)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto j
	}
	a6 = a4 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a6 < a7 {
		ac = ac + 4
		a4 = a6
		goto ab
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = a7
	v = b9
	goto n
y:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cd|ce != 0 {
		goto p
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cf&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn8711(m, l0)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	ae = Fn4311(m)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cg|ch != 0 {
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ci&1 != 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.StepsLeft = b - 1
	Fn8696(m, l0, cj, ck, 2)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cl == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	if ag == 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cm == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn8935(m, af, ag)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1114112
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4785074604146688
	bc = 2
	m.StepsLeft = b - 1
	Fn8696(m, l0, c+12, bc, bc)
	a = m.M
	b = m.StepsLeft
	goto g
z:
	if o&1 == 0 {
		d = g
		goto a
	}
	bg = ai
	L = aj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if cn < ak {
		d = g
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(L+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(p+o<<2)))
	if cp < co {
		d = g
		goto a
	}
	bh = bg - 1
	if bh != 0 {
		bg = bh
		L = L + 8
		goto ac
	}
	goto l
A:
	al = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = aj + al<<3
	x = *(*int32)(unsafe.Add(a, uint32(bk)))
	if x < ak {
		d = g
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p+K<<2-8)))
	if x < ct {
		goto ae
	}
	an = o
af:
	if an&1 == 0 {
		d = g
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(p+an<<2)))
	if cw < cv {
		d = g
		goto a
	}
	bo = al + 1
	if bo != ai {
		al = bo
		goto ad
	}
	goto l
ae:
	bl = o
	O = int32(uint32(o) >> 1)
	bm = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(p+O<<2)))
	cu = base.B2i32(x < am)
	if x < am {
		goto ah
	}
	P = O
ai:
	if x < am {
		goto aj
	}
	Q = bl
ak:
	bn = int32(uint32(P+Q) >> 1)
	if P != bn {
		bl = Q
		O = bn
		bm = P
		goto ag
	}
	an = Q
	goto af
ah:
	P = bm
	goto ai
aj:
	Q = O
	goto ak
c:
	R = 0
	goto m
D:
	ap = br
	bs = ao
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(cA+ap<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cB != 0 {
		goto am
	}
	if ar <= 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = cH
	bx = ar
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(at)))
	if cI == aq {
		au = bs
		goto q
	}
	by = bx - 1
	if by != 0 {
		at = at + 4
		bx = by
		goto an
	}
	goto c
ao:
	R = bz
	goto m
q:
	bz = 1
	bA = ap + bz
	if bA < au {
		ap = bA
		bs = au
		goto al
	}
	goto ao
am:
	if ar <= 0 {
		goto c
	}
	bt = 0
	bu = bt
	as = bt
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(cC+as)))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bv
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, k+4, k)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		goto aq
	}
	bw = bu + 1
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bw < cG {
		bu = bw
		as = as + 4
		goto ap
	}
	goto c
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = cF
	goto q
G:
	bD = bC - 1
	if bD != 0 {
		bC = bD
		aw = aw + 4
		goto F
	}
	goto c
	goto c
}
func Fn5219(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aS, S, T, i, U, e, y, V, o, p, W, X, Y, Z, d, z int32
	var aT, aa, j, ab, aU, ac, ad, g, aV, ae, aW, b, aX, af, aY, A int32
	var ag, B, aZ, a0, a1, C, a2, a3, q, a4, a5, ah, a6, a7, a8, r int32
	var a9, ai, D, ba, bb, E, aj, F, bc, bd, be, G, bf, bg, s, bh int32
	var bi, ak, bj, t, bk, al, bl, bm, bn, am, k, H, bo, bp, an, I int32
	var ao, ap, aq, ar, bq, as, at, J, au, br, av, bs, K, bt, aw, bu int32
	var L, bv, bw, f, bx, by, ax, ay, az, bz, bA, bB, bC, bD, bE, bF int32
	var bG, aA, aB, aC, bH, bI, bJ, aD, l, aE, bK, aF, n, aG, bL, u int32
	var bM, bN, bO, aH, bP, bQ, bR, aI, bS, N, O, bT, P, bU, bV, bW int32
	var bX, bY, bZ, aJ, b0, Q, R, v, b1, b2, h, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, w, x, aK, aL, aM, cb, cc, cd, ce, aN int32
	var cf, cg, ch, ci, aO, aP, aQ, aR, cj, ck, cl, cm, cn int64
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+272))
	S = 3
	T = aS << (uint(S) % 32)
	i = base.I32_wrap_i64(l0)
	U = i << (uint(S) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	y = e + T + U - 8
	V = base.B2i32(T != 0-U) & base.B2i32(uint32(e) < uint32(y))
	if V != 0 {
		goto n
	}
o:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = Z
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(e-8))) = 4294967296
	aa = 12
	j = e - aa
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 48
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	ab = e - 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	aU = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(aU)+36)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = ab
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ae = aV + 72
	aW = m.G0
	b = aW - 448
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX + Z
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+92))
	if aY == 0 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	r = a8
f:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if a9&32 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ai&3 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	if D == 0 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D)+68)))
	if ba != 1 {
		goto c
	}
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+68)) = uint8(bb)
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+60))
	aj = E & 3
	if 2 <= uint32(aj) {
		goto q
	}
	G = E & -4
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bf&1 != 0 {
		goto r
	}
	s = G
s:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if bh&1 != 0 {
		goto t
	}
	ak = s
u:
	bj = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	t = bj
g:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 432
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = d + al
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = t
	bm = *(*int32)(unsafe.Add(a, uint32(t+52)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	am = bl + bn + 33
	k = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	H = 2
	bo = *(*int32)(unsafe.Add(a, uint32(k<<(uint(H)%32))+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	m.StepsLeft = c - 1
	Fn4321(m, d, l2, 8590592, b+al)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b + 416
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 25412120
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bp
	an = k + 125
	I = an & 255
	ao = base.B2i32(uint32(I) < 3)
	ap = i + ao
	aq = ap + H
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e
	if k == 121 {
		goto v
	}
	ar = 0
w:
	bq = ar | ao
	*(*uint8)(unsafe.Add(a, uint32(b)+408)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i
	as = 3
	at = e + aq<<(uint(as)%32)
	J = at - ap<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = J
	au = d + 52
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = au
	ch = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	br = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = br
	if uint32(I) <= 2 {
		goto x
	}
	aO = -532575944704
y:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 368
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 384
	m.StepsLeft = c - 1
	Fn4323(m, d, g, l2)
	a = m.M
	c = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	K = bs & 3
	if K == 2 {
		goto h
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bt&1 != 0 {
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+68))
	L = b + 24
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = L | 4
	bv = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25412100
	aP = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aP
	bw = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bw)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 4294902784
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f
	by = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	ax = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = J - 8
	az = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = az
	*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(base.B2i32(K|aw == f))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(e+16)<<32
	m.StepsLeft = c - 1
	bz = Fn4880(m, L)
	a = m.M
	c = m.StepsLeft
	if bz == f {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+446)) = uint16(bD)
	m.StepsLeft = c - 1
	bE = Fn4344(m, d, L, bC, bB, bA, l2, 1, b+446)
	a = m.M
	c = m.StepsLeft
	if bE != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535099, 0)
	a = m.M
	c = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25412100
	aA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if az != aA {
		goto A
	}
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay != aB {
		goto C
	}
D:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ax != aC {
		goto E
	}
F:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
h:
	if uint32(an&255) <= 2 {
		goto G
	}
	if k&253 == 124 {
		goto H
	}
	if 1 < uint32((k-119)&255) {
		goto d
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+396)))
	if cj<<32 == -498216206336 {
		goto d
	}
	Q = 0
	m.StepsLeft = c - 1
	R = Fn6416(m, d, -1, J-8, 25355324)
	a = m.M
	c = m.StepsLeft
	if R == Q {
		h = Q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	m.StepsLeft = c - 1
	Fn11038(m, d, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	h = Q
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	m.G0 = b + 448
	if h == 0 {
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(ce)+60)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cn = *(*int64)(unsafe.Add(a, uint32(aN)+72))
	*(*int64)(unsafe.Add(a, uint32(aN)+72)) = -523986010112
	m.StepsLeft = c
	return cn
n:
	o = e
	p = y
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cf = *(*int64)(unsafe.Add(a, uint32(o)))
	cg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cg
	*(*int64)(unsafe.Add(a, uint32(p))) = cf
	W = 8
	X = o + W
	Y = p - W
	if uint32(X) < uint32(Y) {
		o = X
		p = Y
		goto J
	}
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ag = A & 3
	if 2 <= uint32(ag) {
		goto K
	}
	C = A & -4
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if a2&1 != 0 {
		goto L
	}
	q = C
M:
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if a4&1 != 0 {
		goto N
	}
	ah = q
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	r = a6
	goto f
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ag == 3 {
		goto P
	}
	B = A & -4
	aZ = 0
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if a0&1 == aZ {
		r = B
		goto f
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	r = a1 & -8
	goto f
L:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	q = a3 & -8
	goto M
N:
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	ah = a5 & -8
	goto O
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if aj == 3 {
		goto Q
	}
	F = E & -4
	bc = 0
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bd&1 == bc {
		t = F
		goto g
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	t = be & -8
	goto g
r:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	s = bg & -8
	goto s
t:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	ak = bi & -8
	goto u
v:
	ar = H
	goto w
x:
	if uint32(I) < 3 {
		goto R
	}
	av = 0
S:
	ci = *(*int64)(unsafe.Add(a, uint32(at+av)))
	aO = ci
	goto y
R:
	av = -8
	goto S
i:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bG = bF + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(bG)
	goto z
A:
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	goto B
C:
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
	goto D
E:
	m.StepsLeft = c - 1
	Fn1062(m, aC)
	a = m.M
	c = m.StepsLeft
	goto F
j:
	h = 1
	goto a
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ck = *(*int64)(unsafe.Add(a, uint32(b2-16)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = ck
	goto j
G:
	bJ = m.G0
	aD = 16
	l = bJ - aD
	m.G0 = l
	aE = b + 400
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bK - aD
	aQ = *(*int64)(unsafe.Add(a, uint32(aF)))
	if aQ&-4294967296 != -498216206336 {
		goto b
	}
	n = base.I32_wrap_i64(aQ)
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	if base.B2i32(u != 25515568)&base.B2i32(u != 25515592) == 0 {
		goto T
	}
	if u == 25455664 {
		goto U
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if bO&48 == 0 {
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aI == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	if bS != 0 {
		goto e
	}
b:
	N = 0
	m.StepsLeft = c - 1
	O = Fn6416(m, d, 1, aF, 25355324)
	a = m.M
	c = m.StepsLeft
	if O == N {
		P = N
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	m.StepsLeft = c - 1
	Fn11038(m, d, 14, l, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	P = N
l:
	m.G0 = l + 16
	if P != 0 {
		goto k
	}
	h = 0
	goto a
e:
	m.StepsLeft = c - 1
	bT = Fn5158(m, d, aE, 0)
	a = m.M
	c = m.StepsLeft
	P = bT
	goto l
T:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	if bM&1 != 0 {
		goto e
	}
	goto b
U:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if bN&1 != 0 {
		goto e
	}
	goto b
V:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+136))
	m.StepsLeft = c - 1
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, aH, n)
	a = m.M
	c = m.StepsLeft
	if bR == 0 {
		goto b
	}
	goto e
d:
	v = 0
	m.StepsLeft = c - 1
	b1 = Fn5155(m, d, b+400, v, v)
	a = m.M
	c = m.StepsLeft
	if b1 == v {
		h = v
		goto a
	}
	goto k
H:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aR&-4294967296 != -498216206336 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+864))
	if bX != base.I32_wrap_i64(aR) {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if bZ != 0 {
		goto W
	}
	aJ = 8637704
X:
	m.StepsLeft = c - 1
	b0 = Fn1410(m, d, aJ, ae)
	a = m.M
	c = m.StepsLeft
	if b0 != 0 {
		goto j
	}
	h = 0
	goto a
W:
	aJ = bY
	goto X
I:
	if V != 0 {
		goto Y
	}
m:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(cc)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
Y:
	w = e
	x = y
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = *(*int64)(unsafe.Add(a, uint32(w)))
	cm = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cm
	*(*int64)(unsafe.Add(a, uint32(x))) = cl
	aK = 8
	aL = w + aK
	aM = x - aK
	if uint32(aL) < uint32(aM) {
		w = aL
		x = aM
		goto Z
	}
	goto m
	goto m
}
func Fn5231(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, d, T, a2, x, U, n, V, a3, W, a4, h, a5, j, a6, b int32
	var a7, X, a8, y, Y, z, a9, ba, bb, A, bc, bd, o, be, bf, Z int32
	var bg, bh, bi, p, bj, aa, B, bk, bl, C, ab, D, bm, bn, bo, E int32
	var bp, bq, q, br, bs, ac, bt, r, s, bu, bv, ad, bw, ae, F, G int32
	var bx, by, H, af, bz, ag, I, ah, bA, bB, ai, aj, bC, bD, t, bE int32
	var bF, J, bG, bH, ak, bI, al, bJ, bK, bL, bM, bN, bO, K, am, bP int32
	var an, ao, bQ, ap, bR, bS, bT, aq, bU, g, ar, bV, bW, as, at, bX int32
	var bY, bZ, b0, au, k, b1, f, av, L, b2, b3, aw, b4, ax, N, ay int32
	var b5, az, u, b6, aA, b7, aB, b8, b9, aC, ca, cb, aD, cc, cd, O int32
	var aE, P, ce, cf, cg, Q, ch, ci, v, cj, ck, aF, cl, w, cm, cn int32
	var aG, co, aH, cp, aI, cq, cr, aJ, e, cs, l, aK, aL, ct, cu, aM int32
	var aN, aO, cv, aP, cw, cx, cy, aQ, cz, cA, cB, aR, cC, cD, R, cE int32
	var cF, cG, aS, cH, aT, cI, cJ, cK, aU, cL, cM, aV, cN, cO, cP, aW int32
	var aX, aY, cQ, cR, cS, cT, i, cU, cV, cW, cX, aZ int32
	var cY, a0, a1, cZ, c0 int64
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = S
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(x-8))) = 4294967296
	U = 12
	n = x - U
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 48
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	V = x - 16
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(a3)+36)) = n
	W = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+60))
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = V
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	j = a5 + 72
	a6 = m.G0
	b = a6 - 368
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a7 + S
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if a8 == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	p = bi
f:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bj&32 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aa&3 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if B == 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B)+68)))
	if bk != 1 {
		goto c
	}
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+68)) = uint8(bl)
c:
	C = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ab = C & 3
	if 2 <= uint32(ab) {
		goto n
	}
	E = C & -4
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bp&1 != 0 {
		goto o
	}
	q = E
p:
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if br&1 != 0 {
		goto q
	}
	ac = q
r:
	bt = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	r = bt
h:
	s = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	bv = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if ad != 0 {
		goto s
	}
	ae = 0
t:
	F = ae + bv
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bx = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	m.StepsLeft = c - 1
	Fn4321(m, d, l2, 8590499, b+16)
	a = m.M
	c = m.StepsLeft
	if G != 116 {
		goto u
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	switch bO {
	case 0:
		g = 4
		goto a
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		K = 2
		goto i
	case 7:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604121
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(cX)+60)) = a4
	if i != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)+60))
	Y = y & 3
	if 2 <= uint32(Y) {
		goto D
	}
	A = y & -4
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bc&1 != 0 {
		goto E
	}
	o = A
F:
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if be&1 != 0 {
		goto G
	}
	Z = o
H:
	bg = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	p = bg
	goto f
D:
	if Y == 3 {
		goto g
	}
	z = y & -4
	a9 = 0
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if ba&1 == a9 {
		p = z
		goto f
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	p = bb & -8
	goto f
E:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	o = bd & -8
	goto F
G:
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	Z = bf & -8
	goto H
n:
	if ab == 3 {
		goto g
	}
	D = C & -4
	bm = 0
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bn&1 == bm {
		r = D
		goto h
	}
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	r = bo & -8
	goto h
o:
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	q = bq & -8
	goto p
q:
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	ac = bs & -8
	goto r
s:
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = bw + 33
	goto t
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	m.G0 = b + 368
	goto B
d:
	m.StepsLeft = c - 1
	Fn4323(m, d, h, l2)
	a = m.M
	c = m.StepsLeft
	aD = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if cc&3 == 2 {
		i = aD
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if cd&1 != 0 {
		i = aD
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aE = O & 3
	if 2 <= uint32(aE) {
		goto I
	}
	Q = O & -4
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if ch&1 != 0 {
		goto J
	}
	v = Q
K:
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if cj&1 != 0 {
		goto L
	}
	aF = v
M:
	cl = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	w = cl
k:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = s
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = w
	cn = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if aG != 0 {
		goto N
	}
	aH = 0
O:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aJ = 32
	e = b + aJ
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = e | 4
	cs = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25412100
	a0 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(aJ)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	aK = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l
	cu = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aH + cn
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -64512
	aM = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aM
	aN = cq & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+339)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(base.B2i32(aN|aI == l))
	aO = b + 48
	cv = *(*int32)(unsafe.Add(a, uint32(e)+312))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aP == cw {
		goto P
	}
	aQ = aP
Q:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cA = 137
	*(*uint8)(unsafe.Add(a, uint32(aQ+cz))) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = cB + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	R = aR
R:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cE == R {
		goto S
	}
	aS = R
T:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+cH))) = uint8(aT)
	cI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cI + aT
U:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cK + aU
	cZ = *(*int64)(unsafe.Add(a, uint32(cv)))
	m.StepsLeft = c - 1
	Fn4707(m, e, cZ, 14)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = 8414426
	cL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(aV)
	m.StepsLeft = c - 1
	cN = Fn4344(m, d, e, cM, cL, cp, l2, aU, b+366)
	a = m.M
	c = m.StepsLeft
	if cN == aV {
		goto V
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	cP = cO + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(cP)
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25412100
	aW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if aM != aW {
		goto X
	}
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aL != aX {
		goto Z
	}
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK != aY {
		goto ab
	}
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	i = 1
	goto b
ad:
	b1 = m.G0
	f = b1 - 16
	m.G0 = f
	av = *(*int32)(unsafe.Add(a, uint32(b+28)))
	L = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if L == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(b4) <= uint32(aw) {
		goto l
	}
	ax = L + 8
	if ax != 0 {
		goto ae
	}
	N = 4
af:
	if N != 0 {
		goto ag
	}
	ay = 4
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(aw<<2+ay)))
	az = b5 & -8
	if az != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585153
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if G != 198 {
		goto ad
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = *(*int32)(unsafe.Add(a, uint32(by)+48))
	if H == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+1))
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bz) <= uint32(af) {
		goto j
	}
	ag = H + 8
	if ag != 0 {
		goto ak
	}
	I = 4
al:
	if I != 0 {
		goto am
	}
	ah = 4
an:
	bA = *(*int32)(unsafe.Add(a, uint32(af<<2+ah)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	ai = bA & -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+56)))
	t = *(*int32)(unsafe.Add(a, uint32(bD)+844))
	m.StepsLeft = c - 1
	Fn6985(m, b+352, t, d, ai)
	a = m.M
	c = m.StepsLeft
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	if bE != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	bL = Fn6640(m, d, aj+72, b+40, j)
	a = m.M
	c = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bL != 0 {
		goto d
	}
	i = 0
	goto b
ak:
	I = ag
	goto al
am:
	ah = I
	goto an
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	J = int32(uint32(bF) >> 8)
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ak = int32(uint32(bH)>>6) & 31
	if uint32(J) < uint32(ak) {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = bI + (J-ak)<<3
aq:
	cY = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cY
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	goto d
ap:
	al = t + J<<3 + 16
	goto aq
e:
	if k == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(k) | -498216206336
	goto d
a:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	as = *(*int32)(unsafe.Add(a, uint32(bW+g<<3)))
	if as != 0 {
		goto as
	}
	at = ar + 72
	m.StepsLeft = c - 1
	bX = Fn6632(m, d, at, g, 1)
	a = m.M
	c = m.StepsLeft
	if bX == 0 {
		goto at
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+56)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+g<<3)))
	au = b0
au:
	k = au
	goto e
v:
	g = 43
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(am)+72))
	an = *(*int32)(unsafe.Add(a, uint32(bP+56)))
	ao = K << 3
	bQ = *(*int32)(unsafe.Add(a, uint32(an+ao)))
	if bQ != 0 {
		goto av
	}
	ap = am + 72
	m.StepsLeft = c - 1
	bR = Fn6632(m, d, ap, K, 1)
	a = m.M
	c = m.StepsLeft
	if bR == 0 {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ap)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+56)))
	aq = bT
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(aq+ao)+4))
	k = bU
	goto e
A:
	K = 82
	goto i
z:
	g = 46
	goto a
y:
	g = 44
	goto a
x:
	g = 11
	goto a
w:
	g = 64
	goto a
av:
	aq = an
	goto ax
aw:
	k = 0
	goto e
as:
	au = as
	goto au
at:
	k = 0
	goto e
ar:
	i = 0
	goto b
ay:
	if aC == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(aC) | -498216206336
	goto d
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = 12
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + aB
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 4
	m.StepsLeft = c - 1
	aC = Fn1767(m, d, f+aB)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	m.G0 = f + 16
	goto ay
ae:
	N = ax
	goto af
ag:
	ay = N
	goto ah
ai:
	u = az
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if b6 == 14 {
		goto aA
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aA != 0 {
		u = aA
		goto aB
	}
	goto aj
az:
	i = 0
	goto b
I:
	if aE == 3 {
		goto g
	}
	P = O & -4
	ce = 0
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if cf&1 == ce {
		w = P
		goto k
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	w = cg & -8
	goto k
J:
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	v = ci & -8
	goto K
L:
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	aF = ck & -8
	goto M
N:
	co = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = co + 33
	goto O
aC:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = cD
	goto R
P:
	m.StepsLeft = c - 1
	cx = Fn11088(m, aO, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cx == 0 {
		goto aC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = cy
	goto Q
aD:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cJ)
	goto U
S:
	m.StepsLeft = c - 1
	cF = Fn11088(m, aO, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cF == 0 {
		goto aD
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = cG
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8414426
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	goto ac
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c0 = *(*int64)(unsafe.Add(a, uint32(aZ)+72))
	*(*int64)(unsafe.Add(a, uint32(aZ)+72)) = -523986010112
	m.StepsLeft = c
	return c0
}
func Fn5236(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, F, e, G, aQ, H, I, h, J, aR, K, aS, g, L, aT int32
	var aU, c, aV, N, aW, q, O, r, aX, aY, aZ, s, a0, a1, i, a2 int32
	var a3, P, a4, a5, a6, j, Q, a7, R, t, a8, a9, ba, bb, u, S int32
	var v, bc, bd, be, w, bf, bg, k, bh, bi, T, bj, l, bk, bl, U int32
	var bm, V, bn, W, X, bo, bp, b, bq, br, f, x, bs, Y, Z, aa int32
	var ab, bt, ac, ad, bu, bv, bw, ae, bx, by, bz, af, bA, bB, y, bC int32
	var bD, bE, ag, bF, bG, bH, bI, bJ, bK, z, ah, bL, bM, bN, ai, bO int32
	var bP, bQ, aj, bR, bS, A, bT, bU, bV, ak, bW, bX, bY, bZ, b0, al int32
	var b1, b2, b3, am, b4, b5, b6, an, b7, b8, b9, ca, cb, cc, ao, cd int32
	var ce, cf, ap, cg, ch, ci, aq, cj, ck, B, cl, cm, cn, ar, co, as int32
	var cp, cq, at, cr, cs, au, av, ct, n, aw, cu, cv, cw, ax, cx, cy int32
	var cz, ay, cA, cB, C, cC, cD, cE, az, cF, cG, cH, cI, cJ, aA, cK int32
	var cL, cM, aB, cN, cO, cP, aC, cQ, cR, D, cS, cT, cU, aD, cV, aE int32
	var cW, cX, aF, cY, aG, cZ, aH, aI, c0, c1, c2, c3, c4, c5, aJ, aK int32
	var aL, c6, c7, c8, c9, da, db, dc, dd, de, df, aM int32
	var aN, E, aO, dg, aP, dh, di int64
	o = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = l0
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = F
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = 8
	*(*int64)(unsafe.Add(a, uint32(o-H))) = 4294967296
	I = 12
	h = o - I
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 48
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	J = o - 16
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	aR = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(aR)+36)) = h
	K = *(*int32)(unsafe.Add(a, uint32(e)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(K)+60))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = J
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = p + H
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aU = m.G0
	c = aU - 352
	m.G0 = c
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aV + F
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if aW == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
b:
	Q = l2 + 16
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a7&32 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R&3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if t == 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+68)))
	if a8 != 1 {
		goto a
	}
	a9 = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+68)) = uint8(a9)
a:
	m.StepsLeft = d - 1
	Fn4321(m, e, l2, 8498521, 0)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn4323(m, e, g, l2)
	a = m.M
	d = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ba&3 == 2 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bb&1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+60))
	S = u & 3
	if 2 <= uint32(S) {
		goto h
	}
	w = u & -4
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if bf&1 != 0 {
		goto i
	}
	k = w
j:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if bh&1 != 0 {
		goto k
	}
	T = k
l:
	bj = *(*int32)(unsafe.Add(a, uint32(T+32)))
	l = bj
d:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = e + 16
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c + 336
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l
	bl = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l+52)))
	if U != 0 {
		goto m
	}
	V = 0
n:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	X = 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l2+X))))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = c + X
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	bq = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25412100
	aN = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aN
	br = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(br)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = -64512
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = f
	bs = 13
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = c + 344
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	Y = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	Z = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = V + bl
	aa = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = aa
	ab = bo & 3
	*(*uint8)(unsafe.Add(a, uint32(c)+321)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+323)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+322)) = uint8(base.B2i32(W|ab == f))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	bt = *(*int32)(unsafe.Add(a, uint32(b)+312))
	E = *(*int64)(unsafe.Add(a, uint32(bt)))
	if E&-4294967296 != -498216206336 {
		goto o
	}
	av = f
p:
	if av == 0 {
		goto q
	}
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	c2 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+350)) = uint16(c2)
	m.StepsLeft = d - 1
	c3 = Fn4344(m, e, c+16, c1, c0, bn, l2, 1, c+350)
	a = m.M
	d = m.StepsLeft
	if c3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8498521
	m.StepsLeft = d - 1
	Fn4977(m, 32, 8535008, c)
	a = m.M
	d = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25412100
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if aa != aJ {
		goto t
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if Z != aK {
		goto v
	}
w:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Y != aL {
		goto x
	}
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
c:
	m.StepsLeft = d - 1
	da = Fn5161(m, L)
	a = m.M
	d = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+112))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[25])))
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(dd+da<<2)+2112)))
	*(*int64)(unsafe.Add(a, uint32(aT+72))) = dh | -489626271744
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = db
	m.G0 = c + 352
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(df)+60)) = aS
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = -523986010112
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	di = *(*int64)(unsafe.Add(a, uint32(aM)+72))
	*(*int64)(unsafe.Add(a, uint32(aM)+72)) = -523986010112
	m.StepsLeft = d
	return di
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+60))
	O = q & 3
	if 2 <= uint32(O) {
		goto z
	}
	s = q & -4
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if a0&1 != 0 {
		goto A
	}
	i = s
B:
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if a2&1 != 0 {
		goto C
	}
	P = i
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(P+32)))
	j = a4
	goto b
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if O == 3 {
		goto E
	}
	r = q & -4
	aX = 0
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if aY&1 == aX {
		j = r
		goto b
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	j = aZ & -8
	goto b
A:
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	i = a1 & -8
	goto B
C:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	P = a3 & -8
	goto D
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if S == 3 {
		goto F
	}
	v = u & -4
	bc = 0
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if bd&1 == bc {
		l = v
		goto d
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	l = be & -8
	goto d
i:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	k = bg & -8
	goto j
k:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	T = bi & -8
	goto l
m:
	bm = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = bm + 33
	goto n
o:
	if uint64(E) <= 18446743528248705023 {
		goto G
	}
	bK = base.I32_wrap_i64(int64(uint64(E)>>32)) & 15
	z = c + 32
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah == bL {
		goto H
	}
	ai = ah
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = 19
	*(*uint8)(unsafe.Add(a, uint32(ai+bO))) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	A = aj
J:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bT == A {
		goto K
	}
	ak = A
L:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+bW))) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + 1
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == b1 {
		goto N
	}
	am = al
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(am+b4))) = uint8(bK)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + 1
f:
	an = c + 32
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	m.StepsLeft = d - 1
	b8 = Fn5161(m, b7)
	a = m.M
	d = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[25])))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+b8<<2)+2112))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == cd {
		goto P
	}
	ap = ao
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = 70
	*(*uint8)(unsafe.Add(a, uint32(ap+cg))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = ci + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	B = aq
R:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cl == B {
		goto S
	}
	ar = B
T:
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+co))) = uint8(as)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp + as
U:
	at = 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr + at
	m.StepsLeft = d - 1
	Fn4707(m, b, base.I64_extend_i32_u(cc), 8)
	a = m.M
	d = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aO = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8499601
	if 18446743528248705024 <= uint64(aO) {
		goto V
	}
	au = 0
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(au)
	av = at
	goto p
G:
	ac = c + 32
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == bu {
		goto X
	}
	ae = ad
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	by = 10
	*(*uint8)(unsafe.Add(a, uint32(ae+bx))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = bz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	y = af
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bC == y {
		goto aa
	}
	ag = y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+bF))) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + 1
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	goto f
ad:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = bB
	goto Z
X:
	m.StepsLeft = d - 1
	bv = Fn11088(m, ac, 1, 64)
	a = m.M
	d = m.StepsLeft
	if bv == 0 {
		goto ad
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = bw
	goto Y
ae:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bI)
	goto ac
aa:
	m.StepsLeft = d - 1
	bD = Fn11088(m, ac, 1, 64)
	a = m.M
	d = m.StepsLeft
	if bD == 0 {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = bE
	goto ab
af:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = bS
	goto J
H:
	m.StepsLeft = d - 1
	bM = Fn1773(m, z, 1)
	a = m.M
	d = m.StepsLeft
	if bM == 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = bN
	goto I
ag:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bZ)
	goto M
K:
	m.StepsLeft = d - 1
	bU = Fn1773(m, z, 1)
	a = m.M
	d = m.StepsLeft
	if bU == 0 {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = bV
	goto L
ah:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(b6)
	goto f
N:
	m.StepsLeft = d - 1
	b2 = Fn1773(m, z, 1)
	a = m.M
	d = m.StepsLeft
	if b2 == 0 {
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = b3
	goto O
ai:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = ck
	goto R
P:
	m.StepsLeft = d - 1
	ce = Fn11088(m, an, 1, 64)
	a = m.M
	d = m.StepsLeft
	if ce == 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = cf
	goto Q
aj:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cq)
	goto U
S:
	m.StepsLeft = d - 1
	cm = Fn11088(m, an, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cm == 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = cn
	goto T
V:
	au = base.I32_wrap_i64(int64(uint64(aO)>>32)) & 15
	goto W
e:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	c5 = c4 + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(c5)
	goto s
q:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(ct)+4)))
	if dg<<32 == -498216206336 {
		goto ak
	}
	aI = 0
al:
	if aI == 0 {
		goto e
	}
	goto r
ak:
	n = c + 32
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aw == cu {
		goto am
	}
	ax = aw
an:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cx))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = cz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	C = ay
ao:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cC == C {
		goto ap
	}
	az = C
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(az+cF))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cH + 1
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == cK {
		goto as
	}
	aB = aA
at:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cO = 72
	*(*uint8)(unsafe.Add(a, uint32(aB+cN))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = cP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	D = aC
au:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cS == D {
		goto av
	}
	aD = D
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+cV))) = uint8(aE)
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW + aE
ax:
	aF = 1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY + aF
	aG = 0
	m.StepsLeft = d - 1
	Fn4706(m, b, aG)
	a = m.M
	d = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aP = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8429822
	if 18446743528248705024 <= uint64(aP) {
		goto ay
	}
	aH = aG
az:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aH)
	aI = aF
	goto al
aA:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = cB
	goto ao
am:
	m.StepsLeft = d - 1
	cv = Fn11088(m, n, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cv == 0 {
		goto aA
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = cw
	goto an
aB:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cI)
	goto ar
ap:
	m.StepsLeft = d - 1
	cD = Fn11088(m, n, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cD == 0 {
		goto aB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = cE
	goto aq
aC:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = cR
	goto au
as:
	m.StepsLeft = d - 1
	cL = Fn11088(m, n, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cL == 0 {
		goto aC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = cM
	goto at
aD:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cX)
	goto ax
av:
	m.StepsLeft = d - 1
	cT = Fn11088(m, n, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cT == 0 {
		goto aD
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = cU
	goto aw
ay:
	aH = base.I32_wrap_i64(int64(uint64(aP)>>32)) & 15
	goto az
t:
	m.StepsLeft = d - 1
	Fn1062(m, aJ)
	a = m.M
	d = m.StepsLeft
	goto u
v:
	m.StepsLeft = d - 1
	Fn1062(m, aK)
	a = m.M
	d = m.StepsLeft
	goto w
x:
	m.StepsLeft = d - 1
	Fn1062(m, aL)
	a = m.M
	d = m.StepsLeft
	goto y
}
func Fn5237(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, J, e, K, aS, L, N, h, O, aT, P, aU, f, Q, aV int32
	var aW, c, aX, R, aY, q, S, r, aZ, a0, a1, s, a2, a3, i, a4 int32
	var a5, T, a6, a7, a8, j, a9, U, t, ba, bb, u, V, v, bc, bd int32
	var be, w, bf, bg, k, bh, bi, W, bj, x, bk, bl, bm, y, bn, X int32
	var bo, bp, z, Y, A, bq, br, bs, B, bt, bu, l, bv, bw, Z, bx int32
	var n, by, bz, aa, bA, ab, bB, ac, bC, bD, b, bE, bF, ad, bG, ae int32
	var C, bH, af, ag, ah, ai, aj, bI, ak, al, bJ, bK, bL, am, bM, bN int32
	var bO, an, bP, bQ, D, bR, bS, bT, ao, bU, bV, bW, bX, bY, bZ, E int32
	var ap, b0, b1, b2, aq, b3, b4, b5, ar, b6, b7, F, b8, b9, ca, as int32
	var cb, cc, cd, ce, cf, at, cg, ch, ci, au, cj, ck, cl, cm, cn, co int32
	var cp, cq, av, aw, cr, g, ax, cs, ct, cu, ay, cv, cw, cx, az, cy int32
	var cz, G, cA, cB, cC, aA, cD, cE, cF, cG, cH, cI, cJ, aB, cK, cL int32
	var cM, aC, cN, cO, cP, aD, cQ, cR, H, cS, cT, cU, aE, cV, aF, cW int32
	var cX, cY, aG, cZ, c0, c1, aH, c2, aI, c3, c4, c5, c6, aJ, aK, c7 int32
	var c8, c9, da, db, dc, aL, aM, aN, dd, de, df, dg, dh, di, dj, aO int32
	var aP, I, aQ, dk, aR, dl int64
	o = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = l0
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = J
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = 8
	*(*int64)(unsafe.Add(a, uint32(o-L))) = 4294967296
	N = 12
	h = o - N
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 48
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	O = o - 16
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	aT = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(aT)+36)) = h
	P = *(*int32)(unsafe.Add(a, uint32(e)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+60))
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = O
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = p + L
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aW = m.G0
	c = aW - 352
	m.G0 = c
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX + J
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(R)+92))
	if aY == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	j = a8
b:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if a9&32 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if U&3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if t == 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+68)))
	if ba != 1 {
		goto a
	}
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+68)) = uint8(bb)
a:
	m.StepsLeft = d - 1
	Fn4321(m, e, l2, 8465540, 0)
	a = m.M
	d = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(f)+60))
	V = u & 3
	if 2 <= uint32(V) {
		goto k
	}
	w = u & -4
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if bf&1 != 0 {
		goto l
	}
	k = w
m:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if bh&1 != 0 {
		goto n
	}
	W = k
o:
	bj = *(*int32)(unsafe.Add(a, uint32(W+32)))
	x = bj
c:
	bk = *(*int32)(unsafe.Add(a, uint32(x+52)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bm+34))))
	m.StepsLeft = d - 1
	Fn4323(m, e, f, l2)
	a = m.M
	d = m.StepsLeft
	bn = base.B2i32(base.I32_extend8_s(y) < 0)
	X = y & 15
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bo&3 == 2 {
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bp&1 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+60))
	Y = z & 3
	if 2 <= uint32(Y) {
		goto p
	}
	B = z & -4
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bt&1 != 0 {
		goto q
	}
	l = B
r:
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bv&1 != 0 {
		goto s
	}
	Z = l
t:
	bx = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	n = bx
e:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = e + 16
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c + 336
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = n
	bz = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if aa != 0 {
		goto u
	}
	ab = 0
v:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25412100
	aP = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aP
	bF = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(bF)
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = -64512
	*(*int64)(unsafe.Add(a, uint32(c)+284)) = 0
	if base.I32_extend8_s(y) < 0 {
		goto w
	}
	ae = 25
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = Q
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = C
	bH = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+312)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = c + 344
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	af = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	ag = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = ab + bz
	ah = c + 248
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ah
	ai = bC & 3
	*(*uint8)(unsafe.Add(a, uint32(c)+313)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(c)+315)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+314)) = uint8(base.B2i32(ac|ai == C))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aj
	bI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	I = *(*int64)(unsafe.Add(a, uint32(bI)))
	if I&-4294967296 != -498216206336 {
		goto y
	}
	aw = 0
z:
	if aw == 0 {
		goto A
	}
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+350)) = uint16(c9)
	m.StepsLeft = d - 1
	da = Fn4344(m, e, c+8, c8, c7, bB, l2, 1, c+350)
	a = m.M
	d = m.StepsLeft
	if da != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8465540
	m.StepsLeft = d - 1
	Fn4977(m, 32, 8535008, c)
	a = m.M
	d = m.StepsLeft
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25412100
	aL = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if ah != aL {
		goto D
	}
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ag != aM {
		goto F
	}
G:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if af != aN {
		goto H
	}
I:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+336))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
d:
	m.StepsLeft = d - 1
	dh = Fn5161(m, Q)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aV+72))) = base.I64_extend_i32_u(bn^base.B2i32(dh == X)) | -515396075520
	m.G0 = c + 352
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(K))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(dj)+60)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = -523986010112
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dl = *(*int64)(unsafe.Add(a, uint32(aO)+72))
	*(*int64)(unsafe.Add(a, uint32(aO)+72)) = -523986010112
	m.StepsLeft = d
	return dl
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(f)+60))
	S = q & 3
	if 2 <= uint32(S) {
		goto J
	}
	s = q & -4
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if a2&1 != 0 {
		goto K
	}
	i = s
L:
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if a4&1 != 0 {
		goto M
	}
	T = i
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(T+32)))
	j = a6
	goto b
J:
	if S == 3 {
		goto g
	}
	r = q & -4
	aZ = 0
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if a0&1 == aZ {
		j = r
		goto b
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	j = a1 & -8
	goto b
K:
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	i = a3 & -8
	goto L
M:
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	T = a5 & -8
	goto N
h:
	goto g
k:
	if V == 3 {
		goto h
	}
	v = u & -4
	bc = 0
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if bd&1 == bc {
		x = v
		goto c
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = be & -8
	goto c
l:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	k = bg & -8
	goto m
n:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	W = bi & -8
	goto o
p:
	if Y == 3 {
		goto h
	}
	A = z & -4
	bq = 0
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if br&1 == bq {
		n = A
		goto e
	}
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	n = bs & -8
	goto e
q:
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	l = bu & -8
	goto r
s:
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	Z = bw & -8
	goto t
u:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = bA + 33
	goto v
w:
	ae = 26
	goto x
f:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dc = db + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dc)
	goto C
y:
	if uint64(I) <= 18446743528248705023 {
		goto O
	}
	bZ = base.I32_wrap_i64(int64(uint64(I)>>32)) & 15
	E = c + 24
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ap == b0 {
		goto P
	}
	aq = ap
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = 19
	*(*uint8)(unsafe.Add(a, uint32(aq+b3))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	F = ar
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b8 == F {
		goto S
	}
	as = F
T:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(as+cb))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd + 1
U:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at == cg {
		goto V
	}
	au = at
W:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(au+cj))) = uint8(bZ)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck + 1
i:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+312))
	m.StepsLeft = d - 1
	cn = Fn5161(m, cm)
	a = m.M
	d = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	m.StepsLeft = d - 1
	Fn11172(m, b, base.B2i32(cn == co)^base.B2i32(cp == 26), 1, 63)
	a = m.M
	d = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aQ = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8499582
	if 18446743528248705024 <= uint64(aQ) {
		goto X
	}
	av = 0
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(av)
	aw = 1
	goto z
O:
	ak = c + 24
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == bJ {
		goto Z
	}
	am = al
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bN = 10
	*(*uint8)(unsafe.Add(a, uint32(am+bM))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = bO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	D = an
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bR == D {
		goto ac
	}
	ao = D
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+bU))) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bW + 1
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	goto i
af:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = bQ
	goto ab
Z:
	m.StepsLeft = d - 1
	bK = Fn11088(m, ak, 1, 64)
	a = m.M
	d = m.StepsLeft
	if bK == 0 {
		goto af
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = bL
	goto aa
ag:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bX)
	goto ae
ac:
	m.StepsLeft = d - 1
	bS = Fn11088(m, ak, 1, 64)
	a = m.M
	d = m.StepsLeft
	if bS == 0 {
		goto ag
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = bT
	goto ad
ah:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = b7
	goto R
P:
	m.StepsLeft = d - 1
	b1 = Fn1773(m, E, 1)
	a = m.M
	d = m.StepsLeft
	if b1 == 0 {
		goto ah
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = b2
	goto Q
ai:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ce)
	goto U
S:
	m.StepsLeft = d - 1
	b9 = Fn1773(m, E, 1)
	a = m.M
	d = m.StepsLeft
	if b9 == 0 {
		goto ai
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = ca
	goto T
aj:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cl)
	goto i
V:
	m.StepsLeft = d - 1
	ch = Fn1773(m, E, 1)
	a = m.M
	d = m.StepsLeft
	if ch == 0 {
		goto aj
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = ci
	goto W
X:
	av = base.I32_wrap_i64(int64(uint64(aQ)>>32)) & 15
	goto Y
A:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(cr)+4)))
	if dk<<32 == -498216206336 {
		goto ak
	}
	aK = 0
al:
	if aK == 0 {
		goto f
	}
	goto B
ak:
	g = c + 24
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ax == cs {
		goto am
	}
	ay = ax
an:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+cv))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = cx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	G = az
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cA == G {
		goto ap
	}
	aA = G
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+cD))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + 1
ar:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB == cK {
		goto as
	}
	aC = aB
at:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cO = 73
	*(*uint8)(unsafe.Add(a, uint32(aC+cN))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = cP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	H = aD
au:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cS == H {
		goto av
	}
	aE = H
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+cV))) = uint8(aF)
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW + aF
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY + 1
	m.StepsLeft = d - 1
	Fn4706(m, b, 0)
	a = m.M
	d = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aG == cZ {
		goto ay
	}
	aH = aG
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cI == 26 {
		goto aA
	}
	aI = 0
aB:
	c3 = aI | cJ
	*(*uint8)(unsafe.Add(a, uint32(aH+c2))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4 + 1
aC:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aR = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8429792
	if 18446743528248705024 <= uint64(aR) {
		goto aD
	}
	aJ = 0
aE:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aJ)
	aK = 1
	goto al
aF:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = cz
	goto ao
am:
	m.StepsLeft = d - 1
	ct = Fn11088(m, g, 1, 64)
	a = m.M
	d = m.StepsLeft
	if ct == 0 {
		goto aF
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = cu
	goto an
aG:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cG)
	goto ar
ap:
	m.StepsLeft = d - 1
	cB = Fn11088(m, g, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cB == 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = cC
	goto aq
aH:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = cR
	goto au
as:
	m.StepsLeft = d - 1
	cL = Fn11088(m, g, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cL == 0 {
		goto aH
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = cM
	goto at
aI:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cX)
	goto ax
av:
	m.StepsLeft = d - 1
	cT = Fn11088(m, g, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cT == 0 {
		goto aI
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = cU
	goto aw
aJ:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c5)
	goto aC
ay:
	m.StepsLeft = d - 1
	c0 = Fn11088(m, g, 1, 64)
	a = m.M
	d = m.StepsLeft
	if c0 == 0 {
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = c1
	goto az
aA:
	aI = -128
	goto aB
aD:
	aJ = base.I32_wrap_i64(int64(uint64(aR)>>32)) & 15
	goto aE
D:
	m.StepsLeft = d - 1
	Fn1062(m, aL)
	a = m.M
	d = m.StepsLeft
	goto E
F:
	m.StepsLeft = d - 1
	Fn1062(m, aM)
	a = m.M
	d = m.StepsLeft
	goto G
H:
	m.StepsLeft = d - 1
	Fn1062(m, aN)
	a = m.M
	d = m.StepsLeft
	goto I
}
func Fn5244(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, aB, aC, H, I, aD, J, K, bX int64
	var L, N, aE, h, aF, bY, aG, x, aH, bZ, aI, b0, q, aJ, b1, d int32
	var b2, aK, b3, O, aL, P, b4, b5, b6, Q, b7, b8, y, b9, ca, aM int32
	var cb, cc, cd, z, ce, aN, R, cf, cg, S, aO, T, ch, ci, cj, U int32
	var ck, cl, A, cm, cn, aP, co, V, cp, cq, cr, aQ, cs, ct, W, aR int32
	var X, cu, cv, cw, Y, cx, cy, B, cz, cA, aS, cB, C, cC, cD, aT int32
	var cE, aU, cF, aV, D, cG, cH, c, Z, cI, cJ, f, cK, aW, aX, cL int32
	var aY, aZ, cM, u, aa, cN, a0, cO, cP, a1, a2, ab, cQ, n, cR, cS int32
	var cT, v, ac, cU, ad, cV, cW, a3, cX, a4, cY, ae, cZ, c0, a5, a6 int32
	var c1, af, c2, c3, c4, a7, i, c5, a8, c6, a9, c7, ba, c8, bb, c9 int32
	var da, bc, E, ag, bd, be, bf, db, dc, dd, bg, de, df, dg, bh, dh int32
	var di, ah, dj, dk, dl, bi, dm, dn, do, dp, dq, bj, ai, dr, aj, ds int32
	var dt, du, bk, ak, r, dv, k, dw, g, al, dx, bl, dy, dz, bm, bn int32
	var bo, am, dA, o, dB, dC, dD, w, an, dE, ao, dF, dG, bp, dH, bq int32
	var dI, ap, dJ, dK, br, bs, dL, aq, dM, dN, dO, bt, j, dP, dQ, s int32
	var l, dR, dS, bu, dT, bv, t, dU, bw, bx, dV, dW, dX, ar, dY, dZ int32
	var d0, as, at, d1, d2, d3, by, d4, d5, d6, au, av, d7, d8, d9, bz int32
	var ea, bA, eb, aw, ec, ed, bB, ee, ef, bC, F, eg, bD, bE, eh, ei int32
	var G, e, bF, ej, ek, el, bG, em, en, eo, bH, ep, eq, ax, er, es int32
	var et, bI, eu, bJ, ev, ew, ex, bK, ey, ez, eA, bL, eB, eC, bM, eD int32
	var eE, ay, eF, eG, eH, bN, eI, eJ, eK, bO, eL, eM, az, eN, eO, eP int32
	var bP, eQ, eR, eS, bQ, eT, eU, aA, eV, eW, eX, bR, eY, eZ, e0, e1 int32
	var p, e2, e3, e4, e5, e6, e7, bS, bT, bU, e8, e9, fa, fb, fc, fd int32
	var fe, bV int32
	bW = l0
	L = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(N)+88)) = uint32(bW)
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aE
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(L-8))) = 4294967296
	aG = 12
	x = L - aG
	*(*int32)(unsafe.Add(a, uint32(x))) = bY + 48
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aH = L - 16
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+132))
	*(*int32)(unsafe.Add(a, uint32(bZ)+36)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(h)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+60))
	*(*int32)(unsafe.Add(a, uint32(aI)+60)) = aH
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = N + 88
	b1 = m.G0
	d = b1 - 352
	m.G0 = d
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b2 + aE
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	if b3 == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aK)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	z = cd
e:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if ce&32 == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aN&3 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if R == 0 {
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+68)))
	if cf != 1 {
		goto d
	}
	cg = 2
	*(*uint8)(unsafe.Add(a, uint32(R)+68)) = uint8(cg)
d:
	m.StepsLeft = b - 1
	Fn4321(m, h, l2, 8460088, 0)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(q)+60))
	aO = S & 3
	if 2 <= uint32(aO) {
		goto o
	}
	U = S & -4
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if ck&1 != 0 {
		goto p
	}
	A = U
q:
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if cm&1 != 0 {
		goto r
	}
	aP = A
s:
	co = *(*int32)(unsafe.Add(a, uint32(aP+32)))
	V = co
f:
	cp = *(*int32)(unsafe.Add(a, uint32(V+52)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cq+cr+34))))
	m.StepsLeft = b - 1
	Fn4323(m, h, q, l2)
	a = m.M
	b = m.StepsLeft
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if cs&3 == 2 {
		goto g
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ct&1 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+60))
	aR = W & 3
	if 2 <= uint32(aR) {
		goto t
	}
	Y = W & -4
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if cx&1 != 0 {
		goto u
	}
	B = Y
v:
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if cz&1 != 0 {
		goto w
	}
	aS = B
x:
	cB = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	C = cB
h:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = h + 16
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = cC
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = C
	cD = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if aT != 0 {
		goto y
	}
	aU = 0
z:
	cF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	D = 16
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l2+D))))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+68))
	c = d + D
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c | Z
	cI = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	aB = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = aB
	cJ = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(cJ)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aC
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h + 68
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cH
	aW = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aW
	aX = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aX
	*(*uint8)(unsafe.Add(a, uint32(d)+332)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = f
	cL = 18
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = aU + cD
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = -64512
	aY = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = aY
	aZ = cG & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+321)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+323)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+322)) = uint8(base.B2i32(aZ|aV == f))
	cM = m.G0
	u = cM - D
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(c)+288))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+312))
	a0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[25])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+1584))
	a2 = u + Z
	ab = *(*int32)(unsafe.Add(a, uint32(c)+296))
	cQ = m.G0
	n = cQ - D
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(f)
	m.StepsLeft = b - 1
	cR = Fn6859(m, aa, a0, a1, n+12, n+Z)
	a = m.M
	b = m.StepsLeft
	if cR == f {
		i = f
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch cS {
	case 0:
		goto A
	case 1:
		goto B
	default:
		i = f
	}
a:
	m.G0 = n + 16
	if i != 1 {
		ak = f
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c5 + a8
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c6 + a8
	a9 = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ba = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Fn11169(m, c, a9, c8, 4, a9, 20)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bc = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if bc == 0 {
		ak = bb
		goto i
	}
	E = bc
	ag = f
	bd = f
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= 3 {
		goto D
	}
	m.StepsLeft = b - 1
	dr = Fn11177(m, c, bd, 0, 103)
	a = m.M
	b = m.StepsLeft
	aj = dr
E:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn11169(m, c, aj, ds, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(E)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bk = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if bk != 0 {
		E = bk
		ag = ag + 1
		bd = aj
		goto C
	}
	ak = bb
i:
	m.G0 = u + 16
	if ak == 0 {
		goto F
	}
G:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+344))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	e4 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+350)) = uint16(e4)
	m.StepsLeft = b - 1
	e5 = Fn4344(m, h, d+16, e3, e2, cF, l2, 1, d+350)
	a = m.M
	b = m.StepsLeft
	if e5 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8460088
	m.StepsLeft = b - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	bS = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if aY != bS {
		goto I
	}
J:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if aX != bT {
		goto K
	}
L:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aW != bU {
		goto M
	}
N:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+336))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
g:
	m.StepsLeft = b - 1
	fc = Fn5173(m, h, aJ, aQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 352
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(fe)+60)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = 0
	if fc != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = b
	return -506806140916
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(q)+60))
	aL = O & 3
	if 2 <= uint32(aL) {
		goto P
	}
	Q = O & -4
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if b7&1 != 0 {
		goto Q
	}
	y = Q
R:
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if b9&1 != 0 {
		goto S
	}
	aM = y
T:
	cb = *(*int32)(unsafe.Add(a, uint32(aM+32)))
	z = cb
	goto e
P:
	if aL == 3 {
		goto k
	}
	P = O & -4
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if b5&1 == b4 {
		z = P
		goto e
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	z = b6 & -8
	goto e
Q:
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	y = b8 & -8
	goto R
S:
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	aM = ca & -8
	goto T
l:
	goto k
o:
	if aO == 3 {
		goto l
	}
	T = S & -4
	ch = 0
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if ci&1 == ch {
		V = T
		goto f
	}
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	V = cj & -8
	goto f
p:
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	A = cl & -8
	goto q
r:
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	aP = cn & -8
	goto s
t:
	if aR == 3 {
		goto l
	}
	X = W & -4
	cu = 0
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if cv&1 == cu {
		C = X
		goto h
	}
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	C = cw & -8
	goto h
u:
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	B = cy & -8
	goto v
w:
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	aS = cA & -8
	goto x
y:
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = cE + 33
	goto z
A:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c1 == 197 {
		i = f
		goto a
	}
	af = a0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c2 = Fn4766(m, aa, af, a1)
	a = m.M
	b = m.StepsLeft
	if c2 == 0 {
		i = f
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if a7 != 0 {
		af = a7
		goto U
	}
	i = 1
	goto a
B:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cT
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(u+8))) = base.I64_extend_i32_u(v) | 4294967296
	if v&24 == 0 {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ab != 0 {
		goto W
	}
	if v&8 == 0 {
		i = f
		goto a
	}
X:
	ad = int32(uint32(v) >> 8)
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	a3 = int32(uint32(cW)>>6) & 31
	if uint32(ad) < uint32(a3) {
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a4 = cX + (ad-a3)<<3
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	ae = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ae == 0 {
		i = f
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if base.B2i32(a5 != 25515568)&base.B2i32(a5 != 25515592) != 0 {
		i = f
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(ae+16)))
	if H&7 == 3 {
		i = f
		goto a
	}
	if H&224 == 0 {
		goto aa
	}
	if uint32(base.I32_wrap_i64(H)) <= 24641535 {
		goto ab
	}
	a6 = 0
ac:
	i = a6
	goto a
V:
	i = 2
	goto a
W:
	if v&8 == 0 {
		i = f
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cU != 197 {
		goto X
	}
	i = f
	goto a
Y:
	a4 = ac + ad<<3 + 16
	goto Z
aa:
	i = 3
	goto a
ab:
	a6 = 4
	goto ac
D:
	be = d + 32
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bf == db {
		goto ad
	}
	bg = bf
ae:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = 102
	*(*uint8)(unsafe.Add(a, uint32(bg+de))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh
	ah = bh
af:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dj == ah {
		goto ag
	}
	bi = ah
ah:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+dm))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = do + 1
ai:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dq + bj
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai + bj
	m.StepsLeft = b - 1
	Fn4706(m, c, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, c, base.I64_extend_i32_u(E), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aj = ai
	goto E
aj:
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = di
	goto af
ad:
	m.StepsLeft = b - 1
	dc = Fn1773(m, be, 1)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto aj
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = dd
	goto ae
ak:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dp)
	goto ai
ag:
	m.StepsLeft = b - 1
	dk = Fn1773(m, be, 1)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = dl
	goto ah
j:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	e7 = e6 + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(e7)
	goto H
F:
	r = 0
	dv = m.G0
	k = dv - 16
	m.G0 = k
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	if dw == 2 {
		p = r
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	al = *(*int32)(unsafe.Add(a, uint32(c)+288))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+312))
	bl = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(al)+112))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[25])))
	bm = *(*int32)(unsafe.Add(a, uint32(dz)+1584))
	bn = 4
	bo = k + bn
	am = *(*int32)(unsafe.Add(a, uint32(c)+296))
	dA = m.G0
	o = dA - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(g)
	m.StepsLeft = b - 1
	dB = Fn6859(m, al, bl, bm, o+12, o+bn)
	a = m.M
	b = m.StepsLeft
	if dB == g {
		j = g
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch dC {
	case 0:
		goto al
	case 1:
		goto am
	default:
		j = g
	}
b:
	m.G0 = o + 16
	if j != 2 {
		p = r
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if dP == 0 {
		goto an
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	s = int32(uint32(dQ) >> 8)
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bu = int32(uint32(dS)>>6) & 31
	if uint32(s) < uint32(bu) {
		goto ao
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = dT + (s-bu)<<3
ap:
	aD = *(*int64)(unsafe.Add(a, uint32(bv)))
	if aD&-4294967296 != -498216206336 {
		p = r
		goto c
	}
	t = base.I32_wrap_i64(aD)
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(dU)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if base.B2i32(bx != 25515568)&base.B2i32(bx != 25515592) != 0 {
		p = r
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if base.B2i32(J&7 == 3)|base.B2i32(J&224 == 0)|base.B2i32(24641535 < uint32(base.I32_wrap_i64(J))) != 0 {
		p = r
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+288))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+88))
	dX = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dW != dX {
		p = r
		goto c
	}
	ar = 1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dY + ar
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dZ + ar
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	as = *(*int32)(unsafe.Add(a, uint32(d0)))
	at = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	Fn4701(m, c, at, d1)
	a = m.M
	b = m.StepsLeft
	if as != l {
		goto aq
	}
	aw = at
ar:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	bB = int32(uint32(ed)>>6) & 31
	if uint32(s) < uint32(bB) {
		goto as
	}
	m.StepsLeft = b - 1
	ef = Fn11175(m, c, aw, s-bB, 91)
	a = m.M
	b = m.StepsLeft
	bC = ef
at:
	m.StepsLeft = b - 1
	F = Fn11174(m, c, bC, 0)
	a = m.M
	b = m.StepsLeft
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	K = *(*int64)(unsafe.Add(a, uint32(t+16)))
	bD = 0
	if base.B2i32(eg|base.B2i32(K&32 == 0) == bD)&base.B2i32(K&528 != 16) == bD {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4733(m, c, F, 13)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(t+32)))
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+16)))
	m.StepsLeft = b - 1
	Fn4761(m, c, F, bE, ei)
	a = m.M
	b = m.StepsLeft
av:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(t+18))))
	e = d + 32
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bF == ej {
		goto aw
	}
	bG = bF
ax:
	em = *(*int32)(unsafe.Add(a, uint32(c)+16))
	en = 200
	*(*uint8)(unsafe.Add(a, uint32(bG+em))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = eo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH
	ax = bH
ay:
	er = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if er == ax {
		goto az
	}
	bI = ax
aA:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bI+eu))) = uint8(bJ)
	ev = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ev + bJ
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ex + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, F)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bK == ey {
		goto aC
	}
	bL = bK
aD:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(bL+eB))) = uint8(G)
	eC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = eC + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bM
	ay = bM
aE:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eF == ay {
		goto aF
	}
	bN = ay
aG:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	eJ = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bN+eI))) = uint8(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = eK + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bO
	az = bO
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eN == az {
		goto aI
	}
	bP = az
aJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	eR = int32(uint32(G) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bP+eQ))) = uint8(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = eS + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bQ
	aA = bQ
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eV == aA {
		goto aL
	}
	bR = aA
aM:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	eZ = int32(uint32(G) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bR+eY))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e0 + 1
aN:
	p = ar
c:
	m.G0 = k + 16
	if p == 0 {
		goto j
	}
	goto G
an:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dL == 197 {
		j = g
		goto b
	}
	aq = bl
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dM = Fn4766(m, al, aq, bm)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		j = g
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bt = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if bt != 0 {
		aq = bt
		goto aO
	}
	j = 1
	goto b
am:
	dD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dD
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = base.I64_extend_i32_u(w) | 4294967296
	if w&24 == 0 {
		goto aP
	}
	an = *(*int32)(unsafe.Add(a, uint32(bo)))
	if am != 0 {
		goto aQ
	}
	if w&8 == 0 {
		j = g
		goto b
	}
aR:
	ao = int32(uint32(w) >> 8)
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	bp = int32(uint32(dG)>>6) & 31
	if uint32(ao) < uint32(bp) {
		goto aS
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bq = dH + (ao-bp)<<3
aT:
	dI = *(*int32)(unsafe.Add(a, uint32(bq)))
	ap = *(*int32)(unsafe.Add(a, uint32(dI)))
	if ap == 0 {
		j = g
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	br = *(*int32)(unsafe.Add(a, uint32(dK)))
	if base.B2i32(br != 25515568)&base.B2i32(br != 25515592) != 0 {
		j = g
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(ap+16)))
	if I&7 == 3 {
		j = g
		goto b
	}
	if I&224 == 0 {
		goto aU
	}
	if uint32(base.I32_wrap_i64(I)) <= 24641535 {
		goto aV
	}
	bs = 0
aW:
	j = bs
	goto b
aP:
	j = 2
	goto b
aQ:
	if w&8 == 0 {
		j = g
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dE != 197 {
		goto aR
	}
	j = g
	goto b
aS:
	bq = an + ao<<3 + 16
	goto aT
aU:
	j = 3
	goto b
aV:
	bs = 4
	goto aW
ao:
	bv = l + s<<3 + 16
	goto ap
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if by == l {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if d5&64 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d6 = Fn4764(m, c, at)
	a = m.M
	b = m.StepsLeft
	au = by
	av = d6
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	Fn4701(m, c, av, d7)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bz = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	m.StepsLeft = b - 1
	ea = Fn4764(m, c, av)
	a = m.M
	b = m.StepsLeft
	if bz != l {
		au = bz
		av = ea
		goto aX
	}
m:
	m.StepsLeft = b - 1
	bA = Fn4738(m, c, l)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4701(m, c, bA, eb)
	a = m.M
	b = m.StepsLeft
	aw = bA
	goto ar
as:
	m.StepsLeft = b - 1
	ee = Fn11175(m, c, aw, s<<3+16, 87)
	a = m.M
	b = m.StepsLeft
	bC = ee
	goto at
au:
	m.StepsLeft = b - 1
	Fn4827(m, c, F, t, base.I32_wrap_i64(K))
	a = m.M
	b = m.StepsLeft
	goto av
aY:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = eq
	goto ay
aw:
	m.StepsLeft = b - 1
	ek = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto aY
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = el
	goto ax
aZ:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ew)
	goto aB
az:
	m.StepsLeft = b - 1
	es = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto aZ
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = et
	goto aA
a0:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = eE
	goto aE
aC:
	m.StepsLeft = b - 1
	ez = Fn1773(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto a0
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = eA
	goto aD
a1:
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = eM
	goto aH
aF:
	m.StepsLeft = b - 1
	eG = Fn1773(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto a1
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = eH
	goto aG
a2:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = eU
	goto aK
aI:
	m.StepsLeft = b - 1
	eO = Fn1773(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		goto a2
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = eP
	goto aJ
a3:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(e1)
	goto aN
aL:
	m.StepsLeft = b - 1
	eW = Fn1773(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if eW == 0 {
		goto a3
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = eX
	goto aM
I:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bX = *(*int64)(unsafe.Add(a, uint32(bV)+72))
	*(*int64)(unsafe.Add(a, uint32(bV)+72)) = -523986010112
	m.StepsLeft = b
	return bX
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, at, e, f, g, cI, cJ, h, a7, p, K, cK, au, a8, cL, a9 int32
	var ba, cM, bb, B, cN, av, bc, bd, cO, cP, be, cQ, S, cR, T, q int32
	var U, bf, cS, cT, bg, cU, cV, bh, bi, bj, bk, cW, bl, C, cX, r int32
	var L, cY, aw, bm, cZ, bn, bo, c0, bp, D, c1, ax, bq, br, c2, c3 int32
	var bs, c4, V, c5, W, s, X, bt, c6, c7, bu, c8, c9, bv, bw, bx int32
	var by, da, bz, E, db, i, dc, t, N, dd, ay, bA, de, bB, bC, df int32
	var bD, F, dg, az, bE, bF, dh, di, bG, dj, Y, u, Z, bH, dk, bI int32
	var dl, dm, bJ, bK, bL, bM, dn, d, bN, aA, aB, do, dp, bO, dq, bP int32
	var bQ, aa, dr, ab, bR, aC, ds, O, dt, ac, du, dv, ad, aD, aE, aF int32
	var dw, dx, aG, P, ae, af, aH, dy, dz, dA, ag, bS, ah, bT, dB, bU int32
	var bV, bW, dC, dD, bX, dE, dF, j, bY, dG, dH, dI, dJ, dK, aI, bZ int32
	var dL, dM, dN, aJ, dO, dP, aK, b0, b1, dQ, c, b2, v, Q, dR, aL int32
	var b3, dS, b4, b5, dT, b6, G, dU, aM, b7, b8, dV, dW, b9, dX, ai int32
	var w, aj, ca, dY, cb, dZ, d0, cc, cd, ce, cf, d1, k, d2, cg, x int32
	var R, d3, aN, ch, d4, ci, cj, d5, ck, H, d6, aO, cl, cm, d7, d8 int32
	var cn, d9, ak, y, al, co, ea, cp, eb, ec, cq, cr, cs, ct, ed, l int32
	var ee, cu, am, n, an, aP, I, aQ, ef, cv, eg, aR, eh, aS, cw, aT int32
	var ei, aU, cx, J, aV, ej, cy, ek, aW, el, aX, cz, aY, em, aZ, cA int32
	var z, a0, en, cB, eo, ep, cC, eq, ao, cD, a1, ap, a2, a3, er, cE int32
	var es, cF, aq, a4, cG, ar, a5, a6, et, cH, o, A int32
	_, _ = dF, dO
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if e == 0 {
		o = as
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if f == 0 {
		A = at
		goto b
	}
	g = e + f
	if 1073741822 < uint32(g) {
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if cI&4 == 0 {
		goto r
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if cJ&4 == 0 {
		goto r
	}
	if 25 <= uint32(g) {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1312)))
	if uint32(g) <= 8 {
		goto y
	}
	if a7 != 0 {
		goto z
	}
	c5 = 43
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = *(*int32)(unsafe.Add(a, uint32(W+172)+392))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if uint32(X) < uint32(bt) {
		goto A
	}
	if X == 0 {
		goto B
	}
	bu = s + bt
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(c8)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+2)))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(c9)
C:
	bv = s + X
	if bv != 0 {
		by = bv
		goto D
	}
B:
	bw = 0
	m.StepsLeft = b - 1
	bx = Fn3394(m, W+208, c5, 1)
	a = m.M
	b = m.StepsLeft
	if bx == bw {
		bz = bw
		goto E
	}
	by = bx
D:
	da = *(*int32)(unsafe.Add(a, uint32(W)+1736))
	*(*int32)(unsafe.Add(a, uint32(W)+1736)) = da + 1
	bz = by
E:
	E = bz
f:
	if E == 0 {
		goto c
	}
	db = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(db))
	am = E
F:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = g
	n = am
	an = am + 8
	aP = 1
	I = 0
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ef&16 != 0 {
		J = aQ
		goto u
	}
	m.StepsLeft = b - 1
	cv = Fn5955(m, aQ, l0)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		J = cv
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if eg < 2 {
		o = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aR = l0 + 1104
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aR == eh {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aT = l0 + 1128
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aT != ei {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aU + 3816
	cx = *(*int32)(unsafe.Add(a, uint32(aU)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cx
	*(*int32)(unsafe.Add(a, uint32(cx))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+3820)) = aT
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return A
a:
	m.StepsLeft = b
	return o
I:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1312)))
	if uint32(g) <= 4 {
		goto J
	}
	if b2 != 0 {
		goto K
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+564))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if uint32(al) < uint32(co) {
		goto L
	}
	if al == 0 {
		goto M
	}
	cp = y + co
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(eb)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+2)))
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(ec)
N:
	cq = y + al
	if cq != 0 {
		ct = cq
		goto O
	}
M:
	cr = 0
	m.StepsLeft = b - 1
	cs = Fn3394(m, c+208, 43, 1)
	a = m.M
	b = m.StepsLeft
	if cs == cr {
		o = cr
		goto a
	}
	ct = cs
O:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+1736))
	*(*int32)(unsafe.Add(a, uint32(c)+1736)) = ed + 1
	l = ct
h:
	if l == 0 {
		goto c
	}
	ee = 208
	cu = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(ee))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	n = l
	an = cu
	aP = cu
	I = l + 8
	goto t
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1312)))
	if dc != 0 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+568))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if uint32(Z) < uint32(bH) {
		goto Q
	}
	if Z == 0 {
		goto R
	}
	bI = u + bH
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dl)
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+2)))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(dm)
S:
	bJ = u + Z
	if bJ != 0 {
		bM = bJ
		goto T
	}
R:
	bK = 0
	m.StepsLeft = b - 1
	bL = Fn3394(m, i+208, 44, 1)
	a = m.M
	b = m.StepsLeft
	if bL == bK {
		o = bK
		goto a
	}
	bM = bL
T:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+1736))
	*(*int32)(unsafe.Add(a, uint32(i)+1736)) = dn + 1
	d = bM
i:
	bN = 0
	if d == bN {
		o = bN
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if do&4 != 0 {
		goto U
	}
	bO = 0
V:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bO))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	dq = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dq != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aB&-1048576)))
	if bP == 0 {
		goto W
	}
	aa = bP
X:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+240))
	if d == dr {
		goto d
	}
	ab = d & -4096
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bR == 25952916 {
		goto Y
	}
	b0 = bR
Z:
	b1 = b0 + int32(uint32(d)>>6)&60
	dQ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = int32(int64(dQ) | int64(int32(1)<<(uint(int32(uint32(d)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(aa)+240)) = d
d:
	o = d
	goto a
r:
	if uint32(g) < 13 {
		goto I
	}
	goto s
y:
	if a7 != 0 {
		goto aa
	}
	cR = 44
	T = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = *(*int32)(unsafe.Add(a, uint32(T+176)+392))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if uint32(U) < uint32(bf) {
		goto ab
	}
	if U == 0 {
		goto ac
	}
	bg = q + bf
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cU)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+2)))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(cV)
ad:
	bh = q + U
	if bh != 0 {
		bk = bh
		goto ae
	}
ac:
	bi = 0
	m.StepsLeft = b - 1
	bj = Fn3394(m, T+208, cR, 1)
	a = m.M
	b = m.StepsLeft
	if bj == bi {
		bl = bi
		goto af
	}
	bk = bj
ae:
	cW = *(*int32)(unsafe.Add(a, uint32(T)+1736))
	*(*int32)(unsafe.Add(a, uint32(T)+1736)) = cW + 1
	bl = bk
af:
	C = bl
j:
	if C == 0 {
		goto c
	}
	cX = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(cX))
	am = C
	goto F
aa:
	p = h + 1448
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = au + 24
	if uint32(a8) <= uint32(cK) {
		goto ag
	}
	bb = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cN = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if cN != 99 {
		S = bb
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	bc = av + 8
	bd = av + 24
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cO) < uint32(bd) {
		S = bb
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	*(*int32)(unsafe.Add(a, uint32(av))) = 2 | p
	cP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	be = cP + 1
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = be
	if be != 200 {
		S = bc
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = p
	S = bc
k:
	C = S
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	*(*int32)(unsafe.Add(a, uint32(au))) = p | 2
	cL = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	a9 = cL + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = a9
	ba = au + 8
	if a9 != 200 {
		C = ba
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = cM
	*(*int32)(unsafe.Add(a, uint32(K)+156)) = p
	C = ba
	goto j
ab:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	cT = U + cS
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cT)
	goto ad
z:
	r = h + 1448
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	bm = aw + 40
	if uint32(bm) <= uint32(cY) {
		goto ah
	}
	bp = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	c1 = Fn3680(m, D)
	a = m.M
	b = m.StepsLeft
	if c1 != 99 {
		V = bp
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = ax + 8
	br = ax + 40
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(c2) < uint32(br) {
		V = bp
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2 | r
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bs = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bs
	if bs != 200 {
		V = bq
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = r
	V = bq
l:
	E = V
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	*(*int32)(unsafe.Add(a, uint32(aw))) = r | 2
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	bn = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = bn
	bo = aw + 8
	if bn != 200 {
		E = bo
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(L)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = c0
	*(*int32)(unsafe.Add(a, uint32(L)+156)) = r
	E = bo
	goto f
A:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	c7 = X + c6
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(c7)
	goto C
P:
	t = i + 1448
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	bA = ay + 24
	if uint32(bA) <= uint32(dd) {
		goto ai
	}
	bD = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dg = Fn3680(m, F)
	a = m.M
	b = m.StepsLeft
	if dg != 99 {
		Y = bD
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	bE = az + 8
	bF = az + 24
	dh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(dh) < uint32(bF) {
		Y = bD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	*(*int32)(unsafe.Add(a, uint32(az))) = 2 | t
	di = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bG = di + 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bG
	if bG != 200 {
		Y = bE
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = t
	Y = bE
m:
	d = Y
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	*(*int32)(unsafe.Add(a, uint32(ay))) = t | 2
	de = *(*int32)(unsafe.Add(a, uint32(i)+1464))
	bB = de + 1
	*(*int32)(unsafe.Add(a, uint32(i)+1464)) = bB
	bC = ay + 8
	if bB != 200 {
		d = bC
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1456)) = df
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = t
	d = bC
	goto i
Q:
	dk = Z + 16
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dk)
	goto S
U:
	dp = *(*int32)(unsafe.Add(a, uint32(aA)))
	bO = dp & 1024
	goto V
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA&-1048576)))
	if bQ == 0 {
		goto d
	}
	aa = bQ
	goto X
Y:
	aC = aa + 232
	ds = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)+32))
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	if dt == 0 {
		goto aj
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aC)))
	du = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(du) <= 71 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aE = (0-aD)&7 + aD
	aF = aE + 72
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(dw) < uint32(aF))|base.B2i32(uint32(aF) < uint32(aD)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aF
	if aE != 0 {
		P = aE
		goto al
	}
v:
	m.StepsLeft = b - 1
	dx = Fn2611(m, ac, 72)
	a = m.M
	b = m.StepsLeft
	aG = dx
am:
	if aG == 0 {
		goto an
	}
	P = aG
al:
	*(*int32)(unsafe.Add(a, uint32(P))) = ab
	base.MemoryFill(m, P+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = P
	ae = *(*int32)(unsafe.Add(a, uint32(aC)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af != 0 {
		goto ao
	}
ap:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dz == 0 {
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = dA
w:
	bS = 0
	if ag != 0 {
		goto aq
	}
	bW = bS
ar:
	dC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if uint32(bW) < uint32(dC) {
		goto e
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[28]))))
	if dD == 0 {
		goto as
	}
at:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+144))
	dG = *(*int32)(unsafe.Add(a, uint32(bY)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+968))
	if dH == 3 {
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)+204))
	if dI != 99 {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = dK - 1
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(bZ) <= uint32(aI) {
		goto au
	}
	dL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+aI<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(j))) = dM - -1048576
	dN = *(*int32)(unsafe.Add(a, uint32(bY)))
	aJ = *(*int32)(unsafe.Add(a, uint32(dN)+68))
	dO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aJ)+1260)), base.Ui32(int32(1))))
	dP = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aJ)+1276)), uint32(dP))
	m.StepsLeft = b - 1
	Fn7353(m, aJ)
	a = m.M
	b = m.StepsLeft
e:
	aK = P
av:
	if aK == 0 {
		goto d
	}
	b0 = aK
	goto Z
aj:
	aK = 0
	goto av
au:
	m.StepsLeft = b - 1
	Fn10874(m, aI, bZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	dv = Fn2612(m, ac, 72)
	a = m.M
	b = m.StepsLeft
	aG = dv
	goto am
ao:
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aH != af {
		ag = aH
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if dy != af+16 {
		ag = aH
		goto w
	}
	goto ap
aq:
	ah = ag
	bT = bS
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bU = dB + (bT - ah) - 16
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bV != 0 {
		ah = bV
		bT = bU
		goto aw
	}
	bW = bU
	goto ar
as:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[28]))) = uint8(bX)
	dE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	dF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dE)+2284)), base.Ui32(bX)))
	goto at
J:
	if b2 != 0 {
		goto ax
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+568))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if uint32(aj) < uint32(ca) {
		goto ay
	}
	if aj == 0 {
		goto az
	}
	cb = w + ca
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dZ)
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+2)))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(d0)
aA:
	cc = w + aj
	if cc != 0 {
		cf = cc
		goto aB
	}
az:
	cd = 0
	m.StepsLeft = b - 1
	ce = Fn3394(m, c+208, 44, 1)
	a = m.M
	b = m.StepsLeft
	if ce == cd {
		o = cd
		goto a
	}
	cf = ce
aB:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+1736))
	*(*int32)(unsafe.Add(a, uint32(c)+1736)) = d1 + 1
	k = cf
n:
	if k == 0 {
		goto c
	}
	d2 = 80
	cg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(d2))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	n = k
	an = cg
	aP = cg
	I = k + 8
	goto t
ax:
	v = c + 1448
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = aL + 24
	if uint32(b3) <= uint32(dR) {
		goto aC
	}
	b6 = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dU = Fn3680(m, G)
	a = m.M
	b = m.StepsLeft
	if dU != 99 {
		ai = b6
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	b7 = aM + 8
	b8 = aM + 24
	dV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(dV) < uint32(b8) {
		ai = b6
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	*(*int32)(unsafe.Add(a, uint32(aM))) = 2 | v
	dW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b9 = dW + 1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b9
	if b9 != 200 {
		ai = b7
		goto o
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = v
	ai = b7
o:
	k = ai
	goto n
aC:
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	*(*int32)(unsafe.Add(a, uint32(aL))) = v | 2
	dS = *(*int32)(unsafe.Add(a, uint32(c)+1464))
	b4 = dS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1464)) = b4
	b5 = aL + 8
	if b4 != 200 {
		k = b5
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = dT
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = v
	k = b5
	goto n
ay:
	dY = aj + 16
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dY)
	goto aA
K:
	x = c + 1448
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	ch = aN + 40
	if uint32(ch) <= uint32(d3) {
		goto aD
	}
	ck = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	d6 = Fn3680(m, H)
	a = m.M
	b = m.StepsLeft
	if d6 != 99 {
		ak = ck
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	cl = aO + 8
	cm = aO + 40
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(d7) < uint32(cm) {
		ak = ck
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	*(*int32)(unsafe.Add(a, uint32(aO))) = 2 | x
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cn = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cn
	if cn != 200 {
		ak = cl
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(H)+156))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = x
	ak = cl
p:
	l = ak
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	*(*int32)(unsafe.Add(a, uint32(aN))) = x | 2
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+1464))
	ci = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1464)) = ci
	cj = aN + 8
	if ci != 200 {
		l = cj
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = d5
	*(*int32)(unsafe.Add(a, uint32(R)+156)) = x
	l = cj
	goto h
L:
	ea = al + 32
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ea)
	goto N
u:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ej&16 != 0 {
		z = aV
		goto x
	}
	m.StepsLeft = b - 1
	cy = Fn5955(m, aV, l0)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		z = cy
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ek < 2 {
		o = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aW = l0 + 1104
	el = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aW == el {
		goto aE
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aY = l0 + 1128
	em = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aY != em {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aZ + 3816
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cA
	*(*int32)(unsafe.Add(a, uint32(cA))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+3820)) = aY
	goto g
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aS + 3936
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+3940)) = aR
	goto H
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if aP != 0 {
		goto aG
	}
	eq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if a0&64 != 0 {
		goto aH
	}
	ao = eq
aI:
	if a0&1024 == 0 {
		goto aJ
	}
	if I != 0 {
		goto aK
	}
	a1 = 2
aL:
	if ao != 0 {
		goto aM
	}
	ap = 1
aN:
	if uint32(e) <= 15 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn316(m, ap, e, a1, e)
	a = m.M
	b = m.StepsLeft
q:
	es = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if cF&64 != 0 {
		goto aP
	}
	aq = es
aQ:
	a4 = I + e<<1
	if cF&1024 == 0 {
		goto aR
	}
	if aq != 0 {
		goto aS
	}
	ar = 1
aT:
	if uint32(f) <= 15 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn316(m, ar, f, a4, f)
	a = m.M
	b = m.StepsLeft
	A = n
	goto b
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aX + 3936
	cz = *(*int32)(unsafe.Add(a, uint32(aX)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cz
	*(*int32)(unsafe.Add(a, uint32(cz))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+3940)) = aW
	goto aF
aG:
	if e != 0 {
		goto aV
	}
aW:
	if f == 0 {
		A = n
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if ep&64 != 0 {
		goto aX
	}
	cC = eo
aY:
	base.MemoryCopy(m, an+e, cC, f)
	A = n
	goto b
aV:
	en = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if a0&64 != 0 {
		goto aZ
	}
	cB = en
a0:
	base.MemoryCopy(m, an, cB, e)
	goto aW
aZ:
	cB = J + 8
	goto a0
aX:
	cC = z + 8
	goto aY
aH:
	ao = J + 8
	goto aI
aJ:
	cD = e << 1
	if cD == 0 {
		goto q
	}
	base.MemoryCopy(m, I, ao, cD)
	goto q
aK:
	a1 = I
	goto aL
aM:
	ap = ao
	goto aN
aO:
	a2 = a1
	a3 = ap
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(er)
	cE = a3 + 1
	if uint32(cE) < uint32(ap+e) {
		a2 = a2 + 2
		a3 = cE
		goto a1
	}
	goto q
aP:
	aq = z + 8
	goto aQ
aR:
	cG = f << 1
	if cG == 0 {
		A = n
		goto b
	}
	base.MemoryCopy(m, a4, aq, cG)
	A = n
	goto b
aS:
	ar = aq
	goto aT
aU:
	a5 = ar
	a6 = a4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(et)
	cH = a5 + 1
	if uint32(cH) < uint32(ar+f) {
		a5 = cH
		a6 = a6 + 2
		goto a2
	}
	A = n
	goto b
}
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, fi, c, b9, d, fj, fk, fl, fm, fn, I, f, R, an, a9, ao int32
	var ba, ca, s, ap, cb, fo, cc, cd, aq, ar, fp, ce, fq, S, fr, cf int32
	var fs, cg, ch, ci, cj, A, T, ck, cl, cm, cn, as, U, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, at, cx, cy, au, cz, bb, ft, cA, bc, av int32
	var cB, cC, cD, fu, cE, B, fv, aw, fw, e, fx, cF, fy, fz, V, fA int32
	var bd, W, fB, be, cG, fC, cH, cI, fD, fE, fF, j, C, X, fG, cJ int32
	var fH, bf, cK, cL, fI, fJ, bg, fK, Y, fL, fM, fN, ax, cM, cN, fO int32
	var cO, fP, p, cP, cQ, cR, fQ, fR, fS, cS, bh, fT, cT, cU, cV, fU int32
	var fV, fW, cW, fX, cX, cY, fY, fZ, f0, f1, t, f2, f3, f4, f5, f6 int32
	var cZ, c0, f7, c1, f8, c2, bi, c3, bj, f9, ga, gb, Z, gc, bk, aa int32
	var gd, bl, c4, ge, c5, c6, gf, gg, gh, k, D, ay, gi, c7, gj, bm int32
	var bn, c8, c9, gk, gl, bo, gm, ab, gn, gp, gq, az, da, db, gr, dc int32
	var gs, q, dd, de, df, gt, gu, gv, dg, bp, gw, dh, di, dj, gx, gy int32
	var gz, dk, gA, dl, dm, gB, gC, gD, gE, u, gF, gG, gH, gI, gJ, dn int32
	var do, gK, dp, gL, dq, bq, dr, br, gM, gN, aA, ds, gO, gP, bs, aB int32
	var bt, gQ, dt, gR, gS, gT, gU, gV, gW, gX, aC, aD, gY, aE, v, g int32
	var ac, aF, bu, aG, bv, du, w, aH, dv, gZ, dw, dx, aI, aJ, g0, dy int32
	var g1, ad, g2, dz, g3, dA, dB, dC, dD, E, ae, dE, dF, dG, dH, aK int32
	var af, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aL, dR, dS, aM, dT, bw int32
	var g4, dU, bx, aN, dV, dW, dX, g5, dY, g6, g7, g8, dZ, by, d0, g9 int32
	var ha, bz, d1, d2, hb, bA, hc, x, hd, n, he, hf, d3, d4, hg, hh int32
	var hi, bB, J, hj, d5, d6, hk, d7, d8, hl, d9, ea, eb, ec, bC, hm int32
	var ed, ag, ee, hn, ef, aO, aP, ho, hp, hq, bD, eg, hr, hs, eh, bE int32
	var bF, F, ht, hu, bG, h, ah, aQ, bH, aR, bI, ei, y, aS, ej, hv int32
	var ek, el, aT, aU, hw, em, hx, ai, hy, en, hz, eo, ep, eq, er, G int32
	var aj, es, et, eu, ev, aV, ak, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var aW, eF, eG, aX, eH, bJ, hA, eI, bK, aY, eJ, eK, eL, hB, eM, hC int32
	var eN, hD, hE, hF, hG, K, hH, hI, hJ, hK, hL, bL, eO, hM, hN, bM int32
	var bN, aZ, bO, hO, eP, hP, hQ, hR, hS, hT, hU, hV, a0, a1, hW, r int32
	var a2, bP, hX, L, hY, eQ, hZ, bQ, a3, bR, a4, bS, h0, eR, N, eS int32
	var h1, eT, h2, bT, bU, h3, h4, eU, h5, h6, bV, bW, eV, h7, bX, h8 int32
	var z, h9, o, ia, ib, eW, eX, ic, id, ie, bY, O, ig, eY, eZ, ih int32
	var e0, e1, ii, e2, e3, e4, e5, e6, ij, e7, e8, bZ, al, ik, il, e9 int32
	var a5, a6, im, in, io, b0, fa, ip, iq, fb, b1, b2, H, ir, is, b3 int32
	var it, P, iu, fc, iv, b4, a7, b5, a8, b6, iw, fd, Q, fe, ix, ff int32
	var iy, b7, iz, iA, iB, iC, am, iD, iE, iF, iG, iH, b8, fg, iI, iJ int32
	var fh, iK, iL, iM, i int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fv, f2, f3, f4, f9, gF, gG, gH, gM, gP, hs, hN, h2, iq, iy, iJ
	l = 0
	fi = m.G0
	c = fi - 144
	m.G0 = c
	b9 = 1073741823
	d = l1 & b9
	if d == b9 {
		goto ac
	}
	if l1&1073741824 != 0 {
		goto ad
	}
	if l1 < 0 {
		goto ae
	}
	if l2 != 0 {
		goto af
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	*(*int32)(unsafe.Add(a, uint32(bX)+56)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bX + 56
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h8
	z = c + 96
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if uint32(d) < 13 {
		b1 = 1
		goto s
	}
	if 1073741823 <= uint32(d) {
		goto ag
	}
	if ia != 0 {
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(o)+84))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+1308)))
	if ie != 1 {
		goto d
	}
	bY = (d<<1 + 7) & -8
	if 1024 < uint32(bY) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+80))
	ig = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	eZ = eY + bY
	if uint32(ig) < uint32(eZ) {
		goto ah
	}
	e2 = eY
	e3 = eZ
ai:
	*(*int32)(unsafe.Add(a, uint32(O))) = e3
	a5 = e2
	a6 = 1
i:
	im = *(*int32)(unsafe.Add(a, uint32(z)+44))
	switch im - 2 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = d
	b1 = 1
s:
	b2 = b1
u:
	if b2 == 0 {
		am = l
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+136))
	is = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if is != 0 {
		goto al
	}
	b3 = z
am:
	it = m.G0
	P = it - 32
	m.G0 = P
	if d != 0 {
		goto an
	}
ao:
	b7 = 1
w:
	m.G0 = P + 32
	if b7 == 0 {
		am = l
		goto v
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	m.StepsLeft = b - 1
	iC = Fn5991(m, z, iA, d, iB)
	a = m.M
	b = m.StepsLeft
	am = iC
v:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25380908
	iD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	switch iF - 2 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		i = am
	}
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return i
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8488820
	m.StepsLeft = b - 1
	Fn11038(m, fk, 472, c, 1)
	a = m.M
	b = m.StepsLeft
	i = l
	goto a
ar:
	iK = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, iK, 472, c+80, 1)
	a = m.M
	b = m.StepsLeft
	iL = *(*int32)(unsafe.Add(a, uint32(l0)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, iM, 472, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto a
ad:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 2 <= uint32(fl) {
		goto as
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = I + 8
	R = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = 4
	a9 = l
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if uint32(ba) < uint32(ao) {
		goto j
	}
	if ba == ao {
		goto ar
	}
	ca = ba - ao
	if uint32(an) < uint32(ca) {
		goto au
	}
	s = ca
av:
	if s != 0 {
		goto aw
	}
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	cb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ap) < uint32(cb) {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn10874(m, ap, cb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8461987
	m.StepsLeft = b - 1
	Fn11038(m, fn, 472, c+48, 1)
	a = m.M
	b = m.StepsLeft
	i = l
	goto a
az:
	A = *(*int32)(unsafe.Add(a, uint32(I)+4))
	T = 4
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ck) <= uint32(cl) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
au:
	s = an
	goto av
aw:
	base.MemoryCopy(m, c+88+a9, ao, s)
	goto ax
aB:
	cj = an - s
	if cj != 0 {
		an = cj
		a9 = a9 + s
		goto at
	}
	goto az
aC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn10874(m, S, cf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cc = fo + ap*12
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aq) < uint32(cd) {
		goto aH
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ar) < uint32(aq) {
		goto aG
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if ar != cd+fp {
		goto aF
	}
	if uint32(ar-aq) < uint32(s) {
		goto aE
	}
	ce = s + aq
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ce
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fq + s
	if ce != ar {
		goto x
	}
	S = ap + 1
	fr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(fr) <= uint32(S) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	cf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cf) <= uint32(S) {
		goto aD
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cg = fs + S*12
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ch + ci
	if ci == 0 {
		goto aC
	}
x:
	goto aB
aI:
	B = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if B != 0 {
		goto aJ
	}
aK:
	aw = B + 8
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(fw)))
	if l2 != 0 {
		goto aL
	}
	cF = e + 56
	if l1 < 0 {
		goto aM
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ga
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 108
	Z = *(*int32)(unsafe.Add(a, uint32(e)+84))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1312)))
	if uint32(gb) < uint32(gc) {
		goto aN
	}
	m.StepsLeft = b - 1
	gh = Fn3396(m, e, 44)
	a = m.M
	b = m.StepsLeft
	k = gh
k:
	if k != 0 {
		goto aO
	}
aP:
	if k == 0 {
		goto aQ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if gl != 0 {
		goto aR
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+84))
	gF = 48
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	gH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(u)+48)), base.Ui32(gE<<1)))
	gI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if uint32(gI) < uint32(gJ) {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	do = u + 60
	gK = *(*int32)(unsafe.Add(a, uint32(dn)+968))
	if gK != 0 {
		goto b
	}
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+48)))))
	gL = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if dq == -1 {
		goto aS
	}
	bq = dq
aT:
	if uint32(dp) < uint32(bq) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, dn+832, u, 5, dp, bq)
	a = m.M
	b = m.StepsLeft
b:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(dr)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	br = k
y:
	m.StepsLeft = b - 1
	gM = Fn11097(m, c+96, 8589934592, 25380908)
	a = m.M
	b = m.StepsLeft
	i = br
	goto a
aU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cm = cl - ck
	if uint32(T) <= uint32(cm) {
		goto aV
	}
	cn = *(*int32)(unsafe.Add(a, uint32(A)+28))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cn-as) < uint32(T) {
		goto f
	}
	U = T + as
	co = cn - U
	if uint32(T-cm) < uint32(co) {
		goto aW
	}
	cw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	at = cw - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(at) < uint32(cx) {
		goto aX
	}
	cC = cx
	cD = at
aY:
	m.StepsLeft = b - 1
	Fn10874(m, cD, cC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto aI
z:
	goto f
aV:
	m.StepsLeft = b - 1
	Fn2398(m, f, A, T)
	a = m.M
	b = m.StepsLeft
	goto z
aW:
	if uint32(U) <= uint32(as) {
		goto f
	}
	cp = as
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(cr) < uint32(cq) {
		goto aU
	}
	cs = cr - cq
	ct = U - cp
	if uint32(cs) < uint32(ct) {
		goto a0
	}
	cu = ct
a1:
	m.StepsLeft = b - 1
	Fn2398(m, f, A, cu)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cv) < uint32(U) {
		cp = cv
		goto aZ
	}
	goto f
a0:
	cu = cs
	goto a1
a2:
	fu = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	cE = fu + bc
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cE - au
	goto z
aX:
	cy = 12
	au = co
	cz = at
	bb = cw*cy - cy
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cA = ft + bb
	bc = *(*int32)(unsafe.Add(a, uint32(cA+4)))
	if uint32(au) <= uint32(bc) {
		goto a2
	}
	av = cz - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(av) < uint32(cB) {
		au = au - bc
		cz = av
		bb = bb - 12
		goto a3
	}
	cC = cB
	cD = av
	goto aY
aJ:
	fv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(int32(1))))
	goto aK
A:
	if B == 0 {
		i = aA
		goto a
	}
	ds = 1
	gO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(ds)))
	if gO != ds {
		i = aA
		goto a
	}
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	i = aA
	goto a
a4:
	m.StepsLeft = b - 1
	gN = Fn6721(m, e, aw, d)
	a = m.M
	b = m.StepsLeft
	aA = gN
	goto A
aL:
	if 0 <= l1 {
		goto a4
	}
	m.StepsLeft = b - 1
	fx = Fn6720(m, e, aw, d)
	a = m.M
	b = m.StepsLeft
	aA = fx
	goto A
aM:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 108
	V = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1312)))
	if uint32(fz) < uint32(fA) {
		goto a5
	}
	m.StepsLeft = b - 1
	fF = Fn3396(m, e, 44)
	a = m.M
	b = m.StepsLeft
	j = fF
l:
	if j != 0 {
		goto a6
	}
a7:
	if j == 0 {
		goto a8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if fJ != 0 {
		goto a9
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+84))
	f2 = 48
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	f4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(f1)))
	f5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(f5) < uint32(f6) {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	c0 = t + 60
	f7 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if f7 != 0 {
		goto c
	}
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+48)))))
	f8 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if c2 == -1 {
		goto ba
	}
	bi = c2
bb:
	if uint32(c1) < uint32(bi) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3485(m, cZ+832, t, 5, c1, bi)
	a = m.M
	b = m.StepsLeft
c:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	bj = j
B:
	m.StepsLeft = b - 1
	f9 = Fn11097(m, c+96, 4294967296, 25380888)
	a = m.M
	b = m.StepsLeft
	i = bj
	goto a
a5:
	bd = V + 1448
	W = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	cG = be + 24
	if !(uint32(cG) <= uint32(fB)) {
		m.StepsLeft = b - 1
		fE = Fn3395(m, e, 2, 44, 16, bd)
		a = m.M
		b = m.StepsLeft
		j = fE
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | 2
	fC = *(*int32)(unsafe.Add(a, uint32(V)+1464))
	cH = fC + 1
	*(*int32)(unsafe.Add(a, uint32(V)+1464)) = cH
	cI = be + 8
	if cH != 200 {
		j = cI
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(W)+156))
	*(*int32)(unsafe.Add(a, uint32(V)+1456)) = fD
	*(*int32)(unsafe.Add(a, uint32(W)+156)) = bd
	j = cI
	goto l
bc:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	C = *(*int32)(unsafe.Add(a, uint32(c+92)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	fG = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fG|base.B2i32(cJ != 1) == 0 {
		goto bd
	}
	if cJ == 3 {
		goto be
	}
	cK = 1040
bf:
	cL = cK
bg:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(cL))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	fI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fI
	goto a7
bd:
	fH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	bf = Fn1061(m, X)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto bc
	}
	if X != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	cL = 1040
	goto bg
bh:
	base.MemoryCopy(m, bf, fH, X)
	goto bi
be:
	cK = 5136
	goto bf
a8:
	bj = 0
	goto B
a9:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fK = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	switch fK - 2 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
		goto c
	}
C:
	fY = 1040
	fZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(fY))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, e)
	a = m.M
	b = m.StepsLeft
	bj = fZ
	goto B
bk:
	p = *(*int32)(unsafe.Add(a, uint32(e)+80))
	cP = p + 868
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+872))
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+876))
	if cR == fQ {
		goto bl
	}
	cS = cR
bm:
	bh = cS + 1
	*(*int32)(unsafe.Add(a, uint32(p)+872)) = bh
	if bh != 0 {
		goto bn
	}
	cX = 0
	m.StepsLeft = b - 1
	Fn10874(m, cX, cX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fL = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bg)))
	fN = m.G0
	ax = fN - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = fL
	cM = ax + 12
	m.StepsLeft = b - 1
	cN = Fn3682(m, Y+40, cM, cM)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	cO = fO + fM
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = cO
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	if uint32(cO) <= uint32(fP<<3) {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3683(m, Y)
	a = m.M
	b = m.StepsLeft
D:
	m.G0 = ax + 16
	if cN == 0 {
		goto C
	}
	goto c
E:
	if cY != 0 {
		goto c
	}
	goto C
bl:
	m.StepsLeft = b - 1
	fR = Fn2418(m, cP, 1)
	a = m.M
	b = m.StepsLeft
	if fR != 0 {
		fS = *(*int32)(unsafe.Add(a, uint32(p)+872))
		cS = fS
		goto bm
	}
	cY = 0
	goto E
bn:
	fT = *(*int32)(unsafe.Add(a, uint32(cP)))
	cT = fT + bh<<3
	cU = 8
	cV = cQ - cU
	*(*int32)(unsafe.Add(a, uint32(cT-4))) = cV
	*(*int32)(unsafe.Add(a, uint32(cT-cU))) = j
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	if 1 < uint32(fU) {
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cQ-4)))
	fW = *(*int32)(unsafe.Add(a, uint32(p)+64))
	cW = fV + fW + 8
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = cW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if uint32(cW) <= uint32(fX<<3) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3683(m, p)
	a = m.M
	b = m.StepsLeft
F:
	cY = 1
	goto E
ba:
	bi = f8
	goto bb
aN:
	bk = Z + 1448
	aa = *(*int32)(unsafe.Add(a, uint32(e)+80))
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	c4 = bl + 24
	if !(uint32(c4) <= uint32(gd)) {
		m.StepsLeft = b - 1
		gg = Fn3395(m, e, 2, 44, 16, bk)
		a = m.M
		b = m.StepsLeft
		k = gg
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk | 2
	ge = *(*int32)(unsafe.Add(a, uint32(Z)+1464))
	c5 = ge + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+1464)) = c5
	c6 = bl + 8
	if c5 != 200 {
		k = c6
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	*(*int32)(unsafe.Add(a, uint32(Z)+1456)) = gf
	*(*int32)(unsafe.Add(a, uint32(aa)+156)) = bk
	k = c6
	goto k
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	D = *(*int32)(unsafe.Add(a, uint32(c+92)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	gi = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gi|base.B2i32(c7 != 1) == 0 {
		goto bo
	}
	if c7 == 3 {
		goto bp
	}
	c8 = 16
bq:
	c9 = c8
br:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(c9))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay
	gk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gk
	goto aP
bo:
	if ay < 0 {
		goto G
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bm = ay << 1
	m.StepsLeft = b - 1
	bn = Fn1061(m, bm)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto G
	}
	if bm != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	c9 = 16
	goto br
bs:
	base.MemoryCopy(m, bn, gj, bm)
	goto bt
bp:
	c8 = 4112
	goto bq
aQ:
	br = 0
	goto y
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	switch gm - 2 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
		goto b
	}
H:
	gB = 1040
	gC = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(gB))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, e)
	a = m.M
	b = m.StepsLeft
	br = gC
	goto y
bv:
	q = *(*int32)(unsafe.Add(a, uint32(e)+80))
	dd = q + 868
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	df = *(*int32)(unsafe.Add(a, uint32(q)+872))
	gt = *(*int32)(unsafe.Add(a, uint32(q)+876))
	if df == gt {
		goto bw
	}
	dg = df
bx:
	bp = dg + 1
	*(*int32)(unsafe.Add(a, uint32(q)+872)) = bp
	if bp != 0 {
		goto by
	}
	dl = 0
	m.StepsLeft = b - 1
	Fn10874(m, dl, dl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+80))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(bo)))
	gq = m.G0
	az = gq - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = gn
	da = az + 12
	m.StepsLeft = b - 1
	db = Fn3682(m, ab+40, da, da)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto I
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	dc = gr + gp<<1
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = dc
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+148))
	if uint32(dc) <= uint32(gs<<3) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3683(m, ab)
	a = m.M
	b = m.StepsLeft
I:
	m.G0 = az + 16
	if db == 0 {
		goto H
	}
	goto b
J:
	if dm != 0 {
		goto b
	}
	goto H
bw:
	m.StepsLeft = b - 1
	gu = Fn2418(m, dd, 1)
	a = m.M
	b = m.StepsLeft
	if gu != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(q)+872))
		dg = gv
		goto bx
	}
	dm = 0
	goto J
by:
	gw = *(*int32)(unsafe.Add(a, uint32(dd)))
	dh = gw + bp<<3
	di = 8
	dj = de - di
	*(*int32)(unsafe.Add(a, uint32(dh-4))) = dj
	*(*int32)(unsafe.Add(a, uint32(dh-di))) = k
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dj)))))
	if 1 < uint32(gx) {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(de-4)))
	gz = *(*int32)(unsafe.Add(a, uint32(q)+64))
	dk = gy + gz + 8
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = dk
	gA = *(*int32)(unsafe.Add(a, uint32(q)+148))
	if uint32(dk) <= uint32(gA<<3) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn3683(m, q)
	a = m.M
	b = m.StepsLeft
K:
	dm = 1
	goto J
aS:
	bq = gL
	goto aT
ae:
	if l2 != 0 {
		goto bz
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	*(*int32)(unsafe.Add(a, uint32(bA)+56)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bA + 56
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hc
	x = c + 96
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if uint32(d) < 25 {
		bE = 1
		goto L
	}
	if 1073741823 <= uint32(d) {
		goto bA
	}
	if he != 0 {
		goto e
	}
	hh = *(*int32)(unsafe.Add(a, uint32(n)+84))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+1308)))
	if hi != 1 {
		goto e
	}
	bB = (d + 7) & 2147483640
	if 1024 < uint32(bB) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+80))
	hj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)))
	d6 = d5 + bB
	if uint32(hj) < uint32(d6) {
		goto bB
	}
	d9 = d5
	ea = d6
bC:
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	aO = d9
	aP = 1
m:
	ho = *(*int32)(unsafe.Add(a, uint32(x)+44))
	switch ho - 2 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = aP
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = d
	bE = 1
L:
	bF = bE
N:
	if bF == 0 {
		K = l
		goto O
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto bF
	}
	eN = F
bG:
	hD = *(*int32)(unsafe.Add(a, uint32(eN)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	m.StepsLeft = b - 1
	hF = Fn5990(m, x, hD, d, hE)
	a = m.M
	b = m.StepsLeft
	K = hF
O:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25380888
	hH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	switch hJ - 2 {
	case 0:
		goto bH
	case 1:
		goto bI
	default:
		i = K
		goto a
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 25 <= uint32(d) {
		goto bJ
	}
	if d == 0 {
		dZ = aB
		by = l
		goto P
	}
	aE = c + 96
	v = bs
Q:
	g = v + 8
	ac = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = d
	bu = l
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if uint32(bv) < uint32(aG) {
		goto j
	}
	if bv == aG {
		goto bL
	}
	du = bv - aG
	if uint32(aF) < uint32(du) {
		goto bM
	}
	w = du
bN:
	if w != 0 {
		goto bO
	}
bP:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	dv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(aH) < uint32(dv) {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn10874(m, aH, dv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d2
	if d1 == d2 {
		i = bz
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	i = bz
	goto a
bL:
	if d != 0 {
		goto bR
	}
bS:
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, ha, 472, c+16, 1)
	a = m.M
	b = m.StepsLeft
	bz = 0
	goto R
P:
	if by != 0 {
		goto bT
	}
	d0 = c + 96
bU:
	m.StepsLeft = b - 1
	g9 = Fn6720(m, dZ, d0, d)
	a = m.M
	b = m.StepsLeft
	bz = g9
	goto R
bJ:
	m.StepsLeft = b - 1
	bt = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto bV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	dt = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR+172)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+112))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+968))
	if gU != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3511(m, gQ+832)
	a = m.M
	b = m.StepsLeft
	switch dt {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bt
	aE = bt
	v = bs
	goto Q
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aD
	if aD == 0 {
		i = l
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = aD
	v = gY
	goto Q
S:
	goto bZ
n:
	aD = 0
	goto S
o:
	if aC != 0 {
		aD = aC
		goto S
	}
	if aB == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn6684(m, aB)
	a = m.M
	b = m.StepsLeft
	goto n
bW:
	m.StepsLeft = b - 1
	gX = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	aC = gX
	goto o
bY:
	m.StepsLeft = b - 1
	gW = Fn1064(m, dt, d)
	a = m.M
	b = m.StepsLeft
	aC = gW
	goto o
bX:
	m.StepsLeft = b - 1
	gV = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aC = gV
	goto o
b0:
	E = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ae = (0 - l1) & 7
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dE) <= uint32(dF) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	w = aF
	goto bN
bO:
	base.MemoryCopy(m, aE+bu, aG, w)
	goto bP
b2:
	dD = aF - w
	if dD != 0 {
		aF = dD
		bu = bu + w
		goto bK
	}
	goto b0
b3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	Fn10874(m, ad, dz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dw = gZ + aH*12
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aI) < uint32(dx) {
		goto b8
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aJ) < uint32(aI) {
		goto b7
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if aJ != dx+g0 {
		goto b6
	}
	if uint32(aJ-aI) < uint32(w) {
		goto b5
	}
	dy = w + aI
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dy
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g1 + w
	if dy != aJ {
		goto T
	}
	ad = aH + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(g2) <= uint32(ad) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	dz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dz) <= uint32(ad) {
		goto b4
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dA = g3 + ad*12
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dB + dC
	if dC == 0 {
		goto b3
	}
T:
	goto b2
b9:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dZ = g7
	by = g8
	goto P
ca:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	dG = dF - dE
	if uint32(ae) <= uint32(dG) {
		goto cb
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(dH-aK) < uint32(ae) {
		goto g
	}
	af = ae + aK
	dI = dH - af
	if uint32(ae-dG) < uint32(dI) {
		goto cc
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aL = dQ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	dR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(aL) < uint32(dR) {
		goto cd
	}
	dW = dR
	dX = aL
ce:
	m.StepsLeft = b - 1
	Fn10874(m, dX, dW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto b9
U:
	goto g
cb:
	m.StepsLeft = b - 1
	Fn2398(m, g, E, ae)
	a = m.M
	b = m.StepsLeft
	goto U
cc:
	if uint32(af) <= uint32(aK) {
		goto g
	}
	dJ = aK
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dL) < uint32(dK) {
		goto ca
	}
	dM = dL - dK
	dN = af - dJ
	if uint32(dM) < uint32(dN) {
		goto cg
	}
	dO = dN
ch:
	m.StepsLeft = b - 1
	Fn2398(m, g, E, dO)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(dP) < uint32(af) {
		dJ = dP
		goto cf
	}
	goto g
cg:
	dO = dM
	goto ch
ci:
	g5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	dY = g5 + bx
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dY - aM
	goto U
cd:
	dS = 12
	aM = dI
	dT = aL
	bw = dQ*dS - dS
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = g4 + bw
	bx = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	if uint32(aM) <= uint32(bx) {
		goto ci
	}
	aN = dT - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	dV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(aN) < uint32(dV) {
		aM = aM - bx
		dT = aN
		bw = bw - 12
		goto cj
	}
	dW = dV
	dX = aN
	goto ce
bT:
	d0 = by
	goto bU
bR:
	base.MemoryFill(m, aE, int32(0), d)
	goto bS
bA:
	hf = *(*int32)(unsafe.Add(a, uint32(n)+160))
	d3 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = hf + d3
	d4 = 0
	m.StepsLeft = b - 1
	Fn1069(m, n, 129, d4)
	a = m.M
	b = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(n)+160))
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = hg - d3
	bF = d4
	goto N
e:
	if uint32(d) <= 513 {
		goto ck
	}
	m.StepsLeft = b - 1
	ag = Fn1061(m, d+9)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	ee = 1
	hn = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag))), uint32(ee))
	ef = ag + 8
	*(*uint8)(unsafe.Add(a, uint32(ef+d))) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = d + ee
	aO = ef
	aP = 3
	goto m
bB:
	m.StepsLeft = b - 1
	hk = Fn3680(m, J)
	a = m.M
	b = m.StepsLeft
	if hk != 99 {
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	d8 = d7 + bB
	hl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(hl) < uint32(d8) {
		goto e
	}
	d9 = d7
	ea = d8
	goto bC
ck:
	eb = 2
	m.StepsLeft = b - 1
	ec = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		aO = ec
		aP = eb
		goto m
	}
	bC = 0
	hm = *(*int32)(unsafe.Add(a, uint32(n)+112))
	m.StepsLeft = b - 1
	ed = Fn5610(m, hm, bC, d, bC, n)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		aO = ed
		aP = eb
		goto m
	}
	bE = bC
	goto L
cl:
	m.StepsLeft = b - 1
	Fn6684(m, n)
	a = m.M
	b = m.StepsLeft
	bF = 0
	goto N
V:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto M
bE:
	hq = *(*int32)(unsafe.Add(a, uint32(x)+40))
	bD = hq - 8
	eg = 1
	hr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bD))), base.Ui32(eg)))
	if hr != eg {
		goto M
	}
	hs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)))))
	eh = bD
	goto V
bD:
	hp = *(*int32)(unsafe.Add(a, uint32(x)+40))
	eh = hp
	goto V
cm:
	if d != 0 {
		goto cn
	}
co:
	hG = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, hG, 472, c+32, 1)
	a = m.M
	b = m.StepsLeft
	K = 0
	goto O
bF:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if hu != 0 {
		goto cp
	}
	bG = x
cq:
	h = F + 8
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aQ = d
	bH = l
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(bI) < uint32(aR) {
		goto j
	}
	if bI == aR {
		goto cm
	}
	ei = bI - aR
	if uint32(aQ) < uint32(ei) {
		goto cs
	}
	y = ei
ct:
	if y != 0 {
		goto cu
	}
cv:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	ej = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(aS) < uint32(ej) {
		goto cw
	}
	m.StepsLeft = b - 1
	Fn10874(m, aS, ej)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	bG = ht
	goto cq
cx:
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aj = (0 - l1) & 7
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(es) <= uint32(et) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	y = aQ
	goto ct
cu:
	base.MemoryCopy(m, bH+bG, aR, y)
	goto cv
cz:
	er = aQ - y
	if er != 0 {
		aQ = er
		bH = bH + y
		goto cr
	}
	goto cx
cA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605409
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	m.StepsLeft = b - 1
	Fn10874(m, ai, en)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612878
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620264
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606780
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	hv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ek = hv + aS*12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aT) < uint32(el) {
		goto cF
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aU) < uint32(aT) {
		goto cE
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if aU != el+hw {
		goto cD
	}
	if uint32(aU-aT) < uint32(y) {
		goto cC
	}
	em = y + aT
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = em
	hx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hx + y
	if em != aU {
		goto W
	}
	ai = aS + 1
	hy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(hy) <= uint32(ai) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	en = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(en) <= uint32(ai) {
		goto cB
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eo = hz + ai*12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ep + eq
	if eq == 0 {
		goto cA
	}
W:
	goto cz
cG:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	eN = hC
	goto bG
cH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	eu = et - es
	if uint32(aj) <= uint32(eu) {
		goto cI
	}
	ev = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(ev-aV) < uint32(aj) {
		goto h
	}
	ak = aj + aV
	ew = ev - ak
	if uint32(aj-eu) < uint32(ew) {
		goto cJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aW = eE - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	eF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aW) < uint32(eF) {
		goto cK
	}
	eK = eF
	eL = aW
cL:
	m.StepsLeft = b - 1
	Fn10874(m, eL, eK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto cG
X:
	goto h
cI:
	m.StepsLeft = b - 1
	Fn2398(m, h, G, aj)
	a = m.M
	b = m.StepsLeft
	goto X
cJ:
	if uint32(ak) <= uint32(aV) {
		goto h
	}
	ex = aV
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ez) < uint32(ey) {
		goto cH
	}
	eA = ez - ey
	eB = ak - ex
	if uint32(eA) < uint32(eB) {
		goto cN
	}
	eC = eB
cO:
	m.StepsLeft = b - 1
	Fn2398(m, h, G, eC)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(eD) < uint32(ak) {
		ex = eD
		goto cM
	}
	goto h
cN:
	eC = eA
	goto cO
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	eM = hB + bK
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eM - aX
	goto X
cK:
	eG = 12
	aX = ew
	eH = aW
	bJ = eE*eG - eG
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eI = hA + bJ
	bK = *(*int32)(unsafe.Add(a, uint32(eI+4)))
	if uint32(aX) <= uint32(bK) {
		goto cP
	}
	aY = eH - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aY) < uint32(eJ) {
		aX = aX - bK
		eH = aY
		bJ = bJ - 12
		goto cQ
	}
	eK = eJ
	eL = aY
	goto cL
cn:
	base.MemoryFill(m, bG, int32(0), d)
	goto co
bI:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bL = hL - 8
	eO = 1
	hM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bL))), base.Ui32(eO)))
	if hM != eO {
		i = K
		goto a
	}
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)))))
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	i = K
	goto a
bH:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	i = K
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) < 13 {
		r = bM
		a2 = l
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aZ = l1 << 1
	m.StepsLeft = b - 1
	bO = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto cR
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	eP = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+172)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+968))
	if hS != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3511(m, hO+832)
	a = m.M
	b = m.StepsLeft
	switch eP {
	case 0:
		goto cS
	case 1:
		goto cT
	case 2:
		goto cU
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if a2 != 0 {
		goto cV
	}
	bP = c + 96
cW:
	hX = m.G0
	L = hX - 32
	m.G0 = L
	if d != 0 {
		goto cX
	}
cY:
	bT = 1
Y:
	m.G0 = L + 32
	bU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bT != 0 {
		goto cZ
	}
	bV = bU
	bW = l
c0:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = eV
	if bV == eV {
		i = bW
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	i = bW
	goto a
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bO
	r = bM
	a2 = bO
	goto p
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a1
	if a1 == 0 {
		i = l
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = hW
	a2 = a1
	goto p
Z:
	goto c1
q:
	a1 = 0
	goto Z
r:
	if a0 != 0 {
		a1 = a0
		goto Z
	}
	if bN == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6684(m, bN)
	a = m.M
	b = m.StepsLeft
	goto q
cS:
	m.StepsLeft = b - 1
	hV = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = hV
	goto r
cU:
	m.StepsLeft = b - 1
	hU = Fn1064(m, eP, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = hU
	goto r
cT:
	m.StepsLeft = b - 1
	hT = Fn1063(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	a0 = hT
	goto r
cV:
	bP = a2
	goto cW
c2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	if d < 0 {
		goto c3
	}
	eQ = r + 8
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bQ = d << 1
	a3 = bQ
	bR = 0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if uint32(bS) < uint32(a4) {
		goto c2
	}
	if bS == a4 {
		goto c5
	}
	eR = bS - a4
	if uint32(a3) < uint32(eR) {
		goto c6
	}
	N = eR
c7:
	if N != 0 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn2398(m, eQ, hZ, N)
	a = m.M
	b = m.StepsLeft
	eS = a3 - N
	if eS != 0 {
		a3 = eS
		bR = N + bR
		goto c4
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eT = 6
	m.StepsLeft = b - 1
	h2 = Fn5999(m, eQ, h1, d*eT&eT)
	a = m.M
	b = m.StepsLeft
	goto cY
c3:
	hY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 8527521
	m.StepsLeft = b - 1
	Fn1069(m, hY, 472, L+16)
	a = m.M
	b = m.StepsLeft
	bT = 0
	goto Y
c5:
	if bQ != 0 {
		goto da
	}
db:
	h0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 8527521
	m.StepsLeft = b - 1
	Fn1069(m, h0, 472, L)
	a = m.M
	b = m.StepsLeft
	bT = 0
	goto Y
da:
	base.MemoryFill(m, bP, int32(0), bQ)
	goto db
c6:
	N = a3
	goto c7
c8:
	base.MemoryCopy(m, bP+bR, a4, N)
	goto c9
cZ:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if bU != 0 {
		goto dc
	}
	eU = c + 96
dd:
	m.StepsLeft = b - 1
	h5 = Fn6721(m, h4, eU, d)
	a = m.M
	b = m.StepsLeft
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bV = h6
	bW = h5
	goto c0
dc:
	eU = bU
	goto dd
ag:
	ib = *(*int32)(unsafe.Add(a, uint32(o)+160))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = ib + eW
	eX = 0
	m.StepsLeft = b - 1
	Fn1069(m, o, 129, eX)
	a = m.M
	b = m.StepsLeft
	ic = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = ic - eW
	b2 = eX
	goto u
d:
	if uint32(d) <= 256 {
		goto de
	}
	bZ = d << 1
	m.StepsLeft = b - 1
	al = Fn1061(m, bZ+10)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	ik = 1
	il = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al))), uint32(ik))
	e9 = al + 8
	*(*uint16)(unsafe.Add(a, uint32(e9+bZ))) = uint16(il)
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bZ + 2
	a5 = e9
	a6 = 3
	goto i
ah:
	m.StepsLeft = b - 1
	ih = Fn3680(m, O)
	a = m.M
	b = m.StepsLeft
	if ih != 99 {
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(O)))
	e1 = e0 + bY
	ii = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(ii) < uint32(e1) {
		goto d
	}
	e2 = e0
	e3 = e1
	goto ai
de:
	e4 = 2
	e5 = d << 1
	m.StepsLeft = b - 1
	e6 = Fn1061(m, e5)
	a = m.M
	b = m.StepsLeft
	if e6 != 0 {
		a5 = e6
		a6 = e4
		goto i
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)+112))
	e7 = 0
	m.StepsLeft = b - 1
	e8 = Fn5610(m, ij, e7, e5, e7, o)
	a = m.M
	b = m.StepsLeft
	if e8 != 0 {
		a5 = e8
		a6 = e4
		goto i
	}
	b1 = 0
	goto s
df:
	m.StepsLeft = b - 1
	Fn6684(m, o)
	a = m.M
	b = m.StepsLeft
	b2 = 0
	goto u
aa:
	m.StepsLeft = b - 1
	Fn1062(m, fb)
	a = m.M
	b = m.StepsLeft
	goto t
ak:
	io = *(*int32)(unsafe.Add(a, uint32(z)+40))
	b0 = io - 8
	fa = 1
	ip = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b0))), base.Ui32(fa)))
	if ip != fa {
		goto t
	}
	iq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)))))
	fb = b0
	goto aa
aj:
	in = *(*int32)(unsafe.Add(a, uint32(z)+40))
	fb = in
	goto aa
al:
	b3 = ir
	goto am
dg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if d < 0 {
		goto dh
	}
	fc = H + 8
	iv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b4 = d << 1
	a7 = b4
	b5 = 0
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if uint32(b6) < uint32(a8) {
		goto dg
	}
	if b6 == a8 {
		goto dj
	}
	fd = b6 - a8
	if uint32(a7) < uint32(fd) {
		goto dk
	}
	Q = fd
dl:
	if Q != 0 {
		goto dm
	}
dn:
	m.StepsLeft = b - 1
	Fn2398(m, fc, iv, Q)
	a = m.M
	b = m.StepsLeft
	fe = a7 - Q
	if fe != 0 {
		a7 = fe
		b5 = Q + b5
		goto di
	}
	ix = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ff = 6
	m.StepsLeft = b - 1
	iy = Fn5999(m, fc, ix, d*ff&ff)
	a = m.M
	b = m.StepsLeft
	goto ao
dh:
	iu = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8527521
	m.StepsLeft = b - 1
	Fn1069(m, iu, 472, P+16)
	a = m.M
	b = m.StepsLeft
	b7 = 0
	goto w
dj:
	if b4 != 0 {
		goto do
	}
dp:
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 8527521
	m.StepsLeft = b - 1
	Fn1069(m, iw, 472, P)
	a = m.M
	b = m.StepsLeft
	b7 = 0
	goto w
do:
	base.MemoryFill(m, b3, int32(0), b4)
	goto dp
dk:
	Q = a7
	goto dl
dm:
	base.MemoryCopy(m, b3+b5, a8, Q)
	goto dn
ab:
	m.StepsLeft = b - 1
	Fn1062(m, fh)
	a = m.M
	b = m.StepsLeft
	i = am
	goto a
aq:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b8 = iH - 8
	fg = 1
	iI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b8))), base.Ui32(fg)))
	if iI != fg {
		i = am
		goto a
	}
	iJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	fh = b8
	goto ab
ap:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fh = iG
	goto ab
}
func Fn6153(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aw, v, d, e0, i, e1, bs, bt, y, e2, e3, bu, e4, e5, e6, e7 int32
	var p, bv, ag, e8, e9, bw, fa, fb, fc, fd, fe, ff, fg, fh, fi, F int32
	var bx, by, bz, ax, fj, bA, fk, e, fl, fm, ay, bB, fn, fo, bC, fp int32
	var bD, bE, fq, fr, fs, ft, fu, ah, g, fv, ai, fw, fx, az, bF, bG int32
	var bH, bI, bJ, bK, bL, fy, aA, aj, k, bM, l, fz, fA, bN, fB, fC int32
	var fD, fE, q, bO, fF, fG, bP, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var G, bQ, bR, bS, aB, fQ, bT, fR, f, bU, aC, fS, aD, fT, bV, b int32
	var fU, fV, aE, bW, bX, bY, fW, bZ, b0, fX, fY, fZ, b1, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, b2, f9, H, aF, b3, b4, b5, b6, aG, b7 int32
	var b8, b9, ca, ga, gb, gc, cb, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var cc, gm, I, aH, cd, ce, cf, cg, aI, ch, ci, cj, ck, gn, gp, gq int32
	var cl, gr, gs, gt, gu, gv, gw, gx, gy, gz, cm, gA, J, aJ, cn, co int32
	var cp, cq, aK, cr, cs, ct, cu, gB, gC, gD, cv, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, cw, gN, K, aL, cx, cy, cz, cA, aM, cB, cC, cD int32
	var cE, gO, gP, gQ, cF, gR, gS, gT, gU, gV, gW, gX, gY, gZ, cG, g0 int32
	var L, aN, cH, cI, cJ, cK, aO, cL, cM, cN, cO, z, g1, g2, cP, g3 int32
	var g4, g5, g6, r, cQ, g7, g8, cR, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, N, cS, cT, cU, aP, hi, cV, hj, cW, hk, cX, cY, A, hl, hm int32
	var cZ, hn, ho, hp, hq, s, c0, hr, hs, c1, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, O, c2, c3, c4, aQ, hC, c5, hD, c6, hE, c7, c8, B int32
	var hF, hG, c9, hH, hI, hJ, hK, t, da, hL, hM, db, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, P, dc, dd, de, aR, hW, df, hX, dg, hY, ak int32
	var al, dh, di, hZ, h0, h1, dj, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var dk, ib, am, aS, ic, aT, id, dl, dm, ie, ig, ih, dn, ii, ij, ik int32
	var il, im, in, io, ip, iq, do, ir, an, aU, is, aV, it, dp, dq, C int32
	var iu, iv, dr, iw, ix, iy, iz, u, ds, iA, iB, dt, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, Q, du, dv, dw, aW, iL, dx, iM, dy, iN, R int32
	var D, S, dz, dA, dB, aX, dC, dD, dE, dF, dG, ao, dH, dI, iO, iP int32
	var iQ, dJ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, dK, i0, T, aY, dL int32
	var dM, dN, dO, aZ, dP, dQ, i1, dR, i2, ap, i3, i4, a0, dS, dT, dU int32
	var dV, dW, dX, dY, i5, a1, aq, j, i6, i7, a2, dZ, d0, d1, i8, ar int32
	var a3, i9, a4, ja, as, a5, jb, a6, jc, U, E, V, d2, d3, d4, a7 int32
	var d5, d6, d7, d8, d9, at, jd, a8, je, jf, a9, jg, jh, ba, ji, jj int32
	var ea, eb, W, ec, ed, au, ee, ef, eg, eh, ei, ej, bb, X, ek, bc int64
	var Y, el, bd, Z, em, be, aa, en, bf, ab, eo, ep, eq, bg, er, es int64
	var bh, et, eu, bi, ev, jk, bj, ew, ex, ey, jl, bk, ez, eA, eB, eC int64
	var bl, ac, bm, ad, eD, av, eE, eF, eG, eH, jm, jn, jo, jp, jq, bn int64
	var bo, jr, eI, js, bp, eJ, eK, eL, jt, bq, eM, eN, br, ae, ju, jv int64
	var jw, w, eO, x, eP, jx, n, eQ, eR, eS, h, eT, eU, af, eV, eW float64
	var jy, o, eX, eY, eZ float64
	aw = 0
	v = m.G0
	d = v + -64
	m.G0 = d
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(e0-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = i
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + -12
	bs = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e1
	bt = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if bt != 0 {
		e = bt
		goto s
	}
	y = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2-16))))
	if e3&8 != 0 {
		p = y
		goto d
	}
	ea = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if ea&-4294967296 == -515396075520 {
		p = y
		goto d
	}
	bu = base.I32_wrap_i64(ea)
	if bu == 0 {
		p = y
		goto d
	}
	eb = *(*int64)(unsafe.Add(a, uint32(bu+40)))
	if base.B2i32(eb&8 == 0) == 0 {
		goto I
	}
	if eb&16 == 0 {
		p = y
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if e4 != 0 {
		p = y
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if e5 != 0 {
		p = y
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if e6 != 0 {
		p = 1
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	p = base.B2i32(e7 != 0)
d:
	bv = p
J:
	if bv != 0 {
		goto K
	}
	ag = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8-16))))
	if e9&8 == ag {
		e = ag
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+16)))
	fa = *(*int32)(unsafe.Add(a, uint32(bw)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if fc != 25489056 {
		e = ag
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if fd == 0 {
		e = ag
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fe)+8))))
	fg = *(*int32)(unsafe.Add(a, uint32(i+32)))
	fh = *(*int32)(unsafe.Add(a, uint32(i)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	F = *(*int32)(unsafe.Add(a, uint32(fi)))
	if base.B2i32(uint32(F) < 25493792)|base.B2i32(25494656 <= uint32(F)) != 0 {
		goto L
	}
	bx = 25494368
	if uint32(F) < uint32(bx) {
		goto M
	}
	by = bx
N:
	if uint32(F) < 25494080 {
		goto O
	}
	bz = by
P:
	ax = base.I32_div_s(F-bz, int32(24))
	if base.B2i32(14 < uint32(ax))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ax)%32))&1 == 0) != 0 {
		goto Q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[4])))
	bA = fj
R:
	fk = base.I32_div_u_s(ff-fg, bA)
	e = fk
s:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fm != 0 {
		goto S
	}
	ay = 8637704
T:
	W = *(*int64)(unsafe.Add(a, uint32(ay)))
	ec = W & -4294967296
	if ec != -541165879296 {
		goto U
	}
	x = base.F64_convert_i32_s(base.I32_wrap_i64(W))
t:
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = x
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v + -40
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)))
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(fu) <= 1 {
		goto V
	}
	ah = ft + 8
W:
	g = v + -32
	fv = m.G0
	ai = fv - 16
	m.G0 = ai
	fw = *(*int32)(unsafe.Add(a, uint32(fs)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	az = *(*int32)(unsafe.Add(a, uint32(fx)))
	bF = 25494368
	if uint32(az) < uint32(bF) {
		goto X
	}
	bG = bF
Y:
	if uint32(az) < 25494080 {
		goto Z
	}
	bH = bG
aa:
	bI = base.I32_div_s(az-bH, int32(24))
	if uint32(bI) < 9 {
		goto D
	}
	bJ = 0
	switch bI - 9 {
	case 0, 1:
		goto ab
	case 2:
		goto D
	case 3, 4, 5:
		goto ac
	default:
		aj = bJ
	}
u:
	m.G0 = ai + 16
	if aj == 0 {
		a9 = aw
		goto v
	}
	eR = base.F64_convert_i32_u(e)
	if base.F64_ge(x, float64(0)) != 0 {
		goto ad
	}
	eS = eR
ae:
	h = base.F64_add(x, eS)
	k = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bM = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if bM != 0 {
		f = bM
		goto j
	}
	l = 0
	fz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz-16))))
	if fA&8 != 0 {
		q = l
		goto e
	}
	ei = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if ei&-4294967296 == -515396075520 {
		q = l
		goto e
	}
	bN = base.I32_wrap_i64(ei)
	if bN == 0 {
		q = l
		goto e
	}
	ej = *(*int64)(unsafe.Add(a, uint32(bN+40)))
	if base.B2i32(ej&8 == 0) == 0 {
		goto af
	}
	if ej&16 == 0 {
		q = l
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if fB != 0 {
		q = l
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if fC != 0 {
		q = l
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if fD != 0 {
		q = 1
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	q = base.B2i32(fE != 0)
e:
	bO = q
ag:
	if bO != 0 {
		f = l
		goto j
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF-16))))
	if fG&8 == 0 {
		f = l
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	fH = *(*int32)(unsafe.Add(a, uint32(bP)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if fJ != 25489056 {
		f = l
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if fK == 0 {
		f = l
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bP+16)))
	fM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fL)+8))))
	fN = *(*int32)(unsafe.Add(a, uint32(k+32)))
	fO = *(*int32)(unsafe.Add(a, uint32(k)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	G = *(*int32)(unsafe.Add(a, uint32(fP)))
	if base.B2i32(uint32(G) < 25493792)|base.B2i32(25494656 <= uint32(G)) != 0 {
		goto ah
	}
	bQ = 25494368
	if uint32(G) < uint32(bQ) {
		goto ai
	}
	bR = bQ
aj:
	if uint32(G) < 25494080 {
		goto ak
	}
	bS = bR
al:
	aB = base.I32_div_s(G-bS, int32(24))
	if base.B2i32(14 < uint32(aB))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aB)%32))&1 == 0) != 0 {
		goto am
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[4])))
	bT = fQ
an:
	fR = base.I32_div_u_s(fM-fN, bT)
	f = fR
j:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, base.F64_convert_i32_u(f)) != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	aC = Fn6330(m, l0, v+-4, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aC
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + -52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fS
	aD = 0
	if aC == aD {
		a8 = aD
		goto w
	}
	if e == 0 {
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(f) < uint32(e) {
		goto ap
	}
	bV = e
aq:
	m.StepsLeft = c - 1
	Fn6331(m, fT, aC, bV)
	a = m.M
	c = m.StepsLeft
	if base.F64_lt(h, eR) == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aE = *(*int32)(unsafe.Add(a, uint32(fV)))
	bW = 25494368
	if uint32(aE) < uint32(bW) {
		goto ar
	}
	bX = bW
as:
	if uint32(aE) < 25494080 {
		goto at
	}
	bY = bX
au:
	fW = base.I32_div_s(aE-bY, int32(24))
	switch fW {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8:
		goto aD
	case 9:
		goto aE
	case 10:
		goto aF
	case 11:
		goto aG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ji = *(*int32)(unsafe.Add(a, uint32(d)+52))
	jj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jj
	m.G0 = d - -64
	m.StepsLeft = c
	return ba
U:
	if uint64(W) < 18446743528248705024 {
		goto aH
	}
	if ec != -489626271744 {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W))))
	if bE&2048 == 0 {
		goto E
	}
	x = base.F64_convert_i32_u(int32(uint32(bE) >> 16))
	goto t
K:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fn = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn-16))))
	if fo&8 != 0 {
		goto y
	}
	ed = *(*int64)(unsafe.Add(a, uint32(bB+16)))
	if ed&-4294967296 == -515396075520 {
		goto y
	}
	bC = base.I32_wrap_i64(ed)
	if bC == 0 {
		goto y
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bC+40))))
	if fp&8 != 0 {
		bD = 602
		goto aI
	}
y:
	bD = 605
aI:
	m.StepsLeft = c - 1
	Fn11038(m, l0, bD, 0, 1)
	a = m.M
	c = m.StepsLeft
	ba = aw
	goto x
I:
	bv = 1
	goto J
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bA = 1
	goto R
M:
	by = 25494080
	goto N
O:
	bz = 25493792
	goto P
S:
	ay = fl
	goto T
aH:
	w = base.F64_reinterpret_i64(W)
aJ:
	if base.F64_eq(w, float64(0)) != 0 {
		x = float64(0)
		goto t
	}
	if base.F64_eq(w, w) != 0 {
		goto aK
	}
	eO = float64(0)
aL:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(w)&9223372036854775807) {
		x = eO
		goto t
	}
	x = base.F64_add(base.F64_trunc(w), float64(0))
	goto t
E:
	m.StepsLeft = c - 1
	fq = Fn1672(m, l0, ay, v+-24)
	a = m.M
	c = m.StepsLeft
	if fq == 0 {
		ba = aw
		goto x
	}
	jw = *(*float64)(unsafe.Add(a, uint32(d)+40))
	w = jw
	goto aJ
aK:
	eO = w
	goto aL
v:
	jg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	ba = a9
	goto x
V:
	ah = 8637704
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aj = 1
	goto u
D:
	au = *(*int64)(unsafe.Add(a, uint32(ah)))
	if uint64(au) <= 18446743536838639615 {
		goto aM
	}
	bL = 0
	m.StepsLeft = c - 1
	fy = Fn1672(m, l0, ah, ai+8)
	a = m.M
	c = m.StepsLeft
	if fy == bL {
		aj = bL
		goto u
	}
	jx = *(*float64)(unsafe.Add(a, uint32(ai)+8))
	n = jx
aN:
	aA = 0
	ee = base.I64_reinterpret_f64(n)
	ef = ee & 9223372036854775807
	eg = 9218868437227405312
	if base.B2i32(base.F64_ge(n, float64(-2.147483648e+09)) == aA)|(base.B2i32(ee == int64(-9223372036854775807-1))|base.B2i32(ef == eg)|base.B2i32(uint64(eg) < uint64(ef)))|(base.B2i32(base.F64_le(n, float64(2.147483647e+09)) == aA)|base.F64_ne(n, base.F64_trunc(n))) == aA {
		goto aO
	}
	if base.F64_ne(n, n) != 0 {
		goto aP
	}
	eQ = n
aQ:
	eh = base.I64_reinterpret_f64(eQ)
aR:
	*(*int64)(unsafe.Add(a, uint32(g))) = eh
	goto F
X:
	bG = 25494080
	goto Y
Z:
	bH = 25493792
	goto aa
ab:
	m.StepsLeft = c - 1
	bK = Fn5385(m, l0, ah)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		aj = bJ
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(bK) | -493921239040
	goto F
aM:
	if uint64(au) < 18446743528248705024 {
		goto aS
	}
	eP = base.F64_convert_i32_s(base.I32_wrap_i64(au))
aT:
	n = eP
	goto aN
aS:
	eP = base.F64_reinterpret_i64(au)
	goto aT
aO:
	eh = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(n)) | -541165879296
	goto aR
aP:
	eQ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aQ
ad:
	eS = math.Float64frombits(uint64(0x8000000000000000))
	goto ae
af:
	bO = 1
	goto ag
am:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bT = 1
	goto an
ai:
	bR = 25494080
	goto aj
ak:
	bS = 25493792
	goto al
ao:
	bU = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, bU, 1)
	a = m.M
	c = m.StepsLeft
	a9 = bU
	goto v
w:
	je = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(je))) = jf
	a9 = a8
	goto v
b:
	jd = *(*int32)(unsafe.Add(a, uint32(l1)))
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	*(*int64)(unsafe.Add(a, uint32(jd-16))) = jv | -498216206336
	a8 = 1
	goto w
ap:
	bV = f
	goto aq
c:
	if uint32(e) <= uint32(f) {
		goto b
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dR = 8637704
	i2 = m.G0
	ap = i2 - 16
	m.G0 = ap
	i3 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i4)))
	dS = 25494368
	if uint32(a0) < uint32(dS) {
		goto aU
	}
	dT = dS
aV:
	if uint32(a0) < 25494080 {
		goto aW
	}
	dU = dT
aX:
	dV = base.I32_div_s(a0-dU, int32(24))
	if uint32(dV) < 9 {
		goto G
	}
	dW = 0
	switch dV - 9 {
	case 0, 1:
		goto aY
	case 2:
		goto G
	case 3, 4, 5:
		goto aZ
	default:
		aq = dW
	}
z:
	m.G0 = ap + 16
	if aq == 0 {
		a8 = aD
		goto w
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(j)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dZ = 25494368
	if uint32(a2) < uint32(dZ) {
		goto a0
	}
	d0 = dZ
a1:
	if uint32(a2) < 25494080 {
		goto a2
	}
	d1 = d0
a3:
	i8 = base.I32_div_s(a2-d1, int32(24))
	switch i8 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	case 6:
		goto ba
	case 7:
		goto bb
	case 8:
		goto bc
	case 9:
		goto bd
	case 10:
		goto be
	case 11:
		goto bf
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dH = base.I32_trunc_sat_f64_u(h)
	dI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dI != 0 {
		goto bg
	}
	m.StepsLeft = c - 1
	iO = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if iO != 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP-16))))
	if iQ&8 == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	iR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	if iT != 25489056 {
		goto k
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if iU == 0 {
		goto k
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dJ+16)))
	iW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iV)+8))))
	iX = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	iY = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	iZ = base.I32_div_u_s(iW-iX, iY)
	dK = iZ
bh:
	if uint32(dK) <= uint32(dH) {
		goto k
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bm) < 18446743528248705024 {
		goto bi
	}
	ad = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(bm)))
bj:
	T = base.I32_wrap_i64(int64(uint64(ad)>>52)) & 2047
	if base.B2i32(uint32(T) < 1023)|base.B2i32(1082 < uint32(T)) != 0 {
		goto bk
	}
	aY = (T - 1023) & 65535
	dL = 52
	if 1076 <= uint32(T) {
		goto bl
	}
	eD = int64(uint64(ad) >> (uint(base.I64_extend_i32_u(dL-aY)) % 64))
bm:
	dM = base.I32_wrap_i64(eD)
	dN = 1
	dO = dN << (uint(aY) % 32)
	if uint32(T) < 1031 {
		goto bn
	}
	aZ = dM
bo:
	if ad < 0 {
		goto bp
	}
	dP = aZ
bq:
	dQ = dP
br:
	*(*uint8)(unsafe.Add(a, uint32(i0+dH))) = uint8(dQ)
	goto c
aG:
	dp = base.I32_trunc_sat_f64_u(h)
	dq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dq != 0 {
		goto bs
	}
	C = 0
	iu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu-16))))
	if iv&8 != 0 {
		u = C
		goto f
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if eB&-4294967296 == -515396075520 {
		u = C
		goto f
	}
	dr = base.I32_wrap_i64(eB)
	if dr == 0 {
		u = C
		goto f
	}
	eC = *(*int64)(unsafe.Add(a, uint32(dr+40)))
	if base.B2i32(eC&8 == 0) == 0 {
		goto bt
	}
	if eC&16 == 0 {
		u = C
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if iw != 0 {
		u = C
		goto f
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ix != 0 {
		u = C
		goto f
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if iy != 0 {
		u = 1
		goto f
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	u = base.B2i32(iz != 0)
f:
	ds = u
bu:
	if ds != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA-16))))
	if iB&8 == 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b+16)))
	iC = *(*int32)(unsafe.Add(a, uint32(dt)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	if iE != 25489056 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if iF == 0 {
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dt+16)))
	iH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iG)+8))))
	iI = *(*int32)(unsafe.Add(a, uint32(b+32)))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	Q = *(*int32)(unsafe.Add(a, uint32(iK)))
	if base.B2i32(uint32(Q) < 25493792)|base.B2i32(25494656 <= uint32(Q)) != 0 {
		goto bv
	}
	du = 25494368
	if uint32(Q) < uint32(du) {
		goto bw
	}
	dv = du
bx:
	if uint32(Q) < 25494080 {
		goto by
	}
	dw = dv
bz:
	aW = base.I32_div_s(Q-dw, int32(24))
	if base.B2i32(14 < uint32(aW))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aW)%32))&1 == 0) != 0 {
		goto bA
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aW<<2)+uint32(_consts[4])))
	dx = iL
bB:
	iM = base.I32_div_u_s(iH-iI, dx)
	dy = iM
bC:
	if uint32(dy) <= uint32(dp) {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bl = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bl) < 18446743528248705024 {
		goto bD
	}
	ac = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(bl)))
bE:
	R = base.I32_wrap_i64(int64(uint64(ac)>>48)) & 32768
	D = base.I32_wrap_i64(int64(uint64(ac) >> 32))
	S = D & 2147483647
	if 2146435072 <= uint32(S) {
		goto bF
	}
	if 1089470464 <= uint32(S) {
		goto bG
	}
	dA = base.I32_wrap_i64(ac)
	if 1058013184 <= uint32(S) {
		goto bH
	}
	if 1046478848 <= uint32(S) {
		goto bI
	}
	dG = R
bJ:
	ao = dG
A:
	*(*uint16)(unsafe.Add(a, uint32(iN+dp<<1))) = uint16(ao)
	goto c
aF:
	dl = base.I32_trunc_sat_f64_u(h)
	dm = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dm != 0 {
		goto bK
	}
	m.StepsLeft = c - 1
	ie = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if ie != 0 {
		goto l
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig-16))))
	if ih&8 == 0 {
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ii = *(*int32)(unsafe.Add(a, uint32(dn)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik != 25489056 {
		goto l
	}
	il = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if il == 0 {
		goto l
	}
	im = *(*int32)(unsafe.Add(a, uint32(dn+16)))
	in = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(im)+8))))
	io = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	ip = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	iq = base.I32_div_u_s(in-io, ip)
	do = iq
bL:
	if uint32(do) <= uint32(dl) {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b+40)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if aU != 0 {
		goto bM
	}
	eA = 0
bN:
	*(*int64)(unsafe.Add(a, uint32(ir+dl<<3))) = eA
	goto c
aE:
	dh = base.I32_trunc_sat_f64_u(h)
	di = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if di != 0 {
		goto bO
	}
	m.StepsLeft = c - 1
	hZ = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if hZ != 0 {
		goto m
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0-16))))
	if h1&8 == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if h4 != 25489056 {
		goto m
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if h5 == 0 {
		goto m
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h6)+8))))
	h8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	h9 = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	ia = base.I32_div_u_s(h7-h8, h9)
	dk = ia
bP:
	if uint32(dk) <= uint32(dh) {
		goto m
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b+40)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aS != 0 {
		goto bQ
	}
	ex = 0
bR:
	*(*int64)(unsafe.Add(a, uint32(ib+dh<<3))) = ex
	goto c
aD:
	c7 = base.I32_trunc_sat_f64_u(h)
	c8 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if c8 != 0 {
		goto bS
	}
	B = 0
	hF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF-16))))
	if hG&8 != 0 {
		t = B
		goto g
	}
	et = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if et&-4294967296 == -515396075520 {
		t = B
		goto g
	}
	c9 = base.I32_wrap_i64(et)
	if c9 == 0 {
		t = B
		goto g
	}
	eu = *(*int64)(unsafe.Add(a, uint32(c9+40)))
	if base.B2i32(eu&8 == 0) == 0 {
		goto bT
	}
	if eu&16 == 0 {
		t = B
		goto g
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hH != 0 {
		t = B
		goto g
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if hI != 0 {
		t = B
		goto g
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hJ != 0 {
		t = 1
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	t = base.B2i32(hK != 0)
g:
	da = t
bU:
	if da != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL-16))))
	if hM&8 == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hN = *(*int32)(unsafe.Add(a, uint32(db)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP != 25489056 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hQ == 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(db+16)))
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hR)+8))))
	hT = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hU = *(*int32)(unsafe.Add(a, uint32(b)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	P = *(*int32)(unsafe.Add(a, uint32(hV)))
	if base.B2i32(uint32(P) < 25493792)|base.B2i32(25494656 <= uint32(P)) != 0 {
		goto bV
	}
	dc = 25494368
	if uint32(P) < uint32(dc) {
		goto bW
	}
	dd = dc
bX:
	if uint32(P) < 25494080 {
		goto bY
	}
	de = dd
bZ:
	aR = base.I32_div_s(P-de, int32(24))
	if base.B2i32(14 < uint32(aR))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aR)%32))&1 == 0) != 0 {
		goto b0
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[4])))
	df = hW
b1:
	hX = base.I32_div_u_s(hS-hT, df)
	dg = hX
b2:
	if uint32(dg) <= uint32(c7) {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bi = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bi) < 18446743528248705024 {
		goto b3
	}
	af = base.F64_convert_i32_s(base.I32_wrap_i64(bi))
b4:
	if base.F64_gt(af, float64(0)) == 0 {
		al = 0
		goto B
	}
	if base.F64_ge(af, float64(255)) != 0 {
		al = 255
		goto B
	}
	ak = base.I32_trunc_sat_f64_u(af)
	eV = base.F64_sub(af, base.F64_convert_i32_u(ak))
	if base.F64_eq(eV, float64(0.5)) != 0 {
		goto b5
	}
	al = base.F64_gt(eV, float64(0.5)) + ak
B:
	*(*uint8)(unsafe.Add(a, uint32(hY+c7))) = uint8(al)
	goto c
aC:
	cX = base.I32_trunc_sat_f64_u(h)
	cY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cY != 0 {
		goto b6
	}
	A = 0
	hl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl-16))))
	if hm&8 != 0 {
		s = A
		goto h
	}
	er = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if er&-4294967296 == -515396075520 {
		s = A
		goto h
	}
	cZ = base.I32_wrap_i64(er)
	if cZ == 0 {
		s = A
		goto h
	}
	es = *(*int64)(unsafe.Add(a, uint32(cZ+40)))
	if base.B2i32(es&8 == 0) == 0 {
		goto b7
	}
	if es&16 == 0 {
		s = A
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hn != 0 {
		s = A
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ho != 0 {
		s = A
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hp != 0 {
		s = 1
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	s = base.B2i32(hq != 0)
h:
	c0 = s
b8:
	if c0 != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr-16))))
	if hs&8 == 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ht = *(*int32)(unsafe.Add(a, uint32(c1)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if hv != 25489056 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hw == 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c1+16)))
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hx)+8))))
	hz = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hA = *(*int32)(unsafe.Add(a, uint32(b)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	O = *(*int32)(unsafe.Add(a, uint32(hB)))
	if base.B2i32(uint32(O) < 25493792)|base.B2i32(25494656 <= uint32(O)) != 0 {
		goto b9
	}
	c2 = 25494368
	if uint32(O) < uint32(c2) {
		goto ca
	}
	c3 = c2
cb:
	if uint32(O) < 25494080 {
		goto cc
	}
	c4 = c3
cd:
	aQ = base.I32_div_s(O-c4, int32(24))
	if base.B2i32(14 < uint32(aQ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aQ)%32))&1 == 0) != 0 {
		goto ce
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[4])))
	c5 = hC
cf:
	hD = base.I32_div_u_s(hy-hz, c5)
	c6 = hD
cg:
	if uint32(c6) <= uint32(cX) {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bh = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bh) < 18446743528248705024 {
		goto ch
	}
	eU = base.F64_convert_i32_s(base.I32_wrap_i64(bh))
ci:
	*(*float64)(unsafe.Add(a, uint32(hE+cX<<3))) = eU
	goto c
aB:
	cN = base.I32_trunc_sat_f64_u(h)
	cO = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cO != 0 {
		goto cj
	}
	z = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		r = z
		goto i
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if ep&-4294967296 == -515396075520 {
		r = z
		goto i
	}
	cP = base.I32_wrap_i64(ep)
	if cP == 0 {
		r = z
		goto i
	}
	eq = *(*int64)(unsafe.Add(a, uint32(cP+40)))
	if base.B2i32(eq&8 == 0) == 0 {
		goto ck
	}
	if eq&16 == 0 {
		r = z
		goto i
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if g3 != 0 {
		r = z
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if g4 != 0 {
		r = z
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if g5 != 0 {
		r = 1
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	r = base.B2i32(g6 != 0)
i:
	cQ = r
cl:
	if cQ != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hc == 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cR+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	N = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(N) < 25493792)|base.B2i32(25494656 <= uint32(N)) != 0 {
		goto cm
	}
	cS = 25494368
	if uint32(N) < uint32(cS) {
		goto cn
	}
	cT = cS
co:
	if uint32(N) < 25494080 {
		goto cp
	}
	cU = cT
cq:
	aP = base.I32_div_s(N-cU, int32(24))
	if base.B2i32(14 < uint32(aP))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aP)%32))&1 == 0) != 0 {
		goto cr
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[4])))
	cV = hi
cs:
	hj = base.I32_div_u_s(he-hf, cV)
	cW = hj
ct:
	if uint32(cW) <= uint32(cN) {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bg = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bg) < 18446743528248705024 {
		goto cu
	}
	eT = base.F64_convert_i32_s(base.I32_wrap_i64(bg))
cv:
	*(*float32)(unsafe.Add(a, uint32(hk+cN<<2))) = base.F32_demote_f64(eT)
	goto c
aA:
	cD = base.I32_trunc_sat_f64_u(h)
	cE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cE != 0 {
		goto cw
	}
	m.StepsLeft = c - 1
	gO = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if gO != 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP-16))))
	if gQ&8 == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gR = *(*int32)(unsafe.Add(a, uint32(cF)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if gT != 25489056 {
		goto n
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gU == 0 {
		goto n
	}
	gV = *(*int32)(unsafe.Add(a, uint32(cF+16)))
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gV)+8))))
	gX = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gY = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gZ = base.I32_div_u_s(gW-gX, gY)
	cG = gZ
cx:
	if uint32(cG) <= uint32(cD) {
		goto n
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bf = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bf) < 18446743528248705024 {
		goto cy
	}
	ab = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(bf)))
cz:
	L = base.I32_wrap_i64(int64(uint64(ab)>>52)) & 2047
	if base.B2i32(uint32(L) < 1023)|base.B2i32(1106 < uint32(L)) != 0 {
		goto cA
	}
	aN = (L - 1023) & 65535
	cH = 52
	if 1076 <= uint32(L) {
		goto cB
	}
	eo = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(cH-aN)) % 64))
cC:
	cI = base.I32_wrap_i64(eo)
	cJ = 1
	cK = cJ << (uint(aN) % 32)
	if uint32(L) < 1055 {
		goto cD
	}
	aO = cI
cE:
	if ab < 0 {
		goto cF
	}
	cL = aO
cG:
	cM = cL
cH:
	*(*int32)(unsafe.Add(a, uint32(g0+cD<<2))) = cM
	goto c
az:
	ct = base.I32_trunc_sat_f64_u(h)
	cu = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cu != 0 {
		goto cI
	}
	m.StepsLeft = c - 1
	gB = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if gB != 0 {
		goto o
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC-16))))
	if gD&8 == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gE = *(*int32)(unsafe.Add(a, uint32(cv)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if gG != 25489056 {
		goto o
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gH == 0 {
		goto o
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	gJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gI)+8))))
	gK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gL = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gM = base.I32_div_u_s(gJ-gK, gL)
	cw = gM
cJ:
	if uint32(cw) <= uint32(ct) {
		goto o
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+40)))
	be = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(be) < 18446743528248705024 {
		goto cK
	}
	aa = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(be)))
cL:
	K = base.I32_wrap_i64(int64(uint64(aa)>>52)) & 2047
	if base.B2i32(uint32(K) < 1023)|base.B2i32(1106 < uint32(K)) != 0 {
		goto cM
	}
	aL = (K - 1023) & 65535
	cx = 52
	if 1076 <= uint32(K) {
		goto cN
	}
	en = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(cx-aL)) % 64))
cO:
	cy = base.I32_wrap_i64(en)
	cz = 1
	cA = cz << (uint(aL) % 32)
	if uint32(K) < 1055 {
		goto cP
	}
	aM = cy
cQ:
	if aa < 0 {
		goto cR
	}
	cB = aM
cS:
	cC = cB
cT:
	*(*int32)(unsafe.Add(a, uint32(gN+ct<<2))) = cC
	goto c
ay:
	cj = base.I32_trunc_sat_f64_u(h)
	ck = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ck != 0 {
		goto cU
	}
	m.StepsLeft = c - 1
	gn = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if gn != 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp-16))))
	if gq&8 == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gr = *(*int32)(unsafe.Add(a, uint32(cl)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if gt != 25489056 {
		goto p
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gu == 0 {
		goto p
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cl+16)))
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gv)+8))))
	gx = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gy = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gz = base.I32_div_u_s(gw-gx, gy)
	cm = gz
cV:
	if uint32(cm) <= uint32(cj) {
		goto p
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bd = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bd) < 18446743528248705024 {
		goto cW
	}
	Z = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(bd)))
cX:
	J = base.I32_wrap_i64(int64(uint64(Z)>>52)) & 2047
	if base.B2i32(uint32(J) < 1023)|base.B2i32(1090 < uint32(J)) != 0 {
		goto cY
	}
	aJ = (J - 1023) & 65535
	cn = 52
	if 1076 <= uint32(J) {
		goto cZ
	}
	em = int64(uint64(Z) >> (uint(base.I64_extend_i32_u(cn-aJ)) % 64))
c0:
	co = base.I32_wrap_i64(em)
	cp = 1
	cq = cp << (uint(aJ) % 32)
	if uint32(J) < 1039 {
		goto c1
	}
	aK = co
c2:
	if Z < 0 {
		goto c3
	}
	cr = aK
c4:
	cs = cr
c5:
	*(*uint16)(unsafe.Add(a, uint32(gA+cj<<1))) = uint16(cs)
	goto c
ax:
	b9 = base.I32_trunc_sat_f64_u(h)
	ca = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ca != 0 {
		goto c6
	}
	m.StepsLeft = c - 1
	ga = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if ga != 0 {
		goto q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb-16))))
	if gc&8 == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gd = *(*int32)(unsafe.Add(a, uint32(cb)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if gf != 25489056 {
		goto q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gg == 0 {
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cb+16)))
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gh)+8))))
	gj = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gk = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gl = base.I32_div_u_s(gi-gj, gk)
	cc = gl
c7:
	if uint32(cc) <= uint32(b9) {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bc = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bc) < 18446743528248705024 {
		goto c8
	}
	Y = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(bc)))
c9:
	I = base.I32_wrap_i64(int64(uint64(Y)>>52)) & 2047
	if base.B2i32(uint32(I) < 1023)|base.B2i32(1090 < uint32(I)) != 0 {
		goto da
	}
	aH = (I - 1023) & 65535
	cd = 52
	if 1076 <= uint32(I) {
		goto db
	}
	el = int64(uint64(Y) >> (uint(base.I64_extend_i32_u(cd-aH)) % 64))
dc:
	ce = base.I32_wrap_i64(el)
	cf = 1
	cg = cf << (uint(aH) % 32)
	if uint32(I) < 1039 {
		goto dd
	}
	aI = ce
de:
	if Y < 0 {
		goto df
	}
	ch = aI
dg:
	ci = ch
dh:
	*(*uint16)(unsafe.Add(a, uint32(gm+b9<<1))) = uint16(ci)
	goto c
aw:
	bZ = base.I32_trunc_sat_f64_u(h)
	b0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b0 != 0 {
		goto di
	}
	m.StepsLeft = c - 1
	fX = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if fX != 0 {
		goto r
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY-16))))
	if fZ&8 == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 != 25489056 {
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if f3 == 0 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	f5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f4)+8))))
	f6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	f7 = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	f8 = base.I32_div_u_s(f5-f6, f7)
	b2 = f8
dj:
	if uint32(b2) <= uint32(bZ) {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bb = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bb) < 18446743528248705024 {
		goto dk
	}
	X = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(bb)))
dl:
	H = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if base.B2i32(uint32(H) < 1023)|base.B2i32(1082 < uint32(H)) != 0 {
		goto dm
	}
	aF = (H - 1023) & 65535
	b3 = 52
	if 1076 <= uint32(H) {
		goto dn
	}
	ek = int64(uint64(X) >> (uint(base.I64_extend_i32_u(b3-aF)) % 64))
do:
	b4 = base.I32_wrap_i64(ek)
	b5 = 1
	b6 = b5 << (uint(aF) % 32)
	if uint32(H) < 1031 {
		goto dp
	}
	aG = b4
dq:
	if X < 0 {
		goto dr
	}
	b7 = aG
ds:
	b8 = b7
dt:
	*(*uint8)(unsafe.Add(a, uint32(f9+bZ))) = uint8(b8)
	goto c
ar:
	bX = 25494080
	goto as
at:
	bY = 25493792
	goto au
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
di:
	b2 = b0
	goto dj
dk:
	X = bb
	goto dl
dm:
	b8 = 0
	goto dt
dn:
	ek = X << (uint(base.I64_extend_i32_u(aF-b3)) % 64)
	goto do
dp:
	aG = int32(int64(b4&(b6-b5)) + int64(b6))
	goto dq
dr:
	b7 = 0 - aG
	goto ds
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	cc = ca
	goto c7
c8:
	Y = bc
	goto c9
da:
	ci = 0
	goto dh
db:
	el = Y << (uint(base.I64_extend_i32_u(aH-cd)) % 64)
	goto dc
dd:
	aI = int32(int64(ce&(cg-cf)) + int64(cg))
	goto de
df:
	ch = 0 - aI
	goto dg
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	cm = ck
	goto cV
cW:
	Z = bd
	goto cX
cY:
	cs = 0
	goto c5
cZ:
	em = Z << (uint(base.I64_extend_i32_u(aJ-cn)) % 64)
	goto c0
c1:
	aK = int32(int64(co&(cq-cp)) + int64(cq))
	goto c2
c3:
	cr = 0 - aK
	goto c4
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	cw = cu
	goto cJ
cK:
	aa = be
	goto cL
cM:
	cC = 0
	goto cT
cN:
	en = aa << (uint(base.I64_extend_i32_u(aL-cx)) % 64)
	goto cO
cP:
	aM = int32(int64(cy&(cA-cz)) + int64(cA))
	goto cQ
cR:
	cB = 0 - aM
	goto cS
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cG = cE
	goto cx
cy:
	ab = bf
	goto cz
cA:
	cM = 0
	goto cH
cB:
	eo = ab << (uint(base.I64_extend_i32_u(aN-cH)) % 64)
	goto cC
cD:
	aO = int32(int64(cI&(cK-cJ)) + int64(cK))
	goto cE
cF:
	cL = 0 - aO
	goto cG
cj:
	cW = cO
	goto ct
ck:
	cQ = 1
	goto cl
cr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cV = 1
	goto cs
cn:
	cT = 25494080
	goto co
cp:
	cU = 25493792
	goto cq
cu:
	eT = base.F64_reinterpret_i64(bg)
	goto cv
b6:
	c6 = cY
	goto cg
b7:
	c0 = 1
	goto b8
ce:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	c5 = 1
	goto cf
ca:
	c3 = 25494080
	goto cb
cc:
	c4 = 25493792
	goto cd
ch:
	eU = base.F64_reinterpret_i64(bh)
	goto ci
bS:
	dg = c8
	goto b2
bT:
	da = 1
	goto bU
b0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	df = 1
	goto b1
bW:
	dd = 25494080
	goto bX
bY:
	de = 25493792
	goto bZ
b3:
	af = base.F64_reinterpret_i64(bi)
	goto b4
b5:
	al = ak&1 + ak
	goto B
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	dk = di
	goto bP
bQ:
	ic = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(aS) < 3 {
		goto du
	}
	aT = ic
dv:
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(aT))))
	if aS != 1 {
		goto dw
	}
	bj = ev
dx:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if id&8 != 0 {
		goto dy
	}
	ew = bj
dz:
	ex = ew
	goto bR
du:
	aT = am + 8
	goto dv
dw:
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(aT)+4)))
	bj = jk<<32 | ev
	goto dx
dy:
	ew = 0 - bj
	goto dz
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	do = dm
	goto bL
bM:
	is = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(aU) < 3 {
		goto dA
	}
	aV = is
dB:
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(aV))))
	if aU != 1 {
		goto dC
	}
	bk = ey
dD:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if it&8 != 0 {
		goto dE
	}
	ez = bk
dF:
	eA = ez
	goto bN
dA:
	aV = an + 8
	goto dB
dC:
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(aV)+4)))
	bk = jl<<32 | ey
	goto dD
dE:
	ez = 0 - bk
	goto dF
bs:
	dy = dq
	goto bC
bt:
	ds = 1
	goto bu
bA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	dx = 1
	goto bB
bw:
	dv = 25494080
	goto bx
by:
	dw = 25493792
	goto bz
bD:
	ac = bl
	goto bE
bF:
	if ac&4503599627370495 == 0 {
		goto dG
	}
	dz = int32(uint32(D)>>10)&511 | 512
dH:
	ao = R | dz | 31744
	goto A
dG:
	dz = 0
	goto dH
bG:
	ao = R | 31744
	goto A
bH:
	dB = int32(uint32(D) >> 10)
	ao = (dB|base.B2i32(D&511|dA != 0))&int32(uint32(D)>>9)&1 + (dB&2097151 - 1032192 | R)
	goto A
bI:
	aX = D&1048575 | 1048576
	dC = int32(uint32(S) >> 20)
	dD = 1018 - dC
	dE = int32(uint32(aX) >> (uint(1019-dC) % 32))
	dF = -1
	dG = int32(uint32(aX)>>(uint(dD)%32))&(dE|base.B2i32(aX&int32(int64(dF<<(uint(dD)%32))^int64(dF))|dA != 0))&1 + (dE | R)
	goto bJ
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614110
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	dK = dI
	goto bh
bi:
	ad = bm
	goto bj
bk:
	dQ = 0
	goto br
bl:
	eD = ad << (uint(base.I64_extend_i32_u(aY-dL)) % 64)
	goto bm
bn:
	aZ = int32(int64(dM&(dO-dN)) + int64(dO))
	goto bo
bp:
	dP = 0 - aZ
	goto bq
aZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aq = 1
	goto z
G:
	av = *(*int64)(unsafe.Add(a, _consts[31]))
	if uint64(av) <= 18446743536838639615 {
		goto dI
	}
	dY = 0
	m.StepsLeft = c - 1
	i5 = Fn1672(m, l0, dR, ap+8)
	a = m.M
	c = m.StepsLeft
	if i5 == dY {
		aq = dY
		goto z
	}
	jy = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	o = jy
dJ:
	a1 = 0
	eE = base.I64_reinterpret_f64(o)
	eF = eE & 9223372036854775807
	eG = 9218868437227405312
	if base.B2i32(base.F64_ge(o, float64(-2.147483648e+09)) == a1)|(base.B2i32(eE == int64(-9223372036854775807-1))|base.B2i32(eF == eG)|base.B2i32(uint64(eG) < uint64(eF)))|(base.B2i32(base.F64_le(o, float64(2.147483647e+09)) == a1)|base.F64_ne(o, base.F64_trunc(o))) == a1 {
		goto dK
	}
	if base.F64_ne(o, o) != 0 {
		goto dL
	}
	eX = o
dM:
	eH = base.I64_reinterpret_f64(eX)
dN:
	*(*int64)(unsafe.Add(a, uint32(g))) = eH
	goto H
aU:
	dT = 25494080
	goto aV
aW:
	dU = 25493792
	goto aX
aY:
	m.StepsLeft = c - 1
	dX = Fn5385(m, l0, dR)
	a = m.M
	c = m.StepsLeft
	if dX == 0 {
		aq = dW
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(dX) | -493921239040
	goto H
dI:
	if uint64(av) < 18446743528248705024 {
		goto dO
	}
	eW = base.F64_convert_i32_s(base.I32_wrap_i64(av))
dP:
	o = eW
	goto dJ
dO:
	eW = base.F64_reinterpret_i64(av)
	goto dP
dK:
	eH = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(o)) | -541165879296
	goto dN
dL:
	eX = math.Float64frombits(uint64(0x7ff8000000000000))
	goto dM
a4:
	ju = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6305(m, j, ju, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
bf:
	br = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if uint64(br) < 18446743528248705024 {
		goto dQ
	}
	ae = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(br)))
dR:
	U = base.I32_wrap_i64(int64(uint64(ae)>>48)) & 32768
	E = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	V = E & 2147483647
	if 2146435072 <= uint32(V) {
		goto dS
	}
	if 1089470464 <= uint32(V) {
		goto dT
	}
	d3 = base.I32_wrap_i64(ae)
	if 1058013184 <= uint32(V) {
		goto dU
	}
	if 1046478848 <= uint32(V) {
		goto dV
	}
	d9 = U
dW:
	at = d9
C:
	m.StepsLeft = c - 1
	Fn6313(m, j, at, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
be:
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if a5 == 0 {
		goto dX
	}
	jb = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(a5) < 3 {
		goto dY
	}
	a6 = jb
dZ:
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(a6))))
	if a5 != 1 {
		goto d0
	}
	bq = eL
d1:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if jc&8 != 0 {
		goto d2
	}
	eM = bq
d3:
	eN = eM
d4:
	m.StepsLeft = c - 1
	Fn6311(m, j, eN, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
bd:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a3 == 0 {
		goto d5
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(a3) < 3 {
		goto d6
	}
	a4 = i9
d7:
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(a4))))
	if a3 != 1 {
		goto d8
	}
	bp = eI
d9:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ja&8 != 0 {
		goto ea
	}
	eJ = bp
eb:
	eK = eJ
ec:
	m.StepsLeft = c - 1
	Fn6311(m, j, eK, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
bc:
	jr = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6310(m, j, jr, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
bb:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if uint64(bo) < 18446743528248705024 {
		goto ed
	}
	eZ = base.F64_convert_i32_s(base.I32_wrap_i64(bo))
ee:
	m.StepsLeft = c - 1
	Fn6309(m, j, eZ, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
ba:
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if uint64(bn) < 18446743528248705024 {
		goto ef
	}
	eY = base.F64_convert_i32_s(base.I32_wrap_i64(bn))
eg:
	m.StepsLeft = c - 1
	Fn6308(m, j, base.F32_demote_f64(eY), f, e)
	a = m.M
	c = m.StepsLeft
	goto b
a9:
	jq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6307(m, j, jq, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
a8:
	jp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6307(m, j, jp, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
a7:
	jo = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6306(m, j, jo, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
a6:
	jn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6306(m, j, jn, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
a5:
	jm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	Fn6305(m, j, jm, f, e)
	a = m.M
	c = m.StepsLeft
	goto b
a0:
	d0 = 25494080
	goto a1
a2:
	d1 = 25493792
	goto a3
ef:
	eY = base.F64_reinterpret_i64(bn)
	goto eg
ed:
	eZ = base.F64_reinterpret_i64(bo)
	goto ee
d5:
	eK = 0
	goto ec
d6:
	a4 = ar + 8
	goto d7
d8:
	js = int64(*(*uint32)(unsafe.Add(a, uint32(a4)+4)))
	bp = js<<32 | eI
	goto d9
ea:
	eJ = 0 - bp
	goto eb
dX:
	eN = 0
	goto d4
dY:
	a6 = as + 8
	goto dZ
d0:
	jt = int64(*(*uint32)(unsafe.Add(a, uint32(a6)+4)))
	bq = jt<<32 | eL
	goto d1
d2:
	eM = 0 - bq
	goto d3
dQ:
	ae = br
	goto dR
dS:
	if ae&4503599627370495 == 0 {
		goto eh
	}
	d2 = int32(uint32(E)>>10)&511 | 512
ei:
	at = U | d2 | 31744
	goto C
eh:
	d2 = 0
	goto ei
dT:
	at = U | 31744
	goto C
dU:
	d4 = int32(uint32(E) >> 10)
	at = (d4|base.B2i32(E&511|d3 != 0))&int32(uint32(E)>>9)&1 + (d4&2097151 - 1032192 | U)
	goto C
dV:
	a7 = E&1048575 | 1048576
	d5 = int32(uint32(V) >> 20)
	d6 = 1018 - d5
	d7 = int32(uint32(a7) >> (uint(1019-d5) % 32))
	d8 = -1
	d9 = int32(uint32(a7)>>(uint(d6)%32))&(d7|base.B2i32(a7&int32(int64(d8<<(uint(d6)%32))^int64(d8))|d3 != 0))&1 + (d7 | U)
	goto dW
}
func Fn6607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, co, e, s, aX, aY, cp, aZ, ad, cq, cr, cs, ct, cu, cv, cw int32
	var P, ae, f, af, ag, a0, Q, cx, cy, cz, cA, c, a1, a2, g, v int32
	var R, a3, ah, a4, ai, a5, a6, aj, cB, cC, a7, ak, al, am, a8, a9 int32
	var ba, cD, an, w, ao, ap, aq, bb, bc, ar, cE, bd, as, at, cF, E int32
	var F, G, cG, d, be, bf, x, cH, bg, H, y, au, bh, cI, bi, bj int32
	var bk, t, z, I, bl, av, bm, bn, bo, bp, aw, bq, br, S, J, bs int32
	var ax, n, j, cJ, bt, bu, bv, ay, o, K, cK, cL, cM, cN, cO, bw int32
	var h, cP, bx, by, bz, bA, cQ, k, cR, bB, T, bC, cS, bD, bE, cT int32
	var l, cU, bF, U, bG, cV, az, L, aA, bH, V, bI, aB, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, W, aC, i, c4, bJ, N, bK, bL, aD, bM, bN int32
	var c5, p, u, O, A, B, c6, c7, bO, bP, c8, aE, aF, c9, bQ, X int32
	var da, bR, db, Y, dc, dd, bS, bT, aG, aH, bU, aI, bV, bW, bX, bY int32
	var bZ, aJ, b0, aK, b1, aL, aM, b2, de, df, dg, b3, b4, dh, di, b5 int32
	var b6, dj, aN, b7, b8, dk, b9, ca, aO, aP, cb, aQ, cc, cd, ce, cf int32
	var cg, aR, ch, aS, ci, aT, aU, cj, dl, q, C, D, dm, ck, dn, Z int32
	var cl, do, dp, dq, aV, aW, dr, ds, aa, ab, dt, ac, cm, cn, du, dv int64
	_, _, _ = cz, cR, cU
	r = 0
	co = m.G0
	e = co - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+1328))
	if aX != 0 {
		c = aX
		goto k
	}
	m.StepsLeft = b - 1
	aY = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto x
	}
	f = aY
y:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25457524
	ag = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s + 1816
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+1820))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+1820)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 27
	*(*int32)(unsafe.Add(a, uint32(f))) = 25513096
	Q = *(*int32)(unsafe.Add(a, uint32(s)+1328))
	*(*int32)(unsafe.Add(a, uint32(s)+1328)) = f
	if Q == af {
		c = f
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(s)+1328))
	c = cA
k:
	a1 = -2
	a2 = l1 * -480352335
	if uint32(a2) <= 1 {
		goto z
	}
	g = a2 & a1
A:
	v = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R == 0 {
		E = r
		F = r
		goto l
	}
	cl = *(*int64)(unsafe.Add(a, uint32(v)))
	a3 = base.I32_wrap_i64(cl) & 255
	ah = int32(uint32(g) >> (uint(a3) % 32))
	a4 = 2
	ai = R + ah<<(uint(a4)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	a5 = 32 - a3
	a6 = R + int32(1)<<(uint(a5)%32)<<(uint(a4)%32) + ah<<3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto B
	}
	if aj&-2 != g {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cB != l1 {
		goto m
	}
	dp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = dp
n:
	as = base.I32_wrap_i64(int64(uint64(ac) >> 32))
	at = base.I32_wrap_i64(ac)
	if at == 0 {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 2 <= uint32(cF) {
		ck = at
		goto o
	}
	E = at
	F = as
l:
	G = 0
	cG = m.G0
	d = cG - 80
	m.G0 = d
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if be == G {
		n = G
		j = G
		goto d
	}
	cm = *(*int64)(unsafe.Add(a, uint32(be+40)))
	if cm&-4294967296 == -523986010112 {
		n = G
		j = 0
		goto d
	}
	bf = 0
	x = base.I32_wrap_i64(cm)
	if x == bf {
		n = G
		j = bf
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if bg&64 != 0 {
		goto D
	}
	H = cH
E:
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bg&1024 != 0 {
		goto F
	}
	if y == 0 {
		goto p
	}
	bk = H + y<<1
	t = H
	z = y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(I) < 128 {
		S = t
		J = z
		goto e
	}
	if I&63488 != 55296 {
		goto H
	}
	bl = 56320
	if I&bl != bl {
		goto I
	}
J:
	S = t
	J = z + 2
e:
	bs = S + 2
	if uint32(bs) < uint32(bk) {
		t = bs
		z = J
		goto G
	}
	ax = J
q:
	n = ax
	j = x
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cn = *(*int64)(unsafe.Add(a, uint32(cJ+24)))
	if cn&-4294967296 != -523986010112 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
x:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = 0
	ad = 40
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq+172)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+968))
	if ct != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cp+832)
	a = m.M
	b = m.StepsLeft
	switch aZ {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if ae == 0 {
		Z = r
		goto c
	}
	f = ae
	goto y
r:
	goto O
f:
	ae = 0
	goto r
g:
	if P != 0 {
		ae = P
		goto r
	}
	if l0 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
L:
	m.StepsLeft = b - 1
	cw = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	P = cw
	goto g
N:
	m.StepsLeft = b - 1
	cv = Fn1064(m, aZ, ad)
	a = m.M
	b = m.StepsLeft
	P = cv
	goto g
M:
	m.StepsLeft = b - 1
	cu = Fn1063(m, ad, 1)
	a = m.M
	b = m.StepsLeft
	P = cu
	goto g
z:
	g = a1
	goto A
h:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = r
	goto c
o:
	dn = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	Z = dn
	goto c
B:
	do = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = do
	goto n
m:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cC)
	a7 = -1
	dq = *(*int64)(unsafe.Add(a, uint32(e)))
	ak = aj
	al = 1
	am = R
	a8 = ai
	a9 = r
	ba = ah
	aV = cl
	aW = dq
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != 0 {
		an = e
		w = am
		aa = aV
		ab = aW
		ao = 1
		goto s
	}
	if ak == 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ak | 1
	ds = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = e + 8
	w = cD
	aa = ds
	ab = aW
	ao = 0
s:
	ap = (al + ba) & int32(int64(a7<<(uint(a5)%32))^int64(a7))
	aq = w + ap<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	if w != 0 {
		goto R
	}
	bb = 0
S:
	bc = w + bb<<2 + ap<<3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bc
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto T
	}
	bd = an
U:
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	dt = *(*int64)(unsafe.Add(a, uint32(bd)))
	ac = dt
	goto n
Q:
	dr = *(*int64)(unsafe.Add(a, uint32(e)+8))
	an = e
	w = am
	aa = aV
	ab = dr
	ao = 1
	goto s
R:
	bb = int32(1) << (uint(32-base.I32_wrap_i64(aa)&255) % 32)
	goto S
t:
	ak = ar
	al = al + 1
	am = w
	a8 = aq
	a9 = ao
	ba = ap
	aV = aa
	aW = ab
	goto P
T:
	if ar&-2 != g {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cE != l1 {
		goto t
	}
	bd = e + 8
	goto U
C:
	E = 0
	F = as
	goto l
V:
	if Y == 0 {
		Z = r
		goto c
	}
	if g == 0 {
		goto h
	}
	if E == 0 {
		goto W
	}
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if df == 1 {
		goto X
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	b5 = 32 - di
	b6 = int32(1) << (uint(b5) % 32)
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dj != 0 {
		goto Y
	}
	aN = 0
Z:
	if uint32(b4+dh) < uint32(int32(uint32(aN*3)>>2)) {
		q = E
		C = F
		D = g
		goto a
	}
	b7 = 2
	if uint32(b4) < uint32(int32(uint32(aN)>>(uint(b7)%32))) {
		goto aa
	}
	b8 = b6
ab:
	m.StepsLeft = b - 1
	dk = Fn6608(m, v, b8)
	a = m.M
	b = m.StepsLeft
	if dk == 2 {
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ca = 32 - b9
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = int32(uint32(g) >> (uint(b9) % 32))
	cb = 2
	aQ = aO + aP<<(uint(cb)%32)
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(cc) < uint32(cb) {
		goto ac
	}
	ce = -1
	cf = cc
	cg = aP
	aR = 1
	ch = aQ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = cf | aS
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = int32(int64(ce<<(uint(ca)%32))^int64(ce)) & (cg + aR)
	aU = ci + aT<<2
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aS) < uint32(cj) {
		cf = cj
		cg = aT
		aR = aR + aS
		ch = aU
		goto ad
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	q = ci + int32(1)<<(uint(32-dl)%32)<<2 + aT<<3
	C = aU
	D = g
a:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dm + 1
	ck = q
	goto o
D:
	H = x + 8
	goto E
p:
	ax = 0
	goto q
F:
	if y == 0 {
		goto p
	}
	au = H
	bh = y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bi = bh + int32(uint32(cI)>>7)
	bj = au + 1
	if uint32(bj) < uint32(H+y) {
		au = bj
		bh = bi
		goto ae
	}
	ax = bi
	goto q
af:
	S = t
	J = z + 2
	goto e
u:
	aw = int32(uint32(bo) >> 11)
	bq = bp
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = bq + 1
	if aw != 0 {
		aw = int32(uint32(aw) >> 5)
		bq = br
		goto ag
	}
	S = bn
	J = br
	goto e
H:
	bn = t
	bo = I
	bp = z
	goto u
ah:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if bm&64512 != 56320 {
		goto af
	}
	bn = av
	bo = I<<10 + bm - 56613888
	bp = z - 1
	goto u
I:
	av = t + 2
	if av != bk {
		goto ah
	}
	goto J
K:
	bt = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cn))+60))
	if bt != 0 {
		goto ai
	}
	ay = 8593826
aj:
	o = 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = o + ay
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(K-4))))
	if cK == 0 {
		goto al
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(K-3))))
	if cL == 0 {
		goto am
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	if cM == 0 {
		goto an
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	if cN == 0 {
		goto ao
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cO == 0 {
		h = o
		goto b
	}
	bw = o + 5
	if bw != 204 {
		o = bw
		goto ak
	}
	h = 200
b:
	if j == 0 {
		goto ap
	}
	du = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = du
	bx = 32
	by = d + bx
	bz = 16
	bA = d + bz
	cQ = m.G0
	k = cQ - bx
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 30
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = by
	m.StepsLeft = b - 1
	cR = Fn10906(m, k+bz, 8406465, bA)
	a = m.M
	b = m.StepsLeft
	bB = 29
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bB) <= uint32(T) {
		goto aq
	}
	bC = T
ar:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bC))) = uint8(cS)
	m.G0 = k + 32
	az = T + (h + n) + 4
	L = T
	aA = 1
v:
	bH = 0
	V = az + 1
	m.StepsLeft = b - 1
	bI = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	if bI == bH {
		goto as
	}
	i = bI
at:
	if j != 0 {
		goto au
	}
	aE = bH
av:
	if h != 0 {
		goto aw
	}
ax:
	aF = h + aE
	if aA != 0 {
		goto ay
	}
	X = aF
az:
	if j != 0 {
		goto aA
	}
	bR = X
aB:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+i))) = uint8(db)
	Y = i
aC:
	m.G0 = d + 80
	goto V
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		goto aD
	}
	bv = 8593826
aE:
	ay = bv
	goto aj
aD:
	bv = bu
	goto aE
ao:
	h = o - 1
	goto b
an:
	h = o - 2
	goto b
al:
	h = o - 4
	goto b
am:
	h = o - 3
	goto b
aF:
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = dv
	bD = 32
	bE = d + bD
	cT = m.G0
	l = cT - bD
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 30
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bE
	m.StepsLeft = b - 1
	cU = Fn10906(m, l+16, 8406465, d)
	a = m.M
	b = m.StepsLeft
	bF = 29
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(bF) <= uint32(U) {
		goto aG
	}
	bG = U
aH:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(bE+bG))) = uint8(cV)
	m.G0 = l + 32
	az = h + U + 1
	L = U
	aA = 1
	goto v
ap:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if cP&5 != 0 {
		goto aF
	}
	az = h
	L = 0
	aA = r
	goto v
aq:
	bC = bB
	goto ar
aG:
	bG = bF
	goto aH
as:
	aB = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX+172)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, cW+832)
	a = m.M
	b = m.StepsLeft
	switch aB {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	if aC == 0 {
		Y = aB
		goto aC
	}
	i = aC
	goto at
w:
	goto aL
i:
	aC = 0
	goto w
j:
	if W != 0 {
		aC = W
		goto w
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
aI:
	m.StepsLeft = b - 1
	c3 = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	W = c3
	goto j
aK:
	m.StepsLeft = b - 1
	c2 = Fn1064(m, aB, V)
	a = m.M
	b = m.StepsLeft
	W = c2
	goto j
aJ:
	m.StepsLeft = b - 1
	c1 = Fn1063(m, V, 1)
	a = m.M
	b = m.StepsLeft
	W = c1
	goto j
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if bJ&64 != 0 {
		goto aM
	}
	N = c4
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ&1024 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = n
	if N != 0 {
		goto aP
	}
	aD = 2
aQ:
	bM = d + 76
	bN = d + 72
	c5 = m.G0
	p = c5 - 16
	m.G0 = p
	u = *(*int32)(unsafe.Add(a, uint32(bM)))
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = b - 1
	Fn322(m, p+8, aD, u, i, O)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if B != u {
		goto aR
	}
	bO = A
	bP = u
aS:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bP
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	m.G0 = p + 16
aT:
	c8 = 10272
	*(*uint16)(unsafe.Add(a, uint32(i+n))) = uint16(c8)
	aE = n + 2
	goto av
aM:
	N = j + 8
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = n
	if N != 0 {
		goto aU
	}
	bL = 1
aV:
	m.StepsLeft = b - 1
	Fn317(m, bL, d+76, i, d+72)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	bL = N
	goto aV
aP:
	aD = N
	goto aQ
aW:
	m.StepsLeft = b - 1
	Fn226(m, A, O, O, 21522396)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn226(m, B, u, u, 21522412)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if uint32(u) < uint32(B) {
		goto aX
	}
	if uint32(O) < uint32(A) {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn323(m, p, aD+B<<1, u-B, i+A, O-A)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = c6 + A
	bP = c7 + B
	goto aS
aw:
	base.MemoryCopy(m, i+aE, ay, h)
	goto ax
ay:
	c9 = 58
	*(*uint8)(unsafe.Add(a, uint32(i+aF))) = uint8(c9)
	bQ = aF + 1
	if L != 0 {
		goto aY
	}
aZ:
	X = bQ + L
	goto az
aY:
	base.MemoryCopy(m, i+bQ, d+32, L)
	goto aZ
aA:
	da = 41
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(da)
	bR = X + 1
	goto aB
W:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	dd = Fn6608(m, v, int32(1)<<(uint(32-dc)%32))
	a = m.M
	b = m.StepsLeft
	if dd == 2 {
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bT = 32 - bS
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = int32(uint32(g) >> (uint(bS) % 32))
	bU = 2
	aI = aG + aH<<(uint(bU)%32)
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(bV) < uint32(bU) {
		goto a0
	}
	bX = -1
	bY = bV
	bZ = aH
	aJ = 1
	b0 = aI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = bY | aK
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = int32(int64(bX<<(uint(bT)%32))^int64(bX)) & (bZ + aJ)
	aM = b1 + aL<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(aK) < uint32(b2) {
		bY = b2
		bZ = aL
		aJ = aJ + aK
		b0 = aM
		goto a1
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	q = b1 + int32(1)<<(uint(32-de)%32)<<2 + aL<<3
	C = aM
	D = g
	goto a
a0:
	if aG != 0 {
		goto a2
	}
	bW = 0
a3:
	q = aG + bW<<2 + aH<<3
	C = aI
	D = g
	goto a
a2:
	bW = int32(1) << (uint(bT) % 32)
	goto a3
X:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dg - b3
	q = E
	C = F
	D = g | b3
	goto a
Y:
	aN = b6
	goto Z
aa:
	b8 = b7 << (uint(b5) % 32)
	goto ab
ac:
	if aO != 0 {
		goto a4
	}
	cd = 0
a5:
	q = aO + cd<<2 + aP<<3
	C = aQ
	D = g
	goto a
a4:
	cd = int32(1) << (uint(ca) % 32)
	goto a5
}
func Fn6653(m *base.Module, l0 int32) {
	var ae uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cP, cQ, cR, cS, aU, cT, cU, cV, aV, af, cW, aW, cX, cY, cZ, c0 int32
	var d, aX, c1, c, ag, c2, c3, c4, c5, c6, c7, y, F, aY, aZ, ah int32
	var a0, c8, a1, z, g, a2, c9, A, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, a3, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var p, a4, dx, q, a5, Q, ai, dy, a6, a7, aj, a8, a9, ak, ba, G int32
	var dz, bb, dA, dB, al, dC, dD, dE, dF, dG, dH, H, bc, dI, bd, am int32
	var r, B, be, i, an, R, bf, dJ, bg, bh, S, dK, bi, bj, bk, bl int32
	var ao, ap, aq, ar, as, dL, at, T, dM, au, av, dN, bm, aw, dO, dP int32
	var dQ, dR, bn, dS, bo, dT, bp, bq, dU, dV, br, dW, dX, bs, dY, dZ int32
	var d0, d1, ax, d2, d3, bt, d4, d5, o, ay, d6, d7, U, d8, bu, bv int32
	var bw, az, bx, I, by, C, d9, ea, eb, ec, ed, bz, ee, ef, eg, eh int32
	var bA, ei, ej, ek, bB, el, em, bC, en, eo, ep, eq, er, es, bD, et int32
	var eu, V, bE, bF, bG, bH, ev, j, ew, ex, bI, aA, aB, ey, bJ, bK int32
	var bL, bM, D, h, bN, ez, e, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, bO, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, bP, eZ, aC, e0, e1, e2, s, bQ, bR, bS, bT, J, aD, e3, bU int32
	var e4, e5, e6, bV, e7, e8, bW, e9, bX, fa, fb, K, W, fc, fd, fe int32
	var ff, bY, fg, t, bZ, fh, fi, fj, b0, fk, fl, k, b1, b2, b3, L int32
	var b4, fm, b5, aE, u, E, b6, fn, X, fo, l, aF, Y, b7, fp, b8 int32
	var b9, Z, fq, ca, cb, cc, cd, aG, aH, aI, aJ, aK, fr, aL, aa, fs int32
	var aM, aN, ft, ce, cf, aO, fu, fv, fw, fx, cg, fy, ch, ci, fz, f int32
	var ab, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, cj, fT, fU, fV, fW, fX, fY, fZ, f0, ck, v, f1 int32
	var f2, f3, w, cl, cm, cn, co, N, aP, f4, cp, f5, f6, f7, cq, f8 int32
	var f9, cr, ga, cs, gb, gc, O, ac, gd, ge, gf, gg, ct, gh, x, cu int32
	var gi, gj, gk, cv, gl, gm, n, cw, cx, cy, gn, gp, cz, gq, ad, gr int32
	var cA, gs, cB, cC, gt, gu, cD, gv, gw, cE, gx, gy, gz, gA, aQ, gB int32
	var gC, cF, gD int32
	var cG, aR, cH, cI, gE, cJ, cK, P, aS, cL, cM, cN int64
	var cO, aT float64
	_, _, _, _, _, _, _, _ = dH, dM, d2, d4, eX, fs, gB, gD
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch cP {
	case 0:
		goto O
	case 1:
		goto P
	case 2, 3:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	aX = 0
	c1 = m.G0
	c = c1 - 48
	m.G0 = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ag {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	if ag == 3 {
		goto U
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+2308)))
	if cZ == 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if c0&1 != 0 {
		goto a
	}
	goto h
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(aU&-1048576)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+2308))
	if cU == 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if cV&1 != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if aV&3 != 0 {
		goto a
	}
	af = aV & -4
	if af == 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+38)))
	if cW == 3 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if aW == 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cX != 0 {
		goto h
	}
	goto a
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+776)))
	if cR == 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if cS&1 == 0 {
		goto h
	}
	goto a
y:
	gs = m.G1
	cB = 40
	*(*int32)(unsafe.Add(a, uint32(gs+cB))) = cA
	cC = 8530192
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt+cB)))
	m.StepsLeft = b - 1
	cD = Fn927(m, gu)
	a = m.M
	b = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, _consts[34]))
	if gv < 0 {
		goto V
	}
	m.StepsLeft = b - 1
	gw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cE = gw
W:
	gx = *(*int32)(unsafe.Add(a, _consts[35]))
	gy = *(*int32)(unsafe.Add(a, _consts[36]))
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if gz == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	gA = Fn1018(m, cC)
	a = m.M
	b = m.StepsLeft
	aQ = 25925896
	m.StepsLeft = b - 1
	gB = Fn985(m, cC, gA, 1, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aQ)
	a = m.M
	b = m.StepsLeft
X:
	m.StepsLeft = b - 1
	gC = Fn1018(m, cD)
	a = m.M
	b = m.StepsLeft
	cF = 25925896
	m.StepsLeft = b - 1
	gD = Fn985(m, cD, gC, 1, cF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = gy
	*(*int32)(unsafe.Add(a, _consts[35])) = gx
	if base.B2i32(cE == 0) == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cz = 0
	gq = m.G0
	ad = gq - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(ad))) = cz
	m.StepsLeft = b - 1
	gr = Fn10873(m, 8584077, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gr
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(y)+776))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(base.B2i32(ag != aY))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	aZ = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	ah = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	m.StepsLeft = b - 1
	a0 = Fn1044(m, aZ)
	a = m.M
	b = m.StepsLeft
	if a0 == aY {
		goto aa
	}
	dT = m.G1
	bp = 40
	*(*int32)(unsafe.Add(a, uint32(dT+bp))) = a0
	bq = 8530256
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU+bp)))
	m.StepsLeft = b - 1
	br = Fn927(m, dV)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, _consts[34]))
	if dW < 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	dX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bs = dX
ac:
	dY = *(*int32)(unsafe.Add(a, _consts[35]))
	dZ = *(*int32)(unsafe.Add(a, _consts[36]))
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if d0 == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	d1 = Fn1018(m, bq)
	a = m.M
	b = m.StepsLeft
	ax = 25925896
	m.StepsLeft = b - 1
	d2 = Fn985(m, bq, d1, 1, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ax)
	a = m.M
	b = m.StepsLeft
ad:
	m.StepsLeft = b - 1
	d3 = Fn1018(m, br)
	a = m.M
	b = m.StepsLeft
	bt = 25925896
	m.StepsLeft = b - 1
	d4 = Fn985(m, br, d3, 1, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = dZ
	*(*int32)(unsafe.Add(a, _consts[35])) = dY
	if base.B2i32(bs == 0) == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6&-1048576)+4))
	y = c7
	goto k
T:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = c4
	goto k
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	y = c3
	goto k
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = c5
	goto k
ag:
	cA = aN
	goto y
l:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	m.StepsLeft = b - 1
	Fn6652(m, gn, gp)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 48
	goto a
z:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if bu == 0 {
		goto t
	}
	bv = d + 328
	bw = *(*int32)(unsafe.Add(a, uint32(d)+312))
	az = bw + bu<<2
	bx = bw
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = bx
	by = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(I)))
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	m.StepsLeft = b - 1
	eb = m.T0[ea].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	if eb != 5 {
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ec {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	default:
		goto i
	}
am:
	d7 = m.G0
	U = d7 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(U))) = g
	m.StepsLeft = b - 1
	d8 = Fn10873(m, 8584077, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = d8
	base.Wasm_trap_unreachable()
	for {
	}
an:
	d5 = m.G0
	o = d5 - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8513126
	ay = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, ay, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, d6, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ay
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+376)))
	if c8 == 1 {
		goto ao
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	an = 0
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = R & 128
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = R & 15
	if bg == an {
		ap = an
		aq = an
		goto u
	}
	bh = m.G1
	S = bh + 52
	dK = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dK != bi&1073741823 {
		au = 63
		goto v
	}
	if R&3 != 1 {
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bj == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bj - 1
	av = 0
ap:
	if av != 0 {
		cA = av
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dN != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo == ah {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto l
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if a1 == 0 {
		goto z
	}
	z = a1
	g = aX
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = g << 2
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	A = *(*int32)(unsafe.Add(a, uint32(a2+c9)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch da {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	default:
		goto i
	}
ax:
	goto z
c:
	be = B + 1
	if uint32(be) < uint32(r) {
		z = r
		g = be
		goto as
	}
	goto ax
m:
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+140))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if a4 == dx {
		goto ay
	}
	bb = a4
az:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+136))
	*(*int32)(unsafe.Add(a, uint32(dA+bb<<2))) = A
	dB = *(*int32)(unsafe.Add(a, uint32(p)+140))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(p)+140)) = dB + al
	dC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(dE&-1048576)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+776))
	dH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dG)+444)), base.Ui32(al)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if g != H-al {
		goto aA
	}
	am = g
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = am
	r = am
	B = g - 1
	goto c
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(A+16)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+28)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv&-1048576)+4))
	if ds != dw {
		r = z
		B = g
		goto c
	}
	goto m
av:
	dk = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+28)))
	a3 = dm & -1048576
	dn = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dn != do {
		r = z
		B = g
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	if dp == dr {
		goto m
	}
	r = z
	B = g
	goto c
au:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(di&-1048576)+32))
	if df == dj {
		goto m
	}
	r = z
	B = g
	goto c
at:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+28)))
	if db == de {
		goto m
	}
	r = z
	B = g
	goto c
ay:
	q = p + 136
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a5 != 4 {
		goto aC
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto aD
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a6 = dy << 2
	if a6 != 0 {
		goto aE
	}
aF:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	G = a7
n:
	if G == 0 {
		goto an
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)+140))
	bb = dz
	goto az
C:
	m.StepsLeft = b - 1
	ba = Fn1064(m, a5, ak<<2)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	G = 1
	goto n
aH:
	aj = 1
	a8 = 3
	a9 = Q << (uint(a8) % 32)
	ak = Q<<(uint(aj)%32) | base.B2i32(uint32(a8) < uint32(aj<<(uint(0-base.I32_clz(a9-aj))%32)-a9))
	goto C
aC:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q == 0 {
		ak = 1
		goto C
	}
	if uint32(Q) <= 268435455 {
		goto aH
	}
	G = 0
	goto n
aD:
	G = 0
	goto n
aE:
	base.MemoryCopy(m, ai, int32(4), a6)
	goto aF
aG:
	G = 0
	goto n
aA:
	if H == 0 {
		goto j
	}
	if uint32(H) <= uint32(g) {
		goto am
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+124))
	dI = *(*int32)(unsafe.Add(a, uint32(bc+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(bc+a2))) = dI
	bd = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if bd == 0 {
		goto j
	}
	am = bd - 1
	goto aB
v:
	av = au
	goto ap
u:
	ar = i + 4
aI:
	ae++
	if ae&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	dL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ar))), base.Ui32(as), base.Ui32(ap)))
	if as != dL {
		goto aI
	}
	at = 0
	if base.B2i32(bg == at)|base.B2i32(bf == at) == at {
		goto aJ
	}
aK:
	T = 0
	if base.B2i32(dJ == T)&base.B2i32(T <= as) != 0 {
		au = T
		goto v
	}
	dM = base.AtomicNotify(m, ar, int32(0), int32(1))
	au = T
	goto v
B:
	if bf != 0 {
		goto aL
	}
aM:
	bk = bi << 1 & (R << 29) >> 31 & 2147483647
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ao
	if ao == bh+124 {
		ap = bk
		aq = S
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao-4))) = bl
	ap = bk
	aq = S
	goto u
aL:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = i + 16
	goto aM
aJ:
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = 0
	goto aK
aq:
	bm = 0
	aw = aX
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+aw)))
	dQ = *(*int32)(unsafe.Add(a, _consts[32]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+324))
	m.StepsLeft = b - 1
	m.T0[dR].(func(*base.Module, int32))(m, dP)
	a = m.M
	b = m.StepsLeft
	bn = bm + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bn) < uint32(dS) {
		bm = bn
		aw = aw + 4
		goto aN
	}
	goto ar
ab:
	bs = 0
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto af
t:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if bM == 0 {
		goto D
	}
	D = bM
	h = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = h << 2
	ez = *(*int32)(unsafe.Add(a, uint32(d)+136))
	e = *(*int32)(unsafe.Add(a, uint32(bN+ez)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch eA {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	default:
		goto i
	}
aT:
	goto t
E:
	cG = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = m.G0
	j = ev - 32
	m.G0 = j
	aR = *(*int64)(unsafe.Add(a, uint32(c+40)))
	if aR == cG {
		goto aU
	}
	cH = 0
	if cH < aR {
		goto aV
	}
	cI = cH
aW:
	cO = base.F64_div(base.F64_convert_i64_u(cI), float64(1e+09))
	aT = float64(1000)
	gE = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(cO, aT), aT), aT)), int64(1000000000))
	m.StepsLeft = b - 1
	ex = Fn914(m, 25349928, j+16)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		goto aX
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if 1000000000 <= bI {
		goto aY
	}
	aA = bI + base.I32_wrap_i64(gE)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA
	cJ = base.I64_trunc_sat_f64_s(cO)
	cK = *(*int64)(unsafe.Add(a, uint32(j)+16))
	P = cK + cJ
	aB = base.B2i32(cJ < 0) ^ base.B2i32(P < cK)
	if 1000000000 <= aA {
		goto aZ
	}
	if aB != 0 {
		goto F
	}
	cN = P
a0:
	*(*int64)(unsafe.Add(a, uint32(j))) = cN
	m.StepsLeft = b - 1
	bJ = Fn1039(m, bv, bH, j)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto G
	}
	if bJ != 73 {
		goto a1
	}
G:
	m.G0 = j + 32
	bK = *(*int32)(unsafe.Add(a, uint32(d)+312))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if bL != 0 {
		az = bK + bL<<2
		bx = bK
		goto ah
	}
	goto aT
a2:
	if by&1 == 0 {
		goto t
	}
	goto E
b:
	bG = I + 4
	if bG != az {
		I = bG
		goto A
	}
	goto a2
o:
	bE = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+32)), uint32(bE))
	bF = I + 4
	if bF != az {
		I = bF
		by = bE
		goto A
	}
	goto E
ai:
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(C+16)))
	et = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+28)))
	if es != eu {
		goto b
	}
	V = bD
	goto o
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(C+16)))
	el = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	em = *(*int32)(unsafe.Add(a, uint32(el+28)))
	bC = em & -1048576
	en = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if en != eo {
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(bC)+32))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	if ep == er {
		V = bB
		goto o
	}
	goto b
al:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ei = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej&-1048576)+4))
	if eh != ek {
		goto b
	}
	V = bA
	goto o
aj:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ee = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef&-1048576)+32))
	if ed != eg {
		goto b
	}
	V = bz
	goto o
a1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	ew = Fn1040(m, bv, bH)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cI = aR
	goto aW
aZ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA - 1000000000
	aS = P + 1
	ey = base.B2i32(aS < P)
	if aB|ey != 0 {
		goto F
	}
	if aS < P {
		goto a3
	}
	cL = aS
a4:
	if aB != 0 {
		goto a5
	}
	cM = cL
a6:
	cN = cM
	goto a0
a3:
	cL = 0
	goto a4
a5:
	cM = 1
	goto a6
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	b7 = Y & 128
	fp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b8 = Y & 15
	if b8 == aF {
		aH = aF
		aI = aF
		goto w
	}
	b9 = m.G1
	Z = b9 + 52
	fq = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if fq != ca&1073741823 {
		aM = 63
		goto x
	}
	if Y&3 != 1 {
		goto H
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cb == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cb - 1
	aN = 0
a7:
	if aN != 0 {
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ft != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah != ch {
		goto ba
	}
bb:
	ci = *(*int32)(unsafe.Add(a, uint32(F)+460))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+8)))
	if fz != 0 {
		goto l
	}
	f = ci
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch fB {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	default:
		goto i
	}
bh:
	goto j
bi:
	fn = m.G0
	X = fn - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	m.StepsLeft = b - 1
	fo = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fo
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	goto j
d:
	b6 = E + 1
	if uint32(b6) < uint32(u) {
		D = u
		h = b6
		goto aO
	}
	goto D
p:
	eX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F)+444)), base.Ui32(int32(1))))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bP
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = eZ
	aC = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e0 == aC {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615690
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+8)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+28)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV&-1048576)+4))
	if eS != eW {
		u = D
		E = h
		goto d
	}
	goto p
aR:
	eK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+8)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+28)))
	bO = eM & -1048576
	eN = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eN != eO {
		u = D
		E = h
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	if eP == eR {
		goto p
	}
	u = D
	E = h
	goto d
aQ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+28)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI&-1048576)+32))
	if eF == eJ {
		goto p
	}
	u = D
	E = h
	goto d
aP:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+28)))
	if eB == eE {
		goto p
	}
	u = D
	E = h
	goto d
I:
	L = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if h != L-1 {
		goto bl
	}
	aE = h
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aE
	u = aE
	E = h - 1
	goto d
J:
	if W&3 != 0 {
		goto q
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(W)+38)))
	if fc != 3 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4981(m, W, s)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+28)))
	if fe != 5 {
		goto q
	}
	ff = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = ff | 262144
	bY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bY&3 != 0 {
		goto q
	}
	fg = 4
	*(*uint8)(unsafe.Add(a, uint32(bY)+38)) = uint8(fg)
q:
	t = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if bZ == fh {
		goto bn
	}
	b0 = bZ
bo:
	fk = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(fk+b0<<2))) = e
	fl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = fl + 1
	goto I
f:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(K))
	W = J
	goto J
K:
	fa = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	K = fb
	goto f
bk:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e2)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ&-4)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if base.B2i32(bS == 0)|base.B2i32(e != bS) != 0 {
		W = bQ
		goto J
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bT
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if J&3 == bT {
		goto bp
	}
bq:
	K = 0
	goto f
bp:
	aD = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if aD != 0 {
		goto br
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if bW != 0 {
		bX = bW
		goto K
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if e9 != 0 {
		K = 8
		goto f
	}
	goto bq
br:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if e3 != 0 {
		goto bs
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if bV != 0 {
		bX = bV
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	K = e8
	goto f
bs:
	bU = *(*int32)(unsafe.Add(a, uint32(y)+776))
	e4 = *(*int32)(unsafe.Add(a, uint32(bU)+252))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	K = e5 + e6
	goto f
bt:
	m.StepsLeft = b - 1
	k = Fn4915(m, e)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto bu
	}
bv:
	goto I
bn:
	m.StepsLeft = b - 1
	fi = Fn3515(m, t+16, 1)
	a = m.M
	b = m.StepsLeft
	if fi == 0 {
		goto bt
	}
	fj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b0 = fj
	goto bo
bu:
	m.StepsLeft = b - 1
	Fn2610(m, k)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	if b1 != 0 {
		goto bw
	}
bx:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	if b2 != 0 {
		goto by
	}
bz:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if b3 != 0 {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2133(m, b1)
	a = m.M
	b = m.StepsLeft
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2133(m, b2)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2133(m, b3)
	a = m.M
	b = m.StepsLeft
	goto bB
bl:
	if L == 0 {
		goto bj
	}
	if uint32(L) <= uint32(h) {
		goto bi
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	fm = *(*int32)(unsafe.Add(a, uint32(b4+L<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(b4+bN))) = fm
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if b5 == 0 {
		goto bh
	}
	aE = b5 - 1
	goto bm
x:
	aN = aM
	goto a7
w:
	aJ = l + 4
bC:
	ae++
	if ae&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fr = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aJ))), base.Ui32(aK), base.Ui32(aH)))
	if aK != fr {
		goto bC
	}
	aL = 0
	if base.B2i32(b8 == aL)|base.B2i32(b7 == aL) == aL {
		goto bD
	}
bE:
	aa = 0
	if base.B2i32(fp == aa)&base.B2i32(aa <= aK) != 0 {
		aM = aa
		goto x
	}
	fs = base.AtomicNotify(m, aJ, int32(0), int32(1))
	aM = aa
	goto x
H:
	if b7 != 0 {
		goto bF
	}
bG:
	cc = ca << 1 & (Y << 29) >> 31 & 2147483647
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aG
	if aG == b9+124 {
		aH = cc
		aI = Z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aG-4))) = cd
	aH = cc
	aI = Z
	goto w
bF:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = l + 16
	goto bG
bD:
	*(*int32)(unsafe.Add(a, uint32(aI)+80)) = 0
	goto bE
a8:
	ce = 0
	cf = ce
	aO = ce
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+aO)))
	fw = *(*int32)(unsafe.Add(a, _consts[32]))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+324))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32))(m, fv)
	a = m.M
	b = m.StepsLeft
	cg = cf + 1
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cg) < uint32(fy) {
		cf = cg
		aO = aO + 4
		goto bH
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto bb
e:
	if fA&1 == 0 {
		f = ab
		goto bc
	}
	goto l
r:
	fY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ab
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = f
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+472))
	*(*int32)(unsafe.Add(a, uint32(F)+472)) = f0 - 1
	ck = 4
	v = f - ck
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if f1 == v+ck {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615690
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	fQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+8)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+28)))
	cj = fS & -1048576
	fT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fT != fU {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	if fV != fX {
		goto e
	}
	goto r
bg:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	fM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+8)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+28)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO&-1048576)+4))
	if fL == fP {
		goto r
	}
	goto e
be:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	fH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+8)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+28)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ&-1048576)+32))
	if fG == fK {
		goto r
	}
	goto e
bd:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+8)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+28)))
	if fC == fF {
		goto r
	}
	goto e
L:
	goto e
M:
	if ac&3 != 0 {
		goto s
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+38)))
	if gd != 3 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4981(m, ac, w)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+28)))
	if gf != 5 {
		goto s
	}
	gg = *(*int32)(unsafe.Add(a, uint32(w)+44))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = gg | 262144
	ct = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ct&3 != 0 {
		goto s
	}
	gh = 4
	*(*uint8)(unsafe.Add(a, uint32(ct)+38)) = uint8(gh)
s:
	x = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if cu == gi {
		goto bJ
	}
	cv = cu
bK:
	gl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(gl+cv<<2))) = v
	gm = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = gm + 1
	goto L
g:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(O))
	ac = N
	goto M
N:
	gb = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	O = gc
	goto g
bI:
	f2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f3)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl&-4)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if base.B2i32(cn == 0)|base.B2i32(v != cn) != 0 {
		ac = cl
		goto M
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = co
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N&3 == co {
		goto bL
	}
bM:
	O = 0
	goto g
bL:
	aP = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aP != 0 {
		goto bN
	}
	cr = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if cr != 0 {
		cs = cr
		goto N
	}
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ga != 0 {
		O = 8
		goto g
	}
	goto bM
bN:
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if f4 != 0 {
		goto bO
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if cq != 0 {
		cs = cq
		goto N
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	O = f9
	goto g
bO:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+776))
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+252))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cp)+112))
	O = f6 + f7
	goto g
bP:
	m.StepsLeft = b - 1
	n = Fn4915(m, v)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto bQ
	}
bR:
	goto L
bJ:
	m.StepsLeft = b - 1
	gj = Fn3515(m, x+16, 1)
	a = m.M
	b = m.StepsLeft
	if gj == 0 {
		goto bP
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cv = gk
	goto bK
bQ:
	m.StepsLeft = b - 1
	Fn2610(m, n)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	if cw != 0 {
		goto bS
	}
bT:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	if cx != 0 {
		goto bU
	}
bV:
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if cy != 0 {
		goto bW
	}
bX:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn2133(m, cw)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2133(m, cx)
	a = m.M
	b = m.StepsLeft
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2133(m, cy)
	a = m.M
	b = m.StepsLeft
	goto bX
V:
	cE = 0
	goto W
Y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn6905(m *base.Module, l0 int32, l1 int32) {
	var q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dS, c, r, G, bC, dT, bD, bE, H, dU, bF, bG, bH, bI, aj int32
	var ak, al, am, an, dV, ao, I, dW, ap, aq, dX, bJ, ar, dY, dZ, d0 int32
	var d1, bK, d2, y, d3, bL, d4, bM, bN, bO, bP, d5, d6, d, J, bQ int32
	var as, bR, d7, K, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bS, ei int32
	var ej, at, au, ek, el, em, bT, en, bU, w, eo, ep, e, eq, av, aw int32
	var er, ax, bV, L, es, bW, ay, et, az, eu, bX, N, ev, ew, bY, bZ int32
	var ex, s, g, ey, aA, ez, eA, b0, eB, eC, b1, eD, b2, eE, O, eF int32
	var eG, eH, eI, P, b3, eJ, b4, b5, p, eK, eL, n, i, b6, aB, b7 int32
	var b8, aC, aD, b9, ca, eM, aE, cb, aF, Q, cc, eN, cd, ce, R, eO int32
	var cf, cg, ch, ci, aG, aH, aI, aJ, aK, eP, aL, S, eQ, aM, aN, eR int32
	var f, j, cj, aO, ck, cl, aP, aQ, cm, cn, eS, aR, co, aS, T, cp int32
	var eT, cq, cr, U, eU, cs, ct, cu, cv, aT, aU, aV, aW, aX, eV, aY int32
	var V, eW, aZ, a0, z, cw, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, t, u, e9, a1, a2, fa, fb, cx, fc, fd, fe, a3, ff, h int32
	var fg, a4, fh, fi, cy, fj, fk, cz, fl, cA, fm, W, fn, fo, fp, fq int32
	var cB, cC, fr, fs, a5, ft, fu, a6, cD, cE, fv, fw, fx, cF, cG, fy int32
	var cH, X, a7, cI, a8, fz, cJ, fA, cK, fB, fC, cL, fD, fE, fF, cM int32
	var cN, cO, cP, k, fG, A, fH, cQ, fI, cR, cS, cT, cU, fJ, cV, fK int32
	var fL, fM, cW, fN, fO, cX, fP, fQ, fR, cY, fS, a9, Y, cZ, fT, c0 int32
	var c1, Z, fU, c2, c3, c4, c5, ba, bb, bc, bd, be, fV, bf, aa, fW int32
	var bg, bh, c6, l, fX, B, fY, c7, fZ, c8, c9, da, db, f0, dc, f1 int32
	var f2, f3, dd, f4, f5, de, f6, f7, f8, df, f9, bi, ab, dg, ga, dh int32
	var di, ac, gb, dj, dk, dl, dm, bj, bk, bl, bm, bn, gc, bo, ad, gd int32
	var bp, bq, dn, ge, do, gf, dp, x, dq, gg, o, ae, D, br, dr, ds int32
	var bs, bt, bu, bv, af, gh, dt, du, dv, gi, dw, dx, dy, gj, bw, dz int32
	var dA, bx, ag, gk, dB, dC, gl, gm, by, dD, ah, gn, dE, gp, gq, gr int32
	var gs, v, bz, gt, E, gu, dF, dG, gv, gw, dH, gx, gy, dI, gz, gA int32
	var gB, gC, bA, gD, gE, dJ, gF, ai, gG, dK, gH, gI, dL, gJ, gK, dM int32
	var gL, gM, gN, gO, bB, gP, gQ, dN, gR int32
	var C, dO, dP, dQ, dR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dW, es, eQ, eW, fF, fL, fN, fQ, fS, fW, f2, f4, f7, f9, gd, gD
	_, _, _ = gF, gP, gR
	F = 0
	dS = m.G0
	c = dS - 144
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	bC = G & 128
	dT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bD = G & 15
	if bD == F {
		ak = F
		al = F
		goto i
	}
	bE = m.G1
	H = bE + 52
	dU = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dU != bF&1073741823 {
		ap = 63
		goto j
	}
	if G&3 != 1 {
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bG == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bG - 1
	aq = 0
I:
	if aq == 0 {
		goto J
	}
	E = aq
d:
	gu = m.G1
	dF = 40
	*(*int32)(unsafe.Add(a, uint32(gu+dF))) = E
	dG = 8530192
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv+dF)))
	m.StepsLeft = b - 1
	dH = Fn927(m, gw)
	a = m.M
	b = m.StepsLeft
	gx = *(*int32)(unsafe.Add(a, _consts[34]))
	if gx < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	gy = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dI = gy
L:
	gz = *(*int32)(unsafe.Add(a, _consts[35]))
	gA = *(*int32)(unsafe.Add(a, _consts[36]))
	gB = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if gB == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	gC = Fn1018(m, dG)
	a = m.M
	b = m.StepsLeft
	bA = 25925896
	m.StepsLeft = b - 1
	gD = Fn985(m, dG, gC, 1, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bA)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	gE = Fn1018(m, dH)
	a = m.M
	b = m.StepsLeft
	dJ = 25925896
	m.StepsLeft = b - 1
	gF = Fn985(m, dH, gE, 1, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = gA
	*(*int32)(unsafe.Add(a, _consts[35])) = gz
	if base.B2i32(dI == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dK = 8530256
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH+40)))
	m.StepsLeft = b - 1
	dL = Fn927(m, gI)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, _consts[34]))
	if gJ < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	gK = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dM = gK
Q:
	gL = *(*int32)(unsafe.Add(a, _consts[35]))
	gM = *(*int32)(unsafe.Add(a, _consts[36]))
	gN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if gN == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	gO = Fn1018(m, dK)
	a = m.M
	b = m.StepsLeft
	bB = 25925896
	m.StepsLeft = b - 1
	gP = Fn985(m, dK, gO, 1, bB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bB)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	gQ = Fn1018(m, dL)
	a = m.M
	b = m.StepsLeft
	dN = 25925896
	m.StepsLeft = b - 1
	gR = Fn985(m, dL, gQ, 1, dN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = gM
	*(*int32)(unsafe.Add(a, _consts[35])) = gL
	if base.B2i32(dM == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gG = m.G1
	*(*int32)(unsafe.Add(a, uint32(gG+40))) = ai
	goto C
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608750
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gs = m.G0
	v = gs - 1056
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 8483970
	bz = v + 32
	m.StepsLeft = b - 1
	Fn3720(m, bz, 8452071, v+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	gt = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, gt, 8631474, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bz
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gr = m.G1
	*(*int32)(unsafe.Add(a, uint32(gr+40))) = dp
	goto C
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = ap
	goto I
i:
	am = r + 4
Y:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	dV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(am))), base.Ui32(an), base.Ui32(ak)))
	if an != dV {
		goto Y
	}
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(bC == ao) == ao {
		goto Z
	}
aa:
	I = 0
	if base.B2i32(dT == I)&base.B2i32(I <= an) != 0 {
		ap = I
		goto j
	}
	dW = base.AtomicNotify(m, am, int32(0), int32(1))
	ap = I
	goto j
B:
	if bC != 0 {
		goto ab
	}
ac:
	bH = bF << 1 & (G << 29) >> 31 & 2147483647
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aj
	if aj == bE+124 {
		ak = bH
		al = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = bI
	ak = bH
	al = H
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = r + 16
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(al)+80)) = 0
	goto aa
J:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dX != 0 {
		goto ad
	}
ae:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+62)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(d3)
	bL = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3626
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3627
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	d4 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if d4 != 49 {
		P = -6
		goto g
	}
	if c == 0 {
		P = -2
		goto g
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bN == bM {
		goto af
	}
	bP = bN
ag:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d5 == 0 {
		goto ah
	}
ai:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	d = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, d6, 1, 5836)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		P = -4
		goto g
	}
	J = 0
	base.MemoryFill(m, d+8, J, int32(5828))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bQ = 15
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bQ
	as = 32768
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 5
	bR = 32767
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bR
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = 2
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d7, as, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	ed = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, ea, eb, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+76))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, ee, ef, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eh
	bS = 16384
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = bS
	ei = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	at = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, ei, bS, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au << (uint(K) % 32)
	ek = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if ek == J {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if el == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if em == 0 {
		goto k
	}
	if at != 0 {
		goto aj
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 666
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8396142
	m.StepsLeft = b - 1
	Fn10847(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = -4
ak:
	if b3 != 0 {
		goto l
	}
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(eJ)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b4 == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = b5
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eK)))))
	if eL == 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n
	i = n + 20
	m.StepsLeft = b - 1
	b6 = Fn1044(m, i)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		ai = b6
		goto e
	}
	aB = 0
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if 4 <= uint32(b7) {
		goto am
	}
	ca = aB
an:
	eM = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = eM + aE
	*(*uint8)(unsafe.Add(a, uint32(c)+126)) = uint8(ca)
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(aE)
	cb = aE
ao:
	aF = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = Q & 128
	eN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = Q & 15
	if cd == aF {
		aH = aF
		aI = aF
		goto n
	}
	ce = m.G1
	R = ce + 52
	eO = *(*int32)(unsafe.Add(a, uint32(R)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eO != cf&1073741823 {
		aM = 63
		goto o
	}
	if Q&3 != 1 {
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cg == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cg - 1
	aN = 0
ap:
	if aN != 0 {
		E = aN
		goto d
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	switch eR {
	case 0, 2, 4, 6, 8, 9, 10:
		goto U
	case 1:
		goto aq
	case 3:
		goto ar
	case 5, 7:
		goto as
	default:
		goto f
	}
ad:
	bJ = 0
	ar = F
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+ar)))
	d0 = *(*int32)(unsafe.Add(a, _consts[32]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+324))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32))(m, dZ)
	a = m.M
	b = m.StepsLeft
	bK = bJ + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bK) < uint32(d2) {
		bJ = bK
		ar = ar + 4
		goto at
	}
	goto ae
l:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if ge == 1 {
		goto au
	}
av:
	do = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bL != do {
		goto aw
	}
ax:
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	dp = Fn1044(m, gf)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		goto W
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+292))
	gg = *(*int32)(unsafe.Add(a, uint32(x)+296))
	if dq == gg {
		goto ay
	}
	dE = dq
az:
	gp = *(*int32)(unsafe.Add(a, uint32(x)+288))
	*(*int32)(unsafe.Add(a, uint32(gp+dE<<2))) = l0
	gq = *(*int32)(unsafe.Add(a, uint32(x)+292))
	*(*int32)(unsafe.Add(a, uint32(x)+292)) = gq + 1
	m.G0 = c + 144
	m.StepsLeft = b
	return
g:
	b3 = P
	goto ak
af:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	bO = 6566
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	bP = bO
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 6567
	goto ai
aj:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = 1
	en = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = au + at
	bU = 3
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = au*bU - bU
	w = -2
	if c == bT {
		s = w
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eo == 0 {
		s = w
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ep == 0 {
		s = w
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e == 0 {
		s = w
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq != c {
		s = w
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch av - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		s = w
		goto c
	default:
	}
	if av == 666 {
		goto E
	}
	if av != 42 {
		s = w
		goto c
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = er
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ax < aw {
		goto aA
	}
	L = ax
aB:
	es = base.B2i32(L == 2)
	if L == 2 {
		goto aC
	}
	bW = 42
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bW
	if L == 2 {
		goto aE
	}
	az = 0
	m.StepsLeft = b - 1
	eu = Fn10855(m, az, az, az)
	a = m.M
	b = m.StepsLeft
	bX = eu
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bX
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = -2
	ev = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if ev == N {
		goto aG
	}
	bY = N
aH:
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = 0
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(e)+2872)) = 25921752
	*(*int32)(unsafe.Add(a, uint32(e)+2860)) = 25921732
	*(*int32)(unsafe.Add(a, uint32(e)+2848)) = 25921712
	*(*int32)(unsafe.Add(a, uint32(e)+2864)) = e + 2684
	*(*int32)(unsafe.Add(a, uint32(e)+2852)) = e + 2440
	*(*int32)(unsafe.Add(a, uint32(e)+2840)) = e + 148
	m.StepsLeft = b - 1
	Fn10860(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = bY
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 2
	ex = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = ex
	s = N
c:
	if s == 0 {
		goto aI
	}
aJ:
	P = s
	goto g
aA:
	bV = 0 - ax
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bV
	L = bV
	goto aB
aC:
	bW = 57
	goto aD
aE:
	ay = 0
	m.StepsLeft = b - 1
	et = Fn10856(m, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	bX = et
	goto aF
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	bY = ew
	goto aH
aI:
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ey << (uint(aA) % 32)
	ez = *(*int32)(unsafe.Add(a, uint32(g)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+76))
	b0 = 2
	eB = 0
	*(*uint16)(unsafe.Add(a, uint32(ez+eA<<(uint(aA)%32)-b0))) = uint16(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(g)+76))
	b1 = eC<<(uint(aA)%32) - b0
	if b1 != 0 {
		goto aK
	}
aL:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = b2
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))) = dO
	dP = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g)+116)) = dP
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = dO
	*(*int64)(unsafe.Add(a, uint32(g)+92)) = dP
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = b2
	eE = *(*int32)(unsafe.Add(a, uint32(g)+132))
	O = eE * 12
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(O)+uint32(_consts[47]))))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = eF
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(O)+uint32(_consts[48]))))
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = eG
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(O)+uint32(_consts[49]))))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = eH
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(O)+uint32(_consts[50]))))
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = eI
	goto aJ
aK:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+68))
	base.MemoryFill(m, eD, int32(0), b1)
	goto aL
m:
	dn = p + 8
	if dn != b5+b4<<3 {
		p = dn
		goto al
	}
	goto l
am:
	switch b7 - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		aC = 0
		aD = aB
		goto p
	default:
		goto f
	}
	ca = 1
	goto an
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+126)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+125)) = uint8(aC)
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(b9)
	cb = b9
	goto ao
aN:
	b8 = 1
	aC = b8
	aD = b8
	goto p
aM:
	aC = 1
	aD = aB
	goto p
o:
	aN = aM
	goto ap
n:
	aJ = n + 24
aO:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aJ))), base.Ui32(aK), base.Ui32(aH)))
	if aK != eP {
		goto aO
	}
	aL = 0
	if base.B2i32(cd == aL)|base.B2i32(cc == aL) == aL {
		goto aP
	}
aQ:
	S = 0
	if base.B2i32(eN == S)&base.B2i32(S <= aK) != 0 {
		aM = S
		goto o
	}
	eQ = base.AtomicNotify(m, aJ, int32(0), int32(1))
	aM = S
	goto o
D:
	if cc != 0 {
		goto aR
	}
aS:
	ch = cf << 1 & (Q << 29) >> 31 & 2147483647
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aG
	if aG == ce+124 {
		aH = ch
		aI = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aG-4))) = ci
	aH = ch
	aI = R
	goto n
aR:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = n + 36
	goto aS
aP:
	*(*int32)(unsafe.Add(a, uint32(aI)+80)) = 0
	goto aQ
h:
	if cb == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	c6 = Fn1044(m, i)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		ai = c6
		goto e
	}
	l = n + 44
	fX = m.G0
	B = fX - 16
	m.G0 = B
	fY = *(*int32)(unsafe.Add(a, uint32(l)))
	c7 = fY - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fZ == 0 {
		goto q
	}
	c8 = n + 48
	c9 = *(*int32)(unsafe.Add(a, uint32(c+120)))
	da = c9 + 8
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+16)))
	if 4 <= uint32(db) {
		goto aT
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f0
	dc = B + 8
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn6900(m, da, dc, f1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f2 = Fn5928(m, dc)
	a = m.M
	b = m.StepsLeft
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = 1
	if uint32(f3-dd) <= uint32(dd) {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
q:
	m.G0 = B + 16
	bi = 0
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	dg = ab & 128
	ga = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dh = ab & 15
	if dh == bi {
		bk = bi
		bl = bi
		goto r
	}
	di = m.G1
	ac = di + 52
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gb != dj&1073741823 {
		bp = 63
		goto s
	}
	if ab&3 != 1 {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if dk == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dk - 1
	bq = 0
aW:
	if bq != 0 {
		E = bq
		goto d
	}
	goto m
as:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
	j = f + 20
	m.StepsLeft = b - 1
	cj = Fn1044(m, j)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		ai = cj
		goto e
	}
	aO = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 4 <= uint32(ck) {
		goto aX
	}
	cn = aO
aY:
	eS = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = eS + aR
	*(*uint8)(unsafe.Add(a, uint32(c)+142)) = uint8(cn)
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(aR)
	co = aR
aZ:
	aS = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	cp = T & 128
	eT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cq = T & 15
	if cq == aS {
		aU = aS
		aV = aS
		goto t
	}
	cr = m.G1
	U = cr + 52
	eU = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eU != cs&1073741823 {
		aZ = 63
		goto u
	}
	if T&3 != 1 {
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ct == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ct - 1
	a0 = 0
a0:
	if a0 != 0 {
		E = a0
		goto d
	}
	z = f + 8
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch cw {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
		goto a5
	case 5:
		goto a6
	case 6:
		goto a7
	case 7:
		goto a8
	case 8:
		goto a9
	case 9:
		goto ba
	case 10:
		goto bb
	default:
		goto f
	}
ar:
	m.StepsLeft = b - 1
	Fn6906(m, p, c)
	a = m.M
	b = m.StepsLeft
	goto h
aq:
	m.StepsLeft = b - 1
	Fn6906(m, p, c)
	a = m.M
	b = m.StepsLeft
	goto h
aX:
	switch ck - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		aP = aO
		aQ = 0
		goto v
	default:
		goto f
	}
	cn = 1
	goto aY
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+142)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+141)) = uint8(aQ)
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(cm)
	co = cm
	goto aZ
bd:
	cl = 1
	aP = cl
	aQ = cl
	goto v
bc:
	aP = aO
	aQ = 1
	goto v
u:
	a0 = aZ
	goto a0
t:
	aW = f + 24
be:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	eV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aW))), base.Ui32(aX), base.Ui32(aU)))
	if aX != eV {
		goto be
	}
	aY = 0
	if base.B2i32(cq == aY)|base.B2i32(cp == aY) == aY {
		goto bf
	}
bg:
	V = 0
	if base.B2i32(eT == V)&base.B2i32(V <= aX) != 0 {
		aZ = V
		goto u
	}
	eW = base.AtomicNotify(m, aW, int32(0), int32(1))
	aZ = V
	goto u
G:
	if cp != 0 {
		goto bh
	}
bi:
	cu = cs << 1 & (T << 29) >> 31 & 2147483647
	cv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aT
	if aT == cr+124 {
		aU = cu
		aV = U
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aT-4))) = cv
	aU = cu
	aV = U
	goto t
bh:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = f + 36
	goto bi
bf:
	*(*int32)(unsafe.Add(a, uint32(aV)+80)) = 0
	goto bg
b:
	u = t << 1
	e9 = base.B2i32(5000 < uint32(u))
	if 5000 < uint32(u) {
		goto bj
	}
	a1 = u
bk:
	m.StepsLeft = b - 1
	a2 = Fn1061(m, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a2
	if a2 == 0 {
		goto w
	}
	if cw == 0 {
		goto X
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	switch fa - 1 {
	case 0, 1, 2, 3, 5, 7, 8, 9:
		goto bl
	case 4, 6:
		goto bm
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	t = int32(uint32(e8) >> 1)
	goto b
bb:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602982
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = e6
	goto b
a6:
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	t = int32(uint32(e5) >> 1)
	goto b
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = e3
	goto b
a4:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	t = e2
	goto b
a3:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = e0
	goto b
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	t = eZ
	goto b
a1:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = eX
	goto b
bj:
	a1 = t & 2147483647
	goto bk
w:
	cO = 0
	if base.B2i32(f == cO)|base.B2i32(co == cO) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cP = Fn1044(m, j)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		ai = cP
		goto e
	}
	k = f + 44
	fG = m.G0
	A = fG - 16
	m.G0 = A
	fH = *(*int32)(unsafe.Add(a, uint32(k)))
	cQ = fH - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto x
	}
	fI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fI == 0 {
		goto x
	}
	cR = f + 48
	cS = *(*int32)(unsafe.Add(a, uint32(c+136)))
	cT = cS + 8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	if 4 <= uint32(cU) {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fJ
	cV = A + 8
	fK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn6900(m, cT, cV, fK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fL = Fn5928(m, cV)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cW = 1
	if uint32(fM-cW) <= uint32(cW) {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
x:
	m.G0 = A + 16
	a9 = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	cZ = Y & 128
	fT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c0 = Y & 15
	if c0 == a9 {
		bb = a9
		bc = a9
		goto y
	}
	c1 = m.G1
	Z = c1 + 52
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fU != c2&1073741823 {
		bg = 63
		goto z
	}
	if Y&3 != 1 {
		goto H
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c3 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c3 - 1
	bh = 0
bq:
	if bh != 0 {
		E = bh
		goto d
	}
	goto h
a:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cN
	if cM == cN {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto w
br:
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = base.B2i32(u != -1)
	if u != -1 {
		goto bs
	}
bt:
	cB = base.B2i32(u != -1)
bu:
	if cB == 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1 - cC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cC + a2
	fr = *(*int32)(unsafe.Add(a, uint32(p)))
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fr)))))
	if fs == 1 {
		goto a
	}
	a5 = e9
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ft = Fn6455(m, c)
	a = m.M
	b = m.StepsLeft
	switch ft - 1 {
	case 0:
		goto bw
	case 1:
		cE = a5
		goto bx
	case 2:
		goto a
	default:
	}
	if a5 == 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	a6 = Fn1064(m, fu, u)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - cD
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 + cD
	cE = 0
bx:
	fv = *(*int32)(unsafe.Add(a, uint32(p)))
	fw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fv)))))
	if fw != 1 {
		a5 = cE
		goto bv
	}
	goto a
bl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	goto br
by:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609842
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cx
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if fd == 1 {
		goto bz
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a3
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(a3)
	m.StepsLeft = b - 1
	ff = Fn10848(m, c)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		goto by
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = fg << (uint(a4) % 32)
	fh = *(*int32)(unsafe.Add(a, uint32(h)+68))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+76))
	cy = 2
	fj = 0
	*(*uint16)(unsafe.Add(a, uint32(fh+fi<<(uint(a4)%32)-cy))) = uint16(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(h)+76))
	cz = fk<<(uint(a4)%32) - cy
	if cz != 0 {
		goto bA
	}
bB:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = cA
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))) = dQ
	dR = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h)+116)) = dR
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = dQ
	*(*int64)(unsafe.Add(a, uint32(h)+92)) = dR
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = cA
	fm = *(*int32)(unsafe.Add(a, uint32(h)+132))
	W = fm * 12
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[47]))))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = fn
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[48]))))
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = fo
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[49]))))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = fp
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[50]))))
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = fq
	goto bt
bz:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(fe)
	cB = fc
	goto bu
bA:
	fl = *(*int32)(unsafe.Add(a, uint32(h)+68))
	base.MemoryFill(m, fl, int32(0), cz)
	goto bB
bw:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cH = (cF-cG)&3 + cG + fy<<2
	m.StepsLeft = b - 1
	X = Fn1064(m, fx, cH)
	a = m.M
	b = m.StepsLeft
	if X == cF {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(X))) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = X
	cI = X + a7
	a8 = (0 - a7) & 3
	if a8 != 0 {
		goto bC
	}
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cJ = fz << 2
	if cJ != 0 {
		goto bE
	}
bF:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cK)
	fB = *(*int32)(unsafe.Add(a, uint32(p)))
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fB)))))
	if fC == cK {
		goto a
	}
	cL = c + 128
	m.StepsLeft = b - 1
	Fn5930(m, cL, c+132, cH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn5928(m, p+4)
	a = m.M
	b = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m.StepsLeft = b - 1
	fF = Fn5928(m, cL)
	a = m.M
	b = m.StepsLeft
	goto a
bC:
	base.MemoryFill(m, cI, int32(0), a8)
	goto bD
bE:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	base.MemoryCopy(m, cI+a8, fA, cJ)
	goto bF
bG:
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fO
	cX = A + 12
	fP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn6901(m, cT, cX, fP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fQ = Fn5928(m, cX)
	a = m.M
	b = m.StepsLeft
	fR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = 1
	if uint32(fR-cY) <= uint32(cY) {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto x
bn:
	switch cU - 4 {
	case 0, 1, 2, 3, 5:
		goto bG
	case 4:
		goto bJ
	case 6:
		goto bK
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	fN = Fn5928(m, cR)
	a = m.M
	b = m.StepsLeft
	goto bp
bH:
	m.StepsLeft = b - 1
	fS = Fn5928(m, cR)
	a = m.M
	b = m.StepsLeft
	goto bI
z:
	bh = bg
	goto bq
y:
	bd = f + 24
bL:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	fV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bd))), base.Ui32(be), base.Ui32(bb)))
	if be != fV {
		goto bL
	}
	bf = 0
	if base.B2i32(c0 == bf)|base.B2i32(cZ == bf) == bf {
		goto bM
	}
bN:
	aa = 0
	if base.B2i32(fT == aa)&base.B2i32(aa <= be) != 0 {
		bg = aa
		goto z
	}
	fW = base.AtomicNotify(m, bd, int32(0), int32(1))
	bg = aa
	goto z
H:
	if cZ != 0 {
		goto bO
	}
bP:
	c4 = c2 << 1 & (Y << 29) >> 31 & 2147483647
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ba
	if ba == c1+124 {
		bb = c4
		bc = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ba-4))) = c5
	bb = c4
	bc = Z
	goto y
bO:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = f + 36
	goto bP
bM:
	*(*int32)(unsafe.Add(a, uint32(bc)+80)) = 0
	goto bN
bQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f5
	de = B + 12
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn6901(m, da, de, f6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f7 = Fn5928(m, de)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	df = 1
	if uint32(f8-df) <= uint32(df) {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	goto q
aT:
	switch db - 4 {
	case 0, 1, 2, 3, 5:
		goto bQ
	case 4:
		goto bT
	case 6:
		goto bU
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	f4 = Fn5928(m, c8)
	a = m.M
	b = m.StepsLeft
	goto aV
bR:
	m.StepsLeft = b - 1
	f9 = Fn5928(m, c8)
	a = m.M
	b = m.StepsLeft
	goto bS
s:
	bq = bp
	goto aW
r:
	bm = n + 24
bV:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	gc = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bm))), base.Ui32(bn), base.Ui32(bk)))
	if bn != gc {
		goto bV
	}
	bo = 0
	if base.B2i32(dh == bo)|base.B2i32(dg == bo) == bo {
		goto bW
	}
bX:
	ad = 0
	if base.B2i32(ga == ad)&base.B2i32(ad <= bn) != 0 {
		bp = ad
		goto s
	}
	gd = base.AtomicNotify(m, bm, int32(0), int32(1))
	bp = ad
	goto s
F:
	if dg != 0 {
		goto bY
	}
bZ:
	dl = dj << 1 & (ab << 29) >> 31 & 2147483647
	dm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bj
	if bj == di+124 {
		bk = dl
		bl = ac
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bj-4))) = dm
	bk = dl
	bl = ac
	goto r
bY:
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = n + 36
	goto bZ
bW:
	*(*int32)(unsafe.Add(a, uint32(bl)+80)) = 0
	goto bX
au:
	m.StepsLeft = b - 1
	Fn10847(m, c)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	o = x + 288
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if ae != 4 {
		goto b0
	}
	m.StepsLeft = b - 1
	bw = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto b1
	}
	dz = 4
	dA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dA != 0 {
		goto b2
	}
	by = dz
	dD = 0
b3:
	m.StepsLeft = b - 1
	Fn6665(m, by, by+dD<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
b4:
	ah = 1
A:
	if ah == 0 {
		goto V
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)+292))
	dE = gn
	goto az
b0:
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D == 0 {
		goto b5
	}
	if 268435455 < uint32(D) {
		goto b6
	}
	br = 1
	dr = 3
	ds = D << (uint(dr) % 32)
	bs = D
	bt = D<<(uint(br)%32) | base.B2i32(uint32(dr) < uint32(br<<(uint(0-base.I32_clz(ds-br))%32)-ds))
b7:
	m.StepsLeft = b - 1
	bu = Fn1061(m, bt<<2)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto b8
	}
	if bs == 0 {
		goto b9
	}
	bv = bu
	af = ae
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = gh
	dt = 4
	du = af + dt
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dw = dv + gi<<2
	if uint32(du) < uint32(dw) {
		bv = bv + dt
		af = du
		goto ca
	}
	dx = dv
	dy = dw
cb:
	m.StepsLeft = b - 1
	Fn6665(m, dx, dy)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1062(m, gj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	goto b4
b5:
	bs = 0
	bt = 1
	goto b7
b6:
	ah = 0
	goto A
b8:
	ah = 0
	goto A
b9:
	dx = ae
	dy = ae + bs<<2
	goto cb
b1:
	ah = 0
	goto A
b2:
	bx = bw
	ag = dz
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(bx))) = gk
	dB = 4
	dC = ag + dB
	if uint32(dC) < uint32(dA<<2+4) {
		bx = bx + dB
		ag = dC
		goto cc
	}
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	gm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = gl
	dD = gm
	goto b3
K:
	dI = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	dM = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, e, ah, ai, x, bR, bS, bT, aj, y, bU, ak, l, bV, bW, al int32
	var am, an, bX, bY, bZ, ao, ap, aq, b0, z, b1, b2, b3, A, B, ar int32
	var b4, C, as, at, au, av, b5, b6, aw, b7, b8, ax, ay, D, b9, E int32
	var ca, cb, cc, F, az, cd, aA, G, aB, aC, aD, aE, ce, cf, cg, aF int32
	var aG, H, ch, aH, I, o, p, n, ci, cj, J, ck, cl, cm, K, aI int32
	var cn, aJ, L, aK, aL, aM, aN, co, cp, cq, cr, aO, N, cs, aP, q int32
	var aQ, aR, ct, cu, aS, aT, aU, aV, cv, s, cw, cx, cy, O, aW, cz int32
	var aX, P, aY, aZ, a0, a1, cA, cB, cC, a2, a3, Q, cD, a4, g, a5 int32
	var a6, cE, d, cF, cG, cH, R, a7, a8, cI, t, cJ, cK, cL, S, cM int32
	var h, a9, cN, cO, cP, ba, cQ, bb, f, cR, bc, bd, be, bf, bg, bh int32
	var bi, bj, cS, T, cT, cU, cV, bk, cW, bl, U, bm, bn, bo, bp, cX int32
	var cY, cZ, bq, br, V, c0, u, W, c1, bs, X, c2, c3, bt, Y, c4 int32
	var i, bu, c5, c6, c7, bv, c8, Z, bw, bx, c9, da, by, db, bz, aa int32
	var dc, j, bA, dd, de, df, bB, dg, ab, bC, bD, dh, di, dj, dk, ac int32
	var dl, bE, ad, bF, bG, bH, dm, v, dn, do, bI, dp, bJ, ae, dq, k int32
	var bK, dr, ds, dt, bL, du, af, bM, bN, dv, c, bO, dw, w, dx int32
	var dy, dz, dA, dB, dC, dD, r, dE, dF, dG, dH, ag, bP int64
	_, _, _, _ = cG, cK, c1, c2
	bQ = m.G0
	e = bQ - 96
	m.G0 = e
	ah = l5 + 12
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if x == bR {
		goto m
	}
	aj = x
n:
	y = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = y
	if y != 0 {
		goto o
	}
b:
	bO = 0
	dw = m.G0
	w = dw - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	m.StepsLeft = b - 1
	dx = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dx
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 96
	m.StepsLeft = b
	return c
m:
	m.StepsLeft = b - 1
	bS = Fn7066(m, ah)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
		aj = bT
		goto n
	}
	c = 0
	goto a
c:
	do = 0
	bI = 1
	dp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(bI)))
	if dp == bI {
		goto p
	}
q:
	c = 0
	goto a
r:
	dm = m.G0
	v = dm - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	m.StepsLeft = b - 1
	dn = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dn
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596865
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bU = *(*int32)(unsafe.Add(a, uint32(ah)))
	ak = 28
	l = bU + y*ak
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l-24))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l-20))) = bW
	al = l - ak
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am == 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1
e:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l-12))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l-8))) = bZ
	ao = l - 16
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l-4))) = ai
	switch ai {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8523063
	*(*int32)(unsafe.Add(a, uint32(e))) = dj + dk - di
	ac = 0
	dl = m.G0
	bE = 16
	ad = dl - bE
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = e
	m.StepsLeft = b - 1
	bF = Fn5133(m, 8452102, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + bE
	if bF == 0 {
		c = ac
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	if bH == 0 {
		c = ac
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	c = ac
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if an == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, int32(1), bX, an)
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aq == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, int32(1), b0, aq)
	goto f
z:
	m.StepsLeft = b - 1
	d = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	cG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(int32(1))))
	cH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cH != 4 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if uint32(a8) <= uint32(R) {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	t = *(*int32)(unsafe.Add(a, uint32(cI+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = t
	if t != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	cL = Fn7349(m, d, e+92)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if S == 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	h = S - cM
	a9 = 1
	cN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(a9)))
	if cN != a9 {
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cO == 1 {
		goto D
	}
E:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ba != 0 {
		goto F
	}
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cQ != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
g:
	if cL == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+132))
	if 1000000 <= uint32(T) {
		goto J
	}
	bp = l4 + 128
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+136))
	if T == cX {
		goto K
	}
	bq = T
L:
	br = 1
	V = bq + br
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = V
	if V == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	u = 1
	W = 0
	c1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(u)))
	bs = 12
	X = c0 + V*bs
	*(*int32)(unsafe.Add(a, uint32(X-8))) = d
	*(*int32)(unsafe.Add(a, uint32(X-bs))) = W
	c2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(u)))
	*(*uint8)(unsafe.Add(a, uint32(X-4))) = uint8(W)
	c3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(u)))
	if c3 == u {
		goto M
	}
N:
	da = 0
	by = 1
	db = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(by)))
	if db == by {
		goto O
	}
P:
	c = br
	goto a
y:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if 1000000 <= uint32(s) {
		goto Q
	}
	a1 = l4 + 140
	cA = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	if s == cA {
		goto R
	}
	a2 = s
S:
	a3 = 1
	Q = a2 + a3
	*(*int32)(unsafe.Add(a, uint32(l4)+144)) = Q
	if Q == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = 72
	g = cD + Q*a4
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(g-a4))) = a5
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(g-56))) = ag
	a6 = g - 40
	*(*int64)(unsafe.Add(a, uint32(a6))) = ag
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g-48))) = bP
	*(*int64)(unsafe.Add(a, uint32(g+-64))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g-8))) = s
	*(*int64)(unsafe.Add(a, uint32(g-24))) = bP
	*(*uint8)(unsafe.Add(a, uint32(g-11))) = uint8(a5)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	*(*uint8)(unsafe.Add(a, uint32(g-12))) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(g-16))) = -1
	c = a3
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(l4)+68))
	if 100 <= uint32(J) {
		goto T
	}
	aN = l4 - -64
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+32)))
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if J == cp {
		goto U
	}
	aO = J
V:
	N = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+68)) = N
	if N == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+64))
	aP = 48
	q = cs + N*aP
	aQ = q - 23
	aR = l3 + 33
	ct = *(*int32)(unsafe.Add(a, uint32(aR)+3))
	*(*int32)(unsafe.Add(a, uint32(aQ)+3)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cu
	aS = q - aP
	aT = 8
	aU = l3 + aT
	dG = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = dH
	*(*uint8)(unsafe.Add(a, uint32(q-24))) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(q-32))) = dF
	*(*int64)(unsafe.Add(a, uint32(q-aT))) = 0
	*(*int64)(unsafe.Add(a, uint32(q-16))) = dE
	aV = *(*int32)(unsafe.Add(a, uint32(l4)+68))
	if aV == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(cv+aV*48-8))) = base.I64_extend_i32_u(x) | 4294967296
	c = 1
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(l4)+52))
	if 100000 <= uint32(E) {
		goto W
	}
	aE = l4 + 48
	ce = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	if E == ce {
		goto X
	}
	aF = E
Y:
	aG = 1
	H = aF + aG
	*(*int32)(unsafe.Add(a, uint32(l4)+52)) = H
	if H == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	aH = 112
	I = ch + H*aH
	o = I - aH
	p = l3 + 8
	dy = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dD
	n = I - 56
	r = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = r
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(I+-64))) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = r
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(cj)
	c = aG
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if 1000000 <= uint32(z) {
		goto Z
	}
	av = l4 + 36
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	if z == b6 {
		goto aa
	}
	ax = z
ab:
	ay = 1
	D = ax + ay
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = D
	if D == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(b9+D<<2-4))) = b5 & 16777215
	c = ay
	goto a
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 8440618
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2 + b3 - b1
	A = 0
	B = 16
	ar = e + B
	b4 = m.G0
	C = b4 - B
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ar
	m.StepsLeft = b - 1
	as = Fn5133(m, 8452102, ar)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + B
	if as == 0 {
		c = A
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	if au == 0 {
		c = A
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	c = A
	goto a
aa:
	aw = 3
	m.StepsLeft = b - 1
	b7 = Fn11080(m, av, 1, 4, 2, aw, aw, 268435455)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(l4)+40))
		ax = b8
		goto ab
	}
	c = 0
	goto a
W:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8446237
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cb + cc - ca
	F = 0
	az = e + 32
	cd = m.G0
	aA = 16
	G = cd - aA
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = az
	m.StepsLeft = b - 1
	aB = Fn5133(m, 8452102, az)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + aA
	if aB == 0 {
		c = F
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if aD == 0 {
		c = F
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	c = F
	goto a
X:
	m.StepsLeft = b - 1
	cf = Fn7354(m, aE, 1)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(l4)+52))
		aF = cg
		goto Y
	}
	c = 0
	goto a
T:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 8446739
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cl + cm - ck
	K = 0
	aI = e + 48
	cn = m.G0
	aJ = 16
	L = cn - aJ
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aI
	m.StepsLeft = b - 1
	aK = Fn5133(m, 8452102, aI)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aJ
	if aK == 0 {
		c = K
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	if aM == 0 {
		c = K
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	c = K
	goto a
U:
	m.StepsLeft = b - 1
	cq = Fn7067(m, aN, 1)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		cr = *(*int32)(unsafe.Add(a, uint32(l4)+68))
		aO = cr
		goto V
	}
	c = 0
	goto a
Q:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 8442078
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cx + cy - cw
	O = 0
	aW = e - -64
	cz = m.G0
	aX = 16
	P = cz - aX
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aW
	m.StepsLeft = b - 1
	aY = Fn5133(m, 8452102, aW)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + aX
	if aY == 0 {
		c = O
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	if a0 == 0 {
		c = O
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	c = O
	goto a
R:
	m.StepsLeft = b - 1
	cB = Fn7356(m, a1, 1)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(l4)+144))
		a2 = cC
		goto S
	}
	c = 0
	goto a
A:
	c = 0
	goto a
B:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	cK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t-cJ))), base.Ui32(int32(1))))
	goto C
D:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cP)
	m.StepsLeft = b - 1
	Fn3820(m, h)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto G
H:
	bb = 0
	f = h + 16
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	switch cR - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
d:
	bj = bb + 1
	cS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bj) < uint32(cS) {
		bb = bj
		f = f + 312
		goto ac
	}
	goto I
h:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	goto d
ae:
	be = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if be != 4 {
		goto af
	}
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if bf != f+60 {
		goto ah
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bg != f+40 {
		goto aj
	}
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bh == 16 {
		goto d
	}
	bi = bh
	goto h
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if bc != f+176 {
		goto al
	}
am:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bd != f+32 {
		bi = bd
		goto h
	}
	goto d
al:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto am
af:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto ak
J:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 8443770
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cU + cV - cT
	bk = e + 80
	cW = m.G0
	bl = 16
	U = cW - bl
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bk
	m.StepsLeft = b - 1
	bm = Fn5133(m, 8452102, bk)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + bl
	if bm == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	if bo == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto c
K:
	m.StepsLeft = b - 1
	cY = Fn7355(m, bp, 1)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+132))
	bq = cZ
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != d+20 {
		goto an
	}
ao:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = Y - c4
	bu = 1
	c5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(bu)))
	if c5 != bu {
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if c6 == 1 {
		goto ap
	}
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bv != 0 {
		goto ar
	}
as:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c8 != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto N
an:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(c7)
	m.StepsLeft = b - 1
	Fn3820(m, i)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto as
at:
	Z = i + 16
	bw = W
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, Z)
	a = m.M
	b = m.StepsLeft
	bx = bw + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bx) < uint32(c9) {
		Z = Z + 312
		bw = bx
		goto av
	}
	goto au
O:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz != d+20 {
		goto aw
	}
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa == 0 {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = aa - dc
	bA = 1
	dd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(bA)))
	if dd != bA {
		goto j
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if de == 1 {
		goto ay
	}
az:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bB != 0 {
		goto aA
	}
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dg != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto P
aw:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(df)
	m.StepsLeft = b - 1
	Fn3820(m, j)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	goto aB
aC:
	ab = j + 16
	bC = da
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, ab)
	a = m.M
	b = m.StepsLeft
	bD = bC + 1
	dh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bD) < uint32(dh) {
		ab = ab + 312
		bC = bD
		goto aE
	}
	goto aD
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ != d+20 {
		goto aF
	}
aG:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ae == 0 {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = ae - dq
	bK = 1
	dr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(bK)))
	if dr != bK {
		goto k
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ds == 1 {
		goto aH
	}
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bL != 0 {
		goto aJ
	}
aK:
	du = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if du != 0 {
		goto aL
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto q
aF:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(dt)
	m.StepsLeft = b - 1
	Fn3820(m, k)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto aK
aL:
	af = k + 16
	bM = do
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, af)
	a = m.M
	b = m.StepsLeft
	bN = bM + 1
	dv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bN) < uint32(dv) {
		af = af + 312
		bM = bN
		goto aM
	}
	goto l
	goto l
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ag, a2, F, ah, a3, G, ai, a4, H, aj, a5, I, g, ak, a6 float64
	var J, h, al, a7, K, am, a8, L, an, a9, N, ao, ba, O, ap, aq float64
	var ar, as, at, au, av, o, p, P, aw, ax, ay, az, aA, aB, aC, aD float64
	var bb, b, aE, aF, Q, bc, R, bd, S, be, bf, bg, T, aG, bh, i int32
	var bi, U, V, aH, bj, j, bk, W, X, aI, bl, k, bm, Y, Z, aJ int32
	var bn, l, bo, aa, bp, aK, aL, bq, n, ab, br, bs, bt, bu, aM, ac int32
	var bv, bw, ad, bx, d, e, v, ae, aN, aO, aP, by, bz, bA, bB, bC int32
	var bD, aQ, bE, aR, bF, aS, w, aT, aU, bG, aV, bH, aW, bI, bJ, bK int32
	var bL, aX, bM, q, bN, bO, bP, af, bQ, bR, x, r, bS, bT, f int32
	var bU, y, z, A, s, t, bV, B, bW, C, bX, D, bY, E, aY, aZ int64
	var bZ, b0, b1, b2, b3, b4, a0, a1, b5 int64
	u = float64(0)
	bb = m.G0
	b = bb - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	aE = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aE
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = base.B2i32(bU == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(aF)
	if aF == 0 {
		goto q
	}
	if l1 != 0 {
		goto r
	}
	Q = 8637704
s:
	y = *(*int64)(unsafe.Add(a, uint32(Q)))
	if uint64(y) <= 18446743536838639615 {
		goto t
	}
	m.StepsLeft = c - 1
	bc = Fn1672(m, l0, Q, b+96)
	a = m.M
	c = m.StepsLeft
	if bc == 0 {
		goto u
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	F = a2
v:
	if uint64(base.I64_reinterpret_f64(F)&9223372036854775807) < 9218868437227405312 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8464644
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b, 1)
	a = m.M
	c = m.StepsLeft
u:
	f = 0
a:
	m.G0 = b + 208
	m.StepsLeft = c
	return f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8510959
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+80, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto a
w:
	if uint32(l1) <= 1 {
		goto x
	}
	R = l2 + 24
y:
	z = *(*int64)(unsafe.Add(a, uint32(R)))
	if uint64(z) <= 18446743536838639615 {
		goto z
	}
	m.StepsLeft = c - 1
	bd = Fn1672(m, l0, R, b+96)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto A
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	G = a3
B:
	if uint64(base.I64_reinterpret_f64(G)&9223372036854775807) < 9218868437227405312 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8488334
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+16, 1)
	a = m.M
	c = m.StepsLeft
A:
	f = 0
	goto a
r:
	Q = aE
	goto s
t:
	if uint64(y) < 18446743528248705024 {
		goto D
	}
	ag = base.F64_convert_i32_s(base.I32_wrap_i64(y))
E:
	F = ag
	goto v
D:
	ag = base.F64_reinterpret_i64(y)
	goto E
C:
	if uint32(l1) <= 2 {
		goto F
	}
	S = l2 + 32
G:
	A = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint64(A) <= 18446743536838639615 {
		goto H
	}
	m.StepsLeft = c - 1
	be = Fn1672(m, l0, S, b+96)
	a = m.M
	c = m.StepsLeft
	if be == 0 {
		goto I
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = a4
J:
	if uint64(base.I64_reinterpret_f64(H)&9223372036854775807) < 9218868437227405312 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+32, 1)
	a = m.M
	c = m.StepsLeft
I:
	f = 0
	goto a
x:
	R = 8637704
	goto y
z:
	if uint64(z) < 18446743528248705024 {
		goto L
	}
	ah = base.F64_convert_i32_s(base.I32_wrap_i64(z))
M:
	G = ah
	goto B
L:
	ah = base.F64_reinterpret_i64(z)
	goto M
K:
	if uint32(l1) < 4 {
		ap = u
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if s&-4294967296 != -523986010112 {
		goto N
	}
	g = u
O:
	if l1 == 4 {
		ap = g
		goto f
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	if t&-4294967296 != -523986010112 {
		goto P
	}
	h = u
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	if uint32(l1) < 6 {
		aq = g
		ar = h
		goto g
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+60)))
	if bV<<32 != -523986010112 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	if l1 == 6 {
		as = g
		at = h
		goto h
	}
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+68)))
	if bW<<32 != -523986010112 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	if uint32(l1) < 8 {
		au = g
		av = h
		goto i
	}
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+76)))
	if bX<<32 != -523986010112 {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	if l1 == 8 {
		o = g
		p = h
		goto d
	}
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+84)))
	if bY<<32 == -523986010112 {
		o = g
		p = h
		goto d
	}
	Z = 0
	aJ = l2 + 80
	bn = m.G0
	l = bn - 16
	m.G0 = l
	E = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if uint64(E) <= 18446743536838639615 {
		goto X
	}
	m.StepsLeft = c - 1
	bo = Fn1672(m, l0, aJ, l+8)
	a = m.M
	c = m.StepsLeft
	if bo == 0 {
		aa = Z
		goto j
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l)+8))
	O = ba
Y:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(O)&9223372036854775807) {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b+160))) = base.F64_add(base.F64_trunc(O), float64(0))
	aa = 1
j:
	m.G0 = l + 16
	if aa != 0 {
		o = g
		p = h
		goto d
	}
	f = Z
	goto a
F:
	S = 8637704
	goto G
H:
	if uint64(A) < 18446743528248705024 {
		goto aa
	}
	ai = base.F64_convert_i32_s(base.I32_wrap_i64(A))
ab:
	H = ai
	goto J
aa:
	ai = base.F64_reinterpret_i64(A)
	goto ab
d:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 136 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	aK = b + 152
	if uint32(l1) < 10 {
		goto k
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+88))
	aZ = aY & -4294967296
	if aZ == -523986010112 {
		goto k
	}
	if aZ != -489626271744 {
		goto ac
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 24
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	m.StepsLeft = c - 1
	bs = Fn7777(m, l0, b+104, aK)
	a = m.M
	c = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	aM = 0
	if bs == aM {
		r = aM
		goto e
	}
k:
	ac = 0
	P = float64(0)
	aw = base.F64_add(base.F64_trunc(F), P)
	ax = base.F64_add(base.F64_trunc(G), P)
	ay = base.F64_add(base.F64_trunc(H), P)
	m.StepsLeft = c - 1
	bv = Fn7798(m, l0, aw, ax, ay)
	a = m.M
	c = m.StepsLeft
	if bv == ac {
		r = ac
		goto e
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+184))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+176))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+168))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+160))
	m.StepsLeft = c - 1
	bw = Fn8025(m, l0, o, p, az, aA, aB, aC)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		r = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.I32_trunc_sat_f64_s(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = base.I32_trunc_sat_f64_s(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = base.I32_trunc_sat_f64_s(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = base.I32_trunc_sat_f64_s(az)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = base.I32_trunc_sat_f64_s(p)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = base.I32_trunc_sat_f64_s(o)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = base.I32_trunc_sat_f64_s(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = base.I32_trunc_sat_f64_s(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = base.I32_trunc_sat_f64_s(aw)
	ad = b + 196
	bx = m.G0
	d = bx - 32
	m.G0 = d
	e = b + 96
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(v+271820) < 547580 {
		goto b
	}
	if v < 0 {
		goto ad
	}
	if v != 275760 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aQ == 9 {
		goto ae
	}
	if aQ < 10 {
		goto b
	}
c:
	aR = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, aR, 1)
	a = m.M
	c = m.StepsLeft
	x = aR
af:
	m.G0 = d + 32
	if x != 0 {
		goto ag
	}
ah:
	r = base.B2i32(x != 0)
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	f = r
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	o = au
	p = av
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	au = as
	av = at
	goto i
g:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	as = aq
	at = ar
	goto h
f:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	aq = ap
	ar = u
	goto g
N:
	if uint64(s) <= 18446743536838639615 {
		goto ai
	}
	m.StepsLeft = c - 1
	bf = Fn1672(m, l0, l2+40, b+96)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto aj
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	I = a5
ak:
	if uint64(base.I64_reinterpret_f64(I)&9223372036854775807) < 9218868437227405312 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8452592
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b - -64, 1)
	a = m.M
	c = m.StepsLeft
aj:
	f = 0
	goto a
al:
	g = base.F64_add(base.F64_trunc(I), float64(0))
	goto O
ai:
	if uint64(s) < 18446743528248705024 {
		goto am
	}
	aj = base.F64_convert_i32_s(base.I32_wrap_i64(s))
an:
	I = aj
	goto ak
am:
	aj = base.F64_reinterpret_i64(s)
	goto an
P:
	if uint64(t) <= 18446743536838639615 {
		goto ao
	}
	m.StepsLeft = c - 1
	bg = Fn1672(m, l0, l2+48, b+96)
	a = m.M
	c = m.StepsLeft
	if bg == 0 {
		goto ap
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	J = a6
aq:
	if uint64(base.I64_reinterpret_f64(J)&9223372036854775807) < 9218868437227405312 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8502130
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+48, 1)
	a = m.M
	c = m.StepsLeft
ap:
	f = 0
	goto a
ar:
	h = base.F64_add(base.F64_trunc(J), float64(0))
	goto Q
ao:
	if uint64(t) < 18446743528248705024 {
		goto as
	}
	ak = base.F64_convert_i32_s(base.I32_wrap_i64(t))
at:
	J = ak
	goto aq
as:
	ak = base.F64_reinterpret_i64(t)
	goto at
R:
	T = 0
	aG = l2 + 56
	bh = m.G0
	i = bh - 16
	m.G0 = i
	B = *(*int64)(unsafe.Add(a, uint32(aG)))
	if uint64(B) <= 18446743536838639615 {
		goto au
	}
	m.StepsLeft = c - 1
	bi = Fn1672(m, l0, aG, i+8)
	a = m.M
	c = m.StepsLeft
	if bi == 0 {
		U = T
		goto l
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	K = a7
av:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b+184))) = base.F64_add(base.F64_trunc(K), float64(0))
	U = 1
l:
	m.G0 = i + 16
	if U == 0 {
		f = T
		goto a
	}
	goto S
au:
	if uint64(B) < 18446743528248705024 {
		goto ax
	}
	al = base.F64_convert_i32_s(base.I32_wrap_i64(B))
ay:
	K = al
	goto av
ax:
	al = base.F64_reinterpret_i64(B)
	goto ay
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8522771
	m.StepsLeft = c - 1
	Fn1069(m, l0, 725, i)
	a = m.M
	c = m.StepsLeft
	U = T
	goto l
T:
	V = 0
	aH = l2 - -64
	bj = m.G0
	j = bj - 16
	m.G0 = j
	C = *(*int64)(unsafe.Add(a, uint32(aH)))
	if uint64(C) <= 18446743536838639615 {
		goto az
	}
	m.StepsLeft = c - 1
	bk = Fn1672(m, l0, aH, j+8)
	a = m.M
	c = m.StepsLeft
	if bk == 0 {
		W = V
		goto m
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	L = a8
aA:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(L)&9223372036854775807) {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b+176))) = base.F64_add(base.F64_trunc(L), float64(0))
	W = 1
m:
	m.G0 = j + 16
	if W == 0 {
		f = V
		goto a
	}
	goto U
az:
	if uint64(C) < 18446743528248705024 {
		goto aC
	}
	am = base.F64_convert_i32_s(base.I32_wrap_i64(C))
aD:
	L = am
	goto aA
aC:
	am = base.F64_reinterpret_i64(C)
	goto aD
aB:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8522593
	m.StepsLeft = c - 1
	Fn1069(m, l0, 725, j)
	a = m.M
	c = m.StepsLeft
	W = V
	goto m
V:
	X = 0
	aI = l2 + 72
	bl = m.G0
	k = bl - 16
	m.G0 = k
	D = *(*int64)(unsafe.Add(a, uint32(aI)))
	if uint64(D) <= 18446743536838639615 {
		goto aE
	}
	m.StepsLeft = c - 1
	bm = Fn1672(m, l0, aI, k+8)
	a = m.M
	c = m.StepsLeft
	if bm == 0 {
		Y = X
		goto n
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	N = a9
aF:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(N)&9223372036854775807) {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b+168))) = base.F64_add(base.F64_trunc(N), float64(0))
	Y = 1
n:
	m.G0 = k + 16
	if Y == 0 {
		f = X
		goto a
	}
	goto W
aE:
	if uint64(D) < 18446743528248705024 {
		goto aH
	}
	an = base.F64_convert_i32_s(base.I32_wrap_i64(D))
aI:
	N = an
	goto aF
aH:
	an = base.F64_reinterpret_i64(D)
	goto aI
aG:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8522480
	m.StepsLeft = c - 1
	Fn1069(m, l0, 725, k)
	a = m.M
	c = m.StepsLeft
	Y = X
	goto n
X:
	if uint64(E) < 18446743528248705024 {
		goto aJ
	}
	ao = base.F64_convert_i32_s(base.I32_wrap_i64(E))
aK:
	O = ao
	goto Y
aJ:
	ao = base.F64_reinterpret_i64(E)
	goto aK
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8522538
	m.StepsLeft = c - 1
	Fn1069(m, l0, 725, l)
	a = m.M
	c = m.StepsLeft
	aa = Z
	goto j
ac:
	aL = 0
	bq = m.G0
	n = bq - 16
	m.G0 = n
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, aL, l2+88, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto aL
	}
aM:
	m.G0 = n + 16
	r = aL
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, n)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto aM
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = d + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	aT = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bF
	aU = d + 28
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if bG&1 == w {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+bH<<3)))
	bI = *(*int32)(unsafe.Add(a, uint32(aV-16)))
	if aW == bI {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	m.StepsLeft = c - 1
	bJ = Fn6852(m, l0, d+12, 91, aU)
	a = m.M
	c = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bJ == 0 {
		af = w
		goto p
	}
o:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	bM = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = c - 1
	q = Fn6851(m, l0, 25540488, aU, d+4)
	a = m.M
	c = m.StepsLeft
	if q == aX {
		af = w
		goto p
	}
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(e)+32)))
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(e)+28)))
	b1 = int64(*(*int32)(unsafe.Add(a, uint32(e)+24)))
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = base.I64_extend_i32_u(bN|(bO<<8|bP<<12)) | -541165879296
	a0 = bZ | (b3<<36 | b4<<42 | b2<<30 | b1<<20 | b0<<10)
	aD = base.F64_reinterpret_i64(a0)
	if base.F64_ne(aD, aD) != 0 {
		goto aN
	}
	a1 = a0
aO:
	*(*int64)(unsafe.Add(a, uint32(q+24))) = a1
	b5 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(q+32))) = b5
	af = q
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	x = af
	goto af
ad:
	if v != -271821 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(ae == 4)&base.B2i32(aN == 19) == 0 {
		goto aP
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bA != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bB != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bC != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bD != 0 {
		goto b
	}
	goto c
aP:
	aO = 4
	if ae == aO {
		goto aQ
	}
	aP = base.B2i32(aO < ae)
aR:
	if aP != 0 {
		goto b
	}
	goto c
aQ:
	aP = base.B2i32(19 < aN)
	goto aR
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 14 <= bE {
		goto c
	}
	goto b
aN:
	a1 = 9221120237041090560
	goto aO
ag:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(x) | -498216206336
	goto ah
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, bM, bN, bO, al, am, y, o, an, bP, bQ, z, p, ao, bR, bS int64
	var A, ap, aq, P, Q, bT, bU, bV, bW, bX, ar, as, at, R, S, bY int64
	var bZ, b0, b1, b2, au, av, aw, T, b3, b4, b5, b6, ax, ay, q int64
	var b7, b, b8, az, aA, aB, U, b9, l, aC, ca, cb, aD, aE, cc, V int32
	var aF, W, aG, aH, cd, ce, cf, v, cg, aI, ch, aJ, aK, ci, aL, aM int32
	var aN, aO, cj, ck, cl, cm, cn, co, cp, cq, cr, X, aP, aQ, cs, aR int32
	var B, ct, n, cu, cv, cw, C, r, cx, d, g, Y, aS, aT, aU, aV int32
	var j, D, cy, E, aW, aX, aY, cz, cA, cB, F, G, cC, cD, cE, cF int32
	var w, s, cG, e, h, Z, aZ, a0, a1, a2, k, H, cH, I, a3, a4 int32
	var a5, cI, cJ, cK, J, a6, cL, a7, a8, cM, aa, f, cN, t, cO, cP int32
	var a9, ba, bb, cQ, bc, bd, be, bf, cR, bg, bh, ab, cS, bi, bj, cT int32
	var cU, bk, bl, ac, bm, K, cV, bn, cW, ad, i, cX, u, cY, cZ, bo int32
	var bp, bq, c0, br, bs, bt, bu, c1, bv, bw, ae, c2, bx, by, c3, c4 int32
	var bz, bA, af, bB, L, c5, bC, c6, bD, bE, bF, c7, c8, c9, da, ag int32
	var db, N, dc, dd, bG, de, df, bH, dg, dh, bI, di, dj, bJ, x, dk int32
	var dl, ah, dm, dn, do, dp int32
	var ai, aj, bK, bL, O float64
	ak = 0
	b7 = m.G0
	b = b7 - 720
	m.G0 = b
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = 8
	aA = *(*int32)(unsafe.Add(a, uint32(b8-az)))
	aB = 25536156
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = aB
	U = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	bM = *(*int64)(unsafe.Add(a, uint32(aA+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b9
	l = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = U & 255
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = U >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = int32(uint32(U)>>(uint(az)%32)) & 15
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 640 | aC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = b + 680 | aC
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = l
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cb != 0 {
		goto t
	}
	aD = 8637704
u:
	aE = b + 656
	m.StepsLeft = c - 1
	cc = Fn8205(m, l0, aD, 8637704, aE)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		ah = 0
		goto n
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	V = base.I32_wrap_i64(bN)
	aF = 255
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	W = base.I32_wrap_i64(bO)
	if V&aF != W&aF {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 612
	v = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cg) < 2 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	am = al & -4294967296
	if am == -523986010112 {
		goto o
	}
	if am != -498216206336 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int32)(unsafe.Add(a, uint32(v))) = b + 480
	aL = base.I32_wrap_i64(al)
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = b + 612
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aM
	if aL == 0 {
		goto x
	}
	aN = 0
	aO = 3
	m.StepsLeft = c - 1
	cj = Fn8059(m, l0, l1, b+488, aN, aO, aO, 2, b+624)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(b)+480))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	if cj != 0 {
		goto p
	}
	x = aN
c:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+612))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	ah = x
n:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+644))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+648))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+684))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+688))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	m.G0 = b + 720
	m.StepsLeft = c
	return ah
t:
	aD = ca
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	x = 0
	goto c
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if 16 <= uint32(V&255) {
		goto z
	}
	if 16 <= uint32(W&255) {
		goto y
	}
	aG = 15
	aH = 2
	cd = *(*int32)(unsafe.Add(a, uint32(W&aG<<(uint(aH)%32))+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(V&aG<<(uint(aH)%32))+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	m.StepsLeft = c - 1
	Fn11038(m, l0, 749, b+16, 1)
	a = m.M
	c = m.StepsLeft
	ah = 0
	goto n
p:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+696))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if cm != cn {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+700))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if co != cp {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+704))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if cq != cr {
		goto k
	}
	X = 0
	aP = b + 480
	base.MemoryFill(m, aP, X, int32(80))
	m.StepsLeft = c - 1
	aQ = Fn7832(m, l0, aP)
	a = m.M
	c = m.StepsLeft
	if aQ == X {
		x = X
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(cs-16))) = base.I64_extend_i32_u(aQ) | -498216206336
	x = 1
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 8589934595
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	m.StepsLeft = c - 1
	ch = Fn6542(m, l0, aI+8, b+312)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	if l1 != 0 {
		goto A
	}
	aJ = 8520143
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if aK != 0 {
		goto C
	}
D:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = ci
	goto q
A:
	aJ = 8481507
	goto B
C:
	m.StepsLeft = c - 1
	Fn1062(m, aK)
	a = m.M
	c = m.StepsLeft
	goto D
x:
	bJ = aM
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 25536196
	aR = 0
	B = b + 496
	base.MemoryFill(m, B, aR, int32(112))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 480 | 4
	y = -1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ct
	n = b + 712
	m.StepsLeft = c - 1
	cu = Fn7794(m, l0, n, b+696, 1, B)
	a = m.M
	c = m.StepsLeft
	if cu != 0 {
		goto E
	}
	bI = aR
F:
	di = *(*int32)(unsafe.Add(a, uint32(b)+484))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	x = bI
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 4607182418800017408
	cv = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cv | 1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 440 | 4
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cw
	C = 0
	r = b + 456
	cx = m.G0
	d = cx - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if Y == C {
		goto G
	}
	if g&384 == 0 {
		j = 8519562
		goto a
	}
	if g&1 == 0 {
		j = 8399302
		goto a
	}
	aS = Y & 255
	if uint32(aS-5) < 11 {
		goto r
	}
	switch aS - 1 {
	case 0, 2:
		goto r
	case 1, 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if F != 0 {
		goto J
	}
	bH = C
K:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+444))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	bI = bH
	goto F
d:
	m.G0 = d + 16
	goto I
l:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = c - 1
	cy = Fn7796(m, l0, Y, B, C, d+4)
	a = m.M
	c = m.StepsLeft
	if cy == D {
		F = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(E+271820) < 547580 {
		goto e
	}
	if E < 0 {
		goto L
	}
	if E != 275760 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX == 9 {
		goto M
	}
	aY = base.B2i32(aX < 10)
N:
	if aY != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	c = m.StepsLeft
	F = D
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = c - 1
	Fn1069(m, l0, 745, d)
	a = m.M
	c = m.StepsLeft
	F = 0
	goto d
G:
	if g&8192 == 0 {
		j = 8464644
		goto a
	}
	if g&1 == 0 {
		j = 8399302
		goto a
	}
	if g&384 != 0 {
		goto l
	}
	j = 8488334
	goto a
r:
	aT = 2
	aU = g & aT
	if int32(uint32(aU)>>1) != int32(uint32(g&4)>>(uint(aT)%32)) {
		goto O
	}
	if g&8196 != 0 {
		goto l
	}
	j = 8464920
	goto a
H:
	if g&8192 != 0 {
		goto l
	}
	j = 8464644
	goto a
O:
	if aU != 0 {
		goto P
	}
	aV = 8536996
Q:
	j = aV
	goto a
P:
	aV = 8464920
	goto Q
e:
	bP = *(*int64)(unsafe.Add(a, uint32(n)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cB
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = bQ
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bP
	F = 1
	goto d
M:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 14 <= cA {
		goto f
	}
	goto e
R:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cz <= 18 {
		goto f
	}
	goto e
L:
	if E != -271821 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == 4 {
		goto R
	}
	aY = base.B2i32(3 < aW)
	goto N
J:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25536196
	G = b + 328
	base.MemoryFill(m, G, int32(0), int32(112))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 312 | 4
	z = -1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cC
	m.StepsLeft = c - 1
	cD = Fn7794(m, l0, b+672, aE, 1, G)
	a = m.M
	c = m.StepsLeft
	if cD != 0 {
		goto S
	}
	bG = C
T:
	de = *(*int32)(unsafe.Add(a, uint32(b)+316))
	df = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	bH = bG
	goto K
S:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	cE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cE | 1
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 272 | 4
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cF
	w = 0
	s = b + 288
	cG = m.G0
	e = cG - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if Z == w {
		goto U
	}
	if h&384 == 0 {
		k = 8519562
		goto b
	}
	if h&1 == 0 {
		k = 8399302
		goto b
	}
	aZ = Z & 255
	if uint32(aZ-5) < 11 {
		goto s
	}
	switch aZ - 1 {
	case 0, 2:
		goto s
	case 1, 3:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	bG = N
	goto T
W:
	if J == 0 {
		N = w
		goto g
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	m.StepsLeft = c - 1
	cL = Fn7815(m, l0, n, r, s, a6, b+240)
	a = m.M
	c = m.StepsLeft
	if cL == 0 {
		N = w
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+636))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+624))
	if a8 == 3 {
		goto X
	}
Y:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Q
	cM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	bT = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	aa = b + 176
	f = b + 24
	bU = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	bV = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	bW = int64(*(*int32)(unsafe.Add(a, uint32(f)+12)))
	bX = int64(*(*int32)(unsafe.Add(a, uint32(f)+20)))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = base.I32_rem_s(t, int32(100))
	if cP != 0 {
		goto Z
	}
	a9 = 15
aa:
	if a9&t != 0 {
		goto ab
	}
	ba = 25534708
ac:
	bb = 4
	cQ = *(*int32)(unsafe.Add(a, uint32(cO<<2+ba-bb)))
	bc = t - 1601
	bd = 400
	be = base.I32_div_s(bc, bd)
	bf = t - 1901
	cR = base.I32_div_s(bf, int32(-100))
	bg = t - 1969
	bh = base.I32_div_s(bg, bb)
	ab = 31
	cS = base.I32_rem_s(bf, int32(100))
	ar = bU + (bV*60000 + bW*3600000 + bX*1000) + base.I64_extend_i32_s(cN+(t*365+cQ+be+cR+bh)+(bc-be*bd)>>(uint(ab)%32)+int32(uint32(cS)>>(uint(ab)%32))+(bg-bh<<2)>>(uint(ab)%32)-719051)*86400000
	as = 1000
	at = base.I64_div_s(ar, as)
	R = ar - at*as
	bi = base.I32_wrap_i64(R)
	if R < 0 {
		goto ad
	}
	bj = bi
ae:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = cT + cU*1000
	bl = 0
	if bl < bk {
		goto af
	}
	ac = bl
ag:
	if 999999 <= ac {
		goto ah
	}
	bm = ac
ai:
	K = bj*1000000 + bm
	cV = base.B2i32(999999999 < uint32(K))
	if 999999999 < uint32(K) {
		goto aj
	}
	bn = K
ak:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(cV) + (R>>63 + at)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = S
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cW
	bY = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	ad = b + 120
	i = b + 136
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(i)+24)))
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(i)+16)))
	b1 = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(i)+20)))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = base.I32_rem_s(u, int32(100))
	if cZ != 0 {
		goto al
	}
	bo = 15
am:
	if bo&u != 0 {
		goto an
	}
	bp = 25534708
ao:
	bq = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(cY<<2+bp-bq)))
	br = u - 1601
	bs = 400
	bt = base.I32_div_s(br, bs)
	bu = u - 1901
	c1 = base.I32_div_s(bu, int32(-100))
	bv = u - 1969
	bw = base.I32_div_s(bv, bq)
	ae = 31
	c2 = base.I32_rem_s(bu, int32(100))
	au = bZ + (b0*60000 + b1*3600000 + b2*1000) + base.I64_extend_i32_s(cX+(u*365+c0+bt+c1+bw)+(br-bt*bs)>>(uint(ae)%32)+int32(uint32(c2)>>(uint(ae)%32))+(bv-bw<<2)>>(uint(ae)%32)-719051)*86400000
	av = 1000
	aw = base.I64_div_s(au, av)
	T = au - aw*av
	bx = base.I32_wrap_i64(T)
	if T < 0 {
		goto ap
	}
	by = bx
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bz = c3 + c4*1000
	bA = 0
	if bA < bz {
		goto ar
	}
	af = bA
as:
	if 999999 <= af {
		goto at
	}
	bB = af
au:
	L = by*1000000 + bB
	c5 = base.B2i32(999999999 < uint32(L))
	if 999999999 < uint32(L) {
		goto av
	}
	bC = L
aw:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(ad))) = base.I64_extend_i32_u(c5) + (T>>63 + aw)
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 108
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	bE = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	bF = b + 192
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	m.StepsLeft = c - 1
	c8 = Fn7838(m, l0, bF, aa, ad, f, b+116, n, a6, a7, a8, c7, bF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	da = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	if c8 == bD {
		N = w
		goto g
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ax = b5
	ay = b4
	ai = base.F64_convert_i64_s(b3)
	aj = base.F64_convert_i64_s(b6)
ax:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	bK = base.F64_convert_i64_s(ay)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = base.F64_convert_i64_s(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bL
	if l1 == 0 {
		goto ay
	}
az:
	m.StepsLeft = c - 1
	ag = Fn7832(m, l0, b+24)
	a = m.M
	c = m.StepsLeft
	if ag != 0 {
		goto aA
	}
aB:
	N = base.B2i32(ag != 0)
	goto g
h:
	m.G0 = e + 16
	goto W
m:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = c - 1
	cH = Fn7796(m, l0, Z, G, w, e+4)
	a = m.M
	c = m.StepsLeft
	if cH == H {
		J = H
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(I+271820) < 547580 {
		goto i
	}
	if I < 0 {
		goto aC
	}
	if I != 275760 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a4 == 9 {
		goto aD
	}
	a5 = base.B2i32(a4 < 10)
aE:
	if a5 != 0 {
		goto i
	}
j:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	c = m.StepsLeft
	J = H
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	m.StepsLeft = c - 1
	Fn1069(m, l0, 745, e)
	a = m.M
	c = m.StepsLeft
	J = 0
	goto h
U:
	if h&8192 == 0 {
		k = 8464644
		goto b
	}
	if h&1 == 0 {
		k = 8399302
		goto b
	}
	if h&384 != 0 {
		goto m
	}
	k = 8488334
	goto b
s:
	a0 = 2
	a1 = h & a0
	if int32(uint32(a1)>>1) != int32(uint32(h&4)>>(uint(a0)%32)) {
		goto aF
	}
	if h&8196 != 0 {
		goto m
	}
	k = 8464920
	goto b
V:
	if h&8192 != 0 {
		goto m
	}
	k = 8464644
	goto b
aF:
	if a1 != 0 {
		goto aG
	}
	a2 = 8536996
aH:
	k = a2
	goto b
aG:
	a2 = 8464920
	goto aH
i:
	bR = *(*int64)(unsafe.Add(a, uint32(n)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cK
	bS = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(s))) = bS
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bR
	J = 1
	goto h
aD:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 14 <= cJ {
		goto j
	}
	goto i
aI:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cI <= 18 {
		goto j
	}
	goto i
aC:
	if I != -271821 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 == 4 {
		goto aI
	}
	a5 = base.B2i32(3 < a3)
	goto aE
X:
	if a7 == 1 {
		ax = ap
		ay = aq
		ai = float64(0)
		aj = float64(0)
		goto ax
	}
	goto Y
Z:
	a9 = 3
	goto aa
ab:
	ba = 25534656
	goto ac
ad:
	bj = bi + 1000
	goto ae
af:
	ac = bk
	goto ag
ah:
	bm = 999999
	goto ai
aj:
	bn = K - 1000000000
	goto ak
al:
	bo = 3
	goto am
an:
	bp = 25534656
	goto ao
ap:
	by = bx + 1000
	goto aq
ar:
	af = bz
	goto as
at:
	bB = 999999
	goto au
av:
	bC = L - 1000000000
	goto aw
ay:
	O = float64(0)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_sub(O, aj)
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_sub(O, ai)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_sub(O, bK)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_sub(O, bL)
	goto az
aA:
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(db-16))) = base.I64_extend_i32_u(ag) | -498216206336
	goto aB
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ay, cM, b, H, cN, az, e, cO, f, aA, aB, I, aC, v, J, cP int32
	var K, aD, L, aE, aF, aG, aH, aI, aJ, aK, aL, N, cQ, cR, aM, aN int32
	var cS, w, cT, cU, aO, O, aP, cV, cW, cX, aQ, cY, cZ, aR, P, aS int32
	var x, Q, c0, R, aT, S, aU, aV, aW, aX, aY, aZ, a0, a1, T, c1 int32
	var c2, a2, a3, c3, g, c4, c5, c6, c7, c8, a4, a5, a6, a7, y, U int32
	var c9, a8, da, a9, ba, bb, V, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, bc, W, bd, X, be, do, bf, bg, dp, dq, dr, bh int32
	var bi, bj, ds, bk, bl, bm, bn, bo, bp, dt, Y, du, bq, br, bs, Z int32
	var aa, ab, ac, bt, bu, bv, bw, bx, ad, dv, dw, by, bz, dx, bA, z int32
	var ae, bB, bC, bD, dy, dz, dA, dB, dC, dD, bE, dE, bF, af, bG, bH int32
	var dF, bI, dG, bJ, bK, A, ag, dH, B, bL, ah, bM, bN, bO, ai, bP int32
	var bQ, bR, d int32
	var bS, C, dI, n, D, dJ, dK, bT, bU, bV, aj, bW, bX, o, ak, bY int64
	var bZ, b0, al, h, b1, j, b2, b3, b4, b5, b6, b7, b8, b9, dL, ca int64
	var E, cb, dM, am, cc, cd, an, ce, cf, p, ao, cg, ch, ci, ap, i int64
	var cj, k, ck, cl, cm, cn, co, cp, cq, cr, dN, cs, ct, cu, q, aq int64
	var cv, cw, cx, F, dO, cy, r, ar, cz, cA, l, cB, as, cC, cD, cE int64
	var at, au, av, cF, dP, cG, dQ, dR, dS, cH, s, cI, cJ, t, aw, cK int64
	var cL, u, ax, G, dT, dU, dV, dW int64
	_ = do
	ay = 0
	cM = m.G0
	b = cM - 208
	m.G0 = b
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	H = base.I32_wrap_i64(bS)
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	if C != dI {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != cN {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l4))) = n
	d = 1
a:
	m.G0 = b + 208
	m.StepsLeft = c
	return d
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dK
	e = b + 72
	m.StepsLeft = c - 1
	cO = Fn8290(m, l0, l1, e)
	a = m.M
	c = m.StepsLeft
	if cO == az {
		d = ay
		goto a
	}
	f = b + 112
	aA = b + 168
	bT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bU = 1000000000
	bV = base.I64_div_s(bT, bU)
	aj = bT - bV*bU
	aB = base.I32_wrap_i64(aj)
	if aj < 0 {
		goto k
	}
	I = aB
l:
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	v = aC + I
	if base.B2i32(I < 0) == base.B2i32(v < aC) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	w = l1 + 16
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	cb = *(*int64)(unsafe.Add(a, uint32(cT+32)))
	if cb&-4294967296 == -541165879296 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	aO = Fn8282(m, l0, w)
	a = m.M
	c = m.StepsLeft
	if aO == 0 {
		d = ay
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	cV = base.I32_div_s(cU, int32(1000000))
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+24))
	m.StepsLeft = c - 1
	m.T0[cX].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aP, base.F64_convert_i64_s(base.I64_extend_i32_s(cV)+dM*1000), O, b+168, b+24, b+8)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O < aQ {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	am = base.I64_extend_i32_s(cY+cZ) * 1000000
q:
	cc = 1000000000
	cd = base.I64_div_s(am, cc)
	an = am - cd*cc
	aR = base.I32_wrap_i64(an)
	if an < 0 {
		goto r
	}
	P = aR
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = aS + P
	if base.B2i32(P < 0) == base.B2i32(x < aS) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = aB + 1000000000
	goto l
m:
	bW = aj>>63 + bV
	bX = *(*int64)(unsafe.Add(a, uint32(aA)))
	o = bX + bW
	J = base.B2i32(bW < 0) ^ base.B2i32(o < bX)
	if 1000000000 <= v {
		goto u
	}
	if J != 0 {
		goto g
	}
	b0 = o
	K = v
v:
	aD = 1000000
	L = base.I32_div_s(K, aD)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	aE = K - L*aD
	aF = 1000
	aG = base.I32_div_s(aE, aF)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE - aG*aF
	al = 1000
	h = base.I64_extend_i32_s(L) + b0*al
	b1 = base.I64_div_s(h, al)
	j = 63
	b2 = 60
	b3 = base.I64_rem_s((h-b1*al)>>(uint(j)%64)+b1, b2)
	aH = 60
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_wrap_i64(b3>>(uint(j)%64))&aH + base.I32_wrap_i64(b3)
	b4 = 60000
	b5 = base.I64_div_s(h, b4)
	b6 = base.I64_rem_s((h-b5*b4)>>(uint(j)%64)+b5, b2)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_wrap_i64(b6>>(uint(j)%64))&aH + base.I32_wrap_i64(b6)
	b7 = 3600000
	b8 = base.I64_div_s(h, b7)
	b9 = base.I64_rem_s((h-b8*b7)>>(uint(j)%64)+b8, int64(24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(b9>>(uint(j)%64))&24 + base.I32_wrap_i64(b9)
	dL = base.I64_div_u_s(h+46387767571200000, int64(86400000))
	aI = 3
	aJ = base.I32_wrap_i64(dL)<<2 | aI
	aK = 146097
	aL = base.I32_div_u_s(aJ, aK)
	ca = base.I64_extend_i32_u(aJ-aL*aK|aI) * 2939745
	N = base.I32_wrap_i64(ca)
	cQ = base.B2i32(3598247879 < uint32(N))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL*100 + base.I32_wrap_i64(int64(uint64(ca)>>32)) + cQ - 1468000
	cR = base.I32_div_u_s(N, int32(11758980))
	aM = cR*2141 + 132377
	if 3598247879 < uint32(N) {
		goto w
	}
	aN = 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(aM)>>16) + aN
	cS = base.I32_div_u_s(aM&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cS + 1
	goto n
u:
	ak = o + 1
	cP = base.B2i32(ak < o)
	if J|cP != 0 {
		goto g
	}
	if ak < o {
		goto y
	}
	bY = ak
z:
	if J != 0 {
		goto A
	}
	bZ = bY
B:
	b0 = bZ
	K = v - 1000000000
	goto v
y:
	bY = 0
	goto z
A:
	bZ = 1
	goto B
w:
	aN = -11
	goto x
e:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bb = ba - H
	if base.B2i32(bb < ba) != base.B2i32(0 < H) {
		goto c
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = cy - C
	V = base.B2i32(r < cy) ^ base.B2i32(0 < C)
	if bb < 0 {
		goto C
	}
	if V != 0 {
		goto c
	}
	l = r
D:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	de = *(*int32)(unsafe.Add(a, uint32(b)+100))
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cB = 60
	as = 1000
	cC = base.I64_extend_i32_s(dc-dd) + (base.I64_extend_i32_s(de-df)+(base.I64_extend_i32_s(dg-dh)+(base.I64_extend_i32_s(di-dj)+(base.I64_extend_i32_s(dk-dl)+base.I64_extend_i32_s(dm-dn)*cB)*cB)*as)*as)*as
	cD = 1000000000
	cE = base.I64_div_s(cC, cD)
	at = cC - cE*cD
	bc = base.I32_wrap_i64(at)
	if at < 0 {
		goto E
	}
	W = bc
F:
	bd = 0
	au = at>>63 + cE
	av = 0
	if au == av {
		goto G
	}
	X = base.B2i32(av < au) - base.B2i32(au < av)
H:
	be = 0
	do = base.B2i32(l < 0)
	if l < 0 {
		goto I
	}
	bf = -1
J:
	bg = base.B2i32(base.B2i32(be < X)-base.B2i32(X < be) == bf)
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dr = base.I32_rem_s(g, int32(100))
	if dr != 0 {
		goto K
	}
	bh = 15
L:
	if bh&g != 0 {
		goto M
	}
	bi = 25534708
N:
	bj = 4
	ds = *(*int32)(unsafe.Add(a, uint32(dq<<2+bi-bj)))
	bk = g - 1969
	bl = base.I32_div_s(bk, bj)
	bm = g - 1601
	bn = 400
	bo = base.I32_div_s(bm, bn)
	bp = g - 1901
	dt = base.I32_div_s(bp, int32(-100))
	Y = 31
	du = base.I32_rem_s(bp, int32(100))
	bq = 2
	if l < 0 {
		goto O
	}
	br = 3
P:
	if l < 0 {
		goto Q
	}
	bs = 1
R:
	Z = b + 36
	aa = b + 124
	ab = bg
	ac = 0 - bg
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l < 0 {
		goto T
	}
	bt = ac
U:
	cF = 86400000
	dP = base.I64_div_u_s(base.I64_extend_i32_s(bt+(dp+(ds+(bl+(bo+g*365+dt)+(bm-bo*bn)>>(uint(Y)%32)+int32(uint32(du)>>(uint(Y)%32))+(bk-bl<<(uint(bq)%32))>>(uint(Y)%32)))-719051))*cF+46387767571200000, cF)
	bu = 3
	bv = base.I32_wrap_i64(dP)<<2 | bu
	bw = 146097
	bx = base.I32_div_u_s(bv, bw)
	cG = base.I64_extend_i32_u(bv-bx*bw|bu) * 2939745
	ad = base.I32_wrap_i64(cG)
	dv = base.B2i32(3598247879 < uint32(ad))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx*100 + base.I32_wrap_i64(int64(uint64(cG)>>32)) + dv - 1468000
	dw = base.I32_div_u_s(ad, int32(11758980))
	by = dw*2141 + 132377
	if 3598247879 < uint32(ad) {
		goto V
	}
	bz = 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = int32(uint32(by)>>16) + bz
	dx = base.I32_div_u_s(by&65535, int32(2141))
	bA = dx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	dQ = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	cH = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	z = base.I32_wrap_i64(cH)
	if uint32(z+271820) < 547580 {
		goto b
	}
	if z < 0 {
		goto X
	}
	if z != 275760 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 9 {
		goto Y
	}
	if bE < 10 {
		goto b
	}
d:
	bF = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, bF, 1)
	a = m.M
	c = m.StepsLeft
	d = bF
	goto a
p:
	if aQ == 7 {
		goto Z
	}
	a9 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, a9, 1)
	a = m.M
	c = m.StepsLeft
	d = a9
	goto a
o:
	am = base.I64_extend32_s(cb) * 60000000000
	goto q
aa:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g != c4 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 != c6 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c7 != c8 {
		goto e
	}
	a4 = b + 168
	a5 = b + 152
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = a7 - a6
	if base.B2i32(0 < a6) == base.B2i32(y < a7) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
r:
	P = aR + 1000000000
	goto s
t:
	ce = an>>63 + cd
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = cf + ce
	Q = base.B2i32(ce < 0) ^ base.B2i32(p < cf)
	if 1000000000 <= x {
		goto ac
	}
	if Q != 0 {
		goto h
	}
	ci = p
	R = x
ad:
	aT = 1000000
	S = base.I32_div_s(R, aT)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	aU = R - S*aT
	aV = 1000
	aW = base.I32_div_s(aU, aV)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU - aW*aV
	ap = 1000
	i = base.I64_extend_i32_s(S) + ci*ap
	cj = base.I64_div_s(i, ap)
	k = 63
	ck = 60
	cl = base.I64_rem_s((i-cj*ap)>>(uint(k)%64)+cj, ck)
	aX = 60
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(cl>>(uint(k)%64))&aX + base.I32_wrap_i64(cl)
	cm = 60000
	cn = base.I64_div_s(i, cm)
	co = base.I64_rem_s((i-cn*cm)>>(uint(k)%64)+cn, ck)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_wrap_i64(co>>(uint(k)%64))&aX + base.I32_wrap_i64(co)
	cp = 3600000
	cq = base.I64_div_s(i, cp)
	cr = base.I64_rem_s((i-cq*cp)>>(uint(k)%64)+cq, int64(24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(cr>>(uint(k)%64))&24 + base.I32_wrap_i64(cr)
	dN = base.I64_div_u_s(i+46387767571200000, int64(86400000))
	aY = 3
	aZ = base.I32_wrap_i64(dN)<<2 | aY
	a0 = 146097
	a1 = base.I32_div_u_s(aZ, a0)
	cs = base.I64_extend_i32_u(aZ-a1*a0|aY) * 2939745
	T = base.I32_wrap_i64(cs)
	c1 = base.B2i32(3598247879 < uint32(T))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1*100 + base.I32_wrap_i64(int64(uint64(cs)>>32)) + c1 - 1468000
	c2 = base.I32_div_u_s(T, int32(11758980))
	a2 = c2*2141 + 132377
	if 3598247879 < uint32(T) {
		goto ae
	}
	a3 = 1
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(a2)>>16) + a3
	c3 = base.I32_div_u_s(a2&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c3 + 1
	goto aa
ac:
	ao = p + 1
	c0 = base.B2i32(ao < p)
	if Q|c0 != 0 {
		goto h
	}
	if ao < p {
		goto ag
	}
	cg = ao
ah:
	if Q != 0 {
		goto ai
	}
	ch = cg
aj:
	ci = ch
	R = x - 1000000000
	goto ad
ag:
	cg = 0
	goto ah
ai:
	ch = 1
	goto aj
ae:
	a3 = -11
	goto af
ak:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l4))) = F
	dO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = dO
	da = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = da
	d = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ct = *(*int64)(unsafe.Add(a, uint32(a5)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	q = cu - ct
	U = base.B2i32(0 < ct) ^ base.B2i32(q < cu)
	if y < 0 {
		goto al
	}
	if U != 0 {
		goto i
	}
	a8 = y
	cx = q
am:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(a4))) = cx
	goto ak
al:
	aq = q - 1
	c9 = base.B2i32(q <= aq)
	if U|c9 != 0 {
		goto i
	}
	if q <= aq {
		goto an
	}
	cv = aq
ao:
	if U != 0 {
		goto ap
	}
	cw = cv
aq:
	a8 = y + 1000000000
	cx = cw
	goto am
an:
	cv = 0
	goto ao
ap:
	cw = -1
	goto aq
Z:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	d = 0
	goto a
C:
	ar = r - 1
	db = base.B2i32(r <= ar)
	if V|db != 0 {
		goto c
	}
	if r <= ar {
		goto ar
	}
	cz = ar
as:
	if V != 0 {
		goto at
	}
	cA = cz
au:
	l = cA
	goto D
ar:
	cz = 0
	goto as
at:
	cA = -1
	goto au
E:
	W = bc + 1000000000
	goto F
G:
	X = base.B2i32(bd < W) - base.B2i32(W < bd)
	goto H
I:
	bf = 1
	goto J
K:
	bh = 3
	goto L
M:
	bi = 25534656
	goto N
O:
	br = bq
	goto P
Q:
	bs = -1
	goto R
av:
	bR = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 763, bR, 1)
	a = m.M
	c = m.StepsLeft
	d = bR
	goto a
T:
	bt = ab
	goto U
V:
	bz = -11
	goto W
b:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	bG = b + 24
	bH = b + 168
	m.StepsLeft = c - 1
	dF = Fn8284(m, l0, w, bG, bH)
	a = m.M
	c = m.StepsLeft
	if dF == af {
		goto j
	}
	bI = 0
	m.StepsLeft = c - 1
	dG = Fn8292(m, l0, bH, w, bG, bI, b+8)
	a = m.M
	c = m.StepsLeft
	if dG == bI {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = bK - bJ
	if base.B2i32(0 < bJ) != base.B2i32(A < bK) {
		goto c
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = cJ - cI
	ag = base.B2i32(0 < cI) ^ base.B2i32(t < cJ)
	if A < 0 {
		goto aw
	}
	if ag != 0 {
		goto c
	}
	B = A
	u = t
ax:
	bL = 0
	ax = 0
	if u == ax {
		goto ay
	}
	ah = base.B2i32(ax < u) - base.B2i32(u < ax)
az:
	if 0 < ah {
		goto aA
	}
	bM = int32(uint32(ah&128) >> 7)
aB:
	if bs == bM {
		goto aC
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	bN = 5
	if bN <= l3 {
		goto aD
	}
	bO = l3
aE:
	m.StepsLeft = c - 1
	ai = Fn7815(m, l0, l1+24, b+112, b+60, bO, b+168)
	a = m.M
	c = m.StepsLeft
	if ai == 0 {
		d = ai
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dW
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = u
	d = ai
	goto a
X:
	if z != -271821 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(ae == 4)&base.B2i32(bB == 19) == 0 {
		goto aF
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dy != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dz != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dA != 0 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dB != 0 {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dC != 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dD != 0 {
		goto b
	}
	goto d
aF:
	bC = 4
	if ae == bC {
		goto aG
	}
	bD = base.B2i32(bC < ae)
aH:
	if bD != 0 {
		goto b
	}
	goto d
aG:
	bD = base.B2i32(19 < bB)
	goto aH
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 14 <= dE {
		goto d
	}
	goto b
aC:
	bP = 1
	bQ = ab + bP
	if br != bQ {
		ab = bQ
		ac = ac - bP
		goto S
	}
	goto av
j:
	d = 0
	goto a
aw:
	aw = t - 1
	dH = base.B2i32(t <= aw)
	if ag|dH != 0 {
		goto c
	}
	if t <= aw {
		goto aI
	}
	cK = aw
aJ:
	if ag != 0 {
		goto aK
	}
	cL = cK
aL:
	B = A + 1000000000
	u = cL
	goto ax
aI:
	cK = 0
	goto aJ
aK:
	cL = -1
	goto aL
ay:
	ah = base.B2i32(bL < B) - base.B2i32(B < bL)
	goto az
aA:
	bM = -1
	goto aB
aD:
	bO = bN
	goto aE
}
func Fn8447(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dw, c, aB, aC, aD, J, dx, dy, aE, aF, A, dz, dA, aG, aH, B int32
	var q, aI, K, aJ, aK, L, N, O, C, aL, P, Q, aM, dB, x, R int32
	var aN, S, aO, D, dC, r, dD, u, dE, dF, dG, aP, aQ, T, dH, dI int32
	var dJ, aR, dK, dL, aS, aT, aU, dM, dN, dO, aV, dP, aW, dQ, aX, dR int32
	var dS, d, U, dT, g, V, dU, W, dV, X, aY, Y, Z, aZ, dW, a0 int32
	var a1, a2, a3, a4, a5, a6, h, i, a7, dX, a8, dY, a9, dZ, ba, d0 int32
	var E, d1, d2, d3, d4, bb, bc, bd, d5, d6, d7, be, d8, bf, d9, bg int32
	var ea, eb, ec, bh, ed, bi, ee, bj, aa, ab, ef, bk, eg, bl, eh, bm int32
	var ei, bn, F, ac, s, ej, v, ek, el, em, bo, bp, ad, en, eo, ep int32
	var bq, eq, er, br, bs, bt, es, et, eu, bu, ev, bv, ew, bw, ex, ey int32
	var e, ae, ez, j, af, eA, ag, eB, ah, bx, ai, aj, by, eC, bz, bA int32
	var bB, bC, bD, bE, bF, k, l, bG, eD, bH, eE, bI, eF, bJ, eG, G int32
	var eH, eI, eJ, eK, bK, bL, bM, eL, eM, eN, bN, eO, bO, eP, bP, eQ int32
	var eR, eS, bQ, eT, bR, eU, bS, ak, al, eV, bT, eW, bU, eX, bV, eY int32
	var bW, bX, bY, eZ, bZ, b0, am, e0, b1, H, e1, b2, b3, b4, b5, b6 int32
	var e2, b7, b8, e3, e4, b9, ca, cb, cc, e5, e6, cd, e7, e8, ce, cf int32
	var cg, an, ch, e9, fa, ci, fb, fc, cj, ck, cl, ao, fd, fe, cm, cn int32
	var co, cp, ff, cq, cr, fg, fh, cs, ct, cu, cv, fi, fj, cw, fk, fl int32
	var cx, cy, cz, ap, cA, fm, fn, cB, fo, fp, cC, cD, cE, aq, fq, fr int32
	var cF, cG, fs, ft, cH, cI, cJ, y, w, fu, fv, cK, fw, t, fx, fy int32
	var fz, cL, cM, ar, fA, fB, cN, cO, fC, fD, cP, cQ, cR, fE, z, cS int32
	var fF, fG, fH, cT, fI, cU, fJ, cV, fK, f, as, fL, n, at, fM, au int32
	var fN, av, cW, aw, ax, cX, fO, cY, cZ, c0, c1, c2, c3, c4, o, p int32
	var c5, fP, c6, fQ, c7, fR, c8, fS, I, fT, fU, fV, fW, c9, da, db int32
	var fX, fY, fZ, dc, f0, dd, f1, de, f2, f3, f4, df, f5, dg, f6, dh int32
	var ay, az, f7, di, f8, dj, f9, dk, ga, dl, dm, aA, gb, gc, dn, gd int32
	var do, ge, dp, gf, gg, dq, gh, dr, gi, ds, gj, gk, dt, gl, du, gm int32
	var dv int32
	var gn, gp, gq int64
	_, _, _, _, _, _, _, _, _, _, _ = dM, es, e5, e9, fd, fi, fm, fq, fu, fE, fF
	dw = m.G0
	c = dw - 272
	m.G0 = c
	aB = 8637602
	m.StepsLeft = b - 1
	aC = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto A
	}
	aD = 0
B:
	J = aC + aD
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	switch dx {
	case 0:
		A = aB
		goto e
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
E:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = l0 + 44
	aI = l0 + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(K == 0)|base.B2i32(K != aJ) != 0 {
		P = K
		Q = aJ
		goto v
	}
	aK = 1
	L = A + aK
	N = B + aK
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if C == 0 {
		P = C
		Q = O
		goto v
	}
	aL = 1
	if C == O {
		L = L + aL
		N = N + aL
		goto F
	}
	P = C
	Q = O
v:
	if P-Q != 0 {
		goto G
	}
	aM = 88
H:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dB != 2 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aN = 0
	if base.B2i32(R == aN)|base.B2i32(R == 25542640) == aN {
		goto I
	}
J:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO = 0
	if base.B2i32(S == aO)|base.B2i32(S == 25542640) == aO {
		goto K
	}
L:
	if x == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
g:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(D)
	m.StepsLeft = b - 1
	Fn8478(m, aI, l0+aM+4)
	a = m.M
	b = m.StepsLeft
	dC = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 25837860
	r = c + 208
	dD = m.G0
	u = dD - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch dF {
	case 0:
		T = 8637602
		goto h
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	B = l0 + 67
	goto f
e:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	switch dz {
	case 0:
		B = aB
		goto f
	case 1:
		goto O
	case 2:
		goto P
	default:
		goto E
	}
C:
	A = J + 19
	goto e
D:
	dy = *(*int32)(unsafe.Add(a, uint32(J)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if aE != 0 {
		goto Q
	}
	aF = 8637602
R:
	A = aF
	goto e
A:
	aD = 648
	goto B
Q:
	aF = aE
	goto R
P:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if aG != 0 {
		goto S
	}
	aH = 8637602
T:
	B = aH
	goto f
S:
	aH = aG
	goto T
G:
	aM = 48
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto L
U:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if dS&1 == 0 {
		goto a
	}
	d = c + 144
	U = 8391312
	dT = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = b - 1
	g = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	V = 0
	m.StepsLeft = b - 1
	dU = Fn8754(m, d, g, g, V, V, V)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dU != 0 {
		goto V
	}
	if W&4 == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = d7 - 4
	d8 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = d8 - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = d9 - 4
	if bg == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
i:
	ea = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ea)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
w:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if eb&4 == 0 {
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bh = ec - 4
	ed = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = ed - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bj = ee - 4
	if bj == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
j:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(aa)
	ab = base.I32_extend16_s(aa)
	if aa&2 == 0 {
		goto W
	}
	bk = ab >> 5 << 1
	if bk != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if ab&4 == 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = eg - 4
	eh = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = eh - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = ei - 4
	if bn == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
a:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = F
	ac = 2
	m.StepsLeft = b - 1
	Fn8545(m, l0+124, c+208, ac, ac, c+140)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	s = c + 144
	ej = m.G0
	v = ej - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch el {
	case 0:
		ad = 8637602
		goto k
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	dH = Fn8533(m, dE, T, 8469836, D, 8455494, u+8, u+12)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dI <= 0 {
		goto ab
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dN&4 == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = dO - 4
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = dP - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = dQ - 4
	if aX == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
l:
	dR = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
ac:
	m.G0 = u + 16
	goto U
M:
	T = l0 + 67
	goto h
N:
	dG = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if aP != 0 {
		goto ad
	}
	aQ = 8637602
ae:
	T = aQ
	goto h
ad:
	aQ = aP
	goto ae
ab:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if aR&1 != 0 {
		goto af
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aS = base.I32_extend16_s(aR)
	if aS < 0 {
		goto ag
	}
	aT = aS >> 5
ah:
	aU = aT
ai:
	m.StepsLeft = b - 1
	dM = Fn8759(m, r, 0, aU, dH, 0, dJ)
	a = m.M
	b = m.StepsLeft
	goto ac
af:
	dK = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(dK)
	aU = 0
	goto ai
ag:
	aT = dL
	goto ah
V:
	if 0 < g {
		goto aj
	}
	bd = W
ak:
	d5 = bd&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(d5)
	goto w
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	d6 = bc | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(d6)
	goto w
aj:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W&2 != 0 {
		goto am
	}
	X = dV
an:
	aY = g & 7
	if aY == 0 {
		goto ao
	}
	Y = U
	Z = X
	aZ = aY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(dW)
	a0 = Z + 2
	a1 = 1
	a2 = Y + a1
	a3 = aZ - a1
	if a3 != 0 {
		Y = a2
		Z = a0
		aZ = a3
		goto ap
	}
	a4 = a2
	a5 = a0
	a6 = g & -8
aq:
	if 8 <= uint32(g) {
		goto ar
	}
as:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(g) {
		goto al
	}
	bd = bc
	goto ak
am:
	X = c + 150
	goto an
ao:
	a4 = U
	a5 = X
	a6 = g
	goto aq
ar:
	h = a4
	i = a5
	a7 = a6 + 8
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dX)
	a8 = 2
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+a8))) = uint16(dY)
	a9 = 4
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+a8))))
	*(*uint16)(unsafe.Add(a, uint32(i+a9))) = uint16(dZ)
	ba = 6
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+ba))) = uint16(d0)
	E = 8
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+a9))))
	*(*uint16)(unsafe.Add(a, uint32(i+E))) = uint16(d1)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(d2)
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+ba))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(d4)
	bb = a7 - E
	if E < bb {
		h = h + E
		i = i + 16
		a7 = bb
		goto at
	}
	goto as
W:
	gn = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = gn
	if 0 <= ab {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = ef
	goto a
X:
	base.MemoryCopy(m, c+214, c+150, bk)
	goto Y
au:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if ey&1 == 0 {
		goto b
	}
	e = c + 76
	ae = 8582677
	ez = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ez)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	m.StepsLeft = b - 1
	j = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	af = 0
	m.StepsLeft = b - 1
	eA = Fn8754(m, e, j, j, af, af, af)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if eA != 0 {
		goto av
	}
	if ag&4 == 0 {
		goto m
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = eN - 4
	eO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = eO - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bP = eP - 4
	if bP == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
m:
	eQ = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eQ)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
x:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if eR&4 == 0 {
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bQ = eS - 4
	eT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = eT - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bS = eU - 4
	if bS == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
n:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(ak)
	al = base.I32_extend16_s(ak)
	if ak&2 == 0 {
		goto aw
	}
	bT = al >> 5 << 1
	if bT != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if al&4 == 0 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = eW - 4
	eX = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = eX - 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = eY - 4
	if bW == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
b:
	bX = 2
	m.StepsLeft = b - 1
	Fn8545(m, l0+192, c+144, bX, bX, c+140)
	a = m.M
	b = m.StepsLeft
	bY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+148)))
	b0 = base.I32_extend16_s(bZ)
	if b0 < bY {
		goto az
	}
	am = b0 >> 5
aA:
	if 0 < am {
		goto aB
	}
aC:
	cm = l0 + 336
	cn = l0 + 400
	co = l0 + 408
	cp = l0 + 344
aD:
	ff = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(ff)
	cq = 0
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+340)))
	if cr&1 != 0 {
		goto aE
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cp)))
	cs = base.I32_extend16_s(cr)
	if cs < 0 {
		goto aF
	}
	ct = cs >> 5
aG:
	cu = ct
aH:
	cv = 1
	m.StepsLeft = b - 1
	fi = Fn8759(m, cm, cq, cu, c+76, 0, cv)
	a = m.M
	b = m.StepsLeft
	fj = 91
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(fj)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+404)))
	if cw&cv != 0 {
		goto aI
	}
	fl = *(*int32)(unsafe.Add(a, uint32(co)))
	cx = base.I32_extend16_s(cw)
	if cx < 0 {
		goto aJ
	}
	cy = cx >> 5
aK:
	cz = cy
aL:
	ap = 0
	cA = 1
	m.StepsLeft = b - 1
	fm = Fn8759(m, cn, ap, cz, c+76, ap, cA)
	a = m.M
	b = m.StepsLeft
	fn = 41
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(fn)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	if cB&cA != 0 {
		goto aM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	cC = base.I32_extend16_s(cB)
	if cC < 0 {
		goto aN
	}
	cD = cC >> 5
aO:
	cE = cD
aP:
	aq = 0
	m.StepsLeft = b - 1
	fq = Fn8759(m, l0+464, aq, cE, c+76, aq, 1)
	a = m.M
	b = m.StepsLeft
	fr = 93
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(fr)
	cF = aq
aQ:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+532)))
	if cG&1 != 0 {
		goto aR
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	cH = base.I32_extend16_s(cG)
	if cH < 0 {
		goto aS
	}
	cI = cH >> 5
aT:
	cJ = cI
aU:
	y = 0
	w = c + 76
	m.StepsLeft = b - 1
	fu = Fn8759(m, l0+528, y, cJ, w, y, 1)
	a = m.M
	b = m.StepsLeft
	fv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(fv)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
	cK = 8469869
	fw = m.G0
	t = fw - 80
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = y
	fx = *(*int32)(unsafe.Add(a, uint32(q)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch fy {
	case 0:
		ar = 8637602
		goto o
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	en = Fn8533(m, ek, ad, 8469836, F, 8469828, v+8, v+12)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if eo <= 0 {
		goto aX
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if et&4 == 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bu = eu - 4
	ev = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = ev - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bw = ew - 4
	if bw == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
p:
	ex = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(ex)
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
aY:
	m.G0 = v + 16
	goto au
Z:
	ad = l0 + 67
	goto k
aa:
	em = *(*int32)(unsafe.Add(a, uint32(q)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if bo != 0 {
		goto aZ
	}
	bp = 8637602
a0:
	ad = bp
	goto k
aZ:
	bp = bo
	goto a0
aX:
	ep = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if bq&1 != 0 {
		goto a1
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = base.I32_extend16_s(bq)
	if br < 0 {
		goto a2
	}
	bs = br >> 5
a3:
	bt = bs
a4:
	m.StepsLeft = b - 1
	es = Fn8759(m, s, 0, bt, en, 0, ep)
	a = m.M
	b = m.StepsLeft
	goto aY
a1:
	eq = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(eq)
	bt = 0
	goto a4
a2:
	bs = er
	goto a3
av:
	if 0 < j {
		goto a5
	}
	bM = ag
a6:
	eL = bM&31 | j<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eL)
	goto x
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	eM = bL | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eM)
	goto x
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ag&2 != 0 {
		goto a8
	}
	ah = eB
a9:
	bx = j & 7
	if bx == 0 {
		goto ba
	}
	ai = ae
	aj = ah
	by = bx
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(eC)
	bz = aj + 2
	bA = 1
	bB = ai + bA
	bC = by - bA
	if bC != 0 {
		ai = bB
		aj = bz
		by = bC
		goto bb
	}
	bD = bB
	bE = bz
	bF = j & -8
bc:
	if 8 <= uint32(j) {
		goto bd
	}
be:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(j) {
		goto a7
	}
	bM = bL
	goto a6
a8:
	ah = c + 82
	goto a9
ba:
	bD = ae
	bE = ah
	bF = j
	goto bc
bd:
	k = bD
	l = bE
	bG = bF + 8
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(eD)
	bH = 2
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	*(*uint16)(unsafe.Add(a, uint32(l+bH))) = uint16(eE)
	bI = 4
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(k+bH))))
	*(*uint16)(unsafe.Add(a, uint32(l+bI))) = uint16(eF)
	bJ = 6
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	*(*uint16)(unsafe.Add(a, uint32(l+bJ))) = uint16(eG)
	G = 8
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(k+bI))))
	*(*uint16)(unsafe.Add(a, uint32(l+G))) = uint16(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(eI)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bJ))))
	*(*uint16)(unsafe.Add(a, uint32(l+12))) = uint16(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+14))) = uint16(eK)
	bK = bG - G
	if G < bK {
		k = k + G
		l = l + 16
		bG = bK
		goto bf
	}
	goto be
aw:
	gp = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = gp
	if 0 <= al {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eV
	goto b
ax:
	base.MemoryCopy(m, c+150, c+82, bT)
	goto ay
bg:
	b3 = l0 + 408
	b4 = l0 + 400
	b5 = l0 + 344
	b6 = l0 + 336
	if H < 0 {
		cm = b6
		cn = b4
		co = b3
		cp = b5
		goto aD
	}
	e2 = 65288
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(e2)
	b7 = 0
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+340)))
	if b8&1 != 0 {
		goto bh
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b9 = base.I32_extend16_s(b8)
	if b9 < 0 {
		goto bi
	}
	ca = b9 >> 5
bj:
	cb = ca
bk:
	cc = 1
	m.StepsLeft = b - 1
	e5 = Fn8759(m, b6, b7, cb, c+76, 0, cc)
	a = m.M
	b = m.StepsLeft
	e6 = 65339
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(e6)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+404)))
	if cd&cc != 0 {
		goto bl
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ce = base.I32_extend16_s(cd)
	if ce < 0 {
		goto bm
	}
	cf = ce >> 5
bn:
	cg = cf
bo:
	an = 0
	ch = 1
	m.StepsLeft = b - 1
	e9 = Fn8759(m, b4, an, cg, c+76, an, ch)
	a = m.M
	b = m.StepsLeft
	fa = 65289
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(fa)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	if ci&ch != 0 {
		goto bp
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	cj = base.I32_extend16_s(ci)
	if cj < 0 {
		goto bq
	}
	ck = cj >> 5
br:
	cl = ck
bs:
	ao = 0
	m.StepsLeft = b - 1
	fd = Fn8759(m, l0+464, ao, cl, c+76, ao, 1)
	a = m.M
	b = m.StepsLeft
	fe = 65341
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(fe)
	cF = ao
	goto aQ
az:
	am = eZ
	goto aA
aB:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bZ&2 != 0 {
		goto bt
	}
	b1 = e0
bu:
	H = bY
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+H))))
	if e1 == 65288 {
		goto bg
	}
	b2 = H + 2
	if am<<1 != b2 {
		H = b2
		goto bv
	}
	goto aC
bt:
	b1 = c + 150
	goto bu
bh:
	e3 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(e3)
	cb = 0
	goto bk
bi:
	ca = e4
	goto bj
bl:
	e7 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(e7)
	cg = b7
	goto bo
bm:
	cf = e8
	goto bn
bp:
	fb = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(fb)
	cl = an
	goto bs
bq:
	ck = fc
	goto br
aE:
	fg = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(fg)
	cu = 0
	goto aH
aF:
	ct = fh
	goto aG
aI:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(fk)
	cz = cq
	goto aL
aJ:
	cy = fl
	goto aK
aM:
	fo = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(fo)
	cE = ap
	goto aP
aN:
	cD = fp
	goto aO
aR:
	fs = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+532)) = uint16(fs)
	cJ = cF
	goto aU
aS:
	cI = ft
	goto aT
bw:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if fK&1 == 0 {
		goto c
	}
	f = c + 12
	as = 8389830
	fL = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	m.StepsLeft = b - 1
	n = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	at = 0
	m.StepsLeft = b - 1
	fM = Fn8754(m, f, n, n, at, at, at)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fM != 0 {
		goto bx
	}
	if au&4 == 0 {
		goto q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dc = fZ - 4
	f0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = f0 - 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if dd != 0 {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	de = f1 - 4
	if de == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
q:
	f2 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(f2)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
y:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if f3&4 == 0 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	df = f4 - 4
	f5 = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = f5 - 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg != 0 {
		goto r
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dh = f6 - 4
	if dh == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
r:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ay)
	az = base.I32_extend16_s(ay)
	if ay&2 == 0 {
		goto by
	}
	di = az >> 5 << 1
	if di != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if az&4 == 0 {
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dj = f8 - 4
	f9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	if dk != 0 {
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dl = ga - 4
	if dl == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
c:
	dm = 2
	m.StepsLeft = b - 1
	Fn8545(m, l0+260, c+76, dm, dm, c+140)
	a = m.M
	b = m.StepsLeft
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+604)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if gb&4 == aA {
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dn = gc - 4
	gd = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = gd - 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	if do != 0 {
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dp = ge - 4
	if dp == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if gf&4 == 0 {
		goto t
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	dq = gg - 4
	gh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = gh - 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	if dr != 0 {
		goto t
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ds = gi - 4
	if ds == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, ds)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 25837860
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if gj&4 == 0 {
		goto u
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dt = gk - 4
	gl = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = gl - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	if du != 0 {
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dv = gm - 4
	if dv == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = c + 272
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	fA = Fn8533(m, fx, ar, 8469836, y, cK, t+72, t+76)
	a = m.M
	b = m.StepsLeft
	fB = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if 0 < fB {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if cN <= 0 {
		goto z
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if cO&1 != 0 {
		goto bB
	}
	fD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cP = base.I32_extend16_s(cO)
	if cP < 0 {
		goto bC
	}
	cQ = cP >> 5
bD:
	cR = cQ
bE:
	m.StepsLeft = b - 1
	fE = Fn8759(m, w, 0, cR, fA, 0, cN)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = t + 80
	goto bw
aV:
	ar = l0 + 67
	goto o
aW:
	fz = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if cL != 0 {
		goto bF
	}
	cM = 8637602
bG:
	ar = cM
	goto o
bF:
	cM = cL
	goto bG
z:
	m.StepsLeft = b - 1
	z = Fn8756(m, t+8, cK, -1)
	a = m.M
	b = m.StepsLeft
	cS = 0
	m.StepsLeft = b - 1
	fF = Fn8750(m, w, z, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = 25837860
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if fG&4 == cS {
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cT = fH - 4
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = fI - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cU != 0 {
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cV = fJ - 4
	if cV == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
	goto d
bB:
	fC = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(fC)
	cR = 0
	goto bE
bC:
	cQ = fD
	goto bD
bx:
	if 0 < n {
		goto bH
	}
	db = au
bI:
	fX = db&31 | n<<5
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fX)
	goto y
bJ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	fY = da | 65504
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fY)
	goto y
bH:
	fN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if au&2 != 0 {
		goto bK
	}
	av = fN
bL:
	cW = n & 7
	if cW == 0 {
		goto bM
	}
	aw = as
	ax = av
	cX = cW
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(fO)
	cY = ax + 2
	cZ = 1
	c0 = aw + cZ
	c1 = cX - cZ
	if c1 != 0 {
		aw = c0
		ax = cY
		cX = c1
		goto bN
	}
	c2 = c0
	c3 = cY
	c4 = n & -8
bO:
	if 8 <= uint32(n) {
		goto bP
	}
bQ:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 1023 < uint32(n) {
		goto bJ
	}
	db = da
	goto bI
bK:
	av = c + 18
	goto bL
bM:
	c2 = as
	c3 = av
	c4 = n
	goto bO
bP:
	o = c2
	p = c3
	c5 = c4 + 8
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fP)
	c6 = 2
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*uint16)(unsafe.Add(a, uint32(p+c6))) = uint16(fQ)
	c7 = 4
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o+c6))))
	*(*uint16)(unsafe.Add(a, uint32(p+c7))) = uint16(fR)
	c8 = 6
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*uint16)(unsafe.Add(a, uint32(p+c8))) = uint16(fS)
	I = 8
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(o+c7))))
	*(*uint16)(unsafe.Add(a, uint32(p+I))) = uint16(fT)
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(p+10))) = uint16(fU)
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(o+c8))))
	*(*uint16)(unsafe.Add(a, uint32(p+12))) = uint16(fV)
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(fW)
	c9 = c5 - I
	if I < c9 {
		o = o + I
		p = p + 16
		c5 = c9
		goto bR
	}
	goto bQ
by:
	gq = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gq
	if 0 <= az {
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f7
	goto c
bz:
	base.MemoryCopy(m, c+82, c+18, di)
	goto bA
}
func Fn8900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bw, c, S, p, z, aM, T, f, as, at, q, bx, aN, by, bz int32
	var bA, d, g, A, aO, bB, aP, aQ, au, aR, aS, aT, B, bC, bD, aU int32
	var t, C, aV, aW, aX, aY, u, aZ, av, aw, ax, ay, az, bE, v, a0 int32
	var a1, a2, a3, j, U, D, a4, a5, E, a6, V, k, aA, aB, W, bF int32
	var a7, bG, bH, bI, F, G, bJ, a8, a9, H, ba, I, J, K, X, bK int32
	var w, bL, Y, bb, Z, bc, aC, bM, aD, bd, be, bf, bg, aE, aF, bh int32
	var L, aa, ab, r, h, l, e, aG, bi, bN, ac, bj, bk, ad, bl, ae int32
	var af, bm, bn, n, bo, aH, N, ag, aI, ah, ai, aj, ak, al, i, O int32
	var x, o, am, bp, s, aJ, bq, an, ao, br, bs, P, bO, aK, bt, ap int32
	var aq, bu, bv, Q, R, bP, ar int32
	var aL int64
	y = 0
	bw = m.G0
	c = bw - 32
	m.G0 = c
	if l0 == 4 {
		goto y
	}
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	if l0 == 2 {
		goto z
	}
	bh = 25593104
A:
	L = y
	aa = y
	ab = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4 <= L {
		goto B
	}
	r = L
	h = aa
	l = ab
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3+r<<1))))
	if uint32(e) <= 382 {
		goto D
	}
	if 55295 < uint32(e) {
		ai = r
		aj = h
		ak = e
		al = l
		goto b
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&4094)+uint32(_consts[52]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<3+e&31<<1)+uint32(_consts[52]))))
	if ac&8 != 0 {
		ai = r
		aj = h
		ak = e
		al = l
		goto b
	}
	bj = 1
	bk = r + bj
	if base.B2i32(ac&3 != bj)|base.B2i32(uint32(ac) < 128) != 0 {
		N = bk
		ag = h
		aI = e
		ah = l
		goto g
	}
	ad = bk
	bl = base.I32_extend16_s(ac) >> 7
E:
	ae = ad + (l ^ -1)
	if ae <= 0 {
		goto F
	}
	if uint32(h^2147483647) < uint32(ae) {
		goto o
	}
	af = h + ae
	if l2 < af {
		n = af
		goto h
	}
	bm = ae << 1
	if bm == 0 {
		n = af
		goto h
	}
	bn = 1
	base.MemoryCopy(m, l1+h<<(uint(bn)%32), l3+l<<(uint(bn)%32), bm)
	n = af
h:
	if n < 0 {
		goto o
	}
	bo = e + bl
	if n < l2 {
		goto G
	}
	if n == 2147483647 {
		aH = -1
		goto H
	}
I:
	aH = n + 1
H:
	if 0 <= aH {
		N = ad
		ag = aH
		aI = bo
		ah = ad
		goto g
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
i:
	R = 0
p:
	bP = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bP {
		ar = R
		goto j
	}
	if l2 < R {
		goto J
	}
K:
	ar = R
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return ar
y:
	if l4 <= 0 {
		goto i
	}
	S = 0
	p = y
	z = y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	T = z + aM
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l3+z<<(uint(aM)%32)))))
	if base.B2i32(T == l4)|base.B2i32(f&64512 != 55296) == 0 {
		goto M
	}
	if 55295 < uint32(f) {
		goto q
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&4094)+uint32(_consts[52]))))
	d = f
	g = T
	A = f&31 + bx<<2
c:
	aO = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(aO)%32))+uint32(_consts[52]))))
	aP = bB & 7
	aQ = S & aO
	if uint32(aP) < 4 {
		goto N
	}
	au = aQ
O:
	if base.B2i32(uint32(d-8487) < 4294959689)|base.B2i32(uint32(d-1024) < 6912) != 0 {
		goto k
	}
	if uint32(d) < 1024 {
		goto P
	}
	if 8192 <= uint32(d) {
		goto Q
	}
	aR = -15872
	aS = 25856624
R:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+d<<1+aR))))
	if aT == 0 {
		goto k
	}
	t = aT
S:
	C = t & 1023
	aV = 0
	if base.B2i32(t&4096 == aV)|base.B2i32(S&6 == aV) != 0 {
		u = t
		goto r
	}
	aW = C - 921
	if aW != 12 {
		goto T
	}
	aX = 0
U:
	if aX != 0 {
		u = t
		goto r
	}
	if S&4 != 0 {
		goto V
	}
	aY = 65536
W:
	u = t | aY
r:
	aZ = int32(uint32(u)>>13) & 1
	av = u & 16384
	if l4 <= g {
		j = u
		U = g
		D = aZ
		goto s
	}
	aw = u
	ax = g
	ay = l3 + g<<1
	az = aZ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	switch bE - 768 {
	case 0, 1, 2, 3, 17, 66:
		v = 16384
		goto a
	case 4, 6, 19, 20, 67:
		goto Y
	default:
		j = aw
		U = ax
		D = az
	case 8:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	}
s:
	if av != 0 {
		goto ac
	}
	a4 = 2
ad:
	if j&53248 == 20480 {
		goto ae
	}
	a5 = 0
af:
	if base.B2i32(j&16384 == 0)|base.B2i32(C != 919)|(D|aQ) != 0 {
		goto t
	}
	E = U
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4 <= E {
		goto ah
	}
	a6 = 1
	V = E + a6
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3+E<<(uint(a6)%32)))))
	if base.B2i32(V == l4)|base.B2i32(k&64512 != 55296) == 0 {
		goto ai
	}
	if 55295 < uint32(k) {
		goto u
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&4094)+uint32(_consts[52]))))
	F = V
	G = k&31 + bF<<2
d:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[52]))))
	a8 = bJ & 7
	if 3 < uint32(a8) {
		E = F
		goto ag
	}
	if a8 != 0 {
		goto t
	}
ah:
	if av != 0 {
		goto aj
	}
	a9 = 919
ak:
	I = j
	J = a9
	K = base.B2i32(av == 0)
e:
	if p < l2 {
		goto al
	}
	if p == 2147483647 {
		goto f
	}
am:
	X = p + 1
	if I&98304 != 0 {
		goto an
	}
	w = X
ao:
	if K != 0 {
		goto ap
	}
	Y = w
aq:
	if D <= 0 {
		bf = Y
		goto ar
	}
	bb = 1
	Z = Y
	bc = D + bb
	aC = l1 + Y<<(uint(bb)%32)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z < l2 {
		goto at
	}
	if Z == 2147483647 {
		goto f
	}
au:
	aD = 1
	bd = Z + aD
	be = bc - aD
	if uint32(aD) < uint32(be) {
		Z = bd
		bc = be
		aC = aC + 2
		goto as
	}
	bf = bd
ar:
	bg = a5 | au
	aE = bf
	aF = U
av:
	if aF < l4 {
		S = bg
		p = aE
		z = aF
		goto L
	}
	R = aE
	goto p
aw:
	if 919551 < uint32(q) {
		d = q
		g = at
		A = 13540
		goto c
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[53]))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+bz<<1)+uint32(_consts[52]))))
	d = q
	g = at
	A = as&31 + bA<<2
	goto c
q:
	if uint32(f) < 56320 {
		goto ax
	}
	aN = 0
ay:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&4094+aN)+uint32(_consts[52]))))
	d = f
	g = T
	A = f&31 + by<<2
	goto c
M:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l3+T<<1))))
	if as&64512 != 56320 {
		goto q
	}
	at = z + 2
	q = f<<10 + as - 56613888
	if uint32(q) <= 1114111 {
		goto aw
	}
	d = q
	g = at
	A = 3596
	goto c
ax:
	aN = 640
	goto ay
N:
	au = base.B2i32(aP != 0)
	goto O
k:
	B = 0
	m.StepsLeft = b - 1
	bC = Fn8554(m, d, B, B, c, 4, 1)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aU = Fn8896(m, l1, p, l2, bC, bD, g-z, B, B)
	a = m.M
	b = m.StepsLeft
	if aU < B {
		goto az
	}
	bg = au
	aE = aU
	aF = g
	goto av
Q:
	if d == 8486 {
		t = 5033
		goto S
	}
	goto k
P:
	aR = -1760
	aS = 25856336
	goto R
az:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	ar = 0
	goto j
T:
	aX = aW
	goto U
V:
	aY = 32768
	goto W
aA:
	j = a0
	U = l4
	D = a2
	goto s
a:
	a0 = v | aw
	a1 = 1
	a2 = int32(uint32(v)>>13)&a1 + az
	a3 = ax + a1
	if l4 != a3 {
		aw = a0
		ax = a3
		ay = ay + 2
		az = a2
		goto X
	}
	goto aA
Y:
	v = 131072
	goto a
ab:
	v = 8192
	goto a
aa:
	v = 81920
	goto a
Z:
	v = 65536
	goto a
ac:
	a4 = 4
	goto ad
ae:
	a5 = a4
	goto af
t:
	H = 0
	if j&32768 == H {
		I = j
		J = C
		K = H
		goto e
	}
	ba = C - 921
	if ba != 0 {
		goto aB
	}
	I = 0
	J = 938
	K = H
	goto e
aC:
	if 919551 < uint32(W) {
		F = aB
		G = 13540
		goto d
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(W)>>10)&4194302)+uint32(_consts[53]))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(W)>>4)&126+bH<<1)+uint32(_consts[52]))))
	F = aB
	G = aA&31 + bI<<2
	goto d
u:
	if uint32(k) < 56320 {
		goto aD
	}
	a7 = 0
aE:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&4094+a7)+uint32(_consts[52]))))
	F = V
	G = k&31 + bG<<2
	goto d
ai:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l3+V<<1))))
	if aA&64512 != 56320 {
		goto u
	}
	aB = E + 2
	W = k<<10 + aA - 56613888
	if uint32(W) <= 1114111 {
		goto aC
	}
	F = aB
	G = 3596
	goto d
aD:
	a7 = 640
	goto aE
aj:
	a9 = 905
	goto ak
aF:
	I = 0
	J = 939
	K = H
	goto e
aB:
	if ba == 12 {
		goto aF
	}
	I = j
	J = C
	K = H
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	ar = 0
	goto j
al:
	*(*uint16)(unsafe.Add(a, uint32(l1+p<<1))) = uint16(J)
	goto am
an:
	if X < l2 {
		goto aG
	}
	if X == 2147483647 {
		goto f
	}
aH:
	w = p + 2
	goto ao
aG:
	bK = 776
	*(*uint16)(unsafe.Add(a, uint32(l1+X<<1))) = uint16(bK)
	goto aH
ap:
	if w < l2 {
		goto aI
	}
	if w == 2147483647 {
		goto f
	}
aJ:
	Y = w + 1
	goto aq
aI:
	bL = 769
	*(*uint16)(unsafe.Add(a, uint32(l1+w<<1))) = uint16(bL)
	goto aJ
at:
	bM = 921
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(bM)
	goto au
z:
	bh = 25593488
	goto A
aK:
	ap = o - x
	if ap <= 0 {
		goto aL
	}
	if uint32(i^2147483647) < uint32(ap) {
		goto aM
	}
	aq = ap + i
	if l2 < aq {
		Q = aq
		goto l
	}
	bu = ap << 1
	if bu == 0 {
		Q = aq
		goto l
	}
	bv = 1
	base.MemoryCopy(m, l1+i<<(uint(bv)%32), l3+x<<(uint(bv)%32), bu)
	Q = aq
l:
	if 0 <= Q {
		R = Q
		goto p
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	goto i
v:
	if l4 <= o {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	am = o + 1
	if base.B2i32(O&64512 != 55296)|base.B2i32(l4 <= am) != 0 {
		s = am
		aJ = O
		goto w
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l3+am<<1))))
	if bp&64512 != 56320 {
		s = am
		aJ = O
		goto w
	}
	s = o + 2
	aJ = O<<10 + bp - 56613888
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	m.StepsLeft = b - 1
	bq = Fn8554(m, aJ, 4935, c, c+28, l0, 1)
	a = m.M
	b = m.StepsLeft
	if bq < 0 {
		L = s
		aa = i
		ab = x
		goto n
	}
	an = o - x
	if an <= 0 {
		goto aO
	}
	if uint32(i^2147483647) < uint32(an) {
		goto x
	}
	ao = i + an
	if l2 < ao {
		P = ao
		goto m
	}
	br = an << 1
	if br == 0 {
		P = ao
		goto m
	}
	bs = 1
	base.MemoryCopy(m, l1+i<<(uint(bs)%32), l3+x<<(uint(bs)%32), br)
	P = ao
m:
	if P < 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = 0
	m.StepsLeft = b - 1
	bt = Fn8896(m, l1, P, l2, bq, bO, s-o, aK, aK)
	a = m.M
	b = m.StepsLeft
	if aK <= bt {
		L = s
		aa = bt
		ab = s
		goto n
	}
x:
	goto aN
B:
	i = aa
	O = 0
	x = ab
	o = L
	goto v
b:
	i = aj
	O = ak
	x = al
	o = ai
	goto v
aP:
	ai = N
	aj = ag
	ak = aI & 65535
	al = ah
	goto b
g:
	if N < l4 {
		r = N
		h = ag
		l = ah
		goto C
	}
	goto aP
D:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+bh))))
	if aG == 128 {
		ai = r
		aj = h
		ak = e
		al = l
		goto b
	}
	bi = r + 1
	if aG == 0 {
		N = bi
		ag = h
		aI = e
		ah = l
		goto g
	}
	ad = bi
	bl = base.I32_extend8_s(aG)
	goto E
F:
	n = h
	goto h
G:
	*(*uint16)(unsafe.Add(a, uint32(l1+n<<1))) = uint16(bo)
	goto I
aO:
	P = i
	goto m
aL:
	Q = i
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	goto K
}
func Fn8963(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a1, c, ax, p, a2, q, a3, r, a4, s, a5, t, a6, u, a7, v int32
	var a8, w, a9, dL, x, ba, y, bb, z, bc, A, bd, B, be, C, bf int32
	var D, bg, dM, ay, E, bh, F, bi, G, bj, H, bk, I, bl, J, bm int32
	var K, bn, dN, L, bo, N, bp, dO, bq, O, br, P, bs, Q, bt, R int32
	var bu, S, bv, T, bw, dP, U, V, d, bx, by, bz, e, bA, W, bB int32
	var bC, bD, bE, bF, bG, bH, az, X, bI, Y, bJ, Z, bK, aa, bL, ab int32
	var bM, ac, bN, dQ, ad, bO, ae, bP, af, bQ, ag, bR, ah, bS, dR, bT int32
	var ai, bU, aj, bV, ak, bW, al, bX, am, bY, an, bZ, dS, b0, b1, aA int32
	var aB, f, ao, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aC, cc, cd int32
	var aD, aE, g, ap, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aF, co int32
	var cp, aG, aH, h, aq, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, aI int32
	var cA, cB, aJ, aK, i, ar, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var aL, cM, cN, aM, aN, j, as, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, aO, cY, cZ, aP, aQ, k, at, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, aR, da, db, aS, aT, l, au, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, aU, dm, dn, aV, aW, n, av, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, aX, dy, dz, aY, aZ, o, aw, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, a0, dK int32
	a1 = 0
	if l0 == a1 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 0 {
		goto a
	}
	if uint32((c-65)&255) < 26 {
		goto s
	}
	ax = c
t:
	if ax != 103 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((p-65)&255) < 26 {
		goto u
	}
	a2 = p
v:
	if base.B2i32(p == 0)|base.B2i32(a2 != 114) != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((q-65)&255) < 26 {
		goto w
	}
	a3 = q
x:
	if base.B2i32(q == 0)|base.B2i32(a3 != 101) != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((r-65)&255) < 26 {
		goto y
	}
	a4 = r
z:
	if base.B2i32(r == 0)|base.B2i32(a4 != 103) != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((s-65)&255) < 26 {
		goto A
	}
	a5 = s
B:
	if base.B2i32(s == 0)|base.B2i32(a5 != 111) != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((t-65)&255) < 26 {
		goto C
	}
	a6 = t
D:
	if base.B2i32(t == 0)|base.B2i32(a6 != 114) != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((u-65)&255) < 26 {
		goto E
	}
	a7 = u
F:
	if base.B2i32(u == 0)|base.B2i32(a7 != 105) != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uint32((v-65)&255) < 26 {
		goto G
	}
	a8 = v
H:
	if base.B2i32(v == 0)|base.B2i32(a8 != 97) != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32((w-65)&255) < 26 {
		goto I
	}
	a9 = w
J:
	if base.B2i32(w == 0)|base.B2i32(a9 != 110) != 0 {
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dL != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	if l0 == 0 {
		goto K
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b1 != 0 {
		goto L
	}
	b9 = b0
M:
	if b9&255 != 0 {
		goto N
	}
	ca = 0
O:
	cb = ca
P:
	aC = cb
j:
	if aC == 0 {
		goto Q
	}
	if l0 == 0 {
		goto R
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cd != 0 {
		goto S
	}
	cl = cc
T:
	if cl&255 != 0 {
		goto U
	}
	cm = 0
V:
	cn = cm
W:
	aF = cn
k:
	if aF == 0 {
		goto X
	}
	if l0 == 0 {
		goto Y
	}
	co = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cp != 0 {
		goto Z
	}
	cx = co
aa:
	if cx&255 != 0 {
		goto ab
	}
	cy = 0
ac:
	cz = cy
ad:
	aI = cz
l:
	if aI == 0 {
		goto ae
	}
	if l0 == 0 {
		goto af
	}
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cB != 0 {
		goto ag
	}
	cJ = cA
ah:
	if cJ&255 != 0 {
		goto ai
	}
	cK = 0
aj:
	cL = cK
ak:
	aL = cL
m:
	if aL == 0 {
		goto al
	}
	if l0 == 0 {
		goto am
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cN != 0 {
		goto an
	}
	cV = cM
ao:
	if cV&255 != 0 {
		goto ap
	}
	cW = 0
aq:
	cX = cW
ar:
	aO = cX
n:
	if aO == 0 {
		goto as
	}
	if l0 == 0 {
		goto at
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cZ != 0 {
		goto au
	}
	c7 = cY
av:
	if c7&255 != 0 {
		goto aw
	}
	c8 = 0
ax:
	c9 = c8
ay:
	aR = c9
o:
	if aR == 0 {
		goto az
	}
	if l0 == 0 {
		goto aA
	}
	da = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if db != 0 {
		goto aB
	}
	dj = da
aC:
	if dj&255 != 0 {
		goto aD
	}
	dk = 0
aE:
	dl = dk
aF:
	aU = dl
p:
	if aU == 0 {
		goto aG
	}
	if l0 == 0 {
		goto aH
	}
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dn != 0 {
		goto aI
	}
	dv = dm
aJ:
	if dv&255 != 0 {
		goto aK
	}
	dw = 0
aL:
	dx = dw
aM:
	aX = dx
q:
	if aX == 0 {
		goto aN
	}
	if l0 == 0 {
		goto aO
	}
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dz != 0 {
		goto aP
	}
	dH = dy
aQ:
	if dH&255 != 0 {
		goto aR
	}
	dI = 0
aS:
	dJ = dI
aT:
	a0 = dJ
r:
	if a0 != 0 {
		goto aU
	}
	dK = 17
aV:
	m.StepsLeft = b
	return dK
b:
	if ax != 106 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((x-65)&255) < 26 {
		goto aW
	}
	ba = x
aX:
	if base.B2i32(x == 0)|base.B2i32(ba != 97) != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((y-65)&255) < 26 {
		goto aY
	}
	bb = y
aZ:
	if base.B2i32(y == 0)|base.B2i32(bb != 112) != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((z-65)&255) < 26 {
		goto a0
	}
	bc = z
a1:
	if base.B2i32(z == 0)|base.B2i32(bc != 97) != 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((A-65)&255) < 26 {
		goto a2
	}
	bd = A
a3:
	if base.B2i32(A == 0)|base.B2i32(bd != 110) != 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((B-65)&255) < 26 {
		goto a4
	}
	be = B
a5:
	if base.B2i32(B == 0)|base.B2i32(be != 101) != 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((C-65)&255) < 26 {
		goto a6
	}
	bf = C
a7:
	if base.B2i32(C == 0)|base.B2i32(bf != 115) != 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uint32((D-65)&255) < 26 {
		goto a8
	}
	bg = D
a9:
	if base.B2i32(D == 0)|base.B2i32(bg != 101) != 0 {
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dM != 0 {
		goto c
	}
	m.StepsLeft = b
	return 1
s:
	ax = c | 32
	goto t
u:
	a2 = p | 32
	goto v
w:
	a3 = q | 32
	goto x
y:
	a4 = r | 32
	goto z
A:
	a5 = s | 32
	goto B
C:
	a6 = t | 32
	goto D
E:
	a7 = u | 32
	goto F
G:
	a8 = v | 32
	goto H
I:
	a9 = w | 32
	goto J
c:
	if uint32((c-65)&255) < 26 {
		goto ba
	}
	ay = c
bb:
	if ay != 98 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((E-65)&255) < 26 {
		goto bc
	}
	bh = E
bd:
	if base.B2i32(E == 0)|base.B2i32(bh != 117) != 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((F-65)&255) < 26 {
		goto be
	}
	bi = F
bf:
	if base.B2i32(F == 0)|base.B2i32(bi != 100) != 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((G-65)&255) < 26 {
		goto bg
	}
	bj = G
bh:
	if base.B2i32(G == 0)|base.B2i32(bj != 100) != 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((H-65)&255) < 26 {
		goto bi
	}
	bk = H
bj:
	if base.B2i32(H == 0)|base.B2i32(bk != 104) != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((I-65)&255) < 26 {
		goto bk
	}
	bl = I
bl:
	if base.B2i32(I == 0)|base.B2i32(bl != 105) != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((J-65)&255) < 26 {
		goto bm
	}
	bm = J
bn:
	if base.B2i32(J == 0)|base.B2i32(bm != 115) != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uint32((K-65)&255) < 26 {
		goto bo
	}
	bn = K
bp:
	if base.B2i32(K == 0)|base.B2i32(bn != 116) != 0 {
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dN != 0 {
		goto d
	}
	m.StepsLeft = b
	return 2
aW:
	ba = x | 32
	goto aX
aY:
	bb = y | 32
	goto aZ
a0:
	bc = z | 32
	goto a1
a2:
	bd = A | 32
	goto a3
a4:
	be = B | 32
	goto a5
a6:
	bf = C | 32
	goto a7
a8:
	bg = D | 32
	goto a9
d:
	if ay != 114 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((L-65)&255) < 26 {
		goto bq
	}
	bo = L
br:
	if base.B2i32(L == 0)|base.B2i32(bo != 111) != 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((N-65)&255) < 26 {
		goto bs
	}
	bp = N
bt:
	if base.B2i32(N == 0)|base.B2i32(bp != 99) != 0 {
		goto h
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dO != 0 {
		goto h
	}
	m.StepsLeft = b
	return 3
ba:
	ay = c | 32
	goto bb
bc:
	bh = E | 32
	goto bd
be:
	bi = F | 32
	goto bf
bg:
	bj = G | 32
	goto bh
bi:
	bk = H | 32
	goto bj
bk:
	bl = I | 32
	goto bl
bm:
	bm = J | 32
	goto bn
bo:
	bn = K | 32
	goto bp
h:
	if uint32((c-65)&255) < 26 {
		goto bu
	}
	bq = c
bv:
	if bq != 112 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((O-65)&255) < 26 {
		goto bw
	}
	br = O
bx:
	if base.B2i32(O == 0)|base.B2i32(br != 101) != 0 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((P-65)&255) < 26 {
		goto by
	}
	bs = P
bz:
	if base.B2i32(P == 0)|base.B2i32(bs != 114) != 0 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((Q-65)&255) < 26 {
		goto bA
	}
	bt = Q
bB:
	if base.B2i32(Q == 0)|base.B2i32(bt != 115) != 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((R-65)&255) < 26 {
		goto bC
	}
	bu = R
bD:
	if base.B2i32(R == 0)|base.B2i32(bu != 105) != 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((S-65)&255) < 26 {
		goto bE
	}
	bv = S
bF:
	if base.B2i32(S == 0)|base.B2i32(bv != 97) != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((T-65)&255) < 26 {
		goto bG
	}
	bw = T
bH:
	if base.B2i32(T == 0)|base.B2i32(bw != 110) != 0 {
		goto e
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dP != 0 {
		goto e
	}
	m.StepsLeft = b
	return 4
bq:
	bo = L | 32
	goto br
bs:
	bp = N | 32
	goto bt
e:
	U = c
	V = 105
	d = a1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((U-65)&255) < 26 {
		goto bJ
	}
	bx = U
bK:
	by = 255
	if uint32((V-65)&by) < 26 {
		goto bL
	}
	bz = V
bM:
	if bx&by != bz&255 {
		goto i
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	bA = l0 + d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(bA+1))))
	if W != 0 {
		goto bN
	}
	bH = e
bO:
	if bH != 0 {
		goto i
	}
	m.StepsLeft = b
	return 5
bu:
	bq = c | 32
	goto bv
bw:
	br = O | 32
	goto bx
by:
	bs = P | 32
	goto bz
bA:
	bt = Q | 32
	goto bB
bC:
	bu = R | 32
	goto bD
bE:
	bv = S | 32
	goto bF
bG:
	bw = T | 32
	goto bH
i:
	if uint32((c-65)&255) < 26 {
		goto bP
	}
	az = c
bQ:
	if az != 105 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((X-65)&255) < 26 {
		goto bR
	}
	bI = X
bS:
	if base.B2i32(X == 0)|base.B2i32(bI != 115) != 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((Y-65)&255) < 26 {
		goto bT
	}
	bJ = Y
bU:
	if base.B2i32(Y == 0)|base.B2i32(bJ != 108) != 0 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((Z-65)&255) < 26 {
		goto bV
	}
	bK = Z
bW:
	if base.B2i32(Z == 0)|base.B2i32(bK != 97) != 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((aa-65)&255) < 26 {
		goto bX
	}
	bL = aa
bY:
	if base.B2i32(aa == 0)|base.B2i32(bL != 109) != 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((ab-65)&255) < 26 {
		goto bZ
	}
	bM = ab
b0:
	if base.B2i32(ab == 0)|base.B2i32(bM != 105) != 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((ac-65)&255) < 26 {
		goto b1
	}
	bN = ac
b2:
	if base.B2i32(ac == 0)|base.B2i32(bN != 99) != 0 {
		goto f
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dQ != 0 {
		goto f
	}
	m.StepsLeft = b
	return 6
bJ:
	bx = U | 32
	goto bK
bL:
	bz = V | 32
	goto bM
bN:
	if uint32((e-65)&255) < 26 {
		goto b3
	}
	bB = e
b4:
	bC = 255
	if uint32((W-65)&bC) < 26 {
		goto b5
	}
	bD = W
b6:
	if base.B2i32(e == 0)|base.B2i32(bB&bC != bD) != 0 {
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))))
	bF = 2
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bA+bF))))
	if bG != 0 {
		U = bG
		V = bE
		d = d + bF
		goto bI
	}
	bH = bE
	goto bO
b3:
	bB = e | 32
	goto b4
b5:
	bD = W | 32
	goto b6
f:
	if az != 104 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((ad-65)&255) < 26 {
		goto b7
	}
	bO = ad
b8:
	if base.B2i32(ad == 0)|base.B2i32(bO != 101) != 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((ae-65)&255) < 26 {
		goto b9
	}
	bP = ae
ca:
	if base.B2i32(ae == 0)|base.B2i32(bP != 98) != 0 {
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((af-65)&255) < 26 {
		goto cb
	}
	bQ = af
cc:
	if base.B2i32(af == 0)|base.B2i32(bQ != 114) != 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((ag-65)&255) < 26 {
		goto cd
	}
	bR = ag
ce:
	if base.B2i32(ag == 0)|base.B2i32(bR != 101) != 0 {
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((ah-65)&255) < 26 {
		goto cf
	}
	bS = ah
cg:
	if base.B2i32(ah == 0)|base.B2i32(bS != 119) != 0 {
		goto g
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if dR != 0 {
		goto g
	}
	m.StepsLeft = b
	return 7
bP:
	az = c | 32
	goto bQ
bR:
	bI = X | 32
	goto bS
bT:
	bJ = Y | 32
	goto bU
bV:
	bK = Z | 32
	goto bW
bX:
	bL = aa | 32
	goto bY
bZ:
	bM = ab | 32
	goto b0
b1:
	bN = ac | 32
	goto b2
g:
	if uint32((c-65)&255) < 26 {
		goto ch
	}
	bT = c
ci:
	if bT != 99 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((ai-65)&255) < 26 {
		goto cj
	}
	bU = ai
ck:
	if base.B2i32(ai == 0)|base.B2i32(bU != 104) != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((aj-65)&255) < 26 {
		goto cl
	}
	bV = aj
cm:
	if base.B2i32(aj == 0)|base.B2i32(bV != 105) != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((ak-65)&255) < 26 {
		goto cn
	}
	bW = ak
co:
	if base.B2i32(ak == 0)|base.B2i32(bW != 110) != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((al-65)&255) < 26 {
		goto cp
	}
	bX = al
cq:
	if base.B2i32(al == 0)|base.B2i32(bX != 101) != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((am-65)&255) < 26 {
		goto cr
	}
	bY = am
cs:
	if base.B2i32(am == 0)|base.B2i32(bY != 115) != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((an-65)&255) < 26 {
		goto ct
	}
	bZ = an
cu:
	if base.B2i32(an == 0)|base.B2i32(bZ != 101) != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 8
b7:
	bO = ad | 32
	goto b8
b9:
	bP = ae | 32
	goto ca
cb:
	bQ = af | 32
	goto cc
cd:
	bR = ag | 32
	goto ce
cf:
	bS = ah | 32
	goto cg
ch:
	bT = c | 32
	goto ci
cj:
	bU = ai | 32
	goto ck
cl:
	bV = aj | 32
	goto cm
cn:
	bW = ak | 32
	goto co
cp:
	bX = al | 32
	goto cq
cr:
	bY = am | 32
	goto cs
ct:
	bZ = an | 32
	goto cu
K:
	aC = -1
	goto j
L:
	aA = l0 + 1
	aB = 8477237
	f = b0
	ao = b1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f&255 == 0 {
		goto cw
	}
	if uint32((ao-65)&255) < 26 {
		goto cx
	}
	b2 = ao
cy:
	b3 = 255
	if uint32((f-65)&b3) < 26 {
		goto cz
	}
	b4 = f
cA:
	b5 = b2&b3 - b4&255
	if b5 != 0 {
		cb = b5
		goto P
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	b8 = 1
	if b7 != 0 {
		aA = aA + b8
		aB = aB + b8
		f = b6
		ao = b7
		goto cv
	}
	b9 = b6
	goto M
cw:
	aC = 1
	goto j
cx:
	b2 = ao | 32
	goto cy
cz:
	b4 = f | 32
	goto cA
N:
	ca = -1
	goto O
Q:
	m.StepsLeft = b
	return 9
R:
	aF = -1
	goto k
S:
	aD = l0 + 1
	aE = 8533722
	g = cc
	ap = cd
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g&255 == 0 {
		goto cC
	}
	if uint32((ap-65)&255) < 26 {
		goto cD
	}
	ce = ap
cE:
	cf = 255
	if uint32((g-65)&cf) < 26 {
		goto cF
	}
	cg = g
cG:
	ch = ce&cf - cg&255
	if ch != 0 {
		cn = ch
		goto W
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	ck = 1
	if cj != 0 {
		aD = aD + ck
		aE = aE + ck
		g = ci
		ap = cj
		goto cB
	}
	cl = ci
	goto T
cC:
	aF = 1
	goto k
cD:
	ce = ap | 32
	goto cE
cF:
	cg = g | 32
	goto cG
U:
	cm = -1
	goto V
X:
	m.StepsLeft = b
	return 10
Y:
	aI = -1
	goto l
Z:
	aG = l0 + 1
	aH = 8534274
	h = co
	aq = cp
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h&255 == 0 {
		goto cI
	}
	if uint32((aq-65)&255) < 26 {
		goto cJ
	}
	cq = aq
cK:
	cr = 255
	if uint32((h-65)&cr) < 26 {
		goto cL
	}
	cs = h
cM:
	ct = cq&cr - cs&255
	if ct != 0 {
		cz = ct
		goto ad
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cw = 1
	if cv != 0 {
		aG = aG + cw
		aH = aH + cw
		h = cu
		aq = cv
		goto cH
	}
	cx = cu
	goto aa
cI:
	aI = 1
	goto l
cJ:
	cq = aq | 32
	goto cK
cL:
	cs = h | 32
	goto cM
ab:
	cy = -1
	goto ac
ae:
	m.StepsLeft = b
	return 11
af:
	aL = -1
	goto m
ag:
	aJ = l0 + 1
	aK = 8478245
	i = cA
	ar = cB
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i&255 == 0 {
		goto cO
	}
	if uint32((ar-65)&255) < 26 {
		goto cP
	}
	cC = ar
cQ:
	cD = 255
	if uint32((i-65)&cD) < 26 {
		goto cR
	}
	cE = i
cS:
	cF = cC&cD - cE&255
	if cF != 0 {
		cL = cF
		goto ak
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cI = 1
	if cH != 0 {
		aJ = aJ + cI
		aK = aK + cI
		i = cG
		ar = cH
		goto cN
	}
	cJ = cG
	goto ah
cO:
	aL = 1
	goto m
cP:
	cC = ar | 32
	goto cQ
cR:
	cE = i | 32
	goto cS
ai:
	cK = -1
	goto aj
al:
	m.StepsLeft = b
	return 12
am:
	aO = -1
	goto n
an:
	aM = l0 + 1
	aN = 8578501
	j = cM
	as = cN
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j&255 == 0 {
		goto cU
	}
	if uint32((as-65)&255) < 26 {
		goto cV
	}
	cO = as
cW:
	cP = 255
	if uint32((j-65)&cP) < 26 {
		goto cX
	}
	cQ = j
cY:
	cR = cO&cP - cQ&255
	if cR != 0 {
		cX = cR
		goto ar
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cU = 1
	if cT != 0 {
		aM = aM + cU
		aN = aN + cU
		j = cS
		as = cT
		goto cT
	}
	cV = cS
	goto ao
cU:
	aO = 1
	goto n
cV:
	cO = as | 32
	goto cW
cX:
	cQ = j | 32
	goto cY
ap:
	cW = -1
	goto aq
as:
	m.StepsLeft = b
	return 13
at:
	aR = -1
	goto o
au:
	aP = l0 + 1
	aQ = 8487805
	k = cY
	at = cZ
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k&255 == 0 {
		goto c0
	}
	if uint32((at-65)&255) < 26 {
		goto c1
	}
	c0 = at
c2:
	c1 = 255
	if uint32((k-65)&c1) < 26 {
		goto c3
	}
	c2 = k
c4:
	c3 = c0&c1 - c2&255
	if c3 != 0 {
		c9 = c3
		goto ay
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	c6 = 1
	if c5 != 0 {
		aP = aP + c6
		aQ = aQ + c6
		k = c4
		at = c5
		goto cZ
	}
	c7 = c4
	goto av
c0:
	aR = 1
	goto o
c1:
	c0 = at | 32
	goto c2
c3:
	c2 = k | 32
	goto c4
aw:
	c8 = -1
	goto ax
az:
	m.StepsLeft = b
	return 14
aA:
	aU = -1
	goto p
aB:
	aS = l0 + 1
	aT = 8536930
	l = da
	au = db
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l&255 == 0 {
		goto c6
	}
	if uint32((au-65)&255) < 26 {
		goto c7
	}
	dc = au
c8:
	dd = 255
	if uint32((l-65)&dd) < 26 {
		goto c9
	}
	de = l
da:
	df = dc&dd - de&255
	if df != 0 {
		dl = df
		goto aF
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	di = 1
	if dh != 0 {
		aS = aS + di
		aT = aT + di
		l = dg
		au = dh
		goto c5
	}
	dj = dg
	goto aC
c6:
	aU = 1
	goto p
c7:
	dc = au | 32
	goto c8
c9:
	de = l | 32
	goto da
aD:
	dk = -1
	goto aE
aG:
	m.StepsLeft = b
	return 15
aH:
	aX = -1
	goto q
aI:
	aV = l0 + 1
	aW = 8537250
	n = dm
	av = dn
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n&255 == 0 {
		goto dc
	}
	if uint32((av-65)&255) < 26 {
		goto dd
	}
	do = av
de:
	dp = 255
	if uint32((n-65)&dp) < 26 {
		goto df
	}
	dq = n
dg:
	dr = do&dp - dq&255
	if dr != 0 {
		dx = dr
		goto aM
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	du = 1
	if dt != 0 {
		aV = aV + du
		aW = aW + du
		n = ds
		av = dt
		goto db
	}
	dv = ds
	goto aJ
dc:
	aX = 1
	goto q
dd:
	do = av | 32
	goto de
df:
	dq = n | 32
	goto dg
aK:
	dw = -1
	goto aL
aN:
	m.StepsLeft = b
	return 16
aO:
	a0 = -1
	goto r
aP:
	aY = l0 + 1
	aZ = 8536913
	o = dy
	aw = dz
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o&255 == 0 {
		goto di
	}
	if uint32((aw-65)&255) < 26 {
		goto dj
	}
	dA = aw
dk:
	dB = 255
	if uint32((o-65)&dB) < 26 {
		goto dl
	}
	dC = o
dm:
	dD = dA&dB - dC&255
	if dD != 0 {
		dJ = dD
		goto aT
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	dG = 1
	if dF != 0 {
		aY = aY + dG
		aZ = aZ + dG
		o = dE
		aw = dF
		goto dh
	}
	dH = dE
	goto aQ
di:
	a0 = 1
	goto r
dj:
	dA = aw | 32
	goto dk
dl:
	dC = o | 32
	goto dm
aR:
	dI = -1
	goto aS
aU:
	dK = -1
	goto aV
}
func Fn9203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bU, c, bV, bW, bX, bY, bZ, Z, aa, b0, b1, b2, ab, ac, ad int32
	var ae, af, ag, b3, b4, b5, b6, b7, ah, ai, b8, aj, b9, ca, ak, al int32
	var am, an, ao, ap, H, aq, ar, cb, cc, as, at, cd, ce, au, I, av int32
	var cf, j, r, aw, cg, ch, ci, ax, ay, az, aA, aB, aC, cj, ck, cl int32
	var cm, cn, aD, aE, co, aF, cp, cq, aG, cr, aH, aI, aJ, aK, aL, aM int32
	var aN, cs, ct, aO, cu, cv, cw, aP, aQ, aR, cx, s, t, aS, cy, cz int32
	var cA, aT, aU, aV, cB, aW, cC, cD, cE, cF, cG, cH, cI, aX, cJ, cK int32
	var A, cL, aY, aZ, a0, a1, cM, a2, cN, cO, B, cP, cQ, cR, a3, cS int32
	var cT, u, v, a4, cU, cV, cW, a5, a6, a7, cX, a8, cY, cZ, c0, c1 int32
	var c2, c3, c4, a9, c5, c6, ba, c7, bb, bc, bd, be, c8, bf, c9, da int32
	var bg, db, dc, dd, bh, de, df, w, J, bi, dg, dh, K, di, dj, L int32
	var dk, dl, N, dm, dn, O, do, dp, bj, C, bk, f, k, l, g, dq int32
	var bl, dr, ds, dt, du, dv, bm, dw, dx, P, bn, n, dy, dz, Q, R int32
	var S, dA, T, o, bo, bp, dB, U, bq, h, D, V, i, dC, p, W int32
	var br, bs, dD, bt, x, E, dE, bu, bv, bw, bx, F, G, y, z, by int32
	var bz, dF, bA, X, dG, dH, dI, bB, bC, q, dJ, dK, dL, bD, dM, dN int32
	var bE, bF, dO, bG, dP, dQ, dR, dS, bH, dT, bI, dU, bJ, Y, dV, bK int32
	var dW, dX, dY, bL, dZ, d0, d1, bM, d2, d3, bN, d4, d5, bO, d6, d7 int32
	var d8, bP, d9, bQ, ea, eb, ec, ed, bR, ee, bS, ef, bT, e int32
	_, _, _, _ = dL, dY, d2, d9
	d = 0
	bU = m.G0
	c = bU - 80
	m.G0 = c
	bV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if d < bV {
		e = l3
		goto b
	}
	bW = 255
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Z {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if aa&1 == 0 {
		goto o
	}
	af = Z
	ag = aa
p:
	if ag&2 == 0 {
		goto q
	}
	ai = af
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aj&1 == 0 {
		goto s
	}
	aq = ai
	ar = aj
t:
	if ar&2 == 0 {
		goto u
	}
	av = aq
v:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = av
	r = cf
d:
	if r != b8 {
		goto w
	}
	if 0 < j {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if aw&1 == 0 {
		goto x
	}
	aB = j
	aC = aw
y:
	if aC&2 == 0 {
		goto z
	}
	aE = aB
A:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aF&1 == 0 {
		goto B
	}
	aM = aE
	aN = aF
C:
	if aN&2 == 0 {
		goto D
	}
	aR = aM
E:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = base.B2i32(aR <= 0)
	t = cx
e:
	if t != co {
		goto F
	}
	if s == 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if aS&1 == 0 {
		goto G
	}
	aW = aS
H:
	if aW&2 == 0 {
		goto I
	}
J:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aX&1 == 0 {
		goto K
	}
	a2 = aX
L:
	if a2&2 == 0 {
		goto M
	}
N:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = 1
	v = cT
f:
	if v != cI {
		goto O
	}
	if u == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if a4&1 == 0 {
		goto P
	}
	a8 = a4
Q:
	if a8&2 == 0 {
		goto R
	}
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if a9&1 == 0 {
		goto T
	}
	bf = a9
U:
	if bf&2 == 0 {
		goto V
	}
W:
	df = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	w = df
g:
	if w == c4 {
		goto a
	}
	bk = 5
X:
	f = bk
	k = 1
	l = d
	g = d
c:
	dq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < dq {
		e = l3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+100))
	m.StepsLeft = b - 1
	m.T0[dt].(func(*base.Module, int32, int32, int32))(m, bl, dr, c+76)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto Y
	}
	bm = 9
	dw = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < dw {
		P = bm
		goto k
	}
	if k&int32(base.Ui32(int32(32423))>>(uint(f)%32)) == 0 {
		goto Z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[65])))
	P = dx
k:
	bn = l0 + P*132
	n = bn + 192
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+196)))
	if uint32(dy) <= 31 {
		goto aa
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(base.B2i32(Y != 0))
	dV = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dW = *(*int32)(unsafe.Add(a, uint32(bK)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+120))
	m.StepsLeft = b - 1
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, bK, c+12)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+128))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32, int32))(m, bL, n)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if Y != 0 {
		goto ab
	}
	bM = l1
ac:
	m.StepsLeft = b - 1
	d2 = Fn10473(m, d1, bM, l3, l5, l6)
	a = m.M
	b = m.StepsLeft
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+68)))
	if 32 <= uint32(d3) {
		goto ad
	}
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	m.StepsLeft = b - 1
	m.T0[eb].(func(*base.Module, int32, int32))(m, bQ, c+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ec&4 == 0 {
		e = l3
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = ed - 4
	ee = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = ee - 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		e = l3
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = ef - 4
	if bT == 25542640 {
		e = l3
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	e = l3
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	e = l3
	goto b
a:
	J = 9
	bi = 1
	m.StepsLeft = b - 1
	dg = Fn8968(m, l1, J, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dh = Fn8968(m, l2, J, l6)
	a = m.M
	b = m.StepsLeft
	if dg != dh {
		C = J
		goto h
	}
	K = 10
	m.StepsLeft = b - 1
	di = Fn8968(m, l1, K, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn8968(m, l2, K, l6)
	a = m.M
	b = m.StepsLeft
	if di != dj {
		C = K
		goto h
	}
	L = 12
	m.StepsLeft = b - 1
	dk = Fn8968(m, l1, L, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dl = Fn8968(m, l2, L, l6)
	a = m.M
	b = m.StepsLeft
	if dk != dl {
		C = L
		goto h
	}
	N = 13
	m.StepsLeft = b - 1
	dm = Fn8968(m, l1, N, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dn = Fn8968(m, l2, N, l6)
	a = m.M
	b = m.StepsLeft
	if dm != dn {
		f = N
		k = 1
		l = d
		g = bi
		goto c
	}
	O = 14
	m.StepsLeft = b - 1
	do = Fn8968(m, l1, O, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dp = Fn8968(m, l2, O, l6)
	a = m.M
	b = m.StepsLeft
	if do == dp {
		goto af
	}
	C = O
h:
	f = C
	k = 1
	l = d
	g = bi
	goto c
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+124))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < b2 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if ab&20 == 4 {
		goto ag
	}
	ac = -12
ah:
	ad = ac&ab | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ae {
		goto a
	}
	af = ae
	ag = ad
	goto p
ag:
	ac = -10
	goto ah
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+128))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < b5 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	b7 = b6 | 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(b7)
	ah = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ah {
		goto a
	}
	ai = ah
	goto r
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+124))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ak < al {
		j = al
		r = ak
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if am&20 == 4 {
		goto ai
	}
	an = -12
aj:
	ao = an&am | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(ao)
	ap = 0
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ap < H {
		j = H
		r = ap
		goto d
	}
	aq = H
	ar = ao
	goto t
ai:
	an = -10
	goto aj
u:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	if as < at {
		j = at
		r = as
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	ce = cd | 6
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(ce)
	au = 0
	I = *(*int32)(unsafe.Add(a, uint32(l6)))
	if au < I {
		j = I
		r = au
		goto d
	}
	av = I
	goto v
w:
	f = 0
	k = 1
	l = d
	g = d
	goto c
x:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+124))
	m.StepsLeft = b - 1
	m.T0[ch].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ci {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if ax&20 == 4 {
		goto ak
	}
	ay = -12
al:
	az = ay&ax | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aA {
		goto a
	}
	aB = aA
	aC = az
	goto y
ak:
	ay = -10
	goto al
z:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	m.StepsLeft = b - 1
	m.T0[ck].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cl {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	cn = cm | 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(cn)
	aD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aD {
		goto a
	}
	aE = aD
	goto A
B:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+124))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	aG = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aG < cr {
		s = d
		t = aG
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aH&20 == 4 {
		goto am
	}
	aI = -12
an:
	aJ = aI&aH | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(aJ)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aK < aL {
		s = d
		t = aK
		goto e
	}
	aM = aL
	aN = aJ
	goto C
am:
	aI = -10
	goto an
D:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	aO = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aO < cu {
		s = d
		t = aO
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	cw = cv | 6
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(cw)
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aP < aQ {
		s = d
		t = aP
		goto e
	}
	aR = aQ
	goto E
F:
	f = 1
	k = 1
	l = d
	g = d
	goto c
G:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+124))
	m.StepsLeft = b - 1
	m.T0[cz].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cA {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if aT&20 == 4 {
		goto ao
	}
	aU = -12
ap:
	aV = aU&aT | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(aV)
	cB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cB {
		goto a
	}
	aW = aV
	goto H
ao:
	aU = -10
	goto ap
I:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	m.StepsLeft = b - 1
	m.T0[cD].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cE {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	cG = cF | 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cH {
		goto a
	}
	goto J
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+124))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	A = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if A < cL {
		u = A
		v = A
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aY&20 == 4 {
		goto aq
	}
	aZ = -12
ar:
	a0 = aZ&aY | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(a0)
	a1 = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l6)))
	if a1 < cM {
		u = A
		v = a1
		goto f
	}
	a2 = a0
	goto L
aq:
	aZ = -10
	goto ar
M:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	B = 0
	cP = *(*int32)(unsafe.Add(a, uint32(l6)))
	if B < cP {
		u = B
		v = B
		goto f
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	cR = cQ | 6
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(cR)
	a3 = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if a3 < cS {
		u = B
		v = a3
		goto f
	}
	goto N
O:
	bk = 2
	goto X
P:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+124))
	m.StepsLeft = b - 1
	m.T0[cV].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cW {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if a5&20 == 4 {
		goto as
	}
	a6 = -12
at:
	a7 = a6&a5 | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(a7)
	cX = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cX {
		goto a
	}
	a8 = a7
	goto Q
as:
	a6 = -10
	goto at
R:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32, int32))(m, l1, l6)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < c0 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	c2 = c1 | 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < c3 {
		goto a
	}
	goto S
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+124))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	ba = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ba < c7 {
		w = ba
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if bb&20 == 4 {
		goto au
	}
	bc = -12
av:
	bd = bc&bb | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(bd)
	be = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if be < c8 {
		w = be
		goto g
	}
	bf = bd
	goto U
au:
	bc = -10
	goto av
V:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+128))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32, int32))(m, l2, l6)
	a = m.M
	b = m.StepsLeft
	bg = 0
	db = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bg < db {
		w = bg
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	dd = dc | 6
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(dd)
	bh = 0
	de = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bh < de {
		w = bh
		goto g
	}
	goto W
af:
	bj = 0
	f = 24
	k = bj
	l = 1
	g = bj
	goto c
Y:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dv = Fn10473(m, du, l1, l3, l5, l6)
	a = m.M
	b = m.StepsLeft
	e = dv
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	P = bm
	goto k
aa:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(n)+68)))
	if uint32(dz) <= 31 {
		goto aw
	}
	dI = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dI)
	bB = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = c + 12
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+120))
	m.StepsLeft = b - 1
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, bC, q)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+128))
	m.StepsLeft = b - 1
	m.T0[dN].(func(*base.Module, int32, int32))(m, bD, n - -64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bE = Fn9204(m, l0, l1, l2, g, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	bF = 0
	m.StepsLeft = b - 1
	dO = Fn8750(m, bE, bE, bF)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dP = *(*int32)(unsafe.Add(a, uint32(bG)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+128))
	m.StepsLeft = b - 1
	m.T0[dQ].(func(*base.Module, int32, int32))(m, bG, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dR&4 == bF {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bH = dS - 4
	dT = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = dT - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bJ = dU - 4
	if bJ == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
i:
	e = dO
	goto b
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	R = Q + 92
	S = 0
	dA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if T < S {
		goto ax
	}
	o = T >> 5
ay:
	if o <= 0 {
		goto l
	}
	bo = 2
	bp = *(*int32)(unsafe.Add(a, uint32(f<<(uint(bo)%32))+uint32(_consts[66])))
	dB = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if T&bo != 0 {
		goto az
	}
	U = dB
aA:
	bq = 0
	h = bq
	D = bq
	V = S
	i = S
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(o) {
		goto aC
	}
	p = 65535
aD:
	W = i & 65535
	br = 0
	if base.B2i32(W == p)|base.B2i32(V <= br) == br {
		goto aE
	}
	x = V
aF:
	if p == 39 {
		goto aG
	}
	if D != 0 {
		F = h
		G = 1
		y = x
		z = i
		goto j
	}
	if 127 < uint32(p) {
		goto aH
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))))
	if bu != 0 {
		goto aI
	}
	bv = i
aJ:
	bw = bv
	bx = base.B2i32(bu != 0)
aK:
	F = h
	G = 0
	y = bx + x
	z = bw
j:
	by = F + 1
	if by < o {
		h = by
		D = G
		V = y
		i = z
		goto aB
	}
	if y <= 0 {
		goto l
	}
	bz = z & 65535
	if uint32(bz) <= 127 {
		goto aL
	}
	bA = -1
aM:
	if bp <= bA {
		X = 0
		goto m
	}
l:
	X = 1
m:
	if X != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	dH = Fn9204(m, l0, l1, l2, g, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	e = dH
	goto b
ax:
	o = dA
	goto ay
az:
	U = Q + 98
	goto aA
aC:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(U+h<<1))))
	p = dC
	goto aD
aE:
	bs = 0
	if uint32(W) <= 127 {
		goto aO
	}
	bt = -1
aP:
	if bp <= bt {
		X = bs
		goto m
	}
	x = bs
	goto aF
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[68])))
	bt = dD
	goto aP
aG:
	E = h + 1
	if base.B2i32(o <= E)|base.B2i32(uint32(o) <= uint32(E)) != 0 {
		goto aQ
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(U+E<<1))))
	if dE == 39 {
		F = E
		G = D
		y = x
		z = i
		goto j
	}
aQ:
	F = h
	G = base.B2i32(D == 0)
	y = x
	z = i
	goto j
aH:
	bw = i
	bx = 0
	goto aK
aI:
	bv = p
	goto aJ
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[68])))
	bA = dF
	goto aM
aN:
	m.StepsLeft = b - 1
	dG = Fn10473(m, Q, l1, l3, l5, l6)
	a = m.M
	b = m.StepsLeft
	e = dG
	goto b
ab:
	bM = l2
	goto ac
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+128))
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32, int32))(m, bN, n - -64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+100))
	m.StepsLeft = b - 1
	m.T0[d7].(func(*base.Module, int32, int32, int32))(m, bO, 256, c+76)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if Y != 0 {
		goto aR
	}
	bP = l2
aS:
	m.StepsLeft = b - 1
	d9 = Fn10473(m, d8, bP, l3, l5, l6)
	a = m.M
	b = m.StepsLeft
	goto ae
aR:
	bP = l1
	goto aS
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cj, c, ck, p, u, cl, cm, cn, T, co, U, aw, ax, cp, ay int32
	var K, az, aA, V, aB, aC, aD, aE, cq, aF, j, cr, cs, aG, ct, aH int32
	var cu, aI, W, X, aJ, cv, aK, cw, aL, cx, aM, cy, cz, cA, cB, cC int32
	var aN, aO, cD, aP, Y, aQ, aR, cE, aS, k, cF, D, d, cG, E, f int32
	var aT, Z, q, aU, L, aV, aW, aa, N, cH, ab, v, cI, ac, cJ, aX int32
	var aY, cK, F, aZ, w, a0, O, cL, ad, e, cM, G, cN, a1, r, cO int32
	var ae, a2, a3, cP, a4, cQ, a5, a6, cR, a7, cS, af, x, cT, a8, a9 int32
	var ba, cU, bb, bc, cV, bd, be, cW, H, bf, ag, cX, P, y, cY, bg int32
	var bh, bi, cZ, c0, bj, c1, bk, c2, bl, c3, bm, c4, c5, ah, ai, c6 int32
	var bn, z, bo, aj, c7, ak, c8, al, bp, c9, bq, da, br, am, bs, bt int32
	var db, bu, an, dc, bv, s, bw, A, bx, dd, I, by, bz, de, ao, l int32
	var df, bA, bB, bC, bD, bE, bF, dg, bG, bH, dh, bI, bJ, di, bK, bL int32
	var Q, bM, ap, g, bN, bO, bP, bQ, bR, bS, B, bT, bU, aq, dj, bV int32
	var dk, ar, bW, bX, dl, bY, t, bZ, b0, b1, J, b2, as, n, R, o int32
	var b3, b4, b5, h, i, b6, b7, at, dm, b8, dn, au, C, do, b9, ca int32
	var cb, dp, cc, cd, ce, dq, dr, ds, cf, dt, cg, du, ch, dv, av, ci int32
	var dw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cq, cK, cR, cU, cV, cW, cZ, db, dg, di, dj, dk, dm, dp, dq
	S = 0
	cj = m.G0
	c = cj - 144
	m.G0 = c
	ck = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	p = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+3204)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	u = S
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	m.StepsLeft = b - 1
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, l2, u, c+12)
	a = m.M
	b = m.StepsLeft
	if cn == 1 {
		goto s
	}
t:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+3204))
	if aN < cD {
		goto u
	}
v:
	m.G0 = c + 144
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	T = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aw)
	ax = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if T&aw != 0 {
		goto w
	}
	ay = cp
x:
	if T < 0 {
		goto y
	}
	K = T >> 5
z:
	if u < K {
		goto A
	}
	az = K
B:
	aA = 0
	if aA <= u {
		goto C
	}
	V = aA
D:
	aB = K - V
	if U < aB {
		goto E
	}
	aC = aB
F:
	aD = 0
	if aD <= U {
		goto G
	}
	aE = aD
H:
	m.StepsLeft = b - 1
	cq = Fn8759(m, c+80, ax, ax, ay, V, aE)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(p)+3204))
	*(*int32)(unsafe.Add(a, uint32(p)+3204)) = aF + 1
	j = p + 4 + aF<<6
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cr&4 == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aG = cs - 4
	ct = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ct - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = cu - 4
	if aI == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(W)
	X = base.I32_extend16_s(W)
	if W&2 != 0 {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cz
	if 0 <= X {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA
c:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+3204))
	if cC < 50 {
		u = cB + u
		goto r
	}
	goto t
w:
	ay = l2 + 6
	goto x
y:
	K = co
	goto z
A:
	az = u
	goto B
C:
	V = az
	goto D
E:
	aC = U
	goto F
G:
	aE = aC
	goto H
I:
	if j == c+80 {
		goto j
	}
	aJ = X >> 5 << 1
	if aJ == 0 {
		goto j
	}
	base.MemoryCopy(m, j+6, c+86, aJ)
j:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	if X&4 == 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aK = cv - 4
	cw = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cw - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aM = cx - 4
	if aM == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto c
u:
	aP = c + 86
	Y = 0
	aQ = aO
	aR = Y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	aS = 0
	m.StepsLeft = b - 1
	k = Fn8750(m, c+80, aQ+aR<<6+4, aS)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	D = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if D < aS {
		goto K
	}
	d = D >> 5
L:
	if d == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if D&2 != 0 {
		goto M
	}
	E = cG
N:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if f == 39 {
		goto O
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if ah < 0 {
		goto P
	}
	ai = ah >> 5
Q:
	if 0 < ai {
		goto R
	}
S:
	am = 1
k:
	if am != 0 {
		goto T
	}
	if 2 <= d {
		goto U
	}
V:
	s = 0
	bw = 71
	A = 25869354
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(A-10))))
	if bw&65535 != f {
		goto X
	}
	if bx&65535 == f {
		goto Y
	}
Z:
	I = *(*int32)(unsafe.Add(a, uint32(A-22)))
	by = 0
	bz = s & 2147483646
	if base.B2i32(l4&1 == by)|base.B2i32(bz != 64) == by {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(bL+I<<2+8)))
	if Q == 0 {
		goto d
	}
	bM = bL + I
	ap = int32(*(*int8)(unsafe.Add(a, uint32(bM+88))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(bM+72))))
	bN = s - 56
	if l5&2048|base.B2i32(6 < uint32(bN)) == 0 {
		goto ab
	}
	if base.B2i32(l5&4096 == Y)&base.B2i32(s == 63)|base.B2i32(l5&8192 == Y)&base.B2i32(bz == 64) == 0 {
		goto ac
	}
	if g == 69 {
		goto ad
	}
	bT = g
ae:
	if d < 3 {
		goto af
	}
	bU = g
ag:
	h = d
	i = bU
a:
	if D&1 != 0 {
		goto ah
	}
	b6 = D & 30
ai:
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(b6)
	if h <= 0 {
		goto d
	}
	b7 = h + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(i)
	at = 1
	m.StepsLeft = b - 1
	dm = Fn8749(m, k, c+12, 0, at)
	a = m.M
	b = m.StepsLeft
	b8 = b7 - at
	if uint32(at) < uint32(b8) {
		b7 = b8
		goto aj
	}
d:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	au = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if au < 0 {
		goto ak
	}
	C = au >> 5
al:
	if C == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if au&2 != 0 {
		goto am
	}
	b9 = do
an:
	ca = 0
	if ca < C {
		goto ao
	}
	cb = ca
ap:
	m.StepsLeft = b - 1
	dp = Fn8749(m, l0, b9, C>>31&C, cb)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if dr&4 == 0 {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cf = ds - 4
	dt = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = dt - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ch = du - 4
	if ch == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
f:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+76))
	av = dv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dw = *(*int32)(unsafe.Add(a, uint32(ci)+3204))
	if av < dw {
		aQ = ci
		aR = av
		goto J
	}
	goto v
K:
	d = cF
	goto L
M:
	E = aP
	goto N
O:
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	q = c + 12
	aU = c + 76
	L = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aV&1 != 0 {
		goto aq
	}
	aW = aV & 30
ar:
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aW)
	aa = Z + 4
	N = aa + L<<6
	cH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	if ab < 0 {
		goto as
	}
	v = ab >> 5
at:
	if v == 0 {
		F = L
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ab&2 != 0 {
		goto au
	}
	ac = cI
av:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if cJ != 39 {
		F = L
		goto l
	}
	aX = 0
	if aX < v {
		goto aw
	}
	aY = aX
ax:
	m.StepsLeft = b - 1
	cK = Fn8749(m, q, ac, v>>31&v, aY)
	a = m.M
	b = m.StepsLeft
	F = L + 1
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+3204))
	if aZ <= F {
		ag = F
		goto m
	}
	w = F
	a0 = aZ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aa + w<<6
	cL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if ad < 0 {
		goto az
	}
	e = ad >> 5
aA:
	if e != 0 {
		goto aB
	}
aC:
	H = w + 1
n:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)+3204))
	if H < bf {
		w = H
		a0 = bf
		goto ay
	}
	ag = H
m:
	*(*int32)(unsafe.Add(a, uint32(aU))) = ag
	cX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if P < 0 {
		goto aD
	}
	y = P >> 5
aE:
	if y != 0 {
		goto aF
	}
	bj = P
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if bj&4 == 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = c1 - 4
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = c3 - 4
	if bm == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	aW = aT
	goto ar
as:
	v = cH
	goto at
au:
	ac = N + 6
	goto av
aw:
	aY = v
	goto ax
g:
	bd = 0
	if bd < e {
		goto aH
	}
	be = bd
aI:
	m.StepsLeft = b - 1
	cW = Fn8749(m, q, G, e>>31&e, be)
	a = m.M
	b = m.StepsLeft
	ag = w
	goto m
az:
	e = cL
	goto aA
aB:
	cM = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if ad&2 != 0 {
		goto aJ
	}
	G = cM
aK:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if cN == 39 {
		goto aL
	}
	bb = 0
	if bb < e {
		goto aM
	}
	bc = bb
aN:
	m.StepsLeft = b - 1
	cV = Fn8749(m, q, G, e>>31&e, bc)
	a = m.M
	b = m.StepsLeft
	goto aC
aJ:
	G = O + 6
	goto aK
aL:
	a1 = w + 1
	if a0 <= a1 {
		goto g
	}
	r = aa + a1<<6
	cO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if ae < 0 {
		goto aO
	}
	a2 = ae >> 5
aP:
	if a2 == 0 {
		goto g
	}
	a3 = r + 6
	cP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ae&2 != 0 {
		goto aQ
	}
	a4 = cP
aR:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if cQ != 39 {
		goto g
	}
	a5 = 0
	if a5 < e {
		goto aS
	}
	a6 = a5
aT:
	m.StepsLeft = b - 1
	cR = Fn8749(m, q, G, e>>31&e, a6)
	a = m.M
	b = m.StepsLeft
	a7 = w + 2
	cS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if af < 0 {
		goto aU
	}
	x = af >> 5
aV:
	if x == 0 {
		H = a7
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if af&2 != 0 {
		goto aW
	}
	a8 = cT
aX:
	a9 = 0
	if a9 < x {
		goto aY
	}
	ba = a9
aZ:
	m.StepsLeft = b - 1
	cU = Fn8749(m, q, a8, x>>31&x, ba)
	a = m.M
	b = m.StepsLeft
	H = a7
	goto n
aO:
	a2 = cO
	goto aP
aQ:
	a4 = a3
	goto aR
aS:
	a6 = e
	goto aT
aU:
	x = cS
	goto aV
aW:
	a8 = a3
	goto aX
aY:
	ba = x
	goto aZ
aM:
	bc = e
	goto aN
aH:
	be = e
	goto aI
aD:
	y = cX
	goto aE
aF:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P&2 != 0 {
		goto a0
	}
	bg = cY
a1:
	bh = 0
	if bh < y {
		goto a2
	}
	bi = bh
a3:
	m.StepsLeft = b - 1
	cZ = Fn8749(m, l0, bg, y>>31&y, bi)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bj = c0
	goto aG
a0:
	bg = c + 18
	goto a1
a2:
	bi = y
	goto a3
P:
	ai = c5
	goto Q
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ah&2 != 0 {
		goto a4
	}
	bn = c6
a5:
	z = c4 + 20
	bo = ai
	aj = bn
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	switch c7 - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto a7
	default:
	}
	ak = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(z-8)))
	al = int32(*(*int16)(unsafe.Add(a, uint32(z-12))))
	if al < ak {
		goto a8
	}
	bp = al >> 5
a9:
	if bp == 0 {
		am = ak
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if al&2 != 0 {
		goto ba
	}
	bq = c9
bb:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if da != 46 {
		am = ak
		goto k
	}
a7:
	br = bo - 1
	if br != 0 {
		z = z - -64
		bo = br
		aj = aj + 2
		goto a6
	}
	goto S
a4:
	bn = k + 6
	goto a5
a8:
	bp = c8
	goto a9
ba:
	bq = z - 10
	goto bb
T:
	bs = 0
	if bs < d {
		goto bc
	}
	bt = bs
bd:
	m.StepsLeft = b - 1
	db = Fn8749(m, l0, E, d>>31&d, bt)
	a = m.M
	b = m.StepsLeft
	goto b
bc:
	bt = d
	goto bd
o:
	cd = 0
	if cd < d {
		goto be
	}
	ce = cd
bf:
	m.StepsLeft = b - 1
	dq = Fn8749(m, l0, E, d>>31&d, ce)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	bu = d - 1
	an = E + 2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if f != dc {
		goto o
	}
	bv = bu - 1
	if bv != 0 {
		bu = bv
		an = an + 2
		goto bg
	}
	goto V
p:
	s = s + 1
	bw = cc
	A = A + 16
	goto W
X:
	if s == 85 {
		goto o
	}
	cc = bx
	goto p
Y:
	dd = int32(*(*int16)(unsafe.Add(a, uint32(A))))
	if dd <= d {
		cc = f
		goto p
	}
	goto Z
aa:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[69])))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l1)+uint32(_consts[70]))))
	if ao < 0 {
		goto bh
	}
	l = ao >> 5
bi:
	if l != 0 {
		goto bj
	}
bk:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(bG)+102)))
	if bH <= 0 {
		goto d
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(bG)+86)))
	bI = bH
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(dh)
	bJ = 1
	m.StepsLeft = b - 1
	di = Fn8749(m, k, c+12, 0, bJ)
	a = m.M
	b = m.StepsLeft
	bK = bI - bJ
	if bK != 0 {
		bI = bK
		goto bl
	}
	goto d
bh:
	l = de
	goto bi
bj:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71])))
	if ao&2 != 0 {
		goto bm
	}
	bA = df
bn:
	bB = l >> 31 & l
	bC = l - bB
	if l < bC {
		goto bo
	}
	bD = bC
bp:
	bE = 0
	if bE <= l {
		goto bq
	}
	bF = bE
br:
	m.StepsLeft = b - 1
	dg = Fn8749(m, k, bA, bB, bF)
	a = m.M
	b = m.StepsLeft
	goto bk
bm:
	bA = l1 + 4414
	goto bn
bo:
	bD = l
	goto bp
bq:
	bF = bD
	goto br
q:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[72]))))
	if o == 0 {
		h = n
		i = R
		goto a
	}
	if l4&2 != 0 {
		goto bs
	}
	if g&65535 == o {
		goto bt
	}
	if base.B2i32(g != 104)|base.B2i32(o != 75) == 0 {
		goto bu
	}
	if base.B2i32(g != 72)|base.B2i32(o != 107) == 0 {
		goto bv
	}
	if base.B2i32(g != 107)|base.B2i32(o != 72) == 0 {
		goto bw
	}
	b3 = 104
	if o == b3 {
		goto bx
	}
	b4 = R
by:
	if g == 75 {
		goto bz
	}
	b5 = R
bA:
	h = n
	i = b5
	goto a
ab:
	if f == 69 {
		goto bB
	}
	bO = f
bC:
	if d < 3 {
		goto bD
	}
	bP = f
bE:
	n = d
	R = bP
	goto q
bB:
	bO = 101
	goto bC
bD:
	bP = bO
	goto bE
h:
	bZ = 0
	if base.B2i32(int32(1)<<(uint(I)%32)&2120 == bZ)|base.B2i32(11 < uint32(I)) == bZ {
		goto bF
	}
	if uint32(s-10) < 4294967289 {
		goto bG
	}
	if g == 89 {
		J = g
		goto i
	}
	if t < 3 {
		goto bH
	}
	b0 = f
bI:
	if f == 69 {
		goto bJ
	}
	b1 = f
bK:
	h = t
	i = b1
	goto a
bL:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(A-18))))
	dj = base.B2i32(base.I32_extend16_s(aq) <= 0)
	if base.I32_extend16_s(aq) <= 0 {
		goto bM
	}
	bV = B
bN:
	dk = base.B2i32(0 < Q)
	if 0 < Q {
		goto bO
	}
	ar = B
bP:
	if base.I32_extend16_s(aq) <= 0 {
		goto bQ
	}
	bW = d
bR:
	if 0 < Q {
		goto bS
	}
	bX = bW
bT:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(I+(l3+84)))))
	if B != dl {
		goto bU
	}
	bY = d
bV:
	t = bY
	goto h
ac:
	bQ = 3
	if ap <= bQ {
		goto bW
	}
	bR = ap
bX:
	bS = g & 255
	if bS == 69 {
		goto bY
	}
	B = ap
bZ:
	if l3 == 0 {
		t = B
		goto h
	}
	switch bS - 99 {
	case 0, 2:
		t = B
		goto h
	default:
		goto bL
	}
bW:
	bR = bQ
	goto bX
bY:
	B = bR
	goto bZ
ad:
	bT = 101
	goto ae
af:
	bU = bT
	goto ag
bM:
	bV = d
	goto bN
bO:
	ar = bV
	goto bP
bQ:
	bW = ar
	goto bR
bS:
	bX = ar
	goto bT
bU:
	bY = bX
	goto bV
i:
	if J&65535 == 69 {
		goto b0
	}
	b2 = J
b1:
	if t < 3 {
		goto b2
	}
	as = J
b3:
	if 6 < uint32(bN) {
		h = t
		i = as
		goto a
	}
	n = t
	R = as
	goto q
bF:
	J = f
	goto i
bG:
	J = g
	goto i
bH:
	b0 = 101
	goto bI
bJ:
	b1 = b0
	goto bK
b0:
	b2 = 101
	goto b1
b2:
	as = b2
	goto b3
bs:
	h = n
	i = o
	goto a
bt:
	h = n
	i = o
	goto a
bu:
	h = n
	i = 75
	goto a
bv:
	h = n
	i = 107
	goto a
bw:
	h = n
	i = 72
	goto a
bx:
	b4 = b3
	goto by
bz:
	b5 = b4
	goto bA
ah:
	b6 = 2
	goto ai
ak:
	C = dn
	goto al
am:
	b9 = aP
	goto an
ao:
	cb = C
	goto ap
be:
	ce = d
	goto bf
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aC, cT, e, cU, cV, cW, aD, Q, x, aE, z, aF, R, cX, cY, F int32
	var cZ, S, c0, c1, A, B, aG, T, aH, c2, aI, c3, c4, aJ, U, i int32
	var aK, V, aL, aM, W, X, Y, G, aN, Z, aa, aO, c5, c6, f, aP int32
	var c7, c8, C, c9, da, H, ab, aQ, db, dc, dd, aR, D, aS, l, h int32
	var b, de, df, dg, aT, dh, di, ac, ad, dj, ae, I, aU, g, dk, aV int32
	var J, aW, dl, dm, dn, d, K, do, n, aX, dp, aY, af, dq, aZ, L int32
	var ag, a0, E, ah, a1, N, a2, a3, a4, a5, dr, a6, ai, a7, O, aj int32
	var a8, ds, dt, a9, ba, bb, bc, y, j, k, du, ak, dv, bd, be, bf int32
	var o, dw, dx, bg, dy, bh, dz, bi, al, bj, bk, dA, dB, dC, dD, dE int32
	var dF, bl, dG, bm, dH, bn, bo, am, dI, bp, bq, br, p, dJ, dK, bs int32
	var dL, bt, dM, bu, an, bv, bw, dN, dO, dP, dQ, dR, dS, bx, dT, by int32
	var dU, bz, dV, ao, dW, bA, bB, bC, q, dX, dY, bD, dZ, bE, d0, bF int32
	var ap, bG, bH, d1, d2, d3, d4, d5, d6, bI, d7, bJ, d8, bK, d9, aq int32
	var ea, bL, bM, bN, r, eb, ec, bO, ed, bP, ee, bQ, ar, bR, bS, ef int32
	var eg, eh, ei, ej, ek, bT, el, bU, em, bV, en, as, eo, bW, bX, bY int32
	var s, ep, eq, bZ, er, b0, es, b1, at, b2, b3, et, eu, ev, ew, ex int32
	var ey, b4, ez, b5, eA, b6, eB, au, eC, b7, b8, b9, t, eD, eE, ca int32
	var eF, cb, eG, cc, av, cd, ce, eH, eI, eJ, eK, eL, eM, cf, eN, cg int32
	var eO, ch, eP, aw, eQ, ci, cj, ck, u, eR, eS, cl, eT, cm, eU, cn int32
	var ax, co, cp, eV, eW, eX, eY, eZ, e0, cq, e1, cr, e2, cs, e3, ay int32
	var e4, ct, cu, cv, v, e5, e6, cw, e7, cx, e8, cy, az, cz, cA, e9 int32
	var fa, fb, fc, fd, fe, cB, ff, cC, fg, cD, fh, aA, fi, cE, cF, cG int32
	var w, fj, fk, cH, fl, cI, fm, cJ, aB, cK, cL, fn, fo, fp, fq, fr int32
	var fs, cM, ft, cN, fu, cO, fv, fw, cP, fx, cQ, fy, cR, fz, fA, P int32
	var cS int32
	_, _ = dg, dh
	aC = 0
	cT = m.G0
	e = cT - 96
	m.G0 = e
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+44))
	m.StepsLeft = c - 1
	m.T0[cV].(func(*base.Module, int32, int32, int32))(m, e+68, l2, l4)
	a = m.M
	c = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aC < cW {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if aD <= 0 {
		goto c
	}
	Q = aD
	x = aC
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aE != 0 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	S = *(*int32)(unsafe.Add(a, uint32(cZ+x<<2)))
	if 0 <= S {
		goto S
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	A = F
	B = c1 + S&2147483647
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aG != 0 {
		goto T
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+x<<2)))
	aJ = c4
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aJ
	U = 25871712
	i = 0
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if int32(1)<<(uint(i)%32)&134030132 != 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if base.B2i32(V == 0)|base.B2i32(V != aL) != 0 {
		Z = V
		aa = aL
		goto K
	}
	aM = 1
	W = B + aM
	X = aK + aM
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if G == 0 {
		Z = G
		aa = Y
		goto K
	}
	aN = 1
	if G == Y {
		W = W + aN
		X = X + aN
		goto W
	}
	Z = G
	aa = Y
K:
	if Z-aa != 0 {
		goto J
	}
	aO = i + (l0 + 8)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if c5 != 0 {
		P = Q
		goto L
	}
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(c6)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aP
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	m.StepsLeft = c - 1
	C = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, l2, e+92, l4)
	a = m.M
	c = m.StepsLeft
	c9 = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	if C == aP {
		goto X
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if -1 <= H {
		goto Y
	}
Z:
	dd = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(dd)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	l = e + 4
	h = m.G0
	b = h + -64
	m.G0 = b
	switch i - 8 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	if 28 < i {
		goto a
	}
	aT = 4
	m.StepsLeft = c - 1
	dh = Fn8750(m, f+i<<6+aT, l, 0)
	a = m.M
	c = m.StepsLeft
	if i == aT {
		goto ac
	}
	if 8 < uint32(i-18) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1924)) = -1
a:
	m.G0 = b - -64
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fv&4 == 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = fw - 4
	fx = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fx - 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cQ != 0 {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cR = fy - 4
	if cR == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, cR)
	a = m.M
	c = m.StepsLeft
e:
	fz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fz {
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)+84))
	P = fA
L:
	cS = x + 1
	if cS < P {
		Q = P
		x = cS
		goto Q
	}
c:
	m.G0 = e + 96
	m.StepsLeft = c
	return
R:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+20))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aE+x<<1))))
	if !(R < aF) {
		cY = *(*int32)(unsafe.Add(a, uint32(z)+12))
		A = z
		B = cY + R - aF
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = z
	B = cX + R
	goto d
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	A = F
	B = c0 + S
	goto d
T:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aG+x<<1))))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if aH <= T {
		goto ad
	}
	aI = T
ae:
	aJ = aI | 1610612736
	goto U
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	aI = c2 + (T - aH)
	goto ae
af:
	if D <= 1023 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	aS = 65512
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D + 1
	goto M
N:
	goto af
J:
	aR = i + 1
	if aR != 29 {
		U = U + 4
		i = aR
		goto V
	}
	P = Q
	goto L
X:
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(da)
	goto M
Y:
	if H == -1 {
		goto ai
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(C+H<<1))))
	if dc == 0 {
		D = H
		goto N
	}
	goto Z
ai:
	ab = 0
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = ab + 2
	db = int32(*(*uint16)(unsafe.Add(a, uint32(ab+C))))
	if db != 0 {
		ab = aQ
		goto aj
	}
	D = (aQ - 2) >> 1
	goto N
ag:
	aS = D<<5 | 8
	goto ah
O:
	m.StepsLeft = c - 1
	dg = Fn8750(m, f+i<<6+4, l, 0)
	a = m.M
	c = m.StepsLeft
	goto a
ab:
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2425)) = uint8(df)
	goto O
aa:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2424)) = uint8(de)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(f)+1924)) = -1
	goto a
ac:
	di = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if ac < 0 {
		goto ak
	}
	ad = ac >> 5
al:
	if ad != 0 {
		goto am
	}
	J = 65535
	aW = 0
an:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(J)>>4)&268435454+aW<<1)+uint32(_consts[73]))))
	d = J
	K = J&31 + dl<<2
f:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[73]))))
	if do&65472 != 64 {
		goto P
	}
	n = 0
	aX = 2147483647
	dp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if aY&2 != 0 {
		goto ao
	}
	af = dp
ap:
	if af == 0 {
		y = n
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = base.I32_extend16_s(aY)
	if aZ < 0 {
		goto aq
	}
	L = aZ >> 5
ar:
	if n < L {
		goto as
	}
	ag = L
at:
	a0 = L - ag
	if aX < a0 {
		goto au
	}
	E = a0
av:
	if E < -1 {
		y = n
		goto b
	}
	ah = af + ag<<1
	if E < 0 {
		goto aw
	}
	if E == 0 {
		y = n
		goto b
	}
	O = ah
	aj = E
	a8 = n
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aj == 1 {
		goto g
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if ds&-1024 != 55296 {
		goto g
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	if dt&64512 != 56320 {
		goto g
	}
	a9 = 4
	ba = -2
ay:
	bb = a8 + 1
	bc = aj + ba
	if bc != 0 {
		O = O + a9
		aj = bc
		a8 = bb
		goto ax
	}
	y = bb
b:
	if y != 1 {
		goto P
	}
	j = h + -56
	k = h + -58
	*(*int32)(unsafe.Add(a, uint32(f)+1924)) = d
	du = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ak = d + 1
	if uint32(d) <= 65534 {
		goto az
	}
	if 1114110 < uint32(d) {
		goto aA
	}
	dv = int32(uint32(ak)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dv)
	bd = 66
	be = ak&1023 | -9216
	bf = j
aB:
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(be)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bd)
aA:
	o = f + 1156
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dw&4 == 0 {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bg = dx - 4
	dy = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = dy - 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bi = dz - 4
	if bi == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bi)
	a = m.M
	c = m.StepsLeft
h:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(al)
	bj = base.I32_extend16_s(al)
	if al&2 != 0 {
		goto aC
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dB
	if bj < 0 {
		goto aD
	}
aE:
	dD = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dD)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dE&4 == 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = dF - 4
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dG - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = dH - 4
	if bn == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, bn)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bo)
	am = d + bo
	if uint32(d) <= 65533 {
		goto aF
	}
	if 1114109 < uint32(d) {
		goto aG
	}
	dI = int32(uint32(am)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dI)
	bp = am&1023 | -9216
	bq = 66
	br = j
aH:
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(bp)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bq)
aG:
	p = f + 1220
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dJ&4 == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = dK - 4
	dL = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dL - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bu = dM - 4
	if bu == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, bu)
	a = m.M
	c = m.StepsLeft
k:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(an)
	bv = base.I32_extend16_s(an)
	if an&2 != 0 {
		goto aI
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dO
	if bv < 0 {
		goto aJ
	}
aK:
	dQ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dQ)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dR&4 == 0 {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = dS - 4
	dT = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dT - 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = dU - 4
	if bz == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, bz)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	dV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dV)
	ao = d + 3
	if uint32(d) <= 65532 {
		goto aL
	}
	if 1114108 < uint32(d) {
		goto aM
	}
	dW = int32(uint32(ao)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dW)
	bA = ao&1023 | -9216
	bB = 66
	bC = j
aN:
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bB)
aM:
	q = f + 1284
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dX&4 == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bD = dY - 4
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bF = d0 - 4
	if bF == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, bF)
	a = m.M
	c = m.StepsLeft
n:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(ap)
	bG = base.I32_extend16_s(ap)
	if ap&2 != 0 {
		goto aO
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d2
	if bG < 0 {
		goto aP
	}
aQ:
	d4 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d4)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d5&4 == 0 {
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = d6 - 4
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = d8 - 4
	if bK == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, bK)
	a = m.M
	c = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	d9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d9)
	aq = d + 4
	if uint32(d) <= 65531 {
		goto aR
	}
	if 1114107 < uint32(d) {
		goto aS
	}
	ea = int32(uint32(aq)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(ea)
	bL = aq&1023 | -9216
	bM = 66
	bN = j
aT:
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bM)
aS:
	r = f + 1348
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eb&4 == 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bO = ec - 4
	ed = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = ed - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bQ = ee - 4
	if bQ == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, bQ)
	a = m.M
	c = m.StepsLeft
q:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(ar)
	bR = base.I32_extend16_s(ar)
	if ar&2 != 0 {
		goto aU
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = eg
	if bR < 0 {
		goto aV
	}
aW:
	ei = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ei)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ej&4 == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = ek - 4
	el = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = el - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = em - 4
	if bV == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, bV)
	a = m.M
	c = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	en = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(en)
	as = d + 5
	if uint32(d) <= 65530 {
		goto aX
	}
	if 1114106 < uint32(d) {
		goto aY
	}
	eo = int32(uint32(as)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eo)
	bW = as&1023 | -9216
	bX = 66
	bY = j
aZ:
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bX)
aY:
	s = f + 1412
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ep&4 == 0 {
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bZ = eq - 4
	er = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = er - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto t
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b1 = es - 4
	if b1 == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, b1)
	a = m.M
	c = m.StepsLeft
t:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(at)
	b2 = base.I32_extend16_s(at)
	if at&2 != 0 {
		goto a0
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = eu
	if b2 < 0 {
		goto a1
	}
a2:
	ew = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ew)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ex&4 == 0 {
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = ey - 4
	ez = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = ez - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = eA - 4
	if b6 == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, b6)
	a = m.M
	c = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	eB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eB)
	au = d + 6
	if uint32(d) <= 65529 {
		goto a3
	}
	if 1114105 < uint32(d) {
		goto a4
	}
	eC = int32(uint32(au)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eC)
	b7 = au&1023 | -9216
	b8 = 66
	b9 = j
a5:
	*(*uint16)(unsafe.Add(a, uint32(b9))) = uint16(b7)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(b8)
a4:
	t = f + 1476
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if eD&4 == 0 {
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ca = eE - 4
	eF = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eF - 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if cb != 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cc = eG - 4
	if cc == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, cc)
	a = m.M
	c = m.StepsLeft
w:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(av)
	cd = base.I32_extend16_s(av)
	if av&2 != 0 {
		goto a6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = eI
	if cd < 0 {
		goto a7
	}
a8:
	eK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if eL&4 == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = eM - 4
	eN = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eN - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = eO - 4
	if ch == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, ch)
	a = m.M
	c = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	eP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eP)
	aw = d + 7
	if uint32(d) <= 65528 {
		goto a9
	}
	if 1114104 < uint32(d) {
		goto ba
	}
	eQ = int32(uint32(aw)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eQ)
	ci = aw&1023 | -9216
	cj = 66
	ck = j
bb:
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(ci)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cj)
ba:
	u = f + 1540
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if eR&4 == 0 {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cl = eS - 4
	eT = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = eT - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cn = eU - 4
	if cn == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, cn)
	a = m.M
	c = m.StepsLeft
z:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(ax)
	co = base.I32_extend16_s(ax)
	if ax&2 != 0 {
		goto bc
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eW
	if co < 0 {
		goto bd
	}
be:
	eY = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eY)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if eZ&4 == 0 {
		goto B
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cq = e0 - 4
	e1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cr != 0 {
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = e2 - 4
	if cs == 25542640 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, cs)
	a = m.M
	c = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	e3 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e3)
	ay = d + 8
	if uint32(d) <= 65527 {
		goto bf
	}
	if 1114103 < uint32(d) {
		goto bg
	}
	e4 = int32(uint32(ay)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e4)
	ct = ay&1023 | -9216
	cu = 66
	cv = j
bh:
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(ct)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cu)
bg:
	v = f + 1604
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if e5&4 == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cw = e6 - 4
	e7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if cx != 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cy = e8 - 4
	if cy == 25542640 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn1062(m, cy)
	a = m.M
	c = m.StepsLeft
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(az)
	cz = base.I32_extend16_s(az)
	if az&2 != 0 {
		goto bi
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fa
	if cz < 0 {
		goto bj
	}
bk:
	fc = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if fd&4 == 0 {
		goto E
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cB = fe - 4
	ff = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = ff - 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	if cC != 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = fg - 4
	if cD == 25542640 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn1062(m, cD)
	a = m.M
	c = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	fh = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fh)
	aA = d + 9
	if uint32(d) <= 65526 {
		goto bl
	}
	if 1114102 < uint32(d) {
		goto bm
	}
	fi = int32(uint32(aA)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(fi)
	cE = aA&1023 | -9216
	cF = j
	cG = 66
bn:
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cG)
bm:
	w = f + 1668
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fj&4 == 0 {
		goto F
	}
	fk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cH = fk - 4
	fl = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = fl - 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	if cI != 0 {
		goto F
	}
	fm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = fm - 4
	if cJ == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, cJ)
	a = m.M
	c = m.StepsLeft
F:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(aB)
	cK = base.I32_extend16_s(aB)
	if aB&2 != 0 {
		goto bo
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fo
	if cK < 0 {
		goto bp
	}
bq:
	fq = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if fr&4 == 0 {
		goto H
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = fs - 4
	ft = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = ft - 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN != 0 {
		goto H
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cO = fu - 4
	if cO == 25542640 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn1062(m, cO)
	a = m.M
	c = m.StepsLeft
H:
	goto a
br:
	if 1114111 < uint32(g) {
		d = g
		K = 4756
		goto f
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[74]))))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+dm<<1)+uint32(_consts[73]))))
	d = g
	K = g&31 + dn<<2
	goto f
I:
	if uint32(g) <= 55295 {
		goto bs
	}
	if 65535 < uint32(g) {
		goto br
	}
	if uint32(g) < 56320 {
		goto bt
	}
	aV = 0
bu:
	J = g
	aW = aV
	goto an
ak:
	ad = di
	goto al
am:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ac&2 != 0 {
		goto bv
	}
	ae = dj
bw:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(ad == 1)|base.B2i32(I&64512 != 55296) != 0 {
		g = I
		goto I
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	if aU&64512 != 56320 {
		g = I
		goto I
	}
	g = I<<10 + aU - 56613888
	goto I
bv:
	ae = e + 10
	goto bw
bs:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[73]))))
	d = g
	K = g&31 + dk<<2
	goto f
bt:
	aV = 320
	goto bu
ao:
	af = e + 10
	goto ap
aq:
	L = dq
	goto ar
as:
	ag = n
	goto at
au:
	E = aX
	goto av
aw:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if a1 == 0 {
		y = n
		goto b
	}
	N = ah
	a2 = a1
	a3 = n
bx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = N + 2
	a5 = a3 + 1
	if a2&64512 != 55296 {
		goto by
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if dr&64512 == 56320 {
		goto bz
	}
	a6 = a4
bA:
	ai = a6
bB:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if a7 != 0 {
		N = ai
		a2 = a7
		a3 = a5
		goto bx
	}
	y = a5
	goto b
by:
	ai = a4
	goto bB
bz:
	a6 = N + 4
	goto bA
g:
	a9 = 2
	ba = -1
	goto ay
az:
	bd = 34
	be = ak
	bf = k
	goto aB
aC:
	if o == b {
		goto i
	}
	bk = bj >> 5 << 1
	if bk == 0 {
		goto i
	}
	base.MemoryCopy(m, f+1162, h+-58, bk)
	goto i
aD:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dC
	goto aE
aF:
	bp = am
	bq = 34
	br = k
	goto aH
aI:
	if p == b {
		goto l
	}
	bw = bv >> 5 << 1
	if bw == 0 {
		goto l
	}
	base.MemoryCopy(m, f+1226, h+-58, bw)
	goto l
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dP
	goto aK
aL:
	bA = ao
	bB = 34
	bC = k
	goto aN
aO:
	if q == b {
		goto o
	}
	bH = bG >> 5 << 1
	if bH == 0 {
		goto o
	}
	base.MemoryCopy(m, f+1290, h+-58, bH)
	goto o
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d3
	goto aQ
aR:
	bL = aq
	bM = 34
	bN = k
	goto aT
aU:
	if r == b {
		goto r
	}
	bS = bR >> 5 << 1
	if bS == 0 {
		goto r
	}
	base.MemoryCopy(m, f+1354, h+-58, bS)
	goto r
aV:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eh
	goto aW
aX:
	bW = as
	bX = 34
	bY = k
	goto aZ
a0:
	if s == b {
		goto u
	}
	b3 = b2 >> 5 << 1
	if b3 == 0 {
		goto u
	}
	base.MemoryCopy(m, f+1418, h+-58, b3)
	goto u
a1:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ev
	goto a2
a3:
	b7 = au
	b8 = 34
	b9 = k
	goto a5
a6:
	if t == b {
		goto x
	}
	ce = cd >> 5 << 1
	if ce == 0 {
		goto x
	}
	base.MemoryCopy(m, f+1482, h+-58, ce)
	goto x
a7:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eJ
	goto a8
a9:
	ci = aw
	cj = 34
	ck = k
	goto bb
bc:
	if u == b {
		goto A
	}
	cp = co >> 5 << 1
	if cp == 0 {
		goto A
	}
	base.MemoryCopy(m, f+1546, h+-58, cp)
	goto A
bd:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eX
	goto be
bf:
	ct = ay
	cu = 34
	cv = k
	goto bh
bi:
	if v == b {
		goto D
	}
	cA = cz >> 5 << 1
	if cA == 0 {
		goto D
	}
	base.MemoryCopy(m, f+1610, h+-58, cA)
	goto D
bj:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fb
	goto bk
bl:
	cE = aA
	cF = k
	cG = 34
	goto bn
bo:
	if w == b {
		goto G
	}
	cL = cK >> 5 << 1
	if cL == 0 {
		goto G
	}
	base.MemoryCopy(m, f+1674, h+-58, cL)
	goto G
bp:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fp
	goto bq
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g4, e, g5, ax, ay, g6, g, c, f, d, g7, i, az, E, W int32
	var cN, cO, g8, g9, ha, cP, h, hb, hc, hd, he, hf, hg, aA, cQ, hh int32
	var cR, bk, bl, hi, cS, cT, hj, X, aB, hk, cU, cV, bm, bn, hl, cW int32
	var cX, bo, cY, hm, bp, F, hn, ho, Y, bq, br, cZ, hp, hq, hr, c0 int32
	var Z, hs, bs, aC, ht, hu, hv, hw, hx, c1, hy, hz, hA, G, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, w, hL, hM, c2, c3, bt, aD, c4 int32
	var hN, c5, x, p, j, aE, H, bu, c6, bv, bw, c7, hO, bx, c8, c9 int32
	var da, db, dc, dd, q, r, de, hP, df, hQ, dg, hR, dh, hS, di, hT int32
	var dj, hU, dk, hV, dl, hW, aF, dm, hX, hY, hZ, h0, dn, aG, aH, do int32
	var dp, dq, by, dr, h1, bz, ds, h2, h3, I, dt, du, h4, dv, dw, h5 int32
	var dx, dy, h6, dz, dA, h7, dB, aI, dC, dD, dE, dF, dG, dH, bA, dI int32
	var h8, dJ, bB, dK, dL, dM, dN, aa, bC, dO, ab, ac, bD, dP, dQ, dR int32
	var J, dS, dT, dU, bE, dV, bF, bG, h9, dW, dX, dY, dZ, d0, d1, aJ int32
	var y, z, d2, ia, d3, ib, d4, ic, d5, id, d6, ie, d7, ig, d8, ih int32
	var aK, ii, d9, ea, ij, bH, ik, eb, bI, il, aL, ec, ed, ee, im, ef int32
	var in, io, bJ, eg, bK, bL, eh, bM, ip, bN, ei, ej, iq, ir, is, ek int32
	var bO, bP, it, el, em, bQ, en, aM, iu, aN, ad, bR, iv, l, bS, bT int32
	var iw, aO, eo, ep, aP, eq, er, aQ, es, et, eu, bU, ev, ix, aR, iy int32
	var A, ew, ae, ex, iz, ey, bV, bW, ez, eA, iA, bX, bY, eB, eC, iB int32
	var bZ, iC, iD, eD, eE, eF, eG, eH, K, aS, L, eI, aT, aU, eJ, n int32
	var b0, af, ag, eK, aV, eL, eM, eN, eO, eP, N, ah, eQ, aW, aX, iE int32
	var aY, b1, iF, eR, iG, eS, ai, aZ, eT, b2, eU, eV, iH, a0, eW, eX int32
	var eY, a1, a2, a3, iI, b3, aj, b4, b5, iJ, u, o, iK, eZ, e0, b6 int32
	var iL, e1, b7, e2, ak, al, iM, am, e3, b8, b9, an, ca, e4, iN, iO int32
	var O, e5, iP, e6, e7, iQ, a4, cb, e8, e9, cc, fa, a5, fb, cd, a6 int32
	var ao, ap, fc, iR, iS, fd, fe, ff, P, fg, iT, fh, fi, iU, a7, ce int32
	var fj, aq, fk, fl, a8, iV, cf, cg, fm, fn, ch, fo, fp, fq, iW, k int32
	var a9, Q, ci, fr, cj, ck, fs, iX, cl, ft, fu, fv, fw, fx, fy, s int32
	var t, fz, iY, fA, iZ, fB, i0, fC, i1, fD, i2, fE, i3, fF, i4, fG int32
	var i5, ba, fH, i6, i7, i8, i9, fI, bb, bc, fJ, fK, fL, cm, fM, ja int32
	var cn, fN, jb, jc, R, fO, fP, jd, fQ, fR, je, fS, fT, jf, fU, fV int32
	var jg, fW, bd, fX, fY, fZ, f0, f1, f2, co, f3, jh, f4, cp, f5, f6 int32
	var f7, f8, ar, cq, f9, as, at, cr, ga, gb, gc, S, gd, ge, gf, cs int32
	var gg, ct, cu, ji, gh, gi, gj, gk, gl, gm, be, B, C, gn, jj, gp int32
	var jk, gq, jl, gr, jm, gs, jn, gt, jo, gu, jp, bf, jq, gv, gw, jr int32
	var cv, js, gx, cw, jt, bg, gy, gz, gA, ju, gB, jv, jw, cx, gC, cy int32
	var cz, gD, cA, jx, cB, gE, gF, jy, jz, jA, gG, T, jB, jC, cC, jD int32
	var gH, cD, gI, jE, jF, gJ, jG, au, jH, bh, gK, gL, jI, cE, cF, jJ int32
	var jK, jL, jM, D, v, U, cG, jN, jO, av, gM, cH, cI, gN, gO, jP int32
	var jQ, bi, jR, jS, gP, jT, jU, jV, jW, gQ int32
	var cJ, bj, gR, gS, V, gT, gU, jX, jY, gV, jZ, j0, cK, gW, gX, gY int64
	var cL, cM, gZ, g0, j1, g1, g2, g3 int64
	_ = iM
	aw = 0
	g4 = m.G0
	e = g4 - 96
	m.G0 = e
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g5 == aw {
		goto j
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 34
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	m.StepsLeft = b - 1
	ay = Fn9519(m, l0, e+4, l2)
	a = m.M
	b = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax < g6 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 0
	f = e - -64
	d = e + 92
	g7 = m.G0
	i = g7 - 144
	m.G0 = i
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	W = (az ^ E) & 128
	cN = E | az
	if cN&112 != 0 {
		goto H
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if hB|az&112 != 0 {
		goto p
	}
	hC = *(*int32)(unsafe.Add(a, uint32(g)))
	if hC != 1 {
		goto p
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if hD|E&112 != 0 {
		goto q
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)))
	if hE != 1 {
		goto q
	}
	hF = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(hF)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hG | 8
a:
	m.G0 = i + 144
	T = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if T == 0 {
		goto I
	}
	if T&221 == 0 {
		cC = T
		goto r
	}
	if T&1073741824 != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	jC = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(jC)
	cC = T
r:
	jD = *(*int32)(unsafe.Add(a, uint32(e)+84))
	gH = jD | cC
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = gH
	cD = gH
K:
	gI = 0
	if base.B2i32(cD == gI)|cD&32 == gI {
		goto L
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jE {
		goto b
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if jF == 1 {
		goto M
	}
N:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = au
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(au)
	jH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au < jH {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(bh)+8)))
	if gK < 0 {
		goto O
	}
	cE = au
	cF = gK
P:
	if cF&48 != 0 {
		goto Q
	}
	if cF&64 != 0 {
		goto R
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+9)))
	if jL == 0 {
		goto S
	}
T:
	bj = 0
	D = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	if v <= 16 {
		goto U
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if jN == 0 {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v <= av {
		goto W
	}
	gM = v << 1
	m.StepsLeft = b - 1
	cH = Fn1061(m, gM)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if av != 0 {
		goto X
	}
Y:
	gN = v - av
	if gN != 0 {
		goto Z
	}
aa:
	if cI != 25542640 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cH
	gO = gM
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = gO
W:
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if jQ <= 0 {
		goto k
	}
	bi = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bi+D+9))))
	*(*uint8)(unsafe.Add(a, uint32(jR+bi))) = uint8(jS)
	gP = bi + 1
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if gP < jT {
		bi = gP
		goto ae
	}
k:
	jU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jV
	m.StepsLeft = b - 1
	Fn9517(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if jW == 0 {
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gQ == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, gQ)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = e + 96
	m.StepsLeft = b
	return
H:
	if cN&48 != 0 {
		goto af
	}
	if E&64 != 0 {
		goto ag
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c1
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hy - hz + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hA | 1024
	m.StepsLeft = b - 1
	Fn9897(m, c, f, i+12, d)
	a = m.M
	b = m.StepsLeft
	goto a
af:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cO&16 != 0 {
		goto ah
	}
	if g == 0 {
		h = c
		goto l
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if g9&16 != 0 {
		goto ai
	}
	if cO&32 != 0 {
		goto aj
	}
	cP = g
ak:
	h = cP
l:
	hb = *(*int32)(unsafe.Add(a, uint32(h)))
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	if hb <= hc {
		goto al
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(hj)
	X = c + 9
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB <= 49 {
		goto am
	}
	cU = aB
an:
	cV = 9
	bm = X
	bn = h + cV
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(hl)
	cW = 1
	cX = bm + cW
	if uint32(cX) < uint32(c+cU+cV) {
		bm = cX
		bn = bn + cW
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 49 < bo {
		bp = bo
		goto ap
	}
	cY = bo
aq:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[75]))))
	bp = hm
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp <= F {
		goto e
	}
	if F <= 0 {
		goto ar
	}
	if uint32(F) <= 49 {
		goto as
	}
	Y = F
at:
	bq = 1
	br = Y + X - bq
	cZ = F - Y + bq
	if cZ != bq {
		goto au
	}
av:
	if uint32(br) < uint32(X) {
		aC = Y
		goto m
	}
	c0 = c + 8
	Z = Y
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c0+Z))))
	if hs|base.B2i32(Z == 1) != 0 {
		aC = Z
		goto m
	}
	bs = Z - 1
	if uint32(X) <= uint32(c0+bs) {
		Z = bs
		goto aw
	}
	aC = bs
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	hu = ht&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(hu)
	goto a
ah:
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g8 | 1073741952
	h = c
	goto l
ai:
	ha = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ha | 1073741952
	h = g
	goto l
aj:
	cP = c
	goto ak
al:
	if c == h {
		goto e
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(hd)
	he = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hf
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(hg)
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if aA < 2 {
		goto e
	}
	cQ = 10
	if uint32(aA) <= 49 {
		goto ax
	}
	cR = aA
ay:
	bk = h + cQ
	bl = c + cQ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(hi)
	cS = 1
	cT = bk + cS
	if uint32(cT) < uint32(cR+h+9) {
		bk = cT
		bl = bl + cS
		goto az
	}
	goto e
ax:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[75]))))
	cR = hh
	goto ay
aA:
	cY = 0
	goto aq
am:
	if aB == 0 {
		goto aA
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[75]))))
	cU = hk
	goto an
ar:
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(hn)
	aC = 1
	goto m
as:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[75]))))
	Y = ho
	goto at
au:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	hq = *(*int32)(unsafe.Add(a, uint32(cZ<<2)+uint32(_consts[76])))
	hr = base.I32_rem_u_s(hp, hq)
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(hr)
	goto av
ag:
	if az&64 == 0 {
		hw = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(hw)
		*(*int64)(unsafe.Add(a, uint32(c))) = 1
		hx = W | 64
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(hx)
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hv | 128
	goto a
p:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if hK|E&112|base.B2i32(w != 1) == 0 {
		goto aB
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = c2 + w - (c3 + bt)
	c4 = 0
	if base.B2i32(c4 <= aD)|1|(base.B2i32(aD == -1)|base.B2i32(c3 < c2)) == c4 {
		goto aC
	}
	if 48 < G {
		bO = G + 1
		goto s
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[77]))))
	if 47 <= G {
		bO = ek
		goto s
	}
	el = ek
	em = i + 96
	bQ = aw
aD:
	en = bt + G
	if w < en {
		goto aE
	}
	aM = w
aF:
	if aM <= 49 {
		goto aG
	}
	aN = aM
aH:
	ad = aN + 2
	if uint32(ad) < 73 {
		goto aI
	}
	m.StepsLeft = b - 1
	bR = Fn1061(m, aN+3)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		l = bR
		bS = bR
		goto t
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = iv | 16
u:
	if bQ == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(hH)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	hI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hI | 2
	hJ = W | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(hJ)
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hL - hM
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	m.StepsLeft = b - 1
	Fn9897(m, c, f, i+12, d)
	a = m.M
	b = m.StepsLeft
	goto a
aC:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(E)
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hN
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c5
	x = c + 9
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 12
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	H = p - aE
	if H <= c5 {
		goto aJ
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hZ + H
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h0 | 2048
	dn = 1
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG <= dn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	if aE < 0 {
		goto f
	}
	aH = dn
aL:
	if H == 1 {
		aa = x
		bC = aH
		dO = 0
		goto aM
	}
	do = p + (aE ^ -1)
	dp = 3
	dq = do & dp
	if uint32(dp) <= uint32(H-2) {
		goto aN
	}
	dF = x
	dG = aH
aO:
	dH = dq
	bA = dF
	dI = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if h8 != 0 {
		goto aQ
	}
	bB = dI
aR:
	dK = 1
	dL = dH - dK
	if dL != 0 {
		dH = dL
		bA = bA + dK
		dI = bB
		goto aP
	}
	dM = bB
aS:
	dN = H - 1
	aa = x + dN
	bC = dM
	dO = dN
aM:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ac = H - dO
	bD = ac - 1
	if bD == 0 {
		goto aT
	}
	ea = bD << 2
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[78])))
	bH = int32(uint32(ij*int32(uint32(ab)>>(uint(bD)%32))) >> 17)
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[76])))
	if ab != bH*ik {
		goto aU
	}
	eb = bC
aV:
	bI = int32(uint32(bH*6554) >> 16)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bH+bI*-10)+uint32(_consts[79]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = eb + il
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL <= 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ec = 1 - ac
	if aL-ec <= 0 {
		goto c
	}
	ed = 1
	ee = 2
	im = *(*int32)(unsafe.Add(a, uint32(ec<<(uint(ee)%32))+uint32(_consts[76])))
	ef = ac << (uint(ee) % 32)
	in = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[76])))
	io = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[78])))
	bJ = aa + ed
	eg = bI
	bK = c + 9
	bL = aL - ed
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bM = int32(uint32(int32(uint32(eh)>>(uint(ac)%32))*io) >> 17)
	ip = eg + (eh-bM*in)*im
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(ip)
	if bL <= 0 {
		goto c
	}
	bN = 1
	ei = bK + bN
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(bM)
	ej = bL - bN
	if 0 < ac+ej {
		bJ = bJ + bN
		eg = bM
		bK = ei
		bL = ej
		goto aW
	}
c:
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if ir == 0 {
		goto g
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = is | 32
g:
	m.StepsLeft = b - 1
	Fn9897(m, c, f, j, d)
	a = m.M
	b = m.StepsLeft
	goto a
aJ:
	bu = c + 9
	if x != bu {
		goto aX
	}
aY:
	hX = *(*int32)(unsafe.Add(a, uint32(j)))
	if hX == 0 {
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hY | 2080
	goto g
aX:
	if p <= 0 {
		goto w
	}
	c6 = p & 7
	if c6 == 0 {
		goto aZ
	}
	bv = x
	bw = bu
	c7 = c6
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(hO)
	bx = 1
	c8 = bv + bx
	c9 = bw + bx
	da = c7 - bx
	if da != 0 {
		bv = c8
		bw = c9
		c7 = da
		goto a0
	}
	db = c8
	dc = c9
	dd = p & -8
a1:
	if uint32(p) < 8 {
		goto w
	}
	q = db
	r = dc
	de = dd + 8
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(hP)
	df = 1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+df))))
	*(*uint8)(unsafe.Add(a, uint32(r+df))) = uint8(hQ)
	dg = 2
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(q+dg))))
	*(*uint8)(unsafe.Add(a, uint32(r+dg))) = uint8(hR)
	dh = 3
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(q+dh))))
	*(*uint8)(unsafe.Add(a, uint32(r+dh))) = uint8(hS)
	di = 4
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(q+di))))
	*(*uint8)(unsafe.Add(a, uint32(r+di))) = uint8(hT)
	dj = 5
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(q+dj))))
	*(*uint8)(unsafe.Add(a, uint32(r+dj))) = uint8(hU)
	dk = 6
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(q+dk))))
	*(*uint8)(unsafe.Add(a, uint32(r+dk))) = uint8(hV)
	dl = 7
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(q+dl))))
	*(*uint8)(unsafe.Add(a, uint32(r+dl))) = uint8(hW)
	aF = 8
	dm = de - aF
	if aF < dm {
		q = q + aF
		r = r + aF
		de = dm
		goto a2
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto aY
aZ:
	db = x
	dc = bu
	dd = p
	goto a1
aN:
	I = x
	dt = aH
	du = do & -4
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if h4 != 0 {
		goto a4
	}
	dw = dt
a5:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	if h5 != 0 {
		goto a6
	}
	dy = dw
a7:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	if h6 != 0 {
		goto a8
	}
	dA = dy
a9:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	if h7 != 0 {
		goto ba
	}
	aI = dA
bb:
	dC = 4
	dD = I + dC
	dE = du - dC
	if dE != 0 {
		I = dD
		dt = aI
		du = dE
		goto a3
	}
	if dq == 0 {
		dM = aI
		goto aS
	}
	dF = dD
	dG = aI
	goto aO
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h3)
	goto g
f:
	h2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h2 | 32
	goto x
bc:
	if aG == 1 {
		goto f
	}
	if 0 < p {
		goto bd
	}
be:
	if aG == 0 {
		goto x
	}
	goto f
aK:
	if aE < 0 {
		goto bc
	}
	aH = aG
	goto aL
bd:
	by = x
	dr = p + 1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if h1 != 0 {
		goto bg
	}
	bz = 1
	ds = dr - bz
	if bz < ds {
		by = by + bz
		dr = ds
		goto bf
	}
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto f
a4:
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	dw = dv
	goto a5
a6:
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	dy = dx
	goto a7
a8:
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	dA = dz
	goto a9
ba:
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	aI = dB
	goto bb
aQ:
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	bB = dJ
	goto aR
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(iq)
	goto c
aT:
	if 5 <= uint32(ab) {
		goto bh
	}
	if ab == 0 {
		goto bi
	}
	dR = 3
bj:
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
bi:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J <= 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	dS = c + 9
	dT = J & 7
	if dT == 0 {
		goto bk
	}
	dU = aa
	bE = dS
	dV = dT
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	bG = dU + bF
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(h9)
	dW = bE + bF
	dX = dV - bF
	if dX != 0 {
		dU = bG
		bE = dW
		dV = dX
		goto bl
	}
	dY = bG
	dZ = dW
	d0 = J & -8
bm:
	if uint32(J) < 8 {
		goto c
	}
	d1 = d0 + 8
	aJ = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = dZ + aJ
	z = dY + aJ
	d2 = 1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(z+d2))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ia)
	d3 = 2
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(z+d3))))
	*(*uint8)(unsafe.Add(a, uint32(y+d2))) = uint8(ib)
	d4 = 3
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(z+d4))))
	*(*uint8)(unsafe.Add(a, uint32(y+d3))) = uint8(ic)
	d5 = 4
	id = int32(*(*uint8)(unsafe.Add(a, uint32(z+d5))))
	*(*uint8)(unsafe.Add(a, uint32(y+d4))) = uint8(id)
	d6 = 5
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(z+d6))))
	*(*uint8)(unsafe.Add(a, uint32(y+d5))) = uint8(ie)
	d7 = 6
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(z+d7))))
	*(*uint8)(unsafe.Add(a, uint32(y+d6))) = uint8(ig)
	d8 = 7
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(z+d8))))
	*(*uint8)(unsafe.Add(a, uint32(y+d7))) = uint8(ih)
	aK = 8
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(z+aK))))
	*(*uint8)(unsafe.Add(a, uint32(y+d8))) = uint8(ii)
	d9 = d1 - aK
	if aK < d9 {
		d1 = d9
		aJ = aJ + aK
		goto bn
	}
	goto c
bh:
	dP = 5
	if ab != dP {
		goto bo
	}
	dQ = bC + dP
bp:
	dR = dQ
	goto bj
bo:
	dQ = 7
	goto bp
bk:
	dY = aa
	dZ = dS
	d0 = J
	goto bm
aU:
	eb = 1
	goto aV
s:
	m.StepsLeft = b - 1
	bP = Fn1061(m, bO)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		el = bO
		em = bP
		bQ = bP
		goto aD
	}
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = it | 16
	goto a
aE:
	aM = en - 1
	goto aF
aG:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[75]))))
	aN = iu
	goto aH
t:
	bT = ad + l - 1
	if w <= 49 {
		goto bq
	}
	aO = w
br:
	eo = 10
	ep = aO + 9
	if eo <= ep {
		goto bs
	}
	aP = ep
bt:
	eq = l + (aP + ad - aO)
	er = aO - aP + 10
	if er != 0 {
		goto bu
	}
bv:
	aQ = eq - 11
bw:
	if uint32(l) <= uint32(aQ) {
		goto bx
	}
	aR = bt
by:
	if aR <= 49 {
		goto bz
	}
	A = aR
bA:
	ew = A + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+ew))))
	ex = ae * 10
	if 2 <= uint32(A) {
		goto bB
	}
	ey = ex
bC:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if 10 <= uint32(bV) {
		goto bD
	}
	bX = aD
bE:
	if 10 <= uint32(ae) {
		goto bF
	}
	bZ = bX
bG:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ae) <= uint32(bV) {
		eE = bZ
		eF = ad
		goto bH
	}
	eD = 1
	eE = bZ - eD
	eF = aN + eD
bH:
	eG = g + 9
	eH = ad
	K = eE
	aS = el + em - 1
	L = eF
	eI = bT
	aT = 0
	aU = aw
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = L - A
	n = l + eJ
	b0 = eH
	af = eI
	ag = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eK|base.B2i32(uint32(af) <= uint32(l)) == 0 {
		goto bK
	}
	N = b0
	ah = af
	eQ = eK
bL:
	if N < L {
		ai = N
		aZ = ag
		goto y
	}
	if N != L {
		eZ = base.B2i32(1 < uint32(A)) + ae
		goto z
	}
	aW = ah
	aX = ew
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 <= aX {
		goto bN
	}
	aY = 0
bO:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	iF = base.B2i32(aY != b1)
	if iF|base.B2i32(aW == l) == 0 {
		goto bP
	}
	if uint32(b1) < uint32(aY) {
		goto bQ
	}
	if aY != b1 {
		eZ = ey
		goto z
	}
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iG)
	eS = 1
	ai = eS
	aZ = ag + eS
y:
	eT = aZ & 255
	if eT|aU == 0 {
		goto bR
	}
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aZ)
	if aU == 0 {
		goto bS
	}
	a0 = aT + 1
bT:
	eW = 1
	eX = aS - eW
	eY = aU + eW
	if G < a0 {
		b3 = K
		aj = eX
		b4 = a0
		b5 = eY
		goto n
	}
	a1 = eX
	a2 = a0
	a3 = eY
bU:
	if ai != 1 {
		goto A
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iI != 0 {
		goto A
	}
	if K <= iC-iD {
		b3 = K
		aj = a1
		b4 = a2
		b5 = a3
		goto n
	}
bV:
	gG = 1
	eH = ai
	K = K - gG
	aS = a1
	L = L - gG
	eI = ah
	aT = a2
	aU = a3
	goto bI
aI:
	l = i + 16
	bS = aw
	goto t
bq:
	if w == 0 {
		aQ = bT
		goto bw
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[75]))))
	aO = iw
	goto br
bs:
	aP = eo
	goto bt
bu:
	base.MemoryCopy(m, eq-10, aP+c-1, er)
	goto bv
bx:
	es = 1
	et = aQ - es
	eu = l - es
	if uint32(et) < uint32(eu) {
		goto bW
	}
	bU = eu
bX:
	ev = aQ - bU
	if ev != 0 {
		goto bY
	}
bZ:
	ix = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = ix
	goto by
bW:
	bU = et
	goto bX
bY:
	base.MemoryFill(m, bU+1, int32(0), ev)
	goto bZ
bz:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[75]))))
	A = iy
	goto bA
bB:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(g+A)+7)))
	ey = iz + (ex | base.B2i32(A != 2))
	goto bC
bD:
	bW = 25891448
	ez = aD
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = ez - 1
	iA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(iA) <= uint32(bV) {
		bW = bW + 4
		ez = eA
		goto b0
	}
	bX = eA
	goto bE
bF:
	bY = 25891448
	eB = bX
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = eB + 1
	iB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(iB) <= uint32(ae) {
		bY = bY + 4
		eB = eC
		goto b1
	}
	bZ = eC
	goto bG
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	iW = W & 128
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(iW)
	k = i + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = o - a9
	if Q <= 0 {
		goto b3
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i8 + Q
	i9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i9 | 2048
	fI = 1
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb <= fI {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	if a9 < 0 {
		goto h
	}
	bc = fI
b5:
	if Q == 1 {
		ar = u
		cq = bc
		f9 = 0
		goto b6
	}
	fJ = o + (a9 ^ -1)
	fK = 3
	fL = fJ & fK
	if uint32(fK) <= uint32(Q-2) {
		goto b7
	}
	f0 = u
	f1 = bc
b8:
	f2 = fL
	co = f0
	f3 = f1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if jh != 0 {
		goto ca
	}
	cp = f3
cb:
	f5 = 1
	f6 = f2 - f5
	if f6 != 0 {
		f2 = f6
		co = co + f5
		f3 = cp
		goto b9
	}
	f7 = cp
cc:
	f8 = Q - 1
	ar = u + f8
	cq = f7
	f9 = f8
b6:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = Q - f9
	cr = at - 1
	if cr == 0 {
		goto cd
	}
	gw = cr << 2
	jr = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[78])))
	cv = int32(uint32(jr*int32(uint32(as)>>(uint(cr)%32))) >> 17)
	js = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[76])))
	if as != cv*js {
		goto ce
	}
	gx = cq
cf:
	cw = int32(uint32(cv*6554) >> 16)
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(cv+cw*-10)+uint32(_consts[79]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = gx + jt
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg <= 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	gy = 1 - at
	if bg-gy <= 0 {
		goto d
	}
	gz = 1
	gA = 2
	ju = *(*int32)(unsafe.Add(a, uint32(gy<<(uint(gA)%32))+uint32(_consts[76])))
	gB = at << (uint(gA) % 32)
	jv = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[76])))
	jw = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[78])))
	cx = ar + gz
	gC = cw
	cy = c + 9
	cz = bg - gz
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	cA = int32(uint32(int32(uint32(gD)>>(uint(at)%32))*jw) >> 17)
	jx = gC + (gD-cA*jv)*ju
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(jx)
	if cz <= 0 {
		goto d
	}
	cB = 1
	gE = cy + cB
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(cA)
	gF = cz - cB
	if 0 < at+gF {
		cx = cx + cB
		gC = cA
		cy = gE
		cz = gF
		goto cg
	}
d:
	jz = *(*int32)(unsafe.Add(a, uint32(k)))
	if jz == 0 {
		goto i
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jA | 32
i:
	m.StepsLeft = b - 1
	Fn9897(m, c, f, k, d)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto u
C:
	goto b2
bK:
	aV = af - 1
	eL = b0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = 1
	eN = aV - eM
	eO = eL - eM
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32(aV) <= uint32(l) {
		goto ci
	}
	if eP == 0 {
		aV = eN
		eL = eO
		goto ch
	}
ci:
	N = eO
	ah = eN + 1
	eQ = eP
	goto bL
z:
	e0 = N - eJ
	b6 = 1
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(ah-b6))))
	e1 = base.I32_div_u_s(iL+eQ*10, eZ)
	if uint32(e1) <= uint32(b6) {
		goto cj
	}
	b7 = e1
ck:
	e2 = 0 - b7
	ak = A + n
	al = e0 + n
	iM = base.B2i32(uint32(al) < uint32(ak))
	if uint32(al) < uint32(ak) {
		goto cl
	}
	am = al
cm:
	e3 = 0
	if uint32(al) < uint32(ak) {
		goto cn
	}
	b8 = ak
co:
	if uint32(n) < uint32(b8) {
		goto cp
	}
	fa = eG
	a5 = n
	fb = n
	cd = e3
cq:
	if uint32(a5) < uint32(am) {
		goto cr
	}
	fj = a5
	aq = cd
cs:
	if aq != 0 {
		goto ct
	}
o:
	b0 = N
	af = ah
	ag = b7 + ag
	goto bJ
bN:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(aX+g))))
	aY = iE
	goto bO
bP:
	eR = 1
	aW = aW - eR
	aX = aX - eR
	goto bM
bQ:
	ai = L
	aZ = ag
	goto y
n:
	if b5 == 0 {
		goto cu
	}
	u = aj + 1
	o = b4
cv:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	if ai <= 1 {
		goto cw
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	goto C
bR:
	a1 = aS
	a2 = aT
	a3 = 0
	goto bU
bS:
	b2 = 25891444
	eU = aT
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = eU + 1
	iH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(iH) <= uint32(eT) {
		b2 = b2 + 4
		eU = eV
		goto cy
	}
	a0 = eV
	goto bT
A:
	if K|1 != 0 {
		goto bV
	}
	b3 = 0
	aj = a1
	b4 = a2
	b5 = a3
	goto n
cu:
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(iJ)
	u = aj
	o = 1
	goto cv
cw:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iK == 0 {
		goto C
	}
	goto cx
cj:
	b7 = b6
	goto ck
cl:
	am = ak
	goto cm
cn:
	b8 = al
	goto co
cp:
	b9 = eG
	an = n
	ca = n
	e4 = e3
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	O = e4 + iN + e2*iO
	if uint32(O) <= 9 {
		goto cA
	}
	if 0 <= O {
		goto cB
	}
	e6 = O + 100
	e7 = int32(uint32(int32(uint32(e6)>>1)*26215) >> 17)
	iQ = e7*246 + e6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(iQ)
	a4 = e7 - 10
D:
	cb = 1
	e8 = b9 + cb
	e9 = ca + cb
	cc = an + cb
	if uint32(cc) < uint32(b8) {
		b9 = e8
		an = cc
		ca = e9
		e4 = a4
		goto cz
	}
	fa = e8
	a5 = cc
	fb = e9
	cd = a4
	goto cq
cA:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(O)
	a4 = 0
	goto D
cB:
	e5 = int32(uint32(int32(uint32(O)>>1)*26215) >> 17)
	iP = O + e5*246
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(iP)
	a4 = e5
	goto D
cr:
	a6 = fa
	ao = a5
	ap = fb
	fc = cd
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap) < uint32(n+e0) {
		goto cD
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fd = e2 * iS
	fe = a6 + 1
	ff = ap
cE:
	P = fd + fc
	if uint32(P) <= 9 {
		goto cF
	}
	if 0 <= P {
		goto cG
	}
	fh = P + 100
	fi = int32(uint32(int32(uint32(fh)>>1)*26215) >> 17)
	iU = fi*246 + fh
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(iU)
	a7 = fi - 10
E:
	ce = ao + 1
	if uint32(ce) < uint32(am) {
		a6 = fe
		ao = ce
		ap = ff
		fc = a7
		goto cC
	}
	fj = ce
	aq = a7
	goto cs
cD:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	fd = iR
	fe = a6
	ff = ap + 1
	goto cE
cF:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(P)
	a7 = 0
	goto E
cG:
	fg = int32(uint32(int32(uint32(P)>>1)*26215) >> 17)
	iT = fg*246 + P
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(iT)
	a7 = fg
	goto E
cH:
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(aq)
	goto o
ct:
	if 0 < aq {
		goto cH
	}
	fk = 1
	if uint32(n) < uint32(am) {
		goto cI
	}
	fo = fk
	fp = n
cJ:
	fq = fo + (aq ^ -1)
	if fq == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(fp))) = uint8(fq)
	goto o
cI:
	fl = fk
	a8 = n
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cf = 9
	cg = fl - iV + cf
	fm = base.B2i32(cf < cg)
	if cf < cg {
		goto cL
	}
	fn = cg
cM:
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fn)
	ch = a8 + 1
	if uint32(ch) < uint32(am) {
		fl = fm
		a8 = ch
		goto cK
	}
	fo = fm
	fp = ch
	goto cJ
cL:
	fn = 0
	goto cM
b3:
	ci = c + 9
	if u != ci {
		goto cN
	}
cO:
	i6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if i6 == 0 {
		goto i
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i7 | 2080
	goto i
cN:
	if o <= 0 {
		goto F
	}
	fr = o & 7
	if fr == 0 {
		goto cP
	}
	cj = u
	ck = ci
	fs = fr
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(iX)
	cl = 1
	ft = cj + cl
	fu = ck + cl
	fv = fs - cl
	if fv != 0 {
		cj = ft
		ck = fu
		fs = fv
		goto cQ
	}
	fw = ft
	fx = fu
	fy = o & -8
cR:
	if uint32(o) < 8 {
		goto F
	}
	s = fw
	t = fx
	fz = fy + 8
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(iY)
	fA = 1
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+fA))))
	*(*uint8)(unsafe.Add(a, uint32(t+fA))) = uint8(iZ)
	fB = 2
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fB))))
	*(*uint8)(unsafe.Add(a, uint32(t+fB))) = uint8(i0)
	fC = 3
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fC))))
	*(*uint8)(unsafe.Add(a, uint32(t+fC))) = uint8(i1)
	fD = 4
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fD))))
	*(*uint8)(unsafe.Add(a, uint32(t+fD))) = uint8(i2)
	fE = 5
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fE))))
	*(*uint8)(unsafe.Add(a, uint32(t+fE))) = uint8(i3)
	fF = 6
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fF))))
	*(*uint8)(unsafe.Add(a, uint32(t+fF))) = uint8(i4)
	fG = 7
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fG))))
	*(*uint8)(unsafe.Add(a, uint32(t+fG))) = uint8(i5)
	ba = 8
	fH = fz - ba
	if ba < fH {
		s = s + ba
		t = t + ba
		fz = fH
		goto cS
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	goto cO
cP:
	fw = u
	fx = ci
	fy = o
	goto cR
b7:
	R = u
	fO = bc
	fP = fJ & -4
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if jd != 0 {
		goto cU
	}
	fR = fO
cV:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	if je != 0 {
		goto cW
	}
	fT = fR
cX:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	if jf != 0 {
		goto cY
	}
	fV = fT
cZ:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	if jg != 0 {
		goto c0
	}
	bd = fV
c1:
	fX = 4
	fY = R + fX
	fZ = fP - fX
	if fZ != 0 {
		R = fY
		fO = bd
		fP = fZ
		goto cT
	}
	if fL == 0 {
		f7 = bd
		goto cc
	}
	f0 = fY
	f1 = bd
	goto b8
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(jc)
	goto i
h:
	jb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jb | 32
	goto G
c2:
	if bb == 1 {
		goto h
	}
	if 0 < o {
		goto c3
	}
c4:
	if bb == 0 {
		goto G
	}
	goto h
b4:
	if a9 < 0 {
		goto c2
	}
	bc = bb
	goto b5
c3:
	cm = u
	fM = o + 1
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ja != 0 {
		goto c6
	}
	cn = 1
	fN = fM - cn
	if cn < fN {
		cm = cm + cn
		fM = fN
		goto c5
	}
	goto c4
c6:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto h
cU:
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fQ
	fR = fQ
	goto cV
cW:
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fS
	fT = fS
	goto cX
cY:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	fV = fU
	goto cZ
c0:
	fW = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fW
	bd = fW
	goto c1
ca:
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = f4
	cp = f4
	goto cb
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(jy)
	goto d
cd:
	if 5 <= uint32(as) {
		goto c7
	}
	if as == 0 {
		goto c8
	}
	gc = 3
c9:
	*(*int32)(unsafe.Add(a, uint32(k))) = gc
c8:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S <= 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	gd = c + 9
	ge = S & 7
	if ge == 0 {
		goto da
	}
	gf = ar
	cs = gd
	gg = ge
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = gf + ct
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ji)
	gh = cs + ct
	gi = gg - ct
	if gi != 0 {
		gf = cu
		cs = gh
		gg = gi
		goto db
	}
	gj = cu
	gk = gh
	gl = S & -8
dc:
	if uint32(S) < 8 {
		goto d
	}
	gm = gl + 8
	be = 0
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = gk + be
	C = gj + be
	gn = 1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(C+gn))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(jj)
	gp = 2
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(C+gp))))
	*(*uint8)(unsafe.Add(a, uint32(B+gn))) = uint8(jk)
	gq = 3
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(C+gq))))
	*(*uint8)(unsafe.Add(a, uint32(B+gp))) = uint8(jl)
	gr = 4
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(C+gr))))
	*(*uint8)(unsafe.Add(a, uint32(B+gq))) = uint8(jm)
	gs = 5
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(C+gs))))
	*(*uint8)(unsafe.Add(a, uint32(B+gr))) = uint8(jn)
	gt = 6
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(C+gt))))
	*(*uint8)(unsafe.Add(a, uint32(B+gs))) = uint8(jo)
	gu = 7
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(C+gu))))
	*(*uint8)(unsafe.Add(a, uint32(B+gt))) = uint8(jp)
	bf = 8
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(C+bf))))
	*(*uint8)(unsafe.Add(a, uint32(B+gu))) = uint8(jq)
	gv = gm - bf
	if bf < gv {
		gm = gv
		be = be + bf
		goto dd
	}
	goto d
c7:
	ga = 5
	if as != ga {
		goto de
	}
	gb = cq + ga
df:
	gc = gb
	goto c9
de:
	gb = 7
	goto df
da:
	gj = ar
	gk = gd
	gl = S
	goto dc
ce:
	gx = 1
	goto cf
I:
	jB = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cD = jB
	goto K
J:
	cC = T & -1073741825
	goto r
L:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
M:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if gJ != 25542640 {
		goto dg
	}
dh:
	jG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(jG)
	goto N
dg:
	m.StepsLeft = b - 1
	Fn1062(m, gJ)
	a = m.M
	b = m.StepsLeft
	goto dh
O:
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(gL)
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	cE = gL
	cF = jI
	goto P
Q:
	jJ = cE | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(jJ)
	goto b
R:
	jK = cE | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(jK)
	goto b
S:
	jM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if jM == 1 {
		goto b
	}
	goto T
U:
	if v <= 0 {
		goto di
	}
	gR = base.I64_extend_i32_u(v)
	gS = gR & 3
	if 4 <= uint32(v) {
		goto dj
	}
	gY = bj
	cL = bj
dk:
	cG = base.I32_wrap_i64(cL) + D + 9
	cM = cL << 2
	gZ = gY
	g0 = gS
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = int64(*(*uint8)(unsafe.Add(a, uint32(cG))))
	g1 = j1<<(uint(cM)%64) | gZ
	g2 = g0 - 1
	if g2 != 0 {
		cG = cG + 1
		cM = cM + 4
		gZ = g1
		g0 = g2
		goto dl
	}
	g3 = g1
dm:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g3
	goto k
di:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto k
dj:
	U = D + 12
	V = 0
	gT = bj
	gU = bj
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(U-3))))
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(U-2))))
	gV = 4
	jZ = int64(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(U))))
	cK = jX<<(uint(V)%64) | gT | jY<<(uint(V+gV)%64) | jZ<<(uint(V+8)%64) | j0<<(uint(V+12)%64)
	gW = gU + gV
	gX = V + 16
	if gR<<2&8589934576 != gX {
		U = U + 4
		V = gX
		gT = cK
		gU = gW
		goto dn
	}
	if gS == 0 {
		g3 = cK
		goto dm
	}
	gY = cK
	cL = gW
	goto dk
V:
	m.StepsLeft = b - 1
	jO = Fn1063(m, 1, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = jO
	gO = v
	goto ad
X:
	base.MemoryCopy(m, cH, cI, av)
	goto Y
Z:
	base.MemoryFill(m, av+cH, int32(0), gN)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto ac
}
