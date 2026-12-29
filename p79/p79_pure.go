//go:build !arm64 && !amd64

package p79

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p78"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cd, ce, bz, g, A, fG, cf, cg, ch, ci, fH, cj, fI, al, bA, k int32
	var B, am, aN, aO, ck, bB, C, cl, cm, cn, co, cp, cq, cr, aP, cs int32
	var aQ, fJ, fK, ct, cu, cv, cw, cx, bC, h, D, fL, cy, cz, cA, cB int32
	var fM, cC, fN, an, bD, l, E, ao, aR, aS, cD, bE, F, cE, cF, cG int32
	var cH, cI, cJ, cK, aT, cL, aU, fO, fP, cM, cN, cO, cP, cQ, bF, i int32
	var G, fQ, cR, cS, cT, cU, fR, cV, fS, ap, bG, n, H, aq, aV, aW int32
	var cW, bH, I, cX, cY, cZ, c0, c1, c2, c3, aX, c4, aY, fT, fU, c5 int32
	var c6, c7, c8, c9, bI, j, J, fV, da, db, dc, dd, fW, de, fX, ar int32
	var bJ, o, K, as, aZ, a0, df, bK, L, dg, dh, di, dj, dk, dl, dm int32
	var a1, dn, a2, fY, fZ, do, dp, dq, dr, ds, bL, dt, N, c, O, f0 int32
	var du, dv, dw, dx, f1, dy, f2, at, bM, p, P, au, a3, a4, dz, bN int32
	var Q, dA, dB, dC, dD, dE, dF, dG, a5, dH, a6, f3, f4, bO, dI, dJ int32
	var f5, av, f6, bP, dK, dL, f7, dM, f8, aw, bQ, q, R, ax, a7, a8 int32
	var dN, bR, S, dO, dP, dQ, dR, dS, dT, dU, a9, dV, ba, f9, ga, dW int32
	var dX, dY, dZ, d0, bS, d1, T, d, U, gb, d2, d3, d4, d5, gc, d6 int32
	var gd, ay, bT, r, V, az, bb, bc, d7, bU, W, d8, d9, ea, eb, ec int32
	var ed, ee, bd, ef, be, ge, gf, bV, eg, eh, gg, aA, gh, bW, ei, ej int32
	var gi, ek, gj, aB, bX, s, X, aC, bf, bg, el, bY, Y, em, en, eo int32
	var ep, eq, er, es, bh, et, bi, gk, gl, eu, ev, ew, ex, ey, bZ, ez int32
	var Z, e, aa, gm, eA, eB, eC, eD, gn, eE, gp, aD, b0, t, ab, aE int32
	var bj, bk, eF, b1, ac, eG, eH, eI, eJ, eK, eL, eM, bl, eN, bm, gq int32
	var gr, b2, eO, eP, gs, aF, gt, b3, eQ, eR, gu, eS, gv, aG, b4, u int32
	var ad, aH, bn, bo, eT, b5, ae, eU, eV, eW, eX, eY, eZ, e0, bp, e1 int32
	var bq, gw, gx, e2, e3, e4, e5, e6, b6, e7, af, f, ag, gy, e8, e9 int32
	var fa, fb, gz, fc, gA, aI, b7, v, ah, aJ, br, bs, fd, b8, ai, fe int32
	var ff, fg, fh, fi, fj, fk, bt, fl, bu, gB, gC, b9, fm, fn, gD, aK int32
	var gE, ca, fo, fp, gF, fq, gG, aL, cb, w, aj, aM, bv, bw, fr, cc int32
	var ak, fs, ft, fu, fv, fw, fx, fy, bx, fz, by, gH, gI, fA, fB, fC int32
	var fD, fE, fF, y, z, x, gJ int32
	_, _, _, _, _, _, _, _, _, _, _, _ = fG, fL, fQ, fV, f0, f6, gb, gh, gm, gt, gy, gE
	if l2&1073741568 == 55552 {
		goto ax
	}
	ce = 120
	bz = l0 + ce
	g = l0 + 116
	A = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	fG = base.B2i32(10 < uint32(A))
	if 10 < uint32(A) {
		goto ay
	}
	cf = 196
az:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+cf)))
	if 10 < uint32(A) {
		goto aA
	}
	ch = 10
aB:
	if cg != ch {
		goto aC
	}
	fI = m.G0
	al = fI - 16
	m.G0 = al
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if 10 < uint32(k) {
		goto aD
	}
	B = k
aE:
	if B == -1 {
		goto X
	}
	if B != 0 {
		goto aF
	}
	am = 0
aG:
	if am == -1 {
		goto X
	}
	aN = am + 1
	if uint32(aN) < uint32(B) {
		goto aH
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	ck = 10
	if uint32(k) <= uint32(ck) {
		goto aI
	}
	bB = k
aJ:
	if 10 <= uint32(am) {
		goto aK
	}
	if 11 <= uint32(k) {
		goto aL
	}
z:
	m.G0 = al + 16
	fJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = bz
	cu = fJ
	cv = fK
aM:
	cw = cv + cu<<3
	*(*int32)(unsafe.Add(a, uint32(cw))) = l1
	y = cw
	z = l2
	x = ct
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	gJ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = gJ + 1
Y:
	m.StepsLeft = b
	return
Z:
	y = fE
	z = 55426
	x = fF
	goto a
aN:
	e6 = 196
	b6 = l0 + e6
	e7 = 120
	af = l0 + e7
	f = l0 + 116
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	gy = base.B2i32(10 < uint32(ag))
	if 10 < uint32(ag) {
		goto aO
	}
	e8 = e6
aP:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+e8)))
	if 10 < uint32(ag) {
		goto aQ
	}
	fa = 10
aR:
	if e9 != fa {
		goto aS
	}
	gA = m.G0
	aI = gA - 16
	m.G0 = aI
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if 10 < uint32(v) {
		goto aT
	}
	ah = v
aU:
	if ah == -1 {
		goto aa
	}
	if ah != 0 {
		goto aV
	}
	aJ = 0
aW:
	if aJ == -1 {
		goto aa
	}
	br = aJ + 1
	if uint32(br) < uint32(ah) {
		goto aX
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	fd = 10
	if uint32(v) <= uint32(fd) {
		goto aY
	}
	b8 = v
aZ:
	if 10 <= uint32(aJ) {
		goto a0
	}
	if 11 <= uint32(v) {
		goto a1
	}
A:
	m.G0 = aI + 16
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	gC = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = af
	fm = gB
	fn = gC
a2:
	*(*int64)(unsafe.Add(a, uint32(fn+fm<<3))) = 238050726645617
	gD = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = gD + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b6)))
	gE = base.B2i32(10 < uint32(aK))
	if 10 < uint32(aK) {
		goto a3
	}
	ca = b6
a4:
	fo = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 10 < uint32(aK) {
		goto a5
	}
	fp = 10
a6:
	if fo != fp {
		goto a7
	}
	gG = m.G0
	aL = gG - 16
	m.G0 = aL
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if 10 < uint32(w) {
		goto a8
	}
	aj = w
a9:
	if aj == -1 {
		goto ab
	}
	if aj != 0 {
		goto ba
	}
	aM = 0
bb:
	if aM == -1 {
		goto ab
	}
	bv = aM + 1
	if uint32(bv) < uint32(aj) {
		goto bc
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = 10
	if uint32(w) <= uint32(fr) {
		goto bd
	}
	cc = w
be:
	if 10 <= uint32(aM) {
		goto bf
	}
	if 11 <= uint32(w) {
		goto bg
	}
B:
	m.G0 = aL + 16
	gH = *(*int32)(unsafe.Add(a, uint32(af)))
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	fA = gH
	fB = af
	fC = gI
bh:
	fD = fC + fA<<3
	*(*int32)(unsafe.Add(a, uint32(fD))) = -2113925248
	fE = fD
	fF = fB
	goto Z
bi:
	ey = 196
	bZ = l0 + ey
	ez = 120
	Z = l0 + ez
	e = l0 + 116
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	gm = base.B2i32(10 < uint32(aa))
	if 10 < uint32(aa) {
		goto bj
	}
	eA = ey
bk:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+eA)))
	if 10 < uint32(aa) {
		goto bl
	}
	eC = 10
bm:
	if eB != eC {
		goto bn
	}
	gp = m.G0
	aD = gp - 16
	m.G0 = aD
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if 10 < uint32(t) {
		goto bo
	}
	ab = t
bp:
	if ab == -1 {
		goto ac
	}
	if ab != 0 {
		goto bq
	}
	aE = 0
br:
	if aE == -1 {
		goto ac
	}
	bj = aE + 1
	if uint32(bj) < uint32(ab) {
		goto bs
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = 10
	if uint32(t) <= uint32(eF) {
		goto bt
	}
	b1 = t
bu:
	if 10 <= uint32(aE) {
		goto bv
	}
	if 11 <= uint32(t) {
		goto bw
	}
C:
	m.G0 = aD + 16
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	gr = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = Z
	eO = gq
	eP = gr
bx:
	*(*int64)(unsafe.Add(a, uint32(eP+eO<<3))) = 238050726645617
	gs = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = gs + 1
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gt = base.B2i32(10 < uint32(aF))
	if 10 < uint32(aF) {
		goto by
	}
	b3 = bZ
bz:
	eQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 10 < uint32(aF) {
		goto bA
	}
	eR = 10
bB:
	if eQ != eR {
		goto bC
	}
	gv = m.G0
	aG = gv - 16
	m.G0 = aG
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if 10 < uint32(u) {
		goto bD
	}
	ad = u
bE:
	if ad == -1 {
		goto ad
	}
	if ad != 0 {
		goto bF
	}
	aH = 0
bG:
	if aH == -1 {
		goto ad
	}
	bn = aH + 1
	if uint32(bn) < uint32(ad) {
		goto bH
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	eT = 10
	if uint32(u) <= uint32(eT) {
		goto bI
	}
	b5 = u
bJ:
	if 10 <= uint32(aH) {
		goto bK
	}
	if 11 <= uint32(u) {
		goto bL
	}
D:
	m.G0 = aG + 16
	gw = *(*int32)(unsafe.Add(a, uint32(Z)))
	gx = *(*int32)(unsafe.Add(a, uint32(e)))
	e2 = gw
	e3 = Z
	e4 = gx
bM:
	e5 = e4 + e2<<3
	*(*int32)(unsafe.Add(a, uint32(e5))) = -2080370828
	y = e5
	z = 55428
	x = e3
	goto a
bN:
	d0 = 196
	bS = l0 + d0
	d1 = 120
	T = l0 + d1
	d = l0 + 116
	U = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	gb = base.B2i32(10 < uint32(U))
	if 10 < uint32(U) {
		goto bO
	}
	d2 = d0
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+d2)))
	if 10 < uint32(U) {
		goto bQ
	}
	d4 = 10
bR:
	if d3 != d4 {
		goto bS
	}
	gd = m.G0
	ay = gd - 16
	m.G0 = ay
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 10 < uint32(r) {
		goto bT
	}
	V = r
bU:
	if V == -1 {
		goto ae
	}
	if V != 0 {
		goto bV
	}
	az = 0
bW:
	if az == -1 {
		goto ae
	}
	bb = az + 1
	if uint32(bb) < uint32(V) {
		goto bX
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	d7 = 10
	if uint32(r) <= uint32(d7) {
		goto bY
	}
	bU = r
bZ:
	if 10 <= uint32(az) {
		goto b0
	}
	if 11 <= uint32(r) {
		goto b1
	}
E:
	m.G0 = ay + 16
	ge = *(*int32)(unsafe.Add(a, uint32(T)))
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = T
	eg = ge
	eh = gf
b2:
	*(*int64)(unsafe.Add(a, uint32(eh+eg<<3))) = 238050726645617
	gg = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = gg + 1
	aA = *(*int32)(unsafe.Add(a, uint32(bS)))
	gh = base.B2i32(10 < uint32(aA))
	if 10 < uint32(aA) {
		goto b3
	}
	bW = bS
b4:
	ei = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 10 < uint32(aA) {
		goto b5
	}
	ej = 10
b6:
	if ei != ej {
		goto b7
	}
	gj = m.G0
	aB = gj - 16
	m.G0 = aB
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 10 < uint32(s) {
		goto b8
	}
	X = s
b9:
	if X == -1 {
		goto af
	}
	if X != 0 {
		goto ca
	}
	aC = 0
cb:
	if aC == -1 {
		goto af
	}
	bf = aC + 1
	if uint32(bf) < uint32(X) {
		goto cc
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	el = 10
	if uint32(s) <= uint32(el) {
		goto cd
	}
	bY = s
ce:
	if 10 <= uint32(aC) {
		goto cf
	}
	if 11 <= uint32(s) {
		goto cg
	}
F:
	m.G0 = aB + 16
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	eu = gk
	ev = T
	ew = gl
ch:
	ex = ew + eu<<3
	*(*int32)(unsafe.Add(a, uint32(ex))) = -2113925262
	fE = ex
	fF = ev
	goto Z
ci:
	ds = 196
	bL = l0 + ds
	dt = 120
	N = l0 + dt
	c = l0 + 116
	O = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	f0 = base.B2i32(10 < uint32(O))
	if 10 < uint32(O) {
		goto cj
	}
	du = ds
ck:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+du)))
	if 10 < uint32(O) {
		goto cl
	}
	dw = 10
cm:
	if dv != dw {
		goto cn
	}
	f2 = m.G0
	at = f2 - 16
	m.G0 = at
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(p) {
		goto co
	}
	P = p
cp:
	if P == -1 {
		goto ag
	}
	if P != 0 {
		goto cq
	}
	au = 0
cr:
	if au == -1 {
		goto ag
	}
	a3 = au + 1
	if uint32(a3) < uint32(P) {
		goto cs
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = 10
	if uint32(p) <= uint32(dz) {
		goto ct
	}
	bN = p
cu:
	if 10 <= uint32(au) {
		goto cv
	}
	if 11 <= uint32(p) {
		goto cw
	}
G:
	m.G0 = at + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(N)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = N
	dI = f3
	dJ = f4
cx:
	*(*int64)(unsafe.Add(a, uint32(dJ+dI<<3))) = 238486212838152
	f5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = f5 + 1
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	f6 = base.B2i32(10 < uint32(av))
	if 10 < uint32(av) {
		goto cy
	}
	bP = bL
cz:
	dK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 10 < uint32(av) {
		goto cA
	}
	dL = 10
cB:
	if dK != dL {
		goto cC
	}
	f8 = m.G0
	aw = f8 - 16
	m.G0 = aw
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(q) {
		goto cD
	}
	R = q
cE:
	if R == -1 {
		goto ah
	}
	if R != 0 {
		goto cF
	}
	ax = 0
cG:
	if ax == -1 {
		goto ah
	}
	a7 = ax + 1
	if uint32(a7) < uint32(R) {
		goto cH
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = 10
	if uint32(q) <= uint32(dN) {
		goto cI
	}
	bR = q
cJ:
	if 10 <= uint32(ax) {
		goto cK
	}
	if 11 <= uint32(q) {
		goto cL
	}
H:
	m.G0 = aw + 16
	f9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = f9
	dX = N
	dY = ga
cM:
	dZ = dY + dW<<3
	*(*int32)(unsafe.Add(a, uint32(dZ))) = -436206847
	y = dZ
	z = 55526
	x = dX
	goto a
cN:
	c9 = 120
	bI = l0 + c9
	j = l0 + 116
	J = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	fV = base.B2i32(10 < uint32(J))
	if 10 < uint32(J) {
		goto cO
	}
	da = 196
cP:
	db = *(*int32)(unsafe.Add(a, uint32(l0+da)))
	if 10 < uint32(J) {
		goto cQ
	}
	dc = 10
cR:
	if db != dc {
		goto cS
	}
	fX = m.G0
	ar = fX - 16
	m.G0 = ar
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if 10 < uint32(o) {
		goto cT
	}
	K = o
cU:
	if K == -1 {
		goto ai
	}
	if K != 0 {
		goto cV
	}
	as = 0
cW:
	if as == -1 {
		goto ai
	}
	aZ = as + 1
	if uint32(aZ) < uint32(K) {
		goto cX
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	df = 10
	if uint32(o) <= uint32(df) {
		goto cY
	}
	bK = o
cZ:
	if 10 <= uint32(as) {
		goto c0
	}
	if 11 <= uint32(o) {
		goto c1
	}
I:
	m.G0 = ar + 16
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	fZ = *(*int32)(unsafe.Add(a, uint32(j)))
	do = fY
	dp = bI
	dq = fZ
c2:
	dr = dq + do<<3
	*(*int32)(unsafe.Add(a, uint32(dr))) = -436206829
	y = dr
	z = 55526
	x = dp
	goto a
c3:
	cQ = 120
	bF = l0 + cQ
	i = l0 + 116
	G = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	fQ = base.B2i32(10 < uint32(G))
	if 10 < uint32(G) {
		goto c4
	}
	cR = 196
c5:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+cR)))
	if 10 < uint32(G) {
		goto c6
	}
	cT = 10
c7:
	if cS != cT {
		goto c8
	}
	fS = m.G0
	ap = fS - 16
	m.G0 = ap
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if 10 < uint32(n) {
		goto c9
	}
	H = n
da:
	if H == -1 {
		goto aj
	}
	if H != 0 {
		goto db
	}
	aq = 0
dc:
	if aq == -1 {
		goto aj
	}
	aV = aq + 1
	if uint32(aV) < uint32(H) {
		goto dd
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = 10
	if uint32(n) <= uint32(cW) {
		goto de
	}
	bH = n
df:
	if 10 <= uint32(aq) {
		goto dg
	}
	if 11 <= uint32(n) {
		goto dh
	}
J:
	m.G0 = ap + 16
	fT = *(*int32)(unsafe.Add(a, uint32(bF)))
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	c5 = fT
	c6 = bF
	c7 = fU
di:
	c8 = c7 + c5<<3
	*(*int32)(unsafe.Add(a, uint32(c8))) = -436206847
	y = c8
	z = 55526
	x = c6
	goto a
dj:
	cx = 120
	bC = l0 + cx
	h = l0 + 116
	D = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	fL = base.B2i32(10 < uint32(D))
	if 10 < uint32(D) {
		goto dk
	}
	cy = 196
dl:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+cy)))
	if 10 < uint32(D) {
		goto dm
	}
	cA = 10
dn:
	if cz != cA {
		goto do
	}
	fN = m.G0
	an = fN - 16
	m.G0 = an
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if 10 < uint32(l) {
		goto dp
	}
	E = l
dq:
	if E == -1 {
		goto ak
	}
	if E != 0 {
		goto dr
	}
	ao = 0
ds:
	if ao == -1 {
		goto ak
	}
	aR = ao + 1
	if uint32(aR) < uint32(E) {
		goto dt
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	cD = 10
	if uint32(l) <= uint32(cD) {
		goto du
	}
	bE = l
dv:
	if 10 <= uint32(ao) {
		goto dw
	}
	if 11 <= uint32(l) {
		goto dx
	}
K:
	m.G0 = an + 16
	fO = *(*int32)(unsafe.Add(a, uint32(bC)))
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	cM = fO
	cN = bC
	cO = fP
dy:
	cP = cO + cM<<3
	*(*int32)(unsafe.Add(a, uint32(cP))) = -436206848
	y = cP
	z = 55526
	x = cN
	goto a
ax:
	cd = l1 & 16777215
	switch cd - 832 {
	case 0:
		goto dj
	case 1:
		goto c3
	case 2:
		goto Y
	case 3:
		goto cN
	case 4:
		goto ci
	default:
	}
	switch cd - 3955 {
	case 0:
		goto bN
	default:
		goto Y
	case 2:
		goto bi
	case 14:
		goto aN
	}
ay:
	cf = ce
	goto az
aA:
	ch = A
	goto aB
aC:
	if 10 < uint32(A) {
		goto dz
	}
	ci = l0 + 196
dA:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(A) {
		goto dB
	}
	cj = g
dC:
	ct = ci
	cu = cg
	cv = cj
	goto aM
dz:
	ci = bz
	goto dA
dB:
	cj = fH
	goto dC
b:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	goto z
al:
	cs = k << 3
	if cs == 0 {
		aQ = aP
		goto b
	}
	base.MemoryCopy(m, aP, g, cs)
	aQ = aP
	goto b
aL:
	cq = bA << 3
	if cq != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = bA
	cr = bB << 3
	if base.B2i32(536870911 < uint32(k))|base.B2i32(2147483645 <= uint32(cr)) == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, al+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	B = bA
	goto aE
aF:
	am = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(B)) % 32))
	goto aG
aI:
	bB = ck
	goto aJ
aK:
	if k == aN {
		goto z
	}
	if 536870910 < uint32(am) {
		goto L
	}
	C = aN << 3
	if 2147483644 < uint32(C) {
		goto L
	}
	if uint32(k) < 11 {
		goto dG
	}
	if 536870911 < uint32(k) {
		goto L
	}
	if uint32(bB<<3) < 2147483645 {
		goto dH
	}
L:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	m.StepsLeft = b - 1
	cp = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		aP = cp
		goto al
	}
	goto c
dH:
	if C == 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	co = Fn1064(m, aO, C)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		goto c
	}
	aQ = co
	goto b
dG:
	if C == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	cl = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto c
	}
	aP = cl
	goto al
dJ:
	cm = 0
	m.StepsLeft = b - 1
	cn = Fn10868(m, 4, cm)
	a = m.M
	b = m.StepsLeft
	if cn == cm {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = cn
	goto b
dD:
	base.MemoryCopy(m, g, aO, cq)
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto z
dk:
	cy = cx
	goto dl
dm:
	cA = D
	goto dn
do:
	if 10 < uint32(D) {
		goto dK
	}
	cB = l0 + 196
dL:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(D) {
		goto dM
	}
	cC = h
dN:
	cM = cz
	cN = cB
	cO = cC
	goto dy
dK:
	cB = bC
	goto dL
dM:
	cC = fM
	goto dN
d:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	goto K
am:
	cL = l << 3
	if cL == 0 {
		aU = aT
		goto d
	}
	base.MemoryCopy(m, aT, h, cL)
	aU = aT
	goto d
dx:
	cJ = bD << 3
	if cJ != 0 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = bD
	cK = bE << 3
	if base.B2i32(536870911 < uint32(l))|base.B2i32(2147483645 <= uint32(cK)) == 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, an+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	E = bD
	goto dq
dr:
	ao = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(E)) % 32))
	goto ds
du:
	bE = cD
	goto dv
dw:
	if l == aR {
		goto K
	}
	if 536870910 < uint32(ao) {
		goto M
	}
	F = aR << 3
	if 2147483644 < uint32(F) {
		goto M
	}
	if uint32(l) < 11 {
		goto dR
	}
	if 536870911 < uint32(l) {
		goto M
	}
	if uint32(bE<<3) < 2147483645 {
		goto dS
	}
M:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn193(m, 4, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	m.StepsLeft = b - 1
	cI = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		aT = cI
		goto am
	}
	goto e
dS:
	if F == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	cH = Fn1064(m, aS, F)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto e
	}
	aU = cH
	goto d
dR:
	if F == 0 {
		goto dT
	}
	m.StepsLeft = b - 1
	cE = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto e
	}
	aT = cE
	goto am
dU:
	cF = 0
	m.StepsLeft = b - 1
	cG = Fn10868(m, 4, cF)
	a = m.M
	b = m.StepsLeft
	if cG == cF {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	aU = cG
	goto d
dO:
	base.MemoryCopy(m, h, aS, cJ)
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto K
c4:
	cR = cQ
	goto c5
c6:
	cT = G
	goto c7
c8:
	if 10 < uint32(G) {
		goto dV
	}
	cU = l0 + 196
dW:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(G) {
		goto dX
	}
	cV = i
dY:
	c5 = cS
	c6 = cU
	c7 = cV
	goto di
dV:
	cU = bF
	goto dW
dX:
	cV = fR
	goto dY
f:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	goto J
an:
	c4 = n << 3
	if c4 == 0 {
		aY = aX
		goto f
	}
	base.MemoryCopy(m, aX, i, c4)
	aY = aX
	goto f
dh:
	c2 = bG << 3
	if c2 != 0 {
		goto dZ
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = bG
	c3 = bH << 3
	if base.B2i32(536870911 < uint32(n))|base.B2i32(2147483645 <= uint32(c3)) == 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ap+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	H = bG
	goto da
db:
	aq = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(H)) % 32))
	goto dc
de:
	bH = cW
	goto df
dg:
	if n == aV {
		goto J
	}
	if 536870910 < uint32(aq) {
		goto N
	}
	I = aV << 3
	if 2147483644 < uint32(I) {
		goto N
	}
	if uint32(n) < 11 {
		goto d2
	}
	if 536870911 < uint32(n) {
		goto N
	}
	if uint32(bH<<3) < 2147483645 {
		goto d3
	}
N:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn193(m, 4, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	m.StepsLeft = b - 1
	c1 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		aX = c1
		goto an
	}
	goto g
d3:
	if I == 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	c0 = Fn1064(m, aW, I)
	a = m.M
	b = m.StepsLeft
	if c0 == 0 {
		goto g
	}
	aY = c0
	goto f
d2:
	if I == 0 {
		goto d4
	}
	m.StepsLeft = b - 1
	cX = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto g
	}
	aX = cX
	goto an
d5:
	cY = 0
	m.StepsLeft = b - 1
	cZ = Fn10868(m, 4, cY)
	a = m.M
	b = m.StepsLeft
	if cZ == cY {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	aY = cZ
	goto f
dZ:
	base.MemoryCopy(m, i, aW, c2)
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto J
cO:
	da = c9
	goto cP
cQ:
	dc = J
	goto cR
cS:
	if 10 < uint32(J) {
		goto d6
	}
	dd = l0 + 196
d7:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(J) {
		goto d8
	}
	de = j
d9:
	do = db
	dp = dd
	dq = de
	goto c2
d6:
	dd = bI
	goto d7
d8:
	de = fW
	goto d9
h:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	goto I
ao:
	dn = o << 3
	if dn == 0 {
		a2 = a1
		goto h
	}
	base.MemoryCopy(m, a1, j, dn)
	a2 = a1
	goto h
c1:
	dl = bJ << 3
	if dl != 0 {
		goto ea
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = bJ
	dm = bK << 3
	if base.B2i32(536870911 < uint32(o))|base.B2i32(2147483645 <= uint32(dm)) == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ar+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	K = bJ
	goto cU
cV:
	as = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(K)) % 32))
	goto cW
cY:
	bK = df
	goto cZ
c0:
	if o == aZ {
		goto I
	}
	if 536870910 < uint32(as) {
		goto O
	}
	L = aZ << 3
	if 2147483644 < uint32(L) {
		goto O
	}
	if uint32(o) < 11 {
		goto ed
	}
	if 536870911 < uint32(o) {
		goto O
	}
	if uint32(bK<<3) < 2147483645 {
		goto ee
	}
O:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn193(m, 4, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	m.StepsLeft = b - 1
	dk = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		a1 = dk
		goto ao
	}
	goto i
ee:
	if L == 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	dj = Fn1064(m, a0, L)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		goto i
	}
	a2 = dj
	goto h
ed:
	if L == 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	dg = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		goto i
	}
	a1 = dg
	goto ao
eg:
	dh = 0
	m.StepsLeft = b - 1
	di = Fn10868(m, 4, dh)
	a = m.M
	b = m.StepsLeft
	if di == dh {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	a2 = di
	goto h
ea:
	base.MemoryCopy(m, j, a0, dl)
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto I
cj:
	du = dt
	goto ck
cl:
	dw = O
	goto cm
cn:
	if 10 < uint32(O) {
		goto eh
	}
	dx = bL
ei:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(O) {
		goto ej
	}
	dy = c
ek:
	bO = dx
	dI = dv
	dJ = dy
	goto cx
eh:
	dx = N
	goto ei
ej:
	dy = f1
	goto ek
j:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	goto G
ap:
	dH = p << 3
	if dH == 0 {
		a6 = a5
		goto j
	}
	base.MemoryCopy(m, a5, c, dH)
	a6 = a5
	goto j
cw:
	dF = bM << 3
	if dF != 0 {
		goto el
	}
em:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bM
	dG = bN << 3
	if base.B2i32(536870911 < uint32(p))|base.B2i32(2147483645 <= uint32(dG)) == 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, at+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	P = bM
	goto cp
cq:
	au = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(P)) % 32))
	goto cr
ct:
	bN = dz
	goto cu
cv:
	if p == a3 {
		goto G
	}
	if 536870910 < uint32(au) {
		goto P
	}
	Q = a3 << 3
	if 2147483644 < uint32(Q) {
		goto P
	}
	if uint32(p) < 11 {
		goto eo
	}
	if 536870911 < uint32(p) {
		goto P
	}
	if uint32(bN<<3) < 2147483645 {
		goto ep
	}
P:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn193(m, 4, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	m.StepsLeft = b - 1
	dE = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		a5 = dE
		goto ap
	}
	goto k
ep:
	if Q == 0 {
		goto er
	}
	m.StepsLeft = b - 1
	dD = Fn1064(m, a4, Q)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto k
	}
	a6 = dD
	goto j
eo:
	if Q == 0 {
		goto eq
	}
	m.StepsLeft = b - 1
	dA = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		goto k
	}
	a5 = dA
	goto ap
er:
	dB = 0
	m.StepsLeft = b - 1
	dC = Fn10868(m, 4, dB)
	a = m.M
	b = m.StepsLeft
	if dC == dB {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = dC
	goto j
el:
	base.MemoryCopy(m, c, a4, dF)
	goto em
en:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto G
cy:
	bP = N
	goto cz
cA:
	dL = av
	goto cB
cC:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(av) {
		goto es
	}
	dM = c
et:
	dW = dK
	dX = bP
	dY = dM
	goto cM
es:
	dM = f7
	goto et
l:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	goto H
aq:
	dV = q << 3
	if dV == 0 {
		ba = a9
		goto l
	}
	base.MemoryCopy(m, a9, c, dV)
	ba = a9
	goto l
cL:
	dT = bQ << 3
	if dT != 0 {
		goto eu
	}
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bQ
	dU = bR << 3
	if base.B2i32(536870911 < uint32(q))|base.B2i32(2147483645 <= uint32(dU)) == 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, aw+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	R = bQ
	goto cE
cF:
	ax = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(R)) % 32))
	goto cG
cI:
	bR = dN
	goto cJ
cK:
	if q == a7 {
		goto H
	}
	if 536870910 < uint32(ax) {
		goto Q
	}
	S = a7 << 3
	if 2147483644 < uint32(S) {
		goto Q
	}
	if uint32(q) < 11 {
		goto ex
	}
	if 536870911 < uint32(q) {
		goto Q
	}
	if uint32(bR<<3) < 2147483645 {
		goto ey
	}
Q:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn193(m, 4, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	m.StepsLeft = b - 1
	dS = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		a9 = dS
		goto aq
	}
	goto m
ey:
	if S == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	dR = Fn1064(m, a8, S)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto m
	}
	ba = dR
	goto l
ex:
	if S == 0 {
		goto ez
	}
	m.StepsLeft = b - 1
	dO = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		goto m
	}
	a9 = dO
	goto aq
eA:
	dP = 0
	m.StepsLeft = b - 1
	dQ = Fn10868(m, 4, dP)
	a = m.M
	b = m.StepsLeft
	if dQ == dP {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	ba = dQ
	goto l
eu:
	base.MemoryCopy(m, c, a8, dT)
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto H
bO:
	d2 = d1
	goto bP
bQ:
	d4 = U
	goto bR
bS:
	if 10 < uint32(U) {
		goto eB
	}
	d5 = bS
eC:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(U) {
		goto eD
	}
	d6 = d
eE:
	bV = d5
	eg = d3
	eh = d6
	goto b2
eB:
	d5 = T
	goto eC
eD:
	d6 = gc
	goto eE
n:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	goto E
ar:
	ef = r << 3
	if ef == 0 {
		be = bd
		goto n
	}
	base.MemoryCopy(m, bd, d, ef)
	be = bd
	goto n
b1:
	ed = bT << 3
	if ed != 0 {
		goto eF
	}
eG:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bT
	ee = bU << 3
	if base.B2i32(536870911 < uint32(r))|base.B2i32(2147483645 <= uint32(ee)) == 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ay+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	V = bT
	goto bU
bV:
	az = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(V)) % 32))
	goto bW
bY:
	bU = d7
	goto bZ
b0:
	if r == bb {
		goto E
	}
	if 536870910 < uint32(az) {
		goto R
	}
	W = bb << 3
	if 2147483644 < uint32(W) {
		goto R
	}
	if uint32(r) < 11 {
		goto eI
	}
	if 536870911 < uint32(r) {
		goto R
	}
	if uint32(bU<<3) < 2147483645 {
		goto eJ
	}
R:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn193(m, 4, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	ec = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		bd = ec
		goto ar
	}
	goto o
eJ:
	if W == 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	eb = Fn1064(m, bc, W)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto o
	}
	be = eb
	goto n
eI:
	if W == 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	d8 = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		goto o
	}
	bd = d8
	goto ar
eL:
	d9 = 0
	m.StepsLeft = b - 1
	ea = Fn10868(m, 4, d9)
	a = m.M
	b = m.StepsLeft
	if ea == d9 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	be = ea
	goto n
eF:
	base.MemoryCopy(m, d, bc, ed)
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto E
b3:
	bW = T
	goto b4
b5:
	ej = aA
	goto b6
b7:
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 10 < uint32(aA) {
		goto eM
	}
	ek = d
eN:
	eu = ei
	ev = bW
	ew = ek
	goto ch
eM:
	ek = gi
	goto eN
p:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	goto F
as:
	et = s << 3
	if et == 0 {
		bi = bh
		goto p
	}
	base.MemoryCopy(m, bh, d, et)
	bi = bh
	goto p
cg:
	er = bX << 3
	if er != 0 {
		goto eO
	}
eP:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bX
	es = bY << 3
	if base.B2i32(536870911 < uint32(s))|base.B2i32(2147483645 <= uint32(es)) == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, aB+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	X = bX
	goto b9
ca:
	aC = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(X)) % 32))
	goto cb
cd:
	bY = el
	goto ce
cf:
	if s == bf {
		goto F
	}
	if 536870910 < uint32(aC) {
		goto S
	}
	Y = bf << 3
	if 2147483644 < uint32(Y) {
		goto S
	}
	if uint32(s) < 11 {
		goto eR
	}
	if 536870911 < uint32(s) {
		goto S
	}
	if uint32(bY<<3) < 2147483645 {
		goto eS
	}
S:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn193(m, 4, Y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.StepsLeft = b - 1
	eq = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if eq != 0 {
		bh = eq
		goto as
	}
	goto q
eS:
	if Y == 0 {
		goto eU
	}
	m.StepsLeft = b - 1
	ep = Fn1064(m, bg, Y)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto q
	}
	bi = ep
	goto p
eR:
	if Y == 0 {
		goto eT
	}
	m.StepsLeft = b - 1
	em = Fn1061(m, Y)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto q
	}
	bh = em
	goto as
eU:
	en = 0
	m.StepsLeft = b - 1
	eo = Fn10868(m, 4, en)
	a = m.M
	b = m.StepsLeft
	if eo == en {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = eo
	goto p
eO:
	base.MemoryCopy(m, d, bg, er)
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto F
bj:
	eA = ez
	goto bk
bl:
	eC = aa
	goto bm
bn:
	if 10 < uint32(aa) {
		goto eV
	}
	eD = bZ
eW:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(aa) {
		goto eX
	}
	eE = e
eY:
	b2 = eD
	eO = eB
	eP = eE
	goto bx
eV:
	eD = Z
	goto eW
eX:
	eE = gn
	goto eY
r:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	goto C
at:
	eN = t << 3
	if eN == 0 {
		bm = bl
		goto r
	}
	base.MemoryCopy(m, bl, e, eN)
	bm = bl
	goto r
bw:
	eL = b0 << 3
	if eL != 0 {
		goto eZ
	}
e0:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = b0
	eM = b1 << 3
	if base.B2i32(536870911 < uint32(t))|base.B2i32(2147483645 <= uint32(eM)) == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, aD+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ab = b0
	goto bp
bq:
	aE = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ab)) % 32))
	goto br
bt:
	b1 = eF
	goto bu
bv:
	if t == bj {
		goto C
	}
	if 536870910 < uint32(aE) {
		goto T
	}
	ac = bj << 3
	if 2147483644 < uint32(ac) {
		goto T
	}
	if uint32(t) < 11 {
		goto e2
	}
	if 536870911 < uint32(t) {
		goto T
	}
	if uint32(b1<<3) < 2147483645 {
		goto e3
	}
T:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn193(m, 4, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.StepsLeft = b - 1
	eK = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		bl = eK
		goto at
	}
	goto s
e3:
	if ac == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	eJ = Fn1064(m, bk, ac)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto s
	}
	bm = eJ
	goto r
e2:
	if ac == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	eG = Fn1061(m, ac)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto s
	}
	bl = eG
	goto at
e5:
	eH = 0
	m.StepsLeft = b - 1
	eI = Fn10868(m, 4, eH)
	a = m.M
	b = m.StepsLeft
	if eI == eH {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = eI
	goto r
eZ:
	base.MemoryCopy(m, e, bk, eL)
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto C
by:
	b3 = Z
	goto bz
bA:
	eR = aF
	goto bB
bC:
	gu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 10 < uint32(aF) {
		goto e6
	}
	eS = e
e7:
	e2 = eQ
	e3 = b3
	e4 = eS
	goto bM
e6:
	eS = gu
	goto e7
t:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	goto D
au:
	e1 = u << 3
	if e1 == 0 {
		bq = bp
		goto t
	}
	base.MemoryCopy(m, bp, e, e1)
	bq = bp
	goto t
bL:
	eZ = b4 << 3
	if eZ != 0 {
		goto e8
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = b4
	e0 = b5 << 3
	if base.B2i32(536870911 < uint32(u))|base.B2i32(2147483645 <= uint32(e0)) == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = e0
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, aG+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	ad = b4
	goto bE
bF:
	aH = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ad)) % 32))
	goto bG
bI:
	b5 = eT
	goto bJ
bK:
	if u == bn {
		goto D
	}
	if 536870910 < uint32(aH) {
		goto U
	}
	ae = bn << 3
	if 2147483644 < uint32(ae) {
		goto U
	}
	if uint32(u) < 11 {
		goto fb
	}
	if 536870911 < uint32(u) {
		goto U
	}
	if uint32(b5<<3) < 2147483645 {
		goto fc
	}
U:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn193(m, 4, ae)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	m.StepsLeft = b - 1
	eY = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		bp = eY
		goto au
	}
	goto u
fc:
	if ae == 0 {
		goto fe
	}
	m.StepsLeft = b - 1
	eX = Fn1064(m, bo, ae)
	a = m.M
	b = m.StepsLeft
	if eX == 0 {
		goto u
	}
	bq = eX
	goto t
fb:
	if ae == 0 {
		goto fd
	}
	m.StepsLeft = b - 1
	eU = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	if eU == 0 {
		goto u
	}
	bp = eU
	goto au
fe:
	eV = 0
	m.StepsLeft = b - 1
	eW = Fn10868(m, 4, eV)
	a = m.M
	b = m.StepsLeft
	if eW == eV {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = eW
	goto t
e8:
	base.MemoryCopy(m, e, bo, eZ)
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto D
aO:
	e8 = e7
	goto aP
aQ:
	fa = ag
	goto aR
aS:
	if 10 < uint32(ag) {
		goto ff
	}
	fb = b6
fg:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(ag) {
		goto fh
	}
	fc = f
fi:
	b9 = fb
	fm = e9
	fn = fc
	goto a2
ff:
	fb = af
	goto fg
fh:
	fc = gz
	goto fi
v:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	goto A
av:
	fl = v << 3
	if fl == 0 {
		bu = bt
		goto v
	}
	base.MemoryCopy(m, bt, f, fl)
	bu = bt
	goto v
a1:
	fj = b7 << 3
	if fj != 0 {
		goto fj
	}
fk:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = b7
	fk = b8 << 3
	if base.B2i32(536870911 < uint32(v))|base.B2i32(2147483645 <= uint32(fk)) == 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, aI+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ah = b7
	goto aU
aV:
	aJ = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ah)) % 32))
	goto aW
aY:
	b8 = fd
	goto aZ
a0:
	if v == br {
		goto A
	}
	if 536870910 < uint32(aJ) {
		goto V
	}
	ai = br << 3
	if 2147483644 < uint32(ai) {
		goto V
	}
	if uint32(v) < 11 {
		goto fm
	}
	if 536870911 < uint32(v) {
		goto V
	}
	if uint32(b8<<3) < 2147483645 {
		goto fn
	}
V:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn193(m, 4, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	m.StepsLeft = b - 1
	fi = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if fi != 0 {
		bt = fi
		goto av
	}
	goto w
fn:
	if ai == 0 {
		goto fp
	}
	m.StepsLeft = b - 1
	fh = Fn1064(m, bs, ai)
	a = m.M
	b = m.StepsLeft
	if fh == 0 {
		goto w
	}
	bu = fh
	goto v
fm:
	if ai == 0 {
		goto fo
	}
	m.StepsLeft = b - 1
	fe = Fn1061(m, ai)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto w
	}
	bt = fe
	goto av
fp:
	ff = 0
	m.StepsLeft = b - 1
	fg = Fn10868(m, 4, ff)
	a = m.M
	b = m.StepsLeft
	if fg == ff {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = fg
	goto v
fj:
	base.MemoryCopy(m, f, bs, fj)
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto A
a3:
	ca = af
	goto a4
a5:
	fp = aK
	goto a6
a7:
	gF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(aK) {
		goto fq
	}
	fq = f
fr:
	fA = fo
	fB = ca
	fC = fq
	goto bh
fq:
	fq = gF
	goto fr
x:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	goto B
aw:
	fz = w << 3
	if fz == 0 {
		by = bx
		goto x
	}
	base.MemoryCopy(m, bx, f, fz)
	by = bx
	goto x
bg:
	fx = cb << 3
	if fx != 0 {
		goto fs
	}
ft:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = cb
	fy = cc << 3
	if base.B2i32(536870911 < uint32(w))|base.B2i32(2147483645 <= uint32(fy)) == 0 {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, aL+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aj = cb
	goto a9
ba:
	aM = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(aj)) % 32))
	goto bb
bd:
	cc = fr
	goto be
bf:
	if w == bv {
		goto B
	}
	if 536870910 < uint32(aM) {
		goto W
	}
	ak = bv << 3
	if 2147483644 < uint32(ak) {
		goto W
	}
	if uint32(w) < 11 {
		goto fv
	}
	if 536870911 < uint32(w) {
		goto W
	}
	if uint32(cc<<3) < 2147483645 {
		goto fw
	}
W:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn193(m, 4, ak)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	m.StepsLeft = b - 1
	fw = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if fw != 0 {
		bx = fw
		goto aw
	}
	goto y
fw:
	if ak == 0 {
		goto fy
	}
	m.StepsLeft = b - 1
	fv = Fn1064(m, bw, ak)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		goto y
	}
	by = fv
	goto x
fv:
	if ak == 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	fs = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto y
	}
	bx = fs
	goto aw
fy:
	ft = 0
	m.StepsLeft = b - 1
	fu = Fn10868(m, 4, ft)
	a = m.M
	b = m.StepsLeft
	if fu == ft {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	by = fu
	goto x
fs:
	base.MemoryCopy(m, f, bw, fx)
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bD, dt, d, bE, I, J, q, bF, bG, am, du, r, bH, K, s, dv int32
	var dw, bI, t, dx, dy, e, dz, L, dA, dB, dC, an, N, k, dD, ao int32
	var bJ, bK, dE, bL, g, bM, O, ap, aq, ar, bN, bO, bP, as, bQ, P int32
	var Q, bR, bS, y, bT, z, at, au, av, bU, bV, bW, aw, bX, R, bY int32
	var ax, bZ, b0, b1, l, ay, S, T, az, aA, aB, b2, b3, b4, aC, b5 int32
	var U, aD, b6, b7, b8, b9, h, A, u, V, aE, aF, aG, ca, cb, cc int32
	var aH, cd, W, ce, aI, cf, cg, ch, n, aJ, X, Y, aK, aL, aM, ci int32
	var cj, ck, aN, cl, Z, aO, cm, cn, co, cp, i, B, v, aa, aP, aQ int32
	var aR, cq, cr, cs, aS, ct, ab, cu, aT, cv, cw, cx, o, aU, ac, ad int32
	var aV, aW, aX, cy, cz, cA, aY, cB, ae, aZ, cC, cD, cE, cF, c, C int32
	var p, cG, af, a0, a1, a2, cH, cI, cJ, a3, cK, D, cL, a4, a5, cM int32
	var cN, a6, a7, a8, cO, cP, cQ, a9, cR, E, dF, cS, ba, bb, cT, cU int32
	var cV, cW, bc, bd, be, cX, cY, cZ, bf, c0, F, dG, c1, bg, bh, c2 int32
	var w, ag, dH, ah, bi, bj, bk, c3, c4, c5, bl, c6, ai, aj, bm, c7 int32
	var c8, bn, c9, bo, bp, bq, da, db, dc, br, dd, G, dI, de, bs, bt int32
	var df, x, ak, bu, bv, bw, dg, dh, di, bx, dj, al, by, bz, dk, dl int32
	var f, j, dm, dn, do, bA, bB, dJ, dK, H, dp, dq, dL, dr, bC, dM int32
	var dN, ds, dO, dP int32
	var dQ, dR int64
	_ = dH
	bD = 0
	dt = m.G0
	d = dt - 16
	m.G0 = d
	bE = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bE == bD {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	J = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if J == 0 {
		goto b
	}
	q = 3
	bF = 2
	bG = J << 1
	am = 4
	du = *(*int32)(unsafe.Add(b, uint32(l2)+3))
	r = am - int32(uint32(base.I32_clz(du))>>(uint(q)%32))
	bH = 8
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)+18))
	K = bH - int32(uint32(base.I32_wrap_i64(base.I64_clz(dQ)))>>(uint(q)%32))
	dR = *(*int64)(unsafe.Add(b, uint32(l2)+10))
	s = bH - int32(uint32(base.I32_wrap_i64(base.I64_clz(dR)))>>(uint(q)%32))
	dv = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+7)))
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(l2+9))))
	bI = 16
	t = am - int32(uint32(base.I32_clz(dv|dw<<(uint(bI)%32)))>>(uint(q)%32))
	dx = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(l2+bF))))
	e = am - int32(uint32(base.I32_clz(dx|dy<<(uint(bI)%32)))>>(uint(q)%32))
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+3)))
	L = 128
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+7)))
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+10)))
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+18)))
	an = J
	N = bD
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(uint32(an-N)>>1) + N
	if k != 0 {
		goto t
	}
	ao = 0
u:
	bJ = ao + (I + bG)
	bK = k + 1
	if J != bK {
		goto v
	}
	bL = bE - bG
w:
	g = bL - ao
	bM = base.B2i32(uint32(e) < uint32(g))
	if uint32(e) < uint32(g) {
		goto x
	}
	O = g
y:
	ap = 0
	if O == ap {
		P = ap
		goto c
	}
	aq = bJ
	ar = l2
	bN = O
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bO == bP {
		goto A
	}
	P = bO - bP
c:
	if P != 0 {
		goto B
	}
	Q = O - e
C:
	bR = 0
	bS = base.B2i32(bR < Q) - base.B2i32(Q < bR)
	if uint32(g) < uint32(e) {
		goto D
	}
	y = bJ + e
E:
	bT = g - e
	if uint32(bT) <= uint32(g) {
		goto F
	}
	z = 0
G:
	if dz == L {
		h = z
		A = bS
		u = y
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 45
	if Q == 0 {
		goto H
	}
	l = z
	ay = bS
	S = y
I:
	if ay != 0 {
		h = l
		A = ay
		u = S
		goto d
	}
	if uint32(r) < uint32(l) {
		goto J
	}
	T = l
K:
	az = 0
	if T == az {
		U = az
		goto e
	}
	aA = S
	aB = l2 + q
	b2 = T
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if b3 == b4 {
		goto M
	}
	U = b3 - b4
e:
	if U != 0 {
		goto N
	}
	aD = T - r
O:
	b6 = 0
	if uint32(l) < uint32(r) {
		goto P
	}
	b7 = S + r
Q:
	b8 = l - r
	if uint32(b8) <= uint32(l) {
		goto R
	}
	b9 = 0
S:
	h = b9
	A = base.B2i32(b6 < aD) - base.B2i32(aD < b6)
	u = b7
d:
	if dA == L {
		i = h
		B = A
		v = u
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 45
	if A == 0 {
		goto T
	}
	n = h
	aJ = A
	X = u
U:
	if aJ != 0 {
		i = n
		B = aJ
		v = X
		goto f
	}
	if uint32(t) < uint32(n) {
		goto V
	}
	Y = n
W:
	aK = 0
	if Y == aK {
		Z = aK
		goto g
	}
	aL = X
	aM = l2 + 7
	ci = Y
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cj == ck {
		goto Y
	}
	Z = cj - ck
g:
	if Z != 0 {
		goto Z
	}
	aO = Y - t
aa:
	cm = 0
	if uint32(n) < uint32(t) {
		goto ab
	}
	cn = X + t
ac:
	co = n - t
	if uint32(co) <= uint32(n) {
		goto ad
	}
	cp = 0
ae:
	i = cp
	B = base.B2i32(cm < aO) - base.B2i32(aO < cm)
	v = cn
f:
	if dB == L {
		c = i
		C = B
		p = v
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 45
	if B == 0 {
		goto af
	}
	o = i
	aU = B
	ac = v
ag:
	if aU != 0 {
		c = o
		C = aU
		p = ac
		goto h
	}
	if uint32(s) < uint32(o) {
		goto ah
	}
	ad = o
ai:
	aV = 0
	if ad == aV {
		ae = aV
		goto i
	}
	aW = ac
	aX = l2 + 10
	cy = ad
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if cz == cA {
		goto ak
	}
	ae = cz - cA
i:
	if ae != 0 {
		goto al
	}
	aZ = ad - s
am:
	cC = 0
	if uint32(o) < uint32(s) {
		goto an
	}
	cD = ac + s
ao:
	cE = o - s
	if uint32(cE) <= uint32(o) {
		goto ap
	}
	cF = 0
aq:
	c = cF
	C = base.B2i32(cC < aZ) - base.B2i32(aZ < cC)
	p = cD
h:
	if dC == L {
		f = C
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 45
	if C == 0 {
		goto ar
	}
	f = C
	j = c
a:
	dm = 0 - f
	if j != 0 {
		goto as
	}
	dn = dm
at:
	if f != 0 {
		goto au
	}
	do = dn
av:
	switch do & 255 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	bA = k
	bB = N
ay:
	if uint32(bB) < uint32(bA) {
		an = bA
		N = bB
		goto s
	}
b:
	dP = 128
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(dP)
az:
	m.G0 = d + 16
	m.StepsLeft = a
	return
aw:
	dJ = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if uint32(dJ) <= uint32(k) {
		goto b
	}
	dK = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	H = dK + k*12
	dp = int32(*(*uint16)(unsafe.Add(b, uint32(H))))
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(dp)
	dq = 2
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(H+dq))))
	*(*uint8)(unsafe.Add(b, uint32(l0+dq))) = uint8(dL)
	dr = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if dr&1 != 0 {
		goto aA
	}
	bC = 128
aB:
	*(*uint16)(unsafe.Add(b, uint32(l0)+7)) = uint16(bC)
	dM = *(*int32)(unsafe.Add(b, uint32(H)+4))
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(H)+3)))
	if dN&1 != 0 {
		goto aC
	}
	ds = 128
aD:
	*(*int32)(unsafe.Add(b, uint32(l0)+3)) = ds
	dO = int32(uint32(bC) >> 16)
	*(*uint8)(unsafe.Add(b, uint32(l0+9))) = uint8(dO)
	if dp&255 != 128 {
		goto az
	}
	m.StepsLeft = a - 1
	Fn301(m, 21519933, 43, 22688876)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dD = int32(*(*uint16)(unsafe.Add(b, uint32(I+k<<1))))
	ao = dD
	goto u
v:
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(I+bF+k<<1))))
	bL = dE
	goto w
x:
	O = e
	goto y
A:
	as = 1
	bQ = bN - as
	if bQ != 0 {
		aq = aq + as
		ar = ar + as
		bN = bQ
		goto z
	}
	P = ap
	goto c
B:
	Q = P
	goto C
D:
	y = 1
	goto E
F:
	z = bT
	goto G
H:
	at = 0
	if bM == at {
		R = at
		goto j
	}
	au = y
	av = d + 12
	bU = bM
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bV == bW {
		goto aF
	}
	R = bV - bW
j:
	if uint32(g) <= uint32(e) {
		goto aG
	}
	bY = 0
aH:
	if R != 0 {
		goto aI
	}
	ax = bY
aJ:
	bZ = 0
	b0 = 1
	if uint32(e) < uint32(g) {
		goto aK
	}
	b1 = b0
aL:
	l = z - base.B2i32(z != 0)
	ay = base.B2i32(bZ < ax) - base.B2i32(ax < bZ)
	S = b1
	goto I
aF:
	aw = 1
	bX = bU - aw
	if bX != 0 {
		au = au + aw
		av = av + aw
		bU = bX
		goto aE
	}
	R = at
	goto j
aG:
	bY = -1
	goto aH
aI:
	ax = R
	goto aJ
aK:
	b1 = y + b0
	goto aL
J:
	T = r
	goto K
M:
	aC = 1
	b5 = b2 - aC
	if b5 != 0 {
		aA = aA + aC
		aB = aB + aC
		b2 = b5
		goto L
	}
	U = az
	goto e
N:
	aD = U
	goto O
P:
	b7 = 1
	goto Q
R:
	b9 = b8
	goto S
T:
	V = 0
	aE = base.B2i32(h != V)
	if aE == V {
		W = V
		goto k
	}
	aF = u
	aG = d + 12
	ca = aE
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cb == cc {
		goto aN
	}
	W = cb - cc
k:
	if h != 0 {
		goto aO
	}
	ce = -1
aP:
	if W != 0 {
		goto aQ
	}
	aI = ce
aR:
	cf = 0
	cg = 1
	if h != 0 {
		goto aS
	}
	ch = cg
aT:
	n = h - aE
	aJ = base.B2i32(cf < aI) - base.B2i32(aI < cf)
	X = ch
	goto U
aN:
	aH = 1
	cd = ca - aH
	if cd != 0 {
		aF = aF + aH
		aG = aG + aH
		ca = cd
		goto aM
	}
	W = V
	goto k
aO:
	ce = 0
	goto aP
aQ:
	aI = W
	goto aR
aS:
	ch = u + cg
	goto aT
V:
	Y = t
	goto W
Y:
	aN = 1
	cl = ci - aN
	if cl != 0 {
		aL = aL + aN
		aM = aM + aN
		ci = cl
		goto X
	}
	Z = aK
	goto g
Z:
	aO = Z
	goto aa
ab:
	cn = 1
	goto ac
ad:
	cp = co
	goto ae
af:
	aa = 0
	aP = base.B2i32(i != aa)
	if aP == aa {
		ab = aa
		goto l
	}
	aQ = v
	aR = d + 12
	cq = aP
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if cr == cs {
		goto aV
	}
	ab = cr - cs
l:
	if i != 0 {
		goto aW
	}
	cu = -1
aX:
	if ab != 0 {
		goto aY
	}
	aT = cu
aZ:
	cv = 0
	cw = 1
	if i != 0 {
		goto a0
	}
	cx = cw
a1:
	o = i - aP
	aU = base.B2i32(cv < aT) - base.B2i32(aT < cv)
	ac = cx
	goto ag
aV:
	aS = 1
	ct = cq - aS
	if ct != 0 {
		aQ = aQ + aS
		aR = aR + aS
		cq = ct
		goto aU
	}
	ab = aa
	goto l
aW:
	cu = 0
	goto aX
aY:
	aT = ab
	goto aZ
a0:
	cx = v + cw
	goto a1
ah:
	ad = s
	goto ai
ak:
	aY = 1
	cB = cy - aY
	if cB != 0 {
		aW = aW + aY
		aX = aX + aY
		cy = cB
		goto aj
	}
	ae = aV
	goto i
al:
	aZ = ae
	goto am
an:
	cD = 1
	goto ao
ap:
	cF = cE
	goto aq
a2:
	if uint32(w) < uint32(ag) {
		goto a3
	}
	bn = p + 5
a4:
	c9 = base.B2i32(5 < uint32(c))
	bo = 0
	if c9 == bo {
		G = bo
		goto m
	}
	bp = bn
	bq = d + 12
	da = c9
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if db == dc {
		goto a6
	}
	G = db - dc
m:
	dI = base.B2i32(uint32(c) < 6)
	if uint32(c) < 6 {
		goto a7
	}
	de = 0
a8:
	if G != 0 {
		goto a9
	}
	bs = de
ba:
	bt = 0
	df = c - 6
	if uint32(df) <= uint32(c) {
		goto bb
	}
	x = bt
bc:
	if G|dI != 0 {
		f = base.B2i32(bt < bs) - base.B2i32(bs < bt)
		j = x
		goto a
	}
	if uint32(K) < uint32(x) {
		goto bd
	}
	ak = x
be:
	bu = 0
	if ak == bu {
		al = bu
		goto n
	}
	bv = bn + 1
	bw = l2 + 18
	dg = ak
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	di = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if dh == di {
		goto bg
	}
	al = dh - di
n:
	if al != 0 {
		goto bh
	}
	by = ak - K
bi:
	bz = 0
	dk = x - K
	if uint32(dk) <= uint32(x) {
		goto bj
	}
	dl = bz
bk:
	f = base.B2i32(bz < by) - base.B2i32(by < bz)
	j = dl
	goto a
ar:
	cG = d + 12
	af = 0
	a0 = base.B2i32(c != af)
	if a0 == af {
		D = af
		goto o
	}
	a1 = p
	a2 = cG
	cH = a0
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cI == cJ {
		goto bm
	}
	D = cI - cJ
o:
	if c != 0 {
		goto bn
	}
	cL = -1
bo:
	if D != 0 {
		goto bp
	}
	a4 = cL
bq:
	a5 = 0
	if base.B2i32(c == a5)|D != 0 {
		f = base.B2i32(a5 < a4) - base.B2i32(a4 < a5)
		j = c - a0
		goto a
	}
	cM = 1
	cN = base.B2i32(uint32(cM) < uint32(c))
	a6 = 0
	if cN == a6 {
		E = a6
		goto p
	}
	a7 = p + cM
	a8 = 22761280
	cO = cN
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if cP == cQ {
		goto bs
	}
	E = cP - cQ
p:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 45
	dF = base.B2i32(uint32(c) < 2)
	if uint32(c) < 2 {
		goto bt
	}
	cS = 0
bu:
	if E != 0 {
		goto bv
	}
	ba = cS
bw:
	bb = 0
	cT = c - 2
	if uint32(cT) <= uint32(c) {
		goto bx
	}
	cU = bb
by:
	if E|dF != 0 {
		f = base.B2i32(bb < ba) - base.B2i32(ba < bb)
		j = cU
		goto a
	}
	cV = 2
	cW = base.B2i32(uint32(cV) < uint32(c))
	bc = 0
	if cW == bc {
		F = bc
		goto q
	}
	bd = p + cV
	be = cG
	cX = cW
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	if cY == cZ {
		goto bA
	}
	F = cY - cZ
q:
	dG = base.B2i32(uint32(c) < 3)
	if uint32(c) < 3 {
		goto bB
	}
	c1 = 0
bC:
	if F != 0 {
		goto bD
	}
	bg = c1
bE:
	bh = 0
	c2 = c - 3
	if uint32(c2) <= uint32(c) {
		goto bF
	}
	w = bh
bG:
	if F|dG != 0 {
		f = base.B2i32(bh < bg) - base.B2i32(bg < bh)
		j = w
		goto a
	}
	ag = 2
	dH = base.B2i32(uint32(w) < uint32(ag))
	if uint32(w) < uint32(ag) {
		goto bH
	}
	ah = ag
bI:
	bi = 0
	if ah == bi {
		ai = bi
		goto r
	}
	bj = p + 3
	bk = 22761281
	c3 = ah
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if c4 == c5 {
		goto bK
	}
	ai = c4 - c5
r:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 45
	if ai != 0 {
		goto bL
	}
	aj = ah - 2
bM:
	if aj == 0 {
		goto a2
	}
	bm = 0
	c7 = c - 5
	if uint32(c7) <= uint32(c) {
		goto bN
	}
	c8 = bm
bO:
	f = base.B2i32(bm < aj) - base.B2i32(aj < bm)
	j = c8
	goto a
bm:
	a3 = 1
	cK = cH - a3
	if cK != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		cH = cK
		goto bl
	}
	D = af
	goto o
bn:
	cL = 0
	goto bo
bp:
	a4 = D
	goto bq
bs:
	a9 = 1
	cR = cO - a9
	if cR != 0 {
		a7 = a7 + a9
		a8 = a8 + a9
		cO = cR
		goto br
	}
	E = a6
	goto p
bt:
	cS = -1
	goto bu
bv:
	ba = E
	goto bw
bx:
	cU = cT
	goto by
bA:
	bf = 1
	c0 = cX - bf
	if c0 != 0 {
		bd = bd + bf
		be = be + bf
		cX = c0
		goto bz
	}
	F = bc
	goto q
bB:
	c1 = -1
	goto bC
bD:
	bg = F
	goto bE
bF:
	w = c2
	goto bG
bH:
	ah = w
	goto bI
bK:
	bl = 1
	c6 = c3 - bl
	if c6 != 0 {
		bj = bj + bl
		bk = bk + bl
		c3 = c6
		goto bJ
	}
	ai = bi
	goto r
bL:
	aj = ai
	goto bM
bN:
	c8 = c7
	goto bO
a3:
	bn = 1
	goto a4
a6:
	br = 1
	dd = da - br
	if dd != 0 {
		bp = bp + br
		bq = bq + br
		da = dd
		goto a5
	}
	G = bo
	goto m
a7:
	de = -1
	goto a8
a9:
	bs = G
	goto ba
bb:
	x = df
	goto bc
bd:
	ak = K
	goto be
bg:
	bx = 1
	dj = dg - bx
	if dj != 0 {
		bv = bv + bx
		bw = bw + bx
		dg = dj
		goto bf
	}
	al = bu
	goto n
bh:
	by = al
	goto bi
bj:
	dl = dk
	goto bk
ax:
	bA = an
	bB = bK
	goto ay
as:
	dn = -1
	goto at
au:
	do = dm
	goto av
aA:
	bC = int32(uint32(dr) >> 8)
	goto aB
aC:
	ds = dM
	goto aD
}
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, i, aN, aO, aP, ac, aQ, aR, aS, p, aT, aU, aV, aW, aX int32
	var ad, aY, aZ, q, ae, af, d, a0, a1, a2, a3, a4, a5, j, r, H int32
	var a6, y, k, a7, a8, a9, ba, ag, ah, bb, bc, bd, be, bf, I, ai int32
	var bg, e, s, t, z, bh, bi, bj, aj, J, ak, bk, bl, bm, A, bn int32
	var al, K, bo, am, an, g, ao, l, ap, bp, bq, br, L, bs, aq, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, ar, bD, N, as, at, u, h int32
	var bE, au, av, bF, O, aw, bG, v, B, bH, P, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, ax, bR, bS, w, Q, C, R, ay, az, bT, bU, aA int32
	var bV, n, S, bW, aB, bX, T, aC, bY, bZ, b0, aD, b1, aE, aF, aG int32
	var U, b2, b3, b4, aH, b5, b6, b7, b8, b9, ca, aI, cb, cc, D, cd int32
	var ce, o, cf, cg, V, W, X, Y, ch, ci, cj int32
	var Z, aJ, aK, ck, E, x, F, aL, cl, cm, aM, aa, G, ab int64
	_, _, _, _ = aR, aU, bX, ch
	f = m.G0
	c = f + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	if i != 0 {
		goto p
	}
q:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = Z & -4294967296
	if aJ == -498216206336 {
		goto r
	}
	if Z&-17179869184 == -532575944704 {
		goto s
	}
	m.StepsLeft = b - 1
	aZ = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	q = aZ
t:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	ae = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af
	if q == 0 {
		goto u
	}
	d = f + -8
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 25358736 {
		goto v
	}
	m.StepsLeft = b - 1
	a4 = Fn1138(m, l0, d, f+-24)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto w
	}
	ck = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = ck
x:
	if E == 0 {
		goto y
	}
	x = E - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+56))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 != 25358736 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = y - 16
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a7 == a8 {
		goto z
	}
A:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ba&4 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ag == 0 {
		e = j
		s = r
		t = k
		z = y
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+56)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+36))
	if ag != bd {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(ah)+1152))
	if be == 0 {
		e = j
		s = r
		t = k
		z = y
		goto g
	}
f:
	m.StepsLeft = b - 1
	bf = Fn1136(m, j)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	e = I
	s = bg
	t = ai - 16
	z = ai
g:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bh&1 == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	J = *(*int32)(unsafe.Add(a, uint32(aj)+96))
	ak = aj + 92
	if J == ak {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bk != ak {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bl == e {
		goto a
	}
j:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bm&2 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if A == 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
	bn = base.B2i32(F&-4294967296 == -506806140928)
	if bn&base.B2i32(base.I32_wrap_i64(F) != 1) != 0 {
		goto B
	}
	if F&-4294967296 == -506806140928 {
		goto C
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = al - 16
	bo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bo == 1 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if am&2 != 0 {
		goto k
	}
	if 4292870144 <= uint32(am) {
		goto E
	}
	g = K
	ao = al
F:
	aL = *(*int64)(unsafe.Add(a, uint32(ao)))
	if uint64(aL) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(aL)
	ap = l & -1048576
	bp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bp != 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)+8))))
	if br == 0 {
		goto b
	}
	L = l & -1048576
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bs)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+32))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if bt == 1 {
		goto G
	}
H:
	by = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, by, l, bA)
	a = m.M
	b = m.StepsLeft
b:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 2097152
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bC - ar
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bD - ar
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N + as
	cl = *(*int64)(unsafe.Add(a, uint32(g)))
	cm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = cm
	*(*int64)(unsafe.Add(a, uint32(N-as))) = cl
l:
	if 4294967295 < uint64(E) {
		goto I
	}
	m.StepsLeft = b - 1
	b3 = Fn1146(m, l0, d, x)
	a = m.M
	b = m.StepsLeft
	o = b3
c:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	V = o
	W = cf
	X = cg
m:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Y != 0 {
		goto J
	}
K:
	m.G0 = c - -64
	m.StepsLeft = b
	return V
p:
	aN = 8506399
	aO = 8423167
	aP = f + -4
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aQ) <= uint32(ac) {
		goto L
	}
M:
	aR = 4
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+4))))
	p = aS + ac*40
	aT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(aN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+4)), uint32(aO))
	aU = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(aP))
	aV = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+32)), uint32(aV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+24)), uint32(aT))
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	aX = aW + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(aX))
	goto q
L:
	m.StepsLeft = b - 1
	Fn5250(m, i)
	a = m.M
	b = m.StepsLeft
	goto M
r:
	q = base.I32_wrap_i64(Z)
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if aJ == -532575944704 {
		goto N
	}
	ad = 8529440
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -16
	V = 0
	W = l0 + 12
	X = aY
	goto m
N:
	ad = 8480040
	goto O
u:
	V = 0
	W = ae
	X = af
	goto m
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(a3-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aK
	E = aK
	goto x
w:
	o = 0
	goto c
y:
	m.StepsLeft = b - 1
	a5 = Fn1146(m, l0, d, 0)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
		o = 1
		goto c
	}
	o = 0
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b4
	if uint64(aa) < uint64(x) {
		goto P
	}
Q:
	aI = 0
	m.StepsLeft = b - 1
	cb = Fn1164(m, l0, d, x)
	a = m.M
	b = m.StepsLeft
	if cb == aI {
		D = aI
		goto h
	}
	m.StepsLeft = b - 1
	cc = Fn1146(m, l0, d, x)
	a = m.M
	b = m.StepsLeft
	D = cc
h:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	o = D
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = u
	goto l
B:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
a:
	U = 0
	m.StepsLeft = b - 1
	b2 = Fn1179(m, l0, d, U, l2)
	a = m.M
	b = m.StepsLeft
	if b2 == U {
		o = U
		goto c
	}
	aa = 0
	goto n
z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a9&128 == 0 {
		e = j
		s = r
		t = k
		z = y
		goto g
	}
	goto A
C:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto D
k:
	at = 1
	u = A - at
	m.StepsLeft = b - 1
	Fn1177(m, e, 0, at, u)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = bE - 16
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(av) <= uint32(u) {
		goto R
	}
	bF = m.G1
	O = A<<3 - 8
	aw = av - A + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int64)(unsafe.Add(a, uint32(bG+O)))
	if uint64(aM) < 18446743571198377984 {
		goto d
	}
	v = base.I32_wrap_i64(aM)
	B = v & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if bH != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bI == 0 {
		goto d
	}
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(bJ)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bK == 1 {
		goto T
	}
U:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, bO, v, bQ)
	a = m.M
	b = m.StepsLeft
d:
	ax = aw - 1
	if ax != 0 {
		O = O + 8
		aw = ax
		goto S
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bR-12))) = u
	bS = m.G0
	w = bS - 16
	m.G0 = w
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(Q == 25516576)|base.B2i32(Q == 25516600) != 0 {
		goto e
	}
	C = Q - 16
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if R&1 != 0 {
		goto e
	}
	if uint32(R) < 2097152 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+8))
	az = int32(uint32(R) >> 21)
	bT = base.I32_div_u_s(ay+az+2, int32(3))
	if uint32(bT) <= uint32(ay) {
		n = az
		S = C
		goto o
	}
	m.StepsLeft = b - 1
	Fn6982(m, h)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = bU - 16
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = int32(uint32(bV) >> 21)
	S = aA
o:
	bW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aB
	m.StepsLeft = b - 1
	bX = Fn6990(m, l0, u+n, aB, w+12)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aC = n + bW + 2
	if T == aC {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = b0 - 16
	b1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = 3
	m.StepsLeft = b - 1
	aF = Fn3686(m, bY, bZ, h, aD-int32(uint32(b1)>>18)&16376, aC<<(uint(aE)%32), T<<(uint(aE)%32))
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto W
	}
	aG = aF + n<<3
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = T - n - 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG + 16
e:
	m.G0 = w + 16
	goto l
E:
	m.StepsLeft = b - 1
	Fn6982(m, e)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = an - 16
	ao = an
	goto F
G:
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+68))
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw+172)))
	if bv != bx {
		goto b
	}
	goto H
T:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(bF+172)))
	if bM != bN {
		goto d
	}
	goto U
V:
	n = 0
	S = C
	goto o
W:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	aa = 4294967294
	goto n
i:
	D = 0
	goto h
P:
	aH = f + -32
	G = aa
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if b5 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b6 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		D = 0
		goto h
	}
Y:
	ab = G + 1
	m.StepsLeft = b - 1
	b7 = Fn1139(m, l0, d, d, ab, f+-41, aH)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if b8 == 1 {
		goto Z
	}
	m.StepsLeft = b - 1
	ca = Fn1170(m, l0, d, G, aH)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto i
	}
aa:
	if ab != x {
		G = ab
		goto X
	}
	goto Q
Z:
	m.StepsLeft = b - 1
	b9 = Fn1164(m, l0, d, G)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto aa
	}
	goto i
J:
	ch = 8
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	cj = ci - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y)+8)), uint32(cj))
	goto K
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a6, d, a7, p, l, a8, a9, u, ba, b, bb, X, Y, Z, bc, i int32
	var bd, be, bf, bg, bh, bi, aa, y, q, e, ab, bj, bk, ac, bl, ad int32
	var z, bm, ae, n, af, bn, bo, A, ag, bp, ah, h, ai, aj, bq, br int32
	var bs, bt, ak, bu, bv, bw, bx, by, bz, bA, bB, al, bC, bD, bE, bF int32
	var v, bG, j, f, bH, am, bI, an, g, bJ, bK, ao, ap, bL, r, aq int32
	var ar, as, B, at, bM, bN, au, av, bO, C, aw, w, ax, ay, D, E int32
	var az, aA, bP, aB, aC, aD, aE, aF, F, aG, G, H, aH, aI, aJ, aK int32
	var bQ, aL, aM, aN, I, aO, s, t, J, aP, bR, bS, K, aQ, bT, bU int32
	var bV, L, aR, bW, N, bX, O, aS, P, bY, Q, aT, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, R, b7, k, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, S, ci, T, cj, aU, ck, cl, cm, cn, co, U, x, V, cp, cq int32
	var aV, cr, cs, ct, cu, cv, W, cw, o, aW, cx, cy, aX, cz, cA, cB int32
	var aY, cC, cD, cE int32
	var aZ, a0, a1, a2, a3, cF, a4, cG, cH, a5 int64
	a6 = m.G0
	d = a6 - 32
	m.G0 = d
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	a0 = aZ & -4294967296
	if a0 != -498216206336 {
		goto w
	}
	p = base.I32_wrap_i64(aZ)
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a8&16 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	b = *(*int32)(unsafe.Add(a, uint32(ba)+1824))
	if b&7 == 0 {
		goto y
	}
	Z = b ^ 4 + 8
z:
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = u + 7536 + (bc+int32(uint32(l)>>3)^int32(uint32(l)>>13))&1023<<4
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd != l {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be != b {
		goto f
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))))
	if bf != bg {
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	switch bh - 254 {
	case 0:
		W = l
		goto l
	case 1:
		goto f
	default:
	}
	bi = 10
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bi)
b:
	m.G0 = d + 32
	m.StepsLeft = c
	return
w:
	if a0 != -493921239040 {
		goto b
	}
	a7 = 5
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a7)
	goto b
x:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a9)
	goto b
l:
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	o = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = 0
	if base.B2i32(base.B2i32(o == 25358672)|base.B2i32(o == 25358648)|base.B2i32(o == 25377272) == aW)&base.B2i32(o != 25380952) == aW {
		goto A
	}
	if base.B2i32(o == 25515568)|base.B2i32(o == 25515592) != 0 {
		goto m
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if cy&48 == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aY == 0 {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	if cC == 0 {
		goto g
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -523986010112
	goto b
f:
	aa = 1
	y = int32(uint32(b) >> (uint(aa) % 32))
	a1 = base.I64_extend_i32_u(y)
	q = l
	e = p
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b&aa != 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		v = q
		goto i
	}
	if b&6 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae&64 != 0 {
		goto D
	}
	n = bm
E:
	af = ae & 1024
	if af != 0 {
		goto F
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	A = bo
G:
	if uint32((A-48)&65535) < 10 {
		goto o
	}
	ag = A & 65535
	switch ag - 73 {
	case 0, 5:
		goto o
	case 1, 2, 3, 4:
		goto e
	default:
	}
	if ag != 45 {
		goto e
	}
o:
	if af != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n + z<<1
	m.StepsLeft = c - 1
	Fn6193(m, d, d+16)
	a = m.M
	c = m.StepsLeft
I:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bp == 0 {
		goto e
	}
	cF = *(*int64)(unsafe.Add(a, uint32(d)))
	a4 = cF
J:
	ah = 24
	h = d + ah
	ai = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	if ai != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	br = Fn5319(m, e)
	a = m.M
	c = m.StepsLeft
	if br != 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs-16))))
	if bt&8 == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw != 25489056 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if bx == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)+8))))
	bA = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = c - 1
	bB = Fn5317(m, e)
	a = m.M
	c = m.StepsLeft
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+5)) = uint16(al)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(al)
	bD = base.I32_div_u_s(bz-bA, bB)
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
k:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bE == 0 {
		goto p
	}
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	if uint64(a4) < uint64(cG) {
		goto a
	}
p:
	ct = 254
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	W = cv
	goto l
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	X = 192
	if bb&X == X {
		goto M
	}
	Y = 20
N:
	Z = b + Y
	goto z
M:
	Y = 28
	goto N
O:
	cs = 11
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cs)
	goto b
d:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if T == 0 {
		U = S
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cj == 0 {
		U = S
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aU == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	cm = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, cl, b, e)
	a = m.M
	c = m.StepsLeft
	if cm != 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	U = co
q:
	x = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if x == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aV = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if aV == 0 {
		q = V
		e = x
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cr == 0 {
		q = V
		e = x
		goto n
	}
r:
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cg = 10
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cg)
	goto b
i:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = bG & 15
	if j == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bH&64 != 0 {
		goto Q
	}
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bZ == b {
		goto a
	}
	if j == 1 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b0 == b {
		goto a
	}
	if uint32(j) < 3 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b1 == b {
		goto a
	}
	if j == 3 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b2 == b {
		goto a
	}
	if uint32(j) < 5 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b3 == b {
		goto a
	}
	if j == 5 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if b4 == b {
		goto a
	}
	if uint32(j) < 7 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if b5 == b {
		goto a
	}
	if j == 7 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if b6 == b {
		goto a
	}
c:
	R = f
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b7&16 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b8 == b {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b9 == b {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ca == b {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cb == b {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cc == b {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if cd == b {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if ce == b {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if cf != b {
		R = k
		goto S
	}
	goto a
e:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	v = bF
	goto i
C:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ab-12)))
	if uint32(y) < uint32(bj) {
		goto T
	}
U:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(bk)))
	if base.B2i32(uint32(ac) < 25493792)|base.B2i32(25494656 <= uint32(ac)) != 0 {
		v = q
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = a1
	a4 = a1
	goto J
T:
	a2 = *(*int64)(unsafe.Add(a, uint32(ab+y<<3)))
	a3 = a2 & -4294967296
	if base.B2i32(base.I32_wrap_i64(a2) != 1)&base.B2i32(a3 == -506806140928) != 0 {
		goto P
	}
	if a3 != -506806140928 {
		goto a
	}
	goto U
D:
	n = b + 8
	goto E
F:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = bn
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n + z
	m.StepsLeft = c - 1
	Fn6195(m, d, d+24)
	a = m.M
	c = m.StepsLeft
	goto I
K:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+5)) = uint16(aj)
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(aj)
	goto k
L:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967296
	goto k
Q:
	am = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if am == 0 {
		goto V
	}
	g = am
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != bJ {
		goto X
	}
	ao = g
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 0 {
		L = ap
		goto s
	}
	goto d
t:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= bW {
		goto Z
	}
aa:
	goto R
V:
	m.StepsLeft = c - 1
	bI = Fn5470(m, f, l0)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if an == 0 {
		goto t
	}
	g = an
	goto W
s:
	aR = L & -8
	if base.B2i32(aR == 0)|base.B2i32(f == aR)&base.B2i32(uint32(j) <= uint32(L&7)) != 0 {
		goto d
	}
	goto a
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bL == 0 {
		goto ac
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ar = 32 - aq
	if r != 0 {
		goto ad
	}
	as = 0
ae:
	B = r + as<<2
	at = b & 7
	if at != 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	au = 192
	if bN&au == au {
		goto ag
	}
	av = 20
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(b+av)))
	C = bO
u:
	aw = C * -1640531527
	if uint32(aw) <= 1 {
		goto ai
	}
	w = aw & -2
aj:
	ax = int32(uint32(w) >> (uint(aq) % 32))
	ay = ax << 2
	D = B + ay
	E = ay + r
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		s = D
		t = E
		goto h
	}
	if w == az&-2 {
		goto ak
	}
al:
	aB = -1
	aC = int32(int64(aB<<(uint(ar)%32)) ^ int64(aB))
	aD = aC & (ax + 1)
	aE = aD << 2
	aF = B + aE
	F = aE + r
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if aG == 0 {
		s = aF
		t = F
		goto h
	}
	G = 2
	H = aF
	aH = aG
	aI = F
	aJ = aD
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == aH&-2 {
		goto an
	}
ao:
	aL = (G + aJ) & aC
	aM = aL << 2
	aN = B + aM
	I = aM + r
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if aO != 0 {
		G = G + 1
		H = aN
		aH = aO
		aI = I
		aJ = aL
		goto am
	}
	s = aN
	t = I
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = s
ap:
	cH = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cH
	a5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	J = 0
	aP = base.I32_wrap_i64(a5)
	if aP == J {
		K = J
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>32)))))
	if uint32(bR) < 2 {
		K = J
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	K = bS
v:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(bU) < 2 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	L = bV
	goto s
X:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bK != b {
		goto ab
	}
	ao = g + 8
	goto Y
ac:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto ap
ad:
	as = int32(1) << (uint(ar) % 32)
	goto ae
af:
	if at != 4 {
		C = b * -1640531527
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b^4)+8))
	C = bM
	goto u
ag:
	av = 28
	goto ah
ai:
	w = -2
	goto aj
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	bP = *(*int32)(unsafe.Add(a, uint32(aA&-8+aA&7<<2)+4))
	if bP == b {
		s = D
		t = E
		goto h
	}
	goto al
an:
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aK&-8+aK&7<<2)+4))
	if bQ == b {
		s = H
		t = aI
		goto h
	}
	goto ao
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	N = l0 + 1104
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if N == bX {
		goto aq
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	P = l0 + 1128
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if P == bY {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aa
aq:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = O + 3936
	aS = *(*int32)(unsafe.Add(a, uint32(O)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+3940)) = N
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Q + 3816
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+3820)) = P
	goto at
A:
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cx)
	goto b
g:
	m.StepsLeft = c - 1
	cD = Fn1446(m, p)
	a = m.M
	c = m.StepsLeft
	if cD != 0 {
		goto b
	}
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cE)
	goto b
B:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aX)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+132))
	m.StepsLeft = c - 1
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, aX, p)
	a = m.M
	c = m.StepsLeft
	if cB != 0 {
		goto m
	}
	goto g
	goto g
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, co, c, J, ae, aT, cp, K, af, cq, q, aU, ag, cr, L, ah int32
	var aV, aW, aX, cs, ct, aY, cu, cv, cw, cx, cy, cz, cA, r, cB, cC int32
	var cD, C, cE, ai, D, cF, aj, aZ, cG, a0, a1, cH, cI, cJ, n, cK int32
	var E, cL, ak, F, cM, al, a2, cN, a3, a4, cO, cP, cQ, o, cR, v int32
	var a5, N, O, am, cS, P, an, cT, s, a6, ao, cU, Q, ap, a7, a8 int32
	var a9, cV, cW, ba, cX, cY, cZ, c0, c1, c2, c3, G, bb, c4, bc, aq int32
	var ar, bd, be, j, w, t, R, bf, x, bg, bh, c5, bi, c6, c7, c8 int32
	var as, at, bj, bk, au, bl, bm, c9, bn, bo, bp, S, da, bq, br, bs int32
	var bt, bu, bv, db, dc, bw, dd, bx, de, df, T, U, by, dg, bz, dh int32
	var di, dj, dk, dl, dm, dn, V, av, i, bA, W, X, aw, bB, do, Y int32
	var ax, dp, u, bC, ay, dq, Z, az, bD, bE, bF, dr, ds, bG, dt, du int32
	var dv, dw, dx, dy, dz, H, bH, dA, bI, aa, aA, l, bJ, bK, bL, bM int32
	var y, bN, bO, dB, bP, dC, dD, dE, aB, aC, bQ, bR, bS, aD, bT, dF int32
	var bU, bV, bW, aE, bX, bY, d, bZ, dG, h, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, b0, b1, aF, aG, b2, aH, b3 int32
	var b4, z, b5, b6, dW, dX, b7, dY, dZ, aI, aJ, b8, b9, ca, aK, cb int32
	var cc, d0, cd, ce, aL, cf, cg, d1, d2, ch, d3, d4, aM, p int32
	var A, ab, I, ac, B, ad int64
	var ci, d5, e, aN, cj, aO, ck, d6, f, aP, cl, aQ, cm, d7, g, aR float64
	var cn, aS float64
	k = 0
	co = m.G0
	c = co - 112
	m.G0 = c
	J = l2 + 16
	if l1 == 1 {
		goto y
	}
	if uint32(l1) <= 6 {
		goto z
	}
	if l1&1073741824 == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d2 + ch
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d3 - ch
	p = k
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return p
c:
	p = 0
	goto b
e:
	p = 1
	goto b
y:
	A = *(*int64)(unsafe.Add(a, uint32(J)))
	if A&-4294967296 == -541165879296 {
		goto B
	}
	if 18446743536838639615 < uint64(A) {
		goto C
	}
	aT = base.I32_wrap_i64(A)
D:
	if uint64(A) < 18446743528248705024 {
		goto E
	}
	ci = base.F64_convert_i32_s(aT)
F:
	e = ci
G:
	aN = float64(0)
	if base.F64_eq(e, aN) != 0 {
		aO = aN
		goto k
	}
	if base.F64_eq(e, e) != 0 {
		goto H
	}
	cj = float64(0)
I:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		aO = cj
		goto k
	}
	aO = base.F64_add(base.F64_trunc(e), float64(0))
k:
	if base.B2i32(base.F64_lt(e, aN)|base.F64_gt(e, float64(1.114111e+06)) == 0)&base.F64_eq(aO, e) == 0 {
		goto J
	}
	r = base.I32_trunc_sat_f64_u(e)
K:
	if 1048576 <= uint32(r-65536) {
		goto L
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1312)))
	if cL != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	cQ = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	o = cQ
f:
	if o == 0 {
		goto N
	}
	cR = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(cR))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = int32(uint32(r)>>10) + 55232 | r<<16&67043328 | -603979776
	v = o
d:
	if v == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(v) | -489626271744
	goto e
C:
	m.StepsLeft = b - 1
	cp = Fn1672(m, l0, J, c+48)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto c
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	e = d5
	goto G
B:
	ae = base.I32_wrap_i64(A)
	if 1114112 <= uint32(ae) {
		aT = ae
		goto D
	}
	r = ae
	goto K
E:
	ci = base.F64_reinterpret_i64(A)
	goto F
H:
	cj = e
	goto I
J:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ab
	K = c + 72
	af = 0
	cq = m.G0
	q = cq - 16
	m.G0 = q
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == af)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == af)|base.F64_ne(e, base.F64_trunc(e))) == af {
		goto O
	}
	cv = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cv&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cw = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 6
	*(*int64)(unsafe.Add(a, _consts[5])) = 94489280506
	cx = 101
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(cx)
	*(*int32)(unsafe.Add(a, _consts[7])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[8])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[9])) = 9
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	m.StepsLeft = b - 1
	Fn10886(m, e, q+4)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+cz))) = uint8(cA)
P:
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn11038(m, l0, 108, c, 1)
	a = m.M
	b = m.StepsLeft
	p = k
	goto b
O:
	aU = c + 103
	ag = base.I32_trunc_sat_f64_s(e)
	if 0 <= ag {
		goto Q
	}
	cr = 45
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cr)
	L = 0 - ag
	ah = c + 73
R:
	aV = aU - ah
	if aV <= 9 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	ct = Fn622(m, ah, L)
	a = m.M
	b = m.StepsLeft
	aY = ct
U:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cu)
	goto P
Q:
	L = ag
	ah = K
	goto R
S:
	aW = 1
	aX = int32(uint32((32-base.I32_clz(L|aW))*1233) >> 12)
	cs = *(*int32)(unsafe.Add(a, uint32(aX<<2)+uint32(_consts[11])))
	if aV < aX-base.B2i32(uint32(L) < uint32(cs))+aW {
		aY = aU
		goto U
	}
	goto T
L:
	if uint32(r&65535) <= 255 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1312)))
	if cE != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	cJ = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	n = cJ
g:
	if n == 0 {
		goto X
	}
	cK = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(cK))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	v = n
	goto d
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+r&255<<2)+uint32(_consts[13])))
	v = cD
	goto d
W:
	ai = C + 1448
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	aZ = aj + 24
	if !(uint32(aZ) <= uint32(cF)) {
		m.StepsLeft = b - 1
		cI = Fn3395(m, l0, 2, 44, 16, ai)
		a = m.M
		b = m.StepsLeft
		n = cI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | 2
	cG = *(*int32)(unsafe.Add(a, uint32(C)+1464))
	a0 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(C)+1464)) = a0
	a1 = aj + 8
	if a0 != 200 {
		n = a1
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(C)+1456)) = cH
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = ai
	n = a1
	goto g
X:
	v = 0
	goto d
M:
	ak = E + 1448
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	a2 = al + 24
	if !(uint32(a2) <= uint32(cM)) {
		m.StepsLeft = b - 1
		cP = Fn3395(m, l0, 2, 44, 16, ak)
		a = m.M
		b = m.StepsLeft
		o = cP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | 2
	cN = *(*int32)(unsafe.Add(a, uint32(E)+1464))
	a3 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(E)+1464)) = a3
	a4 = al + 8
	if a3 != 200 {
		o = a4
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(E)+1456)) = cO
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = ak
	o = a4
	goto f
N:
	v = 0
	goto d
z:
	if l1 != 0 {
		goto Y
	}
	j = k
Z:
	w = c + 48
	t = 0
	if w != 0 {
		goto aa
	}
	R = 2
ab:
	if uint32(j) <= 15 {
		goto ac
	}
	m.StepsLeft = b - 1
	db = Fn330(m, R, j)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto h
	}
	if uint32(j) < 1073741823 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dc + bw
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dd - bw
	bx = t
ad:
	T = bx
m:
	if T == 0 {
		p = k
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(T) | -489626271744
	goto e
Y:
	a5 = l1
	N = J
	O = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int64)(unsafe.Add(a, uint32(N)))
	am = base.I32_wrap_i64(I)
	if base.B2i32(uint32(am) < 1114112)&base.B2i32(I&-4294967296 == -541165879296) == 0 {
		goto af
	}
	G = am
ag:
	if uint32(G-65536) < 1048576 {
		goto ah
	}
	bc = G
	aq = O
ai:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(c+48+aq<<(uint(ar)%32)))) = uint16(bc)
	bd = aq + ar
	be = a5 - ar
	if be != 0 {
		a5 = be
		N = N + 8
		O = bd
		goto ae
	}
	j = bd
	goto Z
af:
	if uint64(I) <= 18446743536838639615 {
		goto aj
	}
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, N, c+104)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		p = k
		goto b
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	f = d6
ak:
	aP = float64(0)
	if base.F64_eq(f, aP) != 0 {
		aQ = aP
		goto n
	}
	if base.F64_eq(f, f) != 0 {
		goto al
	}
	cl = float64(0)
am:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		aQ = cl
		goto n
	}
	aQ = base.F64_add(base.F64_trunc(f), float64(0))
n:
	if base.B2i32(base.F64_lt(f, aP)|base.F64_gt(f, float64(1.114111e+06)) == 0)&base.F64_eq(aQ, f) == 0 {
		goto an
	}
	G = base.I32_trunc_sat_f64_u(f)
	goto ag
aj:
	if uint64(I) < 18446743528248705024 {
		goto ao
	}
	ck = base.F64_convert_i32_s(am)
ap:
	f = ck
	goto ak
ao:
	ck = base.F64_reinterpret_i64(I)
	goto ap
al:
	cl = f
	goto am
an:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ac
	P = c + 72
	an = 0
	cT = m.G0
	s = cT - 16
	m.G0 = s
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == an)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == an)|base.F64_ne(f, base.F64_trunc(f))) == an {
		goto aq
	}
	cY = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cY&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	cZ = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 6
	*(*int64)(unsafe.Add(a, _consts[5])) = 94489280506
	c0 = 101
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(c0)
	*(*int32)(unsafe.Add(a, _consts[7])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[8])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[9])) = 9
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
o:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	m.StepsLeft = b - 1
	Fn10886(m, f, s+4)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c1+c2))) = uint8(c3)
ar:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	m.StepsLeft = b - 1
	Fn11038(m, l0, 108, c+16, 1)
	a = m.M
	b = m.StepsLeft
	p = k
	goto b
aq:
	a6 = c + 103
	ao = base.I32_trunc_sat_f64_s(f)
	if 0 <= ao {
		goto as
	}
	cU = 45
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cU)
	Q = 0 - ao
	ap = c + 73
at:
	a7 = a6 - ap
	if a7 <= 9 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	cW = Fn622(m, ap, Q)
	a = m.M
	b = m.StepsLeft
	ba = cW
aw:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(cX)
	goto ar
as:
	Q = ao
	ap = P
	goto at
au:
	a8 = 1
	a9 = int32(uint32((32-base.I32_clz(Q|a8))*1233) >> 12)
	cV = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[11])))
	if a7 < a9-base.B2i32(uint32(Q) < uint32(cV))+a8 {
		ba = a6
		goto aw
	}
	goto av
ah:
	bb = 1
	c4 = int32(uint32(G)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c+48+O<<(uint(bb)%32)))) = uint16(c4)
	bc = G&1023 | -9216
	aq = O + bb
	goto ai
aa:
	R = w
	goto ab
h:
	m.StepsLeft = b - 1
	df = Fn5975(m, l0, w, j, t)
	a = m.M
	b = m.StepsLeft
	T = df
	goto m
a:
	m.StepsLeft = b - 1
	de = Fn5976(m, l0, w, j, t)
	a = m.M
	b = m.StepsLeft
	T = de
	goto m
ac:
	if j == 0 {
		goto h
	}
	bf = j & 3
	if 4 <= uint32(j) {
		goto ax
	}
	bj = t
	bk = t
ay:
	au = R + bk<<1
	bl = bj
	bm = bf
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	bn = c9 | bl
	bo = bm - 1
	if bo != 0 {
		au = au + 2
		bl = bn
		bm = bo
		goto az
	}
	bp = bn
aA:
	if uint32(bp&65535) <= 255 {
		goto h
	}
	if 2 < uint32(j) {
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[12])))
	if j == 1 {
		goto aB
	}
	if 127 < uint32(S) {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))))
	if br == 255 {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if 127 < uint32(bs) {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[14]))))
	if bt == 255 {
		goto a
	}
	bu = bq + br<<8 + bt<<2
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		bx = bv
		goto ad
	}
	goto a
ax:
	x = R
	bg = t
	bh = t
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(x+6))))
	bi = 4
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(x+bi))))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	as = c5 | (c6 | (c7 | (c8 | bg)))
	at = bh + bi
	if j&12 != at {
		x = x + 8
		bg = as
		bh = at
		goto aD
	}
	if bf == 0 {
		bp = as
		goto aA
	}
	bj = as
	bk = at
	goto ay
aB:
	if 255 < uint32(S) {
		goto a
	}
	bu = bq + S<<2 + 16384
	goto aC
p:
	if aM == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aM) | -489626271744
	goto e
q:
	m.StepsLeft = b - 1
	d4 = Fn5973(m, l0, i, l)
	a = m.M
	b = m.StepsLeft
	aM = d4
	goto p
A:
	U = l1 << 2
	m.StepsLeft = b - 1
	by = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto aE
	}
	i = by
aF:
	bA = l1
	W = J
	X = k
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int64)(unsafe.Add(a, uint32(W)))
	if B&-4294967296 == -541165879296 {
		goto aH
	}
	if 18446743536838639615 < uint64(B) {
		goto aI
	}
	bB = base.I32_wrap_i64(B)
aJ:
	if uint64(B) < 18446743528248705024 {
		goto aK
	}
	cm = base.F64_convert_i32_s(bB)
aL:
	g = cm
aM:
	aR = float64(0)
	if base.F64_eq(g, aR) != 0 {
		aS = aR
		goto r
	}
	if base.F64_eq(g, g) != 0 {
		goto aN
	}
	cn = float64(0)
aO:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		aS = cn
		goto r
	}
	aS = base.F64_add(base.F64_trunc(g), float64(0))
r:
	if base.B2i32(base.F64_lt(g, aR)|base.F64_gt(g, float64(1.114111e+06)) == 0)&base.F64_eq(aS, g) != 0 {
		goto aP
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ad
	Y = c + 72
	ax = 0
	dp = m.G0
	u = dp - 16
	m.G0 = u
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == ax)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == ax)|base.F64_ne(g, base.F64_trunc(g))) == ax {
		goto aQ
	}
	du = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if du&1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	dv = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 6
	*(*int64)(unsafe.Add(a, _consts[5])) = 94489280506
	dw = 101
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(dw)
	*(*int32)(unsafe.Add(a, _consts[7])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[8])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[9])) = 9
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Y
	m.StepsLeft = b - 1
	Fn10886(m, g, u+4)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(dx+dy))) = uint8(dz)
aR:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	m.StepsLeft = b - 1
	Fn11038(m, l0, 108, c+32, 1)
	a = m.M
	b = m.StepsLeft
aS:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto c
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh+172)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+112))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+968))
	if dk != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, dg+832)
	a = m.M
	b = m.StepsLeft
	switch bz {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if av == 0 {
		p = k
		goto b
	}
	i = av
	goto aF
t:
	goto aW
i:
	av = 0
	goto t
j:
	if V != 0 {
		av = V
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
aT:
	m.StepsLeft = b - 1
	dn = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	V = dn
	goto j
aV:
	m.StepsLeft = b - 1
	dm = Fn1064(m, bz, U)
	a = m.M
	b = m.StepsLeft
	V = dm
	goto j
aU:
	m.StepsLeft = b - 1
	dl = Fn1063(m, U, 1)
	a = m.M
	b = m.StepsLeft
	V = dl
	goto j
aX:
	if uint32(l) <= 15 {
		goto aY
	}
	aE = 0
	bX = l << 1
	bY = bX & 2147483616
	if bY == aE {
		goto u
	}
	d = i
	bZ = bY
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	h = 256
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if base.B2i32(uint32(dG) < uint32(h))&base.B2i32(uint32(dH) < uint32(h))&base.B2i32(uint32(dI) < uint32(h))&base.B2i32(uint32(dJ) < uint32(h))&base.B2i32(uint32(dK) < uint32(h))&base.B2i32(uint32(dL) < uint32(h))&base.B2i32(uint32(dM) < uint32(h))&base.B2i32(uint32(dN) < uint32(h))&base.B2i32(uint32(dO) < uint32(h))&base.B2i32(uint32(dP) < uint32(h))&base.B2i32(uint32(dQ) < uint32(h))&base.B2i32(uint32(dR) < uint32(h))&base.B2i32(uint32(dS) < uint32(h))&base.B2i32(uint32(dT) < uint32(h))&base.B2i32(uint32(dU) < uint32(h))&base.B2i32(uint32(dV) < uint32(h)) != 0 {
		goto a0
	}
	cg = 0
a1:
	if cg == 0 {
		goto q
	}
v:
	m.StepsLeft = b - 1
	d1 = Fn5975(m, l0, i, l, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	aM = d1
	goto p
w:
	if 1048576 <= uint32(H-65536) {
		goto a2
	}
	bH = 1
	dA = int32(uint32(H)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(i+X<<(uint(bH)%32)))) = uint16(dA)
	bI = H&1023 | -9216
	aa = X + bH
a3:
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(i+aa<<(uint(aA)%32)))) = uint16(bI)
	l = aa + aA
	bJ = bA - aA
	if bJ != 0 {
		bA = bJ
		W = W + 8
		X = l
		goto aG
	}
	goto aX
aP:
	H = base.I32_trunc_sat_f64_u(g)
	goto w
aI:
	m.StepsLeft = b - 1
	do = Fn1672(m, l0, W, c+48)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto aS
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	g = d7
	goto aM
aH:
	aw = base.I32_wrap_i64(B)
	if 1114112 <= uint32(aw) {
		bB = aw
		goto aJ
	}
	H = aw
	goto w
aK:
	cm = base.F64_reinterpret_i64(B)
	goto aL
aN:
	cn = g
	goto aO
aQ:
	bC = c + 103
	ay = base.I32_trunc_sat_f64_s(g)
	if 0 <= ay {
		goto a4
	}
	dq = 45
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(dq)
	Z = 0 - ay
	az = c + 73
a5:
	bD = bC - az
	if bD <= 9 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	ds = Fn622(m, az, Z)
	a = m.M
	b = m.StepsLeft
	bG = ds
a8:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dt)
	goto aR
a4:
	Z = ay
	az = Y
	goto a5
a6:
	bE = 1
	bF = int32(uint32((32-base.I32_clz(Z|bE))*1233) >> 12)
	dr = *(*int32)(unsafe.Add(a, uint32(bF<<2)+uint32(_consts[11])))
	if bD < bF-base.B2i32(uint32(Z) < uint32(dr))+bE {
		bG = bC
		goto a8
	}
	goto a7
a2:
	bI = H
	aa = X
	goto a3
aY:
	if l == 0 {
		goto v
	}
	bK = 3
	bL = l & bK
	bM = 0
	if uint32(bK) <= uint32(aa) {
		goto a9
	}
	bQ = bM
	bR = k
ba:
	bS = bL
	aD = i + bR<<1
	bT = bQ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	bU = dF | bT
	bV = bS - 1
	if bV != 0 {
		bS = bV
		aD = aD + 2
		bT = bU
		goto bb
	}
	bW = bU
bc:
	if uint32(bW&65535) < 256 {
		goto v
	}
	goto q
a9:
	y = i
	bN = bM
	bO = k
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	bP = 4
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(y+bP))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aB = dB | (dC | (dD | (dE | bN)))
	aC = bO + bP
	if l&12 != aC {
		y = y + 8
		bN = aB
		bO = aC
		goto bd
	}
	if bL == 0 {
		bW = aB
		goto bc
	}
	bQ = aB
	bR = aC
	goto ba
u:
	aF = bX & 30
	if aF != 0 {
		goto be
	}
	cf = 1
bf:
	cg = cf
	goto a1
a0:
	b0 = 32
	b1 = bZ - b0
	if b1 != 0 {
		d = d + b0
		bZ = b1
		goto aZ
	}
	goto u
be:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i+l&1073741808<<1))))
	if aF == 2 {
		aL = aG
		goto x
	}
	b2 = 1
	aH = int32(uint32(aF-2) >> (uint(b2) % 32))
	b3 = 3
	b4 = aH & b3
	if uint32(b3) <= uint32(aH-b2) {
		goto bg
	}
	b8 = aG
	b9 = aE
bh:
	ca = 1
	aK = l<<(uint(ca)%32)&2147483616 + b9<<(uint(ca)%32) + i + 2
	cb = b8
	cc = b4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	cd = d0 | cb
	ce = cc - 1
	if ce != 0 {
		aK = aK + 2
		cb = cd
		cc = ce
		goto bi
	}
	aL = cd
x:
	cf = base.B2i32(uint32(aL&65535) < 256)
	goto bf
bg:
	z = l<<1&2147483616 + i + 8
	b5 = aG
	b6 = aE
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	b7 = 4
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(z-b7))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(z-6))))
	aI = dW | (dX | (dY | (dZ | b5)))
	aJ = b6 + b7
	if aH&2147483644 != aJ {
		z = z + 8
		b5 = aI
		b6 = aJ
		goto bj
	}
	if b4 == 0 {
		aL = aI
		goto x
	}
	b8 = aI
	b9 = aJ
	goto bh
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, e7, c, e8, b5, b6, e9, b7, fa, fb, fc, fd, fe, U, a5, b8 int32
	var ff, fg, b9, ca, a6, fh, fi, cb, cc, cd, at, fj, fk, fl, ce, fm int32
	var cf, fn, fo, cg, fp, fq, ch, fr, fs, ft, o, V, fu, f, fv, fw int32
	var fx, fy, fz, y, z, au, ci, fA, fB, fC, fD, fE, W, cj, a7, a8 int32
	var a9, ck, cl, cm, ba, cn, bb, co, bc, bd, be, cp, cq, cr, bf, cs int32
	var bg, ct, bh, bi, bj, cu, cv, cw, bk, cx, bl, i, fF, bm, fG, fH int32
	var fI, cy, X, fJ, fK, e, cz, av, d, j, cA, bn, cB, cC, cD, cE int32
	var fL, aw, ax, ay, cF, bo, fM, A, B, cG, cH, bp, fN, cI, fO, bq int32
	var cJ, fP, cK, br, fQ, cL, cM, cN, cO, bs, fR, cP, fS, cQ, cR, cS int32
	var C, fT, fU, r, u, D, fV, Y, cT, fW, az, fX, fY, cU, cV, ao int32
	var fZ, f0, bt, aA, f1, aB, bu, cW, f2, aC, bv, cX, cY, cZ, c0, f3 int32
	var Z, c1, aa, f4, c2, p, f5, c3, f6, c4, aD, aE, g, c5, f7, k int32
	var f8, c6, c7, bw, c8, c9, da, db, f9, aF, aG, aH, dc, bx, ga, E int32
	var F, dd, de, by, gb, df, gc, bz, dg, gd, dh, bA, ge, di, dj, dk int32
	var dl, bB, gf, dm, gg, dn, do, dp, G, v, H, gh, ab, dq, gi, aI int32
	var gj, gk, dr, ds, ap, gl, gm, bC, gn, aJ, bD, dt, gp, aK, bE, du int32
	var dv, dw, dx, gq, ac, dy, ad, gr, dz, I, gs, dA, gt, dB, aL, gu int32
	var bF, dC, l, dD, bG, dE, dF, dG, dH, gv, aM, aN, aO, dI, bH, gw int32
	var J, K, dJ, dK, bI, gx, dL, gy, bJ, dM, gz, dN, bK, gA, dO, dP int32
	var dQ, dR, bL, gB, dS, gC, dT, dU, dV, L, gD, gE, s, w, N, gF int32
	var ae, dW, gG, aP, gH, gI, dX, dY, aq, gJ, gK, bM, aQ, gL, aR, bN int32
	var dZ, gM, aS, bO, d0, d1, d2, gN, af, ag, gO, d3, q, gP, d4, gQ int32
	var d5, aT, aU, h, d6, gR, n, gS, d7, d8, bP, d9, ea, eb, ec, gT int32
	var aV, aW, aX, ed, bQ, gU, O, P, ee, ef, bR, gV, eg, gW, bS, eh int32
	var gX, ei, bT, gY, ej, ek, el, em, bU, gZ, en, g0, eo, ep, eq, Q int32
	var x, R, g1, ah, er, g2, aY, g3, g4, es, et, ar, g5, g6, bV, g7 int32
	var aZ, bW, eu, g8, a0, bX, ev, ew, ex, g9, ai, aj, ha, ey, S, hb int32
	var ez, hc, eA, a1, hd, bY, eB, eC, ak, eD, al, t, T, a2, eE, am int32
	var eF, eG, he, eH, hf, hg, hh, bZ, b0, eI, eJ, b1, eK, eL, hi, eM int32
	var eN, eO, a3, hj, eP, eQ, eR, eS, eT, eU, hk, hl, eV, hm, eW, hn int32
	var ho, b2, a4, eX, b3, hp, eY, hq, hr, an, hs, ht, eZ int32
	var e0, e1, e2, hu, hv, hw, hx, e3, hy, hz, hA, as, e4, e5, e6 int64
	b4 = 0
	e7 = m.G0
	c = e7 - 224
	m.G0 = c
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 164
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25380808
	b5 = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = b5
	b6 = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = e8
	m.StepsLeft = b - 1
	e9 = Fn7583(m, l0, l2, c+172)
	a = m.M
	b = m.StepsLeft
	if e9 == b4 {
		an = b4
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fa = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if fa == 0 {
		goto ah
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if fd != 0 {
		goto ai
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	o = *(*int32)(unsafe.Add(a, uint32(ft+56)))
	V = o + 936
	fu = m.G0
	f = fu - 16
	m.G0 = f
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, f+2, fv)
	a = m.M
	b = m.StepsLeft
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(o+944))))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(f+10))))
	hu = *(*int64)(unsafe.Add(a, uint32(V)))
	hv = *(*int64)(unsafe.Add(a, uint32(f)+2))
	if base.B2i32(base.I64_extend_i32_u(fw^fx)&65535|(hu^hv) == 0) == 0 {
		goto aj
	}
ak:
	m.G0 = f + 16
	au = o + 946
	ci = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(o+954))))
	e3 = *(*int64)(unsafe.Add(a, _consts[16]))
	hy = *(*int64)(unsafe.Add(a, uint32(o)+946))
	if base.I64_extend_i32_u(ci^fA)&65535|(e3^hy) == 0 {
		goto al
	}
am:
	hA = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hA
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(au)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(fD)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	if fE != 0 {
		goto an
	}
	as = 2
ao:
	W = base.I32_wrap_i64(as)
	e4 = *(*int64)(unsafe.Add(a, _consts[17]))
	if int64(uint64(e4)>>32) == as {
		goto ap
	}
aq:
	e5 = *(*int64)(unsafe.Add(a, _consts[18]))
	if int64(uint64(e5)>>32) == as {
		goto ar
	}
as:
	e6 = *(*int64)(unsafe.Add(a, _consts[19]))
	if as != int64(uint64(e6)>>32) {
		goto q
	}
	ct = base.I32_wrap_i64(e6)
	bh = 0
	if W == bh {
		bl = bh
		goto P
	}
	bi = c + 88
	bj = ct
	cu = W
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cv == cw {
		goto au
	}
	bl = cv - cw
P:
	if bl == 0 {
		i = ct
		goto b
	}
q:
	i = 0
b:
	if i != 0 {
		goto av
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = fF
aw:
	if l3 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	fH = Fn2002(m, l0, bm)
	a = m.M
	b = m.StepsLeft
	an = fH
g:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25380808
	hs = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if b6 != eZ {
		goto ay
	}
az:
	m.G0 = c + 224
	m.StepsLeft = b
	return an
ah:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[20])))
	an = fc
	goto g
aA:
	an = 0
	goto g
av:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cy = c + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cy
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = X
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	fK = Fn5971(m, cy, l0, fJ)
	a = m.M
	b = m.StepsLeft
	if fK == X {
		b3 = X
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	av = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	if cz != 0 {
		goto aB
	}
	d = 2
aC:
	if l3 == 0 {
		goto aD
	}
	if 33 <= uint32(e) {
		goto aE
	}
	s = av
	w = 32
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	N = c + 220
	gF = m.G0
	ae = gF - 608
	m.G0 = ae
	if i != 0 {
		aq = i
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, _consts[21]))
	if dW == 0 {
		goto aG
	}
	aP = dW
aH:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	switch gH {
	case 0:
		aq = 8637602
		goto i
	case 1:
		goto aI
	case 2:
		goto aJ
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+176))
	U = *(*int32)(unsafe.Add(a, uint32(fe)))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	b8 = a5 & 1024
	ff = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ff == 2 {
		goto aK
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ca = a5 & 64
	if ca != 0 {
		goto aL
	}
	a6 = b9
aM:
	if b8 != 0 {
		goto aN
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	cb = fi
aO:
	if cb != 45 {
		bm = b7
		goto aw
	}
	cc = ca
	cd = b9
aP:
	if cc != 0 {
		goto aQ
	}
	at = cd
aR:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if b8 != 0 {
		goto aS
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	ce = fl
aT:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(fj)
	e0 = *(*int64)(unsafe.Add(a, _consts[17]))
	if e0&-4294967296 == 8589934592 {
		goto aU
	}
aV:
	e1 = *(*int64)(unsafe.Add(a, _consts[18]))
	if e1&-4294967296 == 8589934592 {
		goto aW
	}
aX:
	e2 = *(*int64)(unsafe.Add(a, _consts[19]))
	if e2&-4294967296 != 8589934592 {
		goto q
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	ch = base.I32_wrap_i64(e2)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if fq != fr {
		goto q
	}
	i = ch
	goto b
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cc = a5 & 64
	cd = fg
	goto aP
aL:
	a6 = U + 8
	goto aM
aN:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+2)))
	cb = fh
	goto aO
aQ:
	at = U + 8
	goto aR
aS:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	ce = fk
	goto aT
aU:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	cf = base.I32_wrap_i64(e0)
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if fm == fn {
		i = cf
		goto b
	}
	goto aV
aW:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	cg = base.I32_wrap_i64(e1)
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if fo == fp {
		i = cg
		goto b
	}
	goto aX
aj:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	*(*uint16)(unsafe.Add(a, uint32(V)+8)) = uint16(fy)
	hw = *(*int64)(unsafe.Add(a, uint32(f)+2))
	*(*int64)(unsafe.Add(a, uint32(V))) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(V)+10)) = hx
	fz = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(V)+18)) = uint16(fz)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	z = f + 12
	m.StepsLeft = b - 1
	Fn2303(m, o+972, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn1585(m, o+976, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn2303(m, o+980, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn1585(m, o+984, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn2303(m, o+988, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn1585(m, o+992, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn1585(m, o+996, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	m.StepsLeft = b - 1
	Fn1585(m, V - -64, z)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e3
	m.StepsLeft = b - 1
	fB = Fn7586(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto aA
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*uint16)(unsafe.Add(a, uint32(au)+8)) = uint16(fC)
	hz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(au))) = hz
	goto am
an:
	as = 3
	goto ao
ap:
	cj = base.I32_wrap_i64(e4)
	a7 = 0
	if W == a7 {
		bb = a7
		goto Q
	}
	a8 = c + 88
	a9 = cj
	ck = W
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cl == cm {
		goto aZ
	}
	bb = cl - cm
Q:
	if bb == 0 {
		i = cj
		goto b
	}
	goto aq
aZ:
	ba = 1
	cn = ck - ba
	if cn != 0 {
		a8 = a8 + ba
		a9 = a9 + ba
		ck = cn
		goto aY
	}
	bb = a7
	goto Q
ar:
	co = base.I32_wrap_i64(e5)
	bc = 0
	if W == bc {
		bg = bc
		goto R
	}
	bd = c + 88
	be = co
	cp = W
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cq == cr {
		goto a1
	}
	bg = cq - cr
R:
	if bg == 0 {
		i = co
		goto b
	}
	goto as
a1:
	bf = 1
	cs = cp - bf
	if cs != 0 {
		bd = bd + bf
		be = be + bf
		cp = cs
		goto a0
	}
	bg = bc
	goto R
au:
	bk = 1
	cx = cu - bk
	if cx != 0 {
		bi = bi + bk
		bj = bj + bk
		cu = cx
		goto at
	}
	bl = bh
	goto P
ax:
	m.StepsLeft = b - 1
	fG = Fn1999(m, l0, bm)
	a = m.M
	b = m.StepsLeft
	an = fG
	goto g
r:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if hp == 0 {
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eY == c+124 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
S:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	an = b3
	goto g
aB:
	d = cz
	goto aC
s:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eX == av {
		b3 = a4
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	b3 = a4
	goto r
a2:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = 0
	if al != 0 {
		goto a3
	}
	a2 = 2
a4:
	if uint32(t) <= 15 {
		goto a5
	}
	m.StepsLeft = b - 1
	hk = Fn330(m, a2, t)
	a = m.M
	b = m.StepsLeft
	if hk != 0 {
		goto t
	}
	if uint32(t) < 1073741823 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hl + eV
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hm - eV
	eW = T
a6:
	b2 = eW
T:
	a4 = b2
	goto s
a7:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	eD = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, eD, 1)
	a = m.M
	b = m.StepsLeft
	a4 = eD
	goto s
u:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a4 = 0
	goto s
h:
	if ak&1 == 0 {
		goto a2
	}
	switch ak&6 - 2 {
	case 0:
		goto u
	default:
		goto a7
	case 2:
		goto a8
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eC
	ak = 0
	goto h
aD:
	if 33 <= uint32(e) {
		goto a9
	}
	r = av
	u = 32
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	D = c + 220
	fV = m.G0
	Y = fV - 608
	m.G0 = Y
	if i != 0 {
		ao = i
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, _consts[21]))
	if cT == 0 {
		goto bb
	}
	az = cT
bc:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	switch fX {
	case 0:
		ao = 8637602
		goto j
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	j = c + 8
	if e != 1 {
		goto bf
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aw == c+24 {
		goto bg
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ax == 0 {
		goto bh
	}
	if 536870911 < uint32(ax) {
		goto v
	}
	ay = 1
	cF = ax << 2
	A = ax<<(uint(ay)%32) | base.B2i32(uint32(ay) < uint32(ay<<(uint(0-base.I32_clz(cF-ay))%32)-cF))
	B = aw
w:
	if c+24 == B {
		goto bi
	}
	cM = 1
	cN = A << (uint(cM) % 32)
	m.StepsLeft = b - 1
	cO = Fn1064(m, B, cN)
	a = m.M
	b = m.StepsLeft
	if cO != 0 {
		cR = cO
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs&1 == 0 {
		goto bj
	}
	cP = bs & -2
	fS = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	m.StepsLeft = b - 1
	cQ = Fn5610(m, fS, 2, cN, B, cP)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		cR = cQ
		goto V
	}
	C = 0
c:
	if C == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = fU
	u = fT
	goto ba
v:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if bo&1 != 0 {
		goto bk
	}
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(bo)+74)) = uint8(fM)
	C = 0
	goto c
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = cA + e
	if base.B2i32(uint32(bn) < uint32(cA))|base.B2i32(536870911 < uint32(bn)) != 0 {
		goto v
	}
	cB = 0
	cC = 1
	cD = (cB - base.I32_clz(bn<<(uint(cC)%32)-cC)) & 31
	if cD == cB {
		goto v
	}
	cE = 1
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = int32(uint32(cE<<(uint(cD)%32)) >> (uint(cE) % 32))
	B = fL
	goto w
bg:
	A = 64
	B = aw
	goto w
bh:
	A = 1
	B = aw
	goto w
bk:
	m.StepsLeft = b - 1
	Fn6732(m, bo&-2)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto c
W:
	C = cS
	goto c
bi:
	cG = A << 1
	m.StepsLeft = b - 1
	cH = Fn1061(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto bl
	}
	cK = B
	br = cH
bm:
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cL = fQ << 1
	if cL != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = br
	C = 1
	goto c
bl:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if bp&1 == 0 {
		goto bp
	}
	cI = bp & -2
	fO = *(*int32)(unsafe.Add(a, uint32(cI)+112))
	bq = 0
	m.StepsLeft = b - 1
	cJ = Fn5610(m, fO, bq, cG, bq, cI)
	a = m.M
	b = m.StepsLeft
	if cJ == bq {
		cS = 0
		goto W
	}
	fP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = fP
	br = cJ
	goto bm
bp:
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+73)) = uint8(fN)
	C = 0
	goto c
bn:
	base.MemoryCopy(m, br, cK, cL)
	goto bo
V:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cR
	cS = cM
	goto W
bj:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+73)) = uint8(fR)
	C = 0
	goto c
bq:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if c5 == 15 {
		goto br
	}
	bF = c5
bs:
	if bF == 7 {
		goto bt
	}
	dC = 5
bu:
	if 0 < bF {
		ak = dC
		goto h
	}
	eC = g
	goto U
j:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fZ != 0 {
		goto bv
	}
	bt = 1
bw:
	aA = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if aA < f1 {
		g = aA
		goto k
	}
	aB = 0
	if base.B2i32(d == aB)|base.B2i32(r == aB)&base.B2i32(u != aB)|base.B2i32(e < -1)|base.B2i32(u < aB) != 0 {
		aD = aA
		aE = 1
		goto x
	}
	if e == -1 {
		goto bx
	}
	aC = e
by:
	bv = 0
	cX = 1
	cY = u << (uint(cX) % 32)
	if base.B2i32(r == bv)|base.B2i32(base.B2i32(uint32(d) < uint32(r+cY))&base.B2i32(uint32(r) <= uint32(d)) == bv)&(base.B2i32(uint32(r) < uint32(d))|base.B2i32(uint32(d+aC<<(uint(cX)%32)) <= uint32(r))) == bv {
		goto bz
	}
	c0 = 0
	m.StepsLeft = b - 1
	f3 = Fn8897(m, bt, c0, r, u, d, aC, c0, D)
	a = m.M
	b = m.StepsLeft
	p = f3
y:
	if p < 0 {
		g = p
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < f5 {
		g = p
		goto k
	}
	if uint32(p) < uint32(u) {
		goto bA
	}
	if u == p {
		goto bB
	}
	c4 = 15
bC:
	aD = p
	aE = c4
x:
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	g = aD
k:
	m.G0 = Y + 608
	goto bq
bb:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	m.StepsLeft = b - 1
	fW = Fn8475(m, Y)
	a = m.M
	b = m.StepsLeft
	az = fW
	goto bc
bd:
	ao = az + 19
	goto j
be:
	fY = *(*int32)(unsafe.Add(a, uint32(az)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if cU != 0 {
		goto bD
	}
	cV = 8637602
bE:
	ao = cV
	goto j
bD:
	cV = cU
	goto bE
bv:
	m.StepsLeft = b - 1
	f0 = Fn8551(m, ao)
	a = m.M
	b = m.StepsLeft
	bt = f0
	goto bw
bx:
	bu = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = bu + 2
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bu))))
	if f2 != 0 {
		bu = cW
		goto bF
	}
	aC = (cW - 2) >> 1
	goto by
X:
	c1 = 0
	m.StepsLeft = b - 1
	aa = Fn8897(m, bt, c1, Z, u, d, aC, c1, D)
	a = m.M
	b = m.StepsLeft
	if r == Z {
		p = aa
		goto y
	}
	if base.B2i32(u < aa)|base.B2i32(aa <= 0) != 0 {
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < f4 {
		goto z
	}
	c2 = aa << 1
	if c2 == 0 {
		goto z
	}
	base.MemoryCopy(m, r, Z, c2)
z:
	if Z == Y {
		p = aa
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	p = aa
	goto y
bz:
	if uint32(u) < 301 {
		Z = Y
		goto X
	}
	m.StepsLeft = b - 1
	cZ = Fn1061(m, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		Z = cZ
		goto X
	}
	aD = aA
	aE = 7
	goto x
bA:
	c3 = 0
	*(*uint16)(unsafe.Add(a, uint32(r+p<<1))) = uint16(c3)
	f6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f6 == -124 {
		aD = p
		aE = c3
		goto x
	}
	g = p
	goto k
bB:
	c4 = -124
	goto bC
br:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(g) <= uint32(f7) {
		goto bG
	}
	k = c + 8
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c6 = g - f8
	if c6 != 1 {
		goto bH
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aF == c+24 {
		goto bI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aG == 0 {
		goto bJ
	}
	if 536870911 < uint32(aG) {
		goto A
	}
	aH = 1
	dc = aG << 2
	E = aG<<(uint(aH)%32) | base.B2i32(uint32(aH) < uint32(aH<<(uint(0-base.I32_clz(dc-aH))%32)-dc))
	F = aF
B:
	if c+24 == F {
		goto bK
	}
	dj = 1
	dk = E << (uint(dj) % 32)
	m.StepsLeft = b - 1
	dl = Fn1064(m, F, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		do = dl
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if bB&1 == 0 {
		goto bL
	}
	dm = bB & -2
	gg = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	m.StepsLeft = b - 1
	dn = Fn5610(m, gg, 2, dk, F, dm)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		do = dn
		goto Y
	}
	G = 0
d:
	if G == 0 {
		ak = 3
		goto h
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = c + 220
	gh = m.G0
	ab = gh - 608
	m.G0 = ab
	if i != 0 {
		ap = i
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, _consts[21]))
	if dq == 0 {
		goto bM
	}
	aI = dq
bN:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	switch gj {
	case 0:
		ap = 8637602
		goto l
	case 1:
		goto bO
	case 2:
		goto bP
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx&1 != 0 {
		goto bQ
	}
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+74)) = uint8(ga)
	G = 0
	goto d
bH:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bw = c7 + c6
	if base.B2i32(uint32(bw) < uint32(c7))|base.B2i32(536870911 < uint32(bw)) != 0 {
		goto A
	}
	c8 = 0
	c9 = 1
	da = (c8 - base.I32_clz(bw<<(uint(c9)%32)-c9)) & 31
	if da == c8 {
		goto A
	}
	db = 1
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = int32(uint32(db<<(uint(da)%32)) >> (uint(db) % 32))
	F = f9
	goto B
bI:
	E = 64
	F = aF
	goto B
bJ:
	E = 1
	F = aF
	goto B
bQ:
	m.StepsLeft = b - 1
	Fn6732(m, bx&-2)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto d
Z:
	G = dp
	goto d
bK:
	dd = E << 1
	m.StepsLeft = b - 1
	de = Fn1061(m, dd)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto bR
	}
	dh = F
	bA = de
bS:
	ge = *(*int32)(unsafe.Add(a, uint32(k)+8))
	di = ge << 1
	if di != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bA
	G = 1
	goto d
bR:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if by&1 == 0 {
		goto bV
	}
	df = by & -2
	gc = *(*int32)(unsafe.Add(a, uint32(df)+112))
	bz = 0
	m.StepsLeft = b - 1
	dg = Fn5610(m, gc, bz, dd, bz, df)
	a = m.M
	b = m.StepsLeft
	if dg == bz {
		dp = 0
		goto Z
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dh = gd
	bA = dg
	goto bS
bV:
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+73)) = uint8(gb)
	G = 0
	goto d
bT:
	base.MemoryCopy(m, bA, dh, di)
	goto bU
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = do
	dp = dj
	goto Z
bL:
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+73)) = uint8(gf)
	G = 0
	goto d
bW:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+220))
	bF = gu
	goto bs
l:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gl != 0 {
		goto bX
	}
	bC = 1
bY:
	gn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < gn {
		goto m
	}
	aJ = 0
	if base.B2i32(d == aJ)|base.B2i32(v == aJ)&base.B2i32(g != aJ)|base.B2i32(e < -1)|base.B2i32(g < aJ) != 0 {
		aL = 1
		goto C
	}
	if e == -1 {
		goto bZ
	}
	aK = e
b0:
	bE = 0
	du = 1
	dv = g << (uint(du) % 32)
	if base.B2i32(v == bE)|base.B2i32(base.B2i32(uint32(d) < uint32(v+dv))&base.B2i32(uint32(v) <= uint32(d)) == bE)&(base.B2i32(uint32(v) < uint32(d))|base.B2i32(uint32(d+aK<<(uint(du)%32)) <= uint32(v))) == bE {
		goto b1
	}
	dx = 0
	m.StepsLeft = b - 1
	gq = Fn8897(m, bC, dx, v, g, d, aK, dx, H)
	a = m.M
	b = m.StepsLeft
	I = gq
D:
	if I < 0 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < gs {
		goto m
	}
	if uint32(I) < uint32(g) {
		goto b2
	}
	if g == I {
		goto b3
	}
	dB = 15
b4:
	aL = dB
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = aL
m:
	m.G0 = ab + 608
	goto bW
bM:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	m.StepsLeft = b - 1
	gi = Fn8475(m, ab)
	a = m.M
	b = m.StepsLeft
	aI = gi
	goto bN
bO:
	ap = aI + 19
	goto l
bP:
	gk = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	if dr != 0 {
		goto b5
	}
	ds = 8637602
b6:
	ap = ds
	goto l
b5:
	ds = dr
	goto b6
bX:
	m.StepsLeft = b - 1
	gm = Fn8551(m, ap)
	a = m.M
	b = m.StepsLeft
	bC = gm
	goto bY
bZ:
	bD = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = bD + 2
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	if gp != 0 {
		bD = dt
		goto b7
	}
	aK = (dt - 2) >> 1
	goto b0
aa:
	dy = 0
	m.StepsLeft = b - 1
	ad = Fn8897(m, bC, dy, ac, g, d, aK, dy, H)
	a = m.M
	b = m.StepsLeft
	if v == ac {
		I = ad
		goto D
	}
	if base.B2i32(g < ad)|base.B2i32(ad <= 0) != 0 {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < gr {
		goto E
	}
	dz = ad << 1
	if dz == 0 {
		goto E
	}
	base.MemoryCopy(m, v, ac, dz)
E:
	if ac == ab {
		I = ad
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	I = ad
	goto D
b1:
	if uint32(g) < 301 {
		ac = ab
		goto aa
	}
	m.StepsLeft = b - 1
	dw = Fn1061(m, dv)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		ac = dw
		goto aa
	}
	aL = 7
	goto C
b2:
	dA = 0
	*(*uint16)(unsafe.Add(a, uint32(v+I<<1))) = uint16(dA)
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if gt == -124 {
		aL = dA
		goto C
	}
	goto m
b3:
	dB = -124
	goto b4
bt:
	dC = 3
	goto bu
aE:
	l = c + 8
	if e != 1 {
		goto b8
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM == c+24 {
		goto b9
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aN == 0 {
		goto ca
	}
	if 536870911 < uint32(aN) {
		goto F
	}
	aO = 1
	dI = aN << 2
	J = aN<<(uint(aO)%32) | base.B2i32(uint32(aO) < uint32(aO<<(uint(0-base.I32_clz(dI-aO))%32)-dI))
	K = aM
G:
	if c+24 == K {
		goto cb
	}
	dP = 1
	dQ = J << (uint(dP) % 32)
	m.StepsLeft = b - 1
	dR = Fn1064(m, K, dQ)
	a = m.M
	b = m.StepsLeft
	if dR != 0 {
		dU = dR
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if bL&1 == 0 {
		goto cc
	}
	dS = bL & -2
	gC = *(*int32)(unsafe.Add(a, uint32(dS)+112))
	m.StepsLeft = b - 1
	dT = Fn5610(m, gC, 2, dQ, K, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		dU = dT
		goto ab
	}
	L = 0
e:
	if L == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = gE
	w = gD
	goto aF
F:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH&1 != 0 {
		goto cd
	}
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+74)) = uint8(gw)
	L = 0
	goto e
b8:
	dD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = dD + e
	if base.B2i32(uint32(bG) < uint32(dD))|base.B2i32(536870911 < uint32(bG)) != 0 {
		goto F
	}
	dE = 0
	dF = 1
	dG = (dE - base.I32_clz(bG<<(uint(dF)%32)-dF)) & 31
	if dG == dE {
		goto F
	}
	dH = 1
	gv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = int32(uint32(dH<<(uint(dG)%32)) >> (uint(dH) % 32))
	K = gv
	goto G
b9:
	J = 64
	K = aM
	goto G
ca:
	J = 1
	K = aM
	goto G
cd:
	m.StepsLeft = b - 1
	Fn6732(m, bH&-2)
	a = m.M
	b = m.StepsLeft
	L = 0
	goto e
ac:
	L = dV
	goto e
cb:
	dJ = J << 1
	m.StepsLeft = b - 1
	dK = Fn1061(m, dJ)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		goto ce
	}
	dN = K
	bK = dK
cf:
	gA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dO = gA << 1
	if dO != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bK
	L = 1
	goto e
ce:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if bI&1 == 0 {
		goto ci
	}
	dL = bI & -2
	gy = *(*int32)(unsafe.Add(a, uint32(dL)+112))
	bJ = 0
	m.StepsLeft = b - 1
	dM = Fn5610(m, gy, bJ, dJ, bJ, dL)
	a = m.M
	b = m.StepsLeft
	if dM == bJ {
		dV = 0
		goto ac
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dN = gz
	bK = dM
	goto cf
ci:
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+73)) = uint8(gx)
	L = 0
	goto e
cg:
	base.MemoryCopy(m, bK, dN, dO)
	goto ch
ab:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dU
	dV = dP
	goto ac
cc:
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+73)) = uint8(gB)
	L = 0
	goto e
cj:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if d6 == 15 {
		goto ck
	}
	bY = d6
cl:
	if bY == 7 {
		goto cm
	}
	eB = 5
cn:
	if 0 < bY {
		ak = eB
		goto h
	}
	eC = h
	goto U
i:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if gJ != 0 {
		goto co
	}
	bM = 1
cp:
	aQ = 0
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if aQ < gL {
		h = aQ
		goto n
	}
	aR = 0
	if base.B2i32(d == aR)|base.B2i32(s == aR)&base.B2i32(w != aR)|base.B2i32(e < -1)|base.B2i32(w < aR) != 0 {
		aT = aQ
		aU = 1
		goto H
	}
	if e == -1 {
		goto cq
	}
	aS = e
cr:
	bO = 0
	d0 = 1
	d1 = w << (uint(d0) % 32)
	if base.B2i32(s == bO)|base.B2i32(base.B2i32(uint32(d) < uint32(s+d1))&base.B2i32(uint32(s) <= uint32(d)) == bO)&(base.B2i32(uint32(s) < uint32(d))|base.B2i32(uint32(d+aS<<(uint(d0)%32)) <= uint32(s))) == bO {
		goto cs
	}
	m.StepsLeft = b - 1
	gN = Fn8900(m, bM, s, w, d, aS, N)
	a = m.M
	b = m.StepsLeft
	q = gN
I:
	if q < 0 {
		h = q
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < gP {
		h = q
		goto n
	}
	if uint32(q) < uint32(w) {
		goto ct
	}
	if w == q {
		goto cu
	}
	d5 = 15
cv:
	aT = q
	aU = d5
H:
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	h = aT
n:
	m.G0 = ae + 608
	goto cj
aG:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	m.StepsLeft = b - 1
	gG = Fn8475(m, ae)
	a = m.M
	b = m.StepsLeft
	aP = gG
	goto aH
aI:
	aq = aP + 19
	goto i
aJ:
	gI = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	if dX != 0 {
		goto cw
	}
	dY = 8637602
cx:
	aq = dY
	goto i
cw:
	dY = dX
	goto cx
co:
	m.StepsLeft = b - 1
	gK = Fn8551(m, aq)
	a = m.M
	b = m.StepsLeft
	bM = gK
	goto cp
cq:
	bN = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = bN + 2
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(d+bN))))
	if gM != 0 {
		bN = dZ
		goto cy
	}
	aS = (dZ - 2) >> 1
	goto cr
ad:
	m.StepsLeft = b - 1
	ag = Fn8900(m, bM, af, w, d, aS, N)
	a = m.M
	b = m.StepsLeft
	if s == af {
		q = ag
		goto I
	}
	if base.B2i32(w < ag)|base.B2i32(ag <= 0) != 0 {
		goto J
	}
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < gO {
		goto J
	}
	d3 = ag << 1
	if d3 == 0 {
		goto J
	}
	base.MemoryCopy(m, s, af, d3)
J:
	if af == ae {
		q = ag
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	q = ag
	goto I
cs:
	if uint32(w) < 301 {
		af = ae
		goto ad
	}
	m.StepsLeft = b - 1
	d2 = Fn1061(m, d1)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		af = d2
		goto ad
	}
	aT = aQ
	aU = 7
	goto H
ct:
	d4 = 0
	*(*uint16)(unsafe.Add(a, uint32(s+q<<1))) = uint16(d4)
	gQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if gQ == -124 {
		aT = q
		aU = d4
		goto H
	}
	h = q
	goto n
cu:
	d5 = -124
	goto cv
ck:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h) <= uint32(gR) {
		goto cz
	}
	n = c + 8
	gS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d7 = h - gS
	if d7 != 1 {
		goto cA
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aV == c+24 {
		goto cB
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aW == 0 {
		goto cC
	}
	if 536870911 < uint32(aW) {
		goto K
	}
	aX = 1
	ed = aW << 2
	O = aW<<(uint(aX)%32) | base.B2i32(uint32(aX) < uint32(aX<<(uint(0-base.I32_clz(ed-aX))%32)-ed))
	P = aV
L:
	if c+24 == P {
		goto cD
	}
	ek = 1
	el = O << (uint(ek) % 32)
	m.StepsLeft = b - 1
	em = Fn1064(m, P, el)
	a = m.M
	b = m.StepsLeft
	if em != 0 {
		ep = em
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if bU&1 == 0 {
		goto cE
	}
	en = bU & -2
	g0 = *(*int32)(unsafe.Add(a, uint32(en)+112))
	m.StepsLeft = b - 1
	eo = Fn5610(m, g0, 2, el, P, en)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		ep = eo
		goto ae
	}
	Q = 0
f:
	if Q == 0 {
		ak = 3
		goto h
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = c + 220
	g1 = m.G0
	ah = g1 - 608
	m.G0 = ah
	if i != 0 {
		ar = i
		goto o
	}
	er = *(*int32)(unsafe.Add(a, _consts[21]))
	if er == 0 {
		goto cF
	}
	aY = er
cG:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	switch g3 {
	case 0:
		ar = 8637602
		goto o
	case 1:
		goto cH
	case 2:
		goto cI
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ&1 != 0 {
		goto cJ
	}
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+74)) = uint8(gU)
	Q = 0
	goto f
cA:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = d8 + d7
	if base.B2i32(uint32(bP) < uint32(d8))|base.B2i32(536870911 < uint32(bP)) != 0 {
		goto K
	}
	d9 = 0
	ea = 1
	eb = (d9 - base.I32_clz(bP<<(uint(ea)%32)-ea)) & 31
	if eb == d9 {
		goto K
	}
	ec = 1
	gT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = int32(uint32(ec<<(uint(eb)%32)) >> (uint(ec) % 32))
	P = gT
	goto L
cB:
	O = 64
	P = aV
	goto L
cC:
	O = 1
	P = aV
	goto L
cJ:
	m.StepsLeft = b - 1
	Fn6732(m, bQ&-2)
	a = m.M
	b = m.StepsLeft
	Q = 0
	goto f
af:
	Q = eq
	goto f
cD:
	ee = O << 1
	m.StepsLeft = b - 1
	ef = Fn1061(m, ee)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto cK
	}
	ei = P
	bT = ef
cL:
	gY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ej = gY << 1
	if ej != 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bT
	Q = 1
	goto f
cK:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR&1 == 0 {
		goto cO
	}
	eg = bR & -2
	gW = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	bS = 0
	m.StepsLeft = b - 1
	eh = Fn5610(m, gW, bS, ee, bS, eg)
	a = m.M
	b = m.StepsLeft
	if eh == bS {
		eq = 0
		goto af
	}
	gX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ei = gX
	bT = eh
	goto cL
cO:
	gV = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+73)) = uint8(gV)
	Q = 0
	goto f
cM:
	base.MemoryCopy(m, bT, ei, ej)
	goto cN
ae:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ep
	eq = ek
	goto af
cE:
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+73)) = uint8(gZ)
	Q = 0
	goto f
cP:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+220))
	bY = hd
	goto cl
o:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if g5 != 0 {
		goto cQ
	}
	bV = 1
cR:
	g7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 < g7 {
		goto p
	}
	aZ = 0
	if base.B2i32(d == aZ)|base.B2i32(x == aZ)&base.B2i32(h != aZ)|base.B2i32(e < -1)|base.B2i32(h < aZ) != 0 {
		a1 = 1
		goto M
	}
	if e == -1 {
		goto cS
	}
	a0 = e
cT:
	bX = 0
	ev = 1
	ew = h << (uint(ev) % 32)
	if base.B2i32(x == bX)|base.B2i32(base.B2i32(uint32(d) < uint32(x+ew))&base.B2i32(uint32(x) <= uint32(d)) == bX)&(base.B2i32(uint32(x) < uint32(d))|base.B2i32(uint32(d+a0<<(uint(ev)%32)) <= uint32(x))) == bX {
		goto cU
	}
	m.StepsLeft = b - 1
	g9 = Fn8900(m, bV, x, h, d, a0, R)
	a = m.M
	b = m.StepsLeft
	S = g9
N:
	if S < 0 {
		goto p
	}
	hb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 < hb {
		goto p
	}
	if uint32(S) < uint32(h) {
		goto cV
	}
	if h == S {
		goto cW
	}
	eA = 15
cX:
	a1 = eA
M:
	*(*int32)(unsafe.Add(a, uint32(R))) = a1
p:
	m.G0 = ah + 608
	goto cP
cF:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	m.StepsLeft = b - 1
	g2 = Fn8475(m, ah)
	a = m.M
	b = m.StepsLeft
	aY = g2
	goto cG
cH:
	ar = aY + 19
	goto o
cI:
	g4 = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	es = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	if es != 0 {
		goto cY
	}
	et = 8637602
cZ:
	ar = et
	goto o
cY:
	et = es
	goto cZ
cQ:
	m.StepsLeft = b - 1
	g6 = Fn8551(m, ar)
	a = m.M
	b = m.StepsLeft
	bV = g6
	goto cR
cS:
	bW = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = bW + 2
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bW))))
	if g8 != 0 {
		bW = eu
		goto c0
	}
	a0 = (eu - 2) >> 1
	goto cT
ag:
	m.StepsLeft = b - 1
	aj = Fn8900(m, bV, ai, h, d, a0, R)
	a = m.M
	b = m.StepsLeft
	if x == ai {
		S = aj
		goto N
	}
	if base.B2i32(h < aj)|base.B2i32(aj <= 0) != 0 {
		goto O
	}
	ha = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 < ha {
		goto O
	}
	ey = aj << 1
	if ey == 0 {
		goto O
	}
	base.MemoryCopy(m, x, ai, ey)
O:
	if ai == ah {
		S = aj
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	S = aj
	goto N
cU:
	if uint32(h) < 301 {
		ai = ah
		goto ag
	}
	m.StepsLeft = b - 1
	ex = Fn1061(m, ew)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		ai = ex
		goto ag
	}
	a1 = 7
	goto M
cV:
	ez = 0
	*(*uint16)(unsafe.Add(a, uint32(x+S<<1))) = uint16(ez)
	hc = *(*int32)(unsafe.Add(a, uint32(R)))
	if hc == -124 {
		a1 = ez
		goto M
	}
	goto p
cW:
	eA = -124
	goto cX
cm:
	eB = 3
	goto cn
a3:
	a2 = al
	goto a4
t:
	m.StepsLeft = b - 1
	ho = Fn5975(m, l0, al, t, T)
	a = m.M
	b = m.StepsLeft
	b2 = ho
	goto T
a:
	m.StepsLeft = b - 1
	hn = Fn5976(m, l0, al, t, T)
	a = m.M
	b = m.StepsLeft
	b2 = hn
	goto T
a5:
	if t == 0 {
		goto t
	}
	eE = t & 3
	if 4 <= uint32(t) {
		goto c1
	}
	eI = T
	eJ = T
c2:
	b1 = a2 + eJ<<1
	eK = eI
	eL = eE
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	eM = hi | eK
	eN = eL - 1
	if eN != 0 {
		b1 = b1 + 2
		eK = eM
		eL = eN
		goto c3
	}
	eO = eM
c4:
	if uint32(eO&65535) <= 255 {
		goto t
	}
	if 2 < uint32(t) {
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eP = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[12])))
	if t == 1 {
		goto c5
	}
	if 127 < uint32(a3) {
		goto a
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[14]))))
	if eQ == 255 {
		goto a
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	if 127 < uint32(eR) {
		goto a
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[14]))))
	if eS == 255 {
		goto a
	}
	eT = eP + eQ<<8 + eS<<2
c6:
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU != 0 {
		eW = eU
		goto a6
	}
	goto a
c1:
	am = a2
	eF = T
	eG = T
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint16)(unsafe.Add(a, uint32(am+6))))
	eH = 4
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(am+eH))))
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(am+2))))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bZ = he | (hf | (hg | (hh | eF)))
	b0 = eG + eH
	if t&12 != b0 {
		am = am + 8
		eF = bZ
		eG = b0
		goto c7
	}
	if eE == 0 {
		eO = bZ
		goto c4
	}
	eI = bZ
	eJ = b0
	goto c2
c5:
	if 255 < uint32(a3) {
		goto a
	}
	eT = eP + a3<<2 + 16384
	goto c6
ay:
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
	goto az
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, at, b, au, z, f, A, h, B, av, aw, ax, ay, C, az, D int32
	var i, aA, E, aB, aC, g, F, aD, aE, aF, aG, aH, aI, aJ, aK, G int32
	var n, aL, aM, H, aN, I, o, aO, aP, J, aQ, aR, e, K, p, aS int32
	var L, q, N, aT, aU, O, aV, aW, r, aX, aY, P, aZ, a0, a1, a2 int32
	var a3, Q, a4, s, R, S, t, T, a5, a6, a7, a8, u, U, a9, ba int32
	var V, bb, W, X, bc, Y, bd, be, Z, aa, bf, d, bg, ab, bh, bi int32
	var j, bj, ac, bk, bl, v, bm, bn, ad, bo, ae, af, bp, bq, ag, br int32
	var bs, bt, bu, bv, bw, ah, bx, ai, by, aj, w, x, bz, bA, ak, bB int32
	var bC, al, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, am, k, bO int32
	var bP, an, bQ, bR, ao int32
	var bS, bT, ap, aq, ar, y, bU, bV, bW, as, bX, bY int64
	l = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS != -506806140923 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = b + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	A = b + 96
	h = l2 + 16
	B = *(*int32)(unsafe.Add(a, uint32(h+l1<<3)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != av {
		goto e
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	az = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	D = b + 16
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25394792, A, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	if i == C {
		k = l
		goto b
	}
	if l1 != 0 {
		goto g
	}
	E = 8637704
h:
	bT = *(*int64)(unsafe.Add(a, uint32(E)))
	if bT&-17179869184 != -532575944704 {
		goto i
	}
	am = i
j:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(am) | -498216206336
	k = 1
b:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	an = k
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	ao = an
l:
	m.G0 = b + 128
	m.StepsLeft = c
	return ao
m:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8467415
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	ao = l
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	m.StepsLeft = c - 1
	aw = Fn6852(m, l0, b+24, 42, A)
	a = m.M
	c = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if aw == 0 {
		an = l
		goto k
	}
	goto f
g:
	E = h
	goto h
i:
	if l1 == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+340))
	if g != aF {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)+1128))
	if aG != 0 {
		goto n
	}
o:
	aq = *(*int64)(unsafe.Add(a, uint32(h)))
	if aq&-4294967296 != -498216206336 {
		goto a
	}
	e = base.I32_wrap_i64(aq)
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if aS != 25358736 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = L - 16
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if N != aT {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aU&128 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(O)+968))
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)+72))
	r = *(*int32)(unsafe.Add(a, uint32(aW+56)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+872))
	if K != aX {
		goto p
	}
	s = N
	R = L
q:
	if s == 0 {
		goto r
	}
	S = s
	t = R
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = *(*int64)(unsafe.Add(a, uint32(t)))
	if ar&-4294967296 != -498216206336 {
		goto a
	}
	T = base.I32_wrap_i64(ar)
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 25358736 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = a8 - 16
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.B2i32(U != a9)|base.B2i32(uint32(U) < 2) != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if ba&128 != 0 {
		goto a
	}
	V = S - 1
	if V != 0 {
		S = V
		t = t + 8
		goto s
	}
r:
	as = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	ah = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 16
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(by-12)))
	if aj != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
c:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	am = bN
	goto j
a:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 36
	y = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25362028
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	X = 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	bU = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV | -498216206336
	Y = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	Z = be + 2016
	aa = 16
	bf = m.G0
	d = bf - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+X)))
	j = *(*int32)(unsafe.Add(a, uint32(bi)+844))
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = c - 1
	Fn6985(m, d+24, j, l0, bj)
	a = m.M
	c = m.StepsLeft
	ac = d + aa
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bk != 0 {
		goto u
	}
	af = 0
	m.StepsLeft = c - 1
	bp = Fn6640(m, l0, ab+72, Z, ac)
	a = m.M
	c = m.StepsLeft
	if bp == af {
		ag = af
		goto v
	}
w:
	m.StepsLeft = c - 1
	bq = Fn5157(m, l0, ac, b+120, b+aa, b+48, 0)
	a = m.M
	c = m.StepsLeft
	ag = bq
v:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	m.G0 = d + 32
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if ag != 0 {
		goto c
	}
	k = W
	goto b
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+1636))
	m.StepsLeft = c - 1
	Fn6985(m, D, g, l0, aJ)
	a = m.M
	c = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aK == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G&24 != 0 {
		goto a
	}
	n = int32(uint32(G) >> 8)
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	H = int32(uint32(aM)>>6) & 31
	if uint32(n) < uint32(H) {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = aN + (n-H)<<3
y:
	ap = *(*int64)(unsafe.Add(a, uint32(I)))
	if ap&-4294967296 != -498216206336 {
		goto a
	}
	o = base.I32_wrap_i64(ap)
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(J != 25515568)&base.B2i32(J != 25515592) != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if aQ&96 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if aR != 1307 {
		goto a
	}
	goto o
x:
	I = g + n<<3 + 16
	goto y
p:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aY == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if P == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aZ != P {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+16, e, a2|4)
	a = m.M
	c = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a3 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	s = a4
	R = Q
	goto q
u:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = int32(uint32(bl) >> 8)
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ad = int32(uint32(bn)>>6) & 31
	if uint32(v) < uint32(ad) {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = bo + (v-ad)<<3
A:
	bW = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bW
	goto w
z:
	ae = j + v<<3 + 16
	goto A
t:
	w = aj - 1
	x = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(bA+x)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bX = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bY = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	m.StepsLeft = c - 1
	al = Fn2370(m, l0, b+84, b+24, b+120)
	a = m.M
	c = m.StepsLeft
	if al == 0 {
		goto C
	}
	if w != 0 {
		w = w - 1
		x = x + 8
		goto B
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if al != 0 {
		goto c
	}
	k = 0
	goto b
}
func Fn2427(m *base.Module, l0 int32, l1 int32) {
	var z uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bI, c, A, bJ, bK, bL, B, bM, bN, bO, bP, bQ, bR, bS, C, bT int32
	var bU, bV, bW, bX, bY, bZ, D, p, b0, aw, b1, ax, ay, d, b2, b3 int32
	var b4, b5, E, az, aA, b6, aB, aC, F, aD, G, aE, b7, aF, aG, aH int32
	var aI, b8, aJ, H, I, b9, aK, ca, aL, aM, aN, J, aO, K, aP, cb int32
	var aQ, aR, aS, aT, cc, aU, L, N, O, q, aV, cd, aW, aX, r, ce int32
	var aY, aZ, a0, a1, P, Q, R, S, T, cf, U, s, cg, V, W, ch int32
	var a2, a3, ci, cj, a4, ck, cl, a5, cm, cn, co, cp, X, cq, cr, a6 int32
	var cs, ct, a7, f, cu, t, j, Y, cv, k, l, cw, u, Z, cx, g int32
	var aa, cy, cz, cA, ab, cB, cC, a8, ac, cD, cE, e, a9, ba, ad, bb int32
	var bc, bd, ae, cF, be, bf, bg, v, af, bh, ag, ah, bi, bj, ai, bk int32
	var bl, bm, aj, bn, ak, al, am, cG, bo, bp, an, cH, bq, br, cI, cJ int32
	var ao, ap, bs, n, h, cK, o, cL, bt, i, bu, cM, cN, bv, bw, cO int32
	var aq, bx, by, cP, cQ, w, cR, bz, bA, cS, ar, cT, cU, cV, cW, bB int32
	var bC, cX, cY, bD, cZ, c0, bE, c1, c2, c3, c4, as, c5, c6, bF, c7 int32
	var c8, bG, c9, x, at, da, au, db, y, bH, dc, dd, av, de int64
	_, _, _, _, _, _, _, _ = bL, b5, cg, cq, cs, cV, c5, c7
	bI = m.G0
	c = bI - 96
	m.G0 = c
	A = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, l1, A, 8460644)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bM != 1 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if bN != 0 {
		goto c
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bO)
c:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bP != 0 {
		goto m
	}
	C = B
n:
	if C == 0 {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if bT != 1 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if bU != 0 {
		goto d
	}
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(bV)
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bW != 8 {
		goto o
	}
p:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bZ == 0 {
		goto q
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ct == 0 {
		goto a
	}
	a7 = 32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto r
	}
	t = 0
s:
	j = f + t<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	Y = j + t<<4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if f == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(cv) {
		u = j
		Z = f
		goto h
	}
	k = t<<2 + f + 16
	l = f + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y) <= uint32(k) {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cw) < 2 {
		k = k + 16
		l = l + 4
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	u = k
	Z = l
h:
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + a7
	if u != Y {
		goto w
	}
x:
	o = c + 8
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if cL != 1 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+16))
	de = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = de + 256
	i = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	bv = 32 - cN
	bw = int32(1) << (uint(bv) % 32)
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cO != 0 {
		goto y
	}
	aq = 0
z:
	if uint32(bu+cM) < uint32(int32(uint32(aq*3)>>2)) {
		goto e
	}
	bx = 2
	if uint32(bu) < uint32(int32(uint32(aq)>>(uint(bx)%32))) {
		goto A
	}
	by = bw
B:
	m.StepsLeft = b - 1
	cP = Fn2367(m, i, by)
	a = m.M
	b = m.StepsLeft
	if cP != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2442(m, i)
	a = m.M
	b = m.StepsLeft
e:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if cQ != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bz = cR << 2
	if 12 <= uint32(bz) {
		goto C
	}
	ar = 4
D:
	cT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cT == 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if int32(uint32(ar)>>(uint(32-cU)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn2367(m, w, ar)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, l0+48, 8517657)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	C = bS
	goto n
o:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, l0+72, 8430827)
	a = m.M
	b = m.StepsLeft
	goto p
E:
	cW = m.G1
	bB = 40
	*(*int32)(unsafe.Add(a, uint32(cW+bB))) = ay
	bC = 8530256
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX+bB)))
	m.StepsLeft = b - 1
	bD = Fn927(m, cY)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, _consts[23]))
	if cZ < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	c0 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bE = c0
G:
	c1 = *(*int32)(unsafe.Add(a, _consts[24]))
	c2 = *(*int32)(unsafe.Add(a, _consts[25]))
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if c3 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	c4 = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	as = 25925896
	m.StepsLeft = b - 1
	c5 = Fn985(m, bC, c4, 1, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, as)
	a = m.M
	b = m.StepsLeft
H:
	m.StepsLeft = b - 1
	c6 = Fn1018(m, bD)
	a = m.M
	b = m.StepsLeft
	bF = 25925896
	m.StepsLeft = b - 1
	c7 = Fn985(m, bD, c6, 1, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[25])) = c2
	*(*int32)(unsafe.Add(a, _consts[24])) = c1
	if base.B2i32(bE == 0) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
K:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	if uint32(D) <= uint32(p) {
		goto a
	}
	b0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+20)), base.Ui32(p), base.Ui32(D)))
	if b0 != p {
		goto K
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if aw == 3 {
		goto L
	}
	d = D
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b2 == 0 {
		goto N
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = E + 832
	if p == 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	if l0 == b9 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(aK)+1748))
	if ca != l0 {
		goto Q
	}
	aL = aK + 1748
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM&1 != 0 {
		goto S
	}
	aN = aM & -2
T:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
Q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = -2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(J&aO)+4)) = K | J&aP
	*(*int32)(unsafe.Add(a, uint32(K&aO)+8)) = J | K&aP
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cb == 2 {
		goto U
	}
	aQ = 3544
V:
	aR = az + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = -2
	L = cc & aU
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N&aU)+8)) = N&1 | l0
b:
	if aw != 3 {
		goto a
	}
	O = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = q & 128
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = q & 15
	if aW == O {
		Q = O
		R = O
		goto f
	}
	aX = m.G1
	r = aX + 52
	ce = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ce != aY&1073741823 {
		V = 63
		goto g
	}
	if q&3 != 1 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aZ == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aZ - 1
	W = 0
X:
	if W == 0 {
		goto a
	}
	ch = m.G1
	a2 = 40
	*(*int32)(unsafe.Add(a, uint32(ch+a2))) = W
	a3 = 8530192
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci+a2)))
	m.StepsLeft = b - 1
	a4 = Fn927(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, _consts[23]))
	if ck < 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	cl = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a5 = cl
Z:
	cm = *(*int32)(unsafe.Add(a, _consts[24]))
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	co = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if co == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	cp = Fn1018(m, a3)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	cq = Fn985(m, a3, cp, 1, X)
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
aa:
	m.StepsLeft = b - 1
	cr = Fn1018(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = 25925896
	m.StepsLeft = b - 1
	cs = Fn985(m, a4, cr, 1, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[25])) = cn
	*(*int32)(unsafe.Add(a, _consts[24])) = cm
	if base.B2i32(a5 == 0) == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = b1 + 5304
	m.StepsLeft = b - 1
	ay = Fn1044(m, ax)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto E
	}
	d = ax
	goto M
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+32))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+1744))
	if b6 == l0 {
		goto ad
	}
ae:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = -2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(F&aD)+4)) = G | F&aE
	*(*int32)(unsafe.Add(a, uint32(G&aD)+8)) = F | G&aE
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if b7 == 2 {
		goto af
	}
	aF = 3544
ag:
	aG = az + aF
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aJ = -2
	H = b8 & aJ
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I&aJ)+8)) = I&1 | l0
	goto b
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aB&1 != 0 {
		goto ai
	}
	aC = aB & -2
aj:
	*(*int32)(unsafe.Add(a, uint32(aA)+1744)) = aC
	goto ae
ai:
	aC = 0
	goto aj
af:
	aF = 3540
	goto ag
ah:
	aI = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aG))) = l0
	goto b
P:
	aL = E + 4376
	goto R
S:
	aN = 0
	goto T
U:
	aQ = 3540
	goto V
W:
	aT = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aR))) = l0
	goto b
g:
	W = V
	goto X
f:
	S = d + 4
ak:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	cf = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(T), base.Ui32(Q)))
	if T != cf {
		goto ak
	}
	U = 0
	if base.B2i32(aW == U)|base.B2i32(aV == U) == U {
		goto al
	}
am:
	s = 0
	if base.B2i32(cd == s)&base.B2i32(s <= T) != 0 {
		V = s
		goto g
	}
	cg = base.AtomicNotify(m, S, int32(0), int32(1))
	V = s
	goto g
i:
	if aV != 0 {
		goto an
	}
ao:
	a0 = aY << 1 & (q << 29) >> 31 & 2147483647
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	if P == aX+124 {
		Q = a0
		R = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(P-4))) = a1
	Q = a0
	R = r
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = d + 16
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = 0
	goto am
Y:
	a5 = 0
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ac
r:
	t = int32(1) << (uint(a7-cu) % 32)
	goto s
t:
	u = j
	Z = 0
	goto h
w:
	g = u
	aa = Z
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 8500832
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = c8
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	m.StepsLeft = b - 1
	Fn3522(m, c+56, c+80, c+44)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if cz == 0 {
		goto j
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if bG == c9 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bG
j:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cA != 3 {
		ao = g
		ap = aa
		goto k
	}
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	ab = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cB == ab {
		goto aq
	}
	a8 = ab
	ac = ab
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8397195
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = x
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 79
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 92
	m.StepsLeft = b - 1
	Fn3522(m, c+56, c+80, c+44)
	a = m.M
	b = m.StepsLeft
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if cE == 0 {
		au = x
		goto l
	}
	at = *(*int64)(unsafe.Add(a, uint32(c)+56))
	da = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if at == da {
		au = x
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	au = at
l:
	if ac != 0 {
		goto as
	}
at:
	db = *(*int64)(unsafe.Add(a, uint32(g)))
	if db == au {
		ao = g
		ap = aa
		goto k
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = 32
	ba = c + a9
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ad))) = bH
	dc = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = bH
	dd = *(*int64)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Fn2366(m, e, c)
	a = m.M
	b = m.StepsLeft
	av = *(*int64)(unsafe.Add(a, uint32(ba)))
	bb = base.I32_wrap_i64(av)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bd = a9 - bc
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if av&-4294967296 == -485331304448 {
		goto au
	}
	be = -1640531527
	bf = (base.I32_wrap_i64(int64(uint64(av)>>32)) ^ base.I32_rotl(bb*be, int32(5))) * be
av:
	bg = bf * -1640531527
	if uint32(bg) <= 1 {
		goto aw
	}
	v = bg & -2
ax:
	af = int32(uint32(v) >> (uint(bc) % 32))
	bh = 2
	ag = ae + af<<(uint(bh)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ah) < uint32(bh) {
		goto ay
	}
	bj = -1
	ai = 1
	bk = ah
	bl = ag
	bm = af
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk | aj
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = (ai + bm) & int32(int64(bj<<(uint(bd)%32))^int64(bj))
	al = bn + ak<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(aj) < uint32(am) {
		ai = ai + aj
		bk = am
		bl = al
		bm = ak
		goto az
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bo = am
	bp = al
	an = bn + int32(1)<<(uint(32-cG)%32)<<2 + ak<<4
aA:
	if bo == 1 {
		goto aB
	}
	br = v
aC:
	*(*int32)(unsafe.Add(a, uint32(bp))) = br
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(an))) = dd
	cI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cI + 1
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(cJ)
	ao = base.I32_wrap_i64(y)
	ap = base.I32_wrap_i64(int64(uint64(y) >> 32))
k:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = ap + 4
	h = ao + 16
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bs) <= uint32(h) {
		goto aE
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(cK) < 2 {
		n = n + 4
		h = h + 16
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h != bs {
		g = h
		aa = n
		goto ap
	}
	goto x
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	a8 = cC
	ac = l1
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(ac)+104)) = a8
	goto at
au:
	cF = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bf = cF
	goto av
aw:
	v = -2
	goto ax
ay:
	if ae != 0 {
		goto aF
	}
	bi = 0
aG:
	bo = ah
	bp = ag
	an = ae + bi<<2 + af<<4
	goto aA
aF:
	bi = int32(1) << (uint(bd) % 32)
	goto aG
aB:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cH - bq
	br = v | bq
	goto aC
y:
	aq = bw
	goto z
A:
	by = bx << (uint(bv) % 32)
	goto B
C:
	bA = 1
	cS = base.I32_div_u_s(bz|2, int32(3))
	ar = bA << (uint(0-base.I32_clz(cS-bA)) % 32)
	goto D
F:
	bE = 0
	goto G
I:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn2807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bj, d, am, bk, bl, bm, an, bn, bo, bp, bq, br, ao, ap, aq int32
	var ar, as, at, f, au, t, P, av, aw, bs, ax, u, bt, bu, bv, bw int32
	var ay, l, az, aA, bx, by, aB, aC, g, Q, v, aD, q, j, R, w int32
	var aE, aF, aG, x, aH, y, S, T, aI, z, A, B, bz, bA, bB, bC int32
	var bD, bE, aJ, aK, n, U, C, c, bF, h, bG, aL, bH, bI, aM, bJ int32
	var aN, bK, aO, bL, aP, bM, aQ, aR, V, bN, bO, aS, bP, aT, aU, aV int32
	var aW, aX, D, bQ, aY, bR, bS, aZ, bT, a0, bU, bV, o, bW, W, a1 int32
	var X, bX, a2, Y, E, bY, bZ, Z, a3, aa, b0, a4, ab, b1, ac, ad int32
	var ae, a5, a6, e, b2, b3, af, b4, ag, b5, b6, b7, b8, b9, p, ca int32
	var cb, cc, cd, ce, a7, r, i, a8, cf, cg, ch, a9, ci, cj, ck, cl int32
	var cm, ba, cn, bb, co, F, G, bc, bd, k, ah, be, bf, bg, H, I int32
	var bh, J, ai, aj, bi, K, L, ak, cp, cq, cr, N, cs, s int32
	var al, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY int64
	O = 0
	bj = m.G0
	d = bj - 176
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+96))))
	if bk != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bn | 1024
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+20)))
	switch l6 {
	case 0:
		goto m
	default:
	case 2:
		f = 545
		goto a
	case 3, 4, 5:
		goto n
	case 6, 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	}
	ar = 32
	if l8 != 0 {
		goto r
	}
	as = 288
s:
	if l7 != 0 {
		goto t
	}
	at = as
u:
	f = at
a:
	if br&1 == 0 {
		l = f
		goto b
	}
	au = f & 551
	t = au | 16
	if l5 == 0 {
		l = t
		goto b
	}
	if l5&-268435456 == 268435456 {
		goto v
	}
	if base.B2i32(l5&-268238848 != 536870912)|base.B2i32(6 < uint32(l5&65535-91)) != 0 {
		l = t
		goto b
	}
w:
	l = au | 24
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+33)))
	aB = 0
	aC = base.B2i32(bx&256|by&64 != aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+171)) = uint8(aC)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = al
	g = l0 + 624
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = g + Q<<5
	ct = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cw
	aD = d + 72
	q = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if q == aB {
		goto f
	}
	if q != 1 {
		goto x
	}
	T = O
y:
	aI = 5
	z = aD + T<<(uint(aI)%32)
	A = g + (T+Q+1)&3<<(uint(aI)%32)
	cF = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cI
f:
	B = d + 32
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+768))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	aK = l0 + 756
	n = az
	U = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = U & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+174)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+175)) = uint8(C)
	m.StepsLeft = b - 1
	c = Fn2636(m, l0, l5, l, l2, C, l7, l8)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bF&-513 | bG&512
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if aL&7 == 1 {
		goto A
	}
	aQ = l6 & 254
	if aQ == 6 {
		goto B
	}
	aS = aL
C:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	aT = 2
	aU = aS & 6
	if aU == 4 {
		goto D
	}
	aV = 0
E:
	if aU == 2 {
		goto F
	}
	aW = aV
G:
	aX = bP&-4 | aW
	D = aX | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(D)
	if l6 == 7 {
		goto H
	}
	bS = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bS)
	if aQ != 4 {
		goto I
	}
	aZ = D & 65527
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aZ)
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bT | 1048576
	if l6 != 5 {
		o = aZ
		goto d
	}
	a0 = D & 65523
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(a0)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	bV = bU & 65407
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(bV)
	o = a0
d:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+33)))
	if bW&16 != 0 {
		goto J
	}
	W = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if a1 == W {
		Y = W
		goto g
	}
	X = a1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	if bX == 4 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if a2 != 0 {
		X = a2
		goto K
	}
	Y = W
g:
	E = Y | o&-17
M:
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(E)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+33)))
	if bY&32 != 0 {
		goto N
	}
	Z = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if a3 == Z {
		ab = Z
		goto h
	}
	aa = a3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if b0 == 14 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a4 != 0 {
		aa = a4
		goto O
	}
	ab = Z
h:
	b1 = ab | E&65503
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(b1)
Q:
	m.StepsLeft = b - 1
	ac = Fn2734(m, l0, l1, n, c, l3, l4, l6, d+171)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto c
	}
	if l9 == 0 {
		s = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a5 == 0 {
		goto R
	}
	i = a5
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a8 == cf {
		goto T
	}
	a9 = a8
U:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ci+a9<<2))) = c
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cj + 1
	s = ac
e:
	m.G0 = d + 176
	m.StepsLeft = b
	return s
l:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+76)) = uint8(bl)
	s = O
	goto e
q:
	f = 37
	goto a
p:
	f = 36
	goto a
o:
	f = 291
	goto a
n:
	f = 34
	goto a
m:
	ao = 544
	if l8 != 0 {
		goto V
	}
	ap = 800
W:
	if l7 != 0 {
		goto X
	}
	aq = ap
Y:
	f = aq
	goto a
V:
	ap = ao
	goto W
X:
	aq = ao
	goto Y
r:
	as = ar
	goto s
t:
	at = ar
	goto u
Z:
	cr = m.G0
	N = cr - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	m.StepsLeft = b - 1
	cs = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cs
	base.Wasm_trap_unreachable()
	for {
	}
v:
	P = l5 & 268435455
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+276))
	if uint32(aw) <= uint32(P) {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)+272))
	ax = 2
	u = *(*int32)(unsafe.Add(a, uint32(bs+P<<(uint(ax)%32))))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(bt) < uint32(ax) {
		l = t
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bu&1 == 0 {
		goto aa
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u)+12)))
	ay = bw
ab:
	if ay == 36 {
		goto w
	}
	l = t
	goto b
aa:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	ay = bv
	goto ab
x:
	j = d + 104
	R = O
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = j - 32
	aE = R + Q
	aF = 3
	aG = 5
	x = g + (aE+1)&aF<<(uint(aG)%32)
	cx = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cA
	aH = 2
	y = g + (aE+aH)&aF<<(uint(aG)%32)
	cB = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cE
	S = R + aH
	if q&-2 != S {
		j = j - -64
		R = S
		goto ac
	}
	if q&1 == 0 {
		goto f
	}
	T = S
	goto y
c:
	ba = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if cn&4 != 0 {
		s = ba
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+171)))
	if U == bb {
		s = ba
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+764))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0+772))) = bz
	*(*int32)(unsafe.Add(a, uint32(l0+768))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0+760))) = bB
	*(*int32)(unsafe.Add(a, uint32(aK))) = q
	co = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	F = g + co<<5
	cJ = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cM
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	if G == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = 0
	if G != 1 {
		goto ad
	}
	aj = bd
ae:
	bi = 5
	K = g + (aj+bc+1)&3<<(uint(bi)%32)
	L = aD + aj<<(uint(bi)%32)
	cV = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(K))) = cY
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)+100))
	if cp != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = aJ
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = cq
	U = bb
	goto z
A:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aM = bH&-2 | bI&1
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aM)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aN = aM&-3 | bJ&2
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aN)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aO = aN&-5 | bK&4
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aO)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aP = aO&-9 | bL&8
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aP)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bM)
	o = aP
	goto d
B:
	aR = n + 16
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aR)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if bN != 14 {
		aR = V + 4
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	aS = bO
	goto C
D:
	aV = aT
	goto E
F:
	aW = aT
	goto G
H:
	bQ = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bQ)
	aY = aX | 5
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aY)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 524288
	o = aY
	goto d
I:
	o = D
	goto d
J:
	E = o | 16
	goto M
L:
	Y = 16
	goto g
N:
	bZ = E | 32
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(bZ)
	goto Q
P:
	ab = 32
	goto h
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	e = a6 + 560
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if af == 0 {
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+140))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce+af<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = af - 1
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 0
	r = a7
j:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = r
	if r == 0 {
		goto c
	}
	i = r
	goto S
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = b4 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b5) < uint32(ag) {
		goto aj
	}
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(b7) < uint32(ag) {
		goto al
	}
am:
	m.StepsLeft = b - 1
	p = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		*(*int64)(unsafe.Add(a, uint32(p)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(p))) = p + 12
		ca = *(*int32)(unsafe.Add(a, uint32(e)))
		cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(ca+cb<<2))) = p
		cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = cc + 1
		r = p
		goto j
	}
k:
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+73)) = uint8(cd)
	r = 0
	goto j
aj:
	m.StepsLeft = b - 1
	b6 = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto k
	}
	goto ak
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	b9 = Fn2953(m, a6+700, ag-b8)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto k
	}
	goto am
an:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+73)) = uint8(cm)
	goto c
T:
	m.StepsLeft = b - 1
	cg = Fn11123(m, i, 1, 32)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		goto an
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = ch
	goto U
ad:
	k = d + 104
	ah = bd
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = ah + bc
	bf = 3
	bg = 5
	H = g + (be+1)&bf<<(uint(bg)%32)
	I = k - 32
	cN = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(H))) = cQ
	bh = 2
	J = g + (be+bh)&bf<<(uint(bg)%32)
	cR = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(J))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cU
	ai = ah + bh
	if G&-2 != ai {
		k = k - -64
		ah = ai
		goto ao
	}
	if G&1 == 0 {
		goto i
	}
	aj = ai
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(ak)+100)) = aJ
	goto ag
}
func Fn2833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aP, d, j, y, aQ, aR, p, Y, z, aS, aT, A, B, Z, aU int32
	var aV, q, aW, aX, r, C, D, E, aY, aZ, F, a0, a1, c, a2, a3 int32
	var a4, G, aa, a5, a6, a7, a8, a9, k, s, ba, H, bb, I, J, ab int32
	var K, ac, ad, L, ae, af, t, ag, bc, bd, ah, ai, be, bf, aj, ak int32
	var bg, al, bh, N, bi, bj, bk, am, O, P, an, bl, bm, ao, bn, ap int32
	var aq, bo, bp, ar, bq, as, at, br, Q, g, R, bs, bt, bu, au, S int32
	var T, u, av, U, bv, h, bw, bx, l, n, i, aw, by, v, bz, bA int32
	var ax, o, ay, bB, w, az, V, aA, aB, bC, bD, bE, W, aC, bF, bG int32
	var aD, aE, aF, aG, aH, e, bH, bI, bJ, aI, aJ, aK, aL, aM, bK, f int32
	var X, bL int32
	var bM, aN, bN, aO int64
	x = 0
	aP = m.G0
	d = aP - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if y == x {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)+104))
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = aR + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+92))
	z = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if z == 0 {
		A = Y
		B = p
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+104))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if uint32(aT) <= uint32(aS) {
		Z = p
		goto l
	}
	A = Y
	B = p
f:
	if uint32(A) < uint32(d) {
		goto m
	}
	Z = B
l:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+72)) = uint8(aU)
d:
	f = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if X != 0 {
		goto n
	}
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
m:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bM = *(*int64)(unsafe.Add(a, uint32(l0+aV<<5+628)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aW) <= 31 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = (0-C)&7 + C
	E = D + 32
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aY) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	if D != 0 {
		c = D
		goto h
	}
g:
	m.StepsLeft = b - 1
	aZ = Fn2611(m, q, 32)
	a = m.M
	b = m.StepsLeft
	F = aZ
q:
	if F != 0 {
		c = F
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+73)) = uint8(a1)
	goto d
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	A = aQ
	B = j
	goto f
h:
	a2 = 1025
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a2)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a4 = a3 & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a4)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if aa != 0 {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	a6 = a5 & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+764)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if a7 != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if a9&4 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if uint32(s) <= uint32(k) {
		goto c
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ba != 35 {
		goto c
	}
	H = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = H
	if uint32(H) < uint32(s) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = k
c:
	ac = 0
	ad = l0 + 628
	L = l0 + 948
	ae = ac
	af = base.B2i32(aa == ac)
	t = x
	ag = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bd != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	be = Fn3351(m, L, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto v
	}
	N = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if bi&1 == N {
		f = N
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bk = bj | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(bk)
	f = N
	goto b
p:
	m.StepsLeft = b - 1
	aX = Fn2612(m, q, 32)
	a = m.M
	b = m.StepsLeft
	F = aX
	goto q
w:
	I = k + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = I
	if uint32(s) <= uint32(I) {
		goto c
	}
	J = I
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	switch ab - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto y
	default:
	}
	if uint32(ab-8232) < 2 {
		goto c
	}
y:
	K = J + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = K
	if uint32(K) < uint32(s) {
		J = K
		goto x
	}
	goto c
r:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if bb == 33 {
		goto w
	}
	goto s
i:
	an = am & 255
	if base.B2i32(an == 0)|base.B2i32(an == 14) != 0 {
		goto z
	}
	if t != 0 {
		goto A
	}
	Q = ag
B:
	m.StepsLeft = b - 1
	g = Fn2834(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto C
	}
	au = 1
	if ae&au != 0 {
		l = au
		n = t
		goto e
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if t != 0 {
		goto D
	}
	l = 0
	n = base.B2i32(S == 1062)
e:
	i = 0
	if af == i {
		e = i
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aw != 1002 {
		e = i
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[29]))))
	if by != 1 {
		e = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bz != 1036 {
		e = i
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if bA&1 != 0 {
		e = i
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ax == 0 {
		e = i
		goto a
	}
	o = 1
	if ax != 536871402 {
		e = o
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(v)+4))
	ay = base.I32_wrap_i64(aO)
	if ay+12 != base.I32_wrap_i64(int64(uint64(aO)>>32)) {
		e = o
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if az&4 == 0 {
		goto j
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(w)+88)))
	if az&4194304|V&24 == 0 {
		goto j
	}
	if V&8 != 0 {
		goto E
	}
	aA = 8408434
F:
	if V&16 != 0 {
		goto G
	}
	aB = aA
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	m.StepsLeft = b - 1
	Fn2623(m, l0, ay, 287, d)
	a = m.M
	b = m.StepsLeft
	goto d
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+624+(ah+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ai)
	am = ai
	O = ah
	P = 0
	goto i
v:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aj = 1
	ak = bf + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = (bg - aj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = al
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	am = bh
	O = al
	P = base.B2i32(ak == 0)
	goto i
z:
	if P != 0 {
		goto I
	}
	aq = O
J:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(ad+(aq<<5+32)&96)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bN)
	f = c
	goto b
I:
	m.StepsLeft = b - 1
	bl = Fn3351(m, L, d+14, 1)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bm + ao
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ap = (bn - ao) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ap
	aq = ap
	goto J
A:
	if P != 0 {
		goto K
	}
	at = O
L:
	br = *(*int32)(unsafe.Add(a, uint32(ad+(at<<5+32)&96)))
	Q = br
	goto B
K:
	m.StepsLeft = b - 1
	bo = Fn3351(m, L, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bp + ar
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	as = (bq - ar) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = as
	at = as
	goto L
C:
	R = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if bs&1 == R {
		f = R
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bu = bt | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(bu)
	f = R
	goto b
M:
	if S == 1001 {
		l = T
		n = u
		goto e
	}
	U = 0
	bv = m.G0
	h = bv - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(U)
	m.StepsLeft = b - 1
	bw = Fn2743(m, l0, h+4, 285, h+12)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if 3 <= uint32(bx) {
		goto N
	}
	m.G0 = h + 16
	if bw == 0 {
		f = U
		goto b
	}
	l = 1
	n = u
	goto e
D:
	T = 0
	u = 1
	av = S - 1047
	if base.B2i32(24 < uint32(av))|base.B2i32(u<<(uint(av)%32)&16778497 == T) != 0 {
		goto M
	}
	l = T
	n = u
	goto e
N:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bI))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bJ + 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aI == 1026 {
		goto O
	}
	aM = aI
P:
	if aM == 1047 {
		goto Q
	}
R:
	ae = l
	af = e
	t = n
	ag = Q
	goto t
j:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+33)))
	bD = bC | 128
	*(*uint16)(unsafe.Add(a, uint32(w)+33)) = uint16(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aC&256 != 0 {
		e = o
		goto a
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(W)+33)))
	if bF&64 != 0 {
		e = o
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	aD = 3
	aE = int32(uint32(bG)>>(uint(aD)%32)) & aD
	if aE != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aC | 256
	e = o
	goto a
E:
	aA = 8421925
	goto F
G:
	aB = 8493252
	goto H
S:
	switch aE - 2 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	aF = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 208, aF, 1)
	a = m.M
	b = m.StepsLeft
	f = aF
	goto b
U:
	aH = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 210, aH, 1)
	a = m.M
	b = m.StepsLeft
	f = aH
	goto b
T:
	aG = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 209, aG, 1)
	a = m.M
	b = m.StepsLeft
	f = aG
	goto b
O:
	aJ = g
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if aL == 1026 {
		aJ = aK
		goto V
	}
	aM = aL
	goto P
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bK | 1
	goto R
n:
	bL = *(*int32)(unsafe.Add(a, uint32(X)+104))
	*(*int32)(unsafe.Add(a, uint32(X)+104)) = bL - 1
	goto o
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bj, d, am, bk, bl, bm, an, bn, bo, bp, bq, br, ao, ap, aq int32
	var ar, as, at, f, au, t, P, av, aw, bs, ax, u, bt, bu, bv, bw int32
	var ay, l, az, aA, bx, by, aB, aC, g, Q, v, aD, q, j, R, w int32
	var aE, aF, aG, x, aH, y, S, T, aI, z, A, B, bz, bA, bB, bC int32
	var bD, bE, aJ, aK, n, U, C, c, bF, h, bG, aL, bH, bI, aM, bJ int32
	var aN, bK, aO, bL, aP, bM, aQ, aR, V, bN, bO, aS, bP, aT, aU, aV int32
	var aW, aX, D, bQ, aY, bR, bS, aZ, bT, a0, bU, bV, o, bW, W, a1 int32
	var X, bX, a2, Y, E, bY, bZ, Z, a3, aa, b0, a4, ab, b1, ac, ad int32
	var ae, a5, a6, e, b2, b3, af, b4, ag, b5, b6, b7, b8, b9, p, ca int32
	var cb, cc, cd, ce, a7, r, i, a8, cf, cg, ch, a9, ci, cj, ck, cl int32
	var cm, ba, cn, bb, co, F, G, bc, bd, k, ah, be, bf, bg, H, I int32
	var bh, J, ai, aj, bi, K, L, ak, cp, cq, cr, N, cs, s int32
	var al, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY int64
	O = 0
	bj = m.G0
	d = bj - 176
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+96))))
	if bk != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bn | 1024
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+20)))
	switch l6 {
	case 0:
		goto m
	default:
	case 2:
		f = 545
		goto a
	case 3, 4, 5:
		goto n
	case 6, 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	}
	ar = 32
	if l8 != 0 {
		goto r
	}
	as = 288
s:
	if l7 != 0 {
		goto t
	}
	at = as
u:
	f = at
a:
	if br&1 == 0 {
		l = f
		goto b
	}
	au = f & 551
	t = au | 16
	if l5 == 0 {
		l = t
		goto b
	}
	if l5&-268435456 == 268435456 {
		goto v
	}
	if base.B2i32(l5&-268238848 != 536870912)|base.B2i32(6 < uint32(l5&65535-91)) != 0 {
		l = t
		goto b
	}
w:
	l = au | 24
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+33)))
	aB = 0
	aC = base.B2i32(bx&256|by&64 != aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+171)) = uint8(aC)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = al
	g = l0 + 624
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = g + Q<<5
	ct = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cw
	aD = d + 72
	q = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if q == aB {
		goto f
	}
	if q != 1 {
		goto x
	}
	T = O
y:
	aI = 5
	z = aD + T<<(uint(aI)%32)
	A = g + (T+Q+1)&3<<(uint(aI)%32)
	cF = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cI
f:
	B = d + 32
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+768))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	aK = l0 + 756
	n = az
	U = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = U & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+174)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+175)) = uint8(C)
	m.StepsLeft = b - 1
	c = Fn2636(m, l0, l5, l, l2, C, l7, l8)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bF&-513 | bG&512
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if aL&7 == 1 {
		goto A
	}
	aQ = l6 & 254
	if aQ == 6 {
		goto B
	}
	aS = aL
C:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	aT = 2
	aU = aS & 6
	if aU == 4 {
		goto D
	}
	aV = 0
E:
	if aU == 2 {
		goto F
	}
	aW = aV
G:
	aX = bP&-4 | aW
	D = aX | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(D)
	if l6 == 7 {
		goto H
	}
	bS = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bS)
	if aQ != 4 {
		goto I
	}
	aZ = D & 65527
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aZ)
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bT | 1048576
	if l6 != 5 {
		o = aZ
		goto d
	}
	a0 = D & 65523
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(a0)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	bV = bU & 65407
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(bV)
	o = a0
d:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+33)))
	if bW&16 != 0 {
		goto J
	}
	W = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if a1 == W {
		Y = W
		goto g
	}
	X = a1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	if bX == 4 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if a2 != 0 {
		X = a2
		goto K
	}
	Y = W
g:
	E = Y | o&-17
M:
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(E)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+33)))
	if bY&32 != 0 {
		goto N
	}
	Z = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if a3 == Z {
		ab = Z
		goto h
	}
	aa = a3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if b0 == 14 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a4 != 0 {
		aa = a4
		goto O
	}
	ab = Z
h:
	b1 = ab | E&65503
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(b1)
Q:
	m.StepsLeft = b - 1
	ac = Fn2888(m, l0, l1, n, c, l3, l4, l6, d+171)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto c
	}
	if l9 == 0 {
		s = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a5 == 0 {
		goto R
	}
	i = a5
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a8 == cf {
		goto T
	}
	a9 = a8
U:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ci+a9<<2))) = c
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cj + 1
	s = ac
e:
	m.G0 = d + 176
	m.StepsLeft = b
	return s
l:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+76)) = uint8(bl)
	s = O
	goto e
q:
	f = 37
	goto a
p:
	f = 36
	goto a
o:
	f = 291
	goto a
n:
	f = 34
	goto a
m:
	ao = 544
	if l8 != 0 {
		goto V
	}
	ap = 800
W:
	if l7 != 0 {
		goto X
	}
	aq = ap
Y:
	f = aq
	goto a
V:
	ap = ao
	goto W
X:
	aq = ao
	goto Y
r:
	as = ar
	goto s
t:
	at = ar
	goto u
Z:
	cr = m.G0
	N = cr - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	m.StepsLeft = b - 1
	cs = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cs
	base.Wasm_trap_unreachable()
	for {
	}
v:
	P = l5 & 268435455
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+276))
	if uint32(aw) <= uint32(P) {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)+272))
	ax = 2
	u = *(*int32)(unsafe.Add(a, uint32(bs+P<<(uint(ax)%32))))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(bt) < uint32(ax) {
		l = t
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bu&1 == 0 {
		goto aa
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u)+12)))
	ay = bw
ab:
	if ay == 36 {
		goto w
	}
	l = t
	goto b
aa:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	ay = bv
	goto ab
x:
	j = d + 104
	R = O
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = j - 32
	aE = R + Q
	aF = 3
	aG = 5
	x = g + (aE+1)&aF<<(uint(aG)%32)
	cx = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cA
	aH = 2
	y = g + (aE+aH)&aF<<(uint(aG)%32)
	cB = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cE
	S = R + aH
	if q&-2 != S {
		j = j - -64
		R = S
		goto ac
	}
	if q&1 == 0 {
		goto f
	}
	T = S
	goto y
c:
	ba = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if cn&4 != 0 {
		s = ba
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+171)))
	if U == bb {
		s = ba
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+764))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0+772))) = bz
	*(*int32)(unsafe.Add(a, uint32(l0+768))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0+760))) = bB
	*(*int32)(unsafe.Add(a, uint32(aK))) = q
	co = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	F = g + co<<5
	cJ = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cM
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	if G == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = 0
	if G != 1 {
		goto ad
	}
	aj = bd
ae:
	bi = 5
	K = g + (aj+bc+1)&3<<(uint(bi)%32)
	L = aD + aj<<(uint(bi)%32)
	cV = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(K))) = cY
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)+100))
	if cp != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = aJ
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = cq
	U = bb
	goto z
A:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+33)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aM = bH&-2 | bI&1
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aM)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aN = aM&-3 | bJ&2
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aN)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aO = aN&-5 | bK&4
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aO)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+33)))
	aP = aO&-9 | bL&8
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aP)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bM)
	o = aP
	goto d
B:
	aR = n + 16
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aR)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if bN != 14 {
		aR = V + 4
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	aS = bO
	goto C
D:
	aV = aT
	goto E
F:
	aW = aT
	goto G
H:
	bQ = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bQ)
	aY = aX | 5
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(aY)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 524288
	o = aY
	goto d
I:
	o = D
	goto d
J:
	E = o | 16
	goto M
L:
	Y = 16
	goto g
N:
	bZ = E | 32
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(bZ)
	goto Q
P:
	ab = 32
	goto h
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	e = a6 + 560
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if af == 0 {
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+140))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce+af<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = af - 1
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 0
	r = a7
j:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = r
	if r == 0 {
		goto c
	}
	i = r
	goto S
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = b4 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b5) < uint32(ag) {
		goto aj
	}
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(b7) < uint32(ag) {
		goto al
	}
am:
	m.StepsLeft = b - 1
	p = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		*(*int64)(unsafe.Add(a, uint32(p)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(p))) = p + 12
		ca = *(*int32)(unsafe.Add(a, uint32(e)))
		cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(ca+cb<<2))) = p
		cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = cc + 1
		r = p
		goto j
	}
k:
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+73)) = uint8(cd)
	r = 0
	goto j
aj:
	m.StepsLeft = b - 1
	b6 = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto k
	}
	goto ak
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	b9 = Fn2953(m, a6+700, ag-b8)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto k
	}
	goto am
an:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+73)) = uint8(cm)
	goto c
T:
	m.StepsLeft = b - 1
	cg = Fn11123(m, i, 1, 32)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		goto an
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = ch
	goto U
ad:
	k = d + 104
	ah = bd
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = ah + bc
	bf = 3
	bg = 5
	H = g + (be+1)&bf<<(uint(bg)%32)
	I = k - 32
	cN = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(H))) = cQ
	bh = 2
	J = g + (be+bh)&bf<<(uint(bg)%32)
	cR = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(J))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cU
	ai = ah + bh
	if G&-2 != ai {
		k = k - -64
		ah = ai
		goto ao
	}
	if G&1 == 0 {
		goto i
	}
	aj = ai
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(ak)+100)) = aJ
	goto ag
}
func Fn3709(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, eJ, l, c, aG, eK, eL, bG, eM, eN, eO, bH, n, eP, eQ, w int32
	var eR, bI, eS, bJ, bK, bL, eT, bM, bN, bO, bP, bQ, eU, eV, eW, eX int32
	var eY, x, bR, eZ, e0, bS, e1, y, bT, e2, bU, e3, bV, bW, e4, z int32
	var e5, aH, e6, e7, q, e8, i, bX, e9, fa, fb, fc, fd, bY, A, fe int32
	var aI, ff, S, fg, fh, bZ, fi, T, fj, fk, fl, fm, fn, b0, fo, fp int32
	var fq, b1, o, fr, fs, B, ft, b2, fu, b3, b4, b5, fv, b6, b7, b8 int32
	var b9, ca, fw, fx, fy, fz, fA, C, cb, fB, fC, cc, fD, D, cd, fE int32
	var ce, fF, cf, cg, fG, E, fH, aJ, fI, fJ, r, fK, j, ch, fL, fM int32
	var fN, fO, fP, ci, F, fQ, aK, fR, U, fS, fT, cj, ck, fU, cl, cm int32
	var V, cn, co, cp, fV, fW, fX, fY, cq, W, fZ, cr, cs, f0, f1, f2 int32
	var f3, f4, f5, f6, ct, f7, d, aL, f8, f9, ga, gb, cu, gc, gd, X int32
	var aM, ge, cv, aN, cw, cx, gf, cy, cz, cA, aO, Y, Z, aP, aa, gg int32
	var aQ, ab, gh, ac, cB, cC, gi, gj, gk, gl, gm, gn, e, gp, cD, gq int32
	var aR, cE, gr, cF, cG, gs, gt, cH, cI, aS, aT, cJ, gu, gv, cK, cL int32
	var ad, aU, aV, aW, gw, aX, gx, cM, gy, ae, gz, aY, cN, cO, af, gA int32
	var aZ, a0, cP, gB, gC, cQ, s, gD, G, gE, cR, gF, cS, cT, cU, gG int32
	var cV, cW, cX, cY, cZ, c0, gH, gI, gJ, f, c1, a1, a2, gK, a3, gL int32
	var c2, gM, gN, gO, gP, gQ, H, gR, a4, gS, ag, gT, gU, gV, c3, c4 int32
	var c5, gW, a5, a6, gX, gY, c6, gZ, g0, g1, c7, p, g2, g3, I, g4 int32
	var c8, g5, c9, da, db, g6, dc, dd, de, df, dg, g7, g8, g9, ha, hb int32
	var J, dh, hc, hd, di, he, K, dj, hf, dk, hg, dl, dm, hh, L, hi int32
	var a7, hj, hk, t, hl, k, dn, hm, hn, ho, hp, hq, do, N, hr, a8 int32
	var hs, ah, ht, hu, dp, dq, hv, hw, dr, u, hx, O, hy, ds, hz, dt int32
	var du, dv, hA, dw, dx, dy, dz, hB, dA, hC, hD, hE, g, dB, a9, ba int32
	var hF, bb, hG, dC, hH, hI, hJ, hK, hL, P, hM, bc, hN, ai, hO, hP int32
	var hQ, dD, dE, dF, dG, hR, hS, dH, v, hT, Q, hU, dI, hV, dJ, dK int32
	var dL, hW, dM, dN, dO, dP, hX, dQ, hY, hZ, h0, h, dR, bd, be, h1 int32
	var bf, h2, dS, h3, h4, h5, h6, h7, R, h8, bg, h9, aj, ia, ib, ic int32
	var dT, dU, dV, dW, id, ak, ie int32
	var ig, ih, dX, bh, al, ii, bi, dY, am, dZ, d0, bj, ij, ik, il, im int64
	var in, io, bk, d1, an, ip, iq, d2, bl, ao, ir, bm, d3, ap, d4, d5 int64
	var bn, is, it, iu, iv, iw, ix, bo, d6, aq, iy, iz, d7, bp, ar, iA int64
	var bq, d8, as, d9, ea, br, iB, iC, eb, iD, ec, iE, iF, ed, at, ee int64
	var ef, eg, iG, iH, iI, iJ, bs, eh, au, iK, iL, ei, bt, av, iM, bu int64
	var ej, aw, ek, el, bv, iN, iO, iP, iQ, iR, iS, bw, em, ax, iT, iU int64
	var en, bx, ay, iV, by, eo, az, ep, eq, bz, iW, iX, er, iY, es, iZ int64
	var i0, et, aA, eu, ev, ew, i1, i2, i3, i4, bA, ex, aB, i5, i6, ey int64
	var bB, aC, i7, bC, ez, aD, eA, eB, bD, i8, i9, eC, ja, eD, jb, jc int64
	var eE, aE, eF, eG, eH, jd, je, jf, jg, bE, eI, aF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, e9, fd, ft, fL, fP, fY, f2, f6, gm, gE, gL, gM, gQ, g4, hm
	_, _, _, _, _, _, _, _, _ = hq, hy, hG, hH, hL, hU, h2, h3, h7
	bF = 0
	eJ = m.G0
	l = eJ - 16
	m.G0 = l
	c = l0 + 144
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aG == bF {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+aG-1))))
	if eL != 0 {
		goto e
	}
	bG = aG
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bH = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(eO+bG-bH))))
	*(*uint8)(unsafe.Add(a, uint32(eM+eN))) = uint8(n)
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = eP + bH
	eQ = m.G0
	w = eQ - 16
	m.G0 = w
	m.StepsLeft = b - 1
	eR = Fn914(m, 25349928, w)
	a = m.M
	b = m.StepsLeft
	if uint32(n) < 127 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eY = m.G0
	x = eY - 16
	m.G0 = x
	switch int32(-59) {
	case 0:
		goto I
	case 1:
		q = 128
		goto f
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bR != 0 {
		goto J
	}
	bS = 127
K:
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	y = e1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(y) {
		goto M
	}
	bT = y << 4
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[31]))))
	if e2 == bS {
		q = y
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[32]))))
	if bU != 127 {
		y = bU
		goto L
	}
	m.StepsLeft = b - 1
	e3 = Fn3719(m, 7)
	a = m.M
	b = m.StepsLeft
	bV = 66
	bW = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bW == 0 {
		aH = bV
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e4+bW-1))))
	if base.B2i32(z == 0)|base.B2i32(z == 127) != 0 {
		aH = bV
		goto r
	}
	if 127 <= uint32(z) {
		goto N
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[33]))))
	aH = e5
r:
	m.StepsLeft = b - 1
	e6 = Fn3719(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	m.StepsLeft = b - 1
	e7 = Fn10873(m, 8451942, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = e7
	base.Wasm_trap_unreachable()
	for {
	}
O:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	eW = 128
	*(*uint8)(unsafe.Add(a, uint32(eU+eV))) = uint8(eW)
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = eX + 1
	goto e
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bQ != 0 {
		bG = bQ
		goto G
	}
	goto O
Q:
	bP = 0
	m.StepsLeft = b - 1
	Fn10874(m, bP, bP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bO = 0
	m.StepsLeft = b - 1
	Fn10874(m, bO, bO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ig = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	ih = *(*int64)(unsafe.Add(a, uint32(w)))
	dX = ig + ih*1000000000
	bI = c - -64 + n<<3
	bh = *(*int64)(unsafe.Add(a, uint32(bI)))
	if uint64(dX) < uint64(bh) {
		goto S
	}
	al = dX
T:
	if n != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = al
	bK = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bK == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bK - 1
	ii = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bi = ii
V:
	dY = 9223372036854775807
	am = al - bi
	if uint64(dY) <= uint64(am) {
		goto W
	}
	dZ = am
X:
	if 0 < am {
		goto Y
	}
	d0 = am
Z:
	if uint64(bi) < uint64(al) {
		goto aa
	}
	bj = d0
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bL != 0 {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(bI))) = 0
	bN = c + n<<3
	ik = *(*int64)(unsafe.Add(a, uint32(bN)+1104))
	*(*int64)(unsafe.Add(a, uint32(bN)+1104)) = ik + bj
	m.G0 = w + 16
	goto P
S:
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(eS)
	al = bh
	goto T
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bJ == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bJ - 1
	bi = bh
	goto V
W:
	dZ = dY
	goto X
Y:
	d0 = int64(-9223372036854775807 - 1)
	goto Z
aa:
	bj = dZ
	goto ab
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bM = eT + bL*2176 + n<<3 - 2072
	ij = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = ij + bj
	goto ad
ae:
	e8 = m.G0
	i = e8 - 16
	m.G0 = i
	bX = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bX == 0 {
		goto af
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+bX-1))))
	m.StepsLeft = b - 1
	fd = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	in = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	io = *(*int64)(unsafe.Add(a, uint32(i)))
	bk = in + io*1000000000
	bY = 127
	A = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fc == bY {
		goto ag
	}
	if A == 0 {
		bZ = bY
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(fe+A-1))))
	if 127 <= uint32(aI) {
		bZ = aI
		goto s
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(c - -64 + aI<<3)))
	if uint64(d1) <= uint64(bk) {
		goto ah
	}
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ff)
	S = A
	an = d1
g:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(fg+S))) = uint8(q)
	fh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fh + 1
	if 127 <= uint32(q) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(c+q<<3)+64)) = an
	m.G0 = i + 16
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if fi != 0 {
		goto aj
	}
	dW = 0
	id = m.G0
	ak = id - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(ak))) = dW
	m.StepsLeft = b - 1
	ie = Fn10873(m, 8584077, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ie
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, y, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = x + 16
	goto ae
I:
	q = 127
	goto f
J:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+bR-1))))
	bS = e0
	goto K
N:
	m.StepsLeft = b - 1
	Fn10874(m, z, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn10874(m, q, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	e9 = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	il = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	im = *(*int64)(unsafe.Add(a, uint32(i)))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	S = fa
	an = il + im*1000000000
	goto g
ag:
	S = A
	an = bk
	goto g
ah:
	S = A
	an = bk
	goto g
aj:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if int32(1)<<(uint(fl)%32)&12 != 0 {
		goto ak
	}
	a5 = T
al:
	if a5 == 0 {
		goto a
	}
	a6 = a5
am:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+a6-1))))
	if gY != 0 {
		goto a
	}
	c6 = a6
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	c7 = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g1+c6-c7))))
	*(*uint8)(unsafe.Add(a, uint32(gZ+g0))) = uint8(p)
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = g2 + c7
	g3 = m.G0
	I = g3 - 16
	m.G0 = I
	m.StepsLeft = b - 1
	g4 = Fn914(m, 25349928, I)
	a = m.M
	b = m.StepsLeft
	if uint32(p) < 127 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn10874(m, p, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	hb = m.G0
	J = hb - 16
	m.G0 = J
	switch int32(-63) {
	case 0:
		goto ap
	case 1:
		t = 128
		goto h
	default:
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dh != 0 {
		goto aq
	}
	di = 127
ar:
	he = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	K = he
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(K) {
		goto at
	}
	dj = K << 4
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[31]))))
	if hf == di {
		t = K
		goto h
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[32]))))
	if dk != 127 {
		K = dk
		goto as
	}
	m.StepsLeft = b - 1
	hg = Fn3719(m, 3)
	a = m.M
	b = m.StepsLeft
	dl = 66
	dm = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dm == 0 {
		a7 = dl
		goto t
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(hh+dm-1))))
	if base.B2i32(L == 0)|base.B2i32(L == 127) != 0 {
		a7 = dl
		goto t
	}
	if 127 <= uint32(L) {
		goto au
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[33]))))
	a7 = hi
t:
	m.StepsLeft = b - 1
	hj = Fn3719(m, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(J))) = hg
	m.StepsLeft = b - 1
	hk = Fn10873(m, 8451942, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = hk
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if T == 0 {
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+T-1))))
	if fn != 0 {
		goto i
	}
	b0 = T
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	b1 = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(fq+b0-b1))))
	*(*uint8)(unsafe.Add(a, uint32(fo+fp))) = uint8(o)
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fr + b1
	fs = m.G0
	B = fs - 16
	m.G0 = B
	m.StepsLeft = b - 1
	ft = Fn914(m, 25349928, B)
	a = m.M
	b = m.StepsLeft
	if uint32(o) < 127 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn10874(m, o, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fA = m.G0
	C = fA - 16
	m.G0 = C
	switch int32(-61) {
	case 0:
		goto ax
	case 1:
		r = 128
		goto j
	default:
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cb != 0 {
		goto ay
	}
	cc = 127
az:
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	D = fD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(D) {
		goto aB
	}
	cd = D << 4
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[31]))))
	if fE == cc {
		r = D
		goto j
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[32]))))
	if ce != 127 {
		D = ce
		goto aA
	}
	m.StepsLeft = b - 1
	fF = Fn3719(m, 5)
	a = m.M
	b = m.StepsLeft
	cf = 66
	cg = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cg == 0 {
		aJ = cf
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(fG+cg-1))))
	if base.B2i32(E == 0)|base.B2i32(E == 127) != 0 {
		aJ = cf
		goto u
	}
	if 127 <= uint32(E) {
		goto aC
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(E<<4)+uint32(_consts[33]))))
	aJ = fH
u:
	m.StepsLeft = b - 1
	fI = Fn3719(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(C))) = fF
	m.StepsLeft = b - 1
	fJ = Fn10873(m, 8451942, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = fJ
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fy = 128
	*(*uint8)(unsafe.Add(a, uint32(fw+fx))) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fz + 1
	goto i
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ca != 0 {
		b0 = ca
		goto av
	}
	goto aD
aF:
	b9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b9, b9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	b8 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b8, b8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ip = int64(*(*int32)(unsafe.Add(a, uint32(B)+8)))
	iq = *(*int64)(unsafe.Add(a, uint32(B)))
	d2 = ip + iq*1000000000
	b2 = c - -64 + o<<3
	bl = *(*int64)(unsafe.Add(a, uint32(b2)))
	if uint64(d2) < uint64(bl) {
		goto aH
	}
	ao = d2
aI:
	if o != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ao
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b4 == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b4 - 1
	ir = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bm = ir
aK:
	d3 = 9223372036854775807
	ap = ao - bm
	if uint64(d3) <= uint64(ap) {
		goto aL
	}
	d4 = ap
aM:
	if 0 < ap {
		goto aN
	}
	d5 = ap
aO:
	if uint64(bm) < uint64(ao) {
		goto aP
	}
	bn = d5
aQ:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b5 != 0 {
		goto aR
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(b2))) = 0
	b7 = c + o<<3
	it = *(*int64)(unsafe.Add(a, uint32(b7)+1104))
	*(*int64)(unsafe.Add(a, uint32(b7)+1104)) = it + bn
	m.G0 = B + 16
	goto aE
aH:
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fu)
	ao = bl
	goto aI
aJ:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b3 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b3 - 1
	bm = bl
	goto aK
aL:
	d4 = d3
	goto aM
aN:
	d5 = int64(-9223372036854775807 - 1)
	goto aO
aP:
	bn = d4
	goto aQ
aR:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = fv + b5*2176 + o<<3 - 2072
	is = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = is + bn
	goto aS
aT:
	fK = m.G0
	j = fK - 16
	m.G0 = j
	ch = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ch == 0 {
		goto aU
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN+ch-1))))
	m.StepsLeft = b - 1
	fP = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	iw = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	ix = *(*int64)(unsafe.Add(a, uint32(j)))
	bo = iw + ix*1000000000
	ci = 127
	F = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fO == ci {
		goto aV
	}
	if F == 0 {
		cj = ci
		goto v
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+F-1))))
	if 127 <= uint32(aK) {
		cj = aK
		goto v
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(c - -64 + aK<<3)))
	if uint64(d6) <= uint64(bo) {
		goto aW
	}
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fR)
	U = F
	aq = d6
k:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(fS+U))) = uint8(r)
	fT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fT + 1
	if 127 <= uint32(r) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(c+r<<3)+64)) = aq
	m.G0 = j + 16
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[36])))
	if fU == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[37])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+32))
	if cm == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	cn = cm << 2
	co = 4
	cp = cn - co
	if cp&co == 0 {
		goto aY
	}
	cq = V
aZ:
	if cp == 0 {
		goto l
	}
	W = cq
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fZ
	cr = l + 12
	cs = 8477821
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+24))
	m.StepsLeft = b - 1
	f2 = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, l1, cr, cs)
	a = m.M
	b = m.StepsLeft
	f3 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+24))
	m.StepsLeft = b - 1
	f6 = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, l1, cr, cs)
	a = m.M
	b = m.StepsLeft
	ct = W + 8
	if ct != cn+V {
		W = ct
		goto a0
	}
l:
	f7 = m.G0
	d = f7 - 592
	m.G0 = d
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[37])))
	if f8 == 0 {
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)+944))
	if f9 != 0 {
		goto a1
	}
	cM = 0
	gy = m.G0
	ae = gy - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(ae))) = cM
	m.StepsLeft = b - 1
	gz = Fn10873(m, 8584077, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = gz
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn10874(m, D, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = C + 16
	goto aT
ax:
	r = 127
	goto j
ay:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+cb-1))))
	cc = fC
	goto az
aC:
	m.StepsLeft = b - 1
	Fn10874(m, E, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn10874(m, r, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, cj, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	fL = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	iu = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	iv = *(*int64)(unsafe.Add(a, uint32(j)))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	U = fM
	aq = iu + iv*1000000000
	goto k
aV:
	U = F
	aq = bo
	goto k
aW:
	U = F
	aq = bo
	goto k
aY:
	fV = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+24))
	m.StepsLeft = b - 1
	fY = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, l1, l+12, 8477821)
	a = m.M
	b = m.StepsLeft
	cq = V + 4
	goto aZ
b:
	m.G0 = d + 592
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cP != 0 {
		goto a2
	}
	cQ = 127
a3:
	s = cQ & 255
	gD = m.G0
	G = gD - 16
	m.G0 = G
	m.StepsLeft = b - 1
	gE = Fn914(m, 25349928, G)
	a = m.M
	b = m.StepsLeft
	if uint32(s) < 127 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn10874(m, s, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cw))) = a0
	goto b
w:
	cO = cN << 2
	af = *(*int32)(unsafe.Add(a, uint32(cO+(d+12))))
	if af == 0 {
		goto a5
	}
	gA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(cO+cw))) = af
	aZ = gA
	goto m
a6:
	if cA&cz == 0 {
		goto a7
	}
	aY = ac
	cN = aP + 3
	goto w
a8:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ga = *(*int32)(unsafe.Add(a, uint32(aL)+940))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cu = d + 8
	base.MemoryFill(m, cu, int32(0), int32(582))
	m.StepsLeft = b - 1
	Fn2508(m, cu, gb, 39)
	a = m.M
	b = m.StepsLeft
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+584)))
	if gc != 0 {
		goto x
	}
a9:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+580)))
	if gd == 0 {
		goto ba
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+576)))
	gj = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gi + gj
	gk = *(*int32)(unsafe.Add(a, uint32(l1)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	m.StepsLeft = b - 1
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+4, 8460344)
	a = m.M
	b = m.StepsLeft
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+584)))
	if gn == 0 {
		goto a8
	}
	e = d + 8
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+572)))
	if gp != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	goto a9
ba:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if aM == 0 {
		goto bd
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+528)) = cv
	aN = ge
be:
	cw = X + 4
	cx = 1
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	cy = int32(uint32(gf) >> (uint(cx) % 32))
	if cy == 0 {
		aY = aN
		cN = cx
		goto w
	}
	cz = 1
	cA = cy + cz
	aO = aN
	Y = X + 12
	Z = d + 20
	aP = bF
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if aa == 0 {
		goto bg
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(Y-4))) = aa
	aQ = gg
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ab == 0 {
		goto bi
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Y))) = ab
	ac = gh
bj:
	cB = 8
	cC = aP + 2
	if cC != cA&-2 {
		aO = ac
		Y = Y + cB
		Z = Z + cB
		aP = cC
		goto bf
	}
	goto a6
bd:
	aN = 0
	goto be
bg:
	aQ = aO
	goto bh
bi:
	ac = aQ
	goto bj
bk:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+584)))
	if gx != 0 {
		goto x
	}
	goto bc
bl:
	m.StepsLeft = b - 1
	Fn10874(m, aU, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn10874(m, aS, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+556))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+568)))
	aR = cD + gq
	*(*uint16)(unsafe.Add(a, uint32(e)+568)) = uint16(aR)
	cE = aR & 65535
	if uint32(cE) <= 4095 {
		goto bn
	}
	cH = aR
bo:
	if cH&65535 != 4096 {
		goto y
	}
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+572)) = uint8(cI)
	aS = *(*int32)(unsafe.Add(a, uint32(e)+548))
	if 3 <= uint32(aS) {
		goto bm
	}
	aT = d + 532 + aS<<3
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	gu = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if cJ != gu {
		goto bp
	}
	cK = cI
bq:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cK
	cL = 3
	ad = *(*int32)(unsafe.Add(a, uint32(e)+548))
	if uint32(ad) <= uint32(cL) {
		goto br
	}
	aU = ad
bs:
	aV = ad
	aW = ad<<3 + e + 524
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == aU {
		goto bl
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if gw == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn2511(m, e)
	a = m.M
	b = m.StepsLeft
y:
	goto bk
bn:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+564)))
	if cE != gr {
		goto y
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+566)))
	cG = cD + cF
	*(*uint16)(unsafe.Add(a, uint32(e)+568)) = uint16(cG)
	gs = *(*int32)(unsafe.Add(a, uint32(e)+560))
	gt = *(*int32)(unsafe.Add(a, uint32(cF+gs)))
	*(*int32)(unsafe.Add(a, uint32(e)+564)) = gt
	cH = cG
	goto bo
bp:
	gv = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	cK = gv
	goto bq
br:
	aU = cL
	goto bs
bu:
	aX = aV + 1
	*(*int32)(unsafe.Add(a, uint32(e)+548)) = aX
	if aX != 3 {
		aV = aX
		aW = aW + 8
		goto bt
	}
	goto bv
a7:
	aZ = ac
	goto m
a5:
	aZ = aY
	goto m
a2:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+cP-1))))
	cQ = gC
	goto a3
bw:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cZ != 0 {
		a6 = cZ
		goto am
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if c0 == 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+c0-1))))
	if gI != 128 {
		goto a
	}
	gJ = m.G0
	f = gJ - 16
	m.G0 = f
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if c1 != 0 {
		goto bx
	}
	c4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, c4, c4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	cY = 0
	m.StepsLeft = b - 1
	Fn10874(m, cY, cY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	cX = 0
	m.StepsLeft = b - 1
	Fn10874(m, cX, cX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	iy = int64(*(*int32)(unsafe.Add(a, uint32(G)+8)))
	iz = *(*int64)(unsafe.Add(a, uint32(G)))
	d7 = iy + iz*1000000000
	cR = c - -64 + s<<3
	bp = *(*int64)(unsafe.Add(a, uint32(cR)))
	if uint64(d7) < uint64(bp) {
		goto bA
	}
	ar = d7
bB:
	if s != 0 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ar
	cT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cT == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cT - 1
	iA = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bq = iA
bD:
	d8 = 9223372036854775807
	as = ar - bq
	if uint64(d8) <= uint64(as) {
		goto bE
	}
	d9 = as
bF:
	if 0 < as {
		goto bG
	}
	ea = as
bH:
	if uint64(bq) < uint64(ar) {
		goto bI
	}
	br = ea
bJ:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cU != 0 {
		goto bK
	}
bL:
	*(*int64)(unsafe.Add(a, uint32(cR))) = 0
	cW = c + s<<3
	iC = *(*int64)(unsafe.Add(a, uint32(cW)+1104))
	*(*int64)(unsafe.Add(a, uint32(cW)+1104)) = iC + br
	m.G0 = G + 16
	goto bw
bA:
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(gF)
	ar = bp
	goto bB
bC:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cS == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cS - 1
	bq = bp
	goto bD
bE:
	d9 = d8
	goto bF
bG:
	ea = int64(-9223372036854775807 - 1)
	goto bH
bI:
	br = d9
	goto bJ
bK:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cV = gG + cU*2176 + s<<3 - 2072
	iB = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = iB + br
	goto bL
bM:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	a5 = gW
	goto al
z:
	m.StepsLeft = b - 1
	Fn10874(m, c5, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	a1 = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a1
	if a1 == 0 {
		goto A
	}
	a2 = a1
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(gK+a2-1))))
	if uint32((a3-127)&255) < 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a2 - 1
	if a3 != 0 {
		goto bO
	}
	eb = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	gL = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	iD = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	ec = 9223372036854775807
	iE = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	iF = *(*int64)(unsafe.Add(a, uint32(f)))
	ed = iE + iF*1000000000
	at = ed - eb
	if uint64(ec) <= uint64(at) {
		goto bP
	}
	ee = at
bQ:
	if 0 < at {
		goto bR
	}
	ef = at
bS:
	if uint64(eb) < uint64(ed) {
		goto bT
	}
	eg = ef
bU:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = iD + eg
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if c2 == 0 {
		goto bV
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO+c2-1))))
	m.StepsLeft = b - 1
	gQ = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	iI = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	iJ = *(*int64)(unsafe.Add(a, uint32(f)))
	bs = iI + iJ*1000000000
	H = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if gP == 127 {
		goto bW
	}
	if H == 0 {
		goto bX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(gR+H-1))))
	if 127 <= uint32(a4) {
		c5 = a4
		goto z
	}
	eh = *(*int64)(unsafe.Add(a, uint32(c - -64 + a4<<3)))
	if uint64(eh) <= uint64(bs) {
		goto bY
	}
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(gS)
	ag = H
	au = eh
n:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(gT+ag))) = uint8(gU)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = au
	gV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = gV + 1
bZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if c3 != 0 {
		a2 = c3
		goto bN
	}
A:
	m.G0 = f + 16
	goto bM
bO:
	m.StepsLeft = b - 1
	Fn3730(m, c, a3)
	a = m.M
	b = m.StepsLeft
	goto bZ
bP:
	ee = ec
	goto bQ
bR:
	ef = int64(-9223372036854775807 - 1)
	goto bS
bT:
	eg = ee
	goto bU
bV:
	m.StepsLeft = b - 1
	gM = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	iG = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	iH = *(*int64)(unsafe.Add(a, uint32(f)))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ag = gN
	au = iG + iH*1000000000
	goto n
bW:
	ag = H
	au = bs
	goto n
bX:
	c5 = 127
	goto z
bY:
	ag = H
	au = bs
	goto n
b0:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	g9 = 128
	*(*uint8)(unsafe.Add(a, uint32(g7+g8))) = uint8(g9)
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = ha + 1
	goto a
b1:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dg != 0 {
		c6 = dg
		goto an
	}
	goto b0
b2:
	df = 0
	m.StepsLeft = b - 1
	Fn10874(m, df, df)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	de = 0
	m.StepsLeft = b - 1
	Fn10874(m, de, de)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	iK = int64(*(*int32)(unsafe.Add(a, uint32(I)+8)))
	iL = *(*int64)(unsafe.Add(a, uint32(I)))
	ei = iK + iL*1000000000
	c8 = c - -64 + p<<3
	bt = *(*int64)(unsafe.Add(a, uint32(c8)))
	if uint64(ei) < uint64(bt) {
		goto b4
	}
	av = ei
b5:
	if p != 0 {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = av
	da = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if da == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = da - 1
	iM = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bu = iM
b7:
	ej = 9223372036854775807
	aw = av - bu
	if uint64(ej) <= uint64(aw) {
		goto b8
	}
	ek = aw
b9:
	if 0 < aw {
		goto ca
	}
	el = aw
cb:
	if uint64(bu) < uint64(av) {
		goto cc
	}
	bv = el
cd:
	db = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if db != 0 {
		goto ce
	}
cf:
	*(*int64)(unsafe.Add(a, uint32(c8))) = 0
	dd = c + p<<3
	iO = *(*int64)(unsafe.Add(a, uint32(dd)+1104))
	*(*int64)(unsafe.Add(a, uint32(dd)+1104)) = iO + bv
	m.G0 = I + 16
	goto b1
b4:
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(g5)
	av = bt
	goto b5
b6:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if c9 == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = c9 - 1
	bu = bt
	goto b7
b8:
	ek = ej
	goto b9
ca:
	el = int64(-9223372036854775807 - 1)
	goto cb
cc:
	bv = ek
	goto cd
ce:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dc = g6 + db*2176 + p<<3 - 2072
	iN = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = iN + bv
	goto cf
cg:
	hl = m.G0
	k = hl - 16
	m.G0 = k
	dn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dn == 0 {
		goto ch
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho+dn-1))))
	m.StepsLeft = b - 1
	hq = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	iR = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	iS = *(*int64)(unsafe.Add(a, uint32(k)))
	bw = iR + iS*1000000000
	do = 127
	N = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if hp == do {
		goto ci
	}
	if N == 0 {
		dp = do
		goto B
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(hr+N-1))))
	if 127 <= uint32(a8) {
		dp = a8
		goto B
	}
	em = *(*int64)(unsafe.Add(a, uint32(c - -64 + a8<<3)))
	if uint64(em) <= uint64(bw) {
		goto cj
	}
	hs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hs)
	ah = N
	ax = em
o:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(ht+ah))) = uint8(t)
	hu = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = hu + 1
	if 127 <= uint32(t) {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(c+t<<3)+64)) = ax
	m.G0 = k + 16
	m.StepsLeft = b - 1
	Fn3710(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dq != 0 {
		goto cl
	}
	dr = 127
cm:
	u = dr & 255
	hx = m.G0
	O = hx - 16
	m.G0 = O
	m.StepsLeft = b - 1
	hy = Fn914(m, 25349928, O)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < 127 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn10874(m, K, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = J + 16
	goto cg
ap:
	t = 127
	goto h
aq:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+dh-1))))
	di = hd
	goto ar
au:
	m.StepsLeft = b - 1
	Fn10874(m, L, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn10874(m, dp, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	hm = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	iP = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	iQ = *(*int64)(unsafe.Add(a, uint32(k)))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ah = hn
	ax = iP + iQ*1000000000
	goto o
ci:
	ah = N
	ax = bw
	goto o
cj:
	ah = N
	ax = bw
	goto o
cl:
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+dq-1))))
	dr = hw
	goto cm
co:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if hB != 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if dA == 0 {
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+dA-1))))
	if hD != 128 {
		goto c
	}
	hE = m.G0
	g = hE - 16
	m.G0 = g
	dB = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dB != 0 {
		goto cp
	}
	dE = 0
	m.StepsLeft = b - 1
	Fn10874(m, dE, dE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	dz = 0
	m.StepsLeft = b - 1
	Fn10874(m, dz, dz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	dy = 0
	m.StepsLeft = b - 1
	Fn10874(m, dy, dy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	iT = int64(*(*int32)(unsafe.Add(a, uint32(O)+8)))
	iU = *(*int64)(unsafe.Add(a, uint32(O)))
	en = iT + iU*1000000000
	ds = c - -64 + u<<3
	bx = *(*int64)(unsafe.Add(a, uint32(ds)))
	if uint64(en) < uint64(bx) {
		goto cs
	}
	ay = en
ct:
	if u != 0 {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ay
	du = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if du == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = du - 1
	iV = *(*int64)(unsafe.Add(a, uint32(c)+64))
	by = iV
cv:
	eo = 9223372036854775807
	az = ay - by
	if uint64(eo) <= uint64(az) {
		goto cw
	}
	ep = az
cx:
	if 0 < az {
		goto cy
	}
	eq = az
cz:
	if uint64(by) < uint64(ay) {
		goto cA
	}
	bz = eq
cB:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dv != 0 {
		goto cC
	}
cD:
	*(*int64)(unsafe.Add(a, uint32(ds))) = 0
	dx = c + u<<3
	iX = *(*int64)(unsafe.Add(a, uint32(dx)+1104))
	*(*int64)(unsafe.Add(a, uint32(dx)+1104)) = iX + bz
	m.G0 = O + 16
	goto co
cs:
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hz)
	ay = bx
	goto ct
cu:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dt == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dt - 1
	by = bx
	goto cv
cw:
	ep = eo
	goto cx
cy:
	eq = int64(-9223372036854775807 - 1)
	goto cz
cA:
	bz = ep
	goto cB
cC:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dw = hA + dv*2176 + u<<3 - 2072
	iW = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = iW + bz
	goto cD
c:
	m.StepsLeft = b - 1
	Fn3694(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dG != 0 {
		goto cE
	}
	dH = 127
cF:
	v = dH & 255
	hT = m.G0
	Q = hT - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	hU = Fn914(m, 25349928, Q)
	a = m.M
	b = m.StepsLeft
	if uint32(v) < 127 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn10874(m, v, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	goto c
C:
	m.StepsLeft = b - 1
	Fn10874(m, dF, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	a9 = dB - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a9
	if a9 == 0 {
		goto D
	}
	ba = a9
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(hF+ba-1))))
	if uint32((bb-127)&255) < 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = ba - 1
	if bb != 0 {
		goto cJ
	}
	er = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	hG = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	iY = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	es = 9223372036854775807
	iZ = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	i0 = *(*int64)(unsafe.Add(a, uint32(g)))
	et = iZ + i0*1000000000
	aA = et - er
	if uint64(es) <= uint64(aA) {
		goto cK
	}
	eu = aA
cL:
	if 0 < aA {
		goto cM
	}
	ev = aA
cN:
	if uint64(er) < uint64(et) {
		goto cO
	}
	ew = ev
cP:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = iY + ew
	dC = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dC == 0 {
		goto cQ
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ+dC-1))))
	m.StepsLeft = b - 1
	hL = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	i3 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	i4 = *(*int64)(unsafe.Add(a, uint32(g)))
	bA = i3 + i4*1000000000
	P = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if hK == 127 {
		goto cR
	}
	if P == 0 {
		goto cS
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(hM+P-1))))
	if 127 <= uint32(bc) {
		dF = bc
		goto C
	}
	ex = *(*int64)(unsafe.Add(a, uint32(c - -64 + bc<<3)))
	if uint64(ex) <= uint64(bA) {
		goto cT
	}
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hN)
	ai = P
	aB = ex
p:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hP = 0
	*(*uint8)(unsafe.Add(a, uint32(hO+ai))) = uint8(hP)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aB
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = hQ + 1
cU:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dD != 0 {
		ba = dD
		goto cI
	}
D:
	m.G0 = g + 16
	goto cH
cJ:
	m.StepsLeft = b - 1
	Fn3730(m, c, bb)
	a = m.M
	b = m.StepsLeft
	goto cU
cK:
	eu = es
	goto cL
cM:
	ev = int64(-9223372036854775807 - 1)
	goto cN
cO:
	ew = eu
	goto cP
cQ:
	m.StepsLeft = b - 1
	hH = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	i1 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	i2 = *(*int64)(unsafe.Add(a, uint32(g)))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ai = hI
	aB = i1 + i2*1000000000
	goto p
cR:
	ai = P
	aB = bA
	goto p
cS:
	dF = 127
	goto C
cT:
	ai = P
	aB = bA
	goto p
cE:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR+dG-1))))
	dH = hS
	goto cF
cV:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if hX != 0 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if dQ == 0 {
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+dQ-1))))
	if hZ != 128 {
		goto d
	}
	h0 = m.G0
	h = h0 - 16
	m.G0 = h
	dR = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dR != 0 {
		goto cW
	}
	dU = 0
	m.StepsLeft = b - 1
	Fn10874(m, dU, dU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	dP = 0
	m.StepsLeft = b - 1
	Fn10874(m, dP, dP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	dO = 0
	m.StepsLeft = b - 1
	Fn10874(m, dO, dO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	i5 = int64(*(*int32)(unsafe.Add(a, uint32(Q)+8)))
	i6 = *(*int64)(unsafe.Add(a, uint32(Q)))
	ey = i5 + i6*1000000000
	dI = c - -64 + v<<3
	bB = *(*int64)(unsafe.Add(a, uint32(dI)))
	if uint64(ey) < uint64(bB) {
		goto cZ
	}
	aC = ey
c0:
	if v != 0 {
		goto c1
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = aC
	dK = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dK == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dK - 1
	i7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bC = i7
c2:
	ez = 9223372036854775807
	aD = aC - bC
	if uint64(ez) <= uint64(aD) {
		goto c3
	}
	eA = aD
c4:
	if 0 < aD {
		goto c5
	}
	eB = aD
c6:
	if uint64(bC) < uint64(aC) {
		goto c7
	}
	bD = eB
c8:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dL != 0 {
		goto c9
	}
da:
	*(*int64)(unsafe.Add(a, uint32(dI))) = 0
	dN = c + v<<3
	i9 = *(*int64)(unsafe.Add(a, uint32(dN)+1104))
	*(*int64)(unsafe.Add(a, uint32(dN)+1104)) = i9 + bD
	m.G0 = Q + 16
	goto cV
cZ:
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hV)
	aC = bB
	goto c0
c1:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dJ == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dJ - 1
	bC = bB
	goto c2
c3:
	eA = ez
	goto c4
c5:
	eB = int64(-9223372036854775807 - 1)
	goto c6
c7:
	bD = eA
	goto c8
c9:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dM = hW + dL*2176 + v<<3 - 2072
	i8 = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = i8 + bD
	goto da
d:
	m.G0 = l + 16
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn10874(m, dV, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	bd = dR - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bd
	if bd == 0 {
		goto F
	}
	be = bd
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h1+be-1))))
	if uint32((bf-127)&255) < 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = be - 1
	if bf != 0 {
		goto dc
	}
	eC = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	h2 = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	ja = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	eD = 9223372036854775807
	jb = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	jc = *(*int64)(unsafe.Add(a, uint32(h)))
	eE = jb + jc*1000000000
	aE = eE - eC
	if uint64(eD) <= uint64(aE) {
		goto dd
	}
	eF = aE
de:
	if 0 < aE {
		goto df
	}
	eG = aE
dg:
	if uint64(eC) < uint64(eE) {
		goto dh
	}
	eH = eG
di:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = ja + eH
	dS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dS == 0 {
		goto dj
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+dS-1))))
	m.StepsLeft = b - 1
	h7 = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	jf = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	jg = *(*int64)(unsafe.Add(a, uint32(h)))
	bE = jf + jg*1000000000
	R = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if h6 == 127 {
		goto dk
	}
	if R == 0 {
		goto dl
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h8+R-1))))
	if 127 <= uint32(bg) {
		dV = bg
		goto E
	}
	eI = *(*int64)(unsafe.Add(a, uint32(c - -64 + bg<<3)))
	if uint64(eI) <= uint64(bE) {
		goto dm
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(h9)
	aj = R
	aF = eI
q:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(ia+aj))) = uint8(ib)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aF
	ic = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ic + 1
dn:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dT != 0 {
		be = dT
		goto db
	}
F:
	m.G0 = h + 16
	goto d
dc:
	m.StepsLeft = b - 1
	Fn3730(m, c, bf)
	a = m.M
	b = m.StepsLeft
	goto dn
dd:
	eF = eD
	goto de
df:
	eG = int64(-9223372036854775807 - 1)
	goto dg
dh:
	eH = eF
	goto di
dj:
	m.StepsLeft = b - 1
	h3 = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	jd = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	je = *(*int64)(unsafe.Add(a, uint32(h)))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	aj = h4
	aF = jd + je*1000000000
	goto q
dk:
	aj = R
	aF = bE
	goto q
dl:
	dV = 127
	goto E
dm:
	aj = R
	aF = bE
	goto q
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, by, c, at, au, e, d, p, q, av, E, aw, F, ax, ay, G int32
	var bz, bA, az, H, I, aA, aB, J, aC, aD, bB, i, K, L, N, O int32
	var aE, aF, P, bC, aG, t, Q, R, bD, g, S, r, u, bE, bF, aH int32
	var aI, T, U, aJ, V, aK, aL, aM, aN, W, aO, aP, X, aQ, Y, Z int32
	var aR, bG, bH, bI, aS, aT, bJ, bK, aU, aV, aa, aW, aX, bL, aY, aZ int32
	var ab, ac, a0, ad, a1, a2, a3, a4, ae, a5, a6, af, a7, ag, ah, a8 int32
	var bM, f, j, k, bN, bO, v, a9, ba, ai, aj, bP, bb, bc, bd, bQ int32
	var w, x, be, l, h, bf, bR, bg, n, s, bh, ak, bi, al, am, bS int32
	var bj, bk, bl, an, bm, bn, bo, bp, ao, y, bT, bq, br, bs, bt, z int32
	var bU, bu, bv, ap, bV, aq, bw, bW, A, bX int32
	var bx, bY, bZ, b0, ar, as, b1, b2, B, C, b3, D int64
	o = 0
	by = m.G0
	c = by - 32
	m.G0 = c
	at = -2
	au = l1 * -480352335
	if uint32(au) <= 1 {
		goto m
	}
	e = au & at
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	p = d + 1832
	q = *(*int32)(unsafe.Add(a, uint32(d)+1840))
	if q == 0 {
		goto o
	}
	bx = *(*int64)(unsafe.Add(a, uint32(p)))
	av = base.I32_wrap_i64(bx) & 255
	E = int32(uint32(e) >> (uint(av) % 32))
	aw = 2
	F = q + E<<(uint(aw)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	ax = 32 - av
	ay = q + int32(1)<<(uint(ax)%32)<<(uint(aw)%32) + E*24
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto p
	}
	if G&-2 != e {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bz != l1 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(c)))
	t = q
	D = bZ
e:
	Q = base.I32_wrap_i64(int64(uint64(D) >> 32))
	R = base.I32_wrap_i64(D)
	if R == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1 < uint32(bD) {
		l = R
		goto f
	}
	g = R
	S = t
	r = Q
g:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 8589934592
	u = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if e == 0 {
		w = g
		x = o
		goto b
	}
	if g == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if bH == 1 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+1848))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+1844))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1832)))
	aU = 32 - bK
	aV = int32(1) << (uint(aU) % 32)
	if S != 0 {
		goto t
	}
	aa = 0
u:
	if uint32(aT+bJ) < uint32(int32(uint32(aa*3)>>2)) {
		f = g
		j = r
		k = e
		goto a
	}
	aW = 2
	if uint32(aT) < uint32(int32(uint32(aa)>>(uint(aW)%32))) {
		goto v
	}
	aX = aV
w:
	m.StepsLeft = b - 1
	bL = Fn3604(m, p, aX)
	a = m.M
	b = m.StepsLeft
	switch bL - 1 {
	case 0:
		goto x
	case 1:
		w = g
		x = o
		goto b
	default:
		f = g
		j = r
		k = e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bO
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == v {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 8589934592
h:
	bd = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+1844))
	*(*int32)(unsafe.Add(a, uint32(d)+1844)) = bQ + bd
	w = f
	x = bd
b:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != be {
		goto z
	}
A:
	if x != 0 {
		l = w
		goto f
	}
	aq = 0
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return aq
m:
	e = at
	goto n
B:
	bw = 0
	bW = m.G0
	A = bW - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	m.StepsLeft = b - 1
	bX = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bX
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = l + 4
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bf == bR {
		goto C
	}
	bu = bf
D:
	bv = 1
	ap = bu + bv
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	if ap == 0 {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bV+ap<<2-4))) = l0 | l2
	aq = bv
	goto i
o:
	g = o
	S = 0
	r = o
	goto g
p:
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	t = q
	D = bY
	goto e
d:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bA)
	az = -1
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	H = 1
	I = q
	aA = E
	aB = F
	J = G
	aC = o
	ar = bx
	as = b0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = c + 24
	if aC != 0 {
		i = I
		K = aD
		B = ar
		C = as
		L = 1
		goto j
	}
	if J == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = J | 1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+1832))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+1840))
	i = bB
	K = c
	B = b2
	C = as
	L = 0
j:
	N = (H + aA) & int32(int64(az<<(uint(ax)%32))^int64(az))
	O = i + N<<2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	if i != 0 {
		goto G
	}
	aE = 0
H:
	aF = i + aE<<2 + N*24
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto I
	}
	aG = K
J:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	b3 = *(*int64)(unsafe.Add(a, uint32(aG)))
	t = i
	D = b3
	goto e
F:
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	i = I
	K = aD
	B = ar
	C = b1
	L = 1
	goto j
G:
	aE = int32(1) << (uint(32-base.I32_wrap_i64(B)&255) % 32)
	goto H
k:
	H = H + 1
	I = i
	aA = N
	aB = O
	J = P
	aC = L
	ar = B
	as = C
	goto E
I:
	if P&-2 != e {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bC != l1 {
		goto k
	}
	aG = c
	goto J
q:
	g = 0
	S = t
	r = Q
	goto g
r:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	bF = Fn3604(m, p, int32(1)<<(uint(32-bE)%32))
	a = m.M
	b = m.StepsLeft
	if bF == 2 {
		w = 0
		x = o
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1832)))
	aI = 32 - aH
	T = *(*int32)(unsafe.Add(a, uint32(d)+1840))
	U = int32(uint32(e) >> (uint(aH) % 32))
	aJ = 2
	V = T + U<<(uint(aJ)%32)
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aK) < uint32(aJ) {
		goto K
	}
	aM = -1
	aN = U
	W = 1
	aO = V
	aP = aK
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP | X
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+1840))
	Y = (aN + W) & int32(int64(aM<<(uint(aI)%32))^int64(aM))
	Z = aQ + Y<<2
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(X) < uint32(aR) {
		aN = Y
		W = W + X
		aO = Z
		aP = aR
		goto L
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = aQ + int32(1)<<(uint(32-bG)%32)<<2 + Y*24
	j = Z
	k = e
	goto a
K:
	if T != 0 {
		goto M
	}
	aL = 0
N:
	f = T + aL<<2 + U*24
	j = V
	k = e
	goto a
M:
	aL = int32(1) << (uint(aI) % 32)
	goto N
s:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+1848))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+1848)) = bI - aS
	f = g
	j = r
	k = e | aS
	goto a
t:
	aa = aV
	goto u
x:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1832)))
	aZ = 32 - aY
	ab = *(*int32)(unsafe.Add(a, uint32(d)+1840))
	ac = int32(uint32(e) >> (uint(aY) % 32))
	a0 = 2
	ad = ab + ac<<(uint(a0)%32)
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(a1) < uint32(a0) {
		goto O
	}
	a3 = -1
	a4 = ac
	ae = 1
	a5 = ad
	a6 = a1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 | af
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+1840))
	ag = (a4 + ae) & int32(int64(a3<<(uint(aZ)%32))^int64(a3))
	ah = a7 + ag<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(af) < uint32(a8) {
		a4 = ag
		ae = ae + af
		a5 = ah
		a6 = a8
		goto P
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = a7 + int32(1)<<(uint(32-bM)%32)<<2 + ag*24
	j = ah
	k = e
	goto a
v:
	aX = aW << (uint(aU) % 32)
	goto w
O:
	if ab != 0 {
		goto Q
	}
	a2 = 0
R:
	f = ab + a2<<2 + ac*24
	j = ad
	k = e
	goto a
Q:
	a2 = int32(1) << (uint(aZ) % 32)
	goto R
y:
	a9 = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ba == 0 {
		goto h
	}
	ai = v
	aj = a9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bP
	bb = 4
	bc = ai + bb
	if uint32(bc) < uint32(v+ba<<2) {
		ai = bc
		aj = aj + bb
		goto S
	}
	goto h
z:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto A
C:
	bg = 0
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n != l+16 {
		goto T
	}
	bh = 0
	m.StepsLeft = b - 1
	ak = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if ak == bh {
		z = bh
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bi != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
W:
	bt = 1
X:
	z = bt
c:
	if z == 0 {
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = bU
	goto D
l:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	goto W
Z:
	an = 1
	bm = 0
	bn = 3
	bo = s << (uint(bn) % 32)
	bp = s<<(uint(an)%32) | base.B2i32(uint32(bn) < uint32(an<<(uint(bm-base.I32_clz(bo-an))%32)-bo))
	m.StepsLeft = b - 1
	ao = Fn1061(m, bp<<2)
	a = m.M
	b = m.StepsLeft
	if ao == bm {
		bt = bg
		goto X
	}
	y = bg
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y+n)))
	*(*int32)(unsafe.Add(a, uint32(y+ao))) = bT
	bq = y + 4
	if uint32(n+bq) < uint32(n+s<<2) {
		y = bq
		goto aa
	}
	br = bp
	bs = ao
	goto l
ab:
	m.StepsLeft = b - 1
	bl = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		br = 1
		bs = bl
		goto l
	}
	z = 0
	goto c
T:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s == 0 {
		goto ab
	}
	if uint32(s) < 268435456 {
		goto Z
	}
	z = 0
	goto c
U:
	al = ak
	am = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bS
	bj = 4
	bk = am + bj
	if uint32(bk) < uint32(n+bi<<2) {
		al = al + bj
		am = bk
		goto ac
	}
	goto V
Y:
	aq = 0
	goto i
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, l, X, G, Y, Z, c, b, r, s, aS, aa, aT, ab, ac, ad int32
	var t, ae, H, aU, aV, aW, aX, af, ag, ah, ai, aY, aZ, g, e, h int32
	var u, aj, I, J, a0, i, ak, K, al, am, an, L, v, ao, ap, aq int32
	var w, N, ar, as, at, O, x, au, av, aw, ax, f, y, z, a1, P int32
	var a2, A, n, o, ay, az, aA, Q, p, aB, a3, B, R, S, C, T int32
	var aC, aD, aE, D, q, E, aF, a4, a5, a6, a7, a8, j, F, aG, U int32
	var aH, aI, a9, aJ, aK, aL, aM, V, aN, ba, bb, aO, aP, aQ, aR, W int32
	var bc, bd int32
	k = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	X = -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(G) {
		goto m
	}
	Y = X
n:
	if G == 2097152 {
		goto o
	}
	Z = Y
p:
	c = l + Z
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l < b {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	H = 2097152
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	aU = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aU)
	if c < b {
		goto t
	}
d:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
a:
	m.StepsLeft = d
	return 0
m:
	Y = -2
	goto n
o:
	Z = X
	goto p
g:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = ad
	u = t
	aj = ae
	I = e
	J = 0
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a0 = base.I32_div_u_s(-2147483601-u, int32(10))
	if a0 < J {
		goto w
	}
	if b <= h {
		N = e
		goto h
	}
	if uint32(r) <= uint32(k) {
		goto x
	}
	ap = 1
	if I&ap != 0 {
		O = h
		x = u
		au = ap
		goto i
	}
	aq = h
y:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq - w
	N = w
h:
	ar = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	V = ar
	aN = N
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	ba = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ba)
	if c < b {
		goto A
	}
	goto d
j:
	ae = t - 48
	if uint32(ae) <= 9 {
		goto u
	}
	H = t
	goto s
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aT+l))))
	ac = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	ad = ac
	t = ab
	goto j
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = base.B2i32(uint32(r) <= uint32(k))
	if uint32(r) <= uint32(k) {
		goto B
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aS != 0 {
		ad = l
		t = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aa)
	goto r
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(k) < uint32(aV)) {
		aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+c))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aW != 0 {
		goto a
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(af)
	ag = -1
	if 65535 < uint32(H) {
		goto C
	}
	ah = ag
D:
	if H == 2097152 {
		goto E
	}
	ai = ah
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai + c
	goto a
C:
	ah = -2
	goto D
E:
	ai = ag
	goto F
e:
	m.StepsLeft = d
	return W
G:
	if y != 44 {
		goto H
	}
	if b <= f {
		F = e
		goto c
	}
	if s == 0 {
		goto I
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	if n == 125 {
		goto J
	}
	ay = 0
	az = n - 48
	if 9 < uint32(az) {
		D = ay
		q = o
		E = n
		goto k
	}
	aA = az
	Q = ay
	p = o
	aB = n
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a3 = base.I32_div_u_s(-2147483601-aB, int32(10))
	if a3 < Q {
		goto L
	}
	if p == b {
		F = e
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	T = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = T
	aC = 10
	aD = Q*aC + aA
	aE = C - 48
	if uint32(aE) < uint32(aC) {
		aA = aE
		Q = aD
		p = T
		aB = C
		goto K
	}
	D = aD
	q = T
	E = C
k:
	if E == 125 {
		goto M
	}
	U = E
	aH = e
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	aI = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aI)
	if aI == 0 {
		goto d
	}
	if s == 0 {
		goto O
	}
	goto g
l:
	goto G
i:
	av = 10
	aw = J*av + aj
	ax = x - 48
	if uint32(ax) < uint32(av) {
		h = O
		u = x
		aj = ax
		I = au
		J = aw
		goto v
	}
	f = O
	y = x
	z = aw
	goto l
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	at = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at
	O = at
	x = as
	au = I
	goto i
w:
	i = h
	ak = u
	K = e
P:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if b <= i {
		N = e
		goto h
	}
	if s == 0 {
		goto Q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	an = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = an
	L = an
	v = am
	ao = K
R:
	if uint32(v-48) < 10 {
		i = L
		ak = v
		K = ao
		goto P
	}
	f = L
	y = v
	z = 2147483647
	goto l
Q:
	al = 1
	if K&al != 0 {
		L = i
		v = ak
		ao = al
		goto R
	}
	aq = i
	goto y
c:
	aG = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	U = aG
	aH = F
	goto N
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	W = 1
	goto e
J:
	if o < b {
		goto S
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	j = 2147483647
	goto b
f:
	j = z
	goto b
T:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f + 1
	goto f
H:
	if y != 125 {
		V = y
		aN = e
		goto z
	}
	if !(f < b) {
		a2 = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(a2)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
		goto f
	}
	if uint32(r) <= uint32(k) {
		goto T
	}
	if e&1 != 0 {
		j = z
		goto b
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - P
	goto f
M:
	if q < b {
		goto U
	}
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	j = D
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	aF = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aF)
	if aF == 0 {
		goto d
	}
	goto a
I:
	if e&1 != 0 {
		goto V
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - A
	F = A
	goto c
L:
	B = p
W:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if b <= B {
		F = e
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	S = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	if uint32((R-48)&255) < 10 {
		B = S
		goto W
	}
	D = 2147483647
	q = S
	E = R
	goto k
U:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q + 1
	j = D
	goto b
S:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f + 2
	j = 2147483647
	goto b
O:
	if aH&1 != 0 {
		W = 0
		goto e
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aJ)
	aK = -1
	if 65535 < uint32(U) {
		goto X
	}
	aL = aK
Y:
	if U == 2097152 {
		goto Z
	}
	aM = aL
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM + c
	goto a
X:
	aL = -2
	goto Y
Z:
	aM = aK
	goto aa
A:
	if s != 0 {
		goto g
	}
	if aN&1 != 0 {
		W = 0
		goto e
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aO)
	aP = -1
	if 65535 < uint32(V) {
		goto ab
	}
	aQ = aP
ac:
	if V == 2097152 {
		goto ad
	}
	aR = aQ
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aR + c
	goto a
ab:
	aQ = -2
	goto ac
ad:
	aR = aP
	goto ae
}
func Fn4229(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var b9, j, ca, aA, U, cb, aB, H, V, cc, cd, ce, aC, aD, aE, cf int32
	var cg, ch, aF, I, ci, cj, J, W, X, Y, ck, cl, Z, k, aG, aa int32
	var A, t, cm, aH, ab, cn, aI, aJ, aK, aL, co, aM, aN, K, w, aO int32
	var cp, ac, cq, cr, aP, cs, ct, cu, cv, cw, aQ, ad, cx, aR, L, ae int32
	var cy, cz, cA, aS, aT, aU, cB, cC, cD, aV, cE, aW, cF, aX, e, a int32
	var g, i, B, af, aY, aZ, a0, C, N, a1, ag, ah, a2, a3, a4, a5 int32
	var a6, a7, ai, a8, aj, a9, ba, bb, bc, u, o, D, p, O, x, bd int32
	var l, be, P, bf, bg, f, y, bh, bi, bj, bk, ak, bl, bm, bn, bo int32
	var al, bp, Q, bq, am, br, bs, bt, bu, bv, an, cG, R, cH, cI, cJ int32
	var cK, cL, S, ao, cM, cN, bw, cO, bx, by, bz, bA, cP, cQ, cR, b int32
	var h, bB, T, ap, n, aq, bC, bD, bE, bF, bG, bH, bI, ar, bJ, as int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, E, q, at, bS, v, F, bT, bU int32
	var bV, au, bW, r, av, bX, aw, bY, bZ, b0, b1, b2, ax, cS, ay, cT int32
	var cU, cV, cW, z, b3, cX, cY, b4, cZ, c0, b5, b6, b7, b8, G, c1 int32
	var s, az, c2 int32
	b9 = m.G0
	j = b9 - 16
	m.G0 = j
	ca = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+64)))
	if ca != 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if 65535 < uint32(aA) {
		goto t
	}
	U = -1
u:
	cb = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	aB = U + cb
	H = aB - 1
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = H
	V = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if H < V {
		goto v
	}
	ch = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(ch)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = V + 1
g:
	aF = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(c, uint32(aF)))
	ci = *(*int32)(unsafe.Add(c, uint32(I)+32))
	if uint32(ci) <= 15 {
		goto w
	}
	J = *(*int32)(unsafe.Add(c, uint32(I)+4))
	if J == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(c, uint32(J)+4))
	X = (0-W)&7 + W
	Y = X + 16
	ck = *(*int32)(unsafe.Add(c, uint32(J)+8))
	if base.B2i32(uint32(ck) < uint32(Y))|base.B2i32(uint32(Y) < uint32(W)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(c, uint32(J)+4)) = Y
	if X != 0 {
		k = X
		goto x
	}
l:
	m.StepsLeft = d - 1
	cl = Fn2611(m, I, 16)
	c = m.M
	d = m.StepsLeft
	Z = cl
y:
	if Z == 0 {
		goto z
	}
	k = Z
x:
	*(*int32)(unsafe.Add(c, uint32(k)+12)) = aF
	*(*int32)(unsafe.Add(c, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(k))) = 0
	aG = 1
	*(*uint8)(unsafe.Add(c, uint32(l0)+41)) = uint8(aG)
	aa = aG
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if A < t {
		goto B
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	aW = t + 1
C:
	cF = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cF)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aW
	aX = 2097152
	if aa != 0 {
		b = aX
		goto m
	}
	a = aX
D:
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < 10)|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto b
	}
	g = a & -2
	if base.B2i32(g == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto b
	}
	i = a & -4
	B = 10
	af = 4
	aY = 18
	aZ = 23
	a0 = 22
	if base.B2i32(i == 70400)|base.B2i32(uint32(a-70384) < uint32(B))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(B)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(af))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(af))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(aY)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(af))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(i == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(B))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(B))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(aZ))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(a0))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(g == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(aZ))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(B))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(aY)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(a0))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto b
	}
	C = a & -8
	N = 29
	a1 = 3
	ag = 2
	ah = 26
	a2 = 22
	a3 = 19
	a4 = 23
	a5 = 6
	a6 = 52
	a7 = 7
	ai = 15
	a8 = 11
	aj = 36
	a9 = 30
	if base.B2i32(C == 68288)|base.B2i32(uint32(a-68224) < uint32(N))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(N)))|(base.B2i32(uint32(a-68152) < uint32(a1))|base.B2i32(uint32(a-68121) < uint32(N))|(base.B2i32(uint32(a-68117) < uint32(a1))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(i == 68096)|base.B2i32(uint32(a-68101) < uint32(ag))|(base.B2i32(g == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(ah))|base.B2i32(uint32(a-67872) < uint32(ah))|(base.B2i32(g == 67828)|base.B2i32(uint32(a-67840) < uint32(a2)))))|(base.B2i32(uint32(a-67808) < uint32(a3))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(a4))|base.B2i32(uint32(a-67647) < uint32(a4)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(ag))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(a5))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(a5)))|(base.B2i32(C == 67424)|base.B2i32(uint32(a-67392) < uint32(a2))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(a6))))))|(base.B2i32(uint32(a-67003) < uint32(ag))|base.B2i32(uint32(a-66995) < uint32(a7))|(base.B2i32(uint32(a-66979) < uint32(ai))|base.B2i32(uint32(a-66967) < uint32(a8)))|(base.B2i32(g == 66964)|base.B2i32(uint32(a-66956) < uint32(a7))|(base.B2i32(uint32(a-66940) < uint32(ai))|base.B2i32(uint32(a-66928) < uint32(a8))))|(base.B2i32(uint32(a-66864) < uint32(a6))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(aj))|base.B2i32(uint32(a-66736) < uint32(aj)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(C == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(aj))|base.B2i32(uint32(a-66432) < uint32(a9))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(a9)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(N))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(g == 65596)|base.B2i32(uint32(a-65599) < uint32(ai))|(base.B2i32(uint32(a-65576) < uint32(a3))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(ah)) != 0 {
		goto b
	}
	switch a - 70480 {
	case 0, 7:
		goto d
	default:
	}
	if uint32(a-70528) < 10 {
		goto b
	}
	ba = a - 70493
	if base.B2i32(uint32(ba) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(ba))%64)))&1) != 0 {
		goto d
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto b
	}
	switch a - 70594 {
	case 0, 3:
		goto d
	default:
	}
	bb = 50
	bc = 55
	u = 8
	o = 25
	D = 31
	p = 7
	O = 5
	x = 4
	bd = 65
	l = 2
	be = 3
	P = 6
	bf = 23
	bg = 46
	f = 10
	y = 9
	bh = 17
	bi = 57
	bj = 75
	bk = 45
	ak = 30
	bl = 22
	bm = 44
	bn = 74
	if base.B2i32(uint32(a-121403) < uint32(bb))|base.B2i32(uint32(a-121344) < uint32(bc))|(base.B2i32(uint32(a-120782) < uint32(bb))|base.B2i32(uint32(a-120772) < uint32(u)))|(base.B2i32(uint32(a-120746) < uint32(o))|base.B2i32(uint32(a-120714) < uint32(D))|(base.B2i32(uint32(a-120688) < uint32(o))|base.B2i32(uint32(a-120656) < uint32(D))))|(base.B2i32(uint32(a-120630) < uint32(o))|base.B2i32(uint32(a-120598) < uint32(D))|(base.B2i32(uint32(a-120572) < uint32(o))|base.B2i32(uint32(a-120540) < uint32(D)))|(base.B2i32(uint32(a-120514) < uint32(o))|base.B2i32(uint32(a-120488) < uint32(o))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(p)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(O))|(base.B2i32(uint32(a-120123) < uint32(x))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(p))|base.B2i32(uint32(a-120077) < uint32(u))|(base.B2i32(uint32(a-120071) < uint32(x))|base.B2i32(uint32(a-120005) < uint32(bd))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(p))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(x)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(l))|(base.B2i32(g == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(be))|(base.B2i32(uint32(a-119210) < uint32(x))|base.B2i32(uint32(a-119173) < uint32(p)))|(base.B2i32(uint32(a-119163) < uint32(u))|base.B2i32(uint32(a-119149) < uint32(P))|(base.B2i32(uint32(a-119141) < uint32(O))|base.B2i32(uint32(a-118576) < uint32(bf))))|(base.B2i32(uint32(a-118528) < uint32(bg))|base.B2i32(uint32(a-118000) < uint32(f))|(base.B2i32(uint32(a-113821) < uint32(l))|base.B2i32(uint32(a-113808) < uint32(f)))|(base.B2i32(uint32(a-113792) < uint32(y))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(i == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(be)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(l))|(base.B2i32(i == 110576)|base.B2i32(uint32(a-110581) < uint32(p))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(p)))|(base.B2i32(g == 94176)|base.B2i32(uint32(a-94179) < uint32(l))|(base.B2i32(uint32(a-94095) < uint32(bh))|base.B2i32(uint32(a-94031) < uint32(bi)))))))|(base.B2i32(uint32(a-93952) < uint32(bj))|base.B2i32(uint32(a-93883) < uint32(o))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(o)))|(base.B2i32(uint32(a-93552) < uint32(f))|base.B2i32(uint32(a-93504) < uint32(bk))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(i == 92992)|base.B2i32(uint32(a-93008) < uint32(f))|(base.B2i32(uint32(a-92928) < uint32(bc))|base.B2i32(uint32(a-92912) < uint32(O)))|(base.B2i32(uint32(a-92880) < uint32(ak))|base.B2i32(uint32(a-92864) < uint32(f))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(f)))))|(base.B2i32(uint32(a-92736) < uint32(D))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(bl))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(O))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(bh))))))|(base.B2i32(uint32(a-73440) < uint32(bf))|base.B2i32(uint32(a-73184) < uint32(f))|(base.B2i32(uint32(a-73136) < uint32(bm))|base.B2i32(uint32(a-73120) < uint32(f)))|(base.B2i32(g == 73104)|base.B2i32(uint32(a-73107) < uint32(P))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(l))))|(base.B2i32(uint32(a-73056) < uint32(P))|base.B2i32(uint32(a-73040) < uint32(f))|(base.B2i32(g == 73020)|base.B2i32(uint32(a-73023) < uint32(y)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(bm))|(base.B2i32(g == 72968)|base.B2i32(uint32(a-72960) < uint32(p)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(bl))|(base.B2i32(uint32(a-72818) < uint32(ak))|base.B2i32(uint32(a-72784) < uint32(f)))|(base.B2i32(uint32(a-72760) < uint32(y))|base.B2i32(uint32(a-72714) < uint32(bk))|(base.B2i32(uint32(a-72704) < uint32(y))|base.B2i32(uint32(a-72688) < uint32(f))))|(base.B2i32(C == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(bn))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(l))))))))|(base.B2i32(uint32(a-72154) < uint32(u))|base.B2i32(uint32(a-72106) < uint32(bg))|(base.B2i32(C == 72096)|base.B2i32(uint32(a-72016) < uint32(f)))|(base.B2i32(uint32(a-71995) < uint32(y))|base.B2i32(uint32(a-71991) < uint32(l))|(base.B2i32(uint32(a-71960) < uint32(ak))|base.B2i32(uint32(a-71957) < uint32(l))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(u))|(base.B2i32(uint32(a-71935) < uint32(u))|base.B2i32(uint32(a-71840) < uint32(bn)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(p))|(base.B2i32(uint32(a-71472) < uint32(f))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(f))|base.B2i32(uint32(a-71296) < uint32(bi)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(f))|(base.B2i32(uint32(a-71168) < uint32(bd))|base.B2i32(uint32(a-71128) < uint32(P))))|(base.B2i32(uint32(a-71096) < uint32(y))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(f)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(x))|(base.B2i32(uint32(a-70736) < uint32(f))|base.B2i32(uint32(a-70656) < uint32(bj))))))|(base.B2i32(uint32(a-70625) < uint32(l))|base.B2i32(uint32(a-70599) < uint32(x))|base.B2i32(uint32(a-70604) < uint32(u)))) != 0 {
		goto b
	}
	bo = a - 121461
	if base.B2i32(bo == 0)|base.B2i32(bo == 15) != 0 {
		goto d
	}
	al = 2
	bp = 10
	Q = 7
	bq = 15
	am = 31
	br = 5
	if base.B2i32(uint32(a-126497) < uint32(al))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(i == 126464)|base.B2i32(uint32(a-125264) < uint32(bp)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(Q))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(bq))))|(base.B2i32(i == 124904)|base.B2i32(uint32(a-124909) < uint32(al))|(base.B2i32(g == 124670)|base.B2i32(uint32(a-124896) < uint32(Q)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(am))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(am))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(bp)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(br))|base.B2i32(uint32(a-122915) < uint32(al))|(base.B2i32(uint32(a-122907) < uint32(Q))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(Q))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(am))|base.B2i32(uint32(a-121499) < uint32(br))))))|base.B2i32(uint32(a-121505) < uint32(bq)) != 0 {
		goto b
	}
	switch a - 126500 {
	case 0, 3:
		goto d
	default:
	}
	if base.B2i32(i == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto b
	}
	bs = a - 126521
	if base.B2i32(uint32(bs) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(bs))%64)))&1) != 0 {
		goto d
	}
	bt = 10
	bu = 17
	bv = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(bt))|base.B2i32(uint32(a-126635) < uint32(bu))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(bu))|base.B2i32(uint32(a-126592) < uint32(bt))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(bv)))))|(base.B2i32(i == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(bv)))) != 0 {
		goto b
	}
	if uint32(a-126561) < 2 {
		goto d
	}
	an = base.B2i32(uint32(a-917760) < 240)
n:
	if an != 0 {
		z = a
		goto e
	}
o:
	cK = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cK != 0 {
		goto h
	}
p:
	b3 = 22
E:
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b3
	cX = 1
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(cX)
	cY = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cY)
	b4 = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	cZ = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	c0 = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = c0
	b5 = -1
	if 65535 < uint32(b4) {
		goto F
	}
	b6 = b5
G:
	if b4 == 2097152 {
		goto H
	}
	b7 = b6
I:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = cZ + b7
h:
	b8 = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+41)) = uint8(b8)
	G = b8
i:
	m.G0 = j + 16
	m.StepsLeft = d
	return G
t:
	U = -2
	goto u
v:
	cc = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if !(uint32(j) < uint32(cc)) {
		cf = *(*int32)(unsafe.Add(c, uint32(l0)+28))
		cg = int32(*(*uint8)(unsafe.Add(c, uint32(cf+H))))
		*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aB
		*(*int32)(unsafe.Add(c, uint32(l0)+36)) = cg
		goto g
	}
	cd = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cd != 0 {
		goto g
	}
	ce = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(ce)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = V
	aC = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = aC
	aD = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = aD
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(aD)
	if aA == aC {
		goto J
	}
	aE = U
K:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = H + aE
	goto g
J:
	aE = -1
	goto K
z:
	c1 = m.G0
	s = c1 - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(c, uint32(s)+16)) = 8402548
	az = s + 32
	m.StepsLeft = d - 1
	Fn3720(m, az, 8452071, s+16)
	c = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(c, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(c, uint32(s))) = az
	c2 = *(*int32)(unsafe.Add(c, _consts[38]))
	m.StepsLeft = d - 1
	Fn973(m, c2, 8631474, s)
	c = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(c, _consts[1])) = az
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = d - 1
	cj = Fn2612(m, I, 16)
	c = m.M
	d = m.StepsLeft
	Z = cj
	goto y
e:
	m.StepsLeft = d - 1
	Fn4255(m, k, z)
	c = m.M
	d = m.StepsLeft
	aa = 0
	goto A
j:
	cW = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cW == 0 {
		goto p
	}
	goto h
L:
	if uint32(e) <= 127 {
		goto M
	}
	ay = 6
	cT = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(e)>>(uint(ay)%32)))+uint32(_consts[39]))))
	cU = int32(*(*uint8)(unsafe.Add(c, uint32(e&63|cT<<(uint(ay)%32))+uint32(_consts[40]))))
	cV = int32(*(*uint8)(unsafe.Add(c, uint32(cU*ay)+uint32(_consts[41]))))
	if cV&2 != 0 {
		z = e
		goto e
	}
	goto j
m:
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto a
	}
	h = b & -2
	bB = 28
	if base.B2i32(h == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(bB)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(bB)))) != 0 {
		goto a
	}
	T = b & -8
	ap = 29
	if base.B2i32(T == 68288)|base.B2i32(uint32(b-68224) < uint32(ap))|(base.B2i32(uint32(b-68192) < uint32(ap))|base.B2i32(uint32(b-68121) < uint32(ap)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto a
	}
	n = b & -4
	aq = 26
	bC = 22
	bD = 19
	bE = 23
	bF = 2
	bG = 6
	bH = 52
	bI = 7
	ar = 15
	bJ = 11
	as = 36
	bK = 30
	if base.B2i32(n == 68112)|base.B2i32(b == 68096)|(base.B2i32(h == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(aq))|base.B2i32(uint32(b-67872) < uint32(aq))|(base.B2i32(h == 67828)|base.B2i32(uint32(b-67840) < uint32(bC))))|(base.B2i32(uint32(b-67808) < uint32(bD))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(bE))|base.B2i32(uint32(b-67647) < uint32(bE)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(bF))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(bG))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(bG)))|(base.B2i32(T == 67424)|base.B2i32(uint32(b-67392) < uint32(bC))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(bH))))|(base.B2i32(uint32(b-67003) < uint32(bF))|base.B2i32(uint32(b-66995) < uint32(bI))|(base.B2i32(uint32(b-66979) < uint32(ar))|base.B2i32(uint32(b-66967) < uint32(bJ)))|(base.B2i32(h == 66964)|base.B2i32(uint32(b-66956) < uint32(bI))|(base.B2i32(uint32(b-66940) < uint32(ar))|base.B2i32(uint32(b-66928) < uint32(bJ))))))|(base.B2i32(uint32(b-66864) < uint32(bH))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(as))|base.B2i32(uint32(b-66736) < uint32(as)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(T == 66504)|base.B2i32(uint32(b-66464) < uint32(as))))|(base.B2i32(uint32(b-66432) < uint32(bK))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(bK)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(ar))|(base.B2i32(h == 65596)|base.B2i32(uint32(b-65576) < uint32(bD)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(aq))))) != 0 {
		goto a
	}
	switch b - 69956 {
	case 0, 3:
		goto c
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto a
	}
	switch b - 70106 {
	case 0, 2:
		goto c
	default:
	}
	bL = 7
	bM = 2
	if base.B2i32(h == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(bL))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(bM))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(bL)))|(base.B2i32(uint32(b-70207) < uint32(bM))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto a
	}
	bN = b - 70461
	if base.B2i32(bN == 0)|base.B2i32(bN == 19) != 0 {
		goto c
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto a
	}
	switch b - 70539 {
	case 0, 3:
		goto c
	default:
	}
	if uint32(b-70544) < 38 {
		goto a
	}
	bO = b - 70583
	bP = 0
	bQ = 8
	bR = 48
	if base.B2i32(base.B2i32(28 < uint32(bO))|base.B2i32(int32(1)<<(uint(bO)%32)&335544321 == bP) == bP)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(bQ)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(bQ))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(bR))|(base.B2i32(n == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(h == 70852)|(base.B2i32(uint32(b-70784) < uint32(bR))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto a
	}
	switch b - 71999 {
	case 0, 2:
		goto c
	default:
	}
	if base.B2i32(T == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto a
	}
	switch b - 72161 {
	case 0, 2:
		goto c
	case 1:
		goto q
	default:
	}
	if b != 72192 {
		goto q
	}
a:
	ax = 1
r:
	if ax == 0 {
		goto j
	}
	z = b
	goto e
N:
	if uint32(e) < 65536 {
		goto L
	}
	b = e
	goto m
O:
	cL = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+41)) = uint8(cL)
	S = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	ao = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if S < ao {
		goto P
	}
	cR = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cR)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ao + 1
	G = k
	goto i
Q:
	if uint32(e) <= 127 {
		goto R
	}
	R = 6
	cH = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(e)>>(uint(R)%32)))+uint32(_consts[39]))))
	cI = int32(*(*uint8)(unsafe.Add(c, uint32(e&63|cH<<(uint(R)%32))+uint32(_consts[40]))))
	cJ = int32(*(*uint8)(unsafe.Add(c, uint32(cI*R)+uint32(_consts[41]))))
	if cJ&R != 0 {
		z = e
		goto e
	}
	goto o
s:
	if aa != 0 {
		goto N
	}
	if e == 62 {
		goto O
	}
	if uint32(e) < 65536 {
		goto Q
	}
	a = e
	goto D
B:
	cm = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	aH = base.B2i32(uint32(cm) <= uint32(j))
	if aH == 0 {
		goto S
	}
	co = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	aM = int32(*(*uint8)(unsafe.Add(c, uint32(co+A))))
	aN = A + 1
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aN
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = aM
	K = aM
	w = aN
T:
	*(*int32)(unsafe.Add(c, uint32(j)+12)) = K
	if K != 92 {
		e = K
		goto s
	}
	if w < t {
		goto U
	}
V:
	cE = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cE == 0 {
		goto p
	}
	goto h
S:
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	cn = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cn != 0 {
		K = ab
		w = A
		goto T
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	aI = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = aI
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(aI)
	aJ = -1
	if 65535 < uint32(ab) {
		goto W
	}
	aK = aJ
X:
	if ab == 2097152 {
		goto Y
	}
	aL = aK
Z:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = aL + A
	aW = t
	goto C
W:
	aK = -2
	goto X
Y:
	aL = aJ
	goto Z
U:
	aO = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	cp = int32(*(*uint8)(unsafe.Add(c, uint32(aO+w))))
	if cp != 117 {
		goto f
	}
	ac = w + 1
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ac
	if ac < t {
		goto aa
	}
	ct = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(ct)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = t + 1
k:
	m.StepsLeft = d - 1
	cu = Fn4254(m, l0, j+12)
	c = m.M
	d = m.StepsLeft
	if cu == 0 {
		goto ab
	}
	cw = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+64)))
	if cw != 1 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if 65535 < uint32(aQ) {
		goto ac
	}
	ad = -1
ad:
	cx = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	aR = ad + cx
	L = aR - 1
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = L
	ae = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if L < ae {
		goto ae
	}
	cD = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cD)
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ae + 1
f:
	aV = *(*int32)(unsafe.Add(c, uint32(j)+12))
	if aV != 92 {
		e = aV
		goto s
	}
	goto V
aa:
	if aH != 0 {
		cs = int32(*(*uint8)(unsafe.Add(c, uint32(ac+aO))))
		*(*int32)(unsafe.Add(c, uint32(l0)+36)) = cs
		*(*int32)(unsafe.Add(c, uint32(l0)+44)) = w + 2
		goto k
	}
	cq = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cq != 0 {
		goto k
	}
	cr = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cr)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = t
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = w
	aP = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = aP
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(aP)
	goto k
ab:
	cv = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cv != 0 {
		goto h
	}
	b3 = 10
	goto E
ac:
	ad = -2
	goto ad
ae:
	cy = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if !(uint32(j) < uint32(cy)) {
		cB = *(*int32)(unsafe.Add(c, uint32(l0)+28))
		cC = int32(*(*uint8)(unsafe.Add(c, uint32(cB+L))))
		*(*int32)(unsafe.Add(c, uint32(l0)+44)) = aR
		*(*int32)(unsafe.Add(c, uint32(l0)+36)) = cC
		goto f
	}
	cz = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cz != 0 {
		goto f
	}
	cA = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cA)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ae
	aS = 2097152
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = aS
	aT = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = aT
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(aT)
	if aQ == aS {
		goto af
	}
	aU = ad
ag:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = L + aU
	goto f
af:
	aU = -1
	goto ag
b:
	an = 1
	goto n
d:
	an = 1
	goto n
R:
	cG = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[42]))))
	if cG == 0 {
		goto o
	}
	z = e
	goto e
P:
	cM = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if !(uint32(j) < uint32(cM)) {
		cP = *(*int32)(unsafe.Add(c, uint32(l0)+28))
		cQ = int32(*(*uint8)(unsafe.Add(c, uint32(cP+S))))
		*(*int32)(unsafe.Add(c, uint32(l0)+44)) = S + 1
		*(*int32)(unsafe.Add(c, uint32(l0)+36)) = cQ
		G = k
		goto i
	}
	cN = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+69)))
	if cN != 0 {
		G = k
		goto i
	}
	bw = 1
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = bw
	*(*uint8)(unsafe.Add(c, uint32(l0)+69)) = uint8(bw)
	cO = 0
	*(*uint8)(unsafe.Add(c, uint32(l0)+64)) = uint8(cO)
	*(*int32)(unsafe.Add(c, uint32(l0)+44)) = ao
	bx = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	*(*int32)(unsafe.Add(c, uint32(l0)+36)) = 2097152
	by = -1
	if 65535 < uint32(bx) {
		goto ah
	}
	bz = by
ai:
	if bx == 2097152 {
		goto aj
	}
	bA = bz
ak:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = bA + S
	G = k
	goto i
ah:
	bz = -2
	goto ai
aj:
	bA = by
	goto ak
c:
	ax = 1
	goto r
q:
	E = 2
	q = 7
	at = 5
	bS = 3
	v = 31
	F = 30
	bT = 28
	bU = 44
	bV = 45
	au = 6
	bW = 8
	r = 25
	av = 4
	bX = 9
	aw = 13
	bY = 32
	bZ = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(E)))|(base.B2i32(n == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(n == 124904)|base.B2i32(uint32(b-124909) < uint32(E)))|(base.B2i32(h == 124670)|base.B2i32(uint32(b-124896) < uint32(q))|(base.B2i32(uint32(b-124656) < uint32(at))|base.B2i32(uint32(b-124647) < uint32(q)))))|(base.B2i32(h == 124644)|base.B2i32(uint32(b-124640) < uint32(bS))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(v)))|(base.B2i32(uint32(b-124368) < uint32(F))|base.B2i32(uint32(b-124112) < uint32(bT))|(base.B2i32(uint32(b-123584) < uint32(bU))|base.B2i32(uint32(b-123536) < uint32(F))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(q))|(base.B2i32(uint32(b-123136) < uint32(bV))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(au))|base.B2i32(uint32(b-122624) < uint32(v))|(base.B2i32(uint32(b-120772) < uint32(bW))|base.B2i32(uint32(b-120746) < uint32(r))))))|(base.B2i32(uint32(b-120714) < uint32(v))|base.B2i32(uint32(b-120688) < uint32(r))|(base.B2i32(uint32(b-120656) < uint32(v))|base.B2i32(uint32(b-120630) < uint32(r)))|(base.B2i32(uint32(b-120598) < uint32(v))|base.B2i32(uint32(b-120572) < uint32(r))|(base.B2i32(uint32(b-120540) < uint32(v))|base.B2i32(uint32(b-120514) < uint32(r))))|(base.B2i32(uint32(b-120488) < uint32(r))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(q)))|(base.B2i32(uint32(b-120128) < uint32(at))|base.B2i32(uint32(b-120123) < uint32(av))|(base.B2i32(uint32(b-120094) < uint32(bT))|base.B2i32(uint32(b-120086) < uint32(q)))))|(base.B2i32(uint32(b-120077) < uint32(bW))|base.B2i32(uint32(b-120071) < uint32(av))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(q)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(av))|base.B2i32(uint32(b-119973) < uint32(E))))|(base.B2i32(b == 119970)|base.B2i32(h == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(bX))|(base.B2i32(uint32(b-113776) < uint32(aw))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(n == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(bS)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(E))|base.B2i32(uint32(b-110581) < uint32(q))))|(base.B2i32(n == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(bY))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(at))|(base.B2i32(h == 94176)|base.B2i32(uint32(b-94099) < uint32(aw)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(r))|base.B2i32(uint32(b-93856) < uint32(r)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(bV))|(base.B2i32(uint32(b-93053) < uint32(bZ))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(n == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(F))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(v))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(F))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(au))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(aw))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(bZ)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(bU))|(base.B2i32(uint32(b-73066) < uint32(bY))|base.B2i32(uint32(b-73063) < uint32(E)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(au))|(base.B2i32(h == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(q))|base.B2i32(uint32(b-72818) < uint32(F))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(bX))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto a
	}
	switch b - 126500 {
	case 0, 3:
		goto c
	default:
	}
	if base.B2i32(n == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto a
	}
	b0 = b - 126521
	if base.B2i32(uint32(b0) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(b0))%64)))&1) != 0 {
		goto c
	}
	b1 = 17
	b2 = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(b1))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(b1))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(b2))|(base.B2i32(n == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(b2))) != 0 {
		goto a
	}
	if uint32(b-126561) < 2 {
		goto c
	}
	ax = base.B2i32(uint32(b-201552) < 8490)
	goto r
M:
	cS = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[43]))))
	if cS == 0 {
		goto j
	}
	z = e
	goto e
F:
	b6 = -2
	goto G
H:
	b7 = b5
	goto I
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, c, W, X, Y, Z, bd, F, be, aa, bf, d, bg, bh, bi, bj int32
	var bk, bl, bm, bn, ab, bo, ac, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, g, bB, bC, G, bD, bE, H, ad, ae, af, ag, bF, ah int32
	var y, z, A, bG, ai, B, C, bH, bI, o, aj, ak, bJ, bK, I, al int32
	var bL, J, am, K, an, L, ao, ap, aq, ar, bM, u, bN, N, v, bO int32
	var O, as, at, bP, au, av, bQ, bR, bS, k, aw, bT, p, bU, bV, bW int32
	var bX, ax, bY, e, bZ, b0, b1, b2, b3, b4, b5, b6, ay, b7, az, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, h, P, aA, aB, aC int32
	var aD, ck, aE, cl, cm, aF, cn, co, cp, cq, aG, f int32
	var aH, aI, aJ, aK, aL, aM, aN, D, aO, Q, E, R, cr, l, q, aP int64
	var aQ, aR, aS, aT, w, aU, aV, aW, S, aX, aY, aZ, a0, T, s, a1 int64
	var a2, x, U, a3, a4, a5, cs, a6, a7, V, ct, n, r, cu int64
	var i, a8, j, a9, ba, bb, t float64
	_ = bK
	bc = m.G0
	c = bc - 48
	m.G0 = c
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	aI = aH & -4294967296
	if aI != -498216206336 {
		goto n
	}
	Z = 0
	m.StepsLeft = b - 1
	bd = Fn6869(m, l0, Z, l1)
	a = m.M
	b = m.StepsLeft
	if bd == Z {
		f = 0
		goto a
	}
e:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	aL = aK & -4294967296
	if aL == -498216206336 {
		goto o
	}
	aN = aK
	D = aL
p:
	aO = -489626271744
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	E = Q & -4294967296
	if base.B2i32(D != aO)&base.B2i32(E != aO) == 0 {
		goto q
	}
	if base.B2i32(E == -493921239040)|base.B2i32(uint64(Q) < 18446743536838639616) != 0 {
		goto r
	}
	if E == -498216206336 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	bC = Fn1672(m, l0, l1, c+32)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aQ = base.I64_reinterpret_f64(i)
	aR = aQ & 9223372036854775807
	aS = 9218868437227405312
	G = 0
	if base.B2i32(aQ == int64(-9223372036854775807-1))|base.B2i32(aR == aS)|base.B2i32(uint64(aS) < uint64(aR))|base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == G)|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == G)|base.F64_ne(i, base.F64_trunc(i))) == G {
		goto u
	}
	if base.F64_ne(i, i) != 0 {
		goto v
	}
	a8 = i
w:
	*(*float64)(unsafe.Add(a, uint32(l1))) = a8
h:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	w = aT
	aU = aT & -4294967296
x:
	if base.B2i32(aU == -493921239040)|base.B2i32(uint64(w) < 18446743536838639616) != 0 {
		s = w
		goto i
	}
	aV = w & -4294967296
	if aV == -498216206336 {
		goto y
	}
	S = w
	aX = aV
z:
	if base.B2i32(aX == -493921239040)|base.B2i32(uint64(S) < 18446743536838639616) != 0 {
		s = S
		goto i
	}
	m.StepsLeft = b - 1
	bE = Fn1672(m, l0, l2, c+32)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aY = base.I64_reinterpret_f64(j)
	aZ = aY & 9223372036854775807
	a0 = 9218868437227405312
	H = 0
	if base.B2i32(aY == int64(-9223372036854775807-1))|base.B2i32(aZ == a0)|base.B2i32(uint64(a0) < uint64(aZ))|base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == H)|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == H)|base.F64_ne(j, base.F64_trunc(j))) == H {
		goto A
	}
	if base.F64_ne(j, j) != 0 {
		goto B
	}
	a9 = j
C:
	T = base.I64_reinterpret_f64(a9)
D:
	*(*int64)(unsafe.Add(a, uint32(l2))) = T
	s = T
i:
	a1 = -4294967296
	a2 = s & a1
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	if x&a1 != -493921239040 {
		goto E
	}
	if a2 == -493921239040 {
		goto F
	}
G:
	ae = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 693, ae, 1)
	a = m.M
	b = m.StepsLeft
	f = ae
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
n:
	if aI != -541165879296 {
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aJ&-4294967296 != -541165879296 {
		goto e
	}
	W = base.I32_wrap_i64(aJ)
	X = base.I32_wrap_i64(aH)
	Y = W + X
	if base.B2i32(W < 0)^base.B2i32(Y < X) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(Y) | -541165879296
	f = 1
	goto a
o:
	F = 0
	m.StepsLeft = b - 1
	be = Fn6869(m, l0, F, l2)
	a = m.M
	b = m.StepsLeft
	if be == F {
		f = F
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	aN = aM
	D = aM & -4294967296
	goto p
f:
	f = 0
	goto a
j:
	if D == -489626271744 {
		goto H
	}
	a6 = -489626271744
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(ax) | a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	if a7&-4294967296 == a6 {
		goto I
	}
	bY = m.G0
	e = bY - 16
	m.G0 = e
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	if V&-4294967296 == -498216206336 {
		goto J
	}
	n = V
K:
	r = n & -4294967296
	if r != -541165879296 {
		goto L
	}
	m.StepsLeft = b - 1
	b3 = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	h = b3
b:
	m.G0 = e + 16
	P = h
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if P == 0 {
		goto f
	}
	aA = l1
	aB = c + 16
N:
	cu = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*uint32)(unsafe.Add(a, uint32(aB))) = uint32(cu)
	aC = 0
	m.StepsLeft = b - 1
	aD = Fn5957(m, l0, c+16, c+12)
	a = m.M
	b = m.StepsLeft
	if aD == aC {
		goto O
	}
	aG = aD
P:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(aG) | -489626271744
	f = 1
	goto a
q:
	if E == -489626271744 {
		goto Q
	}
	bf = m.G0
	d = bf - 16
	m.G0 = d
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	if R&-4294967296 == -498216206336 {
		goto R
	}
	l = R
S:
	q = l & -4294967296
	if q != -541165879296 {
		goto T
	}
	m.StepsLeft = b - 1
	bk = Fn1778(m, l0, base.I32_wrap_i64(l), 0)
	a = m.M
	b = m.StepsLeft
	g = bk
c:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if g != 0 {
		ax = g
		goto j
	}
	f = 0
	goto a
Q:
	aa = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ax = aa
	goto j
U:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+1300))
	g = bA
	goto c
V:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	g = 0
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	m.StepsLeft = b - 1
	bh = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto V
	}
	cr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	l = cr
	goto S
W:
	if uint64(l) <= 18446743528248705023 {
		goto X
	}
	if q <= -493921239041 {
		goto Y
	}
	if q != -493921239040 {
		goto Z
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
	m.StepsLeft = b - 1
	bq = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	g = bq
	goto c
T:
	if q != -489626271744 {
		goto W
	}
	g = base.I32_wrap_i64(l)
	goto c
X:
	m.StepsLeft = b - 1
	bl = Fn1790(m, l0, base.F64_reinterpret_i64(l), 10)
	a = m.M
	b = m.StepsLeft
	g = bl
	goto c
k:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+2112))
	g = bv
	goto c
Y:
	if q == -532575944704 {
		goto U
	}
	if q != -515396075520 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[2])))
	if base.I32_wrap_i64(l) != 0 {
		goto aa
	}
	ab = 544
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ab)))
	g = bo
	goto c
aa:
	ab = 1876
	goto ab
Z:
	if q != -485331304448 {
		goto k
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ac)
	a = m.M
	b = m.StepsLeft
	g = ac
	goto c
r:
	w = aN
	aU = D
	goto x
s:
	m.StepsLeft = b - 1
	bB = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto ac
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(aP) < 18446743536838639616)|base.B2i32(aP&-4294967296 == -493921239040) != 0 {
		goto h
	}
	goto t
ac:
	f = 0
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(i)) | -541165879296
	goto h
v:
	a8 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto w
y:
	m.StepsLeft = b - 1
	bD = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		aW = *(*int64)(unsafe.Add(a, uint32(l2)))
		S = aW
		aX = aW & -4294967296
		goto z
	}
	f = 0
	goto a
A:
	T = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto D
B:
	a9 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto C
F:
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(x)
	af = 32
	ag = l0 + af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = c + af
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(cs)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	y = c + 40
	z = c + 28
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = 8
	B = bG & ai
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if int32(uint32(B^bH&ai)>>3) == 0 {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if o != aj {
		goto ae
	}
	ak = o<<2 - 4
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bK = base.B2i32(uint32(o) < 3)
	if uint32(o) < 3 {
		goto af
	}
	I = bJ
ag:
	if I != 0 {
		goto ah
	}
	al = 4
ai:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(o) < 3 {
		goto aj
	}
	J = bL
ak:
	if J != 0 {
		goto al
	}
	am = 4
am:
	K = ak + al
	an = o + 1
	L = am + ak
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = an - 1
	if ao == 0 {
		goto ao
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = 4
	if ap == aq {
		K = K - ar
		an = ao
		L = L - ar
		goto an
	}
	if uint32(ap) < uint32(aq) {
		goto l
	}
ap:
	m.StepsLeft = b - 1
	bM = Fn5356(m, l0, z, y, base.B2i32(B == 0))
	a = m.M
	b = m.StepsLeft
	p = bM
d:
	if p != 0 {
		goto aq
	}
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	f = base.B2i32(p != 0)
	goto a
E:
	if a2 == -493921239040 {
		goto G
	}
	if uint64(x) < 18446743528248705024 {
		goto as
	}
	ba = base.F64_convert_i32_s(base.I32_wrap_i64(x))
at:
	if uint64(s) < 18446743528248705024 {
		goto au
	}
	bb = base.F64_convert_i32_s(base.I32_wrap_i64(s))
av:
	t = base.F64_add(ba, bb)
	U = base.I64_reinterpret_f64(t)
	a3 = U & 9223372036854775807
	a4 = 9218868437227405312
	ad = 0
	if base.B2i32(U == int64(-9223372036854775807-1))|base.B2i32(a3 == a4)|base.B2i32(uint64(a4) < uint64(a3))|base.B2i32(base.F64_ge(t, float64(-2.147483648e+09)) == ad)|(base.B2i32(base.F64_le(t, float64(2.147483647e+09)) == ad)|base.F64_ne(t, base.F64_trunc(t))) != 0 {
		goto aw
	}
	a5 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(t)) | -541165879296
ax:
	*(*int64)(unsafe.Add(a, uint32(l3))) = a5
	f = 1
	goto a
as:
	ba = base.F64_reinterpret_i64(x)
	goto at
au:
	bb = base.F64_reinterpret_i64(s)
	goto av
aw:
	a5 = U
	goto ax
ad:
	m.StepsLeft = b - 1
	bI = Fn5354(m, l0, y, z, base.B2i32(B != 0))
	a = m.M
	b = m.StepsLeft
	p = bI
	goto d
l:
	m.StepsLeft = b - 1
	bT = Fn5356(m, l0, y, z, base.B2i32(B != 0))
	a = m.M
	b = m.StepsLeft
	p = bT
	goto d
ao:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1313)))
	if bN != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	bS = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	k = bS
g:
	if k == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	p = k
	goto d
ae:
	if o-aj < 0 {
		goto ap
	}
	goto l
af:
	I = A + 8
	goto ag
ah:
	al = I
	goto ai
aj:
	J = C + 8
	goto ak
al:
	am = J
	goto am
ay:
	N = u + 1424
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	as = O + 24
	if !(uint32(as) <= uint32(bO)) {
		m.StepsLeft = b - 1
		bR = Fn3395(m, l0, 1, 42, 16, N)
		a = m.M
		b = m.StepsLeft
		k = bR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = N | at
	bP = *(*int32)(unsafe.Add(a, uint32(u)+1440))
	au = bP + at
	*(*int32)(unsafe.Add(a, uint32(u)+1440)) = au
	av = O + 8
	if au != 200 {
		k = av
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+156))
	*(*int32)(unsafe.Add(a, uint32(u)+1432)) = bQ
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = N
	k = av
	goto g
az:
	p = 0
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(p) | -493921239040
	goto ar
H:
	aA = l2
	aB = c + 12
	goto N
I:
	P = base.I32_wrap_i64(a7)
	goto M
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+1300))
	h = cj
	goto b
aB:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	h = 0
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ
	m.StepsLeft = b - 1
	b0 = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto aB
	}
	ct = *(*int64)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	n = ct
	goto K
aC:
	if uint64(n) <= 18446743528248705023 {
		goto aD
	}
	if r <= -493921239041 {
		goto aE
	}
	if r != -493921239040 {
		goto aF
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b8
	m.StepsLeft = b - 1
	b9 = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	h = b9
	goto b
L:
	if r != -489626271744 {
		goto aC
	}
	h = base.I32_wrap_i64(n)
	goto b
aD:
	m.StepsLeft = b - 1
	b4 = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	h = b4
	goto b
m:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+2112))
	h = ce
	goto b
aE:
	if r == -532575944704 {
		goto aA
	}
	if r != -515396075520 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	if base.I32_wrap_i64(n) != 0 {
		goto aG
	}
	ay = 544
aH:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+ay)))
	h = b7
	goto b
aG:
	ay = 1876
	goto aH
aF:
	if r != -485331304448 {
		goto m
	}
	az = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, az)
	a = m.M
	b = m.StepsLeft
	h = az
	goto b
O:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ck
	aE = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	m.StepsLeft = b - 1
	aF = Fn5956(m, l0, c+40, c+28)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	if aF == 0 {
		f = aC
		goto a
	}
	aG = aF
	goto P
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, ci, l, s, G, t, H, cj, ck, ay, az, cl, u, aA, cm, aB int32
	var aC, cn, v, co, U, w, cp, V, aD, aE, cq, aF, aG, cr, cs, ct int32
	var d, aH, cu, aI, I, n, cv, aJ, aK, cw, aL, aM, cx, aN, aO, aP int32
	var W, aQ, g, aR, cy, cz, aS, cA, cB, aT, X, J, cC, aU, aV, cD int32
	var x, cE, Y, y, cF, Z, aW, aX, cG, aY, aZ, cH, cI, cJ, e, a0 int32
	var cK, a1, K, o, cL, a2, a3, cM, a4, a5, cN, a6, a7, a8, aa, a9 int32
	var h, ab, cO, z, ac, ad, ae, cP, A, af, ag, i, B, p, c, f int32
	var cQ, ah, j, ba, ai, L, N, bb, bc, bd, aj, be, bf, bg, bh, bi int32
	var bj, ak, O, al, cR, bk, bl, bm, bn, am, q, an, bo, bp, P, C int32
	var bq, br, bs, bt, ao, bu, bv, bw, bx, by, bz, r, bA, bB, bC, Q int32
	var D, bD, bE, bF, bG, ap, bH, aq, bI, bJ, cS, k int32
	var bK, bL, cT, R, cU, S, bM, bN, bO, bP, E, bQ, bR, bS, ar, bT int64
	var cV, F, cW, bU, as, bV, cX, bW, cY, bX, bY, at, bZ, cZ, b0, b1 int64
	var au, b2, b3, c0, c1, b4, c2, c3, b5, b6, av, b7, c4, c5, b8, b9 int64
	var aw, ca, cb, c6, c7, cc, c8, c9, cd, ce, ax, cf, da, db, cg, ch int64
	_ = cl
	T = 0
	ci = m.G0
	l = ci - 16
	m.G0 = l
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if G == T {
		k = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if H == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = (cj ^ ck) & 8
	az = 2
	if base.B2i32(uint32(az) < uint32(G))|base.B2i32(uint32(az) < uint32(H)) != 0 {
		goto k
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(s)+8)))
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(t)+8)))
	if G != 1 {
		goto q
	}
	R = bK
r:
	if H != 1 {
		goto s
	}
	S = bL
t:
	bM = 4294967295
	bN = S & bM
	bO = R & bM
	bP = bN * bO
	E = 32
	bQ = int64(uint64(S) >> (uint(E) % 64))
	bR = bO * bQ
	bS = int64(uint64(R) >> (uint(E) % 64))
	ar = bR + bN*bS
	bT = bP + ar<<(uint(E)%64)
	*(*int64)(unsafe.Add(a, uint32(l))) = bT
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(bT) < uint64(bP))) + (bQ*bS + (base.I64_extend_i32_u(base.B2i32(uint64(ar) < uint64(bR)))<<(uint(E)%64) | int64(uint64(ar)>>(uint(E)%64)))) + (R*0 + 0*S)
	cV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if cV != 0 {
		goto k
	}
	F = *(*int64)(unsafe.Add(a, uint32(l)))
	cl = base.B2i32(uint64(F) < 4294967296)
	if uint64(F) < 4294967296 {
		goto u
	}
	u = 2
v:
	aA = 0
	if 32769 <= uint32(u) {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if uint32(aA) < uint32(co) {
		goto x
	}
	m.StepsLeft = b - 1
	ct = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = ct
c:
	if d != 0 {
		goto y
	}
z:
	aQ = 0
A:
	g = aQ
d:
	if g == 0 {
		k = 0
		goto a
	}
	aR = g + 8
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(cz) < 3 {
		goto B
	}
	aS = cy
C:
	*(*uint32)(unsafe.Add(a, uint32(aS))) = uint32(F)
	if uint64(F) < 4294967296 {
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(cB) < 3 {
		goto E
	}
	aT = cA
F:
	cW = int64(uint64(F) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(aT)+4)) = uint32(cW)
	k = g
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return k
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k = t
	goto a
k:
	X = 0
	J = H + G
	if 32769 <= uint32(J) {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1313)))
	if uint32(X) < uint32(cE) {
		goto H
	}
	m.StepsLeft = b - 1
	cJ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = cJ
g:
	if e != 0 {
		goto I
	}
J:
	a9 = 0
K:
	h = a9
h:
	if h == 0 {
		k = X
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(z) < 3 {
		goto L
	}
	ac = cO
M:
	if ac != 0 {
		goto N
	}
	ad = 4
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	A = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(A) < 3 {
		goto P
	}
	af = cP
Q:
	if af != 0 {
		goto R
	}
	ag = 4
S:
	if uint32(z) <= uint32(A) {
		goto T
	}
	i = ad
	B = ag
	p = A
	c = z
U:
	if p != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615389
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	R = cT<<32 | bK
	goto r
s:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	S = cU<<32 | bL
	goto t
u:
	u = 1
	goto v
w:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cm + aB
	aC = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aC)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cn - aB
	g = aC
	goto d
x:
	U = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = V + 24
	if !(uint32(aD) <= uint32(cp)) {
		m.StepsLeft = b - 1
		cs = Fn3395(m, l0, 1, 42, 16, U)
		a = m.M
		b = m.StepsLeft
		d = cs
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aE
	cq = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	aF = cq + aE
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = aF
	aG = V + 8
	if aF != 200 {
		d = aG
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = cr
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = U
	d = aG
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if ay != aA {
		goto W
	}
	aH = 0
X:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aH))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	if uint32(u) < 3 {
		aQ = d
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	I = (u<<2 + 7) & 524280
	if base.B2i32(aI == 0)|base.B2i32(1024 < uint32(I)) != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = aJ + I
	if uint32(cv) < uint32(aK) {
		goto Y
	}
	aN = aJ
	aO = aK
Z:
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	g = d
	goto d
W:
	aH = 8
	goto X
i:
	m.StepsLeft = b - 1
	aP = Fn3406(m, cu+996, I, base.B2i32(aI != 0))
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(W))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	goto z
Y:
	m.StepsLeft = b - 1
	cw = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cw != 99 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = aL + I
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cx) < uint32(aM) {
		goto i
	}
	aN = aL
	aO = aM
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	g = d
	goto d
B:
	aS = aR
	goto C
D:
	k = g
	goto a
E:
	aT = aR
	goto F
G:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cC + aU
	aV = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aV)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cD - aU
	h = aV
	goto h
H:
	Y = x + 1424
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aW = Z + 24
	if !(uint32(aW) <= uint32(cF)) {
		m.StepsLeft = b - 1
		cI = Fn3395(m, l0, 1, 42, 16, Y)
		a = m.M
		b = m.StepsLeft
		e = cI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aX
	cG = *(*int32)(unsafe.Add(a, uint32(x)+1440))
	aY = cG + aX
	*(*int32)(unsafe.Add(a, uint32(x)+1440)) = aY
	aZ = Z + 8
	if aY != 200 {
		e = aZ
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(x)+1432)) = cH
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = Y
	e = aZ
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	if ay != X {
		goto ab
	}
	a0 = 0
ac:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(a0))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	if uint32(J) < 3 {
		a9 = e
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	K = (J<<2 + 7) & 524280
	if base.B2i32(a1 == 0)|base.B2i32(1024 < uint32(K)) != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = a2 + K
	if uint32(cL) < uint32(a3) {
		goto ad
	}
	a6 = a2
	a7 = a3
ae:
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	h = e
	goto h
ab:
	a0 = 8
	goto ac
j:
	m.StepsLeft = b - 1
	a8 = Fn3406(m, cK+996, K, base.B2i32(a1 != 0))
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aa))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	goto J
ad:
	m.StepsLeft = b - 1
	cM = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if cM != 99 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = a4 + K
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(cN) < uint32(a5) {
		goto j
	}
	a6 = a4
	a7 = a5
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	h = e
	goto h
L:
	ac = ab + 8
	goto M
N:
	ad = ac
	goto O
P:
	af = ae + 8
	goto Q
R:
	ag = af
	goto S
T:
	i = ag
	B = ad
	p = z
	c = A
	goto U
m:
	if uint32(c) < uint32(f) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bg = base.I32_wrap_i64(b1)
	goto m
o:
	bf = be << 2
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(bf+i))))
	b0 = cZ*as + bZ
	*(*uint32)(unsafe.Add(a, uint32(ai+bf))) = uint32(b0)
	b1 = int64(uint64(b0) >> 32)
	goto n
ah:
	if c&1 == 0 {
		b1 = at
		goto n
	}
	bZ = at
	be = aj
	goto o
ai:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619012
	base.Wasm_trap_unreachable()
	for {
	}
V:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f != A+z {
		goto aj
	}
	if uint32(f) < uint32(c) {
		goto ai
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(f) < 3 {
		goto ak
	}
	ah = cQ
al:
	if ah != 0 {
		goto am
	}
	j = 4
an:
	bU = base.I64_extend_i32_u(f) | base.I64_extend_i32_u(j)<<32
	ba = 0
	if c == ba {
		bg = ba
		goto m
	}
	as = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	if uint64(bU) < 4294967296 {
		goto ao
	}
	ai = j
ap:
	if c == 1 {
		goto aq
	}
	L = i
	bV = 0
	N = ai
	bb = T
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	bW = cX*as + bV
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(bW)
	bc = 4
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(L+bc))))
	bX = 32
	bY = cY*as + int64(uint64(bW)>>(uint(bX)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+bc))) = uint32(bY)
	at = int64(uint64(bY) >> (uint(bX) % 64))
	bd = 8
	aj = bb + 2
	if c&-2 != aj {
		L = L + bd
		bV = at
		N = N + bd
		bb = aj
		goto ar
	}
	goto ah
ak:
	ah = h + 8
	goto al
am:
	j = ah
	goto an
ao:
	ai = 4
	goto ap
aq:
	bZ = 0
	be = T
	goto o
b:
	m.StepsLeft = b - 1
	cS = Fn5355(m, l0, h)
	a = m.M
	b = m.StepsLeft
	k = cS
	goto a
as:
	bz = 1
	r = bz
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = r << 2
	bB = *(*int32)(unsafe.Add(a, uint32(B+bA)))
	if bB != 0 {
		goto au
	}
	bI = 0
av:
	if r == bm {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c<<2+bA))) = bI
	bJ = r + 1
	if bJ != p {
		r = bJ
		goto at
	}
	goto b
ag:
	bh = c << 2
	bi = j + bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = bg
	if p == 1 {
		goto b
	}
	if c == 0 {
		goto aw
	}
	bm = f - c
	if uint64(bU) < 4294967296 {
		goto as
	}
	bn = 1
	am = j + 8
	q = bn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = q << 2
	bo = *(*int32)(unsafe.Add(a, uint32(B+an)))
	if bo != 0 {
		goto ay
	}
	bx = 0
az:
	if q == bm {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an+bi))) = bx
	by = q + 1
	if by != p {
		am = am + 4
		q = by
		goto ax
	}
	goto b
aw:
	bj = 4
	ak = bh + j + bj
	O = 1
	al = B + bj
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(O) {
		goto aB
	}
aC:
	if O == f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	bk = 4
	bl = O + 1
	if p != bl {
		ak = ak + bk
		O = bl
		al = al + bk
		goto aA
	}
	goto b
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if cR != 0 {
		goto f
	}
	goto aC
ay:
	if uint32(f) < uint32(q) {
		goto f
	}
	if uint32(f-q) < uint32(c) {
		goto l
	}
	au = base.I64_extend_i32_u(bo)
	b2 = 0
	bp = 0
	if c != 1 {
		goto aD
	}
	b7 = b2
	bu = bp
aE:
	bv = bu << 2
	bw = bv + (j + an)
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(bv+i))))
	b8 = c4 + (c5*au + b7)
	*(*uint32)(unsafe.Add(a, uint32(bw))) = uint32(b8)
	b9 = int64(uint64(b8) >> 32)
aF:
	bx = base.I32_wrap_i64(b9)
	goto az
aD:
	P = i
	b3 = b2
	C = am
	bq = bp
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = C - br
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	b4 = c0 + (c1*au + b3)
	*(*uint32)(unsafe.Add(a, uint32(bs))) = uint32(b4)
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(P+br))))
	b5 = 32
	b6 = c2 + (c3*au + int64(uint64(b4)>>(uint(b5)%64)))
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(b6)
	av = int64(uint64(b6) >> (uint(b5) % 64))
	bt = 8
	ao = bq + 2
	if c&-2 != ao {
		P = P + bt
		b3 = av
		C = C + bt
		bq = ao
		goto aG
	}
	if c&bn == 0 {
		b9 = av
		goto aF
	}
	b7 = av
	bu = ao
	goto aE
au:
	if uint32(f) < uint32(r) {
		goto f
	}
	if uint32(f-r) < uint32(c) {
		goto l
	}
	aw = base.I64_extend_i32_u(bB)
	ca = 0
	bC = 0
	if c != 1 {
		goto aH
	}
	cf = ca
	bH = bC
aI:
	aq = bH << 2
	da = int64(*(*uint32)(unsafe.Add(a, uint32(aq)+4)))
	db = int64(*(*uint32)(unsafe.Add(a, uint32(aq+i))))
	cg = da + (db*aw + cf)
	*(*uint32)(unsafe.Add(a, uint32(aq)+4)) = uint32(cg)
	ch = int64(uint64(cg) >> 32)
aJ:
	bI = base.I32_wrap_i64(ch)
	goto av
aH:
	Q = i
	cb = ca
	D = 4
	bD = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	cc = c6 + (c7*aw + cb)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(cc)
	bE = 4
	bF = D + bE
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(bF))))
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+bE))))
	cd = 32
	ce = c8 + (c9*aw + int64(uint64(cc)>>(uint(cd)%64)))
	*(*uint32)(unsafe.Add(a, uint32(bF))) = uint32(ce)
	ax = int64(uint64(ce) >> (uint(cd) % 64))
	bG = 8
	ap = bD + 2
	if c&-2 != ap {
		Q = Q + bG
		cb = ax
		D = D + bG
		bD = ap
		goto aK
	}
	if c&bz == 0 {
		ch = ax
		goto aJ
	}
	cf = ax
	bH = ap
	goto aI
}
func Fn5386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, c, am, bc, bd, be, an, K, bf, bg, bh, ao, l, bi, u, bj int32
	var d, v, x, U, bk, ap, e, L, V, W, bl, i, y, bm, f, z int32
	var bn, X, aq, ar, bo, as, at, bp, Y, bq, A, au, Z, av, aw, br int32
	var bs, ax, bt, bu, bv, bw, n, bx, aa, ay, az, by, aA, bz, ab, aB int32
	var aC, bA, bB, aD, aE, bC, N, ac, aF, bD, ad, bE, o, aG, bF, bG int32
	var aH, bH, bI, bJ, aI, bK, bL, bM, bN, p, w, bO, j, B, C, D int32
	var bP, aJ, bQ, bR, ae, k, O, P, E, bS, aK, bT, bU, q, F, bV int32
	var g, G, bW, af, aL, aM, bX, aN, aO, bY, ag, bZ, H, aP, ah, aQ int32
	var aR, b0, b1, aS, b2, b3, b4, b5, r, b6, ai, aT, aU, b7, aV, b8 int32
	var aj, aW, aX, b9, ca, aY, aZ, cb, Q, ak, a0, cc, al, cd, s, a1 int32
	var ce, a2, cf, cg, a3, R, ch, h, I, t, ci, cj, ck, a4, cl, a5 int32
	var cm, cn, S, J, T, co, a6, a7, a8, cp, a9, cq, cr, ba int32
	bb = m.G0
	c = bb - 80
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bc&16 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bd = Fn5955(m, am, l0)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto n
	}
	ba = 5
v:
	m.G0 = c + 80
	m.StepsLeft = b
	return ba
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = c + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bg = Fn5968(m, an, l0, bf)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto w
	}
	a8 = 5
x:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cp == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a9 == c+48 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
o:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	ba = a8
	goto v
w:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(bh)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bi == 1 {
		goto y
	}
	w = c + 11
	bO = m.G0
	j = bO - 32
	m.G0 = j
	B = l + ao<<1
	if uint32(B) <= uint32(l) {
		k = l
		goto g
	}
	C = l
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(D) <= 127 {
		goto A
	}
	if D == 160 {
		goto p
	}
	aJ = 6
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(aJ)%32)))+uint32(_consts[39]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(D&63|bQ<<(uint(aJ)%32))+uint32(_consts[40]))))
	if bR != 1 {
		k = C
		goto g
	}
p:
	ae = C + 2
	if uint32(ae) < uint32(B) {
		C = ae
		goto z
	}
	k = ae
g:
	if uint32(B) <= uint32(k) {
		goto B
	}
	O = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if uint32(E) <= 127 {
		goto D
	}
	if E == 160 {
		goto q
	}
	aK = 6
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(aK)%32)))+uint32(_consts[39]))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E&63|bT<<(uint(aK)%32))+uint32(_consts[40]))))
	if bU != 1 {
		q = O
		goto h
	}
q:
	if uint32(k) < uint32(P) {
		O = P
		goto C
	}
	q = P
h:
	if q == k {
		goto E
	}
	if uint32(q-k) < 4 {
		goto F
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch ce - 43 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
F:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	a3 = j + 8
	R = 0
	ch = m.G0
	h = ch - 32
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(I-t) < 6 {
		goto r
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ci != 48 {
		goto r
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	switch cj - 66 {
	case 0, 32:
		goto I
	default:
	case 13, 45:
		goto J
	case 22, 54:
		goto K
	}
r:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	m.StepsLeft = b - 1
	cn = Fn5392(m, l0, h, 10, 0, w, R)
	a = m.M
	b = m.StepsLeft
	S = cn
i:
	m.G0 = h + 32
	J = S
b:
	m.G0 = j + 32
	T = J
L:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if co&1 != 0 {
		goto M
	}
	a6 = 3
N:
	if T != 0 {
		goto O
	}
	a7 = a6
P:
	a8 = a7
	goto x
y:
	u = c + 11
	bj = m.G0
	d = bj - 32
	m.G0 = d
	v = l + ao
	if uint32(v) <= uint32(l) {
		e = l
		goto j
	}
	x = l
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= U {
		goto R
	}
	if U != -96 {
		e = x
		goto j
	}
S:
	ap = x + 1
	if ap != v {
		x = ap
		goto Q
	}
	e = v
j:
	if uint32(v) <= uint32(e) {
		i = v
		goto k
	}
	L = v
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = L - 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if 0 <= W {
		goto U
	}
	if W != -96 {
		i = L
		goto k
	}
V:
	if uint32(e) < uint32(V) {
		L = V
		goto T
	}
	i = e
k:
	if i == e {
		goto W
	}
	if uint32(i-e) < 2 {
		goto X
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch bF - 43 {
	case 0:
		goto Y
	default:
	case 2:
		goto Z
	}
X:
	if uint32(i-e) < 3 {
		goto s
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bI != 48 {
		goto s
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch bJ - 66 {
	case 0, 32:
		goto aa
	default:
	case 13, 45:
		goto ab
	case 22, 54:
		goto ac
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	m.StepsLeft = b - 1
	bN = Fn5391(m, l0, d+24, 10, 0, u)
	a = m.M
	b = m.StepsLeft
	p = bN
a:
	m.G0 = d + 32
	T = p
	goto L
R:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[44]))))
	if bk != 0 {
		goto S
	}
	e = x
	goto j
U:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[44]))))
	if bl != 0 {
		goto V
	}
	i = L
	goto k
W:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1313)))
	if bm != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bE = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	o = bE
l:
	if o == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(aG))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aG
	p = o
	goto a
ad:
	f = y + 1424
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = X + 24
	if uint32(aq) <= uint32(bn) {
		goto af
	}
	Y = 1
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	au = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if au == 99 {
		goto ag
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bt != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bu+832, au)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bq+bv))))
	if bw != 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = aa + 8
	az = aa + 24
	if uint32(az) <= uint32(bx) {
		goto ah
	}
	m.StepsLeft = b - 1
	bz = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if bz != 99 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = ab + 8
	aC = ab + 24
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(bA) < uint32(aC) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y | f
	bB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = bB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD
	if aD != 200 {
		N = aB
		goto d
	}
	aE = aB
ai:
	ac = n
	aF = aE
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(ac)+156)) = f
	ad = aF
t:
	o = ad
	goto l
af:
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = f | ar
	bo = *(*int32)(unsafe.Add(a, uint32(y)+1440))
	as = bo + ar
	*(*int32)(unsafe.Add(a, uint32(y)+1440)) = as
	at = X + 8
	if as != 200 {
		o = at
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1432)) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = f
	o = at
	goto l
d:
	ad = N
	goto t
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	av = Z + 8
	aw = Z + 24
	br = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(br) < uint32(aw) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | f
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = bs + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ax
	if ax != 200 {
		N = av
		goto d
	}
	ac = A
	aF = av
	goto aj
ak:
	ad = 0
	goto t
c:
	m.StepsLeft = b - 1
	bC = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	N = bC
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y | f
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = by + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aA
	if aA == 200 {
		aE = ay
		goto ai
	}
	N = ay
	goto d
ae:
	p = 0
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + aH
	m.StepsLeft = b - 1
	bH = Fn5391(m, l0, d+8, 10, aH, u)
	a = m.M
	b = m.StepsLeft
	p = bH
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + 1
	m.StepsLeft = b - 1
	bG = Fn5391(m, l0, d+16, 10, 0, u)
	a = m.M
	b = m.StepsLeft
	p = bG
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + 2
	m.StepsLeft = b - 1
	bM = Fn5391(m, l0, d+24, 8, 0, u)
	a = m.M
	b = m.StepsLeft
	p = bM
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + 2
	m.StepsLeft = b - 1
	bL = Fn5391(m, l0, d+24, 16, 0, u)
	a = m.M
	b = m.StepsLeft
	p = bL
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	aI = 2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + aI
	m.StepsLeft = b - 1
	bK = Fn5391(m, l0, d+24, aI, 0, u)
	a = m.M
	b = m.StepsLeft
	p = bK
	goto a
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[44]))))
	if bP != 0 {
		goto p
	}
	k = C
	goto g
B:
	q = B
	goto h
D:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[44]))))
	if bS != 0 {
		goto q
	}
	q = O
	goto h
E:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1313)))
	if bV != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cd = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	s = cd
m:
	if s == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	a1 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(a1))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a1
	J = s
	goto b
al:
	g = F + 1424
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aL = af + 24
	if uint32(aL) <= uint32(bW) {
		goto an
	}
	ag = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aP = Fn3680(m, H)
	a = m.M
	b = m.StepsLeft
	if aP == 99 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if b2 != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, b3+832, aP)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[45]))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+b4))))
	if b5 != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = ai + 8
	aU = ai + 24
	if uint32(aU) <= uint32(b6) {
		goto ap
	}
	m.StepsLeft = b - 1
	b8 = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if b8 != 99 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	aW = aj + 8
	aX = aj + 24
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(b9) < uint32(aX) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag | g
	ca = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = ca + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	if aY != 200 {
		Q = aW
		goto f
	}
	aZ = aW
aq:
	ak = r
	a0 = aZ
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(ak)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ak)+156)) = g
	al = a0
u:
	s = al
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = g | aM
	bX = *(*int32)(unsafe.Add(a, uint32(F)+1440))
	aN = bX + aM
	*(*int32)(unsafe.Add(a, uint32(F)+1440)) = aN
	aO = af + 8
	if aN != 200 {
		s = aO
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1432)) = bY
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = g
	s = aO
	goto m
f:
	al = Q
	goto u
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	aQ = ah + 8
	aR = ah + 24
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(b0) < uint32(aR) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | g
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aS
	if aS != 200 {
		Q = aQ
		goto f
	}
	ak = H
	a0 = aQ
	goto ar
as:
	al = 0
	goto u
e:
	m.StepsLeft = b - 1
	cb = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	Q = cb
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag | g
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aV
	if aV == 200 {
		aZ = aT
		goto aq
	}
	Q = aT
	goto f
am:
	J = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = k + 2
	m.StepsLeft = b - 1
	cg = Fn5392(m, l0, j+16, 10, 1, w, 0)
	a = m.M
	b = m.StepsLeft
	J = cg
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k + 2
	a2 = 0
	m.StepsLeft = b - 1
	cf = Fn5392(m, l0, j+24, 10, a2, w, a2)
	a = m.M
	b = m.StepsLeft
	J = cf
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t + 4
	a5 = 8
	m.StepsLeft = b - 1
	cm = Fn5392(m, l0, h+a5, a5, 0, w, R)
	a = m.M
	b = m.StepsLeft
	S = cm
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t + 4
	a4 = 16
	m.StepsLeft = b - 1
	cl = Fn5392(m, l0, h+a4, a4, 0, w, R)
	a = m.M
	b = m.StepsLeft
	S = cl
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t + 4
	m.StepsLeft = b - 1
	ck = Fn5392(m, l0, h+24, 2, 0, w, R)
	a = m.M
	b = m.StepsLeft
	S = ck
	goto i
M:
	a6 = T
	goto N
O:
	a7 = T
	goto P
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, i, c, v, J, bh, bi, bj, av, bk, aw, K, p, bl, L, t int32
	var N, O, bm, w, bn, bo, ax, bp, ay, d, az, x, bq, br, aA, P int32
	var Q, aB, bs, bt, bu, bv, bw, bx, aC, by, bz, n, aD, bA, bB, bC int32
	var bD, bE, R, aE, bF, bG, bH, S, bI, bJ, aF, bK, bL, bM, aG, bN int32
	var aH, T, bO, aI, bP, h, aJ, E, u, bQ, bR, bS, aK, bT, aL, aM int32
	var aN, aO, bU, aP, bV, bW, bX, B, aQ, aR, U, V, bY, bZ, b0, aS int32
	var W, X, b1, aT, q, F, Y, aU, b2, g, b3, b4, aV, b5, b6, b7 int32
	var b8, b9, aW, ca, cb, cc, j, G, cd, ce, aX, cf, Z, C, H, cg int32
	var aa, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, f, ab, aY, ac, y int32
	var aZ, cr, cs, a0, ad, ae, af, a1, ct, cu, cv, cw, cx, cy, k, z int32
	var cz, cA, a2, cB, a3, e, a4, A, a5, cC, cD, a6, ag, ah, ai, a7 int32
	var cE, cF, cG, cH, cI, cJ, a8, cK, cL, o, a9, cM, cN, cO, cP, cQ int32
	var aj, ba, cR, cS, cT, ak, cU, cV, l, bb, bc, bd, I, be, cW, bf int32
	var cX, cY, cZ, c0, r, al, c1, c2, s, am, c3, D, c4, c5, c6, c7 int32
	var c8, c9, an, ao, ap, aq int32
	var ar, da, db, bg, as, at, dc int64
	_, _, _, _, _ = bz, bI, b9, cL, cU
	au = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	J = Fn5437(m, v+900, l1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aG) <= 16 {
		goto p
	}
	aH = 25
q:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	aI = i + -32
	bP = m.G0
	h = bP - 16
	m.G0 = h
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if aJ == 45 {
		goto r
	}
	E = aJ
s:
	switch E - 2 {
	case 0:
		u = T
		goto b
	default:
	case 3:
		goto t
	case 7:
		goto u
	case 11:
		goto v
	case 15:
		goto w
	case 19:
		goto x
	case 23:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return aq
g:
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	aq = ao
	goto f
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = c8
	ao = D
	ap = c9
	goto g
z:
	D = 0
	goto d
A:
	c2 = m.G0
	s = c2 - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8579281
	am = s + 32
	m.StepsLeft = b - 1
	Fn3720(m, am, 8452071, s+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	c3 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn973(m, c3, 8631474, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = am
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c0 = m.G0
	r = c0 - 1056
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8579281
	al = r + 32
	m.StepsLeft = b - 1
	Fn3720(m, al, 8452071, r+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	c1 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn973(m, c1, 8631474, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = al
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	aq = 0
	goto f
o:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	av = int32(uint32(bj)>>6) & 31
	if uint32(av) <= 16 {
		goto D
	}
	aw = 25
E:
	K = 0
	m.StepsLeft = b - 1
	p = Fn1633(m, l0, aw&255, base.B2i32(bi != K), i+-24, K)
	a = m.M
	b = m.StepsLeft
	if p == K {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl != 0 {
		goto F
	}
G:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	aq = p
	goto f
D:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))))
	aw = bk
	goto E
F:
	L = 0
	t = 1
	N = au
	O = au
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = t - 1
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ax = int32(uint32(bo)>>6) & 31
	if uint32(w) < uint32(ax) {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = bp - ax<<3 + L
J:
	ar = *(*int64)(unsafe.Add(a, uint32(bm+N)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = ar
	if uint64(ar) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar)&-1048576)))
	if d == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if az != p {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(w) < uint32(x) {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aA = br + x
	if uint32(aA) < uint32(w) {
		goto h
	}
	P = aA
L:
	if uint32(w) < uint32(x) {
		goto M
	}
	Q = x
N:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Q
	if uint32(t) < uint32(P) {
		goto O
	}
	aB = t
P:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aB - Q
c:
	aF = 1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(t) < uint32(bK) {
		L = L + 8
		t = t + aF
		N = N + 16
		O = O + aF
		goto H
	}
	goto G
I:
	ay = p + 16 + O<<3
	goto J
h:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bs != 1 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if bt != 0 {
		goto c
	}
	if az != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = p
	bv = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bv) < uint32(bw) {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if bx == 0 {
		goto S
	}
T:
	n = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+144))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+968))
	if bB == 3 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if bC != 99 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	R = bE - 1
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(aE) <= uint32(R) {
		goto U
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = bG - -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	S = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	bI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(S)+1260)), base.Ui32(int32(1))))
	bJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S)+1276)), uint32(bJ))
	m.StepsLeft = b - 1
	Fn7353(m, S)
	a = m.M
	b = m.StepsLeft
m:
	goto c
K:
	if uint32(t) < uint32(x) {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	P = bq + x
	goto L
M:
	Q = w
	goto N
O:
	aB = P
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto B
	}
	goto R
S:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aC)
	by = *(*int32)(unsafe.Add(a, uint32(d)+252))
	bz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(by)+2284)), base.Ui32(aC)))
	goto T
U:
	m.StepsLeft = b - 1
	Fn10874(m, R, aE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[46]))))
	aH = bN
	goto q
V:
	U = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	if B == 0 {
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY == 0 {
		an = U
		ao = B
		ap = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + -32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS != 0 {
		goto X
	}
	I = B
Y:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	cW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = 48
	if cW&bf == bf {
		D = I
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)+908))
	*(*int32)(unsafe.Add(a, uint32(v)+912)) = cX
	dc = *(*int64)(unsafe.Add(a, uint32(v)+900))
	*(*int64)(unsafe.Add(a, uint32(v)+904)) = dc
	*(*int32)(unsafe.Add(a, uint32(v)+900)) = be
	D = I
	goto d
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+56)))
	aK = *(*int32)(unsafe.Add(a, uint32(bS+u<<2)+876))
	if aK != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	aL = Fn5434(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	if aL == 0 {
		goto aa
	}
	aO = h + 12
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(aI)))
	aP = 0
	m.StepsLeft = b - 1
	bV = Fn1633(m, l0, E, base.B2i32(bU != aP), aO, aP)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = bV
	aQ = bX
	aR = bW
ac:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	m.G0 = h + 16
	goto V
t:
	u = 1
	goto b
y:
	u = 6
	goto b
x:
	u = 5
	goto b
w:
	u = 4
	goto b
v:
	u = 3
	goto b
u:
	u = 2
	goto b
r:
	E = 2
	goto s
aa:
	B = 0
	aQ = aN
	aR = aM
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 20
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bT
	aO = h + 12
	goto ab
W:
	an = U
	ao = 0
	ap = V
	goto g
X:
	W = i + -4
	X = i + -36
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = aS << 4
	q = 1
	F = b1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	da = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = da
	if Y&1 != 0 {
		goto ae
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn6985(m, i+-52, ca, l0, Y)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cb != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cy = Fn5893(m, l0, W, X, 7, i+-52)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	a2 = int32(uint32(cA)>>6) & 31
	if uint32(k) < uint32(a2) {
		goto ag
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a3 = cB + (k-a2)<<3
ah:
	at = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(a3))) = at
	if uint64(at) < 18446743571198377984 {
		l = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(at)&-1048576)))
	if e == 0 {
		l = q
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if a4 != z {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(k) < uint32(A) {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a6 = cD + A
	if uint32(a6) < uint32(k) {
		goto i
	}
	ag = k + 1
	ah = a6
aj:
	if uint32(k) < uint32(A) {
		goto ak
	}
	ai = A
al:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ai
	if uint32(ag) < uint32(ah) {
		goto am
	}
	a7 = ag
an:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = a7 - ai
	l = q
a:
	bb = 16
	bc = aT - bb
	if bc != 0 {
		aT = bc
		q = l
		F = F + bb
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l&1 == 0 {
		D = bd
		goto d
	}
	I = bd
	goto Y
ae:
	aU = 0
	b2 = m.G0
	g = b2 - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	db = *(*int64)(unsafe.Add(a, uint32(i+-24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = db
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b3
	b4 = 127
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(b4)
	aV = g + 4
	m.StepsLeft = b - 1
	b5 = Fn7000(m, l0, W, X, g+24, aV)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b5 != 0 {
		goto ao
	}
ap:
	aW = 0
aq:
	m.G0 = g + 48
	if aW != 0 {
		l = aU
		goto a
	}
	D = aU
	goto d
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b8 == 0 {
		aW = 1
		goto aq
	}
	m.StepsLeft = b - 1
	b9 = Fn1070(m, aV, l0, W, X)
	a = m.M
	b = m.StepsLeft
	goto ap
af:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = int32(uint32(cc) >> 8)
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aX = int32(uint32(ce)>>6) & 31
	if uint32(j) < uint32(aX) {
		goto ar
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Z = cf + (j-aX)<<3
as:
	bg = *(*int64)(unsafe.Add(a, uint32(Z)))
	if uint64(bg) < 18446743571198377984 {
		goto e
	}
	C = base.I32_wrap_i64(bg)
	H = C & -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if cg != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if ch == 0 {
		goto e
	}
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(ci)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if cj == 1 {
		goto at
	}
au:
	co = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, co, C, cq)
	a = m.M
	b = m.StepsLeft
e:
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(Z))) = as
	if uint64(as) < 18446743571198377984 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(as)&-1048576)))
	if f == 0 {
		goto j
	}
	ab = 1
	aY = *(*int32)(unsafe.Add(a, uint32(f)+188))
	ac = G | 0
	if aY != ac {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(j) < uint32(y) {
		goto av
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a0 = cs + y
	if uint32(a0) < uint32(j) {
		goto k
	}
	ad = j + ab
	ae = a0
aw:
	if uint32(j) < uint32(y) {
		goto ax
	}
	af = y
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = af
	if uint32(ad) < uint32(ae) {
		goto az
	}
	a1 = ad
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a1 - af
j:
	l = 0
	goto a
ar:
	Z = G + j<<3 + 16
	goto as
at:
	ck = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+68))
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm+172)))
	if cl != cn {
		goto e
	}
	goto au
k:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ct != 1 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if cu != 0 {
		goto l
	}
	if aY != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ac
	cw = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cw) < uint32(cx) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
l:
	goto j
av:
	aZ = j + ab
	if uint32(aZ) < uint32(y) {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ad = aZ
	ae = cr + y
	goto aw
ax:
	af = j
	goto ay
az:
	a1 = ae
	goto aA
aD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cv = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto aD
	}
	goto aC
ag:
	a3 = z + k<<3 + 16
	goto ah
i:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cE != 1 {
		l = q
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if cF != 0 {
		l = q
		goto a
	}
	if a4 != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = z
	cH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cH) < uint32(cI) {
		l = q
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if cJ == 0 {
		goto aG
	}
aH:
	o = *(*int32)(unsafe.Add(a, uint32(e)+256))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+144))
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+968))
	if cN == 3 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if cO != 99 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aj = cQ - 1
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ba) <= uint32(aj) {
		goto aI
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+aj<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(o))) = cS - -1048576
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	ak = *(*int32)(unsafe.Add(a, uint32(cT)+68))
	cU = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ak)+1260)), base.Ui32(int32(1))))
	cV = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+1276)), uint32(cV))
	m.StepsLeft = b - 1
	Fn7353(m, ak)
	a = m.M
	b = m.StepsLeft
n:
	l = q
	goto a
ai:
	a5 = k + 1
	if uint32(a5) < uint32(A) {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ag = a5
	ah = cC + A
	goto aj
ak:
	ai = k
	goto al
am:
	a7 = ah
	goto an
aE:
	m.StepsLeft = b - 1
	cG = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto A
	}
	goto aF
aG:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(a8)
	cK = *(*int32)(unsafe.Add(a, uint32(e)+252))
	cL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cK)+2284)), base.Ui32(a8)))
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10874(m, aj, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, f, c, d, bF, an, bG, x, bH, bI, e, l, bJ, bK, ao int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, ap, bT, aq, ar, as, bU, bV, at int32
	var bW, au, av, H, I, bX, g, bY, aw, J, ax, ay, az, K, bZ, b0 int32
	var aA, b1, b2, aB, b3, b4, b5, b6, aC, L, b7, b8, b9, aD, ca, h int32
	var N, j, k, aE, cb, aF, y, aG, cc, O, aH, cd, aI, aJ, aK, ce int32
	var P, aL, cf, aM, aN, cg, ch, ci, cj, ck, cl, cm, Q, cn, n, z int32
	var R, aO, aP, aQ, A, aR, aS, S, T, co, cp, cq, cr, aT, aU, U int32
	var V, W, aV, aW, aX, cs, o, X, Y, aY, B, aZ, a0, Z, aa, ct int32
	var cu, cv, a1, ab, a2, p, cw, a3, a4, cx, ac, a5, a6, a7, cy, a8 int32
	var a9, ba, bb, bc, C, bd, be, bf, ad, bg, bh, bi, ae, bj, af, ag int32
	var bk, cz, bl, bm, bn, bo, D, cA, bp, bq, br, bs, bt, E, bu, bv int32
	var bw, ah, bx, by, bz, ai, bA, aj, ak, bB, cB, bC, q, r, cC, cD int32
	var s int32
	var bD, cE, t, cF, cG, cH, al, am, cI, cJ, F, u, cK, v, G, bE int64
	_ = b7
	i = l1
	w = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	an = d + 2000
	m.StepsLeft = b - 1
	Fn5884(m, f+-40, an, f+-52)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = *(*int64)(unsafe.Add(a, uint32(bG)+4048))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bD
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x == w {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(bI) < 2 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
		goto c
	}
	l = e & -1048576
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e-8)))
	ao = bK & -4
m:
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+8))))
	if bM != 0 {
		goto n
	}
	ap = l - -64
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>6)&16380-256)))))
	aq = int32(uint32(e) >> 3)
	if int32(uint32(bT)>>(uint(aq)%32))&1 != 0 {
		goto c
	}
	ar = 1
	as = aq&131071 + ar
	bU = 0
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(as)>>3)&32764-256)))))
	if int32(uint32(bV)>>(uint(as)%32))&ar == bU {
		goto c
	}
	at = 7
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[0])))
	if uint32(at) <= uint32(au) {
		goto o
	}
	av = au
p:
	H = e | av
	I = 0
	bX = m.G0
	g = bX - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(I)
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY+172)))
	if aw != 0 {
		goto q
	}
	az = I
r:
	K = H & -1048576
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if bZ == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H&-8-8)))
	aA = b0 & -4
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if b2 != 1 {
		goto u
	}
	aC = az
v:
	if aC == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L == 0 {
		goto i
	}
	b7 = 8
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	b9 = b8 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(L)+8)), uint32(b9))
i:
	m.G0 = g + 16
c:
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	s = ca
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b - 1
	h = Fn3396(m, l0, 30)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		s = w
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(i))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	if uint32(N) < 2 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 8
	k = j + 128
	aE = f + -52
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if cb != 1 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+256))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aG != 0 {
		goto w
	}
x:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if aK != 0 {
		goto y
	}
z:
	cg = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if cg != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(cj) < uint32(ck) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 20)
	a = m.M
	b = m.StepsLeft
a:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cl&64 != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cE = *(*int64)(unsafe.Add(a, uint32(cn)+4048))
	if cE != bD {
		goto E
	}
F:
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(n) < 2 {
		goto b
	}
	z = d + 2016
	t = *(*int64)(unsafe.Add(a, uint32(d)+2016))
	R = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if R != 0 {
		goto G
	}
	D = n
	bE = t
H:
	m.StepsLeft = b - 1
	cA = Fn3768(m, z, int32(1)<<(uint(32-base.I32_wrap_i64(bE)&255)%32))
	a = m.M
	b = m.StepsLeft
	if cA == 2 {
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2016)))
	bq = 32 - bp
	br = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	bs = int32(uint32(D) >> (uint(bp) % 32))
	bt = 2
	E = br + bs<<(uint(bt)%32)
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bu) < uint32(bt) {
		goto I
	}
	bw = -1
	ah = 1
	bx = bs
	by = E
	bz = bu
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz | ai
	bA = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	aj = int32(int64(bw<<(uint(bq)%32))^int64(bw)) & (ah + bx)
	ak = bA + aj<<2
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(ai) < uint32(bB) {
		ah = ah + ai
		bx = aj
		by = ak
		bz = bB
		goto J
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bA + int32(1)<<(uint(32-cB)%32)<<(uint(bC)%32) + aj<<(uint(bC)%32)
	q = ak
	r = D
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cC))) = h
	cD = *(*int32)(unsafe.Add(a, uint32(d)+2028))
	*(*int32)(unsafe.Add(a, uint32(d)+2028)) = cD + 1
K:
	s = h
	goto d
l:
	ao = l + 32
	goto m
n:
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(bN)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, bP, e, bR)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	s = bS
	goto d
o:
	av = at
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	if J != 0 {
		goto L
	}
M:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ay)
	az = ay
	goto r
L:
	ax = 0
	m.StepsLeft = b - 1
	Fn1154(m, J, 8495374, ax, g+8, 31, ax)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	aD = 0
	m.StepsLeft = b - 1
	Fn10874(m, aD, aD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aA = K + 32
	goto t
u:
	aB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+3444))
	if b3 == 0 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+3440))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.StepsLeft = b - 1
	Fn3524(m, b5, H)
	a = m.M
	b = m.StepsLeft
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	aC = b6
	goto v
O:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	O = cc
	aH = aG << 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(aF-cd) <= 1048575 {
		goto a
	}
	aI = 4
	aJ = aH - aI
	if aJ != 0 {
		O = O + aI
		aH = aJ
		goto P
	}
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+80))
	P = ce
	aL = aK << 2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aF-cf) <= 1048575 {
		goto a
	}
	aM = 4
	aN = aL - aM
	if aN != 0 {
		P = P + aM
		aL = aN
		goto Q
	}
	goto z
A:
	m.StepsLeft = b - 1
	ch = Fn1535(m, k, j+156)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto O
	}
	goto B
C:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5622(m, cm+24240, l0)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn5884(m, f+-40, an, f+-52)
	a = m.M
	b = m.StepsLeft
	goto F
b:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	s = w
	goto d
G:
	aO = base.I32_wrap_i64(t) & 255
	aP = int32(uint32(n) >> (uint(aO) % 32))
	aQ = 2
	A = R + aP<<(uint(aQ)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	aR = 32 - aO
	aS = A + int32(1)<<(uint(aR)%32)<<(uint(aQ)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aS
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if S == 0 {
		goto R
	}
	if S&-2 != n {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(aS)))
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if i != co {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if cp != l2 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cq != Q {
		goto f
	}
	cG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	v = cG
	G = t
j:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	if base.I32_wrap_i64(v) != 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bo) <= 1 {
		goto b
	}
	D = bo
	bE = G
	goto H
R:
	cF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	v = cF
	G = t
	goto j
f:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(cr)
	aT = -1
	cH = *(*int64)(unsafe.Add(a, uint32(c)+48))
	aU = A
	U = S
	V = 1
	W = R
	aV = aP
	aW = w
	al = cH
	am = t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = f + -16
	if aW != 0 {
		o = W
		X = aX
		F = al
		u = am
		Y = 1
		goto k
	}
	if U == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = U | 1
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+2016))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	o = cs
	X = f + -8
	F = al
	u = cJ
	Y = 0
k:
	aY = (V + aV) & int32(int64(aT<<(uint(aR)%32))^int64(aT))
	B = o + aY<<2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	if o != 0 {
		goto V
	}
	aZ = 0
W:
	a0 = B + aZ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a0
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z != 0 {
		goto X
	}
	a1 = X
Y:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	cK = *(*int64)(unsafe.Add(a, uint32(a1)))
	v = cK
	G = u
	goto j
U:
	cI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	o = W
	X = aX
	F = cI
	u = am
	Y = 1
	goto k
V:
	aZ = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto W
g:
	aU = B
	U = Z
	V = V + 1
	W = o
	aV = aY
	aW = Y
	al = F
	am = u
	goto T
X:
	if Z&-2 != n {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a0)))
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i != ct {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if cu != l2 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cv != Q {
		goto g
	}
	a1 = f + -8
	goto Y
S:
	ab = base.I32_wrap_i64(int64(uint64(v) >> 32))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 2 <= uint32(a2) {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(p) <= 1 {
		goto b
	}
	if a2 == 1 {
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+2032))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+2028))
	ac = 32 - base.I32_wrap_i64(G)&255
	if uint32(a4+cx) < uint32(int32(uint32(int32(3)<<(uint(ac)%32))>>2)) {
		q = ab
		r = p
		goto e
	}
	a5 = 2
	a6 = int32(1) << (uint(ac) % 32)
	if uint32(a4) < uint32(int32(uint32(a6)>>(uint(a5)%32))) {
		goto aa
	}
	a7 = a6
ab:
	m.StepsLeft = b - 1
	cy = Fn3768(m, z, a7)
	a = m.M
	b = m.StepsLeft
	if cy == 2 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2016)))
	a9 = 32 - a8
	ba = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	bb = int32(uint32(p) >> (uint(a8) % 32))
	bc = 2
	C = ba + bb<<(uint(bc)%32)
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bd) < uint32(bc) {
		goto ac
	}
	bf = -1
	ad = 1
	bg = bb
	bh = C
	bi = bd
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi | ae
	bj = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	af = int32(int64(bf<<(uint(a9)%32))^int64(bf)) & (ad + bg)
	ag = bj + af<<2
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ae) < uint32(bk) {
		ad = ad + ae
		bg = af
		bh = ag
		bi = bk
		goto ad
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bl = 2
	bm = ag
	bn = bj + int32(1)<<(uint(32-cz)%32)<<(uint(bl)%32) + af<<(uint(bl)%32)
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	q = bm
	r = p
	goto e
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+2032))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+2032)) = cw - a3
	q = ab
	r = p | a3
	goto e
aa:
	a7 = a5 << (uint(ac) % 32)
	goto ab
ac:
	if ba != 0 {
		goto af
	}
	be = 0
ag:
	bm = C
	bn = C + be<<2
	goto ae
af:
	be = int32(1) << (uint(a9) % 32)
	goto ag
I:
	if br != 0 {
		goto ah
	}
	bv = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E + bv<<2
	q = E
	r = D
	goto e
ah:
	bv = int32(1) << (uint(bq) % 32)
	goto ai
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, a7, b, B, a8, a9, C, ar, as, at, au, av, D, E, aw, i int32
	var F, G, ax, ay, az, o, aA, aB, H, I, J, ba, bb, bc, bd, be int32
	var bf, aC, aD, aE, K, L, N, aF, aG, bg, O, j, P, aH, p, aI int32
	var aJ, Q, bh, R, S, bi, bj, bk, bl, bm, bn, bo, bp, bq, aK, br int32
	var d, T, bs, g, q, h, bt, bu, bv, bw, bx, by, bz, bA, bB, aL int32
	var bC, bD, aM, aN, aO, bE, bF, r, bG, U, bH, bI, V, aP, bJ, bK int32
	var bL, bM, W, X, aQ, e, Y, aR, aS, aT, s, aU, aV, Z, t, bN int32
	var aa, ab, bO, bP, bQ, bR, bS, bT, bU, bV, bW, k, aW, aX, aY, ac int32
	var ad, ae, aZ, a0, bX, af, l, ag, a1, u, a2, a3, ah, bY, ai, aj int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, a4, b8, f, ak, b9, al, am int32
	var n int32
	var a5, ca, cb, cc, an, ao, cd, ce, v, w, cf, x, a6, cg, ch, ci int64
	var ap, aq, cj, ck, y, z, cl int64
	_ = bG
	A = 0
	a7 = m.G0
	b = a7 - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 1 {
		C = 32
		goto h
	}
	if uint32(B) < 2 {
		C = 0
		goto h
	}
	m.StepsLeft = c - 1
	a8 = Fn1423(m, B, b+8)
	a = m.M
	c = m.StepsLeft
	if a8 == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = base.I32_rotl(a9, int32(5))
h:
	ar = -2
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = -1640531527
	E = 5
	aw = (as ^ base.I32_rotl((at^base.I32_rotl((au^base.I32_rotl((C^av)*D, E))*D, E))*D, E)) * -480352335
	if uint32(aw) <= 1 {
		goto o
	}
	i = aw & ar
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if F == 0 {
		al = A
		am = A
		goto g
	}
	G = l1 + 16
	a5 = *(*int64)(unsafe.Add(a, uint32(G)))
	ax = base.I32_wrap_i64(a5) & 255
	ay = int32(uint32(i) >> (uint(ax) % 32))
	az = 2
	o = F + ay<<(uint(az)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aA = 32 - ax
	aB = o + int32(1)<<(uint(aA)%32)<<(uint(az)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H == 0 {
		goto q
	}
	if H&-2 != i {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(aB)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if av != ba {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if au != bb {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bc != bd {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if at != be {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bf != as {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = cb
i:
	g = base.I32_wrap_i64(int64(uint64(x) >> 32))
	q = base.I32_wrap_i64(x)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 0 {
		goto d
	}
	if q == 0 {
		al = g
		am = A
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bt) < 2 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bv)
	if bu == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	m.StepsLeft = c - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, h, q, 8487296)
	a = m.M
	c = m.StepsLeft
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bA)
	if bz != 0 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bB&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
t:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aM = 1
	aN = bD - aM
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aN
	aO = 32
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bF != 0 {
		goto u
	}
	r = 0
v:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aN)) == 0 {
		goto w
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 1 {
		V = aO
		goto j
	}
	if uint32(U) < 2 {
		V = 0
		goto j
	}
	m.StepsLeft = c - 1
	bH = Fn1423(m, U, b+8)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = base.I32_rotl(bI, int32(5))
j:
	aP = -2
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = -1640531527
	X = 5
	aQ = (bJ ^ base.I32_rotl((bK^base.I32_rotl((bL^base.I32_rotl((V^bM)*W, X))*W, X))*W, X)) * -480352335
	if uint32(aQ) <= 1 {
		goto z
	}
	e = aQ & aP
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Y == 0 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(G)))
	aR = base.I32_wrap_i64(a6) & 255
	aS = int32(uint32(e) >> (uint(aR) % 32))
	aT = 2
	s = Y + aS<<(uint(aT)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	aU = 32 - aR
	aV = s + int32(1)<<(uint(aU)%32)<<(uint(aT)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		goto C
	}
	if Z&-2 != e {
		goto k
	}
	t = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(aV)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bN != bO {
		k = t
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bP != bQ {
		k = t
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bR != bS {
		k = t
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bT != bU {
		k = t
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = base.B2i32(bV == bW)
e:
	if k == 0 {
		goto k
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	n = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	n = i
	goto f
n:
	br = m.G0
	d = br - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8524949
	T = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, T, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bs = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = c - 1
	Fn973(m, bs, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = T
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = ar
	goto p
q:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = ca
	goto i
a:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	aD = -1
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	aE = o
	K = H
	L = 1
	N = F
	aF = aC
	aG = ay
	an = a5
	ao = cc
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aF != 0 {
		O = b
		j = N
		v = an
		w = ao
		P = 1
		goto l
	}
	if K == 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = K | 1
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = b + 8
	j = bg
	v = ce
	w = ao
	P = 0
l:
	aH = (L + aG) & int32(int64(aD<<(uint(aA)%32))^int64(aD))
	p = j + aH<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if j != 0 {
		goto F
	}
	aI = 0
G:
	aJ = p + aI<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q != 0 {
		goto H
	}
	aK = O
I:
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	cf = *(*int64)(unsafe.Add(a, uint32(aK)))
	x = cf
	goto i
E:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	O = b
	j = N
	v = an
	w = cd
	P = 1
	goto l
F:
	aI = int32(1) << (uint(32-base.I32_wrap_i64(v)&255) % 32)
	goto G
b:
	aE = p
	K = Q
	L = L + 1
	N = j
	aF = P
	aG = aH
	an = v
	ao = w
	goto D
H:
	if Q&-2 != i {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if bh != bi {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bj != bk {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bl != bm {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bn != bo {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bp != bq {
		goto b
	}
	aK = b + 8
	goto I
d:
	al = g
	am = q
	goto g
r:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bw)
	goto d
s:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bC + aL
	goto t
u:
	r = aM << (uint(aO-bE) % 32)
	goto v
w:
	m.StepsLeft = c - 1
	bG = Fn3768(m, G, int32(uint32(r)>>1))
	a = m.M
	c = m.StepsLeft
	goto x
y:
	b8 = m.G0
	f = b8 - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8524949
	ak = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, ak, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	b9 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = c - 1
	Fn973(m, b9, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = aP
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = e
	goto f
C:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	n = e
	goto f
k:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	aX = -1
	ci = *(*int64)(unsafe.Add(a, uint32(b)))
	aY = s
	ac = Z
	ad = 1
	ae = Y
	aZ = aW
	a0 = aS
	ap = a6
	aq = ci
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aZ != 0 {
		af = b
		l = ae
		y = ap
		z = aq
		ag = 1
		goto m
	}
	if ac == 1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac | 1
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	af = b + 8
	l = bX
	y = ck
	z = aq
	ag = 0
m:
	a1 = (ad + a0) & int32(int64(aX<<(uint(aU)%32))^int64(aX))
	u = l + a1<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l != 0 {
		goto L
	}
	a2 = 0
M:
	a3 = u + a2<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah != 0 {
		goto N
	}
	a4 = af
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	cl = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	n = e
	goto f
K:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = b
	l = ae
	y = ap
	z = cj
	ag = 1
	goto m
L:
	a2 = int32(1) << (uint(32-base.I32_wrap_i64(y)&255) % 32)
	goto M
c:
	aY = u
	ac = ah
	ad = ad + 1
	ae = l
	aZ = ag
	a0 = a1
	ap = y
	aq = z
	goto J
N:
	if ah&-2 != e {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bY != bZ {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if b0 != b1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if b2 != b3 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if b4 != b5 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b6 != b7 {
		goto c
	}
	a4 = b + 8
	goto O
}
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, aw, y, Z, bE, aa, i, ab, z, ac, bF int64
	var ax, ay, az int64
	var bG, c, n, bH, bI, bJ, aA, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aB, bS, bT, ad, ae, B, aC, aD, bU, bV, bW, bX, bY, aE, af int32
	var ag, aF, bZ, b0, b1, aG, b2, k, b3, aH, aI, C, b4, ah, p, ai int32
	var b5, b6, aJ, aK, b7, b8, b9, ca, cb, cc, aj, aL, cd, g, ce, ak int32
	var aM, al, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, am, cp, cq, a0, an int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, ao, cE, a7, cF, a8, ap, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, aq, N, bj, cT, O, bk, bl int32
	var cU, bm, ar, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var as, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, at, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, au, dz, dA, V, av, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aB&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aB) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if av != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(aA) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + aA*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if au == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(au) | -498216206336
	V = 1
	goto g
F:
	an = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	ao = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cE != 0 {
		goto b
	}
	a7 = ao - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	aq = 1
r:
	m.G0 = L + 16
	if aq == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&1 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8578224
	*(*int32)(unsafe.Add(a, uint32(c))) = 8574863
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	au = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aC = c + 60
	aD = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD != bU {
		goto ad
	}
	aE = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 1073741824 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 49 <= uint64(w) {
		goto ag
	}
ah:
	aL = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce != 0 {
		G = 9
		goto s
	}
	ak = 1
	aM = af << (uint(ak) % 32)
	if uint32(aM) <= uint32(ak) {
		goto ai
	}
	al = aM
aj:
	aN = (0-al)&7 + al
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6092(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	am = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = am
aq:
	au = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 39, aC)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	am = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<1, 8637760)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aF == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	goto ah
au:
	aG = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aH = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+248))
	*(*int32)(unsafe.Add(a, uint32(aH)+248)) = aG
	if aI == aG {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aJ)
	aK = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aK
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aK)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aJ
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	am = 0
	goto t
ai:
	al = ak
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25494056, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 2)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 39, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6067(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	ar = 1
x:
	m.G0 = O + 16
	if ar != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	aw = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aw
	aa = aw
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		aq = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	aq = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6191(m, l0, d, i, ay, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		ar = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	ar = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c3)))
	if as == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if as != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6295(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6297(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6190(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	ax = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(ax&16 == 0) == 0 {
		goto aT
	}
	if ax&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6296(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	at = *(*int32)(unsafe.Add(a, uint32(dk)))
	if at == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if at != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6295(m, l0, d, i, ay, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6297(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6190(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	az = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(az&16 == 0) == 0 {
		goto aV
	}
	if az&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6296(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(av)+8)), uint32(dD))
	goto L
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, av, y, Z, bE, aa, i, ab, z, ac, bF int64
	var aw, ax, ay int64
	var bG, c, n, bH, bI, bJ, az, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aA, bS, bT, ad, ae, B, aB, aC, bU, bV, bW, bX, bY, aD, af int32
	var ag, aE, bZ, b0, b1, aF, b2, k, b3, aG, aH, C, b4, ah, p, ai int32
	var b5, b6, aI, aJ, b7, b8, b9, ca, cb, cc, aj, aK, cd, g, ce, aL int32
	var aM, ak, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, al, cp, cq, a0, am int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, an, cE, a7, cF, a8, ao, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, ap, N, bj, cT, O, bk, bl int32
	var cU, bm, aq, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var ar, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, as, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, at, dz, dA, V, au, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(az) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + az*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	V = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	an = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if cE != 0 {
		goto b
	}
	a7 = an - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = L + 16
	if ap == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&7 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8574436
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575125
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	at = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aB = c + 60
	aC = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bU {
		goto ad
	}
	aD = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 268435456 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 13 <= uint64(w) {
		goto ag
	}
ah:
	aK = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		G = 9
		goto s
	}
	aL = 1
	aM = af << 3
	if uint32(aM) <= uint32(aL) {
		goto ai
	}
	ak = aM
aj:
	aN = (0-ak)&7 + ak
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6091(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	al = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = al
aq:
	at = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 38, aB)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<3, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	goto ah
au:
	aF = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aJ)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aI
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	al = 0
	goto t
ai:
	ak = aL
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25494032, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 8)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 38, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6066(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	aq = 1
x:
	m.G0 = O + 16
	if aq != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	av = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aa = av
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		ap = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	ap = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6189(m, l0, d, i, ax, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		aq = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	aq = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ar == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6292(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6294(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6188(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	aw = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aT
	}
	if aw&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6293(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	if as == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if as != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6292(m, l0, d, i, ax, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6294(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6188(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	ay = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aV
	}
	if ay&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6293(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dD))
	goto L
}
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, av, y, Z, bE, aa, i, ab, z, ac, bF int64
	var aw, ax, ay int64
	var bG, c, n, bH, bI, bJ, az, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aA, bS, bT, ad, ae, B, aB, aC, bU, bV, bW, bX, bY, aD, af int32
	var ag, aE, bZ, b0, b1, aF, b2, k, b3, aG, aH, C, b4, ah, p, ai int32
	var b5, b6, aI, aJ, b7, b8, b9, ca, cb, cc, aj, aK, cd, g, ce, aL int32
	var aM, ak, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, al, cp, cq, a0, am int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, an, cE, a7, cF, a8, ao, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, ap, N, bj, cT, O, bk, bl int32
	var cU, bm, aq, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var ar, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, as, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, at, dz, dA, V, au, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(az) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + az*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	V = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	an = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if cE != 0 {
		goto b
	}
	a7 = an - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = L + 16
	if ap == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&7 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8574436
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575465
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	at = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aB = c + 60
	aC = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bU {
		goto ad
	}
	aD = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 268435456 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 13 <= uint64(w) {
		goto ag
	}
ah:
	aK = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		G = 9
		goto s
	}
	aL = 1
	aM = af << 3
	if uint32(aM) <= uint32(aL) {
		goto ai
	}
	ak = aM
aj:
	aN = (0-ak)&7 + ak
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6090(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	al = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = al
aq:
	at = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 37, aB)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<3, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	goto ah
au:
	aF = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aJ)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aI
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	al = 0
	goto t
ai:
	ak = aL
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25494008, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 8)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 37, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6065(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	aq = 1
x:
	m.G0 = O + 16
	if aq != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	av = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aa = av
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		ap = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	ap = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6187(m, l0, d, i, ax, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		aq = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	aq = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ar == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6289(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6291(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6186(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	aw = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aT
	}
	if aw&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6290(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	if as == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if as != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6289(m, l0, d, i, ax, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6291(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6186(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	ay = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aV
	}
	if ay&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6290(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dD))
	goto L
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, av, y, Z, bE, aa, i, ab, z, ac, bF int64
	var aw, ax, ay int64
	var bG, c, n, bH, bI, bJ, az, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aA, bS, bT, ad, ae, B, aB, aC, bU, bV, bW, bX, bY, aD, af int32
	var ag, aE, bZ, b0, b1, aF, b2, k, b3, aG, aH, C, b4, ah, p, ai int32
	var b5, b6, aI, aJ, b7, b8, b9, ca, cb, cc, aj, aK, cd, g, ce, aL int32
	var aM, ak, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, al, cp, cq, a0, am int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, an, cE, a7, cF, a8, ao, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, ap, N, bj, cT, O, bk, bl int32
	var cU, bm, aq, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var ar, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, as, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, at, dz, dA, V, au, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(az) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + az*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	V = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	an = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if cE != 0 {
		goto b
	}
	a7 = an - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = L + 16
	if ap == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&7 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8574436
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575704
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	at = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aB = c + 60
	aC = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bU {
		goto ad
	}
	aD = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 268435456 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 13 <= uint64(w) {
		goto ag
	}
ah:
	aK = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		G = 9
		goto s
	}
	aL = 1
	aM = af << 3
	if uint32(aM) <= uint32(aL) {
		goto ai
	}
	ak = aM
aj:
	aN = (0-ak)&7 + ak
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6088(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	al = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = al
aq:
	at = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 35, aB)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<3, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	goto ah
au:
	aF = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aJ)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aI
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	al = 0
	goto t
ai:
	ak = aL
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25493960, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 8)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 35, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6063(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	aq = 1
x:
	m.G0 = O + 16
	if aq != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	av = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aa = av
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		ap = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	ap = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6183(m, l0, d, i, ax, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		aq = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	aq = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ar == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6283(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6285(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6182(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	aw = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aT
	}
	if aw&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6284(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	if as == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if as != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6283(m, l0, d, i, ax, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6285(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6182(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	ay = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aV
	}
	if ay&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6284(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dD))
	goto L
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, av, y, Z, bE, aa, i, ab, z, ac, bF int64
	var aw, ax, ay int64
	var bG, c, n, bH, bI, bJ, az, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aA, bS, bT, ad, ae, B, aB, aC, bU, bV, bW, bX, bY, aD, af int32
	var ag, aE, bZ, b0, b1, aF, b2, k, b3, aG, aH, C, b4, ah, p, ai int32
	var b5, b6, aI, aJ, b7, b8, b9, ca, cb, cc, aj, aK, cd, g, ce, aL int32
	var aM, ak, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, al, cp, cq, a0, am int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, an, cE, a7, cF, a8, ao, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, ap, N, bj, cT, O, bk, bl int32
	var cU, bm, aq, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var ar, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, as, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, at, dz, dA, V, au, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(az) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + az*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	V = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	an = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if cE != 0 {
		goto b
	}
	a7 = an - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = L + 16
	if ap == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&3 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8576576
	*(*int32)(unsafe.Add(a, uint32(c))) = 8577910
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	at = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aB = c + 60
	aC = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bU {
		goto ad
	}
	aD = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 536870912 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 25 <= uint64(w) {
		goto ag
	}
ah:
	aK = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		G = 9
		goto s
	}
	aL = 1
	aM = af << 2
	if uint32(aM) <= uint32(aL) {
		goto ai
	}
	ak = aM
aj:
	aN = (0-ak)&7 + ak
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6087(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	al = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = al
aq:
	at = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 34, aB)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<2, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	goto ah
au:
	aF = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aJ)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aI
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	al = 0
	goto t
ai:
	ak = aL
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25493936, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 4)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 34, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6062(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	aq = 1
x:
	m.G0 = O + 16
	if aq != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	av = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aa = av
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		ap = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	ap = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6181(m, l0, d, i, ax, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		aq = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	aq = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ar == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6280(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6282(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6180(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	aw = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aT
	}
	if aw&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6281(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	if as == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if as != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6280(m, l0, d, i, ax, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6282(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6180(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	ay = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aV
	}
	if ay&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6281(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dD))
	goto L
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, av, y, Z, bE, aa, i, ab, z, ac, bF int64
	var aw, ax, ay int64
	var bG, c, n, bH, bI, bJ, az, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aA, bS, bT, ad, ae, B, aB, aC, bU, bV, bW, bX, bY, aD, af int32
	var ag, aE, bZ, b0, b1, aF, b2, k, b3, aG, aH, C, b4, ah, p, ai int32
	var b5, b6, aI, aJ, b7, b8, b9, ca, cb, cc, aj, aK, cd, g, ce, aL int32
	var aM, ak, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, al, cp, cq, a0, am int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, an, cE, a7, cF, a8, ao, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, ap, N, bj, cT, O, bk, bl int32
	var cU, bm, aq, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var ar, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, as, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, at, dz, dA, V, au, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(az) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + az*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	V = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	an = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if cE != 0 {
		goto b
	}
	a7 = an - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = L + 16
	if ap == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&3 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8576576
	*(*int32)(unsafe.Add(a, uint32(c))) = 8577243
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	at = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aB = c + 60
	aC = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bU {
		goto ad
	}
	aD = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 536870912 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 25 <= uint64(w) {
		goto ag
	}
ah:
	aK = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		G = 9
		goto s
	}
	aL = 1
	aM = af << 2
	if uint32(aM) <= uint32(aL) {
		goto ai
	}
	ak = aM
aj:
	aN = (0-ak)&7 + ak
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6086(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	al = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = al
aq:
	at = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 33, aB)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<2, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	goto ah
au:
	aF = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aJ)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aI
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	al = 0
	goto t
ai:
	ak = aL
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25493912, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 4)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 33, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6061(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	aq = 1
x:
	m.G0 = O + 16
	if aq != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	av = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aa = av
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		ap = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	ap = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6179(m, l0, d, i, ax, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		aq = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	aq = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ar == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6277(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6279(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6178(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	aw = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aT
	}
	if aw&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6278(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	if as == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if as != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6277(m, l0, d, i, ax, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6279(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6178(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	ay = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aV
	}
	if ay&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6278(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dD))
	goto L
}
func Fn6163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, av, y, Z, bE, aa, i, ab, z, ac, bF int64
	var aw, ax, ay int64
	var bG, c, n, bH, bI, bJ, az, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aA, bS, bT, ad, ae, B, aB, aC, bU, bV, bW, bX, bY, aD, af int32
	var ag, aE, bZ, b0, b1, aF, b2, k, b3, aG, aH, C, b4, ah, p, ai int32
	var b5, b6, aI, aJ, b7, b8, b9, ca, cb, cc, aj, aK, cd, g, ce, aL int32
	var aM, ak, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, al, cp, cq, a0, am int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, an, cE, a7, cF, a8, ao, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, ap, N, bj, cT, O, bk, bl int32
	var cU, bm, aq, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var ar, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, as, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, at, dz, dA, V, au, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(az) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + az*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	V = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	an = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if cE != 0 {
		goto b
	}
	a7 = an - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = L + 16
	if ap == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&3 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8576576
	*(*int32)(unsafe.Add(a, uint32(c))) = 8577728
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	at = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aB = c + 60
	aC = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bU {
		goto ad
	}
	aD = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 536870912 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 25 <= uint64(w) {
		goto ag
	}
ah:
	aK = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		G = 9
		goto s
	}
	aL = 1
	aM = af << 2
	if uint32(aM) <= uint32(aL) {
		goto ai
	}
	ak = aM
aj:
	aN = (0-ak)&7 + ak
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6085(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	al = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = al
aq:
	at = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 32, aB)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<2, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	goto ah
au:
	aF = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aJ)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aI
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	al = 0
	goto t
ai:
	ak = aL
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25493888, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 4)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 32, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6060(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	aq = 1
x:
	m.G0 = O + 16
	if aq != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	av = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aa = av
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		ap = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	ap = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6177(m, l0, d, i, ax, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		aq = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	aq = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ar == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6274(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6276(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6176(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	aw = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aT
	}
	if aw&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6275(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	if as == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if as != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6274(m, l0, d, i, ax, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6276(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6176(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	ay = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aV
	}
	if ay&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6275(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dD))
	goto L
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, aw, y, Z, bE, aa, i, ab, z, ac, bF int64
	var ax, ay, az int64
	var bG, c, n, bH, bI, bJ, aA, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aB, bS, bT, ad, ae, B, aC, aD, bU, bV, bW, bX, bY, aE, af int32
	var ag, aF, bZ, b0, b1, aG, b2, k, b3, aH, aI, C, b4, ah, p, ai int32
	var b5, b6, aJ, aK, b7, b8, b9, ca, cb, cc, aj, aL, cd, g, ce, ak int32
	var aM, al, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, am, cp, cq, a0, an int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, ao, cE, a7, cF, a8, ap, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, aq, N, bj, cT, O, bk, bl int32
	var cU, bm, ar, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var as, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, at, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, au, dz, dA, V, av, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aB&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aB) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if av != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(aA) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + aA*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if au == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(au) | -498216206336
	V = 1
	goto g
F:
	an = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	ao = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cE != 0 {
		goto b
	}
	a7 = ao - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	aq = 1
r:
	m.G0 = L + 16
	if aq == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&1 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8578224
	*(*int32)(unsafe.Add(a, uint32(c))) = 8574681
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	au = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aC = c + 60
	aD = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD != bU {
		goto ad
	}
	aE = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 1073741824 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 49 <= uint64(w) {
		goto ag
	}
ah:
	aL = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce != 0 {
		G = 9
		goto s
	}
	ak = 1
	aM = af << (uint(ak) % 32)
	if uint32(aM) <= uint32(ak) {
		goto ai
	}
	al = aM
aj:
	aN = (0-al)&7 + al
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6084(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	am = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = am
aq:
	au = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 31, aC)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	am = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<1, 8637760)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aF == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	goto ah
au:
	aG = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aH = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+248))
	*(*int32)(unsafe.Add(a, uint32(aH)+248)) = aG
	if aI == aG {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aJ)
	aK = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aK
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aK)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aJ
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	am = 0
	goto t
ai:
	al = ak
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25493864, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 2)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 31, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6059(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	ar = 1
x:
	m.G0 = O + 16
	if ar != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	aw = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aw
	aa = aw
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		aq = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	aq = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6175(m, l0, d, i, ay, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		ar = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	ar = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c3)))
	if as == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if as != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6271(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6273(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6174(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	ax = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(ax&16 == 0) == 0 {
		goto aT
	}
	if ax&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6272(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	at = *(*int32)(unsafe.Add(a, uint32(dk)))
	if at == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if at != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6271(m, l0, d, i, ay, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6273(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6174(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	az = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(az&16 == 0) == 0 {
		goto aV
	}
	if az&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6272(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(av)+8)), uint32(dD))
	goto L
}
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bD, j, X, w, Y, aw, y, Z, bE, aa, i, ab, z, ac, bF int64
	var ax, ay, az int64
	var bG, c, n, bH, bI, bJ, aA, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var F, aB, bS, bT, ad, ae, B, aC, aD, bU, bV, bW, bX, bY, aE, af int32
	var ag, aF, bZ, b0, b1, aG, b2, k, b3, aH, aI, C, b4, ah, p, ai int32
	var b5, b6, aJ, aK, b7, b8, b9, ca, cb, cc, aj, aL, cd, g, ce, ak int32
	var aM, al, aN, cf, G, aO, aP, cg, aQ, aR, aS, aT, aU, ch, ci, cj int32
	var aV, aW, aX, ck, H, cl, cm, aY, aZ, cn, co, am, cp, cq, a0, an int32
	var a1, cr, a2, a3, a4, cs, l, ct, cu, cv, cw, I, d, a5, cx, x int32
	var a6, cy, cz, cA, cB, cC, cD, h, ao, cE, a7, cF, a8, ap, cG, cH int32
	var a9, ba, cI, cJ, bb, cK, bc, bd, cL, cM, be, cN, J, cO, cP, D int32
	var cQ, K, bf, cR, L, bg, bh, cS, bi, aq, N, bj, cT, O, bk, bl int32
	var cU, bm, ar, cV, cW, cX, E, bn, cY, e, cZ, c0, bo, c1, c2, c3 int32
	var as, bp, bq, P, c4, br, c5, c6, Q, bs, c7, c8, c9, da, db, dc int32
	var dd, R, bt, de, df, f, dg, dh, bu, di, dj, dk, at, bv, bw, S int32
	var dl, bx, dm, dn, T, by, do, dp, dq, dr, ds, dt, du, U, bz, dv int32
	var dw, o, dx, dy, au, dz, dA, V, av, dB, dC, dD int32
	var dE, q, bA, r, dF, s, bB, t, dG, u, bC, v float64
	_, _, _ = bL, bO, dB
	W = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n != 0 {
		goto C
	}
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != -506806140923 {
		goto E
	}
	F = l2 + 16
	if l1 == 0 {
		w = W
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(F)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	X = j & -4294967296
	if X == -523986010112 {
		w = W
		goto c
	}
	if X == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if X != -489626271744 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aB&2048 == 0 {
		goto n
	}
	r = base.F64_convert_i32_u(int32(uint32(aB) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	V = 0
g:
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if av != 0 {
		goto K
	}
L:
	m.G0 = c + 80
	m.StepsLeft = b
	return V
C:
	bH = 8539366
	bI = 8453647
	bJ = c + 28
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bK) <= uint32(aA) {
		goto M
	}
N:
	bL = 4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	A = bM + aA*40
	bN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+4)), uint32(bI))
	bO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(bJ))
	bP = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+32)), uint32(bP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+24)), uint32(bN))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bR = bQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bR))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto g
o:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if au == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(au) | -498216206336
	V = 1
	goto g
F:
	an = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	a1 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a1
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr
	a2 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 52
	l = c + 48
	if a4 != cs {
		goto P
	}
	I = a1
Q:
	d = c + 60
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if cx&48 != 0 {
		J = I
		goto h
	}
	x = I
	a6 = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		J = x
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		J = x
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if h == 0 {
		goto b
	}
	ao = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cE != 0 {
		goto b
	}
	a7 = ao - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(h)>>6)&16380-256)))))
	a8 = int32(uint32(h) >> 3)
	if int32(uint32(cF)>>(uint(a8)%32))&1 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if cG != 0 {
		goto S
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cK == 1 {
		goto b
	}
	bc = 1
	bd = a8&131071 + bc
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(bd)%32))&bc == cL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
b:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if cN&48 == 0 {
		x = h
		a6 = be
		goto R
	}
	J = h
h:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(D == 25454080)|base.B2i32(D == 25454032)|(base.B2i32(D == 25454056)|base.B2i32(D == 25489032))|base.B2i32(D == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l1 == 1 {
		goto U
	}
	K = l2 + 24
V:
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	if Y&-4294967296 == -523986010112 {
		i = W
		goto p
	}
	if Y&-2147483648 == -541165879296 {
		goto W
	}
	bf = c - -64
	cR = m.G0
	L = cR - 16
	m.G0 = L
	y = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = y & -4294967296
	if Z == -523986010112 {
		goto X
	}
	if Z == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bg&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bg) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_trunc_sat_f64_u(t)
aa:
	aq = 1
r:
	m.G0 = L + 16
	if aq == 0 {
		goto ab
	}
	bE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = bE
ac:
	if aa&1 == 0 {
		i = aa
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8578224
	*(*int32)(unsafe.Add(a, uint32(c))) = 8574734
	m.StepsLeft = b - 1
	Fn11038(m, l0, 606, c, 1)
	a = m.M
	b = m.StepsLeft
	o = 0
a:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	au = o
	goto o
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = c + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bT
	aC = c + 60
	aD = *(*int32)(unsafe.Add(a, uint32(F+l1<<3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD != bU {
		goto ad
	}
	aE = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = c - -64
	if 1073741824 <= uint64(w) {
		goto af
	}
	af = base.I32_wrap_i64(w)
	if 49 <= uint64(w) {
		goto ag
	}
ah:
	aL = c + 72
	cd = m.G0
	g = cd - 16
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce != 0 {
		G = 9
		goto s
	}
	ak = 1
	aM = af << (uint(ak) % 32)
	if uint32(aM) <= uint32(ak) {
		goto ai
	}
	al = aM
aj:
	aN = (0-al)&7 + al
	if 103 < uint32(aN) {
		G = 25
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>3))+uint32(_consts[47]))))
	G = cf
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aO != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	ck = Fn6083(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	H = ck
al:
	if H != 0 {
		goto am
	}
	aZ = 0
an:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+796))
	if co != 0 {
		goto ao
	}
ap:
	m.G0 = g + 16
	am = aZ
t:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	a0 = am
aq:
	au = a0
	goto o
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ar:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto as
	}
	bA = float64(0)
at:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bA
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
n:
	m.StepsLeft = b - 1
	bS = Fn1672(m, l0, F, c - -64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto J
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+64))
	q = dE
	goto ar
as:
	bA = q
	goto at
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ad
	m.StepsLeft = b - 1
	bV = Fn6852(m, l0, c+72, 30, aC)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV == 0 {
		a0 = ae
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = bY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	am = ae
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	ag = c + 32
	m.StepsLeft = b - 1
	Fn5282(m, c+40, l0, af<<1, 8637760)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto au
	}
av:
	if aF == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	goto ah
au:
	aG = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aH = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+248))
	*(*int32)(unsafe.Add(a, uint32(aH)+248)) = aG
	if aI == aG {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < b4 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ah + 1
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+84))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b5 != 0 {
		aj = ah
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if b6 == 4 {
		aj = ah
		goto v
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aJ)
	aK = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aK
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b8, p, k+aK)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(C)+160))
	aj = cc - aJ
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = aj
u:
	m.G0 = k + 16
	goto av
aw:
	am = 0
	goto t
ai:
	al = ak
	goto aj
ak:
	aP = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = 4
	m.StepsLeft = b - 1
	aR = Fn5881(m, l0, 25493840, cg, aO, aQ, aP)
	a = m.M
	b = m.StepsLeft
	aS = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	if aR != 0 {
		goto ax
	}
	aV = aP
	aW = aT
	aX = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	H = aV
	goto al
ax:
	aU = 0
	m.StepsLeft = b - 1
	ch = Fn1633(m, l0, (G+2)&255, aU, g+12, aU)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = ch
	aW = cj
	aX = ci
	goto ay
am:
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	cm = Fn5318(m, H, l0, cl, 0, af, 2)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto az
	}
	aY = 0
aA:
	aZ = aY
	goto an
az:
	aY = H
	goto aA
ao:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ap
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	m.StepsLeft = b - 1
	ct = Fn6852(m, l0, c+72, 30, l)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if ct == 0 {
		o = a3
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = cw
	goto Q
S:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a9 = 7
	ba = h & a9
	if ba == a9 {
		goto aB
	}
	bb = ba
aC:
	m.StepsLeft = b - 1
	Fn3508(m, cH, h&-8, bb)
	a = m.M
	b = m.StepsLeft
	goto b
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[0])))
	bb = cJ
	goto aC
T:
	m.StepsLeft = b - 1
	cQ = Fn6058(m, l0, d, l)
	a = m.M
	b = m.StepsLeft
	o = cQ
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -1
	if uint32(l1) <= 2 {
		goto aD
	}
	N = l2 + 32
aE:
	ab = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab&-4294967296 == -523986010112 {
		goto i
	}
	if ab&-2147483648 == -541165879296 {
		goto aF
	}
	bj = c + 32
	cT = m.G0
	O = cT - 16
	m.G0 = O
	z = *(*int64)(unsafe.Add(a, uint32(N)))
	ac = z & -4294967296
	if ac == -523986010112 {
		goto aG
	}
	if ac == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aH
	}
	if ac != -489626271744 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bk&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bk) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_trunc_sat_f64_u(v)
aJ:
	ar = 1
x:
	m.G0 = O + 16
	if ar != 0 {
		goto i
	}
	o = 0
	goto a
U:
	K = 8637704
	goto V
W:
	aw = Y & 2147483647
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aw
	aa = aw
	goto ac
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aK:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aL
	}
	bB = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bB
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bh = 0
	m.StepsLeft = b - 1
	cS = Fn1672(m, l0, K, L+8)
	a = m.M
	b = m.StepsLeft
	if cS == bh {
		aq = bh
		goto r
	}
	dF = *(*float64)(unsafe.Add(a, uint32(L)+8))
	s = dF
	goto aK
aL:
	bB = s
	goto aM
Z:
	bi = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bi)
	a = m.M
	b = m.StepsLeft
	aq = bi
	goto r
ab:
	o = 0
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	bn = 0
	if base.B2i32(base.B2i32(E == 25454080)|base.B2i32(E == 25454032) == bn)&base.B2i32(E != 25454056) == bn {
		goto aN
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(E != 25489032)&base.B2i32(E != 25489056) == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dw = Fn6173(m, l0, d, i, ay, l)
	a = m.M
	b = m.StepsLeft
	o = dw
	goto a
aD:
	N = 8637704
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab & 2147483647
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	goto aJ
aH:
	u = base.F64_reinterpret_i64(z)
aP:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aQ
	}
	bC = float64(0)
aR:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bC
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bl = 0
	m.StepsLeft = b - 1
	cU = Fn1672(m, l0, N, O+8)
	a = m.M
	b = m.StepsLeft
	if cU == bl {
		ar = bl
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(O)+8))
	u = dG
	goto aP
aQ:
	bC = u
	goto aR
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bm)
	a = m.M
	b = m.StepsLeft
	ar = bm
	goto x
aN:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cY = m.G0
	e = cY - 32
	m.G0 = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0&-2 == 2 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c3)))
	if as == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bp == 0 {
		bt = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if as != bq {
		bt = bq
		goto y
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	m.StepsLeft = b - 1
	c4 = Fn6268(m, l0, d, i, bF, e+28, e+27)
	a = m.M
	b = m.StepsLeft
	if c4 == P {
		R = P
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Q = *(*int32)(unsafe.Add(a, uint32(c6)))
	bs = 0
	if base.B2i32(base.B2i32(Q == 25454080)|base.B2i32(Q == 25454032) == bs)&base.B2i32(Q != 25454056) == bs {
		goto aS
	}
	if Q != 25489056 {
		goto z
	}
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	m.StepsLeft = b - 1
	db = Fn6270(m, l0, d, base.I32_wrap_i64(i), c9, da, l)
	a = m.M
	b = m.StepsLeft
	R = db
k:
	m.G0 = e + 32
	o = R
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	de = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = de
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	dd = Fn6172(m, l0, d, base.I32_wrap_i64(i), dc, l)
	a = m.M
	b = m.StepsLeft
	R = dd
	goto k
aS:
	ax = *(*int64)(unsafe.Add(a, uint32(br+40)))
	if base.B2i32(ax&16 == 0) == 0 {
		goto aT
	}
	if ax&128 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	c8 = Fn6269(m, l0, d, base.I32_wrap_i64(i), c7, l)
	a = m.M
	b = m.StepsLeft
	R = c8
	goto k
aO:
	df = m.G0
	f = df - 32
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if dh&-2 == 2 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	at = *(*int32)(unsafe.Add(a, uint32(dk)))
	if at == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv == 0 {
		bz = 0
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if at != bw {
		bz = bw
		goto A
	}
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	dl = Fn6268(m, l0, d, i, ay, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dl == S {
		U = S
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	by = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == by)&base.B2i32(T != 25454056) == by {
		goto aU
	}
	if T != 25489056 {
		goto B
	}
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	ds = Fn6270(m, l0, d, base.I32_wrap_i64(i), dq, dr, l)
	a = m.M
	b = m.StepsLeft
	U = ds
m:
	m.G0 = f + 32
	o = U
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	du = Fn6172(m, l0, d, base.I32_wrap_i64(i), dt, l)
	a = m.M
	b = m.StepsLeft
	U = du
	goto m
aU:
	az = *(*int64)(unsafe.Add(a, uint32(bx+40)))
	if base.B2i32(az&16 == 0) == 0 {
		goto aV
	}
	if az&128 == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6269(m, l0, d, base.I32_wrap_i64(i), do, l)
	a = m.M
	b = m.StepsLeft
	U = dp
	goto m
O:
	V = 0
	goto g
K:
	dB = 8
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	dD = dC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(av)+8)), uint32(dD))
	goto L
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b2, b, f, b3, b4, b5, b6, b7, ao, h, b8, b9, ap, ca, cb, cc int32
	var cd, l, aq, ce, cf, ar, cg, ch, ci, cj, ck, cl, cm, cn, co, s int32
	var as, at, au, K, cp, av, cq, o, cr, aw, L, N, cs, ct, O, P int32
	var Q, ax, t, R, ay, az, aA, aB, S, aC, q, aD, B, aE, cu, cv int32
	var aF, cw, C, D, E, aG, T, aH, aI, aJ, e, U, V, cx, cy, c int32
	var cz, cA, aK, W, cB, cC, cD, aL, cE, cF, X, cG, aM, aN, aO, aP int32
	var cH, cI, Y, cJ, aQ, aR, aS, aT, cK, cL, Z, cM, aU, aV, aW, aa int32
	var cN, aX, aY, aZ, a0, cO, cP, F, cQ, a1, a2, a3, cR, a4, a5, a6 int32
	var a7, cS, cT, ab, cU, a8, a9, ba, G, cV, bb, bc, bd, cW, be, bf int32
	var bg, bh, cX, cY, u, cZ, bi, bj, bk, c0, bl, bm, bn, c1, bo, bp int32
	var bq, br, c2, c3, i, bs, c4, c5, c6, c7, bt, bu, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, ac, bv, v, ad, bw, bx, by, bz, ae, bA int32
	var af, bB, ag, di, H, w, dj, ah, bC, bD, dk, x, ai, bE, bF, bG int32
	var bH, aj, bI, bJ, p, g, bK, r, dl, dm, bL, dn, do, dp, dq, n int32
	var bM, dr, ds, bN, dt, du, dv, dw, dx, dy, dz, dA, dB, y, bO, bP int32
	var bQ, ak, dC, bR, dD, bS, dE, dF, bT, bU, dG, dH, dI, dJ, al, z int32
	var dK, dL, am int32
	var bV, bW, k, I, bX, dM, j, A, bY, J, bZ, b0, b1 int64
	var dN, dO, an, dP float64
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3-16))))
	if b4&8 != 0 {
		goto o
	}
	m.StepsLeft = d - 1
	cv = Fn6207(m, l0, l1, l2, l3, l4)
	a = m.M
	d = m.StepsLeft
	am = cv
k:
	m.G0 = b + 80
	m.StepsLeft = d
	return am
e:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	am = z
	goto k
l:
	aG = 2
	T = l0 + 48
	aH = 1
	aI = b + 52
	aJ = b + 32
	e = C
	U = C<<(uint(aH)%32) | aH
	V = C<<(uint(aG)%32) + l4<<(uint(aG)%32)
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	if 0 <= e {
		goto q
	}
	c = b + 70
	if uint32(e) <= 999999 {
		goto r
	}
	if uint32(e) <= 99999999 {
		goto s
	}
	ab = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto t
	}
	u = 1
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(u)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cZ)
	bi = e - ab*100000000
	bj = 1000000
	bk = base.I32_div_u_s(bi, bj)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(u)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(c0)
	bl = bi - bk*bj
	bm = 10000
	bn = base.I32_div_u_s(bl, bm)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<(uint(u)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c1)
	bo = bl - bn*bm
	bp = 65535
	bq = 100
	br = base.I32_div_u_s(bo&bp, bq)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(br<<(uint(u)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(c2)
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32((bo-br*bq)&bp<<(uint(u)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(c3)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = d - 1
	bs = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	d = m.StepsLeft
	if bs == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
v:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bt = *(*int32)(unsafe.Add(a, uint32(c7)+20))
	if bt != 0 {
		goto w
	}
x:
	m.StepsLeft = d - 1
	c8 = Fn6978(m, l0, l2, aJ, aI, E)
	a = m.M
	d = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	da = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if c8 != 0 {
		goto m
	}
	z = 0
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	aF = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw
	C = 0
	D = aF
	E = b + 16
	goto l
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	if b7&16 == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ao != 0 {
		o = ao
		goto f
	}
	h = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8-16))))
	if b9&8 != 0 {
		l = h
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bV&-4294967296 == -515396075520 {
		l = h
		goto b
	}
	ap = base.I32_wrap_i64(bV)
	if ap == 0 {
		l = h
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(ap+40)))
	if base.B2i32(bW&8 == 0) == 0 {
		goto y
	}
	if bW&16 == 0 {
		l = h
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ca != 0 {
		l = h
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if cb != 0 {
		l = h
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if cc != 0 {
		l = 1
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = base.B2i32(cd != 0)
b:
	aq = l
z:
	if aq != 0 {
		o = h
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce-16))))
	if cf&8 == 0 {
		o = h
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cg = *(*int32)(unsafe.Add(a, uint32(ar)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci != 25489056 {
		o = h
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cj == 0 {
		o = h
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck)+8))))
	cm = *(*int32)(unsafe.Add(a, uint32(f+32)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	s = *(*int32)(unsafe.Add(a, uint32(co)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto A
	}
	as = 25494368
	if uint32(s) < uint32(as) {
		goto B
	}
	at = as
C:
	if uint32(s) < 25494080 {
		goto D
	}
	au = at
E:
	K = base.I32_div_s(s-au, int32(24))
	if base.B2i32(14 < uint32(K))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(K)%32))&1 == 0) != 0 {
		goto F
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[49])))
	av = cp
G:
	cq = base.I32_div_u_s(cl-cm, av)
	o = cq
f:
	if base.B2i32(uint32(o-l4) < uint32(l3))|base.B2i32(uint32(o) < uint32(l4)) != 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aw-12)))
	if L == 0 {
		goto i
	}
	if uint32(l3) < uint32(L) {
		goto H
	}
	N = L
I:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+40)))
	O = 0
	P = aw
	Q = ct + l4<<2
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	k = *(*int64)(unsafe.Add(a, uint32(P)))
	I = k & -4294967296
	if 18446743536838639616 <= uint64(k) {
		goto K
	}
	if I == -541165879296 {
		goto L
	}
	ax = 0
	if 18446743528248705023 < uint64(k) {
		q = ax
		goto g
	}
	t = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(t) < 1023)|base.B2i32(1106 < uint32(t)) != 0 {
		q = ax
		goto g
	}
	R = (t - 1023) & 65535
	ay = 52
	if 1076 <= uint32(t) {
		goto M
	}
	bX = int64(uint64(k) >> (uint(base.I64_extend_i32_u(ay-R)) % 64))
N:
	az = base.I32_wrap_i64(bX)
	aA = 1
	aB = aA << (uint(R) % 32)
	if uint32(t) < 1055 {
		goto O
	}
	S = az
P:
	if k < 0 {
		goto Q
	}
	aC = S
R:
	q = aC
g:
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	aD = O + 1
	if N != aD {
		O = aD
		P = P + 8
		Q = Q + 4
		goto J
	}
	B = N
S:
	if l3 == B {
		am = 1
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	aE = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	if uint32(l3) <= uint32(B) {
		goto T
	}
	C = B
	D = aE
	E = b + 16
	goto l
y:
	aq = 1
	goto z
F:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
A:
	av = 1
	goto G
B:
	at = 25494080
	goto C
D:
	au = 25493792
	goto E
H:
	N = l3
	goto I
K:
	if base.B2i32(I == -532575944704)|base.B2i32(I == -523986010112) != 0 {
		q = 0
		goto g
	}
	if I != -515396075520 {
		B = O
		goto S
	}
	q = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto g
L:
	q = base.I32_wrap_i64(k)
	goto g
M:
	bX = k << (uint(base.I64_extend_i32_u(R-ay)) % 64)
	goto N
O:
	S = int32(int64(az&(aB-aA)) + int64(aB))
	goto P
Q:
	aC = 0 - S
	goto R
T:
	z = 1
	goto e
j:
	z = al
	goto e
u:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	al = 0
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto v
r:
	if uint32(e) <= 9999 {
		goto U
	}
	X = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto V
	}
	Y = 1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(Y)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cJ)
	aQ = e - X*10000
	aR = 65535
	aS = 100
	aT = base.I32_div_u_s(aQ&aR, aS)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(Y)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cK)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32((aQ-aT*aS)&aR<<(uint(Y)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cL)
	i = b + 76
	goto a
U:
	if uint32(e) <= 99 {
		goto W
	}
	aK = e & 65535
	W = base.I32_div_u_s(aK, int32(100))
	if uint32(e) <= 999 {
		goto X
	}
	aL = 1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(aL)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cE)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32((e-W*100)&65535<<(uint(aL)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cF)
	i = b + 74
	goto a
W:
	if !(uint32(e) <= 9) {
		cA = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[48]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cA)
		i = b + 72
		goto a
	}
	cz = e | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cz)
	i = b + 71
	goto a
X:
	cB = W | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cB)
	cC = base.I32_rem_u_s(aK, int32(100))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cD)
	i = b + 73
	goto a
V:
	cG = X | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cG)
	aM = base.I32_rem_u_s(e, int32(10000))
	aN = 100
	aO = base.I32_div_u_s(aM, aN)
	aP = 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(aP)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cH)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32((aM-aO*aN)&65535<<(uint(aP)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cI)
	i = b + 75
	goto a
s:
	Z = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		F = 1
		cQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(F)%32))+uint32(_consts[48]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cQ)
		a1 = e - Z*1000000
		a2 = 10000
		a3 = base.I32_div_u_s(a1, a2)
		cR = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(F)%32))+uint32(_consts[48]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cR)
		a4 = a1 - a3*a2
		a5 = 65535
		a6 = 100
		a7 = base.I32_div_u_s(a4&a5, a6)
		cS = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(F)%32))+uint32(_consts[48]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cS)
		cT = int32(*(*uint16)(unsafe.Add(a, uint32((a4-a7*a6)&a5<<(uint(F)%32))+uint32(_consts[48]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cT)
		i = b + 78
		goto a
	}
	cM = Z + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cM)
	aU = base.I32_rem_u_s(e, int32(1000000))
	aV = 10000
	aW = base.I32_div_u_s(aU, aV)
	aa = 1
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(aa)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cN)
	aX = aU - aW*aV
	aY = 65535
	aZ = 100
	a0 = base.I32_div_u_s(aX&aY, aZ)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(aa)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cO)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32((aX-a0*aZ)&aY<<(uint(aa)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cP)
	i = b + 77
	goto a
t:
	cU = ab | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cU)
	a8 = base.I32_rem_u_s(e, int32(100000000))
	a9 = 1000000
	ba = base.I32_div_u_s(a8, a9)
	G = 1
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(G)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cV)
	bb = a8 - ba*a9
	bc = 10000
	bd = base.I32_div_u_s(bb, bc)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<(uint(G)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cW)
	be = bb - bd*bc
	bf = 65535
	bg = 100
	bh = base.I32_div_u_s(be&bf, bg)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(G)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cX)
	cY = int32(*(*uint16)(unsafe.Add(a, uint32((be-bh*bg)&bf<<(uint(G)%32))+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cY)
	i = b + 79
	goto a
m:
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	A = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto Y
	}
	if A == -541165879296 {
		goto Z
	}
	bv = 0
	if 18446743528248705023 < uint64(j) {
		p = bv
		goto d
	}
	v = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(v) < 1023)|base.B2i32(1106 < uint32(v)) != 0 {
		p = bv
		goto d
	}
	ad = (v - 1023) & 65535
	bw = 52
	if 1076 <= uint32(v) {
		goto aa
	}
	bY = int64(uint64(j) >> (uint(base.I64_extend_i32_u(bw-ad)) % 64))
ab:
	bx = base.I32_wrap_i64(bY)
	by = 1
	bz = by << (uint(ad) % 32)
	if uint32(v) < 1055 {
		goto ac
	}
	ae = bx
ad:
	if j < 0 {
		goto ae
	}
	bA = ae
af:
	p = bA
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bK != 0 {
		goto ag
	}
	r = 0
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl-16))))
	if dm&8 != 0 {
		n = r
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if b0&-4294967296 == -515396075520 {
		n = r
		goto c
	}
	bL = base.I32_wrap_i64(b0)
	if bL == 0 {
		n = r
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(bL+40)))
	if base.B2i32(b1&8 == 0) == 0 {
		goto ah
	}
	if b1&16 == 0 {
		n = r
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if dn != 0 {
		n = r
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if do != 0 {
		n = r
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if dp != 0 {
		n = 1
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	n = base.B2i32(dq != 0)
c:
	bM = n
ai:
	if bM != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr-16))))
	if ds&8 == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dt = *(*int32)(unsafe.Add(a, uint32(bN)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv != 25489056 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if dw == 0 {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bN+16)))
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dx)+8))))
	dz = *(*int32)(unsafe.Add(a, uint32(g+32)))
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	y = *(*int32)(unsafe.Add(a, uint32(dB)))
	if base.B2i32(uint32(y) < 25493792)|base.B2i32(25494656 <= uint32(y)) != 0 {
		goto aj
	}
	bO = 25494368
	if uint32(y) < uint32(bO) {
		goto ak
	}
	bP = bO
al:
	if uint32(y) < 25494080 {
		goto am
	}
	bQ = bP
an:
	ak = base.I32_div_s(y-bQ, int32(24))
	if base.B2i32(14 < uint32(ak))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ak)%32))&1 == 0) != 0 {
		goto ao
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[49])))
	bR = dC
ap:
	dD = base.I32_div_u_s(dy-dz, bR)
	bS = dD
aq:
	if uint32(bS) <= uint32(l4+e) {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+40)))
	*(*int32)(unsafe.Add(a, uint32(dF+V))) = p
h:
	bT = 1
	bU = e + bT
	if l3 != bU {
		e = bU
		U = U + 2
		V = V + 4
		goto p
	}
	z = bT
	goto e
ar:
	m.StepsLeft = d - 1
	dd = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aJ, aI, E)
	a = m.M
	d = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(b)+44))
	df = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if dd != 0 {
		goto m
	}
	z = 0
	goto e
w:
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu != 0 {
		goto ar
	}
	goto x
as:
	if A == -489626271744 {
		goto at
	}
	m.StepsLeft = d - 1
	dk = Fn1672(m, l0, E, b+24)
	a = m.M
	d = m.StepsLeft
	if dk == 0 {
		al = ac
		goto j
	}
au:
	dP = *(*float64)(unsafe.Add(a, uint32(b)+24))
	J = base.I64_reinterpret_f64(dP)
	x = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if base.B2i32(uint32(x) < 1023)|base.B2i32(1106 < uint32(x)) != 0 {
		goto av
	}
	ai = (x - 1023) & 65535
	bE = 52
	if 1076 <= uint32(x) {
		goto aw
	}
	bZ = int64(uint64(J) >> (uint(base.I64_extend_i32_u(bE-ai)) % 64))
ax:
	bF = base.I32_wrap_i64(bZ)
	bG = 1
	bH = bG << (uint(ai) % 32)
	if uint32(x) < 1055 {
		goto ay
	}
	aj = bF
az:
	if J < 0 {
		goto aA
	}
	bI = aj
aB:
	bJ = bI
aC:
	p = bJ
	goto d
Y:
	ac = 0
	if base.B2i32(A == -532575944704)|base.B2i32(A == -523986010112) != 0 {
		p = ac
		goto d
	}
	if A != -515396075520 {
		goto as
	}
	p = base.B2i32(base.I32_wrap_i64(j) != 0)
	goto d
Z:
	p = base.I32_wrap_i64(j)
	goto d
aa:
	bY = j << (uint(base.I64_extend_i32_u(ad-bw)) % 64)
	goto ab
ac:
	ae = int32(int64(bx&(bz-by)) + int64(bz))
	goto ad
ae:
	bA = 0 - ae
	goto af
at:
	af = base.I32_wrap_i64(j)
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if bB&16 == 0 {
		goto aD
	}
	H = af
	w = bB
aE:
	if w&2048 != 0 {
		an = base.F64_convert_i32_u(int32(uint32(w) >> 16))
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if w&64 != 0 {
		goto aF
	}
	ah = dj
aG:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if w&1024 != 0 {
		goto aH
	}
	m.StepsLeft = d - 1
	dO = Fn1803(m, ah, bC)
	a = m.M
	d = m.StepsLeft
	an = dO
n:
	*(*float64)(unsafe.Add(a, uint32(b+24))) = an
	bD = 1
aI:
	if bD != 0 {
		goto au
	}
	al = ac
	goto j
aD:
	m.StepsLeft = d - 1
	ag = Fn5955(m, af, l0)
	a = m.M
	d = m.StepsLeft
	if ag != 0 {
		di = *(*int32)(unsafe.Add(a, uint32(ag)))
		H = ag
		w = di
		goto aE
	}
	bD = 0
	goto aI
aF:
	ah = H + 8
	goto aG
aH:
	m.StepsLeft = d - 1
	dN = Fn1801(m, ah, bC)
	a = m.M
	d = m.StepsLeft
	an = dN
	goto n
av:
	bJ = 0
	goto aC
aw:
	bZ = J << (uint(base.I64_extend_i32_u(ai-bE)) % 64)
	goto ax
ay:
	aj = int32(int64(bF&(bH-bG)) + int64(bH))
	goto az
aA:
	bI = 0 - aj
	goto aB
ag:
	bS = bK
	goto aq
ah:
	bM = 1
	goto ai
ao:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bR = 1
	goto ap
ak:
	bP = 25494080
	goto al
am:
	bQ = 25493792
	goto an
}
func Fn6363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bM, c, au, L, N, O, P, bN, av, bO, aw, bP, ax, ay, az, aA int32
	var bQ, bR, bS, bT, bU, bV, aB, bW, r, aC, Q, n, R, bX, aD, bY int32
	var bZ, b0, b1, b2, b3, b4, z, A, b5, S, s, b6, aE, aF, b7, T int32
	var i, aG, b8, b9, aH, aI, B, ca, o, cb, aJ, U, cc, cd, aK, V int32
	var ce, aL, W, cf, cg, aM, X, d, Y, aN, ch, Z, aO, aa, aP, aQ int32
	var ci, cj, ck, cl, cm, cn, co, cp, C, ab, aR, aS, aT, aU, aV, cq int32
	var ac, aW, cr, cs, ct, aX, cu, h, cv, aY, aZ, t, cw, ad, l, ae int32
	var cx, cy, a0, a1, cz, cA, cB, cC, cD, cE, af, a2, cF, g, cG, a3 int32
	var ag, a4, cH, D, a5, a6, cI, a7, a8, a9, ba, bb, cJ, cK, cL, bc int32
	var bd, be, cM, E, cN, cO, bf, u, cP, cQ, cR, cS, bg, bh, bi, v int32
	var cT, e, ah, F, bj, bk, cU, G, w, j, bl, bm, ai, bn, cV, cW int32
	var cX, bo, cY, bp, cZ, k, c0, c1, c2, c3, bq, br, c4, bs, bt, aj int32
	var c5, c6, c7, bu, bv, ak, c8, c9, H, bw, bx, al, p, am, da, f int32
	var db, dc, by, dd, de, df, an, bz, bA, I, dg, bB, dh, di, J, bC int32
	var dj, dk, dl, dm, dn, do, dp, x, bD, dq, dr, ds, ao, dt, du, q int32
	var dv, ap, aq, bE, ar, as, y, dw, dx, at int32
	var dy, bF, bG, bH, bI, dz, bJ, dA, bK, K, dB, bL int64
	_, _, _ = c0, c1, c2
	bM = m.G0
	c = bM - 224
	m.G0 = c
	au = l2 + 16
	if l1 != 0 {
		goto B
	}
	L = 8637704
C:
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(L)+4)))
	if dy<<32 != -489626271744 {
		goto D
	}
	if l1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 224
	m.StepsLeft = b
	return at
B:
	L = au
	goto C
D:
	N = 0
	m.StepsLeft = b - 1
	O = Fn6416(m, l0, 1, L, 25355324)
	a = m.M
	b = m.StepsLeft
	if O == N {
		at = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, c+32, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	at = N
	goto f
c:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	at = y
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	y = 0
	goto c
q:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bE
	if aq == bE {
		y = ap
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	y = ap
	goto c
b:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ap = q
	aq = dv
	goto q
r:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+200))
	du = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	q = 0
	goto b
F:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
E:
	P = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l0 + 24
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 172
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bN
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = av
	if l1 == 1 {
		r = P
		goto s
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bG = bF & -4294967296
	if bG == -523986010112 {
		r = P
		goto s
	}
	if bG != -498216206336 {
		goto H
	}
	ax = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax
	ay = base.I32_wrap_i64(bF)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = az
	if ay == 0 {
		ar = az
		as = ax
		goto g
	}
	aA = c + 68
	m.StepsLeft = b - 1
	bQ = Fn6364(m, l0, aA, c+168)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6365(m, l0, aA, c+164)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	aB = 0
	if bT == aB {
		y = aB
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+180))
	r = bW
s:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	Q = aC + 3
	if uint32(Q) < uint32(aC) {
		goto G
	}
	n = int32(uint32(Q)>>2) * 3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = n
	if uint32(Q) < 132 {
		S = 0
		s = r
		goto h
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = 0
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+172)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+968))
	if b1 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, bX+832)
	a = m.M
	b = m.StepsLeft
	switch aD {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	m.StepsLeft = b - 1
	bO = Fn6542(m, l0, l2+24, c+184)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8575927
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8440396
	m.StepsLeft = b - 1
	Fn11038(m, l0, 56, c+16, 2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	if aw != 0 {
		goto N
	}
O:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	ar = bP
	as = l0 + 12
	goto g
N:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto O
I:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ar = bS
	as = bR
	goto g
h:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if b6&16 == 0 {
		goto P
	}
	T = S
	i = s
	aG = n
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if T != 0 {
		goto R
	}
	aH = c + 60
S:
	m.StepsLeft = b - 1
	Fn6366(m, c+48, i, b8, b9, aH, aG)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aI != 0 {
		goto T
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if uint32(Y) < 97 {
		goto e
	}
	if uint32(d) <= 96 {
		goto U
	}
	aO = Y - d
	if base.B2i32(uint32(aO) < 80)|base.B2i32(uint32(aO) <= uint32(int32(uint32(Y)>>4))) != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aP
	m.StepsLeft = b - 1
	aQ = Fn1064(m, aa, d)
	a = m.M
	b = m.StepsLeft
	if aQ == aP {
		goto V
	}
	aR = aQ
W:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aR
	if aS == 0 {
		goto e
	}
	aT = aS
X:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if aU == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aU
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bI
	dz = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c))) = dz
	v = 0
	cT = m.G0
	e = cT - 32
	m.G0 = e
	if d < v {
		goto Z
	}
	ah = 8
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch F - 3 {
	case 0:
		G = ah
		w = v
		goto j
	default:
	case 2:
		goto aa
	case 3:
		goto ab
	}
	G = ah
	w = d
j:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	m.StepsLeft = b - 1
	j = Fn5280(m, l0, 8637760, G)
	a = m.M
	b = m.StepsLeft
	bl = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bm
	if j != 0 {
		goto ac
	}
	bu = bm
	bv = bl
	ak = v
ad:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+796))
	if c9 == 0 {
		H = ak
		goto t
	}
	m.StepsLeft = b - 1
	Fn5496(m, e+20)
	a = m.M
	b = m.StepsLeft
	H = ak
t:
	m.G0 = e + 32
	bw = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = H
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 200
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = bx
	if H != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
af:
	q = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = R
	S = R
	s = r
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = A
	if A == 0 {
		y = 0
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	S = A
	s = b5
	goto h
u:
	goto ag
i:
	A = 0
	goto u
k:
	if z != 0 {
		A = z
		goto u
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
K:
	m.StepsLeft = b - 1
	b4 = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	z = b4
	goto k
M:
	m.StepsLeft = b - 1
	b3 = Fn1064(m, aD, n)
	a = m.M
	b = m.StepsLeft
	z = b3
	goto k
L:
	m.StepsLeft = b - 1
	b2 = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	z = b2
	goto k
P:
	m.StepsLeft = b - 1
	aE = Fn5955(m, s, l0)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if aE != 0 {
		b7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
		T = aF
		i = aE
		aG = b7
		goto Q
	}
	ap = 0
	aq = aF
	goto q
R:
	aH = T
	goto S
T:
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ca = m.G0
	o = ca - 32
	m.G0 = o
	switch aI - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590971
	base.Wasm_trap_unreachable()
	for {
	}
am:
	q = 0
	goto b
a:
	m.G0 = o + 32
	goto am
aj:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 616, 0)
	a = m.M
	b = m.StepsLeft
	goto a
al:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 619, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 618, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL&64 != 0 {
		goto an
	}
	W = ce
ao:
	if aL&1024 != 0 {
		goto ap
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(W+B<<1))))
	aM = cg
aq:
	m.StepsLeft = b - 1
	X = Fn6370(m, l0, aM&65535)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	m.StepsLeft = b - 1
	Fn1069(m, l0, 617, o+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ&64 != 0 {
		goto ar
	}
	U = cb
as:
	if aJ&1024 != 0 {
		goto at
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(U+B<<1))))
	aK = cd
au:
	m.StepsLeft = b - 1
	V = Fn6370(m, l0, aK&65535)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	m.StepsLeft = b - 1
	Fn1069(m, l0, 615, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto a
ar:
	U = i + 8
	goto as
at:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(U+B))))
	aK = cc
	goto au
an:
	W = i + 8
	goto ao
ap:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W+B))))
	aM = cf
	goto aq
U:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if d != 0 {
		goto av
	}
	Z = aN
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	if Z != 0 {
		aT = Z
		goto X
	}
	goto e
av:
	if d != 0 {
		goto ax
	}
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Z = ch
	goto aw
ax:
	base.MemoryCopy(m, c+60, aN, d)
	goto ay
V:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj+172)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+968))
	if cm != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3511(m, ci+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if ab == 0 {
		goto F
	}
	aR = ab
	goto W
v:
	goto aC
l:
	ab = 0
	goto v
m:
	if C != 0 {
		ab = C
		goto v
	}
	if l0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto l
az:
	m.StepsLeft = b - 1
	cp = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	C = cp
	goto m
aB:
	m.StepsLeft = b - 1
	co = Fn1064(m, aa, d)
	a = m.M
	b = m.StepsLeft
	C = co
	goto m
aA:
	m.StepsLeft = b - 1
	cn = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	C = cn
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ao) | -498216206336
	q = 1
	goto b
ae:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = al
	p = c + 208
	K = 0
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+160)))
	am = 8637760
	da = m.G0
	f = da - 32
	m.G0 = f
	db = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+968))
	if dc&-2 == 2 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if by == 0 {
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(by)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	an = *(*int32)(unsafe.Add(a, uint32(df)))
	if an == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bz == 0 {
		bD = al
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if an != bA {
		bD = bA
		goto w
	}
o:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(I)
	m.StepsLeft = b - 1
	dg = Fn6300(m, l0, p, K, dB, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if dg == I {
		x = I
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	dh = *(*int32)(unsafe.Add(a, uint32(bB)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	J = *(*int32)(unsafe.Add(a, uint32(di)))
	bC = 0
	if base.B2i32(base.B2i32(J == 25454080)|base.B2i32(J == 25454032) == bC)&base.B2i32(J != 25454056) == bC {
		goto aD
	}
	if J != 25489056 {
		goto x
	}
aE:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	dn = Fn6302(m, l0, p, base.I32_wrap_i64(K), dl, dm, am)
	a = m.M
	b = m.StepsLeft
	x = dn
p:
	m.G0 = f + 32
	dr = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	if x == 0 {
		q = al
		goto b
	}
	ao = x
	goto n
Y:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l0 + 12
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 200
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = cq
	if d < aV {
		goto aF
	}
	if 97 <= uint32(d) {
		goto aG
	}
aH:
	a2 = c + 208
	cF = m.G0
	g = cF - 16
	m.G0 = g
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cG != 0 {
		D = 9
		goto y
	}
	a3 = 1
	if uint32(d) <= uint32(a3) {
		goto aI
	}
	ag = d
aJ:
	a4 = (0-ag)&7 + ag
	if 103 < uint32(a4) {
		D = 25
		goto y
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>3))+uint32(_consts[47]))))
	D = cH
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	a5 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a5 != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	cM = Fn6082(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	E = cM
aL:
	if E != 0 {
		goto aM
	}
	u = 0
aN:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto aO
	}
aP:
	m.G0 = g + 16
	cR = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if u == 0 {
		goto af
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bh = base.B2i32(bg == 0)
	if bh|bh != 0 {
		ao = u
		goto n
	}
	bH = *(*int64)(unsafe.Add(a, uint32(u+40)))
	if bH&-4294967296 != -523986010112 {
		goto aQ
	}
	bi = 0
aR:
	base.MemoryCopy(m, bi, c+60, bg)
	ao = u
	goto n
aF:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto r
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = l0
	ac = c + 220
	m.StepsLeft = b - 1
	Fn5282(m, c+212, l0, d, 8637760)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(c)+212))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+220))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto aS
	}
aT:
	if aW == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aW
	goto aH
aS:
	aX = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+248))
	*(*int32)(unsafe.Add(a, uint32(aY)+248)) = aX
	if aZ == aX {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 1 < cw {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = ad + 1
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1304)))
	if cx != 0 {
		af = ad
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+1100))
	if cy == 4 {
		af = ad
		goto A
	}
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+1304)) = uint8(a0)
	a1 = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l + a1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+88))
	m.StepsLeft = b - 1
	Fn5501(m, cA, l, h+a1)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(t)+160))
	af = cE - a0
A:
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = af
z:
	m.G0 = h + 16
	goto aT
aI:
	ag = a3
	goto aJ
aK:
	a6 = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = 4
	m.StepsLeft = b - 1
	a8 = Fn5881(m, l0, 25493816, cI, a5, a7, a6)
	a = m.M
	b = m.StepsLeft
	a9 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a8
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + a7
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	if a8 != 0 {
		goto aU
	}
	bc = a6
	bd = ba
	be = a9
aV:
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	E = bc
	goto aL
aU:
	bb = 0
	m.StepsLeft = b - 1
	cJ = Fn1633(m, l0, (D+2)&255, bb, g+12, bb)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = cJ
	bd = cL
	be = cK
	goto aV
aM:
	cN = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	cO = Fn5318(m, E, l0, cN, 0, d, 1)
	a = m.M
	b = m.StepsLeft
	if cO != 0 {
		goto aW
	}
	bf = 0
aX:
	u = bf
	goto aN
aW:
	bf = E
	goto aX
aO:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	bi = base.I32_wrap_i64(bH)
	goto aR
Z:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	H = v
	goto t
ab:
	G = 12
	w = v
	goto j
aa:
	bj = *(*int32)(unsafe.Add(a, _consts[51]))
	bk = d + bj - 1
	cU = base.I32_rem_u_s(bk, bj)
	G = ah
	w = bk - cU
	goto j
ac:
	ai = j + 40
	bJ = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ai))) = bJ
	bn = 24
	*(*int64)(unsafe.Add(a, uint32(j+bn))) = base.I64_extend_i32_u(d)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -532575944704
	m.StepsLeft = b - 1
	Fn1206(m, j, 2, e+bn)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(j+16))) = dA
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	bK = base.I64_extend_i32_u(cX&-8 | F)
	*(*int64)(unsafe.Add(a, uint32(ai))) = bK | bJ
	if bK&7 == 6 {
		goto aY
	}
aZ:
	bo = 0
	if base.B2i32(w == bo)|(base.B2i32(int32(1)<<(uint(F)%32)&162 == bo)|base.B2i32(7 < uint32(F))) != 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = cY & -1048576
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cZ != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	c0 = 48
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	c2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(w)))
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(c3) < uint32(bq) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)+968))
	if c4 != 0 {
		goto d
	}
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if bt == -1 {
		goto a0
	}
	aj = bt
a1:
	if uint32(bs) < uint32(aj) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, br+832, k, 5, bs, aj)
	a = m.M
	b = m.StepsLeft
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = c7
	bv = c5
	ak = c6
	goto ad
aY:
	*(*int32)(unsafe.Add(a, uint32(j+52))) = cV
	*(*int32)(unsafe.Add(a, uint32(j+48))) = cW
	goto aZ
a0:
	aj = bq
	goto a1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	m.StepsLeft = b - 1
	dq = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dq
	base.Wasm_trap_unreachable()
	for {
	}
x:
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dp = Fn6170(m, l0, p, base.I32_wrap_i64(K), do, am)
	a = m.M
	b = m.StepsLeft
	x = dp
	goto p
aD:
	bL = *(*int64)(unsafe.Add(a, uint32(bB+40)))
	if base.B2i32(bL&16 == 0) == 0 {
		goto aE
	}
	if bL&128 == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	dk = Fn6301(m, l0, p, base.I32_wrap_i64(K), dj, am)
	a = m.M
	b = m.StepsLeft
	x = dk
	goto p
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cm, c, aP, g, cn, aQ, d, aR, co, aS, aT, cp, cq, cr, cs, ct int32
	var cu, cv, w, cw, h, cx, cy, cz, j, cA, aU, cB, V, aV, aW, aX int32
	var cC, aY, I, W, J, K, aZ, X, cD, cE, Y, cF, a0, a1, a2, a3 int32
	var a4, Z, a5, aa, a6, a7, ab, a8, L, ac, ad, cG, cH, ae, cI, a9 int32
	var ba, af, bb, ag, bc, l, n, cJ, bd, x, y, r, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, ah, ai, be, cT, cU, cV, bf, cW, bg, aj, ak int32
	var bh, cX, al, bi, N, z, bj, bk, bl, cY, cZ, bm, bn, c0, am, c1 int32
	var c2, bo, c3, O, bp, bq, c4, br, bs, bt, c5, bu, c6, c7, c8, c9 int32
	var e, A, bv, bw, da, db, B, an, bx, ao, dc, s, ap, by, bz, dd int32
	var aq, de, bA, df, ar, dg, bB, bC, dh, C, di, dj, dk, dl, bD, bE int32
	var dm, P, dn, do, dp, dq, dr, ds, bF, dt, du, dv, Q, dw, i, dx int32
	var dy, dz, k, dA, bG, dB, as, bH, bI, bJ, dC, bK, R, at, S, T int32
	var bL, au, dD, dE, av, dF, bM, bN, bO, bP, bQ, aw, bR, ax, bS, bT int32
	var ay, bU, U, az, aA, dG, dH, aB, dI, bV, bW, aC, bX, aD, bY, o int32
	var p, dJ, bZ, D, b0, aE, dK, aF, dL, aG, b1, b2, dM, aH, dN, dO int32
	var dP, E, aI, dQ, dR, dS, dT, dU, dV, b3, b4, dW, dX, dY, dZ, d0 int32
	var d1, d2, f, F, b5, b6, d3, d4, G, aJ, b7, aK, d5, t, aL, b8 int32
	var b9, d6, aM, d7, ca, d8, aN, d9, cb, cc, ea, H, eb, ec, cd, ce int32
	var ed, q, ee, ef, aO, eg, eh, ei, ej int32
	var ek, el, em, en, eo, cf, cg, ch, ci, cj, ck, u, ep, eq, er, es int64
	var et, eu, cl, v, ev int64
	cm = m.G0
	c = cm - 144
	m.G0 = c
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aP
	g = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = c + 96
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cn
	d = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	aR = c + 84
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aR
	co = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aQ
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	cp = *(*int32)(unsafe.Add(a, uint32(aT+52)))
	if aS != cp {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs != 25511584 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+43)))
	if cv&4 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 108
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aR
	cw = m.G0
	h = cw - 16
	m.G0 = h
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cz)+656))
	if j == w {
		x = w
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if cA == 0 {
		x = w
		goto f
	}
	aU = h + 8
	m.StepsLeft = b - 1
	cB = Fn1424(m, d, aU)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		x = w
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+136))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	if V != 0 {
		goto y
	}
	aW = 0
z:
	aX = -2
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = cC * -1640531527
	if uint32(aY) <= 1 {
		goto A
	}
	I = aY & aX
B:
	W = int32(uint32(I) >> (uint(aV) % 32))
	J = V + aW<<2 + W*24
	K = V + W<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aZ == 0 {
		l = K
		n = J
		goto b
	}
	if aZ&-2 != I {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if X == d {
		l = K
		n = J
		goto b
	}
	if X == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cD = Fn1424(m, X, h)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto g
	}
	ek = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	cE = Fn1423(m, d, aU)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto C
	}
	el = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if ek == el {
		l = K
		n = J
		goto b
	}
g:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+136))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	a0 = 32 - cF
	if Y != 0 {
		goto D
	}
	a1 = 0
E:
	a2 = 2
	a3 = -1
	a4 = int32(int64(a3<<(uint(a0)%32)) ^ int64(a3))
	Z = a4 & (W + 1)
	a5 = Y + a1<<(uint(a2)%32) + Z*24
	aa = Y + Z<<(uint(a2)%32)
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 == 0 {
		l = aa
		n = a5
		goto b
	}
	a7 = Z
	ab = aa
	a8 = a6
	L = a5
	ac = 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8&-2 != I {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if ad == d {
		l = ab
		n = L
		goto b
	}
	if ad == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cG = Fn1424(m, ad, h)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto h
	}
	em = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	cH = Fn1423(m, d, h+8)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto G
	}
	en = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if em == en {
		l = ab
		n = L
		goto b
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+136))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	if ae != 0 {
		goto H
	}
	a9 = 0
I:
	ba = 2
	af = (a7 + ac) & a4
	bb = ae + a9<<(uint(ba)%32) + af*24
	ag = ae + af<<(uint(ba)%32)
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bc != 0 {
		a7 = af
		ab = ag
		a8 = bc
		L = bb
		ac = ac + 1
		goto F
	}
	l = ag
	n = bb
b:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(cJ) {
		goto J
	}
	bd = 0
K:
	x = bd
f:
	m.G0 = h + 16
	if x != 0 {
		goto L
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cV != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8508342
	m.StepsLeft = b - 1
	Fn11038(m, l1, 498, c, 1)
	a = m.M
	b = m.StepsLeft
	P = 0
i:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	do = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	aO = P
r:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	m.G0 = c + 144
	m.StepsLeft = b
	return aO
e:
	dp = *(*int32)(unsafe.Add(a, uint32(aT+436)))
	if aS != dp {
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ds != 25511584 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+24)))
	eq = *(*int64)(unsafe.Add(a, uint32(bF+16)))
	if eq&7 == 1 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bF+32)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+42)))
	if du&2 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l1 + 52
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dv
	Q = 0
	dw = m.G0
	i = dw - 16
	m.G0 = i
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dz)+656))
	if k == Q {
		D = Q
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k)+140))
	if dA == 0 {
		D = Q
		goto j
	}
	bG = i + 8
	m.StepsLeft = b - 1
	dB = Fn1424(m, d, bG)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		D = Q
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+136))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	if as != 0 {
		goto M
	}
	bI = 0
N:
	bJ = -2
	dC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = dC * -1640531527
	if uint32(bK) <= 1 {
		goto O
	}
	R = bK & bJ
P:
	at = int32(uint32(R) >> (uint(bH) % 32))
	S = as + bI<<2 + at*24
	T = as + at<<2
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if bL == 0 {
		o = T
		p = S
		goto c
	}
	if bL&-2 != R {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au == d {
		o = T
		p = S
		goto c
	}
	if au == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dD = Fn1424(m, au, i)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto k
	}
	er = *(*int64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	dE = Fn1423(m, d, bG)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto Q
	}
	es = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if er == es {
		o = T
		p = S
		goto c
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(k)+136))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	bM = 32 - dF
	if av != 0 {
		goto R
	}
	bN = 0
S:
	bO = 2
	bP = -1
	bQ = int32(int64(bP<<(uint(bM)%32)) ^ int64(bP))
	aw = bQ & (at + 1)
	bR = av + bN<<(uint(bO)%32) + aw*24
	ax = av + aw<<(uint(bO)%32)
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bS == 0 {
		o = ax
		p = bR
		goto c
	}
	bT = aw
	ay = ax
	bU = bS
	U = bR
	az = 2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU&-2 != R {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if aA == d {
		o = ay
		p = U
		goto c
	}
	if aA == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	dG = Fn1424(m, aA, i)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto l
	}
	et = *(*int64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	dH = Fn1423(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		goto U
	}
	eu = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if et == eu {
		o = ay
		p = U
		goto c
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+136))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	if aB != 0 {
		goto V
	}
	bV = 0
W:
	bW = 2
	aC = (bT + az) & bQ
	bX = aB + bV<<(uint(bW)%32) + aC*24
	aD = aB + aC<<(uint(bW)%32)
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bY != 0 {
		bT = aC
		ay = aD
		bU = bY
		U = bX
		az = az + 1
		goto T
	}
	o = aD
	p = bX
c:
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1 < uint32(dJ) {
		goto X
	}
	bZ = 0
Y:
	D = bZ
j:
	m.G0 = i + 16
	if D != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8508342
	m.StepsLeft = b - 1
	Fn11038(m, l1, 498, c+80, 1)
	a = m.M
	b = m.StepsLeft
	aH = 0
s:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	aO = aH
	goto r
q:
	bf = c + 116
	cW = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cW + 16
	cf = *(*int64)(unsafe.Add(a, uint32(bg)))
	if cf&4294967264 == 0 {
		goto aa
	}
	aj = bg
	ak = 16
	bh = 0
	cg = cf
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = cX + ak
	ch = *(*int64)(unsafe.Add(a, uint32(al)))
	if ch&-4294967296 != -506806140928 {
		O = al
		goto m
	}
	bi = base.I32_wrap_i64(ch)
	if uint32(bi) < 15 {
		O = al
		goto m
	}
	if cg&16 == 0 {
		goto ac
	}
	N = bi - 14
	z = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bl = 48
	if bk&bl == bl {
		goto ad
	}
	bm = 1023
	bn = int32(uint32(bk)>>11) & bm
	if bn != bm {
		am = bn
		goto t
	}
	m.StepsLeft = b - 1
	c0 = Fn1125(m, bj)
	a = m.M
	b = m.StepsLeft
	am = c0
t:
	if uint32(am) <= uint32(N) {
		goto ae
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	bo = int32(uint32(c2)>>6) & 31
	if uint32(N) < uint32(bo) {
		goto af
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	O = c3 + (N-bo)<<3
m:
	ci = *(*int64)(unsafe.Add(a, uint32(O)))
	cj = ci & -4294967296
	bp = base.B2i32(cj == -506806140928)
	if bp&base.B2i32(base.I32_wrap_i64(ci) != 9) != 0 {
		goto ag
	}
	if cj != -506806140928 {
		goto ah
	}
ai:
	bs = bp
aj:
	if bs != 0 {
		goto ak
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = bD
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(l4)+4)) = 0
	dm = 93
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = bD
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(c)+116)))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = ep | -498216206336
	P = bE
	goto i
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = int32(1) << (uint(32-aV) % 32)
	goto z
A:
	I = aX
	goto B
D:
	a1 = int32(1) << (uint(a0) % 32)
	goto E
H:
	a9 = int32(1) << (uint(32-cI) % 32)
	goto I
J:
	bd = n + 8
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	r = y & -4
	switch y & 3 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = g
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cR
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = y
	cS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ah = cS
	ai = c + 128
u:
	m.StepsLeft = b - 1
	be = Fn5256(m, l1, ai, ah, c+140)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = be
	if be != 0 {
		goto q
	}
	P = 0
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = g
	cN = *(*int32)(unsafe.Add(a, uint32(r)+60))
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cN & -4
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = y
	cP = *(*int32)(unsafe.Add(a, uint32(r)+56))
	ah = int32(uint32(cP) >> 7)
	ai = c + 128
	goto u
al:
	cK = *(*int32)(unsafe.Add(a, uint32(r)+44))
	eo = *(*int64)(unsafe.Add(a, uint32(cK-16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+128)) = uint32(eo)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = g
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = y
	cM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ah = cM
	ai = c + 128
	goto u
aa:
	bs = 0
	goto aj
ag:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY-12)))
	am = cZ
	goto t
af:
	O = z + N<<3 + 16
	goto m
ah:
	bq = bh + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	br = c4 + 16
	ck = *(*int64)(unsafe.Add(a, uint32(br)))
	if uint32(bq) < uint32(int32(uint32(base.I32_wrap_i64(ck))>>5)) {
		aj = br
		ak = ak + 8
		bh = bq
		cg = ck
		goto ab
	}
	goto ai
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(c5)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bu
	c7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+436)))
	if c8 == bu {
		goto an
	}
	c9 = m.G0
	e = c9 - 32
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(c+128)))
	bv = A & 7
	if bv == 0 {
		goto ao
	}
	bw = 1
	if A&bw != 0 {
		u = base.I64_extend_i32_u(int32(uint32(A)>>(uint(bw)%32))) | -541165879296
		goto n
	}
	if bv != 4 {
		u = -523986010112
		goto n
	}
	u = base.I64_extend_i32_u(A&-8) | -485331304448
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 52
	da = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = da
	if u&-4294967296 == -489626271744 {
		B = base.I32_wrap_i64(u)
		goto ap
	}
	m.StepsLeft = b - 1
	db = Fn5996(m, l1, e+8)
	a = m.M
	b = m.StepsLeft
	B = db
ap:
	an = 0
	if B == an {
		C = an
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if bx&16 == 0 {
		goto aq
	}
	s = B
	ap = bx
ar:
	by = s + 8
	bz = ap & 64
	if ap&1024 != 0 {
		goto as
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bz != 0 {
		goto at
	}
	ar = df
au:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ar
	dg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar + dg<<1
	bB = e + 28
	m.StepsLeft = b - 1
	Fn6418(m, bB, l1, e+20)
	a = m.M
	b = m.StepsLeft
	bC = bB
av:
	dh = *(*int32)(unsafe.Add(a, uint32(bC)))
	C = dh
v:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	m.G0 = e + 32
	if C == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+32, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
w:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	P = 0
	goto i
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8443122
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+16, 3)
	a = m.M
	b = m.StepsLeft
	goto w
ao:
	u = base.I64_extend_i32_u(A) | -489626271744
	goto n
aq:
	m.StepsLeft = b - 1
	ao = Fn5955(m, B, l1)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		C = an
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = ao
	ap = dc
	goto ar
as:
	dd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bz != 0 {
		goto aw
	}
	aq = dd
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aq + de
	bA = e + 28
	m.StepsLeft = b - 1
	Fn6424(m, bA, l1, e+20)
	a = m.M
	b = m.StepsLeft
	bC = bA
	goto av
aw:
	aq = by
	goto ax
at:
	ar = by
	goto au
d:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l1 + 52
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dP
	E = 0
	aI = c + 92
	m.StepsLeft = b - 1
	dQ = Fn6502(m, l1, c+104, aI, l3, 1, c+128, c+108)
	a = m.M
	b = m.StepsLeft
	if dQ == E {
		q = E
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	switch dR {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8585836
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cl = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(aG))) = cl
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = b1
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(l4)+4)) = 0
	dM = 93
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = b1
	aH = b2
	goto s
aB:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	aG = dL - 8
	goto o
U:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bI = int32(1) << (uint(32-bH) % 32)
	goto N
O:
	R = bJ
	goto P
R:
	bN = int32(1) << (uint(bM) % 32)
	goto S
V:
	bV = int32(1) << (uint(32-dI) % 32)
	goto W
X:
	bZ = p + 8
	goto Y
Z:
	b0 = 0
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	dK = Fn5150(m, l1, aE, c+128)
	a = m.M
	b = m.StepsLeft
	if dK == b0 {
		aH = b0
		goto s
	}
	aF = aE & -4
	switch aE & 3 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	aG = aF + 48
	goto o
aC:
	aG = aF - -64
	goto o
a:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	aO = q
	goto r
ay:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = cd
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(ce)
	ev = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = ev
	*(*int64)(unsafe.Add(a, uint32(l4)+4)) = 0
	ed = 93
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = cd
	q = ce
	goto a
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[2])))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+436)))
	if dY == d1 {
		goto aD
	}
	d2 = m.G0
	f = d2 - 32
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	b5 = F & 7
	if b5 == 0 {
		goto aE
	}
	b6 = 1
	if F&b6 != 0 {
		v = base.I64_extend_i32_u(int32(uint32(F)>>(uint(b6)%32))) | -541165879296
		goto p
	}
	if b5 != 4 {
		v = -523986010112
		goto p
	}
	v = base.I64_extend_i32_u(F&-8) | -485331304448
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = l1 + 52
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d3
	if v&-4294967296 == -489626271744 {
		G = base.I32_wrap_i64(v)
		goto aF
	}
	m.StepsLeft = b - 1
	d4 = Fn5996(m, l1, f+8)
	a = m.M
	b = m.StepsLeft
	G = d4
aF:
	aJ = 0
	if G == aJ {
		H = aJ
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b7&16 == 0 {
		goto aG
	}
	t = G
	aL = b7
aH:
	b8 = t + 8
	b9 = aL & 64
	if aL&1024 != 0 {
		goto aI
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b9 != 0 {
		goto aJ
	}
	aN = d8
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aN + d9<<1
	cb = f + 28
	m.StepsLeft = b - 1
	Fn6418(m, cb, l1, f+20)
	a = m.M
	b = m.StepsLeft
	cc = cb
aL:
	ea = *(*int32)(unsafe.Add(a, uint32(cc)))
	H = ea
x:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	m.G0 = f + 32
	if H == 0 {
		q = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c - -64, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	q = E
	goto a
az:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	b3 = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	if b3 == 0 {
		goto aM
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	if b4 != 0 {
		m.StepsLeft = b - 1
		dW = m.T0[b4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, aI, l3, l4)
		a = m.M
		b = m.StepsLeft
		q = dW
		goto a
	}
aM:
	m.StepsLeft = b - 1
	dX = Fn7007(m, l1, aI, l3, l4)
	a = m.M
	b = m.StepsLeft
	q = dX
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8443122
	m.StepsLeft = b - 1
	Fn11038(m, l1, 503, c+48, 3)
	a = m.M
	b = m.StepsLeft
	q = E
	goto a
aE:
	v = base.I64_extend_i32_u(F) | -489626271744
	goto p
aG:
	m.StepsLeft = b - 1
	aK = Fn5955(m, G, l1)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		H = aJ
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aK
	aL = d5
	goto aH
aI:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b9 != 0 {
		goto aN
	}
	aM = d6
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aM
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aM + d7
	ca = f + 28
	m.StepsLeft = b - 1
	Fn6424(m, ca, l1, f+20)
	a = m.M
	b = m.StepsLeft
	cc = ca
	goto aL
aN:
	aM = b8
	goto aO
aJ:
	aN = b8
	goto aK
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, bh, b, bi, v, bj, J, Z, bk, aa, bl, ab, ac, q, bm, bn int32
	var ad, bo, bp, bq, ae, af, B, K, br, w, ag, ah, L, ai, aj, ak int32
	var al, am, bs, an, ao, bt, ap, bu, N, aq, bv, O, ar, P, g, r int32
	var as, h, at, o, bw, bx, by, bz, au, bA, bB, bC, bD, bE, av, Q int32
	var C, aw, ax, ay, R, S, bF, az, T, j, s, bG, bH, bI, bJ, aA int32
	var bK, bL, bM, bN, bO, bP, aB, aC, aD, aE, k, l, x, aF, D, bQ int32
	var bR, bS, aG, bT, bU, bV, bW, aH, bX, bY, aI, t, aJ, U, bZ, b0 int32
	var b1, b2, aK, b3, b4, b5, b6, b7, b8, aL, aM, aN, aO, aP, b9, ca int32
	var f, cb, cc, aQ, u, cd, ce, cf, cg, ch, aR, E, ci, cj, ck, aS int32
	var cl, cm, cn, co, aT, cp, cq, cr, aU, d, V, cs, aV, ct, cu, aW int32
	var y, cv, cw, aX, cx, aY, cy, cz, cA, aZ, F, p, i, cB, cC, cD int32
	var a0, W, G, a1, a2, a3, X, Y, cE, a4, cF, cG, cH, a5, a6, cI int32
	var cJ, n, cK, H, cL, cM, I, a7, a8, a9, cN, cO, cP, cQ, z, cR int32
	var ba, bb, cS, bc, cT, cU, cV, e, cW, bd, be, bf, A int32
	bg = 0
	bh = m.G0
	b = bh - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+141)) = uint16(bg)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(bi)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(v)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bj != 0 {
		goto n
	}
	if v != 0 {
		goto o
	}
	ac = b + 132
p:
	q = ac
q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bm != 0 {
		goto r
	}
	af = q
s:
	B = b + 130
	K = af - B
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(K)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if br == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	bv = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	O = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 | ar
	P = 0
	g = b + 12
	r = b + 130
	as = K&255 + r
	h = as - r
	at = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if bw == ar {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bC-o) < uint32(h) {
		goto v
	}
	av = o
w:
	Q = av + h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	if uint32(Q) < uint32(o) {
		goto x
	}
	if r != 0 {
		goto y
	}
	C = 1
z:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aw != 0 {
		goto A
	}
	ax = 2
B:
	ay = o<<1 + ax
	if uint32(h) <= 15 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn315(m, C, h, ay, Q-o)
	a = m.M
	c = m.StepsLeft
h:
	T = 1
j:
	if T == 0 {
		e = P
		goto a
	}
	j = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 1 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bN-s) <= 1 {
		goto E
	}
	aB = s
F:
	aC = aB + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	if uint32(aC) < uint32(s) {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aD != 0 {
		goto H
	}
	aE = 2
I:
	*(*int32)(unsafe.Add(a, uint32(s<<1+aE))) = 7667757
J:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k&1 != 0 {
		l = 0
		goto b
	}
	if k&2 != 0 {
		l = 1
		goto b
	}
	if k&4 != 0 {
		l = 2
		goto b
	}
	if k&8 != 0 {
		l = 3
		goto b
	}
	if k&16 != 0 {
		l = 4
		goto b
	}
	if k&32 != 0 {
		l = 5
		goto b
	}
	if k&64 != 0 {
		l = 6
		goto b
	}
	if k == 0 {
		goto k
	}
	l = 7
b:
	x = l
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bQ == 1 {
		goto L
	}
	if D == aF {
		goto M
	}
	aH = D
N:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bY = 45
	*(*uint16)(unsafe.Add(a, uint32(bX+aH<<1))) = uint16(bY)
O:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if uint32(x) < 7 {
		goto P
	}
	cK = m.G0
	H = cK - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(H))) = x
	m.StepsLeft = c - 1
	cL = Fn10873(m, 8584077, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cL
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = b + 130
	if v != 0 {
		goto Q
	}
	Z = 2
R:
	bk = 45
	*(*uint8)(unsafe.Add(a, uint32(J+Z))) = uint8(bk)
	if v != 0 {
		goto S
	}
	aa = 3
T:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+3))
	*(*int32)(unsafe.Add(a, uint32(aa+J))) = bl
	if v != 0 {
		goto U
	}
	ab = 7
V:
	q = ab + J
	goto q
Q:
	Z = 3
	goto R
S:
	aa = 4
	goto T
U:
	ab = 8
	goto V
o:
	ac = b + 133
	goto p
r:
	bn = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bn)
	ad = l0 + 7
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(q)+1)) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bq != 0 {
		goto W
	}
	ae = 3
X:
	af = q + ae
	goto s
W:
	ae = 4
	goto X
G:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return A
t:
	w = K & 255
	if uint32(w) <= 2 {
		goto Y
	}
	if uint32(w) < 1073741823 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = bs + an
	ao = 0
	m.StepsLeft = c - 1
	Fn1069(m, l1, 129, ao)
	a = m.M
	c = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = bt - an
	aq = ao
Z:
	A = aq
	goto e
i:
	aq = N
	goto Z
c:
	m.StepsLeft = c - 1
	bu = Fn5977(m, l1, B, w, 0)
	a = m.M
	c = m.StepsLeft
	N = bu
	goto i
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	if ap != 0 {
		N = ap
		goto i
	}
	goto c
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if w == 0 {
		goto aa
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if w == 1 {
		goto ab
	}
	if base.I32_extend8_s(L) < 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[14]))))
	if ai == 255 {
		goto c
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	if aj < 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[14]))))
	if ak == 255 {
		goto c
	}
	al = ah + ai<<8 + ak<<2
ac:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto c
	}
	N = am
	goto i
ab:
	al = ah + L<<2 + 16384
	goto ac
a:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch cW - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		A = e
		goto e
	}
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bx) < uint32(h+o) {
		goto af
	}
	au = o
ag:
	if h != 0 {
		goto ah
	}
ai:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bB + h
	goto h
af:
	m.StepsLeft = c - 1
	by = Fn1105(m, at, h)
	a = m.M
	c = m.StepsLeft
	if by != 0 {
		bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
		au = bz
		goto ag
	}
	T = 0
	goto j
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, bA+au, r, h)
	goto ai
v:
	m.StepsLeft = c - 1
	bD = Fn1106(m, at, h)
	a = m.M
	c = m.StepsLeft
	if bD != 0 {
		bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
		av = bE
		goto w
	}
	T = 0
	goto j
y:
	C = r
	goto z
A:
	ax = aw
	goto B
C:
	if r == as {
		goto h
	}
	R = ay
	S = C
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bF)
	az = S + 1
	if uint32(az) < uint32(h+C) {
		R = R + 2
		S = az
		goto aj
	}
	goto h
D:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bH) < uint32(s+2) {
		goto ak
	}
	aA = s
al:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = 29997
	*(*uint16)(unsafe.Add(a, uint32(aA+bK))) = uint16(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bM + 2
	goto J
ak:
	m.StepsLeft = c - 1
	bI = Fn1105(m, j, 2)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		e = P
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = bJ
	goto al
E:
	m.StepsLeft = c - 1
	bO = Fn1106(m, j, 2)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		e = P
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = bP
	goto F
H:
	aE = aD
	goto I
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if a8 == a9 {
		goto am
	}
	if 1073741823 <= uint32(a8-a9) {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cT == 1 {
		goto ao
	}
	m.StepsLeft = c - 1
	cV = Fn5138(m, b+12, bc, 0)
	a = m.M
	c = m.StepsLeft
	e = cV
	goto a
L:
	if D == aF {
		goto ap
	}
	aG = D
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bU = 45
	*(*uint8)(unsafe.Add(a, uint32(aG+bT))) = uint8(bU)
	goto O
ap:
	m.StepsLeft = c - 1
	bR = Fn1105(m, j, 1)
	a = m.M
	c = m.StepsLeft
	if bR != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aG = bS
		goto aq
	}
	e = 0
	goto a
M:
	m.StepsLeft = c - 1
	bV = Fn1106(m, j, 1)
	a = m.M
	c = m.StepsLeft
	if bV != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aH = bW
		goto N
	}
	e = 0
	goto a
g:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	I = x
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if I == 7 {
		goto k
	}
	a7 = I + 1
	if cM&(int32(2)<<(uint(I)%32))&254 == 0 {
		I = a7
		goto ar
	}
	x = a7
	goto K
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aJ = x << 2
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52])))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bZ == 1 {
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(b6-t) <= 1 {
		goto au
	}
	aL = t
av:
	aM = aL + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if uint32(aM) < uint32(t) {
		goto as
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aN != 0 {
		goto aw
	}
	aO = 2
ax:
	aP = t<<1 + aO
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	*(*uint16)(unsafe.Add(a, uint32(aP)+2)) = uint16(ca)
ay:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12+aJ)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch cb {
	case 0:
		goto g
	default:
	case 4:
		goto az
	}
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ci == 1 {
		goto aA
	}
	if E == aR {
		goto aB
	}
	aT = E
aC:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = 45
	*(*uint16)(unsafe.Add(a, uint32(cp+aT<<1))) = uint16(cq)
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr + aU
	d = b + 12
	V = b + 16
	cs = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if cs != aU {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV&1024 != 0 {
		goto aE
	}
	m.StepsLeft = c - 1
	cz = Fn5134(m, d)
	a = m.M
	c = m.StepsLeft
	if cz != 0 {
		goto l
	}
	n = 0
d:
	if n != 0 {
		goto g
	}
	e = 0
	goto a
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(b0) < uint32(aI+3) {
		goto aF
	}
	aK = t
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(aK+b3))) = uint16(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5 + 2
	goto ay
aF:
	m.StepsLeft = c - 1
	b1 = Fn1105(m, j, 2)
	a = m.M
	c = m.StepsLeft
	if b1 != 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aK = b2
		goto aG
	}
	e = 0
	goto a
au:
	m.StepsLeft = c - 1
	b7 = Fn1106(m, j, 2)
	a = m.M
	c = m.StepsLeft
	if b7 != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aL = b8
		goto av
	}
	e = 0
	goto a
aw:
	aO = aN
	goto ax
az:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&64 != 0 {
		goto aH
	}
	u = cc
aI:
	if aQ&1024 == 0 {
		goto aJ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if ch == 1702195828 {
		goto g
	}
	goto f
aH:
	u = f + 8
	goto aI
aJ:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if cd != 116 {
		goto f
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if ce != 114 {
		goto f
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if cf != 117 {
		goto f
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if cg != 101 {
		goto f
	}
	goto g
aA:
	if E == aR {
		goto aK
	}
	aS = E
aL:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cm = 45
	*(*uint8)(unsafe.Add(a, uint32(aS+cl))) = uint8(cm)
	goto aD
aK:
	m.StepsLeft = c - 1
	cj = Fn1105(m, j, 1)
	a = m.M
	c = m.StepsLeft
	if cj != 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aS = ck
		goto aL
	}
	e = 0
	goto a
aB:
	m.StepsLeft = c - 1
	cn = Fn1106(m, j, 1)
	a = m.M
	c = m.StepsLeft
	if cn != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aT = co
		goto aC
	}
	e = 0
	goto a
l:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ&64 != 0 {
		goto aM
	}
	F = cA
aN:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ&1024 != 0 {
		goto aO
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(cF) < uint32(i+p) {
		goto aP
	}
	a5 = p
aQ:
	a6 = i << 1
	if a6 != 0 {
		goto aR
	}
aS:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cJ + i
aT:
	n = 1
	goto d
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(cu) < uint32(aW+y) {
		goto aU
	}
	aX = aW
aV:
	if y != 0 {
		goto aW
	}
aX:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cy + y
	n = 1
	goto d
aU:
	m.StepsLeft = c - 1
	cv = Fn1105(m, V, y)
	a = m.M
	c = m.StepsLeft
	if cv != 0 {
		cw = *(*int32)(unsafe.Add(a, uint32(d)+16))
		aX = cw
		goto aV
	}
	n = 0
	goto d
aW:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV&64 != 0 {
		goto aY
	}
	aY = ct
aZ:
	base.MemoryCopy(m, cx+aX, aY, y)
	goto aX
aY:
	aY = f + 8
	goto aZ
aM:
	F = f + 8
	goto aN
a0:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(cB-p) < uint32(i) {
		goto a1
	}
	a0 = p
a2:
	W = a0 + i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	if uint32(W) < uint32(p) {
		goto a0
	}
	if F != 0 {
		goto a3
	}
	G = 1
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a1 != 0 {
		goto a5
	}
	a2 = 2
a6:
	a3 = p<<1 + a2
	if uint32(i) <= 15 {
		goto a7
	}
	m.StepsLeft = c - 1
	Fn315(m, G, i, a3, W-p)
	a = m.M
	c = m.StepsLeft
	n = 1
	goto d
a1:
	m.StepsLeft = c - 1
	cC = Fn1106(m, V, i)
	a = m.M
	c = m.StepsLeft
	if cC != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
		a0 = cD
		goto a2
	}
	n = 0
	goto d
a3:
	G = F
	goto a4
a5:
	a2 = a1
	goto a6
a7:
	if i == 0 {
		goto a8
	}
	X = a3
	Y = G
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cE)
	a4 = Y + 1
	if uint32(a4) < uint32(G+i) {
		X = X + 2
		Y = a4
		goto a9
	}
	goto aT
a8:
	n = 1
	goto d
aP:
	m.StepsLeft = c - 1
	cG = Fn1106(m, V, i)
	a = m.M
	c = m.StepsLeft
	if cG != 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
		a5 = cH
		goto aQ
	}
	n = 0
	goto d
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, cI+a5<<1, F, a6)
	goto aS
am:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[2])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+448))
	e = cQ
	goto a
an:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+160))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = cR + ba
	bb = 0
	m.StepsLeft = c - 1
	Fn11038(m, z, 129, bb, ba)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = cS - 1
	e = bb
	goto a
ao:
	m.StepsLeft = c - 1
	cU = Fn5137(m, b+12, bc, 0)
	a = m.M
	c = m.StepsLeft
	e = cU
	goto a
m:
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
	A = e
	goto e
ae:
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if be == O {
		A = e
		goto e
	}
	bf = be
	goto m
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bd != O {
		bf = bd
		goto m
	}
	A = e
	goto e
}
func Fn7799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, by, c, ap, aq, J, K, ar, v, L, bz, o, as, N, bA, w int32
	var O, at, au, av, bB, bC, aw, bD, bE, bF, bG, bH, bI, bJ, ax, ay int32
	var P, bK, az, i, d, Q, R, aA, u, j, aB, bL, aC, bM, aD, bN int32
	var aE, bO, aF, bP, aG, bQ, aH, bR, l, k, aI, bS, aJ, bT, aK, bU int32
	var aL, bV, aM, bW, aN, bX, aO, bY, n, S, aP, aQ, T, p, e, U int32
	var V, bZ, aR, x, aS, y, z, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var s, X, A, b0, a1, b1, a2, b2, b3, Y, Z, a3, aa, ab, a4, b4 int32
	var a5, a6, a7, a8, ac, a9, ad, q, ba, bb, bc, bd, b5, f, be, b6 int32
	var bf, ae, af, ag, ah, bg, bh, bi, ai, bj, aj, bk, bl, bm, B, b7 int32
	var ak, al, am, bn, C, D, b8, r, bo, an, b9, E, ao, bp, bq, br int32
	var ca, cb, bs, cc, cd, ce, cf, cg, ch, ci, bt, F, t int32
	var bu, G, bv, bw, H, bx int64
	var g, h float64
	I = 0
	bu = 0
	by = m.G0
	c = by - 80
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap&2 != 0 {
		goto n
	}
	aq = I
o:
	if ap&8192 != 0 {
		goto p
	}
	ax = I
	bv = bu
q:
	ay = 1
	if aq&ay != 0 {
		goto r
	}
	bt = 0
	bx = bu
s:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+21)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(l3)+9)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(l3)+20)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = bx
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(l3))) = bv
	*(*uint8)(unsafe.Add(a, uint32(l3+23))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l3+11))) = uint8(F)
	t = ay
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return t
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606891
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if 16 <= uint32(l1) {
		goto v
	}
	aq = int32(base.Ui32(int32(32757)) >> (uint(l1-1) % 32))
	goto o
p:
	g = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	J = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == J)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == J)|base.F64_ne(g, base.F64_trunc(g))) == J {
		goto w
	}
x:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = G
	v = c + 48
	L = 0
	bz = m.G0
	o = bz - 16
	m.G0 = o
	if base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == L)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807))|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == L)|base.F64_ne(g, base.F64_trunc(g))) == L {
		goto y
	}
	bE = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bE&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bF = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 6
	*(*int64)(unsafe.Add(a, _consts[5])) = 94489280506
	bG = 101
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(bG)
	*(*int32)(unsafe.Add(a, _consts[7])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[8])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[9])) = 9
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	m.StepsLeft = b - 1
	Fn10886(m, g, o+4)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bH+bI))) = uint8(bJ)
z:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+32, 1)
	a = m.M
	b = m.StepsLeft
	t = I
	goto d
A:
	ax = 1
	bv = base.I64_extend_i32_u(K) << 32
	goto q
w:
	K = base.I32_trunc_sat_f64_s(g)
	ar = K >> 31
	if uint32(K^ar-ar) < 300001 {
		goto A
	}
	goto x
y:
	as = c + 79
	N = base.I32_trunc_sat_f64_s(g)
	if 0 <= N {
		goto B
	}
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bA)
	w = 0 - N
	O = c + 49
C:
	at = as - O
	if at <= 9 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	bC = Fn622(m, O, w)
	a = m.M
	b = m.StepsLeft
	aw = bC
F:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bD)
	goto z
B:
	w = N
	O = v
	goto C
D:
	au = 1
	av = int32(uint32((32-base.I32_clz(w|au))*1233) >> 12)
	bB = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[11])))
	if at < av-base.B2i32(uint32(w) < uint32(bB))+au {
		aw = as
		goto F
	}
	goto E
r:
	h = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bK&16 != 0 {
		i = P
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn5955(m, P, l0)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		i = az
		goto i
	}
	t = 0
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 8 < uint32(d) {
		goto e
	}
	Q = i + 8
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA&64 != 0 {
		goto G
	}
	u = R
H:
	if aA&1024 != 0 {
		goto I
	}
	if d == 0 {
		goto g
	}
	if u != 0 {
		goto J
	}
	k = 2
K:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d == 1 {
		n = aI
		goto b
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	aJ = bS | aI
	if d == 2 {
		n = aJ
		goto b
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aK = bT | aJ
	if d == 3 {
		n = aK
		goto b
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	aL = bU | aK
	if d == 4 {
		n = aL
		goto b
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	aM = bV | aL
	if d == 5 {
		n = aM
		goto b
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	aN = bW | aM
	if d == 6 {
		n = aN
		goto b
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	aO = bX | aN
	if d == 7 {
		n = aO
		goto b
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(k)+14)))
	n = bY | aO
b:
	if 128 <= uint32(n&65535) {
		goto e
	}
g:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S&1024 != 0 {
		goto L
	}
	if S&64 != 0 {
		goto M
	}
	T = R
N:
	if T != 0 {
		goto O
	}
	p = 2
P:
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(e) <= 15 {
		goto Q
	}
	x = c + 48
	if uint32(e) <= uint32(e) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	al = 0
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == al)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == al)|base.F64_ne(h, base.F64_trunc(h))) == al {
		goto T
	}
U:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	C = 0
	D = c + 48
	b8 = m.G0
	r = b8 - 16
	m.G0 = r
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == C)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == C)|base.F64_ne(h, base.F64_trunc(h))) == C {
		goto V
	}
	cd = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cd&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ce = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 6
	*(*int64)(unsafe.Add(a, _consts[5])) = 94489280506
	cf = 101
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(cf)
	*(*int32)(unsafe.Add(a, _consts[7])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[8])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[9])) = 9
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	m.StepsLeft = b - 1
	Fn10886(m, h, r+4)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+ch))) = uint8(ci)
W:
	m.G0 = r + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8464920
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+16, 1)
	a = m.M
	b = m.StepsLeft
	t = C
	goto d
e:
	B = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	ak = Fn5450(m, l0, b7, B)
	a = m.M
	b = m.StepsLeft
	if ak == B {
		t = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn11038(m, l0, 748, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	t = B
	goto d
G:
	u = Q
	goto H
I:
	if d == 0 {
		goto g
	}
	if u != 0 {
		goto X
	}
	j = 1
Y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d == 1 {
		l = aB
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aC = bL | aB
	if d == 2 {
		l = aC
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	aD = bM | aC
	if d == 3 {
		l = aD
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	aE = bN | aD
	if d == 4 {
		l = aE
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	aF = bO | aE
	if d == 5 {
		l = aF
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	aG = bP | aF
	if d == 6 {
		l = aG
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	aH = bQ | aG
	if d == 7 {
		l = aH
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	l = bR | aH
c:
	if 0 <= base.I32_extend8_s(l) {
		goto g
	}
	goto e
X:
	j = u
	goto Y
J:
	k = u
	goto K
f:
	if 16 <= uint32(l1) {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[53])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ad = a9
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch l1 {
	case 0, 2, 4:
		f = 25534840
		goto a
	case 1:
		goto aa
	case 3:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
		goto ag
	case 10, 11, 12:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	default:
	}
	if q != 0 {
		goto ak
	}
	bd = 25534976
al:
	f = bd
a:
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if be != 0 {
		goto am
	}
an:
	bm = ad + 4
	if bm != a9+a8<<2 {
		ad = bm
		goto Z
	}
	goto e
L:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aP == 0 {
		goto f
	}
	if S&64 != 0 {
		goto ao
	}
	aQ = R
ap:
	base.MemoryCopy(m, c+48, aQ, aP)
	goto f
ao:
	aQ = Q
	goto ap
M:
	T = Q
	goto N
O:
	p = T
	goto P
Q:
	if e == 0 {
		goto f
	}
	U = p
	V = c + 48
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bZ)
	aR = U + 2
	if uint32(aR) < uint32(p+e<<1) {
		U = aR
		V = V + 1
		goto aq
	}
	goto f
R:
	aS = int32(uint32(e) >> 5)
	if aS != 0 {
		goto ar
	}
as:
	if e&16 != 0 {
		goto at
	}
au:
	aY = e & 15
	if aY == 0 {
		goto k
	}
	W = e & 1073741808
	aZ = e & 3
	a0 = 0
	if 4 <= uint32(aY) {
		goto av
	}
	Z = a0
aw:
	a3 = 1
	aa = p + (e<<(uint(a3)%32)&2147483616 + Z<<(uint(a3)%32))
	ab = x + (Z + W)
	a4 = aZ
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(b4)
	a5 = 1
	a6 = a4 - a5
	if a6 != 0 {
		aa = aa + 2
		ab = ab + a5
		a4 = a6
		goto ax
	}
k:
	goto f
ar:
	y = p
	z = x
	aT = aS
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, y, z)
	a = m.M
	b = m.StepsLeft
	aU = 32
	m.StepsLeft = b - 1
	Fn321(m, y+aU, z+16)
	a = m.M
	b = m.StepsLeft
	aV = aT - 1
	if aV != 0 {
		y = y - -64
		z = z + aU
		aT = aV
		goto ay
	}
	goto as
at:
	aW = 4
	aX = int32(uint32(e)>>(uint(aW)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, p+aX<<5, x+aX<<(uint(aW)%32))
	a = m.M
	b = m.StepsLeft
	goto au
av:
	s = p + W<<1
	X = a0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = X + (x + W)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(b0)
	a1 = 2
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+a1))))
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(b1)
	a2 = 4
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+a2))))
	*(*uint8)(unsafe.Add(a, uint32(A+a1))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(b3)
	Y = X + a2
	if e&12 != Y {
		s = s + 8
		X = Y
		goto az
	}
	if aZ == 0 {
		goto k
	}
	Z = Y
	goto aw
ai:
	if 7 <= uint32(q) {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[54])))
	f = b5
	goto a
ah:
	if q != 0 {
		goto aA
	}
	bc = 25534920
aB:
	f = bc
	goto a
ae:
	if q != 0 {
		goto aC
	}
	bb = 25534904
aD:
	f = bb
	goto a
aj:
	f = 25534896
	goto a
ag:
	f = 25534888
	goto a
af:
	f = 25534880
	goto a
ad:
	f = 25534872
	goto a
ac:
	if q != 0 {
		goto aE
	}
	ba = 25534864
aF:
	f = ba
	goto a
ab:
	f = 25534856
	goto a
aa:
	f = 25534848
	goto a
aE:
	ba = 25534872
	goto aF
aC:
	bb = 25534912
	goto aD
aA:
	bc = 25534928
	goto aB
ak:
	bd = 25534984
	goto al
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = be << 3
	ae = b6
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int64)(unsafe.Add(a, uint32(ae)))
	if base.I32_wrap_i64(int64(uint64(bw)>>32)) == ac {
		goto aH
	}
aI:
	bk = 8
	bl = bf - bk
	if bl != 0 {
		bf = bl
		ae = ae + bk
		goto aG
	}
	goto an
aH:
	af = 0
	if ac == af {
		aj = af
		goto l
	}
	ag = base.I32_wrap_i64(bw)
	ah = c + 48
	bg = ac
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bh == bi {
		goto aK
	}
	aj = bh - bi
l:
	if aj == 0 {
		goto S
	}
	goto aI
aK:
	ai = 1
	bj = bg - ai
	if bj != 0 {
		ag = ag + ai
		ah = ah + ai
		bg = bj
		goto aJ
	}
	aj = af
	goto l
aL:
	bt = 1
	bx = base.I64_extend_i32_u(q) | base.I64_extend_i32_u(am)<<32
	goto s
T:
	am = base.I32_trunc_sat_f64_s(h)
	bn = am >> 31
	if uint32(am^bn-bn) < 300001 {
		goto aL
	}
	goto U
V:
	bo = c + 79
	an = base.I32_trunc_sat_f64_s(h)
	if 0 <= an {
		goto aM
	}
	b9 = 45
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(b9)
	E = 0 - an
	ao = c + 49
aN:
	bp = bo - ao
	if bp <= 9 {
		goto aO
	}
m:
	m.StepsLeft = b - 1
	cb = Fn622(m, ao, E)
	a = m.M
	b = m.StepsLeft
	bs = cb
aP:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(cc)
	goto W
aM:
	E = an
	ao = D
	goto aN
aO:
	bq = 1
	br = int32(uint32((32-base.I32_clz(E|bq))*1233) >> 12)
	ca = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[11])))
	if bp < br-base.B2i32(uint32(E) < uint32(ca))+bq {
		bs = bo
		goto aP
	}
	goto m
	goto m
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, aQ, b, aR, K, s, t, aS, u, v, L, N, aT, aU, O, aV int32
	var aW, P, aX, Q, R, aY, S, T, U, aZ, a0, a1, V, w, x, a2 int32
	var l, y, W, a3, X, Y, Z, aa, n, ab, ac, a4, a5, a6, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, d, a7, f, o, z, ao, ap int32
	var aq, a8, a9, ba, bb, bc, bd, ar, be, as, A, bf, i, bg, bh, bi int32
	var j, bj, at, au, g, bk, bl int32
	var p, bm, av, aw, ax, ay, k, B, az, aA, C, bn, bo, aB, q, aC int64
	var bp, D, h, aD, aE, E, aF, r, aG, bq, F, aH, aI, br, G, aJ int64
	var aK, aL, H, I, aM, bs, bt, bu, bv, bw, bx, by, aN, aO, bz int64
	var e, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO float64
	var bP, bQ, bR, bS, bT, aP float64
	J = 0
	aQ = m.G0
	b = aQ - 256
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 8
	s = *(*int32)(unsafe.Add(a, uint32(aR-K)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 25538884
	p = *(*int64)(unsafe.Add(a, uint32(s+24)))
	t = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bm = *(*int64)(unsafe.Add(a, uint32(s+32)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 192 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t & 255
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t >> 12
	u = base.I32_wrap_i64(p)
	v = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u & v
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = int32(uint32(t)>>(uint(K)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = int32(uint32(u)>>10) & v
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = int32(uint32(u)>>20) & v
	L = 63
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = base.I32_wrap_i64(int64(uint64(p)>>30)) & L
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = base.I32_wrap_i64(int64(uint64(p)>>36)) & L
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = base.I32_wrap_i64(int64(uint64(p)>>42)) & 31
	N = b + 112
	base.MemoryFill(m, N, J, int32(80))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aU != 0 {
		goto h
	}
	O = 8637704
i:
	m.StepsLeft = c - 1
	aV = Fn7833(m, l0, O, N)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		g = J
		goto b
	}
	if l1 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aW) < 2 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(P)+8))
	aw = av & -4294967296
	if aw == -523986010112 {
		goto d
	}
	if aw != -498216206336 {
		goto l
	}
	S = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = base.I32_wrap_i64(av)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	if T == 0 {
		at = S
		au = U
		goto e
	}
	m.StepsLeft = c - 1
	aZ = Fn8036(m, l0, b+32, b+108)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	V = 0
	if aZ == V {
		g = V
		goto b
	}
d:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+144))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+152))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+160))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+168))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+176))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+184))
	m.StepsLeft = c - 1
	Fn7823(m, b+24, bK, bL, bM, bN, bO, bP)
	a = m.M
	c = m.StepsLeft
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+136))
	ax = base.I64_trunc_sat_f64_s(bQ) * 86400
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	k = ay + ax
	w = base.B2i32(ax < 0) ^ base.B2i32(k < ay)
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 1000000000 <= x {
		goto m
	}
	if w != 0 {
		goto f
	}
	l = x
	C = k
n:
	y = 0
	bn = int64(*(*int32)(unsafe.Add(a, uint32(b)+228)))
	W = base.B2i32(y < l) & base.B2i32(C < 0)
	bo = int64(*(*int32)(unsafe.Add(a, uint32(b)+236)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if W != 0 {
		goto o
	}
	X = l
p:
	Y = a3 + X
	Z = 1000
	aa = base.I32_div_s(Y, Z)
	n = Y - aa*Z
	aB = bo + base.I64_extend_i32_s(aa) + base.I64_extend_i32_s(n>>31)
	q = 1000
	aC = base.I64_div_s(aB, q)
	bp = int64(*(*int32)(unsafe.Add(a, uint32(b)+232)))
	D = aB - aC*q
	h = 63
	aD = aC + bp + D>>(uint(h)%64)
	aE = base.I64_div_s(aD, q)
	E = aD - aE*q
	aF = bn + (C + base.I64_extend_i32_u(W)) + aE + E>>(uint(h)%64)
	r = 60
	aG = base.I64_div_s(aF, r)
	bq = int64(*(*int32)(unsafe.Add(a, uint32(b)+224)))
	F = aF - aG*r
	aH = aG + bq + F>>(uint(h)%64)
	aI = base.I64_div_s(aH, r)
	br = int64(*(*int32)(unsafe.Add(a, uint32(b)+220)))
	G = aH - aI*r
	aJ = aI + br + G>>(uint(h)%64)
	aK = 24
	aL = base.I64_div_s(aJ, aK)
	H = aJ - aL*aK
	I = H>>(uint(h)%64) + aL
	aM = I >> (uint(h) % 64)
	if 104249991375 <= uint64(I^aM-aM) {
		goto q
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+128))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+120))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_trunc_sat_f64_s(bR)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_trunc_sat_f64_s(bS)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_trunc_sat_f64_s(bT)
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	ac = b + 248
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	a5 = Fn7809(m, l0, ac, b+208, b+72, a4, b+60)
	a = m.M
	c = m.StepsLeft
	if a5 == ab {
		g = y
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	bs = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	if n < 0 {
		goto r
	}
	ad = n
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = base.I32_wrap_i64(D)
	if D < 0 {
		goto t
	}
	af = ae
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = base.I32_wrap_i64(E)
	if E < 0 {
		goto v
	}
	ah = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = base.I32_wrap_i64(F)
	if F < 0 {
		goto x
	}
	aj = ai
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = base.I32_wrap_i64(G)
	if G < 0 {
		goto z
	}
	al = ak
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	am = base.I32_wrap_i64(H)
	if H < 0 {
		goto B
	}
	an = am
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	d = b + 24
	a7 = m.G0
	f = a7 - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(o+271820) < 547580 {
		goto a
	}
	if o < 0 {
		goto D
	}
	if o != 275760 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar == 9 {
		goto E
	}
	if ar < 10 {
		goto a
	}
c:
	as = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 755, as)
	a = m.M
	c = m.StepsLeft
	j = as
g:
	m.G0 = f + 16
	if j != 0 {
		goto F
	}
G:
	g = base.B2i32(j != 0)
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = b + 256
	m.StepsLeft = c
	return g
h:
	O = aT
	goto i
j:
	e = float64(0)
	bA = *(*float64)(unsafe.Add(a, uint32(b)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = base.F64_sub(e, bA)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_sub(e, bB)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = base.F64_sub(e, bC)
	bD = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_sub(e, bD)
	bE = *(*float64)(unsafe.Add(a, uint32(b)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = base.F64_sub(e, bE)
	bF = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(e, bF)
	bG = *(*float64)(unsafe.Add(a, uint32(b)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = base.F64_sub(e, bG)
	bH = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_sub(e, bH)
	bI = *(*float64)(unsafe.Add(a, uint32(b)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_sub(e, bI)
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_sub(e, bJ)
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	g = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m.StepsLeft = c - 1
	aX = Fn6542(m, l0, P+8, b+72)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	if l1 != 0 {
		goto H
	}
	Q = 8531878
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if R != 0 {
		goto J
	}
K:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = l0 + 12
	au = aY
	goto e
H:
	Q = 8430072
	goto I
J:
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	goto K
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = k + 1
	a2 = base.B2i32(B < k)
	if w|a2 != 0 {
		goto f
	}
	if B < k {
		goto L
	}
	az = B
M:
	if w != 0 {
		goto N
	}
	aA = az
O:
	l = x - 1000000000
	C = aA
	goto n
L:
	az = 0
	goto M
N:
	aA = 1
	goto O
o:
	X = l - 1000000000
	goto p
q:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, 0, 1)
	a = m.M
	c = m.StepsLeft
	g = y
	goto b
r:
	ad = n + 1000
	goto s
t:
	af = ae + 1000
	goto u
v:
	ah = ag + 1000
	goto w
x:
	aj = ai + 60
	goto y
z:
	al = ak + 60
	goto A
B:
	an = am + 24
	goto C
a:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	bf = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25540488, 8637760, f)
	a = m.M
	c = m.StepsLeft
	if i == A {
		j = A
		goto g
	}
	bt = int64(*(*int32)(unsafe.Add(a, uint32(d)+32)))
	bu = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(bg|(bh<<8|bi<<12)) | -541165879296
	aN = bt | (bx<<36 | by<<42 | bw<<30 | bv<<20 | bu<<10)
	aP = base.F64_reinterpret_i64(aN)
	if base.F64_ne(aP, aP) != 0 {
		goto P
	}
	aO = aN
Q:
	*(*int64)(unsafe.Add(a, uint32(i+24))) = aO
	bz = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(i+32))) = bz
	j = i
	goto g
D:
	if o != -271821 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(z == 4)&base.B2i32(ao == 19) == 0 {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bd != 0 {
		goto a
	}
	goto c
R:
	ap = 4
	if z == ap {
		goto S
	}
	aq = base.B2i32(ap < z)
T:
	if aq != 0 {
		goto a
	}
	goto c
S:
	aq = base.B2i32(19 < ao)
	goto T
E:
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= be {
		goto c
	}
	goto a
P:
	aO = 9221120237041090560
	goto Q
F:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bj-16))) = base.I64_extend_i32_u(j) | -498216206336
	goto G
}
func Fn8092(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, aQ, b, s, aR, I, t, u, J, f, K, v, w, L, aS, N int32
	var aT, O, aU, P, aV, Q, R, S, n, aW, aX, aY, aZ, a0, a1, T int32
	var a2, a3, a4, a5, o, a6, U, a7, a8, V, W, a9, ba, bb, g, X int32
	var bc, j, bd, be, bf, bg, bh, x, bi, bj, bk, bl, Y, e, p, bm int32
	var bn, bo, bp, Z, k, bq, aa, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, y, z, A, B, bB, ab, ac, ad, bC, bD, ae, af, ag, ah, ai int32
	var aj, bE, C, ak, bF, al, am, an, ao, ap, D, bG, aq, q, bH, E int32
	var ar, h, as, bI, at, bJ, au, bK, bL, bM, bN, bO, bP, av, bQ, bR int32
	var bS, bT, d, aw, F, ax, ay, az, bU, bV, bW, bX, aA, aB, bY, aC int32
	var aD, bZ, b0, b1, b2, l, b3, aE, aF, b4, aG, b5, b6, b7, i, b8 int32
	var aH, aI, aJ, b9, aK, aL, G, ca, cb int32
	var r, cc, aM, aN, cd, ce, cf, aO, cg, aP, ch int64
	_ = bd
	H = 0
	aQ = m.G0
	b = aQ - 176
	m.G0 = b
	s = 255
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = 8
	t = *(*int32)(unsafe.Add(a, uint32(aR-I)))
	u = *(*int32)(unsafe.Add(a, uint32(t+16)))
	J = u & s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	f = u >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	K = int32(uint32(u)>>(uint(I)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	r = *(*int64)(unsafe.Add(a, uint32(t+24)))
	v = base.I32_wrap_i64(r)
	w = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v & w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = int32(uint32(v)>>10) & w
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = int32(uint32(v)>>20) & w
	L = 63
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.I32_wrap_i64(int64(uint64(r)>>30)) & L
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = base.I32_wrap_i64(int64(uint64(r)>>36)) & L
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = base.I32_wrap_i64(int64(uint64(r)>>42)) & 31
	cc = *(*int64)(unsafe.Add(a, uint32(t+32)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	N = 11
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT == H {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(O)))
	aN = aM & -4294967296
	if aN == -523986010112 {
		y = N
		z = 1
		A = s
		B = 3
		goto g
	}
	if aN != -498216206336 {
		goto r
	}
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	R = base.I32_wrap_i64(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	if R == 0 {
		aK = S
		aL = Q
		goto i
	}
	n = b + 152
	m.StepsLeft = c - 1
	aW = Fn8052(m, l0, n, b+72)
	a = m.M
	c = m.StepsLeft
	if aW == 0 {
		goto s
	}
	aZ = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aZ)
	m.StepsLeft = c - 1
	a0 = Fn8053(m, l0, n, b+71)
	a = m.M
	c = m.StepsLeft
	if a0 == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	a1 = Fn8050(m, l0, n, b+76)
	a = m.M
	c = m.StepsLeft
	if a1 == 0 {
		goto j
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	a5 = Fn8046(m, l0, n, a4+1688, b+36)
	a = m.M
	c = m.StepsLeft
	if a5 != 0 {
		goto t
	}
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
d:
	G = 0
k:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	m.G0 = b + 176
	m.StepsLeft = c
	return G
i:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	goto d
a:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = m.G0
	d = bT - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25954168
	aw = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+120)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 3
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 137438953473
	F = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 | ax
	m.StepsLeft = c - 1
	Fn8295(m, d+aw, b+28)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bU == ax {
		goto v
	}
	bW = 84
	*(*uint16)(unsafe.Add(a, uint32(az+ay<<1))) = uint16(bW)
w:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bX + 1
	aA = d + 8
	m.StepsLeft = c - 1
	Fn8296(m, aA, b+40, A)
	a = m.M
	c = m.StepsLeft
	aB = 0
	ch = *(*int64)(unsafe.Add(a, uint32(b+96)))
	m.StepsLeft = c - 1
	bY = Fn8299(m, aA, ch, bS)
	a = m.M
	c = m.StepsLeft
	if bY == aB {
		i = aB
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aC == aD {
		goto x
	}
	if 1073741823 <= uint32(aC-aD) {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if b5 == 1 {
		goto z
	}
	m.StepsLeft = c - 1
	b7 = Fn5138(m, d+8, aG, 0)
	a = m.M
	c = m.StepsLeft
	i = b7
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	switch b8 - 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
f:
	m.G0 = d + 128
	if i == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b9-16))) = base.I64_extend_i32_u(i) | -489626271744
	G = 1
	goto k
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	goto d
g:
	m.StepsLeft = c - 1
	Fn8026(m, b+144, b+120, z, y, B)
	a = m.M
	c = m.StepsLeft
	cd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	bB = base.I32_rem_s(f, int32(100))
	if bB != 0 {
		goto C
	}
	ab = 15
D:
	if ab&f != 0 {
		goto E
	}
	ac = 25534708
F:
	ad = 4
	bC = *(*int32)(unsafe.Add(a, uint32(K<<2+ac-ad)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ae = f - 1969
	af = base.I32_div_s(ae, ad)
	ag = f - 1601
	ah = 400
	ai = base.I32_div_s(ag, ah)
	aj = f - 1901
	bE = base.I32_div_s(aj, int32(-100))
	C = 31
	ak = 100
	bF = base.I32_rem_s(aj, ak)
	al = 2
	aO = 86400000
	cg = base.I64_div_u_s(base.I64_extend_i32_s(bC+(bD+(af+(ai+(J+f*365)+bE)+(ag-ai*ah)>>(uint(C)%32)+int32(uint32(bF)>>(uint(C)%32))+(ae-af<<(uint(al)%32))>>(uint(C)%32)))-719051)*aO+46387767571200000, aO)
	am = 3
	an = base.I32_wrap_i64(cg)<<(uint(al)%32) | am
	ao = 146097
	ap = base.I32_div_u_s(an, ao)
	aP = base.I64_extend_i32_u(an-ap*ao|am) * 2939745
	D = base.I32_wrap_i64(aP)
	bG = base.B2i32(3598247879 < uint32(D))
	aq = ap*ak + base.I32_wrap_i64(int64(uint64(aP)>>32)) + bG
	q = aq - 1468000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	bH = base.I32_div_u_s(D, int32(11758980))
	E = bH*2141 + 132377
	if 3598247879 < uint32(D) {
		goto G
	}
	ar = 1
H:
	h = int32(uint32(E)>>16) + ar
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	as = E & 65535
	bI = base.I32_div_u_s(as, int32(2141))
	at = bI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	if uint32(aq-1196180) < 547580 {
		goto a
	}
	if q < 0 {
		goto I
	}
	if q != 275760 {
		goto c
	}
	if h == 9 {
		goto J
	}
	if h < 10 {
		goto a
	}
c:
	av = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, av, 1)
	a = m.M
	c = m.StepsLeft
	G = av
	goto k
q:
	y = N
	z = 1
	A = s
	B = 3
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	aU = Fn6542(m, l0, O, b+28)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if P != 0 {
		goto K
	}
L:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 144
	aK = aV
	aL = l0 + 12
	goto i
K:
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto L
s:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	goto d
l:
	e = b + 28
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	switch Y - 1 {
	case 0, 1, 2, 3, 4, 5:
		goto M
	case 6:
		goto N
	case 7:
		goto m
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	default:
	}
	Z = 255
	k = p & Z
	if k == Z {
		goto R
	}
	if k == 0 {
		goto m
	}
	aa = p & 255
	if uint32(aa) <= 3 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	if uint32(aa) <= 6 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 11
	bt = *(*int32)(unsafe.Add(a, uint32((0-k)<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bt
b:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = bw
	z = bv
	A = bx
	B = bA
	goto g
U:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	Y = 0
	goto l
n:
	W = 0
	m.StepsLeft = c - 1
	a9 = Fn8047(m, l0, V, W, b - -64)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if a9 == W {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = 1
	bc = m.G0
	j = bc - 16
	m.G0 = j
	if g == 0 {
		x = X
		goto o
	}
	bd = 4
	be = *(*int32)(unsafe.Add(a, _consts[56]))
	if be <= g {
		goto V
	}
W:
	if 12 <= uint32(g) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bh
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, j)
	a = m.M
	c = m.StepsLeft
	x = 0
o:
	m.G0 = j + 16
	if x == 0 {
		goto h
	}
	if g != 6 {
		Y = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8422299
	*(*int32)(unsafe.Add(a, uint32(b))) = 8452592
	m.StepsLeft = c - 1
	Fn11038(m, l0, 723, b, 1)
	a = m.M
	c = m.StepsLeft
	goto h
t:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 0 {
		goto U
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a6&16 != 0 {
		V = o
		goto n
	}
	m.StepsLeft = c - 1
	U = Fn5955(m, o, l0)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		V = U
		goto n
	}
	goto u
X:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bf = *(*int32)(unsafe.Add(a, _consts[59]))
	if g <= bf {
		x = X
		goto o
	}
	goto W
m:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967304
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bu)
	goto b
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967307
	bp = 9
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bp)
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967306
	bo = 6
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bo)
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967305
	bn = 3
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bn)
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967303
	bm = 254
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bm)
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967307
	bq = 255
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bq)
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 9
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	br = *(*int32)(unsafe.Add(a, uint32((3-k)<<2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = br
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	bs = *(*int32)(unsafe.Add(a, uint32((6-k)<<2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	goto b
C:
	ab = 3
	goto D
E:
	ac = 25534656
	goto F
G:
	ar = -11
	goto H
I:
	if q != -271821 {
		goto c
	}
	bJ = base.B2i32(h == 4)
	if bJ&base.B2i32(at == 19) == 0 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bP != 0 {
		goto a
	}
	goto c
Y:
	if h == 4 {
		goto Z
	}
	au = base.B2i32(4 < h)
aa:
	if au != 0 {
		goto a
	}
	goto c
Z:
	au = base.B2i32(40678 < uint32(as))
	goto aa
J:
	if 27833 <= uint32(E&65535) {
		goto c
	}
	goto a
v:
	bV = 84
	*(*uint8)(unsafe.Add(a, uint32(ay+az))) = uint8(bV)
	goto w
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+448))
	i = b2
	goto e
y:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = b3 + aE
	aF = 0
	m.StepsLeft = c - 1
	Fn1069(m, l, 129, aF)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = b4 - aE
	i = aF
	goto e
z:
	m.StepsLeft = c - 1
	b6 = Fn5137(m, d+8, aG, 0)
	a = m.M
	c = m.StepsLeft
	i = b6
	goto e
p:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto f
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aI == F {
		goto f
	}
	aJ = aI
	goto p
A:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aH != F {
		aJ = aH
		goto p
	}
	goto f
	goto f
}
func Fn8636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bp, o, bq, c, j, H, br, ay, I, ac, J, bs, az, K, ad int32
	var L, bt, ae, N, af, O, bu, aA, aB, s, t, y, bv, P, ag, bw int32
	var aC, aD, aE, aF, ah, aG, ai, u, v, Q, aH, bx, aI, aJ, aj, ak int32
	var R, aK, by, h, d, z, k, S, bz, aL, bA, aM, bB, aN, bC, aO int32
	var aP, aQ, aR, aS, bD, bE, bF, T, al, aT, U, bG, bH, A, V, aU int32
	var am, aV, aW, bI, bJ, aX, e, f, aY, aZ, l, a0, B, W, X, a1 int32
	var p, an, a2, bK, a3, w, C, i, D, bL, bM, a4, ao, bN, bO, ap int32
	var a5, Y, a6, a7, aq, a8, a9, ar, ba, as, at, au, bb, bP, bQ, Z int32
	var bc, bd, be, bR, bS, aa, bf, n, av, bg, q, aw, bh, bi, bj, bk int32
	var bT, bl, E, F, x, G, ab, bm, bn, bo, bU, bV, ax, g int32
	r = 0
	bp = m.G0
	o = bp - 208
	m.G0 = o
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r < bq {
		g = r
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		g = r
		goto a
	}
	switch l1 - 45 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto o
	case 19:
		goto p
	default:
	}
	if l1 == 95 {
		goto h
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 0
	if base.B2i32(j&3 == H)|base.B2i32(c == H) == H {
		goto q
	}
	s = j
	t = c
	y = base.B2i32(c != H)
d:
	if y == 0 {
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(64 == bv)|base.B2i32(uint32(t) < 4) == 0 {
		goto r
	}
	aG = s
	ai = t
s:
	if ai == 0 {
		goto i
	}
	u = aG
	v = ai
c:
	Q = u
	aH = v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 64 == bx {
		goto u
	}
	aI = 1
	aJ = aH - aI
	if aJ != 0 {
		Q = Q + aI
		aH = aJ
		goto t
	}
i:
	aj = 0
v:
	if j == 0 {
		g = r
		goto a
	}
	if aj != 0 {
		goto w
	}
	ak = -1
x:
	if ak == -1 {
		g = r
		goto a
	}
	R = ak + 1
	aK = c - R
	if aK != 0 {
		goto y
	}
	e = 0
	f = R
b:
	g = e + f
a:
	m.G0 = o + 208
	m.StepsLeft = b
	return g
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto z
	}
	bf = 0
	n = c
	av = aY
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 0
	if n == bg {
		E = 1
		F = bg
		x = -1
		goto e
	}
	q = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q+av))))
	if base.B2i32(uint32(aw-45) < 2)|base.B2i32(aw == 64)|base.B2i32(aw == 95) != 0 {
		goto C
	}
	bh = 1
	bi = q + bh
	if n != bi {
		q = bi
		goto B
	}
	E = bh
	F = n
	x = -1
e:
	G = bf + F
	if 179 < uint32(G) {
		goto j
	}
	if E != 0 {
		g = G
		goto a
	}
	ab = x + av
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bn = bm - 46
	if base.B2i32(bn == 0)|base.B2i32(bn == 18) != 0 {
		g = G
		goto a
	}
	bo = n - x
	if base.B2i32(bm != 45)|base.B2i32(uint32(bo) < 3) != 0 {
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	switch bU - 84 {
	case 0, 1, 4, 32, 33, 36:
		goto D
	default:
	}
g:
	ax = 1
	bf = G + ax
	n = bo - ax
	av = ab + ax
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = r
	goto a
l:
	if l2 == 0 {
		goto E
	}
	aQ = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aS = aR - 46
	if base.B2i32(aS == aQ)|base.B2i32(aS == 18) != 0 {
		e = aQ
		f = d
		goto b
	}
	if l3 != 0 {
		goto F
	}
	T = aR
G:
	if uint32((T-97)&255) < 26 {
		goto H
	}
	al = T
I:
	if al&254 == 44 {
		goto J
	}
	aT = al
K:
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aT)
	U = 1
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32, int32, int32))(m, l2, o+16, U)
	a = m.M
	b = m.StepsLeft
	if h == U {
		e = U
		f = d
		goto b
	}
	A = U
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	aU = V - 46
	if base.B2i32(aU == 0)|base.B2i32(aU == 18) != 0 {
		e = A
		f = d
		goto b
	}
	if A == 179 {
		goto k
	}
	if uint32((V-97)&255) < 26 {
		goto M
	}
	am = V
N:
	if am&254 == 44 {
		goto O
	}
	aV = am
P:
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aV)
	aW = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	m.StepsLeft = b - 1
	m.T0[bJ].(func(*base.Module, int32, int32, int32))(m, l2, o+16, aW)
	a = m.M
	b = m.StepsLeft
	aX = A + aW
	if h != aX {
		A = aX
		goto L
	}
	e = h
	f = d
	goto b
p:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = c
	d = r
	z = by
	goto l
q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if br == 64 {
		goto Q
	}
	ay = 1
	I = c - ay
	ac = 0
	J = j + ay
	if base.B2i32(J&3 == ac)|base.B2i32(I == ac) != 0 {
		s = J
		t = I
		y = base.B2i32(I != ac)
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bs == 64 {
		u = J
		v = I
		goto c
	}
	az = 2
	K = c - az
	ad = 0
	L = j + az
	if base.B2i32(L&3 == ad)|base.B2i32(K == ad) != 0 {
		s = L
		t = K
		y = base.B2i32(K != ad)
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bt == 64 {
		u = L
		v = K
		goto c
	}
	ae = 3
	N = c - ae
	af = 0
	O = j + ae
	if base.B2i32(O&ae == af)|base.B2i32(N == af) != 0 {
		s = O
		t = N
		y = base.B2i32(N != af)
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bu == 64 {
		u = O
		v = N
		goto c
	}
	aA = 4
	aB = c - aA
	s = j + aA
	t = aB
	y = base.B2i32(aB != 0)
	goto d
Q:
	u = j
	v = c
	goto c
r:
	P = s
	ag = t
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = bw ^ 1077952576
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		u = P
		v = ag
		goto c
	}
	aE = 4
	aF = P + aE
	ah = ag - aE
	if 3 < uint32(ah) {
		P = aF
		ag = ah
		goto R
	}
	aG = aF
	ai = ah
	goto s
u:
	aj = Q
	goto v
w:
	ak = aj - j
	goto x
y:
	h = aK
	d = R
	z = j + R
	goto l
E:
	k = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = k + z
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aL = bz - 46
	if base.B2i32(aL == 0)|base.B2i32(aL == 18) != 0 {
		e = k
		f = d
		goto b
	}
	if k == h-1 {
		goto T
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	aM = bA - 46
	if base.B2i32(aM == 0)|base.B2i32(aM == 18) != 0 {
		goto U
	}
	if k == h-2 {
		goto V
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	aN = bB - 46
	if base.B2i32(aN == 0)|base.B2i32(aN == 18) != 0 {
		goto W
	}
	if k == h-3 {
		goto X
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	aO = bC - 46
	if base.B2i32(aO == 0)|base.B2i32(aO == 18) != 0 {
		goto Y
	}
	if k == 176 {
		goto k
	}
	aP = k + 4
	if h != aP {
		k = aP
		goto S
	}
	e = h
	f = d
	goto b
Y:
	e = k + 3
	f = d
	goto b
W:
	e = k + 2
	f = d
	goto b
U:
	e = k + 1
	f = d
	goto b
T:
	e = h
	f = d
	goto b
V:
	e = h
	f = d
	goto b
X:
	e = h
	f = d
	goto b
F:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32, int32))(m, l2, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = bF
	goto G
H:
	al = T - 32
	goto I
J:
	aT = 95
	goto K
M:
	am = V - 32
	goto N
O:
	aV = 95
	goto P
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = 0
	goto a
z:
	aZ = l3
	l = c
	a0 = r
	B = aY
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	X = -1
	a1 = 0
	if l == a1 {
		w = X
		C = W
		i = a1
		goto f
	}
	p = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p+B))))
	if base.B2i32(uint32(an-45) < 2)|base.B2i32(an == 64)|base.B2i32(an == 95) != 0 {
		goto ab
	}
	a2 = p + 1
	if l != a2 {
		p = a2
		goto aa
	}
	w = X
	C = W
	i = l
f:
	D = a0 + i
	if 180 <= uint32(D) {
		goto j
	}
	if aZ&1 != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	a4 = 179
	if a4 <= i {
		goto ae
	}
	ao = i
af:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	m.StepsLeft = b - 1
	ap = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, ao, ao, o+16, 179, o+12)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto m
	}
	a5 = 0
	if i != 1 {
		goto ag
	}
	at = a5
ah:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+B))))
	if uint32((au-97)&255) < 26 {
		goto ai
	}
	bb = au
aj:
	*(*uint8)(unsafe.Add(a, uint32(at+ap))) = uint8(bb)
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32, int32, int32))(m, l2, ap, i)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		g = D
		goto a
	}
	Z = w + B
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bd = bc - 46
	if base.B2i32(bd == 0)|base.B2i32(bd == 18) != 0 {
		g = D
		goto a
	}
	be = l - w
	if base.B2i32(bc != 45)|base.B2i32(uint32(be) < 3) != 0 {
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	switch bR - 84 {
	case 0, 1, 4, 32, 33, 36:
		goto ak
	default:
	}
n:
	aa = 1
	aZ = aa
	l = be - aa
	a0 = D + aa
	B = Z + aa
	goto Z
ab:
	if p == l {
		w = X
		C = W
		i = l
		goto f
	}
	if p == -1 {
		w = X
		C = W
		i = l
		goto f
	}
	bK = base.B2i32(l-1 == p)
	if l-1 == p {
		goto al
	}
	a3 = p
am:
	w = p
	C = bK
	i = a3
	goto f
al:
	a3 = l
	goto am
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32, int32, int32))(m, l2, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	ao = a4
	goto af
ag:
	Y = a5
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = Y + ap
	a7 = Y + B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((aq-97)&255) < 26 {
		goto ao
	}
	a8 = aq
ap:
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a8)
	a9 = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a9))))
	if uint32((ar-97)&255) < 26 {
		goto aq
	}
	ba = ar
ar:
	*(*uint8)(unsafe.Add(a, uint32(a6+a9))) = uint8(ba)
	as = Y + 2
	if i&-2 != as {
		Y = as
		goto an
	}
	if i&1 == 0 {
		goto m
	}
	at = as
	goto ah
ao:
	a8 = aq - 32
	goto ap
aq:
	ba = ar - 32
	goto ar
ai:
	bb = au - 32
	goto aj
ak:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if bS == 45 {
		g = D
		goto a
	}
	goto n
C:
	bj = 1
	if q == n {
		E = bj
		F = n
		x = -1
		goto e
	}
	bk = -1
	if q == bk {
		E = bj
		F = n
		x = bk
		goto e
	}
	bT = base.B2i32(n-1 == q)
	if n-1 == q {
		goto as
	}
	bl = q
at:
	E = bT
	F = bl
	x = q
	goto e
as:
	bl = n
	goto at
D:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if bV == 45 {
		g = G
		goto a
	}
	goto g
	goto g
}
func Fn8732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, cd, z, ce, cf, cg, ay, ch, c, az, aA, ci, ad, ae, cj, aB int32
	var aC, aD, g, j, ck, aE, cl, cm, cn, D, aF, co, aG, af, aH, cp int32
	var t, E, k, aI, ag, F, aJ, G, H, cq, aK, aL, cr, cs, ct, cu int32
	var aM, cv, aN, cw, aO, aP, cx, aQ, aR, cy, cz, aS, cA, ah, cB, I int32
	var aT, A, aU, aV, cC, u, J, l, aW, aX, K, cD, aY, aZ, cE, cF int32
	var cG, cH, a0, cI, cJ, cK, a1, cL, ai, cM, cN, cO, cP, cQ, f, cR int32
	var cS, cT, aj, cU, cV, a2, cW, cX, cY, cZ, a3, a4, c0, c1, ak, c2 int32
	var c3, a5, c4, d, a6, a7, c5, al, am, c6, a8, a9, ba, h, n, bb int32
	var c7, bc, c8, c9, da, L, db, bd, be, bf, an, bg, dc, v, N, o int32
	var bh, ao, O, bi, P, Q, dd, bj, bk, de, df, dg, dh, bl, di, bm int32
	var dj, bn, bo, dk, bp, bq, dl, dm, br, dn, ap, do, R, bs, B, bt int32
	var bu, dp, w, S, p, bv, bw, T, dq, bx, by, dr, ds, dt, du, bz int32
	var dv, dw, dx, bA, dy, aq, dz, dA, dB, bB, dC, e, bC, bD, dD, ar int32
	var as, dE, bE, bF, bG, i, q, dF, bH, dG, dH, dI, U, dJ, bI, bJ int32
	var bK, bL, bM, dK, bN, at, bO, bP, bQ, bR, au, bS, dL, x, V, r int32
	var bT, av, W, bU, X, Y, dM, bV, bW, dN, dO, dP, dQ, bX, dR, bY int32
	var dS, bZ, b0, dT, b1, b2, dU, dV, b3, dW, aw, dX, Z, b4, C, b5 int32
	var b6, dY, y, aa, s, b7, b8, ab, dZ, b9, ca, d0, d1, d2, d3, cb int32
	var d4, d5, d6, cc, d7, ax, d8, d9, ea int32
	_, _, _, _, _, _, _ = cB, cM, c2, do, dz, dX, d8
	ac = 0
	cd = m.G0
	z = cd - 16
	m.G0 = z
	ce = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac < ce {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cf|cg != 0 {
		goto a
	}
	switch l1 - 28672 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if l1 == 8192 {
		goto G
	}
	if uint32(l1) <= 75 {
		goto H
	}
	if uint32(l1-4096) <= 26 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = z + 16
	m.StepsLeft = b
	return l0
E:
	m.StepsLeft = b - 1
	bB = Fn8719(m, 2, l3)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dC {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn8691(m, l0)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = 2
	dD = base.I32_div_s(bC, bD)
	if bC < bD {
		goto v
	}
	ar = -1
	as = ac
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bE = dE + as<<3
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if bF < bG {
		goto K
	}
	C = ar
L:
	b5 = as + 1
	if b5 != dD {
		ar = C
		as = b5
		goto J
	}
	if C < 0 {
		goto v
	}
	b6 = 0
	dY = m.G0
	y = dY - 16
	m.G0 = y
	if b6 < C {
		goto M
	}
	aa = b6
N:
	if 1114111 <= aa {
		goto O
	}
	s = aa
P:
	b7 = 1114111
	if uint32(aa) < uint32(b7) {
		goto Q
	}
	if s != b7 {
		goto e
	}
	m.StepsLeft = b - 1
	d8 = Fn8669(m, e, s)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = y + 16
v:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if d9&1 == 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ea {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
F:
	m.StepsLeft = b - 1
	a5 = Fn8719(m, 2, l3)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < c4 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn8691(m, l0)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = 2
	c5 = base.I32_div_s(a6, a7)
	if a6 < a7 {
		goto w
	}
	al = 0
	am = -1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	a8 = c6 + al<<3
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if a9 < ba {
		goto S
	}
	B = am
T:
	bt = al + 1
	if bt != c5 {
		al = bt
		am = B
		goto R
	}
	if B < 0 {
		goto w
	}
	bu = 0
	dp = m.G0
	w = dp - 16
	m.G0 = w
	if bu < B {
		goto U
	}
	S = bu
V:
	if 1114111 <= S {
		goto W
	}
	p = S
X:
	bv = 1114111
	if uint32(S) < uint32(bv) {
		goto Y
	}
	if p != bv {
		goto f
	}
	m.StepsLeft = b - 1
	dz = Fn8669(m, d, p)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = w + 16
w:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if dA&1 == 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
G:
	m.StepsLeft = b - 1
	ay = Fn8719(m, 1, l3)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ch {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn8691(m, l0)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = 2
	ci = base.I32_div_s(az, aA)
	if az < aA {
		goto x
	}
	ad = -1
	ae = ac
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aB = cj + ae<<3
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if aC < aD {
		goto aa
	}
	A = ad
ab:
	aU = ae + 1
	if aU != ci {
		ad = A
		ae = aU
		goto Z
	}
	if A < 0 {
		goto x
	}
	aV = 0
	cC = m.G0
	u = cC - 16
	m.G0 = u
	if aV < A {
		goto ac
	}
	J = aV
ad:
	if 1114111 <= J {
		goto ae
	}
	l = J
af:
	aW = 1114111
	if uint32(J) < uint32(aW) {
		goto ag
	}
	if l != aW {
		goto g
	}
	m.StepsLeft = b - 1
	cM = Fn8669(m, c, l)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = u + 16
x:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cN&1 == 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cO {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
aa:
	g = aC
	j = ad
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= 55295 {
		goto ai
	}
	if uint32(g) <= 65535 {
		goto aj
	}
	if 1114111 < uint32(g) {
		D = 4756
		goto r
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[65]))))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+cm<<1)+uint32(_consts[66]))))
	D = g&31 + cn<<2
r:
	aF = 1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(aF)%32))+uint32(_consts[66]))))
	if int32(uint32(l2)>>(uint(co)%32))&aF != 0 {
		goto ak
	}
	if j < 0 {
		I = j
		goto y
	}
	af = g - 1
	aH = 0
	cp = m.G0
	t = cp - 16
	m.G0 = t
	if aH < j {
		goto al
	}
	E = aH
am:
	if 1114111 <= E {
		goto an
	}
	k = E
ao:
	aI = 0
	if aI < af {
		goto ap
	}
	ag = aI
aq:
	if 1114111 <= ag {
		goto ar
	}
	F = ag
as:
	if uint32(E) < uint32(F) {
		goto at
	}
	if k != F {
		goto h
	}
	m.StepsLeft = b - 1
	cB = Fn8669(m, c, k)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = t + 16
	I = -1
y:
	aT = g + 1
	if aD != aT {
		g = aT
		j = I
		goto ah
	}
	A = I
	goto ab
ai:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[66]))))
	D = g&31 + ck<<2
	goto r
aj:
	if uint32(g) < 56320 {
		goto au
	}
	aE = 0
av:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+aE)+uint32(_consts[66]))))
	D = g&31 + cl<<2
	goto r
au:
	aE = 640
	goto av
ak:
	if j < 0 {
		goto aw
	}
	aG = j
ax:
	I = aG
	goto y
aw:
	aG = g
	goto ax
al:
	E = j
	goto am
an:
	k = 1114111
	goto ao
ap:
	ag = af
	goto aq
ar:
	F = 1114111
	goto as
at:
	aJ = 1
	G = F + aJ
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H&aJ == 0 {
		goto i
	}
	if H != 1 {
		goto ay
	}
	aL = -2
az:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cr|cs != 0 {
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ct&1 != 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = cu + H<<2
	if k == aL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM-4))) = k
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af <= 1114110 {
		goto aB
	}
	m.StepsLeft = b - 1
	cz = Fn8667(m, c, aN+1)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS + 1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cA+aS<<2))) = 1114112
b:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ah == 0 {
		goto h
	}
	if ah != 25542640 {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	m.StepsLeft = b - 1
	Fn8668(m, c, t+4, 2)
	a = m.M
	b = m.StepsLeft
	goto h
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(cq+H<<2-8)))
	if k < aK {
		goto i
	}
	aL = aK
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(aM-8))) = G
	if G != 1114112 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cv - 1
	goto b
aB:
	m.StepsLeft = b - 1
	cw = Fn8667(m, c, aN+2)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO + aP
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = 2
	*(*int32)(unsafe.Add(a, uint32(cx+aO<<(uint(aQ)%32)))) = G
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR + aP
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cy+aR<<(uint(aQ)%32)))) = 1114112
	goto b
aC:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aD
ac:
	J = A
	goto ad
ae:
	l = 1114111
	goto af
ag:
	aX = 1114112
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K&1 == 0 {
		goto j
	}
	if K != 1 {
		goto aE
	}
	aZ = -2
aF:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cE|cF != 0 {
		goto j
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cG&1 != 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = cH + K<<2
	if l == aZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a0-4))) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	cK = Fn8667(m, c, cJ+1)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1 + 1
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cL+a1<<2))) = 1114112
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ai == 0 {
		goto g
	}
	if ai != 25542640 {
		goto aH
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	m.StepsLeft = b - 1
	Fn8668(m, c, u+4, 2)
	a = m.M
	b = m.StepsLeft
	goto g
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(cD+K<<2-8)))
	if l < aY {
		goto j
	}
	aZ = aY
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(a0-8))) = aX
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cI - 1
	goto z
aH:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aI
H:
	if !(uint32(l2) <= 1) {
		m.StepsLeft = b - 1
		c2 = Fn8691(m, l0)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	m.StepsLeft = b - 1
	cP = Fn8721(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cQ {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn8670(m, l0, cP, 1)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if cR|cS != 0 {
		goto k
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if cT&1 != 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cU == 0 {
		goto aJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	cY = Fn8667(m, f, cX+1)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = cZ << 2
	if a3 != 0 {
		goto aK
	}
aL:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c1 + 1
aM:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ak == 0 {
		goto k
	}
	if ak != 25542640 {
		goto aN
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
k:
	m.StepsLeft = b - 1
	Fn8697(m, f)
	a = m.M
	b = m.StepsLeft
	goto a
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = cV<<2 - 4
	if a2 != 0 {
		goto aP
	}
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cW - 1
	goto aM
aP:
	base.MemoryCopy(m, aj, aj+4, a2)
	goto aQ
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, a4+4, a4, a3)
	goto aL
aN:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto aO
I:
	m.StepsLeft = b - 1
	c3 = Fn8718(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l1
	m.StepsLeft = b - 1
	Fn8731(m, l0, 4842, z+8, c3, l3)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	h = a9
	n = am
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 11 < uint32(l2) {
		goto s
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[67]))))
	if uint32(h) <= 55295 {
		goto aS
	}
	if uint32(h) <= 65535 {
		goto aT
	}
	if 1114111 < uint32(h) {
		L = 6052
		goto t
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[62]))))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+c9<<1)+uint32(_consts[61]))))
	L = h&31 + da<<2
t:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[61]))))
	bd = *(*int32)(unsafe.Add(a, uint32(db<<2)+uint32(_consts[68])))
	be = int32(uint32(bd) >> 26)
	if base.B2i32(4294967289 < uint32(l2-10)) == 0 {
		goto aU
	}
	if base.B2i32(bb&be == 0)|base.B2i32(3221225471 < uint32(bd)) != 0 {
		goto s
	}
aV:
	if n < 0 {
		goto aW
	}
	bf = n
aX:
	R = bf
A:
	bs = h + 1
	if ba != bs {
		h = bs
		n = R
		goto aR
	}
	B = R
	goto T
s:
	if n < 0 {
		R = n
		goto A
	}
	an = h - 1
	bg = 0
	dc = m.G0
	v = dc - 16
	m.G0 = v
	if bg < n {
		goto aY
	}
	N = bg
aZ:
	if 1114111 <= N {
		goto a0
	}
	o = N
a1:
	bh = 0
	if bh < an {
		goto a2
	}
	ao = bh
a3:
	if 1114111 <= ao {
		goto a4
	}
	O = ao
a5:
	if uint32(N) < uint32(O) {
		goto a6
	}
	if o != O {
		goto l
	}
	m.StepsLeft = b - 1
	do = Fn8669(m, d, o)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = v + 16
	R = -1
	goto A
aS:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[61]))))
	L = h&31 + c7<<2
	goto t
aT:
	if uint32(h) < 56320 {
		goto a7
	}
	bc = 0
a8:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+bc)+uint32(_consts[61]))))
	L = h&31 + c8<<2
	goto t
a7:
	bc = 640
	goto a8
aU:
	if bb == be {
		goto aV
	}
	goto s
aW:
	bf = h
	goto aX
aY:
	N = n
	goto aZ
a0:
	o = 1114111
	goto a1
a2:
	ao = an
	goto a3
a4:
	O = 1114111
	goto a5
a6:
	bi = 1
	P = O + bi
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Q&bi == 0 {
		goto m
	}
	if Q != 1 {
		goto a9
	}
	bk = -2
ba:
	de = *(*int32)(unsafe.Add(a, uint32(d)+24))
	df = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if de|df != 0 {
		goto m
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if dg&1 != 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = dh + Q<<2
	if o == bk {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = o
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if an <= 1114110 {
		goto bc
	}
	m.StepsLeft = b - 1
	dm = Fn8667(m, d, bm+1)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = br + 1
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dn+br<<2))) = 1114112
c:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ap == 0 {
		goto l
	}
	if ap != 25542640 {
		goto bd
	}
be:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	m.StepsLeft = b - 1
	Fn8668(m, d, v+4, 2)
	a = m.M
	b = m.StepsLeft
	goto l
a9:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(dd+Q<<2-8)))
	if o < bj {
		goto m
	}
	bk = bj
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(bl-8))) = P
	if P != 1114112 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = di - 1
	goto c
bc:
	m.StepsLeft = b - 1
	dj = Fn8667(m, d, bm+2)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bn + bo
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = 2
	*(*int32)(unsafe.Add(a, uint32(dk+bn<<(uint(bp)%32)))) = P
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq + bo
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dl+bq<<(uint(bp)%32)))) = 1114112
	goto c
bd:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto be
U:
	S = B
	goto V
W:
	p = 1114111
	goto X
Y:
	bw = 1114112
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T&1 == 0 {
		goto n
	}
	if T != 1 {
		goto bf
	}
	by = -2
bg:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if dr|ds != 0 {
		goto n
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if dt&1 != 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = du + T<<2
	if p == by {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bz-4))) = p
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	dx = Fn8667(m, d, dw+1)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bA + 1
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dy+bA<<2))) = 1114112
B:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aq == 0 {
		goto f
	}
	if aq != 25542640 {
		goto bi
	}
bj:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	m.StepsLeft = b - 1
	Fn8668(m, d, w+4, 2)
	a = m.M
	b = m.StepsLeft
	goto f
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(dq+T<<2-8)))
	if p < bx {
		goto n
	}
	by = bx
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(bz-8))) = bw
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv - 1
	goto B
bi:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto bj
K:
	i = bF
	q = ar
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= 55295 {
		goto bl
	}
	if uint32(i) <= 65535 {
		goto bm
	}
	if 1114111 < uint32(i) {
		U = 6052
		goto u
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[62]))))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+dH<<1)+uint32(_consts[61]))))
	U = i&31 + dI<<2
u:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[61]))))
	bI = *(*int32)(unsafe.Add(a, uint32(dJ<<2)+uint32(_consts[63])))
	bJ = 1023
	bK = bI & bJ
	bL = bI & 4095
	if uint32(bL) <= uint32(bJ) {
		bQ = base.B2i32(bK == l2)
		goto bn
	}
	bM = bK << 1
	if 3072 <= uint32(bL) {
		goto bo
	}
	bN = bM + 25652560
bp:
	if uint32(l2) <= 32767 {
		goto bq
	}
	bP = 0
br:
	bQ = bP
bn:
	if bQ != 0 {
		goto bs
	}
	if q < 0 {
		Z = q
		goto C
	}
	au = i - 1
	bS = 0
	dL = m.G0
	x = dL - 16
	m.G0 = x
	if bS < q {
		goto bt
	}
	V = bS
bu:
	if 1114111 <= V {
		goto bv
	}
	r = V
bw:
	bT = 0
	if bT < au {
		goto bx
	}
	av = bT
by:
	if 1114111 <= av {
		goto bz
	}
	W = av
bA:
	if uint32(V) < uint32(W) {
		goto bB
	}
	if r != W {
		goto o
	}
	m.StepsLeft = b - 1
	dX = Fn8669(m, e, r)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = x + 16
	Z = -1
C:
	b4 = i + 1
	if bG != b4 {
		i = b4
		q = Z
		goto bk
	}
	C = Z
	goto L
bl:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[61]))))
	U = i&31 + dF<<2
	goto u
bm:
	if uint32(i) < 56320 {
		goto bC
	}
	bH = 0
bD:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+bH)+uint32(_consts[61]))))
	U = i&31 + dG<<2
	goto u
bC:
	bH = 640
	goto bD
bo:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+uint32(_consts[64]))))
	bN = dK<<1 + 25652560
	goto bp
bq:
	at = bN
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if uint32(bO) < uint32(l2) {
		at = at + 2
		goto bE
	}
	bP = base.B2i32(l2 == bO&32767)
	goto br
bs:
	if q < 0 {
		goto bF
	}
	bR = q
bG:
	Z = bR
	goto C
bF:
	bR = i
	goto bG
bt:
	V = q
	goto bu
bv:
	r = 1114111
	goto bw
bx:
	av = au
	goto by
bz:
	W = 1114111
	goto bA
bB:
	bU = 1
	X = W + bU
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y&bU == 0 {
		goto p
	}
	if Y != 1 {
		goto bH
	}
	bW = -2
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if dN|dO != 0 {
		goto p
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if dP&1 != 0 {
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = dQ + Y<<2
	if r == bW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX-4))) = r
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if au <= 1114110 {
		goto bK
	}
	m.StepsLeft = b - 1
	dV = Fn8667(m, e, bY+1)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b3 + 1
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(dW+b3<<2))) = 1114112
d:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aw == 0 {
		goto o
	}
	if aw != 25542640 {
		goto bL
	}
bM:
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	m.StepsLeft = b - 1
	Fn8668(m, e, x+4, 2)
	a = m.M
	b = m.StepsLeft
	goto o
bH:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(dM+Y<<2-8)))
	if r < bV {
		goto p
	}
	bW = bV
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(bX-8))) = X
	if X != 1114112 {
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dR - 1
	goto d
bK:
	m.StepsLeft = b - 1
	dS = Fn8667(m, e, bY+2)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bZ + b0
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = 2
	*(*int32)(unsafe.Add(a, uint32(dT+bZ<<(uint(b1)%32)))) = X
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2 + b0
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(dU+b2<<(uint(b1)%32)))) = 1114112
	goto d
bL:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto bM
M:
	aa = C
	goto N
O:
	s = 1114111
	goto P
Q:
	b8 = 1114112
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab&1 == 0 {
		goto q
	}
	if ab != 1 {
		goto bN
	}
	ca = -2
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d0|d1 != 0 {
		goto q
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if d2&1 != 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = d3 + ab<<2
	if s == ca {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cb-4))) = s
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d6 = Fn8667(m, e, d5+1)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cc + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d7+cc<<2))) = 1114112
D:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ax == 0 {
		goto e
	}
	if ax != 25542640 {
		goto bQ
	}
bR:
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	m.StepsLeft = b - 1
	Fn8668(m, e, y+4, 2)
	a = m.M
	b = m.StepsLeft
	goto e
bN:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(dZ+ab<<2-8)))
	if s < b9 {
		goto q
	}
	ca = b9
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(cb-8))) = b8
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d4 - 1
	goto D
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto bR
}
func Fn9329(m *base.Module, l0 int32) int32 {
	return -285019
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cd, k, I, f, g, aQ, aR, ce, cf, aS, ae, aT, aU, cg, aV, aW int32
	var af, ch, e, ag, ci, r, aX, aY, i, J, aZ, a0, cj, a1, ck, h int32
	var cl, ah, a2, K, ai, a3, a4, a5, cm, aj, ak, al, am, c, an, ao int32
	var a6, w, a7, ap, L, aq, cn, a8, a9, ba, ar, bb, x, N, n, co int32
	var y, bc, as, at, z, au, bd, cp, cq, s, be, cr, bf, bg, cs, O int32
	var av, bh, bi, aw, bj, P, bk, ax, Q, A, B, bl, ct, cu, bm, bn int32
	var bo, t, bp, cv, bq, br, cw, R, ay, S, C, bs, bt, T, cx, az int32
	var aA, bu, bv, aB, bw, U, bx, by, bz, D, V, cy, aC, aD, cz, aE int32
	var d, aF, cA, aG, cB, aH, W, bA, cC, bB, o, bC, cD, cE, bD, cF int32
	var cG, aI, cH, X, cI, cJ, bE, E, bF, bG, bH, cK, cL, bI, cM, cN int32
	var cO, bJ, bK, cP, cQ, l, bL, cR, bM, j, cS, cT, cU, p, cV, u int32
	var F, G, aJ, bN, bO, bP, bQ, bR, Y, cW, Z, aK, bS, bT, aL, aa int32
	var ab, bU, ac, cX, bV, cY, bW, cZ, c0, bX, bY, c1, bZ, b0, c2, b1 int32
	var b2, b3, c3, c4, ad, aM, b4, b5, b6, c5, b7, b8, aN, H, q, aO int32
	var b9, ca, aP, cb, v, c6, cc, c7 int32
	_, _ = cg, co
	cd = m.G0
	k = cd - 16
	m.G0 = k
	I = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = g - aQ
	if aR+1 < f {
		goto f
	}
	if f <= aR {
		goto r
	}
	ce = 256
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aS
	ae = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(base.B2i32(aQ != aS)|base.B2i32(cf != ae)|base.B2i32(aT&112 != ae) == ae)|aT&64 != 0 {
		goto f
	}
	aU = k + 4
	cg = base.B2i32(g < f)
	if g < f {
		goto s
	}
	aV = aU
t:
	if g < f {
		goto u
	}
	aW = l0
v:
	af = *(*int32)(unsafe.Add(a, uint32(aW)))
	if af <= 49 {
		goto w
	}
	e = af
x:
	ag = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ag <= 49 {
		goto y
	}
	r = ag
z:
	aX = k + 13
	aY = l0 + 9
	if g < f {
		goto A
	}
	i = aY
B:
	if g < f {
		goto C
	}
	J = aX
D:
	aZ = k + 8
	if g < f {
		goto E
	}
	a0 = aZ
F:
	cj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if g < f {
		goto G
	}
	a1 = I
H:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	h = cj - ck
	cl = m.G0
	ah = cl - 80
	m.G0 = ah
	if h == 0 {
		goto I
	}
	if h <= 49 {
		goto J
	}
	ak = r + h
	if ak < e {
		goto K
	}
	if ak <= e+1 {
		al = ak
		goto g
	}
	d = -1
a:
	m.G0 = ah + 80
	if d != -2147483648 {
		goto L
	}
M:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cA | 16
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
h:
	if aH != 0 {
		goto N
	}
O:
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = bA - cC + 1
	if W <= bB {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bA-o+1 < W {
		goto P
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cQ == 0 {
		goto b
	}
	l = W - bB
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bL|base.B2i32(o != 1) == 0 {
		goto Q
	}
R:
	if l == 0 {
		goto S
	}
	bM = l0 + 9
	j = o + l
	if j <= 1 {
		goto T
	}
	if o <= 49 {
		goto U
	}
	p = o
V:
	if l <= 49 {
		goto W
	}
	u = l
X:
	F = p + 8
	G = u + F
	aJ = 0
	bN = l - u
	bO = 1
	bP = bN + bO
	if bP == bO {
		goto Y
	}
	if uint32(j) <= 49 {
		goto Z
	}
	bZ = j
aa:
	if p == 0 {
		goto ab
	}
	b0 = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(bP<<(uint(b0)%32))+uint32(_consts[69])))
	b1 = 0
	b2 = b1 - bN
	b3 = b2 << (uint(b0) % 32)
	c3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[69])))
	c4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[70])))
	ad = l0 + F
	aM = p + 9
	b4 = b1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	b6 = int32(uint32(int32(uint32(b5)>>(uint(b2)%32))*c4) >> 17)
	if aM+u-1 <= bZ+8 {
		goto ad
	}
ae:
	b7 = 1
	b8 = c2 * (b5 - b6*c3)
	aN = aM - b7
	if 9 < aN {
		ad = ad - b7
		aM = aN
		b4 = b8
		goto ac
	}
	H = b8
	q = aN + u - 1
d:
	if q < 9 {
		v = j
		goto c
	}
	aO = l0 + q
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(H)
	if q == 9 {
		v = j
		goto c
	}
	b9 = bM - 1
	ca = aO - 2
	if uint32(b9) < uint32(ca) {
		goto af
	}
	aP = ca
ag:
	cb = aO + (aP ^ -1)
	if cb == 0 {
		v = j
		goto c
	}
	base.MemoryFill(m, aP+1, int32(0), cb)
	v = j
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = c6
ah:
	*(*int32)(unsafe.Add(a, uint32(I))) = cc - l
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c7 | 1024
	goto b
f:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = cB
	goto h
r:
	m.StepsLeft = b - 1
	Fn9898(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	aV = l0
	goto t
u:
	aW = aU
	goto v
w:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[71]))))
	e = ch
	goto x
y:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[71]))))
	r = ci
	goto z
A:
	i = aX
	goto B
C:
	J = aY
	goto D
E:
	a0 = I
	goto F
G:
	a1 = aZ
	goto H
I:
	if r < e {
		goto ai
	}
	if e < r {
		goto aj
	}
	a2 = e - 1
	K = a2 + i
	ai = J + a2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) < uint32(i) {
		goto al
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if uint32(a4) < uint32(a3) {
		goto am
	}
	a5 = 1
	if uint32(a4) <= uint32(a3) {
		K = K - a5
		ai = ai - a5
		goto ak
	}
	d = -1
	goto a
ai:
	d = 1
	goto a
aj:
	d = -1
	goto a
al:
	d = 0
	goto a
am:
	d = 1
	goto a
g:
	if uint32(al) < 72 {
		c = ah
		an = 0
		goto i
	}
	m.StepsLeft = b - 1
	am = Fn1061(m, al+2)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		c = am
		an = am
		goto i
	}
	d = -2147483648
	goto a
an:
	if aj <= e+1 {
		al = aj
		goto g
	}
	d = -1
	goto a
J:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))))
	aj = r + cm
	if e <= aj {
		goto an
	}
	d = 1
	goto a
K:
	d = 1
	goto a
i:
	ao = -1
	a6 = r + c
	w = e + c
	if h == 0 {
		bb = a6
		goto j
	}
	a7 = h + c
	ap = h + a6
	if base.B2i32(i == c)&base.B2i32(h <= e) == 0 {
		goto ao
	}
	x = a7
	N = i + h
	n = ap
k:
	co = base.B2i32(uint32(w) < uint32(n))
	if uint32(w) < uint32(n) {
		goto ap
	}
	y = w
aq:
	bc = 0
	if uint32(w) < uint32(n) {
		goto ar
	}
	as = n
as:
	if uint32(x) < uint32(as) {
		goto at
	}
	bj = J
	P = x
	bk = N
	ax = bc
au:
	if uint32(P) < uint32(y) {
		goto av
	}
	S = P
	C = ax
aw:
	if C != 0 {
		goto ax
	}
	by = S
	bz = c
ay:
	D = by - bz
l:
	if 0 <= D {
		goto az
	}
	aE = ao
aA:
	if an == 0 {
		d = aE
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	d = aE
	goto a
j:
	x = c
	N = i
	n = bb
	goto k
ao:
	if h <= 0 {
		bb = ap
		goto j
	}
	L = i
	aq = c
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < uint32(i+e) {
		goto aC
	}
	a8 = 0
aD:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a8)
	a9 = 1
	ba = L + a9
	ar = aq + a9
	if uint32(ar) < uint32(a7) {
		L = ba
		aq = ar
		goto aB
	}
	x = ar
	N = ba
	n = ap
	goto k
aC:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a8 = cn
	goto aD
ap:
	y = n
	goto aq
ar:
	as = w
	goto as
at:
	at = J
	z = x
	au = N
	bd = bc
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	s = bd + cp + ao*cq
	if uint32(s) <= 9 {
		goto aF
	}
	if 0 <= s {
		goto aG
	}
	bf = s + 100
	bg = int32(uint32(int32(uint32(bf)>>1)*26215) >> 17)
	cs = bg*246 + bf
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cs)
	O = bg - 10
m:
	av = 1
	bh = at + av
	bi = au + av
	aw = z + av
	if uint32(aw) < uint32(as) {
		at = bh
		z = aw
		au = bi
		bd = O
		goto aE
	}
	bj = bh
	P = aw
	bk = bi
	ax = O
	goto au
aF:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(s)
	O = 0
	goto m
aG:
	be = int32(uint32(int32(uint32(s)>>1)*26215) >> 17)
	cr = s + be*246
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cr)
	O = be
	goto m
av:
	Q = bj
	A = P
	B = bk
	bl = ax
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) < uint32(i+e) {
		goto aI
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bm = ao * cu
	bn = Q + 1
	bo = B
aJ:
	t = bm + bl
	if uint32(t) <= 9 {
		goto aK
	}
	if 0 <= t {
		goto aL
	}
	bq = t + 100
	br = int32(uint32(int32(uint32(bq)>>1)*26215) >> 17)
	cw = br*246 + bq
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cw)
	R = br - 10
n:
	ay = A + 1
	if uint32(ay) < uint32(y) {
		Q = bn
		A = ay
		B = bo
		bl = R
		goto aH
	}
	S = ay
	C = R
	goto aw
aI:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bm = ct
	bn = Q
	bo = B + 1
	goto aJ
aK:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(t)
	R = 0
	goto n
aL:
	bp = int32(uint32(int32(uint32(t)>>1)*26215) >> 17)
	cv = bp*246 + t
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cv)
	R = bp
	goto n
aM:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(C)
	D = S + 1 - c
	goto l
ax:
	if 0 < C {
		goto aM
	}
	bs = 1
	if uint32(c) < uint32(y) {
		goto aN
	}
	bw = bs
	U = c
aO:
	bx = bw + (C ^ -1)
	if bx == 0 {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bx)
	by = c
	bz = U + 1
	goto ay
aN:
	bt = bs
	T = c
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	az = 9
	aA = bt - cx + az
	bu = base.B2i32(az < aA)
	if az < aA {
		goto aR
	}
	bv = aA
aS:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bv)
	aB = T + 1
	if uint32(aB) < uint32(y) {
		bt = bu
		T = aB
		goto aQ
	}
	bw = bu
	U = aB
	goto aO
aR:
	bv = 0
	goto aS
aP:
	D = c - U
	goto l
az:
	if uint32(D) < 2 {
		aD = c
		goto o
	}
	V = c
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cy != 0 {
		aD = V
		goto o
	}
	aC = V + 1
	if uint32(aC) < uint32(c+D-1) {
		V = aC
		goto aT
	}
	aD = aC
o:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = base.B2i32(cz != 0)
	goto aA
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF|base.B2i32(0 <= aG) != 0 {
		aH = aG
		goto h
	}
	m.StepsLeft = b - 1
	Fn9899(m, l0, l1, aG, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9898(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	goto b
L:
	if g < f {
		goto aV
	}
	aF = d
aW:
	if aF != -2147483648 {
		goto aU
	}
	goto M
aV:
	aF = 0 - d
	goto aW
N:
	m.StepsLeft = b - 1
	Fn9899(m, l0, l1, aH, l3)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cD != 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bC&112|base.B2i32(cE != 1) != 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cF != 0 {
		goto aX
	}
	aI = bD
aY:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cH <= aI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	bK = 1024
a0:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bK | cP
aZ:
	goto b
p:
	X = bC & -128
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cI)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch cJ {
	case 0:
		goto a1
	default:
	case 5, 7:
		goto e
	case 6:
		goto a2
	}
q:
	bJ = X | 64
a3:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bJ)
	bK = 2592
	goto a0
aX:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = bD - cG + 1
	goto aY
e:
	bE = l0 + 9
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if 2 <= E {
		goto a4
	}
	bG = E
	bH = bE
a5:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[69]))))
	bI = 1
	cM = cL - bI
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN - cO + bI
	bJ = X
	goto a3
a1:
	if X&255 != 0 {
		goto e
	}
	goto q
a2:
	if X&255 != 0 {
		goto q
	}
	goto e
a4:
	bF = E - 1
	if bF != 0 {
		goto a6
	}
a7:
	bG = 1
	bH = l0 + E + 8
	goto a5
a6:
	base.MemoryFill(m, bE, int32(9), bF)
	goto a7
Q:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cR&112 == 0 {
		cc = W
		goto ah
	}
	goto R
S:
	v = o
	goto c
T:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[69]))))
	cT = bL * cS
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(cT)
	v = j
	goto c
U:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[71]))))
	p = cU
	goto V
W:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[71]))))
	u = cV
	goto X
Y:
	if p == 0 {
		H = aJ
		q = G
		goto d
	}
	bQ = p & 3
	if bQ != 0 {
		goto a8
	}
	aK = G
	bS = F
a9:
	if uint32(p) < 4 {
		H = aJ
		q = aK
		goto d
	}
	bT = l0 - 3
	aL = aK
	aa = bS
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = bT + aL
	bU = 3
	ac = bT + aa
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bU))))
	*(*uint8)(unsafe.Add(a, uint32(ab+bU))) = uint8(cX)
	bV = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bV))))
	*(*uint8)(unsafe.Add(a, uint32(ab+bV))) = uint8(cY)
	bW = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bW))))
	*(*uint8)(unsafe.Add(a, uint32(ab+bW))) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(c0)
	bX = 4
	bY = aL - bX
	if base.B2i32(aa < 13) == 0 {
		aL = bY
		aa = aa - bX
		goto ba
	}
	H = aJ
	q = bY
	goto d
a8:
	bR = 0
	Y = bR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(l0+F)))))
	*(*uint8)(unsafe.Add(a, uint32(Y+(l0+G)))) = uint8(cW)
	Z = Y - 1
	if bR-bQ != Z {
		Y = Z
		goto bb
	}
	aK = Z + G
	bS = Z + F
	goto a9
Z:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))))
	bZ = c1
	goto aa
ab:
	H = 0
	q = G
	goto d
ad:
	c5 = b4 + b6
	*(*uint8)(unsafe.Add(a, uint32(ad+u))) = uint8(c5)
	goto ae
af:
	aP = b9
	goto ag
}
func Fn10224(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, d7, c, d8, y, g, d9, ea, bl, bm, bn, bo, bp, bq, eb, av int32
	var ec, d, br, bs, l, ed, B, T, aw, q, bt, ax, U, bu, bv, bw int32
	var bx, ay, ee, ef, eg, by, bz, bA, az, bB, aA, bC, eh, V, h, bD int32
	var bE, bF, bG, aB, bH, bI, bJ, bK, aC, bL, bM, bN, bO, bP, aD, C int32
	var bQ, W, ei, ej, bR, aE, bS, J, r, X, bT, ek, bU, bV, s, aF int32
	var bW, Y, bX, bY, z, aG, aH, aI, Z, bZ, el, b0, em, en, eo, aa int32
	var b1, b2, b3, b4, b5, t, ep, eq, b6, er, aJ, b7, b8, n, aK, aL int32
	var es, ab, et, eu, b9, ac, ev, ew, ex, j, K, D, ad, ca, cb, L int32
	var cc, cd, ce, aM, cf, ae, e, cg, ch, ci, o, ey, E, af, aN, u int32
	var cj, aO, ag, ck, cl, cm, cn, aP, ez, eA, eB, co, cp, cq, aQ, cr int32
	var aR, cs, eC, ah, i, ct, cu, cv, cw, aS, cx, cy, cz, cA, aT, cB int32
	var cC, cD, cE, cF, aU, F, cG, ai, eD, eE, cH, aV, cI, N, v, aj int32
	var cJ, eF, cK, cL, w, aW, cM, ak, cN, cO, A, aX, aY, aZ, al, cP int32
	var eG, cQ, eH, eI, eJ, am, cR, cS, cT, cU, cV, x, eK, eL, cW, eM int32
	var a0, cX, cY, p, a1, a2, eN, an, eO, eP, cZ, ao, eQ, eR, eS, k int32
	var O, G, c0, ap, P, c1, eT, c2, c3, aq, H, c4, c5, a3, c6, c7 int32
	var c8, a4, a5, c9, da, a6, db, dc, Q, dd, de, eU, eV, eW, df, eX int32
	var dg, eY, dh, di, a7, a8, dj, a9, eZ, dk, ba, e0, f, bb, ar, dl int32
	var e1, e2, e3, e4, e5, dm, e6, dn, e7, do, e8, e9, dp, fa, dq, fb int32
	var dr, fc, ds, dt, fd, du, R, dv, dw, fe, ff, fg, dx, fh, dy, fi int32
	var dz, dA, fj, dB, bc, as, bd, dC, dD, be, dE, I, dF, fk, dG, dH int32
	var dI, dJ, dK, fl, dL, dM, fm, dN, S, dO, dP, fn, fo, fp, dQ, fq int32
	var dR, fr, dS, fs, dT, dU, ft, dV, dW, bf, bg, at, fu, dX, fv, fw int32
	var au, fx, dY, fy, fz int32
	var dZ, bh, bi, d0, d1, d2, d3, bj, d4 int64
	var d5, d6 float64
	_, _, _, _, _, _, _ = eb, ed, ey, eU, e3, fe, fn
	bk = 0
	d7 = m.G0
	c = d7 - 80
	m.G0 = c
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if y < bk {
		goto M
	}
	g = y >> 5
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d9 == 0 {
		goto O
	}
	av = -1
	if y&1 == 0 {
		goto P
	}
	ap = av
	P = av
Q:
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g-1 <= ap {
		goto k
	}
	c2 = ap + 2
	if c2 < g {
		goto R
	}
	c3 = g
S:
	if -2 <= ap {
		goto T
	}
	aq = 0
U:
	H = g - aq
	if y&17 == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	c6 = l0 + aq<<1 + 22
X:
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(c7)
	c8 = 0
	a5 = c7
	c9 = c8
	da = c6
	a6 = c8
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	if a5&2 != 0 {
		goto Z
	}
	db = a6
aa:
	dc = base.I32_extend16_s(a5)
	if dc < 0 {
		goto ab
	}
	Q = dc >> 5
ac:
	dd = 0
	if dd < Q {
		goto ad
	}
	de = dd
ae:
	m.StepsLeft = b - 1
	eU = Fn8759(m, l2, l3, 0, db, Q>>31&Q, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if eV&4 == 0 {
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	df = eW - 4
	eX = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = eX - 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg != 0 {
		goto k
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dh = eY - 4
	if dh == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
k:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if di == 0 {
		bj = 0
		goto x
	}
	dZ = base.I64_extend_i32_u(di)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if a7&1 != 0 {
		goto af
	}
	bh = 1
ag:
	if uint32(a7) < 2 {
		bj = bh
		goto x
	}
	a8 = a7
	bi = dZ
	d0 = bh
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = bi * bi
	if a8&2 != 0 {
		goto ai
	}
	d2 = 1
aj:
	d3 = d2 * d0
	dj = a8 & 65535
	if 3 < uint32(dj) {
		a8 = int32(uint32(dj) >> 1)
		bi = d1
		d0 = d3
		goto ah
	}
	bj = d3
x:
	a9 = c + 16
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d5 = base.F64_convert_i64_u(bj)
	if base.F64_lt(l1, float64(1))&base.F64_ge(l1, float64(0)) != 0 {
		goto ak
	}
	d6 = base.F64_div(l1, d5)
al:
	dk = base.I32_trunc_sat_f64_s(d6)
	ba = 0
	e0 = m.G0
	f = e0 - 176
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+172)) = ba
	*(*int64)(unsafe.Add(a, uint32(f)+164)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 25872676
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+100)) = uint16(bb)
	ar = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ar
	dl = 25872580
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bb
	e1 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(e1)
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d4
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = d4
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(dk)
	m.StepsLeft = b - 1
	e2 = Fn10286(m, eZ, f, base.F64_convert_i32_s(dk), f+96, f+160, l5)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(a9)+4)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(a9))) = ar
	m.StepsLeft = b - 1
	e3 = Fn8750(m, a9, e2, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	m.StepsLeft = b - 1
	Fn9332(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ar
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if e4&4 == ba {
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dm = e5 - 4
	e6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dn != 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	do = e7 - 4
	if do == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 25837860
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+100)))
	if e8&4 == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	dp = e9 - 4
	fa = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = fa - 1
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	if dq != 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)+112))
	dr = fb - 4
	if dr == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = f + 176
	fc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if ds&2 != 0 {
		goto am
	}
	dt = fc
an:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	du = base.I32_extend16_s(ds)
	if du < 0 {
		goto ao
	}
	R = du >> 5
ap:
	dv = 0
	if dv < R {
		goto aq
	}
	dw = dv
ar:
	m.StepsLeft = b - 1
	fe = Fn8759(m, l2, l3, 0, dt, R>>31&R, dw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ff&4 == 0 {
		goto q
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dx = fg - 4
	fh = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = fh - 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if dy != 0 {
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dz = fi - 4
	if dz == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
q:
	if c1 < 0 {
		goto as
	}
	dA = c1 >> 5
at:
	if P <= 0 {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	bc = base.I32_extend16_s(dB)
	if bc < 0 {
		goto au
	}
	as = bc >> 5
av:
	bd = as >> 31 & as
	if dB&17 == 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	dF = l0 + bd<<1 + 22
ay:
	fk = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(fk)
	dG = 0
	dI = dG
	dJ = dF
	dK = dG
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	fl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if dL&2 != 0 {
		goto aA
	}
	dM = fl
aB:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dN = base.I32_extend16_s(dL)
	if dN < 0 {
		goto aC
	}
	S = dN >> 5
aD:
	dO = 0
	if dO < S {
		goto aE
	}
	dP = dO
aF:
	m.StepsLeft = b - 1
	fn = Fn8759(m, l2, l3, 0, dM, S>>31&S, dP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if fo&4 == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dQ = fp - 4
	fq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = fq - 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	if dR != 0 {
		goto l
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dS = fr - 4
	if dS == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, dS)
	a = m.M
	b = m.StepsLeft
l:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if dT < 0 {
		goto aG
	}
	dU = dT >> 5
aH:
	ft = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dV < 0 {
		goto aI
	}
	dW = dV >> 5
aJ:
	bf = dU + dA - dW
	bg = P
aK:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if at != 0 {
		goto aL
	}
aM:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if au != 0 {
		goto aN
	}
aO:
	m.G0 = c + 80
	m.StepsLeft = b
	return
M:
	g = d8
	goto N
O:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y&2 != 0 {
		goto aP
	}
	bl = ea
aQ:
	bm = g >> 31 & g
	bn = g - bm
	if g < bn {
		goto aR
	}
	bo = bn
aS:
	bp = 0
	if bp <= g {
		goto aT
	}
	bq = bp
aU:
	m.StepsLeft = b - 1
	eb = Fn8759(m, l2, l3, 0, bl, bm, bq)
	a = m.M
	b = m.StepsLeft
	bf = bk
	bg = g
	goto aK
aP:
	bl = l0 + 22
	goto aQ
aR:
	bo = g
	goto aS
aT:
	bq = bo
	goto aU
P:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y&2 != 0 {
		goto aV
	}
	d = ec
aW:
	br = g >> 31 & g
	bs = g - br
	if bs < g {
		goto aX
	}
	l = g
aY:
	ed = 25896698
	if base.B2i32(d == 0)|base.B2i32(l < -1) != 0 {
		goto a
	}
	if l&-1 < 0 {
		goto aZ
	}
	aA = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = aA + 2
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[72]))))
	if eh != 0 {
		aA = bC
		goto a0
	}
	V = (bC - 2) >> 1
	if V == 0 {
		K = d
		goto g
	}
	h = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	if base.B2i32(h&-2048 == 55296)|base.B2i32(V != 1) == 0 {
		goto a1
	}
	s = V << 1
	if l < 0 {
		goto a2
	}
	if l < V {
		goto a
	}
	b7 = l << 1
	if b7 == s-2 {
		goto a
	}
	b8 = d + b7
	n = d
	aK = d + s
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = n + 2
	es = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if es != h {
		goto r
	}
	if s != 2 {
		goto a4
	}
	ac = aL
a5:
	if base.B2i32(h&64512 != 56320)|base.B2i32(d == n) == 0 {
		goto a6
	}
a7:
	if ac == b8 {
		j = n
		goto c
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if ew&-1024 != 55296 {
		j = n
		goto c
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ex&64512 != 56320 {
		j = n
		goto c
	}
r:
	if aL != b8-s+2 {
		n = aL
		aK = aK + 2
		goto a3
	}
a:
	j = 0
c:
	D = j
m:
	if D != 0 {
		goto a8
	}
	aM = br
	cf = av
	ae = g
a9:
	e = d + aM<<1
	cg = g - aM
	if ae < cg {
		goto ba
	}
	ch = cg
bb:
	ci = 0
	if ci <= ae {
		goto bc
	}
	o = ci
bd:
	ey = 25896704
	if base.B2i32(e == 0)|base.B2i32(o < -1) != 0 {
		goto b
	}
	if o&-1 < 0 {
		goto be
	}
	aR = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = aR + 2
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+uint32(_consts[73]))))
	if eC != 0 {
		aR = cs
		goto bf
	}
	ah = (cs - 2) >> 1
	if ah == 0 {
		O = e
		goto h
	}
	i = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	if base.B2i32(i&-2048 == 55296)|base.B2i32(ah != 1) == 0 {
		goto bg
	}
	w = ah << 1
	if o < 0 {
		goto bh
	}
	if o < ah {
		goto b
	}
	cX = o << 1
	if cX == w-2 {
		goto b
	}
	cY = e + cX
	p = e
	a1 = e + w
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = p + 2
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if eN != i {
		goto s
	}
	if w != 2 {
		goto bj
	}
	ao = a2
bk:
	if base.B2i32(i&64512 != 56320)|base.B2i32(e == p) == 0 {
		goto bl
	}
bm:
	if ao == cY {
		k = p
		goto d
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(ao-2))))
	if eR&-1024 != 55296 {
		k = p
		goto d
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if eS&64512 != 56320 {
		k = p
		goto d
	}
s:
	if a2 != cY-w+2 {
		p = a2
		a1 = a1 + 2
		goto bi
	}
b:
	k = 0
d:
	G = k
n:
	if G != 0 {
		goto bn
	}
	c0 = -1
bo:
	ap = c0
	P = cf
	goto Q
aV:
	d = l0 + 22
	goto aW
aX:
	l = bs
	goto aY
g:
	D = K
	goto m
aZ:
	B = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	if B == 0 {
		K = d
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aw = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	if aw|base.B2i32(B&63488 == 55296) == 0 {
		goto bp
	}
	if T&65535 == 0 {
		goto a
	}
	q = d
	bt = T
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = q + 2
	if bt&65535 != B {
		goto t
	}
	if aw != 0 {
		goto br
	}
	ay = ax
bs:
	if base.B2i32(B&64512 != 56320)|base.B2i32(d == q) == 0 {
		goto bt
	}
bu:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ay-2))))
	if ef&64512 != 55296 {
		j = q
		goto c
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if eg&64512 != 56320 {
		j = q
		goto c
	}
t:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if by != 0 {
		q = ax
		bt = by
		goto bq
	}
	goto a
bv:
	bz = d
	bA = T
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA&65535 == 0 {
		goto a
	}
	az = bz + 2
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if bB != B {
		bz = az
		bA = bB
		goto bw
	}
	j = az
	goto c
bp:
	if T&65535 != B {
		goto bv
	}
	K = d
	goto g
br:
	U = 2
	bu = aw
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(q+U))))
	if bv == 0 {
		goto a
	}
	if bv != bu&65535 {
		goto t
	}
	bw = U + 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[74]))))
	if bx != 0 {
		U = bw
		bu = bx
		goto bx
	}
	ay = q + bw
	goto bs
bt:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if ee&64512 == 55296 {
		goto t
	}
	goto bu
a1:
	if l < 0 {
		goto by
	}
	if l == 0 {
		goto a
	}
	X = d
	bT = l << 1
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if h == ek {
		K = X
		goto g
	}
	bU = 2
	bV = bT - bU
	if bV != 0 {
		X = X + bU
		bT = bV
		goto bz
	}
	goto a
by:
	if h&63488 != 55296 {
		goto bA
	}
	bI = 0
	if d == bI {
		r = bI
		goto e
	}
	bJ = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bK == bJ {
		r = bJ
		goto e
	}
	aC = d + 2
	if bK == h {
		goto bB
	}
	bN = 0
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if bO == bN {
		r = bN
		goto e
	}
	bP = bO
	aD = h & 56320
bC:
	C = d
	bQ = bP
	W = aC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ != h {
		goto y
	}
	if aD == 55296 {
		goto bE
	}
	if aD != 56320 {
		r = W
		goto e
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ei&64512 == 55296 {
		goto y
	}
	r = W
e:
	D = r
	goto m
i:
	r = J
	goto e
bA:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bD == h {
		J = d
		goto i
	}
	bE = d
	bF = bD
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	if bF == bG {
		r = bG
		goto e
	}
	aB = bE + 2
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bH != h {
		bE = aB
		bF = bH
		goto bF
	}
	J = aB
	goto i
bB:
	bL = 55296
	if h&56320 != bL {
		J = d
		goto i
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if bM&64512 == 56320 {
		bP = bM
		aD = bL
		goto bC
	}
	J = d
	goto i
bG:
	r = 0
	goto e
z:
	bS = 2
	if aE != 0 {
		C = C + bS
		bQ = aE
		W = W + bS
		goto bD
	}
	goto bG
bE:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	if bR&64512 == 56320 {
		aE = bR
		goto z
	}
	J = C + 2
	goto i
y:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	aE = ej
	goto z
a2:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aF == 0 {
		goto a
	}
	bW = 2
	Y = d + bW
	if s != bW {
		goto bH
	}
	if aF == h {
		goto bI
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b2 != 0 {
		b4 = b2
		goto A
	}
	goto a
bH:
	bX = d + s
	bY = aF
	z = d
	aG = Y
	aH = bX
	aI = bX - 2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY&65535 != h {
		goto u
	}
	Z = 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+Z))))
	if bZ == 0 {
		goto a
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[72]))))
	if bZ != el {
		goto u
	}
	b0 = Z + 2
	if s != b0 {
		Z = b0
		goto bK
	}
	if base.B2i32(d == z)|base.B2i32(h&64512 != 56320) == 0 {
		goto bL
	}
bM:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if en&64512 != 55296 {
		j = z
		goto c
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if eo&64512 != 56320 {
		j = z
		goto c
	}
u:
	aa = 2
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if b1 != 0 {
		bY = b1
		z = z + aa
		aG = aG + aa
		aH = aH + aa
		aI = aI + aa
		goto bJ
	}
	goto a
bL:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if em&64512 == 55296 {
		goto u
	}
	goto bM
A:
	b5 = b4
	t = Y
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5&65535 != h {
		goto B
	}
	if base.B2i32(h&64512 != 56320) == 0 {
		goto bO
	}
bP:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if eq&64512 != 55296 {
		goto bQ
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	if b6&64512 == 56320 {
		aJ = b6
		goto C
	}
	D = t
	goto m
bR:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b3&64512 != 56320 {
		j = d
		goto c
	}
	b4 = b3
	goto A
bI:
	if h&64512 == 55296 {
		goto bR
	}
	K = d
	goto g
C:
	if aJ&65535 != 0 {
		b5 = aJ
		t = t + 2
		goto bN
	}
	goto a
B:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	aJ = er
	goto C
bO:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if ep&64512 == 55296 {
		goto B
	}
	goto bP
bQ:
	D = t
	goto m
a4:
	ab = 2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(n+ab))))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[72]))))
	if et != eu {
		goto r
	}
	b9 = ab + 2
	if s != b9 {
		ab = b9
		goto bS
	}
	ac = aK
	goto a5
a6:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(n-2))))
	if ev&64512 == 55296 {
		goto r
	}
	goto a7
a8:
	ad = (D - d) >> 1
	if ad < g {
		goto bT
	}
	ca = g
bU:
	cb = 0
	if cb <= ad {
		goto bV
	}
	L = cb
bW:
	if L < g {
		goto bX
	}
	cc = g
bY:
	cd = 0
	if cd <= L {
		goto bZ
	}
	ce = cd
b0:
	aM = ce
	cf = ad
	ae = g - L
	goto a9
bT:
	ca = ad
	goto bU
bV:
	L = ca
	goto bW
bX:
	cc = L
	goto bY
bZ:
	ce = cc
	goto b0
ba:
	ch = ae
	goto bb
bc:
	o = ch
	goto bd
h:
	G = O
	goto n
be:
	E = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	if E == 0 {
		O = e
		goto h
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aN = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	if aN|base.B2i32(E&63488 == 55296) == 0 {
		goto b1
	}
	if af&65535 == 0 {
		goto b
	}
	u = e
	cj = af
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = u + 2
	if cj&65535 != E {
		goto v
	}
	if aN != 0 {
		goto b3
	}
	aP = aO
b4:
	if base.B2i32(E&64512 != 56320)|base.B2i32(e == u) == 0 {
		goto b5
	}
b6:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aP-2))))
	if eA&64512 != 55296 {
		k = u
		goto d
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if eB&64512 != 56320 {
		k = u
		goto d
	}
v:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if co != 0 {
		u = aO
		cj = co
		goto b2
	}
	goto b
b7:
	cp = e
	cq = af
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq&65535 == 0 {
		goto b
	}
	aQ = cp + 2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if cr != E {
		cp = aQ
		cq = cr
		goto b8
	}
	k = aQ
	goto d
b1:
	if af&65535 != E {
		goto b7
	}
	O = e
	goto h
b3:
	ag = 2
	ck = aN
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(u+ag))))
	if cl == 0 {
		goto b
	}
	if cl != ck&65535 {
		goto v
	}
	cm = ag + 2
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+uint32(_consts[75]))))
	if cn != 0 {
		ag = cm
		ck = cn
		goto b9
	}
	aP = u + cm
	goto b4
b5:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if ez&64512 == 55296 {
		goto v
	}
	goto b6
bg:
	if o < 0 {
		goto ca
	}
	if o == 0 {
		goto b
	}
	aj = e
	cJ = o << 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if i == eF {
		O = aj
		goto h
	}
	cK = 2
	cL = cJ - cK
	if cL != 0 {
		aj = aj + cK
		cJ = cL
		goto cb
	}
	goto b
ca:
	if i&63488 != 55296 {
		goto cc
	}
	cy = 0
	if e == cy {
		v = cy
		goto f
	}
	cz = 0
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cA == cz {
		v = cz
		goto f
	}
	aT = e + 2
	if cA == i {
		goto cd
	}
	cD = 0
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if cE == cD {
		v = cD
		goto f
	}
	cF = cE
	aU = i & 56320
ce:
	F = e
	cG = cF
	ai = aT
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG != i {
		goto D
	}
	if aU == 55296 {
		goto cg
	}
	if aU != 56320 {
		v = ai
		goto f
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if eD&64512 == 55296 {
		goto D
	}
	v = ai
f:
	G = v
	goto n
j:
	v = N
	goto f
cc:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ct == i {
		N = e
		goto j
	}
	cu = e
	cv = ct
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 0
	if cv == cw {
		v = cw
		goto f
	}
	aS = cu + 2
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if cx != i {
		cu = aS
		cv = cx
		goto ch
	}
	N = aS
	goto j
cd:
	cB = 55296
	if i&56320 != cB {
		N = e
		goto j
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if cC&64512 == 56320 {
		cF = cC
		aU = cB
		goto ce
	}
	N = e
	goto j
ci:
	v = 0
	goto f
E:
	cI = 2
	if aV != 0 {
		F = F + cI
		cG = aV
		ai = ai + cI
		goto cf
	}
	goto ci
cg:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	if cH&64512 == 56320 {
		aV = cH
		goto E
	}
	N = F + 2
	goto j
D:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	aV = eE
	goto E
bh:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aW == 0 {
		goto b
	}
	cM = 2
	ak = e + cM
	if w != cM {
		goto cj
	}
	if aW == i {
		goto ck
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if cS != 0 {
		cU = cS
		goto F
	}
	goto b
cj:
	cN = e + w
	cO = aW
	A = e
	aX = ak
	aY = cN
	aZ = cN - 2
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO&65535 != i {
		goto w
	}
	al = 2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(A+al))))
	if cP == 0 {
		goto b
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(al)+uint32(_consts[73]))))
	if cP != eG {
		goto w
	}
	cQ = al + 2
	if w != cQ {
		al = cQ
		goto cm
	}
	if base.B2i32(e == A)|base.B2i32(i&64512 != 56320) == 0 {
		goto cn
	}
co:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if eI&64512 != 55296 {
		k = A
		goto d
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if eJ&64512 != 56320 {
		k = A
		goto d
	}
w:
	am = 2
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if cR != 0 {
		cO = cR
		A = A + am
		aX = aX + am
		aY = aY + am
		aZ = aZ + am
		goto cl
	}
	goto b
cn:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if eH&64512 == 55296 {
		goto w
	}
	goto co
F:
	cV = cU
	x = ak
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&65535 != i {
		goto G
	}
	if base.B2i32(i&64512 != 56320) == 0 {
		goto cq
	}
cr:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if eL&64512 != 55296 {
		goto cs
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	if cW&64512 == 56320 {
		a0 = cW
		goto H
	}
	G = x
	goto n
ct:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if cT&64512 != 56320 {
		k = e
		goto d
	}
	cU = cT
	goto F
ck:
	if i&64512 == 55296 {
		goto ct
	}
	O = e
	goto h
H:
	if a0&65535 != 0 {
		cV = a0
		x = x + 2
		goto cp
	}
	goto b
G:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	a0 = eM
	goto H
cq:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(x-2))))
	if eK&64512 == 55296 {
		goto G
	}
	goto cr
cs:
	G = x
	goto n
bj:
	an = 2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(p+an))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[73]))))
	if eO != eP {
		goto s
	}
	cZ = an + 2
	if w != cZ {
		an = cZ
		goto cu
	}
	ao = a1
	goto bk
bl:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if eQ&64512 == 55296 {
		goto s
	}
	goto bm
bn:
	c0 = (G - d) >> 1
	goto bo
R:
	c3 = c2
	goto S
T:
	aq = c3
	goto U
I:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(a4)
	a5 = a4
	c9 = H
	da = a3
	a6 = a3
	goto Y
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	a4 = 65512
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	a3 = c5 + aq<<1
	if H < 0 {
		c6 = a3
		goto X
	}
	if 1023 < uint32(H) {
		goto cv
	}
	a4 = H<<5 | 8
	goto I
V:
	if y&2 != 0 {
		goto cw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c4 != 0 {
		c5 = c4
		goto J
	}
	goto W
cw:
	c5 = l0 + 22
	goto J
Z:
	db = c + 22
	goto aa
ab:
	Q = H
	goto ac
ad:
	de = Q
	goto ae
af:
	bh = dZ
	goto ag
ai:
	d2 = d1
	goto aj
ak:
	d6 = base.F64_floor(base.F64_add(base.F64_mul(l1, d5), float64(0.5)))
	goto al
am:
	dt = c + 22
	goto an
ao:
	R = fd
	goto ap
aq:
	dw = R
	goto ar
as:
	dA = eT
	goto at
au:
	as = fj
	goto av
K:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(dH)
	dI = I
	dJ = be
	dK = be
	goto az
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	dH = 65512
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	be = dD + bd<<1
	dE = as - bd
	if P < dE {
		goto cy
	}
	I = dE
cz:
	if I < 0 {
		dF = be
		goto ay
	}
	if 1023 < uint32(I) {
		goto cx
	}
	dH = I<<5 | 8
	goto K
aw:
	if bc&2 != 0 {
		goto cA
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dC != 0 {
		dD = dC
		goto L
	}
	goto ax
cA:
	dD = l0 + 22
	goto L
cy:
	I = P
	goto cz
aA:
	dM = c + 22
	goto aB
aC:
	S = fm
	goto aD
aE:
	dP = S
	goto aF
aG:
	dU = fs
	goto aH
aI:
	dW = ft
	goto aJ
aL:
	fu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bg < fu {
		goto cB
	}
	dX = 0
cC:
	fv = *(*int32)(unsafe.Add(a, uint32(at)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+28))
	m.StepsLeft = b - 1
	m.T0[fw].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, at, l1, l2, l3-dX, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto aM
cB:
	dX = bf
	goto cC
aN:
	fx = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bg < fx {
		goto cD
	}
	dY = 0
cE:
	fy = *(*int32)(unsafe.Add(a, uint32(au)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+28))
	m.StepsLeft = b - 1
	m.T0[fz].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, au, l1, l2, l3-dY, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto aO
cD:
	dY = bf
	goto cE
}
func Fn10648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, cm, c, cn, J, n, aQ, co, am, aR, aS, cp, an, aT, cq, ao int32
	var aU, aV, aW, cr, ap, cs, ct, aX, i, aY, aq, cu, aZ, K, L, cv int32
	var a0, N, cw, a1, O, cx, a2, P, cy, a3, a4, a5, ar, cz, as, a6 int32
	var a7, cA, a8, a9, cB, cC, cD, Q, ba, at, bb, cE, au, cF, bc, R int32
	var bd, cG, av, cH, S, cI, cJ, T, aw, be, U, ax, t, cK, ay, u int32
	var cL, bf, bg, bh, cM, bi, bj, cN, V, cO, cP, bk, cQ, bl, cR, bm int32
	var cS, bn, bo, cT, cU, cV, W, bp, az, bq, cW, aA, cX, br, X, bs int32
	var cY, aB, cZ, Y, c0, c1, Z, aC, bt, aa, aD, v, c2, aE, w, c3 int32
	var bu, bv, bw, c4, bx, by, c5, ab, c6, c7, bz, c8, bA, c9, bB, bC int32
	var da, db, o, dc, bD, C, ac, bE, aF, dd, de, df, bF, x, p, bG int32
	var bH, bI, dg, D, y, dh, bJ, bK, bL, E, di, dj, ad, bM, dk, dl int32
	var dm, bN, ae, dn, q, af, bO, do, l, dp, dq, bP, aG, bQ, dr, aH int32
	var aI, bR, F, bS, bT, bU, z, aJ, aK, bV, bW, bX, ds, dt, G, A int32
	var du, h, e, f, bY, dv, j, dw, aL, bZ, b0, b1, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, d, r, g, dJ, ag, dK, dL, H int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, k, dV, b2, ah, dW, b3, aM int32
	var b4, ai, b5, b6, dX, dY, b7, aj, dZ, b8, aN, b9, ak, ca, cb, d0 int32
	var d1, cc, I, aO, d2, cd, d3, ce, cf, d4, al, s, d5, d6, cg, d7 int32
	var ch, d8, ci, d9, ea, cj, eb, ck, ec, cl, B int32
	_, _, _, _, _, _ = cD, cM, cN, cV, c4, c5
	aP = 0
	cm = m.G0
	c = cm - 496
	m.G0 = c
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if J < aP {
		goto E
	}
	n = J >> 5
F:
	if 128 < n {
		B = aP
		goto d
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = aQ
	if J&1 == aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 1
q:
	an = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(n<<1+an))) = uint16(aT)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	ao = Fn8593(m, cq, an)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto H
	}
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(aV)
	aW = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aW
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aW
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(cr)
	m.StepsLeft = b - 1
	Fn10819(m, l1, c+96, c+95)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	if 32 <= uint32(ap) {
		goto I
	}
	A = aT
J:
	du = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < du {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	e = c + 28
	m.StepsLeft = b - 1
	f = Fn8848(m, h, h, 8575778, 2, e)
	a = m.M
	b = m.StepsLeft
	bY = 8445920
	dv = m.G0
	j = dv - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bY
	if e == h {
		d = h
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dw {
		d = h
		goto c
	}
	if f == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(aL&-268435456 != 536870912)&base.B2i32(aL&-536870912 != 1073741824) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	d = h
c:
	m.G0 = j + 16
	m.StepsLeft = b - 1
	r = Fn10597(m, d, l1, e)
	a = m.M
	b = m.StepsLeft
	g = 0
	dJ = m.G0
	ag = dJ - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = g
	if e == g {
		k = g
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dK {
		k = g
		goto a
	}
	if d == 0 {
		goto M
	}
	if r < 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if dL <= r {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(H) >> 28) {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	k = g
a:
	m.G0 = ag + 16
	dV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b2 != 0 {
		goto S
	}
T:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b4 = 0
	if base.B2i32(aM == b4)|base.B2i32(aM == 25542640) == b4 {
		goto U
	}
V:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = 0
	if base.B2i32(ai == 25542640)|base.B2i32(ai == b5)|base.B2i32(ai == d+20) == b5 {
		goto W
	}
X:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	dX = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dX != 19700503) != 0 {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dY != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
h:
	if f == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b7 != 0 {
		goto Y
	}
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = 0
	if base.B2i32(aN == b9)|base.B2i32(aN == 25542640) == b9 {
		goto aa
	}
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = 0
	if base.B2i32(ak == 25542640)|base.B2i32(ak == ca)|base.B2i32(ak == f+20) == ca {
		goto ac
	}
ad:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cb
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(d0 != 19700503) != 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if d1 != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
i:
	cc = 0
	if dV <= cc {
		goto ae
	}
	I = cc
af:
	if A != 0 {
		goto ag
	}
	aO = I
ah:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	cd = 25907260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = cd
	m.StepsLeft = b - 1
	Fn8594(m, c+28, d2, c+12, c+8, 3, c+484)
	a = m.M
	b = m.StepsLeft
	s = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if d5&4 == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cg = d6 - 4
	d7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ci = d8 - 4
	if ci == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if d9&4 == 0 {
		B = s
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+176))
	cj = ea - 4
	eb = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = eb - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		B = s
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+176))
	cl = ec - 4
	if cl == 25542640 {
		B = s
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	B = s
d:
	m.G0 = c + 496
	m.StepsLeft = b
	return B
E:
	n = cn
	goto F
G:
	if n <= 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J&2 != 0 {
		goto ai
	}
	am = co
aj:
	aR = c + 224
	if am == aR {
		goto s
	}
	aS = n << 1
	if aS == 0 {
		goto t
	}
	base.MemoryCopy(m, aR, am, aS)
t:
	cp = 0
	*(*uint16)(unsafe.Add(a, uint32(c+224+n<<1))) = uint16(cp)
	goto q
s:
	if n < 0 {
		goto q
	}
	goto t
ai:
	am = l1 + 6
	goto aj
H:
	if ao != 25907260 {
		goto ak
	}
	aU = 0
al:
	B = aU
	goto d
ak:
	aU = ao
	goto al
g:
	s = A
	goto j
ag:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = A
	ce = c + 484
	m.StepsLeft = b - 1
	Fn8594(m, c+28, d3, c+20, c+16, 3, ce)
	a = m.M
	b = m.StepsLeft
	cf = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if cf < d4 {
		s = cf
		goto j
	}
	m.StepsLeft = b - 1
	al = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	m.StepsLeft = b - 1
	Fn10688(m, l0+200, A, al, ce)
	a = m.M
	b = m.StepsLeft
	goto g
I:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	if cs != 0 {
		goto am
	}
	cS = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bo = c + 28
	cT = *(*int32)(unsafe.Add(a, uint32(bn)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+44))
	m.StepsLeft = b - 1
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, bn, l1, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bo
	W = l0 + 52
	bp = c + 492
	az = c + 160
	bq = c + 484
	cW = m.G0
	aA = cW - 16
	m.G0 = aA
	cX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 0 < cX {
		goto l
	}
	if base.B2i32(bp == 0)&1|0 != 0 {
		goto m
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(W)+8)))
	X = base.I32_extend16_s(br)
	bs = br & 17
	if bs != 0 {
		aB = 0
		goto u
	}
	if X&2 != 0 {
		aB = l0 + 62
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aB = cY
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X < 0 {
		goto an
	}
	Y = X >> 5
ao:
	if Y != 0 {
		goto ap
	}
aq:
	if bs != 0 {
		Z = 0
		goto v
	}
	if X&2 != 0 {
		Z = l0 + 62
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Z = c1
v:
	if Y < 2 {
		goto l
	}
	aC = 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	aa = aC + bt
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Z+aC<<(uint(bt)%32)))))
	if uint32(aD) <= 255 {
		goto as
	}
	bx = Z + aa<<1
	by = aD - 256
	m.StepsLeft = b - 1
	c5 = Fn8749(m, az, bx, 0, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bx
	ab = by + aa
w:
	if ab < Y {
		aC = ab
		goto ar
	}
l:
	m.G0 = aA + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if c6&4 == 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bz = c7 - 4
	c8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bB = c9 - 4
	if bB == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
b:
	bC = 0
	da = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if bC < da {
		s = bC
		goto j
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+164)))
	if uint32(db) <= 31 {
		goto at
	}
	x = l0 + 192
	p = c + 160
	bG = 0
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if bH&17 != 0 {
		q = bG
		goto e
	}
	bI = c + 166
	dg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	D = base.I32_extend16_s(bH)
	if D < 0 {
		goto au
	}
	y = D >> 5
av:
	dh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bJ = D & 2
	if bJ != 0 {
		goto aw
	}
	bK = dh
ax:
	if y < bK {
		goto ay
	}
	if y == 2147483647 {
		q = bG
		goto e
	}
x:
	ad = 0
	bM = 1
	m.StepsLeft = b - 1
	dk = Fn8754(m, p, y+bM, -1, bM, ad, ad)
	a = m.M
	b = m.StepsLeft
	if dk == ad {
		q = ad
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dm&2 != 0 {
		goto az
	}
	bN = dl
aA:
	ae = bN
y:
	dn = 0
	*(*uint16)(unsafe.Add(a, uint32(ae+y<<1))) = uint16(dn)
	q = ae
e:
	af = c + 484
	bO = 0
	do = m.G0
	l = do - 32
	m.G0 = l
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if bO < dp {
		G = 25907668
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	bP = Fn8593(m, dq, q)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		G = bP
		goto f
	}
	aG = bO
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = aG + 2
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(q+aG))))
	if dr != 0 {
		aG = bQ
		goto aB
	}
	aH = (bQ - 2) >> 1
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH < 2000-bR {
		goto aC
	}
	if 2000 <= aH {
		goto aD
	}
	m.StepsLeft = b - 1
	F = Fn1061(m, 4008)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	bT = F
	bU = bS
aF:
	z = bT + bU<<1 + 8
	aJ = q
	aK = z
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(bV)
	bW = 2
	if bV != 0 {
		aJ = aJ + bW
		aK = aK + bW
		goto aG
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	ds = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aH + ds + 1
	dt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	m.StepsLeft = b - 1
	Fn8594(m, l+28, dt, l+16, l+12, 3, af)
	a = m.M
	b = m.StepsLeft
	G = z
f:
	m.G0 = l + 32
	A = G
	goto J
am:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aX = base.I32_extend16_s(ap)
	if aX < 0 {
		goto aH
	}
	i = aX >> 5
aI:
	if 4 < i {
		goto aJ
	}
	if 0 < i {
		goto aK
	}
aL:
	a5 = 0
	if a5 < i {
		goto aM
	}
	ar = a5
aN:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+(c+488)))) = uint8(cz)
	as = ar
z:
	a6 = c + 488
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(as+a6))) = uint8(a7)
	cA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	a9 = c + 28
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, a8, a6, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = a9
	Q = l0 + 52
	ba = c + 492
	at = c + 160
	bb = c + 484
	cE = m.G0
	au = cE - 16
	m.G0 = au
	cF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if a7 < cF {
		goto n
	}
	if base.B2i32(ba == 0)&1|0 != 0 {
		goto o
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+8)))
	R = base.I32_extend16_s(bc)
	bd = bc & 17
	if bd != 0 {
		av = 0
		goto A
	}
	if R&2 != 0 {
		av = l0 + 62
		goto A
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	av = cG
A:
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R < 0 {
		goto aO
	}
	S = R >> 5
aP:
	if S != 0 {
		goto aQ
	}
aR:
	if bd != 0 {
		T = 0
		goto B
	}
	if R&2 != 0 {
		T = l0 + 62
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	T = cJ
B:
	if S < 2 {
		goto n
	}
	aw = 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	U = aw + be
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(T+aw<<(uint(be)%32)))))
	if uint32(ax) <= 255 {
		goto aT
	}
	bi = T + U<<1
	bj = ax - 256
	m.StepsLeft = b - 1
	cN = Fn8749(m, at, bi, 0, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bi
	V = bj + U
C:
	if V < S {
		aw = V
		goto aS
	}
n:
	m.G0 = au + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if cO&4 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bk = cP - 4
	cQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = cR - 4
	if bm == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto b
aH:
	i = ct
	goto aI
aJ:
	as = i
	goto z
aK:
	aY = 1
	aq = i - aY
	cu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ap&2 != 0 {
		goto aU
	}
	aZ = cu
aV:
	K = i>>31&i<<(uint(aY)%32) + aZ
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(L) <= 127 {
		goto aW
	}
aX:
	a0 = 0
aY:
	*(*uint8)(unsafe.Add(a, uint32(c)+488)) = uint8(a0)
	if aq == 0 {
		goto p
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	if uint32(N) <= 127 {
		goto aZ
	}
a0:
	a1 = 0
a1:
	*(*uint8)(unsafe.Add(a, uint32(c)+489)) = uint8(a1)
	if aq == 1 {
		goto p
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if uint32(O) <= 127 {
		goto a2
	}
a3:
	a2 = 0
a4:
	*(*uint8)(unsafe.Add(a, uint32(c)+490)) = uint8(a2)
	if aq == 2 {
		goto p
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if uint32(P) <= 127 {
		goto a5
	}
a6:
	a3 = 0
a7:
	*(*uint8)(unsafe.Add(a, uint32(c)+491)) = uint8(a3)
p:
	a4 = 4
	if i == a4 {
		as = a4
		goto z
	}
	goto aL
aU:
	aZ = c + 102
	goto aV
aW:
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(cv)>>(uint(L)%32))&1 != 0 {
		a0 = L
		goto aY
	}
	goto aX
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(cw)>>(uint(N)%32))&1 != 0 {
		a1 = N
		goto a1
	}
	goto a0
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(cx)>>(uint(O)%32))&1 != 0 {
		a2 = O
		goto a4
	}
	goto a3
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(cy)>>(uint(P)%32))&1 != 0 {
		a3 = P
		goto a7
	}
	goto a6
aM:
	ar = i
	goto aN
o:
	*(*int32)(unsafe.Add(a, uint32(bb))) = 1
	goto n
aO:
	S = cH
	goto aP
aQ:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if 1 < uint32(cI) {
		goto o
	}
	goto aR
aT:
	t = *(*int32)(unsafe.Add(a, uint32(ba+ax<<2)))
	if base.B2i32(t == 0)|base.B2i32(t == at) != 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ay < 0 {
		goto a8
	}
	u = ay >> 5
a9:
	if u == 0 {
		V = U
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ay&2 != 0 {
		goto ba
	}
	bf = cL
bb:
	bg = 0
	if bg < u {
		goto bc
	}
	bh = bg
bd:
	m.StepsLeft = b - 1
	cM = Fn8749(m, at, bf, u>>31&u, bh)
	a = m.M
	b = m.StepsLeft
	V = U
	goto C
a8:
	u = cK
	goto a9
ba:
	bf = t + 6
	goto bb
bc:
	bh = u
	goto bd
m:
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	goto l
an:
	Y = cZ
	goto ao
ap:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if 1 < uint32(c0) {
		goto m
	}
	goto aq
as:
	v = *(*int32)(unsafe.Add(a, uint32(bp+aD<<2)))
	if base.B2i32(v == 0)|base.B2i32(v == az) != 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if aE < 0 {
		goto be
	}
	w = aE >> 5
bf:
	if w == 0 {
		ab = aa
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aE&2 != 0 {
		goto bg
	}
	bu = c3
bh:
	bv = 0
	if bv < w {
		goto bi
	}
	bw = bv
bj:
	m.StepsLeft = b - 1
	c4 = Fn8749(m, az, bu, w>>31&w, bw)
	a = m.M
	b = m.StepsLeft
	ab = aa
	goto w
be:
	w = c2
	goto bf
bg:
	bu = v + 6
	goto bh
bi:
	bw = w
	goto bj
at:
	o = 0
	dc = m.G0
	bD = 16
	C = dc - bD
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	ac = C + 12
	m.StepsLeft = b - 1
	bE = Fn8848(m, o, o, 8575778, 2, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aF = Fn8855(m, bE, 8445920, o, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dd = Fn10597(m, aF, l1, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	de = Fn8847(m, aF, dd, o, ac)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn8838(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, bE)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + bD
	if df <= o {
		goto bk
	}
	bF = o
bl:
	aO = bF
	goto ah
bk:
	bF = de
	goto bl
au:
	y = dg
	goto av
aw:
	bK = 29
	goto ax
ay:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bJ != 0 {
		goto bm
	}
	E = bL
bn:
	if D&8 != 0 {
		goto bo
	}
	if D&4 == 0 {
		ae = E
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bL-4)))
	if dj != 1 {
		goto x
	}
	ae = E
	goto y
bm:
	E = bI
	goto bn
bo:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(E+y<<1))))
	if di != 0 {
		goto x
	}
	q = E
	goto e
az:
	bN = bI
	goto aA
aC:
	bT = aI
	bU = bR
	goto aF
aD:
	*(*int32)(unsafe.Add(a, uint32(af))) = 5
	G = 25907668
	goto f
aE:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = 7
	G = 25907668
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	d = h
	goto c
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = j + 8
	m.StepsLeft = b - 1
	b1 = Fn8891(m, bZ+20, aL, j+4, b0)
	a = m.M
	b = m.StepsLeft
	if b1 == -1 {
		goto bp
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	dI = Fn8846(m, bZ, b1, dF, -1, dG, dH, 0, h, e)
	a = m.M
	b = m.StepsLeft
	d = dI
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	d = h
	goto c
bp:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bY
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if dx == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	dy = Fn8856(m, f, b0, j+12, e)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dz {
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dD = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	dE = Fn8846(m, dy, dA, dB, -1, dC, dD, 0, h, e)
	a = m.M
	b = m.StepsLeft
	d = dE
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	k = g
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	k = g
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	k = g
	goto a
Q:
	m.StepsLeft = b - 1
	dU = Fn8843(m, d, H, r, g, e)
	a = m.M
	b = m.StepsLeft
	k = dU
	goto a
R:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	dS = Fn8894(m, dR+20, H, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dT = Fn8843(m, d, dS, r, g, e)
	a = m.M
	b = m.StepsLeft
	k = dT
	goto a
P:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	dP = Fn8892(m, dO+20, H, r, ag+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dQ = Fn8843(m, d, dP, r, g, e)
	a = m.M
	b = m.StepsLeft
	k = dQ
	goto a
N:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	dN = Fn8876(m, dM+20, H, g)
	a = m.M
	b = m.StepsLeft
	k = dN
	goto a
S:
	ah = b2
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+64))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = dW - 1
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if b3 != 0 {
		ah = b3
		goto bq
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	aj = b7
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = dZ - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if b8 != 0 {
		aj = b8
		goto br
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	I = k
	goto af
}
func Fn10880(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, ae, E, d, r, af, g, ag, ah, ai, F, aj, ak, al, am, bm int32
	var s, t, h, an, f, i, ao, G, e, u, ap, j, aq, ar, as, H int32
	var at, au, av, aw, bn, v, w, k, ax, ay, az, I, bo, x, c, aA int32
	var J, K, bp, bq, br, aB, l, aC, aD, aE, L, aF, aG, aH, aI, bs int32
	var N, n, O, o, aJ, bt, bu, aK, aL, y, P, aM, z, p, aN, aO int32
	var aP, aQ, aR, aS, Q, R, aT, aU, aV, aW, S, bv int32
	var T, aX, aY, aZ, a0, a1, a2, A, a3, a4, U, V, a5, a6, a7, W int64
	var B, a8, bw, a9, ba, bx, bb, X, Y, bc, by, Z, bd, be, C, aa int64
	var bf, bg, bz, bh, bA, bi, ab, ac, bj, bB, ad, bk, bl, D int64
	if l1 == 0 {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if q == 0 {
		goto a
	}
	if l1 < 27 {
		goto g
	}
	ae = l0 + 4
	E = l1
	d = q
	r = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = d & 65535
	if af == 0 {
		goto i
	}
	if base.I32_extend16_s(d) <= 0 {
		t = d
		h = r
		goto c
	}
	if af == 1 {
		goto j
	}
	g = l0 + 8
	ag = 0
	T = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = g - 4
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	aY = 4195354525
	aZ = 268435455
	a0 = aX*aY + T&aZ
	ai = 268435455
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.I32_wrap_i64(a0) & ai
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	a2 = 27755575600
	A = 28
	a3 = aX*a2 + int64(uint64(T)>>(uint(A)%64)) + int64(uint64(a0)>>(uint(A)%64))
	a4 = a1*aY + a3&aZ
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_wrap_i64(a4) & ai
	U = a1*a2 + int64(uint64(a3)>>(uint(A)%64)) + int64(uint64(a4)>>(uint(A)%64))
	F = ag + 2
	if d&32766 != F {
		g = g + 8
		ag = F
		T = U
		goto k
	}
	if d&1 == 0 {
		W = U
		goto l
	}
	aj = F
	V = U
m:
	ak = ae + aj<<2
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	a6 = a5*4195354525 + V&268435455
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.I32_wrap_i64(a6) & 268435455
	a7 = 28
	W = a5*27755575600 + int64(uint64(V)>>(uint(a7)%64)) + int64(uint64(a6)>>(uint(a7)%64))
l:
	if W == 0 {
		t = d
		h = r
		goto c
	}
	al = d
	B = W
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = base.I32_extend16_s(al)
	if 128 <= am {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae+am<<2))) = base.I32_wrap_i64(B) & 268435455
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	s = bm + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(s)
	if 268435455 < uint64(B) {
		al = s
		B = int64(uint64(B) >> 28)
		goto n
	}
	t = s
	h = s
c:
	an = E - 27
	if 53 < E {
		E = an
		d = t
		r = h
		goto h
	}
	f = an
	i = h
o:
	if f < 13 {
		x = f
		c = i
		goto e
	}
	if i&65535 != 0 {
		goto p
	}
	ay = 0
	az = f - 25
	if uint32(az) <= uint32(f) {
		goto q
	}
	I = ay
r:
	bo = base.I32_rem_u_s(I+12, int32(13))
	x = f - I + bo - 25
	c = ay
e:
	if x <= 0 {
		n = c
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[77])))
	switch aA {
	case 0:
		goto s
	case 1:
		n = c
		goto f
	default:
	}
	if c&65535 == 0 {
		goto a
	}
	J = 0
	K = base.I32_extend16_s(c)
	if K <= J {
		goto t
	}
	aB = l0 + 4
	aa = base.I64_extend_i32_u(aA)
	bf = 0
	if c&65535 != 1 {
		goto u
	}
	aF = J
	bj = bf
v:
	aG = aB + aF<<2
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	ad = bB*aa + bj
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.I32_wrap_i64(ad) & 268435455
	bk = int64(uint64(ad) >> 28)
	bl = ad
w:
	if uint64(bl) < 268435456 {
		O = c
		o = K
		goto x
	}
	aH = c
	D = bk
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.I32_extend16_s(aH)
	if 128 <= aI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB+aI<<2))) = base.I32_wrap_i64(D) & 268435455
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	N = bs + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(N)
	if 268435455 < uint64(D) {
		aH = N
		D = int64(uint64(D) >> 28)
		goto y
	}
	n = N
f:
	if n&65535 == 0 {
		goto a
	}
	O = n
	o = base.I32_extend16_s(n)
x:
	aJ = base.I32_div_s(l1, int32(28))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	bu = aJ + bt
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bu)
	aK = base.I32_extend16_s(O)
	if 128 <= aK {
		goto b
	}
	if aK <= 0 {
		goto a
	}
	aL = 28
	y = l1 - aJ*aL
	P = aL - y
	aM = l0 + 4
	z = 0
	if o != 1 {
		goto z
	}
	aT = z
	aU = z
A:
	aV = aM + aU<<2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = int32(int64(aW<<(uint(y)%32))+int64(aT)) & 268435455
	S = int32(uint32(aW) >> (uint(P) % 32))
B:
	if S == 0 {
		goto a
	}
	bv = O + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(aM+o<<2))) = S
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = l1
	i = q
	goto o
i:
	t = 0
	h = r
	goto c
j:
	aj = 0
	V = 0
	goto m
p:
	ao = l0 + 4
	G = f
	e = i
	u = i
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = e & 65535
	if ap == 0 {
		goto D
	}
	if base.I32_extend16_s(e) <= 0 {
		w = e
		k = u
		goto d
	}
	if ap == 1 {
		goto E
	}
	j = l0 + 8
	aq = 0
	a8 = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = j - 4
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	a9 = 1220703125
	ba = bw*a9 + a8
	as = 268435455
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.I32_wrap_i64(ba) & as
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	bb = 28
	X = bx*a9 + int64(uint64(ba)>>(uint(bb)%64))
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(X) & as
	Y = int64(uint64(X) >> (uint(bb) % 64))
	H = aq + 2
	if e&32766 != H {
		j = j + 8
		aq = H
		a8 = Y
		goto F
	}
	if e&1 == 0 {
		bd = Y
		be = X
		goto G
	}
	at = H
	bc = Y
H:
	au = ao + at<<2
	by = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	Z = by*1220703125 + bc
	*(*int32)(unsafe.Add(a, uint32(au))) = base.I32_wrap_i64(Z) & 268435455
	bd = int64(uint64(Z) >> 28)
	be = Z
G:
	if uint64(be) < 268435456 {
		w = e
		k = u
		goto d
	}
	av = e
	C = bd
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.I32_extend16_s(av)
	if 128 <= aw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ao+aw<<2))) = base.I32_wrap_i64(C) & 268435455
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	v = bn + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(v)
	if 268435455 < uint64(C) {
		av = v
		C = int64(uint64(C) >> 28)
		goto I
	}
	w = v
	k = v
d:
	ax = G - 13
	if 25 < G {
		G = ax
		e = w
		u = k
		goto C
	}
	x = ax
	c = k
	goto e
D:
	w = 0
	k = u
	goto d
E:
	at = 0
	bc = 0
	goto H
q:
	I = az
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
t:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	bq = base.I32_div_s(l1, int32(28))
	br = bp + bq
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(br)
	m.StepsLeft = b
	return
u:
	l = l0 + 8
	aC = J
	bg = bf
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = l - 4
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(aD))))
	bh = bz*aa + bg
	aE = 268435455
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(bh) & aE
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	bi = 28
	ab = bA*aa + int64(uint64(bh)>>(uint(bi)%64))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(ab) & aE
	ac = int64(uint64(ab) >> (uint(bi) % 64))
	L = aC + 2
	if K&32766 != L {
		l = l + 8
		aC = L
		bg = ac
		goto J
	}
	if c&1 == 0 {
		bk = ac
		bl = ab
		goto w
	}
	aF = L
	bj = ac
	goto v
z:
	p = l0 + 8
	aN = z
	aO = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = p - 4
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = 268435455
	*(*int32)(unsafe.Add(a, uint32(aP))) = int32(int64(aN)+int64(aQ<<(uint(y)%32))) & aR
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(int64(aS<<(uint(y)%32))+int64(int32(uint32(aQ)>>(uint(P)%32)))) & aR
	Q = int32(uint32(aS) >> (uint(P) % 32))
	R = aO + 2
	if o&-2 != R {
		p = p + 8
		aN = Q
		aO = R
		goto K
	}
	if o&1 == 0 {
		S = Q
		goto B
	}
	aT = Q
	aU = R
	goto A
}
